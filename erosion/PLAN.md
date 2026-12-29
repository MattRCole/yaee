# erosion module plan

Scope: the erosion module, `github.com/mattrcole/yaee/erosion`. It reads a yaee
datafile, routes water over the world's samples, erodes the land, and writes a
new yaee datafile with added attributes. It is not part of the yaee generator's
public API and never changes the generator's output.

This plan takes over the erosion work that `../PLAN.md` milestone 12 outlined,
now that erosion is its own module.

## Research

- Landlab 2.12 documentation: what Landlab does, component by component, with
  LOD and tiling notes; it is the main reference for our erosion techniques, not
  a runtime dependency.
- [../docs/research/papers/papers.md](../docs/research/papers/papers.md): Cordonnier et al.
  2016 and Tzathas et al. 2024 on stream-power erosion.

## Decisions

| Decision | Answer |
|----------|--------|
| Where erosion lives | A separate Go module in this repository, not a stage of `Generate`. A sibling module cannot be imported by the parent without a cycle. |
| What it consumes and produces | A yaee datafile in, a yaee datafile out. It adds attributes and changes none. |
| Erosion law | Stream power, `dz/dt = u − K A^m S^n`, with `n = 1`. With `n = 1` the implicit step is one downstream-to-upstream sweep. |
| Routing | Steepest descent over the sample triangulation, with depressions resolved by a priority flood from sea level. Every land sample drains to the sea; on a world with no sea sample, the lowest sample is the outlet. |
| Drainage area | The mean sample area, `4πR²/N`, times the number of upstream samples. The samples are evenly spread, so this is a documented approximation, not the exact Voronoi area. |
| Solver | The Braun–Willett recurrence from the implicit backward-Euler step, not an explicit update. |
| Uplift | A parameter. The default is 0: the stage wears down the relief the tectonic simulation built. |

## Milestones

### 1. Routing

Mesh adjacency from `SMPL`/`TRIS` as a compressed sparse graph, with great-circle
edge lengths. Priority flood from sea level. Receiver, topological order, and
drainage area.

Done when:

- Neighbours are unique and symmetric, and every sample has at least three.
- Every receiver chain ends at a base-level sample with no cycle, on a generated
  world and on a hand-built graph with a pit.
- Drainage area is conserved: the outlets together hold the whole sphere's area.
- A test uses the smallest mesh that shows the behaviour.

### 2. Stream-power incision

The implicit `n = 1` recurrence, with uplift, iterated over a requested time.

Done when:

- One step on a four-sample chain matches the hand-computed recurrence.
- With `K = 0` and uplift 0, elevation is unchanged.
- With uplift 0, land decays toward sea level and never crosses it.
- No step reverses a slope.
- The same law at two sample spacings gives the same profile within a stated
  tolerance.

### 3. Command and datafile output

`cmd/erode` reads a datafile, runs the module, and writes the augmented datafile.
The new attributes are `eroded_elevation`, `drainage_area`, and `receiver`.

Done when:

- The output reads back with `yaee.Read`, and every attribute written before the
  module is byte-identical.
- A re-run replaces the three attributes instead of duplicating them.
- `-h` lists every flag and default.

### 4. Hillslope transport and material

Linear and depth-dependent hillslope diffusion, a soil-depth state, and
erodibility by `rock_type`.

**Done** for linear diffusion (`Hillslope`), depth-dependent transport with
soil production (`SoilHillslope`, writing an optional `soil_depth`), and
erodibility by `rock_type` (`Params.RockFactors`).

### 5. Handoff and composition

Erosion output is composed with the feature stack, not shown alone: the
pipeline is yaee → erode → feature-engine pack → planet-viewer, and the viewer
draws a chosen base attribute (the eroded surface) with the feature modifiers
on top. The artifact shape is decided with
[planet-viewer](../planet-viewer/PLAN.md).

Done when:

- An eroded world packs as a feature artifact, and the viewer serves a tile that
  is the eroded base plus the feature modifiers. **Partly done**: `fengine bake`
  writes the composed feature surface as an attribute, and erosion's
  `-height-attribute` erodes it. On a 100 km world the baked modifier (−1.96 to
  5.34 km, mean 0.70) survived erosion: the post-erosion difference from the
  plain base was −1.59 to 7.97 km, mean 0.78. The packed viewer artifact remains.
- The base attribute is selectable at the server, not baked into the artifact.
  **Done**: `-height`.

### 6. Climate forcing

Precipitation and temperature are per-sample inputs, not a climate model
dependency. A climate field (from the analytic model in this module, or from a
GCM such as PlaSiC in `weather/`, ExoPlaSim, or PLASIM) is stored as attributes;
erosion uses runoff as discharge and temperature where a process needs it.
Within one erosion run, coupling is one-way only: climate changes erosion, not the reverse.

Done when:

- A per-sample runoff (or precipitation) attribute multiplies drainage area in
  the stream-power step, with 1 as the default when it is absent. **Done**: `Params.RunoffAttribute` and `StreamPower.Runoff`.
- A test shows that doubling runoff multiplies incision by 2^m at fixed area
  and slope (about 1.41 at m = 0.5), not that it doubles it. **Done**: `TestStreamPowerRunoff` and `TestRunRunoffAllOne`.
- The datafile documents the attribute, and the viewer can display it. **Open.**

The analytic fallback is built: `AnalyticClimate` with `ClimateParams`
writes `temperature_c`, `precipitation`, `runoff`, and `rain_shadow`, and
`erode -climate` feeds the runoff to erosion. It is a deliberately simple model
- latitude bands, coastal moisture, orographic rain and rain shadow - tunable
and deterministic. The built GCM adapter is `weather/`, which drives PlaSiC and
can downscale its climate grid onto the erosion domain (`climate-downscaled`);
`erode -world` uses that per-node runoff when the artifact matches the domain;
the target flow is a quick/slab PlaSiC run, erosion with its runoff, then a
3D-ocean PlaSiC run warm-started from the first run's final year (still being
completed). ExoPlaSim or PLASIM can also replace the climate behind the same
attributes.

### 7. Process attribution

Each erosion process is its own field, never one packed class byte:
`fluvial_erosion_km`, `hillslope_change_km`, `soil_change_km`, and
`sediment_depth`. Weather is the same: `temperature_c`, `precipitation`,
`runoff`, and `rain_shadow` are separate attributes, so each can be shown with
its own colour or ramp.

Done when:

- The per-process fields sum to the net surface change: elevation − eroded
  elevation = −fluvial + sediment + hillslope + soil. A test checks it.
- Every field is a single-component float64, so the viewer's field channel can
  show it.
- Depression filling is reported as two single-component float64 attributes in
  km: `filled_elevation` (the elevation with depressions filled) and
  `lake_depth` (`max(0, filled_elevation − eroded_elevation)`), 0 outside a
  depression.

This is the erosion-side seam only. Climate is owned by this repository too:
`weather/` for PlaSiC GCM output, the analytic climate here as fallback, and
the planned `simulation` module for history and weather events.

## Tuning notes (2026-12-21)

Measured on seed 7 at 100 km spacing: a 250 My tectonic world, then 100 erosion
steps of 2 My through `erode`. Land fraction is the share of samples above sea
level; the median is over land that remains.

| Parameters | Land fraction | Mean elevation change | Median land after |
|---|---|---|---|
| K = 1e-4, no diffusion | 0.241 → 0.235 | −0.010 km | 0.56 km |
| K = 1e-3, no diffusion | 0.241 → 0.184 | −0.066 km | 0.47 km |
| K = 1e-3, diffusion 10 | 0.241 → 0.156 | −0.038 km | 0.43 km |
| K = 1e-3, diffusion 10, uplift 0.01 | 0.241 → 0.219 | +0.353 km | 2.06 km |

What they say:

- Tectonic land is low, with a median under 1 km, so erosion without uplift
  floods it quickly.
- Diffusion at 10 km²/My over 200 My smooths across several 100 km samples.
  When diffusion is on, use a lower K than without it.
- An uplift near the tectonic median, 0.01 km/My, keeps the coast but raises
  the interior to about 2 km. If tectonic uplift is wired in, scale it down or
  apply it only where the tectonic stage recorded it.
- The command defaults stay K = 0.001 and no diffusion: a visible carve
  without uplift. A visual review is still needed to tune the look.

### 8. Tectonic uplift

Uplift from the world's own record: `-uplift-attribute` names a per-sample
field, scaled by `-uplift-scale`, used in place of the uniform uplift.
**Done.** The stored `uplift` is the last tectonic step's subduction rate, so
using it assumes that rate persists; the scale is there to temper that.

### 9. Off-grid continental erosion (2026-12-28)

Erosion is coupled to yaee's tectonic sample mesh only by its adapter, not by
its physics. The goal is to let erosion run on any spherical triangulation,
and to build a continental domain at an arbitrary spacing from a yaee world,
so erosion detail is no longer capped by `Config.SampleSpacing` and the
25 km `TRIS` mesh.

Decisions:

| Decision | Answer |
|---|---|
| Core interface | `erosion.RunOnMesh(ctx, mesh, z, outlets, Inputs, Params)` runs the existing laws on any `erosion.Mesh`. `Inputs` holds optional per-node `RockFactor`, `Runoff`, `Uplift`, and `Soil`. |
| Existing API | `erosion.Run(ctx, world, params)` stays the yaee adapter and must produce exactly the same output as before. It builds the world mesh, reads attributes, and calls `RunOnMesh`. |
| Areas on an arbitrary mesh | `NewMeshFromTriangles(positions, triangles, radiusKm)` computes each node's area as one third of the spherical area of every incident triangle. `NewMesh(world)` keeps its existing uniform mean area so existing outputs do not change. |
| Outlets | `RunOnMesh` takes an explicit `outlets []bool`; a node is also an outlet while its elevation is at or below 0. `Run` passes nil and keeps the old `z <= 0` rule. |
| Domain construction | `BuildContinentDomain(world, spacingKm, params)` creates a spherical triangulation independent of the world mesh: a Fibonacci candidate lattice at `spacingKm` filtered to the height attribute above 0, the `PATH` shoreline resampled at `spacingKm` as zero-elevation coast outlets, and a sparse ocean point set so the triangulation covers the sphere. Continuous scalar inputs are interpolated at the domain points through `yaee.Locator`; `rock_type` and other categorical fields use the nearest sample. Delaunay comes from `sphere.Triangulate`. |
| Mesh jitter | Candidate lattice points are displaced on the tangent plane by a uniform random offset of at most `DomainOptions.JitterFraction` times `SpacingKm`, drawn deterministically from a PCG stream seeded by `w.Config.Seed XOR DomainOptions.Seed`. `BuildContinentDomain` uses `DefaultDomainJitterFraction` (0.25); `DomainOptions.JitterFraction` 0 keeps the exact Fibonacci lattice. CLI flags are `-domain-jitter` and `-domain-seed`. `Domain.JitterFraction` and `Domain.JitterSeed` record the result, and `domain.json` stores them as `jitter_fraction` and `jitter_seed`. |
| Coast buffer | `DomainOptions.CoastBufferKm` (CLI `-domain-buffer`, default 50 km; 0 disables) keeps candidate ocean nodes within that great-circle distance of the shoreline as dense outlet nodes. `Domain.CoastBuffer` and `coast_buffer` in the domain artifact mark them; `coast_buffer_km` records the width. This avoids a hard mesh cut at the coast without letting stream power incise the sea floor. |
| Domain result | `Domain` holds the positions, triangles, mesh, initial height, outlets, coast buffer, jitter fraction and seed, and sampled inputs. `Domain.Run(ctx, params)` calls `RunOnMesh` and returns the result on the domain mesh. |
| Compatibility output | `Domain.ResampleToWorld(world, result)` interpolates the continuous fields back onto the world samples, leaves sea samples at their tectonic height, and recomputes `receiver`/`drainage_area` by routing on the world mesh so existing consumers get a valid sample-indexed `Result`. |
| Command | `erode -domain-spacing <km>` builds a continental domain at that spacing and runs erosion on it; 0 keeps the current world-mesh behavior. Output is written through the compatibility resampling so the yaee datafile remains readable by existing tools. |

Work split:

- **Core mesh and run** (`erosion/mesh.go`, `erosion/erosion.go`): `NewMeshFromTriangles`, `Inputs`, `RunOnMesh`, refactor `Run` to call it, tests in `erosion/run_on_mesh_test.go`.
- **Domain builder** (`erosion/domain.go`): `Domain`, `BuildContinentDomain`, `Domain.Run`, `Domain.ResampleToWorld`, tests in `erosion/domain_test.go`.
- **Command and docs** (`erosion/cmd/erode/main.go`, `erosion/README.md`): `-domain-spacing`, help text, runnable example, and the documented behavior of resampled outputs.

Done when:

- `go test ./...` and `go vet ./...` pass in `erosion/`.
- `RunOnMesh` on the world mesh with the same inputs reproduces `Run` exactly.
- A continent domain at a chosen spacing runs erosion, with real spherical node areas, explicit coast outlets, valid receiver chains, and conserved total area.
- A resolution test runs the same synthetic continent at two spacings and shows the erosion result converges to the same qualitative profile/median within a stated tolerance, rather than depending on the world's 25 km spacing.
- `erode -domain-spacing` produces a valid yaee datafile readable by `yaee.Read`, with eroded fields updated on land and sea samples unchanged.
