# Pastoralism and wild food

> Research note, not a specification. Subsistence beyond crops: pastoralism and herding (including nomadism, transhumance, herd wealth and its risks), hunting, gathering, foraging, and fishing. How these complement or compete with farming, what their carrying capacity is, and how they shape migration and diets across the world and through history. Figures tagged "estimate" are not direct measurements; conversions are the author's arithmetic. Sources are keyed `[1]`-`[12]` in the companion [`pastoralism-and-wild-food-sources.md`](pastoralism-and-wild-food-sources.md).
>
> Related notes in this category: [`agriculture.md`](agriculture.md) (crops, mixed farming, carrying capacity), [`surplus-and-storage.md`](surplus-and-storage.md) (storage, famine, redistribution), [`trade-and-money.md`](trade-and-money.md) (herder-farmer exchange, markets).

Units: person = one adult-equivalent unless noted; kcal = kilocalorie; LSU = large stock unit (one cow-equivalent); ha = hectare; km²; L = litre; kg. Milk yields are per lactating female per day. Herd sizes are head counts. Tags `[n]` refer to the numbered, annotated source list.

## 0. Summary

1. **Pastoralism is a way of turning uncultivated biomass (grass, shrubs) into food** via animals; it works where aridity, poor soils, cold/heat, or lack of water make cropping difficult or impossible. `[1]`
2. **It is practised by 200-500 million people (2019 estimate) in over 100 countries**, 268 million of them in Africa (over a quarter of the continent's population), on ~43% of Africa's land; rangelands cover ~1/3 of Earth's terrestrial surface. `[1]`
3. **Three mobility bands**: sedentary pastoralism (fenced grazing/ranches), transhumance (seasonal movement between fixed pastures, herders move, families stay), and nomadic pastoralism (whole community moves opportunistically). `[1]`, `[5]`, `[6]`
4. **A herd is a portfolio**: mixed species and age classes spread risk; females are the breeding core (milk, future stock), surplus young males are the harvestable "interest" (meat). `[1]`, `[7]`
5. **Milk is the daily calorie, meat the lumpy feast calorie.** A traditional cow gives 1-8 L/day (~600 kcal/L); 5-7 such cows carry a family's dairy calories; a slaughtered steer yields 150-250 kg meat (~2,000 kcal/kg), ~120-250 person-days of total energy. `[7]`
6. **Carrying capacity varies ~10-40x with rainfall**: 1 LSU per 0.5-20 ha across temperate pasture to arid rangeland (50-200 ha on tundra); forager density 0.01-1 person/km² typical, up to ~8 (21.6 persons/sq mi) in rich settings. `[1]`, `[2]`
7. **Hunting returns are bimodal** (many zero days, occasional bonanzas); gathering provides more calories, more reliably; fishing is the highest return per hour in rich waters and the most storage-friendly. `[2]`, `[4]`
8. **Fat is the critical nutrient**; lean meat alone causes protein poisoning, which constrains high-latitude meat-heavy diets. `[2]`
9. **Foraging persisted where habitat was rich** (Pacific Northwest, California, Australia) because gathering returns per hour could exceed farming; farming/pastoralism outcompeted foraging demographically via surplus storage and division of labour. `[2]`
10. **Most real subsistence is mixed**, not pure: agro-pastoralism, herder-farmer trade, foraging + horticulture; conflict flares when land is scarce or borders harden. `[1]`, `[2]`
11. **Replacement was gradual**: hunter-gatherers persisted to the Bronze/Iron Age in forested Europe; in Tanzania, farming/herding displaced foragers from ~500 BCE. `[2]`, `[3]`

## 1. The problem

A world simulation that only models crop farming misses most of human subsistence for most of history. Before and alongside agriculture, people ate what they could herd, hunt, gather, and catch. These modes differ from farming in three ways that matter for simulation:

- **They convert unusable biomass into food.** Pasture grass, wild game, tubers, and fish become calories without cleared fields. `[1]`
- **They are mobile.** Herds, hunters, and fishers move to the resource; the resource does not move to them. Mobility is the central variable, not land ownership. `[1]`, `[5]`, `[6]`
- **They are high-variance, low-density.** Returns per hectare are low but per labour-hour can be high; drought, disease, and overhunting can collapse a population in a season. `[1]`, `[2]`

The simulation question is not "which is better" but "which mode dominates where, and when does one replace another."

## 2. Pastoralism

### 2.1 Systems and mobility

Pastoralism releases domesticated animals onto large outdoor pastures for grazing, historically by people who move with the herds. `[1]` The species involved are cattle, camels, goats, yaks, llamas, reindeer, horses, and sheep. `[1]` Mobility patterns fall into three bands:

| Pattern | Movement | Who moves | Example |
|---------|----------|-----------|---------|
| Sedentary pastoralism | none; fenced grazing zones ("ranches") | none | modern ranching; mixed farming `[1]` |
| Transhumance | seasonal, between fixed highland/lowland pastures | herders + herd; families stay | Alpine, Pyrenean, Balkan, Iberian, Himalayan systems `[5]` |
| Nomadic pastoralism | irregular, opportunistic, no fixed route | whole community with portable shelters | Mongol, Bedouin, Maasai, Tibetan, Nenets `[1]`, `[6]` |

Pastoralism occurs where aridity, poor soils, cold or heat, or lack of water make cropping difficult or impossible. `[1]` It is practised in over 100 countries; 200-500 million people globally (2019 estimate), 268 million in Africa alone (over a quarter of the continent's population), on about 43% of Africa's land. `[1]` Rangelands cover roughly a third of Earth's terrestrial surface. `[1]`

A fourth, intermediate band is worth modelling: **local daily movement** (animals moved between nearby pastures within hours) and **horizontal transhumance** (seasonal movement across plains/plateaus), distinct from vertical (montane) transhumance. `[5]` Nomadic pastoralists can cover a radius of 100-500 km (unsourced estimate in the source). `[1]`

Silvopastoralism (grazing in woodlands/forests) is a variant; fire is used to maintain pasture and prevent forest regrowth. `[1]`

### 2.2 Herd composition, reproduction, and mortality

A herd is a portfolio, not a single stock. Herders mix species and age classes to spread risk:

- **Species mix**: cattle for milk/meat/traction in mesic zones; goats and sheep in arid zones (they browse shrubs cattle cannot); camels in hot deserts; yaks on the Tibetan plateau; reindeer in the Arctic; llamas/alpacas in the Andes; horses for transport and milk on the steppe. `[1]`, `[6]`, `[11]`
- **Age/sex structure**: a breeding core of females plus a few males; surplus young males are the harvestable "interest" (meat). `[7]`
- **Reproduction**: cattle gestation ~9 months, one calf per 1-2 years; sheep/goats ~5 months, often twins; camels ~13 months; reindeer one calf per year. `[7]`, `[8]`, `[9]`, `[10]`, `[11]`
- **Mortality**: drought, disease, and predation can remove 10-40% of a herd in a bad year (estimate, arid zones). `[1]`
- **Herd growth**: in a good year a herd can grow ~20-30% (births minus deaths), but this is capped by forage; sustainable offtake (slaughter/sale) is roughly 10-20% of herd per year without decline (estimates). `[1]`

Herders also manage **breed genetics**: local breeds adapted to drought and disease are preferred in subsistence systems; exotic high-yield breeds are favoured by markets but often fail in marginal environments. `[1]`

Herd wealth is the pastoralist's bank account, insurance, and status symbol. `[1]` Animals are rarely sold for cash in subsistence systems; they are slaughtered for feasts, traded for grain, or given as bridewealth. `[1]` Wealth is stored in living animals, which means it can die (drought, disease, raiding) but also reproduces. This asymmetry (living capital that breeds vs. dead capital) is central to pastoral economics. `[1]`

### 2.3 Yields: milk, meat, wool, traction, manure

Yields vary enormously by breed, climate, and management. The ranges below are rule-of-thumb estimates for traditional (non-industrial) stock; mark them as estimates.

| Product | Cattle | Sheep | Goat | Camel | Reindeer |
|---------|--------|-------|------|-------|----------|
| Milk (L/day, lactating) | 1-8 (zebu ~1-3; improved 10+) | 0.3-1.5 | 0.5-2 | 3-10 | 0.5-2 |
| Meat at slaughter (% live weight) | 45-55 | 40-50 | 40-50 | 50-55 | 45-50 |
| Mature live weight (kg) | 250-500 | 30-60 | 30-60 | 400-600 | 80-150 |
| Wool/fibre (kg/yr) | n/a (hides) | 1-4 | 0.5-2 (cashmere/mohair) | (hair) | (antler/velvet) |
| Traction (ha/day, pair) | ~0.3-0.5 | n/a | n/a | pack/ride | pack/sled |
| Manure | high; fuel and fertiliser | moderate | moderate | moderate | moderate |

Sources for species biology: `[7]`, `[8]`, `[9]`, `[10]`, `[11]`. All yield numbers are estimates.

Key derived figures (estimates):

- A household of 5 people needs roughly 2,000-2,500 kcal/person/day = 10,000-12,500 kcal/day. `[2]`
- One lactating cow at 3 L/day of milk (~600 kcal/L) supplies ~1,800 kcal/day, about a fifth to a sixth of household need; 5-7 traditional cows (at 3 L/day) or 2-3 improved cows (at 8 L/day) can carry a family's dairy calories. `[7]`
- Meat is lumpy: a slaughtered steer yields 150-250 kg meat (~2,000 kcal/kg) = 300,000-500,000 kcal, about 120-250 person-days of total energy, but only if preserved (drying, smoking) or shared; in practice meat supplies a fraction of calories and a steer feeds a household for weeks to months. `[2]`, `[7]`
- Milk is the daily calorie; meat is the stored/feast calorie. This asymmetry drives herd management: keep females alive, harvest young males. `[1]`, `[7]`
- Blood is also consumed in some systems (Maasai, Samburu): small amounts tapped from living animals without killing them, a way of extracting calories without reducing herd size (estimate). `[1]`

### 2.4 Carrying capacity: animals, land, people

Carrying capacity is set by forage, water, and disease, in that order.

| Environment | Stocking rate (estimate) | People supported |
|-------------|--------------------------|------------------|
| Arid rangeland (Sahel, Horn of Africa) | 1 LSU per 10-20 ha | 1 person per 10-20 ha (very low) |
| Semi-arid savanna (East Africa) | 1 LSU per 3-8 ha | 1 person per 3-8 ha |
| Temperate pasture (Europe) | 1 LSU per 0.5-2 ha | 1 person per 0.5-2 ha |
| Alpine summer pasture | seasonal only | transhumance adds capacity |
| Tundra/Arctic (reindeer) | 1 LSU per 50-200 ha (estimate) | very low, mobile |

(LSU = large stock unit, one cow-equivalent.) Estimates; stocking rates vary ~10-40x between temperate pasture and arid rangeland, and more on tundra. `[1]` The people-supported column is a rough ceiling assuming mixed diets (herd products plus grain, trade or foraging): at the §2.3 dairy requirement of 5-7 cows per household of five, pure-dairy herding would need roughly 50-140 ha of arid rangeland per household.

Pastoralism is reported as 2-10x more productive per unit of land than capital-intensive alternatives in marginal environments (claim, from a review of studies; contested and partly unmeasured). `[1]`

### 2.5 Risks

- **Drought**: the dominant killer; herds can halve in a single dry year. `[1]`
- **Disease**: rinderpest, foot-and-mouth, tsetse (trypanosomiasis) kill stock and limit species range; tsetse excludes cattle from much of sub-Saharan Africa's tsetse belt, shaping where pastoralism uses which species. `[1]`
- **Overgrazing/erosion**: real but often exaggerated; common-property management (Ostrom) can be sustainable. `[1]`
- **Raiding and war**: livestock is portable wealth; herder-farmer conflict is a recurring pattern (Sahel, Horn of Africa). `[1]`
- **Market shocks**: when pastoralists enter cash economies, herd sizes and mobility fall. `[1]`
- **Predation**: wolves, big cats, hyenas take stock; managed by guarding (dogs, herders, night corrals) (estimate). `[6]`
- **Borders**: hardening of political borders breaks transhumance routes and nomadic circuits, a major cause of pastoralist decline. `[1]`, `[5]`

### 2.6 Herd as capital, wealth, and social meaning

Pastoralists do not exist at basic subsistence: they compile wealth and participate in international trade; they have trade relations with agriculturalists, horticulturalists, and other groups. `[1]` Wealth is held in animals and expressed through:

- **Bridewealth / dowry**: animals given to seal marriages, moving wealth between kin groups. `[1]`
- **Feasts and slaughter**: meat distributed to build obligation and status; killing a large animal is a political act. `[1]`
- **Trade**: milk, wool, hides, meat exchanged for grain, tools, and (later) cash. `[1]`
- **Raiding**: acquiring animals by force is a legitimate (if violent) way of building herd wealth in many pastoral societies. `[1]`

Common-property institutions (shared pastures, water points) raise sustainability in long-lived communities (East African grasslands). `[1]`

### 2.7 Trade interface with farmers

Pastoralists and farmers are normally trading partners, not perpetual enemies:

- Pastoralists trade milk/meat/wool for grain with farmers; this is the normal interface. `[1]`
- Agro-pastoralism: crops + herds; manure fertilises fields, crop residues feed stock, risk is spread. `[1]`
- Herder-farmer conflict flares when land is scarce, borders harden, or climate stresses both. `[1]`
- Some pastoralists supplement herding with hunting/gathering, fishing, and/or small-scale farming. `[1]`

### 2.8 Seasonality and calendars

Pastoralism has its own calendar, driven by rainfall and forage, not by sowing/harvest:

- Daily movement: animals grazed near camp, moved to fresh patches within hours. `[1]`
- Seasonal movement: to wet-season vs. dry-season pastures; in East Africa, different animals are taken to specific regions through the year matching precipitation patterns. `[1]`
- Transhumance: fixed departure/arrival dates (e.g. St. Wojciech's Day 23 April to Michaelmas 29 September in the Polish Carpathians). `[5]`
- Water points: wells, rivers; "a well which has water is never far" (Somali proverb) captures the centrality of water. `[1]`

### 2.9 Disease ecology and species range

Disease shapes which species live where:

- Tsetse (trypanosomiasis) excludes cattle (and to a lesser extent other stock) from large parts of sub-Saharan Africa; goats and camels are more tolerant. `[1]`
- Rinderpest and foot-and-mouth are herd-killing epizootics; vaccination/immunity history matters. `[1]`
- Cold/heat tolerance: yaks, reindeer, camels, zebu are locally adapted; exotic breeds fail. `[1]`

### 2.10 Mobility logistics

Movement patterns and radius (100-500 km for nomadic pastoralists) are in §2.1; seasonal timing is in §2.8. Additional logistics:

- Portable shelters (tents, yurts, gers) are the household's infrastructure; whole-community movement in nomadic systems. `[6]`
- Information networks (mental maps of pasture value by season, dagu among the Afar) are vital; pastoralists evaluate precipitation differences and share information across linked societies. `[1]`
- Transhumance: only herders + herd move; families stay in permanent settlements; modern variants use trucks/GPS. `[5]`

## 3. Hunting

### 3.1 Returns per person-day

Hunting returns are highly variable and bimodal: many days of little, occasional bonanzas. Estimates from ethnography (mark as estimates, and note the "revisionist" caveat that modern foragers are not pristine Palaeolithic societies). `[2]`, `[3]`

| Mode | Return (kcal per hunter-day, estimate) | Notes |
|------|----------------------------------------|-------|
| Big-game hunting (bow/poison, communal drives) | 0 (most days) to 50,000+ (kill day) | mean maybe 2,000-6,000; variance is the point |
| Small-game / trap / snare | 500-2,000 | steadier, lower peak |
| Persistence hunting (running down prey) | rare, high cost | Hadza tradition; limited to certain prey/environments `[3]` |
| Collective big-game (bison drives, mammoth) | very high per event | seasonal, requires coordination |

The Hadza diet shifts: meat rises in the dry season when game concentrates at water; honey is ~10-20% of calories; tubers and fruit fill the rest. `[3]` Honey represents an energy-dense, storable wild food. `[3]`

Fat is the critical nutrient: lean meat alone causes protein poisoning. Hunters prefer fat animals; lean animals are "starvation food." `[2]` This is a hard constraint on high-latitude meat-heavy diets (Inuit, Arctic). `[2]`

### 3.2 Big vs small game and optimal foraging

Optimal foraging theory predicts (and ethnography broadly supports) that hunters target the highest return-per-effort prey available, switching to lower-ranked prey when high-ranked prey density falls. `[12]` Consequences for simulation (the switching behaviour itself is supported by ethnography `[2]`):

- A region's "hunting pressure" is not a constant; it tracks prey density and switches species.
- Overhunting collapses the high-return species first, then the next, etc. — a ratchet.
- Big game requires cooperation, weapons, and knowledge; small game is individual and resilient.
- Persistence hunting and communal drives are high-cost, high-return, coordination-dependent modes.

### 3.3 Carrying capacity and density

Hunter-gatherer population density is set by net primary productivity and prey availability, roughly 0.01-1 person/km² in most environments, up to ~8 persons/km² (≈21.6 persons/sq mi) in very rich settings (Pacific Northwest salmon, Chumash, the highest recorded density). `[2]` Home ranges are large: !Kung San ~10,000 ha vs pre-industrial English villagers ~900 ha. `[2]`

Megafauna extinctions (Australia ~50,000 years ago, Americas ~15,000 years ago) show that human hunting can remove large prey within millennia of first contact. `[2]` This is a one-time shock, not a steady state.

### 3.4 Seasonality and storage

"Immediate return" foragers eat food within a day or two; "delayed return" foragers store surplus (smoked fish, dried meat, cached nuts). `[2]` Storage enables sedentism and population growth, and blurs the line between foraging and farming. `[2]`

### 3.5 Overhunting ratchet and prey switching

- Hunters preferentially take high-ranked prey (large, fat, easy to process); when those decline, they switch to lower-ranked prey. `[2]`
- This creates a ratchet: high-return species collapse first, then the next, until only small, fast-reproducing prey remain. `[2]`
- New continents (Australia, Americas) saw rapid megafauna loss within millennia of human arrival; established continents reached a (lower) equilibrium. `[2]`
- Communal drives (bison jumps, mammoth traps) can harvest huge amounts in a day but require coordination and a seasonal aggregation of prey. `[2]`

## 4. Gathering and foraging

### 4.1 Returns and caloric density

Gathering is the quiet backbone of foraging: it provides more calories than hunting in most environments, more reliably. `[2]` Returns per person-day (estimates):

| Resource | kcal per gatherer-day (estimate) | Notes |
|----------|----------------------------------|-------|
| Tubers/roots (digging stick) | 1,000-3,000 | reliable; Hadza staple `[3]` |
| Nuts/seeds (mongongo, acorn, oak) | 2,000-5,000 | storable, high fat; labour-intensive processing |
| Fruit/berries | 1,000-4,000 | seasonal glut; perishable |
| Greens/leaves | 200-800 | micronutrients, not calories |
| Honey | 1,000-3,000 (when found) | 10-20% of Hadza calories `[3]` |
| Insects/grubs | 500-2,000 | underrated; high protein/fat |

Gathering returns per hour can exceed farming in good habitat, which is why foraging persisted where habitat was rich (Pacific Northwest, California, Australia). `[2]`

### 4.2 Gendered division, labour time

The conventional "men hunt, women gather" division is contested: women hunted small game in most societies and big game in a substantial minority. A 2020 study estimated 30-50% of big-game hunters may have been female; a 2023 verification contested it, and a 2023 study that found women hunted in 79% of hunter-gatherer societies was itself criticised for methodological failures. `[2]` The safe modelling stance: gendered division is a tunable cultural parameter with wide variation, not a biological law.

Forager labour time is low by industrial standards: the !Kung San have been reported at ~2-3 foraging days per week (estimate; contested). `[2]` This is the "original affluent society" thesis (Sahlins) — contested but influential.

### 4.3 Staple wild foods by region

- **Africa (San, Hadza)**: mongongo nuts, baobab fruit, tubers, honey. `[3]`
- **Australia (Aboriginal)**: bush tucker — seeds, tubers, marsupials, fish, shellfish; fire-stick farming shaped landscapes. `[2]`
- **Americas**: acorns (California), bison (Plains), salmon (Pacific Northwest), maize's wild ancestors (teosinte) gathered before domestication. `[2]`
- **Arctic**: marine mammals, fish; fat-critical. `[2]`
- **Amazon/Congo Basin**: tubers, fruit, nuts, small game, fish; high diversity, low density. `[2]`

### 4.4 Land management: fire-stick farming and niche construction

Foragers are not passive harvesters; they manage landscapes:

- Aboriginal Australians used fire to create mosaics of vegetation favouring game and edible plants. `[2]`
- Pastoralists use fire to prevent forest regrowth and revitalise pasture. `[1]`
- Delayed-return foragers (storing, caching) modify their environment enough to blur the farming/foraging line. `[2]`

## 5. Fishing

### 5.1 Yields and risk

Fishing is the highest-return wild food per hour in rich waters, and the most storage-friendly (smoking, drying, salting, fermentation). `[2]`, `[4]`

| Setting | Yield (estimate) | Notes |
|---------|------------------|-------|
| Shore/reef gathering (shellfish, traps) | 2-8 kg/person-day | low tech, reliable |
| River/lake netting | 5-20 kg/person-day | seasonal runs (salmon, herring) |
| Open-water canoe fishing | 5-30 kg/person-day | weather-dependent, dangerous |
| Communal drives/seines | 100s-1000s kg/event | feast-scale, requires coordination |

Fish is ~1,000-2,000 kcal/kg edible; a 10 kg catch = 10,000-20,000 kcal, about 4-10 person-days or one to two household-days for a household of five. `[4]` (estimates)

Risks: storms, drowning, seasonal absence, overfishing collapse of local stocks, and preservation failure (spoilage). `[4]` Marine food probably did not become prominent until the Late Stone Age / Upper Palaeolithic, because boats and gear are costly. `[2]`

### 5.2 Marine vs freshwater, storage

- **Marine** (coastal, estuarine): highest density; supports sedentary villages (Pacific Northwest, Calusa). `[2]`
- **Freshwater** (rivers, lakes): very high during runs; inland fishing villages common (Nile, Mekong, Great Lakes). `[4]`
- **Storage**: drying, smoking, salting, fermentation (fish sauce, garum) convert a glut into a year-round calorie; this is what lets fishing support states and cities. `[4]`

### 5.3 Gear and techniques

Subsistence fishing is small-scale and low-technology: cast nets, traps, handlines, boats; mangrove fisheries common in the tropics. `[4]` Hundreds of millions rely on artisanal fisheries, especially in tropical developing countries. `[4]` Gear cost (boats, nets, hooks) is the main barrier to marine exploitation; once paid, returns are high. `[2]`, `[4]`

Preservation is the key capability: without drying/smoking/salting/fermentation, a glut rots; with it, fishing supports dense sedentary populations and long-distance trade (e.g. garum, stockfish). `[4]`

## 6. Complementarity and competition with farming

### 6.1 Mixed systems, land use, diets

Most real subsistence is mixed, not pure. `[1]`, `[2]`

- **Agro-pastoralism, herder-farmer trade and conflict**: see §2.7 (crops + herds; milk/meat/wool for grain; conflict when land is scarce, borders harden, or climate stresses both). `[1]`
- **Horticulture + foraging**: Hadza and Pumé supplement foraging with small-scale manioc. `[2]`, `[3]`

Diets: pastoralists are not pure meat-eaters; grain (from trade or own crops) supplies carbohydrates. `[1]` Tropical foragers may have protein excess and carbohydrate shortage, trading meat for carbs with horticulturalists. `[2]`

### 6.2 Historical replacement

Farming and pastoralism outcompeted foraging demographically: surplus storage, division of labour, larger populations, better armaments. `[2]` Replacement was gradual in forested Europe (hunter-gatherers persisted to Bronze/Iron Age in refuges). `[2]` In Tanzania, farming/herding expansions displaced foragers from ~500 BCE onward. `[3]`

Pastoralism itself can be a later development from either hunting-gathering or mixed farming; the two origin theories coexist. `[1]`

## 7. Slice through the ages

### Prehistory (before writing)
- Foraging is the original and longest-lived human subsistence (~90% of human history). `[2]`
- Hunting-gathering emerged with *Homo erectus* ~1.8 Mya; modern humans spread to Australia and the Americas coincident with megafauna extinctions. `[2]`
- Pastoralism emerges from hunting-gathering or from mixed farming, by ~8000-6000 BCE in the Fertile Crescent and Sahel (Saharan rock art shows cattle pastoralism) (estimate; `[1]` gives the origin theories but not these dates). `[1]`
- Transhumance has prehistoric evidence (isotope studies of livestock bones). `[5]`
- Specialisation (nets, hooks, harpoons) appears ~80-70 kya; marine exploitation rises in the Upper Palaeolithic. `[2]`
- Big-game hunting drives megafauna extinction on first contact (Australia, Americas). `[2]`

### Ancient (c. 500 BCE - 500 CE)
- Pastoral nomads (Scythians, Xiongnu, Saka, Yuezhi) dominate the Eurasian steppe; they trade and raid with agrarian states. `[1]`
- Herder-farmer conflicts recorded in the Middle East and East Asia. `[1]`
- Fishing supports dense settlements (Nile, Mediterranean, China). `[4]`
- Khoikhoi pastoralists in southern Africa; San foragers. `[1]`, `[2]`

### Medieval (c. 500-1450 CE)
- Transhumance institutionalised: drovers' roads (cañadas in Spain, tratturi in Italy), seasonal movement, cheese-making. `[5]`
- Pastoralists (Mongols, Arabs, Turks) build empires; herd wealth funds cavalry. `[1]`
- Foraging persists in forests, Arctic, Australia, Americas. `[2]`
- Khazanov's five categories (pure pastoral nomadism, semi-nomadic, semi-sedentary, distant-pastures husbandry, seasonal transhumance) describe the spectrum. `[5]`

### Early modern (c. 1450-1800)
- European transhumance at peak (Mesta in Spain); colonial ranching spreads to Americas (cowboys, gauchos). `[5]`
- Indigenous foragers in the Americas displaced by settlers and livestock. `[2]`
- Whaling and cod fisheries become proto-industrial. `[4]`

### Modern (c. 1900-present)
- Pastoralism persists: 200-500 million people; modern ranching, sedentary pastoralism. `[1]`
- Artisanal fishing remains the livelihood of hundreds of millions, especially in tropical developing countries. `[4]`
- Foraging reduced to marginal areas and "uncontacted" peoples; many foragers now supplement with horticulture/pastoralism. `[2]`
- Climate change, borders, and land privatisation squeeze mobile pastoralism. `[1]`

## 8. Regional gamut

### Africa
- **Sahel/Horn**: nomadic pastoralism (Fulani, Somali, Maasai, Tuareg) on arid rangelands; herder-farmer conflicts; 268 million pastoralists. `[1]`
- **East Africa**: mixed herding (cattle/goats/sheep), transhumance by rainfall; Hadza and San foragers; tsetse shapes species choice. `[1]`, `[3]`
- **Southern Africa**: San foragers; Khoikhoi pastoralists. `[1]`, `[2]`
- **North Africa**: transhumance in mountain/foothill systems. `[5]`

### The Americas
- **North America**: Plains bison hunting (communal drives), Pacific Northwest salmon fishing (dense sedentary foragers), California acorn gathering. `[2]`
- **Mesoamerica**: foraging + early maize; fishing (coastal). `[2]`
- **South America**: Andean llama/alpaca pastoralism; Amazonian foraging + horticulture; Patagonian hunting. `[1]`, `[2]`
- **Arctic (Americas)**: marine mammal hunting, fat-critical diets. `[2]`

### Asia
- **Steppe (Central Asia)**: horse/camel/sheep pastoral nomadism (Mongols, Kazakhs, Kyrgyz); mobility radius large. `[1]`, `[6]`
- **Tibetan Plateau**: yak pastoralism, transhumance across international borders; Changpa. `[1]`
- **South/Southeast Asia**: mixed farming + fishing; buffalo/cattle; transhumance in the Himalayas. `[1]`, `[5]`
- **Arctic (Siberia)**: reindeer pastoralism (Nenets, Sami); transhumance with reindeer by a different system. `[1]`, `[5]`, `[11]`
- **Middle East**: early pastoralism (sheep/goat) in the Fertile Crescent; herder-farmer conflicts recorded. `[1]`

### Europe
- **Alpine/Pyrenean**: vertical transhumance, cheese-making, drovers' roads; families sometimes all move (Pyrenees). `[5]`
- **Balkans/Caucasus**: sheep transhumance (Vlachs, Sarakatsani, Yörük). `[5]`
- **Britain/Ireland**: booleying, shielings, hefted sheep; largely ended. `[5]`
- **Iberia**: Mesta, cañadas, seasonal movement; cañadas reales up to 800 m wide. `[5]`
- **Scandinavia**: seter system; Sami reindeer transhumance. `[5]`, `[11]`

### Oceania
- **Australia**: Aboriginal foraging (bush tucker), fire-stick farming; no native pastoral animals pre-contact; post-contact sheep/cattle ranching. `[2]`
- **Pacific Islands**: fishing-based subsistence; Polynesian voyaging; some pig/chicken pastoralism. `[2]`, `[4]`
- **New Zealand**: Maori foraging + horticulture (kumara); no large mammals pre-contact. `[2]`

## 9. What matters for a simulation

### 9.1 Mechanisms worth modelling
1. **Herd as capital stock with reproduction and mortality**: track females (breeding), males (harvestable), age classes; annual birth/death; drought mortality shocks; herd growth ~20-30%/yr in good years capped by forage. `[1]`
2. **Mobility mode as a first-class state**: sedentary/transhumant/nomadic, with seasonal pasture switching, range limits (100-500 km radius for nomads), and daily local movement. `[1]`, `[5]`, `[6]`
3. **Milk vs meat asymmetry**: milk is the daily calorie, meat the lumpy feast; slaughter decisions follow herd pressure and social events (feasts, bridewealth). `[1]`, `[7]`
4. **Risk pooling across species and kin**: mixed herds, shared pastures, raiding, bridewealth; breed choice by environment. `[1]`
5. **Foraging returns as a density-dependent, depletable resource**: prey density drives hunting success; overhunting ratchets down high-ranked prey first. `[2]`
6. **Optimal foraging / prey switching**: hunters target highest return-per-effort prey; switch when density falls. `[2]`
7. **Storage as a capability**: drying/smoking/salting/fermentation converts gluts into year-round calories; enables sedentism and population growth. `[2]`, `[4]`
8. **Diet composition by latitude and habitat**: fat-critical at high latitudes; aquatic food rises toward poles; tubers/fruit in tropics; honey 10-20% of Hadza calories. `[2]`, `[3]`
9. **Complementarity/trade interface**: herders and farmers exchange; conflict when land scarce or borders harden. `[1]`
10. **Carrying capacity by environment**: stocking rates vary ~10-40x between temperate pasture and arid rangeland (and more on tundra); forager density 0.01-1 (up to ~8) persons/km²; tsetse and climate shape species choice. `[1]`, `[2]`
11. **Disease ecology**: tsetse excludes cattle; rinderpest/foot-and-mouth as herd-killing shocks. `[1]`
12. **Land management**: fire-stick farming, silvopastoralism, delayed-return niche construction. `[1]`, `[2]`
13. **Wealth and social meaning**: bridewealth, feasts, raiding, trade; common-property governance (Ostrom). `[1]`

### 9.2 What to simplify
- Model herds in aggregate (head counts by species/age class/sex), not individual animals.
- Model foraging returns as kcal/person-day draws from a distribution keyed to habitat productivity and season, not individual pursuit.
- Model fishing as a seasonal yield with a weather/season multiplier and a storage fraction.
- Treat the gendered division of labour as a cultural parameter.
- Treat "tragedy of the commons" as a governance outcome (Ostrom), not an automatic collapse. `[1]`
- Model transhumance as seasonal pasture switching with a fixed calendar and route; ignore drovers' road legal detail.
- Model breed choice as a species-by-environment lookup, not genetics.

### 9.3 What to ignore
- Exact breed genetics, veterinary detail, individual animal pedigrees.
- Modern industrial ranching and aquaculture (unless the scenario reaches that era).
- Precise nutritional biochemistry beyond calories + fat sufficiency.
- Individual hunting anecdotes; use statistical returns.
- Exact drovers' road widths and legal regimes.

### 9.4 Numbers and priors
- Pastoralists: 200-500 million people (2019); 268 million Africa; rangelands ~1/3 of land. `[1]`
- Forager density: 0.01-1 person/km² typical; up to ~8 (21.6/sq mi) in rich settings. `[2]`
- Forager labour: ~2-3 foraging days/week (estimate, contested). `[2]`
- Honey: 10-20% of Hadza calories. `[3]`
- Household need: ~2,000-2,500 kcal/person/day. `[2]`
- Stocking rate: 1 LSU per 0.5-20 ha across temperate pasture to arid rangeland, 50-200 ha on tundra, depending on rainfall. (estimate) `[1]`
- A cow's milk: ~1-8 L/day traditional; ~600 kcal/L. `[7]`
- Meat yield: ~40-55% of live weight. `[7]`
- Fishing: 2-30 kg/person-day depending on method and setting. `[4]` (estimate)
- Herd growth: ~20-30%/yr in good years; sustainable offtake ~10-20%/yr. (estimate) `[1]`
- Drought mortality: 10-40% of herd in a bad year. (estimate) `[1]`
- Nomad mobility radius: 100-500 km. `[1]`
- Chumash density: 21.6 persons/sq mi (~8.3/km²), highest recorded forager density. `[2]`

## 10. Suggested finer sub-categories

This subject spans pastoralism, hunting, gathering, and fishing across all eras and continents; it is too broad for one paper. Suggested splits for future notes:

- `pastoralism-herd-dynamics.md` — herd demography, breeding, mortality, wealth, risk.
- `pastoralism-mobility.md` — nomadism, transhumance, seasonal movement, routes.
- `hunting.md` — optimal foraging, big-game collapse, weapons, cooperation.
- `gathering-and-foraging.md` — plant foods, processing, gendered labour, storage.
- `fishing-and-aquatic.md` — marine vs freshwater, preservation, fishing villages.
- `subsistence-transition.md` — foraging-to-farming/pastoralism replacement, mixed economies.
- `pastoralist-trade-and-conflict.md` — herder-farmer interface, raiding, borders.

Each of these could carry its own source list and numbers.