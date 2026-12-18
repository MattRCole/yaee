// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee/feature-engine"
)

// ArcRidge raises a broad, segmented magmatic ridge along the volcanic arc,
// on the overriding side of subduction fronts and behind the forearc basin.
// It is a stylized construct from a front cue, not a record of an arc: YAEE
// models no magma, melt, or eruption, and a subduction setting is not evidence
// that an arc exists. The ridge is the principal form; its small summits are
// subordinate peaks on it, not the isolated cone field of arc_volcanoes.
//
// The cross-strike profile is a Gaussian band at arc_offset_km from the shared
// front distance (see frontDistance), so it follows the front's bends. Along
// strike, one low-frequency field breaks the ridge into segments and varies
// their height, and a band-limited peak field adds small summits on the crest.
// It never lowers the surface. Only the latest interval's fronts are used.
//
// Parameters: arc_offset_km (380), arc_width_km (90), height_km (1.6),
// segment_size_km (900), segment_depth (0.8), variation (0.4),
// peak_height_km (0.6), peak_size_km (140), max_distance_km (1000),
// edge_taper_km (150), roughness (0.3), feature_size_km (400).
const ArcRidge = "arc_ridge"

func init() {
	fengine.Register(ArcRidge, newArcRidge)
	fengine.Describe(ArcRidge, fengine.FeatureInfo{
		Summary: "Raises a broad, segmented ridge along the volcanic arc on the overriding side of subduction fronts, with small summits on its crest. This is a scenario assumption: YAEE models no magma, so treat the arc as plausible fiction.",
		LookFor: "A continuous band parallel to subduction fronts, farther landward than the forearc basin, broken into stretches of differing height with occasional small peaks. It should follow the front's bends, stay on the overriding side, and not read as a row of isolated cones.",
		Term:    "Volcanic arc",
		Link:    "https://en.wikipedia.org/wiki/Volcanic_arc",
		Params: []fengine.ParamSpec{
			{Name: "arc_offset_km", Default: 380, Min: 0, Max: 1500, Doc: "km; distance from the front to the ridge crest"},
			{Name: "arc_width_km", Default: 90, Min: 10, Max: 500, Doc: "km; Gaussian width of the ridge across strike"},
			{Name: "height_km", Default: 1.6, Min: 0, Max: 6, Doc: "km; greatest ridge height"},
			{Name: "segment_size_km", Default: 900, Min: 100, Max: 10000, Doc: "km; size of the along-strike segments and height changes"},
			{Name: "segment_depth", Default: 0.8, Min: 0, Max: 1, Doc: "share of the ridge the segmentation may remove; 1 leaves gaps"},
			{Name: "variation", Default: 0.4, Min: 0, Max: 1, Doc: "share of the height that varies along strike"},
			{Name: "peak_height_km", Default: 0.6, Min: 0, Max: 4, Doc: "km; greatest height a small summit adds"},
			{Name: "peak_size_km", Default: 140, Min: 10, Max: 2000, Doc: "km; approximate size of the summit field"},
			{Name: "max_distance_km", Default: 1000, Min: 50, Max: 5000, Doc: "km; beyond this from a front the layer is zero"},
			{Name: "edge_taper_km", Default: 150, Min: 0, Max: 1000, Doc: "km; fade to zero over this distance before the overriding plate's edge; 0 disables the fade"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the height the noise may add or remove"},
			{Name: "feature_size_km", Default: 400, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// arcRidge raises a segmented ridge along the overriding side of fronts.
type arcRidge struct {
	extent
	ridge       []float64 // per sample: band × segmentation × edge fade, 0 outside
	height      float64   // km
	peakHeight  float64   // km
	peakSize    float64   // km
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newArcRidge(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	offset := param(params, "arc_offset_km", 380)
	width := param(params, "arc_width_km", 90)
	maxDistance := param(params, "max_distance_km", 1000)
	edgeTaper := param(params, "edge_taper_km", 150)
	segmentSize := param(params, "segment_size_km", 900)
	segmentDepth := param(params, "segment_depth", 0.8)
	variation := param(params, "variation", 0.4)
	if !(width > 0) || !(maxDistance > 0) || !(segmentSize > 0) {
		return nil, fmt.Errorf("arc_width_km, max_distance_km and segment_size_km must be greater than 0")
	}
	n := world.NumSamples()
	a := &arcRidge{
		ridge:       make([]float64, n),
		height:      param(params, "height_km", 1.6),
		peakHeight:  param(params, "peak_height_km", 0.6),
		peakSize:    param(params, "peak_size_km", 140),
		roughness:   param(params, "roughness", 0.3),
		featureSize: param(params, "feature_size_km", 400),
		noise:       newValueNoise(seed),
	}
	distances := frontDistance(env, frontOverriding)
	reached := make([]bool, n)
	for i, d := range distances {
		reached[i] = d >= 0
	}
	// The distance cannot cross to another plate, so it ends at the overriding
	// plate's edge. Fade over edgeTaper before that edge: a hard cut leaves a
	// straight truncation through the middle of the band.
	edge := boundaryDistance(env, reached, distances, 2*env.MeanSpacingKm())
	radius, sampleSpacing := env.Radius(), env.MeanSpacingKm()
	for i, d := range distances {
		if d < 0 || d > maxDistance {
			continue
		}
		x := (d - offset) / width
		band := math.Exp(-0.5 * x * x)
		// A smooth end, so the band is exactly zero at max_distance.
		band *= 1 - smoothstep(0.8*maxDistance, maxDistance, d)
		if edgeTaper > 0 {
			band *= smoothstep(0, edgeTaper, edge[i])
		}
		if !(band > 0) {
			continue
		}
		// Along-strike segmentation and height variation from one field, so
		// the segments are not a regular comb. The smoothstep gives the gaps
		// zero slope at their edges.
		v := 0.5 + 0.5*a.noise.at(world.Positions[i], radius, segmentSize, sampleSpacing)
		segment := smoothstep(0.3, 0.6, v)
		shape := (1 - segmentDepth + segmentDepth*segment) * (1 - variation + variation*v)
		a.ridge[i] = band * shape
	}
	a.extent = extent{
		scaleKm: 2 * width,
		bounds:  capOfMask(world.Positions, a.ridge, marginRadians(world)),
	}
	return a, nil
}

// Name returns the registered type name.
func (a *arcRidge) Name() string { return ArcRidge }

// Eval interpolates the ridge, roughens its height, and adds small summits.
// The summit field is banded to the query spacing before it is added.
func (a *arcRidge) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	mask := weights[0]*a.ridge[corners[0]] + weights[1]*a.ridge[corners[1]] + weights[2]*a.ridge[corners[2]]
	if !(mask > 0) {
		return fengine.Modifier{}
	}
	radius, spacing := env.Radius(), p.SpacingKm
	rise := a.height * (1 + a.roughness*a.noise.at(p.P, radius, a.featureSize, spacing))
	if a.peakHeight > 0 {
		peak := max(0, a.noise.at(p.P, radius, a.peakSize, spacing))
		rise += a.peakHeight * peak * peak
	}
	return fengine.Modifier{DZ: max(0, mask*rise), Influence: min(1, mask)}
}
