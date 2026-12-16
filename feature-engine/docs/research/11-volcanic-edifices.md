# 11. Volcanic edifices and landforms

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

Research notes for the feature-engine: how procedural systems build volcanic landforms, which
parameters matter, and which yaee cues can anchor them. Units are km and My. All directions are
unit vectors on the sphere. Bracketed numbers refer to the References.

This document is about **generation**. Nothing here is evidence that a yaee world contains a
volcano; section 4 states exactly what yaee does and does not record.

## 1. What they are and their components

A volcanic edifice is a constructional pile of erupted material. Four layers of vocabulary stay
distinct [1]:

| Layer | Examples | Geometric role in a generator |
|---|---|---|
| Process | magmatism, eruption, collapse | picks where and how strongly something is stamped |
| Setting | arc, rift, intraplate | a mask or placement prior, never a shape |
| Edifice / landform | stratovolcano, shield, scoria cone, fissure field, caldera | the height-field stamp |
| Material | lava, tephra, spatter, ignimbrite | affects roughness, slope and crater depth, not placement |

### Components

| Component | Geometry | Typical scale | Source |
|---|---|---|---|
| Flank / edifice | smooth radial profile, possibly elongated | radius 0.3–60 km; height 0.05–4.5 km | [2][3][7] |
| Summit crater | bowl inside a raised rim | radius 0.05–0.5 of edifice radius; depth 0.1–0.5 of edifice height | [5][7] |
| Caldera | large depression: floor, wall, rim, optional resurgent dome and post-caldera cones | diameter 1.5–100 km; depth 0.25–1.2 km | [8][9][13] |
| Fissure / dike line | line or en-echelon line source | length 0.5–25 km; dike thickness < 10 m | [11][12] |
| Spatter rampart / cone | ridge or small cone on the fissure | height 4–100 m; width 0.1–0.6 km | [11][12][14] |
| Scoria cone | straight-sided cone with a large crater | height 10–300 m; base width 0.2–2 km | [14][15] |
| Lava flow field | lobate sheet or apron downslope of a vent | thickness 1–50 m; runout up to hundreds of km | [11][16] |
| Radial gully network | valleys radiating from the summit | 2–5 basins per km of contour on lower flanks | [18] |

### Morphology signatures

| Form | Radial profile | H/W | Flank slope | Summit feature |
|---|---|---|---|---|
| Stratovolcano / composite cone | concave up: gentle base, steep summit [3] | 0.08–0.38 for the generator ranges R 8–20 km, H 1.5–3 km [7] | mean ≈H/R ≈10°, 15–30° near the summit for `k = 1.5` | small crater, sometimes a caldera |
| Shield volcano | convex up: gentle summit, steeper mid-flank, gentle base | ≈0.05 (heights ≈1/20 of widths) [2] | 2–3° low, ≈10° mid [2] | summit crater or caldera |
| Scoria / spatter cone | nearly straight sides | measured means 0.054 (36.5 m / 675 m) and 0.037 (11.5 / 311 m) [14] | up to 35° fresh, 15–20° eroded [15] | crater width ≈0.28 of cone width (mean 188 m / 675 m) [14] |
| Fissure field | ridge or cone chain along a line | — | 5–30° on cones | aligned vents, ramparts |
| Caldera | closed depression with a rim | depth/diameter ≈0.05–0.15 (Crater Lake 1.2 km / 8–10 km) [9] | steep wall | floor, ring faults, dome |

Sources: [2] for shields, [7] for the procedural ranges, [9] for Crater Lake, [14][15] for scoria
cones, [11][12] for fissures, [8] for the ring-fault structure.

## 2. Generation methods

Every method below states **what it produces**, its **inputs**, **parameters**, and **cost / LOD
suitability**. The recurring pattern is: an analytic profile supplies the large shape, band-limited
noise supplies texture, and a mask or stamp operation composite places it.

### 2.1 Analytic radial cone profile

**Produces.** A smooth edifice of arbitrary radius, exactly evaluable at any point.

**Inputs.** Vent centre `c` (unit vector), base radius `R_v` (km), height `H` (km), profile family,
optional orientation for elongation.

**Core formula.** For query `p`, with `θ = atan2(‖p×c‖, p·c)` and `x = R_planet·θ / R_v`:

```text
h(p) = H · f(x) · (1 + roughness · n(p)),      f(x) = 0 for x ≥ 1
```

| `f(x)` | Shape | Use |
|---|---|---|
| `1 − x` | straight cone | scoria / spatter cone |
| `(1 − x)^k`, `k = 1.5` | concave up | stratovolcano [7] |
| `(1 − x)^k`, `k = 2.5–4` | strongly concave, peaked summit | sharp composite cone / lava dome |
| `(1 − x²)^k`, `k = 1.5` | convex up, flat at summit and base | shield volcano [7] |
| `1 − x²(3 − 2x)` | convex up (smoothstep) | shield, flatter base |
| `exp(−x/λ)`, truncated at `3λ` | concave up, no finite base | flank-only detail |

`k = 1.5` and the `(1 − x²)^1.5` shield are the profiles used by the volcanic landform pass in
[7]. The commercial nodes expose a single **flank curve exponent** over 0.4–3, default 1: above 1 is
the stratovolcano profile, below 1 is the shield-like domed profile, 1 is a straight cone [5].
Gaea exposes only scale, height, mouth, bulk, surface, position and seed [4].

**Typical parameters.**

| Parameter | Observed range | Suggested default | Source |
|---|---|---|---|
| Strato radius `R_v` | 8–20 km (island arc 8–14, continental 10–20) | 12 km | [7] |
| Strato height `H` | 1.5–3 km above base (composite cones may rise ≈2.4 km), cap at 6.8 km elevation | 2.2 km | [7][13] |
| Strato profile exponent | 1.5 typical; 2.1 in another implementation | 1.8 | [7][19] |
| Shield radius `R_v` | 30–60 km (Mauna Loa basal diameter > 100 km) | 40 km | [2][7] |
| Shield height `H` | 1.8–4.5 km | 2.5 km | [7] |
| Shield H/W | ≈0.05 (heights ≈1/20 of widths) | 0.05 | [2] |
| Scoria cone radius | 0.35–0.9 km | 0.5 km | [7][14] |
| Scoria cone height | 60–250 m (mean measured 36.5 m) | 0.12 km | [7][14] |
| Cone spacing | 20–45 km for arcs; 2.4 km mean separation in a cone field | 30 km | [7][14] |

A DEM-based morphometric treatment of shield volcanoes is [20] (full text paywalled).

**Noise on the flank.** The standard pipeline multiplies or adds fractal noise to the cone:
World Machine combines a radial gradient with Perlin noise using a power combiner, then a
bias/gain curve, then a ramp to cut the crater [6]. A crater sample composes a cone node, Perlin
noise shaped by a curve, and a curve-edited circular mask [24]. The commercial volcano node adds
fbm roughness (default 0.12, range 0–0.6) and fades it to zero over the outer 15% of the radius so
the base meets the ground without a jagged rim [5]. A cone-with-crater height function in [25] is
`H·(t^1.6 − 0.35·crater)` with `t = smoothstep(R, 0, d)`,
`crater = smoothstep(0.14R, 0.056R, d)`, defaults `R = 2.2 km`, `H = 1.1 km`. A stratovolcano built
in a landscape-evolution code uses `2650 m · max(0, 1 − r/8.2 km)^2.1 · (1 + 0.05·fbm)` before
erosion [19].

**Cost / LOD.** O(1) per vent per query: one dot product, one `atan2`, one polynomial. The shortest
wavelength is set by `R_v` and `k`: at 25 km spacing a 10–20 km radius cone is several samples
across and survives, while at 400 km spacing it is below the band and should be skipped. Noise
octaves are the only variable cost and are band-limited individually.

### 2.2 Crater stamp

**Produces.** A summit bowl with a raised rim, or the same shape inverted for a maar.

**Inputs.** Distance from the vent `s`, crater radius `R_c`, depth `D`, rim height `L`, rim width `w`.

**Core formula.** With `x = s / R_c`, the impact-crater shader in [10] uses:

```text
interior = D·(x² − 1) + L·x⁴          // −D at the centre, L at the rim
exterior = L·x⁻³                      // ejecta-like decay outside
h        = smin(interior, exterior, k) // k rounds the crest
```

A simpler heightmap implementation [21] uses `h = L − D(1 − x²)` inside and `h = L/x` outside; the
two agree at `x = 1` but the second has a slope kink at the rim. The crater node in [22] exposes
count, size, size variation, depth, rim height, edge noise, overlap mode (add / min / max),
roughness, roughness scale, roughness mask and warp. Rim height and depth are relative
amplitudes because the field is normalised afterwards [22].

**Typical parameters.**

| Parameter | Range | Default | Source |
|---|---|---|---|
| Crater radius / edifice radius | 0.05–0.5 | 0.15 (strato), 0.08–0.15 (shield caldera) | [5][7][14] |
| Crater depth / edifice height | 0.1–0.65 | 0.3 | [5][14] |
| Rim height / crater depth | 0.1–0.3 | 0.2 | [10] |
| Rim half-width | 0.1–0.3 of crater radius | 0.2 | tuning choice, bounded by LOD |

**Pitfalls.** `D` must not exceed the local edifice height or the crater becomes a pit below the
surrounding plain; the commercial node explicitly bottoms the caldera floor at the surrounding
plane when depth = 1 [5]. The bowl and the rim must be clamped separately: `max(0, bowl)` for the
interior and a compactly supported rim, or the `1/x` tail adds height across the whole planet.

**Cost / LOD.** O(1). The rim is the shortest-wavelength part: `λ_rim ≈ 4w`. A 300 m crater with a
100 m rim has `λ ≈ 400 m` and is invisible at 25 km spacing, while the cone is not. Split the
crater into its own band-limited component (section 3.3).

### 2.3 Caldera as a cut into an edifice

**Produces.** A large closed depression whose floor truncates the summit of an existing shield or
stratovolcano, optionally with a resurgent dome and new cones inside.

**Inputs.** Parent edifice profile, caldera radius `r_c`, floor radius `r_in`, wall width, rim
height, floor depth.

**Construction used in [7].**

```text
r_in   = 0.6 · r_c
wall   = clamp(0.4 · r_c, 2.5 cells, 0.8 · R_v − r_in)
r_out  = r_in + wall
rim    = min cone height on the ring at r_out
floor  = max(base + 10 m, rim − 1000 m,
             min(cone height one cell beyond r_out − 40 m,
                 max(rim − [250..800] m, base + 0.3·(rim − base))))
h(s)   = floor                                        s ≤ r_in
       = floor + (rim − floor)(0.5 − 0.5 cos(π s′))    0 < s′ < 1,  s′ = (s − r_in)/wall
```

Caldera radius is 0.08–0.15 of the shield radius (cap 10 km) and 0.22–0.38 of the stratovolcano
radius (cap 12 km) [7]. The commercial volcano node uses a caldera radius of 0.25 of the cone radius
(range 0.05–0.5) and a depth of 0.45 of the cone height (range 0–1) [5].

**Observed scales.**

| Quantity | Value | Source |
|---|---|---|
| Crater Lake caldera | 8–10 km diameter, 1200 m deep, formed by 50 km³ of erupted magma | [9] |
| Aira and Kikai structural calderas | ≈200 km² floor (≈16 km diameter), perimeter 50–55 km; chamber roof 3–5.3 km deep | [23] |
| Collapse stages from analogue models | diameter/subsidence > 40 (downsag), 18–40 (reverse ring fault), 14–18 (peripheral downsag), < 14 (normal ring fault) | [8] |
| Ring-fault geometry | outer inward-dipping normal faults, inner outward-dipping reverse faults, central depression | [8] |

**Cost / LOD.** O(1) per caldera, but the wall width (often 1–4 km) sets a short wavelength. The
floor and rim are smooth; the wall is the band-limited part.

**Composition.** The cleanest engine form is two stack entries: an `Attenuate` entry whose
influence is 1 inside the caldera and 0 at the rim, with weight `depth / edifice height`; then an
`Add` entry for the rim. This is exactly the kind of cut the attenuation mode exists for (PLAN.md,
"Composition"). A single-feature alternative is the stamp rule from [10]:
`h = h_old·(1 − cover) + h_new`, with `cover` falling from 1 inside the rim to 0 at 1.45 radii.

### 2.4 Fissure fields, spatter ramparts and cone chains

**Produces.** A line-sourced volcanic field: a rampart ridge, a chain of spatter/scoria cones, or
both, with lava spreading from the line.

**Inputs.** A polyline on the sphere (great-circle segments), a half-width, a rampart height, a
cone count, a cone size distribution.

**Distance to a segment (exact, stable).** For endpoints `A`, `B` (unit vectors) and query `p`:

```text
u = A
v = normalize(B − (B·A)A)
φ = atan2(p·v, p·u)                    // angle in the segment plane
φc = clamp(φ, 0, angle(A,B))
q = cos(φc)·u + sin(φc)·v
d = atan2(‖p×q‖, p·q) · R_planet       // km
```

**Rampart profile.**

```text
h = H · max(0, 1 − d/w)^q · sin(π t)   // t = φc / angle(A,B), tapering to both ends
```

`q = 1` is a triangular ridge, `q = 2` a rounded one. An en-echelon fissure is several such
segments offset laterally and overlapping end to end [11][12]; the offset is a tunable fraction of
the segment length (suggested default 0.2 km for 1–10 km segments).

**Existing heightmap implementation.** [21] generates a random-walk path between two points, then
for each query finds the shortest distance to the path. Let `dec = 2·min(distToEnd)/totalLength` be
the along-path taper. Width `w`, lip `l`, drop `d` all scale by `dec`:

```text
inside  (dist < w):  h = l − (w − dist)(l − d)/w
outside:             h = l / (dist / w)
```

**Observed parameters.**

| Parameter | Value | Source |
|---|---|---|
| Fissure length | 0.5–25 km (Laki 25 km) | [11] |
| Fissure-fed lava volume | 12 km³ (Laki), 1.9 km³ (Holuhraun intruded + erupted) | [11][12] |
| Dike thickness | < 10 m, a few km high, tens of km long | [12] |
| Vent count along one fissure | tens to hundreds; Holuhraun went 57 → 10 active vents in 5 days | [12] |
| Spatter cone height | 4–24 m measured (mean 11.5 m), 40–100 m at Holuhraun | [12][14] |
| Spatter cone base width | 100–770 m (mean 311 m) | [14] |
| Cinder cone radius / height | 0.35–0.9 km / 60–250 m | [7] |
| Cone chain spacing | cluster radius 8–18 km, 6–26 cones per field | [7] |

**Cost / LOD.** O(S) per query for S segments. Keep S ≤ 64 or bucket segments by bounding cap.
Shortest wavelength is the rampart width or the cone spacing, both easily below 1 km, so a fissure
field is a fine-LOD feature.

### 2.5 Lava flow fields

**Produces.** A thickness map or inundation mask downslope of a vent. It is an apron, not an
edifice: typical thickness is metres to a few tens of metres.

**Inputs.** A routing surface (the base elevation), one or more vents, erupted volume or flow
count, and rheology-like parameters.

**Methods.**

| Method | What it does | Parameters | Cost | Source |
|---|---|---|---|---|
| Lobe-based stochastic model | places elliptical lobes in chains, each new lobe from the last, direction biased by local slope | `n_flows`, `min/max_n_lobes`, `lobe_area`, `lobe_exponent`, `max_slope_prob`, `thickening_parameter` | pack-time, O(lobes) stochastic walk | [16] |
| Probabilistic inundation (Q-LavHA) | combines probabilistic vent buffers with deterministic downslope paths to give an invasion-probability map | vent distribution, buffer lengths, slope thresholds, probability of deviation | pack-time raster | [17] |

A plain steepest-descent flood (follow the gradient, accumulate thickness where it ponds) is the
trivial fallback and needs no reference.

**Use in feature-engine.** Lava is a pack-time product, not a per-query one: route it once over the
base world during construction and store a per-sample thickness mask, or keep it as a purely radial
apron `T·exp(−(s/R_flow)²)` for a cheap approximation. [16] is a public Fortran/Python
implementation of the lobe model.

### 2.6 Radial gullies and edifice roughness

**Produces.** The barranco-like radial valleys that make an edifice read as eroded rather than as a
mathematical cone.

**Inputs.** Angular position around the vent `θ`, normalized radius `t`, a 2D noise field, a valley
count `f`, a depth share.

**Construction used in [7].**

```text
v = |noise(cos θ · f + phase, sin θ · f − phase + 1.2·t)|
g = depth · t^0.7 · (1 − smoothstep(0, 0.22, v))
h = h_cone · (1 − g)
f = 3 + R_v/4   (stratovolcano)     f = 4 + R_v/8   (shield)
depth = 0.20 (stratovolcano)        depth = 0.08 (shield)
```

**Observed spacing.** On 16 stratovolcanoes, basin counts are 2–5 per km of contour on the lower
flanks, < 2 km⁻¹ on the main flanks, and higher near the summit; drainage density falls from
≈1 km⁻¹ on young edifices to ≈0.5 km⁻¹ after 30–40% of the edifice has been eroded [18].

**Cost / LOD.** One noise lookup per octave. Observed gully spacing is 0.2–0.5 km (2–5 basins per
km of contour) [18]; the generator in [7] uses 5–15 gullies around a cone, i.e. multi-km spacing.
Either is below the 25 km base grid, so this component must be band-limited out at coarse LOD.

### 2.7 Method summary

| Method | Detail produced | Cost per query | LOD suitability |
|---|---|---|---|
| Radial profile | edifice, hundreds of km | O(1) | all LODs |
| Crater stamp | rim, 0.1–10 km | O(1) | fine only if the rim is narrow |
| Caldera cut | wall, 1–10 km | O(1) + attenuation entry | medium and fine |
| Fissure/rampart | ridge and cones, 0.05–10 km | O(S) | fine |
| Lava field | apron, 1–50 m thick | pack-time | as a baked mask |
| Radial gullies | valleys, 0.2–2 km spacing | O(octaves) | fine |

## 3. Practical notes

### 3.1 Spherical geometry

- Do all geometry on unit vectors. Never convert to latitude/longitude inside the feature: that
  introduces a seam at ±180° and a singularity at the poles.
- Use `atan2(‖p×c‖, p·c)` for the angle, not `acos(p·c)`: `acos` loses precision near 0 and π.
- Use the segment formula in 2.4 for fissures. Clamping in the tangent plane and renormalising is
  equivalent but drifts for long segments.
- A vent's local frame is `(u, v, w)` with `u = c`, `v = normalize(any − (any·u)u)`, `w = u×v`.
  Elongation is `θ' = atan2((p·w)/e, p·v)` with `e` the axis ratio.

### 3.2 Profile parameter ranges

| Knob | Low | High | Effect |
|---|---|---|---|
| `profile_exponent k` | 0.5 | 4 | < 1 dome, 1 linear, 1.5 strato, > 2 peaked |
| `crater_radius / R` | 0.05 | 0.5 | summit bowl size |
| `crater_depth / H` | 0.05 | 0.6 | bowl depth; clamp below `H` |
| `rim_height / crater_depth` | 0 | 0.4 | lip prominence |
| `caldera_radius / R` | 0.08 | 0.5 | collapse size |
| `caldera_depth / H` | 0.1 | 1.0 | attenuation weight |
| `elongation` | 1.0 | 2.5 | fissure-aligned cones |
| `roughness` | 0 | 0.6 | noise share of height |
| `gully_depth` | 0 | 0.3 | erosion look |

### 3.3 Band limiting and LOD

- Declare one `ScaleKm` per **independently band-limited component**, not one for the whole
  volcano. A 300 km shield with a 2 km caldera has two scales differing by two orders of
  magnitude. Split them into separate stack entries (edifice, caldera cut, rim, gullies) or the
  composer must drop the whole feature at 25 km spacing.
- Practical `ScaleKm`: `R_v/2` for a smooth cone; `4·w_rim` for a crater or caldera rim;
  `2·gully_spacing` for the gully field; `2·cone_spacing` for a spatter chain.
- Additive components nest exactly; attenuation does not, and PLAN.md accepts that for
  attenuation only. A caldera implemented as `Attenuate` therefore changes a coarse answer locally
  rather than adding a residual.
- `Bounds()` is the union cap of all vents plus the largest radius plus one sample-spacing margin.
  Inside a multi-vent feature, skip each vent by its own cap before evaluating it.

### 3.4 Composition and stacking

- Use `max` (or `smax` with a small blend) when edifices overlap, not `+`: two 2 km cones 5 km
  apart with 12 km radii otherwise stack to 4 km. [7] stamps with `max`, and stamps calderas with
  `min`.
- Stack order for one volcano: edifice (`Add`) → caldera cut (`Attenuate`) → rim and post-caldera
  cone (`Add`) → gullies (`Add`, or `Attenuate` for incision) → lava apron (`Add`).
- Lava should follow the terrain it flows over. If it is a baked mask, multiply its thickness by a
  slope/ponding factor; do not add a flat disc.
- Keep `DZ ≥ 0` for constructional layers. Caldera cuts are the only negative contribution, and
  their magnitude must be bounded by the edifice they cut.

### 3.5 Overshoot and degenerate cases

- Clamp the cone to 0 outside `R_v`; an untruncated exponential tail lifts the whole planet.
- Clamp the crater floor to `−0.9·local edifice height`, or the caldera digs a hole below the
  surrounding plain [5].
- Reject `R_v = 0`, `R_c = 0`, `w = 0`; return a zero modifier rather than NaN.
- When the vent spacing is less than the sum of radii, either merge the vents into one larger
  edifice or keep only the taller one; do not sum.
- A rim narrower than one query spacing must be widened to at least `2·SpacingKm` or omitted; a
  one-sample rim aliases into a spike.

### 3.6 Seams, poles, aliasing

- Poles: the profile depends only on the angle to the vent, so it is pole-safe. The gully field
  uses `θ` around the vent, which is also pole-safe because it is computed in the vent's tangent
  plane, not in latitude.
- Seams: no longitude arithmetic anywhere.
- Aliasing: every noise octave must be band-filtered; multiply noise by a window that vanishes at
  the rim and at the base so crater walls stay clean.

### 3.7 Determinism

- Draw every vent's parameters from a hash of `(seed, stable vent key)`, where the key is a
  quantised position or a record ID, never an enumeration index. Adding a vent then does not
  renumber the others.
- No `math/rand` package-level functions, no map iteration, no goroutine-order dependence
  (CLAUDE.md, "Public API").

### 3.8 Cost model

For `V` vents, `S` fissure segments and `O` noise octaves, one query costs
`O(V_visible·(1 + O) + S_visible)`. With per-vent caps and 25 km spacing, `V_visible` is typically
0–2. Keep `V ≤ 256` per layer and `S ≤ 64` per fissure.

### 3.9 Masks and vent selection

- A mask selects **where a vent may be placed**; it does not shape the cone. Build vent centres at
  construction time from masks, then evaluate the analytic profile at query time.
- Thin vents by a Poisson-disk-like minimum separation (1.3–2× the local radius) so cones do not
  merge into a wall [7].
- Weight vent density by the strength of the cue: `density ∝ clamp(0.2 + 0.8·cue, 0, 1)`, never a
  hard binary requirement on one attribute.

## 4. What yaee gives us to anchor it

yaee records tectonic model state, not volcanism. The readiness assessment for this glossary
category is:

| Phenomenon | Verdict | What is missing |
|---|---|---|
| Volcanism / magma reaching the surface | **partial cue only** for yaee's simplified active-arc proxy | melt, chemistry, volatiles, plumbing, vents, volume, timing |
| Stratovolcano / composite cone | **insufficient** | eruption history, edifice architecture, collapse, erosion |
| Shield volcano | **insufficient** | lava supply, flow stacking, vent distribution, edifice geometry |
| Fissure / rift volcanism | **insufficient** | dike/fissure geometry, magma connection, eruption sequence |
| Caldera | **insufficient** | reservoir withdrawal, roof collapse, ring faults, post-collapse history |

The arc proxy is: samples with high last-step `uplift` that the rock rule classifies as
`RockIgneous` ("active volcanic arc"), together with `OrogenyAndean` zones. That is a simplified
model classification, not a magma or eruption record.

### Available cues

| Cue (datafile section; Go field) | What it gives | Safe use here | Limit |
|---|---|---|---|
| `SFRN`; `World.SubductionFrontHistory` | ordered front vertices at step ends, `Normal` pointing into the overriding side, `Tangent`, `NormalSpeed` (km/My, positive convergence) | place arc vents 90–300 km behind the front on the overriding side, weighted by convergence speed | independent one-step snapshots; not a trench, arc, episode or track |
| `TEVT`; `World.TectonicEventHistory` | rift-split anchors per child, optional ordered child-boundary polylines, `Normal` and `NormalSpeed` (positive opening) | axis for a fissure field or spatter-cone chain; en-echelon offset from the polyline | native-sample geometry; not a fault, graben or geological rift |
| `COLL`; `World.CollisionHistory` | `Centroid`, `ConvergenceDirection`, `InfluenceRadius`, `Area`, `PeakSurge`, `Time` | optional monogenetic field centre in a deliberately fictional scenario | a terrane accretion record, not a volcano record |
| `PATH` + `BKIN`; `World.Paths`, `World.BoundaryKinematics` | final boundary spline and relative velocity; `NormalSpeed` positive is divergence | align a fissure field with a divergent boundary and its tangent | endpoint kinematics only; no history |
| `PLAT`; `World.PlateMotions`, `plate` attribute | final rotation axis and angular speed per plate | elongate cones and fissures along the local motion direction | no motion history, no boundary assignment without the sample attribute |
| `ATTR`; `uplift`, `rock_type`, `orogeny_type`, `crust_type` | last-step uplift, simplified rock class, Andean/Himalayan orogeny, oceanic/continental crust | soft weights for arc-zone vents; shields on oceanic crust; strato on continental arcs | `rock_type` is a coarse rule; no attribute records magma |
| `elevation` attribute | sampled height | routing surface for a fictional lava flow, if a flow stage is added | not terrain truth, not evidence of a volcano, and not to be copied as relief |

Per-sample attribute cues (`uplift`, `rock_type`, `orogeny_type`, `crust_type`, `plate`) need the
yaee mesh. They are the readiness addendum's provisional spatial cues, not standalone event
metadata, and locating one does not upgrade any verdict.

### Placement rules

1. **Arc stratovolcanoes.** Seed from `SFRN` vertices of the last step (earlier snapshots are
   event-time geometry that later motion has moved). Offset from the front along `Normal` by
   `d ~ N(150 km, 55 km)` clipped to 90–300 km [7]. Weight by `NormalSpeed`. Thin to 20–45 km
   spacing. This is a scenario assumption: the readiness document classifies a volcanic arc as a
   partial cue only, and an edifice as insufficient.
2. **Fissure fields.** Use `TEVT` rift-split polylines where present, else the anchors; otherwise
   a `PATH` boundary with `BoundaryKinematics.NormalSpeed > 0`. Align segments with the local
   tangent and offset them en echelon by 0.1–0.5 km.
3. **Calderas.** Never place them from a cue. Make them a parameter of a large shield or
   stratovolcano (`caldera_share`, default 0.1–0.3), following [7].
4. **Shields.** Scenario placement on oceanic crust away from convergent boundaries. yaee has no
   hotspot record, so a shield is an accepted fiction, not an inference.
5. **Cinder fields.** Along a rift trace or on the flanks of a centre; 6–26 cones in an 8–18 km
   radius cluster [7].
6. **Never** use the sign or magnitude of `elevation` as evidence of a volcano, a caldera or a
   vent. The readiness document is explicit that an elevation depression is not a caldera
   indicator.

## 5. Recommended approach for feature-engine

### 5.1 Vent record

Build one record per vent at construction time; keep it in the layer, not in the artifact.

```text
Vent {
  Centre    [3]float64   // unit vector
  Kind      uint8        // 1 strato, 2 shield, 3 scoria, 4 spatter
  RadiusKm  float64      // base radius
  HeightKm  float64
  ProfileK  float64      // f(x) = (1-x)^k or (1-x^2)^k
  CraterR   float64      // km, 0 = none
  CraterD   float64      // km
  RimKm     float64
  Elong     float64      // axis ratio, >= 1
  Axis      [3]float64   // tangent unit vector for elongation
  GullyN    int
  GullyKm   float64
  ID        uint64       // hash(seed, quantised centre, kind)
}
```

### 5.2 Layer set

| Layer | Mode | Stack entry | Key parameters |
|---|---|---|---|
| `volcanic_edifice` | `add` | first | height, radius, profile, crater, roughness, gully |
| `volcanic_caldera` | `attenuate` | after the edifice | radius, depth fraction, wall width |
| `volcanic_rim` | `add` | after the caldera | rim height, width, post-caldera cone |
| `fissure_field` | `add` | anywhere | line source, rampart width/height, cone count/size |
| `lava_apron` | `add` | last, optional | runout, thickness, baked mask |

### 5.3 Evaluation

```text
Eval(p):
  for each vent v whose cap contains p:
      theta = atan2(|p x v.Centre|, p . v.Centre)
      x     = R * theta / v.RadiusKm
      if x >= 1: continue
      f     = (1 - x)^v.ProfileK          // or (1 - x*x)^v.ProfileK
      h     = v.HeightKm * f
      h    *= 1 - v.GullyDepth * gullies(v, p, x)
      h    += v.RimKm * rimProfile(x, v.CraterR / v.RadiusKm)
      h    -= v.CraterD * bowlProfile(x, v.CraterR / v.RadiusKm)
      acc   = max(acc, h)                 // union, not sum
  return Modifier{DZ: acc, Influence: min(1, acc / Hmax)}
```

`Influence` is the normalised edifice mask so a following `Attenuate` caldera entry knows where
the edifice is.

### 5.4 Scale and bounds

| Component | `ScaleKm` | `Bounds` |
|---|---|---|
| Edifice `(1−x)^1.5` | `R_v/2` | cap over vents, `max R_v` + margin |
| Crater rim | `4·rim width` | cap over crater |
| Caldera wall | `2·wall width` | cap over caldera |
| Gully field | `2·gully spacing` | cap over edifice |
| Fissure rampart | `2·rampart width` | cap around the polyline |
| Spatter chain | `2·cone spacing` | cap around the polyline |

### 5.5 Facts

One record per edifice: `kind`, centroid, bounding cap, footprint area, `min`/`max` of `DZ`,
parent caldera ID if any, and adjacent edifice IDs (coalesced shields). IDs derive from
`(kind, seed, lowest sample index)`, so adding a layer does not renumber them.

### 5.6 Tests

- A zero mask gives a zero modifier.
- The same seed and query give the same answer; different vent order gives the same answer.
- The cone is monotone non-increasing in `x`, non-negative, and exactly zero at `x ≥ 1`.
- The caldera attenuation is 1 at the centre, 0 at the rim, and never cuts below `floor`.
- At a coarse `SpacingKm` the crater component contributes nothing while the edifice still does.
- Queries at both poles and at ±180° longitude are continuous with their neighbours.
- Overlapping vents use `max`, not a sum: two identical coincident vents give one height.

## References

1. Geological and tectonic feature glossary, section 11. `geological-feature-glossary.md` in this repository.
2. How Volcanoes Work, San Diego State University: [Shield volcanoes](https://volcanoes.sdsu.edu/shieldvolc_page.html).
3. How Volcanoes Work, San Diego State University: [Stratovolcanoes](https://volcanoes.sdsu.edu/stratovolc_page.html).
4. Gaea documentation: [Volcano node](https://docs.gaea.app/reference/nodes/terrain/volcano.html).
5. PixelForge documentation: [Volcano node](https://microbot.ch/pixelforge/docs/nodes/volcano.html).
6. World Machine: [Tutorial #2, Volcanoes](http://world-machine.com/tutorials/volcano/volcano.html).
7. davudk, *procedural-world-generation*, [src/gen/landforms/volcanic.ts](https://github.com/davudk/procedural-world-generation/blob/main/src/gen/landforms/volcanic.ts) (MIT).
8. Volcano World, Oregon State University: [Modelling caldera collapse](https://volcano.oregonstate.edu/calderacollapse).
9. USGS: [Crater Lake National Park: Presently Tranquil](https://pubs.usgs.gov/fs/crater-lake) (caldera dimensions and eruption volume).
10. gokayfem, *glsl-studies*: [03_crater.glsl](https://github.com/gokayfem/glsl-studies/blob/main/sculpt/animated/03_crater.glsl).
11. How Volcanoes Work, San Diego State University: [Fissure eruptions](https://volcanoes.sdsu.edu/Fissure.html).
12. T. Witt, T. R. Walter, D. Müller, M. T. Guðmundsson, A. Schöpa, *The Relationship Between Lava Fountaining and Vent Morphology for the 2014–2015 Holuhraun Eruption, Iceland*, Front. Earth Sci. 6, 2018. [Full text](https://www.frontiersin.org/journals/earth-science/articles/10.3389/feart.2018.00235/full).
13. USGS: [Principal Types of Volcanoes](https://pubs.usgs.gov/gip/volc/types.html).
14. R. Becerra-Ramírez, J. Dóniz-Páez, E. González, *Morphometric Analysis of Scoria Cones … Campo de Calatrava*, Land 11(6), 917, 2022. [Open access](https://www.mdpi.com/2073-445x/11/6/917).
15. How Volcanoes Work, San Diego State University: [Scoria cones](https://volcanoes.sdsu.edu/scoriacone_page.html).
16. M. de' Michieli Vitturi, S. Tarquini, *MrLavaLoba2*, stochastic lobe-based lava-flow model, [source code](https://github.com/demichie/MrLavaLoba2) (Apache-2.0).
17. S. Mossoux et al., *Q-LAVHA: A flexible GIS plugin to simulate lava flows*, Computers & Geosciences 97, 2016. [DOI](https://doi.org/10.1016/j.cageo.2016.09.003) (abstract/citation page only; full text paywalled).
18. D. O'Hara et al., *Time-varying drainage basin development and erosion on volcanic edifices*, Earth Surf. Dynam. 12, 709–726, 2024. [Open access](https://esurf.copernicus.org/articles/12/709/2024/). Analysis code: [Volc_Packages](https://github.com/danjohara/Volc_Packages) (MIT).
19. Starwaves1, *Uplift*: [island/gen_island.py](https://github.com/Starwaves1/Uplift/blob/main/island/gen_island.py).
20. P. Grosse, M. Kervyn, *Morphometry of terrestrial shield volcanoes*, Geomorphology 304, 2018. [DOI](https://doi.org/10.1016/j.geomorph.2017.12.017) (citation page only; full text paywalled).
21. Flokey82, *go_gens*: [genheightmap](https://pkg.go.dev/github.com/Flokey82/go_gens/genheightmap), functions `GenVolCone`, `GenCrater`, `GenFissure` (Apache-2.0).
22. PixelForge documentation: [Crater node](https://microbot.ch/pixelforge/docs/nodes/crater.html).
23. N. Geshi, I. Miyagi, G. Saito, C. E. Conway, *Caldera collapse thresholds correlate with magma chamber dimensions*, Sci. Rep. 13, 7463, 2023. [Open access](https://pmc.ncbi.nlm.nih.gov/articles/PMC10167209/).
24. Wysilab: [Crater terrain sample](https://wysilab.com/OnLineDocumentation/Examples/Examples_Crater.html) (cone + noise + mask composition).
25. AskAlice, *threejs-worldgen*: [packages/biomes/src/world.ts](https://github.com/AskAlice/threejs-worldgen/blob/main/packages/biomes/src/world.ts) (volcano cone with crater, default radius 2.2 km, height 1.1 km).
