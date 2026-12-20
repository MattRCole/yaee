// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/maloquacious/yaee/feature-engine"
)

// TestLayersEndpoint: GET /layers reports every registered type, sorted, with
// the params the registry declares.
func TestLayersEndpoint(t *testing.T) {
	s := testServer(t)
	rec := httptest.NewRecorder()
	s.handleLayers(rec, httptest.NewRequest(http.MethodGet, "/layers", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	var got []layerInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := fengine.Types()
	if len(got) != len(want) {
		t.Fatalf("%d types, want %d", len(got), len(want))
	}
	for i, name := range want {
		if got[i].Type != name {
			t.Errorf("type %d = %q, want %q", i, got[i].Type, name)
			continue
		}
		info, _ := fengine.Info(name)
		if len(got[i].Params) != len(info.Params) {
			t.Errorf("%s: %d params, want %d", name, len(got[i].Params), len(info.Params))
			continue
		}
		for k, p := range info.Params {
			g := got[i].Params[k]
			if g.Name != p.Name || g.Default != p.Default || g.Min != p.Min || g.Max != p.Max || g.Doc != p.Doc {
				t.Errorf("%s param %d = %+v, want %+v", name, k, g, p)
			}
		}
	}
}

// TestLayersEndpointRejectsOtherMethods: only GET is served.
func TestLayersEndpointRejectsOtherMethods(t *testing.T) {
	s := testServer(t)
	rec := httptest.NewRecorder()
	s.handleLayers(rec, httptest.NewRequest(http.MethodPost, "/layers", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
