// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// AccretionaryPrism raises a wedge of elongate ridges on the overriding side
// of subduction fronts, between the trench and the forearc high. The ridges
// run parallel to the front, the wedge is strongest at the front and tapers
// landward, and it is broken into segments along strike.
//
// It is a stylized wedge from a front cue, not a reconstruction of a real
// accretionary prism: YAEE records no sediment supply, taper angle, thrust
// slices, or prism width, so the shape comes from the front distance alone.
//
// Parameters: amplitude_km (1.2), width_km (100), max_distance_km (400),
// ridge_spacing_km (60), ridge_depth (0.6), warp_amplitude_km (20),
// warp_size_km (250), segment_size_km (600), segment_depth (0.5),
// roughness (0.3), feature_size_km (300), oceanic_share (0.5),
// edge_taper_km (150).
const AccretionaryPrism = "accretionary_prism"

func init() {
	fengine.Register(AccretionaryPrism, newAccretionaryPrism)
	fengine.Describe(AccretionaryPrism, fengine.FeatureInfo{
		Group:   fengine.GroupBoundaries,
		Summary: "Raises a tapering wedge of elongate ridges on the overriding side of subduction fronts, between the trench and the forearc high. It is a stylized wedge from a front cue, not a reconstruction of a real accretionary prism.",
		LookFor: "A fan of ridges roughly parallel to subduction fronts on the overriding side, strongest just behind the front and fading landward, broken into segments along strike. Nothing should appear on the downgoing side; at coarse query spacing the ridges should smooth away while the broad wedge remains.",
		Term:    "Accretionary wedge",
		Link:    "https://en.wikipedia.org/wiki/Accretionary_wedge",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 1.2, Min: 0, Max: 5, Doc: "km; peak rise of the wedge at the front"},
			{Name: "width_km", Default: 100, Min: 20, Max: 600, Doc: "km; distance over which the wedge fades landward"},
			{Name: "max_distance_km", Default: 400, Min: 50, Max: 2000, Doc: "km; beyond this from a front the layer is zero"},
			{Name: "ridge_spacing_km", Default: 60, Min: 10, Max: 400, Doc: "km; across-strike spacing of the elongate ridges"},
			{Name: "ridge_depth", Default: 0.6, Min: 0, Max: 1, Doc: "share of the amplitude the ridge troughs remove"},
			{Name: "warp_amplitude_km", Default: 20, Min: 0, Max: 200, Doc: "km; how far the ridge phase wanders"},
			{Name: "warp_size_km", Default: 250, Min: 50, Max: 3000, Doc: "km; size of the phase-warping noise"},
			{Name: "segment_size_km", Default: 600, Min: 100, Max: 5000, Doc: "km; size of the along-strike segments"},
			{Name: "segment_depth", Default: 0.5, Min: 0, Max: 1, Doc: "share of the wedge the segmentation may remove"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the relief the noise may add or remove"},
			{Name: "feature_size_km", Default: 300, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
			{Name: "oceanic_share", Default: 0.5, Min: 0, Max: 1, Doc: "share of the wedge kept where the overriding crust is oceanic; 1 keeps all"},
			{Name: "edge_taper_km", Default: 150, Min: 0, Max: 1000, Doc: "km; fade to zero before the overriding plate's edge; 0 disables the fade"},
		},
	})
}

// accretionaryPrism draws a segmented ridge wedge behind subduction fronts.
type accretionaryPrism struct {
	extent
	distance      []float64 // per sample: km to the front on the overriding side, -1 unreached
	envelope      []float64 // per sample: wedge taper × segmentation × crust share × edge fade
	amplitude     float64   // km
	maxDistance   float64   // km, beyond this from a front the layer is zero
	ridgeSpacing  float64   // km
	ridgeDepth    float64   // share of amplitude a trough removes
	warpAmplitude float64   // km
	warpSize      float64   // km
	segmentSize   float64   // km
	segmentDepth  float64   // share of the wedge segmentation removes
	roughness     float64
	featureSize   float64 // km
	noise         valueNoise
}

func newAccretionaryPrism(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	width := param(params, "width_km", 100)
	maxDistance := param(params, "max_distance_km", 400)
	ridgeSpacing := param(params, "ridge_spacing_km", 60)
	if !(width > 0) || !(maxDistance > 0) || !(ridgeSpacing > 0) {
		return nil, fmt.Errorf("width_km, max_distance_km, and ridge_spacing_km must be greater than 0")
	}
	n := world.NumSamples()
	f := &accretionaryPrism{
		distance:      frontDistance(env, frontOverriding),
		envelope:      make([]float64, n),
		amplitude:     param(params, "amplitude_km", 1.2),
		maxDistance:   maxDistance,
		ridgeSpacing:  ridgeSpacing,
		ridgeDepth:    param(params, "ridge_depth", 0.6),
		warpAmplitude: param(params, "warp_amplitude_km", 20),
		warpSize:      param(params, "warp_size_km", 250),
		segmentSize:   param(params, "segment_size_km", 600),
		segmentDepth:  param(params, "segment_depth", 0.5),
		roughness:     param(params, "roughness", 0.3),
		featureSize:   param(params, "feature_size_km", 300),
		noise:         newValueNoise(seed),
	}
	oceanicShare := param(params, "oceanic_share", 0.5)
	edgeTaper := param(params, "edge_taper_km", 150)

	// The distance cannot cross to another plate, so it ends at the overriding
	// plate's edge. Fade over edgeTaper before that edge: a hard cut leaves a
	// straight truncation through the wedge.
	var edge []float64
	if edgeTaper > 0 {
		edge = frontBoundaryDistance(env, frontOverriding)
	}

	crust := world.Attribute(yaee.AttrCrustType)
	radius, sampleSpacing := env.Radius(), env.MeanSpacingKm()
	for i, d := range f.distance {
		if d < 0 || d > maxDistance {
			continue
		}
		// The wedge is widest at the front and tapers landward, then is cut
		// to exactly zero with zero slope at max_distance.
		taper := math.Exp(-0.5 * (d / width) * (d / width))
		taper *= 1 - smoothstep(0.7*maxDistance, maxDistance, d)
		if taper <= 0 {
			continue
		}
		// Along-strike segmentation: a low-frequency field breaks the wedge
		// into segments instead of one continuous band.
		segment := f.noise.at(world.Positions[i], radius, f.segmentSize, sampleSpacing)
		taper *= 1 - f.segmentDepth + f.segmentDepth*(0.5+0.5*segment)
		// Prisms are commoner on continental margins; keep only a share on
		// oceanic overriding crust.
		if crust != nil && crust.Type == yaee.Uint8 && crust.Uint8s[i] == yaee.CrustOceanic {
			taper *= oceanicShare
		}
		if edgeTaper > 0 {
			taper *= smoothstep(0, edgeTaper, edge[i])
		}
		f.envelope[i] = taper
	}
	f.extent = extent{
		// The ridge train is banded inside Eval, so the declared scale is the
		// broad wedge and its noise.
		scaleKm: min(2*width, 2*f.featureSize),
		bounds:  capOfMask(world.Positions, f.envelope, marginRadians(world)),
	}
	return f, nil
}

// Name returns the registered type name.
func (f *accretionaryPrism) Name() string { return AccretionaryPrism }

// Eval interpolates the wedge, then adds the ridge train and the noise. It is
// a surface feature and ignores p.Depth.
func (f *accretionaryPrism) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	envelope := min(1, max(0, SmoothField(env, p.P, f.envelope)))
	if !(envelope > negligible) {
		return fengine.Modifier{}
	}
	corners, weights := env.SampleWeights(p.P)
	// Interpolate the distance over the corners that are on this front's
	// reached plate and near the nearest such corner, so neither an unreached
	// corner nor a corner on another overriding plate whose own front is
	// thousands of km away pulls the phase across a seam.
	nearest := math.Inf(1)
	for k := range 3 {
		if d := f.distance[corners[k]]; d >= 0 && d < nearest {
			nearest = d
		}
	}
	tolerance := nearest + 3*env.MeanSpacingKm()
	var distance, total float64
	for k := range 3 {
		if d := f.distance[corners[k]]; d >= 0 && d <= tolerance {
			distance += weights[k] * d
			total += weights[k]
		}
	}
	if !(total > 0) {
		return fengine.Modifier{}
	}
	distance /= total

	radius, spacing := env.Radius(), p.SpacingKm
	warp := f.warpAmplitude * f.noise.at(p.P, radius, f.warpSize, spacing)
	// The ridge train is the finest part of the principal shape: when the
	// query cannot show it, keep the wedge's mean instead of aliasing it.
	ridge := 0.5
	if !(spacing > 0) || f.ridgeSpacing >= 2*spacing {
		x := (distance + warp) / f.ridgeSpacing
		ridge = 0.5 + 0.5*math.Cos(2*math.Pi*x)
	}
	relief := 1 - f.ridgeDepth + f.ridgeDepth*ridge
	rough := f.noise.at(p.P, radius, f.featureSize, spacing)
	dz := f.amplitude * envelope * relief * (1 + f.roughness*rough)
	return fengine.Modifier{DZ: max(0, dz), Influence: min(1, envelope)}
}
