// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// defaultStack is the layer stack used when no stack file is given.
func defaultStack(w *yaee.World) []fengine.Layer {
	seed := w.Config.Seed
	return []fengine.Layer{
		{Type: "broad_uplift", Enabled: true, Weight: 1, Seed: seed + 17},
		{Type: "andean_belt", Enabled: true, Weight: 1, Seed: seed},
		{Type: "himalayan_belt", Enabled: true, Weight: 1, Seed: seed + 1},
		{Type: "ocean_ridge", Enabled: true, Weight: 1, Seed: seed + 2},
		{Type: "collision_belt", Enabled: true, Weight: 1, Seed: seed + 3},
		{Type: "rift_relief", Enabled: true, Weight: 1, Seed: seed + 4},
		{Type: "fissure_volcanism", Enabled: true, Weight: 1, Seed: seed + 18},
		{Type: "arc_volcanoes", Enabled: true, Weight: 1, Seed: seed + 5},
		{Type: "flood_basalt", Enabled: true, Weight: 1, Seed: seed + 6},
		{Type: "shield_volcano", Enabled: true, Weight: 1, Seed: seed + 19},
		{Type: "caldera", Enabled: true, Weight: 1, Seed: seed + 20},
		{Type: "transform_fabric", Enabled: true, Weight: 1, Seed: seed + 7},
		{Type: "intracratonic_basin", Enabled: true, Weight: 1, Seed: seed + 8},
		{Type: "trench", Enabled: true, Weight: 1, Seed: seed + 9},
		{Type: "accretionary_prism", Enabled: true, Weight: 1, Seed: seed + 13},
		{Type: "forearc", Enabled: true, Weight: 1, Seed: seed + 10},
		{Type: "arc_ridge", Enabled: true, Weight: 1, Seed: seed + 12},
		{Type: "backarc_basin", Enabled: true, Weight: 1, Seed: seed + 14},
		{Type: "hotspot_chain", Enabled: true, Weight: 1, Seed: seed + 15},
		{Type: "foreland_basin", Enabled: true, Weight: 1, Seed: seed + 16},
		{Type: "fold_belt", Enabled: true, Weight: 1, Seed: seed + 11},
		{Type: "normal_fault", Enabled: true, Weight: 1, Seed: seed + 21},
		{Type: "reverse_fault", Enabled: true, Weight: 1, Seed: seed + 22},
		{Type: "ore_system", Enabled: true, Weight: 1, Seed: seed + 23},
		{Type: "cave_system", Enabled: true, Weight: 1, Seed: seed + 24},
	}
}

// stackFlags are the flags every command accepts to choose and tune a stack.
type stackFlags struct {
	path    string
	preset  string
	params  multiFlag
	weights multiFlag
	disable multiFlag
}

func (s *stackFlags) add(fs *flag.FlagSet) {
	fs.StringVar(&s.path, "stack", "", "JSON file of the layer stack; the built-in default when empty")
	fs.StringVar(&s.preset, "preset", "", "JSON file of a named preset; its layers replace -stack")
	fs.Var(&s.params, "param", "override a layer parameter as type.name=value (repeatable)")
	fs.Var(&s.weights, "weight", "override a layer weight as type=value (repeatable)")
	fs.Var(&s.disable, "disable", "leave a layer type out (repeatable)")
}

// readStack reads a stack JSON file. It returns nil and no error when path is
// empty, so a caller can supply its own default.
func readStack(path string) ([]fengine.Layer, error) {
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var layers []fengine.Layer
	if err := json.Unmarshal(data, &layers); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if layers == nil {
		layers = []fengine.Layer{}
	}
	return layers, nil
}

// read returns the layers of -stack or -preset, or nil when neither is given,
// so a caller can supply its own default. Giving both flags is an error.
func (s *stackFlags) read() ([]fengine.Layer, error) {
	if s.path != "" && s.preset != "" {
		return nil, fmt.Errorf("-stack and -preset cannot both be given")
	}
	if s.preset != "" {
		p, err := readPreset(s.preset)
		if err != nil {
			return nil, err
		}
		return p.Layers, nil
	}
	return readStack(s.path)
}

// layers reads the stack and applies the overrides.
func (s *stackFlags) layers(w *yaee.World) ([]fengine.Layer, error) {
	layers, err := s.read()
	if err != nil {
		return nil, err
	}
	if layers == nil {
		layers = defaultStack(w)
	}
	return applyOverrides(layers, s.params, s.weights, s.disable)
}

// applyOverrides changes the stack in place from flag values. Each spec is
// checked against the stack, so a typo is an error rather than a silent no-op.
func applyOverrides(layers []fengine.Layer, params, weights, disable []string) ([]fengine.Layer, error) {
	find := func(typ string) (int, error) {
		for i := range layers {
			if layers[i].Type == typ {
				return i, nil
			}
		}
		return -1, fmt.Errorf("no layer of type %q in the stack", typ)
	}
	number := func(spec, value string) (float64, error) {
		v, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return 0, fmt.Errorf("%q: %w", spec, err)
		}
		return v, nil
	}
	for _, typ := range disable {
		i, err := find(typ)
		if err != nil {
			return nil, err
		}
		layers[i].Enabled = false
	}
	for _, spec := range weights {
		typ, value, ok := strings.Cut(spec, "=")
		if !ok {
			return nil, fmt.Errorf("weight %q is not type=value", spec)
		}
		i, err := find(strings.TrimSpace(typ))
		if err != nil {
			return nil, err
		}
		if layers[i].Weight, err = number(spec, value); err != nil {
			return nil, err
		}
	}
	for _, spec := range params {
		left, value, ok := strings.Cut(spec, "=")
		typ, name, named := strings.Cut(left, ".")
		if !ok || !named || name == "" {
			return nil, fmt.Errorf("param %q is not type.name=value", spec)
		}
		i, err := find(typ)
		if err != nil {
			return nil, err
		}
		v, err := number(spec, value)
		if err != nil {
			return nil, err
		}
		if layers[i].Params == nil {
			layers[i].Params = fengine.Params{}
		}
		layers[i].Params[name] = v
	}
	return layers, nil
}
