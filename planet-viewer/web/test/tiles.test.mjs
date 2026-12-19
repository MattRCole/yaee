// Regression tests for tile refinement and mesh-cache churn.
// Run with: node --test web/test/
import test from "node:test";
import assert from "node:assert/strict";
import { TileManager, parseTileBuffer } from "../js/tiles.js";

// stubGL stands in for WebGL2 and counts VAOs, one per loaded tile, and the
// VAOs deleted.
function stubGL() {
  const counters = { meshes: 0, deleted: 0 };
  const gl = {
    ARRAY_BUFFER: 1, ELEMENT_ARRAY_BUFFER: 2, STATIC_DRAW: 3, FLOAT: 4,
    createVertexArray() { counters.meshes++; return {}; },
    bindVertexArray() {},
    createBuffer() { return {}; },
    bindBuffer() {},
    bufferData() {},
    getAttribLocation() { return -1; },
    enableVertexAttribArray() {},
    vertexAttribPointer() {},
    deleteVertexArray() { counters.deleted++; },
    deleteBuffer() {}
  };
  return { gl, counters };
}

const meta = { radius_km: 6370, max_level: 9, default_n: 64, max_n: 256 };

// run drives a mock viewer for a number of frames and returns the running
// mesh count after each.
async function run({ n, frames, maxCachedMeshes, view, level = meta.max_level }) {
  const { gl, counters } = stubGL();
  const manager = new TileManager(gl, {}, {
    meta: { ...meta, max_level: level }, mock: true, n, maxCachedMeshes
  });
  const created = [];
  for (let frame = 0; frame < frames; frame++) {
    manager.update(view);
    await new Promise(resolve => setTimeout(resolve, 0));
    created.push(counters.meshes);
  }
  return created;
}

const orbit = { eye: [0, 0, 2.2], focusUnit: [0, 0, 1], localBlend: 0, viewportHeight: 900 };
const local = { eye: [0, 0, 1.02], focusUnit: [0, 0, 1], localBlend: 1, viewportHeight: 900 };

test("the orbit view settles at n=64", async () => {
  const created = await run({ n: 64, frames: 60, maxCachedMeshes: 400, view: orbit });
  assert.equal(created.at(-1), created.at(-11), "meshes were still being created after settling");
});

test("the orbit view settles at n=128", async () => {
  const created = await run({ n: 128, frames: 60, maxCachedMeshes: 400, view: orbit });
  assert.equal(created.at(-1), created.at(-11), "meshes were still being created after settling");
});

test("a tight mesh cache does not churn the local view", async () => {
  // Level 5 keeps the test fast; the churn is in the split/evict loop, not the depth.
  const created = await run({ n: 64, frames: 60, maxCachedMeshes: 6, view: local, level: 5 });
  assert.equal(created.at(-1), created.at(-11), "tiles were reloaded in a loop");
});

// tileBuffer builds a minimal PTIL payload with the given version, mask,
// crust and plate values.
function tileBuffer(version, n, mask, crust = 0, plate = 0) {
  const count = (n + 1) * (n + 1);
  const length = 36 + 4 * count +
    (version >= 2 ? count : 0) +
    (version >= 3 ? count + 2 * count : 0);
  const buffer = new ArrayBuffer(length);
  const view = new DataView(buffer);
  [..."PTIL"].forEach((ch, i) => view.setUint8(i, ch.charCodeAt(0)));
  view.setUint16(4, version, true);
  view.setUint16(6, 1, true);
  view.setUint32(8, 0, true);
  view.setUint32(12, 0, true);
  view.setUint32(16, n, true);
  [[20, -90], [24, -180], [28, 90], [32, 180]].forEach(
    ([offset, value]) => view.setFloat32(offset, value, true)
  );
  if (version >= 2 && mask !== undefined) {
    new Uint8Array(buffer, 36 + 4 * count, count).fill(mask);
  }
  if (version >= 3) {
    new Uint8Array(buffer, 36 + 5 * count, count).fill(crust);
    const plates = new Uint16Array(buffer, 36 + 6 * count, count);
    for (let i = 0; i < count; i++) plates[i] = plate + i;
  }
  return buffer;
}

test("parseTileBuffer reads the version 2 feature mask", () => {
  const tile = parseTileBuffer(tileBuffer(2, 2, 7));
  assert.equal(tile.mask.length, 9);
  assert.equal(tile.mask[0], 7);
});

test("parseTileBuffer reads the version 3 crust and plate blocks", () => {
  const tile = parseTileBuffer(tileBuffer(3, 2, 7, 1, 5));
  assert.equal(tile.crust.length, 9);
  assert.equal(tile.crust[0], 1);
  assert.equal(tile.plate.length, 9);
  assert.equal(tile.plate[0], 5);
  assert.equal(tile.plate[1], 6);
});

test("a version 2 tile has no crust or plate blocks", () => {
  const tile = parseTileBuffer(tileBuffer(2, 2, 7));
  assert.equal(tile.crust, null);
  assert.equal(tile.plate, null);
});

test("a version 1 tile has no feature mask", () => {
  assert.equal(parseTileBuffer(tileBuffer(1, 2)).mask, null);
});

test("a truncated tile is rejected", () => {
  const full = tileBuffer(3, 2, 7);
  assert.throws(() => parseTileBuffer(full.slice(0, full.byteLength - 1)), /truncated/);
});

test("invalidate keeps the old meshes until the tiles are fetched again", async () => {
  const { gl, counters } = stubGL();
  const manager = new TileManager(gl, {}, { meta, mock: true, n: 64, maxCachedMeshes: 400 });
  const tick = () => new Promise(resolve => setTimeout(resolve, 0));
  for (let frame = 0; frame < 40; frame++) {
    manager.update(orbit);
    await tick();
  }
  const loaded = counters.meshes;
  assert.ok(loaded > 0, "nothing was loaded before invalidating");
  manager.invalidate();
  assert.equal(counters.deleted, 0, "invalidate deleted a mesh instead of keeping it stale");
  assert.ok(manager.busy(), "a refresh in progress should be busy");
  for (let frame = 0; frame < 40; frame++) {
    manager.update(orbit);
    await tick();
  }
  assert.ok(counters.meshes > loaded, "the tiles were not fetched again");
  assert.ok(counters.deleted > 0, "the stale meshes were never replaced");
});
