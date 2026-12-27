// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"net/http"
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
	if _, err := s.tile(3, 1, 2, 4, "", "", 0, fieldRequest{}); err != nil {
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
	baseTile, err := base.tile(z, x, y, n, "", "", 0, fieldRequest{})
	if err != nil {
		t.Fatal(err)
	}
	erodedTile, err := eroded.tile(z, x, y, n, "", "", 0, fieldRequest{})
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

func TestFieldMask(t *testing.T) {
	s := testServer(t)
	const z, x, y, n = 3, 1, 2, 4
	data, err := s.tile(z, x, y, n, "", "", 0, fieldRequest{Name: "elevation"})
	if err != nil {
		t.Fatal(err)
	}
	count := (n + 1) * (n + 1)
	mask := data[tileHeader+4*count : tileHeader+5*count]
	nonzero := false
	for _, b := range mask {
		if b != 0 {
			nonzero = true
		}
	}
	if !nonzero {
		t.Error("the attribute mask is all zero")
	}

	rec := get(t, s.handleMask, "/mask/1/0/0?n=2&field=elevation")
	if rec.Code != http.StatusOK {
		t.Fatalf("mask status %d, body %q", rec.Code, rec.Body.String())
	}
}

func TestFieldParameterErrors(t *testing.T) {
	s := testServer(t)
	for _, tc := range []struct {
		target  string
		handler http.HandlerFunc
	}{
		{"/tile/1/0/0?n=2&field=elevation&layer=ocean_ridge", s.handleTile},
		{"/tile/1/0/0?n=2&field=nope", s.handleTile},
		{"/tile/1/0/0?n=2&field=elevation&scale=wrong", s.handleTile},
		{"/mask/1/0/0?n=2", s.handleMask},
	} {
		rec := get(t, tc.handler, tc.target)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", tc.target, rec.Code)
		}
	}
}

func TestComponentParameter(t *testing.T) {
	s := monthlyServer(t)
	for _, tc := range []struct {
		target  string
		handler http.HandlerFunc
		want    int
	}{
		// Valid component selections.
		{"/tile/1/0/0?n=2&field=elevation&component=0", s.handleTile, http.StatusOK},
		{"/mask/1/0/0?n=2&field=elevation&component=0", s.handleMask, http.StatusOK},
		{"/tile/1/0/0?n=2&field=tas_monthly&component=0", s.handleTile, http.StatusOK},
		{"/tile/1/0/0?n=2&field=tas_monthly&component=11", s.handleTile, http.StatusOK},
		{"/mask/1/0/0?n=2&field=tas_monthly&component=11", s.handleMask, http.StatusOK},
		// Malformed, out of range, or misplaced components.
		{"/tile/1/0/0?n=2&field=tas_monthly&component=12", s.handleTile, http.StatusBadRequest},
		{"/tile/1/0/0?n=2&field=tas_monthly&component=-1", s.handleTile, http.StatusBadRequest},
		{"/tile/1/0/0?n=2&field=tas_monthly&component=x", s.handleTile, http.StatusBadRequest},
		{"/tile/1/0/0?n=2&field=tas_monthly&component=", s.handleTile, http.StatusBadRequest},
		{"/tile/1/0/0?n=2&field=tas_monthly&component=0&component=1", s.handleTile, http.StatusBadRequest},
		{"/tile/1/0/0?n=2&component=0", s.handleTile, http.StatusBadRequest},
		{"/tile/1/0/0?n=2&layer=ocean_ridge&component=0", s.handleTile, http.StatusBadRequest},
		{"/tile/1/0/0?n=2&field=elevation&component=1", s.handleTile, http.StatusBadRequest},
		{"/mask/1/0/0?n=2&field=tas_monthly&component=12", s.handleMask, http.StatusBadRequest},
		{"/mask/1/0/0?n=2&field=tas_monthly&component=-1", s.handleMask, http.StatusBadRequest},
		{"/mask/1/0/0?n=2&field=tas_monthly&component=x", s.handleMask, http.StatusBadRequest},
		{"/mask/1/0/0?n=2&field=tas_monthly&component=", s.handleMask, http.StatusBadRequest},
		{"/mask/1/0/0?n=2&field=tas_monthly&component=0&component=1", s.handleMask, http.StatusBadRequest},
		{"/mask/1/0/0?n=2&component=0", s.handleMask, http.StatusBadRequest},
		{"/mask/1/0/0?n=2&layer=ocean_ridge&component=0", s.handleMask, http.StatusBadRequest},
		{"/mask/1/0/0?n=2&field=elevation&component=1", s.handleMask, http.StatusBadRequest},
	} {
		rec := get(t, tc.handler, tc.target)
		if rec.Code != tc.want {
			t.Errorf("%s: status %d, want %d (%q)", tc.target, rec.Code, tc.want, rec.Body.String())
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
