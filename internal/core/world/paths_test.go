// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package world

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"math"
	"reflect"
	"testing"

	"github.com/mattrcole/yaee/internal/core/sphere"
)

func TestDerivePathsTopologyAndDeterminism(t *testing.T) {
	points := sphere.FibonacciPoints(128)
	points = append(points, sphere.Vec{Z: 1}, sphere.Vec{Z: -1})
	mesh, err := sphere.Triangulate(points)
	if err != nil {
		t.Fatal(err)
	}
	positions := make([][3]float64, len(mesh.Points))
	plates := make([]int32, len(mesh.Points))
	elevation := make([]float64, len(mesh.Points))
	for i, p := range mesh.Points {
		positions[i] = [3]float64{p.X, p.Y, p.Z}
		angle := math.Atan2(p.Y, p.X)
		switch {
		case angle < -math.Pi/3:
			plates[i] = 0
		case angle < math.Pi/3:
			plates[i] = 1
		default:
			plates[i] = 2
		}
		elevation[i] = p.Y
	}
	triangles := make([][3]int32, mesh.NumTriangles())
	for i := range triangles {
		triangles[i] = [3]int32(mesh.Tri[3*i : 3*i+3])
	}

	junctions, paths, err := derivePaths(context.Background(), positions, triangles, plates, elevation)
	if err != nil {
		t.Fatal(err)
	}
	junctions2, paths2, err := derivePaths(context.Background(), positions, triangles, plates, elevation)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(junctions, junctions2) || !reflect.DeepEqual(paths, paths2) {
		t.Fatal("equal mesh labels produced different paths")
	}
	if err := checkPaths(junctions, paths); err != nil {
		t.Fatalf("derived paths are invalid: %v", err)
	}
	seenKinds, seenPairs := map[PathKind]bool{}, map[[2]int32]bool{}
	seenSeamBoundary := false
	for i, path := range paths {
		seenKinds[path.Kind] = true
		if path.Kind == PathPlateBoundary {
			seenPairs[[2]int32{path.PlateA, path.PlateB}] = true
			if path.PlateA == 0 && path.PlateB == 2 {
				for _, control := range path.Controls {
					if control.Position[0] < -0.5 && math.Abs(control.Position[1]) < 0.3 {
						seenSeamBoundary = true
					}
				}
			}
		}
		for j, control := range path.Controls {
			if math.Abs(dot(control.Position, control.Position)-1) > 1e-12 {
				t.Fatalf("path %d control %d is not on the unit sphere", i, j)
			}
			if math.Abs(dot(control.Position, control.Tangent)) > 1e-10 {
				t.Fatalf("path %d control %d tangent is not tangent to the sphere", i, j)
			}
			next := j + 1
			if next == len(path.Controls) {
				if !path.Closed {
					continue
				}
				next = 0
			}
			angle := math.Acos(max(-1, min(1, dot(control.Position, path.Controls[next].Position))))
			if angle > 1 {
				t.Fatalf("path %d controls %d and %d jump %g radians", i, j, next, angle)
			}
		}
		if !path.Closed {
			if path.Controls[0].Position != junctions[path.StartJunction].Position {
				t.Errorf("path %d start does not share its junction position", i)
			}
			if path.Controls[len(path.Controls)-1].Position != junctions[path.EndJunction].Position {
				t.Errorf("path %d end does not share its junction position", i)
			}
		}
	}
	if !seenKinds[PathPlateBoundary] || !seenKinds[PathShoreline] {
		t.Fatalf("paths include kinds %v; want plate boundaries and shorelines", seenKinds)
	}
	for _, pair := range [][2]int32{{0, 1}, {0, 2}, {1, 2}} {
		if !seenPairs[pair] {
			t.Errorf("no path for plate pair %v", pair)
		}
	}
	if !seenSeamBoundary {
		t.Fatal("the plate boundary crossing the longitude seam was not represented")
	}
	junctionPairs := make(map[int32]map[[2]int32]bool)
	for _, path := range paths {
		if path.Kind != PathPlateBoundary || path.Closed {
			continue
		}
		pair := [2]int32{path.PlateA, path.PlateB}
		for _, id := range []int32{path.StartJunction, path.EndJunction} {
			if junctionPairs[id] == nil {
				junctionPairs[id] = make(map[[2]int32]bool)
			}
			junctionPairs[id][pair] = true
		}
	}
	triple := false
	for _, pairs := range junctionPairs {
		triple = triple || len(pairs) == 3
	}
	if !triple {
		t.Fatal("the three plate interfaces do not share an explicit triple-junction id")
	}
}

func TestBoundaryNormalUsesPlateLabelsForAtoBOrientation(t *testing.T) {
	positions := [][3]float64{
		{0, 0, 1},
		{1, 0, 0},
		{0, 1, 0},
	}
	triangles := [][3]int32{{0, 1, 2}}
	plates := []int32{0, 1, 1}
	elevation := []float64{-1, -1, -1}
	_, paths, meshNormals, err := DerivePathsWithNormals(context.Background(), positions, triangles, plates, elevation)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 1 || paths[0].Kind != PathPlateBoundary || paths[0].PlateA != 0 || paths[0].PlateB != 1 {
		t.Fatalf("paths = %+v; want one 0-to-1 boundary", paths)
	}
	motions := []PlateMotion{
		{Axis: [3]float64{0, 0, 1}},
		{Axis: [3]float64{0, 0, 1}},
	}
	kinematics := DeriveBoundaryKinematics(paths, meshNormals, motions, 1)
	for i, sample := range kinematics[0].Samples {
		if sample.Flags != (BoundaryKinematicsNormalAvailable | BoundaryKinematicsTangentAvailable) {
			t.Fatalf("control %d has flags %02b; want a complete frame", i, sample.Flags)
		}
		// At each edge midpoint, compare the emitted normal with the
		// tangent-plane direction from the A sample toward the B sample.
		bSample := -1
		bestDot := math.Inf(-1)
		for j := range positions {
			if plates[j] == 1 && dot(sample.Position, positions[j]) > bestDot {
				bSample = j
				bestDot = dot(sample.Position, positions[j])
			}
		}
		aToB := sub(sphereLog(sample.Position, positions[bSample]), sphereLog(sample.Position, positions[0]))
		if dot(sample.Normal, aToB) <= 0 {
			t.Errorf("control %d normal %v does not point from plate A toward plate B (%v)", i, sample.Normal, aToB)
		}
	}
}

func TestPathSectionRoundTripAndMalformed(t *testing.T) {
	position := func(x, y, z float64) [3]float64 {
		length := math.Sqrt(x*x + y*y + z*z)
		return [3]float64{x / length, y / length, z / length}
	}
	junctions := []PathJunction{{Position: position(1, 0, 0)}, {Position: position(0, 1, 0)}}
	path := Path{
		Kind: PathPlateBoundary, PlateA: 0, PlateB: 1, StartJunction: 0, EndJunction: 1,
		Controls: []SplineControl{
			{Position: junctions[0].Position, Tangent: [3]float64{0, 1, 0}},
			{Position: junctions[1].Position, Tangent: [3]float64{-1, 0, 0}},
		},
	}
	world := &World{
		Positions: [][3]float64{{0, 0, 1}, {1, 0, 0}, {0, 1, 0}},
		Triangles: [][3]int32{{0, 1, 2}},
		Attributes: []Attribute{{
			Name: AttrPlate, Type: Int32, Components: 1, Int32s: []int32{0, 1, 1},
		}},
		Junctions: junctions,
		Paths:     []Path{path},
	}
	data := encodePathTestWorld(t, world)
	got, err := Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !reflect.DeepEqual(got.Paths, world.Paths) || !reflect.DeepEqual(got.Junctions, world.Junctions) {
		t.Fatal("PATH section changed on round trip")
	}
	if !bytes.Equal(encodePathTestWorld(t, got), data) {
		t.Fatal("writing the read world changed its bytes")
	}

	payload := encodePaths(junctions, []Path{path})
	bad := bytes.Clone(payload)
	// Unknown flag bit in the first path record.
	pathHeader := 4 + 24*len(junctions) + 4
	bad[pathHeader+1] = 0x80
	if _, _, err := decodePaths(bad); err == nil {
		t.Fatal("decodePaths accepted an unknown flag")
	}
	if err := checkPaths(junctions, []Path{{Kind: PathShoreline, PlateA: 0, PlateB: -1, Closed: true}}); err == nil {
		t.Fatal("checkPaths accepted plate labels on a shoreline")
	}

	// A datafile reader must report a structurally malformed PATH section
	// as corrupt, not silently skip it.
	badFile := bytes.Clone(data)
	for offset := 12; offset+16 <= len(badFile); {
		kind := string(badFile[offset : offset+4])
		length := int(binary.LittleEndian.Uint64(badFile[offset+4:]))
		if kind == kindPaths {
			badFile[offset+12+pathHeader+1] = 0x80
			checksum := crc32.ChecksumIEEE(badFile[offset : offset+12+length])
			binary.LittleEndian.PutUint32(badFile[offset+12+length:], checksum)
			break
		}
		offset += 16 + length
	}
	if _, err := Read(bytes.NewReader(badFile)); err == nil || !errors.Is(err, ErrCorrupt) {
		t.Fatalf("Read malformed PATH: got %v, want ErrCorrupt", err)
	}
}

func encodePathTestWorld(t *testing.T, world *World) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := Write(&buf, world); err != nil {
		t.Fatalf("Write: %v", err)
	}
	return buf.Bytes()
}
