// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"
	"sort"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// NormalFault and ReverseFault draw segmented fault scarps along plate
// boundaries: normal faults where the plates move apart and reverse faults
// where they converge. Each fault is a narrow step across its trace, broken
// along strike into overlapping segments that are offset from the boundary in
// en-echelon fashion, not a symmetric ridge.
//
// They are stylized scarp fields from kinematic cues, not a fault map: YAEE
// records no fault trace, dip, slip, or throw, so the traces, their
// segmentation, and their polarity are invented from the plate boundary and
// the relative motion across it. A boundary edge is read as extending when its
// normal speed is positive and shortening when it is negative (records.go
// classifies every edge once); the tangential speed only weakens the result
// where the motion is mostly lateral, since transform_fabric covers that case.
// The throw tapers to zero at each segment's tips, so neighbouring segments
// overlap like relay ramps, and each segment steps to one side of the boundary
// by a seeded offset.
//
// Distances are great-circle distances to the fault segments, from a kd-tree
// over them; nothing walks the sample mesh at query time.
//
// Parameters: amplitude_km (0.8), segment_length_km (150), overlap (0.3),
// offset_km (20), scarp_width_km (25), max_distance_km (150), speed_km_per_my
// (100), roughness (0.3), feature_size_km (80).
const (
	NormalFault  = "normal_fault"
	ReverseFault = "reverse_fault"
)

func init() {
	fengine.Register(NormalFault, newNormalFault)
	fengine.Describe(NormalFault, fengine.FeatureInfo{
		Group:   fengine.GroupBoundaries,
		Summary: "Steps the surface along divergent plate boundaries: a short fault face drops toward the boundary and a longer flexure rises away from it, broken into overlapping, laterally offset segments. It is a stylized scarp from YAEE's boundary kinematics, not a mapped fault.",
		LookFor: "An asymmetric step straddling divergent boundaries, steep on the side toward the boundary and gentle away from it, with the raised side on the outside. Segments should overlap and step sideways rather than forming one continuous wall, and the layer should be strongest where plates separate fastest and absent where they converge.",
		Term:    "Normal fault",
		Link:    "https://en.wikipedia.org/wiki/Normal_fault",
		Params:  faultParamSpecs(),
	})
	fengine.Register(ReverseFault, newReverseFault)
	fengine.Describe(ReverseFault, fengine.FeatureInfo{
		Group:   fengine.GroupBoundaries,
		Summary: "Steps the surface along convergent plate boundaries: the block toward the boundary is thrust up over a shorter face and the ground beyond it flexes down, broken into overlapping, laterally offset segments. It is a stylized scarp from YAEE's boundary kinematics, not a mapped fault.",
		LookFor: "An asymmetric step straddling convergent boundaries, with the raised side toward the boundary and a gentler down-flexure beyond it. Segments should overlap and step sideways, and the layer should be strongest where plates converge fastest, weaker on oblique boundaries, and absent where they diverge.",
		Term:    "Thrust fault",
		Link:    "https://en.wikipedia.org/wiki/Thrust_fault",
		Params:  faultParamSpecs(),
	})
}

// faultParamSpecs returns the tunables the two fault layers share.
func faultParamSpecs() []fengine.ParamSpec {
	return []fengine.ParamSpec{
		{Name: "amplitude_km", Default: 0.8, Min: 0, Max: 5, Doc: "km; full step height of one fault segment"},
		{Name: "segment_length_km", Default: 150, Min: 20, Max: 1000, Doc: "km; length of one fault segment along strike"},
		{Name: "overlap", Default: 0.3, Min: 0, Max: 0.9, Doc: "share; part of a segment's length that the next one overlaps"},
		{Name: "offset_km", Default: 20, Min: 0, Max: 200, Doc: "km; lateral en-echelon offset of a segment from the boundary"},
		{Name: "scarp_width_km", Default: 25, Min: 5, Max: 200, Doc: "km; half-width of the step's transition across the trace"},
		{Name: "max_distance_km", Default: 150, Min: 20, Max: 2000, Doc: "km; distance from a trace beyond which the layer is zero"},
		{Name: "speed_km_per_my", Default: 100, Min: 1, Max: 500, Doc: "km/My; boundary normal speed at which a segment is at full throw"},
		{Name: "roughness", Default: 0.3, Min: 0, Max: 1, Doc: "share of the throw the noise may add or remove"},
		{Name: "feature_size_km", Default: 80, Min: 20, Max: 1000, Doc: "km; approximate size of the noise features"},
	}
}

// faultScarp draws the segmented traces of one fault sense.
type faultScarp struct {
	extent
	traces      *traceSet
	name        string
	divergent   bool // normal faults need extension, reverse faults shortening
	amplitude   float64
	scarpWidth  float64
	maxDistance float64
	roughness   float64
	featureSize float64
	noise       valueNoise
}

// newNormalFault builds the normal-fault scarp layer.
func newNormalFault(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	return newFaultScarp(env, seed, params, NormalFault, true)
}

// newReverseFault builds the reverse-fault scarp layer.
func newReverseFault(env *fengine.Env, seed uint64, params fengine.Params) (fengine.Feature, error) {
	return newFaultScarp(env, seed, params, ReverseFault, false)
}

// newFaultScarp builds one sense of fault scarp from the segmented boundary
// chains.
func newFaultScarp(env *fengine.Env, seed uint64, params fengine.Params, name string, divergent bool) (fengine.Feature, error) {
	world := env.World
	plate := world.Attribute(yaee.AttrPlate)
	if plate == nil || plate.Type != yaee.Int32 || plate.Components != 1 {
		return nil, fmt.Errorf("needs the %s int32 attribute", yaee.AttrPlate)
	}
	if len(world.PlateMotions) == 0 {
		return nil, fmt.Errorf("needs the final plate motions")
	}
	segmentLength := param(params, "segment_length_km", 150)
	scarpWidth := param(params, "scarp_width_km", 25)
	maxDistance := param(params, "max_distance_km", 150)
	if !(segmentLength > 0) || !(scarpWidth > 0) || !(maxDistance > 0) {
		return nil, fmt.Errorf("segment_length_km, scarp_width_km, and max_distance_km must be greater than 0")
	}
	overlap := min(0.9, max(0, param(params, "overlap", 0.3)))
	offset := max(0, param(params, "offset_km", 20))
	speed := param(params, "speed_km_per_my", 100)
	featureSize := param(params, "feature_size_km", 80)
	chains, err := faultChainContext(env)
	if err != nil {
		return nil, err
	}
	layer := &faultScarp{
		name:        name,
		divergent:   divergent,
		amplitude:   param(params, "amplitude_km", 0.8),
		scarpWidth:  scarpWidth,
		maxDistance: maxDistance,
		roughness:   param(params, "roughness", 0.3),
		featureSize: featureSize,
		noise:       newValueNoise(seed),
	}
	radius := world.Config.Radius
	step := segmentLength * (1 - overlap)
	if !(step > 0) {
		step = segmentLength
	}
	var segments []traceSegment
	for c, chain := range chains {
		length := chain.length()
		for k := 0; float64(k)*step < length; k++ {
			start := float64(k) * step
			end := min(start+segmentLength, length)
			// A final sliver would be a needle with the full segment weight
			// over a tiny length: its peak is not covered by the previous
			// segment's taper. Drop a trailing piece shorter than a quarter of
			// a segment so the fault ends with a normal taper.
			if k > 0 && end-start < 0.25*segmentLength {
				continue
			}
			p0, _ := chain.at(start)
			p1, _ := chain.at(end)
			pm, im := chain.at(0.5 * (start + end))
			tangent := chain.tangentAt(im)
			if !(lengthVec(tangent) > 0) {
				continue
			}
			// The relative motion across the boundary at this segment
			// decides the sense and the strength.
			normalSpeed, tangentialSpeed := chain.normal[im], chain.tangent[im]
			if divergent && !(normalSpeed > 0) {
				continue
			}
			if !divergent && !(normalSpeed < 0) {
				continue
			}
			weight := 1.0
			if speed > 0 {
				weight = min(1, math.Abs(normalSpeed)/speed)
			}
			// A mostly lateral boundary is transform_fabric's, not a
			// dip-slip fault's.
			weight *= math.Abs(normalSpeed) / max(1e-12, math.Abs(normalSpeed)+math.Abs(tangentialSpeed))
			if !(weight > 0) {
				continue
			}
			// En-echelon: each segment steps to one side of the boundary,
			// the side varying along strike.
			h := hash01(seed, int64(c), int64(k), 0)
			side := 1.0
			if h < 0.5 {
				side = -1
			}
			shift := offset * side * (0.5 + 0.5*hash01(seed, int64(c), int64(k), 1))
			left := normalizeVec(crossVec(pm, tangent))
			a := normalizeVec([3]float64{p0[0] + left[0]*shift/radius, p0[1] + left[1]*shift/radius, p0[2] + left[2]*shift/radius})
			b := normalizeVec([3]float64{p1[0] + left[0]*shift/radius, p1[1] + left[1]*shift/radius, p1[2] + left[2]*shift/radius})
			plane := crossVec(a, b)
			if !(lengthVec(plane) > 1e-12) {
				continue
			}
			// A normal fault's hanging wall is the side toward the rift
			// axis, so it drops; a reverse fault's hanging wall rises
			// toward the suture. The offset side stands in for the dip
			// direction YAEE does not record.
			up := side
			if !divergent {
				up = -side
			}
			segments = append(segments, traceSegment{
				a: a, b: b,
				mid:         normalizeVec([3]float64{a[0] + b[0], a[1] + b[1], a[2] + b[2]}),
				plane:       normalizeVec(plane),
				up:          up,
				weight:      weight,
				normalSpeed: normalSpeed,
			})
		}
	}
	layer.traces = newTraceSet(segments)
	// A segment is a chord, so a point within maxDistance of its body is at
	// most maxDistance plus half a chord from its midpoint.
	halfAngle := 2 * math.Asin(min(1, layer.traces.maxHalf/2))
	mids := make([][3]float64, len(segments))
	for i, s := range segments {
		mids[i] = s.mid
	}
	layer.extent = extent{
		scaleKm: min(2*scarpWidth, 2*featureSize),
		bounds:  capOfCentres(mids, min(math.Pi, maxDistance/radius)+halfAngle, marginRadians(world)),
	}
	return layer, nil
}

// Name returns the registered type name.
func (f *faultScarp) Name() string { return f.name }

// Eval sums the scarps of the nearby segments and roughens their throw. It is
// a surface feature and ignores p.Depth.
func (f *faultScarp) Eval(p fengine.Query, env *fengine.Env) fengine.Modifier {
	if f.traces == nil || len(f.traces.segments) == 0 {
		return fengine.Modifier{}
	}
	radius := env.Radius()
	cutoff := 2 * math.Sin(min(math.Pi, f.maxDistance/radius)/2)
	near := f.traces.near(p.P, cutoff)
	if len(near) == 0 {
		return fengine.Modifier{}
	}
	// The hanging wall is the downthrown side of a normal fault and the
	// uplifted side of a reverse fault; its face is the short one.
	hangingUp := !f.divergent
	var dz, influence float64
	for _, k := range near {
		s := &f.traces.segments[k]
		t, chord := segmentProjection(p.P, s.a, s.b)
		taper := 1 - (2*t-1)*(2*t-1)
		taper *= taper
		dKm := radius * 2 * math.Asin(min(1, chord/2))
		if !(taper > 0) || !(dKm < f.maxDistance) {
			continue
		}
		fade := 1 - (dKm/f.maxDistance)*(dKm/f.maxDistance)
		fade *= fade
		cross := radius * math.Asin(min(1, max(-1, dotVec(p.P, s.plane))))
		dz += 0.5 * f.amplitude * s.weight * taper * fade * scarpStep(cross*s.up, f.scarpWidth, hangingUp)
		influence = max(influence, s.weight*taper*fade)
	}
	if !(influence > negligible) {
		return fengine.Modifier{}
	}
	dz *= 1 + f.roughness*f.noise.at(p.P, radius, f.featureSize, p.SpacingKm)
	return fengine.Modifier{DZ: min(f.amplitude, max(-f.amplitude, dz)), Influence: min(1, influence)}
}

// scarpStep returns the step across a fault trace at signed distance dKm,
// positive on the uplifted side: -1 far on the downthrown side, +1 far on the
// uplifted side, 0 exactly at the trace. The transition is shorter on the
// hanging-wall side, whose face moves, than on the flexing footwall side.
func scarpStep(dKm, widthKm float64, hangingUp bool) float64 {
	short, long := 0.7*widthKm, 1.3*widthKm
	up, down := long, short
	if hangingUp {
		up, down = short, long
	}
	if dKm >= 0 {
		return smoothstep(0, up, dKm)
	}
	return -smoothstep(0, down, -dKm)
}

// segmentProjection returns the position of p along a-b clamped to [0, 1] and
// the chord distance from p to the segment.
func segmentProjection(p, a, b [3]float64) (t, chord float64) {
	ab := subVec(b, a)
	ap := subVec(p, a)
	denom := dotVec(ab, ab)
	if denom > 0 {
		t = min(1, max(0, dotVec(ap, ab)/denom))
	}
	q := [3]float64{a[0] + t*ab[0], a[1] + t*ab[1], a[2] + t*ab[2]}
	return t, lengthVec(subVec(p, q))
}

// traceSegment is one straight fault trace: a short great-circle arc, the
// plane it lies in, the side it raises, and its strength.
type traceSegment struct {
	a, b        [3]float64
	mid         [3]float64
	plane       [3]float64 // unit normal of the great circle through a and b
	up          float64    // +1 when the left of a→b is the uplifted side
	weight      float64    // 0..1, from the boundary's normal speed and obliquity
	normalSpeed float64    // km/My, the boundary's normal speed at the segment
}

// traceSet is a set of fault traces with a kd-tree over their midpoints for
// distance-limited queries.
type traceSet struct {
	segments []traceSegment
	tree     *pointTree
	maxHalf  float64
}

// newTraceSet indexes the segments.
func newTraceSet(segments []traceSegment) *traceSet {
	t := &traceSet{segments: segments}
	mids := make([][3]float64, len(segments))
	for i, s := range segments {
		mids[i] = s.mid
		t.maxHalf = max(t.maxHalf, max(lengthVec(subVec(s.a, s.mid)), lengthVec(subVec(s.b, s.mid))))
	}
	if len(mids) > 0 {
		t.tree = newPointTree(mids)
	}
	return t
}

// near returns the indices of the segments within cutoff chord distance of p.
func (t *traceSet) near(p [3]float64, cutoff float64) []int32 {
	if t.tree == nil {
		return nil
	}
	var out []int32
	t.search(0, p, cutoff, &out)
	return out
}

// search walks the tree, pruning by the chord distance to the node's box less
// the longest half segment, which lower-bounds the distance to any segment
// whose midpoint is in the box.
func (t *traceSet) search(node int32, p [3]float64, cutoff float64, out *[]int32) {
	n := &t.tree.nodes[node]
	if boxChord(n.min, n.max, p)-t.maxHalf >= cutoff {
		return
	}
	if n.left < 0 {
		for k := n.lo; k < n.hi; k++ {
			i := t.tree.order[k]
			if distanceToSegment(p, t.segments[i].a, t.segments[i].b) < cutoff {
				*out = append(*out, i)
			}
		}
		return
	}
	t.search(n.left, p, cutoff, out)
	t.search(n.right, p, cutoff, out)
}

// faultChain is one ordered run of plate-boundary edges, resampled: points
// along it, their cumulative arc length, and the relative motion across the
// boundary there.
type faultChain struct {
	points  [][3]float64
	arc     []float64 // km, cumulative from points[0]
	normal  []float64 // km/My, normal speed at each point
	tangent []float64 // km/My, tangential speed at each point
}

// length returns the chain's arc length in km.
func (c *faultChain) length() float64 {
	if len(c.arc) == 0 {
		return 0
	}
	return c.arc[len(c.arc)-1]
}

// at returns the point at arc length s and the index of the dense point at or
// before it.
func (c *faultChain) at(s float64) ([3]float64, int) {
	if len(c.points) == 0 {
		return [3]float64{}, -1
	}
	s = min(max(s, 0), c.length())
	i := sort.SearchFloat64s(c.arc, s)
	if i <= 0 {
		return c.points[0], 0
	}
	if i >= len(c.arc) {
		return c.points[len(c.points)-1], len(c.points) - 1
	}
	span := c.arc[i] - c.arc[i-1]
	u := 0.0
	if span > 0 {
		u = (s - c.arc[i-1]) / span
	}
	return normalizeVec([3]float64{
		c.points[i-1][0] + u*(c.points[i][0]-c.points[i-1][0]),
		c.points[i-1][1] + u*(c.points[i][1]-c.points[i-1][1]),
		c.points[i-1][2] + u*(c.points[i][2]-c.points[i-1][2]),
	}), i - 1
}

// tangentAt returns the unit tangent of the chain at dense point i.
func (c *faultChain) tangentAt(i int) [3]float64 {
	if len(c.points) < 2 {
		return [3]float64{}
	}
	lo, hi := max(0, i-1), min(len(c.points)-1, i+1)
	return normalizeVec(subVec(c.points[hi], c.points[lo]))
}

// faultTraceStepKm is the spacing of the resampled boundary chains.
const faultTraceStepKm = 20

// faultChainContext returns the plate-boundary runs as ordered, resampled
// chains, shared through the Env. It is empty when the world has no boundary.
func faultChainContext(env *fengine.Env) ([]faultChain, error) {
	value, err := env.Context("layers.fault-chains", func() (any, error) {
		return newFaultChains(env)
	})
	if err != nil {
		return nil, err
	}
	chains, _ := value.([]faultChain)
	return chains, nil
}

// newFaultChains chains the cross-plate edges and resamples each run.
func newFaultChains(env *fengine.Env) ([]faultChain, error) {
	boundaries, err := plateBoundaryContext(env)
	if err != nil {
		return nil, err
	}
	if boundaries == nil {
		return nil, nil
	}
	radius := env.Radius()
	var chains []faultChain
	for _, raw := range boundaryChains(boundaries) {
		points := resampleChain(raw, radius, faultTraceStepKm)
		if len(points) < 2 {
			continue
		}
		chain := faultChain{
			points:  points,
			arc:     make([]float64, len(points)),
			normal:  make([]float64, len(points)),
			tangent: make([]float64, len(points)),
		}
		for i := 1; i < len(points); i++ {
			chain.arc[i] = chain.arc[i-1] + radius*angleBetween(points[i-1], points[i])
		}
		for i, p := range points {
			index, _ := boundaries.nearest(p, radius, nil)
			if index < 0 {
				continue
			}
			s := boundaries.segments[index]
			chain.normal[i], chain.tangent[i] = s.normalSpeed, s.tangentialSpeed
		}
		chains = append(chains, chain)
	}
	return chains, nil
}

// boundaryChains returns the cross-plate edges as ordered polylines. Each
// chain is a run of edges that share sample endpoints; where three or more
// edges meet, the lowest edge number continues and the others start their own
// chain, so the split is deterministic.
func boundaryChains(b *plateBoundaries) [][][3]float64 {
	incidence := make(map[int32][]int32, 2*len(b.segments))
	for k, s := range b.segments {
		incidence[s.i] = append(incidence[s.i], int32(k))
		incidence[s.j] = append(incidence[s.j], int32(k))
	}
	visited := make([]bool, len(b.segments))
	// walk follows unvisited edges from vertex, away from edge from, and
	// returns the far endpoints in order.
	walk := func(from, vertex int32) [][3]float64 {
		var out [][3]float64
		cur, prev := vertex, from
		for {
			next := int32(-1)
			for _, e := range incidence[cur] {
				if e != prev && !visited[e] {
					next = e
					break
				}
			}
			if next < 0 {
				return out
			}
			visited[next] = true
			s := b.segments[next]
			if s.i == cur {
				out = append(out, s.b)
				cur = s.j
			} else {
				out = append(out, s.a)
				cur = s.i
			}
			prev = next
		}
	}
	var chains [][][3]float64
	for k := range b.segments {
		if visited[k] {
			continue
		}
		visited[k] = true
		s := b.segments[k]
		forward := walk(int32(k), s.j)
		backward := walk(int32(k), s.i)
		points := make([][3]float64, 0, len(forward)+len(backward)+2)
		for i := len(backward) - 1; i >= 0; i-- {
			points = append(points, backward[i])
		}
		points = append(points, s.a, s.b)
		points = append(points, forward...)
		// A loop returns to its start: drop the repeated endpoint.
		if len(points) > 2 && angleBetween(points[0], points[len(points)-1]) < 1e-9 {
			points = points[:len(points)-1]
		}
		chains = append(chains, points)
	}
	return chains
}

// resampleChain returns the polyline at about stepKm spacing, keeping its
// endpoints exactly. Interpolation is a normalized chord, which is accurate
// at the dense spacing it is used at.
func resampleChain(points [][3]float64, radius, stepKm float64) [][3]float64 {
	if len(points) < 2 || !(stepKm > 0) {
		return points
	}
	out := [][3]float64{points[0]}
	target, total := stepKm, 0.0
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		seg := radius * angleBetween(a, b)
		for seg > 0 && total+seg >= target {
			u := (target - total) / seg
			out = append(out, normalizeVec([3]float64{
				a[0] + u*(b[0]-a[0]),
				a[1] + u*(b[1]-a[1]),
				a[2] + u*(b[2]-a[2]),
			}))
			target += stepKm
		}
		total += seg
	}
	last := points[len(points)-1]
	if dotVec(out[len(out)-1], last) < 1-1e-12 {
		out = append(out, last)
	}
	return out
}
