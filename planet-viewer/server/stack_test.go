// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/maloquacious/yaee/feature-engine"
)

// TestStackPutPrunesOldFeatures: a layer replaced by a new geometry does not
// keep the old feature alive in the cache.
func TestStackPutPrunesOldFeatures(t *testing.T) {
	s := testServer(t)
	next := []fengine.Layer{{Type: "ocean_ridge", Enabled: true, Weight: 1, Seed: 6}}
	body, err := json.Marshal(next)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	s.handleStack(rec, httptest.NewRequest(http.MethodPut, "/stack", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body)
	}
	s.features.mu.Lock()
	defer s.features.mu.Unlock()
	if len(s.features.byKey) != 1 {
		t.Fatalf("%d cached features, want 1", len(s.features.byKey))
	}
	if _, ok := s.features.byKey[geometryKey(next[0])]; !ok {
		t.Errorf("cache has no entry for the new layer")
	}
}
