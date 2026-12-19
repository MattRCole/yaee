// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/maloquacious/yaee/feature-engine"
)

// evalCommand prints the composed modifier at one point as JSON.
func evalCommand(args []string) {
	fs := flag.NewFlagSet("eval", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	lat := fs.Float64("lat", 0, "latitude in degrees, north positive")
	lon := fs.Float64("lon", 0, "longitude in degrees, east positive")
	depth := fs.Float64("depth", 0, "depth below the surface in km")
	spacing := fs.Float64("spacing", 0, "km between queried points; 0 is the finest detail")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	if *in == "" {
		fail(fmt.Errorf("eval needs -in"))
	}
	finite("lat", *lat)
	finite("lon", *lon)
	finite("depth", *depth)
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
	query := fengine.Query{Point: fengine.Point{P: direction(*lat, *lon), Depth: *depth}, SpacingKm: *spacing}
	result := composer.Evaluate(query, env)

	type contribution struct {
		Feature   string  `json:"feature"`
		Weight    float64 `json:"weight"`
		Mode      string  `json:"mode"`
		DZKm      float64 `json:"dz_km"`
		Influence float64 `json:"influence"`
	}
	out := struct {
		Latitude      float64        `json:"latitude_deg"`
		Longitude     float64        `json:"longitude_deg"`
		DepthKm       float64        `json:"depth_km"`
		SpacingKm     float64        `json:"spacing_km"`
		ZKm           float64        `json:"z_km"`
		Contributions []contribution `json:"contributions"`
	}{Latitude: *lat, Longitude: *lon, DepthKm: *depth, SpacingKm: *spacing, ZKm: result.Z}
	for _, c := range result.Contributions {
		out.Contributions = append(out.Contributions, contribution{
			Feature: c.Feature, Weight: c.Weight, Mode: c.Mode.String(), DZKm: c.DZ, Influence: c.Influence,
		})
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fail(err)
	}
}
