// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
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

// maskComposer returns the program of one layer of the current stack. It
// shares the stack's feature instance, so the layer is never constructed a
// second time.
func (s *server) maskComposer(layer string) (*fengine.Composer, error) {
	if mask := s.composer().MaskOf(layer); mask != nil {
		return mask, nil
	}
	return nil, fmt.Errorf("no layer of type %q in the stack", layer)
}

// featureCache keeps every constructed feature by its geometry, so a stack
// change (solo, un-solo, a weight slider) reuses them instead of rebuilding.
// Features are pure and immutable, so sharing one across composers is safe.
type featureCache struct {
	mu    sync.Mutex
	byKey map[string]fengine.Feature
}

// geometryKey names a feature by what builds it: type, seed, and parameters.
// Weight, mode, and enabled are not part of it.
func geometryKey(layer fengine.Layer) string {
	names := make([]string, 0, len(layer.Params))
	for name := range layer.Params {
		names = append(names, name)
	}
	sort.Strings(names)
	var b strings.Builder
	fmt.Fprintf(&b, "%s\x00%d", layer.Type, layer.Seed)
	for _, name := range names {
		fmt.Fprintf(&b, "\x00%s=%s", name, strconv.FormatFloat(layer.Params[name], 'g', -1, 64))
	}
	return b.String()
}

// featureOf returns the feature for a layer, building it only the first time
// its geometry is seen.
func (s *server) featureOf(layer fengine.Layer) (fengine.Feature, error) {
	key := geometryKey(layer)
	s.features.mu.Lock()
	feature := s.features.byKey[key]
	s.features.mu.Unlock()
	if feature != nil {
		return feature, nil
	}
	one, err := fengine.Build(s.env, []fengine.Layer{layer})
	if err != nil {
		return nil, err
	}
	entries := one.Entries()
	if len(entries) != 1 {
		return nil, fmt.Errorf("one layer built %d entries", len(entries))
	}
	feature = entries[0].Feature
	s.features.mu.Lock()
	s.features.byKey[key] = feature
	s.features.mu.Unlock()
	return feature, nil
}

// pruneFeatures drops cached features that no layer of the new stack uses, so
// tuning a parameter does not keep every value dragged through alive.
func (s *server) pruneFeatures(layers []fengine.Layer) {
	keep := make(map[string]bool, len(layers))
	for _, layer := range layers {
		keep[geometryKey(layer)] = true
	}
	s.features.mu.Lock()
	defer s.features.mu.Unlock()
	for key := range s.features.byKey {
		if !keep[key] {
			delete(s.features.byKey, key)
		}
	}
}

// rebuildStack returns a composer for layers, reusing every feature already
// constructed for the same geometry. A weight, mode, or enabled change costs
// nothing to construct; only a layer never seen before is built.
func (s *server) rebuildStack(layers []fengine.Layer) (*fengine.Composer, error) {
	entries := make([]fengine.Entry, 0, len(layers))
	for at, layer := range layers {
		if !layer.Enabled {
			continue
		}
		feature, err := s.featureOf(layer)
		if err != nil {
			return nil, fmt.Errorf("layer %d (%s): %w", at, layer.Type, err)
		}
		entry, err := fengine.EntryFor(layer, feature)
		if err != nil {
			return nil, fmt.Errorf("layer %d (%s): %w", at, layer.Type, err)
		}
		entries = append(entries, entry)
	}
	return fengine.New(entries...), nil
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
		s.pruneFeatures(layers)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(layers); err != nil {
			log.Printf("stack: %v", err)
		}
	default:
		http.Error(w, "only GET and PUT are supported", http.StatusBadRequest)
	}
}
