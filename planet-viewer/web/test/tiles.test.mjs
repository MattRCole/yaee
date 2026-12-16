// Regression tests for tile refinement and mesh-cache churn.
// Run with: node --test web/test/
import test from "node:test";
import assert from "node:assert/strict";
import { TileManager } from "../js/tiles.js";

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

test("invalidate drops every mesh and the tiles are fetched again", async () => {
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
  assert.equal(counters.deleted, loaded, "invalidate did not delete every mesh");
  for (let frame = 0; frame < 40; frame++) {
    manager.update(orbit);
    await tick();
  }
  assert.ok(counters.meshes > loaded, "the tiles were not fetched again");
});
