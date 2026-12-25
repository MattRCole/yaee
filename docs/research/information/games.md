# 4. Information, knowledge, belief and history in games and simulations

> This is a resource, not a specification. It surveys how existing games and
> simulations represent what happened, what was written down, who knows it, and
> what each agent believes, so that the simulation can borrow mechanisms and avoid
> known traps. It does not set the simulation's schema.

The simulation (`docs/vision.md`) needs truth, record and telling to be
distinct and inspectable by the GM; agents that act on beliefs rather than on the
truth; decision records that cite the knowledge they used; facts carrying a
knower (truth, record or belief), a confidence and provenance; and history as
causal state that answers "who will retaliate, and how quickly does the response
arrive".

**Central finding.** Almost no game models all of that. Most model the *player's*
information (fog of war, intel panels), not *agents'* beliefs. Per-agent knowledge
with consequences is rare: Dwarf Fortress and a few research prototypes (Talk of
the Town, Grapevine, Elsinore). The mechanisms worth mining split across: Dwarf
Fortress, Caves of Qud and King of Dragon Pass for history-as-state and records;
CK3, EU4, Stellaris, Terra Invicta, Shadow Empire and Aurora for secrets,
discovery gates and intel tables; Talk of the Town for belief provenance. Short
citations are expanded with URLs in the
[annotated source list](#annotated-source-list).

## What "information model" means here

| Term | Definition | Example |
|------|------------|---------|
| Truth / event | What happened, as simulation state | A caravan was robbed on day 412 |
| Record | What was written down, by someone, with omissions | A ledger entry, an engraving |
| Telling / belief | What an agent thinks is true, with source and confidence | A merchant heard the road is unsafe |
| Knowledge state | Per-agent map of what it knows | DF `Knowledge`; Stellaris intel |
| Secret | A fact deliberately hidden, held by a set of knowers | CK3 secret |
| Intel gate | A level or threshold controlling what is shown or allowed | Shadow Empire recon; Aurora ELINT |
| Provenance | The evidence and source of a belief | Talk of the Town evidence list |
| Decay / forgetting | Loss of strength or removal over time | DF rumor fade; CK3 memory fade |

---

## Procedural history generators

| System | Modelled | Travel / hiding | Emergent or scripted | AI / hidden info | Player learns | Data structures / UI |
|--------|----------|------------------|-----------------------|-------------------|----------------|------------------------|
| **Dwarf Fortress** ([wiki](https://dwarffortresswiki.org/Historical_figure)) | A small share of the population are *historical figures* (histfigs) knowing sites, events, regions, figures, creatures, art forms, topics and secrets; non-histfigs are "a complete blank slate" | "Books, observation, rumors, and apprenticeship"; caravans and taverns update dwarves; rumors start with witnesses and spread, stored at individual, site government, site culture and civ levels; "no false rumors will ever spread, barring... secret identities"; knowledge fades over weeks/years; artifact location has six levels ([Knowledge](https://dwarffortresswiki.org/index.php/Knowledge); [Rumor](https://dwarffortresswiki.org/index.php/Rumor)) | Emergent: history is "just a record" of a "giant zero-player strategy game" (Toady One, [World generation](https://dwarffortresswiki.org/index.php/World_generation)) | Knowledge is "at the heart of decision-making by historical figures"; non-histfigs know nothing until told | Legends mode (figures, sites, artifacts, codices, regions, civilizations, structures, "Chronicles by age"); art in adventure mode; quest log ([Legends](https://dwarffortresswiki.org/Legends); [Art](https://www.dwarffortresswiki.org/index.php/Art)) | Timestamped per-entity lists; XML dump has 14 collections under `df_world` (`historical_figures`, `historical_events`, `historical_event_collections`, `historical_eras`, `artifacts`, `entities`, ...), "1 GB or more" ([XML dump](https://dwarffortresswiki.org/index.php/XML%20dump)); `Reveal All Historical Events` defaults YES; `Cull Unimportant Historical Figures` turns dead minor figures into "an unknown creature" ([Advanced world generation](http://dwarffortresswiki.org/index.php/Advanced_world_generation)) |
| **Caves of Qud** ([Sultan histories](https://wiki.cavesofqud.com/wiki/Sultan_histories)) | Five procedural sultans (+ fixed Resheph); 10-22 life events written as "gospels" from the sultan's state by a Tracery-like grammar; relics, historic sites, statues and cults point back to events ([Historic site](https://wiki.cavesofqud.com/wiki/Historic_site); [Relic](https://wiki.cavesofqud.com/wiki/Relic)) | Gospels appear on shrines, paintings, engravings; the journal sorts them chronologically; snippets are traded in the water ritual for faction reputation | Neither: events are random then rationalised — "there's no logic behind the choice of events... the effect precedes its cause" ([Grinblat et al.](https://freeholdgames.com/papers/Generation_of_mythic_biographies_in_Cavesofqud.pdf)); guarantees (origin, ascension, one event per new historic region, death, three friendly factions) keep content reachable | No per-agent belief; NPCs have fixed factions and trade lore | Journal plus shrines, relics and historic sites | Journal tabs; relics/sites tied to events; many generated regions unreachable ([World generation](https://wiki.cavesofqud.com/wiki/World_generation)); [GDC talk](https://gdcvault.com/play/1024990/Procedurally-Generating-History-in-Caves) |
| **Ultima Ratio Regum** ([IndieDB](https://www.indiedb.com/games/ultima-ratio-regum/news/procedural-history-generation)) | ~2,000+ years, ~40 civilizations, religions, languages, myths; eight history categories: colonies, conflicts, cults, disasters, discoveries, individuals, religions, settlements | "Any NPC mentioned in a history who is still alive will spawn in game, any weapon mentioned will appear somewhere"; NPCs talk about rulers, religions, books, relics, artworks ([0.8 update](https://www.markrjohnsongames.com/2019/02/09/ultima-ratio-regum-0-8-finale-update-i/)) | Constructive templates; generators feed each other ("chains of meaning") under constraints such as forbidding a theocracy from adopting religious freedom ([Gamedeveloper](https://www.gamedeveloper.com/design/the-10-year-journey-of-ultima-ratio-regum-the-culture-generating-roguelike)) | "Incomplete information where both the player, and NPCs, must make judgements about the opinions of others based on the data they possess" ([doi:10.11141/ia.40.9](https://doi.org/10.11141/ia.40.9)); NPC knowledge is content availability, not fallible belief | Encyclopedia entries unlock on discovery (a city's history appears once you find the city) | Multi-tier encyclopedia; living NPCs, items and places as history carriers |
| **King of Dragon Pass** ([Overview](https://www.a-sharp.com/kodp/overview.html)) | Clan saga over generations from 560+ hand-written situations ([FAQ](https://a-sharp.com/kodp/ifaq.html)); questionnaire sets ancestral expectations; myth knowledge marked ⊝/⊜, required for heroquests | The Saga screen "will omit personal details or less significant aspects of events, so the saga is not a detailed record"; saved yearly before Sacred Time; the Saga screen is the restore menu ([Manual](https://a-sharp.com/files/KoDP-Manual.pdf)) | Scripted scenarios with parameterised outcomes and event chains; the saga emerges from choices | No model of what individual NPCs know | Saga screen (emailable), Lore screen, Sacred Time omens | Save per year; saga as text file; breaking ancestral expectations drains clan magic ([Clan Creation](https://kingofdragonpass.fandom.com/wiki/Clan_Creation)) |
| **Microscope, Kingdom, The Quiet Year** | Microscope: Periods, Events in Periods, Scenes in Events, Light/Dark tone, Palette of allowed/banned elements, Focus, Legacies ([PDF](http://itgs.pbworks.com/w/file/fetch/143444790/Microscope%20RPG.pdf)). Kingdom: Power decides, Perspective predicts, Touchstone speaks for the people; Crossroads/Crisis clocks; Legacy eras ([lamemage](https://www.lamemage.com/kingdom/); [Legacy](https://arsludi.lamemage.com/index.php/1868/your-kingdoms-legacy/)). The Quiet Year: 52 cards = 52 weeks, events drawn on a wordless shared map, project dice, Contempt tokens, unresolved discussions ([site](https://buriedwithoutceremony.com/the-quiet-year); [rules](https://www.rulespal.com/the-quiet-year/rulebook)) | Shared tabletop record only; no hidden state | Authored by players | None | By the shared record | Timeline cards/map; Microscope's only hard rules are "Don't contradict what's already been said", relate to the Focus, don't use the banned column; no exact dates; players declare outcomes, not just starts |

- Dwarf Fortress is the only surveyed game where an agent's timestamped knowledge list is
  described as feeding its decisions. Its failures are instructive: stale rumors
  about dead creatures linger until someone spreads the news
  ([Bug #13364](https://dwarffortressbugtracker.com/view.php?id=13364)),
  and the XML dump of a long history is unreadable without Legends mode.
- Caves of Qud is the opposite: history is richly materialised as relics and sites,
  but its causal statements are post-hoc rationalisation.
- Microscope's non-contradiction invariant mirrors the simulation's record/override
  journal: new facts must be inserted without invalidating past observations, or
  the branch must be explicit.

---

## Grand strategy: secrets, institutions, rivals

| Game | Modelled | Travel / hiding | Emergent or scripted | AI / hidden info | Player learns | Data structures / UI |
|------|----------|------------------|-----------------------|-------------------|----------------|------------------------|
| **Crusader Kings II** ([Plot](https://ck2.paradoxwikis.com/index.php?mobileaction=toggle_view_desktop&title=Plot)) | Plots: leader, backers, plot power; discovery by target intrigue; assassination attempts 25%/50% discovery; targets can hide ([Assassination](https://ck2.paradoxwikis.com/index.php?section=9&title=Assassination&veaction=edit)) | Hidden from target until discovered or leaked by backers; paranoids are 10× more likely to suspect a plot | Plots fire by events; scripted consequences | AI rulers use the same plot mechanics; no belief model | Plot screens, intrigue council, event popups | Plot objects; no secret/knowledge system |
| **Crusader Kings III** ([Hooks](https://ck3.paradoxwikis.com/Hooks); [Schemes](https://ck3.paradoxwikis.com/Schemes)) | Secrets (shunned/criminal, severity by doctrine); hooks (weak one-use; strong repeatable, 5-year cooldown, forces acceptance; perpetual); schemes (success chance, phase length, potential, secrecy, breaches, advantage, up to five agents); memories since 1.7 | Secrets from random events or Spymaster Find Secrets; expose or blackmail (shunned -> weak hook, criminal -> strong hook); secret lost if all involved die; discovery on execution = missing secrecy, monthly breach = missing secrecy/10, 5 breaches fail ([Secrecy](https://ck3db.com/concepts/secrecy)); memories fade, kept longer for player-relevant characters ([Dev Diary #105](https://store.steampowered.com/news/posts/?appids=1158310&enddate=1662033633&feed=steam_community_announcements)) | Simulated secrets/schemes; scripted event triggers | Difficulty grants AI rulers resource bonuses ([Game rules](https://ck3.paradoxwikis.com/index.php?title=Game_rules)); no published AI fog-of-war simulation found (uncertain); console has `FogOfWar.Enable`, `know_schemes` ([console](https://ck3db.com/console-commands)) | Event popups, Find Secrets results, character UI, Memory Viewer (memories trigger content, e.g. "an assassin might now actually cite a specific slight") | Secret/scheme records; hooks; memory objects with fade; FAQ: finding out "who knows about who knows about the Secret" "becomes an entire new layer on top!" ([FAQ](https://ck3.paradoxwikis.com/index.php?section=34&title=FAQ&veaction=edit)) |
| **Europa Universalis IV** ([Map](https://eu4.paradoxwikis.com/Map); [Technology](https://eu4.paradoxwikis.com/Technology)) | Map fog of war; envoys/diplomats; eight institutions (Feudalism, Renaissance, Colonialism, Printing Press, Global Trade, Manufactories, Enlightenment, Industrialisation) as province presence plus a country "embraced" flag | You see own provinces, allies'/subjects', bordering provinces, and those with or beside your troops/ships; a dip-tech-30 covert action lifts fog over a foreign nation for 5 years; institutions spread province to province (including one sea zone) if relations are positive, by development; embrace at 10% of autonomy-modified development for 2.5 ducats per remaining development; not embracing costs +1% tech/year to a 50% cap per institution ([Dev Diary 26 May 2016](https://store.steampowered.com/news/app/236850/view/2901963228640945707)) | Institution appearance scripted by date/region; spread emergent over the province graph; no character beliefs | Wiz (Paradox AI programmer): "AI can see through fog of war, but pretends it can't in most cases", plus +1 diplomat, +1 free leader pool, no naval attrition, fewer native uprisings, no diplomatic cost for military access ([compiled post](https://steamcommunity.com/app/236850/discussions/0/648817378385594102/?l=spanish)); patch 1.18 added "AI now has a Fog of War simulation (shared among all enemies of a country)" ([Patch 1.18](https://eu4.paradoxwikis.com/Patch_1.18)) | Map shading; institutions tab; AI behaviour only observable | Per-province presence; country embraced flags; modding shows spread trigger `any_friendly_coast_border_province` and AI `ai_will_do` cost check ([Institutions modding](https://eu4.paradoxwikis.com/index.php?mobileaction=toggle_view_desktop&title=Institutions_modding)) |
| **Victoria 3** ([Interest group](https://vic3.paradoxwikis.com/index.php?mobileaction=toggle_view_mobile&title=Interest_group); [Government](https://vic3.paradoxwikis.com/index.php?section=5&title=Government&veaction=edit)) | No epistemic model. Pops aggregate into interest groups holding 100% of *clout* (marginalised below 4%/5%; powerful above 20%/18%); approval from law stances (±5 from laws, ±20 total); *legitimacy* 0-100 from clout in government, votes and ruler group, levels Illegitimate <25, Unacceptable 25-49, Contested 50-74, Legitimate 75-89, Righteous 90+; below 25 no law passes except by movement; removing a group radicalises 25% of its supporters | No map fog; player sees all national statistics; only scripted events are hidden | State-driven; laws change incrementally with checkpoints; events scripted | AI uses the formulas with tuning constants (`MIN_GOVERNMENT_LEGITIMACY` 25, `LEGITIMACY_PENALTY_FOR_EACH_EXCESS_ENTITY` 20) ([Defines](https://vic3.paradoxwikis.com/index.php?section=37&title=Defines&veaction=edit)) | Full UI and ledgers; legitimacy and approval tooltips | Institutions unlocked by laws, cost Bureaucracy (1 per level per 100,000 population in incorporated states, min 10), affect incorporated states only ([Capacity](https://vic3.paradoxwikis.com/Capacity)); capacities are generation/usage rates with surplus/deficit effects; Education raises literacy in children ([TheGamer](https://www.thegamer.com/victoria-3-government-laws-reforms-institutions-elections/)) |
| **Old World** ([Gameplay](https://mohawkgames.com/oldworld/gameplay/)) | 1,000+ events grant Memories, Traits and Relationships; memories scoped to character, family, religion, tribe or player; opinion bands Friendly 200+, Pleased 100-199, Cautious 0-99, Upset -1 to -99, Angry -100 to -199, Furious -200 or lower ([Opinion](https://oldworld.fandom.com/wiki/Opinion)) | A memory changes the subject's opinion of the player and can precondition later events; 2025 refactor merged five memory types into one `Memory` ([Update #134](https://mohawkgames.com/2025/04/30/old-world-update-134/)) | Hand-written events chosen from an eligible pool each turn; effects create memories that feed later selection | AI nations play the same event-driven game; no belief state | Event popups, opinion breakdown, Memory Viewer | Event grammar: Event Story, Subject, Subject Relations, Options, Bonuses (~120 effects: `AddLeaderRelationship`, `aeAddTraits`, `Memory`/`Forget`, ...) ([WePlayCiv](https://www.weplayciv.com/oldworld/events.html)); Soren Johnson: a new ruler brings "a new set of relationships, memories, and opinions" ([Designer Notes #7](https://www.designer-notes.com/page/7/)) |
| **Stellaris** ([Intelligence](https://stellaris.fandom.com/wiki/Intelligence)) | Intel 0-100 in five categories (Government, Diplomacy, Economy, Technology, Military), five levels each revealing specific items (ruler, ethics, relative power, tech count, fleet power, colonies, starbases, pacts, fleet orders) | Cap = max(base, pacts, trust/2, infiltration); +12/year below cap, -1/year above; when a level drops, data is no longer updated and is "marked as stale, but it will remain available"; first contact 2-3 stages with an envoy, breakthrough chance every 80 days ([Exploration](https://stellaris.paradoxwikis.com/index.php?section=T-1&title=Exploration)); spy networks build infiltration levels (5 + 5×level points per level, +1/day plus 0.0025 per point of target empire size); archaeology 1-7 chapters, 90-day phases, result = die 1-10 + scientist skill + clues - difficulty ([Archaeological site](https://stellaris.paradoxwikis.com/index.php?mobileaction=toggle_view_desktop&title=Archaeological_site)) | Intel computed; archaeology and first-contact events are scripted text with random outcomes | "AI empires always take twice as long" at archaeology; no other belief model | Intel panels, first-contact screens, archaeology windows, operation reports | Five intel categories × five levels; stale flags; infiltration level; archaeology chapter/clue state |
| **Total War** | Shroud per region: covered (land, settlements, characters hidden), seen (land and settlements shown, characters not), visible; religion/corruption percentages spread by armies, heroes, buildings, commandments | Armies, fleets and agents reveal immediate surroundings; a spy in a settlement "starts to build up a spy network" and "after the third turn the spy has a chance of seeing all units within the region", max info tied to spying attribute ([NTW advice](https://wiki.totalwar.com/w/Loading_Screen_Advice_(NTW).html)); corruption is a zero-sum split with untainted, does not affect diplomacy by itself, lowers public order ([Corruption](https://wiki.totalwar.com/w/How_Corruption_Works_in_Total_War:_WARHAMMER)) | Scripted spread sources with emergent percentages | API exposes `cm:disable_movement_for_ai_under_shroud(player faction, ai faction)`, removing AI action points only while hidden under the player's shroud ([modding docs](https://chadvandy.github.io/tw_modding_resources/WH2/campaign/episodic_scripting.html)), implying the AI normally acts under the shroud (inferred from the API, not a developer statement) | Shroud on the map; province corruption panel | Region shroud flags; corruption percentages |
| **Civilization VI** ([Visibility](https://civilization.fandom.com/wiki/Diplomatic_Visibility_and_Gossip_(Civ6)); [Espionage](https://civilization.fandom.com/wiki/Espionage_(Civ6))) | Sight radius (2 tiles by default, blocked by hills, woods, rainforest, mountains; fog still shows terrain and known immobile structures such as cities — [Sight](https://civilization.fandom.com/wiki/Sight_(Civ6))); Diplomatic Visibility five levels (None, Limited, Open, Secret, Top Secret), each revealing specific info and gossip items; tech/civic trees | Sources: trade route +1, delegation/embassy +1, Listening Post +1/+2, alliance, Printing tech (unlocks all levels from the Renaissance); higher visibility than an opponent gives +3 combat strength per level difference (max +12); gossip is attributed ("Our traders heard that..." vs "An allied friend tells us that..."); spies travel to any revealed non-allied city and run district-bound missions with a briefing showing duration, success/failure, capture/kill chances; Gain Sources gives +2 spy levels for 24 turns; discovered spies need an escape route | Visibility computed; gossip and spy missions are scripted triggers | AI bonuses at higher difficulty are documented; whether the AI mirrors visibility is not documented here (uncertain) | Visibility panel lists level, factors, info at this level and at the next; gossip reports; mission briefings | Per-leader access level; spy mission objects |

- **Secrets as a lifecycle** (CK3): acquire -> discover (secrecy/breach
  arithmetic or event) -> expose or blackmail -> hook. A weak hook modifies an
  acceptance roll; a strong hook forces it. Higher-order knowledge is the layer CK3
  declined.
- **Diffusion as a graph** (EU4): per-province presence spreads through a neighbour
  graph with modifiers and an "embraced" flag, producing path-dependent
  development with no beliefs at all.
- **Legitimacy as a structural calculation** (Victoria 3) and **memory as a
  trigger** (Old World, CK3) let history change the present without an epistemic
  layer: change the political state, or attach event memories later content reads.
- **Intel tables** (Stellaris, Civ VI, Shadow Empire, Terra Invicta, Aurora) are
  the most reusable pattern for the GM's Facts view: a per-entity numeric level, a
  table of what each level reveals, named sources, decay, and thresholds where new
  actions become possible.

---

## Agent-level simulations

| System | Modelled | Travel / hiding | Emergent or scripted | AI / hidden info | Player learns | Data structures / UI |
|--------|----------|------------------|-----------------------|-------------------|----------------|------------------------|
| **RimWorld** ([Social](https://www.rimworldwiki.com/wiki/Social)) | Per-pawn opinions and social interactions (chitchat +0.66, deep talk +15, slighted -5, insulted -15, kind words +15) with durations and stack limits; compatibility changes chances; low opinion raises insults and social fights; ideoligions are 1-4 memes plus precepts ([Ideoligion](https://www.rimworldwiki.com/wiki/Ideoligion)) | No event knowledge, records or news; thoughts are timed mood modifiers ([Thoughts/Memory Social](https://www.rimworldwiki.com/wiki/Thoughts/Memory_Social)) | Emergent local interactions; world generation places factions and settlements with a relationship matrix but simulates no history | Pawns use the same opinion state the player sees | Social tab shows every pair's opinion | Pairwise opinion values, timed thought stacks, per-pawn stack limits |
| **Shadow Empire** ([Manual v1.09](https://www.matrixgames.com/amazon/PDF/SE/Shadow_Empire_Manual_EBOOK.pdf)) | Recon on regimes, zones and hexes; Regime Profile: nine scores in three groups (Democracy/Autocracy/Meritocracy; Enforcement/Commerce/Government; Fist/Mind/Heart), each suppressing one other and taking half the damage | Regime recon 1-10 and 50 reveal existence, leader/culture, tech level, political system, factions, profile, feats, wars, detailed factions, AI intentions (certain at 50), economy/military estimates, statistics tab; sources: spies (2 each), open contact 20, embassy 40, cultural exchange 60, trade/free trade/free movement 10/20/30, scientific cooperation 5/10/15, non-aggression/friendship/victory pacts 5/10/15, protector/client 20/40; zone recon 0/1/2/5/10/15/30; hex recon 1/40/400 ("spot units", "fuzzy details", "100% sure"); spies can be lost by security, governor skill, tradition (§5.14) | Stratagem cards and turn-driven decisions | How the AI's own knowledge is limited is not documented (uncertain) | Recon-gated map: estimated borders are straight lines where knowledge is weak ([community guide](https://www.youtube.com/watch?v=ZOk4XTe6c5g)); regime info panel | Regime/zone/hex recon point counters; Regime Profile scores and feats |
| **Aurora 4X** ([Reference Archive](https://aurora4x-reference.vercel.app/ship-power-class-detection/); [Manual §11.1](https://erikevenson.github.io/aurora-manual/11-sensors-and-detection/11.1-thermal-em-signatures.html)) | Emission-based detection: passive range `250,000 * sqrt(sensitivity * signature)` km; active range `M * (C/R)^2` km below resolution, else `M`; jamming multiplies by `0.75^(J-K)`; thermal from speed/engine power (idle = 5% of size in HS); EM from active sensors (`strength * size * resolution`), shields (`30 * strength`); only the strongest source at a location counts | ELINT catalogue records an alien sensor's strength, resolution and range; points accumulate at `sub-pulse seconds / 86400 * Intelligence multiplier`; detailed range/resolution shown only above 100 points; full class revelation sets active-sensor entries to 500 points ([ELINT](https://aurora4x-reference.vercel.app/sensor-contacts-and-class-observation/)); a contact gives strength and location "but nothing else" ([EM Sensor](https://www.aurora4x.net/wiki/index.php/EM_Sensor)) | Computed every pulse from emissions | Same sensor equations for contact processing; no documented AI belief or cheat model (uncertain) | Contact list plus sensor-intelligence catalogue | Contact tracks; per-race sensor catalogue records with intel points; "seeing makes you visible" because active sensors emit |
| **Terra Invicta** ([Councilors](https://wiki.hoodedhorse.com/Terra_Invicta/Councilors)) | Councilors with eight attributes (Persuasion, Investigation, Espionage, Command, Administration, Science, Security, Loyalty) running missions against nations, control points, orgs, habs, ships and other councilors; public opinion is an ideology distribution per nation ([Public Opinion](https://wiki.hoodedhorse.com/Terra_Invicta/Public_Opinion)); control points (1-6 by GDP) split a nation's resources ([Nations](https://wiki.hoodedhorse.com/Terra_Invicta/Nations)) | After every mission each other faction rolls to detect the councilor: 10% intel normal (location), 25% critical (faction and identity); detection awareness is its own roll and remembered; Go to Ground erases it (formulas in a [community guide](https://steamcommunity.com/sharedfiles/filedetails/?id=2879336307)); intel gates missions: <10% nothing; ≥10% location (investigate); ≥25% faction/identity (assassinate, detain); ≥50% stats and orgs; ≥75% current mission; 100% loyalty; intel decays when not targeted for a turn; alien detection is gated behind researched technologies ([Investigate Councilor](https://wiki.hoodedhorse.com/Terra_Invicta/Investigate_Councilor)) | Mission-based turns with contested rolls | Detection/intel applies to all factions by design; whether AI factions face identical restrictions is undocumented (uncertain) | Intel percentages and mission targets from current knowledge; public opinion panel | Per-faction intel percentage per target; detection/awareness flags; control points; ideology distribution |
| **Suzerain** ([Neoseeker](https://www.neoseeker.com/suzerain/guides/Decision_Prompts_Guide_and_List)) | Hidden state: visible Economy and Budget; hidden Alignment (Democratic, Capitalist, Sollist, Malenyevist), Unrest and Public Opinion; per-character and Bludish opinion; 350+ tracked choices ([Articy](https://www.articy.com/en/showcase/suzerain/)) | Newspapers and government reports are biased channels: polling report bands change with media control ("Very High" at opinion ≥28 with free media, ≥20 with censored media) while the underlying value is unchanged; scandal exposure depends on who can leak it and severity is subtracted from Public Opinion ([Neoseeker, Ch. 4 Turn 9](https://www.neoseeker.com/suzerain/walkthrough/Chapter_IV_-_Checkmate_-_Turn_9)) | Fully scripted; "no single action... brings the country to its knees as all major consequences are dependent on a string of choices" ([Articy](https://www.articy.com/en/showcase/suzerain/)) | No model of NPC knowledge | Scenes, reports, newspapers, Country Overview; newspapers styled by organisation ([Steam](https://store.steampowered.com/news/posts/?appids=1207650&enddate=1597973398&feed=steam_community_announcements)) | Hidden numeric variables plus per-chapter conditions; news flags and report pages |
| **Cultist Simulator** ([talk](https://gameindustrylibrary.com/documents/cultist-simulator-designing-an-experimental-game-for-commercial-success)) | The player's epistemic state is the game state: no tutorial by design; knowledge is cards: lore fragments of nine principles with levels, combined, downgraded or subverted through the Study verb with challenge requirements ([Lore](https://cultistsimulator.fandom.com/wiki/Lore); [Study](https://cultistsimulator.fandom.com/wiki/Study)) | Hidden recipes and aspects; aspects are "the scraps of knowledge beneath the skin of the world" ([Weather Factory](https://weatherfactory.biz/march-1-eliot/)) | Scripted recipes over card state | NPCs are cards; no agent knowledge | By experimentation; aspects are shown on cards in the workspace | Card/aspect tags, verb slots, timers; design rules: "don't simulate where you can imply", "show your mechanics to your players", "lean into your limitations" |

- **RimWorld** is the cheap end: a local social graph with timings, weights, stack
  caps and compatibility produces emergent drama, but it is memory of
  *interactions*, not knowledge of *events*.
- **Shadow Empire** is the best public example of explicit, table-driven recon whose
  levels change what the map shows, though it is player-facing only.
- **Aurora 4X** makes detection physically explainable: emissions decide visibility,
  active sensors increase your own footprint, ELINT accumulates a partial catalogue
  with a display gate.
- **Terra Invicta** gates *actions* on intel, has mutual detection with awareness,
  and public opinion as a belief-like distribution updated by a probabilistic
  propaganda algorithm.
- **Suzerain** is the closest commercial analogue of truth/record/telling: hidden
  state, biased media and reports, display bands that depend on who controls the
  telling.
- **Cultist Simulator** proves "what the player knows" can be the primary resource
  and be legible without a tutorial, but no agent in it knows anything.

---

## Research systems: explicit belief and propagation

| System | Belief representation | Propagation / decay / error | Strength | Weakness |
|--------|------------------------|-------------------------------|----------|----------|
| **Talk of the Town** (Ryan, Mateas, Wardrip-Fruin, AIIDE 2015; [doi:10.1609/aiide.v11i3.12825](https://doi.org/10.1609/aiide.v11i3.12825); [PDF](https://jamesryan.computer/papers/2017_ryan_simulating_character_knowledge_phenomena_in_talk_of_the_town.pdf)) | Ontology of mental models (one per person/place); belief facets store value, linked model, **predecessor**, **evidence list**, **strength** (sum of evidence strength), **accuracy** | Nine evidence types: origin (reflection, observation, transference, confabulation, lie), propagation (statement, eavesdropping), deterioration (mutation), termination (forgetting); evidence has source, location, time, decaying strength; salience decides what is observed, discussed, forgotten; first evidence is adopted, retelling strengthens the teller's belief, weaker contradictory evidence becomes a candidate until stronger evidence arrives; lies stored as lies but treated as statements by the recipient | Most complete blueprint for per-agent belief with provenance, confidence and fallibility | Hand-authored ontology, salience knowledge base, mutation schema; small-town scale |
| **Grapevine** (2010; [doi:10.1145/1822348.1822361](https://doi.org/10.1145/1822348.1822361)) | Beliefs of order 0/1/2; belief matrix per event: diagonal = own certainty, off-diagonal = "A's certainty that B knows the event" (0.0-1.0; >0.9 counted true, <0.1 false) | Gossip generates dialogue and updates matrix values; contradictory information reconciled into a floating-point value | Clean formalisation of "who knows who knows" | Small-scale generator with fixed event types |
| **Elsinore / Dynamic Epistemic Logic** ([CEUR-WS Vol-2862](https://ceur-ws.org/Vol-2862/paper17.pdf)) | Formal epistemic state of characters; DEL belief update | Offloads "the manual effort of managing the knowledge effects of information sharing between characters" | Formal guarantees for epistemic consistency | Needs an authored epistemic model; no scale claim |
| **Storylets / quality-based narrative** (Failbetter; Emily Short; [Beyond Branching](https://emshort.blog/2016/04/12/beyond-branching-quality-based-and-salience-based-narrative-structures/); [Storylets](https://emshort.blog/2019/11/29/storylets-you-want-them/)) | Content + prerequisites over global qualities + effects on qualities; alternatively salience-based selection | Nothing propagates; qualities are omniscient global state | Cheap to add interlocking content; storylets can reference each other's state | "The connection between resource-acquisition and resource-use is often up to the player, and you may not even remember what the chain of causality is" (Short); no per-agent belief |
| **Generative Agents** (Park et al., UIST 2023; [arXiv:2304.03442](https://arxiv.org/abs/2304.03442)) | Memory stream of timestamped observations; retrieval score = recency (0.995 decay per sandbox hour since last retrieval) + importance (1-10) + relevance (embedding cosine); reflections synthesised when summed importance crosses 150, citing evidence records, forming trees | No forgetting of the stream itself, only retrieval decay; documented failures include retrieval omitting or embellishing facts ([alphaXiv summary](https://www.alphaxiv.org/abs/2304.03442)) | Reusable memory-object shape and retrieval formula even without an LLM | LLM-dependent and non-deterministic |

Related: a reputation system where agents share the highest-value event in
memory when they meet, refreshing timestamps
([doi:10.1609/aiide.v13i1.12950](https://doi.org/10.1609/aiide.v13i1.12950));
"Explicit Knowledge Programming for Computer Games"
([AIIDE](https://ojs.aaai.org/index.php/AIIDE/article/download/18686/18462/22289)).

---

## Mechanisms to borrow or avoid (catalogue)

| Mechanism | Seen in | How it works | Fit for the simulation |
|-----------|----------|--------------|--------------------|
| Truth vs record vs telling | DF (events vs art/books vs rumors), Suzerain (hidden stats vs reports/news), KoDP (state vs saga) | Event log is authoritative; records are partial artifacts; tellings are per-agent and lossy | Direct match for vision §6 and the GM Facts view |
| Per-agent knowledge store | DF `Knowledge`; Talk of the Town belief facets | Entity + fact + known/unknown (+ evidence, strength, timestamps) | Core need; aggregate the unnamed |
| Evidence / provenance | Talk of the Town; the simulation journal requirement | Belief keeps evidence with source, time, strength | Answers "why did they believe that"; cap or summarise |
| Secrets with knowers | CK3 secrets/hooks | Secret object, severity by doctrine, discovery via spymaster/events, expose or blackmail | Useful for courts; keep a knowers set, not a full web |
| Graduated intel per entity | Stellaris; Civ VI; Shadow Empire; Terra Invicta; Aurora ELINT | Numeric level -> set of revealed fields; sources and decay rules | Good GM UI and AI-belief granularity |
| Discovery-gated actions | Terra Invicta; Stellaris; EU4 institutions | You cannot act on what you have not learned | Matches "agents act on beliefs" |
| Diffusion over a graph | EU4 institutions; Total War corruption; DF rumors; Civ gossip | Neighbour-to-neighbour spread by a scalar | Cheap and emergent for culture, technology, news |
| Memory decay / salience | CK3 memory fade; DF rumor fade; Talk of the Town forgetting; Generative Agents recency | Scores decay and low ones drop; player-relevant characters kept longer | Required by the storage budget |
| History as event log | DF `historical_events`; URR histories; Qud gospels | Typed events with time, place, participants, collection | Directly matches the simulation's journal |
| Physical records in the world | DF engravings/books; Qud shrines/relics/sites; URR NPCs and books | History materialised as discoverable objects | Records are partial and discoverable |
| Revelation / debug UI | DF Legends + Reveal All; CK3 Memory Viewer; Old World Event Browser; console commands | Categorised browsers over events/entities | GM needs truth/record/belief filters and provenance |
| Belief with predecessor | Talk of the Town | A replaced belief points to its predecessor | Explains why an agent changed its mind |
| Discovery arithmetic for secrets | CK3 | Discovery on execution = missing secrecy; monthly breach = missing secrecy/10; 5 breaches fail | Cheap tunable "leak rate" for secrets |
| Memory viewer with fade and export | CK3 (1.7 Memory Viewer, clipboard export); Old World (Memory Viewer, Event Browser) | Show what an entity remembers, let it fade, use it to trigger content | Useful for the GM's "why" view |

---

## Common failures and limitations

1. **Unbounded event logs.** DF's Legends XML dump can exceed 1 GB. Mitigations
   seen: culling unimportant dead figures, memory fading in CK3 and Old World,
   categorised browsers. The simulation must answer with aggregation, checkpoints and
   journal replay, not storing every step.
2. **Opaque AI and hidden asymmetries.** EU4's AI "can see through fog of war, but
   pretends it can't in most cases", and only patch 1.18 gave it a shared FoW
   simulation. Stellaris uses a flat multiplier (AI archaeology twice as long). CK3
   difficulty is resource bonuses. An AI that acts on knowledge its agents lack
   breaks causal answers.
3. **Players see summaries, not state.** KoDP's saga "omits personal details";
   Suzerain's news and reports are biased channels. A GM needs to drop into truth,
   record and telling separately.
4. **Information exists only for the player, not for NPCs.** Victoria 3 pops have no
   belief state; RimWorld pawns have opinions and timed thoughts but no knowledge of
   events. Dwarf Fortress gives historical figures knowledge that matters, yet
   non-histfigs are blank slates.
5. **History as flavour text rather than causal state.** Caves of Qud admits "the
   effect precedes its cause". Dwarf Fortress warns a simulation log needs
   "post-processing or investigation" and can be "boring" without enough dynamics.
   CK3 memories mainly trigger authored content; Old World memories trigger later
   events but are true-state flags.
6. **Stale or irrelevant knowledge.** DF NPCs stay "troubled" by dead creatures until
   told ([Bug #13364](https://dwarffortressbugtracker.com/view.php?id=13364));
   Stellaris marks data stale but keeps showing it. Model both "what was true" and
   "now believed".
7. **No model of who knows what about whom.** CK3's FAQ calls it "an entire new layer
   on top"; Grapevine shows it at small scale. Keep the data shape (belief owner +
   subject) ready even if higher-order beliefs come later.
8. **Content-authoring edge cases.** URR forbids incoherent combinations (a
   theocracy adopting religious freedom); Qud adds guaranteed events so historic
   regions are reachable. The simulation's journal requirement will produce the same
   edge-case load; write consistency rules explicitly.
9. **Determinism vs save-scumming.** None of the surveyed games offers byte-identical
   replay from a seed; CK3's console exposes information controls like `know_schemes`
   and `FogOfWar.Enable`. Usable patterns are seeded generation (DF, Qud, URR) plus
   journal/checkpoint replay.
10. **Discovery as a UI toggle.** Dwarf Fortress defaults `Reveal All Historical
    Events = YES`, and Stellaris lets the player read most intel. Terra Invicta's
    discover-before-targeting and URR's unlock-on-discovery encyclopedia are better
    models for the player view; the GM wants a "show everything with provenance"
    switch.

---

## Comparison table

| Game / system | Information model | Strengths | Weaknesses |
|-----------------|--------------------|-----------|------------|
| **Dwarf Fortress** | Histfig knowledge lists; timestamped rumors at individual, site government, site culture and civilization levels; art and books as records; Legends browser; XML dump | Closest to truth/record/telling; NPC decisions use knowledge; physical records; culling and reveal options | Boolean knowledge, almost no false belief; huge logs; stale rumors; non-histfigs blank |
| **Caves of Qud** | Sultan gospels generated then rationalised; revealed via shrines, paintings, NPCs; journal sorted chronologically; relics and historic sites | History materialised in the world; journal is a record | Explicitly non-causal; no per-agent belief; many regions unreachable |
| **Ultima Ratio Regum** | Eight history categories in an encyclopedia unlocked on discovery; living NPCs, items and places exist in the world | History bound to discoverable objects and living NPCs | Constructive template history; no belief state |
| **King of Dragon Pass** | Scripted events + state; lossy generated Saga; myth-knowledge markers; questionnaire sets expectations | Saga vs state split; myth knowledge as resource; expectations constrain later play | Narrative report only; no queryable causal graph; no NPC knowledge |
| **Microscope / Kingdom / The Quiet Year** | Shared timeline or map record; non-contradiction invariant; roles and clocks | Clean invariants for editing history; record equals state | Tabletop only; no hidden information or per-agent belief |
| **Crusader Kings II** | Plots with backers, plot power, discovery by intrigue; assassination discovery; hiding | Cheap political intrigue; plots are events with consequences | No secrets/knowledge system; no belief model |
| **Crusader Kings III** | Secrets, hooks, schemes (secrecy, breaches, advantage, agents), memories with fade and viewer | Secret lifecycle; discovery via spymaster/events; memory viewer; explicit refusal to model higher-order knowledge | "Who knows what" not modelled; memories are true-state content triggers; AI knowledge undocumented |
| **Europa Universalis IV** | Map fog of war; institutions spreading province to province; AI shares a FoW simulation (1.18) | Emergent diffusion; documented AI asymmetry; legible institution UI | No beliefs; AI sees through FoW; embraced/not is binary |
| **Victoria 3** | No epistemic model; pops -> interest groups (clout) -> legitimacy; institutions/capacities; literacy | Structural political state with transparent formulas | No beliefs or knowledge; history only as current state |
| **Old World** | 1,000+ events -> Memories/Traits/Relationships -> later events; memory scoped to five subject types; opinion bands; memory viewer | Compact causal event-memory loop; inspectable memories trigger content | Memory is true-state, not belief; no record/telling split |
| **Stellaris** | Intel 0-100 in five categories with five levels; sources, caps, decay, stale markers; first-contact stages; spy networks; archaeology chapters | Clear "what you know at each level and from what source"; discovery gates actions | Intel about empire stats, not beliefs; AI asymmetry is one multiplier; no misinformation |
| **Total War** | Shroud covered/seen/visible; agents reveal proximity; spies build networks over turns; corruption/religion percentages | Readable shroud; agent build-up time; public-order consequences | AI not subject to the shroud (inferred); no beliefs or records |
| **Civilization VI** | Sight radius; five Diplomatic Visibility levels with specific info and gossip by source; spy missions and briefings; tech/civic trees | Explicit access -> info -> sources table; gossip names its source; visibility affects combat | No beliefs; AI does not mirror visibility; per-leader scalar |
| **RimWorld** | Per-pawn opinions and timed thoughts; social interactions with weights, durations, stack caps; ideoligion memes/precepts; no event knowledge | Cheap local social graph produces emergent drama | No macro history, no epistemology, no asymmetry |
| **Shadow Empire** | Recon levels on regimes (1-10/50), zones (0/1/2/5/10/15/30), hexes (1/40/400); sources from spies, diplomacy, pacts; Regime Profile (nine scores with dominance); map estimates as straight lines | Table-driven graduated knowledge; recon changes what the map shows | Thresholds are gamey; player-only knowledge; AI knowledge undocumented |
| **Aurora 4X** | Emission-based thermal/EM/active sensors; passive `250000*sqrt(S*T)`, active `M*(C/R)^2`; ELINT intel points with 100-point display gate and 500-point class reveal; contacts give strength and location only | Explainable detectability; "seeing makes you visible"; partial-spec catalogue | No beliefs; military sensors only |
| **Terra Invicta** | Intel % per target with thresholds 10/25/50/75/100 gating missions; detection vs espionage rolls; detection awareness; public opinion as ideology distribution; control points | Intel gates actions; mutual detection; belief-like public opinion | Intel about stats/loyalty, not a web of beliefs; AI symmetry undocumented |
| **Suzerain** | Hidden variables (Alignment, Unrest, Public Opinion); reports and newspapers as biased channels; report bands shift with media control; scandal leaks by source | Explicit truth vs telling separation; media bias as a channel | No simulation of NPC knowledge; heavily scripted |
| **Cultist Simulator** | Player epistemic state = card/aspect inventory; lore levels; hidden recipes; no tutorial | Epistemic state can be the core resource; visible aspects | No agents' knowledge or belief propagation |
| **Talk of the Town** | Mental-model ontology; belief facets with value, predecessor, evidence list, strength, accuracy; nine evidence types; salience; mutation; lies | Most complete belief model with provenance and fallibility | Small scale; hand-authored ontology/salience; no performance claim |
| **Grapevine** | Belief matrices: own certainty plus "A believes B knows" (0-1) | Formalises higher-order knowledge | Small gossip generator; fixed event types |
| **Elsinore (DEL)** | Dynamic Epistemic Logic for belief update and information sharing | Formal guarantees for epistemic consistency | Needs an authored epistemic model; no scale claim |
| **Storylets / QBN** | Content + prerequisites + effects over global qualities; optional salience-based selection | Flexible interlocking narrative; cheap to add content | Qualities are global/omniscient; causal chains can be invisible |
| **Generative Agents** | Memory stream with timestamps; retrieval = recency (0.995 decay) + importance + relevance; reflections cite evidence | Reusable memory-object shape and retrieval formula | LLM-dependent, non-deterministic; documented retrieval omissions/embellishments |

---

## What matters for a simulation

### Mechanisms worth borrowing

1. **Per-agent knowledge with provenance, not a global "player knows" flag.** DF's
   timestamped per-entity `Knowledge` is the minimal version; Talk of the Town's
   belief facet (evidence list, strength, accuracy, predecessor) is the fuller one.
   Store beliefs for named agents, aggregate the rest, and give every stored belief
   an owner, subject, value, confidence and evidence reference.
2. **Three explicit layers with conversion rules:** truth (journal events), record
   (documents, engravings, chronicles — with authors and omissions), telling (what
   an agent heard, with source and drift). No surveyed game implements all three as
   queryable layers.
3. **Knowledge as a gate on action, not just display.** Terra Invicta's intel
   thresholds unlock missions; Stellaris's infiltration gates operations; EU4's
   10%-of-development rule gates embracing an institution. If an agent can act on
   something, its belief state should be the reason.
4. **Evidence-based belief with decay and salience.** Generative Agents' memory
   object and recency/importance/relevance score, CK3/Old World memory fade, and
   Talk of the Town's "retelling strengthens the teller's own belief" are reusable
   at different scales.
5. **History materialised in the world.** Qud's relics and historic sites, DF's
   engravings and books, URR's living NPCs: every event worth remembering should
   leave a discoverable physical record, possibly inaccurate.
6. **A documented incomplete-information table for the GM:** "at intel level X you
   know Y, from sources Z". The GM's view should be the union with provenance, plus
   per-agent views to answer "who knows this?".
7. **Deliberate discovery arithmetic for secrets.** CK3's monthly breach chance =
   missing secrecy / 10, fail at 5 breaches, is a simple tunable mechanism for
   "how likely is a secret to leak".
8. **A non-contradiction invariant for edits.** Microscope's only hard rule,
   "don't contradict what's already been said", is the natural constraint for GM
   overrides and for inserting detail into generated history; when a retcon does
   contradict an observed fact, the simulation branches (vision §5).
9. **Revelation and debug tooling as part of the model.** DF's Reveal All, CK3's
   Memory Viewer, Old World's Event Browser and console commands show how
   developers inspect their own world state. Build the truth/record/telling
   inspector early.
10. **Culling and aggregation policies.** DF culls unimportant dead figures (and
    calls them "an unknown creature"); CK3 keeps memories longer for player-relevant
    characters; EU4's AI shares a FoW simulation among enemies. The simulation's storage
    budget needs the same explicit "what we forget" policy, recorded as such (a fact
    can be true but unrecorded).

### Pitfalls to avoid

- **Prose claiming causes the simulation never computed** (Qud's "effect precedes
  its cause"). Every record or telling must derive from a computed event, or be
  marked as an authored myth whose truth status the simulation knows.
- **AI omniscience.** EU4's "AI can see through fog of war, but pretends it can't"
  is the anti-pattern; agents act on beliefs.
- **Knowledge that exists only in the player UI.** If NPCs have no beliefs, "what
  happens when I rob the merchant" becomes scripted, not causal.
- **Unbounded event logs** (DF's 1 GB XML). Keep typed events, aggregate, snapshot,
  replay from checkpoints.
- **Stale knowledge shown as current.** Mark it stale or decay it (DF bug #13364;
  Stellaris stale tags).
- **Modelling higher-order knowledge prematurely.** CK3 declined it; Grapevine
  shows its cost. Start with owner -> subject beliefs.
- **Records that are neither discoverable nor linked to world objects**, so history
  becomes a report nobody reads.
- **Hiding the truth from the GM.** Suzerain hides Alignment/Unrest/Opinion and
  works because its reports are rich; a GM must be able to inspect hidden values
  directly.

### Where the simulation differs from these games

| Dimension | These games | the simulation |
|-----------|--------------|-----------|
| Primary viewer | One player with fog of war or full view | A GM who can inspect truth, record and telling for any fact and ask "who knows?" |
| Goal of history | Flavour, campaign dynamism, narrative | Causal answers: who lives there, what they depend on, what they know, what happens if we change something |
| Determinism | Save/load, random rolls, no byte-identical replay | Seeded, snapshot + journal replay, same bytes on one architecture |
| Time and detail | One turn/day tick | Coarse world history plus fine locality, with time steps driven by information travel speed |
| Beliefs | Rarely modelled; AI often omniscient | Per-agent beliefs required to explain decisions and themselves overridable state |
| History editing | Save scum, console cheats, mods | First-class overrides with a bill, branching after observation, a repair ladder with ambiguous explanations |
| Myth | Cosmetic or authored | Generated with history, partly false, changing future behaviour |
| Output | Screens and saves | A public datafile, table exports, and a queryable model |
| Scale | Thousands of agents/characters | A planet of coarse samples, fine detail only where agents are or an event refines |

### Open questions to test with prototypes

- What is the smallest belief representation that still answers "who knows this"
  and "why do they believe it"? Start with the Talk of the Town facet minus
  salience; add salience only for named agents.
- Does every event create a record, or only events with a writer or artifact
  present? How are records lost, copied and misread?
- How is a drifted telling represented: confidence decay, a mutation schema, or
  explicit lies?
- How do we prevent an AI decision from depending on state it has no path to know,
  while keeping the code simple (EU4's shared FoW simulation in 1.18 was one
  answer)?
- What is the forgetting policy, and is it visible to the GM (true but unrecorded)?

---

## Annotated source list

- Dwarf Fortress Wiki: [Historical figure](https://dwarffortresswiki.org/Historical_figure), [Knowledge](https://dwarffortresswiki.org/index.php/Knowledge), [Rumor](https://dwarffortresswiki.org/index.php/Rumor), [Legends](https://dwarffortresswiki.org/Legends), [World generation](https://dwarffortresswiki.org/index.php/World_generation), [Advanced world generation](http://dwarffortresswiki.org/index.php/Advanced_world_generation), [Art](https://www.dwarffortresswiki.org/index.php/Art), [XML dump](https://dwarffortresswiki.org/index.php/XML%20dump), [Quest](http://dwarffortresswiki.org/index.php/Quest), [Talking](https://www.dwarffortresswiki.org/index.php/Talking), [Bug #13364](https://dwarffortressbugtracker.com/view.php?id=13364) — histfigs, per-object knowledge, rumors, records, Legends UI, export schema, stale-rumor bug.
- Caves of Qud: [Sultan histories](https://wiki.cavesofqud.com/wiki/Sultan_histories), [World generation](https://wiki.cavesofqud.com/wiki/World_generation), [Historic site](https://wiki.cavesofqud.com/wiki/Historic_site), [Relic](https://wiki.cavesofqud.com/wiki/Relic), [paper](https://freeholdgames.com/papers/Generation_of_mythic_biographies_in_Cavesofqud.pdf), [GDC talk](https://gdcvault.com/play/1024990/Procedurally-Generating-History-in-Caves) — gospel generation, non-causal rationalisation, materialised relics/sites.
- Ultima Ratio Regum: [IndieDB](https://www.indiedb.com/games/ultima-ratio-regum/news/procedural-history-generation), [Gamedeveloper](https://www.gamedeveloper.com/design/the-10-year-journey-of-ultima-ratio-regum-the-culture-generating-roguelike), [doi:10.11141/ia.40.9](https://doi.org/10.11141/ia.40.9), [0.8 update](https://www.markrjohnsongames.com/2019/02/09/ultima-ratio-regum-0-8-finale-update-i/) — history categories, chains of meaning, discovery-gated encyclopedia, living NPCs.
- King of Dragon Pass: [Overview](https://www.a-sharp.com/kodp/overview.html), [Manual](https://a-sharp.com/files/KoDP-Manual.pdf), [FAQ](https://a-sharp.com/kodp/ifaq.html), [Clan Creation](https://kingofdragonpass.fandom.com/wiki/Clan_Creation) — saga as lossy record, myth knowledge, ancestral expectations.
- Tabletop: [Microscope](http://itgs.pbworks.com/w/file/fetch/143444790/Microscope%20RPG.pdf), [Kingdom](https://www.lamemage.com/kingdom/), [Kingdom Legacy](https://arsludi.lamemage.com/index.php/1868/your-kingdoms-legacy/), [The Quiet Year](https://buriedwithoutceremony.com/the-quiet-year), [rules summary](https://www.rulespal.com/the-quiet-year/rulebook) — shared history invariants, records as state.
- CK2: [Plot](https://ck2.paradoxwikis.com/index.php?mobileaction=toggle_view_desktop&title=Plot), [Assassination](https://ck2.paradoxwikis.com/index.php?section=9&title=Assassination&veaction=edit). CK3: [Hooks](https://ck3.paradoxwikis.com/Hooks), [Schemes](https://ck3.paradoxwikis.com/Schemes), [FAQ](https://ck3.paradoxwikis.com/index.php?section=34&title=FAQ&veaction=edit), [Game rules](https://ck3.paradoxwikis.com/index.php?title=Game_rules), [Secrecy](https://ck3db.com/concepts/secrecy), [console](https://ck3db.com/console-commands), [Dev Diary #105](https://store.steampowered.com/news/posts/?appids=1158310&enddate=1662033633&feed=steam_community_announcements) — plots, secrets/hooks, schemes, memories.
- EU4: [Technology](https://eu4.paradoxwikis.com/Technology), [Map](https://eu4.paradoxwikis.com/Map), [Patch 1.18](https://eu4.paradoxwikis.com/Patch_1.18), [Institutions modding](https://eu4.paradoxwikis.com/index.php?mobileaction=toggle_view_desktop&title=Institutions_modding), [Dev Diary 26 May 2016](https://store.steampowered.com/news/app/236850/view/2901963228640945707), [Wiz on AI cheats](https://steamcommunity.com/app/236850/discussions/0/648817378385594102/?l=spanish) — institutions diffusion, map fog, AI asymmetry.
- Victoria 3: [Interest group](https://vic3.paradoxwikis.com/index.php?mobileaction=toggle_view_mobile&title=Interest_group), [Government](https://vic3.paradoxwikis.com/index.php?section=5&title=Government&veaction=edit), [Capacity](https://vic3.paradoxwikis.com/Capacity), [Defines](https://vic3.paradoxwikis.com/index.php?section=37&title=Defines&veaction=edit), [TheGamer](https://www.thegamer.com/victoria-3-government-laws-reforms-institutions-elections/) — clout, legitimacy, institutions, no epistemic model.
- Old World: [Gameplay](https://mohawkgames.com/oldworld/gameplay/), [Update #134](https://mohawkgames.com/2025/04/30/old-world-update-134/), [Designer Notes #7](https://www.designer-notes.com/page/7/), [Event Modding Guide](https://www.weplayciv.com/oldworld/events.html), [Opinion](https://oldworld.fandom.com/wiki/Opinion) — event/memory system.
- Stellaris: [Exploration](https://stellaris.paradoxwikis.com/index.php?section=T-1&title=Exploration), [Archaeological site](https://stellaris.paradoxwikis.com/index.php?mobileaction=toggle_view_desktop&title=Archaeological_site), [Intelligence](https://stellaris.fandom.com/wiki/Intelligence) — intel categories and levels, stale data, first contact, archaeology, AI multiplier.
- Total War: [NTW advice](https://wiki.totalwar.com/w/Loading_Screen_Advice_(NTW).html), [Corruption](https://wiki.totalwar.com/w/How_Corruption_Works_in_Total_War:_WARHAMMER), [fandom corruption](https://totalwarwarhammer.fandom.com/wiki/Total_War:_Warhammer_corruption), [modding docs](https://chadvandy.github.io/tw_modding_resources/WH2/campaign/episodic_scripting.html) — shroud states, spy network, corruption, AI shroud functions.
- Civilization VI: [Diplomatic Visibility and Gossip](https://civilization.fandom.com/wiki/Diplomatic_Visibility_and_Gossip_(Civ6)), [Espionage](https://civilization.fandom.com/wiki/Espionage_(Civ6)), [Sight](https://civilization.fandom.com/wiki/Sight_(Civ6)) — visibility levels and gossip, spy missions, sight.
- RimWorld: [Social](https://www.rimworldwiki.com/wiki/Social), [Ideoligion](https://www.rimworldwiki.com/wiki/Ideoligion), [Thoughts/Memory Social](https://www.rimworldwiki.com/wiki/Thoughts/Memory_Social) — opinions, interactions, thoughts, no event knowledge.
- Shadow Empire: [Manual v1.09](https://www.matrixgames.com/amazon/PDF/SE/Shadow_Empire_Manual_EBOOK.pdf) — recon levels (§5.14), Regime Profile (§5.6.9-11).
- Aurora 4X: [sensor contacts and ELINT](https://aurora4x-reference.vercel.app/sensor-contacts-and-class-observation/), [detection](https://aurora4x-reference.vercel.app/ship-power-class-detection/), [Manual §11.1](https://erikevenson.github.io/aurora-manual/11-sensors-and-detection/11.1-thermal-em-signatures.html), [EM Sensor](https://www.aurora4x.net/wiki/index.php/EM_Sensor) — emission formulas, ELINT catalogue, 100-point display gate.
- Terra Invicta: [Councilors](https://wiki.hoodedhorse.com/Terra_Invicta/Councilors), [Public Opinion](https://wiki.hoodedhorse.com/Terra_Invicta/Public_Opinion), [Nations](https://wiki.hoodedhorse.com/Terra_Invicta/Nations), [Investigate Councilor](https://wiki.hoodedhorse.com/Terra_Invicta/Investigate_Councilor), [community detection guide](https://steamcommunity.com/sharedfiles/filedetails/?id=2879336307) — intel percentages, detection, actions gated by intel, public opinion, control points.
- Suzerain: [Articy interview](https://www.articy.com/en/showcase/suzerain/), [Neoseeker Decision Prompts](https://www.neoseeker.com/suzerain/guides/Decision_Prompts_Guide_and_List), [Neoseeker Ch. 4 Turn 9](https://www.neoseeker.com/suzerain/walkthrough/Chapter_IV_-_Checkmate_-_Turn_9), [Steam announcement](https://store.steampowered.com/news/posts/?appids=1207650&enddate=1597973398&feed=steam_community_announcements) — hidden variables, biasing media, report bands.
- Cultist Simulator: [Weather Factory: ELIOT](https://weatherfactory.biz/march-1-eliot/), [recipes](https://weatherfactory.biz/cultist-simulator-recipes-and-bumping-brains/), [Lore](https://cultistsimulator.fandom.com/wiki/Lore), [Study](https://cultistsimulator.fandom.com/wiki/Study), [talk](https://gameindustrylibrary.com/documents/cultist-simulator-designing-an-experimental-game-for-commercial-success) — aspects, lore fragments, epistemic design.
- Ryan, Mateas, Wardrip-Fruin, [Toward Characters Who Observe, Tell, Misremember, and Lie](https://doi.org/10.1609/aiide.v11i3.12825) (AIIDE 2015), [PDF](https://jamesryan.computer/papers/2017_ryan_simulating_character_knowledge_phenomena_in_talk_of_the_town.pdf) — belief facets, evidence, salience, mutation, lies.
- [Grapevine: a gossip generation system](https://doi.org/10.1145/1822348.1822361) (2010) — belief matrices, higher-order knowledge. [Towards Managing Epistemic Complexity in Narrative Games](https://ceur-ws.org/Vol-2862/paper17.pdf) (CEUR-WS Vol-2862, 2020) — DEL belief update. [Reputation Systems for NPC Interactions](https://doi.org/10.1609/aiide.v13i1.12950) (AIIDE 2017) — knowledge sharing via communication.
- Emily Short, [Beyond Branching](https://emshort.blog/2016/04/12/beyond-branching-quality-based-and-salience-based-narrative-structures/), [Storylets: You Want Them](https://emshort.blog/2019/11/29/storylets-you-want-them/); Failbetter Games, [StoryNexus Developer Diary #2](https://www.failbettergames.com/news/storynexus-developer-diary-2-fewer-spreadsheets-less-swearing) — quality-based narrative and salience.
- Park et al., [Generative Agents: Interactive Simulacra of Human Behavior](https://arxiv.org/abs/2304.03442) (UIST 2023, [doi:10.1145/3586183.3606763](https://doi.org/10.1145/3586183.3606763)) — memory stream, recency/importance/relevance retrieval, reflections.
