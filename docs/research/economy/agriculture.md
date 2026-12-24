# Agriculture

> Research note, not a specification. Agriculture as the foundation of subsistence:
> how plants and animals were domesticated, how a hectare yields food, how calendars,
> soil and water bound it, how risk and storage interact, and how farming was organised.
> Figures tagged `(estimate)` or `(contested)` are not direct measurements; conversions
> are the author's arithmetic. Sources are keyed `[1]`-`[44]` in the companion
> [`agriculture-sources.md`](agriculture-sources.md).
>
> Related notes in this category: [`pastoralism-and-wild-food.md`](pastoralism-and-wild-food.md)
> (herding, mixed farming, wild foods), [`surplus-and-storage.md`](surplus-and-storage.md)
> (granaries, carryover, extraction, famine relief), [`trade-and-money.md`](trade-and-money.md)
> (markets, prices, exchange).

Units: tonnes (t) = 1000 kg; hectare (ha) = 10,000 m²; kcal = kilocalorie; MJ = megajoule
(1 MJ ≈ 239 kcal); My = million years; person-day = one person working one day
(~6-8 hours unless noted). Yield ratio = harvest : seed by weight or volume
(e.g. 1:4 means one unit of seed returns four units of harvest). Tags `[1]` etc. refer to
the annotated source list.

## 0. Summary

1. **Agriculture was invented independently at least six times** (Fertile Crescent,
   China, New Guinea, Mesoamerica, the Andes/Amazon, eastern North America), with
   possible additional centres in Africa and India [2][41]. Domestication is a millennia-long
   process of pre-domestication cultivation followed by genetic change, not a single event.
2. **A hectare of pre-industrial cereal typically yielded 0.5-2 t/ha** (wheat/barley in
   the Mediterranean and Europe), with rice paddies at 1-2.5 t/ha and root crops at
   5-15 t/ha fresh weight [4][6][7][18][21]. Irrigation raises yield 2-2.5x per hectare
   and can triple crop value [13].
3. **Yield ratios were low: 1:3 to 1:6 for medieval cereals** (documentary ratios run
   to 1:10), so a third to a sixth of the harvest went back as seed; a 25% harvest shortfall sustained two years often
   triggered famine [8][10][12][32].
4. **One hectare of good arable fed roughly 1 person** in pre-industrial Europe; a
   hectare of irrigated rice could feed 2-4; a hectare of irrigated taro (wet weight)
   could feed far more but with lower storage [12][17][18][25][40].
5. **Labour is seasonal and spiky**: transplanting and harvest demand all hands;
   between peaks, demand is low. A hectare of wet rice needs ~100-350 person-days/year
   (typically 200-350; NE Thailand manual 100-150 excluding animal land prep);
   a hectare of swidden rice needs ~100-200; root crops range ~200-900 [16][19][20][25][26].
6. **Risk is the defining feature**: yield variance is high, storage carryover is small
   (at most ~5% of consumption, rarely more than 5-10%), and serious multi-year shortfalls
   recurred every few decades [9][10].
7. **Soil and water, not tools, are the binding constraints.** Irrigation, terracing,
   manure and fallow are the levers; the ard vs. mouldboard plough matters mainly for
   which soils can be worked [30][31][32].
8. **Organization follows surplus**: household subsistence where yields are low and
   land abundant; estates, temples and states where irrigation and surplus concentrate
   labour and tax [34][44].
9. **Intensification is Boserupian**: population pressure shortens fallow, raises
   labour per hectare, and shifts crops; it raises output per hectare at the cost of
   labour and risk [16][39].
10. **Livestock are not optional in most systems**: traction, manure, risk buffering
    and (sometimes) food, at the cost of land and labour [32][33][26].

## 1. What agriculture is

Agriculture is the deliberate, repeated cultivation of plants and husbandry of animals
to produce food, fibre and other products, with enough continuity that the landscape is
modified (fields, ditches, terraces, paddies). It differs from foraging in three
mechanisms that matter for simulation:

- **Sedentism and storage**: the harvest is gathered into a granary, decoupling
  consumption from the growing season.
- **Selection and domestication**: humans choose which plants reproduce, changing
  the plant's biology over generations.
- **Landesque capital**: labour invested in fields, terraces, irrigation and
  manure that persists and raises yield for decades [25][44].

A useful distinction: *cultivation* (human behaviour: clearing, planting, tending) and
*domestication* (genetic change in the plant) are not the same thing, and the gap
between them can last millennia [2][41].

Two further distinctions matter for simulation:

- **Annual vs. perennial crops.** Annuals (cereals, pulses, most roots) are sown and
  harvested within a year and dominate grain-based systems. Perennials (olive, vine,
  date palm, breadfruit, coconut, fruit trees) take years to establish, then yield for
  decades with low annual labour and high storage/processing needs; they suit
  Mediterranean, oasis and tropical systems [1][44].
- **Mixed farming.** Most pre-industrial systems combined crops and livestock:
  animals provided traction, manure, milk, meat, wool and a store of wealth, while
  consuming crop by-products (straw, stubble) and sometimes competing for grain land
  (oats for horses). Purely arable or purely pastoral systems were the exception
  [32][33]. See [`pastoralism-and-wild-food.md`](pastoralism-and-wild-food.md) §2.7 for
  the herder-farmer trade interface.

## 2. Domestication: how crops and animals became domestic

### 2.1 Centres and dates

At least six independent centres, with possible additional ones [2][41]:

| Centre | Approx. start (BP, before 1950) | Key crops | Key animals |
|---|---|---|---|
| Fertile Crescent (SW Asia) | ~11,000 | wheat, barley, pea, lentil, chickpea, olive, grape | sheep, goat, pig, cattle |
| China (Yangtze/Yellow Rivers) | ~9,000 | rice, foxtail/broomcorn millet, soybean | pig, (chicken) |
| New Guinea highlands | 10,000-6,500 | taro, yam, banana, sugarcane | (pig arrives ~3,000 BP) |
| Mesoamerica | ~8,000 | maize, bean, squash, chili, amaranth | turkey |
| Andes/Amazon | ~8,000 | potato, quinoa, cassava, peanut, sweet potato | llama, alpaca, guinea pig |
| Eastern North America | ~4,000 | sunflower, goosefoot, squash | — |
| Sub-Saharan Africa (possible) | ~5,000 | sorghum, pearl/finger millet, teff, yam, cowpea | cattle |
| India (possible) | ~5,000 | rice, millets | cattle |

Dates are approximate and contested; "possible" centres may reflect diffusion of an
existing agricultural package rather than independent invention [2][41].

### 2.2 The mechanism of domestication

Domestication is selection under cultivation. In the Fertile Crescent, people
cultivated wild cereals for a millennium or more before morphological change
(shattering loss, larger grains, synchronous ripening) appears in the record [2][41].
The process runs in stages:

1. **Pre-domestication cultivation**: tending wild stands, sowing, weeding, harvesting
   with sickles. Yields already exceed wild gathering [4][5].
2. **Selection**: humans save seed from plants that are easier to harvest (non-shattering),
   larger-grained, and that germinate promptly. Over centuries this fixes traits.
3. **Full domestication**: the plant cannot reproduce without human help (non-shattering
   cereals, seedless bananas, vegetatively propagated tubers).

For cereals, domestication raised yield per hectare by ~50% through larger seed and
plant size and less chaff, with no change in growth rate [3]. For rice, morphological
domestication (closed panicle, larger grain, non-shattering, even ripening, erect
growth) is estimated to raise yield from ~230 kg/ha to ~850 kg/ha, a ~3.7x
improvement [17][18].

### 2.3 Spread and diffusion

Crops spread by seed and by people. Wheat and barley reached Europe from the
Fertile Crescent by ~6,000-5,000 BCE; rice reached Japan from China by ~1,000 BCE;
maize reached the US Southwest by ~2,000 BCE and the eastern US by ~1,000 CE;
the potato reached Europe after 1550. Spread was limited by climate (photoperiod,
temperature, rainfall) and by the crop's requirements (e.g. taro needs warm lowlands;
sweet potato tolerates cooler, drier conditions) [1][25][44].

A key mechanism: **crops move faster than farmers** once they are adopted by
neighbouring groups, but only where climate permits. A crop's "fundamental niche"
sets the hard boundary; its realised range sets where it was actually grown. Seed
exchange networks and local adaptation (landraces) matter as much as the original
centre: a crop becomes a different crop in each region [1][2].

### 2.4 What domestication did NOT do

Domestication did not automatically raise labour productivity. In many cases
labour per hectare rose (transplanting rice, staking yams, irrigation maintenance).
The gain was in yield per hectare and in predictability, which raised carrying
capacity [16][18][26].

### 2.5 Animal domestication

Animals were domesticated for meat, milk, fibre, traction, manure and (later) transport.
The Fertile Crescent package (sheep, goat, pig, cattle) spread with cereals; the
Americas had fewer large domesticates (llama, alpaca, guinea pig, turkey); New Guinea
had none until the pig arrived ~3,000 BP [2][41]. Animal keeping raises total
productivity where fodder is available (crop by-products, pasture) but competes
with crops for land and labour; in land-scarce systems, animals are few and valued
for traction/manure more than meat [32][33].

## 3. The farming year: calendar, labour, seasons

### 3.1 Calendars

Farming is a sequence of operations timed to climate. Examples:

- **Premodern Japan (8th-12th c.)**: sowing rice seedbeds in the 2nd-3rd month
  (March-April), transplanting in the 5th month (May-June), harvest in the 8th-9th
  month (September-October); wheat sown as the rice is harvested [18][40].
- **Northeast Thailand (modern traditional)**: nursery bed prepared early June,
  transplanting late July, top-dressing September, harvest from mid-November [19].
- **Medieval Europe**: autumn-sown wheat/rye (September-October), spring-sown
  barley/oats (March-April), haymaking (June-July), harvest (July-August) [12][32].
- **West African savanna**: yams planted in January-February before the rains,
  harvested October-February; millet/sorghum sown with the rains (May-June),
  harvested September-October [28][26].
- **Nile valley (ancient)**: flood recession sowing after the inundation (October),
  harvest in spring; a single annual crop keyed to the flood [4][34] (estimate).
- **Hawaiian taro**: irrigated pondfields permitted year-round production with
  staggered planting/harvest; rain-fed sweet potato was more seasonal [25][44].

### 3.2 Labour profile

Labour demand is intermittent and spiky. For transplanted rice in Java (1870s),
total labour was ~334 person-days/ha/year, of which transplanting 70 days and
harvesting 75 days dominated; weeding 10 days; land preparation 48 days [20].
For upland (swidden) rice in Southeast Asia, total labour is ~100-200 person-days/ha,
of which clearing and burning ~20-100, planting ~10-30, weeding ~30-100, harvest
~10-40 [16].

Labour peaks create a bottleneck: at transplanting and harvest, every available hand
(family, kin, hired, exchange labour) is needed [18][20]. Between peaks, much labour
is idle or diverted to other tasks (herding, crafts, off-farm work, trade).

The **hungry gap** (estimate): in grain-based systems, stores are lowest in the
months just before harvest; labour is often highest then (weeding, field prep for
the next crop), so the pre-harvest period combines food scarcity with peak work.
This is a predictable annual stress, not an anomaly [9][10].

### 3.3 Labour days per hectare (selected systems)

| System | Labour (person-days/ha/yr) | Yield (t/ha) | Source |
|---|---|---|---|
| Wet (transplanted) rice, Java 1870s | ~334 | not stated | [20] |
| Wet rice, NE Thailand (manual) | ~100-150 (excl. land prep by animals) | 2.5 | [19] |
| Swidden (upland) rice, SE Asia | ~100-200 | 0.2-1.6 | [16][18] |
| Yam, Nigeria (upland) | ~235 | 9-19 (fresh) | [26] |
| Yam, Nigeria (lowland) | ~400 | 9-19 (fresh) | [26] |
| Sweet potato rain-fed, Hawaii (pre-contact) | ~875 | 5-10 (wet wt) | [25] |
| Taro irrigated, Hawaii (pre-contact) | ~438 | 25 (wet wt) | [25] |
| Maize monocrop, Guatemala (modern smallholder) | not stated | ~2.0 | [21] |
| Milpa polyculture, Guatemala | not stated | maize 1.8 + beans/squash | [21] |
| Taro/yam swidden, New Guinea | high energy return; no domestic animals | (estimate) | [2][38] |

Labour-day figures are ethnographic and variable; treat as orders of magnitude [16].

### 3.4 Land per person (carrying capacity)

Carrying capacity is set by yield and diet. Pre-industrial figures [11][12][17][18][25][40]:

- **England 1300**: ~12 million arable acres for ~5 million people → ~0.94 ha/cap
  of arable; calorie production ~1,791 kcal/person/day (low) [11].
- **England 1500 (post-Black Death)**: calorie production ~3,397 kcal/person/day [11].
- **Ancient Attica**: ~0.28-0.43 ha/cap cultivated [11].
- **Cato's Roman farm**: ~1.6 ha/cap (estimate of Roman small-farm scale) [11].
- **Sweden ~1000 CE**: ~1.0 ha/cap [11].
- **Denmark ~1000-1688**: ~3-5 ha/cap (high; probably overstates cultivated share) [11].
- **Germany 1200 CE peak**: ~1.75 ha/cap; fell to ~0.2 ha/cap by 1950 [11].
- **Austrian villages 1830**: 0.35-1.22 persons fed per ha of agricultural land [12].
- **Wet rice at 1.5 t/ha**: a settlement of up to ~14,000 people (the scale of Liangzhu,
  a 280 ha city), at ~8 ha of wet rice per 50 people (estimate) [17].
- **Irrigated taro (Hawaii)**: ~10x output per worker vs rain-fed sweet potato [25].

Rule of thumb: a hectare of temperate cereal at 1 t/ha feeds ~1 person for a year
(1 t grain ≈ 3,300,000 kcal; a person needs ~2,000-2,500 kcal/day ≈ 0.75-0.9 t/yr).
Irrigated rice at 2 t/ha feeds 2-3; root crops at 10 t/ha feed more but with lower
storage and (often) lower protein.

### 3.5 Caloric density of crops (approximate, for simulation)

Values are approximate metabolisable energy; processing (milling, cooking, fermentation)
changes them. Tagged (estimate) unless noted [1][17][25]:

| Crop (as eaten, dry-ish) | kcal/kg (approx.) | Storage life | Notes |
|---|---|---|---|
| Wheat / barley / rye | ~3,200-3,400 | years if dry | staple grain; seed reservation needed |
| Rice (milled) | ~3,600 | years if dry | higher kcal/kg than wheat |
| Maize | ~3,600 | years if dry | versatile; nixtamalisation for niacin |
| Millet / sorghum | ~3,300-3,800 | years if dry | drought-tolerant; lower prestige in some regions |
| Potato | ~770 | weeks-months | high yield, poor storage, low protein |
| Cassava (fresh root) | ~1,600 | days-weeks (fresh); months (processed) | drought-tolerant; cyanogenic, needs processing; dried chips/flour ~3,400-3,600 kcal/kg |
| Yam (fresh) | ~1,100-1,200 | weeks-months | labour-intensive; staking |
| Sweet potato | ~860 | weeks | fast-maturing; famine reserve crop |
| Taro (cooked) | ~1,100 | weeks | irrigated high yield; poor storage |
| Pulses (beans, peas, lentils) | ~3,300-3,500 | years if dry | protein complement to cereals |
| Olive oil | ~8,800 | years | Mediterranean perennial; fat source |

## 4. Yields: what the land gives

### 4.1 Yield tables

| Crop / system | Yield (t/ha) | Region / period | Source |
|---|---|---|---|
| Wheat (rainfed) | 0.5-1.2 | Neolithic Near East (8th-3rd millennium BP) | [4][5] |
| Wheat (irrigated) | ~1.5-2.0 | Mesopotamia ~2400 BCE | [4] |
| Durum wheat | 1.18-1.61 | NE/SE Iberia, Neolithic-Medieval | [6] |
| Barley | 0.97-1.08 | NE/SE Iberia, Neolithic-Medieval | [6] |
| Wheat/barley (medieval) | 0.8-1.5 (ratio 1:4-1:6) | Catalonia/England | [8][32] |
| Wheat (medieval, experimental) | 2.4-3.6 t/ha (ratio 1:16-1:53) | L'Esquerda, Spain | [8] |
| Rye (Austria 1830) | 0.82-1.18 | four villages | [12] |
| Cereal (Austria 1830) | 0.73-1.09 | four villages | [12] |
| Potato (raised fields) | 8-16 typical; up to ~42 in frost years | Lake Titicaca, modern exp. | [24][42] |
| Potato (flat fields) | 1-6 | Andes regional | [24][42] |
| Maize (milpa) | 1.0-3.0 (maize alone) | Mesoamerica | [21][22] |
| Maize (traditional milpa, Yucatan) | 0.3-1.0 (maize) + beans/squash | Maya | [23] |
| Maize (conventional monocrop, Yucatan) | 3.0-6.0 | modern inputs | [23] |
| Rice (dry/swidden) | 0.2-1.6 | Borneo, India, Sumatra | [18][40] |
| Rice (wet/paddy) | 1.0-2.5 | Han China, 10th-c. Japan, 19th-c. SE Asia | [18][40] |
| Rice (early wet, Neolithic) | ~0.85-1.5 | Yangtze | [18] |
| Taro irrigated (Hawaii) | 25 (wet wt) ≈ 8.5 dry | pre-contact | [25] |
| Sweet potato (Hawaii rain-fed) | 5-10 (wet wt) ≈ 1.5-3 dry | pre-contact | [25] |
| Sorghum (West Africa) | 0.5-0.9 | 1971 national avg | [28] |
| Millet (West Africa) | 0.29-0.69 | 1971 national avg | [28] |
| Yam (Nigeria) | 9-19 (fresh) | modern smallholder | [26] |
| Cassava (Ghana) | 0.66 (actual) vs 45 (potential) | modern | [29] |
| Plantain (West/Central Africa) | 2.9-10.2 (fresh) | modern smallholder | [27] |
| Maize (potential, tropics, exp.) | 1-3.5 (estimate) | experimental | [22][28] |
| Enset (false banana, Ethiopia) | high (estimate) | highlands | (estimate) |
| Teff (Ethiopia) | ~0.5-1.0 (estimate) | highlands | (estimate) |

Yield figures mix grain, fresh tuber and wet weight; compare within like units.
Medieval "yield ratio" figures are disputed: experimental trials at L'Esquerda
produced ratios of 1:16 to 1:53, far above the 1:3 to 1:10 quoted in documents,
suggesting the documentary figures measure net yield after seed, tithes and losses,
not gross field yield [8].

### 4.2 Yield ratios and the seed burden

With a yield ratio of 1:3 (seed:harvest), one third of the harvest must be
reserved as next year's seed; with 1:4, one quarter. On a three-field rotation
(only one third of arable in cereals each year), a 1:3 ratio means only 2/9 of
the arable feeds people [32]. Small changes in ratio have large effects: raising
ratio from 1:3 to 1:4 increases food-producing area by 1/12 [32].

### 4.3 Irrigation

Irrigated land produces on average 2-2.5x the yield and 3x the crop value per
hectare of rainfed land, on about 1/6 of world cropland [13]. Mechanisms:
reliable water removes the main yield-limiting factor; permits multiple cropping
per year; allows transplanting and puddling (rice); enables fertiliser use.
Costs: infrastructure (canals, dams, terraces), labour for maintenance, salinization
(Mesopotamia: wheat disappeared by ~2100 BCE due to salt) [4], and disease
(schistosomiasis, malaria in paddies).

Irrigation systems by region (examples): canals and dams (Mesopotamia, Egypt);
tanks and anicuts (South India); qanats (Iran, Central Asia); terraced paddies
(Bali, Philippines, Ifugao); raised fields (Andes); pondfields (Hawaii); flood
recession (Nile, Mekong) [13][24][25][44].

### 4.4 Soil, manure, fallow

- **Fallow** restores soil nitrogen and water. Shifting cultivation (swidden) relies
  on ash from burned forest; fallow must be long enough (10-30 years in forest,
  3-5 years in savanna) or yields collapse [16][39].
- **Manure**: stalled oxen produce ~12 t/yr manure, but a pair of oxen ploughs
  5-10 ha/yr, so manure cannot intensively treat the whole area; intensive
  manuring (30-100 t/ha) needs more animals than traction alone provides [33].
- **Salinization**: irrigation in arid regions (Mesopotamia, Indus) raised salt
  levels and collapsed yields over centuries [4].
- **Terracing**: controls erosion and water; terraced land produces more than
  un-terraced slopes (erosion control factor ~11x, runoff reduction ~2.6x) [14].
  Terraces are landesque capital: high upfront labour, low maintenance, persistent
  for centuries [25][44].
- **Raised fields** (Lake Titicaca): potatoes on raised platforms yielded 8-16 t/ha
  typical vs 1-6 t/ha on flat fields, with much higher yields in frost years;
  some of the gain comes from the canals (fish, fertiliser) and frost mitigation
  may be smaller than claimed [24][42].
- **Soil type vs. tool**: light, dry soils suit the ard and shallow tillage; heavy,
  wet northern soils need the mouldboard; deep ploughing on light arid soils
  desiccates and lowers yield [30][31][32].
- **Legumes and nitrogen**: beans, peas, clover fix nitrogen; milpa intercrops
  maize+beans+squash (LER 1.1-2.9) [22]; legume rotation restores fertility in
  European systems [32].

### 4.5 Crop risk and variance

Yields vary. In medieval England, back-to-back shortfalls of >10% for a single
cereal occurred more often than random; >20% shortfalls for wheat/barley occurred
roughly every 3-4 decades; three-in-a-row failures of that magnitude roughly every
2-3 centuries [10]. A mere ~25% harvest reduction, sustained two years, often
triggered famine [10]. Variance is higher for rainfed than irrigated systems, and
higher for single-crop than diversified systems. Coefficients of variation are not
directly reported; treat ~0.25-0.4 for rainfed cereals and ~0.1-0.2 for irrigated
as working estimates (estimate).

### 4.6 Energy efficiency (output/input)

Swidden and smallholder systems can show high energy returns per human labour-hour
because fire and fallow do much of the work, but returns fall when fire energy is
counted or fallow shortens [36][38][39]:

- Upper Rio Negro conuco (cassava): ~13.9:1 output/input (human labour only) [36].
- Tsembaga swidden: 17.4:1 (human labour only); 0.11:1 including fire energy [38].
- Northern Laos: fallow 38→5 years raised weeding from 1.9 to 3.9 weedings/crop;
  return to labour 5 kg rice/day (swidden) vs 13 kg/day (paddy) [39].
- Loma (Guinea) anthrosol gardens: ~2x calories per labour-day vs swidden [37].

## 5. Tools and techniques

### 5.1 Tillage

- **Digging stick / hoe**: universal; used for tubers, small plots, new land
  clearance. Still dominant in much of Africa and Oceania.
- **Ard (scratch plough)**: Mesopotamian origin ~5th-6th millennium BCE; cuts a
  shallow V-furrow (~7-13 cm); needs cross-ploughing; works best on light soils;
  pulled by 1-2 cattle [30][31][32].
- **Mouldboard plough**: turns the soil; better on heavy, wet northern European
  soils; expensive (iron, training, ~8 oxen); spread gradually in Europe from
  Roman/early medieval times [31][32]. Not an unambiguous advance: on light arid
  soils, deep ploughing desiccates; labour is shifted, not reduced (weeding,
  harvest, animal care) [32].
- **Traction animals**: oxen, horses, donkeys, water buffalo. Oxen are slow but
  cheap to feed on straw; horses are faster but need oats. A pair of oxen ploughs
  5-10 ha/yr [33].

### 5.2 Water and land shaping

- **Irrigation**: canals, dams, qanats, tanks (South India), terraces (Bali,
  Philippines, Ifugao), raised fields (Andes), pondfields (Hawaii).
- **Terracing**: Asia, Andes, East Africa, Mediterranean. Typical step 2-3 m wide,
  50-80 m long [14][43].
- **Puddling and transplanting (rice)**: labour-intensive but permits selection of
  healthy seedlings and efficient manure use; allows multiple cropping [18].

### 5.3 Manure, rotation, fallow

- **Two-field rotation**: half the arable fallow each year (medieval Europe, early).
- **Three-field rotation**: one third fallow, one third autumn grain, one third
  spring grain; spread in Europe from ~8th-9th c. [32].
- **Legume rotation**: beans/peas fix nitrogen; milpa intercrops maize+beans+squash
  (LER 1.1-2.9, i.e. more productive than monocultures) [22].
- **Fallow length**: swidden needs 10-30 yr forest fallow; savanna swidden 3-5 yr;
  population pressure shortens fallow and raises labour (weeding) [16][39].

### 5.4 Mixed farming and livestock integration

- Animals convert crop by-products (straw, stubble, bran) and pasture into work,
  manure and food; a pair of oxen is both a capital asset and a fertiliser factory
  [33].
- Manure is the main way to sustain continuous cropping on small plots; without it,
  fallow must lengthen [33].
- Livestock are a store of wealth and a buffer against crop failure; in many
  systems, animals are killed/eaten only in crisis or ritual [26][32].
- Fodder demand (oats for horses, grazing land) competes with food crops; this is
  a real trade-off in land-scarce systems [32].

### 5.5 Storage, processing and the "hungry gap"

- **Grain** stores for years if dry; **root crops** (potato, yam, cassava) store
  poorly or need processing (drying, fermentation, pit storage).
- **Processing** raises value and storability: milling, malting, brewing, cheese
  making, smoking, drying, fermentation (cassava, enset, sorghum beer).
- **Seed** is stored separately and protected; in some systems seed storage is
  prioritised over food storage.
- The annual cycle has a **hungry gap** before harvest when stores are low and
  labour is high (estimate).

## 6. Risk, variation, storage

### 6.1 Storage

Storage techniques, loss rates, reserves and state granaries are covered in detail in
[`surplus-and-storage.md`](surplus-and-storage.md), §Master table and §Reserves and famine.
Summary of the numbers used here:

- **Carryover** (grain held from one harvest to the next) was small: on English
  demesnes, old grain mentioned in <2% of 170 years of accounts; famine evidence
  implies carryover at most ~5% of consumption, not 20-50% [9].
- **Granaries** stored sheaves (drying) and threshed grain; barns were built for
  peak harvest, not average, so capacity overstates carryover [9].
- **Storage losses**: ~10% post-harvest loss; storage beyond a year risks
  significant loss (estimate) [11].
- **Perishability**: root crops (potato, yam, cassava) store poorly or require
  processing (drying, fermentation); grain stores for years if dry.

### 6.2 Risk management strategies

- **Crop diversity**: milpa, intercropping, mixed farming. Different crops fail in
  different years (wheat vs barley vs oats; drought-tolerant millet vs maize).
  Anthrosol ("AfDE") gardens in Loma (Guinea) territory produced roughly twice
  the calories per labour-day of swidden [37].
- **Spatial diversification**: fields in different microclimates.
- **Temporal diversification**: multiple sowing dates, relay cropping.
- **Social insurance**: kin networks, reciprocal labour, common granaries (some
  states), poor relief (later).
- **Mobility**: shifting cultivation itself is a risk strategy (move when soil
  fails).

### 6.3 Famine thresholds

In pre-industrial Europe, a ~25% harvest reduction sustained two years often
triggered famine conditions; storage and transport could not cope with repeated
failure [10]. Recurrence of serious multi-crop failure was roughly every few
decades; the worst (three in a row) roughly every 2-3 centuries [10]. Famine
mortality varied sharply by region and event (see
[`surplus-and-storage.md`](surplus-and-storage.md) §Reserves and famine); do not
conflate it with plague mortality (the Black Death's 30-60% mortality was plague,
not famine).

### 6.4 Pests, disease and weather correlation

- **Pests and disease** (locusts, rusts, blights) can destroy a crop regardless
  of water/soil; they are a separate failure mode from drought.
- **Weather correlation** matters: nearby regions fail together, so spatial
  diversification has limits; trade and storage are the only buffers.
- **Disease (human)**: dense irrigated settlements (paddies) correlate with
  malaria, schistosomiasis, hookworm; these reduce labour supply [13].

## 7. Organization: peasant vs estate

### 7.1 Household and village

Most farming in most times and places was smallholder: family labour on 1-5 ha,
with kin and village cooperation at peaks (transplanting, harvest, irrigation
maintenance). Examples: Roman small farms (a few to ~30 ha per family, estimate),
Chinese peasant smallholdings, African smallholders, Maya milpa farmers
[11][21][26]. FAO's farming-systems typology identifies 44 systems across
developing regions, dominated by smallholders [15].

### 7.2 Estate and temple

Where irrigation and surplus concentrate, larger units appear:

- **Mesopotamia**: temple and palace estates with collective labour; barley
  yields ~76x seed in Early Dynastic Lagash (exceptional, irrigated); Third
  Dynasty of Ur ~20x; salinization decline [34].
- **Roman latifundia**: large estates (>100 ha, estimate); slave labour [11].
- **Medieval demesnes**: lord's farm worked by peasant labour obligations.
- **Aztec/Inca**: tribute in kind and labour (mit'a) [1][41].
- **Plantations**: colonial sugar, cotton (not covered here in depth).

### 7.3 Labour regimes

| Regime | Labour | Surplus extraction | Examples |
|---|---|---|---|
| Household subsistence | family | none (self-consumption) | most smallholders |
| Sharecropping | family + share to landlord | portion of crop | medieval Europe, many regions |
| Corvée / labour rent | peasant labour days | labour on lord's land | medieval, Inca mit'a |
| Slave plantation | enslaved labour | profit to owner | Roman, colonial |
| Wage labour | hired | wage | growing from 18th c. |
| Collective/state | corvée + officials | tax/tribute | Mesopotamia, China, Inca |

Labour is the binding constraint at peaks; land is the binding constraint at
the annual level; capital (oxen, tools, irrigation) determines which regime is
feasible [26][33].

### 7.4 Peasant strategies

Peasants diversify: multiple crops, livestock, crafts, off-farm work, migration.
Risk aversion dominates: they prefer lower mean yield with lower variance
(traditional varieties over "improved" ones in heterogeneous environments) [23].
Storage of seed is prioritised over storage of food in some systems.

### 7.5 Gender and household division (estimate)

In many pre-industrial systems, a gendered division held (estimate; varies widely):
men more often did land clearing, ploughing and herding of large stock; women more
often did weeding, transplanting, harvest, processing and small-stock care. The
division is an organising mechanism, not a universal law; in swidden and
horticultural systems women often hold primary responsibility for crops [26][37].

### 7.6 Land tenure and property

Tenure shapes investment: secure rights encourage terracing, irrigation and tree
crops; insecure or communal rights favour annuals and mobility. Systems range from
household plots to communal village fields, temple/palace estates, and state land
[11][44]. Landesque capital (terraces, irrigation) usually implies some durable
rights to the improved land [25][44].

## 8. Slice through the ages

### Prehistory (before ~3000 BCE)
- Independent domestication in 6+ centres [2][41].
- Shifting cultivation and small-scale gardening; low population density.
- Yields low but land abundant; labour the limiting factor in some systems
  (clearing forest), land in others.
- Intensification begins where population rises (Boserup) [16][39].

### Ancient (3000 BCE - 500 CE)
- Irrigation states (Mesopotamia, Egypt, Indus, China): yields rise to
  1-2 t/ha cereals; salinization begins [4][34].
- Mediterranean dry farming: wheat/barley on 2-year fallow; ard plough; yields
  ~0.5-1 t/ha [4][6].
- Cucuteni-Trypillia (5400-2700 BCE): cereal yields estimated ~0.5-1 t/ha [35].
- Andean terraces and raised fields; Mesoamerican milpa [22][24][42].
- Roman latifundia alongside small farms [11].
- Rice intensification in China and Southeast Asia; wet rice spreads [18].

### Medieval (500-1500 CE)
- Three-field rotation spreads in Europe (8th-9th c.); mouldboard plough
  on heavy soils [31][32].
- Yields ~0.8-1.5 t/ha; ratios 1:3-1:6 (contested) [8][10].
- Famine-triggering shortfalls recurred every few decades; the worst (three in a
  row) every 2-3 centuries [10].
- Islamic, Chinese, Indian, African and American systems continue and develop
  independently; rice intensifies in Japan [18][40].

### Early modern (1500-1800)
- New World crops (potato, maize, cassava) enter Old World diets; potato
  especially raises carrying capacity in Europe [1][11].
- Agricultural revolution in parts of Europe: yields rise toward 2 t/ha by
  1800 in advanced regions [11][32].
- Colonial plantations (sugar, etc.) - not covered here.

### Modern (1800-present)
- Mechanisation, synthetic fertiliser, plant breeding: yields 3-10x pre-industrial.
- Green Revolution (1960s): high-yielding rice/wheat varieties, irrigation,
  fertiliser; transforms Asia [13].
- This note focuses on pre-industrial mechanisms; modern figures are context only.

## 9. Regional farming systems (wide gamut)

### 9.1 Africa
- **Sahel/savanna**: sorghum and pearl millet (rainfed, low yields 0.3-0.9 t/ha),
  often intercropped with cowpea; long-season photoperiodic varieties; labour
  peaks at sowing/weeding/harvest [28].
- **West African forest/savanna**: yam (labour-intensive, staking, mounding;
  9-19 t/ha fresh; 235-400 person-days/ha), cassava, plantain, cocoyam [26][27][29].
- **Ethiopian highlands**: teff, enset (false banana), coffee; terracing.
- **East/Southern Africa**: maize (introduced), sorghum, millet, root crops;
  shifting cultivation in forest zones.
- **Anthrosol gardens**: Loma (Guinea) raised fertility and ~2x calories/labour-day
  vs swidden [37].

### 9.2 The Americas
- **Mesoamerica**: milpa (maize+beans+squash, LER 1.1-2.9); maize yields
  1-3 t/ha; polyculture more productive than monoculture in total energy [21][22].
- **Andes**: potato, quinoa, oca on terraces and raised fields; frost mitigation;
  vertical zonation (tierra caliente/templada/fría) [24][42].
- **Amazon/lowland tropics**: cassava, shifting cultivation (conuco); low yields
  per hectare but high energy efficiency per labour-hour [36].
- **Eastern North America**: maize-beans-squash (Three Sisters), adopted late.
- **Hawaii**: see §9.5 (Oceania) for irrigated taro vs rain-fed sweet potato.

### 9.3 Asia
- **China**: rice (wet) in south, millet/wheat in north; transplanting, paddy
  irrigation; yields 1-2.5 t/ha historically [18][40].
- **India**: rice, wheat, millets, pulses; tank irrigation in south; shifting in
  hills.
- **Southeast Asia**: wet and dry rice; swidden in hills; labour-intensive
  transplanting [16][19].
- **Japan**: wet rice, transplanting, calendar-driven; yields ~1.3 t/ha in 10th c. [18][40].
- **Bali/Philippines (Ifugao)**: terraced paddies; high labour, high yield, long
  persistence [13][43].

### 9.4 Europe
- **Mediterranean**: dry farming, wheat/barley, 2-year fallow, ard plough,
  olives/vines; yields 0.5-1.5 t/ha [4][6].
- **Northwest Europe**: three-field, mouldboard plough, heavier soils; yields
  rising toward 2 t/ha by 1800 [11][32].
- **Cucuteni-Trypillia**: cereal yields ~0.5-1 t/ha [35].

### 9.5 Oceania
- **Hawaii**: irrigated taro pondfields (25 t/ha wet, high labour efficiency)
  vs rain-fed sweet potato (5-10 t/ha wet, high labour demand); irrigated systems
  supported ~10x the output per worker [25].
- **Polynesia (general)**: taro, yam, breadfruit, coconut, banana; shifting
  cultivation on younger islands; irrigation where water allowed [25][44].
- **New Guinea**: taro/yam/banana swidden; no domestic animals until ~3,000 BP;
  high energy returns per labour [2][38].
- **Australia**: Aboriginal foraging/hunting with fire-stick farming; not
  agriculture in the strict sense [2].

### 9.6 Middle East / Central Asia
- **Fertile Crescent**: wheat/barley, sheep/goat; dry farming and early irrigation;
  ard plough; domestication centre [2][4].
- **Mesopotamia**: irrigation states, barley, salinization [4][34].
- **Iran/Central Asia**: qanats, oasis agriculture, wheat/barley, pastoralism;
  wheat and sheep/goat package [1][4].

## 10. What matters for a simulation

### 10.1 Mechanisms worth modelling

1. **Yield as a function of water, soil, temperature, and labour/capital.**
   Start from a base yield per crop per climate; multiply by water availability
   (irrigation multiplier 2-2.5x), soil fertility (manure, fallow), and subtract
   for salinization/erosion. Use the tables in §4.1 as priors.
2. **Seasonal labour calendar with peaks.** Model planting/transplanting and
   harvest as periods requiring N person-days/ha; between peaks, labour is
   available for other tasks. Labour is the binding constraint at peaks; land at
   the annual level.
3. **Risk and variance.** Yields should be stochastic: a coefficient of variation
   of ~0.25-0.4 for rainfed cereals; irrigation halves it (estimate). Correlation
   across nearby regions (weather) matters for famine.
4. **Famine threshold.** A ~25% shortfall sustained 2 years triggers crisis;
   storage carryover is small (~5% of consumption), so single bad years are
   survivable, two consecutive are not [9][10].
5. **Storage as a stock with decay and seed reservation.** Reserve seed first
   (1/seed-ratio of harvest), then food; carryover is usually at most ~5%
   (rarely more than 5-10%).
6. **Crop diversity and intercropping.** Polycultures (milpa) have LER >1 and
   lower variance; model as a "diversity bonus" to stability and total calories.
7. **Fallow and soil depletion.** Track soil fertility; continuous cropping
   depletes it; fallow/rotation/manure restore. Swidden collapses if fallow
   too short.
8. **Landesque capital.** Terraces, irrigation, raised fields: high upfront
   labour, persistent yield bonus, requires maintenance; abandonment loses the
   bonus.
9. **Organization as a function of surplus.** Where irrigation concentrates
   surplus, estates/temple/state labour appear; where land is abundant and yields
   low, household subsistence. Use surplus per hectare as the driver.
10. **Domestication as a slow trait.** Crops improve over centuries; do not
    start with modern yields. Pre-domestication cultivation yields ~0.5-1 t/ha
    for cereals [4][5].
11. **Intensification (Boserup).** Population pressure shortens fallow, raises
    labour per hectare, switches to higher-labour crops; output per hectare rises,
    labour per calorie rises, risk rises [16][39].
12. **Livestock integration.** Animals provide traction, manure, food, wealth and
    risk buffering; cost land and labour; model as a coupled stock [32][33].
13. **Hungry gap.** Annual pre-harvest scarcity is predictable; model stores
    drawing down to a minimum before harvest (estimate).
14. **Carrying capacity feedback.** Population grows toward the food ceiling;
    overshoot triggers famine/migration/war; the ceiling moves with technology
    and climate [11][16].

### 10.2 What to simplify

- Use a handful of **crop archetypes** (cereal grain, rice, root/tuber, pulse,
  fruit/tree, fodder) with parameters (yield range, kcal/kg, storage life,
  labour profile, climate niche) rather than individual species.
- Model **yield as a single number per hectare per year** per crop per region;
  do not simulate plant physiology.
- Model **soil as a fertility scalar** (0-1) with depletion/restoration rates;
  ignore soil chemistry.
- Model **irrigation as a binary/level flag** with a yield multiplier and a
  maintenance labour cost; ignore hydraulics.
- Model **storage as a stock** with a decay rate and a seed reservation; ignore
  granary architecture.
- Model **risk as a random draw** on yield with variance by system; ignore
  specific pests/weather except as a separate failure probability.
- Model **organisation** by surplus threshold; ignore legal detail.
- Model **livestock** as a herd count with fodder demand and manure output; ignore
  breeds.

### 10.3 What to ignore (for this purpose)

- Exact botanical genetics and breeding; use yield trajectories.
- Modern inputs (synthetic fertiliser, tractors, pesticides) unless the
  simulation reaches the industrial era.
- Detailed soil science (pH, micronutrients); fertility scalar suffices.
- Exact recipes, processing and cuisine.
- Individual farm accounts and tariffs.
- Magic (vision §10: a configuration layer, not a hard-coded exception).

### 10.4 Concrete numbers / priors

- Cereal yield (temperate, rainfed): 0.8-1.5 t/ha; irrigated: 1.5-2.5 t/ha.
- Rice (wet): 1.0-2.5 t/ha; (dry/swidden): 0.2-1.0 t/ha.
- Root crops (potato/yam/cassava): 5-15 t/ha fresh.
- Yield ratio (medieval cereal): 1:3 to 1:6 (use 1:4 default).
- Seed reservation: 1/ratio of harvest.
- Famine threshold: ~25% shortfall for 2 consecutive years.
- Land per person (temperate cereal): ~0.8-1.0 ha arable/cap.
- Labour (wet rice): ~100-350 person-days/ha/yr (typically 200-350; NE Thailand
  manual 100-150 excluding animal land prep); (swidden rice): 100-200;
  (yam): 200-400; (rain-fed sweet potato): ~875.
- Irrigation multiplier: 2-2.5x yield; 3x value.
- Terracing: +yield on slopes; erosion control ~11x.
- Post-harvest loss: ~10%.
- Storage carryover: 0-10% of annual consumption (evidence usually at most ~5%;
  default 5%).
- Yield CV (rainfed cereal): ~0.25-0.4 (estimate); irrigated: ~0.1-0.2 (estimate).
- Domestication yield gain (cereals): ~+50% over wild; (rice): ~3-4x.
- kcal/kg: wheat ~3,300; rice ~3,600; maize ~3,600; potato ~770; cassava
  ~1,600 (fresh) / ~3,400-3,600 (dried); yam ~1,150; sweet potato ~860;
  taro ~1,100; pulses ~3,400 (estimates).
- Person needs ~2,000-2,500 kcal/day; 1 t cereal ≈ 3.3-3.6 million kcal.

## 11. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:
- `agriculture-domestication.md` - centres, dates, mechanisms, spread.
- `agriculture-yields.md` - yield data, ratios, calibration, per-crop priors.
- `agriculture-irrigation-terracing.md` - water, soil, landesque capital.
- `agriculture-risk-storage.md` - variance, famine, granaries, carryover.
- `agriculture-labour-calendar.md` - seasons, labour days, peaks.
- `agriculture-organisation.md` - peasant, estate, plantation, labour regimes.
- `agriculture-regional-systems.md` - Africa, Americas, Asia, Europe, Oceania
  in depth (this note only sketches them).
- `agriculture-livestock.md` - traction, manure, mixed farming, pastoralism.