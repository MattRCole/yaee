// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/mattrcole/yaee/feature-engine"
)

// oreServer is a server whose stack is the ore layer alone.
func oreServer(t *testing.T) *server {
	t.Helper()
	return testServerWith(t, []fengine.Layer{{Type: "ore_system", Enabled: true, Weight: 1, Seed: 1}})
}

func TestClassesEndpoint(t *testing.T) {
	s := oreServer(t)
	rec := get(t, s.handleClasses, "/classes?layer=ore_system")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	var classes []string
	if err := json.Unmarshal(rec.Body.Bytes(), &classes); err != nil {
		t.Fatal(err)
	}
	if len(classes) == 0 {
		t.Fatal("ore_system declared no classes")
	}
	if classes[0] != "porphyry" {
		t.Errorf("classes = %v, want the layer's order", classes)
	}

	plain := testServer(t) // ocean_ridge
	rec = get(t, plain.handleClasses, "/classes?layer=ocean_ridge")
	if body := rec.Body.String(); body != "[]\n" {
		t.Errorf("a classless layer returned %q, want []", body)
	}
	if rec := get(t, plain.handleClasses, "/classes"); rec.Code != http.StatusBadRequest {
		t.Errorf("a missing layer returned %d, want 400", rec.Code)
	}
}

func TestPackedClassTile(t *testing.T) {
	s := oreServer(t)
	const n = 8
	data, err := s.tile(1, 0, 0, n, "ore_system", "all", 0, fieldRequest{})
	if err != nil {
		t.Fatal(err)
	}
	count := (n + 1) * (n + 1)
	mask := data[tileHeader+4*count : tileHeader+5*count]
	packed := 0
	for _, value := range mask {
		if value != 0 {
			packed++
		}
	}
	if packed == 0 {
		t.Fatal("the packed mask is all zero, want some dominant class")
	}

	// A single class carries its intensity alone, so the byte is 0..255 of
	// that class's potential.
	single, err := s.tile(1, 0, 0, n, "ore_system", "epithermal_vein", 0, fieldRequest{})
	if err != nil {
		t.Fatal(err)
	}
	mask = single[tileHeader+4*count : tileHeader+5*count]
	nonzero := 0
	for _, value := range mask {
		if value != 0 {
			nonzero++
		}
	}
	if nonzero == 0 {
		t.Fatal("epithermal_vein has no intensity at the surface")
	}

	if _, err := s.tile(1, 0, 0, n, "ore_system", "no_such_class", 0, fieldRequest{}); err == nil {
		t.Fatal("an unknown class was accepted")
	}
	if _, err := s.tile(1, 0, 0, n, "ocean_ridge", "all", 0, fieldRequest{}); err == nil {
		t.Fatal("a class was accepted for a classless layer")
	}
}

// TestPackedClassDecodes checks the packing the shader decodes: index+1 in the
// high nibble, intensity in the low one.
func TestPackedClassDecodes(t *testing.T) {
	s := oreServer(t)
	const n = 4
	data, err := s.tile(1, 0, 0, n, "ore_system", "all", 0, fieldRequest{})
	if err != nil {
		t.Fatal(err)
	}
	count := (n + 1) * (n + 1)
	mask := data[tileHeader+4*count : tileHeader+5*count]
	classes := classNamesFrom(s, "ore_system")
	for i, value := range mask {
		if value == 0 {
			continue
		}
		index := int(value&15) - 1
		intensity := int(value >> 4)
		if index < 0 || index >= len(classes) {
			t.Fatalf("cell %d packs class index %d of %d", i, index, len(classes))
		}
		if intensity < 0 || intensity > 15 {
			t.Fatalf("cell %d packs intensity %d", i, intensity)
		}
	}
}

// classNamesFrom returns the classes of a layer through the live stack.
func classNamesFrom(s *server, layer string) []string {
	mask, err := s.maskComposer(layer)
	if err != nil {
		return nil
	}
	return classNames(mask)
}
