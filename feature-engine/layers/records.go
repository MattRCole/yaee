// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"
	"strconv"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// boundarySegment is one edge of the sample mesh whose endpoints belong to
// different plates, extracted once at build time so query code needs no mesh
// walk.
type boundarySegment struct {
	i, j           int32 // sample numbers of the two endpoints
	a, b           [3]float64
	plateA, plateB int32
	mid            [3]float64
	// normalSpeed and tangentialSpeed are the relative velocity of plate B
	// against plate A at mid, in km/My, along the outward normal and the
	// boundary tangent. They classify the edge once instead of per query.
	normalSpeed, tangentialSpeed float64
}

// plateBoundaries is the set of cross-plate edges, with a kd-tree over their
// midpoints for nearest-segment queries. The mesh is read once to build it;
// nothing after that depends on the triangulation.
type plateBoundaries struct {
	segments []boundarySegment
	tree     *pointTree
	maxHalf  float64
}

// plateBoundaryContext returns the cross-plate edges of the world, shared
// through the Env. It is nil when the world has no plate attribute or no
// boundary.
func plateBoundaryContext(env *fengine.Env) (*plateBoundaries, error) {
	value, err := env.Context("layers.plate-boundaries", func() (any, error) {
		return newPlateBoundaries(env), nil
	})
	if err != nil {
		return nil, err
	}
	context, _ := value.(*plateBoundaries)
	return context, nil
}

// newPlateBoundaries reads the world's triangles once and keeps every edge
// whose endpoints are in different plates.
func newPlateBoundaries(env *fengine.Env) *plateBoundaries {
	world := env.World
	plate := world.Attribute(yaee.AttrPlate)
	if plate == nil || plate.Type != yaee.Int32 || plate.Components != 1 || len(plate.Int32s) != world.NumSamples() {
		return nil
	}
	type edge struct{ i, j int32 }
	seen := make(map[edge]bool)
	b := &plateBoundaries{}
	for _, tri := range world.Triangles {
		for e := range 3 {
			i, j := tri[e], tri[(e+1)%3]
			if i > j {
				i, j = j, i
			}
			pa, pb := plate.Int32s[i], plate.Int32s[j]
			if pa == pb || seen[edge{i, j}] {
				continue
			}
			seen[edge{i, j}] = true
			a, c := world.Positions[i], world.Positions[j]
			b.segments = append(b.segments, boundarySegment{
				i: i, j: j, a: a, b: c, plateA: pa, plateB: pb,
				mid: normalizeVec([3]float64{a[0] + c[0], a[1] + c[1], a[2] + c[2]}),
			})
		}
	}
	if len(b.segments) == 0 {
		return nil
	}
	radius := world.Config.Radius
	for k := range b.segments {
		s := &b.segments[k]
		// The prune bound needs the distance from the midpoint to an
		// endpoint: the segment's half length, not the midpoint's sagitta.
		b.maxHalf = max(b.maxHalf, max(lengthVec(subVec(s.a, s.mid)), lengthVec(subVec(s.b, s.mid))))
		if s.plateA < 0 || int(s.plateA) >= len(world.PlateMotions) ||
			s.plateB < 0 || int(s.plateB) >= len(world.PlateMotions) {
			continue
		}
		outward := subVec(s.b, s.a)
		outward = subVec(outward, scaleVec(s.mid, dotVec(outward, s.mid)))
		if lengthVec(outward) < 1e-12 {
			continue
		}
		outward = normalizeVec(outward)
		own := plateVelocity(world.PlateMotions[s.plateA], s.mid, radius)
		other := plateVelocity(world.PlateMotions[s.plateB], s.mid, radius)
		relative := subVec(other, own)
		s.normalSpeed = dotVec(relative, outward)
		s.tangentialSpeed = dotVec(relative, normalizeVec(crossVec(s.mid, outward)))
	}
	mids := make([][3]float64, len(b.segments))
	for i, s := range b.segments {
		mids[i] = s.mid
	}
	b.tree = newPointTree(mids)
	return b
}

// nearest returns the nearest segment accepted by keep (all when keep is nil),
// its index, and the great-circle distance in km. It is (-1, +Inf) when no
// segment is accepted.
func (b *plateBoundaries) nearest(p [3]float64, radius float64, keep func(int) bool) (int32, float64) {
	best, index := math.Inf(1), int32(-1)
	b.search(0, p, keep, &best, &index)
	if index < 0 {
		return -1, math.Inf(1)
	}
	return index, radius * 2 * math.Asin(min(1, best/2))
}

// search walks the tree, pruning by the chord distance to the node's box less
// the longest half segment, which lower-bounds the distance to any segment
// whose midpoint is in the box.
func (b *plateBoundaries) search(node int32, p [3]float64, keep func(int) bool, best *float64, index *int32) {
	n := &b.tree.nodes[node]
	if boxChord(n.min, n.max, p)-b.maxHalf >= *best {
		return
	}
	if n.left < 0 {
		for k := n.lo; k < n.hi; k++ {
			i := int(b.tree.order[k])
			if keep != nil && !keep(i) {
				continue
			}
			if chord := distanceToSegment(p, b.segments[i].a, b.segments[i].b); chord < *best {
				*best, *index = chord, int32(i)
			}
		}
		return
	}
	// Descend the nearer child first so the bound tightens before the other
	// is visited.
	left, right := n.left, n.right
	if boxChord(b.tree.nodes[right].min, b.tree.nodes[right].max, p) < boxChord(b.tree.nodes[left].min, b.tree.nodes[left].max, p) {
		left, right = right, left
	}
	b.search(left, p, keep, best, index)
	b.search(right, p, keep, best, index)
}

// sampleGraph is a k-nearest-neighbour adjacency over the sample positions,
// in compressed rows. It is a spatial graph from the kd-tree, not the mesh's
// triangulation.
type sampleGraph struct {
	offsets    []int32
	neighbours []int32
}

// sampleNeighbourContext returns the k nearest samples of each sample,
// excluding itself, shared through the Env.
func sampleNeighbourContext(env *fengine.Env, k int) (*sampleGraph, error) {
	value, err := env.Context("layers.knn-"+strconv.Itoa(k), func() (any, error) {
		world := env.World
		n := world.NumSamples()
		tree := newPointTree(world.Positions)
		g := &sampleGraph{offsets: make([]int32, n+1)}
		for i := range n {
			count := 0
			for _, j := range tree.nearestK(world.Positions[i], k+1) {
				if int(j) == i || count == k {
					continue
				}
				g.neighbours = append(g.neighbours, j)
				count++
			}
			g.offsets[i+1] = int32(len(g.neighbours))
		}
		return g, nil
	})
	if err != nil {
		return nil, err
	}
	g, _ := value.(*sampleGraph)
	return g, nil
}
