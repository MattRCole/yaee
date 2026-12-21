// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package tectonics

import (
	"math"
	"testing"

	"github.com/mattrcole/yaee/internal/core/model"
	"github.com/mattrcole/yaee/internal/core/sphere"
)

func onePlateMotionWorld(t testing.TB, duration, maxSpeed float64) *model.World {
	t.Helper()
	p := earth()
	p.Plates = 1
	p.Duration = duration
	p.TimeStep = 1
	p.MaxPlateSpeed = maxSpeed
	p.RiftingRate = 0
	w := newWorld(t, 100, p)
	run(t, w, 42, Plates{}, Crust{}, Motion{})
	return w
}

func applyQuaternion(q [4]float64, p sphere.Vec) sphere.Vec {
	v := sphere.Vec{X: q[1], Y: q[2], Z: q[3]}
	return p.Add(v.Cross(p).Scale(2 * q[0])).Add(v.Cross(v.Cross(p)).Scale(2))
}

func TestMotionHistoryAnalyticTrajectoryAndFrameReset(t *testing.T) {
	w := onePlateMotionWorld(t, 3, 1000)
	w.PlateAxis[0] = sphere.Vec{Z: 1}
	w.PlateSpeed[0] = 0.1 // rad/My; each step turns 0.1 rad
	run(t, w, 42, Simulation{})

	if len(w.PlateMotionHistory) != 3 {
		t.Fatalf("got %d intervals, want one for each of 3 steps", len(w.PlateMotionHistory))
	}
	point := sphere.Vec{X: 1}
	for i, interval := range w.PlateMotionHistory {
		if interval.PlateIdentity != 0 || interval.StartTime != float64(i) || interval.EndTime != float64(i+1) {
			t.Fatalf("interval %d has identity/time %d [%g,%g]", i, interval.PlateIdentity, interval.StartTime, interval.EndTime)
		}
		wantFrame := uint32(i)
		if interval.Frame != wantFrame {
			t.Fatalf("interval %d frame = %d, want %d", i, interval.Frame, wantFrame)
		}
		point = applyQuaternion(interval.Rotation, point)
		want := sphere.Vec{X: math.Cos(0.1 * float64(i+1)), Y: math.Sin(0.1 * float64(i+1))}
		if d := point.Sub(want).Len(); d > 1e-14 {
			t.Fatalf("after interval %d point = %v, want %v (error %g)", i, point, want, d)
		}
	}
}

func TestMotionHistoryCapturesStepBoundaryChanges(t *testing.T) {
	p := earth()
	p.Plates = 2
	p.RiftingRate = 0
	w := moving(t, 300, 11, p)
	sub := NewSubduction(w)

	// Force one non-degenerate slab-pull contribution so the actual axis
	// and, through the speed limit, potentially its angular speed change.
	w.PlateAxis[0] = sphere.Vec{Z: 1}
	w.PlateSpeed[0] = 0.01
	frontSample := int32(-1)
	var greatest float64
	for i, plate := range w.Plate {
		if plate != 1 {
			continue
		}
		v := sub.centre[0].Cross(w.Mesh.Points[i]).Len()
		if v > greatest {
			frontSample, greatest = int32(i), v
		}
	}
	if frontSample < 0 || greatest == 0 {
		t.Fatal("test setup did not find a non-degenerate pull point")
	}
	sub.pulls[0] = []int32{frontSample}

	before := snapshotMotion(w)
	recordMotionStep(w, before, 0, 1, 1, 0)
	oldAxis, oldSpeed := w.PlateAxis[0], w.PlateSpeed[0]
	sub.SlabPull(w, 1)
	if w.PlateAxis[0] == oldAxis {
		t.Fatal("slab pull did not change the test plate's axis")
	}
	if w.PlateSpeed[0] == oldSpeed {
		t.Fatal("slab pull did not rescale the test plate's angular speed")
	}
	after := snapshotMotion(w)
	recordMotionStep(w, after, 1, 2, 1, 0)

	if len(w.PlateMotionHistory) != 4 {
		t.Fatalf("got %d intervals, want two plates over two steps", len(w.PlateMotionHistory))
	}
	first, second := w.PlateMotionHistory[0], w.PlateMotionHistory[2]
	wantFirst := sphere.NewRotation(oldAxis, oldSpeed).Quaternion()
	wantSecond := sphere.NewRotation(w.PlateAxis[0], w.PlateSpeed[0]).Quaternion()
	if first.Rotation != wantFirst || second.Rotation != wantSecond {
		t.Fatalf("stored transforms do not match step-start motions: first %v want %v, second %v want %v",
			first.Rotation, wantFirst, second.Rotation, wantSecond)
	}
	if first.Rotation == second.Rotation {
		t.Fatal("motion change at the step boundary was not recorded")
	}
}

func TestMotionHistoryRiftChildStartsAtSplit(t *testing.T) {
	p := earth()
	p.Plates = 1
	p.Duration = 4
	p.TimeStep = 2
	p.RiftingRate = 1e6
	w := newWorld(t, 300, p)
	run(t, w, 19, Plates{}, Crust{}, Motion{}, Simulation{})

	var split *model.PlateLineageEvent
	for i := range w.PlateLineage {
		if w.PlateLineage[i].Type == model.PlateSplit {
			split = &w.PlateLineage[i]
			break
		}
	}
	if split == nil || split.Time != 2 || len(split.Children) < 2 {
		t.Fatalf("split event = %+v, want a split at 2 My", split)
	}
	for _, child := range split.Children[1:] {
		label := -1
		for i, id := range w.PlateIdentity {
			if id == child {
				label = i
				break
			}
		}
		if label < 0 {
			t.Fatalf("split child %d has no current stable-ID-to-label mapping", child)
		}
		foundSample := false
		for _, plate := range w.Plate {
			foundSample = foundSample || int(plate) == label
		}
		if !foundSample {
			t.Fatalf("split child %d maps to label %d with no samples", child, label)
		}
		var found bool
		for _, interval := range w.PlateMotionHistory {
			if interval.PlateIdentity == child {
				found = true
				if interval.StartTime != split.Time {
					t.Fatalf("child %d first interval starts at %g, want split time %g", child, interval.StartTime, split.Time)
				}
			}
		}
		if !found {
			t.Fatalf("child %d has no post-split motion interval", child)
		}
	}
	for _, interval := range w.PlateMotionHistory {
		for _, child := range split.Children[1:] {
			if interval.PlateIdentity == child && interval.StartTime < split.Time {
				t.Fatalf("child %d has invented pre-split interval [%g,%g]", child, interval.StartTime, interval.EndTime)
			}
		}
	}
}

func TestMotionHistoryZeroSpeedAndDuration(t *testing.T) {
	w := onePlateMotionWorld(t, 2, 0)
	run(t, w, 42, Simulation{})
	if len(w.PlateMotionHistory) != 2 {
		t.Fatalf("zero-speed history has %d intervals, want 2", len(w.PlateMotionHistory))
	}
	for i, interval := range w.PlateMotionHistory {
		if interval.Rotation != [4]float64{1, 0, 0, 0} {
			t.Fatalf("zero-speed interval %d rotation = %v", i, interval.Rotation)
		}
	}

	w = onePlateMotionWorld(t, 0, 100)
	run(t, w, 42, Simulation{})
	if w.PlateMotionHistory == nil || len(w.PlateMotionHistory) != 0 {
		t.Fatalf("zero-duration history = %#v, want non-nil empty slice", w.PlateMotionHistory)
	}
}
