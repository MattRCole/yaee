// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee/feature-engine"
)

// Forearc shapes the margin between a subduction front and its arc on the
// overriding side: the outer-arc high just behind the front, then a shallow
// forearc basin. It is a stylized profile from front snapshots, not a record
// of a real forearc: YAEE models no prism, basin, or arc architecture.
//
// Parameters: high_height_km (0.6), high_offset_km (140), high_width_km (60),
// basin_depth_km (0.9), basin_offset_km (280), basin_width_km (90),
// max_distance_km (700), roughness (0.3), feature_size_km (400).
const Forearc = "forearc"

func init() {
	fengine.Register(Forearc, newForearc)
	fengine.Describe(Forearc, fengine.FeatureInfo{
		Summary: "Raises an outer-arc high and sinks a shallow forearc basin on the overriding side of subduction fronts. It is a stylized profile from a front cue, not recorded forearc architecture.",
		LookFor: "A paired high-low band landward of subduction fronts: a modest ridge just behind the front, then a broader shallow depression before the arc. It should follow the front and stay on the overriding side.",
		Term:    "Forearc",
		Link:    "https://en.wikipedia.org/wiki/Forearc",
		Params: []fengine.ParamSpec{
			{Name: "high_height_km", Default: 0.6, Min: 0, Max: 4, Doc: "km; peak height of the outer-arc high"},
			{Name: "high_offset_km", Default: 140, Min: 0, Max: 600, Doc: "km; distance from the front to the outer-arc high"},
			{Name: "high_width_km", Default: 60, Min: 10, Max: 400, Doc: "km; Gaussian width of the outer-arc high"},
			{Name: "basin_depth_km", Default: 0.9, Min: 0, Max: 5, Doc: "km; depth of the forearc basin"},
			{Name: "basin_offset_km", Default: 280, Min: 0, Max: 1000, Doc: "km; distance from the front to the basin centre"},
			{Name: "basin_width_km", Default: 90, Min: 10, Max: 500, Doc: "km; Gaussian width of the basin"},
			{Name: "max_distance_km", Default: 700, Min: 50, Max: 3000, Doc: "km; beyond this from a front the layer is zero"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the relief the noise may add or remove"},
			{Name: "feature_size_km", Default: 400, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// forearc raises an outer-arc high and sinks a basin behind it.
type forearc struct {
	extent
	high        []float64 // per sample: outer-arc high profile
	basin       []float64 // per sample: forearc basin profile
	highHeight  float64   // km
	basinDepth  float64   // km
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newForearc(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	highOffset := param(params, "high_offset_km", 140)
	highWidth := param(params, "high_width_km", 60)
	basinOffset := param(params, "basin_offset_km", 280)
	basinWidth := param(params, "basin_width_km", 90)
	maxDistance := param(params, "max_distance_km", 700)
	if !(highWidth > 0) || !(basinWidth > 0) || !(maxDistance > 0) {
		return nil, fmt.Errorf("the widths and max_distance_km must be greater than 0")
	}
	n := env.World.NumSamples()
	f := &forearc{
		high:        make([]float64, n),
		basin:       make([]float64, n),
		highHeight:  param(params, "high_height_km", 0.6),
		basinDepth:  param(params, "basin_depth_km", 0.9),
		roughness:   param(params, "roughness", 0.3),
		featureSize: param(params, "feature_size_km", 400),
		noise:       newValueNoise(seed),
	}
	for i, d := range frontDistance(env, frontOverriding) {
		if d < 0 || d > maxDistance {
			continue
		}
		high := (d - highOffset) / highWidth
		basin := (d - basinOffset) / basinWidth
		f.high[i] = math.Exp(-0.5 * high * high)
		f.basin[i] = math.Exp(-0.5 * basin * basin)
	}
	f.extent = extent{
		scaleKm: min(2*highWidth, 2*basinWidth, 2*f.featureSize),
		bounds:  capOfMask(env.World.Positions, maskMax(f.high, f.basin), marginRadians(env.World)),
	}
	return f, nil
}

// Name returns the registered type name.
func (f *forearc) Name() string { return Forearc }

// Eval interpolates both profiles and roughens the relief.
func (f *forearc) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	interp := func(x []float64) float64 {
		return weights[0]*x[corners[0]] + weights[1]*x[corners[1]] + weights[2]*x[corners[2]]
	}
	high := interp(f.high)
	basin := interp(f.basin)
	if !(high > 0) && !(basin > 0) {
		return fengine.Modifier{}
	}
	n := f.noise.at(p.P, env.Radius(), f.featureSize, p.SpacingKm)
	dz := f.highHeight*high*(1+f.roughness*n) - f.basinDepth*basin*(1+f.roughness*n)
	return fengine.Modifier{DZ: dz, Influence: max(high, basin)}
}
