// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee/feature-engine"
)

// BackarcBasin lowers a broad basin on the overriding side of subduction
// fronts, behind the arc and farther from the front than the forearc basin,
// with a subdued central ridge. It is a stylized cross-margin profile from
// front snapshots, not a record of a real back-arc basin: YAEE models no arc,
// slab, or extension, and a back-arc basin is frequently absent in reality, so
// the basin is broken into segments along the front instead of being a
// continuous trough.
//
// The across-margin coordinate is the shared front distance on the overriding
// side (see frontDistance); no mesh walk is involved. The along-strike segments
// come from the layer's seeded noise field.
//
// Parameters: basin_depth_km (0.8), basin_offset_km (480), basin_width_km
// (170), ridge_height_km (0.3), ridge_width_km (60), segment_size_km (900),
// segment_depth (0.7), max_distance_km (1200), edge_taper_km (150),
// roughness (0.3), feature_size_km (500).
const BackarcBasin = "backarc_basin"

// backarcSegmentEdge is the noise value at which an along-strike segment is
// half developed. The segmentation is not tunable: it is the shape's character.
const backarcSegmentEdge = 0.2

func init() {
	fengine.Register(BackarcBasin, newBackarcBasin)
	fengine.Describe(BackarcBasin, fengine.FeatureInfo{
		Summary: "Sinks a broad back-arc basin on the overriding side of subduction fronts, behind the arc and beyond the forearc basin, with a subdued central ridge. It is a stylized profile from a front cue, not recorded back-arc extension.",
		LookFor: "A broad shallow depression a few hundred km behind subduction fronts, farther landward than the forearc basin, broken into segments along the front and faintly ridged along its deepest part. It should stay on the overriding side and fade at the plate's edge.",
		Term:    "Back-arc basin",
		Link:    "https://en.wikipedia.org/wiki/Back-arc_basin",
		Params: []fengine.ParamSpec{
			{Name: "basin_depth_km", Default: 0.8, Min: 0, Max: 5, Doc: "km; depth of the basin floor below the surrounding surface"},
			{Name: "basin_offset_km", Default: 480, Min: 0, Max: 1500, Doc: "km; distance from the front to the basin centre, behind the arc and beyond the forearc basin"},
			{Name: "basin_width_km", Default: 170, Min: 10, Max: 600, Doc: "km; Gaussian width of the basin"},
			{Name: "ridge_height_km", Default: 0.3, Min: 0, Max: 3, Doc: "km; height of the central spreading ridge; 0 leaves the basin floor smooth"},
			{Name: "ridge_width_km", Default: 60, Min: 10, Max: 300, Doc: "km; Gaussian width of the central ridge"},
			{Name: "segment_size_km", Default: 900, Min: 100, Max: 5000, Doc: "km; along-strike size of the basin segments"},
			{Name: "segment_depth", Default: 0.7, Min: 0, Max: 1, Doc: "share of the basin the segmentation may remove between segments"},
			{Name: "max_distance_km", Default: 1200, Min: 50, Max: 4000, Doc: "km; beyond this from a front the layer is zero"},
			{Name: "edge_taper_km", Default: 150, Min: 0, Max: 1000, Doc: "km; fade to zero over this distance before the overriding plate's edge; 0 disables the fade"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the relief the noise may add or remove"},
			{Name: "feature_size_km", Default: 500, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// backarcBasin sinks a segmented basin behind the arc.
type backarcBasin struct {
	extent
	basin       []float64 // per sample: basin envelope, 0 outside
	ridge       []float64 // per sample: central ridge inside the basin
	basinDepth  float64   // km
	ridgeHeight float64   // km
	roughness   float64
	featureSize float64 // km
	noise       valueNoise
}

func newBackarcBasin(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	n := world.NumSamples()
	basinWidth := param(params, "basin_width_km", 170)
	ridgeWidth := param(params, "ridge_width_km", 60)
	maxDistance := param(params, "max_distance_km", 1200)
	if !(basinWidth > 0) || !(ridgeWidth > 0) || !(maxDistance > 0) {
		return nil, fmt.Errorf("basin_width_km, ridge_width_km and max_distance_km must be greater than 0")
	}
	basinOffset := param(params, "basin_offset_km", 480)
	segmentSize := param(params, "segment_size_km", 900)
	// The share is clamped so a value outside the slider range cannot flip the
	// basin into a rise or push its influence negative.
	segmentDepth := min(1, max(0, param(params, "segment_depth", 0.7)))
	edgeTaper := param(params, "edge_taper_km", 150)

	b := &backarcBasin{
		basin:       make([]float64, n),
		ridge:       make([]float64, n),
		basinDepth:  param(params, "basin_depth_km", 0.8),
		ridgeHeight: param(params, "ridge_height_km", 0.3),
		roughness:   param(params, "roughness", 0.3),
		featureSize: param(params, "feature_size_km", 500),
		noise:       newValueNoise(seed),
	}
	distances := frontDistance(env, frontOverriding)
	reached := make([]bool, n)
	for i, d := range distances {
		reached[i] = d >= 0
	}
	// The distance cannot cross to another plate, so it ends at the overriding
	// plate's edge. Fade over edgeTaper before that edge instead of cutting the
	// profile off there.
	edge := boundaryDistance(env, reached, distances, 2*env.MeanSpacingKm())
	radius, sampleSpacing := env.Radius(), env.MeanSpacingKm()
	for i, d := range distances {
		if d < 0 || d > maxDistance {
			continue
		}
		// A smooth end at max_distance, so the envelope has no rim there.
		fade := 1 - smoothstep(0.75*maxDistance, maxDistance, d)
		if edgeTaper > 0 {
			fade *= smoothstep(0, edgeTaper, edge[i])
		}
		if !(fade > 0) {
			continue
		}
		x := (d - basinOffset) / basinWidth
		bowl := math.Exp(-0.5 * x * x)
		// Along-strike segmentation: one low-frequency field breaks the basin
		// into segments and nearly removes it between them.
		segment := b.noise.at(world.Positions[i], radius, segmentSize, sampleSpacing)
		presence := 1 - segmentDepth + segmentDepth*smoothstep(-backarcSegmentEdge, backarcSegmentEdge, segment)
		b.basin[i] = fade * bowl * presence
		// The central ridge is the extension fabric's spine: it appears only
		// where the basin is well developed.
		r := (d - basinOffset) / ridgeWidth
		ridgeGate := smoothstep(0.1, 0.5, segment)
		b.ridge[i] = fade * math.Exp(-0.5*r*r) * presence * ridgeGate
	}
	b.extent = extent{
		scaleKm: min(2*basinWidth, 2*ridgeWidth, 2*b.featureSize),
		bounds:  capOfMask(world.Positions, maskMax(b.basin, b.ridge), marginRadians(world)),
	}
	return b, nil
}

// Name returns the registered type name.
func (b *backarcBasin) Name() string { return BackarcBasin }

// Eval interpolates the basin and ridge profiles and roughens the relief.
func (b *backarcBasin) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	interp := func(x []float64) float64 {
		return weights[0]*x[corners[0]] + weights[1]*x[corners[1]] + weights[2]*x[corners[2]]
	}
	basin := interp(b.basin)
	ridge := interp(b.ridge)
	if !(basin > 0) && !(ridge > 0) {
		return fengine.Modifier{}
	}
	n := b.noise.at(p.P, env.Radius(), b.featureSize, p.SpacingKm)
	dz := (1 + b.roughness*n) * (b.ridgeHeight*ridge - b.basinDepth*basin)
	return fengine.Modifier{DZ: dz, Influence: min(1, max(basin, ridge))}
}
