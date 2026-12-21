# Pipeline and handoffs

Written for coding agents.
It maps how a world travels from the tectonic simulation to the viewer and
out to the downstream simulation: which tool makes what, from which input, at
which resolution, and where the files land.
It is a map, not a manual: for a stage's algorithm read its code and plan; for
a file format read its specification.

Scope is `yaee`, `feature-engine`, and `planet-viewer` in this repository, plus
the seam to the sibling `world-sim` repository.
**world-sim is in flux.** This document does not prescribe its commands, flags,
or outputs; `world-sim`'s own documentation is the authority.

## Stages

In this repository:

| Stage | Tool | Input | Output | Resolution it works at |
|-------|------|-------|--------|------------------------|
| Tectonic base world | `yaee generate` (`cmd/yaee`) | a `Config`: seed, radius, sample spacing, duration, time step, model parameters | a yaee datafile, such as `tmp/world-25km-v4.yaee` | one sample per 25 km by default (942,059 samples at Earth radius); the finest base spacing is about 1.28 km, set by `MaxSamples` |
| Pre-erosion features | `fengine pack` (`feature-engine/cmd/fengine`) | a yaee datafile and a layer stack (the default stack, or a `-stack` JSON) | a feature artifact, such as `tmp/artifact.yaee` | queried at any spacing; a query at spacing Δ includes only features whose shortest wavelength is above 2Δ |
| Erosion (YAEE model) | `erode` (`erosion/cmd/erode`) | a yaee datafile | the same world with `eroded_elevation`, `drainage_area`, and `receiver` added | the base world's sample spacing |
| Display and query | `server` (`planet-viewer/server`) | a feature artifact | `PTIL` tiles, `/meta`, `/facts`, `/stack`, and the web front end | tile ground spacing from level and `n`: about 313 km at level 0 with `n=64`, down to about 0.15 km at level 9 with `n=256` |

The commands run from different directories because they are different Go
modules: the root module, `erosion`, `feature-engine`, and `planet-viewer/server`.

The erosion module is a YAEE-side stream-power model. It is separate from the
climate-driven erosion and hydrology that `world-sim` runs with Landlab.

Erosion output is still a yaee datafile, so it composes with the feature stack:
`yaee generate` → `erode` → `fengine pack` → `server`. The viewer's `-height`
chooses the base attribute (such as `eroded_elevation`) and the feature stack
adds its modifiers on top.

A climate field (precipitation, temperature) is an input to erosion, not a
replacement for it. When `world-sim` produces one, store it as per-sample
attributes and let erosion read runoff from them.

The seam to `world-sim`:

| Stage | Project | Takes | Gives | Resolution it works at |
|-------|---------|-------|-------|------------------------|
| Climate | `world-sim`, ExoPlaSim | a yaee datafile (elevation, land mask) | monthly temperature, precipitation, and other climate fields | T21 is about 600 km, T42 about 300 km |
| Erosion and hydrology | `world-sim`, Landlab | terrain and climate | drainage, eroded relief, runoff estimates | the raster it is asked for; finer than the base world where wanted |
| Settlement and history | `world-sim` | terrain, climate, erosion | populations, resources, events, narrative facts | see `world-sim`'s documentation |

The seam today is **the yaee datafile**, whose format `docs/datafile.md`
specifies.
`world-sim` reads it directly; it does not consume feature-engine artifacts.

## What feature-engine provides

- **The artifact** (`FENG` format version 1): the yaee datafile unchanged,
  optionally gzipped, plus the layer stack as JSON. The layout is in
  `feature-engine/artifact.go`'s comment.
- **Query answers at any spacing**: a height modifier and a mask influence for
  any direction on the sphere (`fengine eval`, `fengine mesh`), and tiles of
  them through `planet-viewer`.
- **Mechanical facts**: feature regions with their extent, height range, and
  influence (`/facts` in `planet-viewer`).

Intended, not built yet: named contexts and material fields (shoreline,
shelf, rock type, and the like) exposed for downstream erosion to consume, and
subsurface information (ore distribution, cave presence) as records rather
than height. feature-engine never performs erosion itself; it can only hand
erosion better inputs. See `docs/project-direction.md`. When that interface
exists, it is specified here.

## Canonical paths

All of these are under `tmp/`, which is git-ignored; the names are conventions,
not commitments. Keep using the current ones.

| Path | What it is |
|------|------------|
| `tmp/world-25km-v4.yaee` | The current base world, 25 km spacing |
| `tmp/world-10km-v3.yaee` | A finer base world, 10 km spacing, for comparison |
| `tmp/artifact.yaee` | The packed artifact the viewer loads |
| `tmp/review.html` | The latest `fengine review` page |
| `tmp/stack-*.json` | Named layer stacks |

## Reproduce

From the repository root:

```sh
# 1. The base world. The Config that made it is embedded in the datafile;
#    -config reproduces one exactly, and -write-config prints it.
go run ./cmd/yaee generate -out tmp/world-25km-v4.yaee

# Check or draw the base world.
go run ./cmd/yaee stats -in tmp/world-25km-v4.yaee
go run ./cmd/yaee render -kind elevation -in tmp/world-25km-v4.yaee -out tmp/world-25km-v4.png

# 2. The feature artifact and its review page.
cd feature-engine
go run ./cmd/fengine pack -in ../tmp/world-25km-v4.yaee -out ../tmp/artifact.yaee
go run ./cmd/fengine stats -in ../tmp/world-25km-v4.yaee
go run ./cmd/fengine review -in ../tmp/world-25km-v4.yaee -out ../tmp/review.html

# 3. The viewer.
cd ../planet-viewer/server
go run . -in ../../tmp/artifact.yaee -addr :8080
```

Each of these replaces its output file.
Run `go run ./cmd/yaee help`, `go run ./cmd/fengine` with no command, or
`go run . -h` for every flag.

The review page is optional: generate it only when asked, since
`planet-viewer` covers most inspection.

## Provenance and determinism

- A yaee datafile embeds the `Config` that produced it and the yaee library
  version (`META`; `docs/datafile.md`).
- An artifact embeds the yaee datafile unchanged and the stack JSON.
  It does **not** record the feature-engine version; until it does, keep the
  feature-engine commit with any artifact you keep.
- Keep the stack JSON beside the artifact: the artifact contains it, but a
  stack file is what you tune.
- The same `Config` and seed give identical bytes on one CPU architecture.
  ARM and AMD may differ; never compare bytes across architectures.

## What each stage does not establish

- A yaee sample spacing is not geomorphic truth at that scale; the elevation
  is model output on a mesh.
- A subduction-front record is not a trench; a collision record is not an
  orogen; `PATH` is not a suture. `tectonic-feature-generation-readiness.md`
  is the full account.
- An artifact is a stylized stack of functions, not measured geology.
- The viewer draws a function; it does not measure the world.
- `world-sim` states its own caveats; it treats yaee output as a scenario
  proxy, not verified terrain.

## Keeping this doc true

- Each project updates its own rows in the same commit that changes a
  command, path, or format.
- `world-sim` rows are pointers only; `world-sim` owns them.
- One convention per thing: if a path drifts, fix it here rather than adding
  a second name.
- If this is copied to another repository, this copy is the authority.
