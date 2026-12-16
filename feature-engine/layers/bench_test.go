// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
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

func BenchmarkSampleWeightsAtSamples(b *testing.B) {
	env := benchWorld(b)
	n := len(env.World.Positions)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		env.SampleWeights(env.World.Positions[i%n])
	}
}

func BenchmarkSampleWeightsRandom(b *testing.B) {
	env := benchWorld(b)
	rng := rand.New(rand.NewPCG(1, 2))
	points := make([][3]float64, 1024)
	for i := range points {
		z := 1 - 2*rng.Float64()
		r := math.Sqrt(max(0, 1-z*z))
		sin, cos := math.Sincos(2 * math.Pi * rng.Float64())
		points[i] = [3]float64{r * cos, r * sin, z}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		env.SampleWeights(points[i%len(points)])
	}
}
