# Settlement size and urbanism

> Research note, not a specification. How human settlements are sized, arranged
> and networked: hamlets through capitals, rank-size distributions, central-place
> and city-system logic, what cities do, what limits their size, and how towns
> grow and die. Figures tagged `(estimate)` or `(contested)` are not direct
> measurements; conversions and thresholds proposed for simulation are the
> author's. Sources are keyed `[1]`-`[N]` in the companion
> `settlement-size-and-urbanism-sources.md`.

Units: persons (p); km²; persons per hectare (p/ha) = 100 persons/km²;
My = million years. Tags `[1]` etc. refer to the annotated source list.

## 0. Summary

1. **Settlements come in a steep size pyramid.** For every city there are tens of
   towns, hundreds of villages and thousands of hamlets; the number of places of
   size >= X falls roughly as a power of X (rank-size / Zipf, slope near 1 in
   large systems) [7]. Growth of individual cities is roughly proportional to
   their size (Gibrat's law), so the distribution is self-similar over time [14].
2. **"City" is not a natural kind; it is a threshold.** Legal and census
   definitions vary (200 to 50,000+ inhabitants), so a simulation should key
   settlements on population bands and on functions, not on labels [8][9][10].
3. **A hamlet is a few families (10-100 p); a village 100-1,000; a town
   1,000-20,000; a city 20,000+; a large city 100,000+; a metropolis
   1,000,000+; a megacity 10,000,000+.** These bands are design priors, not
   universal definitions [8][9][10][11][12].
4. **Central-place theory (Christaller, 1933) explains the spacing:** low-order
   goods (bread, salt) need a small threshold population and short range; high-order
   goods (specialist medicine, gems, courts) need a large threshold and long range.
   The result is a nested hexagonal lattice with K = 3, 4 or 7 [5][15].
5. **Urbanization was low for most of history.** World urban share ~15% in 1900,
   >50% in 2007; projected ~77% (developing) / ~96% (developed) by 2050 [1].
   Pre-industrial urban shares were typically <10-15% (estimate) [1].
6. **Pre-industrial cities topped out around 1-2 million** (Rome, Chang'an,
   Baghdad, Kaifeng, Hangzhou, Beijing, Edo). Before 1800 no city clearly exceeded
   ~1.5M; London first reached 2M (~1850) and New York 10M (20th c.) [2][3].
7. **Density is the binding physical constraint.** Ancient walking cities ran
   ~100-400 p/ha in their cores; without cheap transport, food and fuel must be
   carried in by muscle, capping both size and sprawl [4].
8. **Primate cities** (one city >> all others: Bangkok ~13x the second city,
   Colombo ~43x) are common in small or centralized states and are a "king
   effect" on the rank-size curve [6][7].
9. **Cities grow by in-migration and natural increase, decline by disease,
   war, loss of function and deurbanization.** Many ancient "cities" were
   seasonal/ceremonial or low-density agglomerations, not modern dense cores
   (estimate) [3].
10. **What a city does** (market, administration, craft, religion, defense, port)
    is what sets its threshold and its survival; a city is a bundle of functions,
    and losing the function (capital moved, trade route shifted) kills it [5][10].
11. **Agglomeration economies** are why cities exist at all: concentrating people
    lowers the cost of matching, sharing and learning, and raises productivity [13].
12. **Bid-rent / von Thünen sorting** places intensive, high-value uses near the
    centre and extensive uses (pasture, forest) at the edge, so density falls with
    distance from the core [6][15][16] (transport note).

## 1. Settlement size classes and thresholds

### 1.1 The hierarchy

The standard settlement hierarchy, from smallest to largest [8][9][10][12]:

| Class | Typical population | Character |
|---|---|---|
| Isolated dwelling / camp | 1-10 | single household or seasonal camp |
| Hamlet | 10-100 | a few families, no market, no services |
| Village | 100-1,000 | face-to-face community; periodic market possible |
| Small town | 1,000-5,000 | weekly market, basic crafts, minor administration |
| Town | 5,000-20,000 | permanent market, specialists, minor court/temple |
| City | 20,000-100,000 | regional capital, major market, many crafts |
| Large city | 100,000-1,000,000 | capital, long-distance trade, elite institutions |
| Metropolis | 1,000,000-10,000,000 | national/imperial capital, global trade hub |
| Megacity | 10,000,000+ | modern conurbation; rail/transit era [11] |

These bands are **simulation priors**. Real definitions vary wildly: some
countries call 200 people a "city", others require 50,000+ [8][9][10]. A
simulation should not depend on the word; it should track population, density,
and the set of functions present (§3).

### 1.2 Hamlet, village, town, city — what changes

- **Hamlet**: no internal division of labour beyond the household; no market;
  everyone knows everyone. Size is limited by how far people can walk to a
  neighbour's field in a day.
- **Village**: the first level at which a periodic (weekly) market and a
  specialist (smith, priest, headman) can be supported. Villages are the
  default settlement of agricultural societies. Face-to-face: everyone knows
  everyone by sight.
- **Town**: permanent market, full-time craftsmen, a court or temple, and a
  garrison or wall. Towns are the first settlements that are not primarily
  agricultural; they are net importers of food.
- **City**: dominates its hinterland economically and politically; contains
  elites, long-distance merchants, and institutions (palace, temple, university,
  arsenal). A city is a **net importer of food** and of fuel.
- **Metropolis / megacity**: only possible with mechanized transport, piped
  water and sewers; density can fall as transport improves, producing
  conurbations rather than single dense cores [1][4][11].

### 1.3 Density and area per person

Density is what converts population into land, and land into food and transport
cost [4][16].

| Settlement type | Density (p/ha) | Area per person (m²) |
|---|---|---|
| Hunter-gatherer landscape (territory, not camp) | 0.0001-0.005 (= 0.01-0.5 p/km²) | 2,000,000-100,000,000 (2-100 km²) |
| Agricultural village | 5-30 | 330-2,000 |
| Pre-industrial town core | 50-200 | 50-200 |
| Dense pre-industrial city core | 200-400 | 25-50 |
| Modern dense core (Shinjuku) | ~192 | ~52 |
| Modern low-density suburb | 10-40 | 250-1,000 |

These are **built-footprint** densities (people per hectare of settlement), not
landscape/carrying-capacity densities. The hunter-gatherer row is the exception,
given as territory density for comparability with `population-dynamics.md` §8
(0.01-0.5 people/km², sourced there to its entries 26 and 27); the camp itself is much denser.
Likewise, pre-industrial agriculture supports 10-100+ people/km² of arable
landscape (`population-dynamics.md` §8), which is far below a town core's density.

Pre-industrial cores of 200-400 p/ha are an **upper bound** set by walking,
water carrying, and fire risk; without sewers and piped water, higher densities
produce epidemics [4] (estimate). Modern Shinjuku at ~19,170 p/km² ≈ 192 p/ha
is cited as a dense modern case [4].

A useful planning identity: a settlement of population P at density D p/ha
occupies A = P/D hectares. A city of 50,000 at 150 p/ha ≈ 333 ha ≈ 3.3 km²
of built area, plus fields and woodlots outside. Density is not uniform within a
settlement: it peaks at the core and falls outward following a negative
exponential or power law; bid-rent theory predicts the most rent-paying (or
most transport-cost-sensitive) uses win the centre [16].

### 1.4 Urbanization (share of population in cities)

| Era / place | Urban share | Source |
|---|---|---|
| Pre-industrial (typical) | <10-15% (estimate) | [1] |
| World, 1900 | ~15% | [1] |
| England & Wales, 1801 (cities >20k) | 17% | [1] |
| England & Wales, 1891 (cities >20k) | 54% | [1] |
| England & Wales, 1891 (broad urban) | 72% | [1] |
| France, 1891 | 37% | [1] |
| Prussia, 1891 | 41% | [1] |
| United States, 1891 | 28% | [1] |
| World, 2007 | >50% | [1] |
| World, projected 2050 | ~77% developing, ~96% developed (overall world share not stated in [1]) | [1] |

The pre-industrial equilibrium (subsistence agriculture supporting small
non-farm centres) held from the first cities until the 18th century; a
significant rise in urban share is visible in the 1st millennium BCE [1].
Overall world urban share by 2050 is commonly projected at ~68%
(estimate; not in [1]).

### 1.5 What counts as a "city"

Legal and census thresholds differ by country and era: from 200 inhabitants in
some definitions to 50,000+ in others; some countries use administrative status
(charter, incorporation) rather than population [9][10]. Historical definitions
were equally loose: a Roman *civitas*, a medieval *burg*, a Chinese *cheng*, or
an Islamic *misr* denoted a status as much as a size. A simulation should
therefore avoid the label and track population, density, and the function set
(market, administration, craft, religion, defense, port) [5][10]. See also
governance notes for how administrative status is assigned.

## 2. Size distributions and city systems

### 2.1 Rank-size (Zipf)

Sort a country's or region's settlements by population descending. In large,
mature systems the nth settlement has population roughly P1/n (slope ≈ 1 on a
log-log plot) [7]. Deviations:

- **Primate / king effect**: one city far above the line (Bangkok, Cairo,
  Colombo) [6][7].
- **Convex/concave deviations** at the top (fewer giants than Zipf predicts)
  or bottom (more small places) [7].
- **Small samples** (a few cities) give noisy, non-Zipf curves.
- **Gibrat's law**: a city's growth rate is independent of its size, which
  preserves the rank-size shape over time; new cities enter at the bottom [14].

For a simulation, a Zipf generator with slope 0.9-1.1 plus an occasional
primate city is a credible default; exact fits are not required [7]. Growth can
be modelled as proportional (Gibrat) with occasional shocks [14].

### 2.2 Central place theory (Christaller, 1933)

Settlements are "central places" supplying goods and services to a hinterland.
Two parameters [5][15]:

- **Threshold**: minimum market (population or income) needed to offer a good.
- **Range**: maximum distance consumers will travel for it.

Low-order goods (bread, salt, basic tools) have low threshold and short range;
high-order goods (jewellery, specialist surgery, courts, universities) have high
threshold and long range. The consequence is a **nested hierarchy** of levels,
each level fewer and farther apart, with hexagonal market areas. Three nesting
constants [5]:

| Constant | Principle | Meaning |
|---|---|---|
| K = 3 | Marketing | minimize consumer travel; each higher centre takes 1/3 of each of 6 neighbours |
| K = 4 | Transport | minimize road length; centres align on routes |
| K = 7 | Administrative | no split territories; clean nesting |

Christaller assumed flat, homogeneous, isotropic space with uniform population
and perfect competition; real terrain, history and transport technology distort
the lattice, but the hierarchy itself is robust [5]. Bid-rent / von Thünen
sorting (§1.3) overlays the lattice: land value falls with distance from the
centre, so intensive uses (market gardens, housing) sit near the core and
extensive uses (pasture, forest) at the edge [16].

### 2.3 Primate cities and urban primacy

A primate city is at least twice the size of the second city and dominates
economically, culturally and politically [6]. Urban primacy (share of national
population in the largest city) is high in many developing and small states
[6]. Examples [6]:

| Country | Primate | Pop. | 2nd city | Pop. | Ratio |
|---|---|---|---|---|---|
| Thailand | Bangkok | 16.3M | Chiang Mai | 1.2M | 13.4 |
| Sri Lanka | Colombo | 5.6M | Kandy | 0.13M | 43.1 |
| Liberia | Monrovia | 1.1M | Ganta | 0.04M | 26.8 |
| Turkey | Istanbul | 15.6M | Ankara | 5.2M | 3.0 |
| Egypt | Cairo | 22.2M | Alexandria | 6.1M | 3.6 |
| Nigeria | Lagos | 16.6M | Kano | 4.5M | 3.7 |

Primacy is not a development stage: the US has never had a national primate city
(NYC ~19M metro vs LA ~13M), and India does not (Delhi, Mumbai, Kolkata
comparable) [6]. Primacy tends to arise where one city concentrates
administration + trade + religion in a small or centralized polity, or where
colonial ports became national hubs [6].

### 2.4 City systems as networks

A city system is not a set of independent places; it is a **network** of
specialized nodes linked by trade, administration and information [5][6][13]:

- **Hinterland / market area**: the rural territory a city draws food and
  tribute from.
- **Port / entrepôt**: city at a break-of-bulk point (river mouth, mountain
  pass, caravan terminus, harbour). Ports often become the largest city even
  when the political capital sits elsewhere.
- **Administrative capital**: city whose function is rule; often co-located with
  trade, sometimes not (Washington, Dodoma, Ankara, Brasília).
- **Religious centre**: pilgrimage and temple economy can sustain a city
  independent of trade (Mecca, Jerusalem, Varanasi, Lhasa, Rome).
- **Garrison / fortress city**: defense and control of a frontier or route
  (Constantinople, Antwerp's citadel, frontier *presidios*).
- **Resource / mining town**: exists because of a node (salt, copper, tin,
  iron, stone); persists or vanishes with the resource.
- **University / scholarly centre**: patronage + students can anchor a city
  (Timbuktu, Bologna, Oxford).

A city usually holds several of these roles; losing the dominant one (capital
moved, trade route shifted, mine exhausted, river silted) commonly precedes
decline [5][6].

### 2.5 Agglomeration economies

Cities exist because concentrating people pays [13]:

- **Matching**: thicker labour and product markets raise the quality of
  matches.
- **Sharing**: infrastructure, suppliers and knowledge are shared.
- **Learning**: proximity speeds diffusion of ideas and skills.

These raise productivity with city size (a 10% larger city is a few percent
more productive, estimate) [13]. They are the mechanism behind agglomeration:
once a city crosses a threshold, growth feeds on itself [13].
See economy note on trade and money for how market thickness drives
specialization.

## 3. What cities do

Functions set thresholds. Each function needs a minimum population and a
minimum territory to be viable [5][10]:

| Function | What it needs | Minimum scale |
|---|---|---|
| Periodic market | rural surplus + foot traffic | village (100-500 p) |
| Permanent market / bazaar | daily trade volume | small town (1,000-3,000 p) |
| Craft specialist (smith, potter) | enough customers for full-time work | village-town |
| Full-time merchant / financier | long-distance trade | town (5,000+) |
| Court / administration | territory to govern + tax base | town-city |
| Temple with full-time clergy | surplus + pilgrimage | village-city |
| Garrison | frontier or control need | any size |
| University / scholarly centre | patronage + students | city |
| Major port / arsenal | capital investment + hinterland | city |
| Capital / royal residence | political decision (status) | any size (often elevated) |

Cities are also **information and decision hubs**: news, prices, laws and
religions concentrate where people concentrate [5]. This is why capitals are
often the largest city even when trade would place it elsewhere [6].

## 4. How big a city can get

### 4.1 Pre-industrial ceilings (~1-2 million)

Before cheap transport and mechanized agriculture, the largest cities reached
roughly 1-2 million and no more [2][3]:

| City | Peak (approx.) | Era | Notes |
|---|---|---|---|
| Uruk | 40,000-80,000 | 4th mill. BCE | first city, irrigation + temple [3] |
| Rome | ~1M | 1st-2nd c. CE | grain dole (annona), aqueducts |
| Chang'an (Xi'an) | ~800k-1M | 7th-8th c. | canal grain transport |
| Baghdad | ~1.0-1.2M | 9th-10th c. | Tigris, canal network |
| Kaifeng | ~1.0-1.2M | 11th c. | Grand Canal |
| Hangzhou | ~1.0M | 13th c. | rice bowl of Song |
| Constantinople | ~400k-500k | 12th-15th c. | (estimate) [3] |
| Beijing | ~1M | 15th-18th c. | [2] |
| Tenochtitlan | 200k-400k | 16th c. | lake city, chinampas; [3] gives 200k-400k |
| Edo (Tokyo) | ~1M | 18th c. | sankin-kotai, rice |
| London | ~1M | early 19th c. (~1810) | first to 2M (~1850) |
| New York | first to 10M | 20th c. (1930s) | rail + immigration |

All pre-19th-century figures are **estimates** and contested between sources
(Chandler, Modelski, Morris) [2][3].

### 4.2 What limits size

1. **Food transport.** A pre-industrial city eats ~0.5-1 t of grain per person
   per year; a city of 1M needs ~0.5-1M t/yr of grain, which must arrive by
   river, canal or sea (muscle cartage is too costly beyond ~30-50 km)
   (estimate; see `economy/agriculture.md` §3.4 for the per-capita grain figure).
2. **Water.** Walking-distance water carriers or aqueducts set a ceiling; Rome's
   aqueducts delivered ~1 m³/s, enough for ~1M at modest per-capita use
   (estimate).
3. **Sanitation / disease.** Densities above ~200-400 p/ha without sewers
   produce typhoid, cholera and plague; cities of this size were demographic
   sinks (deaths > births) sustained by in-migration [1][4] (estimate; see
   `population-dynamics.md` §10).
4. **Fuel (wood/charcoal).** A large city deforests its hinterland; coal and
   later coke lifted this ceiling.
5. **Administration and coercion.** Feeding a million non-farmers requires a
   tax/tribute system capable of moving grain across hundreds of km.
6. **Building material and fire.** Dense timber cities burn; stone/brick and
   firebreaks are needed for large size.

**Rule of thumb:** a pre-industrial city without river/canal/sea access and
without aqueducts rarely exceeds ~50,000-100,000; with water transport and
grain supply it can reach ~1M [2][3][5].

### 4.3 Density ceilings in practice

- **Ancient Rome** (within the walls, ~14 km²) at an estimated ~0.5-1M
  ≈ 350-700 p/ha averaged, with district variation (estimate; contested; above
  the 200-400 p/ha core rule of thumb, which is why it is flagged).
- **Tenochtitlan** (~13 km², population 200k-400k) ≈ 150-300 p/ha
  (estimate).
- **Angkor** was vast in area (~1000 km² of settlement) but very low density;
  "city" here means a dispersed, water-managed landscape, not a dense core
  (estimate) [3].
- **Teotihuacan** (~20 km², ~100k-200k) ≈ 50-100 p/ha averaged, with a
  dense ceremonial core (estimate) [3].
- **Cahokia** (Mississippian, ~10th-14th c.) reached ~10k-20k over a large
  earthwork landscape ("peak commonly cited 15,000-20,000", matching
  `settlement-siting.md`; [3] lists 10,200-15,300 or up to 25,000); "city" here
  is a ceremonial/administrative centre, not a dense core (estimate) [3].
- **Medieval European cities** typically 50-150 p/ha; their walls set the
  hard edge [4] (estimate).

### 4.4 Megacities and conurbations (modern)

Rail, steamship, piped water and sewers lifted the ceiling; London first 2M
(~1850), New York first 10M (1930s) [2][1]. Today megacities (10M+) and
conurbations (contiguous urban regions) appear; density can fall as transport
improves, so "city" becomes a metropolitan area rather than a single core
[1][4][11]. A simulation targeting pre-industrial or ancient eras should cap
single settlements at ~1-2M and treat anything larger as a multi-node
conurbation.

## 5. Growth and decline of towns

### 5.1 Growth drivers

- **Agricultural surplus growth** raises carrying capacity and frees labour.
- **Trade-route position** (port, pass, junction) concentrates merchants.
- **Administrative promotion** (new capital, new province) imports officials
  and garrisons.
- **Religious centrality** (pilgrimage, temple) generates service demand.
- **Migration** from rural areas and from declining smaller towns.
- **Agglomeration economies**: more people → more specialists → cheaper goods
  → more people [5][13].

### 5.2 Decline drivers

- **Disease** (plague, cholera, malaria in lowlands) can halve a city in a
  decade.
- **War and sack** (destruction of walls, population, trade).
- **Loss of function**: capital moved, trade route shifted, mine exhausted,
  river silted, port stranded.
- **Famine / supply failure** when hinterland is exhausted or transport breaks.
- **Political fragmentation** ending the peace that let trade flow.
- **Substitution**: a new, better-located city (Constantinople vs Rome;
  Edo vs Kyoto; Lagos vs older ports) absorbs the old one's role.
- **Disease environment**: malarial or unhealthy lowlands can depopulate a site
  despite good situation.

### 5.3 City life cycles (typical, estimate)

- **Foundation**: market town or fortress at a resource/transport node.
- **Expansion**: walls extended, suburbs (faubourgs) appear, population
  5k-50k.
- **Maturity**: 50k-200k, full function set, elite institutions.
- **Stagnation or decline**: if no new function arrives; many medieval cities
  stayed at 5k-20k for centuries.
- **Collapse**: population falls 50-90% after plague/war; recovery takes 1-3
  generations if the function survives.

### 5.4 Growth models (for simulation)

- **Gibrat / proportional growth**: growth rate independent of size; preserves
  rank-size shape [14].
- **Preferential attachment**: new migrants and trade flow to larger cities,
  reinforcing primacy [13][14] (estimate).
- **Threshold crossing**: a city gains a function when its population (or its
  hinterland's) crosses the threshold and the range is reachable; loses it
  when population or access falls [5].

## 6. Slice through the ages

### Prehistory (before ~3000 BCE)
- Settlements are villages and proto-cities of 1,000-10,000 (Çatalhöyük,
  Jericho, 'Ain Ghazal, early Uruk) [3].
- Size limited by storage, water and walking; most people in small hamlets.
- First "cities" (Uruk ~40,000-80,000 by 3000 BCE) appear with irrigation,
  writing and temple/palace institutions [3].
- Çatalhöyük (~1,000-10,000, 7th-6th mill. BCE) was a dense, wall-to-wall
  agglomeration without streets (estimate) [3].
- Caral (Peru, ~3rd mill. BCE) shows early American urbanism with monumental
  architecture [3] (estimate).

### Ancient (3000 BCE - 500 CE)
- Irrigation and river transport let cities reach 50k-500k (Memphis, Thebes,
  Babylon, Pataliputra, Chang'an, Alexandria, Rome) [2][3].
- Rome ~1M is the first (contested) million-city [2].
- Indus cities (Harappa ~35k, Mohenjo-daro ~41k in [3]) were planned,
  gridded and had drainage; large but not giant [3] (estimate).
- Urban share rises in the 1st millennium BCE but stays a minority [1].
- Low-density cases exist: some "cities" are ceremonial/landscape centres
  rather than dense cores [3].

### Medieval (500-1500 CE)
- Constantinople, Baghdad, Kaifeng, Hangzhou, Cairo reach ~0.5-1.5M [2].
- European cities are small (most 5k-20k; Paris/London ~50-100k by 1300)
  but dense; walls and charters matter [3] (estimate).
- Islamic, Indian, Chinese and African systems develop independently; not
  only Mediterranean/European cities count [2][3].
- Angkor (12th-13th c.) was a vast, low-density, water-managed landscape
  [3].
- Timbuktu and Jenne-Jeno (West Africa) were trade and craft centres of
  tens of thousands [3] (estimate).

### Early modern (1500-1800)
- Beijing ~1M; Edo ~1M; London grows to ~1M by ~1810 [2].
- American cities (Tenochtitlan 200k-400k, Cuzco ~45k in [3] with other
  estimates up to ~100k, Teotihuacan earlier) are large by contemporary
  European standards [3] (estimate).
- Colonial port cities (Lima, Mexico City, Goa, Batavia) become primate
  hubs [6].
- Ayutthaya (Thailand, 14th-18th c.) was a major Southeast Asian capital
  and trade centre [3] (estimate).

### Industrial / modern (1800-present)
- Rail, steamship, piped water and sewers lift the ceiling; London first 2M
  (~1850), New York first 10M (1930s) [2][1].
- Urban share 15% (1900) → >50% (2007) → ~77% (developing) / ~96%
  (developed) (2050) [1].
- Megacities (10M+) and conurbations appear; density can fall as transport
  improves [1][4][11].

## 7. Regional gamut (not only Europe/Mediterranean)

- **Africa**: primate cities dominate (Cairo, Lagos, Kinshasa, Nairobi);
  many pre-colonial cities were large (Timbuktu, Great Zimbabwe, Mbanza Kongo,
  Jenne-Jeno ~50k) and trade-based [6][3]. Urbanization fast since 1950 [1].
  Great Zimbabwe (~10k-20k, 11th-15th c.) was a stone-built royal centre
  (estimate) [3]. Mbanza Kongo (Kongo kingdom capital) was a large
  settlement with European visitors' estimates of ~100k (contested) [3].
- **Americas**: Mesoamerican cities (Tenochtitlan 200k-400k, Teotihuacan
  ~100k-200k) and Andean (Cuzco ~45k in [3], other estimates up to ~100k)
  were large, dense and planned; North American cities were small until the
  19th century, except ceremonial centres (Cahokia) [3] (estimate). Caral and
  other Andean centres show early urbanism [3].
- **Asia**: the largest cities in history were Asian (Chang'an, Kaifeng,
  Hangzhou, Beijing, Edo, Dhaka, Calcutta) [2][3]. Dense rice-based urbanism
  supported high populations [3]. Indus cities were planned; Angkor was a
  low-density water city.
- **Europe**: Mediterranean cities first; northwest European cities grew with
  Atlantic trade and industry [2][1]. Medieval European cities were small but
  dense and walled.
- **Oceania**: settlement was village-scale and dispersed (Maori *pa*, Hawaiian
  *ahupua'a* communities); no large pre-contact cities; urbanization came with
  colonization [3] (estimate). Maori *pa* were fortified hilltop settlements of
  hundreds [3] (estimate).

## 8. What matters for a simulation

### 8.1 Mechanisms worth modelling

1. **Settlement as a population + function bundle.** Track population, density
   (→ area), and a set of functions (market, administration, craft, religion,
   defense, port). Size class follows from these, not from a label [5][8][10].
2. **Thresholds and ranges** (central place). A settlement gains a function
   when its population (or its hinterland's) crosses the threshold and the range
   is reachable; loses it when population or access falls [5].
3. **Food balance.** A settlement is a net food importer above a threshold
   (town+). Its maximum size is set by grain transport capacity (river/canal/sea
   vs muscle) [1][5].
4. **Rank-size generation.** Draw settlement sizes from a Zipf-like
   distribution (slope ~1) over a region, with an occasional primate city
   [6][7]; grow proportionally (Gibrat) [14].
5. **Spatial placement.** Place settlements at transport nodes (river crossing,
   port, pass, junction) and at resource points; larger ones farther apart
   (central place spacing) [5].
6. **Growth/decline as function of surplus, access, disease, war.** Towns
   grow when surplus and access rise; decline when disease, war, or loss of
   function hits [1][5].
7. **Density → area → land use.** Convert population to built area via
   density bands; enforce a pre-industrial density ceiling (~200-400 p/ha core)
   [4]; sort uses by bid-rent [16].
8. **Demographic sink.** Large pre-industrial cities have deaths > births;
   sustain them by in-migration from the hinterland [1][4] (estimate; see
   `population-dynamics.md` §10).
9. **Urban share as equilibrium.** Pre-industrial urban share = f(surplus,
   transport); rises slowly until the industrial break [1].
10. **Primate city formation.** In small/centralized polities, one city
    absorbs administration + trade + religion and becomes primate [6].
11. **Agglomeration feedback.** Larger cities are more productive and attract
    more migrants; model as a mild positive feedback [13].
12. **Low-density / ceremonial cities.** Not every "city" is a dense core;
    track density and function separately so Angkor-like landscapes are possible
    [3].

### 8.2 What to simplify

- Use **population bands** (§1.1) instead of exact census categories.
- Use a **small set of functions** (market, admin, craft, religion, defense,
  port) with threshold populations, not detailed occupational structure.
- Model **density as a band** (village 5-30, town 50-200, city core 200-400
  p/ha) [4].
- Model **food supply** as grain tonnes per year into the settlement, not
  individual farms.
- Model **rank-size** as a Zipf draw with slope ~1, not exact fits [7].
- Model **decline** as a probability triggered by disease/war/function-loss,
  not detailed epidemiology.
- Model **growth** as proportional (Gibrat) plus threshold crossings [14].

### 8.3 What to ignore (for this purpose)

- Exact legal city definitions and census categories [8][10].
- Detailed street plans, building heights, floor-area ratios [4].
- Modern zoning, suburbs, and automobile-era sprawl (unless simulating
  industrial/modern) [1][4].
- Precise historical city population figures (they are estimates) [2][3].
- Exact central-place geometry (hexagons); use spacing rules of thumb [5].
- Magic (vision §10: a configuration layer, not a hard-coded exception).

### 8.4 Concrete numbers / priors

- Hamlet 10-100; village 100-1,000; small town 1,000-5,000; town 5,000-20,000;
  city 20,000-100,000; large city 100,000-1,000,000; metropolis 1M-10M;
  megacity 10M+ [8][9][10][11][12].
- Density: village 5-30 p/ha; town core 50-200; city core 200-400 p/ha [4].
- Pre-industrial density ceiling ~200-400 p/ha core [4] (estimate).
- Pre-industrial city ceiling ~1-2M; without water transport ~50k-100k
  [2][3][5].
- Urban share: pre-industrial <10-15%; 1900 15%; 2007 >50%; 2050 ~77%
  (developing) / ~96% (developed) [1].
- England & Wales 1801 17% → 1891 54% (cities >20k) [1].
- Zipf slope for city sizes ≈ 1 in large systems [7].
- Primate ratio threshold: largest ≥ 2× second city [6].
- Grain need: ~0.5-1 t/person/year (see `economy/agriculture.md` §3.4).
- Large pre-industrial cities: demographic sink (deaths > births) [1][4]
  (estimate).
- Settlement spacing: villages 3-8 km apart; towns 10-30 km; cities 50-150 km;
  large cities 100-300 km (central place, estimate) [5]; the same spacing
  priors and the site/situation siting rules are in `settlement-siting.md` §6
  and §9.
- Shinjuku density ~192 p/ha (modern dense case) [4].
- Uruk first city ~40k-80k by 3000 BCE [3].
- Tenochtitlan ~200k-400k [3]; Cahokia ~10k-20k (peak commonly 15k-20k) [3].

### 8.5 Suggested simulation parameters (starting values)

- **City growth rate**: proportional to size (Gibrat), with a small
  agglomeration bonus for cities above ~50k [13][14] (estimate).
- **Threshold crossings**: check each settlement each step; add/remove functions
  when population or hinterland crosses threshold [5].
- **Food import**: a settlement above ~5k population is a net food importer;
  cap size by grain transport capacity [1][5].
- **Density cap**: enforce 200-400 p/ha core in pre-industrial eras; allow
  lower density (suburbanization) only with mechanized transport [4].

## 9. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:

- `settlement-hierarchy-and-thresholds.md` — size bands, density, area per
  person, legal definitions.
- `rank-size-and-city-systems.md` — Zipf, Gibrat, central place theory,
  primate cities, network roles, agglomeration.
- `city-functions.md` — markets, administration, craft, religion, defense and
  their thresholds.
- `city-growth-and-decline.md` — agglomeration, migration, disease, war,
  deurbanization, life cycles.
- `urbanization-rates.md` — urban share by era and region.
- `historical-city-populations.md` — largest cities by era with estimates
  and sources.
- `urban-limits.md` — food, water, sanitation, fuel ceilings.
- `low-density-cities.md` — Angkor, Teotihuacan, ceremonial centres.

## 10. Evidence caveats

Ancient and medieval city population figures are estimates contested between
sources (Chandler, Modelski, Morris) by factors of 2 or more [2][3]. Density
figures are derived from area estimates and population estimates, both
uncertain [4]. Urban share before 1800 is inferred, not measured [1]. Treat
all as priors and orders of magnitude. See population-dynamics note for
demographic uncertainty.