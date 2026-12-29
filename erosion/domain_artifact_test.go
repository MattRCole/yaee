// SPDX-License-Identifier: AGPL-3.0-or-later

package erosion

import (
	"context"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
)

// richDomain builds a domain with every optional input, soil, and deposition
// enabled, runs it, and returns the domain, result and params.
func richDomain(t *testing.T) (*Domain, *Result, Params) {
	t.Helper()
	w := smallWorld(t)
	n := w.NumSamples()
	runoff := make([]float64, n)
	soil := make([]float64, n)
	for i := range runoff {
		runoff[i] = 1 + float64(i%3)*0.1
		soil[i] = 0.01
	}
	w.Attributes = append(w.Attributes,
		yaee.Attribute{Name: "test_runoff", Unit: "1", Type: yaee.Float64, Components: 1, Float64s: runoff},
		yaee.Attribute{Name: AttrSoilDepth, Unit: "km", Type: yaee.Float64, Components: 1, Float64s: soil},
	)
	params := Params{
		K: 0.01, M: 0.5, Uplift: 0.0005, Dt: 2, Steps: 3,
		Diffusion:       0.5,
		RockFactors:     []float64{0.5, 1, 1.5, 2},
		SoilDiffusion:   1,
		SoilDecayDepth:  0.5,
		SoilProduction:  0.001,
		RunoffAttribute: "test_runoff",
		UpliftAttribute: yaee.AttrUplift,
		UpliftScale:     1,
		TransportLength: 100,
	}
	d, err := BuildContinentDomain(w, 1000, params)
	if err != nil {
		t.Fatal(err)
	}
	res, err := d.Run(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}
	if d.Inputs.RockFactor == nil || d.Inputs.Runoff == nil || d.Inputs.Uplift == nil || d.Inputs.Soil == nil {
		t.Fatalf("expected all optional inputs, got rock=%v runoff=%v uplift=%v soil=%v",
			d.Inputs.RockFactor != nil, d.Inputs.Runoff != nil, d.Inputs.Uplift != nil, d.Inputs.Soil != nil)
	}
	if res.Soil == nil || res.Sediment == nil {
		t.Fatalf("expected soil and sediment results, got soil=%v sediment=%v", res.Soil != nil, res.Sediment != nil)
	}
	return d, res, params
}

func minimalDomain(t *testing.T) (*Domain, *Result, Params) {
	t.Helper()
	w := smallWorld(t)
	params := Params{K: 0.01, M: 0.5, Dt: 2, Steps: 3}
	d, err := BuildContinentDomain(w, 1500, params)
	if err != nil {
		t.Fatal(err)
	}
	res, err := d.Run(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}
	return d, res, params
}

func cloneFloatSlice(v []float64) []float64 {
	if v == nil {
		return nil
	}
	return slices.Clone(v)
}

func cloneDomain(d *Domain) *Domain {
	c := *d
	c.Positions = slices.Clone(d.Positions)
	c.Triangles = slices.Clone(d.Triangles)
	if d.Mesh != nil {
		m := *d.Mesh
		m.Offsets = slices.Clone(d.Mesh.Offsets)
		m.Neighbours = slices.Clone(d.Mesh.Neighbours)
		m.Lengths = slices.Clone(d.Mesh.Lengths)
		m.Area = slices.Clone(d.Mesh.Area)
		c.Mesh = &m
	}
	c.Elevation = slices.Clone(d.Elevation)
	c.Outlets = slices.Clone(d.Outlets)
	c.CoastBuffer = slices.Clone(d.CoastBuffer)
	c.Inputs.RockFactor = cloneFloatSlice(d.Inputs.RockFactor)
	c.Inputs.Runoff = cloneFloatSlice(d.Inputs.Runoff)
	c.Inputs.Uplift = cloneFloatSlice(d.Inputs.Uplift)
	c.Inputs.Soil = cloneFloatSlice(d.Inputs.Soil)
	return &c
}

func cloneResult(r *Result) *Result {
	c := *r
	c.Elevation = slices.Clone(r.Elevation)
	c.Receiver = slices.Clone(r.Receiver)
	c.DrainageArea = slices.Clone(r.DrainageArea)
	c.Soil = cloneFloatSlice(r.Soil)
	c.Sediment = cloneFloatSlice(r.Sediment)
	c.FluvialErosion = slices.Clone(r.FluvialErosion)
	c.HillslopeChange = slices.Clone(r.HillslopeChange)
	c.SoilChange = slices.Clone(r.SoilChange)
	c.ErosionPower = slices.Clone(r.ErosionPower)
	c.FilledElevation = slices.Clone(r.FilledElevation)
	c.LakeDepth = slices.Clone(r.LakeDepth)
	return &c
}

func equalFloatSlices(t *testing.T, name string, got, want []float64) {
	t.Helper()
	if (got == nil) != (want == nil) {
		t.Fatalf("%s nilness = %v, want %v", name, got == nil, want == nil)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s differs after round trip", name)
	}
}

func checkDomainEqual(t *testing.T, label string, got, want *Domain) {
	t.Helper()
	if got == nil || want == nil {
		t.Fatalf("%s: domain nilness got=%v want=%v", label, got == nil, want == nil)
	}
	if got.SpacingKm != want.SpacingKm {
		t.Errorf("%s: SpacingKm = %v, want %v", label, got.SpacingKm, want.SpacingKm)
	}
	if got.RadiusKm != want.RadiusKm {
		t.Errorf("%s: RadiusKm = %v, want %v", label, got.RadiusKm, want.RadiusKm)
	}
	if got.HeightAttribute != want.HeightAttribute {
		t.Errorf("%s: HeightAttribute = %q, want %q", label, got.HeightAttribute, want.HeightAttribute)
	}
	if got.LandNodes != want.LandNodes {
		t.Errorf("%s: LandNodes = %d, want %d", label, got.LandNodes, want.LandNodes)
	}
	if got.OutletNodes != want.OutletNodes {
		t.Errorf("%s: OutletNodes = %d, want %d", label, got.OutletNodes, want.OutletNodes)
	}
	if got.CoastBufferKm != want.CoastBufferKm {
		t.Errorf("%s: CoastBufferKm = %v, want %v", label, got.CoastBufferKm, want.CoastBufferKm)
	}
	if got.BufferNodes != want.BufferNodes {
		t.Errorf("%s: BufferNodes = %d, want %d", label, got.BufferNodes, want.BufferNodes)
	}
	if got.JitterFraction != want.JitterFraction {
		t.Errorf("%s: JitterFraction = %v, want %v", label, got.JitterFraction, want.JitterFraction)
	}
	if got.JitterSeed != want.JitterSeed {
		t.Errorf("%s: JitterSeed = %d, want %d", label, got.JitterSeed, want.JitterSeed)
	}
	if !slices.Equal(got.CoastBuffer, want.CoastBuffer) {
		t.Errorf("%s: CoastBuffer differs", label)
	}
	if !slices.Equal(got.Positions, want.Positions) {
		t.Errorf("%s: Positions differ", label)
	}
	if !slices.Equal(got.Triangles, want.Triangles) {
		t.Errorf("%s: Triangles differ", label)
	}
	equalFloatSlices(t, label+": Elevation", got.Elevation, want.Elevation)
	if !slices.Equal(got.Outlets, want.Outlets) {
		t.Errorf("%s: Outlets differ", label)
	}
	equalFloatSlices(t, label+": Inputs.RockFactor", got.Inputs.RockFactor, want.Inputs.RockFactor)
	equalFloatSlices(t, label+": Inputs.Runoff", got.Inputs.Runoff, want.Inputs.Runoff)
	equalFloatSlices(t, label+": Inputs.Uplift", got.Inputs.Uplift, want.Inputs.Uplift)
	equalFloatSlices(t, label+": Inputs.Soil", got.Inputs.Soil, want.Inputs.Soil)
	if got.Mesh == nil || want.Mesh == nil {
		t.Fatalf("%s: mesh nilness got=%v want=%v", label, got.Mesh == nil, want.Mesh == nil)
	}
	if !slices.Equal(got.Mesh.Offsets, want.Mesh.Offsets) {
		t.Errorf("%s: Mesh.Offsets differ", label)
	}
	if !slices.Equal(got.Mesh.Neighbours, want.Mesh.Neighbours) {
		t.Errorf("%s: Mesh.Neighbours differ", label)
	}
	equalFloatSlices(t, label+": Mesh.Lengths", got.Mesh.Lengths, want.Mesh.Lengths)
	equalFloatSlices(t, label+": Mesh.Area", got.Mesh.Area, want.Mesh.Area)
}

func checkResultEqual(t *testing.T, label string, got, want *Result) {
	t.Helper()
	if got == nil || want == nil {
		t.Fatalf("%s: result nilness got=%v want=%v", label, got == nil, want == nil)
	}
	equalFloatSlices(t, label+": Elevation", got.Elevation, want.Elevation)
	equalFloatSlices(t, label+": FilledElevation", got.FilledElevation, want.FilledElevation)
	equalFloatSlices(t, label+": LakeDepth", got.LakeDepth, want.LakeDepth)
	equalFloatSlices(t, label+": DrainageArea", got.DrainageArea, want.DrainageArea)
	if !slices.Equal(got.Receiver, want.Receiver) {
		t.Errorf("%s: Receiver differs", label)
	}
	equalFloatSlices(t, label+": FluvialErosion", got.FluvialErosion, want.FluvialErosion)
	equalFloatSlices(t, label+": HillslopeChange", got.HillslopeChange, want.HillslopeChange)
	equalFloatSlices(t, label+": SoilChange", got.SoilChange, want.SoilChange)
	equalFloatSlices(t, label+": ErosionPower", got.ErosionPower, want.ErosionPower)
	equalFloatSlices(t, label+": Soil", got.Soil, want.Soil)
	equalFloatSlices(t, label+": Sediment", got.Sediment, want.Sediment)
	if math.Float64bits(got.Exported) != math.Float64bits(want.Exported) {
		t.Errorf("%s: Exported = %v, want %v", label, got.Exported, want.Exported)
	}
}

func checkParamsEqual(t *testing.T, label string, got, want Params) {
	t.Helper()
	if got.K != want.K || got.M != want.M || got.Uplift != want.Uplift || got.Dt != want.Dt || got.Steps != want.Steps {
		t.Errorf("%s: basic params differ: got %+v want %+v", label, got, want)
	}
	if got.Diffusion != want.Diffusion || got.SoilDiffusion != want.SoilDiffusion ||
		got.SoilDecayDepth != want.SoilDecayDepth || got.SoilProduction != want.SoilProduction {
		t.Errorf("%s: process params differ: got %+v want %+v", label, got, want)
	}
	if got.RunoffAttribute != want.RunoffAttribute || got.HeightAttribute != want.HeightAttribute ||
		got.UpliftAttribute != want.UpliftAttribute {
		t.Errorf("%s: attribute params differ: got %+v want %+v", label, got, want)
	}
	if got.UpliftScale != want.UpliftScale || got.TransportLength != want.TransportLength {
		t.Errorf("%s: scale/transport params differ: got %+v want %+v", label, got, want)
	}
	equalFloatSlices(t, label+": RockFactors", got.RockFactors, want.RockFactors)
}

func readDomainDoc(t *testing.T, dir string) domainJSON {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "domain.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc domainJSON
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func checkTopLevelOrder(t *testing.T, raw string) {
	t.Helper()
	order := []string{
		"magic", "format_version", "spacing_km", "radius_km", "height_attribute",
		"node_count", "triangle_count", "land_nodes", "outlet_nodes", "coast_buffer_km",
		"jitter_fraction", "jitter_seed", "exported_km3",
		"params", "positions", "triangles", "fields",
	}
	cursor := 0
	for _, key := range order {
		idx := strings.Index(raw[cursor:], `"`+key+`"`)
		if idx < 0 {
			t.Fatalf("domain.json is missing top-level member %q in order after byte %d", key, cursor)
		}
		cursor += idx + len(key) + 2
	}
}

func TestDomainArtifactRoundTripRich(t *testing.T) {
	d, res, params := richDomain(t)
	dir := t.TempDir()

	beforeDomain := cloneDomain(d)
	beforeResult := cloneResult(res)
	beforeParams := params
	beforeParams.RockFactors = cloneFloatSlice(params.RockFactors)

	if err := WriteDomainArtifact(dir, d, res, params); err != nil {
		t.Fatal(err)
	}

	// The caller's values must be unchanged.
	checkDomainEqual(t, "caller domain after write", d, beforeDomain)
	checkResultEqual(t, "caller result after write", res, beforeResult)
	checkParamsEqual(t, "caller params after write", params, beforeParams)

	// Every expected file exists.
	expectedFiles := []string{
		"domain.json",
		"positions.f64",
		"triangles.i32",
		"fields/initial_elevation.f64",
		"fields/outlets.u8",
		"fields/rock_factor.f64",
		"fields/runoff.f64",
		"fields/uplift.f64",
		"fields/soil_initial.f64",
		"fields/elevation.f64",
		"fields/filled_elevation.f64",
		"fields/lake_depth.f64",
		"fields/drainage_area.f64",
		"fields/receiver.i32",
		"fields/fluvial_erosion_km.f64",
		"fields/hillslope_change_km.f64",
		"fields/soil_change_km.f64",
		"fields/erosion_power.f64",
		"fields/soil_depth.f64",
		"fields/sediment_depth.f64",
	}
	for _, name := range expectedFiles {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			t.Fatalf("expected file %s: %v", name, err)
		}
		if info.IsDir() {
			t.Fatalf("expected %s to be a file, not a directory", name)
		}
	}

	raw, err := os.ReadFile(filepath.Join(dir, "domain.json"))
	if err != nil {
		t.Fatal(err)
	}
	doc := readDomainDoc(t, dir)
	if DomainArtifactMagic != "ERODOMAIN" {
		t.Errorf("DomainArtifactMagic = %q, want \"ERODOMAIN\"", DomainArtifactMagic)
	}
	if doc.Magic != "ERODOMAIN" {
		t.Errorf("magic = %q, want \"ERODOMAIN\"", doc.Magic)
	}
	if DomainArtifactFormatVersion != 1 {
		t.Errorf("DomainArtifactFormatVersion = %d, want 1", DomainArtifactFormatVersion)
	}
	if doc.FormatVersion != 1 {
		t.Errorf("format_version = %d, want 1", doc.FormatVersion)
	}
	if doc.Positions.Path != "positions.f64" || doc.Positions.Type != "float64" || doc.Positions.Components != 3 {
		t.Errorf("positions descriptor = %+v", doc.Positions)
	}
	if doc.Triangles.Path != "triangles.i32" || doc.Triangles.Type != "int32" || doc.Triangles.Components != 3 {
		t.Errorf("triangles descriptor = %+v", doc.Triangles)
	}
	wantFieldNames := []string{
		"initial_elevation", "outlets", "coast_buffer", "rock_factor", "runoff", "uplift", "soil_initial",
		"elevation", "filled_elevation", "lake_depth", "drainage_area", "receiver",
		"fluvial_erosion_km", "hillslope_change_km", "soil_change_km", "erosion_power",
		"soil_depth", "sediment_depth",
	}
	gotFieldNames := make([]string, len(doc.Fields))
	for i, f := range doc.Fields {
		gotFieldNames[i] = f.Name
	}
	if !slices.Equal(gotFieldNames, wantFieldNames) {
		t.Errorf("field names = %v, want %v", gotFieldNames, wantFieldNames)
	}
	checkTopLevelOrder(t, string(raw))

	artifact, err := ReadDomainArtifact(dir)
	if err != nil {
		t.Fatal(err)
	}
	if artifact == nil {
		t.Fatal("ReadDomainArtifact returned nil artifact")
	}
	checkDomainEqual(t, "round-tripped domain", artifact.Domain, d)
	checkResultEqual(t, "round-tripped result", artifact.Result, res)
	checkParamsEqual(t, "round-tripped params", artifact.Params, params)
	if artifact.Domain.HeightAttribute != yaee.AttrElevation {
		t.Errorf("resolved HeightAttribute = %q, want %q", artifact.Domain.HeightAttribute, yaee.AttrElevation)
	}
	if artifact.Domain.Mesh.Samples() != len(d.Positions) {
		t.Errorf("rebuilt mesh has %d samples, want %d", artifact.Domain.Mesh.Samples(), len(d.Positions))
	}
	totalArea := 0.0
	for _, a := range artifact.Domain.Mesh.Area {
		totalArea += a
	}
	wantArea := 4 * math.Pi * d.RadiusKm * d.RadiusKm
	if math.Abs(totalArea-wantArea)/wantArea > 1e-9 {
		t.Errorf("rebuilt mesh area sum = %v, want %v", totalArea, wantArea)
	}
}

func TestDomainArtifactRoundTripMinimal(t *testing.T) {
	d, res, params := minimalDomain(t)
	if d.Inputs.RockFactor != nil || d.Inputs.Runoff != nil || d.Inputs.Uplift != nil || d.Inputs.Soil != nil {
		t.Fatal("minimal domain unexpectedly has optional inputs")
	}
	if res.Soil != nil || res.Sediment != nil {
		t.Fatal("minimal result unexpectedly has soil or sediment")
	}
	dir := t.TempDir()
	beforeDomain := cloneDomain(d)
	beforeResult := cloneResult(res)

	if err := WriteDomainArtifact(dir, d, res, params); err != nil {
		t.Fatal(err)
	}
	checkDomainEqual(t, "caller domain after write", d, beforeDomain)
	checkResultEqual(t, "caller result after write", res, beforeResult)

	doc := readDomainDoc(t, dir)
	wantFieldNames := []string{
		"initial_elevation", "outlets", "coast_buffer", "elevation", "filled_elevation", "lake_depth",
		"drainage_area", "receiver", "fluvial_erosion_km", "hillslope_change_km",
		"soil_change_km", "erosion_power",
	}
	gotFieldNames := make([]string, len(doc.Fields))
	for i, f := range doc.Fields {
		gotFieldNames[i] = f.Name
	}
	if !slices.Equal(gotFieldNames, wantFieldNames) {
		t.Errorf("field names = %v, want %v", gotFieldNames, wantFieldNames)
	}
	for _, absent := range []string{
		"fields/rock_factor.f64", "fields/runoff.f64", "fields/uplift.f64",
		"fields/soil_initial.f64", "fields/soil_depth.f64", "fields/sediment_depth.f64",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(absent))); !os.IsNotExist(err) {
			t.Errorf("%s should not exist, stat err = %v", absent, err)
		}
	}

	artifact, err := ReadDomainArtifact(dir)
	if err != nil {
		t.Fatal(err)
	}
	checkDomainEqual(t, "round-tripped domain", artifact.Domain, d)
	checkResultEqual(t, "round-tripped result", artifact.Result, res)
	checkParamsEqual(t, "round-tripped params", artifact.Params, params)
	// The domain carries the resolved attribute while params keeps the raw empty name.
	if artifact.Domain.HeightAttribute != yaee.AttrElevation {
		t.Errorf("resolved HeightAttribute = %q, want %q", artifact.Domain.HeightAttribute, yaee.AttrElevation)
	}
	if artifact.Params.HeightAttribute != "" {
		t.Errorf("Params.HeightAttribute = %q, want empty", artifact.Params.HeightAttribute)
	}
	if artifact.Domain.Inputs.RockFactor != nil || artifact.Domain.Inputs.Runoff != nil ||
		artifact.Domain.Inputs.Uplift != nil || artifact.Domain.Inputs.Soil != nil {
		t.Error("round-tripped minimal domain has optional inputs")
	}
	if artifact.Result.Soil != nil || artifact.Result.Sediment != nil {
		t.Error("round-tripped minimal result has soil or sediment")
	}
}

func requireErosionPrefix(t *testing.T, err error, what string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: got nil error, want error prefixed \"erosion: \"", what)
	}
	if !strings.HasPrefix(err.Error(), "erosion: ") {
		t.Fatalf("%s: error %q does not start with \"erosion: \"", what, err.Error())
	}
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func loadJSONMap(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func saveJSONMap(t *testing.T, path string, m map[string]any) {
	t.Helper()
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDomainArtifactReadErrors(t *testing.T) {
	d, res, params := richDomain(t)

	// Missing directory.
	missingDir := filepath.Join(t.TempDir(), "does-not-exist")
	_, err := ReadDomainArtifact(missingDir)
	requireErosionPrefix(t, err, "missing directory")

	// Empty directory name.
	if _, err := ReadDomainArtifact(""); err == nil {
		t.Fatal("empty directory name was accepted")
	} else {
		requireErosionPrefix(t, err, "empty directory name")
	}

	base := t.TempDir()
	if err := WriteDomainArtifact(base, d, res, params); err != nil {
		t.Fatal(err)
	}

	// Missing domain.json.
	noDomain := t.TempDir()
	copyDir(t, base, noDomain)
	if err := os.Remove(filepath.Join(noDomain, "domain.json")); err != nil {
		t.Fatal(err)
	}
	_, err = ReadDomainArtifact(noDomain)
	requireErosionPrefix(t, err, "missing domain.json")

	// Missing array file.
	noArray := t.TempDir()
	copyDir(t, base, noArray)
	if err := os.Remove(filepath.Join(noArray, "fields", "elevation.f64")); err != nil {
		t.Fatal(err)
	}
	_, err = ReadDomainArtifact(noArray)
	requireErosionPrefix(t, err, "missing array file")

	// Bad magic.
	badMagic := t.TempDir()
	copyDir(t, base, badMagic)
	doc := loadJSONMap(t, filepath.Join(badMagic, "domain.json"))
	doc["magic"] = "NOTAMAGIC"
	saveJSONMap(t, filepath.Join(badMagic, "domain.json"), doc)
	_, err = ReadDomainArtifact(badMagic)
	requireErosionPrefix(t, err, "bad magic")

	// Bad format_version.
	badVersion := t.TempDir()
	copyDir(t, base, badVersion)
	doc = loadJSONMap(t, filepath.Join(badVersion, "domain.json"))
	doc["format_version"] = 2
	saveJSONMap(t, filepath.Join(badVersion, "domain.json"), doc)
	_, err = ReadDomainArtifact(badVersion)
	requireErosionPrefix(t, err, "bad format_version")

	// Tampered array byte (sha256 mismatch).
	tampered := t.TempDir()
	copyDir(t, base, tampered)
	arrayPath := filepath.Join(tampered, "fields", "elevation.f64")
	data, err := os.ReadFile(arrayPath)
	if err != nil {
		t.Fatal(err)
	}
	data[0] ^= 0xff
	if err := os.WriteFile(arrayPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = ReadDomainArtifact(tampered)
	requireErosionPrefix(t, err, "tampered array")

	// Missing required field descriptor.
	missingField := t.TempDir()
	copyDir(t, base, missingField)
	doc = loadJSONMap(t, filepath.Join(missingField, "domain.json"))
	fields, ok := doc["fields"].([]any)
	if !ok {
		t.Fatal("domain.json fields is not an array")
	}
	kept := make([]any, 0, len(fields))
	for _, entry := range fields {
		field, ok := entry.(map[string]any)
		if !ok {
			t.Fatal("field entry is not an object")
		}
		if field["name"] == "elevation" {
			continue
		}
		kept = append(kept, entry)
	}
	doc["fields"] = kept
	saveJSONMap(t, filepath.Join(missingField, "domain.json"), doc)
	_, err = ReadDomainArtifact(missingField)
	requireErosionPrefix(t, err, "missing required field")

	// Unsafe path.
	unsafe := t.TempDir()
	copyDir(t, base, unsafe)
	doc = loadJSONMap(t, filepath.Join(unsafe, "domain.json"))
	positions, ok := doc["positions"].(map[string]any)
	if !ok {
		t.Fatal("positions is not an object")
	}
	positions["path"] = "../positions.f64"
	saveJSONMap(t, filepath.Join(unsafe, "domain.json"), doc)
	_, err = ReadDomainArtifact(unsafe)
	requireErosionPrefix(t, err, "unsafe path")

	// Bad outlet value with a matching sha256 so validation reaches the value.
	badOutlet := t.TempDir()
	copyDir(t, base, badOutlet)
	outletPath := filepath.Join(badOutlet, "fields", "outlets.u8")
	data, err = os.ReadFile(outletPath)
	if err != nil {
		t.Fatal(err)
	}
	data[0] = 2
	if err := os.WriteFile(outletPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	doc = loadJSONMap(t, filepath.Join(badOutlet, "domain.json"))
	fields, ok = doc["fields"].([]any)
	if !ok {
		t.Fatal("domain.json fields is not an array")
	}
	foundOutlets := false
	for _, entry := range fields {
		field, ok := entry.(map[string]any)
		if !ok {
			t.Fatal("field entry is not an object")
		}
		if field["name"] == "outlets" {
			field["sha256"] = sha256Hex(data)
			foundOutlets = true
		}
	}
	if !foundOutlets {
		t.Fatal("outlets descriptor not found")
	}
	saveJSONMap(t, filepath.Join(badOutlet, "domain.json"), doc)
	_, err = ReadDomainArtifact(badOutlet)
	requireErosionPrefix(t, err, "bad outlet value")

	// Bad receiver value with a matching sha256.
	badReceiver := t.TempDir()
	copyDir(t, base, badReceiver)
	receiverPath := filepath.Join(badReceiver, "fields", "receiver.i32")
	data, err = os.ReadFile(receiverPath)
	if err != nil {
		t.Fatal(err)
	}
	data[0] = 0xff
	data[1] = 0xff
	data[2] = 0xff
	data[3] = 0x7f
	if err := os.WriteFile(receiverPath, data, 0o644); err != nil {
		t.Fatal(err)
	}
	doc = loadJSONMap(t, filepath.Join(badReceiver, "domain.json"))
	fields, ok = doc["fields"].([]any)
	if !ok {
		t.Fatal("domain.json fields is not an array")
	}
	for _, entry := range fields {
		field, ok := entry.(map[string]any)
		if !ok {
			t.Fatal("field entry is not an object")
		}
		if field["name"] == "receiver" {
			field["sha256"] = sha256Hex(data)
		}
	}
	saveJSONMap(t, filepath.Join(badReceiver, "domain.json"), doc)
	_, err = ReadDomainArtifact(badReceiver)
	requireErosionPrefix(t, err, "bad receiver value")
}

func TestDomainArtifactWriteValidation(t *testing.T) {
	d, res, params := minimalDomain(t)
	if err := WriteDomainArtifact("", d, res, params); err == nil {
		t.Fatal("empty directory was accepted")
	} else {
		requireErosionPrefix(t, err, "empty directory")
	}
	if err := WriteDomainArtifact(t.TempDir(), nil, res, params); err == nil {
		t.Fatal("nil domain was accepted")
	} else {
		requireErosionPrefix(t, err, "nil domain")
	}
	if err := WriteDomainArtifact(t.TempDir(), d, nil, params); err == nil {
		t.Fatal("nil result was accepted")
	} else {
		requireErosionPrefix(t, err, "nil result")
	}
	badDomain := cloneDomain(d)
	badDomain.Elevation = badDomain.Elevation[:len(badDomain.Elevation)-1]
	if err := WriteDomainArtifact(t.TempDir(), badDomain, res, params); err == nil {
		t.Fatal("short domain elevation was accepted")
	} else {
		requireErosionPrefix(t, err, "short domain elevation")
	}
	badResult := cloneResult(res)
	badResult.Receiver = badResult.Receiver[:len(badResult.Receiver)-1]
	if err := WriteDomainArtifact(t.TempDir(), d, badResult, params); err == nil {
		t.Fatal("short result receiver was accepted")
	} else {
		requireErosionPrefix(t, err, "short result receiver")
	}
	badInputs := cloneDomain(d)
	badInputs.Inputs.RockFactor = []float64{1}
	if err := WriteDomainArtifact(t.TempDir(), badInputs, res, params); err == nil {
		t.Fatal("short rock_factor input was accepted")
	} else {
		requireErosionPrefix(t, err, "short rock_factor input")
	}
	for _, bad := range []float64{-0.1, math.NaN(), math.Inf(1)} {
		badJitter := cloneDomain(d)
		badJitter.JitterFraction = bad
		if err := WriteDomainArtifact(t.TempDir(), badJitter, res, params); err == nil {
			t.Errorf("JitterFraction %v was accepted", bad)
		} else {
			requireErosionPrefix(t, err, "bad JitterFraction")
		}
	}
}
