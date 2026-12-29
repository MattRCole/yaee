# Mechanism contract

How a mechanism is registered, ordered, and run in a simulation step.

Normative words: **must**, **should**, **may**.

## 1. What a mechanism is

A mechanism is one named system that changes simulation state during every step.
In `simulation/mechanisms.go`:

```go
type MechanismInfo struct {
    Name        string `json:"name"`
    Phase       Phase  `json:"phase"`
    PhaseName   string `json:"phase_name"`
    Stream      uint64 `json:"stream,omitempty"`
    Description string `json:"description,omitempty"`
}

type mechanism interface {
    info() MechanismInfo
    step(e *Engine, stepIndex uint64, target Time)
}
```

The interface is package-internal for now: the built-in mechanisms live in
`mechanisms.go`. `Mechanisms()` is the read-only public introspection: it
returns the registered mechanisms in run order with their phase names filled
in and their descriptions set.

A mechanism **must**:

- be deterministic: draw randomness only from `newStream(Config.Seed,
  info.Stream, entityIndex, stepIndex)` with its declared stream number;
- iterate settlements in founding order and never over a Go map where order
  matters;
- leave a receipt for every state change: a discrete change as an `Event` with
  a cause when one exists, and a continuous or per-settlement state change as
  an `Event` or a `Change` record (see [audit-contract.md](audit-contract.md));
- leave the engine unchanged when it has nothing to do;
- not register itself twice or have an empty name.

## 2. Registration and ordering

`registerMechanism(m mechanism)` adds a mechanism to `mechanismRegistry`. It
panics on a nil mechanism, an empty name, or a duplicate name: those are
programming errors, not conditions a world can cause.

`orderedMechanisms(reg)` returns a copy of a mechanism list sorted stably by
`Phase`, preserving registration order within a phase. It never changes the
input slice. `Engine` stores a snapshot of the ordered mechanisms when it is
created, read from an artifact, or branched, so later registry changes do not
alter an existing engine.

## 3. Phases

Phases are integers; lower phases run first. `Phase.String()` gives the stable
name.

| Constant | Value | String | Purpose |
|---|---|---|---|
| `PhaseEcology` | 5 | `ecology` | regeneration, harvest, and depletion of wild game and forest stocks |
| `PhaseSubsistence` | 10 | `subsistence` | production, consumption, food/water/fuel stocks, famine, scarcity, growth |
| `PhaseBelief` | 12 | `belief` | decay and forgetting of unreinforced telling-derived beliefs |
| `PhaseInformation` | 15 | `information` | delivery, relay, and sending of tellings |
| `PhaseSociety` | 20 | `society` | censuses, records, beliefs, institutions |
| `PhaseMigration` | 25 | `migration` | migration between settlements and satellite founding |
| `PhaseConflict` | 27 | `conflict` | scarcity-driven raids between neighbouring settlements |
| `PhaseSettlement` | 30 | `settlement` | abandonment and other settlement-level outcomes |

A mechanism may use its own phase number; the ordering is always by phase
number and then registration order.

## 4. Built-in mechanisms in 0.14.0-alpha

| Name | Phase | Stream | What it does | Events |
|---|---|---|---|---|
| `ecology` | `PhaseEcology` (5) | none (0) | For each active settlement with positive population: regenerate `Game` and `Forest` toward the cell's `Fauna` and `Flora` densities, harvest them by population pressure, and emit `overhunting`/`deforestation` on each transition below `DepletionThreshold * carry` | `overhunting`, `deforestation` |
| `subsistence` | `PhaseSubsistence` (10) | `streamHarvest` (2) | For each active settlement with positive population: draw the harvest index, emit `poor_harvest` below `PoorHarvestThreshold`; update food (including wild food from `Game`), water, and fuel (from `Forest`) production/consumption/storage; emit `famine` and update the `famine_cause` belief on a food shortfall; apply water/fuel scarcity mortality; emit `scarcity` on each transition into scarcity; set `NeedSatisfaction` to the least resource satisfaction; apply logistic growth scaled by `NeedSatisfaction`, using effective capacity from `Game`/`Forest` (and down by a `famine_nearby` belief); reconcile any materialized patch | `poor_harvest`, `famine`, `scarcity` |
| `belief-decay` | `PhaseBelief` (12) | none (0) | For each belief whose source is a telling and whose confidence is greater than 0: multiply every account's confidence by `1 - BeliefDecayPerStep`, recompute the aggregate, record a `Change` for `belief.<proposition>.confidence`, and forget the belief (emit `belief_forgotten`) when confidence falls below `minBeliefConfidence` (0.1). Local beliefs are not decayed. See [audit-contract.md](audit-contract.md) | `belief_forgotten` |
| `information` | `PhaseInformation` (15) | none (0) | Deliver undelivered tellings whose `Arrives <= target` (emit `telling_arrived`, update the receiver's belief, relay within `TellingMaxHops` with `TellingDecay`), then for each famine event at `target` send `famine_nearby` tellings to the famine settlement's neighbours with confidence 0.8 and hops 1 | `telling_sent`, `telling_arrived` |
| `census` | `PhaseSociety` (20) | none (0) | For each active settlement with positive population and an active chronicle chain (`chronicleAt` succeeds) whose census is due (`target - belief as-of >= CensusYears * Year`): emit a census authored by the chronicle institution, with the keeper office and holder in its detail, and update the `population` belief in the first-class belief store | `census` |
| `migration` | `PhaseMigration` (25) | none (0) | For each scarce active settlement (`NeedSatisfaction < 1`): move `min(floor(population * MigrationRate * (1 - NeedSatisfaction)), floor(spare))` people to the one-hop neighbour with the most spare capacity that is better satisfied, reconciling patches; then for each satisfied settlement existing at the start of the step with `population >= SatellitePressure * effectiveCapacity`, found at most one satellite on the nearest unoccupied suitable cell within `SatelliteRadiusKm`; rebuild the transport graph if any satellite was founded | `migration`, `settlement_founded` |
| `conflict` | `PhaseConflict` (27) | `streamConflict` (8) | For each active scarce settlement (`NeedSatisfaction < 1`) with population above 0: pick the one-hop transport neighbour with the most food if it has strictly more food than the attacker, draw `newStream(Seed, 8, settlementIndex, stepIndex+1).Float64() < RaidChance`, then if `population * RaidShare >= 1` kill `min(pop, raiders * RaidMortality)` on each side and transfer food up to the defender's `RaidShare` and the attacker's storage cap, preserving water and fuel and reconciling patches | `raid` |
| `settlement-fate` | `PhaseSettlement` (30) | none (0) | For each active settlement whose population is below 1: set it to 0, mark it abandoned, delete its patch, and emit an abandonment with the step's famine as cause when there was one | `settlement_abandoned` |

The stream number in a mechanism's info is metadata for readers; the
subsistence mechanism passes `streamHarvest` to `newStream` and the conflict
mechanism passes `streamConflict`. `0` means the mechanism draws no random
numbers (the `ecology` and `migration` mechanisms draw none of their own; a
satellite's literacy draw uses the founding stream). The dynamic stock formulas
and events are in
[ecology-dynamics-contract.md](ecology-dynamics-contract.md). The migration and
satellite rules, config fields, and events are in
[migration-contract.md](migration-contract.md). Institutions, offices, people,
and raids are in [society-contract.md](society-contract.md).

## 5. Step order

`Engine.step()`:

1. `target = now + StepDays`, `stepIndex = now / StepDays`.
2. For each mechanism in the engine's ordered list, call `step(e, stepIndex,
   target)`.
3. Set `now = target`.
4. Append a snapshot.

All mechanisms of a step see the same `target`. Events they emit carry
`time_days = target`.

### Change from 0.1.0-alpha

In 0.1.0-alpha, one hard-coded function per settlement interleaved subsistence,
census, and abandonment settlement by settlement. From 0.2.0-alpha on, phases
run over all settlements: `subsistence` for every settlement, then `census` for
every settlement, then `migration` for every settlement, then `conflict` for
every settlement, then `settlement-fate` for every settlement. Therefore:

- settlement state (population, resources, capacity, chronicle chain,
  beliefs, abandoned) and all snapshots for a given world, config, and seed are
  unchanged;
- event IDs and the order of events in the journal change for a given seed,
  because phases reorder them.

Version 0.4.0-alpha added first-class beliefs and artifact format version 3.
Version 0.5.0-alpha added the `information` mechanism and artifact format
version 4; the information details are in
[information-contract.md](information-contract.md). Version 0.6.0-alpha added
river hydrology to the substrate and artifact format version 5, and version
0.7.0-alpha added lake depth from erosion and artifact format version 6, and
0.8.0-alpha added biomes, flora, fauna, and ecology-driven carrying capacity
and artifact format version 7, without changing the mechanism list.
0.9.0-alpha added first-class records, numeric telling drift, and belief
account aggregation, with artifact format version 8, still without changing the
mechanism names or phases. 0.10.0-alpha added multi-resource needs (food,
water, fuel), scarcity events, and need-dependent growth to the `subsistence`
mechanism, with artifact format version 9, still without changing the
mechanism names or phases (see [needs-contract.md](needs-contract.md)).
0.11.0-alpha added the `ecology` mechanism at `PhaseEcology` (5) before
`subsistence`, dynamic `Game`/`Forest` stocks on settlements, and the
`overhunting`/`deforestation` events, with artifact format version 10 (see
[ecology-dynamics-contract.md](ecology-dynamics-contract.md)).
0.12.0-alpha added the `migration` mechanism at `PhaseMigration` (25) between
`census` (20) and `settlement-fate` (30), the `migration` event type, satellite
founding, and `Settlement.LastScarcity`, with artifact format version 11 (see
[migration-contract.md](migration-contract.md)).
0.13.0-alpha added the society chains (institutions, offices, people),
removed `Settlement.Literate`, added `Event.Author`, and added the `conflict`
mechanism at `PhaseConflict` (27) between `migration` (25) and `settlement-fate`
(30), with the `raid` event type and artifact format version 12 (see
[society-contract.md](society-contract.md)).
0.14.0-alpha added the `belief-decay` mechanism at `PhaseBelief` (12) between
`subsistence` and `information`, the `belief_forgotten` event type, same-step
`contributors` on multi-cause events, and the `Change` audit records, with
artifact format version 13 (see [audit-contract.md](audit-contract.md)). This is
recorded in `PLAN.md` and in the module's change notes.

## 6. Artifact verification

`(*Engine).Write` writes the engine's mechanism list (name, phase, stream) as
the `mechanisms` array of the artifact. `Read` compares it with `Mechanisms()`
of the running build: same length, and for each position the same `name`,
`phase`, and `stream`. A difference returns an error wrapping
`ErrMechanismMismatch`, because a journal produced under a different mechanism
schedule must not be silently continued under another. See
[artifact.md](artifact.md).

## 7. Adding a mechanism

1. Add a concrete type implementing `mechanism` with `info()` and `step()`.
2. Pick a unique name, an existing or new `Phase`, and a new stream number
   if it draws randomness.
3. Register it in `init()` in `mechanisms.go`, in the order it should run
   within its phase.
4. Journal its events (and/or leave `Change` receipts) and document every event
   type in [event-schema.md](event-schema.md) and its audit attribution in
   [audit-contract.md](audit-contract.md).
5. Add tests: output is deterministic, two engines with the same seed agree,
   adding a no-op mechanism changes no output, and the mechanism's own
   invariants and conservation rules hold.
