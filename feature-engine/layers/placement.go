// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import "math"

// uniformPoint returns the i-th deterministic point of the sphere for seed.
func uniformPoint(seed uint64, i int) [3]float64 {
	z := 1 - 2*hash01(seed, int64(i), 3, 0)
	r := math.Sqrt(max(0, 1-z*z))
	sin, cos := math.Sincos(2 * math.Pi * hash01(seed, int64(i), 4, 0))
	return [3]float64{r * cos, r * sin, z}
}

// spacedCentres returns count deterministic points of the sphere for seed,
// keeping them at least minAngle radians apart. It relaxes the separation
// deterministically if the points cannot fit.
func spacedCentres(seed uint64, count int, minAngle float64) [][3]float64 {
	centres := make([][3]float64, 0, count)
	attempt := 0
	for len(centres) < count {
		c := uniformPoint(seed, attempt)
		attempt++
		far := true
		for _, other := range centres {
			if angleBetween(c, other) < minAngle {
				far = false
				break
			}
		}
		if !far {
			if attempt > 20*count {
				minAngle *= 0.8
				attempt = 0
			}
			continue
		}
		centres = append(centres, c)
	}
	return centres
}
