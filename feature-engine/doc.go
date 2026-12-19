// SPDX-License-Identifier: AGPL-3.0-or-later

// Package fengine composes procedural geological feature layers over a
// generated yaee world and answers queries about the result.
//
// A world comes from yaee. An Env wraps it with the shared, read-only context
// layers read: nearest samples, interpolated attributes, and derived fields
// built once. A Layer names a registered feature type and its tuning. Build
// turns a []Layer into a Composer, an ordered stack of features. The Composer
// answers two channels about the same stack:
//
//   - topology: Z and Evaluate return the composed height modifier in km;
//   - oracle: Info returns the facts and potentials at a point and depth.
//
// An Engine couples a packed Artifact (a world datafile and a stack) with both
// channels and adds region extraction. It is the small facade for clients that
// do not need to construct layers themselves.
//
// Features are pure and deterministic: the same point, parameters, and world
// give the same result, with no clock, global random source, or mutable state.
// The model is a height field, so there are no overhangs. Subsurface features
// such as caves or ore veins are separate volume records, not folds of the
// surface.
//
// # Public API
//
// The stable surface is grouped below. The names in the last group are
// extension points for layer authors, not a client facade: a layer package
// imports this one and registers itself from init.
//
// Opening an artifact:
//
//	Artifact, Artifact.Encode, Decode
//	Open, NewEngine, Engine, Engine.Height, Engine.Info, Engine.Regions,
//	Engine.Classes, Engine.Env, Engine.Composer
//
// Composing a stack:
//
//	Layer, Params, Mode, ModeAdd, ModeAttenuate, ParseMode
//	Build, Composer, New, Entry, Query, Point, Modifier, Result, Contribution
//
// Reading the world:
//
//	Env, NewEnv
//
// The oracle:
//
//	Kind, Fact, Potential, Record, Report, InfoFeature, ClassFeature, WorldInfo
//
// Regions:
//
//	Raster, NewRaster, Region, Regions, RegionsOf
//
// Writing a layer:
//
//	Feature, AmplitudeFeature, CoverageFeature, Constructor,
//	Register, Describe, FeatureInfo, ParamSpec, Types, Info,
//	Cap, WholeSphere
//
// Names are added, never removed or renamed: removing or renaming one is a
// breaking change. The artifact format is versioned and specified in
// docs/artifact.md; the record schema is in docs/oracle-contract.md and
// docs/facts-schema.md.
//
// # Concurrency
//
// After construction, Env, Composer, and Engine are safe for concurrent
// queries: they hold no mutable per-query state, and the context an Env builds
// lazily is serialised. Build constructs layers concurrently. A Feature's Eval
// must be pure, as the layer contract requires, for concurrent queries to
// agree.
//
// # C and Python
//
// The cgo-only package capi exposes the Engine as a C ABI: opaque handles,
// error strings, and explicit free functions. The python directory wraps that
// ABI with ctypes.
package fengine
