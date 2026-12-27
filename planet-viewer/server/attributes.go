// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/mattrcole/yaee"
)

// monthNames are the component names of a 12-component _monthly attribute,
// in component order: 0 is January and 11 is December.
var monthNames = []string{
	"Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
}

// unitConversion describes one display-only alternate unit for an attribute.
// The displayed value is value*Scale + Offset; the stored data, min/max, and
// mask normalization stay in the attribute's native Unit.
type unitConversion struct {
	Unit   string  `json:"unit"`
	Scale  float64 `json:"scale"`
	Offset float64 `json:"offset"`
}

// alternateUnitsForUnit returns the display-only alternate units for a native
// unit, or nil when there is none. Only affine conversions are offered.
func alternateUnitsForUnit(unit string) []unitConversion {
	switch unit {
	case "K":
		return []unitConversion{
			{Unit: "°C", Scale: 1.0, Offset: -273.15},
			{Unit: "°F", Scale: 1.8, Offset: -459.67},
		}
	case "°C":
		return []unitConversion{
			{Unit: "°F", Scale: 1.8, Offset: 32.0},
		}
	}
	return nil
}

// attributeInfo describes one per-sample attribute a client can draw in the
// mask channel: a scalar, or one of a 12-component _monthly attribute's
// monthly components.
type attributeInfo struct {
	Name string  `json:"name"`
	Unit string  `json:"unit"`
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
	// Log suggests a logarithmic scale, for attributes whose values span
	// orders of magnitude, such as drainage area.
	Log bool `json:"log"`
	// Components is the number of values per sample: 1 for a scalar, 12 for
	// a _monthly attribute.
	Components int `json:"components"`
	// ComponentNames names each component in index order. It is omitted for
	// a single-component attribute.
	ComponentNames []string `json:"component_names,omitempty"`
	// AlternateUnits lists display-only unit conversions, omitted when none.
	AlternateUnits []unitConversion `json:"alternate_units,omitempty"`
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

// weatherBases are the base variable names of the weather fields. A base
// appears bare through the server's derived names with one of the suffix
// families below.
var weatherBases = map[string]bool{
	"ps": true, "ts": true, "tas": true, "tos": true, "siconc": true,
	"sithick": true, "snd": true, "mrso": true, "pr": true, "evspsbl": true,
	"hfss": true, "hfls": true, "rsdt": true, "rsut": true, "rlut": true,
	"rsds": true, "rsus": true, "rlds": true, "rlus": true, "albedo": true,
	"mlotst": true, "co2": true, "ua": true, "va": true, "ta": true,
	"hus": true, "cl": true,
}

// weatherSuffixes are the derived-name suffixes of a weather variable, from
// longest to shortest so _lowest_monthly is not mistaken for _monthly.
var weatherSuffixes = []string{"_lowest_monthly", "_lowest_annual", "_monthly", "_annual"}

// weatherBase strips a weather derived-name suffix from name and reports
// whether it matched one.
func weatherBase(name string) (string, bool) {
	for _, suffix := range weatherSuffixes {
		if base, ok := strings.CutSuffix(name, suffix); ok {
			return base, true
		}
	}
	return "", false
}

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
	case "temperature_c", "precipitation", "precipitation_mm_per_year", "runoff", "rain_shadow":
		return groupWeather
	case "eroded_elevation", "drainage_area", "soil_depth", "sediment_depth",
		"fluvial_erosion_km", "hillslope_change_km", "soil_change_km":
		return groupErosion
	case "elevation", "thickness", "oceanic_age", "orogeny_age", "uplift":
		return groupGeology
	}
	if base, ok := weatherBase(name); ok && weatherBases[base] {
		return groupWeather
	}
	return groupOther
}

// weatherVariableText returns the summary and look-for text of a weather
// variable by its base name.
func weatherVariableText(base string) (summary, lookFor string) {
	switch base {
	case "ps":
		return "Surface atmospheric pressure, in Pa.",
			"Pressure centres: bright highs and dark lows; compare with precipitation for storm tracks."
	case "ts":
		return "Surface skin temperature, in K.",
			"Warm tropics and cold poles, with seasonal shifts across months."
	case "tas":
		return "Near-surface air temperature, in K.",
			"Warm tropics and cold poles; monthly components show the seasonal cycle."
	case "tos":
		return "Sea surface temperature, in K.",
			"Warm equatorial oceans and cold high latitudes, with the seasonal cycle over water."
	case "siconc":
		return "Sea ice concentration, 0 to 1.",
			"Ice caps at the poles, largest in the hemisphere's winter."
	case "sithick":
		return "Sea ice thickness, in m.",
			"Thickest ice in the cold polar interior, thinning toward the edge."
	case "snd":
		return "Snow depth, in m.",
			"Snow cover over high latitudes and mountains in winter."
	case "mrso":
		return "Total soil moisture, in m.",
			"Damp lowlands and storm belts; dry deserts and freezing ground stay low."
	case "pr":
		return "Precipitation rate, in kg/m²/s.",
			"Wet bands along the equator and mid-latitude storm tracks; dry subtropics."
	case "evspsbl":
		return "Evaporation, in kg/m²/s.",
			"Strongest over warm oceans and wet warm land."
	case "hfss":
		return "Surface upward sensible heat flux, in W/m².",
			"Heat leaving warm land and oceans, strongest in cold-air outbreaks."
	case "hfls":
		return "Surface upward latent heat flux, in W/m².",
			"Evaporation hotspots over warm, moist surfaces."
	case "rsdt":
		return "Top-of-atmosphere incoming shortwave radiation, in W/m².",
			"Brightest on the sunlit hemisphere, following the seasonal cycle."
	case "rsut":
		return "Top-of-atmosphere outgoing shortwave radiation, in W/m².",
			"Reflected sunlight, strongest over clouds and bright surfaces."
	case "rlut":
		return "Top-of-atmosphere outgoing longwave radiation, in W/m².",
			"High over warm cloud-free surfaces, low over cold high cloud."
	case "rsds":
		return "Surface downwelling shortwave radiation, in W/m².",
			"Daylit hemisphere, peaking in the summer subtropics."
	case "rsus":
		return "Surface upwelling shortwave radiation, in W/m².",
			"Reflected sunlight, strongest over snow and ice."
	case "rlds":
		return "Surface downwelling longwave radiation, in W/m².",
			"High over warm, moist or cloudy air."
	case "rlus":
		return "Surface upwelling longwave radiation, in W/m².",
			"Follows surface temperature, strongest in the warm tropics."
	case "albedo":
		return "Surface albedo, 0 to 1.",
			"Brightest over snow, ice, and bright deserts."
	case "mlotst":
		return "Ocean mixed layer depth, in m.",
			"Deepest in winter high latitudes and strong wind mixing."
	case "co2":
		return "Atmospheric CO2 concentration, in ppm.",
			"Large-scale gradients between sources and sinks."
	case "ua":
		return "Eastward wind, in m/s.",
			"Westerly mid-latitude jets and easterly tropical trade winds."
	case "va":
		return "Northward wind, in m/s.",
			"Meridional flow: poleward in warm sectors, equatorward behind fronts."
	case "ta":
		return "Air temperature, in K.",
			"Warm tropics and cold poles, with a seasonal cycle."
	case "hus":
		return "Specific humidity, in kg/kg.",
			"Moist tropics and wet storms; dry poles and high altitudes."
	case "cl":
		return "Cloud fraction, 0 to 1.",
			"Cloudy storm tracks and the intertropical convergence zone, clearer subtropics."
	}
	return "", ""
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

	case "temperature_c":
		return "Surface air temperature, in °C.",
			"Warm tropics and cold poles; the zero line marks freezing."
	case "precipitation":
		return "Relative precipitation, dimensionless; 1 is the world mean in the GCM artifact.",
			"Wet bands along the equator and mid-latitude storm tracks; dry subtropics."
	case "precipitation_mm_per_year":
		return "Precipitation, in mm per year.",
			"Wet bands along the equator and mid-latitude storm tracks; dry subtropics."
	case "runoff":
		return "Runoff relative to the land mean, dimensionless; land mean is 1. It is the multiplier erosion uses.",
			"Bright where rain is heavy or evaporation weak; dark in dry and cold interiors."
	case "rain_shadow":
		return "Rain shadow, 0 to 1: how strongly downwind drying suppresses precipitation.",
			"Strongest on the leeward side of mountain belts."
	}
	if base, ok := weatherBase(name); ok {
		return weatherVariableText(base)
	}
	return "", ""
}

// attributesOf lists the world's drawable float64 attributes with their
// finite range: every single-component attribute, and every 12-component
// attribute whose name ends in _monthly. The range and the log heuristic cover
// all components.
func attributesOf(w *yaee.World) []attributeInfo {
	var out []attributeInfo
	samples := w.NumSamples()
	for _, a := range w.Attributes {
		if a.Type != yaee.Float64 || a.Components < 1 || len(a.Float64s)%a.Components != 0 ||
			len(a.Float64s)/a.Components != samples {
			continue
		}
		if a.Components != 1 && !(a.Components == 12 && strings.HasSuffix(a.Name, "_monthly")) {
			continue
		}
		info := attributeInfo{
			Name:           a.Name,
			Unit:           a.Unit,
			Components:     a.Components,
			AlternateUnits: alternateUnitsForUnit(a.Unit),
			Group:          attributeGroup(a.Name),
			Min:            math.Inf(1),
			Max:            math.Inf(-1),
		}
		if a.Components == 12 {
			info.ComponentNames = monthNames
		}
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

// fieldRequest is one request for an attribute in the mask channel, and which
// of its components to draw.
type fieldRequest struct {
	Name      string
	Component int
	Log       bool
}

// fieldParam returns the field query parameter, if any, its component, and
// its scale. An unknown attribute, a malformed or out-of-range component, a
// component without field, or an unknown scale is an error.
func (s *server) fieldParam(r *http.Request) (fieldRequest, error) {
	query := r.URL.Query()
	values, present := query["field"]
	if !present {
		if _, hasComponent := query["component"]; hasComponent {
			return fieldRequest{}, fmt.Errorf("component needs field")
		}
		return fieldRequest{}, nil
	}
	if len(values) != 1 {
		return fieldRequest{}, fmt.Errorf("field must be given once, got %d values", len(values))
	}
	info, ok := s.attribute(values[0])
	if !ok {
		return fieldRequest{}, fmt.Errorf("no float64 attribute named %q", values[0])
	}
	component := 0
	if components, present := query["component"]; present {
		if len(components) != 1 {
			return fieldRequest{}, fmt.Errorf("component must be given once, got %d values", len(components))
		}
		parsed, err := strconv.Atoi(components[0])
		if err != nil {
			return fieldRequest{}, fmt.Errorf("component must be an integer, got %q", components[0])
		}
		if parsed < 0 || parsed >= info.Components {
			return fieldRequest{}, fmt.Errorf("component %d is out of range for %q: 0 to %d", parsed, info.Name, info.Components-1)
		}
		component = parsed
	}
	f := fieldRequest{Name: info.Name, Component: component, Log: info.Log}
	switch scale := query.Get("scale"); scale {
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
