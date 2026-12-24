# Innovation and diffusion

> Research note, not a specification. How technologies appear, spread, are resisted, and are
> lost across cultures and eras, with numbers and sources, so a world simulation can pick
> mechanisms that give believable innovation, adoption, and regress. Figures tagged
> `(estimate)` or `(contested)` are not direct measurements; conversions are the author's
> arithmetic. Sources are keyed `[1]`-`[40]` and collected in
> [`innovation-and-diffusion-sources.md`](innovation-and-diffusion-sources.md).
>
> Related notes in this category: [`../information/transport.md`](../information/transport.md)
> (how knowledge physically moves, which sets the speed at which innovations can diffuse),
> [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) (the physical
> artefacts: ploughs, ships, roads, sails),
> [`materials-and-tools.md`](materials-and-tools.md) (stone, metal, glass, textiles, paper,
> fuel), and [`knowledge-and-learning.md`](knowledge-and-learning.md) (who holds knowledge,
> how it is taught, and how institutions preserve it).
>
> This note is about *dynamics*: who invents, how a technique moves, who adopts it, and who
> loses it. The artefacts themselves are in the two sibling notes.

Units: years for adoption periods and diffusion; km/year for spatial diffusion speeds;
money in the source's currency and year; population in persons. One mm/y = 1 km/My is not
directly relevant here, but spatial diffusion speeds are given in km/year for comparison with
transport speeds.

## 0. Summary

1. **Invention is mostly recombination.** New technologies are rarely created from nothing:
   they combine existing techniques, materials, and social practices. Gunpowder (9th c. China)
   needed saltpetre, sulphur, and charcoal, all already in use; the stirrup (4th-5th c. China)
   needed a solid saddle tree first; printing needed paper, ink, the screw press, and
   metal type. [24][25][27][28][29]
2. **Transfer dominates over independent invention.** Most technologies spread by movement
   of people, goods, and texts, not by being reinvented. Gunpowder reached Europe within
   ~400 years of its Chinese origin, probably via Mongol channels; iron metallurgy spread
   across Afro-Eurasia over ~1,000 years from ~1200 BCE. [20][24][25]
3. **Diffusion is slow and S-shaped.** Hunter-gatherer pottery took centuries to millennia;
   prehistoric pottery in the western Great Basin ~500-900 years from first experiment to
   majority adoption. European printing spread to ~250 cities in 46 years (1454-1500), fast
   by pre-modern standards but still artisan-by-artisan. [1][28][30]
4. **Diffusion speed scales with social network density, not distance alone.** Hunter-gatherer
   pottery in Europe spread at 6-10 km/year through kinship networks, several times faster
   than the spread of farming (0.6-1.3 km/year), because knowledge moved through kinship
   networks rather than population replacement. [2][39]
5. **Cost of adoption is the main gate.** A printing press cost roughly 7 years' wages for a
   craftsman; a telegraph line needed wire, poles, and operators. Technologies diffuse only
   where the adopter can pay and where complementary infrastructure exists. [29][36]
6. **Tacit knowledge is the bottleneck.** Pre-modern technical knowledge was embodied in
   people, not documents. It moved by apprenticeship, journeyman travel, and migration of
   masters; books alone rarely carried enough detail. [7][10]
7. **Institutions can accelerate or block.** Guilds both trained workers and restricted
   entry; cities with a Dominican monastery were more than twice as likely to adopt printing
   by 1500 (8.6% -> 19.6% in the raw comparison; ~11 percentage points after controls);
   state promotion (Japan 1868-1945) drove catch-up. [7][8][9][29][17]
8. **Network effects and learning by doing create lock-in.** The Morse telegraph held 83% of
   US wire share in 1850 and 77% in 1852, then virtual dominance after 1852 despite rivals;
   QWERTY survived a century of better keyboards. Path dependence is real but contingent,
   not inevitable. [14][15][36]
9. **Resistance is usually about distribution, not ignorance.** Luddites (1811-1817) broke
   ~1,000 frames not because they hated machines but because machines replaced skilled
   labour and cut piece rates during a depression. [32][33]
10. **Technology can be lost.** Fired brick and Pozzolana cement disappeared north of the
    Alps after Rome's fall and did not return until the 12th-13th centuries; Tasmanian
    societies lost bone tools, clothing, fishing, and boomerangs over ~8,000 years of
    isolation. Regress follows population decline and loss of division of labour. [5][6]
11. **Geography biases diffusion.** Continental orientation matters: East-West diffusion is
    faster and more likely than North-South, partly because climate changes with latitude.
    [3]
12. **Technological advantage persists for millennia.** Technology levels in 1000 BCE predict
    technology levels and income today; the persistence is strong from 1500 CE onward. [4]
13. **Knowledge infrastructure changes the game.** Writing, paper, and printing do not by
    themselves transfer skill, but they lower the cost of codified knowledge and let
    institutions (states, orders, universities) coordinate adoption at scale. [10][11][28][29]
14. **Regional leadership moves.** In pre-modern Europe the technological frontier shifted
    northwest over centuries (Italy -> Rhineland/Netherlands -> Dutch Republic -> Britain),
    carried by guild-trained migrants; leadership is temporary but cumulative. [7][10]

## 1. The problem

A "technology" in a simulation is not a point on a tech tree. It is a capability: a way of
doing something that requires knowledge, skill, materials, tools, and usually other people.
The vision document's stance applies directly: mechanisms, not labels. A world should not
"unlock iron" at year X; it should have people who know how to smelt, ore that is
reachable, fuel that is available, and a reason to bother.

For simulation purposes, separate three things:

- **Invention**: a new technique, device, or process first appears somewhere.
- **Transfer**: the technique moves from one person or place to another.
- **Diffusion/adoption**: the technique becomes normal practice in a population.

Most of what a simulation needs is diffusion and loss, not invention. Invention is rare and
lumpy; diffusion is continuous and shapes who can do what.

Knowledge itself splits into two kinds, and the split drives everything below:

- **Codified knowledge**: recipes, formulas, drawings, texts. Cheap to copy, expensive to
  act on. Gunpowder formulas were written by 1044 (China) and 1267 (Europe) but that did
  not make gunners.
- **Tacit knowledge**: skill in the hands and judgement of a practitioner. Cannot be
  written down usefully; moves only with the person. "Virtually all premodern technical
  knowledge was, and had to be, transferred in the flesh." [10]

A simulation that treats a technology as a blueprint in a library will overestimate how
fast it spreads and underestimate how easily it is lost.

## 2. Mechanisms

### 2.1 Invention

Invention is recombination plus selection. A new technique is usually an old technique
applied to a new material, or two old techniques joined, under pressure from a problem.

- **Problem-driven**: the Chinese developed cast iron farming tools around 600-500 BCE
  because territorial expansion needed to clear forest and open new land; iron tools did
  that where bronze (a prestige metal) did not. [21]
- **Incremental, not heroic**: cement took millennia of small improvements (Egyptian lime
  mortar, Greek additions, Roman Pozzolana) before it hardened underwater. [5]
- **Accidental/near-miss**: gunpowder's ingredients were recorded by the 9th century as
  alchemical experiments; the first definite formula (1044) came from a military manual,
  not a laboratory. [24][25]
- **Collective, not individual**: European pottery among hunter-gatherers spread through
  "kinship-driven, super-regional communication networks" long before states or writing.
  [2]
- **Innovation requires a critical mass of practitioners**: in the western Great Basin,
  pottery was experimented with for ~500 years before it diffused to neighbouring regions,
  because enough experienced potters had to accumulate before knowledge could be
  transmitted reliably. [1]
- **Recombination of bundles**: the stirrup needed a solid saddle tree first (so the
  rider's weight did not crush the horse's back); printing needed paper, ink, the screw
  press, and cast metal type together; the horse collar needed the horseshoe and the heavy
  plough to change farming. None of these was a single invention. [5][23][27][28][29]
- **Military demand as a driver**: European states competed for gunpowder weapons after the
  1320s and rewarded inventors; naval artillery circulated through private contractors
  as well as state arsenals. [24][26][19]

**Rate of invention** is not usefully modelled as a per-year probability. Better: invention
happens when (a) a problem exists that current techniques cannot solve, (b) the
necessary materials and precursor techniques are present, and (c) enough practitioners
interact to recombine them. A simulation can treat invention as a rare event triggered
by contact, demand, or resource pressure, with probability rising with population density
and network connectivity.

### 2.2 Transfer

Transfer is the movement of a technique from one practitioner (or population) to another.
Channels, roughly in order of historical importance:

| Channel | Mechanism | Example |
|---------|-----------|---------|
| Migration of skilled workers | Permanent or seasonal movement of masters, journeymen, apprentices | European technological leadership moved Italy (1200-1450) -> Rhineland/Netherlands (1450-1570) -> Dutch Republic (1570-1675) -> Britain (after 1675), carried by guild-trained migrants. [7][10] |
| Apprenticeship | Person-to-person tacit knowledge transfer over years | The dominant training mode in pre-industrial Europe; terms 3-7 years, often 7 (English Statute of Artificers 1563). [7][9][10] |
| Trade and contact | Merchants carry techniques along with goods | Gunpowder formulas reached the Middle East by 1240 and Europe by 1267, probably along Mongol and trade routes. [24][25] |
| Conquest and empire | Conquerors impose or absorb techniques | Mongols spread gunpowder weapons to Japan, SE Asia, the Middle East, and possibly Europe in the 13th century. [24][25] |
| State-sponsored import | Governments hire foreign experts, send students abroad | Japan 1868-1945: invited foreign engineers, sent students to Europe/US, built human capital; manufacturing grew 6.34%/yr 1887-1938. [17] |
| Imitation / reverse engineering | Copying products without the process | Early modern privileges often granted to "newcomers" who had learned a secret abroad; industrial espionage was normal. [11][12] |
| Texts and manuals | Codified recipes, drawings, patents | Printing made replication cheap but did not by itself transfer skill; early patents disclosed to officials, not the public. [11][28] |
| Marriage and kinship | Techniques move with brides and kin networks | European hunter-gatherer pottery spread via kinship networks. [2] |
| Diaspora and religious networks | Co-religionists and co-ethnics share knowledge across borders | Dominican monasteries formed information networks that predicted printing adoption; Huguenot and Jewish diasporas carried skills. [29][7][10] |

**Apprenticeship specifics** (useful numbers; the training institutions side is in
[`knowledge-and-learning.md`](knowledge-and-learning.md) §2.2): parents presented children at 13-15; minimum
term proportional to skill; quality was tested by a masterpiece exam from the late 13th
century. Guilds enforced contracts (anti-poaching, penalties) so masters could recover
training costs. After the Black Death (1348-50), journeyman mobility rose and tramping
became common, spreading best-practice techniques between regions. [7][9][10]

**Migration of masters** was the actual diffusion mechanism for most pre-industrial
technology. "The reason why technological diffusion before the nineteenth century occurred
overwhelmingly by means of artisan migration was, of course, the embodied nature of
pre-modern technical skills." [10] A simulation should track where skilled people are, not
just where knowledge exists.

### 2.3 Diffusion dynamics

Diffusion follows an **S-curve**: a few early experimenters, a rapid majority uptake once
a critical mass of practitioners and infrastructure exists, then a long tail of laggards.
This pattern appears in prehistoric pottery (western Great Basin, 4 regions) and in modern
technology adoption alike. [1]

**Increasing returns** drive the middle of the curve:

- **Learning by doing**: as more units are produced, costs fall and quality rises. Morse
  telegraph's simplicity improved with operational experience; semiconductor learning
  rates average ~20% cost reduction per doubling of cumulative output. [14][16][36]
- **Reduction of uncertainty**: early adopters reveal whether a technology works; later
  adopters face less risk. [36]
- **Network externalities**: a technology becomes more valuable as more people use it.
  In US telegraphy, Morse held 83% of wire share in 1850 and grew to virtual dominance
  after 1852, partly because operators, lines, and users were all Morse-compatible. [36]

**Network effects** are the strongest lock-in force. Check-clearing electronic adoption
(2004-2012) accelerated once local adopter share rose: a 1% increase in local adopters
raised a bank's adoption probability by more than 2%. [38] Home computer adoption in the
US (1997) rose with local and social-network computer ownership. [37]

**Path dependence / lock-in**: small early advantages can freeze a technology in place
even when better alternatives exist. QWERTY survived 100+ years of better keyboards
because of touch-typing skill investment and complementarity with training; David's 1985
argument that history matters in non-ergodic systems. [14] Lock-in is not automatic or
permanent: the QWERTY case has been contested, and better designs sometimes do win
(VHS beat Betamax on complementary goods, not quality). [14][15]

**Spatial diffusion** follows contact networks, not geography alone:

- Hunter-gatherer pottery in Europe: 6-10 km/year, through kinship networks. [2]
- Farming across Europe: 0.6-1.3 km/year (wave of advance), an order of magnitude
  slower than pottery knowledge, because it required population movement. [39]
- Iron across Afro-Eurasia: ~1,000 years from ~1200 BCE to full coverage of core
  civilisations by ~200 BCE; peripheral regions (Japan, northern Europe) latest. [20]
- Printing: Mainz 1454 -> Italy by 1465 -> Paris/Venice by 1470 -> England 1476 ->
  250+ cities by 1500. Distance from Mainz mattered but was not decisive; Cologne (180 km)
  adopted by 1466 while Vienna, a major capital, waited until 1482. [28][30][31]
- Lapita pottery and its associated complex moved from Island Southeast Asia into the
  Bismarck Archipelago ~3,400 BP and into Remote Oceania shortly after, carried by
  migrating potters (a skill requiring long apprenticeship), not by the idea alone. [40]

**Diffusion speed vs. transport speed**: knowledge can move faster than goods or people
when it travels through kinship or religious networks, and slower when it requires
population movement or heavy infrastructure. Pre-modern spatial diffusion ranges from
~0.6 km/year (farming) to ~10 km/year (pottery knowledge) to "250 cities in 46 years"
(printing, a networked urban phenomenon). [2][28][39]

### 2.4 Adoption barriers

A technology is not adopted because it is "better"; it is adopted where benefits exceed
costs including switching. Barriers:

- **Capital cost**: a printing press cost ~7 years' wages for a craftsman; needed urban
  merchants for finance and a city large enough to buy books. [29]
- **Skill cost**: learning takes years. Most crafts required 3-7 years of apprenticeship;
  advanced skills (glass, silk) longer. [7][9][10]
- **Complementary infrastructure**: telegraph needed wire, poles, operators, and
  customers; railways accelerated it. Without the infrastructure, the device is useless.
  [36]
- **Institutional gatekeepers**: guilds set terms, limited membership, and policed quality;
  in 17th-18th c. Europe guilds sometimes became hostile to innovation, lengthening
  apprenticeships and collecting rents. [7][8]
- **Standards and compatibility**: in network technologies, an incompatible standard
  cannot join the network. The US telegraph converged on Morse partly because its
  simplicity suited poor-quality wire and small towns. [36]
- **Elite control**: technologies that threaten elite interests are restricted. States
  monopolised fast communication (Persian Royal Road, Roman cursus publicus, Islamic
  barid, Mongol yam, Inca chasquis) and taxed or forbade private use (see
  [`../information/transport.md`](../information/transport.md)).
- **Cultural/religious fit**: technologies spread faster where they align with existing
  practice. Dominican monasteries (preaching, teaching) were associated with a higher
  adoption of printing: adoption rose from ~8.6% to ~19.6% in cities with a monastery,
  and remained ~11 percentage points higher after controls. [29]
- **Risk and uncertainty**: early technologies are unreliable; adopters wait for proof.
  The 1858 transatlantic cable worked only briefly; buyers of new tech face failure (see
  [`../information/transport.md`](../information/transport.md)).
- **Distribution of gains**: if gains accrue to owners and losses to workers, workers
  resist. This is the Luddite case. [32][33]

### 2.5 Resistance and technological regress

Resistance is not irrational obstruction. It is a response to who gains and who loses.

- **Machine-breaking** (England, 1811-1817): ~1,000 stocking frames destroyed in the
  Midlands (out of ~25,000 (estimate)), then Yorkshire wool workers and Lancashire cotton
  weavers. Targets were machines that cut piece rates or replaced skilled labour during
  the 1810-1812 depression; small domestic jennies (<=24 spindles) were spared in 1779.
  Damage ~£100,000 in the first wave (estimate). [32][33]
- **French machine-breaking** (1789-1817) was more tied to subsistence crisis and
  political collapse; English Luddism was workplace-focused. [32]
- **Resistance can delay but not usually stop** a technology with strong economic
  advantage, but it can shape its form (e.g., jennies limited to 24 spindles informally).

**Technological regress** (loss of capability) is real and common, especially
pre-industrially. Mechanism (Galor & Moav): knowledge is embodied in people; a negative
shock (population decline, demand collapse, isolation) makes some techniques
unprofitable; they stop being practised; the practitioners die or move; the technique is
lost; rediscovery takes centuries. [5]

Examples:

| Case | What was lost | Why | When recovered |
|------|---------------|-----|----------------|
| Post-Roman Europe | Fired brick, Pozzolana cement, hydraulic mining, potter's wheel, water-mill density | Demand collapse after empire; division of labour shrank; construction scale fell | Fired brick north of Alps: 12th c.; Pozzolana: early 13th c. [5] |
| Post-Roman Europe | Architectural/engineering knowledge (Pantheon-scale domes) | Same | Brunelleschi reinvented dome techniques in 1418-1436. [5] |
| Medical knowledge | Galen/Aristotle anatomy | Texts lost or imperfectly preserved in Western Europe | Reintroduced via Islamic world (Averroes, Avicenna). [5] |
| Tasmania (~8,000 years) | Bone tools, cold-weather clothing, hafted tools, nets, fishing, boomerangs | Isolation after sea-level rise cut population pool; complex skills deteriorated | Never (until European contact). [5][6] |
| Easter Island | Statue erection/transport, boatmaking, Rongorongo script | Population decline 7,000-20,000 -> 3,000 (1722) -> 111 (1872); ecological collapse | Never. [5] |

**Demographic mechanism**: Henrich's model shows that in a small population of social
learners, simple skills stay stable but complex skills deteriorate and disappear.
Tasmania lost complex technologies while keeping simple ones. [6] A simulation should
tie technology loss to (a) population decline, (b) isolation, and (c) skill complexity.

**Loss is not only pre-industrial.** Deindustrialisation, institutional collapse, or
loss of a market can remove a capability even in complex societies; a lost technology
removes mechanisms, not just a modifier. [5][33]

### 2.6 Why some regions lead or lag

Leadership is not cultural destiny; it is a function of conditions that change over
time. Europe led after ~1500 but lagged in 1000 BCE-1000 CE in several domains (iron
casting, gunpowder, paper, printing).

Factors:

- **Geography and climate orientation**: Diamond's argument, supported econometrically:
  technologies spread faster East-West than North-South because climate and crops change
  with latitude, raising transport and adaptation costs. [3]
- **Resource endowments**: China had abundant coal and iron ore and a cast-iron
  tradition; Europe had water power and coal. Resource availability shapes which
  technologies are worth developing. [21]
- **Institutions**: guilds, patent systems, scientific societies, and state support.
  Europe's competing states created demand for military technology and rewarded
  inventors; Japan's state-led import programme drove catch-up. [10][11][17]
- **Human capital**: literacy, numeracy, and engineering education. Japan raised
  elementary enrolment from 28% (1873) to 93% (1903). [17]
- **Openness and network connectivity**: technologies spread along trade and migration
  routes. The printing press reached cities with Dominican monasteries (information
  networks) far more than others. [29]
- **Market size and competition**: Europe's fragmented states created military demand
  and competed for skilled workers; China's unified empire could standardise but had
  less competitive pressure. The gunpowder revolution went further in Europe because
  of interstate competition. [24][26]
- **Path dependence**: once a region leads, it attracts migrants and capital, reinforcing
  the lead. [14][15]
- **Persistence**: technological differences are surprisingly persistent: 1000 BCE
  technology predicts technology and income today, especially from 1500 CE. [4]
- **Ecological and institutional variation**: pre-modern Europe's shifting leadership
  followed commercial leadership with a lag, and benefited from an integrated market for
  skilled labour across many polities. [10]

**State promotion** specifics:

- Japan (1868-1945): imported technology, sent students abroad, invited foreign
  engineers, built universities (Tokyo 1877), targeted heavy industry for war needs;
  manufacturing grew 6.34%/yr. [17]
- China (12-year plan 1956-1967) and India (1970s plan) attempted state-led catch-up;
  results mixed due to weak industry-research links. [18]
- Britain's Navy proviso (1794): state intervened in patents to procure military
  technologies, acting as a large buyer and offering price premiums. [12]

**Regional leadership moves** (pre-modern Europe): Italy (1200-1450) -> southern
Rhineland and southern Netherlands (c.1450-1570) -> Dutch Republic (1570-1675) ->
Britain (after c.1675), carried by guild-trained migrants. Each new leader added its
predecessors' innovations to its local stock and recombined them. [7][10]

### 2.7 Codified knowledge and its carriers

Writing, paper, and printing are not technologies in the same sense as a plough, but
they change how knowledge moves:

- **Writing** makes knowledge storable and transmissible across generations, but state
  and temple control of literacy keeps it narrow. [10][11]
- **Paper** (China, 2nd c. BCE fragments; formal process ~105 CE; Korea 6th c.; Japan
  610; Samarkand 751; Baghdad 793; Egypt ~800/900; Europe 11th-14th c.; process in
  [`materials-and-tools.md`](materials-and-tools.md) §9.1) lowers the
  cost of a written record; it is a writing/storage medium before it is a printing
  medium. [28][29][31]
- **Printing** (Mainz, 1454) makes replication cheap: ~250 cities by 1500, ~8-20
  million books by 1500 (estimates vary), book prices down more than two-thirds. But
  printing a book is not training a craftsman; skill still moves with people. [28][29][30]
- **Implication for simulation**: a "library" capability raises the *availability* of
  codified knowledge and the speed at which a literate society can coordinate, but
  adoption of a technique still requires practitioners. Treat literacy and printing as
  modifiers on transfer speed, not as auto-unlock. [10][28]

### 2.8 Institutions as archetypes

For simulation, a handful of institutional archetypes capture most variation:

- **Kin-based / clan-based**: knowledge moves through kinship and marriage; common in
  hunter-gatherers and small-scale societies; slow but resilient. [2]
- **Guild-regulated**: trains and restricts; quality enforcement; journeyman mobility
  spreads best practice after shocks. [7][9][10]
- **State-promoted**: imports experts, educates, procures military tech; fastest
  catch-up when well linked to industry. [17][18]
- **Religious network**: monasteries and orders as information networks and early
  adopters. [29]
- **Open market**: patents and prizes as transfer tools; weak before ~1800; secrecy
  often preferred. [11][12]
- **Diaspora network**: co-religionists or co-ethnics sharing skills across borders. [10]

## 3. Slice through the ages

### 3.1 Prehistory (before writing)

- **Pottery in hunter-gatherers**: western Great Basin, first experiments ~950 CE,
  majority adoption by ~1475-1825; diffusion to neighbouring regions ~1580 onwards,
  then much faster. S-curve over centuries, an order of magnitude slower than modern
  diffusion. [1]
- **European hunter-gatherer pottery** (6th millennium BCE): spread at 6-10 km/year
  over 3,000+ km in 3-4 centuries, via kinship networks, not population movement. [2]
- **Stone tools**: simpler; spread and persist easily. Complex composite tools
  (harpoons, spear-throwers) are the ones lost in isolation (Tasmania). [6]
- **Metallurgy**: copper, gold, silver smelted in the Americas before iron; platinum
  worked in the Americas before Europeans. Technology is regional, not a ladder. [35]
- **Lapita complex**: pottery, commensal animals, and shell artefacts moved from Island
  Southeast Asia into the Bismarck Archipelago ~3,400 BP and into Remote Oceania
  shortly after, in a "leapfrog" rather than a wave-of-advance; potters themselves
  migrated. [40]

### 3.2 Ancient (c. 3000 BCE - 500 CE)

- **Iron metallurgy**: origin in Anatolia ~early 2nd millennium BCE; first major
  expansion late 2nd/early 1st millennium BCE; all core civilisations by ~200 BCE;
  peripheral regions (Japan, northern Europe) latest. Northern India ~1200 BCE;
  Mediterranean and Near East 800-600 BCE; China 8th-5th c. BCE (cast iron for
  agriculture). [20][21][22]
- **Why iron was adopted**: military success (Urartu, Assyria) and agricultural need
  (China's ox-drawn plough ~500 BCE), not just material superiority. Bronze remained
  prestigious. [20][21]
- **Stirrup**: Sino-nomadic invention, 4th-5th c. CE China; spread east to Korea/Japan
  and west via Turk and Avar khaganates; Byzantium ~600 CE; Europe ~8th century.
  Diffusion took ~300-400 years across Eurasia. [23][27]
- **Writing and numeracy**: not covered here but same mechanisms; states controlled
  literacy.

### 3.3 Medieval (c. 500-1450 CE)

- **Gunpowder**: invented China 9th c.; formula by 1044; weapons by 10th c.; reached
  Middle East ~1240; Europe ~1267 (Bacon); guns in Europe by 1320s; by 1350 cannons
  common. Diffusion ~300-400 years from invention to European guns, then rapid
  refinement. [24][25][26]
- **Stirrup** continued to diffuse and reshape cavalry across Eurasia. [23]
- **Guilds** dominated skill transfer in European towns from the 11th century; tramping
  journeymen spread techniques after 1350. [7][10]
- **African iron**: three phases - initial smelting ~2500 BP (small scale), imported
  pig-iron from 16th c., scrap iron ~1950. Local smelting persisted where transport
  was poor (SW Ethiopia still smelts). [34]
- **Americas**: metallurgy of gold, silver, copper, platinum; no iron smelting before
  European contact; agriculture (maize, potatoes, three-sisters) was the major
  technology. [35]
- **Oceania**: Austronesian expansion carried canoes, navigation, and bark cloth across
  half the globe; Remote Oceania settled ~3,000-3,500 BP. [40]

### 3.4 Early modern (c. 1450-1800)

- **Printing**: Mainz 1454; ~250 cities by 1500; ~8-20 million books printed by 1500
  (estimates vary); book prices fell more than two-thirds. Diffusion driven by migrant
  printers, capital (7 years' wages), and Dominican networks (~11 pp higher adoption).
  [28][29][30]
- **Gunpowder weapons**: Europe diverged from China after 1320s, developing heavy
  artillery; competitive state system drove faster refinement. [24][26]
- **Patents and privileges**: Venice 1474 first patent law; spread to German
  principalities, France, Spain, England. Pre-modern patents were transfer tools and
  monopolies, not disclosure mechanisms; secrecy was often preferred. [11][12]
- **Naval artillery**: global market 1500-1750; technology circulated through contractor
  states and private suppliers, not just state arsenals. [19]
- **State promotion**: European states transferred skilled workers between centres;
  military demand shaped invention. [12][13]

### 3.5 Modern (c. 1800-present, where relevant)

- **Telegraph**: Morse 1844; US wire 40 miles (1846) -> 12,000 miles (1850) -> 23,000+
  miles (1852); Morse share 83% (1850), 77% (1852), virtual dominance after 1852.
  Lock-in by network effects and learning by doing. [36]
- **Printing and press**: newspapers; Waterloo news took 3 days 2 hours to reach London
  in 1815 despite 56 London titles. Replication cheap, distribution still physical.
  [transport note]
- **Japan's catch-up**: 1868-1945 state-led; elementary enrolment 28% -> 93% in 30
  years; manufacturing 6.34%/yr. [17]
- **Luddism and resistance**: 1811-1817; ~1,000 frames destroyed. [32]
- **Regress in modern times** is rarer but happens: skills lost in deindustrialisation,
  institutional collapse. (Not detailed here; modern cases are outside scope.)

## 4. Numbers: diffusion and adoption

| Technology | Where | Period | Speed / duration | Source |
|------------|-------|--------|------------------|--------|
| Pottery (hunter-gatherer) | Western Great Basin | ~950-1825 CE | ~500-900 years experiment-to-majority; centuries to diffuse to neighbours | [1] |
| Pottery (hunter-gatherer) | NE Europe | ~5900-5500 BCE | 6-10 km/year over 3,000 km in 3-4 centuries | [2] |
| Farming (wave of advance) | Europe | ~9000-5000 BP | 0.6-1.3 km/year | [39] |
| Iron metallurgy | Afro-Eurasia | ~1200-200 BCE | ~1,000 years for core civilisations; peripheral (Japan, N. Europe) later | [20] |
| Iron (China cast iron for agriculture) | China | ~600-500 BCE | ~100-200 years to widespread agricultural use | [21] |
| Stirrup | Eurasia | ~4th c. CE - 8th c. CE | ~300-400 years from China to Europe | [23][27] |
| Gunpowder (formula) | China -> Middle East -> Europe | 9th c. - 1267 CE | ~300-400 years to Europe; guns in Europe by 1320s | [24][25] |
| Printing press | Europe | 1454-1500 CE | ~250 cities in 46 years; ~8-20 million books by 1500 (estimates vary) | [28][30] |
| Printing press (cost) | Europe | 1450s | ~7 years' wages for a craftsman to set up | [29] |
| Printing (Dominican effect) | Europe | by 1500 | 8.6% -> 19.6% adoption; ~11 pp after controls | [29] |
| Telegraph (Morse share) | USA | 1844-1852 | 83% of wire in 1850; 77% in 1852; virtual dominance after 1852 | [36] |
| Telegraph (wire length) | USA | 1846-1852 | 40 miles -> 12,000 miles -> 23,000+ miles | [36] |
| Japan catch-up | Japan | 1873-1903 | Elementary enrolment 28% -> 93% | [17] |
| Japan catch-up | Japan | 1887-1938 | Manufacturing growth 6.34%/year | [17] |
| Adoption speed (general) | Modern | - | Network effect: +1% local adopters -> +2% adoption probability (check clearing, 2004-2012) | [38] |
| Learning rate | Semiconductors | 1974-1992 | ~20% cost reduction per doubling of cumulative output | [16] |
| Lapita complex | Oceania | ~3400-3000 BP | leapfrog dispersal over ~1/10 of Earth's circumference; potters migrated | [40] |

**Contested/estimate notes**: most prehistoric dates are radiocarbon-based estimates with
regional uncertainty; chronicler speeds (Mongol, Inca, etc.) are claims not measurements;
the "7 years' wages" press cost is an estimate from Dittmar 2011 cited in [29]; Easter
Island population figures are estimates; African iron dates are contested [34].

## 5. Regional gamut

### Africa

- **Metallurgy**: iron smelting in three phases - initial small-scale ~2500 BP, imported
  pig-iron from the 16th c., scrap iron ~1950; local smelting persisted where transport
  was poor (SW Ethiopia still smelts). Copper and iron documented; early African iron
  dates are contested (reported dates as early as 3000-2500 BCE are debated; see
  [`materials-and-tools.md`](materials-and-tools.md) §4.4). [34]
- **Technology transfer**: trans-Saharan trade, Indian Ocean (Swahili coast), and
  Mediterranean contact moved goods and skills; West African ironworking centres (Nok,
  Meroe) developed regional styles. [34][35]
- **Limited wheel use**: the wheel was barely used for transport south of the Sahara
  until the 19th c. (exception: Ethiopia/Somalia); ceremonial use in Dahomey from the
  18th c. (see [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §3.1)
- **Resistance and regress**: isolation (Tasmania-like) is less extreme, but loss of
  complex skills follows population decline and market loss; colonial-era deindustrialisation
  of African iron is a modern case. [5][34]

### The Americas

- **Metallurgy**: gold, silver, copper, platinum worked; no iron smelting before European
  contact; Andean independent bronze (see [`materials-and-tools.md`](materials-and-tools.md) §4.3).
  Metallurgy was ornamental and prestige, not structural. [35]
- **Agriculture as the major technology**: maize, potatoes, three-sisters, with irrigation,
  terracing, and raised fields (Titicaca) as landesque capital (see
  [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §2.3-2.5). [35]
- **Transport without draft animals or wheels**: Inca roads (30,000-40,000 km),
  suspension bridges, chasqui relays; Mesoamerica had no practical wheel use (see
  [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §3.1-3.2).
- **Diffusion**: post-contact, European technologies (iron, wheel, horse, writing) spread
  rapidly but unevenly, often through conquest and mission networks rather than markets. [35]

### Asia

- **China**: centre of invention for cast iron and blast furnace, horse collar, stirrups,
  compass, paper, gunpowder, porcelain; high-temperature kilns up to ~1350 °C. Technology
  moved west along Silk Road and sea routes. Ploughs and horse harness in
  [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §2.1-2.2. [21][23][24][27][28]
- **India**: cotton textiles ancient; wootz/crucible steel by 3rd c. BCE (see
  [`materials-and-tools.md`](materials-and-tools.md) §4.5); tank irrigation (see
  [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §2.4);
  toe-stirrup precursors. [23]
- **Southeast Asia**: wet and dry rice (see [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md)
  §2.3); outrigger canoes, tanja and junk sails; a node in the Austronesian expansion. [40]
- **Japan**: state-led catch-up 1868-1945 (import, educate, procure); earlier, received
  iron, Buddhism, writing, and gunpowder from the continent. [17][24]
- **Institutions**: unified empires could standardise and diffuse (China) but had less
  competitive pressure than fragmented states. [24][26]

### Europe

- **Mediterranean**: dry farming, ard, square sail, galley, celestial navigation; Roman
  roads and concrete (see [`materials-and-tools.md`](materials-and-tools.md) §7 and
  [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §2-3); later
  paper and printing from the 11th-14th c. [28]
- **Northwest Europe**: heavy plough, mouldboard, horse collar, horseshoe, three-field
  rotation; Roman roads (see [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §2.1-2.2);
  later industrial leadership. [7][10]
- **Scandinavia**: longship, sunstone navigation, iron stirrups (8th-10th c.; see
  [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §3.5-3.6). [23]
- **Shifting leadership**: Italy -> Rhineland/Netherlands -> Dutch Republic -> Britain,
  carried by guild-trained migrants. [7][10]

### Oceania

- **Polynesia**: double-hulled canoes, crab-claw sails, star navigation; settled Remote
  Oceania 1000-1300 CE; technology is a maritime package, not a land package (see
  [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §3.3-3.5). [40]
- **Australia**: no agriculture (foraging with fire-stick farming); no wheel; message
  sticks and smoke signals. Technology stayed stable for millennia; isolation limited
  complex skills. [6]
- **New Guinea**: taro/yam swidden; no domestic animals until ~3000 BP; obsidian trade
  networks (see [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) §5).
  [40]
- **Regression in isolation**: Tasmania lost complex technologies over ~8,000 years; a
  model for what isolation does to a skill pool. [6]

## 6. What matters for a simulation

### Mechanisms worth modeling

1. **Invention as recombination under pressure.** Triggered by (problem + precursor
   techniques + materials + contact density). Rare, lumpy, not a per-year tech-tree
   unlock. Track who knows what, where.
2. **Knowledge as two tiers.** Codified (cheap to copy, needs skill to use) and tacit
   (moves with people). A technology is "available" only where enough practitioners
   exist.
3. **Transfer via people.** Skilled migration, apprenticeship, journeyman travel, trade
   contact, conquest, state-sponsored import, diaspora networks. Track skilled
   populations and their movement; this is the main diffusion engine pre-1800.
4. **S-curve diffusion with increasing returns.** Learning by doing, uncertainty
   reduction, network externalities. Model adoption probability rising with local
   adopter share and cumulative production.
5. **Adoption cost gate.** Capital cost, skill years, complementary infrastructure,
   market size. A technology diffuses only where adopters can afford it and use it.
6. **Institutional modifiers.** Kin-based, guild-regulated, state-promoted, religious
   network, open market, diaspora; each with training cost and entry restriction.
7. **Resistance as distribution conflict.** When gains and losses fall on different
   groups, adoption is delayed, distorted, or redirected. Model by who benefits.
8. **Path dependence / lock-in.** Small early advantages can freeze standards; but
   allow switching when a new tech is clearly better and complementary goods align.
9. **Technological regress.** Tie loss to (population decline + isolation + skill
   complexity). Complex skills disappear first; simple ones persist. Recovery takes
   centuries.
10. **Geographic bias.** East-West diffusion faster than North-South; distance matters
    less than network connectivity.
11. **Persistence.** Technological levels change slowly; a region's current level
    strongly predicts its future level. Do not reset on conquest unless the conquerors
    bring practitioners.
12. **State role.** States monopolise fast channels, procure military tech, sponsor
    education and import. Military demand is a major invention driver.
13. **Knowledge infrastructure.** Literacy, paper, printing raise codified-knowledge
    availability and coordination speed but do not auto-train practitioners.
14. **Regional leadership moves.** Leadership shifts with commercial leadership and
    migrant flows; temporary but cumulative.

### What to simplify

- Treat technologies as **capabilities with prerequisites**, not tech-tree nodes.
- Use **discrete adoption states** per settlement/region: none / experimental / minority /
  majority / universal, with transition probabilities driven by the mechanisms above.
- Track **practitioner counts** (or a skill level) rather than individual knowledge.
- Model **diffusion speed** as a function of network connectivity and transport speed,
  not exact routes; use km/year ranges from Section 4.
- Model **regress** as probability of skill loss given population shock and isolation,
  weighted by complexity; no need for full demographic micro-simulation.
- Use **a few institutional archetypes**: guild-regulated, state-promoted, open market,
  kin-based, religious network, diaspora, with parameters for training cost and entry
  restriction.
- Model **knowledge infrastructure** as a modifier on transfer speed (literacy rate,
  paper availability, printing presence), not as a capability unlock.

### What to ignore

- Exact patent law, guild statutes, or school curricula; use institutional archetypes.
- Individual inventors and eureka moments; treat invention as emergent from conditions.
- Modern R&D, IP law, and industrial policy beyond state sponsorship archetypes.
- Precise historical route graphs; abstract topology plus speeds.
- Magic (per project vision, a configuration layer, not hard-coded).

### Concrete priors and numbers

- Invention: rare; treat as triggered event, probability rising with population density
  and contact. No fixed rate.
- Diffusion spatial speed: hunter-gatherer knowledge 6-10 km/year; farming spread
  0.6-1.3 km/year; iron across Afro-Eurasia ~1,000 years for core regions; printing
  250 cities in 46 years.
- Adoption lag: experiment-to-majority 500-900 years (prehistoric pottery); 300-400
  years (stirrup, gunpowder to Europe); 46 years (printing, fast case).
- Cost gate: ~7 years' wages to set up a press; ~3-7 years apprenticeship.
- Learning rate: ~20% cost reduction per doubling of cumulative output (semiconductor
  benchmark; use as order of magnitude).
- Network effect: +1% local adopters -> +2% adoption probability (check clearing).
- Regress recovery: centuries (fired brick ~600 years; Pozzolana ~200 years).
- Complexity gradient: simple skills survive population decline; complex skills lost
  first (Tasmania).
- Dominican effect: adoption 8.6% -> 19.6% with a monastery; ~11 pp after controls.
- Morse telegraph: 83% (1850), 77% (1852), virtual dominance after 1852.
- Regional leadership (Europe): Italy 1200-1450, Rhineland/Netherlands 1450-1570, Dutch
  Republic 1570-1675, Britain after 1675.

## 7. Suggested finer sub-categories

This note is broad. Suggested splits for deeper notes:

- `invention-and-recombination.md` - invention mechanisms, problem-driven innovation,
  collective invention, role of science.
- `skill-and-apprenticeship.md` - tacit knowledge, training systems, guilds vs markets,
  human capital.
- `adoption-barriers-and-resistance.md` - cost, risk, distribution, Luddism, elite control.
- `technological-regress-and-loss.md` - population shocks, isolation, complexity,
  recovery.
- `state-and-institutional-promotion.md` - state sponsorship, patents, prizes, military
  demand, education.
- `path-dependence-and-lock-in.md` - network effects, standards, QWERTY, increasing
  returns.
- `regional-leadership-and-persistence.md` - geography, climate orientation,
  persistence, catch-up.
- `knowledge-infrastructure.md` - writing, paper, printing, literacy, and their effect on
  diffusion.
- `regional-technology-gamut.md` - Africa, Americas, Asia, Europe, Oceania packages.

The note currently covers all of these in one pass; split out a sub-note when it needs
more depth.