// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import "math"

// deposit routes the material that the fluvial step removed and lays it down
// downstream, in the order water flows.
//
// A depression is filled to its rim first, so lakes become flat floors instead
// of holes that swallow everything. The rest settles over a transport length:
// a fraction 1 − exp(−L / transportLength) of the moving sediment is deposited
// on each link. Deposition on a slope is capped at half the drop to the
// receiver, so it never reverses the slope. What reaches the sea is exported.
//
// before is the surface at the start of the step, z the surface after the
// fluvial step, sediment the accumulated deposit thickness, and exported the
// running volume that reached base level.
func deposit(m *Mesh, z, before []float64, r *Routing, transportLength float64, sediment []float64, exported *float64) {
	stock := make([]float64, len(z))
	for _, i := range r.Order {
		qs := stock[i]
		if drop := before[i] - z[i]; drop > 0 {
			qs += drop * m.Area[i]
		}
		j := r.Receiver[i]
		if r.Filled[i] > before[i] {
			// It was a depression when the water was routed: fill it to its
			// rim. A node lowered into a new pit waits for the next step.
			capacity := (r.Filled[i] - z[i]) * m.Area[i]
			fill := math.Min(qs, capacity)
			z[i] += fill / m.Area[i]
			sediment[i] += fill / m.Area[i]
			qs -= fill
		}
		if transportLength > 0 && qs > 0 && j >= 0 {
			settle := qs * (1 - math.Exp(-r.Length[i]/transportLength))
			room := 0.5 * math.Max(0, z[i]-z[j]) * m.Area[i]
			d := math.Min(settle, room)
			z[i] += d / m.Area[i]
			sediment[i] += d / m.Area[i]
			qs -= d
		}
		if j >= 0 {
			stock[j] += qs
		} else {
			*exported += qs
		}
	}
}
