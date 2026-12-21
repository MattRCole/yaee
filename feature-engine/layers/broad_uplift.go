// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee/feature-engine"
)

// BroadUplift raises and lowers the surface over thousands of kilometres as
// assumed dynamic topography: a sum of a few very broad, smooth seeded domes
// and lows, positive and negative, with an optional degree-one tilt. It is a
// scenario assumption, not an inference: YAEE records no vertical-motion
// field, no mechanism attribution, and no datum-relative rates, so the field
// is invented. It is not a mountain belt, a rift, a basin-and-range, or an
// erosion model: its slopes are continental in scale and gentle, and it moves
// the datum under other layers rather than building relief on them.
//
// Dome centres are seeded points of the sphere, kept apart by about their
// radius, so neighbouring domes overlap and sum into swells, saddles, and sag
// basins. Each dome is (1 − (d/r)²)² up to its radius, which reaches zero with
// zero slope. Signs alternate around a seeded start, so a world has both
// swells and lows. The sum is soft-capped by amplitude_km with tanh, so the
// domes never exceed it. The tilt is tilt_km × (p · axis) along a seeded axis:
// ±tilt_km at the poles of that axis and zero on its great circle. The field
// applies to both continental and oceanic crust, because mantle flow does not
// stop at a coastline. The datum is sea level: the alternating signs keep the
// mean near zero, and the tilt integrates to zero over the sphere.
//
// Parameters: swells (5), the number of domes and lows; radius_km (3500), the
// greatest dome radius; amplitude_km (0.8), the cap on the combined domes and
// lows; tilt_km (0.3), the peak tilt, 0 to disable it.
const BroadUplift = "broad_uplift"

func init() {
	fengine.Register(BroadUplift, newBroadUplift)
	fengine.Describe(BroadUplift, fengine.FeatureInfo{
		Group:   fengine.GroupBasins,
		Summary: "Raises and lowers the surface over thousands of kilometres as assumed dynamic topography: broad swells and sag basins with an optional global tilt. This is a scenario assumption: YAEE records no vertical-motion field or mechanism.",
		LookFor: "Very large, very gentle highs and lows, thousands of km across and only a few hundred metres to about a km tall, with no crest line, rim, or fault. They should read as the warp under continents and oceans, not as mountains: slopes stay tiny, and both a swell and a sag appear somewhere. The optional tilt raises one hemisphere and lowers the other.",
		Term:    "Dynamic topography",
		Link:    "https://en.wikipedia.org/wiki/Dynamic_topography",
		Params: []fengine.ParamSpec{
			{Name: "swells", Default: 5, Min: 0, Max: 24, Doc: "count; number of broad domes and lows"},
			{Name: "radius_km", Default: 3500, Min: 500, Max: 12000, Doc: "km; greatest dome radius"},
			{Name: "amplitude_km", Default: 0.8, Min: 0, Max: 5, Doc: "km; cap on the combined domes and lows"},
			{Name: "tilt_km", Default: 0.3, Min: 0, Max: 3, Doc: "km; peak tilt at the poles of its axis; 0 disables it"},
		},
	})
}

// broadDome is one very broad swell or sag: a centre, a radius, and a signed
// share of the amplitude.
type broadDome struct {
	centre   [3]float64
	radiusKm float64
	rise     float64 // signed share, about -1 to 1, before the soft cap
}

// broadUplift sums broad domes and an optional tilt.
type broadUplift struct {
	extent
	domes     []broadDome
	amplitude float64 // km, cap on the combined domes and lows
	tilt      float64 // km, peak of the tilt
	axis      [3]float64
}

func newBroadUplift(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	count := int(math.Round(param(params, "swells", 5)))
	if count < 0 {
		count = 0
	}
	maxRadius := param(params, "radius_km", 3500)
	amplitude := param(params, "amplitude_km", 0.8)
	tilt := param(params, "tilt_km", 0.3)
	if count > 0 && !(maxRadius > 0) {
		return nil, fmt.Errorf("radius_km must be greater than 0")
	}
	if amplitude < 0 {
		return nil, fmt.Errorf("amplitude_km must be at least 0")
	}
	if tilt < 0 {
		return nil, fmt.Errorf("tilt_km must be at least 0")
	}
	layer := &broadUplift{amplitude: amplitude, tilt: tilt, axis: tiltAxis(seed)}
	layer.domes = make([]broadDome, count)
	start := 1.0
	if hash01(seed, 0, 0, 0) < 0.5 {
		start = -1
	}
	minRadius, widest := math.Inf(1), 0.0
	for i := range count {
		sign := start
		if i%2 == 1 {
			sign = -sign
		}
		r := maxRadius * (0.55 + 0.45*hash01(seed, int64(i), 1, 0))
		layer.domes[i] = broadDome{
			radiusKm: r,
			rise:     sign * (0.5 + 0.5*hash01(seed, int64(i), 2, 0)),
		}
		minRadius = min(minRadius, r)
		widest = max(widest, r)
	}
	centres := spacedCentres(seed, count, 1.2*maxRadius/world.Config.Radius)
	for i := range count {
		layer.domes[i].centre = centres[i]
	}
	scale := 0.0
	bounds := fengine.WholeSphere()
	switch {
	case count > 0:
		scale = 2 * minRadius
		if !(tilt > 0) {
			bounds = capOfCentres(centres, widest/world.Config.Radius, marginRadians(world))
		}
	case tilt > 0:
		// A tilt is one half-wave across the sphere.
		scale = math.Pi * world.Config.Radius
	}
	layer.extent = extent{scaleKm: scale, bounds: bounds}
	return layer, nil
}

// tiltAxis returns the seeded unit axis of the tilt. Its hash tags differ from
// the dome placement's, so the tilt pole is not a dome centre.
func tiltAxis(seed uint64) [3]float64 {
	z := 1 - 2*hash01(seed, 0, 7, 0)
	r := math.Sqrt(max(0, 1-z*z))
	sin, cos := math.Sincos(2 * math.Pi * hash01(seed, 0, 8, 0))
	return [3]float64{r * cos, r * sin, z}
}

// Name returns the registered type name.
func (b *broadUplift) Name() string { return BroadUplift }

// Eval sums the dome profiles at p, soft-caps them, and adds the tilt. It is a
// surface feature and ignores p.Depth.
func (b *broadUplift) Eval(q fengine.Query, env *fengine.Env) fengine.Modifier {
	radius := env.Radius()
	raw, support := 0.0, 0.0
	if b.amplitude > 0 {
		for _, d := range b.domes {
			angle := angleBetween(q.P, d.centre) // radians
			r := d.radiusKm / radius
			if !(angle < r) {
				continue
			}
			x := angle / r
			profile := (1 - x*x) * (1 - x*x)
			raw += d.rise * profile
			support = max(support, profile)
		}
	}
	dz := b.amplitude * math.Tanh(raw)
	if b.tilt > 0 {
		t := dotVec(q.P, b.axis)
		dz += b.tilt * t
		support = max(support, math.Abs(t))
	}
	if dz == 0 && support == 0 {
		return fengine.Modifier{}
	}
	return fengine.Modifier{DZ: dz, Influence: min(1, support)}
}
