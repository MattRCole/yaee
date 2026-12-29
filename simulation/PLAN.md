# simulation plan

The plan for the `simulation` module: the history and society layer of the
yaee world pipeline. It turns a static yaee world (with optional feature,
erosion, and climate attributes) into a running, queryable history with
journaled mechanisms, GM overrides, branching, and fine detail materialized on
demand. It follows [docs/vision.md](../docs/vision.md) and
[docs/project-direction.md](../docs/project-direction.md); the research notes
under [docs/research/simulation/](../docs/research/simulation/) are the method
background, not a specification.

The guiding principles for decisions not yet fixed by a contract are in
[docs/design-principles.md](docs/design-principles.md).

## Status

Version `0.14.0-alpha`. These milestones are done:

1. The kernel and the subsistence vertical slice (0.1.0-alpha).
2. The mechanism registry and scheduler; the plural entity and relation store
   (0.2.0-alpha).
3. Entity and relation lifecycle and as-of queries (0.3.0-alpha).
4. First-class beliefs with snapshot history (0.4.0-alpha).
5. Information transport and tellings (0.5.0-alpha).
6. Rivers, freshwater, and land-use substrate (0.6.0-alpha).
7. Lakes and depressions (0.7.0-alpha).
8. Flora, fauna, and carrying capacity (0.8.0-alpha).
9. Records and richer tellings (0.9.0-alpha).
10. Needs, resources, and scarcity (0.10.0-alpha).
11. Dynamic game and forest stocks (0.11.0-alpha).
12. Migration and satellite founding (0.12.0-alpha).
13. Institutions, offices, people, and raids (0.13.0-alpha).
14. Audit completeness: `Change` receipts, `Contributors`, and belief decay
    (0.14.0-alpha).

`go test ./...` in `simulation/` passes and covers config validation,
substrate construction, mechanism order and no-op invariance, entity and
relation invariants, relation lifecycle and as-of queries, first-class beliefs
and snapshot history, transport graph construction, telling travel time,
delivery, relay decay and hop limits, numeric drift, belief account aggregation
and error bars, records (automatic and GM), belief-driven decisions, river maps,
river and lake aggregation into substrate cells, biome classification,
flora/fauna derivation and overrides, ecology-driven carrying capacity, the
no-climate/no-hydrology fallback, multi-resource founding stocks, wet versus
dry satisfaction and scarcity, need-satisfaction growth scaling, scarcity
mortality, scarcity transition events, famine semantics with resources,
resource determinism and isolation, resource artifact validation, dynamic
game/forest founding, regeneration, harvest pressure, depletion event
transitions and recovery, wild-food and forest-fuel production,
effective-capacity growth, stock determinism/round trip/branch/snapshot
isolation, dynamic stock artifact validation, migration amounts, selection,
causes and recording, satellite founding and guards, multi-step satellite
determinism, round trips, and growing snapshots, `last_scarcity_event`
tracking, society chains at founding and satellite founding, chain ending,
census gating and chronicle authorship, frozen beliefs, lottery-driven raids
and guards, deterministic runs (including
100 years), journal invariants, causal chains, the three query views, artifact
round trips and errors, branch isolation, overrides, and materialization
conservation and the surprise budget.

The old 0.1.0-alpha output ordering changed: events now run in mechanism phase
order (all settlements' subsistence events, then all censuses, then all
abandonments) instead of being interleaved per settlement. Settlement state and
snapshots for a given world, config, and seed are unchanged; event IDs and
order differ. The version and artifact format version were bumped for this
change.

0.13.1-alpha fixes `strahlerOrders` in `rivers.go`: a receiver's order is its
largest donor order, plus one only when two or more donors share that largest
order, independent of donor processing order. Before the fix, a confluence
whose lower-order donors were processed before a higher-order donor could gain
too many orders (for example, donors of orders 1, 1, 2 produced order 3
instead of 2). The simulation artifact format is unchanged (12) because
Strahler order is derived by `simulation rivers` and is not stored in the
artifact; for a given seed, settlement state and events are unchanged, while
the artifact's `simulation_version` is now `0.13.1-alpha`.

0.14.0-alpha adds the audit trail: `Change` records for mechanism-attributed
state deltas (growth, stocks, ecology, belief decay), same-step `Contributors`
on multi-cause events, and a `belief-decay` mechanism with `belief_forgotten`
events and `BeliefDecayPerStep`. Artifact format version 13 adds the top-level
`changes` array. This changes the artifact bytes and the history for a given
seed because telling-derived beliefs now decay and can be forgotten.

Next work is the vertical slices below: deeper materialization and GM
operations, then full-scale runs and calibration. The mechanism registry,
entity store with society chains (institutions, offices, people), belief store
with accumulated accounts, transport graph, record store with chronicle
authors, multi-resource needs, river/lake/ecology substrate, dynamic stocks,
migration/satellite founding, and scarcity-driven raids are now in place for
later mechanisms and environment inputs to plug into.

## Representing a simulation: records and projections

feature-engine's insight is that a world can be represented as pure functions
of a query point; detail is recomputed analytically and levels nest as
coarse + residual bands. A simulation cannot do that, because history is
path-dependent and decisions are irreversible. The simulation keeps the same
*interface spirit* - answer any question at the level of detail asked for - by
splitting the world into three layers with different natures:

| Aspect | feature-engine | simulation |
|---|---|---|
| Source of truth | parameters + pure functions | append-only journal of events plus snapshots |
| Spatial detail | evaluate the same function at finer `SpacingKm` | materialize finer levels around agents/events; persist them |
| Refining a coarse answer | add residual bands; coarse answer is a prefix of the fine one | forward continuation from a checkpoint; coarse state is a *constraint* (record, estimate, event), not a prediction |
| Asking a new detail | pure query, nothing stored | read-only projections always; new materialized state only through commands, all journaled |
| Information vs shape | one stack, two channels (topology and oracle) | one journal, projections for truth, record, and belief |
| Extending the model | register a feature layer | register a mechanism in a phase, and add entities and relations |
| Determinism | same artifact + query = same answer | same world + config + input sequence = same artifact bytes on one architecture |
| Storage | small artifact, recompute detail | journal and snapshots; fine state only where materialized |

"Arbitrary detail" in the simulation therefore has two concrete meanings:

1. **Spatial and social detail** is materialized lazily where needed (settlements
   into households/agents, regions into local areas, events into scenes), with
   the coarse aggregate kept consistent through conservation and a surprise
   budget.
2. **Explanatory detail** is always available through projections: any fact
   decomposes into the events that produced it (`Explain` walks causes and
   consequences), into the views that hold it (truth, record, belief), and into
   explicit gaps when the model has no finer information. A query never invents
   a cause or a number it does not have.

Milestone 2 added the two structural pieces this needs: mechanisms that run in
declared phases with declared RNG streams, and entities with typed, time-scoped
relations so membership, authority, and territorial control are not fields on a
settlement and need not be territorial.

## Architecture

### Layering

```
yaee datafile (+ optional fengine/erosion/weather attributes)
        |
        v
  Substrate  (static, pure, coarse cells)
        |
        v
  Engine  (one branch)
    - clock: Time in days
    - mechanisms: []mechanism  (phase-ordered schedule)
    - journal: []Event  (truth layer, append-only)
    - settlements: coarse state
    - entities / relations  (plural social entities)
    - snapshots: []Snapshot  (state at each step)
    - patches: map[settlement]Patch  (materialized fine detail)
        |
        +--> Query / QueryEvents / Explain  (pure projections)
        +--> Advance / Override / Materialize / Branch / AddEntity / AddRelation  (journaled commands)
        +--> Write / Read  (SIMU artifact)
```

### Concrete components

- **Clock**: `Time` is int64 days; a step is `Config.StepDays` (default 365).
  Events and snapshots are timestamped in days.
- **Substrate**: builds a lat/lon cell grid from a `yaee.World` with
  `yaee.NewLocator`. Each cell reads 3x3 nearest samples for elevation and,
  when present, `temperature_c` and `precipitation`. When absent, it uses the
  documented fallbacks `30 - 55 sin²(lat) - 6.5 max(elev,0)` and
  `0.5 + 0.5 cos(2 lat)`. It also bins every world sample into its cell to
  count `LandSamples`, `RiverSamples` (land samples with `drainage_area >=
  Config.RiverMinDrainageKm2`), `RiverShare`, and `MaxDrainageAreaKm2`, and
  sets `Freshwater` to 1 for a cell with a river or lake sample, else clamped
  precipitation. Suitability is a heuristic product of temperature,
  freshwater, coast proximity, and elevation. Each cell also gets a deterministic `Biome`
  (`ocean`, `ice`, `tundra`, `alpine`, `boreal_forest`, `temperate_forest`,
  `temperate_grassland`, `shrubland`, `desert`, `savanna`, `tropical_forest`)
  from its temperature, precipitation, elevation, and land fraction, and
  distinct `Flora` (vegetation productivity) and `Fauna` (wild animal resource
  density) factors in `[0, 1]` derived from the biome, freshwater, temperature,
  and precipitation, or from optional `flora`/`fauna` attributes. Capacity is
  `CarryingCapacityPerKm2 * AreaKm2 * LandFraction * Suitability *
  (0.7*Flora + 0.3*Fauna)`; see `docs/ecology-contract.md`. The substrate
  records a SHA-256 `Hash` of its cells (including biome, flora, and fauna) and
  radius, and records which height, climate, drainage, lake, and ecology
  attributes it used. The sample-level river map (`rivers.go`) derives
  `RiverSegment`s with lat/lon, drainage area, Strahler order, and downstream
  receiver from `drainage_area` and `receiver`; see `docs/rivers-contract.md`.
  The sample-level lake map (`lakes.go`) reads erosion's `lake_depth` and
  `filled_elevation`; cells expose `LakeSamples`, `LakeShare`, `MaxLakeDepthKm`,
  and a lake sample also sets `Freshwater = 1`; see `docs/lakes-contract.md`.
- **Mechanisms** (`mechanisms.go`): a mechanism has a unique name, a `Phase`
  (lower runs first), an optional RNG stream number, and a step function.
  `orderedMechanisms` sorts stably by phase; `Engine` snapshots the ordered
  list. Built in: `ecology` (phase 5, stream 0), `subsistence` (phase 10,
  stream 2), `belief-decay` (phase 12), `information` (phase 15), `census`
  (phase 20), `migration` (phase 25, stream 0), `conflict` (phase 27, stream
  8), and `settlement-fate` (phase 30). The contract is
  `docs/mechanism-contract.md`.
- **Audit trail** (`audit.go`): at each mechanism step, the engine captures
  settlement state before and after and appends a `Change` for every settlement
  whose population, capacity, food, water, fuel, game, forest,
  need satisfaction, or scarcity changed, with the mechanism name, before/after
  values, events emitted for that settlement, and a reason. `Changes` and
  `QueryChanges` read it. Same-step enabling events are attached to
  `Event.Contributors` for multi-cause events. The `belief-decay` mechanism
  decays telling-derived beliefs and forgets them below confidence 0.1. The
  contract is `docs/audit-contract.md`; the principles are in
  `docs/design-principles.md`.
- **Founding**: candidates are cells with capacity at least
  `MinimumCapacity`, sorted by capacity descending then cell index; at most
  `MaxSettlements` are used. Each founds a settlement with 2% of capacity as
  population (at least 1), one year of food, one year of water
  (`pop * WaterConsumptionPerCapita`), one year of fuel
  (`pop * FuelConsumptionPerCapita`), `Game = clamp01(cell.Fauna)`,
  `Forest = clamp01(cell.Flora)`, `NeedSatisfaction = 1`, no `Scarcity`,
  and a deterministic name. Each settlement also gets an `Entity` of kind
  `settlement` and a society chain from `foundSociety`: a council institution,
  a speaker office, and a speaker person, plus for a literate settlement
  (founding RNG draw against `LiteracyRate`) a chronicle institution, a keeper
  office, and a keeper person, with `holds_office`/`office_of`/`located_at`
  relations. Resource stocks are `ResourceStock{Kind, Stock}` entries in fixed
  order food, water, fuel (`resources.go`).
- **Ecology mechanism**: per active settlement with positive population, in
  founding order, `Game` and `Forest` first regenerate toward the cell's
  `Fauna` and `Flora` densities by `GameRegeneration`/`ForestRegeneration`,
  then are harvested by `pressure = clamp01(population / max(1, capacity))`
  times `GameHarvestAtCapacity`/`ForestHarvestAtCapacity`. A transition below
  `carry * DepletionThreshold` journals `overhunting` or `deforestation` with
  `game`/`forest`, `carry_game`/`carry_forest`, and `harvest_share`;
  consecutive depleted steps do not repeat it. Details are in
  `docs/ecology-dynamics-contract.md`.
- **Entities and relations** (`entity.go`): entities have IDs, open-vocabulary
  kinds, optional names, created times, and attributes. Relations are typed
  edges (`member_of`, `subject_of`, `controls`, `claims`, `meets_at`, or any
  other kind) with `from_days`, optional `to_days`, and strength 0 to 1.
  Territorial control is an optional, non-exclusive relation, so a people or
  polity can have no territory, a polity can be nested in another, and a place
  can be controlled by several entities. Relations hold on `[from_days,
  to_days)`; ended relations stay in the artifact and journal. `AddEntity`,
  `AddRelation`, and `EndRelation` are journaled commands; `QueryRelations` and
  `AuthoritiesAt` read relations as of a time, and `Relations`,
  `RelationsFrom`, `RelationsTo` return the full history. The contract is
  `docs/entity-contract.md`.
- **Subsistence mechanism**: per settlement and step, a seeded harvest index
  `N(HarvestMean, HarvestStdDev)` clamped to `[0.05, 2.5]`; for each resource
  in fixed order food, water, fuel, demand (`pop * ConsumptionPerCapita`,
  `pop * WaterConsumptionPerCapita`, `pop * FuelConsumptionPerCapita`),
  production
  (`pop*YieldPerCapita*harvest + pop*GameYieldPerCapita*clamp01(s.Game)`,
  `pop * WaterYieldPerCapita * (0.5 + 0.5*clamp01(cell.Freshwater))`,
  `pop * FuelYieldPerCapita * (0.5 + 0.5*clamp01(s.Forest))`), available
  `= stockBefore + production`, satisfaction `= clamp01(available / demand)`,
  shortfall `= max(0, demand - available)`, stock after `= min(max(0,
  available - demand), StorageYears * demand)`; `NeedSatisfaction` is the least
  of the three satisfactions. Food shortfall causes famine deaths
  `min(pop, shortfall / ConsumptionPerCapita)`, food stock 0, and a `famine`
  event with the existing cause and belief rules. Water then fuel scarcity
  (`satisfaction < 1`) causes `min(currentPop, currentPop *
  ScarcityMortality * (1 - satisfaction))` extra deaths. A `scarcity` event is
  emitted on each transition into scarcity (previous `Settlement.Scarcity` did
  not contain the resource); consecutive scarce steps do not repeat it.
  Logistic growth uses an effective capacity
  `s.Capacity * ratio`, where
  `ratio = clamp01((0.7*clamp01(s.Forest) + 0.3*clamp01(s.Game)) /
  (0.7*clamp01(cell.Flora) + 0.3*clamp01(cell.Fauna)))` (1 when the
  denominator is 0), without overwriting `s.Capacity`; growth is scaled by
  `NeedSatisfaction` and the `famine_nearby` belief, and patches are reconciled
  with the aggregate. Details are in `docs/needs-contract.md`.
- **Census mechanism**: for settlements with positive population and an
  active chronicle chain (`chronicleAt` succeeds), every `CensusYears` from
  the last census (`target - population belief's as_of_days >= CensusYears *
  365`): journals a census authored by the chronicle institution with the
  keeper office/person in its detail, and updates the population belief in the
  first-class belief store.
- **Migration mechanism**: for each active settlement with `Population > 0`
  and `NeedSatisfaction < 1`, in founding order, finds the one-hop transport
  neighbour with the most spare capacity (`Capacity - Population`) that is not
  abandoned, has positive population, and has strictly higher
  `NeedSatisfaction`; moves `min(floor(population * MigrationRate * (1 -
  NeedSatisfaction)), floor(spare))` people when at least 1, reconciles both
  patches, and journals a `migration` event with cause `LastScarcity` and
  `Recorded = isLiterate(src.ID) || isLiterate(dst.ID)`. Then, for each
  settlement existing
  at the start of the step, in founding order, a satisfied settlement
  (`NeedSatisfaction >= 1`, active, positive population) with
  `Population >= SatellitePressure * effectiveCapacity` (effective capacity > 0)
  and `SatelliteRadiusKm > 0` founds at most one satellite on the nearest
  unoccupied suitable cell (`LandFraction > 0`, `Capacity >= MinimumCapacity`,
  `Capacity > 0`, not any settlement's cell, within `SatelliteRadiusKm` of the
  parent cell centre; ties lowest cell index): `satPop = max(1,
  floor(cell.Capacity * 0.02))` leaves the parent (skipped when parent
  `Population <= satPop`), creates the next `settlement-%04d` with founding
  resources, `Game`/`Forest`/`Capacity` from the cell, `NeedSatisfaction = 1`,
  `Founded = target`, a society chain from `foundSociety`, a founding
  population belief (confidence 0.9), and a `settlement_founded` event with
  `detail.source = "satellite"`, `detail.parent`, `detail.council`, and when
  literate `detail.chronicle`; literacy uses the founding stream keyed by the
  new index and `stepIndex+1`. The transport graph is rebuilt when any
  satellite is founded. Details are in `docs/migration-contract.md`.
- **Conflict mechanism**: for each active scarce settlement (`NeedSatisfaction
  < 1`, population > 0) in founding order, picks the one-hop transport
  neighbour with the most food if it has strictly more food than the attacker,
  draws `newStream(Seed, streamConflict, settlementIndex, stepIndex+1).Float64()
  < RaidChance`, requires `population * RaidShare >= 1`, kills
  `min(population, raiders * RaidMortality)` on each side, transfers
  `min(defenderFood, defenderFood * RaidShare)` capped by
  `StorageYears * attackerPopAfter * ConsumptionPerCapita`, preserves water and
  fuel, reconciles patches, and journals a `raid` event with attacker/defender
  populations, food, deaths, loot, satisfaction, and speaker leaders. Defaults:
  `RaidChance` 0.25, `RaidShare` 0.1, `RaidMortality` 0.1. Details are in
  `docs/society-contract.md`.
- **Settlement-fate mechanism**: for active settlements whose population fell
  below 1 person: empties and abandons them, deletes any patch, and journals
  the abandonment with the same step's famine as cause when there was one.
- **Journal**: every event has an ID `evt-%06d`, branch, sequence, time, type,
  subjects, optional author (the chronicle institution that recorded it),
  before/after numeric fields, optional cause and contributors, reason,
  importance, recorded flag, evidence label, and string detail map.
  Records are events with `Recorded` true; automatic records use the event's
  author when set, otherwise its first subject. Beliefs live in the
  first-class belief store and are snapshotted per time.
- **Projections**: `Query` answers `population` and `famine_cause` in the
  truth, record, or belief view. `QueryEvents` filters the journal. `Explain`
  walks `Cause` and finds descendants.
- **Materialization**: `Materialize` turns a settlement's population into
  households, journals it, and revises carrying capacity down when the
  household worker share is below the coarse assumption, bounded by
  `SurpriseBudget`. Patches persist and are reconciled with the aggregate on
  every step and override.
- **Beliefs** (`belief.go`): first-class state separate from truth: `Belief`
  with `ID`, `Holder` (an entity ID), `Proposition` (open string; built-ins
  `population` and `famine_cause`), `Numeric`, `Label`, `Confidence`
  (0 to 1), `Source` (`founding`, `census`, `observation`, `myth`, `gm`),
  `AsOf`, and `Provenance` event IDs. One holder has at most one belief per
  proposition. Every snapshot carries the beliefs in force at its time, so
  as-of belief queries read snapshots. Mechanisms update beliefs internally;
  `SetBelief` is the journaled GM command and returns `ErrInvalidBelief` or
  `ErrNotFound` for bad input.
- **Transport and tellings** (`transport.go`): the overland graph joins each
  settlement to its `TravelNeighbors` nearest others by great-circle distance
  with `TravelDays = max(1, ceil(distance / TravelSpeedKmPerDay))`. A `Telling`
  is one hop with origin event, sender, receiver, proposition/label/numeric,
  confidence, channel, hops, sent/arrival days, delivery state, and event IDs.
  The `information` mechanism (phase 15) delivers tellings due at the step
  boundary (journaling `telling_arrived`, updating the receiver's belief with
  source `telling`), relays them with confidence multiplied by `TellingDecay`
  up to `TellingMaxHops`, and sends news of each famine in the current step to
  the origin's neighbours. The `subsistence` mechanism reads a settlement's
  `famine_nearby` belief to scale growth by
  `1 - FamineFearGrowthPenalty * confidence`. The contract is
  `docs/information-contract.md`.
- **Artifact**: a single JSON object with `magic: "SIMU"`,
  `format_version: 13`, and `simulation_version: "0.14.0-alpha"`, specified in
  `docs/artifact.md`. It records the mechanism schedule, config, substrate
  (including hydrology and ecology fields), entities, relations, beliefs (with
  their accounts), tellings, records, per-snapshot beliefs, and audit changes,
  and rejects an artifact whose mechanisms differ from the running build
  (`ErrMechanismMismatch`). The transport graph is derived from settlement
  positions and rebuilt on read; the sample-level river and lake maps are
  derived from the yaee world and are not stored in the artifact.

## Decisions

Settled:

| Decision | Answer |
|---|---|
| Module boundary | A separate Go module `github.com/mattrcole/yaee/simulation`; it reads yaee worlds and never changes a yaee datafile. |
| Truth layer | An append-only journal of `Event`s; records and beliefs are projections, never the truth layer. |
| Query purity | `Query`, `QueryEvents`, and `Explain` are read-only. State changes only through `Advance`, `Override`, `Materialize`, `Branch`, `AddEntity`, and `AddRelation`, and each journals an event. |
| Three views | Truth, record, and belief are separate query views. A record is an event written down when it happened; a belief may be stale or false. |
| Time base | Integer days (`Time` int64), never floating-point time. |
| Randomness | SplitMix64-seeded PCG streams keyed by `(Seed, stream, entity, step)`; one stream per mechanism, never a shared or clock-seeded source. |
| Mechanism schedule | Mechanisms have a unique name, a phase (lower runs first; registration order breaks ties within a phase), an optional stream number, and a description. The schedule is recorded in the artifact and checked on read. |
| Entities and membership | Entities are independent of substrate cells; membership, allegiance, authority, and territory are typed, time-scoped relations. Polities may be non-territorial, nested, or overlapping. |
| Relation history | Relations hold on `[from_days, to_days)`; ended relations are kept, and as-of membership/authority is derived from intervals rather than from entity snapshots. |
| Beliefs | Beliefs are first-class state keyed by `(holder, proposition)`, never fields on a settlement. Each snapshot carries the beliefs in force at its time. A belief aggregates `BeliefAccount`s: local updates reset it to one account, and each arriving telling appends one. `Numeric` is the confidence-weighted mean, `Uncertainty` the weighted population standard deviation (the error bar), `Label` the confidence-weighted winning label, and `Confidence = meanConfidence * labelAgreement`. Sources name how the belief arose; beliefs are always labelled `uncertain` in fact queries and never promoted to truth. Mechanisms update beliefs internally; `SetBelief` is the journaled GM command. |
| Drift and tellings | Relaying (hops >= 2) multiplies the numeric value by `exp(TellingDrift * z)` with `z` from stream 6 keyed by the new telling's sequence and hop count; labels are carried verbatim. `Tell` is the GM command for a first-hop telling of any proposition. Every delivered telling becomes an account and relays while under `TellingMaxHops` and above confidence 0.1. |
| Records | Every `Event` with `Recorded == true` creates an automatic `Record` (`medium: "chronicle"`, author = `Event.Author` when non-empty, otherwise first subject). For recorded events at a settlement with an active chronicle chain, `Event.Author` is the chronicle institution. `AddRecord` creates a GM record with a custom medium and a `Claim`/`Numeric`/`Label` that may differ from truth, journaled as `record_added` (`recorded: false`). Records are never truth. |
| Transport graph | Slice 1 derives an undirected k-nearest-neighbour graph from settlement positions (k = `TravelNeighbors`, default 3) with great-circle distances and `TravelDays = max(1, ceil(distance / TravelSpeedKmPerDay))`, stored as directed edges. It is derived state, rebuilt on read and copied on branch. Later channels add edges or shorten travel times without changing tellings. |
| Tellings | A telling is one hop of a claim between settlements with origin event, confidence, channel, hop count, sent/arrival days, and delivery state. Delivery happens at the first step boundary at or after `Arrives`. Confidence multiplies by `TellingDecay` per relay hop and stops at `TellingMaxHops` or confidence below 0.1. Numeric values drift on relay hops by `TellingDrift`; labels are carried verbatim. Arrival appends an account to the receiver's belief with source `telling`; every delivered telling is appended and may relay. |
| Belief-driven decisions | Mechanisms may read beliefs as well as truth. In slice 1, subsistence growth is scaled by `1 - FamineFearGrowthPenalty * confidence` when a settlement believes `famine_nearby` = `famine`. Reading a belief never creates a truth event. |
| Resource needs | A settlement has `Resources` for food, water, and fuel in fixed order (person-years), `NeedSatisfaction` (least satisfaction of the last step, 0..1, 1 at founding) and `Scarcity` (scarce resources last step). Per step each resource produces, consumes, stocks up to `StorageYears`, and computes satisfaction; food shortfall is famine, water/fuel shortfall causes `ScarcityMortality`-scaled deaths, and `scarcity` events fire only on transitions into scarcity. Growth is scaled by `NeedSatisfaction`. Defaults: `WaterConsumptionPerCapita`/`FuelConsumptionPerCapita` 1, `WaterYieldPerCapita`/`FuelYieldPerCapita` 1.5, `ScarcityMortality` 0.1. Details in `docs/needs-contract.md`. |
| Coarse substrate | Lat/lon cells of `CellDegrees` (default 5°) sampled from the nearest yaee samples; height from `eroded_elevation` if present, else `elevation`. Hydrology: a river sample is a land sample with `drainage_area >= Config.RiverMinDrainageKm2`; a lake sample is a land sample with `lake_depth >= Config.LakeMinDepthKm`; per-cell counts come from binning every world sample; a river or lake cell gets `Freshwater = 1`; the sample-level maps are `NewRiverMap` and `NewLakeMap`. |
| Ecology and carrying capacity | Each cell's biome is classified deterministically from temperature, precipitation, elevation, and land fraction; flora (vegetation productivity) and fauna (wild animal resource density) are distinct 0..1 factors derived from the biome, freshwater, temperature, and precipitation, or read from optional `flora`/`fauna` attributes; capacity is `CarryingCapacityPerKm2 * HabitableAreaKm2 * (0.7*Flora + 0.3*Fauna)`, never negative and increasing in both flora and fauna. Details in `docs/ecology-contract.md`. |
| Missing inputs | Temperature and precipitation attributes are used when present; documented fallbacks otherwise. Flora and fauna attributes are used when present; otherwise biome/climate derivation is used. A bare world with neither still runs and has positive capacity on habitable land. Species-level dynamics and cultivation are not modelled yet. |
| Dynamic game and forest | Each settlement carries `Game` and `Forest`, 0..1, founded at the cell's `Fauna`/`Flora`. The `ecology` mechanism (phase 5, before `subsistence`) regenerates each toward the cell carrying density (`GameRegeneration`/`ForestRegeneration`) and harvests by `pressure * GameHarvestAtCapacity`/`ForestHarvestAtCapacity`, where `pressure = clamp01(population / max(1, capacity))`. `overhunting`/`deforestation` fire only on a transition below `carry * DepletionThreshold`. Game adds wild food (`GameYieldPerCapita`), forest sets the fuel supply factor, and both set the effective-capacity ratio for growth (`ecology-dynamics-contract.md`). |
| Society and literacy | Every settlement gets a council/speaker chain at founding; a seeded founding draw against `LiteracyRate` decides whether it also gets a chronicle/keeper chain. No `Settlement.Literate` field: `speakerAt` and `chronicleAt` resolve active chains at `e.now`, and `isLiterate` is true when `chronicleAt` succeeds. Ending the keeper's `holds_office` relation stops censuses and new records. Detail in `docs/society-contract.md`. |
| Conflict | The `conflict` mechanism (phase 27, stream 8, after `migration` and before `settlement-fate`) lets an active scarce settlement (`NeedSatisfaction < 1`) raid the one-hop neighbour with the most food if that neighbour has strictly more food, with probability `RaidChance` per step. `raiders = population * RaidShare` (must be >= 1); both sides lose `min(population, raiders * RaidMortality)`; loot is `min(defenderFood, defenderFood * RaidShare)` capped by the attacker's `StorageYears * attackerPopAfter * ConsumptionPerCapita`; water and fuel are preserved. Journals `raid` with before/after populations and food, deaths, loot, satisfaction, and speaker leaders. Defaults: `RaidChance` 0.25, `RaidShare` 0.1, `RaidMortality` 0.1. Detail in `docs/society-contract.md`. |
| Migration and satellites | The `migration` mechanism (phase 25, after `census` and before `conflict` and `settlement-fate`, stream 0) moves people from an active settlement with `NeedSatisfaction < 1` and positive population to the one-hop transport neighbour with the most spare capacity that is better satisfied, by `min(floor(pop * MigrationRate * (1 - NeedSatisfaction)), floor(spare))` people, reconciling patches. A satisfied settlement at or above `SatellitePressure * effectiveCapacity` founds at most one satellite per step on the nearest unoccupied cell with `LandFraction > 0` and `Capacity >= MinimumCapacity` within `SatelliteRadiusKm`: `satPop = max(1, floor(cell.Capacity * 0.02))` leaves the parent, and the new settlement gets the next ID, founding resources/belief, and an entity; the transport graph is rebuilt. Defaults: `MigrationRate` 0.05, `SatelliteRadiusKm` 1500, `SatellitePressure` 0.8. Details in `docs/migration-contract.md`. |
| Refinement | Materialization is forward detail, not re-derivation of the past; aggregates constrain fine patches; revisions are bounded by `SurpriseBudget` and journaled. |
| Fine detail persistence | A materialized patch persists and is reconciled with the aggregate on every step; it never silently changes the coarse answer. |
| Artifact | JSON object, magic `SIMU`, format version 13, embedding the mechanism schedule, config, substrate (with river, lake, and ecology fields), branch, time, entities (including society institutions, offices, and people), relations (including `holds_office`, `office_of`, `located_at`), beliefs, tellings, records, events (with `author`), audit `changes`, settlements (with `resources`, `game`, `forest`, `need_satisfaction`, `scarcity`, `last_scarcity_event`; no `literate`), snapshots (with beliefs), patches. |
| Command | Development command only; never used by the library. |
| Shared state and audit | Mechanisms may read and write each other's state directly; the architecture uses the audit route (journal, snapshots, belief provenance, records) rather than encapsulation walls. Every write to shared state must be attributable: actor or mechanism, time, target, before/after or delta, cause or contributors, and reason. `Contributors` is for multi-cause events, and causes refer to current triggers, not stale earlier events. Guidelines: `docs/design-principles.md`. |
| Noisy loops | A persistent or noisy loop is not automatically a defect. Prefer adding the missing reason, consequence, or exit over gating or tuning it away. Zero-loot raids are intentionally left as a noisy loop for now; do not add a static guard just to silence them. State that never clears or can never be contradicted (for example a belief that never expires) is an audit/correctness issue, not a noisy loop. |
| Audit receipts | Continuous mechanism changes to settlement state are recorded as `Change` records (mechanism, subject, before/after fields, scarcity lists, emitted events, reason) in addition to discrete `Event`s; `Changes` and `QueryChanges` read them. Multi-cause events list same-step enabling events in `Contributors`. Telling-derived beliefs decay by `BeliefDecayPerStep` (0.1 default), record each decay as a `Change`, and are forgotten below confidence 0.1 with a `belief_forgotten` event. Details: `docs/audit-contract.md`. |

Open questions:

- Should external packages be able to register mechanisms (a public
  `RegisterMechanism` and a public state-mutation API), or stay built-in?
- What is the first-class shape of a materialized patch once agents exist
  (households, cohorts, named individuals)? Slice 1 has only households.
- How does the GM request "more detail" without knowing internal IDs? The
  command has a settlement ID; a world query by lat/lon is an obvious addition.
- Should snapshots carry the entity and relation store as well, or is the
  relation interval plus journal enough for every as-of query? Today snapshots
  hold settlements only, and relation intervals answer as-of membership and
  authority.
- How is an entity's own dissolution represented? Today a polity's fall is the
  ending of its relations; an `ended_days` and `EndEntity` command are not
  built.
- Which evidence labels belong on beliefs and records versus events? Slice 1
  uses `uncertain` for beliefs and `observed`/`derived` for events.
- How are snapshots spaced at full scale (every step, every N steps, or
  keyframe + replay)? Slice 1 stores one per step because the state is small.
- What is the JSON/query schema for regions and map overlays for
  `planet-viewer`?
- Dynamic game and forest stocks now live on each settlement (equivalent to
  per-cell stocks while there is one settlement per cell; satellites always
  found on unoccupied cells and migration carries no stocks). When several
  settlements share a cell or stocks move between settlements (trade,
  conflict), should the stocks move to the substrate cells or stay
  per-settlement? When do weather shocks and cultivation enter?
- Are separate preference weights per resource needed, or is the minimum
  satisfaction (`NeedSatisfaction`) enough for growth and mortality?

## Milestones

### 1. The kernel and subsistence vertical slice (done, 0.1.0-alpha)

Build the module, the substrate reader, the journal and snapshots, the
subsistence mechanism, the three views, overrides, branching, materialization,
the artifact, and the command.

Done when:

- `go test ./...` and `go vet ./...` pass in `simulation/`.
- Two engines with the same world and config produce identical artifact bytes.
- Every event has an increasing sequence number, a known branch, and a cause
  that precedes it when non-empty.
- A famine has a cause chain from poor harvest; an abandonment descends from a
  famine; consequences are transitive.
- Record and belief queries differ from truth where the model says they must:
  non-literate settlements have no records and stale/mythic beliefs; literate
  ones have recorded censuses and empirical beliefs.
- An artifact round-trips byte for byte and continuing from it matches
  continuing the live engine.
- A branch and its overrides do not change the parent.
- A materialized patch conserves population with the aggregate, survives steps,
  and its capacity revision is bounded by `SurpriseBudget`.
- The command runs end to end on a real yaee datafile.

### 2. Mechanism registry and entity/relation store (done, 0.2.0-alpha)

Replace the hard-coded per-settlement step with a phase-ordered mechanism
registry; add the plural entity and relation store ahead of further substrate
work, so every later social mechanism plugs into both.

Done when:

- Mechanisms have a unique name, a phase, an optional stream number, and a
  description; `Mechanisms()` lists them in run order; the same world and config
  produces deterministic output.
- Adding a no-op mechanism changes no journal event, settlement state, or
  snapshot.
- A step runs mechanisms in phase order, and registration order within a
  phase.
- Mechanisms are recorded in the artifact, and reading an artifact produced with
  a different mechanism schedule fails with `ErrMechanismMismatch`.
- Settlement entities exist at founding; `AddEntity` and `AddRelation` are
  journaled; a non-territorial people or institution can exist; a place can have
  overlapping authorities; a polity can be nested in another; entities and
  relations survive artifact round trips and branches.
- State and snapshots for a given seed are unchanged from 0.1.0-alpha; the
  event-order change is documented and versioned.

### 3. Entity and relation lifecycle and queries (done, 0.3.0-alpha)

Make the entity and relation store usable as the social substrate: relations
can end, and authority and membership can be queried at a chosen time.

Done when:

- A relation holds on `[from_days, to_days)`, `Relation.ActiveAt` tests it, and
  ending a relation journals `relation_ended` with before/after `to_days`.
- `QueryRelations` filters by kind, from, to, and as-of time; `AuthoritiesAt`
  returns every active `controls` and `claims` relation on a place; `Relations`,
  `RelationsFrom`, and `RelationsTo` keep the full history including ended
  relations.
- Ending an already-ended relation returns `ErrInvalidRelation`; an unknown
  relation returns `ErrNotFound`.
- Overlapping control, nested polities, non-territorial groups, and plural
  membership are covered by tests; an ended relation's interval survives an
  artifact round trip.
- Artifact `Read` rejects relations with unknown endpoints, bad strength, or
  an end before their start, and duplicate entity IDs.
- The command can add entities, add relations, and end relations, and
  `entities` shows active relations by default or history with
  `-all-relations`.

### 4. First-class beliefs (done, 0.4.0-alpha)

Make beliefs first-class state with generic propositions and snapshot history,
instead of fields on a settlement, so records, tellings, and later information
transport have somewhere to live.

Done when:

- `Belief` has ID, holder entity, proposition, numeric, label, confidence,
  source, as-of time, and provenance; one holder has at most one belief per
  proposition; updating keeps the ID.
- Founding creates a `population` belief per settlement; census updates it with
  source `census`, confidence 0.95, and the census event as provenance; famine
  updates `famine_cause` with source `observation` (literate) or `myth`
  (non-literate) and provenance `[famine, cause]`.
- Every snapshot carries the beliefs in force at its time; `QueryBeliefs`
  answers as-of a past time from the snapshot; `Beliefs` and `Belief` read the
  current store.
- `SetBelief` is a journaled `belief_set` command (importance 0.1,
  `recorded: false`, before/after numeric and confidence) that validates the
  holder, proposition, numeric value, and confidence.
- `FactQuery` in the `belief` view reads the snapshot's belief store; the
  population and famine_cause belief queries still behave as before.
- Artifact round trips, branch isolation, and validation cover beliefs;
  corrupt beliefs are rejected with `ErrCorrupt`.
- The command has `beliefs` and `set-belief`.

### 5. Information transport and tellings (done, 0.5.0-alpha)

Give beliefs an in-world cause: news of a famine travels over a graph, arrives
after a travel time, updates a belief, and changes a decision.

Done when:

- An overland transport graph is built deterministically from settlement
  positions with k nearest neighbours and great-circle travel times; it is
  rebuilt on read and copied on branch; `TravelNeighbors` 0 disables it.
- A telling is first-class state with origin, endpoints, proposition, label,
  numeric, confidence, channel, hops, sent/arrival days, delivery flag, and
  event IDs; it survives artifact round trips while in transit.
- A famine sends `famine_nearby` tellings to neighbours at confidence 0.8;
  delivery happens only at or after `Arrives` (first step boundary), journals
  `telling_arrived`, and updates the receiver's belief with source `telling`
  and the arrival event as provenance.
- Relay multiplies confidence by `TellingDecay`, stops at `TellingMaxHops`,
  and never relays a telling the receiver did not accept.
- A settlement's `famine_nearby` belief reduces its growth by
  `FamineFearGrowthPenalty * confidence`, reading the belief not the truth:
  setting the belief with no famine changes the population, and a penalty of 0
  does not.
- `travel` and `tellings` commands and `TravelEdges`/`Tellings`/`QueryTellings`
  read it; the artifact format validator rejects bad tellings.

### 6. Rivers, freshwater, and land-use substrate (done, 0.6.0-alpha)

Add exact hydrology to the substrate using erosion's `drainage_area` and
`receiver` attributes, plus a sample-level river map.

Done when:

- `NewRiverMap` derives every river sample (land sample with drainage area at
  least the threshold), its lat/lon, drainage area, Strahler order, and
  downstream receiver; missing attributes return `ErrNoRiverData` and invalid
  values or cycles return `ErrInvalidRiverData`.
- `NewSubstrate` bins every world sample into coarse cells to count land and
  river samples, so a thin river is not missed between the 3x3 mean samples;
  cells expose `LandSamples`, `RiverSamples`, `RiverShare`,
  `MaxDrainageAreaKm2`, and `Freshwater`.
- A cell with a river sample has `Freshwater = 1` and higher suitability and
  capacity; a world without hydrology has zero river fields and the old
  precipitation-based water factor.
- Substrate hash includes the new fields; artifact round trips keep them;
  `Config.RiverMinDrainageKm2` is validated (must be greater than 0).
- `simulation rivers` derives the sample-level map from a yaee datafile, and
  `simulation substrate` shows the artifact's cells with `-rivers-only`.
- On the 25 km eroded world, the default threshold finds 26,969 river samples
  across 942,059 samples and 719 river cells across 2,592 substrate cells.

### 7. Lakes and depressions (done, 0.7.0-alpha)

Expose erosion's priority-flood basin data and use it in the simulation.

Done when:

- `erosion.Result` has `FilledElevation` and `LakeDepth`, and `Result.AddTo`
  writes `filled_elevation` and `lake_depth` (both float64 km); erosion tests
  cover the formula, `FilledElevation >= Elevation`, a synthetic depression,
  and datafile round trip.
- `NewLakeMap` derives lake samples (land samples with `lake_depth >=
  minDepthKm`), with floor elevation, spill elevation, depth, lat/lon, max
  depth, and errors `ErrNoLakeData`/`ErrInvalidLakeData`/`ErrInvalidConfig`.
- `Substrate` bins every world sample into cells and records `LakeSamples`,
  `LakeShare`, `MaxLakeDepthKm`, `LakeDepthAttribute`,
  `FilledElevationAttribute`, and `LakeMinDepthKm`; a lake sample sets
  `Freshwater = 1`; the hash includes the lake fields.
- Worlds without lake attributes are unchanged in their water factor and have
  zero lake fields; artifact round trips keep the lake fields.
- `simulation lakes` and `simulation substrate -lakes-only` work;
  `Config.LakeMinDepthKm` defaults to 0.01 km and is validated.
- End to end, an eroded 25 km world (`eroded-25km-lakes.yaee`, erosion with
  0 steps) gives 12590 lake samples, max depth 2.41 km, and 169 lake cells at
  the default threshold.

### 8. Flora, fauna, and carrying capacity (done, 0.8.0-alpha)

Add biome/plant/animal resources as substrate or coarse state, with
carrying capacity driven by them rather than the slice-1 heuristic.

Done when:

- Substrate cells carry a documented, deterministic `Biome` name derived from
  temperature, precipitation, elevation, and land fraction, covering cold/dry,
  cold/wet, warm/dry, warm/wet, alpine, and ocean cells
  (`docs/ecology-contract.md`).
- Cells carry distinct 0..1 `Flora` (vegetation productivity) and `Fauna`
  (wild animal resource density) factors derived from the biome, freshwater,
  temperature, and precipitation, with documented base tables and formulas.
- Optional single-component `float64` `flora` and `fauna` attributes are read
  as overrides with their 3x3 cell mean and recorded in `Substrate.FloraAttribute`
  and `Substrate.FaunaAttribute`; a world without them derives both.
- `Suitability` remains terrain/climate/freshwater habitability, and capacity
  is `CarryingCapacityPerKm2 * HabitableAreaKm2 * (0.7*Flora + 0.3*Fauna)`:
  always non-negative, increasing in both flora and fauna, and positive on
  habitable land in the no-climate fallback.
- A world without rivers or lakes keeps zero river/lake fields; worlds with
  them still read, run, and round-trip.
- The substrate hash includes the biome string, flora, and fauna, so equal
  worlds give equal hashes and changed ecology changes the hash.
- Settlements are still founded, a 100-year run is fast and deterministic, and
  the artifact format version is 7 with module version `0.8.0-alpha`.
- `ecology_test.go` covers biome classification determinism and edge cases,
  flora/fauna ranges and differences across biomes, capacity response to
  attributes, the no-climate fallback, artifact round trips, corrupt ecology
  rejection, and river/lake worlds.

### 9. Records and richer tellings (done, 0.9.0-alpha)

First-class records and richer tellings: numeric drift on relay, GM-authored
tellings, belief aggregation with accounts and error bars, and durable records.

Done when:
- Belief aggregates multiple reports with accounts, uncertainty, and
  confidence-weighted label agreement.
- Tellings drift numerically on relay hops; labels are carried verbatim.
- Every delivered telling appends an account and may relay within the hop and
  confidence limits.
- `Tell` sends a first-hop telling for any proposition.
- Automatic records exist for every recorded event; `AddRecord` creates GM
  records; `QueryRecords` filters.
- Artifact format version 8 with `next_record` and `records`; corrupt records
  and belief accounts are rejected.
- Two identical runs produce identical artifact bytes.

Done-when list met; see docs/records-contract.md.

### 10. Needs, resources, and scarcity (done, 0.10.0-alpha)

Multi-resource needs (food, water, fuel), scarcity events, and need-dependent
population dynamics.

Done when:

- `ResourceKind` (`food`, `water`, `fuel`) and `ResourceStock` exist in fixed
  order; `Settlement` carries `Resources`, `NeedSatisfaction`, and `Scarcity`
  (deep-copied by `Settlement.clone()` in snapshots, `Settlements()`,
  `Settlement(id)`, and `Branch`); `food_person_years` is gone.
- Foundings give one year of food, water, and fuel, `NeedSatisfaction = 1`,
  and no `Scarcity`.
- Config has and validates `WaterConsumptionPerCapita`,
  `WaterYieldPerCapita`, `FuelConsumptionPerCapita`, `FuelYieldPerCapita`, and
  `ScarcityMortality`; `simulation run` exposes `-water-consumption`,
  `-water-yield`, `-fuel-consumption`, `-fuel-yield`, and
  `-scarcity-mortality`.
- `stepSubsistence` computes per-resource demand, production, satisfaction,
  shortfall, and capped stock; food shortfall keeps the famine semantics;
  water/fuel scarcity causes `ScarcityMortality`-scaled deaths; `scarcity`
  events fire only on transitions into scarcity with the documented fields;
  growth is scaled by `NeedSatisfaction`.
- Artifact format version 9 and module version `0.10.0-alpha`; `Write` always
  emits `resources` and `need_satisfaction`; `Read` rejects bad resource lists,
  negative/non-finite stocks, out-of-range `NeedSatisfaction`, and unknown or
  duplicate `Scarcity` kinds with `ErrCorrupt` for top-level and snapshot
  settlements.
- `needs_test.go` covers founding, wet vs dry worlds, yield-driven growth
  scaling, scarcity mortality, transition-only events, famine semantics,
  determinism/round trip/branch/snapshot isolation, and corrupt artifacts.
- Documentation: `docs/needs-contract.md`, README, artifact, event schema,
  mechanism contract, query contract, and this plan.

### 11. Dynamic game and forest stocks (done, 0.11.0-alpha)

Make the settlement-level game and forest stocks dynamic so harvesting can
deplete them, feed the needs model, and reduce effective carrying capacity.

Done when:

- `Settlement` carries `Game` (`game`) and `Forest` (`forest`) after
  `Resources`, each 0..1, founded at `clamp01(cell.Fauna)` and
  `clamp01(cell.Flora)`; snapshots, clones, and branches carry them.
- `PhaseEcology` (`5`, name `ecology`) and the `ecology` mechanism (stream 0)
  are registered before `subsistence`; `Mechanisms()` lists `ecology` first.
- Each active settlement with positive population regenerates `Game` and
  `Forest` toward the cell's `Fauna`/`Flora` by `GameRegeneration`/
  `ForestRegeneration`, then harvests `clamp01(pressure * GameHarvestAtCapacity)`
  and `clamp01(pressure * ForestHarvestAtCapacity)` with
  `pressure = clamp01(population / max(1, capacity))`; stocks stay in `[0, 1]`.
- `overhunting` and `deforestation` events are emitted only on the transition
  from at or above to below `carry * DepletionThreshold`, with the documented
  `after` fields and `detail`, not repeated on consecutive depleted steps, and
  repeated after recovery and a second fall.
- Food production adds `pop * GameYieldPerCapita * clamp01(s.Game)`; fuel
  production uses `s.Forest`; water is unchanged.
- Growth uses `effectiveCapacity = s.Capacity * ratio` with
  `ratio = clamp01((0.7*s.Forest + 0.3*s.Game) / (0.7*cell.Flora + 0.3*cell.Fauna))`
  (1 when the denominator is 0), without overwriting `s.Capacity`.
- Config adds and validates `GameRegeneration`, `ForestRegeneration`,
  `GameHarvestAtCapacity`, `ForestHarvestAtCapacity`, `GameYieldPerCapita`, and
  `DepletionThreshold`, with `run` flags `-game-regeneration`,
  `-forest-regeneration`, `-game-harvest-at-capacity`,
  `-forest-harvest-at-capacity`, `-game-yield`, and `-depletion-threshold`.
- Artifact format version 10 and module version `0.11.0-alpha`; `Write` always
  emits `game` and `forest` as numbers, and `Read` rejects NaN, infinite, or
  out-of-`[0, 1]` values with `ErrCorrupt` for top-level and snapshot
  settlements.
- `ecology_dynamics_test.go` proves every item above, including determinism,
  byte-identical round trips, branch isolation, snapshot values, and corrupt
  artifact rejection.
- Documentation: `docs/ecology-dynamics-contract.md` (plus updates to
  `docs/ecology-contract.md`, `docs/needs-contract.md`, `docs/artifact.md`,
  `docs/event-schema.md`, `docs/mechanism-contract.md`, README, `doc.go`, and
  this plan).

### 12. Migration and satellite founding (done, 0.12.0-alpha)

Let people move between settlements and found satellites so the settlement
network can grow from a step, not only from `New`.

Done when:

- `Settlement` carries `LastScarcity` (`last_scarcity_event`, omitted when
  empty), set to the last `scarcity` event emitted for it in a step, and
  `effectiveCapacity(s)` is shared by `stepSubsistence` and satellite founding.
- `PhaseMigration` (`25`, string `migration`) and the `migration` mechanism
  (stream 0, registered after `census` and before `settlement-fate`) move
  people from a scarce settlement to a better-satisfied one-hop neighbour with
  spare capacity, choosing the most spare capacity (ties lower index), by
  `floor(population * MigrationRate * (1 - NeedSatisfaction))` capped by spare,
  and emit `migration` with the documented before/after fields, cause
  `LastScarcity`, reason, importance 0.4,
  `Recorded = isLiterate(src.ID) || isLiterate(dst.ID)`, and detail.
- A satisfied settlement with positive population at or above
  `SatellitePressure * effectiveCapacity` founds at most one satellite per step
  on the nearest unoccupied cell with `LandFraction > 0` and
  `Capacity >= MinimumCapacity` within `SatelliteRadiusKm`: the parent loses
  `max(1, floor(cell.Capacity * 0.02))`, the new `settlement-%04d` gets
  founding resources, `Game`/`Forest`/`Capacity` from the cell,
  `NeedSatisfaction = 1`, `Founded = target`, an entity, a founding population
  belief, and a `settlement_founded` event with `detail.source = "satellite"`
  and `detail.parent`; the transport graph is rebuilt when a satellite is
  founded.
- `Config` adds and validates `MigrationRate` (0.05), `SatelliteRadiusKm`
  (1500), and `SatellitePressure` (0.8), with `simulation run` flags
  `-migration-rate`, `-satellite-radius-km`, and `-satellite-pressure`.
- Artifact format version 11 and module version `0.12.0-alpha`;
  `last_scarcity_event` round-trips, snapshots carry the growing settlement
  list, and `Read`/`Branch`/`Write` preserve the new settlement, entity,
  belief, and travel graph.
- `migration_test.go` proves migration amounts, conservation, selection,
  event fields/cause/recorded, no movement when satisfied, satellite founding
  and all guards, exact satellite fields/entity/belief/event, travel graph
  rebuild, determinism, byte-identical round trip, and sequential IDs.
- Documentation: `docs/migration-contract.md` (plus updates to `docs/artifact.md`,
  `docs/event-schema.md`, `docs/mechanism-contract.md`,
  `docs/needs-contract.md`, `docs/ecology-dynamics-contract.md`,
  `docs/information-contract.md`, README, `doc.go`, and this plan).

### 13. Institutions, offices, people, and raids (done, 0.13.0-alpha)

Replace the `Settlement.Literate` flag with an institution/office/person chain
and add scarcity-driven conflict between neighbouring settlements.

Done when:

- `entity.go` has `EntityOffice = "office"`, `RelationHoldsOffice =
  "holds_office"`, `RelationOfficeOf = "office_of"`, and
  `RelationLocatedAt = "located_at"`.
- Every settlement gets a council institution, speaker office, speaker person,
  and `holds_office`/`office_of`/`located_at` relations at founding; a literate
  settlement (seeded founding draw) also gets a chronicle institution, keeper
  office, keeper person, and the same three relations. All are created
  silently by `foundSociety` and covered by `settlement_founded`; no extra
  journal events.
- `Settlement.Literate` and its JSON member are removed; every behaviour that
  depended on it uses `isLiterate(settlementID)`, which is true when
  `chronicleAt` resolves an active chronicle/keeper/keeper-person chain at
  `e.now`. `speakerAt` resolves the council/speaker/person chain.
- Ending the keeper's `holds_office` relation via `EndRelation` stops censuses
  and new recorded mechanism events for that settlement, while other
  settlements continue; the population belief stays frozen and queryable.
- `Event` has `Author` (`author`, omitted when empty), set by `emit` to the
  chronicle institution for recorded events at settlements with an active
  chronicle; automatic records use `Event.Author` when non-empty, otherwise
  `Subjects[0]`. The census event sets `Author` to the chronicle institution
  and its detail names settlement, institution, office, and holder. `Read`
  rejects a non-empty unknown event author with `ErrCorrupt`.
- `settlement_founded` detail keeps `literate` and adds `council`, and
  `chronicle` when literate, for initial and satellite foundings.
- `EventRaid = "raid"`, `PhaseConflict = 27` (`conflict`), and the `conflict`
  mechanism (stream 8, after `migration` before `settlement-fate`) let a scarce
  settlement with `NeedSatisfaction < 1` raid the one-hop neighbour with the
  most food if it has strictly more food; the seeded draw is
  `newStream(Seed, 8, settlementIndex, stepIndex+1).Float64() < RaidChance`;
  raiders are `population * RaidShare` (>= 1); both sides lose
  `min(population, raiders * RaidMortality)`; loot is up to the defender's
  `RaidShare` capped by the attacker's storage cap; water and fuel are
  preserved; the `raid` event has the documented before/after fields, cause
  `LastScarcity`, reason, importance 0.7, recorded when either side has an
  active chronicle, and speaker leaders in detail.
- `Config` adds and validates `RaidChance` (0.25, finite `[0, 1]`),
  `RaidShare` (0.1, finite `(0, 1]`), and `RaidMortality` (0.1, finite
  `[0, 1]`), with `simulation run` flags `-raid-chance`, `-raid-share`, and
  `-raid-mortality`.
- Artifact format version 12 and module version `0.13.0-alpha`; `Event` JSON
  has `author`, `Settlement` has no `literate`, society entities and relations
  round-trip and are branch-isolated, and two identical runs are byte-identical.
- `society_test.go` covers founding chains, chain resolution and ending, census
  gating/author/detail, frozen beliefs after ending a chronicle, literate event
  and record authors, satellite society chains and censuses, exact raid events
  and guards, determinism, artifact round trip, branch isolation, and unknown
  event author rejection.
- Documentation: `docs/society-contract.md` (plus updates to
  `docs/entity-contract.md`, `docs/artifact.md`, `docs/event-schema.md`,
  `docs/mechanism-contract.md`, `docs/query-contract.md`,
  `docs/migration-contract.md`, README, `doc.go`, and this plan).

### 14. Audit completeness (done, 0.14.0-alpha)

Make shared-state updates attributable and give news a lifetime, without
stopping mechanisms from touching each other's state.

Done when:

- `Change` and `FieldChange` exist with `Changes()` and
  `QueryChanges(ChangeQuery{Subject, Mechanism, Field, From, To})`; every
  mechanism step records a `Change` per settlement whose population, capacity,
  food, water, fuel, game, forest, need satisfaction, or scarcity changed, with
  mechanism name, before/after values, emitted events for that subject, and a
  reason.
- `Event.Contributors` is populated for same-step enabling events on `famine`,
  `scarcity`, `migration`, `raid`, and `settlement_abandoned`, and `Explain`
  follows contributors.
- The `belief-decay` mechanism (phase 12, before `information`) decays
  telling-derived beliefs by `Config.BeliefDecayPerStep` (default 0.1), records
  each decay as a `Change` with field `belief.<proposition>.confidence`, and
  removes a belief below confidence 0.1 with a `belief_forgotten` event; local
  beliefs do not decay.
- Artifact format version 13 stores the top-level `changes` array; `Read`
  validates it; `Branch` and artifact round trips preserve it.
- `docs/audit-contract.md` specifies the rules; `docs/design-principles.md`
  records the shared-state and noisy-loop stance; `audit_test.go` proves the
  above.

### 15. Materialization and GM operations

Multiple levels (settlement, locality, scene), event-refinement budgets, the
repair ladder, and branch/rewind operations with the bill shown before applying.
Done when the same history can be queried at coarse and fine levels without
contradictions, and every revision is journaled with a cause.

### 16. Full-scale runs and calibration

Run on the 25 km default world over a long history, measure runtime, artifact
size, and memory, and calibrate mechanisms against the research notes'
patterns. Done when a run produces a history that passes a documented set of
calibration checks and stays within the stated storage budget.

## How to use this plan

- Work on the earliest milestone whose "done when" is unmet.
- A milestone is done when every item is true, not when the code exists.
- Update this file in the same commit when the plan changes.
- Keep every contract (`docs/mechanism-contract.md`,
  `docs/entity-contract.md`, `docs/level-contract.md`, `docs/event-schema.md`,
  `docs/query-contract.md`, `docs/artifact.md`, `docs/rivers-contract.md`,
  `docs/lakes-contract.md`, `docs/ecology-contract.md`,
  `docs/ecology-dynamics-contract.md`, `docs/needs-contract.md`,
  `docs/migration-contract.md`, `docs/society-contract.md`,
  `docs/audit-contract.md`) in step with the code.
