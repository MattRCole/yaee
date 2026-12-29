// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"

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
