# Requirements for downstream geological-feature guessing

## Scope and inference rules

This specifies inputs a downstream system can use to propose **candidate**
features and then construct its own geometry at its own resolution. A candidate
is a procedural hypothesis, not a geological observation or a claim of
geological truth. YAEE generates world data and coarse crust; it does not
generate feature meshes, detailed relief, or validated geological maps.

Keep these layers separate:

1. A plate setting or motion is a clue about a possible process.
2. A process history and material response are needed to decide whether a
   structure or landform formed.
3. Independent geometry generation turns that decision into the consumer's
   own feature representation.

The minimum cue below is a threshold for proposing a candidate, not enough to
make it credible. If it is absent, a consumer may use an explicit scenario
prior, but must label that assumption. Process/material/history requirements
are additional inputs for credible feature geometry.

Do not treat YAEE's coarse `elevation`, `SMPL` samples, `TRIS` edges, `PATH`
contours, or sample adjacency as sacred geology. They may help locate a
provisional YAEE-model cue or perform numerical lookup/interpolation. They do
not define geological topology or the downstream terrain surface. The consumer
chooses its own coordinates, geometry, and resolution.

## Shared minimum data contract

A downstream feature generator should accept or construct the following
feature-independent records. Coordinates must be independent of YAEE's terrain
triangulation.

| Contract field | Minimum meaning |
|---|---|
| Geometry | Spherical/world coordinates, a declared reference frame and units, and a geometry representation with a stated resolution/tolerance. Feature geometry is generated independently of YAEE sample or triangle edges. |
| Event identity and time | Stable event ID; start/end time and time span in My; event order; whether the record is an instant, interval, or inferred/assumed event. |
| Participants and roles | Stable plate/domain IDs through time, with roles such as overriding, downgoing, colliding, extending, or accreted. Final YAEE plate numbers are not persistent IDs. |
| Kinematics and deformation | Spatially varying signed boundary-normal and boundary-tangential velocity, with a stated sign convention. If accumulated horizontal values are estimates from YAEE's simplified rules, label them as process-specific displacement proxies, not physical strain. Include equation, time support, spatial support, provenance, uncertainty, and unavailable-data flags. |
| Vertical response | Process-attributed vertical increments/rates through time, with datum, footprint, mechanism, and uncertainty. Keep actual YAEE elevation changes separate by process rather than substituting final height. |
| Material and domain context | Crust/lithosphere type, thickness, age, strength/rheology, thermal state, layering, inherited structures, and sediment/magma context as available. Mark unknown values explicitly; do not substitute a coarse rock category for these properties. |
| Provenance and confidence | Source or scenario assumption for each event/domain/field, native resolution, interpolation method, uncertainty/confidence, and whether a value is YAEE output, a downstream model result, or independent input. |

### Availability in YAEE today

**Status (2026-12-20):** current through library 1.15.0 for the sections
listed. The requirements are a downstream contract, not a claim that
feature-engine implements them.

| YAEE output | Relevant use | What it does not supply |
|---|---|---|
| `META/config` | Run provenance and global model parameters, including radius, duration, time step, sample spacing, and tectonic rates/limits. | It does not say where a configured process occurred or prove an event. A seed is not a recoverable event log. |
| `SMPL` / `TRIS` | Coordinates and numerical lookup/interpolation support for YAEE-indexed attributes. | The samples and triangulation are not the required downstream geometry or authoritative geological connectivity. |
| `PLAT` | Final plate rotations; with a location and plate assignment, permits calculation of instantaneous endpoint velocity. | No motion path, persistent plate identity, or event history. |
| `PLIN` / `PlateLineage` | Stable plate identities, lifecycle events (creation, split, accretion, disappearance), and the final-label-to-identity map. | Run-local identity only: not geological provenance, terrane identity, or craton age. |
| `PMOT` / `PlateMotionHistory` | Exact per-step rigid rotations per stable identity, with time interval and resampling frame. | Plate motion only: no hotspot persistence, material tracking through accretion, or event-time boundary geometry. |
| `PATH` | Final plate-label boundary splines and final zero-elevation shoreline splines. | Both are final mesh-derived contours. `PATH` is not event-time boundary geometry, a fault trace, a suture, or sub-grid geology. |
| `BKIN` | Signed final boundary-normal and boundary-tangential relative speeds at the controls of kind-1 `PATH` paths, with local frame availability flags. | Endpoint snapshot only: no accumulated strain/displacement, past kinematics, or validated fault/process classification. |
| `SFRN` | Ordered unit-vector snapshots of YAEE-detected subduction-front components at each step end; stable overriding/downgoing `PLIN` identities; step interval; signed local normal/tangential relative speeds using step-start motion; explicit frame availability. | Independent snapshots, not episodes or tracks. Native sample-scale geometry only; no sub-grid detail, material trajectories, slab geometry, trench, fault, suture, or geological validation. |
| `TEVT` / `TectonicEventHistory` | Stable event ID equal to its `PLIN` event index; exact instant; collision/accretion links to `COLL` and `PLIN`; deterministic point sets for successful collision transfers; one actual `RiftAt` seed-sample anchor per split child; mesh-derived ordered child-boundary components when resolvable; local signed rift motion where the frame is available. | Collision points are pair-wide YAEE collision-front samples at the detecting step end before forced resampling; if one plate-pair event transfers several terranes, the same point set is repeated for each accretion record. They are not an ordered line, terrane outline, or proven suture. A rift anchor is a split-generator placement cue, not a boundary vertex, rift axis, fault, or geological observation. A rift event may have zero boundary components at native sample scale. No collision local signed frame is stored. |
| Y4 `ATTR` budgets/proxies and `DPRX` | Six exact per-sample vertical increments; per-sample subduction shortening/lateral displacement proxies with an availability mask; pair-level collision-closure proxies; and one-following-step rift-opening projections linked to `TEVT`. | Horizontal values are YAEE-model proxies, not physical strain. Subduction vectors are accumulated front-rate projections, collision closure is pair-level, and rift opening projects split-time speed over one step only. Use each field's units, equation, time/spatial support, process channel, and availability; do not infer missing history. |
| Y5 `CRDM` / `CrustDomainHistory` | Final sample-to-stable-material-origin cohort IDs; each cohort's crust type, initial/gap-fill origin kind and time, deterministic component key, disappearance when no sample remains, and collision-transfer links for cohorts represented in transferred samples. | Final map only: no intermediate extents, partial loss, area totals, or domain boundaries. IDs are not connected regions, plates, geological terranes, cratons, or ancient provenance. Same-crust interpolation retains only the categorical dominant source ID and loses minority ancestry. |
| `COLL` / `CollisionHistory` | For each recorded accreted-terrane collision: event time, aggregate area, centroid, convergence direction/speed, influence radius and peak surge; surviving sample-indexed influence/fold footprint. | Not every collision attempt; no event duration or terrane outline. Footprints follow surviving material and can be diffuse or empty. `TEVT` adds a collision-front point set, not a connected contact/suture line. |
| Per-sample `ATTR`s | `plate`, `crust_type`, `thickness`, `elevation`, `oceanic_age`, `ridge_direction`, `orogeny_age`, `orogeny_type`, `fold_direction`, `uplift`, `rock_type`. Useful as provisional spatial/context cues. | Not process histories or independent geological observations. `uplift` is subduction uplift in the last step; `orogeny_*` are YAEE model classifications; `fold_direction` is a model-specific convergence cue; `rock_type` is only igneous/metamorphic/sedimentary. |

Interpret `BKIN` with its flags: a zero component whose frame is unavailable
does not mean zero motion. Negative normal speed means convergence and positive
means divergence under the `PATH` PlateA-to-PlateB normal convention.
Tangential speed is signed in increasing path-control order. A convergent
normal is a local shortening axis; in a simple orthogonal-fold heuristic, fold
axes trend roughly perpendicular to shortening. YAEE's per-sample
`fold_direction` is **not** actual fold geometry or a fold-axis trend.

`COLL.Time` identifies the recorded collision instant, not its duration or a
continuous collision history. `TEVT` collision points are sampled after the
step's advance and before the forced resampling; their ordering is only a
canonical point-set order. A `TEVT` rift record is an instant snapshot of the
post-split labels and the newly assigned child motion. `PLAT` and `BKIN`
describe the final state, not the route taken to reach it. Never fill a history
by extrapolating the endpoint snapshot.

### Using horizontal change proxies

Y4 horizontal values help a downstream system **rank, locate, and orient
candidate features**, not recover physical strain or deformation mechanics.
Keep each process channel separate and compare values only within that channel
and compatible run/resolution settings.

- `subduction_shortening_proxy_km` is a net vector in km attached to surviving
  overriding-side samples. Its direction is a convergence cue; its magnitude
  can cancel across changes in direction. Use its mask
  `subduction_proxy_availability` to distinguish no support from a valid zero.
  It covers only YAEE-detected subduction fronts.
- `subduction_lateral_proxy_km` is the corresponding signed, net tangential
  displacement cue. Use it to rank/characterize obliquity, not infer fault
  slip.
- `DPRX` collision shortening is one accumulated scalar for a plate-pair
  detector interval, linked to one or more successful terrane transfers. Its
  centroid/direction come from the first linked `COLL` event. Use it to rank
  that pair-level collision tendency; **do not distribute it over collision
  points as a local strain field**.
- `DPRX` rift opening is a projection of split-time boundary speed over only
  the following simulation step. Use it as a near-event opening tendency with
  the matching `TEVT` anchor/trace, not as run-long extension.
- For a simple shortening heuristic, fold crests trend approximately
  perpendicular to shortening. This is only an orientation rule; do not use a
  displacement proxy as fold amplitude, wavelength, belt width, or fault slip.
- Exact vertical-budget attributes are actual elevation increments made by
  their named YAEE process. They can be inputs to a downstream response model,
  but do not by themselves prove a basin or landform.

An unavailable proxy is not zero. Every proxy must retain its process,
equation, sign convention, time support, spatial support, material-following
rules, and uncertainty/provenance when copied, accumulated, filtered, or
resampled by a downstream system. If those semantics are not present in the
file specification, do not infer them from the field name.

## Feature requirements

For each entry, **Guess cue** is the minimum for proposing placement;
**Geometry inputs** lists extra process/material/history needed for credible
construction; **YAEE** lists relevant current output; and **Limit** is a
mandatory safe-inference rule. “Scenario prior” means an explicit optional
assumption independent of YAEE evidence.

### Mountain building and shortening structures

| Candidate | Guess cue | Geometry inputs | YAEE cues | Limit |
|---|---|---|---|---|
| Mountain belt / orogen | Spatially coherent shortening/uplift process over an interval, or a dated collision event with a location and orientation. | Convergence duration/migration, accumulated physical strain, crustal thickness and strength, thermal/loading history, deformation width, magmatic/metamorphic history, erosion and burial. | `BKIN` is endpoint motion; `SFRN` is step-snapshot motion; Y4 subduction-shortening and vertical-budget attributes add process-specific cues; `DPRX` adds pair-level collision closure. `COLL`, `orogeny_type/age`, `fold_direction`, and `thickness` remain provisional. | Do not infer a range outline, height, plateau, or preserved orogen from a proxy, `COLL` radius, `orogeny_type`, or high `elevation`. |
| Shortening / buckling | A spatial shortening axis and accumulated shortening over a time interval. | Physical strain history/distribution; layer thickness, competence contrast, detachment, rheology, temperature, pressure, fluids, and inherited weaknesses. | `SFRN` gives step-local shortening direction; `subduction_shortening_proxy_km` approximates accumulated overriding-side front displacement; `DPRX` gives pair-level collision closure; `fold_direction` is another model cue. | Do not infer physical strain or buckling from a proxy alone. Shortening direction is not fold-axis trend; simple orthogonal folds trend roughly perpendicular. |
| Folds | Localized or distributed shortening plus a deformation interval. | Mechanical layering, accumulated strain, wavelength/amplitude, fold shape, vergence, and fault interaction. | `fold_direction`, `COLL` fold vectors, `orogeny_*`, and convergent `BKIN` are orientation/setting clues only. | Do not treat `fold_direction` as an observed fold axis, fold surface, wavelength, or amplitude. |
| Fold-thrust belt | Sustained shortening across a spatial belt, with deformation direction and domain context. | Fault/fold sequence, detachments, stratigraphy, thrust dips/vergence, displacement, mechanical stratigraphy, and shortening history. | Collision and convergence cues above may motivate a candidate belt. | Do not infer thrust sheets, fold spacing, or belt boundaries from a boundary line or sample topology. |

### Faults

Each fault candidate requires a spatially localized deformation event and its
slip sense. Credible geometry additionally needs fault trace/surface, dip,
rake, slip/displacement history, segmentation, branching, width, local stress,
failure/friction properties, inherited discontinuities, and material response.

| Candidate | Minimum cue and YAEE relevance | Limit |
|---|---|---|
| Normal fault | Extension across a localized zone through time. Final divergent `BKIN` and a final plate-boundary `PATH` can cue a present boundary neighborhood. | Do not infer a normal fault, its dip, or a graben from positive `BKIN` alone. |
| Reverse fault | Localized shortening and reverse-sense slip history. Convergent `BKIN` or `COLL` convergence can cue a setting. | Do not infer reverse slip or a fault trace from convergence alone. |
| Thrust fault | Reverse slip with low-angle geometry, plus a localized shortening event. YAEE has no fault dip or slip surface. | Do not label every convergent boundary or collision cue a thrust. |
| Strike-slip fault | Localized lateral shear through time. Non-zero tangential `BKIN` can cue endpoint shear; dominant tangential over normal motion is only a kinematic comparison. | Do not treat a plate boundary or a tangential-speed cue as a mapped strike-slip fault, transform, or fault displacement. |

### Subduction system

At minimum, a candidate subduction system needs a located convergent
oceanic-lithosphere boundary and evidence/assumption about which side descends.
`SFRN` supplies a YAEE-model front snapshot with participant roles and local
kinematics; combine it with crust context before treating it as an oceanic
candidate. Each record spans one step and does not continue an episode.
Credible system geometry requires the time-varying interface and slab, slab
age/dip/length/thermal state, rollback or advance, upper-plate history, and
sediment and material context. YAEE's `SFRN` step snapshots, convergent `BKIN`, final `PATH` and
`PLAT`, crust context (`crust_type`, `oceanic_age`, `thickness`), and
`orogeny_type`/`uplift` are provisional setting/response cues only.

| Candidate | Additional requirements for credible geometry | Limit |
|---|---|---|
| Descending slab / subduction zone | Slab identity, interface, dip, length, thermal evolution, descent and rollback/advance history, and overriding-plate response. | Do not infer a slab or subduction episode from an `SFRN` step snapshot, endpoint convergence, YAEE uplift, or global subduction parameters. |
| Trench | Event-time trench trace, plate-bending profile, width/depth, migration, and sediment context. | Do not infer a trench trace/profile from `SFRN`, `trench_elevation_km`, a sampled low, `PATH`, or a plate boundary. |
| Accretionary prism | Incoming sediment volume/properties, accretion versus subduction/erosion partition, wedge mechanics and evolving margin geometry. | Do not infer a prism from a subduction candidate or `sediment_accretion_km_per_my`; that config rate fills inactive YAEE trenches and is not sediment supply. |
| Forearc | Trench-to-arc relation, upper-plate structure, forearc loading/subsidence/uplift, and sediment history. | Do not infer a forearc merely as a fixed-width strip beside a boundary or between a guessed trench and arc. |
| Volcanic arc | Melt production, slab-fluid transfer, mantle-wedge state, ascent/plumbing, vent/eruption locations and histories, and arc-relative geometry. | Do not infer that magma erupted from a subduction setting, `orogeny_type == Andean`, `uplift`, or `rock_type`. YAEE's `rock_arc_uplift_km_per_my` is a classification threshold, not an eruption record. |
| Back-arc basin / extension | Extension behind an independently located arc; rollback/arc-relative kinematics, upper-plate rheology, faults, subsidence, and optional magmatism/oceanization. | Do not infer a back-arc basin from divergence unless it is spatially and historically behind an arc; no such relationship is stored by YAEE. |

### Collision, sutures, terranes, and basins

| Candidate | Guess cue | Geometry inputs | YAEE cues | Limit |
|---|---|---|---|---|
| Continent-continent collision | Located convergence between continental domains through time, or a YAEE `COLL` record for a collision with accretion. | Pre-collision ocean history, persistent participants, contact evolution, underthrusting, physical strain, crustal architecture and rheology. | `COLL` aggregates; `TEVT` collision-front point sets; `DPRX` pair-level collision closure; crust and orogeny cues. | Do not infer an intervening ocean, full collision sequence, local strain field, or contact line from a centroid, point set, or proxy. |
| Suture | Event-time connected contact geometry where an ocean closed, with the participating domains identified. | Contact segments/topology, oceanic remnants if modeled, offsets, width, and later reworking. | `TEVT` supplies a YAEE collision-front point set linked to each recorded accretion, but not a connected contact line; final `PATH` is not a suture. | Do not infer a suture from collision points, `PATH`, a final plate boundary, or the `COLL` footprint. |
| Accreted terrane | A dated accretion event and a candidate participating block. | Independent block outline, provenance, crustal type/composition/age, pre-accretion trajectory, stratigraphy, and boundary history. | `COLL` gives event time and aggregate area/centroid/direction/speed/radius; surviving sample footprint is current sample-space only. | Do not treat the centroid, influence radius, or surviving footprint as a terrane outline or provenance record. |
| Foreland basin | A located orogenic load adjacent to a candidate basin area, with a subsidence/accommodation hypothesis. | Load magnitude/migration, flexural rigidity, subsidence/forebulge response, sediment supply/transport/fill, water level and preservation. | `COLL` and orogeny cues can motivate a hypothesis; YAEE `elevation` may be examined only as a numerical model cue. | Do not infer a basin from low YAEE elevation, or derive basin geometry/fill from convergence or collision influence radius. |

### Extension and oceanic spreading structures

| Candidate | Guess cue | Geometry inputs | YAEE cues | Limit |
|---|---|---|---|---|
| Continental rift | Located extension through time in a continental domain. | Extension magnitude/history, lithospheric thinning/rheology, fault architecture and polarity, segment/branch evolution, thermal response, magma supply, and oceanization outcome. | `TEVT` records split anchors/traces; `DPRX` projects split-time opening speed over the following step; `BKIN` is final motion only. | A split anchor/trace/proxy is not a fault system, graben, or proof of geologic rifting; `rifting_rate_per_my` alone remains only a model rate parameter. |
| Graben | A candidate rift/extension zone plus down-dropped fault-bounded block geometry. | Normal faults, polarity, block displacement/tilt, subsidence and material response. | At most candidate extension cues; `elevation` is not terrain truth. | Do not infer a graben from a sampled low, mesh-connected low region, or divergent boundary alone. |
| Horst | Candidate extension zone and relatively uplifted fault-bounded block geometry. | Bounding fault surfaces, displacement, block tilt and regional datum/response. | At most candidate extension cues. | Do not infer a horst from high samples or mesh topology. |
| Rift shoulder | Candidate rift with a flank-uplift mechanism. | Flexural/isostatic response, faulting, thermal history, lithospheric properties and erosion. | Candidate extension and model elevation only. | Do not infer a shoulder from a nearby rift cue or high YAEE elevation. |
| Mid-ocean ridge | Located divergence and oceanic crust creation through time. | Axis/segment evolution, spreading rate/history, magma supply, thermal state and bathymetric profile. | `crust_type`, `oceanic_age`, `ridge_direction`, divergent `BKIN`, `PATH` and `PLAT` can cue YAEE modeled spreading. | Do not use `ridge_elevation_km` as a ridge location or `ridge_direction` as an axis trace; do not treat YAEE elevation as bathymetric truth. |
| Oceanic transform | Located oceanic boundary segment with predominantly lateral relative motion through an interval, linked to spreading-system geometry. | Ridge/segment offsets, active section, slip history, endpoints and transform evolution. | Oceanic crust context and endpoint tangential `BKIN`/`PATH` are candidate cues. | Do not infer a transform from all strike-slip motion or endpoint shear without oceanic context and boundary-system history. |
| Fracture zone | A historical transform/offset and subsequent seafloor motion that preserves its inactive trace. | Trace, age, offset/spreading history and preserved bathymetry. | `oceanic_age` and `ridge_direction` may provide broad model fabric context. | Do not infer an inactive fracture zone from a current transform cue, ridge direction, or mesh edge. |

### Magmatic provinces and hotspot-related features

These features need an optional, independent magmatic source/event or an
explicit scenario prior. Plate tectonics alone does not establish a mantle
plume, large igneous province, hotspot, or eruption.

| Candidate | Guess cue | Geometry inputs | YAEE cues | Limit |
|---|---|---|---|---|
| Oceanic plateau | Independent large-volume magmatic event located on oceanic crust. | Source/process, magma volume/rate/duration/composition, emplacement footprint, crustal thickening, thermal/loading and subsidence history. | `crust_type`, `thickness`, `rock_type`; elevation only as a provisional model value. | Do not infer a plateau or plume from a broad high, crust thickness, plate motion, or `rock_type`. |
| Continental flood-basalt province | Independent large-volume magmatic event on continental crust. | Magma source, volume/duration/composition, fissure locations, flow stacking/stratigraphy, crustal interaction, loading/subsidence. | Continental context and coarse `rock_type` only. | Do not infer a province from igneous `rock_type`, elevation, rifting, or a boundary setting. |
| Oceanic flood-basalt province | Independent large-volume magmatic event on oceanic crust. | Source, magma volume/duration/composition, emplacement geometry, crustal thickening, thermal/loading history. | Oceanic context and coarse `rock_type` only. | Do not infer one from oceanic crust, an oceanic plateau candidate, or ridge generation. |
| Hotspot | An independently specified localized, persistent magmatic source and plate-relative history. | Source location/motion/persistence, mantle melting, plate trajectory through time, melt supply and uncertainty in source stability. | `PLAT` can give endpoint rotation when joined to final plate geography; no source is recorded. | Do not infer a hotspot/plume from plate motion, seed, endpoint rotation, or a high. |
| Seamount / volcanic island | Independent magma emplacement at a specified vent and time. | Eruption volume/style/composition, edifice construction, subsidence, erosion and sea-level context. | YAEE elevation and `rock_type` are not edifice observations. | Do not infer a volcano from a sampled high, `rock_type`, or boundary location. |
| Hotspot track / seamount-island chain | Persistent localized source plus plate motion relative to it over an interval. | Source persistence/migration, plate-motion history, vent locations/ages, magma volumes, subsidence and erosion. | Final `PLAT`, `oceanic_age`, and `ridge_direction` are only endpoint or YAEE-generated context. | Do not infer a hotspot track, age progression, or source from a chain-like pattern in YAEE samples or endpoint motion. |

### Volcanism and volcanic morphology

For all volcanism, the minimum candidate cue is an explicit magma-generation
and eruption assumption or independent evidence of magma reaching the surface.
A plate setting is not evidence that magma erupted. Credible outputs require
magma volume/composition/volatile content, ascent and plumbing, vent location,
eruption timing/style, and the relevant crustal context.

| Candidate | Additional geometry/history needed | YAEE relevance and limit |
|---|---|---|
| Volcanism / eruption | Melt production and supply, plumbing, volatile content, eruption events/volumes/styles, vent locations and subaerial/submarine context. | YAEE has no magma or eruption record. Do not infer eruption from subduction, divergence, uplift, `orogeny_type`, or `rock_type`. |
| Stratovolcano / composite cone | Repeated eruption history; lava/fragmental deposit proportions and properties; summit crater, flank vents, edifice scale, collapse and erosion. | No morphology-specific YAEE cue. Do not infer a cone from an arc candidate or igneous category. |
| Shield volcano | Sustained fluid-lava supply, eruption duration/volume, overlapping flow geometry, vent distribution and scale. | No morphology-specific YAEE cue. Do not infer a shield from hotspot, oceanic setting, or igneous `rock_type`. |
| Fissure / rift volcanism | Open/propagating fissure or dike connected to magma, extension history, eruption sequence, vent line and flow emplacement. | A rift/divergent cue is not an eruption cue. Do not infer fissure volcanism from `rifting_rate_per_my`, positive `BKIN`, or `PATH`. |
| Caldera | Magma reservoir and withdrawal/eruption volume, roof structure, ring faults, collapse sequence and post-collapse activity/fill. | No YAEE caldera cue. Do not infer a caldera from a depression, low elevation, circular sample pattern, or volcanic setting. |

### Vertical-motion and stable-interior domains

| Candidate | Guess cue | Geometry inputs | YAEE cues | Limit |
|---|---|---|---|---|
| Broad tectonic uplift | A spatially coherent, process-attributed vertical displacement/rate over a specified interval and datum. | Mechanism (flexure, thickening, loading, thermal/dynamic/isostatic response, etc.), amplitude, wavelength, duration, material state and erosion/sedimentation. | Y4 budget attributes report YAEE-applied vertical changes by process; current `uplift` remains last-step subduction rate; `COLL` has event surge/footprint. | Do not infer broad uplift mechanism or actual topographic response from a process increment alone. |
| Broad tectonic subsidence | A spatially coherent, process-attributed downward displacement/rate over an interval and datum. | Mechanism, load/thermal/dynamic history, wavelength, duration, lithosphere response, sediment/water loading and infill. | Y4 attributes separate dampening, trench formation, sediment filling, and erosion changes; they are YAEE-applied changes, not a general subsidence field. | Do not infer subsidence cause or a basin from low `elevation`, a proxy, oceanic age, or a final contour. |
| Craton | An independently defined long-lived continental domain with evidence/assumption of persistent stability. | Domain identity/history, basement age/composition, lithospheric thickness/strength/thermal state, reactivation and disruption history. | `crust_type`, `thickness`, and low YAEE `orogeny_type` activity are coarse model context only. | Do not infer a craton from a current plate, a low-strain-looking region, age-free continental crust, or elevation. |
| Shield | A cratonic domain plus an independently established exposed ancient basement region. | Basement provenance/age, exposure versus cover, exhumation/erosion and later overprinting. | No basement age or exposure record; `rock_type` is not lithology. | Do not infer a shield from continental crust, high ground, or a craton candidate alone. |
| Platform | A cratonic/basement domain with a relatively undeformed sedimentary cover relationship. | Basement-cover contact, cover age/thickness/stratigraphy, deformation and burial history. | No cover or stratigraphy attribute. | Do not infer a platform from low relief, `rock_type == sedimentary`, or stable plate motion. |
| Intracratonic / plate-interior basin | A located subsiding basin within an independently defined craton or plate-interior domain. | Subsidence mechanism/history, inherited structures, flexure/thermal/dynamic forcing, sediment supply/stratigraphy, water, burial and preservation. | YAEE elevation may only prompt a hypothesis; plate labels are not craton identity. | Do not infer an intracratonic basin from low YAEE elevation, plate interior, `TRIS` connectivity, or a sedimentary rock category. |

## Staged implementation priorities

Keep all feature geometry downstream. Do not add mountain/volcano meshes or
modify YAEE elevation or its mesh for this feature work.

1. **Low-cost downstream/documentation work:** implement the shared contract,
   explicit unknown/provenance fields, independent spherical coordinates, and
   candidate records that preserve the distinction between YAEE cue and
   scenario assumption. Consume `BKIN` flags and signed components correctly;
   treat `PATH`, `COLL` footprints and `ATTR`s as provisional cues only.
2. **Low-cost data-model additions, if separately approved:** stable event IDs,
   participant/role IDs, event start/end times, and explicit data provenance
   can make existing event-like outputs easier to join. These additions do
   not create missing geological processes or histories. Any YAEE output or
   schema change requires its own scope and compatibility review.
3. **Major process/history work:** time-resolved plate-boundary and event
   histories; persistent plate/domain identity; accumulated strain and
   displacement; event-time contact/suture geometry; slab, fault and fold
   mechanics; material/rheology and thermal state; magmatic sources/eruptions;
   flexure and broad vertical response; and sediment/erosion/preservation.
   These are substantial independent process models, not deductions from
   present `BKIN`, final `PATH`, or YAEE relief.
4. **Consumer-specific geometry:** after candidate decisions and required
   process inputs exist, construct faults, basins, volcanic edifices and other
   feature geometry at the consumer's chosen resolution, with uncertainty and
   provenance. Do not copy YAEE terrain or claim the resulting geometry is
   geologically validated solely because it used YAEE cues.

Related definitions and current field semantics: [geological feature
glossary](../geological-feature-glossary.md), [strict mesh-ignoring and
spatialized readiness assessments](../tectonic-feature-generation-readiness.md),
and [datafile specification](datafile.md), especially `PLAT`, `COLL`, `PATH`,
`BKIN`, and `ATTR`. The proposed producer and downstream implementation
features, their requirements, and their dependency order are in the
[feature-cue roadmap](feature-cue-roadmap.md).
