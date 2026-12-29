// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/erosion"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/feature-engine/layers"
	"github.com/mattrcole/yaee/internal/climate"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// writeWorldDirFile writes data at rel in dir and registers it with role and
// format.
func writeWorldDirFile(t *testing.T, dir, rel, role, format string, data []byte, inputs ...string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:    role,
		Kind:    worlddir.KindFile,
		Stage:   "test",
		Format:  format,
		Path:    rel,
		Inputs:  inputs,
		Command: "test",
	}); err != nil {
		t.Fatal(err)
	}
}

func datafileBytes(t *testing.T, w *yaee.World) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := yaee.Write(&buf, w); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestLoadArtifactInputWorldDir(t *testing.T) {
	w := testWorld(t)
	dir := t.TempDir()
	baseData := datafileBytes(t, w)
	writeWorldDirFile(t, dir, "base/world.yaee", worlddir.RoleBase, worlddir.FormatYAEEDATA, baseData)

	layers := []fengine.Layer{{Type: "ocean_ridge", Enabled: true, Weight: 1, Seed: 5}}
	stackData, err := json.Marshal(layers)
	if err != nil {
		t.Fatal(err)
	}
	writeWorldDirFile(t, dir, "features/stack.json", worlddir.RoleFeatureStack,
		worlddir.FormatFeatureStack, stackData, worlddir.RoleBase)

	artifact, domain, err := loadArtifactInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if domain != nil {
		t.Fatal("world directory without an erosion-domain role produced a domain")
	}
	if !bytes.Equal(artifact.World, baseData) {
		t.Error("artifact world bytes differ from the base datafile")
	}
	if !reflect.DeepEqual(artifact.Stack, layers) {
		t.Errorf("artifact stack = %+v, want %+v", artifact.Stack, layers)
	}
	decoded, err := yaee.Read(bytes.NewReader(artifact.World))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.NumSamples() != w.NumSamples() {
		t.Errorf("decoded %d samples, want %d", decoded.NumSamples(), w.NumSamples())
	}
}

func TestLoadArtifactInputWorldDirPrefersErosionWorld(t *testing.T) {
	w := testWorld(t)
	baseData := datafileBytes(t, w)

	elevation := w.Attribute(yaee.AttrElevation)
	eroded := append([]float64(nil), elevation.Float64s...)
	for i := range eroded {
		eroded[i]++
	}
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: "eroded_elevation", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: eroded,
	})
	erosionData := datafileBytes(t, w)

	dir := t.TempDir()
	writeWorldDirFile(t, dir, "base/world.yaee", worlddir.RoleBase, worlddir.FormatYAEEDATA, baseData)
	writeWorldDirFile(t, dir, "erosion/world.yaee", worlddir.RoleErosionWorld,
		worlddir.FormatYAEEDATA, erosionData, worlddir.RoleBase)

	artifact, domain, err := loadArtifactInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if domain != nil {
		t.Fatal("world directory without an erosion-domain role produced a domain")
	}
	if artifact.Stack == nil || len(artifact.Stack) != 0 {
		t.Errorf("artifact stack = %#v, want an empty stack", artifact.Stack)
	}
	if !bytes.Equal(artifact.World, erosionData) {
		t.Error("artifact did not use the erosion-world role")
	}
	decoded, err := yaee.Read(bytes.NewReader(artifact.World))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Attribute("eroded_elevation") == nil {
		t.Error("decoded world has no eroded_elevation attribute")
	}
}

func TestLoadArtifactInputWorldDirPrefersClimateWorld(t *testing.T) {
	w := testWorld(t)
	baseData := datafileBytes(t, w)

	elevation := w.Attribute(yaee.AttrElevation)
	eroded := append([]float64(nil), elevation.Float64s...)
	for i := range eroded {
		eroded[i]++
	}
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: "eroded_elevation", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: eroded,
	})
	erosionData := datafileBytes(t, w)

	temperature := make([]float64, w.NumSamples())
	for i := range temperature {
		temperature[i] = 10
	}
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: "temperature_c", Unit: "°C", Type: yaee.Float64, Components: 1, Float64s: temperature,
	})
	climateData := datafileBytes(t, w)

	dir := t.TempDir()
	writeWorldDirFile(t, dir, "base/world.yaee", worlddir.RoleBase, worlddir.FormatYAEEDATA, baseData)
	writeWorldDirFile(t, dir, "erosion/world.yaee", worlddir.RoleErosionWorld,
		worlddir.FormatYAEEDATA, erosionData, worlddir.RoleBase)
	writeWorldDirFile(t, dir, "climate/world.yaee", worlddir.RoleClimateWorld,
		worlddir.FormatYAEEDATA, climateData, worlddir.RoleBase)

	artifact, domain, err := loadArtifactInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if domain != nil {
		t.Fatal("world directory without an erosion-domain role produced a domain")
	}
	if !bytes.Equal(artifact.World, climateData) {
		t.Error("artifact did not use the climate-world role")
	}
}

func TestLoadArtifactInputWorldDirDomainAndClimateGrid(t *testing.T) {
	w := testWorld(t)
	dir := t.TempDir()
	baseData := datafileBytes(t, w)
	writeWorldDirFile(t, dir, "base/world.yaee", worlddir.RoleBase, worlddir.FormatYAEEDATA, baseData)

	stack := []fengine.Layer{{Type: "ocean_ridge", Enabled: true, Weight: 1, Seed: 5}}
	stackData, err := json.Marshal(stack)
	if err != nil {
		t.Fatal(err)
	}
	writeWorldDirFile(t, dir, "features/stack.json", worlddir.RoleFeatureStack,
		worlddir.FormatFeatureStack, stackData, worlddir.RoleBase)

	params := erosion.Params{K: 0.01, M: 0.5, Dt: 2, Steps: 1}
	domain, err := erosion.BuildContinentDomain(w, 1000, params)
	if err != nil {
		t.Fatal(err)
	}
	result, err := domain.Run(context.Background(), params)
	if err != nil {
		t.Fatal(err)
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

	nlat, nlon := 3, 4
	grid := &climate.Grid{
		Lat:        []float64{60, 0, -60},
		Lon:        []float64{0, 90, 180, 270},
		TasMonthly: make([]float64, 12*nlat*nlon),
		PrMonthly:  make([]float64, 12*nlat*nlon),
	}
	for i := range grid.TasMonthly {
		grid.TasMonthly[i] = 280
	}
	for i := range grid.PrMonthly {
		grid.PrMonthly[i] = 1e-5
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
	if loaded == nil || loaded.sampler == nil {
		t.Fatal("world directory with an erosion-domain role did not produce a domain sampler")
	}
	if !reflect.DeepEqual(artifact.Stack, stack) {
		t.Errorf("artifact stack = %+v, want %+v", artifact.Stack, stack)
	}
	decoded, err := yaee.Read(bytes.NewReader(artifact.World))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Attribute("tas_monthly") == nil || decoded.Attribute("pr_monthly") == nil {
		t.Fatal("climate-grid role did not add monthly climate attributes to the world")
	}
	for _, name := range []string{"eroded_elevation", "filled_elevation", "lake_depth", "drainage_area",
		"fluvial_erosion_km", "hillslope_change_km", "soil_change_km", "erosion_power", "initial_elevation"} {
		if _, ok := loaded.fields[name]; !ok {
			t.Errorf("domain fields lack %q", name)
		}
	}

	s, err := newServerWithDomain(artifact, "eroded_elevation", 9, 64, loaded)
	if err != nil {
		t.Fatal(err)
	}
	if s.heightAttr != "eroded_elevation" {
		t.Errorf("server heightAttr = %q, want eroded_elevation", s.heightAttr)
	}

	node := 0
	wantElevation := result.Elevation[node]
	gotElevation, ok := s.baseHeight(domain.Positions[node])
	if !ok {
		t.Fatal("baseHeight failed at a domain node direction")
	}
	if math.IsNaN(gotElevation) || math.IsInf(gotElevation, 0) {
		t.Fatalf("baseHeight = %v, want a finite number", gotElevation)
	}
	if math.Abs(gotElevation-wantElevation) > 1e-6 {
		t.Errorf("baseHeight at domain node = %v, want %v", gotElevation, wantElevation)
	}

	domainDiffers := false
	for i, pos := range domain.Positions {
		worldHeight, ok := layers.SmoothScalar(s.env, pos, yaee.AttrElevation)
		if ok && math.Abs(result.Elevation[i]-worldHeight) > 1e-9 {
			domainDiffers = true
			break
		}
	}
	if !domainDiffers {
		t.Error("domain eroded_elevation matches world elevation at every node; cannot show domain sampling differs")
	}

	rec := get(t, s.handleMeta, "/meta")
	if rec.Code != 200 {
		t.Fatalf("GET /meta status %d, body %q", rec.Code, rec.Body.String())
	}
	var metaBody struct {
		HeightAttribute string      `json:"height_attribute"`
		Surface         surfaceMeta `json:"surface"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &metaBody); err != nil {
		t.Fatal(err)
	}
	if metaBody.HeightAttribute != "eroded_elevation" {
		t.Errorf("meta height_attribute = %q, want eroded_elevation", metaBody.HeightAttribute)
	}
	if !metaBody.Surface.Available {
		t.Fatal("meta surface is not available")
	}
	if !containsString(metaBody.Surface.Inputs, attrTasMonthly) || !containsString(metaBody.Surface.Inputs, attrPrMonthly) {
		t.Errorf("meta surface inputs = %v, want tas_monthly and pr_monthly", metaBody.Surface.Inputs)
	}

	const n = 4
	tileData, err := s.tile(0, 0, 0, n, "", "", 0, fieldRequest{})
	if err != nil {
		t.Fatalf("tile: %v", err)
	}
	side := n + 1
	if want := tileHeader + 8*side*side; len(tileData) != want {
		t.Fatalf("tile length = %d, want %d", len(tileData), want)
	}
	box := boxOf(0, 0, 0)
	latStep := (box.lat1 - box.lat0) / float64(n)
	lonStep := (box.lon1 - box.lon0) / float64(n)
	spacing := latStep * math.Pi / 180 * s.radius
	for row := range side {
		lat := box.lat0 + float64(row)*latStep
		for col := range side {
			lon := box.lon0 + float64(col)*lonStep
			p := direction(lat, lon)
			base, ok := s.baseHeight(p)
			if !ok {
				t.Fatalf("baseHeight failed at tile vertex (%d, %d)", row, col)
			}
			query := fengine.Query{Point: fengine.Point{P: p, Depth: 0}, SpacingKm: spacing}
			want := float32(base + s.composer().Z(query, s.env))
			offset := tileHeader + 4*(row*side+col)
			got := math.Float32frombits(binary.LittleEndian.Uint32(tileData[offset:]))
			if got != want {
				t.Errorf("tile vertex (%d, %d) height = %v, want %v", row, col, got, want)
			}
		}
	}

	surfaceData, err := s.surfaceTile(0, 0, 0, n)
	if err != nil {
		t.Fatalf("surfaceTile: %v", err)
	}
	if want := surfaceHeader + 3*side*side; len(surfaceData) != want {
		t.Fatalf("surface tile length = %d, want %d", len(surfaceData), want)
	}
}
