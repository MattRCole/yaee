// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// RiftRelief carves a valley along divergent plate boundaries and raises
// shoulders beside it. It is a stylized rift and spreading-centre profile, not
// a fault model: the valley is centred on the boundary and the shoulders are
// symmetric.
//
// It is seeded from the final plate boundaries whose plates move apart, not
// from the historical rift traces in TEVT. Those traces are geometry at the
// split instant; plate motion since then means they no longer lie where the
// crust is, and carrying them forward would need material tracking the event
// records do not provide. Divergence is measured from each boundary sample's
// neighbours and the final plate rotations (radius × speed × axis × position).
//
// Distances are graph distances over the sample mesh, multiplied by the mean
// sample spacing; on a near-uniform Fibonacci sphere they are close to
// great-circle distances, within a few percent of a hop.
//
// Parameters: valley_depth_km (1.5), valley_width_km (250),
// shoulder_height_km (1), shoulder_offset_km (400), shoulder_width_km (300),
// max_distance_km (1500), roughness (0.3), feature_size_km (500).
const RiftRelief = "rift_relief"

func init() {
	fengine.Register(RiftRelief, newRiftRelief)
	fengine.Describe(RiftRelief, fengine.FeatureInfo{
		Summary: "Carves a valley along divergent plate boundaries and raises a shoulder on each side, like a continental rift or an axial valley.",
		LookFor: "A paired high-low-high profile straddling divergent boundaries: a narrow trough with broader highs beside it. It should follow the boundary, not wander into plate interiors, and it should be strongest where plates separate fastest.",
		Term:    "Rift valley",
		Link:    "https://en.wikipedia.org/wiki/Rift_valley",
		Params: []fengine.ParamSpec{
			{Name: "valley_depth_km", Default: 1.5, Min: 0, Max: 5, Doc: "km; how far the trough cuts down at the boundary"},
			{Name: "valley_width_km", Default: 250, Min: 50, Max: 1000, Doc: "km; Gaussian width of the trough"},
			{Name: "shoulder_height_km", Default: 1, Min: 0, Max: 5, Doc: "km; peak height of the flanking shoulders"},
			{Name: "shoulder_offset_km", Default: 400, Min: 0, Max: 2000, Doc: "km; distance from the boundary to the shoulder crest"},
			{Name: "shoulder_width_km", Default: 300, Min: 50, Max: 1000, Doc: "km; Gaussian width of each shoulder"},
			{Name: "max_distance_km", Default: 1500, Min: 100, Max: 5000, Doc: "km; beyond this from a boundary the layer is zero"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the relief the noise may add or remove"},
			{Name: "feature_size_km", Default: 500, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// riftRelief carves a trough and raises shoulders along divergent boundaries.
type riftRelief struct {
	extent
	valley         []float64 // per sample: trough profile, 1 at a boundary
	shoulder       []float64 // per sample: shoulder profile, peaked shoulder_offset away
	valleyDepth    float64
	shoulderHeight float64
	roughness      float64
	featureSize    float64
	noise          valueNoise
}

func newRiftRelief(world *yaee.World, seed uint64, params fengine.Params) (fengine.Feature, error) {
	plate := world.Attribute(yaee.AttrPlate)
	if plate == nil || plate.Type != yaee.Int32 || plate.Components != 1 {
		return nil, fmt.Errorf("needs the %s int32 attribute", yaee.AttrPlate)
	}
	if len(world.PlateMotions) == 0 {
		return nil, fmt.Errorf("needs the final plate motions")
	}
	valleyWidth := param(params, "valley_width_km", 250)
	shoulderWidth := param(params, "shoulder_width_km", 300)
	if !(valleyWidth > 0) || !(shoulderWidth > 0) {
		return nil, fmt.Errorf("valley_width_km and shoulder_width_km must be greater than 0")
	}
	shoulderOffset := param(params, "shoulder_offset_km", 400)
	maxDistance := param(params, "max_distance_km", 1500)

	radius := world.Config.Radius
	n := world.NumSamples()
	offsets, neighbours := meshNeighbours(world)

	// Seeds are boundary samples whose two plates move apart.
	seeds := make([]int32, 0)
	isSeed := make([]bool, n)
	for i := range n {
		p, own := world.Positions[i], plate.Int32s[i]
		if own < 0 || int(own) >= len(world.PlateMotions) {
			continue
		}
		ownVelocity := plateVelocity(world.PlateMotions[own], p, radius)
		for k := offsets[i]; k < offsets[i+1]; k++ {
			j := neighbours[k]
			other := plate.Int32s[j]
			if other == own || other < 0 || int(other) >= len(world.PlateMotions) {
				continue
			}
			outward := subVec(world.Positions[j], p)
			outward = subVec(outward, scaleVec(p, dotVec(outward, p)))
			if lengthVec(outward) < 1e-12 {
				continue
			}
			outward = normalizeVec(outward)
			relative := subVec(plateVelocity(world.PlateMotions[other], p, radius), ownVelocity)
			if dotVec(relative, outward) <= 0 {
				continue
			}
			for _, s := range [2]int32{int32(i), j} {
				if !isSeed[s] {
					isSeed[s] = true
					seeds = append(seeds, s)
				}
			}
		}
	}

	// Graph distance from the seeds, in hops, capped at max_distance.
	spacing := math.Sqrt(4 * math.Pi * radius * radius / float64(n))
	maxHops := int32(math.Ceil(maxDistance / spacing))
	distance := make([]int32, n)
	for i := range distance {
		distance[i] = -1
	}
	queue := append([]int32(nil), seeds...)
	for _, s := range seeds {
		distance[s] = 0
	}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		if distance[i] >= maxHops {
			continue
		}
		for k := offsets[i]; k < offsets[i+1]; k++ {
			j := neighbours[k]
			if distance[j] < 0 {
				distance[j] = distance[i] + 1
				queue = append(queue, j)
			}
		}
	}

	featureSize := param(params, "feature_size_km", 500)
	layer := &riftRelief{
		valley:         make([]float64, n),
		shoulder:       make([]float64, n),
		valleyDepth:    param(params, "valley_depth_km", 1.5),
		shoulderHeight: param(params, "shoulder_height_km", 1),
		roughness:      param(params, "roughness", 0.3),
		featureSize:    featureSize,
		noise:          newValueNoise(seed),
	}
	for i, hops := range distance {
		if hops < 0 {
			continue
		}
		d := float64(hops) * spacing
		layer.valley[i] = math.Exp(-0.5 * (d / valleyWidth) * (d / valleyWidth))
		x := (d - shoulderOffset) / shoulderWidth
		layer.shoulder[i] = math.Exp(-0.5 * x * x)
	}
	layer.extent = extent{
		scaleKm: min(2*valleyWidth, 2*shoulderWidth, 2*featureSize),
		bounds:  capOfMask(world.Positions, maskMax(layer.valley, layer.shoulder), marginRadians(world)),
	}
	return layer, nil
}

// Name returns the registered type name.
func (r *riftRelief) Name() string { return RiftRelief }

// Eval interpolates the trough and shoulder profiles at p and combines them.
func (r *riftRelief) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	valley := weights[0]*r.valley[corners[0]] + weights[1]*r.valley[corners[1]] + weights[2]*r.valley[corners[2]]
	shoulder := weights[0]*r.shoulder[corners[0]] + weights[1]*r.shoulder[corners[1]] + weights[2]*r.shoulder[corners[2]]
	if !(valley > 0) && !(shoulder > 0) {
		return fengine.Modifier{}
	}
	n := r.noise.at(p.P, env.Radius(), r.featureSize, p.SpacingKm)
	dz := r.shoulderHeight*shoulder*(1+r.roughness*n) - r.valleyDepth*valley*(1+r.roughness*n)
	return fengine.Modifier{DZ: dz, Influence: max(valley, shoulder)}
}

// meshNeighbours returns the sample adjacency of the triangulation in
// compressed rows. An edge shared by two triangles appears twice in each
// direction, which the distance search tolerates.
func meshNeighbours(world *yaee.World) (offsets []int32, neighbours []int32) {
	n := world.NumSamples()
	degree := make([]int32, n)
	for _, tri := range world.Triangles {
		for e := range 3 {
			degree[tri[e]]++
			degree[tri[(e+1)%3]]++
		}
	}
	offsets = make([]int32, n+1)
	for i := range n {
		offsets[i+1] = offsets[i] + degree[i]
	}
	neighbours = make([]int32, offsets[n])
	fill := make([]int32, n)
	copy(fill, offsets[:n])
	for _, tri := range world.Triangles {
		for e := range 3 {
			a, b := tri[e], tri[(e+1)%3]
			neighbours[fill[a]] = b
			fill[a]++
			neighbours[fill[b]] = a
			fill[b]++
		}
	}
	return offsets, neighbours
}

func subVec(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

func crossVec(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// plateVelocity returns the surface velocity in km/My of a plate with the
// given final motion at the unit position p.
func plateVelocity(motion yaee.PlateMotion, p [3]float64, radius float64) [3]float64 {
	return scaleVec(crossVec(motion.Axis, p), motion.AngularSpeed*radius)
}

func scaleVec(v [3]float64, s float64) [3]float64 {
	return [3]float64{v[0] * s, v[1] * s, v[2] * s}
}

func normalizeVec(v [3]float64) [3]float64 {
	length := lengthVec(v)
	if length == 0 {
		return [3]float64{}
	}
	return scaleVec(v, 1/length)
}

func dotVec(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func lengthVec(v [3]float64) float64 { return math.Sqrt(dotVec(v, v)) }
