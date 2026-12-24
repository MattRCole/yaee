# Magic in economy and war

> Research note, not a specification. How a magical capability would change
> production, health, transport, information and warfare in a fantasy world,
> and what would limit it: cost, scarcity, expertise, side effects and social
> monopoly. Treats magic as a capability that changes mechanisms, not as a
> bolted-on spell list. Historical analogues are drawn from what people
> actually believed magic did to war, healing, agriculture and travel; those
> beliefs are evidence for *demand* and *social role*, not for physical
> efficacy. Figures tagged `(estimate)` or `(design proposal)` are not
> measurements. Sources are keyed `[1]`-`[40]` in the companion
> [`magic-economy-and-war-sources.md`](magic-economy-and-war-sources.md).
> Simulation recommendations in §6-§7 are design proposals, not historical
> findings.

Units: person-day = one person working one day; kcal = kilocalorie; km/day;
My = million years. "Magic" here means any practice that invokes
non-human agents, occult forces or symbolic efficacy to change an outcome,
as believed by its practitioners and clients. It is modelled as a
capability layer on top of ordinary mechanisms, not as a replacement for
physics.

## 0. Summary

1. **Magic is a service industry before it is a weapon.** In most
   historical settings the bulk of magical labour went to healing,
   finding lost or stolen goods, protecting livestock and crops,
   love/kinship repair, and theft detection, sold for cash or kind by
   "cunning folk" / service magicians `[17][18][19][20]`. Prices were small
   but real: a shilling for a prognostication, 6d-40s for a cure or a
   theft-divination in 1590 Hertfordshire `[18]`.
2. **Magic enters an economy wherever a bottleneck is invisible or
   uncontrollable.** Rainmaking where rainfall is uncertain `[8][9][11][14][15]`,
   charms against livestock disease and theft `[16][17][19]`, divination for
   thieves and lost goods `[17][18][19]`, healing where physicians fail or are
   absent `[17][21]`, and protection for travellers and sailors `[31][32][35]`.
   It is demand-driven by gaps in ordinary capability.
3. **Magic is believed to change warfare mainly through morale, cohesion
   and legitimacy, rarely through physical effects on the battlefield.**
   Cross-cultural comparison finds non-human powers contributing to combat
   success but not intervening in the fight itself; divine action in
   combat is absent in Aztec and North American sources `[1]`. The
   exceptions (Tibetan wrathful deities forcing a Mongol retreat, Mekeo
   war-sorcerers) are reported claims, not verified events `[2][5]`.
4. **Bulletproofing and invulnerability spells can mobilise fighters who
   would otherwise flee**, changing the cost of fighting rather than the
   lethality of weapons; in eastern DRC, 46 of 53 armed groups used
   *gri-gri* spells `[3]`.
5. **Magic substitutes for information and trust, not only for force.**
   Divination, prophecy and oracles are information channels with their
   own latency, cost and failure modes; they compete with (and are
   replaced by) ordinary intelligence and communication `[17][18]`.
6. **The binding constraints are scarcity of practitioners, cost of
   reagents/ritual, expertise, side effects and social monopoly**, not
   mana points. Practitioner types track socioeconomic complexity:
   shamans in foragers, shaman/healers and priests in agricultural and
   integrated societies, healers/mediums/malevolent practitioners in
   politically integrated ones `[22][23]`.
7. **Monopoly is the central political fact.** Where a priestly or royal
   monopoly on legitimate magic exists, it becomes a source of rent and
   legitimacy; where it breaks (e.g. the dissolution of monasteries in
   England, 1536-40), magic "democratises" and becomes a competitive service
   market `[27][29][30]`.
8. **Side effects and backlash are real economic costs.** Witchcraft
   accusations fall hardest on the poor and on women; they are a form of
   social control and conflict, and can destroy households `[16][26][39]`.
   False beliefs (bulletproofing) can persist because failures are
   attributed to ritual error, not to the belief `[3][14]`.
9. **For a simulation, model magic as a capability layer with supply,
   demand, cost, latency, failure and legitimacy effects**, not as a spell
   list. Keep the number of magical services small and tie each to a
   bottleneck it relieves.
10. **Magic has a transactional micro-economy with fraud and coercion.**
    Service magicians treated magical knowledge as a commodity; income,
    market position and fraud varied by literacy and ritual complexity,
    and cunning folk could blackmail clients by threatening worse harm
    `[18][20][21]`.

## 1. What "magic" means in this note

Magic here is a *capability*: a set of practices that practitioners and
clients believe can change outcomes by non-ordinary means. It is neither
technology nor religion in the pure sense, but overlaps both. Three
distinctions matter for simulation:

- **Service magic vs. malevolent magic.** Service magic is bought and sold
  (healing, finding, protection, love, divination); malevolent magic is
  what witches and sorcerers are accused of doing to others. Both are
  "magic" but have opposite economic signs: one is a service, the other
  a threat and a cost `[17][19][26]`.
- **Practitioner types track social complexity.** Winkelman's
  cross-cultural typology: shamans in hunter-gatherers (trance, healing,
  divination); shaman/healers and priests in agricultural societies;
  healers, mediums and malevolent practitioners in politically integrated
  societies `[22]`. Shamanism is communal and cohesive; witchcraft beliefs
  are a later, more individualised and accusatory layer `[23][24][39]`.
  The foundations of such beliefs include plausible explanations of
  misfortune and demonising myths that justify violence `[39]`.
- **Belief is the mechanism.** In a simulation, magic works if agents
  believe it works and act on that belief. The economic effect (mobilising
  fighters, paying for rain rituals, hiring cunning folk) is real even
  when the physical effect is not `[3][16]`.

Design proposal (not from sources): in a simulation, give magic a single
"efficacy" parameter per service that is *believed* efficacy; actual
outcomes are determined by ordinary mechanisms plus a small stochastic
bonus or penalty driven by belief (morale, risk-taking), never by
physics-breaking effects unless the GM's setting explicitly enables them.

## 2. Where magic enters an economy

### 2.1 Food and agriculture

Magic is demanded where food production is uncertain and the cause of
failure is not visible.

- **Rainmaking.** Where rainfall is the binding constraint, rainmakers
  are among the most important and prestigious figures. Across Africa,
  rainmakers derive authority from (claimed) control of rain; chiefs'
  legitimacy is tied to rainfall during their reign `[8][11][13]`. In
  Zimbabwe, rainmaking was a political tool of the chieftaincy to control
  subjects `[12]`. In China, rain-praying (qiyu) was an enduring ritual
  tradition involving emperor, officials, exorcists and local
  communities, validating the Son of Heaven `[9][14]`. Classic Maya rituals
  included planting and rain-beckoning ceremonies tied to the
  agricultural cycle `[10]`. In Kenya, rainmaking is described as a form
  of magic or prayer that influences weather to bless or curse a
  community `[11]`. Historical rainmaking techniques include imitation,
  supplication and intimidation, with a long transition from magic to
  religion `[15]`. Rainmaking can be treated as an instrumental means-end
  activity; cultural-evolutionary explanations account for the
  persistence of ineffective methods `[14]`.
- **Fertility and protection of crops/livestock.** In pre-industrial
  Europe, charms protected cattle; weather magic (by witches) was
  believed to cause frost, storm and hail and endanger regional economies
  `[16]`. Peasants used divination to time agricultural activities
  `[16]`. Losing even simple items could be devastating in a low-surplus
  economy, so theft-prevention and recovery magic were common `[16][19]`.
- **Mechanism.** Magic here is a *risk-management and legitimation*
  service: it does not change rainfall, but it changes who is blamed or
  credited, who pays for failure, and whether a community plants or
  flees. Rainmaking assigns responsibility for failure and can stabilise
  or destabilise a ruler `[8][12][14]`. Design proposal: model rainmaking
  as a (possibly expensive) ritual that, if "successful" (randomly, with
  prior tied to season), grants a morale/cohesion bonus and a small yield
  bonus attributed to the ritual; failure attributes blame to the
  rainmaker or to witchcraft.

### 2.2 Crafts and production

Magic is demanded where output is variable, materials are hidden, or
theft is common.

- **Treasure hunting and finding lost/stolen goods.** Magical
  treasure-hunting had the greatest economic significance among economic
  magics in early modern Europe `[16]`. Service magicians found lost and
  stolen property, detected thieves, and protected against theft
  `[17][19]`. Theft-related magic was common because losing even simple
  items could be devastating `[16][19]`.
- **Economic magic by artisans and merchants.** Urban artisans and
  merchants used magic to increase wealth; divination for timing and
  outcomes `[16]`. Service magicians treated magical knowledge as a
  commodity; income and market position varied by literacy and ritual
  complexity, from expensive ritual magicians serving the gentry to
  cheaper cunning folk serving lower echelons `[17][20]`.
- **Fraud and coercion.** Cunning folk could be expensive; wise-women
  blackmailed clients by threatening worse harm `[21]`. Fraud and false
  accusation were part of the market: payment patterns show both
  satisfied clients and disputed services `[18][20]`.
- **Mechanism.** Magic substitutes for insurance, policing and
  information: it is a *claim-resolution* service in a low-trust,
  high-variance economy. Design proposal: a "finding" service with a
  cost, a success probability, and a false-positive rate; high
  false-positive rates generate feuds and witchcraft accusations.

### 2.3 Healing

Magic is demanded where disease is poorly understood and physicians are
absent, expensive or ineffective.

- **Shamans and healers.** Shamanism is the earliest healing practice
  (Upper Paleolithic, 30,000+ years) `[40]`. In politically integrated
  societies, healers, mediums and malevolent practitioners proliferate
  `[22]`. Cunning folk in early modern Europe healed by prayers, charms
  and simple herbal remedies; their services could be expensive, and
  wise-women could blackmail clients `[21]`. Medical pluralism meant
  clients chose between empirical and magical care depending on cost,
  access and explanation `[21]`.
- **Spiritual causation of disease.** In many small-scale societies,
  serious misfortune is explained by occult activity of others (dark
  shamans), and healers are those who can defend against it `[24]`.
  Shamans benefit from spreading belief in occult threats only they can
  defend against `[24]`.
- **Mechanism.** Healing magic is a *complementary* service to
  empirical medicine: it addresses the unexplained, chronic and
  socially-embedded illness. It also creates a market for counter-magic
  (unbewitching). Prices vary widely: fortune-telling cheapest, healing
  and unbewitching more expensive and urgent `[18][19]`.
- **Side effect.** Accusations of malevolent magic (witchcraft) are a
  form of social control and can be weaponised against the poor, women
  and outsiders `[16][26]`.

### 2.4 Transport

Magic is demanded where travel is dangerous and outcomes are uncertain.

- **Amulets and charms.** Sailors and travellers carried charms: cauls
  (amniotic membrane) to prevent drowning, saint relics, fish charms,
  animal skins, and inscribed names to calm seas `[31][35]`. Levantine
  and Phoenician seafarers worshipped storm and wayfinding deities, made
  sacrifices before sailing, and carried votive model ships `[31][33]`. Phoenician
  ships were considered imbued with a deity's spirit; ritual masters were
  permanent crew members on Chinese junks `[33][34]`.
- **Travel magic texts.** Jewish *ba'alei shem* (masters of the Name)
  carried travel chests with amulets for safe passage, protection from
  robbers, invisibility and "path jumping" `[32]`. Greek/Roman lapidaries
  listed stones for navigation and warding off maritime misfortune `[31]`.
  Nineteenth-century sailors carried cauls and other charms against
  drowning `[35]`.
- **Mechanism.** Travel magic is *risk insurance* and *morale*: it does
  not shorten a voyage, but it lets people attempt voyages they would
  otherwise not attempt, and it creates a role for ritual specialists as
  crew members. Design proposal: a travel-charm item that reduces the
  perceived risk of a voyage, increasing willingness to sail in bad
  seasons; actual loss rates unchanged (or slightly changed) so that the
  belief is occasionally "confirmed" by survival.

### 2.5 Information and communication

Magic is demanded where information is scarce, unverifiable or
threatening.

- **Divination and theft detection.** Service magicians detected thieves
  and located lost goods; this is an information service in a world
  without police `[17][18][19]`.
- **Prophecy and oracles.** Oracles are information channels with
  latency, cost and authority; they compete with messengers and
  writing. (Design proposal: model an oracle as a channel with low
  bandwidth, high authority, and unverifiable provenance.)
- **Detection of witches.** Witch-finding is itself a magical information
  service, and a profitable and dangerous one `[16][26]`.
- **Mechanism.** Magic here is an *information and verification*
  capability: it produces beliefs that drive action. Its reliability is
  low and its authority is socially constructed.

### 2.6 Warfare

Magic is demanded by warriors and rulers for protection, morale and
legitimacy.

- **War magic as performance.** War magic is embodied practice:
  possession by warrior gods, invulnerability rituals, charms, and
  displays of pain endurance `[1]`. It unleashes and controls the power of
  gods, demons, ghosts and the dead `[1]`.
- **Invulnerability / bulletproofing.** In eastern DRC, *gri-gri*
  bulletproofing spells were used by 46 of 53 armed groups; they
  mobilised young men to fight instead of fleeing, and failures were
  attributed to ritual error, so the belief persisted `[3]`.
- **Tibetan tantric war magic.** Lama Zhang (12th c.) used ritual
  warfare with protector deities; Mahakala was credited with forcing
  Mongol retreat at the Tangut capital in 1210, and later became the
  Mongol state protector `[2]`. By the 17th century magic was integral to
  warfare and political legitimacy; the Fifth Dalai Lama's arsenal of
  destructive rites accrued political charisma `[2]`.
- **Oceanic war-sorcerers.** Among the Mekeo (Papua New Guinea),
  homicidal violence was as much a sorcery skill as spiritual killing;
  war-sorcerers (*faika*, *paiha*) and war-chiefs relied on charms,
  spells and medicines `[5]`. Chamorro (Marianas) deployed ancestral
  skulls in battle for protection and assistance `[6]`.
- **Morale and cohesion, not physical effects.** Cross-cultural
  comparison: non-human powers contribute to combat success but do not
  participate in the fight itself; divine action in combat is absent in
  Aztec and North American sources `[1]`. Magic's battlefield effect is
  on the fighter's willingness to fight and on the enemy's fear.
- **Anti-colonial magic.** Ghost Dance, Boxer Uprising and Maji Maji
  relied on magical rituals for protection against European weapons;
  these were mass mobilisation movements whose military failure did not
  erase their political significance `[7]`. Colonial disruption broke
  monopolies and created new magical economies `[7]`.
- **Contemporary armed groups.** Sub-Saharan armed groups (Dozos, LRA,
  CDF in Sierra Leone, Maï-Maï, Anti-Balaka) use charms and mystical
  weapons; spiritual beliefs shape behaviour, legitimation, mobilisation,
  cohesion, protection and compliance with humanitarian law `[4]`.
- **Mechanism.** War magic is a *morale, cohesion and legitimacy*
  capability. It can be modelled as a modifier to unit morale,
  willingness to engage, and recruitment. Overconfidence can produce
  catastrophic outcomes when protection is overestimated (design
  proposal).

### 2.7 Legitimacy and governance

Magic is a source of political legitimacy and a tool of rule.

- **Divine kingship and rainmaking.** Chiefs' and kings' legitimacy is
  tied to rain, fertility and protection; rainmaking is a political
  institution, not merely a ritual `[8][12][13]`.
- **Priestly monopoly and state religion.** A priestly class can become
  powerful through monopoly in supplying religious/magical goods, with
  state protection in exchange for legitimacy (divine-right style)
  `[27][30]`. Religious monopoly depends on a bargain between rulers and
  religious leaders; weak states grant more, strong states
  (caesaropapism) take control `[27]`.
- **Magic as political crime.** In medieval/early modern Europe, magic
  and treason intertwined; legislation against magic expressed piety and
  the ruler's role as protector, and shifted jurisdiction from church to
  state `[37][38]`.
- **Learned magic and rulers.** Rulers (e.g. Alfonso X of Castile)
  patronised learned magic (angelology, astral magic) to increase power,
  gain favour and annihilate enemies `[28]`.
- **Mechanism.** Magic is a *legitimacy and compliance* capability: it
  changes whether subjects obey, whether elites support a ruler, and
  whether rivals can claim authority. Design proposal: track "magical
  legitimacy" as a stock that rulers accumulate through successful
  rituals and lose through failure or scandal; rivals can contest it.

## 3. A slice through the ages and a wide gamut of cultures

### 3.1 Prehistory and ancient

- **Prehistoric healing/shamanism** (Upper Paleolithic, 30,000+ years)
  `[40]`. Shamanism as communal healing and divination; shamanism
  increases cohesion `[23]`. Foundations include plausible explanations of
  misfortune and demonising myths that justify violence `[39]`.
- **Ancient Near East / Egypt / Mesopotamia.** Healers combined
  diagnosis, prescription and incantation; temple training; magic and
  medicine were not separate categories. (Fee schedules by patient rank:
  see the medicine note.)
- **Ancient Greece.** No priestly monopoly; priests remained civilian
  officers; magic was practised by individuals and was later criminalised
  as it challenged central authority `[30]`.
- **Ancient China.** Rain-praying by emperor and officials; wu/exorcists;
  magic and state ritual intertwined `[9][14][15]`. Rain-praying validated
  the Son of Heaven; Heaven responds to appeal.
- **Levantine / Phoenician seafaring.** Storm and wayfinding deities,
  sacrifices, votive offerings, ritual masters `[32][33]`.

### 3.2 Medieval

- **Europe.** Service magic as a service industry used by rich and poor;
  cunning folk; monastic learned magic; magic as political crime
  `[17][19][29][37][38]`. Dissolution of monasteries (1536-40)
  dispersed occult texts and practitioners, democratising learned magic
  `[29]`. Service magicians treated magical knowledge as a commodity;
  income and market position varied by literacy and ritual complexity
  `[17][20]`. Fraud and coercion occurred `[18][21]`.
- **Islamic world.** Magical and astrological practices at courts;
  religious specialists; (design proposal: treat as part of the broader
  priestly/learned-magic spectrum).
- **Africa.** Rainmaking by chiefs; witchcraft accusations as social
  control; secret societies; magic in warfare in both historical and
  contemporary armed groups (e.g. Dozos) `[8][12][16][26][4]`.
  Pastoralist groups are less likely to hold witchcraft beliefs than
  agriculturalists, because mobility reduces vulnerability to fixed occult
  threats `[25]`.
- **Americas.** Aztec/Maya rain and planting rituals; Mesoamerican
  healers; Native American war medicine and charms `[10][1]`. Post-contact
  curanderismo, hoodoo, and other syncretisms are covered in the companion
  `historical-magic-beliefs.md`.
- **Oceania.** Mekeo war-sorcerers; Chamorro ancestral skulls; Maori
  tohunga and war rituals (see the companion `historical-magic-beliefs.md`
  for tohunga and ngangkari) `[5][6]`.
- **Tibet.** Tantric war magic and protector deities became state
  institutions under Mongol patronage `[2]`.

### 3.3 Early modern

- **Europe.** Witch hunts driven partly by economic behaviour (limited
  good, zero-sum) `[16]`. Service magic market with price lists `[18]`.
  Cunning folk could be expensive and blackmail clients `[21]`. Magic
  democratised after the Reformation `[29]`. Service magicians varied by
  literacy and ritual complexity `[17][20]`.
- **Colonial encounters.** Anti-colonial movements (Ghost Dance, Boxer,
  Maji Maji) used magic for protection against firearms `[7]`. Colonial
  disruption broke monopolies and created new magical economies `[7]`.

### 3.4 Modern

- **South Asia.** War magic appears in cross-cultural comparison
  (e.g. Tamil Tigers) as embodied practice and morale support `[1]`.
  Design proposal: treat South Asian tantric and devotional magic as part
  of the broader priestly/learned-magic and war-morale spectrum.
- **DRC bulletproofing spells** mobilising fighters `[3]`.
- **Contemporary African armed groups** (Dozos, Maï-Maï, Anti-Balaka)
  use charms and mystical weapons; spiritual beliefs shape warfare and
  compliance with humanitarian law `[4]`.
- **Magic persists as a service** (fortune-telling, healing, spiritual
  consultation) even in industrial societies; price and access vary
  `[17][20]`.

### 3.5 Regional gamut (summary table)

| Region | Magic in food | Magic in healing | Magic in war | Magic in transport/info | Controlling institution |
|---|---|---|---|---|---|
| Africa (West/Central/East/Southern) | Rainmaking by chiefs/rainmakers; fertility | Diviners, herbalists, sangomas; witchcraft accusations | Charms, bulletproofing, secret societies, Dozos | Travel charms, divination for theft | Chiefdom, secret societies, colonial disruption `[8][11][12][16][26][4]` |
| Americas (Mesoamerica, North America) | Rain/planting rituals (Maya, Aztec); fertility | Curanderos, shamans, midwives; temazcal | War medicine, war bundles, charms | Navigation charms, weather magic | Temple/priesthood, colonial church `[10][1]` |
| Asia (China, India, Tibet, Japan) | Rain-praying by emperor/officials | Ayurveda/TCM + incantation; wu/exorcists | Tantric war magic, protector deities | Ritual masters on ships, amulets | Emperor, priestly/monastic orders `[2][9][34]` |
| Europe (medieval/early modern) | Weather magic (witches), charms for livestock | Cunning folk, monastic magic, physicians | Magic as political crime; learned magic | Cauls, saint relics, astrology | Church, state, guilds `[16][17][19][37]` |
| Oceania (Polynesia, Melanesia, Micronesia) | Fertility/rain rituals | Tohunga, ngangkari, rongoā | War-sorcerers, ancestral skulls, mana | Navigation magic, wayfinding deities | Chiefs, tohunga, colonial missions `[5][6]` |
| Mediterranean / West Asia / global seafaring | — | — | — | Lapidary stones, travel chests, Phoenician marine religion, ritual masters on junks, sailors' cauls | Greek/Roman temples, rabbinic/synagogue networks, Phoenician city cults, Chinese ritual traditions `[31][32][33][34][35]` |

### 3.6 Practitioner types by social complexity

| Social complexity | Practitioner types | Typical services | Access |
|---|---|---|---|
| Foragers | Shamans | Healing, divination, communal ritual | Communal; shaman as community figure `[22][23]` |
| Agricultural | Shaman/healers + priests | Healing, fertility, rain, protection | Village and temple specialists `[22]` |
| Politically integrated | Healers, mediums, malevolent practitioners | Healing, divination, counter-magic, witch-finding | Urban markets; rural scarcity `[22][17]` |

## 4. What limits magic

Magic does not trivialise the world because it is constrained. The
constraints are the same across cultures; only their institutional form
varies.

### 4.1 Cost

- Magical services are priced; the table below gives the 1590
  Hertfordshire evidence `[18][19]`.
- Cunning folk in Italy could be expensive; wise-women blackmailed
  clients `[21]`. Ritual magicians (literate, complex rituals) charged
  more and served the upper gentry; cunning folk charged less and served
  lower echelons `[17]`. Service magicians' income and market position
  varied by literacy and ritual complexity `[20]`.
- Rainmaking and state rituals cost labour, materials and feasts
  `[8][9][12]`. (Design proposal: give each magical service a cost in
  money, labour, reagents and time; failure may still cost the full
  price.)

#### Service magic prices (early modern England)

| Service | Price | Source |
|---|---|---|
| Prognostication | 1s | `[18]` |
| Cure of changeling child | 6d | `[18]` |
| Stolen clothes (divination) | 5s | `[18]` |
| Lost horses | 12d + 20s promised | `[18]` |
| Arson divination | 40s + £20 promised | `[18]` |
| Unbewitching livestock | 10s | `[18][19]` |

### 4.2 Scarcity of practitioners

- Practitioner types track social complexity; in politically integrated
  societies, healers/mediums/malevolent practitioners proliferate but
  specialists remain few relative to population `[22]`.
- Literacy and ritual complexity restrict high-end magic to the few;
  cunning folk are more numerous but less powerful `[17]`. Service
  magicians' market position and income varied by literacy and ritual
  complexity `[20]`.
- (Design proposal: model practitioner supply as a profession with
  training time, apprenticeship, and a carrying capacity tied to
  population and institutional support; rural areas have few or none.)

### 4.3 Expertise and training

- Training ranges from inherited power (Aboriginal ngangkari) to
  apprenticeship (Kallawaya, Maori tohunga) to literacy-based learned
  magic (clerical underworld) `[17][22]`; the first three are detailed in
  the companion `historical-magic-beliefs.md`.
- Expertise determines which services a practitioner can offer and their
  success rate. Foundations of magical belief include intuitive
  explanations of misfortune and demonising myths `[39]`. (Design
  proposal: skill levels per service; higher skill raises success
  probability and lowers side-effect probability, but costs more.)

### 4.4 Side effects and backlash

- **Witchcraft accusations** fall on the poor, women and outsiders; they
  are a form of social control and can destroy households and communities
  `[16][26][39]`.
- **False beliefs persist** because failures are attributed to ritual
  error, not to the belief; bulletproofing spells mobilise fighters but
  can also lead to overconfident, catastrophic outcomes `[3][14]`.
  Cultural-evolutionary explanations account for the persistence of
  ineffective methods `[14]`.
- **Economic determinants of belief.** Pastoralist groups are less
  likely to believe in witches than agriculturalists, because mobility
  reduces vulnerability to fixed occult threats `[25]`.
- **Backlash against practitioners.** Magic as political crime in Europe;
  legislation, persecution, and shifting jurisdiction between church and
  state `[37][38]`.
- **Social cost of malevolent magic accusations.** In Africa, witchcraft
  beliefs have serious implications for development and social cohesion;
  accusations flourish under social stress `[26][39]`.
- (Design proposal: give malevolent-magic accusations a probability
  driven by stress, inequality and recent misfortune; accusations have
  costs (trials, executions, feuds) and can be weaponised.)

### 4.5 Social monopoly

- **Priestly/royal monopoly.** Where a monopoly on legitimate magic
  exists, it is a source of rent and legitimacy; breaking it (Reformation
  and dissolution of monasteries) democratises magic and creates
  competitive markets `[27][29][30]`.
- **Guild and state control.** States legislate against dangerous magic;
  guilds and temples control training and practice `[27][37]`.
- **Asymmetric access.** The state/ruler usually has the most powerful
  magic (rainmaking, war magic, legitimacy); ordinary people use cheaper
  service magic `[8][12][17]`.
- **Institutional forms depend on scarcity.** Rare vs. common magic
  produces different political adaptations: scarcity pushes magic into
  law, policing, administration and military organisation `[36]`.
- (Design proposal: track a "magical monopoly" variable per polity:
  high monopoly = few licensed practitioners, high prices, high
  legitimacy for rulers; low monopoly = competitive market, lower prices,
  more innovation and more accusations.)

## 5. Social distribution of magic

Who has magic matters more than how much.

- **Rulers and priests** hold the high magic: rainmaking, war magic,
  legitimacy, state protection `[2][8][12][27]`.
- **Elites** hire ritual magicians for complex, expensive operations
  (treasure, political magic, learned magic) `[17][28]`. Rulers patronised
  learned magic to increase power, gain favour and annihilate enemies
  `[28]`.
- **Commoners** use cunning folk for healing, finding, protection,
  divination; prices are low but not zero `[18][19]`.
- **Marginal figures** (vagrants, cunning women, dissident clerics)
  supply magic in competitive markets; they are tolerated out of
  necessity and shunned for what they sell `[17][19][29]`.
- **Accused witches** are disproportionately poor women and outsiders;
  accusations are a mechanism of social control `[16][26][39]`.
- **Economic determinants.** Pastoralist groups are less likely to hold
  witchcraft beliefs than agriculturalists `[25]`. Foundations of magical
  belief include plausible explanations of misfortune and demonising myths
  `[39]`.
- (Design proposal: model magical access by social class and settlement
  size; urban centres have more practitioners and more variety; rural
  areas have fewer, more generalist ones.)

## 6. Mechanisms for a simulation (how to model magic as capability)

Design proposals (not from sources), informed by the design framework in
`[36]`:

1. **Magic as a capability layer.** Each polity/settlement has a set of
   magical services available, each with: cost, practitioner supply,
   skill distribution, success probability, side-effect probability,
   and authority (how much people believe it).
2. **Demand-driven.** Services are demanded where ordinary mechanisms
   fail or are absent (disease unexplained, theft undetected, rain
   uncertain, travel dangerous, war morale low).
3. **Belief drives action.** A bulletproofing spell raises willingness
   to fight even if it does not stop bullets; a rainmaking ritual
   raises willingness to plant; a travel charm raises willingness to
   sail. Model as morale/risk modifiers, not physics.
4. **Failure attribution.** Failures are attributed to ritual error,
   witchcraft or insufficient faith, not to the belief itself. This
   sustains beliefs and generates accusations.
5. **Monopoly and market.** Track magical monopoly per polity; it
   affects prices, legitimacy, innovation and conflict. Scarcity changes
   political adaptation `[36]`.
6. **Accusations as social mechanism.** Witchcraft accusations are a
   cost-bearing social process driven by stress and inequality, with
   effects on cohesion, labour supply and migration.
7. **Institutional adaptation.** Rare vs. common magic produces different
   institutional forms (law, policing, administration, military) `[36]`.

### Magical service archetypes

| Archetype | Bottleneck relieved | Primary effect | Failure mode |
|---|---|---|---|
| Healing | Unexplained/chronic disease | Survival, labour supply | Counter-magic market, accusations |
| Finding/divination | Theft, lost goods, uncertainty | Property recovery, trust | False positives, feuds |
| Protection (travel/war) | Dangerous travel/combat | Willingness to travel/fight | Overconfidence, catastrophic loss |
| Weather/rainmaking | Uncertain rainfall | Morale, planting, legitimacy | Blame, political instability |
| Legitimacy/ritual | Compliance, elite support | Obedience, ruler support | Scandal, contested authority |
| Information (oracles) | Scarce/unverifiable info | Decisions, belief | False prophecy, manipulation |

## 7. What matters for a simulation

### 7.1 Mechanisms worth modelling

1. **Service magic as an economic sector.** Healing, finding, protection,
   divination, love/kinship repair, weather magic, with prices, supply
   and demand `[17][18][19][20]`.
2. **Practitioner supply and training.** Types track social complexity;
   training time and apprenticeship; scarcity in rural areas
   `[22][17][20]`.
3. **Morale and cohesion effects of war magic.** Bulletproofing and
   invulnerability raise willingness to fight; overconfidence raises
   risk of catastrophic loss `[3]`.
4. **Legitimacy from magical success.** Rulers gain/lose legitimacy
   through rainmaking, war magic and protection `[2][8][12]`.
5. **Monopoly and market structure.** Priestly/royal monopoly vs.
   competitive service market; prices and innovation respond
   `[27][29]`; see the monopoly scalar proposal in §6 and §7.4.
6. **Accusations and side effects.** Witchcraft accusations as social
   control with economic and demographic costs `[16][26][39]`.
7. **Information value of divination.** Oracles/divination as channels
   with authority, cost and unverifiable provenance `[17][18]`.
8. **Travel magic as risk insurance.** Charms raise willingness to
   travel; actual risk unchanged or slightly changed `[31][32][35]`.
9. **Fraud and coercion.** Cunning folk could blackmail clients and sell
   disputed services; fraud is part of the market `[18][20][21]`.
10. **Economic determinants of belief.** Pastoralism vs. agriculture
    affects witchcraft beliefs `[25]`.

### 7.2 What to simplify

- Use a small set of **magical service archetypes** (healing, finding,
  protection, divination, weather, war-morale, legitimacy) with
  parameters, not individual spells.
- Model **efficacy as believed efficacy** producing morale/risk/cohesion
  modifiers, not physics-breaking effects.
- Model **practitioner supply** as a count per settlement with training
  time; ignore individual biographies.
- Model **cost** as money/labour/reagents per service; ignore exact
  ritual details.
- Model **monopoly** as a single scalar per polity.
- Model **accusations** as a probability driven by stress and inequality.
- Model **fraud** as a rate of disputed or ineffective services.

### 7.3 What to ignore (for this purpose)

- Exact spells, rituals, incantations, and magical theory.
- Individual magical duels and spectacular effects (unless the GM's
  setting enables them).
- Modern stage magic and scientific scepticism.
- Detailed theology; treat religion and magic as overlapping
  capabilities.
- Exact historical price lists beyond era-level orders of magnitude.

### 7.4 Concrete numbers / priors (design proposals and sources)

- Service magic prices (early modern England): see the table in §4.1
  `[18][19]`.
- Practitioner types by social complexity: shamans (foragers),
  shaman/healers + priests (agricultural), healers/mediums/malevolent
  (politically integrated) `[22]`.
- War magic adoption: 46 of 53 armed groups in eastern DRC used
  gri-gri bulletproofing spells `[3]`.
- Anti-colonial magic movements: Ghost Dance, Boxer, Maji Maji `[7]`.
- Rainmaking as political institution: chiefs' legitimacy tied to
  rainfall `[8][12][13]`.
- Practitioner training: apprenticeship (Kallawaya, tohunga) to
  literacy-based learned magic; inherited power (ngangkari) `[17][22]`.
- Design proposal: magical service cost 0.1-10 days' wages per use;
  success probability 0.3-0.7; side-effect probability 0.05-0.2 for
  malevolent magic accusations.
- Design proposal: morale bonus from war magic +10-30% willingness to
  engage; overconfidence penalty -20% survival in extreme cases.
- Design proposal: monopoly scalar 0-1; high monopoly (>=0.7) halves
  practitioner count and doubles prices but adds +20% ruler legitimacy.
- Design proposal: fraud rate 0.05-0.2 for low-skill practitioners;
  blackmail probability rises in competitive, low-monopoly markets.

## 8. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:

- `magic-services-and-practitioners.md` - service magic economy, cunning
  folk, prices, training, practitioner types, fraud.
- `magic-and-agriculture.md` - rainmaking, fertility, weather magic,
  agricultural ritual across cultures.
- `magic-and-war.md` - war magic, morale, bulletproofing, anti-colonial
  movements, legitimacy.
- `magic-and-healing.md` - shamanism, spiritual causation, cunning-folk
  healing, counter-magic.
- `magic-and-transport.md` - travel charms, maritime amulets, navigation
  magic.
- `magic-and-information.md` - divination, oracles, theft detection,
  prophecy.
- `magic-and-legitimacy.md` - divine kingship, priestly monopoly,
  political magic, magic as crime.
- `magic-and-social-control.md` - witchcraft accusations, side effects,
  monopoly, access by class, economic determinants.
- `magic-economics.md` - costs, scarcity, expertise, market structure,
  prices, constraints, fraud.

