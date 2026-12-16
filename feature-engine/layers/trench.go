// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// Trench carves the narrow deep trough along subduction fronts, on the
// downgoing side of each front. It is a stylized trench profile, not a record
// of one: YAEE's front snapshots are one-step cues, not trench geometry.
//
// The side comes from stable plate identities: a sample is on the downgoing
// side when its final plate's lineage identity is the front's
// DowngoingIdentity. Without the lineage or plate attribute it falls back to
// propagating through oceanic crust only. Only the latest interval's fronts
// are used, since earlier ones are event-time geometry that later motion has
// moved away.
//
// Parameters: depth_km (4), the greatest trough depth; width_km (50), the
// Gaussian width; max_distance_km (500); roughness (0.3); feature_size_km
// (400).
const Trench = "trench"

func init() {
	fengine.Register(Trench, newTrench)
	fengine.Describe(Trench, fengine.FeatureInfo{
		Summary: "Carves a narrow trough along the downgoing side of subduction fronts, like an oceanic trench. It is a stylized profile from a front cue, not recorded trench geometry.",
		LookFor: "A thin dark line hugging one side of subduction fronts, inside oceanic crust, following the front's bends. It should not form a symmetric ring around the front, and it should fade where plates no longer converge.",
		Term:    "Oceanic trench",
		Link:    "https://en.wikipedia.org/wiki/Oceanic_trench",
		Params: []fengine.ParamSpec{
			{Name: "depth_km", Default: 4, Min: 0, Max: 11, Doc: "km; greatest trough depth at the front"},
			{Name: "width_km", Default: 50, Min: 10, Max: 300, Doc: "km; Gaussian width of the trough"},
			{Name: "max_distance_km", Default: 500, Min: 50, Max: 3000, Doc: "km; beyond this from a front the layer is zero"},
			{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the depth the noise may add or remove"},
			{Name: "feature_size_km", Default: 400, Min: 100, Max: 5000, Doc: "km; approximate size of the noise features"},
		},
	})
}

// trench lowers a trough along the downgoing side of subduction fronts.
type trench struct {
	extent
	profile     []float64 // per sample: negative trough depth, 0 outside
	mask        []float64 // per sample: trough profile, 1 at the front
	depth       float64   // km
	roughness   float64
	featureSize float64
	noise       valueNoise
}

func newTrench(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	widthKm := param(params, "width_km", 50)
	maxDistanceKm := param(params, "max_distance_km", 500)
	if !(widthKm > 0) || !(maxDistanceKm > 0) {
		return nil, fmt.Errorf("width_km and max_distance_km must be greater than 0")
	}
	n := env.World.NumSamples()
	t := &trench{
		profile:     make([]float64, n),
		mask:        make([]float64, n),
		depth:       param(params, "depth_km", 4),
		roughness:   param(params, "roughness", 0.3),
		featureSize: param(params, "feature_size_km", 400),
		noise:       newValueNoise(seed),
	}
	if err := t.fill(env, widthKm, maxDistanceKm); err != nil {
		return nil, err
	}
	t.extent = extent{
		scaleKm: 2 * widthKm,
		bounds:  capOfMask(env.World.Positions, t.mask, marginRadians(env.World)),
	}
	return t, nil
}

// fill marks the trough around the latest interval's fronts.
func (t *trench) fill(env *fengine.Env, widthKm, maxDistanceKm float64) error {
	world := env.World
	n := world.NumSamples()

	latest := math.Inf(-1)
	for _, record := range world.SubductionFrontHistory {
		latest = max(latest, record.StartTime)
	}
	if math.IsInf(latest, -1) {
		return nil
	}
	locator := env.Locator
	plate := world.Attribute(yaee.AttrPlate)
	crust := world.Attribute(yaee.AttrCrustType)
	var finalPlates []uint64
	if world.PlateLineage != nil {
		finalPlates = world.PlateLineage.FinalPlates
	}
	useLineage := plate != nil && plate.Type == yaee.Int32 && plate.Components == 1 && len(finalPlates) > 0
	offsets, neighbours := env.Neighbours()

	// A key names one stable identity, so a search only crosses samples of
	// the identity it started on.
	keys := make(map[uint64]int32)
	keyOf := func(s int32) (int32, bool) {
		label := plate.Int32s[s]
		if label < 0 || int(label) >= len(finalPlates) {
			return 0, false
		}
		identity := finalPlates[label]
		key, ok := keys[identity]
		if !ok {
			key = int32(len(keys))
			keys[identity] = key
		}
		return key, true
	}

	type seed struct {
		sample int32
		key    int32
	}
	var seeds []seed
	for _, record := range world.SubductionFrontHistory {
		if record.StartTime != latest {
			continue
		}
		for _, vertex := range record.Vertices {
			s := int32(locator.Nearest(vertex.Position[0], vertex.Position[1], vertex.Position[2]))
			if useLineage {
				// The front sample may belong to either side; take the
				// closest sample of the downgoing identity among it and its
				// neighbours.
				best, bestDot := int32(-1), -2.0
				candidate := func(j int32) {
					label := plate.Int32s[j]
					if label < 0 || int(label) >= len(finalPlates) || finalPlates[label] != record.DowngoingIdentity {
						return
					}
					if d := dotVec(world.Positions[j], vertex.Position); d > bestDot {
						best, bestDot = j, d
					}
				}
				candidate(s)
				for k := offsets[s]; k < offsets[s+1]; k++ {
					candidate(neighbours[k])
				}
				if best < 0 {
					continue
				}
				key, ok := keyOf(best)
				if !ok {
					continue
				}
				seeds = append(seeds, seed{sample: best, key: key})
				continue
			}
			seeds = append(seeds, seed{sample: s})
		}
	}
	if len(seeds) == 0 {
		return nil
	}

	hops := make([]int32, n)
	key := make([]int32, n)
	for i := range hops {
		hops[i] = -1
	}
	queue := make([]int32, 0, len(seeds))
	for _, sd := range seeds {
		if hops[sd.sample] >= 0 {
			continue
		}
		hops[sd.sample] = 0
		key[sd.sample] = sd.key
		queue = append(queue, sd.sample)
	}
	spacing := env.MeanSpacingKm()
	maxHops := int32(math.Ceil(maxDistanceKm / spacing))
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		if hops[i] >= maxHops {
			continue
		}
		for k := offsets[i]; k < offsets[i+1]; k++ {
			j := neighbours[k]
			if hops[j] >= 0 {
				continue
			}
			if useLineage {
				kj, ok := keyOf(j)
				if !ok || kj != key[i] {
					continue
				}
			} else if crust == nil || crust.Type != yaee.Uint8 || crust.Uint8s[j] != yaee.CrustOceanic {
				continue
			}
			hops[j] = hops[i] + 1
			key[j] = key[i]
			queue = append(queue, j)
		}
	}

	for i, h := range hops {
		if h < 0 {
			continue
		}
		x := float64(h) * spacing / widthKm
		fall := math.Exp(-0.5 * x * x)
		t.profile[i] = -t.depth * fall
		t.mask[i] = fall
	}
	return nil
}

// Name returns the registered type name.
func (t *trench) Name() string { return Trench }

// Eval interpolates the trough and roughens its depth. It never raises.
func (t *trench) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	corners, weights := env.SampleWeights(p.P)
	interp := func(x []float64) float64 {
		return weights[0]*x[corners[0]] + weights[1]*x[corners[1]] + weights[2]*x[corners[2]]
	}
	mask := interp(t.mask)
	if !(mask > 0) {
		return fengine.Modifier{}
	}
	dz := interp(t.profile) * (1 + t.roughness*t.noise.at(p.P, env.Radius(), t.featureSize, p.SpacingKm))
	return fengine.Modifier{DZ: min(0, dz), Influence: mask}
}
