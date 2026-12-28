# Level and refinement contract

How coarse and fine levels of the simulation stay consistent. This extends
sections 3 and 4 of [docs/vision.md](../../docs/vision.md).

Normative words: **must**, **should**, **may**.

## 1. Levels

A level is a description of the world at a spatial and temporal resolution.
In slice 1 there are three:

| Level | State | Time step | Where |
|---|---|---|---|
| Substrate | static `Cell`s read from the yaee world | none | `Substrate` |
| Settlement (coarse) | one `Settlement` per habitable cell | `Config.StepDays` (default 365 days) | `Engine.settlements` |
| Household (fine) | `Household`s in a `Patch` for a materialized settlement | follows the coarse level | `Engine.patches` |

Behaviours when an event is coarse and the same event when it is fine must not
contradict each other. In this architecture that means:

- The **coarse level is a record of aggregates and decisions**, not a
  prediction of fine state.
- Fine levels are **materialized forward** from a coarse checkpoint. They must
  not re-derive or rewrite the past.
- Coarse quantities reach the fine level as **postulates**; fine results flow
  back as **aggregates and deltas**.
- The fine level may **revise** a coarse estimate only inside its uncertainty
  and inside the surprise budget, and every revision must be journaled with a
  cause.

## 2. Postulates

Three kinds of coarse quantity, from vision section 4:

| Kind | Meaning | In slice 1 |
|---|---|---|
| **Record** | A commitment. Events that happened, named places and people, decisions. | Every `Event` in the journal, especially `settlement_founded`, `famine`, `settlement_abandoned`, `override_applied`. |
| **Estimate** | Revisable. A value with an uncertainty range. | Settlement `Population`, `Resources`, `NeedSatisfaction`, `Scarcity`, `Capacity`, and the household split's worker share. |
| **Event** | An explicit revision outside the range, with a cause. | `estimate_revised` when a materialized household composition contradicts the coarse capacity estimate. |

A fine level **must** read postulates as constraints:

- A `Record` must be satisfied.
- An `Estimate` may be narrowed but must stay within its range unless an `Event`
  with a cause revises it.
- A revision outside the range must be explicit and must name its cause.

Slice 1's ranges are deliberately simple:

- Population is a float in `[0, Capacity]`; the household patch must have
  `Patch.Population() == round(Settlement.Population)` after every step,
  materialization, and override.
- Capacity revision per materialization is bounded below by
  `Capacity * (1 - Config.SurpriseBudget)`.

## 3. State kinds

Following the simulation research note on snapshots:

| Kind | Examples | Persisted in the artifact? |
|---|---|---|
| **Persistent** | `Config`, `Substrate`, branch, time, sequence, `Event`s, `Settlement`s, `Snapshot`s, `Patch`es | yes |
| **Derived** | query results, maps built per query, causal chains | never; recomputed |
| **Transient** | command-line flags, buffers | no |

`Substrate` is derived from the yaee world but is embedded in the artifact so
an artifact is self-contained; `Substrate.Hash` identifies it.

## 4. Materialization in slice 1

Normative function:

```go
func (e *Engine) Materialize(settlementID string) (*Patch, error)
```

Requirements:

- **Idempotent**: if the settlement already has a patch, return a copy of it
  and journal nothing.
- **Deterministic**: the household split is drawn from a stream keyed by
  `(Config.Seed, streamPatch=5, settlement index, uint64(e.Now()))`. Two engines
  with equal state produce equal patches.
- **Conserving**: the sum of household members equals
  `round(Settlement.Population)`. Households are built with sizes 2 to 6 (the
  last is truncated to the remainder); each household has `Workers =
  clamp(floor(0.40 * Members), 1, Members)`.
- **Journaled**: creates a `patch_materialized` event with `After` fields
  `population` (the rounded total) and `households`.
- **Checked against the coarse assumption**: if
  `workers / population < 0.40`, the coarse capacity is proposed to become
  `Capacity * (workerShare / 0.40)`, floored at
  `Capacity * (1 - SurpriseBudget)`. If that is below the current capacity, the
  capacity is set to it and an `estimate_revised` event is emitted with cause =
  the `patch_materialized` event and before/after `capacity` fields. With
  `Config.SurpriseBudget == 0`, no revision occurs.
- **Persistent**: `Patch`es are stored in the engine and in the artifact. On
  every subsequent `Advance` step, and on `Override`, the patch is reconciled so
  its member total matches `round(Settlement.Population)`; zero-member
  households are dropped and worker counts are recomputed. If a settlement is
  abandoned its patch is deleted.
- **Errors**: an unknown settlement returns an error wrapping `ErrNotFound`; an
  abandoned settlement or one whose rounded population is 0 returns an error.

The fine level in slice 1 does not yet drive new coarse dynamics: it is a
denoised decomposition whose conservation and revision path are exercised by
tests. Later levels (agents, scenes, local economies) replace the household
split with forward continuation that may produce deltas; the aggregate flow
rules above stay the same.

## 5. Error budgets

Every level must state what it may get wrong. Slice 1:

| Source | What it may get wrong | Bound / mechanism |
|---|---|---|
| Substrate suitability | Habitability heuristic, temperature/precipitation fallbacks when attributes are absent | Values in `[0,1]`; documented formulas in `substrate.go`; hash records the result |
| Settlement capacity | Assumes 40% workers; may be too high for dependent-heavy populations | Downward revision only on materialization, at most `SurpriseBudget` per revision, journaled as `estimate_revised` |
| Beliefs | May be stale, mythic, or wrong | Always labelled `uncertain`; population belief kept at last census; famine belief is mythic for settlements without an active chronicle chain |
| Records | May be missing | Only settlements with an active chronicle chain record, and only events with importance at least 0.2; missing records return gaps |
| Harvest | Stochastic approximation of annual conditions | One seeded draw per settlement and step; no spatial correlation yet |
| Beliefs driving decisions | A `famine_nearby` belief can reduce growth even when the report is exaggerated or mythic | Growth multiplier `1 - FamineFearGrowthPenalty * confidence`, capped by a config value in `[0, 1]`; arrival is journaled as telling events |

## 6. Contract for adding a finer level

When adding a new level, it must:

1. name the coarse postulates it reads (record, estimate, event) and the
   aggregates it emits;
2. declare its error budget and how a revision is bounded;
3. journal materialization and every revision as events with a cause;
4. conserve aggregates at the boundary: an aggregate pushed down minus the
   aggregate pushed up equals the journaled delta;
5. be deterministic from the checkpoint, branch, and seed;
6. keep queries read-only; materialization and updates are commands.

## 7. What is not done yet

- Multiple materialization levels and event-driven refinement (vision section
  3) are not in slice 1.
- Un-materialization and delta propagation when a fine patch is discarded.
- Population-level uncertainty ranges beyond the capacity surprise budget.
- Event-refinement budgets for important events.
- The repair ladder and classification of override footprints beyond
  `state_only`.
