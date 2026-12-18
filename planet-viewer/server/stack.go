// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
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

// maskComposer returns the program of one layer of the current stack. It
// shares the stack's feature instance, so the layer is never constructed a
// second time.
func (s *server) maskComposer(layer string) (*fengine.Composer, error) {
	if mask := s.composer().MaskOf(layer); mask != nil {
		return mask, nil
	}
	return nil, fmt.Errorf("no layer of type %q in the stack", layer)
}

// rebuildStack returns a composer for layers, reusing every feature whose
// type, seed, and parameters are unchanged from the live stack. A weight,
// mode, or enabled change therefore costs nothing to construct; only a
// changed layer is built.
func (s *server) rebuildStack(layers []fengine.Layer) (*fengine.Composer, error) {
	old := s.composer().Entries()
	oldLayers := make([]fengine.Layer, 0, len(old))
	for _, layer := range s.snapshot.Load().layers {
		if layer.Enabled {
			oldLayers = append(oldLayers, layer)
		}
	}
	entries := make([]fengine.Entry, 0, len(layers))
	k := 0
	for at, layer := range layers {
		if !layer.Enabled {
			continue
		}
		mode, err := fengine.ParseMode(layer.Mode)
		if err != nil {
			return nil, fmt.Errorf("layer %d (%s): %w", at, layer.Type, err)
		}
		if k < len(old) && k < len(oldLayers) && sameGeometry(oldLayers[k], layer) {
			entries = append(entries, fengine.Entry{Feature: old[k].Feature, Weight: layer.Weight, Mode: mode})
			k++
			continue
		}
		one, err := fengine.Build(s.env, []fengine.Layer{layer})
		if err != nil {
			return nil, fmt.Errorf("layer %d (%s): %w", at, layer.Type, err)
		}
		entries = append(entries, one.Entries()...)
		k++
	}
	return fengine.New(entries...), nil
}

// sameGeometry reports whether two layers build the same feature: same type,
// seed, and parameters. Weight, mode, and enabled are not part of it.
func sameGeometry(a, b fengine.Layer) bool {
	if a.Type != b.Type || a.Seed != b.Seed || len(a.Params) != len(b.Params) {
		return false
	}
	for name, value := range a.Params {
		if other, ok := b.Params[name]; !ok || other != value {
			return false
		}
	}
	return true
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
		composer, err := s.rebuildStack(layers)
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
