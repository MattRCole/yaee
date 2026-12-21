// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import "math"

// SoilHillslope is depth-dependent hillslope transport with soil production:
//
//	P = w0 exp(−H/H*)
//	q = −D (1 − exp(−H/H*)) ∇z
//
// H is the soil depth, z the surface, and z − H the bedrock. Production moves
// bedrock into soil without changing the surface; transport moves soil down
// slope and changes the surface with it. Erosion takes at most the soil that is
// there, so transport does not cut into bedrock.
type SoilHillslope struct {
	// Diffusivity is the saturated diffusivity D, in km²/My.
	Diffusivity float64
	// DecayDepth is H*, the soil depth at which transport is about 63% of
	// its saturated value, in km.
	DecayDepth float64
	// Production is w0, the bare-bedrock soil production rate, in km/My.
	Production float64
}

// Step updates z and soil in place by dt My. It substeps at a stable step, so
// any dt is accepted.
func (h SoilHillslope) Step(z, soil []float64, m *Mesh, dt float64) {
	if dt <= 0 || len(z) == 0 || h.DecayDepth <= 0 {
		return
	}
	if h.Production > 0 {
		for i := range z {
			soil[i] += h.Production * math.Exp(-soil[i]/h.DecayDepth) * dt
		}
	}
	if h.Diffusivity <= 0 {
		return
	}

	minArea, maxDegree := math.Inf(1), 0
	for i := range z {
		if m.Area[i] < minArea {
			minArea = m.Area[i]
		}
		if d := m.Degree(int32(i)); d > maxDegree {
			maxDegree = d
		}
	}
	if math.IsInf(minArea, 1) || maxDegree == 0 {
		return
	}
	stable := 0.5 * minArea / (h.Diffusivity * float64(maxDegree))

	dz := make([]float64, len(z))
	for left := dt; left > 0; {
		sub := math.Min(left, stable)
		for i := range z {
			var sum float64
			for k := m.Offsets[i]; k < m.Offsets[i+1]; k++ {
				j := m.Neighbours[k]
				// The thicker side of the edge drives the flux.
				thicker := math.Max(soil[i], soil[j])
				d := h.Diffusivity * (1 - math.Exp(-thicker/h.DecayDepth))
				sum += d * (z[j] - z[i])
			}
			dz[i] = sum / m.Area[i]
		}
		for i := range z {
			change := sub * dz[i]
			// Erode no more than the soil there; the rest would be bedrock
			// erosion, which is not this process.
			if change < 0 && -change > soil[i] {
				change = -soil[i]
			}
			z[i] += change
			soil[i] += change
			if soil[i] < 0 {
				soil[i] = 0
			}
		}
		left -= sub
	}
}
