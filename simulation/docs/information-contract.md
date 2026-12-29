# Information transport and tellings contract

How news travels between settlements, becomes a belief, and can affect a
decision. This extends the belief store in
[query-contract.md](query-contract.md) and the mechanism rules in
[mechanism-contract.md](mechanism-contract.md).

Normative words: **must**, **should**, **may**.

## 1. The transport graph

Slice 1 has no roads, rivers, sea lanes, or telegraphs. The transport graph is
derived deterministically from the settlements' positions:

- For every settlement, take its `Config.TravelNeighbors` nearest other
  settlements by great-circle distance (ties broken by settlement order).
  `TravelNeighbors` 0 means no edges. Default 3.
- The union of those pairs is the undirected edge set; each edge is stored in
  both directions.
- `DistanceKm` is the great-circle distance. `TravelDays` is
  `max(1, ceil(DistanceKm / Config.TravelSpeedKmPerDay))`. Default speed is
  30 km per day.
- Edges are sorted by `From` then `To`. Every edge uses channel `"overland"`.
- The graph is built in `New` and rebuilt on `Read`; it is copied on `Branch`.
  It is derived state and is not stored in the artifact.
- `TravelEdges() []TravelEdge` returns a copy of all directed edges.

Later channels (rivers, sea, roads, telegraph) will add or replace edges and
travel times without changing the telling model.

## 2. Tellings

A `Telling` is first-class state (`simulation/transport.go`), one hop of a piece
of information between two settlements:

| Field | JSON | Meaning |
|---|---|---|
| `ID` | `id` | `telling-%04d`, unique in the branch |
| `Origin` | `origin_event` (omitted when empty) | The event that started it (for famine news, the famine event) |
| `From`, `To` | `from`, `to` | Sending and receiving settlement IDs |
| `Proposition` | `proposition` | What is asserted; slice 1 sends `famine_nearby` |
| `Label` | `label` (omitted when empty) | `famine` in slice 1 |
| `Numeric` | `numeric` (omitted when 0) | Deaths of the origin famine in slice 1 |
| `Confidence` | `confidence` | Confidence carried by this hop, 0 to 1 |
| `Channel` | `channel` | `overland` |
| `Hops` | `hops` | Graph edges traversed, starting at 1 |
| `Sent`, `Arrives` | `sent_days`, `arrives_days` | When it left `From` and the earliest day it can be delivered at `To` |
| `Delivered` | `delivered` | True once the information mechanism has processed it |
| `SentEvent`, `ArrivedEvent` | `sent_event`, `arrived_event` (omitted when empty) | Journal event IDs for this hop |

Reads:

- `Tellings() []Telling` returns every telling, delivered or in transit, in
  creation order.
- `QueryTellings(TellingQuery{From, To, Proposition, SentBy, ArrivedBy}) []Telling`
  filters. `SentBy` 0 means the engine's current time. `ArrivedBy` 0 means no
  arrival bound; when greater than 0 it keeps only delivered tellings whose
  `Arrives <= ArrivedBy`.

## 3. The information mechanism

The `information` mechanism runs in `PhaseInformation` (15), after
`belief-decay` (12) and `subsistence` (10) and before `census` (20).

Each step, with `target` the end of the step:

1. **Deliver**: for every undelivered telling in creation order whose
   `Arrives <= target`, call the delivery rule below. Delivery happens at the
   first step boundary at or after `Arrives`, so arrival is rounded up to the
   step length.
2. **Send famine news**: if `Config.TellingMaxHops >= 1`, for each `famine`
   event whose `time_days == target`, send one telling to each transport
   neighbour of the famine settlement, with:
   - `Origin` and cause = the famine event
   - `Proposition = "famine_nearby"`, `Label = "famine"`, `Numeric` = the famine's
     `deaths`
   - `Confidence = 0.8`, `Hops = 1`, `Channel = "overland"`
   - `Sent = target`, `Arrives = target + TravelDays`
   - journal a `telling_sent` event.

A settlement never sends a telling to itself directly; it learns of its own
famine through its own beliefs (`famine_cause`, `population`).

### Delivery rule

For a telling `t` that arrives at `target`:

- Mark it delivered and journal `telling_arrived` with cause = `t.SentEvent`,
  importance 0.25, evidence `derived`, and `recorded = isLiterate(receiver.ID)`.
  `Before` holds the old belief's `confidence` when the receiver already had a
  belief for that proposition. `After` holds `t.Confidence`.
- Append an account to the receiver's belief for `t.Proposition` (creating the
  belief if there is none) and recompute the aggregate:
  - account: `Telling = t.ID`, `Origin = t.Origin`, `Event = telling_arrived`,
    `Label = t.Label`, `Numeric = t.Numeric`, `Confidence = t.Confidence`,
    `Received = target`
  - `as_of_days` = `target` (the delivery step, not `t.Arrives`; the step
    granularity is recorded here)
  - source = `"telling"` (`BeliefSourceTelling`)
  - provenance = previous provenance plus the `telling_arrived` event ID
  - The belief's `Uncertainty` and `Confidence` are recomputed from all
    accounts (see query-contract.md).
- Relay if `t.Hops < Config.TellingMaxHops`:
  - `nextConfidence = t.Confidence * Config.TellingDecay` (default 0.85)
  - if `nextConfidence >= 0.1`, send to every transport neighbour of `t.To`
    except `t.From`, with `Hops + 1`, the same `Origin`, proposition, and
    label, `Sent = target`, and a numeric value drifted by
    `max(0, t.Numeric * exp(Config.TellingDrift * z))`, where
    `z = newStream(Config.Seed, 6, newTellingSequence, newHops).NormFloat64()`
    (`streamTellingDrift = 6`). The `telling_sent` event's cause is the
    `telling_arrived` event of `t`.

Confidence therefore decays by `TellingDecay` per relay hop. A telling is
never relayed beyond `TellingMaxHops` hops (default 2). With `TellingDecay`
at 0.85 and 2 hops, a belief arrives at 0.8 on hop 1 and 0.68 on hop 2.

## 4. Belief used in a decision

The subsistence mechanism applies the `famine_nearby` belief when it computes
logistic growth (after scaling by `NeedSatisfaction`, which is the least
satisfaction of food, water, and fuel; see
[needs-contract.md](needs-contract.md)):

```
growth *= 1 - Config.FamineFearGrowthPenalty * clamp01(confidence)
```

when the settlement holds a `famine_nearby` belief with label `"famine"`.
`FamineFearGrowthPenalty` defaults to 0.5 and must be in `[0, 1]`; 0 disables
the effect. This reads the belief, not the truth: a GM can set
`famine_nearby` with `SetBelief` and the growth changes even when no famine
happened anywhere.

## 5. Events

### `telling_sent`

- `subjects`: `[from, to]`.
- `after`: `confidence`, `arrives_days`.
- `cause`: the famine event for a first hop, or the previous
  `telling_arrived` event for a relay.
- `reason`: `news was sent to a neighbouring settlement`.
- `importance`: 0.2; `recorded`: false; `evidence`: `derived`.
- `detail`: `telling`, `from`, `to`, `channel`, `distance_km` (three decimals),
  `travel_days`, `hops`, `proposition`, `label`, `numeric` (six decimals).

### `telling_arrived`

- `subjects`: `[to]`.
- `before`: `confidence` of the old belief, omitted when there was none.
- `after`: `confidence`.
- `cause`: the telling's `sent_event`.
- `reason`: `a telling arrived from <from>`.
- `importance`: 0.25; `recorded`: `isLiterate(receiver.ID)`; `evidence`: `derived`.
- `detail`: `telling`, `from`, `to`, `origin_event`, `proposition`, `label`,
  `confidence` (six decimals), `hops`, `channel`, `sent_days`, `arrives_days`.

## 6. Configuration added

| Field | Default | Range | Meaning |
|---|---|---|---|
| `TravelSpeedKmPerDay` | 30 | > 0 | overland speed, km/day |
| `TravelNeighbors` | 3 | >= 0 | nearest settlements joined per settlement; 0 disables transport |
| `TellingMaxHops` | 2 | >= 0 | maximum hops a telling may travel; 0 sends none |
| `TellingDecay` | 0.85 | (0, 1] | confidence multiplier per relay hop |
| `TellingDrift` | 0.25 | >= 0, finite | relative standard deviation of numeric drift per relay hop; 0 disables |
| `FamineFearGrowthPenalty` | 0.5 | [0, 1] | share of growth removed at full `famine_nearby` confidence |
| `BeliefDecayPerStep` | 0.1 | finite, [0, 1] | share of confidence a telling-derived belief loses per step without new evidence; 0 disables decay |

Beliefs learned from tellings decay in the `belief-decay` mechanism at
`PhaseBelief` (12), before new tellings are delivered, and are forgotten below
confidence 0.1. Each decay is recorded as a `Change` and each forgetting as a
`belief_forgotten` event. The exact formula, receipts, and config validation
are in [audit-contract.md](audit-contract.md).

## 7. GM tellings

`Tell(from, proposition, label string, numeric, confidence float64)
([]Telling, error)` creates a first-hop telling from a settlement to each of
its transport neighbours for any proposition, journaling `telling_sent` for
each. It returns an empty non-nil slice when the settlement has no neighbours.
It validates `from` as an existing settlement (`ErrNotFound`), a non-empty
proposition, a finite numeric, and confidence in `[0, 1]` (`ErrInvalidTelling`).
Its tellings have an empty `Origin` (no source event) and propagate, drift, and
update beliefs through the same rules as famine news.

## 8. What is not built yet

- Channels other than overland; terrain, rivers, roads, sea, or technology do
  not change travel times yet.
- Label drift: labels are carried verbatim; only numeric values drift.
- Tellings between non-settlement entities (peoples, guilds, polities).
- Trade or any other flow of goods on the transport graph. Migration reads
  the one-hop neighbour set to choose a destination but carries no resources
  (see [migration-contract.md](migration-contract.md)).
- Per-origin deduplication: every delivered telling is appended as an account;
  relay is bounded by `TellingMaxHops` and the 0.1 confidence floor.
