// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"slices"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// TestFissureVolcanismDescribed checks the registration and the review
// metadata: every parameter has a default inside its range and a unit-bearing
// doc.
func TestFissureVolcanismDescribed(t *testing.T) {
	if !slices.Contains(fengine.Types(), FissureVolcanism) {
		t.Fatalf("%q is not registered; types are %v", FissureVolcanism, fengine.Types())
	}
	info, ok := fengine.Info(FissureVolcanism)
	if !ok {
		t.Fatalf("%q has no FeatureInfo", FissureVolcanism)
	}
	if info.Summary == "" || info.LookFor == "" || info.Term == "" {
		t.Fatalf("incomplete FeatureInfo: %+v", info)
	}
	if len(info.Params) == 0 {
		t.Fatal("no ParamSpecs")
	}
	for _, spec := range info.Params {
		if spec.Name == "" || spec.Doc == "" {
			t.Errorf("parameter %q has no name or doc", spec.Name)
		}
		if spec.Default < spec.Min || spec.Default > spec.Max {
			t.Errorf("parameter %q: default %v is outside [%v, %v]", spec.Name, spec.Default, spec.Min, spec.Max)
		}
	}
}

// TestFissureBump checks the compact rampart profile: a unit peak at the
// crest, symmetric, and exactly zero with zero slope at the edge.
func TestFissureBump(t *testing.T) {
	if got := fissureBump(0); got != 1 {
		t.Fatalf("fissureBump(0) = %v, want 1", got)
	}
	for _, x := range []float64{-2, -1, -0.5, 0.5, 1, 2} {
		if fissureBump(x) != fissureBump(-x) {
			t.Errorf("fissureBump(%v) is not symmetric", x)
		}
	}
	for _, x := range []float64{-1, 1, 1.5, -3} {
		if got := fissureBump(x); got != 0 {
			t.Errorf("fissureBump(%v) = %v, want exactly 0", x, got)
		}
	}
	// Zero slope at the edge: the value one part in a million inside is
	// already far below one part in a million of the peak.
	if got := fissureBump(1 - 1e-6); got > 1e-11 {
		t.Errorf("fissureBump just inside the edge = %v, want ~0", got)
	}
	for x := 0.0; x < 0.9; x += 0.1 {
		if fissureBump(x+0.1) > fissureBump(x) {
			t.Errorf("fissureBump is not decreasing at %v", x)
		}
	}
}

// TestFissureVolcanismNeedsDivergence checks the zero mask: with no plate
// motion nothing separates, so the layer returns a zero modifier everywhere.
func TestFissureVolcanismNeedsDivergence(t *testing.T) {
	w := tinyWorld(t)
	for i := range w.PlateMotions {
		w.PlateMotions[i].AngularSpeed = 0
	}
	env, composer := stack(t, w, FissureVolcanism, 4)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("motionless plates gave fissure volcanism %v, want 0", z)
		}
	}
}

// TestFissureVolcanismAlongDivergentBoundary checks the positive case: a
// divergent boundary raises a low, non-negative field deterministically, and
// zero heights change nothing.
func TestFissureVolcanismAlongDivergentBoundary(t *testing.T) {
	w := tinyWorld(t)
	w.PlateMotions[0] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}}
	w.PlateMotions[1] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}
	env, composer := stack(t, w, FissureVolcanism, 4)

	// The ramparts and the swell together are at most 0.35 km before noise,
	// and the noise adds at most 30%: a fissure field, not a mountain range.
	const highest = (0.25 + 0.1) * 1.3
	raised := 0
	for _, p := range w.Positions {
		z := composer.Z(query(p), env)
		if z < 0 {
			t.Fatalf("divergent boundary gave a negative height %v", z)
		}
		if z > highest+1e-9 {
			t.Fatalf("divergent boundary gave %v km, above the %v km profile", z, highest)
		}
		if z > 0 {
			raised++
		}
	}
	if raised == 0 {
		t.Fatal("a divergent boundary raised nothing")
	}

	// Same seed and parameters give the same profile, sample by sample.
	_, again := stack(t, w, FissureVolcanism, 4)
	for _, p := range w.Positions {
		if a, b := composer.Z(query(p), env), again.Z(query(p), env); a != b {
			t.Fatalf("same stack rebuilt gave %v then %v", a, b)
		}
	}
	// A different seed changes the along-strike segmentation.
	_, other := stack(t, w, FissureVolcanism, 5)
	differed := false
	for _, p := range w.Positions {
		if composer.Z(query(p), env) != other.Z(query(p), env) {
			differed = true
			break
		}
	}
	if !differed {
		t.Fatal("seed 5 gave the same field as seed 4")
	}

	// With both heights at zero the mask may still select, but nothing rises.
	zero, err := fengine.Build(env, []fengine.Layer{{
		Type: FissureVolcanism, Enabled: true, Weight: 1, Seed: 4,
		Params: fengine.Params{"ridge_height_km": 0, "rise_height_km": 0},
	}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range w.Positions {
		if z := zero.Z(query(p), env); z != 0 {
			t.Fatalf("zeroed fissure volcanism gave %v, want 0", z)
		}
	}
}

// TestFissureVolcanismSegmentsAlongStrike checks that the segmentation breaks
// the field up: removing it entirely raises more than leaving the default gaps.
func TestFissureVolcanismSegmentsAlongStrike(t *testing.T) {
	w := tinyWorld(t)
	w.PlateMotions[0] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}}
	w.PlateMotions[1] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	sum := func(params fengine.Params) float64 {
		feature, err := newFissureVolcanism(env, 4, params)
		if err != nil {
			t.Fatal(err)
		}
		total := 0.0
		for _, p := range w.Positions {
			total += feature.Eval(query(p), env).DZ
		}
		return total
	}
	continuous := sum(fengine.Params{"segment_depth": 0})
	gapped := sum(fengine.Params{"segment_depth": 1})
	if !(continuous > gapped) {
		t.Fatalf("segmentation did not break the field: continuous %v, gapped %v", continuous, gapped)
	}
}

// TestFissureVolcanismSpeedStrength checks that the opening speed sets the
// strength: the same boundary with a huge full speed is far weaker.
func TestFissureVolcanismSpeedStrength(t *testing.T) {
	w := tinyWorld(t)
	w.PlateMotions[0] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}}
	w.PlateMotions[1] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	sum := func(params fengine.Params) float64 {
		feature, err := newFissureVolcanism(env, 4, params)
		if err != nil {
			t.Fatal(err)
		}
		total := 0.0
		for _, p := range w.Positions {
			total += feature.Eval(query(p), env).DZ
		}
		return total
	}
	full := sum(fengine.Params{})
	weak := sum(fengine.Params{"full_speed_km_per_my": 100000})
	if !(full > 10*weak) {
		t.Fatalf("speed weighting did not weaken the field: full %v, weak %v", full, weak)
	}
}

// TestFissureVolcanismBandLimit checks the declared band limit: the composer
// keeps the layer at a fine spacing and drops it at a coarse one.
func TestFissureVolcanismBandLimit(t *testing.T) {
	w := tinyWorld(t)
	w.PlateMotions[0] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}}
	w.PlateMotions[1] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}
	env, composer := stack(t, w, FissureVolcanism, 4)
	p := w.Positions[2]
	fine := composer.Z(spacedQuery(p, 30), env)   // 2×30 < ScaleKm
	coarse := composer.Z(spacedQuery(p, 40), env) // 2×40 > ScaleKm
	if !(fine > 0) {
		t.Fatalf("fine spacing gave %v, want the layer", fine)
	}
	if coarse != 0 {
		t.Fatalf("coarse spacing gave %v, want the layer dropped", coarse)
	}
}

// TestFissureVolcanismBoundsContainEffect checks that every non-zero modifier
// lies inside the declared bounds and that the band limit is positive.
func TestFissureVolcanismBoundsContainEffect(t *testing.T) {
	w := tinyWorld(t)
	w.PlateMotions[0] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}}
	w.PlateMotions[1] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newFissureVolcanism(env, 4, fengine.Params{})
	if err != nil {
		t.Fatal(err)
	}
	if !(feature.ScaleKm() > 0) {
		t.Fatalf("ScaleKm = %v, want a positive wavelength", feature.ScaleKm())
	}
	bounds := feature.Bounds()
	for _, p := range w.Positions {
		m := feature.Eval(query(p), env)
		if m.DZ == 0 && m.Influence == 0 {
			continue
		}
		if !bounds.Contains(p) {
			t.Fatalf("effect %+v at %v lies outside the bounds %+v", m, p, bounds)
		}
		if m.Influence < 0 || m.Influence > 1 {
			t.Fatalf("influence %v is outside [0, 1]", m.Influence)
		}
	}
}
