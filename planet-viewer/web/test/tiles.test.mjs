// Regression tests for tile refinement and mesh-cache churn.
// Run with: node --test web/test/
import test from "node:test";
import assert from "node:assert/strict";
import {
  TileManager, canRefreshMask, fetchMask, fetchTile,
  parseMaskBuffer, parseTileBuffer
} from "../js/tiles.js";

// stubGL stands in for WebGL2 and counts VAOs, one per loaded tile, the VAOs
// deleted, and the mask uploads (bufferData with DYNAMIC_DRAW).
function stubGL() {
  const counters = { meshes: 0, deleted: 0, masks: [] };
  const gl = {
    ARRAY_BUFFER: 1, ELEMENT_ARRAY_BUFFER: 2, STATIC_DRAW: 3, DYNAMIC_DRAW: 4, FLOAT: 5,
    createVertexArray() { counters.meshes++; return {}; },
    bindVertexArray() {},
    createBuffer() { return {}; },
    bindBuffer() {},
    bufferData(target, data, usage) {
      if (usage === gl.DYNAMIC_DRAW) counters.masks.push(new Uint8Array(data));
    },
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

// maskBuffer builds a minimal PMKS payload: the header for tile (z, x, y) at
// n cells per side, then the mask bytes all set to fill.
function maskBuffer(n, fill, { z = 1, x = 0, y = 0, version = 1, magic = "PMKS" } = {}) {
  const count = (n + 1) * (n + 1);
  const buffer = new ArrayBuffer(36 + count);
  const view = new DataView(buffer);
  [...magic].forEach((ch, i) => view.setUint8(i, ch.charCodeAt(0)));
  view.setUint16(4, version, true);
  view.setUint16(6, z, true);
  view.setUint32(8, x, true);
  view.setUint32(12, y, true);
  view.setUint32(16, n, true);
  [[20, -90], [24, -180], [28, 90], [32, 180]].forEach(
    ([offset, value]) => view.setFloat32(offset, value, true)
  );
  new Uint8Array(buffer, 36, count).fill(fill);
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

test("parseMaskBuffer reads the mask header and bytes", () => {
  const mask = parseMaskBuffer(maskBuffer(2, 9, { z: 3, x: 5, y: 1 }));
  assert.equal(mask.z, 3);
  assert.equal(mask.x, 5);
  assert.equal(mask.y, 1);
  assert.equal(mask.n, 2);
  assert.deepEqual([mask.lat0, mask.lon0, mask.lat1, mask.lon1], [-90, -180, 90, 180]);
  assert.equal(mask.mask.length, 9);
  assert.equal(mask.mask[0], 9);
});

test("a truncated mask is rejected", () => {
  const full = maskBuffer(2, 9);
  assert.throws(() => parseMaskBuffer(full.slice(0, full.byteLength - 1)), /truncated/);
});

test("a mask with the wrong magic is rejected", () => {
  assert.throws(() => parseMaskBuffer(maskBuffer(2, 9, { magic: "PTIL" })), /magic/);
});

test("a mask with an unsupported version is rejected", () => {
  assert.throws(() => parseMaskBuffer(maskBuffer(2, 9, { version: 2 })), /version/);
});

test("only a stale tile with a mask buffer refreshes just the mask", () => {
  const mesh = { maskBuffer: {} };
  const refresh = { mock: false, layer: "ore_system" };
  assert.equal(canRefreshMask({ stale: true, mesh }, refresh), true);
  assert.equal(canRefreshMask({ stale: false, mesh }, refresh), false, "a fresh tile is not refetched");
  assert.equal(canRefreshMask({ stale: true, mesh: null }, refresh), false, "no mesh, no in-place update");
  assert.equal(
    canRefreshMask({ stale: true, mesh: { maskBuffer: null } }, refresh), false,
    "a tile without a mask buffer needs the whole tile"
  );
  assert.equal(
    canRefreshMask({ stale: true, mesh }, { mock: true, layer: "ore_system" }), false,
    "mock mode has no mask endpoint"
  );
  assert.equal(
    canRefreshMask({ stale: true, mesh }, { mock: false, layer: "" }), false,
    "the mask endpoint requires a layer"
  );
});

test("field requests include component; layer requests omit it", async () => {
  const urls = [];
  const realFetch = globalThis.fetch;
  globalThis.fetch = async url => {
    urls.push(String(url));
    const path = String(url).split("?")[0];
    const body = path.startsWith("/mask/") ? maskBuffer(1, 5) : tileBuffer(2, 1, 5);
    return { ok: true, arrayBuffer: async () => body };
  };
  try {
    await fetchMask("/mask", 1, 0, 0, 1, "", "", 0, "tas_monthly", 3);
    await fetchMask("/mask", 1, 0, 0, 1, "", "", 0, "tas_monthly");
    await fetchMask("/mask", 1, 0, 0, 1, "ore_system");
    await fetchTile("/tile", 1, 0, 0, 1, "", "", 0, "tas_monthly", 6);
    await fetchTile("/tile", 1, 0, 0, 1, "", "", 0, "elevation", 0);
    await fetchTile("/tile", 1, 0, 0, 1, "ore_system");
  } finally {
    globalThis.fetch = realFetch;
  }
  const params = urls.map(url => new URL(url, "http://example.test").searchParams);
  assert.equal(params[0].get("field"), "tas_monthly");
  assert.equal(params[0].get("component"), "3");
  assert.equal(params[0].get("layer"), null);
  assert.equal(params[1].get("field"), "tas_monthly");
  assert.equal(params[1].get("component"), "0");
  assert.equal(params[2].get("layer"), "ore_system");
  assert.equal(params[2].get("field"), null);
  assert.equal(params[2].get("component"), null);
  assert.equal(params[3].get("field"), "tas_monthly");
  assert.equal(params[3].get("component"), "6");
  assert.equal(params[4].get("field"), "elevation");
  assert.equal(params[4].get("component"), "0");
  assert.equal(params[5].get("layer"), "ore_system");
  assert.equal(params[5].get("component"), null);
});

test("setField resets the component and setComponent invalidates on change", () => {
  const { gl } = stubGL();
  const manager = new TileManager(gl, {}, { meta, mock: true, n: 4 });
  assert.equal(manager.component, 0);
  manager.setField("tas_monthly");
  manager.setComponent(7);
  assert.equal(manager.component, 7);
  manager.setField("tas_monthly");
  assert.equal(manager.component, 0);
  manager.setComponent(4);
  const generation = manager.generation;
  manager.setComponent(4);
  assert.equal(manager.generation, generation, "setting the same component must not invalidate");
  manager.setComponent(5);
  assert.equal(manager.generation, generation + 1);
  manager.setField("ps");
  assert.equal(manager.component, 0);
  assert.equal(manager.field, "ps");
});

test("changing the month refreshes only the mask", async () => {
  const { gl, counters } = stubGL();
  const requests = [];
  const realFetch = globalThis.fetch;
  globalThis.fetch = async url => {
    const text = String(url);
    requests.push(text);
    const [path, query] = text.split("?");
    const params = new URLSearchParams(query);
    const n = Number(params.get("n"));
    const [z, x, y] = path.split("/").slice(2).map(Number);
    const body = path.startsWith("/mask/")
      ? maskBuffer(n, 9, { z, x, y })
      : tileBuffer(2, n, 7);
    return { ok: true, arrayBuffer: async () => body };
  };
  const tick = () => new Promise(resolve => setTimeout(resolve, 0));
  try {
    const manager = new TileManager(gl, {}, {
      meta: { ...meta, max_level: 3 }, mock: false, n: 4, maxCachedMeshes: 400,
      field: "tas_monthly"
    });
    for (let frame = 0; frame < 50; frame++) {
      manager.update(orbit);
      await tick();
    }
    const loaded = counters.meshes;
    const tilesBefore = requests.filter(url => url.includes("/tile/")).length;
    assert.ok(tilesBefore > 0, "no initial tiles were requested");
    assert.ok(
      requests.every(url => !url.includes("/mask/")),
      "initial load should fetch full tiles"
    );
    const before = requests.length;
    manager.setComponent(6);
    for (let frame = 0; frame < 50; frame++) {
      manager.update(orbit);
      await tick();
    }
    const after = requests.slice(before);
    assert.ok(after.length > 0, "no requests after changing month");
    assert.ok(after.every(url => url.includes("/mask/")), "month change refetched a full tile");
    assert.ok(
      after.every(url => new URLSearchParams(url.split("?")[1]).get("component") === "6"),
      "mask request did not carry the new component"
    );
    assert.equal(counters.meshes, loaded, "changing month created a mesh");
    assert.equal(counters.deleted, 0, "changing month deleted a mesh");
    assert.ok(!manager.busy(), "the refresh never finished");
  } finally {
    globalThis.fetch = realFetch;
  }
});

test("a colour change updates the mask buffer instead of the mesh", async () => {
  const { gl, counters } = stubGL();
  const requests = [];
  const realFetch = globalThis.fetch;
  globalThis.fetch = async url => {
    const [path, query] = String(url).split("?");
    requests.push(path);
    const params = new URLSearchParams(query);
    const n = Number(params.get("n"));
    const [z, x, y] = path.split("/").slice(2).map(Number);
    const body = path.startsWith("/mask/")
      ? maskBuffer(n, 9, { z, x, y })
      : tileBuffer(2, n, 7);
    return { ok: true, arrayBuffer: async () => body };
  };
  const tick = () => new Promise(resolve => setTimeout(resolve, 0));
  try {
    const manager = new TileManager(gl, {}, {
      meta: { ...meta, max_level: 3 }, mock: false, n: 4, maxCachedMeshes: 400
    });
    for (let frame = 0; frame < 50; frame++) {
      manager.update(orbit);
      await tick();
    }
    const loaded = counters.meshes;
    assert.ok(loaded > 0, "nothing was loaded before the colour change");
    manager.setLayer("ore_system");
    for (let frame = 0; frame < 50; frame++) {
      manager.update(orbit);
      await tick();
    }
    assert.ok(requests.some(path => path.startsWith("/mask/")), "no mask was requested");
    assert.equal(counters.meshes, loaded, "a mask refresh created a mesh");
    assert.equal(counters.deleted, 0, "a mask refresh deleted the old mesh");
    assert.ok(counters.masks.length > 0, "no mask was uploaded");
    assert.equal(counters.masks[0][0], 9);
    assert.ok(!manager.busy(), "the refresh never finished");
  } finally {
    globalThis.fetch = realFetch;
  }
});
