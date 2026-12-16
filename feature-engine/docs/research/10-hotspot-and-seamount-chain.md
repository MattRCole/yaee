# 10. Hotspot, volcanic edifice, and seamount chain

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

Research note for feature-engine.
It records how other systems generate the feature; it is not a claim that yaee records a hotspot, a plume, or a volcano.
Units are km and My.

## 1. What it is and its components

A **hotspot** is an intraplate magmatic source. A **seamount** is an isolated submarine volcanic edifice; a **volcanic island** is one that reaches sea level; a **guyot** is a flat-topped drowned one; an **atoll** is a reef-capped one with a lagoon. A **hotspot track** or **seamount chain** is an age-progressive line of such edifices left on a moving plate.

Not every seamount chain is a hotspot track. Chains also form near ridges, at ridge-transform intersections, and along propagating lithospheric cracks; some are not age-progressive at all ([Seamount chains and hotspot tracks, 2023](https://www.sciencedirect.com/science/article/pii/S1674987123001263); [Winterer, 2003](https://www.mantleplumes.org/Abstracts/WintererNice2003.html); [Hieronymus & Bercovici, 2000](https://www.sciencedirect.com/science/article/pii/S0012821X00002272)). The hotspot model is the one that produces the recognizable "chain with a bend" look, so it is the primary model here, with the others used for variety.

| Component | Meaning | Generator representation |
|---|---|---|
| Source | Persistent melting anomaly | Point `H` on the sphere, plus a flux scalar and optional drift |
| Swell | Broad uplift around the source | Smooth, elongated dome field, decaying downstream |
| Track | Locus of plate surface that passed over the source | Curve `p(t)` with a monotone age `t` |
| Edifice | One volcanic construct | Record: centre, basal radius, height, flatness, crater radius/depth, azimuth, age |
| Chain | Ordered edifices | Array sorted by along-track position or age |
| Post-volcanic stage | Subsidence, wave planation, reef growth | Per-edifice transforms applied before the height is returned |

For fantasy use the four visually diagnostic components are: a **line or arc of separate highs**, a **size gradient away from the active end** (common but not universal), a **bend**, and **flat-topped old members**. The swell is optional but makes the chain read as one system rather than unrelated bumps.

## 2. Generation methods

| # | Method | Produces | Inputs | Cost and LOD fit | Source |
|---|---|---|---|---|---|
| 2.1 | Track from plate rotations | Chain centre line with age | Source point, plate identity, rotation history | Build `O(intervals)`; query `O(1)` | GPlately; pygplates |
| 2.2 | Bend and speed parameterization | Two-arc chain with a bend | Start point, two poles/rates, bend age | `O(1)`; analytic | This note (calibrated to Hawaii) |
| 2.3 | Edifice population | Discrete centres and sizes | Track, spacing process, size distribution | Build only | Poisson disc; Azgaar |
| 2.4 | Edifice profiles | Local height of one volcano | Centre, radius, height, flatness, crater | `O(1)` per edifice | GMT; GRASS; s&box |
| 2.5 | Cluster noise | Volcanic field without age order | Noise, cell size, threshold | `O(27)` per query | Worley noise |
| 2.6 | Swell, subsidence, drowning | Broad rise and island/guyot/atoll stage | Age, seafloor age, sea level, latitude | `O(1)` per edifice | Parsons-Sclater; Huppert; Tasmantid |
| 2.7 | Alternative mechanisms | Non-hotspot or branching chains | Track curve or stress direction | Same as 2.1-2.2 | Winterer; Hieronymus; Beutel |
| 2.8 | Feature curves and profiles | Whole landform from a sparse curve | Curve, cross-profile, diffusion | Pack-time global; local profile | Hnaidi; GIGL |

### 2.1 Track from plate rotations

**Produces:** the chain's centre line and the age at every point, before any edifice is placed. Detail is set by the time sampling, not by the terrain mesh.

**Method.** Hold the source fixed in the global frame at direction `H`. If `Q(t)` is the rotation that maps a plate-attached point at time `t` to its present position, the plate point over the source at time `t` is

```text
p(t) = Q(t)⁻¹ · H
```

so the track is the inverse of the plate motion, and the edifice age is `age = T_present − t`.

With a reconstruction model this is a standard **motion path** or **hotspot trail** ([GPlately motion-path notebook](https://gplates.github.io/gplately/latest/notebook-html/09-CreatingMotionPathsAndFlowlines.html); [pygplates motion-path/flowline example](https://gplates.github.io/GPlates/pygplates/stable/sample-code/pygplates_calculate_velocities_of_motion_path_and_flowline_seed_points.html); [Wessel, 2008](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1029/2008GC002058)). GPlately's `PlateReconstruction.create_motion_path` is the open-source implementation ([GPlates/gplately](https://github.com/GPlates/gplately)). Chase derives the same trail geometry directly from filtered seamount bathymetry, with age-distance fits along it ([Chase, 2022](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1029/2021GC010225)).

With yaee's `PMOT` intervals the same replay is exact. An interval `q_k` maps its start to its end ([`PlateMotionInterval`](../../../world.go) in yaee):

```text
p(t_start) = rotate(conjugate(q_k), p(t_end))
```

For sub-step positions, slerp from identity to `q_k`:

```text
θ = 2·acos(q_k.w)
q_k(f) = ( cos(fθ/2), sin(fθ/2)·axis(q_k) )
p(t_start + f·Δt) = rotate(conjugate(q_k(f)), p(t_end))
```

This is exact under yaee's own model, which advances each step by a constant angular speed about the step-start axis.

**Inputs:** source direction `H`; one stable plate identity; a time range; a sub-step.
**Key parameters:** `H`; `plate_label` (a final plate label from `AttrPlate` mapped through `PlateLineage.FinalPlates`); `max_age_my`; `substep_my`.
**Cost and LOD:** build `O(M)` for `M` motion intervals; query `O(1)` on a precomputed polyline. The track is one-dimensional, so it simplifies by resampling at the query spacing or by Douglas-Peucker with tolerance `Δ`. Age is stored per vertex and is monotone only while the plate does not reverse.

**Pitfalls:** over a 250 My run at 100 km/My a track can travel 25,000 km and wrap around the sphere, overlapping itself. Cap by age or length and de-duplicate overlapping stations. A plate identity disappears at accretion or merges into a child at a split; the replay must stop or switch identity explicitly, and there is no split geometry to say which child inherits the source.

### 2.2 Bend and speed parameterization

**Produces:** a stylized chain with no motion history: one arc before a bend, another after it.

```
p(age) = rotate(axis_before, -ω_before·age) · H      age <  age_bend
p(age) = rotate(axis_after,  -ω_after·(age-age_bend)) · p(age_bend)
```

**Earth values for calibration** ([Torsvik et al., 2017](https://www.nature.com/articles/ncomms15660); [O'Connor et al., 2013](https://agupubs.onlinelibrary.wiley.com/doi/10.1002/ggge.20267); [Duncan et al., 2004](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1029/2004GC000704)):

| Quantity | Value |
|---|---|
| Hawaiian-Emperor chain length | ~6,000 km |
| Age span | ~80-85 Ma (oldest Emperor) to 0 |
| Bend | ~60° at ~47 Ma |
| Age progression, central segment | 57 ± 2 km/My between ~57 and 25 Ma |
| Age progression, young end | faster since at least 15 Ma; ~80-100 km/My |
| Age progression, northern Emperor | ~50 km/My |
| Plate rate implied by 0.72°/Ma | ~80 km/My |

The bend is not purely plate motion. Estimates split it roughly into a 30-35° plate-motion change and 25-30° of plume drift ([Hu et al., 2021](https://www.nature.com/articles/s41561-021-00862-6); [Bend dynamics, 2025](https://www.pnas.org/doi/10.1073/pnas.2510972122); [Torsvik et al., 2017](https://www.nature.com/articles/ncomms15660)). For fiction, either explanation gives the same shape; the plume-drift version lets a bend appear without a plate-motion change. Data-assimilation models fit the observed ages and paleolatitudes with a moving plume and plume-lithosphere interaction, not a fixed source ([The role of plume-lithosphere interaction, 2024](https://www.nature.com/articles/s41467-024-51055-9)).

**Cost and LOD:** `O(1)` per query; ideal for on-demand evaluation and for a coarse LOD, because the two arcs are analytic. It has no code dependency.

### 2.3 Edifice population along the track

**Produces:** discrete volcano centres and sizes along the track, rather than a continuous ridge.

Three placement schemes, in increasing realism:

1. **Fixed spacing with jitter.** One station every `s` km, cross-track offset `±j`, along-track offset `±0.4s`. Cheap and sufficient for a readable chain.
2. **Poisson process along arc length.** Inter-arrival `−s·ln(1−u)`; gives clustered and sparse stretches. Jordan et al. model the seamount ensemble as Poissonian for abundance statistics, while noting that the real spatial distribution is not ([Jordan et al., 1983](https://agupubs.onlinelibrary.wiley.com/doi/abs/10.1029/JB088iB12p10508)).
3. **Parent-daughter clusters.** A few shield centres, each with 2-5 small cones within 1-3 radii. This is what a volcanic field looks like, and it is what Azgaar's heightmap template approximates with repeated `Hill` operations of decreasing size ([Azgaar heightmap templates](https://github.com/Azgaar/Fantasy-Map-Generator/blob/master/src/data/heightmap-templates.ts)).

**Size-frequency.** For the global seamount population the cumulative number above height `H` is exponential:

```text
ν(H) = ν₀ · exp(−βH)
radius form (Jordan et al.): ν(R) = ν₀ · exp(−αR)
  ν₀ ≈ 4 × 10⁻⁹ m⁻²,  α ≈ 6.3 × 10⁻⁴ m⁻¹
with h = ξ·r and ξ ≈ 0.21:  β = α/ξ ≈ 3.0 × 10⁻³ m⁻¹
characteristic height 1/β ≈ 330 m
```

([Jordan et al., 1983](https://agupubs.onlinelibrary.wiley.com/doi/abs/10.1029/JB088iB12p10508); the height form follows from the radius form with the shape ratio of [Smith, 1988](https://sciencedirect.com/science/article/pii/0012821X88901434)). About 125,000 seamounts taller than 1 km are predicted globally, and speculatively 25 million taller than 100 m ([Wessel et al., 2010](https://tos.org/oceanography/assets/docs/23-1_wessel.pdf)).

A hotspot chain is biased to the large tail: do not draw every edifice from the global exponential, or almost all will be < 500 m. Use a mixture, for example 80 % exponential with mean 0.3 km and 20 % shields with height 1-4 km, or draw from the exponential conditioned on `H > 1 km`.

**Shape relations** ([Smith, 1988](https://sciencedirect.com/science/article/pii/0012821X88901434); [Gevorgian et al., 2023](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2022EA002331)):

| Ratio | Value | Meaning |
|---|---|---|
| `h / r_base` | 0.21 ± 0.08 | Small Pacific seamounts, truncated-cone fit |
| flatness `f = r_top / r_base` | 0.31 ± 0.18 (0.21 ± 0.03 in the earlier fit) | 0 is a point, 0.7 a broad plate |
| slope `φ` | ~15° | `tan φ = 2h/(d_base − d_top)` |
| Gaussian `σ / h` | ~2.4 | 739 well-surveyed seamounts |

`h/r = 0.21` is a small-seamount average. Large shields and guyots are broader, so a chain that mixes small cones and large shields needs two ratios, not one; use a lower ratio (practical range 0.05-0.15) for the shields.

**Cost and LOD:** stations are computed once. Per query the cost is the number of nearby stations; a chain of 100-1000 stations needs an index (spherical grid, or a bounding-cap hierarchy along the track) or a scan, which is still cheap at these counts.

### 2.4 Edifice profile functions

**Produces:** the local height contribution of one edifice.

Let `u = d / r₀`, where `d` is the angular distance from the centre times the radius, and `r₀` is the basal radius. The profiles used by GMT `grdseamount` ([documentation](http://docs.generic-mapping-tools.org/latest/supplements/potential/grdseamount.html); [source `grdseamount.c`](https://raw.githubusercontent.com/GenericMappingTools/gmt/master/src/potential/grdseamount.c)):

| Shape | `v(u)` |
|---|---|
| Cone | `1 − u` |
| Parabola | `1 − u²` |
| Gaussian | `exp(−4.5u²)` (radius is 3σ) |
| Polynomial | `(1+u)³(1−u)³ / (1+u³)` |
| Disc | `1` |

Flat top of radius `f·r₀`:

```text
v_f(u) = 1                      u ≤ f
       = v(u) / v(f)            u > f
```

This is the guyot primitive: GMT's `-F<flattening>` is exactly this truncation.

Crater, as a negative inner profile:

```text
v_c(u) = v_f(u) − c_d · max(0, 1 − (u/f_c)²)²
```

with crater radius `f_c·r₀` and depth `c_d·h`. GRASS `r.surf.volcano` instead mirrors the surface above the peak (`if surf > peak: 2·peak − surf`), which produces a crater of the same width as the cone's summit ([manual](https://grass.osgeo.org/grass-stable/manuals/addons/r.surf.volcano.html); [source `r.surf.volcano.py`](https://raw.githubusercontent.com/OSGeo/grass-addons/grass8/src/raster/r.surf.volcano/r.surf.volcano.py)).

Elliptical plan:

```text
u = sqrt( (x/a)² + (y/b)² )
```

with `(x, y)` in the local tangent plane rotated by an azimuth from the station hash. GMT supports this with `-E`.

The s&box `Volcanic.cs` source composes the same primitives explicitly: crater, rim, outer slope, noise, and domain warp ([source](https://sbox.game/sturnus/terraingenerationtool/source?file=Editor%2FTerrainShapes%2FVolcanic.cs)). Analytical shape families with their areas and volumes are catalogued by [Models for the evolution of seamounts, 2022](https://academic.oup.com/gji/article/231/3/1898/6651382). SYNBATH uses the Gaussian at `σ/h = 2.4` for its global synthetic seamount layer ([Sandwell et al., 2022](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2021EA002069)).

**Key parameters:** `r₀` 5-100 km; `h` 0.5-5 km; `f` 0-0.5; `f_c` 0.1-0.3; `c_d` 0.1-0.3; azimuth any.
**Cost and LOD:** `O(1)` per edifice. The shortest wavelength is set by the crater radius or the summit curvature, not by the base radius, so a cratered edifice needs a finer band than its footprint suggests.

### 2.5 Cluster and field noise

**Produces:** a volcanic field rather than a single chain: many edifices with no age progression. Useful for off-chain seamount provinces and for perturbing a chain.

- **Worley / cellular F1.** One seed per grid cell; `v = 1 − F1/cell` is a cone per cell; `F2 − F1` gives the ridged boundaries between cells ([Worley noise](https://en.wikipedia.org/wiki/Worley_noise); [cellular noise variations](https://sangillee.com/2025-04-18-cellular-noises)).
- **Domain warp.** `p' = p + w·noise(p/size)` before the cell lookup bends the field into irregular clusters ([Inigo Quilez, domain warping](https://iquilezles.org/articles/warp)).
- **Threshold.** Keep cells where a low-frequency noise exceeds a threshold; this makes provinces instead of a uniform carpet.
- **Jittered grid or Poisson disc.** For a fixed count with no clumping, use a jittered grid or Bridson's algorithm; the trade-off is summarized at [Red Blob Games, 2D point sets](https://www.redblobgames.com/x/1830-jittered-grid) and in the [sampling guidelines](https://github.com/depuschm/procedural-generation-guidelines/blob/main/general/sampling.md).

**Key parameters:** cell size 50-300 km for a seamount field; jitter 0.3-0.5 of a cell; warp 0.1-0.4 cells; threshold 0.5-0.8.
**Cost and LOD:** 27 cell lookups per query in 3D; band-limited by cell size. It has no age information, so it cannot replace the track for a hotspot chain.

### 2.6 Swell, subsidence, and drowning

**Produces:** the broad rise around the active source and the post-volcanic evolution island → atoll/guyot → seamount.

**Swell.** Observed hotspot swells are ~1,000-1,500 km wide and 0.5-2 km high; the Hawaiian swell is ~1,200 km wide, ~3,000 km long and up to ~1.4 km high ([King & Adam, 2014](https://www.sciencedirect.com/science/article/pii/S0031920114001642); [Cadio et al., 2012](http://jupiter.ethz.ch/~ballmerm/Cadio_etal_EPSL2012.pdf); [Swell scale, 2025](https://www.science.org/doi/10.1126/sciadv.ady1276)). A usable field:

```text
swell(p) = A · exp(−age/τ) · exp(−(d_cross/W)²)
```

`A` 0.5-2 km, half-width `W` 500-750 km, decay `τ` 10-25 My. The swell residence time is ~10 Ma on fast plates and ~25 Ma on slow ones ([Huppert et al., 2020](https://pmc.ncbi.nlm.nih.gov/articles/PMC6938699/)).

**Thermal subsidence.** For seafloor of age `t` in My ([Parsons & Sclater, 1977](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/JB082i005p00803)):

```text
d(t) = 2.5 + 0.350·√t km                  (0 < t < 70 My)
d(t) = 6.4 − 3.2·exp(−t/62.8) km          (t > 20 My)
rate = 0.175/√t km/My
```

For an edifice formed on seafloor of age `t₀` and now of age `t₁`, subsidence is `d(t₁) − d(t₀)`. This gives ~25 m/My at 50 Ma, ~17 m/My at 100 Ma, and ~55 m/My at 10 Ma.

**Observed total subsidence** is larger than thermal alone because the swell decays ([Detrick & Crough, 1978](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/JB083iB03p01236)): 15-46 m/My at Koko Guyot ([Sr isotopes, 2022](https://www.sciencedirect.com/science/article/abs/pii/S0025322722001505)), 46.5 m/My on oceanic lithosphere and 33 m/My on continental lithosphere in the Tasmantid chain ([Tasmantid, 2025](https://www.sciencedirect.com/science/article/pii/S0025322725000854)). Subaerial island lifespan is ~10 Ma on fast plates and ~25 Ma on slow ones ([Huppert et al., 2020](https://pmc.ncbi.nlm.nih.gov/articles/PMC6938699/)). Seamounts formed near a ridge at ~2.5 km depth subside to ~5 km within ~60 My and possibly ~10 km by the time they reach a trench ([Staudigel & Clague, 2010](https://tos.org/oceanography/assets/docs/23-1_staudigel2.pdf)).

**Wave planation.** Once a volcano is within wave reach, the summit is trimmed to sea level and becomes a flat top. The Tasmantid guyots imply erosion at ~1.9 ± 0.5 km/My, much faster than subsidence, so planation wins whenever the edifice is shallow ([Tasmantid, 2025](https://www.sciencedirect.com/science/article/pii/S0025322725000854)). A guyot is therefore modelled as `min(profile, sea-level cap)`, not as a slowly worn cone.

**Reef growth and atolls.** In warm water a reef can keep the summit near sea level while the volcano subsides, producing a rim and lagoon. Atoll drowning in the Hawaiian-Emperor chain occurs at ~24-30°N, the Darwin Point ([Darwin Point reappraisal, 2001](https://sciencedirect.com/science/article/pii/S003101820100390X)). A practical rule: if `latitude < darwin_lat` and the summit is within a few tens of metres of sea level, hold it at sea level and add a ring; otherwise let it drown.

**Code:** GMT `grdseamount -T` builds time-dependent seamount topography and `-F` truncates to guyots ([docs](http://docs.generic-mapping-tools.org/latest/supplements/potential/grdseamount.html); [source](https://raw.githubusercontent.com/GenericMappingTools/gmt/master/src/potential/grdseamount.c)). None of the sources found here combines thermal subsidence, wave planation and reef growth in one generator; these are simple formulas to implement directly.

### 2.7 Alternative chain mechanisms

**Produces:** chains that are not simple hotspot tracks, for variety.

- **Crack propagation.** A tensional crack propagates through the plate and magma rises along it. Age progression follows the crack, not plate speed, and the chain can cross a ridge and branch ([Winterer, 2003](https://www.mantleplumes.org/Abstracts/WintererNice2003.html); [Hieronymus & Bercovici, 2000](https://www.sciencedirect.com/science/article/pii/S0012821X00002272)).
- **Near-ridge and ridge-transform chains.** Volcanism concentrates where extension is focused ahead of a ridge-transform intersection; chains can be V-shaped and asymmetric across a ridge ([Beutel, ridge-crossing chains](https://www.mantleplumes.org/P%5E4/P%5E4Chapters/BeutelP4AcceptedMS.pdf); [8°20′N chain, 2022](https://link.springer.com/article/10.1007/s11001-022-09502-z)).

**Use:** a second chain family with no age-size gradient, or with a branch at a ridge, makes a world look less like "Hawaii everywhere". It needs no extra machinery beyond a different track curve.

### 2.8 Feature curves and distance-based profiles

**Produces:** a whole landform from a sparse curve plus a cross-profile. This is a close computer-graphics precedent for a chain.

Hnaidi et al. generate terrain by diffusing heights constrained by feature curves, and include a volcanic-island example ([Hnaidi et al., 2010](https://perso.liris.cnrs.fr/eric.galin/Articles/2010-terrain.pdf)). The GIGL distance-based method composes generator nodes with monotone profiles and demonstrates a cinder cone ([Feature-rich distance-based terrain synthesis, 2009](https://gigl.scs.carleton.ca/papers/terrain.pdf)).

**Cost and LOD:** the curve-to-distance part is local and `O(k)` per query; the diffusion solve is global and is a pack-time step, not an on-demand one. For feature-engine, borrow the profile idea (Section 2.4) and keep the track as an explicit polyline.

## 3. Practical notes

### 3.1 Parameter ranges

Suggested values are for a fantasy world at Earth radius; "Earth" values are what the cited data show.

| Parameter | Earth | Useful range | Note |
|---|---|---|---|
| Plate speed | 6-100 km/My | 10-100 km/My | Use `max_plate_speed_km_per_my` as the bound |
| Chain length | 1,000-6,000 km | 300-8,000 km | Cap at circumference/2 to avoid wrap |
| Chain age span | 20-85 My | 10-150 My | Longer than 150 My overlaps itself |
| Station spacing | 50-150 km | 30-300 km | Practical; below ~30 km it reads as a ridge |
| Edifice basal radius | 5-100 km | 10-80 km | Small seamounts ~5-15 km; shields 50-100 km |
| Edifice height | 0.4-5 km | 0.5-6 km | Above the local seafloor |
| `h/r_base` | 0.21 small | 0.05-0.25 | Split small cones from shields |
| Flatness | 0.2-0.3 | 0-0.6 | Guyots near 0.3-0.5 |
| Slope | ~15° small | 5-20° | Small cones; large shields are gentler |
| Crater radius | 0.1-0.3 r | 0.05-0.4 r | |
| Crater depth | 0.1-0.3 h | 0-0.5 h | |
| Swell height | 0.5-2 km | 0-2.5 km | |
| Swell half-width | 500-750 km | 300-1,200 km | |
| Swell decay | 10-25 My | 5-50 My | |
| Subsidence | 15-46 m/My | 0-80 m/My | Decreases with seafloor age |
| Guyot summit depth | 0.3 km to deep | 0.3-2 km | Great Meteor crest ~0.3 km ([Watts et al., 2025](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2024JB030016)); many Pacific guyots are deeper; the upper end is a generator choice |
| Island cap | 0-4 km above sea | 0-3 km | Generator choice, not data |
| Noise roughness | 0.1-0.4 h | 0-0.6 h | |
| Noise feature size | 50-300 km | 20-500 km | Must be above the band limit |

### 3.2 Pitfalls

**Seams and poles.**
- Work in unit vectors and quaternions only. A chain parameterized by lat/lon wraps at ±180° and pinches at the poles; a 3D field has neither problem.
- The Euler pole of a small circle is a degenerate point for an along-track parameterization (`dθ/ds` is largest at 90° from the pole and zero at it). Reject plate rotations whose pole is within the chain cap, or fall back to the great-circle parameterization.
- When interpolating across a PMOT interval, slerp in quaternion space. Linear interpolation of `(axis, angle)` and normalization is acceptable only for small per-step angles; yaee's default 2 My step at 100 km/My is ~1.8° at the equator of the motion, so it is small, but a large step or slow plate can make it visible.

**Aliasing and LOD.**
- Declare the shortest wavelength from the smallest included feature: `2·min(r_crater, r_base)`, and drop an edifice if its crater radius is below `Δ` or its base radius is below `2Δ`.
- The track itself is analytic and is not limited by the yaee sample spacing. Only the crust/plate masks it reads are limited to ~25 km by default. A chain can therefore have sub-25-km detail even when the base world does not.
- Make the LOD set nested: build a size hierarchy along the chain and include a prefix at each spacing. Dropping by age alone makes the chain disappear from the old end at coarse LOD; dropping by size keeps the biggest edifices.
- `max` over edifices is nonlinear. Fine LOD then satisfies `fine ≥ coarse`, not `fine = coarse + residual`. If exact nesting is required, sum the profiles with a normalized weight, or accept the weaker bound and document it.
- Band-limit the edifice noise per octave before adding it, or the noise will alias while the cone does not.

**Over- and under-shoot.**
- Summing overlapping cones builds a ridge and can double the height. Use `max` for edifices that overlap, or normalize by the sum of the weights.
- A crater that is deeper than the cone leaves a negative ring. Clamp `v_c ≥ 0` and clamp the final `DZ ≥ 0` unless a pit is intended.
- A flat top from `min(profile, cap)` needs the cap to be applied after the edifice height is scaled, not before, or the flat top changes size with height.
- With `Attenuate`, an edifice mask that reaches 1 removes the earlier relief completely. Cap the weight at 0.5-0.8 if the underlying terrain should remain visible around the cone.

**Chain geometry.**
- The direction of age increase is ambiguous from shape alone. Store age per station, order the chain by age, and put the youngest edifice at the source end.
- If the plate reverses, the track self-intersects and the same ground gets two ages. De-duplicate by angular distance, keeping the youngest.
- A chain that crosses a split or accretion loses its identity. Stop the replay at the event, or continue with the first child and record that it is an approximation.
- A chain that runs into a subduction zone should be cut at the trench. Seamounts really are consumed there ([Staudigel & Clague, 2010](https://tos.org/oceanography/assets/docs/23-1_staudigel2.pdf)). Otherwise the old end will paint over the trench and the overriding plate.
- A hotspot can sit under continental lithosphere (Yellowstone, the Columbia River basalts). If the layer is meant to be an ocean-chain layer, mask to oceanic crust; if not, allow both and change the edifice style (shield/flood basalt rather than seamount).
- A hot spot near a ridge produces a V-shaped pair across the ridge, not a single chain ([Beutel](https://www.mantleplumes.org/P%5E4/P%5E4Chapters/BeutelP4AcceptedMS.pdf)). Either cut the track at the ridge or add the mirror track on the other plate.

**Sea level and summit clamping.**
- `z = 0` is yaee's shoreline datum. An edifice is emergent when its summit would exceed 0. Cap young summits at a small island height, and cap old ones at a guyot depth.
- Do not copy yaee's elevation as terrain. Use it only to decide where the summit cap applies; a wrong yaee elevation then changes a cap, not the whole landscape.
- A flat top at sea level should keep a rim and a shallow summit, not a perfect plane; add noise of a few hundred metres.

**Determinism.**
- Hash `(seed, station_index, purpose)` rather than the station position. Positions depend on slerp and will differ slightly across architectures or parameter changes; indices are stable.
- Keep station order stable across LOD. Sort by age once, never by a floating-point distance recomputed per query.

**Masks.**
- Interpolated crust/plate masks smear over one sample spacing. Do not place an edifice centre within one sample spacing of a mask edge if it must be fully oceanic; attenuate over a transition band instead.
- The trench-clearance mask should be a distance transform on the mesh, not a Euclidean distance to every front vertex at query time.

### 3.3 Composition with other layers

- The chain is normally `Add`. Use `Attenuate` only to bury earlier relief under the edifice, and cap its weight.
- Order: broad swell first (`Add`), then the chain (`Add`), then crater/planation residuals, then a reef ring if any.
- If the stack also has arc volcanoes or flood basalts, give each a separate source mask and avoid double-counting at the same centre: attenuate the chain near subduction fronts, or attenuate the arc inside the chain's bounding cap.
- A near-ridge chain and `ocean_ridge` overlap naturally; do not attenuate there, because both are real expressions of the same shallow seafloor.
- The swell is a low-frequency field. It should be its own feature or an explicit sub-component with a large `ScaleKm`, so it survives coarse LOD while small cones drop out.
- For facts, one record per edifice is enough: kind, centroid, bounding cap, area, summit height, age. Adjacent IDs along the chain make the age progression queryable.

## 4. What yaee gives us to anchor it

The readiness document's verdict for hotspot, seamount and chain is **insufficient**: yaee records no plume, source, melt, eruption, edifice, subsidence or erosion history ([`tectonic-feature-generation-readiness.md`](../../../tectonic-feature-generation-readiness.md) §10). That verdict stands for the *existence* and *identity* of a hotspot. What follows is what can still anchor a consciously stylized construct.

| yaee output | Use here | Limit |
|---|---|---|
| `PMOT` + `PLIN` | Exact per-step rotations per stable identity. Replay an assumed source to get track geometry and age. This is the strongest available cue. | Plate motion only. It does not assert a hotspot, and it has no split geometry to follow a source across a split. |
| `PLAT` | Endpoint rotation and angular speed, for a small-circle fallback. | No history; one rotation per final plate. |
| `META/config` | `seed`, `radius_km`, `duration_my`, `time_step_my`, `max_plate_speed_km_per_my` set chain length, station count and speed bound. | Global parameters, not events. |
| `ATTR crust_type` | Oceanic vs continental context; choose submarine or continental edifice style. | Says nothing about volcanism. |
| `ATTR plate` | Present plate regions; choose the source region and map to a stable identity through `PlateLineage.FinalPlates`. | A plate is not a hotspot. |
| `ATTR oceanic_age`, `ridge_direction` | Seafloor context; can modulate edifice height or style. | Inherited crust properties, not a volcano record. |
| `SFRN` | Subduction-front snapshots; cut the old end of the track and keep it off the overriding plate. | One-step snapshots, not trenches or slabs. |
| `ATTR elevation` | Only to decide where a summit cap applies. | A model cue, never terrain truth. |
| `PATH` | Final plate-boundary and shoreline proxies, if a boundary-relative mask is wanted. | Final contour output, not event-time geometry. |

**Note on the readiness table.** The table lists only `PLAT` for item 10. The current datafile specification also has `PMOT` (added in library version 1.8.0), which stores exact per-step rotations for every stable identity ([`docs/datafile.md`](../../../docs/datafile.md) §`PMOT`). This does not create a hotspot record, but it upgrades the purely kinematic part from "endpoint only" to "full history". A consumer can now replay a *hypothetical* fixed source and get a track that follows yaee's own plate motion, which is a much better anchor than a single endpoint rotation.

## 5. Recommended approach for feature-engine

One layer, `hotspot_chain`, plus an optional `seamount_field`.

### 5.1 `hotspot_chain`

**Shape.** A fixed source replayed through one plate identity's `PMOT` intervals, then populated with edifices whose summits subside, truncate and optionally reef with age. A monotone size gradient toward the active end is optional (`age_taper_my`), not required.

**Build.**

1. Choose the present source `H`:
   - If `source_mode == 1`, use `direction(source_lat, source_lon)`.
   - Else pick the sample nearest a seeded uniform direction among samples with `crust_type == oceanic` and distance to the nearest plate boundary `> source_margin_km`; use its position. If no sample qualifies, relax the margin by 0.8 repeatedly, then drop the crust constraint.
2. `label = AttrPlate[locator.Nearest(H[0], H[1], H[2])]` with `locator, err := yaee.NewLocator(world)` (or `plate_label` if non-negative); `id = PlateLineage.FinalPlates[label]`.
3. Collect `PMOT` intervals with `PlateIdentity == id`, sorted by `StartTime`. If none, fall back to `PLAT[label]`: `p(age) = rotate(axis, −angular_speed·age) · H`.
4. Replay backwards from `t = Duration` with `p = H`:

```text
for each interval in reverse time order:
    q = interval.Rotation
    for f = 1−δ, 1−2δ, ..., 0:
        qf = slerp(identity, q, f)
        p = rotate(conjugate(qf), p_end_of_interval)
        append (p, age = Duration − (interval.StartTime + f·Δt))
    p_end_of_interval = p at f = 0
```

5. Resample the polyline at `station_spacing_km` of arc length. Store `age` at each station and de-duplicate stations closer than `min_separation_km`, keeping the youngest.
6. Clip, in this order: `max_age_my`; `chain_length_km`; `ocean_only` (first continental sample); `trench_clearance_km` (distance transform to the last `SFRN` snapshot).
7. For station `i`, draw from the hash:
   - `u_h = hash01(seed, i, 1, 0)`; height `h = h_min + (h_max−h_min)·u_h^h_gamma`.
   - `u_r = hash01(seed, i, 2, 0)`; radius `r = clamp(h/ratio · (0.7 + 0.6·u_r), r_min, r_max)`.
   - `u_f = hash01(seed, i, 3, 0)`; flatness `f = f_min + (f_max−f_min)·u_f`.
   - `u_c = hash01(seed, i, 4, 0)`; crater radius `f_c·r`, depth `c_d·h`.
   - `u_a = hash01(seed, i, 5, 0)`; ellipse azimuth and axis ratio `1 + e·u_a`.
   - Magma-supply modulation: multiply `h` by `0.6 + 0.8·saturate(0.5 + 0.5·noise.at(p, R, supply_size_km, Δ))`.
   - Age taper, if `age_taper_my > 0`: multiply `h` by `clamp(1 − age/age_taper_my, 0.1, 1)`.
   - Rejuvenation: with probability `rejuvenation_share` and `age > guyot_age_my`, add one small cone of height `0.2h` and radius `0.3r` at a hashed offset of up to `0.5r`.
8. Age transforms per station, with `base` the interpolated `AttrElevation` at the station (a model cue, not terrain):
   - `sub = subsidence(seafloor_age_my + age) − subsidence(seafloor_age_my)` using the Parsons-Sclater law.
   - `swell = A·exp(−age/τ)·exp(−(d_cross/W)²)`.
   - `cap_z = sea_level_km + island_cap_km` if `age < young_age_my`; `cap_z = sea_level_km − guyot_depth_km` if `age > guyot_age_my`; linear between.
   - `edifice_i = h·v_profile(u) − sub`.
   - `dz_i = max(0, min(swell + edifice_i, cap_z − base))`.
9. `DZ = max(swell, max_i(dz_i))`. `Influence = min(1, (A > 0 ? swell/A : 0) + max_i(v_profile_i))`.

The outer `max` in step 9 keeps the result continuous: at an edifice's base `edifice_i = 0`, so the capped edifice is at most the swell, and the swell is returned unchanged.

**Eval cost.** `O(k)` for the `k` stations inside their bounding caps. Precompute a spherical bucket index (10-15° cells) or a per-segment cap hierarchy at build; `k` is typically 1-5. At coarse LOD, drop stations by the size hierarchy before evaluating.

**Band limit.** `ScaleKm = 2·min(r_base)` over the stations that survive at the finest LOD, or `2·r_crater` where a crater is present and smaller. Each edifice also declares its noise octaves. The swell declares `2·min(W, τ·plate_speed)`.

**Bounds.** `Cap` around the track centre with radius `max(angle to track) + max_edifice_radius/R + W/R + margin`.

**Facts.** One per edifice: stable ID from `(layer seed, station index)`; kind `seamount | island | guyot | atoll` from the evaluated summit; centroid, cap, area `π·r²`, summit height, age; adjacent IDs `i−1`, `i+1`; visible LOD from its radius.

**Suggested parameters.**

| Name | Default | Min | Max | Meaning |
|---|---|---|---|---|
| `source_mode` | 0 | 0 | 1 | 0: seeded source; 1: use `source_lat`/`source_lon` |
| `source_lat`, `source_lon` | 0, 0 | −90, −180 | 90, 180 | Explicit source direction, used when `source_mode` is 1 |
| `plate_label` | −1 | −1 | 2³¹−1 | Final plate label; −1 chooses the plate under the source |
| `source_margin_km` | 500 | 0 | 3000 | Least distance from a plate boundary when the source is chosen |
| `max_age_my` | 80 | 0 | 250 | Oldest edifice |
| `chain_length_km` | 4000 | 0 | 12000 | Cap on track length |
| `station_spacing_km` | 100 | 20 | 500 | Along-track spacing |
| `min_separation_km` | 40 | 0 | 500 | Merge stations closer than this, keeping the youngest |
| `substep_my` | 0.5 | 0.01 | 10 | Replay resolution before resampling |
| `h_min`, `h_max` | 0.3, 4 | 0 | 8 | Edifice height range |
| `age_taper_my` | 0 | 0 | 250 | If positive, height falls linearly to 10 % over this age; 0 disables |
| `h_gamma` | 2 | 0.5 | 5 | Bias to small edifices |
| `ratio` | 0.15 | 0.03 | 0.4 | `h/r_base` |
| `r_min`, `r_max` | 5, 80 | 1 | 300 | Basal radius clamp |
| `f_min`, `f_max` | 0.05, 0.45 | 0 | 0.8 | Flatness range |
| `crater_share` | 0.2 | 0 | 0.5 | Crater depth / height |
| `crater_radius_share` | 0.2 | 0 | 0.5 | Crater radius / base radius |
| `ellipse` | 0.3 | 0 | 0.8 | Greatest axis-ratio excess |
| `supply_size_km` | 300 | 20 | 2000 | Magma-supply noise size |
| `swell_height_km` | 0.8 | 0 | 3 | Swell amplitude |
| `swell_width_km` | 700 | 100 | 2000 | Cross-track half-width |
| `swell_decay_my` | 15 | 1 | 80 | Downstream decay |
| `sea_level_km` | 0 | −5 | 5 | Datum of yaee's shoreline |
| `seafloor_age_my` | 30 | 0 | 200 | Age at chain formation, for subsidence |
| `young_age_my` | 5 | 0 | 50 | Age below which the island cap applies |
| `guyot_age_my` | 25 | 5 | 100 | Age after which a flat top applies |
| `guyot_depth_km` | 1.2 | 0.1 | 3 | Flat-top depth below sea level |
| `island_cap_km` | 0.8 | 0 | 4 | Greatest height above sea level |
| `ocean_only` | 1 | 0 | 1 | Stop at continental crust when 1 |
| `trench_clearance_km` | 300 | 0 | 2000 | Stop this far from a front |
| `roughness` | 0.25 | 0 | 1 | Noise share of `h` |
| `feature_size_km` | 120 | 20 | 1000 | Noise size |
| `rejuvenation_share` | 0.1 | 0 | 0.5 | Share of old edifices with a small late cone |

**Tests.**
- A continental-only world or an off-track point gives `DZ = 0`.
- Same seed and parameters give bit-identical stations.
- A coarse band is a subset of a fine band, and every fine band adds only stations above the size threshold.
- Crater depth never makes `dz < 0`.
- A flat top is flat: the summit height is constant over `u < f_cap`.
- Track replay of an identity with zero rotation gives one station at `H`.
- A track replayed forward and back returns to `H` within 1e-12 rad.
- Antipodal and polar queries agree with nearby queries (no seam).

### 5.2 `seamount_field`

An independent field for off-chain seamounts, on oceanic crust:

```text
q = p · (R / field_cell_km)          // cell grid has unit spacing
if threshold_noise(p) < threshold: return 0
F1 = worleyF1(q)                    // in cell units, 0 at a seed
v = clamp(1 − F1, 0, 1)
h = −h_scale · ln(1 − u)             // exponential, u = hash01(seed, cell, 1, 0)
DZ = h · v² · (1 + roughness·noise)
```

Parameters: `field_cell_km` 100; `h_scale_km` 0.4; `threshold` 0.55; `roughness` 0.3.
Cost: 27 cell lookups. Band limit: `2·field_cell_km`.
It deliberately has no age progression; it fills the plate interior between chains.

## 6. References

**Local references**

- `geological-feature-glossary.md` §10-11. Vocabulary and the caution that plume origin is not settled.
- `tectonic-feature-generation-readiness.md` §10. The strict non-mesh verdict: insufficient for hotspot, seamount and chain.
- `docs/datafile.md` §§`PMOT`, `PLAT`, `PLIN`, `SFRN`. What yaee actually stores.
- `feature-engine/PLAN.md`. LOD as a low-pass filter; band-limited features; `Add` and `Attenuate`.

**Hotspot kinematics and the Hawaiian-Emperor chain**

- Torsvik et al., 2017. [Pacific plate motion change caused the Hawaiian-Emperor Bend](https://www.nature.com/articles/ncomms15660). *Nature Communications*. Open access. 60° bend at 47 Ma; 0.72°/Ma plate rotation; plume drift also required.
- Hu et al., 2021. [Dynamics of the abrupt change in Pacific Plate motion around 50 million years ago](https://www.nature.com/articles/s41561-021-00862-6). *Nature Geoscience*. Paywalled; abstract read. Plate-motion change contributes 30-35° of the bend.
- 2025. [Dynamics of longitudinal Hawaiian hotspot motion and the formation of the Hawaiian-Emperor Bend](https://www.pnas.org/doi/10.1073/pnas.2510972122). *PNAS*. Open access. Westward plus southward plume drift; ~25-30° from plume drift.
- O'Connor et al., 2013. [Constraints on past plate and mantle motion from new ages for the Hawaiian-Emperor Seamount Chain](https://agupubs.onlinelibrary.wiley.com/doi/10.1002/ggge.20267). *G-cubed*. 57 ± 2 km/My between ~57 and 25 Ma; faster since ≤15 Ma.
- Duncan et al., 2004. [Radiometric ages for basement rocks from the Emperor Seamounts](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1029/2004GC000704). *G-cubed*. Age progression and its departures.
- Wessel, 2008. [Hotspotting: Principles and properties of a plate tectonic Hough transform](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1029/2008GC002058). *G-cubed*. Trail versus flowline geometry.
- Chase, 2022. [Analysis of Pacific Hotspot Chains](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1029/2021GC010225). *G-cubed*. Track paths from filtered bathymetry; age-distance fits.

**Plume-lithosphere interaction, swells, and island lifespan**

- [Hotspot swells and the lifespan of volcanic ocean islands](https://pmc.ncbi.nlm.nih.gov/articles/PMC6938699/), 2020. *Science Advances*. Swell residence time ~10 Ma (fast plates) to ~25 Ma (slow); island lifespan matches it.
- King & Adam, 2014. [Hotspot swells revisited](https://www.sciencedirect.com/science/article/pii/S0031920114001642). *PEPI*. Swell height and width compilations.
- Cadio et al., 2012. [New constraints on the origin of the Hawaiian swell](http://jupiter.ethz.ch/~ballmerm/Cadio_etal_EPSL2012.pdf). *EPSL*. Hawaiian swell ~1,200 km wide, ~3,000 km long, ~1.4 km high.
- 2025. [Revisiting the scale of mantle plume-induced hot spot swells](https://www.science.org/doi/10.1126/sciadv.ady1276). *Science Advances*. Swells ~1,000 km wide, ~1-2 km high.
- 2024. [The role of plume-lithosphere interaction in Hawaii-Emperor chain formation](https://www.nature.com/articles/s41467-024-51055-9). *Nature Communications*. Moving plume, not fixed.
- 2026. [Scaling the Swell](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2026JB034683). *JGR Solid Earth*. Swell height up to 2-3 km, ~1,500 km wide; scaling laws.
- Detrick & Crough, 1978. [Island subsidence, hot spots, and lithospheric thinning](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/JB083iB03p01236). *JGR*. Excess subsidence beyond thermal cooling.
- Parsons & Sclater, 1977. [An analysis of the variation of ocean floor bathymetry and heat flow with age](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/JB082i005p00803). *JGR*. `d = 2500 + 350√t` m.

**Seamount shape, size distribution, and bathymetry synthesis**

- Smith, 1988. [Shape analysis of Pacific seamounts](https://sciencedirect.com/science/article/pii/0012821X88901434). *EPSL*. `h/r = 0.21 ± 0.08`, flatness 0.31 ± 0.18, slope ~15°. Paywalled; abstract read.
- Jordan et al., 1983. [Density and size distribution of seamounts in the eastern Pacific](https://agupubs.onlinelibrary.wiley.com/doi/abs/10.1029/JB088iB12p10508). *JGR*. Exponential size distribution; 6 % seafloor area, 0.4 % crustal volume. Paywalled; abstract read.
- Gevorgian et al., 2023. [Global Distribution and Morphology of Small Seamounts](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2022EA002331). *Earth and Space Science*. Gaussian `σ/h ≈ 2.4` from 739 seamounts.
- Wessel et al., 2010. [Global seamount census](https://tos.org/oceanography/assets/docs/23-1_wessel.pdf). *Oceanography*. ~125,000 seamounts > 1 km predicted.
- Sandwell et al., 2022. [Improved Bathymetric Prediction Using Geological Information: SYNBATH](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2021EA002069). *Earth and Space Science*. Synthetic seamounts with `σ/h = 2.4`.
- 2022. [Models for the evolution of seamounts](https://academic.oup.com/gji/article/231/3/1898/6651382). *GJI*. Analytical shape models and sector collapses. Paywalled; abstract read.

**Subsidence, guyots, and atolls**

- 2022. [Sr isotope variations ... Koko Guyot](https://www.sciencedirect.com/science/article/abs/pii/S0025322722001505). *Marine Geology*. Subsidence 46 → 19 → 15 m/My. Paywalled; abstract read.
- 2025. [The geomorphic evolution of the Tasmantid Seamount Chain](https://www.sciencedirect.com/science/article/pii/S0025322725000854). *Marine Geology*. 46.5 m/My oceanic, 33.0 m/My continental; guyot erosion 1.9 km/My; carbonate caps 93-1,146 m. Paywalled; abstract read.
- 2001. [The 'Darwin Point' of Pacific Ocean atolls and guyots: a reappraisal](https://sciencedirect.com/science/article/pii/S003101820100390X). *Palaeogeography, Palaeoclimatology, Palaeoecology*. Atoll drowning at 24-30°N in the Hawaiian chain. Paywalled; abstract read.
- Watts et al., 2025. [Legacy Seismic and Gravity Data in the Vicinity of Great Meteor Seamount and Its Tectonic Implications](https://agupubs.onlinelibrary.wiley.com/doi/10.1029/2024JB030016). *JGR Solid Earth*. Guyot crest at ~290-330 m water depth; observed subsidence exceeds the plate-cooling prediction. Paywalled; abstract read.
- Staudigel & Clague, 2010. [The geological history of deep-sea volcanoes](https://tos.org/oceanography/assets/docs/23-1_staudigel2.pdf). *Oceanography*. Seamount stages; 2.5 km at formation, ~5 km at 60 My, up to ~10 km at trenches.

**Alternative chain mechanisms**

- Winterer, 2003. [Seamount chains from in-plate stress and cracks](https://www.mantleplumes.org/Abstracts/WintererNice2003.html). Abstract.
- Hieronymus & Bercovici, 2000. [Non-hotspot formation of volcanic chains](https://www.sciencedirect.com/science/article/pii/S0012821X00002272). *EPSL*. Magmatic hydrofracture; chains follow tensile stress. Paywalled; abstract read.
- Beutel. [Ridge-crossing seamount chains; a non-thermal approach](https://www.mantleplumes.org/P%5E4/P%5E4Chapters/BeutelP4AcceptedMS.pdf). PDF.
- 2022. [The formation of the 8°20′ N seamount chain, East Pacific Rise](https://link.springer.com/article/10.1007/s11001-022-09502-z). *Marine Geophysical Research*. Four volcanic segments tied to plate reorganizations. Paywalled; abstract read.
- 2023. [Seamount chains and hotspot tracks: Superficially similar, deeply different](https://www.sciencedirect.com/science/article/pii/S1674987123001263). Open access. Most seamount lines do not coincide with hotspot tracks.

**Code and software**

- [GMT `grdseamount` documentation](http://docs.generic-mapping-tools.org/latest/supplements/potential/grdseamount.html) and [source `grdseamount.c`](https://raw.githubusercontent.com/GenericMappingTools/gmt/master/src/potential/grdseamount.c). Gaussian, parabolic, conical, polynomial and disc profiles; flattening; time-dependent construction. LGPL.
- [GRASS `r.surf.volcano` manual](https://grass.osgeo.org/grass-stable/manuals/addons/r.surf.volcano.html) and [source `r.surf.volcano.py`](https://raw.githubusercontent.com/OSGeo/grass-addons/grass8/src/raster/r.surf.volcano/r.surf.volcano.py). Polynomial, Gaussian, Lorentzian, logarithmic and exponential radial profiles; crater; roughness. GPL.
- [GPlately motion-path notebook](https://gplates.github.io/gplately/latest/notebook-html/09-CreatingMotionPathsAndFlowlines.html) and [GPlates/gplately](https://github.com/GPlates/gplately). Reconstruct a hotspot seed through a rotation model. GPL-2.0.
- [pygplates motion-path/flowline example](https://gplates.github.io/GPlates/pygplates/stable/sample-code/pygplates_calculate_velocities_of_motion_path_and_flowline_seed_points.html). GPlates.
- [Azgaar Fantasy Map Generator heightmap templates](https://github.com/Azgaar/Fantasy-Map-Generator/blob/master/src/data/heightmap-templates.ts). Clustered hills for a volcano template. MIT.
- [s&box `Volcanic.cs`](https://sbox.game/sturnus/terraingenerationtool/source?file=Editor%2FTerrainShapes%2FVolcanic.cs). Crater, rim, outer slope, domain warp.
- [timetocode volcanic-island-generator](https://github.com/timetocode/volcanic-island-generator). Radial gradient plus noise. MIT.
- [Worley noise](https://en.wikipedia.org/wiki/Worley_noise) and [cellular noise variations](https://sangillee.com/2025-04-18-cellular-noises). F1/F2 fields for clustered volcanism.
- [Red Blob Games, 2D point sets](https://www.redblobgames.com/x/1830-jittered-grid) and [procedural-generation-guidelines sampling](https://github.com/depuschm/procedural-generation-guidelines/blob/main/general/sampling.md). Jittered grid versus Poisson disc.
- [Inigo Quilez, domain warping](https://iquilezles.org/articles/warp). Warping a distance field.

**Computer-graphics terrain methods with volcanic examples**

- Hnaidi et al., 2010. [Feature based terrain generation using diffusion equation](https://perso.liris.cnrs.fr/eric.galin/Articles/2010-terrain.pdf). *Computer Graphics Forum*. Volcanic-island example from feature curves.
- 2009. [Feature-rich distance-based terrain synthesis](https://gigl.scs.carleton.ca/papers/terrain.pdf). Generator nodes, monotone profiles, cinder-cone example.
