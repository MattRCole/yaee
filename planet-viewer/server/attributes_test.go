// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// monthlyWorld builds the test world with a 12-component tas_monthly field,
// a 3-component vector, a 12-component non-monthly field, and a
// single-component precipitation field. tas_monthly at sample i and component
// c is i + 1000*c, so the components differ and the finite range is 0 to
// NumSamples()-1 + 11000.
func monthlyWorld(t *testing.T) *yaee.World {
	t.Helper()
	w := testWorld(t)
	samples := w.NumSamples()
	monthly := make([]float64, samples*12)
	for i := 0; i < samples; i++ {
		for c := 0; c < 12; c++ {
			monthly[i*12+c] = float64(i) + float64(c)*1000
		}
	}
	vector := make([]float64, samples*3)
	for i := 0; i < samples; i++ {
		vector[i*3], vector[i*3+1], vector[i*3+2] = 1, 2, 3
	}
	seasons := make([]float64, samples*12)
	for i := 0; i < samples; i++ {
		for c := 0; c < 12; c++ {
			seasons[i*12+c] = float64(c)
		}
	}
	precip := make([]float64, samples)
	tempC := make([]float64, samples)
	for i := range precip {
		precip[i] = float64(i) * 10
		tempC[i] = float64(i) - 10
	}
	w.Attributes = append(w.Attributes,
		yaee.Attribute{Name: "tas_monthly", Unit: "K", Type: yaee.Float64, Components: 12, Float64s: monthly},
		yaee.Attribute{Name: "wind", Unit: "m/s", Type: yaee.Float64, Components: 3, Float64s: vector},
		yaee.Attribute{Name: "seasons", Unit: "K", Type: yaee.Float64, Components: 12, Float64s: seasons},
		yaee.Attribute{Name: "precipitation_mm_per_year", Unit: "mm/yr", Type: yaee.Float64, Components: 1, Float64s: precip},
		yaee.Attribute{Name: "temperature_c", Unit: "°C", Type: yaee.Float64, Components: 1, Float64s: tempC},
	)
	return w
}

// monthlyServer packs monthlyWorld with one ocean-ridge layer, as testServer
// does.
func monthlyServer(t *testing.T) *server {
	t.Helper()
	var datafile bytes.Buffer
	if err := yaee.Write(&datafile, monthlyWorld(t)); err != nil {
		t.Fatal(err)
	}
	artifact := fengine.Artifact{
		World: datafile.Bytes(),
		Stack: []fengine.Layer{{Type: "ocean_ridge", Enabled: true, Weight: 1, Seed: 5}},
	}
	packed, err := artifact.Encode()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := fengine.Decode(packed)
	if err != nil {
		t.Fatal(err)
	}
	s, err := newServer(decoded, yaee.AttrElevation, 9, 64)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAttributeGroups(t *testing.T) {
	s := testServer(t)
	if len(s.attributes) == 0 {
		t.Fatal("the test world has no single-component float64 attributes")
	}
	for _, a := range s.attributes {
		if a.Group == "" {
			t.Errorf("attribute %q has no group", a.Name)
		}
	}
}

func TestAttributeGroupClassification(t *testing.T) {
	for name, want := range map[string]string{
		"elevation":                      groupGeology,
		"thickness":                      groupGeology,
		"oceanic_age":                    groupGeology,
		"orogeny_age":                    groupGeology,
		"uplift":                         groupGeology,
		"subduction_uplift_budget_km":    groupGeology,
		"sediment_accretion_budget_km":   groupGeology,
		"subduction_shortening_proxy_km": groupGeology,
		"subduction_proxy_availability":  groupGeology,
		"temperature_c":                  groupWeather,
		"precipitation":                  groupWeather,
		"precipitation_mm_per_year":      groupWeather,
		"runoff":                         groupWeather,
		"rain_shadow":                    groupWeather,
		"tas_monthly":                    groupWeather,
		"tas_annual":                     groupWeather,
		"pr_lowest_annual":               groupWeather,
		"ps_monthly":                     groupWeather,
		"rsds_annual":                    groupWeather,
		"ua_lowest_monthly":              groupWeather,
		"va_lowest_monthly":              groupWeather,
		"hus_lowest_monthly":             groupWeather,
		"cl_lowest_monthly":              groupWeather,
		"wind_monthly":                   groupOther,
		"foo_annual":                     groupOther,
		"eroded_elevation":               groupErosion,
		"drainage_area":                  groupErosion,
		"soil_depth":                     groupErosion,
		"sediment_depth":                 groupErosion,
		"fluvial_erosion_km":             groupErosion,
		"hillslope_change_km":            groupErosion,
		"soil_change_km":                 groupErosion,
		"plate":                          groupOther,
	} {
		if got := attributeGroup(name); got != want {
			t.Errorf("attributeGroup(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestWeatherGroupBases(t *testing.T) {
	for _, base := range []string{
		"ps", "ts", "tas", "tos", "siconc", "sithick", "snd", "mrso",
		"pr", "evspsbl", "hfss", "hfls", "rsdt", "rsut", "rlut", "rsds",
		"rsus", "rlds", "rlus", "albedo", "mlotst", "co2", "ua", "va",
		"ta", "hus", "cl",
	} {
		for _, suffix := range []string{"_annual", "_monthly", "_lowest_annual", "_lowest_monthly"} {
			name := base + suffix
			if got := attributeGroup(name); got != groupWeather {
				t.Errorf("attributeGroup(%q) = %q, want %q", name, got, groupWeather)
			}
		}
	}
}

func TestAttributeText(t *testing.T) {
	for _, name := range []string{
		"fluvial_erosion_km", "drainage_area",
		"subduction_uplift_budget_km", "collision_uplift_budget_km",
		"erosion_budget_km", "ocean_dampening_budget_km",
		"trench_formation_budget_km", "sediment_accretion_budget_km",
		"temperature_c", "precipitation", "precipitation_mm_per_year",
		"runoff",
		"tas_monthly", "tas_annual",
		"pr_monthly", "pr_annual",
		"ps_monthly", "ps_annual",
		"rsds_monthly", "rsds_annual",
		"ua_lowest_monthly", "va_lowest_monthly",
		"hus_lowest_monthly", "cl_lowest_monthly",
	} {
		summary, lookFor := attributeText(name)
		if summary == "" || lookFor == "" {
			t.Errorf("%s: summary %q, look for %q", name, summary, lookFor)
		}
	}
	if summary, _ := attributeText("plate"); summary != "" {
		t.Errorf("plate has a summary: %q", summary)
	}
}

func TestMetaMonthlyAttribute(t *testing.T) {
	s := monthlyServer(t)
	rec := get(t, s.handleMeta, "/meta")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	var body struct {
		Attributes []map[string]any `json:"attributes"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	byName := make(map[string]map[string]any, len(body.Attributes))
	for _, a := range body.Attributes {
		name, _ := a["name"].(string)
		byName[name] = a
	}

	tas, ok := byName["tas_monthly"]
	if !ok {
		t.Fatal("tas_monthly is absent from /meta")
	}
	if got := tas["components"]; got != float64(12) {
		t.Errorf("tas_monthly components = %v, want 12", got)
	}
	wantNames := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
	rawNames, ok := tas["component_names"].([]any)
	if !ok {
		t.Fatalf("tas_monthly component_names = %v, want a 12-element list", tas["component_names"])
	}
	if len(rawNames) != len(wantNames) {
		t.Fatalf("tas_monthly component_names = %v, want %v", rawNames, wantNames)
	}
	for i, want := range wantNames {
		if rawNames[i] != want {
			t.Errorf("tas_monthly component_names[%d] = %v, want %v", i, rawNames[i], want)
		}
	}
	if tas["group"] != groupWeather {
		t.Errorf("tas_monthly group = %v, want %q", tas["group"], groupWeather)
	}
	samples := s.env.World.NumSamples()
	wantMin := 0.0
	wantMax := float64(samples-1) + 11000
	if got := tas["min"]; got != wantMin {
		t.Errorf("tas_monthly min = %v, want %v", got, wantMin)
	}
	if got := tas["max"]; got != wantMax {
		t.Errorf("tas_monthly max = %v, want %v", got, wantMax)
	}

	elevation, ok := byName["elevation"]
	if !ok {
		t.Fatal("elevation is absent from /meta")
	}
	if got := elevation["components"]; got != float64(1) {
		t.Errorf("elevation components = %v, want 1", got)
	}
	if _, present := elevation["component_names"]; present {
		t.Errorf("elevation has component_names = %v, want it omitted", elevation["component_names"])
	}

	precip, ok := byName["precipitation_mm_per_year"]
	if !ok {
		t.Fatal("precipitation_mm_per_year is absent from /meta")
	}
	if precip["group"] != groupWeather {
		t.Errorf("precipitation_mm_per_year group = %v, want %q", precip["group"], groupWeather)
	}

	if _, present := byName["wind"]; present {
		t.Error("the 3-component wind vector is in /meta, want it excluded")
	}
	if _, present := byName["seasons"]; present {
		t.Error("the 12-component non-_monthly seasons attribute is in /meta, want it excluded")
	}
	checkAlternates := func(name string, want []map[string]any) {
		t.Helper()
		raw, ok := byName[name]["alternate_units"]
		if len(want) == 0 {
			if ok {
				t.Errorf("%s alternate_units = %v, want omitted", name, raw)
			}
			return
		}
		if !ok {
			t.Fatalf("%s has no alternate_units", name)
		}
		got, ok := raw.([]any)
		if !ok || len(got) != len(want) {
			t.Fatalf("%s alternate_units = %v, want %v", name, raw, want)
		}
		for i, wantEntry := range want {
			gotEntry, ok := got[i].(map[string]any)
			if !ok {
				t.Fatalf("%s alternate_units[%d] = %v", name, i, got[i])
			}
			for k, wantValue := range wantEntry {
				if gotEntry[k] != wantValue {
					t.Errorf("%s alternate_units[%d].%s = %v, want %v", name, i, k, gotEntry[k], wantValue)
				}
			}
		}
	}
	checkAlternates("tas_monthly", []map[string]any{
		{"unit": "°C", "scale": 1.0, "offset": -273.15},
		{"unit": "°F", "scale": 1.8, "offset": -459.67},
	})
	checkAlternates("temperature_c", []map[string]any{
		{"unit": "°F", "scale": 1.8, "offset": 32.0},
	})
	checkAlternates("elevation", nil)
	checkAlternates("precipitation_mm_per_year", nil)
}

func TestMonthlyFieldComponents(t *testing.T) {
	s := monthlyServer(t)
	const z, x, y, n = 1, 0, 0, 4
	side := n + 1
	count := side * side

	info, ok := s.attribute("tas_monthly")
	if !ok {
		t.Fatal("tas_monthly is not a listed attribute")
	}
	std, err := s.tile(z, x, y, n, "", "", 0, fieldRequest{Name: "tas_monthly"})
	if err != nil {
		t.Fatal(err)
	}
	one, err := s.tile(z, x, y, n, "", "", 0, fieldRequest{Name: "tas_monthly", Component: 1})
	if err != nil {
		t.Fatal(err)
	}
	mask0 := std[tileHeader+4*count : tileHeader+5*count]
	mask1 := one[tileHeader+4*count : tileHeader+5*count]
	if bytes.Equal(mask0, mask1) {
		t.Fatal("month 0 and month 1 gave the same mask, want them to differ")
	}

	rec0 := get(t, s.handleMask, "/mask/1/0/0?n=4&field=tas_monthly&component=0")
	rec1 := get(t, s.handleMask, "/mask/1/0/0?n=4&field=tas_monthly&component=1")
	for _, rec := range []*httptest.ResponseRecorder{rec0, rec1} {
		if rec.Code != http.StatusOK {
			t.Fatalf("mask status %d, body %q", rec.Code, rec.Body.String())
		}
	}
	if !bytes.Equal(rec0.Body.Bytes()[maskHeader:], mask0) {
		t.Error("component=0 mask differs from the default component's tile mask")
	}
	if !bytes.Equal(rec1.Body.Bytes()[maskHeader:], mask1) {
		t.Error("component=1 mask differs from the tile mask")
	}

	world := s.env.World
	attr := world.Attribute("tas_monthly")
	box := boxOf(z, x, y)
	latStep := (box.lat1 - box.lat0) / float64(n)
	lonStep := (box.lon1 - box.lon0) / float64(n)
	// The selected component's own range, to prove normalization does not use it.
	comp1Min, comp1Max := math.Inf(1), math.Inf(-1)
	for i := 0; i < world.NumSamples(); i++ {
		v := attr.Float64s[i*12+1]
		comp1Min = math.Min(comp1Min, v)
		comp1Max = math.Max(comp1Max, v)
	}
	ownRange := info
	ownRange.Min, ownRange.Max = comp1Min, comp1Max
	differedFromOwnRange := false
	for row := 0; row < side; row++ {
		lat := box.lat0 + float64(row)*latStep
		for col := 0; col < side; col++ {
			lon := box.lon0 + float64(col)*lonStep
			corners, weights := s.env.SampleWeights(direction(lat, lon))
			v0, v1 := 0.0, 0.0
			for i, corner := range corners {
				v0 += weights[i] * attr.Float64s[int(corner)*12+0]
				v1 += weights[i] * attr.Float64s[int(corner)*12+1]
			}
			idx := row*side + col
			if want := info.Byte(v0, info.Log); mask0[idx] != want {
				t.Fatalf("component 0 at %d: mask %d, want %d", idx, mask0[idx], want)
			}
			if want := info.Byte(v1, info.Log); mask1[idx] != want {
				t.Fatalf("component 1 at %d: mask %d, want %d", idx, mask1[idx], want)
			}
			if ownRange.Byte(v1, info.Log) != mask1[idx] {
				differedFromOwnRange = true
			}
		}
	}
	if !differedFromOwnRange {
		t.Error("component 1's mask matched its own range, want the overall range to normalize it")
	}
}
