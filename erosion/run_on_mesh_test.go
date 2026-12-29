// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"context"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
)

func TestNewMeshFromTrianglesTetrahedron(t *testing.T) {
	const radius = 2.0
	w := tetrahedron(radius)
	m, err := NewMeshFromTriangles(w.Positions, w.Triangles, radius)
	if err != nil {
		t.Fatal(err)
	}
	if m.Samples() != 4 {
		t.Fatalf("%d samples, want 4", m.Samples())
	}
	wantLength := radius * math.Acos(-1.0/3)
	wantArea := math.Pi * radius * radius
	for i := int32(0); i < 4; i++ {
		if got := m.Degree(i); got != 3 {
			t.Errorf("sample %d has %d neighbours, want 3", i, got)
		}
		for k := m.Offsets[i]; k < m.Offsets[i+1]; k++ {
			j := m.Neighbours[k]
			if j == i {
				t.Errorf("sample %d is its own neighbour", i)
			}
			if k > m.Offsets[i] && j <= m.Neighbours[k-1] {
				t.Errorf("sample %d neighbours are not sorted and unique", i)
			}
			if got := m.Length(i, j); math.Abs(got-wantLength) > 1e-12 {
				t.Errorf("length %d-%d = %v, want %v", i, j, got, wantLength)
			}
			if m.Length(j, i) == 0 {
				t.Errorf("edge %d-%d is not symmetric", i, j)
			}
		}
		if math.Abs(m.Area[i]-wantArea) > 1e-9 {
			t.Errorf("area %d = %v, want %v", i, m.Area[i], wantArea)
		}
	}
	total := 0.0
	for _, a := range m.Area {
		total += a
	}
	wantTotal := 4 * math.Pi * radius * radius
	if math.Abs(total-wantTotal)/wantTotal > 1e-12 {
		t.Errorf("total area = %v, want %v", total, wantTotal)
	}
}

func TestNewMeshFromTrianglesErrors(t *testing.T) {
	base := tetrahedron(2)
	cases := []struct {
		name     string
		pos      [][3]float64
		tri      [][3]int32
		radius   float64
		wantText string
	}{
		{"zero radius", base.Positions, base.Triangles, 0, "radius"},
		{"negative radius", base.Positions, base.Triangles, -1, "radius"},
		{"NaN radius", base.Positions, base.Triangles, math.NaN(), "radius"},
		{"Inf radius", base.Positions, base.Triangles, math.Inf(1), "radius"},
		{"no positions", nil, nil, 2, "positions"},
		{"corner out of range", base.Positions, [][3]int32{{0, 1, 4}}, 2, "triangle 0"},
		{"negative corner", base.Positions, [][3]int32{{0, 1, -1}}, 2, "triangle 0"},
		{"repeated corner", base.Positions, [][3]int32{{0, 1, 1}}, 2, "triangle 0"},
		{
			"non-unit point",
			[][3]float64{{1, 1, 1}, {0, 0, 1}, {1, 0, 0}, {0, 1, 0}},
			[][3]int32{{0, 1, 2}}, 2, "position 0",
		},
		{
			"NaN point",
			[][3]float64{{0, 0, 1}, {1, 0, 0}, {math.NaN(), 1, 0}},
			[][3]int32{{0, 1, 2}}, 2, "position 2",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewMeshFromTriangles(tc.pos, tc.tri, tc.radius)
			if err == nil {
				t.Fatal("accepted invalid mesh")
			}
			if !strings.HasPrefix(err.Error(), "erosion: ") {
				t.Errorf("error %q does not have the erosion prefix", err)
			}
			if !strings.Contains(err.Error(), tc.wantText) {
				t.Errorf("error %q does not mention %q", err, tc.wantText)
			}
		})
	}
}

func TestRunOnMeshMatchesRun(t *testing.T) {
	w := smallWorld(t)
	mesh, err := NewMesh(w)
	if err != nil {
		t.Fatal(err)
	}
	elevation := w.Attribute(yaee.AttrElevation).Float64s
	outlets := make([]bool, len(elevation))
	for i, v := range elevation {
		outlets[i] = v <= 0
	}

	runoff := make([]float64, len(elevation))
	for i := range runoff {
		runoff[i] = 0.5 + 0.5*float64(i%3)
	}
	w.Attributes = append(w.Attributes, yaee.Attribute{
		Name: "runoff", Type: yaee.Float64, Components: 1, Float64s: runoff,
	})
	factors := []float64{0.5, 1, 2}
	factor, err := rockFactor(w, factors)
	if err != nil {
		t.Fatal(err)
	}
	runoffIn, err := runoffField(w, "runoff")
	if err != nil {
		t.Fatal(err)
	}
	upliftIn, err := upliftField(w, yaee.AttrUplift, 2)
	if err != nil {
		t.Fatal(err)
	}
	if upliftIn == nil {
		t.Fatal("the world has no uplift attribute")
	}

	cases := []struct {
		name string
		p    Params
		in   Inputs
	}{
		{
			name: "defaults",
			p:    Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3},
		},
		{
			name: "fields",
			p: Params{
				K: 0.01, M: 0.5, Dt: 2, Steps: 3,
				RockFactors: factors, RunoffAttribute: "runoff",
				UpliftAttribute: yaee.AttrUplift, UpliftScale: 2,
			},
			in: Inputs{RockFactor: factor, Runoff: runoffIn, Uplift: upliftIn},
		},
		{
			name: "all processes",
			p: Params{
				K: 0.01, M: 0.5, Dt: 2, Steps: 3,
				Diffusion: 10, SoilDiffusion: 10, SoilDecayDepth: 0.5, SoilProduction: 0.001,
				TransportLength: 200,
				RockFactors:     factors, RunoffAttribute: "runoff",
				UpliftAttribute: yaee.AttrUplift, UpliftScale: 2,
			},
			in: Inputs{RockFactor: factor, Runoff: runoffIn, Uplift: upliftIn},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want, err := Run(context.Background(), w, tc.p)
			if err != nil {
				t.Fatal(err)
			}
			got, err := RunOnMesh(context.Background(), mesh, elevation, outlets, tc.in, tc.p)
			if err != nil {
				t.Fatal(err)
			}
			compareResults(t, want, got)
		})
	}
}

func compareResults(t *testing.T, want, got *Result) {
	t.Helper()
	compareFloatSlices(t, "Elevation", want.Elevation, got.Elevation)
	compareInt32Slices(t, "Receiver", want.Receiver, got.Receiver)
	compareFloatSlices(t, "DrainageArea", want.DrainageArea, got.DrainageArea)
	compareFloatSlices(t, "Soil", want.Soil, got.Soil)
	compareFloatSlices(t, "Sediment", want.Sediment, got.Sediment)
	compareFloatSlices(t, "FluvialErosion", want.FluvialErosion, got.FluvialErosion)
	compareFloatSlices(t, "HillslopeChange", want.HillslopeChange, got.HillslopeChange)
	compareFloatSlices(t, "SoilChange", want.SoilChange, got.SoilChange)
	compareFloatSlices(t, "ErosionPower", want.ErosionPower, got.ErosionPower)
	compareFloatSlices(t, "FilledElevation", want.FilledElevation, got.FilledElevation)
	compareFloatSlices(t, "LakeDepth", want.LakeDepth, got.LakeDepth)
	if want.Exported != got.Exported {
		t.Fatalf("Exported: Run %v, RunOnMesh %v", want.Exported, got.Exported)
	}
}

func compareFloatSlices(t *testing.T, name string, want, got []float64) {
	t.Helper()
	if (want == nil) != (got == nil) {
		t.Fatalf("%s: Run nil=%v, RunOnMesh nil=%v", name, want == nil, got == nil)
	}
	if len(want) != len(got) {
		t.Fatalf("%s: Run has %d values, RunOnMesh %d", name, len(want), len(got))
	}
	for i := range want {
		if want[i] != got[i] {
			t.Fatalf("%s[%d]: Run %v, RunOnMesh %v", name, i, want[i], got[i])
		}
	}
}

func compareInt32Slices(t *testing.T, name string, want, got []int32) {
	t.Helper()
	if (want == nil) != (got == nil) {
		t.Fatalf("%s: Run nil=%v, RunOnMesh nil=%v", name, want == nil, got == nil)
	}
	if len(want) != len(got) {
		t.Fatalf("%s: Run has %d values, RunOnMesh %d", name, len(want), len(got))
	}
	for i := range want {
		if want[i] != got[i] {
			t.Fatalf("%s[%d]: Run %v, RunOnMesh %v", name, i, want[i], got[i])
		}
	}
}

func TestRunOnMeshExplicitOutletsTetrahedron(t *testing.T) {
	const radius = 100.0
	w := tetrahedron(radius)
	mesh, err := NewMeshFromTriangles(w.Positions, w.Triangles, radius)
	if err != nil {
		t.Fatal(err)
	}
	z := []float64{1.0, 0.5, 0.5, 0.5}
	outlets := []bool{false, true, false, false}
	res, err := RunOnMesh(context.Background(), mesh, z, outlets, Inputs{}, Params{
		K: 0.01, M: 0.5, Dt: 2, Steps: 3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Elevation[0] >= z[0] {
		t.Errorf("erosion did not lower the high non-outlet: %v -> %v", z[0], res.Elevation[0])
	}
	for i, isOutlet := range outlets {
		if isOutlet && res.Elevation[i] != z[i] {
			t.Errorf("outlet %d moved from %v to %v", i, z[i], res.Elevation[i])
		}
	}
	if res.Receiver[1] != -1 {
		t.Errorf("outlet receiver = %d, want -1", res.Receiver[1])
	}
	for i := range res.Receiver {
		v := int32(i)
		for steps := 0; res.Receiver[v] >= 0; steps++ {
			v = res.Receiver[v]
			if steps > len(z) {
				t.Fatalf("sample %d drains in a cycle", i)
			}
		}
		if !outlets[v] {
			t.Errorf("sample %d drains to %d, which is not an outlet", i, v)
		}
	}
	wantArea := 4 * math.Pi * radius * radius
	total := 0.0
	for i, r := range res.Receiver {
		if r < 0 {
			total += res.DrainageArea[i]
		}
	}
	if math.Abs(total-wantArea)/wantArea > 1e-12 {
		t.Errorf("outlets hold area %v, want %v", total, wantArea)
	}
}

func TestRunOnMeshValidation(t *testing.T) {
	const radius = 100.0
	w := tetrahedron(radius)
	mesh, err := NewMeshFromTriangles(w.Positions, w.Triangles, radius)
	if err != nil {
		t.Fatal(err)
	}
	z := []float64{1.0, 0.5, 0.5, 0.5}
	outlets := []bool{false, true, false, false}
	valid := Inputs{}
	cases := []struct {
		name    string
		mesh    *Mesh
		z       []float64
		outlets []bool
		in      Inputs
		p       Params
		want    string
	}{
		{"nil mesh", nil, z, outlets, valid, Params{Steps: 1}, "mesh"},
		{"empty mesh", &Mesh{}, z, outlets, valid, Params{Steps: 1}, "no samples"},
		{"short z", mesh, z[:3], outlets, valid, Params{Steps: 1}, "z"},
		{"long z", mesh, append(append([]float64(nil), z...), 0.1), outlets, valid, Params{Steps: 1}, "z"},
		{"short outlets", mesh, z, outlets[:3], valid, Params{Steps: 1}, "outlets"},
		{"long outlets", mesh, z, []bool{false, true, false, false, false}, valid, Params{Steps: 1}, "outlets"},
		{"short RockFactor", mesh, z, outlets, Inputs{RockFactor: []float64{1, 1, 1}}, Params{Steps: 1}, "RockFactor"},
		{"negative RockFactor", mesh, z, outlets, Inputs{RockFactor: []float64{1, 1, 1, -0.1}}, Params{Steps: 1}, "RockFactor[3]"},
		{"NaN RockFactor", mesh, z, outlets, Inputs{RockFactor: []float64{1, math.NaN(), 1, 1}}, Params{Steps: 1}, "RockFactor[1]"},
		{"short Runoff", mesh, z, outlets, Inputs{Runoff: []float64{1, 1, 1}}, Params{Steps: 1}, "Runoff"},
		{"negative Runoff", mesh, z, outlets, Inputs{Runoff: []float64{1, 1, -1, 1}}, Params{Steps: 1}, "Runoff[2]"},
		{"Inf Runoff", mesh, z, outlets, Inputs{Runoff: []float64{1, 1, 1, math.Inf(1)}}, Params{Steps: 1}, "Runoff[3]"},
		{"short Uplift", mesh, z, outlets, Inputs{Uplift: []float64{0, 0, 0}}, Params{Steps: 1}, "Uplift"},
		{"negative Uplift", mesh, z, outlets, Inputs{Uplift: []float64{0, 0, 0, -1}}, Params{Steps: 1}, "Uplift[3]"},
		{"short Soil", mesh, z, outlets, Inputs{Soil: []float64{0, 0, 0}}, Params{Steps: 1}, "Soil"},
		{"negative Soil", mesh, z, outlets, Inputs{Soil: []float64{0, 0, -1, 0}}, Params{Steps: 1}, "Soil[2]"},
		{"negative K", mesh, z, outlets, valid, Params{K: -1}, "K"},
		{"soil needs decay depth", mesh, z, outlets, valid, Params{SoilDiffusion: 1}, "SoilDecayDepth"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := RunOnMesh(context.Background(), tc.mesh, tc.z, tc.outlets, tc.in, tc.p)
			if err == nil {
				t.Fatal("accepted invalid input")
			}
			if !strings.HasPrefix(err.Error(), "erosion: ") {
				t.Errorf("error %q does not have the erosion prefix", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not mention %q", err, tc.want)
			}
		})
	}
}

func TestRunOnMeshParamErrorsMatchRun(t *testing.T) {
	const radius = 100.0
	w := tetrahedron(radius)
	mesh, err := NewMeshFromTriangles(w.Positions, w.Triangles, radius)
	if err != nil {
		t.Fatal(err)
	}
	z := []float64{1.0, 0.5, 0.5, 0.5}
	outlets := []bool{false, true, false, false}
	params := []Params{
		{K: -1}, {M: -1}, {Uplift: -1}, {Dt: -1}, {Steps: -1},
		{Diffusion: -1}, {SoilDiffusion: -1}, {SoilDecayDepth: -1},
		{SoilProduction: -1}, {TransportLength: -1}, {UpliftScale: -1},
		{SoilDiffusion: 1},
	}
	for i, p := range params {
		_, errRun := Run(context.Background(), w, p)
		_, errMesh := RunOnMesh(context.Background(), mesh, z, outlets, Inputs{}, p)
		if errRun == nil || errMesh == nil {
			t.Fatalf("case %d: Run err=%v, RunOnMesh err=%v", i, errRun, errMesh)
		}
		if errRun.Error() != errMesh.Error() {
			t.Errorf("case %d: Run error %q, RunOnMesh error %q", i, errRun, errMesh)
		}
	}
}

func TestRunOnMeshDoesNotMutateInputs(t *testing.T) {
	const radius = 100.0
	w := tetrahedron(radius)
	mesh, err := NewMeshFromTriangles(w.Positions, w.Triangles, radius)
	if err != nil {
		t.Fatal(err)
	}
	z := []float64{1.0, 0.5, 0.5, 0.5}
	outlets := []bool{false, true, false, false}
	in := Inputs{
		RockFactor: []float64{1, 1, 1, 1},
		Runoff:     []float64{1, 1, 1, 1},
		Uplift:     []float64{0.01, 0.01, 0.01, 0.01},
		Soil:       []float64{0.1, 0.1, 0.1, 0.1},
	}
	zBefore := slices.Clone(z)
	outletsBefore := slices.Clone(outlets)
	inBefore := Inputs{
		RockFactor: slices.Clone(in.RockFactor),
		Runoff:     slices.Clone(in.Runoff),
		Uplift:     slices.Clone(in.Uplift),
		Soil:       slices.Clone(in.Soil),
	}
	res, err := RunOnMesh(context.Background(), mesh, z, outlets, in, Params{
		K: 0.01, M: 0.5, Dt: 2, Steps: 3,
		Diffusion: 10, SoilDiffusion: 10, SoilDecayDepth: 0.5, SoilProduction: 0.001,
		TransportLength: 200,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(z, zBefore) {
		t.Errorf("z changed: %v -> %v", zBefore, z)
	}
	if !slices.Equal(outlets, outletsBefore) {
		t.Errorf("outlets changed: %v -> %v", outletsBefore, outlets)
	}
	if !slices.Equal(in.RockFactor, inBefore.RockFactor) {
		t.Errorf("RockFactor changed: %v -> %v", inBefore.RockFactor, in.RockFactor)
	}
	if !slices.Equal(in.Runoff, inBefore.Runoff) {
		t.Errorf("Runoff changed: %v -> %v", inBefore.Runoff, in.Runoff)
	}
	if !slices.Equal(in.Uplift, inBefore.Uplift) {
		t.Errorf("Uplift changed: %v -> %v", inBefore.Uplift, in.Uplift)
	}
	if !slices.Equal(in.Soil, inBefore.Soil) {
		t.Errorf("Soil changed: %v -> %v", inBefore.Soil, in.Soil)
	}
	if res.Soil == nil {
		t.Error("soil result is nil with soil processes on")
	}
}

func TestRunOnMeshSoilInitialCondition(t *testing.T) {
	const radius = 100.0
	w := tetrahedron(radius)
	mesh, err := NewMeshFromTriangles(w.Positions, w.Triangles, radius)
	if err != nil {
		t.Fatal(err)
	}
	z := []float64{1.0, 0.5, 0.5, 0.5}
	p := Params{Steps: 0, SoilDiffusion: 1, SoilDecayDepth: 0.5}
	initial := []float64{0.1, 0.2, 0.3, 0.4}
	res, err := RunOnMesh(context.Background(), mesh, z, nil, Inputs{Soil: initial}, p)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(res.Soil, initial) {
		t.Errorf("soil = %v, want %v", res.Soil, initial)
	}
	zero, err := RunOnMesh(context.Background(), mesh, z, nil, Inputs{}, p)
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range zero.Soil {
		if v != 0 {
			t.Errorf("soil %d = %v with no initial soil, want 0", i, v)
		}
	}
}
