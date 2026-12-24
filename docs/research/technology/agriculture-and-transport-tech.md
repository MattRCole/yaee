# Agriculture and transport technology

> Research note, not a specification. The technologies that move and feed people — ploughs,
> crop varieties, irrigation, terracing, animal traction, the wheel, roads, bridges, boats,
> sailing, navigation, horses and saddles — with when each appeared, what it changed, and
> where it spread. Figures tagged `(estimate)` or `(contested)` are not direct measurements;
> conversions are the author's arithmetic. Sources are keyed `claim[1]`-`claim[30]` in the
> companion [`agriculture-and-transport-tech-sources.md`](agriculture-and-transport-tech-sources.md).
>
> Related notes in this category: [`../economy/agriculture.md`](../economy/agriculture.md)
> (yields, labour, risk, storage), [`../information/transport.md`](../information/transport.md)
> (how information moved, which sets the speed at which technologies and crops could diffuse),
> [`innovation-and-diffusion.md`](innovation-and-diffusion.md) (how technologies appear,
> spread and are lost), [`materials-and-tools.md`](materials-and-tools.md) (metals, ceramics,
> fuel, construction, which underlie most of these artefacts). This note is about the
> *physical artefacts* and their effects on yield, speed, load and range; diffusion dynamics
> are covered in the innovation note.
>
> The claim that fired brick and Roman Pozzolana concrete disappeared north of the Alps
> after Rome (summary item 10) is drawn from `materials-and-tools.md` §7 (Construction
> materials) and §11 (Slice through the ages), not from a `claim[n]` here.

Units: t = tonne (1000 kg); ha = hectare; km/day; BCE/CE; "draft" = pulling force; My = million
years. One mm/y = 1 km/My. A "yield ratio" of 1:4 means one unit of seed returns four units of
harvest. Annotations `(agriculture note)` and `(transport note)` point to
`../economy/agriculture.md` and `../information/transport.md`.

## 0. Summary

1. **Feeding and moving are the same problem solved twice.** Both agriculture and transport
   are about applying force (human, animal, wind, water) to matter (soil, seed, cargo) over
   distance. A technology that changes one usually changes the other (the horse collar raises
   both plough speed and wagon load; the wheel lowers friction for both carts and mills).
   claim[1] claim[7] claim[8]
2. **Most of these technologies are old and regional, not a ladder.** The ard plough appears
   by ~6th millennium BCE in Mesopotamia; the wheel by ~3500 BCE; sails by ~4th millennium
   BCE; but the mouldboard plough, the horse collar, the stirrup and the lateen sail each
   appeared in one region and took centuries to millennia to spread. claim[1] claim[3] claim[5]
   claim[9]
3. **The binding constraint is usually not the tool but the draft animal and the soil.**
   A mouldboard plough on heavy northern soil needs ~8 oxen; an ard on light loam needs 1-2.
   The horse collar lets a horse exert full pulling power without choking; whether it
   out-pulls two oxen depends on soil, feed, and (for heavy draft on paved roads)
   horseshoes. claim[1] claim[6] claim[13] claim[15]
4. **Animal traction is the multiplier.** Oxen, horses, donkeys, water buffalo and camels
   convert fodder (often crop by-products) into pulling force. A pair of oxen ploughs 5-10
   ha/yr; a horse works ~50% faster but needs oats. claim[1] claim[6] claim[14]
5. **Irrigation and terracing are the biggest yield levers** (2-2.5x yield per ha; terracing
   controls erosion ~11x). They are landesque capital: high upfront labour, persistent
   benefit, requires maintenance. claim[11] claim[12]
6. **The wheel is useless without a draft animal and a road.** The Americas had wheeled toys
   but no practical wheel use before European contact, because there was no suitable draft
   animal. claim[3]
7. **Horses changed warfare and governance, not just farming.** Domestication ~2200 BCE
   (Pontic-Caspian steppe); chariots by ~2000 BCE; the stirrup (4th c. CE China) altered
   cavalry tactics; horse collars (China ~5th c. CE, Europe by ~1000 CE) raised farm output;
   the bit and saddle tree are prerequisite equipment, not accessories. claim[4] claim[5]
   claim[6] claim[27] claim[28]
8. **Sailing and navigation are the technologies of range.** A square sail lets a ship move
   against a current; a lateen sail (2nd c. CE Mediterranean) and the crab-claw/tanja/junk
   rigs (Austronesian, ~3000 BCE) let a ship beat against the wind. The magnetic compass
   (China 1040-1117) and the astrolabe let a ship leave sight of land. claim[8] claim[9]
   claim[29] claim[30]
9. **Roads are state infrastructure, not private goods.** Rome built 400,000+ km of road
   (80,000+ km paved) funded by the state and maintained by provinces; the Inca built
   30,000-40,000 km of road with no wheeled vehicles at all. claim[7] claim[22]
10. **Most of these technologies can be lost.** Fired brick and Pozzolana cement disappeared
    north of the Alps after Rome; the wheel was barely used in sub-Saharan Africa until the
    19th century. Regress follows population decline and loss of division of labour.
    claim[3] claim[26] (materials-and-tools note)
11. **Mills and irrigation are labour multipliers, not just tools.** A watermill or windmill
    moves the grinding bottleneck off human muscle; irrigation and terracing convert labour
    into persistent yield. Mills appear in Rome and China by the 1st c. BCE/CE and spread
    unevenly. claim[11] claim[20] claim[21]
12. **Navigation is a tiered capability.** Celestial wayfinding, sounding lines, compass,
    astrolabe and charts each remove a different constraint (night/overcast, depth, latitude,
    position). A culture's best instrument sets whether open-ocean voyages are possible.
    claim[9] claim[29] claim[30]

## 1. The problem

A world simulation needs to know, for any place and time, *how much food a hectare yields*,
*how fast a load moves*, *how far a ship can sail*, and *who can afford to do any of it*.
Those numbers are not constants; they are outputs of specific technologies that appeared in
specific places at specific times and spread at specific speeds. This note treats each
technology as a *mechanism*: what physical change it makes (yield, speed, load, range),
what it costs, and what constraint it removes.

Two related notes already cover parts of this ground:
- `../economy/agriculture.md` covers yields, labour, risk and storage as outcomes.
- `../information/transport.md` covers information transport (messengers, post, telegraph).

This note covers the *physical* technologies: tools, vehicles, roads, ships, sails, and the
animals that pull them. It does not re-derive yields or diffusion dynamics; it supplies the
*capability* switches that other notes assume.

## 2. Feeding technologies

### 2.1 Tillage: hoe, ard, mouldboard

**Hoe / digging stick.** Universal first tool; still dominant in much of Africa and Oceania.
Works on light soils, root crops, wide-spaced grains. Removes the constraint of *no draft
animal*: a household can farm with human labour alone. claim[1]

**Ard (scratch plough).** Mesopotamian origin, possibly 6th millennium BCE, when oxen were
domesticated in Mesopotamia and the Indus valley. claim[1] claim[25] It cuts a shallow V-furrow
(~7-13 cm deep) and needs cross-ploughing (lengthwise then breadthwise), which tends to
produce squarish "Celtic fields". It does not clear new land well (hoes still needed for
roots and undergrowth). It is best suited to loamy or sandy soils naturally fertilised by
annual flooding (Nile Delta, Fertile Crescent); heavy northern soils are hard to work with
it. claim[1] claim[15] claim[25] A ploughed field from ~2800 BCE was found at Kalibangan, India, and
a terracotta model at Banawali, India. claim[1]

Effect on yield: the ard does not by itself raise yield per hectare; it raises *area
worked per person* (a pair of oxen ploughs 5-10 ha/yr) and permits continuous cereal
cultivation on light soils. claim[15] claim[14]

**Mouldboard (turn) plough.** Turns the soil: a coulter cuts vertically, the share cuts
horizontally, the mouldboard lifts and rolls the sod upside-down into the furrow. Effects:
- Drains heavy wet soils (ridges form water channels; meltwater runs off faster, so
  planting can start earlier in snow country). claim[1]
- Greatly reduced time to prepare a field, so a farmer could work a larger area. claim[1]
- Changed field shape: the runner is harder to turn, so fields became long rectangular
  strips (origin of the furlong). claim[1]

Origin and spread: heavy iron mouldboard plough invented in China's Han Empire (1st-2nd c.
CE) and spread west; in Europe it appeared in early medieval if not late Roman times, but
pre-18th-century European mouldboards were usually wooden and straight, needing large
teams (4-8 animals). China's curved mouldboard needed only 1-2 animals, which meant less
land reserved as pasture and a larger population supported on the same land. claim[1]
claim[25]

Iron ploughshare: detachable/replaceable shares from ~1000 BCE in the Ancient Near East;
earliest iron ploughshares ~500 BCE in China. claim[1]

**Heavy plough.** The European combination of mouldboard + coulter + wheels, pulled by
large teams, suited to heavy clay. Expensive: iron, training, ~8 oxen. claim[25] claim[1]
Not an unambiguous advance: on light arid soils, deep ploughing desiccates and lowers yield;
labour is shifted, not reduced (weeding, harvest, animal care). claim[15]

### 2.2 Animal traction, harness and horseshoes

**Traction animals.** Oxen (slow, cheap to feed on straw), horses (faster, need oats), mules,
donkeys, water buffalo (wet rice paddies, Southeast Asia), camels (arid zones). A pair of
oxen ploughs 5-10 ha/yr. claim[14] claim[1]

**Yoke.** Oxen are yoked (throat/withers yoke or head yoke). The yoke was made exclusive to
each individual animal. claim[6] claim[14]

**Throat-and-girth harness (early).** Placed load on a strap around the horse's barrel; a
breastplate kept it from slipping back. The horse pulled from its middle rather than pushing
with its chest, restricting breathing. Experimental reconstruction (Lefebvre des Noettes,
1910): two horses with throat-and-girth harness limited to ~1100 lb (~0.5 t); a single horse
with a collar harness could draw ~1.5 t. claim[6] (Contested: later reconstructions
(Spruytte, Littauer, Raepsaet) suggest early harnesses were more effective than Lefebvre
claimed; the collar's main advantage may be a lower point of attachment for ploughing
rather than raw pulling power.) claim[6]

**Breastcollar harness.** Developed in China (ancient to medieval); places load across the
chest rather than the neck; better than throat-and-girth. claim[6]

**Horse collar.** Rigid padded collar encircling the lower neck, resting on shoulders and
chest, avoiding the windpipe; hames (rigid bars) anchor the traces. Invented in China by
the early medieval period (first depiction c. 477-499 CE, Northern Wei; clear depictions by
Sui/Tang). Spread to Europe by ~1000 CE. claim[6] Effect: horses could exert full strength
and pull ~1.5 t; horses work ~50% faster than oxen. Combined with horseshoes and the heavy
plough, European farm output rose, enabling specialisation and urban growth. claim[6]
(Contested: some scholars argue the collar's advantage is ploughing efficiency, not raw
power; see claim[6].)

**Horseshoe.** Iron horseshoes (nailed) appear in Europe by ~5th-9th c. CE (contested
dates). Protects the hoof on hard/rocky roads and in wet climates; needed for heavy draft
work on paved roads. claim[6] claim[13]

**Horse collar vs ox yoke trade-off.** Oxen are cheaper to feed (straw) but slower and
need larger teams on heavy soil; horses are faster but need oats (competing with human food
for grain land). In land-scarce systems, oxen often win; in labour-scarce or road-rich
systems, horses win. claim[6] claim[14]

### 2.3 Crop improvement and varieties

This note does not repeat `../economy/agriculture.md` §2 (domestication). It adds the
*technology* of crop improvement:

- **Selection and landraces.** Farmers select seed from plants that are easier to harvest
  (non-shattering), larger-grained, prompt-germinating. Over centuries this fixes traits;
  a crop becomes a different crop in each region. Domestication raised cereal yield per
  hectare ~50% (larger seed/plant, less chaff) and rice yield ~3-4x. claim[2] (via
  agriculture note) claim[17] (agriculture note)
- **Climate-bound spread.** A crop's fundamental niche (photoperiod, temperature, rainfall)
  sets the hard boundary; realised range depends on seed exchange networks and local
  adaptation. Wheat/barley reached Europe by ~6000-5000 BCE; rice reached Japan ~1000 BCE;
  maize reached US Southwest ~2000 BCE; potato reached Europe after 1550. claim[2]
  (agriculture note)
- **New World crops as technology transfer.** Potato, maize, cassava entering Old World
  diets after 1550 raised carrying capacity (potato especially in Europe). claim[2]
  (agriculture note)
- **Irrigation-dependent varieties.** Wet rice (transplanted, puddled) yields 1-2.5 t/ha
  vs dry/swidden 0.2-1.0 t/ha; raised fields (Titicaca) 8-16 t/ha potatoes vs 1-6 flat.
  claim[11] claim[12] (agriculture note)

For simulation: treat a "crop package" (species + variety/landrace + cultivation method)
as a capability with a climate niche and a yield range; do not use a single "wheat" yield
across all climates. See `../economy/agriculture.md` §10.

### 2.4 Irrigation

Irrigation is the largest single yield lever: irrigated land produces on average 2-2.5x
the yield and 3x the crop value per hectare of rainfed land, on ~1/6 of world cropland.
claim[11] (agriculture note)

Types by region:
- Canals and dams (Mesopotamia, Egypt, Indus).
- Qanats / karez (Iran, Central Asia): underground channels tapping aquifers; long
  (kilometres), low evaporation, require maintenance. claim[19] claim[23]
- Tanks and anicuts (South India).
- Terraced paddies (Bali, Philippines, Ifugao).
- Raised fields (Andes, Lake Titicaca): platforms with canals between; 4-8x flat-field
  yields; frost mitigation. claim[12] (agriculture note)
- Pondfields (Hawaii): irrigated taro.
- Flood recession (Nile, Mekong). claim[11] (agriculture note)

Costs: infrastructure (canals, dams, terraces), labour for maintenance, salinization
(Mesopotamia: wheat disappeared by ~2100 BCE due to salt), and disease (malaria,
schistosomiasis in paddies). claim[11] (agriculture note)

### 2.5 Terracing

Terracing controls erosion and water on slopes. Erosion control factor ~11.5 (±2.3); runoff
reduction ~2.6 (±1.8); biomass ~1.9 (±0.6). Steps typically 2-3 m wide, 50-80 m long.
claim[12] (agriculture note) China ~13.2 Mha terraced; Peru ~2 Mha; terracing across
Asia, Pacific, Andes, Mesoamerica, East Africa. claim[12] (agriculture note)

Terraces are landesque capital: high upfront labour, low maintenance, persistent for
centuries; abandonment loses the bonus. claim[12] (agriculture note) claim[25]
(agriculture note)

### 2.6 Processing and power: milling and mills

- **Hand quern / rotary quern.** Universal; rotary quern (Iron Age) is roughly an order
  of magnitude faster than a saddle quern (estimate). Labour-intensive; usually women's
  work.
- **Watermill.** Roman (Vitruvius, 1st c. BCE) and Chinese (Han) origins; widespread in
  medieval Europe. Converts water flow to rotary motion; frees human labour. claim[20]
- **Windmill.** Persian (7th-9th c. CE) and European (12th c.) origins; used where water
  is scarce or frozen. claim[21]
- **Fulling mill, sawmill, trip hammer.** Mechanisation of textile, timber and metal work.
  claim[20] claim[21]

Effect: milling is a bottleneck step; a watermill can grind grain for a whole village and
frees labour for other tasks. Watermills also made possible the paper and textile industries
later. (Estimates; not quantified here.) claim[20]

### 2.7 Pack animals and traction (non-draft)

Not every useful animal pulls a plough. Many carry loads or pull sleds instead:
- **Llama / alpaca** (Andes): pack animals, not draft; carry ~25-30 kg over long
  distances (estimate); llama wool and meat secondary. claim[22]
- **Camel** (dromedary, bactrian): pack and (limited) draft in arid zones; the key
  transport animal of desert trade. claim[1] claim[23]
- **Donkey / mule**: pack and light draft across Africa, the Mediterranean and Asia.
  claim[14]
- **Reindeer**: sled traction in Arctic/sub-Arctic (estimate).
- **Dog travois**: human/dog traction in parts of North America (estimate).

For simulation: separate "draft" (plough/wagon, needs harness) from "pack" (carries loads,
needs no road) and "sled" (needs snow/ice). A region's transport capability is the union
of these.

## 3. Moving technologies

### 3.1 The wheel and wheeled vehicles

Invention: solid wooden wheel (disk on axle) by ~3500-3350 BCE, probably in the
Mesopotamia/Caucasus/Eastern Europe zone; depictions of wheeled wagons on Sumerian clay
tablets at Uruk ~3500-3350 BCE. claim[3] The oldest surviving wheel is the Ljubljana
Marshes Wheel (~3130 BCE). claim[3] The wheel evolved from rollers (round logs) used to
move heavy objects. claim[3]

Why it mattered: a wheel reduces friction dramatically. Example from the source: dragging
100 kg for 10 m at μ=0.5 costs 4905 J; the same load on 4 wheels (μ=0.25, 1000 mm wheel,
50 mm axle) costs 123 J — 1/40 of the work. claim[3]

Spoked wheel: invented ~2000 BCE (Sintashta culture, Krivoye Lake); enabled lighter, faster
vehicles and chariots. Iron rim on Celtic chariots in the 1st millennium BCE. claim[3]

Diffusion:
- China: wheel tracks ~2200 BCE (Pingliangtai, Longshan); spoked wheels by 2000-1500 BCE
  (Qinghai); wheeled vehicles introduced from the west. claim[3]
- Britain: earliest complete wheel ~1100-800 BCE (Must Farm). claim[3]
- Americas: wheeled toys found (~1500 BCE, Mesoamerica) but no practical wheel use before
  European contact, because there was no suitable draft animal (bison not domesticable,
  llama not physically suited to pulling). claim[3]
- Sub-Saharan Africa: wheel barely used for transport until the 19th century except
  Ethiopia and Somalia; ceremonial use in Dahomey from the 18th century. claim[3]
  claim[26]
- Australia: no wheels.

Effect on speed/load: a cart or wagon moves at ~30-70 km/day depending on road, animal and
load; a chariot (spoked, light) is much faster and was the dominant war vehicle ~2000-1200
BCE. claim[3] claim[16]

**Wheelbarrow.** Chinese invention (Han dynasty, 1st-2nd c. CE, "wooden ox"); European
wheelbarrow from ~12th-13th c. CE. Lets one person move a load that previously needed two
or a draft animal. claim[3] claim[24]

### 3.2 Roads and bridges

**Roads.** The constraint roads remove is *weather and terrain*: an unpaved track becomes
impassable in rain or mud; a paved road is passable year-round and permits wheeled
vehicles.

- Roman roads: from ~300 BCE; 29 great military highways radiating from Rome, 372 great
  roads connecting 113 provinces; >400,000 km total, >80,500 km stone-paved. Width 8-12
  Roman feet (~2.4-3.6 m) minimum; paved with local stone or volcanic rock on a rubble
  bed, cambered for drainage, flanked by footpaths and ditches. claim[7]
- Inca roads (Qhapaq Ñan): 30,000-40,000 km (Hyslop recorded ~23,000 km) across 4,000 km
  north-south, with no wheeled vehicles and no draft animals; paved where needed, with
  suspension bridges and tambos (storehouses) every 20-30 km. claim[22]
- Other: Persian Royal Road (~2500 km, Achaemenid); Chinese imperial roads; Mughal Grand
  Trunk Road. (transport note)

**Bridges.** Stone arch (Roman, ~2nd c. BCE onward), wooden beam, pontoon (floating), and
suspension (Inca rope bridges, Chinese chain bridges). A bridge removes the *ford*
constraint: rivers can be crossed at any water level and with wheeled vehicles. Roman
bridges often still stand (Pont du Gard, Alcantara). claim[7] claim[23]

### 3.3 Boats and ships

Water transport is the cheapest per tonne for bulk cargo and the only way to cross oceans.

**Hull construction.** Dugout (hollowed log), plank (sewn or nailed), skin (coracle, kayak,
umiak), reed (papyrus, totora). Sewn-plank boats (Indian Ocean, East Africa) and nailed
carvel (Mediterranean, Roman) are later developments. claim[17]

**Propulsion.** Paddle, oar, sail, and (later) engine. Oared galleys (Mediterranean,
Roman, Viking) are fast in calm or in battle but need large crews; sailing ships are slow
but cheap and can carry cargo. claim[17]

**Regional types.**
- Polynesian double-hulled canoes and outriggers: settled Remote Oceania; ~4 knots average
  on long crossings; could sail 3,000+ km. claim[10] (transport note) claim[9]
- Dhow (lateen/settee sail, Indian Ocean): monsoon trade between Arabia, India, East
  Africa. claim[9]
- Junk (China): developed ~200 CE; battened lug sail, watertight bulkheads, stern rudder;
  carried large crews and cargo on the South China Sea and Indian Ocean. claim[9] claim[18]
- Longship (Viking): shallow draft, could be rowed or sailed; raided and traded across
  the North Atlantic and into Russia. claim[9]
- Galley (Roman/Mediterranean): oared warship; dominated Mediterranean warfare for
  millennia (estimate). claim[7] claim[17]

**Speed.** Sailing ship 100-250 km/day depending on wind and route; ocean crossing weeks to
months. See `../information/transport.md` master table. claim[9] (transport note)

### 3.4 Sails and sailing

A sail converts wind to forward motion. The key property is *point of sail*: how close to
the wind a ship can sail.

- **Square sail.** Egyptian depictions ~3200 BCE; Sumerian ~same time. Drives a ship
  downwind or on a broad reach; cannot sail close to the wind. claim[8] claim[17]
- **Lateen sail.** Triangular, on a long yard; emerged ~2nd c. CE in the Mediterranean;
  became common 5th c. CE. Lets a ship sail closer to the wind than a square sail, at
  similar or lower cost. claim[8]
- **Crab claw / tanja / junk rig.** Austronesian invention, proto-words ~3000 BCE; spars
  support both upper and lower edges of the sail; made of pandan leaves; enabled
  open-ocean sailing and the Austronesian expansion across half the globe. claim[8]
- **Junk rig (battened lug).** Chinese; efficient, easy to reef, can be sailed by a small
  crew. claim[8] claim[18]

Effect: a square sail lets a ship move against a current (Nile); a fore-and-aft rig
(lateen, crab claw, junk) lets a ship beat to windward and so make long ocean passages
independent of following winds. claim[8]

### 3.5 Navigation

Navigation is the technology of *knowing where you are* and *choosing a course*. It removes
the *sight of land* constraint.

- **Celestial.** Stars (Ursa Major, Pleiades, pole stars) used since Minoan times; Polynesian
  wayfinding used stars, swells, birds, and star charts memorised as songs. claim[9]
  claim[10] (transport note)
- **Instruments.** Astrolabe (medieval Islamic, derived from Greek; latitude at sea)
  claim[29]; cross-staff / Jacob's staff (14th c.); sextant (18th c.); sounding weight/line
  (Phoenician/Carthaginian). claim[9]
- **Compass.** Magnetic compass developed in China 1040-1117 CE for navigation; true
  mariner's compass in Europe by ~1300 CE. Lets a ship hold course in overcast weather.
  claim[9] claim[30]
- **Charts.** Portolan charts (Italy, end of 13th c.); nautical charts and sailing
  directions since 6th c. BCE. claim[9]
- **Monsoon knowledge.** Indo-Pacific navigators used fairly constant monsoon winds to time
  one-way voyages twice a year. claim[9]
- **Sunstone.** Viking use of Iceland spar to locate the sun in overcast conditions
  (contested). claim[9]

### 3.6 Horses, saddles, stirrups, bits

**Domestication.** Modern domestic horses descend from a single domestication event in the
Pontic-Caspian steppe (Volga-Don region) ~2200 BCE; spread rapidly across Eurasia. Earlier
Botai culture (Kazakhstan, 3700-3500 BCE) managed horses but did not contribute to modern
domestics. claim[4]

**Riding equipment timeline.**
- Bit (mouthpiece) and bridle: the basic control device for a ridden horse. Early bronze
  bits (Luristan, ~1000 BCE) are the earliest clear evidence; bit wear on horse teeth is
  used as evidence of early riding (Botai). Without a bit, riding is limited to
  short-distance or pad-based control. claim[28]
- Saddle-like pads with breast pads and cruppers: Assyrian cavalry ~700 BCE. claim[27]
- Solid saddle tree: necessary before true stirrups (distributes rider's weight). claim[5]
  claim[27]
- Toe loop (India, 2nd c. BCE, possibly 500 BCE): earliest foot support. claim[5]
- Paired stirrups: invented in China (Jin dynasty) 4th c. CE (figurine 302 CE, double
  stirrups by 415 CE); widespread in China by 477 CE; spread across Eurasia via nomads by
  7th-8th c. CE. claim[5]
- European adoption: Avar (Central Asian) iron stirrups in Hungary by 7th c.; western
  Europe by 8th c.; Scandinavia 8th-10th c. claim[5]

Effect of stirrups: greater rider stability; a rider could deliver a blow using the weight
and momentum of horse and rider; enabled heavy cavalry. (Contested: whether stirrups caused
feudalism or merely reduced falls; see Great Stirrup Controversy.) claim[5]

**Horse as logistics.** A riding horse does ~50-80 km/day routine; a relay horse 100-400
km/day (see `../information/transport.md`). Horses also pull ploughs, wagons and chariots.
The chariot (spoked wheel + horse) dominated warfare ~2000-1200 BCE, spreading from the
steppes to Greece, Egypt, Mesopotamia and China within ~500-1000 years. claim[4] claim[16]

For simulation: the saddle tree is a prerequisite for stirrups; the bit is a prerequisite
for controlled riding; neither is an accessory. A culture can have horses without any of
these, in which case horses are pack/meat animals only.

## 4. Slice through the ages

### Prehistory (before writing, before ~3000 BCE)
- Hoe and digging stick everywhere agriculture exists. claim[1]
- Ard by ~6th millennium BCE in Mesopotamia/Indus, once oxen domesticated. claim[1]
  claim[25]
- Wheel by ~3500 BCE in the Mesopotamia/Caucasus/Eastern Europe zone. claim[3]
- Sails by ~4th millennium BCE (Egypt, Sumer); possibly earlier (Ubaid,
  Cucuteni-Trypillia) (estimate). claim[8]
- Boats: dugout, reed, skin; sewn plank later. claim[17]
- Irrigation begins in Mesopotamia/Egypt (small-scale canals, flood recession). claim[11]
  (agriculture note)
- Horses hunted for meat; not yet domesticated. claim[4]
- Stone/bone tools dominate; no metallurgy; ceramics only in East Asia (~20,000 BP) and
  (later) the Near East. (materials-and-tools note)

### Ancient (3000 BCE - 500 CE)
- Wheel spreads: China ~2200 BCE, Britain ~1100 BCE; no practical use in Americas. claim[3]
- Chariot (spoked wheel + horse) ~2000 BCE, spreads across Eurasia. claim[4] claim[16]
- Horse domestication ~2200 BCE (Pontic-Caspian). claim[4]
- Irrigation states (Mesopotamia, Egypt, Indus, China): yields 1-2 t/ha; salinization
  begins. claim[11] (agriculture note)
- Roman roads begin ~300 BCE; by peak, 400,000+ km. claim[7]
- Mouldboard plough invented in China (Han, 1st-2nd c. CE). claim[1]
- Horse collar invented in China (~5th c. CE, Northern Wei). claim[6]
- Lateen sail emerges (2nd c. CE Mediterranean). claim[8]
- Stirrups invented in China (4th c. CE). claim[5]
- Navigation: celestial, sounding weights, monsoon knowledge. claim[9]
- Watermills: Roman (Vitruvius, 1st c. BCE) and Chinese (Han). claim[20]
- Bridges: stone arch (Roman, ~2nd c. BCE onward). claim[23]

### Medieval (500-1500 CE)
- Horse collar reaches Europe (~1000 CE); horseshoes spread; heavy plough on heavy soils.
  claim[6] claim[13]
- Stirrups spread across Eurasia to Europe (7th-8th c.). claim[5]
- Irrigation and terracing mature (Bali, Ifugao, Andes). claim[11] claim[12]
  (agriculture note)
- Watermills and windmills spread in Europe. claim[20] claim[21]
- Inca roads and suspension bridges; chasqui relay. claim[22]
- Junk and dhow dominate Indian Ocean trade. claim[9] claim[18]
- Compass developed in China for navigation (1040-1117 CE) and portolan charts (13th c.)
  let ships leave sight of land. claim[9] claim[30]
- Astrolabe in common use at sea (medieval Islamic, derived from Greek). claim[29]
- Qanats widespread in Iran/Central Asia. claim[19]
- Wheelbarrow in Europe from the 12th-13th c. claim[24]

### Early modern (1500-1800)
- New World crops (potato, maize, cassava) enter Old World diets. claim[2]
  (agriculture note)
- Caravel and lateen; Portuguese systematic navigation. claim[8] claim[9]
- Roads: European state road building; French posting houses. claim[7]
  (transport note)
- Agricultural revolution: yields rise toward 2 t/ha in advanced regions. claim[2]
  (agriculture note)

### Modern (1800-present)
- Mechanisation (tractors, steel ploughs), synthetic fertiliser, plant breeding: yields
  3-10x pre-industrial. claim[2] (agriculture note)
- Railways and steamships replace animal traction for long-distance transport. claim[7]
  (transport note)
- This note focuses on pre-industrial mechanisms; modern figures are context only.

## 5. Regional gamut

### Africa
- **Sahel/savanna:** hoe cultivation, ard on light soils; sorghum/millet; animal traction
  (oxen, donkeys). claim[1] claim[14]
- **West Africa:** yam (labour-intensive, staking); limited wheel use until 19th c.
  (ceremonial in Dahomey from 18th c.). claim[3] claim[26]
- **Ethiopia/Somalia:** wheel used for transport (exception in sub-Saharan Africa). claim[3]
  claim[26]
- **North Africa:** Roman roads and bridges (Carthage inherited road knowledge by Rome);
  qanats/irrigation; camel traction in arid zones. claim[7] claim[19] claim[23]
- **Navigation:** Polynesian/Austronesian reaching Madagascar (~500 CE); Arab dhow trade
  on East African coast. claim[9]
- **Pack animals:** donkey and camel dominate; no heavy draft tradition in most of
  sub-Saharan Africa. claim[14] (estimate)

### The Americas
- **Mesoamerica:** milpa (maize+beans+squash); no plough (hoe); wheeled toys but no
  practical wheel; no draft animals. claim[2] (agriculture note) claim[3]
- **Andes:** potato, quinoa on terraces and raised fields; llama/alpaca as pack animals
  (not draft); Inca roads, suspension bridges, no wheel. claim[22] claim[12]
  (agriculture note)
- **North America (eastern):** maize-beans-squash (Three Sisters), adopted late; no
  plough; travois (dog/human) for transport. claim[2] (agriculture note)

### Asia
- **China:** centre of invention for mouldboard plough (Han), horse collar (Northern Wei),
  stirrups (Jin), compass (Song), junk (Han); wheel introduced from west; irrigation and
  terracing; rice intensification. claim[1] claim[3] claim[5] claim[6] claim[8] claim[9]
  claim[18] claim[30]
- **India:** ard (Indus valley, ~6th millennium BCE); toe-stirrup precursor; tank
  irrigation; water buffalo traction; chariot (Vedic). claim[1] claim[5] claim[11]
  (agriculture note)
- **Southeast Asia:** wet and dry rice; swidden; outrigger canoes, tanja/junk sails. claim[8]
  claim[9]
- **Middle East/Central Asia:** irrigation (qanats), ard, chariot, horse collar (via
  Silk Road), camel traction. claim[1] claim[6] claim[19] claim[23]

### Europe
- **Mediterranean:** dry farming, ard, square sail, galley, celestial navigation. claim[1]
  claim[8] claim[9]
- **Northwest Europe:** heavy plough, mouldboard, horse collar, horseshoe, three-field
  rotation; Roman roads. claim[1] claim[6] claim[7]
- **Scandinavia:** longship, sunstone navigation, iron stirrups (10th c.). claim[5] claim[9]

### Oceania
- **Polynesia:** double-hulled canoes, crab-claw sails, star navigation; settled Remote
  Oceania 1000-1300 CE. claim[9] claim[10] (transport note)
- **Hawaii:** irrigated taro (pondfields), outrigger canoes; see `../economy/agriculture.md`.
  claim[9]
- **Australia:** no agriculture (foraging with fire-stick farming); no wheel; message
  sticks and smoke signals for communication. claim[3] (see `../information/transport.md`)
- **New Guinea:** taro/yam swidden; no domestic animals until ~3000 BP. claim[2]
  (agriculture note)

## 6. Numbers

### Tillage and traction

| Technology | When / where | Effect | Source |
|---|---|---|---|
| Hoe / digging stick | universal | no draft animal needed; human labour only | claim[1] |
| Ard (scratch plough) | ~6th millennium BCE, Mesopotamia/Indus | shallow furrow ~7-13 cm; needs cross-ploughing; 1-2 oxen; light soils | claim[1] claim[25] |
| Mouldboard (iron) | 1st-2nd c. CE, China (Han) | turns soil; drains heavy wet soils; 1-2 animals (China) vs 4-8 (Europe wooden) | claim[1] |
| Heavy plough | medieval Europe | heavy clay soils; ~8 oxen; expensive | claim[25] |
| Pair of oxen | — | ploughs 5-10 ha/yr | claim[14] |
| Horse (with collar) | — | works ~50% faster than oxen | claim[6] |
| Throat-and-girth harness | ancient | 2 horses ~1100 lb (~0.5 t) max (contested) | claim[6] |
| Horse collar | ~5th c. CE China; Europe by ~1000 CE | 1 horse ~1.5 t; full strength without choking | claim[6] |
| Horseshoe (iron, nailed) | Europe ~5th-9th c. CE (contested) | protects hoof on hard/rocky roads and wet climates | claim[13] |

### Transport

| Technology | When / where | Effect on speed/load/range | Source |
|---|---|---|---|
| Wheel (solid) | ~3500 BCE, Mesopotamia zone | reduces friction ~40x vs dragging (example) | claim[3] |
| Spoked wheel | ~2000 BCE, Sintashta | lighter, faster vehicles; chariots | claim[3] |
| Cart/wagon (draft animal) | — | ~30-70 km/day depending on road/animal/load | claim[3] claim[1] |
| Chariot | ~2000 BCE | war vehicle; spreads across Eurasia in 500-1000 yr | claim[4] claim[16] |
| Wheelbarrow | 1st-2nd c. CE China; 12th-13th c. Europe | one person moves a two-person load | claim[3] claim[24] |
| Roman roads | ~300 BCE onward | 400,000+ km total; 80,000+ km paved; year-round wheeled traffic | claim[7] |
| Inca roads | 15th c. CE | 30,000-40,000 km; no wheel; suspension bridges | claim[22] |
| Horse (riding) | — | 50-80 km/day routine; 100-400 km/day relay | (transport note) |
| Sailing ship | — | 100-250 km/day; ocean crossings weeks-months | (transport note) |
| Square sail | ~3200 BCE, Egypt/Sumer | downwind; cannot beat to windward | claim[8] |
| Lateen sail | 2nd c. CE Mediterranean | closer to wind; cheaper than square | claim[8] |
| Crab claw/tanja/junk | ~3000 BCE, Austronesian | open-ocean sailing; half the globe settled | claim[8] |
| Junk rig | China ~200 CE | efficient, easy to reef, small crew | claim[8] claim[18] |
| Compass (navigation) | 1040-1117 CE China | hold course in overcast; leave sight of land | claim[9] claim[30] |
| Astrolabe | medieval Islamic (from Greek) | latitude at sea | claim[9] claim[29] |
| Stirrups | 4th c. CE China; Europe 7th-8th c. | rider stability; heavy cavalry | claim[5] |
| Bit / bridle | Luristan ~1000 BCE (estimate) | control of ridden horse; prerequisite for riding | claim[28] |
| Saddle tree | Assyrian pads ~700 BCE; solid tree later | distributes rider weight; prerequisite for stirrups | claim[5] claim[27] |

### Irrigation, terracing and mills

| Technology | Effect | Source |
|---|---|---|
| Irrigation | 2-2.5x yield; 3x value per ha; ~1/6 of cropland | (agriculture note) claim[11] |
| Terracing | erosion control ~11.5x; runoff ~2.6x; biomass ~1.9x; steps 2-3 m x 50-80 m | (agriculture note) claim[12] |
| Raised fields (Titicaca) | potatoes 8-16 t/ha vs 1-6 flat | (agriculture note) claim[12] |
| Qanat / karez | underground channel; low evaporation; km-long | claim[19] claim[23] |
| Watermill | Roman 1st c. BCE / Chinese Han; frees human labour | claim[20] |
| Windmill | Persian 7th-9th c. CE / European 12th c. | claim[21] |

### Navigation and wayfinding

| Capability | When / where | Effect | Source |
|---|---|---|---|
| Celestial navigation | Minoan onward; Polynesian wayfinding | stars, swells, birds; no instruments | claim[9] |
| Sounding weight/line | Phoenician/Carthaginian | depth measurement near coast | claim[9] |
| Monsoon knowledge | Indo-Pacific | timed one-way voyages twice a year | claim[9] |
| Portolan charts | Italy, end of 13th c. | coastwise navigation; 13th c. onward | claim[9] |
| Sunstone (contested) | Viking, Iceland spar | locate sun in overcast | claim[9] |

## 7. What matters for a simulation

### Mechanisms worth modelling
1. **Draft animal as a multiplier.** Track animal counts and fodder demand; a settlement's
   ploughing capacity = animals x (5-10 ha/yr for oxen, ~50% more for horses with collar).
   claim[14] claim[6]
2. **Harness type as a capability switch.** Throat-and-girth (ancient) limits pulling power;
   breastcollar (China, early); horse collar (China ~5th c., Europe ~1000) unlocks full
   horse power. Switching harness changes both farm output and transport load. claim[6]
3. **Plough type by soil.** Ard on light/loam (flooded) soils; mouldboard on heavy wet
   soils (drains, earlier planting); heavy plough expensive (8 oxen). On light arid soils,
   deep ploughing desiccates and lowers yield. claim[1] claim[15] claim[25]
4. **Irrigation as a level flag.** Binary/level flag with 2-2.5x yield multiplier and a
   maintenance labour cost; salinization risk over centuries in arid zones. claim[11]
   (agriculture note)
5. **Terracing as landesque capital.** High upfront labour, persistent yield bonus on
   slopes, requires maintenance; abandonment loses bonus. claim[12] (agriculture note)
6. **Wheel + road + draft animal as a bundle.** The wheel is useless without a draft animal
   and a passable road. Model as a combined capability; the Americas had wheels but no
   bundle. claim[3]
7. **Road state.** Paved vs unpaved vs track determines whether wheeled vehicles can move
   in wet seasons; road maintenance is a state/provincial cost. claim[7]
8. **Ship + sail + navigation as a bundle.** Square sail (downwind), lateen/crab-claw/junk
   (windward), compass (overcast/night), astrolabe (latitude). Each extends range. claim[8]
   claim[9] claim[29] claim[30]
9. **Horse equipment as capability.** Bit enables controlled riding; saddle tree enables
   stirrups; stirrups enable heavy cavalry; horse collar enables farm/transport power.
   Each is a prerequisite chain. claim[5] claim[6] claim[27] claim[28]
10. **Mills as labour multipliers.** A watermill or windmill moves grinding off human
    muscle; availability depends on water flow or wind and on the (often state or
    monastic) investment in the structure. claim[20] claim[21]
11. **Pack vs draft vs sled traction.** Separate carrying, pulling and sled transport;
    a region's transport capability is the union. claim[14] claim[22]
12. **Regional technology packages.** Do not give every region every technology; the
    Americas lacked draft animals and practical wheels; sub-Saharan Africa lacked wheels
    until the 19th c.; Oceania had no agriculture in Australia. claim[3] claim[26]
13. **Navigation tier.** A culture's best instrument (none / celestial / compass /
    astrolabe) determines whether open-ocean voyages are possible. claim[9] claim[29]
    claim[30]

### What to simplify
- Use a few **tool archetypes** (hoe, ard, mouldboard, heavy plough) with parameters
  (soil suitability, draft animal count, cost) rather than individual designs. claim[1]
- Model **traction** as animal count x efficiency factor by harness type; ignore breeds
  and individual animal variation. claim[6] claim[14]
- Model **roads** as a network with a surface type (track / gravel / paved) and a
  maintenance cost; ignore exact construction layers. claim[7]
- Model **ships** by a hull type and a sail type with a speed range and a windward
  capability flag; ignore rigging detail. claim[8]
- Model **navigation** by the best instrument available to that culture (none / celestial /
  compass / astrolabe) determining whether open-ocean voyages are possible. claim[9]
- Model **crop improvement** as a yield trajectory per crop per region, not genetics. claim[2]
  (agriculture note)
- Model **mills** as a labour-saving device with a capacity (kg grain/day) and a power
  source requirement; ignore gearing. claim[20] claim[21]
- Model **pack animals** as a carrying capacity (kg) and a range, separate from draft.
  claim[22]

### What to ignore (for this purpose)
- Exact metallurgy, alloy composition, forge techniques. claim[1]
- Individual road engineering (groma, surveying) and bridge design details. claim[7]
  claim[23]
- Ship construction details (carvel vs clinker, frame-first vs shell-first). claim[17]
- Exact sail aerodynamics; use windward capability flag and speed range. claim[8]
- Modern machinery (tractors, combines) unless the simulation reaches the industrial era.
- Magic (per project vision, a configuration layer, not a hard-coded exception).

### Concrete numbers / priors
- Ard: 1-2 oxen; shallow furrow ~7-13 cm; light/loam soils. claim[1]
- Mouldboard: 1-2 animals (curved, China) to 4-8 (straight wooden, Europe). claim[1]
- Pair of oxen: 5-10 ha/yr. claim[14]
- Horse with collar: ~50% faster than oxen; ~1.5 t pulling capacity (contested). claim[6]
- Throat-and-girth: ~0.5 t for two horses (contested). claim[6]
- Wheel friction reduction: ~40x (example: 4905 J to 123 J). claim[3]
- Roman roads: 400,000+ km total; 80,000+ km paved. claim[7]
- Inca roads: 30,000-40,000 km. claim[22]
- Irrigation multiplier: 2-2.5x yield; 3x value. (agriculture note)
- Terracing erosion control: ~11.5x. (agriculture note)
- Sailing ship speed: 100-250 km/day. (transport note)
- Riding horse: 50-80 km/day routine. (transport note)
- Stirrup invention: 4th c. CE China; Europe 7th-8th c. claim[5]
- Horse collar: ~5th c. CE China; Europe by ~1000 CE. claim[6]
- Compass: 1040-1117 CE China. claim[9] claim[30]
- Lateen sail: 2nd c. CE Mediterranean. claim[8]
- Square sail: ~3200 BCE Egypt/Sumer. claim[8]
- Spoked wheel: ~2000 BCE. claim[3]
- Solid wheel: ~3500 BCE. claim[3]
- Horse domestication: ~2200 BCE Pontic-Caspian. claim[4]
- Watermill: Roman 1st c. BCE / Chinese Han. claim[20]
- Windmill: Persian 7th-9th c. CE / European 12th c. claim[21]
- Qanat: underground, km-long, low evaporation. claim[19]
- Astrolabe: medieval Islamic (from Greek). claim[29]

## 8. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:
- `tillage-and-traction.md` - hoes, ards, mouldboards, heavy ploughs, harnesses,
  horseshoes, animal traction.
- `irrigation-and-terracing.md` - water control, qanats, terraces, raised fields,
  landesque capital.
- `wheeled-transport.md` - wheel, carts, wagons, chariots, roads, bridges.
- `water-transport.md` - hulls, oars, sails, rigs, ship types, ports.
- `navigation.md` - celestial, instruments, compass, charts, wayfinding traditions.
- `equine-technology.md` - domestication, saddles, stirrups, bits, cavalry, logistics.
- `crop-improvement.md` - selection, landraces, varieties, climate niches.
- `mills-and-mechanical-power.md` - querns, watermills, windmills, fulling, sawmills.

The note currently covers all of these in one pass; split out a sub-note when it needs
more depth.