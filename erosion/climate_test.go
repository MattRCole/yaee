// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"math"
	"testing"

	"github.com/mattrcole/yaee"
)

func TestAnalyticClimateDeterministic(t *testing.T) {
	w := smallWorld(t)
	a, err := AnalyticClimate(w, DefaultClimateParams())
	if err != nil {
		t.Fatal(err)
	}
	b, err := AnalyticClimate(w, DefaultClimateParams())
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.Temperature {
		if a.Temperature[i] != b.Temperature[i] ||
			a.Precipitation[i] != b.Precipitation[i] ||
			a.Runoff[i] != b.Runoff[i] ||
			a.RainShadow[i] != b.RainShadow[i] {
			t.Fatalf("sample %d differs between runs", i)
		}
	}
}

func TestClimateRunoffMeanOverLandIsOne(t *testing.T) {
	w := smallWorld(t)
	c, err := AnalyticClimate(w, DefaultClimateParams())
	if err != nil {
		t.Fatal(err)
	}
	z := w.Attribute(yaee.AttrElevation).Float64s
	sum, count := 0.0, 0
	for i, v := range c.Runoff {
		if z[i] > 0 {
			sum += v
			count++
		}
	}
	if count == 0 {
		t.Fatal("the world has no land")
	}
	if mean := sum / float64(count); math.Abs(mean-1) > 1e-12 {
		t.Errorf("mean land runoff = %v, want 1", mean)
	}
}

func TestClimateTemperatureFallsWithLatitude(t *testing.T) {
	w := smallWorld(t)
	c, err := AnalyticClimate(w, DefaultClimateParams())
	if err != nil {
		t.Fatal(err)
	}
	var low, lowN, high, highN float64
	for i, p := range w.Positions {
		switch {
		case math.Abs(p[2]) < 0.2:
			low += c.Temperature[i]
			lowN++
		case math.Abs(p[2]) > 0.8:
			high += c.Temperature[i]
			highN++
		}
	}
	if lowN == 0 || highN == 0 {
		t.Fatal("no samples in both latitude bands")
	}
	if low/lowN <= high/highN {
		t.Errorf("mean temperature %v near the equator, %v near the poles; want the equator warmer", low/lowN, high/highN)
	}
}

func TestClimateRainShadowRange(t *testing.T) {
	w := smallWorld(t)
	c, err := AnalyticClimate(w, DefaultClimateParams())
	if err != nil {
		t.Fatal(err)
	}
	positive := false
	for i, v := range c.RainShadow {
		if v < 0 || v > 1 || math.IsNaN(v) {
			t.Fatalf("rain shadow %d = %v, want 0 to 1", i, v)
		}
		if v > 0 {
			positive = true
		}
	}
	if !positive {
		t.Error("no sample has a rain shadow")
	}
}

func TestPrevailingWindDirection(t *testing.T) {
	equator := [3]float64{1, 0, 0}
	if w := prevailingWind(equator); dot(w, [3]float64{0, 1, 0}) >= 0 {
		t.Errorf("equatorial wind %v is not easterly", w)
	}
	const s = math.Sqrt2 / 2
	mid := [3]float64{s, 0, s}
	if w := prevailingWind(mid); dot(w, [3]float64{0, 1, 0}) <= 0 {
		t.Errorf("mid-latitude wind %v is not westerly", w)
	}
}

func TestUpwindFollowsWind(t *testing.T) {
	m := chainMesh(5)
	positions := make([][3]float64, 5)
	for i := range positions {
		a := float64(i) * 0.1
		positions[i] = [3]float64{math.Cos(a), math.Sin(a), 0}
	}
	// The wind at the equator blows west, so the upwind neighbour of a
	// sample is the one further east.
	if got := upwind(m, positions, 1, prevailingWind(positions[1])); got != 2 {
		t.Errorf("upwind(1) = %d, want 2", got)
	}
}
