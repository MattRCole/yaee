// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"fmt"
	"sort"
	"sync"
)

// Params are a layer's tunable numeric parameters, by documented name. A
// feature reads the names it defines; unknown names are ignored so a
// configuration can carry parameters for several feature versions.
type Params map[string]float64

// Layer describes one feature instance in a stack. It is plain data, so a
// configuration file can list, tune, disable, and reorder layers.
type Layer struct {
	// Type is the registered feature type name.
	Type string `json:"type"`

	// Enabled includes the layer in the stack when true. A stack file must
	// state it: an omitted member is false.
	Enabled bool `json:"enabled"`

	// Weight multiplies the feature's height modifier. 1 is the normal
	// value; 0 contributes nothing and a negative value subtracts.
	Weight float64 `json:"weight"`

	// Mode is how the layer combines with the stack so far: "add" (the
	// default when omitted) adds the weighted modifier, "attenuate" scales
	// the value so far by 1 − weight × influence.
	Mode string `json:"mode,omitempty"`

	// Seed selects the feature's random detail. The same seed and world
	// give the same output.
	Seed uint64 `json:"seed"`

	// Params are the feature's tuning values.
	Params Params `json:"params,omitempty"`

	// AmplitudeKm scales the feature's output for add entries, in km,
	// relative to its own characteristic amplitude. 0 keeps the feature's
	// own amplitude, so an omitted member changes nothing.
	AmplitudeKm float64 `json:"amplitude_km,omitempty"`
}

// Constructor builds one feature for one world. It reads whatever it needs
// from env at build time, so Eval can stay cheap; env.World is the world.
type Constructor func(env *Env, seed uint64, params Params) (Feature, error)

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

// ParamSpec describes one tunable parameter of a feature type, for review
// tooling and documentation.
type ParamSpec struct {
	Name    string  // the key in Params
	Default float64 // the value used when Params omits it
	Min     float64 // suggested slider minimum
	Max     float64 // suggested slider maximum
	Doc     string  // one line: unit and meaning
}

// FeatureInfo describes a feature type: what it models, what a reviewer
// should look for, and its parameters.
type FeatureInfo struct {
	Summary string      // what the feature does
	LookFor string      // what a reviewer should see when it works
	Term    string      // a search term for the real-world feature
	Link    string      // an optional reference URL
	Group   string      // the feature's family, one of the Group constants
	Params  []ParamSpec // tunable parameters
}

// Feature groups, for subdividing a long layer list in a client. A client
// shows them in this order; an ungrouped feature falls in "Other".
const (
	GroupBoundaries = "Plate boundaries"
	GroupOrogens    = "Orogens and rifts"
	GroupVolcanism  = "Volcanism"
	GroupBasins     = "Basins and uplift"
	GroupSubsurface = "Subsurface"
)

var infos = make(map[string]FeatureInfo)

// Describe records review metadata for a registered feature type. A layer
// package calls it from init, after Register. It panics for an unregistered
// type, which is a programming error in the layer package.
func Describe(name string, info FeatureInfo) {
	if _, ok := registry[name]; !ok {
		panic("fengine: Describe of unregistered feature type: " + name)
	}
	infos[name] = info
}

// Info returns the review metadata of a feature type. ok is false when the
// type has none.
func Info(name string) (info FeatureInfo, ok bool) {
	info, ok = infos[name]
	return info, ok
}

// EntryFor returns the composer entry for one layer and its built feature:
// the parsed mode, the weight, and the scale that maps the feature's own
// amplitude to the layer's amplitude_km (1 when it is unset or the feature
// declares none).
func EntryFor(layer Layer, feature Feature) (Entry, error) {
	mode, err := ParseMode(layer.Mode)
	if err != nil {
		return Entry{}, err
	}
	scale := 1.0
	if layer.AmplitudeKm > 0 {
		amplitude, ok := feature.(AmplitudeFeature)
		if !ok {
			return Entry{}, fmt.Errorf("layer %q: %w", layer.Type, ErrNoAmplitude)
		}
		if natural := amplitude.AmplitudeKm(); natural > 0 {
			scale = layer.AmplitudeKm / natural
		}
	}
	return Entry{Feature: feature, Weight: layer.Weight, Mode: mode, Scale: scale}, nil
}

// Build constructs the enabled layers as one Composer, keeping their order.
// env supplies the shared world context and must not be nil when a layer is
// enabled.
//
// The layers are independent, so they are constructed concurrently, one
// goroutine each. Each goroutine writes only its own slot, and no constructor
// shares a random source or a sum: the result is the same as constructing them
// one at a time, and stack order is kept. Env.Context serialises the shared
// context a constructor needs, so a context is still built at most once.
func Build(env *Env, layers []Layer) (*Composer, error) {
	type built struct {
		entry Entry
		err   error
	}
	results := make([]built, len(layers))
	var wg sync.WaitGroup
	for i, layer := range layers {
		if !layer.Enabled {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			constructor, ok := registry[layer.Type]
			if !ok {
				known := Types()
				results[i].err = fmt.Errorf("layer %d: %w %q; registered types are %v", i, ErrUnknownFeature, layer.Type, known)
				return
			}
			feature, err := constructor(env, layer.Seed, layer.Params)
			if err != nil {
				results[i].err = fmt.Errorf("layer %d (%s): %w", i, layer.Type, err)
				return
			}
			entry, err := EntryFor(layer, feature)
			if err != nil {
				results[i].err = fmt.Errorf("layer %d (%s): %w", i, layer.Type, err)
				return
			}
			results[i].entry = entry
		}()
	}
	wg.Wait()
	composer := &Composer{}
	for i, layer := range layers {
		if !layer.Enabled {
			continue
		}
		if results[i].err != nil {
			return nil, results[i].err
		}
		composer.AddEntry(results[i].entry)
	}
	return composer, nil
}
