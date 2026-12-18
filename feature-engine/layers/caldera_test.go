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

// calderaWorld generates a world fine enough that a subduction front has
// samples around it and a caldera's rim falls between samples.
func calderaWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 2000
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// calderaFront puts one subduction front vertex at sample half and splits the
// world into a downgoing first half and an overriding second half.
func calderaFront(t *testing.T, w *yaee.World) int {
	t.Helper()
	half := len(w.Positions) / 2
	w.PlateLineage = &yaee.PlateLineage{FinalPlates: []uint64{100, 200}}
	plate := w.Attribute(yaee.AttrPlate)
	if plate == nil {
		t.Fatal("generated world has no plate attribute")
	}
	for i := range plate.Int32s {
		if i < half {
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
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[half]}},
	}}
	return half
}

// buildCaldera returns the env and the caldera built from w.
func buildCaldera(t *testing.T, w *yaee.World, seed uint64, params fengine.Params) (*fengine.Env, *caldera) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newCaldera(env, seed, params)
	if err != nil {
		t.Fatal(err)
	}
	layer, ok := feature.(*caldera)
	if !ok {
		t.Fatalf("newCaldera returned %T", feature)
	}
	return env, layer
}

func TestCalderaIsRegistered(t *testing.T) {
	if !slices.Contains(fengine.Types(), Caldera) {
		t.Fatalf("%q is not registered; types are %v", Caldera, fengine.Types())
	}
	info, ok := fengine.Info(Caldera)
	if !ok {
		t.Fatalf("%q has no FeatureInfo", Caldera)
	}
	if info.Summary == "" || info.LookFor == "" || info.Term == "" {
		t.Errorf("incomplete FeatureInfo: %+v", info)
	}
	if len(info.Params) == 0 {
		t.Error("no ParamSpecs")
	}
	seen := make(map[string]bool, len(info.Params))
	for _, spec := range info.Params {
		if spec.Name == "" || spec.Doc == "" {
			t.Errorf("bad ParamSpec: %+v", spec)
		}
		if seen[spec.Name] {
			t.Errorf("duplicate ParamSpec %q", spec.Name)
		}
		seen[spec.Name] = true
		if spec.Min > spec.Default || spec.Default > spec.Max {
			t.Errorf("%q default %v is outside [%v, %v]", spec.Name, spec.Default, spec.Min, spec.Max)
		}
	}
	for _, name := range []string{
		"calderas", "floor_radius_km", "wall_width_km", "rim_width_km", "depth_km",
		"rim_height_km", "dome_height_km", "dome_share", "separation_km",
		"host_reach_km", "max_age_my", "roughness", "feature_size_km",
	} {
		if !seen[name] {
			t.Errorf("%q has no ParamSpec", name)
		}
	}
}

// TestCalderaNeedsHostContext: with neither fronts nor orogeny the host field
// is zero, so no centre is placed and the modifier is zero everywhere.
func TestCalderaNeedsHostContext(t *testing.T) {
	w := tinyWorld(t)
	setOrogeny(t, w, yaee.OrogenyNone, 0)
	env, composer := stack(t, w, Caldera, 5)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("no host cue gave %v at %v, want 0", z, p)
		}
	}
	feature, err := newCaldera(env, 5, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	if vents := feature.(*caldera).vents; len(vents) != 0 {
		t.Fatalf("no host cue gave %d centres", len(vents))
	}
}

// TestCalderaZeroCount: zero calderas leaves no centre even where the host is
// strong.
func TestCalderaZeroCount(t *testing.T) {
	w := tinyWorld(t)
	setOrogeny(t, w, yaee.OrogenyAndean, 0)
	env, layer := buildCaldera(t, w, 5, fengine.Params{"calderas": 0})
	if len(layer.vents) != 0 {
		t.Fatalf("calderas 0 gave %d centres", len(layer.vents))
	}
	for _, p := range w.Positions {
		if m := layer.Eval(query(p), env); m.DZ != 0 || m.Influence != 0 {
			t.Fatalf("calderas 0 gave %+v at %v", m, p)
		}
	}
}

// TestCalderaHostsOnOrogeny: with a young orogeny the centres land on it, each
// caldera has a flat floor below the surface and a raised rim, and the same
// seed rebuilds it.
func TestCalderaHostsOnOrogeny(t *testing.T) {
	w := tinyWorld(t)
	setOrogeny(t, w, yaee.OrogenyAndean, 0)
	env, layer := buildCaldera(t, w, 9, fengine.Params{"dome_height_km": 0, "roughness": 0})
	if len(layer.vents) == 0 {
		t.Fatal("a young orogeny gave no caldera centre")
	}
	orogeny := w.Attribute(yaee.AttrOrogenyType)
	for i, v := range layer.vents {
		if s := env.NearestSample(v.centre); orogeny.Uint8s[s] != yaee.OrogenyAndean {
			t.Fatalf("centre %d at sample %d is not on the orogeny", i, s)
		}
	}
	radius := w.Config.Radius
	const separation = 600 // the default
	for i := range layer.vents {
		for j := range i {
			if a := angleBetween(layer.vents[i].centre, layer.vents[j].centre) * radius; a < separation-1e-9 {
				t.Fatalf("centres %d and %d are %v km apart, want at least %v", j, i, a, separation)
			}
		}
	}

	v := layer.vents[0]
	e1, _ := tangentBasis(v.centre)
	at := func(km float64) fengine.Modifier {
		return layer.Eval(query(rotateToward(v.centre, e1, km/radius)), env)
	}
	if m := at(0); math.Abs(m.DZ+v.depth) > 1e-6 {
		t.Fatalf("floor centre gave %v, want %v", m.DZ, -v.depth)
	}
	if m := at(v.floor / 2); math.Abs(m.DZ+v.depth) > 1e-6 {
		t.Fatalf("floor at half radius gave %v, want the flat %v", m.DZ, -v.depth)
	}
	if m := at(v.floor + v.wall); math.Abs(m.DZ-v.rise) > 1e-6 {
		t.Fatalf("rim crest gave %v, want %v", m.DZ, v.rise)
	}
	if m := at(v.outer() + 10); m.DZ != 0 || m.Influence != 0 {
		t.Fatalf("outside the caldera gave %+v, want the zero modifier", m)
	}

	_, again := buildCaldera(t, w, 9, fengine.Params{"dome_height_km": 0, "roughness": 0})
	if !slices.Equal(layer.vents, again.vents) {
		t.Fatal("the same seed rebuilt different centres")
	}
	for _, p := range w.Positions {
		if a, b := layer.Eval(query(p), env), again.Eval(query(p), env); a != b {
			t.Fatalf("the same seed gave %+v then %+v at %v", a, b, p)
		}
	}
	_, other := buildCaldera(t, w, 10, fengine.Params{"dome_height_km": 0, "roughness": 0})
	if slices.Equal(layer.vents, other.vents) {
		t.Fatal("a different seed gave the same centres")
	}
}

// TestCalderaFollowsFronts: centres come from the overriding side of the
// latest front, and the downgoing side gets no host at all.
func TestCalderaFollowsFronts(t *testing.T) {
	w := calderaWorld(t)
	setOrogeny(t, w, yaee.OrogenyNone, 0)
	half := calderaFront(t, w)
	env, layer := buildCaldera(t, w, 4, fengine.Params{"host_reach_km": 1500})
	if len(layer.vents) == 0 {
		t.Fatal("a subduction front gave no caldera centre")
	}
	plate := w.Attribute(yaee.AttrPlate)
	for i, v := range layer.vents {
		if s := env.NearestSample(v.centre); plate.Int32s[s] != 1 {
			t.Fatalf("centre %d at sample %d is not on the overriding plate", i, s)
		}
		if d := angleBetween(v.centre, w.Positions[half]) * w.Config.Radius; d > 1500 {
			t.Fatalf("centre %d is %v km from the front, past the reach", i, d)
		}
	}
	for i := range half {
		if layer.host[i] != 0 {
			t.Fatalf("downgoing sample %d has host %v, want 0", i, layer.host[i])
		}
	}
	for _, p := range w.Positions[:half] {
		if m := layer.Eval(query(p), env); m.DZ != 0 || m.Influence != 0 {
			t.Fatalf("downgoing sample gave %+v, want no effect", m)
		}
	}
}

// TestCalderaDomeIsOptional: the dome is a floor detail, so it is left out at a
// spacing that cannot show it, and 0 leaves the floor flat.
func TestCalderaDomeIsOptional(t *testing.T) {
	w := tinyWorld(t)
	setOrogeny(t, w, yaee.OrogenyAndean, 0)
	env, layer := buildCaldera(t, w, 3, fengine.Params{
		"calderas": 1, "dome_height_km": 2, "dome_share": 0.95, "roughness": 0,
	})
	v := layer.vents[0]
	if !(v.dome > 0) {
		t.Fatalf("dome height 2 gave a dome of %v", v.dome)
	}
	fine := layer.Eval(query(v.centre), env)
	coarse := layer.Eval(fengine.Query{Point: fengine.Point{P: v.centre}, SpacingKm: v.domeR + 1}, env)
	if !(fine.DZ > coarse.DZ) {
		t.Fatalf("fine %v is not above coarse %v", fine.DZ, coarse.DZ)
	}
	if math.Abs(coarse.DZ+v.depth) > 1e-6 {
		t.Fatalf("coarse floor gave %v, want the bare %v", coarse.DZ, -v.depth)
	}

	// Roughness moves the wall and rim only: the floor stays exactly flat.
	_, rough := buildCaldera(t, w, 3, fengine.Params{
		"calderas": 1, "dome_height_km": 0, "roughness": 1,
	})
	r := rough.vents[0]
	e1, _ := tangentBasis(r.centre)
	centre := rough.Eval(query(r.centre), env).DZ
	off := rough.Eval(query(rotateToward(r.centre, e1, r.floor/2/w.Config.Radius)), env).DZ
	if math.Abs(centre-off) > 1e-12 {
		t.Fatalf("the rough floor is %v at the centre and %v at half radius", centre, off)
	}
}

// TestCalderaBandLimit: the composer drops the layer at a coarse spacing, and
// keeps it at a fine one.
func TestCalderaBandLimit(t *testing.T) {
	w := tinyWorld(t)
	setOrogeny(t, w, yaee.OrogenyAndean, 0)
	env, composer := stack(t, w, Caldera, 3)
	feature, err := newCaldera(env, 3, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	layer := feature.(*caldera)
	if !(layer.ScaleKm() > 0) {
		t.Fatalf("ScaleKm = %v, want a positive wavelength", layer.ScaleKm())
	}
	p := query(layer.vents[0].centre)
	if z := composer.Z(p, env); !(z < 0) {
		t.Fatalf("the finest detail gave %v, want a depression", z)
	}
	coarse := p
	coarse.SpacingKm = layer.ScaleKm()/2 + 1
	if z := composer.Z(coarse, env); z != 0 {
		t.Fatalf("spacing %v gave %v, want the composer to drop the layer", coarse.SpacingKm, z)
	}
}

// TestCalderaSurvivesEarthLikeSpacing: the default caldera is kept at the
// 25 km spacing the default world is sampled at, so it is not invisible at the
// resolution clients use.
func TestCalderaSurvivesEarthLikeSpacing(t *testing.T) {
	w := tinyWorld(t)
	setOrogeny(t, w, yaee.OrogenyAndean, 0)
	env, composer := stack(t, w, Caldera, 3)
	feature, err := newCaldera(env, 3, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	const earthLike = 25 // km, yaee.DefaultConfig().SampleSpacing
	if feature.ScaleKm() < 2*earthLike {
		t.Fatalf("ScaleKm = %v, want at least %v to survive a %v km spacing", feature.ScaleKm(), 2*earthLike, earthLike)
	}
	p := query(feature.(*caldera).vents[0].centre)
	p.SpacingKm = earthLike
	if z := composer.Z(p, env); !(z < 0) {
		t.Fatalf("at %v km spacing the caldera gave %v, want a depression", p.SpacingKm, z)
	}
}

// TestCalderaBounds: every effect lies in the declared cap, the cap is local,
// and nothing outside it gets influence.
func TestCalderaBounds(t *testing.T) {
	w := calderaWorld(t)
	setOrogeny(t, w, yaee.OrogenyAndean, 0)
	env, layer := buildCaldera(t, w, 7, fengine.Params{})
	if len(layer.vents) == 0 {
		t.Fatal("a young orogeny gave no caldera centre")
	}
	bounds := layer.Bounds()
	if bounds.Radius >= math.Pi {
		t.Fatalf("a few local calderas declared whole-sphere bounds %+v", bounds)
	}
	for i, v := range layer.vents {
		if !bounds.Contains(v.centre) {
			t.Fatalf("centre %d at %v is outside the bounds %+v", i, v.centre, bounds)
		}
		if d := angleBetween(bounds.Center, v.centre) + v.outer()/w.Config.Radius; d > bounds.Radius+1e-12 {
			t.Fatalf("centre %d's disc reaches %v rad, past the bounds %v", i, d, bounds.Radius)
		}
	}
	for _, p := range w.Positions {
		m := layer.Eval(query(p), env)
		if m.DZ == 0 && m.Influence == 0 {
			continue
		}
		if !bounds.Contains(p) {
			t.Fatalf("effect %+v at %v lies outside the bounds %+v", m, p, bounds)
		}
		if m.Influence < 0 || m.Influence > 1 {
			t.Fatalf("influence %v at %v is out of range", m.Influence, p)
		}
	}
	c := bounds.Center
	outside := [3]float64{-c[0], -c[1], -c[2]}
	if m := layer.Eval(query(outside), env); m.DZ != 0 || m.Influence != 0 {
		t.Fatalf("a direction outside the bounds gave %+v", m)
	}
}

// TestCalderaParamDefaults: every ParamSpec default is the value the code uses
// when the parameter is absent.
func TestCalderaParamDefaults(t *testing.T) {
	w := tinyWorld(t)
	setOrogeny(t, w, yaee.OrogenyAndean, 0)
	env, want := buildCaldera(t, w, 5, nil)
	info, ok := fengine.Info(Caldera)
	if !ok {
		t.Fatal("no FeatureInfo")
	}
	for _, spec := range info.Params {
		feature, err := newCaldera(env, 5, fengine.Params{spec.Name: spec.Default})
		if err != nil {
			t.Fatalf("%s: %v", spec.Name, err)
		}
		if !slices.Equal(feature.(*caldera).vents, want.vents) {
			t.Errorf("%s: the spec default %v differs from the code default", spec.Name, spec.Default)
		}
	}
}

// TestCalderaRejectsBadParameters: a zero radius or width is an error, not a
// silent division by zero.
func TestCalderaRejectsBadParameters(t *testing.T) {
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, params := range []fengine.Params{
		{"floor_radius_km": 0},
		{"wall_width_km": 0},
		{"rim_width_km": 0},
	} {
		if _, err := newCaldera(env, 1, params); err == nil {
			t.Errorf("%v: no error", params)
		}
	}
}
