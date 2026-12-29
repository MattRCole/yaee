# simulation

The history and society layer of the yaee world pipeline. It reads the static
surface a yaee world carries, runs a seeded deterministic simulation over it,
and writes a simulation artifact that can be queried for what happened
(truth), what was written down (record), and what inhabitants believe (belief).

It is a separate Go module, `github.com/mattrcole/yaee/simulation`, nested in
the yaee repository with a `replace` directive to the parent module. It never
changes a yaee datafile. `PLAN.md` is its architecture, decisions, and roadmap;
`docs/` holds the normative contracts and
[design principles](docs/design-principles.md).

## Status

The module is at version `0.14.0-alpha`. It has the simulation kernel and the
subsistence slice, a mechanism scheduler, a plural entity and relation store
with a relation lifecycle, a first-class belief store, information transport
with tellings, river/lake/freshwater hydrology, ecology-driven carrying
capacity in the substrate, multi-resource needs with scarcity, dynamic game
and forest stocks with over-hunting and deforestation, migration between
settlements with satellite founding, institutions, offices, people, and
scarcity-driven raids, and the audit trail for mechanism-attributed state
changes, multi-cause events, and belief decay:

- a static `Substrate` read from a yaee world (coarse lat/lon cells with land
  fraction, elevation, temperature, precipitation, coastal distance, land,
  river, and lake sample counts, river and lake shares, max drainage area, max
  lake depth, freshwater, biome, flora, fauna, suitability, habitable area,
  and carrying capacity);
- initial `Settlement`s founded on habitable cells, each registered as an
  `Entity` of kind `settlement`, plus satellite settlements founded later
  under population pressure (so the settlement count can grow after time 0);
- a society chain for every settlement at founding: a `council` institution,
  a `speaker` office, and a `speaker` person; a literate settlement also gets
  a `chronicle` institution, a `keeper` office, and a `keeper` person. All are
  silently covered by `settlement_founded`, with relations `holds_office`,
  `office_of`, and `located_at`;
- an ordered mechanism schedule (phases; see `docs/mechanism-contract.md`) with
  eight built-in mechanisms: `ecology`, `subsistence`, `belief-decay`,
  `information`, `census`, `migration`, `conflict`, and `settlement-fate`;
- audit receipts for continuous state changes: every mechanism step that changes
  a settlement's population, capacity, food, water, fuel, game, forest, need
  satisfaction, or scarcity records a `Change` naming the mechanism, subject,
  fields before and after, events emitted for that subject, and reason; `Changes`
  and `QueryChanges` read them (`docs/audit-contract.md`);
- same-step `Contributors` on multi-cause events (`famine`, `scarcity`,
  `migration`, `raid`, `settlement_abandoned`), so `Explain` sees every
  enabling event of a step;
- belief decay for telling-derived beliefs: each step scales account
  confidences by `1 - BeliefDecayPerStep`, records a `Change`, and forgets a
  belief below confidence 0.1 with a `belief_forgotten` event;
- event `Author` (the chronicle institution for recorded events at literate
  settlements) and automatic record authorship from it;
- a sample-level river map derived from erosion's `drainage_area` and
  `receiver` attributes (Strahler order, downstream receiver, lat/lon), plus
  per-cell river aggregation that raises freshwater and carrying capacity on
  cells containing rivers;
- a sample-level lake/basin map derived from erosion's `lake_depth` and
  `filled_elevation` attributes (floor, spill elevation, depth, lat/lon), plus
  per-cell lake aggregation that raises freshwater and carrying capacity on
  cells containing lakes;
- a deterministic biome per substrate cell (`ocean`, `ice`, `tundra`,
  `alpine`, `boreal_forest`, `temperate_forest`, `temperate_grassland`,
  `shrubland`, `desert`, `savanna`, `tropical_forest`) and two distinct 0..1
  ecology factors, `Flora` (vegetation productivity) and `Fauna` (wild animal
  resource density), derived from the biome, freshwater, temperature, and
  precipitation, or read from optional `flora`/`fauna` attributes; carrying
  capacity is driven by both flora and fauna alongside suitability;
- first-class resource stocks: each settlement carries `Resources` for
  `food`, `water`, and `fuel` (person-years, fixed order), dynamic `Game` and
  `Forest` densities (0 to 1), `NeedSatisfaction` (the least resource
  satisfaction of the last step, 1 at founding), and `Scarcity` (the resources
  whose available supply was below demand last step);
- dynamic wild game and forest stocks: the `ecology` mechanism (phase 5)
  regenerates each active settlement's `Game` and `Forest` toward the cell's
  `Fauna` and `Flora` densities, harvests them by population pressure, and
  emits `overhunting`/`deforestation` on each transition below
  `DepletionThreshold` of carrying density; game adds wild food production,
  forest sets fuel production, and both scale the effective carrying capacity
  used for growth (`docs/ecology-dynamics-contract.md`);
- a yearly step in which each settlement has a seeded harvest, produces and
  consumes food, water, and fuel, stores each up to `StorageYears`, can suffer
  a famine, can suffer water/fuel scarcity deaths and a `scarcity` event on
  each transition into scarcity (recording the latest in `LastScarcity`), grows
  logistically toward an effective capacity scaled by dynamic stocks and
  `NeedSatisfaction`, can hold a mythic or empirical belief about a famine,
  keeps a chronicle and census if literate, can send migrants to a better-off
  neighbour with spare capacity, can found a satellite settlement under
  population pressure, can raid a richer neighbour for food when scarce, and
  can be abandoned;
- an entity and relation store where membership, allegiance, authority, and
  territorial control are typed, time-scoped relations, so a people or polity
  may have no territory and a place may be controlled by several entities;
  relations can be ended later, and as-of queries find who had authority at a
  place at a past time;
- first-class `Belief` state (holder, proposition, numeric/label value,
  confidence, source, as-of day, provenance, accounts), snapshotted at every
  time, with GM `SetBelief` and as-of `QueryBeliefs`; beliefs never live as
  fields on a settlement and are never promoted to truth; beliefs from tellings
  decay unless refreshed, and each decay is receipted;
- an overland transport graph between settlements (each settlement joined to its
  `TravelNeighbors` nearest settlements by great-circle distance, at
  `TravelSpeedKmPerDay`) and first-class `Telling`s: news of a famine travels
  along the graph, arrives no earlier than its travel time, updates the
  receiver's `famine_nearby` belief at the first step boundary at or after
  arrival, and relays with confidence decay up to `TellingMaxHops`;
- a belief used in a decision: a settlement that believes a famine is happening
  nearby grows more cautiously (`FamineFearGrowthPenalty`), reading the belief,
  not the truth;
- an append-only journal of `Event`s;
- pure queries for truth, record, and belief, with gaps reported rather than
  hidden;
- GM commands: `Override` (state-only, journaled), `Branch` (isolated copy on a
  new branch), `Materialize` (fine household detail with conservation and a
  surprise budget), `AddEntity`, `AddRelation`, `EndRelation`, and `SetBelief`;
- a JSON simulation artifact with a versioned magic header;
- the `cmd/simulation` development command.

Migration moves people (not resources) between one-hop transport neighbours
and can found satellites on suitable unoccupied cells; its rules, events, and
limits are in `docs/migration-contract.md`. Institutions, offices, people,
chronicle/speaker resolution, and scarcity-driven raids are specified in
`docs/society-contract.md`.
Deliberately not modelled yet: species-level ecology, cultivation, planting or
game management, weather/fire/disease shocks to game and forest, small-scale
spatial competition between neighbouring settlements, aquifers, reservoirs as
artificial structures, trade, institutions beyond their founding chains,
conflict beyond scarcity-driven one-hop raids, technology, language, and
multiple materialization levels. The substrate is
the seam where environment inputs arrive; `Substrate` falls back to
latitude/elevation and precipitation formulas when the climate attributes are
absent and derives flora and fauna from the biome when their attributes are
absent. See `PLAN.md` for the slice list,
`docs/needs-contract.md` for the needs model,
`docs/ecology-dynamics-contract.md` for the dynamic game and forest stocks,
`docs/migration-contract.md` for migration and satellite founding, and
`docs/society-contract.md` for institutions, offices, people, and raids.

## Inputs

The simulation reads any yaee datafile; it does not require erosion, weather, or
feature attributes, and it does not reject a file that has them.

Attributes it uses today:

| Attribute | Use |
|---|---|
| `eroded_elevation` | Read as elevation when present and `Config.HeightAttribute` is empty; otherwise `elevation` is used. `Config.HeightAttribute` overrides both. |
| `temperature_c` | Read as temperature when present as single-component float64. Otherwise a latitude and elevation fallback is used. |
| `precipitation` | Read as relative precipitation when present as single-component float64. Otherwise a latitude fallback is used. |
| `drainage_area` | Read as upstream area in km² when present as single-component float64. A land sample at or above `Config.RiverMinDrainageKm2` is a river sample. |
| `receiver` | Read as the downstream sample index when present as single-component int32; recorded as used and needed by `NewRiverMap` for river segments. |
| `lake_depth` | Read as depth below the spill elevation in km when present as single-component float64. A land sample at or above `Config.LakeMinDepthKm` is a lake sample. |
| `filled_elevation` | Read as the spill surface in km when present as single-component float64; recorded as used and used by `NewLakeMap` for the surface elevation. |
| `flora` | Optional per-sample vegetation productivity, 0 to 1, as single-component float64. Its 3x3 cell mean overrides the biome-derived flora. |
| `fauna` | Optional per-sample wild animal resource density, 0 to 1, as single-component float64. Its 3x3 cell mean overrides the biome-derived fauna. |

Every other attribute is ignored by the simulation: `runoff`, `rain_shadow`,
`soil_depth`, `sediment_depth`, `fluvial_erosion_km`, `hillslope_change_km`,
`soil_change_km`, `erosion_power`, `baked_elevation`, `rock_type`, `crust_type`,
`plate`, the tectonic records, and any unknown attribute (yaee's reader skips
unknown attribute types). They remain in the file and will feed later substrate
stages: rock and soil from `rock_type`/`soil_depth`, climate variability from
`runoff`/`rain_shadow`. Which attributes were actually used is recorded in the
artifact's `substrate` object (`height_attribute`, `temperature_attribute`,
`precipitation_attribute`, `drainage_attribute`, `receiver_attribute`,
`filled_elevation_attribute`, `lake_depth_attribute`, `flora_attribute`,
`fauna_attribute`) together with `river_min_drainage_km2` and
`lake_min_depth_km`. The biome, flora, fauna, capacity formulas, and limits are
in `docs/ecology-contract.md`.

## Three layers

| Layer | What it is | Example | Changes history? |
|---|---|---|---|
| Static substrate | A pure read of the yaee world and its attributes | elevation, temperature, carrying capacity of a cell | no |
| History kernel | Seeded mechanisms advancing an integer clock, writing events and snapshots | a poor harvest, a famine, a census | yes |
| Projections | Pure reads over the state and journal | truth/belief/record queries, `Explain` | no |

The journal is the truth layer. A settlement's record is the set of events
that were recorded when they happened (`Event.Recorded`). A belief is what a
settlement holds, kept separately from truth and allowed to be stale or wrong.
No query changes state: only `Advance`, `Override`, `Materialize`, `Branch`,
`AddEntity`, `AddRelation`, `EndRelation`, `SetBelief`, `Tell`, and `AddRecord`
do, and each journals what it did.

## Model

| Type | Meaning |
|---|---|
| `Substrate` | The static coarse cell grid read from one yaee world. Holds `Cells`, the attributes it used (including `FloraAttribute` and `FaunaAttribute`), and a `Hash`. |
| `Cell` | One coarse cell: centre, area, land fraction, means, coast distance, land/river/lake sample counts, river/lake shares, max drainage area, max lake depth, freshwater, biome, flora, fauna, suitability, habitable area, capacity. |
| `Settlement` | One inhabited place: population, resource stocks, dynamic wild game and forest densities, need satisfaction, scarcity, capacity, event references. Literacy is the active chronicle chain in the entity store, not a field. |
| `ResourceKind` | A consumable resource name: `ResourceFood` (`food`), `ResourceWater` (`water`), `ResourceFuel` (`fuel`), in that fixed order. |
| `ResourceStock` | One consumable stock of a settlement: `Kind` and `Stock` in person-years (JSON `kind`, `stock_person_years`). |
| `Entity` | A thing with stable identity: settlement, person, people, polity, institution, office, or another kind. Not tied to territory. |
| `Relation` | A typed, time-scoped edge between entities (`member_of`, `subject_of`, `controls`, `claims`, `meets_at`, `holds_office`, `office_of`, `located_at`, or another kind), with strength 0 to 1. |
| `Belief` | One proposition held by one entity: holder, proposition, numeric/label value, confidence, uncertainty, source, as-of day, provenance, accounts. |
| `Record` | One durable record of an event: id, event, author, medium, claim, numeric, label, as-of day. |
| `TravelEdge` | One directed edge of the overland transport graph: endpoints, great-circle distance, travel days. |
| `Telling` | One hop of news between settlements: origin event, sender, receiver, proposition/label/numeric, confidence, channel, hops, sent and arrival days, delivery state, event IDs. |
| `RiverMap` | Sample-level river network from a yaee world: counts and `RiverSegment`s with lat/lon, drainage area, Strahler order, and downstream receiver. |
| `LakeMap` | Sample-level lake/basin map from a yaee world: counts, max depth, and `LakeSegment`s with lat/lon, floor elevation, spill elevation, and depth. |
| `MechanismInfo` | The name, phase, stream, and description of one registered mechanism. |
| `Event` | One immutable journal entry: id, branch, sequence, time, type, subjects, author, before/after fields, cause, contributors, reason, importance, recorded flag, evidence, detail. |
| `Change` | One attributable state change during a mechanism step: time, mechanism, subject, changed fields before/after, scarcity before/after, emitted events, reason. |
| `FieldChange` | One changed numeric field: name, before, after. |
| `Snapshot` | The authoritative settlement state at one time, plus total population. |
| `Patch` | Materialized fine detail for one settlement: households with members and workers. |
| `Engine` | One branch of one running simulation. |
| `Fact` | One answer to a `FactQuery`, or a gap. |
| `CausalChain` | An event with its cause chain and its consequences. |

## Layout

| Path | Purpose |
|---|---|
| `doc.go` | Package documentation and a runnable shape of the API |
| `config.go` | `Config`, `DefaultConfig`, `Validate`, `ErrInvalidConfig` |
| `resources.go` | `ResourceKind`, `ResourceStock`, fixed resource order and helpers |
| `time.go` | `Time` in days and the day/year constants |
| `event.go` | `Event`, `EventType`, `EventID`, `Evidence`, `Field`, `ErrEventNotFound` |
| `substrate.go` | `Substrate`, `Cell`, `NewSubstrate` and the yaee world reader |
| `ecology.go` | Biome classification, flora/fauna derivation, ecology capacity weights, and `AttrFlora`/`AttrFauna` |
| `mechanisms.go` | `Phase`, `MechanismInfo`, the mechanism registry, `Mechanisms()`, and the built-in mechanisms |
| `entity.go` | `Entity`, `Relation`, entity/relation queries, `AddEntity`, `AddRelation`, `EndRelation` |
| `belief.go` | `Belief`, `BeliefQuery`, `Beliefs`, `Belief`, `QueryBeliefs`, `SetBelief` |
| `transport.go` | `TravelEdge`, `Telling`, `TellingQuery`, `TravelEdges`, `Tellings`, `QueryTellings`, `Tell`, and the travel graph |
| `records.go` | `Record`, `RecordQuery`, `Records`, `QueryRecords`, `AddRecord`, and `ErrInvalidRecord` |
| `rivers.go` | `RiverMap`, `RiverSegment`, `NewRiverMap`, Strahler order, and the drainage attribute constants |
| `lakes.go` | `LakeMap`, `LakeSegment`, `NewLakeMap`, and the lake attribute constants |
| `engine.go` | `Engine`, `New`, `Settlement`, `Snapshot`, `Advance`, step, subsistence, update helpers |
| `audit.go` | `Change`, `FieldChange`, `ChangeQuery`, `Changes`, `QueryChanges`, mechanism-attributed state deltas, `Contributors` helper, and belief decay |
| `commands.go` | `Materialize`, `Override`, `Branch` |
| `query.go` | `Query`, `QueryEvents`, `Explain` and their types |
| `artifact.go` | `Write`, `Read`, `Marshal`, artifact magic, format and module version |
| `internal/cerrs` | Constant sentinel errors |
| `cmd/simulation` | The development command |
| `docs/design-principles.md` | Guiding principles for shared state, the audit route, observability, noisy loops, complexity, and build order |
| `docs/audit-contract.md` | `Change` audit receipts, `Contributors` rules, and belief decay/forgetting |
| `docs/mechanism-contract.md` | Mechanism registration, phases, streams, and step order |
| `docs/entity-contract.md` | Entities, typed relations, validity intervals, and as-of queries |
| `docs/information-contract.md` | Transport graph, tellings, delivery, relay decay, arrival and belief rules |
| `docs/rivers-contract.md` | Drainage attributes, sample-level river map, substrate river fields, and river commands |
| `docs/lakes-contract.md` | Lake depth attributes, sample-level lake map, substrate lake fields, and lake commands |
| `docs/ecology-contract.md` | Biome classification, flora/fauna derivation, ecological capacity factor, and ecology fields |
| `docs/ecology-dynamics-contract.md` | Dynamic settlement game and forest stocks, the `ecology` mechanism, depletion events, effective capacity, and config fields |
| `docs/needs-contract.md` | Resource kinds, needs formulas, scarcity events, deaths, growth, and validation |
| `docs/migration-contract.md` | Migration between settlements, satellite founding, config fields, events, and limits |
| `docs/society-contract.md` | Institutions, offices, people, society chains, record authors, and scarcity-driven raids |
| `docs/level-contract.md` | How coarse and fine levels refine each other |
| `docs/event-schema.md` | Event schema, event types, recording and belief rules |
| `docs/query-contract.md` | Views, queries, facts, gaps, causal chains |
| `docs/records-contract.md` | Records, automatic vs GM, queries, validation, limits |
| `docs/artifact.md` | Simulation artifact byte layout and validation |

## Public API

The root package `simulation` is the public surface.

Configuration:

```go
cfg := simulation.DefaultConfig() // Earth-like, 5 degree cells, 365 day steps
cfg.Seed = 42
cfg.MigrationRate = 0.05       // share of a fully unsatisfied settlement's
                                // population that may leave per step
cfg.SatelliteRadiusKm = 1500  // max distance from parent to a satellite cell;
                                // 0 disables satellite founding
cfg.SatellitePressure = 0.8   // share of effective capacity that triggers
                                // satellite founding
cfg.RaidChance = 0.25         // per-step probability a scarce settlement raids
                                // a richer neighbour; 0 disables raids
cfg.RaidShare = 0.1           // share of population raiding and of defender food
cfg.RaidMortality = 0.1       // share of raiders dying on each side
cfg.BeliefDecayPerStep = 0.1  // confidence lost per step by unreinforced telling beliefs
err := cfg.Validate()
```

Creating and advancing a simulation:

```go
eng, err := simulation.New(world, cfg) // founds settlements, writes time-0 snapshot
err = eng.Advance(ctx, 100)            // 100 steps of cfg.StepDays
```

Querying (read-only):

```go
res, err := eng.Query(simulation.FactQuery{
    Property: simulation.PropertyPopulation,
    View:     simulation.ViewTruth,
})
evs := eng.QueryEvents(simulation.EventQuery{Type: simulation.EventFamine})
chain, err := eng.Explain(simulation.EventID("evt-000012"))

// Audit receipts for continuous state changes.
changes := eng.QueryChanges(simulation.ChangeQuery{
    Subject: "settlement-0001", Mechanism: "subsistence", Field: "population",
})
for _, c := range changes {
    _ = c.Time       // day at the end of the step
    _ = c.Mechanism  // e.g. "subsistence", "ecology", "belief-decay"
    _ = c.Subject
    for _, fc := range c.Changes {
        _ = fc.Name  // population, food, game, belief.<prop>.confidence, ...
        _ = fc.Before
        _ = fc.After
    }
    _ = c.Events     // journal events emitted for the subject in that step
    _ = c.Reason
}
```

Changing state (journaled):

```go
patch, err := eng.Materialize("settlement-0001")
ev, err := eng.Override(simulation.Override{
    Kind: simulation.OverridePopulation, Settlement: "settlement-0001", Population: 5000,
})
branch, err := eng.Branch("what-if")

polity, err := eng.AddEntity(simulation.EntityPolity, "Kingdom")
rel, err := eng.AddRelation(simulation.RelationControls, polity.ID, "settlement-0001", 1)
ended, err := eng.EndRelation(rel.ID)
```

Mechanisms and the entity store (read-only):

```go
mechs := simulation.Mechanisms()
entities := eng.Entities()
authorities := eng.AuthoritiesAt("settlement-0001", 0) // 0 means now
past := eng.QueryRelations(simulation.RelationQuery{
    To: "settlement-0001", Kind: simulation.RelationControls, AsOf: 365,
})

// Beliefs are first-class state, with as-of history.
held, ok := eng.Belief("settlement-0001", simulation.PropositionPopulation)
allBeliefs := eng.QueryBeliefs(simulation.BeliefQuery{AsOf: 365})
set, err := eng.SetBelief(polity.ID, "sacred_mountain", "dead_god", 0, 0.6)

// Transport, tellings, records, and belief aggregation.
edges := eng.TravelEdges()
tellings := eng.Tellings()
late := eng.QueryTellings(simulation.TellingQuery{To: "settlement-0001", ArrivedBy: 730})
sent, err := eng.Tell("settlement-0001", "sacred_mountain", "dead_god", 0, 0.9)
records := eng.QueryRecords(simulation.RecordQuery{EventType: simulation.EventFamine})
heldBelief, ok := eng.Belief("settlement-0001", simulation.PropositionPopulation)
_ = heldBelief.Uncertainty // +/- error bar of the aggregated reports

// The exact sample-level river and lake maps of a world (need erosion's
// attributes).
rivers, err := simulation.NewRiverMap(world, cfg.RiverMinDrainageKm2)
lakes, err := simulation.NewLakeMap(world, cfg.LakeMinDepthKm)
// Per-cell water and ecology fields are on the substrate cells:
for _, c := range eng.Substrate().Cells {
    _ = c.RiverSamples
    _ = c.RiverShare
    _ = c.MaxDrainageAreaKm2
    _ = c.LakeSamples
    _ = c.LakeShare
    _ = c.MaxLakeDepthKm
    _ = c.Freshwater
    _ = c.Biome  // e.g. "temperate_forest"
    _ = c.Flora  // 0 to 1, vegetation productivity
    _ = c.Fauna  // 0 to 1, wild animal resource density
    _ = c.Capacity
}
// Which optional ecology attributes were read (empty means derived):
_ = eng.Substrate().FloraAttribute
_ = eng.Substrate().FaunaAttribute

// Settlement resource and ecology state (deep copies; see
// docs/needs-contract.md and docs/ecology-dynamics-contract.md).
for _, s := range eng.Settlements() {
    for _, r := range s.Resources { // always food, water, fuel in order
        _ = r.Kind     // simulation.ResourceFood, ResourceWater, ResourceFuel
        _ = r.Stock    // person-years
    }
    _ = s.Game             // 0 to 1, dynamic wild animal density
    _ = s.Forest           // 0 to 1, dynamic forest/wood density
    _ = s.NeedSatisfaction // 0 to 1, least satisfaction of the last step
    _ = s.Scarcity         // []ResourceKind, omitted when none
    _ = s.LastScarcity     // most recent scarcity event ID, omitted when none
}
scarcityEvents := eng.QueryEvents(simulation.EventQuery{Type: simulation.EventScarcity})
overhunting := eng.QueryEvents(simulation.EventQuery{Type: simulation.EventOverhunting})
deforestation := eng.QueryEvents(simulation.EventQuery{Type: simulation.EventDeforestation})
// Settlements can grow after time 0 as satellites are founded.
migrations := eng.QueryEvents(simulation.EventQuery{Type: simulation.EventMigration})
foundings := eng.QueryEvents(simulation.EventQuery{Type: simulation.EventSettlementFounded})
// Scarcity-driven raids carry the chronicle institution as their author when recorded.
raids := eng.QueryEvents(simulation.EventQuery{Type: simulation.EventRaid})
_ = migrations
_ = foundings
_ = raids
```

Saving and loading:

```go
err = eng.Write(file)
loaded, err := simulation.Read(file)
```

For full detail on every function and error, read the doc comments and the
contracts under `docs/`.

## Use

```sh
cd simulation

# Run over a yaee datafile and write an artifact.
go run ./cmd/simulation run -in ../tmp/erosion-in.yaee -out ../tmp/sim.json \
  -seed 7 -years 20 -cell-degrees 30

# Or run directly in a world directory (docs/world-directory.md):
# loads erosion-domain over base when present, otherwise climate-world,
# erosion-world, or base; applies climate-downscaled when present, otherwise
# climate-grid, over the attached climate; writes simulation/sim.json.
go run ./cmd/simulation run -world ../tmp/worlds/seed-1 -years 20 -cell-degrees 30
go run ./cmd/simulation query -in ../tmp/worlds/seed-1 -view truth -property population

# Query truth, record, or belief.
go run ./cmd/simulation query -in ../tmp/sim.json -view truth -property population

# List events, list audit changes, print a readable timeline, or explain one.
go run ./cmd/simulation events -in ../tmp/sim.json -type famine -min-importance 0.8
go run ./cmd/simulation changes -in ../tmp/sim.json -subject settlement-0001 -mechanism subsistence -field population
go run ./cmd/simulation log -in ../tmp/sim.json -settlement settlement-0001
go run ./cmd/simulation log -in ../tmp/sim.json -view record > ../tmp/sim.log
go run ./cmd/simulation explain -in ../tmp/sim.json -event evt-000019

# Inspect mechanisms and entities.
go run ./cmd/simulation mechanisms
go run ./cmd/simulation entities -in ../tmp/sim.json -kind settlement

# Add a non-territorial people, place a person in it, end the membership.
go run ./cmd/simulation add-entity -in ../tmp/sim.json -out ../tmp/sim-e1.json \
  -kind people -name "Diaspora"
go run ./cmd/simulation add-entity -in ../tmp/sim-e1.json -out ../tmp/sim-e2.json \
  -kind person -name "A wanderer"
go run ./cmd/simulation add-relation -in ../tmp/sim-e2.json -out ../tmp/sim-e3.json \
  -kind member_of -from entity-0002 -to entity-0001 -strength 1
go run ./cmd/simulation entities -in ../tmp/sim-e3.json -entity entity-0001
go run ./cmd/simulation end-relation -in ../tmp/sim-e3.json -out ../tmp/sim-e4.json \
  -relation relation-0001

# Inspect beliefs, or set one as the GM.
go run ./cmd/simulation beliefs -in ../tmp/sim.json -holder settlement-0001
go run ./cmd/simulation beliefs -in ../tmp/sim.json -holder settlement-0001 -as-of-days 365
go run ./cmd/simulation set-belief -in ../tmp/sim.json -out ../tmp/sim-bel.json \
  -holder settlement-0001 -proposition sacred_mountain -label dead_god -confidence 0.6

# Inspect the transport graph and tellings.
go run ./cmd/simulation travel -in ../tmp/sim.json
go run ./cmd/simulation tellings -in ../tmp/sim.json -proposition famine_nearby
go run ./cmd/simulation log -in ../tmp/sim.json -type telling_arrived | head

# The sample-level river and lake maps from an eroded world, and the
# substrate's water cells from an artifact.
go run ./cmd/simulation rivers -in ../tmp/erosion-out.yaee -summary-only
go run ./cmd/simulation rivers -in ../tmp/erosion-out.yaee -out ../tmp/rivers.json
go run ./cmd/simulation lakes -in ../tmp/eroded-25km-lakes.yaee -summary-only
go run ./cmd/simulation substrate -in ../tmp/sim.json -rivers-only
go run ./cmd/simulation substrate -in ../tmp/sim.json -lakes-only

# Materialize a settlement, override it, or fork the history.
go run ./cmd/simulation materialize -in ../tmp/sim.json -out ../tmp/sim-mat.json \
  -settlement settlement-0001
go run ./cmd/simulation override -in ../tmp/sim-mat.json -out ../tmp/sim-ovr.json \
  -settlement settlement-0001 -population 5000
go run ./cmd/simulation branch -in ../tmp/sim-ovr.json -out ../tmp/sim-br.json -name what-if
```

### Commands and flags

`run` reads a yaee datafile, builds a default `Config` with these flags, and
writes an artifact. Every other `Config` field keeps its `DefaultConfig` value.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | input yaee datafile |
| `-out` | string | required | output simulation artifact |
| `-seed` | uint64 | 1 | master seed |
| `-years` | int | 100 | number of steps (years with the default `StepDays` of 365) |
| `-cell-degrees` | float64 | 5 | side of one coarse substrate cell, degrees |
| `-max-settlements` | int | 0 | cap on initial settlements; 0 means no cap |
| `-literacy-rate` | float64 | 0.5 | share of literate settlements |
| `-travel-speed` | float64 | 30 | overland telling speed, km/day |
| `-travel-neighbors` | int | 3 | nearest settlements joined per settlement; 0 disables transport |
| `-telling-max-hops` | int | 2 | maximum hops a telling may travel |
| `-telling-decay` | float64 | 0.85 | confidence multiplier per relay hop |
| `-telling-drift` | float64 | 0.25 | relative standard deviation of numeric drift per relay hop |
| `-famine-fear-penalty` | float64 | 0.5 | share of growth removed at full `famine_nearby` confidence |
| `-lake-min-depth` | float64 | 0.01 | least lake depth for a lake sample, km |
| `-water-consumption` | float64 | 1 | water consumed per person per year, person-years |
| `-water-yield` | float64 | 1.5 | water produced per person per year at supply factor 1, person-years |
| `-fuel-consumption` | float64 | 1 | fuel consumed per person per year, person-years |
| `-fuel-yield` | float64 | 1.5 | fuel produced per person per year at supply factor 1, person-years |
| `-scarcity-mortality` | float64 | 0.1 | share of population dying in one step at total absence of water or fuel, 0 to 1 |
| `-game-regeneration` | float64 | 0.1 | share of the gap to the cell's fauna carrying density regenerated per step, 0 to 1 |
| `-forest-regeneration` | float64 | 0.1 | share of the gap to the cell's flora carrying density regenerated per step, 0 to 1 |
| `-game-harvest-at-capacity` | float64 | 0.5 | share of game stock harvested per step at population equal to capacity, 0 to 1 |
| `-forest-harvest-at-capacity` | float64 | 0.3 | share of forest stock harvested per step at population equal to capacity, 0 to 1 |
| `-game-yield` | float64 | 0.1 | wild food produced per person per year at game density 1, person-years |
| `-depletion-threshold` | float64 | 0.5 | share of carrying density below which a game/forest stock is depleted, > 0 and <= 1 |
| `-migration-rate` | float64 | 0.05 | share of a completely unsatisfied settlement's population that may leave per step, 0 to 1 |
| `-satellite-radius-km` | float64 | 1500 | maximum distance from a parent settlement to a satellite target cell, km; 0 disables satellite founding |
| `-satellite-pressure` | float64 | 0.8 | share of effective carrying capacity at which a satisfied settlement may found a satellite, > 0 and <= 1 |
| `-raid-chance` | float64 | 0.25 | per-step probability that a scarce settlement raids a richer neighbour, 0 to 1; 0 disables raids |
| `-raid-share` | float64 | 0.1 | share of population raiding and share of defender food sought, > 0 and <= 1 |
| `-raid-mortality` | float64 | 0.1 | share of the raiding party that dies on each side, 0 to 1 |
| `-belief-decay` | float64 | 0.1 | share of confidence a telling-derived belief loses per step without new evidence, 0 to 1 |

`query`

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-view` | string | `truth` | `truth`, `record`, or `belief` |
| `-property` | string | `population` | `population` or `famine_cause` |
| `-settlement` | string | all | settlement id |
| `-as-of-days` | int64 | 0 | latest state at or before this day; 0 means current time |

`events`

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-settlement` | string | all | settlement id |
| `-type` | string | all | event type |
| `-min-importance` | float64 | 0 | least importance |
| `-recorded-only` | bool | false | keep only recorded events |
| `-from-days` | int64 | 0 | first day, inclusive |
| `-to-days` | int64 | 0 | last day, inclusive; 0 means current time |

`changes` lists audit change receipts from an artifact as JSON.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-subject` | string | all | only changes to this entity or settlement id |
| `-mechanism` | string | all | only changes made by this mechanism |
| `-field` | string | all | only changes to this field, such as `population` or `game` |
| `-from-days` | int64 | 0 | first day, inclusive |
| `-to-days` | int64 | 0 | last day, inclusive; 0 means current time |

`log` prints the journal as a plain-text timeline, one line per event, for
people rather than programs.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-settlement` | string | all | settlement id |
| `-view` | string | `truth` | `truth` prints every event; `record` prints recorded events only |
| `-type` | string | all | event type |
| `-min-importance` | float64 | 0 | least importance |
| `-from-days` | int64 | 0 | first day, inclusive |
| `-to-days` | int64 | 0 | last day, inclusive; 0 means current time |

Each line has the form `day <n> (<y>y) <event id> <type> <subjects>:
<before/after fields>, cause=<id>, name="...", importance=<v>
recorded=true`. Fields that were only set after the event print as `name=value`;
fields changed by it print `name before -> after`.

`mechanisms` takes no flags and prints the registered mechanisms in run order
as JSON.

`entities` lists entities and relations from an artifact.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-kind` | string | all | entity kind |
| `-relation` | string | all | relation kind |
| `-entity` | string | all | only this entity and its relations |
| `-as-of-days` | int64 | 0 | show relations active at this day; 0 means current time |
| `-all-relations` | bool | false | show ended relations too |

`add-entity`: `-in`, `-out`, `-kind` (all required), `-name` (default empty).
It writes `entity_added` and prints the new entity.

`add-relation`: `-in`, `-out`, `-kind`, `-from`, `-to` (all required),
`-strength` (float64, default 1). It writes `relation_added` and prints the new
relation.

`end-relation`: `-in`, `-out`, `-relation` (all required). It sets the end
time to the artifact's current time, writes `relation_ended`, and prints the
ended relation.

`beliefs` lists beliefs from the snapshot at a time.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-holder` | string | all | entity id holding the belief |
| `-proposition` | string | all | belief proposition |
| `-as-of-days` | int64 | 0 | beliefs as of this day; 0 means current time |

`set-belief`: `-in`, `-out`, `-holder`, `-proposition` (all required),
`-label` (default empty), `-numeric` (float64, default 0), `-confidence`
(float64, default 0.5). It writes `belief_set` and prints the belief.

`travel` lists the directed overland transport graph as JSON (`From`, `To`,
`DistanceKm`, `TravelDays`). Flags: `-in` (required), `-from` (only edges from
this settlement), `-to` (only edges to this settlement).

`tellings` lists tellings from an artifact as JSON.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-from` | string | all | sending settlement id |
| `-to` | string | all | receiving settlement id |
| `-proposition` | string | all | what the telling is about |
| `-sent-by-days` | int64 | 0 | only tellings sent at or before this day; 0 means now |
| `-arrived-by-days` | int64 | 0 | only tellings that arrived at or before this day |

`tell`: `-in`, `-out`, `-from`, `-proposition` (all required), `-label`
(default empty), `-numeric` (float64, default 0), `-confidence` (float64,
default 0.5). It calls `Tell`, saves, and prints the created tellings as JSON.

`records` lists records from an artifact as JSON.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-event` | string | all | event id |
| `-type` | string | all | event type |
| `-author` | string | all | author entity id |
| `-medium` | string | all | medium |
| `-as-of-days` | int64 | 0 | records written at or before this day; 0 means now |

`add-record`: `-in`, `-out`, `-event`, `-medium` (all required), `-author`,
`-claim`, `-numeric` (float64, default 0), `-label`. It calls `AddRecord`, saves,
and prints the record.

`advance`: `-in`, `-out` (required), `-steps` (int, default 1). It calls
`Advance(steps)` and saves the artifact, printing the branch, time, and event
count. This is how you advance an artifact after GM edits such as `tell`,
`override`, or `set-belief`.

`rivers` reads a yaee datafile (not an artifact) and writes the sample-level river map as JSON.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | input yaee datafile |
| `-out` | string | standard output | output JSON file |
| `-min-drainage-km2` | float64 | 10000 | least drainage area for a river sample |
| `-summary-only` | bool | false | omit `segments` and print only the counts |

`lakes` reads a yaee datafile (not an artifact) and writes the sample-level lake map as JSON.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | input yaee datafile |
| `-out` | string | standard output | output JSON file |
| `-min-depth-km` | float64 | 0.01 | least lake depth for a lake sample |
| `-summary-only` | bool | false | omit `segments` and print only the counts and maximum depth |

`substrate` reads a simulation artifact and writes its substrate header and cells as JSON.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-out` | string | standard output | output JSON file |
| `-rivers-only` | bool | false | only cells with at least one river sample |
| `-lakes-only` | bool | false | only cells with at least one lake sample |

`explain`: `-in` (required), `-event` (required).
`materialize`: `-in`, `-out`, `-settlement` (all required).
`override`: `-in`, `-out`, `-settlement` (all required), `-population` (float64,
default 0).
`branch`: `-in`, `-out`, `-name` (all required).
`version` prints `0.14.0-alpha`.
`help` prints command help.

Every command prints JSON on standard output (except `log`, which prints text)
and errors on standard error.
Exit status is 0 on success, 1 on failure, and 2 on a usage error.
`simulation <command> -help` prints that command's flags.

## Determinism

Every random draw comes from a stream derived from `Config.Seed`, a stream
number, an entity index, and a step; nothing reads the clock or global random
state. Mechanisms run in phase order, settlements run in founding order,
events are numbered in order, and JSON map keys are written in sorted order.
The same world, config, and command sequence give the same artifact bytes on
the same CPU architecture; ARM and AMD may differ in floating-point rounding,
as everywhere in this repository.

The artifact records `simulation_version` (`0.14.0-alpha`), `format_version`
(`13`), the mechanism schedule (including `ecology` before `subsistence`,
`belief-decay` between `subsistence` and `information`, `migration` between
`census` and `conflict`, and `conflict` before `settlement-fate`), the
full `Config`, the embedded `Substrate`
(including `Biome`, `Flora`, `Fauna`, `FloraAttribute`, `FaunaAttribute`, and
its `Hash`), the `Branch` name, the `time_days`, the event sequence, every
`Entity`, `Relation`, `Belief` (with its `Accounts`, `Uncertainty`, and
error-bar inputs), `Telling`, and `Record`, every `Event`, every `Change`,
every `Settlement`, every `Snapshot` (including the beliefs in force at its
time), and every `Patch`. `Read` validates all of them (including ecology,
belief-account, record, and change fields) and rebuilds the transport graph
from the settlement positions. The exact layout is in `docs/artifact.md`; the
belief, telling, record, and audit rules are in `docs/query-contract.md`,
`docs/information-contract.md`, `docs/records-contract.md`, and
`docs/audit-contract.md`.

## Development

From `simulation/`:

```sh
go vet ./...
go test ./...
```

The tests use a tiny generated yaee world (4 plates, 2000 km sample spacing,
no tectonic motion) and a famine-prone config so that a full run takes
milliseconds. They cover config validation, substrate coverage and attributes,
biome classification and ranges, flora/fauna derivation and overrides,
ecology-driven capacity, the no-climate/no-hydrology fallback, a deterministic
100-year run, mechanism order and no-op invariance, entity/relation
invariants, relation lifecycle and as-of queries, first-class beliefs and
their snapshots, transport graph and telling delivery, numeric drift, belief
account aggregation and error bars, records (automatic and GM), belief-driven
decisions, river and lake maps and their aggregation in the substrate combined
with ecology, multi-resource founding stocks, wet versus dry climate
satisfaction and scarcity, need satisfaction scaling growth, scarcity
mortality, scarcity event transitions and fields, famine semantics with
resources, resource determinism, round trips, branch and snapshot isolation,
resource artifact validation (`needs_test.go`), dynamic game/forest founding,
regeneration, harvest pressure, depletion event transitions and recovery,
wild-food and forest-fuel production, effective-capacity growth, stock
determinism/round trip/branch/snapshot isolation, and corrupt stock validation
(`ecology_dynamics_test.go`), migration amounts, selection, causes and
recording, satellite founding guards, satellite fields/entities/beliefs/events
and travel-graph rebuild, multi-step satellite determinism, round trips, and
growing snapshots, and `last_scarcity_event` tracking (`migration_test.go`),
society chains at founding and satellite founding, chain resolution and ending,
census gating and chronicle authorship, frozen beliefs after ending a
chronicle, literate event/record authorship, exact raid events and guards,
raid determinism/round-trip/branch isolation, and unknown event-author
rejection (`society_test.go`),
mechanism-attributed `Change` records, change query filters, scarcity
transition receipts, same-step `Contributors` and `Explain` over them,
telling-derived belief decay and forgetting, artifact round-trip and branch
isolation of changes, and corrupt-change rejection (`audit_test.go`),
determinism, invariants, causal chains, query
views and gaps, artifact round trips and errors (including corrupt ecology,
belief, record, resource, game/forest, and event-author fields), branch
isolation, override journaling, and materialization conservation and surprise
budgets.
