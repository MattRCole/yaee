// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"math"
	"slices"
	"sort"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// prismWorld generates a world fine enough that samples fall inside the
// prism's default reach.
func prismWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 250
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// prismFront puts one subduction front vertex at sample 0 and makes every
// sample belong to the overriding plate, so every sample gets a front
// distance.
func prismFront(t *testing.T, w *yaee.World) {
	t.Helper()
	w.PlateLineage = &yaee.PlateLineage{FinalPlates: []uint64{100}}
	plate := w.Attribute(yaee.AttrPlate)
	if plate == nil {
		t.Fatal("generated world has no plate attribute")
	}
	for i := range plate.Int32s {
		plate.Int32s[i] = 0
	}
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		Type:               yaee.SubductionFrontTypeSubductionFront,
		StartTime:          0,
		EndTime:            1,
		OverridingIdentity: 100,
		DowngoingIdentity:  100,
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[0]}},
	}}
}

// TestAccretionaryPrismDescribed checks the registration and that every
// parameter has a valid spec.
func TestAccretionaryPrismDescribed(t *testing.T) {
	if !slices.Contains(fengine.Types(), AccretionaryPrism) {
		t.Fatalf("%q is not registered; types are %v", AccretionaryPrism, fengine.Types())
	}
	info, ok := fengine.Info(AccretionaryPrism)
	if !ok {
		t.Fatalf("%q has no FeatureInfo", AccretionaryPrism)
	}
	if info.Summary == "" || info.LookFor == "" || info.Term == "" {
		t.Fatalf("incomplete description: %+v", info)
	}
	seen := make(map[string]bool, len(info.Params))
	for _, spec := range info.Params {
		if spec.Name == "" || spec.Doc == "" {
			t.Errorf("incomplete spec: %+v", spec)
		}
		if seen[spec.Name] {
			t.Errorf("duplicate spec for %q", spec.Name)
		}
		seen[spec.Name] = true
		if spec.Default < spec.Min || spec.Default > spec.Max {
			t.Errorf("%q default %v is outside [%v, %v]", spec.Name, spec.Default, spec.Min, spec.Max)
		}
	}
	for _, name := range []string{
		"amplitude_km", "width_km", "max_distance_km", "ridge_spacing_km",
		"ridge_depth", "warp_amplitude_km", "warp_size_km", "segment_size_km",
		"segment_depth", "roughness", "feature_size_km", "oceanic_share",
		"edge_taper_km",
	} {
		if !seen[name] {
			t.Errorf("%q has no ParamSpec", name)
		}
	}
}

// TestAccretionaryPrismNeedsFronts: without subduction fronts the mask is
// zero and the modifier is zero.
func TestAccretionaryPrismNeedsFronts(t *testing.T) {
	w := tinyWorld(t) // duration 0: no subduction-front snapshots
	env, composer := stack(t, w, AccretionaryPrism, 5)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("no fronts gave %v, want 0", z)
		}
	}
}

// TestAccretionaryPrismFollowsOverridingSide: the wedge appears on the
// overriding plate at the front and nowhere on the downgoing plate.
func TestAccretionaryPrismFollowsOverridingSide(t *testing.T) {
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
	half := len(w.Positions) / 2
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		Type:               yaee.SubductionFrontTypeSubductionFront,
		StartTime:          0,
		EndTime:            1,
		OverridingIdentity: 200,
		DowngoingIdentity:  100,
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[half]}},
	}}
	env, composer := stack(t, w, AccretionaryPrism, 3)
	if z := composer.Z(query(w.Positions[half]), env); !(z > 0) {
		t.Fatalf("overriding front sample gave %v, want a rise", z)
	}
	if z := composer.Z(query(w.Positions[0]), env); z != 0 {
		t.Fatalf("downgoing sample gave %v, want 0", z)
	}
}

// TestAccretionaryPrismTapersLandward: the envelope is strongest at the front,
// falls with distance, and is exactly zero beyond max_distance.
func TestAccretionaryPrismTapersLandward(t *testing.T) {
	w := prismWorld(t)
	prismFront(t, w)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	const maxDistance = 400 // the default
	feature, err := newAccretionaryPrism(env, 5, fengine.Params{
		"segment_depth": 0, "oceanic_share": 1, "edge_taper_km": 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	prism := feature.(*accretionaryPrism)
	type reached struct{ d, envelope float64 }
	var samples []reached
	for i, d := range prism.distance {
		if d < 0 {
			continue
		}
		if d > maxDistance {
			if prism.envelope[i] != 0 {
				t.Fatalf("sample %d at %v km has envelope %v, want 0", i, d, prism.envelope[i])
			}
			continue
		}
		samples = append(samples, reached{d, prism.envelope[i]})
	}
	if len(samples) < 3 {
		t.Fatalf("only %d samples inside the default reach; the test world is too coarse", len(samples))
	}
	if prism.envelope[0] != 1 {
		t.Fatalf("front sample envelope = %v, want 1", prism.envelope[0])
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i].d < samples[j].d })
	for k := 1; k < len(samples); k++ {
		if samples[k].envelope > samples[k-1].envelope+1e-12 {
			t.Fatalf("envelope rose landward at %v km: %v then %v",
				samples[k].d, samples[k-1].envelope, samples[k].envelope)
		}
	}
	farthest := samples[len(samples)-1]
	if !(farthest.d > 250) || !(farthest.envelope < 0.5*samples[0].envelope) {
		t.Fatalf("farthest reached sample is %+v, want a clear fall from the front", farthest)
	}
}

// TestAccretionaryPrismDeterministic: the same seed and world give the same
// output; a different seed changes it.
func TestAccretionaryPrismDeterministic(t *testing.T) {
	w := prismWorld(t)
	prismFront(t, w)
	env, composer := stack(t, w, AccretionaryPrism, 9)
	again, err := fengine.Build(env, []fengine.Layer{{Type: AccretionaryPrism, Enabled: true, Weight: 1, Seed: 9}})
	if err != nil {
		t.Fatal(err)
	}
	other, err := fengine.Build(env, []fengine.Layer{{Type: AccretionaryPrism, Enabled: true, Weight: 1, Seed: 10}})
	if err != nil {
		t.Fatal(err)
	}
	differs := false
	for i, p := range w.Positions {
		a := composer.Z(query(p), env)
		if b := again.Z(query(p), env); a != b {
			t.Fatalf("sample %d gave %v then %v", i, a, b)
		}
		if other.Z(query(p), env) != a {
			differs = true
		}
	}
	if !differs {
		t.Fatal("a different seed changed nothing")
	}
}

// TestAccretionaryPrismBandLimit: the composer drops the layer at a coarse
// spacing, and Eval smooths the ridge train away before that.
func TestAccretionaryPrismBandLimit(t *testing.T) {
	w := prismWorld(t)
	prismFront(t, w)
	env, composer := stack(t, w, AccretionaryPrism, 3)
	p := query(w.Positions[0])
	if z := composer.Z(p, env); !(z > 0) {
		t.Fatalf("finest spacing gave %v at the front, want a rise", z)
	}
	feature, err := newAccretionaryPrism(env, 3, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	coarse := p
	coarse.SpacingKm = feature.ScaleKm()/2 + 1
	if z := composer.Z(coarse, env); z != 0 {
		t.Fatalf("spacing %v gave %v, want the composer to drop the layer", coarse.SpacingKm, z)
	}
	// Above half the ridge spacing the ridge train cannot be shown, but the
	// broad wedge must remain.
	ridge := fengine.Query{Point: p.Point}
	ridge.SpacingKm = 100
	if z := composer.Z(ridge, env); !(z > 0) {
		t.Fatalf("spacing %v gave %v, want the smooth wedge", ridge.SpacingKm, z)
	}
}

// TestAccretionaryPrismRidgeBanding: with a coarse query the ridge train is
// replaced by its mean, so the crest is halved and never aliased.
func TestAccretionaryPrismRidgeBanding(t *testing.T) {
	w := prismWorld(t)
	prismFront(t, w)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newAccretionaryPrism(env, 3, fengine.Params{
		"ridge_spacing_km": 1000, "warp_amplitude_km": 0, "ridge_depth": 1,
		"roughness": 0, "segment_depth": 0, "oceanic_share": 1, "edge_taper_km": 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	fine, coarse := query(w.Positions[0]), query(w.Positions[0])
	coarse.SpacingKm = 600 // above half the ridge spacing
	fineMod := feature.Eval(fine, env)
	coarseMod := feature.Eval(coarse, env)
	if !(fineMod.DZ > 0) || !(coarseMod.DZ > 0) {
		t.Fatalf("ridge gave %v fine and %v coarse, want both positive", fineMod.DZ, coarseMod.DZ)
	}
	if math.Abs(coarseMod.DZ-0.5*fineMod.DZ) > 1e-12 {
		t.Fatalf("coarse ridge %v is not half the crest %v", coarseMod.DZ, fineMod.DZ)
	}
}

// TestAccretionaryPrismBoundsContainEffect: every sample the layer affects
// lies in its declared cap, and the cap is neither empty nor the whole sphere.
func TestAccretionaryPrismBoundsContainEffect(t *testing.T) {
	w := prismWorld(t)
	prismFront(t, w)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newAccretionaryPrism(env, 3, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	if !(feature.ScaleKm() > 0) {
		t.Fatalf("ScaleKm = %v, want a positive wavelength", feature.ScaleKm())
	}
	bounds := feature.Bounds()
	if bounds.Radius >= math.Pi {
		t.Fatal("a local wedge declared the whole sphere")
	}
	affected := 0
	for _, p := range w.Positions {
		m := feature.Eval(query(p), env)
		if m.Influence == 0 && m.DZ == 0 {
			continue
		}
		affected++
		if !(m.Influence > 0) || !(m.DZ > 0) {
			t.Fatalf("effect %+v is not a positive rise", m)
		}
		if !bounds.Contains(p) {
			t.Fatalf("effect %+v at %v lies outside the bounds %+v", m, p, bounds)
		}
	}
	if affected == 0 {
		t.Fatal("the wedge affected no sample")
	}
	if affected == len(w.Positions) {
		t.Fatal("the wedge affected every sample")
	}
}

// TestAccretionaryPrismZeroAmplitude: an amplitude of 0 gives a zero modifier
// even where the mask is set.
func TestAccretionaryPrismZeroAmplitude(t *testing.T) {
	w := prismWorld(t)
	prismFront(t, w)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: AccretionaryPrism, Enabled: true, Weight: 1, Seed: 3,
		Params: fengine.Params{"amplitude_km": 0},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("zero amplitude gave %v, want 0", z)
		}
	}
}
