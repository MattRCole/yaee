// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"
	"testing"
)

// TestFitQuadraticReproducesAQuadratic: a quadratic in the tangent plane is
// recovered exactly from samples on the sphere, so the smooth surface lookup
// carries no triangle bias.
func TestFitQuadraticReproducesAQuadratic(t *testing.T) {
	p := normalizeVec([3]float64{0.2, 0.7, -0.3})
	e1, e2 := tangentBasis(p)
	var points [][3]float64
	var values []float64
	want := 1.7
	for i := range 400 {
		x := (hash01(3, int64(i), 1, 0) - 0.5) * 0.05
		y := (hash01(3, int64(i), 2, 0) - 0.5) * 0.05
		q := normalizeVec([3]float64{
			p[0] + x*e1[0] + y*e2[0],
			p[1] + x*e1[1] + y*e2[1],
			p[2] + x*e1[2] + y*e2[2],
		})
		points = append(points, q)
		xx, yy := dotVec(q, e1), dotVec(q, e2)
		values = append(values, want+2*xx-3*yy+0.5*xx*xx+xx*yy-2*yy*yy)
	}
	tree := newPointTree(points)
	fit := &smoothFit{}
	fit.prepare(p, 0.01, tree)
	if got := fit.value(values); math.Abs(got-want) > 1e-6 {
		t.Fatalf("fit at the centre = %v, want %v", got, want)
	}
}
