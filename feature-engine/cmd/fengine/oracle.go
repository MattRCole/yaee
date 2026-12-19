// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"

	"github.com/maloquacious/yaee/feature-engine"
)

// oracleCommand prints the oracle records at one point, or one set per depth
// step over a depth range.
func oracleCommand(args []string) {
	fs := flag.NewFlagSet("oracle", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	lat := fs.Float64("lat", 0, "latitude in degrees, north positive")
	lon := fs.Float64("lon", 0, "longitude in degrees, east positive")
	depth := fs.Float64("depth", 0, "first depth below the surface in km")
	depthTo := fs.Float64("depth-to", math.NaN(), "last depth in km; with -step, prints one set per step")
	step := fs.Float64("step", 0, "depth step in km")
	spacing := fs.Float64("spacing", 0, "km between queried points; 0 is the finest detail")
	class := fs.String("class", "", "only records of this class")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	if *in == "" {
		fail(fmt.Errorf("oracle needs -in"))
	}
	finite("lat", *lat)
	finite("lon", *lon)
	finite("depth", *depth)
	finite("step", *step)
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

	type depthReport struct {
		DepthKm float64          `json:"depth_km"`
		Records []fengine.Record `json:"records"`
	}
	out := struct {
		Latitude  float64       `json:"latitude_deg"`
		Longitude float64       `json:"longitude_deg"`
		SpacingKm float64       `json:"spacing_km"`
		Depths    []depthReport `json:"depths"`
	}{Latitude: *lat, Longitude: *lon, SpacingKm: *spacing}

	last := *depth
	if !math.IsNaN(*depthTo) {
		finite("depth-to", *depthTo)
		last = *depthTo
	}
	if last < *depth {
		fail(fmt.Errorf("-depth-to must not be below -depth"))
	}
	depths := []float64{*depth}
	if last > *depth {
		if !(*step > 0) {
			fail(fmt.Errorf("-step must be greater than 0 for a depth range"))
		}
		const maxDepthSteps = 10000
		count := int(math.Floor((last-*depth) / *step)) + 1
		if count > maxDepthSteps {
			fail(fmt.Errorf("a depth range of %d steps is more than the %d allowed", count, maxDepthSteps))
		}
		for i := 1; i < count; i++ {
			depths = append(depths, *depth+float64(i)**step)
		}
	}
	for _, d := range depths {
		report := composer.Info(fengine.Query{
			Point:     fengine.Point{P: direction(*lat, *lon), Depth: d},
			SpacingKm: *spacing,
		}, env)
		records := make([]fengine.Record, 0, len(report.Infos))
		for _, record := range report.Infos {
			if *class == "" || record.Class == *class {
				records = append(records, record)
			}
		}
		out.Depths = append(out.Depths, depthReport{DepthKm: d, Records: records})
	}
	encodeJSON(out)
}

// regionsCommand prints the connected regions of one potential class above a
// threshold, on a latitude/longitude raster.
func regionsCommand(args []string) {
	fs := flag.NewFlagSet("regions", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	class := fs.String("class", "", "potential class to map (required)")
	threshold := fs.Float64("threshold", 0.5, "least potential a cell needs")
	spacing := fs.Float64("spacing", 0, "raster cell spacing in km; 0 uses the mean sample spacing")
	depth := fs.Float64("depth", 0, "depth below the surface in km")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	if *in == "" || *class == "" {
		fail(fmt.Errorf("regions needs -in and -class"))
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
	spacingKm := *spacing
	if !(spacingKm > 0) {
		spacingKm = env.MeanSpacingKm()
	}
	raster := fengine.NewRaster(spacingKm, env.Radius())
	regions := fengine.Regions(raster, env.Radius(), *class, *threshold, func(p [3]float64) float64 {
		report := composer.Info(fengine.Query{Point: fengine.Point{P: p, Depth: *depth}}, env)
		best := 0.0
		for _, record := range report.Infos {
			if record.Class == *class && record.Kind == fengine.Potential {
				best = max(best, record.Value)
			}
		}
		return best
	})
	if regions == nil {
		regions = []fengine.Region{}
	}
	out := struct {
		Class     string           `json:"class"`
		Threshold float64          `json:"threshold"`
		SpacingKm float64          `json:"spacing_km"`
		DepthKm   float64          `json:"depth_km"`
		Regions   []fengine.Region `json:"regions"`
	}{Class: *class, Threshold: *threshold, SpacingKm: spacingKm, DepthKm: *depth, Regions: regions}
	encodeJSON(out)
}

// encodeJSON writes v to standard output, indented.
func encodeJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fail(err)
	}
}
