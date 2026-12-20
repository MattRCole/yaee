# planet-viewer plan

Where the viewer goes. `README.md` says how to run it; `PROTOCOL.md` is the
contract between the front end and the back end.

## Status

Built:

- The Go tile server over a packed feature-engine artifact: binary `PTIL`
  tiles at any level and density, `/meta`, `/facts`, `GET`/`PUT /stack`, and
  static serving of the front end.
- The ES-module WebGL2 front end: orbit and local camera modes, band-limited
  tile streaming, the layer tuner, a per-layer feature colour mask, a
  crust/plate/elevation base-colour switch, a zoom-aware distance bar, relief
  exaggeration, a colour fade, and the fact window.
- URL view state: the camera mode and pose, the colour and relief sliders, the
  base colour, and the selected feature layer are written to the query string
  with `history.replaceState`, so a refresh or a shared link restores them.
  `?mock` and `?n` keep their meaning; the tuned stack stays on the server at
  `/stack`.
- Node tests for the pure parts of the front end and Go tests for the server.
- Facts are extracted lazily, one layer at a time, on the first `/facts` query
  that layer can affect; startup is instant and logs its phases.
- The tuner's per-layer controls built from the registry: weight, mode,
  amplitude, and one slider per declared param, with `GET /layers` serving the
  metadata; plus preset export and import as the JSON `fengine` reads.
  Replaced features are pruned from the server's cache.

## Approach

- The protocol is the contract. Both sides implement `PROTOCOL.md` exactly,
  and a change starts there.
- Binary tiles: float32 final heights plus one uint8 mask per vertex, little
  endian, no JSON in the hot path.
- No build step for the front end: plain ES modules, which the server serves.
- Pure logic lives in modules node can test (`tiles.js`, `stack.js`,
  `scale.js`, `facts.js`, `urlstate.js`); WebGL and DOM stay thin.
- One artifact is loaded once: the world, its `Env`, and the stack are shared
  by every request, and a tile is cheap because one query is microseconds.
- Feature colour is one selected layer at a time, mixed in the shader; the
  per-layer weights belong to the tuner.

## Next

- A per-layer colour map (several layers at once) if one at a time is not
  enough.
- Refresh facts after a stack change instead of keeping the packed stack's.
- Presets: a named library the tuner can load, beyond exporting and importing
  one file.
- Embed the artifact in the server binary, as `fengine` does with the
  `fengine_embedded` tag, instead of always reading `-in`.
- Document the tile format for other clients and stabilise the package API.

## Startup performance (2026-12-18)

Startup is dominated by building the layer stack, not by facts or file
loading: decode 1.7 s, world parse 0.2 s, point-location index 0.5 s.

Fixed after profiling:

- kd-tree searches descend the nearer child first: 72 to 91 times faster on
  nearest and k-nearest queries, and the kNN graph went from 198 s to 3.7 s.
- The plate-boundary nearest-segment search had an invalid pruning bound and
  returned a non-nearest segment for about 4% of points. The bound now uses
  the segment's half length, relative plate speeds are precomputed once per
  edge, and a full pass over every sample is 2.2 s.
- Per-layer programs share the stack's feature instances instead of
  constructing each layer a second time, they are built lazily for facts, and
  a masked tile no longer rebuilds its feature.

Still open: parallel layer construction, and baking the shared contexts at
pack time.

## Open questions

- Does the server embed the artifact, or always read it from a path?
- Do presets live in the artifact, a separate JSON file, or the server?
- Is the tuner's stack saved anywhere across restarts?
