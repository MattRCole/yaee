// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"fmt"
	"math"
	"slices"

	"github.com/mattrcole/yaee"
)

// Mesh is the sample adjacency of a world in compressed sparse row form.
// Neighbours[Offsets[i]:Offsets[i+1]] are the samples joined to sample i by an
// edge of the triangulation, and Lengths holds each edge's great-circle length
// in km, parallel to Neighbours.
type Mesh struct {
	Offsets    []int32
	Neighbours []int32
	Lengths    []float64

	// Area is each sample's share of the sphere's area, in km². NewMesh uses
	// the mean sample area, 4πR²/N, because the samples are evenly spread.
	// NewMeshFromTriangles uses the true per-sample share: one third of the
	// spherical area of every triangle incident on the sample.
	Area []float64
}

// NewMesh builds the adjacency of w from its positions and triangles.
func NewMesh(w *yaee.World) (*Mesh, error) {
	n := w.NumSamples()
	if n == 0 {
		return nil, fmt.Errorf("erosion: world has no samples")
	}
	radius := w.Config.Radius
	m := buildAdjacency(w.Positions, w.Triangles, radius)
	area := 4 * math.Pi * radius * radius / float64(n)
	for i := range m.Area {
		m.Area[i] = area
	}
	return m, nil
}

// NewMeshFromTriangles builds the adjacency of a spherical mesh from its
// positions, which must be finite unit vectors, and its triangles, whose
// corners index positions. radiusKm is the sphere's radius in km.
//
// Unlike NewMesh, Area is computed from the spherical triangles: each sample
// gets one third of the spherical area of every triangle incident on it,
// times radiusKm². The areas sum to 4π·radiusKm² up to rounding.
func NewMeshFromTriangles(positions [][3]float64, triangles [][3]int32, radiusKm float64) (*Mesh, error) {
	if math.IsNaN(radiusKm) || math.IsInf(radiusKm, 0) || radiusKm <= 0 {
		return nil, fmt.Errorf("erosion: radius must be finite and positive: %v", radiusKm)
	}
	if len(positions) == 0 {
		return nil, fmt.Errorf("erosion: mesh has no positions")
	}
	for i, p := range positions {
		if math.IsNaN(p[0]) || math.IsNaN(p[1]) || math.IsNaN(p[2]) ||
			math.IsInf(p[0], 0) || math.IsInf(p[1], 0) || math.IsInf(p[2], 0) {
			return nil, fmt.Errorf("erosion: position %d is not finite: %v", i, p)
		}
		d := p[0]*p[0] + p[1]*p[1] + p[2]*p[2]
		if math.Abs(d-1) > 1e-9 {
			return nil, fmt.Errorf("erosion: position %d is not a unit vector: squared length %v", i, d)
		}
	}
	for ti, t := range triangles {
		for k := 0; k < 3; k++ {
			c := t[k]
			if c < 0 || int(c) >= len(positions) {
				return nil, fmt.Errorf("erosion: triangle %d has corner %d out of range [0, %d)", ti, c, len(positions))
			}
		}
		if t[0] == t[1] || t[1] == t[2] || t[0] == t[2] {
			return nil, fmt.Errorf("erosion: triangle %d repeats a corner: %v", ti, t)
		}
	}

	m := buildAdjacency(positions, triangles, radiusKm)
	for _, t := range triangles {
		third := triangleArea(positions[t[0]], positions[t[1]], positions[t[2]]) / 3 * radiusKm * radiusKm
		m.Area[t[0]] += third
		m.Area[t[1]] += third
		m.Area[t[2]] += third
	}
	return m, nil
}

// buildAdjacency builds the neighbour list and edge lengths of a triangulated
// point set on a sphere of the given radius. Area is left zeroed.
func buildAdjacency(positions [][3]float64, triangles [][3]int32, radius float64) *Mesh {
	n := len(positions)

	// Count each directed edge once per triangle corner. An interior edge is
	// shared by two triangles, so this over-counts before deduplication.
	counts := make([]int32, n)
	for _, t := range triangles {
		for k := 0; k < 3; k++ {
			a, b := t[k], t[(k+1)%3]
			if a == b {
				continue
			}
			counts[a]++
			counts[b]++
		}
	}
	offsets := make([]int32, n+1)
	for i := 0; i < n; i++ {
		offsets[i+1] = offsets[i] + counts[i]
	}
	raw := make([]int32, offsets[n])
	fill := slices.Clone(offsets[:n])
	for _, t := range triangles {
		for k := 0; k < 3; k++ {
			a, b := t[k], t[(k+1)%3]
			if a == b {
				continue
			}
			raw[fill[a]] = b
			fill[a]++
			raw[fill[b]] = a
			fill[b]++
		}
	}

	m := &Mesh{
		Offsets:    make([]int32, n+1),
		Neighbours: make([]int32, 0, len(raw)),
		Lengths:    make([]float64, 0, len(raw)),
		Area:       make([]float64, n),
	}
	for i := 0; i < n; i++ {
		segment := raw[offsets[i]:offsets[i+1]]
		slices.Sort(segment)
		for j, v := range segment {
			if j > 0 && v == segment[j-1] {
				continue
			}
			m.Neighbours = append(m.Neighbours, v)
			m.Lengths = append(m.Lengths, radius*angle(positions[i], positions[v]))
		}
		m.Offsets[i+1] = int32(len(m.Neighbours))
	}
	return m
}

// triangleArea returns the area in steradians of the spherical triangle with
// corners a, b and c on the unit sphere, using the Van Oosterom–Strackee
// formula:
//
//	tan(Ω/2) = |a · (b × c)| / (1 + a·b + b·c + c·a)
func triangleArea(a, b, c [3]float64) float64 {
	cross := [3]float64{
		b[1]*c[2] - b[2]*c[1],
		b[2]*c[0] - b[0]*c[2],
		b[0]*c[1] - b[1]*c[0],
	}
	triple := a[0]*cross[0] + a[1]*cross[1] + a[2]*cross[2]
	return 2 * math.Atan2(math.Abs(triple), 1+dot(a, b)+dot(b, c)+dot(c, a))
}

// Samples returns the number of samples in the mesh.
func (m *Mesh) Samples() int { return len(m.Area) }

// Degree returns the number of neighbours of sample i.
func (m *Mesh) Degree(i int32) int { return int(m.Offsets[i+1] - m.Offsets[i]) }

// Length returns the great-circle length in km of the edge between samples a
// and b, or 0 if they are not neighbours.
func (m *Mesh) Length(a, b int32) float64 {
	for k := m.Offsets[a]; k < m.Offsets[a+1]; k++ {
		if m.Neighbours[k] == b {
			return m.Lengths[k]
		}
	}
	return 0
}

// angle returns the angle in radians between two unit vectors.
func angle(a, b [3]float64) float64 {
	d := a[0]*b[0] + a[1]*b[1] + a[2]*b[2]
	return math.Acos(math.Max(-1, math.Min(1, d)))
}
