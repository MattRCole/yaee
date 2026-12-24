# 12. Broad tectonic uplift and subsidence

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

Broad uplift and subsidence is the long-wavelength vertical motion of a surface:
a signed field, usually hundreds of metres to a few kilometres in amplitude,
that raises or lowers regions thousands of kilometres across. It is the warp
under mountain belts, basins, shelves and coastlines, not a mountain, a fault or
a volcano. A world generator needs it because without it every landform sits on
one base level and coasts, basins and biomes have no regional context.

## What it is and its components

The feature is a field plus the supports that produce it.

| Component | Meaning | Typical scale |
|---|---|---|
| Signed field `u(p)` | Vertical displacement in km; positive is uplift, negative is subsidence | −4 to +4 km |
| Wavelength band | Shortest and dominant wavelength of the field | 1,000–10,000 km |
| Datum | Surface the motion is measured against (sea level, initial sphere, ridge crest) | one per world |
| Support / mechanism | What holds the surface up or pushes it down (isostasy, flexure, thermal, dynamic, loading) | see below |
| Time envelope | Rate × duration, or an age curve | 1–100 My |
| Region mask | Where the mechanism applies (continental, oceanic, event cap) | event or crust scale |

The same surface motion can come from different mechanisms. Keep them as
separate, labelled components instead of attributing one cause to every bump.

| Mechanism | What it does | Spatial signature | Amplitude | Time |
|---|---|---|---|---|
| Crustal thickening / thinning (isostasy) | Adds or removes buoyant crust; the surface follows the root | Broad, follows the thickness field; root ~4.5–5× the elevation | 1–5 km | 10–100 My |
| Flexure of the lithosphere | Distributes a load over a flexural wavelength; adds a moat and forebulge | Regional; forebulge at `x ≈ π·α` | 0.5–3 km central; a few % in the bulge | 1–50 My |
| Thermal subsidence | Cooling of stretched or young lithosphere | Monotonic, smooth; √t then flattening | 0–4 km | 0–150 My |
| Dynamic topography | Mantle flow holds the surface up or down | Degree 1–3 dominant; very broad; transient | ±0.5–1.5 km | 1–100 My |
| Loading / unloading | Sediment, water, ice or volcanic piles | Local to regional, flexural response | 0.1–5 km | 0.01–50 My |
| Magmatic addition | Adds material to the column | Broad to local | 0.5–2 km | 1–20 My |

## Generation methods

Each entry states what the method produces, its inputs, the parameters worth
exposing, its cost and LOD behaviour, and where it is documented. Methods 1–3
synthesize the field; methods 4–7 give it physical shape; methods 8–9 couple it
to erosion or plate events.

### 1. Spherical-harmonic synthesis

**Produces.** A smooth, global, band-limited field with exactly known wavelength
content. Degree `l` has about `l` stripes, so its wavelength is about
`2πR/l` (at Earth radius, 40,000/l km): degree 1–2 is one or two enormous
highs and lows, degree 3–8 the rest of the broad warp.

**Inputs.** Seed, maximum degree `L`, per-degree amplitude.

**Key parameters.** `A_lm = a_l·N(0,1)` with `a_l = l^-p`. The worked example on
*Creating an Earth* found `p = 1.3` gave an Earth-like number of continents;
`1 < p < 2` gives a fractal surface, while the gradient converges only for
`p > 2`. The height variance is `Σ l^(1−2p)`, so normalize the coefficients to a
target amplitude instead of letting a low `p` set it. A degree-2 water-loaded
amplitude of 0.3–1.5 km is the dynamic-topography range (method 7).

**Cost and LOD.** `O(L²)` coefficients; evaluation is a recurrence or a
precomputed grid. `L ≤ 8` is negligible. Truncation *is* the band limit, so LOD
is exact. Truncated series ring (Gibbs) around sharp features; they do not pinch
at the poles.

**Links.** [Creating an Earth](https://thephysicsvirtuosi.com/posts/old/creating-an-earth/index.md);
public transform code: [SHTOOLS](https://github.com/SHTOOLS/SHTOOLS).

### 2. 3D fBm sampled on the sphere

**Produces.** A seamless, isotropic, multi-octave field. Evaluate 3D noise at
the unit direction rather than 2D noise at latitude/longitude, which removes
both the ±180° seam and the polar pinch.

**Inputs.** Seed, base wavelength `λ0`, octaves, Hurst exponent `H` (or gain).

**Key parameters.** Lacunarity 2 and gain `2^-H`; `H = 0.25` is rough and
`H = 1` smooth. Octave `i` has wavelength `λ0/2^i`. For a broad warp use 2–5
octaves, `λ0` 3,000–8,000 km, gain 0.5. Musgrave's band-limit rule of thumb is
`octaves = log2(resolution) − 2` (about 6–10 for a full-detail terrain). In
spectral terms `P(f) ∝ f^-β`: `β = 0` white, `β = 1` pink, `β = 2` Brownian;
in 2D the fractal dimension is `D = (5−β)/2`.

**Cost and LOD.** One noise evaluation per octave, cheap. Dropping octaves
below the band gives exact nesting. Keep a stable normalization so the coarse
shape does not change amplitude when fine octaves are removed.

**Links.** [Generating noise with different power spectra (Paul Bourke)](https://paulbourke.net/fractals/noise/);
[Musgrave, *Procedural Fractal Terrains*](https://www.classes.cs.uchicago.edu/archive/2015/fall/23700-1/final-project/MusgraveTerrain00.pdf);
public code: [FastNoiseLite](https://github.com/Auburn/FastNoiseLite).

### 3. Domain warping

**Produces.** Folded, elongated, organic shapes. It turns a round low-frequency
blob into belts, saddles and sinuous margins, which is what makes a broad field
read as tectonic rather than as noise.

**Inputs.** Base field `f`, vector warp field `g`, amplitude `k`.

**Key parameters.** Evaluate `f(p + k·g(p))`; one or two warp levels is the
usual choice. Keep `k` at roughly 0.1–0.5 of the base wavelength and give `g`
only 2–3 octaves, so neighbouring points move together. Musgrave's warped fBm
starts with distortion 0.3 and `H = 0.25`.

**Cost and LOD.** Two to four extra noise evaluations per sample. The warp
field must be band-limited to the same limit as the base, or it aliases fine
detail into the coarse field.

**Links.** [Inigo Quilez, Domain warping](https://iquilezles.org/articles/warp/);
[Nolithius, World generation techniques: domain warping](https://www.nolithius.com/articles/world-generation/world-generation-techniques-domain-warping);
[Musgrave, §2.5](https://www.classes.cs.uchicago.edu/archive/2015/fall/23700-1/final-project/MusgraveTerrain00.pdf).

### 4. Isostatic compensation (Airy / Pratt)

**Produces.** An elevation field consistent with crustal thickness or column
density: the long-wavelength float of continents and ocean basins.

**Inputs.** Crustal thickness `h` or column densities, a reference thickness,
`ρc`, `ρm`, `ρw`.

**Key parameters.** Airy root `r = ρc·h/(ρm−ρc)`, about `4.5·h` for
`ρc = 2700`, `ρm = 3300`, and `5.0·h` for `ρc = 2750`. A marine basin of
water depth `h` is compensated by a root `b = (ρc−ρw)/(ρm−ρc)·h`, about
`3.2·h` for `ρc = 2750`, `ρw = 1000`. Use `ρc` 2700–2900, `ρm` 3300,
`ρw` 1030. Pratt's alternative is
`ρ_block = ρc·H_ref/(H_ref + h)`.

**Cost and LOD.** Pointwise, `O(1)`; exact at any LOD. Seams and poles are
inherited from the thickness field, so build that from 3D noise or harmonics.

**Links.** [Wikipedia, Isostasy](https://en.wikipedia.org/wiki/Isostasy);
[UW ESS 314, Isostasy and lithospheric flexure](https://uw-geophysics-edu.github.io/ess314/lectures/21_isostasy.html).

### 5. Flexural compensation

**Produces.** Regional deflection under a load, with a depression, a zero
crossing and a small forebulge. This is the classic foreland-basin,
seamount-moat and rift-flank shape.

**Inputs.** Load `q(x)` (equivalent rock thickness or pressure), elastic
thickness `Te`, density contrast `Δρ`.

**Key parameters.** Flexural rigidity `D = E·Te³/[12(1−ν²)]`; flexural parameter
`α = (4D/(Δρ·g))^(1/4)`. Use `E` 65–70 GPa, `ν = 0.25`, `g = 9.8 m/s²`.
`Te` is 5–80 km (young oceanic 5–20, continental 25–80, cratons above 80).
For `Δρ ≈ 2300 kg/m³`, `α` is about 130 km at `Te = 10`, 220 km at 25 and
360 km at 80. The forebulge peaks at `x ≈ π·α` and is a few percent of the
central deflection (the UW example is ~25 m against ~950 m at `Te = 25`).
For a line load `V0`:

```text
w(x) = V0·α³/(8D) · exp(−|x|/α) · (cos(x/α) + sin(x/α))
```

with `w` positive downward.

**Cost and LOD.** FFT, finite differences or analytical superposition. `α`
sets the shortest useful wavelength; the solution is cheap on a coarse grid.
[gFlex](https://github.com/awickert/gFlex) implements 1D/2D finite-difference,
FFT and analytical solutions with variable `Te`.

**Links.** [UW ESS 314](https://uw-geophysics-edu.github.io/ess314/lectures/21_isostasy.html);
[Wikipedia, Isostasy](https://en.wikipedia.org/wiki/Isostasy);
[gFlex](https://github.com/awickert/gFlex).
Turcotte & Schubert, *Geodynamics*, ch. 3 is the standard derivation (book,
paywalled).

### 6. Thermal subsidence and stretching

**Produces.** Monotonic, smooth subsidence after heating or thinning: seafloor
depth versus age, and post-rift basin sag.

**Inputs.** Age `t`, or stretching factor `β` and thermal parameters.

**Key parameters.** Young seafloor follows `d(t) = d0 + s·√t` with
`d0 ≈ 2500–3000 m` and `s ≈ 300–350 m/My^½`, then flattens after 70–90 Ma to
about 6.1–6.4 km (a plate model quoted as
`d(t) = 6400 − 3200·exp(−t/62.8) m`). For rifts, `β` 1–6, syn-rift subsidence
`S_i` 0.5–3 km, post-rift `S_T` 0.5–4 km, and thermal time constant
`τ = a²/(π²κ) ≈ 62 Myr` for `a = 125 km`. Use one cooling curve per column, not
this plus Airy compensation of the same column.

**Cost and LOD.** Analytic, `O(1)`; ideal at every LOD.

**Links.** [UW ESS 314, Ridges and rifts](https://uw-geophysics-edu.github.io/ess314/lectures/27_ridges_and_rifts.html).
Parsons & Sclater (1977) is the source of the depth–age relations (paywalled).

### 7. Dynamic topography as an amplitude target

**Produces.** A calibration for the lowest degrees, not a separate algorithm;
use it with method 1 or 2.

**Inputs.** Spherical-harmonic degree amplitudes.

**Key parameters.** Observed residual topography has peak amplitudes of about
±1 km at ~10³ km wavelengths and about ±500 m at ~10⁴ km; predictive mantle-flow
models give about ±2 km at 10⁴ km. At degree 2 the predicted water-loaded
amplitude is `1.5 ± 0.4 km`, while residual-topography models infer roughly
0.3–0.7 km. Amplitude falls by about one order of magnitude from 10⁴ to 10³ km.
For a fantasy world, ±0.5–1.5 km at degree 2 and a decay to ±0.1–0.3 km by
degree 10 is a defensible target.

**Cost and LOD.** Not applicable; it sets weights.

**Links.** [Hoggard, White & Al-Attar (2016), open PDF](http://mjhoggard.com/wp-content/uploads/2020/06/hoggard_etal_2016.pdf).
[Steinberger, Conrad, Tutu & Hoggard (2019)](https://doi.org/10.1016/j.tecto.2017.11.032)
and [Flament et al. (2013)](https://pubs.geoscienceworld.org/gsw/lithosphere/article/5/2/189/145653/A-review-of-observations-and-models-of-dynamic)
are paywalled; only their abstracts were read.

### 8. Uplift map coupled to stream-power erosion

**Produces.** A self-consistent uplift/erosion terrain: the uplift map is the
tectonic input, and the drainage network and ridges emerge from it.

**Inputs.** Uplift-rate map `U(p)`, erodibility `K`, exponents `m` and `n`,
time.

**Key parameters.** `∂h/∂t = U − K·A^m·s^n` with drainage area `A` and slope
`s`; `n = 1`, `m = 0.5` (`m/n ≈ 0.5` is the geomorphological constraint).
Cordonnier et al. use `U` up to `5×10⁻⁴ m/y` (0.5 km/My), `K = 5.61×10⁻⁷ y⁻¹`,
`dt = 2.5×10⁵ y` and a 50×50 km domain. Tzathas et al. solve the same law
analytically with an uplift map and a time `t`, avoiding the time-stepping.

**Cost and LOD.** A pack-time or coarse-grid simulation, `O(n log n)` per
iteration, not a per-query cost. Run it at the LOD you can afford; its result is
data, not a closed-form function.

**Links.** Local copies in `docs/research/`:
[`2016_cordonnier.pdf`](../../../docs/research/papers/2016_cordonnier.pdf),
[`Analytical_Terrains_EG.pdf`](../../../docs/research/papers/Analytical_Terrains_EG.pdf).

### 9. Event transfer functions from plate kinematics

**Produces.** Localized broad uplift around subduction and collision, driven by
plate motion rather than noise.

**Inputs.** Event location, distance to the front `d`, relative speed `v`,
downgoing-plate elevation `z`, and a base uplift `u0`.

**Key parameters.** `u = u0·f(d)·g(v)·h(z)`, with `u0 = 0.6 mm/y`
(= 0.6 km/My), `g(v) = v/v0` and `v0 = 100 mm/y`. The collision kernel is
`f(x) = (1−(x/r)²)²`, a compact quartic, with
`r = rc·(v/v0)^p·√(A/A0)`, `rc = 4200 km` and `Δc = 1.3×10⁻⁵ km⁻¹`. The
subduction distance profile is a piecewise cubic peaking at a control distance
and fading to zero at the maximum subduction distance. The general lesson:
compact kernels with a cap, and a cap scaled by event size and speed.

**Cost and LOD.** `O(events)` per point, capped by `r`; the cap makes it
LOD-friendly and lets a query skip distant events.

**Links.** Local copy:
[`2019-Procedural-Tectonic-Planets.pdf`](../../../docs/research/papers/2019-Procedural-Tectonic-Planets.pdf).

### Method summary

| Method | Wavelength | Amplitude | Cost | Best use |
|---|---|---|---|---|
| Spherical harmonics | Global, `2πR/l` | Any; normalize | Negligible for `l ≤ 8` | Base warp, degree-2 high/low |
| 3D fBm on sphere | `λ0/2^i` | Any | 1 eval/octave | Seamless multi-scale warp |
| Domain warp | Base | Displacement `k` | 2–4× base | Organic belts and margins |
| Isostasy | Follows thickness | 1–5 km | `O(1)` | Crust-driven base level |
| Flexure | `≥ 2π·α` | 0.5–3 km | FFT/FD on coarse grid | Foreland, moats, rift flanks |
| Thermal subsidence | Very broad | 0–4 km | `O(1)` | Ocean floor, post-rift basins |
| Dynamic topography target | Degree 1–10 | ±0.5–2 km | None | Calibrating the lowest degrees |
| Uplift + stream power | Emergent | Emergent | Pack time | Self-consistent relief |
| Event transfer functions | Event-capped | 1–3 km | `O(events)` | Plate-kinematic uplift |

## Practical notes

### Parameter ranges

| Parameter | Useful range | Common choice | Note |
|---|---|---|---|
| Base wavelength `λ0` | 3,000–8,000 km | 5,000 km | Must exceed the event radii it underlies |
| Shortest wavelength | 1,000–2,000 km | 1,500 km | Below this it is regional relief, not a broad warp |
| Field amplitude | 0.3–1.5 km | 0.8 km | ±1 km matches observed dynamic topography |
| Octaves | 2–5 | 3 | More octaves only add texture below the band |
| Gain | 0.35–0.7 | 0.5 | `gain = 2^-H` |
| Hurst `H` | 0.25–0.75 | 0.5 | Lower is rougher |
| Spectral exponent `p` | 1.0–1.8 | 1.3 | Earth-like continents in the cited experiment |
| Event uplift | 1–3 km | 2 km | Collision or subduction centre |
| Event radius | 500–4,200 km | 1,500 km | Clamp the plate-derived radius |
| Rift axial subsidence | 1–3 km | 1.5 km | Narrower than the shoulders |
| Rift shoulder uplift | 0.3–1.0 km | 0.5 km | A few hundred km off axis |
| Elastic thickness `Te` | 5–80 km | 25 km | Oceanic low, cratonic high |
| Flexural parameter `α` | 130–360 km | 220 km | At `Te = 25` |
| Seafloor subsidence | 0–3 km | 0 at ridge | Over 0–100 My |
| Duration | 10–100 My | 50 My | Rate × duration = amplitude |

### Pitfalls

- **Seams.** 2D noise in latitude/longitude tears at ±180° and pinches at the
  poles. Use 3D noise at the unit vector, or a global harmonic basis.
- **Poles.** Harmonic synthesis is pole-safe, but a latitude/longitude grid is
  not; evaluate in 3D and project only for output.
- **Aliasing and LOD.** Every octave and every warp field must obey the same
  band limit as the query. Clamping or smoothing after summing breaks exact
  LOD nesting; apply non-linear steps after each feature's own band filter, or
  not at all.
- **Over/undershoot.** Eight octaves of fBm with gain 0.5 never approach their
  nominal maximum; the ceiling is often about 0.4–0.5 of it. Calibrate the
  amplitude from a measured maximum or a percentile, not from the sum of gains.
- **Mean and datum.** Decide whether net uplift is zero. Subtracting the
  area-weighted mean keeps coastlines stable; keeping a positive mean raises
  every feature. State the datum in the layer parameters.
- **Double counting.** Isostasy, flexure, thermal subsidence and dynamic
  topography are alternative supports of the same column. Adding all of them
  stacks the same metre of motion several times. Choose one per region or make
  the mechanism weights sum to one.
- **Sign.** Uplift and subsidence are one signed field. Do not encode
  subsidence as "relative to a parent" or as a second positive amplitude.
- **Mask leaks.** Broad kernels cross coastlines and plate boundaries. Fade
  over 200–500 km and check that a continental kernel has no oceanic tail.
- **Kernel overlap.** Summing many event kernels overshoots at triple points.
  Use a maximum, a normalized blend, or an explicit cap.
- **Time.** A rate is not an amount. Multiply by duration once, and do not also
  add an age curve for the same process.
- **Restoring density.** Oceanic flexure restores against water
  (`ρm−ρw`); continental flexure against crust (`ρm−ρc`). Using the wrong one
  changes `α` and the basin depth.

### Composition with other layers

- Put the broad field early in the stack, as a base warp; put orogen,
  collision, rift and volcano detail after it.
- Pair uplift with subsidence rather than emitting only highs: a forebulge
  beside a foreland trough, shoulders beside a rift axis, an arc high beside a
  trench low.
- Gate by context: continental crust for isostatic uplift, oceanic crust for
  thermal subsidence, event caps for collision and subduction kernels.
- Use attenuation only to cut earlier relief where the broad field says the
  region subsided; use addition for uplift. Mixing the modes makes stack order
  meaningful.
- Expose mechanism weights separately (`warp`, `collision`, `subduction`,
  `rift`, `thermal`, `flexure`) so a reviewer can turn one off and see what it
  contributed.

## What yaee gives us to anchor it

| yaee cue | What it can seed | Limit |
|---|---|---|
| `COLL` centroid, convergence direction/speed, area, influence radius, peak surge | An anisotropic uplift kernel at the centroid, short axis along convergence, radius scaled from influence radius | Aggregate event only; no contact zone, strain, or orogen architecture |
| `SFRN` front vertices, overriding/downgoing roles, signed step-local motion | A paired trench-side subsidence / overriding-side uplift along a front | Independent one-step snapshots, not an episode or a slab |
| `TEVT` rift split anchor, child-boundary trace, opening motion | Axial subsidence plus flank uplift, oriented along the trace | Placement cue, not a fault system or a rift landform |
| `crust_type` | Continental/oceanic mask; Airy restoring density | Coarse model class at sample spacing |
| `oceanic_age` | Thermal subsidence baseline on oceanic crust | Sample attribute inherited from formation, not a full age history |
| `orogeny_type`, `orogeny_age` | Context mask to avoid doubling uplift in already-high belts | A model classification, not an independently validated orogen |
| `plate`, `PLAT` | Broad warp and present boundary context | Endpoint motion only; spatial assignment needs plate labels |
| `elevation` | A model-generated cue for where a low or high might be | Not initial terrain, not bathymetric truth, not a vertical-motion history |
| `META/config` | Radius, duration, time step, max plate speed, subduction distance, collision distance/coefficient, rifting rate, max continental elevation | Global parameters; they do not say an event occurred or where |

`tectonic-feature-generation-readiness.md` rates broad tectonic uplift and
subsidence **insufficient** as a standalone geological input: YAEE records no
spatial or temporal vertical-motion field, no mechanism attribution, and no
datum-relative rates. The cues above are enough to *seed a stylized field*, not
to reconstruct one. The generator supplies its own mechanism, wavelength and
amplitude, and should say so.

## Recommended approach for feature-engine

Build one signed broad field as a weighted sum of three terms, each band-limited
and each independently switchable.

1. **Warp (stochastic base).** A zero-mean 3D fBm field on the unit sphere, 2–4
   octaves, `λ0` 4,000–8,000 km, gain 0.5, amplitude 0.3–0.8 km, optionally
   domain-warped by one octave at 0.2–0.4 `λ0`. This is the dynamic-topography
   term. A degree-1–6 spherical-harmonic sum with `p ≈ 1.3` is an equivalent
   alternative; do not use both.
2. **Event kernels.** Compact, capped shapes from yaee events:
   - collision: positive, anisotropic, radius 500–3,000 km, short axis along
     the convergence direction, amplitude 1–3 km;
   - subduction front: a dipole, positive on the overriding side and negative
     on the trench side, width 300–1,000 km, amplitude 0.5–2 km;
   - rift split: negative axial kernel 1–3 km deep, flanked by positive
     shoulders 0.3–1 km, oriented along the trace.
   Combine overlapping kernels with a maximum or a normalized blend.
3. **Support (one mechanism).** Either thermal subsidence on oceanic crust from
   `oceanic_age` (0 at the ridge, up to 3 km at 100 My), or Airy compensation of
   an event load, or a flexural kernel `exp(−|x|/α)(cos+sin)` with `α`
   130–360 km. Expose one choice at a time; do not add all three.

Suggested parameters: `amplitude_km` (0.8), `wavelength_km` (5,000),
`octaves` (3), `warp` (0.3), `collision_uplift_km` (2), `collision_radius_km`
(1,500), `subduction_uplift_km` (1), `subduction_width_km` (500),
`rift_subsidence_km` (1.5), `rift_shoulder_km` (0.5), `thermal_subsidence_km`
(3), `flexural_alpha_km` (220), `seed`.

LOD and bounds: `ScaleKm` is the shortest wavelength of the finest included
term, typically 1,000–1,500 km, so the layer survives every spacing above
~500–750 km and costs almost nothing below it. `Bounds` is the whole sphere for
the warp and a cap of the kernel radius for each event.

Acceptance checks:

- Deterministic for a seed; zero weight gives exactly zero.
- No seam at ±180° and no pole artifact: sample across both.
- Area-weighted mean of the warp term is near zero; the total stays within
  `±max_amplitude`.
- Halving the query spacing changes only the fine bands, not the coarse shape.
- A collision kernel is positive and a rifted axis negative at their centres.
- Composing with an orogen or rift layer does not double the same relief:
  compare the stack with and without the broad field.

## References

Every external link below was opened during this research except the ones
explicitly marked paywalled. Local papers were read from `docs/research/`.

**External, opened**

- Brian. [Creating an Earth](https://thephysicsvirtuosi.com/posts/old/creating-an-earth/index.md). The Physics Virtuosi, 2012. Spherical-harmonic height synthesis; `p = 1.3`; convergence conditions.
- Paul Bourke. [Generating noise with different power spectra laws](https://paulbourke.net/fractals/noise/). 1998. Also the same page's "Modelling fake planets" (2000): `1/f^β` spectra and 3D noise for seamless, pole-free planet surfaces.
- F. Kenton Musgrave. [Procedural Fractal Terrains](https://www.classes.cs.uchicago.edu/archive/2015/fall/23700-1/final-project/MusgraveTerrain00.pdf). In *Texturing and Modeling: A Procedural Approach*. fBm parameters, band limiting, domain distortion.
- [UW ESS 314, Isostasy and lithospheric flexure](https://uw-geophysics-edu.github.io/ess314/lectures/21_isostasy.html). Airy/Pratt formulas, thin-plate equation, `α`, `Te` examples.
- [UW ESS 314, Ridges and rifts](https://uw-geophysics-edu.github.io/ess314/lectures/27_ridges_and_rifts.html). McKenzie stretching subsidence, thermal time constant, seafloor depth–age.
- [Wikipedia, Isostasy](https://en.wikipedia.org/wiki/Isostasy). Airy, Pratt and flexural models; densities and typical ratios.
- [Inigo Quilez, Domain warping](https://iquilezles.org/articles/warp/). Warp construction with fBm.
- [Nolithius, World Generation Techniques: Domain Warping](https://www.nolithius.com/articles/world-generation/world-generation-techniques-domain-warping). Practical warp amplitudes and map handling.
- [Cyrus Sarkosh, An endless world as a pure function](https://csarko.sh/research/procedural-world-as-a-pure-function). Low-frequency fBm uplift stage; measured amplitude ceilings and parameter sweeps.
- M. J. Hoggard, N. White, D. Al-Attar. [Global dynamic topography observations reveal limited influence of large-scale mantle flow](http://mjhoggard.com/wp-content/uploads/2020/06/hoggard_etal_2016.pdf). *Nature Geoscience* 9, 2016. Open PDF; residual-topography amplitudes and spectra.
- [FastNoiseLite](https://github.com/Auburn/FastNoiseLite). MIT-licensed noise library with 3D sampling, fractal types and domain warp.
- [gFlex](https://github.com/awickert/gFlex). Elastic plate flexure solver (1D/2D FD, FFT, analytical, variable `Te`).
- [SHTOOLS](https://github.com/SHTOOLS/SHTOOLS). Spherical harmonic transforms and synthesis.

**Paywalled or abstract only**

- B. Steinberger, C. P. Conrad, A. O. Tutu, M. J. Hoggard. [On the amplitude of dynamic topography at spherical harmonic degree two](https://doi.org/10.1016/j.tecto.2017.11.032). *Tectonophysics* 760, 2019. Paywalled; abstract read.
- N. Flament, M. Gurnis, R. D. Müller. [A review of observations and models of dynamic topography](https://pubs.geoscienceworld.org/gsw/lithosphere/article/5/2/189/145653/A-review-of-observations-and-models-of-dynamic). *Lithosphere* 5(2), 2013. Paywalled; abstract read.
- C. A. Parsons, J. G. Sclater. [An analysis of the variation of ocean floor bathymetry and heat flow with age](https://doi.org/10.1029/jb082i005p00803). *JGR* 82, 1977. Paywalled; depth–age relations quoted in the UW lecture.
- D. McKenzie. Some remarks on the development of sedimentary basins. *EPSL* 40, 1978. Paywalled; the stretching model is summarized in the UW lecture.
- D. L. Turcotte, G. Schubert. *Geodynamics*, ch. 3. Cambridge University Press. Book, paywalled.

**Local papers (read from `docs/research/`)**

- G. Cordonnier et al. [*Large Scale Terrain Generation from Tectonic Uplift and Fluvial Erosion*](../../../docs/research/papers/2016_cordonnier.pdf). *Computer Graphics Forum* 35(2), 2016. DOI 10.1111/cgf.12820.
- Y. Cortial, A. Peytavie, E. Galin, E. Guérin. [*Procedural Tectonic Planets*](../../../docs/research/papers/2019-Procedural-Tectonic-Planets.pdf). *Computer Graphics Forum* 38(2), 2019. DOI 10.1111/cgf.13614.
- P. Tzathas, B. Gailleton, P. Steer, G. Cordonnier. [*Physically-based analytical erosion for fast terrain generation*](../../../docs/research/papers/Analytical_Terrains_EG.pdf). *Computer Graphics Forum* 43(2), 2024. DOI 10.1111/cgf.15033.

**yaee documentation**

- [`geological-feature-glossary.md`](../../../geological-feature-glossary.md), §12.
- [`tectonic-feature-generation-readiness.md`](../../../tectonic-feature-generation-readiness.md), §12 and the addendum.
- [`feature-engine/PLAN.md`](../../PLAN.md): band-limited LOD and the feature contract.
