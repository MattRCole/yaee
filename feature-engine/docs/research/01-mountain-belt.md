# 1. Mountain belt / orogen

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

Generation methods for an elongated belt of uplifted terrain, with the inputs each method needs and the cues a yaee world supplies.
All positions are unit directions on the sphere; a distance in km is an angle times the world radius.

## What it is and its components

A mountain belt is a long, elevated region produced by sustained convergence (subduction, collision) or by intraplate shortening.
For generation it decomposes into independent fields, each with its own wavelength:

| Component | Symbol | Typical scale | What it decides |
|-----------|--------|---------------|-----------------|
| Belt axis / spine | `S` | length 1000-8000 km | where the belt runs and how it bends |
| Cross-belt envelope | `m(d)` | half-width 100-500 km | belt width, edge sharpness, asymmetry |
| Along-strike modulation | `a(s)` | 300-1500 km | segmentation into massifs, end taper |
| Ridge / valley texture | `r(p)` | wavelength 8-40 km | parallel folds, ridge crests |
| Gully / erosion texture | `g(p)` | wavelength 0.5-8 km | dendritic carving, drainage |
| Peak / plateau field | `h(p)` | 50-300 km | clustering of the highest ground |
| Age fade | `f(t)` | 100-1000 My | how much an old belt survives |
| Adjacent lows | `b(p)` | 100-400 km | foreland basin, back-arc, trench side |

The values above are generator starting ranges, not measurements.
The physical scale is set by the base world: a belt narrower than one yaee sample spacing (25 km by default) cannot follow world data, only analytic noise.

## Generation methods

Summary:

| Method | Output detail | Query-time | Cost per query | Best use |
|--------|---------------|-----------|----------------|----------|
| Belt envelope primitives | 100-1000 km | yes | O(spine segments) | shape of the belt, always included |
| Ridged multifractal relief | 1-40 km | yes | O(octaves) noise | jagged crests and flat valleys |
| Warped belt-parallel ridge bands | 8-40 km | yes | O(1 + warp octaves) | fold-thrust texture |
| Ridge spine spreading with spurs | raster cell size | no (pack) | O(belt area) | broad belt plus foothills at pack time |
| Uplift map + stream-power erosion | 0.1-10 km | no (pack) | iterative solve | realistic dendritic relief |
| Gradient-aligned erosion filter | 0.5-10 km | yes | 16 splats x octaves | carving gullies into any uplift |
| Directional noise along fold axis | 1-30 km | yes | 16 splats or few kernels | anisotropic ridges aligned to structure |
| Tectonic simulation + amplification | sample scale down | no (pack) | simulation + per-sample | placing belts from plate motion |

### Belt envelope primitives

The envelope is the load-bearing part of every method below.
It is a scalar `m` in `[0, 1]`, evaluated from a distance `d` to the belt spine and an along-belt coordinate `s`.

Cross-belt profiles, with `x = |d| / W`:

| Profile | Formula | Edge behaviour | Use |
|---------|---------|----------------|-----|
| Compact support | `(1 - x^2)^2` for `x < 1`, else 0 | value and slope 0 at `x = 1` | collision dome; Cortial et al. use it for collision surge |
| Smoothstep window | `smootherstep((1 - x) / 0.25)` clamped | slope 0 at both ends | flat-topped belt |
| Asymmetric Gaussian | `exp(-((d - d0) / w_side)^2)` with `w_side` different on each side | asymptotic, needs a cutoff | subduction belt with a steep oceanward flank |
| Ridge falloff | power decay per ring, `h = h^linePower - 1` | fast decay from the crest | raster ridge spreading |

`smootherstep(t) = t^3 (t (6t - 15) + 10)` for `t` in `[0, 1]`; it has zero first and second derivatives at both ends.

Along-strike factors:
`a(s) = smoothstep(0, taper, s) * smoothstep(0, taper, L - s) * (1 - depth + depth * fbm(s / wavelength))`.
The two smoothsteps taper the ends; the fBm segments the belt into massifs.
`depth` in `0` to `0.8`; `taper` 50-500 km; `wavelength` 300-1500 km.

Cost: one distance-to-polyline evaluation plus a few noise octaves. This is long-wavelength detail and belongs at every LOD.
Pitfalls: a profile that does not reach zero with zero slope leaves a visible rim; a spine with corners makes `d` non-smooth along its medial axis (see Practical notes).

### Ridged multifractal relief

Produces sharp ridge lines with flattened valleys inside a mask, i.e. the classic mountain look.
Detail runs down to the finest octave.

The Musgrave form, as in libnoise `RidgedMulti`:

```text
weight = 1
value  = 0
for i in 0 .. octaves-1:
    signal = offset - |noise(x * lacunarity^i)|
    signal = signal * signal * weight
    weight = clamp(signal * gain, 0, 1)
    value += signal * frequency^(-H)          // spectral weight
return value * 1.25 - 1
```

Parameters and defaults:

| Parameter | libnoise default | Useful range | Effect |
|-----------|------------------|--------------|--------|
| `lacunarity` | 2 | 1.5-3.5 | frequency ratio between octaves |
| `octaves` | 6 | 4-10 | detail; each adds one band |
| `offset` | 1 | 0.7-1.3 | ridge placement; higher = more ridges |
| `gain` | 2 | 0.5-2 | feedback; higher = noisier ridges |
| `H` | 1 | 0.5-1.5 | spectral falloff; higher = less fine detail |

FastNoiseLite uses the same idea with a simpler loop:
`sum += (1 - 2 * |noise|) * amp; amp *= gain`, with `gain` default `0.5`, `lacunarity` `2.0`, `octaves` default `3`.
The output is not guaranteed to lie in `[0, 1]`; measure or clamp before using it as an amplitude.

Cost: one 3D noise sample per octave, fully query-time.
For LOD, skip octaves whose wavelength is below `2 * spacing`; the remaining sum keeps the coarse shape.

Pitfalls: ridged noise has a non-zero mean and sharp positive spikes; multiplying it by a soft mask still leaves crests that can exceed the intended amplitude.
Normalize to `[0, 1]` and use `max(0, r)` before adding.

Links: [Musgrave, Kolb & Mace 1989, DOI](https://doi.org/10.1145/74333.74337), [libnoise RidgedMulti reference](https://libnoise.sourceforge.net/docs/classnoise_1_1module_1_1RidgedMulti.html), [SharpNoise RidgedMulti.cs](https://github.com/rthome/SharpNoise/blob/master/SharpNoise/Modules/RidgedMulti.cs), [FastNoiseLite (Go source)](https://github.com/Auburn/FastNoiseLite/blob/master/Go/fastnoise.go), [Red Blob Games, ridged noise](https://www.redblobgames.com/maps/terrain-from-noise/#ridged), [Mountains of Madness, ridged multifractal](https://amanpriyanshu.github.io/The-Mountains-of-Madness/).

### Warped belt-parallel ridge bands

Produces quasi-parallel ridges and valleys that follow the belt axis, with irregular spacing.
It is the cheapest way to get fold-thrust texture without a simulation.

```text
d     = signed distance to belt spine, km
w     = warp_amplitude * fbm(p / warp_wavelength)   // km
phase = (d + w) / ridge_spacing
tri   = 1 - |2 * frac(phase) - 1|                    // triangle wave, [0, 1]
ridge = smoothstep(0.55, 1, tri)                     // sharp crests
valley = smoothstep(0.55, 1, 1 - tri)
modifier = amplitude * mask(d) * (ridge - valley_fraction * valley)
```

| Parameter | Default | Range | Unit |
|-----------|---------|-------|------|
| `ridge_spacing` | 18 | 8-40 | km |
| `warp_amplitude` | 8 | 0-20 | km |
| `warp_wavelength` | 120 | 40-400 | km |
| `valley_fraction` | 0.5 | 0-1 | - |

Cost: constant plus the warp octaves, query-time. The shortest wavelength is `ridge_spacing`, so it is easy to band-limit.
Pitfalls: without warp the bands are visibly ruled; with too much warp they cross and break. The phase jumps where the spine's distance field has a medial axis, so use a smooth spine and a C1 distance. Warp noise must be band-limited above `ridge_spacing`.

Links: [Red Blob Games, noise and wraparound](https://www.redblobgames.com/maps/terrain-from-noise/), [Inigo Quilez, domain warping](https://iquilezles.org/articles/warp/), [Azgaar heightmap generator, ridge rings](https://raw.githubusercontent.com/Azgaar/Fantasy-Map-Generator/master/src/model/physical/heightmap-generator.ts).

### Ridge spine spreading with branching spurs

Produces a broad belt with a crest line and downhill spurs, as a raster operation.

The Azgaar generator, `addRange`:
1. Choose a start and end cell; walk from start to end, each step taking the neighbour closest to the end, with a random chance to halve the distance metric (`randomness` 0.15 for ranges, 0.2 for troughs). The walked cells are the ridge.
2. Raise the ridge and successive neighbour rings by `h`, then `h = h^linePower - 1`, stopping when `h < 2`. Each ring is multiplied by a random factor in `[0.85, 1.15]`.
3. Every sixth ridge cell sends a spur downhill: walk to the lowest neighbour for `rings` steps and set `h[next] = (2 * h[current] + h[next]) / 3`.

Parameters observed in the templates: range height 30-80 on a 0-100 height scale; `linePower` 0.75-0.93 (interpolated by cell count); `blobPower` 0.93-0.997.

Cost: O(belt area) on a grid, pack-time only. For a query-time feature, extract the ridge polyline and the ring count, then evaluate the falloff analytically as a function of distance.

Pitfalls: raster artefacts from the neighbour walk; spurs depend on the current height field and are not reproducible analytically unless the walk is stored. The random factor must be seeded from the artifact seed.

Links: [Azgaar heightmap-generator.ts](https://raw.githubusercontent.com/Azgaar/Fantasy-Map-Generator/master/src/model/physical/heightmap-generator.ts), [Azgaar heightmap templates](https://raw.githubusercontent.com/Azgaar/Fantasy-Map-Generator/master/src/data/heightmap-templates.ts).

### Uplift map plus stream-power erosion

Produces dendritic ridges and valleys, asymmetric slopes, and a drainage network from an uplift field.
This is the most geological of the query-independent methods.

Stream power:

```text
dh/dt = U(p) - k * A(p)^m * |grad h(p)|^n
```

`U` is uplift speed, `A` drainage area, `k` an erosion constant, `m` and `n` exponents.

Parameters from Cordonnier et al. 2016:
`U` maximum `5.0e-4 m/y` = `0.5 km/My`; `k = 5.61e-7 y^-1`; `m = 0.5`; `n = 1`; time step `2.5e5 y`; `m/n ~ 0.5`.
The uplift map is a user image, piecewise uniform, interpolated with Gaussian kernels at the graph nodes.

Tzathas et al. 2024 replace the iteration with an analytical solution parameterized by uplift `u`, initial terrain `z0`, boundary mask `b`, and time `t`, and add hillslope/thermal erosion and landslides.
Time becomes a tuning slider instead of a stopping criterion.

Cost: pack-time. The iterative form needs many passes over the graph; the analytical form is a closed-form evaluation per cell but still needs a full terrain grid.
Not suitable for on-demand queries: bake the result as a residual layer.

Pitfalls: the result depends on the uplift map's shape and on the drainage graph; a mask with a hard edge produces an abrupt mountain front. Erosion removes material, so amplitudes must be renormalized after baking.

Links: [Cordonnier et al. 2016, DOI](https://doi.org/10.1111/cgf.12820), [Tzathas et al. 2024, DOI](https://doi.org/10.1111/cgf.15033). Local copies: `docs/research/papers/2016_cordonnier.pdf`, `docs/research/papers/Analytical_Terrains_EG.pdf`.

### Gradient-aligned erosion filter

Produces branching gullies and ridges on top of any height function, without simulation.
It is evaluated pointwise, so it works for infinite and chunked terrain.

Per octave:
1. Read the height and its gradient at `p`.
2. Build stripes perpendicular to the gradient, from a cell grid (4x4 cells, one splat per cell in Phacelle noise). Each splat contributes a cosine (height) and sine (slope) wave.
3. Interpolate the cosine/sine pairs, optionally normalize them, and add the stripe to the height.
4. Feed the new slope into the next octave, which branches at an angle from the previous gullies.

Tuning reported by Rune Skovbo Johansen:
`lacunarity` about 2 between gully octaves; `detail` 0.7 to 3.0; `gully weight` about 0.5 with erosion strength about 2.0; fade target from altitude (`-1` at valley altitude, `+1` at peak altitude).
A slope shaping function `ease_out(t) = 1 - (1 - t)^2` avoids discontinuities at peaks and valleys.

Cost: 16 splat evaluations per octave, so 32-64 noise evaluations for 2-4 octaves. Query-time capable, but the most expensive method here. Band-limit octaves by gully size.

Pitfalls: at flat spots the gradient direction is undefined and stripes turn chaotic; fade the erosion to the altitude-dependent target there. Un-normalized stripes lose amplitude where kernels are out of phase. If splat weights do not reach zero at the cell boundary, grid-aligned seams appear; subtract a term from the exponential weight so it hits zero at the sampling radius.

Links: [Runevision, Fast and Gorgeous Erosion Filter](https://blog.runevision.com/2026/03/fast-and-gorgeous-erosion-filter.html), [Runevision, Phacelle Noise](https://blog.runevision.com/2026/01/phacelle-cheap-directional-noise.html).

### Directional noise along the fold axis

Produces elongated ridges and valleys aligned with a direction field, e.g. the fold axis or belt tangent.

Gabor noise convolves a sparse set of Gabor kernels; its parameters are orientation, principal frequency, and bandwidth, so anisotropy is direct.
The Phacelle variant takes a 2D direction as input and returns a cosine/sine pair; it uses 4x4 cells and 16 iterations per pixel, versus 144-400 for Phasor noise implementations.

| Parameter | Effect | Typical |
|-----------|--------|---------|
| direction field | stripe orientation | belt tangent or fold axis |
| principal frequency | stripe spacing | `1 / ridge_spacing` |
| bandwidth | how parallel the stripes stay | narrow for ridges, wide for grain |

Cost: 16 noise evaluations per octave for Phacelle; a few kernels for Gabor. Query-time, band-limited by the cell size.

Pitfalls: the direction field is discontinuous at belt ends and at medial axes; fade stripe amplitude where the direction changes faster than the stripe spacing. Normalize the interpolated cosine/sine pair, but only above a length threshold, or looped artefacts appear.

Links: [Lagae et al. 2009, Gabor noise](https://www.cs.kuleuven.be/~graphics/publications/LLDD09PNSGC/), [Runevision, Phacelle Noise](https://blog.runevision.com/2026/01/phacelle-cheap-directional-noise.html).

### Tectonic simulation plus per-sample amplification

Produces crust attributes from simulated plate motion, then detailed relief by assigning a heightfield primitive to each sample.

In Cortial et al. 2019:
- Subduction uplift is `u(p) = u0 * f(d(p)) * g(v(p)) * h(z(p))`, where `d` is distance behind the front, `v` relative speed, `z` the subducting plate's height, and `f`, `g`, `h` are transfer curves.
- A collision at time `t` detaches a terrane `R` and adds a surge `dz(p) = dc * A * f(d(p, R))` with `f(x) = (1 - (x/r)^2)^2` and influence radius `r = rc * sqrt(v/v0) * sqrt(A/A0)`.
- The local fold direction is updated from the terrane centroid geometry.
- Amplification classifies each sample (Andean, Himalayan, old mountain, plain) and assigns a matching heightfield primitive, rotated to the fold direction, randomly offset to avoid repetition, and blended by weighted sum.

Parameters: `u0` base subduction uplift; `dc` collision coefficient; `rc` maximum influence distance; `v0`, `A0` reference speed and plate area.

Cost: offline simulation over the sample graph, then per-sample primitive lookup. Not a query-time function unless the primitive assignment is interpolated.

Pitfalls: repetition of exemplars; seams where the fold direction flips; the classification threshold for "old mountains" is a tuning choice. The paper's collision fold formula is centroid-radial, not the convergence direction, so do not read it as a shortening direction.

Links: [Cortial et al. 2019, DOI](https://doi.org/10.1111/cgf.13614). Local copy: `docs/research/papers/2019-Procedural-Tectonic-Planets.pdf`.

## Practical notes

### Spherical domain

- Evaluate 3D noise at the unit direction `p`, never 2D noise on latitude and longitude. 2D equirectangular noise pinches at the poles and has a seam at the antimeridian.
- For wrapping a 2D pattern, Red Blob Games maps the angle to a circle and samples 3D or 4D noise (`noise3D(cos(theta)/tau, sin(theta)/tau, y)`), which removes both the seam and the pinch.
- `acos(dot(a, b)) * R` is the great-circle distance in km; clamp the dot product to `[-1, 1]` before `acos`.
- A tangent frame at `p`: given a belt tangent `t`, `t' = normalize(t - dot(t, p) * p)`, `n = cross(p, t')`. The across-belt direction is `n`, the along-belt direction `t'`.

### Belt orientation

- The fold axis is perpendicular to the shortening direction. If `c` is a convergence vector (km/My, tangent), the belt axis is `normalize(cross(p, c))`.
- A collision centroid plus convergence direction therefore gives a spine line through the centroid along `cross(p, c)`.
- A subduction front's recorded `Tangent` in increasing vertex order is already the spine direction; its `Normal` points from the downgoing side into the overriding side, so the belt is offset toward `+Normal`.
- Do not orient a belt along the convergence vector itself; that produces a belt pointing across the collision.

### Mask construction

- Keep `m` in `[0, 1]`. Sum of overlapping events exceeds 1 and creates a spike where two belts meet; use `max(m1, m2)` or `1 - (1 - m1)(1 - m2)`.
- Use compact support with zero slope at the edge: `(1 - x^2)^2` or `smootherstep`.
- Apply the mask to every band of the relief, not only the lowest, or the fine detail spills past the belt edge.
- A mask built from a distance field is only C0 (value continuous, derivative not) where the nearest spine segment changes. Interpolate the distance per segment and take the minimum, then smooth the spine; or evaluate the envelope as a sum of overlapping segment kernels, which is smoother.
- Normalize the mask by its maximum after combining sources if the amplitude must be exact.

### Ridge texture and aliasing

- Each octave has a wavelength; include it only when `wavelength >= 2 * spacing`. This is the engine's LOD rule and also the Nyquist limit.
- Ridged noise's spectral envelope is not 1/f: high octaves carry a large share of the amplitude. Dropping them changes the shape more than for fBm, so declare the shortest wavelength from the finest included octave, not from the base frequency.
- Warping raises the local frequency. Keep `warp_amplitude / warp_wavelength` small enough that the warped band still satisfies the limit.
- Apply non-linear steps (clamp, `max`, exponent) after band filtering. A `pow` before the filter spreads energy to all frequencies.

### Amplitude and composition

- Start from amplitudes in km: base uplift 1-6 km; ridge texture 0.2-3 km; gullies a fraction of the uplift, not a fixed height.
- `Add` for uplift and ridges; `Attenuate` (`z *= 1 - w * influence`) for gullies and valleys, so carving scales with what is there.
- Attenuation does not nest across LOD; accept it only where cutting down is the meaning.
- Clamp the uplift contribution to `[0, amplitude]` if a negative excursion would drop the belt below the surrounding plain. Ridged noise can go negative; `max(0, r)` is the cheap fix.
- Fill a mathematical pit: a belt that adds only positive relief cannot create a foreland basin. If a basin is wanted, add a separate negative lobe offset from the spine, or attenuate an existing low.
- Check the result against a hypsometric target: maximum added height, fraction of the belt above 1, 2, 5 km, and the slope distribution. A ridged multifractal with too many octaves raises the mean slope without raising the peaks.

### Determinism

- Every noise instance takes its seed from the artifact seed and a stable layer index; never from iteration order or the clock.
- Sort spine points and belt records by a stable key (sample number, event time, then coordinates) before building anything.

## What yaee gives us to anchor it

Available fields and what each can drive. None of these is a landform; each is a model-generated cue.

| Cue | Where | Use for a belt | Limit |
|-----|-------|----------------|-------|
| `orogeny_type` (0 none, 1 Andean, 2 Himalayan) | per-sample attribute | belt class and mask region | only the last mountain-building event; no history |
| `orogeny_age` (My) | per-sample attribute | age fade, `f = max(0, 1 - age / max_age)` | 0 where no orogeny |
| `fold_direction` | per-sample 3-component tangent | shortening direction; belt axis is perpendicular | not unit length; length is a convergence proxy in 100 km units |
| `uplift` (km/My) | per-sample attribute | amplitude prior, last step only | not a cumulative uplift |
| `COLL` record | `World.CollisionHistory[i]` | spine through `Centroid`, axis from `ConvergenceDirection`, width from `InfluenceRadius`, amplitude from `PeakSurge`, age from `Time` | one accreted continental terrane per record, not a complete sequence |
| `COLL.Samples[].Influence` | per-event sample list | existing footprint mask, 0 to 1 | surviving material only; may be empty or diffuse |
| `COLL.Samples[].FoldDirection` | per-event sample list | local anisotropy direction | sample-indexed |
| `SFRN` vertices, `Normal`, `Tangent`, `NormalSpeed` | `World.SubductionFrontHistory` | Andean spine along the front, asymmetry side from `Normal`, amplitude from `NormalSpeed` | independent one-step snapshots; not episodes or tracks |
| `TEVT` accretion point sets | `World.TectonicEventHistory` | anchors for belt segmentation and suture-side placement | point sets, not contact lines |
| `PLAT` final plate motions | `World.PlateMotions` | present-day convergence candidate with `plate` labels | endpoint motion only |
| `PATH` + `BKIN` | `World.Paths`, `World.BoundaryKinematics` | boundary polyline where `NormalSpeed < 0` is a convergent spine | final state only; not event-time geometry |
| `crust_type`, `thickness` | per-sample attributes | restrict to continental crust; scale amplitude with thickness |
| `rock_type` | per-sample attribute | material context: metamorphic/igneous core vs sedimentary flanks |
| `Config` priors | `SubductionDistance` 600 km, `SubductionUplift` 0.6 km/My, `CollisionDistance` 1000 km, `CollisionCoefficient` 5e-7/km, `MaxContinentalElevation` 10 km, `SampleSpacing` 25 km | initial width, rate, and amplitude | global settings, not events |

`elevation` is not a terrain foundation and must not be copied as the belt's shape; it can only be used as a sanity check on placement.

### From cue to belt

1. Collect anchors. For Andean belts: `SFRN` vertex positions with `orogeny_type == 1` samples nearby. For collision belts: `COLL.Centroid` plus samples with `orogeny_type == 2`. For terranes: `TEVT` accretion point sets.
2. Group anchors into belts: connected components over samples within `InfluenceRadius`, or a distance threshold of `2 * SampleSpacing`.
3. Order each group into a polyline. `SFRN` vertices are already ordered. For `COLL`, project the group's positions onto the tangent plane at the centroid and order by angle or by principal axis. For a point set, use farthest-point ordering.
4. Smooth and resample the polyline to at most 64 points; this is the spine `S`.
5. Set the envelope from the cue: half-width `W = clamp(InfluenceRadius, 100, 600)` for collisions, `SubductionDistance / 2` for Andean belts; amplitude `A = clamp(PeakSurge, 1, 8)` for collisions, `clamp(SubductionUplift * Duration, 1, 8)` for Andean belts.
6. Set the axis from `cross(p, ConvergenceDirection)` (collision) or `Tangent` (subduction). Set the skew side from `Normal` (subduction) or from the centroid-to-footprint direction (collision).
7. Fade by `orogeny_age`; drop a belt when its mask maximum is below a threshold, e.g. 0.05.

## Recommended approach for feature-engine

A three-layer stack per belt, all pure functions of the query direction `p`:

| Layer | Mode | Shortest wavelength | Amplitude | Role |
|-------|------|--------------------|-----------|------|
| `mountain_belt_base` | add | `2 * half_width` (400-800 km) | 2-5 km | smooth uplift envelope with along-strike segmentation |
| `mountain_belt_ridges` | add | `ridge_wavelength` (12-30 km) | 0.5-2 km | ridged multifractal or warped ridge bands, masked |
| `mountain_belt_gullies` | attenuate | `gully_wavelength` (2-6 km) | weight 0.2-0.5 | gradient-aligned erosion filter, masked |

Construction, once per artifact:

```text
type Belt struct {
    Spine     [][3]float64 // unit vectors, ordered, <= 64
    HalfWidth float64      // km
    Amplitude float64      // km
    AgeMy     float64
    Class     uint8        // Andean or Himalayan
    Skew      float64      // 0 symmetric, +1 steep on the oceanward side
    Seed      uint64
}
```

Per belt:
- Spine: from `COLL` footprint principal axis, `SFRN` vertex order, or `orogeny_type` connected component.
- Half-width: `200` km default; `100-500` Andean, `200-600` Himalayan.
- Amplitude: `3` km default; scale by `PeakSurge` or `SubductionUplift * min(Duration, 10)` and clamp to 8 km.
- Cap: centre `normalize(mean(spine))`, radius `max(greatCircle(spine point, centre)) + HalfWidth + 100 km`.
- If no cue yields a spine, the layer returns a zero modifier.

Per query:

```text
d = min over spine segments of greatCircleDistance(p, segment)   // km
x = d / HalfWidth
env = (1 - x*x)^2 if x < 1 else 0
s = along-belt coordinate of the nearest spine point
along = endTaper(s) * (1 - depth + depth * fbm(s / modulation_wavelength))
age = max(0, 1 - AgeMy / max_age_my)
mask = env * along * age
base = Amplitude * mask
ridge = RidgeAmplitude * mask * normalize(ridgedMF(p / ridge_wavelength, octaves))
gully = mask * normalize(erosionFilter(p / gully_wavelength, octaves))
```

Suggested defaults:

| Parameter | Default | Range | Unit |
|-----------|---------|-------|------|
| `half_width` | 200 | 80-600 | km |
| `amplitude` | 3 | 0.5-8 | km |
| `ridge_amplitude` | 1 | 0-3 | km |
| `ridge_wavelength` | 18 | 6-40 | km |
| `ridge_octaves` | 5 | 2-8 | - |
| `modulation_wavelength` | 600 | 200-2000 | km |
| `modulation_depth` | 0.35 | 0-0.8 | - |
| `end_taper` | 200 | 50-500 | km |
| `max_age_my` | 300 | 0-1000 | My |
| `warp_amplitude` | 8 | 0-20 | km |
| `warp_wavelength` | 120 | 40-400 | km |
| `gully_weight` | 0.3 | 0-0.7 | - |
| `gully_wavelength` | 3 | 1-10 | km |
| `gully_octaves` | 3 | 1-5 | - |

Implementation notes:
- Distance to a polyline: for each segment `(a, b)`, `t = clamp(dot(p-a, b-a) / dot(b-a, b-a), 0, 1)`, `q = normalize(a + t*(b-a))`, `d = acos(clamp(dot(p, q), -1, 1)) * R`; keep the minimum. `O(segments)`, with a cap test before the loop.
- Evaluate all noise in 3D at `p` scaled by the wavelength, so the belt texture is continuous across poles and the antimeridian.
- Rotate the ridge noise into the belt frame when anisotropic ridges are wanted: use the along-belt tangent as the stripe direction in Phacelle-style directional noise, or orient Gabor kernels along it.
- Apply the mask to each band before summing; then the band-limited sum is exactly the coarse answer plus the residual, as the engine requires for additive layers.
- The gully layer is attenuation, the documented exception to exact nesting; keep its weight low enough that a LOD switch changes the surface by less than the residual of the skipped ridge band.
- Clamp `base + ridge` to `>= 0` if the belt must never dig below the base world, or leave it unclamped if a belt may have internal basins.

Acceptance checks:
- The mask is zero at the bounding cap edge.
- The added height is at most `amplitude + ridge_amplitude`.
- No NaN at either pole or at the antimeridian.
- The same query and artifact give the same answer bit for bit.
- At a coarse spacing, the answer equals the fine answer minus the skipped octaves' contribution for every additive layer.

## References

- Musgrave, F. K., Kolb, C. E., & Mace, R. S. (1989). The synthesis and rendering of eroded fractal terrains. *SIGGRAPH '89*, 41-50. [https://doi.org/10.1145/74333.74337](https://doi.org/10.1145/74333.74337)
- Cordonnier, G., Braun, J., Cani, M.-P., Benes, B., Galin, E., Peytavie, A., & Guerin, E. (2016). Large Scale Terrain Generation from Tectonic Uplift and Fluvial Erosion. *Computer Graphics Forum* 35(2), 165-175. [https://doi.org/10.1111/cgf.12820](https://doi.org/10.1111/cgf.12820). Local copy: `docs/research/papers/2016_cordonnier.pdf`.
- Cortial, Y., Peytavie, A., Galin, E., & Guerin, E. (2019). Procedural Tectonic Planets. *Computer Graphics Forum* 38(2). DOI 10.1111/cgf.13614. Local copy: `docs/research/papers/2019-Procedural-Tectonic-Planets.pdf`.
- Tzathas, P., Gailleton, B., Steer, P., & Cordonnier, G. (2024). Physically-based analytical erosion for fast terrain generation. *Computer Graphics Forum* 43(2). [https://doi.org/10.1111/cgf.15033](https://doi.org/10.1111/cgf.15033). Local copy: `docs/research/papers/Analytical_Terrains_EG.pdf`.
- Lagae, A., Lefebvre, S., Drettakis, G., & Dutre, P. (2009). Procedural Noise using Sparse Gabor Convolution. *ACM Transactions on Graphics* 28(3). [Project page with paper and example code](https://www.cs.kuleuven.be/~graphics/publications/LLDD09PNSGC/).
- Priyanshu, A. (2026). The Mountains of Madness: Interactive Terrain Generation. [https://amanpriyanshu.github.io/The-Mountains-of-Madness/](https://amanpriyanshu.github.io/The-Mountains-of-Madness/)
- Patel, A. Making maps with noise functions. Red Blob Games. [https://www.redblobgames.com/maps/terrain-from-noise/](https://www.redblobgames.com/maps/terrain-from-noise/)
- Quilez, I. Warping, or domain distortion. [https://iquilezles.org/articles/warp/](https://iquilezles.org/articles/warp/)
- Bevins, J. libnoise `RidgedMulti` reference. [https://libnoise.sourceforge.net/docs/classnoise_1_1module_1_1RidgedMulti.html](https://libnoise.sourceforge.net/docs/classnoise_1_1module_1_1RidgedMulti.html)
- rthome. SharpNoise `RidgedMulti.cs`. [https://github.com/rthome/SharpNoise/blob/master/SharpNoise/Modules/RidgedMulti.cs](https://github.com/rthome/SharpNoise/blob/master/SharpNoise/Modules/RidgedMulti.cs)
- Peck, J. (Auburn). FastNoiseLite, including the Go port. [https://github.com/Auburn/FastNoiseLite](https://github.com/Auburn/FastNoiseLite)
- IsaraTech. Noise Library: Ridged multi. [https://docs.isaratech.com/ue4-plugins/noise-library/generators/ridged-multi](https://docs.isaratech.com/ue4-plugins/noise-library/generators/ridged-multi)
- Azgaar. Fantasy Map Generator, heightmap generator. [src/model/physical/heightmap-generator.ts](https://raw.githubusercontent.com/Azgaar/Fantasy-Map-Generator/master/src/model/physical/heightmap-generator.ts); [heightmap templates](https://raw.githubusercontent.com/Azgaar/Fantasy-Map-Generator/master/src/data/heightmap-templates.ts)
- Johansen, R. S. (2026). Fast and Gorgeous Erosion Filter. [https://blog.runevision.com/2026/03/fast-and-gorgeous-erosion-filter.html](https://blog.runevision.com/2026/03/fast-and-gorgeous-erosion-filter.html)
- Johansen, R. S. (2026). Phacelle - Cheap Directional Noise. [https://blog.runevision.com/2026/01/phacelle-cheap-directional-noise.html](https://blog.runevision.com/2026/01/phacelle-cheap-directional-noise.html)
