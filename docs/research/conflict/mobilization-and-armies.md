# Mobilization and armies

> Research note, not a specification. Who fights, how armies are raised, what
> they cost, and how they are fed, across cultures and ages, so a world
> simulation can set believable force sizes, recruitment rules, and war costs.
> Figures tagged `(estimate)` or `(contested)` are not direct measurements.
> Sources are keyed in
> [`mobilization-and-armies-sources.md`](mobilization-and-armies-sources.md);
> a bracketed number such as `[12]` refers to that entry.

Companion notes: [`campaigns-and-sieges.md`](campaigns-and-sieges.md) covers
logistics, marching and sieges; [`conquest-and-occupation.md`](conquest-and-occupation.md)
covers what follows victory; [`diplomacy-and-treaties.md`](diplomacy-and-treaties.md)
covers negotiation and treaty-making.

Units: people (soldiers, combatants), percent of population or of adult males,
days of service, km/day of march, kg of grain per person per day, currency of
the source and year. Costs are in the source's currency and year unless
converted where stated.

## 0. Summary

1. **No pre-industrial society normally put more than about 7-10% of its total
   population under arms for a campaign season** (~90 days), and only
   professionals could be kept in the field year-round. Part-time forces were
   cheaper per soldier but smaller in absolute share `[4]`.
2. **Standing professional forces were small**: Rome 0.65-0.75% of total
   population (2.0-2.5% of adult males) in peacetime, rising to 1.3-2.0%
   when wartime mobilization including allies is counted; Tang China ~1.0%
   (1:103 military participation ratio); Inca ~2% of adult males at any
   moment `[1][4][5][9]`.
3. **Emergency mass mobilization was far higher**: Rome drafted 7.5-11.9% of
   population in the Second Punic War; Qin reportedly mobilized ~60% of
   adult males (contested) for one campaign; the French levée en masse put
   ~750,000-800,000 men under arms in 1794 (~2.7-2.9% of ~28M population),
   with ~7% conscripted over the whole conscription era `[4][6][34]`.
4. **A soldier eats ~0.8-1.0 kg of grain a day** (Roman 850 g; medieval
   1 kg); a Mongol rider with 5 horses carried ~12x an infantryman's
   logistical weight; feeding, not fighting, caps army size `[18][28][29]`.
5. **War cost was the dominant state expense**: France spent 54-98% of revenue
   on war in the 17th-18th c.; WWI averaged 22-43% of GDP; WWII 32-50%
   `[33][36]`.
6. **Pay scales ran steeply by rank**: medieval foot soldier 2 pence/day,
   man-at-arms 1 shilling/day, knight 2 shillings/day, earl 6s 8d/day;
   food for one foot soldier cost ~3d/day, so low-rank pay did not cover
   subsistence `[30]`.
7. **Recruitment archetypes repeat across cultures**: household levy, noble
   retinue, professional/standing army, mercenary, nomad cavalry, slave
   soldier (mamluk/janissary), and mass conscription. Each has a different
   cost, loyalty, and duration profile `[4][12][38]`.
8. **Mercenaries were a normal, often majority, component** of pre-modern
   armies (perhaps a quarter to a third of most European armies c. 1500;
   Swiss ~12% of Swiss population c. 1500) and were not inherently disloyal
   if paid `[32]`.
9. **Prehistoric violence mortality is contested and probably low for nomadic
   hunter-gatherers** (Fry & Söderberg: war a minority of lethal aggression;
   Jomon Japan 1.8%; San Juan 23% of skeletons, 45% of adult males)
   `[21][41][42]`.
10. **Logistics, not manpower, is the binding constraint** on army size in
    most eras: an army's reach is set by how far its grain and fodder can be
    moved `[18][28][29]`.
11. **Mobilization speed varied enormously**: a Roman *dilectus* could be
    completed in 11 days in haste, Aztec towns gave weeks of advance notice
    for 400-man quotas, and the Inca decimal hierarchy raised tens of
    thousands quickly `[9][11][43][45]`.
12. **Training time and equipment cost shaped who could serve**: Roman
    legionaries trained 4 months; a Greek hoplite panoply cost ~75-100
    drachmas, about three months' skilled wages, so only property owners
    fought; samurai trained from childhood `[26][47][48]`.

## The problem

A simulation that produces wars needs to know, for any society at any era, how
many fighters it can field, of what kind, for how long, at what cost, and how
they are supplied. The answer is not "as many as the plot needs": it follows
from population, agricultural surplus, transport, institutions, and the
technology of war. This note collects the mechanisms and the numbers.

The core quantities:

- **Recruitment archetype**: how a person becomes a soldier (levy, volunteer,
  conscript, retainer, slave, mercenary).
- **Force size vs population**: percent of total or adult-male population
  under arms, in peace and in war.
- **Cost per soldier**: pay, equipment, food, transport, per day and per
  campaign.
- **Supply**: kg of grain per person per day, fodder per horse, baggage train
  size, march rate.
- **Training and equipment**: years to make a soldier, cost of arms and
  armour, who pays.
- **Duration**: how long a force can stay in the field before it must be
  paid, fed, or disbanded.
- **Army composition**: infantry/cavalry/archers, professionals/levies, by
  culture.
- **Mobilization speed**: how quickly a society can turn civilians into a
  field army.
- **Loyalty and desertion**: what keeps a force in the field, and what
  makes it break.

## Master table: recruitment archetypes

| Archetype | Who fights | Duration of service | Cost to state | Loyalty | Typical where |
|-----------|-----------|---------------------|---------------|---------|---------------|
| Household levy (militia) | Adult male peasants | Seasonal, weeks-months | Low per soldier; high hidden cost (lost labour) | To locality/commander | Most agrarian societies; Rome (republic), China (Han), Aztec, Inca |
| Noble retinue / household | Warriors attached to a lord | Year-round while funded | Medium-high (lord pays) | To lord | Medieval Europe, Japan, West Africa, Polynesia |
| Professional / standing army | Volunteers or long-service men | Multi-year (Roman 20-25 yr) | High (pay + pension) | To state/commander | Rome (imperial), Tang professional core, Ottoman janissaries |
| Mercenary | Hired outsiders | Contract term | High per head, no long-term obligation | To pay | Medieval Italy, Swiss/German, Africa (foreign contingents) |
| Nomad cavalry | Pastoral horsemen | Campaign season, self-equipped | Low cash cost; needs pasture | To chief/kin | Steppe, Sahel, Arabia |
| Slave soldier (mamluk/janissary) | Purchased/levied outsiders | Lifetime, state-funded | High (purchase + training) | To master/state | Abbasid, Mamluk Egypt, Ottoman, some African states |
| Mass conscription | All eligible men | War duration (levée) | Very high aggregate, low per head | To nation (variable) | Revolutionary/Napoleonic France, 20th c. states |

## Master table: force size vs population

| Society / era | Population | Force size | Share of population | Source |
|---------------|-----------|------------|---------------------|--------|
| Roman Republic (mid-4th c. levy) | ~? | 9,000 men standard levy | ~16-25% of adult males in Samnite Wars (estimate) | `[3]` |
| Rome, 2nd Punic War (215-212 BC) | ~? | up to 11.9% of population drafted | 7.5-11.9% of total population | `[4]` |
| Roman Republic/Italy (264-31 BC, avg.) | ~4M (Italy) | ~280,000 under arms at peak | ~7% of population at peak; ~17% of adult males on average (estimate, incl. allies) | `[44]` |
| Roman Empire (14 CE) | ~45.5M | ~340,000 (legions+auxilia+guard+fleet) | ~0.75% of total; ~2.5% of adult males | `[1]` |
| Roman Empire (Marcus Aurelius) | ~61M | ~398,000+ | ~0.65% of total; ~2% of adult males | `[1]` |
| Rome (imperial, wartime incl. allies) | ~45-61M | — | ~1.3-2.0% of population | `[4]` |
| Qin (unification wars, 224 BC) | ~20M | up to 600,000 deployed | ~3% of total; ~60% of adult males (contested) | `[6]` |
| Han (Wudi) | ~36M | up to 700,000 | ~1.9% of total | `[7]` |
| Tang (mid-8th c.) | ~49-70M | ~490,000-600,000 | ~1.0% (M.P.R. 1:103 to 1:117) | `[5]` |
| Inca (early 16th c.) | ~20M | up to 200,000 fieldable | ~2% of adult males at any time | `[9][10]` |
| Aztec (Triple Alliance) | ~? | 16,000-18,000 on an hour's notice; up to 200,000 for a large campaign | ~10% of male population for a division; 32-43% of males aged 20-50 potential | `[8][11]` |
| Byzantine (773) | ~? | cavalry-heavy | 1.14% of populace | `[4]` |
| Byzantine (1025) | ~? | infantry-dominant | 2.4% of populace | `[4]` |
| Hungary (15th c.) | ~? | professional/semi-pro | 1.4-2% peace; 3-4% with peasant levy | `[4]` |
| Oyo (West Africa, 17th-18th c.) | ~? | up to 100,000 | (contested; logistics cap) | `[13]` |
| Asante (early 19th c.) | ~? | up to 80,000 (British estimate) | (estimate) | `[16]` |
| Dahomey | ~? | 5,000-20,000 | (estimate) | `[13]` |
| Mongol (typical field army) | ~? | rarely >10,000 riders in one place; 3-5 tumens (30,000-50,000) for large campaigns | allies could triple the Mongol core | `[17][18][19]` |
| France (1794, levée en masse) | ~28M | ~750,000-800,000 under arms (rolls); ~1.5M peak on paper | ~2.7-2.9% under arms; ~7% of population conscripted over the era | `[34]` |
| Napoleonic France (total drafted) | ~? | ~2.5M Frenchmen drafted | ~7% of population total | `[34]` |
| France (1806) | ~? | 1 soldier per 50 inhabitants | 2.0% | `[34]` |
| US (WWII peak) | ~132M | 12M+ on active duty | ~9% of population; ~25% of prime-aged men | `[36][37]` |
| WWI (France) | ~? | military personnel | 11% of population | `[36]` |
| WWI (Germany) | ~? | military personnel | 7.3% of population | `[36]` |
| WWI (UK) | ~? | military personnel | 7.3% of population | `[36]` |

## Master table: pay (medieval England, 14th c.)

| Rank | Daily wage | Annual (approx.) | Notes |
|------|-----------|-------------------|-------|
| Earl | 6s 8d | £121 13s 4d + war bonus | Field commander `[30]` |
| Banneret | 4s | ~£73 | `[30]` |
| Knight | 2s | ~£36 10s | `[30]` |
| Man-at-arms (esquire) | 1s (12d) | ~£18 5s | `[30]` |
| Mounted archer | 6d | ~£9 2s 6d | `[30]` |
| Foot archer | 3d | ~£4 11s 3d | `[30]` |
| Foot soldier | 2d | ~£3 0s 10d | `[30]` |
| Sailor (ordinary) | 3d | ~£4 11s 3d | `[31]` |
| Shipmaster | 6d | ~£9 2s 6d | `[31]` |

Annual figures in the table are daily wage x 365 days, rounded. Food for one
foot soldier cost a minimum of ~3d/day `[30]`, so a 2d/day foot soldier's
wage did not cover his own food; wages were a subsidy toward costs, not full
support `[30]`. Horses needed 20-30 lb of hay and oats per day and knights
were allowed up to four horses each `[30]`.

## Master table: daily logistical needs

| Force | Grain/food per day | Fodder per day | Notes |
|-------|--------------------|----------------|-------|
| Roman infantryman | ~0.85 kg wheat (4 modii/month) | ~2.5 kg grain for pack animals (if any) | Polybius; cost deducted from pay `[28]` |
| Medieval foot soldier | ~1.0 kg grain + other supplies | — | `[29]` |
| Medieval horse | — | ~5 kg grain | `[29]` |
| Mongol rider (5 horses + 1-2 sheep) | ~1.4 kg (3 lb) meat/curd | ~16 kg (35 lb; 7 lb x 5 ponies) | logistical weight ~12x an infantryman's `[18]` |
| Roman legion (4,800 men) | ~1,500 t wheat/year (850 g/day) | — | ~2,000 m³ granary space `[28]` |

A medieval cart carried up to ~500 kg; one cart could feed 2 foot soldiers
and 2 mounted men (with horses) for 20 days if all payload were grain, within
~300 km of depots `[29]`. Edward III's Reims expedition (1359) was accompanied
by 1,000-6,000 carts (sources disagree) `[31]`.

## Master table: training and equipment cost

| Society / item | Training time | Equipment cost | Who pays | Source |
|----------------|---------------|----------------|----------|--------|
| Roman legionary | 4 months basic + daily drill for life | Pay deducted for clothing, arms, food (~36 solidi/yr total cost in 2nd c.) | State issues, deducts from pay | `[48][49]` |
| Greek hoplite | None formal; periodic musters | Panoply ~75-100 drachmas (~3 months skilled wages); shield+spear ~25-30 drachmas | Soldier (property owner) | `[47]` |
| Medieval foot soldier | Weeks-months of musters | Arms often self-provided; armour expensive (several months' wages) | Mixed (soldier + lord) | `[30][31]` |
| Samurai | From childhood | Sword and armour heirloom; (estimate) | Family / lord | `[26][27]` |
| Inca / Aztec levy | None formal; musters | Provided partly by soldier, partly by calpolli / state | Mixed | `[8][9]` |
| Mongol | Riding and archery from childhood | Self-equipped: horse, composite bow, (estimate) | Household | `[18]` |
| Medieval horse (knight) | Years (squire) | Horse, armour, up to 4 horses on campaign; 20-30 lb fodder/day | Lord / self | `[30]` |

## Master table: mobilization speed

| Society | Time to raise / notice | Mechanism | Source |
|---------|------------------------|-----------|--------|
| Roman Republic | Regular annual *dilectus*; 11 days in haste | Conscription by property class; emergency *tumultus* for crises | `[3][43]` |
| Aztec | Several days to weeks of advance notice; 400 men per town | Town quotas grouped into 8,000-man divisions | `[11][45]` |
| Inca | Rapid via decimal hierarchy (10/100/1,000/10,000) | Mit'a labour, qullqa stores, road network | `[9][10][46]` |
| Mongol | Tumen assembled quickly; allies joined on call | Decimal units, mounted messengers | `[19]` |
| French (levée) | Months to reach 750,000-800,000 | National conscription, all men 18-25 | `[34]` |

## Slice through the ages

### Prehistory (before writing, to ~3000 BCE)

Warfare in the deep past is the most contested part of this subject.

- **Nomadic hunter-gatherers**: Fry & Söderberg's reanalysis of the standard
  cross-cultural sample found that most lethal aggression was homicide or
  feud, not war; war was a minority of cases `[21]`. Bowles' earlier estimate
  (14% of deaths from war) is now disputed; Fry & Söderberg's figure is lower.
  Aboriginal Australia is a likely case where nomadic foragers did make war
  `[21]`.
- **Complex foragers / resource-rich regions**: violence could be high where
  resources were dense and storable. San Juan ante Portam Latinam (Late
  Neolithic, Iberia) shows 23% of 338 skeletons with trauma, 45% of adult
  males `[41]`. Central California: sharp-force trauma predicted by resource
  scarcity `[21]`.
- **Jomon Japan**: violence mortality 1.8% over the whole period, 0-3.45%
  per phase — low, implying warfare was not common `[42]`.
- **Turkana (East Africa, pastoralists, modern ethnography)**: force raids
  killed 1.1% of warriors per raid; 54% of male war mortality in offensive
  combat, 46% in defence; women and children killed in attacks on settlements
  and water points `[20]`.
- **Mobilization**: there is no "army" in the state sense; war parties are
  kin-based, small (tens to low hundreds), self-equipped, and fight over
  territory, resources, revenge, and status. Equipment is what a household
  owns: spears, clubs, bows, shields. No training institution; skill is
  learned in childhood `[20][21]`.
- **Cost to society**: measured in lost men and disrupted foraging, not in
  coin. A raid that loses 1-2% of its warriors per outing is sustainable only
  at low frequency `[20]`.

### Ancient (c. 3000 BCE - 500 CE)

The state appears, and with it the levy.

- **Mesopotamia / Egypt**: citizen militias of farmers, called up for the
  campaign season; weapons often provided by the soldier or by his temple.
  Standing forces were small (palace guards). No reliable size figures; treat
  as (estimate).
- **Greece**: the hoplite was a property-owning citizen who bought his own
  panoply (bronze armour, shield, spear). Athens in 431 BC fielded 30,000
  hoplites and cavalry from citizens plus metics, against an adult male citizen
  population of ~60,000 plus ~10,000 metics (secondary figure from van Wees;
  estimate) `[4]`. The general levy
  (*panstratiai*) could call all men; selective listing came later. A full
  panoply cost ~75-100 drachmas, about three months' skilled wages, so only
  property owners fought `[47]`. The Athenian state began issuing weapons
  only after Chaironeia (338 BCE) `[47]`.
- **Rome**: the levy (*dilectus*) called citizens aged 17-46 by property
  class; each served up to 6 consecutive campaigns, available for up to 16
  years (10 for cavalry). In the Samnite Wars the standard levy rose from 2 to
  4 legions and ~16-25% of adult males served every season (estimate)
  `[3]`. The
  *dilectus* was a regular annual process; in haste it could be completed in
  11 days, and an emergency *tumultus* let consuls grab any citizen `[43]`.
  An average Roman citizen male served ~7 years total across multiple
  call-ups `[43]`. Marius (107 BC) opened enlistment to the propertyless,
  equipped at state expense: the shift from militia to professional. Imperial
  legions (25-year term, volunteers, conscription only in emergencies)
  numbered ~340,000 in 14 CE and peaked around 450,000 by the early 3rd c.
  `[1][2]`. Rome could mobilize over 1 million Romans, Latins, and Italian
  allies in 225 BC (census pool), with ~280,000 under arms at the peak of
  the Second Punic War; on average ~17% of adult males were under arms across
  264-31 BC (estimate, incl. allies) `[44]`.
- **China**: Qin reportedly fielded 600,000 for the Chu campaign (224 BC),
  possibly 60% of adult males (contested; the "one million" figure is total
  deployable, not one battle) `[6]`. Han conscripted men aged 23 for one year
  of training plus militia service to age 56; Wudi's campaigns used up to
  700,000 men against a population of ~36M `[7]`. Han abandoned universal
  conscription by 30 CE and relied on professionals `[7]`. Tang's military
  participation ratio was ~1:103 (about 1% of population), ~1:117 on revised
  population estimates `[5]`.
- **Americas**: Inca conscripted men aged 25-50 for a seven-year tour (lottery
  determined who and when); ~2% of adult males under arms at any time, fielding
  up to 200,000 `[9][10]`. Aztec had no standing army but could call up
  16,000-18,000 on an hour's notice and up to 200,000 for a large campaign;
  32-43% of males aged 20-50 were potential fighters `[8][11]`. Towns gave
  weeks of advance notice and provided 400 men each, grouped into 8,000-man
  divisions `[45]`. Equipment was provided partly by the soldier, partly by his
  calpolli (ward).
- **Africa**: most states mobilized fighters as needed; rulers built royal
  palace guards, sometimes of slaves. Benin divided men into three age grades
  (Iroghae up to 30, Ighele 30-50 as the fighting force, Edion above 50)
  `[15]`. Logistics was underdeveloped; armies lived off the land `[12][14]`.
- **Oceania**: in Polynesia, all adult males could be called, but in
  hierarchical societies (Hawaii, Tonga) a small chiefly retinue did most
  fighting, supplemented by levies. Hawaii under Kamehameha could field
  ~10,000; at 11% of Schmitt's population estimate or 2.9% of Stannard's
  (contested) `[23]`. Maori pre-contact war parties were small (hundreds);
  taua of 2,000-3,000 emerged only in the musket era `[22]`.

### Medieval (c. 500-1450 CE)

- **Europe (feudal)**: the feudal levy owed service (typically 40 days) in
  return for land; in practice lords relied on paid retinues and mercenaries.
  England under Edward I spent ~£750,000 on campaigns 1294-1298, and war wages
  alone in 1359-60 were £133,000 `[31]`. An army of ~23,000 at the siege of
  Tournai (1340) cost ~£60,000 in wages alone `[31]`. Unpaid armies mutinied
  or deserted `[30][31]`.
- **Mercenaries**: Swiss pikemen and German Landsknechte were the premium
  infantry of the late 15th c.; mercenaries formed perhaps a quarter to a
  third of most European armies c. 1500 `[32]`. ~1.5M Swiss served as
  mercenaries between the 13th and 19th c.; c. 1500 they were ~12% of the
  Swiss population `[32]`. Swiss cantons exported surplus fighters; c. 1500, 20%
  deserted and 25-40% never returned `[32]`.
- **Japan**: samurai were ~5-10% of population, trained from childhood;
  ashigaru (light infantry) recruited from peasants, often by press-gang
  `[26][27][40]`. Sengoku-era mobilization ran ~2-5 men per 100 koku of land
  (estimate; not a national standard) `[26]`. A rule recorded for 1750
  called up 300 men per 10,000 koku `[26]`.
- **Africa**: Asante fielded 50,000-100,000 (upper limit contested); Dahomey
  5,000-20,000 with a royal guard including the famous female "Amazons"
  `[13][16]`. Slave soldiers (royal guard) were common; porters carried
  baggage (Dahomey: ~10,000 porters for an army a third smaller)
  `[13][14]`. Unpaid forces deserted or turned to banditry (estimate).
- **Americas**: Inca and Aztec systems as above; no standing armies but
  rapid mass mobilization via decimal administration.
- **Oceania**: Maori war parties (taua) of 200-3,000 in the musket era; ~20,000
  dead over 38 years out of ~100,000 population `[22]`. Pre-contact taua
  were smaller (hundreds) `[22]`.
- **Islamic world**: mamluk slave soldiers (purchased, trained, loyal to
  master) formed the core of armies from the 9th c.; janissaries (Ottoman,
  from the 14th c.) were slaves of the sultan, initially unmarried, formed a
  standing infantry `[38]`. Slave-soldier corps could seize power when
  unpaid or politically mobilized (Mamluks, janissary revolts) (estimate).

### Early modern (c. 1450-1800)

- **Standing armies and fiscal-military states**: France's army grew from
  ~30,000-40,000 before 1635 to 70,000-80,000 after, peaking at 338,000
  (1690) and 400,000 (1703) `[33][35]`. Prussia went from 30,000 (1688) to
  260,000 (1760) `[35]`. Russia 200,000-344,000 `[35]`.
- **Cost**: France spent 54-60% of ordinary revenue on the military in the
  Dutch War, over 70% by the end of the 17th c.; total revenue on war reached
  98% in 1744 `[33]`. Denmark 88%, Russia 90%, Austria 93% of available
  finances on war `[33]`. Spain over 75% under Philip II `[33]`.
- **Levée en masse (1793)**: decreed 23 August 1793; called all men 18-25;
  by September 1794 ~1,169,000 men had been brought into the army, with
  ~750,000-800,000 actually available `[34]`. Peak on the rolls ~1.5M in
  September 1794 `[34]`. Napoleon drafted ~2.5M Frenchmen total; ~1M never
  returned `[34]`. Conscription (loi Jourdan, 1798) became the base of French
  recruitment for two centuries `[34]`.
- **Logistics**: armies lived off contributions (levies on enemy territory) as
  well as magazines; the magazine system (state granaries for the army) was
  the key innovation `[30][31]`.

### Modern (c. 1800-present)

- **Mass conscription** became the norm among nation-states: by the mid-20th c.
  it was a conspicuous manifestation of state power `[37]`.
- **WWI**: France mobilized 11% of population, Germany 7.3%, UK 7.3%, US 1.7%
  (late entry); military spending 22-43% of GDP; battle deaths 1.4-3.5% of
  population `[36]`.
- **WWII**: military burden 32-50% of GDP; military personnel 3.3-6.4% of
  population; battle deaths 0.3-4.4% `[36]`. US peak: 12M+ on active duty,
  ~9% of population, ~25% of prime-aged men; 10M of 16M servicemen were
  conscripted `[36][37]`.
- **Economic ceiling**: historical data suggest a theoretical maximum defense
  burden of ~35-45% of GDP; US exceeded 10% only four times (Civil War 13%,
  WWI 16%, WWII 43%, Korea 14%) `[36]`. Kuwait 117% in 1991 (outlier, includes
  reimbursements) `[36]`.
- **Post-WWII**: broad decline in defense shares (most countries 1-3% of GDP)
  while absolute spending rose with GDP `[36]`. SIPRI 2025 global military
  burden 2.5% of GDP `[50]`.

## Regional gamut

### Africa

- Most states mobilized fighters as needed; royal/palace guards, sometimes
  slaves, formed the professional core `[12]`.
- **Asante**: small professional core + peasant levies + tributary contingents;
  up to 80,000 fieldable (British estimate, 1820), 40,000 with firearms
  `[16]`. Slaves carried supplies on their heads; carpenters, blacksmiths, and
  sutlers accompanied the army `[16]`.
- **Oyo**: up to 100,000; cavalry-heavy (tsetse-free savannah) `[13]`.
- **Dahomey**: 5,000-20,000; well-drilled regiments with flintlocks; female
  "Amazons" as royal guard; ~10,000 porters for an army a third smaller
  `[13][14]`.
- **Benin**: three age grades; Ighele (30-50) were the fighting force;
  carriers and looting sustained campaigns `[15]`.
- **Logistics**: underdeveloped; armies lived off the land; porters and canoes;
  success hinged on sustaining the force in the field `[12][14]`.
- **Ethiopia (medieval)**: soldiers obligated to bring a donkey; servants or
  family members carried provisions `[14]`.
- **Sahel / savannah**: cavalry states (Oyo, Fulani, Tuareg) where tsetse
  allowed horses; nomad cavalry self-equipped, needing pasture more than grain
  (estimate, synthesis).

### The Americas

- **Inca**: mit'a labour service (not a goods tribute); men aged 25-50; decimal
  hierarchy (10, 100, 1,000, 10,000); up to 200,000 fieldable; soldiers
  could take wives on campaign; no professional army developed. Qollqa
  storehouses and tambos (way stations every 15-25 km) sustained long marches
  `[9][10][46]`.
- **Aztec**: no standing army; all males obligated; selected portion for
  offensive campaigns; towns provided 400 men each, grouped into 8,000-man
  divisions; up to 200,000 for a large campaign (contested, logistics
  improbable) `[8][11][45]`. Trained full-time warriors (eagle/knight orders)
  were officers, not rank-and-file; telpochcalli schools trained commoners
  `[8][11]`.
- **Maya**: city-state militias; trained warriors small in number.
- **Northwest Coast**: war parties for status, slaves, territory; canoes.
- **Ancestral Pueblo / Mississippian**: small-scale raiding; (estimate).

### Asia

- **China**: Qin mass conscription (contested sizes); Han universal
  conscription to age 56 then militia; Tang fubing (military households with
  land) then professional mercenaries by late Tang; Song mercenary armies;
  Ming hereditary military households; Qing banner system `[5][7]`.
- **Japan**: samurai 5-10% of population; ashigaru peasant levies; Sengoku
  mobilization by landholding (2-5 per 100 koku, estimate) `[26][27]`.
- **India**: Mauryan army (infantry, cavalry, elephants, chariots); military
  slavery (Delhi Sultanate, mamluks); Mughal mansabdari (ranked nobles
  providing contingents). Elephant warfare; levies; (estimate).
- **Southeast Asia**: elephant warfare; levies; (estimate).
- **Steppe (Mongol)**: decimal organization (10, 100, 1,000, 10,000);
  tumen ~10,000; cavalry rarely >10,000 in one place; allies could triple the
  force `[18][19]`. Each warrior 3-16 horses (most historians settle on 5-6);
  5 horses + 1-2 sheep sustained a warrior for ~120 days of meat and 280 days
  of airag `[18]`. Logistical weight ~12x an infantryman's `[18]`.
- **Arabia / Turkic**: nomad cavalry, tribal levies, self-equipped; (estimate,
  synthesis).

### Europe

- **Greece/Rome**: as above.
- **Medieval**: feudal levy, retinues, mercenaries, urban militias.
- **Early modern**: standing armies, magazines, conscription.
- **Modern**: mass conscription, industrial warfare.

### Oceania

- **Hawaii**: chiefly retinues + maka'ainana levies; fighting strength
  ~10,000 (contested population estimates) `[23][39]`.
- **Tonga**: chiefly warriors; fortifications (ring forts) from 13th-14th c.
  `[24]`.
- **Samoa**: constant chiefly warfare; all adult males potentially called
  `[25]`.
- **Maori**: pre-contact small war parties; musket-era taua of 2,000-3,000;
  ~20,000 dead over 38 years out of ~100,000 `[22]`.
- **Australia (Aboriginal)**: small-scale raiding; (estimate).

## Army composition across cultures (illustrative)

| Culture / era | Infantry | Cavalry | Archers / skirmishers | Notes |
|---------------|----------|---------|-----------------------|-------|
| Roman (imperial) | ~80% (legions+auxilia) | ~10-15% (auxiliary alae) | ~5-10% (velites/auxiliary) | Professional, heavy infantry core `[1][2]` |
| Greek (classical) | Hoplites (heavy) | Small cavalry | Light troops (psiloi) | Citizen militia `[4]` |
| Mongol | Few (dismounted archers) | ~100% (light + heavy) | Integrated (composite bow) | Steppe cavalry `[18][19]` |
| Inca | ~90% (slingers, spearmen) | — (no horses) | Slingers, bolas | Conscript infantry `[9][10]` |
| Aztec | ~90% (macuahuitl, atlatl) | — | Atlatl, archers | Militia + officer corps `[8][11]` |
| Medieval European | Mixed (men-at-arms, archers) | 10-30% (knights/men-at-arms) | Longbow/crossbow | Retinue + levy + mercenary `[30][31]` |
| Tokugawa Japan | Ashigaru (muskets, spears) | Small | Matchlocks | Samurai officer class `[26]` |
| West African (Asante) | ~60-80% infantry | 10-30% cavalry (savannah) | Archers, musketeers | Levies + professionals `[13][16]` |

## Technology and recruitment (synthesis)

Technology changed who could fight and what an army cost, not only how it
fought (estimates, synthesis):

- **Composite bow / horse archery** made nomad cavalry dominant where pasture
  existed; a warrior needed a horse and a bow, not a forge.
- **Stirrup and heavy cavalry** raised the cost of a fighter (horse + armour)
  and favoured lords who could fund retainers.
- **Gunpowder and firearms** lowered the training barrier (a musketeer in
  weeks, not years) but raised the cost of powder and shot; infantry became
  cheaper to train and more expensive to supply.
- **Longbow / crossbow** sat between: years to master a longbow, weeks to
  learn a crossbow, with different ammunition costs.
- **Iron/steel and standardized armour** let states equip professionals at
  scale (Rome) rather than rely on self-equipped citizens.

These transitions are the main driver of archetype change (levy -> retinue ->
professional -> conscript) `[4][38]`.

## Loyalty, mutiny, and desertion

- **Levies** fought for locality and commander; they went home after the
  season and rarely mutinied in the field, but refused extended service.
- **Retinues** were loyal to the lord while paid and fed; unpaid, they
  dispersed.
- **Professionals** were loyal to state and commander but mutinied over
  arrears (Roman mutinies in the early empire; (estimate)).
- **Mercenaries** were reliable if paid; unpaid, they deserted or
  mutinied. Swiss mercenaries c. 1500 show 20% desertion and 25-40% never
  returning `[32]`. They could switch sides for better pay.
- **Slave soldiers** were loyal to master/state with no local power base, but
  could seize power (Mamluks, janissary revolts) when politically organized
  `[38]`.
- **Conscripts** varied: high motivation in existential wars, low in distant
  ones; rotation prevented collapse.
- **Nomad cavalry** followed the chief while booty flowed; a bad season split
  the host.

## What matters for a simulation

### Mechanisms worth modeling

1. **Recruitment archetype as a state variable.** A society's military system
   is one of: household levy, noble retinue, professional standing army,
   mercenary market, nomad cavalry, slave-soldier corps, or mass conscription.
   Each implies different cost, loyalty, duration, and scale. Transitions
   between them are driven by wealth, state capacity, and technology `[4][38]`.
2. **Force size = f(population, archetype, wealth, threat).** Use the
   military participation ratio (soldiers / population). Defaults: ~0.5-1.0%
   for professional/standing (Rome 0.75%, Tang 1.0%); ~1.5-2.5% for
   levy-based states in peace (Byzantine 1.14-2.4%, Hungary 1.4-2%); up to
   7-12% for emergency mass mobilization (Rome 7.5-11.9%, levée 2.7-2.9%
   under arms but ~7% conscripted over the era); ~3-6% for WWII-era mass
   mobilization (US ~9%) `[1][4][5][6][34][36]`. Wartime mobilization can run 2-3x
   peacetime for the same archetype.
3. **Cost of war as a share of state revenue/GDP.** Peacetime military
   spending 1-5% of GDP; wartime 20-50% of GDP (WWI 22-43%, WWII 32-50%).
   Pre-modern: 50-98% of state revenue in major wars `[33][36]`. This is the
   single biggest economic shock a society faces.
4. **Daily logistical need.** ~0.8-1.0 kg grain per soldier per day; ~5 kg
   grain per horse per day; Mongol cavalry ~12x an infantryman's logistical
   weight. An army's reach is set by how far its grain can be moved (cart
   ~500 kg payload; ~300 km from depots for a medieval force) `[18][28][29]`.
5. **Pay and rank.** Steep pay gradients (foot soldier 2d/day to earl 6s 8d/day
   in 14th-c. England); food cost ~3d/day for a foot soldier, so low-rank pay
   did not cover subsistence `[30]`. Equipment cost (armour, horse) is a barrier
   to entry that shapes who can serve `[30][31][47]`.
6. **Training time.** Roman legionary 4 months basic + years of experience;
   samurai from childhood; Inca/Aztec no formal training for levies but
   periodic musters. Equipment and training are the difference between a levy
   and a professional `[9][10][26][48]`.
7. **Duration in the field.** Levies: weeks to a season (Roman 40-day
   service, feudal 40 days). Professionals: years. Mass conscription: war
   duration but with rotation. An unpaid army mutinies or deserts `[30][32]`.
8. **Mercenary market.** When a state has money but no manpower, it hires;
   mercenaries were a normal, often majority, component and were reliable if
   paid `[32]`. Swiss mercenaries c. 1500: 20% deserted, 25-40% never
   returned `[32]`.
9. **Slave soldiers.** Loyal to the master/state, no local power base, high
   cost (purchase + training), but risk of political takeover (Mamluks,
   janissaries) `[38]`.
10. **Nomad cavalry.** Self-equipped, self-feeding (herds), high mobility,
    needs pasture; logistical constraint is grass, not grain `[18]`.
11. **Population cost.** Battle deaths 0.1-4% of population in major wars;
    WWI 1.4-3.5%, WWII 0.3-4.4%. This feeds back into demography and
    economy `[36]`. Rome averaged ~17% of adult males under arms across
    264-31 BC (estimate, incl. allies) `[44]`.
12. **Mobilization speed.** A society's ability to raise an army: Roman
    *dilectus* 11 days in haste; Aztec weeks of notice; Inca rapid via decimal
    hierarchy; levée took months. Use as a delay between "decision to fight"
    and "army in the field" `[9][11][43]`.
13. **Loyalty and desertion.** Model as a morale/pay threshold: unpaid or
    unfed forces desert or disperse (Swiss mercenaries c. 1500: 20% deserted,
    25-40% never returned); slave soldiers risk takeover when organized
    `[32][38]`.
14. **Equipment cost as a barrier.** Who can serve is set by who can afford
    (or be issued) arms: hoplite panoply ~3 months' wages; Roman equipment
    deducted from pay; samurai heirlooms `[26][47][48]`.

### What to simplify

- Use **a small set of recruitment archetypes** (levy, retinue, professional,
  mercenary, nomad cavalry, slave soldier, conscript) with parameters for
  cost, duration, scale, and loyalty, rather than simulating individual
  enlistment.
- Use **a single military participation ratio per society** (percent of
  population under arms) that varies by archetype and threat, rather than
  tracking individual soldiers.
- Use **a per-soldier daily cost** (pay + food + equipment amortized) by era
  and rank, rather than itemized budgets.
- Use **a single logistical reach** (km from depots before an army must
  forage or halt) derived from cart capacity and grain needs, rather than
  simulating baggage trains.
- Model **training as a time delay** (months to years to produce an effective
  soldier) and **equipment as a cost barrier** that determines who can serve.
- Model **war cost as a GDP/revenue share** that crowds out other spending.
- Model **mobilization as a delay** (days to months) between decision and
  fielded army, by archetype.
- Model **loyalty/desertion as a morale threshold** tied to pay and supply.

### What to ignore

- Exact orders of battle, tactics, and formations.
- Individual soldier biographies and equipment lists.
- Precise historical army sizes (all are contested or rounded).
- Modern combined-arms, air, and naval warfare beyond the spending share.
- Fantasy elements (magic as a configuration layer, per the project vision).

### Evidence caveat

Almost all ancient and medieval army sizes are literary claims, often
exaggerated (Qin "one million", Aztec "200,000", Oyo "100,000", Rome's
"1 million" mobilizable pool). Modern scholarship treats them as upper bounds
or as total deployable manpower, not field armies. Pay and logistics figures
come from account rolls and are more reliable but region-specific (mostly
England, Rome). Population figures are estimates with wide ranges. Military
participation ratios are derived, not measured. The Roman 17%-of-adult-males
figure is an average over 264-31 BC including allies, not a single campaign.
Treat all as orders of magnitude and priors.

## Suggested finer sub-categories

This note spans prehistory to the modern era and several distinct
mechanisms. If it is split, the natural seams are:

- **recruitment-and-levies** (who fights: levies, retinues, conscription,
  slave soldiers, mercenaries) — the human side.
- **army-logistics** (rations, fodder, baggage trains, march rates, magazines)
  — the supply side.
- **war-economics** (cost per soldier, war as share of GDP/revenue, pay
  scales, equipment costs) — the fiscal side.
- **force-size-and-demography** (military participation ratio, mobilization
  rates, battle deaths, population feedback) — the quantitative side.
- **army-composition** (infantry/cavalry/archers by culture, equipment,
  training) — the tactical side.
- **mobilization-speed-and-loyalty** (how fast a force can be raised, and
  what keeps it in the field) — the institutional side.

Each of these could carry its own source list and numbers.