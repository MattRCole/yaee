// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"testing"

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

func TestHeightAttributeMustBeUsable(t *testing.T) {
	data := plainDatafile(t)
	for _, name := range []string{"missing", "plate"} {
		if _, err := newServer(fengine.Artifact{World: data}, name, 9, 64); err == nil {
			t.Errorf("%q was accepted as a height attribute", name)
		}
	}
}
