// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/maloquacious/yaee/feature-engine"
)

// preset is a named, described layer stack, written as one JSON object:
//
//	{
//	  "name": "young orogeny",
//	  "description": "what this stack is for",
//	  "layers": [
//	    {"type": "broad_uplift", "enabled": true, "weight": 1, "seed": 17,
//	     "params": {"amplitude_km": 1.5}}
//	  ]
//	}
//
// layers is the same array a -stack file holds, so a preset introduces no new
// layer schema: each entry has the fengine.Layer members type, enabled,
// weight, mode, seed, params, and amplitude_km. name and description are
// metadata for people; generation reads only layers, so a preset and the stack
// file of its layers produce the same output. readPreset accepts a missing name
// or description as empty, and a missing layers member as an empty stack.
type preset struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Layers      []fengine.Layer `json:"layers"`
}

// readPreset reads a preset JSON file.
func readPreset(path string) (preset, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return preset{}, err
	}
	var p preset
	if err := json.Unmarshal(data, &p); err != nil {
		return preset{}, fmt.Errorf("%s: %w", path, err)
	}
	if p.Layers == nil {
		p.Layers = []fengine.Layer{}
	}
	return p, nil
}

// writePreset writes a preset as indented JSON, so a person can read and edit
// it.
func writePreset(path string, p preset) error {
	if p.Layers == nil {
		p.Layers = []fengine.Layer{}
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

// presetCommand writes a preset from the effective stack: the stack flags
// select and tune the layers, and -name and -description label the result.
func presetCommand(args []string) {
	fs := flag.NewFlagSet("preset", flag.ExitOnError)
	in := fs.String("in", "", "world datafile to read (required)")
	name := fs.String("name", "", "preset name (required)")
	description := fs.String("description", "", "what the preset is for")
	out := fs.String("out", "", "preset JSON file to write (required)")
	var stack stackFlags
	stack.add(fs)
	_ = fs.Parse(args)
	if *in == "" || *name == "" || *out == "" {
		fail(fmt.Errorf("preset needs -in, -name, and -out"))
	}
	w := loadWorld(*in)
	layers, err := stack.layers(w)
	if err != nil {
		fail(err)
	}
	if err := writePreset(*out, preset{Name: *name, Description: *description, Layers: layers}); err != nil {
		fail(err)
	}
	fmt.Printf("wrote %s: %d layers\n", *out, len(layers))
}
