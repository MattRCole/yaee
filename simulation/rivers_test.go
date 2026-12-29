// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
)

// addHydrology appends drainage_area and receiver attributes to a world.
func addHydrology(w *yaee.World, drainage []float64, receiver []int32) {
	w.Attributes = append(w.Attributes,
		yaee.Attribute{Name: AttrDrainageArea, Unit: "km²", Type: yaee.Float64, Components: 1, Float64s: drainage},
		yaee.Attribute{Name: AttrReceiver, Unit: "", Type: yaee.Int32, Components: 1, Int32s: receiver},
	)
}

// landSamples returns the indices of samples above sea level.
func landSampleIndices(w *yaee.World) []int {
	height := elevationValues(w)
	var out []int
	for i, z := range height {
		if z > 0 {
			out = append(out, i)
		}
	}
	return out
}

func TestNewRiverMap(t *testing.T) {
	w := smallWorld(t)
	n := w.NumSamples()
	land := landSampleIndices(w)
	if len(land) < 4 {
		t.Fatalf("the small world has only %d land samples", len(land))
	}
	drainage := make([]float64, n)
	receiver := make([]int32, n)
	for i := range receiver {
		receiver[i] = -1
	}
	// Four land samples form a small tree: land[0] -> land[1],
	// land[3] -> land[1], land[1] -> land[2], land[2] -> outlet.
	l0, l1, l2, l3 := land[0], land[1], land[2], land[3]
	drainage[l0] = 5000
	drainage[l3] = 5000
	drainage[l1] = 5000
	drainage[l2] = 5000
	receiver[l0] = int32(l1)
	receiver[l3] = int32(l1)
	receiver[l1] = int32(l2)
	receiver[l2] = -1
	// A sea sample with high drainage is not a river sample.
	height := elevationValues(w)
	for i, z := range height {
		if z <= 0 {
			drainage[i] = 999999
			break
		}
	}
	// Another land sample below the threshold.
	for _, li := range land[4:] {
		drainage[li] = 500
		break
	}
	addHydrology(w, drainage, receiver)

	rm, err := NewRiverMap(w, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if rm.Samples != n || rm.MinDrainageKm2 != 1000 {
		t.Fatalf("map header = samples %d threshold %v", rm.Samples, rm.MinDrainageKm2)
	}
	if rm.LandSamples != len(land) {
		t.Fatalf("LandSamples = %d, want %d", rm.LandSamples, len(land))
	}
	if rm.RiverSamples != 4 || len(rm.Segments) != 4 {
		t.Fatalf("RiverSamples = %d, segments = %d, want 4", rm.RiverSamples, len(rm.Segments))
	}
	orders := map[int]int{}
	for i, seg := range rm.Segments {
		if i > 0 && rm.Segments[i-1].Sample >= seg.Sample {
			t.Fatalf("segments are not in sample order: %d then %d", rm.Segments[i-1].Sample, seg.Sample)
		}
		if seg.DrainageAreaKm2 < 1000 {
			t.Fatalf("segment %d below threshold: %v", seg.Sample, seg.DrainageAreaKm2)
		}
		if height[seg.Sample] <= 0 {
			t.Fatalf("sea sample %d is a river segment", seg.Sample)
		}
		orders[seg.Sample] = seg.StrahlerOrder
	}
	if orders[l0] != 1 || orders[l3] != 1 {
		t.Fatalf("headwater orders = %d, %d, want 1, 1", orders[l0], orders[l3])
	}
	if orders[l1] != 2 || orders[l2] != 2 {
		t.Fatalf("confluence orders = %d, %d, want 2, 2", orders[l1], orders[l2])
	}
	for _, seg := range rm.Segments {
		if seg.Sample == l0 {
			if seg.ReceiverSample != l1 {
				t.Fatalf("l0 receiver = %d, want %d", seg.ReceiverSample, l1)
			}
			lat, lon := latLonOf(w.Positions[l1])
			if seg.ReceiverLatDeg != lat || seg.ReceiverLonDeg != lon {
				t.Fatalf("l0 receiver position = %v,%v, want %v,%v", seg.ReceiverLatDeg, seg.ReceiverLonDeg, lat, lon)
			}
		}
		if seg.Sample == l2 && seg.ReceiverSample != -1 {
			t.Fatalf("outlet sample has receiver %d, want -1", seg.ReceiverSample)
		}
		if seg.Sample == l2 && (seg.ReceiverLatDeg != 0 || seg.ReceiverLonDeg != 0) {
			t.Fatalf("outlet receiver position = %v,%v, want 0,0", seg.ReceiverLatDeg, seg.ReceiverLonDeg)
		}
	}

	again, err := NewRiverMap(w, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rm, again) {
		t.Fatal("two river maps of the same world differ")
	}
}

func TestStrahlerOrders(t *testing.T) {
	cases := []struct {
		name     string
		receiver []int32
		want     []int
	}{
		// A receiver's order is its largest donor order, plus one only when
		// two or more donors share that largest order. It must not depend on
		// the order in which donors are processed.
		{
			name:     "mixed orders with lower-order donors first",
			receiver: []int32{2, 2, 4, 4, -1, 4},
			want:     []int{1, 1, 2, 1, 2, 1},
		},
		{
			name:     "two donors at the largest order",
			receiver: []int32{2, 2, 7, 5, 5, 7, 7, -1},
			want:     []int{1, 1, 2, 1, 1, 2, 1, 3},
		},
		{
			name:     "nested equal confluences",
			receiver: []int32{2, 2, 6, 5, 5, 6, 7, -1},
			want:     []int{1, 1, 2, 1, 1, 2, 3, 3},
		},
		{
			name:     "single channel stays order one",
			receiver: []int32{1, 2, 3, -1},
			want:     []int{1, 1, 1, 1},
		},
		{
			name:     "three lower donors before a higher donor",
			receiver: []int32{3, 3, 3, 6, 6, 6, -1},
			want:     []int{1, 1, 1, 2, 1, 1, 2},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := strahlerOrders(tc.receiver)
			if err != nil {
				t.Fatalf("strahlerOrders(%v) error: %v", tc.receiver, err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("strahlerOrders(%v) = %v, want %v", tc.receiver, got, tc.want)
			}
		})
	}

	if _, err := strahlerOrders([]int32{1, 0}); !errors.Is(err, ErrInvalidRiverData) {
		t.Fatalf("cycle: err = %v, want ErrInvalidRiverData", err)
	}
}

func TestNewRiverMapErrors(t *testing.T) {
	w := smallWorld(t)
	if _, err := NewRiverMap(w, 1000); !errors.Is(err, ErrNoRiverData) || !strings.Contains(err.Error(), AttrDrainageArea) {
		t.Fatalf("no drainage attribute: err = %v, want ErrNoRiverData naming drainage_area", err)
	}
	n := w.NumSamples()
	drainage := make([]float64, n)
	receiver := make([]int32, n)
	for i := range receiver {
		receiver[i] = -1
	}
	w.Attributes = append(w.Attributes, yaee.Attribute{Name: AttrDrainageArea, Unit: "km²", Type: yaee.Float64, Components: 1, Float64s: drainage})
	if _, err := NewRiverMap(w, 1000); !errors.Is(err, ErrNoRiverData) || !strings.Contains(err.Error(), AttrReceiver) {
		t.Fatalf("no receiver attribute: err = %v, want ErrNoRiverData naming receiver", err)
	}
	addHydrology(w, drainage, receiver)
	if _, err := NewRiverMap(w, 0); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("zero threshold: err = %v, want ErrInvalidConfig", err)
	}

	// Out-of-range receiver.
	bad := smallWorld(t)
	d := make([]float64, bad.NumSamples())
	r := make([]int32, bad.NumSamples())
	for i := range r {
		r[i] = -1
	}
	r[0] = int32(bad.NumSamples())
	addHydrology(bad, d, r)
	if _, err := NewRiverMap(bad, 1000); !errors.Is(err, ErrInvalidRiverData) {
		t.Fatalf("bad receiver: err = %v, want ErrInvalidRiverData", err)
	}

	// Receiver cycle between two samples that otherwise have no outlet.
	cyclic := smallWorld(t)
	dc := make([]float64, cyclic.NumSamples())
	rc := make([]int32, cyclic.NumSamples())
	for i := range rc {
		rc[i] = -1
	}
	rc[0] = 1
	rc[1] = 0
	addHydrology(cyclic, dc, rc)
	if _, err := NewRiverMap(cyclic, 1000); !errors.Is(err, ErrInvalidRiverData) {
		t.Fatalf("receiver cycle: err = %v, want ErrInvalidRiverData", err)
	}

	// Negative drainage area.
	neg := smallWorld(t)
	dn := make([]float64, neg.NumSamples())
	rn := make([]int32, neg.NumSamples())
	for i := range rn {
		rn[i] = -1
	}
	dn[0] = -1
	addHydrology(neg, dn, rn)
	if _, err := NewRiverMap(neg, 1000); !errors.Is(err, ErrInvalidRiverData) {
		t.Fatalf("negative drainage: err = %v, want ErrInvalidRiverData", err)
	}
}

func TestSubstrateReadsRivers(t *testing.T) {
	w := smallWorld(t)
	cfg := testConfig()
	cfg.CellDegrees = 30
	cfg.MaxSettlements = 0
	cfg.MinimumCapacity = 0
	cfg.RiverMinDrainageKm2 = 1000
	cfg.CarryingCapacityPerKm2 = 0.001

	base, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if base.DrainageAttribute != "" || base.ReceiverAttribute != "" {
		t.Fatalf("a world without hydrology reports attributes %q/%q", base.DrainageAttribute, base.ReceiverAttribute)
	}
	for _, c := range base.Cells {
		if c.RiverSamples != 0 || c.RiverShare != 0 || c.MaxDrainageAreaKm2 != 0 {
			t.Fatalf("a world without hydrology has river fields: %+v", c)
		}
		if math.Abs(c.Freshwater-math.Max(0, math.Min(1, c.Precipitation))) > 1e-12 {
			t.Fatalf("cell %d freshwater = %v, want clamped precipitation %v", c.Index, c.Freshwater, c.Precipitation)
		}
	}

	// Add hydrology: set a quarter of the land samples above the threshold.
	n := w.NumSamples()
	drainage := make([]float64, n)
	receiver := make([]int32, n)
	for i := range receiver {
		receiver[i] = -1
	}
	land := landSampleIndices(w)
	wantRiverSamples := 0
	for k, idx := range land {
		if k%4 == 0 {
			drainage[idx] = 4000
			wantRiverSamples++
		} else {
			drainage[idx] = 100
		}
		// Make a simple acyclic chain to another sample.
		if k > 0 {
			receiver[idx] = int32(land[k-1])
		}
	}
	addHydrology(w, drainage, receiver)

	sub, err := NewSubstrate(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if sub.DrainageAttribute != AttrDrainageArea || sub.ReceiverAttribute != AttrReceiver {
		t.Fatalf("attributes = %q/%q, want drainage_area/receiver", sub.DrainageAttribute, sub.ReceiverAttribute)
	}
	if sub.RiverMinDrainageKm2 != 1000 {
		t.Fatalf("threshold = %v, want 1000", sub.RiverMinDrainageKm2)
	}
	totalLand := 0
	totalRiver := 0
	improved := false
	for i, c := range sub.Cells {
		totalLand += c.LandSamples
		totalRiver += c.RiverSamples
		if c.LandSamples > 0 && math.Abs(c.RiverShare-float64(c.RiverSamples)/float64(c.LandSamples)) > 1e-12 {
			t.Fatalf("cell %d river share = %v, want %d/%d", c.Index, c.RiverShare, c.RiverSamples, c.LandSamples)
		}
		if c.RiverSamples > 0 {
			if c.Freshwater != 1 {
				t.Fatalf("river cell %d freshwater = %v, want 1", c.Index, c.Freshwater)
			}
			if c.MaxDrainageAreaKm2 < 4000 {
				t.Fatalf("river cell %d max drainage = %v, want at least 4000", c.Index, c.MaxDrainageAreaKm2)
			}
			if c.Capacity > base.Cells[i].Capacity {
				improved = true
			}
		}
	}
	if totalLand != len(land) {
		t.Fatalf("cells hold %d land samples, want %d", totalLand, len(land))
	}
	if totalRiver != wantRiverSamples {
		t.Fatalf("cells hold %d river samples, want %d", totalRiver, wantRiverSamples)
	}
	if totalRiver == 0 {
		t.Fatal("no cell got a river sample")
	}
	if !improved {
		t.Fatal("no river cell had a higher carrying capacity than without hydrology")
	}
	if sub.Hash == base.Hash {
		t.Fatal("adding hydrology did not change the substrate hash")
	}

	// A simulation on the river world founds settlements on river cells and
	// is deterministic.
	eng, err := New(w, cfg)
	if err != nil {
		t.Fatal(err)
	}
	riverSettlements := 0
	for _, s := range eng.Settlements() {
		if sub.Cells[s.Cell].RiverSamples > 0 {
			riverSettlements++
		}
	}
	if riverSettlements == 0 {
		t.Fatal("no settlement was founded in a river cell")
	}
	data, err := eng.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Substrate().DrainageAttribute != AttrDrainageArea || loaded.Substrate().Hash != sub.Hash {
		t.Fatal("river substrate did not survive the artifact round trip")
	}

	// Hydrological data with no rivers keeps the no-river water factor.
	cfgNoRiver := cfg
	noRiver := smallWorld(t)
	addHydrology(noRiver, make([]float64, noRiver.NumSamples()), func() []int32 {
		r := make([]int32, noRiver.NumSamples())
		for i := range r {
			r[i] = -1
		}
		return r
	}())
	drySub, err := NewSubstrate(noRiver, cfgNoRiver)
	if err != nil {
		t.Fatal(err)
	}
	if drySub.DrainageAttribute != AttrDrainageArea {
		t.Fatalf("dry world drainage attribute = %q", drySub.DrainageAttribute)
	}
	for _, c := range drySub.Cells {
		if c.RiverSamples != 0 || c.Freshwater != math.Max(0, math.Min(1, c.Precipitation)) {
			t.Fatalf("dry cell %d = %+v, want no rivers and freshwater = clamped precipitation", c.Index, c)
		}
	}
}
