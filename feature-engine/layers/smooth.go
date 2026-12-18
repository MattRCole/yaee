// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// smoothK is the number of samples a smooth surface lookup fits.
const smoothK = 12

// negligible is the magnitude below which a smooth fit is treated as zero.
// The fit mixes neighbours, so a field that is zero around p can come out as
// rounding residue instead of exactly 0.
const negligible = 1e-9

// sampleTreeContext returns a kd-tree over the sample positions, shared
// through the Env.
func sampleTreeContext(env *fengine.Env) (*pointTree, error) {
	value, err := env.Context("layers.sample-tree", func() (any, error) {
		return newPointTree(env.World.Positions), nil
	})
	if err != nil {
		return nil, err
	}
	tree, _ := value.(*pointTree)
	return tree, nil
}

// SmoothScalar returns the value at p of a float64 attribute with one
// component, fitted from the nearest samples by weighted local quadratic
// least squares. It is the surface lookup: the triangulation is not involved,
// so the result has no creases along triangle edges. ok is false when the
// world has no such attribute.
func SmoothScalar(env *fengine.Env, p [3]float64, name string) (float64, bool) {
	a := env.World.Attribute(name)
	if a == nil || a.Type != yaee.Float64 || a.Components != 1 {
		return 0, false
	}
	tree, err := sampleTreeContext(env)
	if err != nil || tree == nil {
		return 0, false
	}
	h := env.MeanSpacingKm() / env.Radius()
	if !(h > 0) {
		h = 0.01
	}
	return fitQuadratic(tree, a.Float64s, p, h), true
}

// tangentBasis returns a right-handed orthonormal basis of the tangent plane
// at p, with e1 chosen deterministically.
func tangentBasis(p [3]float64) (e1, e2 [3]float64) {
	axis := [3]float64{1, 0, 0}
	if math.Abs(p[0]) > 0.9 {
		axis = [3]float64{0, 1, 0}
	}
	e1 = normalizeVec(crossVec(p, axis))
	e2 = crossVec(p, e1)
	return e1, e2
}

// SmoothField returns the value of a per-sample field at p, fitted by the same
// local quadratic as SmoothScalar. It is for continuous fields such as masks;
// a field that must keep exact per-sample values reads through SampleWeights
// instead.
func SmoothField(env *fengine.Env, p [3]float64, field []float64) float64 {
	tree, err := sampleTreeContext(env)
	if err != nil || tree == nil || len(field) != env.World.NumSamples() {
		return 0
	}
	h := env.MeanSpacingKm() / env.Radius()
	if !(h > 0) {
		h = 0.01
	}
	return fitQuadratic(tree, field, p, h)
}

// fitQuadratic fits a quadratic in the tangent plane at p to the nearest
// samples and returns its value at p. h is the kernel width, in chord units on
// the unit sphere.
func fitQuadratic(tree *pointTree, values []float64, p [3]float64, h float64) float64 {
	e1, e2 := tangentBasis(p)
	near := tree.nearestK(p, smoothK)
	var ata [6][6]float64
	var atb [6]float64
	for _, i := range near {
		q := tree.points[i]
		x := dotVec(q, e1)
		y := dotVec(q, e2)
		w := math.Exp(-(x*x + y*y) / (h * h))
		basis := [6]float64{1, x, y, x * x, x * y, y * y}
		for r := range 6 {
			for c := range 6 {
				ata[r][c] += w * basis[r] * basis[c]
			}
			atb[r] += w * basis[r] * values[i]
		}
	}
	coef, ok := solve6(ata, atb)
	if ok {
		return coef[0]
	}
	// Too few independent samples: fall back to a weighted average.
	var sum, total float64
	for _, i := range near {
		q := tree.points[i]
		x := dotVec(q, e1)
		y := dotVec(q, e2)
		w := math.Exp(-(x*x + y*y) / (h * h))
		sum += w * values[i]
		total += w
	}
	if total > 0 {
		return sum / total
	}
	return 0
}

// solve6 solves a 6×6 system by Gaussian elimination with partial pivoting.
// ok is false when the matrix is singular.
func solve6(a [6][6]float64, b [6]float64) ([6]float64, bool) {
	for col := range 6 {
		pivot := col
		for row := col + 1; row < 6; row++ {
			if math.Abs(a[row][col]) > math.Abs(a[pivot][col]) {
				pivot = row
			}
		}
		if math.Abs(a[pivot][col]) < 1e-12 {
			return [6]float64{}, false
		}
		if pivot != col {
			a[pivot], a[col] = a[col], a[pivot]
			b[pivot], b[col] = b[col], b[pivot]
		}
		for row := col + 1; row < 6; row++ {
			f := a[row][col] / a[col][col]
			for k := col; k < 6; k++ {
				a[row][k] -= f * a[col][k]
			}
			b[row] -= f * b[col]
		}
	}
	var x [6]float64
	for row := 5; row >= 0; row-- {
		sum := b[row]
		for k := row + 1; k < 6; k++ {
			sum -= a[row][k] * x[k]
		}
		x[row] = sum / a[row][row]
	}
	return x, true
}
