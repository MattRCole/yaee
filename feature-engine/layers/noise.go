// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import "math"

// valueNoise is smooth 3D value noise, hashed from a seed. It is evaluated at
// points on the unit sphere, so it has no seam and no pole.
type valueNoise struct {
	seed uint64
}

// newValueNoise returns noise for the seed.
func newValueNoise(seed uint64) valueNoise { return valueNoise{seed: seed} }

// maxOctaves is the most octaves one noise sample sums.
const maxOctaves = 8

// noiseGain is the amplitude ratio of one octave to the previous.
const noiseGain = 0.5

// at returns band-limited noise in [-1, 1] at the unit direction p. Features
// are about size km across on a sphere of the given radius. Octaves whose
// feature size is below spacingKm are left out, and the rest are normalised,
// so excluding fine octaves keeps the coarse shape and its amplitude while
// finer octaves add roughness around it. The result depends only on p, size,
// spacing, and the seed, never on the sample grid.
func (v valueNoise) at(p [3]float64, radius, size, spacingKm float64) float64 {
	if !(size > 0) || !(radius > 0) {
		return 0
	}
	var sum, norm float64
	amplitude := 1.0
	for octave := 0; octave < maxOctaves; octave++ {
		octaveSize := math.Ldexp(size, -octave)
		if spacingKm > 0 && octaveSize < spacingKm {
			break
		}
		sum += amplitude * v.octave(p, radius, octaveSize, octave)
		norm += amplitude
		amplitude *= noiseGain
	}
	if norm == 0 {
		return 0
	}
	return sum / norm
}

// octave returns one octave of noise in [-1, 1].
func (v valueNoise) octave(p [3]float64, radius, size float64, octave int) float64 {
	scale := radius / size
	x, y, z := p[0]*scale, p[1]*scale, p[2]*scale
	x0, y0, z0 := math.Floor(x), math.Floor(y), math.Floor(z)
	fx, fy, fz := fade(x-x0), fade(y-y0), fade(z-z0)
	ix, iy, iz := int64(x0), int64(y0), int64(z0)
	seed := v.seed + uint64(octave)*0x9e3779b97f4a7c15

	corner := func(dx, dy, dz int64) float64 {
		return hash01(seed, ix+dx, iy+dy, iz+dz)
	}
	blend := func(a, b, t float64) float64 { return a + (b-a)*t }
	c00 := blend(corner(0, 0, 0), corner(1, 0, 0), fx)
	c10 := blend(corner(0, 1, 0), corner(1, 1, 0), fx)
	c01 := blend(corner(0, 0, 1), corner(1, 0, 1), fx)
	c11 := blend(corner(0, 1, 1), corner(1, 1, 1), fx)
	c0 := blend(c00, c10, fy)
	c1 := blend(c01, c11, fy)
	return 2*blend(c0, c1, fz) - 1
}

// fade is the smoothstep weighting of a lattice interval.
func fade(t float64) float64 { return t * t * (3 - 2*t) }

// hash01 hashes one lattice corner to [0, 1). splitmix64 mixes the seed and
// coordinates, so the result is deterministic and well spread.
func hash01(seed uint64, x, y, z int64) float64 {
	h := seed
	h ^= uint64(x) * 0x9e3779b97f4a7c15
	h = (h ^ (h >> 30)) * 0xbf58476d1ce4e5b9
	h ^= uint64(y) * 0x94d049bb133111eb
	h = (h ^ (h >> 27)) * 0xd6e8feb86659fd93
	h ^= uint64(z) * 0x9e3779b97f4a7c15
	h = (h ^ (h >> 31)) * 0xd6e8feb86659fd93
	h ^= h >> 32
	return float64(h>>11) / float64(1<<53)
}
