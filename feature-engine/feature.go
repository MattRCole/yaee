// SPDX-License-Identifier: AGPL-3.0-or-later

package fengine

import (
	"math"
	"sync"

	"github.com/maloquacious/yaee"
)

// Point is a location in a world.
type Point struct {
	// P is a unit direction from the centre of the sphere, in the same axes
	// as yaee.World.Positions.
	P [3]float64

	// Depth is how far below the surface the point lies, in km. 0 is the
	// surface and positive is into the crust. A surface-only feature
	// ignores it.
	Depth float64
}

// Query is a question about one direction at one level of detail.
type Query struct {
	Point

	// SpacingKm is the distance between the queried points, in km: the
	// level of detail. A feature whose shortest wavelength is below twice
	// this is left out. 0 asks for the finest detail the stack has.
	SpacingKm float64
}

// Cap is a spherical cap: the directions within Radius radians of Center.
// Radius Pi is the whole sphere. A zero cap contains nothing.
type Cap struct {
	// Center is a unit direction; it is ignored when Radius is Pi.
	Center [3]float64

	// Radius is the angular radius in radians, from 0 to Pi.
	Radius float64
}

// WholeSphere returns a cap that contains every direction.
func WholeSphere() Cap { return Cap{Radius: math.Pi} }

// Contains reports whether p, a unit direction, lies in the cap.
func (c Cap) Contains(p [3]float64) bool {
	if c.Radius >= math.Pi {
		return true
	}
	return c.Center[0]*p[0]+c.Center[1]*p[1]+c.Center[2]*p[2] >= math.Cos(c.Radius)
}

// Modifier is one feature's contribution at a point.
type Modifier struct {
	// DZ is the signed height change in km: positive raises, negative lowers.
	DZ float64

	// Influence is the strength of the feature's mask at the point, from 0
	// to 1. It is 0 where the feature does not apply.
	Influence float64
}

// Feature is one procedural geological feature.
type Feature interface {
	// Name is the registered type name, such as "andean_belt".
	Name() string

	// Eval returns the feature's height modifier at q. It applies its own
	// band limit, from q.SpacingKm, before any non-linear step. It must not
	// change env or any state the feature keeps between calls.
	Eval(q Query, env *Env) Modifier

	// ScaleKm is the shortest wavelength, in km, of the feature's principal
	// shape. 0 means it has no band limit. The composer drops the feature
	// when ScaleKm is below twice the query spacing. Detail finer than the
	// principal shape, such as noise octaves, is banded inside Eval.
	ScaleKm() float64

	// Bounds is a cap outside which the feature's Influence is 0.
	Bounds() Cap
}

// AmplitudeFeature is a Feature whose output has a characteristic amplitude
// in km. A stack entry's amplitude_km is applied relative to it, so a layer's
// strength can change without rebuilding it.
type AmplitudeFeature interface {
	Feature

	// AmplitudeKm is the feature's own characteristic amplitude, in km.
	AmplitudeKm() float64
}

// CoverageFeature is a Feature that declares the share of the sphere its
// influence is expected to cover, from 0 to 1. A declaration of [0, 0] means
// the layer never affects the surface. The declaration is checked against a
// measured coverage, so a mask that swallows the sphere - or one that silently
// stops acting - fails loudly instead of passing review as fuzz.
type CoverageFeature interface {
	Feature

	// Coverage returns the least and greatest expected share of the sphere's
	// area where Influence is above the review cutoff.
	Coverage() (min, max float64)
}

// Env is the shared, read-only context of one world. Mesh-wide values that
// layers share are computed on first use and cached, so building many layers
// over one Env does that work once.
//
// An Env is safe for concurrent use after NewEnv returns.
type Env struct {
	// World is the world the layers read.
	World *yaee.World

	// Locator finds the samples around a direction in World. NewEnv builds
	// it once and every layer shares it.
	Locator *yaee.Locator

	spacingOnce sync.Once
	spacingKm   float64
	contextMu   sync.Mutex
	contexts    map[string]*contextEntry
}

// NewEnv builds the context for w.
func NewEnv(w *yaee.World) (*Env, error) {
	loc, err := yaee.NewLocator(w)
	if err != nil {
		return nil, err
	}
	return &Env{World: w, Locator: loc}, nil
}

// Radius returns the sphere radius in km.
func (e *Env) Radius() float64 { return e.World.Config.Radius }

// SampleWeights returns the triangle of samples that contains p and the
// barycentric weight of each of its three corners. An invalid direction (a
// non-finite coordinate, which the locator reports as -1) gives zero corners
// and weights instead of a panic.
func (e *Env) SampleWeights(p [3]float64) ([3]int32, [3]float64) {
	tri, weights := e.Locator.Locate(p[0], p[1], p[2])
	if tri < 0 || tri >= len(e.World.Triangles) {
		return [3]int32{}, [3]float64{}
	}
	return e.World.Triangles[tri], weights
}

// NearestSample returns the index of the sample nearest to p.
func (e *Env) NearestSample(p [3]float64) int {
	return e.Locator.Nearest(p[0], p[1], p[2])
}

// Scalar returns the value at p of the named float64 attribute with one
// component, interpolated over the containing triangle. ok is false if the
// world has no such attribute.
func (e *Env) Scalar(p [3]float64, name string) (value float64, ok bool) {
	a := e.World.Attribute(name)
	if a == nil || a.Type != yaee.Float64 || a.Components != 1 {
		return 0, false
	}
	corners, weights := e.SampleWeights(p)
	return weights[0]*a.Float64s[corners[0]] +
		weights[1]*a.Float64s[corners[1]] +
		weights[2]*a.Float64s[corners[2]], true
}

// surfaceLookup is the optional smooth surface lookup, registered by a layer
// package that implements one.
var surfaceLookup func(*Env, [3]float64, string) (float64, bool)

// RegisterSurfaceLookup installs the smooth surface lookup that SurfaceScalar
// uses. A layer package calls it from init; a program that imports no layer
// package keeps the triangle interpolation.
func RegisterSurfaceLookup(lookup func(env *Env, p [3]float64, name string) (float64, bool)) {
	surfaceLookup = lookup
}

// SurfaceScalar returns the value at p of the named float64 attribute with one
// component, through the registered smooth lookup when there is one, and over
// the containing triangle otherwise. It is the base lookup the renderer and
// downstream clients use; ok is false if the world has no such attribute.
func (e *Env) SurfaceScalar(p [3]float64, name string) (value float64, ok bool) {
	if surfaceLookup != nil {
		return surfaceLookup(e, p, name)
	}
	return e.Scalar(p, name)
}

// Categorical returns the value at p of the named uint8 attribute with one
// component, taken from the nearest sample. ok is false if the world has no
// such attribute, or p is an invalid direction.
func (e *Env) Categorical(p [3]float64, name string) (value uint8, ok bool) {
	a := e.World.Attribute(name)
	if a == nil || a.Type != yaee.Uint8 || a.Components != 1 {
		return 0, false
	}
	at := e.NearestSample(p)
	if at < 0 || at >= len(a.Uint8s) {
		return 0, false
	}
	return a.Uint8s[at], true
}
