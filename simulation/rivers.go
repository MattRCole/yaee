// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

// Sentinel errors of the river map.
const (
	// ErrNoRiverData means the world has no drainage_area or receiver
	// attribute, so no river map can be derived.
	ErrNoRiverData = cerrs.Error("simulation: no river data")
	// ErrInvalidRiverData means drainage_area or receiver has an invalid value.
	ErrInvalidRiverData = cerrs.Error("simulation: invalid river data")
)

// Names of the per-sample attributes the river map reads, written by the
// erosion module.
const (
	AttrDrainageArea = "drainage_area"
	AttrReceiver     = "receiver"
)

// RiverSegment is one sample of a river: a land sample whose drainage area is
// at least the threshold, with the downstream sample its receiver names.
//
// The segment goes from this sample to ReceiverSample; when ReceiverSample is
// -1 the river ends at a base-level sample with no further receiver, and the
// receiver latitude and longitude are 0.
type RiverSegment struct {
	Sample          int     `json:"sample"`
	LatDeg          float64 `json:"lat_deg"`
	LonDeg          float64 `json:"lon_deg"`
	DrainageAreaKm2 float64 `json:"drainage_area_km2"`
	StrahlerOrder   int     `json:"strahler_order"`
	ReceiverSample  int     `json:"receiver_sample"`
	ReceiverLatDeg  float64 `json:"receiver_lat_deg"`
	ReceiverLonDeg  float64 `json:"receiver_lon_deg"`
}

// RiverMap is the sample-level river network of a world, derived from the
// exact per-sample drainage_area and receiver attributes.
type RiverMap struct {
	// Samples is the total number of samples in the world.
	Samples int `json:"samples"`
	// LandSamples is the number of samples above sea level.
	LandSamples int `json:"land_samples"`
	// MinDrainageKm2 is the threshold used for RiverSamples.
	MinDrainageKm2 float64 `json:"min_drainage_km2"`
	// RiverSamples is the number of land samples with drainage area at least
	// MinDrainageKm2.
	RiverSamples int `json:"river_samples"`
	// Segments are the river samples, in sample index order.
	Segments []RiverSegment `json:"segments"`
}

// NewRiverMap derives the sample-level river map of w.
//
// It reads the single-component float64 "drainage_area" attribute and the
// single-component int32 "receiver" attribute, both written by the erosion
// module. It returns an error wrapping ErrNoRiverData when either is missing,
// one wrapping ErrInvalidRiverData when a value is invalid (a non-finite or
// negative drainage area, a receiver outside [-1, Samples), or a receiver
// cycle), and one wrapping ErrInvalidConfig when minDrainageKm2 is not greater
// than 0.
//
// Strahler order is computed from the receiver tree: headwaters (samples no
// one drains into) have order 1; a receiver takes its largest donor order, and
// increases by 1 when it has two or more donors of that same largest order.
func NewRiverMap(w *yaee.World, minDrainageKm2 float64) (*RiverMap, error) {
	if !(minDrainageKm2 > 0) {
		return nil, fmt.Errorf("%w: RiverMinDrainageKm2 must be greater than 0", ErrInvalidConfig)
	}
	if w == nil || w.NumSamples() == 0 {
		return nil, fmt.Errorf("%w: the world is nil or has no samples", ErrNoWorld)
	}
	n := w.NumSamples()
	drainAttr := w.Attribute(AttrDrainageArea)
	if drainAttr == nil || drainAttr.Type != yaee.Float64 || drainAttr.Components != 1 {
		return nil, fmt.Errorf("%w: world has no single-component float64 %q attribute; run the erosion module first", ErrNoRiverData, AttrDrainageArea)
	}
	recvAttr := w.Attribute(AttrReceiver)
	if recvAttr == nil || recvAttr.Type != yaee.Int32 || recvAttr.Components != 1 {
		return nil, fmt.Errorf("%w: world has no single-component int32 %q attribute; run the erosion module first", ErrNoRiverData, AttrReceiver)
	}
	if len(drainAttr.Float64s) != n || len(recvAttr.Int32s) != n {
		return nil, fmt.Errorf("%w: drainage_area or receiver has %d or %d values, want %d", ErrInvalidRiverData, len(drainAttr.Float64s), len(recvAttr.Int32s), n)
	}
	elevation := elevationValues(w)
	if elevation == nil {
		return nil, fmt.Errorf("%w: world has neither %q nor %q", ErrInvalidConfig, attrErodedHeight, yaee.AttrElevation)
	}

	for i := 0; i < n; i++ {
		v := drainAttr.Float64s[i]
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return nil, fmt.Errorf("%w: sample %d has invalid drainage_area %v", ErrInvalidRiverData, i, v)
		}
		r := recvAttr.Int32s[i]
		if r < -1 || int(r) >= n {
			return nil, fmt.Errorf("%w: sample %d has receiver %d outside [-1, %d)", ErrInvalidRiverData, i, r, n)
		}
	}

	receiver := recvAttr.Int32s
	orders, err := strahlerOrders(receiver)
	if err != nil {
		return nil, err
	}

	rm := &RiverMap{
		Samples:        n,
		MinDrainageKm2: minDrainageKm2,
		Segments:       []RiverSegment{},
	}
	for i := 0; i < n; i++ {
		if elevation[i] <= 0 {
			continue
		}
		rm.LandSamples++
		if drainAttr.Float64s[i] < minDrainageKm2 {
			continue
		}
		lat, lon := latLonOf(w.Positions[i])
		seg := RiverSegment{
			Sample:          i,
			LatDeg:          lat,
			LonDeg:          lon,
			DrainageAreaKm2: drainAttr.Float64s[i],
			StrahlerOrder:   orders[i],
			ReceiverSample:  int(receiver[i]),
		}
		if r := receiver[i]; r >= 0 {
			seg.ReceiverLatDeg, seg.ReceiverLonDeg = latLonOf(w.Positions[r])
		}
		rm.Segments = append(rm.Segments, seg)
	}
	rm.RiverSamples = len(rm.Segments)
	return rm, nil
}

// strahlerOrders computes the Strahler stream order of every sample from a
// receiver array, and rejects cycles.
//
// Headwaters (samples with no donors) have order 1. A receiver takes its
// largest donor order, plus one when two or more donors share that largest
// order (docs/rivers-contract.md section 2). Donors are processed in
// topological order, and each sample's order is finalized only once all of its
// donors have been processed, so the result does not depend on sample order.
func strahlerOrders(receiver []int32) ([]int, error) {
	n := len(receiver)
	donors := make([]int32, n)
	for _, r := range receiver {
		if r >= 0 {
			donors[r]++
		}
	}
	// Until a sample is queued, order holds its largest donor order so far and
	// maxDonors counts its donors at that order. Both are finalized when the
	// sample's last donor is processed.
	order := make([]int, n)
	maxDonors := make([]int32, n)
	queue := make([]int32, 0, n)
	for i := 0; i < n; i++ {
		if donors[i] == 0 {
			order[i] = 1
			queue = append(queue, int32(i))
		}
	}
	for head := 0; head < len(queue); head++ {
		u := queue[head]
		v := receiver[u]
		if v < 0 {
			continue
		}
		switch {
		case order[u] > order[v]:
			order[v] = order[u]
			maxDonors[v] = 1
		case order[u] == order[v]:
			maxDonors[v]++
		}
		donors[v]--
		if donors[v] == 0 {
			if order[v] == 0 {
				order[v] = 1
			} else if maxDonors[v] >= 2 {
				order[v]++
			}
			queue = append(queue, v)
		}
	}
	if len(queue) != n {
		return nil, fmt.Errorf("%w: receiver graph has a cycle: %d of %d samples have an outlet", ErrInvalidRiverData, len(queue), n)
	}
	return order, nil
}

// elevationValues returns the height values NewSubstrate would use, or nil.
func elevationValues(w *yaee.World) []float64 {
	for _, name := range []string{attrErodedHeight, yaee.AttrElevation} {
		if a := w.Attribute(name); a != nil && a.Type == yaee.Float64 && a.Components == 1 {
			return a.Float64s
		}
	}
	return nil
}

// latLonOf returns a unit position's latitude and longitude in degrees.
func latLonOf(p [3]float64) (lat, lon float64) {
	z := math.Max(-1, math.Min(1, p[2]))
	lat = math.Asin(z) * 180 / math.Pi
	lon = math.Atan2(p[1], p[0]) * 180 / math.Pi
	return lat, lon
}
