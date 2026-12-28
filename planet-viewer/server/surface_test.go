// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/feature-engine/layers"
)

// surfaceClimateFor returns a climate summary directly, without going through
// a world.
func surfaceClimateFor(tAnn, tWarm, pAnn, tBio float64) SurfaceClimate {
	return SurfaceClimate{TAnn: tAnn, TWarm: tWarm, PAnn: pAnn, TBio: tBio}
}

// climateForTargetAI returns a climate whose aridity index is approximately
// ai, for the given T_ann, T_warm and T_bio.
func climateForTargetAI(tAnn, tWarm, tBio, ai float64, p SurfaceParams) SurfaceClimate {
	pet := p.PetCoefficientMmPerC * tBio
	if pet < 1 {
		pet = 1
	}
	return SurfaceClimate{TAnn: tAnn, TWarm: tWarm, PAnn: ai * pet, TBio: tBio}
}

func TestDefaultSurfaceParams(t *testing.T) {
	p := DefaultSurfaceParams()
	if p.IceMaxWarmMonthC != 0 ||
		p.TundraMaxWarmMonthC != 10 ||
		p.AlpineMinElevationKm != 3.5 ||
		p.DesertMaxAridityIndex != 0.2 ||
		p.ShrublandMaxAridityIndex != 0.5 ||
		p.BorealMaxAnnualTemperatureC != 5 ||
		p.TropicalMinWarmMonthC != 20 ||
		p.ForestMinAridityIndex != 1.0 ||
		p.PetCoefficientMmPerC != 58.93 ||
		p.RiverMinDrainageKm2 != 10000 ||
		p.LakeMinDepthKm != 0.01 {
		t.Fatalf("DefaultSurfaceParams() = %+v", p)
	}
}

func TestSurfaceAllClassesAndPalette(t *testing.T) {
	p := DefaultSurfaceParams()
	warmWet := climateForTargetAI(25, 25, 25, 2, p)
	cases := []struct {
		name        string
		h           float64
		lake        float64
		hasLake     bool
		drainage    float64
		hasDrainage bool
		climate     SurfaceClimate
		wantClass   string
		wantColor   [3]uint8
	}{
		{"ocean", -1, 0, false, 0, false, warmWet, classOcean, [3]uint8{22, 85, 134}},
		{"ice", 0.5, 0, false, 0, false, climateForTargetAI(-20, -10, 0, 2, p), classIce, [3]uint8{236, 240, 245}},
		{"lake", 0.5, 0.02, true, 0, false, warmWet, classLake, [3]uint8{43, 111, 165}},
		{"river", 0.5, 0, false, 20000, true, warmWet, classRiver, [3]uint8{60, 137, 188}},
		{"tundra", 0.5, 0, false, 0, false, climateForTargetAI(-5, 4, 4, 2, p), classTundra, [3]uint8{154, 150, 122}},
		{"alpine", 3.5, 0, false, 0, false, warmWet, classAlpine, [3]uint8{148, 141, 130}},
		{"desert", 0.5, 0, false, 0, false, climateForTargetAI(25, 25, 25, 0.1, p), classDesert, [3]uint8{214, 183, 121}},
		{"shrubland", 0.5, 0, false, 0, false, climateForTargetAI(25, 25, 25, 0.3, p), classShrubland, [3]uint8{181, 163, 106}},
		{"savanna", 0.5, 0, false, 0, false, climateForTargetAI(25, 25, 25, 0.7, p), classSavanna, [3]uint8{171, 155, 76}},
		{"temperate_grassland", 0.5, 0, false, 0, false, climateForTargetAI(10, 15, 10, 0.7, p), classTemperateGrassland, [3]uint8{143, 160, 82}},
		{"boreal_forest", 0.5, 0, false, 0, false, climateForTargetAI(0, 10, 0, 0.7, p), classBorealForest, [3]uint8{45, 92, 62}},
		{"temperate_forest", 0.5, 0, false, 0, false, climateForTargetAI(10, 15, 10, 1.5, p), classTemperateForest, [3]uint8{56, 120, 58}},
		{"tropical_forest", 0.5, 0, false, 0, false, warmWet, classTropicalForest, [3]uint8{27, 104, 46}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gotClass := p.Classify(tc.h, tc.lake, tc.hasLake, tc.drainage, tc.hasDrainage, tc.climate)
			if gotClass != tc.wantClass {
				t.Errorf("Classify = %q, want %q", gotClass, tc.wantClass)
			}
			gotColor := p.Color(tc.h, tc.lake, tc.hasLake, tc.drainage, tc.hasDrainage, tc.climate)
			if gotColor != tc.wantColor {
				t.Errorf("Color = %v, want %v", gotColor, tc.wantColor)
			}
		})
	}
}

func TestSurfacePaletteValues(t *testing.T) {
	want := []struct {
		name  string
		label string
		color [3]uint8
	}{
		{classOcean, "Ocean", [3]uint8{26, 102, 148}},
		{classIce, "Ice", [3]uint8{236, 240, 245}},
		{classLake, "Lake", [3]uint8{43, 111, 165}},
		{classRiver, "River", [3]uint8{60, 137, 188}},
		{classTundra, "Tundra", [3]uint8{154, 150, 122}},
		{classAlpine, "Alpine / bare rock", [3]uint8{148, 141, 130}},
		{classDesert, "Desert", [3]uint8{214, 183, 121}},
		{classShrubland, "Shrubland", [3]uint8{181, 163, 106}},
		{classSavanna, "Savanna", [3]uint8{171, 155, 76}},
		{classTemperateGrassland, "Temperate grassland", [3]uint8{143, 160, 82}},
		{classBorealForest, "Boreal forest", [3]uint8{45, 92, 62}},
		{classTemperateForest, "Temperate forest", [3]uint8{56, 120, 58}},
		{classTropicalForest, "Tropical forest", [3]uint8{27, 104, 46}},
	}
	if len(surfaceClasses) != len(want) {
		t.Fatalf("surfaceClasses has %d entries, want %d", len(surfaceClasses), len(want))
	}
	for i, w := range want {
		got := surfaceClasses[i]
		if got.Name != w.name || got.Label != w.label || got.Color != w.color {
			t.Errorf("surfaceClasses[%d] = %+v, want %+v", i, got, surfaceClass{Name: w.name, Label: w.label, Color: w.color})
		}
		if got := classColor(w.name); got != w.color {
			t.Errorf("classColor(%q) = %v, want %v", w.name, got, w.color)
		}
	}
}

func TestOceanRamp(t *testing.T) {
	stops := []struct {
		h    float64
		want [3]uint8
	}{
		{-10, [3]uint8{6, 24, 64}},
		{-6, [3]uint8{6, 24, 64}},
		{-4.5, [3]uint8{10, 38, 85}},
		{-3, [3]uint8{13, 52, 105}},
		{-1.5, [3]uint8{20, 77, 127}},
		{0, [3]uint8{26, 102, 148}},
	}
	for _, tc := range stops {
		if got := oceanColor(tc.h); got != tc.want {
			t.Errorf("oceanColor(%v) = %v, want %v", tc.h, got, tc.want)
		}
	}
	if len(surfaceOceanStops) != 3 ||
		surfaceOceanStops[0] != (oceanStop{HeightKm: -6, Color: [3]uint8{6, 24, 64}}) ||
		surfaceOceanStops[1] != (oceanStop{HeightKm: -3, Color: [3]uint8{13, 52, 105}}) ||
		surfaceOceanStops[2] != (oceanStop{HeightKm: 0, Color: [3]uint8{26, 102, 148}}) {
		t.Errorf("surfaceOceanStops = %+v", surfaceOceanStops)
	}
}

func TestSurfaceThresholdBoundaries(t *testing.T) {
	p := DefaultSurfaceParams()
	base := climateForTargetAI(10, 15, 10, 2, p) // temperate forest
	check := func(name string, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}

	// Ocean: h <= 0, first rule.
	check("ocean at h=0", p.Classify(0, 0, false, 0, false, base), classOcean)
	check("land at h>0", p.Classify(0.0001, 0, false, 0, false, base), classTemperateForest)

	// Ice: T_warm <= 0.
	check("ice at T_warm=0", p.Classify(0.5, 0, false, 0, false, surfaceClimateFor(-5, 0, 1000, 0)), classIce)
	check("not ice above T_warm=0", p.Classify(0.5, 0, false, 0, false, surfaceClimateFor(0.0001, 0.0001, 1000, 0.0001)), classTundra)

	// Lake: present and lake_depth >= 0.01.
	check("lake at 0.01", p.Classify(0.5, 0.01, true, 0, false, base), classLake)
	check("not lake below 0.01", p.Classify(0.5, 0.009999, true, 0, false, base), classTemperateForest)
	check("not lake when absent", p.Classify(0.5, 1, false, 0, false, base), classTemperateForest)

	// River: present and drainage_area >= 10000.
	check("river at 10000", p.Classify(0.5, 0, false, 10000, true, base), classRiver)
	check("not river below 10000", p.Classify(0.5, 0, false, 9999.999, true, base), classTemperateForest)
	check("not river when absent", p.Classify(0.5, 0, false, 50000, false, base), classTemperateForest)

	// Tundra: T_warm < 10.
	check("tundra below 10", p.Classify(0.5, 0, false, 0, false, climateForTargetAI(-5, 9.999, 4, 2, p)), classTundra)
	check("not tundra at 10", p.Classify(0.5, 0, false, 0, false, climateForTargetAI(10, 10, 10, 2, p)), classTemperateForest)

	// Alpine: h >= 3.5.
	check("alpine at 3.5", p.Classify(3.5, 0, false, 0, false, base), classAlpine)
	check("not alpine below 3.5", p.Classify(3.499, 0, false, 0, false, base), classTemperateForest)

	// Desert and shrubland aridity boundaries.
	ai := func(v float64) SurfaceClimate { return climateForTargetAI(10, 15, 10, v, p) }
	check("desert below 0.2", p.Classify(0.5, 0, false, 0, false, ai(0.199)), classDesert)
	check("shrubland at 0.2", p.Classify(0.5, 0, false, 0, false, ai(0.2)), classShrubland)
	check("shrubland below 0.5", p.Classify(0.5, 0, false, 0, false, ai(0.499)), classShrubland)
	check("not shrubland at 0.5", p.Classify(0.5, 0, false, 0, false, ai(0.5)), classTemperateGrassland)

	// Boreal: T_ann < 5, after aridity >= 0.5.
	check("boreal below T_ann=5", p.Classify(0.5, 0, false, 0, false, climateForTargetAI(4.999, 15, 10, 0.6, p)), classBorealForest)
	check("not boreal at T_ann=5", p.Classify(0.5, 0, false, 0, false, climateForTargetAI(5, 15, 10, 0.6, p)), classTemperateGrassland)

	// Tropical forest, savanna, temperate forest and grassland boundaries.
	check("tropical at T_warm=20 AI=1", p.Classify(0.5, 0, false, 0, false, climateForTargetAI(10, 20, 10, 1.0, p)), classTropicalForest)
	check("savanna at T_warm=20 AI<1", p.Classify(0.5, 0, false, 0, false, climateForTargetAI(10, 20, 10, 0.999, p)), classSavanna)
	check("savanna above 20 AI<1", p.Classify(0.5, 0, false, 0, false, climateForTargetAI(10, 25, 10, 0.5, p)), classSavanna)
	check("temperate forest at T_warm<20 AI=1", p.Classify(0.5, 0, false, 0, false, climateForTargetAI(10, 19.999, 10, 1.0, p)), classTemperateForest)
	check("temperate grassland otherwise", p.Classify(0.5, 0, false, 0, false, climateForTargetAI(10, 15, 10, 0.999, p)), classTemperateGrassland)
}

func TestSurfaceRulePrecedence(t *testing.T) {
	p := DefaultSurfaceParams()
	cases := []struct {
		name        string
		h           float64
		lake        float64
		hasLake     bool
		drainage    float64
		hasDrainage bool
		climate     SurfaceClimate
		want        string
	}{
		{"ocean beats ice, lake, river", -2, 1, true, 1e6, true, climateForTargetAI(-50, -50, -50, 0, p), classOcean},
		{"ice beats lake and river", 5, 1, true, 1e6, true, surfaceClimateFor(-50, 0, 0, 0), classIce},
		{"lake beats river and tundra", 5, 0.02, true, 1e6, true, climateForTargetAI(-20, 1, 1, 2, p), classLake},
		{"river beats tundra and alpine", 5, 0, false, 20000, true, climateForTargetAI(-20, 1, 1, 2, p), classRiver},
		{"tundra beats alpine and desert", 5, 0, false, 0, false, climateForTargetAI(-20, 4, 4, 0, p), classTundra},
		{"alpine beats desert", 5, 0, false, 0, false, climateForTargetAI(-20, 15, 4, 0, p), classAlpine},
		{"desert beats boreal", 0.5, 0, false, 0, false, climateForTargetAI(0, 15, 10, 0.1, p), classDesert},
		{"boreal beats tropical", 0.5, 0, false, 0, false, climateForTargetAI(4, 25, 4, 2, p), classBorealForest},
		{"tropical beats savanna", 0.5, 0, false, 0, false, climateForTargetAI(25, 25, 25, 1, p), classTropicalForest},
		{"savanna beats temperate forest", 0.5, 0, false, 0, false, climateForTargetAI(25, 25, 25, 0.999, p), classSavanna},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := p.Classify(tc.h, tc.lake, tc.hasLake, tc.drainage, tc.hasDrainage, tc.climate); got != tc.want {
				t.Errorf("Classify = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSurfaceMonthlySummary(t *testing.T) {
	// Temperatures in °C by month, with months below 0 and above 30 to test
	// clamping.
	tC := [12]float64{-10, -5, 0, 10, 20, 30, 35, 25, 15, 5, -1, -8}
	var tasK [12]float64
	for m := range tC {
		tasK[m] = tC[m] + 273.15
	}
	var prRate [12]float64
	for m := range prRate {
		prRate[m] = float64(m+1) * 1e-5
	}
	got := summarizeMonthlyValues(tasK, prRate)

	wantTAnn, wantTWarm, wantPAnn, wantTBio := 0.0, math.Inf(-1), 0.0, 0.0
	for m := 0; m < 12; m++ {
		wantTAnn += tasK[m] - 273.15
		wantTWarm = math.Max(wantTWarm, tasK[m]-273.15)
		wantPAnn += prRate[m] * 86400 * 30
		wantTBio += math.Min(30, math.Max(0, tasK[m]-273.15))
	}
	wantTAnn /= 12
	wantTBio /= 12
	check := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	check("TAnn", got.TAnn, wantTAnn)
	check("TWarm", got.TWarm, wantTWarm)
	check("PAnn", got.PAnn, wantPAnn)
	check("TBio", got.TBio, wantTBio)
	if got.TWarm != 35 {
		t.Errorf("TWarm = %v, want 35", got.TWarm)
	}
	if got.TBio >= 30 {
		t.Errorf("TBio = %v, want the 35 °C month clamped so TBio < 30", got.TBio)
	}
	if got.TBio <= 0 {
		t.Errorf("TBio = %v, want the subzero months clamped to 0", got.TBio)
	}
}

func TestSurfaceMonthlyAndAnnualEquivalence(t *testing.T) {
	p := DefaultSurfaceParams()
	const temperatureC = 12.5
	const precipitation = 850.0
	var tasK, prRate [12]float64
	for m := 0; m < 12; m++ {
		tasK[m] = temperatureC + 273.15
		prRate[m] = precipitation / 12 / 86400 / 30
	}
	monthly := summarizeMonthlyValues(tasK, prRate)
	annual := summarizeAnnualValues(temperatureC, precipitation)
	check := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: monthly %v, annual %v", name, got, want)
		}
	}
	check("TAnn", monthly.TAnn, annual.TAnn)
	check("TWarm", monthly.TWarm, annual.TWarm)
	check("PAnn", monthly.PAnn, annual.PAnn)
	check("TBio", monthly.TBio, annual.TBio)
	if got, want := p.Color(0.5, 0, false, 0, false, monthly), p.Color(0.5, 0, false, 0, false, annual); got != want {
		t.Errorf("monthly color %v, annual color %v", got, want)
	}
}

func TestSurfaceNonFinite(t *testing.T) {
	p := DefaultSurfaceParams()
	base := climateForTargetAI(25, 25, 25, 2, p)
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		climates := []SurfaceClimate{
			{TAnn: bad, TWarm: base.TWarm, PAnn: base.PAnn, TBio: base.TBio},
			{TAnn: base.TAnn, TWarm: bad, PAnn: base.PAnn, TBio: base.TBio},
			{TAnn: base.TAnn, TWarm: base.TWarm, PAnn: bad, TBio: base.TBio},
			{TAnn: base.TAnn, TWarm: base.TWarm, PAnn: base.PAnn, TBio: bad},
		}
		for i, c := range climates {
			if got := p.Color(0.5, 0, false, 0, false, c); got != ([3]uint8{}) {
				t.Errorf("non-finite climate %d (%v): Color = %v, want black", i, bad, got)
			}
		}
	}

	// A non-finite optional hydrology value does not trigger its class.
	if got := p.Classify(0.5, math.NaN(), true, math.Inf(1), true, base); got != classTropicalForest {
		t.Errorf("non-finite hydrology: Classify = %q, want %q", got, classTropicalForest)
	}
	// Absent optional hydrology never triggers lake or river.
	if got := p.Classify(0.5, 1, false, 1e9, false, base); got != classTropicalForest {
		t.Errorf("absent hydrology: Classify = %q, want %q", got, classTropicalForest)
	}
}

// surfaceTestWorld builds the test world with a constant elevation and the
// given extra attributes.
func surfaceTestWorld(t *testing.T, elevation float64, attrs ...yaee.Attribute) *yaee.World {
	t.Helper()
	w := testWorld(t)
	elev := w.Attribute(yaee.AttrElevation)
	for i := range elev.Float64s {
		elev.Float64s[i] = elevation
	}
	w.Attributes = append(w.Attributes, attrs...)
	return w
}

// surfaceServer packs a world with an empty layer stack, so a vertex's height
// is exactly its smoothed elevation attribute.
func surfaceServer(t *testing.T, w *yaee.World) *server {
	t.Helper()
	var datafile bytes.Buffer
	if err := yaee.Write(&datafile, w); err != nil {
		t.Fatal(err)
	}
	artifact := fengine.Artifact{World: datafile.Bytes(), Stack: []fengine.Layer{}}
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

func constantFloatAttr(name, unit string, components, samples int, value float64) yaee.Attribute {
	values := make([]float64, samples*components)
	for i := range values {
		values[i] = value
	}
	return yaee.Attribute{Name: name, Unit: unit, Type: yaee.Float64, Components: components, Float64s: values}
}

func monthlyClimateAttrs(temperatureC, precipitationMMPerYear float64, samples int) []yaee.Attribute {
	tas := make([]float64, samples*12)
	pr := make([]float64, samples*12)
	for i := 0; i < samples; i++ {
		for m := 0; m < 12; m++ {
			tas[i*12+m] = temperatureC + 273.15
			pr[i*12+m] = precipitationMMPerYear / 12 / 86400 / 30
		}
	}
	return []yaee.Attribute{
		{Name: attrTasMonthly, Unit: "K", Type: yaee.Float64, Components: 12, Float64s: tas},
		{Name: attrPrMonthly, Unit: "kg m-2 s-1", Type: yaee.Float64, Components: 12, Float64s: pr},
	}
}

func annualClimateAttrs(temperatureC, precipitationMMPerYear float64, samples int) []yaee.Attribute {
	return []yaee.Attribute{
		constantFloatAttr(attrTemperatureC, "°C", 1, samples, temperatureC),
		constantFloatAttr(attrPrecipitationMMYear, "mm/yr", 1, samples, precipitationMMPerYear),
	}
}

func TestMetaSurfaceAbsent(t *testing.T) {
	s := testServer(t) // no climate attributes
	rec := get(t, s.handleMeta, "/meta")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	var body struct {
		Surface map[string]json.RawMessage `json:"surface"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Surface) != 3 {
		t.Fatalf("surface has %d members, want only available, missing, inputs: %s", len(body.Surface), rec.Body.String())
	}
	var available bool
	if err := json.Unmarshal(body.Surface["available"], &available); err != nil || available {
		t.Errorf("available = %s, want false", body.Surface["available"])
	}
	var missing []string
	if err := json.Unmarshal(body.Surface["missing"], &missing); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(missing, []string{attrTasMonthly, attrPrMonthly}) {
		t.Errorf("missing = %v, want [%s %s]", missing, attrTasMonthly, attrPrMonthly)
	}
	var inputs []string
	if err := json.Unmarshal(body.Surface["inputs"], &inputs); err != nil {
		t.Fatal(err)
	}
	if len(inputs) != 0 {
		t.Errorf("inputs = %v, want []", inputs)
	}
	if strings.Contains(rec.Body.String(), `"classes"`) ||
		strings.Contains(rec.Body.String(), `"ocean_stops"`) ||
		strings.Contains(rec.Body.String(), `"thresholds"`) {
		t.Errorf("unavailable surface should omit classes, ocean_stops, thresholds: %s", rec.Body.String())
	}
}

func TestMetaSurfaceMonthly(t *testing.T) {
	w := testWorld(t)
	samples := w.NumSamples()
	attrs := monthlyClimateAttrs(25, 31104, samples)
	attrs = append(attrs,
		constantFloatAttr(attrLakeDepth, "km", 1, samples, 0.02),
		constantFloatAttr(attrDrainageArea, "km²", 1, samples, 20000),
	)
	s := surfaceServer(t, surfaceTestWorld(t, 0.2, attrs...))
	rec := get(t, s.handleMeta, "/meta")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	var body struct {
		Surface struct {
			Available           bool               `json:"available"`
			Missing             []string           `json:"missing"`
			Summary             string             `json:"summary"`
			LookFor             string             `json:"look_for"`
			Inputs              []string           `json:"inputs"`
			Classes             []surfaceClass     `json:"classes"`
			OceanStops          []oceanStop        `json:"ocean_stops"`
			Thresholds          map[string]float64 `json:"thresholds"`
			RiverMinDrainageKm2 float64            `json:"river_min_drainage_km2"`
			LakeMinDepthKm      float64            `json:"lake_min_depth_km"`
		} `json:"surface"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	got := body.Surface
	if !got.Available {
		t.Fatal("available = false, want true")
	}
	if got.Missing == nil || len(got.Missing) != 0 {
		t.Errorf("missing = %v, want []", got.Missing)
	}
	if got.Summary != surfaceSummary {
		t.Errorf("summary = %q, want %q", got.Summary, surfaceSummary)
	}
	if got.LookFor != surfaceLookFor {
		t.Errorf("look_for = %q, want %q", got.LookFor, surfaceLookFor)
	}
	wantInputs := []string{attrTasMonthly, attrPrMonthly, attrLakeDepth, attrDrainageArea}
	if !reflect.DeepEqual(got.Inputs, wantInputs) {
		t.Errorf("inputs = %v, want %v", got.Inputs, wantInputs)
	}
	if !reflect.DeepEqual(got.Classes, surfaceClasses) {
		t.Errorf("classes = %+v, want %+v", got.Classes, surfaceClasses)
	}
	if !reflect.DeepEqual(got.OceanStops, surfaceOceanStops) {
		t.Errorf("ocean_stops = %+v, want %+v", got.OceanStops, surfaceOceanStops)
	}
	wantThresholds := map[string]float64{
		"ice_max_warm_month_c":            0,
		"tundra_max_warm_month_c":         10,
		"alpine_min_elevation_km":         3.5,
		"desert_max_aridity_index":        0.2,
		"shrubland_max_aridity_index":     0.5,
		"boreal_max_annual_temperature_c": 5,
		"tropical_min_warm_month_c":       20,
		"forest_min_aridity_index":        1.0,
		"pet_coefficient_mm_per_c":        58.93,
	}
	if !reflect.DeepEqual(got.Thresholds, wantThresholds) {
		t.Errorf("thresholds = %v, want %v", got.Thresholds, wantThresholds)
	}
	if got.RiverMinDrainageKm2 != 10000 {
		t.Errorf("river_min_drainage_km2 = %v, want 10000", got.RiverMinDrainageKm2)
	}
	if got.LakeMinDepthKm != 0.01 {
		t.Errorf("lake_min_depth_km = %v, want 0.01", got.LakeMinDepthKm)
	}
	if !strings.Contains(rec.Body.String(), `"missing":[]`) ||
		!strings.Contains(rec.Body.String(), `"inputs":["tas_monthly","pr_monthly","lake_depth","drainage_area"]`) {
		t.Errorf("surface JSON has unexpected missing/inputs encoding: %s", rec.Body.String())
	}
}

func TestMetaSurfaceAnnualFallback(t *testing.T) {
	w := testWorld(t)
	samples := w.NumSamples()
	attrs := annualClimateAttrs(20, 2000, samples)
	attrs = append(attrs, constantFloatAttr(attrDrainageArea, "km²", 1, samples, 100))
	s := surfaceServer(t, surfaceTestWorld(t, 0.2, attrs...))
	rec := get(t, s.handleMeta, "/meta")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	var body struct {
		Surface struct {
			Available bool     `json:"available"`
			Inputs    []string `json:"inputs"`
		} `json:"surface"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.Surface.Available {
		t.Fatal("available = false, want true")
	}
	want := []string{attrTemperatureC, attrPrecipitationMMYear, attrDrainageArea}
	if !reflect.DeepEqual(body.Surface.Inputs, want) {
		t.Errorf("inputs = %v, want %v", body.Surface.Inputs, want)
	}
}

func TestMetaSurfacePrefersMonthly(t *testing.T) {
	w := testWorld(t)
	samples := w.NumSamples()
	attrs := append(monthlyClimateAttrs(25, 31104, samples), annualClimateAttrs(-20, 10, samples)...)
	s := surfaceServer(t, surfaceTestWorld(t, 0.2, attrs...))
	rec := get(t, s.handleMeta, "/meta")
	var body struct {
		Surface struct {
			Inputs []string `json:"inputs"`
		} `json:"surface"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := []string{attrTasMonthly, attrPrMonthly}
	if !reflect.DeepEqual(body.Surface.Inputs, want) {
		t.Errorf("inputs = %v, want %v", body.Surface.Inputs, want)
	}
}

func TestSurfaceEndpointHeaderAndKnownColors(t *testing.T) {
	w := testWorld(t)
	s := surfaceServer(t, surfaceTestWorld(t, 0.2, monthlyClimateAttrs(25, 31104, w.NumSamples())...))

	const z, x, y, n = 1, 0, 0, 4
	rec := get(t, s.handleSurface, "/surface/1/0/0?n=4")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/octet-stream" {
		t.Errorf("Content-Type = %q, want application/octet-stream", got)
	}
	data := rec.Body.Bytes()
	if string(data[0:4]) != surfaceMagic {
		t.Errorf("magic = %q, want %q", data[0:4], surfaceMagic)
	}
	if got := binary.LittleEndian.Uint16(data[4:]); got != surfaceVersion {
		t.Errorf("version = %d, want %d", got, surfaceVersion)
	}
	if got := binary.LittleEndian.Uint16(data[6:]); got != z {
		t.Errorf("z = %d, want %d", got, z)
	}
	if got := binary.LittleEndian.Uint32(data[8:]); got != x {
		t.Errorf("x = %d, want %d", got, x)
	}
	if got := binary.LittleEndian.Uint32(data[12:]); got != y {
		t.Errorf("y = %d, want %d", got, y)
	}
	if got := binary.LittleEndian.Uint32(data[16:]); got != n {
		t.Errorf("n = %d, want %d", got, n)
	}
	box := wantTile(z, x, y)
	for i, want := range []float64{box.lat0, box.lon0, box.lat1, box.lon1} {
		got := math.Float32frombits(binary.LittleEndian.Uint32(data[20+4*i:]))
		if math.Abs(float64(got)-want) > 1e-3 {
			t.Errorf("bounds[%d] = %v, want %v", i, got, want)
		}
	}
	side := n + 1
	if want := surfaceHeader + 3*side*side; len(data) != want {
		t.Fatalf("response is %d bytes, want %d", len(data), want)
	}
	want := [3]uint8{27, 104, 46} // tropical_forest
	for i := 0; i < side*side; i++ {
		got := [3]uint8{data[surfaceHeader+3*i], data[surfaceHeader+3*i+1], data[surfaceHeader+3*i+2]}
		if got != want {
			t.Fatalf("pixel %d = %v, want %v", i, got, want)
		}
	}
}

// TestSurfaceEndpointOrientation varies annual temperature with latitude and
// longitude, so every vertex of the tile has a predictable class, and checks
// every pixel against the spec's row-major, south-to-north, west-to-east
// orientation.
func TestSurfaceEndpointOrientation(t *testing.T) {
	w := testWorld(t)
	samples := w.NumSamples()
	elev := w.Attribute(yaee.AttrElevation)
	temp := make([]float64, samples)
	precip := make([]float64, samples)
	for i, p := range w.Positions {
		elev.Float64s[i] = 0.2
		// Cold toward the south pole, warm toward the north, and varying
		// across longitude so both row and column order are checked. The
		// range stays inside the 0..30 °C biotemperature clamp.
		temp[i] = 12 + 10*p[2] + 5*p[0]
		precip[i] = 1500
	}
	w.Attributes = append(w.Attributes,
		yaee.Attribute{Name: attrTemperatureC, Unit: "°C", Type: yaee.Float64, Components: 1, Float64s: temp},
		yaee.Attribute{Name: attrPrecipitationMMYear, Unit: "mm/yr", Type: yaee.Float64, Components: 1, Float64s: precip},
	)
	s := surfaceServer(t, w)

	const z, x, y, n = 0, 0, 0, 8
	rec := get(t, s.handleSurface, "/surface/0/0/0?n=8")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %q", rec.Code, rec.Body.String())
	}
	data := rec.Body.Bytes()
	side := n + 1
	box := boxOf(z, x, y)
	latStep := (box.lat1 - box.lat0) / float64(n)
	lonStep := (box.lon1 - box.lon0) / float64(n)
	distinct := map[[3]uint8]bool{}
	for row := 0; row < side; row++ {
		lat := box.lat0 + float64(row)*latStep
		for col := 0; col < side; col++ {
			lon := box.lon0 + float64(col)*lonStep
			p := direction(lat, lon)
			corners, weights := s.env.SampleWeights(p)
			tv, pv := 0.0, 0.0
			for i, corner := range corners {
				tv += weights[i] * temp[corner]
				pv += weights[i] * precip[corner]
			}
			base, ok := layers.SmoothScalar(s.env, p, s.heightAttr)
			if !ok {
				t.Fatalf("world has no %s attribute", s.heightAttr)
			}
			dz := s.composer().Z(fengine.Query{Point: fengine.Point{P: p}, SpacingKm: latStep * math.Pi / 180 * s.radius}, s.env)
			// Interpolating the per-sample summaries and deriving from the
			// interpolated annual values agree because the test climate stays
			// inside the biotemperature clamp.
			climate := summarizeAnnualValues(tv, pv)
			want := s.surface.params.Color(base+dz, 0, false, 0, false, climate)
			offset := surfaceHeader + 3*(row*side+col)
			got := [3]uint8{data[offset], data[offset+1], data[offset+2]}
			if got != want {
				t.Fatalf("vertex (%d, %d) lat %v lon %v: pixel %v, want %v", row, col, lat, lon, got, want)
			}
			distinct[got] = true
		}
	}
	if len(distinct) < 3 {
		t.Errorf("got %d distinct colors, want several across the tile", len(distinct))
	}
}

func TestSurfaceEndpointUnavailable(t *testing.T) {
	s := testServer(t) // no climate attributes
	rec := get(t, s.handleSurface, "/surface/0/0/0?n=4")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d, want 400; body %q", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		attrTasMonthly, attrPrMonthly, attrTemperatureC, attrPrecipitationMMYear,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/surface error %q does not mention %q", body, want)
		}
	}
}

func TestSurfaceEndpointHydrology(t *testing.T) {
	build := func(t *testing.T, attrs ...yaee.Attribute) *server {
		t.Helper()
		w := testWorld(t)
		all := append(monthlyClimateAttrs(25, 31104, w.NumSamples()), attrs...)
		return surfaceServer(t, surfaceTestWorld(t, 0.2, all...))
	}
	pixel := func(t *testing.T, s *server, target string) [3]uint8 {
		t.Helper()
		rec := get(t, s.handleSurface, target)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d, body %q", target, rec.Code, rec.Body.String())
		}
		data := rec.Body.Bytes()
		return [3]uint8{data[surfaceHeader], data[surfaceHeader+1], data[surfaceHeader+2]}
	}
	const target = "/surface/1/0/0?n=2"

	if got := pixel(t, build(t), target); got != ([3]uint8{27, 104, 46}) {
		t.Errorf("no hydrology: pixel = %v, want tropical_forest", got)
	}
	samples := testWorld(t).NumSamples()
	if got := pixel(t, build(t, constantFloatAttr(attrLakeDepth, "km", 1, samples, 0.02)), target); got != ([3]uint8{43, 111, 165}) {
		t.Errorf("lake_depth: pixel = %v, want lake", got)
	}
	if got := pixel(t, build(t, constantFloatAttr(attrDrainageArea, "km²", 1, samples, 20000)), target); got != ([3]uint8{60, 137, 188}) {
		t.Errorf("drainage_area: pixel = %v, want river", got)
	}
}

func TestSurfaceEndpointErrors(t *testing.T) {
	w := testWorld(t)
	s := surfaceServer(t, surfaceTestWorld(t, 0.2, monthlyClimateAttrs(25, 31104, w.NumSamples())...))
	cases := []struct {
		target string
		code   int
	}{
		{"/surface", http.StatusBadRequest},
		{"/surface/0/0", http.StatusBadRequest},
		{"/surface/0/0/0/0", http.StatusBadRequest},
		{"/surface/a/0/0", http.StatusBadRequest},
		{"/surface/0/-1/0", http.StatusBadRequest},
		{"/surface/0/0/0?n=0", http.StatusBadRequest},
		{"/surface/0/0/0?n=257", http.StatusBadRequest},
		{"/surface/0/0/0?n=x", http.StatusBadRequest},
		{"/surface/0/0/0?n=", http.StatusBadRequest},
		{"/surface/0/0/0?n=1&n=2", http.StatusBadRequest},
		{"/surface/10/0/0", http.StatusNotFound},
		{"/surface/1/4/0", http.StatusNotFound},
		{"/surface/1/0/2", http.StatusNotFound},
	}
	for _, tc := range cases {
		rec := get(t, s.handleSurface, tc.target)
		if rec.Code != tc.code {
			t.Errorf("%s: status %d, want %d (%q)", tc.target, rec.Code, tc.code, rec.Body.String())
		}
	}
	rec := get(t, s.handleSurface, "/surface/0/0/0")
	if rec.Code != http.StatusOK {
		t.Fatalf("default n: status %d, body %q", rec.Code, rec.Body.String())
	}
	if got := binary.LittleEndian.Uint32(rec.Body.Bytes()[16:]); got != 64 {
		t.Errorf("default n = %d, want 64", got)
	}
	if want := surfaceHeader + 3*65*65; rec.Body.Len() != want {
		t.Errorf("default n response is %d bytes, want %d", rec.Body.Len(), want)
	}
	rec = get(t, s.handleSurface, "/surface/0/0/0?n=256")
	if rec.Code != http.StatusOK {
		t.Fatalf("max n: status %d, body %q", rec.Code, rec.Body.String())
	}
	if want := surfaceHeader + 3*257*257; rec.Body.Len() != want {
		t.Errorf("max n response is %d bytes, want %d", rec.Body.Len(), want)
	}
}

func TestSurfaceRouteAndTileVersion(t *testing.T) {
	w := testWorld(t)
	s := surfaceServer(t, surfaceTestWorld(t, 0.2, monthlyClimateAttrs(25, 31104, w.NumSamples())...))
	routes := s.routes(t.TempDir())
	getRoute := func(target string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		return rec
	}

	rec := getRoute("/surface/0/0/0?n=2")
	if rec.Code != http.StatusOK {
		t.Fatalf("/surface route: status %d, body %q", rec.Code, rec.Body.String())
	}
	if string(rec.Body.Bytes()[:4]) != surfaceMagic {
		t.Errorf("/surface route magic = %q, want %q", rec.Body.Bytes()[:4], surfaceMagic)
	}

	tileRec := getRoute("/tile/0/0/0?n=2")
	if tileRec.Code != http.StatusOK {
		t.Fatalf("/tile route: status %d, body %q", tileRec.Code, tileRec.Body.String())
	}
	if string(tileRec.Body.Bytes()[:4]) != tileMagic {
		t.Errorf("/tile magic = %q, want %q", tileRec.Body.Bytes()[:4], tileMagic)
	}
	if got := binary.LittleEndian.Uint16(tileRec.Body.Bytes()[4:]); got != tileVersion || tileVersion != 3 {
		t.Errorf("/tile version = %d (tileVersion %d), want 3", got, tileVersion)
	}
}
