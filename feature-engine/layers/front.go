// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// frontSide selects which side of a subduction front a distance is measured
// on.
type frontSide int

const (
	// frontDowngoing is the descending plate's side.
	frontDowngoing frontSide = iota
	// frontOverriding is the upper plate's side.
	frontOverriding
)

// frontDistance returns, for every sample, the graph distance in km to the
// latest interval's subduction fronts, crossing only samples on the chosen
// side. Samples with no distance are -1. Only the latest interval is used:
// earlier ones are event-time geometry that later motion has moved away.
//
// The side is decided by stable plate identities: a sample is on the chosen
// side when its final plate's lineage identity is the record's Downgoing or
// OverridingIdentity. Without the lineage or plate attribute, the downgoing
// search crosses oceanic crust only, and the overriding search is not
// restricted.
func frontDistance(env *fengine.Env, side frontSide) []float64 {
	world := env.World
	n := world.NumSamples()
	distance := make([]float64, n)
	for i := range distance {
		distance[i] = -1
	}

	latest := math.Inf(-1)
	for _, record := range world.SubductionFrontHistory {
		latest = max(latest, record.StartTime)
	}
	if math.IsInf(latest, -1) {
		return distance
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
		want := record.DowngoingIdentity
		if side == frontOverriding {
			want = record.OverridingIdentity
		}
		for _, vertex := range record.Vertices {
			s := int32(locator.Nearest(vertex.Position[0], vertex.Position[1], vertex.Position[2]))
			if !useLineage {
				seeds = append(seeds, seed{sample: s})
				continue
			}
			// The front sample may belong to either side; take the closest
			// sample of the wanted identity among it and its neighbours.
			best, bestDot := int32(-1), -2.0
			candidate := func(j int32) {
				label := plate.Int32s[j]
				if label < 0 || int(label) >= len(finalPlates) || finalPlates[label] != want {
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
		}
	}
	if len(seeds) == 0 {
		return distance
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
	for head := 0; head < len(queue); head++ {
		i := queue[head]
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
			} else if side == frontDowngoing {
				if crust == nil || crust.Type != yaee.Uint8 || crust.Uint8s[j] != yaee.CrustOceanic {
					continue
				}
			}
			hops[j] = hops[i] + 1
			key[j] = key[i]
			queue = append(queue, j)
		}
	}

	spacing := env.MeanSpacingKm()
	for i, h := range hops {
		if h >= 0 {
			distance[i] = float64(h) * spacing
		}
	}
	return distance
}
