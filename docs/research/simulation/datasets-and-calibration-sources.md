# Datasets and calibration — annotated sources

Companion to `datasets-and-calibration.md`. The numbered entries `[1]`-`[44]`
match the tags used inline in the note. Each entry gives what the source supports,
where it can be found, and any reliability caveat.

- **[1] Klein Goldewijk, C. G. M., Beusen, A., Doelman, J. & Stehfest, E. (2017, updated 2024). "Anthropogenic land-use estimates for the Holocene — HYDE 3.2/3.3." *Earth Syst. Sci. Data*, 9, 927–953.**
  Supports: HYDE 3.3 gridded population and land use, 10,000 BCE–2023 CE, 5 arcmin (~85 km²), baseline/lower/upper scenarios; cropland, pasture (irrigated/rainfed rice and non-rice, converted/non-converted rangeland), urban/rural population, population density, built-up area; CC-BY-4.0.
  https://doi.org/10.5194/essd-9-927-2017 · https://doi.org/10.24416/UU01-94FNH0
  Caveat: HYDE is an internally consistent *model output*, not a census; pre-1 CE figures are highly uncertain; land use is derived from population + suitability, so calibrating to it is partly circular.

- **[2] HYDE portal (Utrecht University / PBL).**
  Supports: interactive visualization and download of HYDE 3.3 indicators within current national borders; time-series and global maps.
  https://hyde-portal.geo.uu.nl/
  Caveat: uses current (modern) borders for historical series.

- **[3] Seshat: Global History Databank (François, P. et al. 2016; Turchin, P. et al. 2015).**
  Supports: ~800 polities, 10,000 BCE–1950 CE; ~80,000 coded values across social scale, hierarchical complexity, professions, bureaucracy, law, specialized buildings, transport, information, warfare, religion, institutions, well-being, economy; Polaris 2025 release = 57,338 records / 625 polities / 172 variables; CC-BY-4.0; REST API + Python packages.
  https://seshat-db.com/ · https://seshat-global-history-databank.github.io/seshat/
  Caveat: coded by experts from available sources; coverage biased toward state-level societies with written records; not population counts.

- **[4] McEvedy, C. & Jones, R. (1978). *Atlas of World Population History*.**
  Supports: regional population curves 400 BC–AD 2000 by modern (1975) country boundaries; five continental sections; rounded figures.
  https://dmo.econ.msu.ru/Teaching/Histpop/Reading/Atlas%20of%20World%20Pop%20History%20McEvedy&Jones.pdf
  Caveat: author describes the curves as a "null hypothesis"; early figures are hypothetical; heavy rounding; 1975 borders imposed on the past.

- **[5] Maddison, A. (2007/2008); CLIO Infra improvements; Gapminder population v7.**
  Supports: national GDP and population series 1–2000 CE; Gapminder uses Maddison improved by CLIO Infra; Africa improved by Frankema & Jerven (1850–1960); Latin America by Abad & Van Zanden (1500–1940).
  https://www.gapminder.org/data/documentation/gd003/
  Caveat: Maddison figures are reconstructions; not independent of other historical estimates; breaks at source splices.

- **[6] United Nations, Department of Economic and Social Affairs, Population Division. *World Population Prospects 2024*; *World Urbanization Prospects 2018*.**
  Supports: annual population estimates/projections 1950–2100 (medium variant); urban/rural population and ~1,900 agglomerations ≥300,000 for 1950–2050; 233 countries/areas; urban thresholds 200–50,000 by country.
  https://population.un.org/wup/
  Caveat: authoritative post-1950 only; urban definitions vary by country and over time; projections are scenarios, not predictions.

- **[7] Chandler, T. (1987). *Four Thousand Years of Urban Growth: A Historical Census*.**
  Supports: city-level population estimates 2250 BC–1975 AD; thresholds ≥20,000 (≥40,000 Asian cities post-800, ≥40,000 all post-1850); methods from censuses, tax records, bread sales, bath counts, wall-area density factors.
  (Book; no single URL; cited via Reba et al. 2016.)
  Caveat: temporally and spatially sparse; 600+ of 1,741 cities have a single value; gaps of hundreds–thousands of years; South Asia, Africa, the Americas underrepresented.

- **[8] Modelski, G. *World Cities: -3000 to 2000*.**
  Supports: city-level populations 3500 BC–AD 2000; thresholds by era (≥10,000 ancient, ≥100,000 classical, ≥1,000,000 modern); rank-order/Zipf principles; archaeological + census sources.
  (Book; cited via Reba et al. 2016.)
  Caveat: modern (AD 2000) uses UN city-proper (not agglomeration) data; extends Chandler with inferred values.

- **[9] Bairoch, P. (1988). *Cities and Economic Development*.**
  Supports: national urban population shares 1800–1970; used by Acemoglu et al. (2002) and others for long-run urbanization.
  (Book.)
  Caveat: definitional inconsistencies across countries and periods.

- **[10] Reba, M., Reitsma, F. & Seto, K. C. (2016). "Spatializing 6,000 years of global urbanization from 3700 BC to AD 2000." *Scientific Data*.**
  Supports: geocoded, harmonized Chandler+Modelski dataset; 1,599 cities; reliability ranking for geographic uncertainty; spatially explicit archive.
  https://pmc.ncbi.nlm.nih.gov/articles/PMC4896125/
  Caveat: spatial rendering only — no new population estimates; inherits Chandler/Modelski sparsity and bias; UN WUP data not included.

- **[11] PAGES 2k Consortium (2017). "A global multiproxy database for temperature reconstructions of the Common Era." *Scientific Data*, 4, 170088.**
  Supports: 692 temperature-sensitive proxy records from 648 locations, all continental regions and major ocean basins; trees, ice, sediment, corals, speleothems, documentary; lengths 50–2000 yr (median 547); resolution biweekly–centennial; nearly half correlate with HadCRUT4.2 (1850–2014).
  https://www.nature.com/articles/sdata201788 · https://www.ncei.noaa.gov/access/metadata/landing-page/bin/iso?id=noaa-recon-21171
  Caveat: NH continents and tree rings overrepresented; early centuries uncertain; coral δ¹⁸O may reflect non-temperature influences; composite weights abundant records/regions.

- **[12] NOAA / World Data Service for Paleoclimatology.**
  Supports: >10,000 datasets from tree rings, ice cores, corals, ocean/lake sediments, speleothems; search and download; JSON API.
  https://www.ncei.noaa.gov/access/paleo-search/
  Caveat: heterogeneous formats and quality; requires screening and metadata review.

- **[13] PMIP — Paleoclimate Modelling Intercomparison Project.**
  Supports: GCM simulations for LGM, mid-Holocene, last millennium, mid-Pliocene, etc.; boundary conditions and proxy–model comparison.
  https://pastglobalchanges.org/science/wg/2k-network/databases (external databases list)
  Caveat: model output, not observation; resolution coarse relative to regional targets.

- **[14] Neotoma Paleoecology Database.**
  Supports: global pollen, macrofossil, megafossil, and other paleoecological data; community-curated.
  https://www.neotomadb.org/
  Caveat: vegetation/community proxies, not direct temperature; spatial/temporal coverage uneven.

- **[15] Fick, S. E. & Hijmans, R. J. (2017). "WorldClim 2: new 1-km spatial resolution climate surfaces for global land areas." *International Journal of Climatology*.**
  Supports: global 1 km climate baseline 1970–2000; 19 bioclimatic variables; tmin/tmax/tavg/prec/srad/wind/vapr/elev.
  https://www.worldclim.org/
  Caveat: modern baseline only (1970–2000); not historical.

- **[16] MODIS land cover (Friedl, M. A. et al.); EarthEnv consensus land cover (Tuanmu, M.-N. & Jetz, W. 2014).**
  Supports: MODIS MCD12Q1 500 m 17-class IGBP land cover 2001–present; EarthEnv 1 km consensus of multiple sources.
  https://www.earthdata.nasa.gov/ · https://www.earthenv.org/
  Caveat: modern only; classification schemes differ; not historical.

- **[17] Fischer, S. et al. (2022). "The biome inventory — standardizing global biogeographical land units." *Global Ecology and Biogeography*.**
  Supports: 31 global biome/land-cover maps harmonized at 10 km (Mollweide); shows classification uncertainty across schemes.
  https://onlinelibrary.wiley.com/doi/full/10.1111/geb.13784 · https://datadryad.org/dataset/doi:10.5061/dryad.hqbzkh1jm
  Caveat: present-day only; schemes disagree substantially (biome transitions vary 16.5–32.1% under RCP8.5).

- **[18] Olson, D. M. et al. (2001). "Terrestrial Ecoregions of the World: A New Map of Life on Earth." *BioScience*.**
  Supports: 867 terrestrial ecoregions in 14 biomes; widely used baseline for climate–vegetation mapping.
  https://www.worldwildlife.org/publications/terrestrial-ecoregions-of-the-world
  Caveat: present-day only; based on potential natural vegetation.

- **[19] XRONOS (Roe, J. et al. 2025). "XRONOS: An Open Data Infrastructure for Archaeological Chronology." *Journal of Computer Applications in Archaeology*.**
  Supports: >350,000 radiocarbon dates, >75,000 sites, global, any period; FAIR open access; JSON API + CSV/JSON exports; R package; continuous ingestion and curation.
  https://xronos.ch/ · https://doi.org/10.5334/jcaa.191 · https://zenodo.org/records/14850157
  Caveat: aggregates diverse sources; location precision varies; coverage biased toward well-studied regions.

- **[20] Bird, D. et al. (2022). "p3k14c, a synthetic global database of archaeological radiocarbon dates." *Scientific Data*.**
  Supports: 180,070 cleaned archaeological radiocarbon ages from 39 sources; standardized sample-selection criteria; locational accuracy 0–3; scrubbed/deleted data with reasons; archived on tDAR.
  https://www.nature.com/articles/s41597-022-01118-7
  Caveat: archaeological (not geological/paleoecological) dates only; locational accuracy mostly 1–2; sensitive site locations restricted; radiocarbon is a proxy for population, not a census.

- **[21] Schmid, C., Seidensticker, C. M. & Hinz, M. (2019). "c14bazAAR: An R package for downloading and preparing C14 data from different source databases."**
  Supports: index of openly published radiocarbon databases; common interface; global coverage; ~118,000 dates with unique lab IDs.
  (R package; cited via XRONOS paper.)
  Caveat: only fully open/machine-accessible sources; no mirroring.

- **[22] Bronk Ramsey, C. et al. (2019). IntChron.**
  Supports: JSON-based web interface for chronometric data; IntChron specification.
  (Cited via XRONOS paper.)
  Caveat: in practice only Oxford Radiocarbon Lab data; ~12,000 dates.

- **[23] SEDAC — NASA Socioeconomic Data and Applications Center.**
  Supports: gridded population of the world (GPW), land cover, hazards, and socioeconomic data; global grids.
  https://sedac.ciesin.columbia.edu/
  Caveat: modern era; derived from censuses and models.

- **[24] Grimm, V. & Railsback, S. F. (2005). "Pattern-Oriented Modeling of Agent-Based Complex Systems: Lessons from Ecology." *Science*, 309, 1313.**
  Supports: POM as multi-criteria design, selection, and calibration using multiple patterns at different scales/levels; patterns as filters.
  https://www.science.org/doi/10.1126/science.1116681
  Caveat: ecological focus; ABM-specific guidance.

- **[25] Grimm, V. et al. (2010/2012). "Pattern-oriented modelling: a 'multi-scope' for predictive systems ecology." *Phil. Trans. R. Soc. B*.**
  Supports: POM protocol steps; strong vs. weak patterns; calibration against multiple patterns; model complexity 10–20 parameters typical.
  https://pmc.ncbi.nlm.nih.gov/articles/PMC3223804/
  Caveat: ecology-focused; generalization to social simulation requires care.

- **[26] JASSS (2014). "Facilitating Parameter Estimation and Sensitivity Analysis of Agent-Based Models." *Journal of Artificial Societies and Social Simulation*, 17(3).**
  Supports: parameter estimation and calibration strategies; best-fit vs. categorical calibration; inverse modeling / Monte Carlo filtering; POM; fitting criteria at multiple levels; equifinality discussion.
  https://www.jasss.org/17/3/11.html
  Caveat: methodological review; examples are smaller-scale ABMs.

- **[27] JASSS (2022). "Calibrating Agent-Based Models Using Uncertainty Quantification Methods." *JASSS*, 25(2).**
  Supports: history matching and Approximate Bayesian Computation (ABC) for ABM calibration; posterior distributions; efficiency on slow models.
  https://www.jasss.org/25/2/1.html
  Caveat: demonstrated on three example models; scalability to very large ABMs unproven.

- **[28] JASSS (2020). "Sensitivity Analysis of Agent-Based Models." *JASSS*, 23(1).**
  Supports: roadmap for choosing SA methods by model purpose; Morris screening (elementary effects); variance-based (Sobol) methods; handling temporal/spatial outputs and non-normal distributions.
  https://jasss.soc.surrey.ac.uk/23/1/6/6.pdf
  Caveat: methodological review; no single method fits all ABMs.

- **[29] JASSS (2015). "Which Sensitivity Analysis Method Should I Use for My Agent-Based Model?" *JASSS*, 19(1).**
  Supports: comparison of OFAT, regression-based, and Sobol methods on an ABM; OFAT recommended as starting point; Sobol inflated by outliers/non-normal output; regression needs high R².
  https://jasss.soc.surrey.ac.uk/19/1/5.html
  Caveat: single case study; results may not generalize to all ABMs.

- **[30] Ligmann-Zielinska, A. et al. (2024). "Addressing equifinality in agent-based modeling: a sequential parameter space search method based on sensitivity analysis." *International Journal of Geographical Information Science*.**
  Supports: equifinality definition and mitigation; sequential calibration against diverse outcomes; held-out test accuracy to avoid overfitting; reduced computational intensity.
  https://www.tandfonline.com/doi/full/10.1080/13658816.2024.2331536
  Caveat: demonstrated on indoor pedestrian movement; generalization to large historical ABMs unproven.

- **[31] Frankema, E. & Jerven, M. (2014). "Writing history backwards or sideways? Towards a consensus on African population, 1850–2010." *Economic History Review*.**
  Supports: African population estimates 1850–1960 used by Gapminder; critique of colonial-era data.
  (Cited via Our World in Data population sources.)
  Caveat: estimates still uncertain; colonial censuses undercounted.

- **[32] Abad, L. A. & Van Zanden, J. L. (2014). Latin American population/GDP estimates 1500–1940.**
  Supports: Latin American historical population used by Gapminder.
  (Cited via Our World in Data population sources.)
  Caveat: estimates from limited sources; pre-contact figures contested.

- **[33] Acemoglu, D., Johnson, S. & Robinson, J. A. (2002). "Reversal of Fortune: Geography and Institutions in the Making of the Modern World Income Distribution." *Quarterly Journal of Economics*.**
  Supports: context on urbanization and institutional reversal; uses Bairoch urbanization data.
  https://doi.org/10.1162/003355302320935025
  Caveat: economics paper, not a dataset; urban figures inherited from Bairoch.

- **[34] Bairoch, P. (1988). *Cities and Economic Development: From the Dawn of History to the Present*.**
  Supports: urban population shares 1800–1970 by region; city counts.
  Same work as `[9]`; kept separately where the pre-1800 urban history is meant.
  (Book.)
  Caveat: definitional inconsistencies; pre-1800 sparse.

- **[35] Morice, C. P. et al. (2012). "Quantifying uncertainties in global and regional temperature change using an ensemble of observational estimates: the HadCRUT4 data set." *Journal of Geophysical Research*.**
  Supports: instrumental global/regional temperature record 1850–present; calibration anchor for proxies.
  https://doi.org/10.1029/2011JD017187
  Caveat: spatial coverage gaps (polar, ocean); urban heat-island biases in some series.

- **[36] Our World in Data — population sources and methodology.**
  Supports: splicing methodology (HYDE pre-1800, Gapminder 1800–1949, UN 1950+); source citations per country-year.
  https://ourworldindata.org/population-sources
  Caveat: breaks at splice points due to methodological differences; not a single consistent series.

- **[37] Correlates of War Project (COW).**
  Supports: interstate and intrastate war data, alliances, national capabilities, 1816–present; standard modern conflict dataset.
  https://correlatesofwar.org/
  Caveat: modern era only (post-1816); no pre-modern global conflict data; war definitions vary.

- **[38] SlaveVoyages — Trans-Atlantic Slave Trade Database.**
  Supports: 36,000+ documented voyages, 1514–1866; embarkation/disembarkation ports, mortality, tonnage; African names database.
  https://www.slavevoyages.org/
  Caveat: Atlantic trade only; other slave systems (Islamic, Indian Ocean, Roman) poorly quantified; survivorship and under-recording bias.

- **[39] D-PLACE — Database of Places, Languages, Culture and Environment.**
  Supports: cultural, linguistic, and environmental data for ~1,400 societies; ethnographic traits; language families.
  https://d-place.org/
  Caveat: ethnographic present (mostly 19th–20th c.); not historical distributions; use as plausibility only.

- **[40] Ethnologue.**
  Supports: catalog of world languages and language families; geographic distribution; speaker counts.
  https://www.ethnologue.com/
  Caveat: modern distribution, not historical; language boundaries and counts are estimates.

- **[41] EM-DAT — International Disaster Database (CRED).**
  Supports: natural and technological disasters worldwide, 1900–present; deaths, affected, damage.
  https://www.emdat.be/
  Caveat: modern era only; reporting bias and threshold effects; historical disasters not covered.

- **[42] Human Mortality Database (HMD).**
  Supports: high-quality death rates and life tables by age and sex, 1750s–present; mainly Europe/North America originally, now global.
  https://www.mortality.org/
  Caveat: modern, high-quality registration required; not available for most of the world before 1950.

- **[43] Human Fertility Database (HFD).**
  Supports: high-quality fertility rates by age, 1900s–present.
  https://www.humanfertility.org/
  Caveat: modern, registration-based; limited historical and geographic coverage.

- **[44] World Bank — World Development Indicators (WDI).**
  Supports: modern socioeconomic indicators (GDP, urbanization, health, education) 1960–present; cross-country comparable.
  https://databank.worldbank.org/source/world-development-indicators
  Caveat: modern only; definitions and coverage vary; reconstructions for early years.