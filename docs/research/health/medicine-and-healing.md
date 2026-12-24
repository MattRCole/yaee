# Medicine and healing

> Research note, not a specification. How people tried to heal across cultures
> and eras: healers, herbalists, surgeons, midwives, priests, hospitals, humoral
> and other medical theories, and what actually worked. Figures tagged
> `(estimate)` or `(contested)` are not direct measurements. Sources are keyed
> in `medicine-and-healing-sources.md`; a bracketed number such as `[12]` refers
> to that entry.

Units: practitioner counts per settlement/region; fees in the source's currency
and year; mortality as deaths per 1,000 or percent; success rates as percent
survival or mortality reduction. Where a figure is a modern reconstruction or
chronicler's claim it is marked.

Companion notes in this category: [`disease-and-mortality.md`](disease-and-mortality.md),
[`nutrition-and-stature.md`](nutrition-and-stature.md),
[`sanitation-and-living-conditions.md`](sanitation-and-living-conditions.md).

## 0. Summary

1. **Medicine rarely changed outcomes before the 19th-20th century.** Healing
   was mainly supportive care, placebo, occasional effective remedies
   (quinine, opium, willow bark), fracture-setting and midwifery; bloodletting
   often harmed. [1][90][91]
2. **Healer types are stratified by society.** Priests, physicians, surgeons,
   barber-surgeons, apothecaries, midwives, herbalists, spirit healers,
   bonesetters and diviners coexist, with different training, status and fees.
   [17][52][64][69]
3. **Medical theory drives practice.** Humoral, Ayurvedic, TCM, Mesopotamian,
   Mesoamerican, African, Andean, Aboriginal, Maori and North American systems
   are complete explanatory systems, not failed germ theory.
   [12][17][23][29][41][52][58][60][116]
4. **Training runs from oral apprenticeship to universities and licensing.**
   Islamic ijaza licensing, bimaristans with clinical teaching, European
   universities and guilds, Chinese imperial bureaux, Japanese and Korean
   licensing. [34][35][63][108][110][111][117][118]
5. **Institutions began as charity and religious care.** Asclepieia, Roman
   valetudinaria, Christian xenodochia and monastic infirmaries, Islamic
   bimaristans, Song anji fang, European subscription hospitals and
   dispensaries. [71][72][73][103][115]
6. **Payment ranged from reciprocity and temple offerings to fee-for-service,
   sliding scales, waqf charity and guild sick funds.** [14][35][99][103][104]
7. **A few interventions demonstrably worked:** trepanation often healed;
   trained midwifery cut maternal mortality; variolation and vaccination
   reduced smallpox; antisepsis, anesthesia and antibiotics transformed
   surgery and childbirth from the 19th century. [1][2][79][80][82][90][95]
8. **Maternal mortality was high:** ~1.2% per birth pre-industrial (lifetime
   ~5-6%, estimate, for married women); trained midwives cut it 20-40%; it
   fell sharply from the 1930s. [77][78][79]
9. **Most efficacy claims are uncertain.** Skeletal evidence, mortality
   statistics and single-source hospital figures are orders of magnitude, not
   precise targets (see the Evidence caveat).

## The problem

A world simulation needs health care to be a consequence of mechanisms, not a
label. Who heals, with what, at what cost, with what result, and how the
knowledge spreads and is paid for, all vary by culture, era, and social rank.
The core quantities are:

- **Healer types** and their availability (shaman, priest, physician, surgeon,
  barber-surgeon, apothecary/herbalist, midwife, bonesetter, diviner, curandero,
  sangoma/nganga, kallawaya, ngangkari, tohunga, medicine person, Kampo/Hanbang
  physician).
- **Medical theory** (humoral, tridosha, yin-yang/qi, supernatural, hot/cold
  balance, spiritual/social causation, harmony/balance) which determines
  diagnosis and treatment.
- **Treatments** (herbs, surgery, bloodletting/purging, diet, hydrotherapy,
  massage, ritual) and their real efficacy.
- **Knowledge transmission** (oral, text, apprenticeship, university, licensing).
- **Institutions** (temples, monasteries, bimaristans, hospitals, dispensaries).
- **Payment/provision** (fee-for-service sliding scales, tax-funded public
  doctors, charity/waqf, guild sick funds, reciprocity).

The single most important fact for a simulation: for almost all of human
history, medicine did almost nothing to change outcomes of serious disease.
Effective interventions (antisepsis, anesthesia, vaccines, antibiotics, safe
surgery, trained midwifery) are 19th-20th century. Before that, healing was
supportive care, occasional genuinely effective remedies (quinine, opium,
willow bark), correct fracture-setting, and a great deal of ritual and harm
(bloodletting often killed). The healer's main social functions were
diagnosis, prognosis, comfort, and legitimization, not cure [1][90][91].

## Master table: healer types

| Healer | Regions/eras | Training | Payment | Typical efficacy |
|--------|--------------|----------|---------|------------------|
| Shaman / medicine man | Prehistory; tribal societies worldwide | Calling, apprenticeship, spirit contact | Gifts, reciprocity, community support | Placebo, comfort, some herbal knowledge; spiritual diagnosis [1][5][6] |
| Priest-healer | Egypt, Greece (Asclepion), Mesopotamia (Gula temple), Mesoamerica | Temple training, texts | Temple offerings, state/charity | Ritual + empirical; temple as health centre [3][7][12][71] |
| Physician (humoral) | Greece/Rome, Islamic world, medieval/early-modern Europe, India (Ayurveda), China (TCM) | Apprenticeship, university, madrasa | Fees sliding by rank; public doctors tax-funded | Diet, regimen, some drugs; bloodletting often harmful [17][18][22] |
| Surgeon | All eras, low status until 19th c. | Apprenticeship | Fees per procedure | Wound care, fractures, amputations (high mortality pre-antisepsis) [64][69][98] |
| Barber-surgeon | Medieval/early-modern Europe | Guild apprenticeship | Fees, cheap | Bleeding, cupping, teeth, minor surgery [69][70] |
| Apothecary/herbalist | All eras | Apprenticeship, family | Fees per remedy | Variable; some genuinely effective plants [1][43][44] |
| Midwife | All eras, all cultures | Apprenticeship, observation | Fees in kind/cash | Birth attendance; trained midwives cut maternal mortality 20-40% [75][76][79] |
| Diviner/sangoma/nganga | Africa | Calling, long apprenticeship (ukuthwasa) | Fees, gifts | Spiritual diagnosis, herbal remedies, community counsel [53][54][57] |
| Curandero/partera/huesero | Mesoamerica and Andes (colonial-present) | Family apprenticeship, calling | Fees, reciprocity | Holistic: herbs, massage, ritual, prayer [41][43][45] |
| Kallawaya | Andes (pre-Inca to present) | Family apprenticeship, itinerant journey | Fees, gifts | Herbal pharmacopoeia, ritual; male itinerant healers [49][50] |
| Ngangkari | Aboriginal Australia | Inherited power, spiritual experience | Reciprocity | Spiritual healing, sucking out foreign objects; bush medicine prepared by community members [58][59] |
| Tohunga | Maori (New Zealand) | Apprenticeship in whare wananga | Reciprocity, gifts | Spiritual (mate atua) and herbal (rongoa) [60][61] |
| Medicine person | Indigenous North America | Initiation or apprenticeship | Reciprocity, gifts | Holistic (body/mind/spirit); herbs, ceremony, prayer [116] |
| Kampo physician | Japan (6th c. CE-present) | Apprenticeship, licensed (Meiji) | Fees; state licensing | Herbal formulas, acupuncture, moxibustion [117] |
| Hanbang physician | Korea (3rd c. BCE-present) | Apprenticeship, licensed | Fees | Acupuncture, moxibustion, herbal formulas [118] |

## Mechanisms

### 1. Medical theories

Medical theory determines what a healer thinks is wrong and therefore what they do.
Most pre-modern theories are holistic and balance-based; none map onto
germ theory.

- **Humoral (Greece/Rome/Islamic/Europe):** health is balance of four fluids
  (blood, phlegm, yellow bile, black bile) with qualities hot/cold/wet/dry,
  tied to four elements, seasons, and temperaments. Disease is excess/deficit;
  treatment restores balance by bleeding, purging, vomiting, diet, regimen.
  Originated with Hippocrates (5th c. BCE, *Nature of Man*, Polybus), codified
  by Galen (2nd c. CE), transmitted to Islamic medicine (9th c.) and back to
  medieval/Renaissance Europe; dominant until the 19th c. [17][18][19][20][21][22].
- **Ayurvedic (India):** health is balance of three doshas (vata, pitta, kapha)
  derived from five elements; treatment by diet, herbs, panchakarma (five
  purifications), and surgery. Origin in Atharvaveda (2nd millennium BCE);
  systematized in Charaka-samhita and Sushruta-samhita (golden age 800 BCE-1000 CE)
  [23][24][26].
- **Chinese (TCM):** health is balance of yin/yang and free flow of qi through
  meridians; disease is blockage/imbalance. Treatment by acupuncture, moxibustion,
  herbal formulas, diet, qigong. Framework in Huangdi neijing (compiled Warring
  States-Han, 2nd-1st c. BCE); acupuncture needling evidenced from Han dynasty
  (2nd c. BCE) [29][30][33].
- **Mesopotamian:** disease caused by gods, demons, ghosts, or sorcery; diagnosis
  by divination (hepatoscopy, astrology). Two healer types: asu (empirical,
  herbs/surgery) and asipu (incantation/ritual). Both accept supernatural
  causation; the asu is not "more modern" [12][13][14].
- **Mesoamerican:** hot/cold balance and spiritual causes (soul loss, wind spirits,
  evil eye); treatment by herbs, temazcal (steam bath), massage, ritual, prayers
  to saints/spirits [41][42][43][45].
- **African:** illness is social/spiritual: witchcraft, ancestral displeasure,
  taboo violation; physical symptoms are the visible part. Diagnosis by divination;
  treatment removes spiritual cause and uses herbs [52][54][55].
- **Andean:** illness from spiritual imbalance, sorcery, or natural causes;
  treatment combines herbal pharmacopoeia (coca, etc.) with ritual sacrifice
  [46][47][48][50][51].
- **Aboriginal Australian:** illness from soul loss, spirit intrusion, sorcery,
  taboo violation; ngangkari suck out foreign objects; bush medicine for physical
  symptoms [58][59].
- **Maori:** mate atua (spiritual) treated by tohunga with karakia; physical
  illnesses treated with rongoa (herbs, massage, bloodletting) [60][61].
- **Indigenous North American:** illness from imbalance among body, mind, spirit,
  and community; healing by ceremony, herbs (including the four sacred medicines
  tobacco, cedar, sage, sweetgrass), prayer, and extraction of offending
  substances [116].
- **Japanese (Kampo):** derived from TCM via Korea/China (6th-10th c. CE); later
  split into Gosei (later-developments) and Koho (classical-formula) schools;
  simplified theory, small set of formulas, emphasis on physical examination and
  local plants [117].
- **Korean (Hanbang):** derived from TCM (introduced 6th c. CE); developed
  Hyangyak (domestic herbs) and independent traditions (Donguibogam 1613;
  Sasang constitutional medicine, 19th c.) [118].

Key point: these theories are not "wrong guesses at germ theory"; they are
complete explanatory systems that determined practice and were internally
consistent. A simulation should model theory as a belief system that drives
treatment choice and cost, not as a hidden correctness score.

### 2. Who heals

Healing labour is divided and stratified in most complex societies.

- **Prehistoric:** shamans/medicine men and women (women likely administered
  herbal remedies in family settings); healers diagnosed via spirit contact and
  used herbs, wound care, bone-setting, midwifery, and trepanation [1][2][4][5][6].
- **Egypt:** three healer titles: swnw (physician, external injuries), xrp srqt
  (scorpion/snake specialist), wab sxmt (priest of Sekhmet, ailments with no
  visible cause). All used diagnosis, prescription, and incantation from the same
  texts (Ebers papyrus refers to all three). Healers trained in the Per-Ankh
  (House of Life). Physicians could be male or female; shamans in pre-dynastic
  Egypt evolved into Sem priests; priests of Sekhmet checked sanitation. Imhotep
  (c. 2600 BCE) was deified as healing god only ~2000+ years after death; no
  evidence he was a physician [3][7][8][9][10][11].
- **Mesopotamia:** asu (empirical, herbs/surgery) and asipu (ritual/divination),
  trained in Gula temple schools; Isin was a training centre. Scurlock reads the
  asipu as diagnostician and the asu as compounder of drugs. No private practice
  in principle; kings had court physicians. Hammurabi's code (c. 1750 BCE) set
  fees by patient rank [12][13][14].
- **Greece/Rome:** Hippocratic physicians (dietetics, prognosis); public doctors
  funded by communities; Asclepion temples offered dream-healing (incubation).
  Roman military valetudinaria; physicians were often Greek slaves/freedmen;
  high fees; some "silverless" charitable physicians [19][20][21][99].
- **India:** vaidya (Ayurvedic physician) trained by guru-shishya (hereditary or
  apprenticeship); court physicians (rajvaidya); surgical specialists; medical
  education included dissection and practice on fruits/animals; an oath akin to
  the Hippocratic. Sushruta Samhita (6th c. BCE, Benares) describes surgery,
  ENT, general medicine, pediatrics, and toxicology [24][25][26][27][28].
- **China:** physicians trained by apprenticeship and family; imperial medical
  bureau; acupuncture specialists; pulse diagnosis; pharmacopeia. Acupuncture
  excluded from Imperial Medical Institute 1822, outlawed 1929, revived 1949
  [29][30][31][32][33].
- **Islamic world:** physicians licensed (ijaza) and examined; bimaristans as
  teaching hospitals; master-apprentice (3+ years) and madrasa (10+ students)
  models; clinical instruction in hospitals from early dates; training also had
  Sasanian (Jundi-Shapur) roots; Rufaida al-Aslamia ran the first mobile unit
  [34][35][36][37][108][110][111].
- **Medieval Europe:** hierarchy: university physicians (Latin, theory) > surgeons
  > barber-surgeons > apothecaries > empirics/midwives. After 1215 (Fourth
  Lateran Council) clergy barred from blood-shedding surgery, so barber-surgeons
  took over [63][64][65][70].
- **Mesoamerica:** ticitl (physician), tlamatlquiticitl (midwife), huesero
  (bonesetter), hierbero (herbalist), curandero (holistic healer), papiani-
  panamacani (market pharmacy attendants), plus viboreros (snake-bite
  specialists), rezanderos, sobadores, ensalmadores, and sabios/shamans. Aztec
  markets had "pharmacies" selling prepared syrups, ointments, antidotes
  [41][42][43][44][45].
- **Andes:** hampicamayoc (official in charge of medicines, priest-magician-
  doctor for nobility) and soncoyoc/ccamascas/sirkaks/sangradors (common
  healers); Kallawaya itinerant male herbalists with a secret family language
  (Machaj Juyai) [47][48][49].
- **Africa:** diviner-diagnosticians (nganga/sangoma), herbalists (inyanga),
  midwives, bonesetters, circumcisers, faith healers; Akan distinguish priests,
  herbalists, bonesetters, birth attendants; Yoruba distinguish Ifa priests
  (babalawo) and herbalists (onisegun); Zulu sangoma trained in communal
  history and mythology; malopo healing rituals [52][53][54][55][56][57].
- **Aboriginal Australia:** ngangkari (healers with inherited mapanpa spirit)
  diagnose by spirit, suck out foreign objects (yarda), use massage and singing;
  no herbal medicine in their own practice; bush medicine prepared by community
  members [58][59].
- **Maori:** tohunga (priest-healer) for spiritual illness; mirimiri (massage),
  rongoa (herbal) for physical illness [60][61].
- **Polynesia (Society Islands):** healers using 67 plant species for 69
  disorders; rituals, massage, bee venom therapy; ~200 medicinal plants in
  French Polynesia [62].
- **Indigenous North America:** medicine men and women, often called by
  initiation or apprenticeship; carry medicine bundles of feathers, stones,
  pollen, and plants; perform extraction (physical or symbolic), ceremony,
  prayer; address body, mind, spirit, and community balance [116].
- **Japan (Kampo):** court physicians and monks imported TCM (6th-10th c. CE);
  Ishinpo (984 CE, 30 volumes) preserved Chinese texts; Gosei and Koho schools
  (Edo period); licensing under Meiji (1883 national exam) [117].
- **Korea (Hanbang):** introduced from China (6th c. CE); Hyangyak (domestic
  herbs) movement; Donguibogam (Heo Jun, 1613); Sasang constitutional medicine
  (Yi Je-ma, 19th c.); licensed physicians from 1952 [118].

### 3. Treatments

- **Herbal medicine:** the most universal treatment. Efficacy varies: some plants
  have real pharmacological activity (willow bark/salicylates, cinchona/quinine
  for malaria, opium/papaverine for pain, foxglove/digoxin for heart, artemisia
  for malaria, coca for altitude/pain, ephedra). Most herbal remedies are inert
  or mildly active; dosing unstandardized [1][43][44][46][50][51].
- **Surgery:** trepanation (Neolithic-present, ~1500 prehistoric examples, many
  healed, survival substantial) [1][2][6]; cataract couching (India, described
  by Sushruta) [24][25][28]; rhinoplasty, skin grafting, anal fistula
  (ksarasutra), amputation, fracture setting, caesarean (rare, usually fatal to
  mother until 19th c.) [24][25][27][28]; Inca neurosurgery/trephination [47];
  Sushruta described 121 instruments and operations including fistula,
  tonsillectomy, amputation, cataract couching, trephination, and eye surgery
  [25].
- **Bloodletting/purging:** dominant in humoral medicine (bleeding, cupping,
  leeches, vomiting, enemas). Mostly harmful or neutral; occasionally useful
  (e.g., reducing fluid overload) but generally weakened patients [17][21][64].
- **Dietetics/regimen:** central to Hippocratic and Ayurvedic medicine; some
  value (nutrition, rest) [18][26].
- **Hydrotherapy:** temazcal (Mesoamerica), Roman baths, Islamic hammams;
  cleansing, comfort, some infection control [42][43].
- **Massage/manipulation:** bonesetting, Maori mirimiri, Chinese tuina, Ayurvedic
  abhyanga [26][60][61].
- **Ritual/spiritual:** incantation, prayer, sacrifice, dream healing
  (Asclepion incubation), exorcism, divination. Placebo and social support
  effects; no direct biological efficacy [7][12][71].
- **Mental illness:** in most pre-modern cultures attributed to spirit intrusion,
  soul loss, witchcraft, or taboo violation; treated by shamans/priests with
  ritual, exorcism, and sometimes trepanation (for headache/epilepsy in
  prehistory); asylums and institutional care appear only late (Islamic
  bimaristans had mental wards; European asylums 18th c.) [1][6][38][64].

### 4. What actually worked (evidence)

- **Trepanation:** ~1500 prehistoric examples; many show bone healing, indicating
  survival; performed for trauma, headache, epilepsy, ritual [1][2][6].
- **Trained midwifery:** doubling trained midwives in 19th-c. Sweden reduced
  maternal mortality 20-40% and increased midwife-assisted home births 20%;
  non-infectious maternal mortality fell by two-thirds 1861-1894 [77][79].
- **Maternal mortality:** ~1.2% per birth in pre-industrial England (lifetime
  risk ~5-6% (estimate) for married women); fell sharply from the 1930s with
  antibiotics, transfusion, and hospital obstetrics [78]. For the wider
  European MMR priors see `disease-and-mortality.md` §5.
- **Variolation (smallpox):** intentional infection with mild smallpox gave
  much lower mortality than natural infection (natural smallpox killed up to
  half; variolation mortality far lower). Practiced in China (nasal insufflation,
  16th c. written; possibly 200 BCE), India, Africa, Ottoman Empire, then Europe
  (1721) [82][83][84][85][86][87][88][89].
- **Vaccination (Jenner, 1796):** cowpox protected against smallpox; replaced
  variolation; smallpox eradicated 1980 [82][83].
- **Semmelweis (1847):** handwashing with chlorinated lime in maternity wards
  dramatically reduced puerperal fever [90][91].
- **Lister (1865):** carbolic acid antisepsis reduced surgical mortality from
  47% to 15% in three years [90][91].
- **Anesthesia (1846):** ether/chloroform (Crawford Long used ether 1842 but
  published 1849; Simpson discovered chloroform; Queen Victoria used it) made
  surgery survivable by eliminating shock/pain; expanded surgical domain
  [95][96][97][98].
- **Antibiotics (20th c.):** transformed infection outcomes; maternal mortality
  fell 71% 1939-1948 in US partly due to antibiotics [80].
- **Bloodletting:** RCP Museum notes Galenic medicine persisted to industrial
  era; bloodletting was the most common medieval treatment but generally
  harmful; Lister's era saw the shift [21][22][64].

What did NOT work: most humoral treatments, bloodletting for most conditions,
miasma-based public health (partially useful sanitation but wrong theory),
astrological timing, charms/amulets (placebo only). Simulation should not
grant pre-modern medicine large efficacy.

### 5. Knowledge transmission

- **Oral/family:** shamanic, herbal, midwifery knowledge passed by word of
  mouth and apprenticeship; women as family healers [1][2][4][6].
- **Texts:** Egyptian papyri (Ebers: ~900 prescriptions, 80 conditions, 1550 BCE;
  108 columns; remedies as suppositories, ointments, pills, bandages, enemas;
  healers as doctors/priests/magicians; twelve medical papyri dated 1820 BCE-250 CE)
  [10][11]; Mesopotamian clay tablets (Diagnostic Handbook, Sakikkū, 40 tablets)
  [15][16]; Ayurvedic samhitas [23][24][28]; Huangdi neijing (compiled
  221 BCE-220 CE; Ling Shu 475-200 BCE, nine needles, 349 acupoints; Mawangdui
  texts 168 BCE describe meridians and bloodletting/cautery but no needling;
  Zhen Jiu Jia Yi Jing 265-316 CE; Song bronze man 354 acupoints; Ming 365)
  [29][30][31][32][33]; Avicenna's Canon [34][36][113].
- **Apprenticeship/guru-shishya:** India (guru to shishya, practice on
  vegetables/animals, dissection) [24][26]; Islamic master-apprentice (3+ years)
  [110]; European guild apprenticeship; Islamic madrasa (10+ students, multiple
  teachers) [110].
- **Universities:** Salerno and Montpellier (11th-12th c., Arabic-speaking
  teachers, Arabic language of instruction) [113]; Bologna, Paris, Padua;
  medicine subordinate to philosophy at Paris. Islamic madrasas (from 13th c.,
  not very widespread) and bimaristan clinical instruction (earlier than Europe's
  16th c.) [108][111][112].
- **Licensing:** Islamic ijaza (medical license) from 9th-10th c. (al-Qarawiyyin)
  [109]; European licentia; Hammurabi's code implies regulated practice [14];
  Meiji Japan national exam (1883); Korea licensed physicians from 1952 [117][118].
- **Translation movement:** 12th-13th c. Toledo/Montpellier translated Arabic
  (Avicenna, al-Razi, al-Zahrawi) into Latin; Avicenna's Canon was a European
  textbook until 16th-17th c.; translation ceased ~1300, resumed 1480; Islamic
  institutions included teaching hospitals, observatories, libraries, and waqf
  endowments [34][36][108][113].
- **Clinical instruction:** bimaristans taught at bedside from early dates;
  Europe adopted clinical teaching only 16th c. [111][114].

### 6. Institutions: hospitals and healing sites

- **Asclepieia (Greece):** temples offering dream-healing (incubation), rest,
  ritual purification; not hospitals in modern sense; Memphis Asclepieion famous
  for cures [7][71].
- **Valetudinaria (Rome):** military hospitals in forts (first at Carnuntum,
  1st c. CE; Vindonissa also 1st c. CE), symmetrical wards; later also for
  civilians/slaves; Mesopotamian royal physicians' nursing homes preceded them
  [71][72][74].
- **Xenodochia (Byzantine/Christian):** 4th c. onward; sheltered travellers,
  poor, sick; types: xenodochium (Antioch 350s), ptochotrophium, nosochomium,
  etc.; urban phenomenon; Kayseri (370s), Ostia (late 4th c.), bishops'
  hospitals (6th c.), Arles/Merida among oldest [71][72][73].
- **Monastic infirmaries (medieval Europe):** cared for monks and sometimes
  outsiders; herb gardens; bloodletting and diet for humoral balance; clergy
  barred from bloody surgery after 1215; only 5 trephination and 2 amputation
  cases at medieval English infirmaries, performed by laymen (bonesetters/
  barber-surgeons), with sacrament before operation [63][65][66][67][68].
- **Bimaristans (Islamic):** from 8th-9th c. (Baghdad under Harun al-Rashid;
  Sasanian/Jundi-Shapur roots; Prophet's tent at Battle of the Ditch as first
  mobile unit); free care regardless of religion/wealth; separate wards by sex
  and disease; pharmacies (khizanat al-sharab), lecture halls, libraries;
  licensed physicians; mobile units for armies/pilgrims; Al-Adhudi (Baghdad,
  982) had 25 doctors; one renovated hospital had 28 doctors and 3 pharmacists;
  departments (internal, ophthalmology, surgery, splinting); chief of physicians;
  Al-Mansuri (Cairo, founded 1284; 8,000 beds reported in the 15th century);
  bimaristans served as medical
  schools for residents and students with basic sciences and clinical training
  [35][36][37][38][39][40][114].
- **Chinese state hospitals:** Song dynasty (960-1279) free hospitals (anji fang)
  for sick poor in major cities, with separate wards by severity, free medicine;
  state funding ceased by late Ming (c. 1500-1644), private charity took over
  [115].
- **European hospitals:** 750 hospitals in Britain by 15th c.; subscription/
  voluntary model; guild sick funds (insurance for members/families) and Friendly
  Societies; dispensaries (18th c.) lower-cost outpatient care [103][104].
- **Lying-in hospitals:** from c. 1740 in Britain for childbirth; puerperal
  fever was a major killer until antisepsis [77][81].

### 7. Payment and provision

- **Mesopotamia (Hammurabi, c. 1750 BCE):** fee schedule by patient rank:
  surgeon 10 shekels silver for awelum, 5 for freeman, 2 for slave (paid by
  owner); physician 5/3/2 shekels; veterinary 30 grains. Sliding scale by
  ability to pay [14][100].
- **Greece/Rome:** private fee-for-service; community-funded public doctors
  (Democedes); military physicians paid from public funds; Roman physicians
  charged high fees (240 drachma = 6-12 months labourer income); charitable
  "silverless" physicians; guilds/collegia pooled resources [99][102].
- **Islamic:** bimaristans free (waqf endowments); physicians well-paid and
  licensed; mobile units for pilgrims/soldiers [35][36][38].
- **Medieval Europe:** monastic charity; subscription hospitals; guild sick
  funds (insurance for members/families); municipal hospitals; dispensaries
  [63][103][104].
- **Early modern:** medical marketplace commercialized (1650-1800 Netherlands);
  annual contracts (concierge-style, e.g., 15 guineas/year) for wealthy;
  individual fees; payment in kind (tea, muslin); unpaid debts (Miss Rhea);
  rising medical consumption across Europe 16th-19th c. [101][105][106][107].
- **Traditional societies:** reciprocity, gifts, community support; healers
  accessible locally; no cash fees [53][54][58].
- **Song China:** state-funded free hospitals for poor; ceased by Ming [115].

### 8. Pharmacy and materia medica

- **Monastic herb gardens** (medieval Europe) supplied infirmaries; apothecaries
  compounded medicines; university physicians prescribed, apothecaries prepared
  [63][68][70].
- **Islamic pharmacies (khizanat al-sharab)** in bimaristans; the word "syrup"
  derives from Arabic; pharmacists licensed [37][38].
- **Aztec market pharmacies** (papiani-panamacani) sold prepared syrups,
  ointments, antidotes (tobacco + maguey for venom); cacaloxochitl for stress
  [44].
- **Song China** operated public pharmacies (huimin ju) dispensing cheap or free
  medicine; later notorious for corruption and fake drugs [115].
- **Kallawaya** pharmacopoeia: ~980 species, one of the richest known; secret
  language (Machaj Juyai) encodes recipes [49].

## Slice through the ages

### Prehistory (before writing, to ~3000 BCE)
- Shamans/medicine people; women as family herbalists; oral knowledge.
- Trepanation from Mesolithic (Vasilyevka II, Ukraine, ~7300-6220 BCE); ~1500
  prehistoric examples; many healed [1][2].
- Herbal remedies by trial and error; wound care, bone-setting, midwifery [4][6].
- Stone/bone/bamboo needles in China (Neolithic); acupuncture not before mid-2nd c. BCE [33].
- No hospitals; healing in community settings; reciprocity payment.

### Ancient (c. 3000 BCE - 500 CE)
- Egypt, Mesopotamia, Greece, Rome, India, China, Mesoamerica, Andes, Africa,
  indigenous North America, Korea (stone/bone needles).
- Priest-physicians, temples; first written medical texts (papyri, tablets).
- Humoral theory (Greece) from 5th c. BCE; Ayurveda from ~600 BCE; TCM framework
  Han era.
- Public doctors (Greece); military hospitals (Rome); Asclepion temples.
- Hammurabi fee schedules; high physician fees in Rome.
- Kampo not yet (6th c. CE); Hanbang roots (3000 BCE stone needles).

### Medieval (c. 500-1450 CE)
- Islamic medicine golden age: Avicenna, al-Razi, al-Zahrawi; bimaristans;
  clinical instruction; licensing.
- European monastic medicine; universities from 11th-12th c.; barber-surgeons
  after 1215; humoral theory dominant.
- Mesoamerican/African/Andean/Aboriginal/Maori/North American traditions
  continue.
- Hospitals: xenodochia, monastic infirmaries, bimaristans, Song free hospitals
  (anji fang).
- Kampo imported to Japan (6th-10th c.); Ishinpo (984).
- Korean Hyangyak movement; Tonguibogam (1613) later.

### Early modern (c. 1450-1800)
- Printing spreads medical texts; vernacular translations.
- Anatomical revolution (Vesalius 1543, Harvey 1628) challenges humoral theory
  but practice lags.
- Paracelsus/chemical medicine; colonial medicine; variolation spreads
  (18th c.).
- Medical marketplace commercializes; rising consumption.
- Traditional medicine persists and adapts (curanderismo, Kampo, Hanbang, etc.).
- Song public hospitals cease; private charity.

### Modern (c. 1800-present)
- Germ theory [92][93][94] (Pasteur/Koch, 1860s-1880s); antisepsis (Lister 1865)
  [90][91]; anesthesia (1846) [95][96][97][98]; vaccines (Jenner 1796, then
  many) [82][83]; antibiotics (20th c.) [80].
- Professionalization: medical schools, licensing, public health, hospitals.
- Traditional medicine integrated or marginalized; revived in places (Kampo
  licensed again, Hanbang licensed 1952).
- Maternal mortality falls sharply from 1930s.

## Regional gamut

| Region | Key features |
|--------|--------------|
| **Egypt** | swnw/xrp srqt/wab sxmt; House of Life; papyri; magic + empirical; Imhotep deified; Memphis Asclepieion |
| **Mesopotamia** | asu/asipu; Gula temple schools; Hammurabi fees; divination; nursing homes |
| **Greece/Rome** | Humoral; public doctors; Asclepion; valetudinaria; high fees; wine as antiseptic |
| **India** | Ayurveda; tridosha; Sushruta surgery (121 instruments); guru-shishya; oath |
| **China** | TCM; yin-yang/qi; Huangdi neijing; acupuncture (349-365 acupoints); pulse diagnosis; imperial bureau; Song hospitals |
| **Islamic world** | Avicenna/al-Razi/al-Zahrawi; bimaristans; licensing; clinical teaching; free care; 8,000 beds |
| **Medieval Europe** | Monastic; universities; barber-surgeons; humoral; subscription hospitals |
| **Mesoamerica** | Curanderos/parteras/hueseros; temazcal; hot/cold; market pharmacies; antivenom |
| **Andes** | Hampicamayoc; Kallawaya (980 species); coca; ritual + herbal |
| **Africa** | Nganga/sangoma; divination; herbalists; midwives; bonesetters; community-based |
| **Aboriginal Australia** | Ngangkari; bush medicine (community); soul loss/spirit intrusion; reciprocity |
| **Maori/Polynesia** | Tohunga; rongoa; karakia; herbal massage; 67 plants/69 disorders |
| **Indigenous North America** | Medicine people; medicine bundles; four sacred medicines; ceremony; holistic balance |
| **Japan (Kampo)** | TCM-derived; Ishinpo (984); Gosei/Koho schools; Meiji licensing (1883) |
| **Korea (Hanbang)** | TCM-derived; Hyangyak; Donguibogam (1613); Sasang (19th c.); licensed (1952) |
| **Southeast Asia** | Blends Ayurvedic, Chinese, indigenous herbal traditions; jamu, Thai massage |

## What matters for a simulation

### Mechanisms worth modeling
1. **Healer availability by settlement size and culture:** at least one healer type
   per community; larger settlements have specialists (physicians, surgeons,
   apothecaries). Rural areas rely on midwives, herbalists, bonesetters.
2. **Medical theory as belief system:** drives treatment choice (bleeding vs herbs
   vs ritual) and cost; not a correctness score. Each culture has a default theory.
3. **Treatment efficacy tiers:** supportive care + placebo (most pre-modern);
   genuinely effective remedies (quinine, opium, willow, fracture-setting,
   trained midwifery); harmful (bloodletting in many cases). Model as
   probability of recovery/harm by condition and treatment.
4. **Maternal mortality and midwifery:** ~1.2% per birth baseline; trained
   midwives reduce 20-40%; antibiotics/transfusion from 1930s reduce sharply.
   Track women 15-49 and births.
5. **Surgical mortality:** pre-antisepsis 15-47% for major operations; drops
   dramatically 1865+; anesthesia 1846 enables more surgery.
6. **Variolation/vaccination:** reduces smallpox mortality; requires knowledge
   transfer and acceptance.
7. **Knowledge transmission:** oral (slow, localized), text (requires literacy/
   scribes), apprenticeship, university/madrasa, licensing. Determines which
   healer types exist where.
8. **Institutional care:** hospitals/clinics as settlement features; capacity
   and cost; free (charity/waqf/state) vs fee.
9. **Payment/provision:** fee-for-service sliding by rank; public doctors;
   charity; guild insurance; reciprocity. Determines access by social class.
10. **Disease burden integration:** connect to demography note (mortality,
    infant/child mortality, life expectancy, urban penalty).
11. **Mental illness and disability:** spiritual/social causation; ritual treatment;
    asylums only late; disability as consequence of disease/injury with care costs.
12. **Pharmacy as settlement feature:** apothecary/herbalist, public pharmacy,
    market pharmacy; supply and cost of remedies.

### What to simplify
- Use **a few healer archetypes** per culture (physician, surgeon, midwife,
  herbalist, spiritual healer) rather than full historical taxonomies.
- Use **efficacy as a multiplier** on recovery probability by era/theory, not
  individual drug mechanisms.
- Use **maternal mortality** as a single rate modified by midwife presence and
  era.
- Use **surgical mortality** as a single rate modified by antisepsis/anesthesia
  availability.
- Model **hospitals** as settlement features with capacity and cost tier.

### What to ignore
- Exact pharmacology of individual herbs; use "effective/ineffective/harmful"
  categories.
- Detailed anatomical knowledge or surgical technique.
- Modern medicine beyond antibiotics/vaccines if simulation stops earlier.
- Individual malpractice litigation (use as cost modifier).
- Precise historical fee tariffs; use era/culture-level cost tiers.

### Concrete numbers / priors
- Trepanation: ~1500 prehistoric examples; many healed (survival substantial)
  [1][2].
- Maternal mortality: ~1.2% per birth pre-industrial (lifetime ~5-6% married
  women (estimate)); trained midwives reduce 20-40%; sharp fall from 1930s
  [77][78][79].
- Lister antisepsis: surgical mortality 47% -> 15% in 3 years [90].
- Variolation: natural smallpox mortality up to ~50%; variolation far lower
  [82][83].
- Hammurabi fees: surgeon 10/5/2 shekels by rank; physician 5/3/2 [100].
- Roman physician debt: 240 drachma = 6-12 months labourer income [102].
- Bimaristan Al-Mansuri: 8,000 beds; Al-Adhudi: 25 doctors [37][38].
- British hospitals: 750 by 15th c. [103].
- Sushruta: 121 instruments described [25].
- Ebers papyrus: ~900 prescriptions, 80 conditions [10].
- Mesopotamian Diagnostic Handbook: 40 tablets [16].
- Polynesia: 67 plant species for 69 disorders; ~200 medicinal plants [62].
- Midwife training in 19th-c. Sweden: 6-12 months [79].
- TCM acupoints: 349 (Han), 354 (Song bronze man), 365 (Ming) [33].
- Kallawaya pharmacopoeia: ~980 species [49].
- Song public hospitals (anji fang) free for poor [115].
- Early modern annual contract: 15 guineas/year (Shippen, Philadelphia) [101].
- Bamburgh dispensary first-year cost: £134 [104].

### Evidence caveat
Most efficacy claims for pre-modern medicine are inferred from skeletal
evidence (trepanation healing), mortality statistics (midwifery, antisepsis),
or textual claims. Chronicler accounts (e.g., "Imhotep cured 200 conditions")
are hagiography. Herbal efficacy is mostly unverified; only a handful of
plants have confirmed pharmacological activity. Hospital bed counts and
practitioner numbers come from single sources and may be exceptional. Treat
all as priors and orders of magnitude.

## Suggested finer sub-categories

This note spans prehistory to the modern era and several distinct mechanisms.
If split, natural seams are:

- **medical-theories** (humoral, Ayurvedic, TCM, Mesopotamian, Mesoamerican,
  African, Andean, North American, Kampo, Hanbang; theory as belief system).
- **healers-and-practitioners** (shamans, physicians, surgeons, midwives,
  herbalists, diviners, curanderos, Kallawaya, sangomas, ngangkari, medicine
  people, Kampo/Hanbang physicians).
- **treatments-and-efficacy** (herbs, surgery, bloodletting, midwifery,
  variolation, antisepsis, anesthesia, antibiotics; what actually worked).
- **hospitals-and-institutions** (Asclepieia, valetudinaria, xenodochia,
  monasteries, bimaristans, dispensaries, Song anji fang).
- **medical-knowledge-transmission** (oral, texts, apprenticeship,
  universities, licensing, translation).
- **payment-and-provision** (fees, public doctors, charity, waqf, guilds).

Each could carry its own source list and numbers.