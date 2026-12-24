# Belief and decision models

> Research note, not a specification. Computational models of belief, knowledge, and
> decision-making in social simulations: Bayesian updating, BDI and logical belief
> revision, epistemic/multi-agent knowledge, rumor and information diffusion, opinion
> dynamics, bounded rationality, and trust/source credibility. How each represents state,
> how it updates, its strengths, limits, and cost, and how agents can act on what they
> believe rather than on the truth. Figures tagged `(estimate)` or `(contested)` are not
> direct measurements. Sources are keyed `claim[1]`-`claim[42]` in the companion
> [`belief-and-decision-models-sources.md`](belief-and-decision-models-sources.md).
> Companion notes cited as `(transport note)`, `(architectures note)`, `(records note)`,
> `(religions note)`, `(power note)`.

Units: agents = simulated entities; beliefs = propositions or probability distributions
over possible states; probability in [0,1]; utility in arbitrary units; ticks/steps =
discrete time advances; My = million years. Cost is in operations per agent per step unless
stated. Tags `claim[n]` refer to the annotated source list.

## 0. Summary

1. **Agents act on beliefs, not on the truth.** The vision's core loop is
   observation -> belief -> decision -> action -> world -> record -> telling -> myth ->
   belief. A simulation that lets agents see the truth is not modelling belief at all;
   it is modelling omniscience. Every model in this note is a way of keeping an agent's
   informational state separate from the world state, and of making decisions a function
   of the former. `claim[4] claim[9]`
2. **There is no single "belief model"; there are at least seven families, and they
   compose.** Bayesian updating handles uncertain evidence; logical belief revision
   (BDI and AGM) handles beliefs and plans; epistemic logic handles multi-agent knowledge
   and common knowledge; diffusion models handle spread of a claim through a population;
   opinion dynamics handles convergence/divergence of continuous opinions; bounded
   rationality handles *how much* computation an agent spends; trust handles *whose*
   evidence counts. A world simulation needs pieces of all seven.
   `claim[1] claim[4] claim[9] claim[15] claim[22] claim[30] claim[35] claim[36] claim[37]`
3. **Bayesian updating is the right default for uncertain, quantitative beliefs.**
   State is a probability distribution (or a set of weighted hypotheses); update is
   Bayes' rule; it is optimal under its assumptions and degrades gracefully when they
   fail. Its cost is O(hypotheses * evidence) per agent per update, which is the
   reason it must be bounded in practice. `claim[12] claim[13]`
4. **Logical belief revision (AGM) is the right tool for symbolic, deductive beliefs.**
   It specifies minimal change to a belief set when new information arrives, with
   rationality postulates; foundational variants keep dependency links so that
   retracting a premise retracts its consequences. Query answering is in the second
   level of the polynomial hierarchy and revision can blow up representation size
   exponentially. `claim[4] claim[5] claim[7] claim[8]`
5. **Multi-agent epistemic models give you common knowledge, which is rare and
   powerful.** Common knowledge of an event is not "everyone knows it"; it is an
   infinite tower of "everyone knows that everyone knows...". It is required for
   coordination, and its absence explains why agents miscoordinate even when everyone
   privately knows the same fact. Model checking epistemic properties is PSPACE-complete
   in the worst case. `claim[9] claim[10] claim[11]`
6. **Diffusion models (SIR-like, independent cascade, threshold) describe how a claim
   travels, not whether it is true.** A rumor can cascade to the whole population on
   the basis of two early adopters' choices; cascades are fragile and can be flipped by
   releasing public information. `claim[15] claim[16] claim[18]`
7. **Opinion dynamics predicts whether a population converges or fragments.** Linear
   averaging (DeGroot) converges to a weighted consensus when the influence graph is
   aperiodic and strongly connected; bounded confidence
   (Hegselmann-Krause) can produce persistent clusters; the voter model clusters in
   low-dimensional or recurrent settings and coexists in 3+ dimensions. `claim[22] claim[23] claim[25] claim[27]`
8. **Bounded rationality is not a bug to remove; it is the mechanism.** Simon's
   satisficing, epsilon-optimization, and fast-and-frugal heuristics are what make
   large populations tractable and are also what produce the systematic biases (anchoring,
   availability, representativeness) that make a world feel inhabited. `claim[30] claim[31] claim[32] claim[33]`
9. **Trust is a belief about a source, and it is the filter through which all other
   beliefs enter.** Source credibility (expertise x trustworthiness) weights evidence;
   trust networks determine who can make whom believe what; merging many sources is a
   social-choice problem with majority vs arbitration. `claim[35] claim[36] claim[37] claim[39]`
10. **Cost is dominated by per-agent belief state, not by the world.** A Bayesian
    agent with 100 hypotheses costs 100x a boolean-belief agent. At planet scale only
    coarse agents (aggregates, factions, settlements) can carry rich beliefs; named
    actors in the light cone can carry more. `claim[6] claim[8] claim[11]`
11. **Belief mutates as it travels.** Retelling is not copying: serial reproduction
    shortens, domesticates, and moralises a story, and oral traditions can preserve
    real events for millennia while reshaping their details. A simulation that copies
    beliefs verbatim is modelling a photocopier, not a telling. `(records note)`
12. **Trust is institutional as well as interpersonal.** In-group/out-group boundaries,
    generalized vs particularized trust, and high/low-trust societies change what
    testimony is accepted; divination, oracles, scripture, and canon act as trust
    anchors that entire communities share. `claim[35] claim[37]` `(records note) (religions note)`

## 1. The problem

The vision requires that *truth, record, and telling are distinct*: what happened, what
was written down, and what is told today are three different things, and agents act on
their beliefs, not on the truth. A generated history is only causally legible if a
decision can be traced back to the (possibly wrong) information the decider held, the
source they trusted, and the reasoning they could afford. `claim[4] claim[9]`

This note is about the machinery that sits between "information arrives" and "agent
acts": how an agent represents what it believes, how that representation changes when
new evidence or testimony arrives, how several agents' beliefs interact, and how an
agent's limited cognition shapes the result. It is the belief half of the loop

    observation -> belief -> decision -> action -> world
        -> record -> telling -> myth -> belief

and it must remain distinct from the transport half (how information moves) and the
record half (what was written). `claim[4] claim[9]` (transport note) (records note)

Belief is also not uniform across a world. A village elder, a temple scribe, a
merchant guild, and a nomad band hold different beliefs at different granularities, and
the same claim is trusted differently in a high-trust and a low-trust society. The
models below are the mechanisms; the cultural parameters that set them are in
section 11. `(records note) (religions note)`

## 2. Model families at a glance

| Family | State | Update rule | Strengths | Limits | Cost |
|---|---|---|---|---|---|
| Bayesian | Probability distribution over hypotheses | Bayes' rule (likelihood x prior) | Optimal under assumptions; handles noisy evidence | Assumes conditional independence; can be expensive | O(H * E) per agent per update |
| BDI | Beliefs, desires, intentions + plan library | Interpreter loop: options -> deliberate -> update intentions -> execute | Separates deliberation from execution; handles plans | No learning built in; no multi-agent interaction; no lookahead | O(plans) per agent per tick |
| AGM belief revision | Deductively closed set of formulae (or base) | Revision/contraction operators satisfying rationality postulates | Minimal change; formal guarantees | Complexity (2nd level PH); representational blow-up | O(poly to exponential) per revision |
| Epistemic logic | Kripke model: worlds + accessibility relations | Modal operators K, B; public/private announcements | Common knowledge; multi-agent reasoning | PSPACE-complete model checking; combinatorial world sets | Exponential in agents/worlds |
| Diffusion (SIR/IC/threshold) | Compartment (S/I/R) or activated/inactive per node | Rate equations or per-edge transmission probabilities | Population-level spread; simple calibration | Describes spread, not truth or belief content | O(edges) per step |
| Opinion dynamics | Real-valued opinion in [0,1] (or vector) | Averaging / bounded confidence / voter rule | Convergence/fragmentation predictions | Homogeneous agents; no content | O(edges) per step |
| Bounded rationality | Whatever the agent can compute | Satisficing, heuristics, epsilon-optimization | Tractability; produces human-like bias | Not "optimal"; heuristic-specific | Bounded by construction |
| Trust | Per-source credibility / trust value | Weighted evidence; network propagation | Filters evidence by source | Hard to calibrate; circular (trust affects belief affects trust) | O(sources) per agent |

## 3. Bayesian belief update

**State.** An agent's belief is a probability distribution P(H) over a set of
hypotheses H (discrete) or a density over a continuous parameter. A special case is a
single "most likely" hypothesis with a confidence, which is the degenerate form most
simulations actually use. `claim[12] claim[13]`

**Update rule.** On observing evidence E, replace P(H) with

    P(H | E) = P(E | H) * P(H) / P(E)

where P(E | H) is the likelihood (how probable the evidence is if H is true) and P(E)
is the normalising constant sum_H P(E | H) P(H). This is Bayes' rule. For a sequence
of independent observations the posterior becomes the new prior, so belief accumulates
monotonically in information. `claim[12] claim[13]`

**Multi-hypothesis / Bayesian networks.** When hypotheses are not independent, the
state is a joint distribution factored as a directed acyclic graph (a Bayesian network);
update is belief propagation, passing messages between nodes. Exact inference is
#P-hard in general; simulations use approximate propagation (sampling, variational
methods) or simply assume conditional independence. `claim[14]`

**Strengths.** Bayes' rule is the unique update that is coherent (satisfies the
probability axioms) and is optimal in the sense that no other rule extracts more
information from the same evidence, under the model's assumptions. It degrades
gracefully: a wrong likelihood model still produces a well-defined posterior, and the
error shows up as over/under-confidence rather than as inconsistency. `claim[12] claim[13]`

**Limits.** The assumptions are the killer: the hypothesis set must be exhaustive and
mutually exclusive, the likelihood P(E | H) must be known, and observations must be
conditionally independent given H. None of these holds for "is the neighbouring lord
hostile?" Real agents do not have likelihood tables; they have stories. Bayesian
updating also cannot represent "I believe A and B but not their conjunction" or other
logical structure; for that use AGM revision. `claim[4] claim[12]`

**Cost.** O(|H| * |E|) per agent per update for a flat hypothesis set; exponential in
the worst case for exact inference on a Bayesian network. At planet scale this means
Bayesian belief is affordable only for coarse agents (factions, settlements, named
NPCs) and only with small hypothesis sets (a handful of options, not thousands).
`claim[6] claim[14]`

**Forgetting and decay.** A pure Bayesian never forgets: the posterior of N years ago
is folded into the prior. Real beliefs decay. Model forgetting as a decay of the
likelihood toward the prior (or toward a base rate) at a rate keyed to the belief's
age and to how often it is rehearsed, and as a drop in confidence when the source is
no longer encountered. A record that is not re-read, a telling that is not repeated,
and a rumour that is not heard all fade; this is what makes old myths malleable.
`(records note)`

**Priors as culture.** The prior P(H) is where culture enters a Bayesian agent: a
population's base rate for "strangers are hostile" or "the harvest will fail" is not
0.5, it is a learned, regionally varying quantity carried by records, tellings, and
institutional memory. Calibrate priors from the world's history rather than from a
uniform distribution, or every population starts identical. `(records note) (religions note)`

**Example with numbers.** The information-cascade urn experiment: Urn A holds 2 balls
labelled "a" and 1 labelled "b"; Urn B holds 1 "a" and 2 "b". The chosen urn is
random with equal probability. Each participant draws one ball and announces which urn
they think it is. The first agent decides purely on their draw: drawing "a" gives
posterior P(urn A | a) = (2/3) / (2/3 + 1/3) = 2/3 > 0.5 because q = 2/3 > 0.5 (the
signal is more likely under the true state). Later agents combine the count of earlier
"accept/reject" decisions with their own draw via Bayes' rule. In the experiment, an
information cascade occurred in 41 of 56 runs: at least one participant overrode their
own private signal with the earlier decisions. `claim[16] claim[17]`

## 4. BDI and logical belief revision

### 4.1 BDI agents

**State.** Beliefs (informational state about the world, self, and other agents, stored
as a belief base/set, possibly with inference rules for forward chaining), desires
(motivational state: situations the agent would like to bring about), intentions
(deliberative state: desires adopted for active pursuit, with committed plans), and a
plan library (recipes of actions, possibly hierarchical). The term "belief" rather than
"knowledge" is deliberate: what an agent believes may be false and may change.
`claim[1] claim[2]`

**Update rule.** The BDI interpreter loop (PRS lineage): `claim[1] claim[3]`

    1. initialize-state
    2. repeat
       a. options       := option-generator(event-queue)
       b. selected      := deliberate(options)
       c. update-intentions(selected)
       d. execute()
       e. get-new-external-events()
       f. drop-unsuccessful-attitudes()
       g. drop-impossible-attitudes()
    3. end repeat

Events (external or internal) update beliefs, trigger plans, or modify goals. The key
design point is the separation of *selecting* a plan from *executing* it, so an agent
can balance deliberation against action. `claim[1]`

**Strengths.** BDI maps cleanly onto how a person-with-a-plan acts: beliefs about the
world, goals, committed plans, reactions to events. It gives explainable decisions
("the lord intends to besiege because he believes the garrison is weak and desires the
town"). It handles partial plans and hierarchical decomposition. `claim[1] claim[2]`

**Limits.** Classical BDI has no learning mechanism, no explicit interaction model for
multi-agent systems, no lookahead planning (adopted plans can consume resources or have
irreversible side effects), and most implementations lack an explicit goal
representation. The underlying multi-modal logics are not efficiently computable and
have little practical relevance. `claim[1] claim[3]`

**Cost.** O(plans) per agent per tick, dominated by plan matching against the belief
base and the deliberate() step. Affordable for named actors; not for populations.
`claim[1]`

**Desires as values.** In a world simulation, desires are not arbitrary utility
functions; they are cultural (honour, salvation, lineage, territory) and are carried
by institutions (religion, law, kinship). A BDI agent whose desires are a blank slate
will act like a modern homo economicus. Seed desires from the culture and religion
notes, and let them be revised by experience. `(religions note) (power note)`

### 4.2 AGM belief revision

**State.** A belief set K: a deductively closed set of formulae (coherentist view) or
a finite base of self-standing beliefs plus dependencies (foundational view). New
information P is a formula. `claim[4] claim[5]`

**Update rule.** Three operations: expansion K+P (add without consistency check),
contraction K-P (remove), revision K*P (add while maintaining consistency). Revision
and contraction are linked by the Levi/Harper identities

    K*P = (K - ¬P) + P
    K-P = K ∩ (K*¬P)

Minimal change is the guiding principle: keep the new information and discard as little
old information as possible. `claim[4]`

**Rationality postulates.** The AGM postulates (Alchourrón, Gärdenfors, Makinson)
require, among others: success (P in K*P), inclusion (K*P subset of K+P), vacuity (if
¬P not in K then K*P = K+P), consistency (K*P inconsistent only if P is), and
extensionality. An operator satisfying all eight is definable via a preference ordering
over possible worlds: models of K*P are the minimal models of P under that ordering.
`claim[4] claim[5]`

**Revision vs update.** Revision assumes old and new information refer to the same
situation (old information is just less reliable). Update assumes the new information
is about the present while old beliefs are about the past; it encodes inertia. The
same formulae {a ∨ b} revised by ¬a yield ¬a ∧ b (revision) versus ¬a (update).
A simulation that confuses the two will get the past wrong. `claim[4] claim[7]`

**Foundational vs coherentist.** Coherentist revision treats equivalent belief sets
identically ({a,b} vs {a∧b}) and can over-retract. Foundational revision keeps
dependency links (truth maintenance): retracting a premise retracts its unsupported
consequences. Truth maintenance systems make dependencies explicit. `claim[4] claim[8]`

**Iterated revision.** A single revision's preference ordering need not relate to the
revised set's ordering, so a second revision needs a rule for how the ordering changes.
Darwiche and Pearl's four postulates govern this; operators include natural revision
(all minimal models of P become most preferred) and transmutations (numerical
rankings). `claim[6]`

**Merging.** When several sources of possibly equal reliability must be combined,
revision is the special case where one source is strictly more reliable. Merging
distinguishes arbitration (maintain as much as possible from at least one source;
insensitive to duplicate sources) from majority (a sufficiently large bloc of
equivalent sources can dominate). `claim[4] claim[39]`

**Strengths.** Formal guarantees about rationality; minimal change is exactly the
principle a simulation wants for "keep history, add a new fact." Foundational variants
support explanation ("X is believed because of Y"). `claim[4] claim[5]`

**Limits.** The AGM postulates are defined for a single agent; multi-agent belief is
not covered (merging is the closest). The postulates are defined over deductively
closed (infinite) sets; real systems use finite bases and must choose foundational or
coherentist. The Ramsey test (using revision to evaluate counterfactuals) leads to
Gärdenfors' triviality result in propositional languages that include the
counterfactual connective. `claim[4] claim[5]`

**Cost.** Query answering (does K*P entail Q?) is in the second level of the
polynomial hierarchy for most operators/schemes; model checking is also hard. Revision
can blow up representation size exponentially ("representational blow-up"). Preference
relations must be stored compactly (formulae, not pairs of models) or space is
exponential in the number of propositions. `claim[4] claim[5]`

### 4.3 Divination, ordeal, and ritual as belief revision

Across cultures, communities do not revise belief only on evidence; they revise it on
ritual outcomes. Oracles (Delphi, Ifa, Azande poison oracle), trial by ordeal,
casting lots, and augury are procedures for producing a new "fact" that settles a
dispute or a decision. Treat these as AGM-style revision triggered by a socially
accepted procedure rather than by observation: the outcome P is adopted because the
procedure is trusted, not because P was measured. The procedure's credibility is the
trust anchor; its outcome is the revision. This is why a failed oracle (a prophecy
that does not come true) forces a revision of either the belief or the procedure's
credibility, producing schism or reform. `(records note) (religions note)`

### 4.4 Memory, canon, and what survives

A belief base is only as good as its storage. Stone, clay, papyrus, palm leaf, bark
paper, and knotted cords have different durabilities and different writers; the
medium decides which beliefs survive to become priors for later generations. A
simulation that keeps beliefs in a perfect store is modelling an archive, not a
world. Model survival as a property of the record medium and of copying institutions
(monasteries, scribal schools, griot lineages), and let loss be a normal event.
`(records note)`

## 5. Epistemic models and multi-agent knowledge

**State.** A Kripke model: a set of possible worlds, an accessibility relation per
agent (world w' is accessible from w for agent i if i cannot distinguish them), and a
valuation of propositions at each world. An agent knows P at world w iff P holds in all
worlds accessible to i from w. `claim[9] claim[10]`

**Common knowledge.** P is common knowledge in a group iff everyone knows P, everyone
knows that everyone knows P, and so on (an infinite tower). Common knowledge is not
"public announcement"; it is the fixed point. It is required for coordination
(Schelling points, treaties, synchronized action) and its absence explains why two
agents who both privately know a fact may still fail to coordinate. `claim[9] claim[10]`

**Update rule.** Public announcements (dynamic epistemic logic) restrict the model to
worlds where the announced formula holds and update accessibility accordingly. Private
or group announcements give different results. Belief revision (AGM) can be combined
with epistemic logic to model agents who do not fully trust an announcement.
`claim[9] claim[10]`

**Strengths.** Epistemic logic gives precise meaning to "knows", "believes", "common
knowledge", and handles nested attitudes ("A believes that B knows that A is lying").
It is the right tool for the vision's truth/record/telling distinction and for
questions like "what did the merchant know about the caravan's route, and what did the
bandits know that he knew?" `claim[9] claim[10]`

**Limits.** The possible-worlds set is combinatorial; model checking epistemic
properties is PSPACE-complete in the worst case. Simulations cannot
carry full Kripke models for populations; they must approximate with per-agent belief
sets and explicit "common knowledge" flags on records/tellings. `claim[9] claim[11]`

**Cost.** Exponential in agents and worlds for exact reasoning; polynomial for fixed
small depth. `claim[11]`

**Example (two generals).** Two generals must attack together; each knows the plan,
but without common knowledge of the attack time they cannot guarantee simultaneity. In
a simulation this shows up as "everyone has the message but no one moves first." The
model's prediction: coordination requires a shared, trusted record (a public
announcement), not merely widespread private belief. `claim[9] claim[10]`

### 5.1 Signaling, asymmetry, and deception

Information is rarely symmetric. A seller knows more about the good than the buyer; a
general knows more about his troop strength than the enemy; a healer knows more about
the cure than the patient. Belief models must allow agents to reason about what others
know, and to send signals that are credible only when they are costly (costly
signaling). Deception is the inverse: an agent who controls a record or a telling can
make others believe a false proposition. Model deception as a revision triggered by
testimony whose source credibility is overestimated, and let detection (a later
contradiction) force a larger revision of trust in that source. `(transport note) (records note)`

### 5.2 Common knowledge as ritual

Common knowledge is not only announced; it is performed. A coronation, a treaty
ceremony, a public execution, a religious festival, or the reading of a decree in the
marketplace makes a fact common knowledge by making its publicity itself public. Model
these as public announcements with a cost (the ceremony) and a reach (who attended or
heard of it). Private knowledge that is never performed stays private, even when
widespread. `(records note) (religions note)`

## 6. Rumor and information diffusion

Diffusion models describe *how a claim travels through a population*: who has heard it,
who passes it on, who forgets or resists. They say nothing about the claim's truth.
`claim[15] claim[16] claim[41]`

### 6.1 SIR-like and compartmental models

**State.** Each agent is in one of a few compartments: Susceptible (has not heard),
Infected/Infectious (has heard and spreads), Removed/Recovered (has heard but no longer
spreads, through forgetting, disbelief, or having passed it on). `claim[19]`

**Update rule.** Mass-action or network form: a susceptible agent becomes infected at
rate β * (infected contacts); an infected agent recovers at rate γ. The basic
reproduction number R0 = β/γ: if R0 > 1 a large outbreak occurs (endemic persistence in
SIS; in SIR the outbreak still ends once susceptibles are exhausted); if R0 ≤ 1 it
dies out. `claim[19] claim[20]`

**Strengths.** Calibrates to "how fast did the news spread" with two parameters; gives
peak timing and final reach; well-studied. `claim[19]`

**Limits.** Assumes homogeneous mixing and a single "rumor" with no content; real
rumors mutate as they spread (the telling drifts). Forgetting and counter-rumors are
not in the basic model. `claim[19]`

**Cost.** O(compartments) per step for aggregate ODEs; O(edges) per step for network
versions. `claim[19]`

### 6.2 Independent cascade

**State.** Each node inactive/active. When a node becomes active, it gets one chance
to activate each inactive neighbour with edge probability p_uv. `claim[15] claim[18]`

**Update rule.** Seed set activates at time 0; propagation proceeds in discrete steps;
once a node is active it stays active. `claim[15] claim[18]`

**Strengths.** Models one-shot transmission (a message read once); edge probabilities
can encode tie strength and channel reliability (transport note). `claim[15] claim[18]`

**Limits.** No forgetting, no resistance, no repeated exposure. `claim[15]`

### 6.3 Threshold models

**State.** Each node has a threshold θ_v in [0,1] and becomes active when the fraction
of active neighbours reaches θ_v. `claim[18]`

**Update rule.** Synchronous or asynchronous: a node activates when its local condition
is met. `claim[18]`

**Strengths.** Models social pressure / "everyone is doing it": an agent adopts a
belief or behaviour when enough trusted neighbours have. `claim[18]`

**Limits.** Thresholds are hard to set; the model is sensitive to initial seeds and
network structure. `claim[18]`

### 6.4 Rumor-specific results

- **Daley-Kendall rumor model.** A rumor spreads like an epidemic but with a
  "stifler" compartment: an agent who has heard the rumor and meets another who has
  heard it stops spreading. Final reach is less than 100% even for high transmission.
  `claim[21] claim[40]`
- **Cascades can start small.** In the information-cascade model, an infinite cascade
  can occur on the basis of the decisions of only two early agents, because later
  agents ignore their own (weak) private signals. `claim[16] claim[18]`
- **Cascades are fragile.** Because agents after the "tipping point" (difference
  between accept and reject counts reaching 2) receive no further information from
  the sequence, a cascade can be flipped by releasing public information.
  `claim[16] claim[18]`
- **Cascades can be wrong.** Bounded rationality plus probabilistic private signals
  means an incorrect behaviour can cascade through the whole population. `claim[16] claim[18]`
- **Empirical reach.** In Anderson and Holt's urn experiment, cascades occurred in
  41 of 56 runs. `claim[17]`

### 6.5 Mutation, counter-rumors, and forgetting

Real tellings drift. Serial reproduction (Bartlett) shows retellings shorten, lose
unfamiliar detail, and are reshaped toward the teller's own cultural expectations;
Allport and Postman found rumor scales with importance times ambiguity, with
sharpening toward stereotypes. Model mutation as a per-transmission edit to the claim
(probability and magnitude keyed to the channel: speech mutates more than print), and
counter-rumors as a second diffusion process that competes for the same nodes. Add a
forgetting rate so that a claim that is not reinforced decays to "heard of it" and
then to "never heard." `(records note)`

### 6.6 Propaganda, censorship, and controlled channels

Not all information flow is free. Rulers, priests, and guilds control channels (which
scribes may copy, which preachers may speak, which books may circulate), and they
shape content. Model this as a channel property (open / licensed / forbidden) and as
a content property (official / tolerated / seditious), with penalties for carrying
forbidden content and rewards for carrying official content. Censorship does not stop
diffusion; it reroutes it through slower, more trusted channels. `(records note) (power note) (transport note)`

## 7. Opinion dynamics

Opinion dynamics models how a population's opinions (usually real-valued in [0,1], or
a vector of positions) evolve through interaction. The outcome of interest is
convergence vs. fragmentation. `claim[25] claim[26] claim[27]`

### 7.1 DeGroot averaging

**State.** Each agent i holds opinion x_i(t) in R and a row of weights w_ij over
neighbours (w_ij ≥ 0, sum_j w_ij = 1). `claim[25]`

**Update rule.** x_i(t+1) = sum_j w_ij x_j(t). In matrix form x(t+1) = W x(t).
`claim[25]`

**Result.** If W is row-stochastic and the influence graph is aperiodic and strongly
connected, opinions converge to a consensus equal to a weighted average of initial
opinions, with weights determined by W's left eigenvector. `claim[25]`

**Strengths.** Simple, analytically tractable, captures "repeated averaging toward
trusted sources." `claim[25]`

**Limits.** Always converges (no persistent disagreement); weights are fixed; no
content or bounded confidence. `claim[25]`

### 7.2 Friedkin-Johnsen (social influence networks)

**State.** Each agent has an initial "prejudice" (anchored opinion) y_i and a current
opinion x_i; susceptibility parameter s_i in [0,1]. `claim[26]`

**Update rule.** x_i(t+1) = s_i * (weighted average of neighbours' opinions) +
(1 - s_i) * y_i. `claim[26]`

**Result.** Converges to a (possibly non-consensus) equilibrium that mixes social
influence with individual anchoring. Allows persistent disagreement. `claim[26]`

**Strengths.** Fits survey data on attitude change better than pure averaging; the
anchoring term is a natural place for "deeply held" beliefs (religion, identity).
`claim[26]`

### 7.3 Hegselmann-Krause bounded confidence

**State.** Each agent holds opinion x_i(t) in [0,1]. `claim[27] claim[28]`

**Update rule.** Agent i averages the opinions of all agents j with |x_i - x_j| ≤ ε
(bounded confidence threshold), including itself:

    x_i(t+1) = (1 / |N_i(t)|) * sum_{j in N_i(t)} x_j(t)

where N_i(t) = {j : |x_i(t) - x_j(t)| ≤ ε}. The pairwise Deffuant variant instead
averages two agents when their opinions are within ε. `claim[27] claim[28]`

**Result.** Depending on ε and the initial distribution, the population can converge
to one cluster, several clusters, or fragment. Small ε produces polarisation; large ε
produces consensus. `claim[27]`

**Strengths.** Captures "I only listen to people I already agree with" (echo chambers,
polarisation) with one parameter. `claim[27]`

**Limits.** Homogeneous ε; agents have no content, interests, or identity; the
threshold is arbitrary. `claim[27]`

### 7.4 Axelrod's culture model

**State.** Each agent carries a vector of cultural features (e.g. 5 features, each
with 10 possible traits). `claim[29]`

**Update rule.** Randomly pair adjacent agents; with probability equal to their
cultural similarity (fraction of features in common) they interact, and one feature in
which they differ is copied. `claim[29]`

**Result.** The population self-organises into cultural regions separated by
boundaries; the number and size of regions depends on the number of features and
traits. `claim[29]`

**Strengths.** Shows how local similarity-biased interaction produces macroscopic
cultural geography (borders, enclaves) without central coordination. `claim[29]`

**Limits.** No content meaning; traits are arbitrary symbols; no power or institutions.
`claim[29]`

### 7.5 Voter model

**State.** Each site on a graph holds one of two opinions (0/1). `claim[22] claim[23]`

**Update rule.** At random times a random site adopts the opinion of a random neighbour
(linear voter model), or flips only when at least T neighbours disagree (threshold
voter model). `claim[22] claim[23] claim[24]`

**Results.** `claim[22] claim[23] claim[24]`

- Linear voter model: clusters (consensus) if the underlying random walk is recurrent
  (d ≤ 2 for Z^d); coexists (persistent disagreement) if d ≥ 3.
- Threshold voter model with threshold T > (|N| - 1)/2: fixates (each site flips only
  finitely often).
- Threshold voter model with T = θ|N|, θ < 1/4 and |N| large: coexists, even in
  1D.
- Threshold T = 1: coexists for all (N,d) except (1,1).

**Strengths.** The voter model is one of the few opinion models with exact results;
the dimension dependence (d ≤ 2 clusters, d ≥ 3 coexists) is a useful prior for
"does this society converge or fragment?" `claim[22] claim[23]`

**Limits.** Binary opinions; no intensity; results are for infinite lattices and
specific update schemes. `claim[22]`

### 7.6 Groupthink, conformity, and echo chambers

Opinion models above are neutral about content; real groups also enforce conformity.
Groupthink (premature consensus under pressure), pluralistic ignorance (everyone
privately disagrees but publicly agrees), and echo chambers (selective exposure plus
bounded confidence) are the mechanisms by which a group can converge on a belief that
no individual would hold alone. Model these as an additional conformity term in the
update (an agent moves toward the group mean faster when dissent is costly) and as a
cost of dissent (social, economic, or physical). They are the reason a council can
decide a war that each councillor privately opposes. `(power note)`

## 8. Bounded rationality

Bounded rationality is the idea that rationality is limited by problem difficulty,
cognitive capacity, and time, so agents satisfice (seek a satisfactory, not optimal,
solution) rather than optimize. `claim[30] claim[31]`

**Mechanisms.** `claim[30] claim[31] claim[32] claim[33] claim[34]`

- **Satisficing (Simon).** An agent searches until it finds an option meeting an
  aspiration level, then stops. The aspiration level adapts to experience.
- **Epsilon-optimization (Dixon).** Choose an action whose payoff is within ε of the
  optimum: S(ε) = {s : U(s) ≥ U* − ε}. Avoids computing the true optimum.
- **Heuristics.** Availability, representativeness, anchoring and adjustment;
  Kahneman and Tversky's biases. Fast and frugal heuristics (Gigerenzer) can
  outperform theoretically optimal procedures in real environments.
- **Ecological rationality (Gigerenzer).** Heuristics are adapted to the structure of
  the environment; a heuristic that looks irrational in a lab can be rational in the
  agent's actual environment.
- **Explicit decision procedures (Rubinstein).** Model the procedure itself, not just
  its outcome; agents with the same information may reach different decisions because
  their procedures differ.
- **Rational inattention.** Agents may choose to decide with incomplete information
  rather than pay the cost of acquiring complete information.

**Strengths.** Bounded rationality is what makes large populations tractable: an agent
that checks three options instead of three thousand costs 1000x less. It also produces
the biases and errors that make a world feel inhabited (superstition, panic, herding,
stubbornness). `claim[30] claim[32]`

**Limits.** Heuristic-specific; a heuristic that works in one environment fails in
another; hard to calibrate without data. Bounded rationality is a family of mechanisms,
not a single model. `claim[30] claim[32]`

**Cost.** Bounded by construction: the agent's reasoning cost is capped by the
heuristic's depth (e.g. "check the first 3 neighbours", "use the last 5 observations").

**Example (chess vs. tic-tac-toe).** Both are finite perfect-information games, hence
equivalent in game theory, but human mental capacity binds in chess, so optimal play is
infeasible and heuristics take over. The simulation analogue: a village elder deciding
grain allocation checks a few trusted informants and a threshold, not a full
optimisation over all households. `claim[30]`

### 8.1 Cognitive biases, dissonance, and confirmation

Beyond the three classic heuristics, real agents exhibit confirmation bias (seeking
evidence that supports the current belief), cognitive dissonance (revising beliefs or
actions to reduce inconsistency), hindsight bias, and sunk-cost reasoning. Model these
as biased likelihoods (confirmation), as a penalty term in revision (dissonance), and
as a resistance to contraction (sunk cost). They are the reason a belief, once held,
is harder to remove than to add, and they explain why failed prophecies are reinterpreted
rather than abandoned. `(religions note)`

## 9. Trust and source credibility

Trust is a belief about a source: "source X is reliable on topic Y." It is the filter
through which all testimony, records, and rumors enter an agent's belief state.
`claim[35] claim[36] claim[37]`

**Source credibility.** The classic decomposition: credibility = expertise ×
trustworthiness (Hovland, Janis, Kelley). An agent weights evidence by the source's
credibility, which itself is a belief that can be revised by experience. `claim[36]`

**Trust as a computational concept.** Marsh (1994) formalised trust as a continuous
value in [-1, 1] with a threshold for cooperation; Castelfranchi and Falcone model
trust as a cognitive state (belief that the trustee will perform an action, plus a
decision to rely). Trust propagates through networks: if A trusts B and B trusts C,
A may trust C (with decay). `claim[37] claim[42]`

**Trust and records/tellings.** A record's authority depends on who wrote it and who
vouches for it; a telling's credibility depends on the teller's reputation and on
whether it matches the listener's existing beliefs. Trust is what makes the truth/
record/telling distinction operational: a low-trust telling is just noise. `claim[4] claim[35]`

**Merging sources.** Combining several sources of possibly equal reliability is a
merging problem (section 4.2): majority (a large bloc of agreeing sources dominates)
vs. arbitration (preserve something from every source). Reputation systems aggregate
feedback into a trust score; they are vulnerable to sybil attacks and collusion.
`claim[4] claim[38] claim[39]`

**Strengths.** Trust gives a principled way to handle conflicting testimony, which is
the normal case in a world with records and tellings. `claim[35] claim[37]`

**Limits.** Trust is circular (trust affects belief, belief affects trust) and hard to
calibrate; reputation systems can be gamed; there is no ground truth for "should this
agent be trusted" except outcomes. `claim[35] claim[37] claim[38]`

**Cost.** O(sources) per agent per update, plus network propagation O(edges) for
trust networks. `claim[37]`

### 9.1 Institutional trust

Trust is not only in persons. Institutions (temple, court, guild, army, lineage)
carry trust that outlives their members: an agent trusts "the scribe's seal" or "the
oracle's tradition" rather than an individual. Model institutional trust as a node in
the trust network with its own credibility, decay, and succession (when the high
priest dies, the trust transfers to the office, not the person). This is why a
forger who steals a seal inherits its trust, and why a reformed institution must
rebuild trust from scratch. `(power note) (records note)`

### 9.2 In-group, out-group, and high/low-trust societies

Trust is particularized (toward kin, co-religionists, fellow citizens) or generalized
(toward strangers). High-trust societies (dense civic norms, reliable institutions)
accept testimony from strangers; low-trust societies rely on kin and patronage networks,
and are more vulnerable to rumour and conspiracy. Model this as a baseline trust
parameter per culture, modified by ethnic and religious diversity, and by whether
institutions are perceived as impartial. `(power note)`

### 9.3 Oracles, scripture, and canon as trust anchors

An entire community can share a trust anchor: a scripture whose text is fixed by
canon, an oracle whose procedure is accepted, a king list whose order is not
disputed. These anchors make common knowledge cheap and stable, and their erosion
(schism, lost text, discredited oracle) is a major historical event. Model them as
high-credibility sources with a slow decay and a high cost of revision. `(records note) (religions note)`

## 10. Multi-agent belief: merging, social choice, and the discursive dilemma

When several agents must agree on a collective belief or decision, belief revision
meets social choice. `claim[4] claim[39]`

- **Merging** (section 4.2) combines belief sets from several sources with equal or
  unequal reliability. `claim[4]`
- **Majority vs arbitration** determines whether a large bloc of agreeing agents can
  override a dissenting minority. `claim[4]`
- **Discursive dilemma.** A group can be consistent on each premise yet inconsistent
  on the conclusion, depending on whether it votes premise-by-premise or
  conclusion-by-conclusion. This is a real failure mode for councils, senates, and
  religious synods in a simulation. `claim[4] claim[39]`
- **Social influence networks** (Friedkin-Johnsen) give a dynamic account of how
  a group's opinions settle, mixing social pressure with individual anchoring.
  `claim[26]`

### 10.1 Deception, espionage, and counter-intelligence

Agents who control information can lie, and agents who suspect lying can investigate.
Model espionage as a channel (an agent embedded in another's network) and
counter-intelligence as a trust revision triggered by detected inconsistencies. A
successful deception that is later exposed does more damage to the deceiver's
institutional trust than the original lie gained, because it revises the credibility
of everything that institution ever said. `(power note) (transport note)`

### 10.2 Myth, cosmology, and collective belief

Myths are not errors; they are collective beliefs about the past that shape the
future (a town that believes the mountain is a dead god builds differently). A
cosmology (how the world was made, why suffering exists, what the dead do) is a
high-level belief set shared by a community, revised only by major events
(revelation, conquest, plague, scientific discovery). Model myths as slow-decaying,
high-credibility collective belief sets that bias priors, desires, and trust anchors
across a population. `(records note) (religions note)`

## 11. Cross-cultural and historical illustrations

Belief systems are not a single European invention. The mechanisms above are universal,
but their parameters and anchors vary enormously. Use these as calibration points,
not as stereotypes; each is a starting configuration, not a destiny.

### Africa
- **Mande griots** are hereditary keepers of genealogy, praise, and history; the
  *Sundiata* epic was recorded from griot Mamadou Kouyaté in 1960. Trust in a griot
  is particularized and personal, and the telling changes with the audience.
  `(records note)`
- **Ifa divination** (Yoruba) and other oracle systems act as belief-revision
  procedures shared by a community; the oracle's authority is institutional and
  outlives any individual diviner. `(religions note)`
- **Timbuktu libraries** and West African scholarly networks carried Islamic
  learning in Arabic script; trust in a scholar's chain of transmission (isnad)
  gated what was accepted, and the loss of a manuscript was the loss of a belief
  base, not just of text. `(records note) (religions note)`

### Middle East and the Islamic world
- **Hadith authentication** in Islamic scholarship is a formal trust network: a
  report is accepted or rejected by the reliability of its chain of transmitters
  (isnad). This is AGM merging applied to testimony, with explicit source credibility.
  `(records note) (religions note)`

### The Americas
- **Maya scribe-painters** (*aj tz'ib*) produced codices recording ritual,
  astronomy, and dynastic history; only four pre-Columbian codices survive, so most
  belief about the pre-conquest Maya is post-conquest telling. `(records note)`
- **Inca khipu** (knotted cords) recorded census and tribute through state
  accountants (*qhipuqamayoc*); the medium is durable but its full reading is
  contested, so the belief it supports is partly lost. `(records note)`
- **Ghost Dance** (1889-90) shows a millenarian belief spreading through a
  distressed population by network contact, with a dated promise of deliverance and a
  ritual practice; it is a case study in diffusion plus bounded rationality.
  `(religions note)`

### Asia
- **Chinese civil-service examination** culture carried a belief in meritocratic
  legitimacy for centuries, transmitted by classical texts and a scribal elite;
  institutional trust in the examination system outlived any dynasty. `(records note) (power note)`
- **Hindu guru-shishya parampara** and **Buddhist sangha** are trust networks in
  which knowledge passes person to person; the guru's authority is personal, and
  schism follows a disputed succession. `(religions note)`

### Europe
- **Greek oracles** (Delphi) and **Roman augury** were institutional belief-revision
  procedures: a decision was not taken until the omen was read. `(religions note)`
- **Medieval canon law** and **scriptural canon** fixed which texts were licit,
  making belief common knowledge across Christendom; the Reformation is a schism
  produced by disputing that anchor. `(records note) (religions note)`
- **Scientific revolution** shows a slow replacement of one cosmology by another,
  driven by records (experiments, instruments) and by a new trust anchor
  (replicability), not by a single revelation. `(records note)`

### Oceania
- **Polynesian wayfinding** (Mau Piailug, 1976) is a belief system about stars,
  swells, and birds transmitted by apprenticeship; it demonstrates high-fidelity
  oral transmission of technical knowledge. `(records note)`
- **Aboriginal Australian songlines** anchor law, routes, and ecology in landscape;
  Nunn and Reid (2016) found many coastal-inundation stories recall postglacial
  sea-level rise 7,250-13,070 years ago, though most are mythologized. `(records note)`
- **Melanesian cargo cults** (John Frum) show a movement with a tiny following
  growing, shrinking, and reinterpreting a failed prophecy; they are a compact case
  of belief revision under disconfirmation. `(religions note)`
- **Maori whakapapa** (genealogy) is a record of kinship and legitimacy recited
  at status-critical occasions; it is particularized trust in the reciter and in
  the lineage. `(records note)`
- **Marshallese stick charts** encode navigational belief in a durable medium
  readable only by trained navigators. `(records note)`

## 12. Cost and scaling

| Mechanism | Cost per advance | Scaling ceiling (reported) | Notes |
|---|---|---|---|
| Bayesian (flat hypotheses) | O(H * E) per agent | Small H only | H = hypotheses, E = evidence items |
| BDI interpreter | O(plans) per agent per tick | Named actors only | Plan matching dominates |
| AGM revision | 2nd-level PH query; exponential blow-up possible | Small belief bases | Compact preference storage required |
| Epistemic logic (model checking) | PSPACE in worst case | Tiny agent sets | Use per-agent beliefs + flags instead |
| Diffusion (aggregate ODE) | O(compartments) | Population-wide | Cheapest spread model |
| Diffusion (network) | O(edges) per step | Millions of edges | Edge probabilities encode channel reliability |
| Opinion dynamics | O(edges) per step | Millions of agents if sparse | Bounded confidence adds neighbour search |
| Voter model | O(sites) per step | Large grids | Exact results only for special cases |
| Trust networks | O(edges) per step | Millions of edges | Decay limits propagation depth |
| Bounded rationality | Bounded by construction | Population-wide | The scalability lever for everything else |

The scalability lever is bounded rationality: every other mechanism becomes affordable
when agents check a bounded number of options, sources, and neighbours. `claim[30] claim[32]`

## 13. What matters for a simulation

### Mechanisms worth modeling

1. **Separate belief state from world state for every actor that decides.** An agent's
   decision function takes its belief state, never the true state. This is the single
   most important rule; without it there is no belief. `claim[4] claim[9]`
2. **Bayesian-ish updating for uncertain, quantitative beliefs** (will it rain, is the
   harvest good, is the lord hostile) with small hypothesis sets and a likelihood that
   is a simple function of observable cues. Reserve full Bayesian networks for coarse
   agents (factions, settlements) only. `claim[12] claim[13] claim[14]`
3. **BDI-style beliefs/desires/intentions for named actors** (rulers, generals, the
   party's contacts) whose decisions must be explainable. Keep the interpreter loop;
   drop the formal modal logic. `claim[1] claim[2] claim[3]`
4. **AGM-style minimal-change revision for symbolic beliefs** (treaties, claims of
   legitimacy, "who owns this land"), with foundational/dependency links so retractions
   propagate. Use finite bases, not deductively closed sets. `claim[4] claim[5] claim[8]`
5. **Epistemic flags, not full Kripke models.** Track per-record "who knows it" and
   an explicit common-knowledge flag on records and tellings. Full multi-agent
   reasoning is only for the light cone. `claim[9] claim[10] claim[11]`
6. **Diffusion models for spread of claims, rumors, and news**, with compartments and
   edge probabilities that reuse transport-note channel reliability. Include a
   "stifler" compartment so rumors die out naturally. `claim[15] claim[19] claim[21] claim[40]`
7. **Opinion dynamics for convergence/fragmentation**, especially bounded confidence
   (Hegselmann-Krause) for polarisation and Friedkin-Johnsen for anchored beliefs
   (identity, religion). `claim[25] claim[26] claim[27]`
8. **Bounded rationality everywhere.** Satisficing with adaptive aspiration levels,
   epsilon-optimization, and a small set of fast-and-frugal heuristics per decision
   type. This is the scalability lever and the source of human-like error. `claim[30] claim[31] claim[32] claim[34]`
9. **Trust/source credibility as a first-class belief** about sources, with network
   propagation and decay, gating which testimony and records affect an agent's beliefs.
   `claim[35] claim[36] claim[37]`
10. **Merging rules (majority vs arbitration) for councils, synods, and senates**,
    with awareness of the discursive dilemma. `claim[4] claim[39]`
11. **Decay and mutation for beliefs and tellings.** Beliefs fade without rehearsal;
    tellings drift with each retelling. Model both, or old beliefs become
    indestructible and old stories become verbatim. `(records note)`
12. **Cultural parameters, not universal constants.** Priors, desires, trust anchors,
    and heuristics are seeded from culture and history; a world where every population
    starts with the same priors is not a world. `(records note) (religions note)`

### What to simplify

- Use **small hypothesis sets** (3-7 options) for Bayesian beliefs; never thousands.
- Use **finite belief bases** with dependency links, not deductively closed sets.
- Use **per-agent belief sets plus common-knowledge flags** instead of Kripke models.
- Use **a few canonical diffusion models** (SIR rumor, independent cascade, threshold)
  with discrete message classes from the transport note.
- Use **one or two opinion models** (bounded confidence for polarisation, averaging
  for consensus) rather than a zoo.
- Use **a small library of heuristics per decision type** (e.g. "ask 3 elders",
  "copy the majority of neighbours", "stick with last year's plan unless a threshold
  is crossed") rather than general planning.
- Use **trust as a scalar per source** with network propagation and decay, not a full
  cognitive trust model, except for named actors.
- Use **decay rates and mutation rates** as simple per-step multipliers keyed to
  channel and medium, not as full cognitive models.

### What to ignore (for this purpose)

- Full Bayesian networks and exact inference at population scale. `claim[14]`
- Complete AGM modal logics and automated theorem proving. `claim[1] claim[5]`
- Full Kripke models for more than a handful of agents. `claim[11]`
- Exact voter-model results on infinite lattices as predictive machinery (use them as
  priors only). `claim[22]`
- General planning and lookahead for non-named actors. `claim[1]`
- Modern social-media virality metrics and internet-era diffusion. (transport note)
- Full cognitive trust models and psychoanalytic accounts of belief. `(records note)`

### Concrete numbers / priors

- Bayesian: likelihood ratio q > 0.5 suffices for a rational first adopter; cascades
  observed in 41 of 56 urn runs; an infinite cascade can start on 2 early decisions.
  `claim[16] claim[17] claim[18]`
- AGM: query answering in the second level of the polynomial hierarchy; revision can
  blow up representation size exponentially. `claim[4] claim[5]`
- Epistemic: model checking PSPACE-complete in the worst case. `claim[11]`
- Diffusion: R0 = β/γ; rumor persists iff R0 > 1; Daley-Kendall stifling means final
  reach < 100% even for high transmission. `claim[19] claim[20] claim[21] claim[40]`
- Voter model: clusters if d ≤ 2, coexists if d ≥ 3 (linear); fixates if T >
  (|N|-1)/2 (threshold); coexists if T = θ|N| with θ < 1/4. `claim[22] claim[23] claim[24]`
- Bounded confidence: polarisation when ε is small; consensus when ε is large.
  `claim[27]`
- Trust: credibility = expertise × trustworthiness; trust propagates with decay.
  `claim[36] claim[37]`
- Bounded rationality: epsilon-optimization S(ε) = {s : U(s) ≥ U* − ε}; satisficing
  with adaptive aspiration levels. `claim[30] claim[31] claim[34]`
- Serial reproduction: retellings shorten and domesticate; oral traditions can
  preserve events for 7,000+ years while reshaping details. `(records note)`

## 14. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:

- `bayesian-belief-update.md` - hypotheses, likelihoods, priors, belief propagation,
  approximation, cost.
- `bdi-and-belief-revision.md` - BDI interpreter, AGM postulates, contraction,
  expansion, revision vs update, foundational vs coherentist, iterated revision,
  merging, truth maintenance, divination as revision.
- `epistemic-and-multi-agent-belief.md` - Kripke models, common knowledge, dynamic
  epistemic logic, model checking complexity, coordination, signaling, deception.
- `rumor-and-information-diffusion.md` - compartmental models, independent cascade,
  threshold models, stifling, cascade fragility, mutation, counter-rumors, propaganda.
- `opinion-dynamics.md` - DeGroot, Friedkin-Johnsen, Hegselmann-Krause, Axelrod,
  voter model, groupthink, convergence vs fragmentation.
- `bounded-rationality.md` - satisficing, heuristics, epsilon-optimization,
  ecological rationality, rational inattention, biases, dissonance.
- `trust-and-source-credibility.md` - credibility, trust networks, reputation, merging,
  discursive dilemma, institutional trust, in/out-group, oracles and canon.
- `belief-in-history-and-culture.md` - priors, desires, and trust anchors seeded from
  culture and history; cross-cultural calibration. `(records note) (religions note)`

The note currently covers all of these in one pass; split out a sub-note when it needs
more depth.