// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// CollisionBelt raises a noisy plateau over the surviving footprint of
// continental collision events, strongest where their influence is greatest.
// Its parameters are amplitude_km (2.5), roughness (0.3), and
// feature_size_km (600).
const CollisionBelt = "collision_belt"

func init() {
	fengine.Register(CollisionBelt, newCollisionBelt)
	fengine.Describe(CollisionBelt, fengine.FeatureInfo{
		Group:   fengine.GroupOrogens,
		Summary: "Raises a noisy plateau over the surviving footprint of continental-collision events, strongest at the suture and fading outward.",
		LookFor: "Broad high ground inside continents, centred on collision zones rather than coasts; irregular, diffuse edges. It can be weak or absent where later subduction replaced the footprint.",
		Term:    "Continental collision",
		Link:    "https://en.wikipedia.org/wiki/Continental_collision",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 2.5, Min: 0, Max: 8, Doc: "km; peak rise where the collision influence is 1"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the amplitude the noise may add or remove"},
			{Name: "feature_size_km", Default: 600, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// collisionBelt raises the survivors of collision footprints.
type collisionBelt struct {
	extent
	mask        []float64 // per sample: greatest surviving collision influence
	amplitude   float64   // km
	roughness   float64   // share of amplitude the noise may change
	featureSize float64   // km
	noise       valueNoise
}

func newCollisionBelt(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	mask := collisionInfluence(world)
	featureSize := param(params, "feature_size_km", 600)
	return &collisionBelt{
		extent: extent{
			scaleKm: 2 * featureSize,
			bounds:  capOfMask(world.Positions, mask, marginRadians(world)),
		},
		mask:        mask,
		amplitude:   param(params, "amplitude_km", 2.5),
		roughness:   param(params, "roughness", 0.3),
		featureSize: featureSize,
		noise:       newValueNoise(seed),
	}, nil
}

// Name returns the registered type name.
func (c *collisionBelt) Name() string { return CollisionBelt }

// Eval interpolates the collision footprint at p and raises it.
func (c *collisionBelt) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	return raiseByMask(p, env, c.mask, c.amplitude, c.roughness, c.featureSize, c.noise)
}

// collisionInfluence returns, per sample, the greatest surviving collision
// footprint weight across all COLL events, in [0, 1].
func collisionInfluence(world *yaee.World) []float64 {
	mask := make([]float64, world.NumSamples())
	for _, event := range world.CollisionHistory {
		for _, s := range event.Samples {
			if s.Sample < 0 || int(s.Sample) >= len(mask) {
				continue
			}
			mask[s.Sample] = max(mask[s.Sample], s.Influence)
		}
	}
	return mask
}
