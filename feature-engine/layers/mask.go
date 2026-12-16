// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import "github.com/maloquacious/yaee/feature-engine"

// raiseByMask interpolates a per-sample mask at p and turns it into a noisy
// rise: amplitude × mask × (1 + roughness × noise). The influence is the
// interpolated mask, so it is 0 exactly where the feature does not apply.
// The noise is banded to the query's spacing before it is added.
func raiseByMask(p fengine.Query, env *fengine.Env, mask []float64, amplitude, roughness, featureSize float64, noise valueNoise) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	m := weights[0]*mask[corners[0]] +
		weights[1]*mask[corners[1]] +
		weights[2]*mask[corners[2]]
	if !(m > 0) {
		return fengine.Modifier{}
	}
	dz := amplitude * m * (1 + roughness*noise.at(p.P, env.Radius(), featureSize, p.SpacingKm))
	return fengine.Modifier{DZ: max(0, dz), Influence: min(1, m)}
}
