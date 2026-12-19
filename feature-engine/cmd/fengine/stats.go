// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"sort"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// layerStats is the review summary of one layer over the world's samples.
// The percentiles are over the samples the layer covers.
type layerStats struct {
	Feature         string  `json:"feature"`
	Weight          float64 `json:"weight"`
	CoveredFraction float64 `json:"covered_fraction"`
	MeanAbsDZKm     float64 `json:"mean_abs_dz_km"`
	P50AbsDZKm      float64 `json:"p50_abs_dz_km"`
	P90AbsDZKm      float64 `json:"p90_abs_dz_km"`
	P99AbsDZKm      float64 `json:"p99_abs_dz_km"`
	MaxAbsDZKm      float64 `json:"max_abs_dz_km"`
	AbsShare        float64 `json:"abs_share"`
}

// compositeStats summarizes the summed stack.
type compositeStats struct {
	MeanKm float64 `json:"mean_km"`
	StdKm  float64 `json:"std_km"`
	MinKm  float64 `json:"min_km"`
	P50Km  float64 `json:"p50_km"`
	P90Km  float64 `json:"p90_km"`
	P99Km  float64 `json:"p99_km"`
	MaxKm  float64 `json:"max_km"`
}

// surfaceStats summarizes the world's elevation after the stack.
type surfaceStats struct {
	MinKm float64 `json:"min_km"`
	P50Km float64 `json:"p50_km"`
	P90Km float64 `json:"p90_km"`
	P99Km float64 `json:"p99_km"`
	MaxKm float64 `json:"max_km"`
	// AboveCapFraction is the share of samples above the configured
	// maximum continental elevation. The simulation keeps elevation under
	// it; a feature stack is added on top and may cross it.
	AboveCapFraction float64 `json:"above_cap_fraction"`
}

type statsOutput struct {
	Samples   int            `json:"samples"`
	Layers    []layerStats   `json:"layers"`
	Composite compositeStats `json:"composite"`
	Surface   surfaceStats   `json:"surface"`
}

// statsCommand prints per-layer coverage and strength over the native samples.
func statsCommand(args []string) {
	fs := flag.NewFlagSet("stats", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	if *in == "" {
		fail(fmt.Errorf("stats needs -in"))
	}
	w := loadWorld(*in)
	env := loadEnv(w)
	layers, err := stack.layers(w)
	if err != nil {
		fail(err)
	}
	composer, err := fengine.Build(env, layers)
	if err != nil {
		fail(err)
	}
	out := computeStats(w, env, layers, composer)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fail(err)
	}
}

// computeStats evaluates each enabled layer and the composite at every sample.
// Sample positions are near-uniform on the sphere, so a sample share is an
// area share to the accuracy of the Fibonacci sampling.
func computeStats(w *yaee.World, env *fengine.Env, layers []fengine.Layer, composer *fengine.Composer) statsOutput {
	out := statsOutput{Samples: w.NumSamples()}
	point := fengine.Query{}
	var totalAbs float64
	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		one, err := fengine.Build(env, []fengine.Layer{layer})
		if err != nil {
			fail(err)
		}
		stat := layerStats{Feature: layer.Type, Weight: layer.Weight}
		mode, err := fengine.ParseMode(layer.Mode)
		if err != nil {
			fail(err)
		}
		attenuate := mode == fengine.ModeAttenuate
		var covered int
		abs := make([]float64, 0, w.NumSamples())
		for _, p := range w.Positions {
			point.P = p
			r := one.Evaluate(point, env)
			for _, c := range r.Contributions {
				dz := math.Abs(c.DZ)
				if attenuate {
					// Alone, an attenuate entry composes to zero; what it does
					// is cut, so report the cut share instead of a height.
					dz = layer.Weight * c.Influence
				}
				if c.Influence > 0 {
					covered++
					abs = append(abs, dz)
				}
				stat.MeanAbsDZKm += dz
				stat.MaxAbsDZKm = max(stat.MaxAbsDZKm, dz)
			}
		}
		sort.Float64s(abs)
		stat.P50AbsDZKm = percentile(abs, 0.50)
		stat.P90AbsDZKm = percentile(abs, 0.90)
		stat.P99AbsDZKm = percentile(abs, 0.99)
		stat.CoveredFraction = float64(covered) / float64(w.NumSamples())
		stat.MeanAbsDZKm /= float64(w.NumSamples())
		totalAbs += stat.MeanAbsDZKm
		out.Layers = append(out.Layers, stat)
	}
	for i := range out.Layers {
		if totalAbs > 0 {
			out.Layers[i].AbsShare = out.Layers[i].MeanAbsDZKm / totalAbs
		}
	}

	// Welford's running mean and variance of the composite.
	var count int
	var mean, m2 float64
	zs := make([]float64, 0, w.NumSamples())
	surface := make([]float64, 0, w.NumSamples())
	elevation := w.Attribute(yaee.AttrElevation)
	out.Composite.MinKm = math.Inf(1)
	out.Composite.MaxKm = math.Inf(-1)
	for i, p := range w.Positions {
		point.P = p
		z := composer.Z(point, env)
		zs = append(zs, z)
		if elevation != nil && elevation.Type == yaee.Float64 && i < len(elevation.Float64s) {
			surface = append(surface, elevation.Float64s[i]+z)
		}
		count++
		delta := z - mean
		mean += delta / float64(count)
		m2 += delta * (z - mean)
		out.Composite.MinKm = min(out.Composite.MinKm, z)
		out.Composite.MaxKm = max(out.Composite.MaxKm, z)
	}
	sort.Float64s(zs)
	out.Composite.P50Km = percentile(zs, 0.50)
	out.Composite.P90Km = percentile(zs, 0.90)
	out.Composite.P99Km = percentile(zs, 0.99)
	out.Composite.MeanKm = mean
	if count > 0 {
		out.Composite.StdKm = math.Sqrt(m2 / float64(count))
	}

	if len(surface) > 0 {
		above := 0
		for _, z := range surface {
			if z > w.Config.MaxContinentalElevation {
				above++
			}
		}
		sort.Float64s(surface)
		out.Surface = surfaceStats{
			MinKm:            surface[0],
			P50Km:            percentile(surface, 0.50),
			P90Km:            percentile(surface, 0.90),
			P99Km:            percentile(surface, 0.99),
			MaxKm:            surface[len(surface)-1],
			AboveCapFraction: float64(above) / float64(len(surface)),
		}
	}
	return out
}

// percentile returns the q-quantile of a sorted slice, q from 0 to 1, or 0
// for an empty slice.
func percentile(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	i := int(math.Round(q * float64(len(sorted)-1)))
	return sorted[i]
}
