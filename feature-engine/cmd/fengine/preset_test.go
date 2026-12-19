// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// tinyWorld generates the smallest world the stack code needs: a seed for the
// default stack and an environment for Build.
func tinyWorld(t *testing.T) *yaee.World {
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
	return w
}

func TestPresetFlagRoundTrip(t *testing.T) {
	w := tinyWorld(t)
	path := filepath.Join(t.TempDir(), "preset.json")
	want := preset{
		Name:        "round trip",
		Description: "a tuned stack",
		Layers: []fengine.Layer{
			{Type: "broad_uplift", Enabled: true, Weight: 1, Seed: 3, Params: fengine.Params{"amplitude_km": 1.5}},
			{Type: "ocean_ridge", Enabled: true, Weight: 0.5, Mode: "attenuate", Seed: 9},
		},
	}
	if err := writePreset(path, want); err != nil {
		t.Fatal(err)
	}
	gotPreset, err := readPreset(path)
	if err != nil {
		t.Fatal(err)
	}
	if gotPreset.Name != want.Name || gotPreset.Description != want.Description {
		t.Errorf("metadata = %q, %q; want %q, %q",
			gotPreset.Name, gotPreset.Description, want.Name, want.Description)
	}
	if !reflect.DeepEqual(gotPreset.Layers, want.Layers) {
		t.Errorf("layers changed by the round trip:\n got %+v\nwant %+v", gotPreset.Layers, want.Layers)
	}

	// The same file read through the flags, with the overrides applied.
	s := stackFlags{
		preset:  path,
		params:  multiFlag{"broad_uplift.amplitude_km=2.5"},
		weights: multiFlag{"ocean_ridge=2"},
		disable: multiFlag{"broad_uplift"},
	}
	got, err := s.layers(w)
	if err != nil {
		t.Fatal(err)
	}
	wantLayers := []fengine.Layer{
		{Type: "broad_uplift", Enabled: false, Weight: 1, Seed: 3, Params: fengine.Params{"amplitude_km": 2.5}},
		{Type: "ocean_ridge", Enabled: true, Weight: 2, Mode: "attenuate", Seed: 9},
	}
	if !reflect.DeepEqual(got, wantLayers) {
		t.Errorf("flags gave:\n got %+v\nwant %+v", got, wantLayers)
	}
}

func TestStackAndPresetConflict(t *testing.T) {
	s := stackFlags{path: "stack.json", preset: "preset.json"}
	if _, err := s.read(); err == nil {
		t.Fatal("-stack and -preset were accepted together")
	}
}

func TestMalformedPreset(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"not_json":   "not a preset",
		"bad_layers": `{"name": "x", "description": "", "layers": "nope"}`,
		"bad_layer":  `{"name": "x", "layers": [{"type": 1}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name+".json")
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := readPreset(path); err == nil {
				t.Errorf("readPreset accepted %q", body)
			}
			s := stackFlags{preset: path}
			if _, err := s.read(); err == nil {
				t.Errorf("the flags accepted %q", body)
			}
		})
	}
}

func TestPresetUnknownLayerType(t *testing.T) {
	w := tinyWorld(t)
	path := filepath.Join(t.TempDir(), "preset.json")
	p := preset{
		Name:   "unknown",
		Layers: []fengine.Layer{{Type: "no_such_type", Enabled: true, Weight: 1}},
	}
	if err := writePreset(path, p); err != nil {
		t.Fatal(err)
	}
	s := stackFlags{preset: path}
	layers, err := s.layers(w)
	if err != nil {
		t.Fatalf("reading the preset failed: %v", err)
	}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fengine.Build(env, layers); err == nil {
		t.Fatal("Build accepted a preset layer of an unknown type")
	}
}

func TestPresetEmptyLayers(t *testing.T) {
	w := tinyWorld(t)
	path := filepath.Join(t.TempDir(), "preset.json")
	if err := writePreset(path, preset{Name: "empty"}); err != nil {
		t.Fatal(err)
	}
	layers, err := (&stackFlags{preset: path}).layers(w)
	if err != nil {
		t.Fatal(err)
	}
	if len(layers) != 0 {
		t.Errorf("an empty preset gave %d layers; want the empty stack, not the default", len(layers))
	}
}
