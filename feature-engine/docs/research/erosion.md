# Erosion: a continuous, query-time erosion prior

> This is a resource, not a specification. It records the reasoning behind one
> direction: fengine supplying a continuous baseline erosion to everything
> downstream of it. It does not override the layer contract, the artifact
> format, or the review of generated worlds.

Status as of 2026-12-18: the direction is agreed, the parameters are not.
The next concrete step is a planet-viewer shader prototype for visual tuning,
then a Go port into fengine. Nothing here has been implemented yet.

## The question

fengine sits upstream of the erosion and simulation modules. Can it provide a
**baseline erosion** that is:

1. cheap enough to be a first approximation of much more expensive erosion
   simulation,
2. continuous across the whole sphere and across levels of detail,
3. queryable data at any resolution, ideally including gully paths?

The user's framing: "we can get real erosion but there are serious up-sides
to having function-based erosion." The goal is not to replace the erosion
module's erosion. It is to give the erosion and simulation modules a starting
surface that is continuous everywhere, so that higher-detail erosion can be
built on top of a less-detailed but consistent prior.

Erosion is normally out of scope for fengine (see the boundary in
[the layer contract](../layer-contract.md) §8). This document treats it as
in scope for the purposes of the evaluation only.

## Where erosion sits

| Stage | Role | Erosion today |
|-------|------|---------------|
| yaee | Tectonic simulation, world datafile | none; produces crust, plates, elevation |
| fengine | Composed surface features over a yaee world | this proposal: a continuous erosion prior |
| planet-viewer | Displays a packed fengine artifact | none; shows final tile heights |
| erosion / simulation | Drainage, erosion, history, agents | `erosion/` has pack-time stream-power erosion; `simulation/` is planned for history and agents |

The distinction that matters:

- **Erosion prior vs erosion product.** A prior is an approximate starting
  surface, cheap and continuous. A product is the result of water doing work:
  catchment area, incision, sediment. This proposal is a prior.
- **Telling vs record.** The [project vision](../../../docs/vision.md)
  distinguishes what happened, what was written down, and what is told. A
  slope-aligned gully filter is a telling: it makes a surface read as eroded
  without simulating why. That is acceptable as detail, but it must not be
  mistaken for a mechanism.

The erosion module's own code is context, not foundation; this document does
not derive from it. The [project vision](../../../docs/vision.md) still
supplies the constraints worth respecting: fine levels materialize around
agents, storage is the eventual budget, and the same resource field at both
levels should be the coarse field plus higher bands.

## Why function-based erosion

A feature is a pure function of direction, spacing, and world. That gives the
erosion prior properties a raster pipeline cannot:

| Property | Consequence |
|----------|-------------|
| Continuous on the sphere | No tile, patch, or checkpoint seams; neighboring regions agree pointwise |
| Arbitrary LOD | The same function answers at 400 km or 250 m; only the included band changes |
| No storage | Nothing is baked; compute is spent only where someone queries |
| Embarrassingly parallel | Independent per point; no halos beyond the query itself |
| Exact boundary conditions | A refined region can hand its coarse neighbors height and slope |
| Deterministic | Seeded hash, no clock, no grid-anchored randomness if cells are world-anchored |

The trade is memory for compute, which matches the project's stated budget:
storage is the eventual limit, compute can be spent.

What it cannot give: catchment area, so gullies do not widen downstream and
valleys do not organize into a hierarchy; sediment transport; mass
conservation (the filter can raise ridges as much as it lowers gullies); and
any guarantee that its gullies agree with the drainage network computed
later. It preconditions drainage, it does not replace it.

## The technique

Source: Rune Skovbo Johansen (runevision), *Advanced Terrain Erosion Filter*,
2026. Code is MPL-2.0.

- Blog: <https://blog.runevision.com/2026/03/fast-and-gorgeous-erosion-filter.html>
- Shader: <https://www.shadertoy.com/view/wXcfWn>
- Companion video: <https://www.youtube.com/watch?v=r4V21_uUK8Y>
- Phacelle noise: <https://blog.runevision.com/2026/01/phacelle-cheap-directional-noise.html>

Lineage: Clay John's *Eroded Terrain Noise* (<https://www.shadertoy.com/view/MtGcWh>),
Fewes' *Terrain Erosion Noise* (<https://www.shadertoy.com/view/7ljcRW>),
and the author's earlier rewrites (<https://www.shadertoy.com/view/33cXW8>,
<https://www.shadertoy.com/view/sf23W1>).

### How it works

Given a height and its gradient at a point, the filter extrudes stripes
aligned with the downhill direction, then layers octaves.

1. **Cells.** The plane is divided into square cells, each with a random
   pivot inside it, like Worley noise. Stripes are generated per cell around
   its pivot.
2. **Stripes.** A stripe is a cosine wave for height and a sine wave for
   slope. Neighboring cells are blended by a bell-shaped weight. Blending
   unaligned sine waves gives another sine wave of smaller amplitude, so the
   result stays smooth.
3. **Interpolation.** Both cosine and sine are accumulated, so the pair can
   be read as a point in a circle. Optional normalization scales short
   vectors back to unit length; partial normalization (only lengths above
   0.5) avoids the loopy artifacts full normalization creates where waves
   cancel.
4. **Octaves.** Each octave uses the slope left by the previous ones as its
   stripe direction, so gullies branch at an angle. Octave i has wavelength
   `λᵢ = λ₀ / lacunarityⁱ` and depth `aᵢ = a₀ · gainⁱ`.
5. **Fade target and masks.** At flat spots the gradient direction is
   undefined and stripes turn chaotic. The filter blends each octave toward
   a per-point *fade target* (usually −1 at valleys, +1 at peaks) according to
   a mask built from the slope, shaped by `ease_out(t) = 1 − (1 − t)²` rather
   than a square root, which starts less abruptly and avoids visible folds.
6. **Stacked fading.** After each octave the fade target becomes that
   octave's faded gullies and the mask is updated with the new octave's
   ridges and creases. Higher octaves therefore only act where earlier ones
   left room, which keeps the branching pattern crisp instead of muddy.
7. **Straight gullies.** The slope used for the next stripe direction is
   driven by the *sign* of the sine, as if gullies were extruded triangle
   waves, while the output slope stays the real faded derivative. This keeps
   smaller gullies from curling along larger ones instead of branching.
8. **Assumed slope.** The input slope can be partly replaced by a constant
   assumed slope, because the eroded result has a different typical slope
   than the rounded input.
9. **Ridge map.** Running a second copy of the fade target and mask without
   the rounding and gully-weight modifications yields a map that is +1 on
   ridges, −1 on creases, and usable as drainage.

The filter is explicitly a *filter*: it takes any height function and adds
gullies. It does not know about water, area, or time.

### Parameters in the shader

These are the demo's names and starting values. They are domain-relative in
the Shadertoy and must be reparameterized in km (see below).

| Parameter | Demo value | Meaning |
|-----------|------------|---------|
| `EROSION_SCALE` | 0.15 | horizontal and vertical scale of the effect |
| `EROSION_STRENGTH` | 0.22 | magnitude of all octaves, and so of direction changes |
| `EROSION_GULLY_WEIGHT` | 0.5 | 0 sharpens peaks, 1 full gullies; trade with strength |
| `EROSION_DETAIL` | 1.5 | how much higher octaves are restricted to steeper slopes |
| `EROSION_ROUNDING` | (0.1, 0.0, 0.1, 2.0) | ridge rounding, crease rounding, input multiplier, octave multiplier |
| `EROSION_ONSET` | (1.25, 1.25, 2.8, 1.5) | input/octave onset, and the same for the ridge map |
| `EROSION_ASSUMED_SLOPE` | (0.7, 1.0) | assumed slope value and how much to override |
| `EROSION_OCTAVES` | 5 | number of gully octaves |
| `EROSION_LACUNARITY` | 2.0 | wavelength ratio between octaves |
| `EROSION_GAIN` | 0.5 | depth ratio between octaves |
| `EROSION_CELL_SCALE` | 0.7 | cell size relative to the effect scale |
| `EROSION_NORMALIZATION` | 0.5 | degree of stripe normalization |
| `TERRAIN_HEIGHT_OFFSET` | (−0.65, 0.0) | raise/lower bias, and how much to replace it with −fadeTarget |

## Properties that matter for our use

### Octave nesting is exact by construction

Every octave's direction comes from `gullySlope`, its mask from `combiMask`,
and its fade target from the previous octave. Nothing depends on a later
octave. Truncating after k octaves therefore gives exactly the first k
octaves of the fine result, including the ridge map. This is unlike
attenuation, which scales the whole earlier result.

The only thing that can break LOD agreement is the **input**: the base
height, its gradient, and the initial fade target. If those are computed at
the query's band, a coarse query sees a different gradient, the stripes
rotate, and even the first octave differs.

### The input band must be fixed

Recommendation: evaluate the slope and fade target from a fixed band, low
passed at about the coarsest gully scale `λ₀`, independent of the query
spacing. The stripe direction only needs to vary at the scale of the stripe
it orients; finer wobbles are exactly the chaotic-rotation problem the blog
describes. With a fixed input band, LODs agree by construction up to the
omitted octaves.

### The band rule and the scale ladder

Let `λ₀` be the first octave's stripe wavelength, `L = lacunarity`,
`G = gain`, `N = octaves`, and `Δ` the query spacing.

```text
λᵢ  = λ₀ / Lⁱ                    stripe wavelength of octave i
aᵢ  = a₀ · Gⁱ                    depth of octave i
cᵢ  ≈ cellScale · λᵢ            cell size of octave i

include octave i  iff  λᵢ ≥ 2Δ
octaves at Δ:  clamp(floor(log_L(λ₀ / (2Δ))) + 1, 0, N)
```

Example with `λ₀ = 64 km`, `N = 6`, `L = 2`: wavelengths 64, 32, 16, 8, 4,
2 km.

| Query spacing Δ | 2Δ | Octaves included |
|------------------|----|------------------|
| 25 km | 50 km | 64 only |
| 10 km | 20 km | 64, 32 |
| 5 km | 10 km | 64, 32, 16 |
| 2 km | 4 km | 64 to 4 |
| 1 km or finer | 2 km | all six |

Consequences:

- `λ₀` is the **coarsest** feature, not the final resolution. The finest is
  `λ_min = λ₀ / L^(N−1)`; the surface's resolution at a given view is `2Δ`.
- At the 25 km base spacing only the coarsest octave survives. Detail
  appears as the view zooms in, which is where the cost can be afforded.
- Cost grows logarithmically with the LOD ratio: one extra octave per
  doubling of detail.
- To reach honest 250 m detail, `λ_min` must be around 0.5 km: about eight
  octaves from 64 km, or a smaller `λ₀`.

### Band by wavelength, not amplitude

With the default `G = 0.5` and `L = 2`, the slope of an octave,
`aᵢ/λᵢ = (a₀/λ₀)(G·L)ⁱ`, is constant: each octave contributes as much slope
as the first even though its height is `Gⁱ` times smaller. Fine octaves are
nearly invisible in height but fully visible in normals and in the direction
they hand to the next octave. Never band them by height amplitude.

### The cell lattice has its own grain

Cells are the Voronoi-like support the stripes interpolate over. Too small a
cell relative to the stripe gives the grainy look the blog warns about; too
large gives distortion. The practical smallest feature is roughly
`min(λ_min, cellScale·λ_min)`, with `cellScale` around 0.7–1.

### On a sphere

The shader's lattice is 2D (`hash(vec2)`, `floor(p)`). A local tangent chart
per query is wrong: the lattice would shift with the query point and the
pattern would crawl. The recommendation is a **3D cell lattice** evaluated on
the sphere, hashed by integer 3D coordinates with the existing splitmix64
style (`layers/noise.go` already does this for value noise):

- Cells are 3×3×3 neighbors around the query's cell instead of 4×4 (about
  1.7× the work), with the bell weight from the 3D distance.
- Stripe direction is projected into the tangent plane, so the radial
  component only affects the weight.
- No seam, no pole, world-anchored, and identical across tiles.
- The hash and lattice are LOD-independent; only the number of octaves
  changes.

This matches the existing noise philosophy in fengine ("evaluated at points
on the unit sphere, so it has no seam and no pole").

## Parameterization in km

The Shadertoy's units are texture-space fractions of a 1×1 domain, not km.
Do not copy its numbers literally. The port should define its own parameter
set:

| Port parameter | Meaning | Starting point |
|----------------|---------|----------------|
| `gully_wavelength_km` (λ₀) | first octave stripe wavelength | 50–80 km (open) |
| `octaves` (N), `lacunarity` (L), `gain` (G) | scale ladder | 5–6, 2, 0.5 |
| `cell_scale` | cell size / λ | 0.7 |
| `strength_km` (a₀) | depth of the first octave | 0.2–0.5 km (open) |
| `gully_weight`, `detail` | style | 0.5, 1.5 |
| `normalization` | partial normalization | 0.5 |
| `rounding`, `onset`, `assumed_slope` | style, as in the shader | shader defaults |
| `valley_alt_km`, `peak_alt_km` | fade target mapping | from world elevation range |
| `seed` | hash seed | layer seed |

The fade target should come from absolute elevation (yaee elevation plus the
running modifier), available through `Env.Scalar(p, yaee.AttrElevation)`.

## Integration shapes

### fengine

Three options, not yet chosen:

1. **A standalone layer.** A normal `Feature` that generates its own base
   fBm, filters it, and masks the result (e.g. to mountain belts). No core
   changes. It is decorative gullies, not erosion of the actual stack.
2. **A filter entry in the composer.** A new entry kind or interface whose
   `Eval` receives the running field (a prefix view of the stack), computes
   its gradient by finite differences at a fixed step, runs the filter, and
   returns a `Modifier`. This is the faithful "filter any height function"
   behavior. The prefix is evaluated 3–5 times per query, so it costs a
   multiple of the stack at that point.
3. **A post-composition stage.** `Compose` then `Erode` as a separate call.
   Uniform, but it is a second concept consumers must remember.

The artifact already carries the stack JSON, so a layer or filter entry is
queryable by every consumer with no format change. Extra outputs (ridge map,
phase, slope delta) do not fit `Modifier`, whose only channels are `DZ` and
`Influence`; the proposed oracle channel in the layer contract §9 is their
future home. Until then, `Influence` can carry the gully mask for display.

**Gully paths.** The filter naturally yields a phase field and its gradient
(`sideDir`); a path set is a derived, discrete, LOD-dependent product.
Extracted paths can stop halfway down a slope, as the blog itself notes. The
recommended contract is the implicit field (gully mask, ridge map, phase),
with path extraction as a separate consumer. The erosion and simulation
modules may use or ignore the paths without the field lying.

### planet-viewer prototype

Prototype the look in the existing fragment shader before touching fengine:

- `hash`, `PhacelleNoise`, and `ErosionFilter` are already GLSL; the
  raymarcher, packing, and tone mapping are dropped.
- Height is `vHeight` in km; the height gradient can be recovered from the
  existing surface normal (`terrainNormal` from `dFdx/dFdy` of world
  position): in the tangent frame the gradient is the tangential part over
  the radial part.
- Evaluate noise from the world-anchored unit direction, not from the mixed
  local/globe position, so both camera modes show the same pattern.
- Gate at tile level by spacing: run only the octaves with `λᵢ ≥ 2Δ`, and
  early-out when none qualify. A tile-level gate can pop at tile borders;
  fade over one or two LOD steps if it does.
- Expose the parameters as uniforms with tuner sliders.

Risks:

- **Faceted gradient.** `dFdx(vHeight)` is constant per triangle, so the
  stripe direction is piecewise constant. At high zoom triangles are small
  relative to λ₀ and it should not show; at low zoom the effect is gated
  anyway. If it shows, the upgrade is an offscreen pass over the tile height
  grid as a texture, which mirrors the Shadertoy's Buffer A.
- **Performance.** 27 cells × octaves per fragment. The Shadertoy runs 16
  cells × 5 octaves at 1080p on a GPU, so this is ~1.7× that: fine on a
  discrete GPU, painful on integrated. The tile gate and a toggle keep it
  contained.

The prototype is valuable beyond convenience: the viewer already renders the
final composed surface, so it is literally the "filter the real stack"
configuration that is awkward in fengine today. It tunes the parameters and
the look before the composer plumbing exists.

### erosion and simulation

The erosion and simulation modules consume the prior as a starting surface for
their drainage and erosion stages, or ignore it. The prior is upstream: it
cannot use the drainage network, only precondition it. Boundary conditions
between regions simulated at different resolutions come for free from the
continuous function.

## Cost envelope

Rough estimates, to be measured:

- ~5–10 µs per Go query for 5 octaves (27 cells each), versus ~1.3 µs for
  the current full nine-layer stack.
- Streaming and parallel: no checkpoint, no memory ceiling. A 1 km global
  pass is about 500M queries: tens of minutes single-threaded, minutes on
  many cores, with zero stored bytes.
- The viewer pays per fragment; the tile gate keeps it to high zoom.

## Decisions so far

| Decision | State |
|----------|-------|
| Function-based erosion in fengine, upstream of the erosion and simulation modules | Decided |
| Erosion prior, not a replacement for simulation | Decided |
| Prototype in the planet-viewer shader first, tune, then port to Go | Decided |
| Tile-level LOD gate for the prototype | Decided; revisit if it pops |
| Queryable data required | Decided |
| 3D cell lattice on the sphere | Recommended |
| Fixed input band at ~λ₀ for LOD stability | Recommended |
| λ₀ 50–80 km, 5–6 octaves | Starting point, open |
| Discretely extracted gully paths as contract | Not recommended; field first |
| Standalone layer vs composer filter entry vs post-stage | Open |
| Net-negative or zero-mean output bias | Open |
| Exact parameter defaults | Open; tune in the shader |

## Licensing

The Phacelle noise and erosion filter are MPL-2.0 (file-level copyleft). A
port must keep the notices and attribution on the ported files. MPL-2.0 §3.3
allows distribution inside a larger work under a secondary license such as
AGPL-3.0 unless the source is marked incompatible with secondary licenses;
confirm before release. The rest of this repository is
AGPL-3.0-or-later.

## References

- R. S. Johansen, *Fast and Gorgeous Erosion Filter*, 2026.
  <https://blog.runevision.com/2026/03/fast-and-gorgeous-erosion-filter.html>
- R. S. Johansen, *Advanced Terrain Erosion Filter* (Shadertoy, MPL-2.0).
  <https://www.shadertoy.com/view/wXcfWn>
- R. S. Johansen, *Phacelle Noise: cheap directional noise*, 2026.
  <https://blog.runevision.com/2026/01/phacelle-cheap-directional-noise.html>
- C. John, *Eroded Terrain Noise*. <https://www.shadertoy.com/view/MtGcWh>
- F. Westin (Fewes), *Terrain Erosion Noise*.
  <https://www.shadertoy.com/view/7ljcRW>
- R. S. Johansen, *Clean Terrain Erosion Filter*.
  <https://www.shadertoy.com/view/33cXW8>
- R. S. Johansen, *Mouse-Paint Eroded Mountains*.
  <https://www.shadertoy.com/view/sf23W1>
- [project vision](../../../docs/vision.md),
  [erosion plan](../../../erosion/PLAN.md).
- In this directory: [01-mountain-belt.md](01-mountain-belt.md) covers the
  same filter as a belt-scale gully texture; this document covers it as a
  global prior.
