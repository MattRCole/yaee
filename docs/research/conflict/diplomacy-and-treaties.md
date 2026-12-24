# Diplomacy and treaties

> Research note, not a specification. How polities deal with each other without
> (and around) war - envoys, negotiation, ratification, hostages, marriage
> alliances, tribute and suzerainty, treaties and trade agreements, war
> termination, and why agreements fail - with numbers and sources, so a world
> simulation can pick mechanisms that produce believable diplomacy. Figures
> tagged "estimate" or "contested" are not direct measurements. Sources are keyed
> in `diplomacy-and-treaties-sources.md`; a bracketed number such as `[12]`
> refers to that entry.

Companion notes: [`mobilization-and-armies.md`](mobilization-and-armies.md);
[`campaigns-and-sieges.md`](campaigns-and-sieges.md);
[`conquest-and-occupation.md`](conquest-and-occupation.md).

Units: people; km; days and years; tribute as goods, labour, or money; treaty
duration in years. Tags `[1]`-`[57]` refer to the annotated source list.

## 0. Summary

1. **Diplomacy is information work with latency.** An envoy is a person, not a
   message: envoys travel at ~27-40 km/day in the ancient and medieval world
   (Mongol relay couriers could reach 320-400 km/day), carry credentials, and
   must be received before they can negotiate. Until telegraph-era speeds, a
   round of diplomacy took weeks to months, and a crisis could outrun its
   diplomats `[3][6][9][10][56][57]`.
2. **Envoys are sacred and inviolable in most cultures.** "Do not kill the
   messenger" is near-universal; harming an envoy is one of the few acts that
   reliably starts a war. Immunity is functional (channels must stay open), not
   moral `[2][7][37][38]`.
3. **Negotiation is personal and oral first.** Written treaties ratify what
   envoys already agreed; the text is a record, not the decision. Plenipotentiary
   envoys could bind their masters; ordinary envoys could not, and had to send
   home for ratification, adding weeks to months `[4][5][8][10]`.
4. **Hostages are given, not taken, in most systems.** A hostage is a surety
   presented by the weaker or promising party, usually an aristocratic child or
   relative, to guarantee an agreement. Execution of hostages was rare even when
   agreements were broken; their value was symbolic and social as much as
   coercive `[7][24][52][53]`.
5. **Marriage alliances seal agreements but rarely prevent war.** Dynastic
   marriages accompany treaties; they create kinship obligations and succession
   claims, and they often outlast the political settlement they sealed. They were
   a tool of balance, not of peace `[26][28][55]`.
6. **Tribute and suzerainty are the default language of unequal peace.** A
   defeated or peripheral polity pays goods, labour, or money and receives
   protection, trade access, and recognition. The Chinese tributary system,
   Hittite vassal treaties, and Assyrian submissions all share this shape
   `[21][22][23][24][30][31][32]`.
7. **Treaties have short half-lives.** Many medieval truces lasted months to a
   few years; peace treaties between near-equals often broke on a ruler's death.
   The Baqt (~700 years) and the Anglo-Portuguese alliance (1386-) are famous
   precisely because they are exceptions `[16][17][18][19][20]`.
8. **Alliances are honoured about 75% of the time when their terms are specific.**
   Older estimates of ~25% reliability used treaties whose obligations were
   conditional or geographic; conditional language explains most of the gap
   `[14][15]`.
9. **War termination is a sequence, not a signature.** Armistice, negotiation,
   signature, ratification, disarmament, prisoner exchange, and withdrawal each
   take time; the Peace of Westphalia took five years of talks while fighting
   continued, then four more months to ratify `[51]`.
10. **Agreements fail for predictable reasons.** Death or succession of a
    ruler, ambiguous terms, power shifts, non-ratification, and deliberate
    violation for advantage. Most failures are slow (erosion) rather than sudden
    `[16][18][19][51]`.

## The problem

A simulation that records "Polity A and Polity B are at peace" has skipped the
questions this note exists to answer: who speaks for each side, how long it takes
a message to arrive, what was actually promised, what guarantees it, and why it
will or will not hold. Diplomacy is the mechanism by which polities coordinate
without fighting; treaties are its records. The useful quantities for a
simulation are:

- **Envoy capability**: who can send an envoy, how fast they travel, whether
  they are plenipotentiary, and how long a mission lasts.
- **Negotiation latency**: time from dispute to first contact, to agreement, to
  ratification.
- **Guarantee type**: oath, hostage, marriage, tribute, third-party guarantor,
  or none.
- **Treaty type and scope**: peace, truce, alliance, trade, boundary, vassalage.
- **Treaty duration**: fixed term, lifetime of a ruler, "eternal", or
  conditional.
- **Compliance probability**: how likely each side is to honour the terms, and
  what triggers violation.
- **War termination stage**: armistice, signed, ratified, implemented.

## Mechanisms

### Master table

| Mechanism | Core claim | Where it bites | Source |
|-----------|------------|----------------|--------|
| Envoy travel | Diplomacy moves at the speed of a person or ship; weeks to months per round | All eras before telegraph | [3][6][9][10][56] |
| Diplomatic immunity | Envoys are inviolable; harming them is casus belli | All cultures | [2][7][37][38] |
| Credentials and plenipotentiary power | Envoys carry proof of authority; only some can bind their masters | All eras | [4][5][8][56] |
| Ratification | Signed agreements need confirmation by the principal; adds delay | State-level diplomacy | [8][10][51] |
| Hostages | Sureties given to guarantee agreements; usually aristocratic kin | Ancient to early modern | [7][24][52][53] |
| Marriage alliance | Dynastic marriage seals a treaty and creates kinship claims | Medieval to early modern | [26][28][55] |
| Tribute and suzerainty | Unequal peace: recurring payment for protection and recognition | Hegemonic empires | [21][22][23][24][30][31][32] |
| Treaty clauses | Preamble, history, stipulations, guarantees, deposit, reading | Formal treaties | [21][22][52] |
| Truce/armistice | Temporary cessation of hostilities; usually has an expiry date | Wartime diplomacy | [18][19][20] |
| Alliance reliability | Specific obligations are honoured ~75% of the time; vague ones ~25% | Early modern onward | [14][15] |
| War termination | Multi-stage process; fighting often continues during talks | All eras | [51] |
| Agreement failure | Succession, ambiguity, power shift, non-ratification, advantage | All eras | [16][18][19] |
| Communication infrastructure | Courier networks, posts, and telegraphs set the latency floor | All eras | [1][6][9][56][57] |

### Envoys and diplomatic communication

An envoy is a representative authorised to speak and, sometimes, to commit
their polity. The distinction between a **messenger** (carries a letter, no
authority) and an **envoy/plenipotentiary** (can negotiate and sign) is the
single most important variable in pre-modern diplomacy `[4][5][8]`.

- **Travel speed.** Diplomats travel at transport speed, not courier speed,
  because they travel with retinues, gifts, and guards. Byzantine envoys to
  Venice (1354-1453) took 36 days to about 2 months by sea; the longest
  recorded in that sample took 143 days because the receiving side delayed its
  reply `[9]`. Venetian ambassadors to Constantinople in 1582 took roughly two
  months for ~2,379 km (sea plus land) `[9]`. Greek envoys to Persia via the
  Royal Road took three months from Ephesus to Susa; Diotimus reached Susa in
  forty days by a faster route `[6]`. A round of diplomacy between capitals
  1,000 km apart therefore took 2-6 months in the ancient and medieval world.
- **Mission duration.** Venetian special missions (treaty negotiation, marriage
  attendance) lasted weeks to a month; the longest special missions rarely
  exceeded eighteen months; resident missions generally did not exceed two years
  `[10]`. Pope Pius II (1458-1464) sent 24 legates in six years (about 4/year);
  Emperor Frederick III (1440-1493) entrusted 120 legates over 53 years (about
  2/year) `[12]`.
- **Retinue and cost.** Byzantine envoys to the West in the Palaiologan period
  travelled with secretaries, servants, and escorts of up to hundreds of men;
  Venetian missions to Constantinople took two galleys and ~200 horses for the
  overland leg `[9][10]`. Diplomacy was expensive and therefore rare and
  deliberate.
- **Credentials.** Envoys carried letters, seals, or tokens (the Mongol
  *paiza* `[56]`, the Roman *diploma*, message sticks and green twigs in
  pre-state societies) proving their authority. A ruler who sent an
  uncredentialed person risked having their message ignored `[4][5][8][36][37]`.
- **Immunity.** Heralds and envoys were inviolable in Greece, Rome, China,
  India, the Islamic world, and most indigenous systems; the receiving state
  owed them protection. Violating an envoy's person was a recognised cause of
  war `[2][7][37][38]`. As empires grew hegemonic and universalist, protections
  sometimes shrank (envoys to "barbarians" were treated more harshly)
  `[7][38]`.
- **Safe conduct.** Travelling envoys needed safe passage through intermediate
  territory; satraps, local lords, or neutral cities provided guards and
  escorts. The Byzantine envoys to Persia were helped by Anatolian satraps
  `[6]`.

### Communication infrastructure

Diplomacy sits on top of whatever carries messages. The latency floor is set
by the fastest available channel, not by the envoy's preference.

- **Persian Royal Road.** Greek envoys to Persia used it at ~27 km/day for
  ~3 months Ephesus-Susa; faster routes existed (Diotimus, 40 days) `[6]`.
- **Roman *cursus publicus*.** State post with relay stations; used for
  official correspondence and envoys. (Speeds not quantified in the sources
  used here; treat as comparable to the Royal Road.)
- **Byzantine/Venetian channels.** Sea and overland legs of 36 days to 2
  months for ~2,400 km, with worst cases of 4-5 months `[9]`.
- **Mongol *yam*.** Relay stations 25-40 miles apart with fresh horses; couriers
  bearing a *paiza* covered 200-250 miles (320-400 km) per day, though envoys
  with retinues travelled far slower `[56]`.
- **Mughal *dak*.** Sher Shah Suri's postal system (1540-45) carried merchants'
  letters as well as state mail `[1]`.
- **Telegraph.** From 1844 (Morse line Washington-Baltimore) and the 1850s
  onward, telegraphy collapsed diplomatic latency to hours, centralised
  foreign ministries, reduced envoy autonomy, and accelerated crises by informing
  newspapers and publics as fast as governments `[57]`.

### Negotiation and ratification

- **Episodic, not continuous.** Greek diplomacy was "episodic rather than
  continuous": envoys arrived, negotiated, left. Permanent resident embassies
  followed the Venetian resident missions of the 15th century (1454-94) and
  spread in the 16th-17th centuries `[10]`.
- **Oral first.** In the ancient Near East, presentation of a message was
  followed by genuine discussion and negotiation lasting several days; envoys
  with plenipotentiary authority could receive personal agreement on the spot
  `[4]`. The written treaty came after.
- **Ratification.** A signature by an envoy was not binding unless the envoy was
  plenipotentiary. Even plenipotentiary agreements between emperors and kings
  often required subsequent personal ratification between the rulers or their
  highly ranked representatives `[8]`. The Peace of Westphalia was signed
  24 October 1648 but ratifications were exchanged only 18 February 1649, four
  months later `[51]`.
- **Oaths and divine sanction.** Treaties were sworn before gods; violating an
  oath invoked divine punishment. The Hittite vassal treaty required the vassal
  to swear before the gods; the Qur'anic command to fulfil obligations
  (5:1) and the Treaty of Hudaybiyya (628) became precedents in Islamic law
  `[21][22][38][54]`.
- **Ceremony.** Reception, gifts, feasts, and symbolic acts (the kiss of peace,
  holding a stirrup) were not decoration; they were the mechanism by which
  parties publicly committed. The *osculum pacis* and gift exchange appear in
  European, African, Oceanian, and Near Eastern sources `[18][46][47][52]`.
- **Gifts and reciprocity.** Gifts lubricated negotiation and created
  obligation; in the Chinese tributary system imperial gifts often exceeded
  tribute received, converting a submission into a profitable exchange `[30][32]`.
  In the Amarna system, gift exchange between "brother" kings was a core
  diplomatic language `[4]`.

### Hostages and sureties

- **Given, not taken.** In most systems the weaker party *gave* hostages as a
  surety; mutual exchange occurred only between approximate equals. Rome, which
  rarely recognised parity, almost never exchanged hostages bilaterally
  `[7][24][52][53]`.
- **Who.** Usually sons of rulers or aristocrats, raised at the receiving
  court. Assyrian subject rulers handed over immediate family members as part of
  treaty submission `[24]`. Medieval European hostages were "usually the sons of
  aristocrats or rulers" `[53]`.
- **What they guaranteed.** In the Greco-Roman world, hostages guaranteed the
  entire agreement, not just financial clauses (disputed among scholars, but the
  broader reading is supported) `[7]`. In the Carolingian period, close to
  seventy hostage episodes are recorded in Francia and Italy, 714-840
  `[53]`.
- **Execution was rare.** Violation of agreements was common; execution of
  hostages was a rarity. Hostages functioned as social and symbolic
  personifications of an agreement, not merely as leverage `[52][53]`.
- **Treatment.** Early Islamic safe-conduct (*aman*) under Qur'an 9:6 protected
  envoys and those granted protection; violating a person under *aman* was a
  serious offence `[38][54]`. Assyrian hostages were raised at court and could
  become collaborators `[24]`.

### Marriage alliances

- **Sealing, not preventing.** Dynastic marriages were "often tied to peace
  treaties" and became "an integral part of the *Jus Publicum Europaeum*"
  `[28]`. They sealed an understanding; they did not by themselves prevent war.
- **Purposes.** Dynasties used marriage alliances to ensure successions, obtain
  property, expand political influence, heighten prestige, balance against a
  common threat or bandwagon with a rising power, and make peace with a former
  enemy `[55]`. Chinese *heqin* served three purposes: restraining border
  attacks, indirect rule, and rewarding military support `[26]`.
- **Chinese *heqin*.** Han dynasty used marriage diplomacy 13 times with the
  Xiongnu or Wusun (6 princesses, 7 palace women). A Chinese princess obliged
  the foreign ruler to refrain from border attacks and was treated as a
  representative-relative of the emperor, allowing indirect rule `[26][27]`.
  Of all *heqin* marriages, 107 were understood as securing peace `[26]`.
- **Assyrian.** Diplomatic marriages with foreign dynasties plus noble hostages
  protected treaties and guaranteed peace; an Assyrian princess married Ambaris
  of Tabal `[24]`.
- **Hittite.** Vassal treaties were often cemented by marriage to a Hittite
  princess, who held supreme position over other wives; succession passed in her
  line `[22]`.
- **Byzantine.** Marriage alliances multiplied from the mid-Byzantine period;
  emperors married princesses to Mongols to counter Turks; Alexios I sent
  144,000 *nomismata* when his nephew married into the Holy Roman imperial
  family (1082) `[29]`.
- **European.** The "family of princes" was never truly pan-European; marriage
  circles were defined by geography and, after the Reformation, confession.
  Marriages brought claims to other dynastic possessions and could redraw the
  map (Peace of Cambrai 1529, Treaty of the Pyrenees 1659) `[28]`.
- **Outcome.** Marriage alliances often outlasted the political settlement:
  Richard II's marriage to Isabelle of France (1396) did not save the 28-year
  truce, which collapsed on his deposition in 1399 `[19]`.

### Tribute and suzerainty

Tribute is the recurring payment that turns a military victory or a threat into
an ongoing relationship. Suzerainty is the status of the overlord who receives
it. See also `conquest-and-occupation.md` for extraction rates.

- **Hittite vassal treaties (Late Bronze Age).** 21 vassal treaties survive:
  6 by Suppiluliuma I, 6 by Mursili II, 3 by Hattusili III, 2 each by
  Muwatalli II and Tuthaliya IV, 1 each by Tuthaliya II and Suppiluliuma II.
  Obligations: military assistance, no independent foreign policy, return of
  fugitives, annual tribute (e.g. 300 shekels of gold), and oath before the
  gods. The overlord guaranteed the vassal's throne and succession `[21][22][23]`.
- **Assyrian.** Subject rulers swore loyalty oaths and handed over hostages;
  tribute and military service secured the treaty `[24]`.
- **Chinese tributary system.** Korea, Vietnam, Ryukyu, and sometimes Japan sent
  emissaries who performed the kowtow, presented gifts (often native products),
  and received imperial gifts of greater value, plus trade rights and protection.
  China also sent tribute to stronger neighbours when weak (Han to Xiongnu;
  Song to Liao/Jin) `[30][31][32][33]`.
- **Northern Wei (386-534).** Tribute offerings were a political tool used
  successfully by both parties; tribute relations were highly effective means
  to negotiate peace, and were accompanied by hostages and marriage alliances
  `[25]`.
- **African.** Pre-colonial West African treaties (Oyo-Dahomey 1730, 1748)
  laid down annual tribute to Oyo by Dahomey; Senegambian treaties (1679-1815)
  regularised tax systems as the basis of trade and sovereignty `[46][49]`.
- **Oceanian.** Kamehameha I's 1810 agreement with Kaumualii of Kaua'i placed
  Kaua'i under Hawaiian suzerainty while conserving the local ruler's position
  `[45]`.

### Treaties: types, clauses, and duration

- **Types.** Peace (ending war), truce (temporary cessation), alliance (mutual
  aid), trade/commercial, boundary, and vassalage/suzerainty. The Formal
  Military Alliances dataset classifies formal alliances as defense pacts,
  neutrality or non-aggression treaties, and ententes `[13][15]`.
- **Clauses (Hittite model, widely imitated).** Preamble (identifying the
  overlord), historical prologue (past benevolence), stipulations (military
  aid, foreign policy, fugitives, tribute), provisions for deposit and reading
  (temple deposit, periodic public reading), witnesses (gods), and blessings/
  curses `[21][22]`.
- **Duration.** Many medieval truces were designed to last a fixed term (5, 10,
  28 years) and were renewed repeatedly; the 1243-1258 Anglo-French period saw
  twelve truces renewed without intervening war `[16][19][20]`. The 1396 truce of
  Paris was designed for 28 years `[19]`.
- **Eternity clauses.** Some treaties (Alfred-Guthrum) stated they lasted for
  the lifetimes of the parties and their descendants, i.e. forever. Many
  Byzantine-Venetian treaties had to be renewed on a ruler's death `[16]`.
- **Longevity exceptions.** The Baqt (641, Egypt-Nubia) lasted about 700 years,
  the longest-lasting peace treaty known `[17]`. The Treaty of Windsor (1386)
  between England and Portugal is still cited as the oldest alliance in force
  `[13]`.
- **Short half-lives.** In late 12th-early 13th century Europe, few agreements
  lasted more than five years; only three of many were still in effect after
  ten years `[18]`. Byzantine-English treaties 900-1200 often broke within a
  year or two; Mantes (1193) was broken almost immediately `[16]`.

### War termination

Ending a war is a process with stages, not an event `[51]`:

1. **Armistice/truce** - fighting stops, usually for a fixed term.
2. **Negotiation** - envoys meet, often while fighting continues.
3. **Signature** - terms agreed in writing.
4. **Ratification** - principals confirm; can take months.
5. **Implementation** - disarmament, withdrawal, prisoner exchange, reparations.

- **Westphalia (1618-1648).** Thirty years of war; five years of talks
  (1644-1648) in two neutral cities (Münster and Osnabrück) with ~150 envoys,
  mediated by the papal nuncio and Venice, while fighting continued; signature
  24 October 1648; ratifications exchanged 18 February 1649; an execution
  congress at Nuremberg in 1649-1650 settled withdrawal and pay `[51]`.
- **Reparations and hostages.** Medieval peace treaties routinely included
  ransoms, hostages, and territorial transfers; the 1101 Treaty of Dover is
  believed to be the first international treaty governing hostage arrangements
  `[52][53]`.
- **Punishment of violators.** Treaties specified sanctions: curse of
  perjurers, loss of hostages, compensation (e.g. 1,000 marks of silver), or
  renewed war `[52]`.

### Trade agreements and commercial diplomacy

- **Trade as diplomacy.** In pre-colonial West Africa, treaties regularised
  trade and tax systems; diplomacy aimed at "strong, peaceful commercial
  relations" `[46][49]`. In Senegambia (1679-1815), Euro-African treaties
  fixed commercial taxes and protected merchants and shipwrecked vessels
  `[49]`.
- **Tributary trade.** The Chinese system granted tributary states the right
  to trade; the value of imperial gifts often exceeded tribute received. Ming
  tally trade (1401-1549) distinguished official from private trade `[30][32]`.
- **Commercial envoys.** Sher Shah Suri's dak (1540-45) carried merchants'
  letters as well as state mail, an early case of commercial use of a state
  channel `[1]`. The Hanseatic League and Italian city-states ran commercial
  diplomacy through consuls and resident agents.

### Non-state and corporate actors

Diplomacy was not only between sovereigns. Merchant guilds, religious orders,
chartered companies, and city leagues negotiated, guaranteed, and sometimes
enforced agreements on their own behalf.

- **Italian city-states** ran resident ambassadors and commercial agents from the
  15th century, blurring state and mercantile diplomacy `[10]`.
- **Hanseatic League** towns negotiated privileges, safe-conducts, and trade
  treaties collectively.
- **Religious orders and papal legates** acted as envoys and mediators; Pius II
  sent ~4 legates per year `[12]`.
- **Chartered companies** (e.g. English and Dutch East India companies) later
  conducted treaty diplomacy in Asia and Africa with state backing.

### Why agreements fail

- **Death and succession.** Treaties were often personal contracts between
  rulers, not states. A new ruler had to renew or was free to break; the
  Byzantine-Venetian series shows treaties ceasing on a ruler's death
  `[16]`. The 1396 truce collapsed on Richard II's deposition `[19]`.
- **Ambiguity.** Vague terms allowed each side to interpret obligations
  differently; alliances with conditional language ("if attacked in Europe")
  were honoured far less often `[14][15]`.
- **Power shifts.** When the balance changed, the stronger side renegotiated or
  broke the agreement. The Hittite treaty freed the vassal if the Hittite
  throne was usurped `[22]`.
- **Non-ratification.** Signed but unratified agreements (Westphalia's four
  months) left room for reversal `[51]`.
- **Advantage.** A side that saw a better opportunity broke the treaty; the
  cost was loss of reputation and, sometimes, hostages. Medieval treaties were
  broken "with some frequency" `[18]`.
- **Erosion vs. rupture.** Most failures were slow: non-payment of tribute,
  border incidents, ignored envoys. Sudden rupture usually followed a
  succession crisis or a battlefield defeat `[16][18][19]`.

## Slice through the ages

### Prehistory (before writing)

No states, but diplomacy exists: intertribal marriage, trade agreements,
hunting regulations, peace ceremonies, and envoys with safe-conduct tokens
(message sticks, green branches) `[36][37][38][39]`.

- **Envoys sacred.** "Do not kill the messenger" predates writing; envoys
  carried emblems (message sticks in Australia, green twigs in many
  traditions) and were received with ceremony `[37][38]`.
- **Peace ceremonies.** Feasts, sacrifices, and drinking bouts sealed peace
  more durably than war rites; magic was used to prevent fresh hostilities
  `[37]`.
- **Marriage and kinship.** Native North American societies used marriage to
  build alliances and exchange networks; the Iroquois Great League of Peace
  (thousands of people) was a diplomatic confederacy `[39][40]`.
- **Esnesv (Southeastern North America).** Trader-diplomats travelled great
  distances, enjoyed impunity in enemy territory, and mediated peacemaking
  `[39]`.
- **Fiji.** A "proverbially long" way of diplomacy: mediators (*matanivanua*),
  envoys between *vanua*, and *sala* relationships that could formalise
  tribute or request war aid; peace was frequent and prolonged `[41]`.
- **Malaita (Solomon Islands).** Intertribal diplomacy (*paunimaeha*) resolved
  conflicts with or without payment; bride-price exchanges formalised
  kinship networks `[42]`.
- **Eastern North America.** Alliances based on diplomacy were an "ecological
  safety net"; marriage and exchange of exotic goods underwrote them
  `[39]`.

### Ancient (c. 3000 BCE - 500 CE)

The first diplomatic systems: Amarna letters, Greek city-states, Rome, Han
China, Assyria, Hittites.

- **Ancient Near East.** Brotherhood among kings, gift exchange, royal women,
  oaths, and treaties; envoys ranged from simple messengers to
  plenipotentiaries with large escorts. Missions could last five months and
  produce series of documents `[4]`.
- **Amarna system (14th c. BCE).** The first near-complete diplomatic archive:
  messengers, gifts, royal marriages, and treaties between Egypt, Hatti,
  Mitanni, Babylon, and Assyria `[4]`.
- **Hittite-Egyptian peace (1258 BCE).** The famous treaty between Hattusili
  III and Ramesses II ended hostilities; the bond was strengthened by a
  marriage alliance `[22]`.
- **Greek city-states.** Diplomacy was episodic; envoys were chosen for
  oratory; heralds were inviolable. Truces, neutrality, commercial conventions,
  conferences, treaties, and alliances were common `[5]`.
- **Rome.** Envoys with written instructions; *legatio* of 10-12 ambassadors
  for major matters; *nuntius* for lesser ones. Hostages guaranteed treaties;
  Rome rarely exchanged hostages bilaterally because it did not recognise
  parity `[5][7]`.
- **Han China.** *Heqin* marriage alliances with Xiongnu/Wusun (13 total)
  accompanied treaties; the tributary system developed later `[26][27]`.
- **Assyria.** Diplomatic marriages plus noble hostages protected treaties;
  hostages were raised at court `[24]`.

### Medieval (c. 500-1450 CE)

Byzantine, Islamic, Mongol, Hittite-successor, European, African, and
Oceanian systems.

- **Byzantine.** Envoys ubiquitous and constant; alliances and treaties
  negotiated by generals often required subsequent personal ratification by
  the emperor. Marriage alliances multiplied; treaties with Venice were renewed
  on a ruler's death `[8][16][29]`.
- **Islamic.** The Treaty of Hudaybiyya (628) became a key precedent for
  diplomatic immunity and treaty law; safe-conduct (*aman*) was regulated by
  Qur'an 9:6. The *barid* post carried official correspondence only
  `[38][54]`.
- **Mongol.** Envoys carried *paiza* and used the *yam* relay; couriers
  bearing a *paiza* covered 200-250 miles (320-400 km) a day, though envoys
  with retinues travelled far slower; the khan exchanged ambassadors across
  Eurasia; marriages sealed alliances with Byzantium, Korea, and others
  `[56]`.
- **European.** Peace treaties were sworn with oaths, hostages, and the kiss
  of peace; few lasted more than five years `[18][52]`. The 1396 truce of
  Paris was designed for 28 years `[19]`.
- **West Africa.** Kano-Katsina treaty (~1650) ended long wars; Oyo-Dahomey
  treaties (1730, 1748) set annual tribute; Fante-Ashanti alliances (18th c.)
  `[46]`.
- **Fiji/Hawaii.** Indigenous diplomacy with envoys, tribute, and marriage;
  Kamehameha's 1810 suzerainty agreement `[41][45]`.

### Early modern (c. 1450-1800)

Permanent embassies, dynastic marriage circles, the tributary system at its
height, and the first large peace congresses.

- **Permanent embassies.** Followed the Venetian resident missions of the 15th
  century `[10]` and spread across Europe; immunity doctrines
  (extraterritoriality) were formalised by Grotius (1583-1645) `[2]`.
- **Dynastic marriages.** European marriage circles defined by geography and
  confession; marriages tied to peace treaties (Cambrai 1529, Pyrenees 1659)
  `[28]`.
- **Chinese tributary system.** Ming/Qing managed relations with Korea, Vietnam,
  Ryukyu, and Inner Asian peoples through tribute missions, investiture, and
  tally trade `[30][31][32][33]`.
- **Westphalia (1648).** Five years of negotiation, 150+ envoys, two cities,
  ratification four months later `[51]`.
- **Senegambia.** Euro-African treaties (1679-1815) regulated trade and tax
  `[49]`.

### Modern (c. 1800-present)

Telegraph, telephone, and radio collapse negotiation latency; diplomacy
becomes continuous and multilateral.

- **Speed.** Telegraph (1844+) made negotiation near-instant; telegraph and
  radio enabled real-time summitry and mass public opinion `[57]`.
- **Alliance reliability.** Conditional alliances honoured ~25% of the time;
  specific obligations ~74.5% `[14][15]`.
- **Multilateral congresses.** Vienna (1815), Berlin (1884-85) institutionalised
  great-power diplomacy.
- **Hostage diplomacy.** Modern states still use consular and citizen hostages
  as leverage; the practice has ancient roots (medieval hostage practice:
  `[53]`).

## Cross-cultural snapshots

### Africa

- **Pre-colonial West Africa.** Treaties negotiated by customary law;
  embassies enjoyed prestige and immunity comparable to European diplomacy;
  treaties concluded solemnly with sanctions for observance `[46][47]`.
- **Oyo-Dahomey.** Peace treaties (1730, 1748) set annual tribute; the 1748
  treaty was mediated by the Portuguese director at Whydah `[46]`.
- **Fante-Ashanti.** 18th-century alliances against Ashanti; anti-Ibadan
  alliance (mid-19th c.) `[46]`.
- **Kano-Katsina.** Treaty (~1650) ended long wars between Hausa states
  `[46]`.
- **Sokoto-Kebbi.** Treaty of Togu (1866/67) brought eight years of peace
  `[46]`.
- **Senegambia.** 1679-1815: Euro-African treaties on trade, tax, and peace;
  local chiefs' sovereignty expressed through taxation `[49]`.
- **African diplomacy generally.** By the 16th century, centralised West and
  East African states had sophisticated practices based on customary law, with
  permanent or continuous diplomacy in some cases `[48]`.

### Americas

- **Native North America.** ~600 nations engaged in diplomacy since "time
  immemorial"; records kept in oral history, petroglyphs, wampum belts, and
  ceremony. Confederacies (Iroquois Great League) and trade networks spanned
  the continent `[39][40]`.
- **Eastern Woodlands.** Alliances based on diplomacy as "ecological safety
  net"; marriage, exchange of exotic goods, and adoption rituals underwrote
  them `[39][50]`.
- **Esnesv (Southeast).** Trader-diplomats with impunity in enemy territory
  mediated peace and exchange `[39]`.
- **Mesoamerica.** Maya city-states and Aztec hegemony used tribute, marriage,
  and alliance; Aztec never conquered Tlaxcala, which allied with Spain
  `[conquest note]`.
- **Inca.** Mitma resettlement and curaca co-optation; diplomacy with
  neighbours was backed by the threat of conquest `[conquest note]`.

### Asia

- **Ancient Near East.** Amarna system: brotherhood, gifts, royal women,
  oaths, treaties `[4]`.
- **Hittite.** 21 vassal treaties; obligations and guarantees codified;
  marriage alliances cemented them `[21][22]`.
- **Assyrian.** Marriages plus hostages `[24]`.
- **Han/Xiongnu.** *Heqin* (13 instances) `[26][27]`.
- **Northern Wei.** Tribute as negotiation tool `[25]`.
- **Chinese tributary system.** Korea, Vietnam, Ryukyu, Japan, Inner Asian
  peoples `[30][31][32][33][34][35]`.
- **Vietnam.** Ran its own tributary system in Southeast Asia in the 19th
  century `[33]`.

### Europe

- **Greek/Roman.** Episodic diplomacy; heralds inviolable; hostages;
  treaties sworn before gods `[5][7]`.
- **Byzantine.** Continuous envoys; marriage alliances; treaties renewed on
  ruler's death `[8][16][29]`.
- **Medieval.** Short truces; hostages; kiss of peace `[18][52]`.
- **Early modern.** Permanent embassies; Westphalia `[7][8][51]`.
- **Alliance reliability.** 74.5% honour rate for specific obligations
  `[14][15]`.

### Oceania

- **Fiji.** Intricate diplomacy; envoys, tribute relationships, peace
  mechanisms; frequent prolonged peace `[41]`.
- **Malaita.** *Paunimaeha* conflict resolution; intertribal marriage
  `[42]`.
- **Hawaii.** Kamehameha I's 1810 suzerainty treaty with Kaua'i `[45]`.
- **Tonga-Fiji.** Treaties of friendship and mutual military support (1865)
  `[45]`.
- **Hawaii-Samoa.** Treaty of political confederation (1887) `[45]`.
- **Oceanic diplomacy.** A culture of engagement governing trade, sacred
  events, resource access, movement, conflict resolution, and war's aftermath
  `[43][44]`.

## Numbers

### Envoy travel and mission duration

| Case | Route | Distance | Duration | Speed (km/day) | Source |
|------|-------|----------|----------|----------------|--------|
| Greek envoys to Persia | Ephesus-Susa via Royal Road | ~2,400 km | ~3 months | ~27 | [6] |
| Diotimus embassy | faster route to Susa | n/a | 40 days | faster | [6] |
| Byzantine envoy (Andronikos) | Constantinople-Venice | n/a | ~2 months | n/a | [9] |
| Byzantine embassy (1418) | Constantinople-Venice | n/a | up to 143 days | n/a | [9] |
| Venetian envoy Soranzo (1582) | Venice-Constantinople | ~2,379 km | ~2 months | ~40 | [9] |
| Venetian envoy (1575) | Venice-Constantinople | n/a | 57 days | n/a | [9] |
| Ottoman envoy (1516) | Konya-Venice | n/a | 2 months | n/a | [9] |
| Ottoman envoy (1516) | Aleppo-Venice | n/a | 4 months | n/a | [9] |
| Ottoman envoy (1517) | Edirne-Venice | n/a | 40 days | n/a | [9] |
| Venetian special mission | various | n/a | weeks-1 month | n/a | [10] |
| Venetian longest special mission | various | n/a | up to 18 months | n/a | [10] |
| Venetian resident mission | various | n/a | up to 2 years | n/a | [10] |
| Papal legates (Pius II) | Rome | n/a | 24 in 6 years (~4/yr) | n/a | [12] |
| Imperial legates (Frederick III) | HRE | n/a | 120 in 53 years (~2/yr) | n/a | [12] |
| Mongol courier (yam) | relay stations 25-40 mi apart | n/a | n/a | 320-400 | [56] |

### Treaty and truce durations

| Agreement | Year | Designed duration | Actual | Source |
|-----------|------|-------------------|--------|--------|
| Baqt (Egypt-Nubia) | 641 | "eternal" | ~700 years | [17] |
| Treaty of Windsor (England-Portugal) | 1386 | perpetual | still in force | [13] |
| Truce of Paris (England-France) | 1396 | 28 years | collapsed 1399 (3 years) | [19] |
| Treaty of Mantes | 1193 | n/a | broken within a year | [16] |
| Anglo-French truces | 1243-1258 | short terms | 12 renewals, no war | [20] |
| Alfred-Guthrum treaty | ~880s | lifetime + descendants | n/a | [16] |
| Byzantine-Venetian treaties | 10th-15th c. | 5 years (typical) | renewed on ruler's death | [11][16] |
| Treaty of Andover (Aethelred-Olaf) | 994 | n/a | peace 994-1000 (6 years) | [16] |
| Treaty of Aleppo | n/a | n/a | ~40 years | [16] |
| Treaty of Constantinople | 911 | n/a | 24 years | [16] |
| Oyo-Dahomey peace | 1730, 1748 | n/a | varied | [46] |
| Sokoto-Kebbi treaty (Togu) | 1866/67 | n/a | 8 years | [46] |
| Kamehameha-Kaumualii | 1810 | lifetime of rulers | held while both lived | [45] |
| Westphalia negotiations | 1644-1648 | n/a | 5 years talks; 4 months to ratify | [51] |

### Alliance reliability

| Measure | Value | Source |
|---------|-------|--------|
| Alliances honoured (conditional/vague obligations) | ~25% | [14][15] |
| Alliances honoured (specific obligations) | 74.5% | [14] |
| Peaceful alliances (no war within 5 years), 17th c. | 44% of neutrality/defense pacts | [15] |
| Peaceful alliances, 18th c. | 33% | [15] |
| Peaceful alliances, 19th c. | 72% | [15] |
| Peaceful alliances, 20th c. | 13% | [15] |

### Tribute and suzerainty (selected)

| System | Obligation | Rate / volume | Source |
|--------|------------|---------------|--------|
| Hittite vassal (Ugarit) | annual tribute | 300 shekels gold | [22] |
| Hittite vassal treaties (surviving) | 21 treaties | 6+6+3+2+2+1+1 by king | [21][22][23] |
| Chinese tributary (Ming/Qing) | gifts + kowtow + trade | imperial gifts exceeded tribute | [30][32] |
| *Heqin* (Han) | marriage + gifts | 13 instances (6 princesses, 7 palace women) | [26] |
| *Heqin* (all) | peace-securing marriages | 107 | [26] |
| Oyo-Dahomey | annual tribute | set by treaty (1730, 1748) | [46] |
| Baqt | annual tribute | 360 slaves (Nubia to Egypt) | [17] |
| Byzantine (Alexios I) | marriage payment | 144,000 nomismata (1082) | [29] |

### Negotiation scale

| Case | Participants | Duration | Source |
|------|--------------|----------|--------|
| Westphalia congress | ~150 envoys, 2 cities | 5 years | [51] |
| Westphalia ratification | n/a | 4 months | [51] |
| Hittite vassal treaty | 2 individuals | n/a (personal contract) | [22] |
| Medieval European truce | 2 rulers | days to weeks to sign | [18][52] |

## What matters for a simulation

### Mechanisms worth modeling

1. **Envoy as a mobile agent.** Diplomacy requires a person to travel; latency =
   distance / speed + reception delay. Until telegraph speeds, a round trip
   between capitals takes weeks to months `[3][6][9][56]`.
2. **Communication infrastructure.** Model courier networks and posts (Royal
   Road, cursus publicus, yam, dak, telegraph) as the latency floor; speed
   varies by era and technology `[1][6][9][56][57]`.
3. **Plenipotentiary vs. messenger.** Track whether an envoy can bind their
   polity. If not, add a ratification delay (days to months) and a chance of
   rejection `[4][8][51]`.
4. **Diplomatic immunity as a norm.** Harming an envoy is casus belli; model
   as a strong default with rare violations (hegemonic powers, "barbarian"
   targets) `[2][7][38]`.
5. **Guarantee types.** Oath (cheap, weak), hostage (medium, strong
   socially), marriage (slow, creates claims), tribute (recurring, economic),
   third-party guarantor (strongest, rare). Track which guarantees back each
   treaty `[7][24][26][28][52][55]`.
6. **Treaty as a record with clauses.** Store parties, terms, duration,
   guarantees, and deposit/reading provisions. Allow partial compliance and
   gradual erosion `[21][22][52]`.
7. **Duration and renewal.** Fixed term, ruler's lifetime, "eternal", or
   conditional. Renewal on succession is the common case `[16][19]`.
8. **Tribute as recurring flow.** Goods, labour, or money per period;
   failure to pay triggers punitive war. Rates vary by core/periphery
   `[17][22][30][46]`.
9. **War termination stages.** Armistice -> negotiation -> signature ->
   ratification -> implementation. Fighting can continue during talks
   `[51]`.
10. **Alliance reliability.** Specific obligations honoured ~75% of the time;
    vague ones ~25%. Model compliance probability from term specificity
    `[14]`.
11. **Failure modes.** Succession, ambiguity, power shift, non-ratification,
    advantage. Most failures are slow erosion `[16][18][19]`.
12. **Multilateral scaling.** Congresses (Westphalia ~150 envoys, 2 cities, 5
    years) take longer and need mediators; negotiation duration scales with
    number of parties `[51]`.
13. **Non-state actors.** Merchants, religious orders, companies, and city
    leagues negotiate and guarantee agreements on their own behalf `[1][8][10][12]`.
14. **Kinship and claims.** Marriage creates succession claims and kinship ties
    that outlast treaties `[26][28][29][55]`.

### What to simplify

- Use **a few envoy types** (messenger, envoy, plenipotentiary, resident
  ambassador) with travel speed and authority level.
- Use **discrete treaty types** (peace, truce, alliance, trade, boundary,
  vassalage) and a small set of clauses.
- Model **ratification** as a delay plus a probability of rejection.
- Model **hostages** as a count and a "value" (kinship closeness), not
  individual people.
- Model **marriage alliances** as a treaty flag that creates a succession
  claim and a kinship tie.
- Model **tribute** as a rate per period per province.
- Model **compliance** as a probability per period modified by power balance,
  guarantee strength, and term specificity.
- Model **war termination** as a state machine with the five stages.
- Model **communication** as an era-dependent speed (foot, horse, ship, telegraph).

### What to ignore

- Exact historical treaty texts and clause wording (use the Hittite six-part
  model as a template).
- Individual envoy careers, retinue sizes, and travel hardships (use era-level
  speeds).
- Precise diplomatic immunity law (use as a strong default norm).
- Modern international organisations and law (unless the simulation reaches
  that era).
- Magic and fantasy (handled as configuration/override layers per vision).

### Concrete numbers or priors

| Parameter | Value | Source |
|-----------|-------|--------|
| Envoy speed (ancient/medieval) | 27-40 km/day routine | [6][9] |
| Diplomatic round trip (1,000 km) | 2-6 months | [6][9] |
| Mission duration (special) | weeks to 18 months | [10] |
| Mission duration (resident) | up to 2 years | [10] |
| Legate frequency (papal) | ~4/year | [12] |
| Legate frequency (imperial) | ~2/year | [12] |
| Truce typical length (medieval) | months to 5 years | [18] |
| Truce designed length (long) | 28 years (1396) | [19] |
| Peace treaty longevity (exceptional) | ~700 years (Baqt) | [17] |
| Alliance honour rate (specific terms) | 74.5% | [14] |
| Alliance honour rate (vague terms) | ~25% | [14][15] |
| Peaceful alliances (19th c.) | 72% | [15] |
| Hostage episodes (Carolingian) | ~70 (714-840) | [53] |
| Hittite vassal treaties (surviving) | 21 | [21][22][23] |
| Hittite vassal tribute (Ugarit) | 300 shekels gold | [22] |
| Heqin instances (Han) | 13 (6 princesses, 7 palace women) | [26] |
| Heqin peace-securing marriages | 107 | [26] |
| Westphalia talks | 5 years (1644-1648) | [51] |
| Westphalia ratification | 4 months | [51] |
| Westphalia envoys | ~150 | [51] |
| Byzantine marriage payment | 144,000 nomismata (1082) | [29] |
| Baqt annual tribute | 360 slaves | [17] |
| Sokoto-Kebbi peace | 8 years (1866/67) | [46] |
| Mongol courier speed (yam) | 320-400 km/day | [56] |
| Telegraph latency | hours (from 1844) | [57] |

## Suggested finer sub-categories

This note spans prehistory to the modern era and several distinct mechanisms.
If it is split, the natural seams are:

- **envoys-and-communication** (travel times, credentials, immunity, mission
  duration, retinue, cost, courier networks).
- **negotiation-and-ratification** (plenipotentiary power, oral vs. written,
  oaths, ceremony, gifts, ratification delays).
- **hostages-and-sureties** (given vs. taken, who, what guaranteed, execution
  rarity, treatment).
- **marriage-alliances** (sealing treaties, succession claims, regional
  variants: heqin, Assyrian, Hittite, European, Byzantine).
- **tribute-and-suzerainty** (rates, forms, tributary systems, vassal
  obligations).
- **treaty-types-and-clauses** (peace, truce, alliance, trade, boundary,
  vassalage; Hittite six-part model).
- **treaty-duration-and-renewal** (fixed terms, ruler's lifetime, eternity
  clauses, renewal on succession).
- **war-termination** (armistice, negotiation, signature, ratification,
  implementation; Westphalia case study).
- **alliance-reliability-and-failure** (compliance rates, failure modes,
  erosion vs. rupture).
- **non-state-and-corporate-diplomacy** (merchants, religious orders, city
  leagues, chartered companies).
- **regional-diplomatic-systems** (Amarna, Greek/Roman, Byzantine, Islamic,
  Chinese tributary, African, Native American, Oceanian).

Each could carry its own source list and numbers.

## Sources

See `diplomacy-and-treaties-sources.md` for the numbered, annotated list of
every source cited above.