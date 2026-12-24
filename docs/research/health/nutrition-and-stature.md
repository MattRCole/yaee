# Nutrition and stature

> Research note, not a specification. What people ate and what it did to them: diet composition, calories, protein, micronutrient deficiency, stature, food insecurity, and how nutrition changed across classes, regions, and eras. Figures tagged "estimate" or "claim" are not direct measurements; conversions are the author's arithmetic. Sources are keyed `[1]`-`[29]` in the companion [`nutrition-and-stature-sources.md`](nutrition-and-stature-sources.md).

Units: kcal = kilocalorie (food calorie); g = gram; cm = centimetre; kg = kilogram; BMR = basal metabolic rate; TEE = total energy expenditure; PAL = physical activity level; PEM = protein-energy malnutrition; BMI = body mass index; LSU = large stock unit. Tags `[n]` refer to the numbered, annotated source list.

Companion notes in this category: [`disease-and-mortality.md`](disease-and-mortality.md) (malnutrition as a CFR multiplier), [`medicine-and-healing.md`](medicine-and-healing.md), [`sanitation-and-living-conditions.md`](sanitation-and-living-conditions.md).

## 0. Summary

1. **Humans need roughly 1,500 kcal/day at complete rest (mean BMR) and 2,000-3,000 kcal/day total depending on activity.** BMR is about 70% of daily expenditure, physical activity about 20%, digestion about 10%. `[2]`
2. **Protein quality, not just quantity, tracks with height.** Populations whose protein comes mainly from meat, dairy, eggs and fish are taller than those relying on cereals; the correlation is visible in skeletal series and in modern cross-country data. `[1]`
3. **Stature is a cumulative, multi-generational record of nutrition and disease.** Height potential is 60-80% genetic, but population means move 10 cm or more in 150 years when diet and disease environments change. `[1]`
4. **The Neolithic transition shrank people.** Hunter-gatherers in Palaeolithic Europe/Mesolithic India averaged about 183 cm (male) / 172 cm (female); agriculturalists were shorter, and height did not recover until the modern era. `[1]`
5. **Micronutrient deficiencies are invisible killers with visible signatures:** scurvy (vitamin C), rickets (vitamin D), pellagra (niacin), beriberi (thiamine), plus iron, iodine, vitamin A and zinc. Half of children under 5 and two-thirds of women of reproductive age are affected by micronutrient undernutrition today. `[3]`
6. **Food insecurity is common even now:** 644.6 million undernourished (7.8% of world population) in 2025. `[3]`
7. **Undernutrition kills through infection as much as starvation.** It weakens every arm of the immune system; children under 5 are the main victims. `[3]`
8. **Stunting is largely irreversible after age 2.** The first 1,000 days (final third of gestation to age 2) are the critical window; iodine deficiency alone costs 10-15 IQ points. `[3]`
9. **Urbanisation and industrialisation often made people shorter before they made them taller.** The Dutch male fell from ~164 cm (1829) to ~158 cm (urban, 1856) during early industrialisation; the "antebellum puzzle" is the same pattern. `[1]`
10. **Diet and class left measurable marks:** in early-19th-century England the height gap between upper-class youth and working-class youth reached 22 cm. `[1]`
11. **Food processing can create or cure deficiency.** Nixtamalization liberates bound niacin in maize and prevents pellagra; polishing rice strips thiamine and causes beriberi; degerming corn helped cause the US pellagra epidemic. `[6]`, `[7]`
12. **Preservation and seasonality shape deficiency.** Winter vitamin C shortage caused scurvy in Europe before potatoes; drying, salting, smoking and fermentation convert gluts into year-round calories and reduce famine. `[4]`, `[20]`
13. **Infant feeding matters for life.** Pre-industrial populations breastfed 2-4 years; complementary foods at 4-6 months; weaning age tracks maternal work and affects infection and growth. `[21]`
14. **Alcohol was a major calorie source and safer drink than water.** In Britain it once supplied ~500 kcal/person/day; beer and wine carry B vitamins and other micronutrients. `[24]`
15. **Body size follows climate.** Bergmann's and Allen's rules: stockier, shorter-limbed bodies in cold climates; taller, slender, longer-limbed bodies in hot climates. `[23]`
16. **Nutrition has passed through stages.** Popkin's nutrition transition runs from forager diets through famine, receding famine, degenerative-disease diets, and (in some populations) behavioural change. `[19]`
17. **Food toxins are a nutrition hazard.** Ergotism from rye, aflatoxin from stored grain, and foodborne illness killed and disabled; they are part of the food-safety record. `[22]`, `[28]`
18. **Religious and cultural dietary laws shape intake.** Kosher, halal, Hindu vegetarianism and periodic fasting alter protein sources, micronutrient availability and seasonal hunger. `[26]`

## 1. The problem

A world simulation that tracks only calories misses most of what diet does to people. Food determines:

- **Energy balance** (weight gain/loss, survival in famine).
- **Growth and final stature** (a slow, cumulative, multi-generational signal).
- **Disease** (deficiency diseases with characteristic signs; immune competence).
- **Cognition** (iodine, iron, protein in early life).
- **Social stratification** (height and body size correlate with class, wealth, urban/rural status).
- **Military and labour capacity** (stature, strength, endurance).
- **Food safety** (toxins, spoilage, preservation).
- **Reproduction** (pregnancy outcomes, lactation, infant survival).

The simulation-relevant question is not "what did they eat" but "what did the diet produce in the body, and on what timescale."

## 2. Energy: caloric needs

### 2.1 Basal metabolic rate and total expenditure

BMR is the energy needed to keep the body alive at complete rest in a thermally neutral, post-absorptive state. It is about 70% of daily expenditure. Physical activity adds about 20%, digestion (thermic effect of food) about 10%. `[2]`

A 2005 study of 150 adults in Scotland found BMR ranging from 1,027 to 2,499 kcal/day, with a mean of 1,500 kcal/day. 62% of the variation was explained by fat-free (lean) mass, 7% by fat mass, 2% by age, 2% by experimental error; 26% was unexplained. `[2]`

Total energy expenditure (TEE) = BMR x PAL, where PAL is the physical activity level:

| Activity level | PAL (estimate) | TEE for 1,500 kcal BMR |
|----------------|----------------|-------------------------|
| Sedentary (office, light housework) | 1.2-1.4 | 1,800-2,100 kcal |
| Moderately active (walking, farming, light labour) | 1.5-1.7 | 2,250-2,550 kcal |
| Heavy labour (mining, porterage, military marching) | 1.8-2.2 | 2,700-3,300 kcal |
| Extreme (lumberjack, polar expedition) | 2.3-2.5+ | 3,450-3,750+ kcal |

Estimates; PAL bands are the author's rounding of standard ranges. `[2]`

Energy cost of common activities (kcal/hour, estimates, adult ~70 kg): sleeping ~60-70; sitting ~80-100; standing ~100-120; walking (5 km/h) ~250-300; farming (hoeing, planting) ~300-400; heavy digging ~400-500; mining/porterage ~500-700; military marching with load ~400-500. These are estimates derived from standard metabolic-equivalent tables; mark as estimates. `[2]`, `[8]`

BMR declines 1-2% per decade after age 20, mostly through loss of lean mass. It rises with fever, infection, burns, fractures, cold exposure, and (in women) the luteal phase of the menstrual cycle. `[2]`

### 2.2 Size, sex, age

BMR scales with body mass and lean mass. The Harris-Benedict (1919) and Mifflin-St Jeor (1990) equations estimate BMR from mass, height, age and sex; modern equations explain ~60% of variance. `[2]` For simulation purposes, a simpler prior is enough:

- Adult male, 65-75 kg, moderate climate: BMR ~1,500-1,800 kcal/day.
- Adult female, 55-65 kg: BMR ~1,200-1,500 kcal/day.
- Child (1-3 y): ~800-1,000 kcal/day total; (4-8 y): ~1,200-1,400; adolescent: ~1,800-2,400.
- Pregnancy: +300 kcal/day in 2nd/3rd trimester; lactation: +500 kcal/day.
- Elderly: -10 to -20% from adult peak.

Estimates derived from the BMR article's ranges and standard growth tables; mark as estimates. `[2]`, `[3]`, `[8]`

Body mass itself varies by region and era; modern regional averages (male ~60-85 kg, female ~50-70 kg in most populations, with smaller averages in South and Southeast Asia and parts of Africa) are a starting prior. `[8]`

### 2.3 Starvation and survival

- **Hypoglycaemia** can occur in undernourished children after 4-6 hours without food. `[3]`
- **Very low calorie diets** (<800 kcal/day) reduce metabolic rate by more than 10%. `[2]`
- **Death from pure starvation** typically occurs after loss of 30-50% of body mass; children die faster.
- **Basal needs are non-negotiable:** below ~1,000 kcal/day an adult loses mass; below ~500 kcal/day, organ failure follows within weeks.
- **Metabolic adaptation:** in prolonged starvation the body reduces BMR, burns fat then protein; oedema, bradycardia and hypothermia follow. `[2]`

These are clinical estimates, not historical measurements. `[3]`

### 2.4 Energy density of macronutrients

| Macronutrient | kcal/g | Notes |
|---------------|--------|-------|
| Carbohydrate | 4 | Stored as glycogen (~500 g in liver+muscle); limited |
| Protein | 4 | Not stored; used for tissue; excess deaminated |
| Fat | 9 | Dense storage; 1 kg body fat ~7,700 kcal |
| Alcohol | 7 | Not a nutrient; relevant to some eras |

`[2]`, `[24]`

### 2.5 Caloric density of staple foods

For simulation, a small set of staples with kcal/kg (metabolisable, as eaten, estimates) is enough; yields and storage life come from the agriculture note. `[25]`

| Staple | kcal/kg (approx.) | Notes |
|--------|-------------------|-------|
| Cereal grains (wheat, rice, maize, millet, sorghum) | 3,200-3,800 | Dry, storable years |
| Pulses (beans, peas, lentils) | 3,300-3,500 | Protein complement |
| Roots/tubers (potato, yam, cassava, taro) | 770-1,600 (fresh) | High yield, poor storage, low protein (except yam) |
| Meat (lean) | ~1,200-1,800 | Water-rich; protein-dense |
| Fish (lean) | ~800-1,200 | Water-rich; protein-dense |
| Fat/oil | ~8,800-9,000 | Densest calorie source |
| Sugar/honey | ~3,000-3,900 | Energy-dense, storable |
| Milk | ~600-700 kcal/L | Complete protein + fat + calcium; values are per litre, not per kg |

Estimates; processing (milling, cooking, fermentation) changes values. `[25]`, agriculture note.

## 3. Macronutrients

### 3.1 Protein

Protein is the growth and repair macronutrient. The body has no protein store; dietary protein is continuously broken down and rebuilt (protein turnover). `[2]`

- **Minimum to prevent deficiency:** ~0.8 g/kg/day for adults (about 56 g/day for a 70 kg man). This is a floor, not an optimum.
- **Growth, pregnancy, lactation, heavy labour:** 1.0-1.6 g/kg/day.
- **Childhood:** 1.0-1.5 g/kg/day depending on age.
- **Quality matters:** protein is scored by essential amino acid content. Animal proteins (meat, dairy, eggs, fish) are "complete"; most plant proteins are deficient in one or more essential amino acids (lysine in cereals, methionine in legumes). Combining cereals + legumes (rice+beans, maize+beans) gives complete protein. `[1]`, `[17]`

**Protein and stature:** nations and populations consuming more protein as meat, dairy, eggs and fish are taller; those relying on cereals are shorter. Historically this is visible (Germanic peoples outside the Roman Empire taller than Romans; US, Argentina, New Zealand, Australia in the early 19th century). `[1]`

**Protein poisoning (rabbit starvation):** lean meat alone, without fat, causes a toxic syndrome (diarrhoea, nausea, death) because the liver cannot deaminate and excrete the nitrogen load. Hunters therefore prefer fat animals; Arctic diets are 50-75% fat. This is a hard constraint on high-latitude meat-heavy diets. `[2]`, `[27]`

### 3.2 Fat

- **Energy density** 9 kcal/g; the main calorie store and the carrier of fat-soluble vitamins (A, D, E, K).
- **Essential fatty acids** (linoleic, alpha-linolenic) must come from diet; deficiency causes skin and neurological problems.
- **Fat is the critical nutrient at high latitudes.** Lean meat alone causes protein poisoning (see §3.1); hunters prefer fat animals, and Arctic diets are 50-75% fat. `[2]`, `[27]`
- **Recommended share of calories:** historically 15-35%; below 10% impairs absorption of fat-soluble vitamins.
- **Fat and status:** in many societies fat (butter, ghee, lard, olive oil) is a prestige food; elites ate more of it.

### 3.3 Carbohydrate

- The cheap calorie: grains, roots, tubers, fruit. 4 kcal/g.
- **Glycaemic load** varies: whole grains/legumes slow; refined starches fast. For simulation, treat as "staple calorie source."
- **Fibre** affects gut health and satiety; not a calorie source but affects disease (constipation, diverticulitis, cholesterol).

### 3.4 The macro mix by subsistence type (estimates)

| Subsistence pattern | Carbs % | Fat % | Protein % | Notes |
|---------------------|---------|-------|-----------|-------|
| Hunter-gatherer (temperate) | 30-50 | 20-40 | 20-35 | Higher protein than farmers |
| Farmer (cereal-based) | 60-80 | 10-20 | 8-12 | Low protein quality unless legumes added |
| Pastoralist (dairy-heavy) | 30-50 (grain trade) | 25-40 | 15-25 | Milk supplies protein+fat daily |
| Arctic forager | 5-15 | 50-75 | 15-30 | Fat-critical; lean meat toxic |
| Industrial modern | 45-55 | 30-40 | 12-18 | Refined; excess calories common |

Estimates; ranges are author's synthesis. `[1]`, `[2]`

### 3.5 Alcohol and stimulants

Alcohol (ethanol, 7 kcal/g) is not a nutrient but was a major calorie source and a safer drink than water in many eras. `[24]`

- **Calories:** in 18th-19th-century Britain alcohol supplied ~2 MJ (~500 kcal) per person per day against an average energy requirement little different from today; beer contributed most. `[24]`
- **Nutrients:** beer and wine carry B vitamins (thiamine, riboflavin, niacin, folate) and minerals from grain/yeast; spirits carry almost none. `[24]`
- **Safety:** fermentation kills water-borne pathogens; in pre-modern cities beer was often safer than water. `[24]`
- **Social role:** beer/wine as wages, rations, and ritual; drunkenness as a social problem in some eras.
- **Stimulants:** tea, coffee, cacao, kola nut, betel. These carry few calories but affect alertness, appetite and labour; tea/coffee spread with colonial trade and changed daily rhythms (breakfast, work breaks). Their nutritional effect is mainly displacement (tea replaces food calories in some poor diets) and, for cacao/chocolate, a fat-and-sugar vehicle.
- **Sugar:** from cane/beet, became a cheap calorie and a preservative (jam, syrup); its spread is part of the nutrition transition (below). `[19]`

For simulation: model alcohol as a calorie source with a social-status and safety dimension; model stimulants as a modifier on labour and appetite, not as nutrients.

## 4. Micronutrients and deficiency diseases

Micronutrient undernutrition affects half of all children under 5 and two-thirds of women of reproductive age today. `[3]` It is less visible than calorie shortage but at least as damaging.

### 4.1 Deficiency table

| Nutrient | Deficiency disease | Key signs | At-risk populations | Threshold / note |
|----------|--------------------|-----------|---------------------|------------------|
| Vitamin C (ascorbic acid) | Scurvy | Bleeding gums, poor wound healing, bruising, death | Sailors, besieged cities, winter diets without fresh produce, refugees | 10 mg/day prevents; symptoms after ~1 month without intake `[4]` |
| Vitamin D | Rickets (children), osteomalacia (adults) | Bowed legs, stunted growth, bone deformity | High latitudes, indoor/urban life, dark skin at high latitude, veiled communities, cereal diets low in calcium | Sunlight-dependent; 80-90% of children in 19th-c. industrial cities (Boston autopsy studies; Leiden attribution disputed) showed rickets; ~50% in Britain; ~90% in Vienna/Dresden/Berlin around 1900 `[5]` |
| Niacin (B3) | Pellagra | Dermatitis, diarrhoea, dementia, death ("4 Ds") | Maize-based diets without nixtamalization; the US South 1906-1940 | 3 million cases, 100,000 deaths in US epidemic `[6]` |
| Thiamine (B1) | Beriberi | Nerve damage, heart failure, oedema | Polished-rice diets, alcoholism | Polishing rice removes thiamine `[7]` |
| Vitamin A | Xerophthalmia, blindness, immune failure | Night blindness, Bitot's spots, keratomalacia | Children in vitamin A-poor regions; low fat intake (fat needed for absorption) | Leading preventable cause of childhood blindness `[3]`, `[16]` |
| Iron | Iron-deficiency anaemia | Fatigue, pallor, cognitive impairment in children | Women of reproductive age, children, parasite-burdened populations | Most common nutritional deficiency worldwide `[3]`, `[14]` |
| Iodine | Goitre, cretinism | Thyroid enlargement; mental impairment, dwarfism | Inland/mountain populations, low-soil-iodine regions | "Most common preventable cause of mental impairment"; 10-15 IQ points lost; 16% of world has mild goitre `[3]`, `[15]` |
| Zinc | Growth failure, immune impairment, dermatitis | Stunting, poor wound healing, diarrhoea | Children in low-animal-protein diets | Often co-deficient with iron `[3]` |
| Folate (B9) | Neural tube defects, megaloblastic anaemia | Spina bifida risk in pregnancy | Pregnant women, low-vegetable diets | Critical in first 28 days of gestation `[3]` |
| Vitamin B12 | Anaemia, neurological damage | Cognitive decline, neuropathy | Vegetarians/vegans, malabsorption | Found almost only in animal foods `[3]` |
| Calcium | Osteomalacia, rickets (with vitamin D) | Bone deformity, fractures | Low-dairy, high-cereal diets; high latitudes | Interacts with vitamin D and phytates `[5]` |

### 4.2 Protein-energy malnutrition (PEM)

Two classic forms, often coexisting: `[3]`

- **Kwashiorkor** ("displaced child"): inadequate protein on a carbohydrate-heavy diet (often after weaning). Oedema, swollen belly, liver enlargement, skin/hair depigmentation. The name comes from the Ga language of coastal Ghana.
- **Marasmus**: sustained deficiency of both protein and energy. Severe wasting, no oedema, minimal subcutaneous fat. Seen in famine, severe restriction.

Both are diseases of poverty and early childhood. Undernutrition in the first 1,000 days (final third of gestation to age 2) causes permanent physical and cognitive deficits. `[3]`

### 4.3 The double burden

Overnutrition (overweight/obesity) now coexists with undernutrition in the same communities and even the same households, especially in developing countries. This is a modern phenomenon (post-1980s) and a simulation-relevant transition point. `[3]`, `[19]`

### 4.4 Deficiency prevalence numbers

- Undernourished (2025): 644.6 million, 7.8% of world population. `[3]`
- Children under 5 stunted: ~148 million (est., modern); historical rates far higher in poor regions. `[3]`, `[9]`, `[10]`
- Vitamin A deficiency: leading cause of preventable blindness in children. `[3]`, `[16]`
- Iodine deficiency: 10-15 IQ points; 16% mild goitre worldwide. `[3]`, `[15]`
- Scurvy: rates among refugees 5-45%; rare elsewhere. `[4]`
- Rickets: common in Middle East, Africa, Asia; rare in US/Europe except minority groups; historically 80-90% in 19th-c. industrial cities. `[5]`
- Pellagra: US South 1906-1940, 3 million cases / 100,000 deaths; still common in sub-Saharan Africa and refugee populations. `[6]`
- Beriberi: historic in polished-rice regions (East/Southeast Asia); persists in refugee and alcoholic populations. `[7]`

### 4.5 Processing and deficiency

How food is processed often determines deficiency: `[6]`, `[7]`

- **Nixtamalization** (alkaline cooking of maize with lime) liberates bound niacin and prevents pellagra; Mesoamerican maize-eaters did not get pellagra. European and US adopters who skipped it did. `[6]`
- **Polishing rice** removes thiamine-rich bran and causes beriberi; unpolished (brown) rice prevents it. `[7]`
- **Degerming corn** (removing the germ to make stable flour) removed niacin and contributed to the US pellagra epidemic. `[6]`
- **Milling wheat** removes bran and germ, reducing B vitamins and iron; enrichment/fortification later restored them.
- **Fermentation** can increase B-vitamin content (beer, sourdough, fermented soy, injera) and improve protein digestibility.
- **Cooking** increases bioavailability of some nutrients (starch, protein) and destroys others (vitamin C, thiamine); boiling in water leaches water-soluble vitamins unless the cooking water is consumed.

## 5. Growth, stature, and the diet link

### 5.1 Growth trajectory

Humans grow fastest as infants/toddlers, then slowly until the pubertal growth spurt (girls ~10-12, boys ~12-14), then stop (girls ~15-16, boys ~18-19). Critical periods where stressors (malnutrition, neglect) have the greatest effect: infancy and puberty. `[1]`

Maternal health across her whole life, especially her own critical period and pregnancy, shapes fetal growth; there is a cumulative generation effect. `[1]`

### 5.2 Stature across eras (skeletal/anthropometric evidence)

| Era / population | Male mean | Female mean | Source note |
|------------------|-----------|-------------|-------------|
| Palaeolithic Europe / Mesolithic India hunter-gatherers | ~183 cm | ~172 cm | `[1]` |
| Neolithic (post-agriculture transition) | sharp decline | sharp decline | Less protein than foragers `[1]` |
| Indus Valley (Bronze Age) | ~176 cm | ~166 cm | Among tallest of their era `[1]` |
| Ancient Egypt | ~167 cm | ~157 cm | `[1]` |
| Ancient Greece | ~166 cm | ~154 cm | `[1]` |
| Romans | ~169 cm | ~158 cm | `[1]` |
| 18th-c. England | ~165 cm | — | Komlos/Cinnirella study `[1]` |
| 18th-c. Ireland | ~168 cm | — | `[1]` |
| Early-19th-c. English working-class youth | ~163-165 cm | — | vs. upper-class 22 cm taller `[1]` |
| 19th-c. Dutch urban (1856) | ~158 cm | — | vs. rural 162 cm; Leiden burials pre-1850 167/156 cm `[1]` |
| Modern industrialised (post-1850) | + up to 10 cm | + up to 10 cm | Over ~150 years `[1]` |
| Modern Netherlands (2012) | ~183 cm | — | Tallest nation `[1]` |

All figures are skeletal/anthropometric means, often from military or burial samples; mark as estimates with sampling bias. `[1]`

### 5.3 The diet-wealth-urbanisation-height chain

- **Protein quality** correlates with national height. `[1]`
- **Cattle per capita and dairy consumption** correlate with tallness. `[1]`
- **Urbanisation penalty:** cities were shorter than countryside until the 20th century (disease density, food supply, child labour). Dutch urban penalty 2.5 cm in 1847. `[1]`
- **Industrialisation dip:** the "antebellum puzzle" (US) and Dutch decline show height falling while GDP rose, because population growth and distribution effects outran nutrition. `[1]`
- **Class gap:** height differences between social classes visible by age 2; in early-19th-century England 22 cm between upper-class youth (Sandhurst) and working-class youth (Marine Society). `[1]`
- **Disease environment:** Baten & Blum (cited in `[1]`) found 19th-c. height determined by local cattle/meat/milk availability and local disease environment; late-20th-c. technology/trade reduced the local-food effect.
- **Cumulative generation effect:** a healthier mother produces a healthier fetus; nutrition over generations compounds. `[1]`
- **Climate:** Bergmann's and Allen's rules shape body size and limb proportions independent of diet: stockier, shorter-limbed bodies in cold climates (Inuit); taller, slender, longer-limbed bodies in hot climates (Nilotic). Nutrition and climate interact. `[23]`

### 5.4 Genetics vs. environment

Height is 60-80% heritable within a population, but genetics is far less influential on differences between populations. The Maya refugee study: Guatemalan Maya men averaged 157 cm; their US-resident children were 10.24 cm taller by 2000, due to nutrition and healthcare. Nilotic peoples (Dinka/Shilluk) average 181-182 cm in favourable conditions but 172-176 cm as refugees. `[1]`, `[18]`

Genetics and environment are not separable from skeletal data alone, and part of any prehistoric height change may reflect ancestry change rather than nutrition. `[1]`

For simulation: treat genetic potential as a population baseline (drawn from a distribution) and nutrition/disease as a modifier that can shift the mean by up to ~10-15 cm over generations. Climate sets a body-plan prior (stocky vs. slender). `[1]`, `[23]`

### 5.5 Women, pregnancy, and lactation

Women's nutrition drives the next generation: `[1]`, `[3]`

- **Pregnancy** raises energy need by ~300 kcal/day (2nd/3rd trimester) and protein need to 1.0-1.6 g/kg/day. `[2]`, `[3]`
- **Lactation** raises need by ~500 kcal/day; milk quality (fat, vitamins) tracks maternal status for some nutrients (vitamin A, iodine, B12) more than others (calcium, iron). `[3]`
- **Maternal stunting** (height <150 cm) raises obstetric risk (cephalopelvic disproportion, shoulder dystocia). `[1]`
- **Intergenerational effect:** a stunted mother is more likely to have a low-birth-weight infant, who is more likely to be stunted. Breaking this loop requires improving nutrition in girls and women before pregnancy. `[3]`
- **Folate** in the first 28 days of gestation prevents neural tube defects; deficiency is most dangerous before pregnancy is known. `[3]`

### 5.6 Body composition and obesity

- **BMI** >= 25 overweight, >= 30 obese (modern thresholds). `[3]`
- **Pre-industrial obesity** was rare and confined to elites; model as a class marker, not a population default. `[3]`
- **Body composition** (fat mass vs. lean mass) affects BMR, strength, and disease risk; for simulation, track mass and a fatness index rather than detailed composition. `[2]`, `[8]`

## 6. Food insecurity, famine, and undernutrition

### 6.1 Food security dimensions

Food security = availability + access + utilisation + stability. A region can have calories available but inaccessible (price, distribution, conflict). `[11]`, `[13]`

### 6.2 Famine

Famine is not simply "no food"; it is a collapse of access (Sen's entitlement theory). Causes: crop failure, war, policy, price spikes, transport breakdown. Consequences: mass mortality, migration, social breakdown, long-term stunting of survivors. `[12]`, `[13]`

Historical famines killed millions: Irish Great Famine 1845-49 (scurvy among them), Chinese famines, Soviet famine 1932-33, Bengal 1943. `[4]`, `[12]`, `[13]`

Famine relief has historically been limited: soup kitchens, grain imports, poor-law relief, and (in the modern era) food aid. Pre-modern states often lacked the logistics to move grain fast enough; relief came late or not at all. Model famine relief as a delayed, partial, and politically contingent intervention. `[12]`

### 6.3 Mortality and morbidity

- Undernutrition is responsible for the highest mortality in children under 5. `[3]`
- It weakens every part of the immune system; undernourished people get infections and feel cold. `[3]`
- PEM (kwashiorkor/marasmus) is the clinical extreme. `[3]`
- FAO estimated undernutrition/micronutrient deficiencies cost economies 10% of GDP via cognitive, educational and health effects ($1.4-2.1 trillion, 2013). `[3]`

### 6.4 Overnutrition (the other malnutrition)

Overnutrition (BMI >= 25 overweight, >= 30 obese) causes diabetes, cardiovascular disease, certain cancers. It is now a global problem alongside undernutrition. At least 1 in 10 children under 5 is overweight in 33 countries. `[3]`

For a pre-industrial simulation, overnutrition is rare and confined to elites; model it as a class marker, not a population default.

### 6.5 Seasonality and storage

Food availability is seasonal; hunger is seasonal even in non-famine years. `[12]`, `[20]`

- **The hungry season:** the gap between last year's stores running out and this year's harvest; worst in late spring/early summer in temperate zones, before the main harvest.
- **Storage capability** (drying, salting, smoking, pickling, fermentation, cold cellars, granaries) determines whether a glut becomes year-round food. Without it, gluts rot and hunger follows. `[20]`
- **Preservation losses:** spoilage, pests (rats, insects), theft, and (for fermented foods) contamination.
- **Seasonal deficiency:** winter vitamin C shortage -> scurvy; monsoon -> food price spikes and water-borne disease. `[4]`, `[12]`, `[13]`

## 7. Food processing, preservation, and safety

### 7.1 Processing (see also 4.5)

Processing transforms raw food into storable, digestible, safe food: milling, pounding, cooking, fermentation, nixtamalization, drying, smoking, salting. Each step trades nutrients for safety/storability. `[6]`, `[7]`, `[20]`

### 7.2 Preservation methods

| Method | Best for | Duration | Notes |
|--------|----------|----------|-------|
| Drying/dehydration | Fruit, vegetables, meat, fish | 6-12 months | Needs dry climate/airflow; removes moisture `[20]` |
| Salting/curing | Pork, beef, fish | 6-18 months | Draws moisture by osmosis; often combined with smoking `[20]` |
| Smoking | Meat, fish | 1-6 months | Antimicrobial compounds; partial drying `[20]` |
| Pickling (vinegar/brine) | Vegetables, eggs | 3-12 months | Acidic environment `[20]` |
| Fermentation | Cabbage, milk, grain, fish | months-years | Beneficial microbes; produces acids/alcohol; adds B vitamins `[20]` |
| Cold storage (root cellar, ice) | Roots, apples, meat | weeks-months | Temperature control `[20]` |
| Granary storage (dry grain) | Cereals, pulses | years | Needs dry, pest-proof, ventilated `[20]` |

Durations are the author's estimates for pre-industrial methods. Preservation is a capability, not a default: it requires salt, fuel, containers, knowledge and (for smoking) a smokehouse. Without it, societies are tied to the harvest calendar and to fresh food. `[20]`

### 7.3 Food safety and toxins

- **Ergotism (St. Anthony's fire):** poisoning from rye (and other cereals) infected with *Claviceps purpurea*; caused gangrene, convulsions, death. Epidemics in medieval Europe (first documented 944-945 CE in France, ~10,000 dead); persisted into the 20th century in Russia, Ethiopia. Associated with the Salem witch trials (contested). `[22]`
- **Aflatoxin:** toxin from *Aspergillus* moulds on stored grain/nuts; causes liver damage and cancer; a risk in warm, humid storage. `[22]`, `[28]`
- **Foodborne illness:** bacterial (salmonella, cholera, typhoid, dysentery) and parasitic; tracked by water quality and handling. `[28]`
- **Other toxins:** cassava (cyanogenic glycosides, removed by soaking/fermenting/drying), ackee fruit (hypoglycin), fugu (tetrodotoxin), red tide (saxitoxin), heavy metals (lead, mercury in fish).
- **Spoilage:** meat and fish spoil within hours-days in heat; this drives salting, smoking, drying, and the value of ice/cold.

For simulation: model food safety as a storage-quality and processing variable; ergotism/aflatoxin as low-probability, high-impact events tied to grain storage in wet years.

## 8. Infant feeding and weaning

Infant feeding is a nutrition topic with outsized effects on survival and growth. `[21]`

- **Breastfeeding** is the default sole food for the first 4-6 months; it supplies calories, protein, fat, and (most) micronutrients plus immune factors. `[21]`
- **Complementary foods** (gruels, mashed roots, meat, fish) start at 4-6 months; iron and zinc become limiting as infant stores deplete. `[21]`
- **Weaning age** in pre-industrial populations: complete cessation of breastfeeding usually by 24-30 months, but ranging 12-48 months; "natural weaning" (infant-led) typically 2-4 years. `[21]`
- **Maternal work** drives earlier supplementation: the more active the mother in subsistence, the earlier solids start. `[21]`
- **Historical practice:** ancient texts (Talmud, Soranus, Galen) recommended breastfeeding 2-3 years; wet-nursing for elites; animal milk (often diluted) as a supplement. `[21]`
- **Risks:** too-early solids displace milk and raise infection (diarrhoea); too-late solids risk iron/zinc deficiency and growth faltering. `[21]`
- **Weaning foods** vary: grain gruels in farming societies; meat/fish broths in foraging/pastoral societies; fermented foods (yoghurt, kefir) where dairy is available.

For simulation: model infant feeding as a maternal-capacity and work-load variable; model weaning age as a cultural parameter with a nutritional consequence.

## 9. Alcohol and stimulants

Calories, nutrients, safety and stimulants are in §3.5; social and regulatory dimensions: `[24]`

- **Social infrastructure:** taverns, beer halls, wine shops as social spaces; alcohol as a wage (beer rations for workers, soldiers).
- **Religious/sumptuary regulation:** Islamic prohibition, Christian monastic brewing, sumptuary laws on wine by class.

## 10. Nutrition transition

Popkin's nutrition transition describes the historical shift in diet and activity patterns: `[19]`

| Stage | Diet | Activity | Outcome |
|-------|------|----------|---------|
| 1. Hunter-gatherer | High fibre, low saturated fat, varied | High | Lean, few degenerative diseases |
| 2. Famine | Monotonous, plant-based, low variety | High | Undernutrition, stunting |
| 3. Receding famine | More animal foods, oils, sugar; less fibre | Declining | Height recovery, then overweight |
| 4. Degenerative disease | High fat, sugar, refined carbs; low fibre | Low | Obesity, diabetes, cardiovascular disease |
| 5. Behavioural change | Deliberate shift to healthier patterns | Variable | Slower rise in NCDs |

Most of the world's population sits between stages 2 and 4; subsections of rich countries may be in stage 5. The transition is driven by urbanisation, income growth, food processing, marketing, and global trade. `[19]`

For a pre-industrial simulation, stages 1-2 (and early 3 in wealthy cities) are the relevant range; stages 4-5 belong to the modern era.

## 11. Religious and cultural dietary laws

Dietary laws and customs alter nutrient intake and are worth modelling as cultural parameters: `[26]`

- **Kosher (Judaism):** no pork or shellfish; separation of meat and dairy; ritual slaughter; affects protein sources and fat intake.
- **Halal (Islam):** no pork or alcohol; ritual slaughter; affects the same.
- **Hindu vegetarianism:** beef avoidance; many lacto-vegetarian; affects protein quality and B12 (found almost only in animal foods).
- **Buddhist vegetarianism:** variable; often excludes meat/fish.
- **Christian fasting:** periodic (Lent, Orthodox fasts) reduction of animal foods; seasonal nutritional dips.
- **Food taboos:** pork avoidance in the Middle East and parts of Africa/Asia; beef avoidance in India; dog/horse taboos; these shape which animals are eaten where.
- **Feasting and fasting cycles:** Ramadan, Lent, and harvest festivals create seasonal intake variation.

## 12. Slice through the ages

### Prehistory (before writing)

- Foraging diets were diverse and often protein-rich; Palaeolithic Europeans/Mesolithic Indians were tall (~183/172 cm). `[1]`
- The Neolithic Revolution brought calorie abundance (storable grains) but reduced protein quality and dietary diversity; stature fell. `[1]`
- Micronutrient deficiency diseases existed but left sparse evidence: rickets in Roman-era children; scurvy in ancient Egypt (1550 BC) and Greece. `[4]`, `[5]`
- Vitamin D: rickets was widespread in cloudy, industrialising cities later, but prehistoric cases depend on latitude, skin colour, and diet. `[5]`
- Alcohol: fermentation from ~7000 BCE (China); beer as a calorie source and safer drink. `[24]`
- Cooking (fire) increased digestibility and safety; allowed starch- and protein-rich diets. `[25]`

### Ancient (c. 500 BCE - 500 CE)

- Height varied by region: Indus Valley tall (176/166 cm), Egypt (167/157), Greece (166/154), Rome (169/158). `[1]`
- Rickets was widespread in the Roman Empire (autopsy studies; "English Disease" later). `[5]`
- Scurvy described by Hippocrates; Pliny noted sea kale as prevention. `[4]`
- Urban populations shorter than rural; disease density high. `[1]`
- Protein quality: Mediterranean diets mixed cereals, legumes, olive oil, some fish/meat; elites ate more meat. `[1]`
- Food safety: ergotism possible in rye-growing regions; limited evidence. `[22]`

### Medieval (c. 500-1450 CE)

- European height roughly stable at post-Neolithic lows; no significant change until early modern. `[1]`
- Famine was recurrent (weather, war, transport); malnutrition and deficiency diseases endemic in bad years. `[12]`, `[13]`
- Scurvy common in late winter in Europe before potatoes; largely resolved by 1800 in Scotland with potato introduction. `[4]`
- Rickets present in cloudy cities. `[5]`
- Pellagra absent in Europe until maize arrived (post-1492). `[6]`
- Ergotism epidemics in rye-growing regions (France, Germany, Russia). `[22]`
- Alcohol: beer as a staple calorie and safe drink; wine in the Mediterranean. `[24]`

### Early modern (c. 1450-1800)

- Height cycles: increases and decreases; no net change until mid-19th c. `[1]`
- Scurvy killed an estimated 2 million sailors (1500-1800); 50% assumed lost on major voyages. `[4]`
- Pellagra emerged in Spain (1735) and Italy with maize consumption without nixtamalization. `[6]`
- Potato introduction raised vitamin C and caloric availability in Europe. `[4]`
- Class height gaps widened with commercialisation. `[1]`
- Nutrition transition: some cities (Amsterdam, London) in early stage 3 (more animal foods, sugar). `[19]`

### Modern (c. 1900-present)

- Industrialisation dip then recovery: +10 cm in 150 years in industrialised countries. `[1]`
- Pellagra epidemic in US South (1906-1940): 3 million cases, 100,000 deaths; eliminated by fortification. `[6]`
- Rickets nearly eliminated in US by 1945, re-emerging in some populations since 2003. `[5]`
- Global undernutrition fell but persists: 644.6 million (2025). `[3]`
- Double burden (under + overnutrition) emerged. `[3]`, `[19]`
- Height divergence between rich and poor countries widened during globalisation, then technology/trade reduced local food effects. `[1]`
- Nutrition transition stages 3-5 in many countries; obesity epidemic. `[19]`

## 13. Regional gamut

### Africa

- **Sahel/Horn:** cereal- and milk-based diets; micronutrient deficiency common; rickets and pellagra in maize-dependent areas. `[3]`, `[5]`, `[6]`
- **West Africa (Ghana coast):** kwashiorkor named here; weaning onto carbohydrate-heavy foods. `[3]`
- **Southern Africa:** pellagra studied in South Africans; skeletal evidence (osteoporosis, dental caries) in pellagrins. `[6]`
- **North Africa/Middle East:** highest rickets rates worldwide despite sun, due to covering practices, low vitamin D in breastfed infants, cereal diets. `[5]`
- **Pastoralists:** the African Union has estimated about 268 million pastoralists in Africa (over a quarter of the continent's population); food insecurity is concentrated in conflict zones. `[3]`, `[29]`
- **Nutrition transition:** stages 2-4; double burden rising in cities. `[19]`

### The Americas

- **Mesoamerica:** maize-based; nixtamalization prevented pellagra. Combined with beans for complete protein. `[6]`
- **US South (early 1900s):** pellagra epidemic from degermed corn and poverty; eliminated by fortification. `[6]`
- **Indigenous North America:** Plains peoples among the tallest populations at the time; European-descent North Americans in the 18th-19th c. were also among the tallest in the world, and male slaves and convicts averaged 171 cm. `[1]`
- **Pacific Northwest:** salmon-rich coastal diets are often described as supporting dense, tall populations (general ethnography, not in the keyed sources).
- **Latin America:** double burden (under + overnutrition) now common; stunting persists in highlands (Guatemala 49.8% national, 82.2% in Totonicapan). `[1]`, `[3]`
- **Ergotism:** possible in rye-growing northern regions; Salem witch trials association (contested). `[22]`

### Asia

- **South Asia:** stunting still high; rickets from low-calcium cereal diets despite sun. `[5]`
- **East/Southeast Asia:** rice-based; beriberi from polished rice historically; height increased rapidly with diet improvement (Japan, Korea). `[1]`, `[7]`
- **China:** pellagra in corn-dependent regions; height gains with economic growth. `[1]`, `[6]`
- **Middle East:** highest rickets rates. `[5]`
- **Religious dietary laws:** Hindu vegetarianism affects protein quality and B12; Islamic halal affects meat handling. `[26]`

### Europe

- **Northern Europe:** rickets in cloudy/industrial cities; scurvy before potatoes; height fell then rose. `[1]`, `[4]`, `[5]`
- **Mediterranean:** more diverse diet (olive oil, legumes, fish); at or above later medieval/early-modern European height means in the table (§5.2). `[1]`
- **Eastern Europe:** pellagra in maize regions; ergotism in rye regions. `[6]`, `[22]`
- **Alcohol:** beer as staple calorie and safe drink in the north; wine in the south. `[24]`

### Oceania

- **Australia:** Aboriginal Australians were foragers; the forager diet row in §3.4 applies. Rickets in southern (cloudy) regions is a plausible latitude/skin-colour inference from `[5]`, not a documented figure here.
- **Pacific Islands:** fishing-, taro- and coconut-based diets; modern overnutrition follows the nutrition transition (§10). `[19]` (details not in the keyed sources)
- **New Zealand:** Maori; claims that Maori were among the tallest populations historically are general and are not documented in the keyed sources.

## 14. What matters for a simulation

### 14.1 Mechanisms worth modeling

1. **Calorie balance with BMR x PAL.** Track energy in (diet) vs. out (BMR by mass/age/sex + activity). Below-survival intake causes weight loss, then organ failure. `[2]`
2. **Protein quantity and quality.** Track grams protein and a quality score (essential amino acid completeness). Low protein in pregnancy/childhood reduces growth; high protein (with fat) supports tallness. `[1]`
3. **Critical windows.** Undernutrition in gestation and ages 0-2 causes permanent stunting and cognitive loss; after age 2, catch-up growth is partial. `[3]`
4. **Micronutrient deficiency as disease triggers.** Map diet diversity to deficiency risk: no fresh produce -> scurvy after ~1 month; low sun + low vitamin D intake -> rickets; maize without nixtamalization -> pellagra; polished rice -> beriberi; inland soils -> iodine deficiency. `[3]`, `[4]`, `[5]`, `[6]`, `[7]`
5. **Stature as a slow, cumulative indicator.** Population mean height = genetic baseline + nutrition/disease modifier + climate body-plan, shifting over generations. Use as a proxy for living standards. `[1]`, `[23]`
6. **Urban/rural and class gradients.** Cities shorter (disease, food supply) until modern sanitation; elites taller. `[1]`
7. **Immune competence.** Undernutrition multiplies infection mortality; model as a modifier on disease severity. `[3]`
8. **Food insecurity/access.** Distinguish availability vs. access (price, conflict, transport). Famine is an access collapse, not just crop failure. `[11]`, `[12]`, `[13]`
9. **Seasonality.** Winter vitamin C shortage -> scurvy; monsoon -> food price spikes; hungry season before harvest. `[4]`, `[12]`, `[13]`, `[20]`
10. **Double burden transition.** At a development threshold, undernutrition and overnutrition coexist. `[3]`, `[19]`
11. **Food processing and preservation.** Nixtamalization prevents pellagra; polishing rice causes beriberi; drying/salting/smoking/fermentation convert gluts to year-round food and reduce famine. `[6]`, `[7]`, `[20]`
12. **Infant feeding.** Breastfeeding duration and weaning age track maternal work and affect infection and growth. `[21]`
13. **Alcohol and stimulants.** Alcohol as calorie source and safer drink; stimulants as labour/appetite modifiers. `[24]`
14. **Food safety.** Ergotism, aflatoxin, spoilage as storage-quality variables. `[22]`, `[28]`
15. **Climate body-plan.** Bergmann's/Allen's rules set a stocky-vs-slender prior by latitude. `[23]`
16. **Religious/cultural dietary laws.** Kosher, halal, vegetarianism, fasting alter protein sources and seasonal intake. `[26]`

### 14.2 What to simplify

- Model individuals by age/sex/mass and a diet quality vector (calories, protein quality, micronutrient diversity) rather than exact foods.
- Model stature at population level (mean + variance) with a generational lag, not per-individual growth curves.
- Model deficiency diseases as threshold conditions: "~1 month without a vitamin C source" -> scurvy probability; "low sun + low D intake in child" -> rickets.
- Model famine as an access shock with mortality/migration outputs, not full agricultural accounting.
- Use a small set of diet types (forager, cereal farmer, pastoralist, urban poor, elite) with preset macro/micro profiles.
- Model preservation as a binary capability per settlement (has salt, fuel, containers, knowledge) rather than full accounting.
- Model infant feeding as a maternal-capacity variable with a weaning-age parameter.
- Model alcohol as a calorie source with a social-status dimension.

### 14.3 What to ignore

- Exact vitamin RDAs and biochemical pathways beyond the deficiency-disease links above.
- Individual gut microbiome, absorption genetics.
- Modern obesity epidemiology unless the scenario reaches that era.
- Precise height heritability math; use a population baseline + modifier.
- Caloric content of every food; use staples + diversity index.
- Individual cooking/preservation techniques; use capability flags.

### 14.4 Concrete numbers / priors

- BMR: ~1,500 kcal/day mean; range 1,027-2,499. `[2]`
- TEE: sedentary 1.2-1.4x BMR; active 1.5-1.7x; heavy 1.8-2.2x. `[2]`
- Energy density: carb/protein 4 kcal/g, fat 9 kcal/g, alcohol 7 kcal/g. `[2]`, `[24]`
- Protein minimum: 0.8 g/kg/day adult; 1.0-1.6 for growth/pregnancy/labour. `[1]`
- Undernourished: 644.6 million (7.8%) in 2025. `[3]`
- Micronutrient undernutrition: half of children under 5; two-thirds of women of reproductive age. `[3]`
- Iodine: 10-15 IQ points lost; 16% world mild goitre. `[3]`
- Stunting window: first 1,000 days; irreversible after age 2. `[3]`
- Height: Palaeolithic 183/172 cm; Indus 176/166; Egypt 167/157; Greece 166/154; Rome 169/158; England 18th c. 165; modern +10 cm over 150 years. `[1]`
- Class gap: up to 22 cm (early-19th-c. England). `[1]`
- Urban penalty: ~2.5 cm (Dutch, 1847). `[1]`
- Scurvy: 10 mg/day vitamin C prevents; symptoms after ~1 month; 50% sailors lost on major voyages; 2 million sailors 1500-1800. `[4]`
- Rickets: 80-90% of children in 19th-c. industrial cities (Boston autopsy studies; Leiden attribution disputed); ~50% in Britain; ~90% in Vienna/Dresden/Berlin around 1900; begins 3-18 months. `[5]`
- Pellagra: US 1906-1940, 3 million cases / 100,000 deaths; maize without nixtamalization is the cause. `[6]`
- Beriberi: polished rice removes thiamine. `[7]`
- FAO: undernutrition costs ~10% of GDP. `[3]`
- Alcohol: ~500 kcal/person/day in Britain (18th-19th c.). `[24]`
- Ergotism: first documented epidemic 944-945 CE, France, ~10,000 dead. `[22]`
- Breastfeeding: complete weaning usually 24-30 months pre-industrial; solids at 4-6 months. `[21]`
- Climate: stockier/shorter-limbed in cold; slender/longer-limbed in heat. `[23]`

### 14.5 Evidence caveat

Most historical stature figures are skeletal or military-recruit means with sampling bias (skeletons under-represent the poor and infants; recruits exclude the unfit; burial samples skew by site). Modern prevalence figures are not automatically applicable to pre-industrial populations. PAL bands, activity costs, macro-mix shares, staple kcal/kg and preservation durations are the author's estimates or roundings, marked as such. Items without a bracketed citation are general mechanisms or estimates and are not individually sourced. Treat all figures as priors and ranges, not point estimates.

## 15. Suggested finer sub-categories

This subject spans calories, macronutrients, micronutrients, deficiency diseases, growth, stature, food insecurity, famine, processing, preservation, infant feeding, alcohol, and the nutrition transition across all eras and continents; it is too broad for one paper. Suggested splits for future notes:

- `caloric-needs-and-energy-balance.md` — BMR, TEE, PAL, starvation physiology, activity costs.
- `macronutrients-and-diet-composition.md` — protein quality, fat, carbohydrates, alcohol, by subsistence type.
- `micronutrient-deficiencies.md` — scurvy, rickets, pellagra, beriberi, iron, iodine, vitamin A, zinc, processing effects.
- `growth-and-stature.md` — growth trajectory, skeletal evidence, secular trend, genetics vs. environment, climate body-plan.
- `food-insecurity-and-famine.md` — access, entitlement, famine mortality, seasonality, relief.
- `food-processing-and-preservation.md` — nixtamalization, fermentation, drying, salting, smoking, food safety, toxins.
- `infant-feeding-and-weaning.md` — breastfeeding, complementary foods, weaning age.
- `nutrition-and-social-stratification.md` — class, urban/rural, wealth, height as living-standard proxy, religious dietary laws.
- `nutrition-transition.md` — Popkin's stages, double burden, modern obesity.

Each of these could carry its own source list and numbers.