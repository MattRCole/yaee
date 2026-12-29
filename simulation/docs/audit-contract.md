# Audit, contributors, and belief decay contract

How the simulation records changes to shared state that are not one journal
event per settlement per step, how multi-cause events name their contributors,
and how belief confidence decays when news is not reinforced. The guiding
principles are in [design-principles.md](design-principles.md).

Normative words: **must**, **should**, **may**.

## 1. Two kinds of receipt

The simulation uses the **audit route**: mechanisms may read and write each
other's state, and the record of what happened is kept explicitly.

- **`Event`** is the receipt for a discrete, meaningful change: a famine, a
  raid, a census, a telling, a command. Events are specified in
  [event-schema.md](event-schema.md).
- **`Change`** is the receipt for a mechanism-attributed state transition that
  is not one event per settlement per step: growth, stock accumulation,
  ecological regeneration and harvest, and belief confidence decay.
  `simulation/audit.go` implements it.

A mechanism **must** not change shared state without leaving either an `Event`
or a `Change` that names the mechanism, the subject, what changed, and why.
Commands (`Override`, `Materialize`, `AddEntity`, `AddRelation`,
`EndRelation`, `SetBelief`, `Tell`, `AddRecord`) are covered by their own
events.

## 2. `Change`

```go
type FieldChange struct {
    Name   string  `json:"name"`
    Before float64 `json:"before"`
    After  float64 `json:"after"`
}

type Change struct {
    Time           Time          `json:"time_days"`
    Mechanism      string        `json:"mechanism"`
    Subject        string        `json:"subject"`
    Changes        []FieldChange `json:"changes"`
    BeforeScarcity []ResourceKind `json:"before_scarcity,omitempty"`
    AfterScarcity  []ResourceKind `json:"after_scarcity,omitempty"`
    Events         []EventID     `json:"events,omitempty"`
    Reason         string        `json:"reason,omitempty"`
}
```

| JSON member | Type | Presence | Meaning |
|---|---|---|---|
| `time_days` | integer | always | End of the step in which the change happened, in days |
| `mechanism` | string | always | Registered name of the mechanism that made the change |
| `subject` | string | always | Entity ID whose state changed (a settlement ID, or a belief holder) |
| `changes` | array | always | Changed numeric fields, in fixed order; `[]` when only `scarcity` changed |
| `before_scarcity` | string[] | omitted when `Scarcity` did not change | `Settlement.Scarcity` before the mechanism ran |
| `after_scarcity` | string[] | omitted when `Scarcity` did not change | `Settlement.Scarcity` after the mechanism ran |
| `events` | string[] | omitted when empty | Journal events emitted by this mechanism for this subject in this step, in journal order |
| `reason` | string | always | Why the mechanism changed the state |

For settlement state, the compared fields are, in this fixed order:

| `FieldChange.Name` | Settlement source |
|---|---|
| `population` | `Population` |
| `capacity` | `Capacity` |
| `food` | `Resources` entry `food` |
| `water` | `Resources` entry `water` |
| `fuel` | `Resources` entry `fuel` |
| `game` | `Game` |
| `forest` | `Forest` |
| `need_satisfaction` | `NeedSatisfaction` |

A field is recorded only when its value differs before and after the
mechanism. Belief decay records `belief.<proposition>.confidence` (for
example `belief.famine_nearby.confidence`).

### Capture rules

- At the start of each mechanism's step, the engine captures every existing
  settlement's tracked state. After the mechanism runs, it compares the state
  and writes one `Change` per settlement whose tracked state or `Scarcity`
  changed, in mechanism order and then settlement founding order.
- A settlement founded during the step (a satellite) has no before state; its
  `settlement_founded` event is its receipt and it gets no `Change` in the
  step that founded it. Later mechanisms in the same step still see it and may
  record changes for it.
- `events` are the events that the mechanism emitted during that step whose
  `subjects` contain the settlement ID.
- `reason` is fixed per mechanism:
  - `ecology`: `ecology regeneration and harvest`
  - `subsistence`: `subsistence production, consumption, deaths, and growth`
  - `belief-decay`: `belief confidence decayed without new evidence`
  - a belief forgotten below the floor uses
    `belief confidence fell below the belief floor without new evidence`
  - `information`: `telling delivery and relay`
  - `census`: `periodic census`
  - `migration`: `migration and satellite founding`
  - `conflict`: `scarcity-driven raid`
  - `settlement-fate`: `settlement abandonment`
  - any other mechanism: `state changed by mechanism <name>`

## 3. Reading changes

```go
func (e *Engine) Changes() []Change
func (e *Engine) QueryChanges(q ChangeQuery) []Change
```

```go
type ChangeQuery struct {
    Subject   string `json:"subject,omitempty"`   // entity ID
    Mechanism string `json:"mechanism,omitempty"` // mechanism name
    Field     string `json:"field,omitempty"`     // matches a FieldChange.Name
    From      Time   `json:"from_days,omitempty"` // inclusive
    To        Time   `json:"to_days,omitempty"`   // inclusive; 0 means now
}
```

- `Changes` returns a deep copy of every change in recording order.
- `QueryChanges` filters on every non-empty field. `Field` matches when any
  `FieldChange` of the change has that name. `To` 0 (or negative) means the
  engine's current time. The result is `[]` when nothing matches, never
  `null`.
- Both are pure reads: they do not change the engine, create patches, or emit
  events.
- `Change` records are stored in the artifact after `events` and before
  `settlements` (see [artifact.md](artifact.md)).

## 4. `Event.Contributors`

`Event.Cause` is the primary direct cause of an event.
`Event.Contributors` lists other same-step events that directly enabled it, in
journal order. The helper `attachContributors` in `simulation/audit.go` scans
back through the journal of the current step and appends matching events,
never repeating `ev.Cause` or an event already listed. `Explain` treats both
`Cause` and `Contributors` as causes.

The events that populate `Contributors` today:

| Event | Primarily `Cause` | `Contributors` (same step, same settlement unless noted) |
|---|---|---|
| `famine` | `LastPoorHarvest`, or empty | `overhunting` (game depletion reduces wild food) |
| `scarcity` | `famine` for food, or empty | `overhunting`, `deforestation` |
| `migration` | source's `LastScarcity`, or empty | `scarcity` for the source |
| `raid` | attacker's `LastScarcity`, or empty | `scarcity` for the attacker |
| `settlement_abandoned` | same-step `famine`, or empty | `famine`, `scarcity` |

Other event types have an empty `contributors` array unless a future mechanism
calls `attachContributors` for them. A contributor is always from the same
step as the event; mechanisms do not reach back across time to attach an old
event as a contributor.

## 5. Belief decay and forgetting

Beliefs that came from tellings are news, not permanent state. The
`belief-decay` mechanism gives news a lifetime:

- **Mechanism**: `belief-decay`, phase `PhaseBelief` (12), stream 0. It runs
  after `subsistence` (10) and before `information` (15), so a belief
  delivered by this step's tellings has its full confidence until the next
  step.
- **What decays**: every belief whose `Source` is `"telling"` and whose
  aggregate `Confidence` is greater than 0. Beliefs from founding, census,
  observation, myth, or GM commands are local state and do not decay under this
  mechanism.
- **Formula per step**:
  ```
  factor = 1 - Config.BeliefDecayPerStep
  for each account: account.Confidence = clamp01(account.Confidence * factor)
  recompute Numeric, Uncertainty, Label, Confidence with aggregateBelief
  ```
  Because every account is scaled by the same factor, `Numeric`, `Uncertainty`,
  and `Label` stay the same while `Confidence` is multiplied by the factor
  (until a new account is added). The belief's `AsOf`, `Source`, and
  `Provenance` are unchanged: decay is not new evidence.
- **Receipt**: each decay writes a `Change` with `mechanism: "belief-decay"`,
  `subject` = holder, one field `belief.<proposition>.confidence` with the
  before and after confidence, and the reason above.
- **Forgetting**: when the recomputed `Confidence` is below
  `minBeliefConfidence` (0.1), the belief is removed from the store and a
  `belief_forgotten` event is emitted with before/after `confidence`, reason
  `belief confidence fell below the belief floor without new evidence`,
  importance 0.1, `recorded: false`, and evidence `derived`. Its `Change`
  record has `after` 0 and `events: [belief_forgotten event ID]`.
- **Refresh**: a new telling appends a full-confidence account to whatever accounts remain and recomputes the aggregate; the belief then continues to decay from that new aggregate on later steps.
- **Replacement or contradiction**: a local update (founding, census, a famine's own observation, GM `SetBelief`) resets the belief to one account and sets its source to the local source. Its receipt is the event that caused it (`census`, `famine`, `belief_set`) and the belief's `Provenance`/`Accounts`. Decay and forgetting use the `Change` records and `belief_forgotten` described above.
- **Config**: `BeliefDecayPerStep` (`belief_decay_per_step`), default 0.1,
  must be finite and in `[0, 1]`; 0 disables decay. `simulation run` exposes it
  as `-belief-decay`.

Earlier snapshots keep the beliefs as they were at their time, including decayed
confidences; a query with `AsOf` before the forget step still returns the belief.

## 6. Artifact and validation

`Write` always writes a top-level `changes` array (possibly `[]`), with each
`Change.Changes` as an array (possibly `[]`). `Read` rejects with `ErrCorrupt`
a change that has:

- an empty or unregistered mechanism name;
- an empty subject, or a subject that is not an entity in the artifact;
- a negative time;
- an empty field name, or a non-finite `before` or `after`;
- a `before_scarcity` or `after_scarcity` entry that is not a known resource
  kind, or a resource kind repeated within one list;
- an event ID that is not among the artifact's events.

The checks run with the other artifact validation; see
[artifact.md](artifact.md) section 14.
