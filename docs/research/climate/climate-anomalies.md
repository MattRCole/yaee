# Climate anomalies

> Research note, not a specification. Multi-year climate swings and episodes: ENSO
> (El Niño/La Niña), monsoon failure, droughts and famines, Little Ice Age-like
> cooling, volcanic winters (Tambora 1815, 536 CE), and how they hit harvests,
> migration and conflict. Figures tagged `(estimate)` or `(contested)` are not direct
> measurements; conversions are the author's arithmetic. Sources are keyed `[1]`-`[28]`
> in the companion [`climate-anomalies-sources.md`](climate-anomalies-sources.md).
>
> Related notes in this category: [`seasons-and-winds.md`](seasons-and-winds.md)
> (seasonal cycle, monsoon calendars, winds);
> [`storms-and-hazards.md`](storms-and-hazards.md) (storms, floods, wildfires,
> earthquakes, eruptions); [`climate-and-society.md`](climate-and-society.md)
> (harvest sensitivity, adaptation, migration, conflict, culture). Related elsewhere:
> [`economy/agriculture.md`](../economy/agriculture.md) (yields, famine
> thresholds), [`economy/surplus-and-storage.md`](../economy/surplus-and-storage.md)
> (granaries, carryover, relief), [`demography/migration-and-displacement.md`](../demography/migration-and-displacement.md)
> (refugee flows, forced displacement), [`conflict/`](../conflict/) (war as response
> and cause).

Units: °C = degrees Celsius; mm = millimetre of precipitation; yr = year; My = million
years; VEI = Volcanic Explosivity Index (log scale: each step is 10x ejecta); NH =
Northern Hemisphere; SH = Southern Hemisphere; AMO = Atlantic Multidecadal
Oscillation; AMOC = Atlantic Meridional Overturning Circulation; PDO = Pacific
Decadal Oscillation; NAO = North Atlantic Oscillation; AO = Arctic Oscillation; IOD =
Indian Ocean Dipole; MCA = Medieval Climate Anomaly; LIA = Little Ice Age; (estimate)
= author's or source's estimate, not a measurement; (contested) = disputed in the
literature.

## 0. Summary

1. **Climate anomalies are deviations from the mean state lasting years to centuries.**
   They arise from two families: internal oscillations of the ocean-atmosphere system
   (ENSO, PDO, NAO/AO, IOD, AMO, monsoon variability) and external forcings (volcanic
   aerosols, solar minima, orbital shifts, land-use change). Both kinds are always
   present; a world simulation that only has "average climate" has no famine years,
   no volcanic winters, no LIA, and therefore no demographic or political crises.
   `[1][2]`
2. **ENSO is the dominant interannual (2-7 yr) swing.** It cycles irregularly
   every 2-7 years (average ~5), with El Niño lasting 9 months-2 years and La Niña
   often longer. It reorganises rainfall across the tropics: drought in India,
   Indonesia, northeast Brazil, parts of Africa and Australia; floods in Peru,
   California, the US Gulf Coast. `[1]`
3. **A single strong El Niño can kill tens of millions.** The 1876-78 event
   (strongest on record at the time) drove drought across India, China, South
   America and Africa and is estimated to have caused 19-50 million deaths worldwide,
   5.6-9.6 million in India alone. `[6][7]`
4. **Monsoon failure is the sharpest regional trigger.** The South Asian monsoon
   averages ~899 mm over India but varies within ±20%; a 10% shortfall is a
   significant drought, >10% excess major floods. The monsoon is modulated by ENSO
   and the Indian Ocean Dipole, and other monsoon systems (West African, East Asian,
   North American, Australian, South American) fail on their own schedules. `[5]`
5. **Volcanic winters are the strongest short (1-3 yr) global coolings.** A VEI-7
   eruption (Tambora 1815) dropped global temperatures 0.4-0.7 °C in 1816 and
   produced the "Year Without a Summer": frosts in June, harvest failures, famine
   and riots across Europe and North America; 71,000-121,000 deaths
   including post-eruption famine. `[3]`
6. **The 536 CE volcanic winter was worse in relative terms.** Summer temperatures
   in Europe fell 2.5 °C below normal, triggering famine from Ireland to China,
   the Late Antique Little Ice Age (536-660), and the Plague of Justinian. `[4]`
7. **The Little Ice Age was regional, not global.** It was a modest NH cooling
   (<1 °C relative to late 20th century) from roughly the 14th-19th centuries, with
   three cold minima (~1650, ~1770, ~1850). It shifted growing seasons, destroyed
   Norse Greenland, froze the Thames, and is linked to the General Crisis of the
   17th century, witch-hunts and scapegoating. `[2]`
8. **Anomalies act through harvests.** A ~25% harvest shortfall sustained two years
   often triggers famine in pre-industrial systems; storage carryover is at most
   ~5-10%. Weather correlation across regions limits spatial diversification; trade
   and storage are the only buffers. `[8][agriculture §4.5, §6.1]`
9. **Societal responses follow a ladder.** Storage and carryover first, then
   migration (short-distance stepwise, then long-distance refugee flows), then
   relief/works, then conflict (bread riots, scapegoating, war over grain/land),
   then state reform (famine codes) or state collapse. Mortality on forced marches
   5-30%. `[16][migration §2.5, §4.3]`
10. **Anomalies are not uniformly bad.** Some societies thrived in the LIA (Dutch
    Republic); some regions benefit from El Niño (Peru fisheries crash but
    California rains). A simulation should let outcomes depend on crops, storage,
    trade and institutions, not just on temperature. `[2]`
11. **Duration classes matter for simulation.** Interannual (1-3 yr: ENSO,
    volcanic winter), decadal (10-30 yr: PDO, solar minima, AMO), centennial (100+
    yr: LIA, orbital). Each class needs a different mechanism and a different
    societal response. `[1][2][3]`
12. **Other oscillations modulate the baseline.** PDO (20-30 yr) modulates ENSO
    teleconnections; NAO/AO shape European winters; IOD affects the Indian monsoon
    and East Africa; AMO (60-80 yr) affects Sahel rainfall and Atlantic hurricanes;
    solar minima (Maunder, Dalton) and orbital cycles pace centennial-millennial
    change. `[9][10][11][17][18]`
13. **Drought is not one thing.** Meteorological, agricultural, hydrological and
    socioeconomic droughts are distinct; indices (PDSI, SPI, SPEI) measure
    different things and a simulation should pick one definition. `[19]`
14. **Anomalies shaped prehistory and history.** The Younger Dryas, the 8.2 ka and
    4.2 ka events, Maya Terminal Classic droughts, the LIA and the 1876-78 global
    drought each reorganised settlement, migration and state power. `[12][20][21][22]`
15. **Regional heterogeneity is the rule.** The same anomaly produces opposite
    outcomes in different places (Dutch Golden Age in the LIA; La Niña floods in
    Australia); let crops, storage, trade and institutions mediate. `[2]`

## 1. What climate anomalies are

A climate anomaly is a sustained departure of temperature or precipitation from the
long-term mean for a region, lasting longer than a single weather event. They come
in two families:

- **Internal variability**: oscillations of the coupled ocean-atmosphere system that
  redistribute heat and moisture without changing total planetary energy. ENSO
  (2-7 yr), the Pacific Decadal Oscillation (PDO, 20-30 yr), the North Atlantic
  Oscillation (NAO, interannual-decadal), the Arctic Oscillation (AO), the Indian
  Ocean Dipole (IOD, interannual), the Atlantic Multidecadal Oscillation (AMO,
  60-80 yr), and monsoon variability. `[1][9][10][11][17]`
- **External forcings**: changes in the energy budget. Volcanic aerosols (years),
  solar minima (decades-centuries: Maunder 1645-1715, Dalton 1790-1830, Spörer
  ~1460-1550), orbital (millennia), greenhouse gases (centuries), land-use/albedo
  (centuries). `[2][3][18]`

The key distinction for simulation: internal variability is a *state* the system
oscillates between (predictable in distribution, not in timing); external forcing is
an *event* or *trend* applied to it. Both can coincide and amplify (Tambora erupted
during the Dalton Minimum). `[3]`

### 1.1 Duration and spatial extent

| Class | Typical duration | Spatial extent | Examples | Societal effect |
|---|---|---|---|---|
| Weather extreme | days-weeks | 10-1000 km | heatwave, flood, storm | local crop loss, damage |
| Interannual anomaly | 1-3 yr | continental-global | ENSO, volcanic winter | harvest failure, famine, migration |
| Decadal anomaly | 10-30 yr | ocean-basin to hemispheric | PDO, solar minimum, NAO phase, AMO phase | shifted growing seasons, repeated bad years |
| Centennial anomaly | 100-500 yr | hemispheric-regional | LIA, Medieval Warm Period | glacier advance/retreat, settlement abandonment, new crops |
| Millennial trend | 1000+ yr | global | Holocene optimum, 8.2 ka event, orbital | biome shifts, migration of whole peoples |

`[1][2][3][12][20][27]`

## 2. ENSO (El Niño / La Niña)

### 2.1 Mechanism

ENSO is a quasi-periodic oscillation of sea-surface temperature (SST) and
atmospheric pressure across the tropical Pacific. The warm phase (El Niño) and
cold phase (La Niña) are opposite extremes of one coupled system. `[1]`

Mechanism (Bjerknes feedback): `[1]`

- Normal state: strong easterly trade winds push warm surface water west, pooling
  it near Indonesia/Australia (SST 28-30 °C) and depressing the thermocline there
  to ~140 m; the eastern Pacific off Peru is cooler (~20 °C) with upwelling of
  cold, nutrient-rich water and a shallow thermocline (~30 m). Sea level near
  Indonesia is ~0.5 m higher than near Peru.
- El Niño: trade winds weaken; warm water surges east; upwelling off Peru
  weakens; the eastern Pacific warms; the Walker circulation (east-west
  atmospheric cell) weakens; rainfall shifts east. The reduced east-west SST
  gradient further weakens the trades (positive feedback).
- La Niña: the opposite—stronger trades, warmer west, cooler east, stronger Walker
  circulation, more rain over Indonesia/Australia.
- The oscillation ends because the warm (or cold) pool is eventually depleted and
  the thermocline "recharges"; exact triggering by westerly wind bursts and the
  Madden-Julian oscillation is still studied. `[1]`

### 2.2 Duration, frequency, intensity

- Cycle: irregular, 2-7 years, average ~5. Close to half of all years are neutral. `[1]`
- El Niño: 9 months to 2 years; La Niña: often longer than 5 months, sometimes
  multi-year. `[1]`
- ~30 El Niño events 1900-2024; strongest on record: 1982-83, 1997-98, 2014-16
  (and 2023-24). Major historical events: 1790-93, 1828, 1876-78, 1891, 1925-26,
  1972-73, 1982-83, 1997-98. `[1]`
- El Niño causes short-term (~1 yr) spikes in global average surface temperature;
  La Niña short-term cooling; the relative frequency of the two phases affects
  global temperature trends on ~10-yr timescales. `[1]`
- Declaration thresholds: El Niño is SST in the Niño 3.4 region ≥0.5 °C above
  average; La Niña is ≥0.5 °C below. Strong events reach ±1.5 °C or more in
  Niño 3.4; the easternmost Pacific (Niño 1+2, off Peru/Ecuador) can show larger
  anomalies (several °C) in strong events. `[1]` (estimate)

### 2.3 Regional effects (teleconnections)

| Region | El Niño | La Niña |
|---|---|---|
| India / South Asia | drought, monsoon failure, famine risk | normal to excess rain |
| Indonesia / Australia / Philippines | drought, fire, coral bleaching | heavy rain, floods, cyclones |
| East / Southern Africa | drought (often) | wetter (often) |
| West / Central Africa | variable; often drier Sahel | variable |
| Northeast Brazil | drought | wetter |
| Peru / Ecuador | heavy rain, floods, fisheries collapse | dry, good upwelling |
| California / US Gulf Coast | wet winters, storms | dry |
| US Midwest / Southeast | variable | variable |
| Pacific islands | drought, sea-level fall | cyclones, flooding |
| China (Yangtze) | floods (often) | drought (often) |
| Australia (east) | drought | floods, cyclones |
| Horn of Africa | dry (often) | wet (often) |

`[1]` (patterns are probabilistic, not deterministic; regional impacts vary by
event strength and season)

### 2.4 Historical impacts

- **1876-78 "Global Famine"**: drought across India, China, South America and
  Africa caused by the 1877-78 El Niño plus an active Indian Ocean Dipole;
  19-50 million deaths worldwide, 5.6-9.6 million in India alone (careful modern
  estimate 8.2 million). `[6][7]`
- **1896-97 and 1899-1900 Indian famines**: followed El Niño droughts; >5
  million and ~1 million deaths respectively. `[6]`
- **1972-73**: Sahel drought and Ethiopian famine (hundreds of thousands of
  deaths) coincided with El Niño. `[6]` (contested attribution)
- **1982-83**: one of the strongest events; global economic losses billions of USD
  (estimate, not quantified here). `[1]`
- **1997-98**: very strong; widespread drought/flood damage. `[1]`
- **La Niña impacts**: the 2010-12 La Niña contributed to severe flooding in
  Australia and Southeast Asia and to drought in the Horn of Africa and southern
  US; multi-year La Niñas (e.g. 1998-2001, 2020-23) can stack effects. `[1]`
  (estimate)

## 3. Monsoon failure

### 3.1 Mechanism

The South Asian monsoon is a seasonal reversal of winds and rain driven by
differential heating of land and sea, the northward shift of the ITCZ, and the
Tibetan Plateau's heating; the subtropical westerly jet shifts north and is
replaced by a tropical easterly jet. Variability ("vagaries") comes from the jet
stream, ENSO, and the Indian Ocean Dipole. `[5]`

- Average monsoon rainfall over India: ~899 mm; varies within ±20%. `[5]`
- Rains >10% above average → major floods; 10% shortfall → significant drought. `[5]`
- Onset: Bay of Bengal May, Indian peninsula June, full country by mid-July;
  withdrawal starts September. Northeast monsoon bursts ~20 October. `[5]`
- ENSO effect: El Niño generally weakens the Indian monsoon; the IOD can
  counteract or reinforce. `[5][9]`

Other monsoon systems fail independently: the West African monsoon (Jun-Sep
rains over the Sahel; harmattan in winter), the East Asian monsoon (reaching
Beijing ~20 July), the North American monsoon (Jul-Sep over Arizona/New Mexico),
the Australian monsoon (Nov-Apr over the north), and the South American monsoon
(Sep-Mar over the Amazon/Brazil). Each has its own onset, total and failure mode;
a global simulation should not reduce "monsoon" to South Asia. `[seasons-and-winds §4]`

### 3.2 Historical monsoon failures

- **Great Famine of 1876-78**: Deccan Plateau crop failure after intense drought;
  670,000 km² affected, 58.5 million people in distress. `[6]`
- **Bengal famine of 1943**: ~2-3 million deaths; wartime and policy factors
  dominate, but monsoon shortfall contributed (contested). `[6]` (contested)
- **Indian famines 1896-97, 1899-1900**: monsoon failure + El Niño. `[6]`
- **China 1876-79 Northern Chinese Famine**: drought, 9-13 million deaths
  (estimate, contested). `[6]`
- **Sahel droughts** (1970s-80s, 2011-12): West African monsoon failure plus
  land-use and population pressure; hundreds of thousands to millions affected;
  1983-85 Ethiopia famine killed ~400,000-1,000,000 (estimate, contested). `[23]`

### 3.3 Societal effects

Monsoon failure hits hardest where agriculture is rainfed and storage small. Effects:
harvest failure → price spikes → migration (rural to cities, indentured labour
emigration to colonies) → relief works (temple wage etc.) → political mobilisation
(Indian National Congress partly born from famine grievance). `[6]`

## 4. Volcanic winters

### 4.1 Mechanism

Explosive eruptions inject SO₂ into the stratosphere (10-30 km altitude), where it
oxidises to sulfate aerosols that reflect solar radiation and cool the surface.
Coarse ash falls in 1-2 weeks; fine aerosols persist months to years. The cooling
is global for tropical eruptions (stratospheric circulation spreads aerosols
worldwide), regional for high-latitude eruptions. CO₂ and water vapour from
eruptions are greenhouse gases but are negligible against the aerosol cooling
because both are already abundant. `[3]`

- Eruption size (VEI) is logarithmic: each step is 10x ejecta. VEI-7 is
  100-1,000 km³ of bulk ejecta (Tambora, Samalas; see `storms-and-hazards.md` §10).
  Tambora's erupted volume is 37-45 km³ DRE. `[3]`
- Sulfur yield estimates vary by method (petrological, optical depth, ice core)
  by an order of magnitude: Tambora 10-120 Mt (average 25-30 Mt). `[3]`
- The largest eruptions also cause stratospheric warming (~15 °C for Tambora)
  which delays surface cooling; the full climate anomaly can last 2-9 years. `[3]`
- Aerosol decay is roughly exponential with an e-folding time of ~12 months
  (estimate); a VEI-7 produces 1-3 years of measurable cooling. `[3]` (estimate)

### 4.2 Case studies

| Eruption | Year | VEI | NH summer anomaly | Deaths | Notes |
|---|---|---|---|---|---|
| Unknown (536 CE) | 536 | ? | −2.5 °C (Europe) | millions (est.) | multi-eruption 536-547; Late Antique LIA |
| Samalas | 1257 | 7 | −2.0 °C | unknown | triggered LIA onset? (contested) |
| Huaynaputina | 1600 | 6 | −0.8 °C | ~1,400 | |
| Laki | 1783 | 6 (effusive) | regional | ~10,000 (Iceland) | fluorosis + famine; Iceland population halved |
| Tambora | 1815 | 7 | −0.5 °C (1816) | >71,000-121,000 | Year Without a Summer |
| Krakatoa | 1883 | 6 | −0.3 °C | 36,600 | |
| Pinatubo | 1991 | 6 | −0.5 °C | 847 | best-instrumented analogue |

`[3][4][13][14][15]`

### 4.3 Tambora 1815 (the canonical case)

- Eruption: 10 April 1815, Sumbawa (Indonesia), VEI-7, 37-45 km³ DRE, column
  43 km; heard >2,600 km away; ash 1 cm thick at 1,300 km. `[3]`
- Direct deaths 10,000-11,000; post-eruption famine/disease 49,000-90,000 on
  Sumbawa, Lombok, Bali (estimates vary 71,000-121,000 total). `[3]`
- Global cooling: 0.4-0.7 °C (1816; the NH summer anomaly is ~−0.5 °C, as in
  the §4.2 table); 1816 the second-coldest NH year since ~1400; 1810s the
  coldest decade on record (aided by an 1808 mystery eruption and the Dalton
  Minimum). `[3]`
- Regional impacts: June frosts and snow in New England/Canada (growing season
  <80 days in parts of Massachusetts/New Hampshire); crop failures in Europe;
  altered Indian monsoon → three failed harvests and famine; cholera spread from
  Bengal 1816; typhus in SE Europe 1816-19; food riots in European cities. `[3]`
- Societal: worst famine of the 19th century in Europe; families in Wales became
  refugees begging for food; bread riots, arson, looting. `[3]`

### 4.4 536 CE (the extreme case)

- At least three eruptions 536-547; summer temperatures in Europe −2.5 °C (536)
  and −2.7 °C (539-540) below normal. `[4]`
- Documentary: dimmed sun for 12-18 months (Procopius, Cassiodorus), "failure of
  bread" in Irish annals 536-539, famine in China (Guanzhong 70-80% mortality,
  contested), drought in Peru affecting the Moche. `[4]`
- Triggered the Late Antique Little Ice Age (536-660) and contributed to the
  Plague of Justinian (541-549). `[4]`
- Keys's broader claims (fall of Rome, rise of Islam, etc.) are speculative and
  lack mainstream acceptance (contested). `[4]`

### 4.5 Frequency and recurrence

Large eruptions (VEI ≥ 6) occur irregularly, at roughly one to two per century
(estimate; the record is incomplete before ~1800 and very incomplete before ~1600).
A VEI-7 like Tambora is rarer: the last before 1815 was Samalas 1257. For
simulation, treat volcanic winters as Poisson events with a rate of roughly one
VEI-6+ per 50-100 years and one VEI-7 per 500-1000 years (estimate, contested).
`[3][4]`

## 5. Little Ice Age and multi-decadal cooling

### 5.1 What it was

The Little Ice Age (LIA) was a period of regional cooling, most pronounced in the
North Atlantic, conventionally 16th-19th centuries (some experts 1300-1850). It
was not a true ice age and not globally synchronous. IPCC TAR: at most a modest
NH cooling of <1 °C relative to late 20th century levels. NASA Earth Observatory
notes three cold intervals: ~1650, ~1770, ~1850. IPCC AR6: coldest period of the
last millennium averaged −0.03 °C (−0.30 to +0.06) between 1450-1850 relative to
1850-1900. `[2]`

### 5.2 Causes (multiple, contested)

- Solar minima: Maunder (1645-1715), Dalton (1790-1830), Spörer (~1460-1550),
  Wolf (~1280-1350), Oort (~1010-1050). `[2][18]`
- Volcanic clusters: heightened activity 13th-19th c. `[2]`
- Ocean circulation: AMOC/NAO variability; negative NAO phases; AMO phases. `[2][10][17]`
- Orbital forcing: slow decline in NH summer insolation. `[2]`
- Land use: reforestation after the Black Death and Columbian Exchange (human
  population decrease hypothesis). `[2]` (contested)
- Inherent climate variability. `[2]`

No single cause is settled; the LIA is best treated as a cluster of forcings and
internal variability. `[2]`

### 5.3 Impacts (regional gamut)

- Europe: cold winters (1.2 °C below 1961-90 average in the 17th c. in Central
  Europe), frozen rivers/canals, Thames frost fairs (1608-1814), Swiss Alps
  glaciers advancing over villages, Baltic Sea freezing (1303, 1306-07), Norse
  Greenland abandoned by ~1410, viticulture retreating south; Iceland population
  halved (Laki 1783 + fluorosis). `[2][14]`
- Famines: Great Famine 1315-17 (rains + cold), French 1693-94, Norwegian 1695-96,
  Swedish 1696-97, Estonian/Finnish 1696-97 (1/5 to 1/3 of population lost). `[2]`
- North America: colder, shorter growing seasons. `[2]`
- Mesoamerica, Africa, Asia, Oceania, South America: glacier advances and regional
  climate shifts documented but timing differs, suggesting independent regional
  changes rather than one global event. `[2]`
- Society: scapegoating (witch trials rose as temperature fell, peaking with
  hunger crises 1570/1580; Jewish populations blamed), bread riots, despotic
  leaders, but also adaptation (Dutch Golden Age thrived by exploiting cold). `[2]`
- General Crisis of the 17th century is linked to LIA stress (contested). `[2]`

## 6. Droughts, famines, and societal response

### 6.1 The famine mechanism (link to agriculture)

Famine in pre-industrial systems is usually a *harvest* failure, not a food
shortage in absolute terms: a ~25% harvest reduction sustained two years often
triggered famine; storage carryover is at most ~5-10%; yield variance is higher for
rainfed than irrigated systems. Weather correlation across regions means spatial
diversification has limits; trade and storage are the only buffers. `[8][agriculture §4.5, §6.1, §6.3]`
(see also [`climate-and-society.md`](climate-and-society.md) §2.3).

### 6.2 Response ladder

1. **Buffering**: crop diversity, intercropping, mixed farming, spatial/temporal
   diversification, livestock as wealth store. `[agriculture §6.2]`
2. **Storage**: granaries, carryover (usually ≤5%), seed reservation first. `[agriculture §6.1]`
3. **Migration**: short-distance stepwise first; if crisis deepens, long-distance
   refugee flows with 5-30% mortality on forced marches. `[16][migration §2.5, §4.3]`
4. **Relief**: public works for food (temple wage), charitable relief, grain
   imports, tax deferral. Often too late and too meagre. `[6]`
5. **Conflict**: bread riots, arson, looting, scapegoating (witches, minorities),
   war over grain/land/water, state collapse or reform (famine codes). `[2][6]`
6. **Institutional change**: famine codes, poor laws, agricultural reform, or
   political revolution. `[6]`

### 6.3 Drought and conflict (contested)

Drought and resource scarcity are frequently cited as drivers of conflict, but the
causal chain runs through livelihood loss, migration, and state capacity, and is
heavily mediated by institutions. The claim that climate change deterministically
causes war is contested; treat as a risk amplifier, not a trigger. `[migration §2.1]` (contested)

### 6.4 Drought typology and measurement

Drought is not a single state; four types matter for simulation: `[19]`

- **Meteorological**: precipitation deficit over a period (weeks to years).
- **Agricultural**: soil moisture deficit affecting crops (depends on crop stage
  and temperature).
- **Hydrological**: reduced streamflow, groundwater and reservoir levels (lags
  meteorological drought by months).
- **Socioeconomic**: supply/demand imbalance for water/food (depends on
  institutions and trade).

Indices measure different things and should not be conflated: `[19]`

- **SPI (Standardised Precipitation Index)**: precipitation only; multi-scale
  (1-48 months); good for comparing regions.
- **PDSI (Palmer Drought Severity Index)**: temperature + precipitation; slower;
  historically used in the US.
- **SPEI (Standardised Precipitation Evapotranspiration Index)**: like SPI but
  includes temperature-driven evapotranspiration; better under warming.

For simulation, pick one: a precipitation anomaly % (SPI-like) is simplest and
drives yield; add a temperature/evapotranspiration term if modelling irrigation
demand. `[19]` (estimate)

### 6.5 Famine case studies across regions

- **Africa**: 1983-85 Ethiopia famine (drought + war + policy; hundreds of
  thousands to ~1 million deaths, estimate, contested); 2011 Somalia famine
  (~260,000 deaths); Sahel recurring droughts (1970s-80s, 2000s, 2010s). `[23]`
  (estimate)
- **Americas**: 1876-78 northeast Brazil drought (~millions affected); Dust Bowl
  1930s US (drought + poor land use; millions displaced, not mass famine due to
  relief/trade); Maya Terminal Classic drought (9th-10th c.) linked to city
  abandonment (contested). `[6][22][24]`
- **Asia**: 1876-79 Northern China famine (9-13 million deaths, estimate,
  contested); 1943 Bengal famine (2-3 million deaths; policy dominates); Great
  Leap Forward 1959-61 (weather contributed but policy dominates; not a climate
  anomaly case alone).
- **Europe**: Great Famine 1315-17 (rains + cold; 10-25% mortality in some
  regions); Irish Great Famine 1845-52 (potato blight + weather; ~1 million
  deaths, ~1 million emigrated); 1690s famines (Estonia/Finland 1/5-1/3 lost). `[2][25]`
- **Oceania**: Australian Millennium Drought (1997-2009) and 2019-20 drought/fires
  (modern); prehistoric Pacific settlement patterns shaped by ENSO-driven
  drought/flood cycles. `[1]` (estimate)

## 7. Multi-decadal and centennial oscillations and forcings

### 7.1 PDO (Pacific Decadal Oscillation)

PDO is a 20-30 year oscillation of North Pacific SST, with warm (positive) and
cool (negative) phases. It modulates ENSO teleconnections (e.g., El Niño effects
are stronger in the positive phase over parts of North America) and affects
salmon, drought and temperature patterns. `[11]`

### 7.2 NAO / AO

NAO is a winter pressure seesaw between Iceland and the Azores; positive phase
brings mild, wet winters to northern Europe and cold, dry conditions to southern
Europe; negative phase brings cold European winters and Mediterranean storms.
AO is the hemispheric analogue. NAO phase is linked to LIA cold episodes. `[10]`

### 7.3 IOD (Indian Ocean Dipole)

IOD is an east-west SST gradient in the Indian Ocean. Positive IOD (warm west,
cool east) tends to enhance the Indian monsoon and bring drought to Australia and
Indonesia; negative IOD does the reverse. The 1877-78 and 1997-98 El Niños
coincided with positive IOD, amplifying drought. `[9]`

### 7.4 AMO (Atlantic Multidecadal Oscillation)

AMO is a 60-80 year oscillation of North Atlantic SST. Warm phase is associated
with increased Sahel rainfall and Atlantic hurricane activity and with drought in
the US Southwest; cool phase with Sahel drought and fewer hurricanes. AMO phases
are thought to have contributed to 20th-century Sahel drought. `[17]`

### 7.5 Solar cycles and minima

Solar output varies on 11-year (sunspot), ~88-year (Gleissberg) and ~200-year
(Suess/de Vries) cycles, plus grand minima (Maunder 1645-1715, Dalton 1790-1830,
Spörer ~1460-1550). Solar minima reduce insolation by ~0.1-0.3% (estimate) and
are associated with cooler periods, though the effect is small compared to
volcanic forcing; the correlation with the LIA is contested. `[2][18]`

### 7.6 AMOC and orbital (millennial)

AMOC transports heat northward in the Atlantic; its slowdown (possibly triggered
by freshwater from melting ice) is linked to abrupt coolings (Younger Dryas
12.9-11.7 ka, 8.2 ka event). Orbital (Milankovitch) cycles pace glacial/
interglacial climate over 10⁴-10⁵ years and modulate monsoon strength. `[20][28][seasons-and-winds §1]`

## 8. Slice through the ages

### Prehistory (before ~3000 BCE)
- Holocene climate variability includes the 8.2 ka cooling event (~160 years),
  possibly linked to Laurentide ice sheet drainage; regional drying in some areas. `[12]` (estimate)
- The Younger Dryas (12.9-11.7 ka) was an abrupt return to near-glacial
  conditions, possibly from AMOC disruption; affected vegetation, fauna and
  human settlement. `[20][28]` (estimate)
- Bond events (~1400 yr cycles) punctuated the Holocene with cold, dry episodes. `[27]` (estimate)
- Neolithic farmers' expansion speeds (~0.5-2 km/yr) and settlement patterns were
  shaped by climate optima; the "Holocene optimum" (~6000 BCE) was warmer/wetter in
  many regions. `[migration §3.1]` (estimate)
- African humid periods greened the Sahara; their end (~5000-3000 BCE) drove
  pastoral and agricultural shifts. `[seasons-and-winds §1]` (estimate)
- The 4.2 ka event (cooling/drying) is associated with the collapse of the
  Akkadian Empire and the Indus Valley decline. `[21]` (contested)

### Ancient (~3000 BCE - 500 CE)
- Nile, Indus, Yellow River floods/droughts shaped state formation; salinization
  in Mesopotamia. `[agriculture §4.3]`
- Roman Climate Optimum (~250 BCE - 400 CE) preceded LIA; cooling after ~400 CE
  contributed to migration-period stresses (contested). `[2]` (contested)

### Medieval (~500-1500 CE)
- 536 CE volcanic winter and Late Antique LIA (536-660) as above. `[4]`
- 1257 Samalas eruption may have triggered LIA onset (contested). `[4][13]`
- Great Famine 1315-17: rains + cold, 10-25% mortality in some regions. `[2]`
- Medieval Warm Period (regional, ~950-1250) preceded LIA; not globally
  synchronous. `[26]`
- Medieval Climate Anomaly brought drought to the American Southwest and Mesoamerica
  and affected the Khmer Empire (contested). `[26]` (contested)
- Maya Terminal Classic (9th-10th c.) droughts are linked to city abandonment and
  political fragmentation (contested). `[22]` (contested)

### Early modern (~1500-1800)
- LIA deepens: 16th-17th c. cold, Grindelwald Fluctuation 1560-1630. `[2]`
- 1600 Huaynaputina eruption. `[3]`

### Modern (~1800-present)
- Tambora 1815 (just outside the early modern period) and the 1876-78 global
  drought; instrumental record begins; ENSO monitoring; 1876-78, 1896-97,
  1899-1900 famines. `[3][6]`
- Pinatubo 1991 provides best modern analogue for volcanic winter. `[3]`
- Anthropogenic warming now dominates; IPCC AR6: ENSO precipitation variance very
  likely to increase. `[1]`
- Irish Great Famine 1845-52 (potato blight + weather; ~1 million deaths,
  ~1 million emigrated). `[25]`
- Modern droughts: Dust Bowl 1930s (US), Sahel 1970s-80s, Millennium Drought
  (Australia), California megadrought 2000s-2020s. (estimate)

## 9. Regional gamut

| Region | Key anomalies | Examples |
|---|---|---|
| Africa | Sahel drought cycles (decadal), ENSO-linked drought in east/south, AMO phase | 1972-73 Sahel; 1983-85 Ethiopia; 2011 Somalia; 1970s-80s Sahel |
| Americas | ENSO floods (Peru, California), drought (NE Brazil, US Southwest), LIA glaciers, Dust Bowl | 1876-78 NE Brazil; Dust Bowl 1930s (US); Maya Terminal Classic drought |
| Asia | monsoon failure, ENSO, volcanic winters, 4.2 ka event | 1876-78 India/China; 1943 Bengal; Tambora effects; Akkadian collapse |
| Europe | LIA cooling, NAO variability, volcanic winters | 1315-17 famine; 1690s famines; 1816 riots; Irish Great Famine |
| Oceania | ENSO drought/cyclones, volcanic (Tonga 2022), Millennium Drought | 2019-20 Australian drought/fires; Polynesian settlement pulsed by ENSO |
| Middle East | drought, NAO, monsoon links | 2007-10 Syria drought (contested as conflict driver) |

`[1][2][3][5][6][17][22][23][24]`

## 10. What matters for a simulation

### 10.1 Mechanisms worth modelling

1. **Anomaly as a state variable per region**, not a global modifier: temperature
   and precipitation anomalies (°C, % of normal) with duration and spatial
   correlation. Drive crop yields, pasture, river flow, disease. `[1][2][3]`
2. **ENSO-like oscillator** (2-7 yr) affecting tropical/subtropical regions via
   teleconnection weights; neutral ~50% of years. `[1]`
3. **Volcanic winter events**: Poisson, VEI distribution, global cooling 0.4-0.7 °C
   for 1-3 years for VEI-7; regional for VEI-6 high-latitude. Stratospheric
   aerosol decay (e-folding ~12 months). `[3][4]`
4. **Multi-decadal oscillations** (PDO 20-30 yr, NAO phase, AMO 60-80 yr, solar
   minima 11/88/200 yr) modulating baseline climate and ENSO teleconnections. `[2][9][10][17][18]`
5. **Monsoon as a distinct system** with onset date, total rainfall, and spatial
   distribution; ±20% variance; ENSO/IOD modulation; model each monsoon region
   separately. `[5]`
6. **Harvest coupling**: yield = base × (1 + anomaly effect); a 10% rainfall
   shortfall → measurable yield loss; 25% shortfall for 2 years → famine. `[8][agriculture §4.5, §6.3]`
7. **Storage and carryover** as the first buffer (≤5-10%); then trade; then
   migration; then relief; then conflict. `[8][agriculture §6.1; migration §2.5]`
8. **Migration response**: short-distance first, then refugee flows with mortality
   5-30%; diaspora networks persist. `[16][migration §2.5, §4.3]`
9. **Societal response ladder** including scapegoating and institutional reform. `[2][6]`
10. **Drought typology**: pick one index (precipitation anomaly % simplest) and be
    consistent; distinguish meteorological/agricultural/hydrological. `[19]`
11. **Regional heterogeneity**: same anomaly, different outcomes (Dutch thrived in
    LIA). Let crops, storage, trade, institutions mediate. `[2]`
12. **Prehistoric/ancient anomalies** as triggers for migration and collapse; treat
    as low-frequency, high-impact events. `[12][20][21][22]`

### 10.2 What to simplify

- Represent anomalies as **scalar indices per region** (temperature anomaly °C,
  precipitation anomaly % of normal) rather than full meteorology.
- Use **a few anomaly types**: ENSO phase, volcanic winter flag, solar minimum
  flag, LIA/centennial trend, monsoon index, PDO/AMO phase.
- Model **duration classes** (1-3 yr, 10-30 yr, 100+ yr) with different
  persistence and response, not individual weather events.
- Model **teleconnections** as a weight matrix from a global index to regional
  anomalies, not atmospheric dynamics.
- Model **famine** as a threshold on consecutive harvest shortfalls + low storage,
  not calorie-by-calorie.
- Model **volcanic winters** as events with a decay curve, not aerosol chemistry.
- Model **drought** with one index; ignore soil-moisture physics unless irrigated.

### 10.3 What to ignore (for this purpose)

- Daily weather, storms, and local microclimates (handled by a downscaling/weather
  layer, not by the anomaly model).
- Exact atmospheric chemistry and aerosol microphysics.
- Modern anthropogenic climate change unless the simulation reaches the
  industrial era (then add as a trend).
- Precise historical eruption dates before ~1600 (use stochastic events).
- Exact AMOC dynamics; treat as a trigger for abrupt coolings only.
- Magic (vision §10: a configuration layer, not a hard-coded exception).

### 10.4 Concrete numbers / priors

- ENSO cycle: 2-7 yr (avg ~5); neutral ~50% of years; El Niño 9 months-2 yr. `[1]`
- Monsoon (India): mean ~899 mm; variance ±20%; 10% shortfall = significant
  drought; >10% excess = major floods. `[5]`
- Volcanic winter (VEI-7): global cooling 0.4-0.7 °C for 1-3 yr; Tambora 1816. `[3]`
- Volcanic winter (536 CE): Europe summer −2.5 °C; multi-year. `[4]`
- LIA: NH cooling <1 °C (IPCC: −0.03 °C avg 1450-1850 vs 1850-1900); three
  minima ~1650, ~1770, ~1850. `[2]`
- Famine threshold: ~25% harvest shortfall for 2 consecutive years. `[8][agriculture]`
- Storage carryover: ≤5-10% of annual consumption (usually ≤5%). `[8][agriculture]`
- Yield CV (rainfed cereal): ~0.25-0.4 (estimate); irrigated ~0.1-0.2. `[agriculture]`
- Mortality on forced marches: 5-30% (estimate). `[16][migration]`
- 1876-78 global drought deaths: 19-50 million worldwide; 5.6-9.6 million India. `[6][7]`
- Tambora deaths: 71,000-121,000 (direct + indirect). `[3]`
- 536 CE China (Guanzhong): 70-80% mortality (contested). `[4]`
- VEI-6+ recurrence: several per century (estimate); VEI-7: ~1 per 500-1000 yr
  (estimate, contested). `[3][4]`
- PDO period: 20-30 yr. `[11]`
- AMO period: 60-80 yr. `[17]`
- Solar minima: Maunder 1645-1715, Dalton 1790-1830, Spörer ~1460-1550. `[2][18]`
- Aerosol e-folding: ~12 months (estimate). `[3]`

## 11. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:

- `climate-enso.md` - ENSO mechanism, teleconnections, historical events, regional
  impacts in depth.
- `climate-volcanic-winters.md` - eruption climatology, aerosol physics, case
  studies (536, 1257, 1600, 1815, 1883, 1991), frequency and simulation priors.
- `climate-monsoons.md` - monsoon mechanisms, variability, failure, and historical
  famines by region.
- `climate-little-ice-age.md` - LIA causes, regional impacts, societal responses,
  General Crisis.
- `climate-drought-and-famine.md` - drought typology, famine thresholds, storage,
  relief, migration, conflict across regions.
- `climate-oscillations.md` - PDO, NAO/AO, IOD, AMO, solar cycles, orbital, AMOC.
- `climate-regional-impacts.md` - Africa, Americas, Asia, Europe, Oceania, Middle
  East case studies in depth.
- `climate-prehistoric-anomalies.md` - Younger Dryas, 8.2 ka, 4.2 ka, Bond events,
  African humid periods.