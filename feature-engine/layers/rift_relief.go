// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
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
// records do not provide. Divergence is measured per boundary edge from the
// final plate rotations (radius × speed × axis × position).
//
// Distances are great-circle distances to the nearest divergent boundary
// edge, from a kd-tree over the edges' midpoints.
//
// Parameters: valley_depth_km (1.5), valley_width_km (250),
// shoulder_height_km (1), shoulder_offset_km (400), shoulder_width_km (300),
// max_distance_km (1500), roughness (0.3), feature_size_km (500).
const RiftRelief = "rift_relief"

func init() {
	fengine.Register(RiftRelief, newRiftRelief)
	fengine.Describe(RiftRelief, fengine.FeatureInfo{
		Group:   fengine.GroupOrogens,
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

func newRiftRelief(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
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

	n := world.NumSamples()

	boundaries, err := plateBoundaryContext(env)
	if err != nil {
		return nil, err
	}
	if boundaries == nil {
		return nil, fmt.Errorf("needs plate boundaries")
	}
	// A boundary edge is divergent when its two plates move apart across it;
	// records.go classified every edge once, and the nearest one per sample is
	// shared with fissure_volcanism.
	nearest, err := divergentBoundaryContext(env)
	if err != nil {
		return nil, err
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
	for i := range n {
		d := nearest.km[i]
		if math.IsInf(d, 1) || d > maxDistance {
			continue
		}
		// Fade to exactly zero at max_distance with zero slope instead of
		// cutting the Gaussian tails off with a nonzero value.
		end := 1 - smoothstep(0.8*maxDistance, maxDistance, d)
		layer.valley[i] = math.Exp(-0.5*(d/valleyWidth)*(d/valleyWidth)) * end
		x := (d - shoulderOffset) / shoulderWidth
		layer.shoulder[i] = math.Exp(-0.5*x*x) * end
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
	valley := min(1, max(0, SmoothField(env, p.P, r.valley)))
	shoulder := min(1, max(0, SmoothField(env, p.P, r.shoulder)))
	if !(valley > negligible) && !(shoulder > negligible) {
		return fengine.Modifier{}
	}
	n := r.noise.at(p.P, env.Radius(), r.featureSize, p.SpacingKm)
	dz := r.shoulderHeight*shoulder*(1+r.roughness*n) - r.valleyDepth*valley*(1+r.roughness*n)
	return fengine.Modifier{DZ: dz, Influence: min(1, max(valley, shoulder))}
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
