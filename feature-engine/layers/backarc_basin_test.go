// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"context"
	"math"
	"slices"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
)

// backarcWorld generates a small world split into two plates, with no
// subduction fronts: each test adds the front geometry it needs.
func backarcWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.SampleSpacing = 500
	cfg.Duration = 0
	cfg.Plates = 2
	cfg.Seed = 7
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	w.PlateLineage = &yaee.PlateLineage{FinalPlates: []uint64{100, 200}}
	plate := w.Attribute(yaee.AttrPlate)
	if plate == nil || plate.Type != yaee.Int32 || plate.Components != 1 {
		t.Fatal("generated world has no plate attribute")
	}
	for i := range plate.Int32s {
		if i < len(plate.Int32s)/2 {
			plate.Int32s[i] = 0
		} else {
			plate.Int32s[i] = 1
		}
	}
	return w
}

// frontVertexAt returns a unit direction exactly km along a great circle from
// the sample, so the sample's front distance is exactly km.
func frontVertexAt(w *yaee.World, sample int, km float64) [3]float64 {
	p := w.Positions[sample]
	tangent := crossVec(p, [3]float64{0, 0, 1})
	if lengthVec(tangent) < 1e-9 {
		tangent = crossVec(p, [3]float64{1, 0, 0})
	}
	tangent = normalizeVec(tangent)
	sin, cos := math.Sincos(km / w.Config.Radius)
	return normalizeVec([3]float64{
		p[0]*cos + tangent[0]*sin,
		p[1]*cos + tangent[1]*sin,
		p[2]*cos + tangent[2]*sin,
	})
}

// addFront installs one subduction front record with the given vertices, on
// plate 1's overriding side.
func addFront(w *yaee.World, positions ...[3]float64) {
	vertices := make([]yaee.SubductionFrontVertex, len(positions))
	for i, p := range positions {
		vertices[i] = yaee.SubductionFrontVertex{Position: p}
	}
	w.SubductionFrontHistory = []yaee.SubductionFrontSnapshot{{
		Type:               yaee.SubductionFrontTypeSubductionFront,
		StartTime:          0,
		EndTime:            1,
		OverridingIdentity: 200,
		DowngoingIdentity:  100,
		Vertices:           vertices,
	}}
}

// farthestOnPlate returns the sample on plate 1 farthest from s.
func farthestOnPlate(w *yaee.World, s int) int {
	plate := w.Attribute(yaee.AttrPlate)
	best, index := -1.0, -1
	for i := range w.NumSamples() {
		if plate.Int32s[i] != 1 {
			continue
		}
		if a := angleBetween(w.Positions[s], w.Positions[i]); a > best {
			best, index = a, i
		}
	}
	return index
}

func TestBackarcBasinIsRegistered(t *testing.T) {
	if !slices.Contains(fengine.Types(), BackarcBasin) {
		t.Fatalf("%q is not registered; types are %v", BackarcBasin, fengine.Types())
	}
	info, ok := fengine.Info(BackarcBasin)
	if !ok {
		t.Fatal("no review metadata")
	}
	if info.Summary == "" || info.LookFor == "" || info.Term == "" || info.Link == "" {
		t.Errorf("incomplete review metadata: %+v", info)
	}
	if len(info.Params) == 0 {
		t.Fatal("no parameter specs")
	}
	for _, spec := range info.Params {
		if spec.Name == "" || spec.Doc == "" {
			t.Errorf("incomplete parameter spec: %+v", spec)
		}
		if spec.Min > spec.Default || spec.Default > spec.Max {
			t.Errorf("%s default %v is outside [%v, %v]", spec.Name, spec.Default, spec.Min, spec.Max)
		}
	}
}

// TestBackarcBasinSitsBehindTheForearc puts one front vertex at the back-arc
// centre of one sample and one at the forearc basin's offset of another, and
// checks the back-arc one is the stronger low.
func TestBackarcBasinSitsBehindTheForearc(t *testing.T) {
	w := backarcWorld(t)
	n := w.NumSamples()
	behind := n - 1
	ahead := farthestOnPlate(w, behind)
	if ahead < 0 || behind == ahead {
		t.Fatal("no other sample on the overriding plate")
	}
	if d := angleBetween(w.Positions[behind], w.Positions[ahead]) * w.Config.Radius; d < 1000 {
		t.Fatalf("chosen samples are only %.0f km apart", d)
	}
	const basinOffset, forearcOffset = 480, 280
	addFront(w,
		frontVertexAt(w, behind, basinOffset),
		frontVertexAt(w, ahead, forearcOffset))

	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newBackarcBasin(env, 3, fengine.Params{
		"edge_taper_km": 0, "segment_depth": 0, "roughness": 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	deep := feature.Eval(query(w.Positions[behind]), env)
	shallow := feature.Eval(query(w.Positions[ahead]), env)
	if !(deep.DZ < 0) || !(deep.Influence > 0) {
		t.Fatalf("basin centre gave %+v, want a negative low", deep)
	}
	if !(deep.Influence > 1.5*shallow.Influence) {
		t.Fatalf("back-arc influence %v is not well above the forearc offset's %v",
			deep.Influence, shallow.Influence)
	}

	// The downgoing plate is effectively untouched. A smooth reconstruction
	// of a field that steps at the front bleeds across it, and this test world
	// is so coarse that one smoothing width is a large angle; require the
	// trace to be a small fraction of the overriding side's, not exactly zero.
	plate := w.Attribute(yaee.AttrPlate)
	var downgoingSum, overridingSum float64
	var downgoingCount, overridingCount int
	for i := range n {
		m := feature.Eval(query(w.Positions[i]), env)
		if plate.Int32s[i] == 0 {
			downgoingSum += m.Influence
			downgoingCount++
			if m.Influence > 0.2 || math.Abs(m.DZ) > 0.2 {
				t.Fatalf("downgoing sample %d gave %+v, want no effect", i, m)
			}
			continue
		}
		overridingSum += m.Influence
		overridingCount++
	}
	if downgoingCount > 0 && overridingCount > 0 {
		downgoing := downgoingSum / float64(downgoingCount)
		overriding := overridingSum / float64(overridingCount)
		if downgoing > 0.1*overriding {
			t.Fatalf("downgoing mean influence %v is not small against the overriding %v", downgoing, overriding)
		}
	}
}

// TestBackarcBasinNeedsFronts: with no subduction front the mask is empty and
// every modifier is zero.
func TestBackarcBasinNeedsFronts(t *testing.T) {
	w := backarcWorld(t) // no front records
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newBackarcBasin(env, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := range w.NumSamples() {
		if m := feature.Eval(query(w.Positions[i]), env); m.Influence != 0 || m.DZ != 0 {
			t.Fatalf("no fronts gave %+v at sample %d, want a zero modifier", m, i)
		}
	}
}

// TestBackarcBasinDeterministic: the same seed rebuilds the same relief, and a
// different seed changes it.
func TestBackarcBasinDeterministic(t *testing.T) {
	w := backarcWorld(t)
	addFront(w, frontVertexAt(w, w.NumSamples()-1, 480))
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	first, err := newBackarcBasin(env, 9, nil)
	if err != nil {
		t.Fatal(err)
	}
	again, err := newBackarcBasin(env, 9, nil)
	if err != nil {
		t.Fatal(err)
	}
	other, err := newBackarcBasin(env, 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	different := false
	for i := range w.NumSamples() {
		q := query(w.Positions[i])
		a, b, c := first.Eval(q, env), again.Eval(q, env), other.Eval(q, env)
		if a != b {
			t.Fatalf("same seed gave %+v then %+v at sample %d", a, b, i)
		}
		if a != c {
			different = true
		}
	}
	if !different {
		t.Fatal("a different seed gave the same relief everywhere")
	}
}

// TestBackarcBasinBandLimit: the composer drops the layer at a coarse spacing
// and keeps it at a fine one.
func TestBackarcBasinBandLimit(t *testing.T) {
	w := backarcWorld(t)
	s := w.NumSamples() - 1
	addFront(w, frontVertexAt(w, s, 480))
	env, composer := stack(t, w, BackarcBasin, 3)
	feature, err := newBackarcBasin(env, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	scale := feature.ScaleKm()
	if !(scale > 0) {
		t.Fatalf("ScaleKm = %v, want a positive wavelength", scale)
	}
	p := fengine.Point{P: w.Positions[s]}
	if got := composer.Evaluate(fengine.Query{Point: p, SpacingKm: scale / 4}, env); len(got.Contributions) == 0 {
		t.Fatalf("no contribution at spacing %v, below the band limit %v", scale/4, scale)
	}
	if got := composer.Evaluate(fengine.Query{Point: p, SpacingKm: scale}, env); len(got.Contributions) != 0 {
		t.Fatalf("contribution %+v at spacing %v, above the band limit %v", got.Contributions, scale, scale)
	}
}

// TestBackarcBasinBoundsContainEffect: every point where the layer acts lies
// in its declared cap.
func TestBackarcBasinBoundsContainEffect(t *testing.T) {
	w := backarcWorld(t)
	addFront(w,
		frontVertexAt(w, w.NumSamples()-1, 480),
		frontVertexAt(w, w.NumSamples()/2, 480))
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	feature, err := newBackarcBasin(env, 5, nil)
	if err != nil {
		t.Fatal(err)
	}
	bounds := feature.Bounds()
	effect := false
	for i := range w.NumSamples() {
		m := feature.Eval(query(w.Positions[i]), env)
		if m.Influence == 0 && m.DZ == 0 {
			continue
		}
		effect = true
		if !bounds.Contains(w.Positions[i]) {
			t.Fatalf("effect %+v at sample %d lies outside the bounds %+v", m, i, bounds)
		}
	}
	if !effect {
		t.Fatal("the layer had no effect at all")
	}
}

// TestBackarcBasinSegmentsAlongStrike: the segmentation weakens the basin in
// some places and leaves it untouched in others, and never strengthens it.
func TestBackarcBasinSegmentsAlongStrike(t *testing.T) {
	w := backarcWorld(t)
	addFront(w, frontVertexAt(w, w.NumSamples()-1, 480))
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := newBackarcBasin(env, 3, fengine.Params{"edge_taper_km": 0, "segment_depth": 0})
	if err != nil {
		t.Fatal(err)
	}
	segmented, err := newBackarcBasin(env, 3, fengine.Params{"edge_taper_km": 0, "segment_depth": 1})
	if err != nil {
		t.Fatal(err)
	}
	p := plain.(*backarcBasin)
	s := segmented.(*backarcBasin)
	// The per-sample masks show the exact effect of the segmentation: where
	// the along-strike segment is fully developed the two masks agree, and
	// elsewhere the segmented mask is lower. The smooth lookup mixes
	// neighbouring samples, so comparing the evaluated modifier instead would
	// blur that exact boundary.
	reduced, kept := false, false
	var plainSum, segmentedSum float64
	for i := range w.NumSamples() {
		a := max(p.basin[i], p.ridge[i])
		b := max(s.basin[i], s.ridge[i])
		plainSum += a
		segmentedSum += b
		if b > a+1e-12 {
			t.Fatalf("segmentation raised the mask at sample %d: %v above %v", i, b, a)
		}
		if b < a-1e-12 {
			reduced = true
		}
		if a > 0 && b == a {
			kept = true
		}
	}
	if !(segmentedSum < plainSum) {
		t.Fatalf("segmentation did not weaken the basin overall: %v vs %v", segmentedSum, plainSum)
	}
	if !reduced || !kept {
		t.Fatalf("segmentation removed: %v, left untouched: %v; want both", reduced, kept)
	}
	// The evaluated field as a whole must weaken too, and not strengthen
	// outside the smooth fit's tolerance.
	var evalPlain, evalSegmented float64
	for i := range w.NumSamples() {
		q := query(w.Positions[i])
		a, b := plain.Eval(q, env).Influence, segmented.Eval(q, env).Influence
		evalPlain += a
		evalSegmented += b
		if b > a+0.05 {
			t.Fatalf("segmentation raised the influence at sample %d: %v above %v", i, b, a)
		}
	}
	if !(evalSegmented < evalPlain) {
		t.Fatalf("segmentation did not weaken the evaluated basin: %v vs %v", evalSegmented, evalPlain)
	}
}

// TestBackarcBasinCentralRidge: the central ridge raises the basin floor where
// the along-strike segment is developed, and the default basin stays a low.
func TestBackarcBasinCentralRidge(t *testing.T) {
	w := backarcWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	// Find a sample where the ridge's segment gate is open, then put a front
	// at the basin centre from it.
	probe := valueNoise{seed: 3}
	radius, spacing := env.Radius(), env.MeanSpacingKm()
	s := -1
	for i := len(w.Positions) / 2; i < len(w.Positions); i++ {
		segment := probe.at(w.Positions[i], radius, 900, spacing)
		if smoothstep(0.1, 0.5, segment) > 0.5 {
			s = i
			break
		}
	}
	if s < 0 {
		t.Fatal("no sample with an open ridge segment")
	}
	addFront(w, frontVertexAt(w, s, 480))

	plain, err := newBackarcBasin(env, 3, fengine.Params{
		"edge_taper_km": 0, "segment_depth": 0, "ridge_height_km": 0, "roughness": 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	ridged, err := newBackarcBasin(env, 3, fengine.Params{
		"edge_taper_km": 0, "segment_depth": 0, "roughness": 0,
	})
	if err != nil {
		t.Fatal(err)
	}
	q := query(w.Positions[s])
	a, b := plain.Eval(q, env), ridged.Eval(q, env)
	if !(b.DZ > a.DZ) {
		t.Fatalf("the central ridge did not raise the floor: %v vs %v", b.DZ, a.DZ)
	}
	if !(b.DZ < 0) {
		t.Fatalf("the default basin is not a low: %v", b.DZ)
	}
}
