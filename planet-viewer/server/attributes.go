// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"math"
	"net/http"
	"strings"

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
	// Summary is a one-line explanation of the attribute.
	Summary string `json:"summary,omitempty"`
	// LookFor says what to look for in an image of it.
	LookFor string `json:"look_for,omitempty"`
	// Group is the attribute's semantic type, for subdividing a long field
	// list. It is one of the group constants below.
	Group string `json:"group"`
}

// The attribute groups. A client shows them in this order, and "Other" holds
// anything attributeGroup does not recognize, so a new attribute always has a
// group.
const (
	groupGeology = "Geology"
	groupWeather = "Weather"
	groupErosion = "Erosion"
	groupOther   = "Other"
)

// attributeGroup classifies an attribute by the domain that produces it. The
// name tests come first because they cover families that grow: every process
// budget ends in _budget_km, and every displacement proxy carries "proxy" or
// "availability".
func attributeGroup(name string) string {
	switch {
	case strings.HasSuffix(name, "_budget_km"),
		strings.Contains(name, "proxy"),
		strings.Contains(name, "availability"):
		return groupGeology
	}
	switch name {
	case "temperature_c", "precipitation", "runoff", "rain_shadow":
		return groupWeather
	case "eroded_elevation", "drainage_area", "soil_depth", "sediment_depth",
		"fluvial_erosion_km", "hillslope_change_km", "soil_change_km":
		return groupErosion
	case "elevation", "thickness", "oceanic_age", "orogeny_age", "uplift":
		return groupGeology
	}
	return groupOther
}

// attributeText returns a one-line explanation of an attribute and what to
// look for in an image of it. Both are empty for an attribute that needs no
// explanation.
func attributeText(name string) (summary, lookFor string) {
	switch name {
	case "fluvial_erosion_km":
		return "Cumulative lowering by river incision (stream power), in km. Positive is how far the surface was cut down; material redeposited nearby is not subtracted.",
			"Bright values trace the drainage network, strongest where discharge and slope are both large. Compare with drainage_area: the same area erodes more where the slope is steeper."

	case "drainage_area":
		return "Upstream land area at the sample, in km², including its own share. It is geometric area, not discharge: multiply by runoff for water volume.",
			"A branching network that grows downstream: small at headwaters, large at the outlets. It is 0 under the sea."

	case "subduction_uplift_budget_km":
		return "Cumulative elevation change from subduction uplift over the run, in km; positive is up. It is the actual change, after the elevation cap.",
			"Warm bands on the overriding side of subduction fronts, within the subduction distance."

	case "collision_uplift_budget_km":
		return "Cumulative elevation change from continental-collision surges, in km; positive is up.",
			"Concentrated at collision sutures and their surviving footprints."

	case "erosion_budget_km":
		return "Cumulative elevation change from the tectonic stage's continental erosion, in km; negative is down.",
			"Land, strongest where the tectonic stage left high ground. This is not the erosion module's erosion."

	case "ocean_dampening_budget_km":
		return "Cumulative elevation change from oceanic crust cooling and sinking, in km; usually negative.",
			"Old ocean floor far from a ridge, where it has had time to sink."

	case "trench_formation_budget_km":
		return "Cumulative elevation change from trench formation, in km; negative is down. It excludes later sediment filling.",
			"Narrow lows along subduction fronts."

	case "sediment_accretion_budget_km":
		return "Cumulative elevation change from filling existing trenches with sediment, in km; positive is up.",
			"Inside trenches that are no longer actively forming, where the low has partly filled."
	}
	return "", ""
}

// attributesOf lists the world's single-component float64 attributes with
// their finite range.
func attributesOf(w *yaee.World) []attributeInfo {
	var out []attributeInfo
	for _, a := range w.Attributes {
		if a.Type != yaee.Float64 || a.Components != 1 || len(a.Float64s) != w.NumSamples() {
			continue
		}
		info := attributeInfo{Name: a.Name, Unit: a.Unit, Group: attributeGroup(a.Name), Min: math.Inf(1), Max: math.Inf(-1)}
		info.Summary, info.LookFor = attributeText(a.Name)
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
