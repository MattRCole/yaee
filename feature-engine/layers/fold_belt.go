// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// FoldBelt raises a segmented belt of folds, thrust ridges, and cracks over
// crust that YAEE recorded as folded. The subduction front is the belt spine:
// the cross-belt coordinate is the exact distance to the front, the envelope
// is asymmetric (steeper on the oceanward side), the belt is broken into
// massifs along its length, and the relief is a train of several fold
// wavelengths with asymmetric (verging) limbs, en-echelon offsets, and a
// crack network elongated along the fold axis. The fold cue gates the belt,
// and the recorded shortening sets its strength.
//
// It is a stylized texture from cues, not measured fold or fault geometry:
// YAEE records no fold wavelength, amplitude, fault trace, or slip.
//
// Parameters: amplitude_km (2.5), peak_km (150), width_ocean_km (120),
// width_land_km (300), max_distance_km (700), ridge_spacing_km (120),
// warp_amplitude_km (30), warp_size_km (300), segment_size_km (800),
// segment_depth (0.6), variation (0.4), character_size_km (1600),
// vergence (0.6), echelon (0.5), valley_fraction (0.5), crack_amplitude (0.6),
// crack_size_km (250), flaw_size_km (1200), flaw_bend (0.5), stress_km (500),
// boundary_reach_km (300), boundary_speed_km_per_my (100), edge_taper_km (150),
// max_fold_km (500), peak_size_km (700), peak_depth (0.5), max_age_my (300),
// foreland_fraction (0.35), foreland_offset_km (350), foreland_width_km (250),
// backarc_fraction (0.25), backarc_offset_km (80), backarc_width_km (60),
// damage_roughness (0.3), damage_size_km (60), conjugate_amplitude (0.3),
// conjugate_angle_deg (30), conjugate_size_km (220), offset_marker_amplitude
// (0.4), offset_marker_km (200), offset_slip_km (50), offset_width_km (60),
// intermontane_fraction (0.3), intermontane_size_km (150).
const FoldBelt = "fold_belt"

// foldRatios are the wavelengths of the fold train relative to the base ridge
// spacing. They are incommensurate, so the summed train never repeats, and the
// ones too fine for the query spacing are left out in Eval.
var foldRatios = [...]float64{1, 1.6, 2.3}

func init() {
	fengine.Register(FoldBelt, newFoldBelt)
	fengine.Describe(FoldBelt, fengine.FeatureInfo{
		Group:   fengine.GroupOrogens,
		Summary: "Raises a segmented belt of folds, thrust ridges, and cracks over folded crust, following the subduction front. It is a stylized texture from YAEE cues, not measured fold or fault geometry.",
		LookFor: "Ridges roughly parallel to the front, segmented into massifs, with asymmetric limbs, offset segments rather than continuous bands, and narrow cracks cutting across them. A second crack family should cross the first at a conjugate angle, and short markers crossing the belt should step sideways across its axis. It should appear only where fold_direction records convergence, and be strongest where the shortening proxy is large. An old belt should be lower and smoother than a young one; a gentle low should sit on the landward side and a narrower one on the oceanward side; the ground along cracks should be rougher than the ground between them; enclosed lows should sit between adjacent thrust ridges.",
		Term:    "Fold and thrust belt",
		Link:    "https://en.wikipedia.org/wiki/Fold_and_thrust_belt",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 2.5, Min: 0, Max: 8, Doc: "km; peak rise of a ridge crest"},
			{Name: "peak_km", Default: 150, Min: 0, Max: 1500, Doc: "km; distance behind the front where the belt is strongest"},
			{Name: "width_ocean_km", Default: 120, Min: 10, Max: 1500, Doc: "km; Gaussian width toward the front, the steep oceanward flank"},
			{Name: "width_land_km", Default: 300, Min: 10, Max: 3000, Doc: "km; Gaussian width inland from the peak"},
			{Name: "max_distance_km", Default: 700, Min: 50, Max: 5000, Doc: "km; beyond this from a front the layer is zero"},
			{Name: "ridge_spacing_km", Default: 120, Min: 20, Max: 600, Doc: "km; wavelength of the coarsest fold in the train"},
			{Name: "warp_amplitude_km", Default: 30, Min: 0, Max: 300, Doc: "km; how far the fold phase wanders"},
			{Name: "warp_size_km", Default: 300, Min: 50, Max: 3000, Doc: "km; size of the phase-warping noise"},
			{Name: "segment_size_km", Default: 800, Min: 100, Max: 5000, Doc: "km; size of the along-strike massifs and en-echelon offsets"},
			{Name: "segment_depth", Default: 0.6, Min: 0, Max: 1, Doc: "share of the belt the segmentation may remove"},
			{Name: "variation", Default: 0.4, Min: 0, Max: 0.9, Doc: "how much each belt's fold spacing and phase differ from its neighbours'"},
			{Name: "character_size_km", Default: 1600, Min: 200, Max: 8000, Doc: "km; size of the region over which a belt keeps one character"},
			{Name: "vergence", Default: 0.6, Min: -1, Max: 1, Doc: "asymmetry of a fold's limbs; 0 is symmetric, positive puts the steep limb toward the front"},
			{Name: "echelon", Default: 0.5, Min: 0, Max: 2, Doc: "cycles of along-strike phase offset between overlapping fold segments"},
			{Name: "valley_fraction", Default: 0.5, Min: 0, Max: 1, Doc: "depth of a trough relative to a crest's height"},
			{Name: "crack_amplitude", Default: 0.6, Min: 0, Max: 2, Doc: "rise of a crack line relative to a fold crest, in ridge heights"},
			{Name: "crack_size_km", Default: 250, Min: 30, Max: 2000, Doc: "km; size of the crack network's cells"},
			{Name: "flaw_size_km", Default: 1200, Min: 100, Max: 5000, Doc: "km; size of the inherited-weakness field"},
			{Name: "flaw_bend", Default: 0.5, Min: 0, Max: 2, Doc: "cycles the weakness field bends the fold phase"},
			{Name: "stress_km", Default: 500, Min: 50, Max: 5000, Doc: "km of recorded shortening at which the belt is at full strength"},
			{Name: "boundary_reach_km", Default: 300, Min: 0, Max: 2000, Doc: "km; distance from a plate boundary over which its smoothed direction steers the fold axis"},
			{Name: "boundary_speed_km_per_my", Default: 100, Min: 1, Max: 500, Doc: "km/My of convergence at which a boundary is at full strength"},
			{Name: "edge_taper_km", Default: 150, Min: 0, Max: 1000, Doc: "km; fade to zero before the overriding plate's edge; 0 disables the fade"},
			{Name: "max_fold_km", Default: 500, Min: 50, Max: 5000, Doc: "km; fold-direction length (100 km per unit) at which the fold gate is 1"},
			{Name: "peak_size_km", Default: 700, Min: 100, Max: 5000, Doc: "km; size of the highest-ground clusters along the belt"},
			{Name: "peak_depth", Default: 0.5, Min: 0, Max: 1, Doc: "share of a crest the peak field may remove between clusters"},
			{Name: "max_age_my", Default: 300, Min: 0, Max: 1000, Doc: "My; orogeny age at which the belt is lowest and smoothest, 0 to never fade with age"},
			{Name: "foreland_fraction", Default: 0.35, Min: 0, Max: 2, Doc: "share of a fold crest the landward foreland low removes"},
			{Name: "foreland_offset_km", Default: 350, Min: 0, Max: 3000, Doc: "km; distance behind the belt crest of the foreland low's centre"},
			{Name: "foreland_width_km", Default: 250, Min: 10, Max: 2000, Doc: "km; half-width of the foreland low"},
			{Name: "backarc_fraction", Default: 0.25, Min: 0, Max: 2, Doc: "share of a fold crest the oceanward back-arc low removes"},
			{Name: "backarc_offset_km", Default: 80, Min: 0, Max: 1000, Doc: "km; distance in front of the belt crest of the back-arc low's centre"},
			{Name: "backarc_width_km", Default: 60, Min: 10, Max: 1000, Doc: "km; half-width of the back-arc low; narrower than the foreland by default"},
			{Name: "damage_roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of a crest the damage-zone roughness around cracks adds or removes"},
			{Name: "damage_size_km", Default: 60, Min: 10, Max: 500, Doc: "km; size of the damage-zone roughness; banded to the query spacing inside Eval"},
			{Name: "conjugate_amplitude", Default: 0.3, Min: 0, Max: 2, Doc: "rise of one conjugate fracture set relative to a fold crest, in ridge heights"},
			{Name: "conjugate_angle_deg", Default: 30, Min: 5, Max: 85, Doc: "degrees from the shortening direction of each conjugate fracture set"},
			{Name: "conjugate_size_km", Default: 220, Min: 30, Max: 2000, Doc: "km; size of the conjugate fracture network's cells; banded to the query spacing inside Eval"},
			{Name: "offset_marker_amplitude", Default: 0.4, Min: 0, Max: 2, Doc: "rise of a strike-slip offset marker relative to a fold crest, in ridge heights"},
			{Name: "offset_marker_km", Default: 200, Min: 40, Max: 2000, Doc: "km; along-strike spacing of the offset markers; dropped when the query cannot show it"},
			{Name: "offset_slip_km", Default: 50, Min: 0, Max: 300, Doc: "km; lateral displacement of a marker across the belt axis"},
			{Name: "offset_width_km", Default: 60, Min: 10, Max: 500, Doc: "km; half-width of the shear zone over which the offset changes sign"},
			{Name: "intermontane_fraction", Default: 0.3, Min: 0, Max: 1, Doc: "share of a fold crest the intermontane basins between thrusts remove"},
			{Name: "intermontane_size_km", Default: 150, Min: 30, Max: 2000, Doc: "km; size of the along-strike clusters that enclose the basins; banded to the query spacing inside Eval"},
		},
	})
}

// foldBelt draws a fold train and a crack network inside a front-following
// envelope.
type foldBelt struct {
	extent
	distance         []float64    // per sample: km to the front on the overriding side, -1 unreached
	belt             []float64    // per sample: envelope × fold gate × segmentation × edge fade
	axis             [][3]float64 // per sample: unit fold axis, tangent to the sphere
	flaw             []float64    // per sample: inherited weakness in [-1, 1]
	stress           []float64    // per sample: recorded shortening strength, 0 to 1
	age              []float64    // per sample: orogeny-age fade, 1 fresh and 0 old
	boundaryStrength []float64    // per sample: smoothed 0.5..1 boundary-convergence factor
	meanSpacingKm    float64      // mean sample spacing, km
	amplitude        float64      // km
	// ridgeSpacing is the wavelength of the coarsest fold in the train, km.
	ridgeSpacing     float64
	warpAmplitude    float64 // km
	warpSize         float64 // km
	segmentSize      float64 // km
	valleyDepth      float64 // fraction of a crest
	variation        float64 // share the character field changes spacing and phase
	characterSize    float64 // km
	vergence         float64 // -1 to 1
	echelon          float64 // cycles of along-strike offset
	crackAmplitude   float64
	crackSize        float64      // km
	flawBend         float64      // cycles of phase bend per unit flaw
	boundary         *pathContext // smoothed plate boundaries, or nil
	boundaryReach    float64      // km
	boundarySpeed    float64      // km/My
	peakSize         float64      // km
	peakDepth        float64      // share of a crest
	peak             float64      // km, distance behind the front of the belt's crest
	forelandFraction float64      // share of a crest
	forelandOffset   float64      // km behind the crest
	forelandWidth    float64      // km, half-width
	backarcFraction  float64      // share of a crest
	backarcOffset    float64      // km in front of the crest
	backarcWidth     float64      // km, half-width
	damageRoughness  float64      // share of a crest
	damageSize       float64      // km
	conjugateAmp     float64      // share of a crest
	conjugateAngle   float64      // radians from the shortening direction
	conjugateSize    float64      // km
	offsetAmplitude  float64      // share of a crest
	offsetMarker     float64      // km, along-strike spacing
	offsetSlip       float64      // km, lateral displacement
	offsetWidth      float64      // km, half-width of the shear zone
	intermontaneFrac float64      // share of a crest
	intermontaneSize float64      // km
	reference        [3]float64   // unit along-strike reference, for the offset markers
	hasReference     bool         // reference is usable
	noise            valueNoise
}

func newFoldBelt(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	fold := world.Attribute(yaee.AttrFoldDirection)
	if fold == nil || fold.Type != yaee.Float64 || fold.Components != 3 {
		return nil, fmt.Errorf("needs the three-component float64 %s attribute", yaee.AttrFoldDirection)
	}
	maxFold := param(params, "max_fold_km", 500)
	ridgeSpacing := param(params, "ridge_spacing_km", 120)
	if !(maxFold > 0) || !(ridgeSpacing > 0) {
		return nil, fmt.Errorf("max_fold_km and ridge_spacing_km must be greater than 0")
	}
	n := world.NumSamples()
	b := &foldBelt{
		distance:         frontDistance(env, frontOverriding),
		meanSpacingKm:    env.MeanSpacingKm(),
		belt:             make([]float64, n),
		axis:             make([][3]float64, n),
		flaw:             make([]float64, n),
		stress:           make([]float64, n),
		age:              make([]float64, n),
		amplitude:        param(params, "amplitude_km", 2.5),
		ridgeSpacing:     ridgeSpacing,
		warpAmplitude:    param(params, "warp_amplitude_km", 30),
		warpSize:         param(params, "warp_size_km", 300),
		segmentSize:      param(params, "segment_size_km", 800),
		valleyDepth:      param(params, "valley_fraction", 0.5),
		variation:        param(params, "variation", 0.4),
		characterSize:    param(params, "character_size_km", 1600),
		vergence:         param(params, "vergence", 0.6),
		echelon:          param(params, "echelon", 0.5),
		crackAmplitude:   param(params, "crack_amplitude", 0.6),
		crackSize:        param(params, "crack_size_km", 250),
		flawBend:         param(params, "flaw_bend", 0.5),
		boundaryReach:    param(params, "boundary_reach_km", 300),
		boundarySpeed:    param(params, "boundary_speed_km_per_my", 100),
		peakSize:         param(params, "peak_size_km", 700),
		peakDepth:        param(params, "peak_depth", 0.5),
		forelandFraction: param(params, "foreland_fraction", 0.35),
		forelandOffset:   param(params, "foreland_offset_km", 350),
		forelandWidth:    param(params, "foreland_width_km", 250),
		backarcFraction:  param(params, "backarc_fraction", 0.25),
		backarcOffset:    param(params, "backarc_offset_km", 80),
		backarcWidth:     param(params, "backarc_width_km", 60),
		damageRoughness:  param(params, "damage_roughness", 0.3),
		damageSize:       param(params, "damage_size_km", 60),
		conjugateAmp:     param(params, "conjugate_amplitude", 0.3),
		conjugateAngle:   math.Pi / 180 * min(85, max(0, param(params, "conjugate_angle_deg", 30))),
		conjugateSize:    param(params, "conjugate_size_km", 220),
		offsetAmplitude:  param(params, "offset_marker_amplitude", 0.4),
		offsetMarker:     param(params, "offset_marker_km", 200),
		offsetSlip:       param(params, "offset_slip_km", 50),
		offsetWidth:      param(params, "offset_width_km", 60),
		intermontaneFrac: param(params, "intermontane_fraction", 0.3),
		intermontaneSize: param(params, "intermontane_size_km", 150),
		noise:            newValueNoise(seed),
	}
	// The plate boundary is a cleaner axis source than the per-sample fold
	// vector, and its kinematics say how hard the boundary is working.
	if boundary, err := newPathContext(env, yaee.PathPlateBoundary, seed^0x517cc1b727220a95, pathContextParams{
		DenseKm: 10, SmoothKm: 100, NoiseSize: 300,
	}); err == nil {
		b.boundary = boundary
	}
	peak := param(params, "peak_km", 150)
	widthOcean := param(params, "width_ocean_km", 120)
	widthLand := param(params, "width_land_km", 300)
	maxDistance := param(params, "max_distance_km", 700)
	segmentDepth := param(params, "segment_depth", 0.6)
	edgeTaper := param(params, "edge_taper_km", 150)
	flawSize := param(params, "flaw_size_km", 1200)
	stressKm := param(params, "stress_km", 500)
	maxAge := param(params, "max_age_my", 300)
	b.peak = peak

	foldMask := make([]float64, n)
	for i := range n {
		f := [3]float64{fold.Float64s[3*i], fold.Float64s[3*i+1], fold.Float64s[3*i+2]}
		foldMask[i] = min(1, lengthVec(f)*100/maxFold)
		b.axis[i] = normalizeVec(crossVec(world.Positions[i], f))
	}

	// The normal speed and tangent at the nearest plate boundary are piecewise
	// constant and jump at branch switches; reading them at the query point
	// would step the belt's height and crack orientation. Compute both per
	// sample and smooth them over a physical width so they are continuous
	// fields.
	if b.boundary != nil {
		b.boundaryStrength = make([]float64, n)
		for i := range b.boundaryStrength {
			b.boundaryStrength[i] = 1
		}
		parallelRange(n, func(lo, hi int) {
			for i := lo; i < hi; i++ {
				index, km := b.boundary.nearest(world.Positions[i])
				if index < 0 {
					continue
				}
				if speed, ok := b.boundary.motion(index); ok && b.boundarySpeed > 0 {
					compression := min(1, max(0, -speed)/b.boundarySpeed)
					b.boundaryStrength[i] = 0.5 + 0.5*compression
				}
				if b.boundaryReach > 0 && km < b.boundaryReach && lengthVec(b.axis[i]) > 0 {
					w := 1 - smoothstep(0.5*b.boundaryReach, b.boundaryReach, km)
					tangent := b.boundary.tangent(index)
					a := b.axis[i]
					b.axis[i] = normalizeVec([3]float64{
						(1-w)*a[0] + w*tangent[0],
						(1-w)*a[1] + w*tangent[1],
						(1-w)*a[2] + w*tangent[2],
					})
				}
			}
		})
		passes := smoothingPasses(100, env.MeanSpacingKm())
		b.boundaryStrength = smoothMask(env, b.boundaryStrength, passes)
		components := make([][]float64, 3)
		for c := range 3 {
			field := make([]float64, n)
			for i := range n {
				field[i] = b.axis[i][c]
			}
			components[c] = smoothMask(env, field, passes)
		}
		for i := range n {
			b.axis[i] = normalizeVec([3]float64{components[0][i], components[1][i], components[2][i]})
		}
	}

	edge := frontBoundaryDistance(env, frontOverriding)
	// The per-sample fold cue is patchy; gating each sample with it chops the
	// belt. Smoothing over the mesh turns it into connected belts, gated as a
	// whole.
	gate := smoothMask(env, foldMask, smoothingPasses(100, env.MeanSpacingKm()))

	// The recorded shortening sets how hard the belt is working. Without the
	// proxy, every belt is at full strength.
	proxy := world.Attribute(yaee.AttrSubductionShorteningProxy)
	full := 1.0
	if proxy != nil && proxy.Type == yaee.Float64 && proxy.Components == 3 && stressKm > 0 {
		for i := range n {
			m := math.Sqrt(
				proxy.Float64s[3*i]*proxy.Float64s[3*i] +
					proxy.Float64s[3*i+1]*proxy.Float64s[3*i+1] +
					proxy.Float64s[3*i+2]*proxy.Float64s[3*i+2])
			b.stress[i] = min(1, m/stressKm)
		}
		full = 0 // the proxy filled the field
	}
	if full != 0 {
		for i := range b.stress {
			b.stress[i] = 1
		}
	}

	// Orogeny age fades an old belt: it is lower and smoother. The attribute
	// is read per sample, with no mesh walk. It is 0 where there is no
	// orogeny, so those samples stay fresh.
	for i := range b.age {
		b.age[i] = 1
	}
	if orogenyAge := world.Attribute(yaee.AttrOrogenyAge); orogenyAge != nil && orogenyAge.Type == yaee.Float64 && orogenyAge.Components == 1 && maxAge > 0 {
		for i := range n {
			b.age[i] = max(0, 1-orogenyAge.Float64s[i]/maxAge)
		}
	}

	radius, sampleSpacing := env.Radius(), env.MeanSpacingKm()
	for i := range n {
		b.flaw[i] = b.noise.at(world.Positions[i], radius, flawSize, sampleSpacing)
	}
	strongest := -1
	strongestBelt := 0.0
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
		segment := b.noise.at(world.Positions[i], radius, b.segmentSize, sampleSpacing)
		b.belt[i] = envelope * g * (1 - segmentDepth + segmentDepth*(0.5+0.5*segment))
		if b.belt[i] > strongestBelt {
			strongestBelt, strongest = b.belt[i], i
		}
	}
	// The offset markers need an along-strike coordinate. The fold axis at
	// the belt's strongest sample is a stable strike reference; a belt whose
	// axes cancel everywhere has none and skips the markers.
	if strongest >= 0 && lengthVec(b.axis[strongest]) > 0 {
		b.reference, b.hasReference = b.axis[strongest], true
	}
	b.extent = extent{
		// The finest components of the train are banded inside Eval, so the
		// layer's declared scale is its coarsest fold.
		scaleKm: ridgeSpacing,
		bounds:  capOfMask(world.Positions, b.belt, marginRadians(world)),
	}
	return b, nil
}

// Name returns the registered type name.
func (b *foldBelt) Name() string { return FoldBelt }

// Eval interpolates the belt, axis, weakness and stress, then sums the fold
// train and the crack network. It is a surface feature and ignores p.Depth.
func (b *foldBelt) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	belt := min(1, max(0, SmoothField(env, p.P, b.belt)))
	if !(belt > negligible) {
		return fengine.Modifier{}
	}
	distance, ok := b.distanceAt(corners, weights)
	if !ok {
		return fengine.Modifier{}
	}
	var axis [3]float64
	for k := range 3 {
		for c := range 3 {
			axis[c] += weights[k] * b.axis[corners[k]][c]
		}
	}
	axis = normalizeVec(axis)
	flaw, stress := SmoothField(env, p.P, b.flaw), SmoothField(env, p.P, b.stress)
	// An old orogeny leaves a lower, smoother belt: the height keeps a
	// floor, and the fine fold ratios, the cracks, and the damage roughness
	// lose weight as the age fade goes to 0. The influence stays the
	// geometric belt mask.
	age := min(1, max(0, SmoothField(env, p.P, b.age)))
	height := 0.3 + 0.7*age
	detail := 0.25 + 0.75*age

	// The precomputed, smoothed boundary-convergence field sets how hard the
	// belt is working; the smoothed sample axis already carries the boundary
	// tangent blend.
	strength := 1.0
	if b.boundaryStrength != nil {
		strength = min(1, max(0.5, SmoothField(env, p.P, b.boundaryStrength)))
	}

	radius, spacing := env.Radius(), p.SpacingKm
	// One long-wavelength character field per region: it shifts the phase and
	// changes the spacing, so two belts are not the same fold sequence
	// stamped at two places.
	character := b.noise.at(p.P, radius, b.characterSize, spacing)
	localSpacing := max(20, b.ridgeSpacing*(1+b.variation*character))
	warp := b.warpAmplitude * b.noise.at(p.P, radius, b.warpSize, spacing)
	segment := b.noise.at(p.P, radius, b.segmentSize, spacing)
	// En-echelon: the segments' phase is offset along the belt, so folds
	// overlap and step instead of running continuously.
	phase := (distance+warp)/localSpacing +
		0.5*(1+character) + b.echelon*segment + b.flawBend*flaw

	// The fold train: several incommensurate wavelengths, each with the same
	// asymmetric limb shape. A component finer than the query can show is
	// left out, as noise octaves are.
	var train, norm float64
	width := 0.5 - 0.25*b.vergence
	for k, ratio := range foldRatios {
		wavelength := localSpacing / ratio
		band := 1.0
		if spacing > 0 {
			// Fade a harmonic out smoothly as its wavelength approaches the
			// query band limit instead of switching it off at a contour in
			// space (localSpacing varies with the character noise).
			band = smoothstep(2*spacing, 2.5*spacing, wavelength)
			if !(band > 0) {
				continue
			}
		}
		weight := band / float64(k+1)
		if k > 0 {
			weight *= math.Pow(detail, float64(k))
		}
		frac := phase * ratio
		frac -= math.Floor(frac)
		var tri float64
		if frac < width {
			tri = 1 - smoothstep(0, width, frac)
		} else {
			tri = smoothstep(width, 1, frac)
		}
		train += weight * tri
		norm += weight
	}
	if norm == 0 {
		return fengine.Modifier{}
	}
	train /= norm
	crest := smoothstep(0.35, 1, train)
	trough := smoothstep(0.35, 1, 1-train)
	// The peak field clusters the highest ground into massifs instead of
	// letting every crest reach the same height.
	peak := b.noise.at(p.P, radius, b.peakSize, spacing)
	crest *= 1 - b.peakDepth + b.peakDepth*(0.5+0.5*peak)
	// Mostly a raised belt, cut by troughs: a zero-mean wave leaves most of
	// the belt too close to black to read.
	profile := 0.3 + 0.7*crest - b.valleyDepth*trough

	// The foreland low sits gently behind the belt on the landward side; the
	// back-arc low is narrower and closer to the front on the oceanward side.
	// Both are tied to the same front distance as the belt, and both are
	// skipped when the query cannot show their width.
	if b.forelandFraction > 0 && (spacing <= 0 || b.forelandWidth >= spacing) {
		profile -= b.forelandFraction * basinBump((distance-(b.peak+b.forelandOffset))/b.forelandWidth)
	}
	if b.backarcFraction > 0 && (spacing <= 0 || b.backarcWidth >= spacing) {
		profile -= b.backarcFraction * basinBump((distance-(b.peak-b.backarcOffset))/b.backarcWidth)
	}

	// Intermontane basins: enclosed lows on the troughs between adjacent
	// thrust ridges, so they are tied to the same front distance through the
	// fold phase. The along-strike cluster field keeps them basins instead of
	// a continuous synclinal valley; it is banded like every other noise.
	if b.intermontaneFrac > 0 {
		cluster := b.noise.at(p.P, radius, b.intermontaneSize, spacing)
		profile -= b.intermontaneFrac * detail * trough * smoothstep(0.1, 0.6, cluster)
	}

	// Cracks: the zero set of a warped noise field, elongated along the fold
	// axis, is a connected and branching fracture network rather than bands.
	// Around them, a damage zone adds high-frequency roughness, banded to
	// the query spacing like every other octave.
	if b.crackAmplitude > 0 || b.damageRoughness > 0 {
		crack := b.noise.at(stretchAlong(p.P, axis, 2.5), radius, b.crackSize, spacing)
		if b.crackAmplitude > 0 {
			profile += b.crackAmplitude * detail * (1 - smoothstep(0.02, 0.3, math.Abs(crack)))
		}
		if b.damageRoughness > 0 {
			damage := 1 - smoothstep(0.05, 0.45, math.Abs(crack))
			if damage > 0 {
				rough := b.noise.at(stretchAlong(p.P, axis, 1.5), radius, b.damageSize, spacing)
				profile += b.damageRoughness * detail * damage * rough
			}
		}
	}

	// Conjugate fractures: two more crack families, each at a conjugate angle
	// to the shortening direction, so they cross the axial network. Each set
	// is banded to the query spacing like the axial one.
	if b.conjugateAmp > 0 && (spacing <= 0 || b.conjugateSize >= spacing) {
		shorten := crossVec(p.P, axis)
		for _, turn := range [...]float64{1, -1} {
			direction := rotateTangent(p.P, shorten, turn*b.conjugateAngle)
			crack := b.noise.at(stretchAlong(p.P, direction, 2.5), radius, b.conjugateSize, spacing)
			profile += b.conjugateAmp * detail * (1 - smoothstep(0.02, 0.3, math.Abs(crack)))
		}
	}

	// Strike-slip markers: short lineaments crossing the belt, displaced
	// along strike by an offset that changes sign across the belt axis, so
	// the fold train reads as laterally offset. The pattern is dropped when
	// the query cannot show its spacing, and its lines widen with the spacing.
	if b.offsetAmplitude > 0 && b.hasReference && b.offsetMarker > 0 && (spacing <= 0 || b.offsetMarker >= 2*spacing) {
		along := dotVec(p.P, b.reference) * radius
		shear := 2*smoothstep(-b.offsetWidth, b.offsetWidth, distance-b.peak) - 1
		markerPhase := (along - b.offsetSlip*shear) / b.offsetMarker
		frac := markerPhase - math.Floor(markerPhase)
		halfWidth := max(0.12, 0.5*spacing/b.offsetMarker)
		marker := 1 - smoothstep(0, halfWidth, min(frac, 1-frac))
		reach := 1 - smoothstep(b.offsetWidth, 2*b.offsetWidth, math.Abs(distance-b.peak))
		profile += b.offsetAmplitude * detail * marker * reach
	}

	dz := b.amplitude * belt * (0.5 + 0.5*stress) * strength * height * profile
	return fengine.Modifier{DZ: dz, Influence: min(1, belt)}
}

// distanceAt interpolates the per-sample front distance over the triangle's
// corners that belong to the same nearest front, so neither an unreached corner
// nor a corner on another overriding plate whose front is thousands of km away
// pulls the phase across a seam. ok is false when no corner has a distance.
func (b *foldBelt) distanceAt(corners [3]int32, weights [3]float64) (float64, bool) {
	nearest := math.Inf(1)
	for k := range 3 {
		if d := b.distance[corners[k]]; d >= 0 && d < nearest {
			nearest = d
		}
	}
	if math.IsInf(nearest, 1) {
		return 0, false
	}
	tolerance := nearest + 3*b.meanSpacingKm
	var distance, total float64
	for k := range 3 {
		if d := b.distance[corners[k]]; d >= 0 && d <= tolerance {
			distance += weights[k] * d
			total += weights[k]
		}
	}
	if !(total > 0) {
		return 0, false
	}
	return distance / total, true
}

// basinBump is a compact bump: 1 at t = 0 and 0 with zero slope at |t| = 1,
// so a basin has no rim where it ends.
func basinBump(t float64) float64 {
	if math.Abs(t) >= 1 {
		return 0
	}
	u := 1 - t*t
	return u * u
}

// rotateTangent turns the unit tangent v about the unit normal n by angle
// radians. v must be tangent to n, so the result stays in the tangent plane.
func rotateTangent(n, v [3]float64, angle float64) [3]float64 {
	sin, cos := math.Sincos(angle)
	perp := crossVec(n, v)
	return [3]float64{
		v[0]*cos + perp[0]*sin,
		v[1]*cos + perp[1]*sin,
		v[2]*cos + perp[2]*sin,
	}
}

// stretchAlong returns p with its component along the unit axis divided by
// stretch, so noise sampled there varies more slowly along the axis.
func stretchAlong(p, axis [3]float64, stretch float64) [3]float64 {
	if stretch <= 1 {
		return p
	}
	d := dotVec(p, axis)
	f := 1/stretch - 1
	return [3]float64{
		p[0] + f*d*axis[0],
		p[1] + f*d*axis[1],
		p[2] + f*d*axis[2],
	}
}

// smoothMask averages a per-sample mask over a k-nearest-neighbour graph of
// the sample positions, one pass per iteration. It turns a patchy cue into a
// connected region; at 25 km spacing, 15 passes reach about 100 km. The graph
// comes from the positions (kd-tree), not from the mesh's triangulation.
func smoothMask(env *fengine.Env, mask []float64, iterations int) []float64 {
	graph, err := sampleNeighbourContext(env, 6)
	if err != nil || graph == nil {
		return mask
	}
	offsets, neighbours := graph.offsets, graph.neighbours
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
