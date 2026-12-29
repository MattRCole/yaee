// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/internal/stats"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// yaeeRun runs the command and returns its exit status and output.
func yaeeRun(t *testing.T, args ...string) (status int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	status = run(t.Context(), args, &out, &errOut)
	return status, out.String(), errOut.String()
}

// mustRun runs a command that must succeed silently.
func mustRun(t *testing.T, args ...string) {
	t.Helper()
	if status, stdout, stderr := yaeeRun(t, args...); status != 0 || stdout != "" || stderr != "" {
		t.Fatalf("yaee %s: status %d, stdout %q, stderr %q", strings.Join(args, " "), status, stdout, stderr)
	}
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestGenerateThenRender(t *testing.T) {
	dir := t.TempDir()
	world, image := filepath.Join(dir, "world.yaee"), filepath.Join(dir, "world.png")

	mustRun(t, "generate", "-seed", "7", "-spacing", "400", "-out", world)
	w, err := yaee.Read(bytes.NewReader(readFile(t, world)))
	if err != nil {
		t.Fatalf("the datafile does not read back: %v", err)
	}
	want := yaee.DefaultConfig()
	want.Seed, want.SampleSpacing = 7, 400
	if w.Config != want {
		t.Fatalf("the datafile records Config %+v, want %+v", w.Config, want)
	}

	// render needs nothing but the datafile.
	mustRun(t, "render", "--in="+world, "--out="+image, "--width=200")
	cfg, err := png.DecodeConfig(bytes.NewReader(readFile(t, image)))
	if err != nil || cfg.Width != 200 || cfg.Height != 100 {
		t.Fatalf("the image is %dx%d (%v), want 200x100", cfg.Width, cfg.Height, err)
	}

	// The same inputs give the same bytes.
	world2, image2 := filepath.Join(dir, "world2.yaee"), filepath.Join(dir, "world2.png")
	mustRun(t, "generate", "-seed", "7", "-spacing", "400", "-out", world2)
	mustRun(t, "render", "-in", world2, "-out", image2, "-width", "200")
	if !bytes.Equal(readFile(t, world), readFile(t, world2)) {
		t.Error("two runs of generate wrote different datafiles")
	}
	if !bytes.Equal(readFile(t, image), readFile(t, image2)) {
		t.Error("two runs of render wrote different images")
	}

	// Every kind of image, each different from the others.
	seen := map[string]string{}
	for name := range kinds {
		mustRun(t, "render", "-in", world, "-out", image, "-kind", name, "-width", "200")
		data := string(readFile(t, image))
		if cfg, err := png.DecodeConfig(strings.NewReader(data)); err != nil || cfg.Width != 200 || cfg.Height != 100 {
			t.Fatalf("the %s image is %dx%d (%v), want 200x100", name, cfg.Width, cfg.Height, err)
		}
		if other, dup := seen[data]; dup {
			t.Errorf("-kind %s and -kind %s wrote the same image", name, other)
		}
		seen[data] = name
	}
	mustRun(t, "render", "-in", world, "-out", image2, "-kind", "elevation", "-width", "200")
	mustRun(t, "render", "-in", world, "-out", image, "-width", "200")
	if !bytes.Equal(readFile(t, image), readFile(t, image2)) {
		t.Error("the default kind is not elevation")
	}

	// The plate flags reach the Config.
	mustRun(t, "generate", "-spacing", "800", "-plates", "5", "-plate-warp-amplitude", "0", "-plate-warp-feature-size", "900", "-out", world2)
	w2, err := yaee.Read(bytes.NewReader(readFile(t, world2)))
	if err != nil {
		t.Fatal(err)
	}
	want = yaee.DefaultConfig()
	want.SampleSpacing, want.Plates, want.PlateWarpAmplitude, want.PlateWarpFeatureSize = 800, 5, 0, 900
	if w2.Config != want {
		t.Fatalf("the datafile records Config %+v, want %+v", w2.Config, want)
	}

	// The crust flags reach the Config.
	mustRun(t, "generate", "-spacing", "800", "-land-coverage", "0.6", "-ridge-elevation", "-0.5", "-abyssal-elevation", "-4",
		"-trench-elevation", "-8", "-max-continental-elevation", "9", "-max-plate-speed", "60", "-oceanic-dampening", "0.02",
		"-subduction-distance", "900", "-subduction-uplift", "0.3", "-continental-erosion", "0.01", "-sediment-accretion", "0.5",
		"-collision-penetration", "150", "-collision-distance", "2000", "-collision-coefficient", "5e-6", "-rifting-rate", "0.01",
		"-elevation-noise-amplitude", "0.25", "-elevation-noise-feature-size", "1500",
		"-rock-noise-amplitude", "100", "-rock-noise-feature-size", "700", "-rock-reach", "250",
		"-rock-orogeny-max-age", "80", "-rock-arc-uplift", "0.05", "-out", world2)
	w2, err = yaee.Read(bytes.NewReader(readFile(t, world2)))
	if err != nil {
		t.Fatal(err)
	}
	want = yaee.DefaultConfig()
	want.SampleSpacing, want.LandCoverage = 800, 0.6
	want.RidgeElevation, want.AbyssalElevation, want.TrenchElevation, want.MaxContinentalElevation = -0.5, -4, -8, 9
	want.MaxPlateSpeed, want.OceanicDampening = 60, 0.02
	want.SubductionDistance, want.SubductionUplift, want.ContinentalErosion, want.SedimentAccretion = 900, 0.3, 0.01, 0.5
	want.CollisionPenetration, want.CollisionDistance, want.CollisionCoefficient = 150, 2000, 5e-6
	want.RiftingRate = 0.01
	want.ElevationNoiseAmplitude, want.ElevationNoiseFeatureSize = 0.25, 1500
	want.RockNoiseAmplitude, want.RockNoiseFeatureSize, want.RockReach = 100, 700, 250
	want.RockOrogenyMaxAge, want.RockArcUplift = 80, 0.05
	if w2.Config != want {
		t.Fatalf("the datafile records Config %+v, want %+v", w2.Config, want)
	}

	// The default width.
	mustRun(t, "render", "-in", world, "-out", image)
	if cfg, err := png.DecodeConfig(bytes.NewReader(readFile(t, image))); err != nil || cfg.Width != 2048 || cfg.Height != 1024 {
		t.Fatalf("the default image is %dx%d (%v), want 2048x1024", cfg.Width, cfg.Height, err)
	}
}

func TestGenerateCheckpointFiles(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "world.yaee")
	checkpointPath := filepath.Join(dir, "world-10M.yaee")
	mustRun(t, "generate", "-seed", "31", "-spacing", "1000", "-duration", "20",
		"-checkpoint", "10M", "-out", out)

	checkpoint, err := yaee.Read(bytes.NewReader(readFile(t, checkpointPath)))
	if err != nil {
		t.Fatalf("checkpoint datafile does not read back: %v", err)
	}
	if checkpoint.Config.Duration != 10 {
		t.Fatalf("checkpoint Config.Duration is %g, want 10", checkpoint.Config.Duration)
	}
	final, err := yaee.Read(bytes.NewReader(readFile(t, out)))
	if err != nil {
		t.Fatalf("final datafile does not read back: %v", err)
	}
	if final.Config.Duration != 20 {
		t.Fatalf("final Config.Duration is %g, want 20", final.Config.Duration)
	}

	cfg := yaee.DefaultConfig()
	cfg.Seed, cfg.SampleSpacing, cfg.Duration = 31, 1000, 10
	standalone, err := yaee.Generate(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	var want bytes.Buffer
	if err := yaee.Write(&want, standalone); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, checkpointPath), want.Bytes()) {
		t.Fatal("checkpoint file differs from standalone generation at 10 My")
	}

	cfg.Duration = 20
	ordinary, err := yaee.Generate(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	want.Reset()
	if err := yaee.Write(&want, ordinary); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(readFile(t, out), want.Bytes()) {
		t.Fatal("checkpoint request changed final datafile bytes")
	}
}

func TestGenerateCheckpointNamesAndRejections(t *testing.T) {
	if got, want := checkpointOutputPath("/tmp/a.b/world.yaee", 10), "/tmp/a.b/world-10M.yaee"; got != want {
		t.Fatalf("checkpoint path %q, want %q", got, want)
	}
	if got, want := checkpointOutputPath("world", 2.5), "world-2.5M"; got != want {
		t.Fatalf("checkpoint path %q, want %q", got, want)
	}
	if got, want := checkpointOutputPath(".world", 2), ".world-2M"; got != want {
		t.Fatalf("checkpoint path %q, want %q", got, want)
	}

	dir := t.TempDir()
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"duplicate", []string{"-duration", "20", "-checkpoint", "10M", "-checkpoint", "10", "-out", filepath.Join(dir, "duplicate.yaee")}, "duplicate checkpoint"},
		{"off grid", []string{"-duration", "20", "-checkpoint", "9M", "-out", filepath.Join(dir, "off-grid.yaee")}, "not on a TimeStep boundary"},
		{"after duration", []string{"-duration", "10", "-checkpoint", "12M", "-out", filepath.Join(dir, "late.yaee")}, "exceeds Duration"},
		{"without out", []string{"-checkpoint", "10M", "-write-config", filepath.Join(dir, "config.json")}, "-checkpoint requires -out"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{"generate", "-spacing", "1000"}, tt.args...)
			status, stdout, stderr := yaeeRun(t, args...)
			if status == 0 || stdout != "" || !strings.Contains(stderr, tt.want) {
				t.Fatalf("status %d, stdout %q, stderr %q; want error containing %q", status, stdout, stderr, tt.want)
			}
		})
	}
}

func TestVerboseGoesToStderr(t *testing.T) {
	dir := t.TempDir()
	world := filepath.Join(dir, "w.yaee")
	status, stdout, stderr := yaeeRun(t, "generate", "-spacing", "1000", "-out", world, "-v")
	if status != 0 || stdout != "" || !strings.Contains(stderr, "589 samples, 1174 triangles") {
		t.Fatalf("status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	status, stdout, stderr = yaeeRun(t, "render", "-in", world, "-out", filepath.Join(dir, "w.png"), "-width", "64", "-v")
	if status != 0 || stdout != "" || !strings.Contains(stderr, "64x32 pixels") {
		t.Fatalf("status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
}

func TestConfigFileAndWriteConfig(t *testing.T) {
	dir := t.TempDir()
	in, out := filepath.Join(dir, "in.json"), filepath.Join(dir, "out.json")

	// The effective Config, with no file and no world generated.
	status, stdout, stderr := yaeeRun(t, "generate", "-write-config", "-")
	if status != 0 || stderr != "" {
		t.Fatalf("status %d, stderr %q", status, stderr)
	}
	var cfg yaee.Config
	if err := json.Unmarshal([]byte(stdout), &cfg); err != nil || cfg != yaee.DefaultConfig() {
		t.Fatalf("-write-config - printed %q (%v), want the default Config", stdout, err)
	}

	// File members override defaults; flags override the file.
	if err := os.WriteFile(in, []byte(`{"seed": 18446744073709551615, "sample_spacing_km": 800, "duration_my": 10}`), 0o644); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "generate", "-config", in, "-duration", "0", "-write-config", out)
	if err := json.Unmarshal(readFile(t, out), &cfg); err != nil {
		t.Fatal(err)
	}
	want := yaee.DefaultConfig()
	want.Seed, want.SampleSpacing, want.Duration = 18446744073709551615, 800, 0
	if cfg != want {
		t.Fatalf("effective Config %+v, want %+v", cfg, want)
	}

	// A written Config can be loaded again, and gives the same world as
	// the flags do.
	a, b := filepath.Join(dir, "a.yaee"), filepath.Join(dir, "b.yaee")
	mustRun(t, "generate", "-config", out, "-out", a)
	mustRun(t, "generate", "-seed", "18446744073709551615", "-spacing", "800", "-duration", "0", "-out", b)
	if !bytes.Equal(readFile(t, a), readFile(t, b)) {
		t.Fatal("the Config file and the equivalent flags gave different datafiles")
	}
}

// stats prints one JSON object, the same for the same datafile, that
// agrees with the datafile, and its help describes every member.
func TestStats(t *testing.T) {
	dir := t.TempDir()
	world := filepath.Join(dir, "world.yaee")
	mustRun(t, "generate", "-seed", "3", "-spacing", "500", "-duration", "20", "-out", world)

	status, stdout, stderr := yaeeRun(t, "stats", "-in", world)
	if status != 0 || stderr != "" {
		t.Fatalf("status %d, stderr %q", status, stderr)
	}
	if _, again, _ := yaeeRun(t, "stats", "--in="+world); again != stdout {
		t.Error("two runs of stats printed different text")
	}
	if !strings.HasPrefix(stdout, "{\n  \"library_version\": ") || !strings.HasSuffix(stdout, "\n}\n") {
		t.Errorf("the output is not one indented object ended by a newline: %q", stdout)
	}
	var got stats.Stats
	dec := json.NewDecoder(strings.NewReader(stdout))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("the output is not the JSON of a Stats: %v", err)
	}

	w, err := yaee.Read(bytes.NewReader(readFile(t, world)))
	if err != nil {
		t.Fatal(err)
	}
	if got.LibraryVersion != yaee.Version().String() || got.Samples != w.NumSamples() || got.Triangles != w.NumTriangles() || got.Radius != 6370 {
		t.Errorf("stats reports version %q, %d samples, %d triangles, radius %g", got.LibraryVersion, got.Samples, got.Triangles, got.Radius)
	}
	if got.ContinentalFraction < 0.2 || got.ContinentalFraction > 0.4 || got.Plates.Count < 20 || got.Elevation.Min >= 0 || got.Elevation.Max <= 0 {
		t.Errorf("stats does not describe the default world: %+v", got)
	}

	_, help, _ := yaeeRun(t, "help", "stats")
	for _, k := range stats.Keys() {
		if !strings.Contains(help, "\n  "+k.Path+"\n      Unit: "+k.Unit+"\n") {
			t.Errorf("the help of stats does not give %q with its unit %q", k.Path, k.Unit)
		}
	}
}

func TestVersion(t *testing.T) {
	status, stdout, stderr := yaeeRun(t, "version")
	if status != 0 || stdout != yaee.Version().String()+"\n" || stderr != "" {
		t.Fatalf("status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
}

// Every failure exits non-zero, prints nothing on standard output, and
// names the problem on standard error.
func TestFailures(t *testing.T) {
	dir := t.TempDir()
	world := filepath.Join(dir, "world.yaee")
	mustRun(t, "generate", "-spacing", "1000", "-out", world)
	missing := filepath.Join(dir, "no-such-dir", "file")
	notDatafile := filepath.Join(dir, "text.yaee")
	truncated := filepath.Join(dir, "short.yaee")
	badJSON := filepath.Join(dir, "bad.json")
	unknownMember := filepath.Join(dir, "unknown.json")
	twoObjects := filepath.Join(dir, "two.json")
	for path, content := range map[string]string{
		notDatafile:   "this is not a datafile",
		truncated:     string(readFile(t, world)[:300]),
		badJSON:       `{"seed": `,
		unknownMember: `{"seed": 1, "moons": 2}`,
		twoObjects:    `{"seed": 1} {"seed": 2}`,
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name   string
		args   []string
		status int
		stderr []string // each must appear
	}{
		{"no command", nil, 2, []string{"no command given", "Usage:"}},
		{"unknown command", []string{"frobnicate"}, 2, []string{`unknown command "frobnicate"`}},
		{"help for unknown command", []string{"help", "frobnicate"}, 2, []string{`unknown command "frobnicate"`}},
		{"unknown flag", []string{"generate", "-moons", "2"}, 2, []string{"flag provided but not defined: -moons"}},
		{"unknown kind", []string{"render", "-in", world, "-out", filepath.Join(dir, "x.png"), "-kind", "rivers"}, 2,
			[]string{`unknown -kind "rivers"`, "age, crust, elevation, orogeny, plates"}},
		{"malformed flag value", []string{"generate", "-radius", "big", "-out", world}, 2, []string{`invalid value "big" for flag -radius`}},
		{"negative seed", []string{"generate", "-seed", "-1", "-out", world}, 2, []string{"for flag -seed"}},
		{"unexpected argument", []string{"generate", "-out", world, "extra"}, 2, []string{`unexpected argument "extra"`}},
		{"generate without outputs", []string{"generate"}, 2, []string{"at least one of -out, -world, and -write-config is required"}},
		{"render without -in", []string{"render", "-out", filepath.Join(dir, "x.png")}, 2, []string{"-in and -out are both required"}},
		{"render without -out", []string{"render", "-in", world}, 2, []string{"-in and -out are both required"}},
		{"stats without -in", []string{"stats"}, 2, []string{"-in is required"}},
		{"stats of a missing file", []string{"stats", "-in", missing}, 1, []string{missing}},
		{"stats of a file that is not a datafile", []string{"stats", "-in", notDatafile}, 1, []string{notDatafile, "not a datafile"}},
		{"version with argument", []string{"version", "now"}, 2, []string{`unexpected argument "now"`}},

		{"invalid Config", []string{"generate", "-radius", "-5", "-time-step", "0", "-out", filepath.Join(dir, "bad.yaee")}, 1,
			[]string{"invalid config: Radius:", "invalid config: TimeStep:"}},
		{"bad land coverage", []string{"generate", "-land-coverage", "1.5", "-out", filepath.Join(dir, "bad.yaee")}, 1, []string{"invalid config: LandCoverage:"}},
		{"too many plates", []string{"generate", "-spacing", "5000", "-plates", "30", "-out", filepath.Join(dir, "bad.yaee")}, 1, []string{"invalid config: Plates:"}},
		{"too many samples", []string{"generate", "-spacing", "1", "-out", filepath.Join(dir, "bad.yaee")}, 1, []string{"invalid config: SampleSpacing:"}},
		{"unreadable Config", []string{"generate", "-config", missing, "-out", world}, 1, []string{missing}},
		{"malformed Config", []string{"generate", "-config", badJSON, "-out", world}, 1, []string{badJSON}},
		{"unknown Config member", []string{"generate", "-config", unknownMember, "-out", world}, 1, []string{unknownMember, `unknown field "moons"`}},
		{"data after Config", []string{"generate", "-config", twoObjects, "-out", world}, 1, []string{twoObjects, "unexpected data"}},
		{"unwritable datafile", []string{"generate", "-spacing", "1000", "-out", missing}, 1, []string{missing}},
		{"unwritable Config", []string{"generate", "-write-config", missing}, 1, []string{missing}},
		{"unreadable datafile", []string{"render", "-in", missing, "-out", filepath.Join(dir, "x.png")}, 1, []string{missing}},
		{"not a datafile", []string{"render", "-in", notDatafile, "-out", filepath.Join(dir, "x.png")}, 1, []string{notDatafile, "not a datafile"}},
		{"truncated datafile", []string{"render", "-in", truncated, "-out", filepath.Join(dir, "x.png")}, 1, []string{truncated, "truncated datafile"}},
		{"unwritable image", []string{"render", "-in", world, "-out", missing, "-width", "64"}, 1, []string{missing}},
		{"odd width", []string{"render", "-in", world, "-out", filepath.Join(dir, "x.png"), "-width", "65"}, 1, []string{"invalid image width", "65"}},
	}
	for _, tt := range tests {
		status, stdout, stderr := yaeeRun(t, tt.args...)
		if status != tt.status {
			t.Errorf("%s: status %d, want %d (stderr %q)", tt.name, status, tt.status, stderr)
		}
		if stdout != "" {
			t.Errorf("%s: wrote %q to standard output", tt.name, stdout)
		}
		for _, want := range tt.stderr {
			if !strings.Contains(stderr, want) {
				t.Errorf("%s: standard error %q does not contain %q", tt.name, stderr, want)
			}
		}
	}

	// A failed command leaves no file behind.
	for _, name := range []string{"bad.yaee", "x.png"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("a failed command left %s behind", name)
		}
	}
}

func TestInterrupted(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out, errOut bytes.Buffer
	path := filepath.Join(t.TempDir(), "w.yaee")
	if status := run(ctx, []string{"generate", "-spacing", "1000", "-out", path}, &out, &errOut); status != 1 {
		t.Fatalf("status %d, want 1 (stderr %q)", status, errOut.String())
	}
	if !strings.Contains(errOut.String(), "context canceled") {
		t.Fatalf("standard error %q does not report the cancellation", errOut.String())
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("an interrupted generate wrote a datafile")
	}
}

// The top-level help names every command and exit status, and each
// command's help lists every one of its flags with its default.
func TestHelp(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"-h"}, {"-help"}, {"--help"}, {"help", "help"}} {
		status, stdout, stderr := yaeeRun(t, args...)
		if status != 0 || stderr != "" || stdout != mainHelp {
			t.Errorf("yaee %v: status %d, stderr %q, or the wrong text", args, status, stderr)
		}
	}
	for _, c := range commands() {
		if !strings.Contains(mainHelp, "\n  "+c.name+" ") {
			t.Errorf("the top-level help does not list %q", c.name)
		}
	}
	for _, want := range []string{"Exit status:", "\n  0  ", "\n  1  ", "\n  2  "} {
		if !strings.Contains(mainHelp, want) {
			t.Errorf("the top-level help lacks %q", want)
		}
	}

	for _, c := range commands() {
		status, viaHelp, stderr := yaeeRun(t, "help", c.name)
		if status != 0 || stderr != "" {
			t.Fatalf("yaee help %s: status %d, stderr %q", c.name, status, stderr)
		}
		for _, flagForm := range []string{"-h", "-help", "--help"} {
			status, stdout, stderr := yaeeRun(t, c.name, flagForm)
			if status != 0 || stderr != "" || stdout != viaHelp {
				t.Errorf("yaee %s %s: status %d, stderr %q, or text unlike yaee help %s", c.name, flagForm, status, stderr, c.name)
			}
		}
		c.flags.VisitAll(func(f *flag.Flag) {
			def := f.DefValue
			if def == "" {
				def = "none"
			}
			i := strings.Index(viaHelp, "\n  -"+f.Name+" ")
			if i < 0 {
				t.Errorf("the help of %s does not list -%s", c.name, f.Name)
				return
			}
			entry, _, _ := strings.Cut(viaHelp[i+1:], "\n  -")
			if !strings.Contains(entry+"\n", "Default: "+def+"\n") {
				t.Errorf("the help of %s does not give the default of -%s as %s", c.name, f.Name, def)
			}
		})
	}

	// The defaults shown for generate are the default Config.
	_, help, _ := yaeeRun(t, "help", "generate")
	data, _ := json.MarshalIndent(yaee.DefaultConfig(), "  ", "  ")
	if !strings.Contains(help, "\n  "+string(data)+"\n") {
		t.Errorf("the help of generate does not show the default Config %s", data)
	}
}

// generate -world writes base/world.yaee and registers it in manifest.json,
// and render, stats, and diff read the base role from the world directory.
func TestWorldDirectory(t *testing.T) {
	dir := t.TempDir()
	worldDir := filepath.Join(dir, "world")
	mustRun(t, "generate", "-seed", "7", "-spacing", "400", "-world", worldDir)

	manifestPath := filepath.Join(worldDir, worlddir.ManifestName)
	basePath := filepath.Join(worldDir, "base", "world.yaee")
	if _, err := os.Stat(manifestPath); err != nil {
		t.Fatalf("generate -world did not write %s: %v", manifestPath, err)
	}
	if _, err := os.Stat(basePath); err != nil {
		t.Fatalf("generate -world did not write %s: %v", basePath, err)
	}

	m, err := worlddir.Load(worldDir)
	if err != nil {
		t.Fatalf("worlddir.Load: %v", err)
	}
	if m.Magic != worlddir.Magic || m.FormatVersion != worlddir.FormatVersion {
		t.Fatalf("manifest is magic %q version %d, want %q version %d", m.Magic, m.FormatVersion, worlddir.Magic, worlddir.FormatVersion)
	}
	entry, ok := m.Find(worlddir.RoleBase)
	if !ok {
		t.Fatalf("manifest has no %q role: %+v", worlddir.RoleBase, m.Files)
	}
	if entry.Kind != worlddir.KindFile || entry.Stage != "yaee" || entry.Format != worlddir.FormatYAEEDATA ||
		entry.Path != "base/world.yaee" || entry.Command != "yaee generate" || entry.Version != yaee.Version().String() {
		t.Errorf("base entry is %+v", entry)
	}
	hash, size, err := worlddir.HashFile(basePath)
	if err != nil {
		t.Fatal(err)
	}
	if entry.SHA256 != hash || entry.Bytes != size {
		t.Errorf("base entry records sha256 %s, %d bytes; file is %s, %d bytes", entry.SHA256, entry.Bytes, hash, size)
	}
	w, err := yaee.Read(bytes.NewReader(readFile(t, basePath)))
	if err != nil {
		t.Fatalf("the base datafile does not read back: %v", err)
	}
	want := yaee.DefaultConfig()
	want.Seed, want.SampleSpacing = 7, 400
	if w.Config != want {
		t.Fatalf("the base datafile records Config %+v, want %+v", w.Config, want)
	}

	// render reads the base role of the world directory.
	image := filepath.Join(dir, "world.png")
	mustRun(t, "render", "-in", worldDir, "-out", image, "-width", "200")
	cfg, err := png.DecodeConfig(bytes.NewReader(readFile(t, image)))
	if err != nil || cfg.Width != 200 || cfg.Height != 100 {
		t.Fatalf("the image is %dx%d (%v), want 200x100", cfg.Width, cfg.Height, err)
	}

	// stats prints the same JSON for the world directory as for its base file.
	status, stdout, stderr := yaeeRun(t, "stats", "-in", worldDir)
	if status != 0 || stderr != "" {
		t.Fatalf("stats -in worlddir: status %d, stderr %q", status, stderr)
	}
	var got stats.Stats
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stats did not print the JSON of a Stats: %v", err)
	}
	if got.Samples != w.NumSamples() || got.Triangles != w.NumTriangles() {
		t.Errorf("stats reports %d samples, %d triangles; want %d, %d", got.Samples, got.Triangles, w.NumSamples(), w.NumTriangles())
	}
	status, direct, stderr := yaeeRun(t, "stats", "-in", basePath)
	if status != 0 || stderr != "" || direct != stdout {
		t.Errorf("stats of the world directory differs from stats of its base file: status %d, stderr %q", status, stderr)
	}

	// diff accepts the world directory for both -in and -against.
	diffOut := filepath.Join(dir, "diffs")
	status, stdout, stderr = yaeeRun(t, "diff", "-in", worldDir, "-against", worldDir, "-attribute", "elevation", "-out", diffOut)
	if status != 0 || stdout != "" {
		t.Fatalf("diff -in worlddir -against worlddir: status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	if !strings.Contains(stderr, "min 0 km, max 0 km") {
		t.Errorf("diff of the world directory against itself reported %q", stderr)
	}
	if _, err := os.Stat(filepath.Join(diffOut, "world-minus-world-elevation.png")); err != nil {
		t.Errorf("diff did not write the expected image: %v", err)
	}

	// -v reports the base world path, counts, bytes, and timings.
	verboseDir := filepath.Join(dir, "verbose")
	status, stdout, stderr = yaeeRun(t, "generate", "-spacing", "1000", "-duration", "0", "-world", verboseDir, "-v")
	if status != 0 || stdout != "" {
		t.Fatalf("generate -world -v: status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	for _, wantText := range []string{filepath.Join(verboseDir, "base", "world.yaee"), "samples", "triangles", "bytes", "generated in", "written in"} {
		if !strings.Contains(stderr, wantText) {
			t.Errorf("generate -world -v stderr %q does not contain %q", stderr, wantText)
		}
	}

	// Each command's help says that -in accepts a world directory.
	for _, name := range []string{"render", "diff", "stats"} {
		_, help, _ := yaeeRun(t, "help", name)
		if !strings.Contains(help, "world directory") || !strings.Contains(help, "base role") {
			t.Errorf("the help of %s does not say that -in accepts a world directory and reads its base role", name)
		}
	}
}

func TestWorldDirectoryErrors(t *testing.T) {
	dir := t.TempDir()
	worldDir := filepath.Join(dir, "world")
	validDir := filepath.Join(dir, "valid")
	emptyDir := filepath.Join(dir, "empty")
	noBaseDir := filepath.Join(dir, "no-base")
	if err := os.MkdirAll(emptyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := worlddir.Save(noBaseDir, worlddir.New("no-base")); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "generate", "-spacing", "1000", "-duration", "0", "-world", validDir)

	tests := []struct {
		name   string
		args   []string
		status int
		stderr []string
	}{
		{"out and world", []string{"generate", "-spacing", "1000", "-world", worldDir, "-out", filepath.Join(dir, "world.yaee")}, 2,
			[]string{"-out and -world are mutually exclusive"}},
		{"checkpoint with world", []string{"generate", "-spacing", "1000", "-duration", "20", "-world", worldDir, "-checkpoint", "10M"}, 2,
			[]string{"-checkpoint requires -out"}},
		{"stats of a directory without a manifest", []string{"stats", "-in", emptyDir}, 1,
			[]string{emptyDir, worlddir.ErrNotWorldDir.Error()}},
		{"render of a directory without a manifest", []string{"render", "-in", emptyDir, "-out", filepath.Join(dir, "x.png"), "-width", "64"}, 1,
			[]string{emptyDir, worlddir.ErrNotWorldDir.Error()}},
		{"diff of a directory without a manifest", []string{"diff", "-in", emptyDir, "-against", emptyDir, "-attribute", "elevation", "-out", filepath.Join(dir, "diffs")}, 1,
			[]string{emptyDir, worlddir.ErrNotWorldDir.Error()}},
		{"stats of a directory without base", []string{"stats", "-in", noBaseDir}, 1,
			[]string{noBaseDir, worlddir.ErrMissingRole.Error(), worlddir.RoleBase}},
		{"diff against a directory without a manifest", []string{"diff", "-in", validDir, "-against", emptyDir, "-attribute", "elevation", "-out", filepath.Join(dir, "diffs")}, 1,
			[]string{emptyDir, worlddir.ErrNotWorldDir.Error()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, stdout, stderr := yaeeRun(t, tt.args...)
			if status != tt.status || stdout != "" {
				t.Fatalf("status %d, stdout %q, stderr %q; want status %d and no stdout", status, stdout, stderr, tt.status)
			}
			for _, want := range tt.stderr {
				if !strings.Contains(stderr, want) {
					t.Errorf("standard error %q does not contain %q", stderr, want)
				}
			}
		})
	}
	if _, err := os.Stat(worldDir); err == nil {
		t.Error("a failed generate -world created the world directory")
	}
}

// yaee world prints the manifest JSON, verifies files only with -verify,
// and reports missing manifests and unmatching checksums as errors.
func TestWorldCommand(t *testing.T) {
	dir := t.TempDir()
	worldDir := filepath.Join(dir, "world")
	mustRun(t, "generate", "-seed", "7", "-spacing", "400", "-duration", "0", "-world", worldDir)

	manifestPath := filepath.Join(worldDir, worlddir.ManifestName)
	loaded, err := worlddir.Load(worldDir)
	if err != nil {
		t.Fatalf("worlddir.Load: %v", err)
	}

	status, stdout, stderr := yaeeRun(t, "world", "-dir", worldDir)
	if status != 0 || stderr != "" {
		t.Fatalf("yaee world -dir: status %d, stderr %q", status, stderr)
	}
	if !strings.HasPrefix(stdout, "{\n  \"magic\": ") || !strings.HasSuffix(stdout, "\n}\n") {
		t.Errorf("the output is not one indented object ended by a newline: %q", stdout)
	}
	var got worlddir.Manifest
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout does not parse as a worlddir.Manifest: %v", err)
	}
	if _, ok := got.Find(worlddir.RoleBase); !ok {
		t.Fatalf("printed manifest has no %q role: %+v", worlddir.RoleBase, got.Files)
	}
	var fromFile worlddir.Manifest
	if err := json.Unmarshal(readFile(t, manifestPath), &fromFile); err != nil {
		t.Fatalf("the manifest file does not parse: %v", err)
	}
	if !reflect.DeepEqual(got, fromFile) || !reflect.DeepEqual(got, *loaded) {
		t.Errorf("printed manifest %+v does not match the manifest file %+v", got, fromFile)
	}

	status, verified, stderr := yaeeRun(t, "world", "-dir", worldDir, "-verify")
	if status != 0 || stderr != "" || verified != stdout {
		t.Fatalf("yaee world -dir -verify: status %d, stderr %q, or output unlike the unverified run", status, stderr)
	}

	// Corrupt one byte of the base datafile. Without -verify the manifest is
	// still printed; with -verify the command fails and prints no manifest.
	basePath := filepath.Join(worldDir, "base", "world.yaee")
	data := readFile(t, basePath)
	data[len(data)-1] ^= 0xff
	if err := os.WriteFile(basePath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	status, stdout, stderr = yaeeRun(t, "world", "-dir", worldDir)
	if status != 0 || stderr != "" {
		t.Fatalf("yaee world -dir on a corrupt world: status %d, stderr %q", status, stderr)
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("stdout after corruption does not parse: %v", err)
	}

	status, stdout, stderr = yaeeRun(t, "world", "-dir", worldDir, "-verify")
	if status != 1 || stdout != "" {
		t.Fatalf("yaee world -dir -verify on a corrupt world: status %d, stdout %q", status, stdout)
	}
	if !strings.Contains(stderr, `role "base"`) || !strings.Contains(stderr, "sha256") {
		t.Errorf("standard error %q does not report the base role's checksum mismatch", stderr)
	}

	// Missing -dir is a usage error; a directory without a manifest fails.
	status, stdout, stderr = yaeeRun(t, "world")
	if status != 2 || stdout != "" || !strings.Contains(stderr, "-dir is required") {
		t.Fatalf("yaee world without -dir: status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
	emptyDir := filepath.Join(dir, "empty")
	if err := os.MkdirAll(emptyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	status, stdout, stderr = yaeeRun(t, "world", "-dir", emptyDir)
	if status != 1 || stdout != "" || !strings.Contains(stderr, emptyDir) || !strings.Contains(stderr, worlddir.ErrNotWorldDir.Error()) {
		t.Fatalf("yaee world -dir empty: status %d, stdout %q, stderr %q", status, stdout, stderr)
	}

	// A malformed manifest also fails.
	badDir := filepath.Join(dir, "bad")
	if err := os.MkdirAll(badDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badDir, worlddir.ManifestName), []byte(`{"magic": `), 0o644); err != nil {
		t.Fatal(err)
	}
	status, stdout, stderr = yaeeRun(t, "world", "-dir", badDir)
	if status != 1 || stdout != "" || !strings.Contains(stderr, worlddir.ErrCorrupt.Error()) {
		t.Fatalf("yaee world -dir malformed: status %d, stdout %q, stderr %q", status, stdout, stderr)
	}
}

// -cpuprofile and -memprofile write profiles and do not change the
// datafile.
func TestGenerateProfiles(t *testing.T) {
	dir := t.TempDir()
	plain, profiled := filepath.Join(dir, "plain.yaee"), filepath.Join(dir, "profiled.yaee")
	cpu, mem := filepath.Join(dir, "cpu.prof"), filepath.Join(dir, "mem.prof")
	mustRun(t, "generate", "-spacing", "800", "-out", plain)
	mustRun(t, "generate", "-spacing", "800", "-cpuprofile", cpu, "-memprofile", mem, "-out", profiled)
	if !bytes.Equal(readFile(t, plain), readFile(t, profiled)) {
		t.Error("profiling changed the datafile")
	}
	// Both are gzip streams, as "go tool pprof" reads.
	for _, name := range []string{cpu, mem} {
		if data := readFile(t, name); len(data) < 2 || data[0] != 0x1f || data[1] != 0x8b {
			t.Errorf("%s is not a gzip stream: %d bytes", filepath.Base(name), len(data))
		}
	}
}
