// SPDX-License-Identifier: AGPL-3.0-or-later

// Command weather builds a PlaSiC surface from a yaee world, runs PlaSiC, and
// attaches PlaSiC's monthly climate output back onto the yaee datafile.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/erosion"
	"github.com/mattrcole/yaee/internal/climate"
	"github.com/mattrcole/yaee/internal/worlddir"
	"github.com/mattrcole/yaee/weather"
)

func usage() {
	fmt.Fprintf(os.Stderr, `usage: weather <command> [flags]

Commands:
  surface   write PlaSiC cold-start NetCDF surface files from a yaee datafile
  run       run the PlaSiC executable through mpirun
  attach    attach final-year PlaSiC monthly climate to a yaee datafile
  downscale downscale a GCM climate grid onto an erosion domain

Commands accept a world directory for -in and a -world directory to read
from and write roles into. Run "weather <command> -h" for flags.
`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "surface":
		os.Exit(runSurface(os.Args[2:]))
	case "run":
		os.Exit(runModel(os.Args[2:]))
	case "attach":
		os.Exit(runAttach(os.Args[2:]))
	case "downscale":
		os.Exit(runDownscale(os.Args[2:]))
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

// selectWorldInput resolves a world input from a world directory, preferring
// erosion-world, then base.
func selectWorldInput(dir string) (string, string, error) {
	f, resolved, err := worlddir.Select(dir, worlddir.RoleErosionWorld, worlddir.RoleBase)
	if err != nil {
		return "", "", err
	}
	return resolved, f.Role, nil
}

// resolveWorldInput resolves an input path that may be a world directory. For
// a world directory it selects the first present of erosion-world, then base
// and returns the resolved path and the selected role. Any other path is
// returned unchanged with an empty role.
func resolveWorldInput(path string) (string, string, error) {
	if worlddir.IsWorldDir(path) {
		return selectWorldInput(path)
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return selectWorldInput(path)
	}
	return path, "", nil
}

// relativeToWorld returns path relative to worldDir with forward slashes,
// rejecting paths that escape worldDir or equal it.
func relativeToWorld(worldDir, path string) (string, error) {
	absWorld, err := filepath.Abs(worldDir)
	if err != nil {
		return "", fmt.Errorf("weather: resolve world directory %s: %w", worldDir, err)
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("weather: resolve path %s: %w", path, err)
	}
	rel, err := filepath.Rel(absWorld, absPath)
	if err != nil {
		return "", fmt.Errorf("weather: relative path of %s under %s: %w", path, worldDir, err)
	}
	rel = filepath.ToSlash(rel)
	if rel == "." || rel == ".." || strings.HasPrefix(rel, "../") || filepath.IsAbs(rel) {
		return "", fmt.Errorf("weather: %s is outside world directory %s", path, worldDir)
	}
	return rel, nil
}

// manifestHasRole reports whether dir's manifest has an entry for role. A
// directory without a manifest has no roles.
func manifestHasRole(dir, role string) (bool, error) {
	if !worlddir.IsWorldDir(dir) {
		return false, nil
	}
	m, err := worlddir.Load(dir)
	if err != nil {
		return false, err
	}
	_, ok := m.Find(role)
	return ok, nil
}

func runSurface(args []string) int {
	fs := flag.NewFlagSet("weather surface", flag.ContinueOnError)
	in := fs.String("in", "", "input yaee datafile or world directory (required)")
	out := fs.String("out", "", "PlaSiC --data-dir root (required); files go under <out>/<resolution>/")
	world := fs.String("world", "", "world directory to read the input world from and write climate output into; -in and -out default to roles under it")
	res := fs.String("resolution", "T21", "PlaSiC resolution: T21, T31, T42, T85, or T170")
	heightAttr := fs.String("height-attribute", "eroded_elevation", "float64 per-sample elevation attribute in km")
	seedMonthly := fs.String("seed-monthly", "", "PlaSiC monthly output directory whose final year seeds surface_temperature and sea_ice_cover")
	neighbours := fs.Int("neighbours", 256, "nearest yaee samples averaged per Gaussian grid cell")
	sigmaKm := fs.Float64("sigma-km", 180, "Gaussian smoothing scale in km")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *world != "" && *out != "" {
		fmt.Fprintln(os.Stderr, "weather surface: -out and -world are mutually exclusive")
		return 2
	}
	inPath := *in
	sourceRole := ""
	if inPath == "" && *world != "" {
		resolved, role, err := selectWorldInput(*world)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		inPath, sourceRole = resolved, role
	} else if inPath != "" {
		resolved, role, err := resolveWorldInput(inPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		inPath, sourceRole = resolved, role
	}
	outPath := *out
	if outPath == "" && *world != "" {
		outPath = filepath.Join(*world, "climate", "surface")
	}
	if inPath == "" || outPath == "" {
		fmt.Fprintln(os.Stderr, "weather surface: -in and -out are required")
		return 2
	}
	f, err := os.Open(inPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	w, err := yaee.Read(f)
	f.Close()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	srcHash, err := sha256File(inPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	sum, err := weather.WriteSurface(w, weather.SurfaceOptions{
		HeightAttribute: *heightAttr,
		Resolution:      *res,
		OutputDir:       outPath,
		Neighbours:      *neighbours,
		SigmaKm:         *sigmaKm,
		SourceSHA256:    srcHash,
		SeedMonthlyDir:  *seedMonthly,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *world != "" {
		rel, err := relativeToWorld(*world, sum.OutputDir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "weather surface: output must be inside the world directory: %v\n", err)
			return 1
		}
		entry := worlddir.File{
			Role:    worlddir.RoleClimateSurface,
			Kind:    worlddir.KindDirectory,
			Stage:   "weather",
			Format:  worlddir.FormatPlaSiCSurface,
			Path:    rel,
			Command: "weather surface",
		}
		if sourceRole != "" {
			entry.Inputs = []string{sourceRole}
		}
		if _, err := worlddir.Register(*world, entry); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	fmt.Printf("surface written: resolution=%s nlat=%d nlon=%d dir=%s source_land_fraction=%.9f grid_land_mean=%.9f grid_land_cells=%d max_orography_km=%.6f seeded_from=%q source_sha256=%s\n",
		sum.Resolution.Name, sum.Resolution.NLAT, sum.Resolution.NLON, sum.OutputDir,
		sum.SourceLandFraction, sum.GridLandMean, sum.GridLandCells, sum.MaxOrographyKm,
		sum.SeededFrom, sum.SourceSHA256)
	return 0
}

func runModel(args []string) int {
	fs := flag.NewFlagSet("weather run", flag.ContinueOnError)
	mpirun := fs.String("mpirun", "mpirun", "MPI launcher")
	plasic := fs.String("plasic", "", "path to plasic.x (required)")
	ranks := fs.Int("ranks", 16, "number of MPI ranks; must equal PlaSiC's compile-time NPRO")
	dataDir := fs.String("data-dir", "", "PlaSiC surface data root (required unless -world is set)")
	monthlyDir := fs.String("monthly-dir", "", "PlaSiC monthly NetCDF output directory (required unless -world is set)")
	world := fs.String("world", "", "world directory; -data-dir and -monthly-dir default to its climate/surface and climate/monthly")
	statusOut := fs.String("status", "", "PlaSiC final restart path (default <monthly-dir>/../status)")
	progress := fs.String("progress", "", "PlaSiC JSON progress file (optional)")
	progressInterval := fs.Int("progress-interval", 480, "steps between progress records")
	steps := fs.Int("steps", 172800, "number of atmospheric steps (T21 360-day 10 years = 172800)")
	co2ppm := fs.Float64("co2-ppm", 360, "fixed CO2 concentration in ppmv")
	calendar := fs.String("calendar", "360day", "calendar: gregorian or 360day")
	stepMinutes := fs.Float64("step-minutes", 0, "optional time step in minutes; 0 uses the resolution default")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	dataDirPath := *dataDir
	monthlyDirPath := *monthlyDir
	if *world != "" {
		if dataDirPath == "" {
			dataDirPath = filepath.Join(*world, "climate", "surface")
		}
		if monthlyDirPath == "" {
			monthlyDirPath = filepath.Join(*world, "climate", "monthly")
		}
	}
	if *plasic == "" || dataDirPath == "" || monthlyDirPath == "" {
		fmt.Fprintln(os.Stderr, "weather run: -plasic, -data-dir, and -monthly-dir are required")
		return 2
	}
	if *ranks < 1 {
		fmt.Fprintln(os.Stderr, "weather run: -ranks must be positive")
		return 2
	}
	monthlyRel := ""
	if *world != "" {
		rel, err := relativeToWorld(*world, monthlyDirPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "weather run: -monthly-dir must be inside the world directory: %v\n", err)
			return 2
		}
		monthlyRel = rel
	}
	if err := os.MkdirAll(monthlyDirPath, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	statusPath := *statusOut
	if statusPath == "" {
		statusPath = filepath.Join(filepath.Dir(filepath.Clean(monthlyDirPath)), "status")
	}
	argv := []string{"-np", strconv.Itoa(*ranks), *plasic,
		"--data-dir", dataDirPath,
		"--co2-ppm", strconv.FormatFloat(*co2ppm, 'g', -1, 64),
		"--calendar", *calendar,
		"--monthly-output", monthlyDirPath,
		"--steps", strconv.Itoa(*steps),
		"--output", statusPath,
	}
	if *progress != "" {
		argv = append(argv, "--progress", *progress, "--progress-interval", strconv.Itoa(*progressInterval))
	}
	if *stepMinutes > 0 {
		argv = append(argv, "--step-minutes", strconv.FormatFloat(*stepMinutes, 'g', -1, 64))
	}
	cmd := exec.Command(*mpirun, argv...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	fmt.Fprintf(os.Stderr, "running: %s %v\n", *mpirun, argv)
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *world != "" {
		entry := worlddir.File{
			Role:    worlddir.RoleClimateMonthly,
			Kind:    worlddir.KindDirectory,
			Stage:   "weather",
			Format:  worlddir.FormatPlaSiCMonthly,
			Path:    monthlyRel,
			Command: "weather run",
		}
		hasSurface, err := manifestHasRole(*world, worlddir.RoleClimateSurface)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if hasSurface {
			entry.Inputs = []string{worlddir.RoleClimateSurface}
		}
		if _, err := worlddir.Register(*world, entry); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		gridDir := filepath.Join(*world, "climate", "grid")
		if err := weather.WriteClimateGrid(monthlyDirPath, gridDir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		gridPath, err := relativeToWorld(*world, filepath.Join(gridDir, "climate.json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		if _, err := worlddir.Register(*world, worlddir.File{
			Role:    worlddir.RoleClimateGrid,
			Kind:    worlddir.KindFile,
			Stage:   "weather",
			Format:  worlddir.FormatClimateGrid,
			Path:    gridPath,
			Inputs:  []string{worlddir.RoleClimateMonthly},
			Command: "weather run",
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	return 0
}

type manifest struct {
	Input           string   `json:"input"`
	MonthlyDir      string   `json:"monthly_dir"`
	Output          string   `json:"output"`
	LandAttribute   string   `json:"land_attribute"`
	AddedAttributes []string `json:"added_attributes"`
}

func runAttach(args []string) int {
	fs := flag.NewFlagSet("weather attach", flag.ContinueOnError)
	in := fs.String("in", "", "input yaee datafile or world directory (required)")
	monthlyDir := fs.String("monthly", "", "PlaSiC monthly NetCDF output directory (required)")
	out := fs.String("out", "", "output yaee datafile with climate attributes (required)")
	world := fs.String("world", "", "world directory to read from and write into; -in, -monthly, and -out default to roles under it")
	writeWorld := fs.Bool("write-world", false, "with -world, also write the sample-grid climate-world datafile and register climate-world; off by default")
	landAttr := fs.String("land-attribute", "eroded_elevation", "float64 per-sample elevation attribute in km whose values > 0 define land for runoff normalization")
	manifestPath := fs.String("manifest", "", "optional JSON manifest of what was attached")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *world != "" && *out != "" {
		fmt.Fprintln(os.Stderr, "weather attach: -out and -world are mutually exclusive")
		return 2
	}
	if *world != "" && !*writeWorld {
		monthlyPath := *monthlyDir
		if monthlyPath == "" {
			monthlyPath = filepath.Join(*world, "climate", "monthly")
		}
		gridDir := filepath.Join(*world, "climate", "grid")
		if err := weather.WriteClimateGrid(monthlyPath, gridDir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		gridRel, err := relativeToWorld(*world, filepath.Join(gridDir, "climate.json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		var gridInputs []string
		if *monthlyDir == "" {
			hasMonthly, err := manifestHasRole(*world, worlddir.RoleClimateMonthly)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			if hasMonthly {
				gridInputs = []string{worlddir.RoleClimateMonthly}
			}
		}
		if _, err := worlddir.Register(*world, worlddir.File{
			Role:    worlddir.RoleClimateGrid,
			Kind:    worlddir.KindFile,
			Stage:   "weather",
			Format:  worlddir.FormatClimateGrid,
			Path:    gridRel,
			Inputs:  gridInputs,
			Command: "weather attach",
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Printf("wrote climate grid %s\n", filepath.Join(gridDir, "climate.json"))
		return 0
	}
	inPath := *in
	sourceRole := ""
	if inPath == "" && *world != "" {
		resolved, role, err := selectWorldInput(*world)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		inPath, sourceRole = resolved, role
	} else if inPath != "" {
		resolved, role, err := resolveWorldInput(inPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		inPath, sourceRole = resolved, role
	}
	monthlyPath := *monthlyDir
	if monthlyPath == "" && *world != "" {
		monthlyPath = filepath.Join(*world, "climate", "monthly")
	}
	outPath := *out
	if outPath == "" && *world != "" {
		outPath = filepath.Join(*world, "climate", "world.yaee")
	}
	if inPath == "" || monthlyPath == "" || outPath == "" {
		fmt.Fprintln(os.Stderr, "weather attach: -in, -monthly, and -out are required")
		return 2
	}
	f, err := os.Open(inPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	w, err := yaee.Read(f)
	f.Close()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	added, err := weather.AttachClimateWithOptions(w, monthlyPath, weather.AttachOptions{LandAttribute: *landAttr})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	of, err := os.Create(outPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := yaee.Write(of, w); err != nil {
		of.Close()
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := of.Close(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *manifestPath != "" {
		b, _ := json.MarshalIndent(manifest{Input: inPath, MonthlyDir: monthlyPath, Output: outPath, LandAttribute: *landAttr, AddedAttributes: added}, "", "  ")
		b = append(b, '\n')
		if err := os.WriteFile(*manifestPath, b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	if *world != "" {
		rel, err := relativeToWorld(*world, outPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "weather attach: -out must be inside the world directory: %v\n", err)
			return 1
		}
		entry := worlddir.File{
			Role:    worlddir.RoleClimateWorld,
			Kind:    worlddir.KindFile,
			Stage:   "weather",
			Format:  worlddir.FormatYAEEDATA,
			Path:    rel,
			Command: "weather attach",
		}
		if sourceRole != "" {
			entry.Inputs = []string{sourceRole}
		}
		if _, err := worlddir.Register(*world, entry); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		gridDir := filepath.Join(*world, "climate", "grid")
		if err := weather.WriteClimateGrid(monthlyPath, gridDir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		gridRel, err := relativeToWorld(*world, filepath.Join(gridDir, "climate.json"))
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		var gridInputs []string
		if *monthlyDir == "" {
			hasMonthly, err := manifestHasRole(*world, worlddir.RoleClimateMonthly)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			if hasMonthly {
				gridInputs = []string{worlddir.RoleClimateMonthly}
			}
		}
		if _, err := worlddir.Register(*world, worlddir.File{
			Role:    worlddir.RoleClimateGrid,
			Kind:    worlddir.KindFile,
			Stage:   "weather",
			Format:  worlddir.FormatClimateGrid,
			Path:    gridRel,
			Inputs:  gridInputs,
			Command: "weather attach",
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	fi, _ := os.Stat(outPath)
	fmt.Printf("attached %d climate attributes to %s (%d bytes; %d total attributes)\n", len(added), outPath, fi.Size(), len(w.Attributes))
	return 0
}

func runDownscale(args []string) int {
	fs := flag.NewFlagSet("weather downscale", flag.ContinueOnError)
	climateDir := fs.String("climate", "", "climate-grid directory (default <world>/climate/grid with -world)")
	domainDir := fs.String("domain", "", "erosion-domain directory (default <world>/erosion/domain with -world)")
	out := fs.String("out", "", "output climate-downscaled directory (default <world>/climate/downscaled with -world)")
	world := fs.String("world", "", "world directory to read climate-grid and erosion-domain from and register climate-downscaled into")
	heightAttr := fs.String("height-attribute", "elevation", "domain artifact field to use as the fine surface height: elevation or initial_elevation")
	lapseRate := fs.Float64("lapse-rate", climate.DefaultLapseRateKPerKm, "temperature fall with height, K/km")
	blendKm := fs.Float64("blend-km", climate.DefaultBlendKm, "smooth land-to-ocean blend width measured inland from the shoreline, km; 0 keeps a sharp land mask")
	orographicGain := fs.Float64("orographic-gain", climate.DefaultOrographicGain, "multiplier on terrain slope along the lowest-level wind for the precipitation factor")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	climatePath := *climateDir
	domainPath := *domainDir
	outPath := *out
	if *world != "" {
		if climatePath == "" {
			climatePath = filepath.Join(*world, "climate", "grid")
		}
		if domainPath == "" {
			domainPath = filepath.Join(*world, "erosion", "domain")
		}
		if outPath == "" {
			outPath = filepath.Join(*world, "climate", "downscaled")
		}
	}
	if climatePath == "" || domainPath == "" || outPath == "" {
		fmt.Fprintln(os.Stderr, "weather downscale: -climate, -domain, and -out are required unless -world is set")
		return 2
	}
	grid, err := climate.Read(climatePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	da, err := erosion.ReadDomainArtifact(domainPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	var fineElevation []float64
	switch *heightAttr {
	case "elevation":
		fineElevation = da.Result.Elevation
	case "initial_elevation":
		fineElevation = da.Domain.Elevation
	default:
		fmt.Fprintf(os.Stderr, "weather downscale: -height-attribute must be elevation or initial_elevation, got %q\n", *heightAttr)
		return 2
	}
	ds, err := climate.Downscale(grid, climate.DownscaleSurface{
		Positions:       da.Domain.Positions,
		Triangles:       da.Domain.Triangles,
		Elevation:       fineElevation,
		RadiusKm:        da.Domain.RadiusKm,
		SpacingKm:       da.Domain.SpacingKm,
		HeightAttribute: *heightAttr,
	}, climate.DownscaleOptions{
		LapseRateKPerKm: *lapseRate,
		BlendKm:         *blendKm,
		OrographicGain:  *orographicGain,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := climate.WriteDownscaled(outPath, ds); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if *world != "" {
		rel, err := relativeToWorld(*world, filepath.Join(outPath, "climate.json"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "weather downscale: output must be inside the world directory: %v\n", err)
			return 1
		}
		inputs := make([]string, 0, 2)
		for _, role := range []string{worlddir.RoleClimateGrid, worlddir.RoleErosionDomain} {
			ok, err := manifestHasRole(*world, role)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
			if ok {
				inputs = append(inputs, role)
			}
		}
		if _, err := worlddir.Register(*world, worlddir.File{
			Role:    worlddir.RoleClimateDownscaled,
			Kind:    worlddir.KindFile,
			Stage:   "weather",
			Format:  worlddir.FormatClimateDownscaled,
			Path:    rel,
			Inputs:  inputs,
			Command: "weather downscale",
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	fmt.Printf("downscaled climate written: nodes=%d spacing_km=%g radius_km=%g height_attribute=%s lapse_rate_k_per_km=%g blend_km=%g orographic_gain=%g global_mean_pr=%.9g land_mean_pr=%.9g dir=%s\n",
		ds.NodeCount, ds.DomainSpacingKm, ds.DomainRadiusKm, ds.HeightAttribute,
		ds.LapseRateKPerKm, ds.BlendKm, ds.OrographicGain,
		ds.GlobalMeanPr, ds.LandMeanPr, outPath)
	return 0
}
