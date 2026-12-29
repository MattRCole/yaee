// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"context"
	"fmt"
	"math"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/internal/climate"
	"github.com/mattrcole/yaee/internal/core/sphere"
)

// Domain is an erosion mesh built independently of the world's own sample
// mesh. It carries a spherical triangulation, the initial elevation at each
// node, explicit base-level outlets, and per-node erosion inputs sampled from
// a yaee world. A Domain lets erosion run at any spacing, not just the world's
// Config.SampleSpacing.
type Domain struct {
	// Positions is the unit-vector position of each domain node, in the same
	// order as the mesh.
	Positions [][3]float64
	// Triangles indexes Positions: each entry gives the three corners of one
	// triangle, counter-clockwise seen from outside the sphere.
	Triangles [][3]int32
	// Mesh is the adjacency and spherical area of the domain triangulation.
	Mesh *Mesh
	// Elevation is the initial surface height at each node, in km. It is 0 at
	// shoreline nodes and the height attribute's value elsewhere.
	Elevation []float64
	// Outlets marks the base-level nodes: shoreline nodes and every node
	// whose initial Elevation is at or below sea level.
	Outlets []bool
	// CoastBuffer marks the dense ocean nodes added in the buffer beyond the
	// shoreline. It is nil when the buffer was not built.
	CoastBuffer []bool
	// CoastBufferKm is the width of the ocean buffer in km; 0 when disabled.
	CoastBufferKm float64
	// BufferNodes is the number of nodes with CoastBuffer true.
	BufferNodes int
	// JitterFraction is the maximum tangent-plane displacement of a candidate
	// node as a fraction of SpacingKm. 0 means the exact Fibonacci lattice.
	JitterFraction float64
	// JitterSeed is the effective seed used to draw the jitter offsets: the
	// world's Config.Seed XOR the requested DomainOptions.Seed.
	JitterSeed uint64
	// Inputs holds the per-node fields sampled from the source world. A nil
	// field means the default stated on Inputs.
	Inputs Inputs
	// SpacingKm is the nominal node spacing requested when the domain was
	// built, in km.
	SpacingKm float64
	// RadiusKm is the radius of the sphere, in km.
	RadiusKm float64
	// HeightAttribute is the resolved name of the world attribute whose values
	// were sampled into Elevation.
	HeightAttribute string
	// LandNodes is the number of nodes whose initial Elevation is greater
	// than 0.
	LandNodes int
	// OutletNodes is the number of nodes with Outlets true.
	OutletNodes int
}

// DefaultDomainJitterFraction is the default maximum tangent-plane
// displacement of a candidate node as a fraction of SpacingKm. It keeps
// neighbouring nodes farther apart than the 0.25·SpacingKm dedupe radius.
const DefaultDomainJitterFraction = 0.25

// DomainOptions configures BuildContinentDomainWithOptions.
type DomainOptions struct {
	// SpacingKm is the domain node spacing, in km. It must be finite and
	// positive.
	SpacingKm float64
	// CoastBufferKm is how far beyond the shoreline, in km, to keep dense
	// ocean candidate nodes in the domain mesh. 0 disables the buffer. It
	// must be finite and non-negative.
	CoastBufferKm float64
	// JitterFraction is the maximum tangent-plane displacement of each
	// Fibonacci candidate node, as a fraction of SpacingKm. 0 keeps the exact
	// Fibonacci lattice. It must be finite and non-negative. Values above
	// about 0.375 can move neighbouring candidates within the dedupe radius,
	// so some nodes are dropped.
	JitterFraction float64
	// Seed salts the world's Config.Seed for the jitter offsets. 0 uses the
	// world's seed unchanged.
	Seed uint64
	// HeightAttribute is the world attribute holding surface height, in km.
	// When empty it uses p.HeightAttribute, or yaee.AttrElevation when that is
	// empty too. The resolved name is stored in Domain.HeightAttribute.
	HeightAttribute string
	// HeightAt, when non-nil, supplies the surface height in km at a unit
	// direction. It replaces barycentric interpolation of the height
	// attribute for land filtering, ocean points, and Domain.Elevation. A
	// false ok treats the point as absent; NaN or infinite returned heights
	// are errors.
	HeightAt func(pos [3]float64) (float64, bool)
	// ClimateDir is a directory holding a CLIMGRID climate grid written by
	// internal/climate. When non-empty and p.RunoffAttribute is empty,
	// Domain.Inputs.Runoff is annual precipitation divided by the grid's
	// land mean precipitation at each domain node.
	ClimateDir string
	// DownscaledClimateDir is a directory holding a CLIMDOWN downscaled
	// climate artifact written by internal/climate. When non-empty,
	// p.RunoffAttribute is empty, and the artifact's node count and positions
	// hash match the built domain, Domain.Inputs.Runoff is the artifact's
	// runoff. If it does not match, ClimateDir is used instead when set;
	// otherwise the build fails.
	DownscaledClimateDir string
}

// BuildContinentDomain builds an erosion domain around the land of w at the
// given node spacing in km. It is a shortcut for
// BuildContinentDomainWithOptions(w, p, DomainOptions{SpacingKm: spacingKm,
// JitterFraction: DefaultDomainJitterFraction}).
//
// BuildContinentDomain does not change w. It is deterministic: the same world,
// spacing and params give the same domain in the same node order.
func BuildContinentDomain(w *yaee.World, spacingKm float64, p Params) (*Domain, error) {
	return BuildContinentDomainWithOptions(w, p, DomainOptions{
		SpacingKm:      spacingKm,
		JitterFraction: DefaultDomainJitterFraction,
	})
}

// BuildContinentDomainWithOptions builds an erosion domain around the land of
// w at opts.SpacingKm. The domain is a spherical Fibonacci candidate lattice
// filtered to the surface height above sea level, plus the world's PATH
// shoreline resampled as zero-elevation coast outlets, plus a sparse ocean
// point set so the triangulation covers the whole sphere. The surface height
// comes from opts.HeightAt when non-nil, otherwise from barycentric
// interpolation of the resolved height attribute named by
// opts.HeightAttribute, p.HeightAttribute, or yaee.AttrElevation. Inputs named
// by p are sampled onto the domain nodes; continuous fields are interpolated
// barycentrically and the categorical rock type takes the nearest sample.
//
// When opts.ClimateDir is non-empty and p.RunoffAttribute is empty, runoff is
// sampled from the climate grid instead of a world attribute. It does not
// change w or modify opts.
func BuildContinentDomainWithOptions(w *yaee.World, p Params, opts DomainOptions) (*Domain, error) {
	if w == nil {
		return nil, fmt.Errorf("erosion: nil world")
	}
	spacingKm := opts.SpacingKm
	if math.IsNaN(spacingKm) || math.IsInf(spacingKm, 0) || spacingKm <= 0 {
		return nil, fmt.Errorf("erosion: spacing must be finite and positive: %v", spacingKm)
	}
	radius := w.Config.Radius
	if math.IsNaN(radius) || math.IsInf(radius, 0) || radius <= 0 {
		return nil, fmt.Errorf("erosion: world radius must be finite and positive: %v", radius)
	}
	if math.IsNaN(opts.CoastBufferKm) || math.IsInf(opts.CoastBufferKm, 0) || opts.CoastBufferKm < 0 {
		return nil, fmt.Errorf("erosion: coast buffer must be finite and non-negative: %v", opts.CoastBufferKm)
	}
	if math.IsNaN(opts.JitterFraction) || math.IsInf(opts.JitterFraction, 0) || opts.JitterFraction < 0 {
		return nil, fmt.Errorf("erosion: jitter fraction must be finite and non-negative: %v", opts.JitterFraction)
	}
	heightName := opts.HeightAttribute
	if heightName == "" {
		heightName = p.HeightAttribute
	}
	if heightName == "" {
		heightName = yaee.AttrElevation
	}
	attr := w.Attribute(heightName)
	if attr == nil || attr.Type != yaee.Float64 || attr.Components != 1 || len(attr.Float64s) != w.NumSamples() {
		return nil, fmt.Errorf("erosion: world has no usable %q attribute", heightName)
	}
	loc, err := yaee.NewLocator(w)
	if err != nil {
		return nil, fmt.Errorf("erosion: locate world: %w", err)
	}
	nFull := sphere.SampleCount(radius, spacingKm)
	if nFull < 4 {
		return nil, fmt.Errorf("erosion: spacing %g km gives %d candidate points, need at least 4", spacingKm, nFull)
	}
	if nFull > sphere.MaxPoints {
		return nil, fmt.Errorf("erosion: spacing %g km gives %d candidate points, above the limit %d", spacingKm, nFull, sphere.MaxPoints)
	}

	effectiveSeed := w.Config.Seed ^ opts.Seed
	jitterRadius := opts.JitterFraction * spacingKm / radius
	rngLand := domainJitterRand(effectiveSeed, domainJitterLandStream)
	rngCoast := domainJitterRand(effectiveSeed, domainJitterCoastStream)
	rngOcean := domainJitterRand(effectiveSeed, domainJitterOceanStream)

	var heightErr error
	heightAt := func(pos sphere.Vec) (float64, bool) {
		if opts.HeightAt != nil {
			h, ok := opts.HeightAt([3]float64{pos.X, pos.Y, pos.Z})
			if !ok {
				return 0, false
			}
			if math.IsNaN(h) || math.IsInf(h, 0) {
				if heightErr == nil {
					heightErr = fmt.Errorf("erosion: height at %v is not finite: %v", [3]float64{pos.X, pos.Y, pos.Z}, h)
				}
				return 0, false
			}
			return h, true
		}
		tri, wt := loc.Locate(pos.X, pos.Y, pos.Z)
		if tri < 0 || tri >= len(w.Triangles) {
			return 0, false
		}
		c := w.Triangles[tri]
		return wt[0]*attr.Float64s[c[0]] + wt[1]*attr.Float64s[c[1]] + wt[2]*attr.Float64s[c[2]], true
	}

	type domainNode struct {
		pos    sphere.Vec
		elev   float64
		outlet bool
		buffer bool
	}
	angularTolerance := 0.25 * spacingKm / radius
	dedupe := newPointDeduper(angularTolerance)
	nodes := make([]domainNode, 0, nFull/2)
	addNode := func(pos sphere.Vec, elev float64, outlet, buffer bool) bool {
		if pos.X == 0 && pos.Y == 0 && pos.Z == 0 {
			return false
		}
		if !dedupe.add(pos) {
			return false
		}
		nodes = append(nodes, domainNode{pos: pos, elev: elev, outlet: outlet, buffer: buffer})
		return true
	}
	var shorePoints []sphere.Vec
	landCount := 0
	addShore := func(pos sphere.Vec) {
		if opts.HeightAt == nil {
			// Without a height override, the PATH shoreline is the
			// zero-elevation boundary and stays exactly at sea level.
			if addNode(pos, 0, true, false) {
				shorePoints = append(shorePoints, pos)
			}
			return
		}
		h, ok := heightAt(pos)
		if !ok {
			return
		}
		// A feature stack can move the zero contour away from the base PATH
		// shoreline. Keep the sampled height instead of forcing 0: a point
		// raised above sea level is land, and one lowered below it is an
		// outlet at its real (negative) height. Forcing 0 here would cut a
		// ring through every feature that crosses the coast.
		if addNode(pos, h, h <= 0, false) {
			if h > 0 {
				landCount++
			}
			shorePoints = append(shorePoints, pos)
		}
	}

	// Shoreline points come first so the coast is kept exactly, deduplicated
	// only against itself.
	for _, path := range w.Paths {
		if path.Kind != yaee.PathShoreline || len(path.Controls) < 2 {
			continue
		}
		controls := path.Controls
		intervals := len(controls) - 1
		if path.Closed {
			intervals = len(controls)
		}
		for k := 0; k < intervals; k++ {
			a := controls[k]
			b := controls[(k+1)%len(controls)]
			p0 := normalize([3]float64{a.Position[0], a.Position[1], a.Position[2]})
			p1 := normalize([3]float64{b.Position[0], b.Position[1], b.Position[2]})
			m0 := [3]float64{a.Tangent[0], a.Tangent[1], a.Tangent[2]}
			m1 := [3]float64{b.Tangent[0], b.Tangent[1], b.Tangent[2]}
			steps := int(math.Ceil(radius * angle(p0, p1) / spacingKm))
			if steps < 1 {
				steps = 1
			}
			for s := 0; s < steps; s++ {
				t := float64(s) / float64(steps)
				v := sphericalHermite(p0, m0, p1, m1, t)
				addShore(sphere.Vec{X: v[0], Y: v[1], Z: v[2]})
			}
		}
		if !path.Closed {
			a := controls[len(controls)-1]
			p := normalize([3]float64{a.Position[0], a.Position[1], a.Position[2]})
			addShore(sphere.Vec{X: p[0], Y: p[1], Z: p[2]})
		}
	}
	if heightErr != nil {
		return nil, heightErr
	}

	// Land nodes from the full candidate lattice.
	for i := 0; i < nFull; i++ {
		pos := jitteredFibonacciPoint(i, nFull, jitterRadius, rngLand)
		h, ok := heightAt(pos)
		if !ok || h <= 0 {
			continue
		}
		if addNode(pos, h, false, false) {
			landCount++
		}
	}
	if heightErr != nil {
		return nil, heightErr
	}
	if landCount == 0 {
		return nil, fmt.Errorf("erosion: no land above sea level at spacing %g km", spacingKm)
	}

	// Dense ocean buffer just beyond the shoreline. It gives erosion fields a
	// continuous mesh across the coast instead of jumping from the dense land
	// mesh to the sparse ocean cover.
	if opts.CoastBufferKm > 0 {
		coastPoints := shorePoints
		if len(coastPoints) == 0 {
			for _, nd := range nodes {
				if nd.elev > 0 {
					coastPoints = append(coastPoints, nd.pos)
				}
			}
		}
		if len(coastPoints) > 0 {
			coast := newCoastBufferGrid(coastPoints, radius, opts.CoastBufferKm)
			for i := 0; i < nFull; i++ {
				pos := jitteredFibonacciPoint(i, nFull, jitterRadius, rngCoast)
				if !coast.within(pos) {
					continue
				}
				h, ok := heightAt(pos)
				if !ok || h > 0 {
					continue
				}
				addNode(pos, h, true, true)
			}
			if heightErr != nil {
				return nil, heightErr
			}
		}
	}

	// Sparse ocean points from a coarse Fibonacci lattice, so the points
	// surround the sphere centre and the triangulation covers the whole sphere.
	const oceanSamples = 512
	for i := 0; i < oceanSamples; i++ {
		pos := jitteredFibonacciPoint(i, oceanSamples, jitterRadius, rngOcean)
		h, ok := heightAt(pos)
		if !ok || h > 0 {
			continue
		}
		addNode(pos, h, true, false)
	}
	if heightErr != nil {
		return nil, heightErr
	}

	points := make([]sphere.Vec, len(nodes))
	for i, nd := range nodes {
		points[i] = nd.pos
	}
	tri, err := sphere.Triangulate(points)
	if err != nil {
		return nil, fmt.Errorf("erosion: triangulate domain: %w", err)
	}

	positions := make([][3]float64, len(nodes))
	elevation := make([]float64, len(nodes))
	outlets := make([]bool, len(nodes))
	coastBuffer := make([]bool, len(nodes))
	landNodes := 0
	outletNodes := 0
	bufferNodes := 0
	for i, nd := range nodes {
		positions[i] = [3]float64{nd.pos.X, nd.pos.Y, nd.pos.Z}
		elevation[i] = nd.elev
		if nd.outlet || elevation[i] <= 0 {
			outlets[i] = true
		}
		if nd.buffer {
			coastBuffer[i] = true
			bufferNodes++
		}
		if elevation[i] > 0 {
			landNodes++
		}
		if outlets[i] {
			outletNodes++
		}
	}
	triangles := make([][3]int32, tri.NumTriangles())
	for t := range triangles {
		triangles[t] = [3]int32{tri.Tri[3*t], tri.Tri[3*t+1], tri.Tri[3*t+2]}
	}
	mesh, err := NewMeshFromTriangles(positions, triangles, radius)
	if err != nil {
		return nil, err
	}

	var inputs Inputs
	if len(p.RockFactors) > 0 {
		field, err := rockFactor(w, p.RockFactors)
		if err != nil {
			return nil, err
		}
		rf := make([]float64, len(nodes))
		for i, nd := range nodes {
			nearest := loc.Nearest(nd.pos.X, nd.pos.Y, nd.pos.Z)
			if nearest < 0 || nearest >= len(field) {
				return nil, fmt.Errorf("erosion: cannot locate node %d in world", i)
			}
			rf[i] = field[nearest]
		}
		inputs.RockFactor = rf
	}
	if p.RunoffAttribute != "" {
		field, err := runoffField(w, p.RunoffAttribute)
		if err != nil {
			return nil, err
		}
		runoff, err := interpolateWorldField(w, loc, field, positions)
		if err != nil {
			return nil, err
		}
		inputs.Runoff = runoff
	} else {
		useDownscaled := false
		if opts.DownscaledClimateDir != "" {
			ds, err := climate.ReadDownscaled(opts.DownscaledClimateDir)
			if err != nil {
				return nil, fmt.Errorf("erosion: read downscaled climate %q: %w", opts.DownscaledClimateDir, err)
			}
			if ds.NodeCount == len(positions) && ds.DomainPositionsSHA256 == climate.HashPositions(positions) {
				inputs.Runoff = append([]float64(nil), ds.Runoff...)
				useDownscaled = true
			} else if opts.ClimateDir == "" {
				return nil, fmt.Errorf("erosion: downscaled climate %q does not match the domain (node_count %d, want %d)",
					opts.DownscaledClimateDir, ds.NodeCount, len(positions))
			}
		}
		if !useDownscaled && opts.ClimateDir != "" {
			grid, err := climate.Read(opts.ClimateDir)
			if err != nil {
				return nil, fmt.Errorf("erosion: read climate grid %q: %w", opts.ClimateDir, err)
			}
			landMeanPr := grid.LandMeanPr(func(pos [3]float64) bool {
				h, ok := heightAt(sphere.Vec{X: pos[0], Y: pos[1], Z: pos[2]})
				return ok && h > 0
			})
			if heightErr != nil {
				return nil, heightErr
			}
			if math.IsNaN(landMeanPr) || math.IsInf(landMeanPr, 0) || landMeanPr <= 0 {
				landMeanPr = 1
			}
			runoff := make([]float64, len(nodes))
			for i, nd := range nodes {
				sample := grid.Sample([3]float64{nd.pos.X, nd.pos.Y, nd.pos.Z})
				runoff[i] = sample.PrAnnual / landMeanPr
			}
			inputs.Runoff = runoff
		}
	}
	if p.UpliftAttribute != "" {
		field, err := upliftField(w, p.UpliftAttribute, p.UpliftScale)
		if err != nil {
			return nil, err
		}
		uplift, err := interpolateWorldField(w, loc, field, positions)
		if err != nil {
			return nil, err
		}
		inputs.Uplift = uplift
	}
	if p.SoilDiffusion > 0 || p.SoilProduction > 0 {
		if a := w.Attribute(AttrSoilDepth); a != nil && a.Type == yaee.Float64 && a.Components == 1 && len(a.Float64s) == w.NumSamples() {
			soil, err := interpolateWorldField(w, loc, a.Float64s, positions)
			if err != nil {
				return nil, err
			}
			inputs.Soil = soil
		}
	}

	return &Domain{
		Positions:       positions,
		Triangles:       triangles,
		Mesh:            mesh,
		Elevation:       elevation,
		Outlets:         outlets,
		CoastBuffer:     coastBuffer,
		CoastBufferKm:   opts.CoastBufferKm,
		BufferNodes:     bufferNodes,
		JitterFraction:  opts.JitterFraction,
		JitterSeed:      effectiveSeed,
		Inputs:          inputs,
		SpacingKm:       spacingKm,
		RadiusKm:        radius,
		HeightAttribute: heightName,
		LandNodes:       landNodes,
		OutletNodes:     outletNodes,
	}, nil
}

// Run erodes the domain. It calls RunOnMesh with the domain's mesh, initial
// Elevation, Outlets and Inputs. It does not change the domain or its
// Elevation slice.
func (d *Domain) Run(ctx context.Context, p Params) (*Result, error) {
	if d == nil {
		return nil, fmt.Errorf("erosion: domain is nil")
	}
	if d.Mesh == nil {
		return nil, fmt.Errorf("erosion: domain mesh is nil")
	}
	return RunOnMesh(ctx, d.Mesh, d.Elevation, d.Outlets, d.Inputs, p)
}

// ResampleFieldToWorld interpolates a continuous per-node field onto the
// samples of w using the domain triangulation. values has length
// len(d.Positions)*components, laid out [node*components + component]. The
// returned slice has length w.NumSamples()*components, laid out
// [sample*components + component]. It reports an error if a world sample
// cannot be located in the domain.
//
// ResampleFieldToWorld does not change w or d.
func (d *Domain) ResampleFieldToWorld(w *yaee.World, values []float64, components int) ([]float64, error) {
	if d == nil {
		return nil, fmt.Errorf("erosion: domain is nil")
	}
	if w == nil {
		return nil, fmt.Errorf("erosion: nil world")
	}
	if components < 1 {
		return nil, fmt.Errorf("erosion: components must be positive: %d", components)
	}
	if len(values) != len(d.Positions)*components {
		return nil, fmt.Errorf("erosion: field has %d values, want %d (nodes %d x components %d)",
			len(values), len(d.Positions)*components, len(d.Positions), components)
	}
	sampler, err := NewDomainSampler(d)
	if err != nil {
		return nil, err
	}
	out := make([]float64, w.NumSamples()*components)
	for i, pos := range w.Positions {
		tri, weights, ok := sampler.Locate(pos)
		if !ok {
			return nil, fmt.Errorf("erosion: cannot locate world sample %d in domain", i)
		}
		c := d.Triangles[tri]
		for k := 0; k < components; k++ {
			out[i*components+k] = weights[0]*values[int(c[0])*components+k] +
				weights[1]*values[int(c[1])*components+k] +
				weights[2]*values[int(c[2])*components+k]
		}
	}
	return out, nil
}

// ResampleToWorld resamples a domain Result back onto the samples of w.
// Continuous domain fields are interpolated barycentrically through a locator
// over the domain triangulation. World samples whose original height is at or
// below sea level keep that height unchanged and have zero erosion fields;
// land samples get the interpolated fields. Receiver and DrainageArea are
// recomputed by routing over the world's own mesh, so the returned Result has
// one value per world sample and works with existing consumers such as
// Result.AddTo. Exported is copied from res.
//
// ResampleToWorld does not change w or res.
func (d *Domain) ResampleToWorld(w *yaee.World, res *Result) (*Result, error) {
	if d == nil {
		return nil, fmt.Errorf("erosion: domain is nil")
	}
	if w == nil {
		return nil, fmt.Errorf("erosion: nil world")
	}
	if res == nil {
		return nil, fmt.Errorf("erosion: result is nil")
	}
	n := len(d.Positions)
	if n == 0 {
		return nil, fmt.Errorf("erosion: domain has no positions")
	}
	if len(d.Triangles) == 0 {
		return nil, fmt.Errorf("erosion: domain has no triangles")
	}
	if len(res.Elevation) != n {
		return nil, fmt.Errorf("erosion: result Elevation has %d values, want %d", len(res.Elevation), n)
	}
	if len(res.FilledElevation) != n {
		return nil, fmt.Errorf("erosion: result FilledElevation has %d values, want %d", len(res.FilledElevation), n)
	}
	if len(res.LakeDepth) != n {
		return nil, fmt.Errorf("erosion: result LakeDepth has %d values, want %d", len(res.LakeDepth), n)
	}
	if len(res.FluvialErosion) != n {
		return nil, fmt.Errorf("erosion: result FluvialErosion has %d values, want %d", len(res.FluvialErosion), n)
	}
	if len(res.HillslopeChange) != n {
		return nil, fmt.Errorf("erosion: result HillslopeChange has %d values, want %d", len(res.HillslopeChange), n)
	}
	if len(res.SoilChange) != n {
		return nil, fmt.Errorf("erosion: result SoilChange has %d values, want %d", len(res.SoilChange), n)
	}
	if len(res.ErosionPower) != n {
		return nil, fmt.Errorf("erosion: result ErosionPower has %d values, want %d", len(res.ErosionPower), n)
	}
	if res.Soil != nil && len(res.Soil) != n {
		return nil, fmt.Errorf("erosion: result Soil has %d values, want %d", len(res.Soil), n)
	}
	if res.Sediment != nil && len(res.Sediment) != n {
		return nil, fmt.Errorf("erosion: result Sediment has %d values, want %d", len(res.Sediment), n)
	}

	heightName := d.HeightAttribute
	if heightName == "" {
		heightName = yaee.AttrElevation
	}
	heightAttr := w.Attribute(heightName)
	if heightAttr == nil || heightAttr.Type != yaee.Float64 || heightAttr.Components != 1 || len(heightAttr.Float64s) != w.NumSamples() {
		return nil, fmt.Errorf("erosion: world has no usable %q attribute", heightName)
	}

	source := &yaee.World{
		Config:    w.Config,
		Positions: d.Positions,
		Triangles: d.Triangles,
	}
	loc, err := yaee.NewLocator(source)
	if err != nil {
		return nil, fmt.Errorf("erosion: locate domain: %w", err)
	}

	worldN := w.NumSamples()
	out := &Result{
		Elevation:       make([]float64, worldN),
		Receiver:        make([]int32, worldN),
		DrainageArea:    make([]float64, worldN),
		FluvialErosion:  make([]float64, worldN),
		HillslopeChange: make([]float64, worldN),
		SoilChange:      make([]float64, worldN),
		ErosionPower:    make([]float64, worldN),
		FilledElevation: make([]float64, worldN),
		LakeDepth:       make([]float64, worldN),
		Exported:        res.Exported,
	}
	if res.Soil != nil {
		out.Soil = make([]float64, worldN)
	}
	if res.Sediment != nil {
		out.Sediment = make([]float64, worldN)
	}

	for i := 0; i < worldN; i++ {
		original := heightAttr.Float64s[i]
		if original <= 0 {
			out.Elevation[i] = original
			out.FilledElevation[i] = original
			out.LakeDepth[i] = 0
			continue
		}
		q := w.Positions[i]
		tri, wt := loc.Locate(q[0], q[1], q[2])
		if tri < 0 || tri >= len(d.Triangles) {
			out.Elevation[i] = original
			out.FilledElevation[i] = original
			out.LakeDepth[i] = 0
			continue
		}
		c := d.Triangles[tri]
		interp := func(values []float64) float64 {
			return wt[0]*values[c[0]] + wt[1]*values[c[1]] + wt[2]*values[c[2]]
		}
		elev := interp(res.Elevation)
		filled := interp(res.FilledElevation)
		if filled < elev {
			filled = elev
		}
		lake := filled - elev
		if lake < 0 {
			lake = 0
		}
		out.Elevation[i] = elev
		out.FilledElevation[i] = filled
		out.LakeDepth[i] = lake
		out.FluvialErosion[i] = interp(res.FluvialErosion)
		out.HillslopeChange[i] = interp(res.HillslopeChange)
		out.SoilChange[i] = interp(res.SoilChange)
		out.ErosionPower[i] = interp(res.ErosionPower)
		if out.Soil != nil {
			out.Soil[i] = interp(res.Soil)
		}
		if out.Sediment != nil {
			out.Sediment[i] = interp(res.Sediment)
		}
	}

	mesh, err := NewMesh(w)
	if err != nil {
		return nil, err
	}
	sea := make([]bool, worldN)
	for i := range out.Elevation {
		sea[i] = out.Elevation[i] <= 0
	}
	routing := Route(mesh, out.Elevation, sea)
	out.Receiver = routing.Receiver
	out.DrainageArea = routing.Area
	return out, nil
}

// sphericalHermite evaluates the spherical cubic-Hermite spline of
// docs/datafile.md PATH at parameter t in [0, 1], then normalizes it to the
// unit sphere.
func sphericalHermite(p0, m0, p1, m1 [3]float64, t float64) [3]float64 {
	t2 := t * t
	t3 := t2 * t
	h00 := 2*t3 - 3*t2 + 1
	h10 := t3 - 2*t2 + t
	h01 := -2*t3 + 3*t2
	h11 := t3 - t2
	return normalize([3]float64{
		h00*p0[0] + h10*m0[0] + h01*p1[0] + h11*m1[0],
		h00*p0[1] + h10*m0[1] + h01*p1[1] + h11*m1[1],
		h00*p0[2] + h10*m0[2] + h01*p1[2] + h11*m1[2],
	})
}

// interpolateWorldField evaluates values at each unit-vector position by
// locating the containing world triangle and interpolating barycentrically.
func interpolateWorldField(w *yaee.World, loc *yaee.Locator, values []float64, positions [][3]float64) ([]float64, error) {
	out := make([]float64, len(positions))
	for i, q := range positions {
		tri, wt := loc.Locate(q[0], q[1], q[2])
		if tri < 0 || tri >= len(w.Triangles) {
			return nil, fmt.Errorf("erosion: cannot locate node %d in world", i)
		}
		c := w.Triangles[tri]
		out[i] = wt[0]*values[c[0]] + wt[1]*values[c[1]] + wt[2]*values[c[2]]
	}
	return out, nil
}

// pointDeduper drops points within a chord tolerance of an accepted point,
// using a uniform 3D bucket grid so the test is constant time per point.
type pointDeduper struct {
	cell     float64
	chordSq  float64
	buckets  map[[3]int64][]int
	accepted []sphere.Vec
}

func newPointDeduper(angularTolerance float64) *pointDeduper {
	chord := 2 * math.Sin(angularTolerance/2)
	if chord <= 0 {
		chord = 1e-15
	}
	return &pointDeduper{
		cell:    chord,
		chordSq: chord * chord,
		buckets: make(map[[3]int64][]int),
	}
}

// add checks p against every accepted point within one grid cell of it and
// accepts p when none is within the chord tolerance. It returns whether p was
// accepted.
func (d *pointDeduper) add(p sphere.Vec) bool {
	cell := [3]int64{
		int64(math.Floor(p.X / d.cell)),
		int64(math.Floor(p.Y / d.cell)),
		int64(math.Floor(p.Z / d.cell)),
	}
	for dx := int64(-1); dx <= 1; dx++ {
		for dy := int64(-1); dy <= 1; dy++ {
			for dz := int64(-1); dz <= 1; dz++ {
				key := [3]int64{cell[0] + dx, cell[1] + dy, cell[2] + dz}
				for _, idx := range d.buckets[key] {
					q := d.accepted[idx]
					x := p.X - q.X
					y := p.Y - q.Y
					z := p.Z - q.Z
					if x*x+y*y+z*z <= d.chordSq {
						return false
					}
				}
			}
		}
	}
	d.accepted = append(d.accepted, p)
	d.buckets[cell] = append(d.buckets[cell], len(d.accepted)-1)
	return true
}

// coastBufferGrid indexes coastline points in fixed-size 3D cells so a
// candidate lattice point can be tested for lying within CoastBufferKm of the
// coast without scanning every coastline node.
type coastBufferGrid struct {
	cell    float64
	chordSq float64
	buckets map[[3]int64][]sphere.Vec
}

func newCoastBufferGrid(points []sphere.Vec, radius, bufferKm float64) *coastBufferGrid {
	angular := bufferKm / radius
	if angular > math.Pi {
		angular = math.Pi
	}
	chord := 2 * math.Sin(angular/2)
	if !(chord > 0) {
		chord = 1e-15
	}
	g := &coastBufferGrid{
		cell:    chord,
		chordSq: chord * chord,
		buckets: make(map[[3]int64][]sphere.Vec, len(points)),
	}
	for _, p := range points {
		key := [3]int64{
			int64(math.Floor(p.X / g.cell)),
			int64(math.Floor(p.Y / g.cell)),
			int64(math.Floor(p.Z / g.cell)),
		}
		g.buckets[key] = append(g.buckets[key], p)
	}
	return g
}

func (g *coastBufferGrid) within(p sphere.Vec) bool {
	kx := int64(math.Floor(p.X / g.cell))
	ky := int64(math.Floor(p.Y / g.cell))
	kz := int64(math.Floor(p.Z / g.cell))
	for dx := int64(-1); dx <= 1; dx++ {
		for dy := int64(-1); dy <= 1; dy++ {
			for dz := int64(-1); dz <= 1; dz++ {
				for _, q := range g.buckets[[3]int64{kx + dx, ky + dy, kz + dz}] {
					x, y, z := p.X-q.X, p.Y-q.Y, p.Z-q.Z
					if x*x+y*y+z*z <= g.chordSq {
						return true
					}
				}
			}
		}
	}
	return false
}
