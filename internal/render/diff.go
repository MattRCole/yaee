// SPDX-License-Identifier: AGPL-3.0-or-later

package render

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/internal/cerrs"
)

// Errors returned by Difference, wrapped with detail.
const (
	// ErrMismatch: the two worlds do not have the same samples.
	ErrMismatch = cerrs.Error("render: the worlds do not have the same samples")
	// ErrClamp: the colour limit is not a finite number at least 0.
	ErrClamp = cerrs.Error("render: invalid colour limit")
)

// DiffStats summarizes a difference image.
type DiffStats struct {
	// Min, Max, and Mean are over the samples, in the attribute's unit.
	Min, Max, Mean float64
	// Limit is the absolute difference that the colour scale spans.
	Limit float64
	// Saturated is the share of samples whose absolute difference exceeds
	// Limit. It is 0 when no limit was given.
	Saturated float64
}

// Difference draws the per-sample difference of two float64 attributes, A − B,
// as an equirectangular image with the size and layout that Elevation
// documents. The attributes are read from wA and wB, which must have the same
// samples and triangulation.
//
// The colour is passed through DifferenceColour with a limit: clamp when it is
// positive, otherwise the largest absolute difference.
func Difference(wA, wB *yaee.World, nameA, nameB string, width int, clamp float64) (*image.NRGBA, DiffStats, error) {
	var stats DiffStats
	if clamp < 0 || math.IsNaN(clamp) || math.IsInf(clamp, 0) {
		return nil, stats, fmt.Errorf("%w: got %v", ErrClamp, clamp)
	}
	a, err := floatAttribute(wA, nameA)
	if err != nil {
		return nil, stats, err
	}
	b, err := floatAttribute(wB, nameB)
	if err != nil {
		return nil, stats, err
	}
	if wA.NumSamples() != wB.NumSamples() || wA.NumTriangles() != wB.NumTriangles() {
		return nil, stats, fmt.Errorf("%w: %d samples and %d triangles against %d and %d",
			ErrMismatch, wA.NumSamples(), wA.NumTriangles(), wB.NumSamples(), wB.NumTriangles())
	}
	for i := range wA.Positions {
		if wA.Positions[i] != wB.Positions[i] {
			return nil, stats, fmt.Errorf("%w: sample %d is at %v and %v",
				ErrMismatch, i, wA.Positions[i], wB.Positions[i])
		}
	}

	limit := clamp
	if limit <= 0 {
		for i := range a {
			limit = math.Max(limit, math.Abs(a[i]-b[i]))
		}
	}
	if limit == 0 {
		limit = 1 // every difference is 0; any limit draws the neutral colour
	}
	minimum, maximum, sum := math.Inf(1), math.Inf(-1), 0.0
	saturated := 0
	for i := range a {
		d := a[i] - b[i]
		minimum = math.Min(minimum, d)
		maximum = math.Max(maximum, d)
		sum += d
		if math.Abs(d) > limit {
			saturated++
		}
	}
	stats = DiffStats{
		Min:       minimum,
		Max:       maximum,
		Mean:      sum / float64(len(a)),
		Limit:     limit,
		Saturated: float64(saturated) / float64(len(a)),
	}

	grid, err := nearestSamples(wA, width)
	if err != nil {
		return nil, stats, err
	}
	img := paint(grid, width, func(sample int32) color.NRGBA {
		return DifferenceColour(a[sample]-b[sample], limit)
	})
	return img, stats, nil
}

// DifferenceColour maps a signed difference to a diverging colour: neutral
// grey at 0, blue toward −limit, and warm brown toward +limit.
func DifferenceColour(delta, limit float64) color.NRGBA {
	if limit <= 0 || math.IsNaN(delta) || math.IsInf(delta, 0) {
		return color.NRGBA{R: 255, G: 0, B: 255, A: 255}
	}
	t := math.Max(-1, math.Min(1, delta/limit))
	stops := [5][3]float64{
		{0.13, 0.40, 0.67}, // deep blue
		{0.57, 0.77, 0.87}, // light blue
		{0.94, 0.94, 0.94}, // neutral
		{0.96, 0.65, 0.51}, // light warm
		{0.70, 0.09, 0.17}, // deep warm
	}
	u := (t + 1) / 2 * 4 // 0 at −limit, 4 at +limit
	i := int(math.Min(3, math.Floor(u)))
	f := u - float64(i)
	c := [3]uint8{}
	for k := range c {
		v := stops[i][k] + (stops[i+1][k]-stops[i][k])*f
		c[k] = uint8(math.Round(math.Max(0, math.Min(1, v)) * 255))
	}
	return color.NRGBA{R: c[0], G: c[1], B: c[2], A: 255}
}

// floatAttribute returns a world's single-component float64 attribute, or an
// error describing why it is unusable.
func floatAttribute(w *yaee.World, name string) ([]float64, error) {
	a := w.Attribute(name)
	if a == nil || a.Type != yaee.Float64 || a.Components != 1 || len(a.Float64s) != w.NumSamples() {
		return nil, attributeError(w, name, "float64")
	}
	return a.Float64s, nil
}
