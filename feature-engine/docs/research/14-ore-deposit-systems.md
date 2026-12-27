# 14 Ore deposit systems

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

This extends the research series past the glossary's 13 surface features: ore
is a subsurface oracle topic, not a height-field feature. It is a method
landscape for a procedural ore-distribution layer in a pre-erosion feature
engine, not a description of our layer.

Ore is information, never shape: it belongs to the oracle channel, alongside
caves, and never modifies height ([project-direction.md](../../../docs/project-direction.md),
[oracle-contract.md](../oracle-contract.md)). The classes below are
commodity-neutral geological systems. A client maps a class to whatever
commodity, economy, or narrative it wants; the generator reports the system and
the evidence, not a metal.

## 1. What a deposit system is

### 1.1 Anatomy

An ore deposit is a rock volume unusually enriched in one or more minerals or
elements. Whether that enrichment is worth mining is an economic judgement, not
a geological one, so it is left to the client. The useful abstraction for a
generator is a system with five parts:

| Part | What it is | The question it answers |
|------|------------|-------------------------|
| Source | Magma, seawater, basinal brine, meteoric water, weathered rock, or a pre-existing deposit | Where does the metal or mineral come from? |
| Transport | Magma ascent, hydrothermal circulation, river, groundwater, wind | How does it move, and how far? |
| Trap | Structural, chemical, stratigraphic, or hydrological | Why does it stop here? |
| Host | The rock that contains the deposit | What is it in? |
| Preservation | Burial, uplift, erosion, oxidation, metamorphism | Does it survive to the queried depth? |

A potential should combine independent evidence for source, pathway, and trap.
Host rock alone is not a deposit, and a class defined as "ore where the host
is ore-bearing" is circular.

### 1.2 Depth vocabulary

Depth is the queried depth: 0 is the surface and positive is into the crust,
as in the oracle contract. It is never derived from surface elevation.

| Band | Depth | Classes that commonly live there |
|------|-------|----------------------------------|
| Surface | 0 km | Placer, laterite, evaporite, phosphorite, and the tops of almost anything |
| Shallow | 0–2 km | Epithermal vein, supergene enrichment, placer, laterite |
| Mid | 2–6 km | Porphyry, skarn, VMS (below seafloor), SEDEX, banded iron, evaporite |
| Deep | 6–15 km | Magmatic sulphide, chromite, porphyry roots |

### 1.3 Primary and secondary systems

| Type | Formed by | Examples | Owner |
|------|-----------|----------|-------|
| Primary | Magmatism, hydrothermal circulation, sedimentation, diagenesis, metamorphism | Porphyry, epithermal vein, VMS, SEDEX, magmatic sulphide, chromite, skarn, banded iron, phosphorite, evaporite | feature-engine |
| Secondary | Weathering, erosion, transport, groundwater, exposure | Laterite/bauxite, placer, supergene enrichment | Downstream: simulation |

Secondary systems are marked **downstream** below. They inherit a parent
deposit or source rock and add climate, groundwater, erosion, and transport
terms. A pre-erosion engine must not emit them as if they were primary; at most
it can emit the pre-climate favourability and say what is missing.

## 2. Deposit classes

Values are orders of magnitude from the literature, not limits. Grades are
descriptive of the class, not predictions of what a world contains.

| Class | Tectonic setting | Main structural control | Depth | Rough scale | Type |
|-------|------------------|-------------------------|-------|-------------|------|
| Porphyry | Magmatic arc, continental or island | Fracture stockwork, breccia, fault intersections | 1–6 km | 10²–10³ Mt; 0.3–1.5% combined metal; 1–10 km footprint | Primary |
| Epithermal vein | Shallow arc, back-arc, extensional or strike-slip | Normal faults, dilational jogs, caldera margins | 0–2 km | 0.1–100 Mt; veins 0.1–20 m thick, 0.1–10 km long | Primary |
| VMS | Submarine spreading, back-arc, arc rift | Synvolcanic faults, caldera margins, ridge axis | 0–3 km below seafloor | 1–100+ Mt; 5–50 m thick; 1–15% combined base metal | Primary |
| SEDEX | Intracratonic or passive-margin basin, rift | Growth faults, basin margins, basement highs | 0.5–4 km below basin floor | 10–300 Mt; 5–50 m thick; 5–20% Zn+Pb | Primary |
| Magmatic sulphide | Mafic–ultramafic intrusion, rift, plume | Feeder conduits, basal contacts, stratigraphic reefs | 1–10 km | 1–100 Mt; 0.5–3% Ni | Primary |
| Chromite | Layered intrusion, ophiolite | Stratigraphic reefs, conduits | 1–10 km | 10–1,000 Mt; 30–45% Cr₂O₃ | Primary |
| Skarn | Carbonate wall rock around an intrusion | Intrusion contact, fractures, faults | 1–5 km | 1–100 Mt; variable grade | Primary |
| Banded iron | Archean–Paleoproterozoic marine basin | Stratigraphy; folds and faults for enrichment | Surface to 5 km | 10–500 m thick; 25–35% Fe primary, 55–65% enriched | Primary |
| Phosphorite | Upwelling shelf, epicontinental sea | Shelf position, unconformity, basin margin | 0–1 km | 0.1–30 m beds; 5–30% P₂O₅ | Primary (marine) |
| Evaporite | Restricted basin, arid climate | Basin depocentre, growth faults, salt structures | 0–5 km | 10s–1,000s m thick; basin-scale | Primary |
| Laterite/bauxite | Humid tropical craton, plateau | Plateau surface, water table, unconformity | 0–30 m | 10–1,000 Mt; 40–60% Al₂O₃ | **Downstream** |
| Placer | River, beach, alluvial fan below a source | Channels, terraces, strandlines, bedrock traps | 0–50 m | Variable; g/m³ to carats | **Downstream** |
| Supergene | Weathering profile over sulphides | Fractures, water table, paleosurface | 10–500 m | 1–10 km² blankets; can double grade | **Downstream** |

### 2.1 Porphyry

**System type.** Primary, magmatic-hydrothermal. Pre-erosion.

- **Tectonic setting.** Arcs above subduction zones, on continental or island-arc crust, and post-collisional or strike-slip settings. The intrusion is fed from a mid-crustal batholith; the deposit sits in its apical region.
- **Host-rock affinity.** Intermediate to felsic porphyritic intrusions (diorite, granodiorite, quartz monzonite) and every wall rock around them. Carbonate wall rock gives the skarn variant. Volcanic country rock gives the epithermal overprint at shallow depth.
- **Structural controls.** The intrusion apex and apophyses, a fracture stockwork, breccia pipes, dome margins, and the intersection of arc-parallel with arc-transverse faults. Mineralization is centred on the stock, not on a single fault.
- **Depth range.** Magma crystallizes at roughly 4–10 km; the ore shell is commonly 1–5 km paleodepth, up to about 6 km. A telescoped system can reach the epithermal environment above 1 km.
- **Rough size, grade, geometry.** 10²–10³ Mt at a few tenths of a percent to about 1.5% combined metal. A shell or inverted cup around the intrusion, with potassic core, phyllic, argillic, and propylitic alteration zoning over 1–10 km. Typical metal association (descriptive, not predicted): Cu-Mo-Au.
- **Engine reading.** The honest cues are a subduction front (arc side, 100–300 km from the trench), `orogeny_type=andean`, an igneous surface rock, and perhaps a fault intersection. The engine cannot see the intrusion, the alteration, the fluids, or the metal. Its output can only be a regional favourability envelope, never a deposit.

### 2.2 Epithermal vein

**System type.** Primary, hydrothermal. Pre-erosion.

- **Tectonic setting.** The shallow part of a magmatic arc, in extensional or strike-slip regimes, back-arcs, and near calderas or volcanic centres; also hot-spring systems.
- **Host-rock affinity.** Andesitic to rhyolitic volcanic and volcaniclastic rocks, and less commonly sedimentary rocks. Permeable breccias and unconformities help.
- **Structural controls.** Normal faults and their dilational jogs or stepovers, caldera ring faults, and vein sets. Boiling and fluid mixing at 0.3–2 km are the depositional trigger, so the trap is hydrological as much as structural.
- **Depth range.** 0–2 km, mostly below 1 km. The Wikipedia summary uses less than 1,500 m.
- **Rough size, grade, geometry.** Veins 0.1–20 m thick and 0.1–10 km long, with ore shoots of 100s of m; deposits 0.1–100 Mt and commonly high grade. Typical metal association (descriptive): Au-Ag ± Cu-Pb-Zn.
- **Engine reading.** Same arc context as porphyry but a shallower depth band. Fault proximity is the main added cue. It is commonly the shallow expression of the same magmatic system as a porphyry: treat the two as one system at different depths, not as independent hits.

### 2.3 Volcanogenic massive sulphide (VMS)

**System type.** Primary, seafloor exhalative. Pre-erosion.

- **Tectonic setting.** Submarine spreading centres: mid-ocean ridges, back-arc basins, arc rifts, and seamount volcanoes, with bimodal mafic–felsic volcanism. Modern analogues are black smokers.
- **Host-rock affinity.** Mafic to felsic volcanic successions, rhyolite domes, basaltic lava, and chemical sedimentary exhalites (chert, shale, barite, iron oxide). Sulphide lenses lie on a stratigraphic horizon.
- **Structural controls.** Synvolcanic faults, caldera margins, ridge axes, and axial grabens. Ore is stratigraphically controlled; later faults mostly offset or remobilize it.
- **Depth range.** On the seafloor and up to 1–3 km below it, including the stockwork feeder zone.
- **Rough size, grade, geometry.** 1–100+ Mt, 5–50 m thick and 100–2,000 m across, as stacked lenses with a discordant feeder. 1–15% combined base metal. Typical metal association (descriptive): Zn-Pb-Cu ± Au-Ag.
- **Engine reading.** `crust_type=oceanic`, a divergent boundary or back-arc context, and `ridge_direction` fabric are the honest cues. The submarine setting must come from crust type and basin context, never from the sign of elevation.

### 2.4 Sedimentary exhalative (SEDEX)

**System type.** Primary, basin brine exhalative. Pre-erosion.

- **Tectonic setting.** Intracratonic, passive-margin, or rift basins, often with evaporites in the section and a thermal driver such as extension or a basement high. Basinal brines carry metals from a thick sedimentary pile.
- **Host-rock affinity.** Fine-grained siliciclastic rocks, shale, carbonate, and barite. The ore is stratiform within a dominantly sedimentary sequence.
- **Structural controls.** Growth faults and basin margins that focus upward brine flow, second-order faults, and basement highs. The trap is a reduced horizon, a seal, and a basin depocentre.
- **Depth range.** A few hundred metres to about 4 km below the seafloor or basin floor.
- **Rough size, grade, geometry.** 10–300 Mt, 5–50 m thick, as single or stacked stratiform lenses over 100s to 1,000s of m. 5–20% Zn+Pb. Typical association (descriptive): Zn-Pb ± Ag.
- **Engine reading.** Basin context, a sedimentary surface host, a rift or interior setting, and perhaps an evaporite context are the honest cues. The engine cannot see the brine, the seal, the metal source, or the reduction trap.

### 2.5 Magmatic sulphide and chromite

**System type.** Primary, magmatic. Pre-erosion.

- **Tectonic setting.** Mafic–ultramafic magmatism: layered intrusions, komatiite flows, flood-basalt plumbing, ophiolites, rifted margins, and plume-related provinces.
- **Host-rock affinity.** Dunite, harzburgite, norite, gabbro, and komatiite. Chromite is a cumulate oxide in layered or ophiolitic ultramafic bodies; sulphides sit at the base of a flow or intrusion or in a conduit.
- **Structural controls.** Magma feeder conduits, basal contacts of intrusions, embayments in the floor, and stratigraphic reefs. The trap is a magma-plumbing geometry and a sulphur-saturation or settling process, not a fault.
- **Depth range.** Intrusions crystallize at 1–10 km; deeper plumbing is possible.
- **Rough size, grade, geometry.** Ni-Cu-PGE sulphide: 1–100 Mt at 0.5–3% Ni, as pods, lenses, and reefs. Chromite: 10–1,000 Mt of seams at 30–45% Cr₂O₃, as layered seams or podiform bodies. Typical associations (descriptive): Ni-Cu-PGE and Cr.
- **Engine reading.** `rock_type=igneous` is necessary but nearly everywhere an arc or flood basalt exists, so it cannot be sufficient. Rift context, flood-basalt or plateau context, and a collision/ophiolite context are the discriminators. The engine cannot see composition, layering, or sulphur saturation.

### 2.6 Skarn

**System type.** Primary, contact metasomatic. Pre-erosion.

- **Tectonic setting.** Carbonate-bearing wall rocks around intermediate–felsic intrusions in arcs, back-arcs, and porphyry systems; also some collision-related granites.
- **Host-rock affinity.** Limestone, dolomite, or calcareous shale and sandstone, adjacent to an intrusive contact. The host is the carbonate rock; the intrusion supplies heat and metals.
- **Structural controls.** Intrusion contacts, fractures, faults, and breccias that channel fluids into the carbonate.
- **Depth range.** 1–5 km.
- **Rough size, grade, geometry.** 1–100 Mt, as mantles, lenses, and tabular bodies along contacts, with variable grade. Typical associations (descriptive): Fe, Cu, Zn-Pb, W, Au.
- **Engine reading.** The only direct cue is the adjacency of igneous and sedimentary surface rock types, plus arc or orogen context. At a 25 km base spacing that adjacency is a broad region, not a contact. This is a weak potential by nature, and it should not be reported as a deposit.

### 2.7 Sedimentary-hosted: banded iron, phosphorite, evaporite

These share a sedimentary host but differ in source, setting, and trap. Treat them as separate classes, not one "sedimentary ore" potential.

#### 2.7.1 Banded iron formation (BIF)

**System type.** Primary chemical sediment; the high-grade ore is commonly a secondary enrichment. The bedded precursor is pre-erosion; the enriched ore is downstream.

- **Tectonic setting.** Archean–Paleoproterozoic marine basins: greenstone belts, passive margins, and cratonic basins, at a time when the ocean was ferruginous and oxygen-poor.
- **Host-rock affinity.** Chert, magnetite, hematite, carbonate, and jaspilite, interbedded with volcanic and sedimentary rocks.
- **Structural controls.** Stratigraphy first. Folding and faulting control preservation and the later enrichment, which favours fold hinges and limbs and fault intersections.
- **Depth range.** Surface to several km buried, depending on the world's burial and erosion history.
- **Rough size, grade, geometry.** Beds 10–500 m thick with lateral extents of 100s of km; 25–35% Fe in the primary rock, 55–65% in the enriched ore. Usually described as a supergiant resource.
- **Engine reading.** A craton proxy, sedimentary surface rock, and basin context are the honest cues. The engine has no crust age and no atmosphere record, so it cannot know whether the anoxic-ferruginous conditions ever existed. `rock_type=sedimentary` alone is not evidence for BIF.

#### 2.7.2 Phosphorite

**System type.** Primary marine chemical sediment; guano, residual and igneous phosphate are different and partly secondary. The marine bed is pre-erosion; residual/guano deposits are downstream.

- **Tectonic setting.** Marine upwelling shelves, epicontinental seas, and continental margins; also lacustrine, guano, and alkaline-igneous settings.
- **Host-rock affinity.** Mudstone, carbonate, chert, and sandstone; nodular or bedded phosphate.
- **Structural controls.** Shelf position, basin margins, transgressive surfaces, and unconformities. Upwelling is oceanographic and climatic, not structural.
- **Depth range.** Near the seafloor to about 1 km buried.
- **Rough size, grade, geometry.** Beds 0.1–30 m thick, 5–30% P₂O₅, commonly 10–1,000 Mt.
- **Engine reading.** Coast distance, continental shelf context, and sedimentary host are the honest cues. Upwelling needs winds and ocean circulation, which the engine does not have.

#### 2.7.3 Evaporite

**System type.** Primary chemical sediment; salt tectonics can remobilize it later. Pre-erosion.

- **Tectonic setting.** Restricted marine or lacustrine basins in arid climates: rifts, intracratonic basins, passive margins, and sabkhas.
- **Host-rock affinity.** Interbedded carbonate, shale, and sandstone; the evaporite minerals are halite, anhydrite/gypsum, and potash salts.
- **Structural controls.** Basin depocentres and growth faults during deposition; salt pillows, diapirs, and withdrawal basins after burial. The later salt structures are structural controls for other deposits even though the evaporite itself is a sediment.
- **Depth range.** Surface to 5+ km.
- **Rough size, grade, geometry.** Basin-scale beds 10s–1,000s of m thick; potash zones are laterally extensive but thinner.
- **Engine reading.** Basin context and a sedimentary host are the honest cues. Aridity is climate, so the world's actual evaporite potential is downstream of climate. Salt structures may still be used as structure for other classes.

### 2.8 Laterite and bauxite (downstream)

**System type.** Secondary, residual weathering. **Downstream.**

- **Tectonic setting.** Humid tropical or subtropical climates on stable cratons, plateaus, and old surfaces with low relief. Ultramafic rocks give nickel laterite.
- **Host-rock affinity.** Basalt, granite, gneiss, and sedimentary rocks for bauxite; ultramafic rocks for nickel laterite.
- **Structural controls.** Plateau surfaces, gentle slopes, the water table, and an unconformity or weathering front. Not faults in the primary sense.
- **Depth range.** A profile 0–30 m thick; bauxite 2–10 m; nickel laterite 10–50 m.
- **Rough size, grade, geometry.** Bauxite 10–1,000 Mt at 40–60% Al₂O₃, as blankets; nickel laterite 1–3% Ni over large areas.
- **Engine reading.** A craton proxy, low relief, and an aluminosilicate host are the pre-climate part. It needs humidity, temperature, groundwater, and time, then exposure by erosion, all from the climate, erosion, and simulation stages. feature-engine can only mark it downstream and report the parent context.

### 2.9 Placer (downstream)

**System type.** Secondary, detrital. **Downstream.**

- **Tectonic setting.** Rivers, beaches, and alluvial fans downstream of a source, in any setting with relief and drainage; passive margins and orogenic flanks are common.
- **Host-rock affinity.** Gravel, sand, and conglomerate. Heavy minerals survive according to their durability and density.
- **Structural controls.** Channel lags, point bars, terraces, strandlines, bedrock traps, and unconformities; hydraulic sorting is the trap.
- **Depth range.** 0–50 m, with some buried "deep leads".
- **Rough size, grade, geometry.** Highly variable: channel and beach lenses, grades in g/m³ or carats/m³. Typical associations (descriptive): Au, Sn, diamond, rutile, zircon, monazite.
- **Engine reading.** Coast distance, low relief, a sedimentary host, and a source-rock context are the pre-erosion part. It needs erosion, transport, and hydraulic sorting, and feature-engine has no rivers: the erosion module does.

### 2.10 Supergene enrichment (downstream)

**System type.** Secondary, weathering and groundwater. **Downstream.**

- **Tectonic setting.** A weathering profile over a primary sulphide deposit, in an uplifted terrain with a deep water table and a paleosurface.
- **Host-rock affinity.** Any sulphide-bearing rock. The parent class supplies the sulphide.
- **Structural controls.** Fractures and faults for fluid access, the water table as the redox boundary, and the paleosurface geometry.
- **Depth range.** 10–500 m, between the gossan cap and the primary zone.
- **Rough size, grade, geometry.** Blankets of 1–10 km² over a parent deposit; the enriched zone can carry several times the parent grade.
- **Engine reading.** It exists only if a parent deposit exists. The engine can report the parent class and the fracture context, then mark the enrichment downstream. It must not emit supergene independently: that would invent both a parent and a weathering history.

## 3. Generation methods

These are generic ways to build an ore-potential layer, not a stack to copy.

### M1. Evidence-weighted favourability index

**Produces.** A continuous 0–1 potential per class at a point and depth, from independent evidence memberships.

**Method.** Each evidence is a 0–1 membership (for example `arc_proximity`, `fault_proximity`, `rock_type=sedimentary`). Combine them with a weighted sum, a noisy-OR, or a fuzzy gamma. Add a documented null-model floor: the value when only the host rock is known. That floor is what prevents a host-only circularity.

**Inputs.** Evidence fields, per-class weights, a depth envelope, a combine operator.

**Parameters.** 4–10 evidence terms per class; weights 0–1; floor 0.05–0.2; operator choice; envelope depths in km.

**Cost and LOD.** O(k) per query with k evidence terms. The shortest wavelength is the finest evidence field, usually a fault or contact band of 10–50 km, so the potential is a regional envelope, not a deposit footprint.

**Links.** Bonham-Carter, *Geographic Information Systems for Geoscientists* (1994); USGS deposit models ([Cox & Singer 1986](https://doi.org/10.3133/b1693)).

### M2. Distance-decay from a magmatic centre

**Produces.** Porphyry, epithermal, and skarn halos around a magmatic centre or an arc front.

**Method.** Place centres (arc volcanoes, front vertices, intrusive proxies), give each a depth-dependent halo, and sum with overlap normalization. Use the front distance for the arc axis and the depth envelope for the porphyry–epithermal split.

**Inputs.** Centre positions, front distance, depth, crust type.

**Parameters.** Core radius 1–10 km; envelope 10–100 km; decay 1–2; depth envelope 1–6 km for porphyry and 0–2 km for epithermal.

**Cost and LOD.** O(centres) per query; band-limit by the envelope width.

**Links.** [Sillitoe 2010](https://doi.org/10.2113/gsecongeo.105.1.3); [Hedenquist & Lowenstern 1994](https://doi.org/10.1038/370519a0).

### M3. Source–pathway–trap for basin fluids

**Produces.** SEDEX, evaporite, and other basin-hosted potentials.

**Method.** Score a source (thick sediment or evaporite), a pathway (growth faults, basin margins), a trap (reduced horizon, seal), and a host. Multiply rather than add, so a missing trap cannot be compensated by a strong source.

**Inputs.** Basin context, sedimentary host, rift or interior setting, fault proximity.

**Parameters.** Source, pathway, trap, seal weights; basin distance; host thickness if available.

**Cost and LOD.** O(basins) per query; 100–1,000 km wavelengths.

**Links.** [Leach et al. 2005](https://en.wikipedia.org/wiki/Sedimentary_exhalative_deposits); [Cox & Singer 1986](https://doi.org/10.3133/b1693).

### M4. Conduit and stratigraphic reef

**Produces.** Magmatic sulphide, chromite, and some kimberlite-style or carbonatite-style potentials if the world ever gains those classes.

**Method.** Place intrusions along rift or plume axes, then score conduit proximity, a basal contact, a stratigraphic horizon, and crust type. Chromite and sulphide are separate classes because their traps differ (cumulate oxide settling versus sulphur saturation and settling).

**Inputs.** Intrusion proxies, rift or plateau context, crust type, host rock.

**Parameters.** Conduit radius 1–20 km; contact width 1–10 km; reef depth band.

**Cost and LOD.** O(intrusions) per query.

**Links.** [Naldrett 1999](https://doi.org/10.1007/s001260050200); [Chromite](https://en.wikipedia.org/wiki/Chromite).

### M5. Seafloor hydrothermal field

**Produces.** VMS potential.

**Method.** Follow spreading axes, transforms, and caldera margins on oceanic crust; add heat and permeability proxies; place sulphide lenses at the seafloor and a stockwork below.

**Inputs.** Oceanic crust, divergent boundary, ridge fabric, back-arc context, sediment cover.

**Parameters.** Axis width 5–50 km; vent spacing 1–10 km; depth 0–3 km below seafloor.

**Cost and LOD.** O(segments) per query; band-limit by the axis width.

**Links.** [Franklin et al. 2005](https://en.wikipedia.org/wiki/Volcanogenic_massive_sulfide_ore_deposit); [Cox & Singer 1986](https://doi.org/10.3133/b1693).

### M6. Weathering and detrital stack (downstream)

**Produces.** Laterite/bauxite, supergene enrichment, and placer potentials, as the downstream half of the system.

**Method.** Start from a parent potential or source rock, then multiply by climate, water-table, relief, and transport factors. Laterite is a residual blanket; supergene is a redox front at the water table; placer is a hydraulic-sorting trap along a drainage.

**Inputs.** Parent potential, climate (temperature, precipitation), water table, relief, drainage, coast distance.

**Parameters.** Climate factor 0–1; water-table depth; transport distance; erosion age.

**Cost and LOD.** O(1) per query once the downstream fields exist, but those fields belong to the weather and erosion modules (PlaSiC, with Landlab as a reference), not feature-engine.

**Links.** [Supergene (geology)](https://en.wikipedia.org/wiki/Supergene_(geology)); [Gossan](https://en.wikipedia.org/wiki/Gossan); [Placer deposit](https://en.wikipedia.org/wiki/Placer_deposit); [Laterite](https://en.wikipedia.org/wiki/Laterite).

## 4. What a pre-erosion engine can infer honestly from yaee

### 4.1 Cue limits

| Cue | Where | What it supports | What it cannot establish |
|-----|-------|------------------|--------------------------|
| `rock_type` | `ATTR` | A coarse host prior: igneous, metamorphic, sedimentary | Lithology or mineralogy; carbonate, shale, ultramafic, evaporite; the host at depth. It is a surface fact only. |
| `crust_type` | `ATTR` | Oceanic versus continental setting; submarine context together with basin facts; arc style | Sea level, past or present. Never use the sign of elevation instead. |
| `plate` | `ATTR` | Grouping; interior versus boundary; per-plate seeds | A tectonic setting by itself. Plate IDs are world-local. |
| `orogeny_type`, `orogeny_age` | `ATTR` | Convergent-margin (Andean) or collisional (Himalayan) context; young versus old | Arc volcanism, a suture, an intrusion, or the age of the host rock. |
| `fold_direction` | `ATTR` | Shortening direction; orientation of a structural anisotropy | A fold axis, hinge line, wavelength, amplitude, or vein trend. It points with the subducting plate's relative motion, length in 100 km. |
| `ridge_direction` | `ATTR` | Spreading-fabric orientation; ridge/transform context | A ridge trace, spreading rate, or age. It is zero on continental crust and sign-ambiguous. |
| Subduction fronts (`SFRN`) | `World.SubductionFrontHistory` | Overriding side, arc distance band (100–300 km), convergence speed, back-arc context | A slab, a trench profile, a volcano, or a magma. One-step snapshot, no episode continuity. |
| Collision records (`COLL`, `DPRX`) | World histories | Collision footprint and closure; suture context | An exact suture line, an ophiolite belt, or a contact. |
| Basins | feature-engine basin layers | Basin context for basin-hosted classes | A yaee fact. They are generated shapes, and using one as evidence is a stack-order dependency. |
| Faults | feature-engine fault layers, `World.Paths` | Plumbing proximity; structural intersections | Fluid flow, permeability, or ore. A fault is not a deposit. |
| Arc volcanoes | feature-engine arc construct | Magmatic-centre proximity | A hydrothermal system, an eruption, or metal content. |
| Coast distance | derived | Present shelf and strandline context | A paleo-coastline, sea level, or depositional environment. |
| `thickness` | `ATTR` | Crustal thickness context | Sediment thickness or basin depth. |
| `uplift` | `ATTR` | Subduction uplift in the last step | Exhumation, erosion, or exposure. |
| `oceanic_age` | `ATTR` | Model age for ridge or plateau context | Measured lithospheric age or mineralization age. |
| Depth | `Query.Depth` | The depth a record describes | Never derived from elevation. |

### 4.2 What needs someone else

| Need | What it unlocks | Owner | What feature-engine may still do |
|------|-----------------|-------|----------------------------------|
| Climate: temperature, precipitation, wind, seasonality | Evaporite (aridity), laterite (humidity), phosphorite (upwelling), placer (runoff), supergene (rainfall) | weather/ (PlaSiC) | Report the pre-climate favourability and mark `needs_climate`; do not fake a climate. |
| Groundwater: recharge, water table, oxidation | Supergene enrichment, gossan, cave-related oxidation | simulation | Report the parent class and fracture context only. |
| Erosion, transport, exposure | Placer, laterite exposure, supergene exposure, BIF enrichment | erosion/ (stream power; Landlab-informed) | Report the parent and source context only. |
| Human decision | Commodity mapping, thresholds, deposit names, economy, resource policy | client or DM | Nothing: keep classes commodity-neutral and let the client decide. |

A pre-erosion engine can honestly say: "this point is in an arc at mid-depth with an igneous surface host and a fault nearby, so a magmatic-hydrothermal system is plausible." It cannot say "there is copper here", and it should not say "there is a mine here".

## 5. Suggested oracle vocabulary

This is a proposed vocabulary, not our layer's specification. It follows the oracle contract: a class names what the record is about, `value` is the potential, `depth_km` is the queried depth, and `evidence` is a list of stable names. Names are lowercase snake_case, permanent once published, and describe observations or inputs rather than conclusions.

### 5.1 Potential classes

| Class | System | Depth band | Type | Why it is a separate class |
|-------|--------|------------|------|----------------------------|
| `porphyry` | Arc magmatic-hydrothermal | 1–6 km | Primary | Mid-depth intrusive-centred system with a broad alteration footprint. |
| `epithermal_vein` | Shallow arc hydrothermal | 0–2 km | Primary | Shallow fault-hosted system; separable from porphyry by depth and trap. |
| `volcanic_massive_sulphide` | Submarine exhalative | 0–3 km below seafloor | Primary | Requires oceanic spreading, which the other classes do not. |
| `sediment_exhalative` | Basin brine | 0.5–4 km | Primary | Basin-hosted, sedimentary, growth-fault controlled. |
| `magmatic_sulphide` | Mafic–ultramafic | 1–10 km | Primary | Conduit and basal-contact trap in a magma. |
| `chromite` | Layered or ophiolitic | 1–10 km | Primary | Cumulate oxide seam, a different trap from sulphide. |
| `skarn` | Carbonate-contact | 1–5 km | Primary | Contact metasomatic, not a vein or a shell. |
| `banded_iron` | Chemical sediment | Surface–5 km | Primary | Stratigraphic chemical precipitate; needs a craton/basin proxy. |
| `phosphorite` | Shelf chemical sediment | 0–1 km | Primary | Shelf upwelling, distinct from iron and evaporite. |
| `evaporite` | Restricted basin | 0–5 km | Primary | Aridity-controlled chemical sediment. |
| `laterite` | Residual weathering | 0–30 m | **Downstream** | Needs climate, groundwater, and exposure. |
| `placer` | Detrital | 0–50 m | **Downstream** | Needs erosion, transport, and hydraulic sorting. |
| `supergene` | Weathering enrichment | 10–500 m | **Downstream** | Needs a parent sulphide, groundwater, and a water table. |

Classes are deposit systems, not commodities: `porphyry` may feed several commodities and one commodity may come from several classes.

### 5.2 Evidence names

**Base facts.** Use `key=value`, exactly as the world attribute is named, so a client can match without prose.

| Evidence | Source | Meaning and use |
|----------|--------|-----------------|
| `crust_type=oceanic`, `crust_type=continental` | `crust_type` | The base setting; needed for submarine versus subaerial classes. |
| `rock_type=igneous`, `rock_type=metamorphic`, `rock_type=sedimentary` | `rock_type` | A surface host prior only, never a class by itself. |
| `orogeny_type=andean`, `orogeny_type=himalayan` | `orogeny_type` | Convergent-margin versus collisional context. |
| `orogeny_age=young`, `orogeny_age=old` | `orogeny_age` | Age band with documented thresholds; young systems are more likely to preserve shallow levels. |
| `plate_boundary`, `plate_interior` | `plate` plus path context | Distinguishes basin/rift settings from arc margins. |
| `ridge_fabric` | `ridge_direction` | Spreading orientation, not a ridge trace. |
| `shortening_fabric` | `fold_direction` | Shortening orientation, not a fold axis. |

**Setting context.** Derived from records and layers; bare nouns say what was inferred, not what was concluded.

| Evidence | Derived from | Meaning and use |
|----------|--------------|-----------------|
| `subduction_front` | `SFRN` | A front is near; the most defensible arc proxy. |
| `overriding_plate` | `SFRN.Normal` | The query is on the overriding side; fixes arc polarity. |
| `arc_proximity` | front distance 100–300 km | Inside the arc band, not at the trench. |
| `back_arc_context` | front plus extension | Behind the arc; VMS and epithermal context. |
| `ridge_axis_proximity` | divergent boundary, `ridge_direction` | Near a spreading axis; VMS context. |
| `transform_context` | boundary kinematics | Shear fabric; structural context. |
| `collision_footprint` | `COLL`, `DPRX` | Inside a collision record; ophiolite and skarn context. |
| `rift_context` | `TectonicEventHistory`, rift opening | Extension; magmatic sulphide, SEDEX, evaporite context. |
| `basin_context` | basin layers | Inside a generated basin; basin-hosted classes. |
| `foreland_context` | foreland basin layer | Adjacent to an orogenic load; SEDEX and evaporite context. |
| `shelf_context` | coast distance plus continental crust | Shallow marine margin; phosphorite and evaporite context. |
| `craton_proxy` | plate interior, low orogeny activity | A proxy only; yaee has no craton record. |
| `coast_distance=near`, `coast_distance=far` | derived | Present-day coast context, not a paleo-coastline. |

**Structure and hosts.**

| Evidence | Derived from | Meaning and use |
|----------|--------------|-----------------|
| `fault_proximity` | fault layers, `World.Paths` | Near a fault; plumbing context, not ore. |
| `fault_intersection` | two or more fault sets | A dilational site; porphyry and epithermal context. |
| `fold_belt` | fold belt layer | Shortened terrain; structural context. |
| `fold_hinge_proximity` | fold geometry if a layer supplies it | Hinge or limb; BIF enrichment and vein context. |
| `basin_margin` | basin layers | Basin edge; SEDEX and evaporite context. |
| `contact_igneous_sedimentary` | `rock_type` adjacency | The only skarn cue at 25 km; a broad region, not a contact. |
| `unconformity_proximity` | derived surface | Weathering and placer context, if a surface model exists. |

**System and downstream.**

| Evidence | Meaning and use |
|----------|-----------------|
| `depth_band=shallow`, `depth_band=mid`, `depth_band=deep` | Which depth envelope the record was evaluated in; documented in km. |
| `downstream` | The class is secondary and belongs to the weather, erosion, and simulation stages. |
| `weathering` | Residual or supergene process. |
| `groundwater` | The class depends on a water table or descending meteoric water. |
| `needs_climate` | A climate term is missing and would change the potential. |
| `needs_erosion` | An erosion/exposure term is missing. |
| `parent=<class>` | The primary class this downstream record inherits from, for example `parent=porphyry`. |

Three rules make the vocabulary usable:

1. A name states what was observed, not what was concluded: `subduction_front`, never `porphyry_here`.
2. A class name never appears as evidence, except as `parent=<class>` for a downstream record.
3. Adding a name is compatible; renaming or removing one is a breaking change.

## 6. Pitfalls

- **A class is not a commodity.** `porphyry` does not mean copper, and `banded_iron` does not mean iron is available. The client maps classes to commodities and chooses thresholds.
- **Never gate on the sign of elevation.** Ore forms in mountains, basins, seafloors, and cratons. On continental crust, negative elevation can be a rift or an interior basin, not an ocean; on oceanic crust, positive elevation can be an island arc or seamount, not a continent. Use `crust_type`, plate context, and basin context. The layer contract says masks never come from the sign of elevation alone; do not use it as a tie-breaker either.
- **A potential is not a deposit.** A value of 0.9 is favourability, not a 90% chance, not a tonnage, not a grade, and not a reserve. Do not name mines or claim that a deposit exists.
- **Do not define a class by its host.** "Banded iron where sedimentary", "porphyry where igneous", and "chromite where igneous" are circular: the host is the conclusion, not the evidence. Host affinity is one soft factor with a documented null-model floor; independent setting and structure terms carry the rest.
- **Rock type is not lithology, and at depth it is not even known.** `rock_type` is a surface fact: igneous, metamorphic, or sedimentary. It cannot tell limestone from shale, or dunite from granite. Using it as the host at a queried depth of 3 km is an assumption, and the evidence should say so.
- **Depth is queried, not measured from the surface.** Do not compute depth from elevation, and do not assume the surface is the paleosurface. A deposit formed at 3 km can be exposed today or buried deeper.
- **A fault is plumbing, not ore.** Fault proximity raises the chance of a pathway; it says nothing about fluids, metals, or a trap. Never make a fault the only evidence.
- **Do not double-count one system.** A porphyry, its skarn, and its epithermal veins can be one telescoped magmatic-hydrothermal system. Report one class with overprint evidence, or document explicitly that they are depth-separated expressions, rather than three independent deposits.
- **Downstream is a different owner.** Laterite, placer, and supergene depend on climate, groundwater, erosion, and transport. feature-engine must mark them downstream and stop; the simulation module refines them after climate and erosion.
- **Do not dress a proxy as a fact.** Say `craton_proxy`, `arc_proximity`, `basin_context`, not `craton`, `arc`, `basin`. yaee has no craton, arc, or basin record.
- **One-step records have no history.** `SFRN` and `COLL` are snapshots with interval-local IDs; do not animate one record across steps or treat it as an episode.
- **Band-limit the footprint.** A porphyry or VMS footprint is 1–10 km, below the 25 km base spacing. The potential is a regional envelope; a region query at 25 km cannot resolve individual deposits, and should not report one region per conceptual deposit.
- **Potential intensity is not probability.** It is a monotone 0–1 favourability. The threshold is the client's parameter, and a different threshold is a different region set.
- **Depth envelopes must taper.** A hard cutoff at a depth band creates a step in a depth series and a topology jump at a region threshold. Taper to zero inside the band and stay exactly zero outside it.
- **No prose and no restatement in evidence.** `evidence: ["fault_proximity", "rock_type=igneous"]` is useful; `evidence: ["this is a great place for gold"]` is not matchable, and `evidence: ["porphyry"]` restates the class.
- **Determinism.** Seed from the world seed and stable identities, never from map iteration order, the clock, or goroutine scheduling. The same artifact and query must give the same record.

## 7. References

General deposit models and assessment:

- D. P. Cox and D. A. Singer (eds.), *Mineral Deposit Models*. USGS Bulletin 1693, 1986. [doi:10.3133/b1693](https://doi.org/10.3133/b1693) · [USGS Publications Warehouse](https://pubs.usgs.gov/publication/b1693).
- D. A. Singer, V. I. Berger, and B. C. Moring, *Porphyry Copper Deposits of the World: Database and Grade and Tonnage Models, 2008*. USGS Open-File Report 2008-1155. [doi:10.3133/ofr20081155](https://doi.org/10.3133/ofr20081155) · [USGS Publications Warehouse](https://pubs.usgs.gov/publication/ofr20081155).
- G. F. Bonham-Carter, *Geographic Information Systems for Geoscientists: Modelling with GIS*. Pergamon, 1994.

Magmatic-hydrothermal and volcanic-hosted systems:

- R. H. Sillitoe, *Porphyry Copper Systems*. Economic Geology 105(1), 2010, 3–41. [doi:10.2113/gsecongeo.105.1.3](https://doi.org/10.2113/gsecongeo.105.1.3).
- J. W. Hedenquist and J. B. Lowenstern, *The role of magmas in the formation of hydrothermal ore deposits*. Nature 370, 1994, 519–527. [doi:10.1038/370519a0](https://doi.org/10.1038/370519a0).
- S. F. Simmons, N. C. White, and D. A. John, *Geological characteristics of epithermal precious and base metal deposits*. Economic Geology 100th Anniversary Volume, 2005, 485–522.
- J. M. Franklin, H. L. Gibson, I. R. Jonasson, and A. G. Galley, *Volcanogenic massive sulfide deposits*. Economic Geology 100th Anniversary Volume, 2005, 523–560.
- D. L. Leach et al., *Sediment-hosted lead-zinc deposits: A global perspective*. Economic Geology 100th Anniversary Volume, 2005, 561–607.
- A. J. Naldrett, *World-class Ni-Cu-PGE deposits: key factors in their genesis*. Mineralium Deposita 34, 1999, 227–240. [doi:10.1007/s001260050200](https://doi.org/10.1007/s001260050200).
- L. D. Meinert, G. M. Dipple, and S. Nicolescu, *World skarn deposits*. Economic Geology 100th Anniversary Volume, 2005, 299–336.

Sedimentary and weathering systems:

- A. Bekker et al., *Iron Formation: The Sedimentary Product of a Complex Interplay among Mantle, Tectonic, Oceanic, and Biospheric Processes*. Economic Geology 105(3), 2010, 467–508. [doi:10.2113/gsecongeo.105.3.467](https://doi.org/10.2113/gsecongeo.105.3.467).
- J. K. Warren, *Evaporites: A Geological Compendium*. 2nd ed., Springer, 2016.
- G. Bardossy and G. J. J. Aleva, *Lateritic Bauxites*. Developments in Economic Geology 27, Elsevier, 1990.
- R. H. Sillitoe, *Supergene oxidized and enriched porphyry copper and related deposits*. Economic Geology 100th Anniversary Volume, 2005, 723–768.

Class pages with open summaries:

- [Porphyry copper deposit](https://en.wikipedia.org/wiki/Porphyry_copper_deposit) · [Epithermal vein deposit](https://en.wikipedia.org/wiki/Epithermal_vein_deposit) · [Volcanogenic massive sulfide ore deposit](https://en.wikipedia.org/wiki/Volcanogenic_massive_sulfide_ore_deposit) · [Sedimentary exhalative deposits](https://en.wikipedia.org/wiki/Sedimentary_exhalative_deposits)
- [Skarn](https://en.wikipedia.org/wiki/Skarn) · [Chromite](https://en.wikipedia.org/wiki/Chromite) · [Banded iron formation](https://en.wikipedia.org/wiki/Banded_iron_formation) · [Phosphorite](https://en.wikipedia.org/wiki/Phosphorite) · [Evaporite](https://en.wikipedia.org/wiki/Evaporite)
- [Laterite](https://en.wikipedia.org/wiki/Laterite) · [Bauxite](https://en.wikipedia.org/wiki/Bauxite) · [Placer deposit](https://en.wikipedia.org/wiki/Placer_deposit) · [Supergene (geology)](https://en.wikipedia.org/wiki/Supergene_(geology)) · [Gossan](https://en.wikipedia.org/wiki/Gossan)
