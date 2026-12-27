# Narrative and query

> Research note, not a specification. How a world simulation turns its state into
> history a game master can use: chronicle and history generation, event logs,
> explainable queries, fact queries by knower (truth, record, belief), UI and
> inspector patterns, and narrative presentation that does not fabricate causes.
> Citation tags `claim[n]` (for example `claim[1]`) refer to the numbered,
> annotated entries in
> [`narrative-and-query-sources.md`](narrative-and-query-sources.md).
> Companion notes: `architectures.md` (event sourcing, determinism, snapshots),
> `belief-and-decision-models.md` (belief, knowledge, trust), `records.md`
> (information/records), `transport.md` (information transport).

Units: events = discrete state changes with a timestamp and a cause; facts =
queryable statements about the world; knowers = truth, record, belief; entities =
people, places, factions, objects; GM = game master. Tags `claim[n]` refer to
the annotated source list. Companion notes cited as `(architectures note)`,
`(belief note)`, `(records note)`, `(transport note)`.

## 0. Summary

1. **Truth, record, and telling are three different things, and the simulation
   must keep all three.** What happened, what was written down, and what is
   asserted today are distinct layers; a GM inspects any of the three. Belief is
   a fourth view: what an agent accepts and acts on. `claim[1] claim[36]`
2. **The event log is the truth layer; records and tellings are projections.**
   Event sourcing gives branching, replay, and explanation for the cost of a
   growing log. The reducer must be pure or replay diverges silently.
   `(architectures note)` `claim[3] claim[39]`
3. **Explanation is a first-class query, not a by-product.** Every event carries
   what changed, before and after, the cause, and the reason (the knowledge it
   was made from). A causal chain is a linked list of events, not a
   post-hoc story. `claim[18] claim[19]`
4. **Provenance is the spine of trust.** A fact is useless to a GM without its
   knower, confidence, and chain of derivation. The W3C PROV-DM split
   (entity / activity / agent) maps directly onto simulation facts.
   `claim[1] claim[2] claim[45]`
5. **Summarisation is a projection, not a rewrite.** Raw events -> episodes ->
   arcs -> chronicles -> legends. Each level drops detail but never invents
   cause; the underlying log stays authoritative. `claim[19] claim[24] claim[35]`
6. **Importance is the hard problem, not storage.** Crusader Kings players
   complain that the game cannot tell a trivial war from a historic one,
   because it never recorded why a war mattered. Importance must be captured at
   event time, not inferred later. `claim[12]`
7. **Knowledge gating is what makes history playable.** Dwarf Fortress reveals
   all events by default but hides figures and sites until uncovered; a
   subjective mode redacts events the character has not heard of. The economy of
   knowledge is a feature, not a bug. `claim[5] claim[19]`
8. **LLMs are presenters, not authorities.** They can style and condense, but
   they hallucinate facts (40-68% fact-conflict rates in long runs) and invent
   causes. The simulation's facts are the only source of truth; the LLM is a
   renderer with a strict schema. `claim[25] claim[26] claim[27]`
9. **Avoid invented causality as a stated design rule.** Caves of Qud
   deliberately reverses cause and effect for flavour; that is a valid aesthetic
   for myth, but the truth layer must never do it. Mythic telling may, and must
   be labelled as telling. `claim[21]`
10. **Honest evidence labels beat confident prose.** Label every derived
    statement Observed / Corroborated / Derived / Heuristic / Uncertain, and
    say what would raise or lower confidence. `claim[31] claim[32]`
11. **Chronicle traditions are not universal.** A Chinese dynastic history, a
    Mande griot's genealogy, an Islamic tarikh, and a Māori whakapapa are all
    projections of events, but they select, weight, and moralise differently.
    Parameterise the projection rather than hard-coding one culture's annal.
    `claim[35] claim[41] claim[43]`
12. **Temporal queries are first-class.** A fact has a validity interval and a
    recording time; rectification adds a record instead of erasing one. As-of
    and history-of-value queries are how knowledge gating and belief drift are
    implemented. `claim[4] claim[38]`

## 1. The problem

A world simulation that runs for thousands of simulated years produces an
enormous volume of state change: births, deaths, battles, migrations, treaties,
harvests, plagues, inventions. The GM does not want the state; the GM wants
answers to questions such as "why does the northern barony hate the river
duchy?", "who knew the king was poisoned?", "what did the merchants believe
happened at the ford?", and "what changes if I retcon the ford?"

The vision (section 8) already fixes the shape of the answer: facts are
queryable statements about the world, each with its knower (truth, record, or
belief), a confidence, and provenance; events are what is happening filtered
by consequence; and every mechanism leaves a journal trace of what changed,
before and after, the cause, and the reason. This note turns those commitments
into concrete mechanisms, query shapes, and UI patterns, and surveys how
existing systems (Dwarf Fortress, Crusader Kings, academic story-sifters,
LLM-augmented tools, and pre-modern chronicle traditions) handle the same
problems.

The central tension: the simulation knows everything that happened, but a
person or faction in the world knows almost none of it. A good query layer
must serve both the omniscient GM and the partial, biased, forgetful
in-world knower, without confusing the two.

## 2. The four views: truth, record, telling, belief

The vision (section 6) and the records note (`records.md` section 1) define
the loop:

    observation -> belief -> decision -> action -> world
        -> record -> telling -> myth -> belief

| View | Definition | Who holds it | Can it be wrong? |
|------|-------------|--------------|------------------|
| Truth | What actually happened in the simulation | The engine, and the GM in truth mode | No (by construction) |
| Record | What was written, carved, printed, or formally memorised | Archives, institutions, individuals | Yes: bias, loss, error, forgery |
| Telling | What is asserted today, orally or in print | Communities, chroniclers, myth-makers | Yes: drift, moralisation, politics |
| Belief | What an agent or faction accepts and acts on | Agents, factions, settlements | Yes: incomplete, biased, myth-shaped |

Rules:

- The engine never confuses the views. A query must declare which view it
  reads. `claim[1]`
- Records and tellings are produced by mechanisms (writers, copiers,
  transmitters) that the simulation models; they are not free annotations.
  (`records note` sections 4-7)
- Belief is updated by tellings and observations, not by truth. An agent acts
  on belief. (belief note sections 1 and 13)
- Myth is a telling that has become load-bearing: a town that believes the
  mountain is a dead god builds differently. Myths are generated with history,
  not after it. (vision section 6)
- Silences are produced at four points: fact creation, fact assembly, fact
  retrieval, and retrospective significance. `claim[36]`

The records note (`records.md` section 8.1) already specifies the fields a
record should carry (`record_id`, `kind`, `medium`, `author`, `patron`,
`intended_audience`, `place_created`, `date_created`, `language`, `script`,
`genre`, `claims`, `bias`, `source_basis`, `copies`, `provenance`,
`integrity`, `access`, `survival`, `catalogued`). This note builds on those
fields rather than redefining them.

## 3. Event sourcing for explanation

The architectures note (section 7) covers event sourcing as infrastructure.
Here we treat it as the explanation layer.

### 3.1 The journal trace

Every mechanism leaves a journal trace: what changed, before and after, the
cause, and the reason. (vision section 9) Concretely, an event is an
immutable record with at least these fields:

| Field | Meaning |
|-------|---------|
| `event_id` | Stable id, monotonic within a branch |
| `branch_id` | Which timeline |
| `tick` / `time` | Simulation time (integer base) |
| `type` | Event type (`battle`, `birth`, `treaty`, `harvest`, ...) |
| `actors` | Agents/factions/places involved |
| `before` | State slice before (only the changed fields) |
| `after` | State slice after |
| `cause` | `event_id` of the direct cause, or null for a root event |
| `contributors` | `event_id`s that contributed (enabling conditions) |
| `reason` | The decision record / knowledge the actor acted on |
| `knowledge` | What the actor knew when deciding (belief snapshot ref) |
| `knower` | Who could have observed it (`truth` always; records/beliefs derived) |
| `importance` | Captured at event time (see 6.2) |
| `confidence` | For derived/estimated events |

The `reason` field is what makes replay and explanation possible: a decision
references the knowledge it was made from, so it can be explained and replayed.
(vision section 9) Without `reason`, the log says *what* happened but not
*why*, and every later explanation is invention.

### 3.2 Causal chains

A causal chain is a linked list of events via `cause` and `contributors`, not
a story. Two patterns:

- **Direct cause** (`cause`): the single event that, absent, this event would
  not have occurred. "The siege began because the envoy was killed" (envoy
  death is `cause` of siege).
- **Contributing / enabling** (`contributors`): conditions that made the
  cause effective but were not sufficient alone. "The envoy was killed because
  the guard was bribed; the guard was bribable because the duchy was broke."

Causal chains can be queried in both directions:

- `ancestors(event)` -> the chain of causes up to a root.
- `descendants(event)` -> everything that happened because of it (the
  "consequences of the caravan robbery").

Felt's `causalRelationship` rule (recursive Datalog over event sequences) is
the concrete implementation model: it matches not just direct causes but
indirect causes separated by intermediate stages. `claim[18]`

### 3.3 Avoiding invented causality

The single most important rule for the truth layer: **never generate a cause
that is not in the log.** Three failure modes to guard against:

1. **Ex post facto rationalisation.** Caves of Qud generates a life event,
   then writes a gospel that invents a cause from the sultan's state, even
   reversing cause and effect (the effect creates the cause). This is a
   deliberate aesthetic for mythic biographies and is labelled as such in the
   game. It is a valid technique for *telling*, and a fatal one for *truth*.
   `claim[21]`
2. **LLM invention.** LLMs, given a chronicle, will happily produce a
   plausible causal narrative that contradicts the log. Fact-conflict rates of
   40-68% in long interactive runs. `claim[25]`
3. **Human narrativisation.** Dwarf Fortress players "resort to assigning
   metaphysical and supernatural explanations to unexpected in-game phenomena"
   because the log lists dry chronologies without causal weighting. That
   invention is the player's, not the engine's, and the engine must not
   pretend it is canonical. `claim[6] claim[7]`

Rule: a UI may *suggest* a causal reading, but it must link every claim to
event ids, and the suggestion must be marked as a reading, not a fact. Where
the log has no recorded cause, the honest answer is "no recorded cause" (or
"cause unknown"), never a generated one. GhostTrace's evidence classes
(Observed / Correlation / Probable causal / Uncertain) are the right
vocabulary, with the explicit caveat that temporal order and dependency edges
do not prove causation. `claim[31]`

### 3.4 Projections and upcasters

Records and tellings are projections of the log. They may be dropped and
regenerated. Events are immutable; a change in meaning requires a new event
type or an upcaster that translates old events on read. Editing stored events
breaks replay. `(architectures note)` `claim[3]`

This matters for narrative: a "chronicle" is a projection, and re-running the
chronicle generator over the same log must produce the same text. If a GM
edits a record (forced rectification), that edit is a new event, not a
silent overwrite, and it carries the override's footprint (state-only /
structure / record). (vision section 5)

### 3.5 Determinism, snapshots, and replay

Event sourcing only explains if replay is faithful. Gray and Reuter's
transaction-processing model (append-only log, recovery, snapshots) and
Fowler's event-sourcing rules give the constraint: the reducer must be a
pure function of (state, event). Any dependence on wall-clock time, map
iteration order, or goroutine scheduling makes replay diverge silently.
`claim[3] claim[39]`

Three rules follow:

- **Snapshots are an optimisation, not a different code path.** A snapshot
  plus the tail of the log must equal a full replay from the origin. If it
  does not, the snapshot is a second source of truth and will drift.
  `claim[3] claim[30]`
- **Branching is truncation plus append.** A fork at a point is the log up to
  that point with a new tail appended under a new `branch_id`. No rewrite of
  history is ever required. `claim[3]`
- **Live and replay fold the same reducers.** Runloop's rule: the live
  simulation and the replay path call identical code. Two code paths that
  "should" agree never do. `claim[30]`

## 4. Provenance model

### 4.1 Mapping PROV-DM to simulation

W3C PROV-DM defines entities, activities, and agents, with relations
wasGeneratedBy, used, wasDerivedFrom, wasAttributedTo, wasAssociatedWith,
actedOnBehalfOf. `claim[1] claim[2]` The mapping to a world simulation is
direct and worth adopting verbatim, so that datafile readers and external
tools share a vocabulary:

| PROV-DM concept | Simulation equivalent | Example |
|-----------------|----------------------|---------|
| Entity | A thing with fixed aspects: a person, place, artifact, record, belief | "the treaty of Oakford" |
| Activity | Something that occurs over time and transforms entities | "the siege of Oakford, 1142-1143" |
| Agent | Something bearing responsibility: a person, faction, institution, or software | "Duke Aldric", "the crown", "the chronicler" |
| Generation | Completion of production of an entity by an activity | "the treaty was signed" |
| Usage | Beginning of utilising an entity | "the army used the treaty as pretext" |
| Derivation | Entity derived from another | "the copy derived from the original" |
| Attribution | Ascribing an entity to an agent | "the chronicle attributed to Brother Mael" |
| Association | Responsibility of an agent for an activity, with a plan | "the siege conducted by Aldric per his war plan" |
| Delegation | Authority delegated | "the steward acted on behalf of the duke" |

Why adopt PROV rather than inventing a schema: external readers (a TTRPG
tool, a viewer, a datafile consumer) can reuse existing provenance tooling,
and the model is domain-agnostic with extensibility points. `claim[1]`

### 4.2 Fact provenance

A fact (vision section 8) is a queryable statement with knower, confidence,
and provenance. Concretely:

```
Fact {
  fact_id
  subject, predicate, value          // e.g. person X, "rules", place Y
  knower: truth | record | belief    // which view
  knower_ref: record_id | agent_id | null   // who specifically
  confidence: 0..1
  provenance: [event_id, ...]       // how it was derived
  valid_from, valid_to              // temporal scope
  source_basis: witnessed | told_by | copied_from | forged | inferred
  derived: bool                    // computed vs asserted
}
```

Provenance chains answer "why do we believe this?" A GM clicking a fact
should walk a chain of events and records down to a root observation or
decision. GhostTrace's "exact log events behind each candidate" and
Tracekit's "how it got here" path are the UI models. `claim[29] claim[31]`

### 4.3 Evidence labels

Adopt a single controlled vocabulary for how a statement was established,
borrowed from SessionViewer and GhostTrace: `claim[32] claim[31]`

| Label | Meaning | When to use |
|-------|---------|-------------|
| Observed | A source states it directly | Witnessed event; direct record |
| Corroborated | Independent sources agree | Two records from different authors |
| Derived | Deterministically computed from recorded data | "population = sum of households" |
| Heuristic | Useful but uncertain match | Importance score; inferred relationship |
| Opaque | Visible but complete result unknown | Partial record; damaged source |
| Ambiguous | More than one match remains possible | Conflicting records not resolved |
| Uncertain | Plausible, not proven | Correlation without declared edge |
| Unavailable | No usable evidence | Redacted or lost |

Every non-trivial statement in a query result or UI view carries one of these
labels. A confidence number without a label is not actionable.

### 4.4 Provenance chains before software: the isnad

Provenance chains are not a modern invention. Islamic hadith criticism, from
the 2nd/8th century, evaluates a report by its *isnad* (chain of
transmitters) and its *matn* (content), labelling it sahih (sound), hasan
(good), da'if (weak), or mawdu' (fabricated) on the basis of the
transmitters' reliability and continuity. `claim[45]`

This is the same shape as our evidence labels (4.3) and the same instinct as
GhostTrace's "exact log events behind each candidate": a statement is only as
strong as its chain. `claim[31] claim[45]` The simulation can borrow two
ideas:

- **Chain strength as an axis.** A report with two independent transmitters
  is stronger than one with a single chain. Treat corroboration count as a
  confidence multiplier (a prior, not a published number).
- **Broken chains.** A gap in transmission (a missing link) weakens a report
  even if its content is plausible. Map this to "Unavailable" or "Uncertain"
  rather than to a lower confidence alone, so the gap is visible.

Vedic recitation (permutation modes, institutional repetition) and
Polynesian genealogy (whakapapa, checked and politically edited) perform the
same function in other traditions. `claim[41] claim[48]` The abstract
provenance model (section 4.1) must be able to host any of them.

## 5. Summarisation levels

Raw event logs are unreadable. Summarisation is a projection that reduces
volume while preserving causal fidelity. Levels, from finest to coarsest:

| Level | Content | Typical size | Who reads it |
|-------|---------|--------------|--------------|
| Raw event | One state change with before/after/cause | Millions per run | Engine, auditors |
| Episode | A bounded sequence with a single arc (a war, a famine, a reign) | Thousands | GM, analysts |
| Arc | A causal thread across episodes (a dynasty's rise) | Hundreds | GM, players |
| Chronicle | A dated list of notable events for an entity (Wikipedia-style) | Tens | GM, players, NPCs |
| Legend / myth | A telling with moral/heroic content, partly false | Few | In-world agents |

Rules:

- Each level is derived from the level below by a deterministic function
  (projection). Re-running produces identical output. `claim[3]`
- A level may *drop* detail (condensation, levelling) but may not *invent*
  cause. Inflation of numbers and heroism is a property of *telling*, not of
  chronicle. (`records note` section 7.1)
- Importance is captured at event time (section 6.2), because later inference
  of importance is unreliable: Crusader Kings cannot tell a trivial war from a
  historic one after the fact. `claim[12]`
- Subjective mode: a chronicle for a character shows only events that
  character has heard of, with current status set to the last news received.
  Redacted entries are shown as redacted, signalling the gap rather than
  hiding it. `claim[19]`

### 5.1 Story sifting

Story sifting (Felt, Chroniqueur) is the mechanism for selecting interesting
material from a chronicle: write patterns (sifting patterns) over the event
database that match sequences worth surfacing. `claim[18] claim[19]`

- A sifting pattern is a query: logic variables for roles (eventA, eventB,
  char) plus constraints (eventA before eventB, same actor, trait impulsive).
- Patterns can be recursive: `causalRelationship(eventA, eventB)` matches
  indirect causes. `claim[18]`
- Two flavours of generated action: *internal* (reflection, producing intent
  tokens) and *external* (acting on intent). Separating them makes the
  cause/effect space explicit and surfaces to the player that sifting is at
  work. `claim[18]`
- Heuristics for "interesting": unexpectedness (deviation from expectation)
  and dramatic situations (conflict, reversal). Narrative Gold Digging found
  these the most productive sifters. `claim[20]`

Two companion results sharpen this. "Why Are We Like This?" (WAWLT) treats
story-sifting as the recognition of microstories inside a chronicle of
simulation events: the player gleans a story from a mass of events rather
than the engine authoring one. `claim[37] claim[40]` And Chroniqueur's
knowledge sharing on interaction means that when two characters meet, their
chronicles merge partially, so sifting must run over the union of what they
jointly know. `claim[19]`

### 5.2 Entry points

A chronicle interface is not a dump. Chroniqueur proposes "entry points":
suggested starting queries (a character's birth, a war's outbreak) that
motivate exploration, because a player rarely knows what to ask first.
`claim[19]` The GM equivalent: when opening a world, show the top-N most
important recent events and the entities they touched, not the full log.

### 5.3 Chronicle vs. history: emplotment

Hayden White's *Metahistory* argues that a chronicle is not yet a history:
history requires "emplotment", the imposition of a plot (romance, tragedy,
comedy, satire) that turns a list of events into a story with a beginning,
middle, and end. `claim[35]`

The simulation's truth layer produces chronicles (dated lists of events with
causal links), not emplotted histories. Emplotment is a telling-layer act: a
chronicler or community chooses which events to foreground and which plot to
impose. The engine must not emplot; that is the GM's, the chronicler's, or
the myth-maker's job. `claim[24] claim[35]`

This is the same boundary as "avoid invented causality" (3.3): a chronicle
records what happened and why (when recorded); a history adds meaning, and
meaning is a telling. Ryan's "curating simulated storyworlds" makes the same
point from the other side: a chronicle is an open-ended record with no
narrative beginning. `claim[24]`

## 6. Fact queries by knower

### 6.1 Query shapes (proposals)

These are proposals, not a documented schema. They are offered as a starting
vocabulary; the facts schema is an open question in the vision (section 11).

**FactQuery** - statements about the world:

```
FactQuery {
  subject: EntityRef | "any"
  predicate: string | "any"       // rules, lives_in, knows, owns, ...
  knower: truth | record | belief | "any"
  knower_ref: Ref | "any"         // which record/agent/faction
  confidence_min: 0..1
  valid_at: time | interval
  provenance_required: bool
  evidence_label: label | "any"
  limit, offset
}
```

Returns facts sorted by confidence then recency, each with provenance chain.

**EventQuery** - what happened:

```
EventQuery {
  types: [EventType] | "any"
  actors: [EntityRef] | "any"
  places: [PlaceRef] | "any"
  factions: [FactionRef] | "any"
  time_range: [t0, t1]
  importance_min: 0..1
  knower: truth | record | belief | "any"   // filters by who could know
  consequence_of: event_id | null           // descendants
  cause_of: event_id | null                 // ancestors
  limit, offset
}
```

**CausalChainQuery** - why:

```
CausalChainQuery {
  event: event_id
  direction: ancestors | descendants | both
  max_depth: int
  include_contributors: bool
  include_knowledge: bool   // include the belief snapshot the actor acted on
}
```

**KnowledgeQuery** - who knows what (the light cone):

```
KnowledgeQuery {
  agent: EntityRef
  topic: EntityRef | EventType | "any"
  as_of: time
  include_hearsay: bool
  include_myth: bool
}
```

Returns the set of facts/events the agent could have received by that time,
with their evidence labels and the channel that carried them. (transport
note: arrival equals visibility; an agent cannot react before a message
arrives.)

**BeliefQuery** - what a faction/community believes:

```
BeliefQuery {
  community: FactionRef | PlaceRef
  proposition: string
  as_of: time
}
```

Returns the community's held belief, its confidence, its source telling, and
the truth status (so the GM can see the divergence).

### 6.2 Importance

Importance must be captured at event time, because later inference is
unreliable. `claim[12]` Proposed fields captured per event:

| Field | Meaning |
|-------|---------|
| `scope` | local / regional / realm / world |
| `affected_count` | agents/factions/places touched |
| `irreversibility` | 0..1 (a death is 1, a harvest is 0.2) |
| `novelty` | how unusual for this place/time |
| `stake` | whose interests are engaged (faction ids) |
| `recorded_by` | which institutions recorded it (proxy for contemporary importance) |

Importance is a heuristic, labelled Heuristic, and is revisable: a later
event can raise the importance of an earlier one (a minor skirmish becomes
important because it started a war). The revision is itself an event, so the
log stays append-only.

### 6.3 Knower filtering

The `knower` field is the crux. A query in truth mode returns everything. A
query in record mode returns only events that were recorded by a surviving
record accessible to the querier. A query in belief mode returns only events
the querier's community could have received and accepted.

Concretely, for a belief-mode query:

1. Start from the truth events in the time range.
2. Filter to those whose `knower` includes a record or observation reachable
   by the querier's community (via information channels; transport note).
3. Apply acceptance: a telling is accepted if its source is trusted by the
   community (trust model; belief note section 9).
4. Apply drift: numbers and motives may have shifted (records note section
   5.6).
5. Return with evidence labels and the channel that carried each item.

### 6.4 Temporal query model

A fact is not a single value; it has a validity interval and a recording
time. Snodgrass's temporal database model distinguishes valid time (when the
fact was true in the world) from transaction time (when the system recorded
it), and supports as-of queries ("what did we believe on date X") and
history-of-value queries ("how did this change"). `claim[38]` Fowler's
Temporal Property is the object-level version: a property that knows its own
history. `claim[4]`

For the simulation this matters in three places:

- A forced rectification (vision section 5) does not erase the old value; it
  adds a new transaction-time record with a new valid time, so both branches
  of history remain queryable.
- Knowledge gating (6.3) is an as-of query on transaction time: an agent in
  1142 cannot see records created in 1143.
- Belief (6.3 step 4) is a history-of-value query: how a community's held
  belief drifted.

`claim[4] claim[38]`

## 7. UI and inspector patterns

### 7.1 Chronicle view (Wikipedia-style)

Chroniqueur's Chronicles interface is the strongest existing model: an
encyclopaedia-like view of entities and events, with causal links clickable in
the UI, and a chronology per entity. `claim[19]`

- Each entity (person, place, faction, artifact) has a page: static
  description plus a timeline of events it participated in.
- Clicking an event shows its cause and consequences as links.
- Subjective mode: redact events the viewing character has not heard of;
  show them as redacted rather than absent, so the gap is legible. `claim[19]`
- Entry points: suggested starting events rather than the full dump. `claim[19]`

### 7.2 Legends mode (Dwarf Fortress)

Dwarf Fortress Legends is the reference for "history as browsable data":
categories (figures, sites, artifacts, regions, civilizations, structures,
chronicles by age), hyperlinks between entries, search and filter by name,
type, date, location, and XML export. `claim[5] claim[9]`

Key lessons:

- **Reveal gating.** "Reveal All Historical Events" defaults to YES, but
  setting it to NO hides most history until uncovered by adventurers. Even
  with full reveal, some entities stay hidden because no civilization knows
  them. This is the knowledge economy in action. `claim[5]`
- **Dry chronologies.** Legends lists events without causal weighting; the
  player narrativizes. The engine should not pretend its listing is a story.
  `claim[6] claim[7]`
- **Export.** XML export lets external tools (TTRPG prep, viewers) consume
  the history. A datafile is the product; images and UI are aids. (yaee
  CLAUDE.md: the root package's product is a datafile)

### 7.3 Memory and chronicle (Crusader Kings)

CK3's character memories (1.7) and the mod ecosystem (Dynasty Chronicle,
Grand Remembrance, Memory Expansion) show what players actually want from a
history layer: `claim[11] claim[13] claim[14] claim[16]`

- **Character memory log.** What a character experienced: births, battles,
  marriages, feasts, with fade over time. Player characters keep memories
  longer. `claim[11]`
- **Relationship reasons.** Not just "friends" but why, with icons and
  tooltips, visible forever. `claim[11]`
- **House chronicle.** Per-ruler folios: reign dates, realm maps, legacy
  ledger, obituary. `claim[13]`
- **Realm atlas.** Inherited realm at succession, reign realm, final survey
  at death; substitute maps flagged as not accurate reconstructions. `claim[13]`
- **Personal register.** Player-authored entries with author and date, kept
  alongside the official record. `claim[13]`
- **Obituaries by a knower.** A chronicler who knew the deceased writes the
  obituary; bias shows; secrets are published, sealed, or rumoured depending
  on the chronicler. `claim[14]`
- **Export to clipboard.** Players take the history out. `claim[13]`

The forum complaint that chronicles are missing because the game cannot
decide what matters (`claim[12]`) is the single most important warning for
this project: importance must be recorded, not inferred.

### 7.4 Provenance inspectors

Several tools model "explain why" UIs that this project can borrow from:
`claim[29] claim[30] claim[31] claim[33] claim[34]`

| Tool | Pattern worth borrowing |
|------|------------------------|
| Tracekit | "How it got here": path from each untrusted input through agents/model calls to a tool call; candidate causes with replay tests (primary cause / no effect / ruled out); evidence labels |
| GhostTrace | Honest causation: evidence classes; removal-only simulation; ambiguity as a feature; "plausible, not proven" |
| Runloop | Provenance on every event (simulation / user / external-agent / system / inferred); deterministic replay; live vs replay fold same reducers |
| SessionViewer | Evidence labels Observed/Corroborated/Derived/Heuristic/Opaque/Ambiguous/Unavailable |
| NovaFabric | Failure-first explorer: first observed failing event (not root cause); explicit evidence gaps; recorded vs derived fields |
| agentfootprint lens | Cursor-based "what happened" rail; view by audience (engineer/analyst/user) |

### 7.5 Map and timeline views

- **Map**: representation of the world in the spirit of planet-viewer; events
  overlaid as markers with time slider. (vision section 8)
- **Timeline**: narrowable by consequence, faction, place, person. (vision
  section 8)
- **Weather**: local, downscaled. (vision section 8)

### 7.6 Export (vision section 8)

What the GM takes to the table: session notes, NPC sheets, timelines, maps.
Export is a projection of the log; it must be reproducible from the datafile
so that a re-export after a branch change is consistent.

## 8. Narrative presentation without fabricating causes

### 8.1 The LLM question

LLMs are attractive for turning a chronicle into prose, but the evidence is
unfavourable for long-horizon consistency: `claim[25] claim[26] claim[27] claim[28]`

- Fact-conflict rates of 40-68% across models, and a best-model survival
  rate of 42% after 20 turns; only isolated runs satisfied all commitments
  within the 100-turn limit. `claim[25]`
- Causal soundness holds at small scale for strong models, but intentionality
  (why a character acts) is significantly harder; hallucinated motivations
  are common. `claim[26]`
- LLMs use parametric (memorised) causal knowledge as a shortcut, overriding
  the narrative's stated causes, and degrade with length and with collider/fork
  structures. `claim[27]`
- Symbolic planners remain superior for runtime narrative planning on cost
  and speed. `claim[26]`
- StoryBox's multi-agent story simulation illustrates the evaluation difficulty
  of long-form generated narrative. `claim[28]`

Conclusion: an LLM may *render* facts into prose, but it must not be the
source of any fact or cause. The simulation's facts are the only authority.

### 8.2 Rules for LLM use (proposals)

1. **Facts in, prose out.** The LLM receives a structured fact set (with
   ids, evidence labels, provenance) and produces prose that references those
   ids. Any statement in the output not traceable to an input fact is a bug.
2. **No cause generation.** The LLM may not invent a causal link. If the log
   has no recorded cause, the output says "no recorded cause."
3. **Schema-constrained output.** JSON with fact-id references, not free
   text, so a validator can check every claim against the log.
4. **Two-pass: draft then verify.** Generate prose, then a separate pass
   (ideally a non-LLM checker, or a second model with a different prompt)
   verifies each sentence against the fact set.
5. **Label the layer.** Any LLM-generated text is labelled as a *telling*,
   not a record, and carries the model id and prompt hash for reproducibility.
6. **Red-team with adversarial inputs.** NCP-Bench-style stress tests:
   contradict the LLM mid-conversation and check it holds the established
   facts. `claim[25]`
7. **Determinism caveat.** LLM output is not deterministic across providers;
   keep it out of the datafile's byte-for-byte reproducibility guarantee. The
   datafile stores facts and events; prose is a derived, non-authoritative
   artifact.

### 8.3 Myth as labelled telling

Myth is a telling that has become load-bearing. The simulation may generate
myths (a town believes the mountain is a dead god) and those myths change
future behaviour. This is legitimate and important. The rule: myth generation
is a *telling-layer* mechanism, explicitly labelled as telling, and it never
overwrites the truth layer. A myth can be queried as a belief; it cannot be
queried as a fact. (vision section 6; `records note` section 7)

Caves of Qud's ex post facto rationalisation is the right technique *here*:
generate an event, then rationalise it into a gospel that may reverse cause
and effect, for flavour. But it must be clearly a telling, and the underlying
event's cause (or absence of one) stays in the truth layer. `claim[21]`

## 9. Survey of examples

### 9.1 Dwarf Fortress

The canonical example of emergent history. World generation runs a zero-player
simulation up to a chosen limit year, recording events (wars, migrations,
artifact creation, megabeast rampages): basic world generation presets range
from 5 to 1,050 years (Very Short to Very Long), and advanced generation
accepts 2–10,000. Legends mode exposes the result as browsable data.
`claim[5] claim[6] claim[8] claim[9] claim[10] claim[49]`

- Strengths: enormous volume of causally linked events; knowledge gating;
  XML export; player narrativization produces a rich community literature.
- Weaknesses: no causal weighting (dry chronologies); players invent
  explanations the engine cannot verify; its belief layer is Boolean knowledge
  only (what a figure has heard, with almost no false belief), and Legends is
  truth-mode except for reveal/uncovering gating. `claim[5]`
- Lesson for us: the *data* is the product; the story is the reader's. But add
  causal links, importance, and belief layers that DF lacks.

### 9.2 Crusader Kings

CK3 is the commercial reference for character-centric history. `claim[11] claim[12] claim[13] claim[14] claim[15] claim[16]`

- Strengths: character memories with fade; relationship reasons; obituaries
  by knowers; secrets handled with chronicler bias; export.
- Weaknesses: no built-in chronicle (players mod one in); importance not
  recorded, so condensation is impossible; memory scope affects save size.
- Lesson: importance must be captured at event time; secrets and bias are
  first-class.

### 9.3 Academic and indie systems

- **Felt** (Kreminski): query-language story sifting over an event database;
  recursive causal relationships; intent/motive tokens; immutable snapshots.
  `claim[18]`
- **Chroniqueur** (Lessard et al.): Wikipedia-like chronicles; causal links
  in UI; subjective mode; entry points; knowledge sharing on interaction.
  `claim[19]`
- **Caves of Qud**: mythic biographies via ex post facto rationalisation.
  `claim[21]`
- **Stories of the Town**: synthesis of grammar/planning/simulation for
  coherence and autonomy. `claim[22]`
- **Game Master decalogue**: ten principles for procedural GMs; causal thread
  linking events. `claim[23]`
- **Narrative Gold Digging**: unexpectedness and dramatic situations as
  sifters. `claim[20]`

### 9.4 LLM-augmented tools

- **Voices of the Court**: LLM companion for CK3 with persistent character
  memory and two-phase compaction into a knowledge graph, claiming >95%
  accuracy. Illustrates the compaction pattern and its unverified accuracy
  claims. `claim[17]`
- **Chronicler of Kings**: court GM overlay that writes consequences back
  into the game. Illustrates the "words move the realm" pattern, which
  requires the consequence to be a real mechanism, not a narrative flourish.
  `claim[15]`

### 9.5 Chronicle traditions across cultures

The examples above (Dwarf Fortress, Crusader Kings, Felt, Chroniqueur) are
modern software. The underlying activity — turning a mass of events into a
usable history — is much older and takes different shapes in different
cultures. A simulation that only models "a chronicle" as a European annal
will bake in assumptions (single author, fixed text, moral progress) that
other traditions do not share. `claim[35] claim[41]`

| Tradition | Form | Who produces it | Causal weighting | Survival mechanism |
|-----------|------|-----------------|------------------|--------------------|
| Chinese dynastic histories | Annals-biography (annals + treatises + biographies); *Veritable Records* as daily court logs | Court historians; the state | Moral evaluation through heaven's mandate; omissions of the defeated are structural | State archives; the Twenty-Four Histories canonised |
| Islamic tarikh | Chronological history anchored to the Prophet's hijra; isnad chains on reports | Scholars (al-Tabari, Ibn Khaldun) | Asabiyya (group solidarity) drives rise and fall; chains certify transmitters | Manuscript copying; isnad as provenance |
| Mesoamerican painted annals | Pictorial codices and screenfolds; post-conquest alphabetic chronicles | Scribe-painters; later indigenous and missionary collaborators | Cyclical time; dynastic legitimacy; colonial reframing | Very few pre-Columbian codices survive (4 Maya); post-conquest codices |
| African oral and manuscript traditions | Griot genealogies and epics; Timbuktu tarikh (Arabic) | Hereditary memory castes; Islamic scholars | Legitimacy of lineages; praise and mediation | Institutional repetition; manuscript evacuation |
| Oceanian genealogical chronicles | Whakapapa, waiata, mo'olelo | Elders, navigators, priests | Ancestry as identity and title to land; place-based | Memorisation, performance, later writing |

Notes:

- **China.** Sima Qian's *Records of the Grand Historian* (Shiji, c. 91 BCE)
  established the annals-biography form that the Twenty-Four Histories
  followed: annals for rulers, treatises for institutions, biographies for
  individuals, including "collective biographies" of assassins, merchants, and
  jesters. `claim[42]` The state's *Veritable Records* were daily logs
  compiled into dynastic history; the pattern is "raw log -> compiled
  history", the same projection as section 5. Court historians were expected
  to record even unflattering facts, and emperors sometimes (illegitimately)
  edited them — a forced rectification with a footprint of "record".
- **Islamic world.** al-Tabari's *History of the Prophets and Kings*
  (9th-10th c.) is a universal chronicle built from reports, each carrying
  an isnad; Ibn Khaldun's *Muqaddimah* (1377) theorises history as the rise
  and fall of asabiyya (group solidarity), a mechanism-level explanation
  rather than a list of reigns. `claim[43] claim[44]` The isnad is the
  ancestor of our provenance chain (section 4.4).
- **Mesoamerica.** Pre-Columbian history was painted, not written in an
  alphabet: Maya stelae and codices, Mixtec screenfolds. After the conquest,
  indigenous and missionary collaborators produced alphabetic chronicles
  (Florentine Codex, c. 1577; Codex Mendoza, 1541) that blend pictorial and
  alphabetic conventions. `claim[46]` The Popol Vuh (written c. 1550s) mixes
  creation myth, hero twins, and migration history in one text. `claim[47]` A
  simulation's "record" medium field must allow pictorial and oral forms, not
  only text.
- **Africa.** Mande griots (jeliw) are hereditary performers of genealogy,
  praise, and epic; the Sundiata epic was recorded from griot Mamadou Kouyaté
  in 1960. `claim[41]` Timbuktu's Arabic manuscripts (Tarikh al-Sudan,
  Tarikh al-Fattash) show a parallel written tradition. Both are biased
  toward the patron lineage — the same institutional bias as a court
  chronicle, arrived at independently.
- **Oceania.** Whakapapa (Māori genealogy) is a chronicle in which ancestry
  is identity and title to land; it is recited, checked, and politically
  edited, and it was later written down (Treaty of Waitangi, 1840, in both
  English and Māori). `claim[48]` Hawaiian mo'olelo and the Kumulipo
  genealogy perform similar work. Knowledge gating applies: a whakapapa is
  not public property; access is controlled by lineage.

A slice through the ages (chronicle medium and causal weighting):

| Era | Africa | Americas | Asia | Europe | Oceania |
|-----|--------|----------|------|--------|---------|
| Early states (c. 3500-500 BCE) | Egyptian king lists; oral genealogies | Olmec/Maya stelae; Andean cords (counts) | Sumerian king lists; Chinese oracle-bone divination; Vedic oral genealogies | Linear B administrative; Greek mythic genealogies (oral) | Oral genealogies and navigation chants |
| Classical (500 BCE-500 CE) | Aksumite inscriptions; oral epics | Maya stelae/codices; Moche iconography | Ashoka edicts; Buddhist canon written (1st c. BCE); Han historiography | Greek/Roman historiography (Herodotus, Thucydides); annals | Polynesian wayfinding; oral genealogies |
| Medieval (500-1450) | Timbuktu tarikh; Ethiopian chronicles; griots | Maya codices; Mixtec/Aztec painted annals; Inca khipu | Tang/Song historiography; Islamic tarikh and hadith chains | Monastic annals; chronicles; Islamic Spain | Maori whakapapa; Hawaiian chants |
| Early modern (1450-1800) | Songhai/Mali manuscripts; colonial records | Florentine Codex; Popol Vuh; khipu banned | Ming/Qing veritable records; Mughal chronicles | Print, newspapers; antiquarianism | Treaty of Waitangi texts; mission presses |
| Industrial (1800-1945) | Colonial archives; missionary recordings | Native treaties; winter counts; Cherokee syllabary | Indian/Japanese press; telegraph | Penny press; telegraph; radio | Hawaiian newspapers; Native Land Court records |
| Modern (1945-present) | Independence archives; oral-history projects | Civil-rights records; digital media | PRC archives; internet | Digital archives; Wikipedia | Waitangi Tribunal; digital archives |

Two lessons for the simulation:

1. **Chronicle is a projection, but the projection rules are cultural.** A
   Chinese dynastic history and a Mande griot's genealogy are both
   projections of events, but they select, weight, and moralise differently.
   The simulation should parameterise the projection (what counts as
   important, who may speak, what may be omitted) rather than hard-coding one
   culture's annal. `claim[35] claim[41]`
2. **Provenance is universal; its vocabulary is not.** Isnad, chain of
   transmission, and "who heard it from whom" appear in hadith, in Vedic
   recitation, and in Polynesian genealogy. The simulation's provenance model
   (section 4) should be abstract enough to host any of them. `claim[45]`

## 10. Concrete proposals

### 10.1 Query result envelope (proposal)

Every query returns an envelope, not bare data:

```
QueryResult {
  query: <echo of query>
  knower: truth | record | belief
  as_of: time
  results: [ ... ]
  evidence_summary: { observed, corroborated, derived, heuristic, ... counts }
  gaps: [ "no record survives for X", "channel Y unreachable" ]
  provenance_root: [event_id, ...]   // roots touched
}
```

Gaps are first-class: a query that cannot answer says what is missing, not
just an empty list.

### 10.2 UI views (proposal)

A minimal GM interface for history:

1. **Overview**: top-N important recent events, entities touched, open
   questions.
2. **Entity page**: static description + timeline + relationships.
3. **Event page**: before/after, cause, contributors, knowledge, importance,
   records that mention it.
4. **Causal graph**: ancestors/descendants of an event, with contributors.
5. **Knowledge view**: what an agent/faction knew at a time, with channels.
6. **Belief view**: what a community believes, vs. truth, with divergence
   highlighted.
7. **Record view**: a record's text, provenance, copies, survival, integrity.
8. **Telling view**: a telling with its drift from the record.
9. **Inspector**: provenance walk, evidence labels, candidate causes with
   replay tests (GhostTrace/Tracekit style).
10. **Branch view**: which timeline, fork point, diff.

### 10.3 Export formats (proposal)

- **Datafile** (authoritative): events, facts, records, tellings, config,
  version. The product. (yaee CLAUDE.md)
- **Chronicle export**: per-entity timelines as structured JSON/Markdown,
  reproducible from the datafile.
- **NPC sheet / session notes**: derived, labelled as derived.
- **Map overlays**: event markers with time.

### 10.4 Forced rectification and history (proposal)

An override with footprint "record" (vision section 5) re-runs affected
events and journals the override as a new event. The history views show both
the original and the retconned branch, marked, because a retcon after
observation is a new history, not an edit. (vision section 5)

## 11. What matters for a simulation

### Mechanisms worth modelling

1. **Append-only event log with cause/contributors/reason/knowledge.** This
   is the truth layer and the source of all explanation. Without `reason` and
   `knowledge`, no causal query is honest. `(architectures note)` `claim[3]`
2. **Provenance on every fact and record.** Knower, confidence, evidence
   label, derivation chain. `claim[1] claim[2] claim[31] claim[32] claim[45]`
3. **Four views maintained separately.** Truth, record, telling, and belief,
   with mechanisms producing the latter three. (vision section 6)
4. **Knowledge gating via information channels.** What an agent could have
   received, by when, through which channel. (transport note)
5. **Importance captured at event time.** With revision as a journaled event.
   `claim[12]`
6. **Summarisation as deterministic projections.** Raw -> episode -> arc ->
   chronicle -> legend, each reproducible. `claim[3] claim[19] claim[35]`
7. **Story sifting for surfacing.** Query patterns over events, recursive
   causal relationships, intent tokens. `claim[18] claim[37] claim[40]`
8. **Evidence labels on every derived statement.** `claim[31] claim[32]`
9. **Honest causation.** "No recorded cause" when the log has none;
   evidence classes; removal-only counterfactuals. `claim[31]`
10. **Myth as labelled telling that affects behaviour.** `claim[21]`
11. **Temporal queries as first-class.** Valid time vs. transaction time;
    as-of and history-of-value queries; rectification as a new
    transaction-time record. `claim[4] claim[38]`
12. **Parameterise the projection.** Chronicle rules (importance, who may
    speak, what may be omitted) are cultural settings, not universal.
    `claim[35] claim[41]`
13. **Provenance chains as a strength axis.** Single-strand vs. corroborated;
    broken chains visible as gaps, not just lower confidence. `claim[45]`

### What to simplify

- Use a small set of event types and importance heuristics, not a full
  narratology engine.
- Treat summarisation as projection, not as creative writing; reserve
  creativity for the telling layer.
- Model knowledge gating at the level of communities and channels, not
  individual message delivery, unless a scene-level simulation is active.
- Model record loss and drift with probabilities and counts, not
  individual manuscripts. (`records note` sections 5, 8)
- Use LLMs only as renderers over structured facts, with verification.
- Model chronicle traditions as parameter sets over one projection engine,
  not as separate code paths per culture.

### What to ignore

- Full natural-language generation of history (too unreliable; facts only).
- Authorial plot structure imposed on the simulation (violates "mechanisms,
  not labels").
- Perfect reconstruction of "what really happened" for in-world agents (they
  are partial by design).
- Exact historical route graphs for information (abstract topology + speeds).
  (transport note)
- Modern internet/social media (beyond the project's tech scope unless a
  setting needs it).

### Concrete numbers and priors

- Information arrival gates knowledge: an agent cannot react before a
  message arrives; light cone = places whose news can reach them in the
  simulated time. (transport note section "Arrival equals visibility")
- Routine speeds to use as defaults: 30-60 km/day on foot, 50-100 km/day
  horse post, 100-250 km/day relay runner, weeks across oceans under sail,
  minutes by telegraph. (transport note)
- Record survival: Gutenberg Bible ~27% survival after ~570 years; plays of
  Aeschylus 7 of ~89-90; Livy 35 of 142 books. Use as priors for copy
  counts and loss probabilities. (`records note` section 5.2)
- Oral drift: Bartlett levelling/sharpening; Allport & Postman rumor
  importance x ambiguity; Loftus misinformation effect. (`records note`
  sections 2.3, 5.6)
- LLM consistency ceiling: ~42% survival at 20 turns, 40-68% fact conflict.
  Treat as a hard reason to keep LLMs out of the truth layer. `claim[25]`
- Importance revision rate: keep low; if everything becomes important,
  nothing is. (no published number; propose a budget of <=5% of events
  revised upward per run, as a starting prior)
- Provenance chain strength: a report with two independent transmitters is
  stronger than one with a single chain; treat corroboration count as a
  confidence multiplier. (no published number; propose as a prior)
  `claim[45]`
- Dwarf Fortress world history: basic world generation presets 5 / 125 / 250 /
  550 / 1,050 years; advanced generation accepts 2–10,000. Use as a prior for how
  much history a generated world can carry. `claim[49]`

## 12. Suggested finer sub-categories

This subject is broad. If the project wants deeper notes, split into:

1. **Chronicle generation and summarisation** - levels, sifting, importance,
   condensation, entry points, emplotment boundary.
2. **Provenance and causal explanation** - event log, causal chains, PROV-DM
   mapping, honest causation, evidence labels, isnad-style chain strength.
3. **Fact queries and UI inspection** - query shapes, knower filtering,
   temporal queries, knowledge views, provenance inspectors, export.
4. **Narrative presentation and LLM use** - rendering rules, myth as telling,
   LLM caveats, determinism boundaries, cultural parameterisation of
   projections.