// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"slices"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// arcRidgeWorld returns a tiny two-plate world with one subduction front on
// the boundary: plate 0 is downgoing (identity 100) and plate 1 overriding
// (identity 200), with the front vertex on an overriding sample.
func arcRidgeWorld(t *testing.T) *yaee.World {
	t.Helper()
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
		Vertices:           []yaee.SubductionFrontVertex{{Position: w.Positions[len(w.Positions)/2]}},
	}}
	return w
}

// arcRidgeStack builds a one-layer stack of arc_ridge with the parameters.
func arcRidgeStack(t *testing.T, w *yaee.World, seed uint64, params fengine.Params) (*fengine.Env, *fengine.Composer) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: ArcRidge, Enabled: true, Weight: 1, Seed: seed, Params: params,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return env, composer
}

// arcRidgeFeature builds the layer directly, so tests can read its per-sample
// ridge.
func arcRidgeFeature(t *testing.T, w *yaee.World, seed uint64, params fengine.Params) (*fengine.Env, *arcRidge) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newArcRidge(env, seed, params)
	if err != nil {
		t.Fatal(err)
	}
	return env, feature.(*arcRidge)
}

// withParam returns a copy of params with one value replaced.
func withParam(params fengine.Params, name string, value float64) fengine.Params {
	out := make(fengine.Params, len(params)+1)
	for k, v := range params {
		out[k] = v
	}
	out[name] = value
	return out
}

func TestArcRidgeIsRegistered(t *testing.T) {
	if !slices.Contains(fengine.Types(), ArcRidge) {
		t.Fatalf("%q is not registered; types are %v", ArcRidge, fengine.Types())
	}
	info, ok := fengine.Info(ArcRidge)
	if !ok || info.Summary == "" || info.LookFor == "" || len(info.Params) == 0 {
		t.Fatalf("description is incomplete: %+v", info)
	}
	for _, spec := range info.Params {
		if spec.Doc == "" {
			t.Errorf("parameter %q has no doc", spec.Name)
		}
	}
}

func TestArcRidgeNeedsFronts(t *testing.T) {
	w := tinyWorld(t) // duration 0: no subduction-front snapshots
	env, composer := stack(t, w, ArcRidge, 6)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("no fronts gave ridge relief %v, want 0", z)
		}
	}
}

func TestArcRidgeFollowsOverridingSide(t *testing.T) {
	w := arcRidgeWorld(t)
	// Put the crest on the front so the front sample is well inside the band.
	env, composer := arcRidgeStack(t, w, 5, fengine.Params{
		"arc_offset_km": 0, "edge_taper_km": 0, "peak_height_km": 0,
		"segment_depth": 0, "variation": 0,
	})
	half := len(w.Positions) / 2
	r := composer.Evaluate(query(w.Positions[half]), env)
	if !(r.Z > 0) || len(r.Contributions) != 1 || !(r.Contributions[0].Influence > 0.99) {
		t.Fatalf("overriding front sample gave %+v, want a full rise", r)
	}
	if z := composer.Z(query(w.Positions[0]), env); z != 0 {
		t.Fatalf("downgoing sample gave %v, want 0", z)
	}
}

func TestArcRidgeSegmentsAlongStrike(t *testing.T) {
	w := arcRidgeWorld(t)
	base := fengine.Params{
		"arc_offset_km": 0, "arc_width_km": 5000, "max_distance_km": 20000,
		"edge_taper_km": 0, "peak_height_km": 0, "variation": 0,
		"segment_size_km": 12000,
	}
	_, continuous := arcRidgeFeature(t, w, 5, withParam(base, "segment_depth", 0))
	_, segmented := arcRidgeFeature(t, w, 5, withParam(base, "segment_depth", 1))
	lower := false
	for i := range continuous.ridge {
		if segmented.ridge[i] > continuous.ridge[i]+1e-12 {
			t.Fatalf("sample %d: segmented %v is above continuous %v", i, segmented.ridge[i], continuous.ridge[i])
		}
		if segmented.ridge[i] < continuous.ridge[i] {
			lower = true
		}
	}
	if !lower {
		t.Fatal("segmentation changed nothing")
	}

	// The same field varies the height without emptying the ridge.
	_, varied := arcRidgeFeature(t, w, 5, withParam(withParam(base, "segment_depth", 0), "variation", 1))
	differs := false
	for i := range continuous.ridge {
		if varied.ridge[i] != continuous.ridge[i] {
			differs = true
		}
	}
	if !differs {
		t.Fatal("height variation changed nothing")
	}
}

func TestArcRidgeIsDeterministic(t *testing.T) {
	w := arcRidgeWorld(t)
	env, first := arcRidgeStack(t, w, 7, nil)
	_, second := arcRidgeStack(t, w, 7, nil)
	for _, p := range w.Positions {
		q := query(p)
		if a, b := first.Z(q, env), second.Z(q, env); a != b {
			t.Fatalf("same seed rebuilt gave %v then %v at %v", a, b, p)
		}
	}
}

func TestArcRidgeBandLimit(t *testing.T) {
	w := arcRidgeWorld(t)
	env, composer := arcRidgeStack(t, w, 5, fengine.Params{
		"arc_offset_km": 0, "edge_taper_km": 0,
	})
	point := fengine.Point{P: w.Positions[len(w.Positions)/2]}
	fine := composer.Z(fengine.Query{Point: point}, env)
	if !(fine > 0) {
		t.Fatalf("finest detail gave %v, want a rise", fine)
	}
	// arc_width_km 90 declares a 180 km shortest wavelength, so 100 km
	// spacing drops the layer.
	if coarse := composer.Z(fengine.Query{Point: point, SpacingKm: 100}, env); coarse != 0 {
		t.Fatalf("coarse spacing gave %v, want 0", coarse)
	}
}

func TestArcRidgeBoundsContainEffect(t *testing.T) {
	w := arcRidgeWorld(t)
	env, feature := arcRidgeFeature(t, w, 5, nil)
	bounds := feature.Bounds()
	effect := false
	for _, p := range w.Positions {
		m := feature.Eval(query(p), env)
		if m.Influence == 0 && m.DZ == 0 {
			continue
		}
		effect = true
		if !bounds.Contains(p) {
			t.Fatalf("effect %+v at %v lies outside bounds %+v", m, p, bounds)
		}
	}
	if !effect {
		t.Fatal("no effect anywhere; the front sample should be inside the default band")
	}
	if !(feature.ScaleKm() > 0) {
		t.Fatalf("ScaleKm = %v, want a positive wavelength", feature.ScaleKm())
	}
}

func TestArcRidgePeaksAddHeight(t *testing.T) {
	w := arcRidgeWorld(t)
	base := fengine.Params{
		"arc_offset_km": 0, "arc_width_km": 5000, "max_distance_km": 20000,
		"edge_taper_km": 0, "segment_depth": 0, "variation": 0,
		"peak_size_km": 12000,
	}
	env, flat := arcRidgeFeature(t, w, 5, withParam(base, "peak_height_km", 0))
	_, peaked := arcRidgeFeature(t, w, 5, withParam(base, "peak_height_km", 2))
	greater := false
	for _, p := range w.Positions {
		q := query(p)
		a, b := flat.Eval(q, env).DZ, peaked.Eval(q, env).DZ
		if b < a {
			t.Fatalf("peaks lowered %v below %v at %v", b, a, p)
		}
		if b > a {
			greater = true
		}
	}
	if !greater {
		t.Fatal("the peak field added nothing")
	}
}
