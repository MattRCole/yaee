// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee/feature-engine"
)

// Trench carves the narrow deep trough along subduction fronts, on the
// downgoing side of each front. It is a stylized trench profile, not a record
// of one: YAEE's front snapshots are one-step cues, not trench geometry.
//
// The side comes from stable plate identities (see frontDistance). Only the
// latest interval's fronts are used.
//
// Parameters: depth_km (4), the greatest trough depth; width_km (50), the
// Gaussian width; max_distance_km (500); roughness (0.3); feature_size_km
// (400).
const Trench = "trench"

func init() {
	fengine.Register(Trench, newTrench)
	fengine.Describe(Trench, fengine.FeatureInfo{
		Group:   fengine.GroupBoundaries,
		Summary: "Carves a narrow trough along the downgoing side of subduction fronts, like an oceanic trench. It is a stylized profile from a front cue, not recorded trench geometry.",
		LookFor: "A thin dark line hugging one side of subduction fronts, inside oceanic crust, following the front's bends. It should not form a symmetric ring around the front, and it should fade where plates no longer converge.",
		Term:    "Oceanic trench",
		Link:    "https://en.wikipedia.org/wiki/Oceanic_trench",
		Params: []fengine.ParamSpec{
			{Name: "depth_km", Default: 4, Min: 0, Max: 11, Doc: "km; greatest trough depth at the front"},
			{Name: "width_km", Default: 50, Min: 10, Max: 300, Doc: "km; Gaussian width of the trough"},
			{Name: "max_distance_km", Default: 500, Min: 50, Max: 3000, Doc: "km; beyond this from a front the layer is zero"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the depth the noise may add or remove"},
			{Name: "feature_size_km", Default: 400, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// trench lowers a trough along the downgoing side of subduction fronts.
type trench struct {
	extent
	profile     []float64 // per sample: negative trough depth, 0 outside
	mask        []float64 // per sample: trough profile, 1 at the front
	depth       float64   // km
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newTrench(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	widthKm := param(params, "width_km", 50)
	maxDistanceKm := param(params, "max_distance_km", 500)
	if !(widthKm > 0) || !(maxDistanceKm > 0) {
		return nil, fmt.Errorf("width_km and max_distance_km must be greater than 0")
	}
	n := env.World.NumSamples()
	t := &trench{
		profile:     make([]float64, n),
		mask:        make([]float64, n),
		depth:       param(params, "depth_km", 4),
		roughness:   param(params, "roughness", 0.3),
		featureSize: param(params, "feature_size_km", 400),
		noise:       newValueNoise(seed),
	}
	for i, d := range frontDistance(env, frontDowngoing) {
		if d < 0 || d > maxDistanceKm {
			continue
		}
		x := d / widthKm
		fall := math.Exp(-0.5*x*x) * (1 - smoothstep(0.8*maxDistanceKm, maxDistanceKm, d))
		t.profile[i] = -t.depth * fall
		t.mask[i] = fall
	}
	t.extent = extent{
		scaleKm: 2 * widthKm,
		bounds:  capOfMask(env.World.Positions, t.mask, marginRadians(env.World)),
	}
	return t, nil
}

// Name returns the registered type name.
func (t *trench) Name() string { return Trench }

// Eval interpolates the trough and roughens its depth. It never raises.
func (t *trench) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	mask := min(1, max(0, SmoothField(env, p.P, t.mask)))
	if !(mask > negligible) {
		return fengine.Modifier{}
	}
	dz := SmoothField(env, p.P, t.profile) * (1 + t.roughness*t.noise.at(p.P, env.Radius(), t.featureSize, p.SpacingKm))
	dz = min(0, dz)
	if math.Abs(dz) < negligible {
		return fengine.Modifier{}
	}
	return fengine.Modifier{DZ: dz, Influence: min(1, mask)}
}
