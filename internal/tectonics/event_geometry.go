// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package tectonics

import (
	"math"
	"slices"
	"sort"

	"github.com/mattrcole/yaee/internal/core/model"
	"github.com/mattrcole/yaee/internal/core/sphere"
)

type riftPair struct {
	a, b uint64
}

type riftNode struct {
	kind uint8
	a, b int32
}

const (
	riftEdgeNode uint8 = 1
	riftTriNode  uint8 = 2
)

type riftEdge struct {
	a, b riftNode
}

type riftGraph struct {
	nodes    map[riftNode]sphere.Vec
	adjacent map[riftNode]map[riftNode]struct{}
	sideSums map[riftNode]sphere.Vec
	visited  map[riftEdge]bool
}

type riftPath struct {
	nodes  []riftNode
	closed bool
}

// snapshotRiftSplit extracts only the post-split interfaces between child
// labels. It is a mesh-derived, native-sample-scale YAEE split trace, not
// a sub-grid fracture or geological fault/graben. §4.4 describes a
// discrete plate split; this snapshot records YAEE's actual child partition
// at the split instant rather than reconstructing it from final PATH. This
// departs from §6's moving-boundary-triangle tracking: the split is discrete,
// so the exact post-split labels on YAEE's fixed mesh provide the available
// event geometry without reconstructing a moving boundary.
func snapshotRiftSplit(w *model.World, id uint32, time float64, parent uint64, children []uint64, anchors []model.TectonicEventAnchor) model.TectonicEventSnapshot {
	event := model.TectonicEventSnapshot{
		ID:             id,
		Type:           model.TectonicEventRiftSplit,
		Time:           time,
		CollisionEvent: ^uint32(0),
		ParentIdentity: parent,
		Children:       slices.Clone(children),
		Anchors:        slices.Clone(anchors),
		Components:     make([]model.TectonicEventComponent, 0),
	}

	childByLabel := make(map[int32]uint64, len(children))
	motionByID := make(map[uint64]plateMotionState, len(children))
	for label, identity := range w.PlateIdentity {
		if !slices.Contains(children, identity) {
			continue
		}
		childByLabel[int32(label)] = identity
		motionByID[identity] = plateMotionState{
			identity: identity,
			axis:     w.PlateAxis[label],
			speed:    w.PlateSpeed[label],
		}
	}

	graphs := make(map[riftPair]*riftGraph)
	graph := func(pair riftPair) *riftGraph {
		g := graphs[pair]
		if g == nil {
			g = &riftGraph{
				nodes:    make(map[riftNode]sphere.Vec),
				adjacent: make(map[riftNode]map[riftNode]struct{}),
			}
			graphs[pair] = g
		}
		return g
	}
	addBoundary := func(g *riftGraph, key riftNode, position, sideA, sideB sphere.Vec) {
		if _, ok := g.nodes[key]; !ok {
			g.nodes[key] = position
		}
		if g.adjacent[key] == nil {
			g.adjacent[key] = make(map[riftNode]struct{})
		}
		direction := riftSphereLog(position, sideB).Sub(riftSphereLog(position, sideA))
		if !finiteVector(direction) || direction.Len() < 1e-14 {
			return
		}
		if g.sideSums == nil {
			g.sideSums = make(map[riftNode]sphere.Vec)
		}
		g.sideSums[key] = g.sideSums[key].Add(direction)
	}
	addEdge := func(g *riftGraph, a, b riftNode) {
		if a == b {
			return
		}
		g.adjacent[a][b] = struct{}{}
		g.adjacent[b][a] = struct{}{}
	}

	// Each triangulation triangle contributes its exact piecewise-linear
	// child-label interface: edge midpoints for a two-label triangle, and
	// edge midpoints joined to the triangle centre at a multi-label
	// junction. Only interfaces between children of this split are emitted.
	for ti := range w.Mesh.NumTriangles() {
		tri := w.Mesh.Tri[3*ti : 3*ti+3]
		ids := [3]int{int(tri[0]), int(tri[1]), int(tri[2])}
		labels := [3]int32{w.Plate[ids[0]], w.Plate[ids[1]], w.Plate[ids[2]]}
		var unique []int32
		for _, label := range labels {
			if !slices.Contains(unique, label) {
				unique = append(unique, label)
			}
		}
		slices.Sort(unique)
		switch len(unique) {
		case 2:
			a, aOK := childByLabel[unique[0]]
			b, bOK := childByLabel[unique[1]]
			if !aOK || !bOK {
				continue
			}
			pair := makeRiftPair(a, b)
			g := graph(pair)
			var crossings []riftNode
			for edge := range 3 {
				next := (edge + 1) % 3
				if labels[edge] == labels[next] {
					continue
				}
				key, position := riftEdgePosition(ids[edge], ids[next], w.Mesh.Points)
				sideA, sideB := ids[edge], ids[next]
				if childByLabel[labels[edge]] != pair.a {
					sideA, sideB = sideB, sideA
				}
				addBoundary(g, key, position, w.Mesh.Points[sideA], w.Mesh.Points[sideB])
				crossings = append(crossings, key)
			}
			if len(crossings) == 2 {
				addEdge(g, crossings[0], crossings[1])
			}
		case 3:
			center := riftNode{kind: riftTriNode, a: int32(ti)}
			centerPosition := w.Mesh.Points[ids[0]].Add(w.Mesh.Points[ids[1]]).Add(w.Mesh.Points[ids[2]]).Normalize()
			for edge := range 3 {
				next := (edge + 1) % 3
				a, aOK := childByLabel[labels[edge]]
				b, bOK := childByLabel[labels[next]]
				if !aOK || !bOK || a == b {
					continue
				}
				pair := makeRiftPair(a, b)
				g := graph(pair)
				key, position := riftEdgePosition(ids[edge], ids[next], w.Mesh.Points)
				sideA, sideB := ids[edge], ids[next]
				if childByLabel[labels[edge]] != pair.a {
					sideA, sideB = sideB, sideA
				}
				addBoundary(g, key, position, w.Mesh.Points[sideA], w.Mesh.Points[sideB])

				sampleA, sampleB := -1, -1
				for corner, label := range labels {
					identity, ok := childByLabel[label]
					if !ok {
						continue
					}
					switch identity {
					case pair.a:
						sampleA = ids[corner]
					case pair.b:
						sampleB = ids[corner]
					}
				}
				if sampleA < 0 || sampleB < 0 {
					continue
				}
				addBoundary(g, center, centerPosition, w.Mesh.Points[sampleA], w.Mesh.Points[sampleB])
				addEdge(g, key, center)
			}
		}
	}

	pairs := make([]riftPair, 0, len(graphs))
	for pair := range graphs {
		pairs = append(pairs, pair)
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].a != pairs[j].a {
			return pairs[i].a < pairs[j].a
		}
		return pairs[i].b < pairs[j].b
	})
	for _, pair := range pairs {
		g := graphs[pair]
		paths := g.orderedPaths()
		for _, path := range paths {
			component := model.TectonicEventComponent{
				Type:          model.TectonicEventPolyline,
				SideAIdentity: pair.a,
				SideBIdentity: pair.b,
				Closed:        path.closed,
				Vertices:      make([]model.TectonicEventVertex, len(path.nodes)),
			}
			for i, node := range path.nodes {
				position := g.nodes[node]
				vertex := model.TectonicEventVertex{Position: position}
				vertex.Tangent, vertex.Flags = riftTangent(path, g.nodes, i, vertex.Flags)
				if vertex.Flags&model.TectonicEventTangentAvailable != 0 {
					if normal, ok := riftNormal(position, vertex.Tangent, g.sideSums[node]); ok {
						vertex.Normal = normal
						vertex.Flags |= model.TectonicEventNormalAvailable
					}
				}
				if vertex.Flags&model.TectonicEventNormalAvailable != 0 {
					motionA, okA := motionByID[pair.a]
					motionB, okB := motionByID[pair.b]
					if okA && okB {
						relative := frontVelocity(motionB, position, w.Radius).
							Sub(frontVelocity(motionA, position, w.Radius))
						if finiteVector(relative) {
							vertex.NormalSpeed = relative.Dot(vertex.Normal)
							if !finiteFrontValue(vertex.NormalSpeed) {
								vertex.Flags &^= model.TectonicEventNormalAvailable
								vertex.Normal = sphere.Vec{}
								vertex.NormalSpeed = 0
							}
						} else {
							vertex.Flags &^= model.TectonicEventNormalAvailable
							vertex.Normal = sphere.Vec{}
						}
					}
				}
				if vertex.Flags&model.TectonicEventTangentAvailable != 0 {
					motionA, okA := motionByID[pair.a]
					motionB, okB := motionByID[pair.b]
					if okA && okB {
						relative := frontVelocity(motionB, position, w.Radius).
							Sub(frontVelocity(motionA, position, w.Radius))
						if finiteVector(relative) {
							vertex.TangentialSpeed = relative.Dot(vertex.Tangent)
							if !finiteFrontValue(vertex.TangentialSpeed) {
								vertex.Flags &^= model.TectonicEventTangentAvailable
								vertex.Tangent = sphere.Vec{}
								vertex.TangentialSpeed = 0
							}
						} else {
							vertex.Flags &^= model.TectonicEventTangentAvailable
							vertex.Tangent = sphere.Vec{}
						}
					}
				}
				component.Vertices[i] = vertex
			}
			event.Components = append(event.Components, component)
		}
	}
	return event
}

func makeRiftPair(a, b uint64) riftPair {
	if a > b {
		a, b = b, a
	}
	return riftPair{a: a, b: b}
}

func riftEdgePosition(i, j int, points []sphere.Vec) (riftNode, sphere.Vec) {
	return riftNode{kind: riftEdgeNode, a: int32(min(i, j)), b: int32(max(i, j))},
		points[i].Add(points[j]).Normalize()
}

func (g *riftGraph) orderedPaths() []riftPath {
	nodes := make([]riftNode, 0, len(g.adjacent))
	for node, adjacent := range g.adjacent {
		if len(adjacent) > 0 {
			nodes = append(nodes, node)
		}
	}
	slices.SortFunc(nodes, compareRiftNode)
	var paths []riftPath
	for _, node := range nodes {
		if len(g.adjacent[node]) == 2 {
			continue
		}
		for _, next := range g.neighbors(node) {
			if !g.hasVisited(node, next) {
				paths = append(paths, g.walk(node, next, false))
			}
		}
	}
	for _, node := range nodes {
		for _, next := range g.neighbors(node) {
			if !g.hasVisited(node, next) {
				paths = append(paths, g.walk(node, next, true))
			}
		}
	}
	return paths
}

func (g *riftGraph) neighbors(node riftNode) []riftNode {
	out := make([]riftNode, 0, len(g.adjacent[node]))
	for neighbor := range g.adjacent[node] {
		out = append(out, neighbor)
	}
	slices.SortFunc(out, compareRiftNode)
	return out
}

func (g *riftGraph) hasVisited(a, b riftNode) bool {
	if g.visited == nil {
		return false
	}
	return g.visited[makeRiftEdge(a, b)]
}

func (g *riftGraph) visit(a, b riftNode) {
	if g.visited == nil {
		g.visited = make(map[riftEdge]bool, len(g.adjacent))
	}
	g.visited[makeRiftEdge(a, b)] = true
}

func (g *riftGraph) walk(start, next riftNode, cycle bool) riftPath {
	path := riftPath{nodes: []riftNode{start}, closed: cycle}
	previous, current := start, next
	g.visit(previous, current)
	for {
		if cycle && current == start {
			return path
		}
		path.nodes = append(path.nodes, current)
		if len(g.adjacent[current]) != 2 {
			path.closed = false
			return path
		}
		neighbors := g.neighbors(current)
		following := neighbors[0]
		if following == previous {
			following = neighbors[1]
		}
		if g.hasVisited(current, following) {
			path.closed = following == start
			return path
		}
		previous, current = current, following
		g.visit(previous, current)
	}
}

func makeRiftEdge(a, b riftNode) riftEdge {
	if compareRiftNode(a, b) > 0 {
		a, b = b, a
	}
	return riftEdge{a: a, b: b}
}

func compareRiftNode(a, b riftNode) int {
	if a.kind != b.kind {
		return int(a.kind) - int(b.kind)
	}
	if a.a != b.a {
		if a.a < b.a {
			return -1
		}
		return 1
	}
	if a.b < b.b {
		return -1
	}
	if a.b > b.b {
		return 1
	}
	return 0
}

func riftTangent(path riftPath, points map[riftNode]sphere.Vec, i int, flags uint8) (sphere.Vec, uint8) {
	if len(path.nodes) < 2 {
		return sphere.Vec{}, flags
	}
	position := points[path.nodes[i]]
	var tangent sphere.Vec
	switch {
	case path.closed:
		previous := points[path.nodes[(i-1+len(path.nodes))%len(path.nodes)]]
		next := points[path.nodes[(i+1)%len(path.nodes)]]
		tangent = riftSphereLog(position, next).Sub(riftSphereLog(position, previous)).Scale(0.5)
	case i == 0:
		tangent = riftSphereLog(position, points[path.nodes[i+1]])
	case i == len(path.nodes)-1:
		tangent = riftSphereLog(position, points[path.nodes[i-1]]).Scale(-1)
	default:
		tangent = riftSphereLog(position, points[path.nodes[i+1]]).
			Sub(riftSphereLog(position, points[path.nodes[i-1]])).Scale(0.5)
	}
	if unit, ok := frontUnitTangent(position, tangent); ok {
		return unit, flags | model.TectonicEventTangentAvailable
	}
	return sphere.Vec{}, flags
}

func riftNormal(position, tangent, side sphere.Vec) (sphere.Vec, bool) {
	across := position.Normalize().Cross(tangent)
	if across.Len() < 1e-12 || !finiteVector(across) || !finiteVector(side) {
		return sphere.Vec{}, false
	}
	across = across.Normalize()
	alignment := side.Dot(across)
	if !finiteFrontValue(alignment) || math.Abs(alignment) < 1e-12 {
		return sphere.Vec{}, false
	}
	if alignment < 0 {
		across = across.Scale(-1)
	}
	return across, true
}

func riftSphereLog(from, to sphere.Vec) sphere.Vec {
	angle := sphere.Angle(from, to)
	if angle < 1e-15 {
		return sphere.Vec{}
	}
	direction := to.Sub(from.Scale(from.Dot(to)))
	if direction.Len() < 1e-15 {
		return sphere.Vec{}
	}
	return direction.Scale(angle / direction.Len())
}
