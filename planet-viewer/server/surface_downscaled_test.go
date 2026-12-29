// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/mattrcole/yaee/erosion"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/internal/climate"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// worldDirWithDomain writes a base world and an erosion-domain artifact into
// a fresh world directory and returns the directory, domain, and result.
func worldDirWithDomain(t *testing.T) (string, *erosion.Domain, *erosion.Result) {
	t.Helper()
	w := testWorld(t)
	dir := t.TempDir()
	writeWorldDirFile(t, dir, "base/world.yaee", worlddir.RoleBase, worlddir.FormatYAEEDATA, datafileBytes(t, w))

	params := erosion.Params{K: 0.01, M: 0.5, Dt: 2, Steps: 1}
	domain, err := erosion.BuildContinentDomain(w, 1000, params)
	if err != nil {
		t.Fatal(err)
	}
	result, err := domain.Run(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}
	// Keep hydrology from overriding the climate class in these Surface tests.
	for i := range result.LakeDepth {
		result.LakeDepth[i] = 0
		result.DrainageArea[i] = 0
	}
	domainDir := filepath.Join(dir, "erosion", "domain")
	if err := erosion.WriteDomainArtifact(domainDir, domain, result, params); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   worlddir.RoleErosionDomain,
		Kind:   worlddir.KindFile,
		Stage:  "erosion",
		Format: worlddir.FormatErosionDomain,
		Path:   "erosion/domain/domain.json",
		Inputs: []string{worlddir.RoleBase},
	}); err != nil {
		t.Fatal(err)
	}
	return dir, domain, result
}

// surfaceCleanLandNode reports whether node i is a land node whose height and
// hydrology leave the surface class determined by climate alone.
func surfaceCleanLandNode(s *server, result *erosion.Result, i int) bool {
	if result.Elevation[i] <= 0.05 || result.Elevation[i] >= s.surface.params.AlpineMinElevationKm {
		return false
	}
	if result.LakeDepth[i] >= s.surface.params.LakeMinDepthKm/2 {
		return false
	}
	return result.DrainageArea[i] < s.surface.params.RiverMinDrainageKm2/2
}

func TestSurfaceUsesDownscaledClimateOnDomain(t *testing.T) {
	dir, domain, result := worldDirWithDomain(t)

	// Alternate cold and warm nodes so the per-node values vary at the domain
	// node scale; the sparse base world samples cannot represent them.
	ds := &climate.Downscaled{
		NodeCount:             len(domain.Positions),
		DomainPositionsSHA256: climate.HashPositions(domain.Positions),
		DomainSpacingKm:       domain.SpacingKm,
		DomainRadiusKm:        domain.RadiusKm,
		HeightAttribute:       "elevation",
		LapseRateKPerKm:       climate.DefaultLapseRateKPerKm,
		BlendKm:               climate.DefaultBlendKm,
		OrographicGain:        climate.DefaultOrographicGain,
		GlobalMeanPr:          1e-5,
		LandMeanPr:            2e-5,
		TasMonthly:            make([]float64, len(domain.Positions)*climate.Months),
		PrMonthly:             make([]float64, len(domain.Positions)*climate.Months),
		Runoff:                make([]float64, len(domain.Positions)),
	}
	for i := 0; i < ds.NodeCount; i++ {
		for m := 0; m < climate.Months; m++ {
			idx := i*climate.Months + m
			if i%2 == 0 {
				ds.TasMonthly[idx] = 300
				ds.PrMonthly[idx] = 6e-5
			} else {
				ds.TasMonthly[idx] = 250
				ds.PrMonthly[idx] = 1e-5
			}
		}
		ds.Runoff[i] = 1
	}
	if err := climate.WriteDownscaled(filepath.Join(dir, "climate", "downscaled"), ds); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   worlddir.RoleClimateDownscaled,
		Kind:   worlddir.KindFile,
		Stage:  "weather",
		Format: worlddir.FormatClimateDownscaled,
		Path:   "climate/downscaled/climate.json",
		Inputs: []string{worlddir.RoleErosionDomain},
	}); err != nil {
		t.Fatal(err)
	}

	artifact, loaded, err := loadArtifactInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded == nil || loaded.downscaled == nil {
		t.Fatal("loadArtifactInput did not carry the climate-downscaled artifact")
	}
	if loaded.downscaled.NodeCount != len(domain.Positions) {
		t.Fatalf("loaded downscaled node count = %d, want %d", loaded.downscaled.NodeCount, len(domain.Positions))
	}
	s, err := newServerWithDomain(artifact, "eroded_elevation", 9, 64, loaded)
	if err != nil {
		t.Fatal(err)
	}
	if s.surface.downscaled == nil {
		t.Fatal("surfaceState has no downscaled climate")
	}

	rec := get(t, s.handleMeta, "/meta")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /meta status %d, body %q", rec.Code, rec.Body.String())
	}
	var metaBody struct {
		Surface surfaceMeta `json:"surface"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &metaBody); err != nil {
		t.Fatal(err)
	}
	if !metaBody.Surface.Available {
		t.Fatal("meta surface is not available")
	}
	for _, want := range []string{attrTasMonthly, attrPrMonthly} {
		if !containsString(metaBody.Surface.Inputs, want) {
			t.Errorf("meta surface inputs = %v, want it to include %q", metaBody.Surface.Inputs, want)
		}
	}

	// A copy without the downscaled artifact reproduces the old world-sample
	// climate path, so the two can be compared at the same direction.
	worldOnly := s.surface
	worldOnly.downscaled = nil

	checked, differed := 0, 0
	for i, p := range domain.Positions {
		if !surfaceCleanLandNode(s, result, i) {
			continue
		}
		height, ok := s.surfaceHeight(p, fengine.Query{Point: fengine.Point{P: p}, SpacingKm: domain.SpacingKm})
		if !ok {
			t.Fatalf("surfaceHeight failed at domain node %d", i)
		}
		var wantTas, wantPr [12]float64
		for m := 0; m < climate.Months; m++ {
			idx := i*climate.Months + m
			wantTas[m] = ds.TasMonthly[idx]
			wantPr[m] = ds.PrMonthly[idx]
		}
		wantSummary := summarizeMonthlyValues(wantTas, wantPr)
		gotSummary, ok := s.surface.downscaledClimateAt(p)
		if !ok {
			t.Fatalf("downscaledClimateAt failed at domain node %d", i)
		}
		if math.Abs(gotSummary.TAnn-wantSummary.TAnn) > 1e-9 ||
			math.Abs(gotSummary.TWarm-wantSummary.TWarm) > 1e-9 ||
			math.Abs(gotSummary.PAnn-wantSummary.PAnn) > 1e-9 ||
			math.Abs(gotSummary.TBio-wantSummary.TBio) > 1e-9 {
			t.Fatalf("downscaledClimateAt at node %d = %+v, want %+v", i, gotSummary, wantSummary)
		}
		wantColor := s.surface.params.Color(height, 0, false, 0, false, wantSummary)
		gotColor := s.surface.colorAt(s.env, p, height)
		if gotColor != wantColor {
			t.Fatalf("colorAt at node %d = %v, want direct downscaled color %v", i, gotColor, wantColor)
		}
		checked++
		if worldOnly.colorAt(s.env, p, height) != gotColor {
			differed++
		}
	}
	if checked == 0 {
		t.Fatal("no clean land domain node to check")
	}
	if differed == 0 {
		t.Fatal("downscaled direct sampling matched the world-sample path at every checked node")
	}
}

func TestSurfaceFallsBackToClimateGrid(t *testing.T) {
	dir, domain, result := worldDirWithDomain(t)

	nlat, nlon := 3, 4
	grid := &climate.Grid{
		Lat:             []float64{60, 0, -60},
		Lon:             []float64{0, 90, 180, 270},
		TasMonthly:      make([]float64, 12*nlat*nlon),
		PrMonthly:       make([]float64, 12*nlat*nlon),
		UaLowestMonthly: make([]float64, 12*nlat*nlon),
		VaLowestMonthly: make([]float64, 12*nlat*nlon),
	}
	for i := range grid.TasMonthly {
		grid.TasMonthly[i] = 300
	}
	for i := range grid.PrMonthly {
		grid.PrMonthly[i] = 6e-5
	}
	if err := climate.Write(filepath.Join(dir, "climate", "grid"), grid); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   worlddir.RoleClimateGrid,
		Kind:   worlddir.KindFile,
		Stage:  "weather",
		Format: worlddir.FormatClimateGrid,
		Path:   "climate/grid/climate.json",
		Inputs: []string{worlddir.RoleBase},
	}); err != nil {
		t.Fatal(err)
	}

	artifact, loaded, err := loadArtifactInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if loaded == nil || loaded.downscaled != nil {
		t.Fatal("climate-grid world unexpectedly carried a downscaled artifact")
	}
	s, err := newServerWithDomain(artifact, "eroded_elevation", 9, 64, loaded)
	if err != nil {
		t.Fatal(err)
	}
	if s.surface.downscaled != nil {
		t.Fatal("surfaceState has a downscaled climate without a climate-downscaled role")
	}

	checked := false
	for i, p := range domain.Positions {
		if !surfaceCleanLandNode(s, result, i) {
			continue
		}
		height, ok := s.surfaceHeight(p, fengine.Query{Point: fengine.Point{P: p}, SpacingKm: domain.SpacingKm})
		if !ok {
			t.Fatalf("surfaceHeight failed at domain node %d", i)
		}
		got := s.surface.colorAt(s.env, p, height)
		want := s.surface.params.Color(height, 0, false, 0, false,
			summarizeMonthlyValues([12]float64{300, 300, 300, 300, 300, 300, 300, 300, 300, 300, 300, 300},
				[12]float64{6e-5, 6e-5, 6e-5, 6e-5, 6e-5, 6e-5, 6e-5, 6e-5, 6e-5, 6e-5, 6e-5, 6e-5}))
		if got != want {
			t.Fatalf("colorAt at node %d = %v, want climate-grid color %v", i, got, want)
		}
		checked = true
		break
	}
	if !checked {
		t.Fatal("no clean land domain node to check")
	}

	rec := get(t, s.handleMeta, "/meta")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /meta status %d, body %q", rec.Code, rec.Body.String())
	}
	var metaBody struct {
		Surface struct {
			Available bool     `json:"available"`
			Inputs    []string `json:"inputs"`
		} `json:"surface"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &metaBody); err != nil {
		t.Fatal(err)
	}
	if !metaBody.Surface.Available {
		t.Fatal("meta surface is not available")
	}
	wantInputs := []string{attrTasMonthly, attrPrMonthly, attrLakeDepth, attrDrainageArea}
	if len(metaBody.Surface.Inputs) != len(wantInputs) {
		t.Fatalf("meta surface inputs = %v, want %v", metaBody.Surface.Inputs, wantInputs)
	}
	for i, want := range wantInputs {
		if metaBody.Surface.Inputs[i] != want {
			t.Errorf("meta surface inputs = %v, want %v", metaBody.Surface.Inputs, wantInputs)
			break
		}
	}
}
