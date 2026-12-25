# Governance: legitimacy and succession

How rule becomes accepted, how rulers are chosen and replaced, and what
happens when the choice is contested.

> A resource for the simulation's history level, not a specification. Terms follow
> the project vision (`docs/vision.md`): **truth** (what happened), **record** (what was
> written), **telling** (what is said now), and the loop
> `observation -> belief -> decision -> action -> world -> record -> telling -> myth -> belief`.
> Bracketed numbers like `[1]` are keyed to `legitimacy-and-succession-sources.md`,
> which gives the full citation, URL, what each source supports, and its limits.
> `(estimate)` and `(contested)` mark figures that are modeled, inferred, or disputed.
> Companion notes: [`../information/power.md`](../information/power.md) (rulers,
> bureaucracies, information flow),
> [`../information/religions.md`](../information/religions.md) (movements and
> state adoption), [`../information/transport.md`](../information/transport.md)
> (news speed), [`state-formation.md`](state-formation.md) (polity types and
> collapse), [`tax-and-administration.md`](tax-and-administration.md)
> (extraction and consent), [`law-and-justice.md`](law-and-justice.md)
> (courts and punishment).

Units: people; years (use years and centuries); percent; km for reach.
Tags `[1]`-`[61]` refer to the annotated source list.

## 0. Summary

1. **Legitimacy is a belief, not a fact.** A ruler is legitimate when enough
   of the right people believe the rules that put him there are right and
   that he follows them. Weber's three types (traditional, charismatic,
   legal-rational) are a starting typology, not an exhaustive one; Beetham
   adds that legitimacy needs (a) conformity to established rules, (b)
   justifiability of those rules in the society's values, and (c) evidence
   of consent [1][2].

2. **Legitimacy has three legs and any one can break.** Legality (did he
   come by the throne by the right procedure), justification (do the
   society's values accept that procedure), and consent (do people act as if
   he is rightful). A usurper who wins a war and then rules well can
   eventually satisfy all three; a lawful heir who loses a war may satisfy
   none [2].

3. **Ritual does the work that law cannot.** Coronation, investiture,
   anointing, oath-swearing, and sacred kingship turn a claim into a fact in
   people's minds. The ritual is cheap relative to an army and is the
   normal way a succession is made to stick [3][4].

4. **Councils are not advisors; they are co-owners of legitimacy.** In
   many systems (Oyo Mesi, Aztec council of four, Haudenosaunee Grand
   Council, Mongol kurultai, papal conclave, Holy Roman electors) the
   council chooses, confirms, or can remove the ruler. A ruler who ignores
   his council loses the consent leg [6][7][23][24][25][26].

5. **Succession rules are a technology for reducing violence, and they
   often fail.** Primogeniture, tanistry, seniority, matriliny, concubine
   systems, adoption, and reincarnation each try to make the next ruler
   predictable. None eliminates contested succession; they move the contest
   to different arenas (siblings, widows, generals, priests, monks) [8][9][10].

6. **Violent succession is the norm, not the exception, for most of
   history.** Roman third century: ~30 men held the throne in 49 years
   (235-284), average reign ~18 months, and from Augustus to the sack of
   Rome in 455 there were over 100 usurpations or attempts (one every ~4
   years) [11][52]. Ottoman: 36 sultans over 623 years, average 17.0 years, but
   5 killed and 10 deposed [12]. Medieval Wallachia and Moldavia: median
   reign 2 years [13].

7. **The trigger is usually a succession crisis, not a policy dispute.**
   No clear heir, a child heir, multiple sons by different mothers, a
   military defeat, a fiscal crisis, or a legitimacy shock (plague, famine,
   lost war) opens the window. Coups are more likely during civil war
   (7.24% of country-years vs 4.00% in peace) but less likely to succeed
   (46.7% vs 55.9%) [14].

8. **Sacred and ritual kingship is the most common legitimating device
   across cultures**, from Shilluk divine kingship to Hawaiian mana, Aztec
   tlatoani, Inca Sapa Inca, Chinese Mandate of Heaven, Tibetan tulku,
   and European divine right. It couples the ruler's body to the land's
   fertility and the people's welfare [3][15][18][19][20][21][55].

9. **Gender shapes succession in every system.** Some systems exclude women
   entirely (Salic law, most agnatic primogeniture); others allow
   queen-regnants (Egypt, England, Sweden, the Akan queen mother's
   selection power, Tibetan Samding Dorje Phagmo); others rule through
   women as regents and queen mothers. A female ruler or a queen mother
   with a minor son is a normal, not exceptional, political actor [53][54].

10. **Regency is the high-risk default of child succession.** A minor heir
    needs a regent (mother, uncle, general, council), and the regency is
    itself a contest for power. Regencies are a high-risk period for coups
    and factional capture [54].

11. **Legitimacy is also a record and a telling.** What happened, what was
    written, and what is said now are three different things. A usurper
    who controls the chancery can rewrite the record; a population that
    believes a false telling can act on it for generations (see `../information/power.md`,
    `../information/records.md`).

12. **A simulation should model legitimacy as a stock with legs, succession
    as a rule with failure modes, and coups as a probability gated by
    legitimacy, military support, and elite cohesion.** Keep the ritual and
    the council as first-class mechanics; they are cheap and high-leverage.
    Keep gender, regency, adoption, and reincarnation as variants of the
    same succession mechanic.

## 1. What legitimacy is

Legitimacy is the belief, on the part of those subject to power, that it
is exercised rightfully. It is not the same as legality (conformity to
rules), nor as popularity, nor as effectiveness. A ruler can be legal but
illegitimate, popular but illegal, effective but hated.

The distinction matters for simulation because a ruler's *effective*
power depends on whether people obey without being forced. Legitimate
rulers collect taxes, raise levies, and enforce judgments at a fraction
of the cost of illegitimate ones. When legitimacy collapses, the same
institutions require coercion, and coercion is expensive and slow
(see `../information/power.md` and `tax-and-administration.md`).

Two classic frameworks:

- **Weber** (1922): three pure types of legitimate domination, each
  resting on a different belief [1]:
  1. **Traditional**: legitimacy rests on the sanctity of ancient
     tradition and the status of those exercising authority under it.
     Hereditary monarchy, patriarchal authority, gerontocracy.
  2. **Charismatic**: legitimacy rests on devotion to the exceptional
     sanctity, heroism, or exemplary character of an individual person,
     and of the normative patterns revealed or ordained by him.
  3. **Legal-rational**: legitimacy rests on a belief in the legality of
     enacted rules and the right of those elevated to authority under
     such rules to issue commands.

  Weber stressed these are *ideal types*: real regimes mix them. A
  hereditary monarch who wins a war and then codifies laws is traditional
  + charismatic + legal-rational at once.

- **Beetham** (1991): legitimacy requires three things, all present [2]:
  1. **Conformity to rules** (legality): power is acquired and exercised
     by established rules.
  2. **Justifiability**: the rules can be justified in terms of the
     beliefs and values of the society (or at least of those over whom
     power is exercised).
  3. **Consent**: there is evidence that the subordinate accepts the
     arrangement (obedience, participation, acclamation, ritual
     performance).

  Beetham's point is that a regime can be legal but unjustifiable, or
  justifiable but unsupported by consent, and in either case it is
  unstable. Legitimacy is a *process*, not a status.

- **Easton** (1965) and **Lipset** (1959): legitimacy as "diffuse
  support" for the regime as a whole, distinct from support for specific
  policies or incumbents [17][5]. A regime can survive bad policies if it
  retains diffuse support; it falls when diffuse support collapses, even
  if policies are good.

- **Kantorowicz** (1957): the king has two bodies, a natural body that
  dies and a political body that never dies. The crown, the office, and
  the ritual construct a continuous legitimacy that survives the
  individual ruler. This is the theoretical backbone of "the king is
  dead, long live the king" [16].

For simulation, the useful compression is: legitimacy = a stock with
three legs (legality, justification, consent). Each leg can be
strengthened or weakened by events. A coup becomes likely when at least
two legs are weak and a challenger has military support.

### 1.1 Legitimacy as truth, record, and telling

Legitimacy is not a single shared fact. Three versions coexist:

- **Truth**: what actually happened (who seized power, who died, who
  swore what).
- **Record**: what was written (chronicles, charters, genealogies,
  coronation oaths).
- **Telling**: what is said now (legend, propaganda, myth, grievance).

A usurper who controls the chancery can rewrite the record; a
population that believes a false telling can act on it for generations.
The Roman Empire's "legitimate" emperors were often former usurpers
whose victory was later laundered into legitimacy [52]. The Aztec and
Inca empires collapsed partly because local elites read the omens and
decided which way the wind was blowing before the Spanish arrived
(see `../information/power.md`). A simulation should keep all three views and let them
diverge, per vision §6.

## 2. Bases of legitimacy beyond Weber

### 2.1 Tradition and heredity

The most common basis: "we have always been ruled by this house." It
rests on repetition, genealogy, and the cost of breaking the pattern.
Heredity is not automatic; it must be *performed* (coronation, naming,
ritual) and *recognized* (by elites, priests, foreign powers). A
hereditary claim with no recognition is just a genealogy.

### 2.2 Charisma and personal rule

Weber's charismatic type: the ruler is followed because of personal
qualities attributed to him (sanctity, heroism, wisdom, divine favor).
Charismatic legitimacy is unstable by nature: it must be routinized
into tradition or law, or it dies with the person. Routinization
happens through heredity ("his son inherits the charisma"), office
("the office carries the charisma"), or ritual ("the crown makes the
king") [1].

Examples: early Islamic caliphate (Muhammad's successors claimed
charisma through proximity to the Prophet); Mongol khans (descent from
Chinggis Khan); Shilluk divine kings (the king's body is the land);
Napoleon; modern populist leaders.

### 2.3 Legal-rational and procedural legitimacy

Legitimacy from rules: elections, constitutions, appointment procedures.
The ruler is legitimate because he was chosen by the right process.
This type dominates modern states and is rare before the 19th century
outside city-states and republics (Rome, Venice, some Swiss cantons,
the Dutch Republic, the Haudenosaunee (Iroquois) Confederacy).

### 2.4 Ideology

A belief system that justifies rule: Mandate of Heaven, divine right,
republican virtue, Marxist-Leninist vanguard, liberal democracy,
theocratic rule. Ideology does double duty: it explains why *this*
ruler is right and why *resistance* is wrong. It is the "justifiability"
leg of Beetham's triad.

### 2.5 Religion and sacred kingship

See §3. The ruler is sacred, divine, or divinely appointed. This is the
oldest and most widespread basis and underlies many "traditional"
systems.

### 2.6 Performance and prosperity

A ruler is legitimate if he delivers: victory, harvest, justice, order.
This is the "mandate" idea in its practical form. The Mandate of Heaven
(China) explicitly ties legitimacy to effective rule: natural disasters,
defeat, and famine are signs the mandate is lost [18]. African sacred
kingship often includes the king's obligation to ensure rain and
fertility; failure can justify regicide [15].

### 2.7 Foreign recognition

A ruler gains legitimacy from recognition by other powers: investiture
by the Pope, recognition by the emperor, treaty guarantees, UN
membership. This matters especially for contested successions and new
states. A new dynasty that wins foreign recognition stabilizes faster
than one that does not.

### 2.8 Gender and female rulers

Gender is not a neutral variable in succession. Three patterns recur:

- **Exclusion**: women and their descendants are barred entirely. Salic
  law in France and the Holy Roman Empire; agnatic primogeniture in most
  of medieval and early modern Europe; Japan (no queen regnant since
  1771, and the current succession is male-only). France never had a
  queen regnant [53].
- **Conditional inclusion**: women rule only in the absence of male
  heirs, and their husbands do not share sovereignty. England (Mary I,
  Elizabeth I), Sweden (Christina, Ulrika Eleonora), Russia (Catherine
  the Great, Elizabeth), Hungary (Maria Theresa, crowned "King" not
  "Queen"), Spain (Isabella I) [53].
- **Matrilineal selection**: the throne passes through women even though
  men hold it. The Akan queen mother (Asantehemaa) selects the
  Asantehene from the royal matrilineage; Haudenosaunee clan mothers
  choose and remove sachems; the Samding Dorje Phagmo is a female tulku
  lineage in Tibet [30][7][55].

Female rulers are most common where (a) the dynasty is young or
contested, (b) the previous ruler had no surviving sons, (c) the woman
has a strong faction (mother, husband's army, religious authority), or
(d) the culture already grants women ritual or property power (Kongo's
matrilineal organization, some Bantu systems, Polynesia) [30][53][57].
Queen mothers and empress dowagers are the more common form of female
power: they rule as regents for minor sons (Catherine de' Medici,
Cixi, the Ottoman Valide Sultan) and often hold power for decades
[32][34][54].

For a simulation, gender should be a parameter of the succession rule,
not a binary. A rule can specify "male-preference," "absolute
primogeniture," "matrilineal," or "female regency only," and each
produces different political dynamics.

### 2.9 Adoption and designation

A ruler can name his successor, and the named heir need not be a son.
Patterns:

- **Roman adoptive emperors**: Nerva, Trajan, Hadrian, Antoninus Pius,
  and Marcus Aurelius were adopted adults, chosen for merit. The system
  produced the "Five Good Emperors" (96-180 CE) and ended when Marcus
  Aurelius's biological son Commodus inherited [52].
- **Chinese designation**: the emperor could designate any son, not
  necessarily the eldest, and could change the designation. This produced
  both flexibility and intense harem factionalism [34].
- **Hawaiian and Polynesian**: high chiefs could be adopted (hanai)
  into a chiefly lineage, transferring rank and mana [21].
- **Indian subcontinent**: adoption from a relative was common when a
  monarch had no children; the adopted child succeeded, and wives or
  mothers of childless kings could succeed as queen regnants [53].

Adoption is a legitimacy technology: it lets a ruler pick a competent
heir without waiting for biology, at the cost of creating disappointed
biological sons.

### 2.10 Reincarnation and sacred succession

In some systems the ruler does not die; he is reborn. The Tibetan
*tulku* system recognizes a child as the reincarnation of a deceased
lama or ruler and installs him as successor. The Dalai Lama (from the
15th century) and the Panchen Lama are the best-known cases; the first
recognized tulku was Karma Pakshi, the 2nd Karmapa (c. 1204-1283)
[55]. The system originated partly for political reasons (a political
vacuum after the assassination of King Ralpachen) and partly from
religious doctrine, and it has produced succession crises of its own
(Karmapa controversy) [55].

Other reincarnation-like systems: the Dalai Lama's selection by a
regent and a search party; the Japanese emperor as a living kami with
an unbroken (mythical) lineage; Hawaiian chiefs whose mana passed to
successors. These systems make the successor a child, which guarantees
a regency and a contested minority.

### 2.11 Revolutionary and new-dynasty legitimacy

A new ruler who overthrows the old dynasty needs fresh legitimacy.
Mechanisms:

- **Mandate of Heaven transfer**: the old dynasty lost the mandate
  (disaster, defeat, misrule); the rebel who wins is Heaven's new
  choice. China's dynastic cycle is built on this [18].
- **Charismatic founder**: the new ruler is a prophet, a hero, or a
  unifier (Muhammad, Chinggis Khan, Napoleon, Ataturk).
- **Ideological break**: the new regime represents a new principle
  (republic, theocracy, socialism) and delegitimizes the old one
  (French 1789, Russian 1917, Iranian 1979).
- **Foreign conquest**: the conqueror claims continuity (Ottoman
  sultans as Roman emperors, Meiji as restorer of imperial rule) or
  imposes a new order.

New dynasties usually claim continuity with the old (adopting its
religion, its bureaucracy, its capital) while asserting a break (new
dynastic name, new rituals, purge of the old elite).

### 2.12 Nomadic and steppe succession

Steppe empires (Xiongnu, Turkic khaganates, Mongol, Timurid) use
succession rules shaped by mobility and kinship:

- **All male descendants of the founder are eligible** (the "tanistry
  principle"). The ruler is whoever eliminates competitors and
  re-subjugates the rest [10].
- **Kurultai**: a council of nobles must elect the khagan; no election,
  no legitimacy [24].
- **Fragmentation on succession**: the Mongol Empire split after 1259
  because the succession was contested among Chinggis Khan's
  grandsons [24].
- **Fast rise, fast fall**: steppe empires form in decades, peak
  briefly, and fragment; they inject new rulers but rarely stable
  administration.

## 3. Ritual and sacred kingship

### 3.1 Sacred kingship

Sacred (or divine) kingship: the ruler is seen as an incarnation,
manifestation, mediator, or agent of the sacred. Britannica defines it
as "a religious and political concept by which a ruler is seen as an
incarnation, manifestation, mediator, or agent of the sacred or holy"
[3]. It appears on every inhabited continent:

| Region | Form | Example |
|---|---|---|
| Africa | Divine/ritual king; king's body = land; regicide on failure | Shilluk (Sudan): the king (reth) is divine, his body is the land, and he is killed when old or failing [15] |
| Africa | Sacred king with taboo body | Yoruba oba, Asante Asantehene (Golden Stool contains the soul of the nation), Buganda kabaka, Kongo manikongo [57][58] |
| Americas | Tlatoani ("he who speaks") as ritual and military leader | Aztec huey tlatoani, elected from royal lineage by council [6] |
| Americas | Sapa Inca as son of the Sun | Inca: the emperor was a living god; his mummy remained a political actor after death [19] |
| Americas | Maya divine kingship | K'uhul ajaw ("holy lord"); bloodletting rituals to sustain cosmic order [44] |
| Asia | Mandate of Heaven | China: the emperor is the Son of Heaven; natural disasters signal lost mandate [18] |
| Asia | Tenno as descendant of Amaterasu | Japan: the emperor is a living kami (Shinto) [49][59] |
| Asia | Tulku (reincarnation) | Tibet: the Dalai Lama and Panchen Lama are recognized reincarnations [55] |
| Europe | Divine right of kings | France and England: the king is God's anointed; touching for scrofula [20] |
| Oceania | Mana and kapu | Hawaii: ali'i nui possessed mana; kapu system enforced sacred rank [21] |
| Oceania | Ariki and tohunga | Maori: paramount chiefs held mana; ritual specialists (tohunga) mediated [21] |
| Southeast Asia | Devaraja | Khmer and Javanese kings as god-kings; Angkor Wat as royal temple-tomb [56] |

Graeber and Sahlins (2017) argue sacred kingship is not a single
thing but a family of arrangements in which the king is "a stranger"
or "a god" who mediates between human and divine orders [4]. Graeber's
study of the Shilluk proposes distinguishing "divine kingship" (the
king is a god) from "sacral kingship" (the king performs sacred
functions) and "charismatic kingship" [15].

### 3.2 Ritual as legitimation

Ritual turns a claim into a fact. The main forms:

- **Coronation / investiture**: anointing with oil (European, Biblical),
  crowning, enthronement, receiving regalia (scepter, orb, sword, stool,
  stool of office).
- **Oath**: the ruler swears to uphold law/religion; subjects swear
  fealty.
- **Acclamation**: the army, the people, or the council acclaim the
  ruler by shouting his name. In Rome, acclamation by the troops was
  the actual mechanism of imperial accession for centuries [22].
- **Inauguration rituals**: Aztec new fire ceremony, Inca capacocha,
  Hawaiian investiture, Maori tohi (anointing), Kongo coronation
  with palm wine and Catholic mass.
- **Funeral and ancestor rites**: the dead ruler is incorporated into
  the ancestral pantheon; his successor's legitimacy flows through the
  ancestors (China, Africa, Oceania, Kongo).
- **Regicide as ritual**: in some systems the king must be killed before
  he declines (Shilluk), or is killed on a fixed cycle, to renew the
  land's fertility [15].

Ritual is cheap relative to force and is the normal way a succession is
made to stick. A ruler who skips his coronation is asking for trouble.

### 3.3 Taboo and sacral pollution

The sacred king's body is dangerous: touching it, seeing it, or
approaching it improperly can be fatal or polluting. Hawaiian kapu,
Japanese imperial seclusion, European "royal touch," African royal
taboos, Kongo royal burial sites. Taboo reinforces distance and
mystery, which reinforce legitimacy. It also creates a vulnerability:
a ruler who breaks his own taboo loses legitimacy instantly [21].

### 3.4 Performance and the king's body

In many systems the ruler's body is tied to the land's fertility and
the people's welfare. Natural disasters and military defeat reduce
legitimacy; the king may be required to perform rituals (rainmaking,
new fire, first fruits) to maintain it. Failure can justify regicide
(Shilluk) or deposition (many African and Polynesian systems). This
is the "performance leg" of legitimacy and it is the trigger for most
coups.

## 4. Councils, assemblies, and consent

### 4.1 Councils as co-rulers

Most rulers do not rule alone. Councils share decision-making and,
crucially, share legitimacy: a decision made by council is harder to
reverse than one made by a single ruler.

| System | Council | Power over ruler |
|---|---|---|
| Oyo (West Africa) | Oyo Mesi: seven hereditary chiefs | Could demand the Alaafin's suicide by sending him an empty calabash or parrot's eggs; a check on the king [23] |
| Asante (West Africa) | Asantehene with queen mother (Asantehemaa) and chiefs | Succession and major decisions require the queen mother and council [30][46] |
| Kongo (Central Africa) | Ne Mbanda-Mbanda and electors | Elected the manikongo; council of nobles and matrons [57] |
| Mexica (Aztec) | Council of Four (including the Cihuacoatl) | Elected the huey tlatoani from royal candidates [6] |
| Haudenosaunee | Grand Council of 50 sachems chosen by clan mothers | Consensus required; sachems could be removed ("dehorned") by clan mothers [7] |
| Mongol | Kurultai: assembly of nobles | Elected the khagan; no election, no legitimacy [24] |
| Papal | College of Cardinals | Elected the pope; conclave rules [25] |
| Holy Roman Empire | Prince-electors (7, later 9) | Elected the emperor; electoral capitulation bound the winner [26] |
| Venice | Great Council, Senate, Doge | The Doge was elected for life but heavily constrained; real power in the Senate [27] |
| England | Parliament / Witan | Consent to taxation; from 1215 (Magna Carta) a check on the king [28] |
| Buganda (East Africa) | Lukiiko and clan heads | Advised the kabaka; succession regulated by clan [58] |
| Ethiopia | Council of notables and church | Confirmed the emperor; the church crowned him [46] |

### 4.2 Assemblies and consent

Assemblies give legitimacy by acclamation or consent: the Witan in
Anglo-Saxon England, the Thing in Scandinavia, the Althing in Iceland,
the Zemsky Sobor in Russia, the Sejm in Poland-Lithuania, the
Estates-General in France, town meetings in New England, the Haudenosaunee
(Iroquois) Grand Council. Their power varies from advisory to decisive.

### 4.3 Acclamation

Acclamation is the oldest form of consent: the crowd shouts the
ruler's name. In Rome, military acclamation was the real mechanism
of imperial accession for most of the Principate and Dominate [22]. In
medieval Europe, acclamation by the magnates preceded coronation. In
Aztec and Inca systems, council election served the same function [6].

## 5. Succession rules across cultures

Succession rules are a technology for making the next ruler predictable.
Each reduces violence in one dimension and creates it in another.

### 5.1 Primogeniture and its variants

Primogeniture: the eldest child (usually son) inherits. Variants:

- **Agnatic (male-only) primogeniture**: the standard European form
  from the 12th-13th centuries onward. Excludes women and their
  descendants.
- **Cognatic / absolute primogeniture**: eldest child regardless of
  sex. Adopted by Sweden (1980), Netherlands (1983), Norway (1990),
  Belgium (1991), Denmark (2009), UK (2013), and others [8][53].
- **Male-preference primogeniture**: sons before daughters, but
  daughters before younger sons' lines. The most common historical
  form.
- **Ultimogeniture (Borough English)**: youngest son inherits. Found in
  some English manors and in some Mongol/Turkic contexts [8].
- **Proximity of blood**: nearest relative by degree, not by line.
  Used in some medieval successions (e.g., Scotland before Malcolm II).

Primogeniture's advantage: predictability. Its cost: it can produce
child heirs, exclude capable younger sons, and create "surplus" princes
who become rivals or rebels [8][9].

### 5.2 Partible inheritance

The estate (and sometimes the realm) is divided among sons. Found in
Frankish, Anglo-Saxon, and early medieval European practice, and in
some African and Polynesian systems. Partible inheritance maximizes
fairness among sons and minimizes the chance of a single heir being
overthrown, but it fragments territory and invites war among brothers
[8][9].

### 5.3 Tanistry and elective succession

Tanistry: an heir (tanist) is elected in advance from among eligible
male relatives, usually from a different branch than the current
ruler, so that no single line dominates. Found in Gaelic Ireland and
Scotland from at least the 4th century AD to the 17th century [10].

Properties: the heir is always an adult (no regency), known in
advance (no interregnum), and from a different branch (rotation,
balance). Costs: it encourages ambition within the kin group, and the
number of eligible claimants grows each generation, raising the risk
of civil war. The Ó Conchobhair dynasty's 12th-century fragmentation
is a case study [10].

A broader "tanistry principle" describes Turco-Mongol and Central
Asian succession: all male members of the royal clan have equal claim,
and the ruler is whoever eliminates competitors and re-subjugates the
rest [10].

### 5.4 Seniority and rotation

- **Seniority**: the eldest surviving male of the dynasty (not the
  eldest son of the last ruler). Used in some African systems and
  adopted by the Ottomans from the early 17th century (after the
  fratricide period) [12][29].
- **Rotation**: the throne alternates among branches or lines. Used in
  some Ghanaian Akan states [30] and in the selection of the Alaafin of Oyo
  [23].

### 5.5 Matrilineal succession

Descent and succession pass through the female line: the ruler's
successor is his sister's son (or another maternal relative), not his
own son. Found in:

- **Akan / Ashanti** (Ghana): the Asantehene is chosen by the queen
  mother (Asantehemaa) from the royal matrilineage; the stool passes
  through the female line [30].
- **Haudenosaunee**: clan mothers choose sachems from their own clan;
  succession is matrilineal [7].
- **Polynesia**: Hawaiian succession could pass through female lines
  in certain contexts; Maori rangatira status was inherited through
  both lines with strong maternal components [21].
- **Minangkabau** (Sumatra): matrilineal; property and clan
  membership pass through women [30].
- **Kongo** (Central Africa): matrilineal organization of clans
  (kanda); succession often through sister's sons [57].
- **Some Bantu and Central African systems**: e.g., parts of the
  Congo basin [30].

Matrilineal succession keeps the throne in a known kin group and
gives women (especially mothers and sisters of rulers) real power, but
it can conflict with patrilineal property and military organization
[30][31].

### 5.6 Concubine and harem systems

In systems where the ruler has multiple wives/concubines, succession
becomes a contest among their sons, each backed by his mother's
faction. Mechanisms to manage this:

- **Ottoman "one concubine, one son" policy**: each concubine could
  bear only one son, to prevent any mother from accumulating too much
  power [29][32]. Succession was by seniority from the early 17th
  century, but before that the surviving son who won the succession war
  took the throne.
- **Ottoman fratricide**: Mehmed II codified the practice of the new
  sultan killing his brothers to prevent civil war. Abolished in 1603
  by Ahmed I (who instead confined brothers in the "Golden Cage")
  [29][33].
- **Chinese imperial harem**: the empress's sons had precedence, but
  concubine's sons could be designated heir. The empress dowager (mother
  of the heir) wielded enormous power; the "ruling from behind the
  curtain" (垂帘听政) pattern [34].
- **Mamluk (Egypt)**: sultans were often former military slaves with no
  hereditary claim; succession was by military coup or by a designated
  successor from among the mamluks [35].

These systems produce intense factional politics among women of the
harem and their eunuch allies, and succession crises are frequent
when the ruler dies without a clear favorite.

### 5.7 Election by army (barracks emperors)

The ruler is chosen (or imposed) by the military. The Roman Empire
from the 3rd century onward: ~14 "barracks emperors" in 33 years
(235-268), average reign ~2.4 years, almost all killed by their own
troops or rivals [11]. The Praetorian Guard auctioned the empire in
193 CE (Didius Julianus) [22]. Byzantine acclamation by the army
remained the norm for centuries [36].

Other cases: Mamluk sultans (military election), Ottoman Janissary
depositions (10 of 36 sultans deposed, often by the Janissaries) [12],
Zulu kingship (the army's role in confirming Shaka and successors),
and many modern military coups.

### 5.8 Elective monarchies and councils

- **Holy Roman Empire**: elected by prince-electors; the electoral
  capitulation (Wahlkapitulation) bound the emperor to respect
  princely rights [26].
- **Poland-Lithuania**: elected by the szlachta (nobility); the
  liberum veto gave any deputy a veto, paralyzing the state [37].
- **Papacy**: elected by the College of Cardinals; conclave rules [25].
- **Mongol kurultai**: elected the khagan; no kurultai, no legitimacy
  [24].
- **Aztec tlatoani**: elected by council from royal candidates [6].
- **Haudenosaunee**: sachems chosen by clan mothers [7].
- **Kongo**: manikongo elected by a council of nobles and matrons
  [57].

### 5.9 Adoption, designation, reincarnation, and regency

These repeat §2.9 and §2.10 as succession-rule types:

- **Adoption/designation** (§2.9): a ruler names a non-biological heir (Roman
  adoptive emperors; Chinese designation; Polynesian hanai) [52][53].
- **Reincarnation** (§2.10): the successor is a recognized rebirth of the
  predecessor (Tibetan tulku: Dalai Lama, Panchen Lama, Karmapa) [55].
- **Regency** (§2.8, §6.1): a substitute rules for a minor or incapacitated
  monarch; the regent may become the de facto ruler (Catherine de'
  Medici, Cixi, the Ottoman Valide Sultan) [54].

### 5.10 Succession rules compared

| Rule | Predictability | Common failure mode | Typical region/era |
|---|---|---|---|
| Agnatic primogeniture | High | Child heir, surplus princes | Medieval/early modern Europe, Japan, China (in principle) |
| Absolute primogeniture | High | Still child heir | Modern Europe |
| Partible inheritance | Low | Fragmentation, brother wars | Early medieval Europe, some Africa/Polynesia |
| Tanistry | Medium | Kin-group proliferation, civil war | Gaelic Ireland/Scotland, Turco-Mongol |
| Seniority | Medium | Gerontocracy, faction among brothers | Ottoman (post-1603), some Africa |
| Matrilineal | Medium | Conflict with patrilineal military | Akan, Haudenosaunee, Minangkabau, Kongo |
| Concubine/harem | Low | Mother-faction wars, fratricide | Ottoman, Chinese, Mughal |
| Army election | Low | Barracks emperors, coups | Rome 3rd c., Byzantium, Mamluk |
| Council election | Medium | Deadlock, faction | Aztec, HRE, papacy, Mongol, Kongo |
| Designation (ruler names heir) | Medium | Overridden by stronger claimant | Roman (adopted heirs), Chinese |
| Reincarnation (tulku) | Low | Child heir, regency, contested recognition | Tibet, Mongolia |
| Regency (substitute ruler) | Low | Regent usurps, faction capture | Any system with child heirs |

## 6. Contested succession, coups, usurpation

### 6.1 What triggers a crisis

Succession crises open when the normal rule fails to produce an
uncontested heir. Triggers:

1. **No heir**: childlessness, death of all sons.
2. **Multiple heirs**: sons by different wives/concubines, especially in
   harem systems.
3. **Child heir**: minority requires a regency, which is itself a
   contest (mother, uncle, general, council).
4. **Disputed legitimacy of the heir**: bastardy, adoption, disputed
   paternity, or a prior marriage.
5. **Military defeat or fiscal crisis**: undermines the incumbent's
   performance leg and invites challengers.
6. **Legitimacy shock**: plague, famine, natural disaster, lost war,
   religious upheaval. The Mandate of Heaven framework makes these
   explicit triggers [18].
7. **Elite faction**: a powerful minister, general, or widow backs an
   alternative.
8. **Foreign intervention**: a neighboring power backs a claimant.
9. **Regent overreach**: a regent refuses to step down or names a
   different heir.

### 6.2 Mechanisms of takeover

- **Usurpation by a general**: the army proclaims a new emperor
  (Roman 3rd century, Byzantine).
- **Palace coup**: a faction (eunuchs, harem, guards) replaces the
  ruler (Ottoman Janissary depositions, Chinese palace coups).
- **Dynastic war**: brothers fight (Ottoman early period, Mongol
  succession wars after Ögedei, Mughal Aurangzeb 1658-59).
- **Regicide**: killing the ruler (Shilluk ritual, Roman assassinations,
  many coups).
- **Deposition and confinement**: the ruler is forced to abdicate and
  imprisoned (Ottoman "Golden Cage," Japanese retired emperors).
- **Foreign conquest**: an outside power installs a new dynasty.
- **Revolution**: a broader social movement overthrows the regime
  (French 1789, Russian 1917, Iranian 1979).
- **Regent usurpation**: the regent declares himself ruler or installs
  a puppet (many African and Asian cases).

### 6.3 Civil war and fragmentation

A contested succession often becomes a civil war, which often
fragments the state. The pattern: succession crisis -> multiple
claimants -> regional elites pick sides -> war -> fragmentation or
reunification under the winner. Medieval Europe, Mongol Empire
(fragmentation after 1259), Ottoman (interregnum 1402-1413 after
Bayezid I's defeat), Mughal (Aurangzeb's war 1658-59), China
(Three Kingdoms, Warring States), Kongo (civil war 1665-1709).

### 6.4 Numbers

| Figure | Value | Source |
|---|---|---|
| Roman emperors 235-284 | ~30 men in 49 years; avg ~18 months | [11] |
| Barracks emperors 235-268 | ~14 in 33 years; avg ~2.4 years | [11] |
| Roman usurpations 27 BC-455 AD | 100+ usurpations or attempts; ~1 every 4 years | [52] |
| Roman emperors dying of natural causes | Very few; regicide the expected end by late antiquity | [52] |
| Ottoman sultans | 36 over 623 years; avg reign 17.0 years; 5 killed, 10 deposed | [12] |
| Byzantine emperors 330-1453 | ~88 over 1,123 years; avg ~12.8 years (estimate, contested; includes co-emperors) | [36] |
| Medieval Europe (25 states) | Median reign 16 years; Hungary 12; Poland 8.5 | [13] |
| Wallachia and Moldavia | Median reign 2 years | [13] |
| British monarchs since 1066 | ~42 rulers over ~958 years; avg ~23 years (estimate) | [38] |
| Chinese dynasties (major) | ~200-300 years for major dynasties; average ~150-250 if short ones count (estimate, contested; Qin 15, Sui 37, Tang 289, Song 319, Yuan 97, Ming 276, Qing 268) | [18] |
| Aztec huey tlatoani | 11 rulers of Tenochtitlan 1375-1521; avg ~13 years | [6] |
| Inca Sapa Inca (empire period) | ~5 rulers 1438-1533; avg ~19 years | [19] |
| Kongo manikongo | Elective monarchy; civil war 1665-1709 after succession crisis | [57] |
| Coup attempts during civil war | 7.24% of country-years vs 4.00% in peace | [14] |
| Coup success during civil war | 46.7% vs 55.9% in peace | [14] |
| Violent succession share, medieval Europe | Roughly one-third to one-half of successions involved violence (estimate, contested) | [39] |

Marked figures are estimates or contested; many come from Wikipedia
compilations or secondary summaries, not primary counts.

## 7. Slice through the ages

### 7.1 Prehistory and chiefdoms (before writing)

No direct records. Legitimacy rests on: kinship and age (elders,
lineage heads), personal prowess (warfare, hunting, ritual skill),
and ritual roles (shaman, rainmaker). Succession is usually
ad hoc: the strongest or most respected relative, or a council of
elders, chooses. Violence is common but small-scale. Chiefdoms often
fragment at succession because the chief's personal network
dissolves [40]. Sacred kingship in this era is personal and
shamanic: the chief mediates with spirits and ancestors.

### 7.2 Ancient (c. 3000 BCE - 500 CE)

- **Mesopotamia**: kingship "descended from heaven" (Sumerian King
  List); the king is the gods' steward. Succession often by designation;
  usurpation by generals common [41].
- **Egypt**: divine kingship (pharaoh as Horus); succession usually
  father to son, but female pharaohs (Hatshepsut, Sobekneferu) and
  usurpations occur [42][53].
- **China**: Mandate of Heaven from the Zhou (c. 1046 BCE): the king
  rules by Heaven's mandate, evidenced by effective rule; rebellion
  against a failed king is justified [18].
- **Rome**: from Republic to Principate to Dominate. Republican
  legitimacy from election and senatorial consent; imperial legitimacy
  from military acclamation and senatorial confirmation; by the 3rd
  century, purely military [22][11]. Adoptive succession (Nerva to
  Marcus Aurelius, 96-180 CE) produced stable rule; biological
  succession (Commodus) ended it [52].
- **India**: dharma-based kingship; the king upholds cosmic order.
  Succession by designation or by the eldest son; contested
  successions frequent (Maurya, Gupta). Adoption common when childless
  [43][53].
- **Mesoamerica**: Maya divine kingship (k'uhul ajaw); Aztec tlatoani
  elected by council [6][44].
- **Andes**: Inca Sapa Inca as son of the Sun; succession by
  designation, often leading to civil war (Huascar vs. Atahualpa,
  c. 1529-1532) [19].
- **Kongo region**: early chiefdoms; matrilineal clan organization
  [57].

### 7.3 Medieval (c. 500-1500 CE)

- **Europe**: transition from partible inheritance to primogeniture
  (12th-13th c.); coronation and anointing as legitimation; feudal
  contract (vassalage, mutual obligation); papal investiture
  controversy [28].
- **Byzantium**: Roman imperial tradition continued; acclamation by
  army and people; frequent usurpation; iconoclasm as legitimacy crisis
  [36].
- **Islamic caliphates**: legitimacy from religious authority (caliph
  as successor to the Prophet) and from military power. Succession by
  designation or by the strongest son; the Abbasid caliphate became
  symbolic under the Buyids and Seljuks [45]. Sunni/Shia split over
  succession after 632 (Ali vs. Abu Bakr) `../information/religions.md`.
- **Mongol Empire**: kurultai election; all male descendants of
  Chinggis Khan eligible; fragmentation after 1259 [24].
- **Africa**: sacred kingship (Shilluk, Yoruba, Akan, Buganda, Kongo);
  succession by seniority, matriliny, or council; regicide in some
  systems [15][23][46][57][58].
- **Polynesia**: mana-based rank; paramount chiefs (ali'i nui, ariki);
  succession by rank and genealogy; kapu system [21].
- **Tibet**: tulku system emerges (13th c.); reincarnation succession
  [55].
- **Southeast Asia**: mandala states (Khmer, Srivijaya, Javanese
  kingdoms); devaraja (god-king) legitimation; personal, overlapping
  sovereignty [56].

### 7.4 Early modern (c. 1500-1800)

- **Europe**: divine right of kings (Bossuet, James I); absolutism
  (Louis XIV); but also constitutionalism (England 1688, Dutch
  Republic). Succession crises: Wars of Religion, English Civil War,
  War of Spanish Succession [28][47].
- **Ottoman**: transition from fratricide to seniority; the "Sultanate
  of Women" (harem mothers' power) [29][32].
- **Mughal**: succession by war among sons (Shah Jahan vs. brothers;
  Aurangzeb's war 1658-59) [48].
- **China**: Ming and Qing dynastic cycles; the Mandate of Heaven as
  justification for rebellion and for new dynasties [18].
- **Japan**: Tokugawa shogunate; the emperor as sacred figurehead; the
  shogun's legitimacy from imperial delegation and military power [49].
  Imperial succession unbroken (mythical) lineage [59].
- **Kongo**: elective monarchy; Catholic legitimation; civil war
  1665-1709 after succession crisis [57].
- **Southeast Asia**: mandala states persist; European contact begins
  to impose fixed boundaries [56].

### 7.5 Modern (c. 1800-present)

- **Constitutional monarchy**: legitimacy from constitution and
  election; monarch as symbol [50].
- **Republics**: legitimacy from election and constitution; coups and
  revolutions when elections fail.
- **Ideological regimes**: fascist, communist, theocratic. Legitimacy
  from ideology and performance; succession crises (Stalin, Mao)
  often hidden [51].
- **Modern coups**: military coups in the developing world; IMF data
  on coup frequency and success [14].
- **Decolonization**: new states with weak empirical control; legitimacy
  from nationalism and anti-colonial struggle `state-formation.md`.

## 8. Regional and cultural snapshots

### Africa

- **Shilluk** (Sudan): divine kingship; king's body = land; regicide
  on failure [15].
- **Yoruba** (Nigeria): sacred oba; taboo body; council of chiefs
  [15][23][46].
- **Asante** (Ghana): matrilineal succession; queen mother selects
  the Asantehene; Golden Stool as soul of the nation [30][46].
- **Kongo** (Central Africa): elective monarchy; council of nobles and
  matrons; matrilineal clans; Catholic legitimation; civil war
  1665-1709 [57].
- **Buganda** (Uganda): kabaka with council (Lukiiko); clan-regulated
  succession; queen mother (Namasole) [58].
- **Ethiopia**: Solomonic dynasty claimed descent from Solomon and
  Sheba; church coronation; council of notables [46].
- **Zulu** (South Africa): military confirmation of kings; Shaka's
  reforms (see `../information/power.md`).
- **Hausa/Fulani** (West Africa): emirs; Sokoto Caliphate; religious
  legitimation (see `../information/power.md`).

### Americas

- **Aztec/Mexica**: huey tlatoani elected by council from royal
  candidates; new fire ceremony; 11 rulers 1375-1521 [6].
- **Inca**: Sapa Inca as son of the Sun; succession by designation;
  civil war Huascar vs. Atahualpa [19].
- **Maya**: k'uhul ajaw (holy lord); bloodletting; divine kingship
  [44].
- **Haudenosaunee**: sachems chosen by clan mothers; consensus;
  removal ("dehorning") [7].
- **Mississippian chiefdoms**: hereditary chiefs; mound-building
  prestige `state-formation.md`.

### Asia

- **China**: Mandate of Heaven; designation of heir; harem factions;
  dynastic cycles ~200-300 years for major dynasties [18][34].
- **Japan**: emperor as living kami (unbroken mythical lineage);
  shogun's legitimacy from imperial delegation; Tokugawa succession
  [49][59].
- **Korea (Joseon)**: Confucian primogeniture in principle; factional
  politics (sarim); royal succession crises (Gwanghaegun deposed
  1623) [60].
- **India**: dharma-based kingship; adoption common; Mughal succession
  by war among sons; Maratha confederacy [43][48][53].
- **Tibet**: tulku (reincarnation) succession; Dalai Lama and Panchen
  Lama [55].
- **Mongol**: kurultai election; fragmentation [24].
- **Southeast Asia**: mandala states; devaraja; personal, overlapping
  sovereignty; succession often by the strongest son [56].

### Europe

- **Medieval**: partible -> primogeniture; coronation and anointing;
  feudal contract [8][28].
- **Byzantium**: acclamation by army and people; frequent usurpation
  [36].
- **Early modern**: divine right; absolutism; constitutionalism
  [28][47].
- **Modern**: constitutional monarchy; republics; ideological regimes
  [50][51].

### Oceania

- **Hawaii**: mana and kapu; ali'i nui; hanai adoption; regency after
  Kamehameha I's death (kapu abolition 1819) [21] (see `../information/power.md`).
- **Maori**: rangatira; tohunga; rūnanga assemblies; Treaty of
  Waitangi (1840) (see `../information/power.md`).
- **Tonga/Samoa**: sacred chiefs (Tu'i Tonga, Malietoa); genealogical
  rank `state-formation.md`.

### Islamic world

- **Caliphate**: successor to the Prophet; Sunni/Shia split over Ali
  [45]`../information/religions.md`.
- **Ottoman**: fratricide -> seniority; harem factions; Janissary
  depositions [12][29][32].
- **Mamluk**: military election; no hereditary claim [35].
- **Safavid** (Iran): shah as sacred (Shia); succession by war among
  sons; Abbas I designated successor [61].
- **Mughal**: succession by war; Aurangzeb's fratricide [48].

## 9. What matters for a simulation

### 9.1 Mechanisms worth modeling

1. **Legitimacy as a stock with three legs**: legality, justification,
   consent. Track each per ruler and per polity. Events modify legs:
   coronation (+legality, +consent), victory (+justification, +consent),
   defeat (-justification), famine (-justification, -consent), regicide
   of predecessor (+legality for successor if done by right procedure).
2. **Succession rule as a configurable parameter**: primogeniture,
   tanistry, seniority, matrilineal, concubine, army election, council
   election, designation, adoption, reincarnation, regency. Each has a
   defined failure mode and probability of contested succession.
3. **Ritual as a mechanic**: coronation, investiture, acclamation.
   A ruler who is not ritually installed has lower legitimacy and
   higher coup risk. Rituals cost time and resources (priests, nobles,
   army present).
4. **Councils as co-owners of legitimacy**: a council that confirms
   the ruler raises his consent leg; a council that withdraws support
   lowers it. Council members have their own interests and can be
   bribed, purged, or replaced.
5. **Sacred/ritual kingship**: the ruler's body is tied to the land's
   fertility and the people's welfare. Natural disasters and military
   defeat reduce legitimacy; the king may be required to perform
   rituals (rainmaking, new fire) to maintain it.
6. **Performance leg**: victories, harvests, justice, order. A ruler
   who delivers keeps legitimacy; one who fails loses it. This is the
   trigger for most coups.
7. **Succession crisis as an event type**: triggered by no heir,
   multiple heirs, child heir, disputed legitimacy, military defeat,
   fiscal crisis, legitimacy shock, regent overreach. Opens a window
   for coups, civil wars, and fragmentation.
8. **Coup probability**: gated by legitimacy (low), military support
   (high for challenger), elite cohesion (low), and economic stress.
   Use the IMF figures as priors: ~4% of country-years in peace,
   ~7% in civil war; success ~56% in peace, ~47% in war [14].
9. **Regency**: child heirs trigger regencies, which are themselves
   contested (mother, uncle, general, council). Regencies are high-risk
   periods; regents may usurp or install puppets.
10. **Foreign recognition**: a ruler recognized by foreign powers has
    higher legitimacy; an unrecognized claimant has lower.
11. **Gender as a parameter**: succession rules specify male-only,
    male-preference, absolute, or matrilineal; female rulers and queen
    mothers are normal actors, not exceptions.
12. **Adoption and designation**: a ruler can name a non-biological
    heir; this enables merit-based succession at the cost of
    disappointed sons.
13. **Reincarnation succession**: tulku-style; successor is a child;
    guarantees regency and contested recognition.
14. **Truth/record/telling divergence**: keep all three views of
    legitimacy events; let them drift; a usurper who controls the
    chancery rewrites the record.
15. **Performance decay**: without victories or harvests, a ruler's
    justification leg decays; this drives turnover.

### 9.2 What to simplify

- Use a small set of succession rules (5-7) rather than modeling every
  historical variant.
- Model legitimacy as a scalar or 3-vector (legality, justification,
  consent) rather than a full belief network.
- Use discrete events (coronation, victory, defeat, famine) to modify
  legitimacy rather than continuous tracking.
- Model councils as a single "council support" variable plus a few
  named members with interests.
- Use coup probability tables rather than simulating every conspiracy.
- Treat sacred kingship as a modifier on legitimacy and on the
  consequences of natural disasters.
- Treat gender as a rule parameter, not a full social simulation.
- Treat regency as a state with a named regent and a "step-down"
  trigger.

### 9.3 What to ignore (for now)

- Exact genealogical calculations (degrees of consanguinity, Salic law
  details).
- Individual courtier careers and factional micro-politics.
- The full theology of divine right or Mandate of Heaven (model as
  ideology + performance).
- Modern democratic elections in detail (model as "election" event
  with legitimacy outcome).
- The legal details of coronation oaths and constitutional documents.
- The full politics of harem eunuchs and concubine factions (model as
  "mother faction" variable).
- Reincarnation theology beyond the political mechanics.

### 9.4 Concrete priors

- **Reign length**: use regime-type priors. Hereditary monarchy with
  primogeniture: median ~15-20 years. Elective/contested systems:
  median ~5-10 years. Military regimes: median ~3-5 years. Mark as
  estimates [11][12][13][38].
- **Violent succession rate**: ~30-50% of successions in pre-modern
  systems involve violence (estimate, contested) [39].
- **Coup rate**: ~4% of country-years in peace, ~7% in civil war
  (modern data; use as order of magnitude for pre-modern) [14].
- **Coup success**: ~56% in peace, ~47% in war [14].
- **Child heir probability**: depends on mortality; in high-mortality
  eras, ~20-30% of successions involve a minor (estimate).
- **Regency duration**: typically 5-15 years until majority (estimate).
- **Legitimacy decay**: without performance (victories, harvests), a
  ruler's justification leg decays at ~5-10% per year (estimate;
  tune to produce realistic turnover).
- **Female ruler probability**: higher in matrilineal systems, in
  dynasties without male heirs, and in systems where queen mothers
  hold selection power (estimate).
- **Adoption rate**: common in Rome (96-180 CE), China (designation),
  India (when childless); rare in strict primogeniture systems
  (estimate).

### 9.5 Checks for a generated world

- Can the simulation answer: "Ruler X died. Who is the rightful heir
  by the polity's rule? Who contests? Is there a regent? What is the
  coup probability next year?"
- Does a generated history show ~30-50% of successions involving
  violence in pre-modern eras?
- Do regencies produce more coups and factional politics than adult
  successions?
- Do female rulers appear in matrilineal systems and in dynasties
  without male heirs?
- Does a usurper who rules well eventually gain legitimacy?

## 10. Suggested finer sub-categories

The subject is too broad for one note. Suggested splits:

1. **legitimacy-and-ideology.md**: theories of legitimacy (Weber,
   Beetham, Easton, Lipset, Kantorowicz), ideology as justification,
   political religion, propaganda, truth/record/telling.
2. **sacred-kingship-and-ritual.md**: divine kingship, ritual
   legitimation, taboo, regicide, coronation across cultures,
   performance and the king's body.
3. **succession-rules.md**: primogeniture, tanistry, matriliny,
   concubine systems, partible inheritance, adoption, reincarnation,
   regency, with comparative tables.
4. **coups-and-civil-wars.md**: triggers, mechanisms, civil war
   dynamics, fragmentation, re-unification, regent usurpation.
5. **councils-and-assemblies.md**: co-rulership, consent,
   acclamation, representative institutions, queen mothers.
6. **gender-and-succession.md**: female rulers, queen regents, queen
   mothers, Salic law, matrilineal selection.
7. **regency-and-minority.md**: child rulers, regents, the politics of
   minority.
8. **regional-succession.md**: case studies by region (Africa,
   Americas, Asia, Europe, Oceania, Islamic world, Southeast Asia).

These could be written as separate notes if the simulation needs
deeper treatment of any one mechanism.