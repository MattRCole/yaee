// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// FoldBelt raises a segmented belt of parallel ridges and valleys over crust
// that YAEE recorded as folded. The subduction front is the belt spine: the
// cross-belt coordinate is the exact distance to the front, the envelope is
// asymmetric (steeper on the oceanward side), the belt is broken into massifs
// along its length, and the ridges are a warped triangle wave parallel to the
// front. The fold cue (the length of fold_direction, the recorded convergence)
// gates the belt, so a front without folding gets nothing.
//
// It is a stylized texture from cues, not measured fold geometry: YAEE records
// no fold wavelength, amplitude, or fault geometry.
//
// Parameters: amplitude_km (2), peak_km (150), width_ocean_km (120),
// width_land_km (300), max_distance_km (700), ridge_spacing_km (90),
// warp_amplitude_km (30), warp_size_km (300), segment_size_km (800),
// segment_depth (0.6), variation (0.4), character_size_km (1600),
// valley_fraction (0.5), edge_taper_km (150), max_fold_km (500).
const FoldBelt = "fold_belt"

func init() {
	fengine.Register(FoldBelt, newFoldBelt)
	fengine.Describe(FoldBelt, fengine.FeatureInfo{
		Summary: "Raises a segmented belt of parallel ridges and valleys over folded crust, following the subduction front. It is a stylized texture from YAEE cues, not measured fold geometry.",
		LookFor: "Ridges that run parallel to the front and are segmented into massifs along it, strongest a few hundred km behind the front and fading at the plate edge. It should appear only where fold_direction records convergence, not on every front.",
		Term:    "Fold and thrust belt",
		Link:    "https://en.wikipedia.org/wiki/Fold_and_thrust_belt",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 2, Min: 0, Max: 8, Doc: "km; peak rise of a ridge crest"},
			{Name: "peak_km", Default: 150, Min: 0, Max: 1500, Doc: "km; distance behind the front where the belt is strongest"},
			{Name: "width_ocean_km", Default: 120, Min: 10, Max: 1500, Doc: "km; Gaussian width toward the front, the steep oceanward flank"},
			{Name: "width_land_km", Default: 300, Min: 10, Max: 3000, Doc: "km; Gaussian width inland from the peak"},
			{Name: "max_distance_km", Default: 700, Min: 50, Max: 5000, Doc: "km; beyond this from a front the layer is zero"},
			{Name: "ridge_spacing_km", Default: 90, Min: 20, Max: 600, Doc: "km; distance from one ridge crest to the next"},
			{Name: "warp_amplitude_km", Default: 30, Min: 0, Max: 300, Doc: "km; how far the ridge phase wanders"},
			{Name: "warp_size_km", Default: 300, Min: 50, Max: 3000, Doc: "km; size of the phase-warping noise"},
			{Name: "segment_size_km", Default: 800, Min: 100, Max: 5000, Doc: "km; size of the along-strike massifs"},
			{Name: "segment_depth", Default: 0.6, Min: 0, Max: 1, Doc: "share of the belt the segmentation may remove"},
			{Name: "variation", Default: 0.4, Min: 0, Max: 0.9, Doc: "how much each belt's ridge spacing and phase differ from its neighbours'"},
			{Name: "character_size_km", Default: 1600, Min: 200, Max: 8000, Doc: "km; size of the region over which a belt keeps one character"},
			{Name: "valley_fraction", Default: 0.5, Min: 0, Max: 1, Doc: "depth of a valley relative to a ridge's height"},
			{Name: "edge_taper_km", Default: 150, Min: 0, Max: 1000, Doc: "km; fade to zero before the overriding plate's edge; 0 disables the fade"},
			{Name: "max_fold_km", Default: 500, Min: 50, Max: 5000, Doc: "km; fold-direction length (100 km per unit) at which the fold gate is 1"},
		},
	})
}

// foldBelt draws warped parallel ridges inside a front-following envelope.
type foldBelt struct {
	extent
	distance      []float64 // per sample: km to the front on the overriding side, -1 unreached
	belt          []float64 // per sample: envelope × fold gate × segmentation × edge fade
	amplitude     float64   // km
	ridgeSpacing  float64   // km
	warpAmplitude float64   // km
	warpSize      float64   // km
	valleyDepth   float64   // fraction of a ridge
	variation     float64   // share the belt character may change spacing and phase
	characterSize float64   // km
	noise         valueNoise
}

func newFoldBelt(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	fold := world.Attribute(yaee.AttrFoldDirection)
	if fold == nil || fold.Type != yaee.Float64 || fold.Components != 3 {
		return nil, fmt.Errorf("needs the three-component float64 %s attribute", yaee.AttrFoldDirection)
	}
	maxFold := param(params, "max_fold_km", 500)
	ridgeSpacing := param(params, "ridge_spacing_km", 90)
	if !(maxFold > 0) || !(ridgeSpacing > 0) {
		return nil, fmt.Errorf("max_fold_km and ridge_spacing_km must be greater than 0")
	}
	n := world.NumSamples()
	b := &foldBelt{
		distance:      frontDistance(env, frontOverriding),
		belt:          make([]float64, n),
		amplitude:     param(params, "amplitude_km", 2),
		ridgeSpacing:  ridgeSpacing,
		warpAmplitude: param(params, "warp_amplitude_km", 30),
		warpSize:      param(params, "warp_size_km", 300),
		valleyDepth:   param(params, "valley_fraction", 0.5),
		variation:     param(params, "variation", 0.4),
		characterSize: param(params, "character_size_km", 1600),
		noise:         newValueNoise(seed),
	}
	peak := param(params, "peak_km", 150)
	widthOcean := param(params, "width_ocean_km", 120)
	widthLand := param(params, "width_land_km", 300)
	maxDistance := param(params, "max_distance_km", 700)
	segmentSize := param(params, "segment_size_km", 800)
	segmentDepth := param(params, "segment_depth", 0.6)
	edgeTaper := param(params, "edge_taper_km", 150)

	reached := make([]bool, n)
	for i, d := range b.distance {
		reached[i] = d >= 0
	}
	edge := boundaryDistance(env, reached, b.distance, 2*env.MeanSpacingKm())
	foldMask := make([]float64, n)
	for i := range n {
		foldLength := math.Sqrt(
			fold.Float64s[3*i]*fold.Float64s[3*i] +
				fold.Float64s[3*i+1]*fold.Float64s[3*i+1] +
				fold.Float64s[3*i+2]*fold.Float64s[3*i+2])
		foldMask[i] = min(1, foldLength*100/maxFold)
	}
	// The per-sample fold cue is patchy; gating each sample with it chops the
	// belt. Smoothing over the mesh turns it into connected belts, gated as a
	// whole.
	gate := smoothMask(env, foldMask, 15)
	radius, sampleSpacing := env.Radius(), env.MeanSpacingKm()
	for i, d := range b.distance {
		if d < 0 || d > maxDistance {
			continue
		}
		g := smoothstep(0.02, 0.2, gate[i])
		if g <= 0 {
			continue
		}
		width := widthLand
		if d < peak {
			width = widthOcean
		}
		x := (d - peak) / width
		envelope := math.Exp(-0.5 * x * x)
		// A smooth end, so the belt has no rim at max_distance.
		envelope *= 1 - smoothstep(0.8*maxDistance, maxDistance, d)
		if edgeTaper > 0 {
			envelope *= smoothstep(0, edgeTaper, edge[i])
		}
		// Along-strike segmentation: one low-frequency noise field breaks the
		// belt into massifs instead of a continuous wall.
		segment := b.noise.at(world.Positions[i], radius, segmentSize, sampleSpacing)
		b.belt[i] = envelope * g * (1 - segmentDepth + segmentDepth*(0.5+0.5*segment))
	}
	b.extent = extent{
		scaleKm: ridgeSpacing,
		bounds:  capOfMask(world.Positions, b.belt, marginRadians(world)),
	}
	return b, nil
}

// Name returns the registered type name.
func (b *foldBelt) Name() string { return FoldBelt }

// Eval interpolates the belt and its distance, warps the ridge phase, and
// returns the crest-and-groove profile. It is a surface feature and ignores
// p.Depth.
func (b *foldBelt) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	belt := weights[0]*b.belt[corners[0]] + weights[1]*b.belt[corners[1]] + weights[2]*b.belt[corners[2]]
	if !(belt > 0) {
		return fengine.Modifier{}
	}
	// Interpolate the distance over the corners that have one, so a corner
	// outside the reached region does not pull it toward zero.
	var distance, total float64
	for k := range 3 {
		if d := b.distance[corners[k]]; d >= 0 {
			distance += weights[k] * d
			total += weights[k]
		}
	}
	if !(total > 0) {
		return fengine.Modifier{}
	}
	distance /= total
	warp := b.warpAmplitude * b.noise.at(p.P, env.Radius(), b.warpSize, p.SpacingKm)
	// One long-wavelength character field per region: it shifts the phase and
	// changes the spacing, so two belts are not the same ripple sequence
	// stamped at two places.
	character := b.noise.at(p.P, env.Radius(), b.characterSize, p.SpacingKm)
	spacing := max(1, b.ridgeSpacing*(1+b.variation*character))
	phase := (distance+warp)/spacing + 0.5*(1+character)
	frac := phase - math.Floor(phase)
	tri := 1 - math.Abs(2*frac-1)
	crest := smoothstep(0.4, 1, tri)
	trough := smoothstep(0.4, 1, 1-tri)
	// Mostly a raised belt, cut by grooves: a zero-mean ridge-minus-valley
	// wave leaves most of the belt too close to black to read.
	dz := b.amplitude * belt * (0.3 + 0.7*crest - b.valleyDepth*trough)
	return fengine.Modifier{DZ: dz, Influence: min(1, belt)}
}

// smoothMask averages a per-sample mask over the sample mesh, one pass per
// iteration, each sample with its neighbours. It turns a patchy cue into a
// connected region; at 25 km spacing, 15 passes reach about 100 km.
func smoothMask(env *fengine.Env, mask []float64, iterations int) []float64 {
	offsets, neighbours := env.Neighbours()
	src := append([]float64(nil), mask...)
	dst := make([]float64, len(mask))
	for range iterations {
		for i := range src {
			sum, count := src[i], 1.0
			for k := offsets[i]; k < offsets[i+1]; k++ {
				sum += src[neighbours[k]]
				count++
			}
			dst[i] = sum / count
		}
		src, dst = dst, src
	}
	return src
}

// smoothstep returns 0 below e0, 1 above e1, and a smooth Hermite curve between.
func smoothstep(e0, e1, x float64) float64 {
	if e1 <= e0 {
		if x < e0 {
			return 0
		}
		return 1
	}
	t := min(1, max(0, (x-e0)/(e1-e0)))
	return t * t * (3 - 2*t)
}
