// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/internal/climate"
	"github.com/mattrcole/yaee/internal/core/sphere"
)

func TestBuildContinentDomain(t *testing.T) {
	w := smallWorld(t)

	// Give the builder every optional input so all four are exercised.
	runoff := make([]float64, w.NumSamples())
	for i := range runoff {
		runoff[i] = 1
	}
	soil := make([]float64, w.NumSamples())
	w.Attributes = append(w.Attributes,
		yaee.Attribute{Name: "test_runoff", Unit: "1", Type: yaee.Float64, Components: 1, Float64s: runoff},
		yaee.Attribute{Name: AttrSoilDepth, Unit: "km", Type: yaee.Float64, Components: 1, Float64s: soil},
	)

	buildParams := Params{
		K: 0.01, M: 0.5, Dt: 2, Steps: 3,
		RockFactors:     []float64{0.5, 1, 1.5, 2},
		RunoffAttribute: "test_runoff",
		UpliftAttribute: yaee.AttrUplift,
		UpliftScale:     1,
		SoilDiffusion:   1,
		SoilDecayDepth:  0.5,
	}
	d, err := BuildContinentDomain(w, 1000, buildParams)
	if err != nil {
		t.Fatal(err)
	}
	n := len(d.Positions)
	if n == 0 || d.Mesh == nil {
		t.Fatalf("domain has %d positions and mesh %v", n, d.Mesh)
	}
	if d.Mesh.Samples() != n {
		t.Fatalf("mesh has %d samples, want %d", d.Mesh.Samples(), n)
	}
	if len(d.Triangles) != d.Mesh.Samples()*2-4 {
		t.Fatalf("domain has %d triangles, want %d", len(d.Triangles), d.Mesh.Samples()*2-4)
	}
	if d.HeightAttribute != yaee.AttrElevation {
		t.Errorf("HeightAttribute = %q, want %q", d.HeightAttribute, yaee.AttrElevation)
	}
	if d.SpacingKm != 1000 {
		t.Errorf("SpacingKm = %v, want 1000", d.SpacingKm)
	}
	if d.RadiusKm != w.Config.Radius {
		t.Errorf("RadiusKm = %v, want %v", d.RadiusKm, w.Config.Radius)
	}
	if len(d.Elevation) != n || len(d.Outlets) != n {
		t.Fatalf("elevation/outlets lengths = %d/%d, want %d", len(d.Elevation), len(d.Outlets), n)
	}
	for i, p := range d.Positions {
		l := math.Sqrt(p[0]*p[0] + p[1]*p[1] + p[2]*p[2])
		if math.Abs(l-1) > 1e-12 {
			t.Fatalf("position %d has length %v, want 1", i, l)
		}
		if math.IsNaN(d.Elevation[i]) || math.IsInf(d.Elevation[i], 0) {
			t.Fatalf("elevation %d is not finite: %v", i, d.Elevation[i])
		}
	}
	wantArea := 4 * math.Pi * w.Config.Radius * w.Config.Radius
	totalArea := 0.0
	for i, a := range d.Mesh.Area {
		if a <= 0 || math.IsNaN(a) || math.IsInf(a, 0) {
			t.Fatalf("area %d = %v, want finite positive", i, a)
		}
		totalArea += a
	}
	if rel := math.Abs(totalArea-wantArea) / wantArea; rel > 1e-9 {
		t.Errorf("mesh area sums to %v, want %v (relative error %v)", totalArea, wantArea, rel)
	}
	if d.LandNodes <= 0 {
		t.Errorf("LandNodes = %d, want positive", d.LandNodes)
	}
	if d.OutletNodes <= 0 {
		t.Errorf("OutletNodes = %d, want positive", d.OutletNodes)
	}
	landCount, outletCount := 0, 0
	for i := range d.Positions {
		if d.Elevation[i] > 0 {
			landCount++
		}
		if d.Outlets[i] {
			outletCount++
		}
	}
	if landCount != d.LandNodes || outletCount != d.OutletNodes {
		t.Errorf("LandNodes/OutletNodes = %d/%d, counted %d/%d", d.LandNodes, d.OutletNodes, landCount, outletCount)
	}
	for name, values := range map[string][]float64{
		"RockFactor": d.Inputs.RockFactor,
		"Runoff":     d.Inputs.Runoff,
		"Uplift":     d.Inputs.Uplift,
		"Soil":       d.Inputs.Soil,
	} {
		if values == nil {
			t.Errorf("Inputs.%s is nil, want sampled values", name)
			continue
		}
		if len(values) != n {
			t.Errorf("Inputs.%s has %d values, want %d", name, len(values), n)
		}
	}

	runParams := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3}
	res, err := d.Run(context.Background(), runParams)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Elevation) != n || len(res.Receiver) != n || len(res.DrainageArea) != n ||
		len(res.FilledElevation) != n || len(res.LakeDepth) != n ||
		len(res.FluvialErosion) != n || len(res.HillslopeChange) != n ||
		len(res.SoilChange) != n || len(res.ErosionPower) != n {
		t.Fatalf("result has wrong lengths: elevation %d, receiver %d, area %d, want %d",
			len(res.Elevation), len(res.Receiver), len(res.DrainageArea), n)
	}
	for i := 0; i < n; i++ {
		if math.IsNaN(res.Elevation[i]) || math.IsInf(res.Elevation[i], 0) {
			t.Fatalf("result elevation %d is not finite: %v", i, res.Elevation[i])
		}
		r := res.Receiver[i]
		if r < -1 || int(r) >= n {
			t.Fatalf("receiver %d = %d is out of range", i, r)
		}
		v := int32(i)
		steps := 0
		for res.Receiver[v] >= 0 {
			v = res.Receiver[v]
			steps++
			if steps > n {
				t.Fatalf("sample %d drains in a cycle", i)
			}
		}
		if !d.Outlets[v] && res.Elevation[v] > 0 {
			t.Fatalf("sample %d drains to %d, which is not an outlet", i, v)
		}
	}
	outletArea := 0.0
	for i, r := range res.Receiver {
		if r < 0 {
			outletArea += res.DrainageArea[i]
		}
	}
	if rel := math.Abs(outletArea-wantArea) / wantArea; rel > 1e-9 {
		t.Errorf("outlet drainage area sums to %v, want %v (relative error %v)", outletArea, wantArea, rel)
	}
}

func TestDomainRunDoesNotMutateDomain(t *testing.T) {
	w := smallWorld(t)
	d, err := BuildContinentDomain(w, 1000, Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3})
	if err != nil {
		t.Fatal(err)
	}
	beforeElevation := append([]float64(nil), d.Elevation...)
	beforeOutlets := append([]bool(nil), d.Outlets...)
	if _, err := d.Run(context.Background(), Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3}); err != nil {
		t.Fatal(err)
	}
	for i := range beforeElevation {
		if d.Elevation[i] != beforeElevation[i] {
			t.Fatalf("Run changed domain elevation %d from %v to %v", i, beforeElevation[i], d.Elevation[i])
		}
		if d.Outlets[i] != beforeOutlets[i] {
			t.Fatalf("Run changed domain outlet %d from %v to %v", i, beforeOutlets[i], d.Outlets[i])
		}
	}
}

func TestDomainResampleToWorld(t *testing.T) {
	w := smallWorld(t)
	runParams := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3}
	d, err := BuildContinentDomain(w, 1000, runParams)
	if err != nil {
		t.Fatal(err)
	}
	res, err := d.Run(context.Background(), runParams)
	if err != nil {
		t.Fatal(err)
	}
	original := append([]float64(nil), w.Attribute(yaee.AttrElevation).Float64s...)

	out, err := d.ResampleToWorld(w, res)
	if err != nil {
		t.Fatal(err)
	}
	n := w.NumSamples()
	if len(out.Elevation) != n || len(out.Receiver) != n || len(out.DrainageArea) != n ||
		len(out.FilledElevation) != n || len(out.LakeDepth) != n ||
		len(out.FluvialErosion) != n || len(out.HillslopeChange) != n ||
		len(out.SoilChange) != n || len(out.ErosionPower) != n {
		t.Fatalf("resampled result has wrong lengths, want %d", n)
	}

	// The world's own elevation attribute must be untouched before AddTo.
	after := w.Attribute(yaee.AttrElevation).Float64s
	for i := range original {
		if after[i] != original[i] {
			t.Fatalf("ResampleToWorld changed world elevation %d from %v to %v", i, original[i], after[i])
		}
	}

	changed := false
	for i := 0; i < n; i++ {
		if original[i] <= 0 {
			if out.Elevation[i] != original[i] {
				t.Fatalf("sea sample %d elevation changed from %v to %v", i, original[i], out.Elevation[i])
			}
			if out.FilledElevation[i] != original[i] {
				t.Fatalf("sea sample %d filled elevation = %v, want %v", i, out.FilledElevation[i], original[i])
			}
			if out.LakeDepth[i] != 0 || out.FluvialErosion[i] != 0 || out.HillslopeChange[i] != 0 ||
				out.SoilChange[i] != 0 || out.ErosionPower[i] != 0 {
				t.Fatalf("sea sample %d has non-zero erosion fields", i)
			}
			continue
		}
		for name, v := range map[string]float64{
			"Elevation":       out.Elevation[i],
			"FilledElevation": out.FilledElevation[i],
			"LakeDepth":       out.LakeDepth[i],
			"FluvialErosion":  out.FluvialErosion[i],
			"HillslopeChange": out.HillslopeChange[i],
			"SoilChange":      out.SoilChange[i],
			"ErosionPower":    out.ErosionPower[i],
		} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("land sample %d %s is not finite: %v", i, name, v)
			}
		}
		if out.FilledElevation[i] < out.Elevation[i] {
			t.Fatalf("sample %d filled elevation %v < elevation %v", i, out.FilledElevation[i], out.Elevation[i])
		}
		wantLake := out.FilledElevation[i] - out.Elevation[i]
		if wantLake < 0 {
			wantLake = 0
		}
		if math.Abs(out.LakeDepth[i]-wantLake) > 1e-12 {
			t.Fatalf("sample %d lake depth %v, want %v", i, out.LakeDepth[i], wantLake)
		}
		if out.Elevation[i] != original[i] {
			changed = true
		}
	}
	if !changed {
		t.Error("no land sample changed")
	}
	for i := 0; i < n; i++ {
		r := out.Receiver[i]
		if r < -1 || int(r) >= n {
			t.Fatalf("receiver %d = %d is out of range", i, r)
		}
		v := int32(i)
		steps := 0
		for out.Receiver[v] >= 0 {
			v = out.Receiver[v]
			steps++
			if steps > n {
				t.Fatalf("sample %d drains in a cycle", i)
			}
		}
		if out.Elevation[v] > 0 {
			t.Fatalf("sample %d drains to %d, which is above sea level", i, v)
		}
	}

	out.AddTo(w)
	var buf bytes.Buffer
	if err := yaee.Write(&buf, w); err != nil {
		t.Fatal(err)
	}
	back, err := yaee.Read(&buf)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{AttrErodedElevation, AttrDrainageArea, AttrReceiver, AttrFluvialErosion, AttrHillslopeChange, AttrErosionPower, AttrFilledElevation, AttrLakeDepth} {
		a := back.Attribute(name)
		if a == nil {
			t.Fatalf("attribute %q did not survive the round trip", name)
		}
		if len(a.Float64s)+len(a.Int32s) != n {
			t.Errorf("attribute %q has %d values, want %d", name, len(a.Float64s)+len(a.Int32s), n)
		}
	}
	gotElev := back.Attribute(AttrErodedElevation).Float64s
	for i := range out.Elevation {
		if gotElev[i] != out.Elevation[i] {
			t.Fatalf("round-tripped elevation %d = %v, want %v", i, gotElev[i], out.Elevation[i])
		}
	}
}

func TestDomainResolutionConverges(t *testing.T) {
	w := smallWorld(t)
	runParams := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3}
	meanErosion := func(spacing float64) float64 {
		t.Helper()
		d, err := BuildContinentDomain(w, spacing, runParams)
		if err != nil {
			t.Fatal(err)
		}
		res, err := d.Run(context.Background(), runParams)
		if err != nil {
			t.Fatal(err)
		}
		sum := 0.0
		count := 0
		for i, z0 := range d.Elevation {
			if z0 > 0 {
				sum += z0 - res.Elevation[i]
				count++
			}
		}
		if count == 0 {
			t.Fatalf("spacing %g km has no land nodes", spacing)
		}
		return sum / float64(count)
	}
	coarse := meanErosion(1500)
	fine := meanErosion(1000)
	if !(coarse > 0) || !(fine > 0) {
		t.Fatalf("erosion did not erode: 1500 km mean %v, 1000 km mean %v", coarse, fine)
	}
	// The two resolutions sample the same interpolated height field, so the
	// mean lowering is close. Measured on smallWorld with these parameters:
	// 1500 km = 0.017113 km and 1000 km = 0.015261 km, a relative difference
	// of about 0.108. The tolerance is a relative fraction of the larger mean
	// and leaves headroom over that measured difference.
	const relativeTolerance = 0.15
	larger := math.Max(coarse, fine)
	if diff := math.Abs(coarse-fine) / larger; diff > relativeTolerance {
		t.Errorf("mean erosion did not converge: 1500 km = %v, 1000 km = %v (relative difference %v > %v)",
			coarse, fine, diff, relativeTolerance)
	}
}

func TestBuildContinentDomainErrors(t *testing.T) {
	w := smallWorld(t)
	if _, err := BuildContinentDomain(nil, 1000, Params{}); err == nil {
		t.Error("nil world was accepted")
	}
	for _, spacing := range []float64{0, -1000, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := BuildContinentDomain(w, spacing, Params{}); err == nil {
			t.Errorf("spacing %v was accepted", spacing)
		}
	}
	if _, err := BuildContinentDomain(w, 1000, Params{HeightAttribute: "missing"}); err == nil {
		t.Error("a missing height attribute was accepted")
	}

	allSea := *w
	allSea.Attributes = make([]yaee.Attribute, len(w.Attributes))
	copy(allSea.Attributes, w.Attributes)
	for i := range allSea.Attributes {
		if allSea.Attributes[i].Name == yaee.AttrElevation {
			values := make([]float64, len(w.Attributes[i].Float64s))
			for j := range values {
				values[j] = -1
			}
			allSea.Attributes[i].Float64s = values
		}
	}
	if _, err := BuildContinentDomain(&allSea, 1000, Params{}); err == nil {
		t.Error("a world with no land was accepted")
	}
}

func TestNewDomainSamplerErrors(t *testing.T) {
	check := func(name string, d *Domain) {
		t.Helper()
		_, err := NewDomainSampler(d)
		if err == nil {
			t.Errorf("%s: NewDomainSampler succeeded, want error", name)
			return
		}
		if !strings.HasPrefix(err.Error(), "erosion: ") {
			t.Errorf("%s: error %q lacks the erosion prefix", name, err.Error())
		}
	}
	check("nil domain", nil)
	check("nil mesh", &Domain{})
	check("empty positions", &Domain{Mesh: &Mesh{}})
	check("empty triangles", &Domain{Mesh: &Mesh{}, Positions: [][3]float64{{1, 0, 0}}})
	check("corner out of range", &Domain{
		Mesh:      &Mesh{},
		Positions: [][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}},
		Triangles: [][3]int32{{0, 1, 3}},
	})
}

func TestDomainSampler(t *testing.T) {
	w := smallWorld(t)
	d, err := BuildContinentDomain(w, 1500, Params{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := NewDomainSampler(d)
	if err != nil {
		t.Fatal(err)
	}
	n := len(d.Positions)
	values := make([]float64, n)
	for i := range values {
		values[i] = float64(i) + 0.5
	}

	for i, pos := range d.Positions {
		got, ok := s.Value(values, pos)
		if !ok {
			t.Fatalf("Value at node %d reported false", i)
		}
		if math.Abs(got-values[i]) > 1e-9 {
			t.Errorf("Value at node %d = %v, want %v", i, got, values[i])
		}
		if nearest := s.Nearest(pos); nearest != i {
			t.Errorf("Nearest at node %d = %d, want %d", i, nearest, i)
		}
	}

	tri := d.Triangles[0]
	centroid := normalize([3]float64{
		d.Positions[tri[0]][0] + d.Positions[tri[1]][0] + d.Positions[tri[2]][0],
		d.Positions[tri[0]][1] + d.Positions[tri[1]][1] + d.Positions[tri[2]][1],
		d.Positions[tri[0]][2] + d.Positions[tri[1]][2] + d.Positions[tri[2]][2],
	})
	got, ok := s.Value(values, centroid)
	if !ok {
		t.Fatal("Value at triangle centroid reported false")
	}
	want := (values[tri[0]] + values[tri[1]] + values[tri[2]]) / 3
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("Value at triangle centroid = %v, want %v", got, want)
	}
	triIndex, weights, ok := s.Locate(centroid)
	if !ok {
		t.Fatal("Locate at triangle centroid reported false")
	}
	if triIndex != 0 {
		t.Errorf("Locate at triangle 0 centroid returned triangle %d, want 0", triIndex)
	}
	for k, wt := range weights {
		if math.Abs(wt-1.0/3.0) > 1e-9 {
			t.Errorf("weight %d = %v, want 1/3", k, wt)
		}
	}

	for _, bad := range [][3]float64{{0, 0, 0}, {math.NaN(), 0, 0}, {math.Inf(1), 0, 0}} {
		if _, _, ok := s.Locate(bad); ok {
			t.Errorf("Locate(%v) reported true for an invalid direction", bad)
		}
		if _, ok := s.Value(values, bad); ok {
			t.Errorf("Value(%v) reported true for an invalid direction", bad)
		}
	}
	if _, ok := s.Value(values[:n-1], d.Positions[0]); ok {
		t.Error("Value accepted a values slice of the wrong length")
	}
	if _, ok := s.Value(nil, d.Positions[0]); ok {
		t.Error("Value accepted a nil values slice")
	}

	const goroutines = 8
	const iterations = 200
	errs := make(chan error, goroutines)
	var wg sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(seed int) {
			defer wg.Done()
			for it := 0; it < iterations; it++ {
				idx := (seed*iterations + it) % n
				pos := d.Positions[idx]
				got, ok := s.Value(values, pos)
				if !ok || math.Abs(got-values[idx]) > 1e-9 {
					errs <- fmt.Errorf("goroutine %d: Value at node %d = %v, %v; want %v", seed, idx, got, ok, values[idx])
					return
				}
				if nearest := s.Nearest(pos); nearest != idx {
					errs <- fmt.Errorf("goroutine %d: Nearest at node %d = %d", seed, idx, nearest)
					return
				}
				if _, _, ok := s.Locate(pos); !ok {
					errs <- fmt.Errorf("goroutine %d: Locate at node %d reported false", seed, idx)
					return
				}
			}
		}(g)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

func writeTestClimateGrid(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	lat := []float64{60, 20, -20, -60}
	lon := []float64{0, 90, 180, 270}
	cells := len(lat) * len(lon)
	tas := make([]float64, cells*climate.Months)
	pr := make([]float64, cells*climate.Months)
	for i := range tas {
		tas[i] = 280
		pr[i] = 1e-5
	}
	ua := make([]float64, cells*climate.Months)
	va := make([]float64, cells*climate.Months)
	for i := range ua {
		ua[i] = 1
		va[i] = 0
	}
	grid := &climate.Grid{Lat: lat, Lon: lon, TasMonthly: tas, PrMonthly: pr, UaLowestMonthly: ua, VaLowestMonthly: va}
	if err := climate.Write(dir, grid); err != nil {
		t.Fatalf("write climate grid: %v", err)
	}
	return dir
}

func writeTestDownscaled(t *testing.T, n int, hash string, runoff float64) string {
	t.Helper()
	dir := t.TempDir()
	ds := &climate.Downscaled{
		NodeCount:             n,
		DomainPositionsSHA256: hash,
		DomainSpacingKm:       1000,
		DomainRadiusKm:        6370,
		HeightAttribute:       "elevation",
		LapseRateKPerKm:       climate.DefaultLapseRateKPerKm,
		BlendKm:               climate.DefaultBlendKm,
		OrographicGain:        climate.DefaultOrographicGain,
		GlobalMeanPr:          1e-5,
		LandMeanPr:            1e-5,
		TasMonthly:            make([]float64, n*climate.Months),
		PrMonthly:             make([]float64, n*climate.Months),
		Runoff:                make([]float64, n),
	}
	for i := range ds.TasMonthly {
		ds.TasMonthly[i] = 280
	}
	for i := range ds.PrMonthly {
		ds.PrMonthly[i] = 1e-5
	}
	for i := range ds.Runoff {
		ds.Runoff[i] = runoff
	}
	if err := climate.WriteDownscaled(dir, ds); err != nil {
		t.Fatalf("write downscaled climate: %v", err)
	}
	return dir
}

func TestBuildContinentDomainDownscaledClimate(t *testing.T) {
	w := smallWorld(t)
	params := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 1}
	constant := func([3]float64) (float64, bool) { return 2.0, true }
	base, err := BuildContinentDomainWithOptions(w, params, DomainOptions{
		SpacingKm: 1000,
		HeightAt:  constant,
	})
	if err != nil {
		t.Fatal(err)
	}
	n := len(base.Positions)
	dsDir := writeTestDownscaled(t, n, climate.HashPositions(base.Positions), 2.5)
	got, err := BuildContinentDomainWithOptions(w, params, DomainOptions{
		SpacingKm:            1000,
		HeightAt:             constant,
		DownscaledClimateDir: dsDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Inputs.Runoff) != n {
		t.Fatalf("Runoff has %d values, want %d", len(got.Inputs.Runoff), n)
	}
	for i, r := range got.Inputs.Runoff {
		if r != 2.5 {
			t.Fatalf("Runoff[%d] = %v, want 2.5 from the downscaled climate", i, r)
		}
	}

	// A downscaled artifact whose positions do not match the domain falls
	// back to the coarse climate grid when one is given...
	badDir := writeTestDownscaled(t, n, climate.HashPositions([][3]float64{{1, 0, 0}}), 9)
	climateDir := writeTestClimateGrid(t)
	fallback, err := BuildContinentDomainWithOptions(w, params, DomainOptions{
		SpacingKm:            1000,
		HeightAt:             constant,
		DownscaledClimateDir: badDir,
		ClimateDir:           climateDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range fallback.Inputs.Runoff {
		if math.Abs(r-1) > 1e-9 {
			t.Fatalf("fallback Runoff[%d] = %v, want 1 from the coarse climate grid", i, r)
		}
	}

	// ...and fails when there is nothing to fall back to.
	if _, err := BuildContinentDomainWithOptions(w, params, DomainOptions{
		SpacingKm:            1000,
		HeightAt:             constant,
		DownscaledClimateDir: badDir,
	}); err == nil || !strings.Contains(err.Error(), "does not match the domain") {
		t.Fatalf("mismatched downscaled climate error = %v, want a does-not-match error", err)
	}

	// A missing or corrupt artifact is an error, not a silent fallback.
	corruptDir := t.TempDir()
	if _, err := BuildContinentDomainWithOptions(w, params, DomainOptions{
		SpacingKm:            1000,
		HeightAt:             constant,
		DownscaledClimateDir: corruptDir,
		ClimateDir:           climateDir,
	}); err == nil || !strings.Contains(err.Error(), "read downscaled climate") {
		t.Fatalf("corrupt downscaled climate error = %v, want a read error", err)
	}
}

func TestResampleFieldToWorld(t *testing.T) {
	w := smallWorld(t)
	params := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 1}
	d, err := BuildContinentDomainWithOptions(w, params, DomainOptions{SpacingKm: 1000})
	if err != nil {
		t.Fatal(err)
	}
	const components = 2
	values := make([]float64, len(d.Positions)*components)
	for i := range values {
		values[i] = 3.25
	}
	got, err := d.ResampleFieldToWorld(w, values, components)
	if err != nil {
		t.Fatalf("ResampleFieldToWorld: %v", err)
	}
	if len(got) != w.NumSamples()*components {
		t.Fatalf("got %d values, want %d", len(got), w.NumSamples()*components)
	}
	for i, v := range got {
		if math.Abs(v-3.25) > 1e-12 {
			t.Fatalf("value %d = %v, want 3.25 for a constant field", i, v)
		}
	}
	if _, err := d.ResampleFieldToWorld(w, values[:len(values)-1], components); err == nil {
		t.Error("short field was accepted")
	}
	if _, err := d.ResampleFieldToWorld(w, values, 0); err == nil {
		t.Error("zero components was accepted")
	}
	if _, err := d.ResampleFieldToWorld(nil, values, components); err == nil {
		t.Error("nil domain was accepted")
	}
	if _, err := d.ResampleFieldToWorld(w, nil, components); err == nil {
		t.Error("nil world was accepted")
	}
}

func TestBuildContinentDomainWithOptions(t *testing.T) {
	w := smallWorld(t)
	params := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 1}
	constant := func([3]float64) (float64, bool) { return 2.0, true }

	d, err := BuildContinentDomainWithOptions(w, params, DomainOptions{
		SpacingKm: 1000,
		HeightAt:  constant,
	})
	if err != nil {
		t.Fatal(err)
	}
	n := len(d.Positions)
	if n == 0 || d.Mesh == nil {
		t.Fatalf("domain has %d positions and mesh %v", n, d.Mesh)
	}
	if d.HeightAttribute != yaee.AttrElevation {
		t.Errorf("HeightAttribute = %q, want %q", d.HeightAttribute, yaee.AttrElevation)
	}
	if len(d.Elevation) != n || len(d.Outlets) != n {
		t.Fatalf("elevation/outlets lengths = %d/%d, want %d", len(d.Elevation), len(d.Outlets), n)
	}
	// A constant positive HeightAt is land everywhere, including the
	// shoreline, so there are no outlets.
	for i, z := range d.Elevation {
		if z != 2.0 {
			t.Errorf("node %d has Elevation %v, want 2", i, z)
		}
		if d.Outlets[i] {
			t.Errorf("node %d is an outlet, want none with all-land height", i)
		}
	}
	if d.LandNodes != n {
		t.Errorf("LandNodes = %d, want %d", d.LandNodes, n)
	}
	if d.OutletNodes != 0 {
		t.Errorf("OutletNodes = %d, want 0", d.OutletNodes)
	}
	if d.Inputs.Runoff != nil {
		t.Errorf("Runoff = %v, want nil without a climate grid or runoff attribute", d.Inputs.Runoff)
	}

	// A height callback that returns a non-finite value is rejected.
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err := BuildContinentDomainWithOptions(w, params, DomainOptions{
			SpacingKm: 1000,
			HeightAt:  func([3]float64) (float64, bool) { return bad, true },
		})
		if err == nil {
			t.Errorf("HeightAt returning %v was accepted", bad)
		} else if !strings.HasPrefix(err.Error(), "erosion: ") {
			t.Errorf("HeightAt returning %v gave %q, want an erosion prefix", bad, err.Error())
		}
	}

	climateDir := writeTestClimateGrid(t)
	dClimate, err := BuildContinentDomainWithOptions(w, params, DomainOptions{
		SpacingKm:  1000,
		HeightAt:   constant,
		ClimateDir: climateDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	if dClimate.Inputs.Runoff == nil {
		t.Fatal("Runoff is nil with a climate grid")
	}
	if len(dClimate.Inputs.Runoff) != len(dClimate.Positions) {
		t.Fatalf("Runoff has %d values, want %d", len(dClimate.Inputs.Runoff), len(dClimate.Positions))
	}
	for i, r := range dClimate.Inputs.Runoff {
		if math.IsNaN(r) || math.IsInf(r, 0) || r <= 0 {
			t.Errorf("Runoff[%d] = %v, want finite and positive", i, r)
		}
		if math.Abs(r-1) > 1e-9 {
			t.Errorf("Runoff[%d] = %v, want 1 for a constant climate grid", i, r)
		}
	}

	// A runoff attribute takes precedence over the climate grid.
	runoff := make([]float64, w.NumSamples())
	for i := range runoff {
		runoff[i] = 2
	}
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: "test_runoff", Unit: "1", Type: yaee.Float64, Components: 1, Float64s: runoff,
	})
	attrParams := params
	attrParams.RunoffAttribute = "test_runoff"
	dAttr, err := BuildContinentDomainWithOptions(w, attrParams, DomainOptions{
		SpacingKm:  1000,
		HeightAt:   constant,
		ClimateDir: climateDir,
	})
	if err != nil {
		t.Fatal(err)
	}
	if dAttr.Inputs.Runoff == nil {
		t.Fatal("Runoff is nil with a runoff attribute")
	}
	for i, r := range dAttr.Inputs.Runoff {
		if math.Abs(r-2) > 1e-9 {
			t.Errorf("Runoff[%d] = %v, want the attribute's 2", i, r)
		}
	}

	// A missing climate grid returns an erosion-prefixed error.
	_, err = BuildContinentDomainWithOptions(w, params, DomainOptions{
		SpacingKm:  1000,
		HeightAt:   constant,
		ClimateDir: t.TempDir(),
	})
	if err == nil {
		t.Error("an empty climate directory was accepted")
	} else if !strings.HasPrefix(err.Error(), "erosion: ") {
		t.Errorf("climate read error %q lacks the erosion prefix", err.Error())
	}

	// BuildContinentDomain is the same as BuildContinentDomainWithOptions with
	// the default jitter.
	a, err := BuildContinentDomain(w, 1000, params)
	if err != nil {
		t.Fatal(err)
	}
	b, err := BuildContinentDomainWithOptions(w, params, DomainOptions{
		SpacingKm:      1000,
		JitterFraction: DefaultDomainJitterFraction,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("BuildContinentDomain differs from BuildContinentDomainWithOptions")
	}
}

func TestDomainJitterDeterministicAndSeeded(t *testing.T) {
	w := smallWorld(t)
	p := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 1}
	opts := DomainOptions{SpacingKm: 1000, JitterFraction: 0.25}

	a, err := BuildContinentDomainWithOptions(w, p, opts)
	if err != nil {
		t.Fatal(err)
	}
	b, err := BuildContinentDomainWithOptions(w, p, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a.Positions, b.Positions) {
		t.Error("same options gave different positions")
	}
	if a.JitterFraction != 0.25 {
		t.Errorf("JitterFraction = %v, want 0.25", a.JitterFraction)
	}
	if a.JitterSeed != w.Config.Seed {
		t.Errorf("JitterSeed = %d, want world seed %d", a.JitterSeed, w.Config.Seed)
	}

	salted := opts
	salted.Seed = 99
	c, err := BuildContinentDomainWithOptions(w, p, salted)
	if err != nil {
		t.Fatal(err)
	}
	if c.JitterSeed != w.Config.Seed^99 {
		t.Errorf("JitterSeed = %d, want %d", c.JitterSeed, w.Config.Seed^99)
	}
	if slices.Equal(a.Positions, c.Positions) {
		t.Error("a different jitter seed gave identical positions")
	}

	plain := opts
	plain.JitterFraction = 0
	d, err := BuildContinentDomainWithOptions(w, p, plain)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Equal(a.Positions, d.Positions) {
		t.Error("jitter 0 gave the same positions as jittered")
	}
	if d.JitterFraction != 0 {
		t.Errorf("JitterFraction = %v, want 0", d.JitterFraction)
	}
}

func TestJitteredFibonacciPoint(t *testing.T) {
	const n = 1000
	const maxAngle = 0.01
	rng := domainJitterRand(42, domainJitterLandStream)
	for i := 0; i < n; i++ {
		p := jitteredFibonacciPoint(i, n, maxAngle, rng)
		if math.Abs(p.Len()-1) > 1e-12 {
			t.Fatalf("point %d length = %v, want 1", i, p.Len())
		}
		if a := sphere.Angle(p, sphere.FibonacciPoint(i, n)); a > maxAngle+1e-12 {
			t.Fatalf("point %d moved %v rad, want at most %v", i, a, maxAngle)
		}
	}

	// The same seed and index give the same offset.
	for i := 0; i < 20; i++ {
		p := jitteredFibonacciPoint(i, n, maxAngle, domainJitterRand(42, domainJitterLandStream))
		q := jitteredFibonacciPoint(i, n, maxAngle, domainJitterRand(42, domainJitterLandStream))
		if p != q {
			t.Fatalf("point %d differs between runs: %v vs %v", i, p, q)
		}
	}

	// Zero jitter returns the exact Fibonacci point and draws nothing.
	rngA := domainJitterRand(7, domainJitterLandStream)
	rngB := domainJitterRand(7, domainJitterLandStream)
	exact := jitteredFibonacciPoint(123, n, 0, rngA)
	if exact != sphere.FibonacciPoint(123, n) {
		t.Errorf("zero jitter returned %v, want %v", exact, sphere.FibonacciPoint(123, n))
	}
	nextA := jitteredFibonacciPoint(124, n, maxAngle, rngA)
	nextB := jitteredFibonacciPoint(124, n, maxAngle, rngB)
	if nextA != nextB {
		t.Error("zero jitter consumed random draws")
	}
}

func TestBuildContinentDomainCoastBuffer(t *testing.T) {
	w := smallWorld(t)
	p := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 2}
	plain, err := BuildContinentDomainWithOptions(w, p, DomainOptions{SpacingKm: 1000})
	if err != nil {
		t.Fatal(err)
	}
	buffered, err := BuildContinentDomainWithOptions(w, p, DomainOptions{SpacingKm: 1000, CoastBufferKm: 300})
	if err != nil {
		t.Fatal(err)
	}
	if buffered.CoastBufferKm != 300 {
		t.Errorf("CoastBufferKm = %v, want 300", buffered.CoastBufferKm)
	}
	if buffered.BufferNodes <= 0 {
		t.Fatal("CoastBufferKm 300 added no buffer nodes")
	}
	if len(buffered.Positions) <= len(plain.Positions) {
		t.Fatalf("buffered domain has %d positions, plain has %d; want more", len(buffered.Positions), len(plain.Positions))
	}
	if buffered.LandNodes != plain.LandNodes {
		t.Errorf("LandNodes = %d, want %d; the buffer must not change land nodes", buffered.LandNodes, plain.LandNodes)
	}
	count := 0
	for i, b := range buffered.CoastBuffer {
		if !b {
			continue
		}
		count++
		if buffered.Elevation[i] > 0 {
			t.Errorf("buffer node %d has land elevation %v", i, buffered.Elevation[i])
		}
		if !buffered.Outlets[i] {
			t.Errorf("buffer node %d is not an outlet", i)
		}
	}
	if count != buffered.BufferNodes {
		t.Errorf("CoastBuffer true count = %d, BufferNodes = %d", count, buffered.BufferNodes)
	}
	wantArea := 4 * math.Pi * w.Config.Radius * w.Config.Radius
	total := 0.0
	for _, a := range buffered.Mesh.Area {
		total += a
	}
	if math.Abs(total-wantArea)/wantArea > 1e-9 {
		t.Errorf("buffered mesh area sum = %v, want %v", total, wantArea)
	}
	res, err := buffered.Run(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Elevation) != len(buffered.Positions) {
		t.Fatalf("result has %d elevations, want %d", len(res.Elevation), len(buffered.Positions))
	}

	// The buffer metadata survives the domain artifact round trip.
	dir := t.TempDir()
	if err := WriteDomainArtifact(dir, buffered, res, p); err != nil {
		t.Fatal(err)
	}
	artifact, err := ReadDomainArtifact(dir)
	if err != nil {
		t.Fatal(err)
	}
	if artifact.Domain.CoastBufferKm != 300 || artifact.Domain.BufferNodes != buffered.BufferNodes {
		t.Errorf("round-tripped buffer = %v km, %d nodes; want 300 km, %d nodes",
			artifact.Domain.CoastBufferKm, artifact.Domain.BufferNodes, buffered.BufferNodes)
	}
	for i := range buffered.CoastBuffer {
		if artifact.Domain.CoastBuffer[i] != buffered.CoastBuffer[i] {
			t.Fatalf("round-tripped CoastBuffer[%d] = %v, want %v", i, artifact.Domain.CoastBuffer[i], buffered.CoastBuffer[i])
		}
	}

	for _, bad := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := BuildContinentDomainWithOptions(w, p, DomainOptions{SpacingKm: 1000, CoastBufferKm: bad}); err == nil {
			t.Errorf("CoastBufferKm %v was accepted", bad)
		}
	}
	for _, bad := range []float64{-0.1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err := BuildContinentDomainWithOptions(w, p, DomainOptions{SpacingKm: 1000, JitterFraction: bad})
		if err == nil {
			t.Errorf("JitterFraction %v was accepted", bad)
		} else if !strings.HasPrefix(err.Error(), "erosion: ") {
			t.Errorf("JitterFraction %v error %q lacks the erosion prefix", bad, err.Error())
		}
	}
}
