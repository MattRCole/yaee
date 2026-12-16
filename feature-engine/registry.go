// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"fmt"
	"sort"

	"github.com/maloquacious/yaee"
)

// Params are a layer's tunable numeric parameters, by documented name. A
// feature reads the names it defines; unknown names are ignored so a
// configuration can carry parameters for several feature versions.
type Params map[string]float64

// Layer describes one feature instance in a stack. It is plain data, so a
// configuration file can list, tune, disable, and reorder layers.
type Layer struct {
	// Type is the registered feature type name.
	Type string

	// Enabled includes the layer in the stack when true.
	Enabled bool

	// Weight multiplies the feature's height modifier. 1 is the normal
	// value; 0 contributes nothing and a negative value subtracts.
	Weight float64

	// Seed selects the feature's random detail. The same seed and world
	// give the same output.
	Seed uint64

	// Params are the feature's tuning values.
	Params Params
}

// Constructor builds one feature for one world. It reads whatever it needs
// from world at build time, so Eval can stay cheap.
type Constructor func(world *yaee.World, seed uint64, params Params) (Feature, error)

var registry = make(map[string]Constructor)

// Register adds a feature type. A layer package calls it from init.
//
// It panics on an empty name, a nil constructor, or a name that is already
// registered, because those are programming errors in the layer package, not
// conditions a world can cause.
func Register(name string, constructor Constructor) {
	if name == "" || constructor == nil {
		panic("fengine: Register needs a name and a constructor")
	}
	if _, exists := registry[name]; exists {
		panic("fengine: feature type already registered: " + name)
	}
	registry[name] = constructor
}

// Types returns the registered feature type names, sorted.
func Types() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Build constructs the enabled layers as one Composer, keeping their order.
func Build(world *yaee.World, layers []Layer) (*Composer, error) {
	composer := &Composer{}
	for i, layer := range layers {
		if !layer.Enabled {
			continue
		}
		constructor, ok := registry[layer.Type]
		if !ok {
			known := Types()
			return nil, fmt.Errorf("layer %d: unknown feature type %q; registered types are %v", i, layer.Type, known)
		}
		feature, err := constructor(world, layer.Seed, layer.Params)
		if err != nil {
			return nil, fmt.Errorf("layer %d (%s): %w", i, layer.Type, err)
		}
		composer.Add(feature, layer.Weight)
	}
	return composer, nil
}
