# Language, ethnicity, and identity

> Research note, not a specification. How languages split and spread, how elites, religions and states spread them, how ethnic identity is formed and changes, how naming works, and how identity shapes cooperation and conflict. Figures tagged `(estimate)` or `(contested)` are not direct measurements; conversions are the author's arithmetic. Sources are keyed `[1]`-`[37]` in the companion `language-and-ethnicity-sources.md`.

Units: language = a mutually intelligible (or politically recognized) speech variety; dialect = a regional/social variety of a language; family = languages sharing a common ancestor; speaker counts are native (L1) unless noted; % = percent. Tags `[n]` refer to the numbered, annotated source list.

## 0. Summary

1. **There are about 7,160 living languages**, but ~45% of the world's population speaks one of the top 20 as a first language, and half of all languages are spoken by fewer than ~10,000 people each. `[1]`
2. **Languages split by divergence, not by decree.** When communities stop talking, sound changes accumulate; after ~1,000-2,000 years the varieties are usually no longer mutually intelligible. The comparative method reconstructs the ancestor. `[6]`, `[30]`
3. **Language families are huge and skewed.** Niger-Congo has ~1,537 living languages (most languages, mostly small), Indo-European has ~446 languages but ~3.4 billion native speakers (~42% of humanity). The six largest families in §4.2 hold ~64% of Ethnologue's ~7,160 living languages, and the five largest families by speakers hold ~83% of the world's population. `[1]`, `[2]`, `[5]`
4. **Contact changes languages more than isolation does.** Borrowing, code-switching, and pidginization are normal; English is ~29% French and ~29% Latin by dictionary headwords, but its core function words remain Germanic even though ~half of the 1,000 most frequent words are French/Latin. `[9]`, `[10]`
5. **Elites spread languages; masses follow.** The "elite dominance" pattern (a small conquering or ruling group imposes its language) explains most large language spreads (Latin, Arabic, Spanish, English, Russian) better than mass migration. `[11]`, `[25]`, `[31]`
6. **Lingua francas are contact tools, not mother tongues.** They arise where many languages meet (trade, empire, army, religion); some become native (Swahili, Malay), most fade (Sabir). They reduce friction but rarely replace local languages fully. `[11]`, `[12]`, `[13]`
7. **Language death is real but slower than the slogan.** Documented extinctions run ~4-9 per year (not "one every two weeks"); ~40% of languages are endangered, and models project ~1,500 losses by 2100 if nothing changes. `[3]`, `[4]`
8. **Language shift follows power, not merit.** A language dies when its speakers stop transmitting it to children, usually because another language offers jobs, status, or safety; education and urbanization are the strongest predictors. `[25]`, `[26]`
9. **Ethnicity is constructed, not inherited.** Groups form around shared markers (language, religion, origin myth, territory) and harden against outsiders; boundaries persist even when contents change (Fredrik Barth). `[15]`, `[16]`, `[34]`, `[35]`
10. **Ethnic identity is situational.** The same person can be "a Hausa" in one context and "a Nigerian" in another; identity salience rises with contact and threat. `[16]`, `[17]`, `[34]`
11. **Assimilation is asymmetric and generational.** Immigrant/minority groups usually adopt the dominant language and customs over 2-4 generations; complete assimilation is common for language but rare for visible markers. `[20]`, `[21]`
12. **Naming systems encode kinship and values.** Patronymics, clan names, teknonymy, and birth-order names are the common patterns; name order (family-first vs given-first) signals collectivism vs individualism. `[22]`, `[23]`, `[24]`
13. **Shared identity raises cooperation.** Ingroup members cooperate ~d = 0.32 more than outgroup members in experiments; ingroup favoritism (not outgroup hatred) is the main driver. `[36]`, `[19]`
14. **Stereotypes track social structure.** Groups seen as competitors are stereotyped cold; groups seen as high-status are stereotyped competent; warmth and competence predict distinct behaviors (help/harm). `[19]`, `[33]`
15. **Modern standard languages are recent.** Hereditary surnames, mass literacy, and one-language-one-state ideology are mostly last ~500-1,000 years old; most of human history was more multilingual and less standardized than the nation-state model assumes. `[20]`, `[24]`, `[29]`, `[34]`
16. **Language and ethnicity are processes, not labels.** A world simulation needs mechanisms (splitting, spreading, shifting, boundary-making), not a "culture" field. `[16]`, `[34]`, `[35]`

## 1. The problem

A world simulation that gives every population a single "culture" or "language" label misses how humans actually divide themselves. Language and ethnicity are not static attributes; they are processes: languages split, merge, borrow, die, and are imposed; ethnic groups form, dissolve, and re-form around shifting boundaries. A GM asking "who lives here, what do they speak, why do they hate each other" needs mechanisms, not labels. `[16]`, `[34]`, `[35]`

The simulation question is not "what language does this region speak" but "which varieties exist, how mutually intelligible are they, who can talk to whom, what identity markers are salient, and how does that shape trade, war, and trust." This note gives the mechanisms and numbers; the sources give provenance and caveats. `[1]`

For a multi-scale simulation (see the project vision), language and identity are a coarse-level property that must refine cleanly: a coarse "this region speaks Language X" must not become absurd when a town is viewed finely. Treat the coarse value as an estimate of a cluster of varieties, not a prediction of the fine state, and let refinement add dialects and speakers rather than reverse verdicts.

## 2. Mechanisms

### 2.1 How a language splits

A language is a population's shared habit of sound and grammar. When two communities stop talking to each other, their speech drifts independently. `[6]`

- **Sound change is regular.** A change applies to all words meeting a condition (e.g. all /p/ between vowels becomes /b/), which is why linguists can reconstruct ancestors. `[6]`
- **Divergence rate.** Roughly 1,000-2,000 years of separation usually produces mutual unintelligibility between related varieties (English vs. German ~1,500 years; Latin vs. French ~1,500-2,000 years). `[6]`, `[30]`
- **The comparative method.** Linguists compare cognates (inherited words) across daughter languages to reconstruct the parent; it works for families up to ~6,000-8,000 years deep before signal is lost. `[6]`
- **Dialect continuum.** Adjacent varieties are mutually intelligible but distant ones are not; there is no sharp "language" boundary. The classic example is the Germanic dialect chain from Dutch to Low German to High German. `[7]`
- **"A language is a dialect with an army and a navy."** The language/dialect distinction is political: Serbian and Croatian are mutually intelligible but politically distinct; Hindi and Urdu share grammar and core vocabulary but are written in different scripts and claimed by different states. `[1]`, `[7]`
- **Split is driven by isolation, not by decree.** A state can declare two varieties one language or two, but mutual intelligibility changes only with contact. Modern examples of politically split but mutually intelligible pairs include Malay/Indonesian and (in some readings) the Chinese "dialects." `[1]`, `[7]`

### 2.2 How languages spread

Three mechanisms dominate, and they leave different genetic and linguistic signatures. `[30]`, `[31]`, `[32]`

| Mechanism | Who moves | Language outcome | Genetic signature | Example |
|-----------|-----------|------------------|-------------------|---------|
| Demic diffusion | Whole communities migrate and replace locals | Language + genes spread together | Strong | Neolithic farmers from Anatolia into Europe; Bantu expansion in Africa `[31]`, `[32]` |
| Elite dominance | Small ruling/military group imposes language | Language spreads, genes mostly stay | Weak | Latin in Gaul/Spain; Arabic in Egypt; English in India `[25]`, `[31]` |
| Cultural diffusion | No mass movement; language adopted for trade/status | Language spreads with little gene flow | Minimal | Swahili as lingua franca; English as global second language `[11]` |

- **Elite dominance is the common case for big languages.** The conquerors are few but control army, courts, and tax; locals learn the ruler's language to get jobs and avoid trouble. Over centuries the original language dies out. `[25]`
- **Demic diffusion is slower but total.** It moves at ~0.5-2 km/year for farming expansions (Neolithic Europe, Bantu) and carries genes and language together. `[31]`, `[32]`
- **Cultural diffusion is fastest for lingua francas.** A trade language can spread across a continent in centuries without anyone moving. `[11]`
- **Mixed cases are common.** The Bantu expansion was demic but also elite in places; the spread of Arabic combined conquest (elite) with later religious/cultural adoption; English in Africa and Asia is mostly cultural diffusion of a second language. `[11]`, `[25]`, `[31]`

### 2.3 Language contact and borrowing

When speakers of different languages interact, languages leak into each other. `[8]`, `[9]`

- **Borrowing (loanwords).** Words are imported for new concepts, prestige, or contact. English is ~29% French and ~29% Latin by dictionary headwords (Finkenstaedt & Wolff 1973 survey of 75,150 words), ~26% Germanic, ~16% other. But the 1,000 most common words are ~50% French/Latin in origin (mostly borrowed 1066-1500), while the core function words remain Germanic. `[9]`, `[10]`
- **Grammatical borrowing.** Less common but real: English lost case endings under Norse/French influence; Japanese borrowed Chinese writing and a large Sino-Japanese vocabulary layer; Swahili borrowed heavily from Arabic (religion, trade, administration) while keeping Bantu grammar. `[8]`, `[9]`, `[11]`
- **Code-switching.** Bilingual speakers alternate languages within a sentence; a normal, rule-governed behavior, not confusion. `[8]`
- **Substrate/superstrate/adstrate.** The language of a conquered majority (substrate) leaves traces in the conqueror's language (superstrate); equals leave traces in each other (adstrate). French itself carries a Celtic/Germanic substrate and an Arabic adstrate from the medieval Mediterranean. `[8]`
- **Interference and shift.** A large immigrant group can permanently alter the host language's phonology (e.g. Irish English, Indian English, Singapore English). `[8]`
- **Basic vocabulary resists borrowing.** The ~100-200 word Swadesh list is the most stable layer; this is why linguists use it for family classification. `[6]`, `[9]`

### 2.4 Dialects and dialect continua

- **Dialects** are regional/social varieties of one language, mutually intelligible. `[7]`
- **Dialect continua** mean no sharp borders; intelligibility fades with distance. `[7]`
- **Koiné.** A simplified common variety formed from several dialects in a contact zone (e.g. Koine Greek, which spread with Alexander's conquests; Standard English). `[28]`
- **Diglossia.** Two varieties coexist with different functions: a "high" variety for writing/religion/state and a "low" variety for home (Arabic: Classical/MSA vs. dialects; Greek: Katharevousa vs. Demotic; in South Asia, Sanskrit/Persian/English as high varieties over vernaculars). `[29]`
- **Standardization.** States and print fix a "standard" variety and marginalize dialects; this is a political act as much as a linguistic one (France, Turkey, Indonesia, China). `[29]`, `[34]`

### 2.5 Lingua francas and elite spread

A **lingua franca** is a language used for communication between people with no common native language. `[11]`

- **Trade lingua francas.** Swahili (East Africa, Bantu + Arabic), Hausa (West Africa), Malay (Southeast Asia), Chinook Jargon (Pacific NW), Mobilian Jargon (Gulf Coast), Fanakalo (southern Africa). `[11]`, `[12]`
- **Imperial lingua francas.** Latin (Roman Empire, then Church), Classical Arabic (Islamic empire), Greek (Hellenistic), Sanskrit (India and Southeast Asia), Persian (Mughal/Ottoman/Safavid courts), French (18th-c. diplomacy), English (modern). `[11]`
- **Religious lingua francas.** Sanskrit, Classical Arabic, Latin, Pali, Hebrew (liturgical). These often outlive their empires because scripture fixes them. `[11]`
- **Some become native languages.** Swahili, Malay/Indonesian, and English in settler colonies became first languages for large populations. `[11]`
- **Most fade.** Mediterranean Sabir (11th-19th c.) died when nationalism and nation-states promoted single standard languages. `[12]`
- **English today.** ~1.5 billion total speakers (native ~390M + ~1.1B second-language), the largest by total speakers; Mandarin largest by native speakers (~940M). `[1]`
- **Sacred languages can freeze.** A language kept for scripture (Latin, Classical Arabic, Sanskrit, Pali) changes slowly and may become mutually unintelligible with its spoken descendants, which is itself a source of diglossia and elite identity. `[11]`, `[29]`

### 2.6 Language death and shift

A language dies when the last native speaker dies, but the process is **shift**: speakers stop transmitting it to children. `[25]`

- **Drivers of shift.** Economic pressure (jobs require dominant language), state education in dominant language, urbanization, stigma ("backward"), intermarriage, media. Education is one of the strongest predictors of endangerment. `[25]`, `[26]`
- **Speed.** Shift can be 1-2 generations in cities (immigrant children become monolingual in host language) or centuries in isolated rural areas. `[25]`
- **Rates.** Documented extinctions run ~4-9 per year (UNESCO atlas: ~230 since 1950; Ethnologue/Simons: ~9/year over 25 years; ELCat: ~1 every 3 months). The famous "one language dies every two weeks" is a 1992 forecast misquoted as a measurement. `[3]`, `[4]`
- **Endangerment.** ~40% of languages are endangered (UNESCO); ~46% by ELCat's scale; ~20% no longer passed to children (estimate). Models project ~1,500 losses by 2100 if trends continue. `[3]`, `[4]`
- **Revitalization.** Possible but hard: requires community will, institutional support, and usually a written form and schools (Hebrew, Welsh, Maori, Hawaiian, Basque). Success is partial and slow. `[27]`
- **Death is not only modern.** Language death has always accompanied expansion, conquest, and assimilation; what is new is the rate and the global reach of dominant languages. `[3]`, `[25]`
- **Geography of endangerment.** The Americas and Australia have already lost most of their pre-contact languages; Africa south of the Sahara still has high diversity but rising shift in cities; the Pacific and New Guinea remain the most diverse per capita but are vulnerable to education and migration. `[1]`, `[3]`, `[4]`

### 2.7 Pidgins and creoles

- **Pidgin.** A simplified contact language with no native speakers, used for trade/work between groups (Tok Pisin origin, Sabir, Chinook Jargon, Fanakalo). Vocabulary from one language, grammar stripped down. `[13]`
- **Creole.** A pidgin that becomes a native language of a community, with expanded grammar and vocabulary (Haitian Creole, Jamaican Patois, Tok Pisin, Sranan). `[14]`
- **Creolization** happens when a pidgin becomes the mother tongue of a new generation, usually in plantation/colonial contexts with many languages and no shared one. `[14]`
- **Creoles are full languages**, not "broken" versions; they have consistent grammar and are mutually unintelligible with their lexifier. `[14]`
- **Pidgins and creoles are the normal product of contact**, not a failure of learning; they appear wherever trade or labor brings many languages together without a shared one (coastal trade, plantations, armies, mining camps). `[13]`, `[14]`

### 2.8 Ethnic identity formation (ethnogenesis)

Ethnicity is not a bloodline; it is a process of group-making. `[15]`, `[16]`

- **Markers.** Language, religion, origin myth, territory, dress, food, names, and descent claims are the raw material. A group needs only a few salient markers to feel distinct. `[16]`
- **Ethnogenesis.** Groups form when a population shares an experience (conquest, migration, religious conversion, state-building) and constructs a common origin story. Examples: the Métis of Canada, the Boers/Afrikaners, the Roma, the various "tribes" of colonial Africa (many were administrative creations), the Manchu, the Sikhs. `[15]`, `[16]`
- **Imagined communities.** Nations are "imagined" as limited, sovereign communities of equals; print capitalism and standard languages made them possible (Benedict Anderson). `[34]`
- **Boundaries, not contents.** Fredrik Barth's key insight: ethnic groups are defined by boundaries and self-ascription, not by shared culture; a group can change almost all its cultural content and remain the same group. `[35]`
- **Primordial vs. instrumental.** Some identities feel ancient and sacred (primordial); others are deployed strategically for political or economic gain (instrumental). Both views are partial; most identities are both. `[15]`, `[16]`
- **Identity can be multiple and nested.** A person can be a clan member, a townsperson, a subject of a king, and a member of a religion at once; which is salient depends on context. `[16]`, `[17]`

### 2.9 Boundaries, markers, and stereotypes

- **Ingroup/outgroup.** Humans categorize into "us" and "them"; the boundary is maintained by markers (language, accent, name, dress, religion) and by social pressure against crossing. `[17]`, `[35]`
- **Ingroup favoritism.** People give more to, trust more, and cooperate more with ingroup members; the effect is small-to-medium (d ≈ 0.32 in meta-analysis) and driven by favoritism, not by outgroup hatred. `[36]`
- **Stereotype content model.** Stereotypes have two dimensions: warmth (cooperative vs. competitive intent) and competence (status/ability). Social structure predicts content: competitors are stereotyped cold; high-status groups competent. Warmth predicts active help/harm; competence predicts passive facilitation/exclusion. `[19]`, `[33]`
- **Realistic group conflict.** Competition for scarce resources creates intergroup hostility; cooperation toward superordinate goals reduces it (Robbers Cave experiment). `[18]`
- **Stereotypes are self-fulfilling and sticky.** They persist because they are cheap cognitive shortcuts and because ingroup media repeat them. `[19]`, `[33]`
- **Markers can be faked, but accents are hard.** Language and dress can be learned; phenotype and deep accent are hard to change, which is why visible and audible markers dominate boundary maintenance. `[17]`, `[20]`

### 2.10 Assimilation and acculturation

- **Acculturation.** The process of cultural and psychological change following contact between cultures; individuals adopt practices, values, and identities of another group to varying degrees. `[21]`
- **Assimilation.** A minority group takes on the dominant group's language, customs, and identity, often losing the original. `[20]`
- **Generational pattern.** Language shift usually completes in 1-2 generations in cities; identity may persist longer (food, religion, names) even after language is lost, with full assimilation of identity markers taking 2-4 generations. `[20]`, `[21]`
- **Berry's strategies.** Integration (keep heritage + adopt host), assimilation (drop heritage), separation (keep heritage only), marginalization (drop both). Integration is usually the best outcome for well-being. `[21]`
- **Asymmetric.** Assimilation pressure runs from majority to minority; minorities rarely assimilate majorities. States can accelerate it (school language, military service, naming laws). `[20]`
- **Visible markers resist assimilation.** Skin color, phenotype, and religion are harder to shed than language or dress, so "assimilation" is often incomplete for racialized groups. `[20]`, `[21]`
- **Assimilation is often coerced.** Boarding schools, language bans, and resettlement programs have been used to force assimilation; resistance and partial adoption are common. `[20]`, `[21]`

### 2.11 Naming across cultures

Names are the smallest unit of identity: they tell others who you are, whose you are, and where you stand. `[22]`, `[23]`

- **Given name + patronymic.** One given name followed by "son/daughter of X" (Iceland, parts of Southern India, Malaysia, Indonesia, Russia, Arabia). No fixed family surname; each generation's name changes. `[23]`, `[24]`
- **Patronymic surname.** The father's name frozen as a hereditary surname (English -son, Welsh ap/ab, Spanish -ez, Russian -ovich/-evna, Arabic ibn/bint). `[24]`
- **Matronymic.** Mother's name used (some African, Indonesian, and historical European systems; Iceland allows matronymics). `[23]`, `[24]`
- **Clan/lineage name.** A group name shared by all members of a descent group (Navajo four-clan system, Scottish clans, Chinese xing, African clan names). `[23]`
- **Occupational/place names.** Surname from job or origin (Smith, Miller, von der Lippe, Limburger). `[22]`
- **Teknonymy.** Adults called "father/mother of X" instead of by personal name (common in parts of Africa, Arabia, Southeast Asia). `[22]`
- **Circumstantial/destiny names.** Names recording birth circumstances, prayers, or desired traits (Nigerian names as prayers; Tongan names from moonrise, weather). `[22]`
- **Taboo/secret names.** A public name used in daily life and a private/true name kept secret (Navajo, Australian Aboriginal, many others). `[23]`
- **Name order.** Family-first (East Asia, Hungary) signals collectivism; given-first (West) signals individualism. `[23]`
- **Marriage and names.** Women keep birth names (China, Spain, Arabia) or take husband's (much of Europe, historically); recent shifts toward choice. `[23]`
- **Religious naming.** Names drawn from saints' calendars (Russia, Catholic Europe), prophets (Muslim world), or scripture. `[23]`
- **Naming and state power.** States have standardized, transliterated, or replaced names (colonial censuses, Turkish surname law 1934, Soviet passportization); naming is a site of identity politics. `[22]`, `[23]`, `[24]`

### 2.12 Language, identity, cooperation, and conflict

- **Language as trust signal.** Speaking the same language (or dialect) signals shared origin and raises trust; accent is a powerful, hard-to-fake marker. `[16]`, `[17]`
- **Language as barrier.** Different languages raise transaction costs in trade and coordination; lingua francas emerge to bridge this. `[11]`
- **Language as political weapon.** States promote one language to build unity (France, Turkey, Indonesia, China) and suppress others; language policy is identity policy. `[20]`, `[29]`, `[34]`
- **Shared identity raises cooperation** (d ≈ 0.32 ingroup advantage in experiments), but the effect is context-dependent and stronger under interdependence. `[36]`
- **Outgroup hostility is conditional.** It rises with resource competition and perceived threat, not automatically with difference. `[18]`, `[19]`
- **Language can be a casus belli.** Linguistic minorities seeking autonomy or recognition (Catalonia, Kurdistan, Quebec, Basque Country, Welsh, Irish) are a recurring source of tension. `[16]`, `[20]`
- **Religion can override language.** A shared religion can unite speakers of different languages (Islam, Christianity, Buddhism) and divide speakers of the same language (Northern Ireland, Lebanon, the former Yugoslavia). `[11]`, `[16]`

## 3. Slice through the ages

### 3.1 Prehistory (before ~3000 BCE)

- **Language families are deep.** Proto-Indo-European spoken ~4500-2500 BCE (steppe hypothesis, contested); Proto-Afro-Asiatic ~18,000-8,000 BCE (estimate, contested); Austronesian from Taiwan ~3000 BCE. `[6]`, `[30]`, `[32]`, `[37]`
- **Language spread by migration.** Neolithic farmers carried their languages into Europe (replacing most hunter-gatherer languages); Yamnaya steppe herders spread Indo-European languages; Bantu expansion replaced Khoisan languages across Africa; Austronesians settled the Pacific and Madagascar. `[30]`, `[31]`, `[32]`
- **Australia and the Americas.** Aboriginal Australia and the pre-contact Americas held very high language diversity (hundreds of distinct families and isolates) with small speech communities; most of these languages are now endangered or extinct. `[1]`, `[5]`
- **Most prehistoric languages are gone.** Only family-level reconstruction survives; individual languages and dialects are irrecoverable. `[6]`
- **Language diversity was higher.** Before agriculture, small bands had distinct languages; the 7,000+ today is a remnant of greater diversity, much of it lost to expansions. `[1]`, `[5]`
- **Naming in prehistory.** Given names and teknonymy/patronymy likely; fixed surnames are a recent (last ~1,000 years) innovation in most places. `[22]`, `[24]`
- **Ethnicity in prehistory.** Small-scale societies organized around kin and locality; "tribe" as a bounded ethnic unit is often a later (and sometimes colonial) construction. `[15]`, `[16]`

### 3.2 Ancient (c. 3000 BCE - 500 CE)

- **Imperial lingua francas.** Greek (Alexander, then Rome's east), Latin (Rome's west), Aramaic (Persian Empire, then a lingua franca of the Near East), Sanskrit (India), Classical Chinese (East Asia). `[11]`
- **East Asia.** Classical Chinese served as the written lingua franca of East Asia for millennia; spoken varieties diverged, but the shared script allowed communication across mutually unintelligible speech. `[11]`, `[29]`
- **South Asia.** Sanskrit as a religious and scholarly lingua franca coexisted with Prakrits and Dravidian languages; diglossia between sacred and vernacular was normal. `[11]`, `[29]`
- **Elite dominance in action.** Latin spread across Western Europe with very few Roman settlers; locals learned it for administration and trade; by 500 CE it had replaced Celtic and most other languages in Gaul, Spain, Italy. `[25]`, `[30]`
- **Religious spread.** Buddhism carried Pali/Sanskrit and Buddhist Chinese terms across Asia; Christianity carried Greek then Latin; neither required mass migration. `[11]`
- **Dialect continua.** Latin itself was a continuum of regional varieties that later split into the Romance languages. `[7]`, `[30]`
- **Africa.** The Bantu expansion was already transforming the linguistic map of sub-Saharan Africa; Afro-Asiatic languages (Egyptian, Berber, Cushitic, Semitic) dominated North Africa and the Horn. `[31]`, `[37]`
- **Americas.** Mesoamerica and the Andes had many language families (Mayan, Uto-Aztecan, Quechuan, Aymaran, etc.) and regional lingua francas (Nahuatl, Quechua) tied to empires. `[1]`, `[5]`
- **Naming.** Greek and Roman naming: given name + patronymic + (Roman) nomen (clan) + cognomen (family branch); women took father's nomen. `[22]`, `[24]`

### 3.3 Medieval (c. 500-1500 CE)

- **Language replacement.** Turkic languages replaced Iranian languages across Central Asia; Slavic expanded across Eastern Europe; Arabic spread with Islam across North Africa and the Middle East; Norse settled parts of Britain, France, and the Atlantic islands. `[11]`, `[25]`
- **Africa.** The spread of Islam brought Arabic as a religious and scholarly language; Bantu languages continued to expand and diversify; Swahili formed on the East African coast as a Bantu-Arabic contact language. `[11]`, `[31]`
- **Asia.** Turkic and Mongol conquests spread Turkic and Mongolian across Eurasia; Chinese remained the written lingua franca of East Asia; Japanese and Korean developed their own scripts while borrowing heavily from Chinese. `[11]`, `[29]`
- **Americas.** Empires (Aztec, Inca) promoted regional lingua francas (Nahuatl, Quechua) without erasing local languages; high diversity persisted. `[1]`, `[5]`
- **Oceania.** Polynesian expansion settled the Pacific; Austronesian languages diversified across islands; contact varieties developed in trade hubs. `[32]`
- **Vernacularization.** Local languages replaced Latin for administration and literature (French, English, Italian, Spanish, German) from ~1000-1500 CE; this is both a cultural and a political shift. `[29]`
- **Lingua francas.** Sabir in the Mediterranean; Swahili on the East African coast; Malay in Southeast Asia; Persian in Mughal/Safavid courts. `[11]`, `[12]`
- **Naming.** Hereditary surnames became common in Europe from ~1000-1400 CE (driven by taxation, property records, and urbanization); patronymics froze into surnames (Johnson, Ivanov, O'Brien). `[24]`

### 3.4 Early modern (c. 1500-1800)

- **Colonial languages.** Spanish, Portuguese, English, French, Dutch spread to the Americas, Africa, and Asia; in settler colonies (Americas, Australia, NZ, southern Africa) they became native languages and displaced indigenous ones. `[25]`, `[31]`
- **Africa and the slave trade.** The Atlantic slave trade created new contact languages (creoles) and spread European languages along coasts; interior languages often persisted. `[13]`, `[14]`, `[25]`
- **Asia.** European trading posts (Goa, Malacca, Batavia) created pidgins and creoles; Mughal Persian and Qing Manchu coexisted with many local languages. `[11]`, `[13]`
- **Pidgins and creoles.** Plantation economies with many African languages and European lexifiers produced creoles (Haitian, Jamaican, Sranan, Tok Pisin, Cape Verdean). `[13]`, `[14]`
- **Standardization.** Print and state administration fixed "standard" versions of national languages (French, English, Spanish) and marginalized dialects. `[29]`, `[34]`
- **Language shift in colonies.** Indigenous languages declined under mission education and economic pressure; some survived in rural areas. `[25]`
- **Naming.** Colonial censuses and Christian baptism standardized names; indigenous naming systems persisted in rural areas. `[22]`, `[23]`

### 3.5 Modern (c. 1800-present)

- **Nationalism and language.** States promoted one language as the national language; minorities were assimilated or suppressed (France, Turkey, USSR, Indonesia, China). `[20]`, `[29]`, `[34]`
- **Decolonization and new states.** Post-colonial states often adopted a colonial language as the official language to avoid favoring one indigenous group; this created new lingua francas (English in India, French in West Africa). `[11]`, `[20]`
- **Mass education.** Universal schooling in a standard language accelerated shift; literacy in the dominant language became the path to jobs. `[25]`, `[26]`
- **Global English.** English became the dominant lingua franca of science, business, and the internet; ~1.5B total speakers. `[1]`, `[11]`
- **Revitalization.** Hebrew revived as a spoken language (19th-20th c.); Welsh, Maori, Hawaiian, Basque, and others have partial revival programs. `[27]`
- **Language death.** ~4-9 documented extinctions per year; ~40% endangered; models project ~1,500 by 2100. `[3]`, `[4]`
- **Naming.** Fixed hereditary surnames now global; patronymics persist in Iceland, Russia, Arabia, parts of India; name standardization under colonial and state systems. `[22]`, `[23]`, `[24]`

## 4. Numbers

### 4.1 Language counts

| Measure | Figure | Source |
|---------|--------|--------|
| Living languages (Ethnologue 2024) | ~7,164 (28th ed. ~7,159; 29th ~7,170) | `[1]` |
| Living languages (Glottolog) | ~8,500+ (different threshold) | `[1]` |
| Language families (Ethnologue) | ~142-143 (Ethnologue 27: 142; 28th ed. cited as 143) | `[1]`, `[5]` |
| Language isolates | ~183 | `[5]` |
| Languages with ≥1M speakers | ~400 | `[1]` |
| Top 20 languages share of world population (native) | ~45% (>3.7B first-language speakers) | `[1]` |
| Top 200 languages (native) | ~88% of world population | `[1]` |
| Papua New Guinea (most diverse country) | ~840 languages | `[1]` |
| Nigeria | ~538 | `[1]` |
| Indonesia | ~721 | `[1]` |
| India (mother tongues, Census 2011) | 1,369 rationalized / 19,569 raw | `[1]` |
| Languages with <10,000 speakers each | ~half of all languages (estimate) | `[1]` |

### 4.2 Language families by languages and speakers

| Family | Languages | Native speakers | Region |
|--------|-----------|-----------------|--------|
| Niger-Congo (Atlantic-Congo) | ~1,537 | ~500M-659M | Africa |
| Austronesian | ~1,256 | ~326M-384M | SE Asia, Pacific, Madagascar |
| Trans-New Guinea (full family) | ~481 (~318 core) | ~3.5M | New Guinea |
| Indo-European | ~446 | ~3.4B (~42%) | Worldwide |
| Sino-Tibetan | ~514 | ~1.39B | China, Himalayas, Myanmar |
| Afro-Asiatic | ~381 | ~499M | N. Africa, Horn, Middle East |
| Dravidian | ~84 | ~253M | S. India |
| Turkic | ~35 | ~180M | Turkey to Central Asia/Siberia |
| Uralic | ~49 | ~21M | Finland, Estonia, Hungary, N. Russia |
| Isolates | ~183 | varies | worldwide (e.g. Basque) |

Sources: `[1]`, `[2]`, `[5]`

The six largest families in the table total ~4,600 languages, ~64% of the ~7,160 total; the five largest families by speakers (Indo-European, Sino-Tibetan, Afro-Asiatic, Niger-Congo, Austronesian) are stated to hold ~83% of world population `[5]`.

### 4.3 Top languages by native speakers

| Language | Native speakers | Total speakers |
|----------|-----------------|----------------|
| Mandarin Chinese | ~940M | ~1.1B |
| Spanish | ~485M | ~560M |
| English | ~390M | ~1.5B |
| Hindi | ~345M | ~600M |
| Bengali | ~237M | ~273M |
| Portuguese | ~236M | ~264M |
| Russian | ~147M | ~255M |
| Japanese | ~123M | ~126M |
| Yue (Cantonese) | ~86M | ~86M |
| Vietnamese | ~86M | ~86M |
| Turkish | ~85M | ~88M |
| Wu (Shanghainese) | ~83M | ~83M |
| Marathi | ~83M | ~83M |
| Telugu | ~83M | ~96M |
| Korean | ~82M | ~82M |

Source: `[1]` (Ethnologue 2024 estimates; figures vary by source and by whether Chinese is treated as one language or many)

### 4.4 Borrowing: English case study

| Origin | Share of dictionary headwords (Finkenstaedt & Wolff 1973, 75,150 words) |
|--------|------------------------------------------------------------------------|
| French (incl. Anglo-French, Old French) | ~28.3% |
| Latin (incl. scientific/technical) | ~28.2% |
| Germanic (inherited) | ~26% |
| Greek | ~5.3% |
| Scandinavian | ~2.2% |
| Dutch/Low German/Frisian | ~1.4% |
| Other | ~8.6% |

- The 1,000 most frequent words in modern written English are ~50% French/Latin in origin (mostly borrowed 1066-1500), but the core function words (the, be, of, and, a, in, to, have, it, I, for, not, on, with, he, as, you, do, at) remain Germanic. `[9]`, `[10]`
- Modern English borrows from ~84 languages; French remains the top donor for new words (Cannon corpus 1987-89: French 25%). `[9]`
- Basic vocabulary (Swadesh list ~100-200 words) is the most resistant to borrowing; this is why linguists use it for family classification. `[6]`, `[9]`

### 4.5 Language death and endangerment

| Measure | Figure | Source |
|---------|--------|--------|
| Documented extinctions since 1950 (UNESCO Atlas) | ~230 | `[3]`, `[4]` |
| Documented extinctions since 1950 (Ethnologue) | ~370 (~6/year) | `[4]` |
| Documented extinctions per year (Simons, last 25 years) | ~9 | `[4]` |
| Languages endangered (UNESCO) | ~40% | `[3]` |
| Languages endangered (ELCat) | ~46% (3,176) | `[4]` |
| Languages no longer passed to children | ~20% (estimate) | `[4]` |
| Languages with <10 speakers (ELCat 2013) | 457 | `[3]`, `[4]` |
| Projected losses by 2100 (ANU 2021 model) | ~1,500 | `[4]` |
| "One language dies every two weeks" | Forecast misquoted as fact; actual rate ~1 per 1.5-3 months | `[3]`, `[4]` |

### 4.6 Ethnicity and assimilation numbers

- **Ingroup favoritism effect size:** d ≈ 0.32 (meta-analysis of cooperation studies); stronger under interdependence (d ≈ 0.42) than under mere categorization (d ≈ 0.19). `[36]`
- **Stereotype content model:** two dimensions (warmth, competence); four quadrants predict distinct emotions and behaviors (pride, pity, contempt, envy). `[19]`, `[33]`
- **Realistic group conflict:** competition for scarce resources → hostility; superordinate goals → cooperation (Robbers Cave). `[18]`
- **Language shift timing:** 1-2 generations in cities for immigrant children; 2-4 generations for full assimilation of identity markers. `[20]`, `[21]`
- **Visible markers:** phenotype and religion resist assimilation more than language or dress. `[20]`, `[21]`

### 4.7 Naming patterns (illustrative)

| System | Example | Where |
|--------|---------|-------|
| Patronymic (non-hereditary) | Björk Guðmundsdóttir | Iceland |
| Patronymic frozen as surname | Johnson, Ivanov, O'Brien, González | English, Russian, Irish, Spanish |
| Matronymic | Annadóttir, Rose (medieval England) | Iceland, historical Europe |
| Teknonymy | "father of X" | Arabia, Africa, SE Asia |
| Clan/lineage name | Navajo four-clan introduction; Chinese xing | Navajo, China |
| Occupational/place surname | Smith, Müller, von der Lippe | Europe |
| Circumstantial/destiny name | Boŋkaano "lucky" (Songhay); Ata-māhina "moonrise" (Tongan) | West Africa, Tonga |
| Secret/sacred name | private ceremonial name | Navajo, Aboriginal Australia |
| Name order family-first | Chinese, Korean, Hungarian | East Asia, Hungary |
| Name order given-first | English, Spanish, Arabic | West, Latin America, Arabia |

Sources: `[22]`, `[23]`, `[24]`

### 4.8 Regional language diversity and endangerment

| Region | Languages (approx.) | Endangerment note |
|--------|---------------------|-------------------|
| Papua New Guinea | ~840 | Highest per-capita diversity; many small languages; pidgins/creoles common |
| Indonesia | ~721 | High diversity; Malay/Indonesian as national lingua franca |
| Nigeria | ~538 | High diversity; English + Hausa/Yoruba/Igbo as major languages |
| India | ~450+ scheduled mother tongues (1,369 rationalized) | Indo-Aryan + Dravidian; Hindi/English as lingua francas |
| Americas (pre-contact) | hundreds of families/isolates | Most now endangered or extinct |
| Australia (indigenous) | ~250+ pre-contact; few remain | Most endangered or extinct |
| Sub-Saharan Africa | ~2,000+ (Niger-Congo alone ~1,537) | High diversity; urban shift rising |
| Europe | ~100+ (many minority) | Strong standardization; minority languages persist |

Sources: `[1]`, `[3]`, `[4]`, `[5]`

## 5. Effects

### 5.1 Effects of language spread

- **Cultural unification.** A shared language enables larger political units, markets, and religions. `[11]`, `[34]`
- **Language loss.** Each spread kills or marginalizes smaller languages; the diversity we see today is a remnant. `[3]`, `[4]`
- **Knowledge loss.** Each language encodes unique knowledge (ecology, medicine, navigation); extinction loses it. `[3]`
- **Identity politics.** Language promotion and suppression are central to nationalism and minority rights. `[20]`, `[29]`, `[34]`
- **State-building.** A standard language lets a state tax, conscript, and educate; without it, rule is mediated by local elites and interpreters. `[29]`, `[34]`

### 5.2 Effects of ethnic boundaries

- **Cooperation within, friction across.** Ingroup favoritism raises trust and trade within groups; boundaries raise costs across. `[17]`, `[36]`
- **Conflict potential.** Boundaries + resource competition → hostility; superordinate goals → cooperation. `[18]`, `[19]`
- **Assimilation pressure.** Dominant groups pressure minorities to conform; minorities may resist to preserve identity. `[20]`, `[21]`
- **State-building.** Nations often try to make language, ethnicity, and state coincide; mismatches produce tension. `[34]`
- **Boundary maintenance is cheap but powerful.** A marker (accent, name, dress) can sustain a boundary for generations even when material differences fade. `[35]`, `[17]`

## 6. Regional and cultural variation

| Region | Language/ethnicity character |
|--------|------------------------------|
| **Europe** | Indo-European dominates; strong nation-state language standardization; many minority languages (Basque, Celtic, Sami, etc.); hereditary surnames universal; high assimilation pressure historically. `[2]`, `[20]`, `[29]` |
| **Africa (sub-Saharan)** | Highest language diversity (Niger-Congo ~1,537 languages); many lingua francas (Swahili, Hausa, Lingala, Wolof, etc.); ethnicity often colonial-administrative in origin; clan and patronymic naming. `[1]`, `[11]`, `[15]` |
| **Middle East / North Africa** | Afro-Asiatic (Arabic, Berber, etc.); diglossia (Classical/MSA vs. dialects); religion (Islam) as strong identity marker; patronymic naming (ibn/bint). `[11]`, `[29]` |
| **South Asia** | Indo-European (Indo-Aryan) and Dravidian; high diversity; many lingua francas (Hindi, Urdu, English); caste as ethnic-like boundary; complex naming (patronymic, caste, clan). `[1]`, `[2]` |
| **East Asia** | Sino-Tibetan (Chinese), Japonic, Koreanic, Turkic, etc.; family-first naming; strong state language standardization (Mandarin, Japanese); ethnicity often tied to nationality. `[1]`, `[23]` |
| **Southeast Asia** | Austronesian and Austroasiatic; many lingua francas (Malay/Indonesian, Tagalog/Filipino, Thai); high multilingualism; patronymic/matrilineal naming in places. `[1]`, `[11]` |
| **Americas (pre-contact)** | Many small families and isolates; high diversity; mostly oral; destroyed by colonization. `[1]`, `[5]` |
| **Americas (post-contact)** | European languages dominant; creoles; indigenous languages endangered; racialized ethnicity (visible markers resist assimilation). `[20]`, `[25]` |
| **Oceania** | Austronesian and Papuan (Trans-New Guinea); highest per-capita diversity (PNG ~840 languages); many pidgins/creoles (Tok Pisin, Hiri Motu); clan naming. `[1]`, `[13]` |
| **Australia (indigenous)** | Pama-Nyungan and isolates; very high pre-contact diversity; most languages now endangered or extinct; secret/sacred names. `[1]`, `[22]` |
| **Central Asia** | Turkic and Iranian languages; pastoral nomadism; clan/tribal identity; Russian as imperial lingua franca historically. `[11]`, `[16]` |
| **Pacific Islands (Polynesia/Micronesia)** | Austronesian; high mobility and contact; chiefdoms and clan naming; oral traditions; pidgins in trade hubs. `[32]`, `[22]` |

## 7. What matters for a simulation

### Mechanisms worth modeling

1. **Language as a graph of mutual intelligibility.** Languages are nodes; edges have intelligibility 0-1. Adjacent dialects are intelligible; distant relatives are not. A "language" is a cluster, not an atom. `[7]`, `[6]`
2. **Language split by isolation time.** When two communities have no contact for ~1,000-2,000 years, their varieties become distinct languages. Track "years since last contact" per pair. `[6]`
3. **Language spread via three modes.** Demic (migration, slow, carries genes), elite (conquest, fast, few genes), cultural (trade/status, fastest, no genes). Each has different speed and genetic signature. `[25]`, `[30]`, `[31]`
4. **Borrowing under contact.** When two languages are in contact, loanwords flow, especially for new concepts and prestige domains; basic vocabulary resists. Model as a rate proportional to contact intensity and prestige. `[8]`, `[9]`
5. **Lingua franca emergence.** When N languages meet in a trade/military/religious context with no shared language, a pidgin or simplified variety emerges; if it becomes a mother tongue, it creolizes. `[13]`, `[14]`
6. **Language shift under power.** A language dies when speakers stop transmitting it; probability of shift ∝ (economic value of dominant language) × (state education in it) × (urbanization) × (stigma) / (community cohesion). `[25]`, `[26]`
7. **Ethnic identity as boundary + markers.** A group is defined by self-ascription and a few salient markers (language, religion, origin myth, territory). Boundaries persist even when contents change. `[35]`, `[16]`
8. **Ethnogenesis.** Groups form around shared experiences (conquest, migration, conversion, state-building) and construct origin stories. New groups can emerge; old ones can dissolve. `[15]`, `[16]`
9. **Imagined communities.** States and print/standard languages create national identity; requires literacy and a standard language. `[34]`
10. **Assimilation as generational.** Language shifts in 1-2 generations; identity markers (religion, food, names) may persist 2-4 generations; visible markers (phenotype) persist indefinitely. `[20]`, `[21]`
11. **Naming as identity signal.** Name type (patronymic, clan, occupational, destiny) and name order signal culture; names are hard to change and thus stable markers. `[22]`, `[23]`, `[24]`
12. **Ingroup favoritism in cooperation.** Same-language/ethnicity agents cooperate more (d ≈ 0.32); model as a trust/cooperation bonus. `[36]`
13. **Stereotype content from structure.** Competitors stereotyped cold; high-status groups competent; warmth drives active help/harm, competence drives passive facilitation/exclusion. `[19]`, `[33]`
14. **Resource competition → hostility.** Intergroup hostility rises with competition for scarce resources; superordinate goals reduce it. `[18]`
15. **Diglossia.** Where a high (written/sacred) variety coexists with low (spoken) varieties, track both; the high variety marks elite identity and may outlive its empire. `[29]`
16. **Religion as identity marker.** A shared religion can override language as a boundary; track religion alongside language. `[11]`, `[16]`

### Data model suggestions

- **Language object:** id, family id, parent id, years since split, speaker count, status (living/dead/endangered), geographic range, register (high/low if diglossic).
- **Intelligibility:** matrix or function of genealogical distance + contact; 0-1 per pair; threshold ~0.7 for "same language" in practice.
- **Ethnic group object:** id, self-name, marker set (language(s), religion, origin myth, territory, names), boundary strength, salience score, member population.
- **Naming convention:** type (patronymic, clan, occupational, destiny, teknonymy, secret), name order (family-first/given-first), marriage rule for names.
- **Events to log:** language split, borrowing wave, lingua franca emergence, creolization, shift start/end, ethnogenesis, assimilation stage change, naming convention change, standardization.

### What to simplify

- **Use language clusters, not individual languages.** Track ~10-50 "language groups" per region rather than 7,000 languages; promote a group to a distinct language when isolation time exceeds ~1,500 years. `[6]`, `[7]`
- **Use three spread modes** (demic/elite/cultural) with different speeds and genetic signatures rather than modeling every migration. `[25]`, `[31]`
- **Model borrowing as a rate** proportional to contact and prestige, not word-by-word. `[8]`, `[9]`
- **Model language shift as a probability per generation** driven by a few factors (economic value, education, urbanization, stigma, cohesion). `[25]`, `[26]`
- **Model ethnicity as a boundary + marker set** (language, religion, origin myth, territory) with a salience score, not as a fixed label. `[35]`, `[16]`
- **Model assimilation as generational stages** (language → customs → identity → (maybe) visible markers). `[20]`, `[21]`
- **Model naming as a cultural trait** with a small set of types (patronymic, clan, occupational, destiny, teknonymy, secret). `[22]`, `[23]`, `[24]`
- **Model stereotypes as two dimensions** (warmth, competence) derived from competition and status. `[19]`, `[33]`
- **Model cooperation bonus** as a scalar (d ≈ 0.32 ingroup advantage) rather than full social psychology. `[36]`
- **Model diglossia as a flag** (high/low varieties present) rather than full sociolinguistics. `[29]`

### What to ignore

- **Exact language counts and family trees.** Use ~7,000 languages and ~140 families as flavor; the simulation needs relative diversity, not a census. `[1]`
- **Individual sound changes and phonology.** Model divergence by isolation time, not by phonetic rules. `[6]`
- **Written vs. spoken distinction** beyond "literacy exists" and diglossia. `[29]`
- **Modern legal categories** (official language, minority rights, asylum). `[20]`
- **Individual psychology of identity** beyond aggregate propensities. `[17]`, `[21]`
- **Precise naming laws and transliteration.** Model name type and order, not spelling. `[22]`, `[23]`
- **Magic and fantasy elements** (the project vision treats these as configuration layers; not covered by the sources).

### Concrete numbers / priors

- Living languages: ~7,160; ~140 families; ~40% endangered; ~4-9 extinctions/year. `[1]`, `[3]`, `[4]`
- Language split threshold: ~1,000-2,000 years of isolation. `[6]`
- Language spread speeds: demic ~0.5-2 km/year; elite/cultural much faster (centuries across continents). `[25]`, `[31]`, `[32]`
- Borrowing: English ~29% French + ~29% Latin in dictionary, but basic vocabulary mostly inherited. `[9]`, `[10]`
- Lingua franca: emerges when N languages meet with no shared one; some become native (Swahili, Malay, English in colonies). `[11]`, `[13]`, `[14]`
- Language shift: 1-2 generations in cities; probability driven by economic value, education, urbanization, stigma, cohesion. `[25]`, `[26]`
- Ethnic group formation: requires shared experience + marker set + boundary; can happen in 1-2 generations. `[15]`, `[16]`, `[35]`
- Assimilation: language 1-2 generations, customs 2-3, identity 2-4, visible markers persist. `[20]`, `[21]`
- Ingroup cooperation bonus: d ≈ 0.32 (range 0.19-0.42 by context). `[36]`
- Stereotype dimensions: warmth (cooperation) and competence (status). `[19]`, `[33]`
- Hostility: rises with resource competition; falls with superordinate goals. `[18]`
- Top 20 languages: ~45% of world population as first language; top 200: ~88%. `[1]`

## 8. Evidence caveat

Language counts depend on where the language/dialect line is drawn and vary by catalog (Ethnologue ~7,160 vs. Glottolog ~8,500+). Extinction rates are uncertain: documented extinctions are minimums (uncatalogued languages uncounted), and the "one every two weeks" figure is a misquoted forecast. Ethnicity and identity claims are theoretical frameworks from social science, not measured quantities; their applicability to pre-modern societies is debated. Borrowing percentages depend on corpus (dictionary headwords vs. basic vocabulary). Family boundaries (especially in New Guinea, Australia, the Americas) are contested. Treat all figures as priors and orders of magnitude. `[1]`, `[3]`, `[4]`, `[9]`, `[16]`, `[35]`

## 9. Suggested finer sub-categories

The subject is broad. Suggested splits for future notes:

- `language-families-and-historical-linguistics` — comparative method, sound change, reconstruction, dating.
- `language-contact-and-borrowing` — loanwords, code-switching, pidgins, creoles, substrate/superstrate.
- `lingua-francas-and-language-spread` — imperial, trade, and religious lingua francas; elite dominance; demic diffusion.
- `language-death-and-revitalization` — shift, endangerment, revival, documentation.
- `ethnic-identity-and-ethnogenesis` — group formation, boundaries, imagined communities, nationalism.
- `assimilation-and-acculturation` — generational shift, Berry's strategies, visible markers.
- `naming-systems` — patronymics, clan names, teknonymy, name order, religious naming.
- `identity-and-intergroup-relations` — ingroup favoritism, stereotypes, realistic conflict, cooperation.
- `language-and-state-building` — standardization, literacy, nationalism, language policy.
- `regional-language-histories` — Africa, the Americas, Asia, Oceania, Europe.

These are seams for future notes; the current note stays at this level.