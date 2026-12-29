# weather

A separate Go module that drives [PlaSiC](https://github.com/sunmoumou1/PlaSiC),
a C11 GCM derived from PlaSim, over a yaee world and attaches PlaSiC's monthly
climate output back onto the yaee samples as attributes.

It is not part of the root `yaee` package and does not change the generator's
output. It replaces the placeholder analytic climate (`erosion/climate.go`)
behind the same per-sample seam described in `docs/pipeline.md` and
`docs/project-direction.md`.

## Requirements

- Go 1.27+ with cgo enabled.
- NetCDF-C development headers, found by `pkg-config netcdf`
  (Fedora: `netcdf-devel`; Arch: `netcdf`).
- PlaSiC built with `MPI=1` and a known compile-time `NPRO` (the number of
  MPI ranks passed to `weather run`). PlaSiC also needs SHTns, FFTW3, LAPACK,
  and an MPI compiler; see PlaSiC's `INSTALL.md`.

A slab-ocean build for the cheap pre-run is:

```sh
make -C src all NLAT=32 NLEV=10 NPRO=16 MPI=1 \
  OCEAN_MODEL=slab \
  SHTNS_PREFIX="$HOME/.local/shtns-3.7.5"
```

It produces `build/T21_L10_MPI_P16/plasic.x` (no `_O16` suffix). The 3-D
ocean build produces `build/T21_L10_MPI_P16_O16/plasic.x`.

## Commands

Run from this directory (`weather/`):

```sh
# 1. Write PlaSiC cold-start NetCDF surface files from an eroded yaee world.
# Add -seed-monthly DIR to seed surface_temperature/sea_ice_cover from the
# final year of an earlier PlaSiC monthly output directory.
go run ./cmd/weather surface \
  -in ../tmp/tune25-baked-eroded.yaee \
  -out ../tmp/plasic-climate/surface \
  -resolution T21 \
  -height-attribute eroded_elevation

# 2. Run PlaSiC through mpirun. -ranks must equal the NPRO compiled into plasic.x.
# Default -ranks is 16 (measured ~245 steps/s on a Ryzen 9 7950X3D vs ~215 at 8).
go run ./cmd/weather run \
  -plasic /path/to/PlaSiC/build/T21_L10_MPI_P16_O16/plasic.x \
  -ranks 16 \
  -data-dir ../tmp/plasic-climate/surface \
  -monthly-dir ../tmp/plasic-climate/monthly \
  -progress ../tmp/plasic-climate/progress.txt \
  -steps 172800 \
  -co2-ppm 360 \
  -calendar 360day

# 3. Attach the final year of PlaSiC monthly output to the eroded world.
# -land-attribute defines land for runoff normalization (default eroded_elevation).
go run ./cmd/weather attach \
  -in ../tmp/tune25-baked-eroded.yaee \
  -monthly ../tmp/plasic-climate/monthly \
  -out ../tmp/tune25-baked-eroded-climate.yaee \
  -land-attribute eroded_elevation \
  -manifest ../tmp/plasic-climate/artifact-manifest.json

# 4. Downscale the coarse GCM grid onto the erosion domain's high-resolution
# surface (continents only, smooth blend to the GCM across the shoreline).
go run ./cmd/weather downscale -world ../tmp/worlds/seed-1
```

All four commands also accept `-world DIR` with a world directory (format in
[`docs/world-directory.md`](../docs/world-directory.md)). `surface` defaults its
input to the directory's `erosion-world` then `base` role and its output to
`DIR/climate/surface`; `run` defaults `-data-dir` and `-monthly-dir` to
`DIR/climate/surface` and `DIR/climate/monthly`; `attach` defaults its input to
`erosion-world` then `base` and `-monthly` to `DIR/climate/monthly`; `downscale`
defaults `-climate`, `-domain`, and `-out` to `DIR/climate/grid`,
`DIR/erosion/domain`, and `DIR/climate/downscaled`. `run` and `attach` write the
portable native grid as the `climate-grid` role (`DIR/climate/grid/climate.json`
plus `lat.f64`, `lon.f64`, `tas_monthly.f64`, `pr_monthly.f64`,
`ua_lowest_monthly.f64`, `va_lowest_monthly.f64`); simulation and the viewer
read it directly without a `climate-world` file. `attach -world` writes only
`climate-grid` by default; pass `-write-world` to also write the sample-grid
`climate/world.yaee` as the `climate-world` role (it defaults the input to
`erosion-world` then `base`). `downscale` writes the `climate-downscaled` role
(`DIR/climate/downscaled/climate.json` plus `tas_monthly.f64`,
`pr_monthly.f64`, `runoff.f64`), indexed by the erosion-domain node order.
The formats are in [`docs/world-directory.md`](../docs/world-directory.md)
sections 8 and 9.

```sh
cd weather
go run ./cmd/weather attach -world ../tmp/worlds/seed-1 -monthly ../tmp/plasic-climate/monthly
```

If `mpirun` is not on `PATH`, pass `-mpirun /usr/lib64/openmpi/bin/mpirun`
(Fedora) or `/usr/bin/mpirun` (Arch). On Fedora, also put
`/usr/lib64/openmpi/bin` on `PATH` so `mpirun` can find `prterun`.

## Clean pipeline example

[`example/pipeline.sh`](example/pipeline.sh) runs the full two-stage pipeline:

1. pre-erosion surface from a pre-erosion world (`-height-attribute baked_elevation`);
2. slab-ocean PlaSiC pre-run (cheap; no 16-level deep ocean);
3. attach the slab climate to the pre-erosion world;
4. erode using that PlaSiC `runoff` (`erode -runoff-attribute runoff`);
5. eroded surface from the eroded world, with `surface_temperature` and
   `sea_ice_cover` seeded from the slab run’s final year;
6. cold-start 3-D-ocean PlaSiC run on the eroded surface;
7. attach the final climate to the eroded world.

After the final attach, `weather downscale -world "$WORLD"` maps the GCM climate
onto the erosion domain (the script does not run it).

Run from the repository root:

```sh
PATH=/usr/lib64/openmpi/bin:$PATH \
PLASIC_ROOT=/path/to/PlaSiC \
./weather/example/pipeline.sh
```

The script defaults to a one-simulated-year demo in each PlaSiC stage and five
erosion steps; override with `SLAB_YEARS`, `FINAL_YEARS`, `EROSION_STEPS`,
`WORK`, `WORLD`, `HEIGHT_PRE`, `HEIGHT_ERODED`, `PLASIC_SLAB`, `PLASIC_3D`,
`MPIRUN`, and `RANKS`. The script does not try to reuse a warm start across a
changed surface: PlaSiC’s warm start ignores `--data-dir` and restores orography
and land mask from the restart, and a restart cannot change resolution.

## Downscaling

`weather downscale` evaluates the climate grid at the nodes of the erosion
domain, not at the base world's samples. It reads the final-year grid
(`tas`, `pr`, and lowest-level `ua`/`va`) and the domain artifact, and writes a
`climate-downscaled` artifact with monthly near-surface temperature,
precipitation, and annual runoff per domain node. The manifest entry lists
`climate-grid` and `erosion-domain` in `inputs`.

Flags (all except the directory defaults have defaults):

| Flag | Default | Meaning |
|---|---|---|
| `-climate` | `<world>/climate/grid` | climate-grid directory |
| `-domain` | `<world>/erosion/domain` | erosion-domain artifact directory |
| `-out` | `<world>/climate/downscaled` | output climate-downscaled directory |
| `-world` | empty | world directory to read defaults from and register the role into |
| `-height-attribute` | `elevation` | domain field used as the fine surface: `elevation` or `initial_elevation` |
| `-lapse-rate` | `6.5` | temperature fall with height, K/km |
| `-blend-km` | `50` | smooth land-to-ocean blend width inland from the shoreline, km; 0 keeps a sharp land mask |
| `-orographic-gain` | `5` | multiplier on terrain slope along the lowest-level wind for the precipitation factor |

The land correction is zero on ocean nodes (`height <= 0`) and rises with a
smoothstep from 0 at the shoreline to 1 at `-blend-km` inland. Temperature adds
`lapse_rate * (coarse_height_km - fine_height_km)`, where the coarse height is
the bilinearly interpolated area-weighted mean fine elevation of each GCM cell.
Precipitation multiplies by `exp(log_factor)`, where `log_factor` is
`orographic_gain` times the terrain slope along the lowest-level wind (clamped
to [-2, 2]). Both corrections are continuous across GCM cell boundaries.
`global_mean_pr` and `land_mean_pr` are the area-weighted means of the
downscaled field over all nodes and over land nodes, and `runoff` is annual
precipitation divided by the land mean, so its land mean is 1.

`erode -world` uses the downscaled `runoff` when its node count and positions
hash match the domain it built, falling back to `climate-grid` otherwise;
`simulation` and `planet-viewer` prefer `climate-downscaled` over
`climate-grid`. The artifact and algorithm are specified in
[`docs/world-directory.md`](../docs/world-directory.md) section 9.

## Surface inputs

`weather surface` writes the eight fields PlaSiC reads under:

```text
<out>/T21/N032_surf_orography.nc
<out>/T21/N032_surf_land_sea_mask.nc
<out>/T21/N032_surf_surface_temperature.nc
<out>/T21/N032_surf_sea_ice_cover.nc
<out>/T21/N032_surf_roughness_length.nc
<out>/T21/N032_surf_background_albedo.nc
<out>/T21/N032_surf_glacier_fraction.nc
<out>/T21/N032_surf_soil_water_capacity.nc
```

For T31/T42/T85/T170 the directory and filename latitude count follow PlaSiC:
T31 `T31/N048`, T42 `T42/N064`, T85 `T85/N128`, T170 `T170/N256`.

The elevation attribute defaults to `eroded_elevation` (km). Gridding averages the
256 nearest yaee samples with a Gaussian scale of 180 km:

- `orography`: `max(elevation_km, 0) * 1000 * 9.80665` m² s⁻² (geopotential).
  Ocean bathymetry is not passed through; ocean surface is zero.
- `land_sea_mask`: fraction of the weighted samples with elevation > 0.
  PlaSiC thresholds at > 0.5.
- Initial guesses for the remaining fields: zonal `surface_temperature`
  `300 - 45*sin²(lat)` K repeated for all months, `sea_ice_cover` 0,
  `roughness_length` 0.2 m, `background_albedo` 0.2, `glacier_fraction` 0,
  `soil_water_capacity` 0.25 m.

## Attached attributes

`weather attach` reads the final complete calendar year (12 monthly records,
January to December) of all 29 PlaSiC monthly files; trailing partial months are
ignored (120-month output for a 10-year run, or 864 months of a 72-year run).
It writes 27 monthly fields (the 22 single-level variables plus the lowest
atmospheric level, sigma 0.9833, of `ua`, `va`, `ta`, `hus`, `cl`):

- `<name>_monthly` (12 components, January to December) for single-level
  variables;
- `<name>_lowest_monthly` (12 components) for the five 3-D atmospheric
  variables;
- `<name>_annual` or `<name>_lowest_annual` (single component) for the annual
  mean of each;
- compatibility fields:
  - `temperature_c`, °C: `tas_annual - 273.15`
  - `precipitation_mm_per_year`, mm/year: `pr_annual * 86400 * 360`
  - `precipitation`, dimensionless: `pr_annual / global mean of pr_annual`
  - `runoff`, dimensionless: `pr_annual / mean of pr_annual over the -land-attribute > 0`
    (default `eroded_elevation`; land mean 1)

PlaSiC’s land/ocean-masked fields (`tos`, `siconc`, `sithick`, `mlotst`,
`mrso`) are NaN where the mask applies. Existing attributes of the input world
are preserved except names replaced by the new climate attributes.

## Limits

- PlaSiC hard-codes Earth constants (radius 6,371,220 m, gravity 9.80665 m/s²,
  solar constant 1365 W/m², obliquity 23.695250°, eccentricity 0.017465), so a
  strongly non-Earth planet needs PlaSiC source changes.
- PlaSiC NetCDF output is monthly means only. Full 3-D levels remain in the raw
  PlaSiC monthly files; this module attaches the 22 single-level fields and the
  lowest atmospheric level of the 5 three-dimensional atmospheric fields.
- Downscaling is diagnostic, not a regional climate model: it applies a
  lapse-rate temperature correction and a wind-driven orographic precipitation
  adjustment to the GCM fields. It does not solve new atmospheric dynamics. A
  later regional climate model can replace the algorithm behind the same
  `climate-downscaled` artifact.
- `albedo` is present in PlaSiC's monthly output but is not part of
  `climate-grid` or `climate-downscaled` yet.
- Exact bytes can differ across CPU architectures, compilers, FFT libraries, and
  MPI decompositions; the same machine and build are deterministic.
