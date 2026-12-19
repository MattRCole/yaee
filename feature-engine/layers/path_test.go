// SPDX-License-Identifier: AGPL-3.0-or-later

package layers

import (
	"math"
	"testing"

	"github.com/maloquacious/yaee"
	"github.com/maloquacious/yaee/feature-engine"
)

// TestSmoothPolylineReducesWiggle: a zigzag is flatter after smoothing, and a
// closed path stays closed.
func TestSmoothPolylineReducesWiggle(t *testing.T) {
	points := make([][3]float64, 41)
	for i := range points {
		y := 0.05
		if i%2 == 0 {
			y = -0.05
		}
		points[i] = normalizeVec([3]float64{1, float64(i) / 100, y})
	}
	smoothed := smoothPolyline(points, 3, false)
	wiggle := func(ps [][3]float64) float64 {
		w := 0.0
		for i := 1; i < len(ps); i++ {
			w = max(w, math.Abs(ps[i][2]-ps[i-1][2]))
		}
		return w
	}
	if before, after := wiggle(points), wiggle(smoothed); !(after < before/2) {
		t.Fatalf("wiggle went from %v to %v, want less than half", before, after)
	}
	if smoothed[0] != points[0] || smoothed[len(smoothed)-1] != points[len(points)-1] {
		t.Error("an open path's endpoints moved")
	}

	ring := make([][3]float64, 24)
	for i := range ring {
		a := 2 * math.Pi * float64(i) / float64(len(ring))
		ring[i] = [3]float64{math.Cos(a), math.Sin(a), 0}
	}
	closed := smoothPolyline(ring, 2, true)
	for i := range closed {
		if math.Abs(lengthVec(closed[i])-1) > 1e-12 {
			t.Fatalf("closed point %d is not unit length", i)
		}
	}
}

// TestPointTreeNearest: the tree finds the nearest of a scattered set.
func TestPointTreeNearest(t *testing.T) {
	points := make([][3]float64, 200)
	for i := range points {
		a := 2 * math.Pi * float64(i) / float64(len(points))
		points[i] = [3]float64{math.Cos(a), math.Sin(a) * math.Cos(0.3), math.Sin(a) * math.Sin(0.3)}
	}
	tree := newPointTree(points)
	for _, want := range []int32{0, 7, 100, 199} {
		near := normalizeVec([3]float64{
			points[want][0] + 0.001,
			points[want][1] - 0.001,
			points[want][2] + 0.001,
		})
		got, _ := tree.nearest(near)
		if got != want {
			t.Errorf("nearest to a point by %d is %d, want %d", want, got, want)
		}
	}
}

// circlePath returns a closed path of the given angular radius around
// centre, with Hermite tangents from the circle's derivative.
func circlePath(centre [3]float64, radiusRadians float64, controls int) yaee.Path {
	u := normalizeVec(crossVec(centre, [3]float64{0, 0, 1}))
	v := crossVec(centre, u)
	position := func(k int) [3]float64 {
		a := 2 * math.Pi * float64(k) / float64(controls)
		return normalizeVec([3]float64{
			math.Cos(radiusRadians)*centre[0] + math.Sin(radiusRadians)*(math.Cos(a)*u[0]+math.Sin(a)*v[0]),
			math.Cos(radiusRadians)*centre[1] + math.Sin(radiusRadians)*(math.Cos(a)*u[1]+math.Sin(a)*v[1]),
			math.Cos(radiusRadians)*centre[2] + math.Sin(radiusRadians)*(math.Cos(a)*u[2]+math.Sin(a)*v[2]),
		})
	}
	path := yaee.Path{Kind: yaee.PathShoreline, Closed: true, StartJunction: -1, EndJunction: -1}
	step := 2 * math.Pi / float64(controls)
	for k := range controls {
		a := 2 * math.Pi * float64(k) / float64(controls)
		derivative := [3]float64{
			math.Sin(radiusRadians) * step * (-math.Sin(a)*u[0] + math.Cos(a)*v[0]),
			math.Sin(radiusRadians) * step * (-math.Sin(a)*u[1] + math.Cos(a)*v[1]),
			math.Sin(radiusRadians) * step * (-math.Sin(a)*u[2] + math.Cos(a)*v[2]),
		}
		path.Controls = append(path.Controls, yaee.SplineControl{Position: position(k), Tangent: derivative})
	}
	return path
}

// TestPathContextDistance: a synthetic circular shoreline is found at its own
// radius, its points are on it, the sign follows the world's elevation, and
// renoising changes the shape.
func TestPathContextDistance(t *testing.T) {
	w := tinyWorld(t)
	centre := [3]float64{1, 0, 0}
	const radiusDegrees = 2
	w.Paths = []yaee.Path{circlePath(centre, radiusDegrees*math.Pi/180, 8)}
	elevation := w.Attribute(yaee.AttrElevation)
	for i := range elevation.Float64s {
		elevation.Float64s[i] = 1
	}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	params := pathContextParams{DenseKm: 5, SmoothKm: 30, NoiseAmplitude: 0, NoiseSize: 300}
	context, err := newPathContext(env, yaee.PathShoreline, 3, params)
	if err != nil {
		t.Fatal(err)
	}
	wantCentre := radiusDegrees * math.Pi / 180 * w.Config.Radius
	// Smoothing shrinks a tight ring, so the radius is only approximate.
	if got := context.distance(centre); math.Abs(got-wantCentre) > 0.3*wantCentre {
		t.Errorf("distance at the centre = %v km, want within 30%% of %v", got, wantCentre)
	}
	if got := context.distance(w.Paths[0].Controls[3].Position); math.Abs(got) > 100 {
		t.Errorf("distance near the path = %v km, want within 100 of 0", got)
	}
	if index, _ := context.nearest(w.Paths[0].Controls[3].Position); lengthVec(context.tangent(index)) < 0.5 {
		t.Error("the tangent at a path point is not a unit direction")
	}
	for i := range elevation.Float64s {
		elevation.Float64s[i] = -1
	}
	if got := context.distance(centre); !(got < 0) {
		t.Errorf("distance with every sample below sea level = %v, want negative", got)
	}

	params.NoiseAmplitude = 10
	noised, err := newPathContext(env, yaee.PathShoreline, 3, params)
	if err != nil {
		t.Fatal(err)
	}
	// The displacement is at most the sum of the octave amplitudes, under
	// 2 × NoiseAmplitude; a larger change means the offset was applied in the
	// wrong units.
	if a, b := context.distance(centre), noised.distance(centre); math.Abs(a-b) > 2.5*params.NoiseAmplitude {
		t.Errorf("renoising changed the centre distance by %v km, want at most %v", math.Abs(a-b), 2.5*params.NoiseAmplitude)
	}
}

// TestResampleLoopMatchesSpacing: a loop resampled at a spacing has no gap
// much larger than it.
func TestResampleLoopMatchesSpacing(t *testing.T) {
	const radius = 6370.0
	loop := [][3]float64{{1, 0, 0}, {0, 1, 0}, {-1, 0, 0}, {0, -1, 0}}
	const spacing = 100.0
	out := resampleLoop(loop, radius, spacing)
	if len(out) < len(loop) {
		t.Fatalf("resampled to %d points from %d", len(out), len(loop))
	}
	for i := range out {
		a, b := out[i], out[(i+1)%len(out)]
		km := radius * math.Acos(min(1, max(-1, dotVec(a, b))))
		if km > 1.5*spacing {
			t.Errorf("gap %v km at %d, want about %v", km, i, spacing)
		}
	}
}

// TestNearestMatchesBruteForce: the kd-tree candidate plus both adjacent
// segments gives the exact nearest distance.
func TestNearestMatchesBruteForce(t *testing.T) {
	const radius = 6370.0
	c := &pathContext{radius: radius}
	loop := [][3]float64{
		{1, 0, 0}, {0.5, 0.5, 0}, {0.5, 0, 0.5}, {0, 1, 0}, {-0.5, 0.5, 0.2}, {0, 0, 1},
	}
	dense := make([][3]float64, len(loop))
	for i, p := range loop {
		dense[i] = normalizeVec(p)
	}
	c.addPolyline(dense, true, pathContextParams{DenseKm: 1}, valueNoise{}, nil, nil)
	c.prepareSegments()
	for i := range 200 {
		p := uniformPoint(11, i)
		_, km := c.nearest(p)
		want := math.Inf(1)
		for j := range c.points {
			if next := c.next[j]; next >= 0 {
				want = min(want, distanceToSegment(p, c.points[j], c.points[next]))
			}
		}
		wantKm := radius * 2 * math.Asin(min(1, want/2))
		if math.Abs(km-wantKm) > 1e-9 {
			t.Fatalf("point %d: nearest = %v km, brute force %v km", i, km, wantKm)
		}
	}
}

// TestPathParamsFollowTheWorld: at a coarse sample spacing the dense curve is
// capped at half a spacing, and the smoothing window stays as configured.
func TestPathParamsFollowTheWorld(t *testing.T) {
	w := tinyWorld(t)
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	spacing := env.MeanSpacingKm()
	got := pathContextParams{DenseKm: 10, SmoothKm: 100}.withDefaults(env)
	if got.DenseKm != min(10, spacing/2) {
		t.Errorf("DenseKm = %v, want %v", got.DenseKm, min(10, spacing/2))
	}
	if got.SmoothKm != 100 {
		t.Errorf("SmoothKm = %v, want 100", got.SmoothKm)
	}
}

// TestPathContextMotion: boundary kinematics is carried per control and read
// back at a nearby dense point.
func TestPathContextMotion(t *testing.T) {
	w := tinyWorld(t)
	path := circlePath([3]float64{1, 0, 0}, 2*math.Pi/180, 8)
	path.Kind = yaee.PathPlateBoundary
	path.PlateA, path.PlateB = 0, 1
	w.Paths = []yaee.Path{path}
	samples := make([]yaee.BoundaryKinematicSample, len(path.Controls))
	for k := range samples {
		samples[k] = yaee.BoundaryKinematicSample{
			Position:    path.Controls[k].Position,
			Normal:      normalizeVec(crossVec(path.Controls[k].Position, [3]float64{0, 0, 1})),
			NormalSpeed: -50,
			Flags:       yaee.BoundaryKinematicsNormalAvailable,
		}
	}
	w.BoundaryKinematics = []yaee.BoundaryPathKinematics{{PathIndex: 0, Samples: samples}}
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	context, err := newPathContext(env, yaee.PathPlateBoundary, 1, pathContextParams{DenseKm: 5, SmoothKm: 30})
	if err != nil {
		t.Fatal(err)
	}
	index, km := context.nearest(path.Controls[2].Position)
	if km > 100 {
		t.Fatalf("nearest point is %v km away, want under 100", km)
	}
	if speed, ok := context.motion(index); !ok || speed != -50 {
		t.Fatalf("motion = %v, %v, want -50 km/My available", speed, ok)
	}
}

// TestPathContextWithoutPaths: no path of the kind is an infinite distance.
func TestPathContextWithoutPaths(t *testing.T) {
	w := tinyWorld(t)
	w.Paths = nil
	env, err := fengine.NewEnv(w)
	if err != nil {
		t.Fatal(err)
	}
	context, err := newPathContext(env, yaee.PathShoreline, 3, pathContextParams{})
	if err != nil {
		t.Fatal(err)
	}
	if got := context.distance([3]float64{1, 0, 0}); !math.IsInf(got, 1) {
		t.Fatalf("no paths gave %v, want +Inf", got)
	}
}
