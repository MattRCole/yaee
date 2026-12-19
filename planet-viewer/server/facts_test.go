// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"testing"

	"github.com/maloquacious/yaee/feature-engine"
)

// ensureAllFacts extracts every enabled layer, for tests that need the facts.
func ensureAllFacts(t *testing.T, s *server) {
	t.Helper()
	for at := range s.enabled {
		if err := s.ensureLayerFacts(at); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFactsCoverRegions(t *testing.T) {
	s := testServer(t)
	if len(s.facts) != 0 {
		t.Fatal("facts were extracted before they were needed")
	}
	ensureAllFacts(t, s)
	if len(s.facts) == 0 {
		t.Fatal("the ocean-ridge stack over young oceanic crust gave no facts")
	}
	f := s.facts[0]
	if !strings.HasPrefix(f.ID, "ocean_ridge#") {
		t.Errorf("fact ID = %q, want an ocean_ridge prefix", f.ID)
	}
	if f.AreaKm2 <= 0 || !(f.RadiusKm > 0) || f.InfluenceMax <= 0 {
		t.Errorf("fact = %+v, want positive area, radius, and influence", f)
	}

	// Query a cell that belongs to the first region.
	cell := -1
	for _, regions := range s.regionMaps {
		for i, id := range regions {
			if id == 0 {
				cell = i
				break
			}
		}
	}
	if cell < 0 {
		t.Fatal("fact 0 has no cell in any region map")
	}
	lat, lon := s.raster.centre(cell)
	rec := get(t, s.handleFacts, fmt.Sprintf("/facts?lat=%g&lon=%g", lat, lon))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	var got []fact
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, g := range got {
		if g.ID == f.ID {
			return
		}
	}
	t.Errorf("querying a cell of the region returned %v, want %s", got, f.ID)
}

func TestFactsEmpty(t *testing.T) {
	// Arc volcanoes need subduction fronts, and this world has none.
	s := testServerWith(t, []fengine.Layer{{Type: "arc_volcanoes", Enabled: true, Weight: 1, Seed: 1}})
	if len(s.facts) != 0 {
		t.Fatalf("got %d facts, want none", len(s.facts))
	}
	rec := get(t, s.handleFacts, "/facts?lat=0&lon=0")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	if body := rec.Body.String(); body != "[]\n" {
		t.Errorf("body = %q, want an empty JSON list", body)
	}
}

func TestFactsUseRasterRegions(t *testing.T) {
	s := testServer(t)
	ensureAllFacts(t, s)
	if len(s.facts) == 0 || len(s.enabled) == 0 {
		t.Skip("no facts to test with")
	}
	regions := s.regionMaps[0]
	inside := -1
	for i, id := range regions {
		if id == 0 {
			inside = i
			break
		}
	}
	outside := -1
	for i, v := range s.influences[0] {
		if i != inside && v >= 26 { // influence at least 0.1, so the gate passes
			outside = i
			break
		}
	}
	if inside < 0 || outside < 0 {
		t.Skip("no cell pair with one inside and one outside the region")
	}
	// A fact whose cap covers the sphere but whose region is one cell: a cap
	// query would match everywhere, the region map must not.
	s.facts[0].cap = fengine.Cap{Center: direction(0, 0), Radius: math.Pi}
	s.regionMaps[0] = make([]int32, len(regions))
	for i := range s.regionMaps[0] {
		s.regionMaps[0][i] = -1
	}
	s.regionMaps[0][inside] = 0

	read := func(cell int) []fact {
		t.Helper()
		lat, lon := s.raster.centre(cell)
		rec := get(t, s.handleFacts, fmt.Sprintf("/facts?lat=%g&lon=%g", lat, lon))
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d", rec.Code)
		}
		var got []fact
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	has := func(got []fact) bool {
		for _, g := range got {
			if g.ID == s.facts[0].ID {
				return true
			}
		}
		return false
	}
	if got := read(inside); !has(got) {
		t.Errorf("at the region's cell got %v, want %s", got, s.facts[0].ID)
	}
	if got := read(outside); has(got) {
		t.Errorf("outside the region got %v, want no %s", got, s.facts[0].ID)
	}
}

// tinyFeature acts in a small cap around one direction, to test region
// bookkeeping with a region too small to record.
type tinyFeature struct{ centre [3]float64 }

func (f tinyFeature) Name() string { return "test_tiny" }

func (f tinyFeature) Eval(q fengine.Query, _ *fengine.Env) fengine.Modifier {
	if angleBetween(q.P, f.centre) < 0.1 {
		return fengine.Modifier{DZ: 1, Influence: 1}
	}
	return fengine.Modifier{}
}

func (f tinyFeature) ScaleKm() float64 { return 1 }

func (f tinyFeature) Bounds() fengine.Cap {
	return fengine.Cap{Center: f.centre, Radius: 0.2}
}

func init() {
	fengine.Register("test_tiny", func(env *fengine.Env, _ uint64, _ fengine.Params) (fengine.Feature, error) {
		// Centred on one raster cell, so exactly one cell is above the cutoff.
		raster := fengine.NewRaster(env.MeanSpacingKm(), env.Radius())
		lat, lon := raster.Centre(0)
		return tinyFeature{centre: direction(lat, lon)}, nil
	})
}

// TestDroppedRegionsKeepNoCellID: a region too small to record must leave its
// cells at -1, or a later lookup there reads another region's fact.
func TestDroppedRegionsKeepNoCellID(t *testing.T) {
	s := testServerWith(t, []fengine.Layer{{Type: "test_tiny", Enabled: true, Seed: 1}})
	ensureAllFacts(t, s)
	if len(s.facts) != 0 {
		t.Fatalf("a one-cell region became %d facts", len(s.facts))
	}
	for cell, id := range s.regionMaps[0] {
		if id != -1 {
			t.Fatalf("cell %d kept region id %d after its region was dropped", cell, id)
		}
	}
}

func TestFactsErrors(t *testing.T) {
	s := testServer(t)
	for _, target := range []string{
		"/facts?lat=x",
		"/facts?lon=NaN",
		"/facts?lat=1&lat=2",
	} {
		if rec := get(t, s.handleFacts, target); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", target, rec.Code)
		}
	}
}
