// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/erosion"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/internal/climate"
)

// The surface response layout, little endian: the same 36-byte header as a
// mask response, then (n+1)^2 RGB uint8 triples in row-major order from south
// to north and, within a row, from west to east.
const (
	surfaceMagic   = "PSRF"
	surfaceVersion = 1
	surfaceHeader  = 36
)

// The surface classes, in the order /meta lists them. Classification uses a
// different order; see SurfaceParams.Classify.
const (
	classOcean              = "ocean"
	classIce                = "ice"
	classLake               = "lake"
	classRiver              = "river"
	classTundra             = "tundra"
	classAlpine             = "alpine"
	classDesert             = "desert"
	classShrubland          = "shrubland"
	classSavanna            = "savanna"
	classTemperateForest    = "temperate_forest"
	classTropicalForest     = "tropical_forest"
	classBorealForest       = "boreal_forest"
	classTemperateGrassland = "temperate_grassland"
)

// The required climate attribute names, in both supported forms.
const (
	attrTasMonthly          = "tas_monthly"
	attrPrMonthly           = "pr_monthly"
	attrTemperatureC        = "temperature_c"
	attrPrecipitationMMYear = "precipitation_mm_per_year"
	attrLakeDepth           = "lake_depth"
	attrDrainageArea        = "drainage_area"
)

// SurfaceParams holds every threshold the surface classifier uses. The values
// in DefaultSurfaceParams are those SURFACE.md fixes; /meta reports the live
// values.
type SurfaceParams struct {
	IceMaxWarmMonthC            float64 `json:"ice_max_warm_month_c"`
	TundraMaxWarmMonthC         float64 `json:"tundra_max_warm_month_c"`
	AlpineMinElevationKm        float64 `json:"alpine_min_elevation_km"`
	DesertMaxAridityIndex       float64 `json:"desert_max_aridity_index"`
	ShrublandMaxAridityIndex    float64 `json:"shrubland_max_aridity_index"`
	BorealMaxAnnualTemperatureC float64 `json:"boreal_max_annual_temperature_c"`
	TropicalMinWarmMonthC       float64 `json:"tropical_min_warm_month_c"`
	ForestMinAridityIndex       float64 `json:"forest_min_aridity_index"`
	PetCoefficientMmPerC        float64 `json:"pet_coefficient_mm_per_c"`
	RiverMinDrainageKm2         float64 `json:"river_min_drainage_km2"`
	LakeMinDepthKm              float64 `json:"lake_min_depth_km"`
}

// DefaultSurfaceParams returns the thresholds and constants of SURFACE.md.
// IceMaxWarmMonthC=0 and TundraMaxWarmMonthC=10 are the Köppen EF/ET polar
// boundaries: the 10 °C warmest-month isotherm approximates the tree line.
// AlpineMinElevationKm=3.5 sits in Earth's low-latitude alpine treeline range
// (about 3.4-4.2 km); the temperature rule handles cold-latitude treelines.
func DefaultSurfaceParams() SurfaceParams {
	return SurfaceParams{
		IceMaxWarmMonthC:            0,
		TundraMaxWarmMonthC:         10,
		AlpineMinElevationKm:        3.5,
		DesertMaxAridityIndex:       0.2,
		ShrublandMaxAridityIndex:    0.5,
		BorealMaxAnnualTemperatureC: 5,
		TropicalMinWarmMonthC:       20,
		ForestMinAridityIndex:       1.0,
		PetCoefficientMmPerC:        58.93,
		RiverMinDrainageKm2:         10000,
		LakeMinDepthKm:              0.01,
	}
}

// surfaceClass is one entry of /meta's surface.classes.
type surfaceClass struct {
	Name  string   `json:"name"`
	Label string   `json:"label"`
	Color [3]uint8 `json:"color"`
}

// surfaceClasses lists every class in the order /meta reports it, with its
// albedo colour. ocean's colour is its 0 km ramp stop; the endpoint uses the
// depth ramp instead.
var surfaceClasses = []surfaceClass{
	{Name: classOcean, Label: "Ocean", Color: [3]uint8{26, 102, 148}},
	{Name: classIce, Label: "Ice", Color: [3]uint8{236, 240, 245}},
	{Name: classLake, Label: "Lake", Color: [3]uint8{43, 111, 165}},
	{Name: classRiver, Label: "River", Color: [3]uint8{60, 137, 188}},
	{Name: classTundra, Label: "Tundra", Color: [3]uint8{154, 150, 122}},
	{Name: classAlpine, Label: "Alpine / bare rock", Color: [3]uint8{148, 141, 130}},
	{Name: classDesert, Label: "Desert", Color: [3]uint8{214, 183, 121}},
	{Name: classShrubland, Label: "Shrubland", Color: [3]uint8{181, 163, 106}},
	{Name: classSavanna, Label: "Savanna", Color: [3]uint8{171, 155, 76}},
	{Name: classTemperateGrassland, Label: "Temperate grassland", Color: [3]uint8{143, 160, 82}},
	{Name: classBorealForest, Label: "Boreal forest", Color: [3]uint8{45, 92, 62}},
	{Name: classTemperateForest, Label: "Temperate forest", Color: [3]uint8{56, 120, 58}},
	{Name: classTropicalForest, Label: "Tropical forest", Color: [3]uint8{27, 104, 46}},
}

// oceanStop is one stop of the ocean depth ramp.
type oceanStop struct {
	HeightKm float64  `json:"height_km"`
	Color    [3]uint8 `json:"color"`
}

// surfaceOceanStops is the ocean depth ramp, from deepest to sea level.
var surfaceOceanStops = []oceanStop{
	{HeightKm: -6, Color: [3]uint8{6, 24, 64}},
	{HeightKm: -3, Color: [3]uint8{13, 52, 105}},
	{HeightKm: 0, Color: [3]uint8{26, 102, 148}},
}

// The fixed text /meta reports for an available surface view.
const (
	surfaceSummary = "Derived surface colour: land cover from GCM temperature, precipitation and a Holdridge PET proxy; lakes from lake_depth; rivers from drainage_area."
	surfaceLookFor = "Green wet and forest belts, tan arid and desert belts, white frozen ground, grey alpine rock, blue lakes and river networks."
)

// surfaceThresholds is the thresholds object of /meta (the nine climate,
// height and aridity thresholds; river and lake thresholds are siblings).
type surfaceThresholds struct {
	IceMaxWarmMonthC            float64 `json:"ice_max_warm_month_c"`
	TundraMaxWarmMonthC         float64 `json:"tundra_max_warm_month_c"`
	AlpineMinElevationKm        float64 `json:"alpine_min_elevation_km"`
	DesertMaxAridityIndex       float64 `json:"desert_max_aridity_index"`
	ShrublandMaxAridityIndex    float64 `json:"shrubland_max_aridity_index"`
	BorealMaxAnnualTemperatureC float64 `json:"boreal_max_annual_temperature_c"`
	TropicalMinWarmMonthC       float64 `json:"tropical_min_warm_month_c"`
	ForestMinAridityIndex       float64 `json:"forest_min_aridity_index"`
	PetCoefficientMmPerC        float64 `json:"pet_coefficient_mm_per_c"`
}

// surfaceMeta is /meta's surface member. The optional members are omitted
// when the surface view is unavailable.
type surfaceMeta struct {
	Available           bool               `json:"available"`
	Missing             []string           `json:"missing"`
	Summary             string             `json:"summary,omitempty"`
	LookFor             string             `json:"look_for,omitempty"`
	Inputs              []string           `json:"inputs"`
	Classes             []surfaceClass     `json:"classes,omitempty"`
	OceanStops          []oceanStop        `json:"ocean_stops,omitempty"`
	Thresholds          *surfaceThresholds `json:"thresholds,omitempty"`
	RiverMinDrainageKm2 *float64           `json:"river_min_drainage_km2,omitempty"`
	LakeMinDepthKm      *float64           `json:"lake_min_depth_km,omitempty"`
}

// SurfaceClimate is the per-vertex climate summary the classifier uses.
type SurfaceClimate struct {
	TAnn  float64 // °C, annual mean
	TWarm float64 // °C, warmest month
	PAnn  float64 // mm/year
	TBio  float64 // °C, Holdridge biotemperature
}

// summarizeMonths computes the climate summary from 12 monthly temperatures in
// °C and 12 monthly precipitation amounts in mm.
func summarizeMonths(tC, pMM [12]float64) SurfaceClimate {
	var c SurfaceClimate
	maxT := math.Inf(-1)
	for m := 0; m < 12; m++ {
		c.TAnn += tC[m]
		c.PAnn += pMM[m]
		maxT = math.Max(maxT, tC[m])
		c.TBio += math.Min(30, math.Max(0, tC[m]))
	}
	c.TAnn /= 12
	c.TBio /= 12
	c.TWarm = maxT
	return c
}

// summariseMonthlyValues converts a month's temperature in K and precipitation
// rate in kg m-2 s-1 to °C and mm, then summarises all 12 months.
func summarizeMonthlyValues(tasK, prRate [12]float64) SurfaceClimate {
	var tC, pMM [12]float64
	for m := 0; m < 12; m++ {
		tC[m] = tasK[m] - 273.15
		pMM[m] = prRate[m] * 86400 * 30
	}
	return summarizeMonths(tC, pMM)
}

// summarizeAnnualValues expands one annual temperature in °C and one annual
// precipitation in mm/year to 12 flat months and summarises them.
func summarizeAnnualValues(temperatureC, precipitationMMPerYear float64) SurfaceClimate {
	var tC, pMM [12]float64
	for m := 0; m < 12; m++ {
		tC[m] = temperatureC
		pMM[m] = precipitationMMPerYear / 12
	}
	return summarizeMonths(tC, pMM)
}

// aridityIndex returns AI = P_ann / max(PET, 1) with PET = coefficient * T_bio.
func (p SurfaceParams) aridityIndex(c SurfaceClimate) float64 {
	pet := p.PetCoefficientMmPerC * c.TBio
	if pet < 1 {
		pet = 1
	}
	return c.PAnn / pet
}

// Classify returns the surface class name for one vertex. The classification
// order is SURFACE.md section 3, first match wins. Optional hydrology values
// that are non-finite never trigger their class.
func (p SurfaceParams) Classify(h, lakeDepth float64, hasLake bool, drainageArea float64, hasDrainage bool, c SurfaceClimate) string {
	if h <= 0 {
		return classOcean
	}
	if c.TWarm <= p.IceMaxWarmMonthC {
		return classIce
	}
	if hasLake && finiteNumber(lakeDepth) && lakeDepth >= p.LakeMinDepthKm {
		return classLake
	}
	if hasDrainage && finiteNumber(drainageArea) && drainageArea >= p.RiverMinDrainageKm2 {
		return classRiver
	}
	if c.TWarm < p.TundraMaxWarmMonthC {
		return classTundra
	}
	if h >= p.AlpineMinElevationKm {
		return classAlpine
	}
	ai := p.aridityIndex(c)
	if ai < p.DesertMaxAridityIndex {
		return classDesert
	}
	if ai < p.ShrublandMaxAridityIndex {
		return classShrubland
	}
	if c.TAnn < p.BorealMaxAnnualTemperatureC {
		return classBorealForest
	}
	if c.TWarm >= p.TropicalMinWarmMonthC && ai >= p.ForestMinAridityIndex {
		return classTropicalForest
	}
	if c.TWarm >= p.TropicalMinWarmMonthC {
		return classSavanna
	}
	if ai >= p.ForestMinAridityIndex {
		return classTemperateForest
	}
	return classTemperateGrassland
}

// classColor returns a class's palette colour.
func classColor(name string) [3]uint8 {
	for _, class := range surfaceClasses {
		if class.Name == name {
			return class.Color
		}
	}
	return [3]uint8{}
}

// oceanColor interpolates the three-stop ocean depth ramp for h in km,
// clamping to the deepest stop below -6 km.
func oceanColor(h float64) [3]uint8 {
	first, last := surfaceOceanStops[0], surfaceOceanStops[len(surfaceOceanStops)-1]
	if h <= first.HeightKm {
		return first.Color
	}
	if h >= last.HeightKm {
		return last.Color
	}
	for i := 0; i+1 < len(surfaceOceanStops); i++ {
		a, b := surfaceOceanStops[i], surfaceOceanStops[i+1]
		if h <= b.HeightKm {
			t := (h - a.HeightKm) / (b.HeightKm - a.HeightKm)
			return lerpColor(a.Color, b.Color, t)
		}
	}
	return last.Color
}

// lerpColor linearly interpolates two RGB triples and rounds each channel.
func lerpColor(a, b [3]uint8, t float64) [3]uint8 {
	var out [3]uint8
	for i := range out {
		v := float64(a[i]) + (float64(b[i])-float64(a[i]))*t
		out[i] = uint8(math.Round(math.Min(255, math.Max(0, v))))
	}
	return out
}

// Color returns the surface RGB of one vertex. A non-finite climate summary
// (or non-finite height) is black.
func (p SurfaceParams) Color(h, lakeDepth float64, hasLake bool, drainageArea float64, hasDrainage bool, c SurfaceClimate) [3]uint8 {
	if !finiteNumber(h) || !finiteNumber(c.TAnn) || !finiteNumber(c.TWarm) ||
		!finiteNumber(c.PAnn) || !finiteNumber(c.TBio) {
		return [3]uint8{}
	}
	class := p.Classify(h, lakeDepth, hasLake, drainageArea, hasDrainage, c)
	if class == classOcean {
		return oceanColor(h)
	}
	return classColor(class)
}

// finiteNumber reports whether v is neither NaN nor an infinity.
func finiteNumber(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// surfaceState is the climate and hydrology the server read from the world,
// resolved once when the server is built. The per-sample climate summaries are
// precomputed here, so a request only interpolates them and classifies.
type surfaceState struct {
	available bool
	inputs    []string

	// Per-sample climate summaries, one value per sample.
	tAnn  []float64
	tWarm []float64
	pAnn  []float64
	tBio  []float64

	// Optional hydrology attributes; nil when absent or unusable.
	lakeDepth    []float64
	drainageArea []float64

	// Optional native erosion-domain data. When domainSampler is present,
	// hydrology fields are sampled directly on the domain instead of from the
	// world samples, and a downscaled climate artifact is sampled on its
	// triangulation at each vertex.
	domainSampler      *erosion.DomainSampler
	domainTriangles    [][3]int32
	domainLakeDepth    []float64
	domainDrainageArea []float64

	// downscaled, when non-nil, is a climate-downscaled artifact validated
	// against the erosion domain. The Surface view then samples tas_monthly
	// and pr_monthly directly from its per-node arrays at each vertex instead
	// of from the world-sample summaries above.
	downscaled *climate.Downscaled

	params SurfaceParams
}

// useDownscaled configures the Surface view to sample climate directly from a
// validated climate-downscaled artifact on the erosion domain.
func (st *surfaceState) useDownscaled(ds *climate.Downscaled) {
	if ds == nil {
		return
	}
	st.downscaled = ds
	st.available = true
	if !containsString(st.inputs, attrTasMonthly) {
		st.inputs = append(st.inputs, attrTasMonthly)
	}
	if !containsString(st.inputs, attrPrMonthly) {
		st.inputs = append(st.inputs, attrPrMonthly)
	}
}

// usableAttribute returns the named attribute when it is a float64 attribute
// with the given component count and all samples present.
func usableAttribute(w *yaee.World, name string, components int) *yaee.Attribute {
	a := w.Attribute(name)
	if a == nil || a.Type != yaee.Float64 || a.Components != components ||
		len(a.Float64s) != w.NumSamples()*components {
		return nil
	}
	return a
}

// newSurfaceState reads the climate and hydrology attributes from a world.
// The monthly pair is preferred; the annual pair is the fallback. Optional
// hydrology attributes that are missing or unusable simply disable their
// class.
func newSurfaceState(w *yaee.World) surfaceState {
	st := surfaceState{params: DefaultSurfaceParams(), inputs: []string{}}
	tas := usableAttribute(w, attrTasMonthly, 12)
	pr := usableAttribute(w, attrPrMonthly, 12)
	monthly := tas != nil && pr != nil
	var temp, precip *yaee.Attribute
	if monthly {
		st.available = true
		st.inputs = append(st.inputs, attrTasMonthly, attrPrMonthly)
	} else {
		temp = usableAttribute(w, attrTemperatureC, 1)
		precip = usableAttribute(w, attrPrecipitationMMYear, 1)
		if temp != nil && precip != nil {
			st.available = true
			st.inputs = append(st.inputs, attrTemperatureC, attrPrecipitationMMYear)
		}
	}
	if !st.available {
		return st
	}

	samples := w.NumSamples()
	st.tAnn = make([]float64, samples)
	st.tWarm = make([]float64, samples)
	st.pAnn = make([]float64, samples)
	st.tBio = make([]float64, samples)
	for i := 0; i < samples; i++ {
		var c SurfaceClimate
		if monthly {
			var tasK, prRate [12]float64
			copy(tasK[:], tas.Float64s[i*12:(i+1)*12])
			copy(prRate[:], pr.Float64s[i*12:(i+1)*12])
			c = summarizeMonthlyValues(tasK, prRate)
		} else {
			c = summarizeAnnualValues(temp.Float64s[i], precip.Float64s[i])
		}
		st.tAnn[i] = c.TAnn
		st.tWarm[i] = c.TWarm
		st.pAnn[i] = c.PAnn
		st.tBio[i] = c.TBio
	}

	if lake := usableAttribute(w, attrLakeDepth, 1); lake != nil {
		st.lakeDepth = lake.Float64s
		st.inputs = append(st.inputs, attrLakeDepth)
	}
	if drainage := usableAttribute(w, attrDrainageArea, 1); drainage != nil {
		st.drainageArea = drainage.Float64s
		st.inputs = append(st.inputs, attrDrainageArea)
	}
	return st
}

// surfaceMetaFor builds /meta's surface member from the server's state.
func surfaceMetaFor(st surfaceState) surfaceMeta {
	if !st.available {
		return surfaceMeta{
			Available: false,
			Missing:   []string{attrTasMonthly, attrPrMonthly},
			Inputs:    []string{},
		}
	}
	params := st.params
	thresholds := &surfaceThresholds{
		IceMaxWarmMonthC:            params.IceMaxWarmMonthC,
		TundraMaxWarmMonthC:         params.TundraMaxWarmMonthC,
		AlpineMinElevationKm:        params.AlpineMinElevationKm,
		DesertMaxAridityIndex:       params.DesertMaxAridityIndex,
		ShrublandMaxAridityIndex:    params.ShrublandMaxAridityIndex,
		BorealMaxAnnualTemperatureC: params.BorealMaxAnnualTemperatureC,
		TropicalMinWarmMonthC:       params.TropicalMinWarmMonthC,
		ForestMinAridityIndex:       params.ForestMinAridityIndex,
		PetCoefficientMmPerC:        params.PetCoefficientMmPerC,
	}
	river := params.RiverMinDrainageKm2
	lake := params.LakeMinDepthKm
	classes := append([]surfaceClass(nil), surfaceClasses...)
	stops := append([]oceanStop(nil), surfaceOceanStops...)
	inputs := append([]string(nil), st.inputs...)
	if inputs == nil {
		inputs = []string{}
	}
	return surfaceMeta{
		Available:           true,
		Missing:             []string{},
		Summary:             surfaceSummary,
		LookFor:             surfaceLookFor,
		Inputs:              inputs,
		Classes:             classes,
		OceanStops:          stops,
		Thresholds:          thresholds,
		RiverMinDrainageKm2: &river,
		LakeMinDepthKm:      &lake,
	}
}

// surfaceSampler holds one vertex's containing triangle and barycentric
// weights, so every attribute is sampled from the same corners the way
// attributeMasker samples one.
type surfaceSampler struct {
	corners [3]int32
	weights [3]float64
	ok      bool
}

// newSurfaceSampler locates p and reports whether it has a valid triangle.
func newSurfaceSampler(env *fengine.Env, p [3]float64) surfaceSampler {
	if !finiteNumber(p[0]) || !finiteNumber(p[1]) || !finiteNumber(p[2]) {
		return surfaceSampler{}
	}
	corners, weights := env.SampleWeights(p)
	if weights[0] == 0 && weights[1] == 0 && weights[2] == 0 {
		return surfaceSampler{}
	}
	return surfaceSampler{corners: corners, weights: weights, ok: true}
}

// sample interpolates component of values at the sampler's triangle. It
// follows attributeMasker's checks for zero weights, missing corners, and
// out-of-range indices.
func (s surfaceSampler) sample(values []float64, components, component int) (float64, bool) {
	if !s.ok {
		return 0, false
	}
	v := 0.0
	for i, corner := range s.corners {
		if s.weights[i] == 0 {
			continue
		}
		if corner < 0 {
			return 0, false
		}
		at := int(corner)*components + component
		if at < 0 || at >= len(values) {
			return 0, false
		}
		v += s.weights[i] * values[at]
	}
	return v, true
}

// downscaledClimateAt locates p once on the erosion domain and interpolates
// all 12 monthly temperature and precipitation values from the containing
// triangle's corners of the downscaled artifact. It reports false when the
// direction cannot be located or the artifact arrays do not cover a corner.
func (st surfaceState) downscaledClimateAt(p [3]float64) (SurfaceClimate, bool) {
	if st.downscaled == nil || st.domainSampler == nil {
		return SurfaceClimate{}, false
	}
	if !finiteNumber(p[0]) || !finiteNumber(p[1]) || !finiteNumber(p[2]) {
		return SurfaceClimate{}, false
	}
	tri, weights, ok := st.domainSampler.Locate(p)
	if !ok || tri < 0 || tri >= len(st.domainTriangles) {
		return SurfaceClimate{}, false
	}
	if weights[0] == 0 && weights[1] == 0 && weights[2] == 0 {
		return SurfaceClimate{}, false
	}
	corners := st.domainTriangles[tri]
	var tasK, prRate [12]float64
	for k, corner := range corners {
		if weights[k] == 0 {
			continue
		}
		if corner < 0 || int(corner) >= st.downscaled.NodeCount {
			return SurfaceClimate{}, false
		}
		base := int(corner) * climate.Months
		if base < 0 || base+climate.Months > len(st.downscaled.TasMonthly) ||
			base+climate.Months > len(st.downscaled.PrMonthly) {
			return SurfaceClimate{}, false
		}
		for m := 0; m < climate.Months; m++ {
			tasK[m] += weights[k] * st.downscaled.TasMonthly[base+m]
			prRate[m] += weights[k] * st.downscaled.PrMonthly[base+m]
		}
	}
	return summarizeMonthlyValues(tasK, prRate), true
}

// colorAt samples the climate and hydrology at p and returns the surface RGB
// at height h. Climate comes directly from the downscaled artifact when one is
// attached, otherwise from the world-sample summaries. Any invalid or
// non-finite required climate value gives black; a non-finite optional
// hydrology value never triggers its class.
func (st surfaceState) colorAt(env *fengine.Env, p [3]float64, h float64) [3]uint8 {
	if !st.available {
		return [3]uint8{}
	}
	var sampler surfaceSampler
	var summary SurfaceClimate
	if st.downscaled != nil {
		var ok bool
		summary, ok = st.downscaledClimateAt(p)
		if !ok {
			return [3]uint8{}
		}
	} else {
		sampler = newSurfaceSampler(env, p)
		if !sampler.ok {
			return [3]uint8{}
		}
		tAnn, ok := sampler.sample(st.tAnn, 1, 0)
		if !ok {
			return [3]uint8{}
		}
		tWarm, ok := sampler.sample(st.tWarm, 1, 0)
		if !ok {
			return [3]uint8{}
		}
		pAnn, ok := sampler.sample(st.pAnn, 1, 0)
		if !ok {
			return [3]uint8{}
		}
		tBio, ok := sampler.sample(st.tBio, 1, 0)
		if !ok {
			return [3]uint8{}
		}
		summary = SurfaceClimate{TAnn: tAnn, TWarm: tWarm, PAnn: pAnn, TBio: tBio}
	}
	if !finiteNumber(summary.TAnn) || !finiteNumber(summary.TWarm) ||
		!finiteNumber(summary.PAnn) || !finiteNumber(summary.TBio) {
		return [3]uint8{}
	}

	lakeDepth, hasLake := 0.0, false
	if st.domainSampler != nil && st.domainLakeDepth != nil {
		v, ok := st.domainSampler.Value(st.domainLakeDepth, p)
		if ok {
			lakeDepth, hasLake = v, true
		}
	} else if st.lakeDepth != nil {
		if !sampler.ok {
			sampler = newSurfaceSampler(env, p)
		}
		if sampler.ok {
			v, ok := sampler.sample(st.lakeDepth, 1, 0)
			if ok {
				lakeDepth, hasLake = v, true
			}
		}
	}
	drainage, hasDrainage := 0.0, false
	if st.domainSampler != nil && st.domainDrainageArea != nil {
		v, ok := st.domainSampler.Value(st.domainDrainageArea, p)
		if ok {
			drainage, hasDrainage = v, true
		}
	} else if st.drainageArea != nil {
		if !sampler.ok {
			sampler = newSurfaceSampler(env, p)
		}
		if sampler.ok {
			v, ok := sampler.sample(st.drainageArea, 1, 0)
			if ok {
				drainage, hasDrainage = v, true
			}
		}
	}
	return st.params.Color(h, lakeDepth, hasLake, drainage, hasDrainage, summary)
}

// surfacePath splits /surface/{z}/{x}/{y} into its three numbers.
func surfacePath(path string) (z, x, y uint64, ok bool) {
	return pathNumbers("/surface/", path)
}

// handleSurface serves GET /surface/{z}/{x}/{y}?n=NN.
//
// A malformed path or n is 400; a level past the maximum, or x or y outside
// the level's grid, is 404; missing required climate is 400; a failure to
// sample the world is 500.
func (s *server) handleSurface(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "only GET is supported", http.StatusBadRequest)
		return
	}
	z, x, y, ok := surfacePath(r.URL.Path)
	if !ok {
		http.Error(w, "malformed surface path; want /surface/{z}/{x}/{y}", http.StatusBadRequest)
		return
	}
	n, err := s.cells(r)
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
	if !s.surface.available {
		http.Error(w, "surface view requires climate attributes tas_monthly and pr_monthly, or temperature_c and precipitation_mm_per_year", http.StatusBadRequest)
		return
	}
	data, err := s.surfaceTile(int(z), x, y, n)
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

// surfaceTile encodes tile (z, x, y) with n cells per side as the PSRF
// response: the 36-byte header then one RGB triple per vertex. The height of
// each vertex is the same smooth height plus composed modifier the tile's
// height block carries, with query depth 0.
func (s *server) surfaceTile(z int, x, y uint64, n int) ([]byte, error) {
	if !s.surface.available {
		return nil, fmt.Errorf("surface view requires climate attributes %s and %s, or %s and %s",
			attrTasMonthly, attrPrMonthly, attrTemperatureC, attrPrecipitationMMYear)
	}
	box := boxOf(z, x, y)
	side := n + 1
	count := side * side
	data := make([]byte, surfaceHeader+3*count)
	writeHeader(data, surfaceMagic, surfaceVersion, z, x, y, n, box)

	latStep := (box.lat1 - box.lat0) / float64(n)
	lonStep := (box.lon1 - box.lon0) / float64(n)
	spacing := latStep * math.Pi / 180 * s.radius
	offset := surfaceHeader
	for row := range side {
		lat := box.lat0 + float64(row)*latStep
		for col := range side {
			lon := box.lon0 + float64(col)*lonStep
			p := direction(lat, lon)
			query := fengine.Query{Point: fengine.Point{P: p, Depth: 0}, SpacingKm: spacing}
			height, ok := s.surfaceHeight(p, query)
			if !ok {
				return nil, fmt.Errorf("world has no %s attribute", s.heightAttr)
			}
			rgb := s.surface.colorAt(s.env, p, height)
			data[offset], data[offset+1], data[offset+2] = rgb[0], rgb[1], rgb[2]
			offset += 3
		}
	}
	return data, nil
}
