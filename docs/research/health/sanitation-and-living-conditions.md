# Sanitation and living conditions

> Research note, not a specification. The everyday environment that shaped health:
> water supply, sewage and waste, bathing, housing, crowding, smoke and cooking
> fires, occupational hazards, and how cities and villages differed across
> cultures and eras. Figures tagged "estimate" or "contested" are not direct
> measurements. Sources are keyed in `sanitation-and-living-conditions-sources.md`;
> a bracketed number such as `[12]` refers to that entry.

Units: litres per person per day (L/person/day) for water; persons per room or
per dwelling for crowding; deaths per year for disease burden; parts per
million or micrograms per cubic metre (μg/m³) for air pollution where stated.
Dates CE unless stated.

Companion notes in this category: [`disease-and-mortality.md`](disease-and-mortality.md),
[`nutrition-and-stature.md`](nutrition-and-stature.md),
[`medicine-and-healing.md`](medicine-and-healing.md).

## 0. Summary

1. **Health was made in the home and the street, not just in the clinic.**
   Water source, waste disposal, fuel, housing, and crowding together set the
   fecal-oral and respiratory disease load of a settlement [1][2].
2. **Clean water at scale is an engineering achievement, not a default.**
   Wells, springs, qanats, aqueducts, and cisterns decided where large
   settlements could exist; Roman aqueducts supplied Rome with water of
   varying quality, the best reserved for drinking [3][16].
3. **Sewerage usually meant "move the waste somewhere else", not treat it.**
   For most of history raw sewage went to rivers, fields, or the sea; night
   soil was collected and reused as fertilizer in China, Japan, Mesoamerica,
   and elsewhere [1][7].
4. **Latrines and public baths are old, but coverage was uneven.** Indus
   Valley cities had covered drains c. 2350 BCE; Roman public latrines from the
   2nd century BCE; medieval European cities often had cesspits and open
   gutters [1][3].
5. **Bathing was widespread across cultures, but its form varied.** Roman
   thermae, Islamic hammams, Japanese sentō, Finnish sauna, and Mesoamerican
   temazcal all combined cleansing with social and ritual functions [4].
6. **Indoor smoke from cooking and heating is a major killer.** WHO's 2019
   estimate is 3.2 million premature deaths per year from household air
   pollution (an older WHO figure widely quoted is 3.8 million); about 3
   billion people cook over open fires or rudimentary stoves using wood,
   charcoal, dung, and crop residues [5][14].
7. **Crowding turns infection into catastrophe.** Body lice (typhus), TB, and
   respiratory disease track density; the urban penalty (mortality exceeding
   births) was partly a crowding and sanitation effect [2][6][17].
8. **Occupational hazards predate industrialization.** Mining dust, metal
   fumes, and textile dust were recognized causes of lung disease by the 16th
   century (Paracelsus, Agricola, Ramazzini) [6].
9. **Cities were dirtier than villages, but not uniformly.** Some pre-modern
   cities (Indus, Roman, Islamic) had sophisticated water and waste systems;
   most medieval and early-modern cities did not [1][3].
10. **Fecal-oral disease is the signature of bad sanitation.** Cholera, typhoid,
    dysentery, and helminth infections track water and waste; cholera alone
    causes 1.3-4.0 million cases and 21,000-143,000 deaths per year today
    [8][9].
11. **Beliefs shaped investment before mechanisms were known.** Miasma theory
    (disease as "bad air") motivated sanitation reforms that removed smells
    before germ theory explained why they worked [15].
12. **Sanitation gains came late.** Sewer networks, water treatment, and
    soap at mass scale are 19th-century developments in Europe and North
    America [1][4].

## The problem

A world simulation that models disease only as a pathogen property misses the
environment that decided whether the pathogen could spread. Sanitation and
living conditions are the *substrate* of the fecal-oral and respiratory
disease load: water source, waste disposal, bathing, housing materials and
fuel, indoor smoke, crowding, and occupation. These vary by settlement size,
culture, era, and wealth, and they change only slowly (infrastructure) or
suddenly (fire, war, migration).

The mechanisms a simulation must get right:

- **Water source and quality**: well, spring, river, rainwater, qanat,
  aqueduct, cistern; stored vs. flowing; contamination.
- **Waste disposal**: open defecation, pit latrine, cesspit, pail closet,
  sewer, night soil reuse; distance from water and food.
- **Bathing and personal cleanliness**: frequency, water temperature, soap,
  communal vs. private, ritual vs. hygienic.
- **Housing**: materials, ventilation, hearth placement, fuel, density per
  room, number of occupants.
- **Indoor smoke**: fuel type, stove type, ventilation, cooking location.
- **Crowding**: persons per dwelling/room, urban density, shared sleeping.
- **Occupation**: dust, fumes, heat, water, accidents.
- **Urban vs. rural**: infrastructure, density, waste accumulation.
- **Fecal-oral disease load**: cholera, typhoid, dysentery, helminths as
  functions of water and waste [8][9][10][7].
- **Belief and motivation**: miasma (bad air) beliefs drove early reforms
  before germ theory [15].

## Mechanisms

### 1. Water supply

Water sources, in roughly increasing reliability and scale [1]:

| Source | Where common | Quality | Scale |
|--------|--------------|---------|-------|
| Rainwater (cisterns) | Dry regions, islands, roofs | Good if stored cleanly; stagnates | Household-neighbourhood |
| Springs | Hills, oases, temple sites | Usually good; can be contaminated | Village-town |
| Wells (dug/drilled) | Most settled areas | Variable; shallow wells often contaminated | Household-neighbourhood |
| Rivers/streams | River valleys, floodplains | Often contaminated downstream of settlements | City (with transport) |
| Qanats / falaj | Iran, Oman, arid regions | Good; underground, low evaporation | Town-region |
| Aqueducts | Rome, Greece, Mesoamerica, South Asia | Good at source; degrades in distribution | City |
| Stored (tanks, stepwells) | South Asia, Sri Lanka | Stagnation risk | City |

Key points [1][3][16]:

- Settlement size was limited by water availability until infrastructure
  (wells, aqueducts, tanks) raised the ceiling.
- Flowing water is safer than stored water: the Roman system used aqueduct
  flow to flush latrines and sewers; stagnant cisterns and wells were more
  often contaminated.
- Water was rarely treated before the modern era. Sand filtration and
  chlorination are 19th-20th century [1].
- Lead pipes were used in Rome, but running water and scale deposition
  mitigated lead poisoning risk [3][16].
- Where water was scarce, quality suffered: in medieval Cairo, Ali ibn Ridwan
  (11th c.) complained that sewers from latrines emptied into the Nile and
  that people drank the mixture when flow was low [1].
- Qanats tap groundwater in arid regions and deliver it by gravity over
  long distances with little evaporation [1].
- Stepwells and tanks (South Asia) stored monsoon water for dry seasons but
  stagnated and could be contaminated [1].
- Maya households used porous limestone cylinders as ceramic-style water
  filters [1].

**Numbers** (estimates and contested where noted):

- Roman aqueducts: eleven systems supplied Rome; Frontinus (1st c. CE)
  described a carefully managed distribution reserving the best water for
  drinking and cooking, second quality for fountains and baths, and finally
  sewers [3].
- Total Roman water supply per capita is estimated at roughly 200-1,000 L/person/day
  including fountains, baths, and sewer flushing, but only a small fraction was
  drinking water; modern basic needs are estimated at 20-50 L/person/day
  (estimate) [3][1].
- Modern "safely managed" water is a 20th-century achievement; most pre-modern
  settlements had "unimproved" or shared sources by modern definitions [2].
- Nepal's dhunge dhara stone fountains (from ~550 CE) still supplied water to
  about 10% of Kathmandu's population in 2010 [1].

### 2. Sewage, waste, and latrines

Waste disposal options, in increasing effectiveness [1][2][7]:

| Method | Era/region | Notes |
|--------|------------|-------|
| Open defecation / bush | Universal, rural | Lowest cost; highest disease risk; still common in some regions [2] |
| Cesspit / pit latrine | Medieval Europe, many regions | Collects waste; must be emptied; contaminates groundwater if shallow [1][7] |
| Pail closet + night soil collection | China, Japan, UK (19th c.) | Waste collected at night and reused as fertilizer; manual handling risk [7] |
| Street gutters / open drains | Medieval cities | Waste flows to river; flooding spreads it [1] |
| Covered sewers | Rome, Indus, Islamic cities | Moves waste away; usually no treatment; outfall to river/sea [1][3] |
| Sewage farms / land application | 16th c. Europe onward | Disposal + fertilization; later regulated [1] |
| Sewage treatment | 19th-20th c. | Modern; not available pre-modern [1] |

Key points [1][3][7][8][9][10]:

- **Indus Valley** (c. 2350 BCE): covered brick sewers, house drains, soak pits,
  public and private baths; among the earliest urban sanitation systems [1].
- **Mesopotamia** (c. 4000 BCE): clay sewer pipes at Nippur and Eshnunna;
  brick latrines at Uruk (3200 BCE) [1].
- **Egypt** (c. 2400 BCE): copper drainage pipes in the Pyramid of Sahure
  complex [1].
- **Rome**: Cloaca Maxima and a network of sewers from c. 500 BCE; public
  latrines from the 2nd century BCE; most dwellings not connected; waste also
  thrown into streets [3].
- **Islamic cities**: Baghdad (8th-13th c.) had a sewer system and 65,000 baths
  (claim, possibly exaggerated); Fustat had multi-storey buildings with flush
  toilets connected to water supply [1].
- **Medieval Europe**: unsanitary conditions widespread; River Fleet (London) and
  covered gutters; pail closets, outhouses, cesspits [1].
- **Night soil**: in China and Japan waste was collected and sold as fertilizer;
  in Aztec chinampas human waste fertilized crops; in Edo, waste of the rich
  fetched higher prices [7].
- **Reuse risk**: unprocessed human feces carries helminth eggs and pathogens;
  night soil use is linked to parasitic worm infections [7].
- **Fecal-oral transmission**: cholera, typhoid, and dysentery spread through
  contaminated water and food; the F-diagram (feces, fingers, flies, fields,
  fluids, food) frames the routes [2][8][9][10].

**Latrine prevalence** (estimates, uneven coverage):

- Roman public latrines: free or small charge; shared sponges (xylospongium)
  became bacterial breeding grounds [3].
- Medieval European cities: cesspits and outhouses common; coverage variable;
  "gong farmers" removed waste at night in Tudor England [7].
- Modern: 4.5 billion people lacked safely managed sanitation as of 2017
  (estimate) [2].

### 3. Fecal-oral disease links

Pathogen parameters (CFR, R0, geography) are in `disease-and-mortality.md`;
this section covers the environmental substrate. Cholera, typhoid, dysentery,
and helminths are the diseases most directly tied to water and waste
[8][9][10][7]:

- **Cholera** (*Vibrio cholerae*): fecal-oral water transmission; originated in
  Bengal; seven pandemics; explosive in cities with shared water; CFR >50%
  untreated, <1% treated; 1.3-4.0 million cases and 21,000-143,000 deaths
  per year today [8][9].
- **Dysentery** (bacillary and amoebic): fecal-oral; major child killer;
  strongly linked to water and sanitation [10].
- **Typhoid** (enteric fever): fecal-oral; tracked contaminated water and food
  in cities [1][2].
- **Helminths** (intestinal worms): transmitted by night soil reuse and
  contaminated water/food; chronic infection reduces nutrition and work
  capacity [7].
- **Sanitation as intervention**: removing the fecal-oral route (clean water,
  latrines, hand washing) cuts these diseases even without germ theory
  [2][15].

### 4. Bathing and personal cleanliness

Bathing practices across cultures [4]:

| Practice | Region/era | Notes |
|----------|------------|-------|
| Thermae (public baths) | Rome | Free or small fee; cold/warm/hot rooms; social centres; doctors prescribed baths [4] |
| Hammam (steam bath) | Islamic world | Ritual purity (wudu, ghusl); widespread; rated in travel guides [1][4] |
| Sentō / onsen | Japan | Public baths; Buddhist purity influence; segregation by sex from 1870s [4] |
| Temazcal | Mesoamerica | Steam bath with ritual and therapeutic use; still used [4] |
| Sauna / banya | Finland, Russia, Scandinavia | Hot air/steam; social and cleansing [4] |
| Sweat lodge | Indigenous North America | Ritual purification [4] |
| River/spring bathing | Many cultures | Daily in India (3 baths/day recorded); common in Mesoamerica [4] |

Key points [4][1][3]:

- **Ancient Rome**: bathing was a daily social activity; the sick and healthy
  sometimes bathed together, spreading disease [3][4].
- **India**: grihya sutras (500 BCE) record 3 daily baths and washing; still
  practiced in some communities [4].
- **China**: bathing traceable to Shang dynasty (1600-1046 BCE); Han officials
  had a bath day every 5 days [4].
- **Islamic world**: ritual purity requirements (wudu 5x daily, ghusl)
  drove bathhouse construction across the Islamic world [1][4].
- **Medieval Europe**: public baths common in larger towns; declined after the
  Black Death and syphilis; some false beliefs that bathing opened pores to
  disease [4].
- **Soap**: mass production and advertising from the mid-19th century; before
  that soap was a luxury; washing with water, sand, or ash was common [4].
- **Frequency**: pre-industrial Europeans often bathed weekly or less; a
  Saturday night bath became common in the early 20th century; daily bathing
  required indoor plumbing [4].
- **Christianity**: church-built public baths near monasteries and pilgrimage
  sites; bathing urged as bodily need by Gregory the Great [1].
- **Maya**: household water filters and underground aqueducts at Palenque [1].

### 5. Housing, fuel, and indoor smoke

Housing materials and fuel shaped the indoor environment [5][13][14]:

| Factor | Variation | Health effect |
|--------|-----------|---------------|
| Materials | Thatch, mud, wood, stone, brick, adobe | Insulation, damp, pests, fire risk |
| Ventilation | Open hearth, chimney, window, none | Smoke clearance, air exchange |
| Fuel | Wood, charcoal, dung, crop residues, coal, peat | Smoke, CO, PM2.5, SO2 |
| Hearth | Open fire, 3-stone stove, improved stove, chimney | Smoke exposure, burns |
| Crowding | Persons per room, shared sleeping | Transmission of respiratory disease |
| Damp | Roof leaks, ground moisture, flooding | Mold, respiratory illness |

Indoor smoke [5][14]:

- WHO estimates 3.2 million premature deaths in 2019 from household air
  pollution, including 237,000 children under 5 [14]. An older WHO figure of
  3.8 million deaths per year from cooking-related indoor air pollution is
  still widely quoted, and is the figure in the Wikipedia source [5].
- About 3 billion people cook over open fires or rudimentary stoves [5].
- Fuels: wood, charcoal, animal dung, crop residues; smoke contains
  particulates (PM2.5), CO, NOx, SO2, and black carbon [5].
- Women and children bear the greatest exposure (cooking is women's work in
  most societies) [5].
- Improved stoves and chimneys reduce exposure but require materials,
  knowledge, and maintenance [5].
- In cold climates, heating fires added to cooking smoke; coal in industrial
  cities added SO2 and smog [5].
- Building materials themselves can pollute: VOCs from paints, varnishes,
  adhesives; asbestos; radon (modern concerns) [5].

**Housing and crowding** (estimates):

- Pre-modern urban housing was dense: tenements in Rome (insulae), medieval
  European cities, and early industrial cities had multiple families per
  building [13][3].
- Rural housing was usually less crowded but more exposed to animals, insects,
  and damp [13].
- Smoke was often the dominant indoor pollutant in rural homes; damp and mold
  in urban ones [5].

### 6. Crowding

Crowding is a transmission amplifier [2][6][11][12][17]; the disease-side
multipliers are in `disease-and-mortality.md` §7:

- **Typhus** (epidemic): body louse (*Pediculus humanus corporis*); thrives
  in crowded, unwashed conditions; CFR 5-40% (up to 60-70% in epidemics)
  [11].
- **Tuberculosis**: tracks crowding and poor ventilation; 35-40% mortality in
  18th-19th century peaks; 800-1,000 per 100,000 per year in cities
  [12][17].
- **Respiratory infections**: influenza, measles, pneumonia spread faster in
  dense housing [2].
- **Urban penalty**: pre-modern cities were demographic sinks; mortality
  exceeded births; London life expectancy 25-30 years in the 17th-18th
  centuries vs. national 35-40 [2][17].
- **Ships, camps, prisons, besieged cities**: epidemic amplifiers [2].

**Numbers** (estimates):

- Persons per room: 4-8+ in poor urban housing (estimate); rural dwellings
  often 1-2 rooms for the whole family [13].
- Urban density: 100-300+ persons per hectare in dense pre-modern cities
  (estimate) [13].
- Typhus: 25-30 million cases and 2-3 million deaths in Russia 1918-1922
  [11].

### 7. Occupational hazards

Occupational health risks by sector [6][16]:

| Sector | Hazards | Historical recognition |
|--------|---------|------------------------|
| Mining | Silica dust, coal dust, toxic gases, cave-ins, flooding | Paracelsus (1533-34), Agricola (1556): dust "eats away the lungs" [6] |
| Metallurgy/smelting | Lead, mercury, arsenic fumes, heat | Ellenbog (1473), Ramazzini (1700) [6][16] |
| Textiles | Cotton dust, flax dust, noise, machinery | Factory Acts (1802-1844) [6] |
| Agriculture | Zoonoses, pesticides (modern), ergonomic, sun | Less studied; high injury rates [6] |
| Construction | Falls, crushing, dust (silica) | Ancient; building collapses [6] |
| Domestic service | Burns, falls, chemical (lye) | Understudied [6] |
| Chimney sweeping | Soot, cancer (scrotal) | Pott (1775): first occupational cancer [6] |
| Tanning/leather | Tannins, lime, disease | Roman period onward [6] |
| Pottery/ceramics | Silica dust, lead glazes | Ancient [6] |

Key points [6][16]:

- **Ramazzini (1700)**: *De Morbis Artificum Diatriba* described health
  hazards in 50+ occupations; considered the father of occupational medicine
  [6].
- **Pott (1775)**: chimney sweeps' carcinoma, first recognized occupational
  cancer [6].
- **Factory Acts** (1802-1844): first regulation of working conditions in
  Britain; machinery guarding, hours limits [6].
- **Mining**: deeper mines from the 15th century (gold/silver demand) increased
  dust and gas exposure; silicosis and "miners' consumption" common [6].
- **Lead**: occupational exposure in smelting and plumbing; Roman lead pipes
  added environmental exposure [16].
- **Women and children**: employed in mills and mines; Factory Acts partly
  targeted child labour [6].

### 8. Urban vs. rural differences

| Factor | Urban | Rural |
|--------|-------|-------|
| Water | Aqueducts, wells, fountains; often contaminated downstream | Wells, springs, rivers; usually cleaner but variable |
| Waste | Sewers, cesspits, street dumping; night soil collection | Privies, fields, composting; more space |
| Housing | Dense, multi-storey, poor ventilation | Scattered, larger plots, more animals |
| Fuel/smoke | Coal (industrial), wood; smog | Wood, dung, crop residues; smoke in single room |
| Crowding | High | Lower, but household density can be high |
| Occupation | Trade, craft, service, factory | Farming, herding, foraging |
| Disease | Fecal-oral, respiratory, TB, typhus | Malaria, zoonoses, parasitic worms, trauma |
| Mortality | Urban penalty (higher) | Lower baseline but famine/drought risk |

### 9. Water treatment, germ theory, and belief

- **Miasma theory**: pre-germ-theory belief that disease spread by "bad air";
  motivated sanitation reforms (removing smell) before the correct mechanism
  was known [15].
- **John Snow (1854)**: Broad Street pump cholera outbreak; removed pump
  handle; helped shift thinking from miasma to waterborne transmission [8][9].
- **Sand filtration and chlorination**: late 19th-early 20th century water
  treatment; first large-scale chlorination (Jersey City, 1908) [1].
- **Germ theory**: late 19th century; explained why sanitation worked and
  guided later interventions [15].
- **Simulation implication**: sanitation investment can be driven by miasma-like
  beliefs (smell, "bad air") long before germ theory; the belief itself
  changes infrastructure [15].

## Slice through the ages

### Prehistory (before writing, to ~3000 BCE)

- Small bands; low density; open air; waste dispersed [1].
- Caves and shelters: smoke-filled; hearth at centre; no chimney [5].
- Wells from ~8500 BCE (Cyprus), 6500 BCE (Jezreel Valley) [1].
- Early urban works at the very end of the period: clay sewer pipes at
  Nippur and Eshnunna (Mesopotamia, c. 4000 BCE) and brick latrines at Uruk
  (c. 3200 BCE) [1].
- **China**: deep wells (6000-7000 years ago) [1].
- Skara Brae (Scotland, 3180-2500 BCE): stone channels possibly early latrines
  [1].
- Night soil reuse not yet documented; waste used as fertilizer later [7].
- Neolithic water wells dug by hand; settlement size limited by water [1].
- Early settled Mesoamerican water management appears later [1].

### Ancient (c. 3000 BCE - 500 CE)

- **Indus Valley**: most advanced urban sanitation (covered sewers, baths,
  soak pits) c. 2350 BCE [1].
- **Egypt**: copper drainage pipes (c. 2400 BCE) [1].
- **China**: plumbing from Qin/Han (deep wells of 6000-7000 years ago are in the Prehistory section) [1].
- **Minoan Crete**: clay pipes, possible flush toilet (16th c. BCE) [1].
- **Greece**: indoor plumbing, pressurized showers [1].
- **Rome**: aqueducts, sewers, public latrines, thermae; disease still rampant
  [3].
- **Mesoamerica**: temazcal steam baths; chinampas fertilized with waste;
  Maya aqueducts and limestone water filters at Palenque [4][7][1].
- **Persia**: qanats for water; ab anbars for storage [1].
- **Nazca (Peru)**: puquios underground watercourses [1].
- **Maya**: pressurized water plumbing (third earliest) [1].

### Medieval (c. 500-1450 CE)

- **Islamic world**: water supply and sewers in Baghdad, Cordoba, Fez, Fustat;
  hammams; ritual purity requirements; 65,000 baths in Baghdad (claim) [1].
- **Medieval Europe**: unsanitary, overcrowded cities; cesspits, open gutters;
  first closed sewer in Paris (1370, 300 m); River Fleet (London); public
  baths in larger towns; declined after Black Death [1][4].
- **Sub-Saharan Africa**: plumbing in elite stone houses (Kilwa); Ashanti
  two-storey flush toilets [1].
- **Nepal**: dhunge dhara stone fountains from ~550 CE [1].
- **Japan**: night soil reuse; Edo compost merchants [7].
- **Mesoamerica**: temazcal; market pharmacies [4].
- **Byzantine**: public bathhouses in Constantinople, Antioch [1].
- **Christianity**: church-built baths; bathing as bodily need [1].

### Early modern (c. 1450-1800)

- European cities: River Fleet (London); pail closets [1].
- Night soil: gong farmers (Tudor England) [7].
- Bathing: declined in Europe after syphilis; false beliefs about pores [4].
- Industrial Revolution begins: factory conditions regulated from 1802 [6].
- Chimney sweeps' cancer recognized (1775) [6].
- Sewage farms: Bunzlau (1531), Edinburgh (1650) [1].
- Saltpeter from outhouses for gunpowder [1].
- John Harington's flush toilet (16th c.) [1].

### Modern (c. 1800-present)

- **Sewer networks**: London, Paris, Hamburg, US cities (19th c.) [1].
- **Water treatment**: sand filters, chlorination (late 19th-early 20th c.) [1].
- **Public baths/wash-houses**: Liverpool 1829, London 1847 [4].
- **Soap**: mass production from mid-19th c.; daily bathing from 20th c. [4].
- **Sewage farms / night soil systems**: Rochdale system (19th c.) [7];
  Paris sewage farm (1868) [1].
- **Indoor smoke**: 3.2 million premature deaths/year (WHO 2019; older WHO
  figure 3.8 million); 3 billion affected [5][14].
- **Occupational health**: Factory Acts, mining regulation, OSHA (1970) [6].
- **Sanitation ladder**: JMP estimates; 4.5 billion without safely managed
  sanitation (2017) [2].
- **Broad Street pump**: Snow (1854) [8][9].

## Regional gamut

| Region | Water | Waste | Bathing | Housing/fuel | Occupational |
|--------|-------|-------|---------|--------------|--------------|
| **Africa (sub-Saharan)** | Wells, rivers, springs; Kilwa plumbing (elite) | Pit latrines, open defecation; night soil reuse | River bathing; ritual washing | Thatch/mud; wood/dung smoke | Mining (gold, copper), farming |
| **Africa (North)** | Nile, qanats, cisterns | Sewers in Islamic cities; Nile contamination | Hammams; ritual purity | Stone/brick; wood/charcoal | Tanning, trade |
| **Americas (pre-contact)** | Aqueducts (Aztec, Inca, Maya), springs, puquios | Chinampas (waste fertilizer); latrines | Temazcal; sweat lodge; river bathing | Adobe/stone; wood smoke | Farming, mining (post-contact) |
| **Americas (post-contact)** | Wells, aqueducts (colonial) | Cesspits, street dumping | Temazcal persists; public baths (colonial) | Wood/coal; tenements | Mining, textile mills, factories |
| **Asia (South)** | Wells, tanks, stepwells, rivers | Night soil; soak pits; open drains | 3 baths/day (India); river bathing | Mud/brick; wood/dung smoke | Textiles, mining, farming |
| **Asia (East)** | Wells, rivers, plumbing (China) | Night soil reuse; sewers (some cities) | Sentō, onsen (Japan); bath days (China) | Wood/coal; paper walls | Mining, silk, pottery |
| **Asia (Southeast)** | Wells, rivers, rainwater | Night soil; open drains | River bathing; hammams (Islamic) | Bamboo/wood; wood smoke | Farming, mining, fishing |
| **Europe (Medieval)** | Wells, rivers, cisterns | Cesspits, gutters, street dumping | Public baths (declined) | Timber/stone; wood/peat smoke | Mining, tanning, weaving |
| **Europe (Early modern)** | Wells, fountains, aqueducts (some) | First closed sewers; pail closets | Private bathing (elite) | Brick/stone; coal smoke (industrial) | Factory, mining, chimney sweep |
| **Middle East** | Qanats, cisterns, rivers | Sewers (Islamic cities); Nile contamination | Hammams; ritual purity | Stone/brick; wood/charcoal | Trade, tanning, mining |
| **Oceania** | Wells, springs, rainwater | Pit latrines, open defecation | River/sea bathing | Thatch/wood; wood smoke | Farming, fishing, mining (post-contact) |
| **Oceania (Aboriginal/Maori)** | Springs, rivers, rainwater | Open defecation; composting | River/sea bathing | Thatch/wood; wood smoke | Foraging, fishing |

## What matters for a simulation

### Mechanisms worth modeling

1. **Water source as a settlement attribute**: type (well/spring/river/qanat/
   aqueduct/cistern), quality (flowing vs. stored), distance, and per-capita
   availability. Settles where large settlements can exist [1][3].
2. **Fecal-oral transmission substrate**: waste disposal method (open/cesspit/
   sewer/night soil), distance from water and food, and reuse practices.
   Determines cholera, typhoid, dysentery, and helminth load [1][2][7][8][9][10].
3. **Bathing and personal cleanliness**: frequency, water availability, soap
   (luxury vs. common), communal vs. private. Modifies skin and respiratory
   disease and social cohesion [4].
4. **Indoor air quality**: fuel type, stove type, ventilation, cooking
   location. Determines respiratory disease load, especially for women and
   children [5][14].
5. **Housing and crowding**: persons per room, density, materials, damp.
   Amplifies respiratory disease, TB, and typhus [2][6][11][12][13][17].
6. **Occupational hazards**: dust, fumes, heat, accidents by sector. Modifies
   adult male mortality and disability [6][16].
7. **Urban vs. rural**: infrastructure, density, waste accumulation, disease
   profile [1][2].
8. **Night soil reuse**: as fertilizer raises crop yields but transmits
   parasites; creates a trade-off between agriculture and health [7].
9. **Infrastructure as capital**: aqueducts, sewers, and baths require
   construction and maintenance; their loss degrades health (Roman example)
   [3].
10. **Belief-driven investment**: miasma (bad air) beliefs can drive sanitation
    spending before germ theory; affects timing of infrastructure [15].
11. **Lead exposure**: plumbing materials and occupational exposure modify
    health; Roman lead risk mitigated by running water [3][16].
12. **Water treatment tier**: none/sand filter/chlorination; late 19th c.
    innovation [1].

### What to simplify

- Use **a water-quality tier** (good/adequate/poor) per settlement rather than
  chemical analysis.
- Use **a waste-disposal tier** (open/cesspit/sewer/night soil) rather than
  engineering detail.
- Use **a bathing index** (frequency + water + soap) rather than individual
  hygiene.
- Use **a smoke exposure index** (fuel + stove + ventilation) rather than
  air chemistry.
- Use **a crowding index** (persons per room) rather than floor plans.
- Use **occupational hazard by sector** (mining, textile, farming, etc.) rather
  than per-job analysis.
- Use **night soil reuse** as a binary capability with a parasite-risk trade-off.
- Use **a fecal-oral disease tier** driven by water/waste tier rather than
  pathogen-specific modeling.
- Use **a belief tier** (none/miasma/germ-theory) to gate sanitation
  investment.

### What to ignore

- Exact pipe materials, sewer gradients, or bathhouse architecture.
- Individual hygiene behaviors beyond the indices above.
- Modern air quality standards or occupational safety regulation.
- Detailed epidemiology of every helminth or respiratory pathogen.
- Precise historical coverage rates; use tiers and priors.
- Colonial commentary on non-European sanitation as fact; treat as biased
  [1].

### Concrete numbers / priors

- Roman water supply: 11 aqueducts; best water reserved for drinking; total
  per capita estimated 200-1,000 L/day including baths/fountains/sewers;
  drinking water a small fraction [3].
- Modern basic water need: 20-50 L/person/day (estimate) [1].
- Indus Valley sewers: c. 2350 BCE, covered brick drains [1].
- Roman public latrines: from 2nd century BCE; shared sponges spread bacteria
  [3].
- Baghdad: 65,000 baths (claim, possibly exaggerated) [1].
- Indoor air pollution: 3.2 million premature deaths (2019, WHO); older WHO
  estimate 3.8 million deaths/year; 3 billion people affected; fuels
  wood/charcoal/dung/crop residues [5][14].
- Typhus: CFR 5-40% (up to 60-70% in epidemics); 25-30 million cases in
  Russia 1918-1922 [11].
- TB peak mortality: 800-1,000 per 100,000 per year in 18th-19th century
  cities; 35-40% mortality in peaks [12][17].
- Urban penalty: London life expectancy 25-30 years vs. national 35-40 in
  17th-18th centuries [2][17].
- Chimney sweeps' cancer: first occupational cancer, recognized 1775 [6].
- Factory Acts: 1802 (first regulation of working conditions in Britain) [6].
- Night soil: used as fertilizer in China, Japan, Mesoamerica, and Europe [7].
- Cholera: 1.3-4.0 million cases and 21,000-143,000 deaths per year today;
  CFR >50% untreated, <1% treated [9].
- Dysentery: major child killer; fecal-oral [10].
- Crowding: 4-8+ persons per room in poor urban housing; urban density
  100-300+ per hectare [13].
- Lead: Roman pipes risk mitigated by running water and scale [3][16].
- Miasma theory motivated sanitation before germ theory [15].

### Evidence caveat

Many figures are estimates or chronicler claims (Baghdad's 65,000 baths;
Roman water per capita; crowding densities). Disease mortality depends on
nutrition, immunity, and pathogen virulence, not just sanitation [2][17].
Sanitation infrastructure often moved waste rather than treating it, so
health gains were smaller than the engineering suggests [1][3]. Treat all as
priors and ranges. Colonial accounts of non-European sanitation are biased
and should not be taken at face value [1].

## Suggested finer sub-categories

This note spans water supply, waste disposal, bathing, housing, smoke,
crowding, occupation, urban/rural differences, fecal-oral disease, and belief
across eras and cultures. If split, natural seams are:

- **water-supply-and-quality** (sources, aqueducts, wells, qanats, storage,
  treatment).
- **sewage-and-waste** (latrines, sewers, cesspits, night soil, reuse,
  disposal).
- **fecal-oral-disease** (cholera, typhoid, dysentery, helminths, sanitation
  as intervention).
- **bathing-and-hygiene** (public baths, hammams, sentō, temazcal, soap,
  frequency).
- **housing-and-fuel** (materials, ventilation, hearth, fuel, indoor smoke).
- **crowding-and-urban-density** (persons per room, urban penalty,
  transmission amplification).
- **occupational-hazards** (mining, metallurgy, textiles, agriculture,
  construction).
- **urban-vs-rural-living-conditions** (infrastructure, density, disease
  profiles).
- **belief-and-sanitation-investment** (miasma, germ theory, infrastructure
  timing).

Each could carry its own source list and numbers.