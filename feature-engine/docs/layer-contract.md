# Layer contract

What every feature layer must declare and guarantee.
`README.md` says how to add a layer; this says what "correct" means for one.
It extends [the pipeline map](../../docs/pipeline.md) and the direction in
[project-direction.md](../../docs/project-direction.md).

Normative words: **must** is required, **should** is expected unless the layer
says why not, **may** is allowed.

## 1. Registration and identity

- A type name is lower snake case, unique, and permanent: it appears in stack
  JSON and in every artifact packed from that stack. Renaming is a breaking
  change.
- A layer package calls `Register` and then `Describe` from `init`.
- Every registered type has a `FeatureInfo`: `Summary`, `LookFor`, `Term`, an
  optional `Link`, and one `ParamSpec` per tunable parameter.

## 2. Parameters and defaults

- Every tunable number is a `ParamSpec` with `Name`, `Default`, `Min`, `Max`,
  and a `Doc` that states its unit and meaning.
- **A layer must be meaningful with its defaults and no parameters at all.**
  Tuning is configuration, not a requirement for the layer to work.
- A layer reads parameters by name and takes the documented default when one
  is absent. Unknown names are ignored, so a stack may carry parameters for
  other feature versions.
- Defaults are part of the contract: changing one changes the output for a
  seed, which is a versioning event.
- A number a user would plausibly tune belongs in `Params`; a number that is
  physics does not.

## 3. Stack entry semantics

A `Layer` is plain data:

- `enabled` must be stated; an omitted member is false.
- `weight` multiplies the layer's effect: 0 contributes nothing, and a
  negative value subtracts under `add`.
- `mode` is `add` when omitted; `attenuate` scales the value so far by
  `clamp(1 − weight × influence, 0, 1)`.
- `seed` selects the layer's random detail; the same seed and world give the
  same output.
- `params` are the layer's tuning values.
- `amplitude_km` scales the layer's output in km, relative to the amplitude it
  declares (`AmplitudeFeature`). It applies to `add` entries only; an omitted
  member keeps the layer's own amplitude, and setting it on a layer that
  declares none is an error.

## 4. Geometry and support

- `Bounds` is a spherical cap outside which `Influence` is 0. The composer
  does not call `Eval` outside it. Use `WholeSphere` only when the feature can
  act anywhere.
- `Influence` is from 0 to 1, and exactly 0 where the feature does not apply.
  No faint fill: cut a shape off with zero slope rather than trailing a
  Gaussian to every point of the world.
- `DZ` is the signed height change in km: positive raises, negative lowers.
- Masks come from world context (crust, plates, events, stable identities,
  material cohorts), never from the sign of elevation alone.
- A zero mask returns a zero modifier.
- Support should be as small as the feature's physics allows.
- A layer declares its expected coverage bounds by implementing
  `fengine.CoverageFeature`: `Coverage()` returns the least and greatest share
  of the sphere its influence is expected to cover. The coverage test checks
  every registered layer against its declaration, so a mask that swallows the
  sphere - or one that silently stops acting - fails loudly instead of reading
  as fuzz after exaggeration.

## 5. Band limit and level of detail

- `ScaleKm` is the shortest wavelength of the principal shape, in km. 0 means
  no band limit.
- The composer includes a feature when `ScaleKm` is 0 or at least twice the
  query spacing. A query spacing of 0 asks for the finest detail.
- Detail finer than the principal shape, such as noise octaves, is banded
  inside `Eval`, octave by octave, before any non-linear step (clamp, max).
- **Defaults only, and the band limit changes only by user configuration.**
  A layer declares its default band limit and must not adapt it silently to
  the query, the world, or other layers. If it is tunable, it is a documented
  parameter with a default, set by the user in the stack.
- Attenuation is the one exception to exact LOD nesting: it scales what came
  before instead of adding a residual. See `PLAN.md`.

## 6. Purity and determinism

- `Eval` must not change `env`, the world, or any state the feature keeps
  between calls.
- Output is a pure function of the query, the parameters, and the world: no
  clock, no map iteration order, no goroutine scheduling, no package-level
  random source.
- Randomness comes from the layer's seed only.
- A layer may be evaluated concurrently; each call must be independent.

## 7. Resolution independence

- Distances are in km and times in My. Never write a rule in samples or steps.
- A rule that holds at one base spacing holds at every base spacing; a test
  uses the smallest grid that shows the behavior.

## 8. Erosion boundary

- A layer shapes terrain; it never simulates erosion. No fluvial erosion, no
  sediment transport, no drainage networks: those belong to the separate
  `erosion` module (see `erosion/PLAN.md`).
- Aged or degraded shapes are allowed only in the most general sense, and only
  when the user asks for them.

## 9. Output channels

- **Topology** (built): the `Modifier`, a height change and a mask.
- **Oracle** (proposed, not built): informational records
  `{id, kind: fact | potential, class, value, depth_km, evidence}`. A layer
  states which channels it emits, and both read from the same layer and
  artifact.

Ore and caves are oracle information, never height. See
[project-direction.md](../../docs/project-direction.md).

## 10. Tests

Every layer lands with tests that define what correct means for it:

- the mask selects where it should and is zero where it should not;
- a zero mask gives a zero modifier;
- two evaluations of the same query agree (determinism);
- the composer drops it at a coarse spacing and keeps it at a fine one (band
  limit);
- `Influence` is 0 outside `Bounds`;
- coverage stays within the declared bounds (once the mechanism exists);
- any rule written in km behaves the same at two base spacings.

## Checklist for a new layer

```text
[ ] registered name is unique, lower snake case, and documented
[ ] Describe: Summary, LookFor, Term, Link, every ParamSpec
[ ] works with defaults and no params
[ ] ScaleKm declared; noise banded inside Eval
[ ] Bounds is a superset of the support
[ ] Influence is 0 outside Bounds and has zero-slope cutoffs
[ ] masks read world context, not the sign of elevation
[ ] pure, deterministic, seeded from the layer's seed
[ ] no erosion
[ ] tests: mask, zero mask, determinism, band limit, support, coverage
[ ] stack file updated, review page regenerated, artifact repacked
```
