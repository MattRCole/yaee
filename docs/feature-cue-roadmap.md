# Feature-cue roadmap: requirements and downstream capabilities

## Goal and boundaries

YAEE supplies deterministic tectonic-world data. A downstream system uses that
data, plus explicit scenario assumptions, to guess candidate features and make
its own feature geometry at its own resolution.

The output is a procedural hypothesis, not a geological observation. This
roadmap does not ask YAEE to generate mountains, volcanoes, or detailed terrain.
Do not treat YAEE elevation, `SMPL` points, `TRIS` edges, `PATH` contours, or
sample adjacency as authoritative geological shapes or topology.

Every downstream candidate must identify:

- its candidate type and independent geometry;
- the YAEE records it used, if any;
- assumptions or scenario priors it added;
- time and spatial resolution, uncertainty, and unavailable inputs;
- whether it is a tectonic cue, an independently assumed event, or generated
  feature geometry.

**Status (2026-12-20):** the YAEE-side items Y1-Y6 are implemented in the
datafile: `PLIN` (1.7.0), `PMOT` (1.8.0), `SFRN` and `TEVT` (1.9.0, 1.10.0),
Y4 (1.11.0), and Y5/Y6 (1.12.0). Section B remains the downstream requirements
contract; feature-engine now implements stylized layers for several of those
candidate systems (`fengine layers` lists the registry). A layer is a procedural
construct, not evidence that the geological feature exists.

## A. YAEE output features

These features add history and context for downstream systems. They do not add
feature geometry or alter existing elevation and mesh values. Each data addition
must preserve deterministic output and follow the datafile compatibility rules.

### Y1. Stable plate identity and lineage

**Status:** implemented in library version 1.7.0 as `PLIN`: stable plate
identities, lifecycle events, and the final-label-to-identity map.

**Requirements**

- Give a plate a stable identity within a run; do not use final plate numbers as
  identities.
- Record plate creation, splitting, merging/accretion, and disappearance with
  event time and parent/child or participant IDs.
- At each stored motion interval or event snapshot, map the active plate labels
  to stable identities.
- Define how a rift-created plate inherits identity and how collision/accretion
  changes identity without erasing provenance.

**Enables downstream**

- Joining motion intervals and tectonic events across plate renumbering.
- Following plate-carried hotspot sources and oceanic crust through time.
- Linking collision, terrane, ridge, rift, and subduction records consistently.

**Does not establish**

- Ancient continental-domain identity, craton age, or geological provenance.
  Those require separate initial conditions or a downstream scenario prior.

**Acceptance**

- A controlled split and merge has deterministic parent/child and participant
  records; no event refers to an ambiguous final plate number.
- Every active plate in a snapshot resolves to exactly one stable ID.

### Y2. Time-resolved plate motion

**Status:** implemented in library version 1.8.0 as `PMOT`: exact per-step
rigid rotations joined to stable plate identities.

**Requirements**

- Store piecewise time intervals with start/end time, stable plate ID, coordinate
  frame, and the rotation or angular-velocity data needed to reproduce motion.
- Record motion changes and interval boundaries deterministically.
- Define how children inherit positions and motion at a rift; record the
  transition when a plate is consumed or accreted.
- State whether a motion is an exact YAEE simulation value or an approximation
  over the interval.

**Enables downstream**

- Historical boundary kinematics and accumulated relative displacement.
- Plate-relative paths for hypothetical persistent hotspots and seamount
  chains.
- Identifying when and where candidate spreading, transform, or convergence
  settings existed.

**Does not establish**

- A hotspot, plume, eruption, or fracture zone. Those need independent source
  or event assumptions.

**Acceptance**

- Replaying stored intervals reproduces analytic test trajectories and joins
  continuously at interval boundaries, within stated floating-point tolerance.
- Same configuration produces byte-identical history on the same architecture.

### Y3. Typed tectonic event records and event-time geometry

**Status:** Y3a is implemented in library version 1.9.0 as independent
subduction-front snapshots at each simulation-step end. Y3b is implemented in
library version 1.10.0: successful terrane-transfer contact point sets and
rift split records with one actual seed-sample anchor per child are linked to
stable `PLIN` event indexes. A post-split boundary trace is included when the
native mesh resolves one. Y3a/Y3b records are independent event snapshots, not
episode tracks. Spreading-axis extraction and general boundary-motion intervals
remain deferred.

**Shared event requirements**

- A stable event ID, event type, start/end time (or explicit instant), and
  stable participant IDs with roles.
- Geometry in standalone spherical coordinates, independent of sample indexes
  in the record. The simulation may use `SMPL`/`TRIS` internally; state the
  native spatial support and do not claim sub-grid continuity or topology.
- Local motion at geometry locations when a local frame is unambiguous:
  signed boundary-normal and boundary-tangential velocity, with a stated sign
  convention. An unavailable frame is not zero motion.
- Link related events without asserting geological causation unless YAEE's
  model explicitly supplies it.

**Event-specific requirements**

- **Subduction episode:** event-time interface/front trace; overriding and
  downgoing plate IDs; polarity; convergence rate and duration. Slab dip,
  thermal state, rollback, and full slab geometry remain unavailable unless
  separately modeled.
- **Continental collision/accretion:** event-time contact geometry; both
  participant IDs; convergence vector/rate; accretion or consumption outcome.
  Use connected ordered contact segments only when simulation state establishes
  them. Otherwise use a typed point/component set with no line-continuity
  claim. Call it a YAEE-model contact snapshot, not a proven suture.
- **Rift:** split time, parent and child IDs, one split-generator seed anchor
  per child, post-split child-boundary trace when resolvable at native mesh
  scale, and relative opening motion where its frame is defined. An anchor
  locates a child seed but is not a boundary vertex or exact rift axis. Do not
  label the trace a fault system or graben.
- **Spreading/new oceanic crust:** event-time ridge-axis segments and
  spreading direction/rate, linked to the plates and crust generated there.
- **Boundary-motion interval:** a connected boundary trace, plate pair, time
  interval, and local normal/tangential motion.

**Enables downstream**

- Candidate mountain belts, shortening zones, subduction systems, trenches,
  collision zones, sutures, rifts, ridges, and transforms.
- Locating where those settings existed, rather than extrapolating `PATH` or
  `BKIN` backward from the final state.

**Acceptance**

- Small analytic simulations produce event geometry in the known locations
  with correct participants, event order, polarity, and motion signs where
  defined.
- Connected traces are ordered and reproducible; point sets make no false
  continuity claim. Event geometry is captured at event time, not reconstructed
  later from the final mesh.

### Y4. Process-attributed deformation and vertical budgets

**Status:** implemented in library version 1.11.0. The output contains exact
process-attributed vertical increments, plus explicitly named,
model-specific horizontal displacement proxies. Horizontal proxies are not
physical strain or geological measurements.

**Requirements**

- Record accumulated horizontal shortening, extension, or lateral-motion
  proxies only where YAEE has a spatially associated source signal. Give each
  proxy a distinct name, sign convention, unit, time support, and process
  attribution. Never label a proxy physical strain.
- Keep subduction, collision, and rift proxy channels separate. Do not assign
  pair-level collision closure to a local point unless its spatial distribution
  rule is explicitly defined as a model approximation.
- Record actual vertical elevation increments by process and over time:
  subduction uplift, collision uplift, erosion, oceanic dampening, trench
  formation, and sediment accretion where those increments are separately
  available. Do not substitute final elevation or last-step `uplift`.
- Specify how values follow material through resampling and how replaced or
  subducted material is handled.
- Record unavailable values explicitly and document approximations, filters,
  spatial support, and interpolation.

**Enables downstream**

- Ranking and orienting candidate shortening/fold-belt zones from the
  shortening proxy. In a simple orthogonal-fold heuristic, fold axes trend
  approximately perpendicular to shortening; the proxy does not predict fold
  geometry, wavelength, or amplitude.
- Ranking candidate rifts from the opening proxy; a proxy is not a fault trace,
  graben, or geological extension measurement.
- Supplying process-specific vertical increments as inputs to a downstream
  relief, basin, or erosion model without copying YAEE final elevation.
- Distinguishing actual modeled vertical change from horizontal estimates that
  depend on YAEE's simplified tectonic rules.

**Does not establish**

- Physical strain, stress, fold wavelength/amplitude, fault geometry,
  lithospheric flexure, or real topography. Those need material/process models
  or explicit procedural rules.

**Acceptance**

- Controlled tests verify each vertical process increment against the actual
  elevation update that process applies; independent process channels sum to
  their defined contribution.
- Proxy tests verify the stated sign/direction and temporal accumulation for
  analytic motions. A test and documentation must show a proxy is not labeled
  or interpreted as physical strain.
- Resampling tests define interpolation and replacement behavior; zero motion
  gives zero proxy increment and reversing motion reverses the signed proxy.

### Y5. Persistent crustal-domain context

**Status:** implemented in library version 1.12.0 as material-origin cohorts
and a final-only sample map in `CRDM`. IDs do not identify connected regions,
plates, geological terranes, cratons, or ancient provenance.

**Requirements**

- Preserve stable domain IDs and their mapped extent through plate motion,
  resampling, accretion, and subduction.
- Record YAEE-supported properties such as oceanic/continental class, crustal
  thickness, and oceanic formation age, with time and units.
- Distinguish a YAEE-defined terrane or crust domain from an externally
  supplied geological province.
- Represent unknown strength, layering, temperature, basement age, and
  composition as unknown; do not derive them from `rock_type`.

The initial cohorts are connected components of initial crust type, ordered
by their lowest sample number. Each resampling's newly gap-filled oceanic
components get new IDs, ordered by minimum sample number; surviving crust
keeps the ID of the categorical source sample. Rift and collision transfer
preserve IDs. Resampling records cohort disappearance only when no sample
remains. `CRDM` maps final samples only: it does not store intermediate maps,
partial loss, area totals, or geological outlines. Resampling uses the
dominant categorical source and does not retain minority ancestry.

**Enables downstream**

- Candidate terrane tracking and material-context filters for collision,
  subduction, and spreading features.
- Joining hypothetical magmatic events to oceanic or continental domains.
- Applying explicit downstream craton or ancient-domain priors.

**Does not establish**

- Cratons, shields, platforms, rock lithology, rheology, or deep-time
  provenance. YAEE's 250 My tectonic history cannot recover those.

**Acceptance**

- A controlled accretion test retains the identity/provenance of each
  participating domain and records the domain's participation. Whole-cohort
  disappearance is recorded; partial material loss is explicitly unavailable.

### Y6. Resolution, provenance, and availability metadata

**Status:** satisfied by the version 1.12.0 output contract. The datafile
specification now states the shared provenance and uncertainty policy and
clarifies the `COLL` zero-centroid availability sentinel. Existing fields and
flags cover the remaining requirements; no new metadata section is needed.

**Requirements**

- Every geometry/history record states its coordinate frame, units, spatial
  support/resolution, time support, and interpolation method.
- Distinguish an unavailable quantity from a valid zero.
- Mark values as YAEE simulation outputs, derived summaries, or downstream
  assumptions.
- Store uncertainty or a documented reason when no estimate is available.

**Enables downstream**

- Resampling cues onto a consumer's own grid without treating YAEE samples as
  feature vertices.
- Combining YAEE events with independent magmatic, sedimentary, or ancient
  domain models while preserving provenance.

**Acceptance**

- A reader can tell, from the data specification alone, which values are
  instantaneous, accumulated, event-based, inferred, or unavailable.

## B. Downstream feature-system features

Each downstream feature consumes the YAEE outputs listed below and may add
independent scenario inputs. It produces candidate records and/or geometry on
the consumer's own spatial representation. A candidate is not required to
become a feature: rejected, absent, or unknown are valid outcomes.

### D1. Candidate tectonic-setting classifier

**Requires:** `Y1`–`Y3`; current `PATH`, `PLAT`, and `BKIN` can bootstrap
endpoint-only classifications.

**Produces:** time- and location-qualified candidate segments for convergence,
divergence, lateral motion, subduction, collision, rifting, and spreading, with
evidence references and confidence/unknown status.

**Enables:** D2–D5 and D7. It must not label a motion segment as a confirmed
fault, volcano, trench, or basin.

Use horizontal proxy magnitude to rank candidate intensity only within the
same YAEE process channel and documented run configuration. Do not compare
proxies as if they were measured strain across different processes. Treat a
valid zero as no modeled increment and an unavailable proxy as no evidence.

### D2. Orogen, shortening, buckle, and fold candidate generator

**Requires:** `Y1`–`Y4`; `Y5` improves domain/material context. Buckle geometry
also needs explicit wavelength, amplitude, phase, material contrast, and
deformation-style assumptions.

**Produces/enables:** candidate mountain-belt zones, shortening directions,
fold-axis trends, and optional stylized fold geometry. The fold-axis heuristic
is approximately perpendicular to shortening only for simple orthogonal
shortening.

**Must not:** equate `fold_direction` with a fold crest, or copy YAEE elevation
as mountain geometry.

Use the Y4 subduction/collision shortening proxies to rank candidate zones and
orient a simple shortening heuristic. Do not use proxy magnitude as fold
amplitude, belt width, or physical strain.

### D3. Fault candidate and geometry generator

**Requires:** `Y1`–`Y4` plus downstream assumptions for localization, slip,
fault sense, trace, dip, rake, segmentation, and displacement.

**Produces/enables:** separate candidate normal, reverse/thrust, and
strike-slip systems. Transform candidates additionally require oceanic
spreading-system context from D7.

**Must not:** infer a mapped fault or fault plane from plate-boundary motion
alone.

Y4 deformation proxies may prioritize candidate areas, but do not establish a
fault trace, slip, rake, or displacement.

### D4. Subduction-system candidate generator

**Requires:** `Y1`–`Y3`, crust context from `Y5`, and explicit assumptions or
models for slab properties and sediment/magma processes.

**Produces/enables:** candidate subduction episodes and, only with added
processes, slab geometry, trench, accretionary prism, forearc, volcanic arc, and
back-arc basin.

**Must not:** infer eruption from subduction, or infer prism/forearc/back-arc
from a boundary line alone.

### D5. Collision, suture, and terrane generator

**Requires:** `Y1`, `Y3`, `Y5`; `Y4` improves shortening and uplift context.

**Produces/enables:** candidate collision zones, contact/suture traces,
terrane outlines, and accretion relationships.

**Must not:** treat a `COLL` centroid, influence radius, surviving footprint, or
final `PATH` as a suture or terrane boundary.

Use a collision closure proxy only as an event-level tendency unless its
documented spatial support says otherwise; the current TEVT collision geometry
is a pair-wide point set, not a local strain field.

### D6. Basin and vertical-response generator

**Requires:** `Y3`–`Y4` plus a selected mechanism: flexure/loading for a
foreland basin; independent thermal, inherited-structure, or other scenario
models for intracratonic basins; sediment and water assumptions for basin fill.

**Produces/enables:** candidate foreland, plate-interior, or intracratonic
basins and process-attributed uplift/subsidence fields.

**Must not:** infer basin identity, cause, or geometry from YAEE lows alone.

Use exact Y4 vertical increments as candidate-model forcing only when the
downstream mechanism and datum are specified. The increments do not supply a
flexural/basin response.

### D7. Rift and oceanic-spreading generator

**Requires:** `Y1`–`Y3`, `Y5`; extension budgets from `Y4` improve event scale.

**Produces/enables:** candidate rift systems, spreading axes, ridge segments,
active transforms, and—only with past transform offsets and plate history—
inactive fracture-zone traces. Graben, horst, and rift-shoulder geometry
requires explicit fault/block and vertical-response rules.

**Must not:** infer a realized rift from `rifting_rate_per_my`, or a ridge from
`ridge_elevation_km` or `ridge_direction` alone.

Use Y4 rift-opening proxies to rank/size only procedural candidate settings
within their stated interval; combine them with TEVT split anchors/traces, and
do not interpret them as geological extension or fault displacement.

### D8. Independent magmatic-source and event generator

**Requires:** an explicit seeded scenario prior or independent mantle/magma
model. YAEE tectonic context may condition event placement but is not evidence
that a source or eruption exists.

**Produces/enables:**

- hotspot/source locations, lifetimes, and optional motion;
- flood-basalt, large-igneous-province, and oceanic-plateau events with
  footprint, volume, duration, and composition assumptions;
- magma/eruption events that can be associated with candidate arcs, rifts,
  ridges, or hotspots.

**Needs for hotspot tracks:** source persistence plus plate-motion history
(`Y1`–`Y2`). **Needs for provinces:** an independent large-volume magmatic
event. **Must not:** infer a plume or province from a high, plate setting,
`rock_type`, or seed.

### D9. Volcanic-edifice generator

**Requires:** D8 eruption events with vent location, timing, supply, volume,
style, and material assumptions; YAEE boundary settings may be optional
context.

**Produces/enables:** stratovolcano/composite-cone, shield, fissure/rift-field,
and caldera candidates/geometry, each selected by explicit eruption and
construction/collapse rules.

**Must not:** infer an edifice or eruption from an arc candidate, rift, hotspot,
or sampled elevation high.

### D10. Ancient-domain and craton scenario generator

**Requires:** independent initial-condition priors or external age/provenance
data. `Y1`/`Y5` can track domains after they are supplied but cannot determine
ancient craton identity.

**Produces/enables:** assumed stable cratons, exposed shields, covered
platforms, and optional plate-interior basin settings with explicit age,
stability, and cover assumptions.

**Must not:** classify a current plate or quiet-looking region as a craton,
shield, or platform from YAEE output alone.

### D11. Independent feature-geometry assembler

**Requires:** candidate records from D1–D10, their provenance/uncertainty, and
the consumer's chosen grid or vector representation.

**Produces:** feature geometry, separate from YAEE's native sample mesh and
elevation, with deterministic seeded detail and declared scale.

**Acceptance:** changing the downstream terrain resolution changes only how
features are represented, not their event identity or intended world-space
location; generated geometry does not claim validation solely because it used
YAEE cues.

## Dependencies and suggested order

```text
Y1 stable identities ─┬─> Y2 motion history ─> Y3 event traces ─┐
                      └─> Y5 domain context ────────────────────┤
Y4 process budgets ────────────────────────────────────────────┤
Y6 provenance/resolution ──────────────────────────────────────┘
                                  |
                                  v
                 D1 candidate tectonic settings
                    |             |             |
                 D2/D3         D4/D5          D7
              folds/faults   subduction/     rifts/ridges
                              collisions
                    |             |             |
                    +-------> D6 basins <-------+
                                  |
          independent scenario --+--> D8 magmatic events --> D9 volcanoes
          independent ancient-domain priors --> D10 cratons
                                  |
                                  v
                         D11 geometry assembler
```

Recommended first history increment: `Y1` plus `Y2`, followed by one
well-specified `Y3` event type. Keep each event type independently testable;
do not attempt to add every physical process in one release. D8 and D10 are
separate scenario systems, not conclusions from YAEE tectonics.

## Related documents

- [Feature guessing requirements](feature-guessing-requirements.md): shared
  contract and geological feature-by-feature cues and limits.
- [Datafile specification](datafile.md): exact current YAEE output contract.
- [Geological and tectonic feature glossary](../geological-feature-glossary.md):
  term definitions and geological conditions.
