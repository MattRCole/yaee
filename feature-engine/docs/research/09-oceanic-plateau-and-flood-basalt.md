# 9 · Oceanic plateau and flood basalt

Resource, not specification: see [README.md](README.md). This document collects
generation methods, parameters, pitfalls and sources for one feature of
[`geological-feature-glossary.md`](../../../geological-feature-glossary.md).
It does not describe feature-engine code.

## 1. What the feature is

One generator core covers two end members: a large mafic province built by
voluminous, low-viscosity eruptions.

| | Oceanic plateau | Continental flood basalt province (CFBP) |
|---|---|---|
| Setting | ocean basin: spreading ridge, triple junction, hotspot head | continent: intraplate, rift shoulder, back-arc |
| Crust | thickened oceanic crust, typically 10–40 km | stacked flows on continental crust, 0.5–5 km |
| Surface | flat-topped submarine to subaerial plateau | tabular plateau, traps, stepped terraces |
| Relief above surroundings | 0.5–4 km | 0.2–3 km |
| Horizontal extent | 10²–10³ km | 10²–10³ km |
| Volume | 10⁶–10⁷ km³ | 10⁵–10⁶ km³ |

The scale ranges are order-of-magnitude; see the sources in §8 for measured
examples. At 25 km per sample only the lowest orders survive: footprint, flat
top, steep margin, tilt. Finer LOD adds flow steps, escarpments, mesas and
columnar detail.

Anatomy, each item an independently toggleable sub-feature:

- main shield or plateau dome, convex-up or tabular;
- summit plateau, often flat and near sea level for oceanic plateaus;
- steep margin (5–20°) with a talus or hyaloclastite apron;
- stacked flow units with lobate, onlapping margins (CFBP);
- terrace steps, one per flow group (CFBP);
- trap escarpment at the province edge;
- inverted topography: flows that filled paleo-valleys and remained as mesas
  after later erosion;
- thermal subsidence and drowned rim (oceanic);
- intrusive feeder dykes and sills (usually below 25 km resolution);
- columnar jointing, a surface-texture feature only.

## 2. Cues in a yaee world

The base world exposes per-sample attributes (`Attr*` constants in
`/home/brabant/repos/yaee/world.go`). Useful ones:

| Attribute | Use here |
|---|---|
| `crust_type` | selects the oceanic or continental branch |
| `thickness` | crustal thickening to add for an oceanic plateau |
| `elevation` | base surface; clamp and blend against it |
| `oceanic_age` | thermal subsidence and depth of the seafloor |
| `ridge_direction` | elongate a plateau along the spreading axis |
| `orogeny_type`, `orogeny_age`, `fold_direction` | post-orogenic or back-arc setting for a CFBP |
| `uplift` | existing uplift field; do not double-count it |
| `plate` | keep one province on one plate |
| `rock_type` | tag the deposit (basalt) |
| `*_budget_km` | existing stage budgets; there is no LIP budget |

**There is no plume, magma or large-igneous-event cue.** Placement is a
scenario assumption, never an inference. Record it explicitly (for example a
custom per-sample attribute such as `lip_setting = "assumed-ridge"`), and prefer
a placement that at least respects crust type, plate and ridge geometry.

Placement rules that use the cues:

- `crust_type == oceanic` → plateau branch. Put it on a ridge or a triple
  junction (`ridge_direction` orients an elongated plateau), or at the head of a
  hotspot chain if feature 10 supplies one.
- `crust_type == continental` → CFBP branch. Prefer a rift shoulder, a back-arc
  above a subduction zone, or a craton interior; `orogeny_age` should be old
  enough that the province post-dates the orogeny.
- Never straddle a plate boundary with one province unless the boundary is the
  province's own axis.

## 3. Generation methods

Each entry states what it produces and at what detail, its inputs, the
algorithm, parameters, cost and LOD suitability, and sources.

### 3.1 Isostatic plateau from crustal thickening (oceanic plateau)

**Produces:** a broad, flat-topped plateau at 10²–10³ km scale, 0.5–4 km above
the surrounding seafloor, optionally emergent. Detail: outline, top, margin.

**Inputs:** centre `q` (unit vector), radius `R`, crustal thickening `Δhc`,
compensation fraction `α`, reference seafloor depth from `oceanic_age`.

**Algorithm:** crustal thickness anomaly → surface elevation by Airy isostasy.

```
ρw = 1030, ρc = 2900, ρm = 3300        # kg/m³, water, crust, mantle
Δz = α · (ρm − ρc) / (ρm − ρw) · Δhc   # km rise of the seafloor per km of thickening
     ≈ 0.176 · α · Δhc
z  = z_ref + Δz · profile(d)           # profile is 1 inside, 0 outside
```

`α = 1` is full local Airy compensation; use `α ∈ [0.2, 0.6]` to reproduce
observed drowned plateaus. For the Ontong Java Plateau, 30–43 km crust
(mean ≈ 36 km) sits 2–3 km below sea level with its high plateau ≈ 1700 m below
sea level; full Airy compensation of ~30 km of thickening would put it well
above sea level, so the observed depth implies denser underplate, elastic
support, or later subsidence. Do not tune `α` to make a picture; tune it to
match the depth range you accept.

`profile(d)`: `1` for `d < R − w`, `smoothstep` down across the margin width
`w` (50–300 km), `0` beyond. Use great-circle distance
`d = R_planet · 2·asin(min(1, |p−q|/2))`.

**Parameters:** `R` 300–2000 km; `Δhc` 5–35 km; `w` 50–300 km; `α` 0.2–0.6;
`z_ref` from the depth-age curve, or a fixed 2.5–4.5 km below sea level.

**Cost/LOD:** O(1) per sample, analytic, suitable for every LOD including
coarse. Keep it as the base of the plateau at all LODs.

**Sources:** §8 (Ontong Java cruise report; isostasy textbook).

### 3.2 Shield / dome stacking (both branches)

**Produces:** the first-order topographic edifice. Detail: broad shape and
tilt only.

**Inputs:** centre, radius, peak thickness, edge exponent, optional tilt.

**Algorithm:** sum of radial profiles, capped.

```
h = H · (1 − (d/R)²)²                  # dome, zero slope at centre and edge
h = H · exp(−(d/R)^p)                  # p = 1..4, p large → tabular
h = H · (1 − smoothstep(R−w, R, d))     # tabular with a sharp edge
tilt: h += g · (q · t̂) · (d/R)          # asymmetric shield, e.g. Deccan-style
```

Use a tabular profile for CFBPs and a dome for shield-like provinces; allow a
sum of two or three centres to make an irregular outline.

**Parameters:** `R` 100–1500 km; `H` 0.5–4 km; `p` 1–4; `w` 20–150 km;
tilt gradient 0.1–0.5 of `H`.

**Cost/LOD:** O(1) per sample; every LOD.

**Sources:** §8 (province-scale reviews).

### 3.3 Flow-unit stacking and terrace quantization (CFBP)

**Produces:** the stepped "traps" profile: flat flow tops separated by short,
steep fronts, each 1–100 m thick. Detail: medium to fine LOD; this is the
signature look of a flood basalt province.

**Inputs:** a smooth base height field `h`, flow thickness `s` (possibly
noisy), edge fraction `e`, per-flow lobe noise.

**Algorithm A, terrace transfer function (O(1), stateless):**

```
q  = h / s
i  = floor(q); f = q − i
f' = smoothstep(0, 1, clamp((f − (1 − e)) / e, 0, 1))   # flat, then steep
h' = (i + f') · s
```

This is the same operation as a terrain "terrace" operator: quantize height,
then round the riser. Choose `e ∈ [0.05, 0.3]`; smaller `e` gives sharper cliffs
and more aliasing.

**Algorithm B, iterative onlap (O(k), physical ordering):**

```
h = h_base
for k = 0 .. K−1:
    level = h_base0 + k·s
    mask  = smoothstep(0, w, level − h)          # only where the pile is below
    lobe  = 0.5 + 0.5·noise3(p/lobeScale + k·offset)
    h    += s · (1 + 0.3·noise3(p/scale + k)) · mask · lobe
```

Algorithm B gives lobate, overlapping flow margins; Algorithm A is cheaper and
more regular. A hybrid: A for the large steps, B for the top few flows.

**Parameters:** `s` 5–100 m; `K` 5–50 visible steps; `e` 0.05–0.3; lobe noise
amplitude 10–30 % of `s`; `lobeScale` 2–20 km.

**Cost/LOD:** A is O(1); B is O(K). Use A at medium LOD with few steps, B at
fine LOD. Disable steps when `s < ~4·Δ` (`Δ` = sample spacing) and fade with
`smoothstep(2Δ, 4Δ, s)`.

**Sources:** §8 (terrace/strata operators; CRB flow thickness).

### 3.4 Escarpment, trap margin and inverted topography

**Produces:** steep province margins (10–300 m cliffs), mesas and buttes where
flows filled paleo-valleys that later erosion exhumed. Detail: fine LOD.

**Inputs:** province mask, pre-basalt surface `h0`, flow thickness field,
drainage.

**Algorithm:**

```
# margin
h += H_edge · (1 − smoothstep(R−w, R, d))

# valley fill: thicken where the pre-basalt surface is low
fill = clamp((h0_ref − h0) / depth, 0, 1)
h += t_fill · fill · provinceMask

# inverted topography: keep the fill field for a later erosion stage,
# or fake the mesa now
mesa = smoothstep(fillMin, fillMax, fill) · (1 − smoothstep(0, r, |drainage − chosen|))
```

The mesa is only geometrically correct if a later erosion stage removes the
softer surroundings; otherwise it looks like a random bump. Prefer to leave the
fill field in the data and let erosion do the inversion.

**Parameters:** cliff height 10–300 m; margin width 1–5 samples; fill depth
10–200 m; mesa radius 1–10 km.

**Cost/LOD:** O(1) for the margin, O(n log n) for drainage. Fine LOD only.

**Sources:** §8 (NPS inverted topography; Gaea/Houdini strata operators).

### 3.5 Lava-flow emplacement simulation (local patches)

**Produces:** flow lobes, channels, inflation ridges and flow-field margins at
10 m–10 km scale. Detail: high LOD, local only.

**Inputs:** local DEM, vent locations, eruption rate, duration, rheology proxy
(viscosity, yield strength), slope threshold.

**Algorithm:** two practical choices.

- Probabilistic cellular automaton (MrLavaLoba): lava spreads cell to cell with
  a probability weighted by slope and thickness; repeat until the volume is
  exhausted. Cheap, robust, produces realistic lobe outlines.
- Shallow-water solver (Flowy): depth-averaged lava equations on a GPU; more
  physical, more expensive.

A cheap generator-side alternative that avoids a full solver:

```
priority-flood from vents over the DEM        # O(n log n)
route the erupted volume down steepest descent
deposit where slope < s_crit, thickness ∝ 1/slope
```

**Parameters:** vents 1–20; volume 10⁻³–10³ km³ per patch; `s_crit` 0.01–0.1;
inflation 0.2–2× the initial thickness.

**Cost/LOD:** expensive, grid-based; run once per region of interest at fine
LOD and cache the result. Not suitable for the whole world or for on-demand
per-sample evaluation.

**Sources:** §8 (MrLavaLoba2 repository; Flowy paper).

### 3.6 Columnar jointing (texture only)

**Produces:** polygonal prism patterns, column diameter typically 0.2–1 m
(larger in thick sills), visible on cliff faces and flow tops. Detail: below
the world sample spacing; use as a normal/AO/detail texture, never as geometry.

**Inputs:** surface point and normal, cell size, jitter, relaxation count.

**Algorithm:** 3D Voronoi of jittered points, relaxed toward a centroidal
(hexagon-ish) configuration; the joint is the cell boundary.

```
pts    = jittered points, density 1/cell
repeat 2–5: pts = LloydRelax(pts)          # centroidal Voronoi
F1, F2 = two nearest distances
joint  = 1 − smoothstep(0, w, F2 − F1)      # thin boundary mask
```

Orient columns along the local cooling direction: vertical for flat-lying
flows, perpendicular to the surface for a sill. Apply as a perturbation of the
normal or a darkening term, not as height.

**Parameters:** cell size 0.2–1.5 m; jitter 0.1–0.3; Lloyd 2–5; joint width
2–10 % of the cell.

**Cost/LOD:** O(cells) per texel; only at detail LOD (< 1 m per sample) or as a
tiled texture. Fade out entirely below 1 m.

**Sources:** §8 (Gaea Plates; GLSL basalt shader; columnar-joint papers).

### 3.7 Oceanic plateau margin, drowning and subsidence

**Produces:** the steep submarine margin, a flat drowned top, and age-dependent
subsidence. Detail: medium LOD.

**Inputs:** plateau mask, formation depth, age, `oceanic_age`.

**Algorithm:**

```
z = z_form − k·sqrt(age)        # thermal subsidence, k ≈ 0.3–0.4 km/√My
z = min(z, seaLevel − 1000)     # soft clamp for a drowned flat top
margin: z −= M · smoothstep(R−w, R, d)   # cliff down to the abyssal plain
```

The flat top can also be a wave-erosion level: clamp near sea level during
formation, then subside. For an emergent plateau, allow `z > 0` and let the
ocean mask follow; the coastline must be recomputed, not painted.

**Parameters:** formation depth 0–2 km below sea level; `k` 0.3–0.4 km/√My;
margin drop `M` 1–4 km over `w` 20–100 km.

**Cost/LOD:** O(1); every LOD.

**Sources:** §8 (Ontong Java cruise report).

## 4. Parameter cheat sheet

| Quantity | Typical range | Notes |
|---|---|---|
| Province radius | 100–2000 km | oceanic plateaus at the large end |
| Province area | 10⁵–10⁶ km² | one per plate is already a lot |
| Total erupted thickness | 0.5–5 km | CFBP |
| Crustal thickening | 5–35 km | oceanic plateau |
| Individual flow | 1–100 m | Grande Ronde flows 1–50 m, >1000 m total |
| Flow-group step | 5–50 | number of visible terraces |
| Terrace edge fraction | 0.05–0.3 | lower = sharper, more aliasing |
| Eruptions | 10²–10³ | order of magnitude |
| Eruption volume | 10³–10⁴ km³ | individual LIP eruptions |
| Eruption rate | 10–100 km³/yr | short pulses |
| Main-phase duration | 0.1–5 My | order of magnitude |
| Column diameter | 0.2–1.5 m | texture only |
| Margin slope | 5–20° | plateau; 20–60° for a trap escarpment |
| Compensation fraction α | 0.2–0.6 | tune to depth, not to looks |

## 5. Composition and layer order

Apply the province after the tectonic base and before erosion:

1. tectonic base (plate boundaries, crust, elevation);
2. province: add thickness and elevation, tag `rock_type` and the assumed
   setting;
3. isostatic adjustment, if the world does not already do it: one global pass,
   never per province, or the same load is counted twice;
4. erosion (later stage): exhumes inverted topography and carves the mesas;
5. fine detail: columnar texture, flow margins.

Rules:

- Oceanic branch: add to `thickness` and derive elevation with §3.1; do not
  change `crust_type` unless the plateau is meant to become continental.
- Continental branch: add to `elevation`; leave `crust_type` alone.
- Blend against the base with `max` or a soft mask so the province does not
  trench into existing mountains.
- Clamp the accumulated thickness (`0 ≤ t ≤ 5 km` subaerial, `≤ 35 km` crustal)
  and normalise overlapping provinces with a soft-OR, not a sum.
- Do not move plate boundaries, ridge axes or existing orogens.
- Leave the pre-erosion fill field in the data if a later erosion stage will
  invert it.

## 6. LOD plan

| LOD (sample spacing Δ) | Include | Exclude |
|---|---|---|
| Coarse (≥ 100 km) | footprint, isostatic dome, tabular shape, first margin | steps, escarpment, mesas, columns |
| Medium (25–100 km) | 2–6 terrace levels, lobe noise at ≥ 4Δ, one cliff step | per-flow margins, columnar texture |
| Fine (5–25 km) | 5–20 flow units, escarpment, valley fill, talus | columns |
| Detail (< 5 km) | per-flow onlap, inflation ridges, mesa edges | anything below 2Δ |

Aliasing rule: a feature of wavelength `L` fades out as `L` approaches `4Δ`,
e.g. `visible = smoothstep(2Δ, 4Δ, L)`. This applies to terrace steps, column
spacing and flow lobes alike.

## 7. Pitfalls

- **Seams and poles.** Evaluate 3D noise at the unit vector `p`, never 2D noise
  in `(lat, lon)`. Compute distance as `2·asin(min(1, |p−q|/2))` and clamp dots
  to `[−1, 1]`. Masks based on `atan2` wrap at the antimeridian.
- **Aliasing.** Hard terraces and 1 m columns become contour-line garbage at
  25 km. Always smooth a step over at least one sample and fade it out with the
  rule above.
- **Double counting isostasy.** Adding both crustal thickening and its elevation
  is only correct once: either derive elevation from thickness, or apply a
  separate global isostatic pass, not both.
- **Over/undershoot.** Sum many overlapping centres and the pile exceeds any
  plausible thickness. Clamp, normalise, and prefer `max` for overlapping
  provinces.
- **Undershoot.** A pure dome is a pancake. The flat top plus the steep margin,
  or the terrace steps, carry the identity; a single Gaussian does not.
- **Masking.** A province placed over a mountain range must either overprint it
  deliberately (traps) or be suppressed by a base-elevation mask. Decide and
  document which.
- **Coastline.** An emergent plateau or a basalt flow into the sea changes the
  land/ocean mask. Recompute the mask from elevation; do not paint a coastline.
- **Scale confusion.** A 25 km sample cannot represent a 1 m column or a 5 m
  flow. Those belong to texture and LOD, not to world samples.
- **Determinism.** Seed every jitter and centre placement; never iterate over a
  map to place centres.
- **Overprinting other features.** A CFBP next to a rift or a subduction zone
  must not delete the rift or the arc; blend, and keep the province on one
  plate.
- **Assumption leakage.** Since yaee has no plume cue, the setting is invented.
  Write it into the data, so a reader of the datafile can tell an assumed plume
  from an inferred one.

## 8. References

Access status: `opened` = link fetched and read during this research;
`not opened` = cited from the literature, not fetched here (paywalled or book).

### Opened, open access

| Topic | Source |
|---|---|
| Ontong Java structure, depth, crustal thickness | Schmidt Ocean Institute, *Ontong Java Plateau* cruise report, <https://schmidtocean.org/wp-content/uploads/fk141015_ontong_java_final_project_report.pdf> |
| Columbia River Basalt Group, province scale and flows | Washington DNR, *Columbia Basin flood basalts*, <https://wa100.dnr.wa.gov/columbia-basin/flood-basalts> |
| Inverted topography | NPS, *Volcanic inverted topography*, <https://nps.gov/articles/000/volcanic-inverted-topography.htm> |
| Terrace operator | Houdini `heightfield_terrace`, <https://www.sidefx.com/docs/houdini/nodes/cop/heightfield_terrace.html> |
| Strata/material layering | Houdini `heightfield_strata`, <https://www.sidefx.com/docs/houdini/nodes/cop/heightfield_strata.html> |
| Terrace operator | Gaea `Terraces`, <https://docs.gaea.app/reference/nodes/surface/terraces.html> |
| Stratification | Gaea `Stratify`, <https://docs.gaea.app/reference/nodes/surface/stratify.html> |
| Columnar/plate patterns | Gaea `Plates`, <https://docs.gaea.app/reference/nodes/terrain/plates.html> |
| Basalt shading detail | GLSL basalt headland, <https://raw.githubusercontent.com/gokayfem/glsl-studies/main/terrain/lib/05_basalt_headland.glsl> |
| Lava flow simulation (CA) | MrLavaLoba2, <https://github.com/demichie/MrLavaLoba2> |
| Lava flow simulation (GPU) | Flowy, <https://arxiv.org/html/2405.20144v3> |

### Not opened

| Topic | Citation |
|---|---|
| LIP dimensions and consequences | Coffin & Eldholm, 1994, *Large igneous provinces: crustal structure, dimensions, and external consequences*, Reviews of Geophysics 32(1), 1–36. [paywalled] |
| LIP definition | Bryan & Ernst, 2008, *Revised definition of Large Igneous Provinces (LIPs)*, Earth-Science Reviews 86, 175–202. [paywalled] |
| Plume-head model | Richards, Duncan & Courtillot, 1989, *Flood basalts and hot-spot tracks: plume heads and tails*, Science 246, 103–107. [paywalled] |
| Volcanic margins and rift magmatism | White & McKenzie, 1989, *Magmatism at rift zones: the generation of volcanic continental margins and flood basalts*, JGR 94(B6), 7685–7729. [paywalled] |
| Oceanic and continental LIPs | Mahoney & Coffin (eds.), 1997, *Large Igneous Provinces: Continental, Oceanic, and Planetary Flood Volcanism*, AGU Geophysical Monograph 100. [book] |
| LIP synthesis | Ernst, 2014, *Large Igneous Provinces*, Cambridge University Press. [book] |
| Flood basalt emplacement | Self, Thordarson & Keszthelyi, 1997, *Emplacement of continental flood basalt lava flows*, in AGU Monograph 100. [book] |
| Roza flow field | Thordarson & Self, 1998, *The Roza Member, Columbia River Basalt Group*, JGR 103(B11), 27411–27445. [paywalled] |
| Ages of flood basalts | Courtillot & Renne, 2003, *On the ages of flood basalt events*, Comptes Rendus Geoscience 335, 113–140. [paywalled] |
| Columnar joint scaling | Goehring & Morris, 2008, *Scaling of columnar joints in basalt*, JGR Solid Earth 113. [paywalled] |
| Columnar joint model | Budkewitsch & Robin, 1994, *Modelling the evolution of columnar joints*, Journal of Volcanology and Geothermal Research 59, 83–94. [paywalled] |
| Isostasy | Turcotte & Schubert, 2002, *Geodynamics*, 2nd ed., Cambridge University Press, ch. 5. [book] |
