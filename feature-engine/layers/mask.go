// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import "github.com/maloquacious/yaee/feature-engine"

// raiseByMask interpolates a per-sample mask at p and turns it into a noisy
// rise: amplitude × mask × (1 + roughness × noise). The interpolation is the
// smooth quadratic lookup, so a mask boundary is not a straight triangle edge.
// The influence is the interpolated mask, so it is 0 exactly where the feature
// does not apply. The noise is banded to the query's spacing before it is
// added.
func raiseByMask(p fengine.Query, env *fengine.Env, mask []float64, amplitude, roughness, featureSize float64, noise valueNoise) fengine.Modifier {
	m := min(1, max(0, SmoothField(env, p.P, mask)))
	if !(m > negligible) {
		return fengine.Modifier{}
	}
	dz := amplitude * m * (1 + roughness*noise.at(p.P, env.Radius(), featureSize, p.SpacingKm))
	return fengine.Modifier{DZ: max(0, dz), Influence: min(1, m)}
}
