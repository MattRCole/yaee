# State formation

> Research note, not a specification. How political units form, grow, fragment and
> collapse - bands, chiefdoms, city-states, kingdoms, empires - with numbers and
> sources, so a world simulation can pick mechanisms that produce believable
> polities of believable size and duration. Figures tagged `(estimate)` or
> `(contested)` are not direct measurements. Sources are keyed in
> `state-formation-sources.md`; a bracketed number such as `[12]` refers to that
> entry.

Related notes in this category:
[`tax-and-administration.md`](tax-and-administration.md) (extraction and
administration), [`legitimacy-and-succession.md`](legitimacy-and-succession.md)
(rulers, ritual, succession), [`law-and-justice.md`](law-and-justice.md)
(courts and punishment).

Units: people; km²; years (use years and centuries); percent of harvest/GDP/
territory; km for reach. Tags `[1]`-`[58]` refer to the annotated source list.

## 0. Summary

1. **Polity level is a scaling ladder, not a label.** Band -> tribe -> chiefdom
   (simple/complex) -> state -> empire, with geometric means ~5,176 / 25,628 /
   177,106 / 713,318 / 1,599,611 people and ~1,643 / 1,754 / 6,004 / 13,094 /
   14,432 km² [6]. Each step up roughly quadruples population; area grows
   more slowly (from ~1.6k to ~14k km²), so density rises with each level
   [6].
2. **Primary states are rare and circumscribed.** About ten developed
   independently, in river valleys, highlands, or islands where migration was
   blocked [1][5][2]. Most later states formed by emulation, conquest, or
   federation [1].
3. **Coercion needs circumscription.** Warfare produces subjugation only where
   land is limited by geography or by rival societies; otherwise populations
   flee and no state forms [2].
4. **War makes states, but not alone.** Tilly's loop - war -> extraction ->
   bureaucracy -> more war capacity - is strong in early modern Europe and
   China's Warring States, weaker in Africa and Latin America [4][1].
5. **Ideology turns extraction into obligation.** Divine kingship, temple
   economies, theatre states, nationalism; the consent leg of legitimacy [1][29].
6. **Trade is an alternative path.** West African empires, Italian city-states,
   and Latin American states rose on commerce rather than on circumscribed
   valleys, but trade-made states are often territorially weaker [1][16][27].
7. **Cohesion decays.** Asabiyya / legitimacy erodes with luxury, paid
   soldiers, and succession; when it falls below a threshold the polity
   fragments or is conquered [12][13].
8. **Lifespans are stochastic.** Median state lifespan ~210-320 years depending on dataset; risk
   rises steeply over the first ~200 years then plateaus; mega-empires
   (>1M km²) average ~155 years; constant annual risk ~0.5-1.2%/yr for large
   polities [7][8][9][10].
9. **Fragmentation is normal.** Median premodern state spent most of its
   existence as fragments; succession crises are the usual trigger [7][1].
10. **Extraction is small.** Premodern states rarely took more than ~5% of
    GDP; tax capacity rose with legibility, transport, and credit [24][8].

## The problem

A simulation that only places "a lord in a castle" has skipped the question this
note exists to answer: why did a monarchy take hold there, why a castle, why that
lord. State formation is the mechanism by which a group with no central authority
becomes a group with one, and by which that authority then grows, stalls,
fragments or dies. The same starting conditions (population, land, neighbours,
technology) produce very different polities depending on which mechanisms
dominate, so the mechanisms matter more than the labels.

The useful quantities for a simulation are:

- **Polity type / level**: band, tribe, chiefdom (simple/complex), state, empire.
- **Population** of the polity and its capital.
- **Territory** (km²) and its shape (contiguous, archipelago, circumscribed).
- **Centralization**: how much of coercion, extraction and justice runs through
  the centre vs. local elites.
- **Extractive capacity**: share of output the centre can take (tax/tribute).
- **Reach**: how far an order travels in a day (see transport note).
- **Lifespan**: years from formation to termination or major reorganization.
- **Cohesion**: the glue (kinship, ideology, fear, payoff) that holds it
  together; when it thins, the polity thins.
- **Settlement hierarchy**: number of levels from hamlet to capital; at least
  four for a state [1][5].
- **Legibility**: what the centre can measure (census, cadastre, records)
  [8][53].

## Polity ladder

Service's classic ladder [1][14], with the scaling numbers from a
cross-cultural study of ~1,100 traditional societies [6]. Hamilton's levels are
jurisdictional-hierarchy levels (ω = 1..5), not ethnographic polity types; the
mapping below is this note's working approximation and should be treated as an
order-of-magnitude prior, not a classification [6].

| Level | Typical population | Typical territory | Governance | Example |
|-------|--------------------|-------------------|------------|---------|
| Band | 20-100 (rarely 500) | camp range, km²-100s km² | egalitarian, kin-based, no permanent leader | Ju/'hoansi, Aboriginal Australians |
| Tribe | 1,000-5,000 | 100s-1,000s km² | big man / council, age grades, segmentary lineage | Haudenosaunee (Iroquois, pre-1600), Nuer |
| Simple chiefdom | ~5,000-25,000 | ~1,600-1,800 km² | hereditary chief, 2-3 settlement levels, tribute | Trobriand chiefdoms, Hawaiian (early) |
| Complex chiefdom | ~25,000-177,000 | ~1,800-6,000 km² | paramount chief, 3+ levels, craft specialists | Hawaiian (contact), Coosa, Cahokia |
| Early state | ~177,000-713,000 | ~6,000-13,000 km² | stratified, bureaucracy, 4+ settlement levels | Monte Albán, Uruk, Erlitou |
| Large state / empire | ~1.6M+ | ~14,000 km²+ | specialized administration, armies, taxation | Rome, Han, Ming, Inca |

Geometric means and 95% confidence limits from the cross-cultural scaling study
[6]: ω=1 (stateless/tribal) pop 5,176 (CL 3,863-6,935), area 1,643 km²
(CL 1,351-1,997); ω=2 (simple chiefdom) pop 25,628 (CL 18,866-34,813),
area 1,754 km² (CL 1,396-2,204); ω=3 (complex chiefdom/early state) pop
177,106 (CL 122,230-256,620), area 6,004 km² (CL 4,270-8,441); ω=4
(state) pop 713,318 (CL 453,540-1,121,893), area 13,094 km² (CL 8,591-19,959);
ω=5 (large state/empire) pop 1,599,611 (CL 408,630-6,261,798), area
14,432 km² (CL 3,829-54,394). Each step up roughly quadruples population and
doubles geographic range (and thus doubles density) [6].

The key transition points that matter for a simulation:

- **Band -> tribe**: needs more than ~1,000 people sharing a territory and a
  reason to coordinate (warfare, ritual, resource).
- **Tribe -> chiefdom**: a chief who can mobilize labour; population usually
  5,000-30,000; chiefdoms are "intermediate-level polities" bridging village
  polities and states [14].
- **Chiefdom -> state**: at least four levels of settlement hierarchy (capital,
  cities, villages, hamlets) and a bureaucracy [1][5]; population typically
  hundreds of thousands.
- **State -> empire**: conquest, federation, or dynastic union of multiple
  states/peoples; size jumps to millions of people and millions of km².
- **State -> confederation**: voluntary union of states under a common council
  or diet, without full centralization (Haudenosaunee, Swiss, Dutch Republic)
  [44][57].

## Master table: mechanisms

| Mechanism | Core claim | Where it bites | Representative source |
|-----------|------------|----------------|----------------------|
| Coercion / conquest | One group subjugates others by force; state is the conqueror's apparatus | Circumscribed valleys, war-prone regions | [2][4] |
| Voluntary bargaining | Groups merge to gain shared benefits (irrigation, defence, trade) | Arid irrigation zones, trade nodes | [1][3] |
| Irrigation / hydraulic | Large water works need central management; state grows from that need | Mesopotamia, Egypt, China (contested) | [3] |
| Ideology / religion | Shared belief legitimizes hierarchy and makes extraction acceptable | Egypt, Inca, Southeast Asian "theatre states" | [1][29] |
| Trade / commerce | Control of trade routes and markets funds state capacity | West Africa, Italian city-states, Latin America | [1][16] |
| Warfare (bellicist) | War makes states: rulers tax to fight, build bureaucracy to collect | Early modern Europe, China Warring States | [4][1] |
| Geography / circumscription | Barriers prevent escape, so war produces subjugation instead of flight | Nile, Tigris-Euphrates, Indus, Valley of Mexico, Andes, Hawaii | [2] |
| Technology | Bronze/iron, writing, money, roads change what a centre can control | Everywhere, era-dependent | [1] |
| Demography | Population pressure on fixed land raises conflict and stratification | Circumscribed regions | [2][26] |
| Bureaucracy / information | Records, officials, writing, and standard measures raise extraction and reach | Literate states; Roman Egypt; Mughal India; Qing China | [1][52][53] |
| Pastoralism / nomadism | Mobile, hard-to-tax peoples; steppe empires form fast and rule settled peoples | Eurasian steppe, Sahel, Arabia | [1][50] |
| Maritime networks | Thalassocracies and port cities control trade and project power by sea | Mediterranean, Indian Ocean, Southeast Asia, Polynesia | [1][16] |
| Disease and demography | Epidemics collapse or reshape states; virgin-soil epidemics enable conquest | Americas after 1492, Rome in the 3rd c. | [54] |
| Climate and environment | Drought, flood, and cooling act as triggers on weakened structures | Late Bronze Age collapse, Maya collapse | [51][54] |
| Frontier and colonization | Settler states and imperial peripheries form under different incentives than cores | Americas, Africa, Oceania, Siberia | [1] |
| Federation / confederation | Voluntary union of polities under a common council without full centralization | Haudenosaunee, Swiss, Dutch Republic, EU | [44][57] |

## Slice through the ages

### Prehistory (before writing, to ~3000 BCE)

States do not exist yet; the ladder runs band -> tribe -> (proto-)chiefdom.
Storage of surplus makes hierarchy possible: whoever controls the store controls
labour (see `../economy/surplus-and-storage.md`). The first supra-household control of food
appears with clustered pits and large granaries [2].

- **Band societies**: 20-50 people, egalitarian, no permanent leader; mobility
  is the safety valve - if a leader pushes too hard, people leave [1].
- **Tribes**: 1,000-5,000 people; kinship (lineages, clans) is the glue;
  "big men" lead by persuasion and generosity, not coercion, and can be
  abandoned [1].
- **Proto-chiefdoms** (e.g. Mississippian precursors, Polynesian): hereditary
  rank, tribute in food and labour, monuments as prestige projects. The
  Northwest Coast potlatch chiefdoms converted stored surplus into status [2].
  Mississippian mound centres (from ~1000 CE, but roots earlier) show
  chiefdom-level aggregation in the Eastern Woodlands [30][31].
- **Circumscription begins to bite**: in valleys hemmed by mountains or sea,
  population pressure cannot dissipate by migration, so warfare over land starts
  producing subjugation [2].

### Ancient (c. 3000 BCE - 500 CE)

The primary states form in a handful of circumscribed, river-valley or
highland settings [1][5].

| State | Region | Approx. date | Pop (estimate) | Territory (estimate) |
|-------|--------|--------------|----------------|----------------------|
| Susa / Uruk | Mesopotamia | 4000-3000 BCE | 10,000s-100,000s | city-state to regional |
| Hierakonpolis / Egypt | Nile valley | 3500-3100 BCE | 1M+ (later) | ~1M km² (later) |
| Harappa / Indus | Indus valley | 2600-2000 BCE | 1-5M (peak) | ~1.3M km² |
| Erlitou / early China | Yellow River | 1900-1500 BCE | 100,000s | regional |
| Monte Albán | Oaxaca valley | 300 BCE-200 CE | 10,000s-25,000 | ~2,500 km² (valley) |
| Teotihuacan | Basin of Mexico | 100 BCE-1 CE | 100,000-200,000 [22] | city-state scale |
| Virú | coastal Peru | 200 BCE-200 CE | 10,000s | valley |
| Tiwanaku | Lake Titicaca | 300-600 CE | 10,000s-100,000s | regional highland |
| Maya city-states | Mesoamerica | 250-900 CE | 10,000s-100,000s each | city-state scale [32] |
| Hawaii | Hawaiian islands | settlement c. 800-1200 CE; state formation 15th-18th c. | 110,000-1,000,000 (contact, contested) [20][19] | archipelago |
| Aksum | Horn of Africa | 100-940 CE | 100,000s-1M+ (estimate) | regional [38] |
| Kingdom of Kush | Nubia | 1070 BCE-350 CE | 100,000s | regional [39] |

Primary states (those developing where no state existed before) number about
ten, in Eurasia, the Americas and the Pacific [1][5]. They are minimally defined
as socially stratified, bureaucratically governed societies with at least four
levels of settlement hierarchy [5].

Mechanisms in this era:

- **Coercion in circumscribed settings**: Carneiro's theory - population
  pressure + warfare + barriers to migration -> chiefdoms -> states [2].
- **Irrigation**: large water works in arid zones; the hydraulic hypothesis
  claims the state grew from managing them. Disputed: full-fledged states often
  predate large-scale irrigation, and irrigation management was frequently local
  [3].
- **Ideology**: divine kingship (Egypt, Mesopotamia), temple economies
  (Mesopotamia), the Inca state's religious legitimation of extraction.
- **Grain suitability**: cereal grains (wheat, barley, millet, maize, rice) are
  easy to tax, store and see, which makes state extraction feasible; roots and
  tubers resist it [1][26].
- **Military technology**: bronze and iron metallurgy let larger units control
  larger territories [1].
- **Systems collapse**: the Late Bronze Age collapse (c. 1200-1150 BCE) shows
  how interconnected states (Hittite, Mycenaean, Egyptian, Ugarit) can fail
  together through war, migration, and climate stress [51].
- **Emulation**: Korea and Japan later adopted Chinese state-like institutions
  by learning, not conquest [1].
- **Bellicist state formation in China**: Warring States -> Qin/Han (475-221
  BCE): Qin unified by conquest; the innovation was civil service and
  meritocratic bureaucracy [1]. Chinese dynastic cycles ran ~200-300 years for
  major dynasties [12]; see `legitimacy-and-succession.md` §6.4.
- **Greek city-states**: ~1,500 poleis, most with territory of 25 km² or less
  and few over 500 km²; Hellenic city-state culture lasted ~1,200 years
  (750 BCE-6th c. CE) [15].

### Medieval (c. 500-1450 CE)

State formation outside the river valleys: Europe, East Asia, Africa, the
Americas.

- **Europe (9th-11th c.)**: stable kingdoms formed in Germany, France, Britain;
  three in Scandinavia, three in East Central Europe; 15 kingdoms by c. 1200,
  of which 7 survived to 1648, usually through marriage and heredity, not
  conquest [1]. Kievan Rus' (9th-13th c.) and the Scandinavian kingdoms
  (Viking Age, 8th-11th c.) show state formation by trade, raid, and
  conversion [45][46].
- **Islamic world**: caliphates and sultanates; the Mamluk and Ottoman systems
  fused military slavery with taxation.
- **West Africa**: Ghana (7th-13th c.), Mali (c. 1235-15th c.), Songhai
  (15th-16th c.) rose on trans-Saharan trade in gold and salt, not on
  irrigation or conquest of circumscribed valleys [16][17][18]. Mali at its
  1350 peak controlled ~25M people and an army of 100,000 (including 10,000
  cavalry) (estimate) [16].
- **East Africa**: Aksum (1st-10th c. CE) was a Red Sea trade state with its
  own script and coinage; later states (Ethiopia, Great Zimbabwe) combined
  trade, cattle, and highland geography [38].
- **Southern Africa**: Great Zimbabwe (11th-15th c.) was a regional
  trade-and-cattle state; Zulu (19th c.) later built a highly militarized
  kingdom [40].
- **Mesoamerica**: Aztec Triple Alliance (1428-1521) expanded by conquest and
  tribute; population ~5M at contact (estimate) [37]. Maya city-states (Classic
  and Postclassic) were numerous, competitive, and networked [32].
- **Andes**: Inca (15th-16th c.) expanded from a regional kingdom to an
  empire of ~10M people and ~2M km² in ~100 years, using mit'a labour and
  qullqa storage [21]. Wari and Tiwanaku (6th-10th c.) were earlier
  highland states [1].
- **South and Southeast Asia**: Khmer (9th-15th c.), Majapahit (13th-16th c.),
  and Chola (9th-13th c.) show state formation by irrigation, trade, and
  naval power [48][49][47].
- **Italian city-states**: medieval communes (11th-13th c.) became
  city-states with full sovereignty, then were mostly absorbed by larger
  territorial states by c. 1400 [27].
- **Hawaii**: by contact (1778) the archipelago held 6-8 small kingdoms; three
  polities (O'ahu, Maui, Hawai'i island) had transformed from chiefdom to
  "primitive state" roughly two centuries before contact [19][20]. Population
  at contact estimated 110,000-1,000,000 (contested) [20].
- **Oceania**: Tonga's Tu'i Tonga (from ~950 CE) was a sacred chiefdom with
  regional influence; Polynesian expansion (c. 1025-1290 CE) spread chiefdom
  templates across islands; Maori iwi/hapu organized without a state
  pre-contact [41][42][43].

### Early modern (c. 1450-1800)

- **Europe**: the modern state system is usually dated to the Treaty of
  Westphalia (1648), which established sovereignty; states developed capacity
  for taxation, coercive control and bureaucracy [1]. Tilly: "state-makers"
  taxed to fight, built bureaucracy to collect; war made states [4].
- **Military revolution** (16th c.): gunpowder, standing armies, fortresses
  raised the cost of war and favoured larger units with deeper tax bases [4].
- **Trade vs. war**: Mazzuca argues trade, not war, created Latin American
  states, but weaker ones with dysfunctional territories [1].
- **Colonial empires**: European powers built overseas empires through
  chartered companies and conquest; colonial borders later shaped post-colonial
  states [1].
- **Composite monarchies**: early modern Europe was full of unions of crowns
  under one ruler with separate laws and institutions (Spain, Austria, Britain)
  [58].
- **Southeast Asia**: the "mandala" model - concentric zones of influence
  around a centre, with fuzzy borders; the "theatre state" (Negara) of Bali
  spent wealth on ritual display rather than administration [29].
- **Africa**: Sudanic empires (Mali, Songhai) peaked and fell; Great Zimbabwe
  (11th-15th c.) was a regional trade-and-cattle state in southern Africa.
- **Steppe and nomadic empires**: Mongol (13th c.) and later nomadic
  confederations formed fast, peaked briefly, and fragmented; they injected
  new rulers but rarely stable administration [23][50].

### Modern (c. 1800-present)

- **European state form globalized** via colonialism; post-colonial states
  inherited borders drawn with little regard for ethnicity, producing weaker,
  less legitimate states [1].
- **Herbst**: African states lack the European impetus (external threat of
  conquest) to build strong institutions; many remain "juridical" states with
  weak empirical control [1].
- **State capacity** (tax/GDP) rose from ~5% in most states before 1700 to
  ~9% by 1900 and ~20% by 1950 in OECD countries [24]. Premodern states
  rarely extracted more than 5% of GDP [24].
- **Decolonization** (mid-20th c.) created dozens of new states whose borders
  and institutions were inherited, not chosen [1].
- **Nomadic and settler frontiers** closed; states extended control over
  peripheries that had been autonomous [1].

## Mechanisms in detail

### Coercion and conquest

The state as a protection racket with legitimacy [4]. Tilly's four minimal
activities: war-making (eliminating external rivals), state-making
(eliminating internal rivals), protection (of clients), extraction (funding the
first three) [4]. Conquest theories (Oppenheimer, Ibn Khaldun) hold that a
single city or tribe subjugates others and cements the inequality as
government [1]. Engels/Marx: surplus creates classes; the state protects
property of the surplus-holders [1].

Coercion is necessary but not sufficient: many wars never produced states.
Carneiro adds the missing condition - circumscription [2].

### Voluntary bargaining and social contract

Voluntary theories: groups merge for shared benefit - irrigation, defence,
trade, dispute resolution [1]. Social contract tradition (Hobbes, Locke,
Rousseau) rationalizes this. In practice, voluntary merger is common at the
chiefdom level (alliances of villages) and in federation, but rare for primary
state formation; most "voluntary" mergers are coerced in hindsight or occur
under an external threat [1].

### Irrigation and water control

The hydraulic hypothesis (Wittfogel, 1957): in arid zones, small-scale
irrigation hits limits; population pressure forces merger into larger water
works needing central management, which becomes the state [1][3]. Status:
heavily criticized. Archaeology shows full-fledged states often predate
large-scale irrigation; irrigation management was usually local, not despotic;
authoritarian regimes predate extensive water infrastructure [3]. But water
control did give rulers ideological prestige and fiscal leverage, and large
centrally managed systems played a significant role in some state formations
(e.g. Southwest Arabia, China's Warring States hydro-projects) [3]. Treat
irrigation as a **contributing amplifier**, not a prime mover [3].

### Ideology, religion, legitimation

The state needs consent as well as coercion. Mechanisms:

- **Divine kingship / sacred office**: Egyptian pharaoh, Inca Sapa Inca,
  Hawaiian ali'i nui; the ruler is (or speaks for) the divine, making
  resistance sacrilege.
- **Temple economies**: Mesopotamian and Andean temples stored and
  redistributed surplus, justifying priesthood and hierarchy.
- **Theatre state**: Southeast Asian rulers spent wealth on ritual and display
  to attract followers rather than on administration; legitimacy through
  magnificence [29].
- **Nationalism**: in modern states, shared identity raises willingness to pay
  taxes and fight [1].
- **Emulation**: Korea and Japan adopted Chinese state-like institutions by
  learning, not conquest [1].

Ideology is what turns extraction into obligation and makes a polity survive
leaders.

### Trade and commerce

Trade nodes (ports, oases, river confluences) generate surplus that funds
specialists and soldiers; control of trade routes is a path to statehood [1].

- West Africa: Ghana, Mali, Songhai rose as intermediaries in trans-Saharan
  gold-salt trade; Mali at its 1350 peak controlled ~25M people and an army of
  100,000 (including 10,000 cavalry) (estimate) [16].
- Italian city-states: trade wealth funded communes that became republics;
  most were absorbed by larger states by c. 1400 because they could not match
  the military depth of territorial monarchies [27].
- Mazzuca (Latin America): trade created states but weaker ones, because rush
  to global commerce produced dysfunctional territories [1].
- Maritime trade states: Venice, the Hansa, Srivijaya, Majapahit, and the
  Swahili city-states controlled choke points and taxed transit [16][49].

### Warfare

The bellicist theory (Tilly): the modern state won the competition among
organizational forms because it could field mass armies funded by taxation;
"war made the state and the state made war" [4]. Evidence is strong for early
modern Europe and China's Warring States; weaker for Latin America and Africa
[1]. Critiques: war can destabilize; rulers also competed over policy authority,
not just territory; small states survived; the chronology of military cost
increases does not always match unification [1].

**Circumscription** (Carneiro): warfare produces states only where land is
limited by geography or by rival societies, so losers cannot flee and are
subjugated instead [2]. Uncircumscribed regions (Amazon, eastern North
America) had warfare but no states [2].

**Military technology**: bronze/iron and later gunpowder raised the scale and
cost of war, favouring larger, wealthier units [1].

### Geography and circumscription

Geography is a precondition, not a mechanism. River valleys (Nile,
Tigris-Euphrates, Indus, Yellow River) concentrate population and make
irrigation and taxation feasible; mountains, deserts and seas circumscribe;
archipelagos fragment; open plains favour nomadic mobility over state
formation [1][2][3].

- **Circumscribed**: Egypt, Mesopotamia, Indus, Oaxaca valley, Andes, Hawaii.
- **Uncircumscribed / fragmenting**: Amazon, eastern North America, the
  Sahel's open grasslands (states formed on trade nodes, not valleys), steppe
  nomads (mobile, hard to tax).
- **Fragmentation pressures**: archipelagos (Polynesia, Greece), mountainous
  terrain (Greece, Balkans, Caucasus), dense forests.

### Centralization vs. fragmentation

Centralization is a variable, not an endpoint. Drivers of centralization:
external threat, war cost, trade surplus, ideology of sacred kingship,
bureaucratic technology (writing, money, roads). Drivers of fragmentation:
succession crises, overextension, local elite autonomy, ethnic heterogeneity,
weak transport, loss of cohesion.

- **Degree of centralization** can be proxied by tax share of GDP (~5%
  premodern baseline [24]), number of administrative levels, and whether the
  centre can appoint local officials.
- **Decentralized but durable**: the Inca used local lords (curacas) and
  mit'a; the Ottoman millet system; the mandala model of Southeast Asia.
- **Fragmentation is normal**: median state lifespan ~210-320 years
  depending on dataset; many polities spend most of their existence as
  fragments.

### Rise, expansion, collapse

**Rise**: a polity forms when coercion + cohesion + surplus coincide in a
circumscribed or trade-rich setting. Formation is usually decades to a century.

**Expansion**: conquest, federation, marriage (European dynastic unions), or
trade incorporation. Speed varies: Inca expanded from a regional kingdom to a
2M km² empire in ~100 years [21]; Rome took ~500 years to peak; Mongols
conquered the largest contiguous empire (~24M km²) in ~80 years [23].

**Collapse**: termination risk rises steeply over the first ~200 years after
formation, then plateaus; median state lifespan is ~210-320 years depending on
dataset and definition [7][8][9][10]. Mega-empires (>1M km²) are more
fragile, averaging ~155 years [10]. Empires' lifespans are roughly
exponentially distributed with a ~298-year mean (annual risk ~0.34%/yr)
[9]; for large polities the estimated constant annual risk is higher,
~0.5-1.2%/yr with no "old age" effect [10]. Small/new states have higher
infant mortality (~1.1%/yr in first 25 years) [10].

Median time from foundation to peak: ~118-160 years; peak to half-strength:
~41 years; fall faster than rise in 56% of cases [7].

**Collapse mechanisms** (not just shocks):

- **Demographic-structural**: elite overproduction, fiscal crisis, popular
  immiseration; states saturate elite opportunity and collapse after ~2-5
  centuries, with secular cycles of ~200 years observed in Rome, England,
  France, Russia [11][55].
- **Cohesion loss**: Ibn Khaldun's asabiyya - the ruling group settles, grows
  luxurious, replaces kin loyalty with paid soldiers and bureaucrats, and is
  conquered by a harder group from the periphery [12][13].
- **Overextension**: territory outruns transport and communication; local
  elites defect.
- **Succession crisis**: disputed inheritance fragments the polity (common in
  chiefdoms and monarchies).
- **External shock**: invasion, plague, climate; these are triggers, usually
  acting on already-weakened structures [8].
- **Fiscal crisis**: war debt, tax base erosion, inability to pay soldiers
  (mercenaries switch sides).
- **Disease**: virgin-soil epidemics can collapse populations and states;
  the Americas after 1492 are the extreme case [54].

### Cyclical mechanisms

- **Ibn Khaldun**: dynasty rises on asabiyya (tribal solidarity), peaks in
  3-4 generations (~120-160 years), declines as luxury erodes solidarity, is
  replaced by a harder peripheral group [12][13]. Five stages: establishment,
  consolidation, peak, contentment, decline [13].
- **Chinese dynastic cycle**: ~200-300 years; longer than Khaldun's because
  of the Mandate of Heaven ideology and bureaucratic continuity [12][13].
- **Secular cycles (Turchin)**: integrative (~100 yr) and disintegrative
  (~100 yr) phases; total ~200 years; observed in Rome, England, France,
  Russia [11][55].
- **Normal cycle of rise and fall (Chase-Dunn)**: polities oscillate between
  centralization and fragmentation; empires rise and fall repeatedly; upward
  sweeps (new scale becomes norm) are rarer than surges [28].
- **Nomadic conquest cycle**: steppe empires form fast (decades), peak
  briefly, fragment; they inject new rulers but rarely stable administration
  [23][50].

### Bureaucracy, information and legibility

State capacity is information capacity [8][52][53]. Mechanisms:

- **Writing and records**: clay tablets, papyrus, paper, khipu; the centre
  can only tax what it can record [52].
- **Census and cadastre**: measuring people and land; Roman Egypt surveyed
  land "almost to the last square foot" `tax-and-administration.md`; Mughal
  dahsala measured every plot `tax-and-administration.md`.
- **Standardization**: weights, measures, coinage, laws lower transaction and
  monitoring costs [5][53].
- **Officials**: salaried or granted-in-lieu; Qing China ran ~13,000-26,000
  civil officials for ~400M people `tax-and-administration.md`.
- **Communication**: roads, posts, signals; a state cannot audit what it
  cannot reach `../information/transport.md`.

Legibility (Scott) is the precondition: states make populations taxable by
making them legible [53].

### Pastoralism, nomadism and the steppe

Mobile pastoralists are hard to tax and hard to conquer in their own terrain,
but can conquer settled states and rule them as minorities [1][50].

- Steppe empires (Xiongnu, Turkic, Mongol) formed fast from tribal
  confederations, peaked within decades, and fragmented on succession [23][50].
- They often adopted the bureaucracy of conquered peoples (Mongol Yuan in
  China) [23].
- Pastoralism sets a ceiling on state formation in open grasslands; states
  there form on trade nodes, not valleys [1].

### Maritime networks and thalassocracies

Control of sea lanes and ports can fund states without large hinterlands:
Venice, the Hansa, Srivijaya, Majapahit, the Swahili city-states, and the
Polynesian chiefdoms [16][49][42].

- Maritime states are fragmented and network-like; their territory is a
  chain of ports, not a contiguous block.
- Naval power projects force but is expensive; maritime empires often rely
  on chartered companies and indirect rule [1].

### Disease and demography

Demography is both a driver and a constraint [54].

- Population pressure on fixed land raises conflict and stratification [2][26].
- Epidemics can collapse states (Roman 3rd-century plague, Maya collapse,
  Americas after 1492) [54].
- Virgin-soil epidemics enabled conquest by small forces (Cortés, Pizarro)
  [54].
- Recovery from demographic collapse is slow (generations), and can reset
  state formation [54].

### Climate and environment

Climate is a trigger, rarely a sole cause [51][54].

- Drought and cooling stress agriculture; weak states fail, strong states
  adapt or conquer neighbours' land [51].
- The Late Bronze Age collapse and the Maya collapse are cases where climate
  stress combined with war and migration [51][32].

### Frontier, colonization and settler states

Frontiers produce different states than cores [1].

- Settler states (Americas, Oceania, Siberia) often had weak institutions
  early, then strong ones once population and capital accumulated [1].
- Imperial peripheries (Sahel, Central Asia) were governed indirectly
  through local elites [1].
- Colonial borders, drawn without regard to ethnicity, produced weaker,
  less legitimate states [1].

### Federation, confederation and composite polities

Not all large polities are centralized empires [44][57][58].

- **Federation**: Haudenosaunee, Swiss cantons, Dutch Republic, EU - common
  council, shared defence, retained local autonomy [44][57].
- **Composite monarchy**: one ruler, multiple kingdoms with separate laws
  (Spain, Austria, Britain) [58].
- **Hegemonic empire**: core state plus tributary peripheries (Aztec,
  Chinese tributary system) [1][37].

### Settlement hierarchy and urbanism

A state needs at least four levels of settlement (capital, city, village,
hamlet) [1][5][56].

- More levels mean more centralization and extraction capacity [56].
- Urban primacy (one giant capital) vs. distributed cities affects resilience
  and control [56].
- See ../demography/settlement-size-and-urbanism.md.

## Numbers

### Polity size scaling [6]

| Level | Pop (geo-mean) | Pop (95% CL) | Area (geo-mean, km²) | Area (95% CL) |
|-------|----------------|--------------|----------------------|---------------|
| 1 (band/tribe) | 5,176 | 3,863-6,935 | 1,643 | 1,351-1,997 |
| 2 (simple chiefdom) | 25,628 | 18,866-34,813 | 1,754 | 1,396-2,204 |
| 3 (complex chiefdom / early state) | 177,106 | 122,230-256,620 | 6,004 | 4,270-8,441 |
| 4 (state) | 713,318 | 453,540-1,121,893 | 13,094 | 8,591-19,959 |
| 5 (large state / empire) | 1,599,611 | 408,630-6,261,798 | 14,432 | 3,829-54,394 |

### Major empires and states (estimates, contested where noted)

| Polity | Peak people | Peak territory (km²) | Peak date | Lifespan (yrs) |
|--------|-------------|----------------------|-----------|----------------|
| Roman Empire | ~60M | ~5.0M | 2nd c. CE | ~500 (western) / ~1,100 (eastern, 330-1453) |
| Han China | ~60M | ~6.5M (later dynasties) | 1st c. CE | ~400 (Western Han) |
| Byzantine Empire | ~30M (peak earlier) | ~1.0-2.0M | 6th c. CE | ~1,123 (330-1453) [33] |
| Mongol Empire | ~100M (estimate) | ~24M (largest contiguous) | 1279 | ~160 (unified) |
| Ming China | ~100-150M | ~6.5M | 15th c. | ~276 |
| Qing China | ~400M (19th c.) | ~13M (incl. dependencies) | 18th c. | ~268 [35] |
| Mughal Empire | ~100-150M | ~4.0M | 17th c. | ~331 (1526-1857) [34] |
| Ottoman Empire | ~30M | ~5.2M | 17th c. | ~623 |
| Russian Empire | ~170M (1913) | ~22M | 19th c. | ~196 (1721-1917) [36] |
| Inca | ~10M (estimate) | ~2.0M | 1520s | ~100 (expansion) |
| Aztec (Triple Alliance) | ~5M (estimate) | ~200,000 (core) | 1519 | ~93 [37] |
| Mali | ~25M (estimate, contested) | ~1.3M (estimate) | 1350 | ~300 |
| Songhai | ? | ~1.4M (estimate) | 16th c. | ~130 |
| British Empire | ~450M (incl. colonies) | ~35M (peak) | 1920s | ~300 (as empire) |

### Chiefdoms and tribes (estimates)

| Polity | Region | Peak people (estimate) | Notes |
|--------|--------|------------------------|-------|
| Trobriand chiefdoms | Melanesia | ~few thousand | classic simple chiefdom [14] |
| Hawaiian chiefdoms | Hawaii | ~110k-1M at contact (contested) | complex chiefdom -> "primitive state" [19][20] |
| Cahokia | Mississippi valley | ~10,000-20,000 | largest Mississippian centre [31] |
| Coosa | southeastern US | ~few thousand-10,000 | complex chiefdom [1] |
| Tonga (Tu'i Tonga) | Tonga | ~few thousand-10,000 | sacred chiefdom [41] |
| Zulu (pre-state) | southern Africa | ~few thousand | militarized chiefdom -> kingdom [40] |

### City-state small scale [15][27]

| Feature | Value |
|---------|-------|
| Greek poleis total | ~1,500 |
| Typical polis territory | ≤25 km²; few >500 km² |
| Hellenic city-state culture duration | ~1,200 years (750 BCE-6th c. CE) |
| Greek-speaking city-state population (3rd c. CE, estimate) | ~30M |
| Medieval Italian city-states | mostly absorbed by territorial states by c. 1400 |
| Maya city-states | dozens; each 10,000s-100,000s [32] |
| Aztec Triple Alliance core | city-state federation [37] |

### Nomadic empires (estimates)

| Polity | Peak territory (km²) | Peak date | Lifespan (yrs) |
|--------|----------------------|-----------|----------------|
| Xiongnu | ~9M (estimate) | 1st c. BCE | ~300 |
| Turkic khaganates | ~6-10M (estimate) | 6th-8th c. | ~200 |
| Mongol Empire | ~24M | 1279 | ~160 (unified) [23] |
| Timurid | ~4M | 14th c. | ~100 (estimate) |

### Lifespans [7][8][9][10]

| Polity kind | Median life (yrs) | Notes |
|-------------|-------------------|-------|
| Chiefdoms | 244 | Epoch Institute register |
| Tribal confederations | 293 | |
| Empires | 275 (Epoch) / 298 (Ciliberti) | |
| Kingdoms | 210 | |
| Khanates | 103 | |
| City-states | 451 | |
| Nomadic confederations | 200 | |
| All premodern states | median ~320 (Epoch, 342 ended states) [7] / median 210, mean 298 (Ciliberti) [9] | risk rises over first 200 yrs then plateaus [8] |
| Mega-empires (>1M km²) | ~155 mean | more fragile than smaller states [10] |
| All 1,543 polities since 3400 BCE | ~220 mean (exponential) | constant annual risk ~0.5-1.2%/yr for large [10] |

### Tax and extraction

See [`tax-and-administration.md`](tax-and-administration.md) §6 for the full
benchmark table and for Roman, Mauryan, Qing and Ottoman examples. Key numbers
for state formation: premodern states rarely extracted more than ~5% of GDP
before 1700 [24]; OECD states reached ~9% by 1900 and ~20% by 1950 [24]. The
binding constraints are legibility, monitoring cost, transport reach, and
credit [24][25][26].

### Settlement hierarchy thresholds [1][5][56]

| Levels | Polity type | Typical population |
|--------|-------------|-------------------|
| 1-2 | band/tribe | <5,000 |
| 2-3 | chiefdom | 5,000-30,000 |
| 3-4 | complex chiefdom / early state | 30,000-200,000 |
| 4+ | state | 200,000+ |
| 5+ | large state / empire | 1M+ |

## Cross-cultural snapshots

- **Africa (Sudan/Sahel)**: states formed on trade nodes, not irrigation; Ghana/Mali/Songhai were commercial empires with fuzzy borders and tributary peripheries [16][17][18]. Great Zimbabwe (11th-15th c.) was a cattle-and-gold trade state. Aksum (1st-10th c.) was a Red Sea trade state with script and coinage [38]. Zulu (19th c.) built a militarized kingdom [40].
- **Africa (Horn and East)**: Aksum and later Ethiopian states combined trade, Christianity, and highland geography [38]. Kush (Nubia) was an early state and later conquered Egypt (25th Dynasty) [39].
- **Americas**: circumscribed valleys (Oaxaca, Basin of Mexico, Andes coast/highland) produced states; the Amazon and eastern woodlands did not, despite warfare [2]. The Inca built the largest pre-modern storage-and-labour state in ~100 years [21]. Cahokia (Mississippian, c. 1050-1350) was a chiefdom-level aggregation in the Eastern Woodlands [30][31]. Maya city-states were numerous and competitive [32]. Aztec expanded by conquest and tribute [37].
- **Asia**: China's Warring States (475-221 BCE) is the textbook bellicist case; Japan and Korea formed states by emulation of Chinese institutions (400-800 CE) [1]. Southeast Asia's mandala/theatre states were loose, ritual-centred and fuzzy-bordered [29]. Khmer, Majapahit, and Chola show irrigation, trade, and naval paths [48][49][47]. Steppe nomads injected rulers but rarely administration [23][50].
- **Europe**: fragmented into many small states; the modern territorial state won by the 17th-19th c. through war cost + taxation + bureaucracy; marriage and heredity merged crowns more often than conquest [1][4]. Kievan Rus' and Scandinavia show trade/raid/conversion paths [45][46]. Composite monarchies were common [58].
- **Oceania**: Hawaii transformed chiefdoms into "primitive states" ~200 years before contact; Tonga had a sacred chiefdom with regional influence; Polynesian expansion (1025-1290 CE) spread chiefdom templates across islands; Maori organized without a state pre-contact [19][20][41][42][43].

## What matters for a simulation

### Mechanisms worth modeling

1. **A polity level ladder with population/territory scaling**: band -> tribe ->
   chiefdom (simple/complex) -> state -> empire, with the geometric means above
   (~5k / 25k / 177k / 713k / 1.6M people; ~1.6k / 1.8k / 6k / 13k / 14k km²)
   as defaults and log-normal spread [6]. Transitions happen when population and
   surplus cross thresholds, not on a timer.
2. **Circumscription as a geographic check**: warfare produces subjugation only
   where escape is blocked; otherwise populations flee and no state forms [2].
   Tag each region as circumscribed / open.
3. **Coercion loop (Tilly)**: war -> extraction -> bureaucracy -> more war
   capacity; protection racket with legitimacy [4]. Model as: a polity's military
   power ~ f(extraction, population, technology); extraction ~ f(military power,
   legitimacy).
4. **Cohesion as a decaying resource**: asabiyya / legitimacy erodes with
   luxury, paid soldiers, and succession; when it falls below a threshold, the
   polity fragments or is conquered [12][13]. Give each polity a cohesion score
   that decays ~per generation and is renewed by successful war, ideology, or
   redistribution.
5. **Lifespan as a stochastic process**: constant annual risk of termination
   (~0.5-1.2%/yr for large polities; ~1.1%/yr for new states in their first
   25 years; mega-empires average ~155 years) [9][10]. Do not script
   collapses on a schedule; roll risk with modifiers (cohesion,
   overextension, fiscal stress).
6. **Fragmentation on succession**: disputed inheritance splits polities;
   model as a per-succession probability of fission, higher for low cohesion.
7. **Trade vs. war paths**: allow state formation via control of trade nodes
   (West Africa model) as well as via conquest in circumscribed valleys [1][16].
8. **Ideology/legitimation**: a modifier on extraction and cohesion; divine
   kingship, religion, nationalism each raise the ceiling on centralization
   [1][29].
9. **Transport reach**: a centre can only govern what it can reach in a step;
   larger polities need better channels or decentralization
   `../information/transport.md`.
10. **Demographic-structural cycles**: elite overproduction + fiscal crisis
    drive ~200-year secular cycles (integrative ~100 + disintegrative ~100)
    [11][55]. Model as slow-building pressure variables.
11. **Bureaucracy and legibility**: census, cadastre, records, standard
    measures raise tax capacity and reach; model as capabilities that unlock
    higher extraction [53][52].
12. **Pastoralism and nomadism**: mobile peoples are hard to tax and can
    conquer settled states; model as a separate path with fast rise and fast
    fragmentation [50].
13. **Maritime networks**: port chains and thalassocracies; territory as a
    network, not a block [16][49].
14. **Disease and demography**: epidemics as shocks that can collapse or enable
    conquest; recovery takes generations [54].
15. **Climate**: drought/cooling as triggers on weakened structures [51].
16. **Federation and confederation**: voluntary unions without full
    centralization; composite monarchies [44][57][58].

### What to simplify

- Use **a few polity levels** (band, tribe, chiefdom, state, empire) with
  population/territory priors, not exact ethnographic cases.
- Treat **centralization as a 0-1 score** per polity, driven by war/ideology/
  transport, rather than simulating bureaucracies.
- Model **extraction as a percent of harvest/GDP** with regime-specific
  defaults (~5% premodern, higher for empires at peak) [24].
- Model **cohesion decay** as a simple per-generation decrement with renewal
  events (victory, feast, reform).
- Model **collapse** as a stochastic annual risk with modifiers, not a
  deterministic lifecycle.
- Model **irrigation** as a regional productivity + centralization amplifier,
  not a prime mover [3].
- Model **legibility** as a small set of capabilities (census, cadastre,
  standard measures, roads) that unlock higher tax rates.
- Model **settlement hierarchy** as a level count; state requires 4+ [5][56].

### What to ignore

- Exact historical empire borders and rosters of rulers.
- The full debate over voluntary vs. coercive theories; pick mechanisms, not
  schools.
- Modern nation-state features (nationalism as mass phenomenon, juridical
  sovereignty) unless the simulation reaches that era.
- Magic and fantasy (handled as configuration/override layers per vision).
- Precise tax rates by crop and region; use era-level shares.

### Evidence caveat

State-formation theories are contested and mostly inferred from archaeology and
comparative ethnography, not experiments. Circumscription, hydraulic, and
bellicist theories each have supporting and contradicting cases; recent
integrative studies emphasize cross-civilizational interaction [1]. Lifespan
statistics depend on how a "state" and its "end" are defined; the Epoch
Institute register, the cliodynamics dataset, and the marisstella compilation
use different criteria: Epoch gives a median of 320 years for 342 ended
states [7]; Ciliberti gives a mean of 298 years and a median of 210 [9];
marisstella's 1,543 polities since 3400 BCE give a mean of ~220 years [10]. Population and territory figures for ancient empires are
estimates with wide ranges (Mali "25M" and Hawaii "110k-1M" are (contested)).
Hamilton's scaling levels are jurisdictional-hierarchy levels of ethnolinguistic
populations, not polity types; the mapping to bands/chiefdoms/states is this
note's approximation [6]. Treat all numbers as orders of magnitude and priors.

## Suggested finer sub-categories

This note spans prehistory to the modern era and several distinct mechanisms.
If it is split, the natural seams are:

- **polity-types** (bands, tribes, chiefdoms, city-states, states, empires and
  their population/territory scaling).
- **coercion-and-conquest** (warfare, circumscription, conquest theories,
  bellicist state formation).
- **voluntary-and-ideological** (social contract, irrigation, religion,
  legitimation, emulation, federation).
- **bureaucracy-and-legibility** (records, census, cadastre, officials,
  communication).
- **pastoralism-and-maritime** (steppe nomads, thalassocracies, trade
  networks).
- **centralization-and-fragmentation** (bureaucracy, taxation, transport
  reach, succession, fission).
- **rise-and-collapse** (expansion, overextension, fiscal crisis, cyclical
  mechanisms, lifespans, disease, climate).
- **regional-state-formation** (Africa, Americas, Asia, Europe, Oceania case
  studies).

Each of these could carry its own source list and numbers.