# Seasons and winds

> Research note, not a specification. The seasonal cycle and prevailing winds: growing
> seasons, monsoons, temperature cycles, wet and dry seasons, wind systems, and how
> these shape agriculture, travel, fishing, and festivals across regions. Figures
> tagged `(estimate)` or `(contested)` are not direct measurements; conversions are
> the author's arithmetic. Sources are keyed `[1]`-`[44]` in the companion
> [`seasons-and-winds-sources.md`](seasons-and-winds-sources.md).
>
> Related notes in this category: [`climate-anomalies.md`](climate-anomalies.md)
> (ENSO, monsoon failure, volcanic winters, LIA, drought and famine);
> [`storms-and-hazards.md`](storms-and-hazards.md) (cyclones, floods, wildfires,
> earthquakes, eruptions); [`climate-and-society.md`](climate-and-society.md)
> (harvest sensitivity, adaptation, migration, conflict, culture). Related elsewhere:
> [`../economy/agriculture.md`](../economy/agriculture.md) (yields, calendars,
> famine thresholds); [`../demography/migration-and-displacement.md`](../demography/migration-and-displacement.md)
> (refugee flows); [`../economy/surplus-and-storage.md`](../economy/surplus-and-storage.md)
> (granaries, carryover, relief).

Units: km/h, m/s; °C; mm/yr rainfall; days; ° latitude; Sv (sverdrup) = 10^6 m³/s;
My = million years; VEI = Volcanic Explosivity Index. Tags `[1]` etc. refer to the
annotated source list.

## 0. Summary

1. **Earth's seasons are driven by axial tilt (~23.4°), not distance to the Sun.**
   The tilt varies 22.1-24.5° over 41,000 years and the equinoxes precess over
   ~26,000 years (Milankovitch); these cycles pace glacial/interglacial climate [1][13].
2. **The Hadley cell spans roughly 30°N-30°S.** Air rises at the ITCZ, flows poleward
   aloft at 12-15 km, sinks at 25-30° (horse latitudes), and returns as the trade
   winds. The sinking branch creates the subtropical deserts [3][4].
3. **The ITCZ migrates seasonally ~5-7° over oceans and up to ~15-20° over land,**
   driving wet/dry seasons in the tropics; its position and the rain belt can decouple
   over continents [4].
4. **Monsoons are planetary-scale seasonal wind reversals.** South Asian summer monsoon
   onset ~1 June (Kerala), ~10 June (Mumbai); retreat ~1 Oct (Mumbai), ~1 Dec
   (Kerala). Mumbai receives ~2,200 mm/yr, mostly June-September [7].
5. **Westerlies (30-60°) steer extratropical cyclones** west-to-east; the polar jet
   stream travels ~180 km/h typically and up to ~400 km/h [6][8][26].
6. **Ocean currents modify coastal climate:** the Gulf Stream/North Atlantic Drift keeps
   northwest Europe mild and ice-free at latitudes that would otherwise freeze [9][10].
7. **Growing season length is set by latitude and altitude:** tropics year-round
   (water-limited), temperate zones 4-5 months north of 45°, boreal/Scandinavian
   3-5 months; desert lowlands can have a winter growing season [11].
8. **Wind speeds:** trade winds ~10-25 km/h; westerlies moderate to strong; Roaring
   Forties (40-50°S) very strong; polar jet 180-400 km/h [5][6][8].
9. **Regional patterns differ sharply:** monsoon Asia (wet summer, dry winter),
   Mediterranean (dry summer, wet winter), Siberia (continental extremes),
   subtropical deserts (arid year-round), maritime northwest Europe (mild, wet).
10. **Climate zones (Köppen) give a workable first-pass label** for seasonal rainfall
    pattern from temperature and monthly precipitation (tropical wet/dry, Mediterranean
    dry summer, monsoon, oceanic, continental, polar) [12].
11. **Polar regions run on a separate three-cell circulation** with polar easterlies,
    polar night/day and sea ice; growing seasons are effectively absent [37][41][42].
12. **Mountains create their own climate:** temperature falls ~6-7 °C per km of
    elevation; windward slopes are wet, leeward slopes dry (rain shadow) [38][39].
13. **Tropical cyclones** are the main short-lived, high-impact wind/weather events of
    the tropics; their seasons and tracks follow sea-surface temperature and the trade
    winds [27][34].
14. **For a simulation:** model seasons from tilt + insolation + ITCZ migration +
    monsoon reversal; winds as prevailing bands with seasonal strength; growing season
    from temperature and moisture; ocean currents as coastal temperature modifiers;
    mountains by elevation band and windward/leeward flag; cyclones as rare events.

## 1. The driver: axial tilt and insolation

### 1.1 Obliquity and precession

Earth's rotational axis is tilted ~23.44° relative to the orbital plane (the
obliquity). It varies between 22.1° and 24.5° over a ~41,000-year cycle, and the
equinoxes precess with a ~26,000-year period (Milankovitch cycles) [1][13]. These
orbital variations change the seasonal and latitudinal distribution of sunlight and
pace the glacial/interglacial cycles of the Pleistocene [13]. For a fantasy world
generator the obliquity is a tuning knob: higher tilt means stronger seasons, a
longer summer day at high latitudes, and a more extreme annual temperature range.
The polar circle lies at ~66.5° latitude (90° minus the obliquity) [1].

### 1.2 Insolation

The solar constant (total solar irradiance at Earth's mean distance) is ~1361 W/m²
[32]. Because of the tilt, the subsolar point migrates between the Tropic of Cancer
and the Tropic of Capricorn (±23.4°) over the year [1][2]. Key consequences [2][33]:

- The equator receives roughly twice the annual insolation of the poles.
- At mid-latitudes (e.g. 45°), summer daily insolation is roughly double winter
  daily insolation.
- At the equator, seasonal variation in insolation is small (a few percent), but
  there are two peaks per year (near the equinoxes) rather than one.
- Orbital eccentricity changes Earth-Sun distance by ~3%, adding a ~6% insolation
  variation; this is secondary to tilt for seasons.

### 1.3 Why land and sea seasons differ

Land and water absorb and release heat at very different rates: water has a heat
capacity of 3.9-4.2 J g⁻¹ K⁻¹ and mixes heat downward by convection to ~50 m depth,
while rock and soil have 0.19-0.35 J g⁻¹ K⁻¹ and transmit heat only by conduction
[7]. Therefore continental interiors heat and cool rapidly (large annual temperature
range), while maritime climates are mild. This land-sea contrast is the engine of
monsoons [7] and of the difference between, say, Siberia (-40 °C winters, +20 °C
summers) and northwest Europe (mild winters, cool summers) at similar latitudes
[10].

### 1.4 Seasonal declination (for simulation)

The subsolar latitude (declination) δ varies over the year. A standard approximation
[40]:

δ ≈ 23.44° × sin( 360°/365 × (284 + d) )

where d is the day of year (1-365). Top-of-atmosphere insolation at latitude φ and
hour angle h is then proportional to

S = S₀ × (sin φ sin δ + cos φ cos δ cos h)   (zero when negative, i.e. night)

with S₀ ≈ 1361 W/m² [32]. This single function is the input to everything
downstream (temperature, ITCZ, growing season) [2][33]. The formula is an
approximation; exact orbital mechanics also include eccentricity and the equation
of time (estimate) [40].

## 2. Global circulation: Hadley cell, ITCZ, trade winds

### 2.1 Hadley cell

The Hadley circulation is a thermally direct, global-scale overturning of the
troposphere over the low latitudes [3]:

- Air rises near the equator (the ITCZ), where solar heating and latent heat release
  drive convection.
- It flows poleward in the upper troposphere at 12-15 km altitude.
- It cools and sinks in the subtropics at roughly 25-30° latitude.
- It returns equatorward near the surface as the trade winds.

The cell covers almost half of Earth's surface and the annually averaged winds are on
the order of 5 m/s (18 km/h), stronger seasonally [3]. The rising branch releases
latent heat (condensation) and the descending branch produces clear skies and a
surplus of evaporation over precipitation [3]. The Hadley cell is the primary
mechanism of meridional heat transport in the tropics and of angular-momentum
transfer that creates the subtropical jet stream [3][8].

### 2.2 Trade winds

The trade winds (easterlies) blow from the northeast in the Northern Hemisphere and
from the southeast in the Southern Hemisphere, typically 10-25 km/h, strengthening in
winter and when the Arctic Oscillation is in its warm phase [5]. They:

- Converge at the ITCZ (the "doldrums," a belt of calm, light, variable winds and
  heavy thunderstorms near the equator) [4][5][25].
- Steer tropical cyclones across the Atlantic, Pacific, and Indian Oceans [5][27].
- Transport Saharan dust to the Caribbean and the Americas [5].
- Are weaker over the northern Indian Ocean, where monsoon circulation dominates [5].
- Deflect to the west in both hemispheres under the Coriolis effect [34].

### 2.3 The Intertropical Convergence Zone (ITCZ)

The ITCZ is the belt where the northeast and southeast trade winds converge, near the
thermal equator. It appears as a band of thunderstorms encircling the globe [4]. Key
properties:

- **Seasonal migration:** roughly 5-7° over oceans, but up to ~15-20° over land
  (especially Africa), because land heats faster than water [4][3].
- **Over oceans** the migration is constrained by sea-surface temperature; the
  convection is better defined and the seasonal cycle more subtle [4].
- **Double ITCZ:** sometimes a second, weaker convergence zone forms on the other
  side of the equator, with a high-pressure ridge between them [4].
- **Rainfall:** core rainfall often 2,000-4,000 mm/yr; the ITCZ position drastically
  affects rainfall in equatorial nations, producing wet and dry seasons rather than
  warm/cold seasons [4].
- **Calms:** within the ITCZ winds are slight; sailing ships could be stranded for
  days or weeks (the "doldrums") [4][25].
- **Cyclone seedbed:** wind shear along the ITCZ aids tropical cyclogenesis when
  Coriolis force is sufficient (off-equator) [4][27][34].

The ITCZ and the region of maximum rainfall can be decoupled over continents,
modulated by local jets, terrain, moisture recycling, and land cover [4].

### 2.4 Horse latitudes and subtropical highs

At ~30°N and ~30°S the descending branch of the Hadley cell creates subtropical
high-pressure belts (subtropical ridges), with dry, sinking air [3][4][14]. These are
the "horse latitudes," named for sailing ships becalmed there; the descending dry air
produces the major hot deserts (Sahara, Arabian, Sonoran, Atacama, Kalahari,
Australian interior) [3][14]. A subtropical high also drives the trade winds
equatorward and the westerlies poleward [6].

### 2.5 Climate zones (Köppen) [12]

A workable classification of climates by temperature and seasonal rainfall:

- **A tropical**: Af (rainforest, no dry season), Am (monsoon, short dry season),
  Aw/As (savanna, pronounced dry season). All have monthly mean temperature ≥18 °C.
- **B arid**: BW (desert), BS (steppe); threshold depends on temperature and
  seasonality of rain.
- **C temperate**: Cs (Mediterranean: dry summer), Cw (dry winter, monsoon-influenced),
  Cf (no dry season, oceanic).
- **D continental**: Ds (dry summer), Dw (dry winter), Df (no dry season); cold winters.
- **E polar**: ET (tundra), EF (ice cap).

For simulation, Köppen gives a first-pass label for seasonal rainfall pattern and
growing-season type from temperature and monthly precipitation [12].

### 2.6 Coriolis effect [34]

Moving air is deflected to the right in the Northern Hemisphere and to the left in
the Southern Hemisphere; the effect is zero at the equator and strengthens with
latitude and wind speed [34]. It explains:

- trade winds blowing from the NE (NH) / SE (SH) rather than due north-south
  [5][34];
- the poleward deflection of the westerlies;
- why tropical cyclones cannot form within ~5° of the equator (insufficient
  Coriolis) [27][34];
- the rotation sense of cyclones (counterclockwise in the NH, clockwise in the SH).

## 3. Mid-latitudes: westerlies, jet streams, storms

### 3.1 Westerlies

The prevailing westerlies occupy 30-60° latitude in both hemispheres, blowing from
west to east; in the Northern Hemisphere they are predominantly from the southwest,
in the Southern Hemisphere from the northwest [6]. They:

- Originate in the horse latitudes and trend toward the poles [6].
- Steer extratropical cyclones west-to-east across the mid-latitudes [6].
- Are stronger in winter (when the polar cyclone is strongest) and weaker in summer
  [6].
- Are much stronger in the Southern Hemisphere, where land is scarce (the "Roaring
  Forties," "Furious Fifties," "Shrieking Sixties" at 40-60°S) [6][15].
- Carry warm equatorial water and air to the western coasts of continents (e.g.
  Europe, New Zealand) [6].

### 3.2 Jet streams

Jet streams are fast, narrow air currents near the tropopause (9-12 km altitude)
[8]:

- **Polar jet:** ~180 km/h typical, up to ~400 km/h; located 30-60° latitude;
  strongest in winter. Guides storm tracks; its meanders (Rossby waves) can split or
  form eddies [8][26].
- **Subtropical jet:** somewhat higher and weaker, near 30° latitude [8].
- The polar jet "follows the sun," migrating poleward in summer and equatorward in
  winter [8].
- Width typically a few hundred km; vertical thickness <5 km [8].

### 3.3 Extratropical cyclones

Low-pressure systems along the polar front, driven by temperature gradients
(baroclinic zones), bring the routine weather of the mid-latitudes (rain, wind,
snow). They move west-to-east on the westerlies and are more frequent and intense in
winter [6].

### 3.4 Polar regions and the polar cell [37]

Beyond the Ferrel cell, a polar cell occupies ~60-90° latitude: cold, dense air sinks
over the poles and flows equatorward at the surface as the polar easterlies (from
the east/northeast in the NH, east/southeast in the SH), rising at ~60° where they
meet the westerlies at the polar front [37][6]. Consequences:

- polar easterlies are cold and dry; polar regions receive far less precipitation
  than the equator (polar deserts) [37][33].
- extreme seasonality of daylight: polar day/night; the polar circle at ~66.5° marks
  where the Sun can remain above or below the horizon for 24 h [1].
- sea ice and snow cover raise albedo and keep temperatures low; katabatic winds
  (cold, dense air draining off ice sheets and highlands) are persistent and strong
  [41][37][42].
- growing seasons are effectively absent; human settlement historically limited to
  coasts with maritime influence or to brief summer windows [11].

## 4. Monsoons: seasonal reversal

### 4.1 Mechanism

A monsoon is a seasonal reversing wind with corresponding precipitation changes,
driven by the annual migration of the ITCZ and the land-sea heating contrast [7].
The traditional "sea breeze" explanation is no longer considered the cause; the ITCZ
migration is [7]. In summer, land heats faster than ocean, a thermal low develops
over land, moist ocean air flows in, rises, and rains. In winter the cycle reverses:
land cools, high pressure over land, dry continental air flows seaward. Summer
monsoons have a dominant westerly component and ascend (rain); winter monsoons have
an easterly component, diverge and subside (drought) [7].

### 4.2 Global monsoon calendar (selected)

| Location | Onset | Withdrawal | Notes |
|---|---|---|---|
| Kerala, India | ~1 Jun | ~1 Dec | persistent |
| Mumbai, India | ~10 Jun | ~1 Oct | persistent |
| Karachi, Pakistan | late Jun-early Jul | Sep | abrupt |
| Punjab | 1 Jul | 15 Sep | abrupt |
| Colombo, Sri Lanka | 25 May | 15 Dec | persistent |
| Bangkok, Thailand | Apr-May | Oct-Nov | persistent |
| Yangon, Myanmar | 25 May | 1 Nov | persistent |
| Dhaka, Bangladesh | mid-Jun | Oct | abrupt |
| Hanoi, Vietnam | 20 May | Oct | abrupt |
| Beijing, China | 20 Jul | Sep | abrupt |
| Seoul, South Korea | 10 Jul | Sep | abrupt |
| Kagoshima, Japan | 10 Jun | Oct | abrupt |
| Taipei/Kaohsiung, Taiwan | 20/10 May | Oct | abrupt |
| Darwin, Australia | Oct | Apr | persistent |
| Jakarta, Indonesia | Nov | Mar | abrupt |
| Cebu, Philippines | Oct | Mar | abrupt |
| West Africa | ~22 Jun | Sep-Oct | waves |
| Southeast Africa | Jan | Mar | waves |
| Tucson, Arizona, USA | early Jul | Sep | incomplete reversal |
| Northern Mexico | late May | Sep | incomplete reversal |
| Amazon Brazil | Sep | May | waves |
| Southeast Brazil | Nov | Mar | waves |

Source: Wikipedia "Monsoon" summary table [7].

### 4.3 Regional monsoon systems

- **South Asian (Indian) monsoon:** the dominant weather system for ~1.5 billion
  people. Summer southwest monsoon (Jun-Sep) brings 70-90% of annual rainfall; winter
  northeast monsoon (Oct-Dec) brings rain to southeast India (Tamil Nadu) [7].
  Mumbai ~2,200 mm/yr; Cherrapunji (Meghalaya) ~11,000 mm/yr (estimate/observed) [7].
- **East Asian monsoon:** onset May in south China/Taiwan, reaches Beijing by ~20
  July; retreat September. Winter monsoon brings cold, dry Siberian air [7].
- **West African monsoon:** ITCZ reaches West Africa ~22 June; rains Jun-Sep in the
  Sahel/Sudan; the harmattan (dry, dusty NE trade wind) dominates in winter [7][16].
- **North American monsoon:** late June/July onset over Mexico, spreads into the
  southwest US by mid-July; rains July-September over Arizona, New Mexico, etc. [7].
- **Australian monsoon:** onset October-November (Darwin), retreat April; rains
  November-April [7].
- **South American monsoon:** September-March rains over the Amazon and Brazil; dry
  austral winter [7].

### 4.4 Monsoon and the Tibetan Plateau

The northern extent of the South Asian monsoon is influenced by the high Tibetan
Plateau, which heats strongly in summer and draws moist air northward [7]. Uplift of
the plateau (~50 Mya) is linked to monsoon strengthening; monsoon strength has
varied with global climate (weaker during glacial periods) [7].

### 4.5 Variability: MJO and breaks [24]

The Madden-Julian Oscillation is a 30-60 day eastward-moving pulse of enhanced
convection and rainfall in the tropics [24]. It modulates monsoon onset and "breaks"
(dry spells within the wet season) in South Asia, Australia and other monsoon regions
[24]. For simulation, model monsoon rainfall as a seasonal total with a superimposed
30-60 day oscillation and random dry spells [24].

## 5. Ocean currents and coastal climate

### 5.1 Causes

Ocean currents are driven by wind, the Coriolis effect, and density differences
(temperature and salinity) [9][34]. Surface currents follow prevailing winds; deep
thermohaline circulation (the "global conveyor belt") is density-driven, with water
sinking at high latitudes and upwelling elsewhere; transit time ~1000 years for the
oldest waters [9][21].

### 5.2 Climate effects

Ocean currents strongly modify the climate of adjacent coasts [9][10]:

- **Gulf Stream / North Atlantic Drift (warm):** flows from the Gulf of Mexico up the
  US East Coast, then northeast toward Europe. Keeps Ireland, western Britain, and
  Norway several degrees warmer than comparable latitudes; the Norwegian coast
  remains ice-free in winter, allowing settlements like Tromsø (third-largest city
  north of the Arctic Circle) [10].
- **Humboldt (Peru) Current (cold):** cools the coast of Peru; Lima has a cooler
  subtropical climate despite tropical latitude [9][29].
- **Kuroshio (warm):** warms Japan and the northwest Pacific [9][30].
- **Benguela (cold):** cools southwest Africa; supports upwelling and rich fisheries
  [9][31].
- **California Current (cold):** cools the US west coast [9].
- **Agulhas (warm):** flows south along east Africa; historically hindered
  rounding of the Cape [9].

### 5.3 Western boundary currents

Western boundary currents are narrow, fast, and deep (western intensification) [10]:

- Gulf Stream: ~30 Sv through the Florida Straits, increasing to ~150 Sv off
  Newfoundland; ~100 km wide, 800-1,200 m deep, surface speed up to ~2.5 m/s [10].
- The Gulf Stream seasonally shifts closer to the North American coast in summer
  and farther in winter [10].

### 5.4 Upwelling and coastal deserts [28][29][31]

Wind-driven coastal upwelling brings cold, nutrient-rich water to the surface [28].
It cools adjacent coasts and suppresses convection, creating some of the world's
driest coastal deserts (Atacama, Namib) despite cold offshore currents [9][28][29][31].
Upwelling zones also support very productive fisheries (Benguela, Humboldt,
California, Canary) [9][28]. For simulation, treat a cold current plus upwelling as
a strong coastal cooling and rainfall-suppression offset, and as a fisheries bonus.

## 6. Pressure systems and seasonal shift

The global pressure belts (equatorial low, subtropical highs, subpolar lows, polar
highs) shift poleward in summer and equatorward in winter by roughly 5-10° of
latitude [3][4]. This seasonal shift moves the ITCZ, the monsoon trough, the storm
tracks, and the climate zones. Monsoon lows and seasonal thermal lows (e.g. over the
Sahara, the Indian subcontinent, the Australian interior) develop in summer and
attract moist inflow [7]. ENSO (El Niño/La Niña) and the North Atlantic Oscillation
modulate these patterns interannually [8][22][23].

### 6.1 Tropical cyclones (hurricanes/typhoons) [27][34]

Tropical cyclones form over warm water (SST ≳ 26.5 °C), require Coriolis (off-equator),
low vertical wind shear, and a pre-existing disturbance; they are steered by the trade
winds and later recurve into the westerlies [27][34]. Seasons (approximate, peak in
bold):

- North Atlantic: Jun-Nov, peak **Sep** [27].
- Northeast Pacific: May-Nov, peak **Aug-Sep** [27].
- Northwest Pacific: year-round, peak **Jul-Oct** [27].
- North Indian Ocean: Apr-Jun and Oct-Dec, peaks **May** and **Nov** [27].
- South Indian / South Pacific: Nov-Apr, peak **Jan-Feb** [27].

They bring destructive winds, storm surge and extreme rainfall; they disrupt
shipping and agriculture but can relieve drought. For simulation, model as rare,
high-impact events during the warm season in tropical/subtropical waters, with tracks
following prevailing winds [27].

## 7. Growing season and temperature cycles

### 7.1 Definition

The growing season is the portion of the year when temperature, rainfall, and
daylight permit normal plant growth [11]. It is commonly measured as frost-free days
or as days with mean temperature above a threshold (e.g. 5 °C or 10 °C); growing
degree days (GDD) accumulate heat units for crop development [11][35][36].

### 7.2 Length by region

- **Tropics:** year-round in principle, but often interrupted by a dry season or
  heavy rainy season; water, not temperature, is the limit [11].
- **Temperate (North America/Europe):** north of 45°: generally 4-5 months
  (late Apr/May to Sep/Oct); south of 30°: year-round in many areas [11].
- **Mediterranean:** 6+ months; hot dry summers, wet winters [11].
- **Desert Southwest (USA):** effectively a winter growing season (Oct-Apr), since
  summer is too hot and arid [11].
- **Scandinavia/Russia:** 3-5 months, but extreme summer daylight (17+ hours) allows
  rapid growth [11].
- **Highlands:** shorter than lowlands at the same latitude (cooler) [11].

### 7.3 Temperature cycles

- **Continental:** large annual range (Siberia roughly -40 °C to +20 °C); cold
  winters, warm summers [6].
- **Maritime:** small range (NW Europe, Pacific Northwest); mild winters, cool
  summers [6][10].
- **Tropical:** small range (~2-5 °C) but large wet/dry contrast [4].
- **Monsoon regions:** hot pre-monsoon (Apr-May), then cooler and wet during the
  monsoon, dry and mild in winter [7].

### 7.4 Frost

Frost (surface temperature ≤0 °C) ends the growing season for frost-sensitive crops.
In the continental US, freezing days have been declining with warming (estimate,
recent trend) [11]. Frost dates are a key agricultural calendar anchor [11][35].

### 7.5 Mountains, elevation and lapse rate [38][39]

Temperature falls with altitude at roughly 6-7 °C per km in the lower troposphere
(environmental lapse rate; varies with moisture) [38]. Orographic lift makes
windward slopes wetter and leeward slopes drier (rain shadow) [39]. Consequences for
simulation:

- highlands at a given latitude have shorter growing seasons and cooler temperatures
  than lowlands [11][38];
- windward mountain slopes receive more rain and support denser vegetation; leeward
  slopes can be arid (e.g. Patagonia, central Asia) [39];
- föhn/chinook winds can raise temperatures dramatically on the lee side [19];
- mountain/valley breezes are diurnal [20].

## 8. Local and regional winds

Beyond the planetary systems, local winds shape daily life and agriculture [16]-[20]:

- **Sea/land breeze:** diurnal reversal driven by differential heating of land and
  water; sea breeze in daytime cools coasts [20].
- **Mountain/valley (anabatic/katabatic):** daytime upslope, nighttime downslope
  drainage of cold air [20].
- **Föhn/Chinook:** warm, dry downslope wind on the lee of mountains; can raise
  temperature dramatically and melt snow [19].
- **Mistral (France) and Bora (Adriatic):** cold, strong northerly/northeasterly
  winds [18][43].
- **Sirocco (Mediterranean) and Khamsin (Egypt):** hot, dusty southerly winds
  [17].
- **Harmattan (West Africa):** dry, dusty NE trade wind in winter (Dec-Mar); lowers
  humidity, can damage crops and health [16].
- **Santa Ana (California):** hot, dry offshore wind; fire risk [44].
- **Monsoon (habagat/amihan, Philippines):** southwest summer / northeast winter
  reversal [7].
- **Katabatic (polar/ice sheets):** cold, dense air draining off ice sheets and
  highlands; persistent and strong [41].

## 9. A slice through the ages

### Prehistory (before ~3000 BCE)

- Pleistocene glacial cycles driven by Milankovitch (tilt, precession, eccentricity)
  shifted the ITCZ and monsoons; glacial periods generally weakened monsoons and
  expanded deserts, interglacials allowed Sahara greening (African humid periods)
  [1][13].
- Human migration routes followed climate corridors and were blocked by ice and
  desert (estimate) [13].
- Holocene (from ~11,700 BP): the Holocene Climate Optimum (~6000 BCE) was
  warmer/wetter in many regions; the 8.2 ka cooling event (~160 yr) disrupted some
  regions (estimate) [13].
- East Asian summer monsoon peaked in the mid-Holocene (~6,000 BP) then weakened;
  South Asian monsoon strengthened after the Last Glacial Maximum in pulses [7].

### Ancient (~3000 BCE-500 CE)

- Agriculture keyed to seasonal cycles: Nile flood (Ethiopian monsoon rains) with a
  single annual crop; Mesopotamian irrigation; Mediterranean dry farming; Andean
  vertical zonation [7][11].
- Roman Climate Optimum (~250 BCE-400 CE) with relatively mild conditions; cooling
  after ~400 CE may have contributed to migration-period stresses (contested)
  [climate-anomalies §8].
- Monsoon strength varied with global climate (weaker during glacial periods) [7].

### Medieval (~500-1500 CE)

- Medieval Climate Anomaly (regional, ~950-1250) then Little Ice Age onset (~1300)
  shortened growing seasons in Europe, contributing to famine and settlement change
  [10][11][climate-anomalies].
- Great Famine of 1315-17 (rains + cold) [climate-anomalies].
- Norse Greenland abandoned by ~1410 as climate cooled [climate-anomalies].

### Early modern (~1500-1800)

- Little Ice Age deepened; global exploration and trade followed the trade winds and
  monsoon routes (volta do mar, Manila galleons, Indian Ocean monsoon trade)
  [5][7].
- Eruptions such as Huaynaputina (1600) caused volcanic winters [climate-anomalies].

### Modern (~1800-present)

- Instrumental record; anthropogenic warming lengthening growing seasons (fewer
  freezing days in the US) and shifting monsoon and jet-stream patterns [8][11].
- ENSO monitoring; 1876-78 global drought; 1991 Pinatubo as modern volcanic-winter
  analogue [climate-anomalies].

## 10. Regional climate regimes (wide gamut)

### 10.1 Africa

- **Sahara/interior:** hot desert; arid year-round; occasional haboob dust storms;
  large diurnal range [14].
- **Sahel/Sudan:** semiarid; depends on the West African monsoon (Jun-Sep) for
  most precipitation; harmattan in winter [7][16].
- **West African coast:** tropical wet/dry; monsoon rains Jun-Sep [7].
- **East Africa:** bimodal rainfall (Mar-May "long rains," Oct-Dec "short rains");
  influenced by Indian Ocean and ITCZ; highlands cooler [4].
- **Southern Africa:** summer rainfall (Nov-Mar) in the east/southeast; winter
  rainfall (Cape) in the southwest; Benguela Current cools the west coast; Kalahari
  arid [9][31].
- **Madagascar:** trade winds on the east coast; cyclones [27].
- **Deep time:** African humid periods greened the Sahara during interglacials
  [1][13].

### 10.2 The Americas

- **Mesoamerica/Caribbean:** wet season May-Oct; trade winds; hurricane season
  Jun-Nov [5][27].
- **Southwest US/Mexico:** North American monsoon Jul-Sep; winter growing season in
  low deserts [7][11].
- **Eastern US:** four seasons; westerlies; hurricanes along the Gulf Stream [10].
- **Pacific Northwest:** maritime; wet winters, dry summers; mild [6][10].
- **Amazon:** wet year-round with a peak; South American monsoon Sep-Mar [7].
- **Andes:** vertical zonation; dry/wet seasons; cold at altitude; frost risk;
  Atacama coastal desert (cold current + upwelling) [11][28][29].
- **Southern Cone (Chile/Argentina):** Mediterranean climate in central Chile;
  strong westerlies; cold Humboldt Current [6][9].
- **Patagonia:** very strong westerlies; rain shadow east of the Andes [6][39].

### 10.3 Asia

- **South Asia:** monsoon-dominated; wet summer (Jun-Sep), dry winter; pre-monsoon
  heat; winter NE monsoon brings rain to Tamil Nadu [7].
- **East Asia:** monsoon; wet summer, dry/cold winter (Siberian air) [7].
- **Southeast Asia:** tropical wet/dry or equatorial; monsoon reversal; typhoons
  [7][27].
- **Central Asia:** continental; cold winters, hot summers; steppe/desert; rain
  shadow [6][39].
- **Siberia:** extreme continental; -40 to +20 °C; short growing season [6][11].
- **Tibetan Plateau:** high altitude; short growing season; strengthens monsoon
  [7][38].
- **Middle East:** Mediterranean coast wet in winter; interior arid; hot, dry
  summers; seasonal dust storms (estimate).

### 10.4 Europe

- **Mediterranean:** dry summer, wet winter; mistral/sirocco; 6+ month growing
  season [11][17][18].
- **Northwest Europe:** maritime; mild, wet year-round; Gulf Stream influence [10].
- **Continental Europe:** cold winters, warm summers; westerlies bring cyclones [6].
- **Scandinavia:** short growing season but long summer daylight; ice-free Atlantic
  coast; Baltic historically froze [10][11].
- **Eastern Europe/steppe:** continental; cold winters [6].

### 10.5 Oceania

- **Australia:** monsoon north (wet Nov-Apr); Mediterranean southwest; arid
  interior; temperate southeast; ENSO drought risk [7][9].
- **New Zealand:** maritime; strong westerlies; mild [6].
- **Pacific islands:** trade winds; wet season; typhoons/hurricanes [5][27].
- **New Guinea highlands:** taro/yam; cooler at altitude [38].

### 10.6 Polar and high-mountain (cross-cutting)

- **Polar regions:** polar easterlies, ice/snow, katabatic winds, no growing season
  [37][41][42].
- **High mountains:** lapse rate, rain shadow, alpine tundra [38][39].

## 11. What matters for a simulation

### 11.1 Mechanisms worth modelling

1. **Axial tilt + insolation -> seasonal temperature.** Compute top-of-atmosphere
   insolation from latitude, declination (tilt), and day of year. This single
   function drives everything downstream [1][2][40].
2. **Land-sea heat capacity contrast.** Continental interiors get large annual
   ranges; coasts stay mild. Model as a "continentality" factor on temperature
   amplitude [7].
3. **Hadley cell + ITCZ migration.** Model the ITCZ latitude as a function of
   season and continentality (5-7° over ocean, 15-20° over land). Rainfall is high
   where the ITCZ sits; dry where it does not [3][4].
4. **Monsoon reversal.** Where land-sea contrast is strong (Asia, West Africa,
   Australia, Americas), flip wind direction and rainfall between summer and winter
   [7].
5. **Westerlies and jet stream.** Mid-latitude (30-60°) west-to-east flow; stronger
   in winter; storm tracks follow [6][8].
6. **Trade winds.** Tropical (0-30°) east-to-west flow; converge at ITCZ; drive
   tropical cyclones and ocean currents [5].
7. **Ocean currents as coastal modifiers.** Warm currents (Gulf Stream, Kuroshio)
   add a few degrees to coastal winter temperatures; cold currents (Humboldt,
   Benguela, California) subtract. Model as a coastal temperature offset by current
   type [9][10].
8. **Growing season.** Derive from temperature (frost-free days or days >threshold)
   and moisture; gate agriculture and festivals [11][35].
9. **Local winds.** Optional layer: sea breeze, mountain/valley, föhn, harmattan,
   katabatic, etc. for settlement/travel flavour [16]-[20][41].
10. **Pressure systems.** Subtropical highs -> deserts at ~30°; subpolar lows ->
    stormy mid-latitudes. Model as rainfall suppression/enhancement by latitude band
    [3][4].
11. **Climate zones (Köppen).** Classify from monthly temperature and precipitation
    into tropical/arid/temperate/continental/polar with seasonal rainfall subtype
    [12].
12. **Coriolis.** Deflect winds right (NH) / left (SH); prevent cyclone genesis
    within ~5° of the equator [34].
13. **Polar cell.** High latitudes (60-90°): polar easterlies, sea ice, katabatic
    winds, no growing season [37][41][42].
14. **Mountains.** Elevation bands with lapse rate ~6-7 °C/km; windward (wet) vs
    leeward (rain shadow) flag [38][39].
15. **Tropical cyclones.** Rare, high-impact warm-season events in tropical/
    subtropical waters; tracks follow trade winds then recurve [27].
16. **MJO.** 30-60 day oscillation modulating monsoon onset and breaks [24].
17. **Upwelling/coastal deserts.** Cold currents + upwelling -> strong cooling and
    rainfall suppression plus fisheries bonus [28][29][31].

### 11.2 What to simplify

- Use a **seasonal cycle** (4 seasons or wet/dry) rather than daily weather.
- Model **rainfall as a monthly/seasonal total** driven by ITCZ position and monsoon
  flag, not convective cells.
- Model **temperature** as a sinusoid with amplitude by latitude and continentality,
  plus a coastal current offset.
- Model **winds** as prevailing direction + seasonal strength by latitude band, not
  gusts.
- Model **growing season** as a count of suitable days, not plant physiology.
- Model **ocean currents** as a small set of named currents with a temperature
  offset, not full circulation.
- Model **climate zones** as a label derived from temperature and monthly
  precipitation [12].
- Model **mountains** as elevation bands with a lapse-rate offset and a
  windward/leeward flag.
- Model **polar regions** as a separate cell with polar easterlies and sea-ice
  albedo.
- Model **cyclones** as stochastic events with a season and a track.
- Model **MJO** as a 30-60 day rainfall oscillation.

### 11.3 What to ignore (for this purpose)

- Exact radiative transfer, cloud microphysics, and atmospheric chemistry.
- Daily weather variability beyond a seasonal mean + random noise.
- Detailed ocean circulation dynamics (thermohaline, eddies) beyond coastal offsets.
- Climate change scenarios unless the simulation spans centuries/millennia (then
  use Milankovitch cycles) [1][13].
- Magic (vision §10: a configuration layer, not a hard-coded exception).

### 11.4 Concrete numbers / priors

- Axial tilt: 23.4° (range 22.1-24.5° over 41,000 yr) [1][13].
- Solar constant: ~1361 W/m² [32].
- Hadley cell extent: ~30°N to ~30°S; sinking branch ~25-30° [3].
- ITCZ migration: 5-7° over oceans, up to 15-20° over land [4].
- Trade wind speed: 10-25 km/h [5].
- Westerly (Roaring Forties) speeds: strong, often 40-80 km/h sustained (estimate)
  [6][15].
- Polar jet speed: ~180 km/h typical, up to ~400 km/h [8][26].
- Monsoon onset (South Asia): Kerala ~1 Jun, Mumbai ~10 Jun; retreat Mumbai ~1 Oct,
  Kerala ~1 Dec [7].
- Mumbai annual rainfall: ~2,200 mm, mostly Jun-Sep; Cherrapunji ~11,000 mm [7].
- West Africa monsoon: ITCZ arrives ~22 Jun, retreats Sep-Oct [7].
- North American monsoon: onset late Jun/early Jul, retreat Sep [7].
- Australian monsoon: Oct-Apr [7].
- Growing season: tropics year-round; temperate 4-5 months north of 45°;
  boreal/Scandinavian 3-5 months; desert winter Oct-Apr [11].
- Gulf Stream: 30 Sv (Florida) to 150 Sv (Newfoundland); speed up to 2.5 m/s;
  width ~100 km [10].
- Temperature amplitude: continental ~60 °C annual range (Siberia), maritime
  ~10-15 °C [6][10].
- Heat capacity: water 3.9-4.2 J g⁻¹ K⁻¹; rock/soil 0.19-0.35 J g⁻¹ K⁻¹ as
  given by [7] (conventional mineral/soil values are ~0.8-1.5 J g⁻¹ K⁻¹, so the
  source figure appears to be in cal g⁻¹ K⁻¹; the qualitative contrast holds).
- Lapse rate: ~6-7 °C per km of elevation [38].
- Polar circle: ~66.5° latitude [1].
- Cyclone SST threshold: ≳26.5 °C; seasons as in §6.1 [27].
- MJO period: 30-60 days [24].
- Köppen tropical threshold: monthly mean ≥18 °C [12].
- Upwelling: strong coastal cooling and rainfall suppression (estimate) [9][28].

## 12. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:

- `seasons-and-winds-axial-insolation.md` - tilt, precession, insolation, Milankovitch.
- `seasons-and-winds-hadley-itcz.md` - Hadley cell, ITCZ, trade winds, horse latitudes.
- `seasons-and-winds-monsoons.md` - monsoon mechanisms and regional calendars.
- `seasons-and-winds-westerlies-jets.md` - westerlies, jet streams, storm tracks.
- `seasons-and-winds-ocean-currents.md` - currents and coastal climate offsets.
- `seasons-and-winds-growing-seasons.md` - growing season, frost, GDD, agriculture.
- `seasons-and-winds-local-winds.md` - sea breezes, mountain winds, named regional
  winds, katabatic.
- `seasons-and-winds-regional-regimes.md` - Africa, Americas, Asia, Europe, Oceania
  in depth.
- `seasons-and-winds-polar-and-mountains.md` - polar cell, sea ice, lapse rate, rain
  shadow.
- `seasons-and-winds-tropical-cyclones.md` - seasons, tracks, impacts.
- `seasons-and-winds-climate-zones.md` - Köppen classification and simulation labels.