// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"math"
	"runtime"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// parallelWorld generates a world large enough to exercise the shared
// contexts and the kd-trees, but far smaller than the target scale.
func parallelWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 1000
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

// parallelStack is a spread of layer kinds: shared front, boundary, and
// continent contexts, a filter, a path, and an information-only layer.
var parallelStack = []fengine.Layer{
	{Type: AndeanBelt, Enabled: true, Weight: 1, Seed: 1},
	{Type: OceanRidge, Enabled: true, Weight: 1, Seed: 2},
	{Type: RiftRelief, Enabled: true, Weight: 0.7, Seed: 3},
	{Type: ArcVolcanoes, Enabled: true, Weight: 1, Seed: 4},
	{Type: TransformFabric, Enabled: true, Weight: 0.5, Seed: 5},
	{Type: Trench, Enabled: true, Weight: 1, Seed: 6},
	{Type: Forearc, Enabled: true, Weight: 1, Seed: 7},
	{Type: FoldBelt, Enabled: true, Weight: 1, Seed: 8},
	{Type: IntracratonicBasin, Enabled: true, Weight: 1, Seed: 9},
	{Type: ForelandBasin, Enabled: true, Weight: 1, Seed: 10},
	{Type: NormalFault, Enabled: true, Weight: 1, Seed: 11},
	{Type: OreSystem, Enabled: true, Weight: 1, Seed: 12},
	{Type: FissureVolcanism, Enabled: true, Weight: 0.8, Seed: 13},
	{Type: AccretionaryPrism, Enabled: true, Weight: 1, Seed: 14},
}

// TestBuildParallelMatchesSequential builds the same stack with one
// processor and with many, then compares the composed output bit for bit.
// Build runs the constructors concurrently; this proves that changes nothing.
func TestBuildParallelMatchesSequential(t *testing.T) {
	w := parallelWorld(t)
	build := func(procs int) (*fengine.Env, *fengine.Composer) {
		t.Helper()
		old := runtime.GOMAXPROCS(procs)
		defer runtime.GOMAXPROCS(old)
		env, err := fengine.NewEnv(w)
		if err != nil {
			t.Fatal(err)
		}
		composer, err := fengine.Build(env, parallelStack)
		if err != nil {
			t.Fatal(err)
		}
		return env, composer
	}
	oneEnv, one := build(1)
	manyEnv, many := build(8)
	if one.Len() != many.Len() || one.Len() != len(parallelStack) {
		t.Fatalf("entries: one processor %d, many %d, want %d", one.Len(), many.Len(), len(parallelStack))
	}

	// Every sample position, then points between them, so the queries land on
	// vertices, edges, and triangle interiors.
	points := append([][3]float64(nil), w.Positions...)
	for i := 0; i+1 < len(w.Positions); i += 2 {
		a, b := w.Positions[i], w.Positions[i+1]
		points = append(points, normalizeVec([3]float64{a[0] + b[0], a[1] + b[1], a[2] + b[2]}))
	}
	for _, p := range points {
		q := fengine.Query{Point: fengine.Point{P: p}}
		got, want := many.Evaluate(q, manyEnv), one.Evaluate(q, oneEnv)
		if math.Float64bits(got.Z) != math.Float64bits(want.Z) {
			t.Fatalf("at %v: many processors gave Z %v, one gave %v", p, got.Z, want.Z)
		}
		if len(got.Contributions) != len(want.Contributions) {
			t.Fatalf("at %v: many processors gave %d contributions, one gave %d", p, len(got.Contributions), len(want.Contributions))
		}
		for k := range got.Contributions {
			g, w := got.Contributions[k], want.Contributions[k]
			if g.Feature != w.Feature || g.Mode != w.Mode ||
				math.Float64bits(g.Weight) != math.Float64bits(w.Weight) ||
				math.Float64bits(g.DZ) != math.Float64bits(w.DZ) ||
				math.Float64bits(g.Influence) != math.Float64bits(w.Influence) {
				t.Fatalf("at %v: contribution %d differs: many %+v, one %+v", p, k, g, w)
			}
		}
	}
}
