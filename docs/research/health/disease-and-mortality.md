# Disease and mortality

> Research note, not a specification. What killed people: endemic and epidemic
> disease, plagues, childhood mortality, life expectancy, disability, and how
> disease spread along trade and migration routes, across cultures and eras.
> Figures tagged `(estimate)` or `(contested)` are not direct measurements.
> Sources are keyed in `disease-and-mortality-sources.md`; a bracketed number
> such as `[12]` refers to that entry.

Units: deaths per 1,000 population per year; case fatality rate (CFR) as a
percentage of cases; life expectancy in years; R0 (basic reproduction number)
as secondary cases per primary case in a fully susceptible population; herd
immunity threshold (HIT) as a percentage of the population immune; mortality
rate as deaths per 100,000 population per year. Population estimates in
millions unless stated. Dates CE unless stated.

Companion notes in this category: [`nutrition-and-stature.md`](nutrition-and-stature.md),
[`medicine-and-healing.md`](medicine-and-healing.md),
[`sanitation-and-living-conditions.md`](sanitation-and-living-conditions.md).

## 0. Summary

1. **Pre-modern populations were regulated more by death than by birth.** Crude
   death rates of 30-50 per 1,000 per year matched crude birth rates, and
   roughly half of all children died before age 15 [1][2][15].
2. **Disease was the largest share of those deaths, and it was not uniform.** It
   varied by climate, density, diet, trade connections, and immunity history;
   a settlement's disease environment is a first-class variable [6][15][35].
3. **Transmission mode fixes geography.** Respiratory diseases track density and
   contact; water-borne diseases track sanitation and water sources;
   vector-borne diseases track climate, season, and vector habitat [3][4].
4. **Immunity is the single biggest modifier of epidemic severity.** Lifelong
   immunity for smallpox and measles; partial immunity for cholera; none for
   malaria and influenza; virgin-soil populations suffer catastrophic
   mortality [7][8][11][12].
5. **Herd immunity thresholds follow from R0:** measles 92-94% (R0 12-18),
   smallpox 75-86% (R0 4-7), influenza 50% (R0 ~2) [9][10][13][14].
6. **Endemic childhood diseases need large populations to persist.** Measles
   has a critical community size of ~250,000-500,000; below it the disease
   fades out between epidemics [3][10].
7. **Quarantine (40-day default) is the main pre-modern control.** It delays
   introduction and reduces peak, works best for short-incubation visible
   diseases (smallpox, plague), worst for asymptomatic carriers (cholera,
   typhoid) [17][18].
8. **Malnutrition and crowding are the two great CFR multipliers.** Severe
   malnutrition raises CFR 2-7x; crowding raises attack rates and R0; their
   synergy with a new pathogen is the virgin-soil catastrophe pattern
   [11][12][19][20].
9. **Disease followed trade and migration routes, usually arriving before the
   travelers who carried it.** Incubation vs. travel time filters which
   pathogens can survive a given route [36][43][47].
10. **Maternal mortality was a major killer of women of reproductive age.**
    Historical European MMR 1,000-2,800 per 100,000 births (1-2.8%); Sweden
    ~900 per 100,000 in the 18th century [51].
11. **Disability is a consequence of disease, injury, and age, with care costs.**
    Prevalence is underestimated in skeletal data; mobility impairment is the
    most visible form [22][25][26].
12. **Demographic rebound after major epidemics usually took 1-3 generations
    (25-75 years)** when the economy survived; full recovery after the Black
    Death in England took ~200 years [15].

## The problem

A world simulation needs death to be a *consequence* of mechanisms, not a label.
Pre-modern populations were regulated more by death than by birth: crude death
rates of 30-50 per 1,000 per year matched crude birth rates, and roughly half
of all children died before age 15 [1][2][15]. Disease was the largest share of
those deaths, and it was not uniform: it varied by climate, density, diet,
trade connections, and immunity history. A settlement's disease environment is
therefore a first-class variable, not a constant.

The mechanisms a simulation must get right:

- **Contagion**: person-to-person (respiratory, contact, fecal-oral), with an
  incubation and a contagious period.
- **Vectors**: mosquitoes, fleas, lice, ticks, snails, tsetse flies, which make
  a disease's geography depend on ecology, not just on human contact.
- **Immunity**: infection (often lifelong for smallpox, measles) or none
  (malaria, cholera); herd immunity thresholds; virgin-soil susceptibility.
- **Epidemic curves**: SIR dynamics; R0; generation time; exponential rise then
  depletion of susceptibles.
- **Mortality rates**: age-specific; case fatality; background vs. epidemic.
- **Quarantine and isolation**: the main pre-modern control, with a 40-day
  default and trade-offs against commerce.
- **Malnutrition and crowding**: the two biggest modifiers of whether an
  infection kills.
- **Sanitation and water**: determines fecal-oral disease load.
- **Maternal and neonatal mortality**: a major cause of death for women of
  reproductive age and infants.
- **Genetic resistance**: the signature of long exposure in a population.

## Mechanisms

### 1. Contagion and transmission modes

Disease moves by a small number of routes [3][4]:

| Route | Mechanism | Examples | Speed of spread |
|-------|-----------|----------|-----------------|
| Respiratory droplets / aerosol | coughing, sneezing, talking | smallpox, measles, influenza, tuberculosis, plague (pneumonic) | fast; days-weeks across a city |
| Fecal-oral (water/food) | contaminated water, food, hands | cholera, typhoid, dysentery | fast where water is shared; explosive |
| Contact / fomites | skin, clothing, bedding | smallpox (fomites), leprosy | moderate |
| Vector-borne | insect bite | malaria (mosquito), plague (flea), typhus (louse), yellow fever (mosquito), sleeping sickness (tsetse), leishmaniasis (sandfly) | depends on vector ecology and season |
| Zoonotic spillover | animal to human | plague (rodents), influenza (pigs/birds), yellow fever (primates) | sporadic then human-to-human |

A disease's transmission mode fixes its geography. Water-borne diseases track
water sources and sanitation; vector-borne diseases track climate, season, and
vector habitat; respiratory diseases track density and contact.

### 2. Vectors and ecology

Vectors are living organisms that carry the pathogen between human hosts [4].
Key pairings:

- **Mosquitoes** (*Anopheles*): malaria; *Aedes aegypti*: yellow fever,
  dengue, Zika, chikungunya.
- **Fleas** (rat flea *Xenopsylla cheopis*): plague (*Yersinia pestis*).
- **Body louse** (*Pediculus humanus corporis*): epidemic typhus
  (*Rickettsia prowazekii*), trench fever, relapsing fever.
- **Tsetse fly** (*Glossina*): sleeping sickness (trypanosomiasis).
- **Sandfly**: leishmaniasis.
- **Ticks**: Lyme, tularemia, tick-borne encephalitis.
- **Freshwater snails**: schistosomiasis.

Vector-borne disease is therefore an ecological phenomenon: it needs the vector,
a breeding habitat, a temperature range, and a human reservoir. Malaria, for
example, requires moderate temperatures for parasite development and rainfall
for larval habitat; its pre-intervention (c. 1900) distribution reached 64 N
and 32 S, and human control efforts later halved the land area at risk [5].
Genetic resistance markers (sickle-cell trait, Duffy-negative blood group) are
the archaeological signature of long malaria exposure in Africa and Southeast
Asia [6].

### 3. Immunity

Immunity is the single biggest modifier of epidemic severity [7][8]:

- **Lifelong immunity after infection**: smallpox, measles, yellow fever,
  cholera (partial). Survivors are removed from the susceptible pool.
- **No lasting immunity / reinfection**: malaria, influenza (antigenic drift),
  common cold, tuberculosis (latent reactivation).
- **Herd immunity threshold (HIT)**: the fraction immune needed to stop
  transmission, roughly 1 - 1/R0. For measles (R0 12-18) this is 92-94%; for
  smallpox (R0 4-7) it is 75-86%; for influenza (R0 ~2) it is 50% [9][10][13][14].
- **Virgin soil**: populations with no prior exposure have no immunity and
  suffer extreme mortality. This is the mechanism behind the Americas' collapse
  and Pacific island catastrophes [11][12].
- **Maternal antibodies**: infants are protected for ~6-12 months, which is
  why measles kills older infants and young children in endemic settings.
- **Cross-immunity**: related pathogens can confer partial protection
  (cowpox vs. smallpox; this is the basis of vaccination).
- **Critical community size**: endemic childhood diseases need a large
  population to persist. Measles fades out below ~250,000-500,000 people;
  above that it is endemic, below it epidemics arrive in waves from outside
  [3][10].

### 4. Epidemic curves and R0

The basic reproduction number R0 is the average number of secondary cases
produced by one infected individual in a fully susceptible population [10][13].
An epidemic occurs only if R0 > 1. The epidemic curve follows SIR dynamics:
exponential rise while susceptibles are abundant, peak, then decline as the
susceptible pool depletes. Key values [9][10][13][14]:

| Disease | R0 | Generation time | Notes |
|---------|-----|-----------------|-------|
| Measles | 12-18 | ~10-12 days | most contagious; needs 92-94% immunity to stop |
| Smallpox (variola major) | 4-7 (3.5-6 community; up to 10-12 with hospital spread) | ~14-17 days incubation + contagious | slow spread; hospital amplification common |
| Whooping cough | 15-17 | | |
| Chickenpox | 10-12 | | |
| Mumps | 10-12 | | |
| Rubella | 7-8 | | |
| Polio | 5-7 | | |
| Diphtheria | 5-6 | | |
| Cholera | 1-2 (up to ~5.9 with water transmission) | hours-days | two routes: direct and water-borne |
| Plague (pneumonic) | 2-3 | | bubonic is not person-to-person |
| 1918 influenza | 1.5-2.5 (some estimates 3-4) | 2-4 days | |
| 1889 influenza | ~2.1 | | |
| 1957 influenza | 1.5-1.7 | | |
| HIV | 1-6.5 | years | |
| Malaria | ~1.6 (varies) | | vectorial capacity, not direct |
| Yellow fever | 3-7 (estimate) | | vector-dependent |
| Tuberculosis | low per contact; high lifetime | years | slow, chronic |

R0 is not a biological constant: it varies with density, season, contact
patterns, and interventions [10]. Historic values (measles 12-18 from
1912-1928 US data) may be obsolete for modern populations [10].

### 5. Mortality rates and age patterns

- **Case fatality rate (CFR)**: deaths per case. Varies by pathogen, host
  condition, and care.
- **Crude death rate**: deaths per 1,000 per year. Pre-modern: 30-50 [15].
- **Age pattern**: most pre-modern deaths were children. Infant mortality
  ~200-300 per 1,000 live births; ~50% child mortality to age 15 [2].
  Epidemics often invert or skew this: smallpox kills adults too; 1918 flu
  killed 20-40 year olds preferentially; plague kills all ages.
- **Background vs. epidemic**: endemic disease (malaria, TB, childhood
  infections) is a steady drain; epidemic disease is a spike with multipliers
  of 2-10x normal death rates (estimate) [15][16].
- **Maternal mortality**: a major cause of death for women of reproductive age.
  Historical European MMR 1,000-2,800 per 100,000 births (1.0-2.8%);
  Sweden ~900 per 100,000 in the 18th century; 1 in 29 Swedish women died in
  childbirth in that era; 10% of deaths of women 15-49 were obstetric [51].
  Midwifery and its effect are in `medicine-and-healing.md`.
- **Neonatal and infant mortality**: stillbirths, tetanus, diarrhea, and
  respiratory infection dominated; breastfeeding and weaning practices were
  the main modifiers.

### 6. Quarantine and isolation

Quarantine (from Italian *quaranta*, forty) is the oldest coordinated
disease-control tool [17][18]:

- **1377**: first quarantine, in Dubrovnik (Ragusa), for ships and travelers
  from plague areas.
- **1423**: Venice opens the first permanent plague hospital (lazaretto) on
  Santa Maria di Nazareth; a second (lazaretto nuovo) in 1468 for suspected
  cases and contacts.
- **40 days** chosen (origin uncertain: Hippocratic acute illness, Pythagorean
  numerology, biblical 40 days) [17].
- **Mechanisms**: isolation of persons, fumigation and airing of goods (wool,
  cloth, leather most suspect; 48 hours in running water), bills of health
  for ships, sanitary cordons enforced by armed guards, health passes
  (*fedi di sanità*) [17][18].
- **Trade-off**: quarantine protected ports but slowed commerce and could
  starve cities. Venice in 1575 hesitated to act for economic reasons, and the
  delay worsened the toll (~1/3 of ~170,000 dead) [18].
- **Effectiveness**: quarantine cannot stop a disease already endemic, but it
  can delay introduction and reduce peak. It works best for diseases with
  visible symptoms and short incubation (smallpox, plague) and worst for
  diseases with asymptomatic carriers (cholera, typhoid) [17].

### 7. Malnutrition and crowding

These are the two great modifiers of whether an infection kills [2][19][20].
The diet and micronutrient side is in `nutrition-and-stature.md`; crowding and
living conditions in `sanitation-and-living-conditions.md`:

- **Malnutrition**: vitamin A deficiency increases measles mortality;
  protein-energy malnutrition raises CFR roughly 2-7x in hospital studies
  (RR 2.0-7.3 across multiple countries) [19]. Malnutrition also impairs
  skin and mucous membrane integrity and antibody production. However,
  community studies are mixed: in some (Guinea-Bissau), nutritional status
  did not predict measles outcome; clustering and exposure intensity mattered
  more [20]. Severely malnourished children do have higher CFR [20].
- **Crowding**: raises attack rates and R0; urban penalty (cities as
  demographic sinks) [15]. Camps, prisons, ships, and besieged cities are
  epidemic amplifiers. The 1918 flu killed at higher rates in crowded,
  deprived settings (India CFR ~10% vs. global ~2.5%) [21].
- **Synergy**: malnutrition + crowding + a new pathogen = catastrophe. This
  is the virgin-soil pattern [11][12].

### 8. Sanitation, water, and the urban penalty

The environmental substrate is specified in `sanitation-and-living-conditions.md`.

- **Fecal-oral disease** (cholera, typhoid, dysentery) tracks water quality
  and sanitation; cities with shared water sources suffered explosive outbreaks
  [3][31][32].
- **Urban penalty**: pre-modern cities were demographic sinks; mortality
  exceeded births and population was maintained by in-migration [15]. London
  in the 17th-18th centuries had life expectancy ~25-30 years despite
  national averages of ~35-40 [15].
- **Seasonality**: many diseases have seasonal peaks (measles in winter/spring
  in temperate zones; malaria in rainy seasons; cholera in warm months).
  Seasonality can raise the critical community size needed for persistence
  [10].

### 9. Genetic resistance and selection

Long exposure to a pathogen leaves genetic signatures in a population [6]:

- **Malaria**: sickle-cell trait (HbS), Duffy-negative blood group (Fy(a-b-)),
  thalassemias, G6PD deficiency are all resistance markers; their geographic
  distribution maps historic malaria endemicity in Africa and Southeast Asia
  [6].
- **Tuberculosis**: no single resistance allele dominates; resistance is
  polygenic and tied to nutrition and BCG-like exposure.
- **Smallpox**: no well-documented genetic resistance; survival was behavioral
  and immunological (inoculation).
- **Selection cost**: resistance alleles often carry costs (sickle-cell
  homozygotes suffer sickle-cell disease; Duffy-negative individuals are
  resistant to *P. vivax* but not *P. falciparum*).

### 10. Disability

Disability in pre-modern populations is documented both in skeletons and in
texts, but its prevalence is hard to estimate because many conditions leave
no bone trace [22][23]:

- **Skeletal evidence**: at Culmen (early medieval Poland), 8 of 661 skeletons
  (1.2%) show lesions indicating disability (osteomyelitis, Pott's disease,
  polio, leprosy, amputation, neoplasm); 313 more show disease lesions with
  functional impact [22]. At Estremoz (medieval Portugal), impaired
  individuals survived into adulthood with good health, implying community
  care [24].
- **Neanderthals**: widespread healed trauma; survival with severe impairment
  implies group care (food provisioning, nursing) [25].
- **Leprosy**: visible, stigmatized, but sufferers could be buried within
  community cemeteries (8th-century Hungary), implying care and acceptance
  [26].
- **Types**: mobility impairment was most commonly identifiable; blindness,
  deafness, and mental illness rarely leave skeletal traces [22].
- **Bioarchaeological caveat**: skeletal samples are not representative
  populations; disability prevalence is certainly underestimated [22][25].
- **For a simulation**: disability should be a consequence of disease, injury,
  and age, with care requirements (provisioning, assistance, accommodation)
  as a cost on households and communities [22].

## Master table: major diseases

| Disease | Pathogen | Transmission | CFR (untreated) | Key geography | Notes |
|---------|----------|--------------|-----------------|---------------|-------|
| Smallpox (variola major) | Virus | Respiratory, fomites | ~30% (ordinary); 97% (flat); 100% (hemorrhagic) | Global (endemic in Asia/Africa until 1977) | Lifelong immunity; eradicated 1980; R0 4-7 [7][8][27] |
| Smallpox (variola minor) | Virus | Respiratory | <1% (up to <5%) | Americas, parts of Africa | Milder form [7][27] |
| Measles | Virus | Respiratory | <0.1% (well-nourished); 5-10% (malnourished); >25% (virgin soil) | Global | Lifelong immunity; R0 12-18 [12][19][28] |
| Plague (bubonic) | *Y. pestis* | Flea bite (rodent) | ~30-60% | Eurasia, Africa, Americas (via ships) | Not person-to-person [29][30] |
| Plague (pneumonic) | *Y. pestis* | Respiratory droplets | ~90-100% | Same | Person-to-person; R0 2-3 [29] |
| Plague (septicemic) | *Y. pestis* | Flea bite / contact | ~100% | Same | Rapid; often fatal before buboes form [29][30] |
| Cholera | *V. cholerae* | Water/food | >50% (up to 70%) untreated; <1% treated | Bengal origin; global via trade | Explosive; asymptomatic carriers [31][32] |
| Typhus (epidemic) | *R. prowazekii* | Body louse | 5-40% (up to 60-70% in epidemics) | War, famine, crowding | Brill-Zinsser recrudescence [33][34] |
| Typhus (endemic/murine) | *R. typhi* | Flea (rat) | Low | Tropics/subtropics | Milder; reservoir rodents [33] |
| Malaria | *Plasmodium* | Mosquito | Variable; high in children/non-immune | Tropics/subtropics | No lasting immunity; genetic resistance [6][35] |
| Yellow fever | Virus | Mosquito (*Aedes*) | ~39% of severe cases; 10-86% in outbreaks | Africa origin; Americas via slave trade | Absent from Asia despite vector [36][37][38] |
| Tuberculosis | *M. tuberculosis* | Respiratory | Chronic; 35-40% mortality in 18th-19th c. peaks | Global; worse with crowding | Ancient; endemic for millennia [39][40] |
| Influenza | Virus | Respiratory | ~0.1% seasonal; 2.5% (1918 global) | Global | Antigenic drift; pandemics [21][41] |
| Leprosy | *M. leprae* | Prolonged contact | Low mortality; high disability | Tropics, historically global | Stigmatized; slow [22] |
| Dysentery (bacillary/amoebic) | Bacteria/protozoa | Fecal-oral | Variable; high in infants | Global | Major child killer [2] |
| Typhoid | *S. typhi* | Fecal-oral (water) | ~10-20% untreated | Global | Carrier state (Typhoid Mary) [3] |
| Whooping cough | *B. pertussis* | Respiratory | Low in adults; high in infants | Global | R0 15-17 [3][13] |
| Diphtheria | *C. diphtheriae* | Respiratory | ~5-10% | Global | Toxin-mediated [3][13] |
| Polio | Poliovirus | Fecal-oral | <1% (paralytic 0.5%) | Global | Paralysis in ~1/200 infections [3][13] |
| Measles complications | Virus | Respiratory | Pneumonia, encephalitis | Global | Vitamin A deficiency raises mortality [19][28] |
| Syphilis (venereal) / treponemal | *T. pallidum* | Sexual / contact | Chronic; low direct mortality | Global; yaws in tropics | Bejel, yaws, pinta related (not separately sourced here) |
| Sleeping sickness | *Trypanosoma* | Tsetse fly | High untreated | Sub-Saharan Africa | Tsetse belt limited cattle [6] |
| Leishmaniasis | *Leishmania* | Sandfly | Variable (visceral high) | Tropics/subtropics | Skin/visceral forms [4] |
| Schistosomiasis | *Schistosoma* | Water snail | Chronic; low direct | Tropics | Organ damage; anemia [4] |
| Hookworm | *Ancylostoma/Necator* | Skin (soil) | Chronic anemia | Tropics | Reduces work capacity [4] |
| Helminths (roundworm, whipworm) | Nematodes | Fecal-oral | Chronic; child growth | Global | High prevalence, low mortality [2] |

## Slice through the ages

### Prehistory (before writing, to ~3000 BCE)

- Hunter-gatherers carried a lighter disease load than farmers: small bands,
  low density, high mobility limited transmission [6][42].
- **Malaria**: *P. malariae* existed before humans; *P. falciparum* expanded
  with agriculture ~10,000 years ago in Africa [6].
- **Tuberculosis**: present by ~9,000 years ago (Atlit Yam); increased with
  Neolithic density and sedentism [40].
- **Endemic childhood diseases** (measles, smallpox, etc.) could not persist
  in small populations; they arrived later with denser settlement and
  domesticated animals [11].
- **Zoonoses**: animal domestication (cattle, pigs, poultry) in Eurasia
  provided the reservoir for crowd diseases; the Americas had few domesticates
  and thus lacked these pathogens [11][43]. The tsetse belt in Africa limited
  cattle and shaped settlement and disease ecology [6].
- **Treponemal diseases** (yaws) were endemic in tropical populations before
  contact [22].
- Life expectancy ~20-30; child mortality ~50% [2].

### Ancient (c. 3000 BCE - 500 CE)

- First states concentrated populations in river valleys (regional densities
  100-300+ per km2; built-up city cores were far denser, roughly 50-400
  persons per hectare — see `sanitation-and-living-conditions.md`), enabling
  endemic transmission [15].
- **Antonine Plague (160-180 CE)**: smallpox (supposed); 10-30% mortality
  in the Roman Empire [44].
- **Plague of Cyprian (249-270 CE)**: hemorrhagic fever (supposed); 15-25%
  mortality [44].
- **Smallpox** endemic in parts of Asia and Africa; variola major in India,
  variola minor in the Americas/Africa later [7].
- **Malaria** endemic in the Mediterranean (Roman "ague"), Nile, Ganges,
  Mesopotamia; shaped settlement patterns and military campaigns [6].
- **Tuberculosis** well documented in Egypt (mummies, Pott's disease) and
  Greece (Hippocrates' phthisis) [39][40].
- **Leprosy** described in ancient texts; skeletal evidence from this era
  [22].
- **China**: smallpox endemic; TB and dysentery in dense river-valley
  populations.
- **Mesoamerica/Andes**: few endemic crowd diseases; TB present; treponemal
  diseases.

### Medieval (c. 500-1450 CE)

- **Justinianic Plague (540-550 CE)**: *Y. pestis*; maximalist estimates
  25-60% mortality / 15-100 million deaths across the Mediterranean are
  contested; recent scholarship (Mordechai et al. 2019) argues the evidence
  does not support a massive demographic contraction and that mortality was
  spatially uneven [44][49].
- Plague became endemic in Europe/Mediterranean for two centuries, then
  disappeared from Europe (~750 CE) while persisting in the Middle East
  [44].
- **Black Death (1346-1353)**: *Y. pestis*; 30-60% mortality in Europe and
  the Mediterranean; ~25-50 million dead in Europe; global toll unknown but
  possibly far higher [30][44][45][46]. Contested: Benedictow argues 60%;
  skeptics argue 30-50% [30][46].
- **Smallpox** endemic across Eurasia and Africa; variola minor in the
  Americas and parts of Africa [7].
- **Tuberculosis** endemic; 15-46% active infection prevalence in France
  before the 19th century (skeletal data) [40].
- **Malaria** remained a major burden in southern Europe, the Middle East,
  South and Southeast Asia, and Africa [6].
- **Typhus** endemic in crowded medieval cities and armies [33].
- **Islamic world**: plague persisted after Europe; cholera via pilgrimage
  routes; hospitals (bimaristans) provided care [44][32].
- **China/Japan**: smallpox endemic; TB; dysentery; dense urban populations.

### Early modern (c. 1450-1800)

- **Columbian Exchange**: Old World diseases (smallpox, measles, influenza,
  typhus, malaria, diphtheria, etc.) reached the Americas, where indigenous
  populations had no immunity. Depopulation estimates range from 40% to 95%
  (contested); a recent median estimate is ~90% over the century after
  contact, driven by multiple pathogens in succession rather than one
  [11][12][43]. Smallpox CFR in non-immune populations was 20-50% [43].
- **Smallpox in Europe**: endemic; variola major in India/Asia/Africa,
  variola minor in the Americas [7]. R0 4-7; CFR ~30% [27].
- **Measles**: virgin-soil epidemics killed 25%+ (Fiji 1875: 25% total
  population, 33% of adults) [12][28]. Endemic measles in well-nourished
  populations: CFR ~0.1% [12].
- **Yellow fever**: African origin; crossed the Atlantic via the slave trade
  (mosquito eggs in ship bilges); devastated American port cities from the
  17th century; CFR ~39% of severe cases [36][37][38].
- **Cholera**: endemic in Bengal for centuries; first pandemic 1817 [31][32].
- **Malaria**: expanded to the Americas via the slave trade (*P. falciparum*);
  endemic in the US South until the 20th century [6].
- **Tuberculosis**: reached epidemic proportions in 18th-century Europe
  (~800-1000 deaths per 100,000 per year in London, Stockholm, Hamburg)
  [40].
- **Typhus**: war and siege disease in crowded armies and sieges [33][34]
  (see the Modern section for 1915 Serbia and 1918-1922 Russia).
- **Slave trade**: carried malaria and yellow fever to the Americas; Middle
  Passage mortality 12-14.5% of those embarked [50].

### Modern (c. 1800-present)

- **Cholera pandemics**: seven since 1817; CFR from >50% (untreated) to <1%
  (with rehydration); ~100,000 deaths per year today [31][32].
- **1918 influenza**: ~34-44 million deaths (contested; a 2018 reassessment
  estimated ~15 million; older estimates 50-100 million); CFR ~2.5% global,
  ~10% in India; infected ~1/3 of humanity [21][41][48].
- **Typhus**: war and siege disease; killed 150,000 in Serbia in 1915 alone
  [34]. In Russia 1918-1922 there were 25-30 million cases and 2-3 million
  deaths; Poland had 400,000 cases and 130,000+ deaths 1916-1923 [33][34].
- **Smallpox eradicated**: 1980, after a global vaccination campaign; last
  natural case 1977 [7][27].
- **Malaria**: restricted from 140 to 88 countries during the 20th century;
  still ~400,000-655,000 deaths per year, 90%+ in Africa [5][35].
- **Tuberculosis**: declined in Europe/North America; still ~1.5 million
  deaths per year globally; WHO declared global emergency 1993 [39][40].
- **HIV/AIDS**: emerged 1980s; ~40 million deaths to date (estimate).
- **Demographic transition**: mortality fell first (sanitation, vaccines,
  antibiotics, ORS), then fertility; global child mortality from ~50% to ~4%
  [2][15].

## Regional gamut

| Region | Dominant diseases | Key features |
|--------|-------------------|--------------|
| **Africa (sub-Saharan)** | Malaria, yellow fever, sleeping sickness, schistosomiasis, TB, HIV | Highest malaria burden; genetic resistance (sickle cell, Duffy); tsetse belt limited cattle; slave trade selected for young adults [6][36][38] |
| **Africa (North)** | Plague (endemic), malaria, cholera (pilgrimage routes) | Plague reservoir; cholera via Hajj; Mediterranean trade [44][32] |
| **Americas (pre-contact)** | Few endemic diseases; TB present; treponemal (yaws); no crowd diseases | Virgin soil for Old World pathogens; collapse 40-95% (contested) [11][12][43] |
| **Americas (post-contact)** | Smallpox, measles, malaria, yellow fever, TB, cholera | Slave trade brought malaria and yellow fever; repeated epidemics [6][36][43] |
| **Asia (South/Southeast)** | Cholera (Bengal origin), malaria, smallpox, TB, leprosy | Cholera's cradle; high density; variola major [7][31][35] |
| **Asia (East)** | Smallpox, TB, malaria (temperate), dysentery | High density; variola major; TB endemic [7][39] |
| **Central Asia / steppe** | Plague (rodent reservoirs), smallpox, TB | Plague foci; nomadic mobility; Silk Road diffusion [44] |
| **Europe** | Plague (medieval), smallpox, TB, typhus, influenza, cholera | Plague disappeared ~750 CE then returned 1347; TB peaked 18th-19th c. [39][44] |
| **Middle East** | Plague (endemic), malaria, cholera (pilgrimage) | Plague persisted after Europe; cholera via Hajj [44][32] |
| **Oceania (Polynesia)** | Virgin-soil measles, influenza, TB, leprosy | Isolated populations; extreme mortality on first contact [12][28] |
| **Australia (Aboriginal)** | Low endemic disease; virgin-soil susceptibility post-contact | Small bands; high mobility; European diseases post-1788 [6] |
| **Arctic / subarctic** | TB, influenza, measles (virgin soil) | Low density; extreme mortality on contact; vitamin D deficiency [40] |
| **Highlands (Andes, Himalaya, Ethiopia)** | Lower malaria; TB; respiratory | Altitude limits vectors; cold; crowding in valleys [6][40] |

## Disease spread along trade and migration routes

Disease followed the same paths as people and goods, and usually arrived
before the travelers who carried it [43][47]:

- **Silk Road / Eurasian land routes**: plague moved from Central Asia to
  the Black Sea and then by ship to Europe in 1346; smallpox and other
  pathogens diffused across Eurasia over millennia [44].
- **Indian Ocean trade**: cholera spread from Bengal along shipping lanes;
  plague and malaria moved with dhows and monsoon winds [31][32].
- **Trans-Saharan trade**: smallpox, malaria, and sleeping sickness moved
  with caravans and armies; the tsetse belt limited cattle and shaped
  settlement [6].
- **Atlantic slave trade**: carried malaria and yellow fever to the Americas
  (via mosquito eggs and infected humans); YF virus diverged from West
  African strains ~300-400 years ago, matching the trade's timing [6][36][37].
  The Middle Passage itself killed 12-14.5% of those embarked [50].
- **Pacific voyaging**: Polynesian settlement (1100-1300 CE) moved pathogens
  within Oceania; European contact after 1760 brought virgin-soil epidemics
  [12][28].
- **Pilgrimage (Hajj)**: cholera outbreaks among Mecca pilgrims (1863: 1/3
  of 90,000 pilgrims died; 1902 another large outbreak) forced quarantine
  regimes [32].
- **War and armies**: typhus, dysentery, and influenza moved with troops;
  Napoleon's retreat from Russia (1812) spread typhus across Europe [33][34].
- **Incubation vs. travel time**: a human-borne disease (smallpox, 14-17
  days' incubation + contagious period) could only cross an ocean on a voyage
  short enough to deliver a still-infectious host; mosquito-borne (yellow
  fever) and rodent-borne (plague) diseases could travel with their vectors or
  reservoirs more reliably. Smallpox nevertheless reached the Americas on
  transatlantic crossings [36][43].

## Childhood mortality, life expectancy, and disability

- **Child mortality**: ~50% to age 15 across cultures and eras; infant
  mortality ~200-300 per 1,000 live births in the historical sample [2].
  Disease (diarrheal, respiratory, measles, malaria) was the main killer of
  children; malnutrition amplified it [2][19]. Weaning and breastfeeding
  practices, water quality, and birth spacing were the main modifiers.
- **Life expectancy at birth**: ~20-35 years pre-modern; Europe ~33, Americas
  ~35, Asia/Africa ~26-28 in 1800 [2][15]. Regional variation was large:
  tropical malaria zones carried lower life expectancy than highlands or
  temperate zones (estimate) [15].
- **Adult mortality**: infectious disease killed adults too (TB in
  20-35-year-olds, smallpox at all ages, 1918 flu in 20-40-year-olds,
  maternal mortality) [39][21][51].
- **Disability**: chronic conditions (TB, leprosy, polio, injuries, congenital)
  created long-term impairment requiring care; prevalence underestimated in
  skeletal data [22][25][26].
- **Recovery from epidemics**: demographic rebound usually took 1-3
  generations (25-75 years) when the economy survived; full recovery after
  the Black Death in England took ~200 years [15].

## Plagues: dates and death tolls (selected)

| Event | Dates | Pathogen | Mortality | Deaths |
|-------|-------|----------|-----------|--------|
| Antonine Plague | 160-180 CE | Smallpox (supposed) | 10-30% (Roman Empire) | millions (estimate) [44] |
| Plague of Cyprian | 249-270 CE | Hemorrhagic fever (supposed) | 15-25% | [44] |
| Justinianic Plague | 540-550 CE | *Y. pestis* | contested: 25-60% (maximalist) | contested: 15-100 million (maximalist) [44][49] |
| Black Death | 1346-1353 | *Y. pestis* | 30-60% (Europe/Med) | 25-50 million Europe; global unknown (contested) [30][44][45][46] |
| Columbian Exchange (multiple) | 1492-1650+ | Smallpox, measles, etc. | 40-95% (contested) | 40-90+ million (estimate, contested) [11][12][43] |
| Smallpox (India, pre-eradication) | endemic | Variola major | CFR ~30% | millions per decade (estimate) [7][27] |
| Cholera (1st pandemic) | 1817-1824 | *V. cholerae* | CFR >50% untreated | hundreds of thousands [31][32] |
| 1918 influenza | 1918-1920 | H1N1 | CFR ~2.5% global, ~10% India | 34-44 million (contested; 15-100M range) [21][41][48] |
| Typhus (Russia) | 1918-1922 | *R. prowazekii* | CFR 5-40%+ | 2-3 million deaths, 25-30M cases [33][34] |
| Smallpox eradication | last case 1977 | Variola | — | Eradicated 1980 [7][27] |

## What matters for a simulation

### Mechanisms worth modeling

1. **Disease environment as a settlement attribute**: endemic disease load
   (malaria, TB, childhood infections) as a steady mortality modifier, varying
   by climate, water, density, and trade connections [6][15][35].
2. **Transmission modes** (respiratory, water-borne, vector-borne) as distinct
   mechanisms with different speeds and geographies [3][4].
3. **Vectors and ecology**: vector-borne disease depends on climate, season,
   and habitat; genetic resistance as a signature of long exposure [6].
4. **Immunity and virgin soil**: lifelong immunity for some diseases;
   catastrophic mortality in non-immune populations; herd immunity thresholds
   [7][11][12].
5. **Critical community size**: endemic childhood diseases persist only above
   ~250,000-500,000 people; below that they arrive in waves [3][10].
6. **Epidemic dynamics (SIR)**: R0, generation time, exponential rise,
   susceptible depletion, peak [10][13].
7. **Quarantine/isolation** as the main control: 40-day default, trade-off
   with commerce, effectiveness by disease type [17][18].
8. **Malnutrition and crowding** as CFR multipliers [19][20].
9. **Sanitation and water** as determinants of fecal-oral disease [3][31][32].
10. **Trade and migration** as diffusion paths; disease arrives before travelers
    [43][47].
11. **Age-specific mortality**: children bear most deaths; some epidemics
    (1918 flu, smallpox) kill adults [2][21][27].
12. **Maternal and neonatal mortality** as a major component of female and
    infant deaths [51].
13. **Disability** as a consequence of disease/injury, with care costs [22][25].
14. **Recovery lags**: 1-3 generations after a major epidemic [15].
15. **Genetic resistance** as a slow, multi-generational signature of exposure
    [6].

### What to simplify

- Use **a small disease taxonomy** (respiratory childhood diseases, smallpox,
  measles, plague, cholera/typhoid, malaria, TB, influenza, typhus, yellow
  fever, leprosy, helminths) with per-disease R0, CFR, immunity type, and
  transmission mode [9][10].
- Use **endemic vs. epidemic** as two regimes: endemic is a steady modifier;
  epidemic is a spike with a curve [10][13].
- Use **virgin-soil multiplier**: when a population lacks immunity to a
  disease, multiply CFR by 3-10x (estimate) [11][12][28].
- Use **malnutrition multiplier**: 2-7x CFR for severe malnutrition [19].
- Use **crowding multiplier** on attack rate/R0 for camps, cities, ships
  [10][15].
- Use **quarantine as a delay + reduction**: delays introduction by weeks-
  months; reduces peak by a factor (estimate) [17].
- Use **immunity as a binary per disease per population** (exposed or not)
  rather than individual antibody titers [7].
- Use **vector-borne as climate-gated**: disease present only where vector and
  climate allow [6][35].
- Use **critical community size** to gate endemic persistence of childhood
  diseases [3][10].
- Use **maternal mortality** as a function of birth attendance and sanitation
  [51].

### What to ignore

- Individual pathogen genetics and antigenic variation beyond pandemic
  influenza.
- Modern antibiotics, vaccines, and sanitation unless the simulation reaches
  that era.
- Precise incubation periods; use generation time as the epidemic step.
- Exact historical death tolls; use as priors and ranges.
- Disability beyond mobility/visibility and care cost.
- Individual diagnostic categories; aggregate to disease classes.

### Concrete numbers / priors

- Crude death rate: 30-50 per 1,000 per year pre-modern [15].
- Child mortality to age 15: ~50%; infant mortality ~200-300 per 1,000
  live births [2].
- Life expectancy at birth: ~20-35 years pre-modern [2][15].
- Maternal mortality: 1,000-2,800 per 100,000 births (historical Europe);
  Sweden ~900 per 100,000 (18th c.) [51].
- Smallpox CFR: ~30% (variola major), <1% (variola minor); R0 4-7 [7][27].
- Measles CFR: <0.1% (well-nourished) to >25% (virgin soil); R0 12-18 [12][19][28].
- Plague CFR: ~30-60% bubonic, ~90-100% pneumonic [29][30].
- Cholera CFR: >50% untreated, <1% treated [31][32].
- Typhus CFR: 5-40% (up to 60-70% in epidemics) [33][34].
- Yellow fever CFR (severe): ~39% (range 10-86% by outbreak) [37][38].
- TB mortality (18th-19th c. peak): 800-1000 per 100,000 per year
  [40].
- 1918 flu: CFR ~2.5% global, ~10% India; ~15-44 million deaths (contested) [21][41][48].
- Black Death: 30-60% mortality in Europe/Mediterranean [30][44].
- Columbian Exchange depopulation: 40-95% (contested); median ~90% over a
  century [11][12][43].
- Herd immunity thresholds: measles 92-94%, smallpox 75-86%, influenza 50%
  [9][10].
- Quarantine default: 40 days [17].
- Malnutrition CFR multiplier: 2-7x [19].
- Virgin-soil CFR multiplier: 3-10x (estimate) [11][12][28].
- Critical community size (measles): 250,000-500,000 [3][10].
- Middle Passage mortality: 12-14.5% of those embarked [50].

### Evidence caveat

Many mortality figures are contested (Black Death 30-60%; Columbian
depopulation 40-95%; 1918 flu 15M vs. 50-100M; Justinianic Plague
maximalist vs. minimalist) and depend on source criticism and population
estimates [30][43][46][21][49]. R0 values vary widely by setting and are
often derived from modern or obsolete data [10]. CFR depends on case
definition, care, and nutrition [19][37]. Disability prevalence from skeletal
data is underestimated [22][25]. Treat all as priors and ranges, not point
estimates.

## Suggested finer sub-categories

This note spans many distinct mechanisms and eras. If split, natural seams
are:

- **transmission-and-contagion** (routes, vectors, R0, epidemic curves,
  herd immunity, critical community size).
- **specific-diseases** (smallpox, measles, plague, cholera, malaria, TB,
  influenza, typhus, yellow fever, leprosy, helminths) with per-disease
  parameters.
- **plagues-and-pandemics** (dates, death tolls, spread, quarantine
  responses).
- **endemic-disease-and-mortality** (childhood mortality, maternal mortality,
  life expectancy, TB, malaria, the urban penalty, sanitation).
- **disease-spread-and-trade** (Silk Road, slave trade, pilgrimage, war,
  virgin soil, Columbian Exchange).
- **disability-and-care** (skeletal evidence, care requirements, social
  attitudes).
- **genetic-resistance-and-selection** (sickle cell, Duffy, thalassemia).

Each could carry its own source list and numbers.