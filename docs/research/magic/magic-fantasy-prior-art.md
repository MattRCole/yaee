# Magic in fantasy prior art

> Research note, not a specification. How fantasy fiction, tabletop RPGs and
> games model magic in society - magic systems, costs, schools, practitioners,
> economies, and how magic changes warfare, politics and daily life. Surveys
> notable examples and says what is worth borrowing or avoiding for a believable
> simulation. Figures tagged `(estimate)`, `(design proposal)` or `(fictional)`
> are not measurements. Sources are keyed `[1]`-`[68]` in the companion
> [`magic-fantasy-prior-art-sources.md`](magic-fantasy-prior-art-sources.md).

Units: "mana/magicka/chi/qi" are fictional resource units unless a source gives
a concrete rate; prices in the source's currency and year; populations and
practitioner counts as stated by the setting. Where a setting is fictional,
numbers are ` (fictional)` and are useful as *ratios* and *institutional
shapes*, not as data.

Companion notes in this category:
[`historical-magic-beliefs.md`](historical-magic-beliefs.md) (what people
actually believed and practiced as magic),
[`magic-economy-and-war.md`](magic-economy-and-war.md) (how magical capability
changes production, transport, information and warfare),
[`magic-knowledge-and-institutions.md`](magic-knowledge-and-institutions.md)
(who knows magic, how it is learned, secrecy, licensing, persecution).

## 0. Summary

1. **Magic in fiction is almost always a *capability with a cost*, not a free
   power.** The most durable settings (Tolkien, Le Guin, Jordan, Sanderson,
   Pratchett, Rowling, Glorantha, Ars Magica, Warhammer) all make magic cost
   something scarce: life, sanity, time, study, social standing, or a physical
   resource. Cost is what keeps magic from solving every problem `[2][4][5][6][7]`.
2. **Sanderson's laws are a useful design lens, not a physics.** First Law:
   an author's ability to solve conflict with magic is proportional to how well
   the reader understands it. Second Law: limitations > powers (costs,
   weaknesses, limits). Third Law: expand what you have before adding new powers
   `[1][2][3]`.
3. **"Hard" magic (rules visible to the reader) can resolve plots; "soft"
   magic (mysterious) should create problems, not solve them** `[1][5]`. A
   simulation needs hard, inspectable rules; soft magic belongs in myth and
   belief layers, not in mechanisms.
4. **Who can use magic is usually the central social fact.** Settings sort
   magic users into: born (genetic), trained (scholarly), initiated (cult/sect),
   contracted (deal with spirits/gods), or accidental (Awakening). Each choice
   produces different institutions (schools, colleges, circles, sects) and
   different political outcomes `[6][7][8][9][10][11][12]`.
5. **Magic produces institutions.** Unseen University, the Colleges of Magic,
   the Circle of Magi, the Jedi Order, cultivation sects, onmyoji bureaus, Ifa
   priesthoods. Where magic is powerful and dangerous, a monopoly institution
   appears to train and police it `[6][13][14][15][16]`.
6. **Magic creates economies of its own.** Dragonshards/lyrium/spirit stones/
   magicka/soul gems/atium are scarce inputs; practitioners are skilled labour;
   magical services are sold (healing, divination, protection, cursing). Magic
   is a sector, not a spell list `[11][12][13][29][44]`.
7. **Magic changes warfare mainly through morale, cohesion and legitimacy,
   rarely through battlefield physics** - the same pattern as historical magic
   beliefs. Exceptions (Warhammer artillery-magic, D&D evokers, xianxia
   cultivators) are genre conventions, not simulation defaults `[19][20]`.
8. **Magic changes politics by creating a new elite.** Magocracies (Tevinter,
   the Lunar Empire, xianxia sects, onmyodo courtiers) rule by controlling
   access to power; democracies and republics usually fear and regulate magic
   `[11][12][14][15][16]`.
9. **Non-Western settings are not reskins.** Xianxia magic is an economy of
   cultivation (resources, realms, sects, tribulations) whose politics is about
   scarcity and hierarchy; Japanese onmyodo is a court bureau of calendrics and
   divination; West African magic is a cosmology of spirits, divination and
   sacral kingship; Mesoamerican magic ties personal destiny to animal co-essence
   and cosmic balance; South Asian magic is a science of sound, geometry and
   bodily power; Islamic magic is a contested space between doctrine and folk
   practice; Oceanian and Aboriginal magic is a knowledge of landscape and
   ancestors `[14][15][16][21][22][23][24][51][52][53][54][55][56][57]`.
10. **Magic is also a geography.** Many traditions tie power to places -
    ley lines, sacred mountains, springs, caves, shrines - and to territorial
    spirits. Sites become economic and political assets (pilgrimage, offerings,
    borders) `[58][59]`.
11. **Magic substitutes for technology.** Where magic can heal, transport,
    communicate or build, it changes development paths; but cost, scarcity and
    institutions decide whether it is adopted or ignored. Magic is an
    alternative infrastructure, not a free upgrade `[19]`.
12. **Magic carries gender and class.** Women dominate folk practice; men
    dominate learned magic; literacy and institutional access create castes.
    Gendered or class-gated access (WoT's saidin/saidar, xianxia's
    spiritual roots) is a political fact, not flavour `[6][14][28][62]`.
13. **Fantasy magic has a history.** The tropes evolved from folklore and
    occultism through pulp fantasy, Tolkien, the RPG era, and the xianxia/web
    serial boom. A simulation should parameterise era, not freeze one genre
    `[60][61]`.
14. **For a simulation, borrow institutional shapes and cost structures, not
    spell lists.** Model magic as a capability layer with supply, demand, cost,
    latency, failure and legitimacy effects, exactly as the economy note
    recommends. Avoid "mana as a number" without a source and a price
    `[19][20]`.

## 1. What a "magic system" is

A magic system is the set of rules, costs and institutions by which a setting's
magic operates. For simulation purposes the useful distinction is not "fire
magic vs. ice magic" but *who can do it, what it costs, who trains them, who
polices them, and what it is worth*.

### 1.1 Hard vs. soft magic

| Type | Definition | Examples | Simulation use |
|------|------------|----------|----------------|
| Hard magic | Rules, costs and limits are explicit and consistent; readers can predict outcomes | Sanderson's Mistborn (allomancy), D&D Vancian magic, Ars Magica Hermetic arts, Elder Scrolls magicka | Mechanisms: can be modelled as a capability with parameters |
| Soft magic | Rules stay mysterious; magic creates wonder and problems but rarely solves plots | Tolkien's magic, Le Guin's Earthsea (early), Martin's greenseeing, Rowling's wand magic | Belief/myth layer: model as unexplained capability, not as a mechanism |
| Middle | Some rules visible, some mysterious | Jordan's One Power, Pratchett's magic, Warhammer's winds | Hybrid: hard core for practitioners, soft aura for laypeople |

`[1][5][4]`

### 1.2 Sanderson's laws (a design lens)

| Law | Statement | Use |
|-----|-----------|-----|
| First | An author's ability to solve conflict with magic is proportional to how well the reader understands it | Only model magic as a *solution* when its rules are inspectable; otherwise it is a *problem generator* `[1]` |
| Second | Limitations > powers: costs, weaknesses and limits matter more than abilities | Design magic around what it *cannot* do and what it *costs* `[2]` |
| Third | Expand what you have before adding something new | One magic with deep consequences (metallurgy, winter cities, funeral rites) beats ten shallow magics `[3]` |

### 1.3 Common axes across settings

| Axis | Options seen in fiction/games |
|------|------------------------------|
| Source of power | Innate (genetic), studied (scholarly), granted (divine/spirit pact), contracted (deal), ambient (mana field), bodily (qi/cultivation), place-based (ley line, shrine) |
| Cost | Life/health, sanity, time, study years, money/reagents, social standing, spiritual debt, karma, tribulation, geographic displacement |
| Limits | What it cannot do, range, duration, daily cap, forbidden targets, moral constraints, gender or class gates |
| Access | Universal, rare born, trained elite, licensed, cult members, ethnic/species, place-bound |
| Institutions | Schools, colleges, orders, circles, sects, bureaus, guilds, priesthoods, shrines, courts |
| Enforcement | None, self-policing, licensed, inquisition, death penalty, underground |
| Economy | Scarce reagent, skilled labour, services sold, state monopoly, black market, pilgrimage, place-rent |
| Geography | Ley lines, nodes, sacred mountains, springs, caves, shrines, territorial spirits |

## 2. Western fantasy fiction

### 2.1 Tolkien (Middle-earth)

Magic is **soft and rare**: it is not a system but a quality of certain beings
(elves, Maiar, wizards). Wizards (Istari) are constrained by a mandate - they
may guide but not dominate; their power is limited by purpose. Rings of Power
grant ability at a cost (domination, fading). There is no mana, no spell list,
no school. Magic is **institutional only weakly**: the White Council, but no
university. Social reaction: fear and reverence; magic is not an economy
`[4][64]`.

### 2.2 Le Guin (Earthsea)

Magic is **word-based and true-name based**: knowing a thing's true name gives
power over it. Costs: **equilibrium** - every spell has a price in the balance
of the world; overuse unbalances reality (the "hole" in the world from
over-reaching). Practitioners: wizards trained on Roke; witches and sorcerers of
lesser skill. Institutions: the School of Roke. Social reaction: respected but
feared; magic is a profession with ethics. Key idea for simulation: **magic as
accounting - every use draws on a finite balance** `[27]`.

### 2.3 Jordan (The Wheel of Time)

The One Power: a **gendered ambient field** (saidin/saidar), split into five
elements. Costs: **male users go mad** (taint); channelers can be "stilled" or
"gentled" (cut off); linking requires circles. Limits: cannot create food or
wealth directly; weaves have duration and strength. Institutions: Aes Sedai
(female, Tower), Asha'man (male, Black Tower), Wise Ones, Windfinders, Aiel.
Social reaction: Aes Sedai are feared and respected; male channelers are hunted.
Economy: channelers are rare and trained over years; the Tower is a political
power; angreal/sa'angreal/ter'angreal are scarce magical tools. Key idea:
**gendered access produces parallel institutions and long-running political
tension** `[28]`.

### 2.4 Sanderson (Cosmere)

**Hard magic with explicit rules and costs.** Allomancy (Mistborn): ingesting
and "burning" metals grants powers; metals are consumable reagents with a
market price; mistings have one metal, mistborn have all. Feruchemy stores
attributes in metal (cost: time/effort). Surgebinding (Stormlight): stormlight
is a rechargeable resource (spheres charged by highstorms); spren bonds grant
powers with oaths as the cost/limit. Institutions: the Knights Radiant (broken),
the Steel Ministry (inquisition), the Cosmere's magical orders. Economy:
metals, spheres, and spren bonds are trade goods; allomancers are assets to
noble houses. Key idea: **magic as a consumable resource with a price, tied
to weather and geology** `[1][2][3][29][30]`.

### 2.5 Pratchett (Discworld)

Magic is **dangerous and unstable**: excessive magic attracts Dungeon
Dimensions. Two parallel traditions: **wizards** (Unseen University, formal,
institutional, male, eighth-son-of-eighth-son, staff-charging) and **witches**
(folk, female, rural, oral, headology). Wizards rarely do practical magic;
witches do practical work (healing, midwifery, moral policing) with little
flash. Institutions: Unseen University (hierarchy, assassination for
promotion), witches' informal network. Economy: wizards charge fees; witches
work for reciprocity. Social reaction: wizards are wealthy and useless; witches
are respected and feared. Key idea: **formal vs. folk magic as class/gender
divide; magic as dangerous, so institutions exist to *limit* its use**
`[31][32][33]`.

### 2.6 Rowling (Harry Potter)

Magic is **inborn and wand-based**: wizards are born with ability; Muggles
cannot learn. Costs: spell failure, exhaustion, dark magic corrupts. Limits:
cannot create food, raise the dead, or love. Institutions: Hogwarts (school),
Ministry of Magic (government, licensing, law), St. Mungo's (hospital),
Gringotts (bank). Economy: wizarding economy parallel to Muggle (galleons,
sickles, knuts); magical services and goods (wands, potions, brooms); black
market (Dark Arts). Social reaction: Ministry regulates, Muggle relations
managed, blood-purity ideology. Key idea: **magic as a parallel society with
its own economy, government and prejudice; inborn ability creates a caste**
`[34]`.

### 2.7 Martin (A Song of Ice and Fire)

Magic is **rare, costly and morally dark**: blood magic, shadow-births, fire
magic, greenseeing, warging. Costs: life, blood, sanity, children. Limits:
unreliable, slow, tied to religion and sacrifice. Institutions: none formal;
Red Priests (R'hllor), Faceless Men, maesters (anti-magic). Social reaction:
feared, persecuted, or worshipped depending on region. Economy: none formal;
magic is a political weapon. Key idea: **magic as scarce, dangerous and
religiously contested; anti-magic institutions (maesters) are plausible**
`[35]`.

### 2.8 Other notable Western examples

| Setting | Magic type | Cost/limit | Institution | Social reaction |
|---------|-----------|------------|-------------|-----------------|
| Rothfuss, *Kingkiller* | Sympathy (physics-like), naming (true names) | Energy, mental focus; naming rare | University (Arcanum) | Respected, feared, regulated |
| Eddings, *Belgariad* | The Will and the Word | Willpower; cannot unmake | None formal | Rare, god-touched |
| McCaffrey, *Pern* | Telepathy/telekinesis (dragonriders) | Bonded to dragons; limited | Weyrs, Holds | Respected, essential |
| Feist, *Riftwar* | Rift magic, god-granted | Power limits, gods | Academies | Regulated |
| Erikson, *Malazan* | Warrens (elemental realms), Ascendancy | Power from warrens; Ascendancy rare | Schools, cults | Feared, political |
| Abercrombie, *First Law* | The Art (rare, costly) | Corruption, madness | None | Feared, hunted |

`[36][37][65][66][67][68]`

## 3. Tabletop RPGs

### 3.1 Dungeons & Dragons

Vancian magic: wizards memorise spells and "forget" them on casting; clerics
pray for spells. Schools (Abjuration, Conjuration, Divination, Enchantment,
Evocation, Illusion, Necromancy, Transmutation) organise by function.
Components: verbal, somatic, material (costly for some). Limits: spell slots by
level; concentration; prepared lists. Institutions: academies, guilds, temples;
clerics serve gods. Economy: spell components, scrolls, wands are trade goods;
magic items are loot. Social reaction: varies by setting; magic is common
enough to be a service industry. Key idea: **magic as a profession with
schools, licensing and a component economy** `[6][38]`.

### 3.2 Ars Magica

Hermetic magic: 5 Techniques (Creo, Intellego, Muto, Perdo, Rego) x 10 Forms
(Animal, Aquam, Auram, Corpus, Herbam, Ignem, Imaginem, Mentem, Terram, Vim) =
a verb/noun system. Formulaic spells (learned) and spontaneous spells
(improvised, weaker). Costs: vis (magical energy) for powerful effects; study
time (seasons). Limits: the Code of Hermes; Parma Magica (anti-magic shield);
Longevity rituals (cost: sterility). Institutions: covenants (communal living),
Tribunals (governance), Houses (factions). Economy: vis is currency; covenants
are economic units. Social reaction: magi are a separate legal class; the Gift
makes mundanes uneasy. Key idea: **magic as a scholarly discipline with a
currency (vis), communal institutions (covenants) and a legal code** `[7][39]`.

### 3.3 RuneQuest / Glorantha

Magic is **universal**: every Gloranthan can use magic. Three types:
- **Spirit magic**: common, cheap, short duration, spends magic points.
- **Rune magic**: powerful, tied to a god, requires cult membership; caster
  becomes the deity briefly.
- **Sorcery**: scientific, flexible, slow, magic-point hungry; confined to
  certain cultures.
Plus dragon magic, illumination, Lunar magic. Costs: magic points, cult
obligations, POW sacrifice. Institutions: cults (religious), shamans, sorcerer
orders. Economy: magic points are personal; cults provide training. Social
reaction: magic is daily life; cult membership is identity. Key idea:
**universal low magic + rare high magic; cults as the institution of magic
and religion fused** `[8][9][40]`.

### 3.4 Mage: The Awakening / Ascension

Magic is **will-based and paradigmatic**: mages impose will on reality; each
tradition has its own paradigm. Costs: Paradox (reality pushes back); hubris.
Limits: spheres/arcana determine what you can affect. Institutions: Orders,
Consilia, the Pentacle/Seers. Economy: none formal; magic is personal power.
Social reaction: mages hide from "Sleepers" (mundanes). Key idea: **magic as
a hidden elite with a cost (Paradox) for breaking consensus reality** `[10][41]`.

### 3.5 Warhammer Fantasy

The Winds of Magic: eight coloured winds, each a college in Altdorf (Bright,
Gold, Jade, Celestial, Grey, Amethyst, Light, Amber). Cost: channelling risks
miscasts, corruption, daemonic possession. Limits: a wizard is bound to one
wind; mixing winds is dangerous. Institutions: the Colleges of Magic (state-
licensed, policed), witch hunters. Economy: wizards are state assets; magic
items are rare. Social reaction: feared, licensed, hunted if unlicensed.
Key idea: **magic as a state-licensed, policed profession with a real risk of
corruption; institutions exist because magic is dangerous** `[42][43]`.

### 3.6 Shadowrun

Magic returns in 2011 ("the Awakening"): Awakened people (magicians, adepts,
shamans) can use magic. Costs: drain (physical/mental damage from casting);
reagents; essence loss from cyberware. Limits: tradition (hermetic vs. shamanic);
foci; spirits. Institutions: magical groups, lodges, megacorp research, talis-
mongers. Economy: a shadow economy of reagents, foci, talismongers, enchanters,
smugglers; magic is a service industry and a weapon. Social reaction: fear,
regulation, corporate exploitation. Key idea: **magic as a regulated, illegal
and corporate-exploited resource in a modern economy** `[11][44]`.

### 3.7 Pathfinder / D&D 3e

Similar to D&D but with more explicit magic economy: spellcasting services
priced in gold pieces; magic items crafted with XP and gold; scrolls, wands,
potions. Institutions: Pathfinder Society, academies. Key idea: **magic as a
priced service with a crafting economy** `[45]`.

## 4. Video games

| Game | Magic system | Cost/limit | Institution | Economic/social note |
|------|-------------|------------|-------------|----------------------|
| Elder Scrolls | Magicka (mana) pool; schools (Destruction, Restoration, etc.); enchanting with soul gems | Magicka regenerates; soul gems are consumable | Mages Guild/College of Winterhold | Soul gems are a trade commodity; enchanters are craftsmen |
| Dragon Age | Mana; schools; blood magic (forbidden) | Mana; blood magic costs blood/life and risks demons | Circle of Magi (licensed, guarded by Templars); Tevinter magocracy | Lyrium is a scarce mineral powering magic; dwarves mine and trade it |
| Witcher | Signs (simple spells); potions (toxicity) | Toxicity meter; stamina | Witcher schools (mutated, sterile) | Potions are crafted; witchers are paid contractors |
| Final Fantasy | MP; elemental magic; summons | MP; summons costly | None formal | Magic is a combat stat |
| Skyrim (shouts) | Dragon souls unlock shouts; no mana | Souls are consumable | Greybeards | Souls are a resource economy |
| Mass Effect (biotics) | Biotic amps; mass effect fields | Amps; implants | Military training | Biotics are a military asset |
| Mistborn (game/novel) | Allomancy metals | Metals consumed | Noble houses | Metals are a market |

`[12][13][46]`

## 5. Non-Western fantasy and folk traditions

### 5.1 Wuxia, xianxia and xuanhuan (Chinese)

**Wuxia** (martial heroes): magic is **human-scaled**. Heroes have
extraordinary martial skill (qi, neigong, qinggong) but remain answerable to
human society, jianghu reputation, loyalty and political order. Power ceiling:
human limits; death and aging are decisive. Institutions: sects, clans, guilds,
courts; the jianghu (rivers and lakes) is a parallel society with its own codes.
Economy: martial manuals are scarce treasures; medicine and poison are goods.
Social reaction: heroes are celebrated or outlawed; courts fear them.
`[14][15][47]`

**Xianxia** (immortal heroes): magic is **transcendent**. Cultivators practice
qi cultivation to ascend through realms (Qi Condensation, Foundation
Establishment, Core Formation, Nascent Soul, ...), gaining lifespan, body and
soul transformation. Institutions: **cultivation sects** are the primary social
unit - hierarchical (outer/inner/core disciples), competing for scarce resources
(spirit stones, pills, methods, cave abodes) via contribution points, missions,
competitions. Politics: elders compete for disciples and resources; factions;
sect alliances and rivalries. Economy: **a full magical economy** - spirit
stones as currency, pills as crafted goods, treasures as capital, skilled labour
(alchemists/pill-makers, formation masters, smiths). Costs: tribulations
(heavenly lightning), resource scarcity, time (decades/centuries of
cultivation), karma. Social reaction: cultivators are above mortal law; mortals
are resources or bystanders. Key idea: **xianxia is a political economy of
scarcity and hierarchy, not a spell list; the sect is the institution; resources
drive plots** `[14][48]`.

**Xuanhuan**: freer invented worlds mixing cultivation with other fantasy;
anything goes. Treat as a toolkit, not a model.

Design-relevant features of xianxia:
- **Resource-driven progression**: advancement requires scarce inputs; without
  them you stall. This is a clean economic mechanism.
- **Realm gates**: discrete thresholds with tribulations; failure can kill.
  Good for "level" mechanics with cost.
- **Sect hierarchy as institution**: clear ranks, resource allocation by rank,
  internal politics.
- **Mortals vs. cultivators**: a two-tier society; cultivators ignore mortal
  law. Good model for "magic creates a separate polity".

### 5.2 Japanese folklore and fantasy

**Onmyodo**: a court bureau (Onmyoryo) of yin-yang divination, calendrics,
astronomy and ritual, practiced by onmyoji (Abe no Seimei is the archetype).
Magic is **bureaucratic and calendrical**: judging dates and directions,
preparing calendars, rituals of protection. Shikigami are spiritual agents
commanded by the onmyoji. Institutions: the Bureau of Divination (state
office), then private onmyoji. Social reaction: respected at court, feared
elsewhere; magic is a government function. Key idea: **magic as a state
bureaucracy of calendrics and divination** `[16][49]`.

**Yokai and kami**: Shinto animism - all things have kami (spirits); yokai are
mysterious phenomena/entities on a continuum with kami (a kami becomes a yokai
and vice versa depending on attitude to humans). Magic is **relational and
place-based**: you negotiate with local spirits, not impose will. Practitioners:
miko (shrine maidens, shamanic), yamabushi (mountain ascetics), onmyoji.
Institutions: shrines, temples, ascetic orders. Social reaction: magic is
religion; the supernatural is everywhere and must be managed. Key idea:
**magic as relationship with place-spirits, not as power; institutions are
religious, not academic** `[17][18]`.

Fantasy settings (Kaidan, Mysteries of the Yokai; see the unnumbered
additional references at the end of the sources file) model this as: magic is
illegal for unlicensed citizens; wizards are court onmyoji or yokai; henge
(animal shapeshifters) are a separate magical people.

### 5.3 West African cosmology in fantasy

Cosmology: a three-tiered universe (sky/heaven, earth with ocean, habitable
world between), with Olodumare (supreme creator, no cult), orisha (deities
controlling natural forces), ancestors, and spirits. **Ase** is the vital force
that makes things happen; **Ifa** is a divination system (256 odu) interpreted
by babalawos. Cosmology is **ethical and oracular**: Ifa divination is applied
whenever an important individual or collective decision is made; no king (Alafin
of Oyo) rules without Ifa's approval. `[20][21][22][23]`

Practitioners: babalawo (Ifa priest/diviner), orisha priests, marabouts,
nganga/sangomas (diagnose bewitchment), diviners. Institutions: priesthoods,
cults of orisha, secret societies. Economy: divination fees; amulets (gris-gris)
are trade goods; sacrifice is a cost. Social reaction: magic is religion and
governance; diviners are essential; witchcraft beliefs regulate society.
Key idea: **divination as a governance mechanism; magic as a cosmology of
spirits, ase and destiny; sacral kingship validated by oracle** `[20][21][22][23]`.

Fantasy settings borrow: orisha as deities with domains; juju as contagious
magic (sympathetic magic - objects in contact retain a link); nagual-like
animal co-essence (see Mesoamerica). `[22][23]`

### 5.4 Mesoamerican cosmology in fantasy

Cosmology: **tonalism and nagualism**. Tonal: each person has an animal
co-essence (tonal) sharing their destiny; injury to one affects the other.
Nagual: certain people can shapeshift into animals (often to do evil). The
cosmos has 18 planes (9 celestial, 9 underworld) with gods communicating via
paths; magic is about maintaining cosmic balance through ritual. `[24][25][26]`

Practitioners: priests, shamans, diviners, naguals, mometzcopinque (blood-
sucking witches). Magic: divination (Maya calendar, augury), rain/planting
rituals, healing, cursing, shapeshifting. Institutions: temple/priesthood,
state rituals. Economy: ritual labour, offerings, sacrifice. Social reaction:
magic is state religion; naguals are feared; in some communities older men were
suspected of sorcery (colonial sources record extreme cases). Key idea:
**personal destiny tied to an animal co-essence; magic as cosmic balance;
shapeshifting as feared, morally charged** `[24][25][26][63]`.

### 5.5 South Asia (India, Tibet)

Magic here is a **science of sound, geometry and bodily power**, not a spell
list. Mantra (sacred sound), yantra (sacred diagrams) and tantra (ritual
technology) are the core mechanisms; jyotisha (astrology) is a Vedanga (limb
of the Veda) and a court science; Ayurvedic medicine overlaps with magic;
siddhis are bodily powers gained through yoga and asceticism. Practitioners:
Brahmin priests, tantric gurus, astrologers, mendicants, monastic orders.
Institutions: temples, guru-shishya lineages, monasteries, courts. In Tibet,
Vajrayana Buddhism adds deity yoga, mandala, tulku (reincarnate lamas) and
state oracles (Nechung) advising government. Social reaction: magic is
religion and scholarship; some tantric practices are transgressive and
condemned. Key idea: **magic as a textual/ritual science with lineage
authority; astrology as governance; bodily transformation as power**
`[51][52][53]`.

### 5.6 Middle East and Islamic magic

Magic (sihr) is condemned in doctrine but folk practice is widespread and
durable. Mechanisms: ruqya (healing incantations from the Quran), jinn as
spirit agents and contractors, talismanic magic (tilsman, inscribed shirts),
marabouts in the Maghreb, Sufi barakah, court astrology and geomancy (raml).
The Quran acknowledges magic's reality (Harut and Marut) and 66 verses relate
to it; most Muslims in surveyed countries believe in jinn. Institutions:
mosque, Sufi orders, marabouts, courts. Social reaction: folk practice
tolerated; learned magic suspect; Wahhabi/Salafi movements criminalise
sorcery; some jurisdictions (Saudi Arabia, Iran, Nigeria) impose death
penalties, while historically Ottoman courts rarely executed magicians. Key
idea: **magic as a contested space between doctrine and practice; jinn as a
parallel society; talismans as mass-market protective goods** `[20]`.

### 5.7 Oceania and Aboriginal Australia

Magic here is **knowledge of landscape and ancestors**, not power over matter.
Maori tohunga are ritual experts in healing, navigation, weather and
genealogy; tapu/noa and mana structure authority; Polynesian navigation magic
reads stars and swells. Aboriginal ngangkari are healers, often with inherited
power, who remove spirit-objects; songlines (dreaming tracks) encode geography,
law and sacred knowledge; the Dreamtime is an ever-present creative past.
Institutions: chiefs, tohunga, elders, colonial missions. Social reaction:
integrated with religion and land tenure; heavily suppressed under colonialism.
Key idea: **magic as place-knowledge and ancestral relationship; knowledge
as geography; no separation of magic, law and land** `[20][54][55][56][57]`.

### 5.8 Other regions (brief)

| Region | Magic shape | Key institution |
|--------|-------------|-----------------|
| South Asia (India, Tibet) | Mantra, yantra, tantra; tantric war magic; astrology (jyotisha) | Priestly/monastic orders; court astrologers |
| Middle East / Islamic | Sihr condemned but folk practice widespread; ruqya healing; jinn; marabouts | Marabouts, Sufi orders, court astrologers |
| Oceania | Tohunga/ngangkari healers; navigation magic; mana | Chiefs, tohunga |
| Aboriginal Australia | Ngangkari; songlines; dreamtime | Elders, ritual specialists |

`[19][20][51][54]`

## 6. Cross-cutting mechanisms

### 6.1 Sources of power

| Source | Examples | Simulation note |
|--------|----------|-----------------|
| Innate (genetic) | Rowling wizards, D&D sorcerers, xianxia spiritual roots | Creates castes; access is birth, not effort |
| Studied | Ars Magica, D&D wizards, onmyodo, xianxia (partly) | Creates schools; time is the cost |
| Granted (divine/spirit) | Glorantha Rune magic, clerics, shamanism | Requires cult membership; power can be revoked |
| Contracted (deal) | Martin's blood magic, Faustian, jinn pacts | Creates debt and moral cost |
| Ambient field | WoT One Power, Elder Scrolls magicka | Geographic and temporal variation |
| Bodily (cultivation) | Xianxia qi, neigong | Progression is the mechanism; resources gate it |
| Place-based | Ley lines, shrines, sacred mountains, springs | Power varies by location; sites are assets |

### 6.2 Costs and limits

| Cost type | Examples | Design value |
|-----------|----------|--------------|
| Life/health | Blood magic, allomancy (burning self), xianxia tribulations | Makes magic consequential |
| Sanity | WoT male channelers, Warhammer miscasts, Pratchett Dungeon Dimensions | Limits how much one person can do |
| Time/study | Ars Magica seasons, xianxia decades, D&D levels | Gates power behind investment |
| Consumable resource | Allomancy metals, stormlight spheres, vis, spirit stones, magicka potions | Creates an economy and a price |
| Social standing | Rowling blood purity, Pratchett wizard fees, D&D components | Ties magic to class |
| Spiritual debt | Xianxia karma, Martin's blood magic, jinn pacts | Moral economy |
| Moral constraint | Tolkien's mandate, Le Guin's equilibrium | Soft-magic feel |
| Place-binding | Ley lines, shrines, steddings | Geography becomes a constraint |

### 6.3 Who can use magic

| Access model | Examples | Institutional result |
|--------------|----------|----------------------|
| Universal (everyone) | Glorantha, Discworld (limited), D&D (anyone can be a wizard with study) | Magic is daily life; no elite |
| Born rare | Rowling, D&D sorcerers, xianxia spiritual roots | Caste system; schools for the talented |
| Trained elite | Ars Magica Gift, D&D wizards, onmyodo | Guilds, universities, licensing |
| Cult/initiated | Glorantha Rune magic, shamans, orisha priests | Religion = magic; priesthoods |
| Licensed by state | Warhammer Colleges, Dragon Age Circle, Rowling Ministry | Inquisition, police, regulation |
| Contracted | Martin, jinn pacts, Faustian | Debt, secrecy, danger |
| Place-bound | Ley lines, shrines, steddings (WoT) | Geography decides who can act |

### 6.4 Institutions

| Institution type | Examples | Function |
|------------------|----------|----------|
| University/school | Unseen University, Hogwarts, Arcanum, Altdorf Colleges, Roke | Training, grading, hierarchy, fees |
| Religious order/cult | Glorantha cults, orisha priesthoods, onmyodo bureau, Red Priests | Magic + religion + governance |
| State bureau | Ministry of Magic, Onmyoryo, Warhammer Colleges | Licensing, policing, taxation |
| Communal covenant | Ars Magica covenants | Economic and magical cooperation |
| Sect/clan | Xianxia sects, wuxia clans | Resource allocation, hierarchy, politics |
| Hidden order | Mage Consilia, Faceless Men, Jedi | Secrecy, elite identity |
| Anti-magic institution | Maesters, Templars, witch hunters | Regulation, persecution, balance |
| Shrine/temple | Shinto shrines, Ifa temples, orisha cults | Place-based power, offerings, legitimacy |

### 6.5 Economies of magic

| Economy type | Examples | Goods and services |
|--------------|----------|-------------------|
| Consumable-resource economy | Allomancy metals, stormlight, vis, spirit stones, magicka potions | Reagents are trade goods; price ties to geology/weather |
| Skilled-labour economy | D&D spellcasters, cunning folk, xianxia pill-makers | Practitioners sell services; fees by skill |
| Service industry | Healing, divination, protection, finding, weather | Demand-driven by bottlenecks |
| State monopoly | Warhammer Colleges, Dragon Age Circle, Rowling Ministry | Licensed supply; black market emerges |
| Parallel society | Rowling wizarding economy, xianxia cultivator economy | Separate currency, shops, banks |
| Black market | Shadowrun talismongers, unlicensed wizards | Smuggling, fraud, coercion |
| Pilgrimage/place-rent | Shrines, ley-line sites, sacred mountains | Offerings, tolls, territorial control |

### 6.6 Magic and warfare

| Effect | Examples | Simulation note |
|--------|----------|-----------------|
| Morale/cohesion | DRC gri-gri (historical analogue), xianxia cultivator auras, Warhammer morale spells | Raises willingness to fight; overconfidence risk |
| Protection | Amulets, wards, shield spells | Reduces perceived risk; actual risk may be unchanged |
| Information | Divination, scrying, prophecy | Reduces uncertainty; can be wrong or manipulated |
| Logistics | Teleportation, weather control, healing | Changes supply and movement |
| Direct force | D&D evokers, Warhammer artillery, xianxia cultivators | Genre convention; rare historically |
| Legitimacy | War magic, divine mandate, sacral kingship | Affects obedience and recruitment |
| Place-control | Ley-line nodes, sacred sites | Territory becomes a strategic resource |

### 6.7 Magic and politics

| Political effect | Examples | Simulation note |
|------------------|----------|-----------------|
| Magocracy | Tevinter, xianxia sects, Lunar Empire (Glorantha) | Rulers are the most powerful mages |
| Regulated magic | Warhammer, Dragon Age, Rowling | State licenses; unlicensed magic is crime |
| Feared magic | Martin, WoT male channelers | Persecution; underground practice |
| Universal magic | Glorantha | Magic is identity, not elite |
| Divination-based legitimacy | Ifa/Orisha, onmyodo, Tibetan lamas | Rulers validated by oracle/ritual |
| Anti-magic institutions | Maesters, witch hunters, Templars | Balance of power; regulation |
| Place-based sovereignty | Sacred sites, shrines, territorial spirits | Control of place = control of power |

### 6.8 Social reaction to magic

| Reaction | Drivers | Examples |
|----------|---------|----------|
| Reverence | Magic as religion, divine | Glorantha, orisha, onmyodo, xianxia (cultivators) |
| Fear | Magic as dangerous, corrupting | Warhammer, Martin, WoT male channelers |
| Tolerance (folk) | Low magic, practical, cheap | Pratchett witches, cunning folk, amulets |
| Regulation (licensed) | High magic, dangerous | Warhammer, Dragon Age, Rowling |
| Persecution | Magic as heresy/threat | Martin, WoT, witch trials (historical) |
| Exploitation | Magic as resource | Shadowrun (corps), xianxia (sect elders) |
| Place-reverence | Sacred sites, spirits | Shinto, Mesoamerican, Aboriginal |

### 6.9 Places of power and sacred geography

Magic in many traditions is **not portable**: it belongs to places. Ley lines,
nodes, dragon lines, sacred mountains, springs, caves and shrines concentrate
power; territorial spirits (kami, genius loci, naguals) must be negotiated
with. Consequences for simulation:
- Magical efficacy varies by location; a practitioner is stronger at home.
- Sites become economic assets (pilgrimage, offerings, tolls) and political
  assets (borders, capitals, temples).
- Control of a site is a strategic objective in war and politics.
- Sacred geography creates "no-go" zones and pilgrimage routes that shape
  trade and migration.
`[58][59]`

### 6.10 Magic and daily life (services)

Most magic in most settings is **not spectacular**. It is the daily service
layer: healing, finding lost goods, protection, weather, fertility, love,
cursing, curse-lifting. Cunning folk, folk healers and diviners are the
common practitioners; amulets are mass-market goods (evil-eye beads ~5,000
years old). Demand is driven by ordinary bottlenecks (illness, uncertainty,
risk), not by epic quests. Simulation note: model service categories with
parameters (cost, success probability, side-effect probability) rather than
individual spells `[19][20]`.

### 6.11 Magic as technology substitute

Where magic can do what technology does (healing, transport, communication,
construction, agriculture), it competes with or replaces technical
development. But adoption depends on cost, scarcity, institutional control and
trust; a healing spell that costs a life is not medicine. Simulation note:
treat magic as a capability layer that can satisfy the same needs as
technology, with its own supply curve; do not assume magic always wins `[19]`.

### 6.12 Magic, gender and class

Access is rarely neutral. Women are over-represented in folk practice and
under-represented in learned magic and priesthoods (with exceptions: women
shamans in Siberia and the Americas, female sangomas). Literacy gates high
magic, creating a class divide. Gendered access (WoT's saidin/saidar) and
birth-gated access (xianxia spiritual roots, Rowling's blood purity) produce
castes and political tension. Simulation note: track access model and its
distribution by gender, class and region as a political variable `[6][14][28][62]`.

## 7. What to borrow and what to avoid

Design suggestions (not from sources) are marked `(design proposal)`.

### 7.1 Worth borrowing

1. **Cost as the central mechanic.** Every durable setting makes magic cost
   something scarce and consequential. Borrow the *shape* of costs (life, sanity,
   time, reagent, social standing, place) and tie them to mechanisms
   `(design proposal)`.
2. **Institutions follow from danger.** Where magic is powerful, a training and
   policing institution appears (university, college, circle, sect, bureau).
   Borrow this causal link: institution = f(danger, scarcity of practitioners)
   `(design proposal)`.
3. **Magic as a sector with prices.** Treat magical services and reagents as
   goods with supply, demand and price. Borrow the *economy*, not the spell list
   `[11][12][13][29][44]`.
4. **Universal low magic + rare high magic.** Glorantha's model: everyone has a
   little magic (spirit magic), few have a lot (Rune/sorcery). This is
   believable and playable `[8][9]`.
5. **Divination as governance.** Ifa and onmyodo show magic as a decision-
   support and legitimacy mechanism, not just a weapon. Borrow for political
   simulation `[20][21][22][23]`.
6. **Cultivation as resource-driven progression.** Xianxia's resource-gated
   realms are a clean model for skill advancement with economic cost `[14][48]`.
7. **Magic creates a separate polity.** Rowling's wizarding world, xianxia's
   cultivator society, Shadowrun's Awakened subculture. Model as a parallel
   society with its own institutions `[11][14][34]`.
8. **Belief drives action, not physics.** As the economy note argues: magic's
   effect is on morale, risk-taking and legitimacy, not on physics. Borrow this
   for a believable simulation `(design proposal)`.
9. **Places of power.** Tie magical efficacy to geography; make sites economic
   and political assets `(design proposal)` `[58][59]`.
10. **Gender and class as access.** Make who can learn magic a political
    variable, not a neutral default `(design proposal)` `[6][14][62]`.

### 7.2 What to avoid

1. **"Mana as a number" with no source or price.** A pool that refills
   overnight and has no cost makes magic free and trivial. Avoid unless the
   setting is high-fantasy comedy `(design proposal)`.
2. **Spell lists without institutions.** A list of 500 spells with no schools,
   no training, no policing produces a world where magic is cheap and
   consequence-free. Avoid `[5][6]`.
3. **Magic that solves every problem.** Sanderson's First Law: if the reader
   (or GM) cannot predict the magic, it cannot resolve plots. Avoid deus ex
   machina magic in simulation mechanisms `(design proposal)`.
4. **Ignoring the economic consequences.** If magic can heal, cure, or
   transport, it changes medicine, transport and war. Settings that ignore this
   (many video games) feel hollow. Avoid `[19][50]`.
5. **Treating non-Western magic as a reskin.** Xianxia is not "D&D with
   swords"; onmyodo is not "wizards in kimonos". Borrow the institutional
   logic, not the aesthetics `[14][15][16][17]`.
6. **Over-powered cultivator/immortal magic.** Xianxia's high end (destroying
   planets) is genre convention, not simulation. Cap power at institutional and
   economic plausibility `(design proposal)`.
7. **Magic without failure modes.** Every real practice fails; magic should
   too. Failure attribution (ritual error, witchcraft) sustains belief and
   generates conflict `[19]`.
8. **Ignoring place.** Magic with no geographic variation feels abstract and
   gamey; tie efficacy to location where the setting implies it `(design
   proposal)` `[58]`.

## 8. What matters for a simulation

### 8.1 Mechanisms worth modelling

1. **Magic as a capability layer** with per-service cost, practitioner supply,
   skill distribution, success probability, side-effect probability and
   authority (how much people believe it) `[19][20]`.
2. **Demand-driven services**: healing, finding, protection, divination,
   weather, war-morale, legitimacy. Each relieves a bottleneck in ordinary
   mechanisms `[19][20]`.
3. **Practitioner supply and training**: types track social complexity; training
   time and apprenticeship; scarcity in rural areas `[19][20]`.
4. **Cost structures**: money, labour, reagents, time per service; failure may
   still cost the full price `[19][20]`.
5. **Institutional forms**: university, college, cult, sect, bureau, covenant,
   shrine, anti-magic institution. Institution = f(danger, scarcity)
   `(design proposal)`.
6. **Monopoly vs. market**: priestly/royal monopoly vs. competitive service
   market; prices and innovation respond `[19][20]`.
7. **Divination as governance**: oracles as decision-support with authority,
   cost and unverifiable provenance `[20][21][22][23]`.
8. **War magic as morale/cohesion/legitimacy**: not battlefield physics
   `[19][20]`.
9. **Belief prevalence**: share of population believing in magic; affects
   demand and social dynamics `[19]`.
10. **Failure attribution**: failures attributed to ritual error, witchcraft or
    insufficient faith, sustaining beliefs and generating accusations `[19]`.
11. **Place of power**: geographic variation in efficacy; sites as assets
    `[58][59]`.
12. **Access model**: universal, born-rare, trained-elite, cult, licensed,
    contracted, place-bound; drives inequality and politics `[6][14][62]`.
13. **Gender and class distribution** of practitioners as a political variable
    `[62]`.
14. **Era parameter**: which tropes and institutions are available changes with
    time `[60][61]`.

### 8.2 What to simplify

- Use **a few practitioner archetypes** per culture (shaman, priest/diviner,
  folk healer, learned magician, witch-doctor, cultivator, onmyoji)
  `[19][20]`.
- Use **service categories** (healing, finding, protection, divination, weather,
  war-morale, legitimacy) with parameters, not individual spells `[19]`.
- Use **a few institutional templates** (university, college, cult, sect,
  bureau, covenant, shrine, anti-magic institution) `(design proposal)`.
- Use **cost tiers** (cheap folk magic, expensive learned magic, state ritual)
  not exact prices `(design proposal)`.
- Use **belief prevalence** as a single per-culture parameter modified by era
  and contact `[19]`.
- Use **access model** as a per-setting parameter (universal, born-rare,
  trained-elite, cult, licensed, contracted, place-bound) `(design proposal)`.
- Use **a monopoly scalar** per polity rather than modelling guilds in detail
  `[19][20]`.
- Use **an era parameter** to gate which institutions and services exist
  `(design proposal)`.

### 8.3 What to ignore

- Exact spells, rituals, incantations and magical theory.
- Individual magical duels and spectacular effects (unless the GM's setting
  enables them).
- Full spell lists and game mechanics (slots, MP).
- Detailed theology; treat religion and magic as overlapping capabilities.
- Exact historical/fictional price lists beyond era-level orders of magnitude.

### 8.4 Concrete numbers / priors

Mostly design proposals and setting data; treat as ratios and shapes, not
measurements.

- Practitioner density: at least one magical specialist per community in
  small-scale societies; larger settlements have specialists (astrologers,
  alchemists, court magicians, Daoist priests, onmyoji) `[19][20]`.
- Training time: sangomas 5-7 years traditional; onmyodo court training
  multi-year; xianxia cultivation decades to centuries (fictional)
  `[19][20]`.
- Magic adoption in war: 46 of 53 armed groups in eastern DRC used gri-gri
  bulletproofing spells (historical analogue) `[19]`.
- Early-modern service magic prices: 6d-40s per service (1590 England)
  `[19]`.
- War-magic morale, monopoly and fraud parameters: see
  `magic-economy-and-war.md` §7.4 (single source; design proposals) `[19]`.
- Access model distribution (design proposal): universal (Glorantha-like) 20%
  of settings; born-rare 30%; trained-elite 25%; cult/initiated 15%;
  licensed-by-state 10%.
- Cost tiers (design proposal): folk magic 0.1-1 day's wages; learned magic
  1-10 days; state ritual 10-100 days or a feast.
- Place-of-power density (design proposal): 1-3 significant sites per 10,000
  km^2 in settings where magic is place-bound; pilgrimage routes connect them.
- Belief prevalence: evil-eye belief majorities in 20 of 39 Muslim-majority
  countries (Pew 2012); median 48% in Central/Eastern Europe (Pew 2015)
  `[20]`.
- Amulet age: evil-eye amulets ~5,000 years old `[20]`.

### 8.5 Pitfalls to avoid (simulation-specific)

1. **Magic as a free resource** makes it dominate every other mechanism; always
   attach a cost and a source.
2. **Magic without institutions** produces implausible worlds where powerful
   people are untrained and unpoliced.
3. **Magic without failure** makes beliefs unfalsifiable and removes conflict.
4. **Magic without economic consequences** makes history incoherent (why isn't
   everyone healed? why do armies still use swords?).
5. **Magic as a global constant** ignores that access, belief and cost vary by
   culture and era.
6. **Confusing soft magic (myth) with hard magic (mechanism)**: keep soft
   magic in the belief/myth layer, hard magic in mechanisms.
7. **Over-borrowing from one setting** (e.g., D&D Vancian magic everywhere)
   produces a monoculture; vary by culture and era.
8. **Ignoring place** produces abstract, gamey magic; tie efficacy to location
   where the setting implies it.
9. **Ignoring gender and class** hides the politics that make magic interesting.

## 9. Slice through the ages

Fantasy magic has a history, and a simulation's available tropes should change
with era. This slice tracks how magic in fiction and play has been modelled,
and the real-world layers it drew on. Treat as a parameter, not a ladder.

Real-world historical layers in this slice are drawn from the companion
`historical-magic-beliefs.md`, `magic-knowledge-and-institutions.md` and
`magic-economy-and-war.md`; citations to `[20]` (and `[19]` for economy)
point there.

### Prehistory and oral cultures (before writing)

- Shamanic healing, divination, spirit negotiation; women as family herbalists;
  oral knowledge; no written texts. Magic is embedded in ritual and daily life.
  `[20]`
- Amulets and protective objects from ~5,000 years ago (evil eye). `[20]`
- Universal low magic (Glorantha-like): everyone has a little magic; rare
  high magic is cult-based. A plausible default for low-complexity societies
  `[8][9]`.

### Ancient (c. 3000 BCE - 500 CE)

- Temple magic: priest-healers, amulets, state ritual; magic as part of religion
  and medicine (Egyptian heka, Mesopotamian asipu/asu). `[20]`
- Astrology as a court science from Babylon (~1800 BCE) onward; divination by
  hepatoscopy, astrology, augury. `[20]`
- Greek Magical Papyri, curse tablets (defixiones), fascinus charms; magic as
  "unwelcome, improper expression" of religion. `[20][36]` `[37]`
- Fangshi in China (Han): alchemy, medicine, divination, immortality; patronage
  by elites. `[20]`
- Mesoamerican: divination (Maya calendar), rain/planting rituals, naguals,
  cosmic balance. `[24][25]`
- South Asian: jyotisha, mantra, tantra origins; bodily powers (siddhi).
  `[51][52]`
- Acts 19 (Ephesus): converts burn magic scrolls worth 50,000 drachmas -
  book burning as capability removal. `[20]`

### Medieval (c. 500-1450 CE)

- Islamic world: astrology and alchemy flourish; court astrologers; marabouts;
  talismanic magic; Quranic treatment. `[20]`
- Europe: cunning folk, folk healers; clergy practice necromancy; Canon Episcopi
  denies witch reality; amulets and protective magic widespread; grimoires
  circulate; medieval clergy are main practitioners and transcribers. `[20]`
- China/Japan: onmyodo (Heian court divination); fangshi traditions. `[16]`
  `[20]`
- Africa/Americas/India: traditional practices continue; divination as
  governance (Ifa, oracles). `[20][22]`

### Early modern (c. 1450-1800)

- Witch trials peak (1560-1630); Malleus Maleficarum (1487) spreads diabolical
  witchcraft; printed 29 times 1487-1669. `[20]`
- Astrology remains scholarly and court practice (Tycho, Kepler, Galileo as
  court astrologers). `[20]`
- Alchemy peaks in Europe (Paracelsus, Dee); patronage and fraud. `[20]`
- Printing mass-produces grimoires; Inquisition and Index suppress;
  Bibliothèque bleue circulates cheap grimoires. `[20]`
- Cunning folk persist; laws shift from execution to fines/fraud (1735
  Witchcraft Act). `[20]`
- Colonialism exports European witchcraft concepts to the Americas. `[20]`
- Dissolution of monasteries (1536-40) democratises learned magic. `[20]`

### Modern (c. 1800-present)

- Astrology loses academic standing after the Enlightenment but persists
  popularly; 20th-century resurgence. `[20]`
- Alchemy transforms into chemistry; esoteric alchemy persists. `[20]`
- Witchcraft decriminalised in Europe (1735 England). `[20]`
- Secret orders (Golden Dawn 1887/88, OTO) institutionalise graded esoteric
  knowledge. `[20]`
- Africa: witch-killings, child accusations, witch camps persist; legal and
  NGO responses. `[20]`
- Latin America: curanderismo, brujeria, syncretic religions. `[20]`
- Amulets: evil-eye beads, hamsa, nazar remain mass-market goods. `[20]`
- Islamic world: modernist scholars reject magic; Salafi/Wahhabi movements
  criminalise sorcery. `[20]`
- Fantasy genre: Tolkien (1950s) sets the template; D&D (1974) gamifies magic;
  WoT/HP (1990s) popularise magic as institution; xianxia boom (2000s) adds
  cultivation economies; web serials/progression fantasy (2010s) refine
  resource-gated advancement. `[60][61]`

### Era as a parameter

A simulation should not assume one era's magic. Gate institutions, services
and access models by era: universal low magic and shamans in prehistory; temple
and court magic in the ancient world; folk magic and grimoires in the medieval;
witch trials and printing in the early modern; decriminalisation, secret orders
and genre fantasy in the modern. `(design proposal)`

## 10. Suggested finer sub-categories

The subject is too broad for one note. Suggested sub-notes:

- `magic-systems-hard-vs-soft.md` - hard/soft/middle magic, Sanderson's laws,
  readability, when magic can solve plots.
- `magic-institutions.md` - schools, colleges, cults, sects, bureaus, covenants,
  shrines, anti-magic institutions; monopoly and licensing.
- `magic-economies.md` - reagents, practitioner labour, services, prices,
  parallel societies, black markets, pilgrimage.
- `magic-places-of-power.md` - ley lines, sacred sites, shrines, territorial
  spirits, geographic variation.
- `magic-and-warfare-fantasy.md` - war magic, morale, protection, logistics,
  direct force, legitimacy, place-control.
- `magic-and-politics-fantasy.md` - magocracy, regulation, divination-based
  legitimacy, anti-magic institutions, gender and class.
- `xianxia-and-wuxia-magic.md` - cultivation, realms, sects, resources,
  jianghu, mortal/cultivator divide.
- `japanese-magic-fantasy.md` - onmyodo, yokai, kami, shikigami, shrine magic.
- `west-african-magic-fantasy.md` - orisha, ase, Ifa, divination, sacral
  kingship, juju.
- `mesoamerican-magic-fantasy.md` - tonal, nagual, cosmic balance, calendar
  divination, shapeshifting.
- `south-asian-magic-fantasy.md` - mantra, yantra, tantra, jyotisha, siddhi,
  Tibetan oracles.
- `islamic-magic-fantasy.md` - sihr, ruqya, jinn, talismans, marabouts.
- `oceanian-magic-fantasy.md` - tohunga, ngangkari, songlines, mana, tapu.
- `magic-costs-and-limits.md` - costs (life, sanity, time, reagent, social,
  spiritual, place), limits, failure modes, attribution.
- `magic-through-the-ages.md` - era-gated institutions, services and access
  models.

