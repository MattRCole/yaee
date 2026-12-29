// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// bakeCommand writes a world with the composed feature stack baked into a
// per-sample attribute, or with -world registers it in a world directory.
func bakeCommand(args []string) {
	if err := runBake(args); err != nil {
		fail(err)
	}
}

func runBake(args []string) error {
	fs := flag.NewFlagSet("bake", flag.ContinueOnError)
	in := fs.String("in", "", "world datafile or world directory to read; with -world defaults to the directory's base role")
	out := fs.String("out", "", "world datafile to write (required unless -world)")
	worldPath := fs.String("world", "", "write the baked world into this world directory as the baked-world role (features/baked.yaee)")
	base := fs.String("base", yaee.AttrElevation, "attribute the composed features are added to")
	name := fs.String("attribute", "baked_elevation", "attribute to write")
	var stack stackFlags
	stack.add(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out != "" && *worldPath != "" {
		return fmt.Errorf("bake: -out and -world cannot both be given")
	}
	if *out == "" && *worldPath == "" {
		return fmt.Errorf("bake needs -out or -world")
	}
	if *out != "" && *in == "" {
		return fmt.Errorf("bake needs -in and -out")
	}
	input := *in
	if input == "" {
		input = *worldPath
	}
	w := loadWorld(input)
	layers, err := stack.layers(w)
	if err != nil {
		return err
	}
	values, err := bakeWorld(w, layers, *base)
	if err != nil {
		return err
	}
	setFloat64Attribute(w, *name, "km", values)
	target := *out
	if *worldPath != "" {
		target = filepath.Join(*worldPath, "features", "baked.yaee")
		if _, _, err := worlddir.WriteAtomic(target, func(writer io.Writer) error {
			return yaee.Write(writer, w)
		}); err != nil {
			return err
		}
		if _, err := worlddir.Register(*worldPath, worlddir.File{
			Role:    worlddir.RoleBakedWorld,
			Kind:    worlddir.KindFile,
			Stage:   "feature-engine",
			Format:  worlddir.FormatYAEEDATA,
			Path:    "features/baked.yaee",
			Inputs:  []string{worlddir.RoleBase},
			Command: "fengine bake",
		}); err != nil {
			return err
		}
	} else {
		g, err := os.Create(*out)
		if err != nil {
			return err
		}
		if err := yaee.Write(g, w); err != nil {
			g.Close()
			return err
		}
		if err := g.Close(); err != nil {
			return err
		}
	}
	baseValues := w.Attribute(*base).Float64s
	low, high := math.Inf(1), math.Inf(-1)
	for i, v := range values {
		d := v - baseValues[i]
		low = math.Min(low, d)
		high = math.Max(high, d)
	}
	fmt.Printf("wrote %s: %d samples, %d layers, attribute %s (modifier %g to %g km)\n",
		target, w.NumSamples(), len(layers), *name, low, high)
	return nil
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
