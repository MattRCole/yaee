# Historical magic beliefs

> Research note, not a specification. What people across history and cultures
> actually believed and practiced as magic — divination, curses and blessings,
> protective and healing magic, astrology, alchemy, witchcraft, and the roles of
> shamans, priests, and magicians — and how these practices functioned socially,
> economically, and politically regardless of whether magic is real. Figures
> tagged `(estimate)` or `(contested)` are not direct measurements. Sources are
> keyed in `historical-magic-beliefs-sources.md`; a bracketed number such as
> `[12]` refers to that entry.

Units: practitioner counts per settlement/region; fees in the source's currency
and year; trial numbers as counts of prosecutions/executions; prevalence as
percent of population believing. Where a figure is a modern reconstruction or
chronicler's claim it is marked. Simulation recommendations in "What matters
for a simulation" are design proposals, not historical findings.

Companion notes in this category: [`magic-economy-and-war.md`](magic-economy-and-war.md)
(how magical capability changes production, transport, information, and warfare).
Related: [`medicine-and-healing.md`](../health/medicine-and-healing.md),
[`disease-and-mortality.md`](../health/disease-and-mortality.md).

## 0. Summary

1. **Magic is an umbrella for practices aimed at influencing supernatural forces**;
   in every society it overlaps with religion and medicine and is performed by
   specialists who charge for it. [2][27]
2. **Divination is the diagnostic half of magic**: it finds causes (illness,
   misfortune, future events); manipulative magic (curses, healing, protection)
   is the therapeutic half. The two are usually performed by the same people. [4]
3. **Practitioner types are stratified.** Shamans (spirit journey, trance) serve
   small-scale societies; priests manage state/temple ritual; learned magicians
   (astrologers, alchemists, ritual magicians) serve elites; cunning folk and
   diviners serve commoners; witch-doctors/sangomas/nganga diagnose and cure
   supernatural harm. [3][5][6][7][14][15][16][19][20][32][33][36][41][42]
4. **Magic is an economy.** Fees range from reciprocity/gifts to high retainers
   for court astrologers and alchemists; amulets and charms are mass-market
   goods (evil-eye beads from ~1500 BCE; amulets ~5,000 years old). [8][22]
5. **Most magic is protective or healing, not aggressive.** Protective magic
   (amulets, wards, blessings) and healing magic dominate the record; curses
   and maleficium are a minority of practice but drive most punishment. [8][11][22]
6. **Religion and magic are not opposites.** Most religions incorporate
   protective/healing magic; the sharp "magic vs. religion" split is a modern
   scholarly distinction. [27]
7. **Punishment is era- and culture-dependent.** Pre-modern Europe mostly
   tolerated cunning folk; the early-modern witch trials (1400-1775) executed
   40,000-60,000 people (estimate, contested). Africa still sees witch-killings
   and child accusations today. [1][9][26][34]
8. **Astrology was a learned, elite practice** until the Enlightenment, closely
   tied to medicine, meteorology, and alchemy; court astrologers served rulers
   from Babylon (~1800 BCE) onward. [5][24]
9. **Alchemy was proto-chemistry with spiritual aims**, patronized by rulers and
   guarded by secrecy; it produced real laboratory technique. [6][25]
10. **Witchcraft beliefs function as social regulation**: accusations enforce
    norms, manage envy, and explain misfortune; they target vulnerable groups
    (older women, children, outsiders). [9][26]
11. **Magic varies by culture and era** in practitioner types, services, cost,
    patronage, relation to religion/medicine, punishment, and prevalence; a
    simulation must treat these as parameters, not labels. [2][3][7][9][27]
12. **Protective magic is universal consumption.** Evil-eye belief is found
    across the Mediterranean, West Asia, South Asia, Europe, and the Americas
    (via colonialism); amulets are cheap, mass-produced trade goods. [8][11][22]

## The problem

A world simulation needs magic to be a consequence of mechanisms, not a label.
Who practices, what they offer, what it costs, who pays, how it relates to
religion and medicine, and how it is punished or tolerated all vary by culture,
era, and social rank. The core quantities are:

- **Practitioner types** (shaman, priest, diviner, astrologer, alchemist,
  magician, cunning folk, witch-doctor/sangoma/nganga, curandero, marabout,
  debtera, fangshi, onmyoji, medicine man/woman, baal shem, tohunga, ngangkari,
  Ifa priest/babalawo, Daoist priest, Tibetan lama, Maya/Aztec/Inca priest).
- **Service types** (divination, healing, protection, cursing/blessing,
  weather, treasure-finding, spirit contact, love magic, rainmaking, travel
  protection, theft detection).
- **Cost and access** (reciprocity, fees, retainers, amulet prices, who can
  afford).
- **Patronage** (rulers, nobles, merchants, commoners, temples, state).
- **Relation to religion** (integrated, tolerated, suppressed, persecuted).
- **Relation to medicine** (overlapping, competing, fused).
- **Punishment/tolerance** (none, fines, banishment, execution, mob violence).
- **Prevalence** (share of population using magic; density of practitioners).

## Master table: practitioner types

| Practitioner | Regions/eras | Services | Payment | Status |
|--------------|--------------|----------|---------|--------|
| Shaman / medicine person | Prehistory; tribal societies worldwide | Trance, spirit journey, healing, divination, weather | Gifts, reciprocity, community support | Central, often feared/respected [3] |
| Priest / temple magician | Egypt, Mesopotamia, Greece/Rome, Mesoamerica, Asia, Andes | State ritual, oracles, temple healing, amulets | Temple offerings, state/charity | High, institutional [2][27] |
| Diviner / oracle | All eras, all cultures | Cause of illness/misfortune, future | Fees, gifts | Respected/feared [4][45] |
| Astrologer | Babylon onward; court and learned circles | Natal, electional, mundane, medical astrology | Retainers, fees | Learned, elite until 17th c. [5][24] |
| Alchemist | Hellenistic Egypt onward; China, India, Islam, Europe | Transmutation, elixir, panacea, lab technique | Patronage, secrecy | Scholarly/charlatan mix [6][25] |
| Learned magician / magus | Hellenistic, Renaissance, Islamic, Jewish | Ritual magic, spirit conjuration, talismans | Patronage, fees | Elite, often suspect [2][5][6][13][36][38] |
| Cunning folk / wise folk | Medieval-20th c. Europe | Healing, divination, protection, curse-lifting | Fees, in kind | Commoner, usually tolerated [7] |
| Witch-doctor / nganga / sangoma | Africa, Americas, Oceania | Diagnose/cure bewitchment, protect | Fees, gifts | Community-based [9][20][31][32][33] |
| Curandero / partera | Latin America (colonial-present) | Holistic healing, herbs, ritual, protection | Fees, reciprocity | Community-based [18][44] |
| Marabout | West Africa, Maghreb | Blessings, amulets, healing, mediation | Fees, gifts | Respected [16] |
| Debtera | Ethiopia | Amulets (kitab), prayer, healing | Fees, gifts | Semi-clerical [17] |
| Fangshi | China (Han onward) | Alchemy, medicine, divination, immortality | Patronage | Itinerant specialists [14] |
| Onmyoji | Japan (Heian onward) | Court divination, calendrics, protection | Court salary | Official [15] |
| Baal Shem | Jewish communities | Practical Kabbalah, healing, thaumaturgy | Fees, gifts | Respected [36][38] |
| Tohunga | Maori (New Zealand) | Priest-healer, spiritual/physical healing | Reciprocity, gifts | Community-based [41] |
| Ngangkari | Aboriginal Australia | Spiritual healing, extraction of foreign objects | Reciprocity | Community-based [42] |
| Babalawo (Ifa priest) | Yoruba (West Africa) | Divination via Ifa, healing, protection | Fees, gifts | Respected [43] |
| Daoist priest (daoshi) | China (Han onward) | Fulu talismans, exorcism, healing, ritual | Fees, patronage | Religious specialist [37][48] |
| Tibetan lama (tantric) | Tibet (7th c. onward) | Protector deities, war magic, healing, divination | Patronage, gifts | Religious/political [47] |
| Maya/Aztec/Inca priest | Mesoamerica/Andes (pre-contact) | Calendar divination, rain/planting rituals, healing | State/temple | High, institutional [5][46][49][50] |
| Hoodoo conjure doctor / rootworker | African American (colonial-present) | Healing, protection, cursing, divination | Fees | Community-based [35] |

## Mechanisms

### 1. What counted as magic

Magic is the application of beliefs, rituals, or actions intended to manipulate
natural or supernatural beings and forces. [2] It is usually divided into:

- **Divination** (diagnostic): astrology, sortilege (lots, cards, runes), scrying,
  necromancy, augury, omens, oracles. [4][5][21][45]
- **Manipulative magic** (therapeutic/aggressive): healing charms, blessings,
  curses, love magic, weather control, treasure-finding, protection. [2][8][11]
- **Protective/apotropaic magic**: amulets, wards, talismans, evil-eye beads,
  hamsa, phallic charms (fascinus), witch bottles, fulu talismans, kitab. [8][11][22][23][37]
- **High vs. low magic**: "high" (learned, ceremonial, elite) vs. "low"
  (folk, common, practical). [2]
- **White/gray/black**: helpful, neutral, harmful — a moral taxonomy applied
  by observers, not always by practitioners. [2]
- **Sympathetic/contagious magic**: objects once in contact retain a link;
  imitation produces effects (Frazer's laws). Underlies voodoo dolls, image
  magic, and much cursing. [2][12]

Most real practice is protective or healing; curses are a minority of
services but dominate legal records and fear. [1][7][8]

### 2. Who performed magic

**Shamans** (from Tungusic *šaman*) are the oldest identifiable magical
specialists: they enter trance, journey to spirit worlds, heal, divine, and
manage community relations with spirits. They are found in Siberia, the
Americas, Africa, Oceania, and parts of Asia; the role is often hereditary or
achieved through a calling/crisis and long apprenticeship. Women can be
shamans in many cultures. Shamans are paid by reciprocity and gifts, not cash,
and are central to small-scale societies. [3]

**Priests** manage state and temple ritual; in many societies (Egypt,
Mesopotamia, Mesoamerica, Andes, China, Japan) priest and magician overlap,
and temple healing (Asclepieia, incubation) is a form of magic. [2][27][49][50]

**Learned magicians** (astrologers, alchemists, ritual magicians, Kabbalists,
Daoist priests, onmyoji) are literate, often university- or madrasa-trained,
and serve elites. They use texts, talismans, and correspondences (planets,
metals, herbs). [5][6][13][14][15][36][37]

**Cunning folk / wise folk** are the European folk-magic practitioners
(medieval-20th c.): healers, diviners, protection-workers, curse-lifters.
They are usually commoners, often women, and generally tolerated because
the public distinguishes helpful from harmful magic. [7]

**Witch-doctors / nganga / sangoma** (Africa and diaspora) diagnose
supernatural harm, identify witches, and cure bewitchment; sangomas train
5-7 years with elders (ukuthwasa). [9][20][31][32][33]

**Curanderos, marabouts, debteras, fangshi, onmyoji, baalei shem, tohunga,
ngangkari, babalawos, Daoist priests, Tibetan lamas, and Maya/Aztec/Inca
priests** are regional specialist variants with similar functions. [14][15][16][17][18][19][36][37][41][42][43][47][48][49][50]

**Oracles and diviners** (Delphi, Dodona, Siwa, Maya calendar priests, Ifa
diviners) are institutional channels of divine knowledge, often state-funded
and politically powerful. [4][5][43][46]

### 3. Services offered

- **Divination**: diagnosis of illness/misfortune, future events, lost property,
  suitability of actions. Methods: astrology, lots, scrying, spirit possession,
  oracles (poison oracle among Azande), crab divination (Cameroon), Ifa
  (Yoruba), Maya calendar, Chinese and Indian astrology. [4][5][9][43][49]
- **Healing**: charms, herbs, exorcism, removal of evil eye, curse-lifting.
  Overlaps heavily with medicine. [7][9][18][39][44]
- **Protection**: amulets, wards, blessings, evil-eye beads, hamsa, fascinus,
  witch bottles, nazar, fulu talismans, kitab, gris-gris. [8][11][22][23][37]
- **Cursing / maleficium**: harm to enemies, love magic, weather, crop failure.
  A minority of services but the focus of most fear and prosecution. [1][7][12]
- **Spirit contact**: necromancy, mediumship, ancestor communication. [21]
- **Weather/rainmaking**: rain-praying, fertility rituals, weather magic. [5][9]
- **Other**: treasure-finding, love spells, legal success, safe travel, theft
  detection. [7][16]

### 4. Cost and payment

- **Reciprocity/gifts**: shamans and traditional healers in small-scale
  societies are paid by gifts and community support, not cash. [3][42]
- **Fees for service**: cunning folk charge per consultation/charm; cunning
  folk in Britain were sued by clients who felt cheated. [7]
- **Sliding scales by rank**: Hammurabi-style fee schedules (physician 5/3/2
  shekels by rank) have analogues in magical services in stratified societies. [medicine note]
- **Retainers**: court astrologers and alchemists (Tycho Brahe, Kepler,
  Galileo) were salaried by rulers; onmyoji held court salary. [5][15]
- **Mass-market amulets**: evil-eye beads produced from ~1500 BCE glass;
  nazar amulets are cheap and ubiquitous in Turkey; hamsa widespread. [8][22][23]
- **High-end secrecy**: alchemists guarded methods with ciphers; the
  philosopher's stone quest attracted patronage but also fraud. [6]
- **Sliding access**: urban elites buy learned magic; rural commoners buy
  cunning folk; amulets are universal. [7][8]
- **Early-modern price examples** (1590 Hertfordshire): prognostication 1s;
  cure of changeling child 6d; stolen clothes 5s; lost horses 12d + 20s
  promised; arson divination 40s + £20 promised; unbewitching livestock 10s. [7]
- **Rainmaking and state rituals** cost labour, materials, and feasts. [5][9]

### 5. Patronage

- **Rulers and nobles**: astrology (court astrologers from Babylon to
  Renaissance), alchemy (patrons funding labs), ritual magic (John Dee,
  Agrippa), tantric war magic (Tibetan lamas under Mongol patronage). Rulers
  used magic for legitimacy, war timing, health. [5][6][13][48]
- **Temples and state**: priest-magicians in Egypt/Mesopotamia/Mesoamerica/
  Andes/China/Japan; state oracles (Delphi, Dodona, Siwa); Inca state
  divination; Maya calendar priests. [2][4][5][46][49][50]
- **Merchants**: amulets for trade safety; astrological election of ventures;
  cunning folk for lost goods. [7][8]
- **Commoners**: cunning folk, diviners, amulets, evil-eye protection. [7][8]
- **Military**: magical warfare technologies (bulletproofing charms in Congo)
  serve group efficiency. [9]
- **Islamic courts**: court astrologers and alchemists in the medieval Islamic
  world; marabouts. [24][25][16]

### 6. Relation to religion

Magic and religion are not opposites in most societies; the sharp distinction
is a modern scholarly invention. [27] Patterns:

- **Integration**: in small-scale and folk religions, magic is embedded in
  ritual (shamanism, folk Christianity, folk Islam, Daoist ritual). [3][7][27][37][49]
- **Priest-magician overlap**: Egyptian *wab sxmt*, Mesopotamian *asipu*,
  Mesoamerican shamans, Inca priests, Daoist priests, Tibetan lamas. [2][48][49][50]
- **Tolerance of "white" magic**: European churches often tolerated protective
  magic and amulets; clergy themselves practiced necromancy in the medieval
  period. [1][7][28]
- **Suppression of "black" magic**: heresy and witchcraft laws target harmful
  magic and diabolism. [1][28]
- **Islamic context**: magic (*sihr*) is condemned in doctrine but folk
  practice (amulets, marabouts, evil-eye protection, ruqya healing) is
  widespread; the Qur'an acknowledges magic's reality; jinn are a real
  category. [29][39][40]
- **Christian context**: the Bible condemns witchcraft (*Exodus 22:18*) but
  medieval doctrine initially denied witches existed (Canon Episcopi); the
  shift to diabolical witchcraft came in the 15th century. [1][28]
- **Jewish context**: practical Kabbalah, Baal Shem, amulets, evil-eye
  protection; magic is both condemned (sorcery) and practiced (protective). [36][38]
- **Hindu/Buddhist context**: mantra, yantra, tantra; astrology (jyotisha)
  and ritual are integrated into religion; evil-eye (nazar) protection. [5][8]
- **Daoist context**: fulu talismans, exorcism, healing, immortality practices;
  magic is a core function of Daoist ritual specialists. [37][48]

### 7. Relation to medicine

Magic and medicine overlap extensively; healers and magicians are often the
same people. [medicine note][4][7][9]

- **Diagnosis**: divination identifies supernatural causes of illness
  (witchcraft, evil eye, spirit intrusion); medicine addresses physical
  symptoms. [4][9][39]
- **Treatment**: healing magic (charms, exorcism, amulets, ruqya, fulu) is a
  standard therapy; cunning folk and nganga are healers. [7][9][18][39][44]
- **Medical astrology**: natal and medical astrology determine treatment
  timing and prognosis; dominant until the Enlightenment. [5]
- **Alchemy**: produced panaceas and lab technique; proto-chemistry. [6]
- **Competition**: physicians and barber-surgeons sometimes lobbied against
  cunning folk (Rothenburg) for lost revenue. [7]
- **Traditional healers today**: sangomas, curanderos, marabouts, tohunga,
  ngangkari remain primary care in many regions. [9][18][32][33][41][42]

### 8. Punishment and tolerance

**Pre-modern Europe**: cunning folk mostly tolerated; witchcraft laws
(1541, 1562 England) targeted harmful magic; death penalty rare for cunning
folk (4 of 400 Essex witch-trial accused). Enforcement shifted to
"superstition" fines/banishment by the 18th century (Witchcraft Act 1735
treated magic as fraud). [7]

**Early-modern witch trials (1400-1775)**: ~100,000 prosecuted in Europe
and British America; 40,000-60,000 executed (estimate, contested). Peak
1560-1630 (>40,000 deaths in that window). ~80% of convicted were women,
mostly over 40. Cunning folk were a minority of accused. [1][7]

**Regional variation**: Catholic Spain/Portugal had few witch trials
(Inquisition focused on heresy); Protestant Scotland had many; Southern
German prince-bishoprics had mass trials (Würzburg 1626-31 ~900 executed, estimate). [1]

**Salem (1692)**: 20 executed in colonial New England. [1][30]

**Malleus Maleficarum (1487)**: the manual that spread the diabolical
witchcraft concept; 29 printings (13 in 1487-1520, 16 in 1574-1669). [1][10]

**Africa (modern)**: witch-killings and child accusations continue; CAR
convicts hundreds yearly; DRC 25,000-50,000 street children accused (2006
estimate); Nigeria ~15,000 children accused, ~1,000 murdered (2000-2010,
Akwa Ibom/Cross River). Ghana has 6 witch camps housing ~1,000 women. [9][34]

**Legal frameworks**: many African states criminalize accusations (colonial-
era laws) leading to vigilante violence; some (Ghana) plan to close camps. [9]

**Islamic contexts**: magic is condemned but folk practice tolerated; sorcery
can carry death penalty in some jurisdictions (Saudi Arabia). [29]

**Modern West**: magic decriminalized; witchcraft laws repealed (England
1735); modern paganism legal. Fraud laws apply. [7]

**Latin America**: brujeria and curanderismo blend indigenous, African, and
European magic; witchcraft accusations persist; colonial Inquisition
prosecuted magic. [44][35]

### 9. Magic and politics

- **Legitimacy**: rulers used astrology (election of reigns, war timing),
  divination, and ritual to legitimize rule; Inca and Aztec state divination;
  Tibetan lamas under Mongol patronage. [5][9][48][50]
- **Information control**: court astrologers and alchemists were advisors with
  real political influence. [5][6]
- **Scapegoating**: witch accusations target enemies and vulnerable groups;
  in Africa, witchcraft beliefs critique power/wealth accumulation. [9]
- **Social regulation**: accusations enforce norms and manage envy in
  zero-sum economies. [9]
- **Colonialism**: European powers suppressed indigenous magic as
  "backward," criminalizing accusations; post-independence states still
  grapple with witchcraft violence. [9][41][44]
- **Rainmaking as political institution**: chiefs' and kings' legitimacy tied
  to rainfall; rainmaking is a tool of rule. [5][9]

### 10. Prevalence and numbers

- **Practitioner density**: in 19th-c. Norway, every neighborhood had at
  least one folk-healer. [7]
- **Amulet prevalence**: evil-eye belief still common: Pew 2012 found
  majorities in 20 of 39 Muslim-majority countries; Pew 2015 found median
  48% in Central/Eastern Europe (Greece 66%, Russia 56%). [8]
- **Astrology**: dominant scholarly practice until the 17th c.; most cultures
  had astrological systems (Babylonian, Chinese, Hindu, Maya, Aztec). [5][49][50]
- **Witch trials**: see §8. [1]
- **African accusations**: see §8. [9]
- **Sangoma training**: 5-7 years traditional; urban shortcuts of months
  raise fraud concerns. [33]
- **Ifa divination**: a full Ifa corpus (256 odu) is memorized by trained
  babalawos; divination is a central social institution in Yoruba society. [43]
- **Daoist talismans**: fulu have been used since 2nd c. CE; widespread in
  Chinese folk religion. [37][48]

### 11. Divination systems by culture

- **Mesopotamia**: hepatoscopy (liver divination), astrology from ~1800 BCE,
  extispicy. [5][4]
- **Greece/Rome**: oracles (Delphi, Dodona, Siwa), augury, sortilege. [4][45]
- **China**: I Ching (Yijing), astrology (Chinese zodiac), feng shui,
  fangshi divination. [5][14]
- **India**: jyotisha (Vedic astrology), prasna (horary), tantra. [5]
- **Maya/Aztec**: calendar divination, augury from nature. [5][49][50]
- **Africa**: Ifa (Yoruba), poison oracle (Azande), crab divination
  (Cameroon), bone-throwing. [4][9][31][43]
- **Celtic/Germanic**: runes, ogham, lots. [4]

### 12. Protective magic mechanics

- **Evil eye**: belief in malevolent gaze causing harm; protection via
  amulets (nazar, hamsa, fascinus, cornicello, cimaruta), gestures (spitting,
  horns), and verbal formulas (masha'Allah, b'li ayin hara). Found in
  Mediterranean, West Asia, South Asia, Europe, Latin America (via
  colonialism); not originally in sub-Saharan Africa or Native America. [8]
- **Witch bottles**: buried bottles with urine, pins, etc. to trap/reflect
  curses; found in England and colonial America. [11]
- **Fascinus**: Roman phallic charms (1st c. BCE - 4th c. CE) as
  "lightning conductors for good luck." [8][11]
- **Fulu talismans**: Daoist written talismans for exorcism, healing,
  protection; used from 2nd c. CE. [37]
- **Kitab**: Ethiopian amulets written by debteras. [17]
- **Gris-gris**: West African amulets made by marabouts. [16]

### 13. Cursing and maleficium

- **Curse tablets (defixiones)**: Greek/Roman lead tablets buried in graves
  or springs to bind enemies; from 5th c. BCE. [12]
- **Greek Magical Papyri**: 2nd c. BCE - 5th c. CE; spells for love, curses,
  healing, protection; syncretic (Greek/Egyptian/Jewish). [13]
- **Image magic**: figurines used in curse and love spells (PGM). [13]
- **Love magic**: binding spells, philtres; common in Greek/Roman and
  medieval magic. [13][12]
- **Weather magic**: attributed to witches (causing frost, storm, hail). [5][9]

### 14. Spirit possession and mediumship

- **Spirit possession**: trance states where a spirit speaks through a person;
  central to shamanism, African and Afro-diasporic religions, and many
  healing traditions. [3][9][31]
- **Mediumship**: communication with spirits of the dead (necromancy) or
  ancestors; used for divination and healing. [21]
- **Ancestor veneration**: communication with ancestors as a form of magic/
  religion in Africa, Asia, and Oceania. [3][9]

## Slice through the ages

### Prehistory (before writing, to ~3000 BCE)

- Shamanic healing and divination; women as family herbalists; oral
  knowledge. [2][3]
- Amulets and protective objects from ~5,000 years ago (evil eye). [8]
- No written magic texts; magic embedded in ritual and daily life. [2][3]
- Trepanation and early surgery overlap with magical healing. [medicine note]
- Shamanism as communal healing (Upper Paleolithic, 30,000+ years). [3]

### Ancient (c. 3000 BCE - 500 CE)

- **Mesopotamia**: astrology from ~1800 BCE (Babylon); asipu (ritual/diviner)
  and asu (empirical) healers; divination by hepatoscopy, astrology. [5][2]
- **Egypt**: priest-healers, amulets (Eye of Horus), Book of the Dead spells,
  magic as part of religion and medicine. [2][22]
- **Greece/Rome**: curse tablets (defixiones) buried in graves/springs;
  Greek Magical Papyri (2nd c. BCE - 5th c. CE) mix spells, hymns, voces
  magicae; fascinus phallic charms; evil eye. [12][13][8][22]
- **India**: jyotisha (astrology) from Vedanga Jyotisha (~1400-200 BCE);
  tantra; mantras; yantras. [5]
- **China**: fangshi (Han dynasty) combine alchemy, medicine, divination,
  immortality; Chinese astrology from Zhou dynasty; fulu talismans from 2nd c.
  CE. [5][14][37]
- **Mesoamerica/Andes**: shamans, diviners, priest-healers; astrology
  (Maya); rain/planting rituals (Aztec, Maya); Inca state divination. [5][49][50]
- **Africa**: diviners, nganga, amulets; witchcraft beliefs; Ifa (Yoruba). [9][4][43]
- **Jewish**: early magic in rabbinic literature; evil eye; amulets. [38]
- **Oceania**: shamanic healers, divination, protective magic. [3]

### Medieval (c. 500-1450 CE)

- **Islamic world**: astrology and alchemy flourish; court astrologers;
  marabouts; magic in prophetic medicine tradition; ruqya healing; jinn
  beliefs. [5][6][16][24][25][29][39][40]
- **Europe**: cunning folk, folk healers; clergy practice necromancy; Canon
  Episcopi denies witch reality; amulets and protective magic widespread;
  Jewish practical Kabbalah and Baal Shem. [1][7][28][36][38]
- **China/Japan**: onmyodo (Heian court divination); fangshi traditions;
  Daoist fulu talismans. [15][37]
- **India/Africa/Americas**: traditional practices continue; Ifa, curanderismo
  roots. [3][9][4][44]
- **Tibet**: tantric Buddhism develops; protector deities; war magic emerges. [47]

### Early modern (c. 1450-1800)

- **Witch trials peak** (1560-1630); Malleus Maleficarum (1487) spreads
  diabolical witchcraft concept; 29 printings. [1][10]
- **Astrology** remains scholarly and court practice (Tycho, Kepler, Galileo
  as court astrologers). [5]
- **Alchemy** peaks in Europe (Paracelsus, Dee); patronage and fraud. [6]
- **Cunning folk** persist; laws shift from execution to fines/fraud. [7]
- **Colonialism** exports European witchcraft concepts to the Americas;
  brujeria and curanderismo develop. [9][35][44]
- **Tibet**: magic becomes integral to warfare and political legitimacy
  (5th Dalai Lama). [47]
- **Jewish**: practical Kabbalah and Baal Shem thrive in Eastern Europe. [36]

### Modern (c. 1800-present)

- **Astrology** loses academic standing after the Enlightenment but persists
  popularly; 20th-c. resurgence. [5]
- **Alchemy** transforms into chemistry; esoteric alchemy persists. [6]
- **Witchcraft decriminalized** in Europe; laws repeal (1735 England). [7]
- **Africa**: witch-killings, child accusations, witch camps persist; legal
  and NGO responses. [9][34]
- **Latin America**: curanderismo, brujeria, syncretic religions (Santeria,
  Vodou, Candomble). [18][35][44]
- **Amulets**: evil-eye beads, hamsa, nazar remain mass-market goods. [8]
- **Daoist and Tibetan** practices continue; fulu talismans still used. [37][47]

## Regional gamut

| Region | Key features |
|--------|--------------|
| **Africa** | Diviners, nganga, sangomas (5-7 yr training), marabouts, debteras (Ethiopia); Ifa (Yoruba); witchcraft beliefs as social regulation; modern witch-killings and child accusations; CAR hundreds convicted yearly; DRC 25,000-50,000 street children accused (2006 est.); Nigeria ~15,000 accused/~1,000 murdered (2000-2010); Ghana 6 witch camps ~1,000 women; gris-gris amulets; poison oracle (Azande); crab divination (Cameroon) [9][20][31][32][33][43] |
| **Americas (pre-contact)** | Shamans, medicine men/women, diviners; astrology (Maya, Aztec); healing magic; Inca state divination; rain/planting rituals; post-contact syncretism (curanderismo, hoodoo, rootwork, pow-wow, traiteurs, braucherei) [18][19][35][44][49][50] |
| **Asia** | Chinese fangshi (alchemy/divination/medicine); Daoist fulu talismans; onmyodo (Japan court); jyotisha (India); talismans (nazar, hamsa); Tibetan tantric magic; feng shui [5][14][15][37][47][48] |
| **Europe** | Cunning folk (tolerated), court astrologers/alchemists, witch trials (40,000-60,000 executed est.), amulets (evil eye, fascinus), necromancy by clergy, Jewish practical Kabbalah/Baal Shem, Greek/Roman curse tablets and PGM, runic magic. [1][5][6][7][8][12][13][36][38] |
| **Middle East** | Evil eye (nazar), hamsa; Islamic magic (sihr) condemned but folk practice widespread; ruqya healing; jinn; marabouts; curse tablets (lead scrolls); Jewish magic (Kabbalah, practical Kabbalah); Assyrian blue beads. [8][22][29][38][39][40] |
| **Oceania** | Shamanic healers (tohunga, ngangkari), divination, protective magic, spirit contact, Maori rongoa healing, Polynesian navigation magic. [3][41][42] |

## Concrete numbers and priors

| Quantity | Value | Source |
|----------|-------|--------|
| Witch trials prosecuted (Europe + British America, 1400-1775) | ~100,000 | [1] |
| Witch trials executed (same) | 40,000-60,000 (estimate, contested) | [1] |
| Peak window deaths (1560-1630) | >40,000 | [1] |
| Würzburg trials (1626-31) executed | ~900 (estimate) | [1] |
| Salem (1692) executed | 20 | [1][30] |
| Convicted witches who were women | ~80% | [1] |
| Evil-eye amulet age | ~5,000 years | [8] |
| Glass evil-eye beads | ~1500 BCE | [8] |
| Evil-eye belief (Pew 2012, Muslim-majority countries) | majorities in 20/39 | [8] |
| Evil-eye belief (Pew 2015, C/E Europe median) | 48% (Greece 66%, Russia 56%) | [8] |
| Sangoma training (traditional) | 5-7 years | [33] |
| DRC street children accused (2006 est.) | 25,000-50,000 | [9] |
| Nigeria children accused (2000-2010, 2 states) | ~15,000 accused, ~1,000 murdered | [9] |
| Ghana witch camps | 6 camps, ~1,000 women | [9][34] |
| CAR witchcraft convictions | hundreds yearly | [9] |
| Cunning folk: Essex witch-trial accused who were cunning folk | 4 of 400 | [7] |
| Norwegian folk-healers | at least 1 per neighborhood (19th c.) | [7] |
| Malleus Maleficarum printings | 29 (1487-1669) | [1][10] |
| Greek Magical Papyri date range | 2nd c. BCE - 5th c. CE | [13] |
| Fascinus charms date range | 1st c. BCE - 4th c. CE | [8] |
| Defixiones (curse tablets) earliest | 5th c. BCE | [12] |
| Fulu talismans in use | from 2nd c. CE | [37] |
| Court astrologer retainers | salaried (Tycho, Kepler, Galileo) | [5] |
| Early-modern service magic prices | 6d-40s per service (1590) | [7] |

## What matters for a simulation

### Mechanisms worth modeling

1. **Practitioner availability by settlement size and culture**: at least one
   magical specialist per community (shaman/diviner/cunning folk); larger
   settlements have specialists (astrologers, alchemists, court magicians,
   Daoist priests, onmyoji). Rural areas rely on folk healers and amulets. [3][7][9][14][15][37]
2. **Magic as a service economy**: fees by service type and social rank;
   reciprocity in small-scale societies; cash fees in complex ones; retainers
   for elites. Determines who can access magic. [3][6][7][8]
3. **Divination as diagnosis**: agents consult diviners before acting (war,
   marriage, healing, trade); divination results shape decisions and can be
   wrong or manipulated. [4][9][43]
4. **Protective magic as universal consumption**: amulets/wards are cheap,
   mass-produced goods; prevalence scales with belief and trade. [8][22][23]
5. **Magic-religion integration**: each culture has a default integration
   level (embedded, tolerated, suppressed, persecuted); affects which
   services are legal and visible. [27][28][29]
6. **Magic-medicine overlap**: healers and magicians share roles; magical
   healing is a treatment option with (in-sim) efficacy tiers. [4][7][9][39]
7. **Witchcraft accusations as social mechanism**: enforce norms, manage
   envy, explain misfortune; target vulnerable groups; can escalate to mob
   violence. Model as social process with costs. [9][26]
8. **Patronage and politics**: rulers employ astrologers/alchemists/magicians;
   magic affects legitimacy, war timing, succession. [5][6][9][48]
9. **Astrology as elite practice**: court astrologers advise rulers; medical
   astrology affects healing choices; declines after Enlightenment. [5][24]
10. **Alchemy as proto-science**: produces real techniques (metallurgy,
    medicine) alongside fraud; patronage-driven. [6][25]
11. **Punishment/tolerance regimes**: by era and culture; affects visibility
    and practitioner survival. [1][7][9][28][29][44]
12. **Belief prevalence**: share of population believing in magic (evil eye,
    witchcraft) affects demand and social dynamics. [8][9]
13. **Spirit possession and mediumship**: trance states and ancestor
    communication as healing/divination mechanisms. [3][9][21]
14. **Cursing/maleficium**: a minority of services but drives fear,
    prosecution, and social control. [1][7][12]
15. **Protective magic mechanics**: amulets, wards, talismans, fulu, kitab,
    gris-gris as trade goods with cultural prevalence. [8][11][17][22][37]

### What to simplify

- Use **a few practitioner archetypes** per culture (shaman, priest/diviner,
  folk healer, learned magician, witch-doctor) rather than full taxonomies. [3][7]
- Use **service categories** (divination, healing, protection, cursing,
  spirit contact) with representative costs. [4][7]
- Use **belief prevalence** as a single per-culture parameter modified by era
  and contact. [8][9]
- Use **accusation rates** as a function of inequality, norm violation, and
  vulnerability rather than individual psychology. [9]
- Use **amulet availability** as a trade good with era/culture prevalence. [8]
- Use **divination systems** as a per-culture default (astrology, Ifa, I Ching,
  calendar) rather than full mechanics. [5][43][49]
- Use **protective magic mechanics** as a small set of amulet types per
  culture. [8][11][37]

### What to ignore

- Exact ritual procedures, spells, and incantations; use service categories. [2]
- Real pharmacology of magical remedies; use efficacy tiers. [medicine note]
- Detailed astrological calculation; use "advises on timing" as a capability. [5]
- Individual fraud litigation beyond cost modifiers. [7]
- Modern occultism/neopaganism unless the setting includes them. [2]
- Exact talisman construction or fulu writing details; use "protection item"
  as a trade good. [37]

### Concrete numbers / priors

See the table in [Concrete numbers and priors](#concrete-numbers-and-priors)
above; it is the single list of figures for this note.

### Evidence caveat

Most numbers come from Wikipedia syntheses of contested scholarship.
Witch-trial totals (40,000-60,000 executed) are estimates with wide
disagreement; older figures (e.g., 9 million) are discredited. African
accusation counts are estimates from NGO and press reports, not censuses.
Practitioner densities and fees are anecdotal or single-source. Amulet
prevalence and belief percentages (Pew) are survey-based and modern. Evil-eye
belief is not originally found in sub-Saharan Africa or Native America
(colonial import). Treat all as priors and orders of magnitude. [1][8][9]

## Suggested finer sub-categories

This note spans prehistory to the present and several distinct mechanisms.
If split, natural seams are:

- **divination-and-oracles** (astrology, sortilege, scrying, necromancy,
  oracles, augury; diagnostic function; Ifa, I Ching, Maya calendar).
- **protective-and-healing-magic** (amulets, wards, evil eye, cunning folk,
  folk healing, curanderos, nganga, fulu, kitab, gris-gris; apotropaic
  economy).
- **curses-and-maleficium** (cursing, love magic, weather, crop magic;
  defixiones, PGM; fear and prosecution).
- **witchcraft-and-accusations** (witch trials, African witchcraft beliefs,
  social regulation, violence, Latin American brujeria).
- **learned-magic** (astrology, alchemy, ritual magic, magi, Kabbalah,
  Daoist magic, Tibetan tantric magic; elite patronage and secrecy).
- **magic-and-religion** (integration, tolerance, suppression, Christian/
  Islamic/Jewish/Hindu/Buddhist/Daoist views).
- **magic-and-medicine** (overlap, medical astrology, alchemy, traditional
  healers, ruqya, fulu healing).
- **shamans-and-specialists** (shamans, priests, diviners, marabouts,
  debteras, fangshi, onmyoji, medicine people, tohunga, ngangkari,
  babalawos, Daoist priests, Tibetan lamas).
- **spirit-possession-and-mediumship** (trance, mediumship, ancestor
  communication, necromancy).

Each could carry its own source list and numbers.