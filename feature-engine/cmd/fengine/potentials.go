// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/mattrcole/yaee/feature-engine"
)

// potentialRegions is one class at one depth and its regions.
type potentialRegions struct {
	Class   string           `json:"class"`
	DepthKm float64          `json:"depth_km"`
	Regions []fengine.Region `json:"regions"`
}

// report is the JSON body of the potentials command.
type report struct {
	SpacingKm float64            `json:"spacing_km"`
	Threshold float64            `json:"threshold"`
	DepthsKm  []float64          `json:"depths_km"`
	Records   []potentialRegions `json:"records"`
}

// potentialsCommand writes the oracle's potential regions, per class and
// depth, as JSON: the downstream handoff to the simulation module.
func potentialsCommand(args []string) {
	fs := flag.NewFlagSet("potentials", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	out := fs.String("out", "", "write the JSON to this file instead of standard output")
	spacing := fs.Float64("spacing", 0, "raster cell spacing in km; 0 uses the mean sample spacing")
	threshold := fs.Float64("threshold", 0.5, "least potential a cell needs")
	depthsFlag := fs.String("depths", "0,2,5", "comma-separated depths in km")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	if *in == "" {
		fail(fmt.Errorf("potentials needs -in"))
	}
	depths, err := parseDepths(*depthsFlag)
	if err != nil {
		fail(err)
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
	classes := classesOf(composer)
	if len(classes) == 0 {
		fail(fmt.Errorf("the stack has no oracle classes"))
	}
	classAt := make(map[string]int, len(classes))
	for i, name := range classes {
		classAt[name] = i
	}
	spacingKm := *spacing
	if !(spacingKm > 0) {
		spacingKm = env.MeanSpacingKm()
	}
	raster := fengine.NewRaster(spacingKm, env.Radius())
	result := report{SpacingKm: spacingKm, Threshold: *threshold, DepthsKm: depths}

	cells := raster.Cells()
	values := make([][]float64, len(classes))
	for i := range values {
		values[i] = make([]float64, cells)
	}
	for _, depth := range depths {
		for i := range values {
			clear(values[i])
		}
		for cell := range cells {
			lat, lon := raster.Centre(cell)
			query := fengine.Query{Point: fengine.Point{P: direction(lat, lon), Depth: depth}}
			for _, record := range composer.Info(query, env).Infos {
				if record.Kind != fengine.Potential {
					continue
				}
				at, ok := classAt[record.Class]
				if !ok {
					continue
				}
				values[at][cell] = max(values[at][cell], record.Value)
			}
		}
		for i, class := range classes {
			result.Records = append(result.Records, potentialRegions{
				Class:   class,
				DepthKm: depth,
				Regions: fengine.RegionsOf(raster, env.Radius(), class, *threshold, values[i]),
			})
		}
	}
	writeJSON(*out, result)
}

// parseDepths reads a comma-separated list of depths in km.
func parseDepths(text string) ([]float64, error) {
	var depths []float64
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		value, err := strconv.ParseFloat(part, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
			return nil, fmt.Errorf("depth %q must be a number at least 0", part)
		}
		depths = append(depths, value)
	}
	if len(depths) == 0 {
		return nil, fmt.Errorf("no depths given")
	}
	return depths, nil
}

// classesOf returns the oracle classes of every layer in the stack, in stack
// order and without duplicates.
func classesOf(c *fengine.Composer) []string {
	var classes []string
	seen := make(map[string]bool)
	for _, entry := range c.Entries() {
		named, ok := entry.Feature.(fengine.ClassFeature)
		if !ok {
			continue
		}
		for _, name := range named.Classes() {
			if seen[name] {
				continue
			}
			seen[name] = true
			classes = append(classes, name)
		}
	}
	return classes
}

// writeJSON writes v as indented JSON to path, or to standard output when path
// is empty.
func writeJSON(path string, v any) {
	if path == "" {
		encodeJSON(v)
		return
	}
	f, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		f.Close()
		fail(err)
	}
	if err := f.Close(); err != nil {
		fail(err)
	}
}
