// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"math"
	"sync"
)

// MeanSpacingKm returns the mean distance between neighbouring samples in km,
// from the sphere's area and the sample count.
func (e *Env) MeanSpacingKm() float64 {
	e.spacingOnce.Do(func() {
		n := float64(e.World.NumSamples())
		radius := e.World.Config.Radius
		if !(n > 0) || !(radius > 0) {
			return
		}
		e.spacingKm = math.Sqrt(4 * math.Pi * radius * radius / n)
	})
	return e.spacingKm
}

// contextEntry is one lazily built shared value.
type contextEntry struct {
	once  sync.Once
	value any
	err   error
}

// Context returns a named value shared by everything using this Env, building
// it at most once. Layers that need the same expensive derived field, such as
// a smoothed path, share it here instead of rebuilding it per layer. build is
// called at most once per name; a name is a package-qualified identifier.
func (e *Env) Context(name string, build func() (any, error)) (any, error) {
	e.contextMu.Lock()
	if e.contexts == nil {
		e.contexts = make(map[string]*contextEntry)
	}
	entry, ok := e.contexts[name]
	if !ok {
		entry = &contextEntry{}
		e.contexts[name] = entry
	}
	e.contextMu.Unlock()
	entry.once.Do(func() { entry.value, entry.err = build() })
	return entry.value, entry.err
}
