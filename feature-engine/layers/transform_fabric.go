// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// TransformFabric adds a shallow trough and faint parallel ridges along plate
// boundaries that slide past each other. It is a stylized transform and
// fracture-zone fabric, not a fault model: the corrugations are parallel to
// the boundary and fade away from it.
//
// A boundary sample counts as lateral when the relative motion across it is
// mostly along the boundary: |normal| ≤ lateral_ratio × |tangential|, with the
// tangential speed at least min_speed_km_per_my. Distances are graph hops over
// the sample mesh times the mean spacing.
//
// Parameters: amplitude_km (0.35), wavelength_km (250), fade_km (350),
// trench_depth_km (0.5), trench_width_km (150), max_distance_km (1200),
// lateral_ratio (0.5), min_speed_km_per_my (1), roughness (0.4),
// feature_size_km (500).
const TransformFabric = "transform_fabric"

func init() {
	fengine.Register(TransformFabric, newTransformFabric)
	fengine.Describe(TransformFabric, fengine.FeatureInfo{
		Summary: "Adds a shallow trough and faint parallel ridges along boundaries where plates slide past each other, as a stylized transform and fracture-zone fabric.",
		LookFor: "Faint corrugations parallel to the boundary, fading with distance, strongest along fast lateral boundaries. There should be nothing at purely convergent or divergent margins, and the pattern should not wander into plate interiors.",
		Term:    "Fracture zone",
		Link:    "https://en.wikipedia.org/wiki/Fracture_zone",
		Params: []fengine.ParamSpec{
			{Name: "amplitude_km", Default: 0.35, Min: 0, Max: 3, Doc: "km; height of the parallel ridge fabric at the boundary"},
			{Name: "wavelength_km", Default: 250, Min: 50, Max: 2000, Doc: "km; distance between fabric ridges"},
			{Name: "fade_km", Default: 350, Min: 50, Max: 5000, Doc: "km; distance at which the fabric falls to 1/e"},
			{Name: "trench_depth_km", Default: 0.5, Min: 0, Max: 5, Doc: "km; depth of the trough on the boundary"},
			{Name: "trench_width_km", Default: 150, Min: 10, Max: 1000, Doc: "km; Gaussian width of the trough"},
			{Name: "max_distance_km", Default: 1200, Min: 100, Max: 8000, Doc: "km; beyond this from a lateral boundary the layer is zero"},
			{Name: "lateral_ratio", Default: 0.5, Min: 0, Max: 10, Doc: "count; a boundary is lateral when |normal| is at most this times |tangential|"},
			{Name: "min_speed_km_per_my", Default: 1, Min: 0, Max: 200, Doc: "km/My; least tangential speed for a lateral boundary"},
			{Name: "roughness", Default: 0.4, Min: 0, Max: 1, Doc: "share of the fabric the noise may add or remove"},
			{Name: "feature_size_km", Default: 500, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// transformFabric adds corrugations along lateral boundaries.
type transformFabric struct {
	extent
	fabric      []float64 // per sample: parallel ridge profile
	trough      []float64 // per sample: central trough profile
	influence   []float64 // per sample: decay from the boundary
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newTransformFabric(world *yaee.World, seed uint64, params fengine.Params) (fengine.Feature, error) {
	plate := world.Attribute(yaee.AttrPlate)
	if plate == nil || plate.Type != yaee.Int32 || plate.Components != 1 {
		return nil, fmt.Errorf("needs the %s int32 attribute", yaee.AttrPlate)
	}
	if len(world.PlateMotions) == 0 {
		return nil, fmt.Errorf("needs the final plate motions")
	}
	wavelength := param(params, "wavelength_km", 250)
	fade := param(params, "fade_km", 350)
	trenchWidth := param(params, "trench_width_km", 150)
	if !(wavelength > 0) || !(fade > 0) || !(trenchWidth > 0) {
		return nil, fmt.Errorf("wavelength_km, fade_km, and trench_width_km must be greater than 0")
	}
	lateralRatio := param(params, "lateral_ratio", 0.5)
	minSpeed := param(params, "min_speed_km_per_my", 1)
	maxDistance := param(params, "max_distance_km", 1200)

	radius := world.Config.Radius
	n := world.NumSamples()
	offsets, neighbours := meshNeighbours(world)

	// Seeds are boundary samples whose relative motion is mostly lateral.
	seeds := make([]int32, 0)
	for i := range n {
		p, own := world.Positions[i], plate.Int32s[i]
		if own < 0 || int(own) >= len(world.PlateMotions) {
			continue
		}
		ownVelocity := plateVelocity(world.PlateMotions[own], p, radius)
		lateral := false
		for k := offsets[i]; k < offsets[i+1] && !lateral; k++ {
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
			normal := dotVec(relative, outward)
			tangential := dotVec(relative, normalizeVec(crossVec(p, outward)))
			lateral = math.Abs(normal) <= lateralRatio*math.Abs(tangential) &&
				math.Abs(tangential) >= minSpeed
		}
		if lateral {
			seeds = append(seeds, int32(i))
		}
	}

	spacing := math.Sqrt(4 * math.Pi * radius * radius / float64(n))
	maxHops := int32(math.Ceil(maxDistance / spacing))
	hops := make([]int32, n)
	for i := range hops {
		hops[i] = -1
	}
	queue := append([]int32(nil), seeds...)
	for _, s := range seeds {
		hops[s] = 0
	}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		if hops[i] >= maxHops {
			continue
		}
		for k := offsets[i]; k < offsets[i+1]; k++ {
			j := neighbours[k]
			if hops[j] < 0 {
				hops[j] = hops[i] + 1
				queue = append(queue, j)
			}
		}
	}

	amplitude := param(params, "amplitude_km", 0.35)
	trenchDepth := param(params, "trench_depth_km", 0.5)
	featureSize := param(params, "feature_size_km", 500)
	layer := &transformFabric{
		fabric:      make([]float64, n),
		trough:      make([]float64, n),
		influence:   make([]float64, n),
		roughness:   param(params, "roughness", 0.4),
		featureSize: featureSize,
		noise:       newValueNoise(seed),
	}
	for i, h := range hops {
		if h < 0 {
			continue
		}
		d := float64(h) * spacing
		decay := math.Exp(-d / fade)
		layer.fabric[i] = amplitude * decay * math.Sin(2*math.Pi*d/wavelength)
		layer.trough[i] = -trenchDepth * math.Exp(-0.5*(d/trenchWidth)*(d/trenchWidth))
		layer.influence[i] = decay
	}
	layer.extent = extent{
		scaleKm: min(wavelength, 2*trenchWidth, 2*featureSize),
		bounds:  capOfMask(world.Positions, layer.influence, marginRadians(world)),
	}
	return layer, nil
}

// Name returns the registered type name.
func (t *transformFabric) Name() string { return TransformFabric }

// Eval interpolates the fabric and trough at p and roughens the fabric.
func (t *transformFabric) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	interp := func(x []float64) float64 {
		return weights[0]*x[corners[0]] + weights[1]*x[corners[1]] + weights[2]*x[corners[2]]
	}
	influence := interp(t.influence)
	if !(influence > 0) {
		return fengine.Modifier{}
	}
	noise := t.noise.at(p.P, env.Radius(), t.featureSize, p.SpacingKm)
	dz := interp(t.fabric)*(0.6+0.4*noise) + interp(t.trough)
	return fengine.Modifier{DZ: dz, Influence: min(1, influence)}
}
