// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// packCommand writes one artifact: a world datafile and a layer stack.
func packCommand(args []string) {
	fs := flag.NewFlagSet("pack", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	out := fs.String("out", "", "artifact file to write (required)")
	store := fs.Bool("store", false, "store the world uncompressed")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	if *in == "" || *out == "" {
		fail(fmt.Errorf("pack needs -in and -out"))
	}
	worldData, err := os.ReadFile(*in)
	if err != nil {
		fail(err)
	}
	w, err := yaee.Read(bytes.NewReader(worldData))
	if err != nil {
		fail(err)
	}
	layers, err := stack.layers(w)
	if err != nil {
		fail(err)
	}
	artifact := fengine.Artifact{World: worldData, Stack: layers, Gzip: !*store}
	data, err := artifact.Encode()
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		fail(err)
	}
	fmt.Printf("wrote %s: %d layers, %d bytes\n", *out, len(layers), len(data))
}
