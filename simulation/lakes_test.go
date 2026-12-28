// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
)

// addLakes appends filled_elevation and lake_depth attributes to a world.
func addLakes(w *yaee.World, filled, depth []float64) {
	w.Attributes = append(w.Attributes,
		yaee.Attribute{Name: AttrFilledElevation, Unit: "km", Type: yaee.Float64, Components: 1, Float64s: filled},
		yaee.Attribute{Name: AttrLakeDepth, Unit: "km", Type: yaee.Float64, Components: 1, Float64s: depth},
	)
}

func TestNewLakeMap(t *testing.T) {
	w := smallWorld(t)
	n := w.NumSamples()
	height := elevationValues(w)
	land := landSampleIndices(w)
	if len(land) < 3 {
		t.Fatalf("the small world has only %d land samples", len(land))
	}
	filled := make([]float64, n)
	depth := make([]float64, n)
	for i := range filled {
		filled[i] = height[i]
	}
	// Two land samples are lakes above the threshold, one land sample is a
	// shallow wet spot below it, and a sea sample has a high depth that must
	// be ignored.
	l0, l1, l2 := land[0], land[1], land[2]
	depth[l0] = 0.5
	filled[l0] = height[l0] + 0.5
	depth[l1] = 0.2
	filled[l1] = height[l1] + 0.2
	depth[l2] = 0.005
	filled[l2] = height[l2] + 0.005
	for i, z := range height {
		if z <= 0 {
			depth[i] = 9
			filled[i] = z + 9
			break
		}
	}
	addLakes(w, filled, depth)

	lm, err := NewLakeMap(w, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if lm.Samples != n || lm.MinDepthKm != 0.1 {
		t.Fatalf("lake map header = samples %d min depth %v", lm.Samples, lm.MinDepthKm)
	}
	if lm.LandSamples != len(land) {
		t.Fatalf("LandSamples = %d, want %d", lm.LandSamples, len(land))
	}
	if lm.LakeSamples != 2 || len(lm.Segments) != 2 {
		t.Fatalf("LakeSamples = %d, segments = %d, want 2", lm.LakeSamples, len(lm.Segments))
	}
	if lm.MaxDepthKm != 0.5 {
		t.Fatalf("MaxDepthKm = %v, want 0.5", lm.MaxDepthKm)
	}
	for i, seg := range lm.Segments {
		if i > 0 && lm.Segments[i-1].Sample >= seg.Sample {
			t.Fatalf("lake segments are not in sample order: %d then %d", lm.Segments[i-1].Sample, seg.Sample)
		}
		if seg.DepthKm < 0.1 {
			t.Fatalf("segment %d below threshold: %v", seg.Sample, seg.DepthKm)
		}
		if seg.ElevationKm <= 0 {
			t.Fatalf("segment %d is not on land: elevation %v", seg.Sample, seg.ElevationKm)
		}
		if seg.SurfaceElevationKm < seg.ElevationKm {
			t.Fatalf("segment %d surface %v below floor %v", seg.Sample, seg.SurfaceElevationKm, seg.ElevationKm)
		}
		wantLat, wantLon := latLonOf(w.Positions[seg.Sample])
		if seg.LatDeg != wantLat || seg.LonDeg != wantLon {
			t.Fatalf("segment %d at %v,%v, want %v,%v", seg.Sample, seg.LatDeg, seg.LonDeg, wantLat, wantLon)
		}
		if seg.Sample == l0 && seg.SurfaceElevationKm != height[l0]+0.5 {
			t.Fatalf("segment %d surface = %v, want %v", seg.Sample, seg.SurfaceElevationKm, height[l0]+0.5)
		}
	}

	// Without filled_elevation, the surface comes from elevation + depth.
	w2 := smallWorld(t)
	depth2 := make([]float64, w2.NumSamples())
	depth2[landSampleIndices(w2)[0]] = 0.4
	w2.Attributes = append(w2.Attributes, yaee.Attribute{Name: AttrLakeDepth, Unit: "km", Type: yaee.Float64, Components: 1, Float64s: depth2})
	lm2, err := NewLakeMap(w2, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if len(lm2.Segments) != 1 {
		t.Fatalf("lake segments without filled_elevation = %d, want 1", len(lm2.Segments))
	}
	seg := lm2.Segments[0]
	if seg.SurfaceElevationKm != seg.ElevationKm+0.4 {
		t.Fatalf("derived surface = %v, want %v", seg.SurfaceElevationKm, seg.ElevationKm+0.4)
	}

	again, err := NewLakeMap(w, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(mustJSON(t, lm), mustJSON(t, again)) {
		t.Fatal("two lake maps of the same world differ")
	}
}

func TestNewLakeMapErrors(t *testing.T) {
	w := smallWorld(t)
	if _, err := NewLakeMap(w, 0.1); !errors.Is(err, ErrNoLakeData) || !strings.Contains(err.Error(), AttrLakeDepth) {
		t.Fatalf("no lake_depth: err = %v, want ErrNoLakeData naming lake_depth", err)
	}
	if _, err := NewLakeMap(nil, 0.1); !errors.Is(err, ErrNoWorld) {
		t.Fatalf("nil world: err = %v, want ErrNoWorld", err)
	}

	badThreshold := smallWorld(t)
	n := badThreshold.NumSamples()
	addLakes(badThreshold, make([]float64, n), make([]float64, n))
	if _, err := NewLakeMap(badThreshold, 0); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("zero threshold: err = %v, want ErrInvalidConfig", err)
	}

	negative := smallWorld(t)
	badDepth := make([]float64, n)
	badDepth[0] = -0.1
	addLakes(negative, make([]float64, n), badDepth)
	if _, err := NewLakeMap(negative, 0.1); !errors.Is(err, ErrInvalidLakeData) {
		t.Fatalf("negative lake_depth: err = %v, want ErrInvalidLakeData", err)
	}

	nanDepth := smallWorld(t)
	nan := make([]float64, n)
	nan[0] = math.NaN()
	addLakes(nanDepth, make([]float64, n), nan)
	if _, err := NewLakeMap(nanDepth, 0.1); !errors.Is(err, ErrInvalidLakeData) {
		t.Fatalf("NaN lake_depth: err = %v, want ErrInvalidLakeData", err)
	}

	badFilled := smallWorld(t)
	addLakes(badFilled, make([]float64, n-1), make([]float64, n))
	if _, err := NewLakeMap(badFilled, 0.1); !errors.Is(err, ErrInvalidLakeData) {
		t.Fatalf("wrong filled_elevation length: err = %v, want ErrInvalidLakeData", err)
	}
}

func TestSubstrateReadsLakes(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.CellDegrees = 30
	cfg.MaxSettlements = 0
	cfg.MinimumCapacity = 0
	cfg.CarryingCapacityPerKm2 = 0.001
	cfg.LakeMinDepthKm = 0.1

	base, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if base.LakeDepthAttribute != "" || base.FilledElevationAttribute != "" {
		t.Fatalf("a world without lakes reports attributes %q/%q", base.FilledElevationAttribute, base.LakeDepthAttribute)
	}
	for _, c := range base.Cells {
		if c.LakeSamples != 0 || c.LakeShare != 0 || c.MaxLakeDepthKm != 0 {
			t.Fatalf("a world without lakes has lake fields: %+v", c)
		}
	}

	n := w.NumSamples()
	height := elevationValues(w)
	land := landSampleIndices(w)
	filled := make([]float64, n)
	depth := make([]float64, n)
	for i := range filled {
		filled[i] = height[i]
	}
	wantLakes := 0
	for k, idx := range land {
		if k%5 == 0 {
			depth[idx] = 0.4
			filled[idx] = height[idx] + 0.4
			wantLakes++
		}
	}
	addLakes(w, filled, depth)

	sub, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if sub.FilledElevationAttribute != AttrFilledElevation || sub.LakeDepthAttribute != AttrLakeDepth {
		t.Fatalf("attributes = %q/%q, want filled_elevation/lake_depth", sub.FilledElevationAttribute, sub.LakeDepthAttribute)
	}
	if sub.LakeMinDepthKm != 0.1 {
		t.Fatalf("lake threshold = %v, want 0.1", sub.LakeMinDepthKm)
	}
	totalLakes := 0
	improved := false
	for i, c := range sub.Cells {
		totalLakes += c.LakeSamples
		if c.LandSamples > 0 && c.LakeSamples > 0 {
			if c.Freshwater != 1 {
				t.Fatalf("lake cell %d freshwater = %v, want 1", c.Index, c.Freshwater)
			}
			if c.MaxLakeDepthKm < 0.4-1e-12 {
				t.Fatalf("lake cell %d max depth = %v, want 0.4", c.Index, c.MaxLakeDepthKm)
			}
			if c.Capacity > base.Cells[i].Capacity {
				improved = true
			}
		}
	}
	if totalLakes != wantLakes {
		t.Fatalf("cells hold %d lake samples, want %d", totalLakes, wantLakes)
	}
	if wantLakes > 0 && !improved {
		t.Fatal("no lake cell had a higher carrying capacity than without lakes")
	}
	if sub.Hash == base.Hash {
		t.Fatal("adding lakes did not change the substrate hash")
	}
	if sub.DrainageAttribute != "" {
		t.Fatalf("lake-only world reports drainage attribute %q", sub.DrainageAttribute)
	}

	// A simulation on the lake world is deterministic and round-trips.
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	eng2, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	a, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	b, err := eng2.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("two lake-world simulations with the same seed differ")
	}
	loaded, err := Read(bytes.NewReader(a))
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Substrate().LakeDepthAttribute != AttrLakeDepth || loaded.Substrate().Hash != sub.Hash {
		t.Fatal("lake substrate did not survive the artifact round trip")
	}

	// Depths below the threshold create no lake samples and leave the water
	// factor at precipitation.
	shallow := smallWorld(t)
	shallowDepth := make([]float64, shallow.NumSamples())
	for i := range shallowDepth {
		shallowDepth[i] = 0.001
	}
	addLakes(shallow, append([]float64(nil), elevationValues(shallow)...), shallowDepth)
	shallowSub, err := NewSubstrate(shallow, cfg)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range shallowSub.Cells {
		if c.LakeSamples != 0 || c.Freshwater > 1 || c.Freshwater < 0 {
			t.Fatalf("shallow lake cell %d = lake samples %d freshwater %v", c.Index, c.LakeSamples, c.Freshwater)
		}
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestSubstrateLakesDoNotBreakSimulation checks a run with lakes produces
// valid state and events.
func TestSubstrateLakesDoNotBreakSimulation(t *testing.T) {
	w := smallWorld(t)
	n := w.NumSamples()
	height := elevationValues(w)
	filled := make([]float64, n)
	depth := make([]float64, n)
	for i := range filled {
		filled[i] = height[i]
	}
	for _, idx := range landSampleIndices(w) {
		depth[idx] = 0.2
		filled[idx] = height[idx] + 0.2
	}
	addLakes(w, filled, depth)
	cfg := testConfig()
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Advance(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	if eng.Now() != 10*Time(cfg.StepDays) {
		t.Fatalf("Now = %d, want %d", eng.Now(), 10*Time(cfg.StepDays))
	}
}
