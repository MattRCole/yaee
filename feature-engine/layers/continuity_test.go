// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"math"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// continuityWorld returns a deterministic world with both crust types, used
// by the continuity tests.
func continuityWorld(t *testing.T, spacing float64) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = spacing
	cfg.Plates = 4
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// equator returns the unit direction at angle radians on the equator.
func equator(angle float64) [3]float64 {
	return [3]float64{math.Cos(angle), math.Sin(angle), 0}
}

// TestSmoothFieldHasNoSupportJumps checks that the local smooth fit is a
// continuous function of the query point. With a fixed count of nearest
// neighbours the fitted value jumps where the neighbour set changes; a fixed
// compact kernel must not.
func TestSmoothFieldHasNoSupportJumps(t *testing.T) {
	w := continuityWorld(t, 2000)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	field := make([]float64, w.NumSamples())
	for i, p := range w.Positions {
		if p[0] > 0 {
			field[i] = 1
		}
	}
	// Walk the equator, crossing the field's 0/1 boundary twice.
	const stepKm = 1.0
	steps := int(math.Ceil(2 * math.Pi * env.Radius() / stepKm))
	prev := SmoothField(env, equator(0), field)
	minValue, maxValue, maxJump := prev, prev, 0.0
	for s := 1; s <= steps; s++ {
		p := equator(2 * math.Pi * float64(s) / float64(steps))
		value := SmoothField(env, p, field)
		maxJump = max(maxJump, math.Abs(value-prev))
		minValue = min(minValue, value)
		maxValue = max(maxValue, value)
		prev = value
	}
	if !(maxValue-minValue > 0.5) {
		t.Fatalf("the step field only spanned %v..%v; the probe did not cross the boundary", minValue, maxValue)
	}
	if !(maxJump < 0.01) {
		t.Fatalf("smooth fit jumped by %v across a 1 km step; want a continuous field", maxJump)
	}

	// A constant field keeps its exact value everywhere.
	constant := make([]float64, len(field))
	for i := range constant {
		constant[i] = 0.37
	}
	for _, angle := range []float64{0, 1, 2, 3, 4, 5} {
		if got := SmoothField(env, equator(angle), constant); got != 0.37 {
			t.Fatalf("constant field gave %v, want 0.37", got)
		}
	}
}

// TestCrustShareFadesAcrossCoast checks that the continuous crust mask is the
// complement between the two classes and never steps across a coastline.
func TestCrustShareFadesAcrossCoast(t *testing.T) {
	w := continuityWorld(t, 1000)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	ocean, err := crustShare(env, yaee.CrustOceanic)
	if err != nil {
		t.Fatal(err)
	}
	continent, err := crustShare(env, yaee.CrustContinental)
	if err != nil {
		t.Fatal(err)
	}
	if len(ocean) != w.NumSamples() || len(continent) != w.NumSamples() {
		t.Fatalf("shares have lengths %d and %d, want %d", len(ocean), len(continent), w.NumSamples())
	}
	for i := range ocean {
		if ocean[i] < 0 || ocean[i] > 1 {
			t.Fatalf("oceanic share at sample %d is %v, out of [0,1]", i, ocean[i])
		}
		if math.Abs(ocean[i]+continent[i]-1) > 1e-9 {
			t.Fatalf("shares at sample %d sum to %v, want 1", i, ocean[i]+continent[i])
		}
	}
	crust := w.Attribute(yaee.AttrCrustType)
	if crust == nil || crust.Type != yaee.Uint8 {
		t.Fatal("world has no crust type")
	}
	seen := make(map[[2]int32]bool)
	maxJump := 0.0
	for _, tri := range w.Triangles {
		for e := range 3 {
			i, j := tri[e], tri[(e+1)%3]
			if crust.Uint8s[i] == crust.Uint8s[j] {
				continue
			}
			a, b := i, j
			if a > b {
				a, b = b, a
			}
			key := [2]int32{a, b}
			if seen[key] || len(seen) >= 16 {
				continue
			}
			seen[key] = true
			pa, pb := w.Positions[a], w.Positions[b]
			steps := max(1, int(math.Ceil(env.Radius()*angleBetween(pa, pb)/1.0)))
			prev := SmoothField(env, pa, ocean)
			for s := 1; s <= steps; s++ {
				p := slerp(pa, pb, float64(s)/float64(steps))
				cur := SmoothField(env, p, ocean)
				maxJump = max(maxJump, math.Abs(cur-prev))
				prev = cur
			}
		}
	}
	if len(seen) == 0 {
		t.Skip("the test world has no coastline")
	}
	if !(maxJump < 0.02) {
		t.Fatalf("smoothed oceanic share jumped %v across a 1 km step at a coast; want a fade", maxJump)
	}

	// A world with only continental crust has zero oceanic share everywhere.
	land := continuityWorld(t, 1000)
	landCrust := land.Attribute(yaee.AttrCrustType)
	for i := range landCrust.Uint8s {
		landCrust.Uint8s[i] = yaee.CrustContinental
	}
	landEnv, err := fengine.NewEnv(land)
	if err != nil {
		t.Fatal(err)
	}
	landOcean, err := crustShare(landEnv, yaee.CrustOceanic)
	if err != nil {
		t.Fatal(err)
	}
	for i, share := range landOcean {
		if share != 0 {
			t.Fatalf("all-continental world has oceanic share %v at sample %d, want 0", share, i)
		}
	}
}

// TestFrontBoundaryDistanceCoversIdentitySeams checks that a boundary between
// two reached plates with their own fronts (so both samples have a finite
// front distance) is still treated as a seam to fade from, not skipped.
func TestFrontBoundaryDistanceCoversIdentitySeams(t *testing.T) {
	w := continuityWorld(t, 1000)
	n := w.NumSamples()
	plate := w.Attribute(yaee.AttrPlate)
	if plate == nil || plate.Type != yaee.Int32 {
		t.Fatal("world has no plate attribute")
	}
	for i := range plate.Int32s {
		if i < n/2 {
			plate.Int32s[i] = 0
		} else {
			plate.Int32s[i] = 1
		}
	}
	w.PlateLineage = &yaee.PlateLineage{FinalPlates: []uint64{100, 200}}
	record := func(identity uint64, at int) yaee.SubductionFrontSnapshot {
		return yaee.SubductionFrontSnapshot{
			Type:               yaee.SubductionFrontTypeSubductionFront,
			StartTime:          10,
			EndTime:            11,
			OverridingIdentity: identity,
			DowngoingIdentity:  identity + 1,
			Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[at]}},
		}
	}
	// Both plates are overriding at their own front, far apart. Front distance
	// is finite on every sample, but differs hugely across their shared edge.
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{
		record(100, 0),
		record(200, n-1),
	}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	front := frontDistance(env, frontOverriding)
	for i, d := range front {
		if d < 0 {
			t.Fatalf("sample %d has no front distance", i)
		}
	}
	edge := frontBoundaryDistance(env, frontOverriding)
	for i, d := range edge {
		if math.IsInf(d, 1) {
			t.Fatalf("sample %d beside an overriding-plate seam has no edge distance", i)
		}
	}
}

// TestTransformFabricFadesAtMaxDistance checks that the transform layer's
// influence and relief reach exactly zero at max_distance_km instead of
// cutting off a nonzero exponential.
func TestTransformFabricFadesAtMaxDistance(t *testing.T) {
	w := continuityWorld(t, 700)
	w.PlateMotions[0] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}}
	w.PlateMotions[1] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newTransformFabric(env, 2, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	layer := feature.(*transformFabric)
	boundaries, err := plateBoundaryContext(env)
	if err != nil || boundaries == nil {
		t.Fatalf("no plate boundaries: %v", err)
	}
	lateral := func(k int) bool {
		s := boundaries.segments[k]
		return math.Abs(s.normalSpeed) <= 0.5*math.Abs(s.tangentialSpeed) &&
			math.Abs(s.tangentialSpeed) >= 1
	}
	const maxDistance = 1200
	band := 0
	for i := range w.NumSamples() {
		_, d := boundaries.nearest(w.Positions[i], w.Config.Radius, lateral)
		if layer.influence[i] == 0 && layer.fabric[i] == 0 && layer.trough[i] == 0 {
			continue
		}
		if d > maxDistance {
			t.Fatalf("sample %d at %.1f km still has influence %v past max_distance_km", i, d, layer.influence[i])
		}
		if d >= 0.99*maxDistance {
			band++
			if math.Abs(layer.influence[i]) > 0.001 {
				t.Fatalf("sample %d at %.1f km has influence %v, not faded out near max_distance_km", i, d, layer.influence[i])
			}
		}
	}
	if band == 0 {
		t.Fatal("no sample landed in the last percent of max_distance_km; the fade was not probed")
	}
}

// TestHimalayanBeltFollowsCollisionInfluence checks that when a world has
// COLL footprints, the Himalayan belt's mask follows the surviving collision
// influence instead of the binary orogeny-type region, so it fades to zero at
// the influence radius rather than ending as a flat-topped cliff.
func TestHimalayanBeltFollowsCollisionInfluence(t *testing.T) {
	w := continuityWorld(t, 2000)
	setOrogeny(t, w, yaee.OrogenyHimalayan, 0)
	w.CollisionHistory = []yaee.CollisionEvent{{
		Time: 10,
		Samples: []yaee.CollisionSample{
			{Sample: 0, Influence: 1, FoldDirection: [3]float64{0, 0, 1}},
		},
	}}
	env, composer := stack(t, w, HimalayanBelt, 7)
	strong := composer.Z(query(w.Positions[0]), env)
	if !(strong > 0) {
		t.Fatalf("Himalayan belt at a full collision footprint gave %v, want a rise", strong)
	}
	far := composer.Z(query(w.Positions[len(w.Positions)/2]), env)
	if !(far < 0.01*strong) {
		t.Fatalf("Himalayan belt far from the footprint gave %v, want near zero (strong %v)", far, strong)
	}

	// A world with no COLL data at all keeps the orogeny-type mask.
	noColl := continuityWorld(t, 2000)
	setOrogeny(t, noColl, yaee.OrogenyHimalayan, 0)
	env2, composer2 := stack(t, noColl, HimalayanBelt, 7)
	if z := composer2.Z(query(noColl.Positions[0]), env2); !(z > 0) {
		t.Fatalf("Himalayan belt without COLL data gave %v, want a rise from the orogeny mask", z)
	}
}
