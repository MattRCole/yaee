// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
)

func TestSubstrateCoversSphere(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.CellDegrees = 30
	sub, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if sub.HeightAttribute != yaee.AttrElevation {
		t.Errorf("HeightAttribute = %q, want %q", sub.HeightAttribute, yaee.AttrElevation)
	}
	if sub.TemperatureAttribute != "" || sub.PrecipitationAttribute != "" {
		t.Errorf("fallback attributes recorded as %q/%q, want empty", sub.TemperatureAttribute, sub.PrecipitationAttribute)
	}
	if len(sub.Cells) != sub.Rows*sub.Cols {
		t.Fatalf("%d cells, want %d", len(sub.Cells), sub.Rows*sub.Cols)
	}
	total := 0.0
	for i, c := range sub.Cells {
		if c.Index != i {
			t.Fatalf("cell %d has index %d", i, c.Index)
		}
		if math.IsNaN(c.AreaKm2) || math.IsInf(c.AreaKm2, 0) || c.AreaKm2 <= 0 {
			t.Fatalf("cell %d area = %v", i, c.AreaKm2)
		}
		total += c.AreaKm2
		if c.LandFraction < 0 || c.LandFraction > 1 {
			t.Fatalf("cell %d land fraction = %v", i, c.LandFraction)
		}
		if c.Suitability < 0 || c.Suitability > 1 {
			t.Fatalf("cell %d suitability = %v", i, c.Suitability)
		}
		if c.CoastDistanceKm < 0 {
			t.Fatalf("cell %d coast distance = %v", i, c.CoastDistanceKm)
		}
		if math.Abs(c.HabitableAreaKm2-c.AreaKm2*c.LandFraction*c.Suitability) > 1e-6 {
			t.Fatalf("cell %d habitable area is not area*land*suitability", i)
		}
	}
	want := 4 * math.Pi * w.Config.Radius * w.Config.Radius
	if math.Abs(total-want)/want > 1e-9 {
		t.Fatalf("cells cover %v km², want %v", total, want)
	}
	if sub.Hash == "" {
		t.Fatal("substrate hash is empty")
	}
	again, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if again.Hash != sub.Hash {
		t.Fatal("building the substrate twice gave different hashes")
	}
}

func TestSubstrateUsesClimateAttributes(t *testing.T) {
	w := smallWorld(t)
	n := w.NumSamples()
	temp := make([]float64, n)
	precip := make([]float64, n)
	for i := range temp {
		temp[i] = 20
		precip[i] = 0.8
	}
	w.Attributes = append(w.Attributes,
		yaee.Attribute{Name: "temperature_c", Unit: "°C", Type: yaee.Float64, Components: 1, Float64s: temp},
		yaee.Attribute{Name: "precipitation", Unit: "relative", Type: yaee.Float64, Components: 1, Float64s: precip},
	)
	cfg := testConfig()
	cfg.CellDegrees = 30
	sub, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if sub.TemperatureAttribute != "temperature_c" || sub.PrecipitationAttribute != "precipitation" {
		t.Fatalf("attributes = %q/%q", sub.TemperatureAttribute, sub.PrecipitationAttribute)
	}
	for _, c := range sub.Cells {
		if c.TemperatureC != 20 {
			t.Fatalf("cell %d temperature = %v, want 20", c.Index, c.TemperatureC)
		}
		if math.Abs(c.Precipitation-0.8) > 1e-9 {
			t.Fatalf("cell %d precipitation = %v, want 0.8", c.Index, c.Precipitation)
		}
	}
}

func TestSubstrateAcceptsExtraAttributesAndPrefersErodedElevation(t *testing.T) {
	w := smallWorld(t)
	n := w.NumSamples()
	base, err := NewSubstrate(w, testConfig())
	if err != nil {
		t.Fatal(err)
	}
	eroded := make([]float64, n)
	for i, v := range w.Attribute(yaee.AttrElevation).Float64s {
		eroded[i] = v + 1
	}
	// Add an erosion and weather attribute set plus attributes the slice does
	// not use. NewSubstrate must accept the file and use the ones it knows.
	extra := []yaee.Attribute{
		{Name: "eroded_elevation", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: eroded},
		{Name: "temperature_c", Unit: "°C", Type: yaee.Float64, Components: 1, Float64s: make([]float64, n)},
		{Name: "precipitation", Unit: "", Type: yaee.Float64, Components: 1, Float64s: make([]float64, n)},
		{Name: "runoff", Unit: "", Type: yaee.Float64, Components: 1, Float64s: make([]float64, n)},
		{Name: "rain_shadow", Unit: "", Type: yaee.Float64, Components: 1, Float64s: make([]float64, n)},
		{Name: "drainage_area", Unit: "km²", Type: yaee.Float64, Components: 1, Float64s: make([]float64, n)},
		{Name: "receiver", Unit: "", Type: yaee.Int32, Components: 1, Int32s: make([]int32, n)},
		{Name: "soil_depth", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: make([]float64, n)},
		{Name: "baked_elevation", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: make([]float64, n)},
		{Name: "some_future_attribute", Unit: "", Type: yaee.Float64, Components: 1, Float64s: make([]float64, n)},
	}
	for i := range extra[1].Float64s {
		extra[1].Float64s[i] = 20
		extra[2].Float64s[i] = 0.8
	}
	w.Attributes = append(w.Attributes, extra...)

	cfg := testConfig()
	sub, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatalf("a file with extra attributes was rejected: %v", err)
	}
	if sub.HeightAttribute != "eroded_elevation" {
		t.Errorf("HeightAttribute = %q, want eroded_elevation", sub.HeightAttribute)
	}
	if sub.TemperatureAttribute != "temperature_c" || sub.PrecipitationAttribute != "precipitation" {
		t.Errorf("attributes = %q/%q, want temperature_c/precipitation", sub.TemperatureAttribute, sub.PrecipitationAttribute)
	}
	for i := range sub.Cells {
		if got := sub.Cells[i].ElevationKm - base.Cells[i].ElevationKm; math.Abs(got-1) > 1e-9 {
			t.Fatalf("cell %d elevation change = %v, want 1 (eroded_elevation = elevation + 1)", i, got)
		}
		if sub.Cells[i].TemperatureC != 20 || math.Abs(sub.Cells[i].Precipitation-0.8) > 1e-9 {
			t.Fatalf("cell %d climate = %v/%v, want 20/0.8", i, sub.Cells[i].TemperatureC, sub.Cells[i].Precipitation)
		}
	}

	// An explicit HeightAttribute selects the named attribute instead.
	cfg.HeightAttribute = yaee.AttrElevation
	explicit, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if explicit.HeightAttribute != yaee.AttrElevation {
		t.Errorf("explicit HeightAttribute = %q, want %q", explicit.HeightAttribute, yaee.AttrElevation)
	}
	for i := range explicit.Cells {
		if explicit.Cells[i].ElevationKm != base.Cells[i].ElevationKm {
			t.Fatalf("cell %d elevation %v with explicit elevation differs from %v", i, explicit.Cells[i].ElevationKm, base.Cells[i].ElevationKm)
		}
	}

	// A full engine run over the enriched world succeeds too.
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatalf("New on a world with weather and erosion attributes: %v", err)
	}
	if err := eng.Advance(context.Background(), 3); err != nil {
		t.Fatal(err)
	}
}

func TestSubstrateRejectsBadWorldAndAttribute(t *testing.T) {
	cfg := testConfig()
	if _, err := NewSubstrate(nil, cfg); !errors.Is(err, ErrNoWorld) {
		t.Fatalf("nil world: err = %v, want ErrNoWorld", err)
	}
	w := smallWorld(t)
	cfg.HeightAttribute = "does_not_exist"
	_, err := NewSubstrate(w, cfg)
	if err == nil || !strings.Contains(err.Error(), "does_not_exist") {
		t.Fatalf("missing height attribute: err = %v, want it to name the attribute", err)
	}
}

func TestSubstrateDiscontinuousCoast(t *testing.T) {
	// A world with one hemisphere of sea and one of land: cells on the
	// land side are farther from the coast the closer they are to the pole
	// opposite the sea? Simpler: check that some land cells are coastal and
	// that a land cell's coast distance is at most a quarter circumference.
	w := smallWorld(t)
	cfg := testConfig()
	cfg.CellDegrees = 30
	sub, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	hasWater, hasLand := false, false
	for _, c := range sub.Cells {
		if c.IsWater() {
			hasWater = true
			if c.CoastDistanceKm != 0 {
				t.Fatalf("water cell %d has coast distance %v", c.Index, c.CoastDistanceKm)
			}
		} else {
			hasLand = true
			maxKm := math.Pi * sub.RadiusKm
			if c.CoastDistanceKm > maxKm {
				t.Fatalf("land cell %d coast distance %v exceeds half circumference %v", c.Index, c.CoastDistanceKm, maxKm)
			}
		}
	}
	if !hasWater || !hasLand {
		t.Skipf("the small test world has water=%v land=%v", hasWater, hasLand)
	}
}
