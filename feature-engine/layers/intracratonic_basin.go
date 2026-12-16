// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// IntracratonicBasin sinks broad, gentle bowls into continental interiors as
// assumed intracratonic basins, each with an optional low rim. It is a
// scenario assumption, not an inference: YAEE cannot identify cratons or
// ancient stable interiors, so the basins are plausible fiction placed on
// continental crust.
//
// Basin centres are drawn from continental samples only, at least each
// basin's own radius from the nearest coast, so a bowl starts and mostly
// stays inside a continent. Separation between centres is about their
// combined radius, and a sample's effect is scaled by the share of its
// interpolation corners that are continental, so a basin still fades out at a
// coast.
//
// Parameters: basins (3), radius_km (1500), the greatest bowl radius;
// depth_km (1.5), the greatest bowl depth; rim_height_km (0.15), the greatest
// rim rise; rim_width_km (300); roughness (0.2); feature_size_km (800).
const IntracratonicBasin = "intracratonic_basin"

func init() {
	fengine.Register(IntracratonicBasin, newIntracratonicBasin)
	fengine.Describe(IntracratonicBasin, fengine.FeatureInfo{
		Summary: "Sinks broad, shallow bowls into continental interiors as assumed intracratonic basins, with an optional low rim. This is a scenario assumption: YAEE cannot identify cratons or ancient stable interiors.",
		LookFor: "Very broad, very shallow depressions well inside continents, far from coasts and boundaries, with smooth floors and at most a faint rim. They should be far wider and flatter than a rift valley, and absent from ocean crust.",
		Term:    "Intracratonic basin",
		Link:    "https://en.wikipedia.org/wiki/Intracratonic_basin",
		Params: []fengine.ParamSpec{
			{Name: "basins", Default: 3, Min: 0, Max: 50, Doc: "count; number of basins"},
			{Name: "radius_km", Default: 1500, Min: 100, Max: 5000, Doc: "km; greatest bowl radius"},
			{Name: "depth_km", Default: 1.5, Min: 0, Max: 8, Doc: "km; greatest bowl depth"},
			{Name: "rim_height_km", Default: 0.15, Min: 0, Max: 2, Doc: "km; greatest rim rise"},
			{Name: "rim_width_km", Default: 300, Min: 20, Max: 2000, Doc: "km; Gaussian width of the rim"},
			{Name: "roughness", Default: 0.2, Min: 0, Max: 1, Doc: "share of the relief the noise may add or remove"},
			{Name: "feature_size_km", Default: 800, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// intracratonicBasin sinks a few broad bowls.
type intracratonicBasin struct {
	extent
	centres     [][3]float64
	radii       []float64 // km
	depths      []float64 // km
	rims        []float64 // km
	rimWidth    float64   // km
	crust       []uint8   // per sample crust type, for the continental mask
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newIntracratonicBasin(world *yaee.World, seed uint64, params fengine.Params) (fengine.Feature, error) {
	count := int(math.Round(param(params, "basins", 3)))
	if count < 0 {
		count = 0
	}
	maxRadius := param(params, "radius_km", 1500)
	maxDepth := param(params, "depth_km", 1.5)
	maxRim := param(params, "rim_height_km", 0.15)
	rimWidth := param(params, "rim_width_km", 300)
	if !(rimWidth > 0) {
		return nil, fmt.Errorf("rim_width_km must be greater than 0")
	}
	layer := &intracratonicBasin{
		radii:       make([]float64, count),
		depths:      make([]float64, count),
		rims:        make([]float64, count),
		rimWidth:    rimWidth,
		roughness:   param(params, "roughness", 0.2),
		featureSize: param(params, "feature_size_km", 800),
		noise:       newValueNoise(seed),
	}
	if crust := world.Attribute(yaee.AttrCrustType); crust != nil && crust.Type == yaee.Uint8 {
		layer.crust = crust.Uint8s
	}
	for i := range count {
		layer.radii[i] = maxRadius * (0.5 + 0.5*hash01(seed, int64(i), 1, 0))
		layer.depths[i] = maxDepth * (0.5 + 0.5*hash01(seed, int64(i), 2, 0))
		layer.rims[i] = maxRim * (0.5 + 0.5*hash01(seed, int64(i), 5, 0))
	}
	if len(layer.crust) == world.NumSamples() {
		coast := coastDistances(world, layer.crust)
		layer.centres = basinCentres(seed, count, layer.crust, coast, world.Positions,
			layer.radii, 2*maxRadius/world.Config.Radius)
	}
	layer.extent = extent{
		scaleKm: min(2*rimWidth, 2*layer.featureSize),
		bounds:  capOfCentres(layer.centres, maxRadius/world.Config.Radius, marginRadians(world)),
	}
	return layer, nil
}

// basinCentres returns count deterministic continental sample positions for
// seed, at least minAngle radians apart and at least each basin's radius from
// the nearest coast. The margin and the separation relax deterministically if
// no such sample fits, and are dropped after a bounded number of attempts. It
// returns none when the world has no continental sample.
func basinCentres(seed uint64, count int, crust []uint8, coast []float64, positions [][3]float64, radii []float64, minAngle float64) [][3]float64 {
	if count == 0 || len(crust) == 0 {
		return nil
	}
	land := make([]int32, 0, len(crust)/4)
	for i, c := range crust {
		if c == yaee.CrustContinental {
			land = append(land, int32(i))
		}
	}
	if len(land) == 0 {
		return nil
	}
	centres := make([][3]float64, 0, count)
	attempt, marginSpent, angleSpent := 0, 0, 0
	margin := 1.0
	for len(centres) < count {
		u := hash01(seed, int64(attempt), 6, 0)
		attempt++
		at := land[min(len(land)-1, int(u*float64(len(land))))]
		if coast != nil && coast[at] < radii[len(centres)]*margin {
			if attempt > 20*count {
				margin = relax(margin, &marginSpent)
				attempt = 0
			}
			continue
		}
		c := positions[at]
		far := true
		for _, other := range centres {
			if angleBetween(c, other) < minAngle {
				far = false
				break
			}
		}
		if !far {
			if attempt > 20*count {
				minAngle = relax(minAngle, &angleSpent)
				attempt = 0
			}
			continue
		}
		centres = append(centres, c)
	}
	return centres
}

// coastDistances returns, for every sample, the graph distance in km to the
// nearest sample on a coast: one that has a neighbour of the other crust type.
func coastDistances(world *yaee.World, crust []uint8) []float64 {
	n := len(crust)
	offsets, neighbours := meshNeighbours(world)
	hops := make([]int32, n)
	for i := range hops {
		hops[i] = -1
	}
	queue := make([]int32, 0, n)
	for i := range n {
		for k := offsets[i]; k < offsets[i+1]; k++ {
			if crust[neighbours[k]] != crust[i] {
				hops[i] = 0
				queue = append(queue, int32(i))
				break
			}
		}
	}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		for k := offsets[i]; k < offsets[i+1]; k++ {
			j := neighbours[k]
			if hops[j] < 0 {
				hops[j] = hops[i] + 1
				queue = append(queue, j)
			}
		}
	}
	spacing := math.Sqrt(4 * math.Pi * world.Config.Radius * world.Config.Radius / float64(n))
	distances := make([]float64, n)
	for i, h := range hops {
		if h < 0 {
			distances[i] = math.Inf(1)
			continue
		}
		distances[i] = float64(h) * spacing
	}
	return distances
}

// Name returns the registered type name.
func (i *intracratonicBasin) Name() string { return IntracratonicBasin }

// Eval returns the bowl and rim at p, limited to continental crust.
func (i *intracratonicBasin) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	land := 1.0
	if i.crust != nil {
		land = weights[0]*float64(i.crust[corners[0]]) +
			weights[1]*float64(i.crust[corners[1]]) +
			weights[2]*float64(i.crust[corners[2]])
	}
	if !(land > 0) {
		return fengine.Modifier{}
	}
	radius := env.Radius()
	best, dz := 0.0, 0.0
	for k, centre := range i.centres {
		angle := angleBetween(p.P, centre) // radians
		r := i.radii[k] / radius           // radians
		rimWidth := i.rimWidth / radius
		bowl := 0.0
		if angle < r {
			x := angle / r
			bowl = (1 - x*x) * (1 - x*x)
		}
		rimX := (angle - r) / rimWidth
		rim := math.Exp(-0.5 * rimX * rimX)
		d := -i.depths[k]*bowl + i.rims[k]*rim
		if math.Abs(d) > math.Abs(dz) {
			dz = d
		}
		best = max(best, max(bowl, rim))
	}
	if !(best > 0) {
		return fengine.Modifier{}
	}
	dz *= (1 + i.roughness*i.noise.at(p.P, radius, i.featureSize, p.SpacingKm)) * land
	return fengine.Modifier{DZ: dz, Influence: best * land}
}
