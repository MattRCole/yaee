// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"reflect"
	"strings"
	"testing"

	"github.com/maloquacious/yaee/feature-engine"
)

// caveComposer builds the cave layer with the given params.
func caveComposer(t *testing.T, params fengine.Params) (*fengine.Env, *fengine.Composer) {
	t.Helper()
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: CaveSystem, Enabled: true, Weight: 1, Seed: 5, Params: params,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return env, composer
}

func TestCaveSystemMetadata(t *testing.T) {
	info, ok := fengine.Info(CaveSystem)
	if !ok {
		t.Fatal("cave_system is not described")
	}
	if len(info.Params) != 5+len(caveClasses) {
		t.Errorf("got %d params, want %d", len(info.Params), 5+len(caveClasses))
	}
	seen := make(map[string]bool)
	for _, spec := range info.Params {
		if seen[spec.Name] {
			t.Errorf("duplicate param %q", spec.Name)
		}
		seen[spec.Name] = true
		if spec.Doc == "" || spec.Min > spec.Default || spec.Default > spec.Max {
			t.Errorf("param %+v is not sane", spec)
		}
	}
}

func TestCaveSystemChangesNoSurface(t *testing.T) {
	w := tinyWorld(t)
	env, composer := stack(t, w, CaveSystem, 5)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("caves changed the surface at %v: %v", p, z)
		}
	}
}

func TestCaveSystemDepthFades(t *testing.T) {
	env, composer := caveComposer(t, nil)
	p := env.World.Positions[0]
	deep := composer.Info(fengine.Query{Point: fengine.Point{P: p, Depth: 50}}, env)
	for _, record := range deep.Infos {
		if record.Source == CaveSystem {
			t.Fatalf("50 km deep reported %s, past every envelope", record.Class)
		}
	}
}

func TestCaveSystemRecordsAreHonest(t *testing.T) {
	env, composer := caveComposer(t, nil)
	seen := 0
	for _, depth := range []float64{0, 1, 3} {
		for _, record := range composer.Info(fengine.Query{Point: fengine.Point{P: env.World.Positions[2], Depth: depth}}, env).Infos {
			if record.Source != CaveSystem {
				continue
			}
			seen++
			if record.Kind != fengine.Potential {
				t.Errorf("%s is not a potential", record.Class)
			}
			if record.Value < 0 || record.Value > 1 {
				t.Errorf("%s value %v is outside 0..1", record.Class, record.Value)
			}
			if record.DepthKm != depth {
				t.Errorf("%s depth %v, want %v", record.Class, record.DepthKm, depth)
			}
			if len(record.Evidence) == 0 {
				t.Errorf("%s has no evidence", record.Class)
			}
			joined := strings.Join(record.Evidence, " ")
			if !strings.Contains(joined, "needs_erosion") {
				t.Errorf("%s evidence %v does not say what downstream still needs", record.Class, record.Evidence)
			}
			for _, evidence := range record.Evidence {
				if evidence == record.Class {
					t.Errorf("%s restates itself as evidence", record.Class)
				}
			}
		}
	}
	if seen == 0 {
		t.Error("no cave records at any depth")
	}
}

func TestCaveSystemScaleKnob(t *testing.T) {
	env, composer := caveComposer(t, fengine.Params{"karst_scale": 0})
	for _, depth := range []float64{0, 0.5} {
		for _, record := range composer.Info(fengine.Query{Point: fengine.Point{P: env.World.Positions[0], Depth: depth}}, env).Infos {
			if record.Source == CaveSystem && record.Class == "karst" && record.Value != 0 {
				t.Errorf("karst_scale 0 gave %v", record.Value)
			}
		}
	}
}

func TestCaveSystemIsDeterministic(t *testing.T) {
	env, composer := caveComposer(t, nil)
	q := fengine.Query{Point: fengine.Point{P: env.World.Positions[4], Depth: 1}}
	if first, second := composer.Info(q, env), composer.Info(q, env); !reflect.DeepEqual(first, second) {
		t.Errorf("two runs differ: %+v then %+v", first, second)
	}
}

func TestDepthEnvelopeTapers(t *testing.T) {
	if got := depthEnvelope(0, 0, 2); got != 1 {
		t.Errorf("at the surface = %v, want 1", got)
	}
	if got := depthEnvelope(2, 0, 2); got != 0 {
		t.Errorf("at the top edge = %v, want 0", got)
	}
	if got := depthEnvelope(3, 0, 2); got != 0 {
		t.Errorf("past the band = %v, want 0", got)
	}
	if got := depthEnvelope(0.5, 0.2, 2); !(got > 0 && got < 1) {
		t.Errorf("inside the band = %v, want a taper between 0 and 1", got)
	}
}
