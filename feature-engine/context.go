// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"math"
	"sync"

	"github.com/maloquacious/yaee"
)

// Neighbours returns the sample adjacency of the triangulation in compressed
// rows: the neighbours of sample i are neighbours[offsets[i]:offsets[i+1]].
// An edge shared by two triangles appears twice, once from each side, which
// the distance searches tolerate.
func (e *Env) Neighbours() (offsets, neighbours []int32) {
	e.neighboursOnce.Do(func() {
		n := e.World.NumSamples()
		degree := make([]int32, n)
		for _, tri := range e.World.Triangles {
			for edge := range 3 {
				degree[tri[edge]]++
				degree[tri[(edge+1)%3]]++
			}
		}
		e.offsets = make([]int32, n+1)
		for i := range n {
			e.offsets[i+1] = e.offsets[i] + degree[i]
		}
		e.adjacency = make([]int32, e.offsets[n])
		fill := make([]int32, n)
		copy(fill, e.offsets[:n])
		for _, tri := range e.World.Triangles {
			for edge := range 3 {
				a, b := tri[edge], tri[(edge+1)%3]
				e.adjacency[fill[a]] = b
				fill[a]++
				e.adjacency[fill[b]] = a
				fill[b]++
			}
		}
	})
	return e.offsets, e.adjacency
}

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

// OceanDistances returns, for every sample, the graph distance in km to the
// nearest oceanic sample; oceanic samples are 0, so it measures how far inland
// a sample is. It is nil when the world has no crust type attribute.
func (e *Env) OceanDistances() []float64 {
	e.oceanOnce.Do(func() {
		crust := e.World.Attribute(yaee.AttrCrustType)
		if crust == nil || crust.Type != yaee.Uint8 || crust.Components != 1 {
			return
		}
		e.ocean = e.meshDistances(func(i int) bool { return crust.Uint8s[i] == yaee.CrustOceanic })
	})
	return e.ocean
}

// meshDistances returns the graph distance in km from every sample to the
// nearest sample for which isSource holds, or nil when there is none.
func (e *Env) meshDistances(isSource func(int) bool) []float64 {
	n := e.World.NumSamples()
	offsets, neighbours := e.Neighbours()
	hops := make([]int32, n)
	queue := make([]int32, 0, n)
	for i := range n {
		hops[i] = -1
		if isSource(i) {
			hops[i] = 0
			queue = append(queue, int32(i))
		}
	}
	if len(queue) == 0 {
		return nil
	}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		for k := offsets[i]; k < offsets[i+1]; k++ {
			j := neighbours[k]
			if hops[j] < 0 {
				hops[j] = hops[i] + 1
				queue = append(queue, j)
			}
		}
	}
	spacing := e.MeanSpacingKm()
	distances := make([]float64, n)
	for i, h := range hops {
		if h < 0 {
			distances[i] = math.Inf(1)
			continue
		}
		distances[i] = float64(h) * spacing
	}
	return distances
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
