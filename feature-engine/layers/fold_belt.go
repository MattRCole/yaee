// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// FoldBelt raises ridged relief over crust that YAEE recorded as folded,
// with the ridges elongated along the fold axis so a belt reads as parallel
// crests rather than an even dome. The fold axis is perpendicular to
// fold_direction, the direction the subducting plate moved relative to the
// sample's plate.
//
// It is a stylized texture from a cue, not a measured fold or thrust fault:
// YAEE records no fold wavelength, amplitude, or fault geometry.
//
// Parameters: amplitude_km (2), max_fold_km (500), stretch (3),
// feature_size_km (150).
const FoldBelt = "fold_belt"

func init() {
	fengine.Register(FoldBelt, newFoldBelt)
	fengine.Describe(FoldBelt, fengine.FeatureInfo{
		Summary: "Raises ridged relief over folded crust, with ridges running along the fold axis. It is a stylized texture from YAEE's fold cue, not measured fold geometry.",
		LookFor: "Parallel crests and troughs along convergent margins, strongest where the recorded fold direction is long (a lot of convergence) and fading where it is short. The crests should follow the belt, not cross it.",
		Term:    "Fold and thrust belt",
		Link:    "https://en.wikipedia.org/wiki/Fold_and_thrust_belt",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 2, Min: 0, Max: 8, Doc: "km; peak rise where the mask is 1"},
			{Name: "max_fold_km", Default: 500, Min: 50, Max: 5000, Doc: "km; fold-direction length (100 km per unit) at which the mask is 1"},
			{Name: "stretch", Default: 3, Min: 1, Max: 8, Doc: "how many times longer the ridges are along the fold axis than across it"},
			{Name: "feature_size_km", Default: 150, Min: 50, Max: 2000, Doc: "km; size of the ridge texture's base features"},
		},
	})
}

// foldBelt raises anisotropic ridges where the fold cue is strong.
type foldBelt struct {
	extent
	mask        []float64   // per sample: fold strength, 0 to 1
	axis        [][3]float64 // per sample: unit fold axis, tangent to the sphere
	amplitude   float64     // km
	stretch     float64     // along-axis elongation
	featureSize float64     // km
	noise       valueNoise
}

func newFoldBelt(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	fold := world.Attribute(yaee.AttrFoldDirection)
	if fold == nil || fold.Type != yaee.Float64 || fold.Components != 3 {
		return nil, fmt.Errorf("needs the three-component float64 %s attribute", yaee.AttrFoldDirection)
	}
	maxFold := param(params, "max_fold_km", 500)
	if !(maxFold > 0) {
		return nil, fmt.Errorf("max_fold_km must be greater than 0")
	}
	n := world.NumSamples()
	b := &foldBelt{
		mask:        make([]float64, n),
		axis:        make([][3]float64, n),
		amplitude:   param(params, "amplitude_km", 2),
		stretch:     max(1, param(params, "stretch", 3)),
		featureSize: param(params, "feature_size_km", 150),
		noise:       newValueNoise(seed),
	}
	for i := range n {
		f := [3]float64{fold.Float64s[3*i], fold.Float64s[3*i+1], fold.Float64s[3*i+2]}
		// The direction's length is the convergence in units of 100 km.
		b.mask[i] = min(1, lengthVec(f)*100/maxFold)
		b.axis[i] = normalizeVec(crossVec(world.Positions[i], f))
	}
	b.extent = extent{
		scaleKm: b.featureSize,
		bounds:  capOfMask(world.Positions, b.mask, marginRadians(world)),
	}
	return b, nil
}

// Name returns the registered type name.
func (b *foldBelt) Name() string { return FoldBelt }

// Eval interpolates the fold mask and axis, then samples ridge noise in a
// frame stretched along the axis. It is a surface feature and ignores
// p.Depth.
func (b *foldBelt) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	m := weights[0]*b.mask[corners[0]] + weights[1]*b.mask[corners[1]] + weights[2]*b.mask[corners[2]]
	if !(m > 0) {
		return fengine.Modifier{}
	}
	var axis [3]float64
	for k := range 3 {
		axis[0] += weights[k] * b.axis[corners[k]][0]
		axis[1] += weights[k] * b.axis[corners[k]][1]
		axis[2] += weights[k] * b.axis[corners[k]][2]
	}
	axis = normalizeVec(axis)
	n := b.noise.at(stretchAlong(p.P, axis, b.stretch), env.Radius(), b.featureSize, p.SpacingKm)
	// 1 - |n| is a crest wherever the noise crosses zero; squaring sharpens
	// the crest and flattens the troughs.
	ridge := 1 - math.Abs(n)
	return fengine.Modifier{DZ: b.amplitude * m * ridge * ridge, Influence: m}
}

// stretchAlong returns p with its component along the unit axis divided by
// stretch. Noise sampled there varies stretch times more slowly along the
// axis, so its features are that many times longer in that direction.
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
