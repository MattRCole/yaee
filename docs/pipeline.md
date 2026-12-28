# Pipeline and handoffs

Written for coding agents.
It maps how a world travels from the tectonic simulation to the viewer and
out to the simulation: which tool makes what, from which input, at
which resolution, and where the files land.
It is a map, not a manual: for a stage's algorithm read its code and plan; for
a file format read its specification.

Scope is `yaee`, `feature-engine`, `erosion`, `weather`, `simulation`, and
`planet-viewer` in this repository.
The built GCM adapter is `weather/` driving PlaSiC; ExoPlaSim is an optional external climate provider.
The project vision is in [docs/vision.md](vision.md).

## Stages

In this repository:

| Stage | Tool | Input | Output | Resolution it works at |
|-------|------|-------|--------|------------------------|
| Tectonic base world | `yaee generate` (`cmd/yaee`) | a `Config`: seed, radius, sample spacing, duration, time step, model parameters | a yaee datafile, such as `tmp/world-25km-v4.yaee` | one sample per 25 km by default (942,059 samples at Earth radius); the finest base spacing is about 1.28 km, set by `MaxSamples` |
| Pre-erosion features | `fengine pack` (`feature-engine/cmd/fengine`) | a yaee datafile and a layer stack (the default stack, or a `-stack` JSON) | a feature artifact, such as `tmp/artifact.yaee` | queried at any spacing; a query at spacing Δ includes only features whose shortest wavelength is above 2Δ |
| Baked features | `fengine bake` (`feature-engine/cmd/fengine`) | a yaee datafile and a layer stack | the same world with the composed surface as `baked_elevation` | one value per sample, at the base world's sample spacing |
| Climate means (GCM) | `weather surface`, `weather run`, `weather attach` (`weather/cmd/weather`) | an eroded or pre-erosion yaee datafile | PlaSiC monthly/annual fields plus compatibility `temperature_c`, `precipitation`, `precipitation_mm_per_year`, and `runoff` attributes | the base world's sample spacing; PlaSiC grid T21/T42/T85/T170 |
| Climate means (fallback) | `erode -climate` (`erosion/cmd/erode`) | a yaee datafile | `temperature_c`, `precipitation`, `rain_shadow`, and `runoff` attributes | the base world's sample spacing |
| Erosion and hydrology | `erode` (`erosion/cmd/erode`) | a yaee datafile, optionally a baked height attribute and climate fields | the same world with `eroded_elevation`, `drainage_area`, `receiver`, per-process fields, and optional `soil_depth`, `sediment_depth`, `erosion_power` | the base world's sample spacing |
| Simulation and history | `simulation run` (`simulation/cmd/simulation`) | a yaee datafile, optionally with erosion, weather, and feature attributes | a simulation artifact (`SIMU` JSON), such as `tmp/sim.json` | coarse substrate cells of `CellDegrees` (default 5°); coarse settlements everywhere, households materialized on demand |
| Display and query | `server` (`planet-viewer/server`) | a feature artifact or a plain yaee datafile | `PTIL` tiles, `/meta`, `/facts`, `/stack`, and the web front end | tile ground spacing from level and `n`: about 313 km at level 0 with `n=64`, down to about 0.15 km at level 9 with `n=256` |

The commands run from different directories because they are different Go
modules: the root module, `erosion`, `weather`, `feature-engine`, `simulation`,
and `planet-viewer/server`.

The erosion module is a YAEE-side stream-power model.
A climate field (precipitation, temperature, runoff) is an input to erosion, not
a replacement for it.
`weather/` writes PlaSiC fields as per-sample attributes; the analytic
`erode -climate` model is the fallback; `erode` reads runoff from either.
An external GCM can replace them behind the same attributes.

Erosion output is still a yaee datafile, so it composes with the feature stack.
Two orders are supported:
- erosion after features: `yaee generate` → `fengine bake` → `erode` → `server`;
- features after erosion (live composition): `yaee generate` → `erode` → `fengine pack` → `server`.

The viewer's `-height` chooses the base attribute (such as `eroded_elevation`),
and the feature stack adds its modifiers on top.

## Climate and weather

`weather/` is the built PlaSiC adapter: `weather surface` writes PlaSiC cold-start
surface files, `weather run` runs PlaSiC, and `weather attach` attaches the final
complete calendar year of PlaSiC output to a yaee world as attributes.
See [weather/README.md](../weather/README.md) for the commands and the attribute list.

The target climate flow is a quick/slab-ocean PlaSiC run to get a GCM artifact,
erosion with that runoff, then a 3D-ocean PlaSiC run warm-started from the first
run's final year.
That two-pass flow is still being completed.
`erosion -climate` is the deterministic analytic fallback.

ExoPlaSim can also supply monthly temperature, precipitation, and winds at T21
(about 600 km) or T42 (about 300 km) for a yaee datafile's elevation and land
mask.
Its output belongs behind the same per-sample attributes, so erosion and the
simulation do not care which produced them.

The seam today is **the yaee datafile**, whose format `docs/datafile.md`
specifies.

## What feature-engine provides

- **The artifact** (`FENG` format version 1): the yaee datafile unchanged,
  optionally gzipped, plus the layer stack as JSON. The layout is in
  `feature-engine/artifact.go`'s comment.
- **Query answers at any spacing**: a height modifier and a mask influence for
  any direction on the sphere (`fengine eval`, `fengine mesh`), and tiles of
  them through `planet-viewer`.
- **Mechanical facts**: feature regions with their extent, height range, and
  influence (`/facts` in `planet-viewer`).
- **Oracle and potentials**: point, depth-series, and region queries for facts
  and potentials such as ore and cave favourability (`fengine oracle`,
  `fengine regions`, `fengine potentials`; the contract is in
  `feature-engine/docs/oracle-contract.md`).

Intended, not built yet: named contexts and material fields (shoreline,
shelf, rock type, and the like) exposed for downstream erosion to consume.
feature-engine never performs erosion itself; it can only hand erosion better
inputs. See `docs/project-direction.md`. When that interface exists, it is
specified here.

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
go run ./cmd/fengine bake -in ../tmp/world-25km-v4.yaee -out ../tmp/baked.yaee

# 3. Erode the world, with or without the baked features.
cd ../erosion
go run ./cmd/erode -in ../tmp/baked.yaee -height-attribute baked_elevation \
  -out ../tmp/eroded.yaee -steps 40 -dt 5 -k 0.001 -climate -diffusion 10

# 4. The viewer.
cd ../planet-viewer/server
go run . -in ../../tmp/artifact.yaee -height eroded_elevation -addr :8080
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
- An erosion run is a stream-power and transport model on a sample mesh, not a
  hydrological measurement.
- The viewer draws a function; it does not measure the world.

## Keeping this doc true

- Each project updates its own rows in the same commit that changes a
  command, path, or format.
- One convention per thing: if a path drifts, fix it here rather than adding
  a second name.
- If this is copied to another repository, this copy is the authority.
