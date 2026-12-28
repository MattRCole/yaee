# Lakes, depressions, and the lake map contract

How the simulation reads erosion's lake data, derives the sample-level lake map,
and aggregates it into the coarse substrate for freshwater, settlement siting,
and carrying capacity.

Normative words: **must**, **should**, **may**.

## 1. Inputs

The lake map reads these per-sample attributes written by the `erosion` module:

| Attribute | Type | Meaning |
|---|---|---|
| `lake_depth` | single-component `float64` | Depth of the sample below its spill elevation, in km: `max(0, filled_elevation - eroded_elevation)`. 0 outside a depression. |
| `filled_elevation` | single-component `float64`, optional | The final surface with depressions filled to their spill elevation, in km. When absent, the surface is `elevation + lake_depth`. |

Elevation comes from `eroded_elevation` when present, otherwise `elevation`.
A sample is a **land sample** when its elevation is greater than 0.

`lake_depth` is a topographic basin depth from the erosion module's
priority-flood routing. It says a closed depression sits that far below its
spill level; it is not a live water level or a water balance. A world without
`lake_depth` still runs: the substrate has no lake samples and its water factor
falls back to precipitation (or rivers when present).

## 2. Sample-level lake map

`simulation.NewLakeMap(w *yaee.World, minDepthKm float64) (*LakeMap, error)`
(`simulation/lakes.go`) derives the lake/basin map:

- A **lake sample** is a land sample with `lake_depth >= minDepthKm`.
- `LakeMap` fields:
  - `samples`: total world samples;
  - `land_samples`: samples above sea level;
  - `min_depth_km`: the threshold;
  - `lake_samples`: number of lake samples;
  - `max_depth_km`: greatest lake depth among lake samples, in km;
  - `segments`: one `LakeSegment` per lake sample, in sample index order.
- `LakeSegment` fields:
  - `sample`, `lat_deg`, `lon_deg` (from the sample position);
  - `elevation_km`: the sample's surface (floor) elevation, in km;
  - `surface_elevation_km`: the spill elevation, from `filled_elevation` when present, otherwise `elevation + lake_depth`;
  - `depth_km`: `lake_depth`.

Errors:
- `ErrInvalidConfig` (`simulation: invalid config`) when `minDepthKm <= 0`.
- `ErrNoWorld` when the world is nil or has no samples.
- `ErrNoLakeData` when `lake_depth` is missing or has the wrong type.
- `ErrInvalidLakeData` when a `lake_depth` is negative or non-finite, when `lake_depth` has the wrong length, or when `filled_elevation` is present with the wrong length.

Example command:

```sh
cd simulation
go run ./cmd/simulation lakes -in ../tmp/eroded-25km-lakes.yaee -summary-only
```

On `tmp/world-25km-v4.yaee` with erosion run at `-steps 0 -k 0` (so no erosion
change, only routing), this reports 942059 samples, 228482 land samples, 12590
lake samples at the default 0.01 km threshold, and a maximum depth of about
2.41 km. The full JSON output has one segment per lake sample; `-summary-only`
omits the segments.

## 3. Coarse substrate integration

`Substrate` (`simulation/substrate.go`) bins every world sample into its coarse
cell by latitude and longitude, as it does for rivers. Lake fields per `Cell`:

| Field | JSON | Meaning |
|---|---|---|
| `LakeSamples` | `lake_samples` | Number of lake samples in the cell (`elevation > 0 && lake_depth >= LakeMinDepthKm`) |
| `LakeShare` | `lake_share` | `LakeSamples / LandSamples`, or 0 when there are no land samples |
| `MaxLakeDepthKm` | `max_lake_depth_km` | Greatest lake depth among the cell's land samples, or 0 |
| `Freshwater` | `freshwater` | 1 when the cell has a river or lake sample, otherwise `clamp(Precipitation, 0, 1)` |
| `Suitability` | `suitability` | Habitability 0 to 1, using `Freshwater` as its water factor |

`Substrate` records:

- `filled_elevation_attribute`: `"filled_elevation"` when read, else omitted;
- `lake_depth_attribute`: `"lake_depth"` when read, else omitted;
- `lake_min_depth_km`: the threshold used.

`Config.LakeMinDepthKm` (default 0.01 km = 10 m, must be greater than 0)
sets the threshold. The substrate `hash` includes the new fields, so adding
lakes changes `hash`.

Consequences:
- With no `lake_depth` attribute, every cell has `LakeSamples = 0`,
  `LakeShare = 0`, `MaxLakeDepthKm = 0`, and `Freshwater` behaves as it did for
  the river slice.
- With lake data, a cell containing at least one lake sample gets
  `Freshwater = 1`, raising suitability, flora and fauna, and therefore
  capacity (the capacity formula is in
  [ecology-contract.md](ecology-contract.md)); cells without rivers or lakes
  are unchanged.

## 4. Commands

`lakes` reads a yaee datafile (not a simulation artifact) and writes JSON:

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | input yaee datafile |
| `-out` | string | standard output | output JSON file |
| `-min-depth-km` | float64 | 0.01 | least lake depth for a lake sample |
| `-summary-only` | bool | false | omit `segments` |

`substrate` reads a simulation artifact and writes its substrate header and
cells. It accepts `-rivers-only` (cells with at least one river sample) and
`-lakes-only` (cells with at least one lake sample); given both, a cell must
match both.

`run` accepts `-lake-min-depth` (float64, default 0.01) for `Config.LakeMinDepthKm`.

## 5. Limits

- A lake sample is a topographic basin floor from the priority flood; the
  simulation does not yet model seasonal water level, inflow, evaporation, or
  water quality.
- Artificial reservoirs are social structures (a dam or building entity that
  raises water in a valley), not a substrate attribute; that is for a later
  slice.
- `lake_depth` is a derived, lossy summary of the final erosion surface; the
  erosion module's filled elevation is not saved per step, only at the end.
