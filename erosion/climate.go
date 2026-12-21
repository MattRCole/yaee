// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
)

// Names of the attributes that Climate.AddTo writes.
const (
	// AttrTemperature is the mean surface temperature in °C.
	AttrTemperature = "temperature_c"
	// AttrPrecipitation is the relative annual precipitation, in arbitrary
	// units: only its variation matters.
	AttrPrecipitation = "precipitation"
	// AttrRunoff is precipitation divided by its mean over land, so land
	// runoff averages 1. It is the multiplier StreamPower takes.
	AttrRunoff = "runoff"
	// AttrRainShadow is how strongly descending air dried the sample, from 0
	// (none) to 1 (fully dried).
	AttrRainShadow = "rain_shadow"
)

// ClimateParams configures AnalyticClimate. The zero value is not useful;
// start from DefaultClimateParams.
type ClimateParams struct {
	// EquatorTemperature is the sea-level temperature at the equator, in °C.
	EquatorTemperature float64
	// PolarCooling is how much colder the poles are than the equator, in °C.
	PolarCooling float64
	// LapseRate is the fall in temperature with height, in °C/km.
	LapseRate float64

	// BaseRain is the relative precipitation of the equatorial band.
	BaseRain float64
	// StormRain is the relative precipitation added in the mid-latitude
	// storm belt.
	StormRain float64
	// MinRain is the relative precipitation everywhere else.
	MinRain float64
	// ItczWidth is the width of the equatorial rain band, in degrees.
	ItczWidth float64
	// StormWidth is the width of the mid-latitude storm belt, in degrees.
	StormWidth float64

	// MoistureScale is the distance over which air loses its coastal
	// moisture inland, in km.
	MoistureScale float64
	// OrographicGain is how much rain one km of upslope adds, relative to the
	// moisture carried.
	OrographicGain float64
	// ShadowScale is how fast descending air dries, in km of elevation.
	ShadowScale float64
	// WindSteps is how many samples upwind the rain shadow is traced.
	WindSteps int
}

// DefaultClimateParams returns a first-cut Earth-like climate.
func DefaultClimateParams() ClimateParams {
	return ClimateParams{
		EquatorTemperature: 30,
		PolarCooling:       55,
		LapseRate:          6.5,

		BaseRain:   1,
		StormRain:  0.6,
		MinRain:    0.15,
		ItczWidth:  12,
		StormWidth: 15,

		MoistureScale:  1500,
		OrographicGain: 2,
		ShadowScale:    1,
		WindSteps:      4,
	}
}

// Climate is the analytic climate of a world, one value per sample.
type Climate struct {
	// Temperature is the mean surface temperature, in °C.
	Temperature []float64
	// Precipitation is relative annual precipitation.
	Precipitation []float64
	// Runoff is precipitation divided by its mean over land.
	Runoff []float64
	// RainShadow is the share of moisture lost to descending air upwind,
	// from 0 to 1.
	RainShadow []float64
}

// AddTo writes the climate into w as attributes, replacing them if they are
// already present.
func (c *Climate) AddTo(w *yaee.World) {
	SetFloat64Attribute(w, AttrTemperature, "°C", c.Temperature)
	SetFloat64Attribute(w, AttrPrecipitation, "", c.Precipitation)
	SetFloat64Attribute(w, AttrRunoff, "", c.Runoff)
	SetFloat64Attribute(w, AttrRainShadow, "", c.RainShadow)
}

// AnalyticClimate computes a simple, deterministic climate from a world's
// geometry:
//
//   - temperature falls with the square of the sine of latitude and with height,
//     at the lapse rate;
//   - precipitation has an equatorial band, a mid-latitude storm belt, and a
//     minimum between them;
//   - air loses moisture inland from the coast;
//   - rising air rains, and descending air dries, traced a few samples upwind.
//
// It is a first-cut model for making erosion vary across a world, not a
// climate simulation. A later GCM can replace it behind the same attributes.
func AnalyticClimate(w *yaee.World, p ClimateParams) (*Climate, error) {
	elev := w.Attribute(yaee.AttrElevation)
	if elev == nil || elev.Type != yaee.Float64 || elev.Components != 1 || len(elev.Float64s) != w.NumSamples() {
		return nil, fmt.Errorf("erosion: world has no usable %q attribute", yaee.AttrElevation)
	}
	mesh, err := NewMesh(w)
	if err != nil {
		return nil, err
	}
	z := elev.Float64s
	n := len(z)
	dist := distanceToSea(mesh, z)

	c := &Climate{
		Temperature:   make([]float64, n),
		Precipitation: make([]float64, n),
		Runoff:        make([]float64, n),
		RainShadow:    make([]float64, n),
	}
	for i := 0; i < n; i++ {
		pos := w.Positions[i]
		lat := math.Asin(clamp(pos[2], -1, 1)) * 180 / math.Pi

		c.Temperature[i] = p.EquatorTemperature - p.PolarCooling*pos[2]*pos[2] - p.LapseRate*math.Max(z[i], 0)

		base := p.MinRain +
			p.BaseRain*gaussian(lat, p.ItczWidth) +
			p.StormRain*gaussian(math.Abs(lat)-45, p.StormWidth)
		moisture := math.Exp(-dist[i] / p.MoistureScale)
		precip := base * moisture

		wind := prevailingWind(pos)
		cur := int32(i)
		shadow := 0.0
		for step := 0; step < p.WindSteps; step++ {
			next := upwind(mesh, w.Positions, cur, wind)
			if next < 0 {
				break
			}
			drop := z[cur] - z[next]
			if drop > 0 {
				rain := moisture * drop * p.OrographicGain
				precip += rain
				moisture *= math.Exp(-rain / p.ShadowScale)
			} else {
				moisture *= math.Exp(drop / p.ShadowScale)
				shadow += -drop
			}
			cur = next
		}
		c.Precipitation[i] = precip
		c.RainShadow[i] = 1 - math.Exp(-shadow/p.ShadowScale)
	}

	// Normalize runoff over land, where it is used.
	sum, count := 0.0, 0
	for i, v := range c.Precipitation {
		if z[i] > 0 {
			sum += v
			count++
		}
	}
	mean := 1.0
	if count > 0 && sum > 0 {
		mean = sum / float64(count)
	}
	for i, v := range c.Precipitation {
		c.Runoff[i] = v / mean
	}
	return c, nil
}

// distanceToSea returns each sample's distance in km to the nearest sample at
// or below sea level, or 0 along that coast. Samples that cannot reach one get
// the greatest distance found.
func distanceToSea(m *Mesh, z []float64) []float64 {
	n := len(z)
	dist := make([]float64, n)
	queue := make([]int32, 0, n)
	for i := range dist {
		dist[i] = math.Inf(1)
	}
	for i, v := range z {
		if v <= 0 {
			dist[i] = 0
			queue = append(queue, int32(i))
		}
	}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		for k := m.Offsets[i]; k < m.Offsets[i+1]; k++ {
			j := m.Neighbours[k]
			if math.IsInf(dist[j], 1) {
				dist[j] = dist[i] + m.Lengths[k]
				queue = append(queue, j)
			}
		}
	}
	greatest := 0.0
	for _, d := range dist {
		if !math.IsInf(d, 0) && d > greatest {
			greatest = d
		}
	}
	for i := range dist {
		if math.IsInf(dist[i], 0) {
			dist[i] = greatest
		}
	}
	return dist
}

// prevailingWind returns the unit surface wind at pos: easterly trades in the
// tropics, westerlies in the mid-latitudes, and easterlies near the poles.
func prevailingWind(pos [3]float64) [3]float64 {
	lat := math.Asin(clamp(pos[2], -1, 1)) * 180 / math.Pi
	east := [3]float64{-pos[1], pos[0], 0}
	if norm := math.Hypot(east[0], east[1]); norm > 1e-9 {
		east = [3]float64{east[0] / norm, east[1] / norm, 0}
	} else {
		east = [3]float64{1, 0, 0}
	}
	north := cross(pos, east)

	var u, v float64
	switch abs := math.Abs(lat); {
	case abs <= 30:
		u = -1
		switch {
		case lat > 0:
			v = -0.3
		case lat < 0:
			v = 0.3
		}
	case abs <= 60:
		u = 1
	default:
		u = -0.5
	}
	wind := [3]float64{
		u*east[0] + v*north[0],
		u*east[1] + v*north[1],
		u*east[2] + v*north[2],
	}
	return normalize(wind)
}

// upwind returns the neighbour of i most in the wind's direction, or -1 if
// none is upwind.
func upwind(m *Mesh, positions [][3]float64, i int32, wind [3]float64) int32 {
	best, bestDot := int32(-1), 0.1
	pi := positions[i]
	for k := m.Offsets[i]; k < m.Offsets[i+1]; k++ {
		j := m.Neighbours[k]
		d := [3]float64{positions[j][0] - pi[0], positions[j][1] - pi[1], positions[j][2] - pi[2]}
		radial := dot(d, pi)
		d = [3]float64{d[0] - radial*pi[0], d[1] - radial*pi[1], d[2] - radial*pi[2]}
		if norm := length(d); norm > 0 {
			d = [3]float64{d[0] / norm, d[1] / norm, d[2] / norm}
		}
		if s := -dot(d, wind); s > bestDot {
			best, bestDot = j, s
		}
	}
	return best
}

func gaussian(x, width float64) float64 {
	return math.Exp(-(x * x) / (width * width))
}

func dot(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func clamp(v, low, high float64) float64 { return math.Max(low, math.Min(high, v)) }

func length(v [3]float64) float64 { return math.Sqrt(dot(v, v)) }

func normalize(v [3]float64) [3]float64 {
	if n := length(v); n > 0 {
		return [3]float64{v[0] / n, v[1] / n, v[2] / n}
	}
	return v
}

func cross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
