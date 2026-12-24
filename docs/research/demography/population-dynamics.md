# Population dynamics

> Research note, not a specification. How human populations grow, shrink, and
> stabilize: household structure, birth and death rates, infant and child
> mortality, life expectancy, marriage age, carrying capacity, crashes from
> famine and disease, fertility control, sex ratios, and age structure.
> Figures tagged `(estimate)` or `(contested)` are not direct measurements.
> Sources are keyed in `population-dynamics-sources.md`; a bracketed number
> such as `[12]` refers to that entry.

Units: people per km²; births/deaths per 1,000 population per year; infant
mortality per 1,000 live births; life expectancy in years; total fertility
rate (TFR) in children per woman; household size in persons; marriage age in
years; dependency ratio as dependents per 100 working-age (15-64). Population
estimates in millions unless stated.

## The problem

A world simulation needs population to be a *consequence* of mechanisms, not
a label. Population size emerges from births, deaths, migration, and the
resources and disease environment that drive them. The core quantities are:

- **Birth rate** (crude births per 1,000/year) and **total fertility rate**
  (children per woman).
- **Death rate** (crude deaths per 1,000/year), split by age and cause.
- **Infant and child mortality** (deaths before age 1 and before age 15).
- **Life expectancy at birth**.
- **Household size and structure** (nuclear vs extended; persons per household).
- **Marriage age** and **proportion married** (which gates fertility).
- **Carrying capacity** (people supportable per unit area by a given economy).
- **Sex ratio** and **age structure** (which drive future births and deaths).
- **Crashes** (famine, epidemic, war) and **recovery**.
- **Migration** (see the companion note `migration-and-displacement.md`).

The single most important fact for a simulation: for almost all of human
history, birth rates were high (~30-50 per 1,000) and death rates nearly
matched them, so populations grew at ~0.04% per year [18][19]. High
fertility was less a choice than a necessity to offset ~50% child
mortality [1], though deliberate fertility controls also existed (§5).
Progress against mortality is a recent, rapid, and unprecedented break from
this pattern [1].

## Master table: pre-industrial demographic regime

| Variable | Typical pre-industrial value | Range / notes | Source |
|----------|------------------------------|---------------|--------|
| Crude birth rate | 30-50 per 1,000 | 40/1,000 claimed for Hellenistic/Roman | [8][9] |
| Crude death rate | 30-50 per 1,000 | matched birth rate in steady state | [8][9] |
| Total fertility rate | 4.5-7 children/woman | 4.5-6.5 typical; up to 8 in France 1740-69 | [1][15][17] |
| Infant mortality (first year) | ~200-300 per 1,000 | ~27% average across historical sample | [1] |
| Child mortality (to age 15) | ~45-55% | ~50% across cultures/eras | [1] |
| Life expectancy at birth | 20-35 years | 20-30 typical; 33 Europe, 35 Americas in 1800 | [5][6][7][46] |
| Household size | 4.5-6 persons | 4.75 England 1574-1821; up to 20-30 in some joint families | [39][40][41][42] |
| Marriage age (women) | 15-25 | 14-16 in many agrarian societies; ~23-26 in NW Europe (EMP) | [29][30] |
| Population growth | ~0.04%/year | near zero for millennia; spikes after crises | [18] |
| Hunter-gatherer density | 0.01-0.5 per km² | 20-50% of carrying capacity typically | [26][27] |
| Women of reproductive age (15-49) | ~20-25% of population | estimate from age structure | [31][32] |
| Dependency ratio | ~70-90 dependents per 100 working-age | broad-based pyramid | [31][32][58] |
| Urban share (pre-industrial) | <10-15% | cities as demographic sinks | [1][51] |

## Mechanisms

### 1. The demographic transition

The classic four-stage model [13][14]:

1. **High stationary**: high birth rate, high death rate, slow growth.
2. **Early expanding**: death rate falls (sanitation, food, medicine), birth
   rate stays high, rapid growth.
3. **Late expanding**: birth rate falls (urbanization, education, contraception,
   child survival), growth slows.
4. **Low stationary**: both low; growth near zero or negative.

A fifth stage (declining) is sometimes added where births fall below deaths.
The transition took ~150 years in Europe (mortality fell from ~1800, fertility
from ~1870-1920) [13]. In Asia, Africa, and Latin America it began later and
faster, often compressed into 30-60 years after 1950, driven by imported
medicine and public health rather than by income growth [13]. East Asian TFR
fell from ~6 in 1950 to 1.7 by 2010 [16].

### 2. Malthusian dynamics

In the Malthusian view, population grows faster than food supply; rising
population presses on fixed land, wages fall, and mortality rises until
equilibrium [23]. Evidence: pre-industrial England's real wages and
population moved inversely; population growth absorbed productivity gains
[8]. The trap: any surplus is eaten by more people, not by higher living
standards, until technology or institutions break the loop [23].

### 3. Boserupian dynamics

Boserup reversed causality: population growth *causes* agricultural
intensification (shorter fallow, irrigation, multi-cropping), raising
carrying capacity [24][25]. Evidence from Bangladesh and elsewhere: as
density rises, labour and fertilizer use rise and yields rise [24]. The two
views are not mutually exclusive: Malthus dominates when land is fixed and
technology stagnant; Boserup dominates when intensification is possible
[24][25].

### 4. Mortality shocks

Pre-industrial populations were regulated more by death than by birth.
Crashes came from famine, epidemic, and war, often in combination:

- **Black Death (1347-53)**: killed ~30-60% of Europe's population; world
  population fell from ~475 million to 350-375 million [20][21] (note: [3]
  gives ~443 million for 1340 and 350-374 million for 1400; the pre-plague
  figure varies by source).
- **Great Famine (1315-17)**: 5-10% of Europe [22].
- **Northern Chinese Famine (1876-79)**: 9.5-13 million dead of ~108 million
  in the affected area [45].
- **Recovery** took generations: England's population did not regain its
  1300 level until ~1600 [20].

Crashes also had economic after-effects: labour scarcity raised wages and
weakened serfdom in post-Black-Death Europe [20].

Famine mortality is not linear: a shortfall of ~10-20% in grain can raise
death rates several-fold (estimate), because distribution, not just
availability, fails, and disease follows malnutrition [45][53]. Recovery typically takes
1-3 generations (25-75 years) when the underlying economy survives
[20][45].

### 5. Fertility controls

Pre-modern fertility was not purely "natural." Mechanisms [17][47][48][55]:

- **Marriage timing and celibacy**: the European Marriage Pattern (late
  marriage ~23-26 for women, high celibacy) cut fertility without
  contraception [29][30].
- **Coitus interruptus (withdrawal)**: widely used and socially accepted in
  many societies [47][48].
- **Abortion and infanticide**: documented in most societies; sex-selective
  infanticide in parts of Asia [35][36][56].
- **Abstinence**: postpartum abstinence (often 1-3 years) common in Africa
  and parts of Asia, spacing births [47].
- **Breastfeeding**: extended nursing (often 2-3 years) suppresses ovulation
  via lactational amenorrhoea; a major natural fertility regulator [47][55].
- **Herbal/chemical methods**: of variable and mostly unproven efficacy
  [47][48].

Marital fertility (births per married woman) was typically 5-8; the gap
between marital and total fertility came from marriage timing and celibacy
[15][29].

### 6. Sex ratios

Natural sex ratio at birth is ~105 males per 100 females [35][59]. Distortions:

- **Female infanticide and neglect** in son-preference societies (parts of
  China, India, South Korea, the eastern Mediterranean) produced male-biased
  child sex ratios and "missing women"; son-preference regions reached 110-130
  males per 100 females at birth in the 20th century [35][36][37][56].
- **Maternal mortality** removed women of reproductive age.
- **War and migration** skewed adult sex ratios (male losses in war; male
  out-migration) [54][59].

Effects: "bare branches" (unmarriageable men), social instability, altered
household formation, and pressure on marriage markets [36][37].

### 7. Age structure

Pre-industrial populations were young: ~40-45% under 15, ~5% over 60, median
age ~20-25 [31][32][33]. High fertility and high child mortality together
produced a broad-based pyramid [31][32]. The elderly were rare: in
pre-industrial England only ~5-7% were 65+ [33], so there was little
"retirement" and labour/status systems reflected that scarcity. Age structure
determines future births (women of reproductive age) and labour supply.

Dependency ratios were high: roughly 70-90 dependents (under 15 plus 65+) per
100 working-age adults [31][32][58]. Women aged 15-49 were ~20-25% of the
population and carried essentially all births [31][32].

### 8. Carrying capacity

Carrying capacity is not a fixed number; it depends on technology, diet, and
land quality [26][27]:

- **Hunter-gatherers**: 0.01-0.5 people/km²; groups typically at 20-50% of
  carrying capacity [26][27].
- **Pre-industrial agriculture**: 10-100+ people/km² of arable; densest
  regions (Nile, Ganges, Yangtze, Mesoamerica) reached hundreds per km²
  [27][44].
- **Pastoralists**: very low density, mobility-dependent.
- **Intensification** (irrigation, terracing, multi-cropping) raised capacity
  but with diminishing returns and higher labour input [24].

Carrying capacity also varies by biome and disease environment: tropical
regions with malaria or yellow fever often supported lower effective
densities than their soil suggested (estimate) [27][38].

### 9. Polygyny and marriage systems

Marriage systems varied sharply and affected fertility and household size
[28][29][30][50]:

- **Monogamy** (NW Europe, East Asia officially): one wife; fertility gated
  by marriage timing and celibacy.
- **Polygyny** (much of sub-Saharan Africa, parts of the Islamic world,
  elite polygyny in China/India): one man, multiple wives; common where
  female labour was valuable and male mortality/migration skewed sex ratios.
  Prevalence among married men was often 10-30% in polygynous societies
  (estimate), but most men had one wife [50].
- **Polyandry** (rare; parts of Tibet, South India): one woman, multiple
  husbands; associated with scarce land and fraternal inheritance.
- **Effects**: polygyny can lower per-wife fertility (less frequent coitus
  per wife) but raises total household births; it also concentrates wives
  among wealthy men, leaving "bare branches" [50].

### 10. Urban penalty and disease environment

Pre-industrial cities were demographic sinks: deaths exceeded births, and
populations were sustained by in-migration [1][38][51] (see
`settlement-size-and-urbanism.md` §4.2 and §8 for urban density and size
ceilings). Causes: density, poor sanitation, water contamination, and imported
infections [1][38]. Infant and child mortality ran higher in cities than in
the surrounding countryside (estimate) [38]. Regions with endemic malaria,
yellow fever, or other vector-borne disease carried a persistent mortality
penalty that lowered life expectancy below what nutrition alone would predict
(estimate) [38][43].

### 11. War and violence

War killed directly (battle, siege, massacre) and indirectly (famine,
disease, displacement). It skewed adult sex ratios toward women, delayed
marriage, and could depress fertility for a generation [54]. In many
pre-modern societies war was a leading cause of adult male death and a
regulator of population pressure [54].

### 12. Slavery and forced labour

Slavery shaped demography in both source and destination regions
[52]. The scale, routes and mortality of the Atlantic trade are tabulated in
`migration-and-displacement.md` §4.2 and §4.3; demographic effects in brief:

- **Atlantic slave trade**: ~9.4-12.6 million Africans embarked, 1501-1866;
  ~1.8-2.2 million died on the crossing (~14-15%) [52].
- **Source regions** (West/Central Africa) lost working-age adults, skewing
  sex ratios and slowing growth; the trade selected for young adults
  [52].
- **Destination regions** (Americas) relied on continuous importation because
  enslaved populations often had deaths exceeding births under plantation
  regimes; natural increase only came later and in some regions [52].
- **Other slave systems** (Roman, Islamic, Indian Ocean) moved millions more,
  though documentation is thinner [52].

### 13. Migration

Migration redistributes population and changes age structure at origin and
destination; see `migration-and-displacement.md` §5 for mechanisms and sources.
Key demographic effects: labour loss and ageing at origin; rejuvenation and
growth at destination; remittances that can raise consumption and survival at
origin [15].

## World population through time

| Year | Population (millions, selected estimates) | Notes |
|------|-------------------------------------------|-------|
| 10,000 BCE | 1-10 | hunter-gatherer era [3] |
| 1 CE | 170-400 | range across sources; ~300 best guess | [3][4] |
| 1000 CE | 254-345 | | [3][4] |
| 1340 CE | ~443 | pre-Black Death peak ([21] cites ~475) | [3][21] |
| 1400 CE | 350-374 | post-Black Death trough | [3][21] |
| 1500 CE | 425-540 | | [3] |
| 1700 CE | 600-679 | | [3] |
| 1800 CE | 813-1,125 | transition begins in Europe | [3] |
| 1900 CE | 1,550-1,762 | | [3] |
| 1950 CE | 2,400-2,558 | | [3] |
| 2000 CE | ~6,100 | | [3] |

Estimates vary by a factor of 2-3 for ancient periods; treat as order of
magnitude [3][4].

## Regional life expectancy

| Region | Pre-1600 (estimate) | 1800 | 1900 | Notes |
|--------|---------------------|------|------|-------|
| Europe | 20-30 (20-35) | ~33 | ~43 | transition starts ~1800 [5][6][8][46] |
| Americas | 20-30 | ~35 | ~47 | | [5][6] |
| Asia | 20-30 | 26-28 | ~32 | | [5][6] |
| Africa | 20-30 | 26-28 | ~31 | tropical disease penalty (estimate) [5][6][38][43] |
| Global | 20-30 | ~29 | ~32 | | [5][7] |

Pre-1600 figures are scholarly estimates, not measurements; confidence is
low [5]. Regional variation within "Africa" and "Asia" was large: tropical
lowlands with malaria carried lower life expectancy than highlands or
temperate zones (estimate) [38][43].

## Mortality detail

### Infant mortality (first year)

| Context | Rate per 1,000 live births | Source |
|---------|----------------------------|--------|
| Historical average (2500 BCE-1800s, 43 cultures) | ~270 | [1] |
| Pre-industrial England (1580-1800) | ~180 | [11] |
| Colyton, England (1538-1837) | 120-200 | [12] |
| Hunter-gatherer samples | ~268 | [1] |
| Indian Knoll (Kentucky, ~2500 BCE) | ~300 | [1][2] |
| Neanderthals | ~280 | [2] |
| Sweden (1750-1780) | ~200-250 (under-15 40%) | [1] |
| Parts of Asia/Africa (pre-modern, estimate) | ~150-200 | [38] |
| 1950 global | ~150 | [1] |
| Today (global) | <30 | [1] |

Infant mortality includes neonatal deaths; stillbirths are often unrecorded,
so true rates may be higher [1].

### Child mortality (to age 15)

~50% across the historical sample, with small variation by culture and era
[1]. This is the single most robust pre-modern demographic fact. It implies
that a woman needed ~4-5 births just to replace herself and her partner.

Urban children faced higher mortality than rural children (estimate) [38].

### Maternal mortality

Lifetime risk for a married woman in 1550-1800 England: ~5.6% (1 in 18)
[10][57]. Elite women somewhat lower (~1.2% per birth) [10][57]. In high-fertility
societies a woman might face 6-8 births, so cumulative risk was substantial.
Maternal mortality was a major cause of adult female death and a driver of
"missing women" [10][36].

## Fertility and birth rates

| Context | TFR (children/woman) | Crude birth rate | Source |
|---------|----------------------|------------------|--------|
| Pre-modern typical | 4.5-6.5 | 30-50/1,000 | [15][17] |
| France (1740-69, married women) | ~8 | | [1] |
| Sweden (1750-80, married women) | 7.62 | | [1] |
| Bavaria (1750+, married women) | 5.6 | | [1] |
| Hellenistic/Roman (claimed) | | 40/1,000 | [9] |
| East Asia 1950 | ~6 | | [16] |
| Sub-Saharan Africa (pre-transition, estimate) | 5-7 | | [15][17][50] |
| Latin America (pre-transition, estimate) | 5-7 | | [15][34] |
| Global 2020s | ~2.3 | | [34] |

### Fertility by marriage system

| System | Typical TFR (per woman) | Notes |
|--------|-------------------------|-------|
| Late-marriage monogamy (NW Europe) | 4-5 | marriage age 23-26; high celibacy [29][30] |
| Early-marriage monogamy (much of Asia/Europe) | 5-7 | marriage age 15-18 [29][30] |
| Polygyny (sub-Saharan Africa) | 5-7 (per woman) | per-wife fertility somewhat lower; total household births higher [50] |
| Post-transition (modern) | 1-3 | contraception, education, child survival [13][34] |

## Household size and structure

| Society / period | Mean household size | Structure | Source |
|------------------|---------------------|-----------|--------|
| England 1574-1821 (100 communities) | 4.75 | mostly nuclear | [41] |
| England (Wall, 409 settlements) | ~4.75 (1600-1900) | nuclear | [39][40] |
| Japan (Tokugawa-era county; earlier periods incl. 8th-9th c.) | variable; 20-30 in earlier periods | extended/joint | [41][42] |
| US 1900 | 4.6 | | [39] |
| US 1940 | 3.67 | | [39] |
| US 2020s | ~2.5 | nuclear | [39] |
| Many agrarian societies | 5-8 | extended (patrilocal) | [28][40] |
| Sub-Saharan Africa (polygynous) | 6-12+ | extended, co-wives | [28][50] |
| South Asia (joint family) | 6-10+ | extended, patrilocal | [28][40] |

Structure varies by inheritance system: impartible inheritance (NW Europe)
favoured nuclear households; partible inheritance and joint-family systems
(South Asia, East Asia, much of Africa) favoured extended households
[28][40]. Hunter-gatherers were mostly nuclear or small extended bands
[28].

## Marriage age

| Region / period | Women | Men | Notes | Source |
|-----------------|-------|-----|-------|--------|
| Medieval/early modern NW Europe (EMP) | 23-26 | 26-28 | late, high celibacy | [29][30] |
| Medieval Europe (general) | 12-18 common; legal 12-14 | 14-18 | | [29][30] |
| Qing China (Beijing, 17th c.; imperial family) | 15.5-19 | | | [30][49] |
| Qing China (by 1840) | 22 | | | [30] |
| Slavic/Eastern Europe | 13-15 | | early, universal marriage | [30] |
| Many agrarian societies (Africa, South Asia) | 15-18 | | | [30] |
| Modern NW Europe | 30-35 | | | [30] |

Marriage age is a powerful fertility lever: delaying women's first birth from
~16 to ~24 substantially reduces lifetime fertility (estimate) [15][29].

## Carrying capacity and density

| Economy | Density (people/km²) | Notes | Source |
|---------|----------------------|-------|--------|
| Hunter-gatherer | 0.01-0.5 | 20-50% of carrying capacity typically | [26][27] |
| Pastoralist | 0.1-5 | mobility-dependent | [27] |
| Pre-industrial agriculture (general) | 10-100+ | arable land basis | [27][44] |
| Dense river valleys (Nile, Ganges, Yangtze) | 100-300+ | irrigation, multi-cropping | [27][44] |
| Tropical (malaria-endemic, estimate) | lower than soil suggests | disease penalty | [27][38] |
| Modern (global average) | ~64 | | [27] |

## Slice through the ages

### Prehistory (before writing, to ~3000 BCE)

- Populations grew at ~0.04%/year globally [18]; local growth could be
  faster after the Neolithic.
- Hunter-gatherers: high child mortality (~50% to puberty) [1]; density
  0.01-0.5/km² [26][27]; small nuclear bands.
- Neolithic transition: agriculture raised carrying capacity 10-100x but
  initially worsened health (disease, nutrition) in some regions [27].
- Fertility likely 4.5-6; breastfeeding and postpartum abstinence spaced
  births [47][55].
- Regional gamut: independent transitions in the Fertile Crescent, China,
  Mesoamerica, the Andes, and sub-Saharan Africa (savanna agriculture);
  Oceania and Australia remained hunter-gatherer [27][44].

### Ancient (c. 3000 BCE - 500 CE)

- First states: populations concentrated in river valleys; densities
  100-300+/km² [27][44].
- Claimed rates for Hellenistic/Roman: birth 40/1,000, death 36/1,000, plus
  ~10% infanticide raising death to 40/1,000 (contested) [9].
- Roman Italy population ~6-8 million at peak (estimate); empire-wide
  ~50-60 million (estimate) [4].
- China (Han): population ~50-60 million at peak (estimate) [4].
- India (Mauryan): large but poorly estimated [4].
- Mesoamerica and the Andes: high densities (hundreds per km² in lake basins)
  with intensive agriculture (estimate) [27][44].
- Sub-Saharan Africa: lower densities, Bantu expansion spreading farming
  (see `migration-and-displacement.md` §3.1) [27].
- Infant mortality still ~25-30%; life expectancy ~20-30 [1][5].
- Household structure: extended/patrilocal in most agrarian societies;
  nuclear in some [28].

### Medieval (c. 500-1450 CE)

- European population grew from ~30 million (500) to ~70-80 million (1300),
  then crashed 30-60% with the Black Death [3][20][21].
- Marriage age: NW Europe late (23-26 women) via the European Marriage
  Pattern; Southern/Eastern Europe earlier (15-18) [29][30].
- Household size ~4.75 in NW Europe (nuclear); larger extended households
  elsewhere [39][40][41].
- Islamic world, India, China: high fertility, high mortality, large
  populations; China reached ~100 million by 1200 (estimate) [3][4].
- Sub-Saharan Africa: continued Bantu settlement, iron-working agriculture,
  and (later) trans-Saharan and Indian Ocean slave trades [4][52].
- Americas: complex societies (Maya, Aztec, Inca) with high densities in
  basins; much of the continents at lower density [27][44].
- Oceania: Polynesian settlement of Remote Oceania completed by ~1200-1300;
  small island populations with chiefly redistribution [28].
- Child mortality still ~50% [1].

### Early modern (c. 1450-1800)

- Global population ~425-540 million (1500) to 813-1,125 million (1800)
  [3].
- Americas: collapse of indigenous populations (disease) by 80-95% in many
  regions (estimate, contested) [3][20][52].
- NW Europe: birth/death rates ~30-40/1,000; life expectancy 30-40 in the
  18th century [8][11].
- China (Qing): population ~150-300 million by 1800 (estimate), growing
  fast [3][4][49].
- India: ~100-200 million (estimate) [3][4].
- Africa: ~100 million, with slave trade demographic effects (contested)
  [3][52].
- Oceania: Aboriginal Australia and Pacific islands at low density, high
  mobility [26][27].

### Modern (c. 1800-present)

- Demographic transition: mortality fell first (sanitation, vaccines, food),
  then fertility [13].
- Global child mortality fell from ~50% (pre-1850) to ~4% today [1].
- Global population growth peaked at ~2.1%/year in 1962; now ~0.84%/year
  [19].
- TFR fell from 4.5-7 to ~2.3 globally; below replacement in many regions
  [15][34].
- Life expectancy doubled: from ~30 to ~73 globally [5][6].
- Sub-Saharan Africa: transition latest; TFR still ~4-5 in many countries
  (estimate) [34].

## Regional and cultural variation

| Region | Key features |
|--------|--------------|
| **Europe (NW)** | Late marriage, high celibacy, nuclear households, lower fertility; EMP [29][30] |
| **Europe (S/E)** | Earlier marriage, extended households, higher fertility [29][30] |
| **East Asia (China, Japan, Korea)** | Extended/joint families, patrilocal, son preference, high density [28][30][36] |
| **South Asia** | Joint families, early marriage, high fertility, son preference [28][30][36] |
| **Africa (sub-Saharan)** | Polygyny common, postpartum abstinence, extended kin networks, high fertility [28][47][50] |
| **Americas (pre-contact)** | Varied: Aztec/Inca high density; many societies lower density [27][44] |
| **Oceania (Polynesia)** | Extended households, chiefly redistribution, breadfruit storage [28] |
| **Australia (Aboriginal)** | Small bands, low density, high mobility [26][27] |
| **Middle East / Islamic world** | Polygyny permitted, early marriage common, high fertility in many periods [29][30][50] |

## What matters for a simulation

### Mechanisms worth modeling

1. **Births as a function of married women of reproductive age**, with TFR
   4.5-6.5 in pre-transition regimes and marriage age as the main lever
   [15][17][29].
2. **Child mortality ~50% to puberty** as the default pre-modern value, with
   variation by disease environment and nutrition [1].
3. **Malthusian feedback**: population growth presses on food supply, raising
   mortality and lowering fertility via marriage delay [23].
4. **Boserupian feedback**: rising density triggers intensification, raising
   carrying capacity [24][25].
5. **Demographic transition**: mortality falls first (sanitation, food,
   medicine), fertility follows after a lag [13].
6. **Household formation**: marriage age and household structure (nuclear vs
   extended) as first-class variables affecting fertility and labour
   [28][29].
7. **Sex ratio and age structure**: track women 15-49 for births; track age
   cohorts for labour and dependency [31][32].
8. **Crashes**: famine and epidemic as mortality multipliers (2-10x normal
   death rates, estimate) with multi-decade recovery [20][21][45][53].
9. **Carrying capacity** as a function of technology, land, and diet, with
   regional variation [26][27].
10. **Fertility control**: marriage timing, celibacy, breastfeeding, and
    coitus interruptus as mechanisms; not just "natural fertility" [47][48][55].
11. **Polygyny and marriage systems** as first-class variables affecting
    household size and fertility [50].
12. **Urban penalty**: cities as demographic sinks sustained by in-migration
    [1][38][51].
13. **War and slavery** as demographic shocks with sex-ratio effects
    [52][54].

### What to simplify

- Use **a single crude birth rate and death rate per settlement** (per 1,000)
  rather than full age-specific schedules, except for tracking women 15-49.
- Use **~50% child mortality** as the pre-modern default; adjust by
  disease/nutrition modifiers rather than modeling individual diseases.
- Use **~4.5-6.5 TFR** for pre-transition; transition lowers it toward
  replacement.
- Use **a few household archetypes** (nuclear, extended, joint, polygynous)
  with associated sizes and fertility.
- Model **crashes as multipliers** on death rate with a recovery lag, not
  individual epidemics.
- Use **regional carrying capacity** as a cap with logistic growth toward it.
- Model **urban penalty** as a mortality modifier for settlements above a size
  threshold, not detailed epidemiology.

### What to ignore

- Exact age-specific mortality schedules; aggregate to child/adult/elderly.
- Individual contraceptive methods beyond marriage timing and breastfeeding.
- Modern medicine, vaccines, and sanitation unless the simulation reaches
  that era.
- Precise historical population figures; use as priors and orders of
  magnitude.
- Genetic and evolutionary dynamics.

### Concrete numbers / priors

- Crude birth rate and death rate: 30-50 per 1,000/year in pre-transition
  regimes [8][9].
- TFR: 4.5-6.5 children/woman pre-transition; ~2.3 global in the 2020s
  [15][17][34].
- Child mortality to age 15: ~50% (range ~45-55%); infant mortality
  ~200-300 per 1,000 live births in the historical sample [1].
- Life expectancy at birth: ~20-35 years pre-modern (Europe ~33, Americas
  ~35 in 1800; Asia/Africa ~26-28) [5][6].
- Household size: ~4.5-6 persons typical; 4.75 in early-modern England,
  larger extended/joint households elsewhere [39][40][41].
- Marriage age (women): 23-26 in NW Europe (EMP), 15-18 in many other
  agrarian societies [29][30].
- Dependency ratio: ~70-90 dependents per 100 working-age adults; women
  15-49 ~20-25% of population [31][32][58].
- Hunter-gatherer density: 0.01-0.5 people/km²; pre-industrial agriculture
  10-100+ people/km² of arable; dense river valleys 100-300+/km²
  [26][27][44].
- Population growth: ~0.04%/year for millennia; ~2.1%/year peak in 1962;
  ~0.84%/year in the 2020s [18][19].
- Crashes: Black Death 30-60% of Europe, Great Famine 1315-17 5-10%,
  Northern Chinese Famine 1876-79 9.5-13 million dead [20][21][22][45].

### Evidence caveat

Ancient and medieval population figures are estimates with factors of 2-3
uncertainty; child mortality figures are robust (~50%) but derived from
skeletal samples and parish registers with known biases (under-registration
of infant deaths) [1][3]. Life expectancy before 1600 is scholarly
estimate, not measurement [5]. Carrying capacity depends on unobserved
technology and diet. Treat all as priors and orders of magnitude.

## Suggested finer sub-categories

This note spans prehistory to the modern era and several distinct mechanisms.
If split, natural seams are:

- **fertility-and-marriage** (TFR, birth rates, marriage age, household
  structure, fertility control, polygyny).
- **mortality-and-life-expectancy** (infant/child mortality, life
  expectancy, maternal mortality, causes of death, urban penalty).
- **population-growth-and-carrying-capacity** (Malthus, Boserup, density,
  crashes, recovery, slavery).
- **age-structure-and-sex-ratios** (pyramids, sex ratios, missing women,
  dependency).
- **demographic-transition** (stages, regional timing, modern fertility
  decline).

Each could carry its own source list and numbers.