// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"bytes"
	"fmt"

	"github.com/maloquacious/yaee"
)

// Engine is a packed artifact prepared for queries: the world's Env and the
// Composer built from the artifact's layer stack. It is the small facade for
// clients that read an artifact and ask about points, without building layers
// themselves.
//
// An Engine is not changed after it is built, so its query methods may be
// called from many goroutines at once.
type Engine struct {
	env      *Env
	composer *Composer
}

// Open decodes a packed artifact from data and prepares it for queries. It is
// Decode followed by NewEngine. Errors from Decode wrap its sentinel errors;
// a stack error names the layer that caused it.
func Open(data []byte) (*Engine, error) {
	artifact, err := Decode(data)
	if err != nil {
		return nil, err
	}
	return NewEngine(artifact)
}

// NewEngine prepares a decoded artifact for queries: it reads the world with
// yaee.Read, builds its Env, and builds the artifact's layer stack.
//
// A program that uses layer types must import the layers package that
// registers them, or Build fails with ErrUnknownFeature.
func NewEngine(artifact Artifact) (*Engine, error) {
	world, err := yaee.Read(bytes.NewReader(artifact.World))
	if err != nil {
		return nil, fmt.Errorf("fengine: artifact world: %w", err)
	}
	env, err := NewEnv(world)
	if err != nil {
		return nil, err
	}
	composer, err := Build(env, artifact.Stack)
	if err != nil {
		return nil, err
	}
	return &Engine{env: env, composer: composer}, nil
}

// Env returns the world context the engine queries.
func (e *Engine) Env() *Env { return e.env }

// Composer returns the layer stack the engine queries.
func (e *Engine) Composer() *Composer { return e.composer }

// Height returns the composed height modifier at q, in km.
func (e *Engine) Height(q Query) float64 { return e.composer.Z(q, e.env) }

// Info returns the oracle records at q: world facts first, then each acting
// layer in stack order.
func (e *Engine) Info(q Query) Report { return e.composer.Info(q, e.env) }

// Classes returns the oracle class names the stack declares, in stack order
// and without duplicates. It is empty when no layer reports information.
func (e *Engine) Classes() []string {
	var classes []string
	seen := make(map[string]bool)
	for _, entry := range e.composer.Entries() {
		named, ok := entry.Feature.(ClassFeature)
		if !ok {
			continue
		}
		for _, name := range named.Classes() {
			if seen[name] {
				continue
			}
			seen[name] = true
			classes = append(classes, name)
		}
	}
	return classes
}

// Regions extracts the connected regions of one potential class above
// threshold, on a latitude/longitude raster of spacingKm. A spacing of 0 uses
// the world's mean sample spacing. depthKm is where the potentials are
// queried.
//
// Each raster cell is evaluated once at its centre: the cell value is the
// greatest potential of the class there. spacingKm sizes the raster only; the
// oracle query asks for the finest detail, so a coarse map still shows every
// potential, as the fengine regions command does. Longitude wraps and
// latitude does not. Regions are ordered by their lowest cell index.
func (e *Engine) Regions(class string, threshold, spacingKm, depthKm float64) []Region {
	if !(spacingKm > 0) {
		spacingKm = e.env.MeanSpacingKm()
	}
	raster := NewRaster(spacingKm, e.env.Radius())
	regions := Regions(raster, e.env.Radius(), class, threshold, func(p [3]float64) float64 {
		best := 0.0
		for _, record := range e.Info(Query{Point: Point{P: p, Depth: depthKm}}).Infos {
			if record.Class == class && record.Kind == Potential {
				best = max(best, record.Value)
			}
		}
		return best
	})
	if regions == nil {
		return []Region{}
	}
	return regions
}
