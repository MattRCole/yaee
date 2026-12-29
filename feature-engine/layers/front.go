// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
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

// frontTrees holds the latest interval's front vertices, grouped by the stable
// plate identity on one side, with a kd-tree per group.
type frontTrees struct {
	byIdentity map[uint64]*pointTree
	all        *pointTree
}

// frontTreeContext returns the front vertices of the latest interval for the
// chosen side, shared through the Env. Only the latest interval is used:
// earlier ones are event-time geometry that later motion has moved away.
func frontTreeContext(env *fengine.Env, side frontSide) (*frontTrees, error) {
	key := "layers.front-downgoing"
	if side == frontOverriding {
		key = "layers.front-overriding"
	}
	value, err := env.Context(key, func() (any, error) {
		world := env.World
		latest := math.Inf(-1)
		for _, record := range world.SubductionFrontHistory {
			latest = max(latest, record.StartTime)
		}
		if math.IsInf(latest, -1) {
			return (*frontTrees)(nil), nil
		}
		groups := make(map[uint64][][3]float64)
		var all [][3]float64
		for _, record := range world.SubductionFrontHistory {
			if record.StartTime != latest {
				continue
			}
			identity := record.DowngoingIdentity
			if side == frontOverriding {
				identity = record.OverridingIdentity
			}
			for _, vertex := range record.Vertices {
				groups[identity] = append(groups[identity], vertex.Position)
				all = append(all, vertex.Position)
			}
		}
		trees := &frontTrees{byIdentity: make(map[uint64]*pointTree, len(groups))}
		for identity, points := range groups {
			trees.byIdentity[identity] = newPointTree(points)
		}
		if len(all) > 0 {
			trees.all = newPointTree(all)
		}
		return trees, nil
	})
	if err != nil {
		return nil, err
	}
	trees, _ := value.(*frontTrees)
	return trees, nil
}

// frontDistance returns, for every sample, the great-circle distance in km to
// the latest interval's subduction fronts, on the chosen side. Samples with no
// distance are -1.
//
// The side is decided by stable plate identities: a sample is on the chosen
// side when its final plate's lineage identity is the record's Downgoing or
// OverridingIdentity. Without the lineage or plate attribute, the downgoing
// side is oceanic crust only, and the overriding side is not restricted.
//
// The distance is the exact great-circle distance to the nearest front vertex
// of that identity, from a kd-tree over the vertices. No mesh walk is involved.
//
// The result is shared through the Env: several layers need the same side, and
// it is one full pass over the samples. The returned slice is read-only.
func frontDistance(env *fengine.Env, side frontSide) []float64 {
	key := "layers.front-distance-downgoing"
	if side == frontOverriding {
		key = "layers.front-distance-overriding"
	}
	value, err := env.Context(key, func() (any, error) {
		return computeFrontDistance(env, side), nil
	})
	if err != nil {
		distance := make([]float64, env.World.NumSamples())
		for i := range distance {
			distance[i] = -1
		}
		return distance
	}
	distance, _ := value.([]float64)
	return distance
}

// computeFrontDistance does the work of frontDistance, once per side.
func computeFrontDistance(env *fengine.Env, side frontSide) []float64 {
	world := env.World
	n := world.NumSamples()
	distance := make([]float64, n)
	for i := range distance {
		distance[i] = -1
	}
	plate := world.Attribute(yaee.AttrPlate)
	crust := world.Attribute(yaee.AttrCrustType)
	var finalPlates []uint64
	if world.PlateLineage != nil {
		finalPlates = world.PlateLineage.FinalPlates
	}
	useLineage := plate != nil && plate.Type == yaee.Int32 && plate.Components == 1 && len(finalPlates) > 0

	trees, err := frontTreeContext(env, side)
	if err != nil || trees == nil {
		return distance
	}
	radius := env.Radius()
	positions := world.Positions
	parallelRange(n, func(lo, hi int) {
		for i := lo; i < hi; i++ {
			var tree *pointTree
			if useLineage {
				label := plate.Int32s[i]
				if label < 0 || int(label) >= len(finalPlates) {
					continue
				}
				tree = trees.byIdentity[finalPlates[label]]
			} else {
				if side == frontDowngoing && (crust == nil || crust.Type != yaee.Uint8 || crust.Uint8s[i] != yaee.CrustOceanic) {
					continue
				}
				tree = trees.all
			}
			if tree == nil {
				continue
			}
			index, chord := tree.nearest(positions[i])
			if index < 0 {
				continue
			}
			distance[i] = radius * 2 * math.Asin(min(1, chord/2))
		}
	})
	return distance
}

// frontDistanceAt returns the great-circle distance in km from p to the
// latest interval's front on the chosen side, or -1 when p's nearest sample is
// not on that side. The side is read from the nearest sample, as the
// per-sample fields do; the distance itself is exact and mesh-free.
func frontDistanceAt(env *fengine.Env, p [3]float64, side frontSide) float64 {
	trees, err := frontTreeContext(env, side)
	if err != nil || trees == nil {
		return -1
	}
	world := env.World
	nearest := env.NearestSample(p)
	if nearest < 0 {
		return -1
	}
	plate := world.Attribute(yaee.AttrPlate)
	crust := world.Attribute(yaee.AttrCrustType)
	var finalPlates []uint64
	if world.PlateLineage != nil {
		finalPlates = world.PlateLineage.FinalPlates
	}
	var tree *pointTree
	if plate != nil && plate.Type == yaee.Int32 && plate.Components == 1 && len(finalPlates) > 0 {
		label := plate.Int32s[nearest]
		if label < 0 || int(label) >= len(finalPlates) {
			return -1
		}
		tree = trees.byIdentity[finalPlates[label]]
	} else {
		if side == frontDowngoing && (crust == nil || crust.Type != yaee.Uint8 || crust.Uint8s[nearest] != yaee.CrustOceanic) {
			return -1
		}
		tree = trees.all
	}
	if tree == nil {
		return -1
	}
	index, chord := tree.nearest(p)
	if index < 0 {
		return -1
	}
	return env.Radius() * 2 * math.Asin(min(1, chord/2))
}

// boundaryDistance returns, for every reached sample, the great-circle
// distance in km to the nearest plate edge bounding the reached region. It is
// +Inf when there is none. Layers use it to fade out before the edge of a
// plate instead of being cut off there.
//
// An edge on the front itself (both sides' front distance below skipBelow) is
// not counted: that is the front the layer is anchored to, not a seam it
// should fade away from.
func boundaryDistance(env *fengine.Env, reached []bool, front []float64, skipBelow float64) []float64 {
	world := env.World
	n := world.NumSamples()
	dist := make([]float64, n)
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	boundaries, err := plateBoundaryContext(env)
	if err != nil || boundaries == nil {
		return dist
	}
	// Keep only the edges that bound the reached region. Searching the whole
	// boundary for each sample would visit every node wherever no kept edge is
	// near, because the best distance stays infinite and nothing prunes. A
	// tree over the kept edges prunes by their own extent instead.
	subset := &plateBoundaries{}
	for k := range boundaries.segments {
		s := &boundaries.segments[k]
		// A plate edge bounds the reached region both when it separates a
		// reached sample from an unreached one and when it separates two
		// reached samples of different plate identities, whose front
		// distances are independent and can differ by thousands of km. Both
		// are seams the layer must fade before.
		if !reached[s.i] && !reached[s.j] {
			continue
		}
		// A front edge is the layer's anchor, not a seam to fade from.
		if max(front[s.i], front[s.j]) < skipBelow {
			continue
		}
		subset.segments = append(subset.segments, *s)
	}
	if len(subset.segments) == 0 {
		return dist
	}
	mids := make([][3]float64, len(subset.segments))
	for k, s := range subset.segments {
		mids[k] = s.mid
		subset.maxHalf = max(subset.maxHalf, max(lengthVec(subVec(s.a, s.mid)), lengthVec(subVec(s.b, s.mid))))
	}
	subset.tree = newPointTree(mids)
	radius := env.Radius()
	positions := world.Positions
	parallelRange(n, func(lo, hi int) {
		for i := lo; i < hi; i++ {
			if !reached[i] {
				continue
			}
			if _, km := subset.nearest(positions[i], radius, nil); !math.IsInf(km, 1) {
				dist[i] = km
			}
		}
	})
	return dist
}

// frontBoundaryDistance returns boundaryDistance for one side of the latest
// front, shared through the Env: several layers need the same edge, and it is
// one full pass over the samples. The returned slice is read-only, and +Inf
// where the reached region has no edge.
func frontBoundaryDistance(env *fengine.Env, side frontSide) []float64 {
	key := "layers.front-edge-downgoing"
	if side == frontOverriding {
		key = "layers.front-edge-overriding"
	}
	value, err := env.Context(key, func() (any, error) {
		front := frontDistance(env, side)
		reached := make([]bool, len(front))
		for i, d := range front {
			reached[i] = d >= 0
		}
		return boundaryDistance(env, reached, front, 2*env.MeanSpacingKm()), nil
	})
	if err == nil {
		if edge, ok := value.([]float64); ok {
			return edge
		}
	}
	edge := make([]float64, env.World.NumSamples())
	for i := range edge {
		edge[i] = math.Inf(1)
	}
	return edge
}
