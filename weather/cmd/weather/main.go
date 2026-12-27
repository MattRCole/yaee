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

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/weather"
)

func usage() {
	fmt.Fprintf(os.Stderr, `usage: weather <command> [flags]

Commands:
  surface   write PlaSiC cold-start NetCDF surface files from a yaee datafile
  run       run the PlaSiC executable through mpirun
  attach    attach final-year PlaSiC monthly climate to a yaee datafile

Run "weather <command> -h" for flags.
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

func runSurface(args []string) int {
	fs := flag.NewFlagSet("weather surface", flag.ContinueOnError)
	in := fs.String("in", "", "input yaee datafile (required)")
	out := fs.String("out", "", "PlaSiC --data-dir root (required); files go under <out>/<resolution>/")
	res := fs.String("resolution", "T21", "PlaSiC resolution: T21, T31, T42, T85, or T170")
	heightAttr := fs.String("height-attribute", "eroded_elevation", "float64 per-sample elevation attribute in km")
	seedMonthly := fs.String("seed-monthly", "", "PlaSiC monthly output directory whose final year seeds surface_temperature and sea_ice_cover")
	neighbours := fs.Int("neighbours", 256, "nearest yaee samples averaged per Gaussian grid cell")
	sigmaKm := fs.Float64("sigma-km", 180, "Gaussian smoothing scale in km")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "weather surface: -in and -out are required")
		return 2
	}
	f, err := os.Open(*in)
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
	srcHash, err := sha256File(*in)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	sum, err := weather.WriteSurface(w, weather.SurfaceOptions{
		HeightAttribute: *heightAttr,
		Resolution:      *res,
		OutputDir:       *out,
		Neighbours:      *neighbours,
		SigmaKm:         *sigmaKm,
		SourceSHA256:    srcHash,
		SeedMonthlyDir:  *seedMonthly,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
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
	dataDir := fs.String("data-dir", "", "PlaSiC surface data root (required)")
	monthlyDir := fs.String("monthly-dir", "", "PlaSiC monthly NetCDF output directory (required)")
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
	if *plasic == "" || *dataDir == "" || *monthlyDir == "" {
		fmt.Fprintln(os.Stderr, "weather run: -plasic, -data-dir, and -monthly-dir are required")
		return 2
	}
	if *ranks < 1 {
		fmt.Fprintln(os.Stderr, "weather run: -ranks must be positive")
		return 2
	}
	if err := os.MkdirAll(*monthlyDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	statusPath := *statusOut
	if statusPath == "" {
		statusPath = filepath.Join(filepath.Dir(filepath.Clean(*monthlyDir)), "status")
	}
	argv := []string{"-np", strconv.Itoa(*ranks), *plasic,
		"--data-dir", *dataDir,
		"--co2-ppm", strconv.FormatFloat(*co2ppm, 'g', -1, 64),
		"--calendar", *calendar,
		"--monthly-output", *monthlyDir,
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
	in := fs.String("in", "", "input yaee datafile (required)")
	monthlyDir := fs.String("monthly", "", "PlaSiC monthly NetCDF output directory (required)")
	out := fs.String("out", "", "output yaee datafile with climate attributes (required)")
	landAttr := fs.String("land-attribute", "eroded_elevation", "float64 per-sample elevation attribute in km whose values > 0 define land for runoff normalization")
	manifestPath := fs.String("manifest", "", "optional JSON manifest of what was attached")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *in == "" || *monthlyDir == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "weather attach: -in, -monthly, and -out are required")
		return 2
	}
	f, err := os.Open(*in)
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
	added, err := weather.AttachClimateWithOptions(w, *monthlyDir, weather.AttachOptions{LandAttribute: *landAttr})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	of, err := os.Create(*out)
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
		b, _ := json.MarshalIndent(manifest{Input: *in, MonthlyDir: *monthlyDir, Output: *out, LandAttribute: *landAttr, AddedAttributes: added}, "", "  ")
		b = append(b, '\n')
		if err := os.WriteFile(*manifestPath, b, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
	}
	fi, _ := os.Stat(*out)
	fmt.Printf("attached %d climate attributes to %s (%d bytes; %d total attributes)\n", len(added), *out, fi.Size(), len(w.Attributes))
	return 0
}
