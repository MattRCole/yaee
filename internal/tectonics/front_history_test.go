// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package tectonics

import (
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/mattrcole/yaee/internal/core/model"
	"github.com/mattrcole/yaee/internal/core/sphere"
)

func runFrontSnapshot(t testing.TB, n int) (*model.World, *Subduction, []model.SubductionFrontSnapshot) {
	t.Helper()
	w := halves(t, n, [2]uint8{ocean, land}, [2]float64{100, 0},
		[2]float64{0.006, 0.006}, westEast)
	ensurePlateIdentities(w)
	sub := NewSubduction(w)
	if err := sub.StepInterval(t.Context(), w, 2, 0, 2); err != nil {
		t.Fatal(err)
	}
	return w, sub, w.SubductionFrontHistory
}

func TestSubductionFrontSnapshotRolesOrderingAndMotion(t *testing.T) {
	w, sub, records := runFrontSnapshot(t, 60000)
	if len(records) == 0 {
		t.Fatal("converging analytic setup produced no front snapshots")
	}
	if len(sub.Front(1)) == 0 || len(sub.Front(0)) != 0 {
		t.Fatalf("fronts are on plates %d and %d; want overriding plate 1 only", len(sub.Front(0)), len(sub.Front(1)))
	}

	converged := false
	for i, record := range records {
		if record.ID != uint32(i) || record.Type != subductionFrontSnapshotType {
			t.Fatalf("record %d has ID/type %d/%d", i, record.ID, record.Type)
		}
		if record.StartTime != 0 || record.EndTime != 2 {
			t.Fatalf("record %d has interval [%g, %g], want [0, 2]", i, record.StartTime, record.EndTime)
		}
		if record.OverridingIdentity != w.PlateIdentity[1] ||
			record.DowngoingIdentity != w.PlateIdentity[0] {
			t.Fatalf("record %d roles are overriding=%d downgoing=%d; want %d/%d",
				i, record.OverridingIdentity, record.DowngoingIdentity,
				w.PlateIdentity[1], w.PlateIdentity[0])
		}
		if len(record.Vertices) == 0 || record.Closed && len(record.Vertices) < 3 {
			t.Fatalf("record %d has invalid path size/closure: %d closed=%v", i, len(record.Vertices), record.Closed)
		}
		for _, vertex := range record.Vertices {
			if vertex.Flags&model.SubductionFrontNormalAvailable == 0 {
				continue
			}
			if vertex.NormalSpeed > 0 {
				converged = true
			}
			if vertex.Flags&model.SubductionFrontTangentAvailable == 0 {
				t.Fatal("normal frame is available without a path tangent")
			}
		}
	}
	if !converged {
		t.Fatal("converging motion has no positive normal speed under the documented convention")
	}

	for _, path := range orderFrontPaths(w.Mesh, sub.Front(1)) {
		for i := 1; i < len(path.samples); i++ {
			if !slices.Contains(w.Mesh.Neighbours(int(path.samples[i-1])), path.samples[i]) {
				t.Fatalf("ordered path joins non-neighbour samples %d and %d", path.samples[i-1], path.samples[i])
			}
		}
		if path.closed && !slices.Contains(w.Mesh.Neighbours(int(path.samples[len(path.samples)-1])), path.samples[0]) {
			t.Fatal("closed path does not close across a mesh-neighbour edge")
		}
	}
	again := orderFrontPaths(w.Mesh, sub.Front(1))
	if !reflect.DeepEqual(orderFrontPaths(w.Mesh, sub.Front(1)), again) {
		t.Fatal("front path ordering is not deterministic")
	}

	// IDs restart in each interval: these are independent step snapshots,
	// not one continuing episode record.
	next := snapshotSubductionFronts(w, sub, snapshotMotion(w), 2, 4)
	if len(next) == 0 || next[0].ID != 0 || next[0].StartTime != 2 || next[0].EndTime != 4 {
		t.Fatalf("second snapshot did not start a new interval-local ID sequence: %+v", next)
	}
}

func TestSubductionFrontSnapshotZeroAndUnavailableKinematics(t *testing.T) {
	w, sub, records := runFrontSnapshot(t, 60000)
	if len(records) == 0 {
		t.Fatal("analytic setup produced no front snapshots")
	}
	motion := snapshotMotion(w)
	for i := range motion {
		motion[i].speed = 0
	}
	zero := snapshotSubductionFronts(w, sub, motion, 0, 2)
	checked := false
	for _, record := range zero {
		for _, vertex := range record.Vertices {
			if vertex.Flags&(model.SubductionFrontNormalAvailable|model.SubductionFrontTangentAvailable) !=
				model.SubductionFrontNormalAvailable|model.SubductionFrontTangentAvailable {
				continue
			}
			checked = true
			if vertex.NormalSpeed != 0 || vertex.TangentialSpeed != 0 {
				t.Fatalf("valid zero motion has speeds %g/%g", vertex.NormalSpeed, vertex.TangentialSpeed)
			}
		}
	}
	if !checked {
		t.Fatal("analytic front has no available local frame for zero-motion check")
	}

	// A missing edge normal is not a zero normal velocity: the tangent and
	// its zero speed remain available independently.
	var one Subduction = *sub
	one.front = make([][]int32, w.NumPlates)
	one.under = slices.Clone(sub.under)
	one.outward = make([]sphere.Vec, len(sub.outward))
	sample := sub.Front(1)[0]
	one.front[1] = []int32{sample}
	one.under[sample] = 0
	single := snapshotSubductionFronts(w, &one, motion, 0, 2)
	if len(single) != 1 || len(single[0].Vertices) != 1 {
		t.Fatalf("isolated front sample was not represented as one point: %+v", single)
	}
	vertex := single[0].Vertices[0]
	if vertex.Flags != 0 || vertex.Normal != (sphere.Vec{}) || vertex.Tangent != (sphere.Vec{}) ||
		vertex.NormalSpeed != 0 || vertex.TangentialSpeed != 0 {
		t.Fatalf("unavailable frame was not represented explicitly: %+v", vertex)
	}
}

func TestSubductionFrontSnapshotDeterministic(t *testing.T) {
	_, _, first := runFrontSnapshot(t, 60000)
	_, _, second := runFrontSnapshot(t, 60000)
	if !reflect.DeepEqual(first, second) {
		t.Fatal("same analytic setup produced different subduction-front snapshots")
	}
}

func TestSubductionFrontSnapshotSplitsParticipantPairs(t *testing.T) {
	w, sub, _ := runFrontSnapshot(t, 60000)
	if len(sub.Front(1)) < 2 {
		t.Fatal("analytic front is too small to split into participant pairs")
	}
	w.PlateIdentity = append(w.PlateIdentity, 42)
	motion := append(snapshotMotion(w), plateMotionState{
		identity: 42,
		axis:     sphere.Vec{Z: 1},
	})
	for i, sample := range sub.Front(1) {
		if i%2 == 1 {
			sub.under[sample] = 2
		}
	}
	records := snapshotSubductionFronts(w, sub, motion, 0, 2)
	var pairA, pairB bool
	for i, record := range records {
		if record.ID != uint32(i) {
			t.Fatalf("record %d has ID %d", i, record.ID)
		}
		switch {
		case record.OverridingIdentity == 1 && record.DowngoingIdentity == 0:
			pairA = true
		case record.OverridingIdentity == 1 && record.DowngoingIdentity == 42:
			pairB = true
		default:
			t.Fatalf("record has unexpected stable participant pair %d/%d",
				record.OverridingIdentity, record.DowngoingIdentity)
		}
	}
	if !pairA || !pairB {
		t.Fatalf("front was not split by stable participant pair: pairA=%v pairB=%v", pairA, pairB)
	}
}

func TestOrderFrontPathsSplitsAtBranches(t *testing.T) {
	mesh, err := sphere.Triangulate(sphere.FibonacciPoints(100))
	if err != nil {
		t.Fatal(err)
	}
	center := int32(20)
	neighbors := mesh.Neighbours(int(center))
	if len(neighbors) < 3 {
		t.Fatalf("sample %d has %d neighbors, want at least 3", center, len(neighbors))
	}
	samples := []int32{center, neighbors[0], neighbors[1], neighbors[2]}
	slices.Sort(samples)
	paths := orderFrontPaths(mesh, samples)
	if len(paths) < 2 {
		t.Fatalf("branch graph became %d path(s), want separate segments", len(paths))
	}
	for _, path := range paths {
		if path.closed {
			t.Fatal("branch graph produced a closed path")
		}
		for i := 1; i < len(path.samples); i++ {
			if !slices.Contains(mesh.Neighbours(int(path.samples[i-1])), path.samples[i]) {
				t.Fatalf("path invents edge %d-%d", path.samples[i-1], path.samples[i])
			}
		}
	}
	if !reflect.DeepEqual(paths, orderFrontPaths(mesh, samples)) {
		t.Fatal("branch path split/order is not deterministic")
	}
}

func TestFrontFrameReorthogonalizesNearRadialPathTangent(t *testing.T) {
	position := sphere.Vec{Z: 1}
	const radialError = 2e-10
	rawTangent := sphere.Vec{X: 1e-3, Z: 2e-13}

	// This is the scale-sensitive case from the full-scale failure: a
	// small radial residual in a short path-log difference becomes a
	// >1e-10 radial component when the vector is normalized.
	oldTangent := rawTangent.Normalize()
	if math.Abs(position.Dot(oldTangent)) <= 1e-10 {
		t.Fatal("regression setup does not exceed the former tangent tolerance")
	}
	tangent, ok := frontUnitTangent(position, rawTangent)
	if !ok || math.Abs(position.Dot(tangent)) > 1e-12 ||
		math.Abs(tangent.Len()-1) > 1e-12 {
		t.Fatalf("reprojected tangent is invalid: %+v", tangent)
	}

	tangent = sphere.Vec{X: math.Sqrt(1 - radialError*radialError), Z: radialError}
	inward := sphere.Vec{Y: 1, Z: 1}
	oldNormal := inward.Sub(tangent.Scale(inward.Dot(tangent))).Tangent(position).Normalize()
	if math.Abs(oldNormal.Dot(tangent)) <= 1e-10 {
		t.Fatal("regression setup does not reproduce the former normal/path dot failure")
	}
	normal, ok := frontUnitNormal(position, tangent, inward)
	if !ok || math.Abs(position.Dot(normal)) > 1e-12 ||
		math.Abs(tangent.Dot(normal)) > 1e-12 ||
		math.Abs(normal.Len()-1) > 1e-12 {
		t.Fatalf("cross-product normal frame is invalid: %+v", normal)
	}
}
