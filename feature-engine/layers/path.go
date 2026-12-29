// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"
	"sort"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// pathContext is one kind of the world's paths, smoothed and re-detailed.
//
// PATH is a contour of the final sample mesh, so it inherits the sample
// spacing's grain. The mesh says where the path runs; the function decides
// its shape: the controls are sampled densely, low-passed in arc length, and
// displaced along the normal by red-spectrum noise. Queries use a kd-tree
// over the dense points, so the answer does not depend on the sample grid.
//
// The sign of a distance is taken from the world: positive where the nearest
// sample has elevation at or above sea level.
type pathContext struct {
	radius float64
	env    *fengine.Env
	points [][3]float64
	next   []int32   // per point: the following point of the same path, or -1
	normal []float64 // per point: boundary normal speed in km/My, when flags says so
	flags  []uint8   // per point: frame availability, as BoundaryKinematicSample

	// The segment index: a kd-tree over segment midpoints with the longest
	// half segment as the pruning bound, so nearest is exact at any spacing.
	segmentStart []int32 // per segment: its start point
	segmentMid   [][3]float64
	segmentTree  *pointTree
	maxHalf      float64
}

// pathContextParams are the tunables of newPathContext.
type pathContextParams struct {
	DenseKm        float64 // spacing of the dense polyline
	SmoothKm       float64 // half-window of the arc-length low-pass
	NoiseAmplitude float64 // km, displacement of the coarsest octave
	NoiseSize      float64 // km, wavelength of the coarsest octave
}

// withDefaults fills the zero fields and bounds the dense spacing by the
// world: the dense polyline is at most half a sample spacing, so a world
// generated at 10 km is still followed faithfully. The smoothing window stays
// as configured, in km, so it removes the same physical grain at any
// resolution.
func (p pathContextParams) withDefaults(env *fengine.Env) pathContextParams {
	if p.DenseKm <= 0 {
		p.DenseKm = 10
	}
	if p.NoiseSize <= 0 {
		p.NoiseSize = 300
	}
	if spacing := env.MeanSpacingKm(); spacing > 0 {
		p.DenseKm = min(p.DenseKm, spacing/2)
	}
	return p
}

// newPathContext builds the dense, smoothed, re-detailed form of every path
// of the given kind.
func newPathContext(env *fengine.Env, kind yaee.PathKind, seed uint64, p pathContextParams) (*pathContext, error) {
	world := env.World
	if p.DenseKm <= 0 {
		p.DenseKm = 10
	}
	if p.NoiseSize <= 0 {
		p.NoiseSize = 300
	}
	p = p.withDefaults(env)
	noise := newValueNoise(seed)
	c := &pathContext{radius: env.Radius(), env: env}
	// Boundary kinematics is per path and control; index it by path.
	kinematics := make(map[uint32][]yaee.BoundaryKinematicSample)
	for _, record := range world.BoundaryKinematics {
		kinematics[record.PathIndex] = record.Samples
	}
	for pathIndex, path := range world.Paths {
		if path.Kind != kind || len(path.Controls) < 2 {
			continue
		}
		dense, controls := samplePath(path, c.radius, p.DenseKm)
		if len(dense) < 2 {
			continue
		}
		c.addPolyline(dense, path.Closed, p, noise, controls, kinematics[uint32(pathIndex)])
	}
	c.prepareSegments()
	return c, nil
}

// addPolyline smooths and renoises one dense polyline and appends it to the
// context. controls and samples are optional: when both are given, each point
// carries the kinematics of the control that starts its interval.
func (c *pathContext) addPolyline(dense [][3]float64, closed bool, p pathContextParams, noise valueNoise,
	controls []int32, samples []yaee.BoundaryKinematicSample) {
	// Never smooth over more than a fifth of the path: on a short path a
	// window set by the sample spacing would collapse it to a point.
	halfWidth := min(int(math.Round(p.SmoothKm/p.DenseKm)), len(dense)/10)
	dense = smoothPolyline(dense, halfWidth, closed)
	dense = renoisePolyline(dense, noise, c.radius, p, closed)
	start := len(c.points)
	c.points = append(c.points, dense...)
	c.next = append(c.next, make([]int32, len(dense))...)
	c.normal = append(c.normal, make([]float64, len(dense))...)
	c.flags = append(c.flags, make([]uint8, len(dense))...)
	for i := range dense {
		c.next[start+i] = -1
		if i+1 < len(dense) {
			c.next[start+i] = int32(start + i + 1)
		} else if closed {
			c.next[start+i] = int32(start)
		}
		if controls != nil && int(controls[i]) < len(samples) {
			c.normal[start+i] = samples[controls[i]].NormalSpeed
			c.flags[start+i] = samples[controls[i]].Flags
		}
	}
}

// samplePath evaluates a path's Hermite spline at about spacingKm between
// points. The curve is the document's: H(t) for one interval, normalized. It
// also returns, for every point, the control index that starts its interval.
func samplePath(path yaee.Path, radius, spacingKm float64) ([][3]float64, []int32) {
	controls := path.Controls
	var points [][3]float64
	var controlOf []int32
	intervals := len(controls) - 1
	if path.Closed {
		intervals = len(controls)
	}
	for i := range intervals {
		p0, m0 := controls[i].Position, controls[i].Tangent
		p1, m1 := controls[(i+1)%len(controls)].Position, controls[(i+1)%len(controls)].Tangent
		steps := max(1, int(math.Ceil(radius*angleBetween(p0, p1)/spacingKm)))
		for s := range steps {
			t := float64(s) / float64(steps)
			points = append(points, hermitePoint(p0, m0, p1, m1, t))
			controlOf = append(controlOf, int32(i))
		}
	}
	if !path.Closed {
		points = append(points, controls[len(controls)-1].Position)
		controlOf = append(controlOf, int32(len(controls)-1))
	}
	return points, controlOf
}

// resampleLoop returns a closed polyline resampled at about spacingKm along
// great-circle arcs, so downstream smoothing windows and noise bands, which
// are in km, match the point spacing.
func resampleLoop(loop [][3]float64, radius, spacingKm float64) [][3]float64 {
	if len(loop) < 2 || !(spacingKm > 0) || !(radius > 0) {
		return loop
	}
	out := make([][3]float64, 0, len(loop))
	for i := range loop {
		a, b := loop[i], loop[(i+1)%len(loop)]
		angle := radius * math.Acos(min(1, max(-1, dotVec(a, b))))
		steps := max(1, int(math.Ceil(angle/spacingKm)))
		for step := range steps {
			out = append(out, arcPoint(a, b, float64(step)/float64(steps)))
		}
	}
	return out
}

// arcPoint interpolates between two unit vectors along their great circle.
func arcPoint(a, b [3]float64, t float64) [3]float64 {
	dot := min(1, max(-1, dotVec(a, b)))
	angle := math.Acos(dot)
	if angle < 1e-9 {
		return a
	}
	sin := math.Sin(angle)
	wa, wb := math.Sin((1-t)*angle)/sin, math.Sin(t*angle)/sin
	return normalizeVec([3]float64{
		wa*a[0] + wb*b[0],
		wa*a[1] + wb*b[1],
		wa*a[2] + wb*b[2],
	})
}

// hermitePoint is the spherical cubic Hermite H(t), normalized, from the
// datafile's PATH semantics.
func hermitePoint(p0, m0, p1, m1 [3]float64, t float64) [3]float64 {
	t2, t3 := t*t, t*t*t
	h00 := 2*t3 - 3*t2 + 1
	h10 := t3 - 2*t2 + t
	h01 := -2*t3 + 3*t2
	h11 := t3 - t2
	v := [3]float64{
		h00*p0[0] + h10*m0[0] + h01*p1[0] + h11*m1[0],
		h00*p0[1] + h10*m0[1] + h01*p1[1] + h11*m1[1],
		h00*p0[2] + h10*m0[2] + h01*p1[2] + h11*m1[2],
	}
	return normalizeVec(v)
}

// smoothPolyline averages points over a window of halfWidth points, three
// passes, which is a cheap approximation of a Gaussian on arc length. A
// closed path wraps; an open one shrinks its window at the ends so its
// endpoints stay put.
func smoothPolyline(points [][3]float64, halfWidth int, closed bool) [][3]float64 {
	if halfWidth < 1 || len(points) < 3 {
		return points
	}
	cur := append([][3]float64(nil), points...)
	n := len(points)
	for range 3 {
		next := make([][3]float64, n)
		for i := range n {
			var sum [3]float64
			count := 0
			lo, hi := i-halfWidth, i+halfWidth
			if closed {
				for k := lo; k <= hi; k++ {
					j := ((k % n) + n) % n
					sum[0] += cur[j][0]
					sum[1] += cur[j][1]
					sum[2] += cur[j][2]
					count++
				}
			} else {
				// Clamp the window and weight the edge copies once, so the
				// endpoint is its own average and does not drift.
				for k := lo; k <= hi; k++ {
					j := min(max(k, 0), n-1)
					sum[0] += cur[j][0]
					sum[1] += cur[j][1]
					sum[2] += cur[j][2]
					count++
				}
			}
			next[i] = normalizeVec([3]float64{sum[0] / float64(count), sum[1] / float64(count), sum[2] / float64(count)})
		}
		// Keep the endpoints exact for an open path.
		if !closed {
			next[0], next[n-1] = cur[0], cur[n-1]
		}
		cur = next
	}
	return cur
}

// renoisePolyline displaces each point along the curve's normal by a sum of
// noise octaves whose amplitude halves with each doubling of frequency.
func renoisePolyline(points [][3]float64, noise valueNoise, radius float64, p pathContextParams, closed bool) [][3]float64 {
	if p.NoiseAmplitude == 0 {
		return points
	}
	n := len(points)
	out := make([][3]float64, n)
	for i := range n {
		prev, next := i-1, i+1
		if closed {
			prev, next = (i-1+n)%n, (i+1)%n
		} else {
			prev, next = max(prev, 0), min(next, n-1)
		}
		tangent := normalizeVec([3]float64{
			points[next][0] - points[prev][0],
			points[next][1] - points[prev][1],
			points[next][2] - points[prev][2],
		})
		normal := normalizeVec(crossVec(points[i], tangent))
		offset := 0.0
		for octave := range maxOctaves {
			size := math.Ldexp(p.NoiseSize, -octave)
			if size < p.DenseKm {
				break
			}
			offset += math.Ldexp(p.NoiseAmplitude, -octave) *
				noise.at(points[i], radius, size, p.DenseKm)
		}
		// offset is in km; the points are unit vectors, so the displacement is
		// its angle, offset/radius.
		shift := offset / radius
		out[i] = normalizeVec([3]float64{
			points[i][0] + normal[0]*shift,
			points[i][1] + normal[1]*shift,
			points[i][2] + normal[2]*shift,
		})
	}
	return out
}

// prepareSegments builds the segment index. Call it once all polylines are
// added.
func (c *pathContext) prepareSegments() {
	c.segmentStart = c.segmentStart[:0]
	c.segmentMid = c.segmentMid[:0]
	c.maxHalf = 0
	for i := range c.points {
		next := c.next[i]
		if next < 0 {
			continue
		}
		a, b := c.points[i], c.points[next]
		mid := normalizeVec([3]float64{a[0] + b[0], a[1] + b[1], a[2] + b[2]})
		c.segmentStart = append(c.segmentStart, int32(i))
		c.segmentMid = append(c.segmentMid, mid)
		c.maxHalf = max(c.maxHalf, max(lengthVec(subVec(a, mid)), lengthVec(subVec(b, mid))))
	}
	if len(c.segmentMid) > 0 {
		c.segmentTree = newPointTree(c.segmentMid)
	}
}

// nearest returns the start point of the nearest segment and its distance in
// km. The search is exact: the kd-tree is over segment midpoints and the prune
// bound uses each segment's half length.
func (c *pathContext) nearest(p [3]float64) (int32, float64) {
	if c.segmentTree == nil {
		return -1, math.Inf(1)
	}
	best, index := math.Inf(1), int32(-1)
	c.searchSegment(0, p, &best, &index)
	if index < 0 {
		return -1, math.Inf(1)
	}
	return c.segmentStart[index], c.radius * 2 * math.Asin(min(1, best/2))
}

// searchSegment walks the segment kd-tree, nearest child first.
func (c *pathContext) searchSegment(node int32, p [3]float64, best *float64, index *int32) {
	n := &c.segmentTree.nodes[node]
	if boxChord(n.min, n.max, p)-c.maxHalf >= *best {
		return
	}
	if n.left < 0 {
		for k := n.lo; k < n.hi; k++ {
			i := int(c.segmentTree.order[k])
			start := int(c.segmentStart[i])
			if chord := distanceToSegment(p, c.points[start], c.points[c.next[start]]); chord < *best {
				*best, *index = chord, int32(i)
			}
		}
		return
	}
	left, right := n.left, n.right
	if boxChord(c.segmentTree.nodes[right].min, c.segmentTree.nodes[right].max, p) < boxChord(c.segmentTree.nodes[left].min, c.segmentTree.nodes[left].max, p) {
		left, right = right, left
	}
	c.searchSegment(left, p, best, index)
	c.searchSegment(right, p, best, index)
}

// tangent returns the unit direction of the path at a dense point.
func (c *pathContext) tangent(index int32) [3]float64 {
	if index < 0 {
		return [3]float64{}
	}
	if j := c.next[index]; j >= 0 {
		return normalizeVec([3]float64{
			c.points[j][0] - c.points[index][0],
			c.points[j][1] - c.points[index][1],
			c.points[j][2] - c.points[index][2],
		})
	}
	if index > 0 {
		return normalizeVec([3]float64{
			c.points[index][0] - c.points[index-1][0],
			c.points[index][1] - c.points[index-1][1],
			c.points[index][2] - c.points[index-1][2],
		})
	}
	return [3]float64{}
}

// motion returns the boundary's normal speed at a dense point in km/My and
// whether the normal frame is available. Negative is convergence.
func (c *pathContext) motion(index int32) (float64, bool) {
	if index < 0 || index >= int32(len(c.flags)) || c.flags[index]&yaee.BoundaryKinematicsNormalAvailable == 0 {
		return 0, false
	}
	return c.normal[index], true
}

// distance returns the distance in km to the path, positive on land and
// negative at sea. It is +Inf when the world has no path of the kind.
func (c *pathContext) distance(p [3]float64) float64 {
	index, km := c.nearest(p)
	if index < 0 {
		return math.Inf(1)
	}
	sign := 1.0
	if elevation := c.env.World.Attribute(yaee.AttrElevation); elevation != nil && elevation.Type == yaee.Float64 {
		if at := c.env.NearestSample(p); at >= 0 && at < len(elevation.Float64s) && elevation.Float64s[at] < 0 {
			sign = -1
		}
	}
	return sign * km
}

// shorelineContext returns the smoothed, re-detailed shoreline, shared by
// every layer through the Env.
func shorelineContext(env *fengine.Env) (*pathContext, error) {
	value, err := env.Context("layers.shoreline", func() (any, error) {
		return newPathContext(env, yaee.PathShoreline, env.World.Config.Seed, pathContextParams{
			DenseKm: 10, SmoothKm: 100, NoiseAmplitude: 10, NoiseSize: 300,
		})
	})
	if err != nil {
		return nil, err
	}
	context, _ := value.(*pathContext)
	return context, nil
}

// distanceToSegment returns the chord distance from p to the segment a-b.
func distanceToSegment(p, a, b [3]float64) float64 {
	ab := [3]float64{b[0] - a[0], b[1] - a[1], b[2] - a[2]}
	ap := [3]float64{p[0] - a[0], p[1] - a[1], p[2] - a[2]}
	denom := dotVec(ab, ab)
	t := 0.0
	if denom > 0 {
		t = min(1, max(0, dotVec(ap, ab)/denom))
	}
	q := [3]float64{a[0] + t*ab[0], a[1] + t*ab[1], a[2] + t*ab[2]}
	d := [3]float64{p[0] - q[0], p[1] - q[1], p[2] - q[2]}
	return lengthVec(d)
}

// pointTree is a kd-tree over unit vectors for nearest-point queries.
type pointTree struct {
	points [][3]float64
	order  []int32
	nodes  []treeNode
}

// treeLeafSize is the most points a leaf holds.
const treeLeafSize = 16

type treeNode struct {
	lo, hi      int32
	axis        uint8
	left, right int32
	min, max    [3]float64
}

func newPointTree(points [][3]float64) *pointTree {
	t := &pointTree{points: points, order: make([]int32, len(points))}
	for i := range t.order {
		t.order[i] = int32(i)
	}
	t.nodes = append(t.nodes, treeNode{})
	t.build(0, 0, int32(len(points)))
	return t
}

// build fills node from the points order[lo:hi].
func (t *pointTree) build(node, lo, hi int32) {
	n := &t.nodes[node]
	n.lo, n.hi = lo, hi
	n.min, n.max = t.points[t.order[lo]], t.points[t.order[lo]]
	for k := lo; k < hi; k++ {
		p := t.points[t.order[k]]
		for c := range 3 {
			n.min[c] = min(n.min[c], p[c])
			n.max[c] = max(n.max[c], p[c])
		}
	}
	if hi-lo <= treeLeafSize {
		n.left, n.right = -1, -1
		return
	}
	axis := 0
	for c := 1; c < 3; c++ {
		if n.max[c]-n.min[c] > n.max[axis]-n.min[axis] {
			axis = c
		}
	}
	n.axis = uint8(axis)
	mid := (lo + hi) / 2
	base := int(lo)
	sort.Slice(t.order[lo:hi], func(a, b int) bool {
		return t.points[t.order[base+a]][axis] < t.points[t.order[base+b]][axis]
	})
	left := int32(len(t.nodes))
	t.nodes = append(t.nodes, treeNode{}, treeNode{})
	n = &t.nodes[node]
	n.left, n.right = left, left+1
	t.build(left, lo, mid)
	t.build(left+1, mid, hi)
}

// nearest returns the index of the point nearest p and the chord distance.
func (t *pointTree) nearest(p [3]float64) (int32, float64) {
	best, index := math.Inf(1), int32(-1)
	t.search(0, p, &best, &index)
	return index, best
}

// nearestK returns the indices of up to k points nearest p, nearest first.
func (t *pointTree) nearestK(p [3]float64, k int) []int32 {
	if k <= 0 || len(t.points) == 0 {
		return nil
	}
	best := make([]treeNear, 0, k)
	t.searchK(0, p, k, &best)
	out := make([]int32, len(best))
	for i, e := range best {
		out[i] = e.index
	}
	return out
}

// treeNear is one candidate of a k-nearest search.
type treeNear struct {
	chord float64
	index int32
}

// searchK walks the tree keeping the k best candidates sorted by distance.
func (t *pointTree) searchK(node int32, p [3]float64, k int, best *[]treeNear) {
	n := &t.nodes[node]
	if len(*best) == k && boxChord(n.min, n.max, p) >= (*best)[k-1].chord {
		return
	}
	if n.left < 0 {
		for j := n.lo; j < n.hi; j++ {
			i := t.order[j]
			d := [3]float64{t.points[i][0] - p[0], t.points[i][1] - p[1], t.points[i][2] - p[2]}
			chord := lengthVec(d)
			if len(*best) == k && chord >= (*best)[k-1].chord {
				continue
			}
			at := len(*best)
			for at > 0 && (*best)[at-1].chord > chord {
				at--
			}
			*best = append(*best, treeNear{})
			copy((*best)[at+1:], (*best)[at:])
			(*best)[at] = treeNear{chord: chord, index: i}
			if len(*best) > k {
				*best = (*best)[:k]
			}
		}
		return
	}
	// Descend the nearer child first, as search does.
	left, right := n.left, n.right
	if boxChord(t.nodes[right].min, t.nodes[right].max, p) < boxChord(t.nodes[left].min, t.nodes[left].max, p) {
		left, right = right, left
	}
	t.searchK(left, p, k, best)
	t.searchK(right, p, k, best)
}

func (t *pointTree) search(node int32, p [3]float64, best *float64, index *int32) {
	n := &t.nodes[node]
	if boxChord(n.min, n.max, p) >= *best {
		return
	}
	if n.left < 0 {
		for k := n.lo; k < n.hi; k++ {
			i := t.order[k]
			d := [3]float64{t.points[i][0] - p[0], t.points[i][1] - p[1], t.points[i][2] - p[2]}
			if chord := lengthVec(d); chord < *best {
				*best, *index = chord, i
			}
		}
		return
	}
	// Descend the nearer child first so the bound tightens before the other
	// is visited. Ties keep the left child first, so the result is
	// deterministic.
	left, right := n.left, n.right
	if boxChord(t.nodes[right].min, t.nodes[right].max, p) < boxChord(t.nodes[left].min, t.nodes[left].max, p) {
		left, right = right, left
	}
	t.search(left, p, best, index)
	t.search(right, p, best, index)
}

// within appends the indices of every point whose chord distance to p is
// less than radius. Traversal order is the tree's, so the result is
// deterministic.
func (t *pointTree) within(p [3]float64, radius float64, out []int32) []int32 {
	if !(radius > 0) || len(t.points) == 0 {
		return out
	}
	return t.searchWithin(0, p, radius, out)
}

// searchWithin walks the tree, pruning nodes whose box is at least radius
// from p.
func (t *pointTree) searchWithin(node int32, p [3]float64, radius float64, out []int32) []int32 {
	n := &t.nodes[node]
	if boxChord(n.min, n.max, p) >= radius {
		return out
	}
	if n.left < 0 {
		for k := n.lo; k < n.hi; k++ {
			i := t.order[k]
			d := [3]float64{t.points[i][0] - p[0], t.points[i][1] - p[1], t.points[i][2] - p[2]}
			if lengthVec(d) < radius {
				out = append(out, i)
			}
		}
		return out
	}
	out = t.searchWithin(n.left, p, radius, out)
	return t.searchWithin(n.right, p, radius, out)
}

// boxChord returns the chord distance from p to the axis-aligned box.
func boxChord(min, max, p [3]float64) float64 {
	var d [3]float64
	for c := range 3 {
		if p[c] < min[c] {
			d[c] = min[c] - p[c]
		} else if p[c] > max[c] {
			d[c] = p[c] - max[c]
		}
	}
	return lengthVec(d)
}
