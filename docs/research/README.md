# Research

Reference notes for the procedural world simulation: mechanisms, numbers with
sources, and what they imply for a simulation. These are resources, not
specifications. The product direction is in
[`../world-sim/docs/vision.md`](../../../world-sim/docs/vision.md); the
generator's design rules are in [`../../CLAUDE.md`](../../CLAUDE.md).

## How to read this tree

Every category is a folder, and every sub-category is a pair of files:

- `<sub-category>.md` - the research note. Bracketed numbers such as `[1]`
  refer to the numbered entries in the matching sources file.
- `<sub-category>-sources.md` - the annotated works cited: what each source
  supports, with URLs.

Every note ends with **"What matters for a simulation"**: mechanisms worth
modeling, what to simplify, what to ignore, and concrete numbers or priors
where they exist. Most notes also end with **"Suggested finer sub-categories"**
where the subject is larger than one paper.

Uncertain and contested figures are marked in the notes as estimates. Numbers
come from primary and secondary sources and were not all independently
re-fetched; trust a figure's source entry, and check it before relying on
exact values.

## Index

### Physical world and setting

| Category | Sub-categories | Covers |
|---|---|---|
| [economy/](economy/) | [agriculture](economy/agriculture.md), [pastoralism-and-wild-food](economy/pastoralism-and-wild-food.md), [trade-and-money](economy/trade-and-money.md), [surplus-and-storage](economy/surplus-and-storage.md) | Food, farming, herding, foraging, markets, money, credit, storage, famine buffers |
| [demography/](demography/) | [settlement-siting](demography/settlement-siting.md), [settlement-size-and-urbanism](demography/settlement-size-and-urbanism.md), [population-dynamics](demography/population-dynamics.md), [migration-and-displacement](demography/migration-and-displacement.md) | Where and how big settlements are, births and deaths, migration |
| [climate/](climate/) | [seasons-and-winds](climate/seasons-and-winds.md), [climate-anomalies](climate/climate-anomalies.md), [storms-and-hazards](climate/storms-and-hazards.md), [climate-and-society](climate/climate-and-society.md) | Seasons, monsoons, ENSO, volcanic winters, storms, harvest and society |
| [health/](health/) | [nutrition-and-stature](health/nutrition-and-stature.md), [disease-and-mortality](health/disease-and-mortality.md), [medicine-and-healing](health/medicine-and-healing.md), [sanitation-and-living-conditions](health/sanitation-and-living-conditions.md) | Diet, disease, plagues, medicine, water and housing |
| [magic/](magic/) | [historical-magic-beliefs](magic/historical-magic-beliefs.md), [magic-economy-and-war](magic/magic-economy-and-war.md), [magic-knowledge-and-institutions](magic/magic-knowledge-and-institutions.md), [magic-fantasy-prior-art](magic/magic-fantasy-prior-art.md) | Historical magical practice, how magic would change economy and war, knowledge and institutions, fantasy prior art |

### People and institutions

| Category | Sub-categories | Covers |
|---|---|---|
| [governance/](governance/) | [state-formation](governance/state-formation.md), [legitimacy-and-succession](governance/legitimacy-and-succession.md), [tax-and-administration](governance/tax-and-administration.md), [law-and-justice](governance/law-and-justice.md) | How polities form, how rule is accepted, taxation, law and courts |
| [conflict/](conflict/) | [mobilization-and-armies](conflict/mobilization-and-armies.md), [campaigns-and-sieges](conflict/campaigns-and-sieges.md), [conquest-and-occupation](conflict/conquest-and-occupation.md), [diplomacy-and-treaties](conflict/diplomacy-and-treaties.md) | Raising armies, logistics, battles, sieges, conquest, diplomacy, treaties |
| [culture/](culture/) | [kinship-and-marriage](culture/kinship-and-marriage.md), [language-and-ethnicity](culture/language-and-ethnicity.md), [class-status-and-gender](culture/class-status-and-gender.md), [customs-art-and-storytelling](culture/customs-art-and-storytelling.md) | Families and kinship, languages, identity, class, gender, rituals, arts |

### Knowledge, technology, and building the simulation

| Category | Sub-categories | Covers |
|---|---|---|
| [information/](information/) | [transport](information/transport.md), [records](information/records.md), [power](information/power.md), [games](information/games.md), [religions](information/religions.md), [synthesis](information/synthesis.md) | How information moves, becomes record and belief, drives decisions, and is modeled by games |
| [technology/](technology/) | [innovation-and-diffusion](technology/innovation-and-diffusion.md), [materials-and-tools](technology/materials-and-tools.md), [agriculture-and-transport-tech](technology/agriculture-and-transport-tech.md), [knowledge-and-learning](technology/knowledge-and-learning.md) | How technologies emerge, spread, and are lost; materials; farming and transport; learning and literacy |
| [simulation/](simulation/) | [architectures](simulation/architectures.md), [datasets-and-calibration](simulation/datasets-and-calibration.md), [belief-and-decision-models](simulation/belief-and-decision-models.md), [narrative-and-query](simulation/narrative-and-query.md) | Discrete-event, agent-based, and multi-scale designs; datasets to calibrate against; belief and decision models; explainable queries and narrative |

### Reference papers

[papers/](papers/) holds [papers.md](papers/papers.md), the citations and
download links for the terrain-generation papers (Cordonnier et al. 2016;
Cortial et al. 2019; Tzathas et al. 2024). The PDFs sit beside it but are
git-ignored.
