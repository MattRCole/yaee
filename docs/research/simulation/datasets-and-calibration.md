# Datasets and calibration

> Research note, not a specification. Historical and ecological datasets, models, and parameter estimates that a world simulation can calibrate against: land use, population, urbanization, climate proxies, archaeology, ecology, conflict, trade, institutions, disease, language, and how to fit and validate without overfitting. Figures tagged `(estimate)` are not direct measurements. Sources are keyed `[1]`-`[44]` in the companion `datasets-and-calibration-sources.md`.

Units: population in persons; area in km²; time in years CE/BCE; spatial resolution in arc-minutes, km, or degrees; rates in % per year. Tags `[n]` refer to the numbered, annotated source list.

## 0. Summary

1. **HYDE 3.3 is the single best global baseline for long-run demography and land use.** Gridded population and land use (cropland, pasture, urban/rural, built-up) from 10,000 BCE to 2023 CE at 5 arcmin (~85 km²), three scenarios (baseline/lower/upper), CC-BY-4.0. `[1]`, `[2]`
2. **Seshat is the best global dataset for polity-level social complexity.** ~800 polities, 10,000 BCE–1950 CE, ~80,000 coded values across social scale, hierarchy, bureaucracy, law, infrastructure, information, warfare, religion; Polaris 2025 release 57,338 records / 625 polities / 172 variables. `[3]`
3. **Historical population before ~1800 is an estimate, not a measurement.** McEvedy & Jones (1978) regional curves, Maddison/CLIO Infra national series, HYDE's own estimates disagree by factors of 2–5 for early periods; modern world population is well constrained (UN WPP). `[4]`, `[5]`, `[6]`
4. **Urbanization data is sparse before 1950.** Chandler (1987) + Modelski city lists are the only global pre-modern source; they are temporally sparse (hundreds-to-thousands-year gaps), spatially biased toward large cities, and use inconsistent thresholds. UN WUP covers 1950+. `[7]`, `[8]`, `[10]`, `[6]`
5. **Climate proxies give regional, not point, constraints.** PAGES 2k: 692 records from 648 locations, all continents/oceans, CE only, 50–2000 yr lengths, median 547 yr, biweekly–centennial resolution; nearly half correlate with HadCRUT4.2. `[11]`
6. **Archaeology gives relative, not absolute, demography.** Radiocarbon databases (XRONOS 350k+ dates, p3k14c 180k dates) support summed-probability / Bayesian paleodemography, but sampling bias and taphonomy dominate; dates-as-data is a proxy for population, not a census. `[19]`, `[20]`
7. **Ecology gives present-day baselines, not historical trajectories.** Biome maps (WWF ecoregions, 31-scheme inventory), MODIS land cover, WorldClim climate: use to calibrate vegetation/climate response, not to validate history. `[16]`, `[17]`, `[18]`, `[15]`
8. **Calibration should be multi-criteria (pattern-oriented modeling).** Use multiple weak patterns at multiple scales as filters rather than a single best-fit metric; this exposes structural flaws a single metric hides. `[24]`, `[25]`, `[26]`
9. **Sensitivity analysis for ABMs: start with Morris screening then OFAT, not Sobol alone.** ABM output is non-normal, skewed, interaction-heavy; variance-based methods mislead; Morris is cheap and ranks inputs. `[28]`, `[29]`, `[27]`
10. **Equifinality is the central calibration risk.** Many parameter sets fit coarse aggregates equally well; mitigate with multiple independent datasets, sequential calibration, and held-out (out-of-sample) checks. `[30]`, `[26]`
11. **Data quality varies enormously by region.** Europe and parts of Asia are well documented; Africa, the Americas, Oceania, and Central Asia have large gaps, colonial-era biases, and definitional inconsistencies. `[4]`, `[6]`, `[10]`, `[31]`, `[32]`
12. **Never calibrate on the same data used to build the model.** Split by region, period, or variable; validate on held-out regions/eras; report uncertainty ranges, not point estimates. `[26]`, `[27]`, `[30]`
13. **Many domains (conflict, trade, disease, language) have no global pre-modern dataset.** Use Seshat's coded variables, chronicles, and modern ethnolinguistic maps as soft constraints, not targets. `[3]`, `[37]`, `[38]`, `[39]`, `[40]`
14. **Modern data (1950+) are reliable enough to be hard validation targets.** UN WPP/WUP, HMD, HFD, WDI, EM-DAT anchor the simulation's modern trajectory; use as hold-out, not calibration input. `[6]`, `[41]`, `[42]`, `[43]`, `[44]`

## 1. The problem

A world simulation has dozens of free parameters (growth rates, mobility, war frequency, trade elasticity, climate sensitivity, institutional thresholds) and almost no direct measurements of the processes it simulates. Calibration is the problem of choosing parameter values and structure so that the simulation reproduces observed historical and ecological patterns, and of knowing whether it actually does.

The difficulty is not finding data; it is that the available data are:

- **Sparse** in time and space (city lists with thousand-year gaps; radiocarbon dates clustered where archaeologists dug).
- **Aggregated** (national population, not household; biome maps, not species).
- **Biased** (colonial records, literate societies, temperate-zone proxies).
- **Inconsistent** (urban definitions vary 200–50,000 inhabitants; "city" thresholds differ by author).
- **Indirect** (radiocarbon dates proxy for population; tree rings proxy for temperature; land-use maps are model outputs, not observations).

And the simulation itself is complex, stochastic, and slow, so brute-force search over parameter space is infeasible. The standard response is **pattern-oriented modeling (POM)**: calibrate against multiple independent patterns at multiple scales, treat each as a filter, and accept only parameter sets that pass all filters. `[24]`, `[25]`

This note catalogues the datasets worth calibrating against, by region and era, with their coverage, resolution, license, and known biases, then the calibration methods and pitfalls.

## 2. Datasets

### 2.1 Historical population

| Dataset | Coverage | Resolution | License | Key caveats |
|---------|----------|------------|---------|-------------|
| HYDE 3.3 `[1]` | 10,000 BCE–2023 CE, gridded | 5 arcmin (~85 km²); coarse early, finer recent | CC-BY-4.0 | Model output, not census; three scenarios; pre-1 CE highly uncertain; built from regional baselines |
| McEvedy & Jones (1978) `[4]` | 400 BC–AD 2000, by modern country | regional curves | Book (copyright) | "Null hypothesis" style; early figures hypothetical; rounded heavily; 1975 borders |
| Maddison / CLIO Infra / Gapminder v7 `[5]` | 1–2000 CE national | country-year | Open (Gapminder) | Maddison base; Africa improved by Frankema & Jerven (1850–1960); Latin America by Abad & Van Zanden (1500–1940) |
| UN World Population Prospects 2024 `[6]` | 1950–2100 | country-year, annual | Free | Reliable post-1950; medium variant projections; not historical before 1950 |
| Our World in Data long-run `[36]` | 10,000 BCE–2100 | country/region | Free (CC) | Splices HYDE (pre-1800), Gapminder (1800–1949), UN (1950+); breaks at splice points |
| Human Mortality Database `[42]` | 1750s–present | national, by age/sex | Free (registration) | Modern only; high-quality death registration; mainly Europe/North America originally, now global |
| Human Fertility Database `[43]` | 1900s–present | national, by age | Free (registration) | Modern only; high-quality birth registration |

**How to use:** Calibrate total and regional population trajectories at century scale, not year scale. Use HYDE's three scenarios as an uncertainty envelope, not a point target. Never treat pre-1800 national figures as ground truth. Use HMD/HFD only for modern (post-1850) validation. `[1]`, `[4]`, `[5]`, `[42]`, `[43]`

The HYDE portal `[2]` offers interactive visualization and download, but displays series within current national borders, so historical regions are anachronistically split.

### 2.2 Land use

| Dataset | Coverage | Resolution | License | Key caveats |
|---------|----------|------------|---------|-------------|
| HYDE 3.3 land use `[1]` | 10,000 BCE–2023 CE | 5 arcmin | CC-BY-4.0 | Cropland, pasture, irrigated/rainfed rice and non-rice, converted/non-converted rangeland, urban area, built-up; model-derived from population + suitability |
| SEDAC GPW / land cover `[23]` | 2000, 2005, 2010... | 30 arcsec–1 km | Free (NASA) | Modern only; good for present-day validation |
| MODIS land cover (MCD12Q1) `[16]` | 2001–present | 500 m | Free (NASA) | Modern only; 17-class IGBP scheme |
| EarthEnv consensus land cover `[16]` | ~2000–2005 | 1 km | Free | Consensus of multiple sources; reduces single-source bias |

**How to use:** Calibrate agricultural expansion timing (when cropland appears in a region) and total cultivated area, not pixel-level patterns. HYDE's land-use figures are themselves model outputs, so calibrating a simulation to them is partly circular — use as plausibility bounds, not targets. `[1]`

### 2.3 Urbanization and cities

| Dataset | Coverage | Resolution | License | Key caveats |
|---------|----------|------------|---------|-------------|
| Chandler (1987) `[7]` | 2250 BC–1975 AD | city points, pop ≥20k (≥40k Asia post-800, ≥40k all post-1850) | Book | Sparse: 600+ of 1,741 cities have a single value; gaps of hundreds–thousands of years; South Asia/Africa/Americas underrepresented |
| Modelski (World Cities) `[8]` | 3500 BC–2000 AD | city points, thresholds by era (≥10k ancient, ≥100k classical, ≥1M modern) | Book | Extends Chandler; uses Zipf rank-order to fill gaps; modern (AD 2000) uses UN city-proper (not agglomeration) data |
| Reba et al. (2016) spatialized `[10]` | 3700 BC–AD 2000 | geocoded points + reliability rank | Free (Scientific Data) | Spatial rendering of Chandler+Modelski only; no new population estimates; reliability ranking added |
| UN World Urbanization Prospects 2018 `[6]` | 1950–2050 | country + ~1,900 agglomerations ≥300k | Free | Authoritative post-1950; definitions vary by country (200–50,000 inhabitants) |
| Bairoch (1988) `[9]`, `[34]` | 1800–1970 | national urban shares | Book | Used for pre-1950 urbanization shares; definitional inconsistencies |

**How to use:** Calibrate the *number and size distribution* of large cities (Zipf slope) and the urban share trajectory, not individual city sizes. Use thresholds consistently. Long-run urbanization is also used as an institutional proxy (Acemoglu et al. 2002) `[33]`, but their urban figures are inherited from Bairoch `[9]`, `[34]`; treat as context, not validation. `[7]`, `[8]`, `[10]`

### 2.4 Climate proxies

| Dataset | Coverage | Resolution | License | Key caveats |
|---------|----------|------------|---------|-------------|
| PAGES 2k v2 (2017) `[11]` | 1 CE–present | 692 records / 648 locations, global; 50–2000 yr, median 547 yr; biweekly–centennial | Free (NOAA) | Temperature-sensitive only; NH continents and tree rings overrepresented; nearly half correlate with HadCRUT4.2; early centuries uncertain |
| NOAA WDS Paleoclimatology `[12]` | varies (to millions of years) | >10,000 datasets: tree rings, ice cores, corals, sediments, speleothems | Free (NOAA) | Heterogeneous formats; quality varies; need screening |
| Neotoma Paleoecology Database `[14]` | varies (to millions of years) | global pollen, macrofossil, megafossil | Free | Vegetation/community proxies; good for biome shifts, not temperature directly |
| PMIP simulations `[13]` | LGM, mid-Holocene, last millennium, etc. | GCM grid | Free | Model output, not observation; use for proxy–model comparison and boundary conditions |
| WorldClim 2.1 `[15]` | 1970–2000 | 1 km, 19 bioclimatic vars | Free | Modern baseline only; for calibrating climate–vegetation response |
| HadCRUT4 / instrumental record `[35]` | 1850–present | 5° grid | Free | Modern calibration anchor for proxies |

**How to use:** Calibrate regional temperature/precipitation anomalies and biome shifts (e.g., Sahara greening, treeline movement), not global mean temperature. Use proxies as ranges, not point values. Speleothem and ice-core records (via NOAA `[12]`) extend constraints to the Pleistocene and to regions without tree rings. `[11]`, `[12]`, `[13]`

### 2.5 Archaeological chronology and demography

| Dataset | Coverage | Resolution | License | Key caveats |
|---------|----------|------------|---------|-------------|
| XRONOS `[19]` | any period, global | 350,000+ radiocarbon dates, 75,000+ sites | CC-BY-4.0 (open) | Largest compilation; aggregates c14bazAAR, IntChron, p3k14c and others; location precision varies; continuous ingestion |
| p3k14c `[20]` | global prehistory | 180,070 dates from 39 sources, cleaned | Free (tDAR) | Standardized sample-selection criteria; locational accuracy 0–3; sensitive site locations restricted |
| c14bazAAR `[21]` | global | index of openly published radiocarbon DBs | Free (R package) | Only fully open/machine-accessible sources; global coverage |
| IntChron `[22]` | global | JSON web interface | Free | Only Oxford Radiocarbon Lab in practice; ~12,000 dates |
| Seshat `[3]` | 10,000 BCE–1950 CE | polity-level social variables | CC-BY-4.0 | Coded by experts; ~800 polities; not population counts; NGA (natural geographic area) aggregation |

**How to use:** Use radiocarbon summed probability distributions (SPDs) as a *relative* population index, calibrated against known biases (research intensity, taphonomy, sample selection). Use Seshat for institutional/technology milestones (writing, roads, money, centralization) as discrete calibration targets. `[19]`, `[20]`, `[3]`

### 2.6 Ecological baselines

| Dataset | Coverage | Resolution | License | Key caveats |
|---------|----------|------------|---------|-------------|
| WWF Terrestrial Ecoregions `[18]` | present | 867 ecoregions, 14 biomes | Free | Present-day only; good for validating climate–vegetation mapping |
| Biome inventory `[17]` | present | 31 biome schemes at 10 km | Free | Harmonized; shows classification uncertainty (schemes disagree) |
| MODIS / EarthEnv land cover `[16]` | 2001–present | 500 m–1 km | Free | Modern only |
| WorldClim 2.1 `[15]` | 1970–2000 | 1 km | Free | Modern baseline climate |

**How to use:** Calibrate the simulation's climate→biome mapping against present-day observations; do not use present-day biomes to validate historical trajectories. `[17]`, `[18]`

### 2.7 Other domains: thin and proxy data

Many mechanisms a world simulation needs (warfare, trade, disease, language/ethnicity, technology diffusion) have no global pre-modern dataset. Treat these as soft, qualitative constraints rather than numeric targets.

| Domain | Available data | How to use | Caveats |
|--------|----------------|------------|---------|
| Institutions / social complexity | Seshat variables (hierarchy, bureaucracy, law, infrastructure, information, religion, warfare, economy) `[3]` | Discrete milestones and complexity levels as calibration targets | Biased toward state-level, literate societies; NGA aggregation |
| Conflict / warfare | Correlates of War (interstate/intrastate, 1816+) `[37]`; chronicles and annals for earlier periods | Modern war frequency and alliance patterns as hold-out; earlier periods qualitative only | No global pre-modern war dataset; chronicles bias toward major powers |
| Slavery / forced migration | SlaveVoyages (36,000+ voyages, 1514–1866) `[38]` | Scale, routes, mortality of Atlantic trade as calibration targets for demography | Atlantic only; other slave systems poorly quantified |
| Language / ethnicity | D-PLACE (cultural/ethnographic traits, ~1,400 societies) `[39]`; Ethnologue (language families) `[40]` | Modern ethnolinguistic maps as proxies for pre-modern language geography | Modern maps are not historical distributions; use for plausibility only |
| Natural hazards / disasters | EM-DAT (1900+) `[41]` | Modern disaster frequency/severity as hold-out | Modern only; reporting bias; not historical |
| Trade / economy | Seshat transport/market variables `[3]`; Maddison GDP (reconstruction) `[5]` | Relative trade-network density and market development as soft targets | GDP is a reconstruction, not independent validation |

**How to use:** Calibrate these domains qualitatively (ordering, presence/absence, relative density) and through Seshat milestones, not through numeric targets. `[3]`, `[5]`, `[37]`, `[38]`, `[39]`, `[40]`, `[41]`

## 3. Regional coverage and biases

### 3.1 Europe

- **Best documented region globally.** Dense historical records, censuses from 18th c., archaeological surveys, tree-ring and speleothem networks.
- Population: Maddison/CLIO Infra strong 1820+; McEvedy & Jones for earlier; HYDE for gridded.
- Urbanization: Chandler/Modelski densest here; many cities with long series.
- Climate: PAGES 2k European proxies abundant; Euro-Climhist documentary data.
- Bias: over-representation in global datasets; models tuned to Europe may not transfer. `[4]`, `[5]`, `[10]`, `[11]`

### 3.2 Africa

- **Population data weakest for pre-1950.** Frankema & Jerven (2014) estimates 1850–1960 added by Gapminder; earlier figures are guesses. HYDE allocates population by carrying capacity, not records. `[5]`, `[31]`
- **Subregions:** North Africa (Egypt, Maghreb) has denser records (Nile valley censuses, Roman/Arabic sources); West and Central Africa are least documented; East Africa has growing archaeological coverage (Swahili coast, Great Lakes); Southern Africa has good recent archaeology but sparse pre-1500 written records.
- **Archaeology:** radiocarbon density lower than Europe/Levant; XRONOS/p3k14c coverage exists but clustered in Egypt, South Africa, East Africa; West/Central Africa under-sampled. `[19]`, `[20]`
- **Cities:** Chandler/Modelski sparse; few African cities meet thresholds before 1800.
- **Climate:** PAGES 2k African proxies limited; speleothems and lake sediments (Neotoma) better than tree rings.
- **Bias:** colonial-era censuses undercounted; present-day national borders imposed on historical regions. `[31]`

### 3.3 The Americas

- **Pre-contact population highly contested.** Estimates range 8–100+ million for 1492; HYDE's baseline falls within this range (of order tens of millions) (estimate). Indigenous demographic collapse (80–95% in many regions) from disease is poorly quantified. `[5]`, `[6]`
- **Subregions:** Mesoamerica and the Andes have dense archaeology and urban records (Aztec, Inca, Maya); North American eastern woodlands and Pacific coast moderate; Amazonia and the southern cone sparse but improving.
- **Archaeology:** p3k14c/XRONOS coverage good for North America and the Andes; Mesoamerica moderate; Amazonia sparse. Radiocarbon SPDs show pre-contact population peaks and post-contact collapse. `[20]`, `[19]`
- **Cities:** Chandler/Modelski include major Mesoamerican/Andean cities; North American urban centers underrepresented (thresholds). `[7]`, `[8]`
- **Climate:** PAGES 2k includes American proxies (tree rings, corals, ice cores); El Niño/Southern Oscillation well recorded.
- **Bias:** colonial documentation starts 16th c.; indigenous history largely archaeological. `[10]`, `[7]`

### 3.4 Asia

- **Best population records in East Asia** (Chinese censuses from Han dynasty; Japanese records). South and Southeast Asia sparser before colonial censuses.
- **Subregions:** East Asia (China, Japan, Korea) best documented; South Asia (India, Pakistan, Bangladesh) moderate (Mughal/colonial records); Southeast Asia (Indonesia, Vietnam, Philippines) thinner; Central Asia (steppe, Silk Road) very sparse.
- **Urbanization:** Chandler/Modelski include many Asian cities (higher thresholds ≥40k post-800); good long series for China, India, Japan.
- **Archaeology:** dense radiocarbon coverage in East Asia and the Levant; thinner in Southeast Asia and Central Asia. `[19]`, `[20]`
- **Climate:** PAGES 2k Asian proxies abundant (tree rings, ice cores, speleothems); monsoon reconstruction well studied.
- **Bias:** national definitions of "urban" vary widely (China changed definitions many times in 20th c.); colonial data for South/Southeast Asia. `[6]`, `[10]`

### 3.5 Oceania

- **Least documented inhabited region.** Population estimates for Aboriginal Australia and Pacific islands are rough; HYDE allocates by carrying capacity.
- **Subregions:** Polynesian settlement chronology (Lapita, etc.) well studied archaeologically; Australian interior and New Guinea highlands sparse; Micronesia/Melanesia uneven.
- **Archaeology:** radiocarbon coverage good for Polynesian settlement chronology; Australian interior sparse. `[20]`, `[19]`
- **Cities:** very few pre-modern urban centers meet Chandler thresholds; urbanization is a 20th-c. phenomenon.
- **Climate:** PAGES 2k includes Australasian proxies (corals, tree rings); Pacific coral records strong for ENSO.
- **Bias:** colonial contact late (18th c.); pre-contact history entirely archaeological/linguistic. `[10]`

### 3.6 Middle East and Central Asia

- **Strong early written records** (Mesopotamia, Egypt, Persia) but gaps in nomadic/steppe zones.
- **Population:** ancient estimates rely on textual and archaeological inference; medieval Islamic and Byzantine records improve coverage.
- **Urbanization:** Chandler/Modelski include many ancient Near Eastern cities; good long series for some.
- **Archaeology:** dense in the Levant and Mesopotamia; thinner in Central Asian steppe and Iranian plateau interior. `[19]`, `[20]`
- **Climate:** speleothems and lake sediments (Neotoma) plus PAGES 2k proxies; arid-zone hydrology well studied.
- **Bias:** modern political instability limits fieldwork; colonial and national borders reshape historical regions.

### 3.7 Cross-regional biases

- **Definitional inconsistency:** urban thresholds 200–50,000; "city" vs. "urban agglomeration"; national borders change. Harmonize definitions before comparing. `[6]`, `[10]`
- **Colonial and literacy bias:** records favor literate, state-level, European societies; oral and non-state societies are underrepresented. `[4]`, `[31]`
- **Temporal sparsity:** city lists have gaps of centuries; do not interpolate linearly without evidence. `[7]`, `[10]`
- **Spatial bias:** radiocarbon and proxy data cluster where researchers work (Europe, Levant, North America). `[19]`, `[20]`, `[11]`
- **Aggregation:** national figures hide regional variation; a model matching global totals can still be locally wrong. `[1]`, `[5]`

## 4. Calibration methods

### 4.1 Parameter fitting strategies

| Strategy | Description | When to use |
|----------|-------------|-------------|
| **Best-fit (point)** | Minimize a single aggregate error (e.g., RMSE of population) over parameter space | When data are precise and the metric is meaningful; rare in history |
| **Categorical (POM filters)** | Define plausible ranges for multiple patterns; accept parameter sets passing all | When data are uncertain; standard for ABMs `[26]` |
| **Inverse modeling / Monte Carlo filtering** | Sample parameter space; retain sets reproducing observed patterns | General; needs efficient sampling `[26]` |
| **History matching** | Iteratively rule out parameter regions inconsistent with data using emulators | When simulations are slow; avoids full search `[27]` |
| **Approximate Bayesian Computation (ABC)** | Accept parameters whose simulated output is "close enough" to data; yields posterior distributions | When you need uncertainty quantification `[27]` |
| **Dominance analysis** | Pareto-front over multiple criteria; no single best set | When criteria conflict `[26]` |

**Recommendation:** Use categorical POM with multiple patterns as the default; add ABC or history matching when you need posterior uncertainty. Avoid single-metric best-fit for historical calibration — it overfits. `[26]`, `[27]`

### 4.2 Pattern-oriented modeling (POM) protocol

1. **Identify target patterns** at multiple scales and levels (e.g., population trajectory, city-size distribution, settlement hierarchy, institutional milestones, biome shifts). Each pattern is a filter. `[24]`, `[25]`
2. **Identify parameters to calibrate** — uncertain parameters with strong model-wide effects; usually 10–20 in an intermediate-complexity model. `[25]`
3. **Define acceptance criteria** as ranges (categorical), not point values, because historical data are uncertain. Outputs must be observed the same way as real data (same time, same aggregation). `[25]`, `[26]`
4. **Sample parameter space** systematically (factorial, Latin hypercube, or quasi-random) and run simulations (Monte Carlo replicates for stochastic models). `[26]`
5. **Filter:** retain parameter sets reproducing all patterns. Examine the surviving sets for correlations and constraints. `[25]`
6. **Iterate:** adjust criteria, add patterns, or change model structure if no set survives or too many survive. `[25]`, `[26]`

Strong patterns (cycles, spatial structure) are striking filters; weak patterns (means, totals) are easy to reproduce in isolation but powerful in combination. Use both. `[25]`

### 4.3 Sensitivity analysis

| Method | Cost | Strengths | Weaknesses for ABMs |
|--------|------|-----------|---------------------|
| OFAT (one-factor-at-a-time) | Low | Reveals qualitative behavior, tipping points, functional form | Misses interactions; not a global measure `[29]` |
| Morris screening (elementary effects) | Low–medium | Ranks many inputs cheaply; identifies negligible/linear/nonlinear groups | No quantitative significance; lumps interactions `[28]` |
| Regression-based (variance decomposition) | Medium | Global; interaction-aware | Needs good fit (R²); ABMs often have outliers/zero regions → poor fit `[29]` |
| Sobol (variance-based) | High | Model-free; full interaction decomposition | Assumes independent inputs and normal output; inflated by outliers; expensive `[29]`, `[28]` |
| Distribution-based / entropy measures | Medium–high | Handles non-normal output | Less standard `[28]` |

**Recommendation:** Start with Morris screening to rank and drop negligible parameters, then OFAT for mechanistic understanding, then a global method (Sobol or regression) only if output is well-behaved and budget allows. Use high-performance computing for stochastic ABMs. `[28]`, `[29]`, `[27]`

### 4.4 Validation

- **Hold-out validation:** calibrate on one region/period, validate on another (e.g., calibrate on Eurasia, validate on the Americas; or calibrate pre-1500, validate post-1500). `[26]`, `[30]`
- **Multi-pattern validation:** a model calibrated on population must also reproduce urbanization and institutional milestones without refitting. `[24]`, `[25]`
- **Out-of-sample prediction:** predict a known event (e.g., post-contact American collapse) that was not used in calibration. `[26]`
- **Uncertainty reporting:** report parameter posterior ranges and prediction intervals, not point estimates. `[27]`
- **Structural validation:** when no parameter set fits all patterns, the problem is model structure, not parameters — fix mechanisms, not numbers. `[26]`

### 4.5 Emulators and sequential calibration

- **Emulators (surrogate models)** approximate the simulation's output cheaply, enabling history matching and ABC on slow models. `[27]`
- **Sequential calibration:** calibrate parameters in stages against increasingly diverse outcomes (e.g., population first, then urbanization, then institutions), reducing equifinality. `[30]`
- **Multi-fidelity:** run many cheap low-resolution replicates to screen parameters, then few high-resolution runs to confirm. `[26]`, `[27]`

## 5. Pitfalls

### 5.1 Overfitting

- **Symptom:** model reproduces calibration data exactly but fails on new regions/periods or produces implausible micro-behavior.
- **Causes:** too many parameters relative to independent patterns; calibrating to noisy/uncertain data as if exact; tuning to a single strong pattern.
- **Mitigations:** categorical ranges instead of point targets; multiple independent patterns; hold-out validation; prefer simpler models (fewer parameters) when fit is similar; report surviving parameter-set diversity. `[26]`, `[30]`, `[24]`

### 5.2 Equifinality

- **Definition:** multiple distinct parameter sets (or model structures) reproduce the observed data equally well. `[30]`
- **Risk:** a calibrated model may be right for the wrong reasons; predictions diverge even though calibration fits.
- **Mitigations:** use multiple *independent* datasets (population + urbanization + archaeology + climate); sequential calibration against diverse outcomes; held-out checks; report parameter correlations in surviving sets. `[30]`, `[26]`

### 5.3 Circularity

- **Land-use maps are model outputs** (HYDE derives land use from population + suitability), so calibrating a simulation to HYDE land use is partly circular. Use as plausibility bounds. `[1]`
- **Maddison/GDP series** are themselves reconstructions; do not treat as independent validation of population. `[5]`
- **Proxy composites** (PAGES 2k) share data with the reconstructions they validate; keep training and validation proxies separate. `[11]`
- **Radiocarbon SPDs** depend on sampling intensity; a region with more archaeologists shows more "population." Detrend by research effort where possible. `[19]`, `[20]`
- **Modern ethnolinguistic maps** are not historical distributions; use as plausibility only. `[39]`, `[40]`

### 5.4 Data quality

See section 3.7 for the cross-regional biases (definitional inconsistency,
colonial and literacy bias, temporal sparsity, spatial bias, aggregation).
Grid mismatch between the simulation and a dataset is covered in section 5.5.

### 5.5 Scale mismatch and non-stationarity

- **Grid mismatch:** the simulation's grid will not match HYDE's 5-arcmin grid; compare aggregates, not pixels. `[1]`
- **Era mismatch:** mechanisms change (demographic transition, technology); a parameter fit to 1800 CE may not apply to 1000 BCE. Calibrate per era or let parameters be state-dependent. `[13]`, `[34]`
- **Non-stationarity:** climate and disease environments shift; carrying capacity is not constant. Treat as time-varying boundary conditions. `[11]`, `[13]`

## 6. Concrete numbers and priors

| Quantity | Value | Source |
|----------|-------|--------|
| HYDE spatial resolution | 5 arcmin (~85 km² at equator) | `[1]` |
| HYDE temporal coverage | 10,000 BCE–2023 CE | `[1]` |
| HYDE world population 10,000 BCE | ~4.5 million (estimate; ~3.2–4.5M across HYDE scenarios) | `[1]` |
| HYDE cropland Year 0 | ~1.5 million km² (estimate) | `[1]` |
| HYDE cropland 2023 | ~16.3 million km² (estimate) | `[1]` |
| HYDE pasture 2023 | ~7.4 million km² (estimate) | `[1]` |
| Seshat polities | ~800 (10,000 BCE–1950 CE) | `[3]` |
| Seshat coded values | ~80,000 | `[3]` |
| Polaris 2025 records | 57,338 / 625 polities / 172 vars | `[3]` |
| World urban share 1950 | ~30% | `[6]` |
| World urban share 2018 | ~55% | `[6]` |
| World urban population 1950 | ~0.75 billion | `[6]` |
| World urban population 2018 | ~4.2 billion | `[6]` |
| PAGES 2k records | 692 from 648 locations | `[11]` |
| PAGES 2k median record length | 547 years | `[11]` |
| PAGES 2k resolution | biweekly–centennial | `[11]` |
| p3k14c radiocarbon dates | 180,070 | `[20]` |
| XRONOS radiocarbon dates | 350,000+ | `[19]` |
| Chandler cities | 1,599 geolocated | `[10]` |
| Cities with single value (Chandler) | 600+ of 1,741 | `[10]` |
| Biome schemes (inventory) | 31 at 10 km | `[17]` |
| WWF ecoregions | 867 / 14 biomes | `[18]` |
| WorldClim resolution | 1 km | `[15]` |
| UN city threshold | ≥300,000 inhabitants | `[6]` |
| Pre-contact Americas population (contested) | 8–100+ million | `[5]`, `[6]` |
| Indigenous collapse (many regions) | 80–95% (estimate) | `[5]` |
| Correlates of War coverage | 1816–present | `[37]` |
| SlaveVoyages (Atlantic trade) | 36,000+ voyages, 1514–1866 | `[38]` |
| D-PLACE societies | ~1,400 | `[39]` |
| EM-DAT coverage | 1900–present | `[41]` |
| HMD coverage | 1750s–present | `[42]` |
| HFD coverage | 1900s–present | `[43]` |

## 7. Calibration targets

A practical mapping from simulation outputs to datasets and acceptance ranges. The
acceptance ranges are proposed starting points for this project, not values taken
from the cited sources: the sources constrain the observed values, not the acceptable
simulation error. Adjust ranges to your model's scale.

| Pattern (simulation output) | Dataset(s) | Scale | Acceptance (range) |
|----------------------------|------------|-------|--------------------|
| Total world population trajectory | HYDE 3.3 `[1]`, McEvedy & Jones `[4]`, Maddison `[5]` | century | within factor 2–3 for pre-1800; within 10% post-1950 |
| Regional population (Eurasia/Americas/Africa) | HYDE 3.3 `[1]`, Gapminder `[5]` | century | within HYDE's lower/upper scenario envelope |
| Cropland/pasture expansion timing | HYDE land use `[1]` | century/region | first appearance ±500 yr; totals within factor 2 |
| Urban share trajectory | UN WUP `[6]`, Bairoch `[9]`, `[34]` | century | within ±5 percentage points post-1800 |
| City-size distribution (Zipf) | Chandler/Modelski/Reba `[7]`, `[8]`, `[10]` | era | slope within 0.1–0.2 of observed |
| Regional temperature/precipitation anomalies | PAGES 2k `[11]`, NOAA `[12]` | century/region | within proxy uncertainty (often ±0.5–1 °C) |
| Biome shifts (Sahara, treelines) | Neotoma `[14]`, WWF `[18]` | millennium | qualitative presence/absence of shift |
| Relative population (pre-literate regions) | XRONOS/p3k14c SPDs `[19]`, `[20]` | millennium | peak/trough timing ±500 yr |
| Institutional milestones (writing, money, roads, centralization) | Seshat `[3]` | polity/era | presence/absence within ±500 yr |
| Social complexity levels | Seshat `[3]` | polity | within one level on Seshat's scales |
| Climate→vegetation mapping | WorldClim `[15]`, WWF `[18]`, biome inventory `[17]` | present | biome agreement ≥70% (present-day) |
| Conflict frequency (modern) | Correlates of War `[37]` | century | order of magnitude |
| Atlantic slave-trade scale/routes | SlaveVoyages `[38]` | century | within factor 2 |
| Language/ethnicity geography (plausibility) | D-PLACE `[39]`, Ethnologue `[40]` | present | qualitative plausibility only |
| Modern mortality/fertility | HMD `[42]`, HFD `[43]`, UN WPP `[6]` | decade | within 5% post-1950 |
| Modern disaster frequency | EM-DAT `[41]` | decade | order of magnitude |

## 8. Slice through the ages

### Prehistory (before writing, to ~3000 BCE)

- **Data:** radiocarbon SPDs (XRONOS/p3k14c), Neotoma pollen, PMIP boundary conditions, HYDE population (model-derived). No written records.
- **Calibrate:** relative population trajectories (peak/trough timing), biome shifts, agricultural expansion timing, carrying-capacity gradients.
- **Quality:** lowest; radiocarbon bias and taphonomy dominate. Use wide ranges and hold-out by region.
- **Key checks:** independent transitions in Fertile Crescent, China, Mesoamerica, Andes, sub-Saharan Africa; Oceania/Australia remain hunter-gatherer. `[19]`, `[20]`, `[14]`, `[1]`

### Ancient (c. 3000 BCE – 500 CE)

- **Data:** first written records (Egypt, Mesopotamia, China, Indus, Mesoamerica, Andes); Seshat polities; city lists sparse; climate proxies.
- **Calibrate:** institutional milestones (writing, roads, money, centralization), city-size distribution, river-valley population densities (100–300+/km²), climate anomalies.
- **Quality:** moderate in core regions (Nile, Tigris-Euphrates, Yellow/Yangtze, Indus, Mesoamerica, Andes); very sparse elsewhere (sub-Saharan Africa, Southeast Asia, Oceania, steppe).
- **Key checks:** Han China (~58 million) and the Roman Empire (~50–60 million) (estimate); urban share <10–15% pre-industrial. `[3]`, `[7]`, `[8]`, `[4]`

### Medieval (c. 500 – 1450 CE)

- **Data:** denser Eurasian records; city lists improve; population curves (McEvedy & Jones, Maddison); Seshat; climate proxies (Medieval Climate Anomaly).
- **Calibrate:** population growth to ~1300 peak, Black Death collapse (30–60% Europe), urban share, institutional complexity, trade-network density.
- **Quality:** good in Europe, China, Islamic world; moderate in India, Southeast Asia; sparse in sub-Saharan Africa, Americas, Oceania.
- **Key checks:** Black Death as out-of-sample prediction; recovery takes generations. `[3]`, `[4]`, `[5]`, `[7]`

### Early modern (c. 1450 – 1800 CE)

- **Data:** colonial records; Americas collapse; Maddison; Bairoch urban shares; HYDE.
- **Calibrate:** post-contact American collapse (80–95% in many regions), global population 425–540M (1500) to 813–1125M (1800), urbanization shares, slave-trade demography.
- **Quality:** improving globally but colonial bias; indigenous history still largely archaeological.
- **Key checks:** hold-out by region (calibrate Eurasia, validate Americas/Africa). `[5]`, `[6]`, `[38]`, `[9]`, `[34]`

### Modern (c. 1800 – present)

- **Data:** censuses, UN WPP/WUP, HMD/HFD, WDI, EM-DAT, MODIS, WorldClim.
- **Calibrate:** demographic transition, urbanization 30%→55%, mortality/fertility decline, disaster frequency, land cover.
- **Quality:** high (but definitional inconsistencies persist).
- **Key checks:** modern trajectory must match without refitting parameters calibrated on earlier eras; use as hard hold-out. `[6]`, `[41]`, `[42]`, `[43]`, `[44]`

## 9. What matters for a simulation

### Prioritize these datasets

1. **HYDE 3.3** as the primary long-run baseline for population and land use (totals and regional trajectories, century scale). Use all three scenarios as an uncertainty envelope. `[1]`
2. **Seshat** for institutional/technology milestones and polity complexity as discrete calibration targets (writing, money, roads, centralization levels). `[3]`
3. **UN WPP/WUP** for the modern era (1950+) where data are reliable; use to validate the simulation's modern trajectory. `[6]`
4. **PAGES 2k** for regional climate anomalies and biome shifts (Sahara, treelines, monsoon) as soft constraints. `[11]`
5. **Radiocarbon databases (XRONOS/p3k14c)** for relative population trajectories in pre-literate regions, with bias correction. `[19]`, `[20]`
6. **Chandler/Modelski** for city-size distribution (Zipf) and urban share, not individual cities. `[7]`, `[8]`, `[10]`
7. **HMD/HFD** for modern mortality/fertility validation. `[42]`, `[43]`

### Prioritize these checks

- **Multi-pattern:** population + urbanization + institutional milestones must all hold simultaneously. `[24]`, `[25]`
- **Hold-out by region:** calibrate on Eurasia, validate on the Americas/Africa/Oceania/Central Asia. `[26]`, `[30]`
- **Hold-out by period:** calibrate pre-1500, validate post-1500 (especially post-contact collapse). `[26]`
- **Uncertainty ranges:** report surviving parameter sets and prediction intervals. `[27]`
- **Structural honesty:** if no parameter set fits, fix mechanisms, not numbers. `[26]`
- **Era-specific parameters:** do not assume one parameter set spans all eras. `[13]`

### Mechanisms worth modeling (calibration implications)

1. **Population as consequence of births/deaths/migration**, not a label — calibrate via regional trajectories, not totals alone. `[1]`, `[4]`, `[5]`
2. **Urbanization as emergent concentration** — calibrate via Zipf slope and urban share, not individual cities. `[7]`, `[8]`, `[10]`
3. **Institutional complexity as thresholded accumulation** — calibrate via Seshat milestones. `[3]`
4. **Climate→biome mapping** — calibrate via present-day observations, validate via paleo shifts. `[15]`, `[17]`, `[18]`, `[11]`, `[14]`
5. **Disease and mortality as modifiers** — calibrate via regional life-expectancy and urban penalty, not pathogen models. `[42]`, `[38]`
6. **Conflict and trade as network processes** — calibrate qualitatively via Seshat/chronicles. `[3]`, `[37]`

### Simplify

- Use **aggregate flows** (regional population, city counts by size class) rather than pixel-level or individual-city targets.
- Use **categorical ranges** for acceptance criteria, not point values. `[26]`
- Use **a few channel/region classes** for data quality (well-documented vs. sparse) rather than per-country weights.
- Treat **HYDE land use** as plausibility bounds, not targets. `[1]`
- Use **present-day biomes/climate** only to calibrate climate→vegetation mapping, not to validate history. `[17]`, `[18]`
- Calibrate **thin-data domains qualitatively** (ordering, presence/absence) rather than numerically. `[3]`, `[37]`

### Ignore

- Pixel-level spatial patterns (the simulation's grid will not match HYDE's 5-arcmin grid; compare aggregates).
- Exact city populations and dates (use distributions and thresholds).
- Modern administrative borders projected onto the past (use regions/civilizations).
- GDP/economic series as independent validation (they are reconstructions). `[5]`
- Single-metric best-fit calibration (overfits). `[26]`
- Sobol variance decomposition as the sole sensitivity method for ABMs (misleading for non-normal output). `[29]`
- Modern ethnolinguistic maps as historical distributions. `[39]`, `[40]`

## 10. Evidence caveat

Almost all pre-1950 population, urbanization, and land-use figures are estimates or model outputs, not measurements; they disagree by factors of 2–5 for early periods. Climate proxies are indirect and spatially biased. Archaeological dates are proxies for population filtered by research intensity and taphonomy. Conflict, trade, disease, and language data are thinner still. Calibration against these data validates plausibility and relative trajectories, not absolute historical truth. Treat every target as a range and every validation as a plausibility check. `[1]`, `[4]`, `[5]`, `[7]`, `[11]`, `[19]`, `[20]`, `[37]`, `[38]`, `[39]`

## Suggested finer sub-categories

The subject is broad. Suggested splits for future notes:

- `historical-population-datasets` — HYDE, Maddison, McEvedy & Jones, UN WPP, HMD/HFD; regional population history and uncertainty.
- `urbanization-data` — Chandler, Modelski, UN WUP, Bairoch; city-size distributions and definitional issues.
- `climate-proxies` — PAGES 2k, NOAA archive, Neotoma, PMIP; proxy types, spatial coverage, biases.
- `archaeological-chronology` — radiocarbon databases (XRONOS, p3k14c, c14bazAAR, IntChron); SPD paleodemography; taphonomy.
- `ecological-baselines` — biome maps, land cover, WorldClim; present-day validation only.
- `thin-data-domains` — conflict (COW), slavery (SlaveVoyages), language (D-PLACE, Ethnologue), disasters (EM-DAT); qualitative calibration.
- `calibration-methods` — POM, inverse modeling, history matching, ABC; sampling and acceptance criteria.
- `sensitivity-and-validation` — Morris, OFAT, Sobol, hold-out, equifinality, overfitting, era-specific parameters.
- `regional-data-gaps` — Africa, Americas, Asia, Oceania, Central Asia coverage and bias.
- `slice-through-the-ages` — data availability and quality by era; hold-out design.

These are seams for future notes; the current note stays at this level.