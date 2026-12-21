// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package world

import (
	"cmp"
	"context"
	"math"
	"slices"
	"sort"
)

// derivePaths extracts final plate interfaces and the zero-elevation
// contour from the fixed triangulation. This is a mesh-contour
// representation, not the paper's §6 tracking of moving boundary
// triangles: paths describe only the final sample labels and elevation.
func derivePaths(ctx context.Context, positions [][3]float64, triangles [][3]int32, plate []int32, elevation []float64) ([]PathJunction, []Path, error) {
	junctions, paths, _, err := DerivePathsWithNormals(ctx, positions, triangles, plate, elevation)
	return junctions, paths, err
}

// DerivePathsWithNormals also returns one A-to-B mesh-side direction for
// each control of each path. The path geometry is still the final-mesh
// contour described by §6; these side directions are derived from final
// plate labels, not from elevation or from event-time boundary tracking.
func DerivePathsWithNormals(ctx context.Context, positions [][3]float64, triangles [][3]int32, plate []int32, elevation []float64) ([]PathJunction, []Path, [][][3]float64, error) {
	nets := make(map[networkKey]*pathGraph)
	graph := func(key networkKey) *pathGraph {
		g := nets[key]
		if g == nil {
			g = &pathGraph{nodes: make(map[nodeKey][3]float64), adjacent: make(map[nodeKey]map[nodeKey]struct{})}
			nets[key] = g
		}
		return g
	}

	for triIndex, tri := range triangles {
		if triIndex&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, nil, nil, err
			}
		}
		ids := [3]int{int(tri[0]), int(tri[1]), int(tri[2])}
		labels := [3]int32{plate[ids[0]], plate[ids[1]], plate[ids[2]]}
		var unique []int32
		for _, label := range labels {
			if !slices.Contains(unique, label) {
				unique = append(unique, label)
			}
		}
		slices.Sort(unique)
		switch len(unique) {
		case 2:
			var crossings []nodeKey
			for edge := range 3 {
				next := (edge + 1) % 3
				if labels[edge] != labels[next] {
					key, p := edgeNode(ids[edge], ids[next], positions)
					a, b := ids[edge], ids[next]
					if labels[edge] == unique[1] {
						a, b = b, a
					}
					graph(networkKey{kind: PathPlateBoundary, a: unique[0], b: unique[1]}).addBoundaryNode(key, p, positions[a], positions[b])
					crossings = append(crossings, key)
				}
			}
			if len(crossings) == 2 {
				graph(networkKey{kind: PathPlateBoundary, a: unique[0], b: unique[1]}).addEdge(crossings[0], crossings[1])
			}
		case 3:
			center := nodeKey{kind: nodeTriangle, a: int32(triIndex)}
			centerPosition := normalize(add(add(positions[ids[0]], positions[ids[1]]), positions[ids[2]]))
			for edge := range 3 {
				next := (edge + 1) % 3
				a, b := labels[edge], labels[next]
				if a > b {
					a, b = b, a
				}
				key, p := edgeNode(ids[edge], ids[next], positions)
				g := graph(networkKey{kind: PathPlateBoundary, a: a, b: b})
				from, to := ids[edge], ids[next]
				if labels[edge] == b {
					from, to = to, from
				}
				g.addBoundaryNode(key, p, positions[from], positions[to])
				sampleA, sampleB := -1, -1
				for corner, label := range labels {
					if label == a {
						sampleA = ids[corner]
					} else if label == b {
						sampleB = ids[corner]
					}
				}
				g.addBoundaryNode(center, centerPosition, positions[sampleA], positions[sampleB])
				g.addEdge(key, center)
			}
		}

		// Treat exact zero as the non-negative side. A crossing at a
		// zero-valued endpoint is keyed by that mesh vertex, so adjacent
		// triangles join at the same topological point.
		coast := networkKey{kind: PathShoreline, a: -1, b: -1}
		var crossings []nodeKey
		for edge := range 3 {
			next := (edge + 1) % 3
			va, vb := elevation[ids[edge]], elevation[ids[next]]
			if (va < 0) == (vb < 0) {
				continue
			}
			key, p := contourEdgeNode(ids[edge], ids[next], va, vb, positions)
			graph(coast).addNode(key, p)
			crossings = append(crossings, key)
		}
		if len(crossings) == 2 {
			graph(coast).addEdge(crossings[0], crossings[1])
		}
	}

	keys := make([]networkKey, 0, len(nets))
	for key := range nets {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return compareNetwork(keys[i], keys[j]) < 0 })

	// Junction identity is shared by all three plate-pair paths at a
	// triple junction, but never shared between plate and shoreline paths.
	junctionSet := make(map[junctionKey][3]float64)
	for _, key := range keys {
		g := nets[key]
		for node, adjacent := range g.adjacent {
			if len(adjacent) > 0 && len(adjacent) != 2 {
				junctionSet[junctionKey{kind: key.kind, node: node}] = g.nodes[node]
			}
		}
	}
	junctionKeys := make([]junctionKey, 0, len(junctionSet))
	for key := range junctionSet {
		junctionKeys = append(junctionKeys, key)
	}
	sort.Slice(junctionKeys, func(i, j int) bool { return compareJunction(junctionKeys[i], junctionKeys[j]) < 0 })
	junctionIDs := make(map[junctionKey]int32, len(junctionKeys))
	junctions := make([]PathJunction, len(junctionKeys))
	for i, key := range junctionKeys {
		junctionIDs[key] = int32(i)
		junctions[i] = PathJunction{Position: junctionSet[key]}
	}

	var paths []Path
	var pathNormals [][][3]float64
	for _, key := range keys {
		g := nets[key]
		nodes := make([]nodeKey, 0, len(g.adjacent))
		for node, adjacent := range g.adjacent {
			if len(adjacent) > 0 {
				nodes = append(nodes, node)
			}
		}
		sort.Slice(nodes, func(i, j int) bool { return compareNode(nodes[i], nodes[j]) < 0 })
		for _, node := range nodes {
			if len(g.adjacent[node]) == 2 {
				continue
			}
			neighbors := g.neighborList(node)
			for _, next := range neighbors {
				if g.hasVisited(node, next) {
					continue
				}
				sequence := g.walk(node, next, false)
				path, normals := makePathForGraph(key, sequence, false, junctionIDs, g)
				paths = append(paths, path)
				pathNormals = append(pathNormals, normals)
			}
		}
		for _, node := range nodes {
			for _, next := range g.neighborList(node) {
				if g.hasVisited(node, next) {
					continue
				}
				sequence := g.walk(node, next, true)
				path, normals := makePathForGraph(key, sequence, true, junctionIDs, g)
				paths = append(paths, path)
				pathNormals = append(pathNormals, normals)
			}
		}
	}
	if paths == nil {
		paths = make([]Path, 0)
	}
	if junctions == nil {
		junctions = make([]PathJunction, 0)
	}
	return junctions, paths, pathNormals, nil
}

type networkKey struct {
	kind PathKind
	a, b int32
}

type nodeKey struct {
	kind uint8
	a, b int32
}

const (
	nodeEdge     uint8 = 1
	nodeTriangle uint8 = 2
	nodeVertex   uint8 = 3
)

type junctionKey struct {
	kind PathKind
	node nodeKey
}

type pathGraph struct {
	nodes        map[nodeKey][3]float64
	adjacent     map[nodeKey]map[nodeKey]struct{}
	normalSums   map[nodeKey][3]float64
	normalCounts map[nodeKey]int
	visited      map[edgeKey]bool
}

type edgeKey struct{ a, b nodeKey }

func (g *pathGraph) addNode(key nodeKey, p [3]float64) {
	if _, ok := g.nodes[key]; !ok {
		g.nodes[key] = p
	}
	if g.adjacent[key] == nil {
		g.adjacent[key] = make(map[nodeKey]struct{})
	}
}

// addBoundaryNode records a tangent-plane vector pointing from the lower
// plate label's side to the higher label's side. The input positions are
// unit sample positions and are ordered by their plate labels.
func (g *pathGraph) addBoundaryNode(key nodeKey, p, fromA, toB [3]float64) {
	g.addNode(key, p)
	a, b := sphereLog(p, fromA), sphereLog(p, toB)
	side := sub(b, a)
	if !finiteVec(side) || dot(side, side) < 1e-28 {
		return
	}
	if g.normalSums == nil {
		g.normalSums = make(map[nodeKey][3]float64)
		g.normalCounts = make(map[nodeKey]int)
	}
	g.normalSums[key] = add(g.normalSums[key], side)
	g.normalCounts[key]++
}

func (g *pathGraph) boundaryNormal(key nodeKey) [3]float64 {
	if g.normalCounts[key] == 0 {
		return [3]float64{}
	}
	return normalize(g.normalSums[key])
}

func (g *pathGraph) addEdge(a, b nodeKey) {
	if a == b {
		return
	}
	g.adjacent[a][b] = struct{}{}
	g.adjacent[b][a] = struct{}{}
}

func (g *pathGraph) neighborList(node nodeKey) []nodeKey {
	out := make([]nodeKey, 0, len(g.adjacent[node]))
	for neighbor := range g.adjacent[node] {
		out = append(out, neighbor)
	}
	sort.Slice(out, func(i, j int) bool { return compareNode(out[i], out[j]) < 0 })
	return out
}

func (g *pathGraph) hasVisited(a, b nodeKey) bool {
	if g.visited == nil {
		return false
	}
	return g.visited[makeEdgeKey(a, b)]
}

func (g *pathGraph) visit(a, b nodeKey) {
	if g.visited == nil {
		g.visited = make(map[edgeKey]bool, len(g.adjacent))
	}
	g.visited[makeEdgeKey(a, b)] = true
}

func (g *pathGraph) walk(start, next nodeKey, cycle bool) []nodeKey {
	out := []nodeKey{start}
	previous, current := start, next
	g.visit(previous, current)
	for {
		if cycle && current == start {
			return out
		}
		out = append(out, current)
		if len(g.adjacent[current]) != 2 {
			return out
		}
		neighbors := g.neighborList(current)
		following := neighbors[0]
		if following == previous {
			following = neighbors[1]
		}
		previous, current = current, following
		g.visit(previous, current)
	}
}

func makePathForGraph(key networkKey, sequence []nodeKey, closed bool, junctionIDs map[junctionKey]int32, g *pathGraph) (Path, [][3]float64) {
	path := Path{
		Kind:          key.kind,
		PlateA:        key.a,
		PlateB:        key.b,
		Closed:        closed,
		StartJunction: -1,
		EndJunction:   -1,
		Controls:      make([]SplineControl, len(sequence)),
	}
	if !closed {
		path.StartJunction = junctionIDs[junctionKey{kind: key.kind, node: sequence[0]}]
		path.EndJunction = junctionIDs[junctionKey{kind: key.kind, node: sequence[len(sequence)-1]}]
	}
	for i, node := range sequence {
		path.Controls[i].Position = g.nodes[node]
	}
	for i, control := range path.Controls {
		prev, next := i-1, i+1
		if closed {
			prev = (i - 1 + len(path.Controls)) % len(path.Controls)
			next %= len(path.Controls)
		}
		var tangent [3]float64
		switch {
		case !closed && i == 0:
			tangent = sphereLog(control.Position, path.Controls[next].Position)
		case !closed && i == len(path.Controls)-1:
			tangent = scale(sphereLog(control.Position, path.Controls[prev].Position), -1)
		default:
			backward := sphereLog(control.Position, path.Controls[prev].Position)
			forward := sphereLog(control.Position, path.Controls[next].Position)
			tangent = scale(sub(forward, backward), 0.5)
		}
		path.Controls[i].Tangent = tangent
	}
	normals := make([][3]float64, len(sequence))
	if key.kind == PathPlateBoundary {
		for i, node := range sequence {
			normals[i] = g.boundaryNormal(node)
		}
	}
	return path, normals
}

func edgeNode(i, j int, positions [][3]float64) (nodeKey, [3]float64) {
	a, b := min(i, j), max(i, j)
	return nodeKey{kind: nodeEdge, a: int32(a), b: int32(b)}, normalize(add(positions[i], positions[j]))
}

func contourEdgeNode(i, j int, va, vb float64, positions [][3]float64) (nodeKey, [3]float64) {
	if va == 0 {
		return nodeKey{kind: nodeVertex, a: int32(i)}, positions[i]
	}
	if vb == 0 {
		return nodeKey{kind: nodeVertex, a: int32(j)}, positions[j]
	}
	t := va / (va - vb)
	p := add(scale(positions[i], 1-t), scale(positions[j], t))
	return nodeKey{kind: nodeEdge, a: int32(min(i, j)), b: int32(max(i, j))}, normalize(p)
}

func compareNetwork(a, b networkKey) int {
	if c := cmp.Compare(a.kind, b.kind); c != 0 {
		return c
	}
	if c := cmp.Compare(a.a, b.a); c != 0 {
		return c
	}
	return cmp.Compare(a.b, b.b)
}

func compareJunction(a, b junctionKey) int {
	if c := cmp.Compare(a.kind, b.kind); c != 0 {
		return c
	}
	return compareNode(a.node, b.node)
}

func compareNode(a, b nodeKey) int {
	if c := cmp.Compare(a.kind, b.kind); c != 0 {
		return c
	}
	if c := cmp.Compare(a.a, b.a); c != 0 {
		return c
	}
	return cmp.Compare(a.b, b.b)
}

func makeEdgeKey(a, b nodeKey) edgeKey {
	if compareNode(a, b) > 0 {
		a, b = b, a
	}
	return edgeKey{a: a, b: b}
}

func sphereLog(p, q [3]float64) [3]float64 {
	cosine := max(-1, min(1, dot(p, q)))
	angle := math.Acos(cosine)
	if angle < 1e-15 {
		return [3]float64{}
	}
	tangent := sub(q, scale(p, cosine))
	length := math.Sqrt(dot(tangent, tangent))
	if length < 1e-15 {
		return [3]float64{}
	}
	return scale(tangent, angle/length)
}

func normalize(v [3]float64) [3]float64 {
	length := math.Sqrt(dot(v, v))
	if length == 0 {
		return [3]float64{}
	}
	return scale(v, 1/length)
}

func add(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] + b[0], a[1] + b[1], a[2] + b[2]}
}

func sub(a, b [3]float64) [3]float64 {
	return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]}
}

func scale(v [3]float64, s float64) [3]float64 {
	return [3]float64{v[0] * s, v[1] * s, v[2] * s}
}

func dot(a, b [3]float64) float64 {
	return a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
}

func finiteVec(v [3]float64) bool {
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return false
		}
	}
	return true
}
