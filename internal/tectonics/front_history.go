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

const subductionFrontSnapshotType uint8 = 1

type frontPair struct {
	overriding uint64
	downgoing  uint64
}

type frontPath struct {
	samples []int32
	closed  bool
}

type frontEdge struct {
	a, b int32
}

// snapshotSubductionFronts captures the current Fronts result at step end.
// Front classification follows §4.1 as implemented by Fronts; unlike the
// paper's moving-boundary-triangle tracking in §6, these are snapshots of
// YAEE's native sample-scale front graph, not geological traces or tracks.
func snapshotSubductionFronts(w *model.World, s *Subduction, motion []plateMotionState, start, end float64) []model.SubductionFrontSnapshot {
	motionByID := make(map[uint64]plateMotionState, len(motion))
	for _, m := range motion {
		motionByID[m.identity] = m
	}

	pairs := make(map[frontPair][]int32)
	for over, front := range s.front {
		for _, sample := range front {
			under := s.under[sample]
			if under < 0 {
				continue
			}
			pair := frontPair{
				overriding: w.PlateIdentity[over],
				downgoing:  w.PlateIdentity[under],
			}
			pairs[pair] = append(pairs[pair], sample)
		}
	}
	orderedPairs := make([]frontPair, 0, len(pairs))
	for pair := range pairs {
		orderedPairs = append(orderedPairs, pair)
	}
	slices.SortFunc(orderedPairs, func(a, b frontPair) int {
		if a.overriding < b.overriding {
			return -1
		}
		if a.overriding > b.overriding {
			return 1
		}
		if a.downgoing < b.downgoing {
			return -1
		}
		if a.downgoing > b.downgoing {
			return 1
		}
		return 0
	})

	out := make([]model.SubductionFrontSnapshot, 0)
	for _, pair := range orderedPairs {
		samples := pairs[pair]
		slices.Sort(samples)
		paths := orderFrontPaths(w.Mesh, samples)
		for _, path := range paths {
			positions := make([]sphere.Vec, len(path.samples))
			for i, sample := range path.samples {
				overLabel := w.Plate[sample]
				positions[i] = w.PlateRotation[overLabel].Apply(w.Mesh.Points[sample]).Normalize()
			}
			record := model.SubductionFrontSnapshot{
				ID:                 uint32(len(out)),
				Type:               subductionFrontSnapshotType,
				StartTime:          start,
				EndTime:            end,
				OverridingIdentity: pair.overriding,
				DowngoingIdentity:  pair.downgoing,
				Closed:             path.closed,
				Vertices:           make([]model.SubductionFrontVertex, len(path.samples)),
			}
			for i, sample := range path.samples {
				position := positions[i]
				vertex := model.SubductionFrontVertex{Sample: sample, Position: position}
				vertex.Tangent, vertex.Flags = frontPathTangent(path, positions, i, vertex.Flags)
				if vertex.Flags&model.SubductionFrontTangentAvailable != 0 && s.outward[sample].Len() > 0 {
					// Fronts' outward vector points from overriding crust
					// toward its exterior; reverse it so positive normal
					// speed is convergence.
					if normal, ok := frontUnitNormal(position, vertex.Tangent, s.outward[sample].Scale(-1)); ok {
						vertex.Normal = normal
						vertex.Flags |= model.SubductionFrontNormalAvailable
					}
				}
				if vertex.Flags != 0 {
					if overMotion, okOver := motionByID[pair.overriding]; okOver {
						if downMotion, okDown := motionByID[pair.downgoing]; okDown {
							relative := frontVelocity(downMotion, position, w.Radius).
								Sub(frontVelocity(overMotion, position, w.Radius))
							if finiteVector(relative) {
								if vertex.Flags&model.SubductionFrontNormalAvailable != 0 {
									speed := relative.Dot(vertex.Normal)
									if finiteFrontValue(speed) {
										vertex.NormalSpeed = speed
									} else {
										vertex.Flags &^= model.SubductionFrontNormalAvailable
										vertex.Normal = sphere.Vec{}
									}
								}
								if vertex.Flags&model.SubductionFrontTangentAvailable != 0 {
									speed := relative.Dot(vertex.Tangent)
									if finiteFrontValue(speed) {
										vertex.TangentialSpeed = speed
									} else {
										vertex.Flags &^= model.SubductionFrontTangentAvailable
										vertex.Tangent = sphere.Vec{}
									}
								}
							} else {
								vertex.Flags = 0
								vertex.Normal, vertex.Tangent = sphere.Vec{}, sphere.Vec{}
							}
						} else {
							vertex.Flags = 0
							vertex.Normal, vertex.Tangent = sphere.Vec{}, sphere.Vec{}
						}
					} else {
						vertex.Flags = 0
						vertex.Normal, vertex.Tangent = sphere.Vec{}, sphere.Vec{}
					}
				}
				record.Vertices[i] = vertex
			}
			out = append(out, record)
		}
	}
	return out
}

func orderFrontPaths(mesh *sphere.Mesh, samples []int32) []frontPath {
	selected := make(map[int32]bool, len(samples))
	for _, sample := range samples {
		selected[sample] = true
	}
	degree := make(map[int32]int, len(samples))
	neighbors := make(map[int32][]int32, len(samples))
	for _, sample := range samples {
		for _, other := range mesh.Neighbours(int(sample)) {
			if selected[other] {
				neighbors[sample] = append(neighbors[sample], other)
			}
		}
		slices.Sort(neighbors[sample])
		degree[sample] = len(neighbors[sample])
	}

	visited := make(map[frontEdge]bool)
	visit := func(a, b int32) {
		if a > b {
			a, b = b, a
		}
		visited[frontEdge{a, b}] = true
	}
	wasVisited := func(a, b int32) bool {
		if a > b {
			a, b = b, a
		}
		return visited[frontEdge{a, b}]
	}
	var paths []frontPath
	walk := func(start, next int32, cycle bool) frontPath {
		path := frontPath{samples: []int32{start}, closed: cycle}
		previous, current := start, next
		visit(previous, current)
		for {
			if cycle && current == start {
				return path
			}
			path.samples = append(path.samples, current)
			if degree[current] != 2 {
				path.closed = false
				return path
			}
			following := neighbors[current][0]
			if following == previous {
				following = neighbors[current][1]
			}
			if wasVisited(current, following) {
				path.closed = following == start
				return path
			}
			previous, current = current, following
			visit(previous, current)
		}
	}

	for _, sample := range samples {
		if degree[sample] == 2 {
			continue
		}
		if degree[sample] == 0 {
			paths = append(paths, frontPath{samples: []int32{sample}})
			continue
		}
		for _, next := range neighbors[sample] {
			if !wasVisited(sample, next) {
				paths = append(paths, walk(sample, next, false))
			}
		}
	}
	for _, sample := range samples {
		for _, next := range neighbors[sample] {
			if !wasVisited(sample, next) {
				paths = append(paths, walk(sample, next, true))
			}
		}
	}
	sort.Slice(paths, func(i, j int) bool {
		a, b := paths[i].samples, paths[j].samples
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		if len(a) < 2 {
			return len(b) >= 2
		}
		if len(b) < 2 {
			return false
		}
		return a[1] < b[1]
	})
	return paths
}

func frontPathTangent(path frontPath, points []sphere.Vec, i int, flags uint8) (sphere.Vec, uint8) {
	if len(points) < 2 {
		return sphere.Vec{}, flags
	}
	var tangent sphere.Vec
	switch {
	case path.closed:
		previous := points[(i-1+len(points))%len(points)]
		next := points[(i+1)%len(points)]
		tangent = sphereLogVec(points[i], next).Sub(sphereLogVec(points[i], previous)).Scale(0.5)
	case i == 0:
		tangent = sphereLogVec(points[i], points[i+1])
	case i == len(points)-1:
		tangent = sphereLogVec(points[i], points[i-1]).Scale(-1)
	default:
		tangent = sphereLogVec(points[i], points[i+1]).Sub(sphereLogVec(points[i], points[i-1])).Scale(0.5)
	}
	if unit, ok := frontUnitTangent(points[i], tangent); ok {
		return unit, flags | model.SubductionFrontTangentAvailable
	}
	return sphere.Vec{}, flags
}

// frontUnitTangent reprojects after normalization. The path-log difference
// can be nearly singular at a sharp sample-scale bend; normalizing first
// can amplify a tiny radial round-off component enough to make the frame's
// subsequent projection ill-conditioned.
func frontUnitTangent(position, direction sphere.Vec) (sphere.Vec, bool) {
	position = position.Normalize()
	if position.Len() == 0 || !finiteVector(position) || !finiteVector(direction) {
		return sphere.Vec{}, false
	}
	direction = direction.Tangent(position)
	if direction.Len() < 1e-12 {
		return sphere.Vec{}, false
	}
	direction = direction.Normalize().Tangent(position)
	if direction.Len() < 1e-12 {
		return sphere.Vec{}, false
	}
	return direction.Normalize(), true
}

// frontUnitNormal constructs the only unit direction tangent to the sphere
// and perpendicular to the ordered path tangent, then selects its sign from
// the inward edge direction. Two sequential projections can reintroduce a
// component along the path when the input tangent has a small radial error.
func frontUnitNormal(position, tangent, inward sphere.Vec) (sphere.Vec, bool) {
	position = position.Normalize()
	across := position.Cross(tangent)
	if across.Len() < 1e-12 || !finiteVector(across) || !finiteVector(inward) {
		return sphere.Vec{}, false
	}
	across = across.Normalize()
	alignment := inward.Dot(across)
	if !finiteFrontValue(alignment) || math.Abs(alignment) < 1e-12 {
		return sphere.Vec{}, false
	}
	if alignment < 0 {
		across = across.Scale(-1)
	}
	return across, true
}

func frontVelocity(m plateMotionState, position sphere.Vec, radius float64) sphere.Vec {
	return m.axis.Cross(position).Scale(m.speed * radius)
}

func sphereLogVec(from, to sphere.Vec) sphere.Vec {
	cosine := max(-1, min(1, from.Dot(to)))
	angle := sphere.Angle(from, to)
	if angle < 1e-15 {
		return sphere.Vec{}
	}
	direction := to.Sub(from.Scale(cosine))
	if direction.Len() < 1e-15 {
		return sphere.Vec{}
	}
	return direction.Scale(angle / direction.Len())
}

func finiteVector(v sphere.Vec) bool {
	return finiteFrontValue(v.X) && finiteFrontValue(v.Y) && finiteFrontValue(v.Z)
}

func finiteFrontValue(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
