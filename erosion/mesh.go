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

	// Area is each sample's share of the sphere's area, in km². It is the mean
	// sample area, 4πR²/N, because the samples are evenly spread.
	Area []float64
}

// NewMesh builds the adjacency of w from its positions and triangles.
func NewMesh(w *yaee.World) (*Mesh, error) {
	n := w.NumSamples()
	if n == 0 {
		return nil, fmt.Errorf("erosion: world has no samples")
	}
	radius := w.Config.Radius

	// Count each directed edge once per triangle corner. An interior edge is
	// shared by two triangles, so this over-counts before deduplication.
	counts := make([]int32, n)
	for _, t := range w.Triangles {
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
	for _, t := range w.Triangles {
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
	area := 4 * math.Pi * radius * radius / float64(n)
	for i := 0; i < n; i++ {
		segment := raw[offsets[i]:offsets[i+1]]
		slices.Sort(segment)
		for j, v := range segment {
			if j > 0 && v == segment[j-1] {
				continue
			}
			m.Neighbours = append(m.Neighbours, v)
			m.Lengths = append(m.Lengths, radius*angle(w.Positions[i], w.Positions[v]))
		}
		m.Offsets[i+1] = int32(len(m.Neighbours))
		m.Area[i] = area
	}
	return m, nil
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
