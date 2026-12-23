// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"math"
	"testing"
)

func TestStreamPowerOneStep(t *testing.T) {
	m := chainMesh(4)
	z := []float64{0, 10, 20, 30}
	r := Route(m, z, []bool{true, false, false, false})
	StreamPower{K: 1, M: 0}.Step(z, r, 1)
	want := []float64{0, 5, 12.5, 21.25}
	for i := range want {
		if math.Abs(z[i]-want[i]) > 1e-12 {
			t.Errorf("z[%d] = %v, want %v", i, z[i], want[i])
		}
	}
}

func TestStreamPowerZeroK(t *testing.T) {
	m := chainMesh(4)
	z := []float64{0, 10, 20, 30}
	before := append([]float64(nil), z...)
	r := Route(m, z, []bool{true, false, false, false})
	StreamPower{K: 0, M: 0.5}.Step(z, r, 2)
	for i := range z {
		if z[i] != before[i] {
			t.Errorf("z[%d] = %v, want unchanged %v", i, z[i], before[i])
		}
	}
}

func TestStreamPowerDecaysToSea(t *testing.T) {
	m := chainMesh(4)
	z := []float64{0, 10, 20, 30}
	sea := []bool{true, false, false, false}
	law := StreamPower{K: 1, M: 0}
	for step := 0; step < 100; step++ {
		r := Route(m, z, sea)
		law.Step(z, r, 1)
	}
	for i, v := range z {
		if v < 0 {
			t.Errorf("z[%d] = %v went below sea level", i, v)
		}
		if v > 1e-6 {
			t.Errorf("z[%d] = %v has not decayed to sea level", i, v)
		}
	}
}

func TestStreamPowerFactor(t *testing.T) {
	m := chainMesh(4)
	z := []float64{0, 10, 20, 30}
	r := Route(m, z, []bool{true, false, false, false})
	StreamPower{K: 1, M: 0, Factor: []float64{1, 1, 0, 1}}.Step(z, r, 1)
	want := []float64{0, 5, 20, 25}
	for i := range want {
		if math.Abs(z[i]-want[i]) > 1e-12 {
			t.Errorf("z[%d] = %v, want %v", i, z[i], want[i])
		}
	}
}

func TestStreamPowerRunoff(t *testing.T) {
	m := chainMesh(4)
	z := []float64{0, 10, 20, 30}
	r := Route(m, z, []bool{true, false, false, false})
	StreamPower{K: 1, M: 0.5, Runoff: []float64{1, 1, 2, 1}}.Step(z, r, 1)
	want := []float64{0, 3.660254, 9.106836, 19.553418}
	for i := range want {
		if math.Abs(z[i]-want[i]) > 1e-5 {
			t.Errorf("z[%d] = %v, want %v", i, z[i], want[i])
		}
	}
}

func TestStreamPowerPower(t *testing.T) {
	m := chainMesh(4)
	z := []float64{0, 10, 20, 30}
	r := Route(m, z, []bool{true, false, false, false})
	power := make([]float64, 4)
	StreamPower{K: 1, M: 0, Power: power}.Step(z, r, 1)
	want := []float64{0, 5, 7.5, 8.75}
	for i := range want {
		if math.Abs(power[i]-want[i]) > 1e-12 {
			t.Errorf("power[%d] = %v, want %v", i, power[i], want[i])
		}
	}
}

func TestStreamPowerKeepsSlopeOrder(t *testing.T) {
	m := chainMesh(5)
	z := []float64{0, 10, 20, 30, 40}
	sea := []bool{true, false, false, false, false}
	law := StreamPower{K: 1, M: 0.5, Uplift: 0.1}
	for step := 0; step < 10; step++ {
		r := Route(m, z, sea)
		law.Step(z, r, 1)
		for i := 1; i < len(z); i++ {
			if z[i] < z[i-1] {
				t.Fatalf("step %d: z[%d] = %v is below its receiver z[%d] = %v", step, i, z[i], i-1, z[i-1])
			}
		}
	}
}

func TestStreamPowerUpliftField(t *testing.T) {
	m := chainMesh(4)
	initial := []float64{0, 10, 20, 30}
	r := Route(m, initial, []bool{true, false, false, false})
	withScalar := append([]float64(nil), initial...)
	withField := append([]float64(nil), initial...)
	noUplift := append([]float64(nil), initial...)
	StreamPower{K: 1, M: 0, Uplift: 5}.Step(withScalar, r, 1)
	StreamPower{K: 1, M: 0, Uplift: 5, UpliftField: []float64{0, 0, 0, 0}}.Step(withField, r, 1)
	StreamPower{K: 1, M: 0}.Step(noUplift, r, 1)
	for i := range initial {
		if math.Abs(withField[i]-noUplift[i]) > 1e-12 {
			t.Errorf("sample %d: a zero uplift field gave %v, not the no-uplift %v", i, withField[i], noUplift[i])
		}
		if i > 0 && withScalar[i] <= withField[i] {
			t.Errorf("sample %d: scalar uplift %v did not raise it above %v", i, withScalar[i], withField[i])
		}
	}
}
