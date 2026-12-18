# Honest claims

What feature-engine's data is, and is not, so an agent stops chasing
scientific defensibility when the goal is a believable world.
One rule above all: **feature-engine produces plausible model output, not
geological observations.**

The target is a DM's sandbox: internally consistent, detailed, reproducible
fiction. A claim is honest when it says what the model did, not what nature
would do.

## The base world it reads

- **Not** "25 km is the terrain resolution."
  **Instead:** 25 km is the spacing of samples on a triangular mesh. It is
  data density, not geomorphic truth, and it does not resolve valleys,
  rivers, or slopes at that scale.
- **Not** "continental crust means land."
  **Instead:** land is elevation above sea level. Continental crust can be
  submerged and oceanic crust can emerge.
- **Not** "the elevation is measured."
  **Instead:** it is model output from the tectonic stages, a coarse crust
  that feature layers add a stylized modifier to.

## Cues from the base world

- **Not** "`SFRN` is a trench, a slab, or a fault."
  **Instead:** end-of-step subduction-front snapshots.
- **Not** "`COLL` is an orogen or a suture."
  **Instead:** aggregate fields of one accreted-terrane collision event.
- **Not** "`PATH` is a suture or a geological boundary."
  **Instead:** a final mesh-derived contour.
- **Not** "`PLAT` is the motion history."
  **Instead:** final instantaneous rotation axes and angular speeds.
- **Not** "a plate number is a stable identity."
  **Instead:** a temporary label within one datafile.

Using a record as a cue does not make it an observation. The full account is
`tectonic-feature-generation-readiness.md`; the format is `docs/datafile.md`.

## Feature layers

- **Not** "this layer reconstructs the landform."
  **Instead:** it is a stylized shape from world cues, with the review
  description saying what to look for.
  `feature-engine/docs/research/` lists external methods; it is not a
  specification of our layers.
- **Not** "the feature amplitude is the real relief."
  **Not** "the stack respects the world's elevation limits."
  **Instead:** the stack is uncapped and can exceed
  `max_continental_elevation_km`; the simulation caps elevation, features add
  on top. An explicit cap is a pending decision.
- **Not** "the viewer shows the world."
  **Instead:** it evaluates the artifact's functions at the requested tile
  spacing and draws them. Feature masks are presentation, not measurements.

## Subsurface information

- **Not** "there is a copper deposit here."
  **Instead:** an ore potential: a deposit class and an intensity. The client
  maps classes to commodities and chooses thresholds.
- **Not** "there is a cave here."
  **Instead:** a cave potential per type at a point. Presence and entrances
  come after climate, erosion, and groundwater.
- **Not** "float copper, placers, or supergene ore are deposits."
  **Instead:** they are erosion and exposure products, downstream of the
  pre-erosion model.

## Reproducibility

- **Not** "the seed alone recovers the world."
  **Instead:** the same seed, stack, `Config`, library version, and inputs
  give the same bytes on one CPU architecture. ARM and AMD may differ.
- **Not** "two architectures agree byte for byte."
  **Instead:** never compare datafile or artifact bytes across architectures.

## Using this page

When writing a comment, a review, a README, or a commit message: name the
mechanism and the evidence, and call the output believable rather than
accurate. If a sentence would need a geologist to defend it, it is
overclaiming.
