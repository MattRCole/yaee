// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// benchWorld loads the full-scale world in tmp, for measuring lookups.
func benchWorld(b *testing.B) *fengine.Env {
	b.Helper()
	f, err := os.Open("../../tmp/world-25km-v4.yaee")
	if err != nil {
		b.Skipf("no full-scale world: %v", err)
	}
	defer f.Close()
	w, err := yaee.Read(f)
	if err != nil {
		b.Fatal(err)
	}
	env, err := fengine.NewEnv(w)
	if err != nil {
		b.Fatal(err)
	}
	return env
}

// benchStack lists every registered layer at its defaults, to measure how
// the cost of building a stack grows with its length.
var benchStack = []fengine.Layer{
	{Type: AndeanBelt, Enabled: true, Weight: 1, Seed: 1},
	{Type: HimalayanBelt, Enabled: true, Weight: 1, Seed: 2},
	{Type: OceanRidge, Enabled: true, Weight: 1, Seed: 3},
	{Type: CollisionBelt, Enabled: true, Weight: 1, Seed: 4},
	{Type: RiftRelief, Enabled: true, Weight: 1, Seed: 5},
	{Type: ArcVolcanoes, Enabled: true, Weight: 1, Seed: 6},
	{Type: FloodBasalt, Enabled: true, Weight: 1, Seed: 7},
	{Type: TransformFabric, Enabled: true, Weight: 1, Seed: 8},
	{Type: IntracratonicBasin, Enabled: true, Weight: 1, Seed: 9},
}

func BenchmarkBuildOneLayer(b *testing.B) {
	env := benchWorld(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := fengine.Build(env, benchStack[:1]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBuildStack(b *testing.B) {
	env := benchWorld(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := fengine.Build(env, benchStack); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSampleWeightsAtSamples(b *testing.B) {
	env := benchWorld(b)
	n := len(env.World.Positions)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		env.SampleWeights(env.World.Positions[i%n])
	}
}

// benchDefaultLayers lists every registered layer at its defaults, the shape
// of the default stack, to measure the full query cost. It is a function, not
// a variable: package variables initialize before the init functions that
// register the layers.
func benchDefaultLayers() []fengine.Layer {
	layers := make([]fengine.Layer, 0, len(fengine.Types()))
	for i, name := range fengine.Types() {
		layers = append(layers, fengine.Layer{Type: name, Enabled: true, Weight: 1, Seed: uint64(i)})
	}
	return layers
}

func BenchmarkEachLayer(b *testing.B) {
	env := benchWorld(b)
	points := randomPoints(256)
	for _, layer := range benchDefaultLayers() {
		b.Run(layer.Type, func(b *testing.B) {
			composer, err := fengine.Build(env, []fengine.Layer{layer})
			if err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				composer.Z(fengine.Query{Point: fengine.Point{P: points[i%len(points)]}}, env)
			}
		})
	}
}

func BenchmarkQueryDefaultStack(b *testing.B) {
	env := benchWorld(b)
	composer, err := fengine.Build(env, benchDefaultLayers())
	if err != nil {
		b.Fatal(err)
	}
	points := randomPoints(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		q := fengine.Query{Point: fengine.Point{P: points[i%len(points)]}}
		composer.Z(q, env)
	}
}

// randomPoints returns n deterministic, uniformly spread unit directions.
func randomPoints(n int) [][3]float64 {
	rng := rand.New(rand.NewPCG(1, 2))
	points := make([][3]float64, n)
	for i := range points {
		z := 1 - 2*rng.Float64()
		r := math.Sqrt(max(0, 1-z*z))
		sin, cos := math.Sincos(2 * math.Pi * rng.Float64())
		points[i] = [3]float64{r * cos, r * sin, z}
	}
	return points
}

func BenchmarkSampleWeightsRandom(b *testing.B) {
	env := benchWorld(b)
	points := randomPoints(1024)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		env.SampleWeights(points[i%len(points)])
	}
}

// BenchmarkQueryStack measures one composed query of the nine-layer stack at
// several spacings. A coarser spacing includes fewer features by band.
func BenchmarkQueryStack(b *testing.B) {
	env := benchWorld(b)
	composer, err := fengine.Build(env, benchStack)
	if err != nil {
		b.Fatal(err)
	}
	points := randomPoints(1024)
	for _, spacing := range []float64{0, 25, 100, 400} {
		b.Run(fmt.Sprintf("spacing_%g", spacing), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				q := fengine.Query{Point: fengine.Point{P: points[i%len(points)]}, SpacingKm: spacing}
				composer.Z(q, env)
			}
		})
	}
}
