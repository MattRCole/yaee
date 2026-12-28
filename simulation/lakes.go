// SPDX-License-Identifier: AGPL-3.0-or-later

package simulation

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/simulation/internal/cerrs"
)

// Sentinel errors of the lake map.
const (
	// ErrNoLakeData means the world has no lake_depth attribute, so no lake map
	// can be derived.
	ErrNoLakeData = cerrs.Error("simulation: no lake data")
	// ErrInvalidLakeData means lake_depth or filled_elevation has an invalid
	// value.
	ErrInvalidLakeData = cerrs.Error("simulation: invalid lake data")
)

// Names of the per-sample attributes the lake map reads, written by the
// erosion module.
const (
	// AttrFilledElevation is the final surface with depressions filled to
	// their spill elevation, in km.
	AttrFilledElevation = "filled_elevation"
	// AttrLakeDepth is the depth below the spill elevation, in km. It is 0
	// outside a depression.
	AttrLakeDepth = "lake_depth"
)

// LakeSegment is one sample of a lake or reservoir basin: a land sample whose
// lake depth is at least the threshold.
type LakeSegment struct {
	Sample int     `json:"sample"`
	LatDeg float64 `json:"lat_deg"`
	LonDeg float64 `json:"lon_deg"`
	// ElevationKm is the surface (floor) elevation of the sample, in km.
	ElevationKm float64 `json:"elevation_km"`
	// SurfaceElevationKm is the spill elevation of the basin, in km.
	SurfaceElevationKm float64 `json:"surface_elevation_km"`
	// DepthKm is the depth of the floor below the spill elevation, in km.
	DepthKm float64 `json:"depth_km"`
}

// LakeMap is the sample-level lake/basin map of a world, derived from
// erosion's lake_depth (and filled_elevation when present) attributes.
type LakeMap struct {
	// Samples is the total number of samples in the world.
	Samples int `json:"samples"`
	// LandSamples is the number of samples above sea level.
	LandSamples int `json:"land_samples"`
	// MinDepthKm is the depth threshold used for LakeSamples.
	MinDepthKm float64 `json:"min_depth_km"`
	// LakeSamples is the number of lake samples.
	LakeSamples int `json:"lake_samples"`
	// MaxDepthKm is the greatest lake depth, in km.
	MaxDepthKm float64 `json:"max_depth_km"`
	// Segments are the lake samples, in sample index order.
	Segments []LakeSegment `json:"segments"`
}

// NewLakeMap derives the sample-level lake map of w.
//
// It reads the single-component float64 "lake_depth" attribute written by the
// erosion module and, when present, "filled_elevation". A lake sample is a
// land sample whose lake depth is at least minDepthKm.
//
// It returns an error wrapping ErrInvalidConfig when minDepthKm is not greater
// than 0, ErrNoWorld for a nil or empty world, ErrNoLakeData when lake_depth is
// missing or has the wrong type, and ErrInvalidLakeData when a depth is
// negative or non-finite or an attribute length is wrong.
func NewLakeMap(w *yaee.World, minDepthKm float64) (*LakeMap, error) {
	if !(minDepthKm > 0) {
		return nil, fmt.Errorf("%w: LakeMinDepthKm must be greater than 0", ErrInvalidConfig)
	}
	if w == nil || w.NumSamples() == 0 {
		return nil, fmt.Errorf("%w: the world is nil or has no samples", ErrNoWorld)
	}
	n := w.NumSamples()
	depthAttr := w.Attribute(AttrLakeDepth)
	if depthAttr == nil || depthAttr.Type != yaee.Float64 || depthAttr.Components != 1 {
		return nil, fmt.Errorf("%w: world has no single-component float64 %q attribute; run the erosion module first", ErrNoLakeData, AttrLakeDepth)
	}
	if len(depthAttr.Float64s) != n {
		return nil, fmt.Errorf("%w: %s has %d values, want %d", ErrInvalidLakeData, AttrLakeDepth, len(depthAttr.Float64s), n)
	}
	elevation := elevationValues(w)
	if elevation == nil {
		return nil, fmt.Errorf("%w: world has neither %q nor %q", ErrInvalidConfig, attrErodedHeight, yaee.AttrElevation)
	}
	filled := findOptionalAttributeValues(w, AttrFilledElevation)
	if filled != nil && len(filled) != n {
		return nil, fmt.Errorf("%w: %s has %d values, want %d", ErrInvalidLakeData, AttrFilledElevation, len(filled), n)
	}

	lm := &LakeMap{
		Samples:    n,
		MinDepthKm: minDepthKm,
		Segments:   []LakeSegment{},
	}
	for i := 0; i < n; i++ {
		d := depthAttr.Float64s[i]
		if math.IsNaN(d) || math.IsInf(d, 0) || d < 0 {
			return nil, fmt.Errorf("%w: sample %d has invalid lake_depth %v", ErrInvalidLakeData, i, d)
		}
		if elevation[i] <= 0 {
			continue
		}
		lm.LandSamples++
		if d < minDepthKm {
			continue
		}
		lat, lon := latLonOf(w.Positions[i])
		surface := elevation[i] + d
		if filled != nil {
			surface = filled[i]
		}
		lm.Segments = append(lm.Segments, LakeSegment{
			Sample:             i,
			LatDeg:             lat,
			LonDeg:             lon,
			ElevationKm:        elevation[i],
			SurfaceElevationKm: surface,
			DepthKm:            d,
		})
		if d > lm.MaxDepthKm {
			lm.MaxDepthKm = d
		}
	}
	lm.LakeSamples = len(lm.Segments)
	return lm, nil
}

// findOptionalAttributeValues returns the values of a single-component float64
// attribute, or nil when it is absent or another type.
func findOptionalAttributeValues(w *yaee.World, name string) []float64 {
	a := w.Attribute(name)
	if a == nil || a.Type != yaee.Float64 || a.Components != 1 {
		return nil
	}
	return a.Float64s
}
