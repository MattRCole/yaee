# Oracle and topology contract

The two output channels of one layer stack and one artifact: **topology** is
what has shape, **oracle** is what is known. They must never disagree about
the world.

This extends [the layer contract](layer-contract.md) and the direction in
[project-direction.md](../../docs/project-direction.md). Normative words as
there: must, should, may.

## 1. The two channels

| Channel | Answers | Shape | Status |
|---------|---------|-------|--------|
| Topology | Where does the surface rise or fall, and by how much? | `Modifier{DZ, Influence}` per layer, composed into a height field | Built |
| Oracle | What is at this point and depth, and why? | Records: facts and potentials | Proposed |

- Topology is surface-only: a `Query`'s depth is ignored by surface features.
- The oracle is point and depth aware: it may answer about a subsurface point.
- Both read the same layers, seeds, parameters, and artifact. A layer that
  does not act at a query contributes to neither channel.

## 2. Facts and potentials

Every record is one of two kinds:

- **Fact**: something the model knows. Base-world attributes (crust type,
  plate, rock type, thickness, elevation, ages, directions, uplift) and stack
  behavior (this layer acts here, with this weight and influence).
- **Potential**: something the model infers. A class and an intensity from 0
  to 1, never a hard claim: "karst potential 0.6", not "a cave is here".

Commodity names and final interpretations belong to the client. The oracle
reports classes and evidence.

## 3. Record shape

Proposed:

```go
type Kind uint8 // Fact or Potential

type Info struct {
    Source   string   // "world" or a registered layer type name
    Class    string   // "crust_type", "karst", "hydrothermal_vein", ...
    Kind     Kind
    Value    float64  // fact: the attribute's value; potential: 0 to 1
    Label    string   // optional: the enum name of a fact, "continental"
    DepthKm  float64  // the queried depth
    Evidence []string // stable names: "rock_type=metamorphic", "fold_belt"
}

type Report struct {
    Infos []Info // world facts first, then layers in stack order
}
```

- `Value` ranges: a potential is in [0, 1]; a fact is the attribute's value.
- `Evidence` holds stable names, not prose, so a client can match on them.
- A record with `Kind` potential and `Value` 0 may be omitted; a fact is
  always reported.

## 4. Query forms

1. **Point**: direction, depth, spacing. Returns every record at that point.
2. **Depth series**: direction, a depth range, and a step. Returns one set of
   records per depth. Aggregating a range (maximum, intervals above a
   threshold) is the client's, so the query stays simple and stateless.
3. **Region**: a class, a threshold, a spacing, and an optional depth. Returns
   the connected components of that class above the threshold: each with an
   id, centroid, area or radius, the peak and mean potential, and the depth of
   the peak. Regions are derived, never stored; the threshold stays a
   parameter.

Region ids are derived from content, so they are stable across runs of one
artifact: for example a hash of the class, the threshold, and the region's
quantized centroid and area. A different threshold is a different region set
and may give different ids.

## 5. Invariants

- **One stack.** The oracle reports a layer only if that layer is enabled and
  would be evaluated at the query: in band, inside `Bounds`. It must not
  report a layer the topology skipped.
- **Order.** World facts come first, then layers in stack order.
- **Sources.** A `Source` is `"world"` or a registered type name.
- **Purity.** The oracle is a pure function of the query, the stack, and the
  world, like `Eval`: no clock, no shared random source, no mutable state.
- **No caching in fengine.** Clients cache. feature-engine stays stateless.

## 6. Band limit and depth

- The oracle takes the same `Query`, including `SpacingKm`, and obeys the same
  band limit as topology. If a layer is out of band, neither its shape nor its
  records appear.
- Scale-dependent potentials (noise-driven ones) band inside the layer as its
  shape does. Base-world facts are nearest-sample facts and are inherently
  limited by the base sample spacing.
- Depth 0 is the surface and positive is into the crust. A surface-only layer
  reports only at depth 0; a depth-aware layer (ore, caves) answers at any
  depth. World facts always describe the surface sample above the queried
  point; their evidence says so.

## 7. Library and command surface

Proposed:

- Library: `(*Composer).Info(q Query, env *Env) Report`, and a region query
  function beside it.
- Command: an `oracle` subcommand for point and depth-series queries (`-lat`,
  `-lon`, `-depth`, `-depth-to`, `-step`, `-spacing`, `-class`), and a
  `regions` subcommand for region queries (`-class`, `-threshold`, `-spacing`,
  `-depth`), both printing JSON.
- `planet-viewer`'s `/facts` may report potentials alongside the region facts
  it reports today.

## 8. Not in scope

- The physics that produces ore or cave potential: that is each layer's.
- Storing records in the artifact: computed by the query for now.
- Caching, ranking, presentation: the client's.
- Erosion, exposure, and groundwater: `world-sim`'s.

## Decided

- `weight` and `mode` are topology dials and do not affect the oracle.
  Informational output has its own independent knobs, as parameters of the
  layer (for example an ore or cave intensity), so tuning shape and tuning
  information never fight over one number.
- A depth series returns one record set per depth step; aggregation is the
  client's.
- `Evidence` is a `[]string` of stable names.
- The record schema is specified in this document; `docs/artifact.md` covers
  only the artifact.
