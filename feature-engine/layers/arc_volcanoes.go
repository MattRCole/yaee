// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee/feature-engine"
)

// ArcVolcanoes places volcanic cones along the subduction fronts of the last
// simulated interval. It is a stylized scenario assumption, not an inference:
// YAEE models no magma, melt, or eruption, and a subduction setting is not
// evidence that a volcano exists. A consumer that wants magmatic features
// must accept that assumption.
//
// Cones are the final front vertices, thinned to a minimum great-circle
// spacing, and given a height and radius from the seed. Every sample takes the
// profile of its nearest cone.
//
// Parameters: spacing_km (1200), the least distance between cone centres;
// height_km (2.5); radius_km (300); roughness (0.3); feature_size_km (400).
const ArcVolcanoes = "arc_volcanoes"

func init() {
	fengine.Register(ArcVolcanoes, newArcVolcanoes)
	fengine.Describe(ArcVolcanoes, fengine.FeatureInfo{
		Group:   fengine.GroupVolcanism,
		Summary: "Places a chain of volcanic cones along the last subduction fronts. This is a scenario assumption: YAEE does not model magma or eruptions, so treat the cones as plausible fiction.",
		LookFor: "Isolated round cones, clustered along arcs with irregular spacing and varying size, not a continuous wall. They should sit on the overriding side of a front and not in the middle of a plate interior.",
		Term:    "Volcanic arc",
		Link:    "https://en.wikipedia.org/wiki/Volcanic_arc",
		Params: []fengine.ParamSpec{
			{Name: "spacing_km", Default: 1200, Min: 300, Max: 5000, Doc: "km; least distance between cone centres"},
			{Name: "height_km", Default: 2.5, Min: 0, Max: 10, Doc: "km; greatest cone height"},
			{Name: "radius_km", Default: 300, Min: 50, Max: 1000, Doc: "km; greatest cone radius"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the height the noise may add or remove"},
			{Name: "feature_size_km", Default: 400, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// arcVolcanoes raises a field of cone profiles.
type arcVolcanoes struct {
	extent
	mask        []float64 // per sample: cone profile of the nearest cone
	rise        []float64 // per sample: cone height × profile
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newArcVolcanoes(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	n := world.NumSamples()
	spacing := param(params, "spacing_km", 1200)
	heightKm := param(params, "height_km", 2.5)
	radiusKm := param(params, "radius_km", 300)
	if !(spacing > 0) || !(radiusKm > 0) {
		return nil, fmt.Errorf("spacing_km and radius_km must be greater than 0")
	}
	layer := &arcVolcanoes{
		mask:        make([]float64, n),
		rise:        make([]float64, n),
		roughness:   param(params, "roughness", 0.3),
		featureSize: param(params, "feature_size_km", 400),
		noise:       newValueNoise(seed),
	}

	// Only the last interval's fronts are used: their vertices are at the
	// end of the run, so they match the final crust. Earlier snapshots are
	// event-time geometry that later plate motion has moved away.
	latest := math.Inf(-1)
	for _, record := range world.SubductionFrontHistory {
		latest = max(latest, record.StartTime)
	}
	var positions [][3]float64
	for _, record := range world.SubductionFrontHistory {
		if record.StartTime != latest {
			continue
		}
		for _, vertex := range record.Vertices {
			positions = append(positions, vertex.Position)
		}
	}
	if len(positions) == 0 {
		layer.extent = extent{bounds: fengine.WholeSphere()}
		return layer, nil
	}

	// Thin the vertices so cones do not pile up: keep one whenever it is far
	// enough from every cone kept before it.
	radius := world.Config.Radius
	minAngle := spacing / radius
	kept := make([][3]float64, 0, len(positions))
	for _, p := range positions {
		far := true
		for _, q := range kept {
			if angleBetween(p, q) < minAngle {
				far = false
				break
			}
		}
		if far {
			kept = append(kept, p)
		}
	}
	heights := make([]float64, len(kept))
	radii := make([]float64, len(kept))
	maxRadius, minRadius := 0.0, math.Inf(1)
	for i := range kept {
		heights[i] = heightKm * (0.5 + hash01(seed, int64(i), 1, 0))
		radii[i] = radiusKm * (0.6 + 0.8*hash01(seed, int64(i), 2, 0))
		maxRadius = max(maxRadius, radii[i])
		minRadius = min(minRadius, radii[i])
	}
	if len(kept) == 0 {
		layer.extent = extent{bounds: fengine.WholeSphere()}
		return layer, nil
	}
	layer.extent = extent{
		scaleKm: 2 * minRadius,
		bounds:  capOfCentres(kept, maxRadius/radius, marginRadians(world)),
	}

	// Every sample takes the cone profile of its nearest cone centre.
	tree := newPointTree(kept)
	for i := range n {
		index, chord := tree.nearest(world.Positions[i])
		if index < 0 {
			continue
		}
		d := radius * 2 * math.Asin(min(1, chord/2))
		r := radii[index]
		if !(d < r) {
			continue
		}
		x := d / r
		profile := (1 - x*x) * (1 - x*x)
		layer.mask[i] = profile
		layer.rise[i] = heights[index] * profile
	}
	return layer, nil
}

// Name returns the registered type name.
func (a *arcVolcanoes) Name() string { return ArcVolcanoes }

// Eval interpolates the cone field at p and roughens its height.
func (a *arcVolcanoes) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	mask := weights[0]*a.mask[corners[0]] + weights[1]*a.mask[corners[1]] + weights[2]*a.mask[corners[2]]
	rise := weights[0]*a.rise[corners[0]] + weights[1]*a.rise[corners[1]] + weights[2]*a.rise[corners[2]]
	if !(mask > 0) {
		return fengine.Modifier{}
	}
	dz := rise * (1 + a.roughness*a.noise.at(p.P, env.Radius(), a.featureSize, p.SpacingKm))
	return fengine.Modifier{DZ: max(0, dz), Influence: min(1, mask)}
}

// angleBetween returns the angle between two unit vectors in radians.
func angleBetween(a, b [3]float64) float64 {
	return math.Acos(min(1, max(-1, dotVec(a, b))))
}
