# feature-engine plan

How the module grows from a layer catalogue into a queryable world artifact.
`README.md` says what exists today; this file says where it goes.

## Status

The queryable artifact exists: `fengine pack` writes one, `fengine mesh`
samples it, and a tagged build embeds it in the executable. Facts are computed
by the planet-viewer server from the packed stack and served at `/facts`; the
artifact does not carry them yet. The current work is feature detail: each
geological feature set is deepened one vertical slice at a time (see
"Feature detail work").

## Goal

Pack a yaee world and a tuned feature stack into one artifact that answers,
for any direction on the sphere and any level of detail:

- the surface height there, as a modifier on the yaee world, and
- optionally, the facts recorded about that place.

The consumers are other world generators, mainly for fantasy settings. The
artifact is not the yaee datafile and does not change it.

## Representing the world: functions, not meshes

A feature is already a pure continuous function of the query point. The
artifact therefore stores **a way of getting a mesh**, not a mesh:

- the yaee base world, which masks read through interpolation, and
- the layer stack: type, weight, seed, and parameters per layer.

There are no per-LOD meshes and no mip pyramids. The same function is
evaluated at whatever resolution a query asks for.

### LOD is a low-pass filter

The composed field contains detail at every scale. Sampling it coarsely
without filtering aliases, so a query at spacing Δ (km between queried
points) includes only features whose shortest wavelength is above 2Δ. Every
feature and every noise octave declares its shortest wavelength, and the
composer skips the ones below the band. LOD levels then agree by
construction: they are the same truncated sum, not approximations of each
other.

Levels are nested: the bands included at a coarse spacing are a subset of
those included at any finer spacing, so a fine answer is the coarse answer
plus a residual. A client can refine progressively and reuse the coarse part,
and the residual's amplitude bounds what changes on a LOD switch.

Nesting is exact only while a feature is linear in its bands up to its
non-linear steps, such as clamping or `max`. A feature therefore applies its
band filter to its own components before any non-linear step, and the
composer never splits one feature into pieces.

Attenuation is the one exception: it multiplies what came before, so a fine
answer is not the coarse answer plus a residual but the coarse answer
locally scaled down. That is accepted for attenuation only, because it is
what "cut down the uplift" means; every purely additive layer still nests
exactly. Each LOD applies its own attenuation to its own truncated result.

Consequences:

- No seams between levels and no stored level data.
- A query costs what the included features cost; per-feature bounding caps
  and the band filter keep that small.
- "Facts" cannot be read off parameters alone; they are extracted by
  evaluating the field (see Facts).

## Detail limits

Three kinds of detail have three different limits:

| Detail | Limit | At Earth radius |
|--------|-------|-----------------|
| Anything following yaee data (coasts, plates, orogeny, events), through masks | one yaee sample spacing | 25 km by default; about 1.3 km at yaee's maximum sample count, whose datafile would be tens of GB |
| Feature shapes (bowls, rims, cones, ridges), which are analytic | none in principle; practical for landforms | roughly 1 to 10 km |
| Noise roughness | none in principle | below a few km it is decoration, not landform |

So the meaningful floor is set by the base world, and the analytic layers
supply detail below it. Generating yaee context finer than the default is
possible but costs a very large datafile.

## Decisions

Settled:

| Decision | Answer |
|----------|--------|
| Representation | Functions of the query point: base world plus layer records. No stored per-LOD mesh. |
| What LOD means | A low-pass band limit derived from the query spacing; features declare their shortest wavelength. |
| Combining layers | `Add` by default; `Attenuate` (`z ← z × (1 − weight × mask)`) as an explicit mode, applied in stack order. No number range carries a second meaning. |
| Normalized layer output | Every layer declares its characteristic amplitude (`AmplitudeFeature`), and a stack entry's `amplitude_km` scales it without rebuilding the feature. Layers still return km: the shape/amplitude split is relative, not yet dimensionless. |
| Groups | Not now. A child relative to a group's base only when a layer needs reset rather than attenuation. |
| Erosion | Out of scope now. If added, it is a pack-time stage that writes new data, never a query-time step, because its result has no closed form. |
| Facts at query time | Optional: answering the height must not require the facts data. |
| Determinism | A given artifact and query point gives the same answer, bit for bit, on one architecture. |
| Module boundary | A separate module from yaee; it never changes yaee's datafile. |
| Execution strategy | The artifact is semantic: it describes the feature program, not how it is executed. The live stack is the oracle; a baked, table-driven interpreter comes first, and native codegen (Go source or LLVM IR) only if profiling justifies it. No custom IR. |
| Surface authority | yaee supplies state - regions, materials, kinematics, and event records - and fengine owns the surface: height is a cue-driven, band-limited function, independent of yaee's sampled elevation above the base mesh's resolution. The base mesh is a source of constraints, not geometry. Samples carry state; functions carry shape. |
| Tuner and baked product | The tuner edits the live stack in planet-viewer; an accepted stack is baked. They are the same stack in two renderings, not two products. |

Not settled: see Open questions.

## Architecture

### Query

```go
// SpacingKm is the distance between queried points, in km. 0 means the
// finest detail the stack has.
type Query struct {
    P         [3]float64 // unit direction, the same axes as yaee.World.Positions
    SpacingKm float64
}
```

`SpacingKm` rather than an integer level, because the band limit is defined
in km and every layer's scale is in km. A caller that has integer LOD levels
maps them to spacings itself.

### Feature contract

The `Feature` interface gains:

- `ScaleKm() float64`: the shortest wavelength the feature can produce, from
  its parameters. A feature that cannot state one is split into sub-features.
- `Bounds() Cap`: a spherical cap outside which `Influence` is 0. The
  composer uses it to skip features for a query point.

Noise is a spectrum, not one frequency: fractal noise sums octaves, each with
its own wavelength and amplitude, and the band filter includes only the
octaves above the limit. Amplitudes are normalised so that excluding fine
octaves keeps the coarse shape and its amplitude, while finer octaves add
roughness around it.

### Composition

A stack entry combines one feature's modifier with the running value, in
stack order, by one of two explicit operations:

| Mode | Effect |
|------|--------|
| `Add` (default) | `z += weight × DZ` |
| `Attenuate` | `z *= clamp(1 − weight × Influence, 0, 1)` |

`Attenuate` is how a feature cuts down what earlier layers built, such as a
fracture splitting an uplifted border, without knowing their amplitude. The
mask is the feature's `Influence`.

No numeric range carries a second meaning: a negative `DZ` is simply a
lowering, never "relative to the parent". Groups, where a child is relative
to a group's base, are added only when a layer needs reset-to-base rather
than attenuation.

Modes are not commutative, so stack order is part of the configuration and
the review page shows it.

### Shared derived context

Masks that need mesh-wide searches (coast distance, plate-boundary distance,
front distance) are computed once per artifact, not once per layer. `Env`
holds the cache. It is derived data: it can be recomputed from the base world
and is not part of the artifact contract.

## Artifact

One file, specified byte by byte in [docs/artifact.md](docs/artifact.md): a
wrapper around the yaee datafile, which it does not change.

| Part | Contents |
|------|----------|
| Header | magic `FENG`, format version, flags (bit 0: the world is gzipped), stack JSON length |
| Stack JSON | the layer records, as a stack file holds them |
| World length | the number of world bytes that follow |
| World | the yaee datafile unchanged, gzipped when bit 0 is set |

Any yaee reader can still read the world bytes. The reader rejects a bad
magic, a bad version, a stack length past the data, a world length that does
not match the bytes, bad stack JSON, or a bad gzip stream.

Facts are not stored in the artifact today; the planet-viewer server extracts
them from the packed stack at startup and serves them at `/facts`. A `FACTS`
section, or a second file, remains an option when a consumer needs them
without the server.

## Facts

Facts are the labelled landscape: per feature region, a record with a stable
ID, kind, centre, bounding cap, area, height range and mean, and the layer's
maximum influence.

The planet-viewer server extracts them at startup: it scans every enabled
layer over the world's samples, groups connected samples, keeps a
sample-to-fact map per layer, and serves them at `/facts?lat=&lon=`
(planet-viewer `PROTOCOL.md`). IDs are content-derived - the layer type and
the region's lowest sample index - so adding an unrelated layer does not
renumber existing regions. A stack change through the viewer's tuner does not
refresh them: they stay those of the packed stack until the server restarts.

Storage options weighed for when the artifact must carry them:

- **Separate datafile**: simplest, keeps the height artifact small.
- **Section in the same artifact**: works because a reader seeks by offset.
- **Second executable**: rejected; two programs to keep in step for no gain.
- **Partially decompressible compression**: not needed while the format is
  uncompressed; if compression comes, seekable frames give the same effect.

## Phases

Each phase leaves `go test ./...` passing in `feature-engine/`.

### 1. The band-limited contract and composition modes

**Done.**

Add `SpacingKm` to queries, `ScaleKm` and `Bounds` to features, band
filtering to the composer, and the `Add` and `Attenuate` modes to stack
entries. Every existing layer declares its scale and a bounding cap. Tests: a
feature below the band contributes nothing; the answer at a finer spacing
equals the coarser answer plus only the newly included bands for additive
layers; attenuation multiplies the running value by `1 − weight × mask`;
swapping two entries that mix the modes changes the result; a zero mask gives
a zero modifier; same seed gives the same answer.

### 2. Shared derived context

**Done.** `Env` caches the mean sample spacing and named derived contexts
through `Env.Context`, and `Constructor` takes the `Env` so every layer shares
them. A test checks the cache is not recomputed, and `bench_test.go` builds
the stack at full scale.

Measured at full scale (942,059 samples, arm64, 10 cores): one layer builds
in 3.1 ms and the nine-layer benchmark stack in 0.84 s. The whole default
stack built in about 3 s after the parallel construction (2026-12-18). The
criterion "construction time does not grow with the number of layers" was too
strong: each layer still builds its own mask and runs its own seeded search,
which only it needs. What was shared is computed once.

### 3. Culling and query cost

**Done.** The composer skips a feature outside its band or bounding cap
before evaluating it, and a test counts evaluations to prove the skip. There
is no wall-clock assertion: timing tests are flaky, so the cost is recorded
by `BenchmarkQueryStack` instead.

Measured at full scale (942,059 samples, arm64, 10 cores, 2026-12-19, after
sharing the smooth-fit preparation): 14.1 µs per composed query of the
nine-layer benchmark stack at the finest detail, 13.3 µs at 25 km spacing,
13.5 µs at 100 km, and 9.4 µs at 400 km - coarser spacings include fewer
features by band. The 25-layer default stack is 27.8 µs at the finest detail.
An earlier record claimed 1.33 µs; it predated the quadratic surface lookup and
was wrong by an order of magnitude.

### 4. The artifact, embedding, and mesh output

**Done.** The artifact is specified in [docs/artifact.md](docs/artifact.md).

One artifact holds a world and a tuned stack, the command can embed it in the
executable, and `fengine mesh` turns it into surface points.

Artifact layout, little endian: the magic `FENG`, a format version, a flags
word (bit 0: the world is gzipped), the stack JSON, and the yaee datafile
bytes unchanged. Any yaee reader can still read the embedded world, and the
reader rejects a bad magic, a bad version, or truncated data.

Embedding: `cmd/fengine/artifact.yaee` is git-ignored and written by
`fengine pack`. A build with `-tags fengine_embedded` embeds it, and every
command that takes `-in` uses it when `-in` is empty. Without the tag the
commands read a file.

Mesh output: `fengine mesh [-in artifact] -lat0 -lon0 -lat1 -lon1 -step deg
[-lod km] [-format csv|obj] [-out file]` samples a latitude/longitude box on a
regular grid and writes the surface at each point in km: the yaee elevation
interpolated from the world, plus the stack modifier. `-lod` is the band
limit; 0 uses the grid's own spacing. `obj` writes vertices and triangle
faces, `csv` writes one vertex per line.

Done when: `fengine pack` writes one artifact; `fengine mesh` answers from a
file artifact or the embedded one; a tagged build answers with no file; the
artifact bytes are documented; round trip, corruption, and grid tests pass.

### 5. Facts

**Partly done, in the server.** The planet-viewer server extracts region facts
from the packed stack, keeps per-layer sample maps, and serves `/facts` with
influence at the query point; the viewer has a click-to-open fact window.
Tests cover region extraction, the empty case, argument errors, and exact
point containment.

Left: carrying facts in the artifact itself, a standalone `fengine facts`
command, and refreshing them after a stack change without a server restart.

### 6. Presets

Done: the preset format (`name`, `description`, `layers`) and the
`fengine preset` command exist; `-preset` reads one wherever `-stack` is
accepted. Left: curating and reviewing the named stacks for the fantasy
settings.

### 7. Later, optional

- Smooth-fit conditioning: on a world with very few samples the quadratic
  normal matrix is nearly singular, and the solve can return a wild
  extrapolation - an all-ones field came back as -13 at three tile vertices of
  the 6-sample viewer test world. Planned fix: scale the basis by the kernel
  width, add a ridge on the non-constant terms, and use a relative pivot
  threshold; decide whether the fallback is the weighted average or a
  lower-order fit. (The 2026-12-19 review's `solve6` note is related.)

- The remaining findings of the 2026-12-19 review are deferred; see
  [docs/review-2026-12-19.md](docs/review-2026-12-19.md). Revisit one when its
  file is next touched; noise normalization needs a versioning decision first.

- Erosion as a pack-time stage, storing a baked residual layer.
- Ore and cave information, separate from the height field: ore distribution
  and cave presence as records, not geometry. Shape and storage are open; see
  [../docs/project-direction.md](../docs/project-direction.md).
- More layers, from the glossary backlog.

## Feature detail work

Each geological feature set is deepened one vertical slice at a time: one
layer end to end - constructor, registration, description, default stack,
`ScaleKm` and `Bounds`, tests, review - then the next component of the set.
The subduction system is first because its cues are the richest: `SFRN`
fronts, stable plate identities, dome/trench geometry, crust type, and arc
proxies. The trench and the forearc exist; the accretionary prism and the
back-arc basin are next.

The thirteen documents under [docs/research/](docs/research/README.md) are the
method landscape for this work. They are a resource, not a specification: they
list external methods, parameters, pitfalls, and links to papers and public
code, and they do not describe our layers. Pick one method per slice,
implement it, review it, and only then add the next.

Rules for every slice:

- Masks come from world context - crust, plates, events, stable identities -
  never from the sign of elevation alone.
- Shapes are analytic and band-limited; the layer declares `ScaleKm` and
  `Bounds`, and a zero mask returns a zero modifier.
- One shared front or boundary context serves a whole feature set instead of
  one search per layer.

The [layer contract](docs/layer-contract.md) states these rules in full: a
layer is done when it meets that contract.

`fold_belt` is at a checkpoint: a front-following asymmetric envelope,
along-strike segmentation, a fold train with asymmetric limbs, en-echelon
offsets, a zero-set crack network, shortening-scaled strength, a flaw-bent
phase, a smoothed plate-boundary axis with `BKIN` strength, and a peak field.
The remaining mountain detail is in Layer backlog.

The full stack is not capped: over seeds it raises the surface to 14.1 km and
lowers it to -15.3 km, with 0.4% of samples above `max_continental_elevation_km`.
The simulation caps elevation; features add on top. Decide whether the viewer
clamps or the layers keep a budget.
Deferred 2026-12-18: `max_continental_elevation_km` is a tectonic-simulation
parameter, not a feature-engine guarantee; carry it through only if needed.

## Path-derived detail

The mesh says where a feature is; the function decides its shape. `PATH` is a
contour of the final sample mesh, so it inherits the sample spacing's grain:
its controls zigzag at triangle scale. The path context
(`layers/path.go`) reads one path kind, samples each Hermite interval at about
10 km, low-passes the polyline in arc length (about a 100 km half-window, three
box passes, endpoints and closure preserved), and displaces it along the curve
normal with red-spectrum noise (10 km at 300 km, amplitude halving per octave,
octaves below the dense spacing dropped). Queries use a kd-tree over the dense
points plus a segment refinement, so the answer does not depend on the sample
grid. The sign of a distance is the nearest world sample's side: elevation at
or above sea level is positive.

Rules:
- Open endpoints stay at their junction, and nothing is smoothed across a
  junction where the plate pair changes.
- The renoised path stays on the correct side: the mesh's crust and elevation
  guard the displacement.
- Renoising is band-limited like every other noise: no octave below twice the
  query spacing.

The first consumer is `fold_belt`: within `boundary_reach_km` of a plate
boundary, the smoothed boundary tangent steers the fold axis, and the
boundary's recorded normal speed sets the belt's strength (negative is
convergence).

The same curve machinery builds the continental margin (`crust.go`): the crust
share is smoothed over the mesh, its 0.5 level set is extracted as closed loops
over the triangles, and each loop is smoothed and renoised. Its distance is
signed by the smoothed share, positive inside continental crust. This is the
continuous replacement for the nearest-sample `crust_type` mask.

Both contexts are shared through `Env.Context`: a named value built once per
Env, so twelve layers do not rebuild the same shoreline twelve times. The dense
spacing is capped at half the world's sample spacing, so a world generated at
10 km is followed faithfully; the smoothing window stays in km, so it removes
the same physical grain at any resolution.

## Mesh removal

Goal: no query-time dependency on the sample mesh's **topology**. The base
mesh stays the state carrier and per-sample attribute sampling stays (including
thickness and interior categorical patches). One-time extraction from the mesh
at pack or load time is allowed; the rule is about query time.

Coastal membership is the exception, by the user's request: `continental` and
`ocean` gates and coast distance must be **topologically aligned with the
computed coast paths**. They are decided by the sign of the same continuous
crust-share field whose 0.5 level set is the drawn coastline, never by
nearest-sample crust type. Other categorical attributes keep nearest-sample
lookup.

Agreed 2026-12-17. Targets, as found that day:

- `context.go`: `Neighbours`, `meshDistances`, `OceanDistances` (and
  `MeanSpacingKm`, which turned out to read no mesh and stays).
- Layers that walk neighbours or mesh boundaries: `front`, `fold_belt`,
  `rift_relief`, `transform_fabric`, `arc_volcanoes`, `intracratonic_basin`.
- `crust.go`: the continent level-set walk over triangles.

Replacement: extract vector records once into `Env.Context` (shoreline loops,
front polylines, plate-boundary polylines, region loops), then answer with
analytic queries: kd-tree nearest, tangent, winding.

Steps:

1. Extract the records once and cache them.
2. Port `front` first, since it has the richest cues.
3. Port the plate-boundary layers.
4. Port the crust level loops.
5. Delete the dead mesh searches.

Done when:

- No layer calls `Env.Neighbours` or `meshDistances`, and the mesh searches in
  `context.go` are deleted.
- A test shows the continental gate changes sign exactly on the coast path,
  not at the nearest-sample boundary.
- Each ported layer has a test that its mask matches the old one within a
  stated tolerance, or a re-baselined review when the output changes.
- `fengine stats` and the review page are regenerated, and the seed-output
  change is recorded in the commit.

The analogous item in `planet-viewer/server` is `facts.go`'s region
extraction over `Neighbours`; it would move to a raster. The tile attribute
reads (`NearestSample`, `Scalar`) are sampling, not topology.

**Done** 2026-12-17. What was built:

- `context.go`: `Neighbours`, `meshDistances`, and `OceanDistances` are
  deleted. `MeanSpacingKm` stays: it reads only the sample count and radius,
  not the mesh.
- `records.go`: `plateBoundaryContext` extracts the cross-plate edges once
  (the one mesh read) and answers nearest-edge queries from a kd-tree.
- `front.go`: front distance is the exact great-circle distance to the nearest
  front vertex of the sample's stable identity, from a kd-tree per identity;
  the side is a direct identity check. `boundaryDistance` is the great-circle
  distance to the nearest reached-region edge.
- `rift_relief`, `transform_fabric`: distance to the nearest divergent or
  lateral boundary edge.
- `arc_volcanoes`: front vertices are thinned directly and the nearest cone is
  a kd-tree query.
- `intracratonic_basin`: inland distance from the continent context.
- `fold_belt`'s `smoothMask`: a k-nearest-neighbour graph over positions.
- `crust.go`: near the coast the side comes from the loop's orientation, so
  the mask boundary is the coast path; farther away the smoothed crust share
  decides.
- `planet-viewer/server`: facts are extracted on a latitude/longitude raster
  at about the mean sample spacing, not on sample adjacency; `/facts` looks up
  the query's cell.

Output for a seed changed (front distances are now metric at the boundary,
region edges are exact, and cones sit on the vertices themselves), so the
stats and the review page are re-baselined.

## Cue inventory

What the layers read today: `plate`, `crust_type`, `oceanic_age`,
`orogeny_type`, `orogeny_age`, `fold_direction`, `subduction_shortening_proxy_km`;
and the `SFRN`, `COLL`, `PLIN` final map, and `PLAT` records.

Not used by any layer yet: `thickness`, `ridge_direction`, `uplift`,
`rock_type`, the six process budgets (`subduction_uplift_budget_km`,
`collision_uplift_budget_km`, `erosion_budget_km`, `ocean_dampening_budget_km`,
`trench_formation_budget_km`, `sediment_accretion_budget_km`),
`subduction_lateral_proxy_km`, `subduction_proxy_availability`; and the
`PMOT`, `TEVT`, `DPRX`, `CRDM`, `PATH`, `BKIN`, and `Junctions` records.

## Detail at 1 km

Yaee's physics is resolution-independent (km and My), so raising resolution is
a capacity problem, not a model change. At Earth radius the sample count is
N = round(8πR²/(√3 s²)), with the datafile and peak memory measured at full
scale and extrapolated per sample:

| Spacing | Samples | Datafile (~388 B/sample) | Peak RAM (~857 B/sample) |
|---------|---------|--------------------------|--------------------------|
| 25 km | 942,059 | 0.4 GB | 0.8 GB |
| 1.28 km | 357,913,941 | 139 GB | 307 GB |
| 1 km | 588,786,843 | 228 GB | 505 GB |

`MaxSamples` is 357,913,941 (`MaxInt32/6`, so the 6N mesh indices fit an int32),
so 1 km needs that lifted and int64 indices. Section lengths in the datafile
are u64, so the format can hold the size; memory, run time (hours), and the
downstream (the viewer loads a whole world) are the blockers.

The useful split: per-sample fields are good for *where* (masks, weights);
records are good for *what shape* (`PATH`, `SFRN`, `TEVT`, `COLL`, `PMOT`,
`BKIN`, `DPRX`, `CRDM`). Detail below the sample spacing should come from the
records as functions, not from a finer grid. The base field itself (elevation,
crust state) is a nonlinear simulation result and needs either dense samples or
a lossy basis: spherical harmonics at 1 km need about as many coefficients as
there are samples.

## Done when, for the first artifact release

- `fengine pack` writes one artifact from a yaee datafile and a stack.
- `fengine mesh` answers any box at any spacing, filtered by band,
  deterministically.
- Facts are readable from the same artifact or the server that loads it.
- The artifact specification is complete enough that a coding agent writes a
  reader in another language from it alone.
- The review page still renders every layer, and a preset stack is accepted
  by the person reviewing it.

## Layer backlog

Registered layers: `andean_belt`, `himalayan_belt`, `ocean_ridge`,
`collision_belt`, `rift_relief`, `arc_volcanoes`, `flood_basalt`,
`transform_fabric`, `intracratonic_basin`, `trench`, `forearc`,
`accretionary_prism`, `arc_ridge`, `backarc_basin`, `hotspot_chain`,
`foreland_basin`, `broad_uplift`, `fissure_volcanism`, `shield_volcano`,
`caldera`, `normal_fault`, `reverse_fault`, `ore_system`, `cave_system`,
`fold_belt`.

Next in the subduction set: it now has trench, forearc, accretionary prism,
arc ridge, and back-arc basin; the accretionary prism has no convergence gate
yet.

Mountain-belt detail is built: age fade from `orogeny_age`, adjacent
foreland and back-arc lows, damage-zone roughness around cracks, conjugate
fracture sets at about ±30° to shortening, strike-slip offset markers, and
intermontane basins between thrusts.

Every glossary category now has at least one layer.

## Open questions

- Is `SpacingKm` the only LOD input, or do callers also want an integer level
  for caching?
- Are facts stored in the artifact, a second file, or only the server?
- Is the height stored as float64 or float32?
- Is there a Go library API besides the command, and does it expose the
  composer directly?
- When are `DZ` values normalized to a unitless shape, with the amplitude
  moved into the stack entry?
- Does the tile mask want one selected layer (today) or several layers at once?
