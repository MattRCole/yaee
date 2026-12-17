// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"

	"github.com/maloquacious/yaee/feature-engine"
)

// ContinentalMargin shapes the coast: a low rise just inland of the shoreline
// and a shallow shelf terrace just offshore, both fading to nothing within a
// few hundred km. It follows the smoothed, re-detailed shoreline rather than
// the nearest-sample crust mask, so its shape is not the sample grid's.
//
// It is a stylized margin from cues, not a measured shelf or coastal range:
// YAEE models no waves, sediment, or margin subsidence.
//
// Parameters: amplitude_km (0.8), rise_offset_km (40), rise_width_km (70),
// shelf_depth_km (0.5), shelf_offset_km (70), shelf_width_km (80),
// roughness (0.15), feature_size_km (500).
const ContinentalMargin = "continental_margin"

func init() {
	fengine.Register(ContinentalMargin, newContinentalMargin)
	fengine.Describe(ContinentalMargin, fengine.FeatureInfo{
		Summary: "Raises a low coastal rise just inland of the shoreline and lowers a shallow shelf terrace just offshore, fading to nothing within a few hundred km. It follows the smoothed shoreline, so its shape is not the sample grid's. It is a stylized margin from YAEE cues, not measured shelf geometry.",
		LookFor: "A narrow paired high-low band hugging the coast: a modest rise on land, a slightly broader terrace at sea, zero well inland and in the deep ocean. It should track inlets and islands smoothly rather than stepping at sample edges.",
		Term:    "Continental margin",
		Link:    "https://en.wikipedia.org/wiki/Continental_margin",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 0.8, Min: 0, Max: 5, Doc: "km; peak rise of the coastal rise"},
			{Name: "rise_offset_km", Default: 40, Min: 0, Max: 600, Doc: "km; distance inland from the shoreline to the rise crest"},
			{Name: "rise_width_km", Default: 70, Min: 10, Max: 1000, Doc: "km; Gaussian width of the coastal rise"},
			{Name: "shelf_depth_km", Default: 0.5, Min: 0, Max: 5, Doc: "km; lowering of the shelf terrace"},
			{Name: "shelf_offset_km", Default: 70, Min: 0, Max: 600, Doc: "km; distance offshore from the shoreline to the terrace centre"},
			{Name: "shelf_width_km", Default: 80, Min: 10, Max: 1000, Doc: "km; Gaussian width of the shelf terrace"},
			{Name: "roughness", Default: 0.15, Min: 0, Max: 1, Doc: "share of the relief the noise may add or remove"},
			{Name: "feature_size_km", Default: 500, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// continentalMargin shapes coasts.
type continentalMargin struct {
	extent
	shoreline   *pathContext
	amplitude   float64 // km
	riseOffset  float64 // km
	riseWidth   float64 // km
	shelfDepth  float64 // km
	shelfOffset float64 // km
	shelfWidth  float64 // km
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newContinentalMargin(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	shoreline, err := shorelineContext(env)
	if err != nil {
		return nil, err
	}
	m := &continentalMargin{
		shoreline:   shoreline,
		amplitude:   param(params, "amplitude_km", 0.8),
		riseOffset:  param(params, "rise_offset_km", 40),
		riseWidth:   param(params, "rise_width_km", 70),
		shelfDepth:  param(params, "shelf_depth_km", 0.5),
		shelfOffset: param(params, "shelf_offset_km", 70),
		shelfWidth:  param(params, "shelf_width_km", 80),
		roughness:   param(params, "roughness", 0.15),
		featureSize: param(params, "feature_size_km", 500),
		noise:       newValueNoise(seed),
	}
	m.extent = extent{
		scaleKm: min(2*m.riseWidth, 2*m.shelfWidth, m.featureSize),
		bounds:  capOfCentres(shoreline.points, 0, marginRadians(env.World)),
	}
	return m, nil
}

// Name returns the registered type name.
func (m *continentalMargin) Name() string { return ContinentalMargin }

// Eval sums the coastal rise and the shelf terrace. Both are Gaussians of the
// shoreline distance with compact support, so they vanish inland and
// offshore. It is a surface feature and ignores p.Depth.
func (m *continentalMargin) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	shore := m.shoreline.distance(p.P)
	if math.IsInf(shore, 1) {
		return fengine.Modifier{}
	}
	dRise, dShelf := shore-m.riseOffset, shore+m.shelfOffset
	// Cut each Gaussian off with zero slope, so it is exactly 0 outside and
	// leaves no faint fill over the whole world.
	rise := math.Exp(-0.5*square(dRise/m.riseWidth)) * (1 - smoothstep(2*m.riseWidth, 3*m.riseWidth, math.Abs(dRise)))
	shelf := math.Exp(-0.5*square(dShelf/m.shelfWidth)) * (1 - smoothstep(2*m.shelfWidth, 3*m.shelfWidth, math.Abs(dShelf)))
	dz := m.amplitude*rise - m.shelfDepth*shelf
	dz *= 1 + m.roughness*m.noise.at(p.P, env.Radius(), m.featureSize, p.SpacingKm)
	return fengine.Modifier{DZ: dz, Influence: max(rise, shelf)}
}

// square returns x².
func square(x float64) float64 { return x * x }
