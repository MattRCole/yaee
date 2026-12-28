// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"context"
	"math"
	"testing"

	"github.com/mattrcole/yaee"
)

func depressionWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	w := &yaee.World{Config: cfg}
	w.Positions = [][3]float64{
		{1, 0, 0},
		{0, 1, 0},
		{-1, 0, 0},
		{0, -1, 0},
		{0, 0, 1},
	}
	w.Triangles = [][3]int32{{0, 1, 2}, {2, 3, 4}}
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: yaee.AttrElevation, Unit: "km", Type: yaee.Float64, Components: 1,
		Float64s: []float64{0, 10, 10, 1, 20},
	})
	return w
}

func TestLakeDepthFormula(t *testing.T) {
	w := smallWorld(t)
	res, err := Run(context.Background(), w, Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.FilledElevation) != w.NumSamples() || len(res.LakeDepth) != w.NumSamples() {
		t.Fatalf("lengths %d/%d, want %d", len(res.FilledElevation), len(res.LakeDepth), w.NumSamples())
	}
	for i := range res.Elevation {
		want := res.FilledElevation[i] - res.Elevation[i]
		if want < 0 {
			want = 0
		}
		if math.Abs(res.LakeDepth[i]-want) > 1e-12 {
			t.Fatalf("sample %d: LakeDepth %v, want %v", i, res.LakeDepth[i], want)
		}
	}
}

func TestFilledElevationAboveElevation(t *testing.T) {
	for _, w := range []*yaee.World{smallWorld(t), depressionWorld(t)} {
		res, err := Run(context.Background(), w, Params{K: 0, Dt: 1, Steps: 0})
		if err != nil {
			t.Fatal(err)
		}
		for i := range res.Elevation {
			if res.FilledElevation[i] < res.Elevation[i]-1e-12 {
				t.Fatalf("sample %d: FilledElevation %v < Elevation %v", i, res.FilledElevation[i], res.Elevation[i])
			}
		}
	}
}

func TestLakeDepthDepression(t *testing.T) {
	w := depressionWorld(t)
	res, err := Run(context.Background(), w, Params{K: 0, Dt: 1, Steps: 0})
	if err != nil {
		t.Fatal(err)
	}
	if res.LakeDepth[3] <= 0 {
		t.Errorf("depression floor LakeDepth = %v, want > 0", res.LakeDepth[3])
	}
	for _, i := range []int{0, 1, 2, 4} {
		if res.LakeDepth[i] != 0 {
			t.Errorf("sample %d LakeDepth = %v, want 0", i, res.LakeDepth[i])
		}
	}
}
