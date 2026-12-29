// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/erosion"
	"github.com/mattrcole/yaee/internal/climate"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// writeRoleFile creates a file at <dir>/<rel> and registers it as role.
func writeRoleFile(t *testing.T, dir, role, rel, stage, format string) string {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(role+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   role,
		Kind:   worlddir.KindFile,
		Stage:  stage,
		Format: format,
		Path:   rel,
	}); err != nil {
		t.Fatal(err)
	}
	return full
}

func TestResolveWorldInputBase(t *testing.T) {
	dir := t.TempDir()
	base := writeRoleFile(t, dir, worlddir.RoleBase, "base/world.yaee", "yaee", worlddir.FormatYAEEDATA)
	got, role, err := resolveWorldInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if role != worlddir.RoleBase {
		t.Errorf("role = %q, want %q", role, worlddir.RoleBase)
	}
	if got != base {
		t.Errorf("path = %q, want %q", got, base)
	}
}

func TestResolveWorldInputPrefersErosionWorld(t *testing.T) {
	dir := t.TempDir()
	writeRoleFile(t, dir, worlddir.RoleBase, "base/world.yaee", "yaee", worlddir.FormatYAEEDATA)
	erosion := writeRoleFile(t, dir, worlddir.RoleErosionWorld, "erosion/world.yaee", "erosion", worlddir.FormatYAEEDATA)
	got, role, err := resolveWorldInput(dir)
	if err != nil {
		t.Fatal(err)
	}
	if role != worlddir.RoleErosionWorld {
		t.Errorf("role = %q, want %q", role, worlddir.RoleErosionWorld)
	}
	if got != erosion {
		t.Errorf("path = %q, want %q", got, erosion)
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
	if got != path {
		t.Errorf("path = %q, want %q", got, path)
	}
	if role != "" {
		t.Errorf("role = %q, want empty", role)
	}
}

func TestResolveWorldInputDirWithoutManifest(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := resolveWorldInput(dir); err == nil {
		t.Fatal("expected an error for a directory without a manifest")
	}
}

func TestRelativeToWorld(t *testing.T) {
	dir := t.TempDir()
	rel, err := relativeToWorld(dir, filepath.Join(dir, "climate", "surface", "T21"))
	if err != nil {
		t.Fatal(err)
	}
	if rel != "climate/surface/T21" {
		t.Errorf("rel = %q, want %q", rel, "climate/surface/T21")
	}

	outside := filepath.Join(filepath.Dir(dir), "elsewhere")
	if _, err := relativeToWorld(dir, outside); err == nil {
		t.Error("expected an error for a path outside the world directory")
	}
	if _, err := relativeToWorld(dir, dir); err == nil {
		t.Error("expected an error for the world directory itself")
	}
}

func TestRunDownscaleWorld(t *testing.T) {
	cfg := yaee.DefaultConfig()
	cfg.Seed = 1
	cfg.SampleSpacing = 2000
	cfg.Plates = 4
	cfg.Duration = 0
	w, err := yaee.Generate(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	basePath := filepath.Join(dir, "base", "world.yaee")
	if err := os.MkdirAll(filepath.Dir(basePath), 0o755); err != nil {
		t.Fatal(err)
	}
	bf, err := os.Create(basePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := yaee.Write(bf, w); err != nil {
		bf.Close()
		t.Fatal(err)
	}
	if err := bf.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   worlddir.RoleBase,
		Kind:   worlddir.KindFile,
		Stage:  "yaee",
		Format: worlddir.FormatYAEEDATA,
		Path:   "base/world.yaee",
	}); err != nil {
		t.Fatal(err)
	}

	params := erosion.Params{K: 0.01, M: 0.5, Dt: 2, Steps: 1}
	domain, err := erosion.BuildContinentDomain(w, 1000, params)
	if err != nil {
		t.Fatal(err)
	}
	res, err := domain.Run(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}
	if err := erosion.WriteDomainArtifact(filepath.Join(dir, "erosion", "domain"), domain, res, params); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:   worlddir.RoleErosionDomain,
		Kind:   worlddir.KindFile,
		Stage:  "erosion",
		Format: worlddir.FormatErosionDomain,
		Path:   "erosion/domain/domain.json",
		Inputs: []string{worlddir.RoleBase},
	}); err != nil {
		t.Fatal(err)
	}

	const nlat, nlon = 3, 4
	grid := &climate.Grid{
		Lat:               []float64{60, 0, -60},
		Lon:               []float64{0, 90, 180, 270},
		TasMonthly:       make([]float64, 12*nlat*nlon),
		PrMonthly:        make([]float64, 12*nlat*nlon),
		UaLowestMonthly:  make([]float64, 12*nlat*nlon),
		VaLowestMonthly:  make([]float64, 12*nlat*nlon),
	}
	for i := range grid.TasMonthly {
		grid.TasMonthly[i] = 280
		grid.PrMonthly[i] = 1e-5
	}
	for i := range grid.UaLowestMonthly {
		grid.UaLowestMonthly[i] = 3
		grid.VaLowestMonthly[i] = -2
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

	code := runDownscale([]string{
		"-world", dir,
		"-height-attribute", "initial_elevation",
		"-lapse-rate", "5",
		"-blend-km", "100",
		"-orographic-gain", "2",
	})
	if code != 0 {
		t.Fatalf("runDownscale exit code = %d, want 0", code)
	}
	m, err := worlddir.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry, ok := m.Find(worlddir.RoleClimateDownscaled)
	if !ok {
		t.Fatal("manifest has no climate-downscaled role")
	}
	if entry.Stage != "weather" || entry.Format != worlddir.FormatClimateDownscaled || entry.Command != "weather downscale" {
		t.Errorf("downscaled entry = %+v", entry)
	}
	if entry.Path != "climate/downscaled/climate.json" {
		t.Errorf("downscaled path = %q, want climate/downscaled/climate.json", entry.Path)
	}
	wantInputs := []string{worlddir.RoleClimateGrid, worlddir.RoleErosionDomain}
	if !reflect.DeepEqual(entry.Inputs, wantInputs) {
		t.Errorf("downscaled inputs = %v, want %v", entry.Inputs, wantInputs)
	}
	ds, err := climate.ReadDownscaled(filepath.Join(dir, "climate", "downscaled"))
	if err != nil {
		t.Fatal(err)
	}
	if ds.NodeCount != len(domain.Positions) {
		t.Errorf("NodeCount = %d, want %d", ds.NodeCount, len(domain.Positions))
	}
	if ds.DomainPositionsSHA256 != climate.HashPositions(domain.Positions) {
		t.Errorf("positions hash = %s, want %s", ds.DomainPositionsSHA256, climate.HashPositions(domain.Positions))
	}
	if ds.DomainSpacingKm != domain.SpacingKm || ds.DomainRadiusKm != domain.RadiusKm {
		t.Errorf("domain geometry = %g/%g, want %g/%g", ds.DomainSpacingKm, ds.DomainRadiusKm, domain.SpacingKm, domain.RadiusKm)
	}
	if ds.HeightAttribute != "initial_elevation" || ds.LapseRateKPerKm != 5 || ds.BlendKm != 100 || ds.OrographicGain != 2 {
		t.Errorf("params = %q lapse=%g blend=%g gain=%g", ds.HeightAttribute, ds.LapseRateKPerKm, ds.BlendKm, ds.OrographicGain)
	}
	if len(ds.TasMonthly) != len(domain.Positions)*climate.Months ||
		len(ds.PrMonthly) != len(domain.Positions)*climate.Months ||
		len(ds.Runoff) != len(domain.Positions) {
		t.Errorf("field lengths = %d/%d/%d, want %d nodes x 12/12/1",
			len(ds.TasMonthly), len(ds.PrMonthly), len(ds.Runoff), len(domain.Positions))
	}

	if code := runDownscale([]string{"-world", dir, "-height-attribute", "nope"}); code != 2 {
		t.Errorf("invalid height attribute exit code = %d, want 2", code)
	}
}

func TestManifestHasRole(t *testing.T) {
	dir := t.TempDir()
	if ok, err := manifestHasRole(dir, worlddir.RoleClimateSurface); err != nil || ok {
		t.Fatalf("missing manifest: ok=%v err=%v, want false, nil", ok, err)
	}
	writeRoleFile(t, dir, worlddir.RoleClimateSurface, "climate/surface/T21/file.txt", "weather", worlddir.FormatPlaSiCSurface)
	if ok, err := manifestHasRole(dir, worlddir.RoleClimateSurface); err != nil || !ok {
		t.Fatalf("manifest with role: ok=%v err=%v, want true, nil", ok, err)
	}
	if ok, err := manifestHasRole(dir, worlddir.RoleClimateMonthly); err != nil || ok {
		t.Fatalf("manifest without role: ok=%v err=%v, want false, nil", ok, err)
	}
}
