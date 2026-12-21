// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"math"
	"testing"

	"github.com/mattrcole/yaee"
)

// tetrahedron is a four-sample world: the vertices of a regular tetrahedron,
// joined by four triangles.
func tetrahedron(radius float64) *yaee.World {
	s := 1 / math.Sqrt(3)
	return &yaee.World{
		Config: yaee.Config{Radius: radius},
		Positions: [][3]float64{
			{s, s, s},
			{s, -s, -s},
			{-s, s, -s},
			{-s, -s, s},
		},
		Triangles: [][3]int32{
			{0, 1, 2},
			{0, 3, 1},
			{0, 2, 3},
			{1, 3, 2},
		},
	}
}

func TestNewMeshTetrahedron(t *testing.T) {
	const radius = 2.0
	m, err := NewMesh(tetrahedron(radius))
	if err != nil {
		t.Fatal(err)
	}
	if m.Samples() != 4 {
		t.Fatalf("%d samples, want 4", m.Samples())
	}
	wantLength := radius * math.Acos(-1.0/3)
	for i := int32(0); i < 4; i++ {
		if got := m.Degree(i); got != 3 {
			t.Errorf("sample %d has %d neighbours, want 3", i, got)
		}
		for k := m.Offsets[i]; k < m.Offsets[i+1]; k++ {
			j := m.Neighbours[k]
			if j == i {
				t.Errorf("sample %d is its own neighbour", i)
			}
			if got := m.Length(i, j); math.Abs(got-wantLength) > 1e-12 {
				t.Errorf("length %d-%d = %v, want %v", i, j, got, wantLength)
			}
			if m.Length(j, i) == 0 {
				t.Errorf("edge %d-%d is not symmetric", i, j)
			}
		}
	}
	if want := 4 * math.Pi * radius * radius / 4; math.Abs(m.Area[0]-want) > 1e-12 {
		t.Errorf("area = %v, want %v", m.Area[0], want)
	}
}
