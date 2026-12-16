// SPDX-License-Identifier: AGPL-3.0-or-later

// Command fengine develops and checks the feature engine.
//
// Usage:
//
//	fengine layers
//	fengine eval -in world.yaee -lat 10 -lon 20 [-depth 0]
//	fengine render -in world.yaee -out features.png [-width 2048 -height 1024]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
	_ "github.com/maloquacious/yaee/feature-engine/layers"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "layers":
		for _, name := range fengine.Types() {
			fmt.Println(name)
		}
	case "eval":
		eval(os.Args[2:])
	case "render":
		render(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "fengine: unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `fengine builds a feature stack over a yaee world.

Usage:
  fengine layers
  fengine eval -in world.yaee -lat 10 -lon 20 [-depth 0]
  fengine render -in world.yaee -out features.png [-width 2048 -height 1024]

layers lists the registered feature types. eval prints the composed height
modifier at one latitude and longitude as JSON. render draws the modifier as
an equirectangular image: warm colours raise, cool colours lower.
`)
}

// defaultStack is the layer stack used until configurations are read from files.
func defaultStack(world *yaee.World) []fengine.Layer {
	return []fengine.Layer{{
		Type:    "andean_belt",
		Enabled: true,
		Weight:  1,
		Seed:    world.Config.Seed,
	}}
}

func loadWorld(path string) *yaee.World {
	f, err := os.Open(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	w, err := yaee.Read(f)
	if err != nil {
		fail(err)
	}
	return w
}

func loadComposer(path string) (*yaee.World, *fengine.Env, *fengine.Composer) {
	w := loadWorld(path)
	env, err := fengine.NewEnv(w)
	if err != nil {
		fail(err)
	}
	composer, err := fengine.Build(w, defaultStack(w))
	if err != nil {
		fail(err)
	}
	return w, env, composer
}

func eval(args []string) {
	fs := flag.NewFlagSet("eval", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	lat := fs.Float64("lat", 0, "latitude in degrees, north positive")
	lon := fs.Float64("lon", 0, "longitude in degrees, east positive")
	depth := fs.Float64("depth", 0, "depth below the surface in km")
	_ = fs.Parse(args)
	if *in == "" {
		fail(fmt.Errorf("eval needs -in"))
	}
	_, env, composer := loadComposer(*in)
	p := fengine.Point{P: direction(*lat, *lon), Depth: *depth}
	result := composer.Evaluate(p, env)

	type contribution struct {
		Feature   string  `json:"feature"`
		Weight    float64 `json:"weight"`
		DZKm      float64 `json:"dz_km"`
		Influence float64 `json:"influence"`
	}
	out := struct {
		Latitude      float64        `json:"latitude_deg"`
		Longitude     float64        `json:"longitude_deg"`
		DepthKm       float64        `json:"depth_km"`
		ZKm           float64        `json:"z_km"`
		Contributions []contribution `json:"contributions"`
	}{Latitude: *lat, Longitude: *lon, DepthKm: *depth, ZKm: result.Z}
	for _, c := range result.Contributions {
		out.Contributions = append(out.Contributions, contribution{
			Feature: c.Feature, Weight: c.Weight, DZKm: c.DZ, Influence: c.Influence,
		})
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fail(err)
	}
}

func render(args []string) {
	fs := flag.NewFlagSet("render", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	out := fs.String("out", "", "PNG file to write (required)")
	width := fs.Int("width", 2048, "image width in pixels")
	height := fs.Int("height", 1024, "image height in pixels")
	_ = fs.Parse(args)
	if *in == "" || *out == "" {
		fail(fmt.Errorf("render needs -in and -out"))
	}
	if *width < 2 || *height < 2 {
		fail(fmt.Errorf("width and height must be at least 2"))
	}
	_, env, composer := loadComposer(*in)

	values := make([]float64, *width**height)
	peak := 0.0
	for y := range *height {
		lat := 90 - (float64(y)+0.5)*180/float64(*height)
		for x := range *width {
			lon := -180 + (float64(x)+0.5)*360/float64(*width)
			v := composer.Z(fengine.Point{P: direction(lat, lon)}, env)
			values[y**width+x] = v
			peak = max(peak, math.Abs(v))
		}
	}
	if peak == 0 {
		peak = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, *width, *height))
	for y := range *height {
		for x := range *width {
			img.SetRGBA(x, y, ramp(values[y**width+x], peak))
		}
	}
	f, err := os.Create(*out)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		fail(err)
	}
}

// direction returns the unit vector at the latitude and longitude, in degrees:
// +z is the north pole, longitude 0 is +x, and east is +y.
func direction(lat, lon float64) [3]float64 {
	phi, lambda := lat*math.Pi/180, lon*math.Pi/180
	c := math.Cos(phi)
	return [3]float64{c * math.Cos(lambda), c * math.Sin(lambda), math.Sin(phi)}
}

// ramp maps a value in [-peak, peak] to a colour: warm for raising features,
// cool for lowering ones, nearly black at zero.
func ramp(v, peak float64) color.RGBA {
	t := math.Min(1, math.Abs(v)/peak)
	blend := func(a, b color.RGBA) color.RGBA {
		mix := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
		return color.RGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), 255}
	}
	if v > 0 {
		return blend(color.RGBA{40, 24, 12, 255}, color.RGBA{235, 175, 95, 255})
	}
	if v < 0 {
		return blend(color.RGBA{10, 20, 45, 255}, color.RGBA{90, 170, 235, 255})
	}
	return color.RGBA{8, 8, 10, 255}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "fengine:", err)
	os.Exit(1)
}
