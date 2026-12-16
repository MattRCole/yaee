// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// layerStats is the review summary of one layer over the world's samples.
type layerStats struct {
	Feature         string  `json:"feature"`
	Weight          float64 `json:"weight"`
	CoveredFraction float64 `json:"covered_fraction"`
	MeanAbsDZKm     float64 `json:"mean_abs_dz_km"`
	MaxAbsDZKm      float64 `json:"max_abs_dz_km"`
	AbsShare        float64 `json:"abs_share"`
}

// compositeStats summarizes the summed stack.
type compositeStats struct {
	MeanKm float64 `json:"mean_km"`
	StdKm  float64 `json:"std_km"`
	MinKm  float64 `json:"min_km"`
	MaxKm  float64 `json:"max_km"`
}

type statsOutput struct {
	Samples   int            `json:"samples"`
	Layers    []layerStats   `json:"layers"`
	Composite compositeStats `json:"composite"`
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
		var covered int
		for _, p := range w.Positions {
			point.P = p
			r := one.Evaluate(point, env)
			for _, c := range r.Contributions {
				if c.Influence > 0 {
					covered++
				}
				dz := math.Abs(c.DZ)
				stat.MeanAbsDZKm += dz
				stat.MaxAbsDZKm = max(stat.MaxAbsDZKm, dz)
			}
		}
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
	out.Composite.MinKm = math.Inf(1)
	out.Composite.MaxKm = math.Inf(-1)
	for _, p := range w.Positions {
		point.P = p
		z := composer.Z(point, env)
		count++
		delta := z - mean
		mean += delta / float64(count)
		m2 += delta * (z - mean)
		out.Composite.MinKm = min(out.Composite.MinKm, z)
		out.Composite.MaxKm = max(out.Composite.MaxKm, z)
	}
	out.Composite.MeanKm = mean
	if count > 0 {
		out.Composite.StdKm = math.Sqrt(m2 / float64(count))
	}
	return out
}
