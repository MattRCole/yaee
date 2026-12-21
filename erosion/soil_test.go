// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"math"
	"testing"
)

func TestSoilHillslopeProduction(t *testing.T) {
	m := chainMesh(3)
	z := []float64{0, 5, 0}
	soil := []float64{0, 0, 0}
	SoilHillslope{Production: 2, DecayDepth: 1}.Step(z, soil, m, 0.5)
	for i := range z {
		if z[i] != []float64{0, 5, 0}[i] {
			t.Errorf("production changed z[%d] to %v", i, z[i])
		}
		if math.Abs(soil[i]-1) > 1e-12 {
			t.Errorf("soil[%d] = %v, want 1", i, soil[i])
		}
	}
}

func TestSoilHillslopeNeedsSoilToTransport(t *testing.T) {
	m := chainMesh(5)
	z := []float64{0, 0, 10, 0, 0}
	soil := []float64{0, 0, 0, 0, 0}
	SoilHillslope{Diffusivity: 10, DecayDepth: 1}.Step(z, soil, m, 1)
	if z[2] != 10 {
		t.Errorf("bare bedrock was transported: z = %v", z)
	}
}

func TestSoilHillslopeKeepsBedrock(t *testing.T) {
	m := chainMesh(5)
	z := []float64{0, 0, 10, 0, 0}
	soil := []float64{5, 5, 5, 5, 5}
	bedrock := append([]float64(nil), z...)
	for i := range bedrock {
		bedrock[i] -= soil[i]
	}
	SoilHillslope{Diffusivity: 1, DecayDepth: 1}.Step(z, soil, m, 1)
	for i := range z {
		if got := z[i] - soil[i]; math.Abs(got-bedrock[i]) > 1e-12 {
			t.Errorf("bedrock[%d] = %v, want %v", i, got, bedrock[i])
		}
	}
	if z[2] >= 10 {
		t.Errorf("peak did not lower: %v", z[2])
	}
	if z[1] <= 0 || z[3] <= 0 {
		t.Errorf("neighbours did not rise: %v", z)
	}
}

func TestSoilHillslopeNeverNegativeSoil(t *testing.T) {
	m := chainMesh(5)
	z := []float64{0, 0, 100, 0, 0}
	soil := []float64{0.001, 0.001, 0.001, 0.001, 0.001}
	SoilHillslope{Diffusivity: 1000, DecayDepth: 1}.Step(z, soil, m, 1000)
	for i, v := range soil {
		if v < 0 {
			t.Errorf("soil[%d] = %v is negative", i, v)
		}
	}
}
