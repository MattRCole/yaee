// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import "math"

// StreamPower is the stream-power incision law
//
//	dz/dt = U − K A^m S
//
// with the slope exponent fixed at 1. That choice makes each step solvable in
// one downstream-to-upstream sweep: a sample's new elevation depends only on
// its old elevation and its receiver's new elevation.
type StreamPower struct {
	// K is the erodibility. With A in km², L in km, and m = 0.5, its unit is
	// 1/My.
	K float64
	// M is the drainage-area exponent.
	M float64
	// Uplift is the rock uplift rate, in km/My.
	Uplift float64
	// UpliftField is a per-sample uplift rate in km/My. Where it is non-nil it
	// takes the place of Uplift.
	UpliftField []float64
	// Factor multiplies K at each sample, one value per sample. It is nil for
	// a uniform K. A sample whose factor is 0 does not erode.
	Factor []float64
	// Runoff multiplies drainage area to give discharge, one value per
	// sample. It is nil for a uniform runoff of 1.
	Runoff []float64
	// Power, when not nil, accumulates A^m·S·dt at each sample, with A the
	// effective (runoff-scaled) area and S the slope after the step. It is the
	// erosion's exposure: an erosion amount divided by the exposure is an
	// effective erodibility.
	Power []float64
}

// Step erodes z in place by dt My over the routing r. Samples at base level,
// and samples no higher than their receiver (lake bottoms), do not change.
func (p StreamPower) Step(z []float64, r *Routing, dt float64) {
	for i := len(r.Order) - 1; i >= 0; i-- {
		v := r.Order[i]
		j := r.Receiver[v]
		if j < 0 || z[v] <= z[j] {
			continue
		}
		length := r.Length[v]
		if length <= 0 {
			continue
		}
		area := r.Area[v]
		if p.Runoff != nil {
			area *= p.Runoff[v]
		}
		alpha := p.K * math.Pow(area, p.M) * dt / length
		if p.Factor != nil {
			alpha *= p.Factor[v]
		}
		uplift := p.Uplift
		if p.UpliftField != nil {
			uplift = p.UpliftField[v]
		}
		newZ := (z[v] + uplift*dt + alpha*z[j]) / (1 + alpha)
		if p.Power != nil {
			if slope := (newZ - z[j]) / length; slope > 0 {
				p.Power[v] += math.Pow(area, p.M) * slope * dt
			}
		}
		z[v] = newZ
	}
}
