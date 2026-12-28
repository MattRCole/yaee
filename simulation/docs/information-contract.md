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
`subsistence` and before `census`.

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
  importance 0.25, evidence `derived`, and `recorded = receiver.Literate`.
  `Before` holds the old belief's `confidence` when the receiver already had a
  belief for that proposition. `After` holds `t.Confidence`.
- If the receiver already holds a belief for `t.Proposition` with confidence
  at least `t.Confidence`, do not overwrite it and do not relay.
- Otherwise set the receiver's belief:
  - holder = `t.To`, proposition = `t.Proposition`
  - label = `t.Label`, numeric = `t.Numeric`, confidence = `t.Confidence`
  - source = `"telling"` (`BeliefSourceTelling`)
  - `as_of_days` = `target` (the delivery step, not `t.Arrives`; the step
    granularity is recorded here)
  - provenance = `[telling_arrived event ID]`
- Relay if `t.Hops < Config.TellingMaxHops`:
  - `nextConfidence = t.Confidence * Config.TellingDecay` (default 0.85)
  - if `nextConfidence >= 0.1`, send to every transport neighbour of `t.To`
    except `t.From`, with `Hops + 1`, the same `Origin`, label, and numeric,
    and `Sent = target`. The `telling_sent` event's cause is the
    `telling_arrived` event of `t`.

Confidence therefore decays by `TellingDecay` per relay hop. A telling is
never relayed beyond `TellingMaxHops` hops (default 2). With `TellingDecay`
at 0.85 and 2 hops, a belief arrives at 0.8 on hop 1 and 0.68 on hop 2.

## 4. Belief used in a decision

The subsistence mechanism applies the `famine_nearby` belief when it computes
logistic growth:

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
  `travel_days`, `hops`, `proposition`, `label`.

### `telling_arrived`

- `subjects`: `[to]`.
- `before`: `confidence` of the old belief, omitted when there was none.
- `after`: `confidence`.
- `cause`: the telling's `sent_event`.
- `reason`: `a telling arrived from <from>`.
- `importance`: 0.25; `recorded`: `receiver.Literate`; `evidence`: `derived`.
- `detail`: `telling`, `from`, `to`, `origin_event`, `proposition`, `label`,
  `confidence` (six decimals), `hops`, `channel`, `sent_days`, `arrives_days`.

## 6. Configuration added

| Field | Default | Range | Meaning |
|---|---|---|---|
| `TravelSpeedKmPerDay` | 30 | > 0 | overland speed, km/day |
| `TravelNeighbors` | 3 | >= 0 | nearest settlements joined per settlement; 0 disables transport |
| `TellingMaxHops` | 2 | >= 0 | maximum hops a telling may travel; 0 sends none |
| `TellingDecay` | 0.85 | (0, 1] | confidence multiplier per relay hop |
| `FamineFearGrowthPenalty` | 0.5 | [0, 1] | share of growth removed at full `famine_nearby` confidence |

## 7. What is not built yet

- Channels other than overland; terrain, rivers, roads, sea, or technology do
  not change travel times yet.
- Content drift: a telling's label and numeric value are copied verbatim; only
  confidence decays.
- Tellings of anything other than famine, and GM commands to send an arbitrary
  telling (a GM can set a belief directly with `SetBelief`).
- Tellings between non-settlement entities (peoples, guilds, polities).
- Trade, migration, or any other flow on the transport graph.
- Bounded spreading work: the broadcast to `TravelNeighbors` nearest neighbours
  and the hop limit are fixed by config; per-origin deduplication is by belief
  confidence only.
