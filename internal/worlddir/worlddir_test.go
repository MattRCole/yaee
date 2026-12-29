// SPDX-License-Identifier: AGPL-3.0-or-later

package worlddir

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const zeroHash = "0000000000000000000000000000000000000000000000000000000000000000"

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func writeManifestRaw(t *testing.T, dir, body string) {
	t.Helper()
	writeFile(t, filepath.Join(dir, ManifestName), []byte(body))
}

func sha(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func registerBase(t *testing.T, dir string, content []byte) File {
	t.Helper()
	writeFile(t, filepath.Join(dir, "base", "world.yaee"), content)
	f, err := Register(dir, File{
		Role:   RoleBase,
		Kind:   KindFile,
		Stage:  "yaee",
		Format: FormatYAEEDATA,
		Path:   "base/world.yaee",
	})
	if err != nil {
		t.Fatalf("register base: %v", err)
	}
	return f
}

func TestRoundTripFileEntry(t *testing.T) {
	dir := t.TempDir()
	data := []byte("hello world datafile bytes")
	wantHash := sha(data)
	f := registerBase(t, dir, data)
	if f.SHA256 != wantHash || f.Bytes != int64(len(data)) {
		t.Fatalf("Register returned sha256=%q bytes=%d, want %q %d", f.SHA256, f.Bytes, wantHash, len(data))
	}
	if !IsWorldDir(dir) {
		t.Fatal("IsWorldDir = false, want true")
	}

	m, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if m.Magic != Magic || m.FormatVersion != FormatVersion {
		t.Fatalf("manifest header = %q/%d", m.Magic, m.FormatVersion)
	}
	if len(m.Files) != 1 {
		t.Fatalf("len(Files) = %d, want 1", len(m.Files))
	}
	got, ok := m.Find(RoleBase)
	if !ok {
		t.Fatal("Find(base) = false")
	}
	if !reflect.DeepEqual(got, f) {
		t.Fatalf("loaded entry = %+v, want %+v", got, f)
	}

	// Save writes indented JSON with a trailing newline.
	raw, err := os.ReadFile(filepath.Join(dir, ManifestName))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	text := string(raw)
	if !strings.HasSuffix(text, "}\n") {
		t.Fatalf("manifest does not end with newline: %q", text)
	}
	if !strings.Contains(text, "\n  \"magic\": \"YAEEWORLD\",") {
		t.Fatalf("manifest is not indented by two spaces:\n%s", text)
	}
	if !strings.Contains(text, "\"files\": [") {
		t.Fatalf("manifest lacks files array:\n%s", text)
	}
}

func TestSaveDoesNotMutateOrderAndSorts(t *testing.T) {
	dir := t.TempDir()
	m := New("test-world")
	m.Files = []File{
		{Role: "zeta", Kind: KindFile, Stage: "yaee", Format: FormatYAEEDATA, Path: "zeta/world.yaee", SHA256: zeroHash, Bytes: 0},
		{Role: "alpha", Kind: KindFile, Stage: "yaee", Format: FormatYAEEDATA, Path: "alpha/world.yaee", SHA256: zeroHash, Bytes: 0},
		{Role: "middle", Kind: KindFile, Stage: "yaee", Format: FormatYAEEDATA, Path: "middle/world.yaee", SHA256: zeroHash, Bytes: 0},
	}
	if err := Save(dir, m); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if m.Files[0].Role != "zeta" || m.Files[1].Role != "alpha" || m.Files[2].Role != "middle" {
		t.Fatalf("Save mutated caller's Files order: %+v", m.Files)
	}
	loaded, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := []string{"alpha", "middle", "zeta"}
	for i, role := range want {
		if loaded.Files[i].Role != role {
			t.Fatalf("Files[%d].Role = %q, want %q", i, loaded.Files[i].Role, role)
		}
	}
	if loaded.Name != "test-world" {
		t.Fatalf("Name = %q, want test-world", loaded.Name)
	}
}

func TestRegisterReplacesSameRole(t *testing.T) {
	dir := t.TempDir()
	data := []byte("first version")
	f1 := registerBase(t, dir, data)

	data2 := []byte("second version, longer")
	writeFile(t, filepath.Join(dir, "base", "world.yaee"), data2)
	f2, err := Register(dir, File{
		Role:    RoleBase,
		Kind:    KindFile,
		Stage:   "yaee",
		Format:  FormatYAEEDATA,
		Path:    "base/world.yaee",
		Command: "yaee generate",
		Version: "1.2.3",
	})
	if err != nil {
		t.Fatalf("Register replace: %v", err)
	}
	if f1.SHA256 == f2.SHA256 {
		t.Fatal("replacement did not change sha256")
	}
	m, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(m.Files) != 1 {
		t.Fatalf("len(Files) = %d, want 1 after replace", len(m.Files))
	}
	if !reflect.DeepEqual(m.Files[0], f2) {
		t.Fatalf("entry = %+v, want %+v", m.Files[0], f2)
	}
	if m.Files[0].Command != "yaee generate" || m.Files[0].Version != "1.2.3" {
		t.Fatalf("optional fields lost: %+v", m.Files[0])
	}
}

func TestResolveSelectFindPath(t *testing.T) {
	dir := t.TempDir()
	content := []byte("base data")
	registerBase(t, dir, content)

	// Add a second role with an input.
	stackData := []byte(`{"layers":[]}`)
	writeFile(t, filepath.Join(dir, "features", "stack.json"), stackData)
	if _, err := Register(dir, File{
		Role:   RoleFeatureStack,
		Kind:   KindFile,
		Stage:  "feature-engine",
		Format: FormatFeatureStack,
		Path:   "features/stack.json",
		Inputs: []string{RoleBase},
	}); err != nil {
		t.Fatalf("Register feature-stack: %v", err)
	}

	p, err := Resolve(dir, RoleBase)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	wantBase := filepath.Join(dir, "base", "world.yaee")
	if p != wantBase {
		t.Fatalf("Resolve(base) = %q, want %q", p, wantBase)
	}

	m, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	f, ok := m.Find(RoleFeatureStack)
	if !ok {
		t.Fatal("Find(feature-stack) = false")
	}
	if f.Role != RoleFeatureStack {
		t.Fatalf("Find role = %q", f.Role)
	}
	if _, ok := m.Find("nope"); ok {
		t.Fatal("Find(nope) = true")
	}
	mp, err := m.Path(dir, RoleFeatureStack)
	if err != nil {
		t.Fatalf("Manifest.Path: %v", err)
	}
	if mp != filepath.Join(dir, "features", "stack.json") {
		t.Fatalf("Manifest.Path = %q", mp)
	}
	if _, err := m.Path(dir, "nope"); !errors.Is(err, ErrMissingRole) {
		t.Fatalf("Manifest.Path missing error = %v, want ErrMissingRole", err)
	}

	// Select tries roles in argument order.
	sel, sp, err := Select(dir, RoleErosionWorld, RoleFeatureStack, RoleBase)
	if err != nil {
		t.Fatalf("Select: %v", err)
	}
	if sel.Role != RoleFeatureStack {
		t.Fatalf("Select returned role %q, want feature-stack", sel.Role)
	}
	if sp != filepath.Join(dir, "features", "stack.json") {
		t.Fatalf("Select path = %q", sp)
	}

	// Select with no matching role names every role tried.
	_, _, err = Select(dir, RoleErosionWorld, RoleClimateWorld)
	if !errors.Is(err, ErrMissingRole) {
		t.Fatalf("Select missing error = %v, want ErrMissingRole", err)
	}
	for _, role := range []string{RoleErosionWorld, RoleClimateWorld} {
		if !strings.Contains(err.Error(), role) {
			t.Fatalf("Select error %q does not mention %q", err, role)
		}
	}
	if _, err := Resolve(dir, "nope"); !errors.Is(err, ErrMissingRole) {
		t.Fatalf("Resolve missing error = %v, want ErrMissingRole", err)
	}
}

func TestDirectoryEntries(t *testing.T) {
	dir := t.TempDir()
	surface := filepath.Join(dir, "climate", "surface", "T21")
	if err := os.MkdirAll(surface, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	f, err := Register(dir, File{
		Role:   RoleClimateSurface,
		Kind:   KindDirectory,
		Stage:  "weather",
		Format: FormatPlaSiCSurface,
		Path:   "climate/surface/T21",
	})
	if err != nil {
		t.Fatalf("Register directory: %v", err)
	}
	if f.SHA256 != "" || f.Bytes != 0 {
		t.Fatalf("directory entry sha=%q bytes=%d, want empty/0", f.SHA256, f.Bytes)
	}
	m, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := m.Verify(dir); err != nil {
		t.Fatalf("Verify directory: %v", err)
	}
	if err := os.RemoveAll(surface); err != nil {
		t.Fatalf("remove dir: %v", err)
	}
	if err := m.Verify(dir); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("Verify missing directory = %v, want ErrCorrupt", err)
	}
}

func TestVerify(t *testing.T) {
	dir := t.TempDir()
	data := []byte("verify me please")
	registerBase(t, dir, data)
	m, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := m.Verify(dir); err != nil {
		t.Fatalf("Verify success case: %v", err)
	}

	// Wrong size.
	t.Run("wrong size", func(t *testing.T) {
		d := t.TempDir()
		registerBase(t, d, data)
		writeFile(t, filepath.Join(d, "base", "world.yaee"), append(append([]byte(nil), data...), 'x'))
		mm, err := Load(d)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if err := mm.Verify(d); !errors.Is(err, ErrCorrupt) {
			t.Fatalf("Verify = %v, want ErrCorrupt", err)
		}
	})

	// Wrong checksum with the same size.
	t.Run("wrong checksum", func(t *testing.T) {
		d := t.TempDir()
		registerBase(t, d, data)
		altered := append([]byte(nil), data...)
		altered[0] ^= 0xff
		writeFile(t, filepath.Join(d, "base", "world.yaee"), altered)
		mm, err := Load(d)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if err := mm.Verify(d); !errors.Is(err, ErrCorrupt) {
			t.Fatalf("Verify = %v, want ErrCorrupt", err)
		}
	})

	// Missing file.
	t.Run("missing file", func(t *testing.T) {
		d := t.TempDir()
		registerBase(t, d, data)
		if err := os.Remove(filepath.Join(d, "base", "world.yaee")); err != nil {
			t.Fatalf("remove: %v", err)
		}
		mm, err := Load(d)
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if err := mm.Verify(d); !errors.Is(err, ErrCorrupt) {
			t.Fatalf("Verify = %v, want ErrCorrupt", err)
		}
	})
}

func TestLoadErrors(t *testing.T) {
	validFile := `{
  "role": "base",
  "kind": "file",
  "stage": "yaee",
  "format": "yaeedata",
  "path": "base/world.yaee",
  "sha256": "` + zeroHash + `",
  "bytes": 10
}`

	tests := []struct {
		name    string
		setup   func(t *testing.T, dir string)
		wantErr error
	}{
		{
			name: "missing manifest",
			setup: func(t *testing.T, dir string) {
			},
			wantErr: ErrNotWorldDir,
		},
		{
			name: "bad magic",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"NOPE","format_version":1,"files":[]}`)
			},
			wantErr: ErrNotWorldDir,
		},
		{
			name: "bad version",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":2,"files":[]}`)
			},
			wantErr: ErrUnsupportedVersion,
		},
		{
			name: "malformed JSON",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic": "YAEEWORLD", `)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "missing magic",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"format_version":1,"files":[]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "missing format version",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","files":[]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "missing files",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "null files",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":null}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "duplicate roles",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[`+validFile+`,`+validFile+`]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "invalid kind",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "symlink", "stage": "yaee", "format": "yaeedata",
  "path": "base/world.yaee", "sha256": "`+zeroHash+`", "bytes": 10}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "invalid format",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "file", "stage": "yaee", "format": "bogus",
  "path": "base/world.yaee", "sha256": "`+zeroHash+`", "bytes": 10}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "missing required member",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "file", "stage": "yaee", "format": "yaeedata",
  "path": "base/world.yaee", "bytes": 10}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "invalid sha256",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "file", "stage": "yaee", "format": "yaeedata",
  "path": "base/world.yaee", "sha256": "ABC", "bytes": 10}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "uppercase sha256",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "file", "stage": "yaee", "format": "yaeedata",
  "path": "base/world.yaee", "sha256": "`+strings.Repeat("A", 64)+`", "bytes": 10}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "negative bytes",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "file", "stage": "yaee", "format": "yaeedata",
  "path": "base/world.yaee", "sha256": "`+zeroHash+`", "bytes": -1}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "invalid path absolute",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "file", "stage": "yaee", "format": "yaeedata",
  "path": "/base/world.yaee", "sha256": "`+zeroHash+`", "bytes": 10}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "invalid path dotdot",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "file", "stage": "yaee", "format": "yaeedata",
  "path": "../world.yaee", "sha256": "`+zeroHash+`", "bytes": 10}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "invalid path manifest",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "file", "stage": "yaee", "format": "yaeedata",
  "path": "manifest.json", "sha256": "`+zeroHash+`", "bytes": 10}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "missing input role",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "erosion-world", "kind": "file", "stage": "erosion", "format": "yaeedata",
  "path": "erosion/world.yaee", "sha256": "`+zeroHash+`", "bytes": 10,
  "inputs": ["base"]}]}`)
			},
			wantErr: ErrCorrupt,
		},
		{
			name: "self input role",
			setup: func(t *testing.T, dir string) {
				writeManifestRaw(t, dir, `{"magic":"YAEEWORLD","format_version":1,"files":[{
  "role": "base", "kind": "file", "stage": "yaee", "format": "yaeedata",
  "path": "base/world.yaee", "sha256": "`+zeroHash+`", "bytes": 10,
  "inputs": ["base"]}]}`)
			},
			wantErr: ErrCorrupt,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.setup(t, dir)
			_, err := Load(dir)
			if err == nil {
				t.Fatal("Load succeeded, want error")
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Load error = %v, want errors.Is %v", err, tc.wantErr)
			}
		})
	}
}

func TestRegisterErrors(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		dir := t.TempDir()
		_, err := Register(dir, File{
			Role:   RoleBase,
			Kind:   KindFile,
			Stage:  "yaee",
			Format: FormatYAEEDATA,
			Path:   "base/world.yaee",
		})
		if err == nil {
			t.Fatal("Register succeeded for missing file, want error")
		}
		if !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("Register error = %v, want os.ErrNotExist", err)
		}
		if IsWorldDir(dir) {
			t.Fatal("Register created a manifest for a missing file")
		}
	})

	t.Run("missing directory", func(t *testing.T) {
		dir := t.TempDir()
		_, err := Register(dir, File{
			Role:   RoleClimateSurface,
			Kind:   KindDirectory,
			Stage:  "weather",
			Format: FormatPlaSiCSurface,
			Path:   "climate/surface/T21",
		})
		if err == nil {
			t.Fatal("Register succeeded for missing directory, want error")
		}
	})

	t.Run("invalid input not in manifest", func(t *testing.T) {
		dir := t.TempDir()
		registerBase(t, dir, []byte("base"))
		writeFile(t, filepath.Join(dir, "features", "stack.json"), []byte("{}"))
		_, err := Register(dir, File{
			Role:   RoleFeatureStack,
			Kind:   KindFile,
			Stage:  "feature-engine",
			Format: FormatFeatureStack,
			Path:   "features/stack.json",
			Inputs: []string{RoleErosionWorld},
		})
		if err == nil {
			t.Fatal("Register accepted an input role not in the manifest")
		}
		if !errors.Is(err, ErrCorrupt) {
			t.Fatalf("Register error = %v, want ErrCorrupt", err)
		}
	})

	t.Run("invalid input self", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "base", "world.yaee"), []byte("base"))
		_, err := Register(dir, File{
			Role:   RoleBase,
			Kind:   KindFile,
			Stage:  "yaee",
			Format: FormatYAEEDATA,
			Path:   "base/world.yaee",
			Inputs: []string{RoleBase},
		})
		if err == nil {
			t.Fatal("Register accepted an entry whose input is itself")
		}
	})

	t.Run("wrong kind for existing path", func(t *testing.T) {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "base", "world.yaee"), []byte("base"))
		_, err := Register(dir, File{
			Role:   RoleBase,
			Kind:   KindDirectory,
			Stage:  "yaee",
			Format: FormatYAEEDATA,
			Path:   "base/world.yaee",
		})
		if err == nil {
			t.Fatal("Register accepted a file as a directory entry")
		}
	})
}

func TestWriteAtomic(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "a", "b", "out.bin")
		payload := []byte("atomic payload")
		hash, n, err := WriteAtomic(target, func(w io.Writer) error {
			_, err := w.Write(payload)
			return err
		})
		if err != nil {
			t.Fatalf("WriteAtomic: %v", err)
		}
		if hash != sha(payload) || n != int64(len(payload)) {
			t.Fatalf("got %q/%d, want %q/%d", hash, n, sha(payload), len(payload))
		}
		got, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("read target: %v", err)
		}
		if string(got) != string(payload) {
			t.Fatalf("content = %q, want %q", got, payload)
		}
		info, err := os.Stat(target)
		if err != nil {
			t.Fatalf("stat target: %v", err)
		}
		if perm := info.Mode().Perm(); perm != 0o644 {
			t.Fatalf("permission = %o, want 644", perm)
		}
		if _, err := os.Stat(target + ".tmp"); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("temporary file left behind: %v", err)
		}
	})

	t.Run("failure cleanup", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "sub", "out.bin")
		boom := errors.New("boom")
		_, _, err := WriteAtomic(target, func(w io.Writer) error {
			if _, err := w.Write([]byte("partial")); err != nil {
				return err
			}
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatalf("WriteAtomic error = %v, want boom", err)
		}
		if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("target exists after failed WriteAtomic: %v", err)
		}
		if _, err := os.Stat(target + ".tmp"); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("temporary file left behind after failed WriteAtomic: %v", err)
		}
	})

	t.Run("failure keeps existing target", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "keep.bin")
		if err := os.WriteFile(target, []byte("original"), 0o644); err != nil {
			t.Fatalf("write original: %v", err)
		}
		boom := errors.New("boom")
		_, _, err := WriteAtomic(target, func(w io.Writer) error {
			_, _ = w.Write([]byte("new"))
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatalf("WriteAtomic error = %v, want boom", err)
		}
		got, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("read target: %v", err)
		}
		if string(got) != "original" {
			t.Fatalf("target = %q, want original", got)
		}
		if _, err := os.Stat(target + ".tmp"); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("temporary file left behind: %v", err)
		}
	})
}

func TestHashFile(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("hash me")
	p := filepath.Join(dir, "f")
	writeFile(t, p, payload)
	hash, n, err := HashFile(p)
	if err != nil {
		t.Fatalf("HashFile: %v", err)
	}
	if hash != sha(payload) || n != int64(len(payload)) {
		t.Fatalf("got %q/%d, want %q/%d", hash, n, sha(payload), len(payload))
	}
	if _, _, err := HashFile(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("HashFile succeeded for missing file")
	}
}

func TestIsWorldDir(t *testing.T) {
	dir := t.TempDir()
	if IsWorldDir(dir) {
		t.Fatal("IsWorldDir true on empty directory")
	}
	registerBase(t, dir, []byte("data"))
	if !IsWorldDir(dir) {
		t.Fatal("IsWorldDir false after manifest written")
	}
	// A directory named manifest.json is not a regular file.
	other := t.TempDir()
	if err := os.Mkdir(filepath.Join(other, ManifestName), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if IsWorldDir(other) {
		t.Fatal("IsWorldDir true when manifest.json is a directory")
	}
}
