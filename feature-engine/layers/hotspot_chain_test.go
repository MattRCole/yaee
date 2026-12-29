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

// hotspotWorld generates a small world of one moving oceanic plate, so a
// hotspot chain is deterministic and runs along a known great circle. The
// plate turns about +z at 0.01 rad/My: at Earth radius that is 63.7 km/My.
func hotspotWorld(t *testing.T) *yaee.World {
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
	crust := w.Attribute(yaee.AttrCrustType)
	for i := range crust.Uint8s {
		crust.Uint8s[i] = yaee.CrustOceanic
	}
	plate := w.Attribute(yaee.AttrPlate)
	for i := range plate.Int32s {
		plate.Int32s[i] = 0
	}
	w.PlateMotions = []yaee.PlateMotion{{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}}
	return w
}

// buildHotspot returns the env and the hotspot chain built from w.
func buildHotspot(t *testing.T, w *yaee.World, seed uint64, params fengine.Params) (*fengine.Env, *hotspotChain) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newHotspotChain(env, seed, params)
	if err != nil {
		t.Fatal(err)
	}
	chain, ok := feature.(*hotspotChain)
	if !ok {
		t.Fatalf("newHotspotChain returned %T", feature)
	}
	return env, chain
}

func TestHotspotChainIsRegistered(t *testing.T) {
	if !slices.Contains(fengine.Types(), HotspotChain) {
		t.Fatalf("%q is not registered; types are %v", HotspotChain, fengine.Types())
	}
	info, ok := fengine.Info(HotspotChain)
	if !ok {
		t.Fatalf("%q has no FeatureInfo", HotspotChain)
	}
	if info.Summary == "" || info.LookFor == "" || info.Term == "" {
		t.Errorf("incomplete FeatureInfo: %+v", info)
	}
	if len(info.Params) == 0 {
		t.Error("no ParamSpecs")
	}
	for _, spec := range info.Params {
		if spec.Name == "" || spec.Doc == "" || spec.Min > spec.Default || spec.Default > spec.Max {
			t.Errorf("bad ParamSpec: %+v", spec)
		}
	}
}

// TestHotspotChainDefaults: the chain starts at the source, follows the plate's
// great circle, spaces stations in km, and shrinks with age.
func TestHotspotChainDefaults(t *testing.T) {
	w := hotspotWorld(t)
	env, chain := buildHotspot(t, w, 7, nil)
	radius := w.Config.Radius
	if !(chain.ScaleKm() > 0) {
		t.Fatalf("ScaleKm = %v, want a positive wavelength", chain.ScaleKm())
	}
	if len(chain.stations) < 3 {
		t.Fatalf("got %d stations, want a chain", len(chain.stations))
	}
	if !(chain.speed > 0) {
		t.Fatalf("speed = %v, want the plate speed", chain.speed)
	}
	if dot := dotVec(chain.stations[0].centre, chain.source); dot < 1-1e-12 {
		t.Fatalf("first station %v is not at the source %v", chain.stations[0].centre, chain.source)
	}
	for i := 1; i < len(chain.stations); i++ {
		prev, st := chain.stations[i-1], chain.stations[i]
		if d := angleBetween(prev.centre, st.centre) * radius; math.Abs(d-120) > 1e-6 {
			t.Errorf("station %d is %.6f km from the previous, want 120", i, d)
		}
		if !(st.age > prev.age) {
			t.Errorf("station %d age %v is not above %v", i, st.age, prev.age)
		}
		if st.radius > prev.radius || st.height > prev.height {
			t.Errorf("station %d is not smaller than the previous: %+v then %+v", i, prev, st)
		}
		if want := angleBetween(chain.source, st.centre) * radius / chain.speed; math.Abs(st.age-want) > 1e-9 {
			t.Errorf("station %d age = %v, want distance/speed = %v", i, st.age, want)
		}
	}
	if !(chain.stations[len(chain.stations)-1].radius < chain.stations[0].radius) {
		t.Error("the oldest cone is not smaller than the youngest")
	}
	if crust := w.Attribute(yaee.AttrCrustType); crust.Uint8s[env.NearestSample(chain.source)] != yaee.CrustOceanic {
		t.Error("the hotspot source is not on oceanic crust")
	}
}

// TestHotspotChainFollowsPlateMotion: the chain runs along the velocity of the
// plate under the hotspot, and a different plate rotation bends it elsewhere.
func TestHotspotChainFollowsPlateMotion(t *testing.T) {
	w := hotspotWorld(t)
	_, chain := buildHotspot(t, w, 7, nil)
	want := normalizeVec(plateVelocity(w.PlateMotions[0], chain.source, w.Config.Radius))
	if dot := dotVec(chain.direction, want); dot < 1-1e-12 {
		t.Fatalf("chain direction %v, want the plate velocity direction %v", chain.direction, want)
	}
	// Every station lies on the great circle through the source along the
	// plate's direction: the plane's normal is source × direction.
	normal := crossVec(chain.source, chain.direction)
	for i, st := range chain.stations {
		if dot := dotVec(st.centre, normal); math.Abs(dot) > 1e-12 {
			t.Fatalf("station %d at %v leaves the source's great circle: dot %v", i, st.centre, dot)
		}
	}
	if dotVec(chain.stations[1].centre, chain.direction) <= dotVec(chain.stations[0].centre, chain.direction) {
		t.Error("the chain does not advance in the plate's direction")
	}

	other := hotspotWorld(t)
	other.PlateMotions[0].Axis = [3]float64{0, 1, 0}
	_, bent := buildHotspot(t, other, 7, nil)
	if dotVec(chain.direction, bent.direction) > 0.9 {
		t.Fatalf("axes +z and +y gave nearly the same direction: %v and %v", chain.direction, bent.direction)
	}
}

// TestHotspotChainMasksToOcean: the oceanic mask fades the chain out at
// continental crust, and a world with no ocean has no chain at all.
func TestHotspotChainMasksToOcean(t *testing.T) {
	w := hotspotWorld(t)
	env, chain := buildHotspot(t, w, 7, nil)
	if len(chain.stations) == 0 {
		t.Fatal("an oceanic world gave no stations")
	}
	p := chain.stations[0].centre
	full := chain.Eval(query(p), env)
	if !(full.DZ > 0) || !(full.Influence > 0) {
		t.Fatalf("the youngest edifice gave %+v, want a rise", full)
	}
	// The gate is the smoothed oceanic share: with no oceanic share under the
	// cone it is exactly zero.
	chain.oceanic = make([]float64, len(chain.oceanic))
	if m := chain.Eval(query(p), env); m.DZ != 0 || m.Influence != 0 {
		t.Fatalf("a zero oceanic share gave %+v, want no effect", m)
	}

	land := hotspotWorld(t)
	landCrust := land.Attribute(yaee.AttrCrustType)
	for i := range landCrust.Uint8s {
		landCrust.Uint8s[i] = yaee.CrustContinental
	}
	landEnv, bare := buildHotspot(t, land, 7, nil)
	if len(bare.stations) != 0 {
		t.Fatalf("a continental world gave %d stations, want none", len(bare.stations))
	}
	for _, q := range land.Positions {
		if m := bare.Eval(query(q), landEnv); m.DZ != 0 || m.Influence != 0 {
			t.Fatalf("a continental world gave %+v, want no effect", m)
		}
	}
}

// TestHotspotChainZeroMask: far from every cone the mask is exactly zero, and a
// zero height leaves no rise.
func TestHotspotChainZeroMask(t *testing.T) {
	w := hotspotWorld(t)
	env, chain := buildHotspot(t, w, 7, nil)
	c := chain.stations[0].centre
	antipode := [3]float64{-c[0], -c[1], -c[2]}
	if m := chain.Eval(query(antipode), env); m.DZ != 0 || m.Influence != 0 {
		t.Fatalf("the antipode gave %+v, want the zero modifier", m)
	}
	_, flat := buildHotspot(t, w, 7, fengine.Params{"base_height_km": 0})
	if m := flat.Eval(query(c), env); m.DZ != 0 {
		t.Fatalf("zero height gave %v, want 0", m.DZ)
	}
}

// TestHotspotChainDeterministic: the same seed and world rebuild the same
// stations and the same values.
func TestHotspotChainDeterministic(t *testing.T) {
	w := hotspotWorld(t)
	env, first := buildHotspot(t, w, 21, nil)
	_, second := buildHotspot(t, w, 21, nil)
	if !slices.Equal(first.stations, second.stations) {
		t.Fatal("the same seed rebuilt different stations")
	}
	for _, p := range w.Positions {
		if a, b := first.Eval(query(p), env), second.Eval(query(p), env); a != b {
			t.Fatalf("the same seed gave %+v then %+v", a, b)
		}
	}
	if first.Bounds() != second.Bounds() {
		t.Fatal("the same seed gave different bounds")
	}
}

// TestHotspotChainBandLimit: the composer drops the layer at a coarse spacing,
// and inside Eval the small old cones drop out first.
func TestHotspotChainBandLimit(t *testing.T) {
	w := hotspotWorld(t)
	env, chain := buildHotspot(t, w, 7, nil)
	young := chain.stations[0]
	old := chain.stations[len(chain.stations)-1]
	fine := fengine.Query{Point: fengine.Point{P: young.centre}}
	if m := chain.Eval(fine, env); !(m.DZ > 0) {
		t.Fatalf("the finest detail gave %+v, want a rise", m)
	}
	composer := fengine.New(fengine.Entry{Feature: chain, Weight: 1})
	if z := composer.Z(fine, env); !(z > 0) {
		t.Fatalf("the composer dropped the layer at the finest detail: %v", z)
	}
	coarse := fine
	coarse.SpacingKm = chain.ScaleKm()/2 + 1
	if z := composer.Z(coarse, env); z != 0 {
		t.Fatalf("the composer kept the layer at spacing %v: %v", coarse.SpacingKm, z)
	}
	if old.radius >= young.radius {
		t.Fatal("the oldest cone is not the smallest")
	}
	banded := fengine.Query{Point: fengine.Point{P: old.centre}, SpacingKm: old.radius + 1}
	if m := chain.Eval(banded, env); m.Influence != 0 {
		t.Fatalf("the old cone survived a spacing above its radius: %+v", m)
	}
	if m := chain.Eval(fengine.Query{Point: fengine.Point{P: young.centre}, SpacingKm: old.radius + 1}, env); !(m.DZ > 0) {
		t.Fatalf("the young cone was dropped at a spacing below its radius: %+v", m)
	}
}

// TestHotspotChainBounds: the cap contains every cone, every effect is inside
// it, and nothing outside it gets influence.
func TestHotspotChainBounds(t *testing.T) {
	w := hotspotWorld(t)
	env, chain := buildHotspot(t, w, 7, nil)
	bounds := chain.Bounds()
	if bounds.Radius >= math.Pi {
		t.Fatalf("a %d-station chain declared whole-sphere bounds", len(chain.stations))
	}
	for i, st := range chain.stations {
		if !bounds.Contains(st.centre) {
			t.Fatalf("station %d at %v is outside the bounds %+v", i, st.centre, bounds)
		}
		if d := angleBetween(bounds.Center, st.centre) + st.radius/w.Config.Radius; d > bounds.Radius+1e-12 {
			t.Fatalf("station %d's disc reaches %v rad, past the bounds %v", i, d, bounds.Radius)
		}
	}
	for i := 0; i < 360; i++ {
		p := uniformPoint(99, i)
		m := chain.Eval(query(p), env)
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
	c := bounds.Center
	outside := [3]float64{-c[0], -c[1], -c[2]}
	if m := chain.Eval(query(outside), env); m.Influence != 0 || m.DZ != 0 {
		t.Fatalf("a direction outside the bounds gave %+v", m)
	}
}

// TestHotspotChainNeedsPlateMotion: a motionless plate leaves no chain.
func TestHotspotChainNeedsPlateMotion(t *testing.T) {
	w := hotspotWorld(t)
	w.PlateMotions[0].AngularSpeed = 0
	env, chain := buildHotspot(t, w, 7, nil)
	if len(chain.stations) != 0 {
		t.Fatalf("a motionless plate gave %d stations", len(chain.stations))
	}
	for _, p := range w.Positions {
		if m := chain.Eval(query(p), env); m.DZ != 0 || m.Influence != 0 {
			t.Fatalf("a motionless plate gave %+v, want no effect", m)
		}
	}
}

// TestHotspotChainLengthParameters: age and length caps shorten the chain from
// the old end, and zero gives the single edifice at the source.
func TestHotspotChainLengthParameters(t *testing.T) {
	w := hotspotWorld(t)
	_, full := buildHotspot(t, w, 7, nil)
	_, none := buildHotspot(t, w, 7, fengine.Params{"max_age_my": 0})
	if len(none.stations) != 1 {
		t.Fatalf("max_age_my 0 gave %d stations, want 1", len(none.stations))
	}
	_, short := buildHotspot(t, w, 7, fengine.Params{"chain_length_km": 240})
	if len(short.stations) != 3 {
		t.Fatalf("chain_length_km 240 at 120 km spacing gave %d stations, want 3", len(short.stations))
	}
	if !(len(full.stations) > len(short.stations)) {
		t.Fatalf("the default chain (%d) is not longer than the capped one (%d)", len(full.stations), len(short.stations))
	}
	// At half the plate speed the same distance spans twice the age.
	slow := hotspotWorld(t)
	slow.PlateMotions[0].AngularSpeed = 0.005
	_, slower := buildHotspot(t, slow, 7, nil)
	if !(slower.stations[1].age > 1.9*full.stations[1].age) {
		t.Fatalf("half the speed gave age %v, want about twice %v", slower.stations[1].age, full.stations[1].age)
	}
}

// TestHotspotChainParamDefaults: every ParamSpec default is the value the code
// uses when the parameter is absent.
func TestHotspotChainParamDefaults(t *testing.T) {
	w := hotspotWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	base, err := newHotspotChain(env, 5, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := base.(*hotspotChain)
	info, ok := fengine.Info(HotspotChain)
	if !ok {
		t.Fatal("no FeatureInfo")
	}
	for _, spec := range info.Params {
		got, err := newHotspotChain(env, 5, fengine.Params{spec.Name: spec.Default})
		if err != nil {
			t.Fatalf("%s: %v", spec.Name, err)
		}
		if !slices.Equal(got.(*hotspotChain).stations, want.stations) {
			t.Errorf("%s: the spec default %v differs from the code default", spec.Name, spec.Default)
		}
	}
}

// TestHotspotChainRejectsBadParameters: a zero spacing, radius, or age scale is
// an error, not a silent division by zero.
func TestHotspotChainRejectsBadParameters(t *testing.T) {
	w := hotspotWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, params := range []fengine.Params{
		{"station_spacing_km": 0},
		{"base_radius_km": 0},
		{"age_scale_my": 0},
	} {
		if _, err := newHotspotChain(env, 1, params); err == nil {
			t.Errorf("%v: no error", params)
		}
	}
}
