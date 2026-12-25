# Facts schema

The semantics of a "fact" at each layer of the pipeline: what it is, who emits
it, how it is identified, its JSON shape, and where it is served or stored.
This extends [the oracle contract](oracle-contract.md) and
[the layer contract](layer-contract.md). Normative words as there: **must**,
**should**, **may**.

## 1. One word, three kinds

"Fact" names three different things. A document that says "fact" must be read
against this table.

| Kind | Owner | Emitted by | Appears as |
|------|-------|------------|------------|
| Mechanical fact | feature-engine and planet-viewer | fengine evaluation; planet-viewer region extraction | `Record` with `kind: "fact"`; the `/facts` array |
| Potential record | feature-engine | the oracle classes of `ore_system` and `cave_system` | `Record` with `kind: "potential"`; the mask byte; the potentials report |
| Narrative fact | the future `simulation` module | the simulation only | the simulation's own output; not defined by feature-engine |

Only the first two cross feature-engine's boundary. The third is named here
so the boundary is explicit: feature-engine never emits it and never reads it.

## 2. Mechanical facts

A mechanical fact states something the model computes directly: a base-world
attribute, or the shape a layer has at a point. It is not inferred, weighted,
or thresholded (the region summary is, and says so).

### 2.1 Base-world facts

`fengine.WorldInfo` emits these as `Record`s with `source: "world"` and
`kind: "fact"`, in this order, only for attributes the world has:

| `class` | `value` | `label` | Notes |
|---------|---------|---------|-------|
| `crust_type` | `0` oceanic, `1` continental | `"oceanic"` or `"continental"` | yaee `CrustOceanic` = 0, `CrustContinental` = 1 |
| `plate` | the plate number as a number | absent | int32 from the nearest sample |
| `elevation` | km | absent | the elevation interpolated over the containing triangle at the point |

Every base-world record has `depth_km` equal to the queried depth and
`evidence: ["surface"]`: the attributes describe the surface sample above the
queried point, which at depth 0 is the point itself. They have no id.

### 2.2 Region facts (`/facts`)

One connected region of one enabled layer's topology influence, extracted by
`planet-viewer` from the artifact. It is a summary of a shape, not a potential.

Extraction, per layer, lazily on the first query where the layer acts:

- A latitude/longitude raster at the world's mean sample spacing; row-major,
  `cell = row*cols + col`, rows from -90° to 90°, columns from -180° to 180°.
- Evaluate the layer **alone** at every cell centre; keep the layer's `Z` and
  its influence (the first contribution's mask).
- Flood-fill 4-connected cells with influence `>= 0.05`; longitude wraps,
  latitude does not. Regions of fewer than 3 cells are dropped.
- `id` is `{layer type}#{lowest cell index}` of the region.

The array holds one entry per region that contains the queried raster cell,
for each layer instance that acts at the point with influence `>= 0.05`. It is
sorted by `influence_here` descending, then by angular distance from the query
to the region centre ascending, and truncated to 20. It is `[]` when none.

Fields:

| Field | Type | Meaning |
|-------|------|---------|
| `id` | string | `{layer type}#{lowest cell index}` |
| `feature` | string | the layer type name |
| `lat`, `lon` | degrees | region centre: the normalized sum of member cell-centre directions |
| `radius_km` | km | maximum angular span from the centre to a member cell, plus a margin of 2 mean sample spacings, capped at half the circumference |
| `area_km2` | km² | sum of the member cells' spherical areas |
| `dz_min_km`, `dz_max_km`, `dz_mean_km` | km | minimum, maximum, and mean of the layer's own height modifier over the region (not the stack's) |
| `influence_max` | 0..1 | the strongest raw influence in the region |
| `influence_here` | 0..1 | the influence at the queried cell, quantized to `round(influence*255)/255` |

`influence_here` is the quantized raster value, not the raw mask at the query
point: the point's influence only decides whether extraction is paid for.

## 3. Potential records

A potential record states something the model infers: a class and an intensity
from 0 to 1. It is never a hard claim. `fengine.Record` is the carrier;
`Source` is the layer type, `Kind` is `"potential"`, `Class` is one of the
layer's declared classes, `Value` is the intensity, `DepthKm` is the queried
depth, and `Evidence` names the cues that contributed.

### 3.1 Classes

`ClassFeature.Classes()` returns a layer's classes in output order: the order
is part of the layer's contract and names the packed mask's indices.

`ore_system`, in order, with depth envelope `lo..hi` km:

| Class | Depth | Downstream |
|-------|-------|------------|
| `porphyry` | 1..6 | no |
| `epithermal_vein` | 0..2 | no |
| `volcanic_massive_sulphide` | 0..3 | no |
| `sediment_exhalative` | 0.5..4 | no |
| `magmatic_sulphide` | 1..10 | no |
| `chromite` | 1..10 | no |
| `skarn` | 1..5 | no |
| `banded_iron` | 0..5 | no |
| `phosphorite` | 0..1 | no |
| `evaporite` | 0..5 | no |
| `laterite` | 0..0.05 | yes |
| `placer` | 0..0.05 | yes |
| `supergene` | 0.01..0.5 | yes |

`cave_system`, in order:

| Class | Depth | Gate |
|-------|-------|------|
| `karst` | 0..1.5 | carbonate host |
| `hypogene` | 0.2..3 | carbonate host |
| `lava_tube` | 0..0.2 | igneous host and volcanic setting |
| `sea_cave` | 0..0.2 | coast and sea-level datum |
| `tectonic_fissure` | 0..5 | fracture fabric |

A record is emitted only where the depth envelope is greater than 0 and, for
caves, the gate is greater than `1e-9`. Envelopes taper to exactly 0 at their
edges; the surface edge is not tapered when the envelope starts at 0.

### 3.2 Value

The value is a support score, not a probability:

- `ore_system`: start at `floor` (default 0.1), apply a noisy OR over the
  class's weighted evidence, multiply by the class scale and the depth
  envelope, clamp to [0, 1].
- `cave_system`: multiply the gate by a noisy OR of the class's weighted
  evidence, the class scale, and the depth envelope, clamp to [0, 1].

Consequences:

- Values are not calibrated, classes are not mutually exclusive, and the
  values of one point do not sum to anything.
- Weights express support, not likelihood. A high value is a favourable
  envelope, not a deposit.
- `Scale` is a per-class parameter, default 1, range 0..4; the final value is
  clamped to 1 after scaling.
- A record whose value is 0 may still be reported. Presence is not a hit;
  test the value against a threshold.

### 3.3 Evidence vocabulary

Evidence strings are stable names, not prose, so a client can match on them.
They are emitted only when the weighted term is at least 0.02, plus the
always-added names below.

`ore_system`:

| Evidence | Cue |
|----------|-----|
| `arc_proximity` | distance to the overriding subduction front |
| `plate_convergent` | proximity to a convergent boundary |
| `ridge_axis_proximity` | proximity to a divergent boundary |
| `transform_context` | proximity to a transform-dominant boundary |
| `collision_footprint` | surviving collision influence |
| `plate_interior` | distance from any boundary, up to `interior_km` |
| `shelf_context` | distance from the continental edge, up to `shelf_band_km` |
| `crust_type=oceanic` | oceanic crust |
| `young_ocean_crust` | oceanic age, exponentially decaying |
| `orogeny_context` | a non-none orogeny at the nearest sample |
| `shortening_fabric` | fold-direction magnitude |
| `rock_type=igneous`, `rock_type=metamorphic`, `rock_type=sedimentary` | surface rock type |
| `depth_band=shallow` (depth < 2), `depth_band=mid` (2..<6), `depth_band=deep` (>= 6) | always added |
| `downstream`, `needs_climate`, `needs_erosion` | always added for a downstream class |
| `parent={class}` | `supergene` only: the strongest of `porphyry`, `volcanic_massive_sulphide`, `magmatic_sulphide` at the point |

`cave_system`:

| Evidence | Cue |
|----------|-----|
| `rock_type=igneous`, `rock_type=metamorphic`, `rock_type=sedimentary` | surface rock type |
| `fold_hinge_fabric` | fold-direction magnitude |
| `plate_boundary` | proximity to any boundary |
| `plate_convergent`, `plate_divergent` | proximity by boundary motion |
| `heat_source` | distance to the overriding subduction front |
| `collision_footprint` | surviving collision influence |
| `continental_margin` | distance from the continental edge |
| `young_ocean_crust` | oceanic age |
| `orogeny_context` | a non-none orogeny at the nearest sample |
| `host_carbonate_prior`, `host_basalt_prior`, `sea_level_zone`, `fracture_fabric` | the class gate: host, host, coast, structure |
| `depth_band=shallow` (depth < 0.3), `depth_band=mid` (0.3..<1.5), `depth_band=deep` (>= 1.5) | always added |
| `needs_water`, `needs_climate`, `needs_groundwater`, `needs_erosion` | what the class still needs downstream; per class |

### 3.4 Where a potential is served

1. **Oracle record**: the `Record` JSON from `fengine oracle` or
   `(*Composer).Info`. Not in `/facts`.
2. **Mask byte**: the tile's feature-mask block, or `/mask`, selected by the
   `class` parameter (see 3.5).
3. **Potentials report**: `fengine potentials`, the region export (see 3.6).

### 3.5 Mask byte

One `uint8` per grid point. `layer` selects the layer; `class` selects what the
byte means:

| `class` | Byte |
|---------|------|
| absent | the layer's topology influence: `round(clamp(I, 0, 1) * 255)` |
| a class name | `round(clamp(max{Value : records with that Class and Kind potential}, 0, 1) * 255)` |
| `all` | the strongest potential among the layer's declared classes, packed |

For `all`, let `v` be the strictly largest potential value (the first class in
`Classes()` order wins a tie) and `i` its 0-based index in `Classes()`. The byte
is `round(clamp(v, 0, 1) * 15) << 4 | (i + 1)`, or 0 when no class has a
positive value. The intensity is the high nibble so interpolation between
vertices blends density smoothly and only rounds the class; the low nibble is
the 1-based class index. Intensity may round to 0 while the index is nonzero.

`GET /classes?layer={type}` returns the class names in order as a JSON array,
`[]` when the layer has none. `GET /mask/{z}/{x}/{y}?n=&layer=&class=&depth=`
returns the same byte meanings without heights, crust, or plate.

### 3.6 Potential regions

`RegionsOf` derives connected regions of one class above a threshold on a
raster: 4-connected, longitude wraps, `value >= threshold`, in cell-index
order. Nothing is stored; the threshold is a query parameter.

The region `id` is `{class}#{lowest cell index}`. It is stable across runs for
the same artifact, raster, and threshold. It is not a content hash: a different
threshold or spacing changes the raster membership and may change the id.

## 4. JSON shapes

### 4.1 `Record`

```json
{"source":"world","class":"crust_type","kind":"fact","value":1,"label":"continental","depth_km":0,"evidence":["surface"]}
{"source":"cave_system","class":"karst","kind":"potential","value":0.42,"depth_km":0.3,"evidence":["rock_type=sedimentary","fold_hinge_fabric","host_carbonate_prior","depth_band=mid","needs_water","needs_climate","needs_groundwater","needs_erosion"]}
```

| Field | Type | Presence | Meaning |
|-------|------|----------|---------|
| `source` | string | always | `"world"` or a registered layer type name |
| `class` | string | always | what the record is about |
| `kind` | `"fact"` or `"potential"` | always | known or inferred |
| `value` | number | always | the attribute's value, or 0..1 |
| `label` | string | omitted when empty | the enum name of a fact's value |
| `depth_km` | number | always | 0 is the surface, positive is into the crust |
| `evidence` | string[] | omitted when empty | stable names |

`Record` has no id. A record is identified at a query by
`(source, class, kind, depth_km)`; two records with the same tuple are distinct
only by their evidence and value.

The `oracle` command wraps depth sets:

```json
{"latitude_deg":-12.3,"longitude_deg":45.6,"spacing_km":0,"depths":[{"depth_km":0,"records":[]}]}
```

### 4.2 `Region`

```json
{"class":"karst","id":"karst#15234","lat":8.25,"lon":-93.5,"radius_km":287.4,"area_km2":84213.6,"cells":37,"peak":0.71,"mean":0.38}
```

`radius_km` is the angular span from the centre to the farthest member cell,
times the world radius; it has no margin here (unlike `/facts`). `peak` is the
greatest value in the region and `mean` the mean over its cells, not
area-weighted.

The `regions` command wraps one class:

```json
{"class":"karst","threshold":0.5,"spacing_km":25,"depth_km":0,"regions":[]}
```

### 4.3 `potentialRegions` and the potentials report

One class at one depth:

```json
{"class":"hypogene","depth_km":2,"regions":[{"class":"hypogene","id":"hypogene#15234","lat":8.25,"lon":-93.5,"radius_km":287.4,"area_km2":84213.6,"cells":37,"peak":0.71,"mean":0.38}]}
```

The report is depth-major: every class for the first depth, then every class
for the next, classes in stack order without duplicates.

```json
{
  "spacing_km": 25,
  "threshold": 0.5,
  "depths_km": [0, 2],
  "records": [
    {"class": "epithermal_vein", "depth_km": 0, "regions": []},
    {"class": "volcanic_massive_sulphide", "depth_km": 0, "regions": []},
    {"class": "porphyry", "depth_km": 2, "regions": []},
    {"class": "epithermal_vein", "depth_km": 2, "regions": []}
  ]
}
```

The example is abbreviated to two classes per depth; a real report has one
entry per class per depth. `spacing_km` defaults to the world's mean sample
spacing, `threshold` to 0.5, `depths_km` to `[0, 2, 5]`. An empty region set is
`[]`, never `null`.

### 4.4 `/facts` array

```json
[{"id":"fold_belt#18342","feature":"fold_belt","lat":-12.3,"lon":45.6,"radius_km":812.4,"area_km2":1234567,"dz_min_km":-0.9,"dz_max_km":1.8,"dz_mean_km":0.4,"influence_max":0.95,"influence_here":0.82}]
```

A malformed or repeated `lat`/`lon` is `400`. An empty result is `[]`. The
protocol document summarizes the order as nearest-centre-first; the server
sorts by `influence_here` first, then by centre distance, and that is the
behavior to rely on.

## 5. Combining and ranking

- **Records are concatenated, never merged.** The order is world facts first,
  then layers in stack order; within a layer, its own table order. Two layers
  may both report `porphyry` at one point as two records.
- **A consumer reduces by class with `max`** when it needs one number: the
  `/tile` and `/mask` byte for a named class, and the potentials export per
  cell and class. Nothing sums potentials across classes.
- **Influence and potential are different quantities** and must not be added
  or compared. The mask byte carries one or the other, selected by `class`.
- **`/facts` ranks by influence at the query, strongest first**, then by
  distance to the region centre, at most 20. `RegionsOf` orders regions by
  lowest cell index; the potentials report is depth-major then class-major.
- **Potential is not probability.** It is a bounded support score. A threshold
  is the client's choice: 0.5 is only the command's default.

## 6. What is deliberately not a fact

- **A class is not a commodity.** `porphyry` is a deposit-system class; the
  client maps it to copper or anything else.
- **A potential is not a deposit.** No record states a body, grade, tonnage,
  fluid, intrusion, or metal. A cave potential is not a cave, a chamber, or an
  entrance.
- **A front is not a trench.** `arc_proximity` and `heat_source` measure
  distance to the overriding side of the latest interval's subduction front
  vertices. The trench is a separate layer, and neither a fault nor an arc axis
  is implied.
- **A region is not a footprint.** It is a connected set of raster cells above
  a cutoff or threshold; the `/facts` radius adds a margin rather than tracing
  a boundary.
- **Influence is not material.** It is the layer's topology mask, a dial for
  shape, not a statement about rock.
- **Evidence is not proof.** It names a cue that contributed above a cutoff.
- **A mechanical or potential fact is not knowledge.** These describe the
  model; no inhabitant, settlement, or institution knows them.

## 7. Narrative facts

A narrative fact is a proposition about inhabitants and history: what a
settlement depends on, what happened, and what someone believes. The
`simulation` module derives them from terrain, climate, erosion, and its own
history, and owns their schema; feature-engine neither emits nor reads them.
No JSON shape is fixed here.

Every narrative fact carries a **knower**, and the kind of knower is part of
its meaning:

| Knower | Meaning |
|--------|---------|
| World truth | The proposition holds in the simulation, whether or not anyone knows it |
| Record | A durable store asserts it: a chronicle, register, map, inscription. The keeping institution is the knower; a record may be stale or false |
| Belief | An agent or group holds it: a rumor, doctrine, or mistaken inference. A belief may be true or false |

One proposition may exist in several copies with different knowers. A record
or a belief is never promoted to truth because it is written down or repeated;
the DM queries the union and compares. "What a settlement depends on" is
truth-side, "what people believe" is belief-side, and they routinely disagree.

## 8. Open

- **Facts in the artifact.** Whether any are ever stored is open. None are
  today: the artifact holds the world and the stack, and every record, region,
  and potential is derived per query.
- **Refresh after a stack change.** `PUT /stack` replaces the composer but does
  not refresh extracted `/facts` regions or their influence grids; they stay
  those of the packed stack until restart.
- **Several mask layers at once.** A tile carries one mask block for one layer;
  `class=all` packs one class of that layer. Two layers or two independent
  classes need two requests.
- **Region identity.** The oracle contract proposes a content hash; the
  implementation uses the lowest cell index. The two are not interchangeable
  across spacings.
- **Record identity.** `Record` has no id field, though the early proposal
  showed one.
- **Potentials in `/facts`.** The oracle contract says `/facts` may report
  them; it does not.
- **Repeated layer types.** Region ids are `{type}#{cell}`, so two instances of
  one layer type in a stack can produce the same id string.

## Implementation

| Subject | Where |
|---------|-------|
| `Kind`, `Record`, `Report`, `InfoFeature`, `ClassFeature`, `WorldInfo`, `Composer.Info` | `feature-engine/oracle.go` |
| `Region`, `Raster`, `Regions`, `RegionsOf` | `feature-engine/regions.go` |
| Oracle-record schema and invariants | `feature-engine/docs/oracle-contract.md` |
| Ore classes, evidence, value | `feature-engine/layers/ore_system.go` |
| Cave classes, evidence, value | `feature-engine/layers/cave_system.go` |
| `oracle` and `regions` commands | `feature-engine/cmd/fengine/oracle.go` |
| `potentials` command and its report | `feature-engine/cmd/fengine/potentials.go` |
| `/facts`, region extraction | `planet-viewer/server/facts.go` |
| Mask byte, `/classes` | `planet-viewer/server/classes.go` |
| Tile and mask byte layout | `planet-viewer/PROTOCOL.md` |
