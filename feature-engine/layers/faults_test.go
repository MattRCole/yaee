// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"
	"slices"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// faultWorld is the tiny two-plate world with a fast rotation of one plate,
// so its boundary has both divergent and convergent edges.
func faultWorld(t *testing.T) *yaee.World {
	t.Helper()
	w := tinyWorld(t)
	if len(w.PlateMotions) < 2 {
		t.Fatalf("the tiny world has %d plate motions, want 2", len(w.PlateMotions))
	}
	w.PlateMotions[0] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}}
	w.PlateMotions[1] = yaee.PlateMotion{Axis: [3]float64{0, 0, 1}, AngularSpeed: 0.01}
	return w
}

// faultEnv builds the Env for w.
func faultEnv(t *testing.T, w *yaee.World) *fengine.Env {
	t.Helper()
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	return env
}

// buildFault constructs one fault layer of the given type.
func buildFault(t *testing.T, env *fengine.Env, typ string, seed uint64, params fengine.Params) *faultScarp {
	t.Helper()
	constructor := newNormalFault
	if typ == ReverseFault {
		constructor = newReverseFault
	}
	feature, err := constructor(env, seed, params)
	if err != nil {
		t.Fatal(err)
	}
	scarp, ok := feature.(*faultScarp)
	if !ok {
		t.Fatalf("%s built %T", typ, feature)
	}
	return scarp
}

// isolatedSegment returns the index of a segment with a real weight whose
// midpoint is farther than the layer's reach from every other segment, so a
// profile test at it reads one fault alone.
func isolatedSegment(t *testing.T, layer *faultScarp, radius float64) int {
	t.Helper()
	for k, s := range layer.traces.segments {
		if !(s.weight > 0) {
			continue
		}
		far := true
		for j, other := range layer.traces.segments {
			if j == k {
				continue
			}
			chord := distanceToSegment(s.mid, other.a, other.b)
			if radius*2*math.Asin(min(1, chord/2)) < layer.maxDistance {
				far = false
				break
			}
		}
		if far {
			return k
		}
	}
	t.Fatal("no isolated segment")
	return -1
}

func TestFaultLayersAreRegistered(t *testing.T) {
	for _, typ := range []string{NormalFault, ReverseFault} {
		if !slices.Contains(fengine.Types(), typ) {
			t.Errorf("%q is not registered; types are %v", typ, fengine.Types())
		}
		info, ok := fengine.Info(typ)
		if !ok {
			t.Fatalf("%q has no FeatureInfo", typ)
		}
		if info.Summary == "" || info.LookFor == "" || info.Term == "" {
			t.Errorf("%s: incomplete FeatureInfo: %+v", typ, info)
		}
		if len(info.Params) == 0 {
			t.Errorf("%s: no ParamSpecs", typ)
		}
		for _, spec := range info.Params {
			if spec.Name == "" || spec.Doc == "" || spec.Min > spec.Default || spec.Default > spec.Max {
				t.Errorf("%s: bad ParamSpec: %+v", typ, spec)
			}
		}
	}
}

// TestFaultSegmentsFollowBoundaries checks the trace set: it is segmented
// along strike, offsets to both sides of the boundary, and sits near it.
func TestFaultSegmentsFollowBoundaries(t *testing.T) {
	w := faultWorld(t)
	env := faultEnv(t, w)
	layer := buildFault(t, env, NormalFault, 11, nil)
	if len(layer.traces.segments) < 10 {
		t.Fatalf("got %d segments, want a segmented boundary", len(layer.traces.segments))
	}
	left, right := 0, 0
	for _, s := range layer.traces.segments {
		if s.up > 0 {
			left++
		} else {
			right++
		}
	}
	if left == 0 || right == 0 {
		t.Fatalf("en-echelon offsets are one-sided: %d left, %d right", left, right)
	}
	boundaries, err := plateBoundaryContext(env)
	if err != nil {
		t.Fatal(err)
	}
	offset := param(fengine.Params{}, "offset_km", 20)
	offsetted := 0
	for _, s := range layer.traces.segments {
		_, d := boundaries.nearest(s.mid, w.Config.Radius, nil)
		if d > 0.25*offset {
			offsetted++
		}
	}
	if offsetted == 0 {
		t.Fatal("no segment is offset from the boundary")
	}
}

// TestFaultSensesFollowBoundaryMotion checks that normal faults come only
// from divergent edges and reverse faults only from convergent ones, and that
// a world with both has both.
func TestFaultSensesFollowBoundaryMotion(t *testing.T) {
	w := faultWorld(t)
	env := faultEnv(t, w)
	normal := buildFault(t, env, NormalFault, 5, nil)
	reverse := buildFault(t, env, ReverseFault, 5, nil)
	if len(normal.traces.segments) == 0 || len(reverse.traces.segments) == 0 {
		t.Fatalf("got %d normal and %d reverse segments, want both", len(normal.traces.segments), len(reverse.traces.segments))
	}
	for _, s := range normal.traces.segments {
		if !(s.normalSpeed > 0) {
			t.Fatalf("normal fault on an edge with normal speed %v", s.normalSpeed)
		}
	}
	for _, s := range reverse.traces.segments {
		if !(s.normalSpeed < 0) {
			t.Fatalf("reverse fault on an edge with normal speed %v", s.normalSpeed)
		}
	}
}

// TestFaultScarpIsAStep checks the cross-profile: it is antisymmetric about
// the trace, positive on the up side, negative on the down side, and zero at
// the trace. A symmetric ridge would be positive on both sides.
func TestFaultScarpIsAStep(t *testing.T) {
	for _, typ := range []string{NormalFault, ReverseFault} {
		t.Run(typ, func(t *testing.T) {
			w := faultWorld(t)
			env := faultEnv(t, w)
			layer := buildFault(t, env, typ, 7, fengine.Params{"segment_length_km": 2000, "overlap": 0, "roughness": 0})
			s := layer.traces.segments[isolatedSegment(t, layer, w.Config.Radius)]
			delta := 4 * layer.scarpWidth / w.Config.Radius
			up := normalizeVec([3]float64{
				s.mid[0] + s.plane[0]*s.up*delta,
				s.mid[1] + s.plane[1]*s.up*delta,
				s.mid[2] + s.plane[2]*s.up*delta,
			})
			down := normalizeVec([3]float64{
				s.mid[0] - s.plane[0]*s.up*delta,
				s.mid[1] - s.plane[1]*s.up*delta,
				s.mid[2] - s.plane[2]*s.up*delta,
			})
			upM, downM := layer.Eval(query(up), env), layer.Eval(query(down), env)
			if !(upM.DZ > 0) {
				t.Fatalf("the up side gave %v, want a rise", upM.DZ)
			}
			if !(downM.DZ < 0) {
				t.Fatalf("the down side gave %v, want a drop", downM.DZ)
			}
			if math.Abs(upM.DZ+downM.DZ) > 1e-9 {
				t.Fatalf("the profile is not antisymmetric: %v and %v", upM.DZ, downM.DZ)
			}
			if at := layer.Eval(query(s.mid), env); math.Abs(at.DZ) > 1e-9 {
				t.Fatalf("the trace gave %v, want 0", at.DZ)
			}
		})
	}
}

// TestScarpStep checks the step helper: zero at the trace, saturated far on
// either side, and the hanging-wall face shorter than the footwall's.
func TestScarpStep(t *testing.T) {
	const width = 25
	for _, hangingUp := range []bool{false, true} {
		if v := scarpStep(0, width, hangingUp); math.Abs(v) > 1e-12 {
			t.Errorf("hangingUp %v: step at the trace = %v, want 0", hangingUp, v)
		}
		if v := scarpStep(-4*width, width, hangingUp); v != -1 {
			t.Errorf("hangingUp %v: far down side = %v, want -1", hangingUp, v)
		}
		if v := scarpStep(4*width, width, hangingUp); v != 1 {
			t.Errorf("hangingUp %v: far up side = %v, want 1", hangingUp, v)
		}
	}
	if math.Abs(scarpStep(-width, width, false)) <= math.Abs(scarpStep(width, width, false)) {
		t.Error("a normal fault's hanging-wall face is not shorter than its footwall flexure")
	}
	if math.Abs(scarpStep(width, width, true)) <= math.Abs(scarpStep(-width, width, true)) {
		t.Error("a reverse fault's hanging-wall face is not shorter than its footwall flexure")
	}
}

// TestFaultLayersZeroWithoutMotion checks the zero mask: with motionless
// plates no segment is selected and both layers return the zero modifier. A
// zero amplitude also leaves no height change.
func TestFaultLayersZeroWithoutMotion(t *testing.T) {
	w := tinyWorld(t)
	for i := range w.PlateMotions {
		w.PlateMotions[i].AngularSpeed = 0
	}
	env := faultEnv(t, w)
	for _, typ := range []string{NormalFault, ReverseFault} {
		layer := buildFault(t, env, typ, 3, nil)
		for _, p := range w.Positions {
			if m := layer.Eval(query(p), env); m.DZ != 0 || m.Influence != 0 {
				t.Fatalf("%s: motionless plates gave %+v, want no effect", typ, m)
			}
		}
	}
	moving := faultWorld(t)
	movingEnv := faultEnv(t, moving)
	flat := buildFault(t, movingEnv, NormalFault, 3, fengine.Params{"amplitude_km": 0})
	for _, p := range moving.Positions {
		if m := flat.Eval(query(p), movingEnv); m.DZ != 0 {
			t.Fatalf("zero amplitude gave %v, want 0", m.DZ)
		}
	}
}

// TestFaultLayerDeterministic checks that the same seed and world rebuild the
// same traces and values.
func TestFaultLayerDeterministic(t *testing.T) {
	w := faultWorld(t)
	env := faultEnv(t, w)
	first := buildFault(t, env, NormalFault, 21, nil)
	second := buildFault(t, env, NormalFault, 21, nil)
	if !slices.Equal(first.traces.segments, second.traces.segments) {
		t.Fatal("the same seed rebuilt different segments")
	}
	if first.Bounds() != second.Bounds() {
		t.Fatal("the same seed rebuilt different bounds")
	}
	for _, p := range w.Positions {
		if a, b := first.Eval(query(p), env), second.Eval(query(p), env); a != b {
			t.Fatalf("the same seed gave %+v then %+v", a, b)
		}
	}
}

// TestFaultLayerBandLimit checks that the composer drops the layer at a
// coarse spacing and keeps it at a fine one.
func TestFaultLayerBandLimit(t *testing.T) {
	w := faultWorld(t)
	env := faultEnv(t, w)
	layer := buildFault(t, env, ReverseFault, 4, fengine.Params{"segment_length_km": 2000, "overlap": 0})
	s := layer.traces.segments[isolatedSegment(t, layer, w.Config.Radius)]
	delta := 4 * layer.scarpWidth / w.Config.Radius
	p := normalizeVec([3]float64{
		s.mid[0] + s.plane[0]*s.up*delta,
		s.mid[1] + s.plane[1]*s.up*delta,
		s.mid[2] + s.plane[2]*s.up*delta,
	})
	fine := query(p)
	if m := layer.Eval(fine, env); !(m.DZ != 0) {
		t.Fatalf("the finest detail gave %+v, want a step", m)
	}
	composer := fengine.New(fengine.Entry{Feature: layer, Weight: 1})
	if z := composer.Z(fine, env); z == 0 {
		t.Fatal("the composer dropped the layer at the finest detail")
	}
	coarse := fine
	coarse.SpacingKm = layer.ScaleKm()/2 + 1
	if z := composer.Z(coarse, env); z != 0 {
		t.Fatalf("the composer kept the layer at spacing %v: %v", coarse.SpacingKm, z)
	}
}

// TestFaultLayerBounds checks that every effect is inside the declared cap,
// that modifiers stay in range, and that a direction outside it gets nothing.
func TestFaultLayerBounds(t *testing.T) {
	w := faultWorld(t)
	env := faultEnv(t, w)
	for _, typ := range []string{NormalFault, ReverseFault} {
		layer := buildFault(t, env, typ, 9, nil)
		bounds := layer.Bounds()
		if !(layer.ScaleKm() > 0) {
			t.Errorf("%s: ScaleKm = %v, want a positive wavelength", typ, layer.ScaleKm())
		}
		for _, p := range w.Positions {
			m := layer.Eval(query(p), env)
			if m.DZ == 0 && m.Influence == 0 {
				continue
			}
			if !bounds.Contains(p) {
				t.Fatalf("%s: effect %+v at %v lies outside the bounds %+v", typ, m, p, bounds)
			}
			if math.Abs(m.DZ) > param(fengine.Params{}, "amplitude_km", 0.8)+1e-9 {
				t.Fatalf("%s: DZ %v is above the amplitude", typ, m.DZ)
			}
			if m.Influence < 0 || m.Influence > 1 {
				t.Fatalf("%s: influence %v is out of range", typ, m.Influence)
			}
		}
		if bounds.Radius < math.Pi {
			outside := [3]float64{-bounds.Center[0], -bounds.Center[1], -bounds.Center[2]}
			if m := layer.Eval(query(outside), env); m.Influence != 0 || m.DZ != 0 {
				t.Fatalf("%s: a direction outside the bounds gave %+v", typ, m)
			}
		}
	}
}

// TestFaultParamDefaults checks that every ParamSpec default is the value the
// code uses when the parameter is absent.
func TestFaultParamDefaults(t *testing.T) {
	w := faultWorld(t)
	env := faultEnv(t, w)
	for _, typ := range []string{NormalFault, ReverseFault} {
		info, ok := fengine.Info(typ)
		if !ok {
			t.Fatalf("%q has no FeatureInfo", typ)
		}
		base := buildFault(t, env, typ, 5, nil)
		for _, spec := range info.Params {
			tuned := buildFault(t, env, typ, 5, fengine.Params{spec.Name: spec.Default})
			if !slices.Equal(base.traces.segments, tuned.traces.segments) {
				t.Errorf("%s: %s default %v differs from the code default", typ, spec.Name, spec.Default)
			}
		}
	}
}

// TestFaultRejectsBadParameters checks that a zero length, width, or reach is
// an error, not a silent division by zero.
func TestFaultRejectsBadParameters(t *testing.T) {
	w := faultWorld(t)
	env := faultEnv(t, w)
	for _, params := range []fengine.Params{
		{"segment_length_km": 0},
		{"scarp_width_km": 0},
		{"max_distance_km": 0},
	} {
		if _, err := newNormalFault(env, 1, params); err == nil {
			t.Errorf("%v: no error", params)
		}
	}
}
