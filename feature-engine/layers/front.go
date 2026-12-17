// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"container/heap"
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

// frontDistance returns, for every sample, the distance in km to the latest
// interval's subduction fronts, crossing only samples on the chosen side.
// Samples with no distance are -1. Only the latest interval is used: earlier
// ones are event-time geometry that later motion has moved away.
//
// The value is the exact great-circle distance to the nearest front vertex:
// the search over the mesh only decides which vertex is nearest. Counting
// hops, or summing mesh edges, follows the triangular lattice's hexagonal
// metric, which banded the narrow profiles drawn from this field.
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

	km := make([]float64, n)
	for i := range km {
		km[i] = math.Inf(1)
	}
	key := make([]int32, n)
	source := make([]int32, n)
	for i := range source {
		source[i] = -1
	}
	queue := &distanceQueue{}
	for _, sd := range seeds {
		if km[sd.sample] == 0 {
			continue
		}
		km[sd.sample] = 0
		key[sd.sample] = sd.key
		source[sd.sample] = sd.sample
		heap.Push(queue, distanceEntry{sample: sd.sample})
	}
	heap.Init(queue)
	radius := env.Radius()
	// The shortest path only assigns each sample its nearest front vertex:
	// the path length itself follows the mesh's hexagonal metric, so the
	// value written is the exact great-circle distance to that vertex.
	for queue.Len() > 0 {
		e := heap.Pop(queue).(distanceEntry)
		i := e.sample
		if e.km > km[i] {
			continue
		}
		for k := offsets[i]; k < offsets[i+1]; k++ {
			j := neighbours[k]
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
			edge := radius * math.Acos(clampDot(dotVec(world.Positions[i], world.Positions[j])))
			if next := e.km + edge; next < km[j] {
				km[j] = next
				key[j] = key[i]
				source[j] = source[i]
				heap.Push(queue, distanceEntry{km: next, sample: j})
			}
		}
	}

	for i := range km {
		if source[i] < 0 {
			continue
		}
		if int(source[i]) == i {
			distance[i] = 0
			continue
		}
		distance[i] = radius * math.Acos(clampDot(dotVec(world.Positions[i], world.Positions[source[i]])))
	}
	return distance
}

// boundaryDistance returns, for every reached sample, the distance in km to
// the nearest sample outside the reached set. It is +Inf for every sample
// when the reached set is the whole sphere. Layers use it to fade out before
// the edge of a plate instead of being cut off there.
//
// A boundary sample whose front distance is below skipBelow is not a seed:
// that edge is the front itself, where the layer is anchored, not a seam it
// should fade away from.
func boundaryDistance(env *fengine.Env, reached []bool, front []float64, skipBelow float64) []float64 {
	world := env.World
	n := world.NumSamples()
	dist := make([]float64, n)
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	offsets, neighbours := env.Neighbours()
	queue := &distanceQueue{}
	for i := range n {
		if !reached[i] || front[i] < skipBelow {
			continue
		}
		for k := offsets[i]; k < offsets[i+1]; k++ {
			if !reached[neighbours[k]] {
				dist[i] = 0
				heap.Push(queue, distanceEntry{sample: int32(i)})
				break
			}
		}
	}
	if queue.Len() == 0 {
		return dist
	}
	heap.Init(queue)
	radius := env.Radius()
	for queue.Len() > 0 {
		e := heap.Pop(queue).(distanceEntry)
		i := e.sample
		if e.km > dist[i] {
			continue
		}
		for k := offsets[i]; k < offsets[i+1]; k++ {
			j := neighbours[k]
			if !reached[j] {
				continue
			}
			edge := radius * math.Acos(clampDot(dotVec(world.Positions[i], world.Positions[j])))
			if next := e.km + edge; next < dist[j] {
				dist[j] = next
				heap.Push(queue, distanceEntry{km: next, sample: j})
			}
		}
	}
	return dist
}

// clampDot keeps a dot product of unit vectors inside acos's domain.
func clampDot(v float64) float64 { return min(1, max(-1, v)) }

// distanceEntry is one queued sample of the shortest-path search.
type distanceEntry struct {
	km     float64
	sample int32
}

// distanceQueue is a min-heap of distanceEntry by km.
type distanceQueue []distanceEntry

func (q distanceQueue) Len() int           { return len(q) }
func (q distanceQueue) Less(i, j int) bool { return q[i].km < q[j].km }
func (q distanceQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *distanceQueue) Push(x any)        { *q = append(*q, x.(distanceEntry)) }
func (q *distanceQueue) Pop() any {
	old := *q
	e := old[len(old)-1]
	*q = old[:len(old)-1]
	return e
}
