# Surface view specification

Status: **proposed, not implemented.**
When implemented, the endpoint and `/meta` additions below become part of
[PROTOCOL.md](PROTOCOL.md).

This specifies a composite base colour mode for the viewer, **Surface**, that
draws an Earth-like land cover from real world data. It is derived on the
server from per-sample attributes. It does not change the yaee datafile and
does not add a layer to the feature stack.

It is a first step toward a per-sample derived environment/biome attribute
shared with `simulation`. The classification is a pure function in Go so that
it can later move into a shared package or a derived-environment stage, with
the viewer's `/surface` endpoint reading the resulting attribute instead of
computing it.

## 1. Scope and preconditions

The Surface view is available only for worlds that have climate attached. It
never falls back to the analytic `erosion -climate` fields or to a default
climate, because analytic `precipitation` is in arbitrary relative units
(`erosion/climate.go`) and cannot be turned into an absolute mm/year value.

Required world attributes (one of the two climate forms):

| Form | Attributes | Type | Components | Unit |
|---|---|---|---|---|
| Preferred | `tas_monthly` | float64 | 12 | K (January to December) |
| Preferred | `pr_monthly` | float64 | 12 | kg m⁻² s⁻¹ (January to December) |
| Fallback | `temperature_c` | float64 | 1 | °C |
| Fallback | `precipitation_mm_per_year` | float64 | 1 | mm/year |

The monthly pair is preferred because `weather attach` always writes it, and
because seasonal and monthly views are future refinements of this same input.
When the monthly pair is absent and the annual pair is present, every month is
treated as the annual value: `T_m = temperature_c`,
`P_m = precipitation_mm_per_year / 12`. The annual fallback is a supported
mode, not a test convenience: when it is used, no month-to-month variation is
inferred, and the classification is identical to a world whose months are all
equal to the annual value.

When the server loads a world directory with a `climate-downscaled` role
whose node count and positions hash match the erosion domain, the monthly
temperature and precipitation values come directly from that artifact on the
erosion domain's nodes instead of from the world's `tas_monthly` and
`pr_monthly` attributes. The server still applies the same climate attributes
to the world in memory.

The server's height attribute (`-height`, default `elevation`, normally
`eroded_elevation`) is already required by the tile endpoint. A vertex's height
`h`, in km, is the same `base + dz` value the tile's height block carries: the
smoothed height attribute plus the composed feature modifier.

Optional hydrology attributes:

| Attribute | Type | Components | Unit | Effect |
|---|---|---|---|---|
| `lake_depth` | float64 | 1 | km | Enables the `lake` class |
| `drainage_area` | float64 | 1 | km² | Enables the `river` class |

A missing optional attribute is not an error: that class simply never occurs.

## 2. Per-vertex climate summaries

For a world directory with a matching `climate-downscaled` role, the server
locates the vertex direction once on the erosion domain triangulation
(`erosion.DomainSampler.Locate`) and interpolates all 12 months of temperature
and precipitation from the containing triangle's corners, where the artifact
arrays are laid out `[node*12 + month]` (January to December). Otherwise,
attributes are interpolated at the vertex with the same barycentric
`Env.SampleWeights` the attribute mask uses (`planet-viewer/server/classes.go`,
`attributeMasker`); for a world directory without a downscaled role, a
`climate-grid` role's monthly fields are applied to the world samples first.
The height is the tile height.

For month `m` from 0 (January) to 11 (December):

```
T_m = tas_monthly[m] - 273.15                              // °C
P_m = pr_monthly[m] * 86400 * 30                           // mm in a 30-day month
```

The 360-day, 30-day-month conversion matches `weather`'s
`precipitation_mm_per_year = pr_annual * 86400 * 360`.

Derived values:

```
T_ann  = (1/12) * sum(T_m)                                 // °C, annual mean
T_warm = max(T_m)                                          // °C, warmest month
P_ann  = sum(P_m)                                          // mm/year
T_bio  = (1/12) * sum(clamp(T_m, 0, 30))                   // °C, Holdridge biotemperature
PET    = 58.93 * T_bio                                     // mm/year, Holdridge potential evapotranspiration proxy
AI     = P_ann / max(PET, 1)                               // dimensionless aridity index
```

`T_bio` and `PET` are the Holdridge climate-formula approximations: months
below 0 °C and above 30 °C are clamped to that range for biotemperature, and
annual potential evapotranspiration is `58.93 * T_bio` mm. This is a display
proxy for evaporative demand, not a climate model. It makes cold regions
humid at low rainfall and hot regions arid at the same rainfall.

The server may precompute `T_ann`, `T_warm`, `P_ann`, and `T_bio` per sample
once at startup; per-vertex work is then interpolation and the classification
below. The classification is a pure deterministic function of
`(h, lake_depth, drainage_area, T_ann, T_warm, P_ann, T_bio)`, plus whether
the optional hydrology attributes are present. The coldest month and wet/dry
season are not used by this version; they can be derived from the same 12
monthly values when the seasonal view is added.

A vertex whose required climate value is non-finite is written as RGB
`(0, 0, 0)`. A non-finite optional hydrology value does not trigger its class.

## 3. Classification

The first matching rule wins. Land biome names match the stable names in
`simulation/ecology.go`; `lake` and `river` are display-only water classes.

Classification is always over the whole year, even when the world was built
from the monthly pair. No month ever changes the biome class: `T_warm` is the
warmest month of the full 12-month year, and a future month parameter only
changes appearance (snow, ice, vegetation tone), never the class.

Every threshold below is a named field of one `SurfaceParams` value with a
`DefaultSurfaceParams()` constructor. The values in use are returned in
`/meta` (`surface.thresholds`) so the atlas and tests always show the exact
same numbers. Adjusting a threshold is a one-line default change (or a later
server flag); it changes neither the datafile format nor the `/surface`
response format.

| Order | Class | Condition |
|---|---|---|
| 1 | `ocean` | `h <= 0` |
| 2 | `ice` | `T_warm <= 0` |
| 3 | `lake` | `lake_depth` present and `lake_depth >= 0.01` km |
| 4 | `river` | `drainage_area` present and `drainage_area >= 10000` km² |
| 5 | `tundra` | `T_warm < 10` |
| 6 | `alpine` | `h >= 3.5` km |
| 7 | `desert` | `AI < 0.2` |
| 8 | `shrubland` | `AI < 0.5` |
| 9 | `boreal_forest` | `T_ann < 5` |
| 10 | `tropical_forest` | `T_warm >= 20` and `AI >= 1` |
| 11 | `savanna` | `T_warm >= 20` |
| 12 | `temperate_forest` | `AI >= 1` |
| 13 | `temperate_grassland` | otherwise |

Notes:

- `ice` and `tundra` use the Köppen polar boundaries: ice cap (`EF`) when the
  warmest month is at or below 0 °C, and tundra (`ET`) when the warmest month
  is below 10 °C. The 10 °C warmest-month isotherm approximates Earth's tree
  line. This differs from `simulation`'s current `temperature_c < 0` rule on
  purpose: boreal forest can survive a subzero annual mean, while a
  warmest-month test separates the treeline more honestly. The shared future
  classifier should reconcile the two.
- `alpine` has no single Earth treeline elevation: it ranges from about 1 km
  at high latitudes to about 3.4-4.2 km in the tropics and subtropics (Swiss
  Alps about 2.2 km, Rockies about 3.2-3.4 km, Himalaya about 4.2 km, Andes
  about 3.9 km, Mount Kinabalu about 3.4 km). The temperature rule already
  handles cold-latitude treelines, so the 3.5 km cutoff is the cap for warm
  high mountains and sits at the lower end of the low-latitude range.
- `lake` and `river` use the simulation's default thresholds,
  `LakeMinDepthKm = 0.01` and `RiverMinDrainageKm2 = 10000`.
- `rock_type` is deliberately not a surface colour input. It is a crustal host
  rock type present almost everywhere, not exposed bedrock; rocky-looking
  ground comes from `alpine` elevation for now. A rock-type diagnostic remains
  a separate overlay.

## 4. Palette

RGB is 0 to 255 and is an **albedo before lighting**: the shader still applies
its existing terrain normal, key light, fill light, and cavity term.

| Class | RGB | Colour |
|---|---|---|
| `ocean` | ocean ramp | 3-stop depth ramp, see below |
| `ice` | `(236, 240, 245)` | snow white |
| `lake` | `(43, 111, 165)` | lake blue |
| `river` | `(60, 137, 188)` | river blue |
| `tundra` | `(154, 150, 122)` | grey-brown |
| `alpine` | `(148, 141, 130)` | rock grey |
| `desert` | `(214, 183, 121)` | sand |
| `shrubland` | `(181, 163, 106)` | dry scrub |
| `savanna` | `(171, 155, 76)` | yellow-green |
| `temperate_grassland` | `(143, 160, 82)` | grass green |
| `boreal_forest` | `(45, 92, 62)` | dark blue-green |
| `temperate_forest` | `(56, 120, 58)` | mid green |
| `tropical_forest` | `(27, 104, 46)` | deep green |

The ocean ramp is interpolated over `h` in km:

| Height km | RGB |
|---|---|
| -6 | `(6, 24, 64)` |
| -3 | `(13, 52, 105)` |
| 0 | `(26, 102, 148)` |

Below -6 km the -6 stop is used; from 0 km upward the land classes apply.
The ocean is always ocean, including beneath polar sea ice; a sea-ice overlay
from `siconc` is a later refinement.

## 5. Server contract

### 5.1 `/meta`

`GET /meta` gains one member, `surface`:

```json
"surface": {
  "available": true,
  "missing": [],
  "summary": "Derived surface colour: land cover from GCM temperature, precipitation and a Holdridge PET proxy; lakes from lake_depth; rivers from drainage_area.",
  "look_for": "Green wet and forest belts, tan arid and desert belts, white frozen ground, grey alpine rock, blue lakes and river networks.",
  "inputs": ["tas_monthly", "pr_monthly", "lake_depth", "drainage_area"],
  "classes": [
    {"name": "ocean", "label": "Ocean", "color": [26, 102, 148]},
    {"name": "ice", "label": "Ice", "color": [236, 240, 245]},
    {"name": "lake", "label": "Lake", "color": [43, 111, 165]},
    {"name": "river", "label": "River", "color": [60, 137, 188]},
    {"name": "tundra", "label": "Tundra", "color": [154, 150, 122]},
    {"name": "alpine", "label": "Alpine / bare rock", "color": [148, 141, 130]},
    {"name": "desert", "label": "Desert", "color": [214, 183, 121]},
    {"name": "shrubland", "label": "Shrubland", "color": [181, 163, 106]},
    {"name": "savanna", "label": "Savanna", "color": [171, 155, 76]},
    {"name": "temperate_grassland", "label": "Temperate grassland", "color": [143, 160, 82]},
    {"name": "boreal_forest", "label": "Boreal forest", "color": [45, 92, 62]},
    {"name": "temperate_forest", "label": "Temperate forest", "color": [56, 120, 58]},
    {"name": "tropical_forest", "label": "Tropical forest", "color": [27, 104, 46]}
  ],
  "ocean_stops": [
    {"height_km": -6, "color": [6, 24, 64]},
    {"height_km": -3, "color": [13, 52, 105]},
    {"height_km": 0, "color": [26, 102, 148]}
  ],
  "thresholds": {
    "ice_max_warm_month_c": 0,
    "tundra_max_warm_month_c": 10,
    "alpine_min_elevation_km": 3.5,
    "desert_max_aridity_index": 0.2,
    "shrubland_max_aridity_index": 0.5,
    "boreal_max_annual_temperature_c": 5,
    "tropical_min_warm_month_c": 20,
    "forest_min_aridity_index": 1.0,
    "pet_coefficient_mm_per_c": 58.93
  },
  "river_min_drainage_km2": 10000,
  "lake_min_depth_km": 0.01
}
```

When the required climate is absent:

```json
"surface": {
  "available": false,
  "missing": ["tas_monthly", "pr_monthly"],
  "inputs": []
}
```

`missing` names the preferred monthly pair when neither a monthly pair nor an
annual pair is present; the plain-text `/surface` error says both acceptable
forms. When the annual fallback is in use, `inputs` contains
`["temperature_c", "precipitation_mm_per_year"]` plus whichever optional
hydrology attributes are present. For a world directory with a matching
`climate-downscaled` role, `inputs` contains `tas_monthly`, `pr_monthly`, and
whichever domain hydrology attributes are present, even though the climate
values are sampled directly from the downscaled artifact. `classes`,
`ocean_stops`, and `thresholds` are omitted when `available` is false.
`thresholds` holds the live values of `SurfaceParams`; the numbers in the table
in section 3 are the defaults.

### 5.2 `GET /surface/{z}/{x}/{y}`

Query parameter: `n`, the number of cells per side, with the same default,
range (1 to 256), and validation as `/tile`.
A malformed path, missing required climate, or a level past the server's
maximum is handled exactly as `/tile` handles path and `n` errors: malformed
path or `n` is `400`, level past maximum or `x`/`y` outside the level grid is
`404`, and missing surface climate is `400`.

Response `Content-Type: application/octet-stream`, little endian:

| Offset | Size | Type | Field |
|---|---|---|---|
| 0 | 4 | bytes | magic, `PSRF` |
| 4 | 2 | uint16 | format version, 1 |
| 6 | 2 | uint16 | level `z` |
| 8 | 4 | uint32 | `x` |
| 12 | 4 | uint32 | `y` |
| 16 | 4 | uint32 | `n` |
| 20 | 4 | float32 | `lat0`, degrees |
| 24 | 4 | float32 | `lon0`, degrees |
| 28 | 4 | float32 | `lat1`, degrees |
| 32 | 4 | float32 | `lon1`, degrees |
| 36 | 3·(n+1)² | uint8[] | R, G, B per vertex, row-major |

The grid is the same `(n+1) × (n+1)` grid over the same box as the tile:
row-major from `lat0` to `lat1`, and within a row from `lon0` to `lon1`.
The 36-byte header is the same layout as the `PMKS` mask header.
Response length is `36 + 3·(n+1)²` bytes.

The `/tile` format stays at version 3. This is a separate request for the
composite colour, analogous to `/mask` for the feature/field colour.

## 6. Client contract

- `web/index.html`: `#baseColor` gains `<option value="surface">Surface</option>`,
  included only when `meta.surface.available` is true.
- `web/js/color.js` and `web/js/atlas.js`: parse `meta.surface.classes`,
  `meta.surface.ocean_stops`, and `meta.surface.thresholds`; the Surface atlas
  shows each class swatch and label, the ocean ramp, every live threshold
  value, and the listed `inputs`.
- `web/js/tiles.js` and `web/js/buffers.js`: when the base colour is `surface`,
  fetch `/surface/{z}/{x}/{y}?n=...` for each tile, decode the `PSRF` response,
  and keep the 3-component surface buffer per tile. Cache it beside the tile;
  switching away and back does not re-request an unchanged tile.
- `web/js/shaders.js`: add a vertex attribute `aSurface` (three floats 0..1)
  and a `vSurface` varying; `uBaseMode == 3` selects `vSurface` instead of the
  elevation/crust/plate colours. The existing `uColorMix`, feature overlay,
  terrain shading, lighting, and local view are unchanged.
- If `/surface` fails for a tile, that tile falls back to the elevation colour
  and the status line reports the error.
- The existing feature/layer overlay remains usable on top of Surface.
- URL state `baseColor=surface` is accepted only when `meta.surface.available`;
  otherwise the viewer uses `elevation`.

## 7. Tests

- Classifier unit tests: every class and every threshold boundary, rule
  precedence (ocean, ice, lake, river, tundra, alpine, biome), missing optional
  hydrology, non-finite climate, monthly-to-annual conversion, and the
  annual-only fallback.
- Server tests: `/meta` surface shape when climate is present and absent;
  `/surface` header, byte length, row-major orientation, known pixel RGB values;
  `/surface` with missing climate returns `400`; `/tile` remains version 3 and
  unchanged; optional hydrology absent emits no lake/river; a world directory
  with a `climate-downscaled` role samples climate directly from the domain
  nodes rather than the resampled world samples, and falls back to `climate-grid`
  when the downscaled role is absent.
- Web tests: `PSRF` decoding, surface buffer binding, base-mode selection, URL
  state fallback, and atlas class swatches. Existing node tests and Go tests
  keep passing.

## 8. Later refinements

- **Seasonal and monthly views:** add an optional `month` query parameter to
  `/surface` (omitted or `0` means annual). The biome classification always
  uses the whole year; a month changes appearance only (snow/ice cover,
  vegetation tone), not the biome class. The 12 monthly inputs are already in
  the required data.
- **Shared per-sample data:** a derived-environment stage may write a
  per-sample land-cover/biome attribute (the 13 names above). The server then
  uses that attribute when present instead of computing the classification,
  and `simulation` can read the same attribute. The `/surface` format and
  palette stay the same.
