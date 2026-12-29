// SPDX-License-Identifier: AGPL-3.0-or-later

// Package worlddir reads and writes world directories: a directory holding a
// manifest.json and the stage outputs of one world.
//
// The manifest format is specified in docs/world-directory.md.
package worlddir

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mattrcole/yaee/internal/cerrs"
)

// Manifest file constants.
const (
	// ManifestName is the name of the manifest file inside a world directory.
	ManifestName = "manifest.json"
	// Magic is the value of the manifest's magic member.
	Magic = "YAEEWORLD"
	// FormatVersion is the manifest format version written by this package.
	FormatVersion = 1
)

// Role names from docs/world-directory.md section 3.
const (
	// RoleBase is the yaee world datafile.
	RoleBase = "base"
	// RoleFeatureStack is the feature-engine stack JSON file.
	RoleFeatureStack = "feature-stack"
	// RoleBakedWorld is the feature-engine baked world datafile.
	RoleBakedWorld = "baked-world"
	// RoleErosionDomain is the erosion domain descriptor.
	RoleErosionDomain = "erosion-domain"
	// RoleErosionWorld is the eroded world datafile.
	RoleErosionWorld = "erosion-world"
	// RoleClimateSurface is the directory of PlaSiC surface input files.
	RoleClimateSurface = "climate-surface"
	// RoleClimateMonthly is the directory of PlaSiC monthly output files.
	RoleClimateMonthly = "climate-monthly"
	// RoleClimateGrid is the portable native-grid climate layer.
	RoleClimateGrid = "climate-grid"
	// RoleClimateDownscaled is the climate downscaled onto the erosion domain.
	RoleClimateDownscaled = "climate-downscaled"
	// RoleClimateWorld is the world datafile with attached climate attributes.
	RoleClimateWorld = "climate-world"
	// RoleSimulation is the simulation artifact.
	RoleSimulation = "simulation"
)

// Entry kinds.
const (
	// KindFile is a regular file entry.
	KindFile = "file"
	// KindDirectory is a directory entry.
	KindDirectory = "directory"
)

// Format names from docs/world-directory.md section 3.
const (
	// FormatYAEEDATA is the yaee datafile format.
	FormatYAEEDATA = "yaeedata"
	// FormatFeatureStack is the feature-engine stack JSON format.
	FormatFeatureStack = "feature-stack-json"
	// FormatErosionDomain is the erosion domain descriptor format.
	FormatErosionDomain = "erosion-domain"
	// FormatPlaSiCSurface is the PlaSiC surface input directory format.
	FormatPlaSiCSurface = "plasic-surface"
	// FormatPlaSiCMonthly is the PlaSiC monthly output directory format.
	FormatPlaSiCMonthly = "plasic-monthly"
	// FormatClimateGrid is the portable native-grid climate layer format.
	FormatClimateGrid = "climate-grid"
	// FormatClimateDownscaled is the downscaled climate layer format.
	FormatClimateDownscaled = "climate-downscaled"
	// FormatSimulation is the simulation JSON format.
	FormatSimulation = "simu-json"
)

// Sentinel errors.
var (
	// ErrNotWorldDir means the path does not hold a world directory manifest
	// with the expected magic.
	ErrNotWorldDir = cerrs.Error("worlddir: not a world directory")
	// ErrUnsupportedVersion means the manifest's format_version is not supported.
	ErrUnsupportedVersion = cerrs.Error("worlddir: unsupported manifest version")
	// ErrCorrupt means the manifest or an artifact it lists is invalid or
	// does not match its recorded hash or size.
	ErrCorrupt = cerrs.Error("worlddir: corrupt manifest")
	// ErrMissingRole means a manifest has no entry for a requested role.
	ErrMissingRole = cerrs.Error("worlddir: role not found")
)

// File is one entry in a manifest's files array.
type File struct {
	Role    string   `json:"role"`
	Kind    string   `json:"kind"`
	Stage   string   `json:"stage"`
	Format  string   `json:"format"`
	Path    string   `json:"path"`
	SHA256  string   `json:"sha256"`
	Bytes   int64    `json:"bytes"`
	Inputs  []string `json:"inputs,omitempty"`
	Command string   `json:"command,omitempty"`
	Version string   `json:"version,omitempty"`
}

// Manifest is the contents of a world directory's manifest.json.
type Manifest struct {
	Magic         string `json:"magic"`
	FormatVersion int    `json:"format_version"`
	Name          string `json:"name,omitempty"`
	Files         []File `json:"files"`
}

// rawManifest mirrors Manifest with pointers so missing and null members can
// be distinguished from empty values.
type rawManifest struct {
	Magic         *string    `json:"magic"`
	FormatVersion *int       `json:"format_version"`
	Name          *string    `json:"name"`
	Files         *[]rawFile `json:"files"`
}

// rawFile mirrors File with pointers so missing and null members can be
// distinguished from empty values.
type rawFile struct {
	Role    *string   `json:"role"`
	Kind    *string   `json:"kind"`
	Stage   *string   `json:"stage"`
	Format  *string   `json:"format"`
	Path    *string   `json:"path"`
	SHA256  *string   `json:"sha256"`
	Bytes   *int64    `json:"bytes"`
	Inputs  *[]string `json:"inputs"`
	Command *string   `json:"command"`
	Version *string   `json:"version"`
}

var knownFormats = map[string]bool{
	FormatYAEEDATA:          true,
	FormatFeatureStack:      true,
	FormatErosionDomain:     true,
	FormatPlaSiCSurface:     true,
	FormatPlaSiCMonthly:     true,
	FormatClimateGrid:       true,
	FormatClimateDownscaled: true,
	FormatSimulation:        true,
}

// Load reads and validates <dir>/manifest.json.
func Load(dir string) (*Manifest, error) {
	path := filepath.Join(dir, ManifestName)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%w: %s does not exist", ErrNotWorldDir, path)
		}
		return nil, fmt.Errorf("worlddir: read %s: %w", path, err)
	}

	var raw rawManifest
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrCorrupt, path, err)
	}

	if raw.Magic == nil {
		return nil, fmt.Errorf("%w: %s: missing magic", ErrCorrupt, path)
	}
	if *raw.Magic != Magic {
		return nil, fmt.Errorf("%w: %s: magic %q, want %q", ErrNotWorldDir, path, *raw.Magic, Magic)
	}
	if raw.FormatVersion == nil {
		return nil, fmt.Errorf("%w: %s: missing format_version", ErrCorrupt, path)
	}
	if *raw.FormatVersion != FormatVersion {
		return nil, fmt.Errorf("%w: %s: format_version %d, want %d", ErrUnsupportedVersion, path, *raw.FormatVersion, FormatVersion)
	}
	if raw.Files == nil {
		return nil, fmt.Errorf("%w: %s: missing files", ErrCorrupt, path)
	}

	m := &Manifest{
		Magic:         *raw.Magic,
		FormatVersion: *raw.FormatVersion,
		Files:         make([]File, 0, len(*raw.Files)),
	}
	if raw.Name != nil {
		m.Name = *raw.Name
	}
	for i, rf := range *raw.Files {
		f, err := fromRawFile(rf)
		if err != nil {
			return nil, fmt.Errorf("%w: %s: files[%d]: %v", ErrCorrupt, path, i, err)
		}
		m.Files = append(m.Files, f)
	}
	if err := validateEntries(m.Files); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrCorrupt, path, err)
	}
	return m, nil
}

// fromRawFile converts a raw JSON file entry, reporting missing required
// members and wrong JSON types.
func fromRawFile(rf rawFile) (File, error) {
	if rf.Role == nil {
		return File{}, errors.New("missing role")
	}
	if rf.Kind == nil {
		return File{}, errors.New("missing kind")
	}
	if rf.Stage == nil {
		return File{}, errors.New("missing stage")
	}
	if rf.Format == nil {
		return File{}, errors.New("missing format")
	}
	if rf.Path == nil {
		return File{}, errors.New("missing path")
	}
	f := File{
		Role:   *rf.Role,
		Kind:   *rf.Kind,
		Stage:  *rf.Stage,
		Format: *rf.Format,
		Path:   *rf.Path,
	}
	switch f.Kind {
	case KindFile:
		if rf.SHA256 == nil {
			return File{}, fmt.Errorf("role %q: missing sha256", f.Role)
		}
		if rf.Bytes == nil {
			return File{}, fmt.Errorf("role %q: missing bytes", f.Role)
		}
		f.SHA256 = *rf.SHA256
		f.Bytes = *rf.Bytes
	case KindDirectory:
		if rf.SHA256 != nil {
			f.SHA256 = *rf.SHA256
		}
		if rf.Bytes != nil {
			f.Bytes = *rf.Bytes
		}
	default:
		return File{}, fmt.Errorf("role %q: invalid kind %q", f.Role, f.Kind)
	}
	if rf.Inputs != nil {
		f.Inputs = append([]string(nil), (*rf.Inputs)...)
	}
	if rf.Command != nil {
		f.Command = *rf.Command
	}
	if rf.Version != nil {
		f.Version = *rf.Version
	}
	return f, nil
}

// validateEntries checks all file entries and their inputs against each other.
func validateEntries(files []File) error {
	roles := make(map[string]bool, len(files))
	for i, f := range files {
		if err := validateFileFields(f); err != nil {
			return fmt.Errorf("files[%d]: %v", i, err)
		}
		if roles[f.Role] {
			return fmt.Errorf("files[%d]: duplicate role %q", i, f.Role)
		}
		roles[f.Role] = true
	}
	for i, f := range files {
		for j, in := range f.Inputs {
			if in == "" {
				return fmt.Errorf("files[%d]: role %q: inputs[%d] is empty", i, f.Role, j)
			}
			if in == f.Role {
				return fmt.Errorf("files[%d]: role %q: input %q refers to itself", i, f.Role, in)
			}
			if !roles[in] {
				return fmt.Errorf("files[%d]: role %q: input %q is not in files", i, f.Role, in)
			}
		}
	}
	return nil
}

// validateFileFields validates one entry's role, kind, stage, format, path,
// and hash/size fields.
func validateFileFields(f File) error {
	if f.Role == "" {
		return errors.New("role is empty")
	}
	switch f.Kind {
	case KindFile, KindDirectory:
	default:
		return fmt.Errorf("role %q: invalid kind %q", f.Role, f.Kind)
	}
	if f.Stage == "" {
		return fmt.Errorf("role %q: stage is empty", f.Role)
	}
	if !knownFormats[f.Format] {
		return fmt.Errorf("role %q: invalid format %q", f.Role, f.Format)
	}
	if err := validatePath(f.Path); err != nil {
		return fmt.Errorf("role %q: %v", f.Role, err)
	}
	if f.Kind == KindFile {
		if err := validateSHA256(f.SHA256); err != nil {
			return fmt.Errorf("role %q: %v", f.Role, err)
		}
		if f.Bytes < 0 {
			return fmt.Errorf("role %q: bytes %d is negative", f.Role, f.Bytes)
		}
	} else {
		if f.SHA256 != "" {
			return fmt.Errorf("role %q: directory sha256 must be empty", f.Role)
		}
		if f.Bytes != 0 {
			return fmt.Errorf("role %q: directory bytes must be 0, got %d", f.Role, f.Bytes)
		}
	}
	return nil
}

// validatePath enforces the manifest path rules from docs/world-directory.md
// section 2.
func validatePath(p string) error {
	if p == "" {
		return errors.New("path is empty")
	}
	if strings.Contains(p, "\\") {
		return fmt.Errorf("path %q contains a backslash", p)
	}
	if strings.HasPrefix(p, "/") {
		return fmt.Errorf("path %q is absolute", p)
	}
	if p == ManifestName {
		return fmt.Errorf("path %q is the manifest", p)
	}
	for _, elem := range strings.Split(p, "/") {
		switch elem {
		case "":
			return fmt.Errorf("path %q has an empty element", p)
		case ".", "..":
			return fmt.Errorf("path %q has a %q element", p, elem)
		}
	}
	clean := filepath.Clean(filepath.FromSlash(p))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return fmt.Errorf("path %q escapes the world directory", p)
	}
	return nil
}

// validateSHA256 checks for 64 lowercase hexadecimal characters.
func validateSHA256(s string) error {
	if len(s) != sha256.Size*2 {
		return fmt.Errorf("sha256 %q is not %d characters", s, sha256.Size*2)
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return fmt.Errorf("sha256 %q is not lowercase hex", s)
		}
	}
	return nil
}

// New returns an empty version-1 manifest with the given name.
func New(name string) *Manifest {
	return &Manifest{
		Magic:         Magic,
		FormatVersion: FormatVersion,
		Name:          name,
		Files:         []File{},
	}
}

// Save validates m and atomically writes it as <dir>/manifest.json. Files are
// sorted by role without mutating m.
func Save(dir string, m *Manifest) error {
	if m == nil {
		return fmt.Errorf("%w: nil manifest", ErrCorrupt)
	}
	copyM := Manifest{
		Magic:         m.Magic,
		FormatVersion: m.FormatVersion,
		Name:          m.Name,
		Files:         make([]File, len(m.Files)),
	}
	if m.Files == nil {
		copyM.Files = []File{}
	}
	copy(copyM.Files, m.Files)
	for i := range copyM.Files {
		if copyM.Files[i].Inputs != nil {
			copyM.Files[i].Inputs = append([]string(nil), copyM.Files[i].Inputs...)
		}
	}
	if copyM.Magic == "" {
		return fmt.Errorf("%w: missing magic", ErrCorrupt)
	}
	if copyM.Magic != Magic {
		return fmt.Errorf("%w: magic %q, want %q", ErrNotWorldDir, copyM.Magic, Magic)
	}
	if copyM.FormatVersion == 0 {
		return fmt.Errorf("%w: missing format_version", ErrCorrupt)
	}
	if copyM.FormatVersion != FormatVersion {
		return fmt.Errorf("%w: format_version %d, want %d", ErrUnsupportedVersion, copyM.FormatVersion, FormatVersion)
	}
	if err := validateEntries(copyM.Files); err != nil {
		return fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	sort.Slice(copyM.Files, func(i, j int) bool {
		return copyM.Files[i].Role < copyM.Files[j].Role
	})
	data, err := json.MarshalIndent(&copyM, "", "  ")
	if err != nil {
		return fmt.Errorf("worlddir: encode manifest: %w", err)
	}
	data = append(data, '\n')
	path := filepath.Join(dir, ManifestName)
	if _, _, err := WriteAtomic(path, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	}); err != nil {
		return fmt.Errorf("worlddir: save %s: %w", path, err)
	}
	return nil
}

// Register adds or replaces the entry for f.Role in the manifest at dir,
// filling f.SHA256 and f.Bytes from the existing artifact at <dir>/<f.Path>.
// It does not create the artifact.
func Register(dir string, f File) (File, error) {
	if f.Role == "" {
		return File{}, fmt.Errorf("%w: role is empty", ErrCorrupt)
	}
	if f.Kind != KindFile && f.Kind != KindDirectory {
		return File{}, fmt.Errorf("%w: role %q: invalid kind %q", ErrCorrupt, f.Role, f.Kind)
	}
	if f.Stage == "" {
		return File{}, fmt.Errorf("%w: role %q: stage is empty", ErrCorrupt, f.Role)
	}
	if !knownFormats[f.Format] {
		return File{}, fmt.Errorf("%w: role %q: invalid format %q", ErrCorrupt, f.Role, f.Format)
	}
	if err := validatePath(f.Path); err != nil {
		return File{}, fmt.Errorf("%w: role %q: %v", ErrCorrupt, f.Role, err)
	}
	if err := validateManifestPath(dir, f.Path); err != nil {
		return File{}, fmt.Errorf("%w: role %q: %v", ErrCorrupt, f.Role, err)
	}

	manifestPath := filepath.Join(dir, ManifestName)
	var m *Manifest
	if _, err := os.Stat(manifestPath); err == nil {
		var loadErr error
		m, loadErr = Load(dir)
		if loadErr != nil {
			return File{}, loadErr
		}
	} else if errors.Is(err, os.ErrNotExist) {
		m = New("")
	} else {
		return File{}, fmt.Errorf("worlddir: stat %s: %w", manifestPath, err)
	}

	manifestRoles := make(map[string]bool, len(m.Files))
	for _, existing := range m.Files {
		manifestRoles[existing.Role] = true
	}
	for _, in := range f.Inputs {
		if in == "" {
			return File{}, fmt.Errorf("%w: role %q: empty input role", ErrCorrupt, f.Role)
		}
		if in == f.Role {
			return File{}, fmt.Errorf("%w: role %q: input %q refers to itself", ErrCorrupt, f.Role, in)
		}
		if !manifestRoles[in] {
			return File{}, fmt.Errorf("%w: role %q: input %q is not in %s", ErrCorrupt, f.Role, in, manifestPath)
		}
	}

	fullPath := filepath.Join(dir, filepath.FromSlash(f.Path))
	info, err := os.Stat(fullPath)
	if err != nil {
		return File{}, fmt.Errorf("worlddir: register role %q: %w", f.Role, err)
	}
	switch f.Kind {
	case KindFile:
		if info.IsDir() {
			return File{}, fmt.Errorf("worlddir: register role %q: %s is a directory, want a file", f.Role, fullPath)
		}
		hash, size, err := HashFile(fullPath)
		if err != nil {
			return File{}, fmt.Errorf("worlddir: register role %q: %w", f.Role, err)
		}
		f.SHA256 = hash
		f.Bytes = size
	case KindDirectory:
		if !info.IsDir() {
			return File{}, fmt.Errorf("worlddir: register role %q: %s is not a directory", f.Role, fullPath)
		}
		f.SHA256 = ""
		f.Bytes = 0
	}
	if f.Inputs != nil {
		f.Inputs = append([]string(nil), f.Inputs...)
	}

	replaced := false
	for i := range m.Files {
		if m.Files[i].Role == f.Role {
			m.Files[i] = f
			replaced = true
			break
		}
	}
	if !replaced {
		m.Files = append(m.Files, f)
	}
	sort.Slice(m.Files, func(i, j int) bool {
		return m.Files[i].Role < m.Files[j].Role
	})
	if err := Save(dir, m); err != nil {
		return File{}, err
	}
	return f, nil
}

// validateManifestPath checks that joining dir and a manifest path stays
// inside dir.
func validateManifestPath(dir, p string) error {
	joined := filepath.Join(dir, filepath.FromSlash(p))
	rel, err := filepath.Rel(dir, joined)
	if err != nil {
		return fmt.Errorf("path %q: %v", p, err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("path %q escapes the world directory", p)
	}
	return nil
}

// Resolve loads dir's manifest and returns the joined path of role.
func Resolve(dir, role string) (string, error) {
	m, err := Load(dir)
	if err != nil {
		return "", err
	}
	return m.Path(dir, role)
}

// Select loads dir's manifest and returns the first of roles that is present,
// together with its joined path.
func Select(dir string, roles ...string) (File, string, error) {
	m, err := Load(dir)
	if err != nil {
		return File{}, "", err
	}
	for _, role := range roles {
		if f, ok := m.Find(role); ok {
			p, err := m.Path(dir, role)
			if err != nil {
				return File{}, "", err
			}
			return f, p, nil
		}
	}
	return File{}, "", fmt.Errorf("%w: tried %s", ErrMissingRole, strings.Join(roles, ", "))
}

// IsWorldDir reports whether <dir>/manifest.json is a regular file.
func IsWorldDir(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, ManifestName))
	return err == nil && info.Mode().IsRegular()
}

// HashFile streams path through SHA-256 and returns the lowercase hex digest
// and the file size in bytes.
func HashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, fmt.Errorf("worlddir: hash %s: %w", path, err)
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, fmt.Errorf("worlddir: hash %s: %w", path, err)
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

// countingWriter counts the bytes written through it.
type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// WriteAtomic creates parent directories, writes to a temporary file beside
// path with permission 0644, removes the temporary file on error, renames it
// to path on success, and returns the written file's SHA-256 hex digest and
// byte count.
func WriteAtomic(path string, write func(io.Writer) error) (string, int64, error) {
	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", 0, fmt.Errorf("worlddir: create directory %s: %w", parent, err)
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return "", 0, fmt.Errorf("worlddir: create temporary file %s: %w", tmp, err)
	}
	if err := f.Chmod(0o644); err != nil {
		f.Close()
		os.Remove(tmp)
		return "", 0, fmt.Errorf("worlddir: chmod temporary file %s: %w", tmp, err)
	}
	h := sha256.New()
	cw := &countingWriter{w: io.MultiWriter(f, h)}
	if err := write(cw); err != nil {
		f.Close()
		os.Remove(tmp)
		return "", 0, fmt.Errorf("worlddir: write %s: %w", tmp, err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return "", 0, fmt.Errorf("worlddir: close %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return "", 0, fmt.Errorf("worlddir: rename %s to %s: %w", tmp, path, err)
	}
	return hex.EncodeToString(h.Sum(nil)), cw.n, nil
}

// Find returns the entry with the given role.
func (m *Manifest) Find(role string) (File, bool) {
	if m == nil {
		return File{}, false
	}
	for _, f := range m.Files {
		if f.Role == role {
			return f, true
		}
	}
	return File{}, false
}

// Path returns the joined path of the entry with the given role.
func (m *Manifest) Path(dir, role string) (string, error) {
	f, ok := m.Find(role)
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrMissingRole, role)
	}
	return filepath.Join(dir, filepath.FromSlash(f.Path)), nil
}

// Verify checks every entry in the manifest against the files under dir.
// Files must exist with the recorded size and SHA-256; directories must be
// directories. All mismatches wrap ErrCorrupt.
func (m *Manifest) Verify(dir string) error {
	if m == nil {
		return fmt.Errorf("%w: nil manifest", ErrCorrupt)
	}
	for _, f := range m.Files {
		fullPath := filepath.Join(dir, filepath.FromSlash(f.Path))
		info, err := os.Stat(fullPath)
		if err != nil {
			return fmt.Errorf("%w: role %q: %s: %v", ErrCorrupt, f.Role, fullPath, err)
		}
		switch f.Kind {
		case KindFile:
			if info.IsDir() {
				return fmt.Errorf("%w: role %q: %s is a directory, want a file", ErrCorrupt, f.Role, fullPath)
			}
			if info.Size() != f.Bytes {
				return fmt.Errorf("%w: role %q: %s: size %d, want %d", ErrCorrupt, f.Role, fullPath, info.Size(), f.Bytes)
			}
			hash, size, err := HashFile(fullPath)
			if err != nil {
				return fmt.Errorf("%w: role %q: %v", ErrCorrupt, f.Role, err)
			}
			if size != f.Bytes {
				return fmt.Errorf("%w: role %q: %s: size %d, want %d", ErrCorrupt, f.Role, fullPath, size, f.Bytes)
			}
			if hash != f.SHA256 {
				return fmt.Errorf("%w: role %q: %s: sha256 %s, want %s", ErrCorrupt, f.Role, fullPath, hash, f.SHA256)
			}
		case KindDirectory:
			if !info.IsDir() {
				return fmt.Errorf("%w: role %q: %s is not a directory", ErrCorrupt, f.Role, fullPath)
			}
		default:
			return fmt.Errorf("%w: role %q: invalid kind %q", ErrCorrupt, f.Role, f.Kind)
		}
	}
	return nil
}
