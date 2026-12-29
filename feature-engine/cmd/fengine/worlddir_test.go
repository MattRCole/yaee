// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// writeBaseWorldDir writes w into a new world directory as the base role and
// returns the directory and the world's datafile bytes.
func writeBaseWorldDir(t *testing.T, w *yaee.World) (string, []byte) {
	t.Helper()
	dir := t.TempDir()
	var buf bytes.Buffer
	if err := yaee.Write(&buf, w); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	path := filepath.Join(dir, "base", "world.yaee")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worlddir.Register(dir, worlddir.File{
		Role:    worlddir.RoleBase,
		Kind:    worlddir.KindFile,
		Stage:   "yaee",
		Format:  worlddir.FormatYAEEDATA,
		Path:    "base/world.yaee",
		Command: "yaee generate",
	}); err != nil {
		t.Fatal(err)
	}
	return dir, data
}

func TestLoadWorldFromWorldDir(t *testing.T) {
	w := tinyWorld(t)
	dir, _ := writeBaseWorldDir(t, w)
	file := filepath.Join(dir, "base", "world.yaee")

	fromFile := loadWorld(file)
	fromDir := loadWorld(dir)
	if fromDir.NumSamples() != fromFile.NumSamples() {
		t.Fatalf("world directory gave %d samples, file gave %d", fromDir.NumSamples(), fromFile.NumSamples())
	}
	if !reflect.DeepEqual(fromDir.Config, fromFile.Config) {
		t.Errorf("config from world directory differs from file:\n got %+v\nwant %+v", fromDir.Config, fromFile.Config)
	}
}

func TestPackIntoWorldDir(t *testing.T) {
	w := tinyWorld(t)
	dir, baseData := writeBaseWorldDir(t, w)

	packCommand([]string{"-world", dir})

	stackPath := filepath.Join(dir, "features", "stack.json")
	stackData, err := os.ReadFile(stackPath)
	if err != nil {
		t.Fatalf("read features/stack.json: %v", err)
	}
	if len(stackData) == 0 || stackData[len(stackData)-1] != '\n' {
		t.Error("features/stack.json does not end with a newline")
	}
	var layers []fengine.Layer
	if err := json.Unmarshal(stackData, &layers); err != nil {
		t.Fatalf("parse features/stack.json: %v", err)
	}
	wantLayers := defaultStack(w)
	if len(layers) != len(wantLayers) {
		t.Fatalf("features/stack.json has %d layers, want %d", len(layers), len(wantLayers))
	}

	m, err := worlddir.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry, ok := m.Find(worlddir.RoleFeatureStack)
	if !ok {
		t.Fatal("manifest has no feature-stack entry")
	}
	if entry.Format != worlddir.FormatFeatureStack || entry.Stage != "feature-engine" ||
		entry.Path != "features/stack.json" || entry.Command != "fengine pack" {
		t.Errorf("feature-stack entry = %+v", entry)
	}
	if !reflect.DeepEqual(entry.Inputs, []string{worlddir.RoleBase}) {
		t.Errorf("feature-stack inputs = %v, want [%s]", entry.Inputs, worlddir.RoleBase)
	}
	wantHash, wantBytes, err := worlddir.HashFile(stackPath)
	if err != nil {
		t.Fatal(err)
	}
	if entry.SHA256 != wantHash || entry.Bytes != wantBytes {
		t.Errorf("feature-stack hash/bytes = %s/%d, want %s/%d", entry.SHA256, entry.Bytes, wantHash, wantBytes)
	}

	artifact, err := loadArtifact(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(artifact.Stack) != len(wantLayers) {
		t.Errorf("loadArtifact gave %d layers, want %d", len(artifact.Stack), len(wantLayers))
	}
	if !bytes.Equal(artifact.World, baseData) {
		t.Error("loadArtifact world bytes differ from the base datafile")
	}
}

func TestBakeIntoWorldDir(t *testing.T) {
	w := tinyWorld(t)
	dir, _ := writeBaseWorldDir(t, w)

	bakeCommand([]string{"-world", dir})

	bakedPath := filepath.Join(dir, "features", "baked.yaee")
	f, err := os.Open(bakedPath)
	if err != nil {
		t.Fatalf("open features/baked.yaee: %v", err)
	}
	baked, err := yaee.Read(f)
	f.Close()
	if err != nil {
		t.Fatalf("read features/baked.yaee: %v", err)
	}
	attr := baked.Attribute("baked_elevation")
	if attr == nil || attr.Type != yaee.Float64 || attr.Components != 1 || len(attr.Float64s) != baked.NumSamples() {
		t.Fatalf("baked world has no usable baked_elevation attribute: %+v", attr)
	}

	m, err := worlddir.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry, ok := m.Find(worlddir.RoleBakedWorld)
	if !ok {
		t.Fatal("manifest has no baked-world entry")
	}
	if entry.Format != worlddir.FormatYAEEDATA || entry.Stage != "feature-engine" ||
		entry.Path != "features/baked.yaee" || entry.Command != "fengine bake" {
		t.Errorf("baked-world entry = %+v", entry)
	}
	if !reflect.DeepEqual(entry.Inputs, []string{worlddir.RoleBase}) {
		t.Errorf("baked-world inputs = %v, want [%s]", entry.Inputs, worlddir.RoleBase)
	}
}

func TestLoadArtifactWorldDirWithoutStack(t *testing.T) {
	w := tinyWorld(t)
	dir, baseData := writeBaseWorldDir(t, w)

	artifact, err := loadArtifact(dir)
	if err != nil {
		t.Fatal(err)
	}
	if artifact.Stack == nil || len(artifact.Stack) != 0 {
		t.Errorf("loadArtifact stack = %#v, want an empty stack", artifact.Stack)
	}
	if !bytes.Equal(artifact.World, baseData) {
		t.Error("loadArtifact world bytes differ from the base datafile")
	}
}

func TestPackAndBakeRejectOutWithWorld(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out.yaee")
	if err := runPack([]string{"-in", "world.yaee", "-out", out, "-world", dir}); err == nil {
		t.Error("pack accepted -out and -world together")
	}
	if err := runBake([]string{"-in", "world.yaee", "-out", out, "-world", dir}); err == nil {
		t.Error("bake accepted -out and -world together")
	}
}
