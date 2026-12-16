# Faults: normal, reverse/thrust, strike-slip

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

Generation research for fault terrain in a height-field engine over a sphere.
The goal is plausible fantasy relief from cheap inputs, not a reconstruction
of a real fault system. Terminology follows
[`geological-feature-glossary.md`](../../../geological-feature-glossary.md) §3.

## 1. What it is and its components

A fault is a surface or zone across which rock has been displaced. A
height-field generator cannot represent the surface itself, only its effect on
the ground, so the useful abstraction is a **curve on the sphere with a slip
sense, a throw, and a cross-fault displacement profile**.

| Component | Meaning | What the generator must supply |
|---|---|---|
| Fault trace | Intersection of the fault surface with the ground. | A polyline of unit vectors, or a spline sampled into one. |
| Fault scarp | Surface expression of slip. | A step across the trace, smoothed over a finite width. |
| Hanging wall / footwall | Block above / below the fault surface. | Asymmetric displacement: which side goes up, and by how much. |
| Throw, displacement | Vertical / total slip. | Amplitude in km, tapered along strike. |
| Segment, relay ramp | A fault is rarely one continuous plane; overlapping segments transfer slip. | Along-strike taper, segment overlap, and a connecting tilt. |
| Damage zone | Fractured rock around the fault. | Roughness, secondary ridges, and an attenuation mask. |
| Bend | A change in trace direction. | Releasing bends subside; restraining bends uplift. |

Slip sense and its usual terrain expression:

| Sense | Kinematics | Terrain the generator can make |
|---|---|---|
| Normal | Extension; hanging wall moves down. | Graben, horst, tilted blocks, escarpment, rift shoulder. |
| Reverse / thrust | Shortening; hanging wall moves up. A low-angle reverse fault is a thrust. | Uplifted or stacked block, fold-thrust ridge, basin margin. |
| Strike-slip | Primarily horizontal shear. | Linear trough or ridge, offset markers, pull-apart low, restraining high. |
| Oblique | Mixed dip-slip and strike-slip. | Weighted sum of the above. |

Only a few measured numbers are needed to make these shapes believable:

- Normal-fault dips are mostly **40°–70°**, with an average of **55°** used
  when dip is unknown.
- Maximum displacement scales with fault length as
  **D ≈ 0.03 L^0.92** (D and L in metres); a 3 km fault gives about 47 m by the
  global law, with 1.5–4 orders of magnitude of scatter.
- Pull-apart basins have acute stepover angles clustered at **30°–35°** and a
  typical **3:1** length-to-width aspect ratio.
- For dip `δ`, vertical throw is `displacement · sin δ` and horizontal heave is
  `displacement · cos δ`; at the average 55° dip, throw is about 82% of
  displacement.

## 2. Generation methods

Parameter ranges marked **(recipe)** are tuning starting points, not
measurements. The measured values are in §1 and in the table in §3.

### 2.1 Iterative random fault lines (classic faulting)

**Produces.** Fractal block terrain: a sum of long straight faults with
piecewise-constant displacement, each smoothed over a finite radius. This is
the standard "faulting" generator in computer graphics; it gives continents-
and mountain-range-scale structure, not a specific fault scarp.

**Method.** Introduced by Mandelbrot in 1982: start from flat terrain and
repeatedly cut the domain with a random line `φ_i`; raise one side and lower
the other. With `d(p, φ_i)` the distance
from point `p` to fault `i`, `g` a smooth step of radius `R`, and `a_i` the
displacement:

```
f(p) = Σ_i a_i · g(d(p, φ_i))

g(r) = (1 − (r/R)²)²   if r < R
g(r) = 0              otherwise
```

The amplitudes `a_i` are drawn like recursive subdivision: they decay
geometrically with ratio `2^−H` per fault, where `H` is the Hurst exponent,
`0 < H < 1`, and the fractal dimension is `D = 3 − H`. Sides must be chosen
with equal average probability, or the terrain drifts upward or downward as
faults accumulate.

**Inputs.** Seed; number of faults; radius `R`; Hurst exponent `H`; total
displacement.

**Parameters.** `R` 5–100 km depending on the intended feature scale
(recipe); 20–500 faults (recipe); `H` 0.5–0.9 (recipe; 0.5 is ordinary fBm,
larger is smoother and more correlated); total relief 1–5 km (recipe). In THREE.Terrain, `frequency` controls the
number of iterations (`d · frequency`, with `d` the grid diagonal) and the
smoothing band is `min(cell width, cell height) · frequency`.

**Cost and LOD.** Naive generation is `O(F · N)` for `F` faults and `N`
samples. For on-demand queries it is `O(F)` per point, reduced by a bounding
cap per fault. It band-limits naturally: a fault with `R` below the query
spacing contributes nothing, and the smoothing band must be at least `2Δ` at
spacing `Δ`.

**Links.** Galin et al., *A Review of Digital Terrain Modeling*, §3.1.2,
[doi:10.1111/cgf.13657](https://doi.org/10.1111/cgf.13657),
[full text](https://perso.liris.cnrs.fr/eric.galin/Articles/2019-star.pdf).
Public source: THREE.Terrain `TerrainNS.Fault`,
[github.com/IceCreamYou/THREE.Terrain](https://github.com/IceCreamYou/THREE.Terrain/tree/gh-pages/src)
([`src/generators.js`](https://raw.githubusercontent.com/IceCreamYou/THREE.Terrain/gh-pages/src/generators.js)).
A short derivation with the dot-product test and the optional quartic falloff:
[UIUC CS 418, Terrain via the faulting method](https://cs418.cs.illinois.edu/website/text/faulting.html).

### 2.2 Boundary-seeded fault profiles (distance-field BFS)

**Produces.** Tectonic features attached to a plate boundary: mountain range,
rift valley, trench, ridge. The shape is a 1D profile swept away from the
fault by a breadth-first distance transform; noise only textures the result.

**Method.** Partition the map into plates (Voronoi is typical). Classify each
fault by the sign of convergence and by whether the two plates are oceanic or
continental. For each class define a profile of *relative* elevation versus
distance from the fault, plus a "hilliness" value per profile sample. Seed a
BFS queue with the fault raster, propagate outward, and at each tile use its
distance to the seed to index the profile. Finish with low-frequency noise over
everything and ridged noise scaled by hilliness.

**Inputs.** Plate polygons, relative plate velocity, crust type, profile
arrays, noise. Masks: convergence sign, oceanic/continental pair.

**Parameters.** Profile length in tiles (the full width of the feature);
profile peak uplift and trench depth; hilliness; noise amplitude. Profiles are
stored relative and end at zero so they blend into existing terrain. A
"ghost fault" shifted from the real trace lets subduction produce a trench and
a coastal range on opposite sides.

**Cost and LOD.** One BFS is `O(N)` at build time; a query is a distance-field
lookup plus a profile index, `O(1)`. The profile's sample spacing is the LOD
limit. It is a good fit for on-demand queries if the distance field is
precomputed in the artifact's derived context.

**Links.** LeatherBee Games, *Terrain Generation 5: Fault Features*,
[leatherbee.org](https://leatherbee.org/index.php/2018/11/19/terrain-generation-5-fault-features/).
No public source code was found; the post gives the algorithm and profile
diagrams.

### 2.3 Warped Voronoi plate partition

**Produces.** A global fault network with polygonal plates, suitable as the
skeleton for 2.2 or as a mask for the other methods.

**Method.** Scatter points on the sphere, build the Delaunay triangulation,
dualize to Voronoi cells, relax with Lloyd iterations, and repeat. Warp the
cell boundaries with noise to avoid straight polygon edges. Assign each cell a
velocity; boundary segments inherit the relative motion.

**Inputs.** Seed points, plate count, relaxation count, warp noise, per-plate velocity.

**Parameters.** 6–30 cells for a planet; 2–5 Lloyd iterations; boundary warp
amplitude 1–5% of the planet radius; segment length 20–100 km.

**Cost and LOD.** `O(N)` build; nearest-cell lookup per query is `O(log N)` with
a spatial index. Fault detail is set by the warp and segment length, so it
band-limits cleanly.

**Links.** LeatherBee Games, *Terrain Generation 3: Voronoi Diagrams*,
[leatherbee.org](https://leatherbee.org/index.php/2018/10/06/terrain-generation-3-voronoi-diagrams/).
Cortial et al., *Procedural Tectonic Planets*,
[doi:10.1111/cgf.13614](https://doi.org/10.1111/cgf.13614),
[full text](https://hal.science/hal-02136820/file/2019-Procedural-Tectonic-Planets.pdf)
(uses warped Voronoi cells to fracture a rifting plate into 2–4 children).

### 2.4 Tilted normal-fault blocks (half-graben / horst)

**Produces.** Basin-and-range relief: rotated blocks, asymmetric basins,
escarpments, and relay ramps between overlapping faults.

**Method.** Partition the surface into blocks along fault traces. Each block
rotates about a horizontal axis parallel to its bounding fault: the hanging
wall tilts down toward the fault, the footwall rises. Overlapping fault
segments transfer displacement through a relay ramp. Displacement tapers from
the segment centre to its tips.

**Inputs.** Fault traces, polarity, dip, and a displacement estimate.

**Parameters.** Dip 40°–70° (average 55°); maximum displacement from
`D = 0.03 L^0.92`; along-strike taper exponent 0.5–1; block width 10–50 km.
Normal faults have a maximum D/L around 1:2, while strike-slip faults can
reach 1:1.

**Cost and LOD.** The tilt is low-frequency and cheap per query (`O(F)` across
faults, or `O(1)` after a block lookup). Only the scarp edge needs band-limiting.
Suitable for on-demand LOD if block membership is stored as a small index.

**Links.** *Displacement/Length Scaling Relationships for Normal Faults; a
Review, Critique, and Revised Compilation*, Frontiers in Earth Science,
2022,
[full text](https://www.frontiersin.org/journals/earth-science/articles/10.3389/feart.2022.907543/full).
*Introduction to the geometry and growth of normal faults*,
[Geological Society, London, Special Publications 439](https://www.lyellcollection.org/doi/full/10.1144/sp439.24).
No public source code was found.

### 2.5 Strike-slip stepovers: pull-apart and pop-up

**Produces.** Strike-slip terrain: a narrow linear trough or ridge along the
trace, a rhombic basin at a releasing stepover, and a pop-up high at a
restraining bend.

**Method.** Give each trace a lateral slip. Deliberately bend or step it.
At a releasing bend, bound a rhombic depression by the two master segments
and terraced sidewall faults; at a restraining bend, raise a push-up ridge.
Offset any cross-cutting marker (drainage, ridge, noise field) by the slip.

**Inputs.** Trace, slip sense and amount, bend/stepover angle, crust type.

**Parameters.** Acute stepover angle 30°–35° (natural examples 28°–44°, mean
33°); basin aspect 3:1; basin depth proportional to slip and width; 2–4
terraced sidewall faults. 30° underlapping stepovers give elongate rhombic basins;
90° non-overlapping ones give short squat rhomboids; 150° overlapping ones give
box-like basins with kinked sidewalls.

**Cost and LOD.** `O(1)` per bend if the basin is an analytic function of
distance to the two master segments; `O(F)` per query. Low-frequency, so it is
cheap at every LOD; the fine terraces are the band-limited part.

**Links.** *Geometric characteristics of pull-apart basins*, Lithosphere,
2010, [doi:10.1130/l36.1](https://doi.org/10.1130/l36.1),
[full text](https://pubs.geoscienceworld.org/gsw/lithosphere/article/2/3/199/145556/Geometric-characteristics-of-pull-apart-basins).
Dooley & McClay, *Analog Modeling of Pull-Apart Basins*, AAPG Bulletin, 1997,
[doi:10.1306/3b05c636-172a-11d7-8645000102c1865d](https://doi.org/10.1306/3b05c636-172a-11d7-8645000102c1865d)
(paywalled; abstract open).
Liu et al., *Particle-Based Modeling of Pull-Apart Basin Development*,
Tectonics, 2018,
[doi:10.1002/2017TC004685](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1002/2017TC004685).
No public source code was found.

### 2.6 Fault-scarp degradation (diffusion)

**Produces.** An eroded scarp profile: convex crest, concave base, and a
maximum slope that decreases with age. This is what separates a fresh,
cliff-like fault from an old, rounded one.

**Method.** Diffusion of the scarp profile:

```
∂h/∂t = κ ∇²h
```

For an initial step of height `h₀` at `x = 0`, the solution is

```
h(x, t) = (h₀/2) · erfc(x / (2√(κt)))
```

so the single meaningful knob is the **diffusion age** `κt`, in m² when `h` is
in m (km² when `h` is in km). Andrews
and Hanks define the apparent diffusion age as half the mean square horizontal
extent of the slope function. For steeper slopes, a nonlinear transport law
`k₀(1 + 5s²)` fits natural scarps better than linear diffusion (`s` = local
slope). A talus angle of 30°–45° is the repose limit for loose material.

**Inputs.** Initial scarp height and width, `κt`, optionally the nonlinear
coefficient.

**Parameters.** `κt` from `0.01 h₀²` (nearly sharp) to `h₀²` (fully rounded);
nonlinear coefficient 5 as fitted to shoreline scarps; talus angle 30°–45°.

**Cost and LOD.** `O(1)` per query for the analytic solution; a table of
`erfc` or a polynomial approximation is enough. Diffusion is a low-pass
filter, so at coarse LOD apply the full diffusion and skip fine scarp
roughness. Very suitable for on-demand queries.

**Links.** Hanks, *The age of scarplike landforms from diffusion-equation
analysis*, AGU Reference Shelf 4, 2000,
[doi:10.1029/rf004p0313](https://doi.org/10.1029/rf004p0313),
[USGS abstract](https://www.usgs.gov/publications/age-scarplike-landforms-diffusion-equation-analysis)
(book chapter; full text paywalled).
Andrews & Hanks, *Scarp degraded by linear diffusion: inverse solution for
age*, JGR 1985,
[doi:10.1029/JB090iB12p10193](https://doi.org/10.1029/JB090iB12p10193).
Andrews & Bucknam, *Fitting degradation of shoreline scarps by a nonlinear
diffusion model*, JGR 1987,
[doi:10.1029/JB092iB12p12857](https://doi.org/10.1029/JB092iB12p12857).
Nash, *Morphologic Dating of Degraded Normal Fault Scarps*, Journal of
Geology, 1980,
[doi:10.1086/628513](https://www.journals.uchicago.edu/doi/10.1086/628513).
Colman & Watson, *Ages Estimated from a Diffusion Equation Model for Scarp
Degradation*, Science, 1983,
[doi:10.1126/science.221.4607.263](https://www.science.org/doi/10.1126/science.221.4607.263).

### 2.7 Fault uplift plus fluvial erosion

**Produces.** An eroded mountain block with dendritic valleys, rather than a
clean tectonic wedge: the fault sets the uplift pattern, and rivers dissect it.

**Method.** Build an uplift map from the fault field (uplifted footwall,
subsided hanging wall). Iterate a stream graph over the domain, solving the
stream-power equation

```
dh/dt = u − k A^m s^n
```

where `u` is uplift, `A` drainage area, `s` slope, and `m`, `n` exponents. The
converged stream graph is then converted into a height field by blending
landform kernels. The paper uses `n = 1`, `m = 0.5` (`m/n ≈ 0.5` is the
geologically constrained ratio).

**Inputs.** Uplift map derived from faults, a random planar graph, erosion
coefficient `k`.

**Parameters.** `m = 0.5`, `n = 1`; `k` controls incision; uplift rate in km/My.
The paper's solver runs interactively and converges in under two minutes for
its domains, so it is a pack-time step, not a query-time one.

**Cost and LOD.** Iterative and global: bake it once and store the residual,
or skip it. Not suitable for on-demand queries. Good for a "facts" or preset
pass that makes fault blocks look old.

**Links.** Cordonnier et al., *Large Scale Terrain Generation from Tectonic
Uplift and Fluvial Erosion*, CGF 2016,
[doi:10.1111/cgf.12820](https://doi.org/10.1111/cgf.12820),
[full text](https://inria.hal.science/hal-01262376/file/2016_cordonnier.pdf).
No public source code was found.

### 2.8 Segmentation and damage-zone roughness

**Produces.** A fault that looks like a fault rather than a cut line: several
overlapping segments, tapered tips, and a rough damage zone.

**Method.** Perturb the trace with band-limited 3D noise. Split it into
segments of varying length. Give each segment an elliptical along-strike
displacement taper (maximum at its centre, zero at the tips). Overlap
neighbouring segments so their tips interact, and add secondary short
fractures in a band around the main trace, with amplitude falling off from the
trace.

**Inputs.** Base trace, seed, noise spectrum, segment count, damage width.

**Parameters.** Trace roughness wavelength 10–200 km, amplitude 1–20 km;
segment length 20–200 km; overlap 10–30% of segment length; damage width
1–10 km; secondary-fault density falling with distance from the trace.

**Cost and LOD.** `O(segments)` per query with bounding caps. Roughness
octaves whose wavelength is below `2Δ` are skipped at coarse LOD; the damage
zone is the first thing to drop.

**Links.** Fault fractal dimension and the decomposition of faulting into
iterations: [Galin et al. 2019](https://doi.org/10.1111/cgf.13657). Fault
growth and segment linkage: [normal-fault D/L review](https://www.frontiersin.org/journals/earth-science/articles/10.3389/feart.2022.907543/full).
No public source code was found.

## 3. Practical notes

### Parameter ranges

| Parameter | Typical value | Basis |
|---|---|---|
| Normal-fault dip | 40°–70°, mean 55° | 4,059-fault compilation |
| Maximum displacement | `D = 0.03 L^0.92` (m) | Same compilation; scatter 1.5–4 orders of magnitude |
| D/L exponent | 0.5–2, best fit 0.92 | Same |
| D/L ratio | Normal ≤ 1:2; strike-slip up to 1:1 | Same |
| Pull-apart acute angle | 30°–35° | Basin compilation |
| Pull-apart aspect ratio | 3:1 | Same |
| Influence radius `R` | 2–10× the scarp width; skip the fault when `R < Δ` | Recipe |
| Step smoothing width | ≥ `2Δ` at query spacing `Δ` | Aliasing rule |
| Hurst exponent for fault amplitudes | 0.5–0.9 (paper allows 0 < H < 1) | Recipe; H controls smoothness |
| Diffusion age `κt` | `0.01 h₀²` to `h₀²` | Derived from the erfc solution |
| Nonlinear transport coefficient | 5 | Shoreline-scarp fit |
| Talus angle | 30°–45° | Terrain-modeling review |
| Stream-power exponents | `m = 0.5`, `n = 1` | Uplift/erosion paper |

### Seams, poles, determinism

- Work in unit vectors and use great-circle distance to the trace. A fault
  that crosses a pole is then an ordinary line; there is no pole singularity
  and no longitude wrap seam.
- Distance to a spherical polyline is the minimum over its segments. Adjacent
  segments must share the exact same endpoint vector, or a hairline crack
  appears at every joint.
- Return exactly zero outside `R`; a small exponential tail breaks bounding
  caps and makes culling wrong.
- Use one seeded `*rand.Rand` per layer and derive sub-seeds from the fault
  index, never from map iteration order. The same seed must give the same
  fault set at every LOD; LOD only truncates the noise octaves and skips
  faults whose band is below the spacing.

### Aliasing and LOD

- Fault displacement is a step across the trace, which contains arbitrarily
  high frequencies. Replace it with a smooth band (quartic, smoothstep, or the
  cosine band used by THREE.Terrain) whose full width is at least `2Δ`.
- Band-limit trace roughness as well as the scarp. Dropping an octave must
  remove its amplitude, not average it into a jagged line that changes shape
  between LODs.
- Keep LOD nested: the coarse answer is the fine answer minus the fine bands.
  Use the same fault set, the same taper, and the same seed at every level.
- Segments and damage zones can be dropped at coarse spacing, but the main
  trace and block tilt must remain, or a mountain disappears when zoomed out.

### Over- and under-shooting

- Balance uplift and subsidence. If every fault raises one side more often
  than it lowers the other, the whole world drifts upward.
- Clamp or smoothly saturate the accumulated displacement where many faults
  overlap; otherwise a fault junction becomes a spike.
- Tie throw to segment length with D/L scaling. Without it, long faults look
  like scratches and short ones like canyons.
- Faults are surfaces of displacement, not necessarily valleys. A normal
  fault normally makes an escarpment with a basin on the hanging-wall side;
  a strike-slip fault may make a trough, a ridge, or nothing.

### Composition, masks, and attenuation

- **Masks.** Boundary proximity (from `World.Paths`), kinematic sign (from
  `World.BoundaryKinematics`), crust type, collision/orogeny footprints, and
  rift-event anchors. A mask is a dimensionless 0–1 weight; the fault
  amplitude is a separate km value.
- **Attenuation.** Cut the earlier uplift with a mask before adding the scarp:
  `z ← z · (1 − w · mask)`. This is how a fault splits an uplifted block
  without needing to know the earlier layer's amplitude.
- **Stack order.** Broad block tilt first, scarp second, damage-zone roughness
  last. Modes do not commute.
- **Units.** Keep the fault shape dimensionless (roughly −1 to 1) and put the
  km amplitude in the stack entry; that makes presets tunable without
  reshaping the fault.
- **Avoid double-counting.** If another layer already models a rift valley or
  an orogenic front, use the fault as an attenuator or as a small
  superposed scarp, not as a second full-amplitude valley.

### What yaee gives us to anchor it

yaee records a final-state tectonic model, not fault traces. Use its fields as
masks and shape selectors; invent dip, rake, slip history, and segmentation.

| Cue | Where | Use for faults | Caveat |
|---|---|---|---|
| Plate boundary splines | `World.Paths` with `PathPlateBoundary`, `SplineControl.Position` | Primary fault traces; sample the spline and jitter. | Final boundary only; not an event-time trace. |
| Relative velocity at boundaries | `World.BoundaryKinematics`: `Position`, `Normal`, `Tangent`, `NormalSpeed` (km/My; positive divergence), `TangentialSpeed` (km/My) | Sense weights: divergence → normal; convergence → reverse; `|TangentialSpeed|` → strike-slip. Slip magnitude scale. | Normal/tangent may be unavailable (zero vector); fall back to plate motions. |
| Plate rotations | `World.PlateMotions`: `Axis`, `AngularSpeed` (rad/My) | Relative motion where boundary kinematics is missing. | Final rotation, not history. |
| Plate labels | `World.Attributes` name `plate` | Group faults, pick per-boundary seeds. | Plate numbers are world-local. |
| Crust type | `World.Attributes` name `crust_type` (`CrustOceanic`, `CrustContinental`) | Choose continental escarpment vs oceanic ridge/transform profiles. | Coarse per-sample class. |
| Orogeny fields | attributes `orogeny_type`, `orogeny_age`, `fold_direction`, `uplift` | Reverse/thrust fault belts; vergence from fold direction. | Model classes, not mapped faults. |
| Elevation / rock context | attributes `elevation`, `rock_type`, `thickness` | Amplitude damping in weak or thick crust; not a terrain base. | `elevation` is model output, not truth. |
| Collision records | `World.CollisionHistory` (`CollisionEvent`) | Seed reverse faults along collision footprints. | Diffuse surviving footprint, not a contact line. |
| Rift events | `World.TectonicEventHistory` (`TectonicEventSnapshot`), `World.DeformationHistory.RiftOpening` (`RiftOpeningVertex.OpeningKm`) | Seed normal faults and grabens; scale throw by opening. | One-step projection, not accumulated extension. |
| Subduction fronts | `World.SubductionFrontHistory` | Context for trench-parallel fault zones. | Independent snapshots, not an episode. |

## 4. Recommended approach for feature-engine

A fault layer should be a **band-limited analytic field seeded from yaee's
boundary graph**, not a copy of any existing tectonic layer.

1. **Trace set.** Read `World.Paths` boundary splines. Resample each control
   span at 20–50 km in arc length. Jitter positions with seeded band-limited
   3D noise (wavelength 50–300 km, amplitude 5–20 km). Split into 50–200 km
   segments and share endpoints exactly.
2. **Sense weights.** From `World.BoundaryKinematics` at each control:
   `wNormal = max(0, NormalSpeed)/vMax`, `wReverse = max(0, −NormalSpeed)/vMax`,
   `wStrike = |TangentialSpeed| / (|TangentialSpeed| + |NormalSpeed| + ε)`.
   Normalize. Where unavailable, use `World.PlateMotions` relative rotation.
3. **Throw.** `Dmax = 0.03 L^0.92` (m) from segment length, multiplied by a
   global amplitude (default 0.5–2 km for continental, 0.2–1 km for oceanic)
   and modulated by `crust_type` and collision/rift records. Taper to zero at
   segment tips.
4. **Cross-profile.** Normal/reverse: asymmetric smoothstep, hanging wall
   60–70% and footwall 30–40% of throw, falloff radius `R` 5–20 km, quartic
   shape. Strike-slip: no first-order vertical step; add a pull-apart basin at
   releasing bends (30°–35°) and a pop-up at restraining bends.
5. **Degrade.** Apply diffusion with `κt` in `0.01 h₀²`–`h₀²` (h₀ = scarp
   height; κt in the same length² unit) to soften old faults; leave `κt` near
   zero on active boundaries. Optionally add a damage-zone roughness band.
6. **Compose.** Attenuate earlier tectonic relief with a boundary mask, then
   add the fault field. Keep the shape in −1..1 and the amplitude in km.
7. **Band-limit.** Declare the shortest wavelength as
   `max(2R, 2 × finest trace roughness)`. At spacing Δ, skip faults with
   `R < Δ` and drop roughness octaves whose wavelength is below `2Δ`. Same
   seed and same segment set at every LOD.
8. **Facts.** Emit one record per segment: stable ID, sense, throw, length,
   bounding cap, and the yaee boundary path index it came from.

A minimal stack for review:

| Order | Layer | Mode | Amplitude |
|---|---|---|---|
| 1 | Footwall/hanging-wall block tilt | Add | 0.3–1.0 km |
| 2 | Fault scarp (diffused) | Add | 0.2–1.5 km |
| 3 | Pull-apart / pop-up at bends | Add | 0.2–0.8 km |
| 4 | Damage-zone roughness | Add | 0.05–0.3 km |
| 5 | Boundary attenuation | Attenuate | 0.1–0.5 |

## 5. References

Faulting algorithms and source code:

- Galin et al., *A Review of Digital Terrain Modeling*, CGF 2019.
  [doi:10.1111/cgf.13657](https://doi.org/10.1111/cgf.13657) ·
  [full text](https://perso.liris.cnrs.fr/eric.galin/Articles/2019-star.pdf)
- UIUC CS 418, *Terrain via the faulting method*.
  [cs418.cs.illinois.edu](https://cs418.cs.illinois.edu/website/text/faulting.html)
- THREE.Terrain, `TerrainNS.Fault`.
  [github.com/IceCreamYou/THREE.Terrain](https://github.com/IceCreamYou/THREE.Terrain/tree/gh-pages/src) ·
  [`src/generators.js`](https://raw.githubusercontent.com/IceCreamYou/THREE.Terrain/gh-pages/src/generators.js)
- LeatherBee Games, *Terrain Generation 5: Fault Features*.
  [leatherbee.org](https://leatherbee.org/index.php/2018/11/19/terrain-generation-5-fault-features/)
- LeatherBee Games, *Terrain Generation 3: Voronoi Diagrams*.
  [leatherbee.org](https://leatherbee.org/index.php/2018/10/06/terrain-generation-3-voronoi-diagrams/)
- Cortial et al., *Procedural Tectonic Planets*, CGF 2019.
  [doi:10.1111/cgf.13614](https://doi.org/10.1111/cgf.13614) ·
  [full text](https://hal.science/hal-02136820/file/2019-Procedural-Tectonic-Planets.pdf)

Fault geometry and scaling:

- *Displacement/Length Scaling Relationships for Normal Faults; a Review,
  Critique, and Revised Compilation*, Frontiers in Earth Science 2022.
  [full text](https://www.frontiersin.org/journals/earth-science/articles/10.3389/feart.2022.907543/full)
- *Introduction to the geometry and growth of normal faults*, Geological
  Society, London, Special Publications 439.
  [lyellcollection.org](https://www.lyellcollection.org/doi/full/10.1144/sp439.24)
- *Geometric characteristics of pull-apart basins*, Lithosphere 2010.
  [doi:10.1130/l36.1](https://doi.org/10.1130/l36.1) ·
  [full text](https://pubs.geoscienceworld.org/gsw/lithosphere/article/2/3/199/145556/Geometric-characteristics-of-pull-apart-basins)
- Dooley & McClay, *Analog Modeling of Pull-Apart Basins*, AAPG Bulletin 1997.
  [doi:10.1306/3b05c636-172a-11d7-8645000102c1865d](https://doi.org/10.1306/3b05c636-172a-11d7-8645000102c1865d)
- Liu et al., *Particle-Based Modeling of Pull-Apart Basin Development*,
  Tectonics 2018.
  [doi:10.1002/2017TC004685](https://agupubs.onlinelibrary.wiley.com/doi/full/10.1002/2017TC004685)

Scarp degradation and erosion:

- Hanks, *The age of scarplike landforms from diffusion-equation analysis*,
  2000. [doi:10.1029/rf004p0313](https://doi.org/10.1029/rf004p0313) ·
  [USGS abstract](https://www.usgs.gov/publications/age-scarplike-landforms-diffusion-equation-analysis)
- Andrews & Hanks, *Scarp degraded by linear diffusion: Inverse solution for
  age*, JGR 1985.
  [doi:10.1029/JB090iB12p10193](https://doi.org/10.1029/JB090iB12p10193)
- Andrews & Bucknam, *Fitting degradation of shoreline scarps by a nonlinear
  diffusion model*, JGR 1987.
  [doi:10.1029/JB092iB12p12857](https://doi.org/10.1029/JB092iB12p12857)
- Nash, *Morphologic Dating of Degraded Normal Fault Scarps*, Journal of
  Geology 1980.
  [doi:10.1086/628513](https://www.journals.uchicago.edu/doi/10.1086/628513)
- Colman & Watson, *Ages Estimated from a Diffusion Equation Model for Scarp
  Degradation*, Science 1983.
  [doi:10.1126/science.221.4607.263](https://www.science.org/doi/10.1126/science.221.4607.263)
- Cordonnier et al., *Large Scale Terrain Generation from Tectonic Uplift and
  Fluvial Erosion*, CGF 2016.
  [doi:10.1111/cgf.12820](https://doi.org/10.1111/cgf.12820) ·
  [full text](https://inria.hal.science/hal-01262376/file/2016_cordonnier.pdf)
