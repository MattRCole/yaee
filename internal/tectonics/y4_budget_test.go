// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package tectonics

import (
	"math"
	"testing"

	"github.com/mattrcole/yaee/internal/core/model"
	"github.com/mattrcole/yaee/internal/core/sphere"
)

func TestSubductionDisplacementProxySignsAndAccumulation(t *testing.T) {
	w := newWorld(t, 12, earth())
	w.NumPlates = 1
	w.Plate = make([]int32, len(w.Mesh.Points))
	w.PlateRotation = []sphere.Rotation{sphere.Identity()}
	normal, tangent := sphere.Vec{X: 1}, sphere.Vec{Y: 1}
	vertex := func(normalSpeed, tangentSpeed float64, flags uint8) model.SubductionFrontVertex {
		return model.SubductionFrontVertex{
			Sample: 3, Normal: normal, Tangent: tangent,
			NormalSpeed: normalSpeed, TangentialSpeed: tangentSpeed, Flags: flags,
		}
	}
	flags := model.SubductionFrontNormalAvailable | model.SubductionFrontTangentAvailable
	accumulateSubductionProxies(w, []model.SubductionFrontSnapshot{{
		Vertices: []model.SubductionFrontVertex{vertex(2, -0.5, flags)},
	}}, 3)
	accumulateSubductionProxies(w, []model.SubductionFrontSnapshot{{
		Vertices: []model.SubductionFrontVertex{vertex(-4, 1, flags)},
	}}, 3)
	accumulateSubductionProxies(w, []model.SubductionFrontSnapshot{{
		Vertices: []model.SubductionFrontVertex{
			vertex(0, 0, flags),
			vertex(100, 100, 0),
		},
	}}, 3)
	reversed := func(speed float64) model.SubductionFrontVertex {
		return model.SubductionFrontVertex{
			Sample: 4, Tangent: tangent, TangentialSpeed: speed,
			Flags: model.SubductionFrontTangentAvailable,
		}
	}
	accumulateSubductionProxies(w, []model.SubductionFrontSnapshot{{
		Vertices: []model.SubductionFrontVertex{reversed(2)},
	}}, 1)
	accumulateSubductionProxies(w, []model.SubductionFrontSnapshot{{
		Vertices: []model.SubductionFrontVertex{reversed(-2)},
	}}, 1)

	if got, want := w.SubductionShorteningProxy[3], (sphere.Vec{X: 6}); got != want {
		t.Fatalf("shortening proxy %v, want %v", got, want)
	}
	if got, want := w.SubductionLateralProxy[3], (sphere.Vec{Y: 1.5}); got != want {
		t.Fatalf("signed lateral proxy %v, want %v", got, want)
	}
	if got, want := w.SubductionProxyAvailability[3], model.SubductionShorteningProxyAvailable|model.SubductionLateralProxyAvailable; got != want {
		t.Fatalf("proxy availability mask %#x, want %#x", got, want)
	}
	if got, want := w.SubductionLateralProxy[4], (sphere.Vec{}); got != want ||
		w.SubductionProxyAvailability[4] != model.SubductionLateralProxyAvailable {
		t.Fatalf("reversed lateral proxy = %v with availability %#x; want valid zero after cancellation",
			got, w.SubductionProxyAvailability[4])
	}
	for i := range w.Mesh.Points {
		if i != 3 && i != 4 && (w.SubductionShorteningProxy[i] != (sphere.Vec{}) ||
			w.SubductionLateralProxy[i] != (sphere.Vec{}) || w.SubductionProxyAvailability[i] != 0) {
			t.Fatalf("sample %d received a proxy without a front vertex", i)
		}
	}
}

func TestCollisionClosureProxyIsDetectorAccumulation(t *testing.T) {
	w := newWorld(t, 20, earth())
	w.NumPlates = 2
	w.Plate = make([]int32, len(w.Mesh.Points))
	w.PlateAxis = []sphere.Vec{{Z: 1}, {Z: 1}}
	w.PlateSpeed = []float64{0, 0}
	w.PlateRotation = []sphere.Rotation{sphere.Identity(), sphere.Identity()}
	w.CollisionPenetration = 5
	s := NewSubduction(w)
	s.front[0] = []int32{4}
	s.under[4], s.approach[4] = 1, 2
	s.ConvergeInterval(w, 2, 0, 2)
	if len(s.Pending()) != 0 {
		t.Fatalf("collision was detected after only 4 km of closure: %+v", s.Pending())
	}
	s.ConvergeInterval(w, 2, 2, 4)
	if len(s.Pending()) != 1 {
		t.Fatalf("collision events = %d, want one", len(s.Pending()))
	}
	event := s.Pending()[0]
	if event.StartTime != 0 || event.EndTime != 4 || event.ShorteningKm != 8 {
		t.Fatalf("collision proxy interval/closure = [%v, %v] / %v km; want [0, 4] / 8 km",
			event.StartTime, event.EndTime, event.ShorteningKm)
	}
}

func TestVerticalBudgetsZeroAtConstructionAndProcessSeparation(t *testing.T) {
	w := newWorld(t, 30, earth())
	for i := range w.Mesh.Points {
		if w.SubductionUpliftBudget[i] != 0 || w.CollisionUpliftBudget[i] != 0 ||
			w.ErosionBudget[i] != 0 || w.OceanDampeningBudget[i] != 0 ||
			w.TrenchFormationBudget[i] != 0 || w.SedimentAccretionBudget[i] != 0 {
			t.Fatalf("sample %d has a nonzero budget before any process ran", i)
		}
	}

	ocean := 1
	w.CrustType[ocean] = model.Oceanic
	w.Elevation[ocean] = -2
	startOcean := w.Elevation[ocean]
	if err := AgeOcean(t.Context(), w, 2); err != nil {
		t.Fatal(err)
	}
	if err := AgeOcean(t.Context(), w, 2); err != nil {
		t.Fatal(err)
	}
	if got, want := w.OceanDampeningBudget[ocean], w.Elevation[ocean]-startOcean; math.Abs(got-want) > 1e-12 || got >= 0 {
		t.Fatalf("ocean dampening budget %v km, actual %v km", got, want)
	}
	if w.ErosionBudget[ocean] != 0 || w.TrenchFormationBudget[ocean] != 0 ||
		w.SedimentAccretionBudget[ocean] != 0 || w.CollisionUpliftBudget[ocean] != 0 {
		t.Fatal("ocean dampening was attributed to another process")
	}
}
