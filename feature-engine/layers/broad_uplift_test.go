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

// broadWorld generates a small world at the given sample spacing.
func broadWorld(t *testing.T, spacing float64) *yaee.World {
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
	return w
}

// broadFeature builds one broad_uplift feature with the given parameters.
func broadFeature(t *testing.T, w *yaee.World, seed uint64, params fengine.Params) (*fengine.Env, *broadUplift) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newBroadUplift(env, seed, params)
	if err != nil {
		t.Fatal(err)
	}
	layer, ok := feature.(*broadUplift)
	if !ok {
		t.Fatalf("newBroadUplift returned %T", feature)
	}
	return env, layer
}

// broadToward returns the unit direction angle radians from c toward u.
func broadToward(c, u [3]float64, angle float64) [3]float64 {
	sin, cos := math.Sincos(angle)
	return normalizeVec([3]float64{
		c[0]*cos + u[0]*sin,
		c[1]*cos + u[1]*sin,
		c[2]*cos + u[2]*sin,
	})
}

// broadPoints returns count evenly spread unit directions, with no pole bias.
func broadPoints(count int) [][3]float64 {
	points := make([][3]float64, count)
	for i := range count {
		z := 1 - 2*(float64(i)+0.5)/float64(count)
		r := math.Sqrt(max(0, 1-z*z))
		sin, cos := math.Sincos(float64(i) * 2.399963229728653)
		points[i] = [3]float64{r * cos, r * sin, z}
	}
	return points
}

// TestBroadUpliftRegistered checks the type is registered with review
// metadata and that the defaults describe it.
func TestBroadUpliftRegistered(t *testing.T) {
	if !slices.Contains(fengine.Types(), BroadUplift) {
		t.Fatalf("%q is not registered; types are %v", BroadUplift, fengine.Types())
	}
	info, ok := fengine.Info(BroadUplift)
	if !ok {
		t.Fatalf("%q has no review metadata", BroadUplift)
	}
	for _, name := range []string{"swells", "radius_km", "amplitude_km", "tilt_km"} {
		if !slices.ContainsFunc(info.Params, func(s fengine.ParamSpec) bool { return s.Name == name }) {
			t.Errorf("parameter %q has no ParamSpec", name)
		}
	}
}

// TestBroadUpliftDefaultsWork checks the layer has an effect on the whole
// sphere with no parameters, and that its influence stays in [0, 1].
func TestBroadUpliftDefaultsWork(t *testing.T) {
	w := tinyWorld(t)
	env, layer := broadFeature(t, w, 5, fengine.Params{})
	effect := false
	for _, p := range broadPoints(500) {
		m := layer.Eval(query(p), env)
		if m.Influence < 0 || m.Influence > 1 {
			t.Fatalf("influence %v at %v, want 0 to 1", m.Influence, p)
		}
		effect = effect || m.DZ != 0
	}
	if !effect {
		t.Fatal("the default layer gave nothing anywhere")
	}
}

// TestBroadUpliftBothSignsAndRange checks the field has both a swell and a
// sag with defaults, and stays within the amplitude and tilt cap.
func TestBroadUpliftBothSignsAndRange(t *testing.T) {
	w := tinyWorld(t)
	env, layer := broadFeature(t, w, 5, fengine.Params{})
	limit := layer.amplitude + layer.tilt
	low, high := 0.0, 0.0
	for _, p := range broadPoints(4000) {
		m := layer.Eval(query(p), env)
		if math.IsNaN(m.DZ) || math.IsInf(m.DZ, 0) {
			t.Fatalf("query at %v gave %v", p, m.DZ)
		}
		if math.Abs(m.DZ) > limit+1e-12 {
			t.Fatalf("DZ %v at %v exceeds the amplitude and tilt cap %v", m.DZ, p, limit)
		}
		low, high = min(low, m.DZ), max(high, m.DZ)
	}
	if !(high > 0) || !(low < 0) {
		t.Fatalf("the default field ranges %v to %v, want both a swell and a sag", low, high)
	}
}

// TestBroadUpliftZeroMask checks that no swells and no tilt, or a zero
// amplitude and no tilt, give exactly nothing everywhere.
func TestBroadUpliftZeroMask(t *testing.T) {
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, params := range []fengine.Params{
		{"swells": 0, "tilt_km": 0},
		{"amplitude_km": 0, "tilt_km": 0},
	} {
		feature, err := newBroadUplift(env, 3, params)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range w.Positions {
			if m := feature.Eval(query(p), env); m.DZ != 0 || m.Influence != 0 {
				t.Fatalf("%v gave %+v at %v, want nothing", params, m, p)
			}
		}
	}
}

// TestBroadUpliftDeterministic checks that the same seed and query agree bit
// for bit, and that another seed gives another field.
func TestBroadUpliftDeterministic(t *testing.T) {
	w := tinyWorld(t)
	env, first := broadFeature(t, w, 9, fengine.Params{})
	_, second := broadFeature(t, w, 9, fengine.Params{})
	_, other := broadFeature(t, w, 10, fengine.Params{})
	differs := false
	for _, p := range broadPoints(200) {
		q := query(p)
		if a, b := first.Eval(q, env), second.Eval(q, env); a != b {
			t.Fatalf("same seed rebuilt gave %+v then %+v at %v", a, b, p)
		}
		if a, b := first.Eval(q, env), first.Eval(q, env); a != b {
			t.Fatalf("same query gave %+v then %+v at %v", a, b, p)
		}
		if first.Eval(q, env) != other.Eval(q, env) {
			differs = true
		}
	}
	if !differs {
		t.Fatal("two seeds gave the same field everywhere")
	}
}

// TestBroadUpliftTilt checks the optional tilt is a degree-one plane along the
// seeded axis: full at its poles, zero on its great circle.
func TestBroadUpliftTilt(t *testing.T) {
	w := tinyWorld(t)
	env, layer := broadFeature(t, w, 4, fengine.Params{"swells": 0, "tilt_km": 0.5})
	axis := layer.axis
	if z := layer.Eval(query(axis), env).DZ; math.Abs(z-0.5) > 1e-12 {
		t.Fatalf("tilt at the axis pole = %v, want 0.5", z)
	}
	if z := layer.Eval(query(scaleVec(axis, -1)), env).DZ; math.Abs(z+0.5) > 1e-12 {
		t.Fatalf("tilt at the antipode = %v, want -0.5", z)
	}
	e1, _ := tangentBasis(axis)
	if z := layer.Eval(query(e1), env).DZ; math.Abs(z) > 1e-12 {
		t.Fatalf("tilt on its great circle = %v, want 0", z)
	}
}

// TestBroadUpliftDomeCutoff checks one dome is smooth and positive inside its
// radius and exactly zero from its edge outward.
func TestBroadUpliftDomeCutoff(t *testing.T) {
	w := tinyWorld(t)
	env, layer := broadFeature(t, w, 2, fengine.Params{"swells": 1, "tilt_km": 0})
	d := layer.domes[0]
	radius := w.Config.Radius
	centre := layer.Eval(query(d.centre), env)
	if !(math.Abs(centre.DZ) > 0) || !(centre.Influence > 0) {
		t.Fatalf("dome centre gave %+v, want an effect", centre)
	}
	e1, _ := tangentBasis(d.centre)
	at := func(km float64) fengine.Modifier {
		return layer.Eval(query(broadToward(d.centre, e1, km/radius)), env)
	}
	if edge := at(d.radiusKm); math.Abs(edge.DZ) > 1e-9 || edge.Influence > 1e-9 {
		t.Fatalf("at the radius gave %+v, want nothing", edge)
	}
	if beyond := at(d.radiusKm + 1); beyond.DZ != 0 || beyond.Influence != 0 {
		t.Fatalf("beyond the radius gave %+v, want nothing", beyond)
	}
	if half := at(d.radiusKm / 2); !(math.Abs(half.DZ) > 0) || !(math.Abs(half.DZ) < math.Abs(centre.DZ)) {
		t.Fatalf("halfway gave %+v, want a smaller effect than the centre %+v", half, centre)
	}
}

// TestBroadUpliftBounds checks the declared cap holds every effect, and that a
// tilt, which can act anywhere, declares the whole sphere.
func TestBroadUpliftBounds(t *testing.T) {
	w := broadWorld(t, 3000)
	env, layer := broadFeature(t, w, 3, fengine.Params{"swells": 1, "tilt_km": 0})
	bounds := layer.Bounds()
	if bounds.Radius >= math.Pi {
		t.Fatalf("one dome gave the whole sphere as bounds: %+v", bounds)
	}
	if !(layer.ScaleKm() > 0) {
		t.Fatalf("ScaleKm = %v, want a positive wavelength", layer.ScaleKm())
	}
	centre := layer.domes[0].centre
	if m := layer.Eval(query(centre), env); !(m.DZ*layer.domes[0].rise > 0) {
		t.Fatalf("dome centre gave %+v, want the dome's own sign %v", m, layer.domes[0].rise)
	}
	if !bounds.Contains(centre) {
		t.Fatalf("the dome centre lies outside its bounds %+v", bounds)
	}
	outside := scaleVec(centre, -1)
	if bounds.Contains(outside) {
		t.Fatalf("the antipode lies inside the bounds %+v", bounds)
	}
	if m := layer.Eval(query(outside), env); m.DZ != 0 || m.Influence != 0 {
		t.Fatalf("outside the bounds gave %+v, want nothing", m)
	}

	_, tilted := broadFeature(t, w, 3, fengine.Params{"swells": 0, "tilt_km": 0.5})
	if r := tilted.Bounds().Radius; r < math.Pi {
		t.Fatalf("a tilt gave bounds radius %v, want the whole sphere", r)
	}
}

// TestBroadUpliftBandLimit checks the composer drops the layer at its own
// scale and keeps it well inside that band.
func TestBroadUpliftBandLimit(t *testing.T) {
	w := tinyWorld(t)
	env, layer := broadFeature(t, w, 5, fengine.Params{})
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: BroadUplift, Enabled: true, Weight: 1, Seed: 5,
	}})
	if err != nil {
		t.Fatal(err)
	}
	p := query(layer.domes[0].centre)
	if z := composer.Z(p, env); z == 0 {
		t.Fatal("the finest query gave 0, want a contribution")
	}
	p.SpacingKm = layer.ScaleKm()
	if z := composer.Z(p, env); z != 0 {
		t.Fatalf("out of band gave %v, want 0", z)
	}
	p.SpacingKm = layer.ScaleKm() / 4
	if z := composer.Z(p, env); z == 0 {
		t.Fatal("in band gave 0, want a contribution")
	}
}

// TestBroadUpliftIsGentle checks the field changes slowly: a 100 km step
// changes it by a small fraction of its amplitude, and a coarse query sees the
// same value because the principal shape has no finer bands.
func TestBroadUpliftIsGentle(t *testing.T) {
	w := tinyWorld(t)
	env, layer := broadFeature(t, w, 5, fengine.Params{})
	radius := w.Config.Radius
	base := layer.domes[0].centre
	e1, _ := tangentBasis(base)
	previous := layer.Eval(query(base), env).DZ
	largest := 0.0
	for km := 100.0; km <= 2000; km += 100 {
		z := layer.Eval(query(broadToward(base, e1, km/radius)), env).DZ
		largest = max(largest, math.Abs(z-previous))
		previous = z
	}
	limit := 0.25 * (layer.amplitude + layer.tilt)
	if largest > limit {
		t.Fatalf("largest change over 100 km is %v, above %v", largest, limit)
	}

	q := query(base)
	q.SpacingKm = 1000 // well inside the band of the default shape
	if a, b := layer.Eval(query(base), env), layer.Eval(q, env); a != b {
		t.Fatalf("spacing changed the value: %+v then %+v", a, b)
	}
}

// TestBroadUpliftRejectsBadParameters checks nonsense parameters are errors,
// not silent zeros.
func TestBroadUpliftRejectsBadParameters(t *testing.T) {
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, params := range []fengine.Params{
		{"radius_km": 0},
		{"radius_km": -1},
		{"amplitude_km": -1},
		{"tilt_km": -1},
	} {
		if _, err := newBroadUplift(env, 1, params); err == nil {
			t.Errorf("params %v gave no error", params)
		}
	}
}
