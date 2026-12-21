// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"math"
	"testing"
)

// chainMesh is a line of n samples: sample 0 at one end, sample n-1 at the
// other, each joined to its neighbours by a 1 km edge. Every sample has unit
// area.
func chainMesh(n int) *Mesh {
	m := &Mesh{
		Offsets: make([]int32, n+1),
		Area:    make([]float64, n),
	}
	for i := 0; i < n; i++ {
		if i > 0 {
			m.Neighbours = append(m.Neighbours, int32(i-1))
			m.Lengths = append(m.Lengths, 1)
		}
		if i < n-1 {
			m.Neighbours = append(m.Neighbours, int32(i+1))
			m.Lengths = append(m.Lengths, 1)
		}
		m.Offsets[i+1] = int32(len(m.Neighbours))
		m.Area[i] = 1
	}
	return m
}

func TestRouteChain(t *testing.T) {
	m := chainMesh(4)
	z := []float64{0, 10, 20, 30}
	r := Route(m, z, []bool{true, false, false, false})

	wantReceiver := []int32{-1, 0, 1, 2}
	wantArea := []float64{4, 3, 2, 1}
	wantOrder := []int32{3, 2, 1, 0}
	for i := range wantReceiver {
		if r.Receiver[i] != wantReceiver[i] {
			t.Errorf("receiver[%d] = %d, want %d", i, r.Receiver[i], wantReceiver[i])
		}
		if r.Area[i] != wantArea[i] {
			t.Errorf("area[%d] = %v, want %v", i, r.Area[i], wantArea[i])
		}
		if r.Order[i] != wantOrder[i] {
			t.Errorf("order[%d] = %d, want %d", i, r.Order[i], wantOrder[i])
		}
	}
	if r.Length[0] != 0 || r.Length[1] != 1 {
		t.Errorf("length = %v, want [0 1 ...]", r.Length)
	}
}

func TestRoutePit(t *testing.T) {
	m := chainMesh(4)
	z := []float64{0, 5, 1, 3}
	r := Route(m, z, []bool{true, false, false, false})

	for i, v := range r.Filled {
		if v < z[i] {
			t.Errorf("filled[%d] = %v is below the surface %v", i, v, z[i])
		}
	}
	// The pit at sample 2 drains over its rim, and sample 3 drains through it.
	if r.Receiver[2] != 1 || r.Receiver[3] != 2 {
		t.Errorf("receiver = %v, want sample 2 to 1 and sample 3 to 2", r.Receiver)
	}
	for i := range r.Receiver {
		steps := 0
		for v := int32(i); v >= 0; v = r.Receiver[v] {
			steps++
			if steps > len(r.Receiver) {
				t.Fatalf("sample %d drains in a cycle", i)
			}
		}
	}
}

func TestRouteNoSeaUsesLowest(t *testing.T) {
	m := chainMesh(3)
	z := []float64{7, 3, 9}
	r := Route(m, z, []bool{false, false, false})
	if r.Receiver[1] != -1 {
		t.Fatalf("receiver[1] = %d, want -1: the lowest sample is the outlet", r.Receiver[1])
	}
	if r.Receiver[0] != 1 || r.Receiver[2] != 1 {
		t.Errorf("receiver = %v, want both ends to drain to sample 1", r.Receiver)
	}
}

func TestRouteAreaConserved(t *testing.T) {
	m := chainMesh(10)
	z := make([]float64, 10)
	sea := make([]bool, 10)
	for i := range z {
		z[i] = math.Sin(float64(i)) * 5
		sea[i] = i == 0
	}
	r := Route(m, z, sea)
	total := 0.0
	for i, receiver := range r.Receiver {
		if receiver < 0 {
			total += r.Area[i]
		}
	}
	if math.Abs(total-float64(m.Samples())) > 1e-12 {
		t.Errorf("outlets hold %v, want %v", total, float64(m.Samples()))
	}
}
