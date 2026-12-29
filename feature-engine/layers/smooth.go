// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"
	"sync"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// smoothReach is the radius, in units of the mean sample spacing, of the
// smooth surface lookup's weighted local fit. A fixed radius, not a fixed
// count of neighbours: every sample inside it contributes, with a kernel
// that reaches exactly zero at the radius, so the fit is a continuous
// function of the query point. With a fixed count the support changes
// discontinuously at Voronoi boundaries and the fitted value jumps there.
const smoothReach = 2.5

// negligible is the magnitude below which a smooth fit is treated as zero.
// The fit mixes neighbours, so a field that is zero around p can come out as
// rounding residue instead of exactly 0.
const negligible = 1e-9

func init() {
	// The smooth quadratic is the surface lookup the engine uses for its base
	// elevation, so the C API, the Python binding, and the tile renderer draw
	// the same surface.
	fengine.RegisterSurfaceLookup(SmoothScalar)
}

// smoothFit is the point-only preparation of the smooth fits at one point:
// the nearest samples, their kernel weights, their basis values, and the
// factored normal matrix. One Eval typically asks for several fields at the
// same point, so a fit is prepared once and solved per field.
type smoothFit struct {
	prepared   bool
	p          [3]float64
	h          float64
	candidates []int32 // scratch: points inside the kernel radius
	index      []int32
	weight     []float64
	basis      [][6]float64
	scale      [6]float64
	lu         [6][6]float64
	pivots     [6]int
	ok         bool
}

// fits is the scratch pool of smooth fits. Each lookup takes one, prepares it
// for its point (a no-op when it is already prepared there), and returns it.
var fits = sync.Pool{New: func() any { return &smoothFit{} }}

// prepare caches everything that depends only on the point.
func (f *smoothFit) prepare(p [3]float64, h float64, tree *pointTree) {
	if f.prepared && f.p == p && f.h == h {
		return
	}
	f.prepared, f.p, f.h = true, p, h
	e1, e2 := tangentBasis(p)
	f.index = f.index[:0]
	f.weight = f.weight[:0]
	f.basis = f.basis[:0]
	if !(h > 0) {
		f.lu, f.pivots, f.ok = [6][6]float64{}, [6]int{}, false
		return
	}
	radius := smoothReach * h
	// The kernel subtracts its value at the cutoff so a sample entering the
	// support has weight exactly zero: the weighted fit then changes
	// continuously as the support changes.
	cutoff := math.Exp(-smoothReach * smoothReach)
	f.candidates = tree.within(p, radius, f.candidates[:0])
	var ata [6][6]float64
	for _, i := range f.candidates {
		q := tree.points[i]
		x := dotVec(q, e1)
		y := dotVec(q, e2)
		w := math.Exp(-(x*x+y*y)/(h*h)) - cutoff
		if !(w > 0) {
			continue
		}
		basis := [6]float64{1, x, y, x * x, x * y, y * y}
		f.index = append(f.index, i)
		f.weight = append(f.weight, w)
		f.basis = append(f.basis, basis)
		for r := range 6 {
			for c := range 6 {
				ata[r][c] += w * basis[r] * basis[c]
			}
		}
	}
	f.lu, f.pivots, f.ok = factor6(equilibrate(ata, &f.scale))
}

// value returns the fitted field at the prepared point.
func (f *smoothFit) value(field []float64) float64 {
	// A constant neighborhood has a constant answer. On a tiny world the
	// normal equations can be so ill-conditioned that rounding turns a field
	// that is 1 everywhere into 0; returning the value directly avoids the
	// solve and is what the fit means.
	if len(f.index) > 0 {
		first := field[f.index[0]]
		constant := true
		for _, i := range f.index[1:] {
			if field[i] != first {
				constant = false
				break
			}
		}
		if constant {
			return first
		}
	}
	if !f.ok {
		// Too few independent samples: fall back to a weighted average.
		var sum, total float64
		for k, i := range f.index {
			sum += f.weight[k] * field[i]
			total += f.weight[k]
		}
		if total > 0 {
			return sum / total
		}
		return 0
	}
	var atb [6]float64
	for k, i := range f.index {
		w := f.weight[k]
		basis := f.basis[k]
		value := field[i]
		for r := range 6 {
			atb[r] += w * basis[r] * value
		}
	}
	for r := range 6 {
		atb[r] *= f.scale[r]
	}
	coef := solve6(f.lu, f.pivots, atb)
	return f.scale[0] * coef[0]
}

// equilibrate scales a symmetric matrix to a unit diagonal and records the
// scaling, so a rank test on the result is about collinearity rather than
// columns in different units. A zero diagonal column gets a zero scale, which
// leaves the matrix singular and the fit falls back.
func equilibrate(a [6][6]float64, scale *[6]float64) [6][6]float64 {
	for r := range 6 {
		if a[r][r] > 0 {
			scale[r] = 1 / math.Sqrt(a[r][r])
		} else {
			scale[r] = 0
		}
	}
	var scaled [6][6]float64
	for r := range 6 {
		for c := range 6 {
			scaled[r][c] = scale[r] * a[r][c] * scale[c]
		}
	}
	return scaled
}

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
	return SmoothField(env, p, a.Float64s), true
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
	fit := fits.Get().(*smoothFit)
	defer fits.Put(fit)
	fit.prepare(p, h, tree)
	return fit.value(field)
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

// factor6 returns the LU decomposition and pivot rows of a. ok is false when
// a is singular, judged against the matrix's own scale: an absolute threshold
// would accept a system whose pivots are 1e-10 of its largest entry, whose
// solution is then rounding noise.
func factor6(a [6][6]float64) (lu [6][6]float64, pivots [6]int, ok bool) {
	lu = a
	scale := 0.0
	for r := range 6 {
		for c := range 6 {
			scale = max(scale, math.Abs(a[r][c]))
		}
	}
	if !(scale > 0) {
		return [6][6]float64{}, [6]int{}, false
	}
	for col := range 6 {
		pivot := col
		for row := col + 1; row < 6; row++ {
			if math.Abs(lu[row][col]) > math.Abs(lu[pivot][col]) {
				pivot = row
			}
		}
		if math.Abs(lu[pivot][col]) < 1e-10*scale {
			return [6][6]float64{}, [6]int{}, false
		}
		pivots[col] = pivot
		if pivot != col {
			lu[pivot], lu[col] = lu[col], lu[pivot]
		}
		for row := col + 1; row < 6; row++ {
			f := lu[row][col] / lu[col][col]
			for k := col; k < 6; k++ {
				lu[row][k] -= f * lu[col][k]
			}
			lu[row][col] = f
		}
	}
	return lu, pivots, true
}

// solve6 solves LU x = b, from factor6.
func solve6(lu [6][6]float64, pivots [6]int, b [6]float64) [6]float64 {
	for col := range 6 {
		if pivot := pivots[col]; pivot != col {
			b[pivot], b[col] = b[col], b[pivot]
		}
		for row := col + 1; row < 6; row++ {
			b[row] -= lu[row][col] * b[col]
		}
	}
	var x [6]float64
	for row := 5; row >= 0; row-- {
		sum := b[row]
		for k := row + 1; k < 6; k++ {
			sum -= lu[row][k] * x[k]
		}
		x[row] = sum / lu[row][row]
	}
	return x
}
