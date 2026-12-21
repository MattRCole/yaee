// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

func TestPlainWorldSource(t *testing.T) {
	data := plainDatafile(t)
	s, err := newServer(fengine.Artifact{World: data}, "eroded_elevation", 9, 64)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.tile(3, 1, 2, 4, "", "", 0); err != nil {
		t.Fatalf("tile from a plain world: %v", err)
	}

	rec := get(t, s.handleMeta, "/meta")
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if m["height_attribute"] != "eroded_elevation" {
		t.Errorf("height_attribute = %v, want eroded_elevation", m["height_attribute"])
	}
}

func TestErodedBaseComposesWithFeatures(t *testing.T) {
	artifact := fengine.Artifact{
		World: plainDatafile(t),
		Stack: []fengine.Layer{{Type: "ocean_ridge", Enabled: true, Weight: 1, Seed: 5}},
	}
	base, err := newServer(artifact, yaee.AttrElevation, 9, 64)
	if err != nil {
		t.Fatal(err)
	}
	eroded, err := newServer(artifact, "eroded_elevation", 9, 64)
	if err != nil {
		t.Fatal(err)
	}
	const z, x, y, n = 5, 17, 10, 4
	baseTile, err := base.tile(z, x, y, n, "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	erodedTile, err := eroded.tile(z, x, y, n, "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	// plainDatafile puts the eroded surface exactly 1 km above elevation, and
	// the feature stack is the same in both runs, so every vertex differs by 1.
	for i := 0; i < (n+1)*(n+1); i++ {
		at := tileHeader + 4*i
		b := math.Float32frombits(binary.LittleEndian.Uint32(baseTile[at:]))
		e := math.Float32frombits(binary.LittleEndian.Uint32(erodedTile[at:]))
		if diff := float64(e - b); math.Abs(diff-1) > 1e-4 {
			t.Fatalf("vertex %d: eroded height %v, base height %v, difference %v", i, e, b, diff)
		}
	}
}

func TestHeightAttributeMustBeUsable(t *testing.T) {
	data := plainDatafile(t)
	for _, name := range []string{"missing", "plate"} {
		if _, err := newServer(fengine.Artifact{World: data}, name, 9, 64); err == nil {
			t.Errorf("%q was accepted as a height attribute", name)
		}
	}
}
