// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
	"github.com/maloquacious/yaee/feature-engine/layers"
)

// meshBox is a latitude/longitude rectangle in degrees. The corners may be in
// any order, and a longitude range may wrap past 180.
type meshBox struct {
	Lat0, Lon0, Lat1, Lon1 float64
}

// grid returns the latitudes and longitudes of the box, endpoints included,
// at most step degrees apart. Latitudes run south to north and longitudes
// west to east, wrapping if needed.
func (b meshBox) grid(step float64) (lats, lons []float64) {
	span := func(from, to float64) []float64 {
		var values []float64
		steps := int(math.Ceil((to - from) / step))
		for i := 0; i <= steps; i++ {
			values = append(values, min(to, from+float64(i)*step))
		}
		return values
	}
	lat0, lat1 := min(b.Lat0, b.Lat1), max(b.Lat0, b.Lat1)
	lon0, lon1 := b.Lon0, b.Lon1
	for lon1 < lon0 {
		lon1 += 360
	}
	return span(lat0, lat1), span(lon0, lon1)
}

// meshCommand samples a box of the surface and writes it as vertices or a
// mesh.
func meshCommand(args []string) {
	fs := flag.NewFlagSet("mesh", flag.ExitOnError)
	in := fs.String("in", "", "artifact file to read; the embedded artifact when empty")
	lat0 := fs.Float64("lat0", -90, "first corner latitude in degrees, north positive")
	lon0 := fs.Float64("lon0", -180, "first corner longitude in degrees, east positive")
	lat1 := fs.Float64("lat1", 90, "opposite corner latitude in degrees")
	lon1 := fs.Float64("lon1", 180, "opposite corner longitude in degrees")
	step := fs.Float64("step", 1, "degrees between grid points")
	lod := fs.Float64("lod", 0, "band limit in km; 0 uses the grid spacing")
	format := fs.String("format", "csv", "output format: csv or obj")
	outPath := fs.String("out", "", "file to write; standard output when empty")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	finite("lat0", *lat0)
	finite("lon0", *lon0)
	finite("lat1", *lat1)
	finite("lon1", *lon1)
	if *format != "csv" && *format != "obj" {
		fail(fmt.Errorf("format %q is not csv or obj", *format))
	}
	artifact, err := loadArtifact(*in)
	if err != nil {
		fail(err)
	}
	w, err := yaee.Read(bytes.NewReader(artifact.World))
	if err != nil {
		fail(err)
	}
	env := loadEnv(w)
	layers, err := stack.read()
	if err != nil {
		fail(err)
	}
	if layers == nil {
		layers = artifact.Stack
	}
	layers, err = applyOverrides(layers, stack.params, stack.weights, stack.disable)
	if err != nil {
		fail(err)
	}
	composer, err := fengine.Build(env, layers)
	if err != nil {
		fail(err)
	}
	out := io.Writer(os.Stdout)
	if *outPath != "" {
		f, err := os.Create(*outPath)
		if err != nil {
			fail(err)
		}
		defer f.Close()
		out = f
	}
	box := meshBox{Lat0: *lat0, Lon0: *lon0, Lat1: *lat1, Lon1: *lon1}
	points, err := writeMesh(out, w, env, composer, box, *step, *lod, *format)
	if err != nil {
		fail(err)
	}
	if *outPath != "" {
		fmt.Printf("wrote %s: %d points\n", *outPath, points)
	}
}

// writeMesh samples the surface over the box and writes it as csv vertices or
// an obj mesh. Each point's height is the yaee elevation plus the stack
// modifier, in km, and its coordinates are that height above the sphere.
func writeMesh(out io.Writer, w *yaee.World, env *fengine.Env, composer *fengine.Composer, box meshBox, step, lod float64, format string) (points int, err error) {
	if !(step > 0) {
		return 0, fmt.Errorf("step must be greater than 0")
	}
	lats, lons := box.grid(step)
	spacing := lod
	if !(spacing > 0) {
		spacing = step * math.Pi * w.Config.Radius / 180
	}
	radius := w.Config.Radius
	bw := bufio.NewWriter(out)
	defer func() {
		if flushErr := bw.Flush(); err == nil {
			err = flushErr
		}
	}()
	if format == "csv" {
		fmt.Fprintln(bw, "lat_deg,lon_deg,height_km,x_km,y_km,z_km")
	}
	for _, lat := range lats {
		for _, lon := range lons {
			p := direction(lat, lon)
			base, _ := layers.SmoothScalar(env, p, yaee.AttrElevation)
			dz := composer.Z(fengine.Query{Point: fengine.Point{P: p}, SpacingKm: spacing}, env)
			height := base + dz
			r := radius + height
			x, y, z := p[0]*r, p[1]*r, p[2]*r
			if format == "obj" {
				fmt.Fprintf(bw, "v %g %g %g\n", x, y, z)
			} else {
				fmt.Fprintf(bw, "%g,%g,%g,%g,%g,%g\n", lat, lon, height, x, y, z)
			}
			points++
		}
	}
	if format == "obj" {
		cols := len(lons)
		for i := 0; i+1 < len(lats); i++ {
			for j := 0; j+1 < cols; j++ {
				a := i*cols + j + 1
				b, c := a+1, a+cols
				d := c + 1
				fmt.Fprintf(bw, "f %d %d %d\n", a, b, d)
				fmt.Fprintf(bw, "f %d %d %d\n", a, d, c)
			}
		}
	}
	return points, nil
}
