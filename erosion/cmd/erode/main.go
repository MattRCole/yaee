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

	res, err := erosion.Run(context.Background(), w, erosion.Params{
		K: *k, M: *m, Uplift: *uplift, Dt: *dt, Steps: *steps,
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
