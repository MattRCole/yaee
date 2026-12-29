# World directory format

A **world directory** is one pipeline artifact: a directory holding a
`manifest.json` and the stage outputs of one world. It replaces the current
pile of files all named `*.yaee` with one directory per world, while keeping
every stage's native file format.

The single-file yaee datafile (`docs/datafile.md`) does not change. A world
directory is the outer package; `base/world.yaee` is still a
`YAEEDATA` version 1 file and every existing reader can read it.

## 1. Directory layout

The manifest is authoritative: a reader finds files by role, not by name. The
paths below are the conventions every writer uses.

```text
<world-dir>/
  manifest.json
  base/
    world.yaee                      # role base, format yaeedata
  features/
    stack.json                     # role feature-stack, format feature-stack-json
    baked.yaee                     # role baked-world, format yaeedata (optional)
  climate/
    surface/
      T21/                          # PlaSiC cold-start surface files
    monthly/                       # PlaSiC monthly NetCDF output
    grid/
      climate.json                  # role climate-grid, format climate-grid
      lat.f64
      lon.f64
      tas_monthly.f64
      pr_monthly.f64
      ua_lowest_monthly.f64
      va_lowest_monthly.f64
    world.yaee                     # role climate-world, format yaeedata (optional)
    downscaled/
      climate.json                  # role climate-downscaled, format climate-downscaled
      tas_monthly.f64
      pr_monthly.f64
      runoff.f64
  erosion/
    world.yaee                     # role erosion-world, format yaeedata
    domain/
      domain.json                  # role erosion-domain, format erosion-domain
      positions.f64
      triangles.i32
      fields/
        initial_elevation.f64
        outlets.u8
        elevation.f64
        filled_elevation.f64
        lake_depth.f64
        drainage_area.f64
        receiver.i32
        fluvial_erosion_km.f64
        hillslope_change_km.f64
        soil_change_km.f64
        erosion_power.f64
  simulation/
    sim.json                        # role simulation, format simu-json
```

A directory may hold only some stages. A bare generated world is just
`manifest.json` plus `base/world.yaee`.

## 2. `manifest.json`

UTF-8 JSON object. Writers write it indented by two spaces, with members in
the order below, and end it with a newline. Readers accept any whitespace and
ignore unknown members.

```json
{
  "magic": "YAEEWORLD",
  "format_version": 1,
  "name": "seed-1",
  "files": [
    {
      "role": "base",
      "kind": "file",
      "stage": "yaee",
      "format": "yaeedata",
      "path": "base/world.yaee",
      "sha256": "0b4d...64 lowercase hex characters...",
      "bytes": 365258206,
      "command": "yaee generate",
      "version": "1.18.0"
    }
  ]
}
```

### Top-level members

| Member | JSON type | Required | Meaning |
|---|---|---|---|
| `magic` | string | yes | Exactly `YAEEWORLD` |
| `format_version` | integer | yes | Exactly `1` |
| `name` | string | no | Optional human-facing name of the world |
| `files` | array of file entries | yes | One entry per role; may be `[]` |

### File entry members

| Member | JSON type | Required | Meaning |
|---|---|---|---|
| `role` | string | yes | Unique role name, non-empty, for example `base` |
| `kind` | string | yes | `file` or `directory` |
| `stage` | string | yes | Producing stage: `yaee`, `feature-engine`, `erosion`, `weather`, or `simulation` |
| `format` | string | yes | Format name from section 3 |
| `path` | string | yes | Relative slash-separated path under the world directory |
| `sha256` | string | for `file` | Lowercase hex SHA-256 of the file's bytes; empty for a `directory` |
| `bytes` | integer | for `file` | File size in bytes; `0` for a `directory` |
| `inputs` | array of strings | no | Roles in this directory the output was derived from; omitted when empty |
| `command` | string | no | Command that produced the output, for example `erode` |
| `version` | string | no | Module version that produced the output, when the module has one |

Rules:

- `role` is unique across `files`.
- `path` is relative, slash-separated, contains no `.` or `..` element, does
  not start with `/`, is not empty, and is not `manifest.json`.
- For `kind: "file"`, `sha256` is 64 lowercase hexadecimal characters and
  `bytes` is the file's size. For `kind: "directory"`, `sha256` is empty and
  `bytes` is 0.
- Every role in `inputs` is another entry in `files`.
- A writer updates the file first, then the manifest. The manifest is written
  through a temporary file and renamed.

## 3. Roles, formats, and paths

| Role | Stage | Format | Kind | Path | Inputs |
|---|---|---|---|---|---|
| `base` | `yaee` | `yaeedata` | file | `base/world.yaee` | none |
| `feature-stack` | `feature-engine` | `feature-stack-json` | file | `features/stack.json` | `base` |
| `baked-world` | `feature-engine` | `yaeedata` | file | `features/baked.yaee` | `base` |
| `erosion-domain` | `erosion` | `erosion-domain` | file | `erosion/domain/domain.json` | source role |
| `erosion-world` | `erosion` | `yaeedata` | file | `erosion/world.yaee` | source role |
| `climate-surface` | `weather` | `plasic-surface` | directory | `climate/surface/<resolution>` | source role |
| `climate-monthly` | `weather` | `plasic-monthly` | directory | `climate/monthly` | `climate-surface` when present |
| `climate-grid` | `weather` | `climate-grid` | file | `climate/grid/climate.json` | `climate-monthly` when present |
| `climate-downscaled` | `weather` | `climate-downscaled` | file | `climate/downscaled/climate.json` | `climate-grid` and `erosion-domain` |
| `climate-world` | `weather` | `yaeedata` | file | `climate/world.yaee` | source role |
| `simulation` | `simulation` | `simu-json` | file | `simulation/sim.json` | source role |

The source role is the role the command's input came from: `erosion-world` if
present, otherwise `base` for weather; `base` for erosion and feature-engine.
Other inputs, such as `feature-stack`, `climate-grid`, `erosion-domain`, or
`climate-monthly`, are listed in `inputs` when the output used them.

## 4. Shared Go package

The manifest is implemented in `internal/worlddir` of the root module,
importable by every module in this repository.

```go
package worlddir

const (
    ManifestName  = "manifest.json"
    Magic          = "YAEEWORLD"
    FormatVersion = 1
)

const (
    RoleBase           = "base"
    RoleFeatureStack   = "feature-stack"
    RoleBakedWorld     = "baked-world"
    RoleErosionDomain  = "erosion-domain"
    RoleErosionWorld   = "erosion-world"
    RoleClimateSurface    = "climate-surface"
    RoleClimateMonthly    = "climate-monthly"
    RoleClimateGrid       = "climate-grid"
    RoleClimateDownscaled = "climate-downscaled"
    RoleClimateWorld      = "climate-world"
    RoleSimulation         = "simulation"
)

const (
    KindFile      = "file"
    KindDirectory = "directory"
)

const (
    FormatYAEEDATA      = "yaeedata"
    FormatFeatureStack  = "feature-stack-json"
    FormatErosionDomain = "erosion-domain"
    FormatPlaSiCSurface = "plasic-surface"
    FormatPlaSiCMonthly = "plasic-monthly"
    FormatClimateGrid       = "climate-grid"
    FormatClimateDownscaled = "climate-downscaled"
    FormatSimulation        = "simu-json"
)

var (
    ErrNotWorldDir        = cerrs.Error("worlddir: not a world directory")
    ErrUnsupportedVersion = cerrs.Error("worlddir: unsupported manifest version")
    ErrCorrupt            = cerrs.Error("worlddir: corrupt manifest")
    ErrMissingRole        = cerrs.Error("worlddir: role not found")
)

type File struct {
    Role    string   `json:"role"`
    Kind    string   `json:"kind"`
    Stage   string   `json:"stage"`
    Format  string   `json:"format"`
    Path    string   `json:"path"`
    SHA256  string   `json:"sha256"`
    Bytes   int64    `json:"bytes"`
    Inputs  []string `json:"inputs,omitempty"`
    Command string   `json:"command,omitempty"`
    Version string   `json:"version,omitempty"`
}

type Manifest struct {
    Magic         string `json:"magic"`
    FormatVersion int    `json:"format_version"`
    Name          string `json:"name,omitempty"`
    Files         []File `json:"files"`
}
```

Functions and behavior:

- `Load(dir string) (*Manifest, error)`: reads `<dir>/manifest.json`. A missing
  manifest or a wrong `magic` wraps `ErrNotWorldDir`; a wrong
  `format_version` wraps `ErrUnsupportedVersion`; malformed JSON, missing
  required members, duplicate roles, invalid paths, or an `inputs` role that
  is not in `files` wraps `ErrCorrupt`.
- `New(name string) *Manifest`: an empty version-1 manifest.
- `Save(dir string, m *Manifest) error`: sorts `Files` by `role`, validates,
  and atomically writes `<dir>/manifest.json`.
- `Register(dir string, f File) (File, error)`: loads the manifest if one
  exists (or starts a new one), validates `f`, fills `SHA256` and `Bytes` from
  the existing file or directory at `<dir>/<f.Path>`, replaces any entry with
  the same `role`, sorts, saves, and returns the stored entry. For a missing
  file it returns an error instead of creating an entry.
- `Resolve(dir, role string) (string, error)`: returns the joined path of the
  named role. A missing role wraps `ErrMissingRole`.
- `Select(dir string, roles ...string) (File, string, error)`: returns the first
  role that exists and its joined path; if none exists the error wraps
  `ErrMissingRole` and names every role tried.
- `IsWorldDir(dir string) bool`: true when `<dir>/manifest.json` is a regular
  file.
- `HashFile(path string) (sha256 string, bytes int64, err error)`.
- `WriteAtomic(path string, write func(io.Writer) error) (sha256 string, bytes int64, err error)`:
  creates parent directories, writes to a temporary file beside `path`,
  removes the temporary file on error, renames it to `path` on success, and
  returns the written file's hash and size.
- `(m *Manifest) Find(role string) (File, bool)`.
- `(m *Manifest) Path(dir, role string) (string, error)`.
- `(m *Manifest) Verify(dir string) error`: checks every entry exists; for files
  checks size and SHA-256, for directories checks the path is a directory.

## 5. Reading a world directory

Any command flag documented as accepting a world input accepts either a file
or a world directory. If the path is a directory, the command resolves the
role listed here; existing single-file behavior is unchanged.

| Command | Roles tried in order |
|---|---|
| `yaee render`, `yaee stats`, `yaee diff` (`-in`, `-against`) | `base` |
| `fengine` commands taking a world (`eval`, `render`, `stats`, `diff`, `preset`, `oracle`, `regions`, `potentials`, `review`, `bake`, `pack`) | `base` |
| `fengine mesh` (`-in`) | world from `base`; stack from `feature-stack` when present, otherwise empty |
| `erode` (input world) | `base` |
| `weather surface`, `weather attach` (input world) | `erosion-world`, then `base` |
| `weather downscale` | `climate-grid` and `erosion-domain` (or the `-climate` and `-domain` directories) |
| `simulation run`, `simulation rivers`, `simulation lakes` (input world) | `erosion-domain` when present (native nodes), otherwise `climate-world`, then `erosion-world`, then `base` |
| `simulation` commands taking a `SIMU` artifact (`query`, `events`, `changes`, `log`, `explain`, `entities`, `beliefs`, `records`, `travel`, `tellings`, and the mutating commands) | `simulation` |
| `planet-viewer/server` (`-in`) | world from `climate-world`, then `erosion-world`, then `base`; stack from `feature-stack` when present; native `erosion-domain`, `climate-downscaled`, and `climate-grid` are evaluated directly when present |

## 6. Writing a world directory

Flags that write into a world directory are `-world DIR`. They create the
directory and manifest if needed. Existing `-out` file flags keep working, and
`-out` and `-world` are mutually exclusive where both exist.

| Command | Writes | Notes |
|---|---|---|
| `yaee generate -world DIR` | `base` at `base/world.yaee` | `-checkpoint` still requires `-out` and is rejected with `-world` |
| `fengine pack -world DIR` | `feature-stack` at `features/stack.json` | Input world is `-in` or the directory's `base` |
| `fengine bake -world DIR` | `baked-world` at `features/baked.yaee` | Input world is `-in` or the directory's `base` |
| `erode -world DIR` | `erosion-world` at `erosion/world.yaee`, and when `-domain-spacing > 0` `erosion-domain` at `erosion/domain/domain.json` | Input world is `-in` or the directory's `base`; with `-domain-spacing`, `-domain-buffer` (default 50 km, 0 disables) adds that many km of dense ocean buffer nodes past the shoreline, `-domain-jitter` (default 0.25) sets the tangent-plane jitter fraction, and `-domain-seed` (default 0) salts the world's seed |
| `weather surface -world DIR` | `climate-surface` at `climate/surface/<resolution>` (directory) | Input world is `-in` or the directory's `erosion-world` then `base`; `-out` defaults to `<DIR>/climate/surface` |
| `weather run -world DIR` | `climate-monthly` at `climate/monthly` (directory) | `-data-dir` defaults to `<DIR>/climate/surface`; `-monthly-dir` defaults to `<DIR>/climate/monthly` |
| `weather attach -world DIR` | `climate-grid` at `climate/grid/climate.json`; with `-write-world`, also `climate-world` at `climate/world.yaee` | `-monthly` defaults to `<DIR>/climate/monthly`; `-write-world` reads `-in` or the directory's `erosion-world` then `base` and writes the sample-grid world too |
| `weather downscale -world DIR` | `climate-downscaled` at `climate/downscaled/climate.json` | Reads `climate-grid` and `erosion-domain` under `DIR`; `-climate`, `-domain`, and `-out` override the directories; `-height-attribute` is `elevation` (default) or `initial_elevation`; `-lapse-rate` defaults to 6.5 K/km, `-blend-km` to 50 km, and `-orographic-gain` to 5 |
| `simulation run -world DIR` | `simulation` at `simulation/sim.json` | Input world is built directly on `erosion-domain` nodes when present, otherwise from `climate-world`, `erosion-world`, or `base`; `climate-downscaled` overrides climate attributes on those nodes when present, otherwise `climate-grid` does |

When a command writes an output derived from a role in the same directory, it
records that role in the entry's `inputs`.

## 7. Off-grid erosion domain artifact

A domain artifact is a directory (conventionally `<world>/erosion/domain/`)
holding a `domain.json` and flat little-endian arrays. All numbers are
little-endian and unheadered; `domain.json` gives the count, element type,
component count, byte length, and SHA-256 of every array.

### `domain.json` members

In order:

| Member | JSON type | Meaning |
|---|---|---|
| `magic` | string | Exactly `ERODOMAIN` |
| `format_version` | integer | Exactly `1` |
| `spacing_km` | number | Requested domain node spacing, km |
| `radius_km` | number | Sphere radius, km |
| `height_attribute` | string | Resolved yaee attribute name the initial surface was sampled from |
| `node_count` | integer | Number of domain nodes, N |
| `triangle_count` | integer | Number of triangles, T |
| `land_nodes` | integer | Nodes whose initial elevation is greater than 0 |
| `outlet_nodes` | integer | Nodes marked as outlets |
| `coast_buffer_km` | number | Width of the dense ocean buffer beyond the shoreline, km; 0 when disabled |
| `jitter_fraction` | number | Maximum tangent-plane displacement of a candidate node as a fraction of `spacing_km`; 0 means the exact Fibonacci lattice |
| `jitter_seed` | integer | Unsigned 64-bit effective seed used to draw the jitter offsets (`Config.Seed XOR DomainOptions.Seed`) |
| `exported_km3` | number | Sediment volume exported to the sea, km³ |
| `params` | object | The erosion `Params` used, with snake_case member names (below) |
| `positions` | array descriptor | Unit-vector positions, type `float64`, components 3, count N |
| `triangles` | array descriptor | Corner indexes, type `int32`, components 3, count T |
| `fields` | array of array descriptors | One descriptor per named field; each has an extra `name` and `unit` member |

An array descriptor is:

```json
{
  "name": "elevation",
  "path": "fields/elevation.f64",
  "type": "float64",
  "components": 1,
  "count": 262084,
  "sha256": "...64 lowercase hex characters...",
  "bytes": 2096672,
  "unit": "km"
}
```

`name` and `unit` are present only for entries in `fields`. `type` is
`float64`, `int32`, or `uint8`; array byte length is
`count × components × element size` (8, 4, or 1 bytes). `path` is relative to
the directory holding `domain.json` and follows the same path rules as the
world manifest.

`params` uses these member names:
`k`, `m`, `uplift`, `dt`, `steps`, `diffusion`, `rock_factors`,
`soil_diffusion`, `soil_decay_depth`, `soil_production`, `runoff_attribute`,
`height_attribute`, `uplift_attribute`, `uplift_scale`, `transport_length`.

### Field names

| Name | Type | Components | Unit | Present |
|---|---|---:|---|---|
| `initial_elevation` | float64 | 1 | `km` | always |
| `outlets` | uint8 | 1 | empty | always; 1 is an outlet, 0 is not |
| `coast_buffer` | uint8 | 1 | empty | always for domains built by this package; 1 is a dense ocean-buffer node, 0 is not |
| `rock_factor` | float64 | 1 | empty | when `Domain.Inputs.RockFactor` is non-nil |
| `runoff` | float64 | 1 | empty | when `Domain.Inputs.Runoff` is non-nil |
| `uplift` | float64 | 1 | `km/My` | when `Domain.Inputs.Uplift` is non-nil |
| `soil_initial` | float64 | 1 | `km` | when `Domain.Inputs.Soil` is non-nil |
| `elevation` | float64 | 1 | `km` | always; final eroded elevation |
| `filled_elevation` | float64 | 1 | `km` | always |
| `lake_depth` | float64 | 1 | `km` | always |
| `drainage_area` | float64 | 1 | `km²` | always |
| `receiver` | int32 | 1 | empty | always; index into the domain nodes, or −1 |
| `fluvial_erosion_km` | float64 | 1 | `km` | always |
| `hillslope_change_km` | float64 | 1 | `km` | always |
| `soil_change_km` | float64 | 1 | `km` | always |
| `erosion_power` | float64 | 1 | `km^(2m)·My` | always |
| `soil_depth` | float64 | 1 | `km` | when the result has soil |
| `sediment_depth` | float64 | 1 | `km` | when the result has sediment |

Array files use `.f64` for float64, `.i32` for int32, and `.u8` for uint8:
`positions.f64`, `triangles.i32`, `fields/<name>.f64` (or `.i32`/`.u8`).
`positions.f64` is N records of `(x, y, z)` float64; `triangles.i32` is T
records of `(a, b, c)` int32.

### Go API

```go
// In package erosion.
const (
    DomainArtifactMagic         = "ERODOMAIN"
    DomainArtifactFormatVersion = 1
)

type DomainArtifact struct {
    Domain *Domain
    Result *Result
    Params Params
}

func WriteDomainArtifact(dir string, d *Domain, res *Result, p Params) error
func ReadDomainArtifact(dir string) (*DomainArtifact, error)
```

`WriteDomainArtifact` validates that the domain, result, and inputs agree in
length, writes all array files and `domain.json` atomically, and does not
change `d` or `res`. `ReadDomainArtifact` validates the magic, format version,
counts, byte lengths, and hashes, rebuilds `Domain.Mesh` with
`NewMeshFromTriangles`, and returns the reconstructed domain, result, and
params.

## 8. Native climate grid (`climate-grid`)

The GCM's native output is a small latitude/longitude grid, not a per-sample
array. `weather.WriteClimateGrid(monthlyDir, dir)` reads the final complete
calendar year of the PlaSiC monthly output and writes a portable, NetCDF-free
copy into the world directory at `climate/grid/`. `weather run -world` and
`weather attach -world` write this role; `weather attach -world` does not write
the sample-grid `climate-world` datafile unless `-write-world` is given:

```text
climate/grid/
  climate.json
  lat.f64
  lon.f64
  tas_monthly.f64
  pr_monthly.f64
  ua_lowest_monthly.f64
  va_lowest_monthly.f64
```

`climate.json` members, in order:

| Member | Type | Meaning |
|---|---|---|
| `magic` | string | Exactly `CLIMGRID` |
| `format_version` | integer | Exactly `2` |
| `nlat` | integer | at least 2 |
| `nlon` | integer | at least 2 |
| `months` | integer | Exactly `12` |
| `lat` | array descriptor | `lat.f64`, `float64`, 1 component, count `nlat`, unit `degrees_north` |
| `lon` | array descriptor | `lon.f64`, `float64`, 1 component, count `nlon`, unit `degrees_east` |
| `fields` | array of array descriptors | `tas_monthly`, `pr_monthly`, `ua_lowest_monthly`, `va_lowest_monthly`, in that order |

Each array descriptor has `name` (in `fields` only), `path`, `type`,
`components`, `count`, `sha256`, `bytes`, and `unit` (in `fields` only).
All four fields are `float64`, 12 components, `count = nlat × nlon`, record
order `j*nlon + i` where `j` indexes the stored `lat` order and `i` the stored
`lon` order; components are January to December. Units are `K` for
`tas_monthly`, `kg m-2 s-1` for `pr_monthly`, and `m s-1` for
`ua_lowest_monthly` and `va_lowest_monthly` (the lowest atmospheric level of
eastward and northward wind, sigma 0.9833 in the standard T21 build), as
PlaSiC wrote them. `lat` and `lon` are stored in the PlaSiC NetCDF order (lat
usually descending from north to south, lon ascending). NaN marks a masked
source cell.

Version 1 held only `tas_monthly` and `pr_monthly`; version 2 adds the two
lowest-level wind fields, used by the downscaled climate stage.

Derived quantities use the same definitions as `weather attach`:

- annual `tas` = mean of the 12 monthly values, K;
- `temperature_c = annual_tas − 273.15`, °C;
- annual `pr` = mean of the 12 monthly values, kg m-2 s-1;
- `precipitation_mm_per_year = annual_pr × 86400 × 360`;
- global mean `pr` = cos(lat)-weighted mean of annual `pr` over all grid cells;
- `precipitation = annual_pr / global_mean_pr`;
- land mean `pr` = cos(lat)-weighted mean of annual `pr` over grid cells whose
  centre is land (`height > 0`);
- `runoff = annual_pr / land_mean_pr`.

Go API in root module package `github.com/mattrcole/yaee/internal/climate`:

```go
const (
    Magic         = "CLIMGRID"
    FormatVersion = 2
    Months        = 12
)

type Grid struct {
    Lat              []float64 // degrees north, stored PlaSiC order
    Lon              []float64 // degrees east, stored PlaSiC order
    TasMonthly      []float64 // len 12*nlat*nlon, [cell*12 + month], K
    PrMonthly       []float64 // len 12*nlat*nlon, [cell*12 + month], kg m-2 s-1
    UaLowestMonthly []float64 // len 12*nlat*nlon, [cell*12 + month], m s-1
    VaLowestMonthly []float64 // len 12*nlat*nlon, [cell*12 + month], m s-1
}

type Sample struct {
    TasMonthlyK            [12]float64
    PrMonthlyRate          [12]float64
    UaLowestMonthly        [12]float64 // m s-1
    VaLowestMonthly        [12]float64 // m s-1
    TemperatureC          float64
    PrecipitationMMPerYear float64
    Precipitation          float64 // relative to global mean
    PrAnnual               float64 // kg m-2 s-1
}

func Read(dir string) (*Grid, error)
func Write(dir string, g *Grid) error
func (g *Grid) GlobalMeanPr() float64
func (g *Grid) LandMeanPr(land func(pos [3]float64) bool) float64
func (g *Grid) Sample(pos [3]float64) Sample
func (g *Grid) ApplyToWorld(w *yaee.World, heightAttribute string, monthly bool) ([]string, error)
```

`Sample` uses bilinear interpolation in `(lat, lon)` with longitude wrapping.
`ApplyToWorld` samples at every world sample: it always writes `temperature_c`,
`precipitation`, `precipitation_mm_per_year`, and `runoff`; when `monthly` is
true it also writes `tas_monthly` (K, 12 components), `pr_monthly`
(kg m-2 s-1, 12 components), `ua_lowest_monthly` (m s-1, 12 components), and
`va_lowest_monthly` (m s-1, 12 components). `heightAttribute` empty tries
`eroded_elevation` then `elevation`. It does not write the world to disk.

In the weather module:
`func WriteClimateGrid(monthlyDir, dir string) error` reads PlaSiC's `tas`,
`pr`, `ua`, and `va` (lowest level) and writes the grid directory using
`internal/climate`.

## 9. Downscaled climate (`climate-downscaled`)

`weather downscale` evaluates the coarse climate grid on the nodes of an
erosion domain and writes the portable downscaled climate into
`climate/downscaled/`. The artifact is indexed by the erosion-domain node
order; it is not a latitude/longitude grid.

```text
climate/downscaled/
  climate.json
  tas_monthly.f64
  pr_monthly.f64
  runoff.f64
```

`climate.json` members, in order:

| Member | Type | Meaning |
|---|---|---|
| `magic` | string | Exactly `CLIMDOWN` |
| `format_version` | integer | Exactly `1` |
| `node_count` | integer | Erosion-domain node count, at least 3 |
| `months` | integer | Exactly `12` |
| `domain` | object | Domain identity and fine surface |
| `params` | object | Downscaling parameters and mean precipitation |
| `fields` | array of array descriptors | `tas_monthly`, `pr_monthly`, `runoff`, in that order |

`domain` members, in order: `positions_sha256` (string, lowercase hex SHA-256
of the domain's positions encoded as little-endian float64 triples in node
order, the same bytes as the `erosion-domain` `positions.f64` array),
`spacing_km` (number, positive), `radius_km` (number, positive),
`height_attribute` (string, `elevation` or `initial_elevation`: the
erosion-domain field used as the fine surface height).

`params` members, in order: `lapse_rate_k_per_km` (number, default 6.5),
`blend_km` (number, at least 0, default 50), `orographic_gain` (number,
default 5), `global_mean_pr` (number, at least 0, kg m-2 s-1; area-weighted
global annual mean of the downscaled field over all domain nodes),
`land_mean_pr` (number, positive, kg m-2 s-1; area-weighted annual mean over
land nodes of the downscaled field).

Field descriptors have `name`, `path`, `type` (`float64`), `components`,
`count`, `sha256`, `bytes`, and `unit`. `tas_monthly` and `pr_monthly` have 12
components, count `node_count`, and units `K` and `kg m-2 s-1`; `runoff` has 1
component, count `node_count`, and unit `1`. Record order is node outer, month
January to December inner: `tas_monthly[node*12 + month]`. `runoff[node]` is
annual precipitation divided by `land_mean_pr`, so its area-weighted land mean
is 1.

Algorithm (`climate.Downscale` in `internal/climate`):

- Each node is assigned to the nearest `climate-grid` cell.
- The coarse surface height of a cell is the area-weighted mean of
  `max(fine_height_km, 0)` over all domain nodes in the cell, using spherical
  triangle areas.
- The land blend weight is 0 for ocean nodes (`height <= 0`) and for the
  shoreline, rising smoothly (smoothstep) to 1 at `blend_km` inland; with
  `blend_km = 0` it is 1 for every land node.
- `coarse_height_km` at a node is the bilinear interpolation of the GCM
  cell-mean elevation field (latitude clamps, longitude wraps), so the
  correction is continuous across GCM cell boundaries.
- Temperature: `tas_fine[m] = tas_grid[m] + w * lapse_rate_k_per_km *
  (coarse_height_km - fine_height_km)` for every month. Ocean nodes (`w = 0`)
  keep the bilinear grid value. In a mixed land/ocean cell land is colder or
  warmer than the cell value by its elevation difference; temperature is not
  renormalized per cell.
- Precipitation: the terrain gradient is computed from the domain triangles;
  the slope along the lowest-level wind is `(ua*grad_east + va*grad_north) /
  speed`, the log factor is `orographic_gain * slope` clamped to `[-2, 2]` (0
  in calm wind), and the final value is `pr_grid[m] * exp(w * log_factor)`.
  Precipitation is continuous across GCM cell boundaries and is clamped to at
  least 0. It is not renormalized per cell; `global_mean_pr` and `land_mean_pr`
  are measured from the downscaled field.
- `runoff` is annual precipitation (mean of the 12 months) divided by
  `land_mean_pr`, the area-weighted mean over nodes with `height > 0`; if no
  land node exists it falls back to `global_mean_pr`, then 1.

Consumers:

- **`erode -world DIR -domain-spacing d`**: passes the manifest's
  `climate-downscaled` directory to `erosion.DomainOptions.DownscaledClimateDir`.
  When its `node_count` and `positions_sha256` match the domain being built
  and neither `-runoff-attribute` nor `-climate` is set, `Domain.Inputs.Runoff`
  is its `runoff`; otherwise it falls back to `climate-grid` when present, or
  fails when not. A missing or corrupt artifact is an error.
- **`simulation run -world DIR`**: prefers `climate-downscaled` over
  `climate-grid`. When an `erosion-domain` role is present, the in-memory
  world is built directly on the domain's nodes and the downscaled fields are
  applied directly to those same nodes with
  `climate.ApplyDownscaledToWorld` (no resampling onto the base world); it
  writes `temperature_c`, `precipitation`, `precipitation_mm_per_year`, and
  `runoff`.
- **`planet-viewer/server`**: prefers `climate-downscaled` over
  `climate-grid`. When the downscaled role is present and matches the erosion
  domain, the Surface view samples `tas_monthly` and `pr_monthly` directly from
  the artifact on the erosion domain at every tile vertex (locating the vertex
  once and interpolating all 12 months from the containing triangle's corners);
  the attributes `temperature_c`, `precipitation`, `precipitation_mm_per_year`,
  `runoff`, `tas_monthly`, and `pr_monthly` are still applied to the world in
  memory. When no `climate-downscaled` role is present, `climate-grid` is
  applied to the world samples and the Surface view samples those attributes as
  before. `/meta`'s `surface.inputs` lists `tas_monthly`, `pr_monthly`, and the
  domain hydrology attributes when present.

Go API in `github.com/mattrcole/yaee/internal/climate`:

```go
const (
    DownscaledMagic         = "CLIMDOWN"
    DownscaledFormatVersion = 1
    DefaultLapseRateKPerKm  = 6.5
    DefaultBlendKm          = 50.0
    DefaultOrographicGain   = 5.0
)

type Downscaled struct {
    NodeCount              int
    DomainPositionsSHA256 string
    DomainSpacingKm       float64
    DomainRadiusKm        float64
    HeightAttribute       string
    LapseRateKPerKm       float64
    BlendKm               float64
    OrographicGain       float64
    GlobalMeanPr         float64
    LandMeanPr           float64
    TasMonthly           []float64 // len NodeCount*12, K
    PrMonthly            []float64 // len NodeCount*12, kg m-2 s-1
    Runoff                []float64 // len NodeCount, dimensionless
}

type DownscaleSurface struct {
    Positions       [][3]float64
    Triangles       [][3]int32
    Elevation       []float64 // km
    RadiusKm        float64
    SpacingKm       float64
    HeightAttribute string
}

type DownscaleOptions struct {
    LapseRateKPerKm float64
    BlendKm          float64
    OrographicGain  float64
}

func HashPositions(positions [][3]float64) string
func Downscale(g *Grid, s DownscaleSurface, opts DownscaleOptions) (*Downscaled, error)
func WriteDownscaled(dir string, d *Downscaled) error
func ReadDownscaled(dir string) (*Downscaled, error)
func (d *Downscaled) Validate() error
func ApplyDownscaledToWorld(w *yaee.World, d *Downscaled, resample DownscaledResampler, monthly bool) ([]string, error)
```

`HashPositions` equals the `sha256` of the erosion-domain `positions.f64`
descriptor. `ApplyDownscaledToWorld` writes `temperature_c`, `precipitation`
(relative to `global_mean_pr`), `precipitation_mm_per_year`, and `runoff`;
with `monthly` true it also writes `tas_monthly` and `pr_monthly`.
`DownscaledResampler` is `func(values []float64, components int) ([]float64,
error)`, returning world-sample-major values.

## 10. Domain sampling and native consumers

Package `erosion` adds:

```go
type DomainSampler struct { ... }

func NewDomainSampler(d *Domain) (*DomainSampler, error)
func (s *DomainSampler) Locate(pos [3]float64) (triangle int, weights [3]float64, ok bool)
func (s *DomainSampler) Value(values []float64, pos [3]float64) (float64, bool)
func (s *DomainSampler) Nearest(pos [3]float64) int
```

`NewDomainSampler` builds a `yaee.NewLocator` over the domain's positions and
triangles. `Value` returns the barycentric interpolation of a per-node array at
a direction, and reports false for an invalid direction or a values slice of
the wrong length. A sampler is read-only and safe for concurrent use.
For constant/categorical arrays (`outlets`, `receiver`) use `Locate` or
`Nearest`.

Consumers:

- **`erosion` command**: `erode -world DIR -domain-spacing d` evaluates a
  `feature-stack` role, when present and `-height-attribute` is empty, at every
  domain point through `fengine.Composer.Z(Query{Point, SpacingKm: d})` plus
  the base elevation. When the manifest has a `climate-downscaled` role whose
  node count and positions hash match the domain and `-runoff-attribute` is
  empty, the domain's `Inputs.Runoff` comes from it; otherwise, when the
  manifest has a `climate-grid` role, runoff is sampled from that grid.
  `BuildContinentDomainWithOptions` takes
  `DomainOptions{SpacingKm, CoastBufferKm, JitterFraction, Seed, HeightAttribute, HeightAt, ClimateDir, DownscaledClimateDir}`;
  `BuildContinentDomain(w, spacing, p)` remains as a shortcut with no coast
  buffer and `DefaultDomainJitterFraction` (0.25) jitter.
  `Domain.ResampleFieldToWorld(w, values, components)` interpolates any
  continuous per-node field onto the world's samples through the domain
  triangulation.
  `CoastBufferKm` (CLI `-domain-buffer`, default 50 km) keeps candidate
  ocean nodes within that great-circle distance past the shoreline as dense
  outlet nodes, so the erosion mesh continues smoothly across the coast instead
  of jumping from the land lattice to the sparse far-ocean cover.
  `JitterFraction` (CLI `-domain-jitter`, default 0.25) displaces each
  Fibonacci candidate node on the tangent plane by a uniform random offset of
  at most that fraction of the spacing; 0 keeps the exact lattice. `Seed`
  (CLI `-domain-seed`, default 0) salts `Config.Seed` for the deterministic
  PCG stream. The effective values are stored in the domain artifact as
  `jitter_fraction` and `jitter_seed`. The registered
  `erosion-domain` and `erosion-world` entries list the roles they used in
  `inputs`.
- **`simulation` command**: when its input is a world directory, `loadWorld`
  builds the in-memory world directly on the `erosion-domain` nodes when a
  domain role exists: positions and triangles come from the domain, `elevation`
  is the initial domain surface, and `eroded_elevation`, `drainage_area`,
  `receiver`, `filled_elevation`, and `lake_depth` (plus optional soil and
  sediment) are the domain result fields. It does not resample the domain onto
  `base`. Otherwise it reads `climate-world`, `erosion-world`, or `base`. If a
  `climate-downscaled` role exists, it is applied directly to the same domain
  nodes with `monthly = false`, replacing any attached climate attributes;
  otherwise a `climate-grid` role is sampled at the world nodes. The
  `simulation` manifest entry lists the roles used in `inputs`.
- **`planet-viewer/server`**: when its input is a world directory, the world
  role is `climate-world`, then `erosion-world`, then `base`; the stack is
  `feature-stack` when present. If `erosion-domain` is present, the server
  evaluates `eroded_elevation` and the other erosion fields directly on the
  domain at each tile query point (via `DomainSampler`) instead of interpolating
  them from the world samples. For surface-height domain fields
  (`eroded_elevation`, `filled_elevation`, `initial_elevation`), the dense
  domain (land, shoreline, and `coast_buffer` nodes) is used at full strength
  and blends smoothly into the pre-erosion `elevation` attribute over the outer
  sparse-ocean triangles; this removes the hard mesh cut at the coastline. When
  the `erosion-domain` manifest entry lists `feature-stack` in `inputs`, the
  domain surface already contains the feature modifier, so the server does not
  add the composer again on domain-served points (it adds it only on the
  pre-erosion portion of the blend). If `climate-downscaled` is present, its
  monthly fields are applied in memory to the world and the Surface view
  samples them directly on the erosion domain at every tile vertex; otherwise
  `climate-grid` is used and the Surface view samples the world attributes.
  If `-height` is not given explicitly and an `erosion-domain` role exists, the
  server uses `eroded_elevation`.

## 11. Inspecting a world directory

`yaee world -dir DIR [-verify]` prints the manifest JSON (indented by two
spaces, ending in a newline) to standard output. With `-verify`, it also checks
every listed file's size and SHA-256 and every listed directory, returning an
error if anything does not match. It is implemented in `cmd/yaee` using
`internal/worlddir`.

`scripts/build-world.sh` is the from-scratch pipeline helper: it runs
`yaee generate`, `fengine pack`, optional weather steps, `erode`, and
`simulation run` against one world directory. Its flags and environment
variables are documented in its usage text and in `docs/pipeline.md`.
