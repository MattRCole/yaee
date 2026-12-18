# 15. Cave systems

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

Oracle-channel research: what makes a cave-forming process possible, how
procedural systems generate cave-like fields, which yaee cues are legitimate
evidence, and which classes and evidence names a cave-potential layer could
report.
It is **not** a cave map, not a specification of a layer, and not evidence
that a yaee world contains a cave.
Units are km and My; all directions are unit vectors on the sphere.

## 1. What they are and their components

### Definitions

- **Cave**: a natural underground void, conventionally large enough for human
  entry (a few decimetres across). The term covers the passage and everything
  connected to it ([Wikipedia, Cave](https://en.wikipedia.org/wiki/Cave)).
- **Cave system**: connected passages, chambers, and shafts that share a
  drainage network or a tectonic structure. Length is the sum of surveyed
  passage, not the distance between endpoints.
- **Karst**: terrain and subsurface drainage in soluble rock, with sinkholes,
  sinking streams, springs, and caves
  ([Wikipedia, Karst](https://en.wikipedia.org/wiki/Karst)).
- **Speleogenesis**: the origin and development of cave passages
  ([Wikipedia, Speleogenesis](https://en.wikipedia.org/wiki/Speleogenesis)).
- **Epigenic** (hypergene): dissolution by meteoric water whose
  aggressiveness comes from near-surface CO2, mostly soil CO2.
- **Hypogene**: dissolution by water rising from depth, whose aggressiveness
  comes from deep CO2, H2S oxidation, mixing, or heat
  ([Klimchouk, 2007](http://publicfiles.dep.state.fl.us/FGS/FGS_Publications/FGS%20Library%20Documents/KlimchoukHypogeneSpeleogenesis2007.pdf)).
- **Vadose / phreatic / epiphreatic**: above the water table (air-filled,
  downward flow), below it (water-filled), and at it (periodically flooded).
- **Base level**: the lowest level to which a cave's water can drain, usually a
  valley floor or a spring. It controls horizontal cave levels.
- **Conduit, recharge, discharge, ponor, resurgence**: the pipe, where water
  enters, where it leaves, the sink, and the spring.
- **Cave potential**: an inferred 0–1 favourability for a cave-forming process
  at a point and depth. It is not a cave, not a passage, and not an entrance.

### Scales

Values are measured examples, not hard limits.

| Element | Horizontal extent | Vertical extent | Source |
|---|---|---|---|
| Entrance | 0.3–10 m across | — | typical walk-in or crawl entry |
| Passage | 1–30 m across; 10 m–100 km along | 1–30 m | one passage; a whole system is far longer |
| Chamber / room | 10–500 m across | 10–200 m high | Sarawak Chamber, 600 × 435 m, up to 115 m high |
| Shaft / pit | 1–50 m across | 10–500 m deep | Veryovkina has a 155 m pit |
| Cave level | a gallery at a paleo-water table | levels tens to a few hundred m apart | Mammoth has five levels |
| Speleothem | cm–m across | cm–10 m | [Wikipedia, Speleothem](https://en.wikipedia.org/wiki/Speleothem) |
| Cave system | up to ~686 km of passage | up to ~2.2 km deep | [NPS, Mammoth](https://www.nps.gov/maca/learn/management/statistics.htm); [deepest caves](https://en.wikipedia.org/wiki/List_of_deepest_caves) |
| Lava tube | 1–30 m across; up to 65.5 km along | roof 1–20 m below the surface | [Kazumura](https://caves.org/wp-content/uploads/Publications/JCKS/v59/V59N2-Allred.pdf) |
| Sea cave | 5 m–1.54 km along | 1–30 m high; sea level ± | [NCKRI](https://nckri.org/about-caves/types) |
| Tectonic fissure | 10 m–km along | 0.1–10 m wide; 10s–100s m high | fault and joint caves |

The deepest known caves reach about 2.2 km below their highest entrance
(Krubera and Veryovkina in the Arabika Massif; the figures move with each
survey) and the longest is Mammoth Cave at about 686 km
([NPS](https://www.nps.gov/maca/learn/management/statistics.htm);
[deepest caves](https://en.wikipedia.org/wiki/List_of_deepest_caves)).
Those are the largest known, not the limits of the process: known caves are
biased toward what erosion has exposed and cavers have explored.

### What a cave-potential layer must produce

Unlike a height layer, it produces **records, not a field**:

1. A per-class 0–1 potential at a point and depth, for the classes of §6.
2. Exactly zero where the host or setting makes the class impossible.
3. A depth profile: the same point can be favourable at one depth and not at
   another.
4. Stable evidence names saying why, so a client can match on them.
5. Region queries as derived connected components above a threshold, never
   stored cave outlines.

It never produces a passage, a chamber, an entrance, or a cave map.

## 2. Cave types

| Type | Host rock | Structural requirements | Water and climate | Depth below surface | Typical geometry and size | Pre-erosion? |
|---|---|---|---|---|---|---|
| Solution (karst) | limestone, dolomite, chalk, marble, gypsum, anhydrite, halite | bedding, joints, faults, fold hinges, contacts, unconformities; integrated openings | meteoric water with CO2; moderate–high rainfall helps; allogenic streams can feed arid karst | 0–1.5 km, most < 300 m; hypogene deeper | branchwork, maze, anastomotic, ramiform; 1–30 m passages; 10s–100s km systems | **partly**: the void can form before exposure, but it needs surface drainage and base level; the entrance is post-erosion |
| Hypogene | carbonate and evaporite; rarely silicate | deep faults and fracture networks, fold hinges, confining beds; ascending fluids | deep groundwater, H2S/CO2, mixing with oxygenated water; independent of surface climate | 0.2–3 km | network and ramiform mazes, spongework, large rooms, rising shafts | **yes**: entirely subsurface; exposure comes later |
| Lava tube | basalt (pāhoehoe), occasionally andesite | inside a lava flow, downslope of a vent; sustained effusion; channel roofing or inflation | none; later water may modify it | 0–0.2 km | master tube with branches, skylights, lava falls; 1–30 m across; up to 65.5 km | **yes**: formed during an eruption |
| Sea / littoral | any rock: basalt, granite, limestone, chalk, sandstone | sea cliff, faults, joints, bedding, dikes, soft interbeds | waves, tides, storms, abrasion; lakes too | sea level ±, submerged to ~100 m, relict up to ~100 m above | horizontal tunnel at the water line; 1–30 m high; 5 m–1.54 km long; blowholes, arches, stacks | **no**: needs a coastline and cliff produced by erosion |
| Tectonic / fissure | any competent rock: granite, sandstone, metamorphic, carbonate | faults, joints, dilational jogs, fold hinges, shear zones | water optional; it widens and deposits minerals | 0–5 km | planar, rectilinear, en echelon; 0.1–10 m wide; 10s–100s m high; 10s m–km long | **yes**: can form at depth before exposure |
| Glacier (minor) | ice | crevasses, moulins, glacier hydrology | meltwater, geothermal heat | 0–0.1 km in ice | tubular, meandering, vertical moulins | **no**: needs a glacier and climate |
| Sandstone (minor) | quartz-rich sandstone and quartzite | joints, bedding, case-hardened surfaces | weathering, arenization, salt, water | shallow, 0–0.1 km | tafoni, shelters, joint-guided tunnels | **mostly no**: needs exposure and weathering |
| Talus (minor) | any rock in a boulder pile | accumulation of blocks at a cliff | mass wasting; no dissolution needed | 0–0.05 km | interstitial passages between boulders | **no**: needs a cliff and mass wasting |

### 2.1 Solution (karst) caves

**Host rock.**
Carbonate and evaporite rocks dominate: limestone, dolomite, chalk, marble,
gypsum, anhydrite, and halite
([Wikipedia, Solutional cave](https://en.wikipedia.org/wiki/Solutional_cave)).
Dense, thinly bedded, highly fractured limestone is the classic host
([Wikipedia, Karst](https://en.wikipedia.org/wiki/Karst)).
Chalk is porous rather than fracture-concentrated, so its conduits are less
localized.
Quartz-rich sandstones can host solutional caves, but at far lower rates by
arenization (quartz cement dissolves, the freed grains are removed)
([Wray, 2017](https://www.sciencedirect.com/science/article/abs/pii/S0012825217300235)).

**Structural requirements.**
Bedding planes, joints, faults, fold hinges, unconformities, and contacts
between soluble and insoluble beds.
A cave requires an integrated network of openings connecting recharge to
discharge, not just a soluble rock
([Palmer, 1991](https://pubs.geoscienceworld.org/gsa/gsabulletin/article-abstract/103/1/1/182484/Origin-and-morphology-of-limestone-caves)).
The passage pattern follows the recharge:

- point recharge through sinkholes → branchwork (tributaries joining downstream);
- diffuse recharge or floodwater → network or maze;
- repeated bedding-parallel flooding → anastomotic;
- rising deep water → ramiform or spongework.

Palmer's sample of about 500 caves is ~57 % branchwork, ~17 % network,
~14 % rudimentary single passage, ~5 % ramiform/spongework, and ~3 %
anastomotic ([Palmer, 1991, via JCS](https://caves.org/wp-content/uploads/Publications/JCKS/v65/v65n3-Dom.pdf)).

**Water and climate.**
Meteoric water with CO2 from the atmosphere and soil.
Moderate to high rainfall and a relatively low water table favour development
([Wikipedia, Karst](https://en.wikipedia.org/wiki/Karst)).
Allogenic streams from insoluble catchments can drive caves in arid regions,
so rainfall is a rate factor, not a gate.

**Depth and geometry.**
From the epikarst (top few metres) to 1–2 km in confined aquifers.
Most passages sit within a few hundred metres of the surface and near base
level; as base level falls, horizontal levels stack. Passage size is
1–30 m; systems reach hundreds of kilometres.

**Time and rate.**
Traversable size takes about 10^4–10^5 yr
([Palmer, 1991](https://pubs.geoscienceworld.org/gsa/gsabulletin/article-abstract/103/1/1/182484/Origin-and-morphology-of-limestone-caves)).
Wall retreat peaks at about 0.1–1 mm/yr.
Surface denudation of carbonate terrains is typically 10–100 mm/kyr, i.e.
10–100 m/My
([Karst processes and time](https://repozytorium.amu.edu.pl/server/api/core/bitstreams/947802da-4d88-452e-8ca8-3db1396ab10c/content);
[NERC limestone dissolution](https://nora.nerc.ac.uk/id/eprint/503972/1/Dissolution%20rates%20in%20limestone%20v4.pdf)).

**Pre-erosion.**
Partly. The void can dissolve before the surface is eroded, but its location
depends on surface drainage, the water table, and base level. The entrance is
always post-erosion.

### 2.2 Hypogene caves

**Host rock.**
Carbonate and evaporite rocks, commonly a soluble unit between confining
beds; silicate hosts are rare.

**Structural requirements.**
Deep faults and fracture networks as ascending flow paths, fold hinges, and
fracture intersections. A source of aggressive fluid is needed: H2S from
hydrocarbons or sulfate reduction, deep CO2, magmatic volatiles, or mixing of
chemically different waters.

**Water and climate.**
Deep groundwater, not surface recharge. The surface climate can be arid while
hypogene caves form, as in the Guadalupe Mountains
([USGS, Carlsbad](https://www.usgs.gov/geology-and-ecology-of-national-parks/geology-carlsbad-caverns-national-park)).
Sulfuric-acid speleogenesis needs an oxygen source, often oxygenated meteoric
water meeting H2S near the water table
([Palmer & Palmer, 2000](https://caves.org/wp-content/uploads/Publications/JCKS/v62/v62n2-Palmer.pdf)).

**Depth and geometry.**
Hundreds of metres to about 3 km, often at a paleo-water table.
Typical patterns are network mazes, ramiform mazes, spongework, isolated
chambers, and rising shafts; branchwork is not expected
([Klimchouk, 2007](http://publicfiles.dep.state.fl.us/FGS/FGS_Publications/FGS%20Library%20Documents/KlimchoukHypogeneSpeleogenesis2007.pdf)).
Chambers and rooms can be very large (Carlsbad Cavern, Lechuguilla).

**Pre-erosion.**
Yes. Hypogene caves form entirely below ground and are exposed later by
canyon cutting or uplift.

### 2.3 Lava tubes

**Host rock.**
Basalt, especially pāhoehoe; occasionally andesite. The host is a lava flow,
not a stratum.

**Structural requirements.**
Inside an active flow field, downslope of a vent, with a sustained effusion
supply. Tubes form by roofing over a channel or by inflation of a flow front
([USGS Professional Paper 1350](https://pubs.usgs.gov/pp/1987/1350/pdf/chapters/pp1350_ch59.pdf);
[Kempe, 2012](https://vulcanospeleology.org/sym14/papers/Kempe-pyroduct.pdf)).
Slope, channel width, and effusion rate control whether a roof can form
([Valerio et al., 2008](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2007JB005435)).

**Water and climate.**
None at formation. Later water can deposit minerals or fill the tube.

**Depth and geometry.**
Very shallow: Kazumura is never more than about 20 m below the surface
([Allred & Allred](https://caves.org/wp-content/uploads/Publications/JCKS/v59/V59N2-Allred.pdf)).
Slopes are ~0.4–30°, up to ~60°; tubes are 1–30 m across with 1–20 m roofs;
the longest is 65.5 km
([Guinness](https://www.guinnessworldrecords.com/world-records/66733-longest-lava-cave)).

**Pre-erosion.**
Yes, if the world has volcanism. yaee has no magma or eruption record, so this
is a scenario assumption, not a base-world fact (§5).

### 2.4 Sea and littoral caves

**Host rock.**
Almost any rock: basalt, granite, limestone, chalk, sandstone.

**Structural requirements.**
A sea cliff, and a zone of weakness in it: faults, joints, bedding, dikes,
soft interbeds. Waves exploit and enlarge the weakness; hydraulic pressure
and abrasion do the work
([NPS, sea/littoral caves](https://www.nps.gov/subjects/caves/sea-or-littoral-caves.htm)).

**Water and climate.**
Sea or lake water, wave energy, tides, storms, and sediment for abrasion.
No groundwater or soil is needed.

**Depth and geometry.**
At the water line, 0 ± a few metres, with submerged parts to ~100 m and relict
caves uplifted tens to ~100 m above present sea level
([NSS](https://caves.org/sea-caves)).
Length 5 m to 1.54 km; height 1–30 m; width 1–30 m.
Forms include tunnels, blowholes, arches, stacks, and punchbowls.

**Pre-erosion.**
No. It needs a coastline and a cliff, which are products of erosion; it is a
syn- or post-erosion feature.

### 2.5 Tectonic and fissure caves

**Host rock.**
Any competent rock; the class is not lithology-limited.

**Structural requirements.**
Fault planes, damage zones, joints, dilational jogs, fold hinges, and shear
zones. Tectonic opening is the requirement; water is optional and only widens
the void or deposits minerals.

**Water and climate.**
None required. Seepage and hydrothermal fluids modify the walls.

**Depth and geometry.**
From the surface to several km; 0.1–10 m wide, tens to hundreds of metres
high, and tens of metres to kilometres long. Planar, rectilinear, en echelon,
or branching at intersections.

**Pre-erosion.**
Yes. It can form at depth before exposure, and it does not need groundwater.

### 2.6 Minor types

- **Glacier caves**: in ice, from meltwater and geothermal heat; ephemeral and
  climate-dependent, so not pre-erosion
  ([Wikipedia, Glacier cave](https://en.wikipedia.org/wiki/Glacier_cave)).
- **Sandstone caves**: joint- and bedding-guided weathering, arenization, and
  case hardening; shallow and exposure-dependent, so mostly not pre-erosion
  ([Grimes, 2011](http://st1.asflib.net/JNS/AUNat/ASF/ASF-ConfProc/ASF-28thConfMat-2011-Chillagoe/112-SandstoneCaves2011.pdf)).
- **Talus caves**: interstitial passages in boulder piles from mass wasting;
  not pre-erosion
  ([Wikipedia, Talus cave](https://en.wikipedia.org/wiki/Talus_cave)).

## 3. Controls and parameters

### 3.1 Host rock

Solubility spans many orders of magnitude:

| Host | Main mineral | Karst behaviour |
|---|---|---|
| Halite | NaCl | fastest; salt karst, collapses readily |
| Gypsum, anhydrite | CaSO4·2H2O / CaSO4 | fast; large caves in gypsum (Optymistychna, Ukraine) |
| Limestone, marble | CaCO3 | the classic karst host |
| Dolomite | CaMg(CO3)2 | slower than limestone |
| Chalk | CaCO3, porous | weak conduit development; diffuse flow |
| Sandstone, quartzite | SiO2 | very slow, arenization; minor caves |
| Basalt | silicates | not a karst host; hosts lava tubes instead |
| Ice | H2O | glacier caves only |

The order matters more than any single number: a karst layer in gypsum is
plausible where the same evidence in quartzite is not.

### 3.2 Structure

- **Fracture aperture and density** are the primary controls on karst conduits.
  Initial apertures of 0.01–1 mm are enough to start; positive feedback widens
  the ones that carry flow.
- **Fold hinges** concentrate extension fractures on the outer arc and
  fracture zones along the hinge. They are an orientation and density cue, not
  a cave.
- **Fault damage zones**, tens to hundreds of metres wide, are high-permeability
  corridors. Fault cores can be sealing instead; the sign is not known from a
  plate boundary.
- **Contacts and unconformities** between soluble and insoluble units focus
  flow and can preserve paleokarst.
- **Bedding** controls anastomotic mazes, perched aquifers, and the elevation
  of cave levels.

### 3.3 Water, climate, and depth

- Recharge and soil CO2 make meteoric water aggressive; vegetation and
  temperature modulate it.
- The **water table** is the master surface for epigenic caves: phreatic tubes
  below it, vadose canyons above it, epiphreatic loops at it.
- **Base level** lowering stacks cave levels; uplift or sea-level change does
  the same.
- **Hypogene** flow is driven by deep pressure and density, not surface
  recharge; it can ignore the surface water table.
- Groundwater flow in karst conduits is fast, 0.8–11 km/day in dye traces at
  Barton Springs ([Wikipedia, Karst](https://en.wikipedia.org/wiki/Karst)).

### 3.4 Time and size

Dissolution is a positive-feedback process: a wider fracture carries more
water, which widens it faster, until the flow is limited by the catchment. The
first traversable conduits take 10^4–10^5 yr; the largest systems take 10^6–10^8
yr. Gypsum and halite reach the same size far faster than limestone.

### 3.5 Parameter ranges

| Parameter | Range | Unit | Notes |
|---|---|---|---|
| Initial fracture aperture | 0.01–1 | mm | controls breakthrough time |
| Conduit wall retreat | 0.1–1 | mm/yr | maximum; lower in most conduits |
| Time to traversable passage | 10^4–10^5 | yr | [Palmer, 1991](https://pubs.geoscienceworld.org/gsa/gsabulletin/article-abstract/103/1/1/182484/Origin-and-morphology-of-limestone-caves) |
| Carbonate denudation | 10–100 | mm/kyr | 10–100 m/My |
| Cave level spacing | 10–200 | m | base-level fall or uplift |
| Epigenic cave depth | 0–1,500 | m | most known < 300 m |
| Hypogene cave depth | 200–3,000 | m | up to ~3 km |
| Deepest known cave | ~2,200 | m | Krubera / Veryovkina |
| Rainfall for strong karst | 300–3,000 | mm/yr | rate factor, not a gate |
| Groundwater conduit velocity | 0.8–11 | km/day | dye traces |
| Lava-tube slope | 0.4–30, up to 60 | ° | [Frontiers, 2026](https://www.frontiersin.org/journals/earth-science/articles/10.3389/feart.2024.1448187/full) |
| Lava-tube passage | 1–30 | m | width and height |
| Lava-tube roof | 1–20 | m | thicker in inflated flows |
| Lava-tube length | up to 65.5 | km | Kazumura |
| Sea-cave length | 5–1,540 | m | Matainaka 1.54 km |
| Sea-cave height | 1–30 | m | entrance-dependent |
| Fissure width | 0.1–10 | m | tectonic caves |
| Cave temperature | 5–30 | °C | most; hypogene hotter |

### 3.6 Passage patterns

| Pattern | Form | Typical cause | Potential signature |
|---|---|---|---|
| Branchwork | tributaries converge downstream | point recharge through sinkholes | host + shallow water-table zone |
| Network maze | many closed loops, rectilinear | diffuse recharge, floodwater, or hypogene | high fracture density |
| Anastomotic | braided tubes along bedding | repeated bedding-parallel flooding | bedding control, low dip |
| Ramiform | irregular rooms and galleries branching outward | rising deep water | fault and heat evidence |
| Spongework | porous interconnected vugs | matrix porosity or mixing | porous host, weak structure |
| Single passage | one rudimentary conduit | small catchment | weak, local evidence |
| Keyhole | phreatic tube above a vadose canyon | base-level fall | depth profile with two zones |
| Canyon | tall narrow vadose passage | rapid incision | shallow-to-mid band |
| Shaft / pit | vertical drop | vadose descent | mid-to-deep band |

Patterns are a consequence of recharge, structure, and base-level history, not an independent input. A potential layer reports them only as evidence names, never as a promised geometry.

## 4. Generation methods

Methods that procedural systems use for caves, and what each is good for. The
carving methods produce geometry; the potential methods produce oracle
information. This document is about the latter, but the former show which
fields a potential can honestly reuse.

| Method | Produces | Detail scale | Inputs | LOD suitability |
|---|---|---|---|---|
| M1 Noise-threshold carving | cave-like voids: cheese, spaghetti, noodle | 10–500 m | 3D noise, threshold, frequency, hollowness, thickness | O(1); band-limit octaves |
| M2 Perlin worms | branching tunnels | 10–200 m | start points, step, radius, branch probability, gravity bias | O(steps); region-bounded |
| M3 Cellular automata + marching cubes | cavern networks | 5–100 m | fill fraction, iterations, neighbour rule | O(cells); offline |
| M4 Fracture-network (DFN) | fissure networks, conduit seeds | 0.1–100 km | fracture density, orientation distributions, length power law, aperture | O(n log n) with a spatial index |
| M5 Conduit evolution (speleogenesis) | dissolving conduits and flow paths | 1–100 km | initial aperture, gradient, PCO2, flow, kinetics | O(n × steps); offline |
| M6 Recharge / flow accumulation | hydrologic paths and springs | 1–100 km | surface, water table, outlets | needs the final surface |
| M7 Karst-surface morphology | dolines, cockpit, sinkhole fields | 0.1–10 km | surface, doline density, radius, clustering | needs the final surface |
| M8 Lava-tube emplacement | tube paths and roof thickness | 1–50 km | vent, slope, effusion, tube radius | needs a volcanic edifice |
| M9 Sea-cave carving | coastal notches and tunnels | 0.01–1 km | coastline, wave energy, sea level, fracture orientation | needs the final coast |
| M10 Potential scoring | per-class 0–1 potentials | 10–500 km | evidence fields, weights, depth profile | O(1); always included |
| M11 Region extraction | connected components above a threshold | query spacing | class field, threshold | O(n α(n)) per query |

### M1–M3. Carving methods

**M1 Noise-threshold carving.** Threshold a 3D noise field: the noise itself gives
blobby "cheese" caves, the zero crossing gives long "spaghetti" tunnels, and a
thin band around it gives "noodle" tunnels. Parameters are frequency,
hollowness (cheese size), thickness (spaghetti and noodle width), and a
threshold. It is O(1) per point and infinitely scalable, but it has no host,
structure, or depth: every rock gets the same caves. Use it as a heterogeneity
term, not as evidence ([Minecraft Wiki, Cave](https://minecraft.wiki/w/Cave);
[Zucconi, 2022](https://www.alanzucconi.com/2022/06/05/minecraft-world-generation)).

**M2 Perlin worms.** Walk a point through a 3D noise field, carving a sphere at
each step, and branch occasionally. Parameters are step length, radius,
branch probability, vertical bias, and the noise that steers it. It produces
branching tunnels cheaply, but the result is a graph, not a geological
control.

**M3 Cellular automata + marching cubes.** Fill a 3D grid at 45–55 % random,
then iterate a majority rule (a cell becomes wall if most neighbours are
walls), and extract the surface. Parameters are fill fraction, iterations,
and the neighbour rule. It makes connected caverns, not passages with a
direction.

All three answer "what could a cave look like", never "where should one be".
For a potential layer, band-limit them and use them only as texture inside a
host mask.

### M4. Fracture-network models

**Produces.** A set of planar fractures with intersections, which can seed
conduits or fissure caves.

**Inputs.** Fracture density, orientation distribution (a few sets: bedding,
joints, faults, fold axial plane), length distribution (often a power law),
aperture distribution (often log-normal), and clustering.

**Method.** Sample fracture centres as a Poisson point process in the volume,
orient each from a von Mises–Fisher distribution around a set mean, draw
length and aperture, then build intersections with a spatial index.

**Parameters.** Density 0.1–10 fractures per 100 m, aperture 0.01–10 mm,
length exponents 1.5–3, and 2–4 orientation sets.

**Cost and LOD.** O(n log n) to build; O(1)–O(k) per query. The orientation
sets are the large-scale part and survive coarse LOD; individual fractures do
not.

### M5. Conduit evolution

**Produces.** An evolving network of dissolving conduits, with flow and
chemistry per segment.

**Inputs.** Initial fracture network, hydraulic gradient, recharge, PCO2,
water chemistry, and dissolution kinetics.

**Method.** Flow follows the fracture network (Hagen–Poiseuille in a tube or
fissure); dissolution widens each segment at a rate that depends on saturation;
the widened segments take more flow. Positive feedback produces breakthrough
and a few master conduits.

**Parameters.** Initial aperture, gradient, PCO2, flow rate, and the kinetic
constants. This is the closest to a physical speleogenesis model and is far
too expensive for on-demand queries; run it offline for a region or a
scenario.

### M10. Potential scoring

**Produces.** A per-class 0–1 potential at a point and depth.

**Inputs.** Evidence fields e_i in [0, 1], weights w_i, a hard gate g in
{0, 1}, and a depth profile D(d).

**Method.** Combine with a noisy-OR rather than a product:

```text
p = g × D(d) × (1 − Π(1 − w_i e_i))
```

A product of many necessary conditions collapses to near zero and is impossible
to tune. Noisy-OR lets weak evidence accumulate, keeps the hard host gate, and
never reaches 1 from finite evidence. Cap p below 1 by construction.
If a host-only point should not read as zero, add a documented floor:
`p = g × D(d) × (floor + (1 − floor)(1 − Π(1 − w_i e_i)))`, with floor
0.05–0.2. The floor is a declared parameter, never an undeclared constant.

**Parameters.** Weights 0.05–0.5 per evidence, 3–8 evidence terms per class,
and the depth profile parameters below.

**Cost and LOD.** O(1) per class per query. This is the method a potential layer
should use; the geometric methods are only texture.

### M11. Depth profile and region extraction

**Depth profile.** A band-limited function of depth, for example
`D(d) = exp(−((d − d0)/σ)²)` for a shallow band (lava tube, sea cave) or a
plateau with soft tails for a broad one (fissure). Parameters are peak depth
`d0`, width `σ`, and support limits. It is O(1) and separable from the
horizontal evidence.

**Region extraction.** Connected components of `p > threshold` on the query
mesh, with a union-find. O(n α(n)). Regions are derived per query, never stored.

### Shared primitives

fBm with gain ½, domain warping, smoothstep, and distance fields to points or
lines ([Red Blob Games](https://www.redblobgames.com/maps/terrain-from-noise/)).
Use great-circle distance in km, never sample counts.

## 5. What yaee gives us to anchor it

Readiness is uneven. For caves the verdict is not a landform reconstruction:
yaee records rock class, structure proxies, and plate context, not lithology,
fractures, water, or voids. A cave layer is a **scenario inference** from those
cues, and it must never report that yaee detected a cave.

| Cue | Where | Legitimate use | Limit |
|---|---|---|---|
| `rock_type` | `ATTR` | the strongest host cue: sedimentary gates karst, igneous gates lava tubes, metamorphic favours fissures and marble karst | an alpha attribute with three classes: igneous, metamorphic, sedimentary. It is not lithology, mineralogy, or carbonate presence |
| `crust_type` | `ATTR` | continental vs oceanic context; fade at the margin | not land. Continental crust can be submerged and oceanic crust can emerge |
| `fold_direction` | `ATTR` | orientation prior for fold hinges and fracture sets; derive the axis as `normalize(cross(p, f))` | a shortening direction, not unit length and not a fold axis. Its length is a convergence proxy in 100 km units |
| `orogeny_type`, `orogeny_age` | `ATTR` | weak context: Andean → igneous/arc, Himalayan → metamorphic, old → healed fractures | yaee model classes, not measured orogenies |
| `uplift` | `ATTR` | weak igneous/arc prior where it is high | last-step subduction uplift only; not eruption, not heat flow |
| `thickness` | `ATTR` | weak structural context (thick crust at orogens) | no cave information |
| `elevation` | `ATTR` | none for a cave gate; at most a datum when the query needs sea level | model output, not terrain truth. Never gate on its sign |
| `plate`, `PLAT` | `ATTR`, section | keep one potential inside one plate; endpoint kinematics | a temporary label within one file; no motion history |
| Plate boundary (from `plate` + `PLAT` + optional `PATH`) | derived | candidate convergent/divergent/transform context for fracture density | a boundary proxy, not a fault, and not a damage-zone map |
| `SFRN` | section | subduction-front context for heat/fluid sources near arcs | end-of-step snapshots; not trenches, slabs, or faults |
| `COLL` | section | collision footprint for fold/fracture density | an aggregate event footprint, not a suture |
| `TEVT`, `DPRX` | sections | rift context for extension fractures and volcanic settings | event-time split traces, not fault systems |
| `CRDM` | section | material-origin cohorts for domain continuity | not terranes, cratons, or lithology |
| `oceanic_age`, `ridge_direction` | `ATTR` | almost nothing for continental caves; maybe marine context | oceanic only; not a coastline |
| Stack layers (`arc_volcanoes`, `normal_fault`, `reverse_fault`, `fold_belt`, `craton_domain`, `intracratonic_basin`) | layer records | a volcanic or structural setting, if the oracle joins them | scenario assumptions or stylized shapes, not yaee facts. A cave layer's `Eval` cannot call another layer |

The most defensible single cue is `rock_type`, and even it only says "possibly
carbonate" when it says sedimentary. The second is the structural context from
`fold_direction` and the plate boundary. Everything else is a weak prior.

### What needs the final surface, climate, groundwater, erosion, or entrances

These are outside a pre-erosion layer. They are listed so the layer does not
pretend to answer them.

| Needed | Why it cannot be pre-erosion | Affects |
|---|---|---|
| Climate: rainfall, temperature, seasonality | sets recharge, soil CO2, and dissolution rate | karst, hypogene (weakly), minor types |
| Groundwater: water table, flow paths, chemistry, residence time | decides where and whether dissolution happens | karst, hypogene |
| Lithology and stratigraphy: carbonate vs shale, bedding, aquicludes | `rock_type` does not carry them | karst, hypogene |
| Fracture aperture and connectivity | the permeability that selects conduits | all fissure and karst types |
| Surface topography and drainage | recharge points, base level, spring sites | karst, sea cave |
| Coastline and sea level | where wave erosion can act | sea cave |
| Erosion and exposure | opens entrances and exhumes caves | entrances, all types |
| Soil and vegetation | CO2 production | karst |
| Time and preservation | a cave may be filled, collapsed, or flooded | all types |

Entrances are the clearest boundary: an entrance is a surface intersection
produced by erosion, so no pre-erosion layer can report one. Presence and
entrances come after climate, erosion, and groundwater
([honest-claims](../honest-claims.md)).

## 6. Suggested potential classes and evidence names

This is a vocabulary proposal for the oracle channel, not a layer
specification. Names are lower snake case and permanent once published; new
names may be added, old ones never renamed.

### 6.1 Classes

| Class | Meaning | Depth support | Peak |
|---|---|---|---|
| `karst` | epigenic solution potential in carbonate/evaporite | 0–1.5 km | 0.05–0.3 km |
| `hypogene` | deep-seated fluid dissolution potential | 0.2–3 km | 0.5–2 km |
| `lava_tube` | shallow basaltic tube potential | 0–0.2 km | 0.02–0.1 km |
| `sea_cave` | littoral wave-erosion potential | sea-level datum ±0.1 km | at the datum |
| `tectonic_fissure` | structural void potential | 0–5 km | broad |
| `glacier_cave`, `sandstone_cave`, `talus_cave` | minor, optional | shallow | — |

Why each class: `karst` is the dominant cave-forming process on land and the
only one with a large literature on host and structure. `hypogene` shares the
host but not the water source, depth, or pattern, so a client that wants
economic or thermal cave systems needs it separate. `lava_tube` is the only
primary igneous cave and the only one that needs no water. `sea_cave` is the
only coastal class and the only one whose location is set by the water line.
`tectonic_fissure` is the only class that is host-independent and can be dry.
The minor classes are surface- or climate-driven and are low-value before
erosion; keep them optional.

`hypogene` could instead be folded into `karst` with a `hypogene_affinity`
evidence name, if the client wants exactly the four types named in
project-direction. Keeping it separate is cleaner because its water source,
depth, and patterns differ.

### 6.2 Evidence names

Convention: `key=value` for a fact copied from the world or a stack layer, and
a bare `snake_case` name for a condition derived by the cave layer.

| Name | Kind | Source | Meaning |
|---|---|---|---|
| `rock_type=sedimentary` | fact | `ATTR` | sedimentary surface rock |
| `rock_type=igneous` | fact | `ATTR` | igneous surface rock |
| `rock_type=metamorphic` | fact | `ATTR` | metamorphic surface rock |
| `crust_type=continental` | fact | `ATTR` | continental crust |
| `crust_type=oceanic` | fact | `ATTR` | oceanic crust |
| `fold_direction_present` | derived fact | `ATTR` | a non-zero fold direction |
| `orogeny_type=andean` | fact | `ATTR` | Andean model orogeny |
| `orogeny_type=himalayan` | fact | `ATTR` | Himalayan model orogeny |
| `subduction_front` | fact | `SFRN` | a subduction front is nearby |
| `collision_footprint` | fact | `COLL` | inside a collision aggregate |
| `rift_trace` | fact | `TEVT`/`DPRX` | near a rift split trace |
| `plate_boundary` | derived fact | `plate`/`PLAT` | near a final plate interface |
| `continental_margin` | derived | `crust_type` | near the continental/oceanic crust boundary, not a shoreline |
| `host_carbonate_prior` | layer assumption | cave layer | a carbonate-capable host is assumed: sedimentary limestone/dolomite or metamorphic marble |
| `host_evaporite_prior` | layer assumption | cave layer | sedimentary rock is treated as possibly evaporite |
| `host_basalt_prior` | layer assumption | cave layer | igneous rock is treated as possibly basaltic |
| `fracture_fabric` | derived | cave layer | a fracture-density proxy from folds, boundaries, and rifts |
| `fold_hinge_fabric` | derived | cave layer | fold-hinge orientation and density proxy |
| `fault_damage_fabric` | derived | cave layer | boundary-damage proxy |
| `depth_band=shallow` | derived | query depth | 0–0.3 km below the surface |
| `depth_band=mid` | derived | query depth | 0.3–1.5 km |
| `depth_band=deep` | derived | query depth | more than 1.5 km |
| `water_table_zone` | derived | query depth | near the inferred water table |
| `sea_level_zone` | derived | query depth + datum | at the sea-level datum |
| `heat_source` | derived | arc/subduction/volcanic context | a thermal or magmatic fluid source |
| `basin_cover` | stack fact | `intracratonic_basin` or platform layer | sedimentary cover |
| `shield_basement` | stack fact | craton/shield layer | exposed basement |
| `arc_volcano` | stack fact | `arc_volcanoes` layer | a scenario cone field, not a yaee vent |
| `normal_fault`, `reverse_fault` | stack fact | fault layers | stylized scarps, not mapped faults |

### 6.3 Class-evidence mapping

| Class | Hard gate | Supporting evidence | Deliberately not evidence |
|---|---|---|---|
| `karst` | `host_carbonate_prior` or `host_evaporite_prior` | `rock_type=sedimentary`, `fracture_fabric`, `fold_hinge_fabric`, `depth_band=shallow`, `water_table_zone`, `basin_cover`, `orogeny_type=himalayan` | `elevation` sign, `uplift`, `plate_boundary` alone |
| `hypogene` | `host_carbonate_prior` or `host_evaporite_prior` | `fracture_fabric`, `fault_damage_fabric`, `heat_source`, `subduction_front`, `rift_trace`, `collision_footprint`, `depth_band=deep` | surface rainfall, `elevation` sign |
| `lava_tube` | `rock_type=igneous` and a volcanic setting | `host_basalt_prior`, `arc_volcano`, `rift_trace`, `depth_band=shallow` | `host_carbonate_prior` |
| `sea_cave` | `continental_margin` (a coast proxy) | `fracture_fabric`, `sea_level_zone`, any `rock_type` | `elevation` sign, `host_carbonate_prior` as a gate |
| `tectonic_fissure` | `fracture_fabric` | `fold_direction_present`, `plate_boundary`, `collision_footprint`, `rift_trace`, `normal_fault`, `reverse_fault`, any depth band | `host_carbonate_prior` as a gate |

The hard gates are the honest part: karst and hypogene need a soluble host,
lava tubes need basalt and volcanism, sea caves need a coast, and fissures need
structure. Rock type is a gate only where the process truly requires it.
A gate is not a fact: `host_carbonate_prior` is a scenario assumption, and the
oracle reports that name, never a fabricated `rock_type=carbonate`.

### 6.4 Depth profiles

| Class | Support | Shape | Rationale |
|---|---|---|---|
| `lava_tube` | 0–0.2 km | narrow Gaussian at 0.02–0.1 km | tubes are metres below the flow surface |
| `sea_cave` | datum ±0.1 km | narrow Gaussian at the sea-level datum | wave erosion is at the water line |
| `karst` | 0–1.5 km | Gaussian or log-normal peak at 0.05–0.3 km, tail to 1.5 km | epigenic conduits follow base level, which is usually shallow |
| `hypogene` | 0.2–3 km | broad plateau 0.5–2 km | deep flow, paleo-water tables |
| `tectonic_fissure` | 0–5 km | broad, nearly flat, tapering at both ends | structure does not care about the water table |

The depth of the sea-level datum below a point is a datum calculation from the
surface elevation, not a land/sea classification. Do not use the sign of
`elevation` as a gate.

### 6.5 Combining the evidence

Use the noisy-OR of §4 M10 with a hard gate. Report every evidence name that
contributed, even when the potential is small; a potential of 0 may be
omitted, a fact never is. Keep one potential per class: a combined "cave"
number hides which process is being claimed.
The `depth_band=shallow|mid|deep` names are deliberately generic so an ore
layer can use the same vocabulary; process-specific zones
(`water_table_zone`, `sea_level_zone`) are separate names.

## 7. Pitfalls

- **Do not claim a cave exists.** A potential of 0.8 is not a cave. The oracle
  reports an inference, not an observation.
- **Do not equate a potential with an entrance.** An entrance is a surface
  intersection after erosion. A potential at depth 0 is not an opening.
- **Carbonate host is necessary but not sufficient.** Even `rock_type=sedimentary`
  is not carbonate, and carbonate still needs fractures, water, relief, and
  time. Do not let one cue saturate the potential.
- **Do not gate on the sign of elevation.** Continental crust can be below sea
  level; caves form above and below it; a sea cave is defined by the water
  line, not by a sample's elevation sign.
- **Do not treat `rock_type` as lithology.** It has three classes and no
  mineralogy. A metamorphic sample may be marble or gneiss; an igneous one may
  be basalt or granite.
- **Do not read `fold_direction` as a fold axis.** It is a convergence vector;
  derive the axis.
- **Do not promote a cue to a landform.** `SFRN` is not a slab or a trench,
  `COLL` is not a suture, a plate boundary is not a fault, and `TEVT` is not a
  fault system.
- **Do not use final-surface proxies before erosion.** Slope, cliff, drainage,
  and a coastline derived from elevation are all post-surface. `continental_margin`
  from `crust_type` is a crust boundary, not a shoreline.
- **Do not assume climate or groundwater.** feature-engine owns neither; a
  potential without them is a host-and-structure prior, not a probability that
  water was there.
- **Do not multiply many necessary conditions without calibration.** Use
  noisy-OR, a hard gate, and a documented floor.
- **Do not make the potential depth-independent.** Lava tubes are shallow,
  hypogene caves deep, and a constant with depth carries no information.
- **Do not learn distributions from known caves.** The catalogues are biased
  by exposure and exploration; known caves cluster near the surface because
  entrances do, not because caves do.
- **Do not let a stack assumption masquerade as a world fact.** `arc_volcano` is
  a scenario cone field; attribute it to its layer.
- **Do not report a layer out of band or outside `Bounds`.** The oracle invariant applies: a layer that topology skipped must not report.
- **Do not claim preservation or openness.** A passage may be filled,
  collapsed, or flooded. The potential is for the process, not for a visitable
  void.
- **Do not conflate the types.** Karst is dissolution in a soluble host, lava
  tubes are igneous constructional voids, sea caves are wave erosion, fissures
  are tectonic, and hypogene is a different water source from epigene.

## 8. Band limit and depth sampling

A cave passage is 1–30 m across; at the 25 km base spacing it is far below
one sample. The potential field is not the passage: it is the host and
structure favourability, with features of 50–500 km. A cave-potential layer's
`ScaleKm` must describe that field, not the cave, and the layer must never
promise a passage at any spacing.

Depth is the second axis: query a series (0–5 km at 0.1–0.5 km steps) and
aggregate in the client. The layer bands its depth profile as it bands its
horizontal field, and it reports only at depths inside its support.

## References

Opened and used in this document:

- [Wikipedia, Cave](https://en.wikipedia.org/wiki/Cave). Definition and components.
- [Wikipedia, Karst](https://en.wikipedia.org/wiki/Karst). Dissolution chemistry, morphology, hydrology, fracture traces.
- [Wikipedia, Solutional cave](https://en.wikipedia.org/wiki/Solutional_cave). Host rocks.
- [Wikipedia, Lava tube](https://en.wikipedia.org/wiki/Lava_tube). Formation modes.
- [Wikipedia, Sea cave](https://en.wikipedia.org/wiki/Sea_cave). Wave erosion, relict examples.
- [Wikipedia, Glacier cave](https://en.wikipedia.org/wiki/Glacier_cave) and [Talus cave](https://en.wikipedia.org/wiki/Talus_cave). Minor types.
- [Wikipedia, Speleogenesis](https://en.wikipedia.org/wiki/Speleogenesis) and [Speleothem](https://en.wikipedia.org/wiki/Speleothem). Terms.
- [Wikipedia, Cenote](https://en.wikipedia.org/wiki/Cenote). Collapse pit into groundwater.
- [Wikipedia, List of deepest caves](https://en.wikipedia.org/wiki/List_of_deepest_caves). Depth figures.
- [NPS, Caves and Karst](https://www.nps.gov/subjects/caves/index.htm), with [solution caves](https://www.nps.gov/subjects/caves/solution-caves.htm), [sea/littoral caves](https://www.nps.gov/subjects/caves/sea-or-littoral-caves.htm), and [lava caves/tubes](https://www.nps.gov/subjects/caves/lava-caves-or-tubes.htm).
- [NPS, Mammoth Cave statistics](https://www.nps.gov/maca/learn/management/statistics.htm). 686 km surveyed.
- [NPS, Lava Tubes, Hawaiʻi Volcanoes](https://www.nps.gov/havo/learn/nature/lava-tubes.htm). Tube formation and Kazumura.
- [NCKRI, Cave Types](https://nckri.org/about-caves/types). Sea-cave lengths and volumes, cave classes.
- [NSS, Sea Caves](https://caves.org/sea-caves). Sea-cave morphology and relict examples.
- [JNCC, Sea caves habitat 8330](https://sac.jncc.gov.uk/habitat/H8330). Submerged and partially submerged sea caves.
- [Britannica, Sea cave](https://www.britannica.com/science/sea-cave). Wave erosion.
- [USGS, Geology of Carlsbad Caverns](https://www.usgs.gov/geology-and-ecology-of-national-parks/geology-carlsbad-caverns-national-park). Sulfuric-acid hypogene origin.
- [DuChene & Cunningham, tectonic influences on Guadalupe speleogenesis](https://nmgs.nmt.edu/publications/guidebooks/downloads/57/57_p0211_p0217.pdf). Faults, water table, cave levels.
- [Hill, geologic history of Guadalupe caves](https://caves.org/wp-content/uploads/Publications/JCKS/v62/v62n2-Hill.pdf). Sulfuric-acid stages.
- [Palmer & Palmer, hydrochemical interpretation of Guadalupe cave patterns](https://caves.org/wp-content/uploads/Publications/JCKS/v62/v62n2-Palmer.pdf). Hypogene pattern controls.
- [Palmer, 1991, Origin and morphology of limestone caves](https://pubs.geoscienceworld.org/gsa/gsabulletin/article-abstract/103/1/1/182484/Origin-and-morphology-of-limestone-caves). Wall retreat, timescales, recharge-controlled patterns.
- [Palmer, The origin of maze caves](https://digitalcommons.usf.edu/kip_articles/4197). Maze controls.
- [Palmer, 2011, The pattern of caves](https://journals.openedition.org/geomorphologie/9571?lang=en). Horizontal and vertical pattern controls.
- [Dom, 2004, JCS, cave morphology statistics](https://caves.org/wp-content/uploads/Publications/JCKS/v65/v65n3-Dom.pdf). Pattern frequencies.
- [Introduction to Karst Aquifers, conduit drainage patterns](https://books.gw-project.org/introduction-to-karst-aquifers/chapter/conduit-drainage-patterns). Recharge and pattern.
- [Klimchouk, 2007, Hypogene Speleogenesis](http://publicfiles.dep.state.fl.us/FGS/FGS_Publications/FGS%20Library%20Documents/KlimchoukHypogeneSpeleogenesis2007.pdf). Hypogene hydrogeology and patterns.
- [Hypogene Cave Morphologies, Karst Waters Institute](https://karstwaters.org/wp-content/uploads/2015/04/SP18_Hypogene1.pdf). Morphology of hypogene caves.
- [Karst processes and time](https://repozytorium.amu.edu.pl/server/api/core/bitstreams/947802da-4d88-452e-8ca8-3db1396ab10c/content). Denudation and enlargement rates.
- [NERC, Dissolution rates in limestone](https://nora.nerc.ac.uk/id/eprint/503972/1/Dissolution%20rates%20in%20limestone%20v4.pdf). Measured surface denudation.
- [On concepts and methods for the estimation of dissolutional denudation rates](https://www.sciencedirect.com/science/article/pii/S0169555X08004133). Denudation units and methods.
- [Valerio et al., 2008, Mechanisms of formation of lava tubes](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2007JB005435). Channel width, slope, effusion.
- [Kempe, 2012, Pyroducts](https://vulcanospeleology.org/sym14/papers/Kempe-pyroduct.pdf). Inflationary vs crusted-over roofs.
- [Allred & Allred, Kazumura Cave](https://caves.org/wp-content/uploads/Publications/JCKS/v59/V59N2-Allred.pdf). 59.3 km survey, 1,098 m vertical extent, shallow roof.
- [USGS Professional Paper 1350, ch. 59](https://pubs.usgs.gov/pp/1987/1350/pdf/chapters/pp1350_ch59.pdf). Lava-tube roofing mechanisms.
- [Guinness, longest lava cave](https://www.guinnessworldrecords.com/world-records/66733-longest-lava-cave). 65.5 km Kazumura.
- [Frontiers, 2024, Etna lava tube networks](https://www.frontiersin.org/journals/earth-science/articles/10.3389/feart.2024.1448187/full). Tube slopes, roof thickness, dimensions.
- [Frontiers, 2026, hidden potential of lava tubes](https://www.frontiersin.org/journals/earth-science/articles/10.3389/feart.2026.1914385/full). Formation modes and slope ranges.
- [Wray, 2017, solutional weathering in quartz sandstones](https://www.sciencedirect.com/science/article/abs/pii/S0012825217300235). Arenization.
- [Sauro et al., 2012, sandstone caves on Venezuelan tepuis](https://www.sciencedirect.com/science/article/pii/S0169555X11002832). Sandstone speleogenesis limits.
- [Grimes, 2011, sandstone caves](http://st1.asflib.net/JNS/AUNat/ASF/ASF-ConfProc/ASF-28thConfMat-2011-Chillagoe/112-SandstoneCaves2011.pdf). Classifications and processes.
- [Zucconi, 2022, The World Generation of Minecraft](https://www.alanzucconi.com/2022/06/05/minecraft-world-generation). Perlin worms and noise caves.
- [Minecraft Wiki, Cave](https://minecraft.wiki/w/Cave). Cheese, spaghetti, noodle parameters.
- [Sebastian Lague, Procedural Cave Generation](https://github.com/SebLague/Procedural-Cave-Generation). Cellular automata and marching squares.
- [Red Blob Games, Making maps with noise functions](https://www.redblobgames.com/maps/terrain-from-noise/). fBm and domain warping.
