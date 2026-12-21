// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/mattrcole/yaee/feature-engine"
)

// paramInfo is one tunable parameter of a feature type, in the shape the
// tuner needs: the name it uses in params, its default, a suggested slider
// range, and a one-line description.
type paramInfo struct {
	Name    string  `json:"name"`
	Default float64 `json:"default"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
	Doc     string  `json:"doc"`
}

// layerInfo is one registered feature type: what it models and how to tune it.
type layerInfo struct {
	Type    string      `json:"type"`
	Summary string      `json:"summary"`
	LookFor string      `json:"look_for,omitempty"`
	Term    string      `json:"term,omitempty"`
	Link    string      `json:"link,omitempty"`
	Group   string      `json:"group,omitempty"`
	Params  []paramInfo `json:"params"`
}

// handleLayers serves GET /layers: the metadata of every registered feature
// type, sorted by type, so the tuner builds its controls from the registry
// instead of a hard-coded list.
func (s *server) handleLayers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "only GET is supported", http.StatusBadRequest)
		return
	}
	types := fengine.Types()
	infos := make([]layerInfo, 0, len(types))
	for _, name := range types {
		info, _ := fengine.Info(name)
		entry := layerInfo{
			Type:    name,
			Summary: info.Summary,
			LookFor: info.LookFor,
			Term:    info.Term,
			Link:    info.Link,
			Group:   info.Group,
			Params:  make([]paramInfo, 0, len(info.Params)),
		}
		for _, p := range info.Params {
			entry.Params = append(entry.Params, paramInfo{
				Name:    p.Name,
				Default: p.Default,
				Min:     p.Min,
				Max:     p.Max,
				Doc:     p.Doc,
			})
		}
		infos = append(infos, entry)
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(infos); err != nil {
		log.Printf("layers: %v", err)
	}
}
