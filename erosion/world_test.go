// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"context"
	"math"
	"testing"

	"github.com/mattrcole/yaee"
)

func smallWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.Seed = 1
	cfg.SampleSpacing = 2000
	cfg.Plates = 4
	cfg.Duration = 0
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestRunWorld(t *testing.T) {
	w := smallWorld(t)
	n := w.NumSamples()
	res, err := Run(context.Background(), w, Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Elevation) != n || len(res.Receiver) != n || len(res.DrainageArea) != n {
		t.Fatalf("got %d elevations, %d receivers, %d areas; want %d each",
			len(res.Elevation), len(res.Receiver), len(res.DrainageArea), n)
	}
	for i := 0; i < n; i++ {
		if math.IsNaN(res.Elevation[i]) || math.IsInf(res.Elevation[i], 0) {
			t.Fatalf("elevation %d is not finite: %v", i, res.Elevation[i])
		}
		if res.DrainageArea[i] <= 0 {
			t.Fatalf("drainage area %d = %v, want positive", i, res.DrainageArea[i])
		}
		if r := res.Receiver[i]; r < -1 || int(r) >= n {
			t.Fatalf("receiver %d = %d is out of range", i, r)
		}
		steps := 0
		for v := int32(i); v >= 0; v = res.Receiver[v] {
			steps++
			if steps > n {
				t.Fatalf("sample %d drains in a cycle", i)
			}
		}
	}
	total := 0.0
	for i, r := range res.Receiver {
		if r < 0 {
			total += res.DrainageArea[i]
		}
	}
	want := 4 * math.Pi * w.Config.Radius * w.Config.Radius
	if math.Abs(total-want)/want > 1e-12 {
		t.Errorf("outlets hold %v km², want %v", total, want)
	}
}

func TestRunDoesNotChangeWorld(t *testing.T) {
	w := smallWorld(t)
	before := append([]float64(nil), w.Attribute(yaee.AttrElevation).Float64s...)
	if _, err := Run(context.Background(), w, Params{K: 0.01, M: 0.5, Dt: 2, Steps: 2}); err != nil {
		t.Fatal(err)
	}
	after := w.Attribute(yaee.AttrElevation).Float64s
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("Run changed elevation %d from %v to %v", i, before[i], after[i])
		}
	}
}

func TestRunRockFactors(t *testing.T) {
	w := smallWorld(t)
	before := append([]float64(nil), w.Attribute(yaee.AttrElevation).Float64s...)
	res, err := Run(context.Background(), w, Params{
		K: 0.01, M: 0.5, Dt: 2, Steps: 3,
		RockFactors: []float64{0, 0, 0, 0},
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := range before {
		if res.Elevation[i] != before[i] {
			t.Fatalf("rock factor 0 changed elevation %d from %v to %v", i, before[i], res.Elevation[i])
		}
	}
}

func TestRunRunoffAllOne(t *testing.T) {
	w := smallWorld(t)
	params := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3}
	without, err := Run(context.Background(), w, params)
	if err != nil {
		t.Fatal(err)
	}
	runoff := make([]float64, w.NumSamples())
	for i := range runoff {
		runoff[i] = 1
	}
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: "runoff", Type: yaee.Float64, Components: 1, Float64s: runoff,
	})
	params.RunoffAttribute = "runoff"
	with, err := Run(context.Background(), w, params)
	if err != nil {
		t.Fatal(err)
	}
	for i := range without.Elevation {
		if with.Elevation[i] != without.Elevation[i] {
			t.Fatalf("runoff 1 changed elevation %d: %v vs %v", i, with.Elevation[i], without.Elevation[i])
		}
	}
}

func TestRunProcessBudgets(t *testing.T) {
	w := smallWorld(t)
	initial := append([]float64(nil), w.Attribute(yaee.AttrElevation).Float64s...)
	res, err := Run(context.Background(), w, Params{
		K: 0.01, M: 0.5, Dt: 2, Steps: 3,
		Diffusion: 10, SoilDiffusion: 10, SoilDecayDepth: 0.5, SoilProduction: 0.001,
		TransportLength: 200,
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := range initial {
		sediment := 0.0
		if res.Sediment != nil {
			sediment = res.Sediment[i]
		}
		got := res.Elevation[i] - initial[i]
		want := -res.FluvialErosion[i] + sediment + res.HillslopeChange[i] + res.SoilChange[i]
		if math.Abs(got-want) > 1e-8 {
			t.Fatalf("sample %d: surface changed %v but the processes sum to %v", i, got, want)
		}
	}
}

func TestRunSoil(t *testing.T) {
	w := smallWorld(t)
	res, err := Run(context.Background(), w, Params{
		K: 0.01, M: 0.5, Dt: 2, Steps: 3,
		SoilDiffusion: 10, SoilDecayDepth: 0.5, SoilProduction: 0.001,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Soil) != w.NumSamples() {
		t.Fatalf("%d soil values, want %d", len(res.Soil), w.NumSamples())
	}
	for i, v := range res.Soil {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("soil %d = %v", i, v)
		}
	}
	res.AddTo(w)
	if w.Attribute(AttrSoilDepth) == nil {
		t.Error("AddTo did not write soil_depth")
	}
}

func TestRunSoilNeedsDecayDepth(t *testing.T) {
	w := smallWorld(t)
	if _, err := Run(context.Background(), w, Params{Dt: 2, Steps: 1, SoilProduction: 1}); err == nil {
		t.Error("soil production with no decay depth was accepted")
	}
}

func TestRunCancelled(t *testing.T) {
	w := smallWorld(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Run(ctx, w, Params{K: 0.01, Dt: 2, Steps: 2}); err != context.Canceled {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestUpliftField(t *testing.T) {
	w := smallWorld(t)
	attr := w.Attribute(yaee.AttrUplift)
	if attr == nil {
		t.Fatal("the world has no uplift attribute")
	}
	field, err := upliftField(w, yaee.AttrUplift, 2)
	if err != nil {
		t.Fatal(err)
	}
	for i := range field {
		if field[i] != 2*attr.Float64s[i] {
			t.Fatalf("uplift %d = %v, want %v", i, field[i], 2*attr.Float64s[i])
		}
	}
	if _, err := upliftField(w, "missing", 1); err == nil {
		t.Error("a missing uplift attribute was accepted")
	}
	if _, err := upliftField(w, yaee.AttrUplift, -1); err == nil {
		t.Error("a negative uplift scale was accepted")
	}
}

func TestRunUpliftAttribute(t *testing.T) {
	w := smallWorld(t)
	for i := range w.Attribute(yaee.AttrUplift).Float64s {
		w.Attribute(yaee.AttrUplift).Float64s[i] = 0.01
	}
	initial := append([]float64(nil), w.Attribute(yaee.AttrElevation).Float64s...)
	res, err := Run(context.Background(), w, Params{
		K: 0, Dt: 1, Steps: 1, UpliftAttribute: yaee.AttrUplift, UpliftScale: 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := range initial {
		if res.Elevation[i] != initial[i] {
			t.Fatalf("scale 0 changed elevation %d from %v to %v", i, initial[i], res.Elevation[i])
		}
	}

	res, err = Run(context.Background(), w, Params{
		K: 0, Dt: 1, Steps: 1, UpliftAttribute: yaee.AttrUplift, UpliftScale: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	raised := false
	for i := range initial {
		if res.Elevation[i] < initial[i] {
			t.Fatalf("uplift lowered sample %d from %v to %v", i, initial[i], res.Elevation[i])
		}
		if res.Elevation[i] > initial[i] {
			raised = true
		}
	}
	if !raised {
		t.Error("no sample rose with the uplift attribute")
	}
}

func TestRunHeightAttribute(t *testing.T) {
	w := smallWorld(t)
	elevation := w.Attribute(yaee.AttrElevation)
	custom := append([]float64(nil), elevation.Float64s...)
	for i := range custom {
		custom[i] += 1
	}
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: "custom_height", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: custom,
	})
	res, err := Run(context.Background(), w, Params{
		K: 0, Dt: 1, Steps: 1, HeightAttribute: "custom_height",
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := range custom {
		if res.Elevation[i] != custom[i] {
			t.Fatalf("sample %d: %v, want the custom height %v", i, res.Elevation[i], custom[i])
		}
	}
	if _, err := Run(context.Background(), w, Params{HeightAttribute: "missing"}); err == nil {
		t.Error("a missing height attribute was accepted")
	}
}
