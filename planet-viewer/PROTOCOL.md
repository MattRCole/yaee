# planet-viewer protocol

The front end (`web/`) and the back end (`server/`) meet here. This file is the
contract between them; both implement it exactly.

## Directions and units

Latitude is in degrees from -90 (south) to 90 (north). Longitude is in degrees
from -180 (west) to 180 (east), wrapping. A direction is the unit vector

    x = cos(lat) cos(lon)
    y = cos(lat) sin(lon)
    z = sin(lat)

in the same axes as `yaee.World.Positions`: +z is north, longitude 0 is +x,
east is +y. Heights are km above sea level, distances km, angles degrees
unless a field name says radians.

## Tiles

A tile at level `z` covers a latitude/longitude rectangle. Level `z` has

    rows = 2^z        y from 0 (south) to rows-1 (north)
    cols = 2^(z+1)    x from 0 (west) to cols-1 (east)

and tile `(z, x, y)` spans

    lat0 = -90 + y * 180 / rows     lat1 = lat0 + 180 / rows
    lon0 = -180 + x * 360 / cols    lon1 = lon0 + 360 / cols

So level 0 is two 180° × 180° tiles, and every tile is square in degrees: a
square near the equator, a trapezoid toward a pole.

A tile's samples are a regular `(n+1) × (n+1)` grid over the box: `n` cells
per side, row-major from `lat0` to `lat1` and, within a row, from `lon0` to
`lon1`. The level of detail of a request is the grid's ground spacing,
`(lat1 - lat0) · π/180 · radius / n` km (the meridional spacing, which does
not depend on latitude); the server bands features to it.

## Requests

    GET /tile/{z}/{x}/{y}?n={n}&layer={type}&class={name}&depth={km}&field={attribute}&component={index}&scale={linear|log}

`n` is the number of cells per side: optional, default 64, from 1 to 256.
`layer` is optional: a layer type in the current stack, whose mask the tile
then carries for feature colouring. An unknown layer type is `400`. `class`
is optional and needs `layer`: it selects what the mask carries - the
potential of a named oracle class, or `all` for the dominant class packed
into one byte. `depth` is optional, in km below the surface: it only changes
what an oracle class reports, since the surface is always at depth 0.
`field` is optional and excludes `layer`: a per-sample float64 attribute,
either a single-component attribute or a 12-component attribute whose name
ends in `_monthly`, which the mask then carries normalized to 0..255 over the
attribute's finite minimum and maximum across all components. `component` is
optional with `field`: a zero-based component index, default 0. For a
12-component `_monthly` field, 0 is January and 11 is December. A malformed
`component`, a `component` without `field`, or an index outside
`0..components-1` is `400`. `scale` is optional with `field`: `linear`, or
`log` to space the values logarithmically; the default is the attribute's
`log` suggestion from `/meta`. The response is binary,
`application/octet-stream`, laid out below.

    GET /classes?layer={type}

returns JSON: the oracle class names the layer declares, in order, and an
empty list for a layer with none. The order is the index order of the packed
mask.

    GET /layers

returns JSON: every registered feature type, sorted by type, with the metadata
a tuner builds its controls from:

    [
      {
        "type": "<registered type>",
        "summary": "<what it models>",
        "look_for": "<what a reviewer should see>",
        "term": "<the real-world feature>",
        "link": "<optional reference URL>",
        "group": "<feature family>",
        "params": [
          {"name": "<param>", "default": 0.5, "min": 0, "max": 1,
           "doc": "<unit and meaning>"}
        ]
      }
    ]

`look_for`, `term`, `link`, and `group` are omitted when empty. `group` is the
feature's family, for subdividing a long list in a client: one of `Plate
boundaries`, `Orogens and rifts`, `Volcanism`, `Basins and uplift`, or
`Subsurface`. Each param's `min` and
`max` are the suggested slider range, and a type with no params has an empty
list. This is metadata only: the live stack is at `/stack`, and a layer's
values are its `params` members.

    GET /meta

returns JSON:

    {"radius_km": 6370, "height_attribute": "elevation",
     "attributes": [
       {"name": "elevation", "unit": "km", "min": -10, "max": 10,
        "log": false, "components": 1, "group": "Geology"},
       {"name": "tas_monthly", "unit": "K", "min": 206.4, "max": 311.9,
        "log": false, "components": 12,
        "component_names": ["Jan", "Feb", "Mar", "Apr", "May", "Jun",
                             "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"],
        "alternate_units": [
          {"unit": "°C", "scale": 1.0, "offset": -273.15},
          {"unit": "°F", "scale": 1.8, "offset": -459.67}
        ],
        "group": "Weather"}
     ],
     "max_level": 9, "default_n": 64, "max_n": 256}

`height_attribute` names the per-sample float64 attribute the server draws as
height. It is `elevation` unless the server was started with `-height`.

`attributes` lists every single-component float64 attribute of the world and
every 12-component float64 attribute whose name ends in `_monthly`. Each entry
gives its unit, its finite minimum and maximum across all components, `log`,
whether a logarithmic scale is suggested for it (true when the values span
orders of magnitude, as drainage area does), and `components`, which is 1 or
12. A 12-component entry also carries `component_names`, the twelve month
abbreviations `Jan` through `Dec`; it is omitted for a single-component entry.
Any listed attribute may be requested as a tile's `field`; a 12-component field
is selected with `component`.

Each attribute may also carry `alternate_units`, an optional array of
display-only unit conversions:

    {"unit": "°C", "scale": 1.0, "offset": -273.15}

For an entry `{unit, scale, offset}`, the displayed value in `unit` is
`value * scale + offset`, where `value` is in the attribute's native `unit`.
`scale` is finite and positive, and `offset` is finite. An entry whose `unit`
is empty or equal to the native unit is ignored. The field is omitted when the
native unit has no alternate. Alternate units affect display labels only: they
never change `min`, `max`, the tile mask byte, or its normalization.

`summary` and `look_for` are omitted when empty. When present they are
one-line explanations of the attribute and of what to look for in an image of
it, for a client to display.

`group` is the attribute's domain, for subdividing a long list in a client. It
is one of `Geology`, `Weather`, `Erosion`, or `Other`; a client shows the
groups in that order and puts anything unrecognized in `Other`. The grouping is
stable: it is fixed by the attribute's name, so an attribute keeps its group
across worlds and versions.

`surface` describes the derived composite base colour, described in
[SURFACE.md](SURFACE.md). It is always present, with `available` true only when
the world has a usable climate pair: `tas_monthly` and `pr_monthly`, or the
annual fallback `temperature_c` and `precipitation_mm_per_year`. When available
it carries `summary`, `look_for`, `inputs`, `classes` (`name`, `label`,
`color` as RGB 0..255), `ocean_stops` (`height_km`, `color`), `thresholds`,
`river_min_drainage_km2`, and `lake_min_depth_km`. When unavailable it is
`{"available": false, "missing": ["tas_monthly", "pr_monthly"], "inputs": []}`;
`classes`, `ocean_stops`, and `thresholds` are omitted.

    GET /facts?lat={lat}&lon={lon}

returns JSON: the facts whose region covers the point, nearest region centre
first, at most 20, as an empty list when none does:

    [
      {
        "id": "andean_belt#123456",
        "feature": "andean_belt",
        "lat": -12.3, "lon": 45.6,
        "radius_km": 812.4,
        "area_km2": 1234567,
        "dz_min_km": 0.02, "dz_max_km": 1.8, "dz_mean_km": 0.7,
        "influence_max": 0.95, "influence_here": 0.82
      }
    ]

A fact is one connected region of one layer's influence, found on the world's
samples. `id` is derived from its content and is stable across runs of the same
artifact; `lat` and `lon` are its centre; `radius_km` bounds the region;
`area_km2` is its area; the `dz_*_km` members are the range and mean of its
height modifier, `influence_max` is its strongest mask, and `influence_here`
is its mask at the queried point. Records come strongest where the query
stands first. A malformed `lat` or `lon` is `400`.

## Tile bytes

Little endian. Format version 2 adds the feature mask and version 3 adds the
crust and plate blocks; a version 1 tile ends after the heights.

| offset | size | type | field |
|--------|------|------|-------|
| 0 | 4 | bytes | magic, `PTIL` |
| 4 | 2 | uint16 | format version, 3 |
| 6 | 2 | uint16 | level `z` |
| 8 | 4 | uint32 | `x` |
| 12 | 4 | uint32 | `y` |
| 16 | 4 | uint32 | `n` |
| 20 | 4 | float32 | `lat0`, degrees |
| 24 | 4 | float32 | `lon0`, degrees |
| 28 | 4 | float32 | `lat1`, degrees |
| 32 | 4 | float32 | `lon1`, degrees |
| 36 | 4·(n+1)² | float32[] | height in km, row-major |
| 36 + 4·(n+1)² | (n+1)² | uint8[] | feature mask, row-major |
| 36 + 5·(n+1)² | (n+1)² | uint8[] | crust type, row-major |
| 36 + 6·(n+1)² | 2·(n+1)² | uint16[] | plate number, row-major |

The height is the final surface elevation: the yaee elevation interpolated
from the world, plus the feature stack's modifier. A renderer draws the
sphere of radius `radius_km + height`.

The feature mask is the selected layer's influence at each point, 0 to 255
for 0 to 1, in the same row-major order as the heights. It is all zero when
the request selects no layer. With `class={name}` it is that class's
potential, 0 to 255; with `class=all` it is packed as `intensity<<4 |
(index+1)`, where intensity is the dominant class's potential in 0 to 15 and
index is its place in the `/classes` order (0 is no class). A renderer
colours the surface by blending a per-layer colour over the height shading
with this mask and a fade.

The crust type is the `crust_type` attribute of the nearest world sample:
0 is oceanic crust and 1 is continental crust (yaee's `CrustOceanic` and
`CrustContinental`). The plate number is the `plate` attribute of the same
nearest sample, as a uint16; it is the temporary plate label of that world,
from 0 to P−1.

A reader must accept all three versions: a version 1 tile has heights only,
a version 2 tile heights and mask, and a version 3 tile all four blocks.

A client builds one vertex per grid point at its latitude and longitude, and
two triangles per cell:

    a = row*(n+1) + col
    b = a + 1
    c = a + (n+1)
    d = c + 1
    (a, b, d), (a, d, c)

## Mask-only requests

    GET /mask/{z}/{x}/{y}?n={n}&layer={type}&class={name}&depth={km}&field={attribute}&component={index}&scale={linear|log}

A tile's mask block without the rest: for refreshing the colour when only the
mask changed - a different layer, class, depth, field, or component. One of
`layer` and `field` is required; `field` excludes `class`. `class`, `depth`,
`field`, `component`, `scale`, and `n` mean what they mean for `/tile`.
`component` is only valid with `field`.

The grid is the same `(n+1) × (n+1)` grid over the same box as the tile, and
every mask byte means exactly what it means in the tile's mask block: the
layer's topology influence when `class` is absent, the potential of the named
class when it is given, the packed dominant class for `class=all`, or the
normalized value of the requested component of `field`. For a multi-component
field, normalization uses the field's overall minimum and maximum from `/meta`,
not the selected component's own range, so the colours of different components
are directly comparable.

Little endian:

| offset | size | type | field |
|--------|------|------|-------|
| 0 | 4 | bytes | magic, `PMKS` |
| 4 | 2 | uint16 | format version, 1 |
| 6 | 2 | uint16 | level `z` |
| 8 | 4 | uint32 | `x` |
| 12 | 4 | uint32 | `y` |
| 16 | 4 | uint32 | `n` |
| 20 | 4 | float32 | `lat0`, degrees |
| 24 | 4 | float32 | `lon0`, degrees |
| 28 | 4 | float32 | `lat1`, degrees |
| 32 | 4 | float32 | `lon1`, degrees |
| 36 | (n+1)² | uint8[] | mask, row-major |

A client applies it by replacing the mask vertex buffer of the tile with the
same `z`, `x`, `y`, and `n`; the heights, crust type, and plate number are
unchanged.

Errors are as for `/tile`: a malformed parameter, an unknown layer or field, a
`component` without `field`, an out-of-range `component`, or a class the layer
does not have is `400`; a level past the server's maximum, or `x` or `y` outside
the level's grid, is `404`.

## Surface requests

    GET /surface/{z}/{x}/{y}?n={n}

returns the derived composite Surface colour of one tile: the same grid and
box as `/tile`, with `n` optional, default 64, from 1 to 256. It is available
only when `/meta`'s `surface.available` is true; otherwise it is `400`. A
malformed path or `n` is `400`, and a level past the server's maximum or `x`
or `y` outside the level's grid is `404`. The surface classification is
specified in [SURFACE.md](SURFACE.md).

Little endian:

| offset | size | type | field |
|--------|------|------|-------|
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

The response is `36 + 3·(n+1)²` bytes. Each RGB triple is the surface albedo
before lighting, in the same row-major vertex order as the tile. The client
fetches it alongside the tile only when the Surface base colour is selected and
uses the tile's height for relief shading.

## Errors

A malformed `z`, `x`, `y`, `n`, or `component`, a `component` without `field`,
or a `component` index outside the field's component count is `400` with a
plain-text message. A level past the server's maximum is `404`. Anything else
is `500`.
