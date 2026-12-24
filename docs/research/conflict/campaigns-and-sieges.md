# Campaigns and sieges

> Research note, not a specification. How wars were actually fought - campaign
> seasons, marching, supply and foraging, attrition and disease, battles and why
> armies win or lose, sieges, fortifications - with numbers and sources, so a
> world simulation can pick mechanisms that produce believable campaigns of
> believable length and cost. Figures tagged `(estimate)` or `(contested)` are
> not direct measurements. Sources are keyed in
> `campaigns-and-sieges-sources.md`; a bracketed number such as `[1]` refers to
> that entry. Companion notes are cited as `[transport note]`, `[mobilization
> note]`, `[state-formation note]` and `[conquest note]`.

Companion notes: [`mobilization-and-armies.md`](mobilization-and-armies.md),
[`conquest-and-occupation.md`](conquest-and-occupation.md),
[`diplomacy-and-treaties.md`](diplomacy-and-treaties.md).

Units: km/day for march rates; kcal/day for rations; litres/day for water;
days, weeks, months for durations; percent of force for casualties and
losses; currency as in the source. Tags `[1]`-`[6]` refer to the annotated
source list.

## 0. Summary

1. **An army is a moving stomach.** Logistics, not tactics, set the size,
   speed and reach of premodern forces. Neolithic raiding parties had a radius
   of action of only 80-90 km; Assyria could operate 500 km from base by 700
   BCE [1].
2. **March rate is ~10-25 km/day for an army** (medieval European
   ~15-25 km/day), not a man. A single infantryman walks 30-40 km/day; an army
   with baggage, artillery and a train marches 10-25 km/day [1][transport note].
3. **A soldier needs ~3,000-3,500 kcal/day and 3-5 L of water; a horse,
   mule, donkey or camel needs ~5-12 kg of fodder/day, of which 1-5 kg is
   grain (oxen ~20 kg, no grain).** Water for animals dominates: a 60,000-man
   Roman army needed 95,000 L/day for men and 720,000 L/day for animals [1].
4. **Pack animals carry ~100-110 kg; ox carts carry ~540 kg but move at
   half the speed.** Alexander banned carts for mobility; pack horses
   travel 6.4 km/h for 8 h/day [1].
5. **Disease killed more soldiers than combat.** The Royal Navy 1774-1780:
   18,545 died of disease vs 1,243 killed in action; scurvy alone [1].
6. **Campaigns ran in seasons.** In the 17th century armies marched 3 days
   and rested the 4th; winter quarters were normal; a siege could freeze an
   army in place for months [1].
7. **Attrition, not battle, usually decided wars.** Battles were short
   (hours to a day); campaigns were decided by supply, disease, desertion
   and the culminating point [1][4].
8. **Battles were often indecisive.** Keegan's definition: "the moral then
   physical disintegration of one or the other" of two armies; many
   engagements produced no clear winner, and pursuit, not the clash, caused
   the heavy losses [4].
9. **Sieges were the centre of medieval and early-modern war.** Medieval
   campaigns were "a succession of sieges"; a siege could last weeks to
   years and was decided by starvation, disease or relief [1][2].
10. **Fortifications evolved with weapons.** Earthworks and stone walls
    gave way to the trace italienne and then to artillery-resistant forts;
    type of fortification determined siege length [3].
11. **Costs were enormous and often bankrupted states.** Mercenary armies
    bankrupted the Spanish Empire repeatedly; 60,000 men plus camp followers
    (90,000 rations) needed 61 tonnes of bread per day [1].
12. **Non-Europeans fought different wars.** Aztecs moved at 19 km/day with
    a combat radius of 58 km; Mongols lived off horse herds and needed
    grassland; Mesoamerica had no draft animals or wheels [1].
13. **Naval and amphibious logistics often decided sieges.** Relief by sea,
    blockades and the cost of shipping grain (Egypt-Rome cheaper than
    80 km by road) made control of coasts and rivers as important as
    control of fields [1].
14. **Morale breaks before bodies do.** Armies usually lost few in the clash
    and many in the rout; pursuit, not combat, produced the dead [4].

## The problem

A simulation that only records "a battle happened" or "a city fell" has
skipped the questions this note exists to answer: why an army could not
reach a city in time, why a siege lasted three months, why a campaign
ended in autumn, why a smaller force won, and why a victorious army then
dissolved. Campaigns and sieges are the mechanism by which states turn
resources into territory (or fail to), and their length, cost and outcome
are governed by logistics, season, terrain and morale far more than by
tactics.

The useful quantities for a simulation are:

- **Army size** (combatants and camp followers).
- **March rate** (km/day, loaded).
- **Supply radius / combat radius** (km, days of carried food).
- **Daily needs** (kcal, water, fodder per soldier/animal).
- **Campaign season** (start, end, winter quarters).
- **Attrition rate** (disease, desertion, starvation per month).
- **Battle outcome** (win/lose/draw, losses, pursuit losses, morale break).
- **Fortification level** (none, earthwork, stone wall, trace italienne,
  modern).
- **Siege duration** (days to capitulation/relief).
- **Cost** (pay, food, fodder, transport, ammunition).
- **Naval reach** (whether relief/supply by sea is possible).
- **Morale/cohesion** (when an army breaks and routs).

## Master table: how armies moved

| Era / force | Speed (km/day) | Supply mode | Notes |
|-------------|----------------|-------------|-------|
| Neolithic raiding party | raid radius 80-90 km | forage, carry | small; no large forces possible [1] |
| Assyrian army (700 BCE) | up to 500 km from base | depots, forage | up to 50,000 men [1] |
| Alexander's army | ~25-40 (infantry, estimate) | pack horses/mules, depots | no carts; 110 kg per pack animal [1] |
| Roman legion | ~20-25 loaded (estimate) | contubernium mule, 5-18 days rations | 3,400 kcal/day; water 95,000 L/day for 60k [1][transport note] |
| Aztec xiquipilli | ~19 | porters (23 kg each) | no wheels, no draft animals; 58 km radius [1] |
| Mongol horde | variable; needs grassland | horse herds, milk/blood, forage | winter-capable where grazing exists [1] |
| Inca (15th c.) | orders/troops via roads | qullqa storage, mit'a labour | 30,000-40,000 km of roads [transport note][mobilization note] |
| Medieval European | ~15-25 (estimate) | forage, markets, wagons (1/15 men) | 3 days march, 1 rest; camp followers 0.5-1.5x [1] |
| African (Asante/Dahomey) | along caravan/trade routes | porters, canoes, forage | water and fodder set the pace [1][mobilization note] |
| Polynesian (canoe) | 150-250 km/day by sea | canoe, stored food | island raiding and migration, not land armies [transport note] |
| Spanish Road (1567-1620) | 22-31 (1,100 km in 5-7 weeks) | depots, paid purchase | troops Milan-Brussels [1] |
| Ottoman army | ~23 (970 km in 6 weeks) | 40 depots, biscuit + mutton | Constantinople-Buda [1] |
| Napoleonic Grande Armee | 20-30 | forage + depots + vouchers | 2,500 of 4,500 wagons = ammo [1] |
| Wellington (Peninsular) | variable | Lines of Torres Vedras, scorched earth | 1810-1811 [1] |

## Slice through the ages

### Prehistory (before writing)

Warfare begins with sedentism. Kelly's argument: Paleolithic hunter-gatherers were
too sparse and mobile for organised war; "Paleolithic warlessness" ended when
settlement and storage made raiding profitable [5]. Early evidence is
ambiguous: Jebel Sahaba (Sudan, 13,000-14,000 years ago) has projectile
points in 24 of 59 skeletons, now read as recurrent, sporadic violence rather
than one battle [5]; Nataruk (Kenya, ~10,000 years ago) shows lethal trauma
but its interpretation is contested [5].

- **Raids, not campaigns.** Prehistoric war was small-scale, short-range and
  often ritualised: ambushes, raids for women, food or prestige, headhunting,
  captive-taking. No supply trains, no sieges beyond a hamlet's palisade.
- **No fortifications worth the name** in mobile societies; stockades and
  ditches appear with villages. The absence of walls in the Paleolithic is an
  efficiency argument, not evidence of peace [5].
- **Chimpanzee precedent:** organised territorial violence in our closest
  relatives supports a biological capacity, but the scale is ecological [5].
- **Technology:** spears, bows, slings, clubs.
- **Non-state warfare elsewhere:** Aboriginal Australian war parties were
  small, kin-based and fought over territory, women and revenge; Polynesian
  and Maori warfare was chiefly, ritualised and often about status and land;
  in both cases there were no large standing forces and control was personal
  and fragile [state-formation note][mobilization note].
- **Circumscription** (Carneiro): warfare produces subjugation only where
  land is hemmed in (valleys, islands); where people can flee, conquest does
  not stick [state-formation note].

### Ancient (c. 3000 BCE - 500 CE)

States made sustained campaigns possible: roads, depots, standing armies.

- **Assyria** (by 700 BCE) fielded up to 50,000 men with iron weapons and
  cavalry, operating up to 500 km from base [1].
- **Xerxes** (480 BCE) moved a massive army supported by a fleet, with
  pre-stocked depots of food, water and fodder [1]. **Alexander** (325 BCE)
  was supported by a fleet, but his crossing of the Gedrosian desert nearly
  came to grief when the fleet carrying food and water was delayed by the
  southwest monsoon [1].
- **Alexander** banned carts for speed; pack horses carried 110 kg at 6.4 km/h
  for 8 h/day, ox carts 540 kg at 3.2 km/h for 5 h/day [1].
- **Rome:** each 8-man contubernium had a mule carrying tent, tools and a
  handmill, plus 5 days' rations (~200 kg total); a second mule added 11-13
  days. Ration ~3,400 kcal/day. A 60,000-man army needed 95,000 L water/day
  for men and 720,000 L for animals [1]. Roads (90,000 km by Diocletian) aided
  supply trains and mail, but sea was far cheaper: a tonne of grain cost less
  to ship Egypt-Rome than to move 80 km by road [1].
- **Hellenistic siegecraft** used torsion artillery needing special ropes;
  Rhodes collected 680 kg of women's hair for one campaign, and fired 2,300
  missiles in one night at the Siege of Rhodes (305 BCE) [1].
- **Mesoamerica:** no wheels or draft animals; by 1150 BCE the Olmecs were
  making obsidian weapons that were neither hunting tools nor farm tools [1].
  Aztec xiquipilli of 8,000 men moved at 19 km/day with porters carrying 23
  kg each, giving a combat radius of ~58 km in hostile territory [1].
- **China:** the 600 CE disaster of Zheng Rentai - 14,000 cavalry consumed
  their supplies, ate their horses, then each other; 800 survived [1]. The
  Chinese (and the Maurya in India) also built road networks [1].
- **India:** Mauryan armies (infantry, cavalry, elephants, chariots) are
  attested; in later Indian states, banjaras (mobile grain merchants) supplied
  armies, oxen carried supplies, and elephants were used where roads were
  poor [1][mobilization note].
- **Logistical failure could be decisive** even when battles were not.

### Medieval (c. 500-1450 CE)

Centralised armies gave way to distributed, household-based forces; foraging
and plunder became normal.

- **Feudal logistics:** magnates drew on their own resources; soldiers often
  supplied themselves by foraging or purchase; Charlemagne required 3 months'
  self-supply [1].
- **Vikings** targeted monasteries with stored surpluses and used knarr
  merchant ships to carry supplies and plunder; longships alone could not [1].
- **Mongols** travelled with horse herds, drank blood and milk, ate all parts
  of slaughtered animals, and used collapsible tents; they needed grassland
  for their horses and could operate in winter where grazing existed [1].
  Each warrior took 3-16 horses (most historians settle on 5-6); a rider with
  5 horses and 1-2 sheep was logistically self-sufficient for ~120 days of
  meat and ~280 days of airag [mobilization note].
- **Beasts of burden:** a medieval horse/mule carried ~100 kg; 1,000 animals
  needed 9,000 kg of food (4,000 kg grain). Donkey 5 kg/day (1 kg grain),
  camel 12 kg/day (5 kg grain), oxen 20 kg fodder (no grain), 1,000 cattle
  fed 14,000 men for ~10 days [1].
- **Water transport** was preferred where available; Sub-Saharan Africa used
  canoes on lakes and rivers [1].
- **Crécy (1346):** English archers may have shot up to half a million
  arrows in a seven-week campaign [1].
- **Medieval campaigns were designed around sieges.** Fortifications
  (motte-and-bailey, stone keeps, concentric castles) made quick assault
  impractical; war became a sequence of sieges [1][2].
- **African empires (Mali, Songhai, Asante, Oyo, Dahomey):** armies moved
  along trade and caravan routes; porters and canoes carried supplies; states
  on trade nodes; water and fodder set the pace. Asante fielded up to 80,000;
  Dahomey used ~10,000 porters for an army a third smaller [1][mobilization
  note].
- **Southeast Asia:** elephant warfare where roads were poor; levies; (estimate)
  [mobilization note].
- **Oceania:** no large land armies pre-contact; war was raiding, ritual and
  chiefly; Polynesian voyaging canoes moved people and goods at 150-250
  km/day but campaigns were small and personal [transport note]
  [state-formation note].

### Early modern (c. 1450-1800)

Army sizes rose an order of magnitude (to 100,000+), breaking the foraging
model.

- **1530-1710:** European forces grew tenfold as states taxed more and built
  roads; mercenaries dominated and were paid by the state (bankrupting Spain
  repeatedly) [1].
- **Camp followers** ran 0.5-1.5x the army; baggage trains averaged one wagon
  per 15 men; artillery moved at half the army's speed and needed hundreds of
  horses [1].
- **Spanish Road (1567-1620):** 1,100 km Milan-Brussels in 5-7 weeks [1].
- **Ottomans:** 970 km Constantinople-Buda in 6 weeks from 40 depots; biscuit
  (no grinding, less spoilage) plus mutton [1].
- **Le Tellier/Louvois reforms (France, 1640s-1690s):** paid rations (2 lb
  bread/hardtack per day), magazines, convoys, vehicle parks, frontier
  magazines holding months of supply [1].
- **Mons (1684)** could not be besieged for lack of forage; in 1691 Louvois
  pre-bought 900,000 rations of fodder [1].
- **Bread math:** 60,000 men + camp followers = 90,000 rations; at 0.68 kg
  bread each = 61 tonnes/day; 60 ovens, 240 bakers, 500 bricks/oven, 1,400
  cartloads of fuel per month [1].
- **Marlborough (1704):** 400 km march Netherlands-Danube on gold-paid
  supplies at fair prices; arrived ready to fight at Blenheim [1].
- **Scorched earth:** Wellington's Lines of Torres Vedras (1810) plus
  devastation north of them denied Massena supplies and froze the French [1].
- **Indecisiveness** of the period's campaigns was largely a supply problem [1].
- **Mughal India:** armies supplied by banjaras (mobile merchants); oxen
  carried supplies; elephants where roads were poor [1][mobilization note].
- **Qing and Russian expansion:** banner garrisons and Cossack ostrog (fort)
  networks; settler colonization of frontiers [conquest note].

### Modern (c. 1800-present, brief)

- **Napoleon** made logistics strategy: dispersed corps to forage, 2,500 of
  4,500 wagons for artillery ammo, 60-80 rounds per man, divisional reserve of
  97,000 rounds; allies pre-stocked depots (Ulm 1805, Passau, Vienna) [1].
- **1812:** supply lines from Vilna to Moscow, every wagon procured by force,
  versus Cologne-Paris on bills of exchange [1].
- **Technology:** canning (1809/1810), refrigeration, steamships, railways,
  motor vehicles, aircraft. Railways could not support an advancing army unless
  it advanced along existing track [1].
- **WWI:** bolt-action rifles, machine guns and quick-firing artillery sent
  ammunition consumption soaring; the industrial war economy [1].
- **Disease:** Royal Navy 1774-1780: 175,990 recruited, 18,545 died of
  disease (mainly scurvy), 1,243 killed; lemon juice (1794-1813) cut sick
  rate from 1 in 4 to 1 in 10.75 and death rate from 1 in 86 to 1 in 143 [1].

## Mechanisms in detail

### Campaign seasons and marching

- **Season, not strategy, set the calendar.** Grass for horses, dry roads for
  wagons, and harvests for forage all peaked in late spring to autumn.
  Winter quarters were the norm; a force caught in winter without shelter
  starved or froze.
- **March rhythm:** 3 days marching, 1 day rest was typical in the
  seventeenth century [1].
- **Pace:** a man walks 30-40 km/day; an army with train does 10-25. The gap
  is the baggage, the slowest element (artillery at half speed) and the need
  to forage off the line of march [1][transport note].
- **Philip II of Macedon banned carts** to keep speed; Alexander inherited
  the practice [1].
- **Seasonal hard stop:** an army without winter quarters or stored supplies
  in cold climates faced starvation; spring offensives were the norm.

### Logistics and supply

Three supply modes, in increasing reliability and cost [1][6]:

1. **Forage / live off the land** - free, fast to start, but caps army size by
   local productivity and devastation; decisions follow food, not strategy.
2. **Purchase / markets** - requires money, roads, willing sellers; Marlborough
   paid in gold at fair prices.
3. **Depots / magazines / convoys** - reliable and scalable, but needs
   infrastructure, planning and guards; Louvois's system.

A fourth mode in some societies: **state-organised tributary supply** (Aztec
tribute towns, Inca qullqa storage, Roman annona, Mongol relay stations).

### Grain, fodder and water

- **Human ration:** ~3,000-3,500 kcal/day in well-supplied armies (Roman
  3,400); medieval rations were 2 lb bread/hardtack (~0.9 kg) plus protein
  when available [1].
- **Animal fodder:** a horse/mule carries ~100 kg and eats several kg of
  grain/day; camel 12 kg/day (5 grain); donkey 5 kg/day (1 grain); oxen 20 kg
  fodder, no grain but must graze [1].
- **Water:** 3-5 L/man/day drinking plus cooking; animals need far more.
  Roman 60,000 men: 95,000 L men, 720,000 L animals per day [1]. In arid
  regions and sieges, water, not food, is the binding constraint.
- **Firewood:** Caesar treated a shortage of firewood as dangerous as
  water or fodder; 60 ovens burned 1,400 cartloads of fuel per month [1].
- **Transport capacity:** pack horse/mule/camel ~100-110 kg; ox cart ~540 kg
  but 3.2 km/h for 5 h/day vs 6.4 km/h for 8 h/day [1].

### Foraging and living off the land

- **Foraging radius** around a camp was limited; an army stripped its
  surroundings quickly, forcing movement.
- **Pillage** was the default in enemy territory and was economically rational
  for the attacker, but it devastated the tax base the conqueror later wanted
  [1].
- **Scorched earth** by the defender (Wellington, Russians 1812) could make
  invasion impossible regardless of battlefield success [1].

### Attrition, disease and desertion

- **Disease was the greatest enemy.** Crowded camps, bad water, scurvy,
  malaria, dysentery; armies routinely lost more men to sickness than to
  combat [1].
- **Royal Navy 1774-1780:** 18,545 disease deaths vs 1,243 killed [1].
- **Desertion** rose with unpaid wages, bad food and distance from home;
  government payments were often years in arrears [1].
- **Starvation** could destroy an army in days once supplies ran out (Zheng
  Rentai, 600 CE) [1].
- **Attrition was the default outcome** of a campaign; a battle was an
  interruption, not the whole war.
- **Monthly attrition (estimate):** disease 1-5% of force per month in
  campaigning season; desertion 0.5-3% per month if unpaid or far from
  home; starvation can remove 10-30% in a week once rations end. All
  tagged (estimate).

### Terrain and weather

- **Roads matter for wagons, not men.** Soldiers and pack animals used dirt
  tracks; supply trains and artillery needed roads or waterways [1].
- **Rivers** were highways (Volga, Danube, Rhine) but flood or drought
  could cut them [1].
- **Weather** turned roads to quagmires; the 1529 siege of Vienna failed
  partly because heavy rain bogged the Turkish guns [1].
- **Mountains, deserts and jungles** multiplied supply cost and could
  nullify numerical superiority.
- **Grassland** was a strategic resource for horse armies (Mongols) [1].

### Battle: decisiveness, casualties, why armies win or lose

- **Definition (Keegan):** a battle is what happens between two armies leading
  to "the moral then physical disintegration of one or the other" - but such
  clean outcomes are rare [4].
- **Many engagements were indecisive.** Skirmishes and meeting engagements
  far outnumbered decisive battles; many "battles" lasted hours, with the
  real damage done in pursuit [4].
- **Why armies won:** usually not numbers alone. Common factors: morale and
  cohesion, terrain and position, surprise, leadership, discipline, logistics
  (who could feed and move), and the enemy's mistakes. Technology mattered
  increasingly (gunpowder, artillery).
- **Casualties (estimate):** in premodern battles the engaged force often lost
  5-15% in the clash itself; pursuit could raise this sharply; routs were
  where armies died. Some ancient battles saw 20-40% (contested). Mark all
  such figures as estimates.
- **The culminating point (Clausewitz):** every offensive loses strength as
  it advances; past the culminating point, attack becomes defence. Supply
  lines stretch, troops tire, and the defender's shorter lines bite back [1].
- **Numbers could be overcome** by position, morale and discipline; a smaller
  fresh force often beat a larger exhausted one.
- **Pursuit, not combat, decided.** The side that broke first usually lost
  few in the clash but many in the rout; cavalry pursuit was the killer.

### Morale, cohesion, and why armies break

- **Morale is a resource** that depletes with hunger, fatigue, casualties,
  bad news, and distance from home, and recovers with rest, pay, victory
  and leadership.
- **Armies break before they are destroyed.** A force at 70-80% strength
  that believes it is losing may rout; a force at 50% that believes it is
  winning may hold.
- **Cohesion depends on identity:** kin, regiment, religion, pay, and the
  presence of a leader. Mercenaries and levies break sooner than
  professionals; slave-soldier corps (mamluks, janissaries) were famous
  for cohesion [mobilization note].
- **Pursuit converts a defeat into a disaster.** Heavy losses happen after
  the clash, when a broken army runs and is chased [4].

### Fortification types

From [3], by era and region:

- **Prehistoric:** palisades, ditches, hillforts (earth and timber);
  efficient only for settled communities [5].
- **Ancient Near East / Mediterranean:** mud-brick and stone city walls with
  towers and gates; Assyrian and Roman siegecraft evolved to defeat them [3].
- **Roman:** castra (standardised marching camps), city walls, frontier
  limes; Roman military engineering was itself a weapon [3].
- **India / Sri Lanka:** stone forts, hill forts; Mauryan and later states
  [3].
- **China:** massive city walls (rammed earth, brick) of great height and
  thickness; siege machinery common in the Warring States period [3][2].
- **Mesoamerica:** chinampas and causeways; Tenochtitlan's lake defences [3].
- **Africa:** earthworks, stockades, stone enclosures (Great Zimbabwe) [3].
- **Medieval Europe:** motte-and-bailey, stone keeps, concentric castles
  (Crac des Chevaliers), town walls; castles made sieges the norm [3].
- **Islamic world:** citadels, city walls, desert forts [3].
- **Gunpowder era:** trace italienne (star forts, low angled bastions) to
  resist cannon; Vauban and Van Coehoorn systematised siege and defence [2].
- **19th-20th century:** concrete forts, then obsolescence under heavy
  artillery and air power [3].
- **Oceania:** ring forts and palisades (Tonga from 13th-14th c.); Maori
  pa (hill forts) with ditches and palisades [mobilization note]
  [state-formation note].

Key rule: **fortification level sets siege duration.** An unwalled town falls
in days; a stone castle in weeks to months; a trace-italienne fortress in
months; a modern fort under heavy artillery in days to weeks.

### Sieges: duration, methods, costs

- **Definition:** a blockade of a city or fortress with intent to conquer by
  attrition or assault; investment (surrounding), circumvallation
  (earthworks around the besieged), contravallation (defence against
  relief) [2].
- **Methods:** starvation and thirst, disease, bombardment, mining/sapping,
  scaling ladders, siege towers, battering rams, artillery [2].
- **Duration:** "months" for complex siegecraft; medieval campaigns were
  successions of sieges; could be weeks to years depending on stores [1][2].
  The 885-886 siege of Paris lasted a year; Vienna 1529 failed in weeks;
  Mons 1684 could not be attempted for lack of forage [1].
- **Either side could starve.** The besieger also suffered: disease, supply
  lines, weather, relief armies. A fortress with a devastated hinterland
  could be immune to siege [1].
- **Relief** was the decisive intervention; sieges were races between
  capitulation and the relieving army.
- **Cost:** ammunition (2,300 missiles in one night at Rhodes), special
  equipment (torsion ropes, siege towers, artillery trains), food for a
  static army, and time. A siege tied down an army that could not campaign
  elsewhere.
- **Artillery** transformed sieges: cannon made high walls obsolete and
  favoured low, angled bastions; by the Napoleonic era forts were less
  decisive but still costly [2].
- **Siege duration by fortification level (estimate):**

| Fortification level | Typical duration | Notes |
|---------------------|------------------|-------|
| Unwalled town / hamlet | days | stormed or starved quickly [1][2] |
| Earthwork / palisade / hillfort | days to 2 weeks | breached by assault or fire [3] |
| Stone wall / keep / castle | weeks to months | starvation, mining, escalade [2][3] |
| Concentric castle | months | multiple lines of defence [3] |
| Trace italienne (star fort) | months | artillery-resistant; systematic siege [2][3] |
| Modern concrete fort (heavy artillery) | days to weeks | artillery and air power [3] |

### Naval and amphibious logistics

- **Sea was far cheaper than road** for bulk grain (Egypt-Rome cheaper than
  80 km by road) [1]. Control of coasts and rivers was therefore strategic.
- **Relief by sea** could save a besieged port or doom a besieger; sieges
  of islands and ports were races between naval relief and starvation.
- **Blockades** (British in WWI, Royal Navy against France) could decide
  wars by cutting food and raw materials [1].
- **Amphibious operations** needed special craft and port capacity; even
  with supplies stockpiled, delivery to the front could fail (Normandy
  1944) [1].
- **Rivers** were highways (Volga, Danube, Rhine) but flood, drought or
  enemy action could cut them [1].

### Winter quarters

- Armies normally went into winter quarters; campaigning in winter was
  possible (Mongols) but exceptional and costly.
- A force in winter quarters consumed stored supplies and was vulnerable to
  surprise; spring offensives were the norm.

## Cross-cultural snapshots

- **Africa (Asante, 1824):** British defeated at Nsamankow when they ran
  out of ammunition - logistics, not tactics [1].
- **Africa (Sudan/Sahel):** states on trade nodes; armies moved along
  caravan routes; water and fodder set the pace [1]. Asante fielded up to
  80,000; Dahomey used ~10,000 porters for an army a third smaller; Oyo was
  cavalry-heavy on the tsetse-free savannah [mobilization note].
- **Americas (Aztec):** 19 km/day, 58 km combat radius, porters; no
  horses or wheels; armies moved in separate xiquipilli on different
  routes [1]. No standing army but rapid mass mobilization through town
  quotas and 8,000-man xiquipilli [mobilization note].
- **Americas (Inca):** mit'a labour, qullqa storage; road network
  (Qhapaq Nan, 30,000-40,000 km) enabled rapid movement of orders and
  troops [transport note][mobilization note]. Garrisons small; relied on
  mitma (resettled loyal populations) as much as troops [conquest note].
- **Americas (Maya):** city-state militias; conquest and tribute between
  city-states; no large territorial empire [conquest note].
- **Asia (Ottoman):** 40 depots, biscuit, river transport; 970 km in 6
  weeks [1].
- **Asia (China):** road networks, massive walls, siege machinery; Zheng
  Rentai's disaster shows supply failure's cost [1].
- **Asia (Mongol):** horse-herd logistics, grassland dependence, winter
  capability, enormous speed for couriers but armies moved with herds [1].
- **Asia (Mughal):** banjaras (mobile merchants) supplied armies; oxen
  carried supplies; elephants where roads were poor [1].
- **Europe (medieval):** feudal distributed logistics, foraging, sieges as
  the norm [1].
- **Europe (early modern):** magazine systems, paid rations, trace italienne
  [1][2].
- **Oceania:** naval/canoe logistics; no large land armies pre-contact; war
  was raiding and ritual; Polynesian voyaging canoes at 150-250 km/day;
  Maori pa (hill forts) with ditches and palisades
  [transport note][state-formation note][mobilization note].

## Numbers

### March and supply

| Quantity | Value | Source |
|----------|-------|--------|
| Neolithic radius of action | 80-90 km | [1] |
| Assyrian reach | up to 500 km | [1] |
| Human ration (well-supplied) | ~3,000-3,500 kcal/day (Roman 3,400) | [1] |
| Water, men | 3-5 L/man/day drinking | [1] |
| Water, Roman 60,000 men | 95,000 L men + 720,000 L animals/day | [1] |
| Pack animal load | ~100-110 kg | [1] |
| Ox cart load / speed | ~540 kg at 3.2 km/h, 5 h/day | [1] |
| Pack horse speed | 6.4 km/h, 8 h/day | [1] |
| Aztec porter load | 23 kg | [1] |
| Aztec army speed | 19 km/day | [1] |
| Aztec combat radius | ~58 km (8 days food) | [1] |
| Medieval horse/mule load | ~100 kg | [1] |
| 1,000 medieval animals' food | 9,000 kg (4,000 grain) | [1] |
| Donkey / camel / oxen fodder | 5 (1 grain) / 12 (5 grain) / 20 kg/day | [1] |
| 1,000 cattle feeds | 14,000 men for ~10 days | [1] |
| Six months' grain, 40,000 men | 6,320 tonnes, 200 ships | [1] |
| Bread for 60,000 + followers | 61 tonnes/day | [1] |
| Ovens / bakers for 60,000 | 60 ovens, 240 bakers | [1] |
| Fuel for 60 ovens | 1,400 cartloads/month | [1] |
| Camp followers | 0.5-1.5x army size | [1] |
| Baggage train | 1 wagon / 15 men | [1] |
| Artillery speed | half the army's | [1] |
| Spanish Road | 1,100 km in 5-7 weeks | [1] |
| Ottoman Constantinople-Buda | 970 km in 6 weeks (40 depots) | [1] |
| Marlborough march | 400 km, arrived ready to fight | [1] |
| Napoleon wagons | 2,500 of 4,500 for ammo | [1] |
| Napoleon rounds per man | 60-80 | [1] |
| Divisional ammo reserve | 97,000 rounds | [1] |
| Crécy arrows (estimate) | up to 500,000 in 7 weeks | [1] |
| Rhodes missiles in one night | 2,300 (305 BCE) | [1] |
| Rhodes hair collected | 680 kg | [1] |
| Zheng Rentai survivors | 800 of 14,000 (600 CE) | [1] |
| Inca road network | 30,000-40,000 km | [transport note] |
| Polynesian canoe speed | 150-250 km/day | [transport note] |

### Disease and casualties (estimates)

| Quantity | Value | Source |
|----------|-------|--------|
| Royal Navy 1774-1780 recruited | 175,990 | [1] |
| Died of disease | 18,545 | [1] |
| Killed in action | 1,243 | [1] |
| Sick rate 1794-1813 | 1 in 4 -> 1 in 10.75 | [1] |
| Death rate 1794-1813 | 1 in 86 -> 1 in 143 | [1] |
| Premodern battle losses in clash (estimate) | 5-15% of engaged | (estimate) |
| Ancient battle losses, some (contested) | 20-40% | (contested) |
| Monthly disease attrition (estimate) | 1-5% of force | (estimate) |
| Monthly desertion if unpaid (estimate) | 0.5-3% of force | (estimate) |

### Siege durations (estimates)

| Siege | Duration | Source |
|-------|----------|--------|
| Siege of Rhodes (305 BCE) | months | [1] |
| Siege of Paris (885-886) | ~1 year | [1] |
| Siege of Vienna (1529) | weeks (failed) | [1] |
| Siege of Mons (1684) | not attempted (no forage) | [1] |
| Siege of Mons (1691) | months | [1] |
| Medieval/early modern typical | weeks to months | [1][2] |

## What matters for a simulation

### Mechanisms worth modeling

1. **Logistics as the binding constraint.** Army size, speed and reach are
   functions of food, water and fodder, not of will. Model daily needs and
   transport capacity; let armies starve, slow down or shrink when supply
   fails [1].
2. **Campaign season.** Start/end dates, winter quarters, and a
   season-dependent speed and forage multiplier [1].
3. **March rate = function of slowest element.** Wagons, artillery and
   foraging drag the average down to 10-25 km/day [1].
4. **Combat radius.** An army carries N days of food; beyond that it must
   forage, buy or be supplied [1].
5. **Attrition.** Disease, desertion and starvation as monthly losses that
   usually exceed battle losses; disease as the default killer [1].
6. **Disease as logistics.** Crowding, bad water, scurvy; sanitation and
   fresh food as mitigations [1].
7. **Battle as morale event.** Short clashes; outcome driven by morale,
   terrain, surprise, leadership, logistics; heavy losses in pursuit [4].
8. **Culminating point.** Attacking strength decays with distance and time;
   past it, the attacker must stop or lose [1].
9. **Siege as duration race.** Stores vs. time; relief armies; either side
   can starve; fortification level sets the clock [1][2].
10. **Fortification levels.** A small enum (none, earthwork, stone,
    trace-italienne, modern) with large effects on siege duration [3].
11. **Scorched earth** as a defender action that can nullify invasion [1].
12. **Cost.** Pay, food, fodder, transport, ammunition; states go bankrupt
    [1].
13. **Cross-cultural logistics profiles.** Aztec (porters, no animals),
    Mongol (horse herds, grassland), Inca (storage, roads), Roman
    (contubernium mule), African (porters, canoes), Polynesian (canoes)
    [1].
14. **Morale and cohesion.** Armies break before they are destroyed; pursuit
    produces the dead [4].
15. **Naval reach.** Whether relief/supply by sea is possible often decides
    sieges and campaigns [1].

### What to simplify

- Use **a few army types** (infantry-heavy, cavalry-heavy, mixed, siege
  train) with default march rates and needs, not full orders of battle.
- Model **supply** as days of carried food + a forage/purchase/depot mode,
  not individual wagons.
- Model **water** as a constraint only in arid or siege contexts.
- Model **disease** as a monthly attrition rate with modifiers (crowding,
  season, sanitation), not epidemiology.
- Model **battle** as a short resolution: compare strength, morale,
  terrain, supply; apply losses; determine pursuit losses; no
  minute-by-minute combat.
- Model **fortification** as a level with a siege-duration multiplier.
- Model **season** as a speed/forage multiplier and a hard stop (winter
  quarters).
- Model **cost** as a per-soldier-per-day figure plus siege surcharges.
- Model **morale** as a single 0-1 score with modifiers.

### What to ignore

- Exact formations, drill, and tactical maneuvers.
- Individual siege engines and their ballistics.
- Detailed fortification geometry (bastion angles, etc.).
- Exact historical battles and their narratives.
- Modern industrial logistics beyond a "rail/road/sea/air" capability
  switch.
- Magic and fantasy (handled as configuration/override layers per vision).

### Evidence caveat

Most figures come from Wikipedia summaries of secondary scholarship (van
Creveld, Lynn, Chandler, Black, Parker, Hassig, Engels, Roth, Bachrach);
the underlying sources are reconstructions from chronicles, not
measurements. March rates and siege durations are especially uncertain
because commanders' reports were self-serving and chroniclers exaggerated.
Casualty percentages are estimates, often contested, and premodern
"battle deaths" are poorly recorded. Treat all numbers as orders of
magnitude and priors, and prefer conservative routine figures over
emergency peaks. Non-European cases (Aztec, Mongol, Inca, African,
Polynesian) rest on thinner evidence and often on conquistador or
colonial reports.

## Suggested finer sub-categories

This note spans prehistory to the modern era and several distinct
mechanisms. If it is split, the natural seams are:

- **logistics-and-supply** (daily needs, transport capacity, depots,
  foraging, water, fodder, cost).
- **marching-and-campaign-seasons** (march rates, season, winter
  quarters, culminating point).
- **attrition-and-disease** (sickness, desertion, starvation, camp
  hygiene).
- **battle-and-decisiveness** (morale, terrain, pursuit, casualties, why
  armies win).
- **fortifications** (types by era and region, construction, garrisons).
- **sieges** (duration, methods, circumvallation, relief, artillery).
- **naval-and-amphibious-logistics** (sea supply, blockades, relief,
  amphibious operations).
- **cross-cultural-warfare** (Aztec, Mongol, Inca, Ottoman, Roman,
  medieval European, African, Oceanian cases).

Each of these could carry its own source list and numbers.