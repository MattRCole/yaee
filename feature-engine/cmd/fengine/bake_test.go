// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

func bakeTestWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 500
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestBakeWorld(t *testing.T) {
	w := bakeTestWorld(t)
	base := w.Attribute(yaee.AttrElevation).Float64s

	got, err := bakeWorld(w, nil, yaee.AttrElevation)
	if err != nil {
		t.Fatal(err)
	}
	for i := range got {
		if got[i] != base[i] {
			t.Fatalf("an empty stack changed sample %d: %v, want %v", i, got[i], base[i])
		}
	}

	// The ridge layer acts on young oceanic crust.
	for i := range w.Attribute(yaee.AttrCrustType).Uint8s {
		w.Attribute(yaee.AttrCrustType).Uint8s[i] = yaee.CrustOceanic
		w.Attribute(yaee.AttrOceanicAge).Float64s[i] = 0
	}
	got, err = bakeWorld(w, []fengine.Layer{
		{Type: "ocean_ridge", Enabled: true, Weight: 1, Seed: 5},
	}, yaee.AttrElevation)
	if err != nil {
		t.Fatal(err)
	}
	changed := false
	for i := range got {
		if got[i] != base[i] {
			changed = true
		}
	}
	if !changed {
		t.Error("the ocean-ridge layer changed no sample")
	}

	if _, err := bakeWorld(w, nil, "missing"); err == nil {
		t.Error("a missing base attribute was accepted")
	}
}
