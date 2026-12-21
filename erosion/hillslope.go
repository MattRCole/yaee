// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import "math"

// Hillslope is linear hillslope diffusion,
//
//	dz/dt = ∇·(D ∇z)
//
// with D the diffusivity. It moves material from high ground to low ground and
// leaves the total volume unchanged.
type Hillslope struct {
	// D is the diffusivity, in km²/My.
	D float64
}

// Step diffuses z in place by dt My. It substeps at a stable step, so any dt
// is accepted.
func (h Hillslope) Step(z []float64, m *Mesh, dt float64) {
	if h.D <= 0 || dt <= 0 || len(z) == 0 {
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
	// The explicit update at sample i changes it by at most
	// dt · D · degree / area times the local relief. Keeping that factor
	// at or below 0.5 is well inside the stability limit.
	stable := 0.5 * minArea / (h.D * float64(maxDegree))

	dz := make([]float64, len(z))
	for left := dt; left > 0; {
		sub := math.Min(left, stable)
		for i := range z {
			var sum float64
			for k := m.Offsets[i]; k < m.Offsets[i+1]; k++ {
				sum += z[m.Neighbours[k]] - z[i]
			}
			dz[i] = h.D * sum / m.Area[i]
		}
		for i := range z {
			z[i] += sub * dz[i]
		}
		left -= sub
	}
}
