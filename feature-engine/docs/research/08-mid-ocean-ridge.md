# Mid-ocean ridge, oceanic transform, and fracture zone

> This is a resource, not a specification. It serves feature generation: take
> what helps a generated world look better, ignore the rest, and let the
> review of generated worlds decide.

Generation research for glossary feature 8. This is a resource for building a
stylized feature from whatever cues a world provides; it is not a
reconstruction of a real spreading system and not authoritative geology.

Units: km, My, and mm/y. 1 mm/y is exactly 1 km/My.

## 1. What it is

A mid-ocean ridge is a divergent plate boundary where new oceanic lithosphere
forms. The same boundary system produces three related forms:

| Component | Form | Typical Earth dimensions | What a generator outputs |
|-----------|------|--------------------------|--------------------------|
| Ridge axis | Line or arc on the sphere; axial high or axial rift valley | Crest depth about 2.5-2.6 km below sea level; slow-spreading rift valley 1-3 km deep and 10-20 km wide; fast-spreading axial high several hundred m high | Axis polyline, axial elevation profile, spreading direction, half-rate |
| Ridge flank | Band hundreds to thousands of km wide on both sides | Depth rises from about 2.5 km at the axis to about 6 km at old ages; abyssal hills cover >30% of the ocean floor | Age field, flow-line distance, abyssal-hill fabric |
| Transform fault | Active strike-slip offset between ridge segments | Offsets of tens to hundreds of km; transform valley 10-20 km wide; walls commonly >1 km above the valley floor | Active segment connecting two axis segments; lateral motion; trough |
| Fracture zone | Inactive trace of an old transform, extending away from the ridge | Hundreds to thousands of km long; trough 10-20 km wide; ridge-ward walls uplifted; crust age differs across it | Static lineation on both flanks; age discontinuity; trough and wall relief |
| Ridge segment | Axis between two discontinuities | Hierarchy of about 600±300, 140±90, 20±10, and 7±5 km | Segment IDs, boundary classification, along-axis depth profile |
| Spreading fabric | Abyssal hills and fault blocks parallel to the ridge | Pacific examples 50-300 m high, 2-5 km wide, 10-20 km long | Anisotropic noise oriented by ridge direction and damped by age |

Key relations:

- Elevation follows age, not distance: young crust is shallow and old crust is
  deep. The first-order curve is `d(t) = d_r + c·sqrt(t)` with `d_r` about
  2.5-2.6 km and `c` about 0.35-0.39 km/sqrt(Ma) (see 2.3).
- Spreading rate controls axial morphology. Slow ridges (<40 mm/y full rate)
  have rift valleys; fast ridges (>90 mm/y) have axial highs; intermediate
  ridges (40-90 mm/y) can have either.
- Transforms offset the axis; fracture zones are their inactive, older traces.
  A fracture zone is not an active transform and must not be animated as one.
- Abyssal-hill fabric is ridge-parallel and records the ridge direction at the
  time the crust formed; it is not the direction of the present axis.

## 2. Generation methods

### 2.1 Ridge-axis template blended by distance

**Output.** Per-sample elevation near a ridge, with a recognizable axial profile
and a ridge-parallel direction field for later fabric. In the source the result
is a coarse crust elevation; the fine relief is added separately.

**Inputs.** Plate polygons, ridge polylines, a per-sample crust record, and the
distance to the ridge and to the closest plate.

**Method.** For a sample `p`, let `d_r(p)` be the distance to the ridge and
`d_p(p)` the distance to the closest plate. Define
`a = d_r / (d_r + d_p)`. Blend the interpolated crust elevation between plates,
`z_bar(p,t)`, with a template ridge profile `z_r(p,t)`:

```text
z(p, t+dt) = a·z_bar(p,t) + (1-a)·z_r(p,t)
```

The local ridge-parallel direction is computed by projecting `p` onto the ridge
at `q` and taking `r(p) = (p - q) × p` (normalized). `r` is used to orient the
fault fabric and the fine oceanic noise. New samples are created in the ridge
region, assigned to the nearest plate, and given crust parameters.

**Key parameters (source values).** Time step 2 My; ridge crest `z_r` = -1 km in
the paper's example (Earth-like crest is about -2.5 km and yaee's default is
-2.5 km); abyssal plains `z_a` = -6 km; trench `z_t` = -10 km; maximum plate
speed 100 mm/y; oceanic dampening `e_o` = 0.04 mm/y = 0.04 km/My. Global
resampling runs every 10-60 iterations, and oceanic crust generation every
10-60 time steps, depending on maximum plate speed.

**Cost and LOD.** The source is not LOD-native: it resamples the whole sphere.
Oceanic crust generation dominates cost, and cost grows steeply with sample
count. At 500k samples (35 km spacing, 6370 km radius), oceanic crust generation
is 13.1 s and plate rifting 7.7 s per time step, while subduction, collision,
and elevation together are 1.9 s. At 60k samples (102 km) the same totals are
0.58 s, 0.23 s, and 0.19 s. In a band-limited engine, the axial profile (10-40
km wide) and the fine fabric (km-scale) must be separate sub-features; only the
ridge swell is visible at coarse spacing.

**Source.** Cortial, Peytavie, Galin, Guérin, *Procedural Tectonic Planets*,
Computer Graphics Forum 38(2), 2019, §4.3 and §6. [1]

**Code.** No public code is listed in the paper.

### 2.2 Seafloor age tracers and an age grid

**Output.** A per-location age of oceanic crust, from which bathymetry and
fabric amplitude are computed. The method tracks the age of the lithosphere
from creation at a ridge to destruction at a subduction zone.

**Inputs.** A plate reconstruction with labelled ridge and subduction
boundaries, a plate velocity field, and (optionally) continent masks.

**Method.** Sample ridge arcs at spacing `dR`; add tracers on both sides of the
ridge at 30 km offset so each side inherits the correct plate velocity; advect
tracers with the plate velocity field; increment age by `dt`; delete tracers
that cross a subduction zone or enter a continent; interpolate tracer ages onto
a regular grid.

**Key parameters (source values).** `dR` = 20-50 km ridge sampling; `dS` =
15-30 km subduction sampling; tracer offset 30 km; `dt` = 1 My; subduction
detection radius 100 km; initial tracer age 1 My (equivalent to 3 cm/y for the
first 1 My).

**Cost and LOD.** Cost scales with ridge length divided by `dR`, times the
number of time steps, times tracer count. The output is a smooth age field, so
it is LOD-cheap once built: one scalar per sample. The expensive part is the
history, not the query. For a generator with no history, a static age proxy
(flow-line distance divided by half-rate) is the cheap substitute.

**Source.** Karlsen, Domeier, Gaina, Conrad, *A Tracer-Based Algorithm for
Automatic Generation of Seafloor Age Grids from Plate Tectonic
Reconstructions*, arXiv:1910.03351. [2]

**Code.** TracTec, Python, listed in the paper as `doi:10.5281/zenodo.3383154`.

### 2.3 Age-depth subsidence

**Output.** A smooth bathymetric profile across the ridge flanks and abyssal
plains. It supplies the large-scale shape that all finer ridge features sit on.

**Inputs.** Crust age in Ma, or a proxy for age (distance from axis divided by
half-spreading rate). No noise or masks are required.

**Models and parameters.**

```text
half-space cooling:  d(t) = d_r + c·sqrt(t)
  d_r = 2.5-2.6 km (ridge crest depth)
  c   = 0.35 km/sqrt(Ma) (eastern Pacific) or 0.39 km/sqrt(Ma) (Atlantic/Indian)

plate model (Parsons & Sclater 1977):  d(t) = 6.4 - 3.2·exp(-t/62.8) km
  valid approximately for t >= 20 Ma; approaches 6.4 km asymptotically
```

The plate model parameters are about 125 km lithosphere thickness, 1350 °C at
the base and young edge, and `alpha` about 3.2e-5 /°C. A practical generator
uses the square-root curve for young crust and either the exponential or a
clamped asymptote for old crust. yaee's own ocean model instead relaxes
elevation toward the abyssal value exponentially with
`z -= (1 - z/z_a)·k·dt`; with `z_a` = -6 km and `k` = 0.17 km/My the time
constant is `|z_a|/k` = 35 My.

**Cost and LOD.** O(1) per sample, no aliasing (the curve is smooth). Include it
at every spacing. It is the first sub-feature to build and the base for all
others.

**Source.** Seafloor depth versus age, Wikipedia [3], summarizing Parsons &
Sclater (1977) and Stein & Stein (1992), both paywalled.

**Code.** None needed; the equations above are complete.

### 2.4 Axial morphology from spreading rate

**Output.** The shape of the ridge crest: a rift valley on slow ridges, an
axial high on fast ridges, and a transitional form in between.

**Inputs.** Full spreading rate `v` (mm/y), or half-rate `v/2`, plus a
per-segment magma-supply proxy if available.

**Key parameters.**

| Regime | Full rate | Axial form | Dimensions |
|--------|-----------|------------|------------|
| Ultraslow | <20 mm/y | Amagmatic and magmatic segments; rift valley | Rift valley |
| Slow | 10-40 mm/y | Rift valley (can be axial high where magma supply is high, e.g. Reykjanes) | Valley 1-3 km deep, 10-20 km wide; crest relief up to about 1 km |
| Intermediate | 40-90 mm/y | Either axial high or rift valley | Transitional |
| Fast | >90 mm/y | Axial high | Several hundred m high; no rift valley |

The axial depth also varies along a segment: shallow at mid-segment, deep at
transform and overlapping-spreading-center ends. The amplitude is larger on
slow ridges.

**Cost and LOD.** O(1) per sample for a cross-axis profile. The valley or high
is 10-20 km wide, so it is below the band at 25 km spacing (requires spacing
<5-20 km). At coarse spacing, keep only the along-axis depth undulation and the
ridge swell.

**Source.** Macdonald, *Mid-Ocean Ridge Tectonics, Volcanism and
Geomorphology* [4]; Mid-ocean ridge, Wikipedia [5].

**Code.** None needed.

### 2.5 Segmentation, transforms, and fracture-zone traces

**Output.** A segmented axis, active transform offsets, and inactive
fracture-zone lineations on both flanks, with an age discontinuity across each
trace.

**Inputs.** Ridge polylines, spreading direction, and a segmentation rule.
Offsets can be generated explicitly or emerge from plate kinematics.

**Key parameters.**

- Segment hierarchy (length, longevity): first order 600±300 km, about 5 My;
  second order 140±90 km, 0.5-5 My; third order 20±10 km, 10^4-10^5 y; fourth
  order 7±5 km, about 10^3 y.
- First-order discontinuities are transform faults; their off-axis trace is a
  fracture zone.
- Transform offsets: tens to hundreds of km. Examples: Vema 320 km; Romanche
  more than 640 km; Charlie-Gibbs 350 km and a 2000 km trace.
- Fracture-zone relief: transform valley floor 10-20 km wide; walls >1 km above
  the floor and extending >50 km along it; Romanche trench 7758 m deep, 300 km
  long, 19 km wide; Mendocino has 800-1200 m depth contrast across it.

**Method sketch.** Identify first-order boundaries from the largest offsets.
For each offset, connect the two axis endpoints with a transform segment, and
extend a trace from both ends along the spreading direction (the flow line) for
as long as the offset persists. Do not smooth crust age across the trace: the
two sides have different ages. The relief is a narrow trough, commonly with an
uplifted transverse ridge, superimposed on the age step.

**Cost and LOD.** O(number of segments) to build; O(1) per query with a segment
index and distance field. Fracture-zone width (10-20 km) and wall relief are
sub-band at 25 km spacing; the age step and the long trace are visible at all
spacings. Transform traces are piecewise great-circle or small-circle arcs; use
spherical distance, not latitude/longitude boxes.

**Source.** Macdonald [4]; Fracture zone, Wikipedia [6].

**Code.** None found in the opened sources.

### 2.6 Abyssal-hill fabric

**Output.** Ridge-parallel, fault-bounded hills and intervening troughs on the
ridge flanks, with amplitude and wavelength controlled by spreading rate and
magma supply.

**Inputs.** Age or distance from the axis, spreading rate, ridge direction, and
a noise field. The fabric is created near the axis and stretched as the crust
moves away.

**Key parameters.**

- Pacific examples: 50-300 m high, 2-5 km wide, 10-20 km long.
- Abyssal hills cover more than 30% of the ocean floor.
- Spacing grows with spreading rate: the abstract of a global analysis reports
  about 99 ky per (cm/y) at intermediate half-rates and about 38 ky at fast
  half-rates. At a 3 cm/y half-rate (intermediate), 99 ky gives about 3 km
  spacing. At 5 cm/y (fast), 38 ky gives about 1.9 km.

**Method sketch.** Use anisotropic noise stretched along the ridge direction,
with the fabric wavelength growing with age as the crust moves away, then
attenuate it by sediment. Or generate horst-graben blocks directly as
ridge-parallel strips with random lengths and throw, then advect them.

**Cost and LOD.** O(octaves) per sample. The shortest wavelength is 2-5 km, so
at 25 km spacing the entire fabric is below the band and must contribute zero.
It becomes visible at spacing below about 1-2.5 km. This makes it a fine-LOD
sub-feature, not part of the base ridge shape.

**Source.** Abyssal hill, Wikipedia [7]; the spacing figures are from the
abstract of a PNAS paper (2022, `doi:10.1073/pnas.2204761119`), abstract only,
no full-text access.

**Code.** No dedicated public code found in the opened sources.

### 2.7 Ridged multifractal noise

**Output.** Sharp-crested, craggy detail: the standard primitive for ridge-like
fabric and fault scarps. It is a generic noise layer, not a ridge model.

**Inputs.** A 3D position (unit direction on the sphere), a seed, and octave
parameters. No masks or plate data.

**Algorithm.** Sum octaves of Perlin-like noise, each rectified by an absolute
value and weighted by the previous octave's value:

```text
weight = 1
for each octave:
    signal = 1 - abs(noise(p))
    signal = signal^2
    signal *= weight
    weight = clamp(signal * gain, 0, 1)
    value += signal
```

There is no persistence parameter; the multifractal weighting replaces it.
The output usually lies in [-1, 1], but is not guaranteed to; with one octave it
lies in [-1, 0].

**Key parameters.** Octaves 1-8 (source allows up to its maximum, commonly 30);
frequency of the first octave sets the largest feature; lacunarity 1.5-3.5
(frequency multiplier, default 2); seed. There is no persistence control: the
multifractal feedback sets the octave weights. Output is normalized and clamped
before use as a height.

**Cost and LOD.** O(octaves) per sample. Each octave has a known wavelength, so
it maps directly to a band-limited composer: include octaves with wavelength
above `2·spacing`. Ridged noise has sharp crests and a broad spectrum, so
unbanded use aliases badly.

**Source.** libnoise `RidgedMulti` documentation [8], after F. K. Musgrave,
*Texturing & Modeling: A Procedural Approach*, 3rd ed., Morgan Kaufmann, 2002
(book, no link).

**Code.** libnoise, C++ (open source).

### 2.8 Oriented fault noise

**Output.** Fine fault and fracture fabric aligned with the ridge, with fault
density decreasing as crust ages.

**Inputs.** The local ridge-parallel direction `r`, crust age `a_o`, and a
noise basis.

**Method.** Use 3D anisotropic Gabor noise oriented by `r`, modulating
amplitude by age so faults are strongest in young crust. Add a high-frequency
gradient-noise sum as a detail layer. In the source this is the procedural
amplification of the coarse oceanic crust, not a separate tectonic stage.

**Key parameters.** Orientation from `r`; frequency bands from the desired
fault spacing (km-scale); age decay from the crust age record. The paper does
not publish a full parameter table for this layer.

**Cost and LOD.** O(kernel samples) per octave. Each frequency band is
LOD-filterable; the orientation field must be continuous within a segment and
discontinuous across transforms.

**Source.** Cortial et al. 2019, §6 [1].

**Code.** No public code is listed in the paper.

## 3. Practical notes

### 3.1 Parameter ranges

| Quantity | Conservative range | Earth-like default |
|----------|--------------------|--------------------|
| Ridge crest depth | -3 to -1 km | -2.5 km |
| Abyssal plain depth | -6.5 to -5 km | -6 km |
| Fracture-zone trough / wall | -2 to +1 km relative to surroundings | -1 km trough, +0.5 km wall |
| Axial valley depth | 0.5-3 km | 1-2 km (slow ridge) |
| Axial high height | 0.1-0.6 km | 0.3 km (fast ridge) |
| Ridge swell amplitude | 1-3.5 km over the flank | 3.5 km (crest to abyssal) |
| Abyssal hill height | 30-500 m | 50-300 m |
| Abyssal hill width | 1-10 km | 2-5 km |
| Fracture-zone width | 5-30 km | 10-20 km |
| Transform offset | 10-1000 km | 50-300 km |
| Full spreading rate | 10-200 mm/y | 20-100 mm/y |

### 3.2 Geometry and seams

- Work in 3D unit vectors and spherical distances. Do not evaluate noise in
  latitude/longitude: it stretches near the poles and seams at the antimeridian.
- The ridge direction field is undefined at a transform and flips sign across
  it. Index by segment ID and compute direction per segment; never interpolate
  one global direction field through a transform.
- A fracture zone separates crust of different ages. Nearest-ridge assignment
  must not cross the transform, or the age field smooths over the fracture and
  the feature disappears.
- Use great-circle or small-circle arcs for axis and fracture traces. A
  latitude/longitude polyline is not a ridge.
- Keep the axis and its traces closed across the sphere. The Fibonacci point
  set and spherical Delaunay triangulation in the source are one way to get a
  uniform sample set; yaee's sample positions are another.

### 3.3 Aliasing and LOD

- Declare the shortest wavelength of each sub-feature and include only bands
  with `wavelength > 2·spacing`.
- At 25 km spacing, the axial valley (10-20 km wide), fracture-zone trough
  (10-20 km), and abyssal hills (2-5 km wide, 10-20 km long) are all below the
  band. Only the ridge swell (hundreds of km) and the long fracture-zone age
  step survive.
- At 2-5 km spacing the axial valley, transform trough, and abyssal hills start
  to come in; at 1 km they are fully resolved. At 100 m spacing, the fault-scale
  noise is visible.
- Prefer many octaves with a smooth amplitude falloff over one high-frequency
  noise: the band filter then removes fine octaves without changing the coarse
  shape.
- Ridged noise has crests sharper than its base frequency suggests. Band-limit
  before rectification where possible, or accept that the finest band adds
  only roughness around a stable coarse crest.

### 3.4 Amplitude, clamping, and over/undershoot

- Ridged multifractal output is not strictly bounded. Normalize by the sum of
  weights, then clamp to [-1, 1].
- The square-root depth curve keeps growing; clamp at the plate-model asymptote
  (about 6.4 km) or at the abyssal elevation.
- A ridge crest must not exceed sea level unless a volcanic island is
  intended. Clamp the ocean-floor sum to `z <= 0`, and add islands as a
  separate feature with its own mask.
- Fracture-zone walls can rise above the surrounding crust; do not clamp them
  to the trough depth.
- Keep each sub-feature's output bounded so stack order does not produce
  runaway relief. Use attenuation for cuts and a separate additive trough for
  the floor.

### 3.5 Composition order

One workable order for an ocean-floor stack:

1. `ridge_swell` (Add, positive): broad thermal rise over oceanic crust near a
   divergent boundary.
2. `ridge_axis` (Add, signed): axial valley (negative) or axial high
   (positive), narrow.
3. `abyssal_hills` (Add, small positive/negative): ridge-parallel fabric,
   damped by age and sediment.
4. `transform_trough` (Attenuate, then Add negative): cut the axis relief
   across the active transform, then deepen the trough.
5. `fracture_zone` (Attenuate, then Add negative and a wall positive): static
   traces on both flanks, with an age step across.
6. `sediment_smoothing` (Attenuate): flatten abyssal hills toward the abyssal
   plains far from the ridge.

Attenuation is appropriate for 4 and 5 because they cut relief whose amplitude
they do not know. Additive layers nest exactly under band limitation;
attenuation does not, which is acceptable only for cuts.

### 3.6 Masking rules

- Select oceanic crust by crust type or material cohort, not by elevation.
- Select the ridge neighborhood by a divergent plate-boundary proxy or by the
  inherited `ridge_direction` and `oceanic_age` fields, not by "highest
  elevation".
- Select transforms by a lateral-motion boundary proxy, not by a trench shape.
- Select fracture zones only where an offset trace can be derived; do not
  label every lineation a fracture zone.
- A fracture zone is inactive. Do not apply active strike-slip displacement,
  do not animate it, and do not call it a transform.

## 4. What yaee gives us to anchor it

### 4.1 Available fields

| Cue | Where | What it supports | Limit |
|-----|-------|------------------|-------|
| `ridge_elevation_km`, `abyssal_elevation_km`, `trench_elevation_km` | `META/config` | Amplitude limits for crest, plains, trough | Scalars, not a ridge trace |
| `oceanic_dampening_km_per_my` | `META/config` | Age-depth relaxation rate (default 0.17; 35 My time constant) | Global rate, no local thermal state |
| `duration_my`, `time_step_my`, `max_plate_speed_km_per_my` | `META/config` | Maximum age, segment spacing, flow-line length | Model settings, not events |
| `PLAT` endpoint rotations and speeds | `PLAT` | Spreading sense and rate at a boundary | Final motion only; no history |
| Plate labels plus sample adjacency | `ATTR`/`TRIS` | Candidate divergent or lateral boundary neighborhoods | YAEE-model boundary proxy, not a fault |
| `crust_type` | `ATTR` | Oceanic mask | Coarse per-sample class |
| `oceanic_age` | `ATTR` | Age proxy for subsidence and fabric damping | Inherited from formation; not an event history |
| `ridge_direction` | `ATTR` | Fabric orientation at formation | Not the present axis trace |
| `CRDM` material cohorts | `CRDM` | Stable material-origin IDs to keep fabric continuous across spreading | No geological province identity; dominant-source interpolation can lose minority cohorts |
| `PATH` plate-boundary spline | `PATH` | Optional final-boundary proxy | Final contour output, not event-time geometry or a suture |
| `elevation` | `ATTR` | Model-generated numerical cue only | Not bathymetric truth and not a terrain base |

### 4.2 Verdicts

From `tectonic-feature-generation-readiness.md` §8 and the Y5 table:

| Feature | Verdict | Why |
|---------|---------|-----|
| 8a Mid-ocean ridge | insufficient -> partial cue only for a candidate present/recent spreading system | Oceanic `crust_type`, `oceanic_age`, `ridge_direction`, candidate divergent interfaces, and final `PLAT` kinematics locate a spreading neighborhood. No complete axis/segment history, spreading-rate history, magma supply, thermal structure, or validated bathymetry. `ridge_direction` is inherited, not an axis trace. |
| 8b Oceanic transform | insufficient -> partial cue only for a candidate active lateral-motion boundary | Oceanic plate-interface proxies plus endpoint relative motion find currently mostly strike-slip oceanic boundaries. `PATH` is an optional proxy. No transform/ridge offset history, active-section geometry, or slip history. This is not a fracture zone. |
| 8c Fracture zone | insufficient -> insufficient | Age and ridge-direction fields give fabric cues. YAEE does not record inactive transform traces, their ages, offset history, or preserved fracture-zone bathymetry. A fabric direction is not a fracture-zone line. |

The readiness document's safe cue for §8 is that the global parameters can
parameterize a separately generated generic spreading system; without excluded
per-sample fields or `PATH`, no spatial ridge, transform, or fracture-zone cue
is available. With Y5 spatial registration, the ridge and transform verdicts
become partial cues, but the fracture zone remains insufficient. The generator
must therefore synthesize its own segment geometry and fracture traces from a
stylized spreading model, using yaee only for placement, orientation, age, and
material context.

### 4.3 What not to infer

- Elevation is not bathymetry. Do not fit a ridge profile to yaee's elevation
  sign or treat the highest oceanic sample as the axis.
- `ridge_direction` is a sample property inherited from where the crust
  formed. It is not the current ridge axis and not a transform direction.
- Final plate motion does not recover earlier spreading history. Do not draw
  fracture zones from a single endpoint rotation as if they were event traces.
- A plate boundary is not a fault, a transform, or a fracture zone. Treat it as
  a YAEE-model boundary proxy.
- `oceanic_age` is not a validated isochron age. Use it as a relative cue, and
  keep its uncertainty in the feature parameters.

## 5. Recommended approach for feature-engine

### 5.1 Split by scale

The feature has components from a few km to hundreds of km and cannot declare
one shortest wavelength. Split it into sub-features:

| Sub-feature | Shortest wavelength | Mode | Mask | Output |
|-------------|---------------------|------|------|--------|
| `ridge_swell` | 300-500 km | Add | Oceanic crust within 1000-2000 km of a candidate divergent boundary | +1 to +3.5 km, tapering with distance and age |
| `ridge_axis` | 15-40 km | Add | Within 20-40 km of the axis | Axial valley -1 to -3 km, or axial high +0.2 to +0.6 km |
| `abyssal_hills` | 2-8 km | Add | Oceanic, age > 2 My, away from axis and fracture zones | 50-300 m, anisotropic, ridge-parallel |
| `transform_trough` | 8-20 km | Attenuate then Add | Candidate active lateral boundary in oceanic crust | Cut 0.3-0.8, then -0.5 to -2 km |
| `fracture_zone` | 8-20 km | Attenuate then Add | Traces extending from transforms along flow lines | Cut 0.2-0.6, then -0.5 to -1.5 km trough and +0.3 to +1 km wall |
| `sediment_smoothing` | 20-100 km | Attenuate | Old oceanic crust far from the axis | Flatten abyssal hills toward the plains |

`ridge_swell` is the only sub-feature reliably visible at yaee's default 25 km
spacing. The others declare their scale and are skipped by the band filter
until the query is fine enough.

### 5.2 Derivation pipeline

1. In `Env`, interpolate at the query point: plate ID, crust type,
   `oceanic_age`, `ridge_direction`, and material cohort. Build once per
   artifact a boundary-segment index from sample adjacency and plate labels.
2. Classify each boundary segment by relative motion. With final plate
   velocities `v_i`, `v_j` and boundary normal `n` (pointing from `i` to `j`),
   `(v_j - v_i)·n > 0` is divergent, `< 0` convergent, and the tangential part
   gives the lateral component. Record segment endpoints, length, normal, and
   relative speed.
3. Build axis polylines from divergent segments. Merge collinear segments;
   keep segment IDs. Where two axis polylines are offset, insert a transform
   connector and give the two sides different IDs.
4. For each oceanic query, find the nearest axis point `q` and its segment.
   Compute signed cross-axis distance, flow-line distance, and a bilateral age
   proxy: use yaee's `oceanic_age` where present, otherwise
   `distance / (0.5·relative speed)`.
5. Extend fracture-zone traces from each transform along the local flow line.
   Keep the age discontinuity across the trace: do not interpolate age across
   the segment ID change.
6. Evaluate the sub-features in the order in 3.5. Each noise octave is
   independently band-checked.
7. Optionally export facts: ridge segment regions, transform regions, and
   fracture-zone regions with stable content-derived IDs.

### 5.3 Acceptance checks

- `oceanic_age` or the age proxy increases monotonically away from the axis on
  each side, and jumps rather than smooths at a fracture zone.
- `abyssal_hills` azimuth equals `ridge_direction` modulo 180 degrees on each
  side, and rotates across a transform or fracture zone.
- A zero mask gives a zero modifier.
- The same seed and artifact give the same answer.
- At 25 km spacing, `abyssal_hills` contributes exactly zero by band; at 1 km
  it contributes its full octave sum.
- Ridge crest stays below sea level unless an island sub-feature is enabled.
- Fracture zones are static: no time-dependent offset, no slip, no animation.
- The composed ocean floor stays above the trench elevation and below sea
  level.

### 5.4 Non-goals

- No reconstruction of a real spreading history from yaee.
- No animation of transforms or fracture zones.
- No sediment stratigraphy, hydrothermal vents, or ocean chemistry.
- No claim that a YAEE plate boundary, `PATH` spline, or elevation contour is
  a ridge axis, transform, or fracture zone.

## 6. References

Opened for this document:

1. Y. Cortial, A. Peytavie, E. Galin, E. Guérin. *Procedural Tectonic
   Planets.* Computer Graphics Forum 38(2), 2019.
   [hal-02136820](https://hal.science/hal-02136820v1). Read from the local PDF
   `docs/research/papers/2019-Procedural-Tectonic-Planets.pdf`.
2. K. S. Karlsen, M. Domeier, C. Gaina, C. P. Conrad. *A Tracer-Based
   Algorithm for Automatic Generation of Seafloor Age Grids from Plate
   Tectonic Reconstructions.* arXiv:1910.03351.
   [ar5iv](https://ar5iv.labs.arxiv.org/html/1910.03351).
3. *Seafloor depth versus age.* Wikipedia.
   [Seafloor_depth_versus_age](https://en.wikipedia.org/wiki/Seafloor_depth_versus_age).
   Summarizes Parsons & Sclater (1977) and Stein & Stein (1992), both
   paywalled.
4. K. C. Macdonald. *Mid-Ocean Ridge Tectonics, Volcanism and Geomorphology.*
   Review chapter.
   [PDF](https://macdonald.faculty.geol.ucsb.edu/papers/Macdonald%20Mid-Ocean%20Ridge%20Tectonics.pdf).
5. *Mid-ocean ridge.* Wikipedia.
   [Mid-ocean_ridge](https://en.wikipedia.org/wiki/Mid-ocean_ridge).
6. *Fracture zone.* Wikipedia.
   [Fracture_zone](https://en.wikipedia.org/wiki/Fracture_zone).
7. *Abyssal hill.* Wikipedia.
   [Abyssal_hill](https://en.wikipedia.org/wiki/Abyssal_hill).
8. libnoise. *noise::module::RidgedMulti class reference.*
   [RidgedMulti](https://libnoise.sourceforge.net/docs/classnoise_1_1module_1_1RidgedMulti.html).

Cited without an opened link:

- F. K. Musgrave. *Texturing & Modeling: A Procedural Approach.* 3rd ed.,
  Morgan Kaufmann, 2002. Book; the ridged-multifractal source is described in
  libnoise's documentation [8].
- B. Parsons, J. G. Sclater. *An analysis of the variation of ocean floor
  bathymetry and heat flow with age.* J. Geophys. Res. 82(5), 1977. Paywalled.
- C. A. Stein, S. Stein. *A model for the global variation in oceanic depth and
  heat flow with lithospheric age.* Nature 359, 1992. Paywalled.
- *Influence of late Pleistocene sea-level variations on midocean ridge
  spacing in faulting simulations and a global analysis of bathymetry.* PNAS,
  2022, `doi:10.1073/pnas.2204761119`. Abstract only; the publisher returned
  403 on fetch.
