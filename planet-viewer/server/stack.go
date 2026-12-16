// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"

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

// maskCache holds the one-layer program of the layer asked for last, so a tile
// request does not rebuild it.
type maskCache struct {
	mu       sync.Mutex
	snapshot *stackSnapshot
	layer    string
	composer *fengine.Composer
}

// maskComposer returns the program of one layer of the current stack. The
// cache is keyed by the snapshot pointer, so a stack change discards it.
func (s *server) maskComposer(layer string) (*fengine.Composer, error) {
	snapshot := s.snapshot.Load()
	s.mask.mu.Lock()
	defer s.mask.mu.Unlock()
	if s.mask.snapshot == snapshot && s.mask.layer == layer && s.mask.composer != nil {
		return s.mask.composer, nil
	}
	for _, known := range snapshot.layers {
		if known.Type != layer {
			continue
		}
		composer, err := fengine.Build(s.env, []fengine.Layer{known})
		if err != nil {
			return nil, err
		}
		// Set the fields, never the whole struct: replacing it would also
		// replace the locked mutex.
		s.mask.snapshot = snapshot
		s.mask.layer = layer
		s.mask.composer = composer
		return composer, nil
	}
	return nil, fmt.Errorf("no layer of type %q in the stack", layer)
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
