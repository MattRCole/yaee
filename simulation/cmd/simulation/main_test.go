// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/erosion"
	"github.com/mattrcole/yaee/internal/climate"
	"github.com/mattrcole/yaee/internal/worlddir"
	"github.com/mattrcole/yaee/simulation"
)

func TestFormatEventLine(t *testing.T) {
	ev := simulation.Event{
		ID:       "evt-000290",
		Time:     730,
		Type:     simulation.EventFamine,
		Subjects: []string{"settlement-0149"},
		Before: []simulation.Field{
			{Name: "population", Value: 4931.646},
			{Name: "food", Value: 1410.538},
		},
		After: []simulation.Field{
			{Name: "population", Value: 4322.778},
			{Name: "food", Value: 0},
			{Name: "deaths", Value: 608.868},
		},
		Cause:      "evt-000289",
		Importance: 0.85,
		Recorded:   false,
	}
	got := formatEventLine(ev)
	for _, want := range []string{
		"day 730",
		"evt-000290",
		"famine",
		"settlement-0149",
		"population 4931.65 -> 4322.78",
		"food 1410.54 -> 0.00",
		"deaths=608.87",
		"cause=evt-000289",
		"importance=0.85",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("line %q does not contain %q", got, want)
		}
	}
	if strings.Contains(got, "recorded=true") {
		t.Errorf("unrecorded event printed recorded=true: %q", got)
	}

	founded := simulation.Event{
		ID:         "evt-000001",
		Time:       0,
		Type:       simulation.EventSettlementFounded,
		Subjects:   []string{"settlement-0001"},
		After:      []simulation.Field{{Name: "population", Value: 198}, {Name: "capacity", Value: 9900}},
		Importance: 0.3,
		Recorded:   true,
		Detail:     map[string]string{"name": "Aelwick"},
	}
	line := formatEventLine(founded)
	for _, want := range []string{"name=\"Aelwick\"", "population=198.00", "capacity=9900.00", "recorded=true"} {
		if !strings.Contains(line, want) {
			t.Errorf("founding line %q does not contain %q", line, want)
		}
	}
}

func smallTestWorld(t *testing.T) *yaee.World {
	t.Helper()
	cfg := yaee.DefaultConfig()
	cfg.Seed = 1
	cfg.SampleSpacing = 2000
	cfg.Plates = 4
	cfg.Duration = 0
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func writeTestWorld(t *testing.T, path string, w *yaee.World) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := yaee.Write(f, w); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func registerTestWorld(t *testing.T, dir, role, rel, stage string) {
	t.Helper()
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   role,
		Kind:   worlddir.KindFile,
		Stage:  stage,
		Format: worlddir.FormatYAEEDATA,
		Path:   rel,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestLoadWorldWorldDirectoryPreference(t *testing.T) {
	w := smallTestWorld(t)
	dir := t.TempDir()
	baseRel := "base/world.yaee"
	erosionRel := "erosion/world.yaee"
	climateRel := "climate/world.yaee"
	writeTestWorld(t, filepath.Join(dir, filepath.FromSlash(baseRel)), w)
	writeTestWorld(t, filepath.Join(dir, filepath.FromSlash(erosionRel)), w)
	writeTestWorld(t, filepath.Join(dir, filepath.FromSlash(climateRel)), w)
	registerTestWorld(t, dir, worlddir.RoleBase, baseRel, "yaee")

	got, role, err := resolveWorldInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if role != worlddir.RoleBase || got != filepath.Join(dir, filepath.FromSlash(baseRel)) {
		t.Fatalf("base resolve = %q, %q", role, got)
	}
	if lw := loadWorld(dir); lw == nil || len(lw.Positions) != len(w.Positions) {
		t.Fatal("loadWorld from base failed")
	}

	registerTestWorld(t, dir, worlddir.RoleErosionWorld, erosionRel, "erosion")
	got, role, err = resolveWorldInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if role != worlddir.RoleErosionWorld || got != filepath.Join(dir, filepath.FromSlash(erosionRel)) {
		t.Fatalf("erosion resolve = %q, %q", role, got)
	}
	if lw := loadWorld(dir); lw == nil || len(lw.Positions) != len(w.Positions) {
		t.Fatal("loadWorld from erosion-world failed")
	}

	registerTestWorld(t, dir, worlddir.RoleClimateWorld, climateRel, "weather")
	got, role, err = resolveWorldInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if role != worlddir.RoleClimateWorld || got != filepath.Join(dir, filepath.FromSlash(climateRel)) {
		t.Fatalf("climate resolve = %q, %q", role, got)
	}
	if lw := loadWorld(dir); lw == nil || len(lw.Positions) != len(w.Positions) {
		t.Fatal("loadWorld from climate-world failed")
	}
}

func TestLoadWorldNativeDomainAndClimate(t *testing.T) {
	w := smallTestWorld(t)
	dir := t.TempDir()
	baseRel := "base/world.yaee"
	writeTestWorld(t, filepath.Join(dir, filepath.FromSlash(baseRel)), w)
	registerTestWorld(t, dir, worlddir.RoleBase, baseRel, "yaee")

	params := erosion.Params{K: 0.01, M: 0.5, Dt: 2, Steps: 1}
	d, err := erosion.BuildContinentDomain(w, 1000, params)
	if err != nil {
		t.Fatal(err)
	}
	res, err := d.Run(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}
	if err := erosion.WriteDomainArtifact(filepath.Join(dir, "erosion", "domain"), d, res, params); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   worlddir.RoleErosionDomain,
		Kind:   worlddir.KindFile,
		Stage:  "erosion",
		Format: worlddir.FormatErosionDomain,
		Path:   "erosion/domain/domain.json",
	}); err != nil {
		t.Fatal(err)
	}

	nlat, nlon := 3, 4
	grid := &climate.Grid{
		Lat:             []float64{60, 0, -60},
		Lon:             []float64{0, 90, 180, 270},
		TasMonthly:      make([]float64, 12*nlat*nlon),
		PrMonthly:       make([]float64, 12*nlat*nlon),
		UaLowestMonthly: make([]float64, 12*nlat*nlon),
		VaLowestMonthly: make([]float64, 12*nlat*nlon),
	}
	for i := range grid.TasMonthly {
		grid.TasMonthly[i] = 280
	}
	for i := range grid.PrMonthly {
		grid.PrMonthly[i] = 1e-5
	}
	if err := climate.Write(filepath.Join(dir, "climate", "grid"), grid); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   worlddir.RoleClimateGrid,
		Kind:   worlddir.KindFile,
		Stage:  "weather",
		Format: worlddir.FormatClimateGrid,
		Path:   "climate/grid/climate.json",
	}); err != nil {
		t.Fatal(err)
	}

	got, roles, err := loadWorldFromDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	wantRoles := []string{worlddir.RoleBase, worlddir.RoleErosionDomain, worlddir.RoleClimateGrid}
	if len(roles) != len(wantRoles) {
		t.Fatalf("roles = %v, want %v", roles, wantRoles)
	}
	for i, want := range wantRoles {
		if roles[i] != want {
			t.Errorf("roles[%d] = %q, want %q", i, roles[i], want)
		}
	}

	elev := got.Attribute(yaee.AttrElevation)
	eroded := got.Attribute(erosion.AttrErodedElevation)
	if elev == nil || eroded == nil {
		t.Fatalf("missing elevation (%v) or eroded_elevation (%v)", elev != nil, eroded != nil)
	}
	if len(eroded.Float64s) != got.NumSamples() {
		t.Fatalf("eroded_elevation has %d values, want %d", len(eroded.Float64s), got.NumSamples())
	}
	differs := false
	for i, h := range elev.Float64s {
		if h > 0 && eroded.Float64s[i] != h {
			differs = true
			break
		}
	}
	if !differs {
		t.Error("eroded_elevation does not differ from elevation on any land sample")
	}

	temp := got.Attribute("temperature_c")
	if temp == nil || len(temp.Float64s) != got.NumSamples() {
		t.Fatalf("temperature_c missing or wrong length")
	}
	if want := 280 - 273.15; math.Abs(temp.Float64s[0]-want) > 1e-12 {
		t.Errorf("temperature_c[0] = %v, want %v", temp.Float64s[0], want)
	}

	precipMM := got.Attribute("precipitation_mm_per_year")
	if precipMM == nil || len(precipMM.Float64s) != got.NumSamples() {
		t.Fatalf("precipitation_mm_per_year missing or wrong length")
	}
	if want := 1e-5 * 86400 * 360; math.Abs(precipMM.Float64s[0]-want) > 1e-9 {
		t.Errorf("precipitation_mm_per_year[0] = %v, want %v", precipMM.Float64s[0], want)
	}

	for _, name := range []string{"precipitation", "runoff"} {
		a := got.Attribute(name)
		if a == nil || len(a.Float64s) != got.NumSamples() {
			t.Fatalf("%s missing or wrong length", name)
		}
		for i, v := range a.Float64s {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Fatalf("%s[%d] = %v is not finite", name, i, v)
			}
		}
	}

	// A climate-downscaled role overrides the coarse climate-grid.
	ds := &climate.Downscaled{
		NodeCount:              len(d.Positions),
		DomainPositionsSHA256: climate.HashPositions(d.Positions),
		DomainSpacingKm:       d.SpacingKm,
		DomainRadiusKm:        d.RadiusKm,
		HeightAttribute:       "elevation",
		LapseRateKPerKm:       climate.DefaultLapseRateKPerKm,
		BlendKm:                climate.DefaultBlendKm,
		OrographicGain:        climate.DefaultOrographicGain,
		GlobalMeanPr:          1e-5,
		LandMeanPr:             1.5e-5,
		TasMonthly:            make([]float64, len(d.Positions)*climate.Months),
		PrMonthly:             make([]float64, len(d.Positions)*climate.Months),
		Runoff:                 make([]float64, len(d.Positions)),
	}
	for i := range ds.TasMonthly {
		ds.TasMonthly[i] = 300
	}
	for i := range ds.PrMonthly {
		ds.PrMonthly[i] = 2e-5
	}
	for i := range ds.Runoff {
		ds.Runoff[i] = 1.5
	}
	if err := climate.WriteDownscaled(filepath.Join(dir, "climate", "downscaled"), ds); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   worlddir.RoleClimateDownscaled,
		Kind:   worlddir.KindFile,
		Stage:  "weather",
		Format: worlddir.FormatClimateDownscaled,
		Path:   "climate/downscaled/climate.json",
		Inputs: []string{worlddir.RoleClimateGrid, worlddir.RoleErosionDomain},
	}); err != nil {
		t.Fatal(err)
	}
	got, roles, err = loadWorldFromDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	wantRoles = []string{worlddir.RoleBase, worlddir.RoleErosionDomain, worlddir.RoleClimateDownscaled}
	if len(roles) != len(wantRoles) {
		t.Fatalf("roles with downscaled = %v, want %v", roles, wantRoles)
	}
	for i, want := range wantRoles {
		if roles[i] != want {
			t.Errorf("roles with downscaled[%d] = %q, want %q", i, roles[i], want)
		}
	}
	if temp := got.Attribute("temperature_c"); temp == nil || math.Abs(temp.Float64s[0]-(300-273.15)) > 1e-9 {
		t.Fatalf("temperature_c = %v, want downscaled 26.85", temp)
	}
	if pr := got.Attribute("precipitation_mm_per_year"); pr == nil || math.Abs(pr.Float64s[0]-2e-5*86400*360) > 1e-9 {
		t.Fatalf("precipitation_mm_per_year = %v, want downscaled value", pr)
	}
	if runoff := got.Attribute("runoff"); runoff == nil || math.Abs(runoff.Float64s[0]-1.5) > 1e-9 {
		t.Fatalf("runoff = %v, want downscaled 1.5", runoff)
	}
}

func TestResolveWorldInputPlainFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "world.yaee")
	if err := os.WriteFile(path, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, role, err := resolveWorldInput(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != path || role != "" {
		t.Fatalf("resolveWorldInput(file) = %q, %q; want %q, empty", got, role, path)
	}
}

func TestSaveAndLoadEngineWorldDirectory(t *testing.T) {
	w := smallTestWorld(t)
	dir := t.TempDir()
	baseRel := "base/world.yaee"
	writeTestWorld(t, filepath.Join(dir, filepath.FromSlash(baseRel)), w)
	registerTestWorld(t, dir, worlddir.RoleBase, baseRel, "yaee")

	eng, err := simulation.New(w, simulation.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	saveEngine(eng, dir)

	simPath := filepath.Join(dir, "simulation", "sim.json")
	info, err := os.Stat(simPath)
	if err != nil {
		t.Fatalf("stat %s: %v", simPath, err)
	}
	if info.IsDir() || info.Size() == 0 {
		t.Fatalf("%s is not a non-empty file", simPath)
	}
	m, err := worlddir.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry, ok := m.Find(worlddir.RoleSimulation)
	if !ok {
		t.Fatal("manifest has no simulation role")
	}
	if entry.Kind != worlddir.KindFile || entry.Stage != "simulation" || entry.Format != worlddir.FormatSimulation {
		t.Errorf("entry = %+v", entry)
	}
	if entry.Path != "simulation/sim.json" {
		t.Errorf("path = %q, want %q", entry.Path, "simulation/sim.json")
	}
	if entry.Command != "simulation" || entry.Version != simulation.Version {
		t.Errorf("command/version = %q/%q, want simulation/%s", entry.Command, entry.Version, simulation.Version)
	}
	if len(entry.SHA256) != 64 || entry.Bytes != info.Size() {
		t.Errorf("sha256/bytes = %q/%d, want 64 hex chars/%d", entry.SHA256, entry.Bytes, info.Size())
	}

	loaded := loadEngine(dir)
	if loaded == nil {
		t.Fatal("loadEngine returned nil")
	}
	if loaded.Now() != eng.Now() {
		t.Errorf("loaded.Now() = %d, want %d", loaded.Now(), eng.Now())
	}
	if len(loaded.Settlements()) != len(eng.Settlements()) {
		t.Errorf("loaded settlements = %d, want %d", len(loaded.Settlements()), len(eng.Settlements()))
	}
}

func TestSaveEnginePreservesExistingEntry(t *testing.T) {
	w := smallTestWorld(t)
	dir := t.TempDir()
	baseRel := "base/world.yaee"
	writeTestWorld(t, filepath.Join(dir, filepath.FromSlash(baseRel)), w)
	registerTestWorld(t, dir, worlddir.RoleBase, baseRel, "yaee")

	eng, err := simulation.New(w, simulation.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	customRel := "custom/save.json"
	if _, _, err := worlddir.WriteAtomic(filepath.Join(dir, filepath.FromSlash(customRel)), eng.Write); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:    worlddir.RoleSimulation,
		Kind:    worlddir.KindFile,
		Stage:   "simulation",
		Format:  worlddir.FormatSimulation,
		Path:    customRel,
		Inputs:  []string{worlddir.RoleBase},
		Command: "custom",
		Version: "v1",
	}); err != nil {
		t.Fatal(err)
	}

	saveEngine(eng, dir)
	if _, err := os.Stat(filepath.Join(dir, "simulation", "sim.json")); !os.IsNotExist(err) {
		t.Errorf("saveEngine wrote simulation/sim.json instead of the existing entry path: err=%v", err)
	}
	m, err := worlddir.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry, ok := m.Find(worlddir.RoleSimulation)
	if !ok {
		t.Fatal("manifest has no simulation role")
	}
	if entry.Path != customRel {
		t.Errorf("path = %q, want %q", entry.Path, customRel)
	}
	if len(entry.Inputs) != 1 || entry.Inputs[0] != worlddir.RoleBase {
		t.Errorf("inputs = %v, want [%s]", entry.Inputs, worlddir.RoleBase)
	}
	if entry.Command != "custom" || entry.Version != "v1" {
		t.Errorf("command/version = %q/%q, want custom/v1", entry.Command, entry.Version)
	}
}

func TestRelativeToWorld(t *testing.T) {
	dir := t.TempDir()
	rel, err := relativeToWorld(dir, filepath.Join(dir, "simulation", "sim.json"))
	if err != nil {
		t.Fatal(err)
	}
	if rel != "simulation/sim.json" {
		t.Errorf("rel = %q, want %q", rel, "simulation/sim.json")
	}
	if _, err := relativeToWorld(dir, filepath.Join(filepath.Dir(dir), "elsewhere")); err == nil {
		t.Error("expected an error for a path outside the world directory")
	}
	if _, err := relativeToWorld(dir, dir); err == nil {
		t.Error("expected an error for the world directory itself")
	}
}

func TestRunCommandWorldDirectory(t *testing.T) {
	w := smallTestWorld(t)
	dir := t.TempDir()
	baseRel := "base/world.yaee"
	writeTestWorld(t, filepath.Join(dir, filepath.FromSlash(baseRel)), w)
	registerTestWorld(t, dir, worlddir.RoleBase, baseRel, "yaee")

	if err := runCommand(context.Background(), []string{"-world", dir, "-years", "0"}); err != nil {
		t.Fatal(err)
	}
	simPath := filepath.Join(dir, "simulation", "sim.json")
	if _, err := os.Stat(simPath); err != nil {
		t.Fatalf("stat %s: %v", simPath, err)
	}
	m, err := worlddir.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry, ok := m.Find(worlddir.RoleSimulation)
	if !ok {
		t.Fatal("manifest has no simulation role")
	}
	if entry.Path != "simulation/sim.json" {
		t.Errorf("path = %q, want %q", entry.Path, "simulation/sim.json")
	}
	if entry.Command != "simulation run" || entry.Version != simulation.Version {
		t.Errorf("command/version = %q/%q, want simulation run/%s", entry.Command, entry.Version, simulation.Version)
	}
	if len(entry.Inputs) != 1 || entry.Inputs[0] != worlddir.RoleBase {
		t.Errorf("inputs = %v, want [%s]", entry.Inputs, worlddir.RoleBase)
	}
}
