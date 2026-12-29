// SPDX-License-Identifier: AGPL-3.0-or-later

// Package erosion routes water over a yaee world and erodes its land with the
// stream-power law.
package erosion

import (
	"context"
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
)

// Params configures a Run.
type Params struct {
	// K is the stream-power erodibility.
	K float64
	// M is the drainage-area exponent.
	M float64
	// Uplift is the rock uplift rate, in km/My. 0 wears the relief down.
	Uplift float64
	// Dt is the length of one step, in My.
	Dt float64
	// Steps is the number of steps.
	Steps int
	// Diffusion is the hillslope diffusivity, in km²/My. 0 turns hillslope
	// diffusion off.
	Diffusion float64
	// RockFactors multiplies the stream-power erodibility for each rock_type
	// value, indexed by it. It is nil or empty for no effect; an index past
	// its end has no effect. Values below 1 make that rock harder.
	RockFactors []float64
	// SoilDiffusion is the saturated soil diffusivity, in km²/My. 0 turns
	// soil transport off.
	SoilDiffusion float64
	// SoilDecayDepth is the soil depth at which transport is about 63% of
	// its saturated value, in km. It must be positive when soil transport or
	// production is on.
	SoilDecayDepth float64
	// SoilProduction is the bare-bedrock soil production rate, in km/My. 0
	// turns soil production off.
	SoilProduction float64
	// RunoffAttribute names a per-sample float64 attribute that multiplies
	// drainage area to give discharge. Empty means uniform runoff.
	RunoffAttribute string
	// HeightAttribute names the per-sample float64 attribute erosion acts on.
	// Empty means "elevation".
	HeightAttribute string
	// UpliftAttribute names a per-sample float64 attribute of uplift in
	// km/My, multiplied by UpliftScale and used instead of Uplift. In a yaee
	// world, "uplift" is the subduction uplift of the last tectonic step, so
	// using it assumes that rate persists. Empty leaves Uplift in charge.
	UpliftAttribute string
	// UpliftScale multiplies UpliftAttribute. 1 uses the attribute as written.
	UpliftScale float64
	// TransportLength is the distance over which a sediment pulse settles,
	// in km. 0 leaves the material where the fluvial step removed it: no
	// deposition and no lake filling.
	TransportLength float64
}

// Inputs are the per-sample fields RunOnMesh uses in place of the attributes
// Run reads from a yaee world. Each nil slice selects the default stated.
type Inputs struct {
	// RockFactor is the per-sample multiplier on K. nil means 1.
	RockFactor []float64
	// Runoff is the per-sample multiplier on drainage area. nil means 1.
	Runoff []float64
	// Uplift is the per-sample uplift rate in km/My. nil uses Params.Uplift.
	Uplift []float64
	// Soil is the per-sample initial soil depth in km. nil means 0.
	Soil []float64
}

// Result is the outcome of Run.
type Result struct {
	// Elevation is the eroded surface, one value per sample, in km.
	Elevation []float64
	// Receiver is the final sample each sample drains to, or -1 at base
	// level.
	Receiver []int32
	// DrainageArea is the final upstream area, in km².
	DrainageArea []float64
	// Soil is the final soil depth, in km, or nil when no soil process ran.
	Soil []float64
	// Sediment is the final deposited sediment thickness, in km, or nil when
	// no deposition ran.
	Sediment []float64
	// FluvialErosion is the cumulative lowering by stream power, in km,
	// positive where the surface went down.
	FluvialErosion []float64
	// HillslopeChange is the cumulative surface change by hillslope
	// diffusion, in km, positive where it rose.
	HillslopeChange []float64
	// SoilChange is the cumulative surface change by soil transport, in km,
	// positive where it rose. It is zero when no soil process ran.
	SoilChange []float64
	// ErosionPower is the accumulated stream-power exposure, in km^(2m)·My:
	// the sum over steps of A^m·S·dt, with A in km². Divide an erosion
	// amount by it to get an effective erodibility.
	ErosionPower []float64
	// FilledElevation is the final surface after priority-flood filling of
	// depressions, in km. It is at least as high as Elevation everywhere.
	FilledElevation []float64
	// LakeDepth is the depth below the spill elevation, in km:
	// max(0, FilledElevation[i] - Elevation[i]). It is 0 outside a depression.
	LakeDepth []float64
	// Exported is the sediment volume that reached the sea, in km³.
	Exported float64
}

// Run erodes the land of w. It does not change w.
//
// Sea level, elevation 0, is the base level: a sample at or below it is an
// outlet, and land that erosion brings down to it stops there. Every sample
// therefore drains to the sea, unless the world has no sample at or below sea
// level, in which case the lowest sample is the outlet.
//
// It returns ctx.Err() if ctx is cancelled between steps.
func Run(ctx context.Context, w *yaee.World, p Params) (*Result, error) {
	if err := validateParams(p); err != nil {
		return nil, err
	}
	soilOn := p.SoilDiffusion > 0 || p.SoilProduction > 0
	heightName := p.HeightAttribute
	if heightName == "" {
		heightName = yaee.AttrElevation
	}
	attr := w.Attribute(heightName)
	if attr == nil || attr.Type != yaee.Float64 || attr.Components != 1 || len(attr.Float64s) != w.NumSamples() {
		return nil, fmt.Errorf("erosion: world has no usable %q attribute", heightName)
	}
	mesh, err := NewMesh(w)
	if err != nil {
		return nil, err
	}
	factor, err := rockFactor(w, p.RockFactors)
	if err != nil {
		return nil, err
	}
	runoff, err := runoffField(w, p.RunoffAttribute)
	if err != nil {
		return nil, err
	}
	uplift, err := upliftField(w, p.UpliftAttribute, p.UpliftScale)
	if err != nil {
		return nil, err
	}
	var soil []float64
	if soilOn {
		soil = make([]float64, len(attr.Float64s))
		if a := w.Attribute(AttrSoilDepth); a != nil && a.Type == yaee.Float64 && a.Components == 1 && len(a.Float64s) == len(soil) {
			copy(soil, a.Float64s)
		}
	}
	return RunOnMesh(ctx, mesh, attr.Float64s, nil, Inputs{
		RockFactor: factor,
		Runoff:     runoff,
		Uplift:     uplift,
		Soil:       soil,
	}, p)
}

// RunOnMesh erodes the land of z over mesh. It does not change z, outlets or
// the slices in in.
//
// A sample is an outlet when it is listed in outlets or when its elevation is
// at or below sea level (0): outlets[i] || z[i] <= 0. With nil outlets this
// is exactly z[i] <= 0, as in Run. It returns ctx.Err() if ctx is cancelled
// between steps.
func RunOnMesh(ctx context.Context, mesh *Mesh, z []float64, outlets []bool, in Inputs, p Params) (*Result, error) {
	if err := validateParams(p); err != nil {
		return nil, err
	}
	if mesh == nil {
		return nil, fmt.Errorf("erosion: mesh is nil")
	}
	n := mesh.Samples()
	if n == 0 {
		return nil, fmt.Errorf("erosion: mesh has no samples")
	}
	if len(z) != n {
		return nil, fmt.Errorf("erosion: z has %d values, want %d", len(z), n)
	}
	if outlets != nil && len(outlets) != n {
		return nil, fmt.Errorf("erosion: outlets has %d values, want %d", len(outlets), n)
	}
	if err := validateInput("RockFactor", in.RockFactor, n); err != nil {
		return nil, err
	}
	if err := validateInput("Runoff", in.Runoff, n); err != nil {
		return nil, err
	}
	if err := validateInput("Uplift", in.Uplift, n); err != nil {
		return nil, err
	}
	if err := validateInput("Soil", in.Soil, n); err != nil {
		return nil, err
	}

	soilOn := p.SoilDiffusion > 0 || p.SoilProduction > 0
	z = append([]float64(nil), z...)
	sea := make([]bool, n)
	setSea := func() {
		for i, v := range z {
			sea[i] = v <= 0 || (outlets != nil && outlets[i])
		}
	}
	setSea()
	var soil []float64
	if soilOn {
		soil = make([]float64, n)
		if in.Soil != nil {
			copy(soil, in.Soil)
		}
	}
	power := make([]float64, n)
	law := StreamPower{K: p.K, M: p.M, Uplift: p.Uplift, UpliftField: in.Uplift, Factor: in.RockFactor, Runoff: in.Runoff, Power: power}
	creep := Hillslope{D: p.Diffusion}
	soilLaw := SoilHillslope{Diffusivity: p.SoilDiffusion, DecayDepth: p.SoilDecayDepth, Production: p.SoilProduction}
	var sediment, before []float64
	exported := 0.0
	if p.TransportLength > 0 {
		sediment = make([]float64, n)
	}
	before = make([]float64, n)
	fluvial := make([]float64, n)
	hillslopeChange := make([]float64, n)
	soilChange := make([]float64, n)
	var routing *Routing
	for step := 0; step < p.Steps; step++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		copy(before, z)
		routing = Route(mesh, z, sea)
		law.Step(z, routing, p.Dt)
		for i := range z {
			fluvial[i] += before[i] - z[i]
		}
		if sediment != nil {
			deposit(mesh, z, before, routing, p.TransportLength, sediment, &exported)
		}
		copy(before, z)
		creep.Step(z, mesh, p.Dt)
		for i := range z {
			hillslopeChange[i] += z[i] - before[i]
		}
		if soilOn {
			copy(before, z)
			soilLaw.Step(z, soil, mesh, p.Dt)
			for i := range z {
				soilChange[i] += z[i] - before[i]
			}
		}
		setSea()
	}
	routing = Route(mesh, z, sea)
	filled := append([]float64(nil), routing.Filled...)
	lakeDepth := make([]float64, n)
	for i := range z {
		if d := filled[i] - z[i]; d > 0 {
			lakeDepth[i] = d
		}
	}
	return &Result{
		Elevation:       z,
		Receiver:        routing.Receiver,
		DrainageArea:    routing.Area,
		Soil:            soil,
		Sediment:        sediment,
		FluvialErosion:  fluvial,
		HillslopeChange: hillslopeChange,
		SoilChange:      soilChange,
		ErosionPower:    power,
		FilledElevation: filled,
		LakeDepth:       lakeDepth,
		Exported:        exported,
	}, nil
}

// validateParams checks the configuration limits shared by Run and RunOnMesh.
func validateParams(p Params) error {
	switch {
	case p.K < 0:
		return fmt.Errorf("erosion: K is negative: %v", p.K)
	case p.M < 0:
		return fmt.Errorf("erosion: M is negative: %v", p.M)
	case p.Uplift < 0:
		return fmt.Errorf("erosion: Uplift is negative: %v", p.Uplift)
	case p.Dt < 0:
		return fmt.Errorf("erosion: Dt is negative: %v", p.Dt)
	case p.Steps < 0:
		return fmt.Errorf("erosion: Steps is negative: %d", p.Steps)
	case p.Diffusion < 0:
		return fmt.Errorf("erosion: Diffusion is negative: %v", p.Diffusion)
	case p.SoilDiffusion < 0:
		return fmt.Errorf("erosion: SoilDiffusion is negative: %v", p.SoilDiffusion)
	case p.SoilDecayDepth < 0:
		return fmt.Errorf("erosion: SoilDecayDepth is negative: %v", p.SoilDecayDepth)
	case p.SoilProduction < 0:
		return fmt.Errorf("erosion: SoilProduction is negative: %v", p.SoilProduction)
	case p.TransportLength < 0:
		return fmt.Errorf("erosion: TransportLength is negative: %v", p.TransportLength)
	case p.UpliftScale < 0 || math.IsNaN(p.UpliftScale) || math.IsInf(p.UpliftScale, 0):
		return fmt.Errorf("erosion: UpliftScale must be finite and at least 0: %v", p.UpliftScale)
	}
	if (p.SoilDiffusion > 0 || p.SoilProduction > 0) && p.SoilDecayDepth <= 0 {
		return fmt.Errorf("erosion: SoilDecayDepth must be positive when soil processes are on")
	}
	return nil
}

// validateInput checks an optional per-sample input field: nil is accepted,
// otherwise it must have n finite, non-negative values.
func validateInput(name string, values []float64, n int) error {
	if values == nil {
		return nil
	}
	if len(values) != n {
		return fmt.Errorf("erosion: %s has %d values, want %d", name, len(values), n)
	}
	for i, v := range values {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("erosion: %s[%d] must be finite and non-negative: %v", name, i, v)
		}
	}
	return nil
}

// rockFactor turns the per-rock-type factors into one multiplier per sample.
func rockFactor(w *yaee.World, factors []float64) ([]float64, error) {
	if len(factors) == 0 {
		return nil, nil
	}
	for i, f := range factors {
		if f < 0 {
			return nil, fmt.Errorf("erosion: RockFactors[%d] is negative: %v", i, f)
		}
	}
	attr := w.Attribute(yaee.AttrRockType)
	if attr == nil || attr.Type != yaee.Uint8 || attr.Components != 1 || len(attr.Uint8s) != w.NumSamples() {
		return nil, fmt.Errorf("erosion: RockFactors need a usable %q attribute", yaee.AttrRockType)
	}
	out := make([]float64, len(attr.Uint8s))
	for i, rock := range attr.Uint8s {
		out[i] = 1
		if int(rock) < len(factors) {
			out[i] = factors[rock]
		}
	}
	return out, nil
}

// runoffField reads the named per-sample runoff attribute. An empty name
// gives uniform runoff.
func runoffField(w *yaee.World, name string) ([]float64, error) {
	if name == "" {
		return nil, nil
	}
	a := w.Attribute(name)
	if a == nil || a.Type != yaee.Float64 || a.Components != 1 || len(a.Float64s) != w.NumSamples() {
		return nil, fmt.Errorf("erosion: world has no usable %q attribute", name)
	}
	for i, v := range a.Float64s {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("erosion: %s[%d] is not a finite non-negative runoff: %v", name, i, v)
		}
	}
	return a.Float64s, nil
}

// upliftField reads the named per-sample uplift attribute, scaled. An empty
// name gives nil.
func upliftField(w *yaee.World, name string, scale float64) ([]float64, error) {
	if name == "" {
		return nil, nil
	}
	if scale < 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return nil, fmt.Errorf("erosion: uplift scale must be finite and at least 0: %v", scale)
	}
	a := w.Attribute(name)
	if a == nil || a.Type != yaee.Float64 || a.Components != 1 || len(a.Float64s) != w.NumSamples() {
		return nil, fmt.Errorf("erosion: world has no usable %q attribute", name)
	}
	out := make([]float64, len(a.Float64s))
	for i, v := range a.Float64s {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("erosion: %s[%d] is not a finite non-negative uplift: %v", name, i, v)
		}
		out[i] = v * scale
	}
	return out, nil
}
