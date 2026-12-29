# Simulation design principles

These are the guiding principles for how the simulation module grows. They are
not a task list and not a contract: the normative behavior of each feature
lives in the `*-contract.md` documents. They record how we resolve tradeoffs
while the simulation is still being built.

## 1. The world is shared state

- Mechanisms may read and write each other's state. A deep simulation needs
  cross-system coupling: ecology changes game and forest, resources change
  population, population changes ecology, news changes beliefs, and beliefs
  change decisions. Keep that state in the engine's canonical world state and
  let mechanisms interact with it directly.
- Do not build walls between mechanisms to protect state. We take the **audit
  route** over encapsulation: anyone may touch shared state when the behavior
  calls for it, and the system writes down who touched what and why.
- Keep ownership explicit where it matters. A shared quantity (for example a
  cell's wild game or forest) should live once, in the place that represents
  it, instead of being duplicated per settlement by accident. Social structure
  and relationships belong in the open-vocabulary entity, relation, and belief
  stores so they can grow without a new top-level field every time.

## 2. Every write leaves a receipt

- Every change to shared state must be attributable to its actor or mechanism,
  time, target, before/after values (or a delta), cause or contributors, and
  reason. The journal, snapshots, a belief's provenance and accounts, and
  records are the audit surface.
- Discrete, meaningful changes become `Event`s. Continuous per-step changes
  (growth, stock accumulation, ecological regeneration) must also be
  inspectable and attributable even if they are not one event per settlement
  per step. There must be no silent writes to shared state.
- Multiple causes are recorded as multiple causes (`Contributors`), not
  collapsed into one stale pointer. A cause refers to what actually triggered
  the change now, not to an event from an arbitrarily earlier step.
- Truth, record, and belief stay distinct. Beliefs may be stale, wrong, or
  mythic, but every change to one (arrival, observation, decay, falsification,
  GM set) is recorded with provenance. A belief that never changes again
  because nothing can contradict or age it is a missing mechanism, not a
  stable belief.
- Snapshots are state, the journal is truth, records are what was written
  down, and beliefs are what someone holds. Never let one silently stand in for
  another.

## 3. Observability is non-negotiable

- Every fact must be queryable by what, where, and why: truth versus record
  versus belief, event causes and consequences, belief provenance and accounts,
  relation intervals, and which inputs a substrate used. Missing information is
  reported as an explicit gap, never invented.
- Queryability is part of the product, not only a debugging aid: the GM and
  later fine levels will ask these questions while playing.
- As mechanisms are added, queries and diagnostics grow with them. A mechanism
  is not integrated until its writes and effects can be seen and explained.
  Add development-time summaries when an artifact grows too large to inspect by
  eye.

## 4. Noisy loops get consequences, not automatic bans

- A persistent or noisy loop is not automatically a defect. Real systems are
  full of loops; they usually end or stay bounded because of pushback: cost,
  risk, retaliation, depletion, memory, social consequences, alternative
  options, or exit (leaving, dying, changing behavior).
- When a loop persists that should not, the first response is to add the
  missing reason, consequence, or exit, not to gate the mechanism off or tune
  its parameter until it disappears. Tuning sets the strength of consequences
  once the feedback exists; it does not replace the feedback.
- Some loops are not worth modelling yet. Leave them alone. Specifically:
  zero-loot raids are intentionally left as a noisy loop for now; do not add a
  static guard just to silence them.
- Distinguish three different things:
  1. **Dynamics**: a loop with real causes and consequences that may look
     noisy. Accept it or weight its consequences later.
  2. **Missing mechanism**: a loop persists because the world has no
     pushback or exit yet. Add the consequence when the mechanism is built.
  3. **Audit defect**: a loop repeats because state is never cleared (for
     example a belief that never expires) or a cause is misattributed. Fix the
     state semantics or the audit; this is correctness, not tuning.
- Also distinguish an inert feature (it never fires in realistic runs because
  its preconditions cannot be met) from a noisy loop. Inert is an integration
  or reachability problem.
- Prefer a messy, explained, observable simulation to one flattened early.
  Do not spend build time smoothing away emergent weirdness.

## 5. Complexity is the point; incidental complexity is not

- Complexity from interacting mechanisms and shared state is what produces
  emergence. It will grow, and code boundaries will blur; plan for that rather
  than fighting it.
- Avoid complexity that buys nothing: duplicate sources of truth, unrecorded
  writes, state only one mechanism can see, contracts that drift from code,
  and artifact format churn for social state that ordinary open-vocabulary
  stores could carry.
- Prefer putting new social state in entities, relations, beliefs, and events
  over adding a new settlement field and artifact format version for every
  feature. Use typed fields when a property is truly core and universally
  read.

## 6. Build the whole pie before polishing a slice

- During the build phase, get semi-solid mechanisms in and working together
  before calibrating one mechanism to realism. "Semi-solid" means mechanically
  correct, reachable, deterministic, and integrated, not tuned or pretty.
- Integration early is how seams are found. A feature that never fires under
  realistic defaults is not integrated. A mechanism that returns plausible
  numbers but cannot be reached by the rest of the simulation is incomplete.
- Fix local semantic breaks that later mechanisms would build on (misattributed
  causes, missing audit, a mechanism acting on the wrong resource), but defer
  calibration, balance passes, extra validation hardening, and documentation
  cleanup until the mechanism set is assembled.
- Calibration is a later stage: assemble the mechanisms, run measured
  histories, inspect what actually happens, then tune the weights of real
  consequences. Keep mechanisms independently disableable so they can be
  isolated during that stage.

## 7. The non-negotiables

1. **Determinism**: the same world, configuration, and command sequence give
   the same artifact bytes on one CPU architecture.
2. **Distinct layers**: truth, record, and belief stay separate, and a belief
   never silently becomes truth.
3. **Audit**: every write to shared state is attributable (who, when, what,
   why), and multi-cause events carry all their causes.
4. **Queryability**: every fact can be asked for by what, where, and why;
   gaps are explicit.
5. **Shared state**: mechanisms get receipts, not ownership walls.
6. **Noisy loops**: consequences and exits come before tuning; zero-loot raids
   are left as they are for now.
7. **Integration first**: features are reachable and working together before
   they are calibrated.
