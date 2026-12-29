// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// extent is the band limit and bounding cap a layer reports.
type extent struct {
	scaleKm float64
	bounds  fengine.Cap
}

// ScaleKm returns the shortest wavelength of the layer's principal shape.
func (e extent) ScaleKm() float64 { return e.scaleKm }

// Bounds returns a cap outside which the layer has no influence.
func (e extent) Bounds() fengine.Cap { return e.bounds }

// marginRadians is the smooth-fit reach plus a margin, as an angle: the
// margin added to a cap so the smooth lookup's support stays inside it. It is
// three mean sample spacings, which exceeds smoothReach.
func marginRadians(world *yaee.World) float64 {
	n := float64(world.NumSamples())
	radius := world.Config.Radius
	if !(n > 0) || !(radius > 0) {
		return 0
	}
	spacing := math.Sqrt(4 * math.Pi * radius * radius / n)
	return 3 * spacing / radius
}

// capOfMask returns a cap that contains every sample where mask is positive,
// with an angular margin. It is the whole sphere when nothing is selected or
// the selected directions cancel.
func capOfMask(positions [][3]float64, mask []float64, margin float64) fengine.Cap {
	limit := min(len(positions), len(mask))
	var sum [3]float64
	count := 0
	for i := range limit {
		if mask[i] > 0 {
			sum[0] += positions[i][0]
			sum[1] += positions[i][1]
			sum[2] += positions[i][2]
			count++
		}
	}
	if count == 0 {
		return fengine.WholeSphere()
	}
	centre := normalizeVec(sum)
	if lengthVec(centre) == 0 {
		return fengine.WholeSphere()
	}
	radius := 0.0
	for i := range limit {
		if mask[i] > 0 {
			radius = max(radius, angleBetween(centre, positions[i]))
		}
	}
	return fengine.Cap{Center: centre, Radius: min(math.Pi, radius+margin)}
}

// capOfCentres returns a cap that contains every centre's disc of the given
// angular radius, plus an angular margin.
func capOfCentres(centres [][3]float64, disc, margin float64) fengine.Cap {
	if len(centres) == 0 {
		return fengine.WholeSphere()
	}
	var sum [3]float64
	for _, c := range centres {
		sum[0] += c[0]
		sum[1] += c[1]
		sum[2] += c[2]
	}
	centre := normalizeVec(sum)
	if lengthVec(centre) == 0 {
		return fengine.WholeSphere()
	}
	radius := 0.0
	for _, c := range centres {
		radius = max(radius, angleBetween(centre, c))
	}
	return fengine.Cap{Center: centre, Radius: min(math.Pi, radius+disc+margin)}
}

// maskMax returns the element-wise greater of two masks, for bounding the
// union of two profiles.
func maskMax(a, b []float64) []float64 {
	out := make([]float64, max(len(a), len(b)))
	for i := range out {
		var x, y float64
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		out[i] = max(x, y)
	}
	return out
}

// smoothingPasses is the number of neighbour-averaging passes whose diffusion
// reaches about widthKm, calibrated so 15 passes span 100 km at 25 km spacing.
// It is a rule in km, not in steps.
func smoothingPasses(widthKm, spacingKm float64) int {
	if !(widthKm > 0) || !(spacingKm > 0) {
		return 1
	}
	x := widthKm / spacingKm
	return max(1, int(math.Round(15.0/16.0*x*x)))
}

// uniformPoint returns the i-th deterministic point of the sphere for seed.
func uniformPoint(seed uint64, i int) [3]float64 {
	z := 1 - 2*hash01(seed, int64(i), 3, 0)
	r := math.Sqrt(max(0, 1-z*z))
	sin, cos := math.Sincos(2 * math.Pi * hash01(seed, int64(i), 4, 0))
	return [3]float64{r * cos, r * sin, z}
}

// maxRelaxations bounds how often a placement constraint is loosened before
// it is dropped, so a search always ends.
const maxRelaxations = 64

// relax returns a looser constraint value: 0.8 of it, or exactly 0 once the
// budget is spent. The last step matters: a repeated factor on a tiny
// denormal can round back to the same value and loop forever.
func relax(value float64, spent *int) float64 {
	if *spent >= maxRelaxations {
		return 0
	}
	*spent++
	return value * 0.8
}

// spacedCentres returns count deterministic points of the sphere for seed,
// keeping them at least minAngle radians apart. It relaxes the separation
// deterministically if the points cannot fit, and drops it after a bounded
// number of attempts.
func spacedCentres(seed uint64, count int, minAngle float64) [][3]float64 {
	centres := make([][3]float64, 0, count)
	attempt, spent := 0, 0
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
				minAngle = relax(minAngle, &spent)
				attempt = 0
			}
			continue
		}
		centres = append(centres, c)
	}
	return centres
}
