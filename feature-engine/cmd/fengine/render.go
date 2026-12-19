// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/maloquacious/yaee/feature-engine"
)

// renderCommand draws the composed modifier, and with -split one image per
// layer, as equirectangular PNGs.
func renderCommand(args []string) {
	fs := flag.NewFlagSet("render", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	out := fs.String("out", "", "PNG file to write (required)")
	width := fs.Int("width", 2048, "image width in pixels")
	height := fs.Int("height", 1024, "image height in pixels")
	split := fs.Bool("split", false, "also write one image per layer")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	if *in == "" || *out == "" {
		fail(fmt.Errorf("render needs -in and -out"))
	}
	checkSize(*width, *height)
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
	writeImage(*out, evaluate(composer, env, *width, *height), *width, *height)
	if !*split {
		return
	}
	stem, ext := splitExt(*out)
	for _, layer := range layers {
		if !layer.Enabled {
			continue
		}
		one, err := fengine.Build(env, []fengine.Layer{layer})
		if err != nil {
			fail(err)
		}
		writeImage(stem+"-"+layer.Type+ext, evaluate(one, env, *width, *height), *width, *height)
	}
}

// diffCommand draws the change from stack A to stack B.
func diffCommand(args []string) {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	a := fs.String("a", "", "stack A JSON file; the built-in default when empty")
	b := fs.String("b", "", "stack B JSON file; the built-in default when empty")
	out := fs.String("out", "", "PNG file to write (required)")
	width := fs.Int("width", 2048, "image width in pixels")
	height := fs.Int("height", 1024, "image height in pixels")
	_ = fs.Parse(args)
	if *in == "" || *out == "" {
		fail(fmt.Errorf("diff needs -in and -out"))
	}
	checkSize(*width, *height)
	w := loadWorld(*in)
	env := loadEnv(w)
	build := func(path string) *fengine.Composer {
		flags := stackFlags{path: path}
		layers, err := flags.layers(w)
		if err != nil {
			fail(err)
		}
		composer, err := fengine.Build(env, layers)
		if err != nil {
			fail(err)
		}
		return composer
	}
	va := evaluate(build(*a), env, *width, *height)
	vb := evaluate(build(*b), env, *width, *height)
	delta := make([]float64, len(va))
	var sum2, peak float64
	for i := range va {
		d := vb[i] - va[i]
		delta[i] = d
		sum2 += d * d
		peak = max(peak, math.Abs(d))
	}
	writeImage(*out, delta, *width, *height)
	rms := math.Sqrt(sum2 / float64(len(delta)))
	fmt.Printf("{\"max_abs_diff_km\":%g,\"rms_diff_km\":%g}\n", peak, rms)
}

func checkSize(width, height int) {
	if width < 2 || height < 2 {
		fail(fmt.Errorf("width and height must be at least 2"))
	}
}

// evaluate samples the composer on an equirectangular grid, row by row from
// the north pole, banding features to the image's pixel spacing.
func evaluate(composer *fengine.Composer, env *fengine.Env, width, height int) []float64 {
	return evaluateAt(composer, env, width, height, 2*math.Pi*env.Radius()/float64(width))
}

// evaluateAt is evaluate with an explicit band-limit spacing in km. A spacing
// finer than the image's own keeps a narrow layer from being dropped just
// because the image is small.
//
// A lone attenuate entry composes to zero, so its view draws the share it cuts
// instead: weight × influence.
func evaluateAt(composer *fengine.Composer, env *fengine.Env, width, height int, spacingKm float64) []float64 {
	values := make([]float64, width*height)
	cut, attenuate := 0.0, false
	if entries := composer.Entries(); len(entries) == 1 && entries[0].Mode == fengine.ModeAttenuate {
		cut, attenuate = entries[0].Weight, true
	}
	for y := range height {
		lat := 90 - (float64(y)+0.5)*180/float64(height)
		for x := range width {
			lon := -180 + (float64(x)+0.5)*360/float64(width)
			q := fengine.Query{Point: fengine.Point{P: direction(lat, lon)}, SpacingKm: spacingKm}
			if attenuate {
				if r := composer.Evaluate(q, env); len(r.Contributions) > 0 {
					values[y*width+x] = cut * r.Contributions[0].Influence
				}
				continue
			}
			values[y*width+x] = composer.Z(q, env)
		}
	}
	return values
}

// writeImage draws values with a shared scale: warm raises, cool lowers.
func writeImage(path string, values []float64, width, height int) {
	f, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if err := png.Encode(f, valuesImage(values, width, height)); err != nil {
		fail(err)
	}
}

// valuesImage draws values with a shared scale: warm raises, cool lowers.
func valuesImage(values []float64, width, height int) *image.RGBA {
	peak := 0.0
	for _, v := range values {
		peak = max(peak, math.Abs(v))
	}
	if peak == 0 {
		peak = 1
	}
	return valuesImageWithPeak(values, width, height, peak)
}

// valuesImageWithPeak is valuesImage with an explicit scale, so a set of
// images can share one scale and be compared by brightness.
func valuesImageWithPeak(values []float64, width, height int, peak float64) *image.RGBA {
	if peak == 0 {
		peak = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i, v := range values {
		img.SetRGBA(i%width, i/width, ramp(v, peak))
	}
	return img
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

// splitExt returns a path without its extension, and the extension.
func splitExt(path string) (stem, ext string) {
	ext = filepath.Ext(path)
	return strings.TrimSuffix(path, ext), ext
}
