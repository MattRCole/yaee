# Information in the simulation: synthesis

Scope: what the research notes say that matters for the simulation, and
which mechanisms are worth implementing first. The notes are:

| Note | Topic |
|---|---|
| [information-transport.md](information-transport.md) | How information physically moves, through the ages |
| [information-records.md](information-records.md) | Memory, writing, archives, loss, myth |
| [information-power.md](information-power.md) | How rulers and communities learn, decide, and respond |
| [information-games.md](information-games.md) | How games and simulations model knowledge and history |
| [information-religions.md](information-religions.md) | How grassroots belief movements form, spread, split, and get adopted |

Each has a matching `-sources.md` file with numbered references.

## Where all five agree

1. **Three layers, kept distinct.** Truth (what happened, the journal),
   record (documents, inscriptions, ledgers), and telling (what a group
   believes). No surveyed game implements all three as queryable layers; the
   closest are Dwarf Fortress, Suzerain, and King of Dragon Pass.
2. **Agents act on beliefs, not truth.** Beliefs are per-agent records:
   holder, subject, claim, confidence, evidence, when learned. AI omniscience
   is the most common shortcut and erases the interesting cases.
3. **Information travels over a graph of channels, not a global constant.**
   Channels have speed, payload, cost, access, reliability, seasonality, and
   direction. The same routes carry people, goods, disease, and news.
4. **Speed shapes scale.** Foot ~30 km/day, routine horse relay ~60-100 km/day
   (emergency 160-400), sailing ~100-250 km/day, telegraph near-instant
   between stations. Command latency and mobilization, not the news, are
   usually the slow terms.
5. **Records are a lossy filter.** Event → witness → composition → artifact →
   copies → survival → access → belief → myth. Absence of a record is not
   absence of an event.
6. **Response is political before it is physical.** Severity follows threat to
   the regime, legitimacy, factional interest, garrison distance, tax
   capacity, and trust in the source. It is not proportional to event size.
7. **History must be materialized in the world** as discoverable objects
   (records, ruins, heirlooms, living witnesses) or nobody ever reads it.
8. **Determinism needs keyed randomness and an explicit forgetting policy.**
   Random draws key off stable identity and context; a storage budget needs a
   stated "what we forget" rule.

## Mechanisms worth implementing first

### Core data (complete enough to answer the vision's questions)

- `Occurrence`: event ID, time, place, kind, actors, causes, state effects.
- `Channel`: edge between places; speed km/day, payload class, access
  (state/merchant/everyone), reliability, seasonality, cost.
- `Report`: origin event, claim, carrier, from, to, departure, arrival;
  can be lost, delayed, copied, intercepted, forged, or distorted.
- `Belief`: holder, subject, claim, confidence, source reports, learned time;
  can be stale, contradicted, or mythified.
- `Record`: author/role, patron, audience, place and date, kind, claims,
  bias, source basis, copies, provenance, integrity, access, survival.
- `Institution`: seat, jurisdiction, officials, reporting filter, decision
  delay, standing orders, garrison, tax base.
- `Group` / `Movement`: any non-territorial actor too - kind (polity,
  congregation, movement, guild, faction), claims, practices, leaders,
  per-place adherence, standing with each polity, parent movement. A
  grassroots movement starts as one of these and becomes official when a
  polity adopts it.
- `Claim`: `{subject, predicate, value, confidence}`, shared by reports,
  records, and beliefs so a true claim and a false one can be compared.

### Minimal rules (the caravan-robbery slice)

A GM asks: *"A caravan is robbed at X on day t. Who knows on t+1, t+3,
t+10? Who is obligated to respond? When does the first armed party arrive,
and how big is it?"*

1. The robbery is an `Occurrence`. Witnesses may create `Report`s (some
   do not).
2. Each report follows `Channel` edges as scheduled arrivals. Travel time is
   distance / speed, modified by season, terrain, and reliability loss.
3. On arrival, a recipient's `Belief` is updated: confidence from source
   trust and corroboration, lowered by conflicting reports.
4. An institution acts at its next attention or arrival: it weighs perceived
   threat, legitimacy, faction, garrison distance, and standing orders, picks
   from {ignore, investigate, fine, patrol, mobilize, negotiate}, writes a
   decision citing the belief IDs, and dispatches orders over the same
   channels.
5. A clerk may create a `Record` if a literate institution is present. It may
   omit, embellish, or contradict; it can later be copied, lost, censored,
   forged, rediscovered, or mythologized.
6. `Telling` per community is derived from accessible records and oral
   retellings, and can feed later decisions.

### Mechanisms to skip in v1

- Full text, page layout, or every individual copy of a record.
- Higher-order beliefs ("A knows that B knows"); start with holder → subject.
- Exact message codes, tariffs, or individual scribe psychology.
- A single scalar "technology" or "centralization"; channels coexist and
  faster channels help rulers and challengers alike.
- Tracking every rumor; track only beliefs that can change an action or
  answer a GM question.
- Simulating individual believers or individual conversions; track local shares
  and group-level events.

## Misinformation

Misinformation is not a special subsystem: it is a record or belief whose
claim disagrees with the truth layer. The mechanisms the notes document:

| Kind | Represented as | Source notes |
|---|---|---|
| Witness error, memory drift | `Report` / `Belief` confidence, mutation on retelling | records §1-2, §7 |
| Deliberate lie, propaganda | `Record` with author, patron, audience, bias; state policy | records §7.3, power §5 |
| Forgery | `Record` lifecycle event `forged`, `integrity = known_forgery` | records §5.3 |
| Censorship / suppression | Channel or record `access` change; reduces volume, never perfect | records §5.4, power §5 |
| Rumor / prophecy | Cheap, fast `Report` over market, road, and tavern channels | power §5.1 |
| Mythification | Telling drift operations: condensation, inflation, moralization, attribution | records §7 |
| Competing accounts | Multiple `Record`s about one event, queried side by side | records §7.3 |
| Correction / debunking | `verified` / `exposed` record event, with its own travel delay | records §5.3, power §4 |

## Emergent religions and movements

From [information-religions.md](information-religions.md):

- **Model movements, not believers.** A named `Movement` record with claims,
  practices, leaders, per-place adherence, per-polity legal standing, a parent
  movement, and canonical/lost texts. Most movements stay small; a few grow.
- **Growth is a network process, not random recruitment.** Adherents spread
  through contact along existing carriers (roads, trade, migration, armies,
  diaspora letters, later print). Suggested prior: a few percent a year for a
  growing movement; Stark's 40%/decade is a calibrator, not a measurement.
- **Founders create the claim; organizers and successors create survival.**
  A founder's death without a succession device is a risk of schism.
- **Attractiveness follows a present injury plus a deliverable remedy**:
  pestilence to healing, dispossession to prophecy, inequality to reform.
- **Elite adoption is a political event.** Ruler motives: legitimacy, faction,
  alliance, wealth, fear, personal belief. Official membership rises faster
  than popular practice, and recorded adherence is not the same as surveyed.
- **Persecution prunes and relocates more than it erases**, and creates martyr
  narratives. Only a bureaucratic state with registries can close thousands of
  institutions at once.
- **Institutionalization produces canon, schism, and a gap between official
  doctrine and popular practice.** Keep both layers of belief.

## Concrete defaults to start from

| Quantity | Value | Where it comes from |
|---|---|---|
| Walking messenger | 20-50 km/day | transport |
| State relay (horse/ship relay) | 200-400 km/day | transport, power |
| Routine mounted messenger | 60-100 km/day | transport |
| Sailing vessel | 100-250 km/day, weather-bound | transport |
| Relay station spacing | ~15-65 km by system | transport |
| Adult literacy, premodern | ~1-10% (regional variation) | records |
| Adult literacy, 2024 | 88% globally | records |
| Decision latency | up-channel + decision + down-channel + mobilization | power |
| Absence of record | unknown, never "nothing happened" | records |

## Smallest tooling around the simulation

- A viewer "Society" group for simulation facts, using the same fact shape
  `{id, kind, class, value, depth_km, evidence}` extended with knower,
  confidence, at, provenance.
- Inspector queries: "what happened", "what was written", "who could have
  known", "what does settlement X believe", "show competing accounts",
  "what is lost or secret", "provenance of this claim".
- Event timeline and map layers for routes, settlements, beliefs, and events.
