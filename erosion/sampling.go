// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"math"
	"math/rand/v2"

	"github.com/mattrcole/yaee/internal/core/sphere"
)

// Jitter RNG streams. Each candidate set gets its own stream so that changing
// one set (for example, enabling the coast buffer) does not move the others.
const (
	domainJitterLandStream  uint64 = 1
	domainJitterCoastStream uint64 = 2
	domainJitterOceanStream uint64 = 3
)

// domainJitterRand returns the deterministic random stream for one domain
// candidate set. seed is the effective domain seed and stream names the set.
func domainJitterRand(seed, stream uint64) *rand.Rand {
	a := mix64(seed ^ (stream * 0x9e3779b97f4a7c15))
	b := mix64(a ^ 0xd1b54a32d192ed03)
	return rand.New(rand.NewPCG(a, b))
}

// mix64 is the SplitMix64 finalizer.
func mix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// jitteredFibonacciPoint returns sample i of an n-sample spherical Fibonacci
// point set displaced by a random offset in the tangent plane. The offset has
// great-circle length at most jitterRadius radians, uniformly distributed over
// a disk of that radius, drawn from rng. With jitterRadius <= 0 it returns the
// exact Fibonacci point and draws nothing.
func jitteredFibonacciPoint(i, n int, jitterRadius float64, rng *rand.Rand) sphere.Vec {
	p := sphere.FibonacciPoint(i, n)
	if jitterRadius <= 0 {
		return p
	}
	ref := sphere.Vec{X: 0, Y: 0, Z: 1}
	if math.Abs(p.Z) > 0.9 {
		ref = sphere.Vec{X: 1, Y: 0, Z: 0}
	}
	t1 := ref.Tangent(p).Normalize()
	t2 := p.Cross(t1)
	r := jitterRadius * math.Sqrt(rng.Float64())
	theta := 2 * math.Pi * rng.Float64()
	sinR, cosR := math.Sincos(r)
	sinTheta, cosTheta := math.Sincos(theta)
	dir := t1.Scale(cosTheta).Add(t2.Scale(sinTheta))
	q := p.Scale(cosR).Add(dir.Scale(sinR))
	return q.Normalize()
}
