// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"slices"

	"github.com/mattrcole/yaee/feature-engine"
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

// masker fills the mask byte of a tile or mask request: from a feature's
// influence or oracle class, or from a per-sample attribute.
type masker interface {
	// Mask returns the mask byte at one query.
	Mask(q fengine.Query) uint8
	// Classes returns the oracle class names, or nil.
	Classes() []string
}

// featureMasker draws one feature layer's mask.
type featureMasker struct {
	server  *server
	mask    *fengine.Composer
	class   string
	classes []string
}

func (m featureMasker) Mask(q fengine.Query) uint8 {
	return m.server.maskByte(q, m.mask, m.class, m.classes)
}

func (m featureMasker) Classes() []string { return m.classes }

// attributeMasker draws one per-sample attribute, normalized to the mask
// byte's range.
type attributeMasker struct {
	env      *fengine.Env
	attr     attributeInfo
	logScale bool
}

func (m attributeMasker) Mask(q fengine.Query) uint8 {
	v, ok := m.env.Scalar(q.Point.P, m.attr.Name)
	if !ok {
		return 0
	}
	return m.attr.Byte(v, m.logScale)
}

func (m attributeMasker) Classes() []string { return nil }

// maskerFor returns the masker a request asks for, or nil for no mask. A
// field and a layer are mutually exclusive, and a class needs a layer.
func (s *server) maskerFor(layer, class string, field fieldRequest) (masker, error) {
	if field.Name != "" {
		if layer != "" {
			return nil, fmt.Errorf("field and layer cannot both be given")
		}
		if class != "" {
			return nil, fmt.Errorf("class needs layer")
		}
		attr, ok := s.attribute(field.Name)
		if !ok {
			return nil, fmt.Errorf("no single-component float64 attribute named %q", field.Name)
		}
		return attributeMasker{env: s.env, attr: attr, logScale: field.Log}, nil
	}
	if layer == "" {
		return nil, nil
	}
	mask, classes, err := s.maskProgram(layer, class)
	if err != nil {
		return nil, err
	}
	return featureMasker{server: s, mask: mask, class: class, classes: classes}, nil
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
