# planet-viewer

A browser viewer for a yaee world, with a Go server that generates mesh tiles
on demand.

| Path | Purpose |
|------|---------|
| `web/` | The front end: HTML, CSS, and ES modules, served statically, no build step. |
| `server/` | The back end: a Go module that loads a packed artifact (a yaee world plus a feature-engine stack) or a plain yaee datafile, answers tile requests, and serves `web/`. |
| `PROTOCOL.md` | The tile scheme and binary format both sides implement. |
| `SURFACE.md` | The specification of the derived Surface (land cover) base colour, the classifier, and the `/surface` response. |

## Run

    cd server
    go run . -in ../../tmp/artifact.yaee -addr :8080

then open http://localhost:8080/.

A plain yaee datafile works too, and `-height` picks which float64
attribute is drawn as height, such as an erosion module's
`eroded_elevation`:

    go run . -in ../../tmp/eroded.yaee -height eroded_elevation -addr :8080

A world directory (`docs/world-directory.md`) is also accepted: the server
reads its `climate-world`, then `erosion-world`, then `base` role, and reads the
`feature-stack` role when present. If the directory has a native
`erosion-domain` role, its fields are evaluated directly at tile query points
and `-height` defaults to `eroded_elevation`. The dense domain (land, shoreline,
and the coastal buffer) blends smoothly into the pre-erosion `elevation` at the
sparse ocean edge, and features already included in the erosion domain are not
applied a second time. If it has a `climate-downscaled` role, the Surface view
samples its monthly climate fields directly from the erosion-domain nodes at
every tile vertex (and the same fields are applied in memory to the world);
otherwise a `climate-grid` role supplies the native monthly climate grid, whose
monthly fields are applied to the world and sampled from its samples:

    go run . -in ../../tmp/worlds/seed-1 -addr :8080

## Surface view

When the world has GCM climate attached (preferred `tas_monthly` and
`pr_monthly`, or the annual fallback `temperature_c` and
`precipitation_mm_per_year`), **Color by → Surface (land cover)** draws a
composite land-cover colour: climate-driven biomes, ocean depth, lakes from
`lake_depth` when present, and rivers from `drainage_area` when present. For a
world directory with a matching `climate-downscaled` role, each tile vertex
samples the monthly climate directly from that artifact on the erosion domain
rather than from the world samples. The viewer fetches
`GET /surface/{z}/{x}/{y}` alongside each tile and keeps `/tile` at format
version 3. The classifier, palette, thresholds, and response layout are
specified in [SURFACE.md](SURFACE.md).

A climate-attached eroded world works, for example:

    cd server
    go run . -in ../../tmp/tune25-baked-eroded-best-73y.yaee -height eroded_elevation -addr :8080

A world without climate has no Surface option in the viewer; the elevation,
crust, and plate views still work.

## Test

    node --test web/test/

    cd server && go vet ./... && go test ./...
