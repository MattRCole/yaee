# planet-viewer

A browser viewer for a yaee world, with a Go server that generates mesh tiles
on demand.

| Path | Purpose |
|------|---------|
| `web/` | The front end: HTML, CSS, and ES modules, served statically, no build step. |
| `server/` | The back end: a Go module that loads a packed artifact (a yaee world plus a feature-engine stack), answers tile requests, and serves `web/`. |
| `PROTOCOL.md` | The tile scheme and binary format both sides implement. |

## Run

    cd server
    go run . -in ../../tmp/artifact.yaee -addr :8080

then open http://localhost:8080/.

## Test

    node --test web/test/

    cd server && go vet ./... && go test ./...
