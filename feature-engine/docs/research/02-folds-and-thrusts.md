# 2. Shortening, folds, and fold-thrust belts

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

Generation methods for shortening structures, with the inputs each method needs and the cues a yaee world supplies.
All positions are unit directions on the sphere; a distance in km is an angle times the world radius.
The belt envelope, mask construction and generic ridge noise are covered in [01-mountain-belt.md](01-mountain-belt.md); this document covers what makes the relief *folded and thrusted* rather than merely uplifted.

## What it is and its components

Shortening is the process; folds and thrusts are two ways the crust accommodates it.
Horizontal shortening can produce folding, faulting, or both.
Buckling is one folding mechanism, favoured when layers are shortened parallel to their layering and a competent layer can fold inside weaker material; fault-related folds form over or beside faults.
A fold-thrust belt is the resulting province: repeated, commonly parallel folds and thrusts with a dominant belt trend.

For generation this decomposes into independent fields, each with its own wavelength:

| Component | Symbol | Typical scale | What it decides |
|-----------|--------|---------------|-----------------|
| Belt spine / thrust front | `S` | length 200-5000 km | where the belt runs and how it bends |
| Fold-train wavelength | `λ` | 5-100 km | spacing between anticline hinges |
| Fold amplitude | `A` | 0.1-3 km | structural relief of one fold |
| Fold-train extent | `W` | half-width 50-600 km | how far folds reach from the spine |
| Vergence / asymmetry | `v` | -1 to +1 | which side is the steep foreland limb |
| Thrust spacing | `Δx` | 5-50 km | ramp positions in an imbricate stack |
| Thrust slip | `s` | 1-30 km | shortening per ramp; sets uplift `s·sin θ` |
| En-echelon segmentation | `e(s)` | 30-300 km | along-strike offset and overlap of folds |
| Age fade | `f(t)` | 100-1000 My | how much an old belt survives |
| Synclinal / intermontane lows | `b(p)` | 10-100 km | internal basins between thrusts |

The values above are generator starting ranges, not measurements; each method below cites the source it comes from.
The physical scale is set by the base world: a fold narrower than one yaee sample spacing (25 km by default) cannot follow world data, only analytic noise.

Two axes matter throughout, and they are perpendicular:
the **shortening direction** `d` (the direction the crust is compressed) and the **fold axis** `a` (the hinge line).
In the tangent plane at `p`, `a = normalize(cross(p, d))`.
Getting this backwards is the most common error in stylized fold fields.

## Generation methods

Summary:

| Method | Output detail | Query-time | Cost per query | Best use |
|--------|---------------|-----------|----------------|----------|
| Kink-band fault-bend / fault-propagation folding | angular limbs, flat crests | yes | O(hinges) | thin-skinned ramp anticlines |
| Trishear | smooth curved forelimbs, footwall syncline | yes | O(steps) per point | asymmetric thrust-cored folds |
| Imbricate stack / duplex | repeated ramp anticlines along a staircase | yes | O(horses) | belt-scale thrust fabric |
| Hinge-profile interpolation | any desired fold shape | yes | O(1) | direct shape control in a layer |
| Velocity-warped fBm from a peak map | multi-scale folds along inferred plate edges | yes | O(1 + noise octaves) | folds from sparse vector input |
| Layered-crust compression + skeletons | multi-scale sinusoidal folds, erosion-coupled | partly (skeletons precomputed) | O(layers × skeletons) | physically inspired multi-scale folds |
| Implicit geology construction tree | folded strata, faults, 3D landforms | yes | O(tree nodes × octaves) | layered geology and cliff detail |
| Anisotropic ridge noise along the axis | elongated ridges and valleys | yes | O(octaves) | fold-parallel texture |
| Domain warping | folded, twisted patterns from any base field | yes | O(3 × octaves) | breaking regularity; organic hinges |
| Mechanical fold models (BEM / EKI) | stress-consistent fold shapes | no (pack) | solve per model | calibration and offline study |
| Fold geometry analysis (FGT) | dip domains, shortening estimates | no (analysis) | GUI | measuring a reference fold |

### Kink-band kinematic folding (fault-bend and fault-propagation folds)

Produces the classic fold-thrust geometry: planar limbs, flat crests, sharp axial surfaces, and a ramp anticline above a thrust staircase.
Detail is limited only by how many hinges are modelled; the shape is piecewise planar by construction.

Inputs: a fault trajectory with flats and ramps (a décollement, a ramp, another flat), the ramp dip `θ`, total slip `s`, the propagation-to-slip ratio `P/S`, the hanging-wall and footwall cutoffs, and the dip of the layers.

The basic kink construction preserves bed length and bed thickness (parallel folding):
the hanging wall is folded through axial surfaces that bisect the angle between the fault plane and the bedding, so the uplift accumulated over a ramp is

```text
h = s · sin θ                 // hanging wall raised above a ramp of dip θ
```

with `θ` typically 15°-30° for a thrust ramp ([Wikipedia, Thrust fault](https://en.wikipedia.org/wiki/Thrust_fault)).
A fault-bend fold forms where a thrust moves from a flat onto a ramp and back onto a flat: the hanging wall is carried up the ramp and forms a ramp anticline, while the footwall stays flat.
A fault-propagation fold forms where the thrust tip propagates while slip continues behind it; slip decreases upward toward the tip, and

```text
P/S = Δx_tip / Δs            // tip advance per unit of slip
```

controls how far the fold extends ahead of the fault.
A simple slip taper is `s(z) = s_0 · (1 - z / z_tip)` from the ramp base to the tip, but the exact taper is model-dependent.

| Parameter | Default | Range | Unit | Effect |
|-----------|---------|-------|------|--------|
| `ramp_dip` | 25 | 10-45 | ° | uplift per slip; steeper ramp, more uplift |
| `slip` | 5 | 0.5-30 | km | fold amplitude and shortening |
| `P/S` | 1.5 | 0.3-4 | - | fold width ahead of the tip |
| `hinge_count` | 4 | 2-10 | - | number of axial surfaces |
| `vergence` | +1 | -1 to +1 | - | which side the steep limb faces |

Cost: O(hinges) per query, a handful of dot products and comparisons; very cheap and analytic.
LOD: every fold is a low-frequency feature if the kinks are smoothed; a sharp kink has harmonics at all scales, so apply a smoothing filter whose width is at least `spacing` before evaluating at a coarse LOD.

Pitfalls: kink bands have slope discontinuities at axial surfaces, which alias badly at 25 km spacing; parallel kink folding does not reproduce the rounded hinges or footwall synclines seen in nature (the reason trishear was introduced); the bands can cross and create spikes where the fold tightens past vertical; and the method needs a fault trace and stratigraphy, which yaee does not supply.
Links: [Suppe 1983, *Geometry and kinematics of fault-bend folding*](https://ajsonline.org/article/60277.pdf) (subscription journal; the AJS file is an image-only scan, so it was located and opened but not read as text here), [Wikipedia, Thrust fault](https://en.wikipedia.org/wiki/Thrust_fault).

### Trishear

Produces smoother, more natural thrust-cored folds: a curved forelimb whose hinge tightens downward, a rounded anticline, and commonly a footwall syncline.
It is the kinematic model most often used when kink folding does not fit the data.

Inputs: the fault plane (dip and tip line), total slip, the apical angle of the triangular shear zone, and the `P/S` ratio.

The trishear zone is a triangle in profile with its apex at the propagating fault tip. Material inside the triangle shears, material outside moves rigidly with its block, and the velocity field is interpolated across the zone. The resulting fold is the time integral of that velocity field, which is why the model must be applied numerically rather than with compass and ruler.

| Parameter | Default | Range | Unit | Effect |
|-----------|---------|-------|------|--------|
| `apical_angle` | 60 | 20-120 | ° | width and tightness of the shear zone |
| `P/S` | 1.5 | 0.3-4 | - | fold width ahead of the tip; has a profound effect on geometry |
| `slip` | 5 | 0.5-30 | km | amplitude |
| `ramp_dip` | 40 | 10-70 | ° | asymmetry of the uplift |

These are starting points for a generator, not measured values. Reviews note that `P/S` has a profound effect on fold geometry while the significance of the apical angle remains elusive (Hardy & Allmendinger 2011, paywalled).

Cost: the classic implementation advects and integrates particles, O(steps) per material point. For a query-time feature, evaluate a closed-form velocity field once (not the full time history) or precompute a 2D fold template and look it up; either way O(1)-O(steps) per query.
LOD: trishear folds are smooth by construction, so they are naturally band-limited; the shortest wavelength is set by the apical angle and fault width.

Pitfalls: `apical_angle`, `P/S`, and slip trade off against one another, so inversion has no unique solution; volume is only approximately preserved; the zone must be oriented from the fault, and a wrong fault dip produces the wrong asymmetry.
Links: Erslev 1991, *Trishear fault-propagation folding*, Geology (paywalled; abstract located via DataPages, no open link kept), Allmendinger 1998, *Inverse and forward numerical modeling of trishear fault-propagation folds*, Tectonics 17(4), 640-656, DOI 10.1029/98TC01907 (free access at the publisher; six-parameter inversion space: ramp angle, apical angle, displacement, P/S, X and Y tip position), [Oakley, InvertTrishear (MATLAB)](https://github.com/dosoakley/InvertTrishear) (MCMC inversion of bedding dip data, public code).

### Imbricate thrust stack / duplex

Produces the belt-scale thrust fabric: a staircase of ramp anticlines repeated toward the foreland, or an antiformal stack where horses pile up.

Inputs: floor and roof décollements, ramp angle, the number of horses, slip on each, and the spacing between ramps.

```text
x_k = x_0 + k · Δx                     // ramp positions, k = 0..K-1
A_k = A_0 · q^k                       // amplitude decreases toward the hinterland, q ~ 0.7-0.95
h_k(x) = A_k · tri((x - x_k) / w)      // one ramp anticline per horse
h(x)    = Σ h_k(x)                    // plus a footwall syncline term
```

The first thrust lifts its hanging wall by `s_0·sin θ`; each later thrust repeats the structure at a lower level, so the belt shows several parallel fold crests between the hinterland and the foreland.
A duplex is formed when a thrust cuts up from a floor thrust to a roof thrust and the process repeats; an antiformal stack is a set of horses stacked nearly vertically ([Wikipedia, Thrust fault](https://en.wikipedia.org/wiki/Thrust_fault)).

| Parameter | Default | Range | Unit |
|-----------|---------|-------|------|
| `horses` | 5 | 2-12 | - |
| `ramp_spacing` | 15 | 5-50 | km |
| `slip` | 4 | 0.5-20 | km |
| `amplitude_decay` | 0.85 | 0.6-0.98 | - |
| `vergence` | +1 | -1 to +1 | - |

Cost: O(horses) per query; trivial.
LOD: each horse is a kink or trishear fold; band-limit by smoothing the ramp step to the query spacing.
Pitfalls: identical repeated horses look artificial; vary spacing, height and along-strike offset. Overlapping horses can sum above the intended amplitude, so normalize by the number of overlapping kernels.

### Hinge-profile interpolation

Produces a single fold of any desired shape, the primitive used inside the methods above.

```text
x       = folded coordinate across the belt (km), zero at a hinge
u       = 2 x / λ
sine    = A cos(π u / 2)
parab   = A max(0, 1 - u²)
chevron = A max(0, 1 - |u|)
h       = lerp(sine, parab, a) · (1 - c) + chevron · c
```

`a` mixes a rounded with a flat-topped fold, `c` introduces a sharp chevron, and a skew term `x' = x + β x² / λ` makes the two limbs unequal (vergence).
All are O(1) and analytic.

Pitfalls: the chevron has a slope discontinuity at the hinge; use it only when the query spacing is fine enough to show it, or band-limit it. A sine train alone looks mechanical; combine two wavelengths and perturb the phase.
Links: the sinusoidal interpolation between skeleton curves in [Cordonnier et al. 2018](https://www.cs.purdue.edu/homes/bbenes/papers/Cordonnier18TVCG.pdf).

### Velocity-warped fBm from a peak map

Produces a multi-scale folded terrain from a sparse vector map (peaks, coast, rivers), in real time.

Inputs: peak positions, coast and river polylines, two merge thresholds, an attenuation coefficient, and an fBm base.

Algorithm ([Michel et al. 2015](https://diglib.eg.org/server/api/core/bitstreams/fd4e5c48-fa92-4f41-a8ff-37caafc5a81c/content)):
1. Build Voronoi sub-plates around the peaks. The velocity of a sub-plate is `u_i = p_i - c_i`, from the cell's centre of mass to its peak, so packed peaks imply convergence.
2. Merge neighbouring sub-plates while `dot(u_A, u_B) > T1`, or while the smaller plate is small relative to its largest neighbour (`A_AB / A_B < T2`). The merged velocity is area-weighted: `u_C = (A_A u_A + A_B u_B) / (A_A + A_B)`.
3. Smooth the velocity map with a Gaussian blur. It is constant on a plate and varies quickly across boundaries.
4. Warp an fBm height field: `I'(p) = I(p + V(p))`. Across a boundary the translation changes quickly, which compresses the noise into folds parallel to the boundary.
5. Attenuate by distance to the peaks: `H(p) = k(p) · I'(p)`, `k` in `]0, 1[`.

| Parameter | Default | Range | Effect |
|-----------|---------|-------|--------|
| `T1` | 0.7 | 0-1 | smaller merges more, larger plates |
| `T2` | 0.3 | 0-1 | size-homogenizing merge threshold |
| `attenuation` | 0.5 | 0-1 | how fast folds fade away from peaks |
| `fbm_octaves` | 6 | 3-10 | detail |

Cost reported: folds in 2.1 s (Fig. 1) and 2.25 s (Fig. 2) for a 1024 x 1024 grid on an NVidia GTX 660, with plates 2.9 s. The plate map is a global precompute; the warp evaluation is O(octaves) per query.
LOD: the plate map is low-frequency and the fBm is band-limited octave by octave, so this method nests well.

Pitfalls (the paper's own): folds are generated on both convergent and divergent boundaries; merging a single line of peaks cuts Voronoi cells between them rather than producing one boundary; isolated peaks are not on plate boundaries (they can be read as volcanoes); and the river/fold blend is only locally consistent.
Links: [Michel, Emilien & Cani 2015, *Generation of Folded Terrains from Simple Vector Maps*](https://diglib.eg.org/server/api/core/bitstreams/fd4e5c48-fa92-4f41-a8ff-37caafc5a81c/content) (open access, EG short paper).

### Layered-crust compression with skeleton folds

Produces folds at several scales at once, from a compression field and a layered stratigraphy, and couples them to erosion.

Inputs: plate motion (a transport field `F`), layer thicknesses `t_k` and viscosities `m_k`, a folding speed per layer, and erosion parameters.

Algorithm ([Cordonnier et al. 2018](https://www.cs.purdue.edu/homes/bbenes/papers/Cordonnier18TVCG.pdf)):
1. Compute the inverse transport `F⁻¹`, then the deformation tensor `F = (I - ∇(F⁻¹ - I))⁻¹`; the stretch tensor is `U = sqrt(FᵀF)`.
2. Diagonalize `U_i = n₁ e₁e₁ᵀ + n₂ e₂e₂ᵀ` per cell. The compression field is `C_i = (1 - n₁) e₁` when `n₁ < 1`, else zero: `e₁` is the compression direction, `1 - n₁` its strength.
3. Erode nothing yet: compute the viscous uplift `u₀` from volume-preserving thickness changes, with a procedural fault offset.
4. For each layer pair, choose a top skeleton `S_t` of crest lines roughly perpendicular to `C`, on a Poisson-disc/Delaunay mesh whose edge length is the theoretical fold wavelength; derive the bottom skeleton `S_b` from triangle templates.
5. Add the fold uplift with a cosine profile:

```text
λ_i(p) = 2 (d(p, S_b) + d(p, S_t))
f_i(p) = (s_i Δt ‖C_i(p)‖ / 2) · (1 + cos(2π d(p, S_t) / λ_i(p)))
u      = u₀ + Σ_i u_i
```

with `s_i` between 0.01 and 0.5 of `u₀`, and `d` the distance to a skeleton.
6. Erode with a stream-power law `∂z/∂t = u - k A^m s^n`, `m = 0.5`, `n = 1`, `k = 5.5e-7 y⁻¹`, with the uplift rescaled to about `5e-4 m/y`.

The fold wavelength grows with layer thickness and competence contrast: the paper takes `λ_k` proportional to layer thickness and to the sixth root of the viscosity ratio (its Eq. 3), so stratigraphy directly sets the scale. That relation is the useful part for a generator even if the exact thickness exponent is not reproduced here.

| Parameter | Default | Range | Unit |
|-----------|---------|-------|------|
| `layers` | 5 | 2-12 | - |
| `fold_speed_fraction` | 0.2 | 0.01-0.5 | share of `u₀` |
| `erosion_k` | 5.5e-7 | - | y⁻¹ |
| `erosion_m`, `n` | 0.5, 1 | - | - |
| `uplift_scale` | 5e-4 | - | m/y |

Cost: a full 2D grid simulation plus skeleton extraction per layer; interactive on a GPU, but not a point query. The fold evaluation alone is O(layers × skeleton distance).
LOD: each `λ_i` is explicit, so coarse levels can evaluate only the large layers; the skeletons are precomputed.

Pitfalls: the model is 2D (a plane, not a sphere), neglects isostasy and fault dip, and needs an erosion loop; it is a rich reference for *how to shape* folds, not a query-time function.
Links: [Cordonnier, Cani, Benes, Braun & Galin 2018, *Sculpting Mountains*](https://www.cs.purdue.edu/homes/bbenes/papers/Cordonnier18TVCG.pdf) (author copy; IEEE TVCG 24(5), DOI 10.1109/TVCG.2017.2689022).

### Implicit geology construction tree

Produces a volumetric geology field in which strata are folded and faulted, then combined with 3D landform primitives.

Inputs: an input heightfield, strata primitives, a fold warp, a fault domain, and erosion control.

From [Paris et al. 2019](https://hal.science/hal-02273097v1/document):
- The geology is a resistance function `ρ : R³ → [0, 1]` built from a construction tree; internal nodes are blends or unary warps.
- Strata: `ρ(p) = g∘d(p) + t(p/λ₀)`, with `d` the signed distance to a plane, `g(r) = (1 - (r/R)²)³` a compactly supported falloff, `t` an fBm and `λ₀` the fundamental wavelength.
- Folds are warping operators: `f̃(p) = f∘ω⁻¹(p)`, `ω⁻¹(p) = p + δ(p)`, and random folds use `δ(p) = t(p/λ₀)`.
- A fault is a discontinuity of `ρ` inside a domain `Ω_F`: `ρ_F(p) = ρ∘ω_F⁻¹(p)` inside, `ρ(p)` outside.
- The terrain field `f` is a separate tree of implicit primitives; `f = min(f_T, f_P)` combines the surface field with a bounding prism.

| Parameter | Default | Range | Unit | Effect |
|-----------|---------|-------|------|--------|
| `λ₀` | 2 | 0.2-20 | km | strata and fold spacing |
| `resistance_range` | [0, 1] | - | - | rock strength |
| `falloff_R` | 2 λ₀ | λ₀-10 λ₀ | km | compact support of a primitive |
| `octaves` | 4 | 1-8 | - | detail |

Cost: O(tree nodes × noise octaves) per query; the tree has compact support, so a bounding test prunes it. Polygonization is the expensive part.
LOD: band-limit `λ₀` and each noise octave; the tree structure is independent of resolution.

Pitfalls: this is a volumetric model, not a height field; overhangs need a volumetric query and a mesh, which the feature engine's height-field modifier cannot carry. The fold warp is a displacement of the strata, not a structural reconstruction. For a height-field feature, keep only the surface-projected fold component.
Links: [Paris, Galin, Peytavie, Guérin & Gain 2019, *Terrain Amplification with Implicit 3D Features*](https://hal.science/hal-02273097v1/document) (open copy; ACM TOG 38(5), DOI 10.1145/3342765).

### Anisotropic ridge noise along the fold axis

Produces ridges and valleys elongated parallel to a fold axis, the cheap way to make a thrust-cored range read as folded rather than as a row of cones.

Inputs: a direction (the fold axis or belt tangent), an anisotropy ratio, ridged-noise parameters, and a mask.

From [Scott Turner, *Time for A Stretch!*](https://heredragonsabound.blogspot.com/2016/11/time-for-stretch.html):

```text
θ  = -atan2(y1 - y0, x1 - x0)                 // fault line angle
rx = cos θ · x - sin θ · y
ry = sin θ · x + cos θ · y
v  = ridgedMF(rx · 2, ry · 8, 0.8, 3, 0.90)   // octaves 3, persistence 0.90
h += mask · v · height
```

The noise varies faster across the range than along it (`8` vs `2` in the example), so ridges run parallel to the fault. The mask is a tent function perturbed by noise; rotate the domain, not the noise, and apply the same rotation and perturbation to the mask so the ridges follow the curved outline.

| Parameter | Default | Range | Effect |
|-----------|---------|-------|--------|
| `anisotropy` | 4 | 1-10 | along/across frequency ratio |
| `octaves` | 3 | 2-6 | detail |
| `persistence` | 0.9 | 0.4-0.95 | fine-octave weight |
| `base_frequency` | 4 | 0.5-16 | peak spacing |

Cost: O(octaves) per query; very cheap.
LOD: skip octaves whose wavelength is below `2 · spacing`; the anisotropy only changes the effective wavelength per direction.

Pitfalls: the stretch trick only works axis-aligned in noise space, so the rotation must be applied to the sample point; too much anisotropy looks ruled; ridged noise has a non-zero mean and spikes, normalize before use. This method gives texture, not fold structure: it should ride on a fold-train envelope, not replace it.

### Ridged multifractal noise

Produces sharp ridge lines with flattened valleys, the standard "mountain" roughness. It carries no structural direction of its own, so it is a detail layer over the methods above.

Musgrave's original, as implemented in Blender Cycles' `noise_musgrave_ridged_multi_fractal`:

```text
signal = offset - |noise(p)|
signal = signal²
result = signal
weight = 1
pwr    = lacunarity^(-H)
for i in 1 .. octaves-1:
    p *= lacunarity
    weight = saturate(signal · gain)
    signal = offset - |noise(p)|
    signal = signal² · weight
    result += signal · pwr
    pwr    *= lacunarity^(-H)
```

FastNoiseLite's simpler form:

```text
sum = 0
amp = fractalBounding
for i in 0 .. octaves-1:
    noise = |noise_i(x)|
    sum += (noise · -2 + 1) · amp
    amp *= lerp(1, 1 - noise, weightedStrength)
    x   *= lacunarity
    amp *= gain
```

| Parameter | libnoise default | Useful range | Effect |
|-----------|-----------------|--------------|--------|
| `lacunarity` | 2 | 1.5-3.5 | octave frequency ratio |
| `octaves` | 6 | 3-10 | detail |
| `offset` | 1 | 0.7-1.3 | ridge placement |
| `gain` | 2 | 0.4-2 | feedback; higher = rougher |
| `H` | 1 | 0.5-1.5 | spectral falloff |

Cost: one noise sample per octave, O(octaves).
LOD: skip octaves below `2 · spacing`; because the spectral envelope is not 1/f, dropping high octaves changes the shape more than for fBm, so declare the shortest wavelength from the finest included octave.

Pitfalls: non-zero mean, sharp positive spikes, and no valleys in the right places; use `max(0, r)` and normalize, and multiply by the fold envelope before adding.
Links: [Blender Cycles `svm_musgrave.h` (v2.79)](https://raw.githubusercontent.com/blender/blender/v2.79/intern/cycles/kernel/svm/svm_musgrave.h) (public source), [FastNoiseLite HLSL](https://raw.githubusercontent.com/Auburn/FastNoiseLite/master/HLSL/FastNoiseLite.hlsl) (public source), [Learn Procedural Generation, noise for terrains](https://aparis69.github.io/LearnProceduralGeneration/terrain/procedural/noise_for_terrains) (multifractal explanation and interactive examples).

### Domain warping

Produces folded, twisted, marble-like patterns from any base field by distorting its domain instead of adding a new shape.

```text
q = (fbm(p + (0.0, 0.0)), fbm(p + (5.2, 1.3)))
r = (fbm(p + 4q + (1.7, 9.2)), fbm(p + 4q + (8.3, 2.8)))
h = fbm(p + 4r)
```

The offsets are arbitrary de-correlation constants; the factor `4` is the warp amplitude in noise-cell units ([Inigo Quilez, *Warping*](https://iquilezles.org/articles/warp/)).

| Parameter | Default | Range | Effect |
|-----------|---------|-------|--------|
| `warp_amplitude` | 4 | 0.5-8 | displacement in noise cells |
| `warp_octaves` | 4 | 2-6 | detail of the warp |
| `base_octaves` | 6 | 3-10 | detail of the base field |

Cost: three fBm evaluations, O(3 × octaves).
LOD: the shortest wavelength is set by the finest warp octave; warping raises local frequency by roughly `1 + warp_amplitude · grad(warp)`, so keep `warp_amplitude / warp_wavelength` small enough that the warped field still obeys the band limit.

Pitfalls: warping can create frequency blow-up and very steep slopes where the warp gradient is large; apply it before clamping or other non-linear steps, or the band nesting breaks; and warping a mask as well as the height keeps the two aligned.

### Mechanical fold models (BEM and inversion)

Produces mechanically consistent fold shapes and stress/strain distributions, useful for calibrating a cheap model rather than for query-time generation.

- [LayeredFoldBEM](https://github.com/dosoakley/LayeredFoldBEM) is a boundary-element model of a fault-cored anticline with discrete frictional layers (implementing Huang & Johnson 2016 and Johnson 2018), i.e. a half-space elastic dislocation combined with layer-parallel slip.
- [EKIFaultFold](https://github.com/dosoakley/EKIFaultFold) builds 3D multi-fault kinematic models and fits them with Ensemble Kalman Inversion (Oakley, Cardozo, Vazquez & Røe 2023, *Journal of Structural Geology* 171, 104868).
- [InvertTrishear](https://github.com/dosoakley/InvertTrishear) inverts bedding dip data for trishear parameters with MCMC (Oakley & Fisher 2015, *Journal of Structural Geology*, DOI 10.1016/j.jsg.2015.09.005).

Inputs: fault geometry and slip, elastic moduli, friction, layer thicknesses, or observed dip data for inversion.
Cost: a BEM or FEM solve per model, and thousands of solves for an inversion; minutes to hours, pack-time only.
LOD: not suitable; bake the resulting shape as a residual layer if it is used at all.

Pitfalls: non-unique solutions, dependence on the assumed rheology, and a fit that is only as good as the data. For a fantasy world the value is in the *shapes* such models produce, not in reproducing their physics.

### Fold geometry analysis (FGT)

Not a generator: the [Fold Geometry Toolbox](https://www.mathworks.com/matlabcentral/fileexchange/31694-fgt-fold-geometry-toolbox) analyses 2D rock fold geometry and estimates material properties and shortening (MATLAB, Adamuszek). Use it to measure a reference fold (wavelength/amplitude ratio, dip domains, shortening) and to calibrate the parameters of one of the methods above.

## Practical notes

### Spherical domain and local frames

- Evaluate 3D noise at the unit direction `p`, never 2D noise on latitude and longitude: 2D equirectangular noise pinches at the poles and has a seam at the antimeridian.
- A tangent frame for a fold belt at `p`: given shortening `d` (tangent), `a = normalize(cross(p, d))` is the fold axis, `m = cross(p, a)` is the normal to the axial great circle. Then the signed distance across the belt and the along-axis coordinate are exact and seam-safe:

```text
x = asin(clamp(dot(p, m), -1, 1)) · R      // km across the belt, signed
s = atan2(dot(p, a), dot(p, p0)) · R       // km along the axis, unwrapped about the belt centre p0
```

The branch cut of `atan2` is on the far side of the sphere, where the belt mask is zero.

- `acos(dot(a, b)) · R` is the great-circle distance in km; clamp the dot product to `[-1, 1]` first.
- If a spine is a polyline rather than a great circle, use per-segment distance and take the minimum; a distance field is only C0 where the nearest segment changes, so smooth the spine or sum overlapping segment kernels.

### Fold-train geometry

- The fold axis is perpendicular to the shortening direction: `a = normalize(cross(p, d))`. If `c` is a convergence vector, the belt runs along `cross(p, c)`. Do not orient the belt along the convergence vector itself.
- A useful belt has roughly 3-12 folds across its width: `λ ≈ 2W / n_folds`. Fewer reads as a single ridge; more reads as corrugation.
- Fold aspect ratio `A / λ`: 0.05-0.15 gives open folds, 0.2-0.35 tight folds; past about 0.5 the limbs are vertical and the height-field representation starts to produce cliffs and self-overlap in concept.
- Hinge lines are not straight. Perturb the phase with a low-frequency noise along strike (`φ(s)`), and offset adjacent fold crests en echelon by 0.3-1 λ.
- Lateral ramps: where two anticlines merge, one hinge dies out; fade its amplitude to zero over 0.5-2 λ rather than letting crests cross.
- Superposed folding: two generations at 30°-90° produce domes and basins. In a height field, add their amplitudes; in a data model, keep them as separate layers so each can be faded independently.
- Vergence is a choice, not a symmetry: a fold-thrust belt usually has a dominant foreland vergence, with back-thrusts in the hinterland. Use `v` to skew the profile and `-v` for the occasional back-thrust.

### Wavelength, amplitude, and aliasing

- Include a fold only when `λ >= 2 · spacing`. At yaee's default 25 km spacing, only folds with `λ >= 50 km` can be represented by mask-driven layers; finer folds must be analytic layers that the LOD filter skips.
- A sharp hinge contains harmonics far below `λ`. Smooth the profile with a filter of width at least `spacing`, or use a sine profile at coarse LOD.
- Warping raises local frequency. Check `λ_warp` and the warp gradient before assuming a fold is band-limited.
- The slope of a fold is roughly `A / (λ / 4)`; `A = 1 km`, `λ = 20 km` is about 11°, `A = 2 km`, `λ = 10 km` is about 39°. Use this as a sanity check for cliffs versus hills.
- Apply non-linear steps (clamp, `max`, `pow`) after band filtering. A `pow` before the filter spreads energy to every frequency and breaks nesting.

### Overshoot and clamping

- Fold trains sum: where two anticlines overlap, the height exceeds the per-fold amplitude. Normalize by the maximum of the summed envelope, or clamp to `[−0.5A, A]`.
- Ridged noise has a non-zero mean; re-centre it and scale it so its maximum is 1 before multiplying by a roughness share.
- Keep synclines negative but bounded. A fold field that only adds cannot produce an intermontane basin; a separate negative lobe (or an attenuation layer) is the cheap fix.
- Preserve volume only if the height field is meant to be balanced: raising anticlines without lowering synclines increases the mean height. For a belt on top of an already uplifted world that is acceptable, but it compounds with the base uplift.

### Composition and stacking

- Put folds on top of the broad belt envelope from [01-mountain-belt.md](01-mountain-belt.md), not instead of it: the envelope sets the belt, the fold train sets the texture.
- Order: base uplift → macro fold train → meso fold train → thrust steps → hinge roughness → attenuation of synclines/valleys.
- `Add` for anticlines, thrust relief and roughness; `Attenuate` for synclines and intermontane valleys, so carving scales with what is already there and does not depend on absolute amplitudes.
- Do not stack two layers with the same mask and the same sign: the uplift doubles. If two events overlap, combine masks with `max` or `1 - (1 - m1)(1 - m2)`.
- Cross-fade at belt ends over 50-300 km; a hard mask edge leaves a wall.
- A foreland basin is the negative counterpart just outside the thrust front: mirrors the belt, offset by about one belt half-width, and much shallower.
- Erosion (for example Tzathas et al. 2024, DOI 10.1111/cgf.15033, local copy `docs/research/papers/Analytical_Terrains_EG.pdf`) should run after folds; it changes amplitudes and can remove whole crests, so renormalize after baking it.

### Determinism

- Seed every noise instance from the artifact seed, a stable layer index, and a stable event key (collision time and index), never from map iteration order or the clock.
- Sort collision events by `Time`, then by index, before building features. Two runs with the same seed must give the same stack in the same order.
- If a feature depends on a connected component of samples, sort its samples by sample number before deriving a spine or a seed.

## What yaee gives us to anchor it

Available fields and what each can drive. None of these is a landform; each is a model-generated cue.
The strict readiness assessment in `tectonic-feature-generation-readiness.md` rates folds as a partial cue only for orientation, and insufficient for the structures.

| Cue | Where | Use for folds | Limit |
|-----|-------|---------------|-------|
| `fold_direction` | per-sample 3-component tangent | local shortening direction; fold axis `normalize(cross(p, f))` | not unit length; length is converged distance in 100 km units behind a subduction front; no fold axis is stored |
| `orogeny_type` (0 none, 1 Andean, 2 Himalayan) | per-sample attribute | select collision versus subduction style; mask region | only the last mountain-building event; no history |
| `orogeny_age` (My) | per-sample attribute | age fade, `f = max(0, 1 - age / max_age)` | 0 where no orogeny |
| `uplift` (km/My) | per-sample attribute | amplitude prior for an Andean belt | last simulation step only, subduction only |
| `COLL.Time` (My) | `World.CollisionHistory[i]` | event age, ordering, seed key | one accreted continental terrane per record |
| `COLL.Area` (km²) | `COLL` | belt length/scale prior | terrane area at collision, not the fold area |
| `COLL.PeakSurge` (km) | `COLL` | amplitude prior: `collision_coefficient × area` before the elevation limit | unbounded by the elevation cap; clamp |
| `COLL.InfluenceRadius` (km) | `COLL` | belt half-width, `0..CollisionDistance` | event scalar, not a fold outline |
| `COLL.Centroid` | `COLL` | belt centre on the sphere | zero when the terrane circles the sphere |
| `COLL.ConvergenceDirection` | `COLL` | shortening direction `d` | unit tangent, zero when undefined |
| `COLL.ConvergenceSpeed` (km/My) | `COLL` | amplitude/taper prior, `0..2·MaxPlateSpeed` | relative speed at the centroid only |
| `COLL.Samples[].Influence` | per-event sample list | existing footprint mask, `(1 - (d/r)²)²` | surviving material only; may be empty or diffuse |
| `COLL.Samples[].FoldDirection` | per-event sample list | local anisotropy direction | tangent, length ≤ 1, sample-indexed |
| `TEVT` collision point sets | `World.TectonicEventHistory` | anchors for belt segmentation and suture-side placement | point sets, not contact lines |
| `SFRN` vertices, `Normal`, `Tangent`, `NormalSpeed` | `World.SubductionFrontHistory` | Andean spine; asymmetry side from `Normal`; rate from `NormalSpeed` | independent one-step snapshots, not episodes or tracks |
| `PLAT` final motions + `plate` labels | `World.PlateMotions` | candidate present-day convergence | endpoint motion only |
| `PATH` + `BKIN` | `World.Paths`, `World.BoundaryKinematics` | convergent boundary spine where `NormalSpeed < 0` | final state only; not event-time geometry |
| `crust_type`, `thickness` | per-sample attributes | restrict to continental crust; scale amplitude with thickness | coarse material classes |
| `rock_type` | per-sample attribute | material context: metamorphic core versus sedimentary flanks | a simplified rule, not stratigraphy |
| `Config` priors | `SubductionDistance` 600 km, `SubductionUplift` 0.6 km/My, `CollisionDistance` 1000 km, `CollisionCoefficient` 5e-7/km, `CollisionPenetration` 300 km, `MaxContinentalElevation` 10 km, `SampleSpacing` 25 km, `Duration` 250 My, `TimeStep` 2 My, `MaxPlateSpeed` 100 km/My | initial width, rate and amplitude scale | global settings, not events |

`elevation` is not a terrain foundation and must not be copied as the fold's shape; it can only be used as a sanity check on placement.
Likewise `fold_direction` is a convergence vector, not a measured fold axis: derive the axis, never read it directly.

### From cue to fold belt

1. Collect collision anchors: every `COLL` record with a non-zero `Centroid`, sorted by `Time` then index. If there is none, fall back to connected components of samples with `orogeny_type == 2`, or to `SFRN` vertices with `orogeny_type == 1` nearby.
2. Build the frame at the belt centre `p0 = normalize(Centroid)`:
   `d = normalize(ConvergenceDirection - dot(ConvergenceDirection, p0) p0)` (fall back to the principal axis of the footprint if it is zero);
   `a = normalize(cross(p0, d))`; `m = cross(p0, a)`.
3. Set the belt half-width `W = clamp(InfluenceRadius, 100, 600)` km, or `SubductionDistance / 2` for an Andean belt.
4. Set the wavelength `λ = clamp(2W / n_folds, 25, 150)` km with `n_folds` 3-8; keep `λ >= 2 · SampleSpacing` for the mask-driven part.
5. Set the amplitude `A = clamp(PeakSurge, 0.3, 8)` km for a collision. For an Andean belt, where no `COLL` event exists, use `A = clamp(SubductionUplift · Δt_belt, 0.3, 8)` km with `Δt_belt` the time span of the `SFRN` snapshots used. Fade by age: `f = max(0, 1 - (Duration - Time) / max_age_my)` for a collision event of time `Time`.
6. Estimate shortening for the thrust component: `s ≈ A / sin(ramp_dip)` with a ramp of 20°-30°, or from `ConvergenceSpeed · Δt`. This is a stylistic choice, not a measurement.
7. Cap the feature: centre `p0`, radius `W + 100` km. Drop the belt when the mask maximum is below 0.05 or when `A · f` is below 0.05 km.
8. Never orient the fold train along `ConvergenceDirection`; the folds are perpendicular to it.

## Recommended approach for feature-engine

A stack of small, separate analytic layers per belt, all pure functions of the query direction `p`.
Keeping them separate is what makes exact LOD nesting possible: each layer declares its own shortest wavelength and is skipped independently.

| Layer | Mode | Shortest wavelength | Amplitude | Role |
|-------|------|--------------------|-----------|------|
| `fold_belt_base` | add | `2W` (200-1200 km) | 1-4 km | smooth belt envelope, from `COLL` influence or orogeny mask |
| `fold_train_macro` | add | `λ₁` (50-150 km) | 1-3 km | main anticline/syncline train |
| `fold_train_meso` | add | `λ₂ = λ₁ / 2` (25-75 km) | 0.4-1.5 km | second generation, en echelon |
| `thrust_steps` | add | `w_t` (8-30 km) | 0.3-1.5 km | trishear-like ramp steps, asymmetric forelimbs |
| `fold_hinge_roughness` | add | 3-10 km | 0.1-0.6 km | hinge-line irregularity, ridge texture |
| `fold_synclines` | attenuate | 5-20 km | weight 0.2-0.5 | carve intermontane valleys and synclines |

Construction, once per artifact:

```go
type FoldBelt struct {
    Center     [3]float64 // unit vector, belt centre
    Axis       [][3]float64 // ordered hinge-line direction samples, <= 64
    ShortenDir [3]float64 // unit tangent, shortening direction
    Normal     [3]float64 // unit tangent, normal to the axial great circle
    HalfWidth  float64    // km
    Amplitude  float64    // km
    Wavelength float64    // km, main fold train
    Vergence   float64    // -1..+1
    AgeMy      float64
    EventIndex int
    Seed       uint64
}
```

Per belt:
- Axis and normal from `COLL`: `d = ConvergenceDirection`, `Axis = [{normalize(cross(Centroid, d))}]`, `Normal = cross(Centroid, Axis[0])`.
- Half-width `W = clamp(InfluenceRadius, 100, 600)`.
- Amplitude `A = clamp(PeakSurge, 0.5, 6)`.
- Wavelength `λ = clamp(2W / n_folds, 25, 150)` with `n_folds = 4` by default.
- Vergence `+1` toward the foreland (the side away from the recorded convergence origin, if known), else alternate by event parity.
- Seed from the artifact seed and the event index: `Seed = mix(artifactSeed, uint64(eventIndex)+1)`.
- Cap: centre `Center`, radius `HalfWidth + 200` km.
- If no cue yields a belt, the layers return zero modifiers.

Per query:

```text
n = p
a = axis tangent at the nearest axis sample (normalized)
m = cross(n, a)
x = asin(clamp(dot(n, m), -1, 1)) * R          // km, signed across-belt distance
s = atan2(dot(n, a), dot(n, Center)) * R       // km along the belt, unwrapped about Center
env = (1 - (x / W)^2)^2 if |x| < W else 0      // or the interpolated COLL influence
env *= endTaper(s) * ageFade(AgeMy)

phase = 2π x / λ + phaseNoise(s / (4λ)) + enEchelon(s)
prof  = sin(phase) + 0.3 * Vergence * sin(2 * phase)
fold  = A * env * prof

step  = 0
for each thrust k at x_k:
    u     = clamp((x - x_k) / w_t, -1, 1)
    step += A_t * env * (smootherstep(u) - 0.35 * (1 - smootherstep(u)))

rough  = A_r * env * normalize(ridgedMF(p / λ_r, octaves))
dz     = fold + step + rough
```

Suggested defaults:

| Parameter | Default | Range | Unit |
|-----------|---------|-------|------|
| `half_width` | 200 | 50-600 | km |
| `amplitude` | 1.5 | 0.2-4 | km |
| `wavelength` | 100 | 25-150 | km |
| `n_folds` | 4 | 3-8 | - |
| `vergence` | 0.5 | -1 to 1 | - |
| `thrust_spacing` | 60 | 20-200 | km |
| `thrust_uplift` | 0.7 | 0-2 | km |
| `trishear_width` | 10 | 3-25 | km |
| `hinge_roughness` | 0.25 | 0-0.6 | share of amplitude |
| `roughness_wavelength` | 5 | 1-15 | km |
| `max_age_my` | 300 | 0-1000 | My |

Implementation notes:
- Evaluate every noise in 3D at `p`, so folds are continuous across poles and the antimeridian.
- Declare `ScaleKm` from `λ₁` for the macro train, `λ₂` for the meso train, and `w_t` for the thrust steps; never from the finest roughness octave for a macro layer.
- Apply the mask to every band before summing; then the band-limited sum is exactly the coarse answer plus the residual.
- The attenuation layer is the documented exception to exact nesting; keep its weight low enough that a LOD switch changes the surface by less than the residual of the skipped fold band.
- Clamp `dz` per layer to `[-0.5 · amplitude, amplitude]`, and clamp the total belt stack to `[-2, 8]` km unless a deeper basin is wanted.
- Center ridged noise and scale its maximum to 1 before multiplying by `hinge_roughness`.
- Seed from `FoldBelt.Seed`, and sort belts by `(AgeMy, EventIndex)`.

Acceptance checks:
- The mask is zero at the bounding cap edge.
- The fold axis is perpendicular to the convergence direction (dot product about 0).
- The added height is at most the sum of the per-layer amplitudes.
- No NaN at either pole or at the antimeridian.
- The same query and artifact give the same answer bit for bit.
- At a coarse spacing, the answer equals the fine answer minus the skipped octaves' contribution for every additive layer; only `fold_synclines` is allowed to differ by attenuation.

## References

- Suppe, J. (1983). Geometry and kinematics of fault-bend folding. *American Journal of Science* 283. [https://ajsonline.org/article/60277.pdf](https://ajsonline.org/article/60277.pdf) (subscription journal; the AJS file is an image-only scan).
- Erslev, E. A. (1991). Trishear fault-propagation folding. *Geology* 19, 617-620. (Paywalled; cited for the origin of the trishear model.)
- Hardy, S., & Allmendinger, R. W. (2011). Trishear: A Review of Kinematics, Mechanics, and Applications. In *Thrust Fault-Related Folding*, AAPG Memoir 94. (Paywalled; cited for the parameter-trade-off caveat.)
- Allmendinger, R. W. (1998). Inverse and forward numerical modeling of trishear fault-propagation folds. *Tectonics* 17(4), 640-656. DOI 10.1029/98TC01907 (free access at the publisher).
- Michel, E., Emilien, A., & Cani, M.-P. (2015). Generation of Folded Terrains from Simple Vector Maps. *Eurographics 2015 Short Papers*. [https://diglib.eg.org/server/api/core/bitstreams/fd4e5c48-fa92-4f41-a8ff-37caafc5a81c/content](https://diglib.eg.org/server/api/core/bitstreams/fd4e5c48-fa92-4f41-a8ff-37caafc5a81c/content) (open access; DOI 10.2312/egsh.20151019).
- Cordonnier, G., Cani, M.-P., Benes, B., Braun, J., Galin, E., Peytavie, A., & Guérin, E. (2018). Sculpting Mountains: Interactive Terrain Modeling Based on Subsurface Geology. *IEEE TVCG* 24(5), 1756-1769. [https://www.cs.purdue.edu/homes/bbenes/papers/Cordonnier18TVCG.pdf](https://www.cs.purdue.edu/homes/bbenes/papers/Cordonnier18TVCG.pdf) (author copy; DOI 10.1109/TVCG.2017.2689022).
- Paris, A., Galin, E., Peytavie, A., Guérin, E., & Gain, J. (2019). Terrain Amplification with Implicit 3D Features. *ACM Transactions on Graphics* 38(5), Article 147. [https://hal.science/hal-02273097v1/document](https://hal.science/hal-02273097v1/document) (open copy; DOI 10.1145/3342765).
- Blender Foundation. Cycles `svm_musgrave.h`, v2.79 (Musgrave ridged multifractal). [https://raw.githubusercontent.com/blender/blender/v2.79/intern/cycles/kernel/svm/svm_musgrave.h](https://raw.githubusercontent.com/blender/blender/v2.79/intern/cycles/kernel/svm/svm_musgrave.h)
- Peck, J. (Auburn). FastNoiseLite, HLSL implementation. [https://raw.githubusercontent.com/Auburn/FastNoiseLite/master/HLSL/FastNoiseLite.hlsl](https://raw.githubusercontent.com/Auburn/FastNoiseLite/master/HLSL/FastNoiseLite.hlsl)
- Quilez, I. Warping, or domain distortion. [https://iquilezles.org/articles/warp/](https://iquilezles.org/articles/warp/)
- Turner, S. (2016). Time for A Stretch! *Here Dragons Abound*. [https://heredragonsabound.blogspot.com/2016/11/time-for-stretch.html](https://heredragonsabound.blogspot.com/2016/11/time-for-stretch.html)
- Adamuszek, M. FGT - Fold Geometry Toolbox. *MATLAB Central File Exchange*. [https://www.mathworks.com/matlabcentral/fileexchange/31694-fgt-fold-geometry-toolbox](https://www.mathworks.com/matlabcentral/fileexchange/31694-fgt-fold-geometry-toolbox)
- Oakley, D. O. S. InvertTrishear. [https://github.com/dosoakley/InvertTrishear](https://github.com/dosoakley/InvertTrishear)
- Oakley, D. O. S. LayeredFoldBEM. [https://github.com/dosoakley/LayeredFoldBEM](https://github.com/dosoakley/LayeredFoldBEM)
- Oakley, D. O. S. EKIFaultFold. [https://github.com/dosoakley/EKIFaultFold](https://github.com/dosoakley/EKIFaultFold)
- Wikipedia. Thrust fault (fault-bend folds, fault-propagation folds, duplexes). [https://en.wikipedia.org/wiki/Thrust_fault](https://en.wikipedia.org/wiki/Thrust_fault)
- Cortial, Y., Peytavie, A., Galin, E., & Guérin, E. (2019). Procedural Tectonic Planets. *Computer Graphics Forum* 38(2). DOI 10.1111/cgf.13614. Local copy: `docs/research/papers/2019-Procedural-Tectonic-Planets.pdf`.
- Tzathas, P., Gailleton, B., Steer, P., & Cordonnier, G. (2024). Physically-based analytical erosion for fast terrain generation. *Computer Graphics Forum* 43(2). DOI 10.1111/cgf.15033. Local copy: `docs/research/papers/Analytical_Terrains_EG.pdf`.
