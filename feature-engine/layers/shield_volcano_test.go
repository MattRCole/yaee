// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"math"
	"slices"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// shieldWorld generates a world at the given sample spacing with every sample
// set to one crust class, so placement is predictable.
func shieldWorld(t *testing.T, spacing float64, crust uint8) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = spacing
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	attr := w.Attribute(yaee.AttrCrustType)
	if attr == nil || attr.Type != yaee.Uint8 {
		t.Fatal("generated world has no crust type")
	}
	for i := range attr.Uint8s {
		attr.Uint8s[i] = crust
	}
	return w
}

// buildShield returns the env and the shield layer built from w.
func buildShield(t *testing.T, w *yaee.World, seed uint64, params fengine.Params) (*fengine.Env, *shieldVolcano) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newShieldVolcano(env, seed, params)
	if err != nil {
		t.Fatal(err)
	}
	layer, ok := feature.(*shieldVolcano)
	if !ok {
		t.Fatalf("newShieldVolcano returned %T", feature)
	}
	return env, layer
}

// TestShieldVolcanoRegistered checks the type is registered with complete
// review metadata and sane parameter specs.
func TestShieldVolcanoRegistered(t *testing.T) {
	if !slices.Contains(fengine.Types(), ShieldVolcano) {
		t.Fatalf("%q is not registered; types are %v", ShieldVolcano, fengine.Types())
	}
	info, ok := fengine.Info(ShieldVolcano)
	if !ok {
		t.Fatalf("%q has no FeatureInfo", ShieldVolcano)
	}
	if info.Summary == "" || info.LookFor == "" || info.Term == "" {
		t.Errorf("incomplete FeatureInfo: %+v", info)
	}
	if len(info.Params) == 0 {
		t.Error("no ParamSpecs")
	}
	seen := make(map[string]bool)
	for _, spec := range info.Params {
		if spec.Name == "" || spec.Doc == "" || spec.Min > spec.Default || spec.Default > spec.Max {
			t.Errorf("bad ParamSpec: %+v", spec)
		}
		if seen[spec.Name] {
			t.Errorf("duplicate ParamSpec %q", spec.Name)
		}
		seen[spec.Name] = true
	}
}

// TestShieldVolcanoDefaults: with no parameters the layer places shields on
// oceanic crust and every ParamSpec default is what the code uses.
func TestShieldVolcanoDefaults(t *testing.T) {
	w := shieldWorld(t, 10000, yaee.CrustOceanic)
	env, layer := buildShield(t, w, 5, nil)
	if len(layer.shields) == 0 {
		t.Fatal("an oceanic world gave no shields")
	}
	if !(layer.ScaleKm() > 0) {
		t.Fatalf("ScaleKm = %v, want a positive wavelength", layer.ScaleKm())
	}
	crust := w.Attribute(yaee.AttrCrustType)
	for _, shield := range layer.shields {
		if c := crust.Uint8s[env.NearestSample(shield.centre)]; c != yaee.CrustOceanic {
			t.Fatalf("a shield sits on crust %d, want oceanic", c)
		}
		if !(shield.radius > 0) || !(shield.crater >= 0) || shield.depth > shield.height {
			t.Fatalf("implausible shield: %+v", shield)
		}
	}
	info, _ := fengine.Info(ShieldVolcano)
	for _, spec := range info.Params {
		_, got := buildShield(t, w, 5, fengine.Params{spec.Name: spec.Default})
		if !slices.Equal(got.shields, layer.shields) || got.extent != layer.extent {
			t.Errorf("%s: the spec default %v differs from the code default", spec.Name, spec.Default)
		}
	}
}

// TestShieldVolcanoCrustMask: the crust class decides where shields are placed
// and where they build. The mask is the smoothed oceanic share, so it fades
// across a coastline; on a world with no oceanic crust it is exactly zero.
func TestShieldVolcanoCrustMask(t *testing.T) {
	ocean := shieldWorld(t, 10000, yaee.CrustOceanic)
	env, layer := buildShield(t, ocean, 5, nil)
	if len(layer.shields) == 0 {
		t.Fatal("an oceanic world gave no shields")
	}
	centre := layer.shields[0].centre
	full := layer.Eval(query(centre), env)
	if !(full.DZ > 0) || !(full.Influence > 0) {
		t.Fatalf("a shield summit gave %+v, want a rise", full)
	}

	// The gate is the smoothed oceanic share. On continental crust the share
	// is zero, so the same shield profile gives the zero modifier.
	layer.oceanic = make([]float64, len(layer.oceanic))
	if m := layer.Eval(query(centre), env); m.DZ != 0 || m.Influence != 0 {
		t.Fatalf("a zero oceanic share gave %+v, want no effect", m)
	}

	land := shieldWorld(t, 10000, yaee.CrustContinental)
	landEnv, none := buildShield(t, land, 5, nil)
	if len(none.shields) != 0 {
		t.Fatalf("a continental world gave %d shields without continental", len(none.shields))
	}
	for _, p := range land.Positions {
		if m := none.Eval(query(p), landEnv); m.DZ != 0 || m.Influence != 0 {
			t.Fatalf("a continental world gave %+v, want no effect", m)
		}
	}
	_, allowed := buildShield(t, land, 5, fengine.Params{"continental": 1})
	if len(allowed.shields) == 0 {
		t.Fatal("continental 1 on a continental world gave no shields")
	}
	if m := allowed.Eval(query(allowed.shields[0].centre), landEnv); !(m.DZ > 0) || !(m.Influence > 0) {
		t.Fatalf("a continental shield summit gave %+v, want a rise", m)
	}
}

// TestShieldVolcanoZeroMask: a zero mask or a zero height gives the zero
// modifier.
func TestShieldVolcanoZeroMask(t *testing.T) {
	w := shieldWorld(t, 10000, yaee.CrustOceanic)
	env, layer := buildShield(t, w, 5, nil)
	if len(layer.shields) == 0 {
		t.Fatal("an oceanic world gave no shields")
	}
	// The crust gate is the mask: zero oceanic share gives zero at the summit.
	centre := layer.shields[0].centre
	layer.oceanic = make([]float64, len(layer.oceanic))
	if m := layer.Eval(query(centre), env); m.DZ != 0 || m.Influence != 0 {
		t.Fatalf("a zero crust mask gave %+v, want the zero modifier", m)
	}

	_, none := buildShield(t, w, 5, fengine.Params{"shields": 0})
	for _, p := range w.Positions {
		if m := none.Eval(query(p), env); m.DZ != 0 || m.Influence != 0 {
			t.Fatalf("zero shields gave %+v at %v, want nothing", m, p)
		}
	}
	_, flat := buildShield(t, w, 5, fengine.Params{"height_km": 0})
	if m := flat.Eval(query(flat.shields[0].centre), env); m.DZ != 0 {
		t.Fatalf("zero height gave %v, want 0", m.DZ)
	}
}

// TestShieldVolcanoDeterministic: the same seed and world rebuild the same
// shields and the same values; another seed places different ones.
func TestShieldVolcanoDeterministic(t *testing.T) {
	w := shieldWorld(t, 10000, yaee.CrustOceanic)
	env, first := buildShield(t, w, 21, nil)
	_, second := buildShield(t, w, 21, nil)
	if !slices.Equal(first.shields, second.shields) {
		t.Fatal("the same seed rebuilt different shields")
	}
	if first.Bounds() != second.Bounds() {
		t.Fatal("the same seed gave different bounds")
	}
	for _, p := range w.Positions {
		if a, b := first.Eval(query(p), env), second.Eval(query(p), env); a != b {
			t.Fatalf("the same seed gave %+v then %+v", a, b)
		}
	}
	_, other := buildShield(t, w, 22, nil)
	if slices.Equal(first.shields, other.shields) {
		t.Error("a different seed gave the same shields")
	}
}

// TestShieldVolcanoProfile: one shield is a dome that falls monotonically from
// the summit and reaches exactly zero at its radius.
func TestShieldVolcanoProfile(t *testing.T) {
	w := shieldWorld(t, 1000, yaee.CrustOceanic)
	env, layer := buildShield(t, w, 5, fengine.Params{
		"shields": 1, "fields": 1, "roughness": 0, "crater_depth_share": 0,
	})
	if len(layer.shields) != 1 {
		t.Fatalf("got %d shields, want 1", len(layer.shields))
	}
	shield := layer.shields[0]
	radius := w.Config.Radius
	e1, _ := tangentBasis(shield.centre)
	previous := math.Inf(1)
	for _, share := range []float64{0, 0.2, 0.4, 0.6, 0.8, 0.95, 0.999} {
		p := rotateToward(shield.centre, e1, share*shield.radius/radius)
		z := layer.Eval(query(p), env).DZ
		if z > previous {
			t.Fatalf("the profile rose outward at %v: %v after %v", share, z, previous)
		}
		if z < 0 {
			t.Fatalf("the profile went negative at %v: %v", share, z)
		}
		previous = z
	}
	if !(previous > 0) {
		t.Fatalf("the dome is already zero at 0.999 of its radius: %v", previous)
	}
	if z := layer.Eval(query(rotateToward(shield.centre, e1, 1.01*shield.radius/radius)), env).DZ; z != 0 {
		t.Fatalf("beyond the radius gave %v, want 0", z)
	}
}

// TestShieldVolcanoCrater: the summit pit lowers the summit, and it is dropped
// at a spacing coarser than its radius while the dome remains.
func TestShieldVolcanoCrater(t *testing.T) {
	w := shieldWorld(t, 1000, yaee.CrustOceanic)
	params := fengine.Params{"shields": 1, "fields": 1, "roughness": 0}
	env, pitted := buildShield(t, w, 5, params)
	_, smooth := buildShield(t, w, 5, fengine.Params{
		"shields": 1, "fields": 1, "roughness": 0, "crater_depth_share": 0,
	})
	if len(pitted.shields) != 1 || len(smooth.shields) != 1 {
		t.Fatal("a single shield was not placed")
	}
	a, b := pitted.shields[0], smooth.shields[0]
	if a.centre != b.centre || a.radius != b.radius || a.height != b.height || a.crater != b.crater {
		t.Fatalf("the crater parameter changed the shield itself: %+v then %+v", a, b)
	}
	if !(a.crater > 0) || !(a.depth > 0) {
		t.Fatalf("the default shield has no crater: %+v", a)
	}
	summit := query(a.centre)
	withPit := pitted.Eval(summit, env).DZ
	without := smooth.Eval(summit, env).DZ
	if !(without > withPit) || !(withPit > 0) {
		t.Fatalf("the pit gave %v against %v; want a shallower but positive summit", withPit, without)
	}
	coarse := summit
	coarse.SpacingKm = a.crater + 1
	if got := pitted.Eval(coarse, env).DZ; got != without {
		t.Fatalf("at a coarse spacing the pit gave %v, want the plain dome %v", got, without)
	}
}

// TestShieldVolcanoBandLimit: the composer drops the layer at a coarse spacing
// and keeps it at a fine one.
func TestShieldVolcanoBandLimit(t *testing.T) {
	w := shieldWorld(t, 10000, yaee.CrustOceanic)
	env, layer := buildShield(t, w, 5, nil)
	if len(layer.shields) == 0 {
		t.Fatal("an oceanic world gave no shields")
	}
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: ShieldVolcano, Enabled: true, Weight: 1, Seed: 5,
	}})
	if err != nil {
		t.Fatal(err)
	}
	fine := query(layer.shields[0].centre)
	if z := composer.Z(fine, env); !(z > 0) {
		t.Fatalf("the composer dropped the layer at the finest detail: %v", z)
	}
	coarse := fine
	coarse.SpacingKm = layer.ScaleKm()/2 + 1
	if z := composer.Z(coarse, env); z != 0 {
		t.Fatalf("the composer kept the layer at spacing %v: %v", coarse.SpacingKm, z)
	}
}

// TestShieldVolcanoBounds: the declared cap contains every effect, and outside
// it the influence is exactly zero.
func TestShieldVolcanoBounds(t *testing.T) {
	w := shieldWorld(t, 1000, yaee.CrustOceanic)
	env, layer := buildShield(t, w, 5, nil)
	bounds := layer.Bounds()
	if bounds.Radius >= math.Pi {
		t.Fatalf("a %d-shield field declared whole-sphere bounds", len(layer.shields))
	}
	radius := w.Config.Radius
	for i, shield := range layer.shields {
		if !bounds.Contains(shield.centre) {
			t.Fatalf("shield %d at %v is outside the bounds %+v", i, shield.centre, bounds)
		}
		if d := angleBetween(bounds.Center, shield.centre) + shield.radius/radius; d > bounds.Radius+1e-12 {
			t.Fatalf("shield %d's disc reaches %v rad, past the bounds %v", i, d, bounds.Radius)
		}
	}
	for i := 0; i < 360; i++ {
		p := uniformPoint(99, i)
		m := layer.Eval(query(p), env)
		if m.DZ == 0 && m.Influence == 0 {
			continue
		}
		if !bounds.Contains(p) {
			t.Fatalf("effect %+v at %v lies outside the bounds %+v", m, p, bounds)
		}
		if m.DZ < 0 || m.Influence < 0 || m.Influence > 1 {
			t.Fatalf("out-of-range modifier %+v at %v", m, p)
		}
	}
	outside := scaleVec(bounds.Center, -1)
	if bounds.Contains(outside) {
		t.Skip("the bounds cover the antipode on this world")
	}
	if m := layer.Eval(query(outside), env); m.DZ != 0 || m.Influence != 0 {
		t.Fatalf("a direction outside the bounds gave %+v", m)
	}
	for _, p := range [][3]float64{{0, 0, 1}, {0, 0, -1}, {1e-9, 0, 1}, {0, 1e-9, -1}} {
		if z := layer.Eval(query(normalizeVec(p)), env).DZ; math.IsNaN(z) || math.IsInf(z, 0) {
			t.Fatalf("query at %v gave %v", p, z)
		}
	}
}

// TestShieldVolcanoOverlaps: shields in one field overlap, and the overlap
// takes the greatest profile rather than the sum.
func TestShieldVolcanoOverlaps(t *testing.T) {
	w := shieldWorld(t, 2000, yaee.CrustOceanic)
	env, layer := buildShield(t, w, 5, fengine.Params{
		"shields": 4, "fields": 1, "field_radius_km": 5000,
		"radius_km": 3000, "height_km": 2, "roughness": 0,
	})
	if len(layer.shields) < 2 {
		t.Skipf("this world fits only %d shields", len(layer.shields))
	}
	overlap := false
	for i := range layer.shields {
		for j := range i {
			a, b := layer.shields[i], layer.shields[j]
			if angleBetween(a.centre, b.centre)*w.Config.Radius < a.radius+b.radius {
				overlap = true
			}
		}
	}
	if !overlap {
		t.Fatal("shields in one field never overlap")
	}
	maxHeight := 0.0
	for _, shield := range layer.shields {
		maxHeight = max(maxHeight, shield.height)
	}
	for _, shield := range layer.shields {
		if z := layer.Eval(query(shield.centre), env).DZ; z > maxHeight+1e-9 {
			t.Fatalf("a summit gave %v, above the tallest shield %v: the profiles summed", z, maxHeight)
		}
	}
	for _, p := range w.Positions {
		if z := layer.Eval(query(p), env).DZ; z > maxHeight+1e-9 {
			t.Fatalf("a sample gave %v, above the tallest shield %v", z, maxHeight)
		}
	}
}

// TestShieldVolcanoRejectsBadParameters: a non-positive radius and a negative
// count are errors, not silent nonsense.
func TestShieldVolcanoRejectsBadParameters(t *testing.T) {
	w := shieldWorld(t, 10000, yaee.CrustOceanic)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, params := range []fengine.Params{
		{"radius_km": 0},
		{"radius_km": -10},
		{"shields": -1},
	} {
		if _, err := newShieldVolcano(env, 1, params); err == nil {
			t.Errorf("%v: no error", params)
		}
	}
}
