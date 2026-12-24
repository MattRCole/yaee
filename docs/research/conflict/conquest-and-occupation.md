# Conquest and occupation

> Research note, not a specification. What happens after a battle: plunder, tribute,
> installing collaborators or governors, garrisons, forced migration, resistance and
> rebellion, acculturation, and how long occupations last - with numbers and sources,
> so a world simulation can pick mechanisms that produce believable empires. Figures
> tagged `(estimate)` or `(contested)` are not direct measurements. Sources are keyed
> in `conquest-and-occupation-sources.md`; a bracketed number such as `[12]` refers
> to that entry.

Companion notes: [`mobilization-and-armies.md`](mobilization-and-armies.md) for
recruitment and force size; [`campaigns-and-sieges.md`](campaigns-and-sieges.md)
for campaigns and sieges; [`diplomacy-and-treaties.md`](diplomacy-and-treaties.md)
for treaties and diplomacy.

Units: people; km²; years (and months for campaigns); percent of population; troops
per 1,000 population. Tags `[1]`-`[47]` refer to the annotated source list.

## 0. Summary

1. **Conquest is a process, not an event.** The battle ends the old order; the
   occupation builds the new one. Plunder comes first (days-weeks), then tribute
   extraction (months), then garrisoning and administration (years), then
   acculturation or rebellion (decades-generations). Most of the cost of an empire
   is paid after the victory `[1][3][13]`.
2. **Plunder is a one-time windfall; tribute is a recurring extraction.** Plunder
   (moveable wealth, slaves, livestock) is taken in the campaign; tribute is the
   ongoing claim on the conquered economy, usually 10-33% of produce or a fixed
   goods quota (up to ~1/2 in core Mughal provinces) `[25][33][40]`.
3. **Indirect rule is the default.** Most empires left local rulers in place and
   took tribute and loyalty; direct rule (governors, garrisons, censuses) was
   expensive and used only where indirect rule failed or where the territory was
   strategically critical `[13][25][34][35]`.
4. **Garrisons are small relative to population.** A province of millions might
   hold a few thousand troops; the Inca (37 forts around Quito alone) and the
   Aztec garrisoned strategic points rather than every province; the Ottomans
   held Limnos with 19 janissaries `[1][20][23][30][35]`.
   Occupation works by threat and by co-opting locals, not by troop density.
5. **Forced migration is a tool of pacification.** Breaking up resistant
   populations and moving them to loyal regions (Inca mitma, Assyrian deportations,
   Spanish reducciones, Soviet transfers) is older than any single empire and
   recurs wherever conquest meets resistance `[14][21][39][41]`.
6. **Resistance is the norm, not the exception.** Most conquests are followed by
   years of rebellion; Aztec rulers spent much of their reign suppressing revolts;
   the Indian Rebellion of 1857 took 17 months to suppress; some regions (Tlaxcala,
   Tarascan frontier) were never fully subdued `[26][28][37]`.
7. **Occupations last as long as the cost of holding is less than the tribute.**
   When tribute falls or resistance rises, empires abandon territory (Rome quit
   Scotland, Dacia, Mesopotamia; the Inca never held the Amazon; the Aztecs never
   took Tlaxcala) `[2][26][23]`.
8. **Acculturation is slow and uneven.** Elites convert and adopt first; commoners
   follow over generations or not at all; the Ottoman millet system deliberately
   preserved subject identities for centuries `[33][34][35]`.
9. **Elites are replaced or co-opted, rarely both.** Conquerors either kill or
   exile the old elite and install their own (Norman England, Spanish Americas) or
   keep them as tribute-payers (Aztec, Ottoman, Mongol darughachi) `[10][13][25][34]`.
10. **Law follows the conqueror's flag, but selectively.** Conquerors usually
    kept local law for subjects and applied their own to their own people and to
    serious crime; full legal assimilation took generations `[33][34]`.
11. **Settler colonialism is a distinct mode.** Where conquerors intend to stay
    and replace the population, occupation becomes demographic engineering (land
    grants, reserves, assimilation) rather than tribute extraction; the indigenous
    population is displaced or absorbed, not merely taxed `[13][16][39][45]`.
12. **Punitive violence is the enforcement.** Garrisons are small because control
    rests on credible threat: punitive expeditions, exemplary punishment, and
    destruction of resistant communities back up the tribute demand `[2][26][34][37]`.
13. **Occupation has a lifecycle.** Conquest -> stabilization (garrison +
    collaborators) -> extraction -> consolidation (acculturation, infrastructure)
    -> either long-term rule or abandonment when cost exceeds tribute `[2][13][34]`.
14. **Cost accounting decides duration.** Empires hold territory while tribute >
    holding cost (garrisons + administration + suppression); when it tips, they
    reform or withdraw `[2][13][34][43]`.

## The problem

A simulation that says "Empire A conquered Region B" has skipped the question this
note exists to answer: who actually runs Region B the next morning, who pays whom,
what stops Region B from rebelling next season, and why Region B's grandchildren
speak the conqueror's language or do not. Conquest is the cheapest part of an
empire; occupation is where the cost lives. The useful quantities for a simulation
are:

- **Occupation mode**: plunder (one-off), tribute (recurring), direct rule
  (governor + garrison + census), indirect rule (local ruler as vassal), settler
  colony, or annexation.
- **Extraction rate**: share of produce or fixed goods taken per period.
- **Garrison size**: troops stationed per unit of population or territory.
- **Collaboration depth**: whether local elites are kept, replaced, or mixed.
- **Resistance level**: probability and intensity of rebellion per period.
- **Forced migration**: whether populations are moved, in which direction, and
  how many.
- **Acculturation**: rate at which language, religion, and law shift toward the
  conqueror's.
- **Duration**: how long the occupation holds before it is consolidated, rebelled
  against, or abandoned.
- **Hostage depth**: how many elite heirs are held at the centre as guarantees.
- **Punitive capacity**: how much force can be brought to bear on a rebellious
  province per period.
- **Settler share**: fraction of the occupied territory's population that is
  immigrant settler rather than indigenous.
- **Cultural policy**: whether the conqueror imposes, tolerates, or ignores
  subject language, religion, and law.
- **Legal status**: whether subjects are citizens, protected aliens, or rightless
  (affects taxation, courts, and military service).
- **Cost balance**: holding cost vs. tribute, tracked per province per period.

## Mechanisms

### Master table

| Mechanism | Core claim | Where it bites | Source |
|-----------|------------|----------------|--------|
| Plunder | Moveable wealth, slaves, livestock taken in the campaign; a one-time windfall | All conquests; especially nomadic and steppe empires | [1][13][32] |
| Tribute | Recurring obligation in goods, labour, or money; enforced by threat of punitive war | Hegemonic empires (Aztec, Inca, Persian, Chinese) | [25][33][40] |
| Indirect rule | Conquered local rulers kept as vassals; pay tribute and provide troops | Large empires with limited bureaucracy (Aztec, Ottoman, Mongol) | [13][25][34][35] |
| Direct rule | Governor, garrison, census, tax registers; the conqueror administers | Core territories, strategic provinces, settler colonies | [1][2][34] |
| Garrisoning | Troops stationed to deter rebellion, police roads, and project force | Frontiers, recently conquered regions, strategic points | [1][2][35] |
| Collaboration | Local elites co-opted: granted status, offices, tax exemptions in exchange for loyalty | All empires; especially Ottomans and Mongols | [19][20][25][34][35] |
| Hostage-taking | Elite heirs held at the capital as guarantees of vassal loyalty | Inca, Aztec, Mongol, Roman client kingdoms | [10][11][12][19][20][21] |
| Divide and rule | Keeping subject communities fragmented and competing | Roman, Ottoman, British, colonial empires | [1][2][13][34][37] |
| Punitive expeditions | Periodic campaigns to punish non-payment or rebellion | Aztec, Inca, Roman, British, Mongol | [2][25][26][28][30][37] |
| Forced migration | Resettlement of populations to break resistance and populate frontiers | Inca mitma, Assyrian/Babylonian deportations, Spanish reducciones, Soviet transfers | [14][21][39] |
| Settler colonialism | Permanent settler population displaces or absorbs indigenous people; demographic engineering | Spanish Americas, British (US, Australia, NZ), Russian Siberia | [13][16][39][45] |
| Resistance/rebellion | Armed or passive opposition to occupation; rises when extraction exceeds tolerance | All occupations; especially peripheral and recently conquered regions | [26][28][37] |
| Acculturation | Language, religion, law, and identity shift toward the conqueror's over generations | Settler colonies, long occupations, religiously motivated conquests | [33][34][36] |
| Elite replacement | Old elite killed, exiled, or dispossessed; conqueror's elite installed | Settler colonies, regime-changing conquests (Norman England, Spanish Americas) | [13][14][25] |
| Legal pluralism | Conqueror's law for conquerors and serious crime; local law for subjects | Ottoman millet, Roman provincial law, colonial systems | [33][34][42] |
| Infrastructure of control | Roads, forts, garrison towns, cities as tools of occupation and extraction | Roman, Inca, Ottoman, Mongol, British | [1][2][21][33][34] |
| Cultural/religious policy | Language, religion, law, education imposed, tolerated, or ignored | Spanish, Ottoman, British, French, Japanese | [13][33][34][36][46] |
| Legal status | Subjects vs. citizens; who is protected by conqueror's law | Roman, Ottoman, Spanish, British | [33][34][42] |
| Occupation lifecycle | Phases from conquest to consolidation or abandonment | All empires | [2][13][34] |
| Cost accounting | Holding cost vs. tribute; abandonment threshold | Rome, Inca, Aztec, British | [2][23][26][43] |
| Abandonment | Territory given up when holding cost exceeds tribute | Overextended empires (Rome in Scotland/Dacia, Inca in Amazon) | [2][23][26] |

### Plunder and tribute extraction

**Plunder** is the immediate, one-time stripping of moveable wealth after a victory:
gold, silver, livestock, slaves, weapons, and anything portable. It is the reward
that pays the conquering army and funds the next campaign. Nomadic and steppe
empires (Mongol, Arab, Turkic) relied on plunder as a primary income; settled
empires treated it as a bonus `[5][10][13][32]`.

- The Mongols took everything portable from conquered cities; Baghdad (1258) was
  stripped of its accumulated wealth `[5][10]`.
- Spanish conquistadors divided Aztec and Inca treasure among themselves and the
  crown `[13][25]`.
- Plunder includes people: enslaved people and forced labour were taken in many
  pre-modern conquests; the Spanish Americas and the Atlantic trade are documented
  cases `[13][39][45]`.

**Tribute** is the recurring claim. It is not a tax in the modern sense (measured
by income) but a negotiated obligation: the conquered community owes a fixed
quantity of goods, labour, or money per period, enforced by the threat of punitive
war. Tribute rates and forms:

- **Aztec**: 128,000 textiles/year plus food, feathers, cacao, and other goods
  across 38 provinces; failure to pay treated as rebellion `[25][40]`.
- **Inca**: mit'a labour tax from ~2 million tribute-owing households in an
  empire of ~10 million; output stored in state qullqas; labour, not produce, was
  the tribute (estimate) `[20][22][40]`.
- **Persian (Achaemenid)**: satrapy tribute in gold, silver, and kind; quotas
  set per province; royal inspectors audited satraps `[40][41]`.
- **Roman**: provincial tribute (tributum) plus customs (portoria 2-5%, 25% on
  the eastern frontier) `[40]`.
- **Ottoman**: timar system assigned villages to sipahis; cizye (poll tax on
  non-Muslims); avariz (extraordinary levies) `[33][34][40]`.
- **Mongol**: qubchir (tribute), tamgha (trade tax), census-based levies `[5][8][40]`.
- **Mughal**: zabt/dahsala land revenue; nominal 1/3, effective ~1/2 of gross
  agricultural surplus in core provinces `[40]`.

Tribute extraction typically took 10-33% of produce or a fixed goods quota (up to
~1/2 in core Mughal provinces); the rate was higher in core provinces and lower
(or nominal) in peripheral ones `[25][33][40]`.

The transition from plunder to tribute is a transition from war to governance:
plunder is taken by the army; tribute is collected by officials. The Mongols
explicitly made this transition, replacing tamma (military garrisons) with
darughachi (civil governors) as territory stabilized `[5][6][9][10]`.

### Installing collaborators and governors

Conquerors face a choice: rule directly (their own officials) or indirectly
(local rulers as vassals). Indirect rule was far more common because it was
cheaper and used existing knowledge.

**Indirect rule (vassalage):**

- **Aztec**: most conquered city-states kept their own rulers, who paid tribute
  and provided troops; only troublesome, rebellious, or borderland subjects got an
  imposed governor or garrison `[25][27][29][31]`.
- **Ottoman**: defeated Christian princes were left in control as vassals who paid
  tribute and provided warriors; later (15th c.) replaced by direct timar system
  `[33][34]`.
- **Mongol**: local rulers (princes, idiquts) kept their positions as long as
  they paid tribute and delivered levies; darughachi were stationed alongside them
  as overseers `[5][10][11][12]`.
- **Inca**: local curacas (chiefs) kept their positions but were supervised by
  Inca governors (tokrikoq); heirs of local rulers were kept as hostages in Cusco
  `[19][20][21]`.
- **British India**: subsidiary alliances kept princely states autonomous in
  internal affairs while Britain controlled foreign policy and stationed troops
  `[37]`.

**Direct rule (governors):**

- Used for core territories, strategic provinces, and recently conquered regions
  where indirect rule failed.
- **Roman**: provincial governors (proconsuls/propraetors) with military and
  judicial authority; toured assize centres annually; received general mandata
  before departure, so control at distance depended on communication `[2][4][43]`.
- **Ottoman**: sancak beyi (military governor of a province); kadis (judges)
  independent of the governor `[33][34]`.
- **Spanish Americas**: viceroys, audiencias, corregidores; direct crown rule
  after the encomienda period `[13][14][15][45]`.
- **Mongol**: darughachi as "colonial viceroys" in cities and provinces; staffed
  by locals but loyal to the khan `[10][12]`.

**Collaboration and co-optation:**

- **Ottomans** on Limnos (1490): 19 janissaries garrisoned the island; several
  hundred local Christian troops did the actual defence in exchange for reduced
  tax status; local nobility kept their holdings `[35]`.
- **Mongols** relied on local scribes, tax officials, and interpreters; local
  elites gained protection, status, and a share of revenue `[5][10][11]`.
- **Inca**: local rulers incorporated into Inca lineages as "Inca-by-privilege";
  heirs kept as hostages in Cusco `[19][20][21]`.
- **Aztec**: close relatives or favoured generals installed as interim governors
  in conquered city-states near the capital `[25]`.

**Hostages, divide and rule, and incentives:**

- **Hostage-taking** was routine: the Inca kept heirs of local rulers in Cusco;
  the Aztecs kept noble hostages; Mongol khans demanded hostages from vassal
  princes; Rome kept client kings' sons as wards. Hostages convert a vassal's
  family into a bond `[10][11][19][20][21]`.
- **Divide and rule**: conquerors kept subject communities apart - Rome fostered
  city rivalries; the Ottomans used millet boundaries; the British played princes
  against one another and ethnic groups against one another. Fragmented subjects
  cannot coordinate rebellion `[1][2][13][34][37]`.
- **Incentives**: collaborators received tax exemptions, offices, land, titles,
  and protection. The Ottoman timar holder and the Aztec allied noble were
  stakeholders in the empire; their wealth depended on imperial stability
  `[25][34][35]`.
- **Replacement of the uncooperative**: where an elite resisted, conquerors
  removed it and installed a loyal one (Norman England, Spanish Americas); this
  was expensive and destabilizing but sometimes necessary `[13][14][25]`.

The pattern: conquerors co-opt where they can and replace where they must. The
cost of direct rule is high; indirect rule is the default for large, culturally
diverse empires `[13][34][35]`.

### Garrisons

A garrison is a body of troops stationed in a particular place to guard it,
police it, and project force. Garrison sizes are surprisingly small relative to
the populations they control.

**Roman Empire (c. 130 CE):** ~392,000 troops across ~42 provinces covering
~5 million km² and ~60 million people. Most legions were on the frontiers; internal
provinces held ~15,000 troops `[1][2]`.

| Province (c. 130 CE) | Garrison (all arms) | Notes |
|----------------------|---------------------|-------|
| Britannia | ~53,000 | 3 legions + auxilia; frontier province |
| Syria (incl. Judaea, Arabia) | ~60,000 | 5 legions; eastern frontier |
| Dacia | ~36,000 | 2 legions; recently conquered, abandoned 275 CE |
| Germania Inferior + Superior | ~49,000 | 4 legions; Rhine frontier |
| Egypt | ~19,500 | 2 legions; internal but strategic |
| Internal provinces (all) | ~15,000 | ~1 legion equivalent across many provinces |

Source: `[1][2]`. Rome held its empire with roughly 1 soldier per 150 people
(estimate); most provinces had far fewer.

**Inca Empire:** fortresses dotted the empire; 37 Inca forts identified around
Quito alone. Garrisons were small; the Inca relied on mitma (resettled loyal
populations) as much as on troops `[21][23]`.

**Aztec Empire:** no standing army; garrisons at strategic points (Oztuma on the
Tarascan frontier held a garrison of warriors and their families; Cutzamala held
a Tarascan garrison of 10,000). Garrisons were used at frontiers and in
troublesome regions, not in every province `[26][28][30]`.

**Ottoman Empire:** Limnos (1490) held 19 janissaries; most defence done by
local Christian troops. Garrison towns (amsar) in early Islamic conquests were
settled by Arab-Muslim soldiers who became the new elite `[33][35][38]`.

**Mongol Empire:** tamma (garrison armies) of 30,000-40,000 in recently
conquered regions (Chormaqan in Iran had 4 tumens = 40,000); replaced by smaller
garrisons and civil administration as territory stabilized `[5][6][7][10][11]`.

**British India:** after the 1857 rebellion, military reorganization; ~300,000
sepoys vs ~50,000 British troops before the rebellion; ratio changed after
`[37]`.

The general pattern: garrisons were well under 1% of a province's population even
in frontier provinces (Roman Britannia ~1-2.5%; Syria ~0.8-1.2%; Egypt ~0.3-0.4%;
internal provinces <0.1%). They were enough to hold territory where the local
elite cooperated; where it did not, far larger forces were needed (the British in
India needed ~350,000 troops to hold a subcontinent of ~200 million, ~0.17% of
population) `[1][2][37]`. Occupation worked by threat and co-optation, not by
troop density.

### Punitive expeditions and exemplary violence

Small garrisons are credible only if the centre can punish defiance massively and
quickly. Punitive expeditions were a standing feature of empire:

- **Aztec**: Motecuhzoma II spent much of his military resources quelling
  revolts; tribute collectors' presence sparked rebellions; punishment included
  heavier tribute and destruction `[26][28][32]`.
- **Inca**: rebellious regions were depopulated rather than pacified (Cayambe,
  Canete, Tunanmarca); exemplary violence and forced resettlement `[21][23]`.
- **Roman**: punitive campaigns in Britain, Dacia, and the eastern provinces;
  destruction of Jerusalem (70 CE) and Masada (73 CE) as exemplary `[2]`.
- **Mongol**: the "tidal wave" conquest and destruction of resistant cities
  (Baghdad, 1258) served as warning; depopulation of resistant regions `[5][10][39]`.
- **British**: punitive expeditions in India and Africa; the Indian Rebellion
  (1857-58) suppressed with massive casualties `[37]`.

The mechanism: a small garrison is a tripwire; the real force is the field army
that arrives if the tripwire is crossed. The threat must be credible, which
requires the centre to be able to project force into the province within a
campaign season `[2][43]`.

### Infrastructure of control

Conquerors built or took over infrastructure that made occupation cheaper:

- **Roads**: Roman road network, Inca Qhapaq Ñan (~30,000 km), Persian royal
  road; roads move troops, messages, and tribute `[1][2][21][40][43]`.
- **Forts and garrison towns**: Roman limitanei forts, Inca pucaras, Ottoman
  hisar-eri, Mongol tamma bases, Islamic amsar; settled soldiers became the new
  elite `[1][33][38]`.
- **Cities and colonies**: Roman veteran colonies, Inca administrative centres,
  Spanish reducciones, British settler towns; urbanization as a tool of control
  `[13][14][39]`.
- **Communication networks**: relay posts (Roman cursus publicus, Persian royal
  road, Inca chasquis) let the centre audit and command at distance `[4][40][43]`.
- **Storage and granaries**: Inca qullqas stored mit'a output; Roman annona;
  control of food supply is control of population `[20][22][40]`.

Infrastructure raises the taxable base and lowers the cost of holding; it is the
long-term investment that turns a conquest into a province `[1][40][43]`.

### Forced migration and population transfer

Forced migration is one of the oldest tools of empire: move resistant populations
away from their homeland and replace them with loyal settlers. It breaks local
identity, removes the base of resistance, and populates frontiers.

**Ancient:**

- **Assyrian and Babylonian deportations**: state-organized forced resettlement
  of conquered peoples (Israelites to Babylon, 586 BCE) as a tool of imperial
  control; the goal was to break national identity and prevent rebellion
  `[39][41]`.
- **Inca mitma (mitmaqkuna)**: resettlement of loyal populations to newly
  conquered regions to pacify them, man outposts, and instruct locals in Inca
  language, laws, and religion. Used in "practically every part of Tawantinsuyu"
  `[21]`.
- **Roman veteran colonies**: settled retired soldiers in conquered territory to
  hold it; also moved populations for economic reasons `[39]`.

**Medieval:**

- **Mongol**: moved craftsmen and specialists to the capital; depopulated
  resistant regions (the "empty quarter" strategy in some regions) `[5][10][39]`.
- **Crusader states**: settled European colonists in coastal cities; rural
  hinterlands remained Muslim `[41]`.

**Early modern:**

- **Spanish reducciones**: forced concentration of indigenous populations into
  towns (Peru, from 1570s) to facilitate tax collection, evangelization, and
  labour recruitment; disrupted kinship networks and traditional settlement
  patterns `[14][15]`.
- **Atlantic slave trade**: ~9.4-12.6 million Africans moved to the Americas
  (1501-1866); ~1.8-2.2 million died on the crossing (~14-15%) `[39]`.
- **Spanish colonization**: encomienda granted indigenous labour/tribute to
  conquistadors; repartimiento organized forced labour `[13][14][15][45]`.
- **Potosí mita**: forced labour of ~14,000 natives plus families annually to
  Potosí (from 1578); lasted until independence (1825) `[18][40]`.

**Modern:**

- **Partition of India (1947)**: 10-20 million displaced; 200,000-2 million
  deaths (contested) `[39]`.
- **Soviet deportations**: entire peoples moved (Crimean Tatars, Chechens,
  Volga Germans, etc.) `[39]`.
- **Trail of Tears (1830-1850)**: ~60,000 Native Americans displaced; Cherokee
  deaths commonly estimated ~4,000 (contested) `[39]`.

The general pattern: forced migration of a substantial share of a conquered
population (often the resistant or frontier communities) was used to break
resistance; mortality on the move was commonly 5-30% depending on conditions
`[39]`.

### Settler colonialism and demographic replacement

Settler colonialism is a special case of occupation where the conqueror intends
to stay permanently and to replace or absorb the indigenous population. It is not
just extraction; it is demographic engineering.

- **Spanish Americas**: encomienda and repartimiento granted indigenous labour;
  reducciones concentrated populations; massive population decline from disease
  (80-95% in many regions); settlers took land and founded cities; assimilation
  over centuries `[13][14][15][45]`.
- **British settler colonies (US, Canada, Australia, New Zealand)**: land
  alienation, reserves, forced assimilation, and (in the US) slavery; indigenous
  populations displaced or reduced `[39][41]`.
- **Russian Siberia**: ostrog (fort) networks and gradual settler colonization;
  indigenous peoples subordinated or assimilated `[39][41]`.
- **Japanese settler colonialism**: Manchuria and Korea; assimilation policies;
  collapse 1945 `[39][41]`.
- **French Algeria and southern Africa**: settler populations with legal
  privilege; land dispossession; conflict over citizenship `[39][41]`.

Mechanisms specific to settler colonialism:
- **Land alienation**: indigenous land declared vacant or granted to settlers;
  reserves or reservations created.
- **Legal inequality**: settlers are citizens; indigenous people are subjects or
  wards; different courts and laws.
- **Assimilation policy**: language bans, boarding schools, religious conversion;
  sometimes framed as "civilizing".
- **Demographic swamping**: settlers outnumber indigenous people; the colony
  becomes a new society.
- **Resistance**: guerrilla warfare, legal challenges, and (in the 20th c.)
  nationalist movements.

Settler colonialism is slower, more destructive, and harder to reverse than
tribute-based occupation; it also leaves longer-lasting legacies of inequality
`[13][39][41]`.

### Resistance and rebellion

Resistance is the normal response to conquest. It ranges from passive (evasion,
foot-dragging, flight) to active (rebellion, guerrilla warfare, assassination).
Most occupations face resistance for years or decades.

**Patterns:**

- **Rebellions cluster at moments of weakness**: during succession crises,
  military defeats, or when a new ruler takes power. Aztec rebellions spiked
  during Motecuhzoma II's reign (1502-1520) as he quelled revolt after revolt
  `[26][28]`.
- **Peripheral regions resist more**: distance from the centre means weaker
  garrisons and stronger local identity. The Aztec never fully subdued the
  Tlaxcallans, Tarascans, or several southern pockets `[26][28]`.
- **Recently conquered regions rebel first**: the first 5-10 years after
  conquest are the highest-risk period (estimate) `[26][28][37]`.

**Duration of resistance:**

- **Inca**: "frequent localized rebellions" correlated with rapid expansion;
  some regions (Cayambe, Canete, Tunanmarca) were depopulated rather than
  pacified; Lake Titicaca region "repeatedly displayed rebellion" `[21][23]`.
- **Aztec**: rebellions "with some frequency"; usually suppressed and punished
  with heavier tribute; diverted imperial energy from expansion `[26][28]`.
- **Roman Britain**: Agricola's conquest of Scotland (79-85 CE) was abandoned;
  two further attempts (Antoninus Pius 138-161, Severus 197-211) also
  abandoned; Scotland never fully subdued `[2]`.
- **Indian Rebellion (1857-58)**: 17 months from outbreak (May 1857) to
  suppression (June 1858); 6,000 British killed; ~800,000 Indians killed
  (estimate, contested) `[37]`.
- **Aztec-Tarascan frontier**: ~40 years of intensive warfare (c. 1480-1521)
  with neither side able to conquer the other `[30]`.

**Passive resistance:**

- Tax evasion, flight, and non-compliance were constant. In Spanish Peru,
  indigenous people fled reducciones to avoid tribute and mita labour `[14]`.
- In the Ottoman Empire, communities negotiated exemptions and privileges in
  exchange for loyalty `[33][34]`.

**Resistance typology:**

| Type | Form | Typical | Source |
|------|------|---------|--------|
| Passive | Evasion, foot-dragging, flight, non-compliance | Constant; cheap but slow | [14][33][34] |
| Assassination | Killing of officials, collaborators, garrison commanders | Sporadic; high impact | [26][37] |
| Guerrilla | Small-scale, mobile, hit-and-run in difficult terrain | Frontier and mountain regions | [2][30][37] |
| Rebellion | Organized armed uprising, often with a rival leader | Clusters at succession crises | [26][28][37] |
| Revolt (mass) | Large-scale, multi-region, existential | Rare but empire-threatening | [2][37] |

**Pacification** (the response to resistance):
- Heavier tribute, destruction, depopulation, forced migration, garrison
  reinforcement, co-optation of new collaborators, and (in settler colonies)
  assimilation campaigns. Pacification often cost more than the original
  conquest `[2][21][23][26]`.

### Acculturation and elite replacement

Acculturation is the process by which conquered populations adopt the conqueror's
language, religion, law, and identity. It is slow, uneven, and often incomplete.

**Elite replacement vs. co-optation:**

- **Replacement**: Norman conquest of England (1066) replaced the Anglo-Saxon
  elite with Norman lords; Spanish Americas replaced indigenous elites with
  Spanish encomenderos `[13][14][39]`.
- **Co-optation**: Aztec, Inca, Ottoman, and Mongol empires kept local elites as
  tribute-payers and collaborators, with varying degrees of assimilation
  `[10][25][34]`.

**Religious conversion:**

- **Spanish Americas**: forced baptism, destruction of temples, reducciones;
  indigenous population declined 80-95% in many regions from disease; conversion
  was superficial in many areas for generations `[13][14][39][44]`.
- **Ottoman**: millet system preserved subject religions; conversion was
  voluntary and gradual; many converted for tax advantages or social mobility
  `[33][34][46]`.
- **Mongol**: initially tolerant of all religions; later (Yuan, Ilkhanate)
  favoured Buddhism or Islam depending on region `[5][10]`.
- **Roman**: provincial elites adopted Roman culture and citizenship; commoners
  followed slowly; Christianity spread over centuries `[1][2]`.

**Language:**

- **Latin** spread in the western Roman provinces over centuries; Greek
  persisted in the east `[1][2]`.
- **Quechua** was imposed by the Inca as a lingua franca but did not replace
  local languages everywhere `[21]`.
- **Nahuatl** spread with Aztec power but was not universal `[25]`.
- **Ottoman Turkish** remained an elite language; Arabic and Persian persisted
  in administration `[33]`.
- **Spanish** spread in the Americas but indigenous languages persisted for
  centuries; Quechua and Nahuatl survive today `[13][14]`.

**Law:**

- Conquerors usually kept local law for subjects and applied their own law to
  their own people and to serious crime (treason, rebellion, major theft)
  `[33][34][42]`.
- Full legal assimilation took generations and often never completed (Ottoman
  millet system lasted until the 19th century) `[33][34][46]`.

**Cultural and religious policy (broader):**

- **Imposition**: language bans, forced conversion, destruction of sacred sites,
  schooling in the conqueror's language (Spanish Americas, French colonies,
  Japanese empire) `[13][14]`.
- **Toleration**: millet system, Roman religious tolerance, Mongol tolerance;
  cheaper and more stable but slower assimilation `[33][34][46]`.
- **Indifference**: many empires did not care about subject culture as long as
  tribute flowed; acculturation was left to trade and proximity `[25][33]`.
- **Intermarriage**: sometimes encouraged (Spanish castas, Mongol elite
  marriages) to bind populations; sometimes forbidden (settler colonies) to
  preserve racial hierarchy `[13][14]`.
- **Education**: missionary schools, colonial schools, and elite education in the
  conqueror's language created a bilingual collaborator class `[13][14]`.

The general pattern: elites acculturate first (within one generation); commoners
follow over 2-5 generations where the conqueror settles or where conversion is
incentivized; where the conqueror rules indirectly, acculturation is minimal
`[33][34][36]`.

### Duration of occupation

How long does an occupation last? It depends on the balance between extraction
and resistance.

**Short occupations (abandoned within a generation):**

- Roman Scotland: Agricola's conquest (79-85 CE) abandoned; two later attempts
  also abandoned `[2]`.
- Roman Mesopotamia: annexed by Trajan (116 CE), evacuated by Hadrian (118 CE)
  `[2]`.
- Roman Dacia: conquered 101-106 CE, abandoned by 275 CE (~170 years) `[2]`.
- Inca conquests in the Amazon and marginal regions: never fully consolidated
  `[23]`.

**Medium occupations (1-3 centuries):**

- Aztec Empire: ~93 years (1428-1521) `[25]`.
- Inca Empire: ~100 years of expansion (15th-16th c.) `[21]`.
- Mongol Empire (unified): ~160 years (1206-1368) `[5][10][41]`.
- British Raj (direct rule): ~90 years (1858-1947) `[37]`.

**Long occupations (centuries to millennia):**

- Roman provinces in the Mediterranean: 400-1,000+ years `[1][2]`.
- Ottoman Balkans: ~500 years (14th-19th c.) `[33][34]`.
- Spanish Americas: ~300 years (16th-19th c.) `[13][14]`.

The pattern: occupations last as long as the cost of holding (garrisons +
administration + suppression of rebellion) is less than the tribute extracted.
When the balance tips, empires either reform (Ottoman tanzimat) or abandon
`[2][13][34][43]`.

**Occupation lifecycle:**

1. **Conquest** (days-weeks): battle, plunder, installation of collaborators.
2. **Stabilization** (months-years): garrison, census, tax registers, punitive
   expedition if needed.
3. **Extraction** (years-decades): tribute flows; resistance tested; collaboration
   deepened or replaced.
4. **Consolidation** (decades-generations): infrastructure, acculturation,
   legal integration, settler arrival.
5. **Maturity or crisis**: either long-term rule (Roman, Ottoman) or
   overextension and abandonment (Dacia, Scotland, Mesopotamia).
6. **Withdrawal or collapse**: reform, decolonization, or conquest by another
   power.

Each phase has different costs and risks; a simulation should track which phase a
province is in `[2][13][34]`.

**Cost accounting:**

| Cost component | What it includes | Typical driver |
|----------------|------------------|----------------|
| Garrison | Troop pay, food, equipment | Size and distance from core |
| Administration | Officials, records, courts | Legibility and size |
| Suppression | Punitive expeditions, extra troops | Resistance level |
| Infrastructure | Roads, forts, cities | Long-term investment |
| Settler support | Land grants, subsidies | Settler colonialism |
| Total holding cost | Sum of above | Compared to tribute |

When holding cost exceeds tribute for N consecutive periods, abandon or reform
(estimate, N ~ 3-5 periods) `[2][13][34][43]`.

## Slice through the ages

### Prehistory (before writing)

No states, no empires, but conquest and occupation still occur at the chiefdom
and tribal level.

- **Warfare produces subjugation only where land is circumscribed** (Carneiro):
  in valleys hemmed by mountains or sea, losers cannot flee and are subjugated
  instead [41].
- **Conquest at this scale**: a chiefdom conquers a neighbouring village or
  valley; the defeated are absorbed, enslaved, or killed; tribute in food and
  labour begins [41].
- **Forced migration**: populations moved to consolidate control; the Inca mitma
  has pre-Inca roots in Andean resettlement practices `[21]`.
- **Acculturation**: conquered peoples adopt the conqueror's language and
  religion over generations; in small-scale societies this happens faster because
  of intermarriage and proximity `[39][41]`.
- **Resistance**: frequent; without garrisons or administration, control is
  personal and fragile; a chief who dies may lose his conquests `[2][41]`.
- **Hostage-taking and marriage alliances**: chiefs cement alliances by
  exchanging wives and children; kinship is the glue of small-scale occupation
  `[39][41]`.

### Ancient (c. 3000 BCE - 500 CE)

The first empires: Mesopotamia, Egypt, Persia, Rome, Han China, Maurya,
Teotihuacan, Maya, Inca precursors.

- **Mesopotamia**: conquest by city-states; defeated cities paid tribute and
  provided labour; temples and palaces stored and redistributed surplus
  [41].
- **Egypt**: conquest of Nubia and the Levant; garrisons at strategic points;
  local rulers kept as vassals in the Levant `[40][41]`.
- **Persia (Achaemenid)**: satrapy system; local rulers (satraps) administered
  provinces; tribute in gold, silver, and kind; royal inspectors audited;
  communication by royal road `[40][41]`.
- **Rome**: provincial system with governors, garrisons on frontiers, and
  tribute; citizenship extended gradually; local elites co-opted `[1][2][4]`.
- **Han China**: commanderies (jun) with governors, garrisons, and census;
  conquered peoples (Yue, etc.) gradually assimilated over centuries `[40][41]`.
- **Maurya India**: bhaga (1/6 of produce) stored in state granaries; Arthashastra
  describes detailed fiscal administration [40].
- **Teotihuacan**: influence over Mesoamerica through trade and possibly military
  power; exact mechanisms of control unclear `[41]`.
- **Maya**: city-states conquered and subjugated other city-states; tribute and
  captive-taking; no large territorial empire `[32][41]`.
- **Andes (pre-Inca)**: Wari and Tiwanaku (6th-10th c.) were highland states
  with regional influence; roads and storage as tools of control `[41]`.

### Medieval (c. 500-1450 CE)

Empires: Byzantine, Islamic (Umayyad/Abbasid/Fatimid), Mongol, Aztec, Inca,
Mali, Songhai, Khmer, Majapahit.

- **Islamic conquests (7th-8th c.)**: Arab-Muslim armies conquered from Spain to
  Central Asia; garrison towns (amsar) settled Arab-Muslim soldiers; local
  populations kept their religion (with jizya tax) and their own courts;
  conversion was gradual `[33][38][41]`.
- **Mongol (13th c.)**: the largest contiguous empire; tamma (garrison armies)
  in recently conquered regions, replaced by darughachi (civil governors) as
  territory stabilized; local elites co-opted; census for taxation `[5][6][7][8][9][10][11][12]`.
- **Aztec (1428-1521)**: hegemonic empire; local rulers kept; tribute in goods;
  garrisons at frontiers and in troublesome regions; rebellions frequent
  `[25][26][28]`.
- **Inca (15th-16th c.)**: mitma resettlement, curacas as local rulers, Inca
  governors supervising; decimal administration; forced migration as pacification
  `[19][20][21][22][23][24]`.
- **West African empires (Mali, Songhai)**: trade-based; tributary peripheries
  with fuzzy borders; local rulers kept [41].
- **Khmer and Majapahit**: irrigation and trade-based; loose control over
  peripheries [41].
- **Japan (medieval)**: ritsuryo codes and provincial governors; later
  (Kamakura/Muromachi) decentralized warrior government; conquest of
  Hokkaido/Ainu frontier by settlement `[41]`.
- **Southeast Asia (mandala)**: concentric zones of influence; fuzzy borders;
  ritual and trade rather than administration `[41]`.

### Early modern (c. 1450-1800)

Empires: Ottoman, Spanish/Portuguese, British East India Company, Mughal, Qing,
Tokugawa, Russian.

- **Ottoman (14th-17th c.)**: conquest in two stages (suzerainty, then direct
  control); timar system assigned villages to sipahis; millet system preserved
  subject religions and laws; janissary garrisons in cities; local elites
  co-opted `[33][34][46]`.
- **Spanish Americas (16th c.)**: encomienda granted indigenous labour/tribute
  to conquistadors; reducciones forced concentration; direct crown rule after
  mid-16th c.; massive population decline from disease `[13][14][15][17][45]`.
- **Mughal India (16th-17th c.)**: zamindars as local tax collectors; mansabdars
  as military-administrative elite; religious tolerance under Akbar, less under
  Aurangzeb [40].
- **Qing China (17th-18th c.)**: banner system (Manchu military colonies);
  Chinese officials kept; gradual assimilation of Manchus `[41]`.
- **Russian expansion (16th-18th c.)**: Cossack frontiersmen; ostrog (fort)
  networks; gradual settler colonization of Siberia `[39][41]`.
- **Tokugawa Japan (17th-19th c.)**: sankin-kotai (alternate attendance)
  drained daimyo wealth; status law and family registers tracked population;
  indirect rule through domains `[41]`.
- **British East India Company (17th-18th c.)**: fortified trading posts;
  subsidiary alliances; gradual expansion from commerce to rule `[37]`.

### Modern (c. 1800-present)

- **British Raj (1858-1947)**: direct crown rule after 1858; military
  reorganization (more British troops, fewer Indian); princely states as
  indirect rule; nationalist resistance grew over decades `[37]`.
- **Colonial Africa (19th-20th c.)**: European powers partitioned Africa; indirect
  rule through local chiefs; forced labour and cash cropping; nationalist
  movements emerged mid-20th c. `[39][41]`.
- **Soviet empire (20th c.)**: direct party rule; forced migration of entire
  peoples; cultural suppression and promotion; collapse 1991 `[39]`.
- **Japanese empire (19th-20th c.)**: assimilation policies in Korea and Taiwan;
  settler colonization in Manchuria; collapse 1945 `[39][41]`.
- **Decolonization (mid-20th c.)**: empires withdrew or were expelled; successor
  states inherited borders, armies, and legal systems; occupation's long tail
  `[37][39][41]`.
- **Settler colonies (US, Canada, Australia, NZ)**: long transition from settler
  colonialism to independent states; indigenous populations reduced and
  marginalized `[39][41]`.

## Cross-cultural snapshots

### Africa

- **Islamic North Africa and Sahel**: Arab conquest (7th-11th c.) brought
  garrison towns, tribute (jizya), and gradual conversion; Berber and
  sub-Saharan peoples were integrated over centuries `[33][38]`.
- **West African empires (Mali, Songhai)**: tributary peripheries with fuzzy
  borders; local rulers kept; extraction through trade taxes [41].
- **Dahomey**: state-organized raiding and slave trading; military garrisons;
  tribute in kind and slaves [40].
- **Asante**: tribute in gold, slaves, cloth from subject chiefs; ilari and
  emese collected tribute and censused [40].
- **Zulu (19th c.)**: militarized kingdom; conquered neighbours absorbed or
  destroyed; short-lived empire [41].
- **Colonial Africa**: European powers used indirect rule through local chiefs;
  forced labour (hut tax, corvée); nationalist resistance in mid-20th c.
  `[39][41]`.
- **Ethiopia (Solomonic)**: tribute in kind and labour; Christian highland state
  expanding into Muslim and pagan peripheries; garrisons and settler colonies
  (neftegna) `[33][39]`.

### Americas

- **Aztec**: hegemonic empire; 38 tribute provinces; 128,000 textiles/year;
  garrisons at frontiers; rebellions frequent; never conquered Tlaxcala or
  Tarascans `[25][26][28]`.
- **Inca**: mitma resettlement; curacas as local rulers; Inca governors;
  decimal administration; 37 forts around Quito; forced migration as
  pacification `[19][20][21][22][23][24]`.
- **Spanish Americas**: encomienda, reducciones, direct crown rule; population
  decline 80-95% from disease; forced labour (mita); assimilation over
  centuries `[13][14][15][44][45]`.
- **Maya city-states**: conquest and tribute between city-states; no large
  territorial empire; Spanish conquest piecemeal `[32][41]`.
- **Mississippian (Cahokia, Coosa)**: chiefdom-level; tribute and labour;
  no large territorial empire; absorbed by European contact `[41]`.
- **Settler colonies (US, Canada)**: land alienation, reserves, assimilation;
  indigenous resistance and demographic decline `[39][41]`.

### Asia

- **Han China**: commanderies; garrisons; gradual assimilation of southern
  peoples; centuries-long process `[40][41]`.
- **Mongol**: largest contiguous empire; tamma -> darughachi transition; local
  elites co-opted; census-based taxation `[5][6][7][8][9][10][11][12]`.
- **Mughal India**: zamindars; mansabdars; religious tolerance (Akbar) or
  intolerance (Aurangzeb); regional resistance (Marathas) [40].
- **Ottoman**: millet system; timar; janissary garrisons; indirect rule in
  peripheries; direct rule in core `[33][34][46]`.
- **Qing China**: banner garrisons (Manchu colonies); Chinese officials kept;
  gradual assimilation `[41]`.
- **Japanese empire**: assimilation in Korea and Taiwan; settler colonization in
  Manchuria; collapse 1945 `[39][41]`.
- **Southeast Asia (Khmer, Majapahit, later)**: mandala zones; trade-based;
  loose control over peripheries; European conquest piecemeal `[41]`.
- **Steppe empires (Turkic, Mongol, etc.)**: fast rise, plunder and tribute,
  elite co-optation, fragmentation on succession; injected rulers but rarely
  stable administration `[5][10][41]`.

### Europe

- **Roman**: provincial system; frontier garrisons; gradual citizenship
  extension; local elites co-opted `[1][2]`.
- **Viking/Norman**: raiding, then settlement, then state formation; Normans in
  England (1066) replaced the elite; in Sicily and southern Italy mixed
  cultures `[41]`.
- **Habsburg**: composite monarchy; local laws and institutions preserved;
  military frontier (Militärgrenze) against Ottomans `[41]`.
- **Napoleonic**: direct rule, French law, conscription; resistance in Spain
  (Peninsular War, 1808-1814) and Russia (1812) `[41]`.
- **Colonial empires (British, French, Dutch, Portuguese, Belgian)**: overseas
  occupation; indirect rule in Africa/Asia; settler colonialism in the
  Americas/Oceania; decolonization mid-20th c. `[13][16][37][39][41]`.

### Oceania

- **Hawaii**: chiefdoms -> "primitive states"; conquest by Kamehameha I (1790s-
  1810) unified the archipelago; forced labour and tribute [41].
- **Maori**: iwi/hapu resistance to British colonization (New Zealand Wars,
  1845-1872); confiscation of land; assimilation over generations `[39]`.
- **Polynesia**: chiefly conquest and tribute; resettlement of populations;
  European colonization from 18th c. [41].
- **Australia**: British settler colony; indigenous displacement; reserves;
  assimilation; long resistance `[39][41]`.
- **Melanesia**: colonial occupation (German, British, French, Dutch) with
  indirect rule; plantation economies; decolonization late `[39][41]`.

## Numbers

### Garrison sizes

| Empire / region | Period | Garrison | Population (estimate) | Ratio (troops:people) | Source |
|-----------------|--------|----------|-----------------------|-----------------------|--------|
| Roman Empire (total) | c. 130 CE | ~392,000 | ~60M | ~1:153 | [1][2] |
| Roman Britannia | c. 130 CE | ~53,000 | ~2-4M (estimate) | ~1:40-75 | [1][2] |
| Roman Syria (incl. Judaea, Arabia) | c. 130 CE | ~60,000 | ~5-8M (estimate) | ~1:80-130 | [1][2] |
| Roman Egypt | c. 130 CE | ~19,500 | ~5-7M (estimate) | ~1:250-360 | [1][2] |
| Roman internal provinces (all) | c. 130 CE | ~15,000 | ~20M+ (estimate) | ~1:1,300+ | [1][2] |
| Ottoman Limnos | 1490 | 19 janissaries | ~few thousand | ~1:100-200 | [35] |
| Mongol tamma (Iran) | 1230s | 30,000-40,000 | ~few million | ~1:50-100 | [5][6][7][10] |
| Aztec (Oztuma garrison) | c. 1479-1521 | warriors + families | local Chontal | n/a | [30] |
| Tarascan (Cutzamala garrison) | c. 1479-1521 | 10,000 warriors | n/a | n/a | [30] |
| Inca (forts around Quito) | 15th-16th c. | 37 forts | regional | n/a | [23] |
| British India (pre-1857) | 1857 | ~300,000 sepoys + ~50,000 British | ~200M | ~0.17% | [37] |
| British India (post-1857) | 1858+ | more British, fewer Indian | ~200M | ~0.2-0.3% (estimate) | [37] |

### Tribute extraction

| Empire | Period | Tribute form | Rate / volume | Source |
|--------|--------|--------------|---------------|--------|
| Aztec | 1428-1521 | goods (textiles, food, feathers, cacao) | 128,000 textiles/year + food/feathers/cacao across 38 provinces | [25][40] |
| Inca | 15th-16th c. | labour (mit'a) | ~2M tribute households in ~10M population | [20][22][40] |
| Persian (Achaemenid) | 550-330 BCE | gold, silver, kind | satrapy quotas; audited by royal inspectors | [40][41] |
| Roman | 1st-2nd c. CE | tributum + customs | tributum soli ~1% of property; portoria 2-5% (25% eastern frontier) | [40] |
| Ottoman | 15th-17th c. | timar + cizye + avariz | village revenue assigned to sipahis; poll tax on non-Muslims | [33][34][40] |
| Mongol | 13th-14th c. | qubchir + tamgha + levies | census-based; varied by region | [5][8][40] |
| Mughal | 16th-17th c. | zabt / dahsala | ~1/3-1/2 of gross agricultural surplus in core | [40] |

### Casualties and depopulation

| Event | Period | Casualties / depopulation | Source |
|-------|--------|---------------------------|--------|
| Spanish conquest of Mexico | 1519-1521 | Aztec population ~5M at contact; declined ~80-95% in many regions by 1600 | [13][14][39][44] |
| Spanish conquest of Peru | 1532-1533 | Inca population ~10M at contact; severe decline from disease | [13][14][39][44] |
| Indian Rebellion of 1857 | 1857-1858 | 6,000 British killed; ~800,000 Indians killed (estimate, contested) | [37] |
| Partition of India | 1947 | 10-20M displaced; 200,000-2M deaths (contested) | [39] |
| Trail of Tears | 1830-1850 | ~60,000 displaced; Cherokee deaths ~4,000 (contested) | [39] |
| Atlantic slave trade | 1501-1866 | 9.4-12.6M embarked; 1.8-2.2M died crossing (~14-15%) | [39] |
| Assyrian/Babylonian deportations | 8th-6th c. BCE | populations moved; scale unknown (estimate) | [39][41] |

### Duration of resistance

| Region / conflict | Period | Duration | Outcome | Source |
|-------------------|--------|----------|---------|--------|
| Roman Scotland | 79-211 CE | ~130 years of intermittent campaigns | Abandoned; never fully subdued | [2] |
| Roman Mesopotamia | 116-118 CE | 2 years | Evacuated by Hadrian | [2] |
| Roman Dacia | 101-275 CE | ~174 years | Abandoned; mineral wealth exhausted | [2] |
| Aztec-Tarascan frontier | c. 1479-1521 | ~40 years | Stalemate; neither conquered the other | [30] |
| Aztec rebellions (Motecuhzoma II) | 1502-1520 | 18 years of frequent revolts | Suppressed but drained resources | [26][28] |
| Inca rebellions | 15th-16th c. | frequent localized | Some regions depopulated rather than pacified | [21][23] |
| Indian Rebellion | 1857-1858 | 17 months | Suppressed; 800,000+ dead (estimate) | [37] |
| New Zealand Wars | 1845-1872 | ~27 years | British victory; land confiscation | [39] |

### Forced migration volumes

| Event | Period | People moved | Mortality | Source |
|-------|--------|--------------|-----------|--------|
| Assyrian/Babylonian deportations | 8th-6th c. BCE | unknown (estimate) | unknown | [39][41] |
| Inca mitma | 15th-16th c. | substantial (estimate) | low (organized) | [21] |
| Spanish reducciones (Peru) | 1570s+ | hundreds of thousands (estimate) | low (organized) | [14][15] |
| Atlantic slave trade | 1501-1866 | 9.4-12.6M | ~14-15% | [39] |
| Trail of Tears | 1830-1850 | ~60,000 | ~5-25% (estimate) | [39] |
| Partition of India | 1947 | 10-20M | 200,000-2M deaths | [39] |
| Soviet deportations | 1930s-1940s | millions (estimate) | high (estimate) | [39] |

### Acculturation rates (estimates)

| Group | Elite acculturation | Commoner acculturation | Conditions | Source |
|-------|---------------------|------------------------|------------|--------|
| Settler colony (Spanish Americas) | 1 generation | 2-5 generations (partial) | Settlement + conversion + education | [13][14] |
| Long occupation, indirect rule (Ottoman) | 1-2 generations (elite) | minimal | Millet preserves identity | [33][34][46] |
| Conquest with lingua franca (Inca) | 1 generation (curacas) | partial, regional | Quechua imposed, not universal | [21] |
| Hegemonic empire (Aztec) | partial | minimal | Nahuatl spreads but not universal | [25] |
| Roman provinces | 1-2 generations (elites) | 3-5 generations (western) | Citizenship + urbanization | [1][2] |

### Cost balance (illustrative)

| Province type | Holding cost (relative) | Tribute (relative) | Outcome |
|---------------|------------------------|--------------------|---------|
| Core, loyal, productive | low | high | Long-term rule |
| Frontier, recently conquered | high | medium | Consolidate or abandon |
| Peripheral, resistant | high | low | Abandon or reform |
| Settler colony | high (initial) | high (long-term) | Demographic replacement |

Source: `[2][13][34][43]` (illustrative, not measured).

## What matters for a simulation

### Mechanisms worth modeling

1. **Occupation mode as a state variable**: plunder (one-off), tribute (recurring),
   indirect rule (vassal), direct rule (governor + garrison), settler colony,
   annexation. Each mode has different costs, extraction rates, and stability
   `[13][25][34]`.
2. **Tribute extraction as a recurring flow**: a fixed goods quota or percent of
   produce, collected by officials or by co-opted local rulers; failure to pay
   triggers punitive war `[25][33][40]`.
3. **Garrison as a small, expensive force**: under 1% of provincial population
   typically, 1-2% in frontier provinces; stationed at strategic points, not
   everywhere; cost is high (soldiers must be paid/fed) `[1][2][35]`.
4. **Indirect rule as the default**: keep local rulers as vassals; cheaper and
   more stable; direct rule only for core/strategic regions `[13][25][34]`.
5. **Collaboration depth**: co-opted elites (granted status, offices, tax
   exemptions) are the glue of occupation; replacing them is expensive and
   destabilizing `[25][34][35]`.
6. **Hostage-taking**: elite heirs at the centre as guarantees; raises loyalty
   but creates resentment `[10][11][19][20][21]`.
7. **Divide and rule**: keep subjects fragmented; lowers rebellion probability
   `[1][2][13][34][37]`.
8. **Punitive capacity**: a small garrison is a tripwire; the real force is the
   field army that punishes defiance; threat must be credible `[2][26][34][37]`.
9. **Infrastructure of control**: roads, forts, garrison towns, storage; raises
   taxable base and lowers holding cost over time `[1][2][21][40][43]`.
10. **Forced migration as a pacification tool**: move resistant populations to
    loyal regions; replace with loyal settlers; breaks resistance but costs
    population `[21][39]`.
11. **Settler colonialism as a distinct mode**: demographic engineering; land
    alienation, legal inequality, assimilation; slower and more destructive than
    tribute-based occupation `[13][16][39][45]`.
12. **Resistance as a probability per period**: rises with extraction rate,
    distance from centre, recency of conquest, and succession crises; falls with
    garrison size and collaboration depth `[26][28][37]`.
13. **Resistance typology**: passive (evasion, flight), assassination, guerrilla,
    rebellion, mass revolt; each needs a different response `[26][28][30][37]`.
14. **Pacification**: heavier tribute, destruction, depopulation, forced
    migration, garrison reinforcement, co-optation; often costs more than the
    original conquest `[2][21][23][26]`.
15. **Acculturation as a slow process**: elites first (1 generation), commoners
    over 2-5 generations; minimal under indirect rule; faster under settler
    colonization `[33][34][36]`.
16. **Cultural/religious policy**: imposition vs. toleration vs. indifference;
    affects acculturation rate and resistance `[13][33][34][36][46]`.
17. **Elite replacement vs. co-optation**: a binary choice at conquest;
    replacement is more stable long-term but more destructive short-term
    `[13][14][25]`.
18. **Legal pluralism**: conqueror's law for serious crime and conquerors' own
    people; local law for subjects; full assimilation takes generations `[33][34][42]`.
19. **Legal status**: subjects vs. citizens; affects taxation, courts, and service
    `[33][34][42]`.
20. **Abandonment**: when holding cost exceeds tribute, give up territory; track
    the balance `[2][23][26][43]`.
21. **Occupation lifecycle**: track which phase (conquest, stabilization,
    extraction, consolidation, maturity/crisis, withdrawal) a province is in
    `[2][13][34]`.
22. **Cost accounting**: holding cost (garrison + administration + suppression +
    infrastructure + settler support) vs. tribute; abandon or reform when cost
    exceeds tribute for N periods `[2][13][34][43]`.
23. **Duration as a stochastic process**: occupations last as long as the
    cost-benefit balance holds; median for medium empires 1-3 centuries
    `[13][34]`.

### What to simplify

- Use **a few occupation modes** (plunder, tribute, indirect, direct, settler,
  annexed) rather than a full colonial administration.
- Model **garrison size as a single number** (troops per province) rather than
  individual forts.
- Model **tribute as a percent of produce or a fixed goods quota** per province
  per period.
- Model **resistance as a probability per period** with modifiers (extraction
  rate, garrison, distance, recency, succession crisis).
- Model **forced migration as a fraction of population moved** per conquest,
  with a mortality rate.
- Model **acculturation as a rate** (per generation) applied to language,
  religion, law separately.
- Model **collaboration as a depth score** (0-1) per province, raised by
  co-optation and lowered by extraction.
- Model **hostage-taking as a count** of elite heirs held.
- Model **punitive capacity as a troop number** that can be projected into the
  province within a season.
- Model **infrastructure as a small set of capabilities** (roads, forts, storage,
  communication) that lower holding cost.
- Model **settler colonialism as a flag** with a settler share and an
  assimilation rate.
- Model **cultural policy as an enum** (impose, tolerate, ignore).
- Model **legal status as an enum** (citizen, subject, ward, slave).
- Model **cost balance as a single number** per province per period.
- Model **abandonment** as a threshold: when holding cost > tribute for N
  consecutive periods, abandon.
- Model **occupation lifecycle as a phase** per province.

### What to ignore

- Exact historical empire borders and rosters of governors.
- Detailed legal codes of occupied territories (use legal pluralism as a flag).
- Individual collaborator careers and family networks.
- Precise tribute tariffs by good and region (use era-level quotas).
- Modern nation-state concepts (sovereignty, self-determination) unless the
  simulation reaches that era.
- Magic and fantasy (handled as configuration/override layers per vision).

### Concrete numbers or priors

| Parameter | Value | Source |
|-----------|-------|--------|
| Roman empire garrison (total) | ~392,000 troops, ~60M people | [1][2] |
| Roman garrison ratio | ~1:150 overall; 1:40-75 in frontier provinces | [1][2] |
| Aztec tribute | 128,000 textiles/year + food/feathers/cacao | [25][40] |
| Inca tribute households | ~2M in ~10M population | [20][22][40] |
| Mongol tamma (Iran) | 30,000-40,000 troops | [5][6][7][10] |
| Ottoman Limnos garrison | 19 janissaries | [35] |
| Tarascan Cutzamala garrison | 10,000 warriors | [30] |
| Inca forts (Quito region) | 37 | [23] |
| British India pre-1857 troops | ~300,000 sepoys + ~50,000 British | [37] |
| Indian Rebellion duration | 17 months (May 1857 - June 1858) | [37] |
| Indian Rebellion casualties | 6,000 British; ~800,000 Indians (estimate, contested) | [37] |
| Aztec empire duration | ~93 years (1428-1521) | [25] |
| Inca empire expansion | ~100 years (15th-16th c.) | [21] |
| Mongol empire (unified) | ~160 years (1206-1368) | [5][10][41] |
| British Raj (direct rule) | ~90 years (1858-1947) | [37] |
| Roman Dacia | ~174 years (101-275 CE) | [2] |
| Aztec-Tarascan frontier war | ~40 years (c. 1479-1521) | [30] |
| Forced march mortality | 5-30% (estimate) | [39] |
| Middle Passage mortality | ~14-15% | [39] |
| Trail of Tears displacement | ~60,000; ~4,000 Cherokee deaths (contested) | [39] |
| Partition of India displacement | 10-20M; 200,000-2M deaths (contested) | [39] |
| Atlantic slave trade | 9.4-12.6M embarked; 1.8-2.2M died | [39] |
| Spanish Americas population decline | 80-95% in many regions by 1600 | [13][14][39][44] |
| Resistance probability (first 5-10 years) | high (estimate) | [26][28][37] |
| Acculturation (elite) | 1 generation (estimate) | [33][34][36] |
| Acculturation (commoners) | 2-5 generations (estimate) | [33][34][36] |
| Tribute rate (typical) | 10-33% of produce or fixed goods quota | [25][33][40] |
| Holding cost > tribute threshold | N ~ 3-5 consecutive periods (estimate) | [2][13][34][43] |

## Suggested finer sub-categories

This note spans prehistory to the modern era and several distinct mechanisms. If it is
split, the natural seams are:

- **plunder-and-tribute** (one-time windfall, recurring extraction, tribute rates,
  goods vs. labour vs. money).
- **garrisoning-and-occupation** (garrison sizes, placement, cost, logistics of
  holding territory).
- **indirect-rule-and-collaboration** (vassalage, co-optation, collaboration depth,
  elite management, hostages, divide and rule).
- **forced-migration-and-resettlement** (deportation, mitma, reducciones, slave
  trades, mortality on the move).
- **settler-colonialism** (land alienation, reserves, assimilation, demographic
  replacement).
- **punitive-violence-and-pacification** (punitive expeditions, exemplary
  punishment, pacification campaigns).
- **infrastructure-of-control** (roads, forts, garrison towns, storage,
  communication).
- **resistance-and-rebellion** (passive resistance, rebellion timing, duration,
  pacification, abandonment).
- **acculturation-and-assimilation** (elite vs. commoner, language, religion, law,
  cultural policy, conversion rates).
- **legal-status-and-pluralism** (subjects vs. citizens, legal pluralism, courts
  in occupied territory).
- **occupation-lifecycle-and-costs** (phases, cost accounting, abandonment,
  withdrawal).
- **regional-occupation-systems** (Roman, Mongol, Aztec, Inca, Ottoman, Spanish,
  British case studies).

Each could carry its own source list and numbers.

## Sources

See `conquest-and-occupation-sources.md` for the numbered, annotated list of every
source cited above.