# Information transport

> Research note, not a specification. How information physically moved before
> and during wire and radio, with numbers and sources, so a world simulation can
> pick a few mechanisms that give believable latency and reach. Figures tagged
> "estimate" or "claim" are not direct measurements.

Units: km/day, km/h; bandwidth as message kind and size; costs in the source's
currency and year. Tags `[S1]`-`[S30]` refer to the annotated source list at the end
of this file and in the companion `information-transport-sources.md`.

## The problem

A message is a chain: compose, authenticate, encode, carry, relay, decode,
deliver. Each link adds latency, can lose or corrupt the message, and costs
somebody money or labour. Pre-modern systems are limited by muscle (foot, horse,
oar, sail); telegraph, telephone and radio decouple information from matter.

| Variable | What it decides | Examples |
|----------|-------------------|----------|
| Speed / latency | when an agent can know and react | 30 km/day on foot; 240 km/day Inca relay; instant telegraph |
| Bandwidth / payload | what can be said | one-bit beacon; oral order; letter; newspaper; voice |
| Range / topology | who is reachable without relays | line-of-sight beacon; drum radius; telegraph wire |
| Cost / who pays | who can send at all | state-only Roman post; 1840 penny post |
| Access / literacy | who can send and receive | officials, merchants, ordinary households |
| Reliability | loss, delay, error, distortion | storms, shipwreck, line cuts, captured pigeons |
| Trust | whether a message is believed | seals, *paiza*, cipher, forged telegrams |

## Master table: modes through the ages

"Typical" is a routine default; the text gives emergency ceilings and sources.

| Mode | Speed / latency | Range / payload | Cost, scale | Infrastructure | Example |
|------|-------------------|-------------------|--------------|----------------|---------|
| Walking messenger | 20-40 km/day (~30 in ORBIS) | any distance over time; oral/letter, low volume | low per trip, labour-intensive | paths, food, safe passage | Roman foot traveller 30 km/day [S4] |
| Relay runner | 100-250 km/day; Inca ~240; Aztec claims 200-350 miles/day | regional-imperial; short oral/knotted/written message | high: many posts and runners, state-funded | relay huts, shelters, allocated labour | Inca chasquis, Quito-Cusco ~2,000 km in a week [S8] |
| Mounted courier | 50-80 km/day routine; 160-270 emergency | regional; letter/dispatch | medium-high: horse, fodder, remounts | roads, relay stations, mounts | Roman cursus publicus 61-100 km/day routine [S4] |
| Horse relay / post | 100-400 km/day; Mongol urgent 322-402 | continental; short dispatch | very high; Polo reports 10,000+ stations, 200,000-300,000 horses | stations every 25-40 km, fodder, riders, tokens | Mongol yam [S5]; Pony Express 3,164 km in 10 days [S19] |
| Chariot / carriage / ox cart | ~30-70 km/day; Tang carriage 120 li (~60 km)/day; French mail coach 13.1 km/h (1839) | regional; mail, parcels, passengers | high pre-1840 | roads, bridges, relay yards, vehicles | Roman ox cart ~25 Roman miles/day (estimate) [S4]; Tang [S7]; France [S21] |
| Sailing ship | 100-250 km/day; N. Atlantic packets 21-29 days (avg 22 east, 33 west); Britain-India 125-134 days (1832-34) | ocean; huge payload: people, cargo, mail, news | high capital, cheap per ton; seasonal | ports, ships, crews, navigation, winds | Waterloo dispatch 1815 [S29]; East Indiamen [S23] |
| Steam ship | 1838-40: 15-17 days N. Atlantic; Europe-India ~3 weeks early 20th c. via Suez | ocean; mail + bulk | very high capital; regular service | engines, coal, coaling stations, Suez Canal (1869) | Cunard mail packets [S23] |
| River boat | slow, asymmetric; 18th c. Paris-Rouen river coche 18-20 days | river corridor; bulk + letters | cheap per ton, slow | navigable river, wharves, towpaths | French coche [S21] |
| Voyaging canoe | 150-250 km/day (Polynesian double canoes, ~4 knots avg) | islands; people, knowledge, goods | medium-high skill and vessel cost | vessel, star/swell/bird navigation, seasonal winds | East Polynesia settled ~1025-1290 CE; NZ ~1250-1300 CE [S10] |
| Homing pigeon | 50-100 km/h; Cher Ami 40 km in ~25 min (wounded) | one-way, loft-bound; WWI tens of km; hundreds to 1,000+ km trained (1,800 km reported) | low per bird; needs loft, training, weather | lofts at receiving points; birds carried to release point | Reuters 1850; Paris siege 1870-71; WWI [S14] |
| Beacon / smoke / fire | minutes to ~1 hour over 600-720 km | 1 to ~12 pre-agreed signals per hop | low per beacon, permanent watch labour | intervisible hilltops, fuel, guards | Byzantine chain: 9 stations, ~720 km, 12 messages, ~1 hour [S13]; Armada 1588 [S13] |
| Talking drum / acoustic | 5-10 km typical; up to 32 km reported; relayed >100 miles in <2 h (claim) | short formulaic phrases, names, announcements | low capital, high training | trained drummers, drum pairs, relay villages | Yoruba/Akan/Banda Linda/Lokele [S11] |
| Printing / newspaper | replication fast; distribution at transport speed (post, rail, then telegraph) | high: identical copies of books, pamphlets, news | high fixed cost, low cost per copy | press, paper, type, booksellers, post, literacy | 8-20 million incunabula by 1500; 150-200 million 16th-c. books (estimates) [S15] |
| Optical telegraph | 10-15 km per station; Paris-Lille simple message ~2 h (1794); later Paris-Toulon 14-20 min | low: ~1-2 signs/min, 92-sign alphabet, 8,464 code entries | very high: station keepers, telescopes, hilltops | intervisible towers, operators, codebooks, state monopoly | Chappe, 1794 [S16] |
| Electric telegraph | instant along wire; 8-10 words/min (1844), later 40-120 | low per wire; many wires; operator-bound | high capital, then falling cost | poles/wires, stations, operators, power | Morse Washington-Baltimore 1844, 61 km [S17] |
| Submarine cable | near-instant; 8 words/min transatlantic 1866; ~120 by 1900 | low per cable (one channel), huge distance | extreme: £20 for 20 words (1866); 1s 8d/word (1884) | cable ships, insulation, repeaters, landing stations | Transatlantic 1866; India 1870; Australia 1872 [S18] |
| Telephone | real-time two-way voice | high bandwidth (speech), point-to-point | initially high; US household penetration 35% (1920), 41% (1930), 37% (1940) | subscriber lines, exchanges, long-distance links, cables | Bell 1876; US 1.355M telephones 1900 -> 13.3M 1920 [S24][S27] |
| Radio / wireless telegraph | near-instant; transatlantic test 1901; broadcast from 1920 | wireless telegraph low bandwidth; broadcast one-to-many voice/music | high transmitter cost, cheap receiver; US radio households 40% 1930, 83% 1940, 96% 1950 | transmitters, receivers, licences, towers, power | Marconi 1901; Titanic 1912; KDKA 1920 [S28] |

Conversions are mine: 200 miles/day = 322 km/day; 250 miles/day = 402 km/day;
8 words/min at ~5 characters/word = 40 characters/min.

## Slice through the ages

### Prehistory and oral societies (before writing)
- No direct record of message latency; speed is bounded by human movement, 20-40 km/day on foot, faster by water.
- **Oral messages by travellers/traders**: no fixed infrastructure, high loss and distortion; only as reliable as the carrier.
- **Acoustic signals**: talking drums (tonal West/Central Africa), horns, bells; 5-10 km typical, relayable [S11].
- **Visual signals**: smoke and fire; Aboriginal Australian smoke columns were reported visible at ~20 miles (32 km) for ordinary signals, further for large dark columns, and were coded and relayed [S12].
- **Message sticks (Australia)**: carved wood 10-20 cm long carried by a messenger; not a text the receiver reads, but a store of the message, memory aid, authentication and safe-conduct through other groups' country [S12].
- **Water**: Polynesian double canoes at ~4 knots average, 150-250 km/day, settled Remote Oceania; Lapita reached Fiji and West Polynesia 1100-900 BCE [S10].

### Ancient states (c. 500 BCE - 500 CE)

**Persian Royal Road (Achaemenid)** [S1][S2]
- Herodotus 5.52-53: Sardis to Susa, 111 stages, 450 parasangs = 13,500 stadia, ~2,430-2,500 km (conversion depends on the ancient stadion). Normal travel: 90 days at 150 stadia/day (~27-30 km/day).
- Royal couriers used relays (the *angareion*) described in Herodotus 8.98, source of "neither snow, nor rain, nor heat, nor gloom of night". Britannica states 9 days for royal messengers (~270 km/day), a modern inference, not a figure Herodotus gives for this route [S2]. Royal stations and lodgings along an inhabited, safe road; a royal service, not a public post.

**Roman cursus publicus** [S4][S30]
- Established under Augustus (c. 27 BCE) for state dispatches, officials and tax transport; use required an imperial *diploma* (*evectiones*).
- *Mutationes* (horse changes) every ~8 Roman miles (~12 km); *mansiones* (overnight lodging) every ~25 Roman miles (~37 km), generally two mutationes between; spacing varied.
- Routine speed 61-100 km/day (Ramsey); ORBIS model: foot 30, horseback 56, fast carriage 67, continuous horse relay 250 km/day ceiling. Emergency riders 160 km/day or more; Britannica cites >270 km in a day and night at peak. News of Pertinax's accession (1 Jan 193) reached Alexandria 6 March 193, 63 days later (~40 km/day average).
- Diocletian/Constantine split it into *cursus velox* (horses/mules) and *cursus clabularis* (ox carts, ~25 Roman miles/day for heavy transport) [S4]. Not for private letters: Cicero and Pliny used friends, slaves and private couriers. Local communities bore the cost of animals and stations. Because a reply took weeks or months, governors received general *mandata* before leaving and decided in the field; rescripts answered specific points, not fast-moving events [S30].

**Han and Tang Chinese imperial post (yizhan)** [S7]
- Han relays: postal points every 5 li, rest stations every 10, relay stations every 30 (traditional summary). The *Tang Liudian* records 1,639 stations in the Tianbao era: 260 water, 1,297 land, 86 mixed; ~20,000 staff, ~17,000 labourers and grooms.
- Stations normally every 30 li (~15 km; Tang li ≈ 0.45-0.5 km). Official speeds: relay horse 6 stages = 180 li (~90 km/day); post carriage 4 stages = 120 li (~60 km/day); urgent military 10 stages = 300 li (~150 km/day); amnesty dispatches 500 li/day (~250 km/day). One French summary gives ~100 km/day normal and ~320 km/day express.
- Case: news of An Lushan's rebellion at Fanyang (755) reached Emperor Xuanzong at Lintong, ~3,000 li away, in 6 days (500 li/day, ~227 km/day) per Chinese accounts. For government documents, military orders, official travel and supplies; private letters used other channels until late-imperial private letter agencies.

**Mughal dak (South Asia)** [S6]
- Sher Shah Suri (r. 1540-45) built 1,700 sarais/dak chaukis with ~3,400 messengers and horses; Akbar is said to have kept 4,000 foot runners. Relay huts are reported 10-20 km apart; under Aurangzeb the 486 km Ajmer-Ahmadabad route had 27 relays, average 18 km.
- Reported speeds: Lahore-Delhi (~500 km) in 5-6 days (~80-100 km/day); court chroniclers claim 50 *kos*/day on foot (~100 km, estimates vary) and 80 *kos*/day under Jahangir (~160 km/day). These are claims, not measured averages. Sher Shah's system is also described as the first to carry merchants' letters as well as state mail.

### Medieval systems (c. 500-1450 CE)

**Islamic barid** [S5]
- Began under Mu'awiya (r. 661-680), centralised under the Umayyads, and got its own ministry (*Diwan al-Barid*) under the Abbasid al-Mutawakkil (r. 847-861).
- Stations (*sikka*/*rebat*) 2-4 *farsakhs* apart (~12-24 km; ~10-12 km in early Islamic Iran). Ibn Khurradadhbih (9th c.) lists 930 stations.
- Speed: routine official mail on the order of 80-100 km/day; Silverstein's appendix cites ceilings of 60 parasangs = 360 km/day (*Siyasat al-Muluk*) and 50 parasangs = 300 km/day (Nizam al-Mulk). Reports of 80-85 parasangs (~500 km) in 24 h under Hisham are exceptional; >200 km/day on foot is judged exaggerated. Official correspondence only; private letters only exceptionally. Salaried from the caliph's treasury; also an intelligence service on provincial officials.

**Mongol yam** [S5]
- Organised under Ögedei Khan (r. 1229-41); kept by Yuan and Ilkhanate.
- Stations (*yamcha*/*örtege*) ~25-40 miles (40-64 km) apart with food, shelter and fresh horses. Marco Polo (Book II ch. 26, Yule) says every 25 miles, 200-400 horses per station, >10,000 stations and 200,000-300,000 horses in total.
- Urgent courier with the gerfalcon *paiza* tablet: 200-250 miles (322-402 km) per day (Polo); ordinary movement far slower (~25 miles/day in Marton's synthesis). Foot runners with bell belts at 3-mile intervals could carry a "ten day journey" in a day and night (Polo).
- The *paiza* stated the messenger's rank and claim on horses and supplies. Cost fell on the subject population through post taxes and corvée; the system was abused and periodically reformed.

**Inca chasquis and quipu** [S8]
- Qhapaq Ñan network estimated at 30,000-40,000 km (John Hyslop recorded ~23,000 km); empire ~4,000 km north-south; UNESCO listed 2014.
- Chasquis waited in roadside huts (*chaskiwasi*), spaced at 2.5, 5, 6-9, 10-15 km or 1.5 leagues (~7.5 km) depending on chronicler (e.g., Polo de Ondegardo) and station class. Larger *tambos* were ~20-30 km apart with storehouses (*qollqa*).
- Speed: commonly estimated at 200-250 km/day; Smithsonian gives 240 km/day with 25 runners, and Quito-Cusco (~2,000 km) in about a week. Claims reach 300-320 km/day; treat as upper ends.
- Payload: oral message plus *quipu* (knotted cords) for exact recall and numeric records (tribute, census). Runners were 18-20, trained, exempt from other *mit'a* duties. State service, not private mail.

**Aztec painani (Mesoamerica)** [S9]
- Relay runners (*painani*) at ~2-4 leagues (roughly 10-20 km), with shelters.
- Cortés reported news of his May 1519 landing near Veracruz reaching Moctezuma in Tenochtitlan, ~400 km away, within a day. Conquistador claims of 260 miles (~420 km) in a day and 200-350 miles/day are treated as likely exaggerations; half would still be 160-350 km/day.
- Used for intelligence and luxury goods (fresh fish, snow) for the court; state service based on tribute labour.

**Polynesian voyaging (Oceania)** [S10]
- ~20 m double-hulled canoes estimated at 150-250 km/day; simulations of a 14 m double canoe give ~2.7-3.2 knots and 12-18 days between archipelagos; Hōkūleʻa averaged ~4 knots (about 100 miles/day) on long crossings including calms, with peak speeds of 6-10+ knots.
- East Polynesia settled in a pulse ~1190-1290 CE; New Zealand ~1250-1300 CE (Wilmshurst et al. 2011, reported by Te Ara and NZ History). Marquesas-Hawaii and Rapa Nui voyages were 3,000+ km. Inter-island news latency was a voyage (weeks).

**West African talking drums (Africa)** [S11]
- Drums imitate the tone contours of tonal languages (Yoruba *dundun*, Akan *atumpan*). Audible 5-10 km typically, reported up to 20 miles (32 km); relayed from village to village, a message was reported in 1899 to cover "over a hundred miles in less than two hours".
- A Banda Linda (Central African Republic) study reports ~5-minute messages reaching 2-12 km, best just before sunrise; relay limited by dialect boundaries (~100 km maximum radius).
- Bandwidth is deliberately limited: short, formulaic messages because tone alone is ambiguous. Carrington (1949) warns against romanticising "drum talk"; drummers use opening/closing signals, addressee and sender names, repetitions. Used for deaths, births, ceremonies, market and war news, fire alarms and state announcements; today sometimes relayed by local radio.

**European medieval messengers (Europe)** [S3][S22]
- Church, monasteries, universities, merchant houses and royal households ran messenger services; merchants relied on relatives, agents and fairs. No regular public post until the Taxis courier network (1490).

### Early modern (c. 1450-1800)

**Printing and newspapers** [S15]
- Gutenberg's movable-type press, 1450s. By 1500 presses in ~236 European towns; estimates of incunabula range 8-20 million copies (~30,000 editions). The 16th century produced an estimated 150-200 million copies (average edition often 1,000).
- First weekly news sheets: Johann Carolus's *Relation* in Strasbourg (printing from 1605, surviving issues from 1609) and *Nieuwe Tijdingen* in Antwerp (from 1605). First daily: *Einkommende Zeitungen*, Leipzig, 1 July 1650. *La Gazette* in Paris (from 30 May 1631) became a royal monopoly.
- Mechanism: printing makes replication cheap and exact, but copies still travel at transport speed. The bottleneck moves to distribution, literacy and censorship. Waterloo (18 June 1815): 56 London newspaper titles existed, but none had a reporter at the battle; Wellington's dispatch took 3 days and 2 hours to reach London (road to Ostend, becalmed ship, rowing boat, post-chaise) [S29].

**European royal and commercial posts** [S3][S21][S22]
- Imperial post: Maximilian I commissioned the Taxis family in 1490 for the Innsbruck-Brussels route (about 5 days, 6 in winter). Brussels became the centre in 1501. Charles V opened imperial posts to the public; the Taxis firm ran the imperial post until 1806.
- French horse post: created by Louis XI around 1477; by the 18th century ~1,400 relays, average spacing ~16 km. Paris-Lyon (465 km) took 56 hours in 1750 (~200 km/day) and 36 hours by 1840; Paris-Marseille a little over 4 days. Mail-coach average speed in France: 6.6 km/h (1814), 9.6 (1829), 13.1 (1839).
- Centralisation mattered: in 18th-century France a Bordeaux-Lyon letter could go through Paris and take 8 days. Posting-house spacing on the Brussels-Innsbruck route fell from 35 km to 22 km and then 15 km by the first third of the 17th century.
- News latency (16th-17th c.): Rome-Paris 20-25 days, Rome-Vienna 12-15, Rome-Milan 8, Rome-Venice 4-5; Paris news appeared in Venice 20-25 days after the event; Marseille-Paris 11 days (809 km, ~74 km/day) and Milan-Paris ~36 km/day in the *Gazette* [S3]. Users: states, diplomats, merchants and the wealthy; letters expensive, often paid for by the receiver.

**Chappe optical telegraph** [S16]
- Claude Chappe's test of 12 July 1793 covered 35 km over 3 stations. The Convention authorised the Paris-Lille line; it opened 16 July 1794 with 15 stations 10-15 km apart (average 14.6 km) over ~210 km. Code: 98 signals (92 for messages), paired via a codebook of 92 x 92 = 8,464 entries.
- Speed: a service signal took 20 min Paris-Lille, a simple message ~2 hours in 1794. By 1850 the network had 556 stations and 4,800 km; reported Paris reception times: Lille 2 min, Calais 4 min 55 s, Strasbourg 5 min 52 s, Brest 6 min 50 s, Toulon 13 min 50 s (IET source; French accounts give 20 min).
- Constraints: intervisible hilltops, telescopes, fog/storm, daylight; operators copied signs without knowing the message; state monopoly.

**Beacon chains** [S13]
- Byzantine chain: 9 stations from Loulon to Constantinople, ~720 km, 56-97 km apart; 12 messages encoded by the hour the first fire was lit, synchronized by matched water clocks; reportedly crossed in about an hour (a modern model gives ~84 min over ~646 km with 9 fires). Documented for Theophilos (r. 829-842) and Leo the Mathematician.
- English Armada beacons (1588): ~15 miles (24 km) apart; 43 sites in Kent and Devon, 24 each in Sussex and Hampshire; one beacon = raid, both = invasion. Local householders maintained them and kept 24-hour watches. Weaknesses: false alarms could not be cancelled; heavy mist could block sighting.

### Industrial (c. 1800-1900)

**Steam and rail** [S21][S23]
- North Atlantic packets under sail (1818-1832): fastest 21 days, slowest 29 days New York-Liverpool; National Postal Museum averages: 33 days westbound, 22 days eastbound. Early steamships: ~17 days westbound, ~15 days eastbound.
- Britain-India sailing average 125-134 days (1832-34); overland Suez route could get London to Bombay in ~51 days in the 1830s; early 20th c. steamers took about 3 weeks via Suez. Rails and steam also sped printed news and broadened postal delivery.

**British postal reform and the Penny Post** [S20]
- Before 1840 postage was charged by distance and number of sheets, usually paid by the recipient; the UK carried ~76 million letters in 1839. On 10 January 1840: uniform one penny for a half-ounce letter across the British Isles, prepaid, the Penny Black.
- Post Office figures: ~76 million letters (1839), ~169 million (1840), ~347 million (1850), ~564 million (1860), ~2.3 billion (1900). Post offices grew from 4,028 (1840) to 11,235 (1858). Different sources give 67-82 million for 1839 depending on what is counted; the doubling is consistent.

**Electric telegraph** [S17][S18]
- 1837: Cooke and Wheatstone patent in Britain; 1839: 21 km experimental line on the Great Western Railway (Paddington-West Drayton).
- 24 May 1844: Morse's Washington-Baltimore line (38-44 miles, ~61 km); first message "What hath God wrought". Initial speed ~8 words/min; ~10 words/min by 1845.
- Cost: Congress granted $30,000 in 1843 for the test line. In 1846, $0.25 for 10 words over 100 miles, about a quarter of a skilled worker's daily pay. US wire grew from 40 miles (1846) to 12,000 miles (1850). Western Union: 5.8 million messages (1867) to 63.2 million (1900); average rate per message $1.09 to $0.30.
- Transatlantic cable: the 1858 cable sent Queen Victoria's 99-word message in 16.5 hours (about 10 min/word) and failed within weeks. The 1866 cable laid by *Great Eastern* was the first commercially durable link: ~8 words/min; £20 for 20 words ($10/word, roughly 10 weeks' skilled wages). Rates fell to £10 for 10 words (end 1866), £5 (1867), £2 (1869), 4s/word (1872), 1s 8d/word (1884); ~120 words/min by 1900. Early traffic was tiny: ~50 messages/day and 2,772 commercial messages in three months of 1867, about 5% of capacity.
- Global expansion: Egypt 1854 (Cairo-Alexandria), South Africa 1859-60 (Cape Town-Simon's Town), India 1851 line / ~7,000 km by 1856, London-Bombay cable 1870, Singapore 1870, Hong Kong-Shanghai cable April 1871, Japan connected 1871-72, Australia 1872 (overland line).
- India and 1857: telegraph poles were burned and wires cut during the rebellion, but Delhi telegraphers warned Ambala on 11 May 1857, and the Chief Commissioner of Punjab is said to have written "The electric telegraph has saved India." First reports of the Meerut outbreak (10 May) still took until 27 June 1857 to reach London (~6 weeks), because India-Europe messages went by steamer to Suez and then telegraph from Alexandria. After the 1870 cable, London-India dispatches arrived the same day.
- China/Japan: Hong Kong-Shanghai cable opened 18 April 1871. Japan's first line was Tokyo-Yokohama in 1869 (public service 25 December); international link via Nagasaki 1871; by 1891 Japan had >400 offices and ~12,000 km of wire.
- Pony Express: St Joseph, Missouri to Sacramento, 1,966 miles (~3,164 km) in ~10 days (316 km/day), ~190 stations, horses changed every 10-15 miles, riders 75-100 miles/day. Cost up to $5 per half-ounce letter. In 18 months: 308 rides each way, ~35,000 letters, heavy losses; ended 26 October 1861, two days after the transcontinental telegraph was completed (24 October 1861).

**Homing pigeons in the industrial era** [S14]
- Reuters used pigeons in 1850-51 to bridge the telegraph gap between Aachen and Brussels/Verviers, faster than the railway.
- Siege of Paris, 1870-71: balloons carried pigeons out; microphotographed dispatches flew back. Dagron's films weighed ~0.05 g, each holding ~3,000 dispatches; a pigeon could carry up to 20 films. Losses were high: 302 pigeons were sent out and ~57-59 returned; over four months roughly 150,000 official and 1,000,000 private communications were carried into Paris this way. Public messages were limited to 20 words and cost 5 francs each.

### Modern (c. 1900-1950)

**Telephone** [S24][S27]
- 1876: Bell's patent and first voice transmission; exchanges spread in cities. US telephones: 1,355,000 (1900; 1.76 per 100 people), 7,635,400 (1910), 13,329,400 (1920; 12.39 per 100), 20,202,000 (1930), 21,928,000 (1940), 43,004,000 (1950).
- US household penetration: 35% (1920), 41% (1930), 37% (1940, after the Depression), rising later. Two-way real-time voice; requires a subscriber line to every user; no code.
- Transatlantic telephone: commercial radio-telephone service from 7 January 1927 (one HF channel; £9 for 3 minutes in 1928; ~2,000 calls/year initially). TAT-1 (25 September 1956) was the first transatlantic submarine telephone cable: 36 channels, ~220,000 UK-US calls in its first year.

**Wireless and radio** [S28]
- Marconi's wireless telegraph demonstrations from 1896; 12 December 1901, first transatlantic radio signal ("S" in Morse) received in Newfoundland from Cornwall. 1907: first commercial transatlantic wireless telegraph service (Clifden-Glace Bay).
- Ships: by 1912 most North Atlantic liners had Marconi wireless, range up to ~1,600 km. *Titanic* sent distress calls on 14 April 1912; *Carpathia*, ~60 miles away, arrived in ~4 hours and rescued ~705 people. Some ice warnings from other ships did not reach the bridge.
- Broadcasting: KDKA (Pittsburgh) began regular commercial broadcasting 2 November 1920; >500 US stations by 1923; >4 million US receivers by 1929. US households with radio: 40.3% of families (12 million) in 1930; 83% of occupied units in 1940; 96% in 1950.
- Key difference from telegraph/telephone: one-to-many, cheap receiver, no literacy needed, no return channel. Sender needs a transmitter and licence. FM was demonstrated by Armstrong in 1933; television came after WWII (not covered here).

## Bottlenecks, failure modes, trade-offs

### Latency vs bandwidth vs reach

| Channel | Latency (example) | Payload | Reliability / limits |
|---------|---------------------|---------|-----------------------|
| Beacon | minutes-hours per chain | ~1-12 pre-agreed signals | line of sight; fog/night; false alarms cannot be cancelled; permanent watch |
| Talking drum | minutes for ~10-30 km; hours by relay | short formulaic phrases | 5-10 km typical, up to 32 km reported; tonal languages; trained drummers; weather/night |
| Optical telegraph | minutes over hundreds of km | 92-sign alphabet, codebook; ~1-2 signs/min early | hilltops, telescopes, clear sight, daylight; state operators; weather |
| Pigeon | hours over tens to hundreds of km | paper / microfilm (high payload per trip) | one-way to a loft; weather, predators, snipers; needs lofts and training |
| Mail | days-weeks over regional/international distance | any length of paper; high total volume | cost, roads, ships, war; lost letters; slow feedback |
| Electric telegraph | near-instant per link, minutes for queue/handling | short text; 8-120 words/min per channel | wires/cables cut in war; operators, codebooks; forged messages if unauthenticated |
| Telephone | real-time | full voice | subscriber lines and exchanges; no written record; eavesdropping |
| Radio broadcast | real-time to all in range | voice/music/news to millions | one-way; jamming, interference, licence control |

### Failure and trust

- **Bandwidth vs latency**: faster channels carried less per unit time (beacon,
  semaphore, early telegraph) and needed more infrastructure per bit; slower
  channels carried more (ships, mail, print) at lower cost per message. The 1866
  Atlantic cable was effectively instant but only 8 words/min and unaffordable to
  almost everyone.
- **Authentication**: pre-modern messages had no inherent proof of origin.
  Physical tokens matter: sealed letters, the Mongol *paiza*, the Roman
  *diploma*, the Inca *quipu* carried by a known runner, and Aboriginal message
  sticks as authenticators and safe-conducts [S12]. Telegraph and radio made
  spoofing easier (anyone on the wire or on the air could imitate a sender);
  ciphers and trusted clerks became essential. The Prussians used captured pigeons
  to send crude deception messages into Paris [S14].
- **Interception**: postmasters and governments opened letters (the early modern
  "black chambers"); messengers were robbed; telegraph lines cut or tapped. In the
  Indian Rebellion of 1857 poles were burned and wires destroyed [S25]. In war,
  cables were cut and radio jammed or intercepted.
- **Loss and error**: shipwreck, storms, becalmed ships, horse exhaustion, stolen
  horses, war. The 1858 transatlantic cable worked only briefly [S18]. Paris
  pigeons: of ~302 sent, only ~57-59 returned [S14].
- **Seasonality and weather**: sailing seasons and monsoon winds, winter roads,
  frozen rivers, fog blocking semaphore and beacons, storm-grounded pigeons, radio
  static, storm-damaged wires.
- **Corruption and abuse**: Roman diplomas forged or borrowed; Mongol yam overuse;
  Tang and Qing inspectors counted horses and fodder to prevent private use;
  postmasters' fees. State relay systems had to police their own officials.
- **Distortion in oral relay**: oral repetition over many relays is unreliable,
  which is why quipu and message sticks exist.
- **Redundancy**: duplicate copies (Paris pigeons repeated private messages on
  average 22-35 times), multiple couriers, acknowledgements, semaphore signal
  repetition.

## How speed changes what can be governed or coordinated

A centre can know and react within radius `r = v * t`, where `v` is the speed of
the fastest *reliable* channel available to that centre and `t` is the time step.
When `v` changes, the size of the polity and the independence of local officials
change with it.

| Channel | `v` (km/day) | News from 1,000 km away | What it enabled |
|---------|---------------|---------------------------|-------------------|
| Foot messenger | 30-40 | 25-33 days | local authority; oral agreements; no large centralised response |
| Horse / relay post | 60-100 routine; 160-400 emergency | 10-17 days routine; 2.5-6 days emergency | Persian Royal Road, Roman Empire, Chinese empire, Inca, Mongol yam |
| Sailing ship | 100-250 | 4-10 days regional; 3-5 months to India | overseas empires with delegated governors and slow cabinet decisions |
| Telegraph | effectively instant | minutes | British India after 1870; transcontinental US after 1861; markets and newspapers |
| Telephone / radio | instant voice / broadcast | seconds | direct command and negotiation; mass information |

Concrete comparisons:
- **Roman Empire**: governors could wait months for a reply; they got general
  *mandata* before departure and decided in office [S30]. News of a new emperor
  took 63 days to reach Alexandria from Rome (193 CE) [S4].
- **Mongol Empire**: the yam moved urgent couriers 322-402 km/day across a
  continental empire; Polo's contrast is that news from ten days away could arrive
  in a day and night by runner relay [S5]. That speed made coordination of distant
  armies and tribute possible, at enormous cost in horses and stations.
- **Inca Empire**: relays estimated at 240 km/day over a 4,000 km north-south
  empire; Quito-Cusco (~2,000 km) took about a week [S8]. The state could move
  orders and tribute records, though it still relied on local lords to execute them.
- **British India**: in 1857 the first news of the Meerut outbreak reached London
  about six weeks later, even though internal telegraph lines warned Ambala and
  Calcutta in a day [S25]. The military response was largely organised in India.
  After the London-Bombay cable opened in 1870, dispatches could reach London the
  same day; the cabinet could intervene in an Indian crisis in hours instead of
  months.
- **United States**: the Pony Express (10 days for 3,164 km) was made obsolete in
  October 1861 by the transcontinental telegraph, collapsing transcontinental
  message time to minutes [S19].

Two further effects:
1. **Information outruns goods**: after the telegraph a merchant can order in a
   distant market before goods move; prices and news converge faster than shipping.
   US telegraph traffic rose from 5.8M messages (1867) to 63.2M (1900) as rates fell
   [S17], while the transatlantic cable stayed a government/business tool for
   decades.
2. **Asymmetric access**: the state usually had the fastest channel (Persian Royal
   Road, Roman cursus, barid, yam, yizhan, Inca, British telegraph); ordinary
   people used slow informal channels until public posts and cheap print arrived.
   Broadcast radio reversed mass reach (one sender, many listeners) but gave no
   return channel.

## Who could send, receive, and pay

| System / era | Senders | Receivers | Who paid | Cost / access |
|----------------|---------|-----------|-----------|----------------|
| Persian Royal Road [S2] | King, officials, royal couriers | Court, satraps | Royal treasury; local stations | state only, not a public post |
| Roman cursus publicus [S4] | Emperor, magistrates, military | State officials, armies | Local communities, tax revenue; diplomas | private letters via friends/slaves/merchants, not the cursus |
| Tang/Song yizhan [S7] | Government offices, officials | Government offices, officials | State treasury; station corvée | state only; express reserved for urgent military/amnesty dispatches |
| Abbasid barid [S5] | Caliph, governors, postal chiefs | Caliph, officials | Caliph's treasury | official correspondence; private only exceptionally |
| Mongol yam [S5] | Khan, envoys, officials with paiza | Imperial/provincial officials | Subject population via post taxes and corvée | free to authorised officials; prohibited to others in principle |
| Inca chasquis [S8] | Inca, state, military | Inca and officials | State via mit'a labour (runners exempted) | not for commoners |
| Mughal dak [S6] | Emperor, officials; merchants under Sher Shah | Court, officials, traders | State and local revenue | state plus some commercial use |
| European postal services [S20][S21][S22] | Kings; later merchants and the paying public | Monarch, officials; then public | Sender or recipient depending on system; state monopolies | expensive before 1840; 1 penny uniform in Britain 1840 |
| Electric telegraph 1840s-1900 [S17][S18] | Governments, railways, press, merchants; later small business | Same | Sender | US avg $1.09/message (1867) -> $0.30 (1900); transatlantic $10/word (1866) -> 1s 8d/word (1884) |
| Telephone 1880-1950 [S24][S27] | Businesses, urban households | Subscribers | Subscriber | US households 35% (1920), 41% (1930), 37% (1940); transatlantic £9/3 min (1928) |
| Radio broadcast 1920s-40s [S28] | Governments, companies, stations | Anyone with a receiver | Advertisers / licence fees / receiver owners | US families 40% (1930), 83% of units (1940); no literacy needed |

Literacy note: written channels serve only those who read/write or can pay a
scribe; oral channels (drums, public reading, radio) reach the illiterate. Public
reading of newspapers in taverns and coffeehouses is a known mitigation, not
quantified here.

## What matters for a simulation

### Mechanisms worth modeling

1. **A small set of channel archetypes**, each with speed (km/day), per-hop
   overhead, hop range, payload class (signal / short oral / letter / bulk print /
   voice), cost, allowed senders, reliability, directionality (one-way, two-way,
   broadcast), and seasonality. The master table is a parameter menu.
2. **Relay networks as infrastructure**: latency = path distance / speed + station
   handling + loss per hop. Stations need building and upkeep (horses, fodder,
   guards, operators, wires). Losing stations removes the capability (Tang, Roman,
   Mongol, telegraph examples).
3. **Access tiers and payment**: state/official relay, merchant networks, household
   letters, public broadcast. Whether an agent can send determines what they can
   know and influence. Price thresholds (pre-1840 postage, telegraph rates,
   telephone subscription) decide who can coordinate.
4. **Replication vs transmission**: printing and broadcast make many copies at zero
   distance, but copies still travel or must be heard. Telegraph/telephone/radio
   decouple the message from physical transport. Keep these as distinct capability
   switches.
5. **Authentication and spoofing**: tokens (seals, paiza, message sticks), trusted
   couriers, ciphers. Unauthenticated channels (beacons, open telegraph wires,
   radio) allow false alarms and forged messages.
6. **Loss, delay and distortion**: weather, war, interception, repetition. A message
   arrives with a delay distribution and a failure probability; relayed oral messages
   can gain error.
7. **Arrival equals visibility**: an agent cannot react to an event before its
   message arrives. The light cone around an agent is the set of places whose news
   can reach them in the time simulated.
8. **Time step tied to channel speed**: for a level of radius R, a natural step is
   roughly R / v_fastest_reliable_channel_to_relevant_actors. Across 100 km: 2.5-3
   days on foot (30-40 km/day), under a day by horse relay (100-250 km/day), minutes
   by telegraph. Gaining or losing a capability changes the step.
9. **Different speeds for different actor classes**: a state can telegraph while
   farmers cannot; a drum message is faster than a horse but local; a ship carries
   a month of newspapers at once. Beliefs should depend on what each agent could
   have received, not on global truth.

### Mechanisms to simplify

- Use **discrete message classes** (alarm, order, letter, news, bulk print) rather
  than bits or characters; attach a representative latency and payload per channel.
- Use **a few canonical channel types** (foot, horse/post, ship, beacon/optical,
  telegraph, telephone, radio, print) and let technology unlock or disable them.
- Treat weather/season as **blocked days or a speed multiplier** (monsoon, winter,
  fog, storm), not full meteorology.
- Model **access** by actor class and ability to pay, not exact tariffs.
- Model **authentication** as a per-channel property (weak/strong) plus a small
  chance of interception/spoofing.
- Model **relay networks** as nodes and edges with travel time and failure
  probability; do not simulate individual horses or operators.

### Things to ignore (for this purpose)

- Exact signalling codes, frequencies, baud rates, modulation, operator skill.
- Newspaper content, press law and censorship beyond who controls a channel.
- Individual postal accounts and tariffs by weight and distance (use era-level costs).
- Modern internet, mobile phones and satellites (beyond the telegraph/radio era),
  and magic (the project vision treats magic as a configuration layer, not a
  hard-coded exception).
- Precise historical route graphs: abstract topology plus speeds gives believable
  latency.

### Evidence caveat

Many headline speeds come from court chroniclers and state norms (Mongol, Tang,
Mughal, Aztec, Inca, Roman), and modern figures often come from models (ORBIS,
Byzantine beacon reconstruction, Polynesian canoe simulations). They are useful as
orders of magnitude and caps, not measured everyday averages. The safest simulation
defaults are the conservative routine figures (30-60 km/day on foot, 50-100 km/day
horse post, 100-250 km/day relay runner, weeks across oceans under sail, minutes
by telegraph) with emergency speeds as rare multipliers.

## Annotated source list

- **[S1] Herodotus, *Histories* 5.52-53, 8.98** — primary source; 111 stages, 450 parasangs, 90 days; royal relay in 8.98. https://www.perseus.tufts.edu/hopper/text?doc=Hdt.+5.53&fromdoc=Perseus%3Atext%3A1999.01.0126
- **[S2] Britannica, "Persian Royal Road"** — 9-day courier claim (~270 km/day, a modern inference), >2,400 km. https://www.britannica.com/topic/Persian-Royal-Road
- **[S3] "European Postal Networks" in *News Networks in Early Modern Europe* (Brill, 2016)**; "La durée de l'acheminement du courrier" (2024) — posting-house spacing and news speeds. https://hcel.hypotheses.org/5374
- **[S4] Roman cursus publicus** — ORBIS model paper (parameters, not measurements); ORBIS speed summary; BMCR 2002.03.14 (Kolb); Wikipedia "Cursus publicus"; Pertinax 63-day case; Britannica. https://orbis.stanford.edu/orbis2012/ORBIS_v1paper_20120501.pdf · https://en.wikipedia.org/wiki/Cursus_publicus
- **[S5] Islamic barid and Mongol yam** — Silverstein, *Postal Systems in the Pre-Modern Islamic World* (CUP 2007), Appendix "Distances and speeds of the Barīd"; Encyclopaedia Iranica "BARĪD"; Marco Polo, *Travels* Book II ch. 26 (Yule); Marton (2016). Silverstein's ceilings are upper bounds. https://www.cambridge.org/core/books/abs/postal-systems-in-the-premodern-islamic-world/appendix-distances-and-speeds-of-the-barid/86E2309F2B35013C2DADAA4FBB0E34A6 · https://www.iranicaonline.org/articles/barid-the-official-postal-and-intelligence-service-of-the-early-islamic-caliphate-and-its-successor-states
- **[S6] Mughal dak** — Waseem Rashid, "The Institutions of Intelligence and Information under Mughals"; IGNOU Unit 25; Banglapedia "Postal Communication"; *Transport and Communications in India Prior to Steam Locomotion*. Courtly speeds are claims. https://www.questjournals.org/jrhss/papers/vol10-issue6/Ser-5/I10065769.pdf
- **[S7] Chinese yizhan** — Wu Shuling on the Tang postal service; "Six Days and Three Thousand Li"; "Le réseau postal sous les Tang"; 半月谈 on speed regulations. Station counts from the Tang code; speeds are official norms. http://hep.calis.edu.cn/fulltext/FLI_100025_WSL.pdf · https://books.openedition.org/psorbonne/25346
- **[S8] Inca chasquis** — Smithsonian NMAI "The Chaski"; Britannica; World History Encyclopedia "The Inca Road System"; Qhapaq Ñan brochure. Spacing figures conflict across chroniclers and station classes; 240 km/day is an estimate. https://americanindian.si.edu/inkaroad/pdf/inka-teachers-guide.pdf · https://www.worldhistory.org/article/757/the-inca-road-system
- **[S9] Aztec painani** — Mexicolore "Meals on sandals" and "The art of Aztec running"; "Tenochtitlan" thesis. Speeds rest on Cortés and other conquistadors; treated as claims. https://www.mexicolore.co.uk/aztecs/home/the-art-of-aztec-running
- **[S10] Polynesian voyaging** — Te Ara "Waka – canoes"; Irwin (2023), *Archaeology in Oceania*; Hōkūleʻa archive; NZ History; Te Ara "When was New Zealand first settled?". Speeds are model/reconstruction estimates. https://teara.govt.nz/en/canoe-navigation/page-1 · https://onlinelibrary.wiley.com/doi/full/10.1002/arco.5277
- **[S11] Talking drums** — Britannica "Talking drum"; PEN America "Drums That Talk"; Carrington, *The Talking Drums of Africa* (1949); Banda Linda article (*Trans*); Toppe (2023). The "100 miles in two hours" figure is a 19th-century report. https://www.britannica.com/technology/talking-drum · https://www.missiology.org.uk/pdf/e-books/carrington_j-f/talking-drums-of-africa_carrington.pdf
- **[S12] Aboriginal Australian signalling** — *Technology in Australia 1788-1988* ch. 8; Piers Kelly (2020), *Journal of Sociology*; Message Sticks Project; Spencer & Gillen, *Native Tribes of South-East Australia* ch. 11. Smoke-visibility figures are early-20th-century observations. https://www.austehc.unimelb.edu.au/tia/527.html · https://journals.sagepub.com/doi/full/10.1177/1359183519858375
- **[S13] Beacons and semaphore** — Wikipedia "Byzantine beacon system"; Exeter Medieval Studies Blog; GreekReporter (modern model); HistoryExtra on the Armada beacons; WarHistory.org; Salcombe Maritime History Paper No. 3. https://en.wikipedia.org/wiki/Byzantine_beacon_system · https://www.historyextra.com/membership/the-spanish-armada-englands-lucky-escape
- **[S14] Homing pigeons** — Britannica "Cher Ami"; TU Dresden on WWI US pigeons; Smithsonian Magazine "Closing the Pigeon Gap"; UCLA "The Pigeon Post into Paris 1870-1871"; Wikipedia "Pigeon post"; History Today "By Balloon from Paris". https://www.britannica.com/animal/Cher-Ami · https://www.srlf.ucla.edu/exhibit/text/hist_page4.htm
- **[S15] Printing and newspapers** — Britannica "History of publishing: The first newspapers" and "Incunabula"; CUP excerpt; Braudel, *The Structures of Everyday Life*; *German History* (2020); USTC "Newspapers in the USTC, 1605-1650"; FranceArchives "La Gazette". Print-run totals are estimates. https://www.britannica.com/topic/publishing/The-first-newspapers · https://www.ustc.ac.uk/news/newspapers-in-the-ustc-1605-1650
- **[S16] Chappe optical telegraph** — histoire-image.org; ETHW "France Builds Visual Telegraph"; UC Berkeley CS39C notes; Musée des Arts et Métiers; IET "Semaphore signalling". Sources differ on station counts and later speeds. https://histoire-image.org/etudes/telegraphe-chappe · https://ethw.org/France_Builds_Visual_Telegraph
- **[S17] Electric telegraph (US and technology)** — USPS "Telegraph: Early Postal Role"; Princeton/Calvert "The Electromagnetic Telegraph"; ETHW "Telegraph"; Library of Congress "Today in History - May 24"; EH.net "History of the U.S. Telegraph Industry"; Richmond Fed (2018). https://about.usps.com/who-we-are/postal-history/telegraph.pdf · http://eh.net/encyclopedia/history-of-the-u-s-telegraph-industry
- **[S18] Transatlantic and global telegraph cables** — PBS American Experience; ETHW "Transatlantic Cable"; Pingdom "8 words a minute in 1866"; Atlantic-Cable.com "Cable Services"; "Beyond the Means of 99 Percent of the Population"; *Scientific American* 15 May 1858; Huurdeman, *The Worldwide History of Telecommunications* (Wiley 2003). https://www.pbs.org/wgbh/americanexperience/features/cable-how-early-cable-was-used · https://ethw.org/Transatlantic_Cable
- **[S19] Pony Express** — Smithsonian National Postal Museum; National Park Service; USPS Postal Facts; Britannica. https://postalmuseum.si.edu/moving-the-mail-the-pony-express · https://www.britannica.com/topic/Pony-Express
- **[S20] British postal reform** — Royal Mail Group "Our History"; UK Parliament "Post Offices - Securing their Future"; The Postal Museum "Postage rates" and "Rowland Hill's postal reforms"; Britannica "Penny Post"; Royal Philatelic Society "A Penny All the Way"; NBER WP 30076; *Notes and Records* (2018). https://www.royalmailgroup.com/en/about-us/our-story · https://www.postalmuseum.org/collections/rowland-hill-postal-reforms
- **[S21] French and European posts** — Musée de la Poste "La poste aux chevaux"; FNARH "Les maîtres de Poste et le transport public en France 1700-1850"; "La révolution des transports et l'accélération de la France (1770-1870)"; "Histoire de la poste"; "Chemins de papier". https://museepostal.fr/system/files/fp_la_poste_aux_chevaux.pdf · https://books.openedition.org/pur/102180
- **[S22] Thurn and Taxis / imperial post** — Britannica; Thurn und Taxis family history; Behringer "The Holy Roman Empire as a Communication(s) Universe"; Smithsonian National Postal Museum; Österreichische Post "History". https://www.britannica.com/topic/Thurn-and-Taxis-postal-system · https://www.thurnundtaxis.com/information/the-family/history-of-the-thurn-und-taxis-family
- **[S23] Ocean and mail shipping** — Smithsonian National Postal Museum "Transatlantic Mail"; Royal Museums Greenwich "18th century sailing times"; "Across the Oceans" (1815-1875); Qatar Digital Library "London to Basra in Twenty-Two Days". https://postalmuseum.si.edu/exhibition/about-philately-covers-and-letters-land-and-sea-overseas-mail/transatlantic-mail · https://www.rmg.co.uk/stories/maritime-history/library-archive/18th-century-sailing-times-between-english-channel-coast
- **[S24] A. A. Huurdeman, *The Worldwide History of Telecommunications* (Wiley, 2003)** — source for US telephone counts and telegraph network details; PDF listed in [S18].
- **[S25] Telegraph in India and 1857** — Indian Express "Empire of wires"; Snapshots of Empire (Sussex) "1857: Managing imperial crisis"; "The Telegraph and the Uprisings of 1857" (Springer); ETHW "Telegraph" (Asia/Africa). https://indianexpress.com/article/opinion/columns/empire-of-wires · https://blogs.sussex.ac.uk/snapshotsofempire/2016/05/24/1857-managing-imperial-crisis
- **[S26] Telegraph in Japan, Egypt, South Africa** — KDDI "【国際通信150年(1)】"; ITU Association of Japan; Telecom Egypt "History"; ESKOM "Electricity in South Africa - Early Years"; MyBroadband "First telegraph service in 1859". https://time-space.kddi.com/au-kddi/20210825/3160.html · https://te.eg/en/about-te/history
- **[S27] Telephone** — US Census Bureau "No. HS-42. Selected Communications Media: 1920 to 2001"; Library of Congress "First Official Transatlantic Telephone Call"; Science Museum Blog "Global Telephone Calls For All"; ETHW "TAT-1"; ITU *From Semaphore to Satellite*; Hagley (1930 telephone penetration). https://www2.census.gov/library/publications/2004/compendia/statab/123ed/hist/hs-42.pdf · https://ethw.org/Milestones%3AThe_First_Submarine_Transatlantic_Telephone_Cable_System_%28TAT-1%29%2C_1956
- **[S28] Radio and wireless** — ETHW "Communications Technologies"; Science Museum "Titanic, Marconi and the wireless telegraph"; NIST "NIST and the Titanic"; Oxford MHS "Marconi"; US Census "Do You Own a Radio Set?"; US Census 1940 housing summary; US Census 1930 radio-set statistics. https://ethw.org/Communications_Technologies · https://historyhub.history.gov/genealogy/census-records/b/census-blog/posts/census-fun-fact-3---do-you-own-a-radio-set
- **[S29] Waterloo news** — Brian Cathcart at the Reuter Society; *The Irish Times* review; London Historians' Blog; napoleon.org. https://www.thebaron.info/the-reuter-society/brian-cathcart-waterloo · https://www.irishtimes.com/culture/books/why-news-of-victory-at-waterloo-took-three-days-to-travel-250-miles-to-london-1.2195595
- **[S30] Roman governance and information delay** — "Des provinces vers Rome et de Rome vers les provinces: la transmission de l'information dans l'Empire romain" (Presses universitaires de Rennes, 2012). https://books.openedition.org/pur/129678
