# Craton, shield, platform, and intracratonic basin

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

Glossary feature 13.
This document collects generation methods for a height-field layer over a sphere: what each method produces, its inputs and parameters, its cost at on-demand LOD, and how it composes with other layers.
It is a resource for generation ideas, not a record of any implemented layer.

## What it is and its components

### Definitions

- **Craton**: an old, stable domain of continental lithosphere that has maintained long-term stability, often surviving cycles of continental merging and rifting. Cratons sit in plate interiors and are underlain by thick lithospheric roots, about 150–300 km deep. They consist of ancient crystalline igneous and metamorphic basement, sometimes covered by younger sedimentary rocks ([Wikipedia, Craton](https://en.wikipedia.org/wiki/Craton)).
- **Shield**: the part of a craton where that basement is exposed at or near the surface. Shields are broad, low-relief plains with residual hills (inselbergs), not mountain belts.
- **Platform**: the part of a craton where younger, weakly deformed sedimentary cover overlies the basement. Cover is commonly flat-lying to gently dipping and thickens toward basin centres.
- **Intracratonic basin** (cratonic basin, interior cratonic basin, intracontinental sag): a large, long-lived basin inside a craton, away from active margins. It is usually circular, elliptical, or oval in plan and saucer-shaped in section, with only a few kilometres of subsidence over thousands of kilometres and lifetimes exceeding 250 Myr ([Perron et al., 2021](https://hal.sorbonne-universite.fr/hal-03209152v1/preview/bsgf200024.pdf)).
- **Arch**: a broad positive between basins. Arches subside more slowly than basins, may be inverted, and commonly carry condensed sedimentary sections.

### Scales

Values are measured examples, not hard limits.

| Element | Horizontal extent | Vertical extent | Duration |
|---|---|---|---|
| Craton | 1,000–5,000 km | lithospheric root 150–300 km | 10^9 yr |
| Shield / peneplain | 100–2,000 km | relative relief 0.1–0.5 km; inselbergs 0.2–0.4 km | 10^8–10^9 yr |
| Platform cover | 100s–1,000s km | cover 0.1–20 km | 10^8 yr |
| Intracratonic basin | 400–2,000 km across | sediment fill 4–20 km; surface sag much smaller | 100–500 Myr |
| Arch | 100s km | 0.1–1 km relative | same as basins |

Supporting examples: the Michigan basin is nearly circular, 400 km in diameter, 5 km deep, and subsided over more than 200 Myr ([Howell & van der Pluijm, 1996](https://sites.lsa.umich.edu/vdpluijm/wp-content/uploads/sites/1348/2024/09/gsab99.pdf)).
The Congo basin has a roughly 2,000 km wavelength, up to 9 km of sediment infill, 30–45 km crust, and an effective elastic thickness near 101 km ([Downey & Gurnis, 2009](https://tectonics.caltech.edu/publications/pdf/downey_gurnis2009.pdf)).
A compilation of large basins reports areas of at least 0.4×10^6 km², sedimentary histories of at least 250 Ma, and 4–20 km of sediment ([NGU, 2006](https://www.ngu.no/upload/Publikasjoner/Rapporter/2006/2006_081.pdf)).
Cratonic basins typically subside at 5–50 m/Myr ([Perron et al., 2021](https://hal.sorbonne-universite.fr/hal-03209152v1/preview/bsgf200024.pdf)).

### What a height-field generator must produce

1. A **craton domain mask** on continental crust, separate from young orogenic belts.
2. A **low-relief plain** across that domain: relief reduced relative to the surrounding crust, with long-wavelength tilt preserved.
3. A **shield/cover split**: exposed basement with residual hills where cover is thin; smooth platform cover where it is thick.
4. A **basin–arch field**: a few broad saucer bowls separated by broad arches, at more than one wavelength.
5. **Optional reactivation**: low-amplitude nested or cross-cutting bowls and arches, because cratons are not static ([Japsen et al., 2026](https://www.sciltp.com/journals/esrs/articles/2608004905)).

## Generation methods

No public generator was found that synthesizes an intracratonic basin as a named feature.
The closest implementations classify craton/platform provinces, modulate interior relief by distance to active boundaries, and build sedimentary cover as stacked deposits.
The methods below are the primitives that together produce the feature.

| Method | Produces | Detail scale | Inputs | LOD suitability |
|---|---|---|---|---|
| M1 Province classification | categorical craton/platform mask | 1,000+ km | plate state, boundary distance, basement age | O(1); always included |
| M2 Quiet-interior field | interior uplift and noise modulation | 500–2,000 km | distance to collision belts | O(1); always included |
| M3 Warped-Voronoi domains | irregular province patches | 1,000+ km | sphere seeds, 3D noise | O(cells); always included |
| M4 Basin–arch field | saucer bowls, rims, arches | 300–2,000 km | basin centres, radii, depths | O(basins); band by rim width |
| M5 Cratonic planation | low-relief plain | 100–2,000 km | height field, craton mask | closed form O(1); diffusion is pack-time |
| M6 Shield/cover model | basement highs vs. cover | 5–500 km | cover thickness, basement noise | O(1) noise; strata drop first |
| M7 Escarpment/plateau | 1-km scarp, interior plateau | 20–1,000 km | coast distance, plateau mask | O(1); needs width ≥ 2Δ |

**Shared primitives.** fBm sums octaves with gain ½ and normalizes by the amplitude sum; an exponent reshapes the distribution, and rounding produces terraces ([Red Blob Games](https://www.redblobgames.com/maps/terrain-from-noise/)). Domain warping displaces the evaluation point by an fBm vector ([Inigo Quilez](https://iquilezles.org/articles/warp/)). A per-point erosion filter adds gully-like texture to any height function without simulation, and is chunkable and GPU-friendly ([Runevision](https://blog.runevision.com/2026/03/fast-and-gorgeous-erosion-filter.html)). Fractal warp followed by erosion operators and mask-driven detail is the same workflow in a commercial toolchain ([Planetside](https://planetside.co.uk/blog/terrain-techniques-detail-warp-erode/)).

### M1. Province classification from tectonic state and basement age

**Produces.** One categorical province per point: ocean basin, spreading ridge, subduction, craton, orogen, rift, or platform ([CrustalProvince enum](https://github.com/myarichuk/RoguelikeToolkit.World)). It is a domain mask, not a landform.

**Inputs.** Crust type, nearest plate-boundary type, signed orogeny magnitude, number of boundary rings (a proxy for distance to the boundary), and a normalized basement age.

**Rules used by the implementation** (`Geology.Classify` in [RoguelikeToolkit.World](https://github.com/myarichuk/RoguelikeToolkit.World)):

- Oceanic crust: spreading ridge at a divergent boundary, subduction at a convergent one, ocean basin otherwise.
- Continental crust at a convergent boundary with orogeny above `QuietOrogeny`: orogen.
- Continental crust at a divergent boundary with negative orogeny and at most 2 boundary rings: rift.
- Continental crust at least 3 rings from a boundary, with `|orogeny| < QuietOrogeny` and basement age at least `CratonMinAge`: craton.
- Everything else on continental crust: platform.

**Parameters.** `CratonMinAge = 0.55` on a 0–1 age scale (0 young, 1 Archean); `InteriorRings = 3` (the tectonic belt is about 4 rings wide); `QuietOrogeny = 0.05`.

**Basement age.** `age = clamp(0.62 × plateHash(seed, plateId) + 0.38 × FBM(p × 1.6), 0, 1)`: mostly a property of the plate, blended with low-frequency noise so a plate is not uniformly ancient.

**Cost and LOD.** The plate state is a lookup; the noise is one low-frequency FBM evaluation. O(1) per query. The domain is the coarsest term in the stack and should never be dropped.

### M2. Quiet-interior tectonic-activity field

**Produces.** A continuous 0–1 "tectonic activity" field and an interior elevation term. Quiet cratonic interiors become flat and low; collision-backed interiors stay rough and high.

**Inputs.** Distance from mountain-building convergent boundary cells, propagated through land by breadth-first search. The implementation seeds from convergent cells with a stress factor below 0.55 and blocks propagation across ocean, so plates with no convergent boundary edge get zero activity ([planet_heightmap_generation, HEIGHTMAP_REALISM_PLAN.md](https://github.com/raguilar011095/planet_heightmap_generation/blob/main/HEIGHTMAP_REALISM_PLAN.md)).

**Modulation used by the implementation.**

- Interior uplift: `0.06 + activity × 0.16` in normalized height units, i.e. +0.06 for a quiet craton and +0.22 for a collision-backed plateau.
- Noise amplitude: `0.25 + 0.75 × min(1, stressNorm × 4)`, i.e. 25 % of the noise in quiet interiors and full noise near collisions.
- Plateau cells additionally suppress noise by `max(0.30, 1 − activity × 0.60)`.

**Parameters.** `TECTONIC_REACH_BASE = 20` cells, scaled by `sqrt(regionCount / 10000)` so the reach in kilometres stays constant as resolution changes. Stack new effects at 50–60 % of their theoretically correct strength when they multiply with existing terms.

**Cost and LOD.** BFS once at build time over n samples; O(1) per query afterward. The field is smooth and low-frequency, so it survives all but the coarsest LOD.

### M3. Warped-Voronoi craton domains

**Produces.** Irregular, non-convex province patches with organic boundaries, suitable for assigning craton, mobile belt, and platform cells.

**Inputs.** Seed points distributed on the sphere, and a 3D noise vector used to displace the query point.

**Method.** Evaluate nearest seed at the warped point `p + h(p)` instead of `p`. Frozen Fractal uses three simplex-noise instances, one per component, to break straight Voronoi edges, and assigns several small cells to one continent before growing it ([Around the World, Part 1](https://frozenfractal.com/blog/2023/11/2/around-the-world-1-continents)). Inigo Quilez gives the same construction as `f(p + h(p))`, with nested fBm warping `fBM(p + 4·fBM(p + 4·fBM(p)))` ([Warping](https://iquilezles.org/articles/warp/)).

**Parameters.** 8–40 cells on a planet; warp amplitude 0.2–0.5 of the mean cell radius; 3–5 octaves of warping noise; one domain type per cell, or a type field interpolated across cells.

**Cost and LOD.** O(cells) per query by brute force, or O(1) with a spatial index. The pattern is 1,000+ km in scale and belongs at every LOD.

### M4. Basin–arch field

**Produces.** A few broad saucer bowls, optional low rims, and intervening elongated arches. Bowl radii 200–1,000 km; surface sags 0.1–1.5 km; rims and arches 0.1–0.5 km; several nested wavelengths.

**Inputs.** Basin centres placed inside the craton mask and far enough inland; an orientation and axial ratio per basin; a depth, rim height, and rim width; an arch field between basins.

**Shape functions.** For angular distance `a` from the centre and basin radius `r`:

- Bowl: `x = a/r`, `bowl = (1 − x²)²` for `x < 1`, else 0. It is 1 at the centre and reaches 0 at the rim with zero slope, which avoids a cone-shaped dimple.
- Rim: `rim = exp(−0.5·((a − r)/σ)²)`, a Gaussian ring.
- Ellipse: scale the great-circle angle `a` by a bearing-dependent factor from semi-axes A and B: `a_ell = a · sqrt((cos φ / A)² + (sin φ / B)²)`, where φ is the bearing from the centre. This is a tangent-plane approximation, valid for A, B ≪ π.
- Arch: an elongated Gaussian ridge, or the complement of the normalized bowl coverage.

Combine overlapping bowls with a soft maximum rather than a sum; a sum doubles the depth where two basins overlap. Add arch and rim terms separately.

**Parameters from real basins.**

| Quantity | Value | Source |
|---|---|---|
| Michigan basin diameter / fill | 400 km / 5 km | [Howell & van der Pluijm, 1996](https://sites.lsa.umich.edu/vdpluijm/wp-content/uploads/sites/1348/2024/09/gsab99.pdf) |
| Congo basin wavelength / fill | ~2,000 km / up to 9 km | [Downey & Gurnis, 2009](https://tectonics.caltech.edu/publications/pdf/downey_gurnis2009.pdf) |
| Congo sediment accumulation footprint | 1,200 km E–W × 900 km N–S | [Downey & Gurnis, 2009](https://tectonics.caltech.edu/publications/pdf/downey_gurnis2009.pdf) |
| Large-basin fill | 4–20 km | [NGU, 2006](https://www.ngu.no/upload/Publikasjoner/Rapporter/2006/2006_081.pdf) |
| Subsidence rate | 5–50 m/Myr | [Perron et al., 2021](https://hal.sorbonne-universite.fr/hal-03209152v1/preview/bsgf200024.pdf) |
| Arch vs. basin subsidence (model) | 6 vs. 11–12 m/Myr | [Perron et al., 2021](https://hal.sorbonne-universite.fr/hal-03209152v1/preview/bsgf200024.pdf) |
| Arch/basin deviation amplitude (model) | 110–960 m | [Perron et al., 2021](https://hal.sorbonne-universite.fr/hal-03209152v1/preview/bsgf200024.pdf) |
| Effective elastic thickness, Congo | 101 km | [Downey & Gurnis, 2009](https://tectonics.caltech.edu/publications/pdf/downey_gurnis2009.pdf) |

**Surface sag is not fill thickness.** The 4–20 km figures are sedimentary fill, not present-day height-field relief. The visible topographic sag of a cratonic basin is a small fraction of the fill and is commonly a few hundred metres. Use 0.1–1.5 km as a height modifier and keep the fill thickness as a separate strata/bookkeeping parameter.

**Multi-generation.** Real basins have several subsidence styles: trough-shaped, regional tilting over more than 1,000 km, narrow basin-centred, and broad basin-centred, with reactivations and cessations ([Howell & van der Pluijm, 1996](https://sites.lsa.umich.edu/vdpluijm/wp-content/uploads/sites/1348/2024/09/gsab99.pdf)). Arches and basins of different kilometric wavelengths are reactivated through time ([Perron et al., 2021](https://hal.sorbonne-universite.fr/hal-03209152v1/preview/bsgf200024.pdf)). A generator should superimpose 2–3 generations with different centres, orientations, and amplitudes instead of one symmetric saucer.

**Cost and LOD.** O(k) per query for k basins, with k = 2–8. The bowl is smooth; the rim is the sharpest term. Declare the shortest wavelength as about `4σ` of the rim (`2πσ` is the Gaussian's full wavelength) and drop the rim first at coarse spacing; keep the bowl while its radius exceeds the spacing.

### M5. Cratonic planation

**Produces.** A low-relief plain cut across structure, with residual hills. It is the dominant visual character of a shield.

**Inputs.** The incoming height field and a craton mask. Optionally a base-level trend.

**Three implementations.**

1. **Closed-form attenuation** (query-time, O(1)): `z' = z_base + k·(z − z_base)`, with `k` from the mask and `z_base` a very-low-frequency trend. `k = 0.2–0.5` leaves 20–50 % of the short-wavelength relief. This is a low-pass operation and band-limits cleanly.
2. **Exponential erosion decay** (closed form when integrated): Cortial et al. erode continental samples by `z(t + δt) = z(t) − (z(t)/z_c)·ε_c·δt`, which integrates to `z(t) = z(0)·exp(−ε_c·t/z_c)` (Procedural Tectonic Planets, §4.5; local copy `docs/research/papers/2019-Procedural-Tectonic-Planets.pdf`). It removes high ground fastest and converges to a plain.
3. **Diffusion** (pack-time): `∂z/∂t = κ∇²z`, the hillslope-diffusion term of a landscape evolution model ([Fastscape models](https://fastscape.readthedocs.io/en/latest/models.html)). It is not a query-time operation unless precomputed.

**Parameters.** Erosion/diffusion coefficient `κ = 1×10⁻⁶ m²/s` used in the intracratonic-basin geodynamic model ([Perron et al., 2021](https://hal.sorbonne-universite.fr/hal-03209152v1/preview/bsgf200024.pdf)). A Fastscape craton-margin setup uses `K_f = 1×10⁻⁵ m^0.2/yr`, an uplift wave of 20 km/Myr with a half-Gaussian width of 200 km, and a 500 m initial plateau ([Gernon et al., 2024](https://pmc.ncbi.nlm.nih.gov/articles/PMC11306106/)). Long-term cratonic erosion is about 2.5 m/Myr; glacial erosion of shields is limited to tens of metres over the Quaternary ([Gernon et al., 2024](https://pmc.ncbi.nlm.nih.gov/articles/PMC11306106/); [Peneplain](https://en.wikipedia.org/wiki/Peneplain)).

**Pitfalls.** Full flattening removes the residual hills that make a shield read as a shield. Keep 30–50 % of the relief and re-add inselbergs (M6). Planation surfaces are not necessarily level: they may be hilly, may follow lithology, and may be uplifted later ([Planation surface](https://en.wikipedia.org/wiki/Planation_surface)).

**Cost and LOD.** Closed-form attenuation is O(1) and composes as an `Attenuate` mode. Diffusion is pack-time only.

### M6. Shield/cover two-material model

**Produces.** Exposed basement with residual hills where cover is thin, and smooth platform cover with thin strata where it is thick. An escarpment appears at the cover edge.

**Inputs.** A cover-thickness field `C(p)` (low-frequency noise plus basin fill), a basement roughness noise, and a strata pattern keyed on height.

**Rules.**

- `C < C_0` (shield): basement FBM, 0.1–0.5 km relief, plus inselbergs.
- `C > C_0` (platform): cover surface, 20–40 % of basement roughness, plus thin flat-lying strata.
- At `C ≈ C_0`: an escarpment, as a smoothstep of width at least two query spacings.

**Parameters.**

| Quantity | Value | Source |
|---|---|---|
| Inselberg relative height, Finnish Lapland | 200–400 m | [Nenonen et al., 2018](https://geologinenseura.fi/sites/geologinenseura.fi/files/bulletin_vol90_2_239-256_2018_nenonen-etal.pdf) |
| Shield plains elevation | 0–500 m a.s.l. | [Nenonen et al., 2018](https://geologinenseura.fi/sites/geologinenseura.fi/files/bulletin_vol90_2_239-256_2018_nenonen-etal.pdf) |
| Inselberg slope classes | >18° (less pure), >27° (pure) | [Nenonen et al., 2018](https://geologinenseura.fi/sites/geologinenseura.fi/files/bulletin_vol90_2_239-256_2018_nenonen-etal.pdf) |
| Great escarpment height / retreat | ~1 km / ~1 km/Myr | [Gernon et al., 2024](https://pmc.ncbi.nlm.nih.gov/articles/PMC11306106/) |
| Escarpment distance from continent–ocean boundary | mean 336 km, median 333 km | [Gernon et al., 2024](https://pmc.ncbi.nlm.nih.gov/articles/PMC11306106/) |

**Strata.** Houdini's HeightField Strata COP keys layers on height plus noise, with `Strata Size` (layer spacing), `Amplitude`, `Tilt`, `Layers`, `Tilt Variance`, `Seed`, a distortion `baseheight` input, and a `mask` input ([Strata](https://www.sidefx.com/docs/houdini/heightfields_cop/strata.html)). The same recipe works on a sphere: evaluate a tilted, noise-distorted coordinate, quantize it into layers, and mask the result to platform domains. SubsurfaceGen builds sedimentary cover the same way in 3D: stacked `Deposit` packages with interbeds, warped by `Squish`, cut by faults, then structure-oriented smoothing ([SubsurfaceGen](https://arxiv.org/html/2605.30541v1)).

**Cost and LOD.** Two or three noise evaluations plus a strata lookup. O(1) per query. Drop strata first when layer spacing falls below `2Δ`; drop inselbergs next; keep the shield/cover mask as long as the escarpment width exceeds `2Δ`.

### M7. Escarpment and interior plateau

**Produces.** A kilometre-scale escarpment rimming a broad elevated craton interior, with the plateau surface behind it.

**Inputs.** Distance `d` from the coastline or rift margin, and a plateau mask.

**Profile.** `z = z_plateau · smoothstep((d − d_0)/w)`, with `w = 20–100 km`, `d_0` a few hundred km, and `z_plateau = 0.5–1.5 km`. Great escarpments are about 1 km high, thousands of km long, and typically 333 km (median) from the continent–ocean boundary; they retreat inland at about 1 km/Myr ([Gernon et al., 2024](https://pmc.ncbi.nlm.nih.gov/articles/PMC11306106/)).

**Uplift magnitudes.** Removing a 35-km-thick lithospheric keel gives 50–100 m of initial uplift, amplified by erosion to 0.5–1.6 km of total denudation; the isostatic factors are 0.003 for keel thickness to uplift and 0.03–0.04 for uplift to denudation ([Gernon et al., 2024](https://pmc.ncbi.nlm.nih.gov/articles/PMC11306106/)). Measured total exhumation across the South African plateau averages 4.35 km (median 4.06 km) since 180 Ma.

**Cost and LOD.** O(1) with a distance field. The escarpment is the alias-prone part: require `w ≥ 2Δ`, so at 25 km spacing the minimum width is 50 km.

## Practical notes

### Parameter ranges

| Parameter | Range | Notes |
|---|---|---|
| Craton domain radius | 500–2,500 km | use 1,000–2,500 km for a continent-scale shield |
| Basin radius | 200–1,000 km | Michigan 200 km; Congo ~1,000 km |
| Basin surface sag | 0.1–1.5 km | not the 4–20 km fill thickness |
| Basin aspect ratio (sag / radius) | 1/100–1/2,000 | real basins are very flat |
| Sediment fill (bookkeeping) | 4–20 km | separate from height |
| Rim / arch height | 0.1–0.5 km | deviations of 110–960 m are modelled |
| Rim width σ | 30–200 km | sets the band limit |
| Basin count per craton | 2–8 | more at larger craton size |
| Basin spacing | 1.5–3 × radius | keeps bowls distinct |
| Shield relief | 0.1–0.5 km | inselbergs 0.2–0.4 km |
| Inselberg width | 2–20 km | clusters at 20–100 km spacing |
| Platform cover roughness | 20–40 % of basement | flat-lying |
| Strata layer spacing | 0.02–0.2 km | below LOD at 25 km spacing |
| Planation residual | 30–50 % of relief | never 0 |
| Transition width (masks, rims, scarps) | ≥ 50 km | ≥ 2 samples at 25 km spacing |

### Pitfalls

- **Seams and poles.** Evaluate noise at 3D unit directions, never latitude/longitude. Place Voronoi seeds with a normalized Gaussian or Fibonacci distribution on the sphere. A lat/lon grid duplicates the pole rows and has a seam at the antimeridian.
- **Aliasing.** Any step, terrace, rim, or escarpment must have a transition width of at least `2Δ`, where `Δ` is the query spacing. Drop strata whose layer spacing is below `2Δ`. Apply band limits to each component before `max` or `clamp`, because those are non-linear.
- **Overshoot.** Summed overlapping bowls double their depth. Use a soft maximum for bowls, normalize arch weights, and clamp the total modifier to a configured depth. A rim added to a bowl can invert the sign near the edge.
- **Undershoot / over-flattening.** A shield flattened to a plane reads as an artifact. Keep a residual and re-add inselbergs. Keep a long-wavelength tilt so the plain is not level.
- **Mask edges.** Fade over at least two base-world sample spacings (50 km at the 25 km default). Place a basin at least `radius + fade` from the coast; do not cut a basin across a coastline.
- **Scale separation.** Keep at least a factor of two between domain (2,000 km), basin (500 km), rim (100 km), strata (10 km), and texture (1 km). Terms closer than that fight and produce a lumpy result.
- **Craton ≠ flat, and ≠ stable.** Cratons have been buried and exhumed by kilometres, repeatedly ([Japsen et al., 2026](https://www.sciltp.com/journals/esrs/articles/2608004905)). A dead-flat shield is less plausible than one with subdued nested warps.
- **Non-linear stacking.** Start composed effects at 50–60 % of the value they would have in isolation ([HEIGHTMAP_REALISM_PLAN.md](https://github.com/raguilar011095/planet_heightmap_generation/blob/main/HEIGHTMAP_REALISM_PLAN.md)).
- **Sea level.** Interior basins can lie below sea level (the Caspian is the obvious case). Decide whether the layer may push below the world's sea level and clamp if not.

### Composition with the stack

Recommended order, using `Add` and `Attenuate`:

1. `craton_domain`: mask only; contributes no height. It feeds the masks of the layers below.
2. `cratonic_planation` (`Attenuate`, weight 0.3–0.6): flatten short-wavelength relief inside the craton.
3. `intracratonic_basin` (`Add`, signed): bowl and rim generations.
4. `craton_arch` (`Add`, small positive): independent arches, if not folded into 3.
5. `shield_residual` (`Add`, high frequency, masked by thin cover): inselbergs and basement texture.
6. `platform_cover` (`Attenuate`, weight 0.4–0.6, then a faint strata `Add`).

`Attenuate` must come before `Add`: flattening after carving would erase the basin. Every layer's mask should multiply the continental mask, a coast-distance fade, and `(1 − young-orogen mask)`. Do not stack a craton basin on a collision belt.

### LOD

| Term | Shortest wavelength | Drop when |
|---|---|---|
| Craton domain | 1,500–3,000 km | never |
| Basin bowl | 2 × radius | spacing > radius |
| Rim / arch | ~4σ | spacing > 2σ |
| Shield/cover escarpment | 2 × transition width | spacing > width |
| Inselberg | 2 × width | spacing > width |
| Strata layer | 2 × layer spacing | spacing > layer spacing |
| Texture octave | 2 × feature size | per octave |

One feature should hold its bowl and rim together: apply the band limit to both components before the `max`, and never split one feature into separately filtered pieces.

## What yaee gives us to anchor it

The readiness assessment is explicit: for 13a craton, 13b shield, 13c platform, and 13d intracratonic basin the verdict is **insufficient**, even with spatialized fields. A plate is not a craton; a region without recent orogeny is not thereby a craton; elevation is not terrain truth ([tectonic-feature-generation-readiness.md](../../../tectonic-feature-generation-readiness.md)).

| Cue | Where | Legitimate use | Limit |
|---|---|---|---|
| `crust_type` | `ATTR` | hard gate: only continental samples; fade at the coast | per-sample nearest value at ~25 km |
| `thickness` | `ATTR` | weight the craton mask (cratons commonly have 30–45 km crust) | thickness alone does not identify a craton |
| `orogeny_age` | `ATTR` | inverse weight: old or absent orogeny favours a craton candidate | a model class, not a measured age |
| `orogeny_type` | `ATTR` | exclude Andean/Himalayan belts from craton domains | a model class |
| `plate` | `ATTR` | keep one basin inside one plate; orient nothing by it | final plate membership only |
| `elevation` | `ATTR` | weak placement prior only (e.g. prefer an interior low for a basin) | never copy it as terrain |
| Coast distance | derived from `crust_type` | require `radius + fade` inland | inherits the ~25 km sample limit |
| `COLL` centroid/radius | `COLL` | attenuate craton layers near recent collision events | aggregate event, not a boundary |
| `PLAT`, `SFRN`, `TEVT` | sections | no use for this feature | endpoint motion, front snapshots, split traces |

The layer is a **scenario assumption**: it places plausible cratons, shields, platforms, and basins on continental crust. It must never report that yaee detected one.

## Recommended approach for feature-engine

A five-layer stack. The values are starting points for tuning, chosen from the ranges above; the shapes are the defensible part.

| Layer | Mode | Weight | Shape | ScaleKm | LOD |
|---|---|---|---|---|---|
| `craton_domain` | mask | 1 | warped 3D FBM × continental mask × oldness | 2,000 | never dropped |
| `cratonic_planation` | `Attenuate` | 0.5 | `z_base + k(z − z_base)`, k = 0.3–0.5 | 500 | coarse |
| `intracratonic_basin` | `Add` | 1 | 2–4 elliptical bowls + rims, 2 generations | 4σ_rim ≈ 400 | medium |
| `shield_residual` | `Add` | 1 | FBM + inselbergs, masked by cover < 0.4 | 20 | fine |
| `platform_cover` | `Attenuate` (+ optional `Add`) | 0.6 / 0.01 | roughness cut + tilted plane; strata only below 2 km spacing | 100 (strata 10) | fine |

Construction details:

- `craton_domain` = `smoothstep(0.35, 0.65, 0.5 + 0.5·warpedFBM(p × (R/2000 km)))` × `continental` × `(0.5 + 0.5·oldness)`, where `oldness` rises with `orogeny_age` and falls with `orogeny_type` recency. The mask is 0 at the coast and reaches 1 at least 200 km inland.
- `intracratonic_basin`: place centres only where the domain mask exceeds 0.5 and the coast distance exceeds `radius + 200 km`. Draw radii and depths from the seeded hash, with a minimum separation of 1.5 × combined radii. Use 2 generations at 1.0× and 0.5× radius, the second at 0.4× depth and an independent orientation. Bowl `(1 − x²)²`; rim `0.15–0.25 km` with σ = 100 km; combine bowls by soft maximum.
- `shield_residual`: the inselberg field is `max(0, FBM_high − threshold) × coverMask`, with 200–400 m peaks and 5–15 km widths. Cluster it with a separate 50–100 km noise so inselbergs are not uniform.
- `platform_cover`: attenuation 0.2–0.4 inside the thick-cover mask, plus a 10–50 m tilted plane. Strata (`0.01–0.05 km` amplitude, `1–5 km` layer spacing) are masked to platform and added only when the query spacing is below 2 km; at 25 km spacing they alias and must be dropped.

Priorities if the stack must be cut: the domain mask and the basin–arch field carry the recognizability of the feature; the inselberg field carries the shield look; strata are the first to drop.

## References

Opened and used in this document:

- [Wikipedia, Craton](https://en.wikipedia.org/wiki/Craton). Definitions, root depth, shield/platform, cratonic erosion regime.
- [Wikipedia, Peneplain](https://en.wikipedia.org/wiki/Peneplain). Low-relief plains from protracted erosion; peneplain types.
- [Wikipedia, Planation surface](https://en.wikipedia.org/wiki/Planation_surface). Almost-flat surfaces with residual hills.
- [Wikipedia, Inselberg](https://en.wikipedia.org/wiki/Inselberg). Residual hills on shields; morphology.
- [Perron et al., 2021, BSGF](https://hal.sorbonne-universite.fr/hal-03209152v1/preview/bsgf200024.pdf). Intracratonic basin geometry, rates, arches, erosion coefficient.
- [Downey & Gurnis, 2009, JGR](https://tectonics.caltech.edu/publications/pdf/downey_gurnis2009.pdf). Congo basin wavelength, fill, elastic thickness.
- [Howell & van der Pluijm, 1996, GSA Bulletin](https://sites.lsa.umich.edu/vdpluijm/wp-content/uploads/sites/1348/2024/09/gsab99.pdf). Michigan basin scale and subsidence styles.
- [NGU, 2006, large-scale basin study](https://www.ngu.no/upload/Publikasjoner/Rapporter/2006/2006_081.pdf). Cratonic-basin characteristics and global compilation.
- [Gernon et al., 2024, Nature](https://pmc.ncbi.nlm.nih.gov/articles/PMC11306106/). Escarpments, craton erosion rates, exhumation, Fastscape parameters.
- [Japsen et al., 2026, ESRS](https://www.sciltp.com/journals/esrs/articles/2608004905). Episodic km-scale vertical motion of cratons.
- [Nenonen et al., 2018, Bull. Geol. Soc. Finland](https://geologinenseura.fi/sites/geologinenseura.fi/files/bulletin_vol90_2_239-256_2018_nenonen-etal.pdf). Inselberg heights, slopes, shield plains.
- [RoguelikeToolkit.World source](https://github.com/myarichuk/RoguelikeToolkit.World). `Geology.Classify`, basement age, elevation stage.
- [planet_heightmap_generation, HEIGHTMAP_REALISM_PLAN.md](https://github.com/raguilar011095/planet_heightmap_generation/blob/main/HEIGHTMAP_REALISM_PLAN.md). Quiet-craton uplift and noise modulation.
- [Frozen Fractal, Around the World, Part 1](https://frozenfractal.com/blog/2023/11/2/around-the-world-1-continents). Warped Voronoi on a sphere.
- [Inigo Quilez, Warping](https://iquilezles.org/articles/warp/). Domain warping with fBm.
- [Red Blob Games, Making maps with noise functions](https://www.redblobgames.com/maps/terrain-from-noise/). fBm, redistribution, ridged noise, terraces, local evaluation.
- [Houdini, HeightField Strata](https://www.sidefx.com/docs/houdini/heightfields_cop/strata.html). Strata parameters and masking.
- [Fastscape models documentation](https://fastscape.readthedocs.io/en/latest/models.html). Uplift, diffusion, stream power, sediment and stratigraphy.
- [Runevision, Fast and Gorgeous Erosion Filter](https://blog.runevision.com/2026/03/fast-and-gorgeous-erosion-filter.html). Per-point noise-based erosion filter, chunkable and GPU-friendly.
- [Planetside, Terrain Techniques – Detail, Warp, Erode](https://planetside.co.uk/blog/terrain-techniques-detail-warp-erode/). Fractal warp parameters, erosion operators, masks.
- [SubsurfaceGen](https://arxiv.org/html/2605.30541v1). Procedural sedimentary cover as stacked deposits with warping and smoothing.

Local copies, read from `docs/research/` (their HAL links are bot-protected and were not opened):

- Cortial, Peytavie, Galin, Guérin. *Procedural Tectonic Planets.* Computer Graphics Forum 38(2), 2019. `docs/research/papers/2019-Procedural-Tectonic-Planets.pdf`; §4.5 continental erosion used for the exponential decay form.

