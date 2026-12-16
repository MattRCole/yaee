// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/maloquacious/yaee/feature-engine"
)

// maxStackBody bounds a PUT /stack body.
const maxStackBody = 1 << 20

// stackSnapshot is one live layer stack and its composed program, replaced
// whole so a request never sees half of a change.
type stackSnapshot struct {
	layers   []fengine.Layer
	composer *fengine.Composer
}

// composer returns the program of the current stack.
func (s *server) composer() *fengine.Composer {
	return s.snapshot.Load().composer
}

// handleStack serves GET /stack, the live layer stack as JSON, and PUT /stack,
// which replaces it. A replaced stack does not refresh the facts, which stay
// those of the packed stack.
func (s *server) handleStack(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(s.snapshot.Load().layers); err != nil {
			log.Printf("stack: %v", err)
		}
	case http.MethodPut:
		body, err := io.ReadAll(io.LimitReader(r.Body, maxStackBody))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var layers []fengine.Layer
		if err := json.Unmarshal(body, &layers); err != nil {
			http.Error(w, "bad stack JSON: "+err.Error(), http.StatusBadRequest)
			return
		}
		composer, err := fengine.Build(s.env, layers)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		s.snapshot.Store(&stackSnapshot{layers: layers, composer: composer})
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(layers); err != nil {
			log.Printf("stack: %v", err)
		}
	default:
		http.Error(w, "only GET and PUT are supported", http.StatusBadRequest)
	}
}
