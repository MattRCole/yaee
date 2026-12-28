# Ecology, biomes, and carrying capacity contract

How the simulation derives a biome, flora (vegetation productivity), and fauna
(wild animal resource density) for every substrate cell, and how those drive
carrying capacity. Implemented in `simulation/ecology.go`,
`simulation/substrate.go`, and validated in `simulation/artifact.go`.

Normative words: **must**, **should**, **may**.

## 1. Inputs and fallbacks

Climate comes from the substrate's mean cell fields:

- `TemperatureC` (`temperature_c`): the single-component `float64` attribute
  `temperature_c` when present, otherwise the fallback
  `30 - 55*sin²(lat) - 6.5*max(elevation_km, 0)` in °C, with `lat` in degrees.
- `Precipitation` (`precipitation`): the single-component `float64` attribute
  `precipitation` when present, otherwise the fallback
  `0.5 + 0.5*cos(2*lat)` in [0, 1].
- `Freshwater` (`freshwater`): 1 when the cell has at least one river sample
  (`RiverSamples > 0`) or lake sample (`LakeSamples > 0`), otherwise
  `clamp01(Precipitation)`. See [rivers-contract.md](rivers-contract.md) and
  [lakes-contract.md](lakes-contract.md).
- `ElevationKm` (`elevation_km`): the mean cell elevation in km, read from
  `eroded_elevation` when present and `elevation` otherwise, or the attribute
  named by `Config.HeightAttribute`.

Two optional per-sample attributes may override the derived ecology:

| Attribute | Type | Meaning |
|---|---|---|
| `flora` | single-component `float64` | Vegetation productivity, 0 to 1 |
| `fauna` | single-component `float64` | Wild animal resource density, 0 to 1 |

If present, the attribute must have exactly one value per world sample, or
`NewSubstrate` returns an error naming the attribute. The per-cell value is the
mean over the 3x3 nearest-sample grid used for the cell's other means, clamped
to `[0, 1]`; a NaN or ±Inf value becomes 0. A cell with `LandFraction <= 0`
always has `Flora = 0` and `Fauna = 0`, even with an override attribute. When
an attribute is read, the substrate records `flora_attribute: "flora"` or
`fauna_attribute: "fauna"`; otherwise the member is omitted and the value is
derived from the biome and climate below.

A bare yaee world with neither climate nor ecology attributes still works: the
climate fallbacks run, every land cell gets a biome and non-zero flora and
fauna, and carrying capacity stays positive where suitability is positive.

The attribute constants are `simulation.AttrFlora = "flora"` and
`simulation.AttrFauna = "fauna"`.

## 2. Biome classification

`Cell.Biome` (`biome`) is one of the stable names below, assigned by
`classifyBiome(temperature_c, precipitation, elevation_km, land_fraction)`.
The rules are checked in order; the first match wins.

| Order | Condition | Biome name |
|---|---|---|
| 1 | `land_fraction <= 0` | `ocean` |
| 2 | `temperature_c < -10` | `ice` |
| 3 | `temperature_c < 0` | `tundra` |
| 4 | `elevation_km >= 3.0` | `alpine` |
| 5 | `precipitation < 0.15` | `desert` |
| 6 | `precipitation < 0.35` | `shrubland` |
| 7 | `precipitation < 0.55` and `temperature_c >= 20` | `savanna` |
| 8 | `precipitation < 0.55` and `temperature_c < 20` | `temperate_grassland` |
| 9 | `precipitation >= 0.55` and `temperature_c < 10` | `boreal_forest` |
| 10 | `precipitation >= 0.55` and `temperature_c < 20` | `temperate_forest` |
| 11 | `precipitation >= 0.55` and `temperature_c >= 20` | `tropical_forest` |

The constants are exported as `BiomeOcean`, `BiomeIce`, `BiomeTundra`,
`BiomeAlpine`, `BiomeBorealForest`, `BiomeTemperateForest`,
`BiomeTropicalForest`, `BiomeTemperateGrassland`, `BiomeSavanna`,
`BiomeShrubland`, and `BiomeDesert`. The classification is a pure,
deterministic function of its inputs: no randomness, no clock, no ordering
dependence.

Examples:

| `temperature_c` | `precipitation` | `elevation_km` | `land_fraction` | Biome |
|---|---|---|---|---|
| -5 | 0.9 | 0 | 1 | `tundra` |
| 5 | 0.8 | 0 | 1 | `boreal_forest` |
| 15 | 0.8 | 0 | 1 | `temperate_forest` |
| 25 | 0.8 | 0 | 1 | `tropical_forest` |
| 25 | 0.05 | 0 | 1 | `desert` |
| 25 | 0.45 | 0 | 1 | `savanna` |
| 5 | 0.5 | 3.5 | 1 | `alpine` |
| any | any | any | 0 | `ocean` |

## 3. Flora and fauna

Flora and fauna are distinct 0..1 quantities: flora is vegetation productivity
(plant capacity), fauna is wild animal resource density (animals available to
foragers and hunters). Both are static substrate facts that set the carrying
density of a cell; the settlement-level stocks that regenerate toward them and
are harvested over time are specified in
[ecology-dynamics-contract.md](ecology-dynamics-contract.md).

Biome base values (0 to 1):

| Biome | `biomeFloraBase` | `biomeFaunaBase` |
|---|---|---|
| `ocean` | 0 | 0 |
| `ice` | 0.05 | 0.05 |
| `tundra` | 0.20 | 0.20 |
| `alpine` | 0.20 | 0.15 |
| `desert` | 0.10 | 0.12 |
| `shrubland` | 0.35 | 0.40 |
| `savanna` | 0.55 | 0.80 |
| `boreal_forest` | 0.65 | 0.55 |
| `temperate_grassland` | 0.70 | 0.65 |
| `temperate_forest` | 0.85 | 0.70 |
| `tropical_forest` | 1.00 | 0.90 |

The ecological temperature factor, 0 to 1, is the same smoothstep window used
by suitability:

```
ecologyTemperatureFactor(T) = smoothRamp(T, -15, 5) * (1 - smoothRamp(T, 30, 45))
```

where `smoothRamp(x, lo, hi)` is 0 at or below `lo`, 1 at or above `hi`, and
`t*t*(3 - 2*t)` with `t = (x - lo) / (hi - lo)` between them.

Derived formulas (all inputs clamped to `[0, 1]`; NaN and ±Inf become 0):

```
flora = clamp01(biomeFloraBase[biome]
    * (0.5 + 0.5*freshwater)
    * (0.5 + 0.5*ecologyTemperatureFactor(temperature_c))
    * (0.5 + 0.5*precipitation))

fauna = clamp01(biomeFaunaBase[biome]
    * (0.5 + 0.5*freshwater)
    * (0.5 + 0.5*ecologyTemperatureFactor(temperature_c))
    * (0.5 + 0.5*precipitation))
```

A cell with `land_fraction <= 0` has flora 0 and fauna 0. Because the base
values differ per biome and each modifier is at least 0.5, every land cell's
flora and fauna are within `[0, 1]` and differ across biomes with the same
climate.

When the world has a `flora` or `fauna` attribute, that value (clamped) is
used instead of the corresponding formula; the other quantity is still derived
if its attribute is absent.

## 4. Carrying capacity

Suitability is unchanged from the hydrology contract:

```
tempFactor = smoothRamp(T, -15, 5) * (1 - smoothRamp(T, 30, 45))
waterFactor = clamp01(freshwater)
coastFactor = 0.6 + 0.4 * exp(-coast_distance_km / 500)
elevFactor = 0 at <= 0 km, 1 from 0 to 2.5 km, linear to 0 at 4.5 km
suitability = clamp01(tempFactor * waterFactor * coastFactor * elevFactor)
habitable_area_km2 = area_km2 * land_fraction * suitability
```

The ecological factor and carrying capacity are:

```
ecological_factor = clamp01(0.7*flora + 0.3*fauna)
capacity = carrying_capacity_per_km2 * habitable_area_km2 * ecological_factor
```

The weights are exported constants `FloraCapacityWeight = 0.7` and
`FaunaCapacityWeight = 0.3`; they are greater than zero and sum to 1, so:

- raising flora or fauna (by attribute or by biome/climate) raises or keeps
  capacity for every cell, and strictly raises it when `habitable_area_km2`
  is positive;
- capacity is never negative (all inputs and weights are non-negative, and
  the result is floored at 0);
- a cell with `flora = fauna = 0` has capacity 0, regardless of suitability;
- a world without climate or ecology attributes still yields positive capacity
  wherever suitability is positive.

No new `Config` fields were added for ecology: the weights are fixed constants
in `ecology.go`.

## 5. Substrate fields

`Substrate` records, in addition to the fields of the hydrology contracts:

| Field | JSON | Meaning |
|---|---|---|
| `FloraAttribute` | `flora_attribute` | `"flora"` when read, omitted otherwise |
| `FaunaAttribute` | `fauna_attribute` | `"fauna"` when read, omitted otherwise |

Each `Cell` carries, in order after `freshwater`:

| Field | JSON | Meaning |
|---|---|---|
| `Biome` | `biome` | Stable biome name from section 2 |
| `Flora` | `flora` | Vegetation productivity, 0 to 1 |
| `Fauna` | `fauna` | Wild animal resource density, 0 to 1 |

`Suitability`, `HabitableAreaKm2`, and `Capacity` follow these fields and use
the formulas above.

The substrate hash covers the biome string (as its little-endian `uint64` byte
length followed by its UTF-8 bytes) and the flora and fauna values, so equal
worlds give equal hashes and any change to ecology changes the hash. The exact
hash order is in [artifact.md](artifact.md).

## 6. Validation on read

`Read` rejects an artifact with `ErrCorrupt` when:

- a cell's biome is empty or not one of the documented names;
- a cell's `flora` or `fauna` is NaN, ±Inf, or outside `[0, 1]`;
- a cell's `capacity` is NaN, ±Inf, or negative;
- `flora_attribute` is non-empty and not `"flora"`, or `fauna_attribute` is
  non-empty and not `"fauna"`.

## 7. Limits

- Biomes are a small deterministic classification from cell means; they are
  not a full Holdridge or Koppen system and do not model seasonality,
  microclimates, or soil.
- Flora and fauna are two scalar productivity factors per cell, not species,
  and the substrate values are static: they are the carrying densities that
  each settlement's dynamic `Game` and `Forest` stocks regenerate toward and
  are harvested from; see
  [ecology-dynamics-contract.md](ecology-dynamics-contract.md). Cultivation,
  grazing, and species-level ecology are not modelled.
- An override `flora`/`fauna` attribute is averaged over the same 3x3 nearest
  samples as temperature and precipitation; it is not binned over every world
  sample the way river and lake samples are.
- Alpine classification uses mean cell elevation at 3 km and only applies to
  cells at 0 °C or warmer; colder high cells are `tundra` or `ice`.
