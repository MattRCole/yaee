# Knowledge and learning

> Research note, not a specification. How knowledge is stored, taught, and advanced -
> writing and schools, scribes and scholars, guilds and apprenticeship, libraries and
> universities, religious and state learning, and how discovery and transmission of
> knowledge change over time - with numbers and sources, so a world simulation can
> pick mechanisms that give believable knowledge, skill, and learning. Figures tagged
> `(estimate)` or `(contested)` are not direct measurements; conversions are the
> author's arithmetic. Sources are keyed `[1]`-`[58]` and collected in
> [`knowledge-and-learning-sources.md`](knowledge-and-learning-sources.md).
>
> Related notes in this category:
> [`innovation-and-diffusion.md`](innovation-and-diffusion.md) (invention, transfer,
> diffusion, regress - this note covers who holds knowledge and how it is taught;
> that note covers how techniques spread and are lost),
> [`materials-and-tools.md`](materials-and-tools.md) (the material substrate of
> writing and record-keeping),
> [`agriculture-and-transport-tech.md`](agriculture-and-transport-tech.md) (the
> transport that moves books and people). Related elsewhere:
> [`../information/transport.md`](../information/transport.md) (how information
> physically moves, which sets the speed at which knowledge can be transmitted).

Units: BCE/CE = calendar years; ka = thousand years ago; My = million years; persons
for population; years for durations and terms. Tags `[N]` refer to the annotated
source list in [`knowledge-and-learning-sources.md`](knowledge-and-learning-sources.md).

## 0. Summary

1. **Knowledge is a capability, not a stock.** What a society can do is set by who
   knows what, where, and whether they can teach it. A library is useless without
   readers; a technique is useless without practitioners. Track people and
   institutions, not facts in a database. [5][10][48]
2. **Most knowledge is tacit.** Pre-modern technical and scholarly knowledge lived
   in people's hands and judgement, not in documents. It moved by apprenticeship,
   journeyman travel, and migration of masters. Books alone rarely carried enough
   detail to reproduce a skill. [10][48][50]
3. **Literacy was a minority skill for most of history.** Even in 1800 most
   European countries had under half their population literate; the Netherlands
   (85%) and Great Britain (54%) were the exceptions (Sweden 48%), and urban centres
   (London, Paris) exceeded 90% by the mid-18th century while national rates lagged
   by a century. World literacy was ~12% in 1820. Mass literacy is a 19th-20th century
   phenomenon, driven by state schooling and print. [1][2][3]
4. **The transmission path sets the speed of learning.** Oral cultures can hold vast
   knowledge but lose it when the chain of teachers breaks; writing makes knowledge
   durable but creates a new bottleneck (who can read). [55][56][57]
5. **Institutions dominate.** Guilds, monasteries, temples, courts, and states are
   the containers that keep knowledge alive across generations. When the
   institution dies, the knowledge usually dies with it, unless it has been copied
   or migrated. [5][7][49][50]
6. **Religious learning is the default.** For most of history, schools were
   religious institutions (temple schools, monasteries, madrasas, yeshivas,
   gurukulas) and knowledge was sacred before it was secular. The split between
   religious and secular learning is recent. [12][13][14][15]
7. **Universities are a medieval European invention** (Bologna ~1088, Paris ~1150-1170)
   but other regions had comparable institutions: Nalanda (5th c. CE), the Han
   imperial academy (124 BCE), the Islamic madrasa (from 9th c.), the Chinese
   civil-service examination system (from 7th c. CE), and the Ottoman palace school.
   [7][8][9][16][17][19][33]
8. **Libraries are fragile concentrations.** A single library can hold 200,000-700,000
   scrolls (Alexandria), but destruction, decay, and neglect erase them. Knowledge
   loss is normal, not exceptional. [28][29][30][34][35]
9. **Patronage decides what is known.** Courts, temples, monasteries, and merchant
   houses fund scribes and scholars; without patronage, advanced knowledge
   contracts to what a household can afford. [5][6][12][13]
10. **Sacred texts are knowledge technology.** Memorisation, canonisation, and
    commentary turn a text into a portable, durable institution that can survive
    the loss of its original context (Torah/Talmud, Quran, Tipitaka, Vedas). [14][15]
11. **Experimental method has multiple origins.** Mozi's three-prong method (China,
    ~400 BCE), Greek natural philosophy, and Ibn al-Haytham's insistence on
    verification (10th-11th c.) are independent precursors; none produced a
    "scientific revolution" alone. [37][38][39][40]
12. **Knowledge loss follows population decline and isolation.** Complex skills
    disappear first; simple ones persist. Recovery takes centuries (fired brick
    ~600 years; complex navigational knowledge lost on contact). [53][54][55]
13. **Non-European systems are not "primitive" versions of European ones.** Inca
    quipu, Aboriginal songlines, Polynesian star maps, and Aztec codices are
    sophisticated, specialised knowledge technologies adapted to their media and
    social structures. [19][20][21][22][23][24][25][26][27]
14. **Knowledge and technology levels persist.** A region's scholarly and
    technological capacity changes slowly; its level centuries ago strongly predicts
    its level today, and recovery from loss takes centuries. Do not reset a
    region's knowledge on conquest unless the conquerors bring practitioners.
    [36][53]

## 1. The problem

A simulation needs to answer "what does this person know?" and "what can this
society do?" at every level. The vision document's stance applies directly:
mechanisms, not labels. A world should not "have universities" as a flag; it should
have people trained in institutions, books in libraries, and patrons paying for
both, or the absence of those things.

For simulation purposes, separate four things:

- **Knowledge**: a fact, technique, or theory that someone holds.
- **Skill**: the embodied ability to use knowledge (tacit, moves with the person).
- **Institution**: the container that keeps knowledge alive across generations
  (school, guild, monastery, court, library, university).
- **Record**: a durable artefact that carries knowledge (tablet, scroll, book,
  codex, quipu, songline).

Most of what a simulation needs is the *distribution* of these four: who has them,
where, and how they move. Invention and diffusion of techniques are covered in
[`innovation-and-diffusion.md`](innovation-and-diffusion.md); this note covers who
holds knowledge and how it is taught.

Knowledge also splits by **medium**:

- **Oral**: lives in memory; transmitted by speech, song, ritual, apprenticeship.
  Vast capacity but fragile: lost when the chain of teachers breaks. [55][56][57]
- **Written**: durable but requires readers and copyists. Creates a new elite
  (scribes) and a new cost (materials, labour). [5][30][31]
- **Encoded in objects**: quipu (knotted cords), message sticks, star maps, stick
  charts, tally sticks. Knowledge stored in a medium that needs a trained reader. [19][23][26][27]

And by **access**:

- **Restricted**: sacred, esoteric, or politically controlled knowledge (priestly
  lore, royal archives, guild secrets, initiatory knowledge).
- **Public**: market knowledge, folk practice, common literacy.

A simulation should track access tier per knowledge type, because it determines who
can act on it. [5][14][20]

**Truth, record, and telling are distinct** (per the vision). What a society
"knows" is not what happened: a record is incomplete and biased, and a telling
drifts further. A simulation should keep three views - truth (what happened),
record (what was written), and telling (what is believed today) - and let myths
form from the gap between them. Records are written by patrons with interests;
tellings are shaped by the institutions that transmit them. [5][14][34][35]

## 2. Mechanisms

### 2.1 Literacy

Literacy is the ability to read and write in a given script. It is not a single
threshold: "signature literacy" (can write one's name), "basic literacy" (can read
a simple text), and "full literacy" (can write fluently) are different skills, and
historical figures usually measure only the first. Most historical literacy rates
are estimates from signature rates on documents, not direct tests. [1][2]

**Prehistory**: no literacy; all knowledge oral. Oral cultures developed mnemonic
technologies (formulaic verse, rhythm, rhyme, dance, song, material mnemonics) to
hold large knowledge stores. [55][56][57]

**Ancient**: literacy was a specialist skill. In Mesopotamia and Egypt, scribes
trained for years in temple or palace schools; literacy concentrated land ownership
and power. [5][6][44] In China, the scribe class held the key to thousands of
characters. [5] Estimates of ancient literacy range from under 1% (most societies)
to perhaps 10-20% in classical Athens (contested, probably high). [5][6]

**Medieval and early modern**: literacy rose slowly in Europe, faster in some
regions. The table in section 4 gives rates. Outside Europe: the Islamic world and
China had higher medieval literacy than Europe (secondary claims, contested);
small peasant villages in China often had an elementary school by the high medieval
period. [1][2][16][17]

**Costs and access**: learning to read took years and money. In early modern
Europe, school fees, the need for a child's labour, and gender norms kept literacy
uneven. Urban, male, and merchant populations were more literate than rural,
female, and labouring ones. [1][2]

**Gender gap**: in most societies, male literacy exceeded female literacy by a
large margin until the 19th-20th century. In 18th-century Europe, women progressed
from ~1 in 10 to ~2 in 5 in England; in many regions women's literacy was near
zero. [2]

**Regional extremes**: Portugal was 68% illiterate in 1930 (contested figures,
census-based); Finland had 30% illiterate in 1921. London and Paris exceeded 90%
by the mid-18th century, while national rates lagged by a century. [1][2]

**Modern**: world literacy ~12% in 1820; ~56% by 1950; ~76% by 1990; ~82% by
2000-04. Africa 53% in 1990. [3][4]

**Non-textual literacy**: a society can be "literate" in a non-textual medium.
Inca khipukamayuq read quipu; Polynesian navigators read star paths and swell
patterns; Aboriginal elders read songlines. These are specialist skills with their
own training and access rules, not failed attempts at writing. [19][23][24][25][26][27]

### 2.2 Apprenticeship

Apprenticeship is the dominant pre-industrial training mode: a young person lives
with a master, works in exchange for instruction, and emerges as a journeyman.
It transfers tacit knowledge that documents cannot carry. [48][50][51] (The same
European guild terms are summarised in
[`innovation-and-diffusion.md`](innovation-and-diffusion.md) §2.2.)

**Structure**: parents presented children at 13-15; terms 3-7 years, often 7 in
England (Statute of Artificers 1563); quality tested by a masterpiece exam from
the late 13th century. Guilds enforced contracts (anti-poaching, penalties) so
masters could recover training costs. [48][50][51]

**Numbers (Europe)**:
- English Statute of Artificers 1563: masters no more than 3 apprentices;
  apprenticeships 7 years. [47]
- Medieval Dutch guild by-laws: limits of 1-2 apprentices per master; actual terms
  often longer than the by-law minimum. [49]
- England early 1900s: ~340,000 apprentices; 1960s a third of boys. [47]
- Germany 1950-63: 971,000 to 1,274,000 apprentices; Austria 93,000-159,000. [46]
- Modern apprenticeship share of labour force: Germany and Australia 3.7%;
  USA 0.3%. [43]

**After the Black Death (1348-50)**: journeyman mobility rose and "tramping"
became common, spreading best-practice techniques between regions. [48][50]

**Non-European apprenticeship**:
- West Africa informal economy: ~80% of skills transferred by apprenticeship;
  Benin 2005 ~200,000 young apprentices (10x vocational students); terms up to
  4 years (Benin/Ghana/Togo) to 7+ (Niger/Senegal); "child fosterage" common. [45]
- Afghanistan: Ostad-Shagerdi system (master-apprentice) in bazaars, with guilds
  and sector associations. [43]
- Latin America: colonial guilds continued the Iberian model, with
  apprenticeships commonly 7 years. [43]
- China/Japan: apprenticeship within guilds and workshops; state-sponsored
  technical education later. [16][17]
- Polynesia: navigators taught young men in specialised settings; knowledge
  transmitted by elders and restricted by initiation. [24][25][26][27]

**Key point for simulation**: apprenticeship is the main engine of tacit-knowledge
transfer. It requires a master present, a term of years, and a contract or
obligation. It is slow and local but reliable. [48][50]

### 2.3 Schools

A school is a place where knowledge is transmitted by instruction rather than by
work. Types vary enormously by era and culture.

**Ancient scribal/temple schools**:
- Egypt: two types - scribes and priest trainees; entry at age 5, studies until
  16-17; work-study method in final phase. [5]
- Mesopotamia: edubba ("tablet house"); training for scribes and priests; methods
  memorisation, oral repetition, copying, individual instruction; exact copying
  tested excellence. [5][41][42]
- China: imperial academy (Han, 124 BCE) trained 30,000 students by end of Han in
  Confucian classics. [16][17]

**Religious schools**:
- Jewish: yeshiva (rabbinic schools); Talmud study as basis of education;
  Babylonian and Palestinian academies. [14][15]
- Islamic: maktab/kuttab (elementary, Quran as basic text after memorisation,
  schooling to ~15); madrasa (higher: Quran, Hadith, law, theology, Arabic
  grammar/literature, math, logic, sometimes natural science). Tuition free;
  food, lodging, medical care provided. Nizamiyya (Baghdad, 11th c.) as a
  model madrasa. [12][13][15]
- Christian: monastic schools (from 4th c.), cathedral schools, parish schools;
  monasteries as centres of copying and learning; Jesuit colleges (16th c.)
  added a new institutional form. [7][14]
- Hindu: gurukula (student lives with teacher); temple schools; Sanskrit
  pathshalas and tols. [15]
- Buddhist: monasteries as centres of scripture, philosophy, meditation;
  viharas as learning centres. [15]
- Jain: pathshalas. [15]
- Zoroastrian: priestly (mobed) schools for Avestan. [15]

**State schools**:
- China: from Song dynasty, public schools nationwide; county/prefectural schools
  preparing for civil-service exams. By Qing: 1,805 government-funded schools. [16][17]
- Korea: seowon (private academies) and state schools. [16][17]
- Europe: parish and state schools from Reformation; Prussia's compulsory
  schooling (18th c.) as model.
- Ottoman: palace school (Enderun) for training administrators and elites. [13][15]
- Japan: terakoya (private elementary schools, often in temples) for commoner
  children (reading, writing, abacus), from the early 17th c. [59]

**Americas**:
- Aztec: Calmecac (nobles: history, codices, oratory, poetry, astronomy) and
  Telpochcalli (commoners: civil/military arts, crafts, history, religion); every
  calpulli had a school. [20][21][22]
- Inca: Amawtakuna taught nobles from age 13 (religion, history, government,
  moral norms, quipu, Quechua); acllas girls 8-9 to 14 (weaving, brewing); commoners
  learned by family/ayllu. [19][20][22]
- Maya: nobility taught by priests (hieroglyphs, astronomy); commoners vocational. [20][22]

**Polynesia/Oceania/Australia**: no schools in the European sense; knowledge
transmitted by elders, specialists, and ritual. Navigators taught young men;
songlines and star maps as mnemonic aids. [23][24][25][26][27]

**Numbers (school size)**:
- Han imperial academy: 30,000 students. [16]
- Qing: 1,805 government-funded schools; 2.25 million entry-level examinees per
  sitting; 4.5 million per 3-year cycle. [17]
- Medieval European university: Paris 5,000 students (initially), 2,500 by 1464;
  Oxford seldom exceeded 2,000; Bologna/Toulouse/Avignon/Orléans 400-500 matriculated
  annually. [7][8][11]
- Terakoya (Japan): attendance in Edo reached ~70% at the end of the 18th/early 19th c.;
  an estimate puts national attendance by 1868 at ~40% of boys and ~15% of girls
  (estimate). [59]

### 2.4 Universities

A university is a self-governing corporation of masters and students with the right
to grant degrees. The European model spread globally; other regions had comparable
institutions.

**European**:
- Bologna ~1088 (law); Paris ~1150-1170 (theology); Oxford ~1200; Salamanca 1218;
  Padua 1222; Naples 1224. [7][8][9][11]
- By 1400: ~50 founded, 32 active; by 1500: ~84 founded. Growth accelerated in
  16th c. (46 new + 36 sub-university by 1600), then slowed; 50+ suppressed
  1793-1811. [8]
- Student numbers: German students abroad 170/yr (1366-85); in 3 German univs
  400/yr (1387-1406); Reformation cut German matriculations by ~3/4 in 1530s; by
  1620s eightfold growth in eight decades; Thirty Years War halved them. [10]
- French universities: 6,693 students in 1700. [8]
- Medieval university prestige concentrated in a few centres (Bologna for law,
  Paris for theology); most towns had none. [11]

**Islamic world**:
- Madrasa as higher institution from 9th c.; Al-Azhar (Cairo, 970), Qarawiyyin
  (Fez, 859), Zaytuna (Tunis) as universities; Nizamiyya (Baghdad, 1065). [12][13]
- Curriculum included mathematics, astronomy, medicine in some; tuition free with
  stipends. [12][13]

**India**:
- Nalanda (5th-12th c. CE): Buddhist university, attracted scholars from China
  and Central Asia; Dharmaganja library three buildings, nine stories. Destroyed
  1193. [32][33]
- Taxila: Vedic studies, hub of manuscript preservation. [32][33]
- Other: Vikramashila, Odantapuri, Somapura (destroyed 1193-1203). [32][33]

**China**:
- Imperial academy (Han, 124 BCE): 30,000 students by end of Han. [16]
- Civil-service examination (keju) from 7th c. CE: the main path to office;
  by 1850 ~2 million candidates at county level (twice per 3 years), 30,000
  licentiates, 1,500 provincial passes, 300 metropolitan; odds 1 in 6,000. [17][18]
- 46,908 jinshi over 500 years (1368-1905). [18]
- Shuyuan (private academies) as centres of learning from Song. [16]

**Africa**:
- Timbuktu: Sankore, Djinguereber, Sidi Yahya (14th-15th c.) as centres of
  Islamic learning; thousands of manuscripts. [13][15]
- Al-Azhar and Qarawiyyin (above) are African.
- Ethiopian monastic and scribal schools (Ge'ez) as centres of learning. [15]

**Americas**: no universities before European contact; knowledge transmitted by
calmecac, amawtakuna, and priestly schools. [19][20][21][22]

**Oceania**: no universities; specialised knowledge (navigation, genealogy)
transmitted by elders and initiatory schools. [23][24][25][26][27]

### 2.5 Libraries

A library is a collection of records with organisation and access rules. It is the
main mechanism for preserving knowledge beyond a single lifetime.

**Ancient**:
- Ashurbanipal, Nineveh (7th c. BCE): ~20,000-30,000 cuneiform tablets,
  assembled by topic; scribes sent to collect and copy. [28][30][31]
- Alexandria (295 BCE): universal library; 200,000+ scrolls (3rd c. BCE figure);
  Tzetzes: 42,000 outer + 400,000 inner + 90,000 unmixed; higher estimates 700,000.
  Destroyed gradually (Caesar 48 BCE fire, decline, Serapeum 391 CE). [29][30][35]
- Pergamum: ~200,000 volumes (claimed). [30]
- Roman: private and imperial libraries; scrolls in tablinum. [30]

**Asian**:
- Nalanda Dharmaganja: three buildings, one nine stories; hundreds of thousands
  of manuscripts (claimed; Buddhist philosophy, logic, grammar, medicine, astronomy).
  [32][33]
- Taxila: manuscript preservation. [32][33]
- Chinese imperial and private libraries; Han academy. [16]
- Bayt al-Hikma (Baghdad, 9th c.): translation and research centre; destroyed
  1258 (Mongols) - but recent scholarship shows intellectual life continued. [34][35]

**Medieval Europe**:
- Monastic libraries (Monte Cassino, Cluny, St. Gall): copying and preservation;
  most books were religious. [7][30]
- University libraries (Bologna, Paris, Oxford): grew from the 13th c. [7][8]
- Cathedral libraries. [30]
- Vatican Library (formalised 15th c.) as papal collection. [30]

**Islamic world**:
- Dār al-ʿIlm (House of Knowledge) in many cities; Baghdad, Cairo, Córdoba.
  Córdoba library ~400,000 volumes (claimed, contested). [34][35]
- Waqf endowments funded library collections and reading rooms. [12][13]

**Modern**:
- Library of Congress: 175M+ works; 184 PB digital (2024). [31]

**Knowledge loss via libraries**: destruction is common - fire, war, neglect, decay.
The narrative of total deliberate suppression is often exaggerated; many texts
survived via copies and translations. But real losses occurred (Nalanda 1193,
Baghdad 1258, Córdoba ~980, Tripoli 1109). [34][35]

**Library as institution**: a collection without cataloguing, copyists, and access
rules is a hoard, not a library. Preservation requires an institution that funds
copying and controls access. [28][29][30][34][35]

### 2.6 Patronage

Knowledge is expensive. Someone must pay for scribes, scholars, buildings, and
materials.

**Patrons**:
- Courts and kings: royal libraries, academies, court scholars (Ptolemaic
  Alexandria, Abbasid Baghdad, Mughal India, Chinese emperors). [5][28][29][34]
- Temples and churches: temple schools, monasteries, church libraries. [5][14][30]
- Monasteries: copying, education, libraries. [7][30]
- Merchant houses and cities: printing presses, academies, universities. [7][29]
- Religious endowments: waqf (Islamic), church tithes. [12][13]
- Scholarly correspondence networks (Republic of Letters, 17th-18th c.) as a
  patronage-adjacent mechanism: scholars exchanged manuscripts and results across
  borders, funded by courts, academies, and subscriptions. [7][8][30]

**Effect**: patronage concentrates knowledge where patrons are. Without it,
advanced knowledge contracts to household level (folk practice, oral tradition). [5][10]

**State learning**: states fund education for administration (Chinese keju, Roman
scribal schools, Ottoman palace school). State learning is usually practical
(law, administration, religion) rather than speculative. [16][17][5]

### 2.7 Sacred texts

A sacred text is a knowledge technology: it fixes knowledge in a durable, portable,
and authoritative form, and the institutions around it (canon, commentary,
memorisation, ritual reading) keep it alive.

**Examples**:
- Torah/Tanakh: Hebrew Bible; Talmud (Mishnah ~200 CE, Gemara 5th-7th c.) as
  commentary; study as basis of Jewish education. [14]
- Quran: 114 surahs; standardised under Uthman ~650 CE; memorisation (hafiz)
  as preservation; maktab/madrasa teaching. [12][13][14]
- Tipitaka (Pali canon): Buddhist scriptures; monastic transmission. [14][15]
- Vedas: transmitted orally for millennia before writing; memorisation with
  extreme fidelity (contested but well-documented). [15]
- Avesta: Zoroastrian, partly lost. [15]
- Maya codices: pictorial, read aloud in performance; most destroyed by
  Spanish (Dresden, Madrid, Paris codices survive). [19][20]
- Inca quipu: knotted cords for records and possibly narrative; khipukamayuq
  specialists. [19][20]

**Mechanisms**:
- **Memorisation**: sacred texts are memorised by specialists (hafiz, Vedic
  reciters, Buddhist monks, rabbinic scholars). This makes them portable and
  resistant to destruction of copies. [14][15]
- **Canonisation**: fixing which texts count. [14]
- **Commentary**: layers of interpretation (Talmud, tafsir, abhidhamma) that
  keep the text alive and adaptable. [14][15]
- **Ritual reading**: public reading (synagogue, mosque, church) transmits
  knowledge to the illiterate. [14][15]
- **Performance**: in non-textual societies, knowledge is performed (song, dance,
  recitation) and the performance is the record. [23][24][25][26][27][55][57]

**For simulation**: sacred texts are a way to make knowledge durable and
transmissible without universal literacy. A society with a memorised sacred text
has a portable institution. [14][15]

### 2.8 Scientific method and precursors

"Science" as a self-conscious method is recent, but precursors exist in many
traditions.

- **China (~400 BCE)**: Mozi's "three-prong method" (evidence, utility,
  precedent) for testing statements; Mohist school. [37]
- **Greece**: natural philosophy (Aristotle, Hippocrates); observation and reason;
  less emphasis on experiment. [37][38]
- **India**: systematic mathematics and astronomy (Aryabhata, Brahmagupta, Bhaskara);
  sine, zero, decimal place-value. [38][39]
- **Islamic world (8th-11th c.)**: emphasis on experiment as source of knowledge;
  Ibn al-Haytham (965-1039) insisted theories be verified by practice; considered
  by some the founder of the modern scientific method. Observatories, zīj
  astronomical tables. Translation movement (Greek, Sanskrit, Pahlavi into Arabic)
  preserved and extended knowledge. [37][38][39][40]
- **China (Song)**: Shen Kuo and others; printing and movable type aided
  dissemination. [37][40]
- **Knowledge networks**: ease of East-West communication let Indian mathematical
  astronomy receive constant infusion from the West; the Arabs introduced Indian
  tables. Scientific precursors spread along the same channels as other
  knowledge. [52]

**Key point**: experimental method emerged where patronage (courts, mosques,
temples) supported sustained inquiry, and where texts from multiple traditions
were available for comparison. It is not a European invention; Europe's
"scientific revolution" built on Arabic and Greek (and Indian) foundations. [37][38][39][40]

**What a simulation needs**: a "science" capability that emerges when (a) a
tradition of inquiry exists, (b) texts from multiple traditions are accessible
(translation), (c) patronage funds sustained work, and (d) instruments/observation
are possible. Treat as a capability, not a tech-tree node. [37][38][39][40]

### 2.9 Knowledge loss

Knowledge is lost constantly. Mechanisms (the technology-loss side is also covered in
[`innovation-and-diffusion.md`](innovation-and-diffusion.md) §2.5):

1. **Destruction of records**: fire, war, neglect, decay. Real but often
   exaggerated in narrative; many texts survived via copies and translations. [34][35]
2. **Loss of practitioners**: when masters die without apprentices, tacit
   knowledge dies. [50][53][54]
3. **Population decline**: complex skills require a minimum population of
   practitioners; below threshold, skills deteriorate and disappear (Tasmania:
   bone tools, clothing, fishing, boomerangs lost over ~8,000 years). [53][54]
4. **Isolation**: cut off from a larger pool of practitioners, skills regress. [53][54]
5. **Language death**: oral traditions die with the language. [56]
6. **Institutional collapse**: when the monastery, guild, or court falls, its
   knowledge contracts to what individuals carry. [5][7][50]
7. **Regime change / ideological rejection**: destruction of "heretical" texts;
   suppression of traditions. [34][35]

**Recovery**: takes centuries. Fired brick north of the Alps: 12th c. (lost ~600
years); Pozzolana cement: early 13th c.; Pantheon-scale domes: Brunelleschi
1418-1436. [53]

**Complexity gradient**: simple skills survive population decline; complex skills
are lost first. [54]

**Population threshold**: Henrich's model implies a minimum number of social
learners for a skill of given complexity; below it, the skill's fidelity degrades
each generation. A simulation can use a per-skill "minimum practitioner count"
and degrade skill level when the count falls below it. [54]

**For simulation**: tie knowledge loss to (population shock + isolation + skill
complexity + institutional survival). Recovery requires either rediscovery or
re-import via contact. [53][54][50]

### 2.10 Transmission channels (summary)

| Channel | What moves | Speed | Reliability | Cost |
|---------|-----------|-------|-------------|------|
| Oral (speech, song, ritual) | Tacit + facts | Instant locally; slow globally | Fragile; breaks with chain | Low |
| Apprenticeship | Tacit skill | Years per person | High if master present | Master's time |
| Trade/contact | Techniques + goods | Transport speed | Medium | Travel cost |
| Migration of masters | Tacit skill | Transport speed | High | High |
| Texts (manuscripts) | Codified knowledge | Copy speed + transport | Medium (copying errors) | Scribe labour + materials |
| Printing | Codified knowledge | Fast replication, transport distribution | High | High fixed, low per copy |
| State schools/exams | Standardised curriculum | Cohort cycle | High | State funds |
| Religious institutions | Sacred + secular knowledge | Generational | High | Endowment |
| Scholarly correspondence | Codified knowledge + results | Mail speed | Medium | Low (postage) |

**Knowledge infrastructure** (writing, paper, printing) does not by itself
transfer skill, but it lowers the cost of codified knowledge and lets institutions
coordinate adoption at scale. Treat literacy and printing as modifiers on transfer
speed, not as auto-unlock. [1][10][30]

## 3. Slice through the ages

### 3.1 Prehistory (before writing, before ~3000 BCE)

- **All knowledge oral.** Transmission by speech, song, ritual, dance, apprenticeship
  of craft skills. Oral cultures developed mnemonic technologies (formulaic verse,
  rhythm, rhyme, material mnemonics, songlines) to hold large stores. [55][56][57]
- **Restricted knowledge**: public vs esoteric knowledge; elders and specialists
  control access. [55]
- **Skill transmission**: by observation and practice; complex skills (navigation,
  astronomy, medicine) held by specialists. [23][24][25][26][27][55]
- **No literacy, no libraries, no schools** in the institutional sense; learning
  is embedded in life and ritual.
- **Knowledge loss**: when a community is wiped out or isolated, its knowledge
  dies (Tasmania). [53][54]
- **Aboriginal Australian**: songlines as oral maps; star maps as mnemonic;
  restricted knowledge by gender and initiation; elders as custodians. [23][24]
- **Polynesian**: navigators memorised star paths; knowledge transmitted by
  elders; stick charts (Marshallese) as mnemonic objects. [25][26][27]
- **African foragers**: oral traditions carry genealogy, ecology, and ritual;
  specialist knowledge (healing, divination) restricted. [55][56][58]

### 3.2 Ancient (c. 3000 BCE - 500 CE)

- **Writing appears** (Mesopotamia ~3300 BCE, Egypt ~3100 BCE, China ~1200 BCE,
  Mesoamerica ~900 BCE, Indus ~2600 BCE). Literacy becomes a specialist skill. [5][6][19]
- **Scribal schools** (Mesopotamia edubba, Egyptian writing schools) train
  bureaucrats and priests; literacy concentrated in elite. [5][6][41][42]
- **Royal and temple libraries** (Nineveh, Egyptian temples) preserve knowledge. [28][30]
- **Alexandria** (295 BCE) as first universal library and research institute. [29][30]
- **Han imperial academy** (124 BCE): 30,000 students by end of Han; the keju
  examination system from the 7th c. CE. [16][17]
- **Greek philosophy and science**: observation, reason, geometry; libraries
  (Aristotle, Alexandria). [37][38]
- **Indian**: gurukula; Vedic oral transmission; astronomy and mathematics. [15][39]
- **Chinese**: Confucian classics; imperial academy; scribe class. [16][17]
- **Americas**: Maya priestly schools (hieroglyphs, astronomy); Aztec/Inca
  education (below, medieval). [19][20][21][22]
- **Knowledge is sacred**: priests and scribes control it; deviation from tradition
  prohibited. [5][6]
- **Mesopotamian knowledge canonisation**: knowledge accumulated in tablets in
  homes and institutions; vertical transmission through scribal lineages. [40][41][42]

### 3.3 Medieval (c. 500-1450 CE)

- **Europe**: monasteries as centres of copying and learning; cathedral schools;
  universities from ~1088 (Bologna). Guilds dominate skill transfer. Literacy
  ~5-15% of population. [7][8][9][48][50]
- **Islamic world**: maktab/madrasa system; Bayt al-Hikma (Baghdad, 9th c.)
  translation movement; Al-Azhar (970), Qarawiyyin (859). Free tuition with
  stipends. Higher literacy than Europe (contested). [12][13][14][15][34]
- **China**: keju examination system from 7th c.; public schools from Song;
  ~2 million candidates by 1850 (Qing). [16][17][18]
- **India**: Nalanda (5th-12th c.), Taxila, Vikramashila; destroyed 1193-1203. [32][33]
- **Americas**: Aztec calmecac/telpochcalli; Inca amawtakuna; Maya priestly
  schools. [19][20][21][22]
- **Africa**: Timbuktu centres (14th-15th c.); Al-Azhar/Qarawiyyin; Ethiopian
  monastic schools. [13][15]
- **Knowledge loss**: Nalanda 1193; Baghdad 1258; Córdoba ~980; many texts lost
  or dispersed. [34][35]

### 3.4 Early modern (c. 1450-1800)

- **Printing** (1450s): replication becomes cheap; 8-20 million books by 1500;
  250 cities by 1500; book prices fall >2/3. But skill transfer still needs
  people. [1][30] (see innovation-and-diffusion.md)
- **Printing outside Europe**: movable type and block printing developed in China
  (Song) and spread along trade routes; replication technology is not a European
  invention. [16][37][40]
- **Universities proliferate**: 46 new + 36 sub-university by 1600; then
  stagnation and suppression. [8]
- **Literacy rises** in Europe: Netherlands 53% by 17th c., England 53%; rest
  lag. [1][2]
- **Scientific revolution**: builds on Arabic/Greek foundations; Royal Society
  (1660), academies; printing aids dissemination. [37][38][39][40]
- **Scholarly networks**: Republic of Letters (17th-18th c.) as a transnational
  knowledge network, funded by courts, academies, and subscriptions. [7][8][30]
- **State promotion**: Japan later (1868+); European states promote education for
  administration and military. [17]
- **Colonialism**: European knowledge systems imposed; indigenous knowledge
  suppressed or recorded in European terms. [19][20][21][22]

### 3.5 Modern (c. 1800-present, where relevant)

- **Mass literacy**: 12% (1820) -> 56% (1950) -> 82% (2000). State compulsory
  schooling. [3][4]
- **Universities expand**: research universities; professional schools. [7][8]
- **Knowledge becomes codified and specialised**: disciplines, journals, peer
  review. [37][40]
- **Indigenous knowledge loss**: colonialism, language death, modernisation
  (Vhavenda, Aboriginal). [23][58][56]
- **Digital**: not in scope (pre-digital simulation); but note that knowledge
  storage media change (print -> digital) and with them access patterns.

## 4. Numbers: literacy, schools, books, costs

### Literacy rates (Western Europe, % of population) [1][2]

| Region | 1451-1500 | 1501-1600 | 1601-1700 | 1701-1800 |
|--------|-----------|-----------|-----------|-----------|
| Great Britain | 5 | 16 | 53 | 54 |
| Netherlands | 17 | 12 | 53 | 85 |
| Germany | 9 | 16 | 31 | 38 |
| France | 6 | 19 | 29 | 29 |
| Italy | 15 | 18 | 23 | 23 |
| Spain | 3 | 4 | 5 | 8 |
| Sweden | 1 | 1 | 23 | 48 |
| Western Europe overall | 12 | 18 | 25 | 31 |

### World literacy [3][4]

| Year | World literacy |
|------|----------------|
| 1820 | ~12% |
| 1950 | ~56% |
| 1990 | ~76% (Africa 53%) |
| 2000-04 | ~82% |

### School and university sizes [7][8][10][11][16][17][18][59]

| Institution | Size | Period |
|-------------|------|--------|
| Han imperial academy | 30,000 students | End of Han (220 CE) |
| Paris university | 5,000 students initially; 2,500 by 1464 | 12th-15th c. |
| Oxford | seldom exceeded 2,000 | Medieval |
| Bologna/Toulouse/Avignon/Orléans | 400-500 matriculated annually | ~1450 |
| German universities (3) | 400 students/yr | 1387-1406 |
| German (abroad) | 170 students/yr | 1366-1385 |
| Qing government schools | 1,805 | Qing |
| Qing entry-level examinees | 2.25M per sitting; 4.5M per 3-yr cycle | Qing |
| Chinese keju (county) | ~2M candidates per cycle | ~1850 |
| Chinese keju (passes) | 30,000 licentiates; 1,500 provincial; 300 metropolitan | ~1850 |
| Ming jinshi | ~89/yr over 277 years; 24,000 total | 1368-1644 |
| Ming-Qing jinshi | 46,908 over 500 years | 1368-1905 |
| French universities | 6,693 students | 1700 |
| Terakoya (Japan) | ~40% of boys, ~15% of girls with some schooling (estimate); Edo attendance ~70% | by 1868 |

### Libraries [28][29][30][31][32][33][34][35]

| Library | Collection | Notes |
|---------|-----------|-------|
| Ashurbanipal (Nineveh) | 20,000-30,000 tablets | 7th c. BCE |
| Alexandria (Royal) | 200,000+ scrolls (3rd c. BCE); up to 700,000 (later) | 295 BCE; gradual loss |
| Pergamum | ~200,000 (claimed) | Hellenistic |
| Nalanda Dharmaganja | hundreds of thousands of manuscripts (claimed) | 5th-12th c. CE; destroyed 1193 |
| Bayt al-Hikma (Baghdad) | large (unknown) | 9th c.; sacked 1258 |
| Córdoba | ~400,000 volumes (claimed, contested) | Islamic Spain |
| Library of Congress | 175M+ works; 184 PB digital | 2024 |

### Book production [1]

| Period | Output |
|--------|--------|
| Incunabula (to 1500) | 8-20 million copies (estimates vary); ~250 cities (see innovation-and-diffusion.md §4) |
| 16th century | 150-200 million copies (estimate) |
| Book prices | fell >2/3 after printing |

### Apprenticeship terms and numbers [43][45][46][47][48][49][50][51]

| System | Term | Notes |
|--------|------|-------|
| Medieval European (guild) | 3-7 years, often 7 | Statute of Artificers 1563 |
| Dutch guild by-laws | 1-2 apprentices/master; terms often > minimum | 18th c. |
| West Africa informal | up to 4-7+ years | Benin 2005: 200,000 apprentices |
| Germany 1950-63 | 971,000-1,274,000 apprentices | |
| England early 1900s | ~340,000 apprentices | |
| Modern Germany/Australia | 3.7% of labour force | 2011 |
| Modern USA | 0.3% | 2011 |

### Costs (contested/estimate) [1][2][5]

| Item | Cost | Notes |
|------|------|-------|
| Printing press setup | ~7 years' wages (craftsman) | see innovation-and-diffusion.md §2.4, source 29 in innovation-and-diffusion-sources.md |
| School fees (early modern Europe) | varied; often prohibitive for poor | |
| Madrasa tuition | free; food/lodging/medical provided | Islamic endowment |
| University (medieval Europe) | fees + living; varied | |
| Book (manuscript) | high; scribal labour + materials | |
| Book (printed, post-1450) | fell >2/3 | |

### Non-textual knowledge technologies [19][20][21][22][23][24][25][26][27]

| Technology | Society | What it carries | Reader |
|------------|---------|-----------------|--------|
| Quipu (knotted cords) | Inca | Records, possibly narrative | khipukamayuq specialist |
| Songlines | Aboriginal Australian | Geography, law, ecology | Elder/initiate |
| Star maps | Aboriginal Australian, Polynesian | Navigation, seasonality | Navigator/elder |
| Stick charts (rebbelib) | Marshallese | Swell patterns, islands | Navigator |
| Codices (pictorial) | Maya, Aztec | History, religion, astronomy | Priest/scribe |
| Message sticks | Aboriginal Australian | Messages between groups | Trained reader |

## 5. What matters for a simulation

### Mechanisms worth modeling

1. **Knowledge as a capability held by people and institutions.** Track who knows
   what, where, and in what institution. A technique is "available" only where
   enough practitioners exist. [5][10][48]
2. **Two tiers of knowledge**: codified (cheap to copy, needs skill to use) and
   tacit (moves with people). A library without readers is decoration. [10][48][50]
3. **Transmission modes**: oral (fragile, local), apprenticeship (slow, reliable,
   tacit), text (durable, needs readers), institutions (generational). Model each
   with cost and speed. [5][10][48][50][55]
4. **Literacy as a variable, not a constant.** Default very low (<5-15% in
   pre-modern societies); rises with schooling, print, and state policy. Track by
   region, gender, and class. [1][2][3][4]
5. **Schools as institutions with types**: scribal/temple, religious (monastery,
   madrasa, yeshiva, gurukula), state, and informal (apprenticeship, elder
   transmission). Each has curriculum, cost, and access rules. [5][12][13][14][15][16]
6. **Universities** as self-governing corporations granting degrees; emerge
   medieval in Europe but other regions have comparable institutions (Nalanda,
   Chinese academy, madrasa, palace school). Model as knowledge concentrators with
   student flows. [7][8][9][16][17][19][32][33]
7. **Libraries** as durable stores with fragility: destruction, decay, neglect.
   Track collection size and survival probability. [28][29][30][34][35]
8. **Patronage** as the funding mechanism: courts, temples, monasteries, merchants,
   states. Without patronage, advanced knowledge contracts. [5][6][12][13]
9. **Sacred texts** as portable, durable institutions: memorisation, canonisation,
   commentary, ritual reading. Make knowledge survivable without universal
   literacy. [14][15]
10. **Scientific inquiry** as a capability emerging from (inquiry tradition +
    accessible texts + patronage + instruments), not a tech-tree node. [37][38][39][40]
11. **Knowledge loss** tied to (population shock + isolation + skill complexity +
    institutional survival). Complex skills lost first; recovery takes centuries. [53][54][50]
12. **Non-European knowledge technologies** as first-class: quipu, songlines, star
    maps, stick charts, codices. Do not model all knowledge as text. [19][20][21][22][23][24][25][26][27]
13. **Restricted vs public knowledge**: access tiers determine who can act. [5][14][20]
14. **Gender and class skew**: literacy and schooling are uneven; model by
    population segment. [1][2][5]
15. **Truth, record, and telling as distinct views.** Keep all three; myths form
    from the gap between record and telling. Records are biased by patrons. [5][14][34][35]
16. **Knowledge persistence.** A region's scholarly capacity changes slowly; do not
    reset on conquest unless conquerors bring practitioners. [36][53]

### What to simplify

- Use **discrete literacy tiers** per population segment: none / signature / basic /
  full, with transition rates driven by schooling and print.
- Use **institution archetypes** (temple school, monastery, madrasa, guild,
  university, state academy, palace school) with parameters for curriculum, cost,
  access, and output (graduates per year).
- Track **practitioner counts** (or skill levels) per knowledge type per region,
  not individual knowledge.
- Model **libraries** as a count of volumes/records per settlement with a survival
  probability; no need for cataloguing detail.
- Model **sacred texts** as a boolean capability (memorised canon + commentary
  tradition) plus a "literacy of the clergy" variable.
- Model **knowledge loss** as probability of skill loss given (population shock +
  isolation + complexity), weighted by institutional survival, with a per-skill
  minimum practitioner count below which fidelity degrades. [54]
- Model **scientific inquiry** as a 0-1 capability per region with prerequisites,
  not a full research simulation.
- Model **non-textual knowledge** as a separate medium with its own literacy
  (specialist readers) and transmission (elder/initiate chains). [19][23][24][25][26][27]

### What to ignore

- Exact curricula, examination content, or degree requirements; use archetypes.
- Individual scholars and eureka moments; treat as emergent from conditions.
- Modern research universities, peer review, and IP beyond archetypes.
- Precise historical route graphs for text movement; abstract topology plus
  transport speeds.
- Magic (per project vision, a configuration layer, not hard-coded).

### Concrete priors and numbers

- Literacy: <5-15% in most pre-modern societies; Europe 12% (1451-1500) rising
  to 31% (1701-1800); world 12% (1820) -> 82% (2000). Africa 53% (1990). [1][2][3][4]
- Apprenticeship: 3-7 years, usually 7 (medieval Europe); 4-7+ years (West
  Africa); 1-2 apprentices per master (Dutch guilds). [45][46][47][48][49][50][51]
- School entry: age 5 (Egypt); age 13 (Inca nobles); schooling to ~15-17. [5][19]
- University size: 400-5,000 students (medieval Europe); 30,000 (Han academy). [7][8][10][16]
- Library size: 20,000 tablets (Nineveh) to 700,000 scrolls (Alexandria) to
  175M works (Library of Congress). [28][29][30][31][32][33]
- Book production: 8-20 million (to 1500); 150-200 million (16th c.). [1]
- Printing cost: ~7 years' wages to set up a press (see
  [`innovation-and-diffusion.md`](innovation-and-diffusion.md) §2.4, source 29 in
  innovation-and-diffusion-sources.md).
- Chinese keju: ~2M candidates per cycle; 1 in 6,000 success rate. [17][18]
- Knowledge loss recovery: centuries (fired brick ~600 years). [53]
- Complexity gradient: simple skills survive; complex lost first (Tasmania). [54]
- Non-textual knowledge: specialist readers (khipukamayuq, navigators, elders)
  with restricted access. [19][23][24][25][26][27]
- Knowledge persistence: a region's 1000 BCE technology level predicts its level
  today. [36]

## 6. Regional gamut

### Africa

- **Islamic learning**: Al-Azhar (Cairo), Qarawiyyin (Fez), Zaytuna (Tunis),
  and Timbuktu centres (Sankore, Djinguereber, Sidi Yahya) as hubs of Islamic
  scholarship; thousands of manuscripts. Free tuition with stipends. [12][13][15]
- **Ethiopian**: Ge'ez scribal and monastic schools; Christian learning
  tradition distinct from Islamic and European. [15]
- **Apprenticeship**: dominates skill transfer in West Africa (~80% of informal
  economy skills); terms 4-7+ years; child fosterage. [45]
- **Oral traditions**: genealogy, ecology, ritual, and specialist knowledge
  (healing, divination) transmitted by elders; restricted by initiation. [55][56][58]
- **Indigenous knowledge loss**: Vhavenda and others losing oral traditions to
  modernisation and language shift. [58][56]
- **Libraries**: Timbuktu manuscripts; many collections dispersed or lost. [13][15][34][35]

### The Americas

- **Mesoamerica**: Aztec calmecac/telpochcalli; Maya priestly schools
  (hieroglyphs, astronomy); codices as pictorial records read in performance. [19][20][21][22]
- **Andes**: Inca amawtakuna; quipu record-keeping by khipukamayuq specialists;
  acllas (girls) trained in weaving and brewing. [19][20][22]
- **No universities before contact**: knowledge transmitted by priestly and noble
  schools and by family/ayllu. [19][20][21][22]
- **Metallurgy as prestige**: gold, silver, copper, platinum worked; no iron
  smelting; knowledge ornamental, not structural. [35]
- **Post-contact**: European knowledge systems imposed; indigenous knowledge
  suppressed or recorded in European terms. [19][20][21][22]

### Asia

- **China**: scribe class, imperial academy (30,000 students), keju examination
  system (~2M candidates), shuyuan academies, public schools from Song. Literacy
  higher than Europe in medieval period (contested). [16][17][18]
- **India**: gurukula, temple schools, pathshalas; Nalanda, Taxila, Vikramashila;
  Vedic oral transmission with extreme memorisation fidelity; Sanskrit learning. [15][32][33][39]
- **Islamic world**: maktab/madrasa (free, with stipends), Nizamiyya, translation
  movement (Greek/Sanskrit/Pahlavi to Arabic), scientific precursors. [12][13][14][15][37][38][39][40]
- **Japan**: terakoya for commoners [59]; state-led catch-up from 1868 (import,
  educate, procure; see [`innovation-and-diffusion.md`](innovation-and-diffusion.md) §2.6).
- **Korea**: seowon academies; movable type printing (13th c.) before Gutenberg. [16][17][28][30][31]
- **Southeast Asia**: wet/dry rice knowledge; outrigger navigation; node in
  Austronesian expansion. [24][25][26][27]

### Europe

- **Mediterranean**: scribal schools, temple libraries, Alexandria, Roman
  libraries; Greek philosophy and science. [5][6][29][30][37][38]
- **Medieval**: monasteries, cathedral schools, universities (Bologna ~1088,
  Paris ~1150-1170); guilds; literacy 5-15%. [7][8][9][48][50]
- **Early modern**: printing (1450s), Republic of Letters, scientific revolution,
  rising literacy (Netherlands 85% by 18th c.). [1][2][28][29][30][37][38][39][40]
- **Institutions**: guild-regulated apprenticeship; state promotion of education
  for administration and military. [7][9][10][17]

### Oceania

- **Polynesia**: navigators taught young men; star paths, swell patterns, wind
  positions (TNTM 32 winds); stick charts as mnemonic objects; knowledge
  restricted by initiation. [24][25][26][27]
- **Australia**: songlines, star maps, message sticks; elders as custodians;
  restricted knowledge by gender and initiation; no schools in European sense. [23][24]
- **New Guinea**: taro/yam swidden; obsidian trade networks; oral transmission. [23][24][26]
- **Regression in isolation**: Tasmania lost complex technologies over ~8,000
  years; a model for what isolation does to a skill pool. [53][54]

## 7. Suggested finer sub-categories

This note is broad. Suggested splits for deeper notes:

- `literacy-and-schooling.md` - literacy rates, school types, access, gender and
  class skew, state schooling.
- `apprenticeship-and-guilds.md` - tacit knowledge, training systems, guilds vs
  markets, journeyman travel, human capital.
- `universities-and-libraries.md` - institutional history, student flows,
  collection sizes, destruction and survival.
- `religious-learning.md` - sacred texts, memorisation, canonisation, commentary,
  madrasa/yeshiva/gurukula/monastery.
- `scientific-inquiry.md` - experimental method precursors, patronage, translation
  movements, Islamic Golden Age.
- `knowledge-loss-and-regress.md` - destruction, population shock, isolation,
  complexity gradient, recovery.
- `non-textual-knowledge.md` - quipu, songlines, star maps, stick charts, codices,
  oral mnemonics.

The note currently covers all of these in one pass; split out a sub-note when it needs
more depth.