// SPDX-License-Identifier: AGPL-3.0-or-later

// Command fengine develops and checks the feature engine.
//
// Usage:
//
//	fengine layers
//	fengine eval -in world.yaee -lat 10 -lon 20 [-depth 0] [-spacing 0]
//	fengine render -in world.yaee -out features.png [-split]
//	fengine stats -in world.yaee
//	fengine diff -in world.yaee -a stack-a.json -b stack-b.json -out diff.png
//	fengine preset -in world.yaee -name NAME [-description TEXT] -out preset.json
//	fengine pack -in world.yaee -out artifact.yaee [-store]
//	fengine pack [-in world.yaee|WORLD_DIR] -world DIR [-store]
//	fengine bake -in world.yaee -out baked.yaee [-base elevation] [-attribute baked_elevation]
//	fengine bake [-in world.yaee|WORLD_DIR] -world DIR [-base elevation] [-attribute baked_elevation]
//	fengine mesh [-in artifact.yaee] [-lat0 -90 -lon0 -180 -lat1 90 -lon1 180] [-step 1] [-lod 0] [-format csv|obj] [-out file]
//	fengine oracle -in world.yaee -lat 10 -lon 20 [-depth 0] [-depth-to 10 -step 2] [-spacing 0] [-class name]
//	fengine regions -in world.yaee -class karst [-threshold 0.5] [-spacing 0] [-depth 0]
//	fengine potentials -in world.yaee [-spacing 0] [-threshold 0.5] [-depths 0,2,5] [-out file]
//
// Every command that builds a stack accepts -stack or -preset, and -param,
// -weight, and -disable. mesh and pack accept them too; mesh uses the
// artifact's stack when neither -stack nor -preset is given.
//
// Every -in flag accepts either a yaee datafile or a world directory; a world
// directory resolves the base role from its manifest.json. pack and bake
// accept -world DIR to write into a world directory instead of -out.
package main

import (
	"fmt"
	"math"
	"os"

	"github.com/mattrcole/yaee"
	"github.com/mattrcole/yaee/feature-engine"
	_ "github.com/mattrcole/yaee/feature-engine/layers"
	"github.com/mattrcole/yaee/internal/worlddir"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "layers":
		for _, name := range fengine.Types() {
			fmt.Println(name)
		}
	case "eval":
		evalCommand(os.Args[2:])
	case "render":
		renderCommand(os.Args[2:])
	case "stats":
		statsCommand(os.Args[2:])
	case "diff":
		diffCommand(os.Args[2:])
	case "preset":
		presetCommand(os.Args[2:])
	case "pack":
		packCommand(os.Args[2:])
	case "bake":
		bakeCommand(os.Args[2:])
	case "mesh":
		meshCommand(os.Args[2:])
	case "oracle":
		oracleCommand(os.Args[2:])
	case "regions":
		regionsCommand(os.Args[2:])
	case "potentials":
		potentialsCommand(os.Args[2:])
	case "review":
		reviewCommand(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "fengine: unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `fengine builds a feature stack over a yaee world.

Usage:
  fengine layers
  fengine eval -in world.yaee -lat 10 -lon 20 [-depth 0] [-spacing 0]
  fengine render -in world.yaee -out features.png [-split]
  fengine stats -in world.yaee
  fengine diff -in world.yaee -a stack-a.json -b stack-b.json -out diff.png
  fengine preset -in world.yaee -name NAME [-description TEXT] -out preset.json
  fengine review -in world.yaee -out review.html
  fengine pack -in world.yaee -out artifact.yaee [-store]
  fengine pack [-in world.yaee|WORLD_DIR] -world DIR [-store]
  fengine bake -in world.yaee -out baked.yaee [-base elevation] [-attribute baked_elevation]
  fengine bake [-in world.yaee|WORLD_DIR] -world DIR [-base elevation] [-attribute baked_elevation]
  fengine mesh [-in artifact.yaee] [-lat0 -90 -lon0 -180 -lat1 90 -lon1 180] [-step 1] [-lod 0] [-format csv|obj] [-out file]
  fengine oracle -in world.yaee -lat 10 -lon 20 [-depth 0] [-depth-to 10 -step 2] [-spacing 0] [-class name]
  fengine regions -in world.yaee -class karst [-threshold 0.5] [-spacing 0] [-depth 0]
  fengine potentials -in world.yaee [-spacing 0] [-threshold 0.5] [-depths 0,2,5] [-out file]

layers lists the registered feature types. eval prints the composed height
modifier at one latitude and longitude as JSON. render draws the modifier as an
equirectangular image: warm colours raise, cool colours lower. With -split it
also writes one image per layer. stats prints per-layer coverage and strength.
diff draws the change from stack A to stack B. preset writes the effective
stack as a named, described preset. review writes a self-contained HTML page
with context maps, intensity sweeps, globe views, and stats.
pack writes one artifact: a world datafile and a layer stack, the world
gzipped unless -store. With -world DIR, pack writes the stack to
DIR/features/stack.json and registers the feature-stack role in DIR/manifest.json.
bake evaluates the stack at every sample and writes the world with
the composed surface as an attribute. With -world DIR, bake writes
DIR/features/baked.yaee and registers the baked-world role. With -world, the
input world is -in when given, otherwise the directory's base role; -out and
-world cannot both be given.
Every -in flag accepts a yaee datafile or a world directory (reading its base role). mesh samples a latitude/longitude box of that artifact
and writes the surface as csv vertices or an obj mesh; with no -in it uses the
artifact embedded at build time (-tags fengine_embedded). oracle prints the
information records at a point, or one set per depth step. regions prints the
connected regions of one potential class above a threshold.

Every command that builds a stack accepts:
  -stack file.json    layer stack to use instead of the built-in default
  -preset file.json   named preset whose layers replace -stack; -stack and
                      -preset cannot both be given
  -param type.name=v  set one layer parameter (repeatable)
  -weight type=v      set one layer weight (repeatable)
  -disable type       leave one layer out (repeatable)

A preset is one JSON object:
  {"name": "...", "description": "...", "layers": [ ...Layer objects... ]}
"layers" is the same array a -stack file holds. "name" and "description" are
metadata for people: they do not affect generation.
`)
}

func loadWorld(path string) *yaee.World {
	resolved, err := resolveWorldInput(path)
	if err != nil {
		fail(err)
	}
	f, err := os.Open(resolved)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	w, err := yaee.Read(f)
	if err != nil {
		fail(err)
	}
	return w
}

// resolveWorldInput returns the file a world input names: for a world
// directory, the path of its base role; otherwise path unchanged.
func resolveWorldInput(path string) (string, error) {
	if worlddir.IsWorldDir(path) {
		return worlddir.Resolve(path, worlddir.RoleBase)
	}
	return path, nil
}

func loadEnv(w *yaee.World) *fengine.Env {
	env, err := fengine.NewEnv(w)
	if err != nil {
		fail(err)
	}
	return env
}

// direction returns the unit vector at the latitude and longitude, in degrees:
// +z is the north pole, longitude 0 is +x, and east is +y.
func direction(lat, lon float64) [3]float64 {
	phi, lambda := lat*math.Pi/180, lon*math.Pi/180
	c := math.Cos(phi)
	return [3]float64{c * math.Cos(lambda), c * math.Sin(lambda), math.Sin(phi)}
}

// finite fails on a NaN or infinite angle, which would reach the locator as an
// invalid direction.
func finite(name string, value float64) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		fail(fmt.Errorf("%s must be a finite number, got %v", name, value))
	}
}

// multiFlag collects the values of a repeated flag.
type multiFlag []string

func (m *multiFlag) String() string { return fmt.Sprint([]string(*m)) }

func (m *multiFlag) Set(value string) error {
	*m = append(*m, value)
	return nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "fengine:", err)
	os.Exit(1)
}
