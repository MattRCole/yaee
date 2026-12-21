// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"math"
	"net/http"

	"github.com/mattrcole/yaee"
)

// attributeInfo describes one per-sample scalar attribute a client can draw
// in the mask channel.
type attributeInfo struct {
	Name string  `json:"name"`
	Unit string  `json:"unit"`
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
	// Log suggests a logarithmic scale, for attributes whose values span
	// orders of magnitude, such as drainage area.
	Log bool `json:"log"`
}

// attributesOf lists the world's single-component float64 attributes with
// their finite range.
func attributesOf(w *yaee.World) []attributeInfo {
	var out []attributeInfo
	for _, a := range w.Attributes {
		if a.Type != yaee.Float64 || a.Components != 1 || len(a.Float64s) != w.NumSamples() {
			continue
		}
		info := attributeInfo{Name: a.Name, Unit: a.Unit, Min: math.Inf(1), Max: math.Inf(-1)}
		sum, count := 0.0, 0
		for _, v := range a.Float64s {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			info.Min = math.Min(info.Min, v)
			info.Max = math.Max(info.Max, v)
			sum += v
			count++
		}
		if info.Min > info.Max {
			continue // nothing finite
		}
		// Suggest a log scale when a non-negative field is strongly skewed:
		// its largest value is far above its mean.
		if mean := sum / float64(count); info.Min >= 0 && mean > 0 {
			info.Log = info.Max > 10*mean
		}
		out = append(out, info)
	}
	return out
}

// Byte normalizes v to 0..255 over the attribute's range. With logScale it
// spaces the values logarithmically, using log1p of the offset from Min so a
// zero or negative minimum is fine.
func (a attributeInfo) Byte(v float64, logScale bool) uint8 {
	span := a.Max - a.Min
	if span <= 0 {
		return 0
	}
	var x float64
	if logScale {
		x = math.Log1p(math.Max(v-a.Min, 0)) / math.Log1p(span)
	} else {
		x = (v - a.Min) / span
	}
	return uint8(math.Round(math.Min(1, math.Max(0, x)) * 255))
}

// attribute returns the named attribute's description.
func (s *server) attribute(name string) (attributeInfo, bool) {
	for _, a := range s.attributes {
		if a.Name == name {
			return a, true
		}
	}
	return attributeInfo{}, false
}

// fieldRequest is one request for an attribute in the mask channel.
type fieldRequest struct {
	Name string
	Log  bool
}

// fieldParam returns the field query parameter, if any, and its scale. An
// unknown attribute or scale is an error.
func (s *server) fieldParam(r *http.Request) (fieldRequest, error) {
	values, present := r.URL.Query()["field"]
	if !present {
		return fieldRequest{}, nil
	}
	if len(values) != 1 {
		return fieldRequest{}, fmt.Errorf("field must be given once, got %d values", len(values))
	}
	info, ok := s.attribute(values[0])
	if !ok {
		return fieldRequest{}, fmt.Errorf("no single-component float64 attribute named %q", values[0])
	}
	f := fieldRequest{Name: info.Name, Log: info.Log}
	switch scale := r.URL.Query().Get("scale"); scale {
	case "":
	case "linear":
		f.Log = false
	case "log":
		f.Log = true
	default:
		return fieldRequest{}, fmt.Errorf("scale must be linear or log, got %q", scale)
	}
	return f, nil
}
