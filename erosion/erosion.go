// SPDX-License-Identifier: AGPL-3.0-or-later

// Package erosion routes water over a yaee world and erodes its land with the
// stream-power law.
package erosion

import (
	"context"
	"fmt"

	"github.com/mattrcole/yaee"
)

// Params configures a Run.
type Params struct {
	// K is the stream-power erodibility.
	K float64
	// M is the drainage-area exponent.
	M float64
	// Uplift is the rock uplift rate, in km/My. 0 wears the relief down.
	Uplift float64
	// Dt is the length of one step, in My.
	Dt float64
	// Steps is the number of steps.
	Steps int
}

// Result is the outcome of Run.
type Result struct {
	// Elevation is the eroded surface, one value per sample, in km.
	Elevation []float64
	// Receiver is the final sample each sample drains to, or -1 at base
	// level.
	Receiver []int32
	// DrainageArea is the final upstream area, in km².
	DrainageArea []float64
}

// Run erodes the land of w. It does not change w.
//
// Sea level, elevation 0, is the base level: a sample at or below it is an
// outlet, and land that erosion brings down to it stops there. Every sample
// therefore drains to the sea, unless the world has no sample at or below sea
// level, in which case the lowest sample is the outlet.
//
// It returns ctx.Err() if ctx is cancelled between steps.
func Run(ctx context.Context, w *yaee.World, p Params) (*Result, error) {
	switch {
	case p.K < 0:
		return nil, fmt.Errorf("erosion: K is negative: %v", p.K)
	case p.M < 0:
		return nil, fmt.Errorf("erosion: M is negative: %v", p.M)
	case p.Uplift < 0:
		return nil, fmt.Errorf("erosion: Uplift is negative: %v", p.Uplift)
	case p.Dt < 0:
		return nil, fmt.Errorf("erosion: Dt is negative: %v", p.Dt)
	case p.Steps < 0:
		return nil, fmt.Errorf("erosion: Steps is negative: %d", p.Steps)
	}
	attr := w.Attribute(yaee.AttrElevation)
	if attr == nil || attr.Type != yaee.Float64 || attr.Components != 1 || len(attr.Float64s) != w.NumSamples() {
		return nil, fmt.Errorf("erosion: world has no usable %q attribute", yaee.AttrElevation)
	}
	mesh, err := NewMesh(w)
	if err != nil {
		return nil, err
	}

	z := append([]float64(nil), attr.Float64s...)
	sea := make([]bool, len(z))
	for i, v := range z {
		sea[i] = v <= 0
	}
	law := StreamPower{K: p.K, M: p.M, Uplift: p.Uplift}
	var routing *Routing
	for step := 0; step < p.Steps; step++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		routing = Route(mesh, z, sea)
		law.Step(z, routing, p.Dt)
		for i, v := range z {
			sea[i] = v <= 0
		}
	}
	routing = Route(mesh, z, sea)
	return &Result{
		Elevation:    z,
		Receiver:     routing.Receiver,
		DrainageArea: routing.Area,
	}, nil
}
