// SPDX-License-Identifier: AGPL-3.0-or-later

// Package layers holds the registered feature types. Importing it registers
// them with fengine.
package layers

import (
	"fmt"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// The orogeny belt feature types raise a noisy ridge over continental crust
// whose last mountain building was of one kind, fading with the orogeny's age.
//
// Their parameters are amplitude_km (default 2), roughness (0.35), the share
// of the amplitude the noise may add or remove; feature_size_km (800), the
// size of the noise; and max_age_my (200), the age at which a belt has faded
// to nothing. A max_age_my of 0 keeps full strength at any age.
const (
	// AndeanBelt marks subduction under the plate: an oceanic plate
	// descended beneath it.
	AndeanBelt = "andean_belt"
	// HimalayanBelt marks continental collision.
	HimalayanBelt = "himalayan_belt"
)

func init() {
	fengine.Register(AndeanBelt, newOrogenyBelt(yaee.OrogenyAndean))
	fengine.Register(HimalayanBelt, newOrogenyBelt(yaee.OrogenyHimalayan))
	fengine.Describe(AndeanBelt, fengine.FeatureInfo{
		Group: fengine.GroupOrogens,
		Summary: "Raises a noisy ridge over continental crust whose last mountain building was " +
			"Andean, meaning an oceanic plate subducted beneath it. The ridge fades as the orogeny ages.",
		LookFor: "Elongated belts along convergent margins rather than round blobs; strongest on young " +
			"Andean margins; broken, irregular texture from the noise rather than a perfectly smooth dome.",
		Term: "Andean orogeny",
		Link: "https://en.wikipedia.org/wiki/Andean_orogeny",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 2, Min: 0, Max: 8, Doc: "km; peak rise where the mask is 1"},
			{Name: "roughness", Default: 0.35, Min: 0, Max: 1, Doc: "share of the amplitude the noise may add or remove"},
			{Name: "feature_size_km", Default: 800, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
			{Name: "max_age_my", Default: 200, Min: 0, Max: 500, Doc: "My; orogeny age at which the belt has faded to nothing, 0 to never fade"},
		},
	})
	fengine.Describe(HimalayanBelt, fengine.FeatureInfo{
		Group: fengine.GroupOrogens,
		Summary: "Raises a noisy ridge over continental crust whose last mountain building was " +
			"Himalayan, meaning two continents collided. The ridge fades as the orogeny ages.",
		LookFor: "Broad, elongated high ground inside continents at collision zones, not thin lines along " +
			"coasts; it should overlap the collision footprints in the event map; irregular edges from the noise.",
		Term: "Himalayan orogeny",
		Link: "https://en.wikipedia.org/wiki/Himalayan_orogeny",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 2, Min: 0, Max: 8, Doc: "km; peak rise where the mask is 1"},
			{Name: "roughness", Default: 0.35, Min: 0, Max: 1, Doc: "share of the amplitude the noise may add or remove"},
			{Name: "feature_size_km", Default: 800, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
			{Name: "max_age_my", Default: 200, Min: 0, Max: 500, Doc: "My; orogeny age at which the belt has faded to nothing, 0 to never fade"},
		},
	})
}

// newOrogenyBelt returns a constructor for one kind of orogeny.
func newOrogenyBelt(kind uint8) fengine.Constructor {
	return func(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
		world := env.World
		orogeny := world.Attribute(yaee.AttrOrogenyType)
		if orogeny == nil || orogeny.Type != yaee.Uint8 || orogeny.Components != 1 {
			return nil, fmt.Errorf("needs the %s uint8 attribute", yaee.AttrOrogenyType)
		}
		age := world.Attribute(yaee.AttrOrogenyAge)
		maxAge := param(params, "max_age_my", 200)
		mask := make([]float64, len(orogeny.Uint8s))
		for i, have := range orogeny.Uint8s {
			if have != kind {
				continue
			}
			m := 1.0
			if age != nil && age.Type == yaee.Float64 && age.Components == 1 && maxAge > 0 {
				m = max(0, 1-age.Float64s[i]/maxAge)
			}
			mask[i] = m
		}
		// A Himalayan orogeny label covers the whole collision influence disc,
		// including its rim where the collision itself barely raised anything.
		// When the world has COLL footprints, weight the belt by the surviving
		// collision influence so it fades to zero like the collision did
		// instead of ending as a flat-topped cliff. Files without COLL keep
		// the orogeny-type mask.
		if kind == yaee.OrogenyHimalayan && len(world.CollisionHistory) > 0 {
			collision := collisionInfluence(world)
			for i := range mask {
				if mask[i] > 0 {
					mask[i] *= collision[i]
				}
			}
		}
		featureSize := param(params, "feature_size_km", 800)
		return &orogenyBelt{
			extent: extent{
				scaleKm: 2 * featureSize,
				bounds:  capOfMask(world.Positions, mask, marginRadians(world)),
			},
			kind:        kind,
			mask:        mask,
			amplitude:   param(params, "amplitude_km", 2),
			roughness:   param(params, "roughness", 0.35),
			featureSize: featureSize,
			noise:       newValueNoise(seed),
		}, nil
	}
}

// orogenyBelt raises the surface where YAEE's last orogeny was of one kind.
type orogenyBelt struct {
	extent
	kind        uint8
	mask        []float64 // per sample: 1 at a fresh orogeny, fading with age
	amplitude   float64   // km
	roughness   float64   // share of amplitude the noise may change
	featureSize float64   // km
	noise       valueNoise
}

// Name returns the registered type name.
func (a *orogenyBelt) Name() string {
	if a.kind == yaee.OrogenyHimalayan {
		return HimalayanBelt
	}
	return AndeanBelt
}

// Eval interpolates the orogeny mask at p and raises it by the amplitude
// changed by the noise. It is a surface feature and ignores p.Depth.
func (a *orogenyBelt) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	return raiseByMask(p, env, a.mask, a.amplitude, a.roughness, a.featureSize, a.noise)
}

// param returns params[name], or def when it is absent.
func param(params fengine.Params, name string, def float64) float64 {
	if v, ok := params[name]; ok {
		return v
	}
	return def
}
