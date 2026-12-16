// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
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
	centres     [][3]float64
	radii       []float64 // km
	heights     []float64 // km
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newFloodBasalt(world *yaee.World, seed uint64, params fengine.Params) (fengine.Feature, error) {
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
	for i := range count {
		layer.radii[i] = maxRadius * (0.5 + 0.5*hash01(seed, int64(i), 1, 0))
		layer.heights[i] = maxHeight * (0.5 + 0.5*hash01(seed, int64(i), 2, 0))
	}

	// Place the centres, rejecting one too near an accepted centre. The
	// separation relaxes if the requested provinces cannot fit.
	separation := 2 * maxRadius / world.Config.Radius
	accepted, attempt := 0, 0
	for accepted < count {
		c := uniformPoint(seed, attempt)
		attempt++
		far := true
		for _, other := range layer.centres[:accepted] {
			if angleBetween(c, other) < separation {
				far = false
				break
			}
		}
		if !far {
			if attempt > 20*count {
				separation *= 0.8
				attempt = 0
			}
			continue
		}
		layer.centres[accepted] = c
		accepted++
	}
	return layer, nil
}

// uniformPoint returns the i-th deterministic point of the sphere for seed.
func uniformPoint(seed uint64, i int) [3]float64 {
	z := 1 - 2*hash01(seed, int64(i), 3, 0)
	r := math.Sqrt(max(0, 1-z*z))
	sin, cos := math.Sincos(2 * math.Pi * hash01(seed, int64(i), 4, 0))
	return [3]float64{r * cos, r * sin, z}
}

// Name returns the registered type name.
func (f *floodBasalt) Name() string { return FloodBasalt }

// Eval returns the greatest dome profile at p, roughened by noise.
func (f *floodBasalt) Eval(p fengine.Point, env *fengine.Env) fengine.Modifier {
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
	dz := rise * (1 + f.roughness*f.noise.at(p.P, env.Radius(), f.featureSize))
	return fengine.Modifier{DZ: max(0, dz), Influence: best}
}
