// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import "testing"

func TestHillslopeConservesMass(t *testing.T) {
	m := chainMesh(5)
	z := []float64{0, 0, 10, 0, 0}
	before := 0.0
	for _, v := range z {
		before += v
	}
	Hillslope{D: 1}.Step(z, m, 1)
	after := 0.0
	for _, v := range z {
		after += v
	}
	if diff := after - before; diff > 1e-12 || diff < -1e-12 {
		t.Errorf("sum of elevation changed by %v", diff)
	}
	if z[2] >= 10 {
		t.Errorf("peak did not lower: %v", z[2])
	}
	if z[1] <= 0 || z[3] <= 0 {
		t.Errorf("neighbours did not rise: %v", z)
	}
}

func TestHillslopeZero(t *testing.T) {
	m := chainMesh(5)
	z := []float64{0, 1, 10, 2, 0}
	before := append([]float64(nil), z...)
	Hillslope{D: 0}.Step(z, m, 100)
	for i := range z {
		if z[i] != before[i] {
			t.Errorf("z[%d] = %v, want unchanged %v", i, z[i], before[i])
		}
	}
}

func TestHillslopeStableAtAnyStep(t *testing.T) {
	m := chainMesh(50)
	z := make([]float64, 50)
	z[25] = 1000
	Hillslope{D: 1000}.Step(z, m, 1000)
	for i, v := range z {
		if v < 0 {
			t.Errorf("z[%d] = %v went negative", i, v)
		}
	}
}
