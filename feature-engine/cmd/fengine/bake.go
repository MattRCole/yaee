// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// bakeCommand writes a world with the composed feature stack baked into a
// per-sample attribute.
func bakeCommand(args []string) {
	fs := flag.NewFlagSet("bake", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	out := fs.String("out", "", "world datafile to write (required)")
	base := fs.String("base", yaee.AttrElevation, "attribute the composed features are added to")
	name := fs.String("attribute", "baked_elevation", "attribute to write")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	if *in == "" || *out == "" {
		fail(fmt.Errorf("bake needs -in and -out"))
	}
	f, err := os.Open(*in)
	if err != nil {
		fail(err)
	}
	w, err := yaee.Read(f)
	f.Close()
	if err != nil {
		fail(err)
	}
	layers, err := stack.layers(w)
	if err != nil {
		fail(err)
	}
	values, err := bakeWorld(w, layers, *base)
	if err != nil {
		fail(err)
	}
	setFloat64Attribute(w, *name, "km", values)
	g, err := os.Create(*out)
	if err != nil {
		fail(err)
	}
	if err := yaee.Write(g, w); err != nil {
		g.Close()
		fail(err)
	}
	if err := g.Close(); err != nil {
		fail(err)
	}
	baseValues := w.Attribute(*base).Float64s
	low, high := math.Inf(1), math.Inf(-1)
	for i, v := range values {
		d := v - baseValues[i]
		low = math.Min(low, d)
		high = math.Max(high, d)
	}
	fmt.Printf("wrote %s: %d samples, %d layers, attribute %s (modifier %g to %g km)\n",
		*out, w.NumSamples(), len(layers), *name, low, high)
}

// bakeWorld evaluates the layer stack at every sample and returns the base
// attribute plus the composed modifier.
func bakeWorld(w *yaee.World, layers []fengine.Layer, base string) ([]float64, error) {
	n := w.NumSamples()
	b := w.Attribute(base)
	if b == nil || b.Type != yaee.Float64 || b.Components != 1 || len(b.Float64s) != n {
		return nil, fmt.Errorf("world has no single-component float64 %q attribute", base)
	}
	env, err := fengine.NewEnv(w)
	if err != nil {
		return nil, err
	}
	composer, err := fengine.Build(env, layers)
	if err != nil {
		return nil, err
	}
	spacing := w.Config.SampleSpacing
	if spacing <= 0 {
		spacing = math.Sqrt(4 * math.Pi * w.Config.Radius * w.Config.Radius / float64(n))
	}

	values := make([]float64, n)
	var next atomic.Int64
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1) - 1)
				if i >= n {
					return
				}
				q := fengine.Query{
					Point:     fengine.Point{P: w.Positions[i]},
					SpacingKm: spacing,
				}
				values[i] = b.Float64s[i] + composer.Z(q, env)
			}
		}()
	}
	wg.Wait()
	return values, nil
}

// setFloat64Attribute replaces the attribute name, or adds it, with the values
// as float64 data.
func setFloat64Attribute(w *yaee.World, name, unit string, values []float64) {
	kept := w.Attributes[:0]
	for _, a := range w.Attributes {
		if a.Name != name {
			kept = append(kept, a)
		}
	}
	w.Attributes = append(kept, yaee.Attribute{
		Name: name, Unit: unit, Type: yaee.Float64, Components: 1, Float64s: values,
	})
}
