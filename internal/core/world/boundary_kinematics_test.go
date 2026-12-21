// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package world

import (
	"math"
	"testing"
)

func TestBoundaryKinematicsAnalyticMotions(t *testing.T) {
	position := [3]float64{0, 0, 1}
	path := []Path{{
		Kind: PathPlateBoundary, PlateA: 0, PlateB: 1,
		Controls: []SplineControl{{Position: position, Tangent: [3]float64{1, 0, 0}}},
	}}
	meshNormals := [][][3]float64{{{0, 1, 0}}}
	sqrt2 := math.Sqrt2
	tests := []struct {
		name           string
		axis           [3]float64
		angularSpeed   float64
		wantNormal     float64
		wantTangential float64
	}{
		{"convergence", [3]float64{1, 0, 0}, 1, -2, 0},
		{"divergence", [3]float64{-1, 0, 0}, 1, 2, 0},
		{"pure lateral", [3]float64{0, 1, 0}, 1, 0, 2},
		{"oblique", [3]float64{1 / sqrt2, -1 / sqrt2, 0}, sqrt2, -2, -2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			motions := []PlateMotion{
				{Axis: [3]float64{0, 0, 1}},
				{Axis: test.axis, AngularSpeed: test.angularSpeed},
			}
			got := DeriveBoundaryKinematics(path, meshNormals, motions, 2)[0].Samples[0]
			if got.Flags != (BoundaryKinematicsNormalAvailable | BoundaryKinematicsTangentAvailable) {
				t.Fatalf("flags = %02b, want both frame components available", got.Flags)
			}
			if math.Abs(got.NormalSpeed-test.wantNormal) > 1e-12 {
				t.Errorf("normal speed = %g, want %g", got.NormalSpeed, test.wantNormal)
			}
			if math.Abs(got.TangentialSpeed-test.wantTangential) > 1e-12 {
				t.Errorf("tangential speed = %g, want %g", got.TangentialSpeed, test.wantTangential)
			}
			if math.Abs(dot(got.Normal, got.Tangent)) > 1e-12 ||
				math.Abs(dot(got.Position, got.Normal)) > 1e-12 ||
				math.Abs(dot(got.Position, got.Tangent)) > 1e-12 {
				t.Fatalf("sample frame is not orthonormal in the local tangent plane: %+v", got)
			}
		})
	}
}

func TestBoundaryKinematicsVaryAlongCurve(t *testing.T) {
	paths := []Path{{
		Kind: PathPlateBoundary, PlateA: 0, PlateB: 1,
		Controls: []SplineControl{
			{Position: [3]float64{0, 0, 1}, Tangent: [3]float64{1, 0, 0}},
			{Position: [3]float64{0, 1, 0}, Tangent: [3]float64{1, 0, 0}},
		},
	}}
	normals := [][][3]float64{{{0, 1, 0}, {0, 0, 1}}}
	motions := []PlateMotion{
		{Axis: [3]float64{0, 0, 1}},
		{Axis: [3]float64{1, 0, 0}, AngularSpeed: 1},
	}
	got := DeriveBoundaryKinematics(paths, normals, motions, 1)[0].Samples
	if got[0].NormalSpeed != -1 || got[1].NormalSpeed != 1 {
		t.Fatalf("normal speeds = %g, %g; want local variation -1, +1", got[0].NormalSpeed, got[1].NormalSpeed)
	}
}

func TestBoundaryKinematicsDegenerateAndZeroMotion(t *testing.T) {
	position := [3]float64{0, 0, 1}
	path := []Path{
		{Kind: PathPlateBoundary, PlateA: 0, PlateB: 1,
			Controls: []SplineControl{{Position: position, Tangent: [3]float64{1, 0, 0}}}},
		{Kind: PathShoreline, PlateA: -1, PlateB: -1,
			Controls: []SplineControl{{Position: position, Tangent: [3]float64{1, 0, 0}}}},
	}
	zero := PlateMotion{Axis: [3]float64{0, 0, 1}}
	got := DeriveBoundaryKinematics(path, [][][3]float64{{{0, 1, 0}}, {}}, []PlateMotion{zero, zero}, 1)
	if len(got) != 1 || got[0].PathIndex != 0 {
		t.Fatalf("records = %+v; want only boundary path 0", got)
	}
	if sample := got[0].Samples[0]; sample.Flags != (BoundaryKinematicsNormalAvailable|BoundaryKinematicsTangentAvailable) ||
		sample.NormalSpeed != 0 || sample.TangentialSpeed != 0 {
		t.Fatalf("identical stationary motion = %+v; want available zero speeds", sample)
	}

	degenerate := []Path{{
		Kind: PathPlateBoundary, PlateA: 0, PlateB: 1,
		Controls: []SplineControl{{Position: position}},
	}}
	got = DeriveBoundaryKinematics(degenerate, [][][3]float64{{{0, 1, 0}}}, []PlateMotion{zero, zero}, 1)
	if sample := got[0].Samples[0]; sample.Flags != 0 ||
		sample.Normal != [3]float64{} || sample.Tangent != [3]float64{} ||
		sample.NormalSpeed != 0 || sample.TangentialSpeed != 0 {
		t.Fatalf("degenerate frame = %+v; want zero values and unavailable flags", sample)
	}

	parallelNormal := [][][3]float64{{{1, 0, 0}}}
	path[0].Controls[0].Tangent = [3]float64{1, 0, 0}
	got = DeriveBoundaryKinematics(path[:1], parallelNormal, []PlateMotion{zero, zero}, 1)
	if sample := got[0].Samples[0]; sample.Flags != BoundaryKinematicsTangentAvailable ||
		sample.Normal != [3]float64{} || sample.NormalSpeed != 0 {
		t.Fatalf("parallel local directions = %+v; want tangent only", sample)
	}
	if empty := DeriveBoundaryKinematics(nil, nil, nil, 1); empty == nil || len(empty) != 0 {
		t.Fatalf("no-path result = %#v; want non-nil empty slice", empty)
	}
}
