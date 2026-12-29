// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"
	"sort"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// continentContext is the continental crust region as a continuous function:
// the smoothed crust share, its halfway contour, and that contour smoothed
// and re-detailed like a path. The mesh says where the continent is; the
// function decides the shape of its margin.
type continentContext struct {
	curve  *pathContext
	field  []float64   // per sample: smoothed continental share, 0 to 1
	sides  *coastSides // orientation of the contour loops
	nearKm float64     // within this of the curve, the side is decided locally
}

// coastSides records, for every dense contour point, the tangent-plane
// direction that points into the continent, so the sign of a distance agrees
// with the drawn coastline instead of the nearest sample.
type coastSides struct {
	points    [][3]float64
	insideDir [][3]float64
	tree      *pointTree
}

// newCoastSides orients each closed contour loop once.
func newCoastSides(loops [][][3]float64) *coastSides {
	s := &coastSides{}
	for _, loop := range loops {
		if len(loop) < 3 {
			continue
		}
		orient := loopOrientation(loop)
		for i, q := range loop {
			prev, next := loop[(i-1+len(loop))%len(loop)], loop[(i+1)%len(loop)]
			tangent := normalizeVec([3]float64{next[0] - prev[0], next[1] - prev[1], next[2] - prev[2]})
			u := crossVec(q, tangent)
			if orient < 0 {
				u = scaleVec(u, -1)
			}
			s.points = append(s.points, q)
			s.insideDir = append(s.insideDir, u)
		}
	}
	if len(s.points) > 0 {
		s.tree = newPointTree(s.points)
	}
	return s
}

// loopOrientation returns +1 when the loop runs counterclockwise seen from
// outside the sphere, -1 when it runs clockwise. It projects the loop onto the
// tangent plane at its centroid with a right-handed basis.
func loopOrientation(loop [][3]float64) float64 {
	var sum [3]float64
	for _, p := range loop {
		sum = [3]float64{sum[0] + p[0], sum[1] + p[1], sum[2] + p[2]}
	}
	centre := normalizeVec(sum)
	if lengthVec(centre) == 0 {
		return 1
	}
	axis := [3]float64{1, 0, 0}
	if math.Abs(centre[0]) > 0.9 {
		axis = [3]float64{0, 1, 0}
	}
	e1 := normalizeVec(crossVec(centre, axis))
	e2 := crossVec(centre, e1)
	area := 0.0
	for i := range loop {
		a, b := loop[i], loop[(i+1)%len(loop)]
		ax, ay := dotVec(a, e1), dotVec(a, e2)
		bx, by := dotVec(b, e1), dotVec(b, e2)
		area += ax*by - bx*ay
	}
	if area < 0 {
		return -1
	}
	return 1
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
		curve.addPolyline(resampleLoop(loop, env.Radius(), p.DenseKm), true, p, noise, nil, nil)
	}
	if len(curve.points) > 0 {
		curve.prepareSegments()
	}
	return &continentContext{
		curve:  curve,
		field:  field,
		sides:  newCoastSides(loops),
		nearKm: 3 * env.MeanSpacingKm(),
	}, nil
}

// distance returns the distance in km to the continental margin, positive
// inside continental crust. It is +Inf when the world has no margin. Near the
// drawn coastline the side is decided from the loop's orientation, so the mask
// boundary is the coast path; farther away the smoothed crust share decides.
func (c *continentContext) distance(p [3]float64) float64 {
	index, km := c.curve.nearest(p)
	if index < 0 {
		return math.Inf(1)
	}
	inside := false
	if c.sides != nil && c.sides.tree != nil && km <= c.nearKm {
		if at, _ := c.sides.tree.nearest(p); at >= 0 {
			inside = dotVec(subVec(p, c.sides.points[at]), c.sides.insideDir[at]) >= 0
		}
	} else {
		corners, weights := c.curve.env.SampleWeights(p)
		share := weights[0]*c.field[corners[0]] +
			weights[1]*c.field[corners[1]] +
			weights[2]*c.field[corners[2]]
		inside = share >= 0.5
	}
	if inside {
		return km
	}
	return -km
}

// continentalCoast returns, per sample, the distance in km inland from the
// continental margin, 0 at sea. It is shared through the Env: several layers
// need the same field. The returned slice is read-only.
func continentalCoast(env *fengine.Env) ([]float64, error) {
	value, err := env.Context("layers.continent-coast", func() (any, error) {
		continent, err := continentalContext(env)
		if err != nil {
			return nil, err
		}
		positions := env.World.Positions
		coast := make([]float64, len(positions))
		parallelRange(len(positions), func(lo, hi int) {
			for i := lo; i < hi; i++ {
				coast[i] = max(0, continent.distance(positions[i]))
			}
		})
		return coast, nil
	})
	if err != nil {
		return nil, err
	}
	coast, _ := value.([]float64)
	return coast, nil
}

// crustFadeKm is the distance over which a crust-class mask fades across a
// coastline, in km. A binary crust class cannot be a hard step without leaving
// a cliff where a feature meets the other crust type, so it is averaged over
// neighbours to this width.
const crustFadeKm = 100

// crustShare returns, per sample, the smoothed share of samples whose crust
// type is class, in [0, 1], shared through the Env. It is the continuous
// replacement for reading AttrCrustType from the nearest sample: a layer that
// masks itself to a crust type fades across the coastline over about
// crustFadeKm instead of stepping at the nearest sample. The returned slice is
// read-only.
func crustShare(env *fengine.Env, class uint8) ([]float64, error) {
	key := fmt.Sprintf("layers.crust-share-%d", int(class))
	value, err := env.Context(key, func() (any, error) {
		world := env.World
		crust := world.Attribute(yaee.AttrCrustType)
		if crust == nil || crust.Type != yaee.Uint8 || crust.Components != 1 || len(crust.Uint8s) != world.NumSamples() {
			return nil, fmt.Errorf("needs the uint8 %s attribute", yaee.AttrCrustType)
		}
		field := make([]float64, world.NumSamples())
		for i, c := range crust.Uint8s {
			if c == class {
				field[i] = 1
			}
		}
		return smoothMask(env, field, smoothingPasses(crustFadeKm, env.MeanSpacingKm())), nil
	})
	if err != nil {
		return nil, err
	}
	share, _ := value.([]float64)
	return share, nil
}

// continentalContext returns the continental margin, shared by every layer
// through the Env.
func continentalContext(env *fengine.Env) (*continentContext, error) {
	value, err := env.Context("layers.continent", func() (any, error) {
		return newContinentContext(env, env.World.Config.Seed, pathContextParams{
			DenseKm: 10, SmoothKm: 100, NoiseAmplitude: 10, NoiseSize: 300,
		}, smoothingPasses(115, env.MeanSpacingKm()))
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
