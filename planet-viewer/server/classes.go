// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"slices"

	"github.com/maloquacious/yaee/feature-engine"
)

// classNames returns the classes the layer's feature declares, in its order.
func classNames(c *fengine.Composer) []string {
	for _, entry := range c.Entries() {
		if named, ok := entry.Feature.(fengine.ClassFeature); ok {
			return named.Classes()
		}
	}
	return nil
}

// maskProgram returns the one-layer program of a layer and its oracle
// classes, for the mask byte of a tile or mask request.
func (s *server) maskProgram(layer, class string) (*fengine.Composer, []string, error) {
	mask, err := s.maskComposer(layer)
	if err != nil {
		return nil, nil, err
	}
	if class == "" {
		return mask, nil, nil
	}
	classes := classNames(mask)
	if len(classes) == 0 {
		return nil, nil, fmt.Errorf("layer %q has no oracle classes", layer)
	}
	if class != "all" && !slices.Contains(classes, class) {
		return nil, nil, fmt.Errorf("layer %q has no class %q", layer, class)
	}
	return mask, classes, nil
}

// maskByte is the uint8 the tile mask block carries at one query: the topology
// influence normally; the potential of the named class; or, for "all", the
// strongest class packed as intensity<<4 | (index+1), where intensity is the
// potential in 0..15 and index is the class's place in classes. Intensity is
// the high nibble so that interpolating between vertices blends density
// smoothly and only rounds the class.
func (s *server) maskByte(q fengine.Query, mask *fengine.Composer, class string, classes []string) uint8 {
	if class == "" {
		r := mask.Evaluate(q, s.env)
		strength := 0.0
		if len(r.Contributions) > 0 {
			strength = r.Contributions[0].Influence
		}
		return uint8(math.Round(min(1, max(0, strength)) * 255))
	}
	report := mask.Info(q, s.env)
	if class == "all" {
		best, bestAt := 0.0, -1
		for _, record := range report.Infos {
			if record.Kind != fengine.Potential || record.Value <= best {
				continue
			}
			for at, name := range classes {
				if name == record.Class {
					best, bestAt = record.Value, at
				}
			}
		}
		if bestAt < 0 {
			return 0
		}
		return uint8(int(math.Round(min(1, best)*15))<<4 | (bestAt + 1))
	}
	value := 0.0
	for _, record := range report.Infos {
		if record.Class == class && record.Kind == fengine.Potential {
			value = max(value, record.Value)
		}
	}
	return uint8(math.Round(min(1, max(0, value)) * 255))
}

// handleClasses serves GET /classes?layer=type: the oracle classes the layer
// declares, in its order. A layer with none returns [].
func (s *server) handleClasses(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "only GET is supported", http.StatusBadRequest)
		return
	}
	layer, err := s.layerParam(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if layer == "" {
		http.Error(w, "layer is required", http.StatusBadRequest)
		return
	}
	mask, err := s.maskComposer(layer)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	classes := classNames(mask)
	if classes == nil {
		classes = []string{}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(classes); err != nil {
		log.Printf("classes: %v", err)
	}
}
