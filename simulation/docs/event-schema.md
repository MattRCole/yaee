# Event schema and journal rules

The schema of `simulation.Event`, the event types of slice 1, how events are
recorded, and how beliefs update. The journal is the truth layer; see
[query-contract.md](query-contract.md) for how records and beliefs are
projected from it.

Normative words: **must**, **should**, **may**.

## 1. Event JSON shape

`Event` is `simulation/event.go`. JSON fields are written in this order; empty
slices and maps with `omitempty` are omitted.

| Field | JSON name | Type | Presence | Meaning |
|---|---|---|---|---|
| `ID` | `id` | string | always | `evt-%06d`, 1-based within the branch's journal |
| `Branch` | `branch` | string | always | The branch on which the event was written |
| `Seq` | `sequence` | uint64 | always | Position in the branch's journal, starting at 1 |
| `Time` | `time_days` | int64 | always | Simulation time in days since the start |
| `Type` | `type` | string | always | One of the event types below |
| `Subjects` | `subjects` | string[] | omitted when empty | Affected entity IDs, in order |
| `Author` | `author` | string | omitted when empty | Entity ID of the chronicle institution that recorded the event, when resolved at emit time |
| `Before` | `before` | Field[] | omitted when empty | Changed state before the event |
| `After` | `after` | Field[] | omitted when empty | Changed state after the event |
| `Cause` | `cause` | string | omitted when empty | ID of the event that directly caused this one |
| `Contributors` | `contributors` | string[] | omitted when empty | Other same-step enabling event IDs, in journal order |
| `Reason` | `reason` | string | omitted when empty | Why the mechanism or actor did this |
| `Importance` | `importance` | float64 | always | 0 to 1, captured when the event happens |
| `Recorded` | `recorded` | bool | always | Whether it entered a durable in-world record |
| `Evidence` | `evidence` | string | always | `observed`, `corroborated`, `derived`, `heuristic`, or `uncertain` |
| `Detail` | `detail` | object of string to string | omitted when empty | Stable name/value pairs |

`Field`:

```json
{"name": "population", "value": 1234.5}
```

- Event IDs are assigned in the order events are emitted. A branch created by
  `Branch` copies its parent's journal unchanged, so the copied prefix keeps its
  original IDs, sequences, and `branch` values; new events continue the sequence
  with the new branch name.
- The recorded artifact has `sequence` equal to the number of events in the
  journal and the last event's ID suffix equal to that number.
- `Importance` is never inferred after the fact. It is set by the mechanism
  when it emits the event.
- `Evidence` vocabulary: `observed` (stated directly), `corroborated`
  (independent sources agree), `derived` (computed from recorded data),
  `heuristic` (uncertain inference), `uncertain` (plausible, not proven).
  Slice 1 events use `observed` or `derived`; query results for beliefs use
  `uncertain`.
- `Author` is filled by `emit` for a recorded event with a subject when the
  subject has an active chronicle chain at `e.now`: `Author` becomes the
  chronicle institution ID. The census mechanism sets it explicitly. Events at
  settlements without an active chronicle chain keep an empty `Author`; GM
  commands that are recorded at a literate settlement get its chronicle
  institution. Automatic records use `Event.Author` when non-empty, otherwise
  `Event.Subjects[0]`.

## 2. Event types

All event constants are in `simulation/event.go`. Unless noted, `subjects` is
`[settlementID]`, the event's `branch` is the engine's branch, and `contributors`
is empty. The rules for which same-step events populate `contributors`, and the
separate `Change` receipts for continuous state changes, are in
[audit-contract.md](audit-contract.md).

Constants used below: `recordImportance = 0.2`;
`harvest ~ Normal(HarvestMean, HarvestStdDev)` clamped to `[0.05, 2.5]`.

### `settlement_founded`

Written once per initial settlement at time 0, in founding order (capacity
descending, then cell index ascending), and again for each satellite founded
by the `migration` mechanism at the step's end time.

- `before`: omitted.
- `after`: `population` (initial population), `capacity` (persons).
- `cause`: empty.
- `reason`: `habitable cell above the minimum carrying capacity` for an
  initial settlement, or `population pressure founds a satellite settlement`
  for a satellite.
- `importance`: 0.3.
- `recorded`: `isLiterate(settlementID) && 0.3 >= 0.2`, i.e. the settlement has
  an active chronicle chain (for an initial settlement, `literate` from the
  seeded founding draw; for a satellite, its own seeded draw).
- `evidence`: `derived`.
- `detail`: `name`, `cell` (decimal integer), `literate` (`true`/`false`),
  `council` (council institution entity ID), `lat_deg`, `lon_deg` (six
  decimal places), and when literate `chronicle` (chronicle institution entity
  ID). For a satellite, also `source` = `satellite` and `parent` = the parent
  settlement ID; see [migration-contract.md](migration-contract.md).

Initial population is `max(1, floor(capacity * 0.02))`, food is
`population * initialFoodYears` (1 year), water is
`population * WaterConsumptionPerCapita`, fuel is
`population * FuelConsumptionPerCapita`, `NeedSatisfaction` is 1, and
`Scarcity` is empty. The society chain (`council`, `speaker` office and
person; plus `chronicle`, `keeper` office and person when literate) is created
silently before the event; the funding draw is
`newStream(Seed, streamFounding, foundingIndex, 0).Float64() < LiteracyRate`.
A satellite's draw is
`newStream(Seed, streamFounding, newSettlementIndex, stepIndex+1).Float64() < LiteracyRate`,
it founds its society chain at the step target, and it has the same resource
and ecology founding values as an initial settlement. See
[society-contract.md](society-contract.md).

### `overhunting`

Written by the `ecology` mechanism when a settlement's game stock crosses from
at or above `carryGame * DepletionThreshold` to below it in one step, where
`carryGame = clamp01(cell.Fauna)`. Consecutive depleted steps do not repeat
the event; a stock that recovers to at or above the threshold and later falls
below it emits a new one.

- `subjects`: `[settlement ID]`.
- `before`: omitted.
- `after`, in order: `game` (new `Settlement.Game`), `carry_game`
  (`carryGame`), `harvest_share` (the step's `gameHarvestShare`).
- `cause`: empty.
- `reason`: `game stock fell below DepletionThreshold of its carrying density`.
- `importance`: 0.5.
- `recorded`: `isLiterate(settlementID) && 0.5 >= 0.2`, i.e. the settlement
  has an active chronicle chain.
- `evidence`: `derived`.
- `detail`: `settlement`, `game`, `carry_game`, `harvest_share` — floats
  formatted with `%.6f`.

The regeneration, harvest, and threshold formulas are in
[ecology-dynamics-contract.md](ecology-dynamics-contract.md).

### `deforestation`

Written by the `ecology` mechanism when a settlement's forest stock crosses
from at or above `carryForest * DepletionThreshold` to below it in one step,
where `carryForest = clamp01(cell.Flora)`. Transition rules are the same as
`overhunting`.

- `subjects`: `[settlement ID]`.
- `before`: omitted.
- `after`, in order: `forest` (new `Settlement.Forest`), `carry_forest`
  (`carryForest`), `harvest_share` (the step's `forestHarvestShare`).
- `cause`: empty.
- `reason`: `forest stock fell below DepletionThreshold of its carrying density`.
- `importance`: 0.5.
- `recorded`: `isLiterate(settlementID) && 0.5 >= 0.2`, i.e. the settlement
  has an active chronicle chain.
- `evidence`: `derived`.
- `detail`: `settlement`, `forest`, `carry_forest`, `harvest_share` — floats
  formatted with `%.6f`.

### `poor_harvest`

Written when a step's harvest index is below `PoorHarvestThreshold`.

- `after`: `harvest`.
- `reason`: `annual harvest index below PoorHarvestThreshold`.
- `importance`: 0.35.
- `recorded`: `isLiterate(settlementID)`.
- `evidence`: `derived`.
- `detail`: `settlement`, `harvest` (six decimal places).
- Side effect: `Settlement.LastPoorHarvest` is set to this event's ID.

### `famine`

Written when a settlement's available food (stock before the step plus food
production) is below food demand in a step. Its `deaths` are only the deaths
from the food shortfall; deaths from missing water or fuel are recorded in
separate `scarcity` events (see below) and never in the famine's `deaths`.

- `before`: `population` (before the step's deaths), `food` (stock before the
  step, before production and consumption).
- `after`: `population` (after food deaths), `food` (always 0), `deaths`
  (people who died, `min(populationBeforeDeaths, shortfall_food /
  ConsumptionPerCapita)`).
- `cause`: the settlement's `LastPoorHarvest` event ID, which may be from an
  earlier step, or empty when there is none.
- `contributors`: same-step `overhunting` events for the settlement, in journal
  order (omitted when none).
- `reason`: `food stock exhausted`, or
  `food stock exhausted with no recorded poor harvest` when `cause` is empty.
- `importance`: 0.85.
- `recorded`: `isLiterate(settlementID)`.
- `evidence`: `derived`.
- `detail`: `settlement`, `deaths`, `harvest` (all six decimal places for the
  floats; `harvest` is the current step's index).
- Side effects: `Settlement.LastFamine` is this event's ID, and the holder's
  belief about proposition `famine_cause` is set (a first-class `Belief`, see
  [query-contract.md](query-contract.md) section 6) with `as_of_days` equal to
  the step's target time and provenance `[famine ID, cause ID]` (the cause is
  included when non-empty):
  - settlement with an active chronicle chain (`isLiterate`): label
    `poor_harvest` with confidence 0.7 when `cause` is non-empty, else
    `unknown` with confidence 0.3; source `observation`;
  - settlement without an active chronicle chain: one of the myth causes
    (`divine_wrath`, `bad_omens`, `cursed_water`, `ancestral_displeasure`,
    `wandering_spirits`) chosen by
    `newStream(Seed, 4, settlementIndex, stepIndex).IntN(5)` with confidence
    0.4; source `myth`.
  
  In the same step, the `information` mechanism also sends `famine_nearby` tellings from the famine settlement to its transport neighbours (see [information-contract.md](information-contract.md)).

### `scarcity`

Written for a resource `r` in fixed order food, water, fuel when
`satisfaction_r < 1` in a step **and** the previous `Settlement.Scarcity` did
not contain `r` (the transition into scarcity). Consecutive scarce steps do
not repeat the event; a resource that recovers and becomes scarce again emits
a new one. `satisfaction_r = clamp01((stockBefore_r + production_r) /
demand_r)` (1 when `demand_r <= 0`).

- `subjects`: `[settlement ID]`.
- `before`: omitted.
- `after`, in order: `stock` (stock after the step, `stockAfter_r`),
  `production` (`production_r`), `demand` (`demand_r`), `satisfaction`
  (`satisfaction_r`), `deaths` (`deaths_r`: food's famine deaths, or the extra
  water/fuel scarcity deaths).
- `cause`: for food scarcity, the `famine` event ID of the same step when there
  was one; otherwise empty.
- `contributors`: same-step `overhunting` or `deforestation` events for the
  settlement, in journal order (omitted when none).
- `reason`: `available supply below demand`.
- `importance`: 0.5.
- `recorded`: `isLiterate(settlementID) && 0.5 >= 0.2`, i.e. the settlement
  has an active chronicle chain.
- `evidence`: `derived`.
- `detail`: `settlement`, `resource` (`food`, `water`, or `fuel`),
  `stock_before`, `stock_after`, `production`, `demand`, `satisfaction`,
  `deaths` (floats formatted with `%.6f`).
- Side effect: `Settlement.Scarcity` ends the step holding every resource with
  `satisfaction_r < 1`, in fixed order, or nil when none.
  `Settlement.LastScarcity` is set to the ID of the last `scarcity` event
  emitted for the settlement in the step (resource order food, water, fuel).
- The production, demand, capacity, satisfaction, and death formulas are in
  [needs-contract.md](needs-contract.md).

### `migration`

Written by the `migration` mechanism for each active source settlement with
`Population > 0` and `NeedSatisfaction < 1` that moves people to a one-hop
transport neighbour that is not abandoned, has `Population > 0`, has spare
capacity (`Population < Capacity`), and has `NeedSatisfaction` strictly greater
than the source's. The destination is the candidate with the greatest spare
capacity; ties go to the lower settlement index. The exact formula and
selection rules are in [migration-contract.md](migration-contract.md).

- `subjects`: `[source settlement ID, destination settlement ID]`.
- `before`: `from_population` (source before), `to_population` (destination
  before).
- `after`: `from_population` (source after), `to_population` (destination
  after), `migrants` (people moved).
- `cause`: the source's `LastScarcity` event ID, or empty when none.
- `contributors`: same-step `scarcity` events for the source other than
  `cause`, in journal order (omitted when none).
- `reason`: `population left a scarce settlement for one with more room`.
- `importance`: 0.4.
- `recorded`: `isLiterate(src.ID) || isLiterate(dst.ID)`.
- `evidence`: `derived`.
- `detail`: `from`, `to` (settlement IDs); `migrants`,
  `from_need_satisfaction`, `to_need_satisfaction` (floats formatted
  `%.6f`).
- Side effects: source population decreases and destination population
  increases by `migrants`; materialized patches for both are reconciled. No
  resources move.

### `settlement_abandoned`

Written when a settlement's population is below 1 person, either after the step's
deaths and births or at the start of a step if a previous override left it at 0.

- `before`: `population` (the value just below 1, or 0).
- `after`: `population` = 0.
- `cause`: the `famine` event of the same step, or empty.
- `contributors`: same-step `famine` or `scarcity` events for the settlement
  other than `cause`, in journal order (omitted when none).
- `reason`: `population fell below one person`.
- `importance`: 0.9.
- `recorded`: `isLiterate(settlementID)`.
- `evidence`: `derived`.
- `detail`: `settlement`.
- Side effect: `Abandoned = true`, and its materialized patch, if any, is
  deleted.

### `raid`

Written by the `conflict` mechanism (phase 27, stream `streamConflict` = 8)
when a scarce settlement raids a one-hop transport neighbour for food. The
full trigger and formula are in [society-contract.md](society-contract.md).

- `subjects`: `[attacker settlement ID, defender settlement ID]`.
- `before`: `attacker_population`, `defender_population`, `attacker_food`,
  `defender_food` (values before the raid).
- `after`: `attacker_population`, `defender_population`, `attacker_food`,
  `defender_food`, `attacker_deaths`, `defender_deaths`, `loot` (all after the
  raid).
- `cause`: the attacker's `LastScarcity` event ID, or empty when none.
- `contributors`: same-step `scarcity` events for the attacker other than
  `cause`, in journal order (omitted when none).
- `reason`: `a scarce settlement raided a neighbour for food`.
- `importance`: 0.7.
- `recorded`: `isLiterate(attacker.ID) || isLiterate(defender.ID)`.
- `evidence`: `derived`.
- `detail`: `attacker`, `defender` (settlement IDs); `raiders`,
  `attacker_deaths`, `defender_deaths`, `loot`, `attacker_satisfaction`,
  `defender_satisfaction` (floats formatted `%.6f`);
  `attacker_leader`, `defender_leader` (person entity ID from `speakerAt`,
  empty when none).
- Side effects: both settlements' populations and food stocks are updated;
  water and fuel stocks are preserved; materialized patches for both are
  reconciled. `NeedSatisfaction` is not recomputed until the next subsistence
  step.

### `census`

Written at the end of a step when the settlement has population above 0 and
an active chronicle chain (`chronicleAt` succeeds at `e.now`), and
`targetTime - <last census belief's as_of_days> >= CensusYears * 365` days (a
missing population belief counts as day 0).

- `after`: `population` (rounded to the nearest integer).
- `author`: the chronicle institution ID.
- `reason`: `periodic census`.
- `importance`: 0.2.
- `recorded`: true (the census only runs when a chronicle chain exists).
- `evidence`: `observed`.
- `detail`: `settlement`, `institution` (chronicle institution ID), `office`
  (keeper office ID), `holder` (keeper person ID).
- Side effects: the holder's first-class belief about proposition `population`
  is set with numeric value `round(population)`, confidence 0.95, source
  `census`, `as_of_days` = `targetTime`, and provenance `[census event ID]`.
  The event is emitted first so its ID can be recorded as that provenance.
- Note: the census mechanism finds the last census time from that belief's
  `as_of_days`; a settlement with no population belief is treated as last
  censused at day 0. If the keeper's `holds_office` relation is ended,
  `chronicleAt` fails and no further censuses are held for that settlement;
  its population belief stays frozen.

### `patch_materialized`

Written by `Materialize` when it builds a patch.

- `after`: `population` (the rounded total), `households` (the count).
- `reason`: `GM requested fine detail`.
- `importance`: 0.2.
- `recorded`: true.
- `evidence`: `derived`.
- `detail`: `settlement`.
- Side effect: the `Patch` is stored for the settlement.

### `estimate_revised`

Written by `Materialize` when the household worker share is below the coarse
assumption of 0.40 and the proposed capacity reduction is below the current
capacity.

- `before`: `capacity`.
- `after`: `capacity` (the new value).
- `cause`: the `patch_materialized` event ID.
- `reason`: `materialized household composition has fewer workers than the
  coarse estimate assumed`.
- `importance`: 0.4.
- `recorded`: true.
- `evidence`: `derived`.
- `detail`: `settlement`, `worker_share` (six decimals), `assumed` (six
  decimals, `0.400000`).

### `override_applied`

Written by `Override`.

- `before`: `population`.
- `after`: `population`.
- `reason`: `GM override`.
- `importance`: 0.95.
- `recorded`: true.
- `evidence`: `observed`.
- `detail`: `kind` (`population`), `footprint` (`state_only`), `settlement`.

### `branch_created`

Written first on a new branch by `Branch`.

- `subjects`, `before`, `after`: omitted.
- `reason`: `GM forked history from branch <parent>`.
- `importance`: 0.1.
- `recorded`: false.
- `evidence`: `observed`.
- `detail`: `parent` (parent branch name), `branch` (new branch name).

### `entity_added`

Written by `AddEntity`.

- `subjects`: `[entity ID]` (`entity-%04d`).
- `before`/`after`: omitted.
- `reason`: `GM added an entity`.
- `importance`: 0.1.
- `recorded`: false.
- `evidence`: `observed`.
- `detail`: `kind`, `name`.

Settlement entities and their society entities (council, speaker office/person, and for literate settlements chronicle, keeper office/person) are created together with their `settlement_founded` event and do not get separate `entity_added` or `relation_added` events.

### `relation_added`

Written by `AddRelation`.

- `subjects`: `[from entity ID, to entity ID]`.
- `before`/`after`: omitted.
- `reason`: `GM added a relation`.
- `importance`: 0.1.
- `recorded`: false.
- `evidence`: `observed`.
- `detail`: `kind`, `from`, `to`, `strength` (six decimals).

### `relation_ended`

Written by `EndRelation`.

- `subjects`: `[from entity ID, to entity ID]`.
- `before`: `to_days` = 0.
- `after`: `to_days` = the time it ended.
- `reason`: `GM ended a relation`.
- `importance`: 0.1.
- `recorded`: false.
- `evidence`: `observed`.
- `detail`: `relation` (relation ID), `kind`, `from`, `to`.

### `belief_set`

Written by `SetBelief`.

- `subjects`: `[holder entity ID]`.
- `before`: `numeric`, `confidence` of the old belief, omitted when the holder had no belief of that proposition.
- `after`: `numeric`, `confidence` of the new belief.
- `reason`: `GM set a belief`.
- `importance`: 0.1.
- `recorded`: false.
- `evidence`: `observed`.
- `detail`: `holder`, `proposition`, `label`.

### `belief_forgotten`

Written by the `belief-decay` mechanism when a telling-derived belief's confidence decays below the belief floor (`minBeliefConfidence = 0.1`). The full decay rule is in [audit-contract.md](audit-contract.md).

- `subjects`: `[holder entity ID]`.
- `before`: `confidence` of the belief before it was forgotten.
- `after`: `confidence` = 0.
- `reason`: `belief confidence fell below the belief floor without new evidence`.
- `importance`: 0.1.
- `recorded`: false.
- `evidence`: `derived`.
- `detail`: `holder`, `proposition`, `confidence_before`, `confidence_after` (`"0.000000"`), `accounts` (decimal count of accounts).
- Side effect: the belief is removed from the belief store. Each prior decay step is recorded as a `Change` with mechanism `belief-decay` and field `belief.<proposition>.confidence`; the forgetting step's `Change` has `after: 0` and this event's ID in `events`.

### `telling_sent`

Written by the `information` mechanism for each hop of a telling (the first hop of famine news, or a relay). The details are in [information-contract.md](information-contract.md).

- `subjects`: `[from settlement ID, to settlement ID]`.
- `after`: `confidence`, `arrives_days`.
- `cause`: the famine event for a first hop, or the previous `telling_arrived` event for a relay.
- `reason`: `news was sent to a neighbouring settlement`.
- `importance`: 0.2; `recorded`: false; `evidence`: `derived`.
- `detail`: `telling`, `from`, `to`, `channel` (`overland`), `distance_km`, `travel_days`, `hops`, `proposition`, `label`, `numeric` (six decimals).

### `telling_arrived`

Written by the `information` mechanism when a telling is delivered at a step boundary at or after its `arrives_days`.

- `subjects`: `[receiving settlement ID]`.
- `before`: `confidence` of the receiver's old belief, omitted when there was none.
- `after`: `confidence` carried by the telling.
- `cause`: the telling's `sent_event` ID.
- `reason`: `a telling arrived from <from settlement ID>`.
- `importance`: 0.25; `recorded`: `isLiterate(receiver settlement ID)`;
  `evidence`: `derived`.
- `detail`: `telling`, `from`, `to`, `origin_event`, `proposition`, `label`, `confidence` (six decimals), `hops`, `channel`, `sent_days`, `arrives_days`.

Side effect: an account is appended to the receiver's belief for that proposition (creating the belief if there is none), with `Telling = telling ID`, `Origin`, `Event = arrival event ID`, `Label`, `Numeric`, `Confidence`, and `Received = delivery step`. The aggregate `Numeric`, `Uncertainty`, `Label`, and `Confidence` are recomputed. `as_of_days` becomes the delivery step, source becomes `telling`, and the arrival event ID is appended to `Provenance`. Every delivered telling is appended; the telling is relayed when `Hops < TellingMaxHops` and `Confidence * TellingDecay >= 0.1`.

### `record_added`

Written by `AddRecord`.

- `subjects`: `[event ID]` plus `[author entity ID]` when author is non-empty.
- `before`/`after`: omitted.
- `reason`: `GM added a record`.
- `importance`: 0.2; `recorded`: false; `evidence`: `observed`.
- `detail`: `event`, `author` (when non-empty), `medium`, `claim`.

## 3. Order of events

Events are emitted in the order the mechanisms run in a step, which is phase order (see [mechanism-contract.md](mechanism-contract.md)): all `ecology` events for every settlement, then all `subsistence` events for every settlement, then all `belief-decay` events (`belief_forgotten` when a belief falls below the floor), then all `information` events (deliveries first, then new famine news), then all `census` events, then all `migration` events (migrations first, then satellite foundings), then all `conflict` events (raids), then all `settlement-fate` events. Within a mechanism, settlements are visited in founding order (for migration, the settlement count is fixed at the start of the mechanism, so newly founded satellites are not visited again in the same step). Within one settlement's ecology update the order is `overhunting`, then `deforestation`; because the ecology phase runs before subsistence, those events precede that settlement's subsistence events in a step. Within one settlement's subsistence step the order is `poor_harvest` (if any), `famine` (if food shortfall), then `scarcity` events in resource order food, water, fuel for transitions only. In version 0.1.0-alpha the subsistence, census, and fate events were interleaved per settlement; 0.2.0-alpha changed the order but not the state reached for a given seed. Version 0.5.0-alpha added the `information` mechanism. Version 0.10.0-alpha added the `scarcity` event type and multi-resource needs. Version 0.11.0-alpha added the `ecology` mechanism and the `overhunting` and `deforestation` event types. Version 0.12.0-alpha added the `migration` mechanism, the `migration` event type, and satellite `settlement_founded` events. Version 0.13.0-alpha added the `conflict` mechanism (phase 27) and the `raid` event type. Version 0.14.0-alpha added the `belief-decay` mechanism (phase 12), the `belief_forgotten` event type, same-step `contributors` on multi-cause events, and the `Change` audit records (see [audit-contract.md](audit-contract.md)).

## 4. Recording rules

- `Event.Recorded` is set when the event happens, not derived later.
- Literacy is the active chronicle chain at `e.now` (`isLiterate(settlementID)`,
  equivalent to `chronicleAt` succeeding). For events of a settlement (founded,
  overhunting, deforestation, poor harvest, famine, scarcity, census,
  abandoned): `Recorded = isLiterate(settlementID) && importance >= 0.2` (the
  depletion events and scarcity, importance 0.5, are therefore recorded iff a
  chronicle chain is active). Settlements without an active chronicle chain
  record nothing; ending the keeper's `holds_office` relation stops new
  records.
- `migration` is recorded when either the source or the destination has an
  active chronicle chain (`isLiterate(src) || isLiterate(dst)`); `importance`
  is 0.4.
- `raid` is recorded when either the attacker or the defender has an active
  chronicle chain (`isLiterate(attacker) || isLiterate(defender)`); `importance`
  is 0.7.
- GM commands (`patch_materialized`, `estimate_revised`, `override_applied`)
  set `Recorded = true`; `branch_created`, `entity_added`, `relation_added`,
  `relation_ended`, `belief_set`, `belief_forgotten`, and `telling_sent` set
  `Recorded = false`. `telling_arrived` is recorded iff the receiving settlement
  has an active chronicle chain.
- When a recorded event is emitted with an empty `Author` and a subject whose
  chronicle chain is active at `e.now`, `emit` sets `Author` to that chronicle
  institution ID. Automatic record creation uses `Event.Author` when non-empty,
  otherwise `Event.Subjects[0]` when there is a subject, otherwise empty.
- The record view (`View == Record`) is exactly the projection over events whose
  `Recorded` is true.

## 5. Deterministic random streams

Every random draw comes from a PCG generator built by `newStream`:

```
mix64(x):
    x = x + 0x9e3779b97f4a7c15
    x = (x xor (x >> 30)) * 0xbf58476d1ce4e5b9
    x = (x xor (x >> 27)) * 0x94d049bb133111eb
    return x xor (x >> 31)

newStream(seed, stream, entity, step):
    a = mix64(seed xor (stream << 48) xor (entity * 0x9e3779b97f4a7c15) xor mix64(step + 1))
    b = mix64(a xor 0xd1b54a32d192ed03)
    return math/rand/v2.New(rand.NewPCG(a, b))
```

Stream numbers:

| Stream | Number | Entity | Step | Used for |
|---|---|---|---|---|
| founding | 1 | founding index (0-based) | 0 for initial founding; `stepIndex+1` for a satellite | literacy draw (whether the society chain includes a chronicle) |
| harvest | 2 | settlement index (0-based, founding order) | step index (`now / StepDays`) | harvest index via `NormFloat64()` |
| naming | 3 | founding index | 0 | cosmetic settlement name |
| myth | 4 | settlement index | step index | mythic famine cause |
| patch | 5 | settlement index | `uint64(now)` in days | household sizes |
| telling drift | 6 | new telling sequence number | new telling hop count | numeric drift via `NormFloat64()` |
| person | 7 | person entity number (`entity-%04d` suffix) | 0 | cosmetic person name via `IntN` over the name lists |
| conflict | 8 | attacking settlement index (0-based, founding order) | `stepIndex+1` | per-step raid trigger `Float64() < RaidChance` |

`NormFloat64()` and `IntN` are those of Go's `math/rand/v2`. No global random
source and no clock is read.
