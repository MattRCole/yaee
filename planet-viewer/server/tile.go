// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/feature-engine/layers"
)

// The tile response layout, little endian: a fixed 36-byte header, then
// (n+1)^2 float32 heights in km, row-major from south to north and, within a
// row, from west to east; then one uint8 feature mask, one uint8 crust type,
// and one uint16 plate number per vertex, in the same order.
const (
	tileMagic   = "PTIL"
	tileVersion = 3
	tileHeader  = 36

	// A mask-only response: the same 36-byte header layout with its own magic
	// and version, then (n+1)^2 mask bytes and nothing else.
	maskMagic   = "PMKS"
	maskVersion = 1
	maskHeader  = 36
)

// handleTile serves GET /tile/{z}/{x}/{y}?n=NN.
//
// A malformed z, x, y, or n is 400; a level past the maximum, or x or y outside
// the level's grid, is 404; a failure to sample the world is 500.
func (s *server) handleTile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "only GET is supported", http.StatusBadRequest)
		return
	}
	z, x, y, ok := tilePath(r.URL.Path)
	if !ok {
		http.Error(w, "malformed tile path; want /tile/{z}/{x}/{y}", http.StatusBadRequest)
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
	if class != "" && layer == "" {
		http.Error(w, "class needs layer", http.StatusBadRequest)
		return
	}
	field, err := s.fieldParam(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if layer != "" || field.Name != "" {
		if _, err := s.maskerFor(layer, class, field); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	depth, err := s.depthParam(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if z > uint64(s.maxLevel) {
		http.Error(w, fmt.Sprintf("level %d is past the maximum %d", z, s.maxLevel), http.StatusNotFound)
		return
	}
	rows, cols := uint64(1)<<z, uint64(1)<<(z+1)
	if x >= cols || y >= rows {
		http.Error(w, fmt.Sprintf("tile (%d, %d) is outside level %d: x is 0 to %d, y is 0 to %d", x, y, z, cols-1, rows-1), http.StatusNotFound)
		return
	}
	data, err := s.tile(int(z), x, y, n, layer, class, depth, field)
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

// tilePath splits /tile/{z}/{x}/{y} into its three numbers.
func tilePath(path string) (z, x, y uint64, ok bool) {
	return pathNumbers("/tile/", path)
}

// maskPath splits /mask/{z}/{x}/{y} into its three numbers.
func maskPath(path string) (z, x, y uint64, ok bool) {
	return pathNumbers("/mask/", path)
}

// pathNumbers splits prefix{z}/{x}/{y} into its three numbers. ok is false for
// any other path, or for a segment that is not a decimal unsigned integer.
func pathNumbers(prefix, path string) (z, x, y uint64, ok bool) {
	rest, found := strings.CutPrefix(path, prefix)
	if !found {
		return 0, 0, 0, false
	}
	parts := strings.Split(rest, "/")
	if len(parts) != 3 {
		return 0, 0, 0, false
	}
	numbers := make([]uint64, 3)
	for i, part := range parts {
		value, err := strconv.ParseUint(part, 10, 64)
		if err != nil {
			return 0, 0, 0, false
		}
		numbers[i] = value
	}
	return numbers[0], numbers[1], numbers[2], true
}

// cells returns the number of cells per side a request asks for: its n query
// parameter, or the default when n is absent. A present but invalid n is an
// error.
func (s *server) cells(r *http.Request) (int, error) {
	values, present := r.URL.Query()["n"]
	if !present {
		return s.defaultN, nil
	}
	if len(values) != 1 {
		return 0, fmt.Errorf("n must be given once, got %d values", len(values))
	}
	n, err := strconv.Atoi(values[0])
	if err != nil || n < 1 || n > maxCells {
		return 0, fmt.Errorf("n must be an integer from 1 to %d, got %q", maxCells, values[0])
	}
	return n, nil
}

// layerParam returns the layer query parameter, empty when absent. An unknown
// layer type is an error.
func (s *server) layerParam(r *http.Request) (string, error) {
	values, present := r.URL.Query()["layer"]
	if !present {
		return "", nil
	}
	if len(values) != 1 {
		return "", fmt.Errorf("layer must be given once, got %d values", len(values))
	}
	layer := values[0]
	for _, known := range s.snapshot.Load().layers {
		if known.Type == layer {
			return layer, nil
		}
	}
	return "", fmt.Errorf("no layer of type %q in the stack", layer)
}

// classParam returns the class query parameter, empty when absent. "all" asks
// for every class packed into the mask byte.
func (s *server) classParam(r *http.Request) (string, error) {
	values, present := r.URL.Query()["class"]
	if !present {
		return "", nil
	}
	if len(values) != 1 {
		return "", fmt.Errorf("class must be given once, got %d values", len(values))
	}
	return values[0], nil
}

// depthParam returns the depth query parameter in km, 0 when absent. It only
// changes what an oracle class reports; the surface is always at depth 0.
func (s *server) depthParam(r *http.Request) (float64, error) {
	values, present := r.URL.Query()["depth"]
	if !present {
		return 0, nil
	}
	if len(values) != 1 {
		return 0, fmt.Errorf("depth must be given once, got %d values", len(values))
	}
	depth, err := strconv.ParseFloat(values[0], 64)
	if err != nil || math.IsNaN(depth) || math.IsInf(depth, 0) || depth < 0 {
		return 0, fmt.Errorf("depth must be a number at least 0, got %q", values[0])
	}
	return depth, nil
}

// tileBox is a tile's latitude/longitude rectangle in degrees.
type tileBox struct {
	lat0, lon0, lat1, lon1 float64
}

// boxOf returns the rectangle of tile (z, x, y): level z has 2^z rows and
// 2^(z+1) columns, y counts rows south to north, and x counts columns west to
// east. Every tile is square in degrees.
func boxOf(z int, x, y uint64) tileBox {
	rows := uint64(1) << z
	cols := uint64(1) << (z + 1)
	latSpan := 180 / float64(rows)
	lonSpan := 360 / float64(cols)
	lat0 := -90 + float64(y)*latSpan
	lon0 := -180 + float64(x)*lonSpan
	return tileBox{lat0: lat0, lon0: lon0, lat1: lat0 + latSpan, lon1: lon0 + lonSpan}
}

// tile returns the encoded tile (z, x, y) with n cells per side, carrying the
// mask of the named layer or field when either is given, and the crust type
// and plate number of every vertex.
//
// Every grid point is sampled as the yaee elevation interpolated from the
// world plus the composed feature modifier. The modifier is banded to the
// grid's meridional spacing, (lat1-lat0)·π/180·radius/n km, which does not
// depend on latitude. Crust type and plate number are those of the nearest
// world sample.
func (s *server) tile(z int, x, y uint64, n int, layer, class string, depth float64, field fieldRequest) ([]byte, error) {
	box := boxOf(z, x, y)
	side := n + 1
	count := side * side
	data := make([]byte, tileHeader+4*count+count+count+2*count)
	writeHeader(data, tileMagic, tileVersion, z, x, y, n, box)

	world := s.env.World
	crust := world.Attribute(yaee.AttrCrustType)
	if crust == nil || crust.Type != yaee.Uint8 || crust.Components != 1 ||
		len(crust.Uint8s) != world.NumSamples() {
		return nil, fmt.Errorf("world has no single-component uint8 %s attribute", yaee.AttrCrustType)
	}
	plate := world.Attribute(yaee.AttrPlate)
	if plate == nil || plate.Type != yaee.Int32 || plate.Components != 1 ||
		len(plate.Int32s) != world.NumSamples() {
		return nil, fmt.Errorf("world has no single-component int32 %s attribute", yaee.AttrPlate)
	}

	mask, err := s.maskerFor(layer, class, field)
	if err != nil {
		return nil, err
	}

	latStep := (box.lat1 - box.lat0) / float64(n)
	lonStep := (box.lon1 - box.lon0) / float64(n)
	spacing := latStep * math.Pi / 180 * s.radius
	offset := tileHeader
	maskOffset := tileHeader + 4*count
	crustOffset := maskOffset + count
	plateOffset := crustOffset + count
	for row := range side {
		lat := box.lat0 + float64(row)*latStep
		for col := range side {
			lon := box.lon0 + float64(col)*lonStep
			p := direction(lat, lon)
			query := fengine.Query{Point: fengine.Point{P: p, Depth: depth}, SpacingKm: spacing}
			base, ok := layers.SmoothScalar(s.env, p, s.heightAttr)
			if !ok {
				return nil, fmt.Errorf("world has no %s attribute", s.heightAttr)
			}
			dz := s.composer().Z(query, s.env)
			binary.LittleEndian.PutUint32(data[offset:], math.Float32bits(float32(base+dz)))
			offset += 4
			if mask != nil {
				data[maskOffset] = mask.Mask(query)
			}
			maskOffset++
			nearest := s.env.NearestSample(p)
			data[crustOffset] = crust.Uint8s[nearest]
			crustOffset++
			if plate.Int32s[nearest] < 0 || plate.Int32s[nearest] > math.MaxUint16 {
				return nil, fmt.Errorf("plate %d at sample %d does not fit a uint16", plate.Int32s[nearest], nearest)
			}
			binary.LittleEndian.PutUint16(data[plateOffset:], uint16(plate.Int32s[nearest]))
			plateOffset += 2
		}
	}
	return data, nil
}

// writeHeader fills the fixed header of a tile or mask response with the
// magic and version, the tile coordinates, and the box.
func writeHeader(data []byte, magic string, version uint16, z int, x, y uint64, n int, box tileBox) {
	copy(data[0:4], magic)
	binary.LittleEndian.PutUint16(data[4:], version)
	binary.LittleEndian.PutUint16(data[6:], uint16(z))
	binary.LittleEndian.PutUint32(data[8:], uint32(x))
	binary.LittleEndian.PutUint32(data[12:], uint32(y))
	binary.LittleEndian.PutUint32(data[16:], uint32(n))
	binary.LittleEndian.PutUint32(data[20:], math.Float32bits(float32(box.lat0)))
	binary.LittleEndian.PutUint32(data[24:], math.Float32bits(float32(box.lon0)))
	binary.LittleEndian.PutUint32(data[28:], math.Float32bits(float32(box.lat1)))
	binary.LittleEndian.PutUint32(data[32:], math.Float32bits(float32(box.lon1)))
}

// direction returns the unit vector at a latitude and longitude in degrees:
// +z is the north pole, longitude 0 is +x, and east is +y.
func direction(lat, lon float64) [3]float64 {
	phi, lambda := lat*math.Pi/180, lon*math.Pi/180
	c := math.Cos(phi)
	return [3]float64{c * math.Cos(lambda), c * math.Sin(lambda), math.Sin(phi)}
}
