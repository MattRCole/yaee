# Law and justice

> Research note, not a specification. How rules, courts and punishment work across
> societies - customary and written law, local and imperial courts, judges, evidence,
> compensation, exile, fines, enforcement, prisons, merchant law, religious courts,
> family law, legal pluralism - with numbers and sources, so a world simulation can
> pick mechanisms that produce believable legal worlds. Figures tagged "estimate"
> or "contested" are not direct measurements. Sources are keyed in
> `law-and-justice-sources.md`; a bracketed number such as `[12]` refers to that
> entry.

Related notes in this category:
[`state-formation.md`](state-formation.md) (polity types and collapse),
[`legitimacy-and-succession.md`](legitimacy-and-succession.md) (rulers,
ritual, succession), [`tax-and-administration.md`](tax-and-administration.md)
(extraction and administration).

Units: people; cases per year; fines in the source's currency and year (silver
shekels, solidi, shillings, taels, birr, etc.); rates per 100,000 population;
years. Conversions and arithmetic are the author's.

## 0. Summary

1. **Customary law is the default.** Unwritten rules enforced by community,
   elders and kin resolve most disputes; compensation and reconciliation
   dominate. Modern surveys still find 80-90% of disputes handled by
   customary systems in many low-income or fragile states [1][2][3][4][5].
2. **States add tiers, not replacement.** Written codes publicize and
   legitimize justice, but local courts keep most cases; serious crime and
   appeals flow upward (household -> village -> magistrate -> provincial ->
   royal/imperial), alongside religious and merchant courts
   [2][7][17][27][30].
3. **Proof tracks literacy and technology.** Oath and compurgation dominate
   where writing is scarce; ordeal is the fallback when human proof fails;
   documents, confession and torture grow with bureaucracy. In England, ordeal
   was mandatory for accused thieves from 1166 and disappeared by 1219
   [36][37][38].
4. **Sanction type tracks state capacity.** Compensation (wergild/diya)
   dominates kin-based orders; corporal punishment, mutilation, exile and
   death dominate state orders; fines fund rulers; imprisonment as punishment
   is an 18th-century invention [43][44][45][51].
5. **Legal pluralism is normal.** Customary, religious, merchant and state
   courts run in parallel; states usually defer on family and personal law
   (Ottoman millet, colonial India, modern Africa)
   [2][6][22][26][52].
6. **Compliance scales with capacity.** Communal enforcement (hue and cry,
   tithing, watch) substitutes for professional police in small societies;
   professional police and prisons follow urbanization [50][51].

## The problem

A simulation that says "there is a lord in a castle" has skipped the question
this note exists to answer: by what rule does the lord judge, who can appeal, what
happens to a thief, and why does anyone obey. Law is not a label; it is a set of
mechanisms that turn disputes into decisions, decisions into obedience, and
obedience into legitimacy. The useful quantities for a simulation are:

- **Legal order type**: customary (unwritten, community-enforced), codified
  (written, state-enforced), or mixed/legal-plural.
- **Court tier**: household/kin, village/elder, local magistrate, provincial
  governor, royal/imperial, plus religious courts and merchant courts.
- **Who judges**: elders, chiefs, priests, magistrates, professional judges,
  councils, juries, plus lawyers/notaries who argue and authenticate.
- **Evidence standard**: oath, compurgation (oath-helpers), ordeal, witness,
  document, confession, torture, plus benefit of clergy and sanctuary.
- **Sanction type**: compensation to victim (blood money/wergild/bot), fine to
  the ruler, corporal punishment, mutilation, slavery, exile, imprisonment,
  death.
- **Enforcement mode**: hue and cry/communal, night watch, professional police,
  private prosecution, thief-takers.
- **Access**: who can bring a case, who is protected, who is outside the law;
  gender and status.
- **Legal pluralism**: how many legal orders operate in parallel and which
  defers to which.
- **Legitimacy effect**: how much the legal order supports the ruler's authority.

## Master table: mechanisms

| Mechanism | Core claim | Where it bites | Source |
|-----------|------------|----------------|--------|
| Customary law | Unwritten rules enforced by community, elders, kin; compensation and reconciliation dominate | Stateless and rural societies; still 80-90% of disputes in many developing states | [1][2][3] |
| Written codes | State proclaims rules; status-differentiated penalties; king as guarantor of justice | Ancient Mesopotamia, Rome, China, Islam, Hindu India | [7][8][17][54] |
| Religious courts | Canon, rabbinic, Sharia, dharmashastra courts handle family, morals, clergy; coexist with state courts | Medieval Europe, Islamic world, Hindu India, Jewish communities | [21][22][54][55] |
| Merchant law | Transnational customary commercial law; piepowder courts at fairs; merchant judges | Medieval Europe, Silk Road, Islamic trade | [52] |
| Royal/imperial courts | Central judge (king, governor, qadi) hears serious cases; local courts handle the rest | Empires, large states | [14][17][21] |
| Local courts | Elders, chiefs, magistrates handle most cases; cheap, close, culturally familiar | Villages, towns, customary systems | [1][3][5] |
| Judges | Lay prominent citizens (Roman *iudex*), professional magistrates (China), priests (Islamic qadi), chiefs (Africa), muftis | All eras | [21][27][28][17] |
| Lawyers/notaries | Advocates argue; notaries authenticate; absent in many systems (China, Islam) | Roman, medieval Europe, civil-law states | [27][30] |
| Evidence by oath | Sworn statement, often over relics; perjury is sacrilege | Illiterate societies; medieval Europe | [37][38] |
| Compurgation | Accused clears self with oath-helpers | Early medieval Europe | [37] |
| Ordeal | Divine judgment via fire/water/iron; used when human proof fails | Medieval Europe, c. 500-1215; many cultures | [36][37][38] |
| Benefit of clergy / sanctuary | Clergy tried in church courts; criminals claim 40 days' refuge in churches | Medieval England | [58] |
| Compensation (wergild) | Money/goods to victim's kin instead of blood feud | Germanic, Islamic, African, many customary | [43][44][45] |
| Islamic criminal categories | Hudud (fixed, God's claim), qisas (retaliation/diya), ta'zir (discretionary) | Islamic world | [9][57] |
| Corporal/mutilation | Body punished; status-differentiated | Ancient codes, medieval towns, Byzantium | [7][18][55] |
| Exile/banishment | Removal from community; often instead of death | Medieval Europe, Rome, China, sanctuary | [39][40][41][58] |
| Imprisonment | Holding for debt/trial; punishment only from 18th c. | Debtors, accused, political prisoners | [51] |
| Enforcement (hue and cry, watch) | Communal pursuit and night watch; no professional police | Medieval England, Rome (vigiles) | [50] |
| Fines to ruler | Public penalty; funds the state | All states with central authority | [45][46] |
| Legal pluralism | Customary, religious and state law run in parallel; state defers on family/minor matters | Colonial India, Ottoman millet, Indonesia, South Africa, tribal US | [2][6][26] |
| Legal legitimation | Ruler's authority rests on being seen to do justice | All polities | [47][48][49] |
| Family law | Marriage, divorce, dowry, inheritance, guardianship; often religious/customary | All societies | [7][27][54][59][60] |

## Slice through the ages

### Prehistory (before writing)

No state, no courts, no codes. Disputes are settled by the people involved, their kin, and respected elders. The dominant mechanisms are:

- **Blood feud and vengeance**: kin groups retaliate for injury; "revenge always coexisted with a compensation option" [44].
- **Compensation**: payment in goods or livestock to the victim's kin to end a feud (wergild, blood money) [43][44].
- **Mediation/conciliation**: elders or "big men" broker settlements; no coercive authority, only persuasion [2].
- **Ordeals and oaths**: where witnesses fail, divine judgment is invoked (earliest references c. 500 CE in Francia, but roots earlier) [36].
- **Ostracism/exile**: removing a dangerous person from the group.
- **Enforcement is communal**: hue and cry, kin obligation, reputation; no police [50].

Customary law is "bottom up": rules evolve from practice and are enforced by reputation, kin obligation, and the threat of exclusion [2]. A leader who pushes too hard loses followers; mobility is the safety valve (see `state-formation.md`).

### Ancient (c. 3000 BCE - 500 CE)

The first written codes and state courts appear with the first states.

- **Mesopotamia**: the Code of Hammurabi (c. 1760 BCE) has 282 laws in if-then form, covering trade, family, injury, professional liability. Penalties are status-differentiated (awilum/mushkenum/wardum) and include lex talionis ("an eye for an eye") for equals, silver payments for lower-status victims, and death for ~30 offences including theft of temple/palace property [7][8][10]. Women retained dowry rights and could initiate divorce for abuse [59]. Modern scholars treat it as a royal proclamation of justice more than a judge's manual [8].
- **Rome**: three procedural systems (legis actiones, formulary, cognitio extraordinaria). Civil cases: magistrate sets the issue, then a lay *iudex* (from the *album iudicum*) decides; criminal cases use boards of ~50 jurors drawn from panels of 400+ [27][28]. Provincial governors toured assize centres and heard cases; appeals went up the hierarchy. Local courts handled minor matters [30][31]. Enforcement: vigiles (7 cohorts of 1000) as firemen and night watch under Augustus; Urban Cohorts as riot police [50][27]. Marriage by consent; dowry (dos) returned on divorce; patria potestas [27].
- **China (Qin/Han)**: the emperor holds supreme judicial power; local magistrates combine administration and justice. Qin standardized weights, measures and writing to make the population legible and taxable [17][19]. The Qin penal system had at least seven degrees of punishment with 23 sub-levels [20]. Unofficial law enforcement rewarded subjects for arresting or denouncing criminals [23]. No professional lawyers; litigants presented their own cases; "litigation masters" were despised.
- **India (Maurya/Gupta)**: dharma-based kingship; the king upholds cosmic order; dharmashastra (Manusmriti, c. 200 BCE - 200 CE) sets duties by varna and ashrama, marriage, inheritance, punishment [54]. Succession by designation or eldest son; contested successions frequent.
- **Mesoamerica (Aztec)**: palace courts in Tenochtitlan - *tlacxitlan* (criminal/commoner), *teccalli* (civil/commoner), *tecpilcalli* (military/noble) - plus local courts in towns. Most crime handled locally by senior warriors; serious cases appealed to the capital. No prisons; death was common for a long list of offences; lesser crimes paid restitution or slavery; exile was rare. Women could own property and bring cases; polygyny for nobles [11][12][13].
- **Andes (Inca)**: the Inca or his governors/curacas were judges; witnesses confronted the accused; no appeals; cases resolved within five days; serious cases to the governor or ruler. No pecuniary fines - "extirpation of the evils" preferred over money. Death, torture, whipping, exile, degradation of family. Marriage regulated; polygyny for the Sapa Inca [15][16].
- **Byzantium (from 330 CE)**: Roman law continued in Greek; the Ecloga (726) later enhanced women's and children's rights, reduced the death penalty (mutilation instead), and paid judges to curb bribery [55].

### Medieval (c. 500-1450 CE)

- **Europe**: law is a mix of customary, royal, and ecclesiastical. Royal courts (eyres, assizes) tour the counties; local hundred/manorial courts handle most disputes. Evidence by oath and compurgation dominates; ordeal (fire, water, hot iron) is used when human proof fails, mandatory for accused thieves under the Assize of Clarendon (1166), and disappears by 1219 after the Fourth Lateran Council (1215) forbade clergy to participate [36][37][38]. Trial by battle persists in appeals of felony. Benefit of clergy and church sanctuary (40 days, then abjuration of the realm) protect criminals [58]. Enforcement: hue and cry, watch and ward, parish constables, sheriffs; no professional police [50]. Prisons hold debtors and the accused; punishment is execution, mutilation, fine, exile [51].
- **Scandinavia/Germanic**: wergild tariffs; Frostathing/Gulathing laws; the Thing (assembly) as court; partible inheritance common; blood feud coexisted with compensation.
- **Islamic world**: the *qadi* (judge) is appointed by the ruler, hears disputes in a mosque or his home, applies Sharia. Jurisdiction includes family law absolutely; tort/criminal matters involving a victim; not rebels/heretics or division of spoils (Umayyad period) [21][25]. Non-Muslims keep their own courts. *Mazalim* (complaints of abuse) go to the ruler/governor; *sulh* (amicable settlement) is preferred over adjudication [22][23]. No appeals unless the judge was incompetent or contradicted consensus [22]. Criminal law: hudud (fixed penalties for theft, adultery, drinking, apostasy, highway robbery, false accusation), qisas (retaliation for murder/injury, with diya as compensation), ta'zir (discretionary) [9][57]. The muhtasib (market inspector) enforces weights, measures and morals.
- **China (Tang/Song)**: three judicial offices (Dalisi, Xingbu, Yushitai); "three-department review" for heavy cases; district magistrates could only administer light/heavy stick beatings; exile was the heavier punishment and flowed upward [19]. Ming: five punishments (stick beating light/heavy, penal servitude 1-3 years, life exile 2000-3000 li, death by strangulation/decapitation) plus supplemental "death by slicing" [18].
- **Africa**: customary courts of chiefs/elders handle most disputes; compensation, reconciliation, and restoration dominate; state courts are urban and formal. In South Africa ~1,500 traditional rulers bring affordable justice to rural populations [5]. Indigenous North American systems (Iroquois, Navajo, Cherokee) use clan mothers, consensus, and peacemaking to restore harmony rather than punish [53].
- **Mongol Empire**: the Yassa, a secret oral law built from wartime decrees, banned blood feuds, adultery, theft, bearing false witness, and cattle raiding; theft punished by death; religious freedom for those who obeyed; no written public code [56].
- **Japan**: ritsuryo codes (7th-8th c.) modelled on China; later Tokugawa status law (bakuhan) and family registers (ninbetsucho) track population and rank.

### Early modern (c. 1450-1800)

- **Europe**: state courts expand; professional judges and lawyers replace lay *iudices*; Roman law is revived in universities; torture becomes routine for serious crime in continental Europe; the Carolina (1532) codifies procedure. Banishment becomes a common urban punishment [39][40]. Merchant law (lex mercatoria) operates in parallel through piepowder courts at fairs [52]. Sanctuary declines; Henry VIII restricts it; abolished 1624 [58].
- **Ottoman Empire**: *sharia* courts (qadi) plus *kanun* (sultanic law) for criminal/tax matters; *mazalim* and *siyaset* (discretionary) penalties; tax farming persists [22]. Legal pluralism: millet system lets religious communities govern family law.
- **Colonial Americas**: European law imposed; indigenous customary law survives in modified form; slavery and caste shape who is protected. Legal pluralism institutionalized: personal law by religion/caste in India; tribal courts in the US.

### Modern (c. 1800-present)

- **Codification**: Napoleonic Code (1804), German BGB, etc.; law becomes a professional, written, state monopoly.
- **Adversarial vs inquisitorial**: common-law jury trial vs civil-law judge-led investigation.
- **Rights and due process**: presumption of innocence, legal aid, appeals, human-rights limits on punishment. Prisons become the standard sanction [51].
- **Professional police**: from the 19th c. (Peel's Metropolitan Police, 1829).
- **Customary law persists**: 80-90% of disputes in many developing/fragile states still go to customary/informal systems [1][3][4]; modern states increasingly recognize or regulate them (legal pluralism).

## Customary law

Customary law is "a system of rules of obligation and governance processes that spontaneously evolve from the bottom up within a community" [2]. It is the default legal order for most of human history and still the dominant one for much of the world's population.

Common features [2][5][6]:

- **Unwritten**, but not lawless: rules are known, invoked, and argued.
- **Elders/chiefs as mediators/arbitrators**, not coercive judges; leadership arises by persuasion [2].
- **Participatory and public**: disputants, witnesses, neighbours speak.
- **Reconciliation over punishment**: restoring relationships, not just assigning blame.
- **Compensation in kind**: livestock, goods, labour, or symbolic payments.
- **Status- and gender-differentiated access**: women, minorities, or lower-status groups may have reduced standing [6].
- **Plural**: 50+ distinct customary orders in southern Sudan alone; ~300 in Indonesia [6].
- **Peacemaking (indigenous Americas/Oceania)**: Navajo hozhooji naat'aanii restores harmony through community dialogue; Iroquois clan mothers select sachems by consensus [53].

Scale of use today (estimates) [1][3][4][5]:

| Context | Share of disputes handled by customary/informal systems |
|---------|--------------------------------------------------------|
| Low-income / fragile states | 80-90% |
| Sub-Saharan Africa (preference) | 53% prefer customary; 38% would use government courts |
| Ethiopia | 43% of disputes; ~3 million/year |
| Oromia (Ethiopia) customary courts | 361,685 cases in 9 months (2023-24) |
| Botswana | ~80% of criminal, ~90% of civil cases |
| Vanuatu rural | primary forum for the majority (rural = 77% of population) |
| Liberia | customary used 12x formal for divorce, 40x for other family disputes |

## Written codes

Written law appears when states need to standardize, publicize, and legitimize rules beyond memory.

- **Hammurabi** (c. 1760 BCE): 282 laws, if-then, status-differentiated, lex talionis for equals [7][8].
- **Twelve Tables** (Rome, c. 450 BCE): first written Roman law; procedural formalism [27].
- **Qin laws** (China, 3rd c. BCE): standardized, with severe penal scales; manuscripts show 7+ punishment degrees [20].
- **Dharmashastra** (India, c. 200 BCE onward): Manusmriti, Yajnavalkya, Narada; dharma as duty/righteousness; king enforces; caste-differentiated [54].
- **Islamic fiqh**: not a single code but a jurists' tradition; applied by qadis; later codified (e.g. Ottoman Mejelle, 1876). Criminal categories: hudud, qisas, ta'zir [9][57].
- **Byzantine**: Ecloga (726, in Greek), Basilika (9th c.); enhanced women's rights; mutilation replaces death [55].
- **Mongol Yassa**: secret oral law; wartime decrees; death for theft/cattle raiding; religious freedom [56].
- **Germanic codes**: Salic, Visigothic, Lombard; wergild; partible inheritance.
- **Japanese ritsuryo** (7th-8th c.): Chinese-style penal and administrative codes.
- **Napoleonic Code** (1804) and successors: modern codification.

Written codes serve to **publicize** the ruler's justice, **standardize** across territory, and **legitimize** power ("I, Hammurabi, king of justice...") [7][8]. They are often not applied literally by judges; they are proclamations and reference points [8].

## Courts: royal/imperial vs local

Most states run a **tiered** system:

| Tier | Who | Typical cases | Source |
|------|-----|---------------|--------|
| Household/kin | Family elders | Domestic, minor disputes | [2][5] |
| Village/local | Elders, chiefs, headmen | Most everyday disputes, minor crime | [1][3][5] |
| Town/magistrate | Magistrate, qadi, alcalde | Civil and criminal, mid-level | [17][21][30] |
| Merchant | Consuls, aldermen, fair officials | Trade disputes, bills, partnerships | [52] |
| Religious | Priests, qadi, beit din, pandits | Family, morals, clergy, heresy | [21][22][54] |
| Provincial | Governor, high judge | Serious crime, large civil, appeals | [30][31] |
| Royal/imperial | King, emperor, high court | Treason, death penalty, appeals, policy | [17][21][30] |

- **Rome**: municipal courts for minor matters; provincial governors toured assize centres annually; appeals upward; emperor as final resort [30][31].
- **China**: county magistrate (combining admin and justice) -> prefect -> provincial -> central three offices -> emperor; death penalty cases individually presented to the emperor [17][19].
- **Aztec**: local courts -> capital palace courts -> ruler every 12 days for difficult cases [13].
- **Inca**: local curaca -> provincial governor -> ruler; annual inspection by judges from Cusco checking officials [14][15].
- **Islamic**: qadi (local) -> chief qadi -> mazalim to ruler/governor [21][22].
- **Merchant**: piepowder courts at fairs settle trade disputes in days; merchant judges apply custom [52].

Local courts handle the vast majority of cases; higher tiers are for serious crime, appeals, and political matters [1][30].

## Judges, elders, priests, lawyers

| Who judges | Where | Training | Source |
|------------|-------|----------|--------|
| Elders/chiefs | Customary systems (Africa, Oceania, Americas) | None formal; reputation, age, kin standing | [2][5][6] |
| Priests | Temples (Mesopotamia, Egypt), Islamic qadi, medieval church courts, Hindu pandits | Religious learning; in Islam, fiqh study | [21][27][54] |
| Lay prominent citizens | Roman *iudex*, centumviri | None legal; social standing | [27][28] |
| Magistrates | China, Rome (provincial), medieval towns | Administrative; in China, examination system (later) | [17][30] |
| Professional judges | Modern states, some Islamic courts | Law degrees, exams | [21][22] |
| Councils/juries | Rome (jurors), medieval Europe (juries from 12th c.), Islamic shura | Varied | [27][37] |
| Lawyers/advocates | Roman patroni, medieval church/common-law advocates, civil-law notaries | Legal training; absent in China/Islam | [27][30] |
| Muftis | Islamic courts (consulted by qadi) | Fiqh scholarship | [22] |

- **Roman *iudex***: a layman chosen by both parties from a list; decides facts and law; no power to execute [27].
- **Islamic qadi**: single judge, may consult muftis; no appeal except incompetence/contradiction of consensus; courts in mosques or homes, open to public [22].
- **Chinese magistrates**: one per county, covering ~200,000 people in Qing times; administered both law and government; "honesty bonus" pay acknowledged corruption (see `tax-and-administration.md`)[17].
- **African chiefs**: ~1,500 traditional rulers in South Africa; structured hierarchy down to village headmen [5].
- **Lawyers**: Rome had no bar and no required representation; China discouraged litigation masters; Islam has no lawyers (qadi hears parties directly); medieval Europe developed advocates in church and royal courts; civil-law notaries authenticate documents.

## Evidence and oaths

Pre-modern proof relies heavily on **oaths** and, when human evidence fails, on **ordeals** and **documents**.

- **Oath**: a sworn statement, often over relics or sacred objects; perjury risks mortal and immortal reputation [37][38]. In illiterate societies, the oath is the standard proof.
- **Compurgation (wager of law)**: the accused clears himself with oath-helpers (compurgators) who swear to his credibility; most common proof in early medieval Europe [37].
- **Ordeal**: divine judgment - hot iron, hot/cold water, accursed morsel. Used when witnesses are lacking; mandatory for accused thieves in English royal courts after 1166; disappears by 1219 after Lateran IV (1215) [36][37][38]. Ordeals appear in many cultures (Visigothic Spain, etc.) [38]. Outcomes may have been manipulated (contested) [38].
- **Witnesses**: testimony, often with kin or neighbour backing; in Aztec courts witnesses swore oaths and judges cross-examined [13].
- **Documents**: charters, contracts, registers; in Rome and China, written evidence is strong; in Inca, khipu records [15][27].
- **Torture**: used in Rome for slaves; routine in continental Europe early modern; in China, interrogation and confession; Aztec had no torture [12][17].
- **Confession**: in China, confession is central; torture used to obtain it; in Rome, confession is one proof among many [17][27].
- **Benefit of clergy**: clergy could claim trial in church courts, a major loophole in medieval England [58].
- **Sanctuary**: criminals claiming refuge in churches gained 40 days' protection, then had to abjure the realm or surrender [58].

Where writing is scarce, **oral testimony and oaths** carry the weight; where writing exists, **documents** dominate [27][17].

## Compensation (blood money) vs corporal punishment

Two great traditions:

**Compensation (restorative)**: payment to the victim/kin to end feud and restore balance.
- **Wergild** (Germanic): "man payment"; for killing a freeman, ~200 solidi typical; all other tariffs scaled to it (eye = half a wergild) [44][45][46].
- **Anglo-Saxon**: prince 1,500 shillings, peasant 40 shillings; Welsh even less [45].
- **Islamic diya**: blood money for unintentional homicide; full or half depending; talion (qisas) available for intentional murder [9][57].
- **African customary**: cattle, goods, or symbolic payments; reconciliation focus [5][6].
- **Frisia**: almost all disputes settled by monetary compensation; few corporal punishments [46].
- **Navajo peacemaking**: restoration and harmony; compensation and apology [53].

**Corporal/punitive**: body and life punished by the community/ruler.
- **Lex talionis** (Hammurabi): eye for eye, bone for bone, for equals; mutilation (tongue, hands, breasts, ear) [7][10].
- **Aztec**: death for a long list; mutilation, slavery, exile, head-shaving, house demolition [12].
- **China**: five punishments, escalating to death by slicing for the gravest crimes [18].
- **Byzantium**: mutilation (blinding, nose-slitting, amputation) replaces death for many crimes; equal punishment across classes [55].
- **Medieval towns**: flogging, mutilation, execution; banishment common [39][40].
- **Islamic hudud**: fixed penalties (amputation for theft, stoning/flogging for adultery, flogging for drinking, death for apostasy/highway robbery) applied only when strict evidence standards are met; qisas allows retaliation or forgiveness+diya; ta'zir discretionary [9][57].

**Key tension**: compensation needs the offender (or kin) to pay; corporal punishment needs a state to inflict it. As states grow, punishment shifts from compensation to public penalty, but compensation never disappears - it survives in civil damages and in customary systems [44][43].

**Parallel application**: even where corporal punishment exists, compensation is often added (Roman *bot* + *wite* + *wergild*; Islamic diya alongside qisas) [44][9].

## Exile and banishment

Exile removes a person from the community instead of killing or mutilating them.

- **Roman**: *relegatio* (temporary removal) and *exsilium* (voluntary/permanent exile to avoid worse); used for political enemies and citizens avoiding execution [40][42].
- **Medieval Europe**: banishment is common in towns; Basel recorded banishments 1357-1473 in *Leistungsbücher*; most common verdict: one year, five miles from the city [39]. Kampen: banishment for morality offences and petty theft; sometimes combined with flogging/mutilation [40].
- **Sanctuary**: criminals in churches for 40 days, then abjuration of the realm; ~75,000 abjurors in high Middle Ages (estimate) [41][58].
- **Early medieval politics**: ~300 cases of political exile 400-700 CE in the West; bishops and royals banished within the kingdom [42].
- **England**: abjuration of the realm - felons who gained sanctuary confessed to the coroner and were exiled [41].
- **China**: life exile (2000-3000 li) is one of the five punishments; lighter than death [18].
- **Aztec**: exile was rare but implemented; refusal to go to war brought exile and public shame [12].
- **Inca**: exile less common; death preferred for serious crime [15].

Exile is cheap (no executioner, no prison) and reversible; it also exports trouble. It works best where there is a "outside" to send people to and where communities are small enough that absence is felt [39][42].

## Fines

Fines are payments to the ruler/lord, distinct from compensation to the victim.

- **Anglo-Saxon**: *wite* (public fine to king/lord) alongside *bot* (compensation to victim) and *wergild* [45].
- **Medieval towns**: amercements (fines at the lord's mercy) for minor offences; a major revenue source.
- **Roman**: fines for minor offences; *multa*.
- **Islamic**: *ta'zir* (discretionary) punishments include fines [9][57].
- **China**: fines in cash or goods; the Ming code specifies beating + fine combinations [18].
- **Aztec**: restitution for minor offences; fines less central than in Europe [12].

Fines turn crime into revenue and give the ruler a stake in enforcement; they also create incentives for over-enforcement and corruption (a recurring pattern) (see `tax-and-administration.md`).

## Enforcement and policing

Pre-modern states rarely maintain a professional police force; enforcement is communal and delegated, scaling with state capacity.

- **Communal (hue and cry)**: in medieval England, anyone witnessing a crime raised the alarm; all able-bodied men were legally bound to pursue; failure to assist was fined. Tithings (10 households), hundreds, and shires formed the mutual-pledge system; sheriffs (shire-reeves) led pursuit [50].
- **Watch and ward**: citizens drafted for night patrol; guard gates, enforce curfew, sound alarms; Statute of Winchester (1285) formalized it [50].
- **Rome**: vigiles (7 cohorts of 1,000) served as firemen and night watch; Urban Cohorts handled riots; Praetorians guarded the emperor [50][27].
- **Islamic**: shurta (police) under the governor; the muhtasib (market inspector) enforced weights, measures and morals; hisba as market regulation.
- **China**: no professional police; magistrates used runners/bailiffs; subjects rewarded for arresting or denouncing criminals [23].
- **Private prosecution**: in England and elsewhere the victim or kin initiates prosecution; the state rarely prosecutes minor crime; "thief-takers" paid per capture in the 18th c.
- **Justices of the peace**: unpaid local magistrates (England, from 14th c.) combining judicial and police functions.

A state can enforce law without police if communities are small, kinship is strong, and the hue and cry is credible. As cities grow and kinship weakens, professional enforcement becomes necessary [50].

## Prisons and detention

Imprisonment as punishment is a modern invention (18th c.). For most of history, prisons hold people: debtors until they pay, accused awaiting trial, political prisoners [51].

- **Mesopotamia**: earliest detention references (Code of Ur-Nammu, c. 2100 BCE) for debt and theft [51].
- **Rome**: the Mamertine Prison held prisoners before execution; carcer for detention; not long-term punishment [51].
- **Medieval Europe**: gaols in castles and town halls; debtors' prisons; dungeons in fortifications; few long sentences [51].
- **China**: prisons for detention; penal servitude (1-3 years) is labour, not confinement [18][19].
- **Aztec/Inca**: no prisons; immediate punishment or slavery [12][15].
- **Houses of correction**: Bridewell (London, 1550s) and workhouses confined the idle and petty offenders; precursors of the modern prison [51].
- **18th c.**: Beccaria and Howard reform; penitentiaries replace corporal punishment [51].

Prisons are expensive (guards, food, buildings) and pre-modern states rarely afford them; hence the preference for fines, mutilation, exile, and execution [51].

## Merchant and commercial law

Where trade matters, merchants create their own law parallel to state law.

- **Lex mercatoria** (11th-16th c.): transnational customary commercial law; uniform rules across borders; bills of exchange, maritime insurance, partnerships [52].
- **Piepowder courts**: temporary courts at fairs; merchant judges (mayor, market officials, merchants); speedy resolution (between tides); apply custom, not formal law [52].
- **Islamic**: hisba (market inspection by muhtasib); qadi courts for commercial disputes; partnership contracts (mudaraba, musharaka).
- **Roman**: praetor peregrinus handled foreigners' commercial cases; commercial actions.
- **Hanseatic**: kontors with their own courts and privileges.
- **Reputation and ostracism**: bad merchants are excluded from trade; enforcement by community, not state.

Merchant law is an example of legal pluralism: a specialized order with its own courts, judges, and procedures, operating alongside state and customary law [52].

## Religious courts

Religious courts handle family, morals, clergy, and heresy; they often persist even after state courts exist.

- **Canon law (Catholic)**: ecclesiastical courts for marriage, wills, clergy discipline, heresy; appeals to Rome; benefit of clergy [58].
- **Rabbinic (Jewish)**: beit din; halakha; communal autonomy under millet.
- **Islamic**: qadi applies Sharia; family law absolutely; mazalim to ruler [21][22].
- **Hindu**: dharmashastra; king enforces dharma; pandits advise [54].
- **Buddhist**: vinaya courts in monasteries.
- **Legal pluralism**: religious courts coexist with state courts; the state often defers on family and moral matters [2][6].

## Family law

Marriage, divorce, dowry, inheritance, and guardianship are central to legal systems and are often the domain of religious or customary courts.

- **Mesopotamia**: marriage contracts; dowry remains wife's property; divorce possible for abuse or non-support [59].
- **Rome**: marriage by consent; dowry (dos) returned on divorce; patria potestas; succession by agnatic lines [27].
- **China**: marriage as family alliance; dowry/bridewealth; divorce grounds in Tang code; inheritance by sons [17][19].
- **Islamic**: marriage contract (nikah); mahr (dower) to wife; divorce by talaq (husband) or khul' (wife, with compensation); fixed inheritance shares (Quran) [9][21].
- **Hindu**: dharmashastra on marriage, stridhana (woman's property), inheritance by caste and varna [54].
- **Canon law**: marriage as sacrament; indissoluble; annulment; dowry disputes [58][60].
- **Germanic**: bridewealth and dowry; partible inheritance [60].
- **Aztec/Inca**: marriage regulated; polygyny for elites [12][15].

Family law is where legal pluralism is most visible: states often leave it to religious or customary courts [2][6].

## Legal pluralism

Most real legal systems are mixed: multiple legal orders operate in parallel, and the state decides which defers to which.

- **Ottoman millet**: religious communities (Orthodox, Jewish, Armenian) govern their own family and personal law; state courts handle criminal/tax matters [22].
- **Colonial India**: personal law by religion (Hindu, Muslim, Christian, Parsi); British courts apply it [2][6].
- **Indonesia**: ~300 customary orders plus state and Islamic law; village heads and religious courts [6].
- **South Africa**: customary law recognized alongside common law; Constitutional Court mediates [5].
- **Tribal US/Canada**: tribal courts apply customary law; federal/state courts for major crimes [53].
- **Conflict rules**: repugnancy clauses (customary law applies unless repugnant to justice/natural law); hierarchy of norms.

Model legal pluralism as: a set of legal orders, each with jurisdiction over certain matters and persons; a conflict rule determines which applies when they overlap [2][6].

## Women's legal status

Women's capacity to sue, own, inherit, and divorce varies widely and is a key axis of legal difference.

- **Mesopotamia (Hammurabi)**: dowry is wife's property; divorce for abuse/non-support; but penalties and testimony status-differentiated [7][59].
- **Rome**: women under tutela (guardianship) in early law; later gained property and divorce rights; patria potestas [27].
- **Islamic**: women contract marriage, own property, inherit (half the male share), initiate divorce (khul'); testimony weighted [9][21].
- **Hindu (dharmashastra)**: stridhana (woman's property); inheritance limited; widow remarriage restricted in later texts [54].
- **Customary Africa**: women often have reduced standing in customary courts; but can be powerful in specific roles (queen mothers) [6][23].
- **Aztec**: women could own property, trade, and bring cases [12].
- **Inca**: women had property rights in some contexts; but public legal role limited [15].
- **Byzantium (Ecloga)**: enhanced women's rights in family law; curtailed father's power [55].

## Law legitimizes power

Law is not only a tool of power; it is a **source** of legitimacy. The ruler who does justice is obeyed not only from fear.

Mechanisms [47][48][49]:

- **Divine/religious legitimation**: Hammurabi as "king of justice" appointed by gods; Islamic ruler as defender of Sharia; Chinese emperor as Son of Heaven whose mandate depends on just rule; Egyptian pharaoh as guarantor of ma'at (order) [7][17][21].
- **Procedural regularity**: Weber's legal-rational authority - obedience rests on belief that rules are general, enacted by correct procedure, and applied impersonally [47][48][49].
- **Accessibility**: a ruler who hears petitions (Inca royal tours, Chinese "three departments", Islamic mazalim) signals justice [14][17][22].
- **Ideology of the fair judge**: the king as ultimate arbiter; "justice" is a core claim of sovereignty from Hammurabi to modern constitutionalism [7][8].
- **Reciprocity**: law binds the ruler too (at least in theory); arbitrary rule undermines legitimacy [47].

Weber's three ideal types - traditional, charismatic, legal-rational - map onto legal orders: customary/traditional, revolutionary/charismatic, and codified/bureaucratic [47][48]. A polity's legal order is part of its cohesion (see `state-formation.md`).

## Cross-cultural snapshots

| Region | Legal order | Courts | Evidence | Sanctions | Notes |
|--------|-------------|--------|----------|-----------|-------|
| Africa (customary) | Customary, unwritten | Chiefs/elders, community assemblies | Oath, witness, ordeal (some) | Compensation, reconciliation, fines, exile | 80-90% of caseload in many states; Botswana ~80% criminal / ~90% civil [4][6] |
| Africa (Islamic, e.g. Sokoto) | Sharia + customary | Qadi, alkali courts | Oath, witness, confession | Diya, qisas, ta'zir | Written administration in Sokoto (see `tax-and-administration.md`) |
| Americas (Aztec) | Codified (unwritten but standardized) | Local + palace courts | Oath, witness, cross-examination | Death, mutilation, slavery, exile (rare), restitution | No prisons; no torture [11][12][13] |
| Americas (Inca) | Royal decree + custom | Curaca -> governor -> Inca | Witness confrontation | Death, torture, whipping, degradation; no fines | No appeals; 5-day resolution [14][15][16] |
| Americas (Maya) | City-state customary | Local councils | Oath, witness | Compensation, corporal | Less centralized |
| Americas (Iroquois/Navajo/Cherokee) | Customary, kin-based | Clan mothers, councils, peacemakers | Oral testimony, consensus | Restoration, compensation, peacemaking | Harmony restoration, not punishment [53] |
| Asia (China) | Codified (Qin onward) | Magistrate -> multi-tier -> emperor | Confession, witness, document, torture | Five punishments + slicing | Emperor supreme; magistrates combine roles [17][18][19] |
| Asia (Islamic) | Sharia + qanun | Qadi, mazalim, shurta | Oath, witness, confession | Diya, qisas, ta'zir, discretionary | Non-Muslim courts; sulh preferred [21][22][23][57] |
| Asia (India, Hindu) | Dharmashastra + customary | King, pandits, panchayat | Oath, witness, document | Fines, corporal, mutilation, exile | Varna-differentiated; king enforces dharma [54] |
| Asia (India, Mughal) | Sharia + customary + zabt | Qazi, panchayat | Oath, witness | Diya, fines, corporal | Panchayat customary persists (see `tax-and-administration.md`) |
| Asia (Byzantium) | Roman law in Greek | Emperor, judges, nomikoi | Document, witness | Mutilation replaces death; equal classes | Ecloga 726; Basilika 9th c. [55] |
| Asia (Japan) | Ritsuryo, then Tokugawa status law | Magistrates, family registers | Document, witness | Corporal, exile, fines | Population tracking via ninbetsucho |
| Europe (medieval) | Customary + royal + canon | Manorial, hundred, eyre/assize, church | Oath, compurgation, ordeal, document | Wergild/bot/wite, mutilation, execution, banishment | Ordeal disappears 1219; sanctuary 40 days [36][37][38][58] |
| Europe (early modern) | Codified (Roman law revived) | Professional courts | Document, witness, torture | Execution, mutilation, banishment, fines | Professionalization; lex mercatoria parallel [39][40][52] |
| Eurasia (Mongol) | Yassa (secret oral law) | Kurultai, appointed judges | Confession, witness | Death for theft/cattle raiding; religious freedom | Wartime decrees; no public code [56] |
| Oceania (Polynesia) | Customary, kin-based | Chiefs, elders, community | Oath, witness, ordeal (some), sorcery | Compensation, reconciliation, tapu sanctions, exile | Conflict management, not final resolution [24][25] |
| Oceania (Maori) | Tikanga (customary) | Rangatira, pukenga, hui | Oral testimony, consensus | Restoration, compensation, utu | Blended with common law post-1840 [24] |
| Oceania (Micronesia) | Customary family-based | Family elders | Consensus | Reconciliation, compensation | Elders' duty to resolve [26] |

## Numbers

### Homicide rates (estimates, contested) [32][33][34][61]

| Place/period | Rate (per 100,000/yr) | Source note |
|-------------|------------------------|-------------|
| Medieval London (14th c.) | ~20 | 13-22 cases/yr, pop ~80,000 [34] |
| Medieval York (14th c.) | ~20-30 | [32] |
| Medieval Oxford (14th c.) | ~90-110 | student population; 4-5x London [32] |
| Europe 13th-14th c. (avg) | ~32 | Eisner database; contested [33] |
| Europe 15th c. | ~41 | [33] |
| Europe 16th c. | ~19 | [33] |
| Europe 17th c. | ~11 | [33] |
| Europe 18th c. | ~3.2 | [33] |
| Rural southern Norway (14th-16th c.) | ~8-13 | [33] |
| Bergen (1562-71) | ~83 | pop 6,000; urban outlier [61] |

Caveat: these are derived from coroners' rolls with spotty survival and unreliable population estimates; the "decline of violence" thesis is contested [35].

### Compensation tariffs (selected) [44][45][46][7][9][57]

| System | Tariff | Notes |
|--------|--------|-------|
| Hammurabi (eye, equal status) | talion (eye for eye) | status-differentiated otherwise [7] |
| Hammurabi (strike causing miscarriage, awilum victim) | 10 shekels silver | 5 for commoner, 2 for slave's fetus [7][10] |
| Anglo-Saxon wergild (prince) | 1,500 shillings | peasant 40 shillings; Welsh less [45] |
| Germanic wergild (freeman) | ~200 solidi | eye = half a wergild [44][46] |
| Islamic diya | full blood money | half for certain offences; alongside qisas [9][57] |
| Inca | no money fines | "extirpation" preferred [16] |
| Aztec (medical costs for fight) | restitution of medical costs | [12] |

### Case volumes and court scale [3][4][5][30][31][39][50][51]

| System | Volume | Notes |
|--------|--------|-------|
| Ethiopia customary (all) | ~3 million disputes/year | [3] |
| Oromia customary courts | 361,685 cases in 9 months (2023-24) | 81-83% completion [3] |
| Botswana customary | ~80% criminal, ~90% civil caseload | [4] |
| South Africa traditional rulers | ~1,500 rulers | rural justice [5] |
| Malawi | 80-90% of disputes via customary courts | [2] |
| Roman provincial governor (Arsinoe) | 1,804 petitions in one day | Pliny era; upper bound [31] |
| Roman Republic trials (149-50 BCE) | 391 known trials | Alexander's tabulation [29] |
| Roman jury panel | ~50 jurors from 400+ | [27] |
| Medieval London homicides | 13-22/year (avg 16) | 14th c. coroners' rolls [34] |
| Basel banishments | recorded 1357-1473 | Leistungsbücher [39] |
| England abjurors (high MA) | ~75,000 (estimate) | records incomplete [41] |
| Early medieval political exiles (400-700 CE) | ~300 cases | source record patchy [42] |

### Literacy and judges (see `tax-and-administration.md`)[17]

| Context | Literacy | Notes |
|---------|----------|-------|
| Ancient Egypt | 1-5% (perhaps ~1%) | general population (see `tax-and-administration.md`) |
| Greco-Roman | ~10% or less | (see `tax-and-administration.md`) |
| Qing China (mid-19th c.) | men 30-45%, women 2-10%, overall ~20% | magistrates literate; 1 per county (see `tax-and-administration.md`)[17] |
| Inca | no writing; khipu + quipucamayocs | (see `tax-and-administration.md`) |
| Aztec | pictorial; trained tlacuilo scribes | (see `tax-and-administration.md`) |

A state can run a legal system with very low general literacy as long as the judging class is literate (or has a mnemonic substitute) and small (see `tax-and-administration.md`).

## What matters for a simulation

### Mechanisms worth modeling

1. **Legal order type per polity**: customary (unwritten, community-enforced) vs codified (written, state-enforced) vs mixed/legal-plural. This is a capability that emerges with state formation and writing [2][7][17].
2. **Court tiers**: household/kin -> village/elder -> local magistrate -> provincial -> royal/imperial, plus merchant and religious courts, with case flow upward. Most cases stay low; serious crime and appeals go up [1][30].
3. **Judge type**: elders/chiefs (customary), priests (religious law), lay citizens (Rome), magistrates (China), professional judges (modern), muftis, councils. Judge type determines procedure and legitimacy [21][27][17].
4. **Evidence standard**: oath/compurgation (low writing), ordeal (when proof fails), witness, document, confession, torture, benefit of clergy, sanctuary. Match to literacy and religion [36][37][38][58].
5. **Sanction type**: compensation (blood money) dominates in customary/kin-based orders; corporal/mutilation/death dominate in state orders; fines fund the state; exile is cheap and reversible; imprisonment is a modern, expensive sanction [43][44][45][51].
6. **Compensation tariffs scaled to status**: wergild-style tables where social rank sets the price of a life; this encodes inequality into law [45][7].
7. **Islamic criminal categories**: hudud (fixed, God's claim, strict evidence), qisas (retaliation or diya, victim's choice), ta'zir (discretionary) [9][57].
8. **Access and protection**: who can sue, who is protected, who is outside (slaves, foreigners, minorities, women). Law creates categories of person [7][12][21][54][59].
9. **Enforcement mode**: hue and cry/communal (small communities), night watch (towns), professional police (large cities/modern). Enforcement capacity scales with state capacity [50].
10. **Prisons as holding**: debtors and accused; punishment only from 18th c. Pre-modern states prefer fines, mutilation, exile, execution [51].
11. **Merchant law**: parallel commercial order with its own courts and judges; important where trade matters [52].
12. **Religious courts**: family, morals, clergy; legal pluralism [21][22][54][58].
13. **Family law**: marriage, divorce, dowry, inheritance; often religious/customary; where legal pluralism is most visible [54][59][60].
14. **Legal pluralism**: multiple orders in parallel; conflict rules determine which applies [2][6][53].
15. **Customary persistence**: even after state courts exist, 80-90% of disputes may go to customary systems; model as a parallel, preferred channel [1][3][4].
16. **Legitimacy feedback**: a ruler who does justice (hears petitions, rules fairly) gains cohesion; arbitrary rule erodes it [47][48]`state-formation.md`.
17. **Exile as a tool**: cheap, reversible, exports trouble; works in small communities [39][42].
18. **Fines as revenue**: turn enforcement into income; create corruption incentives (see `tax-and-administration.md`).
19. **Sanctuary/benefit of clergy**: loopholes that limit state enforcement; create tension between church and state [58].

### What to simplify

- Use **a few legal orders** (customary, codified, mixed/legal-plural) with a status-differentiated penalty table, not full legal codes.
- Model **court tiers as a small ladder** (local, regional, central) plus optional merchant and religious courts, with case flow upward by severity.
- Model **evidence** as a per-order default (oath/compurgation for customary; witness/document for codified) plus an ordeal option for low-evidence cases.
- Model **compensation** as a tariff table keyed to social rank; **corporal punishment** as a probability/severity by offence and order type.
- Model **enforcement** as a mode (communal/professional) with a capacity parameter; **prisons** as a holding cost.
- Model **customary persistence** as a share of disputes routed to customary channels, declining with state capacity but never to zero.
- Model **legal pluralism** as 2-3 parallel orders with jurisdiction tags and a conflict rule.
- Model **legitimacy** as a modifier on cohesion, raised by visible justice and lowered by arbitrary rule.

### What to ignore

- Exact procedural rules (formulae, essoins, adjournments) and legal Latin.
- Full codification debates and schools of jurisprudence.
- Individual lawyer careers and bar associations.
- Precise tariff schedules by injury (use era-level wergild-style tables).
- Modern human-rights law and constitutional review (unless the simulation reaches that era).
- The full theology of religious law (model as an order with its own courts and rules).

### Concrete numbers or priors

| Parameter | Value | Source |
|-----------|-------|--------|
| Hammurabi laws | 282 | [7][8] |
| Hammurabi death-penalty offences | ~30 | [10] |
| Anglo-Saxon wergild (prince/peasant) | 1,500 / 40 shillings | [45] |
| Germanic wergild (freeman) | ~200 solidi | [44][46] |
| Medieval London homicide rate | ~20 per 100,000 | [34] |
| Medieval Oxford homicide rate | ~90-110 per 100,000 | [32] |
| Europe 13th-14th c. homicide (avg) | ~32 per 100,000 | [33] |
| Bergen (1562-71) homicide rate | ~83 per 100,000 | [61] |
| Ethiopia customary disputes | ~3 million/year; 43% of disputes | [3] |
| Oromia customary cases | 361,685 in 9 months | [3] |
| Botswana customary caseload | ~80% criminal, ~90% civil | [4] |
| Low-income states customary share | 80-90% of disputes | [1][4] |
| Sub-Saharan Africa preference | 53% customary, 38% government courts | [6] |
| South Africa traditional rulers | ~1,500 | [5] |
| Roman provincial governor petitions (Arsinoe) | 1,804 in one day | [31] |
| Roman Republic trials (149-50 BCE) | 391 known | [29] |
| Roman jury panel | ~50 jurors from 400+ | [27] |
| Qing magistrate coverage | ~214,710 people | (see `tax-and-administration.md`) |
| Ming punishments | 5 degrees + slicing | [18] |
| Chinese exile distances | 2,000-3,000 li | [18] |
| Basel banishment (most common) | 1 year, 5 miles | [39] |
| England abjurors (high MA) | ~75,000 (estimate) | [41] |
| Ordeal in English law | mandatory 1166; gone by 1219 | [36][37] |
| Aztec death-penalty offences | long list (homicide, rape, treason, etc.) | [12] |
| Inca case resolution | within 5 days; no appeals | [15][16] |
| Navajo peacemaking (revived) | 1982 | [53] |
| Church sanctuary (England) | 40 days, then abjuration | [58] |
| Mongol Yassa | secret oral law; death for theft | [56] |

## Suggested finer sub-categories

This note spans prehistory to the modern era and several distinct mechanisms. If it is
split, the natural seams are:

- **customary-law** (unwritten rules, elders, compensation, reconciliation, persistence, peacemaking).
- **written-codes** (Hammurabi, Twelve Tables, Qin laws, dharmashastra, Islamic fiqh, Byzantine Ecloga, Yassa, codification).
- **courts-and-judges** (tiers, royal vs local, merchant and religious courts, professionalization, juries, lawyers).
- **evidence-and-proof** (oaths, compurgation, ordeals, documents, torture, benefit of clergy, sanctuary).
- **sanctions** (wergild/blood money, corporal, mutilation, exile, fines, imprisonment, death, hudud).
- **enforcement-and-prisons** (hue and cry, watch and ward, police, detention, houses of correction).
- **merchant-and-religious-law** (lex mercatoria, piepowder courts, canon, rabbinic, Sharia, dharmashastra).
- **family-law-and-pluralism** (marriage, divorce, dowry, inheritance, women's status, legal pluralism).
- **legal-legitimation** (law as source of authority, Weber, divine kingship).
- **regional-legal-systems** (Africa, Americas, Asia, Europe, Oceania case studies).
- **crime-and-punishment-frequency** (homicide rates, case volumes, tariffs).

Each could carry its own source list and numbers.

## Sources

See `law-and-justice-sources.md` for the numbered, annotated list of every source
cited above.