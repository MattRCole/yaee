// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"reflect"
	"strings"
	"testing"

	"github.com/maloquacious/yaee/feature-engine"
)

// oreComposer builds the ore layer with the given params.
func oreComposer(t *testing.T, params fengine.Params) (*fengine.Env, *fengine.Composer) {
	t.Helper()
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	composer, err := fengine.Build(env, []fengine.Layer{{
		Type: OreSystem, Enabled: true, Weight: 1, Seed: 5, Params: params,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return env, composer
}

func TestOreSystemMetadata(t *testing.T) {
	info, ok := fengine.Info(OreSystem)
	if !ok {
		t.Fatal("ore_system is not described")
	}
	if len(info.Params) != 5+len(oreClasses) {
		t.Errorf("got %d params, want %d", len(info.Params), 5+len(oreClasses))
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

func TestOreSystemChangesNoSurface(t *testing.T) {
	w := tinyWorld(t)
	env, composer := stack(t, w, OreSystem, 5)
	for _, p := range w.Positions {
		if z := composer.Z(query(p), env); z != 0 {
			t.Fatalf("ore changed the surface at %v: %v", p, z)
		}
	}
}

func TestOreSystemDepthEnvelopes(t *testing.T) {
	env, composer := oreComposer(t, nil)
	p := env.World.Positions[0]

	names := func(depth float64) map[string]fengine.Record {
		out := make(map[string]fengine.Record)
		for _, record := range composer.Info(fengine.Query{Point: fengine.Point{P: p, Depth: depth}}, env).Infos {
			if record.Source == OreSystem {
				out[record.Class] = record
			}
		}
		return out
	}
	if deep := names(100); len(deep) != 0 {
		t.Errorf("100 km deep gave %d classes, want none", len(deep))
	}
	surface := names(0)
	if _, ok := surface["epithermal_vein"]; !ok {
		t.Errorf("the surface lacks epithermal_vein: %v", surface)
	}
	if _, ok := surface["porphyry"]; ok {
		t.Errorf("the surface has porphyry, which starts at 1 km")
	}
	mid := names(3)
	if _, ok := mid["porphyry"]; !ok {
		t.Errorf("3 km lacks porphyry: %v", mid)
	}
	if _, ok := mid["epithermal_vein"]; ok {
		t.Errorf("3 km has epithermal_vein, which ends at 2 km")
	}
}

func TestOreSystemRecordsAreHonest(t *testing.T) {
	env, composer := oreComposer(t, nil)
	for _, depth := range []float64{0, 3, 8} {
		for _, record := range composer.Info(fengine.Query{Point: fengine.Point{P: env.World.Positions[2], Depth: depth}}, env).Infos {
			if record.Source != OreSystem {
				continue
			}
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
			for _, evidence := range record.Evidence {
				if evidence == record.Class {
					t.Errorf("%s restates itself as evidence", record.Class)
				}
				if strings.HasPrefix(evidence, "parent=") {
					continue
				}
			}
		}
	}
}

func TestOreSystemDownstreamClasses(t *testing.T) {
	env, composer := oreComposer(t, nil)
	found := false
	for _, record := range composer.Info(fengine.Query{Point: fengine.Point{P: env.World.Positions[1]}}, env).Infos {
		if record.Class != "laterite" {
			continue
		}
		found = true
		joined := strings.Join(record.Evidence, " ")
		for _, want := range []string{"downstream", "needs_climate", "needs_erosion"} {
			if !strings.Contains(joined, want) {
				t.Errorf("laterite evidence %v lacks %s", record.Evidence, want)
			}
		}
	}
	if !found {
		t.Error("the surface has no laterite record")
	}
}

func TestOreSystemScaleKnob(t *testing.T) {
	env, composer := oreComposer(t, fengine.Params{"porphyry_scale": 0})
	for _, record := range composer.Info(fengine.Query{Point: fengine.Point{P: env.World.Positions[0], Depth: 3}}, env).Infos {
		if record.Class == "porphyry" && record.Value != 0 {
			t.Errorf("porphyry_scale 0 gave %v", record.Value)
		}
	}
}

func TestOreSystemIsDeterministic(t *testing.T) {
	env, composer := oreComposer(t, nil)
	q := fengine.Query{Point: fengine.Point{P: env.World.Positions[4], Depth: 2}}
	if first, second := composer.Info(q, env), composer.Info(q, env); !reflect.DeepEqual(first, second) {
		t.Errorf("two runs differ: %+v then %+v", first, second)
	}
}
