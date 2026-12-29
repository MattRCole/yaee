# Query contract

The read-only surface of `simulation.Engine`: what facts exist, in which views,
with what evidence, and what a gap means.

Normative words: **must**, **should**, **may**.

## 1. Views

| View constant | String | Question | Source in slice 1 |
|---|---|---|---|
| `ViewTruth` | `truth` | What happened in the simulation? | snapshots and the journal |
| `ViewRecord` | `record` | What was written down? | journal events with `Recorded == true` |
| `ViewBelief` | `belief` | What do the inhabitants hold to be true? | the first-class belief store, as snapshotted at `AsOf` |

A query **must** declare its view; there is no default view in the library
(the command's default is `truth`). The three views are not interchangeable:

- A record or belief is never promoted to truth because it was written or
  repeated.
- A missing record is reported as a gap, not as zero and not as truth.
- Beliefs are labelled with `evidence: "uncertain"` in query results.

## 2. `Query(FactQuery) (FactResult, error)`

### Request

```go
type FactQuery struct {
    Subject  string // settlement id; empty means every settlement in the snapshot
    Property string // "population" or "famine_cause"
    View     View   // "truth", "record", or "belief"
    AsOf     Time   // latest state at or before this day; 0 or less means current time
}
```

JSON names: `subject` (omitted when empty), `property`, `view`, `as_of_days`
(omitted when zero).

- An unknown `View` or `Property` returns an error wrapping `ErrInvalidQuery`.
- `AsOf` selects the latest `Snapshot` whose `Time <= AsOf`. If `AsOf <= 0`,
  the engine's current time is used. Snapshots exist at time 0 and after every
  step, so a query for any time from 1 onward finds the last step at or before
  it. (Because 0 means "now", the time-0 snapshot cannot be selected by `AsOf`
  after the clock has advanced.)
- An unknown settlement is **not** an error: it produces one `Fact` with a `Gap`
  and adds the gap to `FactResult.Gaps`.

### Response

```go
type FactResult struct {
    Query FactQuery // the request as given, echoed
    Facts []Fact    // one per requested subject, in settlement order
    Gaps  []string  // every non-empty Gap from Facts, in the same order
}
```

JSON names: `query`, `facts`, `gaps`. Both slices are `[]` when empty, never
`null`.

`Fact`:

| Go field | JSON | Meaning |
|---|---|---|
| `Subject` | `subject` | Settlement ID |
| `Property` | `property` | The requested property |
| `View` | `view` | The requested view |
| `Value` | `value` (omitted when 0) | Numeric answer |
| `Label` | `label` (omitted when empty) | Categorical answer |
| `Confidence` | `confidence` | 0 to 1 |
| `AsOf` | `as_of_days` | Time the answer refers to (may be earlier than the snapshot, e.g. last census) |
| `Evidence` | `evidence` | Evidence label |
| `Provenance` | `provenance` (omitted when empty) | Event IDs the answer derives from |
| `Explanation` | `explanation` (omitted when empty) | Short description |
| `Gap` | `gap` (omitted when empty) | Why the view has no answer |
| `Uncertainty` | `uncertainty` (omitted when 0) | Error bar for belief views |
| `Reports` | `reports` (omitted when 0) | Number of accounts behind a belief |

When `Gap` is non-empty, `Value` is 0 and the answer is absent, not a zero
quantity.

### Properties and exact behaviour

#### `population`

**Truth**: the settlement's `Population` in the snapshot.

- `Value`: population (float64, persons)
- `Confidence`: 1
- `AsOf`: snapshot time
- `Evidence`: `observed`
- `Explanation`: `simulation state at day <snapshot time>`
- `Provenance`: empty

**Record**: the last `census` event for the subject with `Recorded == true` and
`Time <= snapshot time`.

- Found: `Value` = the event's `after.population` (rounded), `Confidence` = 0.95,
  `AsOf` = the event time, `Evidence` = `observed`, `Provenance` = `[censusID]`,
  `Explanation` = `last recorded census at day <time>`.
- Not found: `Gap` = `no recorded census for <subject> at or before day
  <snapshot time>`, `Evidence` = `uncertain`, `AsOf` = snapshot time.

**Belief**: the snapshot's belief of the settlement about proposition
`population`.

- If no belief exists or its numeric value is `<= 0`: `Gap` = `no population
  belief for <subject> at or before day <snapshot time>`, `Evidence` =
  `uncertain`.
- Otherwise: `Value` = the belief's `numeric`, `Confidence` = its `confidence`,
  `AsOf` = its `as_of_days`, `Evidence` = `uncertain`, `Provenance` = its
  `provenance`,
  `Explanation` = `the settlement's own last figure, held since day <as_of_days>`.
- A settlement without an active chronicle chain never updates this; it keeps
  its founding figure with confidence 0.9 and `AsOf` 0 (or its last census
  figure if its chronicle later ended). A settlement with an active chronicle
  chain updates it at every census to the rounded population (confidence 0.95)
  with the census event as provenance.

#### `famine_cause`

**Truth**: the last `famine` event for the subject with `Time <= snapshot time`
(in journal order), regardless of `Recorded`.

- No famine: `Label` = `none`, `Confidence` = 1, `Evidence` = `derived`,
  `Explanation` = `no famine in truth at or before day <snapshot time>`,
  `AsOf` = snapshot time.
- Famine found: the label is `poor_harvest` when the famine's `Cause` is a
  `poor_harvest` event; otherwise the cause event's type, or `unknown` when
  there is no cause. `Confidence` is 1 when a cause event was resolved, else
  0.5. `Provenance` is `[famineID]` plus `[causeID]` when present.
  `Evidence` = `derived`. `Explanation` = `last famine at day <time>
  (<famineID>)`. `AsOf` = snapshot time.

**Record**: the last `famine` event for the subject with `Recorded == true` and
`Time <= snapshot time`.

- No recorded famine: `Gap` = `no recorded famine for <subject> at or before day
  <snapshot time>`, `Evidence` = `uncertain`.
- Found: `Label` as for truth. `Confidence` = 0.7 when a cause event resolved,
  else 0.3. `Provenance` = `[famineID]` plus `[causeID]` when present.
  `Evidence` = `derived`. `AsOf` = the famine event's time.

**Belief**: the snapshot's belief of the settlement about proposition
`famine_cause`.

- Missing or empty label: `Gap` = `no famine belief for <subject> at or before
  day <snapshot time>`, `Evidence` = `uncertain`.
- Otherwise: `Label` = the belief's `label`, `Confidence` = its `confidence`,
  `AsOf` = its `as_of_days`, `Evidence` = `uncertain`,
  `Explanation` = `what the settlement believes caused its last famine; it may be
  wrong`. `Provenance` is not copied onto the fact for this property; the belief
  itself carries `[famine event, poor_harvest event]` when it exists.

Belief values in slice 1 are `poor_harvest` or `unknown` for settlements with an
active chronicle chain, and one of `divine_wrath`, `bad_omens`, `cursed_water`,
`ancestral_displeasure`, or `wandering_spirits` for settlements without one.

### Settlement state in snapshots

Each `Settlement` carried by a snapshot (and returned by `Settlements()` and
`Settlement(id)`) includes its resource state:

- `Resources` (`resources`): always three `ResourceStock` entries in fixed
  order `food`, `water`, `fuel`, each with `Kind` and `Stock` in person-years;
- `NeedSatisfaction` (`need_satisfaction`): least resource satisfaction of the
  last step, 0 to 1 (1 at founding);
- `Scarcity` (`scarcity`, omitted when empty): the resources whose available
  supply was below demand in the last step, in fixed order.

No `FactQuery` property reads these yet. Their formulas, the `scarcity` event,
and validation rules are in [needs-contract.md](needs-contract.md).

## 3. `QueryEvents(EventQuery) []Event`

```go
type EventQuery struct {
    Subject        string    // event has this subject; empty matches any
    Type           EventType // event type; empty matches any
    MinImportance float64   // least importance
    RecordedOnly   bool      // only events with Recorded true
    From           Time      // inclusive; 0 matches from the start
    To             Time      // inclusive; 0 or less means the current time
}
```

Returns deep copies of matching events in journal order. The result is `[]`
(never `null`) when nothing matches. It changes nothing.

## 4. `Explain(EventID) (CausalChain, error)`

```go
type CausalChain struct {
    Event        Event
    Causes       []Event // the event's cause chain, root first
    Consequences []Event // everything that descends from the event, journal order
}
```

- Unknown ID: an error wrapping `ErrEventNotFound`.
- `Causes` follows `Cause` from the event to its root, then is reversed so the
  root cause is first. Cycles are guarded against by a visited set.
- `Consequences` scans the journal in sequence order and includes every event
  whose `Cause` or a `Contributors` entry is the event or an already-included
  consequence. Each included event is cloned.
- Both slices are `[]` when empty.

## 4a. `Changes` and `QueryChanges`

Continuous state changes and other mechanism-attributed changes that are not
one event per settlement per step are recorded as `Change` objects. The full
rules are in [audit-contract.md](audit-contract.md).

```go
type FieldChange struct {
    Name   string  `json:"name"`
    Before float64 `json:"before"`
    After  float64 `json:"after"`
}

type Change struct {
    Time           Time           `json:"time_days"`
    Mechanism      string         `json:"mechanism"`
    Subject        string         `json:"subject"`
    Changes        []FieldChange  `json:"changes"`
    BeforeScarcity []ResourceKind `json:"before_scarcity,omitempty"`
    AfterScarcity  []ResourceKind `json:"after_scarcity,omitempty"`
    Events         []EventID      `json:"events,omitempty"`
    Reason         string         `json:"reason,omitempty"`
}

type ChangeQuery struct {
    Subject   string `json:"subject,omitempty"`
    Mechanism string `json:"mechanism,omitempty"`
    Field     string `json:"field,omitempty"`
    From      Time   `json:"from_days,omitempty"`
    To        Time   `json:"to_days,omitempty"`
}
```

- `Changes() []Change` returns a deep copy of every change in recording order.
- `QueryChanges(q ChangeQuery) []Change` filters on every non-empty field:
  `Subject` matches the entity whose state changed, `Mechanism` the registered
  mechanism name, `Field` a `FieldChange.Name` (such as `population`, `food`,
  `game`, or `belief.famine_nearby.confidence`), and `From`/`To` the inclusive
  time bounds (`To` 0 means now). It returns `[]` when nothing matches.
- Both are pure reads and change nothing.
- Tracked settlement fields are `population`, `capacity`, `food`, `water`,
  `fuel`, `game`, `forest`, and `need_satisfaction`; `Scarcity` changes are
  carried by `BeforeScarcity`/`AfterScarcity`. `Events` lists the journal events
  emitted by that mechanism for that subject in that step.

## 5. Entities and relations

The full contract is [entity-contract.md](entity-contract.md). In short:

- Reads: `Entities()`, `Entity(id)`, `Relations()`, `RelationsFrom(id)`,
  `RelationsTo(id)`, `QueryRelations(RelationQuery)`, and
  `AuthoritiesAt(placeID, asOf)`. All return deep copies in creation order
  and never change the engine.
- `Relations()`, `RelationsFrom`, and `RelationsTo` return the full history,
  including ended relations. `QueryRelations` returns only relations active at
  its `AsOf` time (0 means now); `AuthoritiesAt` returns active `controls` and
  `claims` relations on a place, which is how overlapping and nested authority
  is queried.
- A relation holds on the half-open interval `[from_days, to_days)`; `to_days`
  0 means it still holds. `Relation.ActiveAt(t)` is the exact test.
- Commands: `AddEntity` journals `entity_added`, `AddRelation` journals
  `relation_added`, and `EndRelation` sets the end time and journals
  `relation_ended` (all importance 0.1, `recorded: false`, evidence
  `observed`). A people or polity may have no `controls` relations at all, and
  a place may have several `controls` relations at once.

Society entities use the standard kinds `institution`, `office`, and `person`,
with the relation kinds `holds_office` (person -> office), `office_of` (office
-> institution), and `located_at` (institution -> settlement or place). Every
settlement gets a council/speaker chain at founding; a literate settlement also
gets a chronicle/keeper chain. The internal `speakerAt` and `chronicleAt`
helpers resolve these chains through active relations at the engine's current
time, and `isLiterate` is true when `chronicleAt` succeeds. Ending a relation
with `EndRelation` breaks the chain. See
[entity-contract.md](entity-contract.md) and
[society-contract.md](society-contract.md).

Slice 1's fact queries (`population`, `famine_cause`) do not read the entity
and relation store yet; later mechanisms will.

## 6. Beliefs

Beliefs are first-class state in `simulation/belief.go`, not fields on a settlement.

```go
type BeliefAccount struct {
    Telling    string  `json:"telling,omitempty"`     // telling ID, when from a telling
    Origin     EventID `json:"origin_event,omitempty"` // origin event of the telling
    Event      EventID `json:"event,omitempty"`       // recording event
    Label      string  `json:"label,omitempty"`
    Numeric    float64 `json:"numeric,omitempty"`
    Confidence float64 `json:"confidence"`            // 0 to 1
    Received   Time    `json:"received_days"`
}

type Belief struct {
    ID           string          `json:"id"`            // "belief-%04d"
    Holder       string          `json:"holder"`        // entity ID
    Proposition  string          `json:"proposition"`   // open string
    Numeric      float64         `json:"numeric,omitempty"` // confidence-weighted mean of accounts
    Label        string          `json:"label,omitempty"`   // winning label by confidence weight
    Confidence   float64         `json:"confidence"`    // meanConfidence * labelAgreement
    Uncertainty  float64         `json:"uncertainty,omitempty"` // confidence-weighted population std dev
    Source       string          `json:"source"`        // "founding", "census", "observation", "myth", "gm", "telling"
    AsOf         Time            `json:"as_of_days"`
    Provenance   []EventID       `json:"provenance,omitempty"`
    Accounts     []BeliefAccount `json:"accounts"`      // one per report; never empty
}
```

- One holder has at most one belief per proposition. Updating it keeps its `id`.
- A belief is an aggregate of reports. Local updates (founding, census, own famine
  observation, `SetBelief`) reset it to a single account; a telling arrival
  appends an account. Aggregate formulas over `n` accounts:
  - `totalW = sum(confidence)`; if `totalW <= 0`: `Numeric = 0`,
    `Uncertainty = 0`, `Confidence = 0`, `Label` = first account's label.
  - otherwise `Numeric = sum(w*x)/totalW`; `Uncertainty = sqrt(sum(w*(x-Numeric)^2)/totalW)`;
    `meanConfidence = totalW / n`; label weights sum confidence per label, the
    winning label has the greatest weight (ties by first appearance; all empty
    labels give `""` and agreement 1); `agreement = winningWeight / totalW`
    (or 1 when all labels empty); `Confidence = meanConfidence * agreement`.
- In `FactQuery` with `ViewBelief`, both `population` and `famine_cause` set
  `Uncertainty = belief.Uncertainty` and `Reports = len(belief.Accounts)`.
- Built-in constants: `PropositionPopulation = "population"`,
  `PropositionFamineCause = "famine_cause"`, `PropositionFamineNearby =
  "famine_nearby"`; sources `BeliefSourceFounding`, `BeliefSourceCensus`,
  `BeliefSourceObservation`, `BeliefSourceMyth`, `BeliefSourceGM`,
  `BeliefSourceTelling`.
- `Beliefs() []Belief` returns all current beliefs in creation order.
- `Belief(holder, proposition string) (Belief, bool)` returns one current belief.
- `QueryBeliefs(BeliefQuery{Holder, Proposition, AsOf}) []Belief` reads the
  beliefs from the latest snapshot at or before `AsOf` (0 means now). It returns
  `[]` when nothing matches.
- `SetBelief(holder, proposition, label string, numeric, confidence float64)
  (Belief, error)` is the GM command. It validates a non-empty proposition, a
  finite numeric value, confidence in `[0,1]`, and an existing holder entity;
  it sets `source: "gm"`, `as_of_days` to now, journals `belief_set` with
  before/after `numeric` and `confidence`, updates the current snapshot, and
  returns the belief.
- Every snapshot holds the beliefs in force at its time, so as-of belief queries
  use the same snapshot mechanism as other views.
- Beliefs whose source is `telling` decay each step by `BeliefDecayPerStep`
  (default 0.1) in the `belief-decay` mechanism, which runs before
  `information`; each decay writes a `Change` with mechanism `belief-decay` and
  field `belief.<proposition>.confidence`. When confidence falls below 0.1 the
  belief is removed and a `belief_forgotten` event is journaled. Local beliefs
  (founding, census, observation, myth, GM) do not decay. See
  [audit-contract.md](audit-contract.md).

## 7. Tellings and transport

The full contract is [information-contract.md](information-contract.md).

- `TravelEdges() []TravelEdge` returns the directed overland graph in
  deterministic order (`From`, then `To`), each edge with `DistanceKm` and
  `TravelDays = max(1, ceil(distance / TravelSpeedKmPerDay))`.
- `Tellings() []Telling` returns every telling, delivered or in transit, in
  creation order.
- `QueryTellings(TellingQuery{From, To, Proposition, SentBy, ArrivedBy})
  []Telling` filters. `SentBy` 0 means current time; `ArrivedBy` greater than 0
  keeps only delivered tellings with `Arrives <= ArrivedBy`.
- A `famine` event causes the `information` mechanism to send `famine_nearby`
  tellings to the famine settlement's transport neighbours. A telling is
  delivered only at a step boundary at or after `Arrives`, appending an account
  to the receiver's belief with source `telling`. Relay multiplies confidence by
  `TellingDecay` and stops at `TellingMaxHops`; numeric values drift on relay
  hops (`TellingDrift`). Labels are carried verbatim.
- `Tell(from, proposition, label, numeric, confidence)` is a GM command that sends
  a first-hop telling for any proposition from a settlement to each of its
  transport neighbours.
- The `famine_nearby` belief (label `famine`) scales the settlement's growth by
  `1 - FamineFearGrowthPenalty * confidence`. This reads the belief, not the
  truth, so a GM-set belief changes the decision with no famine present.

## 8. Purity

`Query`, `QueryEvents`, `QueryBeliefs`, `QueryTellings`, `QueryRelations`,
`QueryChanges`, `Changes`, `TravelEdges`, `Tellings`, `Records`, `QueryRecords`,
`Explain`, and the entity and relation read methods do not modify the engine, do
not create patches, and do not emit events. Only commands change state:
`Advance`, `Override`,
`Materialize`, `Branch`, `AddEntity`, `AddRelation`, `EndRelation`,
`SetBelief`, `Tell`, and `AddRecord`. Every command's change is journaled
(see [event-schema.md](event-schema.md)).

## 8a. Records

`Record` is first-class state in `simulation/records.go`:

```go
type Record struct {
    ID        string    `json:"id"`           // "record-%04d"
    EventID   EventID   `json:"event_id"`
    EventType EventType `json:"event_type"`
    Author    string    `json:"author,omitempty"` // entity ID
    Medium    string    `json:"medium"`           // "chronicle" or GM-given
    Claim     string    `json:"claim,omitempty"`  // may differ from truth
    Numeric   float64   `json:"numeric,omitempty"`
    Label     string    `json:"label,omitempty"`
    AsOf      Time      `json:"as_of_days"`
}
```

- Automatic records: every `emit` of an event with `Recorded == true` appends a
  `Record` with `Medium = "chronicle"`, `Author = Event.Author` when non-empty,
  otherwise `Subjects[0]` when there is a subject, otherwise empty, and empty
  claim/numeric/label. For a recorded event at a settlement with an active
  chronicle chain, `Event.Author` is that settlement's chronicle institution ID,
  so the record's author is the chronicle institution, not the settlement.
- `Records() []Record` returns all records in creation order.
- `QueryRecords(RecordQuery{EventID, EventType, Author, Medium, AsOf}) []Record`
  filters by all non-empty fields and `AsOf <= asOf` (0 means now).
- `AddRecord(Record) (Record, error)` is a GM command: it validates that the
  event exists, the author is empty or an entity, and the medium is non-empty;
  assigns the next ID, copies the event type, sets `AsOf = now`, keeps
  claim/numeric/label, appends the record, and journals `record_added`
  (`Recorded = false`).

## 9. Limits

- Only the two fact properties above exist; there is no generic fact schema yet.
- `AsOf` selects whole snapshots; there is no event-level replay to an
  arbitrary instant between steps.
- No query returns the cost of materializing more detail; `Materialize` is
  explicit and separate.
- Region and map queries for `planet-viewer` are not defined yet.
- Tellings travel only over the overland graph. Numeric drifts on relay hops
  (`TellingDrift`); labels are carried verbatim. `Tell` can send a telling for
  any proposition.
