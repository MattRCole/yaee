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
The world directory format that packages a world's stage outputs is in
[docs/world-directory.md](world-directory.md).

## Stages

In this repository:

| Stage | Tool | Input | Output | Resolution it works at |
|-------|------|-------|--------|------------------------|
| Tectonic base world | `yaee generate` (`cmd/yaee`) | a `Config`: seed, radius, sample spacing, duration, time step, model parameters | the `base` role of a world directory (`base/world.yaee`), or a single yaee datafile | one sample per 25 km by default (942,059 samples at Earth radius); the finest base spacing is about 1.28 km, set by `MaxSamples` |
| Pre-erosion features | `fengine pack` (`feature-engine/cmd/fengine`) | a yaee datafile or world directory and a layer stack (the default stack, or a `-stack` JSON) | the `feature-stack` role (`features/stack.json`) in a world directory, or a `FENG` artifact file | queried at any spacing; a query at spacing Δ includes only features whose shortest wavelength is above 2Δ |
| Baked features | `fengine bake` (`feature-engine/cmd/fengine`) | a yaee datafile or world directory and a layer stack | the `baked-world` role (`features/baked.yaee`) in a world directory, or a yaee datafile with `baked_elevation` | one value per sample, at the base world's sample spacing |
| Climate means (GCM) | `weather surface`, `weather run`, `weather attach` (`weather/cmd/weather`) | an eroded or pre-erosion yaee datafile or world directory | `climate-surface` and `climate-monthly` directories, the portable `climate-grid` role (`climate/grid/climate.json`) with monthly `tas`, `pr`, and lowest-level `ua`/`va`, and the `climate-world` role with compatibility `temperature_c`, `precipitation`, `precipitation_mm_per_year`, and `runoff` attributes | PlaSiC grid T21/T42/T85/T170 for native climate; attached attributes at the base world's sample spacing |
| Downscaled climate | `weather downscale` (`weather/cmd/weather`) | a world directory with `climate-grid` and `erosion-domain` roles | the `climate-downscaled` role (`climate/downscaled/climate.json`): monthly `tas` and `pr` and annual `runoff` on the erosion domain's nodes | the erosion domain's node spacing, blended smoothly to the coarse GCM over `-blend-km` inland from the shoreline |
| Climate means (fallback) | `erode -climate` (`erosion/cmd/erode`) | a yaee datafile or world directory | `temperature_c`, `precipitation`, `rain_shadow`, and `runoff` attributes | the base world's sample spacing |
| Erosion and hydrology | `erode` (`erosion/cmd/erode`) | a yaee datafile or world directory, optionally a baked height attribute and climate fields; `-domain-spacing` builds a continental domain at any spacing, evaluating `feature-stack` and `climate-downscaled` (preferred when matching) or `climate-grid` roles at its points when present | the `erosion-world` role with `eroded_elevation`, `drainage_area`, `receiver`, per-process fields and optional `soil_depth`, `sediment_depth`, `erosion_power`; when `-domain-spacing > 0`, the native `erosion-domain` artifact under `erosion/domain/` | the world's sample spacing, or the chosen `-domain-spacing` independent of the tectonic `TRIS` spacing |
| Simulation and history | `simulation run` (`simulation/cmd/simulation`) | a yaee datafile or world directory; a world directory supplies the native `erosion-domain` over `base` when present, and applies `climate-downscaled` when present, otherwise `climate-grid`, over the attached climate | the `simulation` role (`simulation/sim.json`, `SIMU` JSON) | coarse substrate cells of `CellDegrees` (default 5°); coarse settlements everywhere, households materialized on demand |
| Display and query | `server` (`planet-viewer/server`) | a world directory (evaluating native `erosion-domain`, `climate-downscaled`, and `climate-grid` roles when present), a feature artifact, or a plain yaee datafile | `PTIL` tiles, `/meta`, `/facts`, `/stack`, and the web front end | tile ground spacing from level and `n`: about 313 km at level 0 with `n=64`, down to about 0.15 km at level 9 with `n=256`; heights come from the native domain at its own spacing when one is present |

The commands run from different directories because they are different Go
modules: the root module, `erosion`, `weather`, `feature-engine`, `simulation`,
and `planet-viewer/server`.

The erosion module is a YAEE-side stream-power model.
A climate field (precipitation, temperature, runoff) is an input to erosion, not
a replacement for it.
`weather/` writes PlaSiC fields as per-sample attributes; the analytic
`erode -climate` model is the fallback; `erode` reads runoff from either.
An external GCM can replace them behind the same attributes.

Erosion output is a yaee datafile (`erosion/world.yaee` in a world directory, or
`-out` in single-file mode), so it composes with the feature stack. Two orders
are supported:
- erosion after features: `yaee generate` → `fengine bake` → `erode` → `server`;
- features after erosion (live composition): `yaee generate` → `erode` → `fengine pack` → `server`.

With `-domain-spacing`, `erode` also triangulates the continents at that
spacing and writes the native off-grid erosion result to the `erosion-domain`
artifact (`erosion/domain/domain.json` plus flat little-endian arrays), so
erosion detail is not capped by the base world's `TRIS` spacing. The file layout
is specified in [docs/world-directory.md](world-directory.md) section 7.

When a world directory has a `climate-downscaled` role, `erosion`, `simulation`,
and `planet-viewer` prefer it to the coarse `climate-grid`: it carries the GCM
climate evaluated on the erosion domain's nodes with a lapse-rate temperature
correction, wind-driven orographic precipitation, and a smooth blend to the
coarse GCM at the shoreline. The viewer's Surface view samples its monthly
temperature and precipitation directly from the artifact on the erosion domain
at every tile vertex, while still applying the climate attributes to the world
in memory. When only a `climate-grid` role is present, `simulation` and
`planet-viewer` read the native PlaSiC grid directly instead of requiring a
`climate-world` file: simulation applies its annual temperature and
precipitation in memory, and the viewer applies its monthly fields to the world
and samples them from the world samples for the Surface view. The viewer's
`-height` chooses the base attribute (such as
`eroded_elevation`), and the feature stack adds its modifiers on top; for a
world directory with an `erosion-domain` role it defaults to `eroded_elevation`.

## Climate and weather

`weather/` is the built PlaSiC adapter: `weather surface` writes PlaSiC cold-start
surface files, `weather run` runs PlaSiC, `weather attach` attaches the final
complete calendar year of PlaSiC output to a yaee world as attributes, and
`weather downscale` maps the GCM climate grid onto an erosion domain's
high-resolution surface.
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

The single-file seam is **the yaee datafile**, whose format `docs/datafile.md`
specifies. A world directory packages that datafile as the `base` role together
with stage outputs in their native formats; see
[docs/world-directory.md](world-directory.md).

## What feature-engine provides

- **The artifact**: in a world directory, the `feature-stack` role
  (`features/stack.json`) alongside the `base` world; in single-file mode, a
  `FENG` format version 1 file: the yaee datafile unchanged, optionally
  gzipped, plus the layer stack as JSON. The layout is in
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
| `tmp/worlds/seed-1/` | A world directory: `manifest.json`, `base/world.yaee`, and stage outputs such as `features/stack.json`, `erosion/domain/`, `erosion/world.yaee`, `climate/`, and `simulation/sim.json` |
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

The same pipeline with a world directory instead of separate `.yaee` files:

```sh
# 1. Generate into a world directory.
go run ./cmd/yaee generate -seed 1 -world tmp/worlds/seed-1

# 2. Pack the feature stack into the same directory.
cd feature-engine
go run ./cmd/fengine pack -world ../tmp/worlds/seed-1

# 3. Erode on a continental domain independent of the 25 km tectonic mesh.
cd ../erosion
go run ./cmd/erode -world ../tmp/worlds/seed-1 -domain-spacing 12.5 -steps 100

# 4. Run the simulation and write its artifact into the world directory.
cd ../simulation
go run ./cmd/simulation run -world ../tmp/worlds/seed-1 -years 100

# 5. Serve the world directory.
cd ../planet-viewer/server
go run . -in ../../tmp/worlds/seed-1 -addr :8080
```

To include a GCM climate in a world directory, add
`weather attach -world ../tmp/worlds/seed-1 -monthly ../tmp/plasic-climate/monthly`
between erosion and simulation; it writes the native `climate-grid` role. Add
`-write-world` to also write the sample-grid `climate-world` role for
compatibility. Run
`go run ./cmd/yaee world -dir tmp/worlds/seed-1 -verify` to print the manifest
and verify every checksum.

The whole directory pipeline is also wrapped by
[`scripts/build-world.sh`](../scripts/build-world.sh):

```sh
scripts/build-world.sh tmp/worlds/seed-1 --seed 1 --spacing 25 --duration 250 \
  --domain-spacing 12.5 --erosion-steps 100 --simulation-years 100
```

Add `--monthly-dir ../tmp/plasic-climate/monthly` to attach a GCM after erosion.

Each of these replaces its output file (or updates the named role in the
world directory).
Run `go run ./cmd/yaee help`, `go run ./cmd/fengine` with no command, or
`go run . -h` for every flag.

The review page is optional: generate it only when asked, since
`planet-viewer` covers most inspection.

## Provenance and determinism

- A yaee datafile embeds the `Config` that produced it and the yaee library
  version (`META`; `docs/datafile.md`).
- A world directory's `manifest.json` records each output's role, stage,
  format, relative path, size, SHA-256, inputs, and command/version where the
  module has one; its format is in
  [docs/world-directory.md](world-directory.md).
- A single-file `FENG` artifact embeds the yaee datafile unchanged and the
  stack JSON.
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
