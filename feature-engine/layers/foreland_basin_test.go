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

// forelandWorld returns the tiny world with all-continental crust and one
// collision event centred on sample 0, converging along a tangent.
func forelandWorld(t *testing.T) (*yaee.World, yaee.CollisionEvent) {
	t.Helper()
	return withForelandEvent(t, tinyWorld(t))
}

// forelandWorldAt returns a world with the given sample spacing, all
// continental crust, and one collision event. The bounds test needs a real
// spacing: on the tiny world the interpolation margin alone is most of the
// sphere.
func forelandWorldAt(t *testing.T, spacing float64) (*yaee.World, yaee.CollisionEvent) {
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
	return withForelandEvent(t, w)
}

// withForelandEvent gives w all-continental crust and one collision event
// centred on sample 0, converging along a tangent.
func withForelandEvent(t *testing.T, w *yaee.World) (*yaee.World, yaee.CollisionEvent) {
	t.Helper()
	crust := w.Attribute(yaee.AttrCrustType)
	if crust == nil || crust.Type != yaee.Uint8 {
		t.Fatal("generated world has no crust type")
	}
	for i := range crust.Uint8s {
		crust.Uint8s[i] = yaee.CrustContinental
	}
	c := w.Positions[0]
	u := normalizeVec(crossVec(c, [3]float64{0, 0, 1}))
	if lengthVec(u) == 0 {
		u = normalizeVec(crossVec(c, [3]float64{0, 1, 0}))
	}
	event := yaee.CollisionEvent{
		Time:                 0,
		Area:                 1e6,
		InfluenceRadius:      1000,
		Centroid:             c,
		ConvergenceDirection: u,
	}
	w.CollisionHistory = []yaee.CollisionEvent{event}
	return w, event
}

// forelandStack builds one foreland_basin layer with the given parameters.
func forelandStack(t *testing.T, w *yaee.World, seed uint64, params fengine.Params) (*fengine.Env, *fengine.Composer) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: ForelandBasin, Enabled: true, Weight: 1, Seed: seed, Params: params,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return env, composer
}

// forelandBelt returns the first belt event of a built layer.
func forelandBelt(t *testing.T, composer *fengine.Composer) forelandEvent {
	t.Helper()
	entries := composer.Entries()
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	basin, ok := entries[0].Feature.(*forelandBasin)
	if !ok || len(basin.events) == 0 {
		t.Fatal("the layer has no belt event")
	}
	return basin.events[0]
}

// directionAt returns the unit direction angle radians from c toward u.
func directionAt(c, u [3]float64, angle float64) [3]float64 {
	sin, cos := math.Sincos(angle)
	return normalizeVec([3]float64{
		c[0]*cos + u[0]*sin,
		c[1]*cos + u[1]*sin,
		c[2]*cos + u[2]*sin,
	})
}

// TestForelandBasinRegistered checks the type is registered with review
// metadata.
func TestForelandBasinRegistered(t *testing.T) {
	if !slices.Contains(fengine.Types(), ForelandBasin) {
		t.Fatalf("%q is not registered; types are %v", ForelandBasin, fengine.Types())
	}
	if _, ok := fengine.Info(ForelandBasin); !ok {
		t.Fatalf("%q has no review metadata", ForelandBasin)
	}
}

// TestForelandBasinFlexuralProfile checks the one-sided asymmetric shape:
// a foredeep near the belt, a forebulge farther out, and nothing beyond the
// truncation or on the other side.
func TestForelandBasinFlexuralProfile(t *testing.T) {
	w, event := forelandWorld(t)
	radius := w.Config.Radius
	env, composer := forelandStack(t, w, 5, fengine.Params{"roughness": 0})
	basin := forelandBelt(t, composer).facing
	at := func(km float64) float64 {
		return composer.Z(query(directionAt(event.Centroid, basin, km/radius)), env)
	}
	if trough := at(50); !(trough < 0) {
		t.Fatalf("50 km from the belt gave %v, want a depression", trough)
	}
	if bulge := at(math.Pi * 85); !(bulge > 0) {
		t.Fatalf("the forebulge distance gave %v, want a rise", bulge)
	}
	if math.Abs(at(40)) <= math.Abs(at(150)) {
		t.Fatalf("the profile is not deeper near the belt: %v at 40 km, %v at 150 km", at(40), at(150))
	}
	if far := at(2.5 * math.Pi * 85); far != 0 {
		t.Fatalf("beyond two flexural wavelengths gave %v, want 0", far)
	}
	other := scaleVec(basin, -1)
	if z := composer.Z(query(directionAt(event.Centroid, other, 50/radius)), env); z != 0 {
		t.Fatalf("the orogen side gave %v, want 0", z)
	}
}

// TestForelandBasinSideFromFootprint checks the basin is placed away from the
// surviving collision footprint.
func TestForelandBasinSideFromFootprint(t *testing.T) {
	w, event := forelandWorld(t)
	u := event.ConvergenceDirection
	at := -1
	for i, p := range w.Positions {
		if dotVec(p, u) > 0.3 {
			at = i
			break
		}
	}
	if at < 0 {
		t.Skip("no sample lies on the convergence side")
	}
	w.CollisionHistory[0].Samples = []yaee.CollisionSample{{Sample: int32(at), Influence: 1}}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newForelandBasin(env, 5, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	basin := feature.(*forelandBasin)
	if len(basin.events) != 1 {
		t.Fatalf("got %d events, want 1", len(basin.events))
	}
	if dotVec(basin.events[0].facing, u) >= 0 {
		t.Fatalf("basin faces the footprint side: facing %v, convergence %v", basin.events[0].facing, u)
	}
}

// TestForelandBasinSideFromOrogeny checks the orogeny mask decides the side
// when there is no footprint.
func TestForelandBasinSideFromOrogeny(t *testing.T) {
	w, event := forelandWorld(t)
	u := event.ConvergenceDirection
	orogeny := w.Attribute(yaee.AttrOrogenyType)
	age := w.Attribute(yaee.AttrOrogenyAge)
	if orogeny == nil || age == nil {
		t.Fatal("generated world has no orogeny attributes")
	}
	on := false
	for i, p := range w.Positions {
		orogeny.Uint8s[i] = yaee.OrogenyNone
		age.Float64s[i] = 0
		if dotVec(p, u) > 0 {
			orogeny.Uint8s[i] = yaee.OrogenyHimalayan
			on = true
		}
	}
	if !on {
		t.Skip("no sample lies on the convergence side")
	}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newForelandBasin(env, 5, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	basin := feature.(*forelandBasin)
	if len(basin.events) != 1 {
		t.Fatalf("got %d events, want 1", len(basin.events))
	}
	if dotVec(basin.events[0].facing, u) >= 0 {
		t.Fatalf("basin faces the orogeny side: facing %v, convergence %v", basin.events[0].facing, u)
	}
}

// TestForelandBasinZeroMask: no usable event, or no continental crust, gives a
// zero modifier.
func TestForelandBasinZeroMask(t *testing.T) {
	w, _ := forelandWorld(t)
	env, composer := forelandStack(t, w, 5, fengine.Params{"events": 0})
	for _, p := range w.Positions {
		if m := composer.Evaluate(query(p), env); m.Z != 0 || len(m.Contributions) != 0 {
			t.Fatalf("zero events gave %+v at %v, want nothing", m, p)
		}
	}

	// A terrane that circles the sphere has no centroid: no basin.
	ring, _ := forelandWorld(t)
	ring.CollisionHistory[0].Centroid = [3]float64{}
	ringEnv, ringComposer := forelandStack(t, ring, 5, nil)
	for _, p := range ring.Positions {
		if z := ringComposer.Z(query(p), ringEnv); z != 0 {
			t.Fatalf("a centroidless event gave %v at %v, want 0", z, p)
		}
	}

	// A foreland basin needs continental crust.
	ocean, _ := forelandWorld(t)
	crust := ocean.Attribute(yaee.AttrCrustType)
	for i := range crust.Uint8s {
		crust.Uint8s[i] = yaee.CrustOceanic
	}
	oceanEnv, oceanComposer := forelandStack(t, ocean, 5, nil)
	for _, p := range ocean.Positions {
		if m := oceanComposer.Evaluate(query(p), oceanEnv); m.Z != 0 || len(m.Contributions) != 0 {
			t.Fatalf("an oceanic world gave %+v at %v, want nothing", m, p)
		}
	}
}

// TestForelandBasinDeterministic: the same seed and query give the same value,
// bit for bit.
func TestForelandBasinDeterministic(t *testing.T) {
	w, event := forelandWorld(t)
	envA, a := forelandStack(t, w, 9, nil)
	envB, b := forelandStack(t, w, 9, nil)
	p := query(directionAt(event.Centroid, forelandBelt(t, a).facing, 80/w.Config.Radius))
	if x, y := a.Z(p, envA), b.Z(p, envB); x != y {
		t.Fatalf("same seed rebuilt gave %v then %v", x, y)
	}
	if x, y := a.Z(p, envA), a.Z(p, envA); x != y {
		t.Fatalf("same query gave %v then %v", x, y)
	}
}

// TestForelandBasinBounds checks the declared cap contains every effect and
// that outside it the influence is exactly zero.
func TestForelandBasinBounds(t *testing.T) {
	w, event := forelandWorldAt(t, 3000)
	radius := w.Config.Radius
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newForelandBasin(env, 5, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	bounds := feature.Bounds()
	if bounds.Radius >= math.Pi {
		t.Fatalf("one collision gave the whole sphere as bounds: %+v", bounds)
	}
	if !(feature.ScaleKm() > 0) {
		t.Fatalf("ScaleKm = %v, want a positive wavelength", feature.ScaleKm())
	}
	basin := feature.(*forelandBasin).events[0].facing
	effect := false
	for _, km := range []float64{20, 50, 100, 267, 500} {
		p := directionAt(event.Centroid, basin, km/radius)
		m := feature.Eval(query(p), env)
		if !bounds.Contains(p) {
			t.Fatalf("effect %+v at %.0f km lies outside the bounds %+v", m, km, bounds)
		}
		effect = effect || m.Influence > 0
	}
	if !effect {
		t.Fatal("the collision had no effect anywhere")
	}
	outside := scaleVec(event.Centroid, -1)
	if bounds.Contains(outside) {
		t.Fatalf("the antipode of the event lies inside the bounds %+v", bounds)
	}
	if m := feature.Eval(query(outside), env); m.DZ != 0 || m.Influence != 0 {
		t.Fatalf("outside the bounds gave %+v, want nothing", m)
	}
	// The support must fade to zero inside the cap: the orogen side of the
	// belt is not folded onto the belt line by the wobble, which would leave
	// a nonzero basin right at the cap edge.
	e1, e2 := tangentBasis(bounds.Center)
	for i := 0; i < 360; i++ {
		az := 2 * math.Pi * float64(i) / 360
		dir := normalizeVec([3]float64{
			math.Cos(az)*e1[0] + math.Sin(az)*e2[0],
			math.Cos(az)*e1[1] + math.Sin(az)*e2[1],
			math.Cos(az)*e1[2] + math.Sin(az)*e2[2],
		})
		p := rotateToward(bounds.Center, dir, bounds.Radius-1e-6)
		if m := feature.Eval(query(p), env); m.DZ != 0 || m.Influence != 0 {
			t.Fatalf("bounds edge direction %v gave %+v, want the zero modifier", dir, m)
		}
	}
}

// TestForelandBasinBandLimit: the composer drops the layer at a coarse
// spacing, keeps it at a fine one, and the forebulge is dropped before the
// trough inside Eval.
func TestForelandBasinBandLimit(t *testing.T) {
	w, event := forelandWorld(t)
	radius := w.Config.Radius
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newForelandBasin(env, 5, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	basin := feature.(*forelandBasin).events[0].facing
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: ForelandBasin, Enabled: true, Weight: 1, Seed: 5,
	}})
	if err != nil {
		t.Fatal(err)
	}
	p := query(directionAt(event.Centroid, basin, 60/radius))
	p.SpacingKm = feature.ScaleKm()
	if z := composer.Z(p, env); z != 0 {
		t.Fatalf("out of band gave %v, want 0", z)
	}
	p.SpacingKm = feature.ScaleKm() / 8
	if z := composer.Z(p, env); z == 0 {
		t.Fatal("in band gave 0, want a contribution")
	}
	// Between the forebulge band and the trough band the layer still applies,
	// but only the trough remains.
	p.SpacingKm = 200
	p.P = directionAt(event.Centroid, basin, math.Pi*85/radius)
	if z := composer.Z(p, env); z != 0 {
		t.Fatalf("the forebulge at a coarse spacing gave %v, want 0", z)
	}
	p.P = directionAt(event.Centroid, basin, 50/radius)
	if z := composer.Z(p, env); !(z < 0) {
		t.Fatalf("the trough at a coarse spacing gave %v, want a depression", z)
	}
}

// TestForelandBasinAlongStrikeEnds: the basin is limited along the belt.
func TestForelandBasinAlongStrikeEnds(t *testing.T) {
	w, event := forelandWorld(t)
	radius := w.Config.Radius
	env, composer := forelandStack(t, w, 5, fengine.Params{"roughness": 0})
	basin := forelandBelt(t, composer).facing
	axis := normalizeVec(crossVec(event.Centroid, event.ConvergenceDirection))
	if z := composer.Z(query(directionAt(event.Centroid, basin, 50/radius)), env); !(z < 0) {
		t.Fatalf("near the belt gave %v, want a depression", z)
	}
	// Two thousand km along strike is beyond the 1.5 x 1000 km half length.
	base := directionAt(event.Centroid, axis, 2000/radius)
	p := directionAt(base, basin, 50/radius)
	if z := composer.Z(query(p), env); z != 0 {
		t.Fatalf("beyond the along-strike end gave %v, want 0", z)
	}
}

// TestForelandBasinWobble: the seeded noise breaks the profile's symmetry, so
// two points the same distance from the belt do not agree.
func TestForelandBasinWobble(t *testing.T) {
	w, event := forelandWorld(t)
	radius := w.Config.Radius
	env, composer := forelandStack(t, w, 5, nil)
	belt := forelandBelt(t, composer)
	a := directionAt(event.Centroid, belt.facing, 100/radius)
	base := directionAt(event.Centroid, belt.axis, 400/radius)
	b := directionAt(base, belt.facing, 100/radius)
	if za, zb := composer.Z(query(a), env), composer.Z(query(b), env); za == zb {
		t.Fatalf("the wobble left the profile symmetric: %v at both points", za)
	}
}

// TestForelandBasinRanges: influence stays in [0, 1] and the height stays
// inside the foredeep and forebulge amplitudes, across the profile and at the
// poles.
func TestForelandBasinRanges(t *testing.T) {
	w, event := forelandWorld(t)
	radius := w.Config.Radius
	env, composer := forelandStack(t, w, 5, nil)
	basin := forelandBelt(t, composer).facing
	for km := 0.0; km <= 700; km += 10 {
		m := composer.Evaluate(query(directionAt(event.Centroid, basin, km/radius)), env)
		if m.Z < -3.7 || m.Z > 0.2 {
			t.Fatalf("%.0f km from the belt gave %v, outside the foredeep and forebulge range", km, m.Z)
		}
		for _, c := range m.Contributions {
			if c.Influence < 0 || c.Influence > 1 {
				t.Fatalf("%.0f km from the belt gave influence %v, want 0 to 1", km, c.Influence)
			}
		}
	}
	for _, p := range [][3]float64{{0, 0, 1}, {0, 0, -1}, {1e-9, 0, 1}, {0, 1e-9, -1}} {
		z := composer.Z(query(normalizeVec(p)), env)
		if math.IsNaN(z) || math.IsInf(z, 0) {
			t.Fatalf("query at %v gave %v", p, z)
		}
	}
}
