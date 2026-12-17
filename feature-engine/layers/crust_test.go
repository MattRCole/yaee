// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"math"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// TestLevelLoops: the halfway contour of the x coordinate is the great circle
// x = 0, as closed unit-length loops.
func TestLevelLoops(t *testing.T) {
	w := tinyWorld(t)
	scalar := make([]float64, w.NumSamples())
	for i, p := range w.Positions {
		scalar[i] = p[0]
	}
	loops := levelLoops(w, scalar, 0)
	if len(loops) == 0 {
		t.Fatal("no loop at the x = 0 level")
	}
	for _, loop := range loops {
		if len(loop) < 3 {
			t.Errorf("a loop has %d points", len(loop))
		}
		for _, p := range loop {
			if math.Abs(lengthVec(p)-1) > 1e-12 {
				t.Errorf("point %v is not unit length", p)
			}
			if math.Abs(p[0]) > 1e-12 {
				t.Errorf("point %v is not on x = 0", p)
			}
		}
	}
}

// TestContinentContext: the margin is positive inside continental crust and
// negative outside it.
func TestContinentContext(t *testing.T) {
	// The smallest world has six samples, where one averaging pass already
	// flattens the crust share to a half; use a small but real sphere.
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 3000
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Give half the samples continental crust so a margin exists.
	crust := w.Attribute(yaee.AttrCrustType)
	for i := range crust.Uint8s {
		if i < len(crust.Uint8s)/2 {
			crust.Uint8s[i] = yaee.CrustContinental
		} else {
			crust.Uint8s[i] = yaee.CrustOceanic
		}
	}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	context, err := newContinentContext(env, 3, pathContextParams{DenseKm: 20, SmoothKm: 40}, 3)
	if err != nil {
		t.Fatal(err)
	}
	inside, outside := -1, -1
	for i, value := range context.field {
		if value > 0.55 {
			inside = i
		}
		if value < 0.45 {
			outside = i
		}
	}
	if inside < 0 || outside < 0 {
		t.Fatalf("the smoothed field has no clearly continental or oceanic sample: inside %d, outside %d", inside, outside)
	}
	if got := context.distance(w.Positions[inside]); !(got > 0) {
		t.Errorf("distance inside a continent = %v, want positive", got)
	}
	if got := context.distance(w.Positions[outside]); !(got < 0) {
		t.Errorf("distance in the ocean = %v, want negative", got)
	}
}
