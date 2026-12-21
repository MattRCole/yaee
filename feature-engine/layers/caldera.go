// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee/feature-engine"
)

// Caldera stamps a few collapse depressions, each with a flat floor, a raised
// rim, and an optional resurgent dome. It is a scenario assumption, not an
// inference: YAEE models no magma, magma chamber, eruption, or roof collapse,
// and a low place in its elevation is not evidence of a caldera. A consumer
// that wants calderas must accept that they are invented.
//
// Centres are placed only where the world context makes volcanism plausible:
// near the latest subduction fronts on the overriding side (see
// frontDistance), or in the last orogeny, faded by its age. That host field is
// read again at query time, so the shape never appears where neither cue
// reaches. Centres are thinned to separation_km, and each caldera's size,
// depth, rim, and dome are drawn from the seed.
//
// Each caldera is analytic: a flat floor at depth_km below the surrounding
// surface, a wall rising to a rim rim_height_km above it, and a rim that falls
// back to zero with zero slope. Nothing walks the sample mesh, and the floor
// stays exactly flat: the roughness moves only the wall and rim. It emits only
// a height modifier, ignores p.Depth, and is not erosion - it moves no
// sediment.
//
// Parameters: calderas (4), the most centres to place; floor_radius_km (45),
// wall_width_km (28), and rim_width_km (14), the shape's horizontal extents;
// depth_km (2), rim_height_km (0.4), dome_height_km (0.5), and dome_share
// (0.5); separation_km (600); host_reach_km (600) and max_age_my (200), the
// host cues; roughness (0.25) and feature_size_km (60), the seeded texture.
const Caldera = "caldera"

func init() {
	fengine.Register(Caldera, newCaldera)
	fengine.Describe(Caldera, fengine.FeatureInfo{
		Group:   fengine.GroupVolcanism,
		Summary: "Stamps a few collapse depressions with flat floors, raised rims, and optional resurgent domes, centred near subduction fronts or young orogenies. This is a scenario assumption: YAEE models no magma or eruption, so the calderas are plausible fiction.",
		LookFor: "A small number of round depressions with a sharp raised ring around them, a flat interior, and sometimes a low dome at the centre. They should cluster near subduction fronts or mountain belts, never in the middle of unrelated stable crust, and each should read as one closed caldera rather than a pit or a crater field.",
		Term:    "Caldera",
		Link:    "https://en.wikipedia.org/wiki/Caldera",
		Params: []fengine.ParamSpec{
			{Name: "calderas", Default: 4, Min: 0, Max: 32, Doc: "count; most calderas to place"},
			{Name: "floor_radius_km", Default: 45, Min: 5, Max: 300, Doc: "km; radius of the flat floor, before the seeded size variation"},
			{Name: "wall_width_km", Default: 28, Min: 2, Max: 200, Doc: "km; horizontal width of the wall from the floor up to the rim crest"},
			{Name: "rim_width_km", Default: 14, Min: 2, Max: 200, Doc: "km; horizontal width of the rim's outer slope"},
			{Name: "depth_km", Default: 2, Min: 0, Max: 8, Doc: "km; greatest floor depth below the surrounding surface"},
			{Name: "rim_height_km", Default: 0.4, Min: 0, Max: 3, Doc: "km; greatest rim crest height above the surrounding surface"},
			{Name: "dome_height_km", Default: 0.5, Min: 0, Max: 4, Doc: "km; greatest resurgent dome height above the floor; 0 leaves the floor flat"},
			{Name: "dome_share", Default: 0.5, Min: 0, Max: 0.95, Doc: "share; dome radius as a fraction of the floor radius"},
			{Name: "separation_km", Default: 600, Min: 0, Max: 5000, Doc: "km; least distance between caldera centres"},
			{Name: "host_reach_km", Default: 600, Min: 0, Max: 4000, Doc: "km; distance from a subduction front at which its host cue fades to zero; 0 disables the front cue"},
			{Name: "max_age_my", Default: 200, Min: 0, Max: 500, Doc: "My; orogeny age at which its host cue has faded to nothing, 0 to never fade"},
			{Name: "roughness", Default: 0.25, Min: 0, Max: 1, Doc: "share of the wall and rim relief the noise may change"},
			{Name: "feature_size_km", Default: 60, Min: 5, Max: 1000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// calderaVent is one caldera centre and its shape, all lengths in km.
type calderaVent struct {
	centre [3]float64
	floor  float64 // radius of the flat floor
	wall   float64 // horizontal width of the wall
	rim    float64 // horizontal width of the rim's outer slope
	depth  float64 // floor depth below the surrounding surface
	rise   float64 // rim crest height above the surrounding surface
	dome   float64 // resurgent dome height above the floor
	domeR  float64 // radius of the resurgent dome
}

// outer is the radius at which a caldera returns to the surrounding surface.
func (v calderaVent) outer() float64 { return v.floor + v.wall + v.rim }

// profile returns the height change and footprint of one caldera at great-circle
// distance d km from its centre. The floor is flat, the wall and rim meet it
// with zero slope, and the footprint is exactly zero at and beyond outer().
//
// The dome is detail of the floor and is left out when the query spacing cannot
// show it. The noise window vanishes on the floor and at the outer edge, so the
// roughness never tilts the floor or breaks the cutoff.
func (v calderaVent) profile(d, spacing, noise, roughness float64) (dz, influence float64) {
	outer := v.outer()
	if !(d < outer) {
		return 0, 0
	}
	switch {
	case d <= v.floor:
		dz = -v.depth
		if v.dome > 0 && v.domeR > 0 && (!(spacing > 0) || v.domeR >= spacing) {
			if x := d / v.domeR; x < 1 {
				dz += v.dome * (1 - x*x) * (1 - x*x)
			}
		}
	case d <= v.floor+v.wall:
		t := smoothstep(v.floor, v.floor+v.wall, d)
		dz = -v.depth + (v.depth+v.rise)*t
	default:
		t := smoothstep(v.floor+v.wall, outer, d)
		dz = v.rise * (1 - t)
	}
	window := smoothstep(v.floor, v.floor+0.25*v.wall, d) *
		(1 - smoothstep(outer-0.5*v.rim, outer, d))
	dz *= 1 + roughness*noise*window
	return dz, 1 - smoothstep(v.floor, outer, d)
}

// caldera stamps collapse depressions at a few hosted centres.
type caldera struct {
	extent
	vents       []calderaVent
	host        []float64 // per sample: 0 to 1 plausibility from fronts and orogeny
	roughness   float64
	featureSize float64 // km
	noise       valueNoise
}

func newCaldera(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	count := int(math.Round(param(params, "calderas", 4)))
	if count < 0 {
		count = 0
	}
	floor := param(params, "floor_radius_km", 45)
	wall := param(params, "wall_width_km", 28)
	rim := param(params, "rim_width_km", 14)
	if !(floor > 0) || !(wall > 0) || !(rim > 0) {
		return nil, fmt.Errorf("floor_radius_km, wall_width_km and rim_width_km must be greater than 0")
	}
	c := &caldera{
		host: calderaHost(env,
			max(0, param(params, "host_reach_km", 600)),
			max(0, param(params, "max_age_my", 200))),
		roughness:   min(1, max(0, param(params, "roughness", 0.25))),
		featureSize: max(1, param(params, "feature_size_km", 60)),
		noise:       newValueNoise(seed),
	}
	depth := max(0, param(params, "depth_km", 2))
	rise := max(0, param(params, "rim_height_km", 0.4))
	dome := max(0, param(params, "dome_height_km", 0.5))
	domeShare := min(0.95, max(0, param(params, "dome_share", 0.5)))
	separation := max(0, param(params, "separation_km", 600))

	centres := calderaCentres(env, seed, count, separation, c.host)
	minScale := 2 * (wall + rim)
	maxOuter := floor + wall + rim
	for k, centre := range centres {
		// Size varies by ±30%, so the smallest caldera's wall and rim still
		// fit the declared band at an Earth-like 25 km sample spacing.
		size := 0.7 + 0.6*hash01(seed, int64(k), 1, 0)
		v := calderaVent{
			centre: centre,
			floor:  floor * size,
			wall:   wall * size,
			rim:    rim * size,
			depth:  depth * (0.6 + 0.6*hash01(seed, int64(k), 2, 0)),
			rise:   rise * (0.6 + 0.6*hash01(seed, int64(k), 3, 0)),
			dome:   dome * hash01(seed, int64(k), 4, 0),
		}
		v.domeR = domeShare * v.floor
		c.vents = append(c.vents, v)
		minScale = min(minScale, 2*(v.wall+v.rim))
		maxOuter = max(maxOuter, v.outer())
	}
	c.extent = extent{scaleKm: minScale}
	if len(c.vents) == 0 {
		c.extent.bounds = fengine.WholeSphere()
	} else {
		c.extent.bounds = capOfCentres(centreOf(c.vents), maxOuter/world.Config.Radius, marginRadians(world))
	}
	return c, nil
}

// centreOf returns the centres of the vents, for bounding their union.
func centreOf(vents []calderaVent) [][3]float64 {
	centres := make([][3]float64, len(vents))
	for i, v := range vents {
		centres[i] = v.centre
	}
	return centres
}

// calderaHost returns, per sample, how plausibly volcanism could reach it: the
// larger of proximity to the latest subduction fronts on the overriding side
// and the last orogeny's strength, faded by age. Both are world context;
// elevation plays no part.
func calderaHost(env *fengine.Env, reach, maxAge float64) []float64 {
	world := env.World
	host := make([]float64, world.NumSamples())
	if reach > 0 {
		for i, d := range frontDistance(env, frontOverriding) {
			if d < 0 {
				continue
			}
			host[i] = 1 - smoothstep(0, reach, d)
		}
	}
	if orogen := orogenMask(world, maxAge); orogen != nil {
		for i, m := range orogen {
			host[i] = max(host[i], m)
		}
	}
	return host
}

// calderaCentres returns up to count seeded directions on the host field, kept
// at least separation km apart. It samples the sphere uniformly and accepts a
// point in proportion to the host strength there, so strong context is
// preferred, and a world with no host gets none. The attempt budget bounds the
// search, so a world whose host crust is too small simply gets fewer.
func calderaCentres(env *fengine.Env, seed uint64, count int, separation float64, host []float64) [][3]float64 {
	if count <= 0 || len(host) == 0 {
		return nil
	}
	positions := env.World.Positions
	minAngle := separation / env.Radius()
	centres := make([][3]float64, 0, count)
	for attempt := 0; attempt < 256*count && len(centres) < count; attempt++ {
		s := env.NearestSample(uniformPoint(seed, attempt))
		if s < 0 || s >= len(host) || !(host[s] > 0) {
			continue
		}
		if hash01(seed, int64(attempt), 7, 0) > host[s] {
			continue
		}
		centre := positions[s]
		far := true
		for _, other := range centres {
			// The same sample twice is never wanted, even at separation 0.
			if centre == other || angleBetween(centre, other) < minAngle {
				far = false
				break
			}
		}
		if far {
			centres = append(centres, centre)
		}
	}
	return centres
}

// Name returns the registered type name.
func (c *caldera) Name() string { return Caldera }

// Eval returns the strongest caldera profile at p, gated by the host field and
// roughened on its wall and rim. It is a surface feature and ignores p.Depth.
func (c *caldera) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	if len(c.vents) == 0 {
		return fengine.Modifier{}
	}
	host := min(1, max(0, SmoothField(env, p.P, c.host)))
	if !(host > negligible) {
		return fengine.Modifier{}
	}
	radius := env.Radius()
	noise := c.noise.at(p.P, radius, c.featureSize, p.SpacingKm)
	best, dz := 0.0, 0.0
	for _, v := range c.vents {
		d := radius * angleBetween(p.P, v.centre)
		h, influence := v.profile(d, p.SpacingKm, noise, c.roughness)
		if influence > best {
			best, dz = influence, h
		}
	}
	if !(best > negligible) {
		return fengine.Modifier{}
	}
	dz *= host
	if math.Abs(dz) < negligible {
		return fengine.Modifier{}
	}
	return fengine.Modifier{DZ: dz, Influence: min(1, best*host)}
}
