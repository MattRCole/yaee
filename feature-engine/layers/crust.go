// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"
	"sort"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// continentContext is the continental crust region as a continuous function:
// the smoothed crust share, its halfway contour, and that contour smoothed
// and re-detailed like a path. The mesh says where the continent is; the
// function decides the shape of its margin.
type continentContext struct {
	curve *pathContext
	field []float64 // per sample: smoothed continental share, 0 to 1
}

// newContinentContext builds the margin from the world's crust type.
// smoothing is the number of mesh averaging passes on the crust share.
func newContinentContext(env *fengine.Env, seed uint64, p pathContextParams, smoothing int) (*continentContext, error) {
	world := env.World
	p = p.withDefaults(env)
	crust := world.Attribute(yaee.AttrCrustType)
	if crust == nil || crust.Type != yaee.Uint8 || crust.Components != 1 {
		return nil, fmt.Errorf("needs the uint8 %s attribute", yaee.AttrCrustType)
	}
	field := make([]float64, world.NumSamples())
	for i, value := range crust.Uint8s {
		if value == yaee.CrustContinental {
			field[i] = 1
		}
	}
	field = smoothMask(env, field, smoothing)
	loops := levelLoops(world, field, 0.5)
	curve := &pathContext{radius: env.Radius(), env: env}
	noise := newValueNoise(seed)
	for _, loop := range loops {
		curve.addPolyline(loop, true, p, noise, nil, nil)
	}
	if len(curve.points) > 0 {
		curve.tree = newPointTree(curve.points)
	}
	return &continentContext{curve: curve, field: field}, nil
}

// distance returns the distance in km to the continental margin, positive
// inside continental crust. It is +Inf when the world has no margin.
func (c *continentContext) distance(p [3]float64) float64 {
	index, km := c.curve.nearest(p)
	if index < 0 {
		return math.Inf(1)
	}
	sign := 1.0
	if c.field[c.curve.env.NearestSample(p)] < 0.5 {
		sign = -1
	}
	return sign * km
}

// continentalContext returns the continental margin, shared by every layer
// through the Env.
func continentalContext(env *fengine.Env) (*continentContext, error) {
	value, err := env.Context("layers.continent", func() (any, error) {
		return newContinentContext(env, env.World.Config.Seed, pathContextParams{
			DenseKm: 10, SmoothKm: 100, NoiseAmplitude: 10, NoiseSize: 300,
		}, 20)
	})
	if err != nil {
		return nil, err
	}
	context, _ := value.(*continentContext)
	return context, nil
}

// levelLoops returns the closed contours of scalar at level, as ordered
// polylines over the world's triangles. Loops start at the lowest crossing
// point so the output is deterministic.
func levelLoops(w *yaee.World, scalar []float64, level float64) [][][3]float64 {
	crossing := make(map[uint64]int32)
	var points [][3]float64
	pointOf := func(i, j int32) int32 {
		a, b := i, j
		if a > b {
			a, b = b, a
		}
		key := uint64(uint32(a))<<32 | uint64(uint32(b))
		if index, ok := crossing[key]; ok {
			return index
		}
		t := (level - scalar[a]) / (scalar[b] - scalar[a])
		points = append(points, normalizeVec([3]float64{
			w.Positions[a][0] + t*(w.Positions[b][0]-w.Positions[a][0]),
			w.Positions[a][1] + t*(w.Positions[b][1]-w.Positions[a][1]),
			w.Positions[a][2] + t*(w.Positions[b][2]-w.Positions[a][2]),
		}))
		index := int32(len(points) - 1)
		crossing[key] = index
		return index
	}
	adjacency := make(map[int32][]int32)
	for _, tri := range w.Triangles {
		var found []int32
		for e := range 3 {
			i, j := tri[e], tri[(e+1)%3]
			if (scalar[i]-level)*(scalar[j]-level) < 0 {
				found = append(found, pointOf(i, j))
			}
		}
		if len(found) != 2 {
			continue
		}
		a, b := found[0], found[1]
		adjacency[a] = append(adjacency[a], b)
		adjacency[b] = append(adjacency[b], a)
	}
	starts := make([]int32, 0, len(adjacency))
	for start := range adjacency {
		starts = append(starts, start)
	}
	sort.Slice(starts, func(a, b int) bool { return starts[a] < starts[b] })
	visited := make(map[int32]bool)
	var loops [][][3]float64
	for _, start := range starts {
		if visited[start] {
			continue
		}
		var loop [][3]float64
		previous, current := int32(-1), start
		for {
			visited[current] = true
			loop = append(loop, points[current])
			next := int32(-1)
			for _, neighbour := range adjacency[current] {
				if neighbour != previous && !visited[neighbour] {
					next = neighbour
					break
				}
			}
			if next < 0 {
				break
			}
			previous, current = current, next
		}
		if len(loop) >= 3 {
			loops = append(loops, loop)
		}
	}
	return loops
}
