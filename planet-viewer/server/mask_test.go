// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"net/http"
	"testing"
)

func TestMaskEndpoint(t *testing.T) {
	s := oreServer(t)
	const n = 8
	rec := get(t, s.handleMask, "/mask/1/0/0?n=8&layer=ore_system&class=all")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	data := rec.Body.Bytes()
	if string(data[:4]) != maskMagic {
		t.Fatalf("magic %q, want %q", data[:4], maskMagic)
	}
	if version := binary.LittleEndian.Uint16(data[4:]); version != maskVersion {
		t.Errorf("version %d, want %d", version, maskVersion)
	}
	z := binary.LittleEndian.Uint16(data[6:])
	x := binary.LittleEndian.Uint32(data[8:])
	y := binary.LittleEndian.Uint32(data[12:])
	cells := binary.LittleEndian.Uint32(data[16:])
	if z != 1 || x != 0 || y != 0 || cells != n {
		t.Errorf("header = z%d x%d y%d n%d", z, x, y, cells)
	}
	box := boxOf(1, 0, 0)
	if lat0 := float64(math.Float32frombits(binary.LittleEndian.Uint32(data[20:]))); math.Abs(lat0-box.lat0) > 1e-4 {
		t.Errorf("lat0 = %v, want %v", lat0, box.lat0)
	}
	count := (n + 1) * (n + 1)
	if len(data) != maskHeader+count {
		t.Fatalf("body is %d bytes, want %d", len(data), maskHeader+count)
	}
	nonzero := 0
	for _, value := range data[maskHeader:] {
		if value != 0 {
			nonzero++
		}
	}
	if nonzero == 0 {
		t.Fatal("the mask is all zero")
	}
}

func TestMaskMatchesTileMask(t *testing.T) {
	s := oreServer(t)
	const n = 4
	rec := get(t, s.handleMask, "/mask/1/0/0?n=4&layer=ore_system&class=porphyry&depth=3")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	mask := rec.Body.Bytes()[maskHeader:]
	tile, err := s.tile(1, 0, 0, n, "ore_system", "porphyry", 3, fieldRequest{})
	if err != nil {
		t.Fatal(err)
	}
	count := (n + 1) * (n + 1)
	tileMask := tile[tileHeader+4*count : tileHeader+5*count]
	if !bytes.Equal(mask, tileMask) {
		t.Error("the mask-only bytes differ from the tile's mask block")
	}
}

func TestMaskErrors(t *testing.T) {
	s := oreServer(t)
	for _, tc := range []struct {
		target string
		want   int
	}{
		{"/mask/1/0/0", http.StatusBadRequest}, // no layer
		{"/mask/1/0/0?layer=no_such", http.StatusBadRequest},
		{"/mask/1/0/0?layer=ore_system&class=no_such", http.StatusBadRequest},
		{"/mask/1/0/0?n=0&layer=ore_system", http.StatusBadRequest},
		{"/mask/10/0/0?layer=ore_system", http.StatusNotFound}, // past level 9
		{"/mask/1/4/0?layer=ore_system", http.StatusNotFound},  // x past the level's grid
		{"/mask/bad/0/0?layer=ore_system", http.StatusBadRequest},
	} {
		if rec := get(t, s.handleMask, tc.target); rec.Code != tc.want {
			t.Errorf("%s: status %d, want %d", tc.target, rec.Code, tc.want)
		}
	}
}
