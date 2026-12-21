// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"math"
	"net/http"
	"strconv"

	"github.com/mattrcole/yaee/feature-engine"
)

// handleMask serves GET /mask/{z}/{x}/{y}?n=&layer=&class=&depth=: a tile's
// mask block alone, so a colour change does not recompute the surface.
//
// The errors are the tile's: a malformed parameter, an unknown layer, or a
// class the layer does not have is 400; a level past the maximum, or x or y
// outside the level's grid, is 404; a failure to sample the world is 500.
func (s *server) handleMask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "only GET is supported", http.StatusBadRequest)
		return
	}
	z, x, y, ok := maskPath(r.URL.Path)
	if !ok {
		http.Error(w, "malformed mask path; want /mask/{z}/{x}/{y}", http.StatusBadRequest)
		return
	}
	n, err := s.cells(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	layer, err := s.layerParam(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	class, err := s.classParam(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	field, err := s.fieldParam(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if layer == "" && field.Name == "" {
		http.Error(w, "layer or field is required", http.StatusBadRequest)
		return
	}
	if _, err := s.maskerFor(layer, class, field); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	depth, err := s.depthParam(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if z > uint64(s.maxLevel) {
		http.Error(w, "level "+strconv.FormatUint(z, 10)+" is past the maximum "+strconv.Itoa(s.maxLevel), http.StatusNotFound)
		return
	}
	rows, cols := uint64(1)<<z, uint64(1)<<(z+1)
	if x >= cols || y >= rows {
		http.Error(w, "tile is outside the level's grid", http.StatusNotFound)
		return
	}
	data, err := s.maskTile(int(z), x, y, n, layer, class, depth, field)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	if _, err := w.Write(data); err != nil {
		// The client is gone; there is nobody left to report it to.
		return
	}
}

// maskTile is one mask-only response: the header, then the mask byte of every
// grid point. It evaluates one layer's mask or one attribute, not the stack.
func (s *server) maskTile(z int, x, y uint64, n int, layer, class string, depth float64, field fieldRequest) ([]byte, error) {
	box := boxOf(z, x, y)
	side := n + 1
	count := side * side
	data := make([]byte, maskHeader+count)
	writeHeader(data, maskMagic, maskVersion, z, x, y, n, box)
	mask, err := s.maskerFor(layer, class, field)
	if err != nil {
		return nil, err
	}
	latStep := (box.lat1 - box.lat0) / float64(n)
	lonStep := (box.lon1 - box.lon0) / float64(n)
	spacing := latStep * math.Pi / 180 * s.radius
	offset := maskHeader
	for row := range side {
		lat := box.lat0 + float64(row)*latStep
		for col := range side {
			lon := box.lon0 + float64(col)*lonStep
			query := fengine.Query{
				Point:     fengine.Point{P: direction(lat, lon), Depth: depth},
				SpacingKm: spacing,
			}
			data[offset] = mask.Mask(query)
			offset++
		}
	}
	return data, nil
}
