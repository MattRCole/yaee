# Storms and hazards

> Research note, not a specification. Short, violent natural events: cyclones, tornadoes,
> hail, floods, wildfires, lightning, earthquakes, tsunamis and volcanic eruptions.
> Heat/cold extremes are not yet covered in depth (see §16). How often they hit, what
> they destroy, and how people prepare or fail to prepare. Figures tagged `(estimate)` or
> `(contested)` are not direct measurements; conversions are the author's arithmetic.
> Sources are keyed `[1]`-`[61]` in the companion
> [`storms-and-hazards-sources.md`](storms-and-hazards-sources.md).
>
> Related notes in this category: [`seasons-and-winds.md`](seasons-and-winds.md) (circulation,
> monsoons, jet streams, storm tracks), [`climate-anomalies.md`](climate-anomalies.md)
> (ENSO, volcanic winters, drought, LIA), [`climate-and-society.md`](climate-and-society.md)
> (harvest sensitivity, adaptation, migration, conflict, culture). Related elsewhere:
> [`economy/agriculture.md`](../economy/agriculture.md) (harvest loss, famine thresholds),
> [`demography/migration-and-displacement.md`](../demography/migration-and-displacement.md)
> (displacement, mortality on the move), [`conflict/`](../conflict/) (disaster and conflict).

Units: km/h, m/s; m = metres; °C; mm = millimetres of precipitation; My = million years;
VEI = Volcanic Explosivity Index (each step is 10x ejecta); Mw = moment magnitude;
MMI = Modified Mercalli Intensity (I-XII); AEP = annual exceedance probability;
ARI = average recurrence interval (return period); (estimate) = author's or source's
estimate, not a measurement; (contested) = disputed in the literature.

## 0. Summary

1. **A hazard is a process; a disaster is a process meeting exposed, vulnerable people.**
   The same cyclone kills ~300,000-500,000 in 1970 Bangladesh and ~3,400 in 2007
   Bangladesh. The difference is exposure, building, warning, and shelter, not wind
   speed. `[6][7][39][52]`
2. **Tropical cyclones are the deadliest routine hazard.** 80-90 named storms form each
   year worldwide; ~half reach hurricane force (≥120 km/h). The deadliest on record,
   Bhola 1970, killed ~300,000-500,000 in Bangladesh. `[2][9]`
3. **Wind damage rises exponentially.** Damage increases by roughly a factor of four per
   Saffir-Simpson category; a Category 5 cyclone (≥252 km/h) destroys most framed homes.
   `[1][3]`
4. **Storm surge, not wind, is the killer in cyclones.** Surges of 8-15 ft (2.5-4.5 m)
   drowned 6,000-12,000 at Galveston 1900; Bhola's 10.5 m surge killed ~300,000-500,000.
   `[7][9]`
5. **Tornadoes are the most violent winds on Earth.** EF5 winds exceed 200 mph (322 km/h)
   (3-second gust). The US averages ~1,200 tornadoes/yr; 65% of deaths come from EF4-EF5,
   just 2.4% of events. `[11][13]`
6. **Floods are the most common and costly hazard.** Flash floods kill more people than
   river floods; river floods destroy more property. A "100-year flood" is a 1% annual
   chance, not a once-per-century event. `[39][40][41][42]`
7. **Wildfires are fuel-limited, weather-driven.** Surface grass fires spread up to
   12 km/h; crown/forest fires typically <0.3 km/h but can reach 10-33 km/h in extreme
   events. Indigenous mosaic burning (Australia and elsewhere) reduced large fires.
   `[57][35][36][51][55]`
8. **Lightning kills an estimated 6,000-24,000 people/yr globally**, mostly in Africa and
   South Asia; documented national counts sum to ~3,800-4,600. Developed countries cut
   rates 10-100x via safe buildings and vehicles. `[45][46][47][48]`
9. **Earthquakes kill through buildings, not shaking.** Magnitude (Mw) is energy;
   intensity (MMI) is felt damage. The 1556 Shaanxi quake (M~8) killed ~830,000 in
   loess cave dwellings; Haiti 2010 (Mw 7.0) killed 46,000-316,000 in unreinforced
   concrete; Turkey-Syria 2023 (Mw 7.8+7.6) killed ~52,000+ where codes were not enforced.
   `[17][18][54]`
10. **Tsunamis are earthquake-driven (89% of cases)**, sometimes volcanic or landslide.
    The 2004 Indian Ocean tsunami killed 227,899 across 14 countries with runups to 50.9 m;
    Tohoku 2011 reached 39.7 m runup. `[20][21][22][23]`
11. **Volcanic hazards are local-to-regional killers:** pyroclastic flows (200-700 °C,
    >80 km/h), lahars (tens to hundreds of km), ashfall (thousands of km). Pompeii 79 CE
    ~18,000 dead; St Pierre 1902 ~29,000-30,000 in 3 minutes. `[27][28][29][30][31]`
12. **Return periods are probabilities, not clocks.** A 100-year event has 1% chance each
    year; clusters and long gaps are both normal. `[42][19]`
13. **Preparedness can drop deaths by orders of magnitude:** Bangladesh cut cyclone
    deaths from ~300,000-500,000 (1970) to ~3,400 (Sidr 2007) to ~26 (Amphan 2020) via shelters,
    volunteers, and warnings. `[9][52]`
14. **Compound flooding is common and under-counted:** if storm surge is ignored, flood
    depths are significantly underestimated for 9.3% of the population exposed to river
    flooding. `[53]`

## 1. Framing: hazard, exposure, vulnerability

A **hazard** is a natural process with the potential to harm. **Exposure** is who and what
lies in its path. **Vulnerability** is how badly they are affected given their construction,
wealth, knowledge, and institutions. **Risk** = hazard × exposure × vulnerability. **Disaster**
is the realised harm. `[6][39]`

Two implications for simulation:
- The same hazard severity produces wildly different outcomes depending on settlement
  pattern, building type, and preparedness. Do not bake a single damage function into the
  hazard; keep exposure and vulnerability as separate state.
- Hazards are not "events that happen to a region"; they are processes that interact with
  the built environment. A flood in an uninhabited valley is not a disaster.

Typical duration, spatial extent, and dominant cause of death by hazard (for simulation
priors): `[6][11][14][17][19][20][27][34][39][45]`

| Hazard | Typical duration | Spatial extent | Dominant cause of death |
|---|---|---|---|
| Tropical cyclone | days | 100s-1000s km | storm surge, flooding |
| Tornado | minutes | km | structural collapse, debris |
| Hail | minutes | km | rare (head trauma); mainly economic loss |
| Riverine flood | days-weeks | 100s km | drowning |
| Flash flood | minutes-hours | 10s km | drowning, debris |
| Wildfire | days-weeks | 10s-1000s km | smoke, burns, evacuation failure |
| Lightning | seconds | km | cardiac arrest |
| Earthquake | seconds-minutes | 10s-1000s km | building collapse |
| Tsunami | hours | ocean basin | drowning |
| Volcanic eruption | hours-days | 10s-1000s km | pyroclastic flow, lahar, ash |

## 2. Tropical cyclones (hurricanes / typhoons / cyclones)

### 2.1 Formation and intensification

A tropical cyclone is a warm-core, rotating low-pressure system over tropical ocean.
Formation requires (all must hold): `[5][2]`
- Sea-surface temperature ≥ 26.5 °C (~80 °F) to ~50 m depth (warm water is fuel).
- Unstable atmosphere (temperature decreases with height).
- Moist mid-tropospheric air.
- Low vertical wind shear.
- Coriolis force sufficient to spin: ≥ ~200 miles (320 km) from the equator (rare
  exceptions). This is why cyclones never form exactly on the equator.
- A seed disturbance (tropical wave, cluster of thunderstorms).

Mechanism: trade winds push west; water evaporates and rises; condensation releases
latent heat; the warm core lowers surface pressure; air spirals in (Coriolis); the
storm organises into bands and an eyewall. The eye is calm and clear (5-30 miles
wide); the eyewall has the strongest winds. `[5][2]`

Intensification is limited by ocean heat content, wind shear, dry air entrainment, and
land interaction. Rapid intensification (≥30 kt / 55 km/h in 24 h) is the hardest
part to forecast and the deadliest surprise. `[2]`

### 2.2 Tracks and basins

Globally, 80-90 named tropical cyclones form each year; over half reach hurricane force
(≥65 kt / 120 km/h). `[2]` Basins and peak months:

| Basin | Name used | Peak season | Typical track |
|---|---|---|---|
| North Atlantic | hurricane | Jun-Nov (peak Sep) | west on trades, then recurve northeast |
| Northeast Pacific | hurricane | May-Nov | west-northwest, rarely landfall |
| Northwest Pacific | typhoon | year-round (peak Jul-Oct) | west-northwest, then recurve; most numerous basin |
| North Indian | cyclonic storm | Apr-Jun, Oct-Dec | short tracks, high surge (Bay of Bengal) |
| South Indian | cyclone | Nov-Apr | west-southwest |
| Southwest Pacific / Australia | cyclone | Nov-Apr | south/southeast |
| South Atlantic | (rare) | - | almost none (cool water, shear) |

Tracks are steered by the subtropical ridge and mid-latitude westerlies: westward in the
tropics, then poleward and eastward (recurvature) at ~20-30° latitude. Landfall location
and angle determine surge. `[2][5]`

### 2.3 Intensity scales

The Saffir-Simpson Hurricane Wind Scale (SSHWS) rates by maximum sustained (1-min) wind:
`[1][10]`

| Cat | Wind (km/h) | Damage |
|---|---|---|
| TS | 63-118 | tropical storm: rain, gusts |
| 1 | 119-153 | some damage; power outages days |
| 2 | 154-177 | extensive; outages days-weeks |
| 3 (major) | 178-208 | devastating; water/power weeks |
| 4 | 209-251 | catastrophic; areas uninhabitable weeks-months |
| 5 | ≥252 | catastrophic; high % of homes destroyed |

Damage rises ~4x per category; wind damage scales roughly with the cube of wind speed.
A tropical storm or Cat 1-2 can cause as much total damage as a major hurricane via
rain and surge, so the category alone under-predicts water-driven loss. `[1][2]`

### 2.4 Hazards produced

- **Wind:** structural damage, debris missiles, power loss. Exponential with speed. `[1]`
- **Storm surge:** abnormal rise of sea level from wind + low pressure; often the
  greatest threat. Can reach 20 ft (6 m) or more; extreme cases 10.5 m (Bhola). Surge
  is worst where the coast is shallow, concave, and low-lying (Bay of Bengal). `[39][9]`
- **Rainfall/flooding:** 10-30+ inches (250-750 mm) over days; inland flooding often
  kills more than surge. `[7]`
- **Tornadoes:** embedded in outer bands.

### 2.5 Case studies

| Event | Year | Region | Deaths | Damage | Notes |
|---|---|---|---|---|---|
| Galveston | 1900 | USA (TX) | 6,000-12,000 | $20-30M (then) | Cat 4; 8-15 ft (2.5-4.5 m) surge drowned low-lying city; deadliest US natural disaster `[7]` |
| Bhola | 1970 | Bangladesh | 300,000-500,000 | $86M | 10.5 m surge; deadliest tropical cyclone on record; no shelters/warnings `[9]` |
| Gorky | 1991 | Bangladesh | 138,866 | - | pre-shelter era `[6]` |
| Nargis | 2008 | Myanmar | 138,366 | - | Irrawaddy delta; surge 4 m; poor warning `[6]` |
| Katrina | 2005 | USA (LA/MS) | ~1,392-1,833 | $75-108B | levee failures, storm surge; costliest US hurricane `[7]` |
| Sidr | 2007 | Bangladesh | ~3,400 | $2.3B | Cat 4, 240 km/h; shelters credited; ~1.5M evacuated `[52]` |
| Haiyan (Yolanda) | 2013 | Philippines | 6,300+ | billions | Cat 5; Tacloban at 5 m elevation; shelters swept away `[8]` |

### 2.6 Preparedness

Bangladesh is the model case. After Bhola 1970 (hundreds of thousands dead), it built: `[52][39]`
- Cyclone Preparedness Programme (CPP): 76,000 volunteers, 3,800 village units; warning
  dissemination by megaphone/siren/radio; assist vulnerable (elderly, disabled,
  pregnant) to evacuate.
- Cyclone shelters: ~44 in 1970 → ~4,000 by mid-2000s (double as schools/community
  centres); target 14 million people with access.
- Early warning: Bangladesh Meteorological Department + international partners; satellite
  and radar; text/social media now.
Result: Cyclone Sidr 2007 (Cat 4, 240 km/h) killed ~3,400 despite 1.5M evacuated to
shelters; Amphan 2020 killed ~26 in Bangladesh. Death rates fell ~100x. `[52][39]`

Remaining gaps: shelter capacity and distance, livestock, women's needs, disability
access, looting fears keeping people home. `[52]`

## 3. Tornadoes

A tornado is a rapidly rotating column of air extending from a cumulonimbus cloud to
the ground. They form in supercell thunderstorms where wind shear creates horizontal
rotation that updrafts tilt vertical. Most common in the US Great Plains ("Tornado
Alley") and Dixie Alley (southeast US), but occur on every continent except Antarctica. `[11]`

### 3.1 Intensity: the Enhanced Fujita (EF) scale

Rated by damage to 28 damage indicators, not measured wind. Wind ranges are estimates:
`[11][12]`

| Rating | 3-s gust (km/h) | Typical damage |
|---|---|---|
| EF0 | 105-137 | light: branches, signs, shallow trees |
| EF1 | 138-177 | moderate: roof peel, mobile homes pushed |
| EF2 | 178-217 | significant: roofs torn off houses, cars lifted |
| EF3 | 218-266 | severe: walls torn off well-built houses |
| EF4 | 267-322 | devastating: well-built houses levelled |
| EF5 | >322 | incredible: strong houses swept away, debarked trees |

US tornado counts 1950-present: 83,557 rated tornadoes; EF0-EF1 = 72%; EF4-EF5 = 2.4%
of events but 61-65% of deaths. F5/EF5 tornadoes: 180 recorded since 1680; none rated
EF5 since 2013 due to a rating-practice shift (a swept-away home now typically rates
EF4). `[11][13]`

### 3.2 Key facts

- Annual US average: ~1,200 tornadoes; ~60 deaths/yr (recent decade). `[11]`
- Path: typically 0.5-15 miles long, hundreds of metres wide; EF4/EF5 paths ~15 miles
  (24 km) typical. `[11]`
- Season: spring (Mar-Jun) in the US; Dixie Alley has a secondary autumn peak and
  more nocturnal tornadoes (deadlier). `[11]`
- Lead time: NWS warnings average ~13-15 minutes; many tornadoes have no warning. `[11]`
- Mobile homes: ~6% of US housing but ~40-50% of tornado deaths (vulnerable, poor
  anchoring). `[11]` (estimate)

### 3.3 Case studies

- **Tri-State tornado 1925 (USA):** longest track (352 km / 219 mi), 695 deaths,
  F5. `[11]` (estimate)
- **Joplin 2011 (USA):** EF5, 158 deaths, $2.8B damage; single supercell. `[11]`
- **Daulatpur-Saturia 1989 (Bangladesh):** deadliest tornado on record, ~1,300 deaths;
  poor construction, no warning. `[11]` (estimate)
- **Bangladesh:** ~60 tornadoes/yr average, often nocturnal, in densely populated
  delta; high casualty rates. `[11]`

## 4. Hailstorms

Hail forms in strong thunderstorms with powerful updrafts that suspend growing ice
particles; stones grow by accretion until they fall. Damage scales with stone size,
wind, and crop stage. `[34][38]`

- **Size:** US record 8.0 in (20.3 cm) diameter (Vivian, SD, 2010); previous US record
  7.0 in (Aurora, NE, 2003). World's heaviest stone: 2.25 lb (1.02 kg) at Gopalganj,
  Bangladesh, 1986, which killed 92 people. Most damaging hail is 1-3 in (2.5-7.6 cm). `[34][37]`
- **Damage:** hail causes ~70% of insured severe-storm property damage in North
  America; >$10B/yr. Costliest single events: Tri-State hailstorm 2001 ($1.5B insured,
  ~$3B total), Phoenix 2010 ($2.8B), northern Italy 2023 ($6B). `[34][36][38]`
- **Casualties:** rare direct deaths (head trauma); Gopalganj 1986 (Bangladesh) killed
  92; Fort Collins 1979 killed a baby. Hail is mainly an economic hazard (crops, roofs,
  vehicles, aircraft). `[34]`
- **Preparedness:** hail pads, crop insurance, covered parking, building codes for
  impact-resistant roofing; forecasting (radar) gives minutes of warning. `[38]`

## 5. Floods

### 5.1 Types

| Type | Mechanism | Timescale | Deadliness |
|---|---|---|---|
| Flash flood | intense rain in <6 h; also dam/levee failure, ice jam | minutes-hours | most deaths (velocity, debris) `[39][40]` |
| Riverine (fluvial) | overbank flooding from sustained rain/snowmelt | days-weeks | most property damage `[39][40]` |
| Coastal | storm surge, high tide, tsunami, sea-level rise | hours-days | high in low-lying coasts `[39]` |
| Urban/pluvial | drainage overwhelmed by rainfall | hours | rising with impervious surfaces `[39]` |
| Backwater | coastal water pushed up rivers | days | compound with river floods `[39]` |

Flash floods generally cause greater loss of life; river floods greater loss of property.
`[40]`

### 5.2 Mechanics

- A river's **discharge** (volume/time) rises with rainfall; when it exceeds channel
  capacity, water spills onto the floodplain. Floodplains are defined by
  **annual exceedance probability (AEP)**: a 1% AEP flood = "100-year flood." `[41][42]`
- **Return period** = 1/AEP. A 100-year flood has 1% chance each year; over 30 years
  the chance of at least one is 1-(0.99)^30 ≈ 26%. Events cluster; a 100-year flood
  can occur two years running. `[42]`
- **Storm surge** adds to coastal flooding: wind pushes water onshore; low pressure
  raises sea level; waves add runup. Surge height depends on storm intensity, path,
  speed, offshore depth, and coastline shape. Extreme: 10.5 m (Bhola), 50.9 m runup
  (2004 tsunami). `[39][21]`
- **Compound flooding:** surge blocks river outflow, raising inland water levels; if
  surge is ignored, flood depths are significantly underestimated for 9.3% of the
  population exposed to river flooding. `[39][53]`

### 5.3 Case studies

| Event | Year | Region | Deaths | Damage | Notes |
|---|---|---|---|---|---|
| Johnstown flood | 1889 | USA (PA) | 2,209 | - | dam failure; flash flood `[40]` (estimate) |
| Chinese river floods | various (esp. Yellow River) | China | millions (cumulative) | - | "China's sorrow"; levee breaches; 1931 flood ~1-4M dead, worst flood disaster by deaths (estimate, contested) `[40]` |
| Hurricane Harvey | 2017 | USA (TX) | ~100 | $125B | 60 in (1,500 mm) rain; urban flooding `[6]` |
| Pakistan floods | 2010 | Pakistan | ~2,000 | $10B | monsoon + La Niña; 20% of country submerged `[6]` (estimate) |
| Bangladesh 1998 | 1998 | Bangladesh | ~1,000 | - | two-thirds of country flooded `[6]` |

### 5.4 Preparedness

- **Levees/dikes, dams, floodways, retention basins** reduce frequency but create
  false security (New Orleans Katrina). `[7]`
- **Floodplain zoning and building codes** (elevated structures, flood vents) reduce
  damage. `[41]`
- **Early warning:** river gauges, rainfall radar, flood forecasting; hours to days of
  lead time for river floods, minutes for flash floods. `[39]`
- **Insurance and relief:** crop insurance, disaster relief; often underfunded. `[41]`

## 6. Wildfires

### 6.1 Fuel and ignition

A wildfire needs fuel, oxygen, and heat (ignition). Fuel is the controllable variable:
load (biomass), moisture, arrangement (continuity), and size distribution. `[57][36]`

- **Fuel types:** grass (fast, low intensity), shrub/scrub, forest (slow surface
  fires, but crown fires are extreme), peat (smoulders for months). `[57]`
- **Ignition:** lightning (natural) and human (accidental, arson, land clearing).
  In the US, ignition source explains 60-80% of interannual fire-frequency variation
  (estimate); human ignitions dominate frequency, lightning dominates area burned in
  some regions. `[57][36]`
- **Weather drivers:** hot, dry, windy; peak midday; drops overnight. Antecedent
  drought dries fuel; extreme short windows (3σ dry + 3σ wind) can override moist
  backgrounds. `[57][36]`
- **Topography:** slope doubles spread rate roughly every 10°; fires run uphill faster.
  `[57]`
- **Fire weather:** hot, dry downslope winds (Santa Ana in California) can drive
  extreme spread even outside drought. `[57]`

### 6.2 Spread

| Fire type | Typical spread rate | Notes |
|---|---|---|
| Surface forest fire | <0.3 km/h | manageable with crews `[57]` |
| Grass fire | up to 12 km/h | fast, low intensity `[57]` |
| Extreme wildfire | 10-33 km/h | mechanism transformation, crown fire; Camp Fire 2018 33 km/h `[35]` |
| Initial growth phase | 0.01-0.1 km/h | before wind/slope coupling `[35]` |

Fire behaviour: heading (fastest), flanking, backing (slowest). Spread rate is the key
variable for evacuation timing. Extreme fires create their own weather (pyrocumulus,
ember transport kilometres ahead). `[57][35]`

### 6.3 Indigenous fire management

Aboriginal Australians used fire for ~35,000-60,000 years (contested precise age):
mosaic burning (early dry season, mild conditions, small patches) creates a patchwork
of fuel ages that limits large late-dry-season wildfires. Fire activity in northern
Australia increased after European management replaced Aboriginal practice. `[51]`

Modern revival: "savanna burning" projects in Arnhem Land and elsewhere combine
traditional early-dry-season burning with carbon-credit markets; late-dry-season fires
emit more greenhouse gases. Cultural burning is being revived in southeast Australia
post-2019-20 Black Summer. `[51]`

Similar Indigenous burning practices are documented in North America (pre-colonial
mosaic burning, 70+ documented uses; suppression after colonisation increased fuel
loads) and in African savannas (controlled early-dry-season burns by land chiefs;
communal fire-drive hunts). The extent and pre-colonial scale are (contested). `[55][56]`

### 6.4 Case studies

- **Peshtigo 1871 (USA):** deadliest US wildfire, ~1,200-2,500 deaths; firestorm. `[58]` (estimate)
- **Black Saturday 2009 (Australia):** 173 deaths, 450,000 ha; extreme heat + wind. `[59]`
- **Black Summer 2019-20 (Australia):** 33 deaths, 18.6M ha, 3B animals affected. `[60]` (estimate)
- **Camp Fire 2018 (USA):** 85 deaths, $16.5B; destroyed Paradise, CA; 33 km/h spread. `[35][61]`
- **2024-25 global:** tropical drought-driven fires; weather 40-70% of explainable cause. `[36]`

## 7. Lightning

Lightning is an electrical discharge between cloud and ground (or cloud-to-cloud).
Ground current (not direct strike) causes most deaths and injuries. `[47][48]`

- **Global deaths:** estimates 6,000-24,000/yr; documented national counts sum to
  ~3,800-4,600 (underreporting in Africa/Asia). The 24,000 figure is an extrapolation
  (6 deaths/million × 4 billion at-risk), both numbers subjective. `[45][46][47]`
- **Injuries:** assumed ~10x fatalities (Cherington). `[47]`
- **Regional:** highest rates in parts of Africa (often >10-50 deaths/million/yr in
  rural areas); lowest in Europe, North America, Australia (<0.5/million). `[45][46]`
- **US:** ~30 deaths/yr (down from ~100s mid-20th c.); ~300 struck/yr; ~90% survive
  but many with lifelong injury. Lightning is 3rd-leading storm killer (after floods,
  tornadoes). Two-thirds of deaths during outdoor recreation. `[48][49]`
- **Mechanism of harm:** cardiac arrest, burns, neurological injury; victims carry no
  charge and are safe to touch. `[48]`
- **Preparedness:** "when thunder roars, go indoors" — substantial building with
  wiring/plumbing or hard-topped metal vehicle; avoid plumbing/electronics; wait 30 min
  after last thunder. Most casualties occur near safe shelter (failure to act in time). `[48][49]`
- **Vulnerability:** rural agricultural populations, outdoor workers, lack of safe
  buildings; lightning deaths track development level. `[46][47]`

## 8. Earthquakes

### 8.1 Mechanism

Earthquakes are sudden release of elastic strain energy along faults (plate boundaries
or intraplate). Size is measured by **magnitude** (Mw, moment magnitude: energy
released; logarithmic: +1 magnitude = 10x amplitude, ~32x energy). Shaking at a site is
measured by **intensity** (MMI I-XII, observed effects). `[14][15]`

- Mw < 6.5: unlikely to generate tsunamis; local damage possible. `[19]`
- Mw 6.5-7.5: strong shaking; damage near epicentre. `[19]`
- Mw ≥ 7.6-7.8: destructive local tsunamis possible; Mw ≥ 8.0 for dangerous
  distant tsunamis; significant damage over a broad region. `[19]`
- Depth matters: shallow (<70 km) quakes cause more surface damage and tsunami risk;
  deep quakes cause less surface shaking. `[19]`
- **Liquefaction:** saturated loose soils can lose strength during shaking, causing
  buildings to sink or topple (Mexico City 1985, Niigata 1964). `[17]`

### 8.2 Vulnerability: buildings kill

Earthquakes do not kill people; collapsing buildings do. Key vulnerability factors:
`[17][18]`
- **Construction type:** unreinforced masonry (URM), adobe, and poorly reinforced
  concrete collapse; wood and steel frames flex. `[17][18]`
- **Building code and enforcement:** Haiti 2010 had no enforced code; Chile 2010
  (Mw 8.8) killed ~500 with codes; Turkey-Syria 2023 showed code-on-paper without
  enforcement still kills. `[17][18][54]`
- **Soil:** soft sediments amplify shaking (Mexico City 1985). `[17]`
- **Time of day:** nighttime quakes (people asleep indoors) are deadlier. `[17]`
- **Secondary hazards:** fire (1906 San Francisco), landslide, tsunami, disease. `[17]`

### 8.3 Case studies

| Event | Year | Region | Mw | Deaths | Notes |
|---|---|---|---|---|---|
| Shaanxi | 1556 | China | ~8.0 | ~830,000 | loess cave dwellings (yaodong) collapsed; ~60% population loss in provinces; deadliest earthquake on record `[17][18]` |
| Antioch | 115 | Turkey | 7.5 | 260,000 | local tsunami; fire after `[17]` |
| Antioch | 526 | Turkey | 7.0 | 250,000 | fire after; 18 months of aftershocks `[17]` |
| Tangshan | 1976 | China | 7.5 | 242,769 (up to 655,000 est.) | unreinforced brick; no seismic design; aftershock worsened `[17][18]` |
| Sumatra | 2004 | Indonesia | 9.1 | 227,899 | tsunami; 14 countries `[17][21]` |
| Haiti | 2010 | Haiti | 7.0 | 46,000-316,000 (contested) | no building code; concrete block; 1.3M homeless `[17][18]` |
| Tohoku | 2011 | Japan | 9.1 | ~18,000-22,000 | tsunami; well-prepared but underestimated size `[23][24]` |
| Bam | 2003 | Iran | 6.6 | ~26,000 | adobe construction; shallow `[17]` (estimate) |
| Turkey-Syria | 2023 | Turkey/Syria | 7.8+7.6 | ~52,000+ | code-on-paper without enforcement; 200,000+ buildings destroyed `[54]` |

### 8.4 Preparedness

- **Seismic design:** ductile frames, base isolation, retrofitting (Japan, Chile,
  California). `[17][18]`
- **Early warning:** seconds to tens of seconds (Japan's system); enough to stop trains,
  open fire doors, take cover. `[24]`
- **Land-use planning:** avoid fault traces, liquefaction zones, steep slopes. `[17]`
- **Drills and education:** "drop, cover, hold on"; tsunami evacuation routes. `[24]`
- **Building code enforcement** is the single highest-leverage intervention. `[17][18]`

## 9. Tsunamis

A tsunami is a series of long-period ocean waves generated by sudden displacement of a
large water volume. Causes: earthquakes (89%), landslides, volcanic eruptions, meteorite
impacts. `[19][20]`

- **Generation:** Mw ≥ 7.6-7.8 under/near ocean, <100 km deep; larger (≥8.0) needed for
  dangerous distant tsunamis. `[19]`
- **Propagation:** in deep water, speed ~700-800 km/h, height <1 m; slows and grows in
  shallow water. Runup (max height above sea level) can reach 30-50 m for local events. `[20]`
- **Arrival:** local tsunamis arrive in minutes (no time for warning); distant tsunamis
  take hours (warning possible). `[22][24]`
- **Case studies:**
  - 2004 Indian Ocean: Mw 9.1-9.3 off Sumatra; 227,899 dead across 14 countries;
    max runup 50.9 m (Indonesia); no warning system; ~80,000 in India/Sri Lanka/Thailand
    could have been saved with 2 h warning. `[21][22]`
  - 2011 Tohoku: Mw 9.1; max runup 39.7 m (Miyako); 18,000-22,000 dead; seawalls
    overtopped; warning underestimated size; nuclear disaster followed. `[23][24]`
  - 1883 Krakatoa: volcanic tsunami; 36,000+ dead. `[20]` (estimate)
- **Preparedness:** regional warning systems (Pacific, Indian Ocean, Mediterranean,
  Caribbean, Northeast Atlantic) established post-2004; local evacuation routes,
  vertical evacuation structures, community drills; natural warning (strong/long
  shaking, sea withdrawal) must trigger self-evacuation. `[22][24][25]`

## 10. Volcanic eruptions (as hazards)

Volcanic hazards are local-to-regional; climate effects (volcanic winters) are covered
in `climate-anomalies.md`. `[3][27]`

Volcanic Explosivity Index (VEI) is logarithmic (each step 10x ejecta): `[28][31]`

| VEI | Ejecta (km³) | Plume (km) | Typical frequency | Example |
|---|---|---|---|---|
| 0-1 | <0.001 | <5 | daily-weekly | Hawaiian/Strombolian |
| 2 | 0.001-0.01 | 1-5 | weekly-monthly | - |
| 3 | 0.01-0.1 | 3-15 | yearly | - |
| 4 | 0.1-1 | 10-25 | ~decadal | Eyjafjallajökull 2010 |
| 5 | 1-10 | >25 | ~decadal | St Helens 1980 |
| 6 | 10-100 | >25 | ~century | Pinatubo 1991, Krakatoa 1883 |
| 7 | 100-1000 | >25 | ~millennium | Tambora 1815, Samalas 1257 |
| 8 | >1000 | >25 | 10⁴-10⁵ yr | Toba ~74 ka |

| Hazard | Mechanism | Speed/temp | Range | Notes |
|---|---|---|---|---|
| Pyroclastic flow / surge | hot avalanche of gas + rock; column or dome collapse | >80-220 km/h; 200-700 °C (up to 1,000 °C) | follows valleys; surges cross ridges/water | destroys everything; Pompeii 79 CE ~18,000; St Pierre 1902 ~29,000-30,000 in 3 min `[27][28][29][31]` |
| Lahar (mud/debris flow) | water + volcanic debris; eruption, rain, or snowmelt | 20-200 km/h | tens to hundreds of km down valleys | can grow 10x volume; Armero 1985 ~23,000 dead `[30]` |
| Ashfall | fragmented tephra carried by wind | wind speed | hundreds to thousands of km | collapses roofs, damages crops/engines, respiratory; St Helens 1980 ash over 22,000 mi² `[28]` |
| Lava flow | molten rock | <1-10 km/h (slow) | 1-10+ km | destroys infrastructure; usually avoidable `[28]` |
| Volcanic gas | SO₂, CO₂, HF | - | local-regional | CO₂ lake overturn (Lake Nyos 1986) killed ~1,700 `[27]` (estimate) |
| Sector collapse / debris avalanche | flank failure | very fast | tens of km | catastrophic; often tsunamigenic `[27]` |
| Jökulhlaup | glacial outburst flood | fast | tens of km | Iceland-specific `[27]` |

- **Pyroclastic flows** are the most destructive volcanic hazard; they knock down,
  shatter, bury, or carry away nearly all objects. `[29]`
- **Lahars** can be triggered by eruption or by heavy rain on fresh deposits years
  later; they are the long-tail hazard. `[30]`
- **Ash** is the most widespread hazard; eruption columns can reach 12+ miles (19 km)
  in <30 min; ash circling the globe. `[28]`
- **Preparedness:** hazard zoning, evacuation plans, monitoring (seismic, gas, deformation),
  lahar warning systems, ash advisories for aviation. `[27][28]`

## 11. Return periods and recurrence (general)

Return periods apply to all hazards. Key points: `[41][42][19]`
- A return period is an **average** over long records, not a schedule. A "100-year"
  event can occur twice in a decade.
- Short records (decades) give unstable estimates; palaeoseismology/palaeoflood
  records extend them (contested, uncertain).
- **Poisson model:** events independent; P(at least one in T years) = 1-(1-1/R)^T.
  Real hazards are often clustered (El Niño years, volcanic clusters) or have
  memory (aftershocks), so Poisson is a baseline, not truth.
- **Hazard curves:** probability of exceeding a magnitude/intensity threshold per year;
  used for design (building codes, floodplain maps). `[41]`

## 12. Vulnerability factors (synthesis)

Across hazards, vulnerability is shaped by: `[6][17][18][39][45][46]`
- **Exposure:** settlement in hazard zones (floodplains, coasts, fault zones,
  volcanic slopes, fire-prone wildland-urban interface).
- **Construction:** building material and code enforcement (earthquakes, wind, flood).
- **Wealth and insurance:** ability to build back, afford evacuation, recover.
- **Knowledge and warning:** literacy, radio/phone access, drills, trust in authorities.
- **Institutions:** government capacity, emergency services, shelter networks, volunteer
  corps (Bangladesh CPP).
- **Demographics:** elderly, disabled, children, pregnant women, linguistic minorities
  evacuated last or not at all.
- **Livelihood:** farmers (harvest timing vs. storm), fishers (boats), herders.
- **Season and time of day:** nocturnal tornadoes, harvest-season floods, winter storms.
- **Secondary/displacement effects:** disease, famine, migration, conflict. `[migration §2.5]`

## 13. Slice through the ages

- **Prehistory (before ~3000 BCE):** hunter-gatherers faced hazards as weather/landscape;
  oral memory of rare events; settlement in caves/rockshelters (flood/quake risk);
  Aboriginal mosaic burning as fire management in Australia; similar Indigenous
  fire-management in North America and Africa (extent contested). African humid periods
  greened the Sahara then desiccated it (~5000-3000 BCE), reshaping settlement;
  the 8.2 ka and 4.2 ka cooling/drying events disrupted regions; the Younger Dryas
  (~12.9-11.7 ka) reset vegetation and settlement. `[51][55][56][climate-anomalies §8]`
- **Ancient (3000 BCE-500 CE):** states built on floodplains (Nile, Indus, Yellow
  River) with irrigation and levees; earthquake/tsunami memory (Thera ~1600 BCE,
  possibly linked to Minoan decline, contested; Antioch 115 CE later); volcanic
  eruptions (Thera/Santorini, Vesuvius 79 CE destroyed Pompeii/Herculaneum); Chinese
  loess cave dwellings (yaodong) vulnerable to quakes (Shaanxi 1556 later). `[27][17]`
- **Medieval (500-1500 CE):** 536 CE volcanic winter (separate note); earthquakes
  (Antioch 526, ~250,000 dead); floods (Yellow River); fire in dense wooden cities
  (London 1666, just after); Great Famine 1315-17 (rains + cold). `[4][17][climate-anomalies]`
- **Early modern (1500-1800):** Lisbon 1755 earthquake/tsunami (~60,000 dead) spurred
  modern seismology and urban planning; Shaanxi 1556 (830,000 dead, loess caves);
  volcanic (Huaynaputina 1600, Tambora 1815 just after); LIA deepening shortened
  growing seasons. `[17][20][climate-anomalies]`
- **Modern (1800-present):** instrumental monitoring, building codes, warning systems;
  deaths shift from natural (cyclones, floods) to economic (hail, hurricane damage);
  preparedness revolution (Bangladesh cyclones); 2004 Indian Ocean tsunami created
  warning systems; 2010 Haiti and 2023 Turkey-Syria showed code enforcement gaps;
  climate change increasing heat extremes and possibly cyclone intensity (contested). `[6][1][2][52][54]`

## 14. Regional gamut

| Region | Dominant hazards | Notes |
|---|---|---|
| Africa | drought/famine (climate-anomalies), floods (Nile, Congo, West Africa), lightning (high rural rates), cyclones (Mozambique, Madagascar), earthquakes (East African Rift, North Africa), wildfires (savanna) | preparedness uneven; high lightning mortality; Indigenous early-dry-season burning `[45][46][6][56]` |
| Americas | hurricanes (Caribbean, Gulf, Atlantic), tornadoes (US), earthquakes (Pacific Ring of Fire: Chile, Peru, Mexico, US West Coast), wildfires (US West, Canada, Brazil), floods; hail (US Great Plains) | US has high economic damage, lower deaths; Latin America higher vulnerability; Indigenous burning in North America (contested extent) `[7][17][34][55]` |
| Asia | cyclones (Bay of Bengal, NW Pacific), monsoon floods, earthquakes (Himalaya, Japan, Turkey, Iran), tsunamis (2004, 2011), volcanoes (Indonesia, Philippines, Japan), hail (Bangladesh 1986 deadliest) | highest death tolls historically (Bhola, Shaanxi, Tangshan, 2004 tsunami, 2023 Turkey-Syria) `[6][9][17][21][54]` |
| Europe | floods (rivers), storms (extratropical, wind), earthquakes (Mediterranean, Turkey, Italy), volcanic (Iceland, Italy), heatwaves, hail (northern Italy) | lower tropical hazard; high economic exposure; NAO variability `[2][17]` |
| Oceania | cyclones (Australia, Pacific islands), bushfires (Australia), earthquakes/tsunamis (New Zealand, Pacific), volcanic (New Zealand, Papua New Guinea) | Aboriginal fire management; NZ building codes post-Christchurch `[51][17]` |

## 15. What matters for a simulation

### 15.1 Mechanisms worth modelling

1. **Hazard as process + separate vulnerability.** Compute hazard intensity (wind speed,
   flood height, shaking intensity, fire spread rate) from physical drivers; apply
   damage/loss functions that depend on construction, wealth, preparedness. Never bake
   a single casualty rate into the hazard. `[6][17][39]`
2. **Tropical cyclone lifecycle:** formation (SST ≥ 26.5 °C, Coriolis, low shear), track
   (west on trades, recurvature at 20-30°), intensity (category), landfall surge and
   rain. Basins and seasons as in §2.2. Rapid intensification as a low-probability
   high-impact branch. `[2][5]`
3. **Storm surge:** wind + pressure + bathymetry; the dominant cyclone killer. Model
   as water height above tide at coast, not as wind damage. `[39][9]`
4. **Tornadoes:** rare, violent, short-lived; model as point/track events with EF
   rating; deaths concentrated in mobile homes and nocturnal events. `[11]`
5. **Floods:** discharge vs. capacity; return-period (AEP) maps; flash vs. riverine
   distinction; compound surge (§5.2). `[41][42][39][53]`
6. **Wildfires:** fuel load/moisture, ignition (lightning/human), spread rate by fuel
   and weather, ember transport; Indigenous mosaic burning as a land-management state. `[57][35][51][55][56]`
7. **Earthquakes:** magnitude (energy) → intensity (shaking) via distance/soil;
   damage by construction type; secondary (tsunami, fire, landslide, liquefaction);
   building-code enforcement as the highest-leverage preparedness. `[14][15][17][54]`
8. **Tsunamis:** triggered by Mw≥7.6 submarine quakes; local (minutes, no warning) vs.
   distant (hours, warning); runup height; evacuation timing. `[19][20][24]`
9. **Volcanic hazards:** pyroclastic flows (valley-following, very fast), lahars
   (rain-triggered long tail), ashfall (wind-driven, widespread); VEI as size scale. `[27][28][29][30]`
10. **Lightning:** death rate as function of development/safe-shelter availability;
    rural agricultural populations most at risk. `[45][46][47]`
11. **Return periods as probabilities:** Poisson baseline with clustering; design
    thresholds (100-yr flood, design earthquake). `[42][19]`
12. **Preparedness as state:** shelters, volunteer networks, warning systems, building
    codes. These are investments that change outcomes by orders of magnitude
    (Bangladesh cyclones). `[52][39]`
13. **Vulnerability factors (§12)** as modifiers on loss functions. `[6][17]`
14. **Compound flooding** as a distinct interaction between river and coastal drivers. `[53]`

### 15.2 What to simplify

- Model **hazard intensity as a scalar per event** (max wind, flood height, MMI,
  runup, spread rate) rather than full physics.
- Use **discrete hazard types** (cyclone, tornado, flood, fire, quake, tsunami,
  eruption, lightning) with characteristic duration, radius, and damage profile.
- Model **damage as intensity × exposure × vulnerability multiplier**, not engineering
  simulation.
- Model **return periods** via Poisson with a rate parameter per hazard per region;
  ignore exact palaeo-records.
- Model **preparedness** as a small set of capability flags (warning system, shelters,
  building code, volunteer network) with effect multipliers.
- Model **storm tracks** as simplified paths (origin, landfall, decay) not full
  meteorology.
- Model **Indigenous fire management** as a land-management state that lowers large-fire
  probability (Australia, and elsewhere where documented). `[51][55][56]`

### 15.3 What to ignore (for this purpose)

- Full atmospheric/oceanic dynamics, convective cells, radiative transfer.
- Engineering-grade damage (fragility curves, structural analysis) beyond intensity
  thresholds.
- Individual insurance policies, tariffs, building-by-building assessment.
- Real-time weather forecasting and nowcasting (use probabilistic warnings).
- Heat/cold extremes and daily weather (see climate-anomalies and a future
  storms-and-hazards-heat-cold note).
- Magic (vision §10: a configuration layer, not a hard-coded exception).

### 15.4 Concrete numbers / priors

- Tropical cyclones: 80-90 named/yr globally; ~half reach hurricane force (≥120 km/h).
  Formation needs SST ≥ 26.5 °C to 50 m, ≥200 mi from equator, low shear. `[2][5]`
- SSHWS categories: Cat 3 (major) 178-208 km/h; Cat 5 ≥ 252 km/h. Damage ~4x per
  category. `[1][10]`
- Storm surge: typically up to 6+ m; extreme 10.5 m (Bhola), runup 50.9 m (2004
  tsunami). `[9][21]`
- Tornadoes: US ~1,200/yr, ~60 deaths/yr; EF4-EF5 = 2.4% of events, 61-65% of
  deaths; EF5 wind > 322 km/h (3-s gust). `[11][13]`
- Floods: flash flood = <6 h; 100-year flood = 1% AEP; P(≥1 in 30 yr) ≈ 26%. `[39][42]`
- Compound flooding: 9.3% of exposed population underestimated if surge ignored. `[53]`
- Wildfires: grass up to 12 km/h; forest surface <0.3 km/h; extreme 10-33 km/h. `[57][35]`
- Lightning: 6,000-24,000 deaths/yr global (estimate, contested); documented sum
  ~3,800-4,600; US ~30/yr. `[45][46][47][48]`
- Earthquakes: Mw +1 = 10x amplitude, ~32x energy; Mw ≥ 7.6-7.8 → destructive
  local tsunami possible (Mw ≥ 8.0 for distant); shallow <70 km. `[14][19]`
- Tsunamis: 89% earthquake-caused; local arrival minutes; max runup 50.9 m (2004),
  39.7 m (Tohoku 2011). `[19][20][21][23]`
- Volcanic: pyroclastic flow >80 km/h, 200-700 °C; lahar 20-200 km/h, tens-hundreds
  of km; ash column 12+ mi in <30 min. `[28][29][30]`
- Preparedness effect: Bangladesh cyclone deaths ~300,000-500,000 (1970) → ~3,400 (Sidr 2007)
  → ~26 (Amphan 2020). `[9][52]`
- Earthquake deaths by construction: Shaanxi 1556 ~830,000 (loess caves); Tangshan
  1976 242,769-655,000 (unreinforced brick); Haiti 2010 46,000-316,000 (contested);
  Turkey-Syria 2023 ~52,000+ (code enforcement). `[17][18][54]`
- Hail: US record diameter 8.0 in (Vivian 2010); world's heaviest 2.25 lb
  (Gopalganj, Bangladesh 1986, 92 dead). `[34][37]`

## 16. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:

- `storms-and-hazards-tropical-cyclones.md` - formation, tracks, basins, surge, case
  studies, Bangladesh preparedness.
- `storms-and-hazards-tornadoes.md` - supercells, EF scale, Tornado Alley/Dixie,
  mobile-home vulnerability, warning systems.
- `storms-and-hazards-floods.md` - hydrology, return periods, floodplain zoning,
  compound flooding, historical great floods.
- `storms-and-hazards-wildfires.md` - fuel, ignition, spread, fire weather, Indigenous
  fire management, suppression.
- `storms-and-hazards-seismic-tsunami.md` - earthquakes, magnitude/intensity, building
  vulnerability, tsunamis, warning systems.
- `storms-and-hazards-volcanic.md` - eruption styles, pyroclastic flows, lahars, ash,
  monitoring, zoning, VEI.
- `storms-and-hazards-lightning-hail.md` - lightning physics, deaths by region,
  hail formation and damage.
- `storms-and-hazards-vulnerability-preparedness.md` - exposure, construction, codes,
  shelters, volunteers, early warning across regions.
- `storms-and-hazards-heat-cold.md` - heatwaves, cold snaps, mortality, and their
  interaction with the hazards above.