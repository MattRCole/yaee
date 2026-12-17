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
- Presets: named stacks the tuner can load.
- Embed the artifact in the server binary, as `fengine` does with the
  `fengine_embedded` tag, instead of always reading `-in`.
- Document the tile format for other clients and stabilise the package API.

## Open questions

- Does the server embed the artifact, or always read it from a path?
- Do presets live in the artifact, a separate JSON file, or the server?
- Is the tuner's stack saved anywhere across restarts?
