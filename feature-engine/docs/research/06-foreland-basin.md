# 06 Foreland basin

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

A foreland basin is an elongate sedimentary basin that lies next to and parallel with an orogenic belt, created mainly by downward flexure of the lithosphere under the belt's load. In a height field it is a one-sided trough with a small positive rim (the forebulge) and, beyond that, a shallow outer sag (the back-bulge). It is not a symmetric crater or a plain Gaussian depression.

This document records external methods for generating the shape. It does not describe any existing implementation in this repository.

## What it is and its components

Terminology follows the glossary and the standard foreland-basin-system division into four depozones (DeCelles and Giles, as summarised by [Wikipedia](https://en.wikipedia.org/wiki/Foreland_basin) and [Booth, 2000](https://livrepository.liverpool.ac.uk/3175327/1/367069.pdf)).

| Depozone | Position relative to the thrust front | Sign in a height field | Typical scale | Notes |
|---|---|---|---|---|
| Wedge-top | On or behind the active thrust front | Mixed, small | 10-100 km | Piggyback basins, coarse fill, cut by unconformities. Optional. |
| Foredeep | Outboard of the front, from the front to the first zero crossing | Negative, deepest near the front | 100-300 km wide; 1-10 km of fill | The main trough. Asymmetric: thickens toward the thrust front. |
| Forebulge | Beyond the foredeep | Positive | 60-470 km wide; 10-500 m high | The flexural rim. May be eroded, submerged, or buried. |
| Back-bulge | Beyond the forebulge | Shallow negative | 100-500 km wide; 0.1-1 km deep | Optional. Tapers toward the craton. |

Two settings exist and both are plausible in a fantasy world:

- **Peripheral (pro-) foreland**: on the underthrusting plate, in front of a collision belt. Associated with Himalaya-type orogeny.
- **Retroarc foreland**: on the overriding plate, behind a subduction-related arc. Associated with Andes-type orogeny. Retroarc basins can be up to about 1500 km wide from the thrust front ([Booth, 2000](https://livrepository.liverpool.ac.uk/3175327/1/367069.pdf)).

The depozone widths are model- and setting-dependent; the table gives order-of-magnitude ranges, not one shape. Booth (2000) gives the forebulge width (60-470 km) and the retroarc system width (up to 1500 km); Strecker et al. (2012) place a forebulge about 450 km from the front of the Andean orogenic wedge in one example.

### The flexural profile

For a thin elastic plate of flexural rigidity `D` floating on a fluid mantle, with a line load `V0` (N/m):

```text
D     = E * Te^3 / (12 * (1 - nu^2))          N m
alpha = (4 * D / (drho * g))^(1/4)             m      (one-dimensional)
drho  = rho_mantle - rho_fill                 kg/m^3
```

`Te` is the effective elastic thickness, `E` Young's modulus (about 70 GPa), `nu` Poisson's ratio (about 0.25), `g` gravity, and `rho_fill` the density of whatever fills the deflection (air, water, or sediment).

The continuous-plate deflection, with `w` positive downward ([Sandwell, 2001](https://topex.ucsd.edu/geodynamics/12flexure.pdf); [Angevine et al., 1990](https://pages.uoregon.edu/rdorsey/BasinAnalysis/AngevineEtal1990/Chapt%205%20Flexure.pdf)):

```text
w(x) = (V0 * alpha^3 / (8 D)) * exp(-x/alpha) * (cos(x/alpha) + sin(x/alpha)),  x >= 0
```

The broken-plate (free-hinge) deflection:

```text
w(x) = (V0 * alpha^3 / (4 D)) * exp(-x/alpha) * cos(x/alpha),  x >= 0
```

Landmarks, normalised to the maximum deflection `w0`:

| Landmark | Continuous plate | Broken plate |
|---|---|---|
| `w0` at `x = 0` | `V0 alpha^3 / (8 D)` | `V0 alpha^3 / (4 D)` = 2x continuous |
| First zero crossing | `3*pi*alpha/4` (2.356 alpha) | `pi*alpha/2` (1.571 alpha) |
| Forebulge crest | `pi*alpha` (3.142 alpha) | `3*pi*alpha/4` (2.356 alpha) |
| Forebulge amplitude | `-exp(-pi) w0` = -0.0432 w0 | `-0.0670 w0` (of its own `w0`, which is twice as deep for the same load) |
| Second zero crossing | `7*pi*alpha/4` (5.498 alpha) | `3*pi*alpha/2` (4.712 alpha) |
| Back-bulge crest | `2*pi*alpha`, `+0.00187 w0` | `7*pi*alpha/4`, `+0.00289 w0` |

In height-field convention `DZ = -w`: the trough is negative and the forebulge positive. `w` is positive downward throughout this document.

Useful derived values for `E = 70 GPa`, `nu = 0.25`, `rho_mantle = 3300 kg/m^3`, `g = 9.8 m/s^2` (computed from the formula, not quoted from a source):

| `Te` (km) | `D` (N m) | `alpha` air, fill 0 | `alpha` water, 1000 | `alpha` sediment, 2500 | `alpha` crust, 2800 |
|---|---|---|---|---|---|
| 10 | 6.22e21 | 29.6 | 32.4 | 42.2 | 47.5 |
| 20 | 4.98e22 | 49.8 | 54.5 | 71.0 | 79.8 |
| 25 | 9.72e22 | 58.9 | 64.4 | 83.9 | 94.4 |
| 30 | 1.68e23 | 67.5 | 73.9 | 96.2 | 108.2 |
| 40 | 3.98e23 | 83.8 | 91.7 | 119.4 | 134.3 |
| 50 | 7.78e23 | 99.0 | 108.4 | 141.1 | 158.7 |

The `alpha` columns are in km; `D` is in N m. The same `Te` gives a 1.4x wider basin when filled with sediment rather than air. For continental forelands use the sediment or crust column; using air underestimates width.

### Load to depth

A topographic load of height `h` and density `rho_c` over a width `L` is approximately the line load `V0 = rho_c * g * h * L` (N/m), from [Angevine et al., 1990](https://pages.uoregon.edu/rdorsey/BasinAnalysis/AngevineEtal1990/Chapt%205%20Flexure.pdf) eq. 5.4. Example: `h = 2 km`, `L = 150 km`, `rho_c = 2800`, `alpha = 84 km`, `D = 9.72e22` gives `w0 = 6.3 km`. A 1-3 km high, 100-200 km wide load therefore produces a multi-kilometre basin without arbitrary depth parameters.

### Periodic-load response

For a load of wavelength `lambda`, the deflection is ([Turcotte and Schubert](https://geosci.uchicago.edu/~kite/doc/Geodynamics_Turcotte_Schubert_ch_3.pdf), eq. 3.111):

```text
w0 / h0 = 1 / (rho_mantle/rho_c - 1 + D*(2*pi/lambda)^4 / (rho_c*g))
```

The degree of compensation is `C = (rho_m - rho_c) / (rho_m - rho_c + D*(2*pi/lambda)^4/g)`. `C = 0.5` at `lambda = 2*pi*(D/(drho*g))^(1/4) = 2*pi*alpha_2D`, with `alpha_2D = alpha_1D/sqrt(2)`. For `Te = 25 km`, `rho_c = 2800`, `C = 0.5` at `lambda = 420 km`. Short-wavelength loads are supported by the plate; long-wavelength loads are compensated.

## Generation methods

No public terrain-generation system found in this search implements a foreland basin as a named primitive. The methods below are the reproducible pieces: flexure solvers from geophysics, closed-form kernels, empirical depozone profiles, and standard field primitives for placement.

| ID | Method | Detail scale | Query cost | LOD suitability |
|---|---|---|---|---|
| M1 | Analytical line-load flexure | 100-600 km | O(1) per load | Excellent: smooth, band-limited |
| M2 | Load convolution / 2D point loads | 100-600 km | O(k) per query, k loads | Excellent |
| M3 | Spectral (wavenumber) flexure | Global | O(n log n) once | Good: bake, then interpolate |
| M4 | Finite-difference flexure | Global or regional | O(n) per solve | Pack-time only |
| M5 | Empirical depozone profile | 50-500 km | O(1) | Excellent |
| M6 | Two-band subsidence (flexure + dynamic) | 500-2000 km | O(1) | Excellent: nested bands |
| M7 | Sedimentary fill | 10-200 km | O(1) or O(n) | Query-time O(1) form preferred |
| M8 | Mask, distance field, domain warp | 10-500 km | O(octaves) | Excellent with per-octave bands |

### M1. Analytical line-load flexure

- **Produces**: a smooth one-sided trough, a forebulge at `pi*alpha`, and a weak back-bulge at `2*pi*alpha`. The shape is exact for a constant `Te` and a line load. Detail is limited by `alpha`: no fill, faults, fans, or strata.
- **Inputs**: distance `x` from the load, `alpha` (or `D` and `drho`), `w0` (or `V0`), and a flag for continuous versus broken plate.
- **Parameters**: `alpha` 20-300 km (typical 30-160), `Te` 5-80 km (typical 10-50), `rho_fill` 0-2800, `w0` 1-8 km. Forebulge amplitude is fixed at 4.3% (continuous) or 6.7% (broken) of the profile's own `w0`; do not set it independently if physical consistency matters.
- **Cost and LOD**: one `exp`, one `sin`, one `cos` per load per query. Truncate at `x = 2*pi*alpha` (the residual is `0.19%` of `w0`), so the bounding cap is `2*pi*alpha` beyond the load. The shortest significant wavelength is about `2*pi*alpha`; the feature can be dropped when `2*spacing > 2*pi*alpha`.
- **Code and links**: [Sandwell's notes](https://topex.ucsd.edu/geodynamics/12flexure.pdf) give the derivation; [Angevine et al., 1990](https://pages.uoregon.edu/rdorsey/BasinAnalysis/AngevineEtal1990/Chapt%205%20Flexure.pdf) give eqs. 5.6-5.8, the broken-plate comparison, and the sediment-load correction.

### M2. Load convolution and 2D point-load superposition

- **Produces**: the deflection of an arbitrary load distribution, by summing the kernel over the load. A thrust wedge becomes a few line loads or a grid of point loads. This is the most realistic method here for the asymmetric, flat-floored foredeep under a broad load.
- **Inputs**: a load field `q(x, y)` (Pa) or a set of line/point loads, `Te`, `rho_fill`, and boundary conditions.
- **Parameters**: load height `h` 1-4 km, load width `L` 50-300 km, `Te` 10-50 km. A rectangular load of half-width `L` has the closed form of [Angevine et al., 1990](https://pages.uoregon.edu/rdorsey/BasinAnalysis/AngevineEtal1990/Chapt%205%20Flexure.pdf) eqs. 5.21-5.22; for `L > 1.5 alpha` the centre is locally compensated while the edge is only half compensated.
- **Cost and LOD**: `O(k)` kernels per query for `k` line loads (use 2-4), or one precomputed mask convolution. The 2D point-load kernel is `w(r) = q * alpha_2D^2 / (2*pi*D) * kei(r/alpha_2D)` with `alpha_2D = (D/(drho*g))^(1/4)` ([Wickert, 2016](https://publishup.uni-potsdam.de/files/40836/pmnr498.pdf)). `kei` is a Kelvin function; precompute a radial table and interpolate.
- **Code and links**: [gFlex](https://github.com/awickert/gFlex) implements analytical superposition (`sas`, `sas_ng`), finite differences, and spectral solutions with several boundary conditions. [tAo](https://github.com/danigeos/tao-geo) solves flexure and foreland-basin formation in cross-section. [Wickert, 2016](https://publishup.uni-potsdam.de/files/40836/pmnr498.pdf) documents the kernels and the 1D/2D parameter difference.

### M3. Spectral (wavenumber-domain) flexure

- **Produces**: the deflection for a given load in one global transform, exact for constant `Te` and periodic boundaries. It naturally separates wavelengths, which matches a band-limited LOD model.
- **Inputs**: a gridded or spherical-harmonic load, `D`, `drho`, and a transform.
- **Parameters**: same as M2; the response is `1 / (D*k^4 + drho*g)` per wavenumber `k`, i.e. `C(lambda)` above.
- **Cost and LOD**: `O(n log n)` on a grid. A full spherical-harmonic transform is heavier still. Not a per-query method: bake the low-passed result per band and interpolate. Each band is an independent additive term, so LOD nesting is exact.
- **Code and links**: [gFlex](https://github.com/awickert/gFlex) has an `fft` method; [Turcotte and Schubert](https://geosci.uchicago.edu/~kite/doc/Geodynamics_Turcotte_Schubert_ch_3.pdf) §3.14 gives the periodic-load response. On a sphere, a local tangent-plane transform is adequate because the flexural wavelength (100-600 km) is much smaller than the radius: the curvature error is about `(lambda/(2R))^2`, under 1% at `lambda = 600 km`.

### M4. Finite-difference flexure solve

- **Produces**: deflection for a spatially variable `Te`, an arbitrary load, and mixed boundary conditions, including a broken plate, a clamped edge, a mirror plane, or periodic wrap. It is the most general solver and the least useful at query time.
- **Inputs**: a grid or mesh, `Te(x, y)`, load, boundary conditions, and `drho`.
- **Parameters**: as a rule of thumb, grid spacing at most `alpha/10`; gFlex warns when the nearest load is within one flexural wavelength of a clamped boundary, which suppresses the forebulge. `Te` 5-80 km.
- **Cost and LOD**: one global solve, seconds on a laptop for moderate grids ([Wickert, 2016](https://publishup.uni-potsdam.de/files/40836/pmnr498.pdf)). Bake the result to a mask or a low-order noise fit; do not solve per query.
- **Code and links**: [gFlex](https://github.com/awickert/gFlex), [tAo](https://github.com/danigeos/tao-geo), and the gFlex paper for boundary-condition semantics.

### M5. Empirical depozone profile

- **Produces**: a readable, asymmetric basin silhouette with an explicit foredeep floor, a forebulge, and a back-bulge, without solving any differential equation. Detail is whatever the control points allow, typically 50-500 km.
- **Inputs**: signed distance `d` from the thrust front, along-strike coordinate `s`, and a set of control points.
- **Parameters**: `depth` 2-8 km, foredeep width `W` (first zero) 100-400 km, forebulge distance `W_b` typically `W + 0.2-0.3 alpha`, forebulge height 0.05-0.5 km, back-bulge depth 0.1-1 km, back-bulge width 100-500 km. Interpolate with a monotone cubic Hermite through `(0, -depth)`, `(0.3 W, -0.85 depth)`, `(0.7 W, -0.35 depth)`, `(W, 0)`, `(W_b, +bulge)`, `(W_bb, -back)`, `(W_end, 0)`; the control points encode the steep proximal and gentle distal sides.
- **Cost and LOD**: `O(1)`. The profile has a shortest wavelength of order `W`; declare it and drop the forebulge first at coarse LOD.
- **Code and links**: the depozone geometry is from [Wikipedia](https://en.wikipedia.org/wiki/Foreland_basin) and [Booth, 2000](https://livrepository.liverpool.ac.uk/3175327/1/367069.pdf); the monotone interpolation is standard. No public code implements this profile as a terrain primitive.

### M6. Two-band subsidence

- **Produces**: the long-wavelength part of a foreland basin, which outlives the flexural trough. Booth (2000) separates a short-wavelength thrust-load component from a long-wavelength dynamic-topography component, with an observed bound of about 1000 m amplitude at 2000 km wavelength for the Western Interior Basin, and about 1250 km for the Venezuelan basin.
- **Inputs**: distance from the orogen centroid, amplitude, wavelength.
- **Parameters**: amplitude 0.3-1.5 km, full wavelength 1000-2500 km. A compact cosine bump is convenient:
```text
sag(r) = -amp * 0.5 * (1 + cos(pi*r/(W/2))),  0 <= r < W/2,  else 0
```
- **Cost and LOD**: `O(1)`, with an exact shortest wavelength `W`. Survives to `spacing = W/2`, so it is visible at continental LOD even when the flexural foredeep has been dropped.
- **Code and links**: [Booth, 2000](https://livrepository.liverpool.ac.uk/3175327/1/367069.pdf), abstract and chapter 2.

### M7. Sedimentary fill

- **Produces**: the difference between the tectonic deflection and the surface. Underfilled: a lake or sea floor at the deflection. Overfilled: a flat alluvial plain at or near the surrounding datum. Prograding clinoforms and onlap are stratigraphic detail below the resolution of a 25 km base world.
- **Inputs**: the tectonic profile `w(d)`, a fill fraction `f`, and an optional fill capacity.
- **Parameters**: `f` 0-1; `f = 0` gives the bare deflection, `f = 1` fills to datum. A simple O(1) surface, in height convention:
```text
z_tect(d) = -w(d)                                  (negative in the basin)
z(d)      = max(z_tect(d), -(1 - f) * max_depth)
```
- **Cost and LOD**: `O(1)`. Diffusion-based fill is `O(n)` iterative and belongs at pack time; [Paola, 2000](https://pages.uoregon.edu/rdorsey/BasinAnalysis/BasinPapers/Paola_2000.pdf) reviews dynamic basin-filling models.
- **Code and links**: [Paola, 2000](https://pages.uoregon.edu/rdorsey/BasinAnalysis/BasinPapers/Paola_2000.pdf); the underfilled/overfilled terminology is in [Wikipedia](https://en.wikipedia.org/wiki/Foreland_basin).

### M8. Mask, distance field, and domain warp

- **Produces**: the placement and irregularity of the basin: an axis that follows a collision front, an along-strike extent, a wavy boundary, and floor roughness. Detail scale is set by the noise and warp sizes, from 10 to 500 km.
- **Inputs**: a front polyline or great-circle arc, unit directions, and a seeded noise field.
- **Parameters**: warp amplitude 20-150 km, warp feature size 200-800 km, floor roughness 5-20% of depth, along-strike modulation 10-40%.
- **Cost and LOD**: a nearest-point search on `K` segments is `O(K)` (keep `K <= 32`); each noise octave is `O(1)` and band-limited by its own wavelength. Use `sdSegment` for a planar approximation ([Quilez, 2D distance functions](https://iquilezles.org/articles/distfunctions2d/)) and domain warping before evaluating the profile ([Quilez, warping](https://iquilezles.org/articles/warp/)). Noise composition and octave normalisation are covered by [Red Blob Games](https://www.redblobgames.com/maps/terrain-from-noise/).
- **Code and links**: [Quilez, warping](https://iquilezles.org/articles/warp/), [Quilez, 2D SDFs](https://iquilezles.org/articles/distfunctions2d/), [Red Blob Games](https://www.redblobgames.com/maps/terrain-from-noise/).

## Practical notes

### Parameter ranges

| Parameter | Default | Range | Unit | Meaning |
|---|---|---|---|---|
| `depth_km` | 3 | 0.5-8 | km | Maximum tectonic deflection |
| `flexural_parameter_km` | 85 | 20-300 | km | `alpha`; 85 corresponds to `Te` about 25 km with sediment fill |
| `elastic_thickness_km` | 25 | 5-80 | km | Alternative to `alpha`; `alpha` is derived from it |
| `fill_density_kg_m3` | 2500 | 0-2800 | kg/m^3 | Density of the basin fill in `drho` |
| `forebulge_ratio` | 0.043 | 0-0.10 | - | Forebulge height / depth; 0 disables it |
| `backbulge_ratio` | 0.002 | 0-0.02 | - | Back-bulge depth / depth |
| `offset_fraction` | 0.5 | 0-2 | x event radius | Distance from the collision centroid to the trough axis |
| `half_length_factor` | 1.5 | 0.5-5 | x event radius | Along-strike half-length; the result is clamped to 100-2500 km |
| `taper` | 0.25 | 0.05-0.5 | fraction | Along-strike fade as a fraction of half-length |
| `fill` | 0.5 | 0-1 | - | 0 bare deflection, 1 filled to datum |
| `coast_fade_km` | 100 | 0-500 | km | Fade of the basin near a coastline |
| `max_age_my` | 200 | 0-500 | My | Age at which an event's basin fades; 0 never fades |
| `max_depth_km` | 8 | 1-15 | km | Hard cap after combining events |
| `events` | 4 | 0-16 | count | Maximum collision events used |
| `depth_scale` | 1 | 0-2 | - | Multiplier on `PeakSurge`; 0 uses `depth_km` |
| `side` | -1 | -1 or +1 | - | Basin side when no orogen mask can choose |
| `fact_depth_km` | 0.2 | 0-2 | km | Depth below which a sample belongs to the trough fact |
| `roughness` | 0.2 | 0-1 | share | Noise amplitude as a fraction of depth |
| `feature_size_km` | 300 | 50-2000 | km | Noise feature size |
| `dynamic_sag_km` | 0 | 0-1.5 | km | Optional long-wavelength subsidence |
| `dynamic_sag_width_km` | 2000 | 500-4000 | km | Full wavelength of the sag |

### Pitfalls

- **Sign**: geophysics uses `w` positive downward. A height-field modifier is positive up. Convert once (`DZ = -w`) and never mix the two inside one function.
- **Density contrast**: `alpha` changes by 1.4x between air and sediment fill. Using air for a sediment-filled continental basin makes it too narrow and too deep. State `rho_fill` in every parameter set.
- **Proximal slope**: the continuous elastic profile has zero slope at the load, so it cannot make the steep thrust-front hinge. Use the broken-plate form, a rectangular-load solution, or 2-4 superposed line loads across the wedge. The continuous profile's steepest slope is about `0.64/alpha` (0.8% at `alpha = 85 km`), the broken plate's is `1/alpha` (1.2%); over 25 km that is only 0.19-0.29 km, while a real thrust front can be a fault scarp.
- **Over-deepening**: summing overlapping events doubles the depth. Take the minimum (deepest) trough and the maximum forebulge over events, then clamp to `max_depth_km`.
- **Over-shooting the rim**: the forebulge is only 4.3% of the trough for one line load. Constructive interference of two loads can double it ([Angevine et al., 1990](https://pages.uoregon.edu/rdorsey/BasinAnalysis/AngevineEtal1990/Chapt%205%20Flexure.pdf)); do not also multiply it by an independent large amplitude.
- **Cutting the mountain**: the analytic trough is deepest at the load, which would lower the orogen itself. Multiply by `1 - orogen_influence`, or start the profile at the thrust front.
- **Closed rim**: a full forebulge plus back-bulge can enclose the basin and make a lake. That is plausible (a filled foredeep may be a lake or sea) but must be a choice, not an accident. Set `forebulge_ratio = 0` for an open basin.
- **Coast and crust**: a continental foreland basin placed on oceanic crust becomes a trench. Mask to continental crust, with a fade if a marine foredeep at the margin is wanted.
- **Seams**: the along-strike window must go smoothly to zero at both ends. If the front is a closed loop, the arc-length parameter wraps; use a periodic window or, better, an event footprint mask rather than a global loop coordinate.
- **Poles**: build the local frame from the centroid and the convergence direction, never from latitude/longitude. At a pole the east/north frame is undefined.
- **Aliasing**: truncate the kernel at `2*pi*alpha` (0.19% residual) or `3*pi*alpha` (0.01%). Drop the forebulge before the trough at coarse LOD; it is the finest part of the profile.
- **Fill versus deflection**: the surface is not the tectonic depth. A 5 km deflection filled to the brim is a flat plain. Expose both.
- **Numerical**: clamp dot products to `[-1, 1]` before `acos`, renormalise directions after rotations, and treat `sign(0)` on the basin axis as inside the profile.
- **Determinism**: sort collision events by time and then by area; never rely on map order. Noise comes from the seed, not the clock.

### Composition

- Add the basin after the orogen and plateau layers. `Add` is commutative, so only `Attenuate` entries care about order.
- To suppress the orogen's toe under the basin, insert an `Attenuate` entry that uses the basin's influence as its mask, before the basin's own `Add` entry. Do not attenuate after adding the trough with the same mask, or the trough cuts itself.
- Do not attenuate the basin by the orogen mask after the fact if the mask was already applied inside the feature; that squares the falloff.
- Keep the forebulge as a separate band or a separate stack entry if a coarse LOD must show the trough without the rim.
- If a lake or sea is wanted, that belongs to the client's water model, not to this height layer. The layer only produces the floor below the datum.

### LOD

Every component declares its own shortest wavelength:

| Component | Shortest wavelength | Included when |
|---|---|---|
| Flexural foredeep | about `2*pi*alpha` | `2*spacing <= 2*pi*alpha` |
| Forebulge | about `pi*alpha` (conservative; its crest-to-zero distance is `0.785*alpha`) | `2*spacing <= pi*alpha` |
| Back-bulge | about `pi*alpha` | as forebulge |
| Dynamic sag | `W` (1000-4000 km) | `2*spacing <= W` |
| Floor noise octave | its feature size | per octave |

The forebulge and back-bulge declarations are conservative, not exact spectral cutoffs; dropping them before the trough is a stylistic choice that keeps the silhouette readable at coarse LOD. The analytic profile is not octave-based, so apply the band test per component before summing; the sum is then linear and LOD levels nest exactly. The non-linear steps (clamping, `fill`'s `max`) come after the band filter.

## What yaee gives us to anchor it

The readiness assessment is the authority here, not this document.

- **Strict non-mesh verdict: insufficient** (`tectonic-feature-generation-readiness.md` §6). `COLL` aggregate context and global config parameters do not establish a basin, a depocenter, or a flexural state.
- **With `SMPL`/`TRIS` spatial registration: partial cue only for a candidate basin area** (same file, addendum row 6). A collision/orogeny zone compared with a YAEE elevation low is a hypothesis trigger. Elevation must not be copied as terrain or treated as proof of a foreland basin.
- **Missing**, per the same entry: orogenic load history and distribution, lithospheric flexural rigidity, load migration, subsidence and forebulge response, sediment supply/grain size/accumulation, water level, burial, and preservation. No basin geometry, depocenter, or stratigraphy is recorded.

Resolution: at yaee's default 25 km sample spacing (`Config.SampleSpacing`), the foredeep (100-300 km) spans 4-12 samples, the forebulge (60-470 km) 2-19 samples, and `alpha` (30-160 km) 1-6 samples. A flexural parameter below about 50 km, or a forebulge narrower than about 100 km, is at or below the base world's resolution; widen or drop it. The flexural shape itself is a hundreds-of-kilometres landform and is fully representable at the default resolution.

Cues that exist, and how they can enter this feature:

| Cue | Field | Use | Limit |
|---|---|---|---|
| Collision centroid | `COLL.Centroid` | Axis centre of the basin | Zero for a globe-encircling terrane; skip |
| Convergence direction | `COLL.ConvergenceDirection` | Cross-axis direction; chooses the side | Zero when undefined; carries no plate polarity |
| Influence radius | `COLL.InfluenceRadius` | Along-strike half-length; offset scale | Event scalar, at most `CollisionDistance`, not a basin width |
| Peak surge | `COLL.PeakSurge` | Optional depth scale | Uplift height, not subsidence |
| Terrane area | `COLL.Area` | Event weight and equivalent radius `sqrt(A/pi)` | Terrane area, not basin area |
| Event time | `COLL.Time` | Age fade, optional migration | Event time, not basin age |
| Footprint influence | `COLL.Samples[].Influence` | Orogen mask that keeps the trough off the mountain | Surviving footprint, not an outline |
| Footprint fold vector | `COLL.Samples[].FoldDirection` | Refine the axis direction | Per sample, not ordered |
| Orogeny type and age | `ATTR.orogeny_type`, `orogeny_age` | Andean (retroarc) versus Himalayan (peripheral) setting; fade | Latest classification only |
| Fold direction | `ATTR.fold_direction` | Axis orientation when convergence is undefined | Direction only |
| Crust type | `ATTR.crust_type` | Continental mask | A label, not a basin indicator |
| Crust thickness | `ATTR.thickness` | Optional depth or flexural-strength scale | Not flexural rigidity |
| Plate label | `ATTR.plate` | Side and adjacency, with `PLAT` | Final labels only |
| Subduction front | `SFRN` | Secondary anchor for a retroarc basin behind the front | One-step snapshot, no arc position |
| Collision parameters | `META/config`: `collision_distance_km`, `collision_coefficient_per_km`, `max_continental_elevation_km`, `duration_my` | Caps and scales | Model settings, not evidence of an event |
| Elevation | `ATTR.elevation` | Only a hypothesis trigger or a soft cap | Never a terrain base |

A practical anchor rule, all deterministic:

```text
for each COLL event with |Centroid| = 1:
    c   = Centroid
    u   = normalize(ConvergenceDirection projected onto the tangent plane at c)
    a   = normalize(cross(c, u))            // basin axis direction
    R   = InfluenceRadius                  // km
    L   = clamp(1.5 R, 300, 1500)           // along-strike half-length, km
    off = clamp(offset_fraction R, 0, CollisionDistance)
    side = sign chosen so that the orogen footprint at c + side*off*u is smaller
    centre = rotate c by side*off/Radius around axis a
```

If `u` is zero, use the mean `FoldDirection` of the event's samples projected to the tangent plane, or skip the event. If the event has no surviving samples and no orogeny mask, `side` is a user parameter (default `-1`), not an inference.

## Recommended approach for feature-engine

Two additive components, in one feature or two stack entries:

1. `foreland_flexure`: the anchored M1/M2 trough, with the forebulge and optional back-bulge.
2. `foreland_sag`: the optional M6 long-wavelength subsidence, off by default.

This keeps the flexural band (100-600 km) separate from the dynamic band (1000-4000 km), so each can be dropped independently at coarse LOD. Both are additive, so LOD nesting is exact.

### Algorithm

1. **Collect events.** Take up to `events` (default 4) `COLL` records with a unit `Centroid`, sorted by increasing age (oldest first) and then by decreasing `Area`. Skip records with a zero centroid.
2. **Build a frame per event.** `c`, `u`, `a` as above. Store `c`, `a`, `u`, `side`, `L`, `off`, `depth`, `age_weight`.
3. **Choose the side.** If an orogen mask is available (interpolated `COLL.Samples[].Influence`, or `orogeny_type` matching the event setting), evaluate it at `c + off*u` and `c - off*u` and take the smaller. Ties, and the no-mask case, use the `side` parameter.
4. **Depth.** If `PeakSurge > 0`, `depth = clamp(depth_scale * PeakSurge, 0.5, depth_max)`; otherwise `depth = depth_km`. `PeakSurge` is already a kilometre height.
5. **Age weight.** `max(0, 1 - (Config.Duration - Time)/max_age_my)`, or 1 when `max_age_my = 0`.
6. **Distance.** For query `p`:
   - `n = normalize(cross(c, a))` is the plane normal of the axis great circle.
   - `p_perp = normalize(p - (p.n) n)`.
   - `s = Radius * atan2(p_perp.a, p_perp.c)`, clamped to `[-L, L]`.
   - `q = normalize(c*cos(s/Radius) + a*sin(s/Radius))` is the nearest axis point.
   - `d = Radius * angle(p, q)` in km.
   - `lateral = sign(p.u)`; the profile applies only when `lateral = side`.
7. **Along-strike window.** `window = smoothstep(0, 1, (L - |s|) / (taper*L))`.
8. **Profile.** From M1 or M2, split the profile into `trough(d) <= 0` and `bulge(d) >= 0`. Multiply both by `window * age_weight * coast * (1 - orogen)`.
9. **Combine events.** `trough = min over events(trough)`, `bulge = max over events(bulge)`, `Influence = max over events(mask)`.
10. **Fill and clamp.** Apply M7, then `DZ = max(trough + bulge, -max_depth_km)`.
11. **Band limit.** Drop each component whose shortest wavelength is below `2*SpacingKm` before summing.

### Suggested defaults

`depth_km = 3`, `flexural_parameter_km = 85`, `forebulge_ratio = 0.043`, `backbulge_ratio = 0.002`, `offset_fraction = 0.5`, `half_length_factor = 1.5`, `taper = 0.25`, `fill = 0.5`, `coast_fade_km = 100`, `max_age_my = 200`, `max_depth_km = 8`, `roughness = 0.2`, `feature_size_km = 300`, `dynamic_sag_km = 0`.

These give a 3 km trough, a 200 km half-width to the first zero, a 267 km forebulge distance, and a 0.13 km forebulge.

### Bounds and scale

- `Bounds`: cap around the mean event centre with radius `max(L + 2*pi*alpha + off + margin)`, or `dynamic_sag_width/2` if that is larger.
- `ScaleKm`: `2*pi*alpha` for the flexure component, `pi*alpha` for the forebulge sub-component, `dynamic_sag_width` for the sag. A single feature holding several components returns the smallest, so the coarsest limit wins; splitting them into separate stack entries lets each survive on its own.
- `Influence`: the normalised trough envelope `max(-w/depth)` after masks, in `[0, 1]`. It is 0 outside the cap.

### Facts

- Trough region: connected samples with `DZ < -fact_depth_km` (default 0.2). Record min/max, area, centroid, and the adjacent forebulge region.
- Forebulge region: connected samples with `DZ > +0.02 km` that touch the trough's halo.
- Back-bulge region: the next negative region beyond the forebulge, if any.
- IDs from feature type, seed, and the lowest sample index, as the artifact specification requires.

### Tests

- Landmarks of the 1D kernel, in `w` (positive down, so `DZ` flips the sign): zero at `3*pi*alpha/4`, forebulge `-0.0432*w0` at `pi*alpha`, second zero at `7*pi*alpha/4`, back-bulge `+0.00187*w0` at `2*pi*alpha`.
- Broken plate: zero at `pi*alpha/2`, forebulge at `3*pi*alpha/4`, `w0` twice the continuous value.
- Sign: trough negative, forebulge positive.
- Bounds: zero influence outside the cap.
- Determinism: the same seed and query give the same value, bit for bit.
- Band: nothing at `spacing > ScaleKm/2`; the finer answer equals the coarser plus only the newly included components.
- Orogen mask: no trough where the orogen influence is 1.
- Overlap: two events do not exceed `max_depth_km`.
- Poles: queries at and near `(0, 0, ±1)` are finite and continuous.
- Along-strike ends: no step at `|s| = L`.

### Fallbacks

- No `COLL` event: no foreland basin. Do not invent one from `crust_type` or `elevation` alone. The optional Andean anchor may use an `orogeny_type = Andean` region with a convergence direction from `PLAT` and `plate`, but that is a scenario assumption, not a cue.
- No orogen mask: use `side` and the analytic profile, and skip the `(1 - orogen)` factor.
- Ocean-only world: return no influence; a foreland basin needs continental crust.

## References

1. Turcotte, D. L., and Schubert, G. *Geodynamics*, 2nd ed., ch. 3, "Elasticity and flexure". [PDF](https://geosci.uchicago.edu/~kite/doc/Geodynamics_Turcotte_Schubert_ch_3.pdf). Opened.
2. Sandwell, D. T. (2001). *Flexure of the lithosphere* (lecture notes). [PDF](https://topex.ucsd.edu/geodynamics/12flexure.pdf). Opened.
3. Angevine, C. L., Heller, P. L., and Paola, C. (1990). *Quantitative Sedimentary Basin Modeling*, ch. 5, "Flexure of the lithosphere". [PDF](https://pages.uoregon.edu/rdorsey/BasinAnalysis/AngevineEtal1990/Chapt%205%20Flexure.pdf). Opened.
4. Wickert, A. D. (2016). Open-source modular solutions for flexural isostasy: gFlex v1.0. *Geoscientific Model Development* 9, 997-1017. [PDF](https://publishup.uni-potsdam.de/files/40836/pmnr498.pdf); [code](https://github.com/awickert/gFlex). Opened.
5. Garcia-Castellanos, D., et al. tAo: flexural isostasy and foreland basin formation. [Code](https://github.com/danigeos/tao-geo). Opened.
6. Gérard, B., Rouby, D., Huismans, R., Robin, C., Fillon, C., and Braun, J. (2022). *Impact of inherited geometries on syn-orogenic foreland basin architecture*. Preprint, HAL. [PDF](https://hal.science/hal-03697322v1/file/preprint_B_Gerard_submitted_JGR.pdf). Opened.
7. Booth, S. C. (2000). *Causes of Subsidence within Retroarc Foreland Basins*. PhD thesis, University of Liverpool. [PDF](https://livrepository.liverpool.ac.uk/3175327/1/367069.pdf). Opened.
8. Strecker, M. R., Hilley, G. E., Bookhagen, B., and Sobel, E. R. (2012). Structural, geomorphic, and depositional characteristics of contiguous and broken foreland basins: examples from the eastern flanks of the central Andes. [PDF](https://bodobookhagen.github.io/pdf/strecker12_basin_central_Andes_ch25.pdf). Opened.
9. Paola, C. (2000). Quantitative models of sedimentary basin filling. *Sedimentology* 47 (suppl.), 121-178. [PDF](https://pages.uoregon.edu/rdorsey/BasinAnalysis/BasinPapers/Paola_2000.pdf). Opened.
10. Geological Digressions (2021). *Basins formed by lithospheric flexure*. [Page](https://www.geological-digressions.com/basins-formed-by-lithospheric-flexure/). Opened.
11. Wikipedia. *Foreland basin*. [Page](https://en.wikipedia.org/wiki/Foreland_basin). Opened.
12. Wikipedia. *Lithospheric flexure*. [Page](https://en.wikipedia.org/wiki/Lithospheric_flexure). Opened.
13. Red Blob Games (2015-2022). *Making maps with noise functions*. [Page](https://www.redblobgames.com/maps/terrain-from-noise/). Opened.
14. Quilez, I. *Warping (domain distortion)*. [Page](https://iquilezles.org/articles/warp/). Opened.
15. Quilez, I. *2D distance functions*. [Page](https://iquilezles.org/articles/distfunctions2d/). Opened.
16. DeCelles, P. G. (2012; DOI record dated 2011). Foreland basin systems revisited: variations in response to tectonic settings. In *Tectonics of Sedimentary Basins*, 405-426, Wiley. [DOI](https://doi.org/10.1002/9781444347166.ch20). Paywalled; only the citation record was retrievable, so it is cited as the origin of the depozone terminology, not for numbers.
