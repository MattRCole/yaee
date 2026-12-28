# Rivers, drainage, and freshwater substrate contract

How the simulation reads exact hydrology from a yaee world, derives the
sample-level river map, and aggregates it into coarse substrate cells for
settlement siting and carrying capacity.

Normative words: **must**, **should**, **may**.

## 1. Inputs

The river map reads two per-sample attributes written by the `erosion` module:

| Attribute | Type | Meaning |
|---|---|---|
| `drainage_area` | single-component `float64` | Upstream area at the sample, in km² |
| `receiver` | single-component `int32` | The sample this sample drains to, or -1 for a base-level sample |

Elevation comes from `eroded_elevation` when present, otherwise `elevation`.
A sample is a **land sample** when its elevation is greater than 0.

A world without `drainage_area` or `receiver` still runs: the substrate simply
has no river samples and its water factor falls back to precipitation. To get
a river map, run the erosion stage first (for example
`erosion/cmd/erode -in world.yaee -out eroded.yaee`).

## 2. Sample-level river map

`simulation.NewRiverMap(w *yaee.World, minDrainageKm2 float64) (*RiverMap,
error)` (`simulation/rivers.go`) derives the exact river network:

- A **river sample** is a land sample with `drainage_area >= minDrainageKm2`.
- `RiverMap` fields:
  - `samples`: total world samples;
  - `land_samples`: samples above sea level;
  - `min_drainage_km2`: the threshold;
  - `river_samples`: number of river samples;
  - `segments`: one `RiverSegment` per river sample, in sample index order.
- `RiverSegment` fields:
  - `sample`, `lat_deg`, `lon_deg` (from the sample position);
  - `drainage_area_km2`;
  - `strahler_order`;
  - `receiver_sample` (-1 at an outlet);
  - `receiver_lat_deg`, `receiver_lon_deg` (the downstream sample's position; 0, 0 when `receiver_sample` is -1).
- Strahler order is computed over the whole `receiver` tree: headwaters (samples with no donors) have order 1; a receiver takes its largest donor order, and gains 1 when it has two or more donors of that largest order. Every receiver must reach an outlet; a cycle is an error.

Errors:
- `ErrInvalidConfig` (`simulation: invalid config`) when `minDrainageKm2 <= 0`.
- `ErrNoWorld` when the world is nil or has no samples.
- `ErrNoRiverData` when `drainage_area` or `receiver` is missing or has the wrong type.
- `ErrInvalidRiverData` when an attribute length is wrong, a drainage area is negative or non-finite, a receiver is outside `[-1, samples)`, or the receiver graph has a cycle.

Example command:

```sh
cd simulation
go run ./cmd/simulation rivers -in ../tmp/tune25-eroded.yaee -out ../tmp/rivers-25km.json
```

On the 25 km eroded world with the default threshold of 10000 km² this
reports 942059 samples, 202035 land samples, 26969 river samples, and writes
about 8.0 MB of JSON in under a second. With `-summary-only` it writes only the
counts.

## 3. Coarse substrate integration

`Substrate` (`simulation/substrate.go`) keeps the coarse lat/lon cells used by
settlements and adds river fields. The existing 3x3 nearest-sample sampling for
the mean elevation, temperature, and precipitation is unchanged.

For rivers, `NewSubstrate` bins **every** world sample (not just the 3x3
points) into its coarse cell by latitude and longitude, so a thin river line
between the 3x3 points is not lost. For each cell:

| Field | JSON | Meaning |
|---|---|---|
| `LandSamples` | `land_samples` | Number of samples above sea level in the cell |
| `RiverSamples` | `river_samples` | Number of river samples in the cell (`elevation > 0 && drainage_area >= RiverMinDrainageKm2`) |
| `RiverShare` | `river_share` | `RiverSamples / LandSamples`, or 0 when there are no land samples |
| `MaxDrainageAreaKm2` | `max_drainage_area_km2` | Greatest drainage area among the cell's land samples, or 0 |
| `Freshwater` | `freshwater` | Water-availability factor 0 to 1: 1 when `RiverSamples > 0` or the cell has a lake sample (see [lakes-contract.md](lakes-contract.md)), otherwise `clamp(Precipitation, 0, 1)` |
| `Suitability` | `suitability` | Habitability 0 to 1, using `Freshwater` as its water factor |

`Substrate` records:

- `drainage_attribute`: `"drainage_area"` when the attribute was read, else omitted;
- `receiver_attribute`: `"receiver"` when a matching int32 attribute was read, else omitted;
- `river_min_drainage_km2`: the threshold used.

The suitability formula is unchanged except that `waterFactor` is
`clamp01(Freshwater)`:

```
tempFactor = smoothstep(T, -15, 5) * (1 - smoothstep(T, 30, 45))
coastFactor = 0.6 + 0.4 * exp(-CoastDistanceKm / 500)
elevFactor = 0 at <= 0 km, 1 from 0 to 2.5 km, linear to 0 at 4.5 km
suitability = clamp01(tempFactor * waterFactor * coastFactor * elevFactor)
habitable_area_km2 = area_km2 * land_fraction * suitability
ecological_factor = clamp01(0.7*flora + 0.3*fauna)
capacity = carrying_capacity_per_km2 * habitable_area_km2 * ecological_factor
```

Flora and fauna and the ecological factor are specified in
[ecology-contract.md](ecology-contract.md).

`Config.RiverMinDrainageKm2` (default 10000 km², must be greater than 0)
sets the river threshold. The substrate `hash` includes the new cell fields, so
adding hydrology changes `hash` (as it should).

Consequences:
- With no `drainage_area` attribute, every cell has `RiverSamples = 0`, `Freshwater = clamp01(Precipitation)`, and suitability is identical to the pre-river formula.
- With hydrology, a cell containing at least one river sample gets `Freshwater = 1`, raising suitability and capacity; cells without rivers are unchanged. River cells are therefore preferred for founding and with `MaxSettlements: 0` all habitable cells are founded.

## 4. Commands

`rivers` reads a yaee datafile (not a simulation artifact) and writes JSON:

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | input yaee datafile |
| `-out` | string | standard output | output JSON file |
| `-min-drainage-km2` | float64 | 10000 | least drainage area for a river sample |
| `-summary-only` | bool | false | omit `segments` |

`substrate` reads a simulation artifact and writes its substrate header and cells:

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `-in` | string | required | simulation artifact |
| `-out` | string | standard output | output JSON file |
| `-rivers-only` | bool | false | only cells with at least one river sample |

## 5. Limits

- Lakes come from the erosion module's `lake_depth`/`filled_elevation` attributes; see [lakes-contract.md](lakes-contract.md). Reservoirs as artificial structures are not modelled yet.
- The river map is at the yaee sample resolution (25 km by default); the receiver attribute is a single downstream sample per sample.
- River flow, seasonality, flooding, and water quality are not modelled; a river sample is a static substrate fact.
- `NewRiverMap` reads `eroded_elevation` in preference to `elevation`; it does not take a custom height attribute name.
