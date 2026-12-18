// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"math"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// foldWorld generates a small world with enough samples to show a belt: 94
// samples at 2500 km spacing on Earth's radius.
func foldWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 2500
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// foldBeltWorld prepares a world where the second half of the samples is one
// overriding plate, a subduction front vertex sits at the middle sample, and
// every sample records a full fold cue. It returns the world and the front
// sample's index.
func foldBeltWorld(t *testing.T) (*yaee.World, int) {
	t.Helper()
	w := foldWorld(t)
	w.PlateLineage = &yaee.PlateLineage{FinalPlates: []uint64{100, 200}}
	plate := w.Attribute(yaee.AttrPlate)
	for i := range plate.Int32s {
		if i < len(plate.Int32s)/2 {
			plate.Int32s[i] = 0
		} else {
			plate.Int32s[i] = 1
		}
	}
	fold := w.Attribute(yaee.AttrFoldDirection)
	if fold == nil {
		t.Fatal("generated world has no fold direction")
	}
	front := len(w.Positions) / 2
	for i, p := range w.Positions {
		axis := normalizeVec(crossVec(p, [3]float64{0, 0, 1}))
		if lengthVec(axis) == 0 {
			axis = normalizeVec(crossVec(p, [3]float64{0, 1, 0}))
		}
		f := crossVec(axis, p)
		for k := range 3 {
			fold.Float64s[3*i+k] = f[k] * 5
		}
	}
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		Type:               yaee.SubductionFrontTypeSubductionFront,
		StartTime:          0,
		EndTime:            1,
		OverridingIdentity: 200,
		DowngoingIdentity:  100,
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[front]}},
	}}
	return w, front
}

// foldBeltAt builds the fold_belt layer directly for params.
func foldBeltAt(t *testing.T, w *yaee.World, params fengine.Params) (*fengine.Env, *foldBelt) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newFoldBelt(env, 9, params)
	if err != nil {
		t.Fatal(err)
	}
	return env, feature.(*foldBelt)
}

// beltDirections returns query directions the belt may reach: every sample
// plus points along the arc from the front to every other sample.
func beltDirections(w *yaee.World, front int) [][3]float64 {
	dirs := append([][3]float64(nil), w.Positions...)
	for j := range w.Positions {
		if j == front {
			continue
		}
		for k := 1; k <= 12; k++ {
			dirs = append(dirs, slerp(w.Positions[front], w.Positions[j], float64(k)/13))
		}
	}
	return dirs
}

// slerp returns the unit direction a fraction t of the way from a to b.
func slerp(a, b [3]float64, t float64) [3]float64 {
	angle := angleBetween(a, b)
	s := math.Sin(angle)
	if s == 0 {
		return a
	}
	wa := math.Sin((1-t)*angle) / s
	wb := math.Sin(t*angle) / s
	return normalizeVec([3]float64{
		a[0]*wa + b[0]*wb,
		a[1]*wa + b[1]*wb,
		a[2]*wa + b[2]*wb,
	})
}

// spacedQuery returns a query at p asking for detail at the given spacing.
func spacedQuery(p [3]float64, spacing float64) fengine.Query {
	return fengine.Query{Point: fengine.Point{P: p}, SpacingKm: spacing}
}

// TestFoldBeltWithoutAFrontGivesNothing: the front is the belt's spine, so a
// world with no subduction front gets a zero modifier even with a fold cue.
func TestFoldBeltWithoutAFrontGivesNothing(t *testing.T) {
	w, _ := foldBeltWorld(t)
	w.SubductionFrontHistory = nil
	env, feature := foldBeltAt(t, w, nil)
	for _, p := range w.Positions {
		if m := feature.Eval(query(p), env); m.DZ != 0 || m.Influence != 0 {
			t.Fatalf("no front gave %+v, want no effect", m)
		}
	}
}

// TestFoldBeltAgeFadesBelt: an old orogeny gives a lower belt, and
// max_age_my 0 turns the fade off.
func TestFoldBeltAgeFadesBelt(t *testing.T) {
	freshWorld, front := foldBeltWorld(t)
	setOrogeny(t, freshWorld, yaee.OrogenyAndean, 0)
	oldWorld, _ := foldBeltWorld(t)
	setOrogeny(t, oldWorld, yaee.OrogenyAndean, 300)

	freshEnv, fresh := foldBeltAt(t, freshWorld, nil)
	oldEnv, old := foldBeltAt(t, oldWorld, nil)

	freshMax, oldMax := math.Inf(-1), math.Inf(-1)
	freshSum, oldSum := 0.0, 0.0
	for _, p := range beltDirections(freshWorld, front) {
		f := fresh.Eval(query(p), freshEnv).DZ
		o := old.Eval(query(p), oldEnv).DZ
		freshMax, oldMax = max(freshMax, f), max(oldMax, o)
		freshSum += max(0, f)
		oldSum += max(0, o)
	}
	if !(freshMax > oldMax) {
		t.Fatalf("fresh belt peaks at %v, not above the 300 My old belt's %v", freshMax, oldMax)
	}
	if !(freshSum > oldSum) {
		t.Fatalf("fresh belt totals %v, not above the old belt's %v", freshSum, oldSum)
	}

	// Smoother: at 50 km spacing only the coarsest fold ratio survives, so the
	// difference from the finest answer is the fine band. It is a smaller
	// share of an old belt's relief than of a fresh one's.
	var freshResidual, freshTotal, oldResidual, oldTotal float64
	for _, p := range beltDirections(freshWorld, front) {
		f0, fc := fresh.Eval(query(p), freshEnv).DZ, fresh.Eval(spacedQuery(p, 50), freshEnv).DZ
		o0, oc := old.Eval(query(p), oldEnv).DZ, old.Eval(spacedQuery(p, 50), oldEnv).DZ
		freshResidual += math.Abs(f0 - fc)
		freshTotal += math.Abs(f0)
		oldResidual += math.Abs(o0 - oc)
		oldTotal += math.Abs(o0)
	}
	if freshShare, oldShare := freshResidual/freshTotal, oldResidual/oldTotal; !(oldShare < freshShare) {
		t.Fatalf("old belt's fine-band share %v is not below the fresh belt's %v", oldShare, freshShare)
	}

	// max_age_my 0 ignores the age: the old world then answers exactly as
	// the fresh one does.
	_, oldNoFade := foldBeltAt(t, oldWorld, fengine.Params{"max_age_my": 0})
	for _, p := range beltDirections(oldWorld, front) {
		if a, b := fresh.Eval(query(p), freshEnv).DZ, oldNoFade.Eval(query(p), oldEnv).DZ; a != b {
			t.Fatalf("with max_age_my 0 the old belt gave %v, want the fresh %v", b, a)
		}
	}
}

// TestFoldBeltForelandAndBackArcLows: each low only lowers the belt, and each
// stays on its own side of the crest.
func TestFoldBeltForelandAndBackArcLows(t *testing.T) {
	w, front := foldBeltWorld(t)
	env, base := foldBeltAt(t, w, nil)
	_, noForeland := foldBeltAt(t, w, fengine.Params{"foreland_fraction": 0})
	_, noBackarc := foldBeltAt(t, w, fengine.Params{"backarc_fraction": 0})

	foreland, backarc := false, false
	for _, p := range beltDirections(w, front) {
		corners, weights := env.SampleWeights(p)
		distance, ok := base.distanceAt(corners, weights)
		if !ok {
			continue
		}
		z := base.Eval(query(p), env).DZ
		if zFore := noForeland.Eval(query(p), env).DZ; z != zFore {
			if !(z < zFore) {
				t.Fatalf("foreland low raised the belt at %v km: %v vs %v", distance, z, zFore)
			}
			if distance <= base.peak {
				t.Fatalf("foreland low reached the oceanward side at %v km", distance)
			}
			foreland = true
		}
		if zBack := noBackarc.Eval(query(p), env).DZ; z != zBack {
			if !(z < zBack) {
				t.Fatalf("back-arc low raised the belt at %v km: %v vs %v", distance, z, zBack)
			}
			if distance >= base.peak {
				t.Fatalf("back-arc low reached the landward side at %v km", distance)
			}
			backarc = true
		}
	}
	if !foreland {
		t.Fatal("no query showed the foreland low")
	}
	if !backarc {
		t.Fatal("no query showed the back-arc low")
	}
}

// TestFoldBeltDamageZoneRoughness: the damage roughness around cracks changes
// the belt, and a damage noise below the query spacing contributes nothing.
func TestFoldBeltDamageZoneRoughness(t *testing.T) {
	w, front := foldBeltWorld(t)
	env, base := foldBeltAt(t, w, nil)
	_, none := foldBeltAt(t, w, fengine.Params{"damage_roughness": 0})
	_, tiny := foldBeltAt(t, w, fengine.Params{"damage_size_km": 10})

	changed := false
	for _, p := range beltDirections(w, front) {
		if base.Eval(query(p), env).DZ != none.Eval(query(p), env).DZ {
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("damage roughness changed nothing at the finest spacing")
	}

	// A 10 km noise has no octave at or above 40 km spacing, so it is fully
	// banded out and must contribute exactly nothing.
	for _, p := range beltDirections(w, front) {
		q := spacedQuery(p, 40)
		if a, b := tiny.Eval(q, env).DZ, none.Eval(q, env).DZ; a != b {
			t.Fatalf("a 10 km damage noise contributed %v at 40 km spacing", a-b)
		}
	}
}

// TestRotateTangent: the rotation keeps a tangent vector tangent and unit,
// and turns it by exactly the requested angle.
func TestRotateTangent(t *testing.T) {
	p := normalizeVec([3]float64{1, 2, 3})
	v := normalizeVec(crossVec(p, [3]float64{0, 1, 0}))
	for _, angle := range []float64{0, math.Pi / 6, math.Pi / 2, math.Pi} {
		r := rotateTangent(p, v, angle)
		if math.Abs(lengthVec(r)-1) > 1e-12 {
			t.Fatalf("rotated vector has length %v, want 1", lengthVec(r))
		}
		if math.Abs(dotVec(r, p)) > 1e-12 {
			t.Fatalf("rotated vector left the tangent plane: %v", dotVec(r, p))
		}
		if got, want := dotVec(r, v), math.Cos(angle); math.Abs(got-want) > 1e-12 {
			t.Fatalf("rotation by %v gives dot %v, want %v", angle, got, want)
		}
	}
}

// TestFoldBeltConjugateFractures: the conjugate sets change the belt, their
// angle matters, a set finer than the query spacing contributes nothing, and
// the same seed rebuilds them.
func TestFoldBeltConjugateFractures(t *testing.T) {
	w, front := foldBeltWorld(t)
	env, base := foldBeltAt(t, w, nil)
	_, none := foldBeltAt(t, w, fengine.Params{"conjugate_amplitude": 0})
	_, steep := foldBeltAt(t, w, fengine.Params{"conjugate_angle_deg": 70})
	changed, angled := false, false
	for _, p := range beltDirections(w, front) {
		z := base.Eval(query(p), env).DZ
		if z != none.Eval(query(p), env).DZ {
			changed = true
		}
		if z != steep.Eval(query(p), env).DZ {
			angled = true
		}
	}
	if !changed {
		t.Fatal("conjugate fractures changed nothing at the finest spacing")
	}
	if !angled {
		t.Fatal("the conjugate angle changed nothing")
	}
	// A 10 km network has no octave at or above 40 km spacing, so it is fully
	// banded out and must contribute exactly nothing.
	_, tiny := foldBeltAt(t, w, fengine.Params{"conjugate_size_km": 10})
	for _, p := range beltDirections(w, front) {
		q := spacedQuery(p, 40)
		if a, b := tiny.Eval(q, env).DZ, none.Eval(q, env).DZ; a != b {
			t.Fatalf("a 10 km conjugate network contributed %v at 40 km spacing", a-b)
		}
	}
	_, again := foldBeltAt(t, w, nil)
	for _, p := range beltDirections(w, front) {
		if a, b := base.Eval(query(p), env).DZ, again.Eval(query(p), env).DZ; a != b {
			t.Fatalf("same seed rebuilt gave %v, want %v", b, a)
		}
	}
}

// TestFoldBeltOffsetMarkers: the strike-slip markers change the belt, their
// lateral slip matters, a marker spacing the query cannot show drops them,
// and the same seed rebuilds them.
func TestFoldBeltOffsetMarkers(t *testing.T) {
	w, front := foldBeltWorld(t)
	env, base := foldBeltAt(t, w, nil)
	if !base.hasReference {
		t.Fatal("the test belt has no along-strike reference")
	}
	_, none := foldBeltAt(t, w, fengine.Params{"offset_marker_amplitude": 0})
	_, noSlip := foldBeltAt(t, w, fengine.Params{"offset_slip_km": 0})
	changed, slipped := false, false
	for _, p := range beltDirections(w, front) {
		z := base.Eval(query(p), env).DZ
		if z != none.Eval(query(p), env).DZ {
			changed = true
		}
		if z != noSlip.Eval(query(p), env).DZ {
			slipped = true
		}
	}
	if !changed {
		t.Fatal("offset markers changed nothing at the finest spacing")
	}
	if !slipped {
		t.Fatal("the lateral slip changed nothing")
	}
	// 40 km markers need 80 km spacing to show; at 100 km they are dropped.
	_, fine := foldBeltAt(t, w, fengine.Params{"offset_marker_km": 40})
	for _, p := range beltDirections(w, front) {
		q := spacedQuery(p, 100)
		if a, b := fine.Eval(q, env).DZ, none.Eval(q, env).DZ; a != b {
			t.Fatalf("40 km markers contributed %v at 100 km spacing", a-b)
		}
	}
	_, again := foldBeltAt(t, w, nil)
	for _, p := range beltDirections(w, front) {
		if a, b := base.Eval(query(p), env).DZ, again.Eval(query(p), env).DZ; a != b {
			t.Fatalf("same seed rebuilt gave %v, want %v", b, a)
		}
	}
}

// TestFoldBeltIntermontaneBasins: the basins between thrusts only lower the
// belt, they change it, and a cluster field finer than the query spacing
// contributes nothing.
func TestFoldBeltIntermontaneBasins(t *testing.T) {
	w, front := foldBeltWorld(t)
	env, base := foldBeltAt(t, w, nil)
	_, none := foldBeltAt(t, w, fengine.Params{"intermontane_fraction": 0})
	changed := false
	for _, p := range beltDirections(w, front) {
		z, zNone := base.Eval(query(p), env).DZ, none.Eval(query(p), env).DZ
		if z > zNone {
			t.Fatalf("intermontane basins raised the belt: %v vs %v", z, zNone)
		}
		if z != zNone {
			changed = true
		}
	}
	if !changed {
		t.Fatal("intermontane basins changed nothing")
	}
	// A 10 km cluster field has no octave at or above 40 km spacing.
	_, tiny := foldBeltAt(t, w, fengine.Params{"intermontane_size_km": 10})
	for _, p := range beltDirections(w, front) {
		q := spacedQuery(p, 40)
		if a, b := tiny.Eval(q, env).DZ, none.Eval(q, env).DZ; a != b {
			t.Fatalf("a 10 km basin cluster contributed %v at 40 km spacing", a-b)
		}
	}
}

// TestFoldBeltBoundsContainEffect: every point with an effect lies inside the
// declared bounding cap.
func TestFoldBeltBoundsContainEffect(t *testing.T) {
	w, front := foldBeltWorld(t)
	env, feature := foldBeltAt(t, w, nil)
	bounds := feature.Bounds()
	for _, p := range beltDirections(w, front) {
		m := feature.Eval(query(p), env)
		if m.Influence == 0 && m.DZ == 0 {
			continue
		}
		if !bounds.Contains(p) {
			t.Fatalf("effect %+v at %v lies outside the bounds %+v", m, p, bounds)
		}
	}
}
