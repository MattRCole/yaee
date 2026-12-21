// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"context"
	"math"
	"testing"
)

func TestDepositConservesMass(t *testing.T) {
	m := chainMesh(4)
	before := []float64{0, 10, 20, 30}
	incised := []float64{0, 5, 12.5, 21.25}
	z := append([]float64(nil), incised...)
	r := Route(m, before, []bool{true, false, false, false})
	sediment := make([]float64, 4)
	exported := 0.0
	deposit(m, z, before, r, 1, sediment, &exported)

	eroded := 0.0
	for i := range before {
		if d := before[i] - incised[i]; d > 0 {
			eroded += d * m.Area[i]
		}
	}
	deposited := 0.0
	for i := range sediment {
		deposited += sediment[i] * m.Area[i]
	}
	if math.Abs(eroded-deposited-exported) > 1e-12 {
		t.Errorf("eroded %v, deposited %v, exported %v", eroded, deposited, exported)
	}
	if exported <= 0 {
		t.Error("no sediment reached the sea")
	}
	for i := 1; i < len(z); i++ {
		if z[i] < z[i-1] {
			t.Errorf("deposition reversed the slope at %d: %v", i, z)
		}
	}
}

func TestDepositFillsLake(t *testing.T) {
	m := chainMesh(4)
	before := []float64{0, 10, 1, 20}
	r := Route(m, before, []bool{true, false, false, false})
	z := []float64{0, 10, 1, 3} // sample 3 was incised by 17 km
	sediment := make([]float64, 4)
	exported := 0.0
	deposit(m, z, before, r, 1, sediment, &exported)

	if sediment[3] <= 0 || sediment[2] <= 0 {
		t.Errorf("the lake took no sediment: %v", sediment)
	}
	for _, i := range []int{2, 3} {
		if z[i] > r.Filled[i]+1e-12 {
			t.Errorf("sample %d rose to %v, above its rim %v", i, z[i], r.Filled[i])
		}
	}
	if math.Abs(z[2]-r.Filled[2]) > 1e-12 {
		t.Errorf("the lake floor is at %v, want its rim %v", z[2], r.Filled[2])
	}
}

func TestRunNoDeposition(t *testing.T) {
	w := smallWorld(t)
	res, err := Run(context.Background(), w, Params{K: 0.01, M: 0.5, Dt: 2, Steps: 2})
	if err != nil {
		t.Fatal(err)
	}
	if res.Sediment != nil {
		t.Errorf("Sediment = %v without a transport length", res.Sediment)
	}
	if res.Exported != 0 {
		t.Errorf("Exported = %v without deposition", res.Exported)
	}
}

func TestRunDeposition(t *testing.T) {
	w := smallWorld(t)
	res, err := Run(context.Background(), w, Params{
		K: 0.01, M: 0.5, Dt: 2, Steps: 3, TransportLength: 200,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Sediment) != w.NumSamples() {
		t.Fatalf("%d sediment values, want %d", len(res.Sediment), w.NumSamples())
	}
	for i, v := range res.Sediment {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("sediment %d = %v", i, v)
		}
	}
	if res.Exported < 0 || math.IsNaN(res.Exported) || math.IsInf(res.Exported, 0) {
		t.Fatalf("Exported = %v", res.Exported)
	}
	res.AddTo(w)
	if w.Attribute(AttrSedimentDepth) == nil {
		t.Error("AddTo did not write sediment_depth")
	}
}
