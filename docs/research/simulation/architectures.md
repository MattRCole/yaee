# Simulation architectures

> Research note, not a specification. Computational architectures for long-running
> social and world simulations: discrete-event simulation, agent-based modeling,
> system dynamics, hybrid and multi-paradigm coupling, multi-scale and hierarchical
> refinement with selective detail, event sourcing and replay, determinism, and
> snapshots and branching. What state each keeps, how it advances time, its cost,
> its determinism, and how it fails. Figures tagged `(estimate)` or `(contested)`
> are not direct measurements. Sources are keyed `claim[1]`-`claim[43]` in the
> companion [`architectures-sources.md`](architectures-sources.md). Companion
> notes cited as `(transport note)`, `(games note)`, `(datasets note)`.

Units: agents = simulated entities; events = discrete state changes; ticks/steps =
discrete time advances; My = million years; KB/MB/GB = kilo/mega/gigabytes of
state. Wall-clock = real elapsed time. Tags `claim[n]` refer to the annotated
source list.

## 0. Summary

1. **There are three classical paradigms, and a world simulation needs all three.**
   Discrete-event simulation (DES) advances a priority queue of future events in
   timestamp order and is the right tool for sparse, irregular, event-driven change
   (a caravan robbed, a siege begun). Agent-based modeling (ABM) steps every agent
   on a fixed clock and is the right tool for heterogeneous actors whose behaviour
   emerges from interaction. System dynamics (SD) integrates stocks and flows and
   is the right tool for smooth, aggregated quantities (population, grain, wealth).
   The Agency Theorem proves every SD model has an equivalent ABM formulation, but
   not vice versa, and SD cannot reproduce the heterogeneity-driven dynamics that
   ABM produces. `claim[15] claim[16]`
2. **The cost is the agents, not the events.** DES costs O(log E) per event and
   handles millions of events cheaply. ABM costs O(A) per step and is the
   bottleneck: a 10-year run of a Chicago MRSA model took ~60 h on one thread and
   ~4 h on 128 processes x 16 threads; NetLogo fails to finish 1M agents within
   an hour; FLAME GPU does Boids in 51 ms where CPU frameworks take seconds.
   `claim[6] claim[7] claim[13]`
3. **Multi-scale is not an optimisation, it is the only way the vision works.**
   Coarse aggregates run everywhere, all the time; fine detail materialises only
   where agents are or where an important event is scheduled. Coarse state is a
   record of decisions and aggregates, not a prediction of fine state; refinement
   is forward continuation from a checkpoint. Reductions of 20x (civil violence,
   2 degrees of freedom) to 1000x (hierarchical reaction-diffusion) are reported,
   with an error budget that must be stated, not hidden. `claim[20] claim[21] claim[22] claim[24]`
4. **Event sourcing gives you branching and replay for free, at the cost of a
   growing log.** Store the append-only sequence of state changes; rebuild any
   state by replay; branch by truncating the log at a point. Snapshots every N
   events bound recovery time. The reducer must be pure: no wall clock, no random
   IDs, no live service calls, or replay diverges silently. `claim[26] claim[27] claim[31]`
5. **Determinism is a property of the engine, not a feature.** One seeded PRNG
   owned by the engine; integer time base; fixed iteration order; no map iteration.
   Verified by golden seeds paired with recorded input traces and final-state
   hashes, replayed on every platform. `claim[33] claim[34] claim[35]`
6. **Snapshots split into three kinds of state.** Persistent (authoritative facts
   the GM expects to keep), derived (recomputable: caches, LOD choices, navmeshes),
   transient (session-only). Only persistent state is snapshotted; derived state
   is rebuilt. `claim[39]`
7. **Storage, not compute, is the eventual budget.** Keep records and aggregates;
   keep fine state only where observed or inspectable; replay from checkpoints
   instead of storing every step. `claim[26] claim[27] claim[38]`

## 1. The problem

A world simulation answering causal questions across four scales (world history at
years, region at months-days, locality at days-hours, scene at minutes) cannot
run everything at scene fidelity everywhere. The vision requires levels
to run at the same time, detail to materialise around agents and important events,
and aggregates to flow up and down. The architectural question is which
computational substrate keeps that tractable, inspectable, and replayable.

The three classical paradigms (DES, ABM, SD) each commit to a different answer to
"what is the state and how does time advance". Multi-scale simulation composes
them. Event sourcing, determinism and snapshots are the infrastructure that makes
the composition inspectable and branchable. This note covers each.

The evidence base is unevenly distributed: most reported benchmarks come from
health, physics and urban domains in high-income regions (US/European models,
NYC/Chicago agents, European city lists). A world simulation covering Africa,
the Americas, Asia, Europe and Oceania must treat those numbers as ceilings and
floors from specific domains, not as universal constants, and must recalibrate
per region against the companion datasets note. `claim[6] claim[7] claim[9] claim[10]`

## 2. Discrete-event simulation (DES)

**State kept.** A model state (queues, counters, flags, resources) plus a Future
Event Set (FES, also called Future Event List, FEL): a priority queue of events
ordered by timestamp, each with a handler. Optionally a current-event list for
simultaneous events. `claim[1] claim[5]`

**How time advances.** Pop the earliest event from the FES; set the clock to its
timestamp; run its handler, which may change state and schedule new events. Repeat
until the FES is empty or a stop condition holds. Time jumps to the next event;
nothing happens between events. `claim[1] claim[5]`

```
initialize (build model, insert initial events into FES)
while (FES not empty and not done):
    e = pop earliest event from FES
    t = e.timestamp
    process e (may insert/delete events in FES)
finish (write results)
```

**Cost.** O(log E) per event for a heap-based FES, where E is the number of
pending events; O(1) state mutation per handler. DES scales to millions of events
cheaply because it does no work between events. The dominant cost is the handlers
and the event objects. `claim[1] claim[5]`

**Determinism.** Deterministic by construction if the FES tie-break is fixed
(sequence number or explicit priority) and the PRNG is seeded. SimPy is
single-threaded and deterministic: events at the same time are ordered by
priority, then simulation time, then an increasing event id (FIFO among equals).
AnyLogic serialises simultaneous events in FIFO or LIFO mode, or randomly.
`claim[2] claim[4]`

**Failure modes.**
- *Simultaneous-event ordering.* Results change when unrelated code is reordered
  unless a deterministic tie-break (sequence number, explicit priority) is used.
  Never rely on hash/set iteration order. `claim[5]`
- *Floating-point time.* Events at "the same" time drift apart after millions of
  additions (`0.1 + 0.2 != 0.3`). Use an integer time base (e.g. minutes, or
  ps/cycles) for the clock, or compare with tolerance. `claim[5]`
- *Zero-delay loops.* Handlers that schedule an event at the same time can freeze
  the clock forever. Assert progress; cap events per timestamp; watchdog on
  wall-clock. `claim[5]`
- *Shared RNG.* One random draw in component A changes every result in B. Use
  one RNG stream per component, seeded from a master seed. `claim[5]`
- *Warm-up / end-of-run bias.* Systems starting empty look better than they are;
  requests still running at the end are silently dropped. Discard warm-up; run to
  drain or measure only arrivals in the window. `claim[5]`
- *Hidden infinite capacity.* Queues that never fill remove back-pressure. Give
  every buffer a capacity and report its high-water mark. `claim[5]`

**Examples.** SimPy (Python, process-based, generator functions, shared
resources), AnyLogic (Java, hybrid DES/SD/ABM, statecharts, condition events,
engine events typed current/chosen/enabled/scheduled/pending), OMNeT++ (C++,
module-based, FES), Simula (historical, 1967). `claim[2] claim[3] claim[1] claim[4]`

**Lineage.** DES descends from Simula (1967) and the GPSS/SIMSCRIPT tradition;
the FES + timestamp-order loop has been stable since. What changed is scale
(millions of events, distributed clocks) and integration with ABM/SD. `claim[1]`

**Where it fits a world simulation.** DES is the natural substrate for the
information and decision layers: messages, reports, orders, battles, sieges,
caravans, plagues are discrete events with irregular timing. The FES is the
schedule; the clock jumps to the next event anywhere on the planet. It does not
fit smooth population growth or continuous trade flows, which want SD, nor
heterogeneous actors, which want ABM.

## 3. Agent-based modeling (ABM)

**State kept.** A set of agents, each with attributes and rules; an environment
(grid, graph, continuous space); a scheduler that activates agents. State is
disaggregated: one record per agent, not per aggregate. `claim[14] claim[15]`

**How time advances.** A fixed time step (tick). At each tick, every agent
executes its rules in a defined order, sensing the environment and other agents
and updating state. Time advances uniformly; nothing is skipped. Schedulers may
be synchronous (all agents read tick-start state, write tick-end state) or
asynchronous (agents update in place in a fixed order); the choice changes
results and must be documented. `claim[14] claim[15]`

**Cost.** O(A) per step for A agents, times the cost of each agent's rules and
its neighbourhood queries. ABM is the bottleneck of any simulation that has many
actors. Scaling levers: spatial indexing, agent sub-sampling, behavioural
simplification, aggregation into archetypes, and parallelism. `claim[6] claim[7] claim[8] claim[13] claim[43]`

Reported numbers:
- NetLogo: models with ~300,000 habitat patches and ~100,000 agents run; 64-bit
  mode is 30-40% faster for some models and slower for others. `claim[9]`
- Vahana.jl benchmark: NetLogo failed to finish 1M agents within an hour.
  `claim[13]`
- Repast HPC: a 10-year CA-MRSA run took ~60 h on one thread and ~4 h on 128
  processes x 16 threads (1350% speedup). `claim[6]`
- FLAME GPU: Boids ~51 ms vs seconds for CPU frameworks (1000x+); Schelling
  ~70 ms, 18x faster than the next framework. `claim[7]`
- BioDynaMo: up to 1.72 billion agents on one server; 159x median speedup over
  its unoptimised baseline; 2.49x less memory; 3 orders of magnitude over
  Cortex3D/NetLogo. `claim[8]`
- Repast4Py / Repast HPC: strong scaling to ~288 processes, then communication
  overhead dominates; parallel efficiency ~0.92 at 288. `claim[10] claim[11]`
- HeatBugs (Cicirelli): 1.6M agents scale well to ~10-20 processors (speedup
  14.3 at 20); 6.25k-agent runs peak at ~4.5x. `claim[11]`
- AgentTorch: scales ABMs to millions of agents (8.4M NYC) using LLM-derived
  archetypes, trading individual agency for scale. `claim[42]`
- MABS 2020: sub-sampling agents plus behavioural simplification yields up to an
  order of magnitude improvement with little predictive loss. `claim[43]`
- Cluster libraries (ACM 2025): MASS C++ fastest; FLAME and Repast HPC
  bottlenecked in the comparison. `claim[12]`

**Determinism.** Deterministic if agent activation order is fixed (not
map/set iteration), rules are pure given inputs, and the PRNG is seeded and
owned by the scheduler. ABM is where determinism most often breaks in practice,
because agent collections are unordered and rules read "current" state mid-tick.

**Failure modes.**
- *Activation order.* Updating agents in place while iterating makes results depend
  on iteration order. Use a fixed order, a snapshot of state at tick start, or
  explicit phases. `claim[35]`
- *Emergent noise mistaken for signal.* Sub-sampling and simplification change
  dynamics; some simplifications remove noise and improve prediction, others
  destroy it. Measure against the full model. `claim[43]`
- *Scale wall.* Memory and time grow with A; beyond ~10^5-10^6 agents on one
  machine you need aggregation or distribution, and distribution pays a
  communication tax. `claim[10] claim[11]`
- *LLM agents.* Expressive per-agent LLM reasoning does not scale to populations;
  archetype-based coarsening is the workable compromise, at a fidelity cost. `claim[42]`

**Examples.** NetLogo, MASON, Repast (HPC/4Py), FLAME/FLAME GPU, Mesa, Agents.jl,
Vahana.jl, BioDynaMo, MASS C++. `claim[6] claim[7] claim[8] claim[9] claim[12] claim[13]`

**Where it fits a world simulation.** ABM is the substrate for named actors whose
decisions matter: historical figures, rulers, generals, the party's light cone.
It is too expensive for the whole planet at scene fidelity, so it runs only
where materialised.

## 4. System dynamics (SD)

**State kept.** Stocks (accumulated quantities: population, grain, wealth,
knowledge), flows (rates of change between stocks), auxiliaries (policies and
intermediate calculations), and constants. State is aggregated and continuous. `claim[14]`

**How time advances.** Numerical integration of a system of (usually ordinary)
differential equations over a fixed step: stock(t+dt) = stock(t) + (inflow -
outflow)*dt. Time advances uniformly; the whole system is updated together. `claim[14]`

**Cost.** O(S) per step for S stocks and flows, independent of the number of
underlying individuals. Very cheap for aggregated quantities; the cost is in the
model-building, not the run. `claim[14]`

**Determinism.** Deterministic (given a fixed integration method and step size).
SD models tend to be deterministic where ABM is stochastic. `claim[15]`

**Strengths.** Captures feedback, accumulation, inertia, delays and non-linear
loop dominance; good for long-horizon trends; transparent feedback structure
enables steady-state and loop-dominance analysis. `claim[14] claim[18]`

**Failure modes.**
- *Homogeneity assumption.* SD treats a stock as a single well-mixed agent; it
  cannot reproduce the phase lags and heterogeneity-driven oscillations that ABM
  produces. An SD model acts as if there is one agent. `claim[16]`
- *No emergence from interaction.* SD has fixed structure; it does not generate
  behaviour from micro-level rules, only from feedback. `claim[18]`
- *Discrete events.* SD handles continuous change well and discrete events
  poorly; a war or a plague is awkward in a flow. `claim[15]`
- *Scale mismatch.* Aggregate quantities hide the individuals; when the question
  is "who retaliates and how fast", SD has no answer. `claim[14]`

**Agency Theorem.** Every well-formulated SD model has an equivalent ABM
formulation, so ABM can express anything SD can. The reverse is false. Converting
SD to ABM costs more to build and run, and adds nothing unless heterogeneity
matters. `claim[15]`

**Where it fits a world simulation.** SD is the right substrate for the coarse
level's smooth quantities: regional population, grain stocks, wealth, carrying
capacity, technology diffusion rates. It is wrong for named actors and discrete
events.

## 5. Hybrid and multi-paradigm coupling

**State kept.** A composite: SD stocks for aggregates, ABM agents for
heterogeneous actors, DES event queues for discrete events, sharing a clock and
an environment. `claim[17] claim[18]`

**How time advances.** A shared scheduler drives all three: SD integrates on its
step, ABM ticks on its step, DES pops events on its clock; the master clock
advances to the next of (next SD step, next ABM tick, next DES event). `claim[3] claim[17]`

**Coupling patterns.**
- SD sets exogenous conditions for ABM (prices, climate, aggregate demand);
  ABM feeds micro-data back to validate or replace SD structure. `claim[17] claim[18]`
- DES events trigger ABM state changes and SD flow changes; ABM/SD updates
  schedule DES events (a threshold crossed becomes an event). `claim[3]`
- Mean-field: an agent that reacts to a population-wide aggregate sits in a
  regime where a scalar surrogate reproduces the observable with error vanishing
  as N^-1/2; an agent reacting to neighbours sits in a regime where the error
  is O(1) or grows. `claim[24]`

**Time-step alignment.** The three substrates need not share a step. The master
clock advances to the earliest of the next SD step, next ABM tick, or next DES
event; between events the ABM and SD hold their state constant (zero-order hold)
and DES does nothing. Cross-paradigm state must have one authoritative owner per
quantity (either the SD stock or the ABM aggregate, never both) to avoid drift.
`claim[3] claim[17]`

**Failure modes.** Coupling adds interfaces to keep consistent: time-step
alignment (the ABM tick and the SD step and the DES event may not coincide),
state duplication (an aggregate that both SD and ABM maintain must agree, or one
must be authoritative), and feedback loops that cross paradigms and become
unstable. `claim[17] claim[18]`

**Where it fits a world simulation.** This is the realistic architecture: SD for
coarse aggregates, ABM for named actors, DES for events, all sharing one clock
and one journal. The vision's "scales coexist" rule is a hybrid system.

## 6. Multi-scale and hierarchical refinement

This is the load-bearing section for the vision. The hard problem: a coarse
decision made from a coarse view must not be absurd once the world is viewed
finely. `claim[19] claim[21]`

**State kept.** Coarse state everywhere (aggregates, decisions, records) plus
fine state only where materialised (agents, settlements, the light cone, an
event's causal path). A refinement map: coarse cell -> optional fine patch.
Boundary conditions flow down; updated totals flow up. `claim[19] claim[21]`

**How time advances.** Each level runs on its own step, derived from the speed of
information travel, not a fixed calendar: a region steps at roughly the time news
takes to cross it. Fine and coarse levels run at the same time; the coarse
level schedules events along causal paths and refines ahead of them under a
budget. (transport note) `claim[21]`

**Cost.** Coarse is cheap (O(cells) per step, cells << agents). Fine is
expensive (O(agents in patch)). The win is that fine runs only where needed.
Reported reductions:
- Civil violence ABM coarse-grained to 2 degrees of freedom: ~20x speedup. `claim[20]`
- Hierarchical reaction-diffusion: up to 3 orders of magnitude. `claim[22]`
- MuMMI multiscale (continuum / coarse-grained / all-atom): automated
  pairwise coupling via ML, scales to large ensembles. `claim[23]`
- Dynamic LOD for urban ABM: per-agent detail adapts at runtime to user focus
  and events. `claim[21]`
- Mesoscopic intermediate level: smoother transition, computational savings at
  small consistency loss. `claim[25]`
- MABS 2020: sub-sampling + behavioural simplification up to 10x. `claim[43]`

**Coarse-graining methods.** Aggregation (sum/average agents into cells),
homogenization (derive effective equations for the coarse field), and intermediate
mesoscopic levels that sit between micro and macro and smooth the resolution
change. Equation-free / coarse projective integration lifts coarse state to fine,
runs fine briefly, then projects back. The choice trades fidelity against speed
and must be validated against the full model. `claim[20] claim[22] claim[25] claim[24]`

**Determinism.** Each level must be deterministic on its own, and the
refinement boundary must be deterministic: the same coarse state plus the same
seed must materialise the same fine patch. Refinement is forward continuation
from a checkpoint, never a re-derivation of the past. `claim[21] claim[33]`

**The refinement contract (from the vision).**
- Coarse is a record of decisions and aggregates, not a prediction of fine
  state. Coarse agents act on coarse beliefs with imperfect information. `claim[21]`
- Coarse quantities are postulated requirements on the fine simulation:
  Record (commitment), Estimate (revisable, with uncertainty), Event (explicit
  revision outside range, with cause). `claim[21]`
- Resources are the same field at both levels: fine potential = coarse potential
  plus higher bands, so refinement adds detail instead of reversing verdicts.
  Values near a threshold are marginal, with hysteresis. `claim[21]`
- Conservation at the boundary: refinement pushes aggregates down; un-refinement
  aggregates back and propagates the delta. `claim[21]`
- Surprise budget: revisions of estimates are limited per materialised area. `claim[21]`
- Branching is a pressure valve: fork at a checkpoint or discovery. `claim[21]`

**Coarse-graining error.** The surrogate error depends on interaction order and
memory: global aggregates give N^-1/2 error (mean-field); community/graph
structure gives an O(1) floor; long memory needs a kernel. Coarse-graining
commutes with dynamics only in special cases; the commutation defect is the
one-step quantity that drives the surrogate error. `claim[24]`

**Failure modes.**
- *Coarse is a prediction.* If coarse state predicts fine state, refinement
  becomes a slot machine and every observation is a disappointment. Coarse must
  be a requirement, not a forecast. `claim[21]`
- *Re-deriving the past.* Refinement that re-derives history instead of
  continuing forward invalidates records. `claim[21]`
- *Hidden error.* A systematic "everything looked good until observed closely"
  pattern is a model bug, not realism. Disappointment must be rare enough to be
  a plot point. `claim[21]`
- *Unbounded refinement.* Without a budget, important events refine the whole
  planet. The surprise budget and the event-refinement budget must be stated. `claim[21]`
- *Inconsistent coarse/fine.* If the fine patch disagrees with the coarse record
  and no revision is journaled, the GM cannot trust either. `claim[21]`

**Examples.** MuMMI (molecular, 3 scales, ML coupling), hierarchical RDME
(chemistry, 3 orders), civil-violence reduction (social, 20x), dynamic LOD
(urban ABM), mesoscopic levels (AAMAS 2013), coarse-graining of SES ABMs
(Frontiers 2022). `claim[20] claim[21] claim[22] claim[23] claim[24] claim[25]`

**Where it fits a world simulation.** This section is the vision's spine. The
coarse level is the planet running at yearly resolution in SD/DES; fine patches
are ABM/DES materialising around agents and important events; the refinement
contract is the interface between them.

## 7. Event sourcing and replay

**State kept.** An append-only, immutable log of events (state changes), each
with a timestamp/version and payload. The current state is a projection of the
log, not stored independently. Optionally snapshots. `claim[26] claim[27]`

**How time advances.** Events are appended in order. To get state at time T,
replay events up to T from a blank (or snapshot) state. To advance, append. `claim[26] claim[28]`

**Cost.** Append is O(1) amortised. Recovery is O(events since last snapshot);
with snapshots every N events, O(N). Storage grows with the number of events
unless compacted (which changes the log and breaks replay of the original). `claim[26] claim[27] claim[29]`

**Determinism contract.** The reducer must be pure: same history -> same state on
every machine. No wall clock, no random IDs, no live service calls, no mutable
config reads during application. Timestamps that matter to logic belong in the
event, written when the decision was made. `claim[31]`

**Projections and upcasters.** State is never stored as truth; read models
(projections) are rebuilt from the log and may be dropped and regenerated. Events
are immutable, so a change in meaning requires a new event type or an upcaster
that translates old events to the new schema on read; editing stored events breaks
replay. Compaction (rewriting the log to a smaller equivalent) is a new log, not
an edit. `claim[26] claim[29]`

**Branching.** Martin Fowler's temporal query: replay up to a point, then append
a different event, producing a new timeline. Branching is a first-class
operation: truncate the log at a point and append. `claim[26]`

**Snapshots.** A snapshot stores derived state at a known event version. Load =
latest snapshot + replay events after it. Snapshots are an optimisation, never
the source of truth; they can be regenerated from the log. `claim[27] claim[29] claim[30]`

**Failure modes.**
- *Long recovery.* Without snapshots, a million-event log replays slowly. Snapshot
  every N events; tune N for storage vs recovery time. `claim[27]`
- *Snapshot drift.* A snapshot computed by old reducer code is invalid after the
  reducer changes. Version the snapshot schema and the reducer version; fall back
  to full replay. `claim[29]`
- *Reducer impurity.* A reducer reading "now" gives different answers when
  replayed later; the divergence is invisible until someone compares. `claim[31]`
- *Distributed logs.* Causally consistent snapshots across communicating entities
  are non-trivial; global total order makes it easy, per-entity logs need
  dependency tracking. `claim[30]`
- *Schema evolution.* Events are immutable; changing meaning requires new event
  types or upcasters, not edits. `claim[26]`

**Examples.** Martin Fowler's pattern; Akka persistence (snapshots every N
events, stash commands during snapshot); Chronicle state reconstruction;
Temporal workflows (DOOM as durable execution, continue-as-new with compact
snapshot, reset to rewind); DES + event sourcing (Simutools 2014); Axiom engine
(rewind, fork, inspect anywhere); bevy_agent_replay (branch, restore_tick). `claim[26] claim[28] claim[29] claim[32] claim[33] claim[38] claim[41]`

**Where it fits a world simulation.** Event sourcing is the vision's journal:
truth layer = event log; records and tellings are projections; branching is the
GM's pressure valve; forced rectification is a replay with modified events. The
vision's "snapshot plus journal replay" and "storage is the eventual budget"
rules are event-sourcing rules.

## 8. Determinism

**Definition.** Given the same seed, config and inputs, the simulation produces
the same state byte-for-byte on one architecture. ARM and AMD may differ due to
floating-point rounding; that is accepted. `claim[33] claim[34]`

**Mechanisms.**
- One seeded PRNG owned by the engine; no entity constructs its own Random; no
  clock seeding. `claim[35]`
- One RNG stream per component, seeded from a master seed, so adding a draw in
  one component does not shift others. `claim[5]`
- Integer time base; fixed iteration order; insertion-ordered maps, never bare
  hash maps. `claim[5] claim[37]`
- Fixed-point or integer arithmetic for anything that must agree bit-for-bit
  across runs; floating point is acceptable for derived/visual quantities where
  small differences are harmless. `claim[34] claim[37]`
- Collections folded in a fixed, written-down order (entities by id, pickups by
  position) so two identical states hash identically. `claim[34] claim[35]`
- Rendering and audio are observers of state; headless, offscreen and windowed
  runs compute the same simulation. `claim[37]`
- Input captured once per frame into an immutable command; recorded by tick, not
  by render frame. `claim[36]`

**Verification.** Golden seeds paired with recorded input traces and recorded
final hashes; replay on every platform and check the number matches. A second
run that diverges parts at the first differing line. Save/load mid-run must land
on the same final hash as an uninterrupted run. `claim[34] claim[35]`

**Failure modes.** See DES failure modes (simultaneous ordering, float time, zero
delay, shared RNG, hidden capacity). Plus: cross-platform float differences,
map iteration order, and non-deterministic concurrency. `claim[5] claim[33]`

**Where it fits a world simulation.** The vision requires determinism: seeded,
snapshot plus journal replay, same bytes on one architecture. This is the
contract that makes branching, forced rectification and causal replay possible.

## 9. Snapshots and branching

**State kinds (game-dev save systems).** `claim[39]`
- *Persistent:* authoritative facts the GM expects to keep (world state, records,
  decisions, overrides). Snapshotted.
- *Derived:* reconstructable (caches, spatial indices, LOD choices, navmeshes).
  Recomputed on load; never snapshotted as truth.
- *Transient:* session-only (particles, input buffers, sockets). Discarded.

**Snapshot mechanics.** `claim[27] claim[29] claim[30] claim[32] claim[38]`
- Immutable copy of persistent state, taken while mutation is paused (or
  copy-on-write) to avoid torn reads.
- Stores the event-log version it was computed at, so replay resumes at exactly
  the next event.
- Versioned by schema and reducer version; invalid snapshots fall back to full
  replay.
- Disposable: if missing or stale, rebuild from the log.

**Branching.** `claim[26] claim[38] claim[41]`
- Fork = copy a save with its journal truncated at a point: an alternate
  timeline.
- Rewind = drop events after turn N and rebuild derived views to turn-N state
  in one transaction.
- Inspect anywhere = materialise state at any past turn without mutating the save.
- Branch is the pressure valve for forced rectification after observation.

**Examples.** DOOM on Temporal (continue-as-new carries a compact snapshot;
reset rewinds) `claim[33]`; Dwarf Fortress (Legends, XML dump, culling
unimportant dead figures to "an unknown creature") `claim[40]`; Axiom engine
(rewind, fork, inspect anywhere) `claim[41]`; bevy_agent_replay (branch,
restore_tick) `claim[38]`.

**Where it fits a world simulation.** The GM is the operator: generate, run,
pause, step, bake, branch, override, export. Branching at a checkpoint or
discovery, and forced rectification's "apply in place vs branch" rule, are
snapshot/branch operations on an event-sourced log.

## 10. Cost, memory and performance

| Substrate | Cost per advance | Memory | Scale ceiling (reported) |
|---|---|---|---|
| DES | O(log E) per event | O(E + state) | millions of events cheaply `claim[1] claim[5]` |
| SD | O(S) per step | O(S) | thousands of stocks cheaply `claim[14]` |
| ABM | O(A) per step | O(A) | ~10^5-10^6 per machine; 1.72B on one optimised server `claim[8] claim[10]` |
| Multi-scale | coarse O(cells) + fine O(agents in patch) | coarse everywhere + fine where materialised | planet-wide coarse + local fine `claim[20] claim[21]` |
| Event sourcing | O(1) append; O(N) recovery | O(events) growing | bounded by snapshots `claim[26] claim[27]` |

Key reported numbers: `claim[6] claim[7] claim[8] claim[9] claim[10] claim[11] claim[13] claim[20] claim[22] claim[43]`
- 10-year CA-MRSA run: 60 h single thread -> 4 h on 128 processes x 16 threads (1350%). `claim[6]`
- FLAME GPU Boids: 51 ms; 1000x over CPU frameworks. `claim[7]`
- BioDynaMo: 1.72B agents, one server; 159x median speedup; 2.49x less memory. `claim[8]`
- Civil-violence coarse-graining: ~20x. `claim[20]`
- Hierarchical RDME: up to 1000x. `claim[22]`
- Sub-sampling + simplification: up to 10x. `claim[43]`
- NetLogo: 300k patches / 100k agents; 64-bit 30-40% faster for some models. `claim[9]`
- Strong scaling to ~288 processes, then communication dominates. `claim[10] claim[11]`

**The storage budget (vision).** Compute can be spent freely; memory and disk
cannot. Keep records and aggregates; keep fine state only where observed or
inspectable; replay from checkpoints instead of storing every step. This is the
event-sourcing + snapshot discipline. `claim[37]`

**Regional and temporal scope of the evidence.** The benchmarks above are drawn
from specific domains and regions (US health ABMs, European urban models,
physics/chemistry multiscale). They establish orders of magnitude, not universal
constants. For a planet-wide simulation whose users span every region, treat them
as calibration anchors and re-measure per domain; the companion datasets note
covers regional data quality and gaps. `(datasets note)`

## 11. What matters for a simulation

### Mechanisms worth modeling

1. **A hybrid substrate.** SD for coarse aggregates (population, grain, wealth),
   ABM for named actors (rulers, the party's light cone), DES for discrete events
   (messages, battles, caravans), on one shared clock and one journal. `claim[14] claim[15] claim[17]`
2. **Multi-scale with coarse aggregates + selective refinement.** Coarse runs
   everywhere all the time; fine materialises around agents and important events;
   refinement is forward continuation from a checkpoint; coarse is a requirement,
   not a prediction. `claim[20] claim[21]`
3. **Event-sourced journal as the truth layer.** Append-only log of state changes;
   records and tellings are projections; branching by truncation; forced
   rectification as replay with modified events. `claim[26]`
4. **Determinism as an engine contract.** One seeded PRNG, integer time, fixed
   iteration order, golden-seed verification. `claim[33] claim[34] claim[35]`
5. **Snapshots by state kind.** Persist authoritative facts; recompute derived;
   discard transient. Snapshot every N events with versioned schema. `claim[29] claim[39]`
6. **Error budget per level.** Each level declares what it may get wrong; coarse
   estimates carry uncertainty; disappointment is rare and journaled. `claim[21]`
7. **Conservation at the boundary.** Aggregates push down and up with deltas. `claim[21]`
8. **Surprise budget.** Revisions of estimates limited per materialised area. `claim[21]`
9. **Branching as pressure valve.** Fork at checkpoint or discovery; apply in
   place only before observation. `claim[21] claim[37]`

### Mapping to the vision's levels

| Vision level | Space / time | Substrate | Notes |
|---|---|---|---|
| World history | planet / years-months | SD + DES | Coarse aggregates everywhere; events scheduled on the FES |
| Region | hundreds km / months-days | SD + DES | Regional stocks; trade and politics as events |
| Locality | tens km / days-hours | ABM + DES | Materialised settlements, named actors |
| Scene | a place / minutes | ABM + DES | Party light cone; high fidelity |

The step at each level follows the speed of information travel (transport note),
not a fixed calendar; technology that speeds information changes the step. `claim[21]`

### What to simplify

- Use **coarse aggregates (SD) for everything not named**; promote to ABM only
  where agents or events demand it. `claim[14] claim[20]`
- Use **a few canonical levels** (world/region/locality/scene) with declared
  steps and error budgets, not a continuum. `claim[21]`
- Use **sub-sampling and archetypes** for large populations, measuring against the
  full model. `claim[42] claim[43]`
- Use **snapshots every N events** and replay; never store every step. `claim[27]`
- Use **integer time** and fixed iteration order; keep RNG streams separate. `claim[5]`
- Use **mean-field surrogates** where interaction is global (error N^-1/2);
  resolve community/graph structure only where it matters. `claim[24]`

### What to ignore (for this purpose)

- Full physics/continuous fields unless a mechanism needs them.
- Per-agent LLM reasoning at population scale; use archetypes. `claim[42]`
- Distributed HPC unless single-machine ceilings are hit; pay the communication
  tax only when needed. `claim[10] claim[11]`
- Exact floating-point cross-architecture reproducibility (accepted difference). `claim[33]`
- Storing derived state in snapshots (recompute it). `claim[39]`

### Concrete numbers / priors

- DES: O(log E) per event; integer time base; FIFO tie-break. `claim[1] claim[5]`
- ABM: O(A) per step; ~10^5-10^6 agents per machine; 1.72B on one optimised
  server. `claim[8] claim[10]`
- SD: O(S) per step; deterministic. `claim[14]`
- Coarse-graining speedups: ~20x (civil violence), up to 1000x (hierarchical RDME),
  up to 10x (sub-sampling). `claim[20] claim[22] claim[43]`
- Strong scaling ceiling: ~288 processes before communication dominates. `claim[10] claim[11]`
- 10-year CA-MRSA run: 60 h -> 4 h on 128 processes x 16 threads. `claim[6]`
- FLAME GPU Boids: 51 ms. `claim[7]`
- BioDynaMo memory: 2.49x less than baseline. `claim[8]`
- Mean-field error: N^-1/2 for global aggregates; O(1) floor for community/graph. `claim[24]`
- Snapshot recovery: O(N) where N = events since last snapshot. `claim[27]`

## 12. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:

- `discrete-event-simulation.md` - FES/FEL, event scheduling, time advance,
  simultaneous events, condition events, process vs event world views.
- `agent-based-modeling.md` - scheduler, activation order, spatial indexing,
  scaling, distribution, archetype coarsening.
- `system-dynamics.md` - stocks, flows, feedback, integration, loop dominance,
  SD-vs-ABM Agency Theorem.
- `hybrid-coupling.md` - shared clocks, time-step alignment, state authority,
  mean-field coupling.
- `multi-scale-refinement.md` - coarse-graining, LOD, error budgets, conservation,
  surprise budgets, refinement contract.
- `event-sourcing.md` - append-only logs, projections, temporal queries,
  branching, reducer purity.
- `determinism.md` - seeded PRNG, integer time, iteration order, golden seeds,
  cross-platform limits.
- `snapshots-and-branching.md` - persistent/derived/transient state, snapshot
  mechanics, fork, rewind, inspect.
- `performance-and-cost.md` - agent counts, memory, scaling ceilings, sub-sampling,
  GPU acceleration.

The note currently covers all of these in one pass; split out a sub-note when it
needs more depth.