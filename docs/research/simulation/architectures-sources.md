# Simulation architectures — sources

Numbered, annotated works cited by [`architectures.md`](architectures.md).
Citation tags in the note (`claim[1]`, `claim[2]`, ...) refer to entries here.

## Entries

1. **OMNeT++ Manual, "Discrete Event Simulation" (event loop, FES/FEL).**
   Pseudocode for the DES event loop: initialise, build model, insert initial
   events into the FES, then pop the earliest event, set the clock, process it
   (inserting or deleting events), repeat; finish. Events are processed in strict
   timestamp order to maintain causality. https://doc.omnetpp.org/manual/ch-simple-modules

2. **SimPy documentation, "Time and Scheduling" / "SimPy basics".**
   Process-based DES on standard Python; single-threaded and deterministic;
   events sorted by priority, simulation time and an increasing event id;
   Timeout events; environments run as-fast-as-possible, real-time, or
   step-by-step. https://simpy.readthedocs.io/en/latest/topical_guides/time_and_scheduling.html

3. **AnyLogic Help, "Events in simulation engine" (v8/v9).**
   Hybrid engine: time steps (clock advances, discrete state unchanged,
   continuous equations solved, condition events tested) and event steps (no time
   elapses, state changes, events scheduled/deleted); engine events typed
   current/chosen/enabled/scheduled/pending.
   https://anylogic.help/anylogic/statecharts/event-processing.html

4. **AnyLogic, "The Big Book of Simulation Modeling", ch. 8 (Events).**
   Event queue with grouped simultaneous events; two deterministic serialization
   modes for simultaneous events: FIFO (scheduling order) and LIFO (reverse), plus
   random. https://www.anylogic.ru/upload/books/new-big-book/8-events.pdf

5. **Brendan Lynskey, "LLM Inference Simulators 02 — Simulator Development"
   (tutorial).** Four ingredients of a DES (clock, state, event list, handlers)
   and a determinism-pitfall table: simultaneous-event ordering, floating-point
   time, zero-delay loops, shared RNG, warm-up/end-of-run bias, hidden infinite
   capacity. https://brendanjameslynskey.github.io/InfSim_02_Simulator_Development_Tutorial

6. **Collier et al., "Large-Scale Agent-Based Modeling with Repast HPC: A Case
   Study in Parallelizing an Agent-Based Model" (Springer, 2015).** chiSIM
   CA-MRSA model: 10-year run ~60 h on one thread, ~4 h on 128 processes x 16
   threads (1350% speedup). https://link.springer.com/chapter/10.1007/978-3-319-27308-2_37

7. **NVIDIA Technical Blog, "Fast Large-Scale Agent-Based Simulations on NVIDIA
   GPUs with FLAME GPU" (2023).** FLAME GPU ~1000x faster than the next
   simulator on Boids (~51 ms) and ~18x on Schelling (~70 ms).
   https://developer.nvidia.com/blog/fast-large-scale-agent-based-simulations-on-nvidia-gpus-with-flame-gpu

8. **Breitwieser et al., "High-Performance and Scalable Agent-Based Simulation
   with BioDynaMo" (CERN, 2021).** Up to 1.72 billion agents on one server; 159x
   median speedup; 2.49x less memory; 3 orders of magnitude over
   Cortex3D/NetLogo. https://cds.cern.ch/record/2955320/files/document.pdf

9. **Railsback et al., "Improving Execution Speed of Models Implemented in
   NetLogo" (JASSS, 2017).** Large models: ~300,000 patches and ~100,000
   agents; 64-bit mode 30-40% faster for some models, slower for others.
   https://www.jasss.org/20/1/3.html

10. **Collier et al., "DISTRIBUTED AGENT-BASED SIMULATION WITH REPAST4PY" (PMC,
    2023).** Strong scaling of Random Walk and Zombies models to 288 processes;
    parallel efficiency ~0.92 at 288; communication overhead dominates beyond.
    https://pmc.ncbi.nlm.nih.gov/articles/PMC9912342

11. **Cicirelli et al., "MULTITHREADED AGENT-BASED SIMULATION" (WSC, 2013).**
    HeatBugs 1.6M agents scales well to ~10-20 processors (speedup 14.3 at 20);
    6.25k-agent runs peak at ~4.5x. https://informs-sim.org/wsc13papers/includes/files/138.pdf

12. **ACM Transactions on Modeling and Computer Simulation (2025), "An Analysis
    of Three C/C++ Cluster-Computing Libraries for Agent-Based Models".** FLAME
    vs Repast HPC vs MASS C++ comparison; MASS fastest, FLAME/Repast bottlenecks.
    https://dl.acm.org/doi/full/10.1145/3732778

13. **Vahana.jl (JASSS, 2026), "Vahana.Jl: A Framework for Large-Scale Agent
    Simulation".** 75 ms vs 583 ms (Repast4Py) per iteration at scale; NetLogo
    failed to finish 1M agents within an hour. https://www.jasss.org/29/4/8.html

14. **Naugle, "What is (quantitative) system dynamics modeling?" (System Dynamics
    Review, 2024).** Stocks, flows, auxiliaries and constants as constitutive
    structures; feedback loops as building blocks; structural comparison with
    ABM/DES. https://onlinelibrary.wiley.com/doi/full/10.1002/sdr.1762

15. **Borshchev & Filippov, "From System Dynamics to Agent Based Modeling"
    (SDS, 2004).** Agency Theorem: every well-formulated SD model has an
    equivalent ABM formulation; SD is a strict subset of ABM; SD tends to be
    deterministic where ABM is stochastic. https://proceedings.systemdynamics.org/2004/SDS_2004/PAPERS/381BORSH.pdf

16. **Rahmandad & Sterman / Demirel (SDS, 2006), "Effects of aggregation".**
    SD acts as if there is a single agent: it misses phase lags and
    heterogeneity-driven oscillations that ABM produces.
    https://proceedings.systemdynamics.org/2006/proceed/papers/DEMIR270.pdf

17. **Nguyen et al., "A framework for conceptualising hybrid system dynamics and
    agent-based simulation models" (EJOR, 2024).** SD stocks/flows/feedback and
    ABM agents as complementary; SD sets exogenous conditions for ABM; ABM feeds
    micro-data back to validate SD structure.
    https://strathprints.strath.ac.uk/87989/7/Nguyen-etal-EJOR-2024-A-framework-for-conceptualising-hybrid-system-dynamics-and-agent-based-simulation-models.pdf

18. **Bauer et al., "Comparing System Dynamics and Agent-Based Simulation to
    Support Strategic Decision-Making" (ASIM, 2005).** SD is macro/top-down with
    feedback loops; ABM is micro/bottom-up with emergence; SD handles continuous
    change well and discrete events poorly. https://www.asim-gi.org/fileadmin/user_upload_asim/AM095/abs2005/pdf/10_bauer.pdf

19. **Hoekstra et al., "A framework for multi-scale modelling" (Phil. Trans. R.
    Soc. A, 2014).** Multi-scale model as coupled single-scale submodels with
    scale-bridging; coarse aggregates run everywhere, fine detail only where
    needed. General multi-scale coupling framework; the vision-specific
    refinement contract (Record/Estimate/Event, conservation, surprise budget,
    branching) is claim[21]. https://pmc.ncbi.nlm.nih.gov/articles/PMC4084523

20. **Epstein et al., "Model reduction for agent-based social simulation:
    coarse-graining a civil violence model" (PubMed, 2012).** Civil-violence ABM
    reduced to 2 coarse-grained degrees of freedom (jailed + active); ~20x
    speedup. https://pubmed.ncbi.nlm.nih.gov/23005161

21. **World-sim project vision (`world-sim/docs/vision.md`, §3-§4).**
    Refinement contract: coarse is a record of decisions and aggregates, not a
    prediction of fine state; refinement is forward continuation from a
    checkpoint; coarse quantities are Record/Estimate/Event requirements;
    conservation at the boundary; surprise budget; branching as pressure valve.
    Local file (no URL).

22. **Hellander et al., "Hierarchical algorithm for the reaction-diffusion master
    equation" (PMC, 2019).** Coupling mesoscopic simulations on a hierarchy of
    meshes; transfer molecules between levels; up to 3 orders of magnitude
    speedup without significant accuracy loss.
    https://pmc.ncbi.nlm.nih.gov/articles/PMC6964990

23. **Ingolfsson et al., "MuMMI: Machine Learning-Driven Multiscale Modeling"
    (PMC, 2019).** Three scales (continuum / coarse-grained / all-atom) coupled
    pairwise via ML; automated selection and feedback.
    https://pmc.ncbi.nlm.nih.gov/articles/PMC10173464

24. **"Poor Man's Agentic Modeling: Simulating Large LLM-Agent Societies on a
    Laptop" (arXiv, 2025).** Coarse-graining error taxonomy: global aggregates
    give N^-1/2 error (mean-field); community/graph structure gives an O(1)
    floor; commutation defect drives surrogate error.
    https://arxiv.org/html/2608.11215

25. **Navarro et al., mesoscopic multi-level (IFAAMAS, 2013).** Intermediate
    (mesoscopic) level between micro and macro; smoother resolution change;
    computational savings at small consistency loss.
    https://www.ifaamas.org/Proceedings/aamas2013/docs/p159.pdf

26. **Fowler, "Event Sourcing" (martinfowler.com).** Append-only event log as
    source of truth; rebuild state by replay; temporal queries; event replay;
    branching timelines (multiple time-lines).
    https://martinfowler.com/eaaDev/EventSourcing.html

27. **Microsoft Azure Architecture Center, "Event Sourcing Pattern".** Snapshots
    every N events to bound recovery; snapshot is an optimisation, not the source
    of truth; immutable append-only event store.
    https://learn.microsoft.com/en-us/azure/architecture/patterns/event-sourcing

28. **Rusu et al., "Combining Discrete Event Simulations and Event Sourcing"
    (Simutools, 2014).** DES generates deterministic simulation; event sourcing
    captures and stores events in a deterministic ordered manner; both yield a
    serialized timeline. https://eudl.eu/pdf/10.4108/icst.simutools.2014.254624

29. **Chronicle Software, "Reconstructing Application State in Chronicle
    Services".** Rebuild state by replaying events without delays; periodic
    snapshot events to bound recovery; search backwards for the latest snapshot.
    https://chronicle.software/reconstructing-application-state-in-chronicle-services

30. **IEEE, "Consistent retrospective snapshots in distributed event-sourced
    systems" (2017).** Causally consistent snapshots across communicating
    entities are non-trivial; global total order makes it easy; per-entity logs
    need dependency tracking. https://ieeexplore.ieee.org/document/7903947

31. **seeitflow.com, "Event Sourcing Explained: Determinism is the contract".**
    Reducer must be pure: no wall clock, no random IDs, no live service calls;
    timestamps that matter belong in the event.
    https://seeitflow.com/core-concepts/distributed-patterns/event-sourcing

32. **Akka documentation, "Snapshots" (Akka Persistence).** Snapshot every N
    events; stash commands during snapshot; recovery uses latest snapshot plus
    events after it; versioned schema; fall back to full replay.
    https://doc.akka.io/libraries/akka-core/current/typed/persistence-snapshot.html

33. **Temporal, "Running DOOM as a Temporal Workflow" (2026).** Durable
    execution: replay recorded inputs to rebuild state; continue-as-new carries
    a compact snapshot; reset rewinds to before a fatal mistake.
    https://temporal.io/blog/running-doom-as-a-temporal-workflow

34. **DeepScry guide, "Deterministic Simulation".** Pure function of decks,
    starting hands, seed and ordered choices; no wall-clock time; byte-identical
    state including internal bookkeeping.
    https://deepscry.net/guide/part2/deterministic_simulation.html

35. **WizusLabs, "Deterministic by design: seeding randomness so bugs reproduce"
    (2026).** Single seeded PRNG owned by the engine; SHA-256 fingerprint over
    a canonical byte stream in fixed order; golden seeds with recorded traces and
    final hashes; save/load mid-run lands on the same fingerprint.
    https://wizuslabs.com/blog/deterministic-by-design

36. **kindatechnical, "Replay Systems and Input Recording".** Replay stores seed,
    version and one command per tick; quantize input into an immutable integer
    command; record inside the fixed-step loop, not per render frame.
    https://kindatechnical.com/game-development/replay-systems-and-input-recording.html

37. **Balaur engine, "Determinism & networking".** Bit-for-bit identical
    simulation on all platforms; Rapier enhanced-determinism; fixed 60 Hz tick;
    insertion-ordered maps not bare HashMaps; rendering/audio are observers.
    https://balaurengine.org/docs/manual/determinism

38. **bevy_agent_replay (Rust docs).** Branch, restore_tick, snapshot/restore;
    portable replay bundles must carry checkpoints; deterministic gameplay
    required. https://docs.rs/bevy_agent_replay/latest/bevy_agent_replay

39. **Andrews Notebook, "Game Dev: Save Systems & Persistence".** Three state
    kinds: persistent (authoritative facts), derived (recomputable), transient
    (session-only); snapshot is an immutable copy; classify every field.
    https://andrewaltimit.github.io/Documentation/docs/gamedev/save-systems.html

40. **Dwarf Fortress Wiki, "Historical figure / Knowledge / Rumor / Legends /
    XML dump".** Histfigs carry timestamped knowledge; rumors spread at
    individual, site-government, site-culture and civ levels; Legends mode; XML
    dump 1 GB+; culling unimportant dead figures to "an unknown creature".
    https://dwarffortresswiki.org/Historical_figure

41. **Axiom engine docs, "Saves, rewind and sharing" (0.2.0).** Rewind drops
    events after turn N and rebuilds derived views in one transaction; fork
    copies a save with truncated journal (alternate timeline); inspect anywhere.
    https://frosoore.github.io/AxiomAI/en/guides/saves.html

42. **AgentTorch (arXiv, 2024), "On the limits of agency in agent-based
    models".** Scales ABMs to 8.4M agents (NYC) using LLM-derived archetypes;
    benchmarks fidelity trade-off between expressive LLM agents and coarser
    archetypes. https://arxiv.org/html/2409.10568v2

43. **Swarup et al., "Optimization of Large-scale Agent-based Simulations
    through Automated Abstraction and Simplification" (MABS, 2020).**
    Sub-sampling agents plus behavioural simplification yields up to an order of
    magnitude improvement with little predictive loss.
    https://samarthswarup.github.io/mabs2020/papers/MABS_2020_paper_11.pdf
