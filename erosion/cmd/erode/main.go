// SPDX-License-Identifier: AGPL-3.0-or-later

// Command erode reads a yaee datafile, erodes its land, and writes a new
// datafile with the erosion attributes added.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/erosion"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	in := flag.String("in", "", "input yaee datafile (required)")
	out := flag.String("out", "", "output yaee datafile (required)")
	k := flag.Float64("k", 0.001, "stream-power erodibility")
	m := flag.Float64("m", 0.5, "drainage-area exponent")
	uplift := flag.Float64("uplift", 0, "rock uplift rate, km/My")
	dt := flag.Float64("dt", 2, "time step, My")
	steps := flag.Int("steps", 100, "number of erosion steps")
	diffusion := flag.Float64("diffusion", 0, "hillslope diffusivity, km²/My; 0 disables it")
	soilDiffusion := flag.Float64("soil-diffusion", 0, "saturated soil diffusivity, km²/My; 0 disables soil transport")
	soilDecayDepth := flag.Float64("soil-decay-depth", 0.5, "soil depth at which transport is 63% saturated, km")
	soilProduction := flag.Float64("soil-production", 0, "bare-bedrock soil production, km/My; 0 disables it")
	transportLength := flag.Float64("transport-length", 0, "distance over which a sediment pulse settles, km; 0 disables deposition")
	runoffAttr := flag.String("runoff-attribute", "", "per-sample float64 attribute that multiplies drainage area to give discharge")
	heightAttr := flag.String("height-attribute", "", "per-sample float64 attribute to erode; default elevation")
	upliftAttr := flag.String("uplift-attribute", "", "per-sample float64 uplift attribute, km/My, used instead of -uplift")
	upliftScale := flag.Float64("uplift-scale", 1, "multiplier on -uplift-attribute")
	climate := flag.Bool("climate", false, "compute the analytic climate, write its attributes, and use its runoff instead of -runoff-attribute")
	orographicGain := flag.Float64("orographic-gain", erosion.DefaultClimateParams().OrographicGain, "rain added per km of upslope, relative to carried moisture")
	moistureScale := flag.Float64("moisture-scale", erosion.DefaultClimateParams().MoistureScale, "distance over which coastal moisture is lost inland, km")
	rockIgneous := flag.Float64("rock-igneous", 1, "erodibility factor for igneous rock")
	rockMetamorphic := flag.Float64("rock-metamorphic", 1, "erodibility factor for metamorphic rock")
	rockSedimentary := flag.Float64("rock-sedimentary", 1, "erodibility factor for sedimentary rock")
	flag.Parse()
	if *in == "" || *out == "" {
		flag.Usage()
		return fmt.Errorf("erode: -in and -out are required")
	}

	f, err := os.Open(*in)
	if err != nil {
		return err
	}
	defer f.Close()
	w, err := yaee.Read(f)
	if err != nil {
		return err
	}

	runoffAttribute := *runoffAttr
	if *climate {
		params := erosion.DefaultClimateParams()
		params.OrographicGain = *orographicGain
		params.MoistureScale = *moistureScale
		c, err := erosion.AnalyticClimate(w, params)
		if err != nil {
			return err
		}
		c.AddTo(w)
		runoffAttribute = erosion.AttrRunoff
	}

	res, err := erosion.Run(context.Background(), w, erosion.Params{
		K: *k, M: *m, Uplift: *uplift, Dt: *dt, Steps: *steps,
		Diffusion:   *diffusion,
		RockFactors: []float64{1, *rockIgneous, *rockMetamorphic, *rockSedimentary},

		SoilDiffusion:  *soilDiffusion,
		SoilDecayDepth: *soilDecayDepth,
		SoilProduction: *soilProduction,

		RunoffAttribute: runoffAttribute,
		TransportLength: *transportLength,

		HeightAttribute: *heightAttr,
		UpliftAttribute: *upliftAttr,
		UpliftScale:     *upliftScale,
	})
	if err != nil {
		return err
	}
	res.AddTo(w)

	g, err := os.Create(*out)
	if err != nil {
		return err
	}
	if err := yaee.Write(g, w); err != nil {
		g.Close()
		return err
	}
	return g.Close()
}
