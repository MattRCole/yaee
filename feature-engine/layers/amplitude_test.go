// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"testing"

	"github.com/maloquacious/yaee/feature-engine"
)

// TestEveryLayerDeclaresAmplitude: a layer without an amplitude declaration
// cannot be scaled from the stack, and setting amplitude_km on it is an error.
// Every registered type must declare one.
func TestEveryLayerDeclaresAmplitude(t *testing.T) {
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range fengine.Types() {
		composer, err := fengine.Build(env, []fengine.Layer{{Type: name, Enabled: true, Weight: 1, Seed: 5}})
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		entries := composer.Entries()
		if len(entries) != 1 {
			t.Errorf("%s built %d entries", name, len(entries))
			continue
		}
		if _, ok := entries[0].Feature.(fengine.AmplitudeFeature); !ok {
			t.Errorf("%s does not declare its amplitude", name)
		}
	}
}

// TestAmplitudeScalesTheLayer: an amplitude_km on the stack entry doubles the
// output of a layer that declares one, without changing its shape.
func TestAmplitudeScalesTheLayer(t *testing.T) {
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := fengine.Build(env, []fengine.Layer{{Type: BroadUplift, Enabled: true, Weight: 1, Seed: 9}})
	if err != nil {
		t.Fatal(err)
	}
	entry := plain.Entries()[0]
	natural := entry.Feature.(fengine.AmplitudeFeature).AmplitudeKm()
	if !(natural > 0) {
		t.Fatalf("broad_uplift amplitude = %v", natural)
	}
	doubled, err := fengine.Build(env, []fengine.Layer{{Type: BroadUplift, Enabled: true, Weight: 1, Seed: 9, AmplitudeKm: 2 * natural}})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range w.Positions {
		a, b := plain.Z(query(p), env), doubled.Z(query(p), env)
		if a == 0 {
			continue
		}
		if ratio := b / a; ratio < 1.999 || ratio > 2.001 {
			t.Fatalf("at %v: %v became %v, ratio %v, want 2", p, a, b, ratio)
		}
		return
	}
	t.Fatal("broad_uplift had no effect anywhere to compare")
}
