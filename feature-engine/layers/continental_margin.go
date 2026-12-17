// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"

	"github.com/maloquacious/yaee/feature-engine"
)

// ContinentalMargin shapes the coast where continental crust meets the ocean:
// a coastal ridge just inland and a shallow shelf just offshore. It reads the
// smoothed shoreline and continental-margin contexts, so its shape follows the
// records rather than the nearest-sample masks.
//
// It is a stylized margin from cues, not a measured shelf or coastal range:
// YAEE models no waves, sediment, or margin subsidence.
//
// Parameters: ridge_km (1), ridge_offset_km (60), ridge_width_km (180),
// shelf_depth_km (0.6), shelf_offset_km (120), shelf_width_km (220),
// guard_km (300), roughness (0.3), feature_size_km (400).
const ContinentalMargin = "continental_margin"

func init() {
	fengine.Register(ContinentalMargin, newContinentalMargin)
	fengine.Describe(ContinentalMargin, fengine.FeatureInfo{
		Summary: "Raises a coastal ridge just inland of the shoreline and lowers a shallow shelf just offshore, on continental margins. It is a stylized margin from YAEE cues, not measured shelf or coastal geometry.",
		LookFor: "A paired high-low band along continental coasts: a modest ridge on land, a broader shallow shelf at sea, following the smoothed coastline rather than the sample grid. It should be absent on oceanic islands and fade inland.",
		Term:    "Continental margin",
		Link:    "https://en.wikipedia.org/wiki/Continental_margin",
		Params: []fengine.ParamSpec{
			{Name: "ridge_km", Default: 1, Min: 0, Max: 5, Doc: "km; peak rise of the coastal ridge"},
			{Name: "ridge_offset_km", Default: 60, Min: 0, Max: 600, Doc: "km; distance inland from the shoreline to the ridge crest"},
			{Name: "ridge_width_km", Default: 180, Min: 10, Max: 1000, Doc: "km; Gaussian width of the coastal ridge"},
			{Name: "shelf_depth_km", Default: 0.6, Min: 0, Max: 5, Doc: "km; lowering of the shelf"},
			{Name: "shelf_offset_km", Default: 120, Min: 0, Max: 600, Doc: "km; distance offshore from the shoreline to the shelf centre"},
			{Name: "shelf_width_km", Default: 220, Min: 10, Max: 1000, Doc: "km; Gaussian width of the shelf"},
			{Name: "guard_km", Default: 300, Min: 0, Max: 2000, Doc: "km; how far outside continental crust the layer still applies"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the relief the noise may add or remove"},
			{Name: "feature_size_km", Default: 400, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// continentalMargin shapes continental coasts.
type continentalMargin struct {
	extent
	shoreline   *pathContext
	continent   *continentContext
	ridge       float64 // km
	ridgeOffset float64 // km
	ridgeWidth  float64 // km
	shelfDepth  float64 // km
	shelfOffset float64 // km
	shelfWidth  float64 // km
	guardKm     float64 // km
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newContinentalMargin(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	shoreline, err := shorelineContext(env)
	if err != nil {
		return nil, err
	}
	continent, err := continentalContext(env)
	if err != nil {
		return nil, err
	}
	m := &continentalMargin{
		shoreline:   shoreline,
		continent:   continent,
		ridge:       param(params, "ridge_km", 1),
		ridgeOffset: param(params, "ridge_offset_km", 60),
		ridgeWidth:  param(params, "ridge_width_km", 180),
		shelfDepth:  param(params, "shelf_depth_km", 0.6),
		shelfOffset: param(params, "shelf_offset_km", 120),
		shelfWidth:  param(params, "shelf_width_km", 220),
		guardKm:     param(params, "guard_km", 300),
		roughness:   param(params, "roughness", 0.3),
		featureSize: param(params, "feature_size_km", 400),
		noise:       newValueNoise(seed),
	}
	m.extent = extent{
		scaleKm: min(2*m.ridgeWidth, 2*m.shelfWidth, m.featureSize),
		bounds:  capOfMask(env.World.Positions, continent.field, marginRadians(env.World)),
	}
	return m, nil
}

// Name returns the registered type name.
func (m *continentalMargin) Name() string { return ContinentalMargin }

// Eval sums the coastal ridge and the shelf, guarded to continental crust.
// It is a surface feature and ignores p.Depth.
func (m *continentalMargin) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	shore := m.shoreline.distance(p.P)
	if math.IsInf(shore, 1) {
		return fengine.Modifier{}
	}
	continent := m.continent.distance(p.P)
	if math.IsInf(continent, 1) {
		return fengine.Modifier{}
	}
	guard := smoothstep(-m.guardKm, 0, continent)
	if guard <= 0 {
		return fengine.Modifier{}
	}
	land := math.Exp(-0.5 * square((shore-m.ridgeOffset)/m.ridgeWidth))
	sea := math.Exp(-0.5 * square((shore+m.shelfOffset)/m.shelfWidth))
	dz := m.ridge*land - m.shelfDepth*sea
	dz *= 1 + m.roughness*m.noise.at(p.P, env.Radius(), m.featureSize, p.SpacingKm)
	return fengine.Modifier{DZ: dz, Influence: guard}
}

// square returns x².
func square(x float64) float64 { return x * x }
