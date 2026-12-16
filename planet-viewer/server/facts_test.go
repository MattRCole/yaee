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

func TestFactsCoverRegions(t *testing.T) {
	s := testServer(t)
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

	rec := get(t, s.handleFacts, fmt.Sprintf("/facts?lat=%g&lon=%g", f.Lat, f.Lon))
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
	t.Errorf("querying the region centre returned %v, want %s", got, f.ID)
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

func TestFactsUseSampleRegionsNotCaps(t *testing.T) {
	s := testServer(t)
	// A fact whose cap covers the sphere but whose region is only sample 0:
	// a cap query would match everywhere, the region map must not.
	centre := s.env.World.Positions[0]
	lat := math.Asin(centre[2]) * 180 / math.Pi
	lon := math.Atan2(centre[1], centre[0]) * 180 / math.Pi
	s.facts = []fact{{
		ID: "test#0", Feature: "test", Lat: lat, Lon: lon,
		cap: fengine.Cap{Center: centre, Radius: math.Pi},
	}}
	s.regionMaps = [][]int32{make([]int32, s.env.World.NumSamples())}
	for i := range s.regionMaps[0] {
		s.regionMaps[0][i] = -1
	}
	s.regionMaps[0][0] = 0

	read := func(target string) []fact {
		t.Helper()
		rec := get(t, s.handleFacts, target)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d", target, rec.Code)
		}
		var got []fact
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := read(fmt.Sprintf("/facts?lat=%g&lon=%g", lat, lon)); len(got) != 1 || got[0].ID != "test#0" {
		t.Errorf("at the region's sample got %v, want test#0", got)
	}
	if got := read(fmt.Sprintf("/facts?lat=%g&lon=%g", -lat, lon+180)); len(got) != 0 {
		t.Errorf("at the antipode got %v, want none", got)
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
