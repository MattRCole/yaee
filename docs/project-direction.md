# Project direction and scope

Written 2026-12-17 from a conversation with the user.
It records durable direction, not current code state; each project's
`README.md` and `PLAN.md` say what exists today.
It spans `yaee`, `feature-engine`, `erosion`, `weather`, `planet-viewer`, and the planned
`simulation` module, all in this repository. The project vision is in
[docs/vision.md](vision.md).

## Vocabulary (2026-12-17)

- **Sample set**: positions plus per-sample attributes. The state carrier.
- **Triangulation**: the connectivity over it. The topology.
- **Surface**: the height field a consumer sees, which under surface
  independence may come from functions rather than from the sample set.

"Mesh" is used only in the GIS sense: the sample set with its attributes.

## The goal

A tunable campaign sandbox for a dungeon master (DM): generate a world, let
its history run, and shepherd players through it.
Beyond terrain, the world must carry generated civilizations, mythos,
technologies, trade routes, alliances, and resource disputes, and it must
answer causal questions such as "this water source supports about 2,300
people; what happens if a body is dumped in it?" or "how fast does news of a
disturbance travel, and how severe is the local leader's response?"

**Believability is the target, not scientific accuracy.** `yaee`'s tectonic
simulation is scientifically careful and supplies a plausible base state.
Everything above it invents believable detail; a feature is judged by whether
it looks and behaves right, not by whether a geologist would defend it.

## The pipeline and who owns what

| Stage | Owner | Role |
|-------|-------|------|
| Tectonic base state | `yaee` | Plates, crust, events, kinematics; the datafile is the contract |
| Pre-erosion features | `feature-engine` | Believable geological shapes over the base world |
| Climate means | `weather` (PlaSiC) with `erosion` (`AnalyticClimate`) fallback | Temperature, precipitation, winds, and runoff as per-sample attributes. ExoPlaSim remains an optional external climate provider behind the same attributes |
| Erosion and hydrology | `erosion` | Routing, drainage, stream-power incision, transport, deposition, and soil |
| Simulation and history | `simulation` (planned module in this repository) | Populations, resources, institutions, events, records, and narrative facts |
| Display and query | `planet-viewer` | Serves a packed artifact as tiles and facts. **It generates nothing** |

The causal order matters: pre-erosion relief feeds climate, climate feeds
erosion, and erosion plus terrain feed settlement and history.
feature-engine shapes pre-erosion relief and does not simulate erosion; the
`erosion` module is a separate stage that acts on a datafile.

> 2026-12-24: this repository owns the generator, the features, erosion and
> hydrology, climate and weather, and the simulation/history layer to be built
> as the `simulation` module. ExoPlaSim remains an optional external climate
> provider; the built GCM adapter is `weather/` driving PlaSiC.

## Principles

- **Functions, not meshes.** The artifact stores a way of getting a mesh (the
  base world plus layer records), never a stored per-LOD mesh. The same
  continuous function is evaluated at whatever spacing a query asks for.
  This is how a planet's worth of detail is compressed into something
  shippable: the seed and parameters are the representation, the query is the
  decompression.
- **LOD is a low-pass filter.** A query at spacing Δ includes only features
  whose shortest wavelength is above 2Δ. Levels nest exactly: a fine answer
  is the coarse answer plus a residual.
- **Detail is allocated where agents are.** Uniform fine detail is
  unaffordable; the right shape is coarse globally and fine patches
  materialized lazily around the party, a settlement, a road, a water source,
  then cached. Fine erosion locally, rough erosion elsewhere.
- **Each stage is a band filter.** Don't generate detail the next stage cannot
  consume. The GCM (PlaSiC via `weather/`, or ExoPlaSim) sees only broad relief; the erosion grid sets the useful
  detail floor; the DM interacts at human scale.
- **Facts are layered.** fengine emits mechanical feature facts (region,
  influence, height range); the `simulation` module derives narrative facts
  (dependencies, who knows what, what changed and why). The DM queries the
  union.
- **Mythos is a belief layer over the simulation, partly false.** Keep
  observation, belief, and knowledge distinct from world truth; the DM can
  play truth against belief.
- **Information travel and response are mechanisms, not flavor.** News speed
  follows roads, rivers, relays, season, and literacy; response severity
  follows institutions, garrison distance, legitimacy, and what the leader
  knows.
- **Tuning, then shepherding: pause, snapshot, and branch/rewind are
  first-class.** Players fork history constantly, so snapshots plus a
  selective journal matter more here than in an ordinary simulation.
- **Surface independence.** yaee supplies state - regions, materials,
  kinematics, and event records - and fengine owns the surface. Height is a
  cue-driven, band-limited function that takes over above the base mesh's
  resolution; the base mesh is a source of constraints, not geometry. Samples
  carry state; functions carry shape.

## Removing the mesh from feature-engine

The direction is to remove the 25 km mesh as a dependency of fengine's
masks, not from `yaee` core: yaee's simulation stays mesh-based and its
datafile keeps `SMPL`/`TRIS`.

Two separate things, often confused:

- **Mesh removal (topology)**: queries stop navigating the sample mesh's
  adjacency. Done 2026-12-17, except per-sample attribute sampling.
- **Surface independence (elevation)**: the surface stops being yaee's sampled
  elevation. The user asked for this on 2026-12-17; it is the direction, not
  done. yaee stays the state carrier - the sample set of positions and
  attributes - and fengine's functions decide height above the base's
  resolution.

- Moved off the mesh (2026-12-17): the neighbour-graph searches
  (`Neighbours`, `meshDistances`, `OceanDistances`) are deleted; front,
  boundary, rift, transform, volcano, basin, and fold-smoothing fields now
  query vector records or position-based kd-trees; the coast mask follows the
  coast path's orientation; the viewer's facts are extracted on a raster.
- Still sample-based, by scope: per-sample attribute sampling
  (`SampleWeights`, `NearestSample`, `Categorical`) for crust, plate, rock
  type, and elevation, and `MeanSpacingKm`, which reads only the sample count
  and radius.
- When replacing graph searches with analytic or record-derived fields,
  re-establish the guarantees the mesh gave for free: connectivity, which
  side of a coast, monotone distance, inside/outside.

## Resolution and capacity

- A **1 km yaee base mesh** is a capacity problem, not a physics change:
  int64 indices, about 228 GB per datafile and 505 GB peak RAM at Earth
  radius. `MaxSamples` (`MaxInt32/6`) puts the finest base spacing near
  1.2826 km. This is not being pursued.
- **1 km fengine detail is a different thing** and does not need a denser base
  mesh: the masks interpolate the same 25 km world and the shape comes from
  analytic functions. The `MaxSamples` ceiling binds only the base mesh.
- The detail floor for anything driven by yaee masks is one sample spacing
  (25 km by default). Analytic layers are not limited by it.

## feature-engine decisions (2026-12-17)

- **`continental_margin` is deleted** (removed from the default stack, then
  the layer and its test removed, 2026-12-18). It failed review twice and
  covered 100% of the sphere: a thin ribbon everywhere reads as uniform fuzz
  once relief is exaggerated, not as a coastline. The shoreline and
  continental-margin contexts are kept. It is a bundle of features (shelf,
  slope, coastal plain, coastal range), not one layer; if coastal shape is
  wanted, it should be specific landforms, each with its own small support and
  mask.
- **Declare expected coverage per layer.** Each layer should state its
  expected coverage bounds, and a test should fail loudly when a mask covers
  the whole sphere. "Does not cover 100%" is too weak on its own.
- **Cap the stack explicitly.** The current uncapped composite reaches
  +8.03/−6.08 km and a final surface of 14.14/−15.34 km, with 0.42% of
  samples above `MaxContinentalElevation` (10 km). Decide deliberately: a
  soft clamp at pack time, or an explicit cap recorded in the artifact and
  reported by `fengine stats`. Uncapped by accident is not acceptable.
- Backlog: fold-belt age fade, adjacent lows, and damage zones; the unused
  cues (`DPRX`, budgets, `PMOT`, `TEVT`, `CRDM`, `uplift`, `thickness`,
  `ridge_direction`).

## Subsurface information: ore and caves (2026-12-17)

feature-engine defines ore and cave information, not geometry. The surface
stays a height field; neither is ever a height modifier.

- **Ore is distributed as information**: where an ore-bearing system may be,
  what kind it is, its host rock and structural control, its extent. Not a 3D
  vein mesh. Commodity names (copper, iron) belong to the client, as yaee's
  rock-type plan already says; feature-engine records deposit classes.
  Secondary occurrences are downstream: float copper, placers, and weathering
  products are erosion and exposure, not pre-erosion deposits.
- **Ore is a potential, not a hard fact**: a class and an intensity from 0 to
  1, never "copper is here". The client maps classes to commodities and
  chooses thresholds. What is a fact is the base world (crust, plate, rock
  type) and what the stack does (which layer acts, with what weight).
- **Cave potential is reported per cave type at a point**: a probability for
  each type (karst, lava tube, sea cave, tectonic fissure), not a cave map and
  no underground geometry.
- **Both are pre-erosion controls.** feature-engine can say what the rock,
  structure, and magmatic setting allow; it cannot say what groundwater
  dissolved or what erosion exposed. The `simulation` module refines them after
  climate and erosion, and the DM-facing facts come from the final stage.
- **A likelihood is a product of factors with partial weights.** When a cave
  type's likelihood is a product of terms, feature-engine reports only the
  factors it can know (host rock, structure, magmatic context, coast) and
  names them as evidence; the `simulation` module multiplies in the rest
  (climate, groundwater, erosion, entrances).

Two output channels of one stack, proposed:

- **Topology** (shape): the height modifier, influence masks, and the region
  footprints and extents.
- **Oracle** (information): records at a point and depth: crust and material,
  which layers act there, ore, cave probabilities. It adds no shape.

The oracle must read from the same layers and artifact as the topology, so
the two cannot disagree.

Decided: ore and caves are potentials with a class, not stored facts.
Regions are a derived query: connected components of a class above a
threshold, so the threshold stays a parameter. Clients cache query results;
feature-engine stays stateless and flexible, answering points, regions, and
whatever else a client asks for.

Proposed record shape:

    {id, kind: fact | potential, class, value, depth_km, evidence}

- `kind` separates what the model knows from what it infers.
- `value` is 0 to 1 for a potential, and the attribute's value for a fact.
- `depth_km` is the queried depth, so an oracle answer can be about a
  subsurface point, not only the surface.
- `evidence` says why: host rock type, fold belt, front, basin, and so on.
- Clients may lay their own overlays on top (mythical deposits, named mines);
  the oracle stays a pure function of the artifact.

Settled since:

- Region identity is derived from a region's content (a hash), so it is
  stable across runs of one artifact.
- Depth is part of the query: a potential can vary with depth, and a client may
  ask about a depth range rather than a single point.
- The oracle is exposed as library functions and, in the command, as a
  subcommand. The viewer's `/facts` may report potentials too.

## Later, optional: baked oracle and topology

Bake the stack's values, modifiers, and probabilities directly into source
code and compile it on the fly, for both channels (topology and oracle), to
speed up evaluation.

This is a future goal, not a need: generation speed has been acceptable so
far, so it may never be necessary. It matches the execution strategy already
recorded in `feature-engine/PLAN.md`: the artifact stays semantic, and native
codegen happens only if profiling justifies it.

## Later: erosion prior

A continuous query-time erosion prior - a slope-aligned gully filter, after
Rune Skovbo Johansen's erosion filter - is researched in
`feature-engine/docs/research/erosion.md`. It would be an optional layer, not
erosion simulation, and never in the default stack. Deferred 2026-12-18 until
erosion has been reviewed; revisit if the erosion module's fine detail looks
wonky.

## Climate and weather (2026-12-21)

Weather is a first-class input, not decoration. It drives erosion now, and later it drives societies: fauna density, harvests, famine, and the loss of staple crops.

- Start with a simple, deterministic climate model: temperature and precipitation from latitude, elevation, prevailing winds, and distance to the coast. It is fast, tunable, and enough to make erosion and history vary across a world. The first one is `erosion/climate.go` in this repository, used as the `erosion -climate` fallback.
- Keep the interface a stored per-sample field, such as runoff and temperature. The built GCM adapter is `weather/`, which drives PlaSiC; ExoPlaSim or PLASIM can also replace the simple model behind the same attributes without changing what consumes it.
- Target climate pipeline (still being completed): run a rough/quick PlaSiC configuration (slab ocean) through `weather/` to get a GCM artifact, run erosion with its runoff, then re-run PlaSiC with 3D oceans and warm-start it from the first run's final year.
- Separate climate from weather. Climate is the mean fields and their seasonality; weather is the events. A seeded weather generator draws droughts, storms, and good years from the climate state, so a society experiences them reproducibly.
- A GCM run after erosion sees the final surface, which is the right order for the society layer. The target two-pass pipeline lets the pre-erosion GCM provide runoff for erosion and the post-erosion 3D-ocean GCM provide the initial default climate for society; society actions can update climate at later checkpoints.

## Housekeeping done (2026-12-17)

- `CLAUDE.md`'s layout table now lists `feature-engine/` and `planet-viewer/`.
- Removed an ignored 520 MB `test.tar.gz` from the repository root.
