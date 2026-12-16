// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"slices"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// tinyWorld generates the smallest usable world and gives every sample the
// same last orogeny and orogeny age.
func tinyWorld(t *testing.T, kind uint8, age float64) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 10000
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	orogeny := w.Attribute(yaee.AttrOrogenyType)
	if orogeny == nil {
		t.Fatal("generated world has no orogeny type")
	}
	for i := range orogeny.Uint8s {
		orogeny.Uint8s[i] = kind
	}
	if orogenyAge := w.Attribute(yaee.AttrOrogenyAge); orogenyAge != nil {
		for i := range orogenyAge.Float64s {
			orogenyAge.Float64s[i] = age
		}
	}
	return w
}

func stack(t *testing.T, w *yaee.World, seed uint64) (*fengine.Env, *fengine.Composer) {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	composer, err := fengine.Build(w, []fengine.Layer{{
		Type: AndeanBelt, Enabled: true, Weight: 1, Seed: seed,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return env, composer
}

func TestAndeanBeltIsRegistered(t *testing.T) {
	if !slices.Contains(fengine.Types(), AndeanBelt) {
		t.Fatalf("%q is not registered; types are %v", AndeanBelt, fengine.Types())
	}
}

func TestAndeanBeltMaskAndDeterminism(t *testing.T) {
	w := tinyWorld(t, yaee.OrogenyAndean, 0)
	env, composer := stack(t, w, 11)
	p := fengine.Point{P: w.Positions[0]}

	r := composer.Evaluate(p, env)
	if len(r.Contributions) != 1 || r.Contributions[0].Influence < 0.99 || !(r.Z > 0) {
		t.Fatalf("fresh Andean belt gave %+v, want influence 1 and a rise", r)
	}
	if again := composer.Z(p, env); again != r.Z {
		t.Fatalf("same query gave %v then %v", r.Z, again)
	}
	_, rebuilt := stack(t, w, 11)
	if got := rebuilt.Z(p, env); got != r.Z {
		t.Fatalf("same seed rebuilt gave %v, want %v", got, r.Z)
	}
}

func TestAndeanBeltZeroMaskGivesZero(t *testing.T) {
	w := tinyWorld(t, yaee.OrogenyNone, 0)
	env, composer := stack(t, w, 11)
	if z := composer.Z(fengine.Point{P: w.Positions[0]}, env); z != 0 {
		t.Fatalf("non-Andean crust gave %v, want 0", z)
	}
}

func TestAndeanBeltFadesWithAge(t *testing.T) {
	fresh := tinyWorld(t, yaee.OrogenyAndean, 0)
	old := tinyWorld(t, yaee.OrogenyAndean, 200)
	freshEnv, freshComposer := stack(t, fresh, 3)
	oldEnv, oldComposer := stack(t, old, 3)
	freshZ := freshComposer.Z(fengine.Point{P: fresh.Positions[0]}, freshEnv)
	oldZ := oldComposer.Z(fengine.Point{P: old.Positions[0]}, oldEnv)
	if !(freshZ > oldZ) {
		t.Fatalf("fresh belt %v is not above the 200 My old belt %v", freshZ, oldZ)
	}
}
