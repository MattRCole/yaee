// Copyright (c) 2026 Michael D Henderson.
// SPDX-License-Identifier: AGPL-3.0-or-later

// Command yaee is the development command of the yaee library: it
// generates worlds, writes them as datafiles or into world directories,
// renders images of datafiles or the base role of a world directory, and
// inspects world directory manifests.
// Run "yaee help" for its commands, flags, and exit statuses.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"io"
	"maps"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/internal/render"
	"github.com/mattrcole/yaee/internal/stats"
	"github.com/mattrcole/yaee/internal/worlddir"
)

// Exit statuses.
const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

const mainHelp = `yaee generates worlds by simulating plate tectonics on a sphere.

Usage:
  yaee <command> [flags]

Commands:
  generate   Generate a world and write it as a datafile or into a world directory.
  render     Read a datafile or a world directory and write an image of it.
  diff       Read one or more datafiles or world directories and write images of their differences.
  stats      Read a datafile or a world directory and print measurements of its world as JSON.
  world      Print a world directory's manifest JSON and optionally verify its files.
  version    Print the version of the yaee library.
  help       Print this text. "yaee help <command>" prints a command's help.

"yaee <command> -help" also prints the command's help: every flag, its
type, and its default. Flags may be written -flag value, -flag=value,
--flag value, or --flag=value. No command takes arguments other than
flags, and no command reads standard input or prompts.

The datafile format is specified in docs/datafile.md. The world directory
format is specified in docs/world-directory.md: a directory holding
manifest.json and its stage outputs; commands that accept a world input
accept either a datafile or a world directory, and read the base role of a
world directory.

Output:
  Standard output carries only what a command is asked to print: help,
  the version, the output of stats, or a Config written to "-". Errors, and the timings of
  -v, go to standard error.

Exit status:
  0  Success.
  1  The command failed: an invalid Config, a file that cannot be read
     or written, a datafile that is not valid, or an interrupt.
  2  Usage error: an unknown command or flag, a flag value of the wrong
     type, a missing required flag, or an unexpected argument.
`

// A command is one sub-command: its flags and what it does.
type command struct {
	name    string
	summary string // printed above the flags in the command's help
	notes   string // printed below the flags
	flags   *flag.FlagSet
	run     func(ctx context.Context, stdout, stderr io.Writer) error
}

// usageError is a mistake in how a command was invoked. It exits with
// status 2; every other error exits with status 1.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

// repeatable collects a flag given more than once.
type repeatable []string

func (r *repeatable) String() string { return strings.Join(*r, ",") }

func (r *repeatable) Set(value string) error {
	*r = append(*r, value)
	return nil
}

// commands returns the sub-commands, freshly built so that a flag's
// value never survives from one run to the next.
func commands() []*command {
	return []*command{generateCommand(), renderCommand(), diffCommand(), statsCommand(), worldCommand(), versionCommand()}
}

// run executes the command line and returns the exit status.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, "yaee: no command given\n\n", mainHelp)
		return exitUsage
	}
	find := func(name string) *command {
		for _, c := range commands() {
			if c.name == name {
				return c
			}
		}
		return nil
	}

	switch args[0] {
	case "-h", "-help", "--help":
		fmt.Fprint(stdout, mainHelp)
		return exitOK
	case "help":
		switch {
		case len(args) == 1:
			fmt.Fprint(stdout, mainHelp)
			return exitOK
		case len(args) == 2 && find(args[1]) != nil:
			find(args[1]).help(stdout)
			return exitOK
		case len(args) == 2 && args[1] == "help":
			fmt.Fprint(stdout, mainHelp)
			return exitOK
		case len(args) == 2:
			fmt.Fprintf(stderr, "yaee help: unknown command %q\nRun \"yaee help\" for the list of commands.\n", args[1])
			return exitUsage
		default:
			fmt.Fprintf(stderr, "yaee help: unexpected argument %q\n", args[2])
			return exitUsage
		}
	}

	c := find(args[0])
	if c == nil {
		fmt.Fprintf(stderr, "yaee: unknown command %q\nRun \"yaee help\" for the list of commands.\n", args[0])
		return exitUsage
	}
	usage := func(msg string) int {
		fmt.Fprintf(stderr, "yaee %s: %s\nRun \"yaee %s -help\" for its flags.\n", c.name, msg, c.name)
		return exitUsage
	}
	c.flags.SetOutput(io.Discard) // we print our own messages
	c.flags.Usage = func() {}
	if err := c.flags.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			c.help(stdout)
			return exitOK
		}
		return usage(err.Error())
	}
	if c.flags.NArg() > 0 {
		return usage(fmt.Sprintf("unexpected argument %q", c.flags.Arg(0)))
	}
	if err := c.run(ctx, stdout, stderr); err != nil {
		if u, ok := errors.AsType[usageError](err); ok {
			return usage(u.msg)
		}
		fmt.Fprintf(stderr, "yaee %s: %v\n", c.name, err)
		return exitFailed
	}
	return exitOK
}

// help prints the command's help: its summary, every flag with its type
// and default, and its notes.
func (c *command) help(w io.Writer) {
	fmt.Fprintf(w, "%s\n\nUsage:\n  yaee %s [flags]\n\nFlags:\n", c.summary, c.name)
	c.flags.VisitAll(func(f *flag.Flag) {
		typ, usage := flag.UnquoteUsage(f)
		if typ == "" {
			typ = "(no value)"
		}
		def := f.DefValue
		if def == "" {
			def = "none"
		}
		fmt.Fprintf(w, "  -%s %s\n      %s\n      Default: %s\n", f.Name, typ, usage, def)
	})
	fmt.Fprintf(w, "\n%s\nRun \"yaee help\" for exit statuses and what goes to standard output.\n", c.notes)
}

// wasSet reports whether the named flag was given on the command line.
func wasSet(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return set
}

func generateCommand() *command {
	def := yaee.DefaultConfig()
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	var (
		configPath  = fs.String("config", "", "Read the Config from this JSON `file`. Members the file omits keep their defaults; a member it does not recognise is an error.")
		seed        = fs.Uint64("seed", def.Seed, "Seed of all randomness: an `integer` from 0 to 18446744073709551615.")
		radius      = fs.Float64("radius", def.Radius, "Radius of the sphere at sea level, in `km`. Greater than 0.")
		spacing     = fs.Float64("spacing", def.SampleSpacing, "Distance between neighbouring samples, in `km`. Greater than 0.")
		duration    = fs.Float64("duration", def.Duration, "Span of time simulated, in `My` (millions of years). At least 0.")
		timeStep    = fs.Float64("time-step", def.TimeStep, "Length of one simulation step, in `My`. Greater than 0.")
		plates      = fs.Int("plates", def.Plates, fmt.Sprintf("Number of tectonic plates at the start: an `integer` from 1 to %d, and no more than the sample count.", yaee.MaxPlates))
		warpAmp     = fs.Float64("plate-warp-amplitude", def.PlateWarpAmplitude, "How far the initial plate boundaries are bent away from straight, in `km`. At least 0; 0 gives Voronoi cells.")
		warpSize    = fs.Float64("plate-warp-feature-size", def.PlateWarpFeatureSize, "Length of the largest bends in the initial plate boundaries, in `km`. Greater than 0.")
		land        = fs.Float64("land-coverage", def.LandCoverage, "Share of the sphere's area that is continental crust at the start: a `fraction` from 0 to 1.")
		ridge       = fs.Float64("ridge-elevation", def.RidgeElevation, "Highest elevation of oceanic crust, in `km`. Less than 0 and greater than -abyssal-elevation.")
		abyssal     = fs.Float64("abyssal-elevation", def.AbyssalElevation, "Elevation of the abyssal plains, which oceanic crust sinks toward as it ages, in `km`. Less than -ridge-elevation and greater than -trench-elevation.")
		trench      = fs.Float64("trench-elevation", def.TrenchElevation, "Elevation of the deepest oceanic trench, in `km`. Less than -abyssal-elevation.")
		maxCont     = fs.Float64("max-continental-elevation", def.MaxContinentalElevation, "Highest elevation of continental crust, in `km`. Greater than 0.")
		maxSpeed    = fs.Float64("max-plate-speed", def.MaxPlateSpeed, "Greatest speed of any point of a plate, in `km/My` (equal to mm/y). At least 0; 0 gives plates that do not move.")
		dampening   = fs.Float64("oceanic-dampening", def.OceanicDampening, "Rate at which oceanic crust at sea level sinks as it ages, in `km/My` (equal to mm/y). At least 0; 0 gives oceanic crust that does not sink.")
		subDistance = fs.Float64("subduction-distance", def.SubductionDistance, "How far behind a subduction front the overriding plate is uplifted, in `km`. At least 0; 0 gives no uplift.")
		subUplift   = fs.Float64("subduction-uplift", def.SubductionUplift, "Base uplift of an overriding plate by subduction, in `km/My` (equal to mm/y). At least 0; 0 gives no uplift.")
		erosion     = fs.Float64("continental-erosion", def.ContinentalErosion, "Rate at which continental crust at -max-continental-elevation is eroded, in `km/My` (equal to mm/y). At least 0; 0 gives no erosion.")
		accretion   = fs.Float64("sediment-accretion", def.SedimentAccretion, "Rate at which sediment fills an oceanic trench that is no longer being formed, in `km/My` (equal to mm/y). At least 0; 0 gives trenches that stay.")
		penetration = fs.Float64("collision-penetration", def.CollisionPenetration, "How far one continent goes beneath another before they collide, in `km`. At least 0.")
		colDistance = fs.Float64("collision-distance", def.CollisionDistance, "Greatest distance from a continental collision at which land is raised, in `km`. At least 0; 0 gives collisions that raise nothing.")
		colCoeff    = fs.Float64("collision-coefficient", def.CollisionCoefficient, "Rise at the suture of a continental collision per km² of the continent that changes plates, in `1/km`. At least 0; 0 gives collisions that raise nothing.")
		riftRate    = fs.Float64("rifting-rate", def.RiftingRate, "Mean number of times per My that a wholly continental plate of average initial area breaks into smaller plates, in `1/My`. At least 0; 0 gives plates that never rift.")
		noiseAmp    = fs.Float64("elevation-noise-amplitude", def.ElevationNoiseAmplitude, "Greatest change that the low-frequency noise applied after the simulation makes to an elevation, in `km`. At least 0; 0 gives no noise.")
		noiseSize   = fs.Float64("elevation-noise-feature-size", def.ElevationNoiseFeatureSize, "Distance across the largest features of the elevation noise, in `km`. Greater than 0.")
		rockAmp     = fs.Float64("rock-noise-amplitude", def.RockNoiseAmplitude, "How far the noise moves the edges between rock types of continental crust, in `km`: up to twice this either way. At least 0; 0 gives every sample the rock type of its crust and orogeny.")
		rockSize    = fs.Float64("rock-noise-feature-size", def.RockNoiseFeatureSize, "Distance across the largest features of the rock type noise, in `km`. Greater than 0.")
		rockMaxAge  = fs.Float64("rock-orogeny-max-age", def.RockOrogenyMaxAge, "Greatest orogeny age at which an orogeny still sets the rock type, in `My`; older belts are sedimentary. At least 0.")
		rockArc     = fs.Float64("rock-arc-uplift", def.RockArcUplift, "Uplift rate above which continental crust is igneous rock (an active volcanic arc), in `km/My`. At least 0.")
		rockReach   = fs.Float64("rock-reach", def.RockReach, "Distance beyond which a rock type's nearness no longer favours it, in `km`. Greater than 0. A sample farther than this from every other rock type changes type only where the noise makes a patch, and never if it is at least twice -rock-noise-amplitude.")
		outPath     = fs.String("out", "", "Write the datafile to this `file`, replacing it if it exists.")
		worldPath   = fs.String("world", "", "Write the world into this world directory as the base role (base/world.yaee), creating the directory and manifest if needed.")
		checkpoints checkpointFlag
		writeConfig = fs.String("write-config", "", "Write the effective Config as JSON to this `file`, or to standard output if the value is \"-\".")
		verbose     = fs.Bool("v", false, "Print the sample count, file size, and timings to standard error.")
		cpuProfile  = fs.String("cpuprofile", "", "Write a CPU profile of the generation to this `file`, for \"go tool pprof\".")
		memProfile  = fs.String("memprofile", "", "Write a profile of the memory allocated during the generation to this `file`, for \"go tool pprof -sample_index=alloc_space\".")
	)
	fs.Var(&checkpoints, "checkpoint", "Write an additional finalized world at this `time` in My; repeatable. Use 10M for 10 million years, or a bare number such as 10.")
	return &command{
		name:    "generate",
		summary: "yaee generate builds a world from a Config and writes it as a datafile.",
		notes: fmt.Sprintf(`At least one of -out, -world, and -write-config is required. With
-write-config and no -out or -world, the Config is checked and written and
no world is generated.

-out and -world are mutually exclusive. -world writes the world as the
base role at <world>/base/world.yaee, creating the directory and its
manifest if needed, and registers the base role in manifest.json. Without
-world, -out writes a single datafile.

-checkpoint is repeatable and requires -out; it cannot be used with -world. Each value is a time in My:
write 10M for ten million years, or 10 for the equivalent bare number.
Each checkpoint is written during the same simulation pass as the final
world, as {out stem}-{time}M{extension}; for example, world.yaee gives
world-10M.yaee. Checkpoints are finalized readable worlds, not resumable
simulation state. Times must be unique, greater than 0, no later than
-duration, and on a -time-step boundary, except that -duration itself
may be a shorter final step. Off-boundary times are rejected; choose a
compatible -time-step. A non-final boundary must be representable as a
full step exactly. A value within a few floating-point units of a
boundary uses that boundary. No checkpoints are written by default.

The effective Config is the default Config, then the members of the
-config file, then each flag that is given, other than -config,
-checkpoint, -cpuprofile, -memprofile, -out, -v, -world, and -write-config:
every other flag sets one member of the Config. The defaults shown above
are the default Config: an Earth-like world of 942059 samples. An invalid
Config is reported with the name of each invalid field, and nothing is
written.

The Config file is one JSON object. This is the default Config:
%s
The same Config gives the same datafile, byte for byte, on the same CPU
architecture. The default world takes about 40 seconds to generate on
ten processors, and its datafile is about 134 MB. -duration 0 gives the
initial world, before any plate has moved.

Example:
  yaee generate -seed 42 -out tmp/world.yaee
  yaee generate -seed 42 -spacing 400 -world tmp/world
`, defaultConfigJSON()),
		flags: fs,
		run: func(ctx context.Context, stdout, stderr io.Writer) error {
			if *outPath != "" && *worldPath != "" {
				return usageError{"-out and -world are mutually exclusive"}
			}
			if len(checkpoints) > 0 && *outPath == "" {
				return usageError{"-checkpoint requires -out"}
			}
			if *outPath == "" && *worldPath == "" && *writeConfig == "" {
				return usageError{"at least one of -out, -world, and -write-config is required"}
			}
			cfg := yaee.DefaultConfig()
			if *configPath != "" {
				data, err := os.ReadFile(*configPath)
				if err != nil {
					return err
				}
				dec := json.NewDecoder(bytes.NewReader(data))
				dec.DisallowUnknownFields()
				if err := dec.Decode(&cfg); err != nil {
					return fmt.Errorf("%s: %w", *configPath, err)
				}
				if dec.More() {
					return fmt.Errorf("%s: unexpected data after the JSON object", *configPath)
				}
			}
			if wasSet(fs, "seed") {
				cfg.Seed = *seed
			}
			if wasSet(fs, "radius") {
				cfg.Radius = *radius
			}
			if wasSet(fs, "spacing") {
				cfg.SampleSpacing = *spacing
			}
			if wasSet(fs, "duration") {
				cfg.Duration = *duration
			}
			if wasSet(fs, "time-step") {
				cfg.TimeStep = *timeStep
			}
			if wasSet(fs, "plates") {
				cfg.Plates = *plates
			}
			if wasSet(fs, "plate-warp-amplitude") {
				cfg.PlateWarpAmplitude = *warpAmp
			}
			if wasSet(fs, "plate-warp-feature-size") {
				cfg.PlateWarpFeatureSize = *warpSize
			}
			if wasSet(fs, "land-coverage") {
				cfg.LandCoverage = *land
			}
			if wasSet(fs, "ridge-elevation") {
				cfg.RidgeElevation = *ridge
			}
			if wasSet(fs, "abyssal-elevation") {
				cfg.AbyssalElevation = *abyssal
			}
			if wasSet(fs, "trench-elevation") {
				cfg.TrenchElevation = *trench
			}
			if wasSet(fs, "max-continental-elevation") {
				cfg.MaxContinentalElevation = *maxCont
			}
			if wasSet(fs, "max-plate-speed") {
				cfg.MaxPlateSpeed = *maxSpeed
			}
			if wasSet(fs, "oceanic-dampening") {
				cfg.OceanicDampening = *dampening
			}
			if wasSet(fs, "subduction-distance") {
				cfg.SubductionDistance = *subDistance
			}
			if wasSet(fs, "subduction-uplift") {
				cfg.SubductionUplift = *subUplift
			}
			if wasSet(fs, "continental-erosion") {
				cfg.ContinentalErosion = *erosion
			}
			if wasSet(fs, "sediment-accretion") {
				cfg.SedimentAccretion = *accretion
			}
			if wasSet(fs, "collision-penetration") {
				cfg.CollisionPenetration = *penetration
			}
			if wasSet(fs, "collision-distance") {
				cfg.CollisionDistance = *colDistance
			}
			if wasSet(fs, "collision-coefficient") {
				cfg.CollisionCoefficient = *colCoeff
			}
			if wasSet(fs, "rifting-rate") {
				cfg.RiftingRate = *riftRate
			}
			if wasSet(fs, "elevation-noise-amplitude") {
				cfg.ElevationNoiseAmplitude = *noiseAmp
			}
			if wasSet(fs, "elevation-noise-feature-size") {
				cfg.ElevationNoiseFeatureSize = *noiseSize
			}
			if wasSet(fs, "rock-noise-amplitude") {
				cfg.RockNoiseAmplitude = *rockAmp
			}
			if wasSet(fs, "rock-noise-feature-size") {
				cfg.RockNoiseFeatureSize = *rockSize
			}
			if wasSet(fs, "rock-reach") {
				cfg.RockReach = *rockReach
			}
			if wasSet(fs, "rock-orogeny-max-age") {
				cfg.RockOrogenyMaxAge = *rockMaxAge
			}
			if wasSet(fs, "rock-arc-uplift") {
				cfg.RockArcUplift = *rockArc
			}
			if err := cfg.Validate(); err != nil {
				return err
			}

			if *writeConfig != "" {
				data, err := json.MarshalIndent(cfg, "", "  ")
				if err != nil {
					return err
				}
				data = append(data, '\n')
				if *writeConfig == "-" {
					if _, err := stdout.Write(data); err != nil {
						return err
					}
				} else if err := os.WriteFile(*writeConfig, data, 0o644); err != nil {
					return err
				}
			}
			if *outPath == "" && *worldPath == "" {
				return nil
			}

			if *cpuProfile != "" {
				f, err := os.Create(*cpuProfile)
				if err != nil {
					return err
				}
				defer f.Close()
				if err := pprof.StartCPUProfile(f); err != nil {
					return err
				}
				defer pprof.StopCPUProfile()
			}
			start := time.Now()
			world, err := yaee.GenerateWithCheckpoints(ctx, cfg, checkpoints, func(snapshot *yaee.World) error {
				path := checkpointOutputPath(*outPath, snapshot.Config.Duration)
				checkpointStart := time.Now()
				size, err := writeFile(path, func(w io.Writer) error { return yaee.Write(w, snapshot) })
				if err != nil {
					return err
				}
				if *verbose {
					fmt.Fprintf(stderr, "%s: %d samples, %d triangles, %d bytes; checkpoint written in %.2fs\n",
						path, snapshot.NumSamples(), snapshot.NumTriangles(), size, time.Since(checkpointStart).Seconds())
				}
				return nil
			})
			if err != nil {
				return err
			}
			generated := time.Now()
			pprof.StopCPUProfile() // does nothing if no profile was started
			if *memProfile != "" {
				runtime.GC() // so that the profile is complete
				if _, err := writeFile(*memProfile, func(w io.Writer) error { return pprof.Lookup("allocs").WriteTo(w, 0) }); err != nil {
					return err
				}
			}
			if *worldPath != "" {
				basePath := filepath.Join(*worldPath, "base", "world.yaee")
				_, size, err := worlddir.WriteAtomic(basePath, func(w io.Writer) error { return yaee.Write(w, world) })
				if err != nil {
					return err
				}
				if _, err := worlddir.Register(*worldPath, worlddir.File{
					Role:    worlddir.RoleBase,
					Kind:    worlddir.KindFile,
					Stage:   "yaee",
					Format:  worlddir.FormatYAEEDATA,
					Path:    "base/world.yaee",
					Command: "yaee generate",
					Version: yaee.Version().String(),
				}); err != nil {
					return err
				}
				if *verbose {
					fmt.Fprintf(stderr, "%s: %d samples, %d triangles, %d bytes; generated in %.2fs, written in %.2fs\n",
						basePath, world.NumSamples(), world.NumTriangles(), size,
						generated.Sub(start).Seconds(), time.Since(generated).Seconds())
				}
				return nil
			}
			size, err := writeFile(*outPath, func(w io.Writer) error { return yaee.Write(w, world) })
			if err != nil {
				return err
			}
			if *verbose {
				fmt.Fprintf(stderr, "%s: %d samples, %d triangles, %d bytes; generated in %.2fs, written in %.2fs\n",
					*outPath, world.NumSamples(), world.NumTriangles(), size,
					generated.Sub(start).Seconds(), time.Since(generated).Seconds())
			}
			return nil
		},
	}
}

// checkpointFlag accepts repeatable checkpoint values in My. A trailing
// M or m is optional and is only a human-facing unit marker.
type checkpointFlag []float64

func (c *checkpointFlag) Set(value string) error {
	value = strings.TrimSpace(value)
	value = strings.TrimSuffix(strings.TrimSuffix(value, "M"), "m")
	timeMy, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fmt.Errorf("invalid checkpoint time %q: use a number of My, such as 10M", value)
	}
	*c = append(*c, timeMy)
	return nil
}

func (c *checkpointFlag) String() string {
	values := make([]string, len(*c))
	for i, value := range *c {
		values[i] = strconv.FormatFloat(value, 'f', -1, 64) + "M"
	}
	return strings.Join(values, ",")
}

func checkpointOutputPath(out string, timeMy float64) string {
	extension := filepath.Ext(filepath.Base(out))
	if extension == filepath.Base(out) {
		extension = ""
	}
	stem := strings.TrimSuffix(out, extension)
	timeText := strconv.FormatFloat(timeMy, 'f', -1, 64)
	return stem + "-" + timeText + "M" + extension
}

func renderCommand() *command {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	var (
		inPath  = fs.String("in", "", "Read the world from this datafile `file`, or from the base role of this world directory. Required.")
		outPath = fs.String("out", "", "Write the PNG image to this `file`, replacing it if it exists. Required.")
		kind    = fs.String("kind", "elevation", "What to draw: `name` is one of "+kindNames()+".")
		attr    = fs.String("attribute", "", "Draw this per-sample float64 `name` attribute instead of -kind, as a height field in km.")
		width   = fs.Int("width", 2048, fmt.Sprintf("Width of the image in `pixels`: an even number from %d to %d. The height is half the width.", render.MinWidth, render.MaxWidth))
		verbose = fs.Bool("v", false, "Print the image size and timings to standard error.")
	)
	return &command{
		name:    "render",
		summary: "yaee render reads a datafile or a world directory and writes an image of one kind of its data.",
		notes: fmt.Sprintf(`The image is drawn from the datafile alone. -in may be a datafile or a
world directory; for a world directory the base role is read. It is an
equirectangular map: north is up, longitude 0 is the vertical line through
the middle, east is to the right, and the left and right edges are
longitude 180. Each pixel has the colour of the sample nearest to its
centre.

-kind elevation colours by the "elevation" attribute, with sea level at
0 km:
  below 0   blue, from (150, 200, 235) at sea level to (8, 24, 80) at
            %g km and below
  0 and up  from green (200, 220, 150) at sea level to brown
            (90, 50, 20) at %g km and above
  not a number   magenta (255, 0, 255)

-kind plates colours by the "plate" attribute. Each plate has one
colour; plates close in number have very different hues. A pixel is
black where the pixel to its right or below it is on a different plate,
so black lines trace the plate boundaries.

-kind crust colours by the "crust_type" attribute: oceanic crust is
blue (40, 90, 160) and continental crust is tan (190, 170, 110).

-kind age colours oceanic crust by the "oceanic_age" attribute, and
continental crust grey (200, 200, 200). The colour runs in straight
lines from red (215, 48, 39) at 0 My through yellow (254, 224, 139) at
62.5 My, green (120, 198, 121) at 125 My, and blue (49, 130, 189) at
187.5 My to violet (48, 24, 96) at 250 My and above. Crust is youngest
on the ridges where it formed.

-kind orogeny colours by the "orogeny_type" and "orogeny_age"
attributes. Where the type is 0 (none), oceanic crust is pale blue
(200, 215, 230) and continental crust pale grey (225, 225, 225). Type 1
(Andean: raised by subduction) runs in a straight line from dark red
(165, 15, 21) at 0 My to pale red (252, 187, 161) at 250 My and above.
Type 2 (Himalayan: raised by continental collision) runs from dark
violet (63, 0, 125) at 0 My to pale violet (188, 189, 220) at 250 My
and above. The most recent mountain building is the darkest.

-kind rock colours by the "crust_type" and "rock_type" attributes.
Oceanic crust, which is always igneous, is slate blue (70, 85, 110).
Continental crust is red (200, 60, 45) where igneous, violet
(120, 70, 170) where metamorphic, and sand (230, 205, 140) where
sedimentary. Any other combination is magenta (255, 0, 255).

A datafile without the attribute a kind needs is an error.

-attribute NAME draws that per-sample attribute instead of -kind. It must
be float64 with one component, and it is coloured as a height in km with
the same scale as -kind elevation. Use it for a field a later stage added,
such as the erosion module's "eroded_elevation":
  yaee render -in tmp/eroded.yaee -attribute eroded_elevation -out tmp/eroded.png

The same datafile and width give the same PNG, byte for byte.

Example:
  yaee render -in tmp/world.yaee -out tmp/world.png
`, render.DeepestOcean, render.HighestLand),
		flags: fs,
		run: func(ctx context.Context, stdout, stderr io.Writer) error {
			if *inPath == "" || *outPath == "" {
				return usageError{"-in and -out are both required"}
			}
			start := time.Now()
			world, err := readWorld(*inPath)
			if err != nil {
				return err
			}
			read := time.Now()
			var img *image.NRGBA
			if *attr != "" {
				img, err = render.Attribute(world, *attr, *width)
			} else {
				draw, ok := kinds[*kind]
				if !ok {
					return usageError{fmt.Sprintf("unknown -kind %q; it must be one of %s", *kind, kindNames())}
				}
				img, err = draw(world, *width)
			}
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			drawn := time.Now()
			size, err := writeFile(*outPath, func(w io.Writer) error { return render.WritePNG(w, img) })
			if err != nil {
				return err
			}
			if *verbose {
				fmt.Fprintf(stderr, "%s: %dx%d pixels, %d bytes; datafile read in %.2fs, drawn in %.2fs, written in %.2fs\n",
					*outPath, *width, *width/2, size,
					read.Sub(start).Seconds(), drawn.Sub(read).Seconds(), time.Since(drawn).Seconds())
			}
			return nil
		},
	}
}

// sanitizeName makes a file name from an attribute or world name.
func sanitizeName(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			return r
		}
		return '_'
	}, name)
}

// worldName is a world file's base name without its extension, sanitized.
func worldName(path string) string {
	return sanitizeName(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
}

// resolveWorldPath accepts a datafile path or a world directory and returns
// the datafile path to read. For a world directory it resolves the base role.
func resolveWorldPath(path string) (string, error) {
	info, err := os.Stat(path)
	if (err == nil && info.IsDir()) || worlddir.IsWorldDir(path) {
		resolved, err := worlddir.Resolve(path, worlddir.RoleBase)
		if err != nil {
			return "", fmt.Errorf("%s: %w", path, err)
		}
		return resolved, nil
	}
	return path, nil
}

// readWorld reads one datafile, or the base role of a world directory.
func readWorld(path string) (*yaee.World, error) {
	resolved, err := resolveWorldPath(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(resolved)
	if err != nil {
		if resolved != path {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		return nil, err
	}
	defer f.Close()
	w, err := yaee.Read(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return w, nil
}

func diffCommand() *command {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	var against repeatable
	var (
		inPath  = fs.String("in", "", "Read the base world from this datafile `file`, or from the base role of this world directory. Required.")
		attr    = fs.String("attribute", "", "Difference this per-sample float64 `name` attribute. Required.")
		attr2   = fs.String("attribute2", "", "Subtract this `name` attribute of the same file instead. Only without -against; defaults to -attribute.")
		outPath = fs.String("out", "", "Write the PNG images to this `directory`. Required.")
		clamp   = fs.Float64("clamp", 0, "Colour limit in km; 0 uses the largest absolute difference.")
		width   = fs.Int("width", 2048, fmt.Sprintf("Width of each image in `pixels`: an even number from %d to %d. The height is half the width.", render.MinWidth, render.MaxWidth))
	)
	fs.Var(&against, "against", "Compare against the world in this `file` or world directory; repeatable. Each image is this world minus the base.")
	return &command{
		name:    "diff",
		summary: "yaee diff reads one or more datafiles or world directories and writes images of their differences.",
		notes: `-in and each -against may be a datafile or a world directory; for a world
directory the base role is read.

Every image is drawn from the base world alone: each -against world must
have the same samples and triangulation as -in, or the command fails. This
is checked, not assumed, so worlds made with different settings cannot be
compared by accident.

Without -against, the difference is attribute minus attribute2 within -in.
With -against, each image is the -against world's attribute minus the base
world's, so a positive value means the compared world is higher.

-out is a directory, created if it does not exist. Each image is named for
what it compares:
  <attribute>-minus-<attribute2>.png
  <against file>-minus-<base file>-<attribute>.png

The colour is diverging, symmetric about 0: neutral grey at 0, blue toward
the negative limit, and warm brown toward the positive one. -clamp fixes the
limit in km; 0 uses the largest absolute difference. A line on standard
error gives each image's minimum, maximum, mean, limit, and the share of
samples beyond the limit.

Example:
  yaee diff -in tmp/tune25.yaee -attribute eroded_elevation -attribute2 elevation -out tmp/diffs
  yaee diff -in tmp/tune25.yaee -against tmp/tune25-nouplift.yaee -attribute eroded_elevation -out tmp/diffs
`,
		flags: fs,
		run: func(ctx context.Context, stdout, stderr io.Writer) error {
			if *inPath == "" || *attr == "" || *outPath == "" {
				return usageError{"-in, -attribute, and -out are all required"}
			}
			base, err := readWorld(*inPath)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(*outPath, 0o755); err != nil {
				return err
			}

			type job struct {
				file         string
				a, b         *yaee.World
				nameA, nameB string
			}
			var jobs []job
			if len(against) == 0 {
				nameB := *attr2
				if nameB == "" {
					nameB = *attr
				}
				if nameB == *attr {
					return usageError{"-attribute and -attribute2 must differ"}
				}
				jobs = append(jobs, job{
					file: fmt.Sprintf("%s-minus-%s.png", sanitizeName(*attr), sanitizeName(nameB)),
					a:    base, b: base, nameA: *attr, nameB: nameB,
				})
			} else {
				if *attr2 != "" {
					return usageError{"-attribute2 is only for comparing two attributes of one file"}
				}
				for _, path := range against {
					other, err := readWorld(path)
					if err != nil {
						return err
					}
					jobs = append(jobs, job{
						file: fmt.Sprintf("%s-minus-%s-%s.png", worldName(path), worldName(*inPath), sanitizeName(*attr)),
						a:    other, b: base, nameA: *attr, nameB: *attr,
					})
				}
			}
			for _, j := range jobs {
				if err := ctx.Err(); err != nil {
					return err
				}
				img, stats, err := render.Difference(j.a, j.b, j.nameA, j.nameB, *width, *clamp)
				if err != nil {
					return fmt.Errorf("%s: %w", j.file, err)
				}
				path := filepath.Join(*outPath, j.file)
				if _, err := writeFile(path, func(w io.Writer) error { return render.WritePNG(w, img) }); err != nil {
					return err
				}
				fmt.Fprintf(stderr, "%s: min %g km, max %g km, mean %g km, limit %g km, %.1f%% saturated\n",
					path, stats.Min, stats.Max, stats.Mean, stats.Limit, stats.Saturated*100)
			}
			return nil
		},
	}
}

func statsCommand() *command {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	inPath := fs.String("in", "", "Read the world from this datafile `file`, or from the base role of this world directory. Required.")
	return &command{
		name:    "stats",
		summary: "yaee stats reads a datafile or a world directory and prints measurements of its world as JSON.",
		notes: fmt.Sprintf(`The measurements are made from the datafile alone. -in may be a datafile or a
world directory; for a world directory the base role is read. The datafile
must have the attributes plate, crust_type, elevation, oceanic_age, and
orogeny_type; without one of them the command fails.

Standard output is one JSON object, indented by two spaces and ended by
a newline. The same datafile gives the same bytes. Numbers are written
with the fewest digits that give the same 64-bit value back.

The area of a sample is one third of the area of every triangle that
has the sample as a corner, so the areas of all samples sum to the area
of the sphere. Every fraction is a share of the sphere's area, not of
the number of samples. Two samples are neighbours when some triangle has
both as corners.

These are the members, in the order they are written. A name with a
"." is a member of the object named before the ".": plates.count is
the member "count" of the object that is the member "plates".

%s
Example:
  yaee stats -in tmp/world.yaee
`, stats.Help()),
		flags: fs,
		run: func(ctx context.Context, stdout, stderr io.Writer) error {
			if *inPath == "" {
				return usageError{"-in is required"}
			}
			world, err := readWorld(*inPath)
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			s, err := stats.Measure(world)
			if err != nil {
				return fmt.Errorf("%s: %w", *inPath, err)
			}
			data, err := json.MarshalIndent(s, "", "  ")
			if err != nil {
				return err
			}
			_, err = stdout.Write(append(data, '\n'))
			return err
		},
	}
}

func worldCommand() *command {
	fs := flag.NewFlagSet("world", flag.ContinueOnError)
	var (
		dir    = fs.String("dir", "", "World directory containing manifest.json. Required.")
		verify = fs.Bool("verify", false, "Verify every listed file's size and SHA-256 and every listed directory.")
	)
	return &command{
		name:    "world",
		summary: "yaee world prints a world directory's manifest JSON and optionally verifies its files.",
		notes: `-dir names the world directory. Its manifest.json is loaded and printed to
standard output as indented JSON (two spaces), ended by a newline.

With -verify, every entry in the manifest is checked before anything is
printed: files must exist with the recorded size and SHA-256, and directories
must be directories. A failed check prints nothing on standard output.

Exit status is 1 when the directory has no valid manifest or verification
fails, and 2 when -dir is missing.

Example:
  yaee world -dir tmp/world
  yaee world -dir tmp/world -verify
`,
		flags: fs,
		run: func(ctx context.Context, stdout, stderr io.Writer) error {
			if *dir == "" {
				return usageError{"-dir is required"}
			}
			m, err := worlddir.Load(*dir)
			if err != nil {
				return err
			}
			if *verify {
				if err := m.Verify(*dir); err != nil {
					return err
				}
			}
			data, err := json.MarshalIndent(m, "", "  ")
			if err != nil {
				return err
			}
			_, err = stdout.Write(append(data, '\n'))
			return err
		},
	}
}

// defaultConfigJSON returns the default Config as indented JSON, each
// line indented by two more spaces and ended by a newline.
func defaultConfigJSON() string {
	data, err := json.MarshalIndent(yaee.DefaultConfig(), "  ", "  ")
	if err != nil {
		panic(err) // a Config is plain data
	}
	return "  " + string(data) + "\n"
}

// kinds maps each value of render's -kind flag to what draws it.
var kinds = map[string]func(*yaee.World, int) (*image.NRGBA, error){
	"age":       render.OceanicAge,
	"crust":     render.CrustType,
	"elevation": render.Elevation,
	"orogeny":   render.Orogeny,
	"plates":    render.Plates,
	"rock":      render.RockType,
}

// kindNames lists the values of -kind, in alphabetical order.
func kindNames() string {
	return strings.Join(slices.Sorted(maps.Keys(kinds)), ", ")
}

func versionCommand() *command {
	return &command{
		name:    "version",
		summary: "yaee version prints the version of the yaee library on one line, such as 1.0.0.",
		notes: `The version is what a datafile records as library_version.
`,
		flags: flag.NewFlagSet("version", flag.ContinueOnError),
		run: func(ctx context.Context, stdout, stderr io.Writer) error {
			_, err := fmt.Fprintln(stdout, yaee.Version().String())
			return err
		},
	}
}

// writeFile creates the file, fills it with write, and returns its
// size. If anything fails it removes the file, so that a failed command
// never leaves a partial one.
func writeFile(path string, write func(io.Writer) error) (size int64, err error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			os.Remove(path)
		}
	}()
	counter := &countingWriter{w: f}
	if err := write(counter); err != nil {
		f.Close()
		return 0, fmt.Errorf("%s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	return counter.n, nil
}

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
