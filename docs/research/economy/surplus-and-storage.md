# Surplus, storage, and redistribution

> Research note, not a specification. How food and other goods were kept past
> the season of production, how much was lost doing so, who extracted the
> surplus, and how stored wealth became famine insurance, war chest, and the
> seed of institutions. Figures tagged `(estimate)` or `(contested)` are not
> direct measurements. Sources are keyed in
> [`surplus-and-storage-sources.md`](surplus-and-storage-sources.md);
> a bracketed number such as `[12]` refers to that entry.
>
> Related notes in this category: [`agriculture.md`](agriculture.md) (production,
> yields, harvest risk), [`pastoralism-and-wild-food.md`](pastoralism-and-wild-food.md)
> (herders, wild food storage), [`trade-and-money.md`](trade-and-money.md)
> (markets, prices, redistribution through markets).

Units: kg, tonnes (t), modii (Roman dry measure, ~8.73 L / ~6.7 kg wheat),
years, percent of harvest or of consumption. Temperatures in °C.

## 0. Summary

1. **Storage is a stock with a life and a loss rate**: grain 1-3 years at 5-10%/yr
   loss in traditional systems (1-2% modern), dried roots 2-4 years, salted meat/fish
   6-12 months, fermented goods months to years [4][5][6][9][12].
2. **Reserves were thin in most agrarian societies**: medieval European carryover
   was at most ~5% of consumption (a few weeks) [12][13]; Chinese ever-normal targets
   were ~20% of one harvest (~2-3 months) [17][18]; Inca highland qullqa held 1-4
   years (3-7 claimed) [9]; Polynesian breadfruit pits held 1-2+ years [36].
3. **Extraction takes a large share before storage**: tithe ~10% gross (6-8% net of
   corn), rent a third to a half, Mauryan land tax 1/6, Aztec tribute in goods and
   labour, Inca mit'a in labour [9][14][15][26][38].
4. **Who controls the store determines who eats in a bad year**: household, kin,
   temple, chief, state, or merchant [9][18][19].
5. **Famine is usually a distribution and price failure as well as a harvest failure**:
   stores may be absent, hoarded, unopened, or priced out of reach [18][19].
6. **Storage shapes institutions**: feasts convert stored food into loyalty; state
   granaries stabilise prices and relieve famine; armies depend on magazines
   [9][16][18][22][36].

## The problem

A harvest is a pulse; hunger is continuous. The gap between them is bridged
by storage, which is never free: it costs space, labour, containers, and
knowledge, and it loses material to pests, moisture, rot, and theft. Because
stored food is wealth that can be moved in time, whoever controls the store
controls labour, armies, and famine relief. Surplus and storage are therefore
not a technical footnote to agriculture; they are the mechanism by which
households become villages, villages become chiefdoms, and chiefdoms become
states.

The core quantities a simulation needs are:

- **Production vs consumption**: how much of a year's crop is eaten, how much
  can be held over.
- **Storage life**: how long a good lasts before it is unusable.
- **Loss rate**: percent lost per year in storage.
- **Extraction rate**: share of harvest taken as tax, tithe, or tribute.
- **Reserve size**: months or years of consumption held.
- **Control**: household, kin group, temple, chief, state.

## Master table: storage techniques

| Technique | What is stored | Typical duration | Loss rate (per year) | Where | Notes |
|-----------|----------------|------------------|----------------------|-------|-------|
| Underground pit (hermetic) | grain, seeds | 1-5 years | low if sealed; 5-15% if not | Neolithic Europe, Iron Age Britain, Maya chultun, Māori rua | needs dry substrate, sealing, drainage [1][2][24][25][33] |
| Raised granary (ventilated) | grain, rice | 1-3 years | ~5-10% | sub-Saharan Africa, Southeast Asia, Japan | pests, humidity; smoke/ash reduces loss [3][4][5] |
| Stone/masonry granary | grain, maize, quinoa, chuño | 1-4 years (maize 1-2, dried roots 2-4, up to 10 claimed) | low if ventilated and dry | Inca qullqa | ventilation channel under floor, opening under roof [9] |
| Mud-brick silo / horreum | wheat, barley | months-2 years | moderate | Rome, Byzantium, Egypt | large capacity; rodent and moisture risk [10][34] |
| Drying (sun/air/smoke) | fish, meat, fruit, roots | months-2 years | depends on re-drying | worldwide | prerequisite for most other methods [29] |
| Salt curing | meat, fish | 6-12 months, up to years | low if kept dry | Europe, Mediterranean, China | 10% salt for beef, 15% for fish (modern ratios) [29] |
| Smoking | fish, meat | weeks-months | moderate | Africa, Americas, Pacific | reduces insects, adds flavour; often combined with drying [4] |
| Fermentation | grain, dairy, vegetables, fish | weeks-months (some years) | low; quality degrades | worldwide | converts perishable to stable; alcohol, acid, salt [30] |
| Freeze-drying (chuño) | potatoes | 2-4 years (up to 10 claimed) | very low | Andes | requires frost nights and sun; staple of high Andes [9] |
| Cellar/root cellar | roots, tubers, apples | 3-6 months | moderate | Europe, North America | temperature and humidity control [29] |
| Pottery storage (sealed) | grain, oil, wine | months-years | low if sealed | Mediterranean, Mesoamerica | amphorae, pithoi; breakage risk [10] |
| Fermented paste pit | breadfruit, taro | 1-2+ years (up to 20+ claimed) | very low if sealed | Polynesia, Micronesia | buried peeled fruit ferments; pit often communal property [36] |
| Stone-lined cist | maize, beans, squash | months-2 years | low if sealed | Ancestral Pueblo, Britain | partly buried; rodent protection [33][37] |

## Regional gamut (examples)

| Region | Examples |
|--------|----------|
| Africa | Sahel/Dogon elevated sealed granaries with ash and smoke (losses a few percent); yam, cassava and plantain in mounds, pits and raised platforms in the humid tropics; Islamic *waqf*/*zakat* in North and West Africa [4][7][31] |
| The Americas | Inca *qullqa* (state, 1-4 years); Aztec *tlālcalli* and *petlacalco* after the One Rabbit famine; Maya *chultun*; Ancestral Pueblo stone/adobe granaries; Northwest Coast salmon/eulachon boxes and pits [9][22][25][26][27][28][37] |
| Asia | Mesopotamian temple and palace stores; Mauryan *koshagara*; Chinese ever-normal and charity granaries (806 CE target 20% of harvest); Japan Sannai-Maruyama pits (~3900 BCE); Minangkabau *rangkiang*; Byzantine *horrea*; Mongol *borts* [1][9][16][17][18][32][35][38][40] |
| Europe | Roman *horrea* and *cura annonae*; Constantinople's six state warehouses; medieval manorial and tithe barns; Italian *monti frumentari* [10][11][12][34][35] |
| Oceania | Māori *rua* for kūmara; Polynesian/Micronesian fermented breadfruit and taro paste pits [24][36] |

## Slice through the ages

### Prehistory (before writing, to ~3000 BCE)

Storage is the signature of sedentism. Hunter-gatherers cached food (meat in
cold caches, nuts in pits) but the scale was small and the duration short.
With the Neolithic, grain became storable wealth and the surplus could outlast
the season.

- **Underground pits** are the earliest large-scale storage. They are found
  from ~3900 BCE at Sannai-Maruyama in Japan, through the Neolithic of
  central Europe, to Iron Age Britain (93 pits at Worlebury Camp). They are
  typically 1-3 m in diameter, dug into impermeable substrate, sealed with
  clay, stone, or bark, and sometimes lined. Their function is confirmed by
  grain impressions and kernels recovered inside [1][2].
- **What was stored**: seed grain for the next season first, then surplus
  for bad years. Pits also protected seed from rodents and insects and
  concealed food from raiders [1].
- **Losses**: a well-sealed pit in dry ground can hold grain for several
  years with small loss; an unsealed or wet pit spoils in a season. Modern
  experimental work and ethnographic analogy suggest 5-15% loss per year for
  poorly sealed pits, near 0% for hermetic ones [1][2].
- **Social effect**: pits are individual or household features in early
  Neolithic villages; clusters of many pits at one site (Worlebury) imply
  supra-household, possibly chiefly, control of surplus [1][2].
- **Americas**: Ancestral Pueblo (Basketmaker) communities lined stone cists
  partly buried in the ground to protect maize from rodents; pits were also
  used in the Eastern Woodlands and by the Aztec (NPS sites) [33][37].
- **Oceania**: Māori rua (underground pits, often in banks or pa) stored
  kūmara (sweet potato) for winter; the tuber needs a narrow temperature and
  humidity range, so pits were engineered with drainage and thatched roofs.
  Storage was household/lineage, and large pits signalled status [24].
- **Polynesia/Micronesia**: breadfruit and taro were buried in leaf-lined
  pits as a fermented paste (masi/mahi) that stayed edible for a year or
  more, and in some pits for 20+ years; such pits were often communal or
  chiefly property [36].
- **Australia**: Aboriginal groups stored seeds in skin bags and wooden
  dishes (one central Australian store held ~1000 kg), buried bunya nuts and
  cycad seeds in trenches, and piled yams; storage was local and modest in
  scale, suited to hunter-gatherer movement [39].

### Ancient (c. 3000 BCE - 500 CE)

States appear when surplus is concentrated and redistributed.

- **Egypt**: grain was stored in sealed silos and in temple and palace
  magazines; the state managed harvests through the vizier's offices. Storage
  life of emmer wheat in dry sealed silos was several years. (No single
  authoritative figure; estimates vary; treat as (estimate).)
- **Mesopotamia**: temple and palace storehouses (the "House of the
  Weaver", ration lists) recorded grain, oil, wool, and beer. Rations were
  issued in kind; the temple was the store.
- **South Asia (Mauryan and later)**: Kautilya's Arthashastra describes
  state granaries (koshagara), a superintendent of stores, and a grain policy
  that bought cheap and sold dear to stabilise prices and relieve famine;
  land tax was typically a sixth of produce (bhaga) [38].
- **Rome**: the *cura annonae* imported ~40 million modii (~272,000 t) of
  grain a year for a city of 750,000-1,000,000, of which 200,000 men
  received 5 modii (~33 kg) a month free. Rome held 290 granaries and
  warehouses and 254 bakeries in the 4th century. Ostia's largest warehouse
  held ~6,000 t, about a year's dole for 16,000 people. Storage was the
  state's; the dole was the redistribution [10][11][34].
- **China (Han and later)**: the "ever-normal granary" (*changpingcang*)
  was a state reserve that bought grain when prices were low and sold when
  high, to stabilise prices and relieve famine. An edict of 806 CE set the
  target at 20% of the annual harvest stored in ever-normal or charity
  granaries [16][17][18]. The system was the direct ancestor of modern
  buffer-stock ideas [16].
- **Inca**: the largest pre-modern storage system. The state (not markets)
  stored food and goods in qullqa, stone buildings with under-floor
  ventilation. Mantaro Valley held 2,573 qullqa with 170,000 m² of storage
  area; Cochabamba had ~2,400; Paria ~1,000; Campo de Pucara ~1,717. A
  small qullqa held ~3.7 m³, a large one ~5.5 m³. Maize and quinoa
  lasted 1-2 years; freeze-dried potatoes (chuño) and dried meat 2-4 years,
  and chroniclers claimed up to 10 years. Qullqa supplied armies of 35,000
  and fed the populace in bad years [9].
- **Aztec**: tribute grain flowed to state granaries (*tlālcalli*,
  *petlacalco* at Tenochtitlan). After the famine of One Rabbit (1450-1454)
  the system was refined. Granaries held dried beans, chía, amaranth,
  salt, chiles, squash seeds, most of it tribute [26][27][28].
- **Maya**: underground bottle-shaped chambers (*chultun*) in limestone,
  originally water cisterns, also used for cool, dark storage of maize and
  other goods [25].
- **Northwest Coast (Americas)**: surplus salmon and eulachon oil were
  stored in boxes and pits; potlatch feasts redistributed accumulated wealth
  and status over years [22][23].
- **Ancestral Pueblo (Southwest)**: stone and adobe granaries in cliff
  alcoves stored maize, beans, and squash; most indoor space in a building
  was dedicated to food storage for winter [37].
- **Southeast Asia**: rice was stored in stilt granaries separate from the
  house; in Minangkabau (Sumatra) the rangkiang was a status symbol and
  store; granary size signalled wealth [32]. Rice storage losses in traditional
  Asian systems are commonly quoted at 2-6% (rodent damage dominant) (estimate;
  the cited FAO chapters give 5-15% for Africa and up to 30%+ in bad cases) [4][5].
- **Japan/Korea**: pit storage at Sannai-Maruyama (~3900 BCE) is among the
  earliest known; later rice was stored in raised granaries and regional
  storehouses; state granaries followed the Chinese model [1][16].
- **Central Asia (nomadic)**: pastoralists stored little compared with
  agrarian states; survival depended on dried meat (borts, stored in linen bags
  for months to years), fermented dairy (airag/kumis, weeks to months), and
  mobility [3][40]. See [`pastoralism-and-wild-food.md`](pastoralism-and-wild-food.md)
  §2.5 for herd risk.

### Medieval (c. 500-1450 CE)

Storage becomes a private and seigneurial as well as a state matter, and
its absence shapes famine.

- **Europe**: manorial and monastic barns; tithe barns held the church's
  tenth. Storage was short-horizon: McCloskey and Claridge argue carryovers
  were at most ~5% of consumption, not 20-50%, and that storing grain for a
  year cost up to ~20% of its value in spoilage, interest, and risk [12][13].
  Modern estimates put annual storage losses for grain up to 10% [12].
- **Constantinople/Byzantium**: six large state warehouses (horrea) held
  grain, oil, and wine; the annona fed the capital. After 641 (loss of
  Egypt) the city shrank and relied on Thrace and its own hinterland. State
  granaries persisted; private aristocratic stores grew in the 9th-12th
  centuries [35].
- **Islamic world**: state granaries and *waqf* (endowment) stores funded
  charity; the *hisba* (market inspector) supervised weights and quality.
  *Zakat* (2.5% of wealth) fed the poor.
- **Africa (Sahel)**: Dogon and other millet-growing peoples store grain in
  architecturally distinct granaries, often elevated and sealed, using ash
  and smoke to deter insects; losses are kept low (a few percent) by
  traditional methods, but can rise to 30%+ when pests (larger grain borer)
  arrive or storage is prolonged [4][7][31].
- **Africa (humid tropics)**: yam, cassava, and plantain are stored in
  mounds, pits, and on raised platforms; cassava must be processed
  (retting/drying) before storage; losses are high in humid conditions [4].
- **South Asia**: rice stored in earthen jars, woven straw/bamboo rings, and
  raised granaries; cow dung and ash sealing; monsoon storage is the hard
  case; large holders ("naiyatikas") managed crores of kumbhas of grain [38].
- **Northwest Coast (Americas)**: the salmon/oil storage and potlatch redistribution
  described in the Ancient section continued in the historic period.
- **Polynesia**: breadfruit paste pits and taro storage underwrote chiefly
  authority and feast cycles; storage pits were common property [36].

### Early modern (c. 1450-1800)

Storage scales up with states and markets; the state granary becomes an
instrument of price control and poor relief.

- **China (Qing)**: the Kangxi emperor expanded state granaries; by the
  18th century the system (ever-normal, charitable, community granaries) was
  at its most complex, with local officials responsible for both [18].
- **Europe**: public granaries (*monti frumentari*) in Italian cities;
  state magazines in France and the Habsburg lands; the British state bought
  and stored grain in dearth years. Loss rates fell slowly with better
  buildings and ventilation.
- **South Asia (Mughal)**: state and zamindar granaries; famine relief
  depended on opening stores; the 1770 Bengal famine showed the cost of
  failure to distribute.

### Modern (c. 1800-present)

Mechanical drying, airtight silos, fumigation, and refrigeration cut
storage losses to 1-2% in industrialised systems [6], while traditional
systems in sub-Saharan Africa and South Asia still lose 5-15% (up to 30%+
for the first crop in some regions) [4][5]. Global post-harvest loss
including storage but excluding retail is estimated at ~14% [8].

## Extraction: taxes, tithes, tribute

Surplus is not free for the producer. States and institutions take a share
before or instead of storage.

| Regime | Typical share of harvest | Form | Notes |
|--------|--------------------------|------|-------|
| Tithe (church) | ~10% gross, 6-8% net of corn | in kind | medieval Europe; greater/lesser tithes [14][15] |
| Land tax (China, Rome) | variable, often 1/10 to 1/3 | grain or coin | Roman tributum/annona; Chinese land tax [10][18] |
| Mauryan land tax | 1/6 of produce | in kind | bhaga; state granaries [38] |
| Rent/sharecropping | 1/3 to 1/2 | in kind | common range; varies by region/era (estimate) |
| Tribute (Aztec) | variable, heavy | goods and labour | fiscal base of empire; stored in state granaries [26] |
| Corvée (Inca mit'a) | labour, not produce | labour | output stored by state [9] |
| Zakat (Islamic) | 2.5% of wealth | wealth | charitable redistribution |

- **Tithe**: a tenth (10%) of agricultural produce, originally to the
  church. In medieval Europe it became a compulsory levy in kind, often 6-8%
  of all corn harvested once collection costs and exemptions are counted
  [14][15]. "Greater tithes" (grain, hay, wood) and "lesser tithes"
  (livestock, garden produce) were collected separately [14].
- **Tax in kind**: in most pre-modern states the peasant paid in grain,
  labour, or cloth rather than coin. Rates varied: Roman *tributum* and
  *annona*; Chinese land tax and corvée; Inca *mit'a* (labour, whose output
  was stored by the state) [9][10][18].
- **Tribute**: conquered or subject peoples paid in goods and labour.
  Aztec tribute included maize, beans, cotton, cacao, feathers, and
  manufactured goods, collected by *calpixqui* and stored in state
  granaries; it was the fiscal base of the empire [26][28].
- **Sharecropping/rent**: landlords took a third to a half of the harvest
  in many systems (a common range; (estimate), varies by region and era).
- **Corvée**: labour service instead of or alongside produce; the Inca
  *mit'a* and Egyptian corvée are examples.
- **Extraction and storage interact**: a state that taxes in kind must store,
  move, and redistribute; a state that taxes in coin lets the market store.
  This is why grain states (Rome, China, Inca, Aztec) built granaries and
  coin states built roads and markets.

## Redistribution: feasts, charity, state granaries

Stored surplus is spent to buy loyalty, legitimacy, and survival.

- **Feasts**: chiefs and kings converted stored food into prestige and
  obligation. Potlatch on the Northwest Coast distributed years of
  accumulated wealth (food, blankets, copper, tools) over days, with the
  host's status rising [22][23]. In the Inca empire, ceremonial feasts were
  an explicit use of qullqa stores [9]. Polynesian chiefs used breadfruit
  pits to fund feast cycles [36].
- **Charity and poor relief**: church tithes funded alms; Islamic *waqf*
  and *zakat* (2.5% of wealth) fed the poor; Chinese charitable granaries
  (*yicang*) were a distinct institution from ever-normal granaries [18].
- **State granaries as price stabilisers**: the ever-normal granary bought
  low and sold high, smoothing prices and feeding the hungry [16][17][18].
  Kautilya's Arthashastra proposed the same buffer-stock logic [38].
- **Military**: armies were fed from stores rather than foraging (Inca
  armies from qullqa; Roman armies from the annona and magazines). This
  allowed larger, longer campaigns but required a storage infrastructure
  [9][10].
- **Famine relief**: distribution of stored grain in bad years. Where stores
  existed and were opened, mortality fell; where they were hoarded, sold for
  profit, or absent, famine bit [9][18][19].

## Reserves and famine

Reserve size is the single most important storage variable for a society's
survival.

| Society | Reserve | Basis |
|---------|---------|-------|
| Inca (highland) | 1-4 years (maize 1-2, roots 2-4; 3-7 claimed) | qullqa stock [9] |
| China (ever-normal target) | ~20% of one harvest (~2-3 months) | edict of 806 [17][18] |
| Rome (annona) | months of grain in horrea; continuous import | [10][34] |
| Medieval Europe | at most ~5% of consumption (few weeks) | [12][13] |
| Traditional Africa/Asia | household level, weeks-months | [4][5] |
| Polynesia (breadfruit pits) | 1+ years (up to 20 claimed) | [36] |

- **Inca**: stores estimated at 3-7 years of food in some regions
  (chronicler claim; (contested)) [9]. At minimum, 1-2 years for maize and
  2-4 for dried roots [9].
- **China**: ever-normal target ~20% of one harvest (~2-3 months of
  consumption) plus charitable and community granaries; in practice
  quantities varied widely by province and era [17][18].
- **Rome**: the annona held roughly months of grain in the horrea; the
  system depended on continuous import rather than deep reserves [10][34].
- **Medieval Europe**: carryovers at most ~5% of consumption, i.e. a few
  weeks; deep reserves were rare and expensive [12][13].
- **Famine mortality**: the Great Famine of 1315-17 killed an estimated
  5-10% of Europe's population; the Black Death (1347-53) killed ~30-60%
  (estimates vary; Benedictow proposes 60% for Europe) [20][21]. The
  Northern Chinese Famine of 1876-79 killed 9.5-13 million out of ~108
  million in the affected area [19].
- **Storage shapes famine**: famine is rarely total absence of food; it is
  failure of distribution, price, and access. A bad harvest with stores and
  open distribution is a hardship; the same harvest with no stores or hoarded
  stores is a catastrophe [18][19].

## Who controls storage

Control determines who eats in a bad year.

- **Household**: the default in most societies; women often managed household
  stores (grain bins, cellars). Small and dispersed; vulnerable to theft
  and raiding.
- **Kin group/lineage**: pooled stores among extended family; common in
  Africa and the Pacific.
- **Temple**: in Mesopotamia, Egypt, and the Andes, temples were major
  stores and redistributors; storage justified the priesthood.
- **Chief/king**: chiefly stores (Inca state, Aztec state, Polynesian
  chiefs) underwrote political authority; the store was the state.
- **Market/merchant**: in monetised economies, merchants and public
  granaries held stores; access depended on price and coin.
- **Control and war**: armies target stores (burning granaries is a
  standard tactic); sieges are won by cutting supply. Constantinople's
  storage and supply system let it withstand repeated sieges [35].

## What matters for a simulation

### Mechanisms worth modelling

1. **A per-good storage life and loss rate.** Grain 1-3 years with 5-10%
   annual loss in traditional systems, 1-2% modern; dried roots 2-4 years;
   salted meat/fish 6-12 months; fermented goods months to years; breadfruit
   paste 1-2+ years. Loss is the reason storage is not free
   [4][5][6][9][12][36].
2. **A reserve stock per settlement**, measured in months of consumption, that
   can be drawn down in bad years and rebuilt in good ones. Default a few
   weeks to a few months for medieval Europe, 1-2 years for Inca-style
   highland states, 2-3 months for Chinese ever-normal targets, 1+ years for
   Polynesian breadfruit-pit economies [9][12][17][36].
3. **Extraction as a share of harvest** before storage: tithe ~10% (often
   6-8% net), rent a third to a half, tribute variable, tax in kind vs coin
   as a regime switch, Mauryan bhaga 1/6 [14][15][38].
4. **Redistribution channels**: feasts convert stores to loyalty; charity
   and state granaries convert stores to survival and legitimacy; military
   supply converts stores to power [9][22][18][36][38].
5. **Control of stores as a political variable**: who holds the granary
   determines famine mortality and war outcomes [9][18][19].
6. **Famine as a distribution/price failure**, not only a production
   failure: stores exist but may be hoarded, unopened, or priced out of
   reach [18][19].
7. **Spoilage interacts with weather**: humidity and pests raise losses;
   dry, cold, ventilated storage lowers them [4][9].
8. **Storage of seed vs food**: seed grain is stored first and protected
   most; a settlement that eats its seed has no next harvest [1].

### What to simplify

- Use **a few storage archetypes** (pit, ventilated granary, sealed silo,
  cellar, salted, dried, fermented, fermented-paste pit) with a storage life
  and annual loss rate each, rather than simulating moisture and insects.
- Use **a single reserve stock per settlement** (months of consumption)
  rather than tracking individual granaries.
- Model **extraction as a percentage of harvest** by regime, not exact
  tithes by crop.
- Model **redistribution as a policy** (open stores in famine: yes/no;
  feast spending rate) rather than simulating individual feasts.
- Treat **storage life** as a hard cap: goods older than their life are
  lost.

### What to ignore

- Exact granary architecture, ventilation engineering, and container types.
- Microbial and insect ecology beyond a loss-rate modifier.
- Individual household storage decisions; aggregate to settlement.
- Modern refrigeration and industrial silos unless the simulation reaches
  that era.
- Precise historical tithe rates by parish; use era-level shares.

### Evidence caveat

Storage-life and loss figures come from ethnography, archaeology, and
agronomy, rarely from controlled measurement of pre-modern systems. Inca
"3-7 years" and "up to 10 years" are chronicler claims, contested by
archaeologists who estimate 1-4 years. Medieval carryover estimates (5%)
are inferred from price and famine episodes, not inventories. Famine
mortality figures are estimates with wide ranges. Treat all as orders of
magnitude and priors, not measurements.

## Suggested finer sub-categories

This note spans prehistory to the modern era and several distinct
mechanisms. If it is split, the natural seams are:

- **storage-techniques** (pits, granaries, silos, preservation methods,
  loss rates) — the physical side.
- **surplus-extraction** (tax in kind, tithe, tribute, rent, corvée) —
  the fiscal side.
- **redistribution-and-famine** (feasts, charity, state granaries,
  reserves, famine mortality) — the political and survival side.
- **food-preservation** (drying, salting, smoking, fermentation, freeze-
  drying) — could also live under a "food and diet" category.

Each of these could carry its own source list and numbers.