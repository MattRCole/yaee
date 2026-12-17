// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"math"
	"slices"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// tinyWorld generates the smallest usable world.
func tinyWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 10000
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// setOrogeny gives every sample the same last orogeny and orogeny age.
func setOrogeny(t *testing.T, w *yaee.World, kind uint8, age float64) {
	t.Helper()
	orogeny := w.Attribute(yaee.AttrOrogenyType)
	if orogeny == nil {
		t.Fatal("generated world has no orogeny type")
	}
	for i := range orogeny.Uint8s {
		orogeny.Uint8s[i] = kind
	}
	if orogenyAge := w.Attribute(yaee.AttrOrogenyAge); orogenyAge != nil {
		for i := range orogenyAge.Float64s {
			orogenyAge.Float64s[i] = age
		}
	}
}

func stack(t *testing.T, w *yaee.World, typ string, seed uint64) (*fengine.Env, *fengine.Composer) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: typ, Enabled: true, Weight: 1, Seed: seed,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return env, composer
}

// query returns a finest-detail query at the direction p.
func query(p [3]float64) fengine.Query {
	return fengine.Query{Point: fengine.Point{P: p}}
}

func TestFeatureTypesAreRegistered(t *testing.T) {
	for _, typ := range []string{AndeanBelt, HimalayanBelt, OceanRidge, CollisionBelt, RiftRelief, ArcVolcanoes, FloodBasalt, TransformFabric, IntracratonicBasin, Trench, Forearc, FoldBelt, ContinentalMargin} {
		if !slices.Contains(fengine.Types(), typ) {
			t.Errorf("%q is not registered; types are %v", typ, fengine.Types())
		}
	}
}

func TestOrogenyBeltMaskAndDeterminism(t *testing.T) {
	for _, tt := range []struct {
		typ  string
		kind uint8
	}{
		{AndeanBelt, yaee.OrogenyAndean},
		{HimalayanBelt, yaee.OrogenyHimalayan},
	} {
		t.Run(tt.typ, func(t *testing.T) {
			w := tinyWorld(t)
			setOrogeny(t, w, tt.kind, 0)
			env, composer := stack(t, w, tt.typ, 11)
			p := query(w.Positions[0])

			r := composer.Evaluate(p, env)
			if len(r.Contributions) != 1 || r.Contributions[0].Influence < 0.99 || !(r.Z > 0) {
				t.Fatalf("fresh belt gave %+v, want influence 1 and a rise", r)
			}
			if again := composer.Z(p, env); again != r.Z {
				t.Fatalf("same query gave %v then %v", r.Z, again)
			}
			_, rebuilt := stack(t, w, tt.typ, 11)
			if got := rebuilt.Z(p, env); got != r.Z {
				t.Fatalf("same seed rebuilt gave %v, want %v", got, r.Z)
			}
		})
	}
}

func TestOrogenyBeltIgnoresOtherKinds(t *testing.T) {
	w := tinyWorld(t)
	setOrogeny(t, w, yaee.OrogenyHimalayan, 0)
	env, composer := stack(t, w, AndeanBelt, 11)
	if z := composer.Z(query(w.Positions[0]), env); z != 0 {
		t.Fatalf("Andean layer on Himalayan crust gave %v, want 0", z)
	}
}

func TestOrogenyBeltFadesWithAge(t *testing.T) {
	fresh := tinyWorld(t)
	setOrogeny(t, fresh, yaee.OrogenyAndean, 0)
	old := tinyWorld(t)
	setOrogeny(t, old, yaee.OrogenyAndean, 200)
	freshEnv, freshComposer := stack(t, fresh, AndeanBelt, 3)
	oldEnv, oldComposer := stack(t, old, AndeanBelt, 3)
	freshZ := freshComposer.Z(query(fresh.Positions[0]), freshEnv)
	oldZ := oldComposer.Z(query(old.Positions[0]), oldEnv)
	if !(freshZ > oldZ) {
		t.Fatalf("fresh belt %v is not above the 200 My old belt %v", freshZ, oldZ)
	}
}

func TestOceanRidgeMasksByCrust(t *testing.T) {
	w := tinyWorld(t)
	crust := w.Attribute(yaee.AttrCrustType)
	age := w.Attribute(yaee.AttrOceanicAge)
	if crust == nil || age == nil {
		t.Fatal("generated world lacks crust type or oceanic age")
	}
	for i := range crust.Uint8s {
		crust.Uint8s[i] = yaee.CrustOceanic
		age.Float64s[i] = 300
	}
	age.Float64s[0] = 0
	env, composer := stack(t, w, OceanRidge, 5)
	young := composer.Z(query(w.Positions[0]), env)
	old := composer.Z(query(w.Positions[1]), env)
	if !(young > 0) || !(young > 10*old) {
		t.Fatalf("young ridge %v is not well above old seafloor %v", young, old)
	}

	// A world of continental crust gives no ridge at all.
	land := tinyWorld(t)
	landCrust := land.Attribute(yaee.AttrCrustType)
	for i := range landCrust.Uint8s {
		landCrust.Uint8s[i] = yaee.CrustContinental
	}
	landEnv, landComposer := stack(t, land, OceanRidge, 5)
	if z := landComposer.Z(query(land.Positions[0]), landEnv); z != 0 {
		t.Fatalf("continental world gave %v, want 0", z)
	}
}

func TestCollisionBeltUsesFootprint(t *testing.T) {
	w := tinyWorld(t)
	w.CollisionHistory = []yaee.CollisionEvent{{
		Time: 10,
		Samples: []yaee.CollisionSample{
			{Sample: 0, Influence: 1, FoldDirection: [3]float64{0, 0, 1}},
		},
	}}
	env, composer := stack(t, w, CollisionBelt, 9)
	if z := composer.Z(query(w.Positions[0]), env); !(z > 0) {
		t.Fatalf("collision footprint gave %v, want a rise", z)
	}
	// Interpolation at a sample can bleed ~1e-17 of a neighbour, so an
	// unaffected sample is required to be negligible, not exactly zero.
	if z := composer.Z(query(w.Positions[2]), env); z > 1e-9 {
		t.Fatalf("sample without a footprint gave %v, want ~0", z)
	}
}

func TestRiftReliefNeedsDivergence(t *testing.T) {
	w := tinyWorld(t)
	for i := range w.PlateMotions {
		w.PlateMotions[i].AngularSpeed = 0
	}
	env, composer := stack(t, w, RiftRelief, 4)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("motionless plates gave rift relief %v, want 0", z)
		}
	}
}

func TestRiftReliefAlongDivergentBoundary(t *testing.T) {
	w := tinyWorld(t)
	w.PlateMotions[0] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}}
	w.PlateMotions[1] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}
	env, composer := stack(t, w, RiftRelief, 4)

	lowest := 0.0
	for _, p := range w.Positions {
		lowest = min(lowest, composer.Z(query(p), env))
	}
	if !(lowest < 0) {
		t.Fatalf("divergent boundary gave no trough: lowest %v", lowest)
	}

	// Same seed and parameters give the same profile.
	_, again := stack(t, w, RiftRelief, 4)
	for _, p := range w.Positions {
		if a, b := composer.Z(query(p), env), again.Z(query(p), env); a != b {
			t.Fatalf("same stack rebuilt gave %v then %v", a, b)
		}
	}

	// With both relief components at zero the layer changes nothing.
	zero, err := fengine.Build(env, []fengine.Layer{{
		Type: RiftRelief, Enabled: true, Weight: 1, Seed: 4,
		Params: fengine.Params{"valley_depth_km": 0, "shoulder_height_km": 0},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range w.Positions {
		if z := zero.Z(query(p), env); z != 0 {
			t.Fatalf("zeroed rift relief gave %v, want 0", z)
		}
	}
}

func TestArcVolcanoesNeedFronts(t *testing.T) {
	w := tinyWorld(t) // duration 0: no subduction-front snapshots
	env, composer := stack(t, w, ArcVolcanoes, 6)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("no fronts gave volcano relief %v, want 0", z)
		}
	}
}

func TestArcVolcanoesAlongFront(t *testing.T) {
	w := tinyWorld(t)
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		Type:      yaee.SubductionFrontTypeSubductionFront,
		StartTime: 0, EndTime: 1,
		Vertices: []yaee.SubductionFrontVertex{{Position: w.Positions[0]}},
	}}
	env, composer := stack(t, w, ArcVolcanoes, 6)
	if z := composer.Z(query(w.Positions[0]), env); !(z > 0) {
		t.Fatalf("cone at the front gave %v, want a rise", z)
	}
	// A cone is local: another sample is far outside its radius.
	if z := composer.Z(query(w.Positions[3]), env); z > 1e-9 {
		t.Fatalf("far sample gave %v, want ~0", z)
	}
	_, again := stack(t, w, ArcVolcanoes, 6)
	if a, b := composer.Z(query(w.Positions[0]), env), again.Z(query(w.Positions[0]), env); a != b {
		t.Fatalf("same stack rebuilt gave %v then %v", a, b)
	}
}

func TestIntracratonicBasinMasksContinents(t *testing.T) {
	w := tinyWorld(t)
	crust := w.Attribute(yaee.AttrCrustType)
	for i := range crust.Uint8s {
		crust.Uint8s[i] = yaee.CrustContinental
	}
	const seed = 4
	env, composer := stack(t, w, IntracratonicBasin, seed)
	feature, err := newIntracratonicBasin(env, seed, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	basins := feature.(*intracratonicBasin)
	if len(basins.centres) == 0 {
		t.Fatal("a continental world gave no basin centres")
	}
	centre := basins.centres[0]
	r := composer.Evaluate(query(centre), env)
	if !(r.Z < 0) {
		t.Fatalf("basin centre gave %v, want a depression", r.Z)
	}
	_, again := stack(t, w, IntracratonicBasin, seed)
	if got := again.Z(query(centre), env); got != r.Z {
		t.Fatalf("same seed rebuilt gave %v, want %v", got, r.Z)
	}

	ocean := tinyWorld(t)
	oceanCrust := ocean.Attribute(yaee.AttrCrustType)
	for i := range oceanCrust.Uint8s {
		oceanCrust.Uint8s[i] = yaee.CrustOceanic
	}
	oceanEnv, oceanComposer := stack(t, ocean, IntracratonicBasin, seed)
	if z := oceanComposer.Z(query(centre), oceanEnv); z != 0 {
		t.Fatalf("oceanic world gave %v, want 0", z)
	}

	none, err := fengine.Build(env, []fengine.Layer{{
		Type: IntracratonicBasin, Enabled: true, Weight: 1, Seed: seed,
		Params: fengine.Params{"basins": 0},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if z := none.Z(query(centre), env); z != 0 {
		t.Fatalf("zero basins gave %v, want 0", z)
	}
}

func TestIntracratonicBasinStaysOffCoasts(t *testing.T) {
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newIntracratonicBasin(env, 4, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	basin := feature.(*intracratonicBasin)
	crust := w.Attribute(yaee.AttrCrustType)
	if crust == nil || crust.Type != yaee.Uint8 {
		t.Fatal("generated world has no crust type")
	}
	ocean := env.OceanDistances()
	for k, centre := range basin.centres {
		if s := env.NearestSample(centre); ocean[s] < basin.radii[k] {
			t.Fatalf("basin %d: centre is %.0f km from ocean, radius %.0f", k, ocean[s], basin.radii[k])
		}
	}
	count := 0
	for i, c := range crust.Uint8s {
		if c != yaee.CrustOceanic {
			continue
		}
		count++
		if m := basin.Eval(query(w.Positions[i]), env); m.Influence != 0 || m.DZ != 0 {
			t.Fatalf("oceanic sample %d gave %+v, want no effect", i, m)
		}
	}
	if count == 0 {
		t.Skip("the tiny world is all continental")
	}
	// A point inside a triangle is ocean when its nearest sample is, and the
	// basin must be exactly zero there too.
	for _, tri := range w.Triangles {
		var sum [3]float64
		for _, s := range tri {
			for k := range 3 {
				sum[k] += w.Positions[s][k]
			}
		}
		p := normalizeVec(sum)
		if crust.Uint8s[env.NearestSample(p)] != yaee.CrustOceanic {
			continue
		}
		if m := basin.Eval(query(p), env); m.Influence != 0 || m.DZ != 0 {
			t.Fatalf("ocean point in triangle %v gave %+v, want no effect", tri, m)
		}
	}
}

func TestTrenchCutsDowngoingSide(t *testing.T) {
	w := tinyWorld(t)
	w.PlateLineage = &yaee.PlateLineage{FinalPlates: []uint64{100, 200}}
	plate := w.Attribute(yaee.AttrPlate)
	for i := range plate.Int32s {
		if i < len(plate.Int32s)/2 {
			plate.Int32s[i] = 0
		} else {
			plate.Int32s[i] = 1
		}
	}
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		Type:               yaee.SubductionFrontTypeSubductionFront,
		StartTime:          0,
		EndTime:            1,
		OverridingIdentity: 200,
		DowngoingIdentity:  100,
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[0]}},
	}}
	env, composer := stack(t, w, Trench, 3)
	if z := composer.Z(query(w.Positions[0]), env); !(z < 0) {
		t.Fatalf("downgoing front sample gave %v, want a trough", z)
	}
	for i, label := range plate.Int32s {
		if label != 1 {
			continue
		}
		if z := composer.Z(query(w.Positions[i]), env); z != 0 {
			t.Fatalf("overriding sample %d gave %v, want 0", i, z)
		}
	}
	_, again := stack(t, w, Trench, 3)
	if a, b := composer.Z(query(w.Positions[0]), env), again.Z(query(w.Positions[0]), env); a != b {
		t.Fatalf("same stack rebuilt gave %v then %v", a, b)
	}
}

func TestForearcFollowsOverridingSide(t *testing.T) {
	w := tinyWorld(t)
	w.PlateLineage = &yaee.PlateLineage{FinalPlates: []uint64{100, 200}}
	plate := w.Attribute(yaee.AttrPlate)
	for i := range plate.Int32s {
		if i < len(plate.Int32s)/2 {
			plate.Int32s[i] = 0
		} else {
			plate.Int32s[i] = 1
		}
	}
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		Type:               yaee.SubductionFrontTypeSubductionFront,
		StartTime:          0,
		EndTime:            1,
		OverridingIdentity: 200,
		DowngoingIdentity:  100,
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[1]}},
	}}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: Forearc, Enabled: true, Weight: 1, Seed: 3,
		Params: fengine.Params{"high_offset_km": 0, "basin_depth_km": 0},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if z := composer.Z(query(w.Positions[1]), env); !(z > 0) {
		t.Fatalf("overriding front sample gave %v, want an outer-arc high", z)
	}
	if z := composer.Z(query(w.Positions[0]), env); z != 0 {
		t.Fatalf("downgoing sample gave %v, want 0", z)
	}
}

// TestFrontDistanceIsMetric checks that the distance to a front is the
// great-circle length of the shortest path, not a count of hops: equal-hop
// contours on a triangular lattice are hexagons, which banded the narrow
// layers drawn from this field.
func TestFrontDistanceIsMetric(t *testing.T) {
	w := tinyWorld(t)
	w.PlateLineage = &yaee.PlateLineage{FinalPlates: []uint64{100}}
	plate := w.Attribute(yaee.AttrPlate)
	for i := range plate.Int32s {
		plate.Int32s[i] = 0
	}
	const seed = 1
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		Type:               yaee.SubductionFrontTypeSubductionFront,
		StartTime:          0,
		EndTime:            1,
		OverridingIdentity: 100,
		DowngoingIdentity:  100,
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[seed]}},
	}}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	distance := frontDistance(env, frontOverriding)
	if distance[seed] != 0 {
		t.Fatalf("front sample distance = %v, want 0", distance[seed])
	}
	offsets, neighbours := env.Neighbours()
	radius := w.Config.Radius
	for k := offsets[seed]; k < offsets[seed+1]; k++ {
		j := neighbours[k]
		want := radius * math.Acos(dotVec(w.Positions[seed], w.Positions[j]))
		if math.Abs(distance[j]-want) > 1e-9 {
			t.Errorf("neighbour %d distance = %v, want the edge length %v", j, distance[j], want)
		}
	}
}

// TestFoldBeltFollowsTheFoldCue checks that a front without folding gives
// nothing, a recorded fold direction turns the belt on, and the same seed
// rebuilds it.
func TestFoldBeltFollowsTheFoldCue(t *testing.T) {
	w := tinyWorld(t)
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
	for i := range fold.Float64s {
		fold.Float64s[i] = 0
	}
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		Type:               yaee.SubductionFrontTypeSubductionFront,
		StartTime:          0,
		EndTime:            1,
		OverridingIdentity: 200,
		DowngoingIdentity:  100,
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[1]}},
	}}
	env, composer := stack(t, w, FoldBelt, 9)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("no fold direction gave %v, want 0", z)
		}
	}

	// A tangent direction of length 5 is 500 km of convergence, the default
	// full gate.
	for i, p := range w.Positions {
		axis := normalizeVec(crossVec(p, [3]float64{0, 0, 1}))
		f := crossVec(axis, p)
		for k := range 3 {
			fold.Float64s[3*i+k] = f[k] * 5
		}
	}
	env, composer = stack(t, w, FoldBelt, 9)
	raised := -1
	for i, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			raised = i
			break
		}
	}
	if raised < 0 {
		t.Fatal("a recorded fold direction gave nothing")
	}
	_, again := stack(t, w, FoldBelt, 9)
	if a, b := composer.Z(query(w.Positions[raised]), env), again.Z(query(w.Positions[raised]), env); a != b {
		t.Fatalf("same stack rebuilt gave %v then %v", a, b)
	}
}

// TestFoldBeltUsesBoundaryMotion: a plate boundary with recorded convergence
// changes the belt.
func TestFoldBeltUsesBoundaryMotion(t *testing.T) {
	w := tinyWorld(t)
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
	for i, p := range w.Positions {
		axis := normalizeVec(crossVec(p, [3]float64{0, 0, 1}))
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
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[1]}},
	}}
	w.Paths, w.BoundaryKinematics = nil, nil
	env, composer := stack(t, w, FoldBelt, 9)
	before := make([]float64, len(w.Positions))
	for i, p := range w.Positions {
		before[i] = composer.Z(query(p), env)
	}

	controls := []yaee.SplineControl{
		{Position: w.Positions[0]}, {Position: w.Positions[1]}, {Position: w.Positions[2]},
	}
	w.Paths = []yaee.Path{{
		Kind: yaee.PathPlateBoundary, PlateA: 0, PlateB: 1,
		StartJunction: -1, EndJunction: -1, Controls: controls,
	}}
	samples := make([]yaee.BoundaryKinematicSample, len(controls))
	for k := range samples {
		samples[k] = yaee.BoundaryKinematicSample{
			Position:    controls[k].Position,
			Normal:      normalizeVec(crossVec(controls[k].Position, [3]float64{0, 0, 1})),
			NormalSpeed: -100,
			Flags:       yaee.BoundaryKinematicsNormalAvailable,
		}
	}
	w.BoundaryKinematics = []yaee.BoundaryPathKinematics{{PathIndex: 0, Samples: samples}}
	env, composer = stack(t, w, FoldBelt, 9)
	changed := false
	for i, p := range w.Positions {
		if composer.Z(query(p), env) != before[i] {
			changed = true
			break
		}
	}
	if !changed {
		t.Fatal("the boundary's motion changed nothing")
	}
}

// TestContinentalMarginFollowsCoasts: on a world fine enough to resolve the
// margin, the coastal ridge raises some samples and the shelf lowers others,
// deterministically.
func TestContinentalMarginFollowsCoasts(t *testing.T) {
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 300
	cfg.Duration = 0
	cfg.Plates = 4
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	env, composer := stack(t, w, ContinentalMargin, 5)
	raised, lowered := 0, 0
	for _, p := range w.Positions {
		switch z := composer.Z(query(p), env); {
		case z > 0.01:
			raised++
		case z < -0.01:
			lowered++
		}
	}
	if raised == 0 || lowered == 0 {
		t.Fatalf("the margin raised %d and lowered %d samples, want both", raised, lowered)
	}
	_, again := stack(t, w, ContinentalMargin, 5)
	if a, b := composer.Z(query(w.Positions[0]), env), again.Z(query(w.Positions[0]), env); a != b {
		t.Fatalf("same stack rebuilt gave %v then %v", a, b)
	}
}

func TestTrenchNeedsFronts(t *testing.T) {
	w := tinyWorld(t)
	env, composer := stack(t, w, Trench, 3)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("no fronts gave %v, want 0", z)
		}
	}
}

func TestTransformFabricNeedsLateralMotion(t *testing.T) {
	w := tinyWorld(t)
	for i := range w.PlateMotions {
		w.PlateMotions[i].AngularSpeed = 0
	}
	env, composer := stack(t, w, TransformFabric, 2)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("motionless plates gave fabric %v, want 0", z)
		}
	}
}

func TestTransformFabricAlongLateralBoundary(t *testing.T) {
	w := tinyWorld(t)
	w.PlateMotions[0] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}}
	w.PlateMotions[1] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}
	env, composer := stack(t, w, TransformFabric, 2)
	lowest := 0.0
	for _, p := range w.Positions {
		lowest = min(lowest, composer.Z(query(p), env))
	}
	if !(lowest < 0) {
		t.Fatalf("lateral boundary gave no trough: lowest %v", lowest)
	}
	_, again := stack(t, w, TransformFabric, 2)
	for _, p := range w.Positions {
		if a, b := composer.Z(query(p), env), again.Z(query(p), env); a != b {
			t.Fatalf("same stack rebuilt gave %v then %v", a, b)
		}
	}
	zero, err := fengine.Build(env, []fengine.Layer{{
		Type: TransformFabric, Enabled: true, Weight: 1, Seed: 2,
		Params: fengine.Params{"amplitude_km": 0, "trench_depth_km": 0},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range w.Positions {
		if z := zero.Z(query(p), env); z != 0 {
			t.Fatalf("zeroed fabric gave %v, want 0", z)
		}
	}
}

func TestFloodBasaltProvincesAreSeparated(t *testing.T) {
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	const radiusKm = 800
	feature, err := newFloodBasalt(env, 9, fengine.Params{"provinces": 6, "radius_km": radiusKm})
	if err != nil {
		t.Fatal(err)
	}
	layer := feature.(*floodBasalt)
	minAngle := 2 * radiusKm / w.Config.Radius * 0.9 // separation may relax a little
	for i := range layer.centres {
		for j := range i {
			if a := angleBetween(layer.centres[i], layer.centres[j]); a < minAngle {
				t.Fatalf("provinces %d and %d are %g rad apart, want at least %g", j, i, a, minAngle)
			}
		}
	}
}

func TestFloodBasaltDomes(t *testing.T) {
	w := tinyWorld(t)
	const seed = 3
	env, composer := stack(t, w, FloodBasalt, seed)
	centre := uniformPoint(seed, 0)
	if length := lengthVec(centre); math.Abs(length-1) > 1e-12 {
		t.Fatalf("province centre is not a unit vector: %v", centre)
	}
	z := composer.Z(query(centre), env)
	if !(z > 0) {
		t.Fatalf("dome centre gave %v, want a rise", z)
	}
	_, again := stack(t, w, FloodBasalt, seed)
	if a, b := z, again.Z(query(centre), env); a != b {
		t.Fatalf("same seed rebuilt gave %v then %v", a, b)
	}

	none, err := fengine.Build(env, []fengine.Layer{{
		Type: FloodBasalt, Enabled: true, Weight: 1, Seed: seed,
		Params: fengine.Params{"provinces": 0},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range w.Positions {
		if got := none.Z(query(p), env); got != 0 {
			t.Fatalf("zero provinces gave %v, want 0", got)
		}
	}
}

// TestFeatureBoundsContainEffect checks that each layer's declared bounding
// cap contains every sample where the layer has an effect, and that each
// declares a positive band limit.
func TestFeatureBoundsContainEffect(t *testing.T) {
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name        string
		constructor fengine.Constructor
	}{
		{AndeanBelt, newOrogenyBelt(yaee.OrogenyAndean)},
		{HimalayanBelt, newOrogenyBelt(yaee.OrogenyHimalayan)},
		{OceanRidge, newOceanRidge},
		{CollisionBelt, newCollisionBelt},
		{RiftRelief, newRiftRelief},
		{ArcVolcanoes, newArcVolcanoes},
		{FloodBasalt, newFloodBasalt},
		{TransformFabric, newTransformFabric},
		{IntracratonicBasin, newIntracratonicBasin},
		{Trench, newTrench},
		{Forearc, newForearc},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			feature, err := tt.constructor(env, 5, fengine.Params{})
			if err != nil {
				t.Fatal(err)
			}
			bounds := feature.Bounds()
			effect := false
			for _, p := range w.Positions {
				m := feature.Eval(query(p), env)
				if m.Influence == 0 && m.DZ == 0 {
					continue
				}
				effect = true
				if !bounds.Contains(p) {
					t.Fatalf("effect %+v at %v lies outside the bounds %+v", m, p, bounds)
				}
			}
			if effect && !(feature.ScaleKm() > 0) {
				t.Errorf("ScaleKm = %v, want a positive wavelength", feature.ScaleKm())
			}
		})
	}
}
