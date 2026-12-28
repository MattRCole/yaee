// Tests for the Surface base colour: PSRF decoding, per-tile buffers, shader
// wiring, caching, atlas rendering, and the /meta parsers.
import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import {
  parseSurfaceClasses, parseSurfaceOceanStops, parseSurfaceThresholds,
  parseSurfaceInputs, parseSurface, rgb255ToUnit
} from "../js/color.js";
import {
  createTileMesh, updateTileSurface
} from "../js/buffers.js";
import { VERTEX_SHADER, FRAGMENT_SHADER } from "../js/shaders.js";
import {
  TileManager, fetchSurface, parseSurfaceBuffer
} from "../js/tiles.js";
import {
  SURFACE_THRESHOLD_FIELDS, surfaceThresholdRows
} from "../js/atlas.js";

const SURFACE_META = {
  available: true,
  missing: [],
  summary: "Derived surface colour.",
  look_for: "Green wet and forest belts.",
  inputs: ["tas_monthly", "pr_monthly", "lake_depth", "drainage_area"],
  classes: [
    { name: "ocean", label: "Ocean", color: [26, 102, 148] },
    { name: "ice", label: "Ice", color: [236, 240, 245] },
    { name: "lake", label: "Lake", color: [43, 111, 165] },
    { name: "river", label: "River", color: [60, 137, 188] },
    { name: "tundra", label: "Tundra", color: [154, 150, 122] },
    { name: "alpine", label: "Alpine / bare rock", color: [148, 141, 130] },
    { name: "desert", label: "Desert", color: [214, 183, 121] },
    { name: "shrubland", label: "Shrubland", color: [181, 163, 106] },
    { name: "savanna", label: "Savanna", color: [171, 155, 76] },
    {
      name: "temperate_grassland",
      label: "Temperate grassland",
      color: [143, 160, 82]
    },
    { name: "boreal_forest", label: "Boreal forest", color: [45, 92, 62] },
    { name: "temperate_forest", label: "Temperate forest", color: [56, 120, 58] },
    { name: "tropical_forest", label: "Tropical forest", color: [27, 104, 46] }
  ],
  ocean_stops: [
    { height_km: -6, color: [6, 24, 64] },
    { height_km: -3, color: [13, 52, 105] },
    { height_km: 0, color: [26, 102, 148] }
  ],
  thresholds: {
    ice_max_warm_month_c: 0,
    tundra_max_warm_month_c: 10,
    alpine_min_elevation_km: 3.5,
    desert_max_aridity_index: 0.2,
    shrubland_max_aridity_index: 0.5,
    boreal_max_annual_temperature_c: 5,
    tropical_min_warm_month_c: 20,
    forest_min_aridity_index: 1.0,
    pet_coefficient_mm_per_c: 58.93
  },
  river_min_drainage_km2: 10000,
  lake_min_depth_km: 0.01
};

function surfaceBuffer(
  n, { z = 1, x = 0, y = 0, version = 1, magic = "PSRF", color = [10, 20, 30] } = {}
) {
  const count = (n + 1) * (n + 1);
  const buffer = new ArrayBuffer(36 + 3 * count);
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
  const rgb = new Uint8Array(buffer, 36, 3 * count);
  for (let i = 0; i < count; i++) {
    rgb[i * 3] = color[0];
    rgb[i * 3 + 1] = color[1];
    rgb[i * 3 + 2] = color[2];
  }
  return buffer;
}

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

function recordingGL() {
  const names = [];
  const uploads = [];
  let currentBuffer = null;
  const calls = { attributes: [], uploads, buffers: [] };
  const gl = {
    ARRAY_BUFFER: 1, ELEMENT_ARRAY_BUFFER: 2, STATIC_DRAW: 3, DYNAMIC_DRAW: 4,
    FLOAT: 5126, UNSIGNED_BYTE: 5121, UNSIGNED_SHORT: 5123,
    createVertexArray() { return {}; },
    bindVertexArray() {},
    createBuffer() { const buffer = { id: calls.buffers.length + 1 }; calls.buffers.push(buffer); return buffer; },
    bindBuffer(target, buffer) { currentBuffer = buffer; },
    bufferData(target, data, usage) {
      uploads.push({ buffer: currentBuffer, data, usage });
    },
    getAttribLocation(program, name) {
      let index = names.indexOf(name);
      if (index < 0) {
        index = names.length;
        names.push(name);
      }
      return index;
    },
    enableVertexAttribArray() {},
    vertexAttribPointer(location, size, type, normalized, stride, offset) {
      calls.attributes.push({ name: names[location], size, type, normalized, stride, offset });
    },
    deleteVertexArray() {},
    deleteBuffer() {}
  };
  return { gl, calls };
}

test("parseSurfaceBuffer reads the PSRF header and row-major RGB triples", () => {
  const n = 2;
  const buffer = surfaceBuffer(n, { z: 3, x: 4, y: 2 });
  const rgb = new Uint8Array(buffer, 36, 3 * (n + 1) * (n + 1));
  const expected = [
    [1, 2, 3], [4, 5, 6], [7, 8, 9],
    [10, 11, 12], [13, 14, 15], [16, 17, 18],
    [19, 20, 21], [22, 23, 24], [25, 26, 27]
  ];
  expected.flat().forEach((value, i) => { rgb[i] = value; });
  const surface = parseSurfaceBuffer(buffer);
  assert.equal(surface.z, 3);
  assert.equal(surface.x, 4);
  assert.equal(surface.y, 2);
  assert.equal(surface.n, n);
  assert.deepEqual(
    [surface.lat0, surface.lon0, surface.lat1, surface.lon1],
    [-90, -180, 90, 180]
  );
  assert.equal(surface.rgb.length, expected.length * 3);
  assert.deepEqual([...surface.rgb.slice(0, 3)], [1, 2, 3]);
  assert.deepEqual([...surface.rgb.slice(12, 15)], [13, 14, 15]);
  assert.deepEqual([...surface.rgb.slice(24, 27)], [25, 26, 27]);
});

test("parseSurfaceBuffer rejects bad magic, version, short headers, and truncation", () => {
  assert.throws(
    () => parseSurfaceBuffer(surfaceBuffer(1, { magic: "PMKS" })), /magic/
  );
  assert.throws(
    () => parseSurfaceBuffer(surfaceBuffer(1, { version: 2 })), /version/
  );
  assert.throws(
    () => parseSurfaceBuffer(new ArrayBuffer(12)), /shorter/
  );
  const full = surfaceBuffer(2);
  assert.throws(
    () => parseSurfaceBuffer(full.slice(0, full.byteLength - 1)), /truncated/
  );
});

test("fetchSurface requests /surface/z/x/y?n=n and decodes it", async () => {
  const urls = [];
  const realFetch = globalThis.fetch;
  globalThis.fetch = async url => {
    urls.push(String(url));
    return { ok: true, arrayBuffer: async () => surfaceBuffer(1, { z: 2, x: 3, y: 5 }) };
  };
  try {
    const surface = await fetchSurface("/surface", 2, 3, 5, 1);
    assert.equal(surface.z, 2);
    assert.equal(surface.x, 3);
    assert.equal(surface.y, 5);
  } finally {
    globalThis.fetch = realFetch;
  }
  assert.deepEqual(urls, ["/surface/2/3/5?n=1"]);
});

test("createTileMesh binds aSurface as normalized RGB and a presence flag", () => {
  const { gl, calls } = recordingGL();
  const program = {};
  const n = 1;
  const tile = {
    z: 1, x: 0, y: 0, n,
    lat0: -90, lon0: -180, lat1: 90, lon1: 180,
    heights: new Float32Array(4),
    surface: { rgb: new Uint8Array([10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120]) }
  };
  const mesh = createTileMesh(gl, program, tile);
  assert.equal(mesh.hasSurface, true);
  const surfaceAttribute = calls.attributes.find(attr => attr.name === "aSurface");
  assert.ok(surfaceAttribute, "aSurface was not bound");
  assert.equal(surfaceAttribute.size, 3);
  assert.equal(surfaceAttribute.type, gl.UNSIGNED_BYTE);
  assert.equal(surfaceAttribute.normalized, true);
  const presentAttribute = calls.attributes.find(
    attr => attr.name === "aSurfacePresent"
  );
  assert.ok(presentAttribute, "aSurfacePresent was not bound");
  assert.equal(presentAttribute.size, 1);
  assert.equal(presentAttribute.normalized, true);
  const surfaceUpload = calls.uploads.find(
    upload => upload.buffer === mesh.surfaceBuffer
  );
  assert.deepEqual([...surfaceUpload.data], [
    10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120
  ]);
  const presentUpload = calls.uploads.find(
    upload => upload.buffer === mesh.surfacePresentBuffer
  );
  assert.deepEqual([...presentUpload.data], [255, 255, 255, 255]);
});

test("a mesh without surface data binds a zero surface and zero presence", () => {
  const { gl, calls } = recordingGL();
  const tile = {
    z: 1, x: 0, y: 0, n: 1,
    lat0: -90, lon0: -180, lat1: 90, lon1: 180,
    heights: new Float32Array(4)
  };
  const mesh = createTileMesh(gl, {}, tile);
  assert.equal(mesh.hasSurface, false);
  const surfaceUpload = calls.uploads.find(
    upload => upload.buffer === mesh.surfaceBuffer
  );
  assert.deepEqual([...surfaceUpload.data], new Array(12).fill(0));
  const presentUpload = calls.uploads.find(
    upload => upload.buffer === mesh.surfacePresentBuffer
  );
  assert.deepEqual([...presentUpload.data], [0, 0, 0, 0]);
});

test("updateTileSurface uploads new RGB and presence without rebuilding the mesh", () => {
  const { gl, calls } = recordingGL();
  const tile = {
    z: 1, x: 0, y: 0, n: 1,
    lat0: -90, lon0: -180, lat1: 90, lon1: 180,
    heights: new Float32Array(4)
  };
  const mesh = createTileMesh(gl, {}, tile);
  assert.equal(mesh.hasSurface, false);
  const before = calls.uploads.length;
  updateTileSurface(gl, mesh, { rgb: new Uint8Array(12).fill(9) });
  assert.equal(mesh.hasSurface, true);
  const uploads = calls.uploads.slice(before);
  assert.deepEqual([...uploads[0].data], new Array(12).fill(9));
  assert.deepEqual([...uploads[1].data], [255, 255, 255, 255]);
  assert.throws(
    () => updateTileSurface(gl, mesh, { rgb: new Uint8Array(3) }),
    /bytes/
  );
});

test("shaders declare aSurface/vSurface and select surface at uBaseMode 3", () => {
  assert.match(VERTEX_SHADER, /in vec3 aSurface;/);
  assert.match(VERTEX_SHADER, /out vec3 vSurface;/);
  assert.match(FRAGMENT_SHADER, /in vec3 vSurface;/);
  assert.match(FRAGMENT_SHADER, /uBaseMode == 3/);
  assert.match(FRAGMENT_SHADER, /base = vSurface/);
  // Existing modes and overlays stay in place.
  assert.match(FRAGMENT_SHADER, /uBaseMode == 1/);
  assert.match(FRAGMENT_SHADER, /uBaseMode == 2/);
  assert.match(FRAGMENT_SHADER, /uColorMix/);
  assert.match(FRAGMENT_SHADER, /uFeatureMix/);
});

test("TileManager fetches /surface only when Surface is selected and caches it", async () => {
  const { gl } = recordingGL();
  const requests = [];
  const realFetch = globalThis.fetch;
  globalThis.fetch = async url => {
    const text = String(url);
    requests.push(text);
    const [path, query] = text.split("?");
    const params = new URLSearchParams(query);
    const n = Number(params.get("n"));
    const [z, x, y] = path.split("/").slice(2).map(Number);
    if (path.startsWith("/surface/")) {
      return { ok: true, arrayBuffer: async () => surfaceBuffer(n, { z, x, y }) };
    }
    return { ok: true, arrayBuffer: async () => tileBuffer(3, n, 7) };
  };
  const tick = () => new Promise(resolve => setTimeout(resolve, 0));
  try {
    const manager = new TileManager(gl, {}, {
      meta: { radius_km: 6370, max_level: 2, default_n: 4, max_n: 256 },
      mock: false, n: 4, maxCachedMeshes: 400, baseMode: 0
    });
    const orbit = {
      eye: [0, 0, 2.2], focusUnit: [0, 0, 1], localBlend: 0, viewportHeight: 900
    };
    for (let frame = 0; frame < 50; frame++) {
      manager.update(orbit);
      await tick();
    }
    assert.ok(requests.some(url => url.startsWith("/tile/")), "no tiles loaded");
    assert.ok(!requests.some(url => url.startsWith("/surface/")), "surface fetched before selected");
    const tileRequests = requests.filter(url => url.startsWith("/tile/")).length;

    manager.setBaseMode(3);
    for (let frame = 0; frame < 50; frame++) {
      manager.update(orbit);
      await tick();
    }
    const surfaceRequests = requests.filter(url => url.startsWith("/surface/"));
    assert.ok(surfaceRequests.length > 0, "no surface requested after selecting Surface");
    for (const url of surfaceRequests) {
      assert.equal(new URL(url, "http://example.test").searchParams.get("n"), "4");
    }
    assert.equal(
      requests.filter(url => url.startsWith("/tile/")).length, tileRequests,
      "selecting Surface refetched tiles"
    );
    assert.ok(
      manager.leaves.every(node => !node.mesh || node.mesh.hasSurface),
      "a leaf mesh has no surface buffer"
    );
    const surfaceCount = surfaceRequests.length;

    manager.setBaseMode(0);
    for (let frame = 0; frame < 10; frame++) {
      manager.update(orbit);
      await tick();
    }
    manager.setBaseMode(3);
    for (let frame = 0; frame < 10; frame++) {
      manager.update(orbit);
      await tick();
    }
    assert.equal(
      requests.filter(url => url.startsWith("/surface/")).length, surfaceCount,
      "switching away and back refetched cached surface data"
    );
    assert.equal(
      requests.filter(url => url.startsWith("/tile/")).length, tileRequests,
      "switching away and back refetched tiles"
    );
  } finally {
    globalThis.fetch = realFetch;
  }
});

test("a failed /surface request falls back to elevation and reports the error", async () => {
  const { gl } = recordingGL();
  const requests = [];
  const realFetch = globalThis.fetch;
  const realWarn = console.warn;
  console.warn = () => {};
  globalThis.fetch = async url => {
    const text = String(url);
    requests.push(text);
    const [path, query] = text.split("?");
    const n = Number(new URLSearchParams(query).get("n"));
    if (path.startsWith("/surface/")) {
      return { ok: false, status: 400 };
    }
    return { ok: true, arrayBuffer: async () => tileBuffer(3, n, 7) };
  };
  const tick = () => new Promise(resolve => setTimeout(resolve, 0));
  try {
    const manager = new TileManager(gl, {}, {
      meta: { radius_km: 6370, max_level: 1, default_n: 4, max_n: 256 },
      mock: false, n: 4, maxCachedMeshes: 400, baseMode: 3
    });
    const orbit = {
      eye: [0, 0, 2.2], focusUnit: [0, 0, 1], localBlend: 0, viewportHeight: 900
    };
    for (let frame = 0; frame < 30; frame++) {
      manager.update(orbit);
      await tick();
    }
    const stats = manager.stats(manager.leaves);
    assert.ok(stats.loaded > 0, "tiles did not load");
    assert.ok(stats.surfaceFailed > 0, "the surface failure was not counted");
    assert.match(stats.surfaceError, /HTTP 400/);
    assert.ok(
      manager.leaves.every(node => !node.mesh || !node.mesh.hasSurface),
      "a failed surface request should leave the elevation fallback"
    );
    const surfaceCount = requests.filter(url => url.startsWith("/surface/")).length;
    for (let frame = 0; frame < 10; frame++) {
      manager.update(orbit);
      await tick();
    }
    assert.equal(
      requests.filter(url => url.startsWith("/surface/")).length, surfaceCount,
      "a failed surface request was retried every frame"
    );
  } finally {
    globalThis.fetch = realFetch;
    console.warn = realWarn;
  }
});

test("parseSurface normalises classes, ocean stops, thresholds, and inputs", () => {
  assert.deepEqual(rgb255ToUnit([255, 0, 51]), [1, 0, 0.2]);
  const parsed = parseSurface(SURFACE_META);
  assert.ok(parsed);
  assert.equal(parsed.classes.length, 13);
  assert.deepEqual(parsed.classes[0], {
    name: "ocean", label: "Ocean", color: [26 / 255, 102 / 255, 148 / 255]
  });
  assert.deepEqual(parsed.oceanStops.map(stop => stop.heightKm), [-6, -3, 0]);
  assert.equal(parsed.thresholds.pet_coefficient_mm_per_c, 58.93);
  assert.equal(parsed.inputs.length, 4);
  assert.equal(parsed.riverMinDrainageKm2, 10000);
  assert.equal(parsed.lakeMinDepthKm, 0.01);
  assert.equal(
    parseSurface({ available: false, missing: ["tas_monthly", "pr_monthly"], inputs: [] }),
    null
  );
});

test("surface parsers reject missing or malformed members", () => {
  assert.deepEqual(parseSurfaceClasses(undefined), []);
  assert.deepEqual(parseSurfaceOceanStops(undefined), []);
  assert.deepEqual(parseSurfaceThresholds(undefined), {});
  assert.deepEqual(parseSurfaceInputs(["", " tas_monthly ", 3]), ["tas_monthly"]);
  assert.deepEqual(
    parseSurfaceClasses([{ name: "ocean" }]),
    [{ name: "ocean", label: "ocean", color: [0, 0, 0] }]
  );
});

test("surfaceThresholdRows lists every live threshold including river and lake", () => {
  const rows = surfaceThresholdRows(SURFACE_META);
  const byKey = new Map(rows.map(row => [row.key, row.value]));
  for (const field of SURFACE_THRESHOLD_FIELDS) {
    assert.ok(byKey.has(field.key), `missing ${field.key}`);
  }
  assert.equal(byKey.get("ice_max_warm_month_c"), 0);
  assert.equal(byKey.get("tundra_max_warm_month_c"), 10);
  assert.equal(byKey.get("alpine_min_elevation_km"), 3.5);
  assert.equal(byKey.get("pet_coefficient_mm_per_c"), 58.93);
  assert.equal(byKey.get("river_min_drainage_km2"), 10000);
  assert.equal(byKey.get("lake_min_depth_km"), 0.01);
});

function fakeDocument() {
  const elements = new Map();
  function createElement(tag) {
    const element = {
      tagName: tag.toUpperCase(),
      className: "",
      textContent: "",
      hidden: false,
      style: {},
      children: [],
      append(...children) { this.children.push(...children); },
      replaceChildren(...children) { this.children = [...children]; }
    };
    return element;
  }
  for (const id of ["atlas", "atlasTitle", "atlasBody"]) {
    elements.set(id, createElement("div"));
  }
  return {
    elements,
    document: {
      getElementById(id) { return elements.get(id) ?? null; },
      createElement,
      createTextNode(text) { return { textContent: text }; }
    }
  };
}

function flatten(node) {
  const own = typeof node.textContent === "string" ? node.textContent : "";
  const children = Array.isArray(node.children)
    ? node.children.map(flatten).join("")
    : "";
  return `${own}${children}`;
}

function findClass(node, className, found = []) {
  if (node.className === className) found.push(node);
  if (Array.isArray(node.children)) {
    for (const child of node.children) findClass(child, className, found);
  }
  return found;
}

test("the Surface atlas shows class swatches, ocean ramp, thresholds, and inputs", async () => {
  const { createAtlas } = await import("../js/atlas.js");
  const fake = fakeDocument();
  const realDocument = globalThis.document;
  globalThis.document = fake.document;
  try {
    const atlas = createAtlas();
    atlas.showSurface(SURFACE_META);
    const root = fake.elements.get("atlas");
    const title = fake.elements.get("atlasTitle");
    const body = fake.elements.get("atlasBody");
    assert.equal(root.hidden, false);
    assert.equal(title.textContent, "Surface");

    const classes = findClass(body, "atlas-classes");
    assert.equal(classes.length, 1);
    assert.equal(classes[0].children.length, SURFACE_META.classes.length);
    const firstClassText = flatten(classes[0].children[0]);
    assert.match(firstClassText, /Ocean/);
    const swatches = findClass(body, "atlas-swatch");
    assert.equal(swatches.length, SURFACE_META.classes.length);
    assert.equal(swatches[0].style.background, "rgb(26 102 148)");
    assert.equal(swatches.at(-1).style.background, "rgb(27 104 46)");

    const bars = findClass(body, "atlas-gradient");
    assert.equal(bars.length, 1);
    assert.match(bars[0].style.background, /rgb\(6 24 64\)/);
    assert.match(bars[0].style.background, /rgb\(26 102 148\)/);
    const ticks = findClass(body, "atlas-ticks");
    assert.equal(ticks.length, 1);
    assert.equal(
      ticks[0].children.map(child => child.textContent).join(","),
      "-6 km,-3 km,0 km"
    );

    const thresholds = findClass(body, "atlas-thresholds");
    assert.equal(thresholds.length, 1);
    const thresholdText = flatten(thresholds[0]);
    assert.match(thresholdText, /Ice: warmest month: 0 °C/);
    assert.match(thresholdText, /Alpine: min elevation: 3\.5 km/);
    assert.match(thresholdText, /PET coefficient: 58\.93 mm\/°C/);
    assert.match(thresholdText, /River: min drainage area: 10000 km²/);
    assert.match(thresholdText, /Lake: min depth: 0\.01 km/);

    const text = flatten(body);
    assert.match(text, /Inputs: tas_monthly, pr_monthly, lake_depth, drainage_area/);
    assert.match(text, /Derived surface colour\./);

    atlas.showSurface({ available: false, missing: [], inputs: [] });
    assert.equal(root.hidden, true);
  } finally {
    globalThis.document = realDocument;
  }
});

test("index.html carries the Surface option for the #baseColor select", () => {
  const html = fs.readFileSync(
    new URL("../index.html", import.meta.url), "utf8"
  );
  assert.match(html, /<select id="baseColor">/);
  assert.match(html, /<option value="surface"[^>]*>Surface/);
});
