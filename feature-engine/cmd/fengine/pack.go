// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// packCommand writes one artifact: a world datafile and a layer stack, or
// with -world the stack JSON registered in a world directory.
func packCommand(args []string) {
	if err := runPack(args); err != nil {
		fail(err)
	}
}

func runPack(args []string) error {
	fs := flag.NewFlagSet("pack", flag.ContinueOnError)
	in := fs.String("in", "", "world datafile or world directory to read; with -world defaults to the directory's base role")
	out := fs.String("out", "", "artifact file to write (required unless -world)")
	worldPath := fs.String("world", "", "write the layer stack into this world directory as the feature-stack role (features/stack.json)")
	store := fs.Bool("store", false, "store the world uncompressed")
	var stack stackFlags
	stack.add(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out != "" && *worldPath != "" {
		return fmt.Errorf("pack: -out and -world cannot both be given")
	}
	if *out == "" && *worldPath == "" {
		return fmt.Errorf("pack needs -out or -world")
	}
	if *out != "" && *in == "" {
		return fmt.Errorf("pack needs -in and -out")
	}
	input := *in
	if input == "" {
		input = *worldPath
	}
	worldData, err := readWorldData(input)
	if err != nil {
		return err
	}
	w, err := yaee.Read(bytes.NewReader(worldData))
	if err != nil {
		return err
	}
	layers, err := stack.layers(w)
	if err != nil {
		return err
	}
	if *worldPath != "" {
		data, err := json.MarshalIndent(layers, "", "  ")
		if err != nil {
			return err
		}
		data = append(data, '\n')
		path := filepath.Join(*worldPath, "features", "stack.json")
		_, size, err := worlddir.WriteAtomic(path, func(w io.Writer) error {
			_, err := w.Write(data)
			return err
		})
		if err != nil {
			return err
		}
		if _, err := worlddir.Register(*worldPath, worlddir.File{
			Role:    worlddir.RoleFeatureStack,
			Kind:    worlddir.KindFile,
			Stage:   "feature-engine",
			Format:  worlddir.FormatFeatureStack,
			Path:    "features/stack.json",
			Inputs:  []string{worlddir.RoleBase},
			Command: "fengine pack",
		}); err != nil {
			return err
		}
		fmt.Printf("wrote %s: %d layers, %d bytes\n", path, len(layers), size)
		return nil
	}
	artifact := fengine.Artifact{World: worldData, Stack: layers, Gzip: !*store}
	data, err := artifact.Encode()
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("wrote %s: %d layers, %d bytes\n", *out, len(layers), len(data))
	return nil
}
