# Migration and satellite founding contract

How people move between settlements and how new satellite settlements are
founded. Implemented in `simulation/mechanisms.go`
(`PhaseMigration`, `migrationMechanism`), `simulation/engine.go`
(`effectiveCapacity`, `stepSubsistence`, `Settlement.LastScarcity`),
`simulation/config.go`, `simulation/event.go`, and validated in
`simulation/artifact.go`.

Normative words: **must**, **should**, **may**.

## 1. The `migration` mechanism

`PhaseMigration Phase = 25`, whose `String()` is `"migration"`, runs after
`census` (20) and before `conflict` (27) and `settlement-fate` (30).
`migrationMechanism` is registered in `init()` after `censusMechanism` and
before `conflictMechanism` and `settlementFateMechanism`, with:

- `Name`: `"migration"`
- `Phase`: `PhaseMigration` (25)
- `Stream`: 0 (it draws no random numbers; see the satellite literacy draw in
  section 3)
- `Description`: `Moves people from scarce settlements to neighbours with room and founds satellite settlements under population pressure.`

Let `n` be the number of settlements at the start of the mechanism. Both passes
visit settlement indices `0 .. n-1` in founding order. Settlements founded by
this mechanism are not visited again until the next step.

### 1a. Migration between existing settlements

For each source settlement `src` in founding order with:

- `src.Abandoned == false`,
- `src.Population > 0`, and
- `src.NeedSatisfaction < 1`:

find destination candidates among `src`'s one-hop transport neighbours
(`neighborsOf(src.ID)`). A destination `dst` is a candidate when:

- `dst.Abandoned == false`,
- `dst.Population > 0`,
- `dst.Population < dst.Capacity`,
- `dst.NeedSatisfaction > src.NeedSatisfaction`, and
- `dst.Capacity - dst.Population > 0` (spare capacity).

Choose the candidate with the greatest spare capacity `dst.Capacity -
dst.Population`; ties go to the lower settlement index (founding order). If
there is no candidate, no migration happens for this source.

```
wanted   = floor(src.Population * MigrationRate * (1 - src.NeedSatisfaction))
migrants = min(wanted, floor(dst.Capacity - dst.Population))
```

If `migrants < 1`, no migration happens. Otherwise:

- `src.Population -= migrants` and `dst.Population += migrants`, both clamped
  to at least 0.
- Any materialized patch for `src` and `dst` is reconciled with its new
  population (`reconcilePatch`).
- A `migration` event is emitted (section 1b).

Sources are processed in founding order, so a later source sees an earlier
source's updated destination population and spare capacity. It is deterministic
and draws no random numbers.

### 1b. The `migration` event

`EventMigration EventType = "migration"` in `simulation/event.go`.

| Field | Value |
|---|---|
| `type` | `migration` |
| `subjects` | `[src.ID, dst.ID]` |
| `before` | `from_population` = source population before; `to_population` = destination population before |
| `after` | `from_population` = source population after; `to_population` = destination population after; `migrants` = people moved |
| `cause` | `src.LastScarcity` (the source's most recent scarcity event ID), or empty when it has none |
| `contributors` | omitted |
| `reason` | `population left a scarce settlement for one with more room` |
| `importance` | 0.4 |
| `recorded` | `isLiterate(src.ID) \|\| isLiterate(dst.ID)` |
| `evidence` | `derived` |
| `detail` | `from`, `to` (settlement IDs); `migrants`, `from_need_satisfaction`, `to_need_satisfaction` (floats formatted `%.6f`) |

`Settlement.LastScarcity` (`last_scarcity_event`, omitted when empty) is the
most recent `scarcity` event affecting the settlement. `stepSubsistence` sets
it when it emits a `scarcity` event; if several are emitted for one settlement
in one step, the last in resource order (food, water, fuel) wins.

### 1c. Effective carrying capacity

`func (e *Engine) effectiveCapacity(s *Settlement) float64` returns
`s.Capacity * ratio`:

```
cell     = Substrate.Cells[s.Cell]
denom    = FloraCapacityWeight * clamp01(cell.Flora)
         + FaunaCapacityWeight * clamp01(cell.Fauna)
ratio    = 1 if denom <= 0
         else clamp01((FloraCapacityWeight * clamp01(s.Forest)
                      + FaunaCapacityWeight * clamp01(s.Game)) / denom)
effectiveCapacity = s.Capacity * ratio
```

`FloraCapacityWeight` is 0.7 and `FaunaCapacityWeight` is 0.3. Both
`stepSubsistence` (for logistic growth) and satellite founding use this helper.
It never overwrites `s.Capacity`.

## 2. Config fields

Added to `Config` after `DepletionThreshold`:

| Field | JSON | Default | Range | Unit / meaning |
|---|---|---|---|---|
| `MigrationRate` | `migration_rate` | 0.05 | finite, `[0, 1]` | Share of a completely unsatisfied settlement's population that may leave per step, scaled by `1 - NeedSatisfaction` |
| `SatelliteRadiusKm` | `satellite_radius_km` | 1500 | finite, `>= 0` | Maximum great-circle distance, in km, from a parent cell centre to a satellite target cell; 0 disables satellite founding |
| `SatellitePressure` | `satellite_pressure` | 0.8 | finite, `> 0` and `<= 1` | Share of effective carrying capacity at which a satisfied settlement may found a satellite |

`Config.Validate` returns an error wrapping `ErrInvalidConfig` naming each bad
field. Command flags for `simulation run`:

| Flag | Config field | Type | Default |
|---|---|---|---|
| `-migration-rate` | `MigrationRate` | float64 | 0.05 |
| `-satellite-radius-km` | `SatelliteRadiusKm` | float64 | 1500 |
| `-satellite-pressure` | `SatellitePressure` | float64 | 0.8 |

## 3. Satellite founding

After the migration pass, the mechanism considers the settlements that existed
at the start of the mechanism (`0 .. n-1`), in founding order. A settlement
`src` may found **at most one** satellite per step when all of these hold:

1. `src` is active (`!src.Abandoned`) and `src.Population > 0`;
2. `src.NeedSatisfaction >= 1` (it met all its needs this step);
3. `effectiveCapacity := e.effectiveCapacity(src)` is greater than 0 and
   `src.Population >= SatellitePressure * effectiveCapacity`;
4. `SatelliteRadiusKm > 0`.

### 3a. Target cell

The target is the cell among `Substrate.Cells` that:

- has `LandFraction > 0`, `Capacity > 0`, and `Capacity >= MinimumCapacity`;
- is **not** the cell of any existing settlement, including abandoned ones and
  satellites founded earlier in the same step;
- is within `SatelliteRadiusKm` of the parent cell centre, using the
  great-circle distance between cell centres (`latLonVec` and `greatCircleKm`
  with `Substrate.RadiusKm`), i.e. `distance <= SatelliteRadiusKm`.

Among those cells, pick the nearest to the parent cell centre; ties go to the
lowest cell index. If there is no such cell, no satellite is founded.

### 3b. Settler count and parent

```
satPop = max(1, floor(cell.Capacity * 0.02))
```

(`initialPopulationShare = 0.02`.) If `src.Population <= satPop`, no satellite
is founded: the parent must not be emptied. Otherwise:

- `src.Population -= satPop`; any materialized patch for `src` is reconciled.
- `e.nextSettlement` is incremented; the new settlement has:
  - `ID = "settlement-%04d"` with the new `nextSettlement`;
  - `Name = settlementName(Config.Seed, uint64(nextSettlement-1))`;
  - `Cell`, `Lat`, `Lon` from the target cell;
  - `Population = satPop`;
  - `Resources` in fixed order food, water, fuel:
    `satPop * initialFoodYears` (1), `satPop * WaterConsumptionPerCapita`,
    `satPop * FuelConsumptionPerCapita`;
  - `Game = clamp01(cell.Fauna)`, `Forest = clamp01(cell.Flora)`;
  - `NeedSatisfaction = 1`, `Scarcity = nil`;
  - `Capacity = cell.Capacity`;
  - `Founded = target` (the step's end time), and no `Last*` event fields
    (`LastPoorHarvest`, `LastFamine`, `LastScarcity` all empty).
- An `Entity` is appended with the same `ID`, `Kind = EntitySettlement`,
  `Name`, and `Created = target`.
- The society chain is created by `foundSociety(&settlement, literate, target)`
  with `literate = newStream(Seed, streamFounding,
  uint64(nextSettlement-1), uint64(stepIndex+1)).Float64() < LiteracyRate`
  (the initial foundings at time 0 used step 0, so satellites draw a distinct
  stream). The council/speaker chain is always created; the
  chronicle/keeper chain is created when `literate` is true. All its entities
  have `Created = target` and all its relations `Since = target`, `Until = 0`,
  `Strength = 1`, with no separate entity or relation events; see
  [society-contract.md](society-contract.md).
- The founding population belief is created with
  `e.setBelief(id, PropositionPopulation, "", math.Round(satPop), 0.9,
  BeliefSourceFounding, target, nil)`.
- The new settlement is appended to `e.settlements`, so later steps include
  it. It is not visited again in this mechanism's step.

### 3c. The satellite `settlement_founded` event

The event is emitted at `target` with:

| Field | Value |
|---|---|
| `type` | `settlement_founded` |
| `subjects` | `[newID]` |
| `after` | `population` = `satPop`; `capacity` = `cell.Capacity` |
| `cause` | empty |
| `reason` | `population pressure founds a satellite settlement` |
| `importance` | 0.3 |
| `recorded` | `literate && 0.3 >= recordImportance` (the seeded draw that created the chronicle chain) |
| `evidence` | `derived` |
| `detail` | `name`, `cell` (decimal), `literate` (`true`/`false`), `council` (council institution ID), `lat_deg`, `lon_deg` (`%.6f`), `source` = `satellite`, `parent` = parent settlement ID; and when literate `chronicle` (chronicle institution ID) |

### 3d. Transport graph

If at least one satellite was founded in the step, the mechanism rebuilds the
transport graph over all settlements:

```
e.travel = buildTravelGraph(e.settlements, e.sub.RadiusKm, e.cfg)
```

So later steps, `TravelEdges()`, and artifact writes include the new
settlement. `Read` and `Branch` also rebuild or copy the graph over the
settlement list.

## 4. Artifact implications

- Module `Version` is `0.14.0-alpha` and `ArtifactFormatVersion` is `13`.
- `Settlement` gained `last_scarcity_event` in format 11 and no longer carries
  `literate` since format 12; literacy is the active chronicle chain in
  `entities`/`relations`. No extra numeric validation is applied to
  `last_scarcity_event` beyond being a string; `checkSettlement` validates the
  other settlement fields as before.
- The number of settlements is **not** fixed after time 0. Each step's snapshot
  contains the settlements that existed at that time, so later snapshots may
  have more entries than the time-0 snapshot, and `settlements` may grow over
  time. `next_settlement` in the artifact is the next ID counter and equals
  the number of settlements created so far (initial plus satellites) as long as
  no settlement IDs were assigned outside the counters.
- `Write` encodes the current settlement list and `next_settlement`; `Read`
  validates every top-level and snapshot settlement and rebuilds the transport
  graph from all settlement positions; `Branch` deep-copies the settlement
  list, snapshots, beliefs, entities, and transport graph.

## 5. Limits

- Migration carries no resources: people move, but food, water, fuel, game,
  and forest stay with the settlement. There is no trade or resource transfer.
- Migration only moves from an unsatisfied settlement (`NeedSatisfaction < 1`)
  to a one-hop transport neighbour that is strictly better satisfied and has
  spare capacity. It never moves people when all settlements have
  `NeedSatisfaction` 1.
- A destination's `NeedSatisfaction` is the value from the subsistence phase of
  this step; migration does not recompute it.
- Abandoned settlements' cells are not reused by satellite founding (a target
  cell must not be the cell of any existing settlement, including abandoned
  ones), and abandoned settlements are not migration destinations.
- Each parent founds at most one satellite per step, and only on an unoccupied
  suitable cell within `SatelliteRadiusKm`.
- New settlements first participate in all mechanisms on the next step.
- Migration uses the existing overland transport graph (`TravelNeighbors`,
  `TravelSpeedKmPerDay`); there are no roads, sea routes, or other channels,
  and no model of trade, remittances, or refugees beyond the one-hop move.
- Satellite founding is deterministic and does not draw a random target cell;
  only the new settlement's literacy (its chronicle chain) uses the seeded
  founding stream. A satellite's society relations begin at `target`, so
  `speakerAt`/`chronicleAt` at the pre-step `e.now` during that step do not yet
  resolve them; they resolve once the step completes.
