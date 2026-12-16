# 7. Continental rift, graben, horst, and rift shoulder

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

How procedural systems generate extensional terrain, and what a band-limited
height-field engine can build from yaee's cues.

Units: kilometres (km), km per million years (km/My). Distances on the sphere
are great-circle distances unless stated otherwise.

## What it is and its components

A continental rift is a province, not a single landform. Its parts are separate
generation primitives with separate scales. The same primitives make fault-block
terrain at smaller scale, without a plate boundary [R27].

| Term | Definition | Typical scale |
|------|------------|---------------|
| Continental rift | Region where extension stretches and thins continental lithosphere. | 30–150 km wide valley; 100–300 km across the uplifted province; up to thousands of km long |
| Graben | Block dropped between two normal faults that dip toward it. | 10–100 km wide; throw 1–6 km |
| Half-graben | One dominant border fault; the hanging wall tilts toward it. More common than a full graben. | 20–50 km wide; 50–200 km long |
| Horst | Block left standing between faults that dip away from it. | 10–30 km wide; 1–3 km relief |
| Rift shoulder | Uplifted flank outside the fault zone, from flexure or isostasy. | 1–5 km high; 50–200 km wide |
| Border fault | Master normal fault bounding a basin; the escarpment. | Throw 1–6 km (to 10 km); dip 30–70° |
| Relay ramp | Tilted surface transferring displacement between overlapping fault segments. | Overlap 10–30 km; separation 2–20 km |
| Accommodation zone | Transfer zone between segments of opposite polarity. | 10–50 km wide |
| Rift segment | Fault-bounded basin unit; polarity alternates along the rift. | 50–200 km long |
| Axial floor | Lowest part of the rift, often a lake or volcanic axis. | 5–50 km wide |

Sources for the ranges: East African Rift [R11] [R12] [R14], Basin and Range
[R25] [R26], Venus rifts [R24], rift shoulders [R18]. Definitions of graben,
half-graben, and horst: [R31] [R32]. Relay ramps: [R15]. Where no source is
named for a scale, it is a generator starting value, not a measurement.

Cross-section of one half-graben (not to scale):

```text
  shoulder crest
       ▲
       │ footwall crest uplift (0.3–4 km incl. shoulder), flexure alpha (50–200 km)
  ╭────┴─────╮
──╯          ╰─────┐ border fault: throw D = S + U (1–6 km)
                   │
      hanging wall │
      tilt toward  │╲
      the fault    │ ╲
                   │  ╰────────────── axial floor (lake / fill)
   hinge ──────────┘
   |<──── W (20–50 km) ────>|
```

Landform to primitive:

| Landform | Built from |
|----------|-------------|
| Half-graben | One border-fault step plus hanging-wall tilt plus footwall flexure |
| Full graben | Two half-grabens facing each other, or two opposite fault steps |
| Horst | Footwall between two half-grabens of opposite polarity |
| Tilted block train | Repeated half-grabens of the same polarity (domino model) |
| Relay ramp | Two overlapping segments whose throws sum to a constant |
| Accommodation zone | Polarity flip with both throws tapered to zero at the flip |
| Rift shoulder | Flexural decay outward from the footwall |
| Axial graben | A small nested graben pair at the rift floor |

## Generation methods

Each method states what it produces and at what detail, its inputs, parameters,
cost, and LOD suitability. Methods are ordered from the cheapest stylized
shapes to the most structural.

### M1. Boundary classification (an input, not a landform)

- **Produces:** A set of boundary samples labelled divergent, convergent, or
  transform, with a relative velocity vector. This is the mask and axis input
  for every other method.
- **Inputs:** Per-sample plate IDs, each plate's Euler pole and angular speed,
  and per-sample position. A neighbour pair is divergent when the relative
  velocity points from one plate toward the other.
- **Parameters:** Angular-speed sign convention; divergence threshold (a
  fraction of relative speed); smoothing passes over the boundary set.
- **Cost and LOD:** One pass over samples and their neighbours, O(n). The mask
  lives at base-world sample resolution, so it has no detail below one sample
  spacing.
- **Public examples:** Alien-Worlds-Generator `findCollisions` classifies by
  the sign of the normal component, with a threshold of `0.3 × dt` [R7];
  Azgaar's plate-simulation PR lists per-boundary elevation deltas, including
  "Continental rift (divergent): −18 to −33" on a 0–100 height scale [R8];
  WorldEngine's plate step [R9]. FioDev's Unity demo turns divergence into a
  magma chamber instead of graben relief [R10].

### M2. Distance-field graben profile

- **Produces:** A symmetric or slightly asymmetric trough with shoulders,
  driven by distance from the rift axis. At mesh detail: one value per sample.
- **Inputs:** Axis samples (boundary or event trace); graph distance over the
  sample mesh or great-circle distance to the axis polyline; fractal noise.
  Distance-field elevation on a sphere is the common structure [R28].
- **Parameters (Alien-Worlds-Generator, in units of mesh cells before scaling
  by `sqrt(regions/10000)`) [R7]:**
  - Rift half-width: 4 cells.
  - Axis: −0.15 elevation, plus ridged noise × 0.04.
  - Floor (0.5–1.5 cells): −0.12 × (1 − 0.3 t), plus noise × 0.03 × (1 − t).
  - Shoulder (1.5–2.5 cells): +0.03 × (1 − t).
  - Fade (2.5–4 cells): smoothstep back to 0.
  - In that generator 1.0 elevation is about 10 km, so the trough is about
    1.5 km deep and the shoulder about 0.3 km high.
- **Parameterization of a rift primitive** (Hesiod Rift node) [R5]: radius
  (half-width), depth, bottom extent, bottom profile and sharpness, outer
  profile and sharpness, outer slope, axial slope, gain, gamma, noise type,
  spatial frequency, amplitude, smoothing radius. Gaea's Fault primitive is the
  simpler 2D version: width, depth, shrink, scale, chaos, X, Y, angle, seed [R6].
- **Cost and LOD:** BFS is O(n) once; a query interpolates three samples plus
  noise, O(1). If the profile is evaluated analytically from the axis polyline
  instead, a query costs O(vertices in cap). The profile's shortest wavelength
  is about twice the floor width, so at 25 km query spacing the floor must be
  at least ~25 km wide to survive the band. Shoulders of 100 km and more
  survive coarse LOD.

### M3. Half-graben cross-section (tilt block)

- **Produces:** An asymmetric basin: steep border-fault escarpment on one side,
  a hanging wall that dips toward it, a hinge on the other side, and a flexural
  footwall high. This is the core primitive for graben, horst, and shoulder
  together.
- **Inputs:** Axis or border-fault polyline, polarity, and the profile
  parameters below.
- **Parameters:** Hanging-wall subsidence S = 0.8 D; footwall uplift U = 0.2 D
  (hanging-wall subsidence exceeds footwall uplift roughly five-fold
  [R16], and 2–2.7 km versus 0.7–1.4 km in the North Sea example [R35]);
  throw D 1–6 km; basin width W 20–50 km; block tilt 5–30°; fault dip 45–60°
  initially, rotating toward 30° lock-up in the domino model [R17]; flexural
  parameter alpha 50–200 km.
- **Cost and LOD:** Closed form per point given distance to the fault, O(1)
  for one segment. The basin width W sets the shortest wavelength (about 2W =
  40–100 km); the scarp width is much shorter and must be dropped at coarse
  LOD.

### M4. Segmentation, polarity, and relay ramps

- **Produces:** A rift made of linked basins rather than one trough: alternating
  half-graben polarity, overlapping fault tips, relay ramps, accommodation
  zones, and a along-strike throw envelope that falls to zero at segment ends.
- **Inputs:** Axis polyline, segment layout, polarity sequence, throw envelope.
- **Parameters (starting values):** Segment length 50–200 km; overlap 10–30 km;
  across-strike separation 2–20 km; overlap/separation ratio 1–3; maximum
  throw 1–6 km,
  tapering elliptically toward segment tips. Displacement is conserved across
  a relay: the two segments' throws sum to roughly the maximum [R15].
- **Cost and LOD:** Sum over segments near the query, cheap with per-segment
  caps. Segment length is a large scale, so this survives coarse LOD; the ramp
  itself is 10–30 km wide and needs at least two samples across.

### M5. Flexural rift shoulder

- **Produces:** Broad uplift outside the rift that decays away from the fault,
  asymmetric when there is one border fault (steep escarpment toward the rift,
  concave-up slope away) [R18] [R34].
- **Inputs:** Rift edge polyline, amplitude, flexural parameter.
- **Parameters:** Amplitude 1–4 km (shoulders are 1–5 km high across continental
  rifts [R18]; up to 3 km above surroundings in East Africa, >4 km at Rwenzori
  [R14]; ~1.3 km above the rift floor in the Chorowicz profile [R12]);
  alpha 50–200 km.
- **Model:** Rift-flank uplift is commonly modelled as flexural rebound after
  mechanical unloading of the lithosphere during extension [R20]. For an
  elastic plate, `D = E Te³ / (12 (1 − ν²))` and
  `alpha = (4D / (rho_m g))^(1/4)`, with `E` Young's modulus, `ν` Poisson's
  ratio, `Te` the elastic thickness, `rho_m` mantle density, and `g` gravity
  [R21]. `Te` is tens of km (about 23 km at the Rio Grande [R18]), which gives
  `alpha` of 50–200 km. The deflection is a damped sinusoid
  `w(x) ∝ exp(−x/alpha) (cos(x/alpha) + sin(x/alpha))`; the first lobe is the
  shoulder and the next is a shallow forebulge. A plain `exp(−x/alpha)` is the
  practical approximation when the forebulge is unwanted.
- **Observed shape:** At Corinth the footwall uplifts exponentially toward the
  bounding fault for more than 50 km, and the amplitude along strike follows a
  parabola with a wavelength above 60 km [R19].
- **Cost and LOD:** O(1) per point, analytic. alpha is 50–200 km, so it is the
  most coarse-LOD-stable component of the whole feature.

### M6. Domino block train (Basin and Range style)

- **Produces:** A repeating sawtooth of tilted blocks: ranges and basins of
  comparable width, each block rotated in the same sense.
- **Inputs:** Extension direction, block width, throw, tilt.
- **Parameters:** Block spacing 25–35 km crest to crest; basins 10–20 km wide;
  blocks about 30 km across; relief 1–3 km; fault dips 30–70°; total extension
  50–100% [R25] [R26].
- **Cost and LOD:** Closed form per point (`f = frac(x / W_b)` inside each
  block), O(1). The repeat length W_b is the shortest wavelength; at 25 km
  spacing a 25–35 km block train is right at the limit and will look like a
  smooth alternating ridge.

### M7. Poisson faulting (recursive fault displacement)

- **Produces:** Blocky terrain with fault-bounded highs and lows at many scales;
  a fractional Brownian surface when enough faults are applied.
- **Inputs:** Random fault planes (point plus unit normal), a displacement per
  fault, and optionally a distance weighting.
- **Parameters:** Fault radius at least 10% of the smaller height-field side;
  10–50 faults for local landforms, thousands for an fBs [R4]; displacement
  `Delta h` per fault; distance weight `g(r) = (1 − (r/R)²)²` for `r < R`,
  otherwise 0 [R3]. To make a graben, apply two nearby parallel faults with
  opposite displacement signs; a sequence of random signs makes horsts and
  grabens together. Faulting is one of the standard procedural terrain families
  reviewed in [R2].
- **Cost and LOD:** O(samples × faults) for a grid build; O(faults in cap) per
  query if faults are stored individually. Each fault has a radius, so it can
  declare a scale and be skipped at coarse LOD. The displacement across a fault
  is a step, which aliases if sampled coarsely: smooth it to the query spacing,
  or sum the faults into a low-frequency field.

### M8. Fault-scarp diffusion

- **Produces:** The local shape of one escarpment after erosion: a rounded step
  instead of a vertical cut.
- **Inputs:** Fault line, scarp height, diffusivity, time.
- **Parameters:** `z(x,t) = (a/2) erf(x / (2 sqrt(K t))) + b x`, where `a` is
  scarp height, `b` the far-field slope, `K` the hillslope diffusivity in
  m²/yr, and `t` the elapsed time [R22]. The step is spread over
  `|x| ≲ 2 sqrt(K t)`, so the full transition width is about `4 sqrt(K t)`:
  with `K = 10⁻² m²/yr` and `t = 10⁵ yr`, about 126 m.
- **Cost and LOD:** O(1) per point if `Kt` is a parameter; a real diffusion
  solve is iterative and belongs to a pack-time stage. At 25 km sample spacing
  the whole scarp is sub-sample, so this component is only evaluable at fine
  LOD; it must be skipped, not aliased, at coarse LOD.
- **Public code:** `markmbaum/fault-scarp` solves the diffusion profile
  numerically [R23].

### M9. Warped Voronoi plate split (event scale)

- **Produces:** A plate broken into 2–4 fragments, followed by divergence and
  new crust between them. It produces a rift setting and later an ocean, not
  graben relief.
- **Inputs:** A plate region, its samples, and a warp noise.
- **Parameters:** Fragment count `n ∈ [2,4]`; random centroids; Voronoi cells
  warped to make irregular fracture lines; a random diverging direction per
  fragment; Poisson event probability `P = λ e^{−λ}` with
  `λ = λ0 f(x_P) A/A0` [R1]. `P` is the probability of exactly one event; for
  "at least one", use `1 − e^{−λ}`.
- **Cost and LOD:** One event over the plate's samples, O(n) at event time. The
  result is an event record that seeds later layers; it is not a per-query
  function.

### Summary

| Method | Detail it produces | Inputs | Cost per query | Coarse LOD |
|--------|--------------------|--------|----------------|------------|
| M1 classification | Mask at base-world resolution | Plate IDs, Euler poles, crust | O(n) once | Full |
| M2 distance profile | Trough and shoulders, 100 km scale | Axis, distance field, noise | O(1) | Good if floor ≥ 2Δ |
| M3 half-graben | Basin, scarp, shoulder | Fault line, polarity, D, W, alpha | O(1) | Basin marginal at 25 km; shoulder good |
| M4 segmentation | Linked basins, ramps | Axis, segments, polarity | O(segments) | Good |
| M5 flexure | Broad shoulder | Axis, amplitude, alpha | O(1) | Best |
| M6 domino train | Ranges and basins | Block width, throw, tilt | O(1) | Marginal at 25 km |
| M7 Poisson faulting | Blocky multiscale terrain | Fault planes, displacement | O(faults) | Fault step aliases; needs smoothing |
| M8 scarp diffusion | Escarpment rounding | Fault line, a, K, t | O(1) | Drop below band |
| M9 Voronoi split | Plate fragmentation event | Plate region, warp | Event only | Not a query |

## Practical notes

### Profile formulas

One half-graben, signed distance `d` from the border fault (positive into the
footwall), `H(d/w) = ½ (1 + erf(d/w))`:

```text
S  = 0.8 D                     hanging-wall subsidence of the basin floor, km
U  = 0.2 D                     footwall crest uplift, km
w  = max(scarp_half_width, Δ)   smoothing half-width, km; Δ is query spacing
zf = -S + (S + U exp(-max(d,0)/alpha)) H(d/w)
if -W < d < 0:  zf += S (-d/W)  hanging-wall tilt up to the hinge
if d <= -W:     zf  = 0         hinge and beyond: no relief
```

Check: at `d = -W` the value is 0; at `d = 0` it is `(U − S)/2`, the middle of
the scarp; a little past the fault it reaches about `U`, and far into the
footwall it decays as `U exp(-d/alpha)`. The full throw `D` is realized across
the smoothed step, between roughly `d = -2w` and `d = +2w`.

- `w` carries the band limit. Setting `w = Δ` is the minimum honest smoothing
  at a given spacing; a fixed `w = 0.5 km` is only valid when `Δ < 1 km`.
- If `w >= W/2`, the basin is below the band: the fault step is as wide as the
  basin and the graben is no longer a shape. Widen `W` to at least `2Δ`, or
  skip the graben and keep only the shoulder. At `Δ = 25 km` this means `W`
  must be at least about 50 km for a graben to survive; individual 20–50 km
  half-grabens are only representable at finer yaee spacing. Widening keeps a
  plausible rift; skipping leaves a shoulder with no rift.
- Rollover (listric hanging wall): replace the linear tilt with
  `S (−d/W)²`, which is flatter near the hinge and steeper near the fault.
- Axial floor: clamp with a smooth minimum at `-F`, or add a flat lake level as
  a separate fill layer. A hard clamp creates a high-frequency crease; use a
  smooth-min of width `w_f` and declare `2 w_f` as a scale.
- Along strike, multiply the relief by an elliptical envelope
  `e(s) = sqrt(1 − ((s − s_i)/(L_i/2))²)` inside segment `i`, 0 outside. The
  envelope is the segmentation scale.

### Parameter ranges to start from

| Parameter | Default | Range | Note |
|-----------|---------|-------|------|
| Throw D | 2 km | 1–6 km | Up to 10 km at Tanganyika [R12] |
| Half-graben width W | 35 km | 20–50 km | Half-grabens 20–50 km wide [R29]; basins ~50 km wide [R13] |
| Segment length L | 100 km | 50–200 km | Basins 60–120 km long [R14]; segments 100–200 km [R30] |
| Overlap / separation | 2 | 1–3 | Starting value; relay geometry [R15] |
| Footwall uplift U | 0.2 D | 0.1–0.3 D | Subsidence ≈ 5 × uplift [R16] |
| Shoulder amplitude | 1.5 km | 1–4 km | Shoulders 1–5 km [R18] |
| Flexural alpha | 80 km | 50–200 km | From Te of tens of km [R18] [R21] |
| Scarp half-width w | 0.5 km | 0.05–2 km | Rounded by diffusion [R22] |
| Block width (domino) | 20 km | 10–30 km | Basins 10–20 km [R25] |
| Block tilt | 15° | 5–30° | Rotates to ~30° lock-up [R17] |
| Rift province width | 60 km | 30–150 km | Wider if shoulders are counted |
| Extension rate | 3 mm/yr | 1–10 mm/yr continental; 10–100 mm/yr Venus | East Africa ~3 mm/yr [R14]; Venus 1–10 cm/yr [R24] |

Define which width is meant: border fault to border fault, basin, or whole
province including shoulders. Published "rift widths" mix all three (30–150 km
for the East African Rift [R11] [R12], 100–300 km for the Rio Grande and East
African rifts in one comparison [R25]).

### Pitfalls

1. **Seams and poles.** Build from unit vectors and 3D noise. Never use
   longitude/latitude grids, which pinch at the poles and wrap at the
   antimeridian. Point-to-polyline distance must be great-circle, not chord
   length, especially near antipodal points.
2. **Event-time versus present-time axes.** A rift trace recorded at the split
   instant is not where the crust is now. Material has moved since; using the
   trace directly places relief on the wrong ground. Warp it to the present
   boundary or use it only as an along-strike prior.
3. **Double counting.** Do not apply a negative `Add` graben and an
   `Attenuate` of the same shape. Pick one, or split the budget explicitly
   (for example attenuation for the trough, additive for the shoulder).
4. **Overshoot.** Stacked rifts, or a graben on top of an existing depression,
   can go below any plausible base. Clamp the net with a smooth floor and cap
   the total negative amplitude at 4–6 km.
5. **Discontinuities at coarse LOD.** A fault step is a jump. Interpolated on a
   25 km mesh it becomes a 25 km ramp, which is acceptable but must not be
   described as an escarpment. The true scarp shape exists only below 1 km
   spacing.
6. **Polarity flips.** If the profile is mirrored at a polarity boundary while
   throw is nonzero, a wall appears. Taper both segments to zero before the
   flip, then grow the opposite polarity.
7. **Relay ramps.** Two overlapping segments that both subtract make a doubly
   deep hole instead of a ramp. Taper their throws so they sum to a constant
   across the overlap.
8. **Shoulder on the wrong side.** A half-graben's shoulder is on the footwall
   side of its border fault. Symmetric shoulders are correct only for a full
   graben or a symmetric dome.
9. **Mask leakage.** A distance field grown from boundary samples must stay on
   its own plate, or the rift spills into the neighbouring plate. Gate on
   crust type: a continental graben does not belong on oceanic crust.
10. **Unavailable data is not zero.** An event frame may be unavailable; an
    unavailable opening motion means "unknown", not "no opening". Do not let it
    select or reject a feature.
11. **Branch junctions and triple points.** Three rift arms meeting add their
    troughs. Taper each arm near the junction, or the centre becomes a pit.
12. **Width ambiguity.** State whether a width includes shoulders. Most
    parameter confusion comes from this.

### Composition

Suggested stack order for one rift:

| Order | Layer | Mode | Why |
|-------|-------|------|-----|
| 1 | `rift_shoulder` | Add (+) | Broad flexural high, on the footwall side |
| 2 | `rift_graben` | Add (−) or Attenuate | Carves the basin; attenuation cuts earlier uplift without knowing its amplitude |
| 3 | `rift_fill` | Add (+) | Sediment or lake surface, flattens the floor |
| 4 | `rift_volcanics` | Add (+) | Axial ridges and cones, optional |
| 5 | `rift_scarp` | Add (±) | Fine escarpment, only at fine LOD |

- `Attenuate` multiplies everything earlier, so place the rift after the
  tectonic layers it should cut but before unrelated detail.
- Give each layer its own mask and its own amplitude. A layer returns a shape;
  the stack entry carries the amplitude.
- Volcanics are a separate optional layer: magma supply is not implied by
  extension [R33].

### Band limiting

Feature scale is the shortest wavelength of each component, not its width.
Reasonable conventions:

| Shape | Shortest wavelength |
|-------|---------------------|
| Gaussian with standard deviation sigma | about 3 sigma |
| Triangular or tent profile of half-width W | about 2 W |
| Smoothed fault step of half-width w | about 4 w |
| Segment envelope of length L | about 2 L |
| Axial cone spacing P | about 2 P |

A query at spacing `Delta` includes only components with wavelength above
`2 Delta`. At the default 25 km spacing: shoulders (alpha 50–200 km) and
segmentation (L 50–200 km) are safe; a 40 km wide graben is marginal; domino
blocks at 25–35 km are marginal; a scarp is absent. The layer must drop its own
fine components before any non-linear step (clamp, max) so that coarse answers
are the truncated sum, not a resampled fine answer.

## What yaee gives us to anchor it

Readiness verdicts for this feature: **7a continental rift: partial cue only**
for a realized YAEE split setting; **7b graben and horst: insufficient**;
**7c rift shoulder: insufficient**.

| Source | Field | What it gives | Safe use | Limit |
|--------|-------|---------------|----------|-------|
| `TEVT` | type-2 rift records | Event time, parent and child stable IDs, one anchor per child, child-boundary polyline components, local normal/tangential speed where the frame is available | Along-strike axis prior; relative opening-rate prior | Event-time geometry at native sample scale; a record may have zero components; not a fault trace |
| `TEVT` | anchors | The actual split-generator seed sample per child | A placement point when no polyline resolves | A seed, not a boundary vertex |
| `DPRX` | rift proxy vertices | `max(0, normal_speed) × (end_time − start_time)` per polyline vertex, km | Relative amplitude between rifts | One-step projection, not accumulated extension |
| `PLIN` | split records | Stable identities and lifecycle | Join events and dedupe | No geometry |
| `PLAT` | final rotations | `v = radius × angular_speed × (axis × position)` | Present-day divergent-boundary detection together with `plate` | Endpoint motion only |
| `ATTR plate` | final labels | Approximate present plate interfaces | Present axis recipe (spatial addendum) | Sample-indexed; needs `SMPL` |
| `ATTR crust_type` | continental/oceanic | Gates the graben to continental crust | Mask factor | Coarse class |
| `META/config` | `rifting_rate_per_my` | Event-frequency prior | Global density of rifts | Does not locate any rift |
| `META/config` | `plate_warp_amplitude_km`, `plate_warp_feature_size_km` | Fracture irregularity at split time | Along-axis noise wavelength prior | Not rift width or throw |

Missing for credible geometry: fault traces, dips, polarity, segmentation,
linkage, displacement, lithospheric thinning, subsidence, shoulder uplift,
thermal state, magma supply, and whether the rift reached oceanization. A
`TEVT` trace does not establish a fault, graben, horst, shoulder, or geological
rift.

Two axis recipes:

- **Event axis.** Collect `TEVT` type-2 components; each is an ordered
  polyline of child boundary vertices at split time. If a record has none, use
  its child anchors (2–4 points) as a short axis. Merge records within
  `merge_km` (for example 100 km) and `merge_my` (for example 5 My). Weight
  each by its `DPRX` opening proxy where available, else equally.
- **Present axis.** Take neighbouring samples with different `plate` labels,
  evaluate both plates' endpoint velocities from `PLAT`, and keep the pair when
  `dot(v_other − v_own, outward) > 0` and both sides are continental. This
  finds present divergent continental boundaries. It is the same test the
  external generators use [R7] [R8], applied to yaee's final state.

Prefer the present axis for placing present relief, and the event axis for
along-strike extent and relative amplitude. Do not add both at full amplitude
along the same boundary: dedupe by distance, or use the event axis only to fill
gaps where the present axis has no continental divergence.

## Recommended approach for feature-engine

Build the feature as a small family of layers sharing one axis set, not as a
single Gaussian trough.

1. **Axis and segment record (pack time).** Build the axes as above, resample
   each polyline at 10–20 km, and split into segments of 50–150 km. Assign
   alternating polarity. Store per segment: endpoints as unit vectors, maximum
   throw `D`, basin width `W`, shoulder amplitude `U_s`, flexural parameter
   `alpha`, and an amplitude weight from the opening proxy.
2. **Throw envelope.** `T(s) = D × e(s)` with `e` elliptical inside the
   segment. Across a relay, set complementary envelopes
   `e_A = 1 − t`, `e_B = t` so `T_A + T_B ≈ D`.
3. **Cross-profile.** Evaluate the half-graben formula above with
   `d' = sigma × d`, `sigma = ±1` the segment polarity. Sum all segments whose
   cap contains the query. A full graben is two segments with opposite
   polarity; a horst is the footwall between them; a domino train is a row of
   same-polarity segments.
4. **Noise.** Modulate the relief by `1 + r × noise(p, feature_size)` with `r`
   0.2–0.4 and `feature_size` 100–500 km. Keep the noise octaves banded
   separately. Do not let noise move the fault trace; warp the cross-distance
   `d` instead, by a few km, so the trace stays continuous.
5. **Band limit.** Components and their scales: shoulder `~3 alpha`
   (150–600 km), segment envelope `~2 L` (100–400 km), basin tilt `~2 W`
   (40–100 km), scarp `~4 w` (under 8 km). Evaluate `w = max(w0, Delta)` for the
   fault step so coarse queries see a ramp of the query's own width. Skip the
   scarp, axial cones, and any noise octave below the band.
6. **Bounds.** One cap per segment containing its basin and shoulder, with a
   margin of two sample spacings. The composer then culls segments far from
   the query.
7. **Output.** `Modifier{DZ: z, Influence: m}` with `m` the normalized profile
   envelope, 1 at the graben floor or shoulder crest and 0 at the bounding cap,
   so attenuation and facts extraction work.

Tests:

- The mask selects samples on divergent continental boundaries and rejects
  convergent ones and oceanic ones.
- A query far from every segment returns a zero modifier.
- Same seed and parameters give the same answer.
- Polarity flip: the field is continuous across the flip (no wall).
- Relay: the sum of throws across the overlap stays within 5% of `D`.
- Band nesting: the 25 km answer equals the 100 km answer plus the residual
  bands, for additive layers.
- Shoulder sign: the footwall side is high, the hanging-wall side is low.

## References

Every link below was found while preparing this note. Some sources were read
through search-result text rather than a direct fetch; the link is still the
source named.

- [R1] Y. Cortial, A. Peytavie, E. Galin, E. Guérin. "Procedural Tectonic Planets." *Computer Graphics Forum* 38(2), 2019. §4.4 plate rifting. [doi:10.1111/cgf.13614](https://doi.org/10.1111/cgf.13614) · [HAL PDF](https://hal.science/hal-02136820)
- [R2] E. Galin et al. "A Review of Digital Terrain Modeling." *Computer Graphics Forum* 2019. [PDF](https://www.cs.purdue.edu/cgvlab/www/resources/papers/Galin-Computer_Graphics_Forum-2019-A_Review_of_Digital_Terrain_Modeling.pdf)
- [R3] CS 418, University of Illinois. "Terrain via the faulting method." [Page](https://cs418.cs.illinois.edu/website/text/faulting.html)
- [R4] K. Warszawski, S. Nikiel, M. Mrugalski. "Procedural Method for Fast Table Mountains Modelling in Virtual Environments." *Applied Sciences* 9(11):2352, 2019. Modified Poisson faulting. [doi:10.3390/app9112352](https://doi.org/10.3390/app9112352)
- [R5] Hesiod Engine documentation, "Rift" node. [Page](https://hesiodengine.com/docs/node_reference/nodes/Rift/)
- [R6] QuadSpinner Gaea documentation, "Fault" primitive (superseded by Canyon). [Page](https://docs.quadspinner.com/Reference/GeoPrimitives/Fault.html)
- [R7] Alien-Worlds-Generator (World Orogen), `js/elevation.js`, rift BFS and graben profile. GPL-3.0. [Repository](https://github.com/bartsr94/Alien-Worlds-Generator) · [elevation.js](https://github.com/bartsr94/Alien-Worlds-Generator/blob/main/js/elevation.js)
- [R8] Azgaar Fantasy Map Generator, PR #1362, tectonic plate simulation. [Pull request](https://github.com/Azgaar/Fantasy-Map-Generator/pull/1362)
- [R9] WorldEngine, plate simulation on top of PlaTec. [Repository](https://github.com/Mindwerks/worldengine) · [plates.py](https://github.com/Mindwerks/worldengine/blob/master/worldengine/plates.py)
- [R10] FioDev, Procedural-Tectonics (Unity). Extension makes magma chambers at divergent boundaries. [Repository](https://github.com/FioDev/Procedural-Tectonics)
- [R11] C. J. Ebinger. "Tectonic development of the western branch of the East African rift system." *GSA Bulletin* 101, 1989. Border-fault segments ~100 km, throws 1–6 km, extension 2–10 km, flank uplift 1–4 km. [PDF](https://seagrant.whoi.edu/wp-content/uploads/2015/01/WHOI-R-89-009-Ebinger-C..J.-Tectonic-Dev.pdf)
- [R12] J. Chorowicz. "The East African rift system." *Journal of African Earth Sciences* 43, 2005. Across-rift uplift ~300 km wide, shoulders ~1300 m above the floor, maximum throw ~10 km. [PDF](https://epsc.wustl.edu/~ggeuler/reading/07-fall/africa/week01/chorowicz_2005-jaes-the_east_african_rift_system.pdf)
- [R13] U. Ring. "Extreme uplift of the Rwenzori Mountains in the East African Rift, Uganda." *Tectonics*, 2008. Half-grabens 60–90 km long, ~50 km wide; faults with >6 km displacement. [Article](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1029/2007TC002176)
- [R14] U. Ring. "The East African Rift System." *Austrian Journal of Earth Sciences* 107(1). Flank uplifts up to 3 km, >4 km at Rwenzori; early grabens 40–50 km wide, 60–120 km long, opening ~3 mm/yr. [PDF](https://www.ajes.at/images/AJES/archive/Band%20107_1/ring_ajes_107_1.pdf)
- [R15] M. S. Peacock, D. J. Sanderson. "Geometry and development of relay ramps in normal fault systems." *AAPG Bulletin* 78(2), 1994. [Article](https://pubs.geoscienceworld.org/aapg/aapgbull/article/78/2/147/39004/Geometry-and-Development-of-Relay-Ramps-in-Normal)
- [R16] M. R. Leeder, R. L. Gawthorpe. "Sedimentary models for extensional tilt-block/half-graben basins." *Geological Society Special Publication* 28, 1987. [PDF](https://pages.uoregon.edu/rdorsey/BasinAnalysis/BasinPapers/Leeder_&_Gawthorpe_1987.pdf)
- [R17] H. Fossen. *Structural Geology*, Chapter 17 "Extensional regimes", Cambridge University Press, 2010. Domino model, 60° initial dip, 30° lock-up. [PDF](https://www.cambridge.org/us/files/6413/6697/4329/9366_Structural_Geology_chapter_17.pdf)
- [R18] S. Mueller et al. "Quaternary rift flank uplift of the Peninsular Ranges..." *Tectonics*, 2009. Shoulders 1000–5000 m; flexural parameter alpha. [Article](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1029/2007TC002227)
- [R19] P. Fernández-Blanco et al. "Geometry of flexural uplift by continental rifting in Corinth, Greece." *Tectonics*, 2020. Exponential flexure over >50 km; along-strike parabola >60 km. [doi:10.1029/2019TC005685](https://doi.org/10.1029/2019TC005685)
- [R20] J. K. Weissel, G. D. Karner. "Flexural uplift of rift flanks due to mechanical unloading of the lithosphere during extension." *JGR* 94(B10), 1989. [doi:10.1029/JB094iB10p13919](https://doi.org/10.1029/JB094iB10p13919)
- [R21] Angevine, Heller, Paola. *Basin Analysis*, Chapter 5 "Flexure", 1990. Elastic plate equation and flexural parameter. [PDF](https://pages.uoregon.edu/rdorsey/BasinAnalysis/AngevineEtAl1990/Chapt%205%20Flexure.pdf)
- [R22] MIT OCW 12.163. "Hillslope evolution: fault-scarp dating and diffusion." [PDF](https://ocw.mit.edu/courses/12-163-surface-processes-and-landscape-evolution-fall-2004/02cdc0e225e5d9015ff07c2bf4a2cc65_8_hillslope_evolution.pdf)
- [R23] M. Baum, `fault-scarp`, MATLAB code for the diffusion profile. [Repository](https://github.com/markmbaum/fault-scarp)
- [R24] "Recent active rifting on Venus revealed by wide rift flank uplifts." *Nature Geoscience*, 2026. Valleys >120 km wide, 2–8 km elevation offsets, flank uplifts >60–180 km, extension 1–10 cm/yr. [Article](https://www.nature.com/articles/s41561-026-02044-8)
- [R25] "Basin and Range Province." Ranges 25–35 km apart, basins 10–20 km wide, blocks ~30 km across, relief 1–3 km, extension 50–100%. [GRC PDF](https://publications.mygeoenergynow.org/grc/1005445.pdf) · [ResearchGate](https://www.researchgate.net/publication/247789950_The_Basin_and_Range_Province)
- [R26] EBSCO Research Starters. "Basin and Range Province." Ranges 50–200 km long, 20–30 km wide; relief 1–3 km; fault dips 30–70°. [Page](https://www.ebsco.com/research-starters/geology/basin-and-range-province)
- [R27] Worldbuilding Pasta. "An Apple Pie from Scratch, Part VIIa: Geology and Landforms: Tectonics and Volcanism." Fault-block terrain. [Blog post](https://worldbuildingpasta.blogspot.com/2021/07/an-apple-pie-from-scratch-part-viia.html)
- [R28] Red Blob Games. "Procedural map generation on a sphere." Elevation by distance fields on a Fibonacci sphere. [Page](https://www.redblobgames.com/x/1843-planet-generation)
- [R29] F. Kolawole et al. "The Malawi Rift North Basin hinge zone." *Tectonics*, 2018. Half-grabens typically 20–50 km wide. [PDF](http://earthjay.com/earthquakes/20180308_malawi/Kolawole_etal_2018_Malawi_Rift_North_Basin_Hinge_Zone_Deformation_accepted.pdf)
- [R30] "Intrarift fault fabric, segmentation, and basin evolution of the Lake Malawi Rift." *Geosphere* 16(5), 2020. Segments 100–200 km; border-fault segments 45–230 km. [Article](https://pubs.geoscienceworld.org/gsa/geosphere/article/16/5/1293/588041/Intrarift-fault-fabric-segmentation-and-basin)
- [R31] Wikipedia, "Half-graben." Alternating polarity; relay ramps between border faults. [Page](https://en.wikipedia.org/wiki/Half-graben)
- [R32] Wikipedia, "Graben." [Page](https://en.wikipedia.org/wiki/Graben)
- [R33] Wikipedia, "Rift valley." [Page](https://en.wikipedia.org/wiki/Rift_valley)
- [R34] Wikipedia, "Geological shoulder." Rift shoulder formation and isostatic models. [Page](https://en.wikipedia.org/wiki/Geological_shoulder)
- [R35] G. Yielding. "Footwall uplift associated with Late Jurassic normal faulting in the Northern North Sea." Domino-model predictions: footwall uplift 0.1–1.1 km, hanging-wall subsidence 0.8–2.7 km. [ResearchGate](https://www.researchgate.net/publication/242216849_Footwall_uplift_associated_with_Late_Jurassic_normal_faulting_in_the_Northern_North_Sea)
