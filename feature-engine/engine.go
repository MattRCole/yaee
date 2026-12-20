// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/maloquacious/yaee"
)

// Engine is a packed artifact prepared for queries: the world's Env and the
// Composer built from the artifact's layer stack. It is the small facade for
// clients that read an artifact and ask about points, without building layers
// themselves.
//
// Queries may run from many goroutines at once. The stack may be replaced
// between queries with SetStack; each query reads one stack, so it never sees
// half a change.
type Engine struct {
	env    *Env
	state  atomic.Pointer[engineState]
	digest uint64 // of the world bytes, for a client to match its own file
}

// engineState is one layer stack and the program built from it, replaced
// whole.
type engineState struct {
	layers   []Layer
	composer *Composer
}

// current returns the stack the next query reads.
func (e *Engine) current() *engineState { return e.state.Load() }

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
	engine := &Engine{env: env, digest: digestOf(artifact.World)}
	engine.state.Store(&engineState{layers: cloneLayers(artifact.Stack), composer: composer})
	return engine, nil
}

// WorldDigest returns a stable 64-bit digest of the world bytes embedded in the
// artifact. A client that parses the same yaee file can compare digests and
// refuse a mismatch instead of mixing two worlds.
func (e *Engine) WorldDigest() uint64 { return e.digest }

// digestOf is the first 8 bytes of the world's SHA-256, big endian: stable
// across runs and architectures.
func digestOf(world []byte) uint64 {
	sum := sha256.Sum256(world)
	return binary.BigEndian.Uint64(sum[:8])
}

// Env returns the world context the engine queries.
func (e *Engine) Env() *Env { return e.env }

// Composer returns the layer stack the engine queries.
func (e *Engine) Composer() *Composer { return e.current().composer }

// Height returns the composed height modifier at q, in km.
func (e *Engine) Height(q Query) float64 { return e.current().composer.Z(q, e.env) }

// BaseElevation returns the base world's elevation at q, in km, through the
// registered smooth surface lookup. It is the surface the stack modifies.
func (e *Engine) BaseElevation(q Query) float64 {
	base, _ := e.env.SurfaceScalar(q.P, yaee.AttrElevation)
	return base
}

// Elevation returns the final surface elevation at q, in km: the base world's
// elevation interpolated at the point, plus the composed height modifier. It is
// the quantity a tile draws, for a client that wants one point rather than a
// grid.
func (e *Engine) Elevation(q Query) float64 {
	return e.BaseElevation(q) + e.Height(q)
}

// Contributions returns the entries that acted at q, in stack order, with the
// change each made to the composed value. It is the decomposition of Height.
func (e *Engine) Contributions(q Query) []Contribution {
	return e.current().composer.Evaluate(q, e.env).Contributions
}

// Surface writes, for each query, the base world's elevation to base, the
// composed height modifier to dz, and the final elevation to height (base +
// dz), all in km. It is the batch primitive: one call for a grid of points. The
// answers are independent, so they are computed in parallel, and each output
// index is written by exactly one goroutine. A nil output slice is skipped, and
// the shortest slice length wins.
func (e *Engine) Surface(qs []Query, base, dz, height []float64) {
	n := len(qs)
	for _, s := range [][]float64{base, dz, height} {
		if s != nil {
			n = min(n, len(s))
		}
	}
	workers := min(runtime.GOMAXPROCS(0), n)
	if workers < 1 {
		return
	}
	run := func(start int, composer *Composer) {
		for i := start; i < n; i += workers {
			b := e.BaseElevation(qs[i])
			d := composer.Z(qs[i], e.env)
			if base != nil {
				base[i] = b
			}
			if dz != nil {
				dz[i] = d
			}
			if height != nil {
				height[i] = b + d
			}
		}
	}
	// One composer for the whole batch: a concurrent SetStack must not split it.
	composer := e.current().composer
	if workers == 1 {
		run(0, composer)
		return
	}
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			run(w, composer)
		}()
	}
	wg.Wait()
}

// Info returns the oracle records at q: world facts first, then each acting
// layer in stack order.
func (e *Engine) Info(q Query) Report { return e.current().composer.Info(q, e.env) }

// Classes returns the oracle class names the stack declares, in stack order
// and without duplicates. It is empty when no layer reports information.
func (e *Engine) Classes() []string {
	var classes []string
	seen := make(map[string]bool)
	for _, entry := range e.current().composer.Entries() {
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

// Stack returns a copy of the current layer stack.
func (e *Engine) Stack() []Layer { return cloneLayers(e.current().layers) }

// SetStack replaces the stack for later queries. The new stack is built before
// it is installed, so on error the old stack stays and keeps serving. It is
// safe to call while other goroutines query: each query reads one stack.
func (e *Engine) SetStack(layers []Layer) error {
	composer, err := Build(e.env, layers)
	if err != nil {
		return err
	}
	e.state.Store(&engineState{layers: cloneLayers(layers), composer: composer})
	return nil
}

// cloneLayers copies a stack and each layer's params, so a caller's later
// change cannot leak into a stored stack.
func cloneLayers(layers []Layer) []Layer {
	out := make([]Layer, len(layers))
	for i, layer := range layers {
		out[i] = layer
		if layer.Params != nil {
			out[i].Params = make(Params, len(layer.Params))
			for name, value := range layer.Params {
				out[i].Params[name] = value
			}
		}
	}
	return out
}
