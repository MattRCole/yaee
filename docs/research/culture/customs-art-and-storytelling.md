# Customs, art, and storytelling

> Research note, not a specification. How everyday culture is made and expressed — rituals, festivals, music, dance, oral epic, games and sport, food customs, dress, art and architecture — and how customs carry memory, identity, and status across cultures and eras. Figures tagged `(estimate)` or `(contested)` are not direct measurements; conversions are the author's arithmetic. Sources are keyed `claim[1]`-`claim[124]` in the companion `customs-art-and-storytelling-sources.md`.

Units: person = one person; km = kilometres; CE/BCE = Common/Before Common Era; My = million years; % = percent of the relevant population. "Festival" = a recurring, calendared occasion with prescribed acts; "commensality" = eating together. Tags `claim[1]`-`claim[124]` refer to the annotated source list.

## 0. Summary

1. **Customs are learned, repeated, and enforced.** A custom forms when a group repeatedly does something in a fixed way, transmits it to newcomers, and sanctions deviation; it spreads by prestige, proximity, and enforcement, and decays when transmission breaks. `claim[1]`, `claim[2]`
2. **Festivals anchor the calendar.** Most agrarian societies ran on a small set of seasonal turning points (equinoxes, solstices, cross-quarter days); the Hittite spring festival lasted ~35-40 days, and Egyptian and Roman calendars carried dozens of dated rites. `claim[3]`, `claim[4]`, `claim[5]`
3. **Oral epic is composition in performance.** A singer recomposes each telling from formulas and themes; ~1/3 of Iliad/Odyssey lines recur; epics of 10,000+ lines are performed without rote memorisation. `claim[6]`, `claim[7]`
4. **Music is near-universal and old.** Bone flutes from Jiahu (China) are dated slightly after 8000 BCE and are still playable; the earliest firm musical instruments are >35,000 years old (Germany). `claim[8]`, `claim[9]`
5. **Talking drums are speech surrogates.** Hourglass drums imitate tonal language contours; audible 5-10 km, relayable village-to-village; the Yoruba *dundun* orchestra uses ~5-7 distinct drum types. `claim[10]`, `claim[11]`
6. **Commensality bonds and ranks.** Eating together is a human universal that tightens solidarity; it also redraws group boundaries and restores hierarchy; family meals are the common case, feasts the exceptional. `claim[12]`, `claim[13]`, `claim[14]`
7. **Feasting is resource-intensive spectacle.** Feasts require accumulating and spending large surpluses; in Papua New Guinea the drama is in distribution, not eating. `claim[15]`, `claim[16]`
8. **Dress signals status, and states police it.** Sumptuary laws regulated clothing by rank across pre-modern societies (300+ in Italian cities 1230-1500); dress is "a visible manifestation of the social order". `claim[17]`, `claim[18]`, `claim[19]`
9. **Monumental architecture is conspicuous energy.** Size, durable materials, and prominent placement signal power and organise labour; a monument's effect comes from dwarfing the viewer and making abstract authority physical. `claim[20]`, `claim[21]`, `claim[22]`
10. **Games and sport build community and display power.** The ancient Olympics drew ~50,000 spectators; the Mesoamerican ballgame had 1,500+ courts on 1,200 sites and 16,000 rubber balls imported yearly into Tenochtitlan. `claim[23]`, `claim[24]`, `claim[25]`
11. **Art carries identity and memory.** Rock art is repainted for millennia (Australia, from ~40,000 BCE); the earliest narrative scene is dated to at least 51,200 years ago (Sulawesi). `claim[26]`, `claim[27]`
12. **Customs are conservative but change.** They persist through enforcement and habit, and shift under contact, conquest, and state-building; the same act (a meal, a dance, a garment) can mean different things in different eras. `claim[28]`, `claim[29]`
13. **Hospitality and etiquette are daily status.** Greetings, table manners, and guest obligations encode rank in everyday acts and create cross-community obligation. `claim[96]`, `claim[97]`, `claim[109]`, `claim[110]`
14. **Funerary customs carry memory and status.** Funerals, mourning, and ancestor veneration are high-cost displays that renew community bonds and keep the dead as social actors. `claim[98]`, `claim[99]`
15. **Carnival and inversion renew hierarchy.** Temporary reversal of order releases tension and affirms the normal order by contrast. `claim[100]`, `claim[101]`
16. **Taboos and purity mark identity.** Prohibitions on acts, bodies, and places are stronger identity markers than prescriptions. `claim[59]`, `claim[102]`, `claim[116]`
17. **Customs carry tellings.** A festival re-enacts an origin story; the re-enactment makes a (possibly false) telling socially true. `claim[6]`, `claim[7]`, `claim[39]`, `claim[75]`, `claim[83]`

## 1. The problem

A world simulation that gives every population a single "culture" label misses how humans actually live. Culture is not a static attribute; it is a set of repeated, learned, and enforced practices — what people eat, wear, sing, play, build, and celebrate — that carry memory, mark identity, and display status. A GM asking "what do they do here, what do they eat, what do they build, why does this festival matter" needs mechanisms, not labels. `claim[30]`

The simulation question is not "what is their culture" but "which practices exist, how widely shared are they, who enforces them, how do they spread and fade, and how do they shape cooperation, conflict, and memory." This note gives the mechanisms and numbers; the sources give provenance and caveats.

For a multi-scale simulation, customs are a coarse-level property that must refine cleanly: a coarse "this region feasts at harvest" must become, when viewed finely, specific dishes, dates, roles, and songs rather than be reversed. Treat the coarse value as an estimate of a cluster of practices, and let refinement add detail.

## 2. Mechanisms

### 2.1 How customs form

A custom is a practice that is (a) repeated, (b) transmitted to newcomers, and (c) sanctioned when violated. Three inputs produce one: `claim[31]`, `claim[32]`

- **Repetition and routine.** Daily and seasonal routines (meals, greetings, work songs, planting rites) become habitual; habit lowers the cost of conformity. `claim[31]`
- **Transmission.** Parents, elders, peers, and specialists teach by demonstration and correction; initiation rites mark the moment a newcomer is expected to perform. `claim[33]`
- **Sanction.** Deviation draws ridicule, exclusion, or punishment; conformity earns belonging and status. The strength of sanction scales with how much the practice marks group membership. `claim[31]`, `claim[34]`

Customs form fastest around (i) survival-relevant acts (food, shelter, danger), (ii) life-course transitions (birth, puberty, marriage, death), and (iii) collective labour (harvest, building, war). These are the slots where repetition is forced and where failure is costly. `claim[31]`, `claim[35]`

**Ritual** is a custom with (a) a fixed sequence, (b) symbolic content, and (c) a special time/place/role. Not all customs are rituals, but most rituals are customs. Rituals are the most conservative customs because their fixed sequence makes deviation visible. `claim[36]`

### 2.2 How customs spread

Customs spread by four channels, with different speeds and reach: `claim[37]`, `claim[38]`

| Channel | Mechanism | Speed | Reach |
|---|---|---|---|
| **Proximity/contact** | Neighbours copy neighbours | Slow (decades-generations) | Local-regional |
| **Prestige bias** | Low-status groups copy high-status ones | Medium | Regional-empire |
| **Conformity bias** | Majority practice is adopted as "normal" | Medium | Regional |
| **Enforcement** | State/religion mandates or bans | Fast (years-decades) | Empire-global |

- **Prestige bias** is the dominant channel for elite customs (court dress, cuisine, music, religion). Conquered or subordinate populations adopt the conqueror's practices to gain status and avoid trouble. `claim[37]`, `claim[38]`
- **Conformity bias** explains why minority practices fade even without coercion: once a majority practice is visible, newcomers conform. `claim[37]`
- **Enforcement** (sumptuary laws, dress codes, language policy, religious bans on foods) accelerates spread but also produces resistance and covert persistence. `claim[17]`, `claim[19]`
- **Decay.** A custom fades when transmission breaks: migration, urbanisation, state schooling, or mass media replace it. Decay is usually generational (1-3 generations) for surface customs (dress, food) and slower for deep ones (religion, kinship rites). `claim[28]`, `claim[29]`

### 2.3 Festivals and the calendar

A **festival** is a recurring, calendared occasion with prescribed acts, roles, and often a public gathering. Festivals do four jobs: `claim[39]`, `claim[40]`

1. **Mark time.** They divide the year into named, meaningful segments and tell people when to plant, harvest, marry, and rest. `claim[39]`
2. **Coordinate labour and exchange.** Seasonal fairs, markets, and assemblies cluster around festival dates; medieval Welsh sources show gatherings, feasting, horse-racing, markets, and legal assemblies at the cross-quarter days. `claim[41]`
3. **Display and redistribute.** Feasts display wealth and generosity; rulers use them to assert legitimacy and build obligation. `claim[40]`, `claim[42]`
4. **Renew bonds and memory.** Festivals re-enact origin stories and re-bind the community to its past and its gods. `claim[39]`, `claim[43]`

**Calendar structure.** Agrarian calendars usually rest on a small set of astronomical anchors: `claim[41]`, `claim[44]`

- **Eight turning points** dominate medieval European practice: spring/autumn equinoxes (21 Mar, 21 Sep), summer/winter solstices (21 Jun, 21 Dec), and the four cross-quarter days (2 Feb, 1 May, 1 Aug, 31 Oct). In medieval Cemais (Wales), about 61% of church dedications (33 of 54) cluster within 43 days of a quarter day. `claim[41]`
- **Lunar months** structure many non-solar calendars (Islamic, Jewish, Chinese, Hindu); festivals fall on fixed lunar dates, so their solar date drifts. `claim[42]`
- **Egyptian calendar** (365 days, 12 months of 30 + 5 epagomenal days) carried dated rites in every month: New Year (month 1, day 1), the Wag festival (day 18), the 11-day Ipet festival for Amun, the Khoiak ceremonies (days 18-30 of month 4) centred on the Osiris myth. `claim[45]`
- **Roman calendar** was dense with ritual dates: the Vinalia Rustica (19 Aug), the Ludi Magni and Ludi Plebeii (9 days each in Sep and Nov), supplications of 1-3 days. Triumphs clustered on the Ides and Calends. `claim[46]`
- **Hittite festivals** could be long: the spring AN.TAH.SUM.SAR lasted ~35 days (expanded to 38-40 under Tutḫaliya IV); the autumn nuntarriyašḫa lasted ~40 days. `claim[47]`

**Duration and scale.** Festivals range from a single day to multi-week events. The Jagannath Rath Yatra (Puri, India) draws hundreds of thousands of devotees pulling colossal wooden chariots; the ancient Olympics drew ~50,000 spectators. `claim[42]`, `claim[23]`

### 2.4 Oral epic and storytelling

**Oral epic** is narrative poetry composed in performance by a singer who does not write. The singer recomposes each telling from a stock of **formulas** (metrical word-groups) and **themes** (repeated incidents). `claim[6]`, `claim[7]`

- **Formula.** A group of words regularly employed under the same metrical conditions to express a given essential idea ("rosy-fingered dawn", "wine-dark sea"). ~1/3 of Iliad/Odyssey lines recur at least once. `claim[6]`, `claim[7]`
- **Composition in performance.** The singer composes while performing and performs while composing; no rote memorisation of a fixed text. Epics of 10,000+ lines are delivered with uninterrupted fluency. `claim[6]`, `claim[7]`
- **Rhapsodes** at the Panathenaia performed the Iliad and Odyssey in relay in proper narrative sequence (the "Panathenaic Rule"), cooperating and competing. `claim[48]`
- **Storytelling** (prose) is more flexible than epic: tales, myths, jokes, and genealogies are transmitted with more variation and less fixed wording. It is the everyday carrier of memory and identity. `claim[49]`

**Why it matters.** Oral epic is a **memory technology**: it stores a community's history, values, and identity in a form that can be performed without writing. It is also **unstable**: each performance drifts, and the "text" is a snapshot of one performance, not an original. `claim[6]`, `claim[7]`

### 2.5 Music and dance

**Music** is a human universal, at least 35,000 years old; the earliest firm instruments are bone flutes from the Upper Palaeolithic (Germany, >35,000 BP). Bone flutes from Jiahu (China, slightly after 8000 BCE) are still playable. `claim[8]`, `claim[9]`

- **Functions.** Work songs, war songs, lullabies, dance accompaniment, ritual, entertainment, signalling (drums, horns), and identity marking. `claim[50]`
- **Instruments.** Four families: idiophones (rattles, bells, lithophones), membranophones (drums), aerophones (flutes, horns, trumpets), chordophones (bows, lutes, harps). Most pre-modern music is vocal and percussive; strings and winds dominate elite/urban traditions. `claim[50]`, `claim[51]`
- **Talking drums** (West/Central Africa, also Melanesia and SE Asia) are hourglass drums whose pitch is varied by squeezing leather cords, imitating the tone contours of tonal languages. A Yoruba *dundun* orchestra uses ~5-7 distinct drum types (gudugudu, kanango, kudi, keri-keri, isaju) plus the atumpan pair among the Akan. Audible 5-10 km, relayable village-to-village. `claim[10]`, `claim[11]`
- **Greek/Roman music** was mostly vocal; the *tympanon* (frame drum) was played almost exclusively by women in Dionysiac and Cybelean cults; drums had no place in military music. `claim[52]`
- **Dance** is movement patterned to music, usually communal and often gendered or status-marked. It accompanies ritual, courtship, war, and celebration, and is a major vehicle of identity (e.g., Māori haka, flamenco, Bharatanatyam). `claim[53]`, `claim[122]`, `claim[123]`, `claim[124]`
- **Scales and modes** are characteristic interval patterns; each tradition uses a small set, and they are strong identity markers (e.g., raga, maqam, church modes). `claim[114]`, `claim[115]`

### 2.6 Games and sport (social function)

Games and sport are not mere leisure; they do social work: `claim[54]`, `claim[55]`

- **Community building and identity.** Playing together builds solidarity; supporting a team marks belonging. `claim[54]`
- **Status acquisition and display.** Athletic victory brings prestige; sponsoring games brings political credit (Roman aediles). `claim[23]`, `claim[55]`
- **Dispute resolution and mediation.** The Mesoamerican ballgame was used to settle disputes between communities and maintain political boundaries. `claim[56]`
- **Gambling and economy.** Spectators bet; markets cluster around games (Mesoamerican ballgame courts sat beside marketplaces). `claim[56]`
- **Ritual and cosmology.** Games re-enact cosmic events (the ball as sun); some involve sacrifice. `claim[24]`, `claim[56]`

**Scale.** Ancient Olympics: ~50,000 spectators, ~1,000 years of competition. Mesoamerican ballgame: 1,500+ courts on 1,200 sites; 16,000 rubber balls imported annually into Tenochtitlan; courts existed in almost every community of size in Postclassic Guatemala. `claim[23]`, `claim[24]`, `claim[25]`

**Viewership.** Ballgame viewership was markedly curtailed compared to plaza capacity, favouring upper echelons; prime viewers were a fraction of those assembled. `claim[57]`

### 2.7 Food customs and commensality

**Commensality** (eating together) is a human universal with three social functions: `claim[12]`, `claim[13]`, `claim[58]`

1. **Nutritional coordination** — feeding the group.
2. **Social order and interaction** — conversation, bonding, information exchange.
3. **Symbolic display of stratified relations** — who sits where, who eats what, who serves.

- **Family meals** are the common case; feasts are the exceptional, large-scale version. `claim[12]`, `claim[14]`
- **Feasting** requires accumulating and spending significant surpluses; it coordinates labour and displays generosity. In extreme cases (Papua New Guinea), the drama is in gathering, displaying, and distributing food, not in eating it. `claim[15]`, `claim[16]`
- **Food taboos and prescriptions** maintain identity: Hindu vegetarianism (ahimsa), Jewish kashrut, Japanese rice as "we". Rules about what not to eat are often more identity-marking than rules about what to eat. `claim[59]`, `claim[60]`
- **Commensality redraws boundaries.** Eating together tightens solidarity but also redraws group limits and restores hierarchy; who is invited, who serves, and who eats first all encode rank. `claim[13]`, `claim[61]`
- **Social eating and well-being.** People who eat socially more often report higher happiness, trust, and community engagement; causal direction runs from eating together to bondedness. `claim[62]`

### 2.8 Dress and adornment

**Dress** is a visible, wearable signal of identity, status, and allegiance. It works because it is (a) public, (b) hard to ignore, and (c) cheap to change relative to other signals (accent, phenotype). `claim[63]`, `claim[64]`

- **Status signalling.** Ceremonial costume of ruling classes is "the visual manifestation of their status"; sumptuous fabrics and precious substances publicise wealth and power and command obedience. `claim[65]`, `claim[66]`
- **Identity marking.** Dress and hairstyle are "essential bearers of identity, social belonging and ritual"; the Ming founding emperor's hostility to Mongol dress shows how politically charged clothing is. `claim[67]`, `claim[68]`
- **Sumptuary laws.** States regulated clothing by rank across pre-modern societies: 300+ laws in Italian cities 1230-1500; England 1337 (fur restricted to knights); Ming Great Ming Code (1397); Ottoman kaftans as "the most potent and visible symbol of the empire's power". `claim[17]`, `claim[18]`, `claim[19]`, `claim[69]` (legal history: `class-status-and-gender.md` §9.1)
- **Enforcement and evasion.** Sumptuary laws were often evaded (fashion as individual identity) and sometimes used to raise revenue or grant exemptions to elites. `claim[18]`, `claim[70]`
- **Teotihuacan** warriors: costume submerges the body; rank, gender, and social role are expressed through "rich multivalent body ornamentation". `claim[71]`

### 2.9 Art and architecture: identity and power

**Art** (painting, sculpture, music, literature) and **architecture** are the durable, public media of culture. They do four jobs: `claim[20]`, `claim[72]`

1. **Signal power and legitimacy.** Monumental scale, durable materials, and prominent placement say "this ruler can command labour and resources". `claim[20]`, `claim[21]`
2. **Mark identity and belonging.** Styles, motifs, and building types say "we are X"; rock art is repainted for millennia to renew identity. `claim[26]`, `claim[73]`
3. **Carry memory.** Monuments are mnemonic devices (*monēre* = "to remind"); they mark places and episodes in collective memory. `claim[74]`, `claim[75]`
4. **Coordinate and awe.** Architecture shapes movement, gathering, and emotion; a monument dwarfs the individual and produces awe. `claim[22]`, `claim[76]`

- **Monumentality is relative and conspicuous.** A structure is monumental when its size, visibility, labour, or symbolic importance greatly exceeds ordinary buildings. The effect comes from conspicuous consumption of energy. `claim[20]`, `claim[21]`, `claim[77]`
- **Monumental discourse (Assmann).** In Egypt, pyramids and temples form a self-referential tradition: building a pyramid can be a statement about continuing an order, not about an individual king's power. Cultural memory is an elite practice. `claim[75]`
- **Rock art** is among the oldest art: the earliest minimum age for parietal art attributed to *Homo sapiens* is 67,800 years (Sulawesi hand stencil); the earliest narrative scene is at least 51,200 years (Sulawesi). Australian rock art at Ubirr is repainted for millennia from ~40,000 BCE. `claim[26]`, `claim[27]`, `claim[78]`
- **Identity and rock art.** Contemporary Indigenous artists use rock-art motifs deliberately to emphasise links to land and reclaim identity. `claim[73]`
- **Amphitheatres/theatres** as identity markers: the Roman amphitheatre/theatre at Pergamon (~20,000-22,000 capacity) was a signifier of Roman might, but its meaning depended on the city's continuing identity. `claim[79]`
- **Ziggurats** (Mesopotamia) were stepped temple platforms; their height symbolised sacred mountains and a link between earthly and divine realms; they expressed the city's resources and organisational capacity. `claim[80]`, `claim[81]`
- **Egyptian pylons** (monumental gates) were decorated with flagpoles and smiting scenes that communicated pharaonic power and repelled chaos. `claim[82]`

### 2.10 Customs as memory, identity, and status

Customs are the **substrate of cultural memory**: they carry the past into the present without writing. `claim[75]`, `claim[83]`

- **Memory.** Festivals re-enact origins; epic preserves history; monuments mark episodes; food taboos encode religious law; dance re-tells stories. `claim[39]`, `claim[6]`, `claim[74]`
- **Identity.** Shared practices (language, dress, food, music, ritual) are the markers by which groups recognise themselves and are recognised by others. `claim[63]`, `claim[64]`, `claim[84]`
- **Status.** Customs display rank: who leads the ritual, who sits at the head of the table, who wears the restricted fabric, who performs in the stadium. `claim[65]`, `claim[66]`, `claim[13]`
- **Conservatism and change.** Customs are conservative (sanctioned, habitual) but not frozen: they shift under contact, conquest, state-building, and technology. The same act can mean different things in different eras (a feast can be religious rite, political display, or tourist spectacle). `claim[28]`, `claim[29]`, `claim[85]`

### 2.11 Etiquette, hospitality, and guest-friendship

Etiquette = the unwritten rules of conduct in a society: greetings, table manners, deference, and forms of address. It is a custom that encodes rank and group membership in minute, daily acts. `claim[109]`

- **Hospitality** is a near-universal obligation: a host feeds and shelters a guest, often a stranger, and the guest owes respect and eventual reciprocity. In many societies hospitality is sacred (Greek xenia, Arabic diyafa). `claim[96]`, `claim[97]`, `claim[110]`
- **Guest-friendship** (xenia) creates fictive kinship between hosts and guests across communities, with obligations extending to descendants; it is a mechanism for safe travel and alliance-building in stateless settings. `claim[97]`
- **Reciprocity** (Mauss's gift) underlies hospitality: gifts create obligation; failure to reciprocate is a serious breach. `claim[110]`, `claim[111]`
- **Etiquette marks status**: forms of address, seating order, who speaks first, and how one eats all encode rank; breaches draw sanction. `claim[109]`, `claim[13]`
- **Greetings** (handshake, bow, kiss, nose-press, hand-on-heart) are identity markers and vary by culture and rank. `claim[109]`

### 2.12 Funerary customs and mourning

Death is a universal transition; every society has customs for the dead and the bereaved. `claim[98]`, `claim[99]`

- **Funerals** dispose of the body (burial, cremation, exposure, water) and mark the transition; method varies by ecology, religion, and status. `claim[98]`
- **Mourning** = prescribed grief: dress (black, white, sackcloth), duration, restrictions on activity, and ritual wailing. `claim[99]`
- **Ancestor veneration**: the dead remain social actors; offerings and festivals of the dead (Obon, Day of the Dead, Qingming) renew ties. `claim[98]`, `claim[99]`
- **Funerary feasting**: commensality at funerals redistributes surplus and re-binds the community; large funerals display status. `claim[15]`, `claim[12]`
- **Grave goods and monuments**: burial wealth signals status and belief in an afterlife; monumental tombs (pyramids, tumuli) display power. `claim[20]`, `claim[74]`

### 2.13 Carnival, inversion, and ritual reversal

Many societies have occasions where normal order is inverted: fools rule, genders swap, hierarchy is mocked. `claim[100]`, `claim[101]`

- **Carnival** (Latin America, Europe) = pre-Lenten festival with masks, parades, feasting, and temporary social inversion. `claim[100]`
- **World turned upside down**: a motif where servants command masters, animals speak, etc.; found in festivals, theatre, and folklore. `claim[101]`
- **Function**: inversion releases tension, renews hierarchy by temporarily suspending it, and affirms the normal order by contrast. `claim[100]`, `claim[101]`
- **Ritual clowns and tricksters** (Native American, African, medieval European) mediate between sacred and profane and can speak truth to power. `claim[100]`
- **Gender crossing** in ritual (men as women, women as men) marks transitions and asserts cosmological principles. `claim[100]`

### 2.14 Initiation and rites of passage (expanded)

Initiation = the custom by which a newcomer becomes a full member of a group. `claim[33]`, `claim[35]`, `claim[112]`, `claim[113]`

- **van Gennep's three phases**: separation, liminality, incorporation. `claim[35]`
- **Bodily marking**: circumcision, scarification, tattooing, tooth filing permanently mark membership and status. `claim[112]`, `claim[113]`, `claim[118]`
- **Seclusion and training**: initiates are removed, taught secrets, and tested. `claim[33]`
- **Gendered initiation**: male and female rites often separate; female initiation may include seclusion and instruction in adult roles. `claim[33]`, `claim[34]`
- **Age grades**: initiation cohorts become political units (see class note). `claim[33]`

### 2.15 Taboos beyond food: purity, pollution, and sacred places

Taboos = prohibitions on acts, objects, people, or places; they mark identity and maintain cosmic order. `claim[102]`, `claim[116]`

- **Purity and pollution** (Douglas): dirt is "matter out of place"; taboos protect social and cosmological boundaries. `claim[116]`
- **Menstrual and birth taboos**: women in childbirth/menstruation may be secluded; these rules vary widely. `claim[102]`
- **Death pollution**: handlers of the dead, graveyards, and mourners may be polluted and require purification. `claim[102]`, `claim[99]`
- **Sacred places**: temples, groves, mountains, and rivers may be taboo to enter, hunt, or build on; violations draw divine or communal sanction. `claim[102]`
- **Taboos are identity markers**: like food taboos, they say "we are X" and resist change. `claim[59]`, `claim[102]`

### 2.16 Pilgrimage and processions

Pilgrimage = journey to a sacred place; procession = communal movement through space. `claim[103]`, `claim[104]`

- **Pilgrimage** binds individuals to a sacred centre and to fellow pilgrims; it is a form of commensality and status display (wealth to travel). `claim[103]`
- **Processions** (religious, royal, funerary) display power and identity through movement, music, and costume. `claim[104]`, `claim[20]`
- **Routes** become sacred landscapes with shrines, inns, and economies. `claim[103]`
- **Pilgrimage as social leveller**: in principle all are equal before the sacred; in practice wealth buys comfort. `claim[103]`

### 2.17 Storytelling genres and proverbial wisdom

Beyond epic, societies carry memory in many genres. `claim[49]`, `claim[105]`, `claim[106]`

- **Myths** explain origins and cosmology; **legends** attach to places and people; **folktales** entertain and teach. `claim[49]`
- **Proverbs** compress social wisdom and are used in argument, judgment, and teaching. `claim[105]`
- **Jokes and riddles** mark group boundaries and test wit. `claim[106]`
- **Genealogies** are political documents: they establish claims to land, office, and marriage. `claim[49]`
- **Oral tradition is unstable** by nature: each retelling drifts; the "text" is a snapshot. `claim[6]`, `claim[7]`

### 2.18 Crafts, body art, and material culture as identity

The objects and bodies of a culture carry identity as much as its songs. `claim[107]`, `claim[108]`, `claim[117]`, `claim[118]`, `claim[119]`

- **Crafts** (pottery, weaving, metalwork) have regional styles that mark identity and trade networks; skill is transmitted by apprenticeship. `claim[107]`, `claim[108]`
- **Tattooing and body painting** mark identity, status, and life events; Polynesian tattoo, Māori tā moko, and Indigenous body paint are identity systems. `claim[118]`, `claim[119]`
- **Masquerades**: masks transform the wearer into spirit/ancestor; they are central to African and other festivals. `claim[117]`
- **Material culture** (clothing, tools, houses) is readable: an outsider can often identify origin from dress and objects. `claim[108]`, `claim[63]`
- **Tea ceremony** (Japan) and similar rituals (coffee, kava, mate) encode aesthetics, status, and social bonding. `claim[120]`

## 3. Slice through the ages

### 3.1 Prehistory (before ~3000 BCE)

- **Art is old.** First markings ~100,000 years ago (Africa); figurative art by ≥51,200 years ago (Sulawesi); Australian rock art repainted for millennia from ~40,000 BCE. `claim[26]`, `claim[27]`, `claim[78]`
- **Music is old.** Bone flutes >35,000 BP (Germany); Jiahu flutes slightly after 8000 BCE. `claim[8]`, `claim[9]`
- **Ritual and feasting.** Feasting appears with sedentism and storage; early feasts redistributed surplus and built obligation. `claim[15]`, `claim[40]`
- **No fixed calendar.** Seasonal rounds followed ecology; festivals were tied to plant/animal cycles rather than written dates. `claim[41]`
- **Oral transmission only.** Epic, myth, and genealogy were the only memory media; no records to correct drift. `claim[6]`
- **Dress and adornment.** Body paint, ochre, beads, and feathers marked identity and status; the earliest known beads are ~100,000 years old. `claim[86]`
- **Body art.** Tattooing and body painting mark identity and life events from early periods. `claim[118]`, `claim[119]`
- **Funerary customs.** Burial with grave goods appears early; mourning and ancestor veneration follow. `claim[98]`, `claim[99]`
- **Initiation.** Rites of passage (circumcision, scarification) mark adulthood and membership. `claim[33]`, `claim[112]`, `claim[113]`

### 3.2 Ancient (c. 3000 BCE - 500 CE)

- **Imperial festivals.** Egypt, Rome, Greece, and Mesopotamia ran dense ritual calendars; the Olympics (~776 BCE onward) drew ~50,000. `claim[45]`, `claim[46]`, `claim[23]`
- **Oral epic.** Homeric epics performed by rhapsodes; the Panathenaic Rule sequenced the Iliad/Odyssey. `claim[6]`, `claim[48]`
- **Music.** Greek/Roman vocal and percussive; drums in cults only. `claim[52]`
- **Games.** Olympics (athletics), Roman gladiatorial and circus games (massive audiences, political display). `claim[23]`, `claim[55]`
- **Dress.** Roman toga as citizenship marker; Greek chiton; Egyptian linen and regalia. `claim[63]`
- **Architecture.** Ziggurats, pyramids, temples, theatres, walls as power and identity signals. `claim[80]`, `claim[81]`, `claim[20]`
- **Pilgrimage and processions.** Sacred centres (Olympia, Delphi, Jerusalem) draw pilgrims; triumphs and religious processions display power. `claim[103]`, `claim[104]`, `claim[46]`
- **Etiquette and hospitality.** Guest-friendship (xenia) and hospitality obligations codified; table manners encode rank. `claim[97]`, `claim[109]`, `claim[13]`
- **Food.** Commensality and feasting as social glue; banquet seating encoded rank. `claim[12]`, `claim[13]`

### 3.3 Medieval (c. 500-1500 CE)

- **Church calendar.** Christian Europe ran on a dense calendar of saints' days, Lent/Easter, and the eight turning points; ~61% (33 of 54) of Welsh church dedications cluster within 43 days of a quarter day. `claim[41]`, `claim[87]`
- **Islamic festivals.** Eid al-Fitr (end of Ramadan), Eid al-Adha (end of Hajj); Fatimid Cairo added state-sponsored Mawlid processions with sugar sculptures and waqf endowments. `claim[42]`
- **Hindu festivals.** Rath Yatra at Puri drew hundreds of thousands. `claim[42]`
- **Oral epic.** Beowulf, chansons de geste, sagas; rhapsodic and scop traditions. `claim[6]`
- **Music.** Sacred (chant) and secular (troubadour, minstrel); instruments diversify. `claim[50]`
- **Games.** Tournaments, jousts, folk games; Mesoamerican ballgame in the Americas. `claim[24]`, `claim[56]`
- **Dress.** Sumptuary laws proliferate; heraldry as identity. `claim[17]`, `claim[18]`
- **Architecture.** Cathedrals, mosques, castles; monumental display of faith and power. `claim[20]`, `claim[81]`
- **Carnival and inversion.** Pre-Lenten carnival, Feast of Fools, ritual clowning. `claim[100]`, `claim[101]`
- **Masquerades and mystery plays.** Masks transform wearers into spirits; drama carries theology. `claim[117]`, `claim[49]`
- **Pilgrimage.** Routes (Camino, Hajj) with shrines, inns, and economies; pilgrimage as status display. `claim[103]`
- **Crafts.** Guilds transmit skill; regional styles mark identity. `claim[107]`, `claim[108]`

### 3.4 Early modern (c. 1500-1800)

- **Calendars standardise.** Gregorian reform (1582); print spreads calendars and almanacs. `claim[88]`
- **State festivals.** Royal entries, triumphs, public executions as spectacle; Ottoman kaftans as imperial symbol. `claim[42]`, `claim[69]`
- **Print and art.** Reproduction of images and music; art becomes a commodity and a status good. `claim[89]`
- **Dress.** Fashion accelerates; individual identity through clothing rises; sumptuary laws struggle to keep up. `claim[18]`, `claim[70]`
- **Colonial contact and hybridity.** Indigenous customs suppressed or hybridised; creole cultures and festivals (Carnival, Day of the Dead) form. `claim[90]`, `claim[100]`
- **Games.** Bullfighting, cricket, football codify; patronage of sport as political tool. `claim[54]`
- **Tea and coffee.** Tea ceremony (Japan), coffee houses (Ottoman/Europe) as social institutions encoding aesthetics and status. `claim[120]`

### 3.5 Modern (c. 1800-present)

- **Mass media.** Radio, film, recording turn customs into broadcast content; music and sport become global industries. `claim[91]`
- **National festivals.** Bastille Day, Independence Day, etc. as nation-building rituals. `claim[34]`
- **Sport.** Professional leagues, Olympics (modern, 1896), World Cup; sport as national identity. `claim[54]`
- **Dress.** Fashion cycles accelerate; sumptuary laws fade; identity through subculture (punk, hip-hop) replaces rank-based dress. `claim[92]`
- **Heritage and revival.** Customs become "heritage"; revival movements (folk dance, traditional music, crafts) re-invent traditions. `claim[93]`
- **Food.** Globalisation of cuisine; commensality shifts to restaurants and media; food as identity marker persists (diaspora cuisines). `claim[59]`, `claim[94]`
- **Body art revival.** Tattooing and body painting revived as identity and fashion. `claim[118]`, `claim[119]`

## 4. Regional gamut

| Region | Customs/art character |
|---|---|
| **Africa** | Talking drums (speech surrogates), extensive drum orchestras, age-grade and initiation rites, feasting with redistribution, body adornment (scarification, tattoo), oral epic (griots), masquerades, funerary customs. `claim[10]`, `claim[11]`, `claim[15]`, `claim[117]`, `claim[118]` |
| **Americas (pre-contact)** | Mesoamerican ballgame (1,500+ courts), Maya/Aztec/Inca festivals, monumental architecture (pyramids, temples), body ornament, featherwork, tattooing, oral narrative, Inti Raymi (sun festival). `claim[24]`, `claim[25]`, `claim[71]`, `claim[121]` |
| **Americas (post-contact)** | Hybrid festivals (Day of the Dead, Carnival), creole musics, colonial sumptuary and dress, sports (baseball, football) as identity. `claim[90]`, `claim[92]`, `claim[100]` |
| **Asia (South)** | Dense ritual calendars (India), epic traditions (Mahabharata, Ramayana), court music and dance (Bharatanatyam), caste commensality rules, sumptuary dress, temple architecture, pilgrimage (Kumbh Mela). `claim[42]`, `claim[6]`, `claim[124]`, `claim[103]`, `claim[20]` |
| **Asia (East)** | Dense ritual calendars (China), epic and theatre, court music and dance, sumptuary dress (Ming), tea ceremony (Japan), monumental architecture (temples, stupas, Angkor), body art. `claim[42]`, `claim[6]`, `claim[67]`, `claim[120]`, `claim[20]`, `claim[118]` |
| **Europe** | Church calendar, epic (Homeric, medieval), sumptuary laws, heraldry, cathedrals, tournaments, fashion, national festivals, carnival, tea/coffee houses. `claim[41]`, `claim[17]`, `claim[18]`, `claim[100]`, `claim[120]` |
| **Oceania** | Oral traditions, tattooing and body art (tā moko), feasting with redistribution, dance (haka), rock art repainted for millennia, voyaging songs, masquerades. `claim[26]`, `claim[15]`, `claim[118]`, `claim[122]` |
| **Middle East** | Islamic calendar festivals, wedding and religious feasts, coffee/tea hospitality, calligraphy and mosque architecture, sumptuary dress, pilgrimage (Hajj), processions. `claim[42]`, `claim[69]`, `claim[103]`, `claim[104]` |

## 5. Numbers and priors

### 5.1 Festivals and calendars

| Item | Figure | Source |
|---|---|---|
| Hittite spring festival (AN.TAH.SUM.SAR) | ~35 days, expanded to 38-40 | `claim[47]` |
| Hittite autumn festival (nuntarriyašḫa) | ~40 days | `claim[47]` |
| Egyptian Ipet festival (Amun, Luxor) | 11 days | `claim[45]` |
| Egyptian Khoiak ceremonies | days 18-30 of month 4 | `claim[45]` |
| Roman Ludi Magni / Ludi Plebeii | 9 days each (Sep, Nov) | `claim[46]` |
| Medieval Welsh quarter-day clustering | 33 of 54 church dedications in 43 days | `claim[41]` |
| Ancient Olympics spectators | ~50,000 | `claim[23]` |
| Jagannath Rath Yatra devotees | hundreds of thousands | `claim[42]` |
| Fatimid Mawlid sugar distribution | 20 qintar (~900 kg) of sugar in 300 copper trays | `claim[95]` |

### 5.2 Music and instruments

| Item | Figure | Source |
|---|---|---|
| Earliest firm musical instruments | >35,000 BP (Germany bone flutes) | `claim[8]` |
| Jiahu bone flutes | slightly after 8000 BCE, still playable | `claim[9]` |
| Yoruba dundun orchestra drum types | ~5-7 distinct types | `claim[11]` |
| Talking drum audible range | 5-10 km typical, up to 32 km reported | `claim[10]` |
| Talking drum smallest size (Tama) | ~13 cm body (length), ~7 cm head (diameter) | `claim[10]` |
| Greek tympanon players | almost exclusively women (cults) | `claim[52]` |

### 5.3 Games and sport

| Item | Figure | Source |
|---|---|---|
| Mesoamerican ball courts | 1,500+ on 1,200 sites (Mexico) | `claim[24]` |
| Rubber balls imported to Tenochtitlan | 16,000/year | `claim[25]` |
| Ancient Olympics spectators | ~50,000 | `claim[23]` |
| Ancient Olympics duration | ~1,000 years | `claim[23]` |
| Ballgame viewership vs plaza capacity | markedly curtailed, favours elites | `claim[57]` |

### 5.4 Dress and sumptuary

| Item | Figure | Source |
|---|---|---|
| Sumptuary laws in Italian cities | 300+ (1230-1500) | `claim[17]` |
| England fur restriction | 1337 (knights) | `claim[17]` |
| Ming dress code | Great Ming Code, 1397 | `claim[68]` |
| Ottoman kaftans | 16th-17th c. imperial robes | `claim[69]` |

### 5.5 Art and architecture

| Item | Figure | Source |
|---|---|---|
| Earliest parietal art (Homo sapiens) | 67,800 years (Sulawesi hand stencil) | `claim[26]` |
| Earliest narrative scene | ≥51,200 years (Sulawesi) | `claim[27]` |
| Australian rock art (Ubirr) | repainted for millennia from ~40,000 BCE | `claim[78]` |
| Pergamon amphitheatre/theatre capacity | ~20,000-22,000 | `claim[79]` |
| Earliest known beads | ~100,000 years (Africa) | `claim[86]` |

### 5.6 Food

| Item | Figure | Source |
|---|---|---|
| SCCS societies with food taboos | widespread (not quantified here) | `claim[59]` |
| Social eating → well-being | causal (path analysis) | `claim[62]` |

### 5.7 Ritual, body art, and material culture

Talking-drum figures (size, relayed range, orchestra types) are in §5.2.

| Item | Figure | Source |
|---|---|---|
| Earliest tattooing/body painting | (not dated precisely here; see beads ~100,000 y) | `claim[118]`, `claim[119]`, `claim[86]` |
| Masquerade role | central in African festivals | `claim[117]` |
| Tea ceremony (Japan) | aesthetics/status/bonding | `claim[120]` |
| Inti Raymi (Inca) | sun festival, June solstice | `claim[121]` |

### 5.8 Storytelling, proverb, and craft

| Item | Figure | Source |
|---|---|---|
| Oral epic lines recurring (Homer) | ~1/3 of lines | `claim[6]`, `claim[7]` |
| Epic length | 10,000+ lines performed | `claim[6]`, `claim[7]` |
| Storytelling genres | myth, legend, folktale, proverb, joke, genealogy | `claim[49]`, `claim[105]`, `claim[106]` |
| Crafts as identity | regional styles, apprenticeship transmission | `claim[107]`, `claim[108]` |

## 6. What matters for a simulation

### Mechanisms worth modelling

1. **Customs as a practice set with transmission and sanction.** Each society/culture holds a set of practices (rituals, foods, dress, music, games). Each practice has a transmission rate (to children/newcomers) and a sanction strength. Practices spread by proximity, prestige, conformity, and enforcement; they decay when transmission breaks. `claim[31]`, `claim[37]`, `claim[38]`
2. **Festivals as calendar anchors.** A society has a calendar of festivals with dates (seasonal anchors), durations, prescribed acts, and roles. Festivals coordinate labour, display wealth, renew memory, and build solidarity. Model 4-12 festivals per society with seasonal timing. `claim[39]`, `claim[40]`, `claim[41]`
3. **Oral epic as memory technology.** Where literacy is low, history is stored in performed epic and story. Epic is recomposed each telling; drift is normal. Model epic as a "memory store" with a drift rate per performance and a prestige value. `claim[6]`, `claim[7]`
4. **Music/dance as identity marker.** Each culture has a small set of characteristic instruments, scales, and dances. These are strong identity markers and spread by prestige. Model as a cultural trait with transmission and prestige bias. `claim[10]`, `claim[50]`, `claim[53]`
5. **Games/sport as social institution.** Games build community, display status, resolve disputes, and host markets/gambling. Model as events with participants, spectators, stakes, and political sponsorship. `claim[54]`, `claim[55]`, `claim[56]`
6. **Commensality as bonding and ranking.** Eating together tightens bonds and encodes hierarchy. Model meal-sharing as a cooperation/trust boost and as a rank display (who eats with whom, who serves). `claim[12]`, `claim[13]`, `claim[61]`
7. **Food taboos as identity markers.** Taboos (what not to eat) are stronger identity markers than prescriptions. Model as a set of prohibited items per culture, enforced by sanction. `claim[59]`, `claim[60]`
8. **Dress as status/identity signal.** Clothing and adornment signal rank and group. Sumptuary rules (who may wear what) are enforced by law and sanction. Model as a "dress code" per stratum/culture with enforcement. `claim[63]`, `claim[65]`, `claim[17]`
9. **Monumental architecture as power display.** Large, durable, prominent structures signal power, organise labour, and carry memory. Model as a "monumentality" investment that costs surplus labour and yields legitimacy/status. `claim[20]`, `claim[21]`, `claim[77]`
10. **Art as memory and identity.** Visual art (rock art, painting, sculpture) carries identity and memory across generations; it is repainted/renewed. Model as a cultural trait with renewal cost and identity value. `claim[26]`, `claim[73]`, `claim[74]`
11. **Customs carry memory, identity, status.** A practice can be tagged with the memory it encodes, the identity it marks, and the status it displays. These tags determine who adopts, who enforces, and who resists. `claim[75]`, `claim[83]`, `claim[84]`
12. **Etiquette and hospitality as daily status.** Greetings, table manners, and guest obligations encode rank in everyday acts and create cross-community obligation (guest-friendship). Model as a "conduct code" per stratum/culture with reciprocity obligations. `claim[96]`, `claim[97]`, `claim[109]`, `claim[110]`, `claim[111]`
13. **Funerary customs as memory and status.** Funerals and mourning are high-cost status displays and renew community bonds; ancestor veneration keeps the dead as social actors. Model as events with cost, attendance, and a "memory renewal" effect. `claim[98]`, `claim[99]`, `claim[15]`
14. **Carnival and inversion as safety valve.** Temporary reversal of hierarchy releases tension and renews the normal order. Model as periodic events that reduce grievance and re-affirm hierarchy. `claim[100]`, `claim[101]`
15. **Initiation as membership gate.** Bodily marking and seclusion convert outsiders into members; initiation cohorts become political units. Model as a life-course transition with a "membership" flag and cohort solidarity. `claim[33]`, `claim[35]`, `claim[112]`, `claim[113]`, `claim[118]`
16. **Taboos as boundary markers.** Purity/pollution rules (food, body, place) mark identity and resist change; they are stronger markers than prescriptions. Model as a set of prohibited acts/places per culture with sanction. `claim[59]`, `claim[102]`, `claim[116]`
17. **Pilgrimage and processions.** Movement through space binds individuals to sacred centres and displays power/identity. Model as events with routes, costs, and a solidarity/legitimacy effect. `claim[103]`, `claim[104]`
18. **Storytelling genres carry memory.** Myth, legend, folktale, proverb, and genealogy store and transmit memory and claims; each drifts per retelling. Model as a memory store with genre and drift rate. `claim[49]`, `claim[6]`, `claim[7]`, `claim[105]`, `claim[106]`
19. **Crafts and body art as identity.** Regional styles and bodily marking are readable identity signals transmitted by apprenticeship. Model as cultural traits with transmission and prestige bias. `claim[107]`, `claim[108]`, `claim[117]`, `claim[118]`, `claim[119]`
20. **Customs and the truth/record/telling loop.** A custom encodes a telling of the past; the telling shapes belief and future action. A festival re-enacts an origin story that may be partly false; the re-enactment makes it socially true. Model customs as carriers of tellings with a drift rate. `claim[6]`, `claim[7]`, `claim[39]`, `claim[75]`, `claim[83]`

### What to simplify

- **Model customs as a small set of practice types** (ritual, festival, music, dance, game, food rule, dress code, art style, monument type) per culture, not thousands of individual customs. `claim[31]`
- **Model festivals as calendar entries** with a date (seasonal anchor), duration, and a "prestige/wealth" level, not full ritual scripts. `claim[39]`, `claim[41]`
- **Model oral epic as a memory store** with drift, not word-by-word composition. `claim[6]`, `claim[7]`
- **Model music/dance as cultural traits** with transmission and prestige bias, not scores. `claim[50]`, `claim[53]`
- **Model games as events** with stakes and sponsorship, not full rule sets. `claim[54]`, `claim[56]`
- **Model commensality as a trust/rank effect**, not meal planning. `claim[12]`, `claim[13]`
- **Model dress as a code** per stratum (what may be worn), enforced by sanction. `claim[63]`, `claim[17]`
- **Model monuments as investments** costing surplus labour, yielding legitimacy. `claim[20]`, `claim[77]`
- **Model art as identity/memory traits** with renewal. `claim[26]`, `claim[74]`
- **Model etiquette/hospitality as a conduct code** per stratum/culture with reciprocity obligations. `claim[96]`, `claim[97]`, `claim[109]`
- **Model funerals as events** with cost, attendance, and memory-renewal. `claim[98]`, `claim[99]`
- **Model carnival as periodic inversion** events. `claim[100]`, `claim[101]`
- **Model initiation as a membership gate** with cohort solidarity. `claim[33]`, `claim[35]`, `claim[112]`
- **Model taboos as prohibited sets** with sanction. `claim[59]`, `claim[102]`, `claim[116]`
- **Model pilgrimage/processions as events** with routes and legitimacy effects. `claim[103]`, `claim[104]`
- **Model storytelling genres as memory stores** with drift. `claim[49]`, `claim[6]`, `claim[7]`, `claim[105]`, `claim[106]`
- **Model crafts/body art as cultural traits** with transmission. `claim[107]`, `claim[108]`, `claim[117]`, `claim[118]`, `claim[119]`

### What to ignore

- Exact ritual scripts, musical notation, and choreography. `claim[6]`, `claim[50]`
- Individual artists, athletes, and performers (aggregate to cultural traits). `claim[23]`
- Precise festival dates beyond seasonal anchors (use 4-12 per society). `claim[41]`, `claim[45]`
- Modern copyright, recording industry, and sports governance. `claim[91]`
- Detailed sumptuary item lists (use stratum-based codes). `claim[17]`, `claim[18]`
- Exact funeral rites, mourning durations, and pilgrimage rituals (use seasonal/cost anchors). `claim[98]`, `claim[99]`, `claim[103]`
- Detailed craft techniques, tattoo designs, and mask iconography (use style traits). `claim[107]`, `claim[117]`, `claim[118]`
- Magic and fantasy elements (the project vision treats these as configuration layers; not covered by the sources).

### Customs and conflict

Customs are a frequent source of conflict and cooperation: `claim[13]`, `claim[56]`, `claim[59]`, `claim[102]`

- **Boundary marking.** Food taboos, dress codes, and purity rules define who is "us"; violation by outsiders is an insult. Model shared-practice overlap as a cooperation bonus and mismatch as friction. `claim[59]`, `claim[102]`, `claim[63]`
- **Status challenges.** Sumptuary violations and etiquette breaches are challenges to rank; they can escalate to violence where state enforcement is weak. `claim[17]`, `claim[109]`
- **Game disputes.** Games and sport resolve disputes but also generate them (gambling, partisan identity). `claim[56]`, `claim[54]`
- **Festival flashpoints.** Gatherings concentrate people, alcohol/food, and rival groups; festivals are common sites of riot and revolt. `claim[39]`, `claim[40]`
- **Carnival and revolt.** Inversion festivals can slide into real rebellion when grievances are high. `claim[100]`, `claim[101]`

### Concrete numbers / priors

- Festivals per society: 4-12, mostly seasonal. `claim[39]`, `claim[41]`
- Festival durations: 1 day to ~40 days (Hittite). `claim[47]`
- Olympic spectators: ~50,000. `claim[23]`
- Ballgame courts: 1,500+ (Mexico). `claim[24]`
- Rubber balls imported to Tenochtitlan: 16,000/year. `claim[25]`
- Talking drum range: 5-10 km (up to 32 km reported). `claim[10]`
- Yoruba drum orchestra types: ~5-7. `claim[11]`
- Earliest instruments: >35,000 BP. `claim[8]`
- Jiahu flutes: ~8000 BCE. `claim[9]`
- Sumptuary laws (Italian cities): 300+ (1230-1500). `claim[17]`
- Earliest parietal art: 67,800 years. `claim[26]`
- Earliest narrative scene: ≥51,200 years. `claim[27]`
- Australian rock art renewal: millennia. `claim[78]`
- Pergamon amphitheatre/theatre capacity: ~20,000-22,000. `claim[79]`
- Ziggurat height symbolism: sacred mountain. `claim[81]`
- Beads: ~100,000 years. `claim[86]`
- Quarter-day clustering (Wales): 33/54 dedications in 43 days. `claim[41]`
- Commensality → well-being: causal (path analysis). `claim[62]`
- Hospitality: near-universal obligation; guest-friendship extends to descendants. `claim[96]`, `claim[97]`
- Funerals: disposal method varies by ecology/religion/status. `claim[98]`
- Mourning dress/duration: prescribed by culture. `claim[99]`
- Carnival: periodic inversion; pre-Lenten in Europe/Latin America. `claim[100]`
- Initiation cohorts: political units in age-grade systems. `claim[33]`
- Taboos: purity/pollution rules vary widely. `claim[102]`, `claim[116]`
- Pilgrimage routes: sacred landscapes with shrines/inns. `claim[103]`
- Storytelling genres: myth, legend, folktale, proverb, joke, genealogy. `claim[49]`, `claim[105]`, `claim[106]`
- Crafts: regional styles, apprenticeship transmission. `claim[107]`, `claim[108]`
- Body art: tattooing/body painting as identity systems. `claim[118]`, `claim[119]`
- Masquerades: central to African festivals. `claim[117]`
- Tea ceremony: aesthetics/status/bonding (Japan). `claim[120]`
- Inti Raymi: Inca sun festival (June solstice). `claim[121]`
- Scales/modes: characteristic interval patterns (raga, maqam, modes). `claim[114]`, `claim[115]`
- Māori haka / flamenco / Bharatanatyam: identity dance forms. `claim[122]`, `claim[123]`, `claim[124]`

## 7. Evidence caveat

Many figures come from court chronicles, temple inscriptions, and archaeological estimates (festival durations, audience sizes, instrument counts). Audience sizes (Olympics ~50,000) are estimates from stadium capacity and literary accounts. Festival durations (Hittite ~35-40 days) come from ritual texts and may reflect ideal rather than actual practice. Art dates (rock art 67,800 years) are minimum ages from dating of overlying deposits, not of the art itself. Sumptuary law counts depend on what is counted as a "law". Talking-drum ranges are 19th-century reports. Treat all figures as priors and orders of magnitude, not measurements. `claim[3]`, `claim[10]`, `claim[23]`, `claim[26]`, `claim[17]`

## 8. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:

- `customs-formation-and-spread.md` — how customs form, transmit, spread, and decay.
- `festivals-and-calendar.md` — seasonal anchors, festival types, durations, scales.
- `oral-epic-and-storytelling.md` — formulas, themes, composition in performance, rhapsodes.
- `music-and-dance.md` — instruments, talking drums, dance, identity.
- `games-and-sport.md` — social functions, scale, viewership, gambling.
- `food-customs-and-commensality.md` — feasting, taboos, commensality, identity.
- `dress-and-adornment.md` — status signalling, sumptuary laws, enforcement.
- `art-and-architecture.md` — monumentality, memory, identity, power.
- `customs-as-memory-identity-status.md` — how practices carry memory, identity, status across eras.
- `etiquette-and-hospitality.md` — greetings, table manners, guest-friendship, reciprocity.
- `funerary-customs-and-mourning.md` — disposal, mourning, ancestor veneration.
- `carnival-and-inversion.md` — ritual reversal, clowns, world-turned-upside-down.
- `initiation-and-rites-of-passage.md` — bodily marking, seclusion, age grades.
- `taboos-and-purity.md` — food, body, place, purity/pollution.
- `pilgrimage-and-processions.md` — sacred routes, processions, display.
- `storytelling-genres.md` — myth, legend, folktale, proverb, genealogy, drift.
- `crafts-and-body-art.md` — regional styles, tattoo, masquerade, material identity.
- `regional-customs-histories.md` — Africa, Americas, Asia, Europe, Oceania.