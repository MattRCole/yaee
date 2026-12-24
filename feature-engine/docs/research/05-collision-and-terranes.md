# 05. Collision, suture, and accreted terrane

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

How procedural and numerical systems build continent-continent collision belts, sutures, and accreted terranes, and which parts of those methods are usable as band-limited height-field layers over a sphere.

Scope: generation methods only. Reconstruction, terrane provenance, and paleogeography are out of scope except where a parameter choice needs them.

## What it is and its components

| Term | Meaning here |
|------|--------------|
| Continent-continent collision | Convergence of two buoyant continental blocks. Oceanic lithosphere between them has closed or is closing; convergence is taken up by shortening, underthrusting, thickening, thrust stacking, and lateral escape rather than by a clean slab. |
| Suture | The zone recording the closed intervening ocean and the joined blocks. It is a belt, not a line: faults, ophiolite slivers, mélange, and imbricated margin rocks. Suture zones mark boundaries between terranes ([NPS](https://www.nps.gov/subjects/geology/plate-tectonics-accreted-terranes.htm)). |
| Accreted terrane | A fault-bounded crustal block with a history distinct from its neighbour, transported and attached to a larger plate. It may be an island arc, oceanic plateau, continental fragment, or a composite of these. Sizes range from small slivers to blocks thousands of kilometres across. |
| Indenter | A relatively rigid block driven into a weaker host. Deformation concentrates at the indenter face and especially its corners, and material escapes laterally ([Wikipedia](https://en.wikipedia.org/wiki/Indenter_tectonics)). |
| Orogenic plateau | A broad, low-relief high interior behind a collision belt. Tibet is about 4.5-5 km high, bounded by steep margins (50-200 km from 4.5-5 km to <1 km) and gentle margins (about 2500 km from 5.2 km to sea level) ([Clark & Royden 2000](https://basin.earth.ncu.edu.tw/Course/SeminarII/abstract2014_1/2014.10.02_Sun,%20Yuan-Cheng/Topographic%20ooze%20building%20the%20eastern%20margin%20fo%20Tibet%20by%20low%20crustal%20flow.pdf)). |

What a generator must decide, per collision event:

1. Where the event is (centroid, footprint, or contact point set).
2. Which side rises (one-sided or symmetric) and how wide the belt and plateau are.
3. How the rise is shaped: a smooth dome, a flat-top plateau, a wedge ramp, or a ridge-lined belt.
4. Where the suture runs and how wide it is.
5. How many terrane blocks sit in the collage and how they are separated.
6. How all of it fades with event age and is cut by later events.

Physical anchors for parameter choice:

| Anchor | Value | Source |
|--------|-------|--------|
| Isostatic rise of 70 km crust over a 35 km reference | `(70-35) × (1 - 2800/3300) ≈ 5.3 km` | Airy isostasy, engineering calculation |
| Critical taper surface slope `α` | 1-8°; Taiwan 3° | [Dahlen 1990](https://geosci.uchicago.edu/~kite/doc/Dahlen_Annual_Reviews.pdf) |
| Basal dip `β` | 2-10°; Taiwan 6° | Dahlen 1990 |
| Taiwan wedge width | 90 km at steady state | Dahlen 1990 |
| Steady-state wedge width | `e W = h V` (erosion rate × width = thickness × convergence rate) | Dahlen 1990 |
| Brittle-plastic transition, limiting wide-wedge height | 10-15 km depth | Dahlen 1990 |
| Plateau margin viscosity | `10^18 Pa·s` weak, `10^21 Pa·s` strong; `≤10^16` under the flat interior | Clark & Royden 2000 |
| Lower-crustal channel thickness | 15 km used; literature 5-25 km | Clark & Royden 2000 |
| Plateau build time | about 20 My (10-30 My tested) | Clark & Royden 2000 |
| Suture internal character | tectonic mélange, block-in-matrix, ophiolitic fragments, lower-greenschist metamorphism; blocks to >100 m | [Zhang & Zeng 2018](https://www.mdpi.com/2220-9964/7/1/34) |
| Terrane accretion tempo | Alaska assembled over ~200 My; individual terranes docked at 225-180, 110-85, 67, 50, and 25 Ma | [NPS](https://www.nps.gov/subjects/geology/plate-tectonics-accreted-terranes.htm) |

## Generation methods

### M1 Terrane-stamp collision kernel

- **Produces:** a smooth, compactly supported uplift dome over a terrane footprint, strongest at the terrane and fading to zero at a radius. No internal ridge detail; event scale only.
- **Inputs:** a terrane region `R` on the sphere (connected continental patch), its area `A`, centroid `q`, relative plate speed `v` at `q`, maximum plate speed `v0`, average plate area `A0`, maximum collision distance `rc`, collision coefficient `Δc`.
- **Method:** from [Cortial et al. 2019](https://perso.liris.cnrs.fr/eric.galin/Articles/2019-planets.pdf), §4.2. Influence region `R ⊕ B(r)` with
  `r = rc · sqrt((v(q)/v0) · (A/A0))`, at most `rc`.
  Elevation surge `Δz(p) = Δc · A · f(d(p,R))`, `f(x) = (1 - (x/r)²)²`.
  Fold direction at `p`: `f = (n × (p-q)/‖p-q‖) × n`, with `n` the sphere normal.
- **Parameters:** paper Table 3 gives `rc = 4200 km`, `Δc = 1.3e-5 km⁻¹`, `v0 = 100 mm/y = 100 km/My`, `δt = 2 My`, planet radius 6370 km. `A0 = 4πR² / plates`; with 12 plates `A0 ≈ 4.25e7 km²`. Example: `A = A0/4`, `v = v0` gives `r = 2100 km`.
- **Amplitude:** `Δc · A` is in km. At the paper's `Δc`, a million-km² terrane rises 13 km before the elevation cap, and an India-sized one 57 km. yaee lowers `Δc` to `5e-7 km⁻¹` by default: India-sized (4.4e6 km²) rises 2 km. Treat the paper's value as an upper bound, not a default.
- **Cost / LOD:** `O(1)` per event per query once `d(p,R)` is available. The kernel is `C¹` at its support edge. Its shortest wavelength is set by `r`: when `r < 2Δ` the event has no resolvable shape at that spacing and can be dropped or widened.
- **Pitfalls:** `r` can reach thousands of km and cover most of a hemisphere; overlapping events must be capped, not blindly summed. `A` is the terrane area at collision, not the surviving footprint. The centroid is undefined (zero) for a terrane that circles the sphere; skip such events or use the footprint instead. The kernel is radially symmetric; it does not know which plate is overriding, so it raises both sides unless masked.

### M2 Boundary-distance belt plus one-sided plateau

- **Produces:** a continuous collision belt centred on a plate boundary, plus a flat plateau on one side. Handles every collision along a boundary at once; no event list needed.
- **Inputs:** geodesic distance `d` to the nearest plate boundary, convergence `c` (from relative plate angular velocities projected on the boundary tangent), and continental/oceanic masks on both sides.
- **Method:** from the open-source [`demiurge`](https://github.com/owenyuwono/demiurge) `src/planet/tectonics.ts` (`boundaryRelief`, MIT). For continent-continent (`wCC = wMine · wOther`):
  - belt: `0.52 · cp2 · exp(-(d/0.075)²) · (0.58 + 0.40 · ridged(dir, 6, 5))`
  - plateau: `0.24 · cp2 · plateauMask · side`, with `plateauMask = (1 - smoothstep(0.05, 0.13, d)) · smoothstep(0.015, 0.05, d)`, and `side` ramping from 0.5 at the boundary to 1 or 0 beyond 0.015 rad by plate id.
  - `cp2 = max(0,c) · smoothstep(0.04, 0.15, max(0,c))`.
- **Parameters:** angular values are radius-independent. At 6370 km: belt e-folding width `0.075 rad = 478 km`; plateau ramps from `0.015 rad = 96 km` to `0.05 rad = 318 km`, then fades to `0.13 rad = 828 km`. Amplitudes are in the generator's normalized relief units, not km; rescale to 2-5 km.
- **Cost / LOD:** `O(1)` per query after baking `d`, convergence, and crust-distance fields. Baking is `O(n log n)` (multi-source Dijkstra on the sample graph) plus box blurs. Belt and plateau are smooth; the ridged texture is the only fine band.
- **Pitfalls:** the plateau is zero exactly at the boundary and peaks 318 km away, which reads as a shoulder, not a suture high. The side selector flips at the boundary; ramp it or the plateau edge becomes a cliff. The `0.075 rad` belt is much wider than a critical-taper frontal wedge (tens of km), so do not also add a wedge ramp at full amplitude in the same band. Blurring the convergence field is required to remove sign flips at saddle points. Gate convergence smoothly: with a hard "any closing motion" rule every boundary becomes a mountain, which is why [Red Blob Games](https://www.redblobgames.com/x/1843-planet-generation/) used a threshold (`Δdistance < -0.75`) before triggering mountain growth.
- **Alternative public code:** [`SimpleTectonics`](https://github.com/weigert/SimpleTectonics) handles convergence by subducting the denser segment, transferring its mass and height to the less dense one, then cascading height to neighbours ([write-up](https://nickmcd.me/2020/12/03/clustered-convection-for-simulating-plate-tectonics/)). It yields a smoothed height field from piled mass rather than an analytic belt; useful for a simulation-driven variant, not for on-demand LOD queries.

### M3 Critical-taper wedge ramp

- **Produces:** the asymmetric frontal slope of a fold-thrust belt or accretionary wedge: a wedge rising from the deformation front at a nearly constant taper, then flattening into the plateau.
- **Inputs:** distance `x` from the deformation front along the convergence direction, surface slope `α`, basal dip `β`, plateau height `H`, erosion rate `e`, convergence speed `V`.
- **Method:** from [Dahlen 1990](https://geosci.uchicago.edu/~kite/doc/Dahlen_Annual_Reviews.pdf). For a narrow taper,
  `z(x) ≈ min(H, x · tan(α + β))`,
  with a rounded toe over the first few km. At steady state the wedge width satisfies `e W = h V`. Observed `α + β` is roughly 4-10°.
- **Parameters:** `α = 1-8°` (Taiwan 3°), `β = 2-10°` (Taiwan 6°), `H` = 30-70 km crustal thickness equivalent (but cap the surface rise at 3-5 km), `V = 20-100 km/My`, `e = 0.01-1 km/My`. Taiwan: `W = 90 km`, `α = 3°`, `β = 6°`.
- **Cost / LOD:** `O(1)` analytic. The ramp is smooth except at the toe and the plateau break; both can be rounded with a smoothstep. Shortest wavelength is the toe rounding, typically 10-50 km.
- **Pitfalls:** the taper is a cross-section shape, not a map pattern; it must be bent along the boundary. A full 9° taper builds 5 km in about 32 km horizontally, so it is a narrow frontal feature, not a 500 km mountain belt. The model assumes a critical, non-eroding or uniformly eroding wedge; erosion narrows the wedge, it does not widen it. Use it to shape the belt front and let a plateau method supply the interior.

### M4 Indenter lobe with lower-crustal-flow margin

- **Produces:** a broad flat-top plateau ahead of a collision, with a steep or gentle margin chosen by a viscosity parameter, and optional corner lobes.
- **Inputs:** collision centroid `q`, convergence tangent `t`, an indenter radius `Ri`, plateau height `Hp`, margin viscosity `µ`, channel thickness `h`.
- **Method:**
  1. Define a lobe cap: `d = geodesic distance to the segment q - a·t ... q + a·t`, elongated across strike by factor `k` (or use an ellipse in the tangent plane). `a ≈ 0.5-1.5 Ri`.
  2. Flat top: `z = Hp · smoothstep(1, 1 - m/Rout, d/Rout)`; the top is flat for `d < Rout - m`.
  3. Margin width `m` from the channel-flow solution of [Clark & Royden 2000](https://basin.earth.ncu.edu.tw/Course/SeminarII/abstract2014_1/2014.10.02_Sun,%20Yuan-Cheng/Topographic%20ooze%20building%20the%20eastern%20margin%20fo%20Tibet%20by%20low%20crustal%20flow.pdf):
     `dT/dt = ((ρm-ρc)/ρm) · d/dx [ (h³ ρc g / 12µ) · dT/dx ]`.
     Bake by relaxing the uplift field for N iterations with `µ` varying spatially (weak interior, strong foreland), or use `m` directly from the observed end-members: 50-200 km for `µ = 10^21 Pa·s`, 1000-2500 km for `µ = 10^18 Pa·s`.
  4. Corner amplification: multiply by `1 + (k_c-1) · exp(-(d_corner/w_c)²)` at the two ends of the lobe, `k_c = 1.2-2.0`, `w_c = 0.3-0.8 Ri`, following the indenter-escape geometry ([Wikipedia](https://en.wikipedia.org/wiki/Indenter_tectonics)).
- **Parameters:** `Ri = 200-800 km`; lobe length 1-3 `Ri`; `Hp = 2-5 km`; `m = 100-1500 km`; plate convergence 20-80 km/My; bake iterations 50-500.
- **Cost / LOD:** analytic version `O(1)`; diffusion bake `O(n · iterations)` at pack time, then `O(1)` lookup. Shortest wavelength is `2m` (or the smoothing length); since `m ≥ 100 km`, the margin is resolvable at 25 km spacing and is never dropped there.
- **Pitfalls:** a rigid indenter produces a sharp, vertical-sided plateau; always smooth the edge. Diffusion shrinks the plateau and lowers its peak unless the uplift source is held fixed. The plateau must be masked to continental crust or it floods the ocean. Asymmetry must come from a stated side rule, not from the sign of a noise field.

### M5 Suture trace and mélange band

- **Produces:** a narrow, winding linear anomaly: a central depression or fractured low, flanked by positive shoulders, with blocky mélange texture inside. It is the surface expression of the terrane boundary.
- **Inputs:** an unordered set of contact points (from the event's collision front), a fold direction or convergence direction, and optional plate labels on either side.
- **Method:**
  1. Deduplicate points. Cluster by connected components in a k-nearest-neighbour graph, so repeated sets from several terranes in one plate-pair event are merged.
  2. Order each component: project to the tangent plane at the centroid, build an MST, take the longest path, or fit a principal curve; resample by arc length.
  3. Smooth on the sphere: Catmull-Rom through the ordered points, then normalize to the sphere. Reject a component that spans more than a hemisphere or closes on itself without support.
  4. Signed cross-track distance `d_s` to the polyline (minimum over segments, great-circle cross-track formula).
  5. Band profile: `z = -d0 · exp(-(d_s/w)²) + s0 · exp(-((|d_s|-1.5w)/(0.5w))²)`.
  6. Mélange texture inside `|d_s| < w`: Voronoi blocks 1-10 km plus ridged noise 5-20 km, scaled by `exp(-(d_s/w)²)`.
- **Parameters:** half-width `w = 5-30 km` (default 20, or 30 when the query spacing is 25 km), central depth `d0 = 0.3-1.5 km`, shoulder `s0 = 0.2-0.8 km`, polyline smoothing 50-300 km, block size 1-10 km, block offset ±0.2-0.5 km.
- **Cost / LOD:** `O(k)` per query for `k` polyline vertices, with a bounding cap; typically `k = 10-200`. Bake a spherical distance field at pack time for `O(1)`. Shortest wavelength is `2w`; below that, skip the suture or widen it. The mélange texture's shortest wavelength is the block size.
- **Pitfalls:** the point set is unordered, may repeat for multiple terranes, may have several components, and may sit on oceanic crust; none of that implies a continuous suture. Do not connect points across the sphere through the antipode. Do not use latitude/longitude distances near poles; work in 3D. A suture drawn at the event centroid instead of between the two plates is misplaced. Keep the band narrower than the belt, or it disappears inside the plateau.
- **Analogous public code:** `demiurge` generates a separate "paleo-orogen" crack network by random-walk tracing and then a multi-source distance field, which is structurally the same two-stage pattern (trace, then distance field); its traces are not tied to collision events.

### M6 Terrane collage

- **Produces:** a patchwork of fault-bounded blocks around a collision, each with its own base offset and texture, separated by narrow boundary bands. This is the map-scale look of an accreted-terrane province.
- **Inputs:** event cap (centroid, influence radius, area), continental mask, number of blocks `N`, size distribution.
- **Method:**
  1. Place `N` seeds in the cap with Poisson-disc separation `0.2-0.5 R_cap`; weight by area fraction.
  2. Build a spherical Voronoi diagram (nearest seed by dot product, or 3D half-space clipping).
  3. Warp the cell boundaries by domain-warping the query direction with 3D noise, amplitude `0.2-0.5` of the cell radius.
  4. Assign each cell a base offset from a bounded power law, `±(0.3-2 km) · (medianArea / area)^0.3`, and an independent noise seed.
  5. Boundary band: `d1 - d2 < w` (difference of nearest and second-nearest seed distances), width `w = 10-30 km`, rendered as a suture-like depression or a resistant ridge.
- **Parameters:** `N = 2-12`; cell radius 100-800 km; boundary width 10-30 km; warp 100-300 km; offset ±0.3-2 km.
- **Cost / LOD:** `O(N)` per query with a cap; `N` stays small, so it is cheap. Shortest wavelength is the boundary width.
- **Pitfalls:** Voronoi cells are convex before warping and can look artificial; warp enough to hide straight edges. Cells must be clipped to continental crust. Adjacent events can overlap; blend by max or by event weight, not by adding every cell. The collage is a map pattern, not a terrane outline; do not claim the cells are real terranes.

### M7 Ridged multifractal belt texture

- **Produces:** sharp-crested, heterogeneous ridges on top of a smooth belt or plateau, the detail that makes a collision look like a mountain range rather than a dome.
- **Inputs:** belt mask, fold direction, anisotropic noise coordinates.
- **Method:** from [Musgrave, *Procedural Fractal Terrains*](https://blenderartists.org/uploads/short-url/z1tZXakC8HSoHjytpwiCvqKejSU.pdf):
  `signal = offset - |noise|; signal *= signal; result = signal;`
  for each octave: `weight = clamp(signal · gain, 0, 1); signal = (offset - |noise|)²; result += signal · weight · frequency^(-H)`.
- **Parameters:** `H = 1.0`, `lacunarity = 2.0`, `offset = 1.0`, `gain = 2.0`, 4-6 octaves. Anisotropy: stretch coordinates along strike by 3-6× relative to across strike, so across-strike wavelengths are 20-80 km and along-strike 200-500 km. Normalize by the sum of spectral weights; the raw sum is not in [0,1].
- **Cost / LOD:** `O(octaves)` per query, each octave independently band-filtered. This is the only method here with genuine fine detail, so it is the one that needs the LOD band.
- **Pitfalls:** ridged noise is one-sided and has a nonzero mean; subtract the mean or multiply by a belt mask that reaches zero. It can overshoot a plateau edge; clamp against the plateau height. The first octave dominates; dropping it leaves only roughness. Rotating the anisotropy frame across a curved belt twists the ridges; use the per-sample fold direction, not one global direction.

## Practical notes

### Parameter ranges

These are engineering defaults chosen from the sources above; "basis" says why.

| Parameter | Range | Default | Basis |
|-----------|-------|---------|-------|
| Collision influence cap | 1000-3000 km | min(COLL radius, 1500) | Cortial `rc` max 4200; yaee default 1000 |
| Belt half-width | 150-600 km | 350 | Demiurge 478 km e-folding; critical taper front narrower |
| Plateau radius | 500-1500 km | 900 | Tibet ~1000 km; demiurge plateau to 828 km |
| Plateau rise | 2-5 km | 3.5 | Isostasy 5.3 km; yaee max 10 km |
| Belt peak rise | 1-3 km | 2.0 | Stacked on plateau |
| Plateau margin width | 100-1500 km | 250 | Clark & Royden end-members |
| Suture half-width | 5-30 km | 20 (30 at 25 km spacing) | Mélange belts; LOD |
| Suture central depth | 0.3-1.5 km | 0.8 | Engineering |
| Suture shoulder | 0.2-0.8 km | 0.4 | Engineering |
| Terrane offset | ±0.3-2 km | ±0.7 | Engineering |
| Terrane block count | 2-12 | `clamp(area/(700 km)², 2, 8)` | Collage |
| Ridge wavelength, across strike | 20-80 km | 40 | Musgrave octaves |
| Ridge wavelength, along strike | 200-500 km | 300 | Anisotropy 5-8× |
| Noise octaves | 4-6 | 5 | Musgrave |
| Age fade | 100-300 My | 150 | yaee `rock_orogeny_max_age_my` default |

### Pitfalls

- **Seams.** Compact-support kernels are `C¹` only if evaluated exactly at the edge; interpolation of a per-sample mask across a support boundary is not. Either bake the mask on samples with a smooth margin or evaluate the kernel analytically.
- **Poles.** Never use latitude/longitude or `atan2` for distances, ordering, or anisotropy. Work with unit vectors, great-circle cross-track distances, and tangent frames projected onto the sphere.
- **Aliasing.** The LOD rule is shortest wavelength `> 2Δ`. A 20 km suture at 25 km sample spacing violates it; either widen it, skip it, or accept that it appears as a random line of raised samples. Ridged octaves must be filtered individually, not the sum.
- **Over/undershoot.** Multiple collision events can stack 5-10 km. Use `max` for masks, cap the total rise at `max_continental_elevation_km`, and clamp ridged texture to `[0, beltAmplitude]`.
- **Mask interpolation.** A collision footprint follows surviving material and can be diffuse, empty, or replaced by later subduction. A zero mask must give exactly zero modifier; a footprint with `S = 0` must give nothing.
- **One-sidedness.** A plateau on both sides of a suture is a dome, not a collision. Pick the overriding side from plate labels or convergence direction and ramp the weight to avoid a cliff at the boundary.
- **Suture versus belt.** The suture is a narrow notch or resistant line inside a broad high. If the suture depression is deeper than the belt rise, it inverts the mountain into a valley.
- **Terrane stamp.** The kernel is symmetric and ignores crust type; mask it to continental samples or it raises ocean floor.

### Composition order

A stack that reads as one collision, in order:

1. **Plateau** (`Add`): mask = max `COLL` influence × continental; flat-top lobe, 3.5 km.
2. **Belt** (`Add`): mask = max `COLL` influence; Gaussian belt plus ridged multifractal, 2.0 km.
3. **Terrane collage** (`Add`): small ± offsets inside the cap, 0.3-0.7 km.
4. **Suture** (`Attenuate` first, then `Add`): attenuate the running height by up to 30% inside the suture band, then add the mélange/shoulder profile. This cuts the belt without needing to know its amplitude.
5. **Foreland flexure** (separate feature): `Attenuate` or negative `Add` outside the belt on the foreland side.

Rules:

- Attenuation is order-dependent; the suture attenuation must come after everything it cuts and before local suture roughness.
- Do not add a plateau and a belt with independent full amplitudes; the belt is a texture on the plateau, not a second plateau.
- If two events overlap, blend their masks with `max` and their heights with a capped sum or `max`; never let the sum exceed the elevation cap.

### Facts

Extract at pack time, one record per region:

| Fact | Kind | Fields |
|------|------|--------|
| Collision event | `collision` | stable ID from event time and quantized centroid, centroid, cap, area, min/max height, adjacent suture IDs |
| Suture | `suture` | polyline or centroid + length + width, linked collision ID |
| Terrane block | `terrane` | cell seed, centroid, area, base offset, linked collision and suture IDs |

Stable IDs must not depend on layer order or enumeration. A collision whose footprint is empty still keeps its event fact, with zero area.

## What yaee gives us to anchor it

Only documented fields are listed. Per-sample fields are cues under the readiness addendum's spatial registration, not truth.

| Cue | Where | Use | Limit |
|-----|-------|-----|-------|
| `COLL.centroid` | datafile `COLL` | Event centre, cap centre, lobe axis | Zero when the terrane circles the sphere; skip or use footprint |
| `COLL.influence radius` | `COLL` | Outer cap, plateau outer radius | 0 to `collision_distance_km`; clamp for feature scale |
| `COLL.area` | `COLL` | Terrane block count, amplitude prior | Area at collision, not surviving footprint |
| `COLL.peak surge` | `COLL` | Amplitude prior (`collision_coefficient_per_km × area`) | Unbounded before the elevation limit |
| `COLL.convergence direction` | `COLL` | Belt axis, indenter direction, one-sided plateau side | Zero if speed is zero or centroid undefined |
| `COLL.convergence speed` | `COLL` | Belt width and amplitude multiplier | 0 to `2 × max_plate_speed_km_per_my` |
| `COLL.time` | `COLL` | Age fade | One time per terrane transfer |
| `COLL.samples[].influence` | `COLL` | Plateau/belt mask directly | `(1-(d/r)²)²`, already the M1 kernel; follows surviving material |
| `COLL.samples[].fold direction` | `COLL` | Ridge anisotropy, fold vergence | Length at most 1; per-sample |
| `TEVT` type-1 vertices | `TEVT` | Suture control points | Unordered, repeated across terranes, no point-to-point connection, not a suture |
| `orogeny_type` = 2 (Himalayan) | `ATTR` | Collision mask / fade | Latest orogeny only |
| `orogeny_age` | `ATTR` | Age fade | Latest orogeny only |
| `fold_direction` | `ATTR` | Anisotropy fallback | Latest orogeny only |
| `crust_type` | `ATTR` | Continental mask | Per-sample |
| `plate` | `ATTR` | Side/polarity rule | Final labels only |
| `DPRX` collision shortening proxy | `DPRX` | Belt width or amplitude multiplier | One scalar per plate pair; not a local field |
| `collision_distance_km` | `META/config` | Cap prior | Default 1000, paper 4200 |
| `collision_coefficient_per_km` | `META/config` | Amplitude prior | Default `5e-7`, paper `1.3e-5` |
| `collision_penetration_km` | `META/config` | Triggers timing, not shape | Default 300 |
| `max_continental_elevation_km` | `META/config` | Clamp | Default 10 |

The world does **not** give: an ordered contact line, a terrane outline, the intervening-ocean history, underthrusting, strain or crustal architecture, material stratigraphy, or a suture. `PATH` is final contour extraction and contains no collision suture; do not use it for one. `COLL` exists only for terranes actually transferred, not for every collision attempt.

## Recommended approach for feature-engine

Build four layers and one attenuation, instantiated per collision event when the event count is small (each with its own cap and fact ID), or merged into one layer with a union cap when the count exceeds about 16.

| Layer | Mode | Mask | Shape | Default amplitude | ScaleKm |
|-------|------|------|-------|-------------------|---------|
| `collision_plateau` | `Add` | `max(COLL influence) × continental` | Flat-top lobe: ellipse along convergence direction, margin 250 km | +3.5 km | 500 |
| `collision_ridge` | `Add` | `max(COLL influence)` | Anisotropic ridged multifractal on the plateau/belt | +2.0 km | 80 |
| `terrane_blocks` | `Add` | Event cap × continental | Warped Voronoi cells, boundary bands | ±0.6 km | 60 |
| `suture_band` | `Attenuate` 0.3, then `Add` | `TEVT` trace band | Central low, shoulders, mélange blocks | -0.8 / +0.4 km | 60 |
| `collision_fade` | `Attenuate` | `orogeny_age` | `exp(-age/150)` | - | - |

Implementation notes:

- **Placement.** Use `COLL.centroid` and `influence radius`; if the centroid is zero, fall back to the mean of the event's surviving footprint samples. Cap the working radius at 1500 km regardless of the recorded radius.
- **Orientation.** Tangent `t = COLL.convergence direction`, normalized and projected. Belt axis = `t`; across-strike = `t × p`; ridge coordinates stretch along `t` by 5-8×.
- **Polarity.** Overriding side from the plate label of the COLL footprint samples versus the other plate at the event; if unavailable, use the side toward which the convergence vector points. Ramp the plateau weight over 50-100 km.
- **Plateau profile.** `plateauWeight = smoothstep(1, 0.65, d/Rout)` with `Rout = min(COLL radius, 1500 km)`, then a noise-warped edge (`±100-200 km`) so it is not a perfect ellipse. Add corner lobes at the along-strike ends for an indenter look.
- **Belt texture.** Ridged multifractal, 5 octaves, `H=1`, `lacunarity=2`, `offset=1`, `gain=2`, normalized to `[0,1]`, then `× beltMask × (0.6 + 0.4 × ridge)`.
- **Suture trace.** Take `TEVT` type-1 vertices for the event. If fewer than 3 distinct points or no resolvable component, omit the suture and record a fact with width 0; alternatively use the final boundary between the two continental plate labels, labelled as a boundary proxy, not a suture.
- **Attenuation.** Apply the suture attenuation after the plateau and belt, so it cuts both. Do not apply it to the terrane collage if the collage is meant to survive as blocks.
- **Age fade.** `COLL.time` and `orogeny_age` may disagree; use `min` of the two fades so a young footprint on an old orogeny still fades.

LOD declarations:

- `collision_plateau`: principal shape = 2 × margin width; with 250 km margin, visible at all spacings below 500 km.
- `collision_ridge`: base wavelength 40 km across strike; with 5 octaves the finest is 2.5 km, so band-filter to `4Δ` and keep at most 2-3 octaves at 25 km spacing.
- `suture_band`: shortest wavelength = 2 × half-width = 60 km at the 30 km half-width used at 25 km spacing; at 20 km half-width it is 40 km and is skipped when `Δ > 20 km`.
- `terrane_blocks`: shortest wavelength = 2 × boundary width.

What not to do:

- Do not treat `COLL` as a suture or its footprint as a terrane outline.
- Do not draw a suture through the centroid; it belongs between the two continental sides.
- Do not stack plateau amplitudes across events without a cap.
- Do not use elevation sign as a collision mask.
- Do not claim the generated terrane cells are yaee terranes; they are a stylized collage seeded by a yaee event.

## References

Opened while writing this document.

1. Y. Cortial, A. Peytavie, E. Galin, E. Guérin. "Procedural Tectonic Planets." *Computer Graphics Forum* 38(2), 2019. [PDF](https://perso.liris.cnrs.fr/eric.galin/Articles/2019-planets.pdf). Local copy: `docs/research/papers/2019-Procedural-Tectonic-Planets.pdf`. §4.2 collision, Table 3 constants.
2. F. A. Dahlen. "Critical Taper Model of Fold-And-Thrust Belts and Accretionary Wedges." *Annual Review of Earth and Planetary Sciences* 18, 1990. [PDF](https://geosci.uchicago.edu/~kite/doc/Dahlen_Annual_Reviews.pdf).
3. M. K. Clark, L. H. Royden. "Topographic ooze: Building the eastern margin of Tibet by lower crustal flow." *Geology* 28, 2000. [PDF](https://basin.earth.ncu.edu.tw/Course/SeminarII/abstract2014_1/2014.10.02_Sun,%20Yuan-Cheng/Topographic%20ooze%20building%20the%20eastern%20margin%20fo%20Tibet%20by%20low%20crustal%20flow.pdf).
4. F. K. Musgrave. "Procedural Fractal Terrains." In *Texturing and Modeling: A Procedural Approach*. [PDF](https://blenderartists.org/uploads/short-url/z1tZXakC8HSoHjytpwiCvqKejSU.pdf). Ridged multifractal code and parameters.
5. `demiurge`, a Voronoi-plate procedural planet (MIT). [Repository](https://github.com/owenyuwono/demiurge). Collision belt and plateau constants in `src/planet/tectonics.ts`.
6. `SimpleTectonics`, clustered-convection plate simulation (MIT). [Repository](https://github.com/weigert/SimpleTectonics); [author's write-up](https://nickmcd.me/2020/12/03/clustered-convection-for-simulating-plate-tectonics/). Convergent-boundary mass transfer and height cascading.
7. Red Blob Games. "Procedural map generation on a sphere." [Article](https://www.redblobgames.com/x/1843-planet-generation/). Voronoi plates and boundary-type elevation assignment.
8. Wikipedia. "Indenter tectonics." [Article](https://en.wikipedia.org/wiki/Indenter_tectonics).
9. National Park Service. "Convergent Plate Boundaries - Accreted Terranes." [Article](https://www.nps.gov/subjects/geology/plate-tectonics-accreted-terranes.htm).
10. R. Zhang, M. Zeng. "Mapping Lithologic Components of Ophiolitic Mélanges Based on ASTER Spectral Analysis: A Case Study from the Bangong-Nujiang Suture Zone (Tibet, China)." *ISPRS Int. J. Geo-Inf.* 7(1), 34, 2018. [Article](https://www.mdpi.com/2220-9964/7/1/34).

Local sources for yaee fields: `docs/datafile.md` (`COLL`, `TEVT`, `DPRX`, `PATH`) and `tectonic-feature-generation-readiness.md` (feature 5 verdicts).
