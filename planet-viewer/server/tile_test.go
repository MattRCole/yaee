// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/feature-engine/layers"
)

// testServer packs a small generated world with one ocean-ridge layer and
// builds the server from the artifact, as the command does. Every sample is
// made young oceanic crust, so the ridge layer applies at every point and a
// tile's heights carry a non-zero modifier.
func testServer(t *testing.T) *server {
	t.Helper()
	return testServerWith(t, []fengine.Layer{{Type: "ocean_ridge", Enabled: true, Weight: 1, Seed: 5}})
}

// testWorld builds a small generated world, with every sample made young
// oceanic crust, so a ridge layer applies everywhere.
func testWorld(t *testing.T) *yaee.World {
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
	crust := w.Attribute(yaee.AttrCrustType)
	age := w.Attribute(yaee.AttrOceanicAge)
	if crust == nil || age == nil {
		t.Fatal("generated world lacks crust type or oceanic age")
	}
	for i := range crust.Uint8s {
		crust.Uint8s[i] = yaee.CrustOceanic
		age.Float64s[i] = 0
	}
	// The datafile checks that each sample's crust type agrees with its crust
	// domain, so flatten the history to one young oceanic domain too.
	if h := w.CrustDomainHistory; h != nil {
		h.Domains = []yaee.CrustDomain{{
			ID: 0, CrustType: yaee.CrustOceanic, Origin: yaee.CrustDomainOriginInitial,
			CreationResample: yaee.CrustDomainInitialResample,
		}}
		h.Events = nil
		h.ResamplingCount = 0
		for i := range h.FinalSampleIDs {
			h.FinalSampleIDs[i] = 0
		}
	}
	return w
}

// testServerWith is testServer with a chosen layer stack.
func testServerWith(t *testing.T, layers []fengine.Layer) *server {
	t.Helper()
	var datafile bytes.Buffer
	if err := yaee.Write(&datafile, testWorld(t)); err != nil {
		t.Fatal(err)
	}
	artifact := fengine.Artifact{
		World: datafile.Bytes(),
		Stack: layers,
	}
	packed, err := artifact.Encode()
	if err != nil {
		t.Fatal(err)
	}
	// Round-trip through the encoded form so the server reads exactly what
	// the command would.
	decoded, err := fengine.Decode(packed)
	if err != nil {
		t.Fatal(err)
	}
	s, err := newServer(decoded, yaee.AttrElevation, 9, 64)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// plainDatafile is a datafile with an extra height attribute, one km above
// elevation, as the erosion module would leave it.
func plainDatafile(t *testing.T) []byte {
	t.Helper()
	w := testWorld(t)
	elevation := w.Attribute(yaee.AttrElevation)
	eroded := append([]float64(nil), elevation.Float64s...)
	for i := range eroded {
		eroded[i]++
	}
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: "eroded_elevation", Unit: "km", Type: yaee.Float64, Components: 1, Float64s: eroded,
	})
	var datafile bytes.Buffer
	if err := yaee.Write(&datafile, w); err != nil {
		t.Fatal(err)
	}
	return datafile.Bytes()
}

// get runs one GET request against a handler.
func get(t *testing.T, h http.HandlerFunc, target string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

// wantTile returns the protocol's bounds of tile (z, x, y).
func wantTile(z int, x, y uint64) tileBox {
	rows := uint64(1) << z
	cols := uint64(1) << (z + 1)
	lat0 := -90 + float64(y)*180/float64(rows)
	lon0 := -180 + float64(x)*360/float64(cols)
	return tileBox{lat0: lat0, lon0: lon0, lat1: lat0 + 180/float64(rows), lon1: lon0 + 360/float64(cols)}
}

func TestTileHeaderAndHeights(t *testing.T) {
	s := testServer(t)
	const z, n = 5, 4
	const x, y = 17, 10
	target := fmt.Sprintf("/tile/%d/%d/%d?n=%d", z, x, y, n)
	rec := get(t, s.handleTile, target)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d, body %q", target, rec.Code, rec.Body.String())
	}
	data := rec.Body.Bytes()

	if got := string(data[0:4]); got != tileMagic {
		t.Errorf("magic = %q, want %q", got, tileMagic)
	}
	if got := binary.LittleEndian.Uint16(data[4:]); got != tileVersion {
		t.Errorf("version = %d, want %d", got, tileVersion)
	}
	if got := binary.LittleEndian.Uint16(data[6:]); got != z {
		t.Errorf("level = %d, want %d", got, z)
	}
	if got := binary.LittleEndian.Uint32(data[8:]); got != x {
		t.Errorf("x = %d, want %d", got, x)
	}
	if got := binary.LittleEndian.Uint32(data[12:]); got != y {
		t.Errorf("y = %d, want %d", got, y)
	}
	if got := binary.LittleEndian.Uint32(data[16:]); got != n {
		t.Errorf("n = %d, want %d", got, n)
	}
	box := wantTile(z, x, y)
	for i, want := range []float64{box.lat0, box.lon0, box.lat1, box.lon1} {
		got := math.Float32frombits(binary.LittleEndian.Uint32(data[20+4*i:]))
		if math.Abs(float64(got)-want) > 1e-3 {
			t.Errorf("bounds[%d] = %v, want %v", i, got, want)
		}
	}

	side := n + 1
	if want := tileHeader + 8*side*side; len(data) != want {
		t.Fatalf("response is %d bytes, want %d", len(data), want)
	}

	latStep := (box.lat1 - box.lat0) / float64(n)
	lonStep := (box.lon1 - box.lon0) / float64(n)
	spacing := latStep * math.Pi / 180 * s.radius
	for _, v := range []struct{ row, col int }{{0, 0}, {n, n}, {2, 1}} {
		lat := box.lat0 + float64(v.row)*latStep
		lon := box.lon0 + float64(v.col)*lonStep
		p := direction(lat, lon)
		base, ok := layers.SmoothScalar(s.env, p, yaee.AttrElevation)
		if !ok {
			t.Fatalf("world has no %s attribute", yaee.AttrElevation)
		}
		dz := s.composer().Z(fengine.Query{Point: fengine.Point{P: p}, SpacingKm: spacing}, s.env)
		if dz == 0 {
			t.Fatalf("vertex (%d, %d): the feature stack gave no modifier", v.row, v.col)
		}
		want := float32(base + dz)
		offset := tileHeader + 4*(v.row*side+v.col)
		got := math.Float32frombits(binary.LittleEndian.Uint32(data[offset:]))
		if math.Abs(float64(got-want)) > 1e-3 {
			t.Errorf("vertex (%d, %d) = %v, want %v", v.row, v.col, got, want)
		}
	}
}

func TestTileFeatureMask(t *testing.T) {
	s := testServer(t)
	// Fine enough that the ocean-ridge band (1200 km) is inside the grid spacing.
	const z, n = 3, 8
	const x, y = 1, 1
	side := n + 1
	target := fmt.Sprintf("/tile/%d/%d/%d?n=%d&layer=ocean_ridge", z, x, y, n)
	rec := get(t, s.handleTile, target)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d, body %q", target, rec.Code, rec.Body.String())
	}
	data := rec.Body.Bytes()
	mask := data[tileHeader+4*side*side : tileHeader+5*side*side]
	if len(mask) != side*side {
		t.Fatalf("mask is %d bytes, want %d", len(mask), side*side)
	}
	// Every sample is young oceanic crust, so the ridge mask is full.
	for i, v := range mask {
		if v != 255 {
			t.Fatalf("mask[%d] = %d, want 255", i, v)
		}
	}

	// No layer asked for: the block is present and zero.
	plain := get(t, s.handleTile, fmt.Sprintf("/tile/%d/%d/%d?n=%d", z, x, y, n)).Body.Bytes()
	for i, v := range plain[tileHeader+4*side*side : tileHeader+5*side*side] {
		if v != 0 {
			t.Fatalf("plain mask[%d] = %d, want 0", i, v)
		}
	}

	// Unknown and repeated layers are rejected.
	for _, bad := range []string{"/tile/0/0/0?layer=nope", "/tile/0/0/0?layer=ocean_ridge&layer=ocean_ridge"} {
		if rec := get(t, s.handleTile, bad); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", bad, rec.Code)
		}
	}
}

func TestTileCrustAndPlate(t *testing.T) {
	s := testServer(t)
	const z, n = 0, 16
	const x, y = 1, 0
	side := n + 1
	count := side * side
	target := fmt.Sprintf("/tile/%d/%d/%d?n=%d", z, x, y, n)
	rec := get(t, s.handleTile, target)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d, body %q", target, rec.Code, rec.Body.String())
	}
	data := rec.Body.Bytes()
	crust := data[tileHeader+5*count : tileHeader+6*count]
	plate := data[tileHeader+6*count:]
	if len(crust) != count || len(plate) != 2*count {
		t.Fatalf("crust is %d bytes and plate %d, want %d and %d", len(crust), len(plate), count, 2*count)
	}

	world := s.env.World
	wantCrust := world.Attribute(yaee.AttrCrustType).Uint8s
	wantPlate := world.Attribute(yaee.AttrPlate).Int32s
	box := wantTile(z, x, y)
	latStep := (box.lat1 - box.lat0) / float64(n)
	lonStep := (box.lon1 - box.lon0) / float64(n)
	seen := map[uint16]bool{}
	for row := range side {
		lat := box.lat0 + float64(row)*latStep
		for col := range side {
			lon := box.lon0 + float64(col)*lonStep
			nearest := s.env.NearestSample(direction(lat, lon))
			i := row*side + col
			if crust[i] != wantCrust[nearest] {
				t.Fatalf("vertex (%d, %d): crust %d, want %d", row, col, crust[i], wantCrust[nearest])
			}
			got := binary.LittleEndian.Uint16(plate[2*i:])
			if int32(got) != wantPlate[nearest] {
				t.Fatalf("vertex (%d, %d): plate %d, want %d", row, col, got, wantPlate[nearest])
			}
			seen[got] = true
		}
	}
	// The test world has two plates, and a hemisphere covers both.
	if len(seen) < 2 {
		t.Errorf("the tile carries %d plate numbers, want both plates", len(seen))
	}
}

func TestTileIsDeterministic(t *testing.T) {
	s := testServer(t)
	target := "/tile/3/2/5?n=7"
	first := get(t, s.handleTile, target)
	second := get(t, s.handleTile, target)
	if first.Code != http.StatusOK || second.Code != http.StatusOK {
		t.Fatalf("status %d and %d, want 200", first.Code, second.Code)
	}
	if !bytes.Equal(first.Body.Bytes(), second.Body.Bytes()) {
		t.Error("two identical requests gave different bytes")
	}
}

func TestTileDefaultCells(t *testing.T) {
	s := testServer(t)
	rec := get(t, s.handleTile, "/tile/0/0/0")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	data := rec.Body.Bytes()
	if got := binary.LittleEndian.Uint32(data[16:]); got != 64 {
		t.Errorf("default n = %d, want 64", got)
	}
	if want := tileHeader + 8*65*65; len(data) != want {
		t.Errorf("response is %d bytes, want %d", len(data), want)
	}
}

func TestTileErrors(t *testing.T) {
	s := testServer(t)
	cases := []struct {
		target string
		code   int
	}{
		{"/tile", http.StatusBadRequest},
		{"/tile/0/0", http.StatusBadRequest},
		{"/tile/0/0/0/0", http.StatusBadRequest},
		{"/tile/a/0/0", http.StatusBadRequest},
		{"/tile/0/-1/0", http.StatusBadRequest},
		{"/tile/0/0/0?n=0", http.StatusBadRequest},
		{"/tile/0/0/0?n=257", http.StatusBadRequest},
		{"/tile/0/0/0?n=x", http.StatusBadRequest},
		{"/tile/0/0/0?n=", http.StatusBadRequest},
		{"/tile/0/0/0?n=1&n=2", http.StatusBadRequest},
		{"/tile/10/0/0", http.StatusNotFound}, // level past the maximum 9
		{"/tile/1/4/0", http.StatusNotFound},  // x is 0 to 3 at level 1
		{"/tile/1/0/2", http.StatusNotFound},  // y is 0 to 1 at level 1
	}
	for _, tt := range cases {
		rec := get(t, s.handleTile, tt.target)
		if rec.Code != tt.code {
			t.Errorf("%s: status %d, want %d (%q)", tt.target, rec.Code, tt.code, rec.Body.String())
		}
	}
}

func TestStackEndpoint(t *testing.T) {
	s := testServer(t)
	routes := s.routes(t.TempDir())

	// GET returns the packed stack.
	getRec := httptest.NewRecorder()
	routes.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/stack", nil))
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET /stack: status %d, body %q", getRec.Code, getRec.Body.String())
	}
	var packed []fengine.Layer
	if err := json.Unmarshal(getRec.Body.Bytes(), &packed); err != nil {
		t.Fatal(err)
	}
	if len(packed) != 1 || packed[0].Type != "ocean_ridge" {
		t.Fatalf("GET /stack = %+v, want the packed ocean_ridge layer", packed)
	}

	// The tile at one point before and after a PUT with weight 0.
	target := "/tile/2/1/1?n=16"
	before := get(t, s.handleTile, target).Body.Bytes()
	zeroed := []fengine.Layer{{Type: "ocean_ridge", Enabled: true, Weight: 0, Seed: 5}}
	body, _ := json.Marshal(zeroed)
	putRec := httptest.NewRecorder()
	routes.ServeHTTP(putRec, httptest.NewRequest(http.MethodPut, "/stack", bytes.NewReader(body)))
	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT /stack: status %d, body %q", putRec.Code, putRec.Body.String())
	}
	after := get(t, s.handleTile, target).Body.Bytes()
	if bytes.Equal(before, after) {
		t.Error("a zeroed layer did not change the tile")
	}

	// Bad requests are rejected and leave the stack alone.
	for _, tt := range []struct {
		method, target, body string
		want                 int
	}{
		{http.MethodPut, "/stack", "not json", http.StatusBadRequest},
		{http.MethodPut, "/stack", `[{"type":"no_such_feature","enabled":true}]`, http.StatusBadRequest},
		{http.MethodPost, "/stack", "[]", http.StatusBadRequest},
	} {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.target, strings.NewReader(tt.body)))
		if rec.Code != tt.want {
			t.Errorf("%s %s %q: status %d, want %d", tt.method, tt.target, tt.body, rec.Code, tt.want)
		}
	}
	if got := len(s.snapshot.Load().layers); got != 1 {
		t.Errorf("rejected requests changed the stack: %d layers", got)
	}
}

func TestMeta(t *testing.T) {
	s := testServer(t)
	rec := get(t, s.handleMeta, "/meta")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	var got meta
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := meta{
		RadiusKm:        s.radius,
		HeightAttribute: s.heightAttr,
		Attributes:      s.attributes,
		MaxLevel:        s.maxLevel,
		DefaultN:        s.defaultN,
		MaxN:            maxCells,
		Surface:         surfaceMetaFor(s.surface),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("meta = %+v, want %+v", got, want)
	}
}
