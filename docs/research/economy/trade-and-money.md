# Trade and money

> Research note, not a specification. How exchange, merchants, money, credit, and
> markets worked across cultures and eras, with numbers and sources, so a world
> simulation can pick mechanisms that give believable trade, prices, and wealth.
> Figures tagged `(estimate)` or `(contested)` are not direct measurements;
> conversions are the author's arithmetic. Sources are keyed `[1]`-`[52]` and
> collected in [`trade-and-money-sources.md`](trade-and-money-sources.md).
>
> Related notes in this category: [`agriculture.md`](agriculture.md) (production,
> yields), [`pastoralism-and-wild-food.md`](pastoralism-and-wild-food.md) (herder-farmer
> trade), [`surplus-and-storage.md`](surplus-and-storage.md) (storage, extraction,
> redistribution).

Units: prices in the source's currency and year; distances in km; transport cost
in the source's currency per ton-km (or per load); interest rates per annum
unless stated. One mm/y = 1 km/My is not relevant here; money is local and
historical.

## 0. Summary

1. **Exchange is a spectrum, not a ladder.** Gift/reciprocity, barter, commodity
   money, coin, and credit coexist in the same society and often in the same
   transaction. Most pre-modern "trade" was credit and trust, not spot barter.
2. **Money is a social technology, not a thing.** It needs a unit of account,
   a medium of exchange, and a store of value; these three roles are often split
   across different objects (cattle, cowries, cloth, grain, metal, paper).
3. **Coinage is late and regional.** It appears c. 630-600 BCE in Lydia and
   independently in China within the same century; most of the world used
   commodity money or credit for millennia after. Coinage did not create trade;
   it cheapened small transactions.
4. **Credit is older than coin.** Interest-bearing loans appear in Mesopotamia
   by c. 3000 BCE at 20%/yr; Greece 10%, Rome 8.33%, fixed by the smallest
   fractional unit of each system. Bills of exchange, hawala-style trust networks,
   and marine insurance (Genoa, 1347) made long-distance trade possible.
5. **Transport cost sets what can be traded.** Land caravans move high-value,
   low-bulk goods; ships move bulk. A camel carries ~160 kg routinely, ~450 kg
   maximum; a trans-Saharan caravan might be 1,000-5,000 camels, a third of
   them carrying food and water for the rest.
6. **Trade routes form at choke points and safe corridors**, not shortest paths.
   They need water, fodder, safety, and a market at each end; states tax them.
7. **Markets clear by information and trust**, not just price. Fairs (Champagne,
   Tlatelolco) concentrated buyers, sellers, and a court in one place and time
   so debts could be netted and disputes judged.
8. **Guilds were cartels with quality control**: they fixed prices and wages,
   limited entry, and standardized goods, trading efficiency for predictability.
9. **Prices are local and seasonal.** Medieval English wheat prices could spike
   3-4x in a bad year; real wages rose after the Black Death. "Just price"
   (Aquinas) meant a price both parties accepted without duress, not a fixed
   number.
10. **Interest rates track legal/religious constraints and risk**, not just
    productivity: 20% (Mesopotamia), 10% (Greece), 8.33% (Rome), 6-20%
    (medieval cities), falling to 4-6% where states enforced low rates.
11. **Money supply and velocity drive inflation.** Debasement, over-issue of
    paper money, and influxes of bullion raise nominal prices; Gresham's law
    makes bad money drive out good where exchange rates are fixed by law.
12. **Information is trade infrastructure.** Prices converge where merchants carry
    news; fairs, newsletters, money-changers, and diaspora networks are the
    mechanisms by which distant markets become one market.

## 1. The problem

Trade is the movement of goods, services, and claims between people who do not
share a household. It requires:

- **A difference in endowments or skills** worth bridging.
- **A transport technology** that makes bridging cheaper than the gain.
- **A way to agree on value** (barter ratio, price, or customary rate).
- **A way to settle** (immediate exchange, credit, or a token).
- **Trust or enforcement** that the other side will deliver.
- **Information** about prices, routes, and counterparties.

Each of these can fail independently, and historically most "markets" were
thin, intermittent, and personal. A simulation that makes every village a
perfect market is wrong; one that makes trade impossible is also wrong. The
useful model is: trade happens where gains exceed costs, information exists,
and trust or enforcement is sufficient, with friction that varies by culture,
era, and route.

## 2. Exchange before markets: gift, reciprocity, redistribution

### 2.1 Gift exchange (Mauss)

Marcel Mauss, *The Gift* (1925) [1], argued that in many societies the "gift"
is not free: it carries an obligation to return, and the returned gift must
exceed the original. The gift is a "total social fact" binding economic,
legal, moral, religious, and political life. Mauss drew on Malinowski's
Trobriand kula, Boas's Kwakiutl potlatch, and Polynesian *hau* (the spirit of
the gift that compels return).

**Kula ring** [2][3]: 18 island communities in the Massim archipelago off
Papua New Guinea; thousands of participants. Red shell necklaces (*soulava*)
circulate clockwise, white shell armbands (*mwali*) counterclockwise, between
lifelong partners. Kula valuables are never consumed or permanently owned;
prestige comes from holding and passing on famous ornaments. *Gimwali* (barter)
was carefully distinguished from kula and used for actual goods (food, canoes,
pots). The kula was ceremonial and political; gimwali was economic.

**Potlatch** (Northwest Coast, e.g. Kwakiutl, Haida, Tlingit): a feast in
which a chief gave away or destroyed wealth to assert rank; rivals had to
match or exceed the gift. It redistributed surplus and established hierarchy.

**Redistribution**: In chiefdoms (Hawai'i, Māori, Inca, Mexica), surplus
flowed to a centre and was redistributed as feasts, military support, or
tribute goods. This is not "market" exchange but it moves goods over distance
and creates obligation. For the storage side of redistribution (granaries,
reserves, feasts) see [`surplus-and-storage.md`](surplus-and-storage.md).

Simulation relevance: gift/reciprocity creates **obligation networks** that
function as credit and as political glue. A chief who feeds his people in a
bad year buys loyalty; a merchant who gives a gift at a fair opens a credit
relationship.

### 2.2 Barter and its limits

Barter is direct exchange of goods for goods. It requires a **double
coincidence of wants**: each party must have what the other wants. It also
requires agreement on a ratio. Barter works within communities where people
know each other's needs; it fails across distance and between strangers.

Most "barter" in the ethnographic record is actually **delayed reciprocity**
or **credit**, not spot exchange. Even where barter occurs, it is often
accompanied by haggling, measurement, and a unit of account (e.g. "so many
cacao beans' worth"). The idea that societies moved from barter to money is a
theoretical construct (Aristotle, Adam Smith); the historical sequence is
more like: credit/obligation -> commodity money -> coin -> bank money.

## 3. Money

### 3.1 Functions

Money does three jobs, often split across objects:

| Function | Meaning | Example split |
|---|---|---|
| Unit of account | A common measure of value | Medieval "pound" as accounting unit even when no pound coin circulated |
| Medium of exchange | What you hand over | Cowries, cacao beans, coins |
| Store of value | What you hold for later | Gold, land, grain, cattle |

### 3.2 Commodity money across cultures

| Region / culture | Money object | Notes |
|---|---|---|
| West Africa (Mali, Ghana, Yoruba, etc.) | Cowrie shells (*Cypraea moneta*), gold dust, salt blocks, copper/iron bars, cloth | Cowries imported from the Maldives/Indian Ocean; 10+ billion estimated imported to West Africa 14th-19th c. [4][5]; gold mithqal ~4.25 g [5] |
| Mesoamerica (Aztec) | Cacao beans, cotton mantles (*quachtli*), copper axe-blades (*tajaderos*), gold dust in quills | 100 cacao beans = 1 turkey; 1 bean = 1 tomato; 1 copper axe = 8,000 beans [6][7][8]; cacao spoils in ~1 year, forcing circulation [7] |
| Andes (Inca) | No coined money; redistribution + *quipu* accounting; cloth, coca, maize as tribute units | State-managed; private trade limited; labour (*mita*) as value |
| Oceania (Trobriands, Fiji, etc.) | Shell valuables (kula), pigs, mats, whale teeth (Fiji *tabua*) | Gift/reciprocity dominates; markets marginal |
| North America (various) | Wampum (shell beads), copper, furs, maize | Wampum used as money in colonial-era Northeast; beads standardized by length and colour [45] |
| Europe (medieval) | Silver pennies, then gold florins/ducats; also cattle, grain, cloth as value stores | Coinage intermittent; "imaginary money" (pounds, shillings) for accounting |
| China | Cowries (early), bronze spade/knife coins, then round cash with square hole; paper money (Song, 11th c.) | Ban Liang (Han) lasted ~2,000 years in variants; paper money first |
| India | Silver punch-marked coins, then gold (Gupta), then copper; cowries in Bengal | Interest cap 24% under Laws of Manu |
| Mesopotamia | Silver shekels, barley | 1 shekel = ~8.3 g silver or ~180 L barley (varies; estimate) |
| Japan (Tokugawa) | Rice (*koku*) as tax and accounting unit; silver, gold, copper coins | Rice measured in *koku* (~180 L); tax in rice; monetisation grows in cities [47] |
| Aboriginal Australia | Ochre, stone tools, pearl shell, songs; no coined money | Trade along "songlines"; goods and ritual knowledge moved across the continent [46] |

### 3.3 Coinage: when and why

Coinage appears **c. 630-600 BCE in Lydia** (western Anatolia): small electrum (natural gold-silver alloy) lumps stamped with a lion's head, standardized in weight [9][10][11]. Herodotus called the Lydians the first to coin gold and silver. The dating is contested (c. 630 vs 575-550 BCE is debated) [10]. China independently developed bronze spade/knife coins in the same century (Guanzhuang moulds, Henan) [10]. The two traditions are separate: precious metal in Anatolia, shrunken bronze tools in China.

**Spread**: Ionian Greek cities by ~600 BCE; Persia (daric, ~520 BCE, ~8.5 g gold) [9]; Athens' owl tetradrachm from 515 BCE became the ancient world's international currency; Rome's denarius from 211 BCE [9][11]. Rome did not issue stable silver coinage until the late 3rd c. BCE despite centuries of trade.

**Why coinage emerged**: to solve the cost of weighing and assaying metal in every transaction, and to let states pay soldiers and collect taxes in a portable, verifiable form. Coinage did not create trade routes; it made existing commerce cheaper at the small-transaction end. Many societies (Inca, much of Africa, pre-contact Americas) ran large economies without coins.

**Bullion vs coin**: Bullion (unstamped metal) must be weighed and tested each time; coin carries a state's guarantee of weight and fineness. Debasement (reducing metal content while keeping face value) is the state's temptation; it is inflation. The Roman denarius fell from ~4.5 g silver at 95-98% purity (211 BCE) to under 60% by 200 CE and ~5% by 300 CE; the antoninianus, its successor, fell to ~2% [11].

### 3.4 Money supply, velocity, and inflation

Money's purchasing power depends on how much of it circulates relative to goods. Three mechanisms:

- **Debasement**: the state reduces metal content or raises face value; nominal prices rise. Roman debasement (above) and Song paper money (below) are cases.
- **Bullion influx**: new metal (American silver 1500-1650) raises the money supply and prices ("price revolution").
- **Over-issue of paper/credit money**: Song China's *jiaozi* (11th c.) was over-issued by the 13th c. and inflated; European banknotes (Bank of England, 1694) required credible redemption.

**Velocity of money** [52]: how often a unit of money changes hands. In a thin economy with little trade, velocity is low and money is scarce; in a monetised market economy, velocity rises. A simulation can approximate price level as (money supply × velocity) / goods supply. Keep it coarse: track money supply by type and a velocity prior per era.

**Gresham's law** [44]: "bad money drives out good" where two monies circulate at a fixed exchange rate set by law. If a debased coin trades at par with a full-weight one, the full-weight coin is hoarded or exported and only the bad coin circulates. Applies to bimetallic systems (gold/silver) and to paper vs metal. Implication: a state that fixes an exchange rate between two monies must expect the better one to disappear from circulation.

**Bimetallism**: systems with two metals (gold and silver) at a fixed ratio. The ratio rarely matched market prices, so one metal was always over- or under-valued; Gresham's law then operated. Most pre-modern states were effectively on one metal at a time (silver in Rome/China, gold in West Africa) with the other as bullion.

### 3.5 Paper and credit money

Song China issued the first paper money (11th c., *jiaozi*); by the 13th c. it was over-issued and inflated. Europe's first banknotes came much later (Bank of England 1694). Paper money requires trust in the issuer and a credible redemption promise. It is not "invented" once; it recurs wherever state capacity and trust allow, and collapses where they do not.

### 3.6 Money emergence is not universal

A society can be highly commercial without coinage (Inca, much of West Africa before cowries, Mesoamerica with cacao). Conversely, coinage can exist with little commerce (some temple economies). The simulation should not equate "has coins" with "has markets".

## 4. Credit and debt

### 4.1 Interest rates through history

Michael Hudson [12] notes that the earliest rates were set by mathematical simplicity, not by productivity: the smallest fractional unit of each system.

| Society | Period | Normal rate | Basis |
|---|---|---|---|
| Mesopotamia (Sumer/Babylon) | c. 3000-1750 BCE | 20%/yr (1 shekel/month per mina) | 1/60th unit; Hammurabi's code (c. 1750 BCE) codified it; silver loans max 20%, grain loans 33% [12][13] |
| Persia (post-conquest) | 539 BCE | 40%+ | [13] |
| Greece | c. 500 BCE | 10%/yr (*dekate*) | 1/10th unit [12][13] |
| Rome (Twelve Tables) | 443 BCE | 8.33%/yr (*uncia*) | 1/12th unit; later fell to ~4% under Augustus [12][13] |
| Egypt | Pharaonic | 75-100%/yr (documented cases) | [13] |
| India (Laws of Manu) | c. 2nd c. BCE-CE | 24% cap | [13] |
| Byzantine Empire | 325-528 CE | 12.5% -> 8% (Justinian) | [13] |
| Medieval Italian cities | c. 1150-1500 | 20% (14th c. Venice), falling to 6.25% (1490s Venice) | [13] |
| Medieval England | 12th-14th c. | up to 43% (Jewish lenders, legally capped lower) | [13] |
| England (post-1545) | 16th c. onward | 10% statutory max (later 6%, 5%) | [13] |
| Islamic world | 7th c. onward | Formally prohibited (riba); structured as profit-sharing or fees | [16][42] |
| China (Qing) | 17th-19th c. | informal rates high and variable; pawnshop rates lower (estimate; no source keyed) | — |
| Japan (Tokugawa) | 17th-19th c. | 12-18%/yr urban; rice-loan rates lower | [47] |

Rates were often capped by law or religion; actual rates varied with risk, borrower, and enforcement. The pattern: rates fall as states gain enforcement capacity and as credit markets deepen.

### 4.2 Credit instruments

- **Mesopotamian loans**: silver or barley, documented on clay tablets; interest in kind; debt slavery and debt bondage were common outcomes; periodic debt cancellations (*andurarum*, "clean slate") were issued by rulers to reset the system [12].
- **Bottomry and respondentia** (Mediterranean, from antiquity): a loan secured by a ship (bottomry) or cargo (respondentia), repayable only if the vessel arrived safely. Structurally, the borrower paid a high rate that embedded a risk premium; the lender absorbed total loss if the ship sank. This is insurance disguised as interest [14].
- **Bills of exchange** (medieval Italy, 12th-13th c.): a merchant in one city could pay a correspondent in another by drawing a bill; the exchange rate between currencies embedded interest, evading usury laws. The Medici used this plus "dry exchange" (no real currency movement) to lend at interest [15][16].
- **Marine insurance** (Genoa, first recorded contract 1347; Venice premiums from 1255) [14][17]: a premium paid for indemnity against loss of ship/cargo. By the 14th c. Genoa had dedicated brokers. Barcelona's statutes of 1484 codified marine insurance law [14].
- **Banking**: The Medici bank (15th c.) is credited with the letter of credit and the holding company [15]; fractional reserve banking (lending more than held) emerged in Italian city-states [19]. Public debt (*prestiti*) in Venice funded wars and ports, repaid via taxes [17].
- **Hawala / hundi** [42]: an informal value-transfer network of brokers (*hawaladars*) that moves money without moving cash, on honour and trust, with settlement later in goods, services, or labour. Originating in India; documented by 1327. Essential where banking is absent or untrusted (Horn of Africa, South Asia, West Asia). A simulation should treat this as a credit/trust network, not as a bank.
- **Clearing and netting**: Champagne fairs settled debts at the end of each fair by netting obligations across merchants, so only balances moved [22][27]. This is the same principle as modern clearing houses and is how thin-money economies scale.

### 4.3 Usury and its evasions

Christian doctrine (Aristotle's "money is sterile") prohibited charging interest on loans; Islam prohibited *riba* (increase). Evasions: profit-sharing partnerships (*commenda*, *mudaraba*), disguised interest in exchange rates (bills of exchange), below-market prices in exchange for loans, and fees for "risk" or "labour". Jewish lenders in Christian Europe charged rates that reflected their legal vulnerability and the risk of expulsion. The prohibition weakened in the 15th-16th c. as commerce grew [15][16][18][19].

Simulation relevance: credit exists wherever trust or enforcement exists; the legal/religious regime determines its form, not its presence. A world with a strong usury prohibition still has credit, just structured as partnership or exchange-rate tricks.

### 4.4 Accounting and record-keeping

Credit at scale requires records. Mechanisms:

- **Clay tablets / ledgers**: Mesopotamian and Egyptian temple and palace accounts tracked debts, rations, and taxes.
- **Double-entry bookkeeping** [43]: emerged in Italian city-states (14th c., codified by Pacioli 1494); every transaction recorded as debit and credit, so accounts balance. This is what made large merchant houses auditable and is a prerequisite for banking and public debt. A simulation can model "accounting capacity" as a technology that unlocks credit at scale.
- **Quipu** (Inca): knotted strings recording tribute and stores; not a writing system but an accounting one.
- **Chinese paper records** and Japanese *choai* (merchant ledgers).

## 5. Merchants, capital, and risk

### 5.1 Merchant classes across cultures

| Society | Merchant class | Notes |
|---|---|---|
| Mesopotamia | *tamkarum* (merchant/trader), often palace or temple agents | Long-distance trade in tin, copper, textiles |
| Mexica (Aztec) | *Pochteca* | Professional long-distance merchants; carried luxury goods on their backs; also spies for the state; formed guilds with their own patron deity and courts; ranked from minor sellers to super-wealthy employers of dozens of porters [20][21] |
| Inca | State-managed; *mindalae* (traders) in Ecuador; no private long-distance merchant class comparable | Redistribution; *mita* labour |
| West Africa | Dyula/Juula (Mande) merchants; Hausa traders; Wangara (gold traders) | Diasporic merchant communities along routes; credit and partnership |
| Swahili coast | Merchant families in city-states (Kilwa, Mombasa, Zanzibar) | Indian Ocean trade; diasporic Arab, Indian, Persian merchants |
| India | *Vanik* communities; Jain and Gujarati merchants; Chettiar bankers | Credit and banking; *hundi* bills of exchange |
| China | Merchant guilds (*hang*); Shanxi and Huizhou merchant diasporas | State-licensed; tributary trade; later private maritime trade |
| Japan (Tokugawa) | *Shonin* (merchants); Osaka rice brokers; *tonya* wholesalers | Rice brokers ran the futures market; merchants gained wealth but low status [47] |
| Europe | Italian city-state merchants; Hanseatic League (13th c., *Kontore* in London, Bruges, Bergen, Novgorod); Fugger (Augsburg) | Merchant houses with agents and newsletters |
| Polynesia | Chiefs and specialized traders; kula partners | Gift/reciprocity; limited market exchange |
| Aboriginal Australia | Specialized traders and ritual partners | Ochre, stone, shell moved along routes; no private merchant class [46] |

### 5.2 Risk and how it was handled

- **Diversification**: a merchant house spread voyages across ships and seasons.
- **Partnership**: *commenda* (Mediterranean) and *mudaraba* (Islamic) split capital and labour; profits shared by agreement.
- **Insurance**: marine insurance (above).
- **Escorted caravans**: mutual protection; a caravan of 1,000-5,000 camels with guards.
- **Hostage/credit**: a merchant left a hostage or a deposit; reputation was collateral.
- **State protection**: safe conducts (Champagne fairs, from 1209 [22]); toll exemptions for citizens; diplomatic passports.
- **Information**: courier services (Champagne fairs: Lagny to Florence in 20 days by 1290 [22]) let merchants react to price changes.

### 5.3 Caravan logistics

- **Camel**: carries ~160 kg routinely, up to ~450 kg on short/cool trips; survives several days without water; speed ~2-3 mph (3-5 km/h) walking; a day's march ~20-30 km [23][24].
- **Caravan size**: 1,000-5,000 camels; often a third of the camels carried food and water for the whole caravan [25].
- **Timing**: trans-Saharan caravans ran October-March to avoid summer heat; daily travel at coolest hours [26][25].
- **Rental**: merchants often rented camels from pastoralists (Bedouin, Tuareg) and hired a caravan leader (often a desert nomad) paid in cash or profit share [25].
- **Water**: the binding constraint; routes followed wells and oases; failure to reach an oasis could destroy the caravan [25].
- **Raids**: the other binding constraint; armed escort and tribute to nomads.
- **Human porters (Mesoamerica)**: no pack animals; *pochteca* carried goods on their backs; a porter's load ~20-25 kg; long-distance trade was luxury goods only [21].

### 5.4 Shipping logistics

- **Ship capacity**: far larger than caravans; Indian Ocean ships carried bulk goods (rice, timber, cotton) as well as luxuries; dhows, junks with watertight compartments and stern rudders [51].
- **Speed**: sailing ships 100-250 km/day; monsoon winds made routes seasonal and predictable; a round trip India-Africa could take a year.
- **Cost**: maritime transport was dramatically cheaper per ton-km than overland; hence the Indian Ocean network moved bulk goods while Silk Road and trans-Saharan moved luxuries.
- **Ports**: required harbours, warehouses, customs, and a merchant community; Swahili city-states (Kilwa, etc.), Southeast Asian entrepôts (Malacca, Srivijaya), and later Singapore grew at choke points.

### 5.5 Merchant capital and information

- **Capital size**: a Fugger or Medici house operated on tens of thousands of florins/ducats; a typical medieval merchant on hundreds. Exact figures are sparse; treat as (estimate).
- **Information**: merchant houses ran newsletters, price lists, and agent networks; the Champagne fairs' courier service (above) is an early example. Prices converge where information flows.
- **Diaspora networks**: Juula, Hausa, Wangara, Swahili, Armenian, Jewish, and Chinese merchant diasporas provided trust and credit across political boundaries. A merchant's reach is set by his trust network, not just his capital.
- **Profit margins**: luxury goods (spices, silk) could yield 100-300% on a successful voyage; bulk goods (grain, timber) yielded 5-20% (estimates). Margins compensated for risk and transport.

## 6. Markets, fairs, ports

### 6.1 Why concentrate trade in time and place

A fair or market solves the information and trust problems by putting buyers and sellers together, with a court to enforce contracts and a standard weights-and-measures regime. The Champagne fairs (late 12th-14th c., six fairs a year in four towns) became a clearing house for debts between Flanders and Italy: debts fell due at the end of each fair, netted against each other, and the count's wardens could pressure a whole town's merchants if a debtor defaulted [22][27].

### 6.2 Notable markets

| Market | Place / era | Scale / notes |
|---|---|---|
| Tlatelolco (Tenochtitlan) | Mexica, 15th-16th c. | ~60,000 traders daily (estimate, from Spanish accounts) [21]; dedicated merchant court with judges (*pochteca* elders) [21]; goods from across Mesoamerica |
| Timbuktu / Gao / Sijilmasa | West Africa / trans-Saharan, 11th-16th c. | Gold, salt, slaves, manuscripts; cowries as currency; scholarly centre |
| Swahili ports (Kilwa, etc.) | East Africa, 10th-15th c. | Gold, ivory, slaves; Indian Ocean trade |
| Champagne fairs | France, 12th-14th c. | Six fairs/year; debt clearing; safe conducts from 1209 |
| Bruges / Antwerp | Low Countries, 14th-16th c. | Year-round commerce; bourse; bills of exchange |
| Market towns (China) | Song onward | Weekly markets; market towns (*zhen*) every ~10-20 km in dense regions |
| Indian Ocean ports (Calicut, Malacca, etc.) | 12th-15th c. | Diasporic merchant communities; entrepôt trade |
| Edo / Osaka (Japan) | Tokugawa, 17th-19th c. | Rice exchanges; futures market in Osaka [47] |

### 6.3 Ports and entrepôts

An entrepôt is a port where goods are transshipped rather than consumed. Its value is location (strait, river mouth, monsoon turning point) and legal regime (low duties, safe harbour, merchant law). Malacca, Venice, and later Singapore grew this way. The simulation should treat port value as a function of geography plus institutional regime, not just "has a harbour".

### 6.4 Market integration and price convergence

Markets become "one market" when arbitrage is possible: a price gap larger than transport + tolls + risk + merchant margin moves goods until the gap closes. Integration is therefore a function of transport cost, information speed, and enforcement. Pre-modern integration was partial: Champagne fairs linked Flanders and Italy; the Indian Ocean network linked East Africa, Arabia, India, and Southeast Asia; the Silk Road linked China to the Mediterranean [50][51]. Integration raises prices in source regions and lowers them in consuming regions, and transmits shocks (a bad harvest in one region raises prices in connected regions).

## 7. Guilds and market regulation

### 7.1 Structure and functions

Guilds (merchant and craft) were legally recognized associations with monopoly rights over a trade within a city [28][29][30]. Functions:

- **Quality control**: standards, inspection, hallmarking (Goldsmiths' Company, London, from 1300) [29].
- **Price fixing**: posted price lists; undercutting illegal; fines or expulsion [28][29].
- **Wage fixing**: set wages for apprentices and journeymen; limited masters' numbers to prevent oversupply [28][29].
- **Training**: apprenticeship (typically 7 years); journeyman stage; master's piece.
- **Entry control**: fees, citizenship, social connections; limited apprentices per master.
- **Collective bargaining with city**: guilds traded monopoly for tax privileges and political representation [30].
- **Mutual aid**: funerals, sickness, widows; early insurance.
- **Information**: merchant guilds ran newsletters and agent networks; Hanseatic *Kontore* coordinated policy [31].

### 7.2 Effects

- **Stability and trust**: guild-marked goods met consistent standards, lowering inspection costs and enabling long-distance trade [29].
- **Cartelization**: restricted output, raised consumer prices, slowed innovation [28][29][32].
- **Political power**: guilds sat on city councils; in Florence, Paris, London they shaped regulation [30].
- **Eventual decline**: guilds eroded under absolutist states, free-trade ideology, and industrialization (18th-19th c.).

Simulation relevance: guilds are a **regulatory technology** that trades efficiency for predictability and trust. A city with strong guilds has stable quality and prices but resists new entrants and new methods; a city without them has volatile prices and faster innovation.

## 8. Prices, wages, and price formation

### 8.1 How prices form

- **Local supply and demand**: harvest size, season, distance from source. Medieval grain prices could double or triple in a bad year.
- **Transport cost**: the price at a market = source price + transport + tolls + risk premium + merchant margin. Goods whose value-to-weight ratio is too low never travel.
- **Information**: prices converge where merchants carry news; Champagne fairs existed partly to make prices legible [27].
- **Institutional constraints**: guild price lists, "just price" doctrine, state price controls (bread, grain, salt) during shortages.
- **Currency**: debasement raises nominal prices; exchange rates between currencies embed interest.

### 8.2 "Just price" (Aquinas)

Thomas Aquinas (1225-1274) [33][34][35]: a price is just if both parties agree without duress and it reflects the good's value honestly, giving the seller a modest (not extravagant) profit. Aquinas accepted that prices vary with need (*indigentia*) and scarcity, anticipating elasticity of demand. The doctrine was used to justify guild price lists and to condemn hoarding and gouging, but also to legitimize market-determined prices in competitive markets. The School of Salamanca (16th c.) moved toward subjective valuation and free competition [33].

### 8.3 Numbers: medieval England

From Phelps-Brown/Hopkins and Allen (cited in [36][37][38]):

- **Daily wage, skilled craftsman**: ~2-4 pence/day in the 13th-14th c.; master carpenter 3-4d/day (1351) [36].
- **Agricultural labourer**: ~1-2d/day cash plus in-kind (grain, meals); a carter in 1296 earned 4.31 quarters of maslin + 3 shillings for a year [37]. (The source prints "4.31 quarters (~280 litres)"; 1 imperial quarter ≈ 291 L, so 4.31 quarters is ~1,250 L — likely a typo in the source, not in the note.)
- **In-kind share**: in-kind could be 50-90% of total compensation; cash-only wage series understate medieval wages [37].
- **Real wages**: rose sharply after the Black Death (1348-49) due to labour scarcity; 15th c. real wages were among the highest in English history until the 18th c. [37][38]. (Magnitude (estimate/contested): roughly 2x, estimates vary.)
- **Grain prices**: wheat ~5-6d/bushel in good years, 10-20d+ in bad years; could spike 3-4x.
- **Interest**: 10% statutory max in England from 1545; actual rates for good borrowers were below the cap, higher for risky borrowers or where the cap was evaded (estimate).

### 8.4 Numbers: other regions

- **Aztec market**: 100 cacao beans = 1 turkey; 1 bean = 1 tomato; 1 copper axe = 8,000 beans; a porter's load (carga) = 24,000 beans [6][8].
- **West Africa**: gold mithqal ~4.25 g; cowries as small change; salt blocks as currency in the Sahel [5][39].
- **Rome**: denarius ~4.5 g silver (211 BCE); a legionary earned 112.5 denarii/yr in the Republic, 225 under Caesar (doubled), 300 under Domitian; bread ~2 asses (a fraction of a denarius).
- **China**: a Song-dynasty official's salary might be 100-300 strings of cash; a labourer earned ~1-2 strings/month; rice ~1-2 strings per 100 kg in good years (varies by region; estimates, no source keyed).
- **Japan (Tokugawa)**: rice measured in *koku* (~180 L); a peasant's tax was often 40-50% of the harvest in rice (estimate; [47] covers the *koku* tax system generally); urban labourers earned in copper cash [47].
- **India**: a Chettiar banker's loan book could run to thousands of rupees; *hundi* commissions ~0.5-2% (estimate; [42] covers hundi generally).

These are order-of-magnitude anchors; exact figures are contested and region-specific.

### 8.5 Standardization of weights and measures

Trade requires agreed units. Mechanisms:

- **State standards**: Roman weights and measures (libra, modius, amphora) were legally defined and enforced by aediles; medieval kings issued standard bushels and ells.
- **Guild hallmarking**: a guild's stamp guaranteed weight and fineness (Goldsmiths' Company, 1300) [29].
- **Market inspectors**: Islamic *muhtasib* (hisba), Chinese market officials, and medieval town wardens checked scales and punished fraud.
- **Convergence**: where trade was dense, units converged (the "money of account" pound was standardised across regions even where coinage differed). Where trade was thin, every town had its own measure, raising transaction costs [48].

Simulation relevance: standardization is a state/guild capability that lowers trade friction; its absence makes every transaction require negotiation and measurement.

## 9. Transport cost and trade route formation

### 9.1 Transport cost per ton-km (estimates)

| Mode | Era | Cost (relative) | Notes |
|---|---|---|---|
| Human porter | All | Highest per ton-km | ~20-25 kg load; ~20-30 km/day; used where no animals (Mesoamerica) |
| Pack animal (donkey, mule, horse) | All | High | ~100-150 kg load; ~20-30 km/day; needs fodder |
| Camel (desert) | Ancient-modern | High but water-efficient | ~160 kg routine, ~450 kg max; ~20-30 km/day; no water for days |
| Ox cart | Ancient-medieval | Medium | ~25 Roman miles/day (~37 km); heavy but slow |
| River boat | All | Low | Cheap per ton; seasonal; needs navigable river |
| Sailing ship (coastal/ocean) | Ancient-modern | Lowest per ton-km | Huge capacity; seasonal winds; months across oceans |
| Rail | 19th c. | Very low | Fogel's social-savings debate; transformed inland freight |

Rule of thumb: **sea transport is 10-100x cheaper per ton-km than overland** (estimate; no single source keyed); river is intermediate; pack animals are the expensive default. This is why the Indian Ocean network moved bulk goods and the Silk Road moved luxuries.

### 9.2 How routes form

A trade route is not a shortest path; it is a chain of **safe, watered, provisioned stops** between two markets. Requirements:

- **Water and fodder** at intervals matching the transport animal (camels: 3-10 days; horses: daily; oxen: daily).
- **Safety**: escorts, tribute to nomads, or state patrols; raids can close a route.
- **Markets at both ends** with complementary goods.
- **Political permission**: tolls, passports, safe conducts.
- **Information**: merchants must know the route, prices, and dangers.

Routes concentrate at **choke points**: straits (Malacca, Hormuz), mountain passes (Brenner, Khyber), river crossings, oases (Sijilmasa, Taghaza), and ports. States tax these and provide (or fail to provide) security.

### 9.3 Tolls and tariffs

- **Roman *portoria***: 2-5% customs duty on goods; exemptions signalled diplomatic favour [31][40].
- **Medieval Europe**: tolls at bridges, river crossings, town gates; wine tolls in France often 1/12 of cargo value; overlapping tolls in the Holy Roman Empire (Rhine, Alpine passes) could make trade uneconomic [31][40].
- **Mesopotamia**: duties on caravan trade from c. 3000 BCE [31].
- **Dahomey (17th c.)**: toll booths on state roads, taxing by goods and occupation [40].
- **Silk Road states**: transit taxes, tariffs on imports/exports, market sales taxes, state monopolies on silk, salt, iron [31].
- **Atlantic chartered companies** (17th-18th c.): monopoly trading rights (Dutch VOC 1602, English EIC 1600) with their own tariffs and armies [49].

Tolls fund infrastructure and state revenue but can choke trade if excessive; "robber barons" (Raubritter) on the Rhine (800-1800) imposed unauthorized tolls [40]. Simulation: tolls as a cost per transit that states set; too high and trade reroutes or stops.

## 10. Slice through the ages

### Prehistory (before writing, c. 100,000-4000 BCE)
- **Obsidian exchange**: volcanic glass moved hundreds of km from source to settlement (Anatolia, Mesoamerica, Melanesia via Lapita) from the Upper Palaeolithic; among the oldest documented long-distance exchange [41]. Whether this was "trade" (directed, repeated) or gift/chain-of-handoffs is debated [41].
- **Shells, flint, pigments, amber, lapis lazuli** moved across continents (Baltic amber to Mycenaean Greece; lapis from Afghanistan to Mesopotamia/Egypt).
- **No money, no markets**: exchange was gift, reciprocity, and marriage networks; value was social and ritual.
- **Aboriginal Australia**: ochre, stone tools, and pearl shell moved along songlines across the continent; trade was embedded in ritual and kinship [46].
- **First records of trade**: Sumerian tablets (late 4th-3rd millennium BCE) document commodities, debts, and temple economies.

### Ancient (c. 4000 BCE-500 CE)
- **Mesopotamia**: temple and palace economies; silver/barley money; interest 20%; merchants (*tamkarum*); debt cancellations; long-distance trade in tin, copper, textiles.
- **Egypt**: grain and metal as value; no coinage until Ptolemaic period; Red Sea trade to Punt.
- **Greece**: coinage from c. 600 BCE; Athens' owl tetradrachm international; private bankers (*trapezitai*); bottomry.
- **Rome**: denarius from 211 BCE; *portoria* 2-5%; merchants used private networks; grain dole (*annona*) as state redistribution; debasement in the 3rd c. CE.
- **China**: bronze spade/knife coins then round cash; Silk Road (Han, 2nd c. BCE) and maritime routes; tributary trade system.
- **India**: punch-marked silver coins; Indian Ocean trade; interest cap 24% (Manu); hundi credit networks.
- **Persia**: daric; Royal Road; state-controlled trade.
- **Mesoamerica**: no coinage; cacao, cloth, copper axes; *pochteca* merchants; tribute economy; Tlatelolco market.
- **Andes**: no coinage; redistribution; *mita* labour; *quipu* accounting.
- **Central Asia**: Silk Road intermediaries (Sogdians) ran credit and caravan trade between China and the Mediterranean [50].

### Medieval (c. 500-1450 CE)
- **Islamic world**: *barid* post; *suq* markets; *mudaraba* partnerships; *hawala* credit transfer; cowries and gold in West Africa; trans-Saharan trade peaks (Mali, Mansa Musa 1324); *muhtasib* market inspection.
- **Europe**: Champagne fairs (12th-14th c.); Hanseatic League; guilds; marine insurance (Genoa 1347); bills of exchange; double-entry bookkeeping (14th c.); Black Death raises real wages; "just price" doctrine.
- **China**: paper money (Song, 11th c., then over-issued); market towns; maritime Silk Road; Mongol *yam* secures routes.
- **Africa**: Mali/Ghana empires; cowrie currency; trans-Saharan gold-salt-slave trade; Swahili city-states; Indian Ocean trade.
- **Americas**: Aztec tribute + market economy; Inca redistribution; pochteca; cacao money.
- **Japan**: rice as tax unit; local markets; limited long-distance trade until later [47].

### Early modern (c. 1450-1800)
- **Atlantic expansion**: European chartered companies (Dutch VOC 1602, English EIC 1600); plantation economies; slave trade; silver from the Americas floods world money supply [49].
- **Financial revolution**: Bank of England (1694); Amsterdam bourse; joint-stock companies; public debt.
- **Mercantilism**: tariffs, navigation acts, colonial monopolies.
- **Price revolution**: American silver raises European prices 1500-1650.
- **Guild decline** begins; free trade ideology rises.
- **Japan (Tokugawa)**: rice futures in Osaka; merchant houses (Mitsui, Sumitomo) gain wealth; monetisation of the economy [47].
- **Hawala/hundi**: expands across Indian Ocean and into Africa; trust networks fund trade without banks [42].

### Modern (c. 1800-present)
- **Industrialization**: rail and steam slash transport costs; mass production.
- **Gold standard** (19th c.) and then fiat money; central banks.
- **Global trade** under free-trade regimes (post-1846 Britain); then protectionism.
- **Consumer credit**, mass retail, futures markets, derivatives.
- **Digital payments** (late 20th-21st c.).

## 11. Regional gamut (mechanisms, not just goods)

- **Africa**: diverse monetary systems (cowries, gold, salt, copper, cloth, iron); trans-Saharan and Indian Ocean trade; state taxation of routes; guilds and market women; credit via partnership and reputation; hawala in the Horn and West Africa; colonial disruption of indigenous currencies.
- **Americas**: no coinage or pack animals in Mesoamerica/Andes; human porters; cacao/cloth/copper money; tribute + market; *pochteca* as merchant-intelligence class; Inca state redistribution; North American wampum and fur trade; Atlantic slave trade and plantation economies [49].
- **Asia**: China's early coinage and paper money; tributary trade system; Indian Ocean maritime trade; Indian banking (*hundi*, Chettiar); Islamic partnership and *hawala*; Japanese rice economy and futures; Korean and Southeast Asian trade networks.
- **Europe**: coinage from Lydia/Greece; Roman debasement; medieval fairs and guilds; marine insurance and bills of exchange; double-entry bookkeeping; financial revolution; industrialization.
- **Oceania**: gift/reciprocity (kula; parallels to the Northwest Coast potlatch); limited market exchange; shell valuables; Polynesian voyaging networks; Aboriginal Australian trade along songlines; later colonial cash economies.
- **Central Asia**: Silk Road intermediaries; caravan trade; credit networks spanning China to the Mediterranean [50].

## 12. What matters for a simulation

### Mechanisms worth modelling

1. **Exchange spectrum as state**, not ladder: each settlement/economy has a mix of gift-obligation, barter, commodity money, coin, and credit, with weights that shift with technology, state capacity, and contact. Track which forms are available and trusted.
2. **Money as three roles**: unit of account, medium of exchange, store of value. A society can have one without the others (accounting in pounds with no pound coins; cacao as medium but spoils; gold as store but not medium). Debasement and inflation follow from state action.
3. **Money supply and velocity**: track money supply by type and a velocity prior per era; price level ≈ (supply × velocity) / goods. Gresham's law when two monies circulate at a fixed rate.
4. **Credit as primary**: most trade is credit; model debt relationships, interest (or profit-sharing), repayment, and default. Usury laws change form, not presence. Trust networks (hawala, diaspora) are credit infrastructure.
5. **Transport cost as the trade filter**: a good travels only if value/weight ratio > threshold for that mode. Model modes as: human porter, pack animal, camel, cart, river boat, sail ship, (later rail/steam), with capacity, speed, seasonality, and cost per ton-km.
6. **Route formation as chain of stops**: water, fodder, safety, market; choke points; state tolls and protection. A route exists only if every leg is survivable.
7. **Market concentration**: fairs and markets as periodic events where information, trust, and enforcement concentrate; prices become legible; debts net. Model a market's radius (how far people travel to it) and frequency.
8. **Guild regulation**: price/wage fixing, entry control, quality standards; trades efficiency for predictability and trust. Model as a policy lever per city/trade.
9. **Price formation**: local supply/demand + transport cost + tolls + risk + merchant margin + currency state. Prices are local and seasonal; arbitrage moves goods until transport cost equals price gap.
10. **Interest and risk**: rates set by legal/religious cap, enforcement capacity, and risk; instruments (bottomry, bills of exchange, insurance, hawala) as risk-transfer mechanisms. Model risk premium by route and season.
11. **Merchant capital and organisation**: partnership, diaspora networks, agent systems, information (newsletters/prices). A merchant's reach depends on trust network and information.
12. **Tolls/tariffs as state levers**: cost per transit; too high reroutes or stops trade; fund infrastructure.
13. **Obligation networks**: gift/reciprocity creates credit and political loyalty; chiefs redistribute; merchants give gifts to open credit.
14. **Standardization**: weights, measures, and quality marks as a state/guild capability that lowers friction.
15. **Accounting capacity**: double-entry bookkeeping and ledgers as a technology that unlocks credit at scale.
16. **Information speed**: prices converge at the speed merchants carry news; fairs and couriers are the mechanism.

### What to simplify

- **Do not simulate individual coins or transactions.** Track aggregates: money supply by type, price level per good per market, trade volume per route, debt stock.
- **Use a few canonical money types** per culture (commodity, coin, paper/credit) with properties: divisibility, durability, portability, trust radius.
- **Use a few canonical transport modes** with the parameters above; let technology unlock/disable modes.
- **Model prices as local with arbitrage**: a market price = nearest source price + transport + margin; update on a trade cycle, not continuously.
- **Model credit as bilateral debt with a rate and default risk**, not as banks unless banking emerges.
- **Model guilds as a city-level policy** (regulated/unregulated) affecting prices, quality, entry, and innovation rate, not as individual guilds.
- **Model markets as periodic** (weekly market, annual fair) with a catchment radius, not as continuous.
- **Model money supply and velocity coarsely**: a scalar per economy, not a full monetary model.
- **Model trust networks** as a graph of merchants with edge weights (trust), not individual relationships.

### What to ignore

- Exact coin weights, die designs, minting technology, and numismatic detail.
- Individual merchant accounts and ledgers; track house-level capital and routes.
- Modern financial instruments (derivatives, options) until the early modern/modern era; even then, keep to bills of exchange, insurance, joint-stock, and public debt.
- Exact tariff schedules; use era/culture-level rates.
- Consumer credit and retail finance until modern era.
- Magic (per project vision, magic is a configuration layer; but a fantasy setting may have magical transport or truth-telling, which changes trust and information—model as capability, not exception).

### Concrete numbers / priors

| Quantity | Value | Source |
|---|---|---|
| Mesopotamian interest | 20%/yr (silver), 33% (grain) | [12][13] |
| Greek interest | 10%/yr | [12][13] |
| Roman interest | 8.33%/yr (early), ~4% (Augustan) | [12][13] |
| Medieval Italian interest | 20% (14th c. Venice) -> 6.25% (1490s) | [13] |
| England statutory max | 10% (1545) | [13] |
| India cap (Manu) | 24% | [13] |
| Aztec: 100 cacao beans | 1 turkey | [6][8] |
| Aztec: 1 copper axe | 8,000 cacao beans | [6][8] |
| Porter's load (carga) | 24,000 cacao beans | [6] |
| Camel load | ~160 kg routine, ~450 kg max | [23] |
| Caravan speed | ~20-30 km/day | [23][26] |
| Trans-Saharan caravan | 1,000-5,000 camels; 1/3 carry food/water | [25] |
| Roman *portoria* | 2-5% | [31][40] |
| Medieval wine toll (France) | 1/12 of cargo value | [31] |
| Tlatelolco market | ~60,000 traders/day (estimate) | [21] |
| Cowries imported to West Africa | 10+ billion (14th-19th c., estimate) | [4][5] |
| Gold mithqal (West Africa) | ~4.25 g | [5] |
| Medieval English skilled wage | 2-4d/day (13th-14th c.) | [36] |
| Medieval English ag. labourer | 1-2d/day cash + in-kind | [36][37] |
| Grain price spike (England) | 3-4x in bad years | [36] |
| Real wages post-Black Death | rose sharply; ~2x (estimate/contested) | [37][38] |
| Marine insurance first contract | Genoa, 1347 | [14][17] |
| Coinage first | Lydia c. 630-600 BCE; China same century | [9][10][11] |
| Champagne fairs | 6 fairs/year, 4 towns, 12th-14th c. | [22][27] |
| Safe conducts (Champagne) | from 1209 (Philip Augustus) | [22] |
| Roman denarius debut | 211 BCE, ~4.5 g silver | [11] |
| Roman denarius purity | 95-98% (211 BCE) -> <60% (200 CE) -> ~5% (300 CE) | [11] |
| Antoninianus purity | ~2% (late 3rd c.) | [11] |
| Roman legionary pay | 112.5 denarii/yr (Republic), 225 (Caesar), 300 (Domitian) | [11] |
| Courier Lagny-Florence | 20 days (1290) | [22] |
| Hawala documented | by 1327 | [42] |
| Double-entry bookkeeping | 14th c. Italy; Pacioli 1494 | [43] |

## 13. Suggested finer sub-categories

The subject is too broad for one note. Suggested splits:

- **Money and coinage** (commodity money, coinage, bullion, paper money, debasement, inflation, Gresham's law).
- **Credit and banking** (loans, interest, usury, bills of exchange, insurance, hawala, public debt, banking, accounting).
- **Merchants and trade networks** (merchant classes, diasporas, caravans, shipping, routes, fairs, ports, information).
- **Markets and prices** (price formation, guilds, market regulation, wages, just price, standardization, market integration).
- **Trade and the state** (tolls, tariffs, monopolies, chartered companies, mercantilism).

If the simulation needs depth in any of these, split accordingly.