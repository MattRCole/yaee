// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// FissureVolcanism raises a field of low eruptive fissure ridges and broad
// subtle rises along divergent plate boundaries. It is a scenario assumption,
// not a record: YAEE models no magma, melt, or eruption, and two plates moving
// apart is not evidence that anything erupted. It is not a dike model, a vent
// record, or a lava flow. Each fissure is a pair of short parallel ramparts
// straddling the boundary over a broad swell - ridges and rises, not cones.
//
// A boundary edge is divergent when its precomputed normal speed is positive
// (records.go); the speed also sets the strength, up to
// full_speed_km_per_my. The tangential component does not shape a fissure that
// follows the boundary as drawn. Ridges are segmented along strike by a
// band-limited noise field, so their lengths vary and gaps open between them.
// Distances are great-circle distances to the nearest divergent boundary edge.
//
// Parameters: ridge_height_km (0.25), ridge_width_km (35), ridge_offset_km
// (45), rise_height_km (0.1), rise_width_km (110), segment_size_km (220),
// segment_depth (0.9), max_distance_km (400), full_speed_km_per_my (60),
// roughness (0.3), feature_size_km (300).
const FissureVolcanism = "fissure_volcanism"

func init() {
	fengine.Register(FissureVolcanism, newFissureVolcanism)
	fengine.Describe(FissureVolcanism, fengine.FeatureInfo{
		Group:   fengine.GroupVolcanism,
		Summary: "Raises short parallel fissure ridges and broad subtle rises along divergent plate boundaries. This is a scenario assumption: YAEE models no magma, so treat the volcanism as plausible fiction.",
		LookFor: "Low paired ridges straddling spreading boundaries, broken along strike into segments of varying length, over a faint broad swell. It should follow the boundary, be strongest where plates separate fastest, and never read as a chain of cones.",
		Term:    "Fissure eruption",
		Link:    "https://en.wikipedia.org/wiki/Fissure_eruption",
		Params: []fengine.ParamSpec{
			{Name: "ridge_height_km", Default: 0.25, Min: 0, Max: 3, Doc: "km; greatest height of the paired ramparts"},
			{Name: "ridge_width_km", Default: 35, Min: 5, Max: 300, Doc: "km; half-width of each rampart across strike"},
			{Name: "ridge_offset_km", Default: 45, Min: 0, Max: 1000, Doc: "km; distance from the boundary to each rampart crest"},
			{Name: "rise_height_km", Default: 0.1, Min: 0, Max: 2, Doc: "km; greatest height of the broad central swell"},
			{Name: "rise_width_km", Default: 110, Min: 10, Max: 1000, Doc: "km; half-width of the central swell across strike"},
			{Name: "segment_size_km", Default: 220, Min: 20, Max: 5000, Doc: "km; approximate along-strike size of the fissure segments"},
			{Name: "segment_depth", Default: 0.9, Min: 0, Max: 1, Doc: "share of the ridge the segmentation may remove; 1 leaves gaps"},
			{Name: "max_distance_km", Default: 400, Min: 50, Max: 5000, Doc: "km; beyond this from a divergent boundary the layer is zero"},
			{Name: "full_speed_km_per_my", Default: 60, Min: 0, Max: 500, Doc: "km/My; opening speed at which the field reaches full strength; 0 uses the full strength everywhere"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the height the noise may add or remove"},
			{Name: "feature_size_km", Default: 300, Min: 50, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// fissureVolcanism raises segmented fissure ridges along divergent boundaries.
type fissureVolcanism struct {
	extent
	ridge       []float64 // per sample: paired ramparts, 1 at a crest
	rise        []float64 // per sample: broad central swell, 1 on the boundary
	ridgeHeight float64   // km
	riseHeight  float64   // km
	roughness   float64   // share of the height the noise may change
	featureSize float64   // km
	noise       valueNoise
}

func newFissureVolcanism(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	world := env.World
	plate := world.Attribute(yaee.AttrPlate)
	if plate == nil || plate.Type != yaee.Int32 || plate.Components != 1 {
		return nil, fmt.Errorf("needs the %s int32 attribute", yaee.AttrPlate)
	}
	if len(world.PlateMotions) == 0 {
		return nil, fmt.Errorf("needs the final plate motions")
	}
	ridgeWidth := param(params, "ridge_width_km", 35)
	riseWidth := param(params, "rise_width_km", 110)
	segmentSize := param(params, "segment_size_km", 220)
	if !(ridgeWidth > 0) || !(riseWidth > 0) || !(segmentSize > 0) {
		return nil, fmt.Errorf("ridge_width_km, rise_width_km, and segment_size_km must be greater than 0")
	}
	ridgeOffset := param(params, "ridge_offset_km", 45)
	maxDistance := param(params, "max_distance_km", 400)
	fullSpeed := param(params, "full_speed_km_per_my", 60)
	segmentDepth := min(1, max(0, param(params, "segment_depth", 0.9)))
	featureSize := param(params, "feature_size_km", 300)

	radius := world.Config.Radius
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
	// shared with rift_relief.
	nearest, err := divergentBoundaryContext(env)
	if err != nil {
		return nil, err
	}

	layer := &fissureVolcanism{
		ridge:       make([]float64, n),
		rise:        make([]float64, n),
		ridgeHeight: param(params, "ridge_height_km", 0.25),
		riseHeight:  param(params, "rise_height_km", 0.1),
		roughness:   param(params, "roughness", 0.3),
		featureSize: featureSize,
		noise:       newValueNoise(seed),
	}
	spacing := env.MeanSpacingKm()
	for i := range n {
		k, d := nearest.index[i], nearest.km[i]
		if k < 0 || math.IsInf(d, 1) || d > maxDistance {
			continue
		}
		strength := 1.0
		if fullSpeed > 0 {
			strength = min(1, boundaries.segments[k].normalSpeed/fullSpeed)
		}
		// Along strike the field breaks into segments of varying length: one
		// band-limited noise value gates the ramparts and the swell together.
		v := 0.5 + 0.5*layer.noise.at(world.Positions[i], radius, segmentSize, spacing)
		segment := 1 - segmentDepth*(1-smoothstep(0.25, 0.75, v))
		end := 1 - smoothstep(0.8*maxDistance, maxDistance, d)
		w := strength * segment * end
		if !(w > 0) {
			continue
		}
		layer.ridge[i] = w * fissureBump((d-ridgeOffset)/ridgeWidth)
		layer.rise[i] = w * fissureBump(d/riseWidth)
	}
	layer.extent = extent{
		scaleKm: min(2*ridgeWidth, 2*riseWidth, 2*segmentSize, 2*featureSize),
		bounds:  capOfMask(world.Positions, maskMax(layer.ridge, layer.rise), marginRadians(world)),
	}
	return layer, nil
}

// Name returns the registered type name.
func (f *fissureVolcanism) Name() string { return FissureVolcanism }

// Eval interpolates the rampart and swell fields at p and raises them,
// roughened by band-limited noise. It never lowers the surface.
func (f *fissureVolcanism) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	ridge := min(1, max(0, SmoothField(env, p.P, f.ridge)))
	rise := min(1, max(0, SmoothField(env, p.P, f.rise)))
	if !(ridge > negligible) && !(rise > negligible) {
		return fengine.Modifier{}
	}
	n := f.noise.at(p.P, env.Radius(), f.featureSize, p.SpacingKm)
	dz := f.ridgeHeight*ridge*(1+f.roughness*n) + f.riseHeight*rise*(1+0.5*f.roughness*n)
	return fengine.Modifier{DZ: max(0, dz), Influence: min(1, ridge+rise)}
}

// fissureBump is a compact bump in [-1, 1]: 1 at x = 0 and exactly 0 with zero
// slope at |x| >= 1.
func fissureBump(x float64) float64 {
	if !(math.Abs(x) < 1) {
		return 0
	}
	t := 1 - x*x
	return t * t
}
