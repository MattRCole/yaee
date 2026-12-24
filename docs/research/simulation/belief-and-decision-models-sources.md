# Belief and decision models — annotated sources

Companion to `belief-and-decision-models.md`. The numbered entries `[1]`-`[42]`
match the tags `claim[n]` used inline in the note. Each entry gives what the source
supports, where it can be found, and any reliability caveat.

- **[1] Wikipedia, "Belief–desire–intention software model."**
  Supports: BDI architecture (beliefs, desires, intentions, plans, events), the BDI
  interpreter loop, limitations (no learning, no multi-agent interaction, no lookahead),
  and the Rao & Georgeff lineage.
  https://en.wikipedia.org/wiki/Belief%E2%80%93desire%E2%80%93intention_software_model
  Caveat: encyclopedia summary; cites primary sources listed on the page.

- **[2] Bratman, M. E. (1987/1999). *Intention, Plans, and Practical Reason.* CSLI Publications.**
  Supports: the philosophical BDI theory: commitment, temporal persistence of plans,
  hierarchical plans, and the distinction between desire and intention.
  https://csli-publications.stanford.edu/site/1575861925.shtml
  Caveat: philosophical, not computational; the software model adapts only part of it.

- **[3] Rao, A. S. & Georgeff, M. P. (1995). "BDI-agents: From Theory to Practice." *Proceedings of ICMAS'95*.**
  Supports: the BDI interpreter loop, the BDICTL/LORA logics, and the gap between
  the formal logic and practical implementations.
  https://web.archive.org/web/20110604050051/https://www.aaai.org/Papers/ICMAS/1995/ICMAS95-042.pdf
  Caveat: archived PDF; foundational but dated.

- **[4] Wikipedia, "Belief revision."**
  Supports: revision vs update, AGM postulates, contraction/expansion/merging,
  foundational vs coherentist revision, truth maintenance systems, iterated revision,
  social choice parallels, and complexity results.
  https://en.wikipedia.org/wiki/Belief_revision
  Caveat: encyclopedia summary; primary citations are on the page.

- **[5] Stanford Encyclopedia of Philosophy, "Belief Revision" (Gärdenfors & Rott).**
  Supports: the AGM postulates, preference orderings over models, iterated revision
  (Darwiche-Pearl), and complexity/representational blow-up.
  https://plato.stanford.edu/entries/belief-revision/
  Caveat: philosophical/logical; computational cost statements are theoretical.

- **[6] Darwiche, A. & Pearl, J. (1997). "On the logic of iterated belief revision." *Artificial Intelligence* 89(1-2), 1-29.**
  Supports: the four postulates for iterated revision and the distinction between
  knowledge-base-only and preference-ordering state.
  https://doi.org/10.1016/S0004-3702(96)00038-0
  Caveat: propositional setting; not directly a simulation algorithm.

- **[7] Peppas, P. & Williams, M.-A. (1995). "Constructive Modelings for Theory Change." *Notre Dame Journal of Formal Logic* 36, 120-133.**
  Supports: model-based revision and the Winslett identity relating revision and update.
  https://doi.org/10.1305/ndjfl/1040308831
  Caveat: formal; small-scale.

- **[8] Doyle, J. (1979). "A Truth Maintenance System." *Artificial Intelligence* 12(3), 231-272.**
  Supports: dependency links (justifications) among beliefs and foundational revision.
  https://doi.org/10.1016/0004-3702(79)90008-0
  Caveat: classic; implementations vary.

- **[9] Stanford Encyclopedia of Philosophy, "Epistemic Logic" (van Ditmarsch, Halpern, van der Hoek, Kooi).**
  Supports: Kripke models, knowledge vs belief, common knowledge, public announcements,
  and dynamic epistemic logic.
  https://plato.stanford.edu/entries/logic-epistemic/
  Caveat: logical; complexity statements are theoretical.

- **[10] Fagin, R., Halpern, J. Y., Moses, Y. & Vardi, M. Y. (1995). *Reasoning About Knowledge.* MIT Press.**
  Supports: multi-agent epistemic logic, common knowledge, and coordination examples.
  https://mitpress.mit.edu/9780262561624/reasoning-about-knowledge/
  Caveat: book; not a simulation-ready implementation.

- **[11] Halpern, J. Y. & Moses, Y. (1992). "A guide to completeness and complexity for modal logics of knowledge and belief." *Artificial Intelligence* 54(3), 319-379.**
  Supports: PSPACE-completeness results for model checking epistemic properties.
  https://doi.org/10.1016/0004-3702(92)90029-4
  Caveat: worst-case complexity; small fixed-depth cases are cheaper.

- **[12] Wikipedia, "Bayesian inference."**
  Supports: Bayes' rule, priors, likelihoods, posteriors, and coherent updating.
  https://en.wikipedia.org/wiki/Bayesian_inference
  Caveat: encyclopedia summary.

- **[13] Wikipedia, "Bayes' theorem."**
  Supports: the formula P(H|E) = P(E|H)P(H)/P(E) and its interpretation.
  https://en.wikipedia.org/wiki/Bayes%27_theorem
  Caveat: elementary; no scaling or approximation discussion.

- **[14] Wikipedia, "Belief propagation."**
  Supports: message passing on Bayesian networks and the cost of exact inference.
  https://en.wikipedia.org/wiki/Belief_propagation
  Caveat: exact inference is #P-hard in general; simulations use approximations.

- **[15] Wikipedia, "Information cascade."**
  Supports: the two-step cascade process, the five components, Bayes' rule derivation
  with q > 0.5, fragility, incorrect cascades, and small-shock results.
  https://en.wikipedia.org/wiki/Information_cascade
  Caveat: economics framing; social-pressure variants are noted but not formalized.

- **[16] Bikhchandani, S., Hirshleifer, D. & Welch, I. (1992). "A Theory of Fads, Fashion, Custom, and Cultural Change as Informational Cascades." *Journal of Political Economy* 100(5), 992-1026.**
  Supports: the original cascade model; cascades can start on two decisions; cascades
  are fragile and can be wrong.
  https://doi.org/10.1086/261849
  Caveat: rational-expectations assumptions; no network structure.

- **[17] Anderson, L. R. & Holt, C. A. (1997). "Information Cascades in the Laboratory." *American Economic Review* 87(5), 847-862.**
  Supports: empirical cascade occurrence in 41 of 56 urn-experiment runs.
  https://www.jstor.org/stable/2951328
  Caveat: laboratory setting with student subjects.

- **[18] Easley, D. & Kleinberg, J. (2010). *Networks, Crowds, and Markets.* Cambridge University Press, pp. 483-506.**
  Supports: cascade models on networks, threshold models, and the q > 0.5 derivation.
  https://www.cs.cornell.edu/home/kleinber/networks-book/
  Caveat: textbook; examples are stylized.

- **[19] Wikipedia, "Compartmental models (epidemiology)."**
  Supports: SIR/SIS/SIRD models, transition rates, R0 = β/γ, and endemic thresholds.
  https://en.wikipedia.org/wiki/Compartmental_models_(epidemiology)
  Caveat: disease-focused; rumor analogies are ours.

- **[20] Kermack, W. O. & McKendrick, A. G. (1927). "A Contribution to the Mathematical Theory of Epidemics." *Proceedings of the Royal Society A* 115(772), 700-721.**
  Supports: the original SIR model and the R0 threshold.
  https://doi.org/10.1098/rspa.1927.0118
  Caveat: deterministic ODEs; homogeneous mixing.

- **[21] Wikipedia, "Rumor spread in social network."**
  Supports: diffusion of rumors on networks and the use of SIR-like models for rumors.
  https://en.wikipedia.org/wiki/Rumor_spread_in_social_network
  Caveat: stub-level; primary results need the cited papers.

- **[22] Wikipedia, "Voter model."**
  Supports: the linear voter model, clustering vs coexistence by dimension, and the
  threshold voter model results.
  https://en.wikipedia.org/wiki/Voter_model
  Caveat: mathematical (infinite lattices); social interpretation is ours.

- **[23] Holley, R. A. & Liggett, T. M. (1975). "Ergodic Theorems for Weakly Interacting Infinite Systems and the Voter Model." *Annals of Probability* 3(4), 643-663.**
  Supports: the voter model definition and clustering in d ≤ 2.
  https://doi.org/10.1214/aop/1176996306
  Caveat: infinite-lattice results.

- **[24] Liggett, T. M. (1994). "Coexistence in Threshold Voter Models." *Annals of Probability* 22(2), 764-802.**
  Supports: threshold voter model coexistence/fixation results.
  https://doi.org/10.1214/aop/1176988729
  Caveat: infinite-lattice results.

- **[25] DeGroot, M. H. (1974). "Reaching a Consensus." *Journal of the American Statistical Association* 69(345), 118-121.**
  Supports: the DeGroot averaging model and convergence to consensus.
  https://doi.org/10.2307/2285509
  Caveat: fixed weights; always converges.

- **[26] Friedkin, N. E. & Johnsen, E. C. (2009). *Social Influence Network Theory.* Cambridge University Press.**
  Supports: the Friedkin-Johnsen model with anchoring/prejudice and non-consensus
  equilibria.
  https://doi.org/10.1017/CBO9780511976735
  Caveat: book; calibration is data-intensive.

- **[27] Hegselmann, R. & Krause, U. (2002). "Opinion Dynamics and Bounded Confidence: Models, Analysis, and Simulation." *Journal of Artificial Societies and Social Simulation* 5(3).**
  Supports: bounded confidence averaging and polarisation/fragmentation outcomes.
  https://jasss.soc.surrey.ac.uk/5/3/2.html
  Caveat: homogeneous threshold; no content.

- **[28] Deffuant, G., Neau, D., Amblard, F. & Weisbuch, G. (2000). "Mixing Beliefs Among Interacting Agents." *Advances in Complex Systems* 3(1-4), 87-98.**
  Supports: the Deffuant bounded-confidence variant (pairwise averaging).
  https://doi.org/10.1142/S0219525900000078
  Caveat: pairwise; convergence depends on μ and ε.

- **[29] Axelrod, R. (1997). "The Dissemination of Culture: A Model with Local Convergence and Global Polarization." *Journal of Conflict Resolution* 41(2), 203-226.**
  Supports: the culture-dissemination model and emergent cultural regions.
  https://doi.org/10.1177/0022002797041002001
  Caveat: traits are arbitrary symbols; no power or institutions.

- **[30] Wikipedia, "Bounded rationality."**
  Supports: Simon's satisficing, heuristics, epsilon-optimization, and ecological
  rationality.
  https://en.wikipedia.org/wiki/Bounded_rationality
  Caveat: encyclopedia summary.

- **[31] Simon, H. A. (1955). "A Behavioral Model of Rational Choice." *Quarterly Journal of Economics* 69(1), 99-118.**
  Supports: satisficing, aspiration levels, and bounded rationality's origin.
  https://doi.org/10.2307/1884852
  Caveat: foundational essay; not a simulation algorithm.

- **[32] Gigerenzer, G. & Selten, R. (eds.) (2002). *Bounded Rationality: The Adaptive Toolbox.* MIT Press.**
  Supports: fast-and-frugal heuristics and ecological rationality.
  https://mitpress.mit.edu/9780262571647/bounded-rationality/
  Caveat: book; heuristic-specific results.

- **[33] Kahneman, D. & Tversky, A. (1974). "Judgment under Uncertainty: Heuristics and Biases." *Science* 185(4157), 1124-1131.**
  Supports: availability, representativeness, and anchoring heuristics.
  https://doi.org/10.1126/science.185.4157.1124
  Caveat: laboratory biases; ecological validity debated.

- **[34] Rubinstein, A. (1997). *Modeling Bounded Rationality.* MIT Press.**
  Supports: explicit decision procedures and epsilon-optimization.
  http://arielrubinstein.tau.ac.il/book-br.html
  Caveat: book; formal but not population-scale.

- **[35] Wikipedia, "Trust (social sciences)."**
  Supports: trust as a social phenomenon and its role in information acceptance.
  https://en.wikipedia.org/wiki/Trust_(social_sciences)
  Caveat: broad; not a computational model.

- **[36] Hovland, C. I., Janis, I. L. & Kelley, H. H. (1953). *Communication and Persuasion.* Yale University Press.**
  Supports: source credibility as expertise × trustworthiness.
  https://archive.org/details/communicationper00hovl
  Caveat: mid-century experiments; modern replications vary.

- **[37] Castelfranchi, C. & Falcone, R. (2010). *Trust Theory: A Socio-Cognitive and Computational Model.* Wiley.**
  Supports: trust as a cognitive state, trust propagation, and computational trust.
  https://www.wiley.com/en-us/Trust+Theory-p-9780470028797
  Caveat: book; full model is heavy for populations.

- **[38] Wikipedia, "Reputation system."**
  Supports: reputation aggregation and its vulnerabilities (collusion, sybils).
  https://en.wikipedia.org/wiki/Reputation_system
  Caveat: encyclopedia summary.

- **[39] Wikipedia, "Social choice theory."**
  Supports: preference aggregation, majority vs arbitration, and discursive-dilemma
  parallels.
  https://en.wikipedia.org/wiki/Social_choice_theory
  Caveat: voting-focused; belief merging is an analogue.

- **[40] Daley, D. J. & Kendall, D. G. (1964). "Epidemics and Rumours." *Nature* 204, 1118.**
  Supports: the rumor model with stiflers; final reach below 100%.
  https://doi.org/10.1038/2041118a0
  Caveat: classic; simplified.

- **[41] Wikipedia, "Rumor."**
  Supports: rumor definition and basic spread characteristics.
  https://en.wikipedia.org/wiki/Rumor
  Caveat: general; not a model.

- **[42] Marsh, S. P. (1994). *Formalising Trust as a Computational Concept.* PhD thesis, University of Stirling.**
  Supports: trust as a continuous value in [-1, 1] with a threshold for cooperation;
  trust propagation through networks with decay.
  https://scholar.google.com/scholar?q=Marsh+1994+Formalising+Trust+as+a+Computational+Concept
  Caveat: doctoral thesis; the continuous-value formalisation is one of several and is
  heavier than a scalar-per-source model.