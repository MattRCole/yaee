# 04 Subduction system

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

## What it is and its components

A subduction system is a convergent margin where one plate descends beneath another. The feature set is a cross-margin sequence of landforms, not one landform:

| Component | Across-margin position | Typical scale | Optional |
|-----------|------------------------|---------------|----------|
| Trench | at the plate boundary, on the downgoing side | 50–100 km wide; 3–4 km below the surrounding seafloor; up to 11 km below sea level | no |
| Outer rise | seaward of the trench | a few tens of km from the axis; tens of metres high | yes, subtle |
| Accretionary prism | landward of the trench | tens of km to >300 km wide; taper 2.5–12.5° | yes |
| Forearc | between prism and arc | whole trench-to-arc gap is 150–200 km wide | no |
| Forearc basin | within the forearc, behind the prism | basin between the outer-arc high and the arc | yes |
| Volcanic arc | on the overriding plate, 100–300 km from the trench | belt 50–200 km wide; centre spacing peaks at 20–30 km | no, but discontinuous |
| Back-arc basin | behind the arc | up to a few hundred km wide; thousands of km long | yes, frequently absent |

Polarity is fixed by the subduction direction: the trench is on the downgoing side, and the prism, forearc, arc, and back-arc are on the overriding side. In yaee, `SFRN`'s `Normal` points from the downgoing side into the overriding side, so the trench is on `-Normal` and the rest on `+Normal`.

None of the components is mandatory except the trench and the overriding-side setting. Erosive margins, which are over half of convergent margins, have little or no prism; back-arc extension is not obligatory; arcs are discontinuous chains, not walls.

## Generation methods

### M1. Plate-boundary height rules on a sphere

- **Output and detail.** A per-region elevation class on a sphere mesh: mountain at convergent boundaries, coastline at divergent or neutral boundaries, ocean elsewhere. It produces continents and mountain belts but no explicit trench, prism, or arc.
- **Inputs.** A spherical Voronoi or Delaunay mesh; a set of plate seed regions; a movement vector per plate.
- **Key parameters and typical values.** 10–50 plates; random-fill assignment of regions to plates; a convergence threshold of `-0.75` (arbitrary) before mountain growth; land+land and land+ocean convergence grow mountains, ocean+ocean convergence gives only a coastline; divergent boundaries give coastline or ocean.
- **Cost and LOD suitability.** Linear in mesh regions; suitable at any mesh resolution. No subduction-specific state, so it cannot distinguish a trench from a mountain belt.
- **Paper and code.** Amit Patel, [Procedural map generation on a sphere](https://www.redblobgames.com/x/1843-planet-generation/) (2018); code: [redblobgames/1843-planet-generation](https://github.com/redblobgames/1843-planet-generation) (Apache-2.0, JavaScript).

### M2. Spherical tectonic simulation with a subduction uplift profile

- **Output and detail.** Per-sample crust state (type, thickness, elevation, oceanic age, ridge direction, orogeny age/type, fold direction) and a continuous elevation field. Subduction raises the overriding plate over a distance band and lowers the subducting plate into a trench. This is the most complete procedural model found.
- **Inputs.** A sphere triangulation of plates; crust type per sample; geodetic plate motion (rotation axis and angular speed); user-triggered rifting.
- **Key parameters and typical values.** Subduction uplift `u0 = 0.6 mm/y`; maximum plate speed `v0 = 100 mm/y`; subduction distance `rs = 1800 km`; trench elevation `zt = -10 km`; abyssal plain `za = -6 km`; ridge crest `zr = -1 km`; highest continental altitude `zc = 10 km`; time step `δt = 2 My`; planet radius 6370 km.
  The uplift is `ũ_j(p) = u0 · f(d(p)) · g(v(p)) · h(z̃_i(p))`:
  `f` is a piecewise cubic in distance to the front, peaking at a control distance and zero at `rs`; `g(v) = v/v0`; `h(z̃) = exp(z̃²)` with `z̃ = (z_i - zt)/(zc - zt)`, so elevated subducting crust drives more uplift than abyssal crust.
  Elevation updates as `z(t + δt) = z(t) + ũ δt`. Slab pull turns the subducting plate's rotation axis toward the front.
- **Cost and LOD suitability.** O(n) per step in samples. Reported cost per step for 60k–500k sample points (102–35 km resolution): subduction 0.08 s at 102 km, 0.14 s at 78 km, 0.26 s at 50 km, 0.65 s at 35 km (Table 2, planet radius 6370 km). It is a coarse-planet method: 35–500 km detail, not landform-scale relief.
- **Paper and code.** Cortial, Peytavie, Galin, Guérin, *Procedural Tectonic Planets*, Computer Graphics Forum 38(2), 2019, [doi:10.1111/cgf.13614](https://doi.org/10.1111/cgf.13614); local copy `docs/research/papers/2019-Procedural-Tectonic-Planets.pdf`. No public source code found (search, Dec 2026).

### M3. Soft-body plate simulation on one Delaunay mesh

- **Output and detail.** A PTP-inspired variant that keeps one coherent sphere mesh instead of one triangulation per plate. Elevation and plate boundaries evolve from spring-damper forces, slab pull, collisions, and rifting; it targets adaptive detail near coasts and mountains.
- **Inputs.** One Delaunay sphere mesh; per-vertex plate ID, elevation, crust type, velocity, crust age; spring parameters for same-plate edges and boundary-type-specific forces.
- **Key parameters and typical values.** The prototype uses about 2500 triangles and 1300 vertices, roughly 400,000 km² per vertex; it targets 1,000–100,000 km² per vertex near coasts and mountains and about 1,000,000 km² in flat ocean. Convergence resists with a force proportional to convergence speed and plate distance; subduction applies slab pull to the denser plate.
- **Cost and LOD suitability.** Mesh-based and adaptive; interactive at the prototype scale, but edge flips and topology updates are the cost. LOD is natural because the mesh refines where detail is needed.
- **Paper and code.** Florian Oetke, [Plate Tectonics 1](https://second-system.de/2022/03/01/tectonics_1) (2022). The post describes the method and the differences from PTP; no code repository was verified.

### M4. Magma-chamber and volcanism heightmap

- **Output and detail.** A heightmap with island chains along subduction zones. Converging or diverging plates create a magma chamber whose size scales with the interaction; volcanism adds height from it, and erosion removes height by plate age and elevation.
- **Inputs.** Two or more overlapping plates, each with a seed, world offset, and speed; map dimensions; erode factor, volcanism factor, and erosion bias limit.
- **Key parameters and typical values.** Three 0–1 style controls (erosion, volcanism, bias limit); map sizes 10–1000, with 200×200 practical; defaults produce terrain over about 400–1000 simulated years; two converging plates by default. No physically calibrated units are given.
- **Cost and LOD suitability.** Pairwise plate checks make the cost grow with the square of the plate count; the README names this as a limitation. It is a 2D heightmap, not a sphere, and it has no band-limited LOD.
- **Paper and code.** FioDev, [Procedural-Tectonics](https://github.com/FioDev/Procedural-Tectonics) (Unity, public repository, 6 stars). No paper.

### M5. Discrete volcanic-centre placement along an arc front

- **Output and detail.** A set of volcanic centres along an arc front, each with a position, and optionally an edifice height and radius. It produces the chain of cones, not the arc ridge.
- **Inputs.** An arc-front polyline (or the overriding-side offset from a subduction front); a spacing distribution; a per-centre random source.
- **Key parameters and typical values.** Mariana front: 76 edifices over 1370 km, grouped into 60 centres; 4.4 centres per 100 km, 1.9 active per 100 km; spacing histogram peaks at 20–30 km with a long tail and no evidence of regular spacing; active centres lie 80–230 km above the subducting slab, and a quarter lie behind the front. Global arc-to-trench distances are 100–300 km, with a GVP-based mean of 287 km, median 281 km, mode 181 km, and standard deviation 161 km.
- **Cost and LOD suitability.** O(k) in the number of centres. Individual centres are 20–35 km apart, so they alias unless query spacing is below about 10–15 km; at 25 km spacing, render the arc as a continuous ridge and drop the cones by band limit.
- **Paper and code.** E. T. Baker et al., *Hydrothermal activity and volcano distribution along the Mariana arc*, JGR 113, B08S09 (2008), [doi:10.1029/2007JB005423](https://doi.org/10.1029/2007JB005423) (publisher page returned 403 when checked); the data are summarized at [NOAA PMEL](https://pmel.noaa.gov/eoi/PlumeStudies/mariana-arc). Arc-trench distances: [EarthByte](https://www.earthbyte.org/calculating-arc-trench-distances-using-the-smithsonian-global-volcanism-project-database/). No public code found for the centre-placement statistics; they are easy to reimplement from the histogram.

### M6. Cross-margin analytic profile stack

- **Output and detail.** A signed distance field from the front, evaluated as a sum of compact-support profiles: trench V, outer rise, prism wedge, forearc basin, arc ridge, and back-arc basin. Each component has its own width and amplitude, so detail is controlled independently.
- **Inputs.** Front polyline with a normal; distance to the front in km; overriding crust type; convergence speed; optional flags for accretion and back-arc extension.
- **Key parameters and typical values.** Trench: 50–100 km wide, 3–4 km below the surrounding seafloor, inner slope 8–20°, outer slope about 5°, outer rise tens of metres high a few tens of km seaward. Prism: taper 2.5–12.5° at equilibrium, observed from >15° to <4° as incoming sediment thickens from 1 to 7 km; 50–60 km wide off Chile; 125 km wide and up to 10 km thick at 15°32′N Barbados, >300 km wide farther south. Forearc: 150–200 km from trench to arc; the Mariana forearc at 18°N is about 200 km, with the back-arc spreading axis about 300 km from the trench. Arc: 50–200 km wide volcanic zone; slab beneath the arc is 60–173 km deep (about 130 km at 18°N Mariana; global mean about 105 km). Back-arc: at most a few hundred km wide, thousands of km long; spreading from a few cm/y (Mariana Trough) to 15 cm/y (Lau); on Earth it favours slabs older than 55 Ma and dips steeper than 30°, but that is a tendency, not a rule.
- **Cost and LOD suitability.** O(1) per profile per query after a per-sample distance field is built (O(n) once). Excellent for LOD: trench and prism shortest wavelengths are tens of km; the arc ridge is 100–200 km; cones are 20–35 km; back-arc is 100–300 km. Each component can declare its own band limit.
- **Paper and code.** Real-world parameter sources: [Oceanic trench](https://en.wikipedia.org/wiki/Oceanic_trench), [Accretionary wedge](https://en.wikipedia.org/wiki/Accretionary_wedge), [Forearc](https://en.wikipedia.org/wiki/Forearc), [Volcanic arc](https://en.wikipedia.org/wiki/Volcanic_arc), [Back-arc basin](https://en.wikipedia.org/wiki/Back-arc_basin), [USGS subduction introduction](https://www.usgs.gov/special-topics/subduction-zone-science/science/introduction-subduction-zones-amazing-events), [Frontiers Mariana forearc](https://frontiersin.org/journals/earth-science/articles/10.3389/feart.2026.1929806/full), Ranero et al. on the Chile margin ([Springer chapter](https://link.springer.com/chapter/10.1007/978-3-540-48684-8_5), paywalled), and the [Barbados prism ODP report](https://www-odp.tamu.edu/publications/156_IR/VOLUME/CHAPTERS/ir156_02.pdf). No single paper defines the stack; it is a composition of the observed ranges.

### M7. Erosion finish

- **Output and detail.** A fluvial-eroded surface from an uplift field. Used after the tectonic stack, it carves valleys, integrates the trench–arc relief, and removes the smooth analytic look.
- **Inputs.** An uplift map (the subduction profile), an initial elevation, a drainage/stream graph, erosion coefficients, and a boundary mask.
- **Key parameters and typical values.** Stream-power erosion with `m/n` constrained by slope and drainage area; Cordonnier et al. use a maximum tectonic uplift of `5×10⁻⁴ m/y` in their experiments. Tzathas et al. use `u = 10⁻³ m/y`, `k = 2×10⁻⁵ m^(1−2m)/y`, `m = 0.4`, and `p = 1 m/y` in their tests.
- **Cost and LOD suitability.** Iterative and pack-time, not query-time; the analytical method is much faster than time stepping. Erosion detail is below the tectonic scale, so run it at the finest spacing the artifact will be queried at, and band-limit it afterwards.
- **Paper and code.** Cordonnier et al., *Large Scale Terrain Generation from Tectonic Uplift and Fluvial Erosion*, CGF 35(2), 2016, [doi:10.1111/cgf.12820](https://doi.org/10.1111/cgf.12820); local copy `docs/research/papers/2016_cordonnier.pdf`. Tzathas et al., *Physically-based analytical erosion for fast terrain generation*, CGF 43(2), 2024, [doi:10.1111/cgf.15033](https://doi.org/10.1111/cgf.15033); local copy `docs/research/papers/Analytical_Terrains_EG.pdf`; code: [gitlab.inria.fr/landscapes/analytical-terrains](https://gitlab.inria.fr/landscapes/analytical-terrains) (page bot-protected when checked).

## Practical notes

### Parameter ranges

| Quantity | Range | Source |
|----------|-------|--------|
| Subduction rate | 2–8 cm/y (20–80 km/My) | USGS |
| Trench width | 50–100 km | Oceanic trench |
| Trench depth below surrounding seafloor | 3–4 km | Oceanic trench |
| Trench depth below sea level | 7–11 km | Oceanic trench, USGS |
| Inner trench slope | 8–20° | Oceanic trench |
| Outer trench slope | ~5° | Oceanic trench |
| Prism taper | 2.5–12.5°; >15° to <4° | Accretionary wedge |
| Prism width | 50–60 km Chile; 125–300 km Barbados | Ranero et al.; ODP |
| Forearc width | 150–200 km | Frontiers |
| Arc–trench distance | 100–300 km; mode 181 km; mean 287 km | EarthByte |
| Arc belt width | 50–200 km | Volcanic arc |
| Volcano spacing | peak 20–30 km; 4.4 centres/100 km | PMEL |
| Slab depth under arc | 60–173 km; ~105 km global mean | Volcanic arc; Frontiers |
| Back-arc width | up to a few hundred km | Back-arc basin |
| Back-arc spreading rate | a few cm/y to 15 cm/y | Back-arc basin |

### Pitfalls

- **Seams and poles.** Work on unit vectors with geodesic distances or mesh-graph distances. A latitude/longitude grid concentrates samples at the poles and seams at the antimeridian. A closed front that crosses either must stay one polyline; splitting it creates a false gap and a visible ridge.
- **Polarity.** `SFRN.Normal` points from the downgoing side into the overriding side. Putting the trench on the normal side inverts the whole system. When `Normal` is unavailable (`Flags` bit clear), derive the side from the tangent and the local plate rotation, or skip that vertex.
- **Aliasing.** yaee's default sample spacing is 25 km. Volcano spacing (20–35 km) and the trench (50–100 km) are at or below that. Band-limit: at 25 km, a trench is a broad trough, the arc is a ridge, and individual cones must be dropped. Do not sample a 20 km-spaced cone field on a 25 km grid and expect a chain.
- **Over- and under-shooting.** Clamp each component to its stated range and use `max`/`min` deliberately. Do not add prism uplift inside the trench, and do not stack two positive profiles (arc ridge plus cones) without normalizing. A trench is relative to the local seafloor, not an absolute `-10 km`: yaee's `trench_elevation_km` is a configured lower bound, and its actual trench profile is a compact-support quadratic over 150 km.
- **Snapshot discontinuity.** `SFRN` records are independent per-step snapshots with interval-local IDs; there is no cross-step continuity and no episode identity. Use the latest interval, or merge adjacent intervals by participant identity and proximity with hysteresis. Never animate one record across steps as if it were a track.
- **Degenerate geometry.** A record may be a single vertex, open, or closed. Treat a single vertex as a point with a synthesized tangent, not a line. Closed records do not repeat the first vertex.
- **Double counting.** Several records in one interval can share vertices or abut. Merge by proximity before building the distance field, or the trench deepens twice at the join.
- **Distance through the plate.** yaee measures subduction uplift through the overriding plate. A plain geodesic distance can cross a plate boundary or land; if that matters, restrict the search to the overriding plate or accept the smoothing.
- **Optional components.** Do not always add a prism (over half of margins are erosive), and do not always add a back-arc basin. Gate them on flags: sediment/accretion context, overriding crust type, and relative extension.
- **Arc regularity.** Volcano spacing is irregular and clustered, with a long tail; a regular comb looks artificial. A quarter of centres can sit behind the front.
- **Composition order.** Trench first (negative), then prism/forearc, then arc, then back-arc. Use attenuation for back-arc extension and for cutting the trench into earlier relief. Erosion last. Stack order matters because attenuation is not commutative.
- **Continental vs. oceanic overriding plate.** A continental overriding plate gives an Andean-style arc and a thicker, higher arc; an oceanic one gives an island arc with a narrower belt. Use `crust_type`, not the elevation sign.

## What yaee gives us to anchor it

| Cue | Where | Use | Limit |
|-----|-------|-----|-------|
| Front vertices, `Normal`, `Tangent`, `NormalSpeed`, `TangentialSpeed` | `SFRN`, `World.SubductionFrontHistory` | Spine of the system; polarity; amplitude from convergence speed | One-step snapshot; no track, slab, or trench geometry |
| `trench_elevation_km`, `abyssal_elevation_km` | `META/config` | Depth datum for the trench relative to the seafloor | Scalar bounds, not a profile |
| `subduction_distance_km`, `subduction_uplift_km_per_my`, `max_plate_speed_km_per_my` | `META/config` | Across-margin widths and uplift scale | Global model settings, not local events |
| `radius_km`, `sample_spacing_km` | `META/config` | Convert angular distances to km; band limit | Spacing is native sample scale |
| `crust_type` | `ATTR` | Continental vs. oceanic overriding style; prism likelihood | A material class, not a margin type |
| `oceanic_age` | `ATTR` | Slab-age proxy when choosing back-arc tendency | YAEE model age, not measured slab age |
| `orogeny_type` = 1, `orogeny_age`, `uplift`, `rock_type` | `ATTR` | Independent corroboration of overriding-side response; mask shaping | Simplified model classes, not arc or volcanic records |
| Final plate motion | `PLAT`, `PMOT` | Overriding/downgoing relative motion for back-arc extension | Endpoint/per-step rotations; no boundary assignment without `plate` |

The readiness assessment's verdict is **partial cue only** for the subduction zone and trench, **partial cue only** for a broad forearc and for a YAEE arc-related zone, and **insufficient** for the prism, volcanic arc (as volcanoes), and back-arc basin. Treat `SFRN` as a front cue that seeds a stylized construct, not as a geological subduction system.

## Recommended approach for feature-engine

Build the system as a shared front context plus a small family of band-limited layers, not as one opaque feature.

1. **Front context.** Take the latest `SFRN` interval. Merge records by stable participant pair and proximity. Order vertices with the record's tangent. Build segments `(a, b)` with a per-segment normal (the record normal, or the segment's great-circle normal oriented by the majority normal). Compute for each yaee sample the nearest segment and a signed distance `s` in km: positive on the overriding side (`dot(position - foot, normal) > 0`), negative on the downgoing side. Cache this once per artifact.
2. **Trench layer.** `-A_t · exp(-(s / w_t)²)` for `s < 0`, with `w_t = 30–50 km`, `A_t = 3–4 km`, plus a small outer rise `+A_r · exp(-((s + d_r) / w_r)²)` with `d_r = 80–120 km`, `A_r = 0.2–0.5 km`. Clamp to the seafloor datum. This is the highest-frequency component.
3. **Prism layer.** A wedge `A_p · smoothstep(0, w_p, s) · (1 - smoothstep(w_p, w_p + 20, s))`, `w_p = 30–100 km`, `A_p = 1–3 km`, enabled only when the accretion flag is set and preferably only on continental or thick-crust margins. Taper noise below the band.
4. **Forearc layer.** A shallow basin and outer-arc high between prism and arc: a negative Gaussian centred at `s_f ≈ 0.5 · (w_p + d_a)`, `w_f = 40–80 km`, `A_f = 0.5–1.5 km`, with a low positive rim at its seaward edge.
5. **Arc ridge and cones.** A broad ridge `A_a · exp(-((s - d_a) / w_a)²)`, `d_a = 100–300 km` (default 180), `w_a = 50–100 km`, `A_a = 1–3 km`. On top, seed centres along the front with irregular gaps drawn from a heavy-tailed distribution (median 20–35 km, minimum 10–15 km), each a compact cone `A_i · (1 - (x / r_i)²)²` with `r_i = 15–30 km`, `A_i = 1–3 km`. Emit cones only when the query spacing is below about 10–15 km; otherwise the ridge alone.
6. **Back-arc layer.** If the overriding plate is extending relative to the arc (from `PMOT`/`PLAT` or a slab-rollback flag), attenuate a band at `s ≈ d_a + 150–300 km` and add a subdued spreading ridge and basin floor. Skip it when the cue is absent.
7. **Modulation and masks.** Scale amplitudes by `clamp(NormalSpeed / max_plate_speed, 0, 1)` and by crust type. Mask from front distance and world context; never from the sign of elevation alone. A zero mask returns a zero modifier.
8. **Band limiting.** Give each component its own shortest wavelength: trench ~60–100 km, prism ~60–200 km, arc ridge ~100–200 km, cones ~30–60 km, back-arc ~200–600 km. The composer then drops components below the query band.
9. **Determinism.** Seed from the world seed, the stable participant identities, and the vertex index, not from map iteration order or the clock.
10. **Tests.** Mask selects only near the front; zero mask gives zero; polarity is correct (trench negative on the downgoing side, arc positive on the overriding side); a closed front crossing the antimeridian is continuous; a coarse query drops cones; the same seed gives the same output.

## References

1. Y. Cortial, A. Peytavie, E. Galin, E. Guérin. *Procedural Tectonic Planets.* Computer Graphics Forum 38(2), 2019. [doi:10.1111/cgf.13614](https://doi.org/10.1111/cgf.13614). Local: `docs/research/papers/2019-Procedural-Tectonic-Planets.pdf`. No public code found.
2. G. Cordonnier, J. Braun, M.-P. Cani, B. Benes, E. Galin, A. Peytavie, E. Guérin. *Large Scale Terrain Generation from Tectonic Uplift and Fluvial Erosion.* Computer Graphics Forum 35(2), 2016. [doi:10.1111/cgf.12820](https://doi.org/10.1111/cgf.12820). Local: `docs/research/papers/2016_cordonnier.pdf`.
3. P. Tzathas, B. Gailleton, P. Steer, G. Cordonnier. *Physically-based analytical erosion for fast terrain generation.* Computer Graphics Forum 43(2), 2024. [doi:10.1111/cgf.15033](https://doi.org/10.1111/cgf.15033). Local: `docs/research/papers/Analytical_Terrains_EG.pdf`. Code: [gitlab.inria.fr/landscapes/analytical-terrains](https://gitlab.inria.fr/landscapes/analytical-terrains) (bot-protected when checked).
4. Amit Patel. [Procedural map generation on a sphere.](https://www.redblobgames.com/x/1843-planet-generation/) Red Blob Games, 2018. Code: [redblobgames/1843-planet-generation](https://github.com/redblobgames/1843-planet-generation).
5. Florian Oetke. [Plate Tectonics 1.](https://second-system.de/2022/03/01/tectonics_1) SecondSystem, 2022.
6. FioDev. [Procedural-Tectonics.](https://github.com/FioDev/Procedural-Tectonics) Unity demonstration, public repository.
7. E. T. Baker et al. *Hydrothermal activity and volcano distribution along the Mariana arc.* JGR 113, B08S09, 2008. [doi:10.1029/2007JB005423](https://doi.org/10.1029/2007JB005423). Summary: [NOAA PMEL](https://pmel.noaa.gov/eoi/PlumeStudies/mariana-arc). The publisher full-text page returned 403 when checked.
8. [Oceanic trench.](https://en.wikipedia.org/wiki/Oceanic_trench) Wikipedia.
9. [Accretionary wedge.](https://en.wikipedia.org/wiki/Accretionary_wedge) Wikipedia.
10. [Forearc.](https://en.wikipedia.org/wiki/Forearc) Wikipedia.
11. [Volcanic arc.](https://en.wikipedia.org/wiki/Volcanic_arc) Wikipedia.
12. [Back-arc basin.](https://en.wikipedia.org/wiki/Back-arc_basin) Wikipedia.
13. [USGS: Introduction to Subduction Zones.](https://www.usgs.gov/special-topics/subduction-zone-science/science/introduction-subduction-zones-amazing-events) USGS Subduction Zone Science, 2020.
14. [Calculating arc-trench distances using the Smithsonian Global Volcanism Project database.](https://www.earthbyte.org/calculating-arc-trench-distances-using-the-smithsonian-global-volcanism-project-database/) EarthByte, 2016. Cites Dickson (1973) for 100–300 km.
15. R. J. Stern et al. *ROVing in the deep: tectonic and magmatic complexities of the Challenger Deep forearc segment, Southern Mariana convergent margin.* Frontiers in Earth Science 14, 2026. [Link](https://frontiersin.org/journals/earth-science/articles/10.3389/feart.2026.1929806/full). Forearc width 150–200 km; Mariana 18°N profile.
16. C. R. Ranero, R. von Huene, W. Weinrebe, C. Reichert. *Tectonic Processes along the Chile Convergent Margin.* In *The Andes*, Springer, 2006, pp. 91–121. [doi:10.1007/978-3-540-48684-8_5](https://link.springer.com/chapter/10.1007/978-3-540-48684-8_5). Paywalled; abstract gives 50–60 km wide prisms.
17. Shipboard Scientific Party. *Structural setting of the Leg 156 area, northern Barbados Ridge accretionary prism.* ODP Initial Reports 156, 1995. [PDF](https://www-odp.tamu.edu/publications/156_IR/VOLUME/CHAPTERS/ir156_02.pdf). Prism 125 km wide and up to 10 km thick at 15°32′N; <200 km wide north of the Tiburon Rise, >300 km south.
