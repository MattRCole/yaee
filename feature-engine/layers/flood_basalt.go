// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee/feature-engine"
)

// FloodBasalt raises broad, smooth domes as assumed large igneous provinces or
// oceanic plateaus. It is a scenario assumption, not an inference: YAEE
// records no plumes, magma, or large igneous events, and nothing in a world
// evidences one. A consumer that wants such provinces must accept that
// assumption and label them as invented.
//
// Province centres, radii, and heights come from the seed, so a given seed
// always places the same provinces. Centres are kept apart by about their
// combined radius, so the domes read as distinct features; if that leaves too
// little room the separation relaxes deterministically. Each dome is
// (1 − (d/r)²)² up to its radius, and overlapping provinces take the greatest
// rise, not the sum.
//
// Parameters: provinces (4), the number of domes; radius_km (1200), the
// greatest dome radius; height_km (1.5), the greatest dome height;
// roughness (0.2); feature_size_km (800).
const FloodBasalt = "flood_basalt"

func init() {
	fengine.Register(FloodBasalt, newFloodBasalt)
	fengine.Describe(FloodBasalt, fengine.FeatureInfo{
		Group:   fengine.GroupVolcanism,
		Summary: "Raises broad, smooth domes as assumed flood-basalt provinces or oceanic plateaus. This is a scenario assumption: YAEE models no plumes or magmatism, so the provinces are plausible fiction.",
		LookFor: "Big, smooth, round highs, far wider than a mountain belt, sitting indifferently across a coast or inside one crust type. They should not be elongated along plate boundaries. Compare with Earth's flood-basalt provinces for size: hundreds to thousands of km across.",
		Term:    "Large igneous province",
		Link:    "https://en.wikipedia.org/wiki/Large_igneous_province",
		Params: []fengine.ParamSpec{
			{Name: "provinces", Default: 4, Min: 0, Max: 50, Doc: "count; number of domes"},
			{Name: "radius_km", Default: 1200, Min: 100, Max: 4000, Doc: "km; greatest dome radius"},
			{Name: "height_km", Default: 1.5, Min: 0, Max: 6, Doc: "km; greatest dome height"},
			{Name: "roughness", Default: 0.2, Min: 0, Max: 1, Doc: "share of the height the noise may add or remove"},
			{Name: "feature_size_km", Default: 800, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// floodBasalt raises a few broad domes.
type floodBasalt struct {
	extent
	centres     [][3]float64
	radii       []float64 // km
	heights     []float64 // km
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newFloodBasalt(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	count := int(math.Round(param(params, "provinces", 4)))
	if count < 0 {
		return nil, fmt.Errorf("provinces must be at least 0")
	}
	maxRadius := param(params, "radius_km", 1200)
	maxHeight := param(params, "height_km", 1.5)
	layer := &floodBasalt{
		centres:     make([][3]float64, count),
		radii:       make([]float64, count),
		heights:     make([]float64, count),
		roughness:   param(params, "roughness", 0.2),
		featureSize: param(params, "feature_size_km", 800),
		noise:       newValueNoise(seed),
	}
	minRadius := math.Inf(1)
	for i := range count {
		layer.radii[i] = maxRadius * (0.5 + 0.5*hash01(seed, int64(i), 1, 0))
		layer.heights[i] = maxHeight * (0.5 + 0.5*hash01(seed, int64(i), 2, 0))
		minRadius = min(minRadius, layer.radii[i])
	}
	layer.centres = spacedCentres(seed, count, 2*maxRadius/world.Config.Radius)
	if count == 0 {
		layer.extent = extent{bounds: fengine.WholeSphere()}
	} else {
		layer.extent = extent{
			scaleKm: 2 * minRadius,
			bounds:  capOfCentres(layer.centres, maxRadius/world.Config.Radius, marginRadians(world)),
		}
	}
	return layer, nil
}

// Name returns the registered type name.
func (f *floodBasalt) Name() string { return FloodBasalt }

// Eval returns the greatest dome profile at p, roughened by noise.
func (f *floodBasalt) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	best, rise := 0.0, 0.0
	for i, centre := range f.centres {
		angle := angleBetween(p.P, centre) // radians
		r := f.radii[i] / env.Radius()     // radians
		if !(angle < r) {
			continue
		}
		x := angle / r
		profile := (1 - x*x) * (1 - x*x)
		if profile > best {
			best, rise = profile, f.heights[i]*profile
		}
	}
	if !(best > 0) {
		return fengine.Modifier{}
	}
	dz := rise * (1 + f.roughness*f.noise.at(p.P, env.Radius(), f.featureSize, p.SpacingKm))
	return fengine.Modifier{DZ: max(0, dz), Influence: best}
}
