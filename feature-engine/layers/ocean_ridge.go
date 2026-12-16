// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// OceanRidge raises oceanic crust that formed recently at a spreading ridge,
// so the axis stands above the older seafloor beside it. Its parameters are
// amplitude_km (1.5), roughness (0.25), feature_size_km (600), and
// age_scale_my (60), the age at which the rise falls to 1/e.
const OceanRidge = "ocean_ridge"

func init() {
	fengine.Register(OceanRidge, newOceanRidge)
	fengine.Describe(OceanRidge, fengine.FeatureInfo{
		Summary: "Raises oceanic crust by how recently it formed at a ridge, giving the spreading axis a broad rise that fades with crustal age.",
		LookFor: "Long bands along the mid-ocean ridges, brightest at the axis and fading outward, following the ridge directions in the oceanic-age bands. Nothing should appear on continental crust.",
		Term:    "Mid-ocean ridge",
		Link:    "https://en.wikipedia.org/wiki/Mid-ocean_ridge",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 1.5, Min: 0, Max: 5, Doc: "km; peak rise at zero crustal age"},
			{Name: "roughness", Default: 0.25, Min: 0, Max: 1, Doc: "share of the amplitude the noise may add or remove"},
			{Name: "feature_size_km", Default: 600, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
			{Name: "age_scale_my", Default: 60, Min: 1, Max: 300, Doc: "My; crustal age at which the rise falls to 1/e"},
		},
	})
}

// oceanRidge raises young oceanic crust.
type oceanRidge struct {
	extent
	mask        []float64 // per sample: 1 on the youngest ocean floor, 0 on old or continental crust
	amplitude   float64   // km
	roughness   float64   // share of amplitude the noise may change
	featureSize float64   // km
	noise       valueNoise
}

func newOceanRidge(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	crust := world.Attribute(yaee.AttrCrustType)
	age := world.Attribute(yaee.AttrOceanicAge)
	if crust == nil || age == nil || crust.Type != yaee.Uint8 || age.Type != yaee.Float64 {
		return nil, fmt.Errorf("needs the %s and %s attributes", yaee.AttrCrustType, yaee.AttrOceanicAge)
	}
	scale := param(params, "age_scale_my", 60)
	mask := make([]float64, len(crust.Uint8s))
	for i := range mask {
		if crust.Uint8s[i] != yaee.CrustOceanic {
			continue
		}
		mask[i] = math.Exp(-age.Float64s[i] / scale)
	}
	featureSize := param(params, "feature_size_km", 600)
	return &oceanRidge{
		extent: extent{
			scaleKm: 2 * featureSize,
			bounds:  capOfMask(world.Positions, mask, marginRadians(world)),
		},
		mask:        mask,
		amplitude:   param(params, "amplitude_km", 1.5),
		roughness:   param(params, "roughness", 0.25),
		featureSize: featureSize,
		noise:       newValueNoise(seed),
	}, nil
}

// Name returns the registered type name.
func (o *oceanRidge) Name() string { return OceanRidge }

// Eval interpolates the young-ocean mask at p and raises it.
func (o *oceanRidge) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	return raiseByMask(p, env, o.mask, o.amplitude, o.roughness, o.featureSize, o.noise)
}
