# erosion

A downstream module of [yaee](../README.md) that reads a generated world,
routes water over its samples, erodes the land, and writes the result back as a
yaee datafile with added attributes.

It is a separate Go module: `github.com/mattrcole/yaee/erosion`. The generator
does not import it, and it does not change the generator's output. The
attributes it adds are new names in `ATTR`; a reader that does not know them
skips them, and every attribute yaee wrote is unchanged.

[PLAN.md](PLAN.md) says what is built, what comes next, and what the parameters do to a real world.

## Use

```sh
cd erosion
go run ./cmd/erode -in ../tmp/world.yaee -out ../tmp/eroded.yaee -steps 100
```

`erode` reads the world, runs the stream-power step, and writes a new datafile
that adds:

| Attribute | Type | Unit | Meaning |
|---|---|---|---|
| `eroded_elevation` | float64 | km | The elevation after erosion; equal to `elevation` under the sea |
| `filled_elevation` | float64 | km | The elevation with depressions filled by the priority flood |
| `lake_depth` | float64 | km | Depth below the spill elevation, `max(0, filled_elevation − eroded_elevation)`; 0 outside a depression |
| `drainage_area` | float64 | km² | Upstream area at the end of the run; 0 under the sea |
| `receiver` | int32 | none | The sample each sample drains to, or −1 under the sea |
| `soil_depth` | float64 | km | Soil depth at the end; written only when a soil process runs |
| `temperature_c` | float64 | °C | Mean surface temperature; written when `-climate` runs |
| `precipitation` | float64 | relative | Relative annual precipitation; written when `-climate` runs |
| `runoff` | float64 | relative | Precipitation over its land mean, the erosion multiplier; written when `-climate` runs |
| `rain_shadow` | float64 | none | Share of moisture lost to descending air upwind, 0 to 1; written when `-climate` runs |
| `sediment_depth` | float64 | km | Deposited sediment thickness; written when `-transport-length` is above 0 |
| `fluvial_erosion_km` | float64 | km | Cumulative lowering by stream power |
| `hillslope_change_km` | float64 | km | Cumulative surface change by hillslope diffusion |
| `soil_change_km` | float64 | km | Cumulative surface change by soil transport; written when a soil process runs |
| `erosion_power` | float64 | km^(2m)·My | Accumulated `A^m·S·dt`; divide an erosion amount by it for an effective erodibility |

`go run ./cmd/erode -h` lists every flag and its default. `-diffusion` adds
linear hillslope diffusion (km²/My); `-soil-diffusion`, `-soil-decay-depth`, and
`-soil-production` add depth-dependent soil transport and production;
`-rock-igneous`, `-rock-metamorphic`, and `-rock-sedimentary` scale the
stream-power erodibility by rock type; `-runoff-attribute` names a per-sample
float64 field that multiplies drainage area to give discharge; `-climate`
computes the analytic climate, writes `temperature_c`, `precipitation`,
`runoff`, and `rain_shadow`, and uses that runoff; `-uplift-attribute` names a
per-sample uplift field (km/My), scaled by `-uplift-scale`, used instead of the
uniform `-uplift`; `-height-attribute` names the per-sample float64 field to
erode instead of `elevation`, such as a feature bake. Their defaults leave
diffusion, soil, rock differences, runoff, and uplift uniform or off.

To look at the eroded surface, render the output attribute from the repository
root:

```sh
go run ./cmd/yaee render -in tmp/eroded.yaee -attribute eroded_elevation -out tmp/eroded.png
```

## Development

From this directory:

```sh
go vet ./...
go test ./...
```
