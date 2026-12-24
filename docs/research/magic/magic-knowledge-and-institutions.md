# Magic: knowledge and institutions

> Research note, not a specification. Who knows magic, how it is learned and
> transmitted, secrecy and monopoly, guilds and schools, state control, the
> relationship between magic and religion, and the persecution of magical
> practitioners. Figures tagged `(estimate)` or `(contested)` are not direct
> measurements. Invented design proposals are marked as such. Sources are keyed
> `claim[1]`-`claim[48]` in the companion
> [`magic-knowledge-and-institutions-sources.md`](magic-knowledge-and-institutions-sources.md).

Units: practitioner counts per settlement/region; training time in years; fees in
the source's currency and year; trial numbers as counts of prosecutions/executions;
prevalence as percent of population believing. Where a figure is a modern
reconstruction, chronicler's claim, or estimate it is marked. Simulation
recommendations under "What matters for a simulation" are design proposals,
not historical findings.

Companion notes in this category: [`historical-magic-beliefs.md`](historical-magic-beliefs.md),
[`magic-economy-and-war.md`](magic-economy-and-war.md). Related:
[`../governance/`](../governance/), [`../information/transport.md`](../information/transport.md),
[`../technology/`](../technology/).

## 0. Summary

1. **Magic is learned, not innate, in most traditions.** Even where power is
   believed inborn, it must be trained, licensed, or initiated before use;
   shamans, sangomas, tohunga, and ritual magicians all pass through long
   apprenticeships. `claim[1]` `claim[24]` `claim[25]` `claim[45]` `claim[46]`
2. **Transmission runs on three channels: oral/apprenticeship, text, and
   institution.** Oral transmission dominates folk and shamanic magic; texts
   (grimoires, papyri, talismanic manuals) carry learned magic; institutions
   (temples, courts, guilds, universities, orders) certify and control it.
   `claim[3]` `claim[4]`
3. **Texts create monopoly and fragility at once.** A grimoire is a portable
   monopoly; burning books (Ephesus, Inquisition, Index) removes capability.
   The Acts 19 burning was valued at 50,000 drachmas. `claim[5]` `claim[6]`
4. **Secrecy is the default of high magic.** Learned magicians guard methods
   with oaths, cipher, and initiation grades; the cost is fraud, lost
   knowledge, and slow innovation. `claim[4]` `claim[7]`
5. **Institutions compete.** Temple, court, guild, university, monastery,
   madrasa, and secret order each claim authority over magic; the winner sets
   prices, legality, and who may practice. `claim[7]` `claim[8]`
6. **State control is the norm for high magic and the exception for folk
   magic.** Courts employ astrologers and alchemists; cunning folk are usually
   tolerated unless they harm or challenge authority. `claim[9]` `claim[10]`
7. **Magic and religion are not opposites.** In most societies magic is
   embedded in religion; the sharp split is a modern Western distinction.
   Integration level is a cultural parameter, not a universal. `claim[11]`
8. **Persecution is era- and culture-dependent, not universal.** Europe
   executed 40,000-60,000 in 1400-1775 (estimate, contested); Islamic
   pre-modern law rarely executed magicians; Africa sees modern witch-killings.
   `claim[2]` `claim[12]` `claim[13]`
9. **Costs of secrecy:** lost or garbled knowledge, fraud and blackmail,
   monopoly rents, slower diffusion, and vulnerability to persecution.
   `claim[4]` `claim[14]`
10. **Amulets and protective magic are the mass-market layer.** Evil-eye
    amulets (nazar, hamsa, fascinus) are ~5,000 years old and still mass
    market goods; belief in the evil eye is held by majorities in 20 of 39
    Muslim-majority countries surveyed (Pew 2012) and by a median 48% of
    adults in Central/Eastern Europe (Pew 2015). `claim[34]`
11. **Divination is a service, not a spell.** Diagnosis, prognosis, and
    lost-goods recovery are the commonest magical services; methods range from
    hepatoscopy and astrology to sortilege and geomancy. `claim[15]`
    `claim[16]` `claim[48]`
12. **For a simulation, model knowledge as a capability with transmission
    channels, institutions, and monopoly, not as a spell list.** Practitioner
    supply, training time, access tiers, and legitimacy are the levers.
    `claim[1]` `claim[9]`

## The problem

A world simulation needs magic to be a consequence of mechanisms. Who knows it,
how it is learned, who controls it, and who is punished for it all vary by
culture, era, and social rank. The core quantities are:

- **Knowledge holders** (shamans, priests, diviners, astrologers, alchemists,
  ritual magicians, cunning folk, witch-doctors, marabouts, debteras, fangshi,
  onmyoji, ba'alei shem, babalawo, curanderos, tohunga, ngangkari).
- **Transmission channels** (oral apprenticeship, initiation, text, institution,
  patronage).
- **Secrecy and access** (oaths, cipher, grades, licensing, fees).
- **Institutions** (temple, court, guild, university, monastery, madrasa,
  secret order).
- **State control** (licensing, monopoly, criminalisation).
- **Magic-religion integration** (embedded, tolerated, suppressed, persecuted).
- **Persecution** (none, fines, banishment, execution, mob violence).
- **Practitioner supply** (count per settlement, training time, carrying
  capacity).
- **Divination methods** (hepatoscopy, astrology, sortilege, geomancy, trance,
  spirit consultation). `claim[48]`
- **Amulets and talismans** (mass-market protective goods, ~5,000 years old).
  `claim[34]` `claim[47]`

## Master table: knowledge and institutions

| Institution / channel | Typical magic held | Who may learn | Cost to learn | Secrecy | Status |
|-----------------------|--------------------|---------------|---------------|---------|--------|
| Shaman / medicine person | Trance, healing, divination, weather | Calling/crisis + long apprenticeship; often hereditary | Years of training; gifts | Low-medium; community knowledge | Central `claim[1]` |
| Priest / temple magician | State ritual, oracles, temple healing, amulets | Temple training, literacy | Temple education | Medium; temple-controlled | High `claim[15]` |
| Diviner / oracle | Diagnosis, future, lost goods | Apprenticeship, calling | Fees, gifts | Low-medium | Respected/feared `claim[1]` |
| Astrologer | Natal, electional, medical, mundane | Literate; university/madrasa or court | Years of study | Medium; texts guarded | Elite until 17th c. `claim[16]` |
| Alchemist | Transmutation, elixir, lab technique | Literate; patronage | Lab cost, secrecy | High; ciphers | Scholarly/charlatan `claim[17]` |
| Learned magician / magus | Ritual magic, spirits, talismans | Literate; institution or patron | High cost, long training | High; oaths | Elite, suspect `claim[7]` |
| Cunning folk / wise folk | Healing, divination, protection, curse-lifting | Informal apprenticeship | Low; fees per service | Low; open practice | Commoner, tolerated `claim[10]` |
| Witch-doctor / nganga / sangoma | Diagnose/cure bewitchment | 5-7 years with elders | Years; gifts | Medium | Community `claim[1]` |
| Marabout | Blessings, amulets, healing, mediation | Sufi lineage, study | Study, lineage | Medium | Respected `claim[18]` |
| Debtera | Amulets (kitab), prayer, healing | Clerical training | Church education | Medium | Semi-clerical `claim[19]` |
| Fangshi | Alchemy, medicine, divination, immortality | Itinerant study | Patronage | Medium-high | Itinerant `claim[20]` |
| Onmyoji | Court divination, calendrics, protection | Court appointment | Court salary/training | Medium | Official `claim[21]` |
| Ba'al Shem | Practical Kabbalah, healing, thaumaturgy | Mystical study | Study, lineage | Medium-high | Respected `claim[22]` |
| Babalawo (Ifa) | Divination, healing, sacrifice, amulets | Long apprenticeship (10-20+ years); initiation | Years; memory of 256 odu | High; corpus secret | Respected/feared `claim[39]` |
| Curandero / curandera | Healing, cleansing, protection, divination | Apprenticeship, calling, sometimes inherited | Low-medium | Low-medium | Commoner, tolerated `claim[41]` |
| Tohunga (Maori) | Healing, tapu, divination, weather | Apprenticeship; often hereditary | Years; gifts | Medium | Respected `claim[45]` |
| Ngangkari (Aboriginal) | Healing, spirit extraction | Inherited power + apprenticeship | Years | Low-medium | Central `claim[46]` |
| Secret order (Golden Dawn etc.) | Ceremonial magic, Kabbalah, alchemy | Initiation, grades, oaths | Fees, study | High; graded | Elite/modern `claim[7]` |

## Mechanisms

### 1. Who knows magic: stratification by rank and complexity

Magic is not one profession. The simplest societies have a single magical
specialist (shaman) who heals, divines, and manages spirits. As societies
complexify, the role splits: priests manage state ritual, diviners diagnose,
astrologers and alchemists serve elites, and cunning folk serve commoners.
`claim[1]` `claim[23]`

- **Inborn vs. achieved power.** Some traditions hold that power is inherited
  (Aboriginal ngangkari, certain sangoma lineages); others that it is achieved
  through calling, crisis, or apprenticeship. Most combine both: an innate
  disposition plus training. `claim[1]` `claim[24]`
- **Literacy as a gate.** High magic (astrology, alchemy, ritual magic,
  Kabbalah) requires literacy and numeracy; folk magic does not. This alone
  creates a class divide in who can practice and what they can claim.
  `claim[16]` `claim[17]`
- **Gender.** In most societies women are over-represented among folk
  practitioners and under-represented among learned magicians and priests,
  though there are exceptions (women shamans in Siberia and the Americas;
  female sangomas; women Ifa priestesses, rare). `claim[1]` `claim[2]`
  `claim[39]`
- **Age.** Magical authority usually accrues with age; elders train juniors;
  child practitioners exist but are rare and usually framed as prodigies or
  possessed. `claim[1]`

### 2. Apprenticeship and initiation

Apprenticeship is the dominant transmission mechanism for magic worldwide.
`claim[1]` `claim[24]`

- **Shamans.** Training follows a calling or crisis (illness, near-death,
  spirit visitation) and a long apprenticeship to an elder; women can be
  shamans in many cultures. Payment is by reciprocity and gifts, not cash.
  `claim[1]`
- **Sangomas (Southern Africa).** Traditional training lasts 5-7 years with
  elders; urban shortcuts of months raise fraud concerns. `claim[25]`
- **Kallawaya (Andes), Maori tohunga, Aboriginal ngangkari.** Apprenticeship
  ranges from inherited power to years of training in herbs, ritual, and
  spirit relations. `claim[24]` `claim[45]` `claim[46]`
- **Yoruba babalawo (Ifa diviners).** Long training in oral corpus, odu
  verses, and ritual; initiation into grades; secrecy of portions of the
  corpus. Training takes 10-20+ years in traditional accounts; some sources
  give 3-15. `claim[39]` `claim[44]`
- **Islamic marabouts and debteras.** Lineage-based study; debteras are
  semi-clerical, trained in church schools. `claim[18]` `claim[19]`
- **Chinese fangshi.** Itinerant specialists combining alchemy, medicine, and
  divination; patronage by elites; training through master-disciple chains.
  `claim[20]`
- **Japanese onmyoji.** Court-appointed diviners and calendrical specialists;
  official training and salary. `claim[21]`
- **Jewish ba'alei shem.** Masters of the Name; practical Kabbalah; study of
  texts and letter-mysticism; often itinerant healers. `claim[22]`
- **Medieval European clergy.** The main practitioners, transcribers, and
  circulators of grimoires; magic practiced inside the church structure.
  `claim[4]` `claim[6]`
- **Renaissance learned magicians.** Agrippa, Paracelsus, Dee: university or
  self-taught; patronage; texts as the vehicle. `claim[7]` `claim[26]`
- **Curanderos / curanderas (Latin America).** Apprenticeship and calling;
  syncretic healing combining Catholic, indigenous, and African elements.
  `claim[41]`
- **Secret orders (18th-20th c.).** Hermetic Order of the Golden Dawn
  (founded 1887/88) had perhaps ~100 members at its height; graded
  initiation, oaths, and fees; schisms produced Alpha et Omega, Stella
  Matutina, and others. `claim[7]`

**Initiation** is the ritual that converts an outsider into a knower. Its
functions are social (bonding, hierarchy), epistemic (transmitting secrets),
and political (controlling supply). `claim[7]` `claim[27]`

- Grades create a ladder: neophyte -> adept -> master; each grade unlocks texts
  and techniques. `claim[7]`
- Oaths of secrecy are standard; breach can mean expulsion or worse.
  `claim[7]`
- Initiation often includes an ordeal, a secret name, or a token (ring, seal,
  paiza-like amulet) that authenticates the knower. `claim[7]` `claim[28]`

### 3. Texts and secret knowledge

Texts are the second great channel of transmission, and the main vehicle of
monopoly. `claim[4]` `claim[6]`

- **Grimoires.** Textbooks of magic: talismans, spells, divination, spirit
  summoning. The term is European but similar books exist worldwide (Jamaica
  to Sumatra). The earliest known grimoires were created in Europe and the
  ancient Near East. `claim[4]`
- **Ancient texts.** Mesopotamian cuneiform incantations (Uruk, 5th-4th c.
  BCE); Egyptian heka; Greek Magical Papyri (2nd c. BCE - 5th c. CE, ~80+
  papyri); Testament of Solomon; Sefer Raziel HaMalakh; Picatrix (10th-c.
  Arabic, 13th-c. Latin). `claim[4]` `claim[6]` `claim[36]`
- **Coptic magical texts.** ~600 surviving texts, 3rd-12th c. CE, on papyrus,
  parchment, ostraca; spells for healing, protection, love, curses; Christian
  in content but continuing pagan elements. `claim[38]`
- **Curse tablets (defixiones).** Thousands of lead tablets from the
  Mediterranean (5th c. BCE onward); binding, cursing, love spells; deposited
  in graves and wells. `claim[37]`
- **Scriptural magic.** The Quran is used as a source of barakah and healing;
  talismanic shirts inscribed with Quranic verses; 66 Quranic verses relate
  to magic. `claim[12]`
- **Secrecy mechanisms in texts.** Cipher and steganography (Trithemius's
  Steganographia, c. 1499, placed on the Index 1609-1900; its "spirit
  conjurations" revealed to be ciphers); cover texts; deliberate obscurity;
  "the names of the Goddess and the Horned God held secret to initiates"
  (Wicca); the Tetragrammaton in Judaism. `claim[11]` `claim[26]`
  `claim[35]`
- **Book burning as capability removal.** Acts 19: converts burned magic
  scrolls valued at 50,000 drachmas. The Index Librorum Prohibitorum (1599)
  listed grimoires; Inquisition destroyed heretics' books. `claim[5]`
  `claim[6]`
- **Print and diffusion.** Printing (from 1450s) mass-produced grimoires;
  Malleus Maleficarum printed 13 times 1487-1520 and 16 times 1574-1669;
  Bibliothèque bleue circulated cheap grimoires in France. `claim[2]` `claim[4]`
  `claim[6]`
- **Costs of textual secrecy.** Handwritten grimoires remained highly valued
  even after print because they were believed to carry inherent power; oral
  transmission decays; fraud and forgery are rampant (false attributions to
  Solomon, Moses, popes). `claim[4]` `claim[6]`

### 4. Licensing and regulation

Magic is regulated wherever the state or a church has the power to do so.
`claim[9]` `claim[10]`

- **Medical and magical licensing overlap.** Physicians and barber-surgeons
  lobbied against cunning folk for lost revenue (Rothenburg). In many
  societies the same license covers healing and magic because the roles
  overlap. `claim[29]`
- **Witchcraft acts.** England 1541, 1562, 1604; Scotland; colonial
  America. The 1735 Witchcraft Act treated magic as fraud rather than
  heresy, ending executions. `claim[2]` `claim[10]`
- **Inquisition.** Roman Catholic; focused on heresy, not witchcraft per se;
  Spanish Inquisition after 1610 largely stopped bothering witches (Salazar
  Frías investigation). `claim[30]`
- **Islamic law.** Quran does not prescribe punishment for magic; sihr is
  condemned but folk practice (talisman, marabouts, evil-eye protection) is
  widespread. Some jurisdictions (Saudi Arabia, Nigeria, Iran) criminalise
  sorcery, sometimes with death penalty; historically Ottoman courts rarely
  executed magicians. `claim[12]` `claim[13]`
- **Guild and university control.** Astrology and alchemy were taught in
  universities and madrasas; guilds controlled craft knowledge; medical
  faculties licensed physicians. `claim[16]` `claim[17]`
- **State monopoly of high magic.** Court astrologers and alchemists were
  salaried (Tycho, Kepler, and others); onmyoji were court officials; fangshi
  needed patrons. `claim[16]` `claim[20]` `claim[21]`

### 5. Patronage

Patronage is the main funding channel for high magic. `claim[9]` `claim[26]`

- **Rulers and nobles.** Astrology for legitimacy, war timing, health;
  alchemy for transmutation and medicine; ritual magic for political ends
  (John Dee, Agrippa, Alfonso X of Castile). `claim[9]` `claim[26]`
- **Temples and state.** Priest-magicians in Egypt, Mesopotamia,
  Mesoamerica; state oracles (Delphi, Dodona); Inca state divination.
  `claim[15]` `claim[43]`
- **Merchants.** Amulets for trade safety; astrological election of ventures;
  cunning folk for lost goods. `claim[10]`
- **Commoners.** Cunning folk, diviners, amulets, evil-eye protection.
  `claim[10]`
- **Military.** Magical warfare technologies (bulletproofing charms in Congo)
  serve group efficiency and morale. `claim[31]`
- **Costs of patronage.** The patron owns the magician's output and can
  withdraw support; magicians compete for patrons; failure means loss of
  status and sometimes life (astrologers blamed for bad predictions).
  `claim[9]` `claim[26]`

### 6. Competing institutions

Magic is contested territory among institutions. `claim[7]` `claim[8]`
`claim[11]`

| Institution | Claim over magic | Mechanism | Typical outcome |
|-------------|------------------|-----------|-----------------|
| Temple / church | Monopoly on legitimate supernatural | Priestly training, sacraments, exorcism | Integrates folk magic; suppresses rivals `claim[11]` |
| Court / state | High magic for legitimacy and war | Salaried magicians, licensing | Monopoly rents; political use `claim[9]` |
| Guild | Craft knowledge and training | Apprenticeship, secrecy, quality control | Slow diffusion; rent `claim[17]` |
| University / madrasa | Learned magic (astrology, alchemy) | Curriculum, degrees, texts | Professionalisation; exclusion `claim[16]` |
| Monastery | Custody of texts and practice | Scriptoria, libraries, exorcism | Preservation; occasional abuse `claim[6]` |
| Secret order | Graded esoteric knowledge | Initiation, oaths, grades | Elite monopoly; schism `claim[7]` |
| Folk / community | Practical service magic | Reputation, reciprocity | Tolerated; scapegoated `claim[10]` |

- **Religious monopoly.** A priestly class can become powerful through
  monopoly in supplying religious/magical goods, with state protection in
  exchange for legitimacy. Monopoly depends on a bargain between rulers and
  religious leaders; weak states grant more, strong states (caesaropapism)
  take control. `claim[8]` `claim[9]`
- **Breakdown of monopoly.** Dissolution of monasteries (1536-40) dispersed
  occult texts and practitioners, democratising learned magic; the
  Reformation and colonial disruption broke monopolies and created
  competitive service markets. `claim[9]` `claim[32]`
- **Syncretism.** Magic and religion coexist and borrow: Coptic Christians
  wrote magical spells 3rd-12th c.; Vodou and Santeria alongside
  Catholicism; folk religion alongside Shinto/Buddhism. `claim[11]`
  `claim[38]`

### 7. State control and persecution

Persecution is not universal; it is a policy choice that varies by era and
culture. `claim[2]` `claim[12]` `claim[13]`

- **Pre-modern Europe.** Cunning folk mostly tolerated; witchcraft laws
  (1541, 1562 England) targeted harmful magic; death penalty rare for
  cunning folk (4 of 400 Essex witch-trial accused). Enforcement shifted to
  "superstition" fines/banishment by the 18th century (Witchcraft Act 1735
  treated magic as fraud). `claim[10]`
- **Early-modern witch trials (1400-1775).** ~100,000 prosecuted in Europe
  and British America; 40,000-60,000 executed (estimate, contested). Peak
  1560-1630 (>40,000 deaths in that window). ~80% of convicted were women,
  mostly over 40. Cunning folk were a minority of accused. `claim[2]`
- **Regional variation.** Catholic Spain/Portugal had few witch trials
  (Inquisition focused on heresy); Protestant Scotland had many; Southern
  German prince-bishoprics had mass trials (Würzburg 1626-31 ~900
  executed, estimate). `claim[2]` `claim[30]`
- **Salem (1692).** 20 executed in colonial New England. `claim[2]`
- **Islamic contexts.** Magic condemned in doctrine but folk practice
  tolerated; sorcery can carry death penalty in some jurisdictions (Saudi
  Arabia). Historically Ottoman courts rarely executed magicians; no
  witch-hunts comparable to Europe. `claim[12]` `claim[13]`
- **Africa (modern).** Witch-killings and child accusations continue; CAR
  convicts hundreds yearly; DRC 25,000-50,000 street children accused (2006
  estimate); Nigeria ~15,000 children accused, ~1,000 murdered (2000-2010,
  Akwa Ibom/Cross River). Ghana has 6 witch camps housing ~1,000 women.
  `claim[33]`
- **Legal frameworks.** Many African states criminalise accusations
  (colonial-era laws) leading to vigilante violence; some (Ghana) plan to
  close camps. `claim[33]`
- **Colonialism.** European powers suppressed indigenous magic as
  "backward," criminalising accusations; post-independence states still
  grapple with witchcraft violence. `claim[33]`
- **Latin America.** Curanderismo and brujeria persist; colonial-era
  inquisitions (Mexico, Peru) tried sorcery and idolatry; syncretic
  religions (Vodou, Santeria, Candomble) blend magic with Catholicism.
  `claim[41]`

### 8. Magic and religion

Magic and religion are not opposites in most societies; the sharp distinction
is a modern scholarly invention. `claim[11]`

- **Integration.** In small-scale and folk religions, magic is embedded in
  ritual (shamanism, folk Christianity, folk Islam). `claim[1]` `claim[11]`
- **Priest-magician overlap.** Egyptian heka, Mesopotamian asipu/asu,
  Mesoamerican shamans; temple healing (Asclepieia, incubation) is a form of
  magic. `claim[15]`
- **Tolerance of "white" magic.** European churches often tolerated
  protective magic and amulets; clergy themselves practiced necromancy in the
  medieval period. `claim[6]` `claim[10]`
- **Suppression of "black" magic.** Heresy and witchcraft laws target
  harmful magic and diabolism. `claim[2]` `claim[30]`
- **Islamic context.** Magic (sihr) is condemned in doctrine but folk
  practice (amulets, marabouts, evil-eye protection) is widespread; the
  Quran acknowledges magic's reality (Harut and Marut). `claim[12]`
- **Christian context.** The Bible condemns witchcraft (Exodus 22:18) but
  medieval doctrine initially denied witches existed (Canon Episcopi); the
  shift to diabolical witchcraft came in the 15th century. `claim[2]`
  `claim[30]`
- **True names.** Knowing a being's true name grants power over it; Wicca
  holds the Goddess/Horned God names secret to initiates; Judaism uses the
  Tetragrammaton; Hinduism chants divine names. `claim[11]`

### 9. Amulets and protective magic

Amulets are the mass-market layer of magic: cheap, universal, and
long-lived. `claim[34]` `claim[47]`

- **Evil eye.** Amulets against the evil eye (nazar, hamsa, fascinus) are
  ~5,000 years old; the belief is documented from Mesopotamia and Egypt and
  spread across the Mediterranean, Middle East, South Asia, and Latin
  America. `claim[34]`
- **Prevalence.** Pew 2012: majorities in 20 of 39 Muslim-majority
  countries believe in the evil eye. Pew 2015: median 48% in Central/Eastern
  Europe (Greece 66%, Russia 56%). `claim[34]`
- **Jinn.** Majority of Muslims in MENA, Turkey, South Asia, and Southeast
  Asia believe in jinn (Pew 2011-12). `claim[12]`
- **Scriptural amulets.** Quranic verses, saint names, and psalms inscribed
  on shirts, scrolls, and metal; used for healing and protection.
  `claim[12]` `claim[19]`

### 10. Costs of secrecy

Secrecy has real costs that a simulation should not ignore. `claim[4]`
`claim[14]`

- **Lost knowledge.** Oral transmission decays; ciphered texts are lost;
  burned libraries (Alexandria, Inquisition) remove capability permanently.
  `claim[4]` `claim[5]`
- **Fraud and blackmail.** Cunning folk could be expensive and blackmail
  clients (threatening worse harm); wise-women in Italy; fraud litigation in
  Britain. `claim[10]` `claim[29]`
- **Monopoly rents.** Secrecy sustains high prices for high magic; breaking
  secrecy (printing, Reformation) collapses prices. `claim[6]` `claim[9]`
- **Slow innovation.** Guarded knowledge diffuses slowly; guilds and orders
  resist change. `claim[7]` `claim[17]`
- **Vulnerability to persecution.** Secret practice is easily reframed as
  conspiracy; witch trials targeted secret gatherings. `claim[2]`
- **Success attribution.** Secrecy makes success unverifiable; beliefs
  persist because failures are attributed to ritual error, not to the belief.
  `claim[31]`

### 11. Divination as a service

Divination is the commonest magical service: diagnosis, prognosis, finding
lost goods, timing decisions. `claim[15]` `claim[16]` `claim[48]`

- **Methods.** Hepatoscopy (Mesopotamia); astrology (natal, electional,
  medical, mundane); sortilege (lots, bones, cowries); geomancy; trance and
  spirit consultation; Ifa (256 odu). `claim[15]` `claim[16]` `claim[39]`
  `claim[48]`
- **Social role.** Diviners are respected and feared; they diagnose
  bewitchment, guide decisions, and legitimate rulers. `claim[1]`
  `claim[15]`
- **State use.** Court astrologers and onmyoji advised on war, succession,
  and health; Inca and Mesopotamian states ran official divination.
  `claim[16]` `claim[21]` `claim[43]`

## Slice through the ages

### Prehistory (before writing, to ~3000 BCE)

- Shamanic healing and divination; women as family herbalists; oral
  knowledge. No written magic texts; magic embedded in ritual and daily life.
  `claim[1]` `claim[15]`
- Amulets and protective objects from ~5,000 years ago (evil eye).
  `claim[34]`
- Trepanation and early surgery overlap with magical healing. `claim[23]`
  `claim[40]`
- Aboriginal ngangkari (inherited power, healing, spirit extraction); Maori
  tohunga; Kallawaya (Andes) herbalists and ritual specialists; Indigenous
  American medicine people. `claim[24]` `claim[45]` `claim[46]`

### Ancient (c. 3000 BCE - 500 CE)

- **Mesopotamia.** Astrology from ~1800 BCE (Babylon); asipu (ritual/diviner)
  and asu (empirical) healers; divination by hepatoscopy, astrology.
  `claim[15]` `claim[16]`
- **Egypt.** Priest-healers, amulets (Eye of Horus), Book of the Dead spells;
  magic (heka) as part of religion and medicine; no connotation of impiety.
  `claim[11]` `claim[15]`
- **Greece/Rome.** Curse tablets (defixiones); Greek Magical Papyri; fascinus
  phallic charms; evil eye; magic as "unwelcome, improper expression" of
  religion. `claim[4]` `claim[11]` `claim[36]` `claim[37]`
- **India.** Jyotisha (astrology) from Vedanga Jyotisha; tantra; mantras;
  yantras. `claim[16]`
- **China.** Fangshi (Han dynasty) combine alchemy, medicine, divination,
  immortality; Chinese astrology from Zhou dynasty. `claim[20]`
- **Mesoamerica/Andes.** Shamans, diviners, priest-healers; Maya astronomy
  and astrology; Inca state divination (ceques, oracles). `claim[42]`
  `claim[43]` `claim[48]`
- **Africa.** Diviners, nganga, amulets; witchcraft beliefs; Yoruba religion
  and Ifa (ancient roots). `claim[1]` `claim[33]` `claim[44]`
- **Oceania.** Tohunga, ngangkari, healers; inherited power and
  apprenticeship. `claim[1]` `claim[24]`
- **Acts 19.** Ephesus converts burned magic scrolls worth 50,000 drachmas.
  `claim[5]`

### Medieval (c. 500-1450 CE)

- **Islamic world.** Astrology and alchemy flourish; court astrologers;
  marabouts; magic in prophetic medicine tradition; talismanic magic; Quranic
  treatment. `claim[12]` `claim[18]`
- **Europe.** Cunning folk, folk healers; clergy practice necromancy; Canon
  Episcopi denies witch reality; amulets and protective magic widespread;
  grimoires circulate; medieval clergy are main practitioners/transcribers;
  monasteries preserve texts. `claim[6]` `claim[10]`
- **China/Japan.** Onmyodo (Heian court divination); fangshi traditions.
  `claim[20]` `claim[21]`
- **India/Africa/Americas.** Traditional practices continue; Coptic magical
  texts (3rd-12th c.) in Egypt. `claim[1]` `claim[33]` `claim[38]`

### Early modern (c. 1450-1800)

- **Witch trials peak** (1560-1630); Malleus Maleficarum (1487) spreads
  diabolical witchcraft concept; printed 29 times 1487-1669. `claim[2]`
  `claim[4]`
- **Astrology** remains scholarly and court practice (Tycho, Kepler, and
  others as court astrologers). `claim[16]`
- **Alchemy** peaks in Europe (Paracelsus, Dee); patronage and fraud.
  `claim[17]` `claim[26]`
- **Cunning folk** persist; laws shift from execution to fines/fraud.
  `claim[10]`
- **Printing** mass-produces grimoires; Inquisition and Index suppress;
  Bibliothèque bleue circulates cheap grimoires; Trithemius's Steganographia
  on the Index 1609-1900. `claim[6]` `claim[35]`
- **Colonialism** exports European witchcraft concepts to the Americas.
  `claim[33]`
- **Dissolution of monasteries (1536-40)** democratises learned magic.
  `claim[9]`

### Modern (c. 1800-present)

- **Astrology** loses academic standing after the Enlightenment but persists
  popularly; 20th-c. resurgence. `claim[16]`
- **Alchemy** transforms into chemistry; esoteric alchemy persists.
  `claim[17]`
- **Witchcraft decriminalized** in Europe; laws repeal (1735 England).
  `claim[10]`
- **Secret orders** (Golden Dawn 1887/88, OTO, etc.) institutionalise
  graded esoteric knowledge. `claim[7]`
- **Africa.** Witch-killings, child accusations, witch camps persist; legal
  and NGO responses. `claim[33]`
- **Latin America.** Curanderismo, brujeria, syncretic religions
  (Vodou, Santeria, Candomble). `claim[41]`
- **Amulets.** Evil-eye beads, hamsa, nazar remain mass-market goods.
  `claim[34]`
- **Islamic world.** Modernist scholars reject magic; Salafi/Wahhabi
  movements criminalise sorcery; executions in Saudi Arabia, Gaza, etc.
  `claim[12]` `claim[13]`
- **Oceania.** Colonial suppression of tohunga and ngangkari; partial
  revival. `claim[45]` `claim[46]`

## Regional gamut

| Region | Knowledge holders | Transmission | Institutions | State/religion relation | Persecution |
|--------|-------------------|--------------|--------------|------------------------|-------------|
| **Africa** | Diviners, nganga, sangomas (5-7 yr), marabouts, debteras, babalawo | Apprenticeship, lineage, oral | Chiefdom, secret societies, colonial disruption | Embedded in religion; witchcraft as social regulation | Modern witch-killings, child accusations, camps `claim[1]` `claim[33]` `claim[39]` |
| **Americas (pre-contact)** | Shamans, medicine men/women, diviners | Apprenticeship, calling | Temple/priesthood, colonial church | Integrated; post-contact syncretism | Colonial suppression `claim[42]` `claim[43]` `claim[48]` |
| **Latin America (colonial-modern)** | Curanderos, brujos, espiritistas | Apprenticeship, calling, syncretism | Church, state, folk community | Syncretic (Catholic + indigenous + African) | Inquisition (colonial); tolerated/contested today `claim[41]` |
| **Asia** | Fangshi, onmyoji, jyotisha | Master-disciple, court appointment, text | Emperor, priestly/monastic orders, madrasa | Embedded; state-controlled high magic | Variable; criminalised sorcery in some states `claim[12]` `claim[20]` `claim[21]` |
| **Europe** | Cunning folk, court astrologers/alchemists, clergy | Apprenticeship, text, university | Church, state, guilds, universities, orders | Tolerance of white magic; persecution of black | 40,000-60,000 executed 1400-1775 (est.) `claim[2]` `claim[6]` `claim[10]` |
| **Middle East** | Court astrologers, Sufi healers | Lineage, text, madrasa | Mosque, state, Sufi orders | Folk practice tolerated; doctrine condemns sihr | Rare pre-modern; modern criminalisation `claim[12]` `claim[16]` `claim[18]` |
| **Oceania** | Tohunga, ngangkari, healers | Apprenticeship, inheritance | Chiefs, tohunga, colonial missions | Integrated; colonial suppression | Colonial-era suppression `claim[1]` `claim[24]` `claim[45]` `claim[46]` |

## Concrete numbers and priors

| Quantity | Value | Note |
|----------|-------|------|
| Witch trials prosecuted (Europe + British America, 1400-1775) | ~100,000 | estimate `claim[2]` |
| Witch trials executed (same) | 40,000-60,000 | estimate, contested `claim[2]` |
| Peak window deaths (1560-1630) | >40,000 | `claim[2]` |
| Würzburg trials (1626-31) executed | ~900 (estimate) | `claim[2]` |
| Salem (1692) executed | 20 | `claim[2]` |
| Convicted witches who were women | ~80% | `claim[2]` |
| Malleus Maleficarum printings | 13 (1487-1520) + 16 (1574-1669) | `claim[2]` `claim[4]` |
| Magic scrolls burned at Ephesus (Acts 19) | 50,000 drachmas value | `claim[5]` |
| Golden Dawn members at height | ~100 | `claim[7]` |
| Sangoma training (traditional) | 5-7 years | `claim[25]` |
| Babalawo (Ifa) training | 10-20+ years (some sources 3-15) | contested `claim[39]` |
| Cunning folk: Essex witch-trial accused | 4 of 400 | `claim[10]` |
| DRC street children accused (2006 est.) | 25,000-50,000 | `claim[33]` |
| Nigeria children accused (2000-2010, 2 states) | ~15,000 accused, ~1,000 murdered | `claim[33]` |
| Ghana witch camps | 6 camps, ~1,000 women | `claim[33]` |
| CAR witchcraft convictions | hundreds yearly | `claim[33]` |
| Evil-eye amulets | ~5,000 years old | `claim[34]` |
| Evil-eye belief (Pew 2012, Muslim-majority countries) | majorities in 20/39 | `claim[34]` |
| Evil-eye belief (Pew 2015, C/E Europe median) | 48% (Greece 66%, Russia 56%) | `claim[34]` |
| Muslims believing in jinn (Pew 2011-12) | majority in MENA, Turkey, S. Asia, SE Asia | `claim[12]` |
| Quranic verses relating to magic | 66 | `claim[12]` |
| Coptic magical texts surviving | ~600 (3rd-12th c.) | `claim[38]` |
| Greek Magical Papyri | ~80+ papyri (2nd c. BCE - 5th c. CE) | `claim[36]` |
| Defixiones (curse tablets) found | thousands (Med. basin) | `claim[37]` |
| Trithemius Steganographia on Index | 1609-1900 | `claim[35]` |

## What matters for a simulation

### Mechanisms worth modeling

1. **Knowledge transmission channels.** Oral apprenticeship, text, and
   institution; each with cost, latency, and failure rate. Magic spreads
   where channels exist and dies where they are cut. `claim[1]` `claim[4]`
2. **Practitioner supply.** Count per settlement with training time and
   carrying capacity tied to population and institutional support; rural
   areas have few or none. `claim[1]` `claim[24]`
3. **Access tiers.** Rulers and priests hold high magic; elites hire
   ritual magicians; commoners use cunning folk; amulets are universal.
   Price and access determine who can use magic. `claim[9]` `claim[10]`
4. **Secrecy and monopoly.** Track a monopoly scalar per polity: high
   monopoly = few licensed practitioners, high prices, high ruler
   legitimacy; low monopoly = competitive market, lower prices, more
   innovation, more accusations. `claim[7]` `claim[9]`
5. **Institutional competition.** Temple, court, guild, university, and
   secret order each claim authority; the winner sets legality and prices.
   `claim[7]` `claim[8]`
6. **Magic-religion integration.** Each culture has a default integration
   level (embedded, tolerated, suppressed, persecuted) affecting which
   services are legal and visible. `claim[11]`
7. **Persecution regimes.** By era and culture; affects practitioner
   survival and visibility. `claim[2]` `claim[12]` `claim[13]`
8. **Texts as capability.** Grimoires carry high magic; destroying them
   removes capability; printing diffuses it; handwritten copies retain
   prestige. `claim[4]` `claim[6]`
9. **Patronage.** Rulers employ astrologers/alchemists/magicians; magic
   affects legitimacy, war timing, succession. `claim[9]` `claim[26]`
10. **Costs of secrecy.** Lost knowledge, fraud, monopoly rents, slow
    diffusion, vulnerability to persecution. `claim[4]` `claim[14]`
11. **Initiation and grades.** Create hierarchy and control supply; breach
    of oath has consequences. `claim[7]`
12. **Belief prevalence.** Share of population believing in magic affects
    demand and social dynamics (evil eye, jinn). `claim[12]` `claim[34]`
13. **Amulets as mass-market goods.** Universal protective layer; tracks
    belief prevalence and trade networks. `claim[34]` `claim[47]`
14. **Divination as service.** Diagnosis/prognosis/lost goods; method by
    culture; affects decision-making and ruler legitimacy. `claim[15]`
    `claim[16]` `claim[48]`

### What to simplify

- Use **a few practitioner archetypes** per culture (shaman, priest/diviner,
  folk healer, learned magician, witch-doctor) rather than full taxonomies.
  `claim[1]` `claim[10]`
- Use **transmission channels** (oral, text, institution) with cost and
  failure rate rather than individual biographies. `claim[1]` `claim[4]`
- Use **a monopoly scalar** per polity rather than modeling guilds in
  detail. `claim[9]`
- Use **integration level** as a single per-culture parameter modified by
  era and contact. `claim[11]`
- Use **persecution intensity** as a function of state power and religious
  ideology rather than individual trials. `claim[2]` `claim[12]`
- Use **amulet prevalence** as a function of belief prevalence and trade,
  not individual craft. `claim[34]`

### What to ignore

- Exact ritual procedures, spells, incantations, and magical theory; use
  service categories. `claim[4]`
- Individual fraud litigation beyond cost modifiers. `claim[29]`
- Detailed astrological calculation; use "advises on timing" as a
  capability. `claim[16]`
- Modern occultism/neopaganism unless the setting includes them. `claim[7]`
- Exact historical price lists beyond era-level orders of magnitude.
  `claim[9]`

### Concrete numbers / priors

See the table in [Concrete numbers and priors](#concrete-numbers-and-priors)
above; it is the single list of figures for this note.

### Design proposals (invented)

- Design proposal (invented): magical knowledge diffusion rate = channel
  speed × literacy rate; high magic requires literacy ≥ some threshold.
- Design proposal (invented): monopoly scalar 0-1; high monopoly (≥0.7)
  halves practitioner count and doubles prices but adds +20% ruler
  legitimacy.
- Design proposal (invented): persecution intensity 0-1; above 0.5,
  practitioner survival drops sharply and magic goes underground (textual
  secrecy increases, oral transmission dominates).
- Design proposal (invented): amulet prevalence = belief prevalence × trade
  access; universal goods even where practitioners are scarce.

### Evidence caveat

Most numbers come from Wikipedia syntheses of contested scholarship.
Witch-trial totals (40,000-60,000 executed) are estimates with wide
disagreement; older figures (e.g., 9 million) are discredited. African
accusation counts are estimates from NGO and press reports, not censuses.
Practitioner densities, training times, and fees are anecdotal or
single-source; babalawo training figures vary (3-20+ years). Amulet
prevalence and belief percentages (Pew) are survey-based and modern.
Coptic/Greek magical text counts are corpus estimates, not censuses.
Treat all as priors and orders of magnitude. `claim[2]` `claim[33]`
`claim[34]` `claim[36]` `claim[38]` `claim[39]`

## Suggested finer sub-categories

This note spans prehistory to the present and several distinct mechanisms.
If split, natural seams are:

- **apprenticeship-and-initiation** (shamans, sangomas, tohunga, babalawo,
  master-disciple chains, grades, oaths).
- **texts-and-secret-knowledge** (grimoires, papyri, cipher, steganography,
  book burning, printing, Index, Coptic/Greek magical texts, defixiones).
- **licensing-and-regulation** (witchcraft acts, Inquisition, Islamic law,
  guilds, universities, medical overlap).
- **patronage-and-institutions** (court astrologers, alchemists, temple,
  monastery, secret orders, monopoly).
- **magic-and-religion** (integration, tolerance, suppression, Christian/
  Islamic views, true names).
- **persecution-and-witch-trials** (Europe, Islamic world, Africa, colonial,
  Latin America).
- **costs-of-secrecy** (lost knowledge, fraud, monopoly rents, slow
  diffusion).
- **amulets-and-protective-magic** (evil eye, nazar, hamsa, fascinus, jinn,
  scriptural amulets).
- **divination** (methods, social role, state use, Ifa, astrology).

Each could carry its own source list and numbers.