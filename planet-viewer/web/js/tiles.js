// Tile fetching, PTIL parsing, the mock generator, and the visible-tile
// quadtree. The tile scheme is PROTOCOL.md's: level z has 2^z rows and
// 2^(z+1) columns, so a tile splits into 2x2 children.
import { angleBetween, length3, normalize, radians, unitAt } from "./math.js";
import {
  createTileMesh, deleteTileMesh, updateTileMask, updateTileSurface
} from "./buffers.js";

export const TILE_BASE_URL = "/tile";
export const MASK_BASE_URL = "/mask";
export const SURFACE_BASE_URL = "/surface";

// Refine a visible tile while one of its cells projects to more than this
// many CSS pixels. Scaling by the tile's cells per side keeps the chosen level
// independent of n: a fixed pixel threshold refines a denser tile deeper than
// a sparse one, which multiplies requests and churns the mesh cache.
export const REFINE_CELL_PIXELS = 6;

const MAX_PENDING_REQUESTS = 6;
const MAX_CACHED_MESHES = 400;
const LOCAL_LIMIT_RADIANS = radians(35);
const FOV_Y = Math.PI / 4;

export function tileBounds(z, x, y) {
  const rows = 2 ** z;
  const cols = 2 ** (z + 1);
  const lat0 = -90 + y * 180 / rows;
  const lon0 = -180 + x * 360 / cols;
  return {
    lat0,
    lat1: lat0 + 180 / rows,
    lon0,
    lon1: lon0 + 360 / cols
  };
}

// Parse the little-endian PTIL payload (PROTOCOL.md, "Tile bytes").
export function parseTileBuffer(buffer) {
  const view = new DataView(buffer);
  if (buffer.byteLength < 36) throw new Error("tile is shorter than its header");
  const magic = String.fromCharCode(
    view.getUint8(0), view.getUint8(1), view.getUint8(2), view.getUint8(3)
  );
  if (magic !== "PTIL") throw new Error(`bad tile magic ${JSON.stringify(magic)}`);
  const version = view.getUint16(4, true);
  if (version !== 1 && version !== 2 && version !== 3) {
    throw new Error(`unsupported tile format version ${version}`);
  }
  const z = view.getUint16(6, true);
  const x = view.getUint32(8, true);
  const y = view.getUint32(12, true);
  const n = view.getUint32(16, true);
  const count = (n + 1) * (n + 1);
  const length = 36 + 4 * count +
    (version >= 2 ? count : 0) +
    (version >= 3 ? count + 2 * count : 0);
  if (buffer.byteLength < length) {
    throw new Error(`tile ${z}/${x}/${y} is truncated`);
  }
  return {
    z, x, y, n,
    lat0: view.getFloat32(20, true),
    lon0: view.getFloat32(24, true),
    lat1: view.getFloat32(28, true),
    lon1: view.getFloat32(32, true),
    heights: new Float32Array(buffer, 36, count),
    // The feature mask of the requested layer, absent in a version 1 tile.
    mask: version >= 2 ? new Uint8Array(buffer, 36 + count * 4, count) : null,
    // The nearest sample's crust type and plate number, added in version 3.
    crust: version >= 3 ? new Uint8Array(buffer, 36 + count * 5, count) : null,
    plate: version >= 3 ? new Uint16Array(buffer, 36 + count * 6, count) : null
  };
}

export async function fetchTile(
  baseUrl, z, x, y, n, layer, featureClass = "", depth = 0, field = "", component = 0
) {
  const mask = layer ? `&layer=${encodeURIComponent(layer)}` : "";
  const classes = featureClass ? `&class=${encodeURIComponent(featureClass)}` : "";
  const deep = depth ? `&depth=${encodeURIComponent(depth)}` : "";
  const drawn = field
    ? `&field=${encodeURIComponent(field)}&component=${encodeURIComponent(component)}`
    : "";
  const response = await fetch(`${baseUrl}/${z}/${x}/${y}?n=${n}${mask}${classes}${deep}${drawn}`);
  if (!response.ok) throw new Error(`tile ${z}/${x}/${y}: HTTP ${response.status}`);
  return parseTileBuffer(await response.arrayBuffer());
}

// Parse the little-endian PMKS payload (PROTOCOL.md, "Mask-only requests").
export function parseMaskBuffer(buffer) {
  const view = new DataView(buffer);
  if (buffer.byteLength < 36) throw new Error("mask is shorter than its header");
  const magic = String.fromCharCode(
    view.getUint8(0), view.getUint8(1), view.getUint8(2), view.getUint8(3)
  );
  if (magic !== "PMKS") throw new Error(`bad mask magic ${JSON.stringify(magic)}`);
  const version = view.getUint16(4, true);
  if (version !== 1) throw new Error(`unsupported mask format version ${version}`);
  const z = view.getUint16(6, true);
  const x = view.getUint32(8, true);
  const y = view.getUint32(12, true);
  const n = view.getUint32(16, true);
  const count = (n + 1) * (n + 1);
  if (buffer.byteLength < 36 + count) {
    throw new Error(`mask ${z}/${x}/${y} is truncated`);
  }
  return {
    z, x, y, n,
    lat0: view.getFloat32(20, true),
    lon0: view.getFloat32(24, true),
    lat1: view.getFloat32(28, true),
    lon1: view.getFloat32(32, true),
    mask: new Uint8Array(buffer, 36, count)
  };
}

// Fetch only the mask block: what a colour-layer, class, depth, field, or
// component change needs, without the server resampling the surface.
export async function fetchMask(
  baseUrl, z, x, y, n, layer, featureClass = "", depth = 0, field = "", component = 0
) {
  const classes = featureClass ? `&class=${encodeURIComponent(featureClass)}` : "";
  const deep = depth ? `&depth=${encodeURIComponent(depth)}` : "";
  const drawn = field
    ? `&field=${encodeURIComponent(field)}&component=${encodeURIComponent(component)}`
    : `&layer=${encodeURIComponent(layer)}`;
  const response = await fetch(`${baseUrl}/${z}/${x}/${y}?n=${n}${drawn}${classes}${deep}`);
  if (!response.ok) throw new Error(`mask ${z}/${x}/${y}: HTTP ${response.status}`);
  return parseMaskBuffer(await response.arrayBuffer());
}

// Parse the little-endian PSRF payload (SURFACE.md, "GET /surface/{z}/{x}/{y}").
export function parseSurfaceBuffer(buffer) {
  const view = new DataView(buffer);
  if (buffer.byteLength < 36) throw new Error("surface is shorter than its header");
  const magic = String.fromCharCode(
    view.getUint8(0), view.getUint8(1), view.getUint8(2), view.getUint8(3)
  );
  if (magic !== "PSRF") throw new Error(`bad surface magic ${JSON.stringify(magic)}`);
  const version = view.getUint16(4, true);
  if (version !== 1) throw new Error(`unsupported surface format version ${version}`);
  const z = view.getUint16(6, true);
  const x = view.getUint32(8, true);
  const y = view.getUint32(12, true);
  const n = view.getUint32(16, true);
  const count = (n + 1) * (n + 1);
  if (buffer.byteLength < 36 + 3 * count) {
    throw new Error(`surface ${z}/${x}/${y} is truncated`);
  }
  return {
    z, x, y, n,
    lat0: view.getFloat32(20, true),
    lon0: view.getFloat32(24, true),
    lat1: view.getFloat32(28, true),
    lon1: view.getFloat32(32, true),
    rgb: new Uint8Array(buffer, 36, 3 * count)
  };
}

// Fetch the Surface colour for one tile: the same z/x/y/n grid as the tile.
export async function fetchSurface(baseUrl, z, x, y, n) {
  const response = await fetch(`${baseUrl}/${z}/${x}/${y}?n=${n}`);
  if (!response.ok) throw new Error(`surface ${z}/${x}/${y}: HTTP ${response.status}`);
  return parseSurfaceBuffer(await response.arrayBuffer());
}

// A stale tile refreshes just its mask when the mask is all that a change
// affects: the layer, class, depth, and field feed only the mask block, while
// the heights, crust type, and plate number are unchanged. Without a layer or
// field there is no mask to ask for (the endpoint requires one), and mock mode
// has no server, so both fall back to fetching the whole tile.
export function canRefreshMask(node, { mock, layer, field = "" }) {
  return !mock && Boolean(layer || field) && node.stale && Boolean(node.mesh?.maskBuffer);
}

// Deterministic synthetic height in km: a fixed sum of sinusoids of the unit
// direction, so two tiles sharing a border get identical values there. The
// final shaping gives roughly half ocean, land rising to about 3 km.
export function mockHeight([x, y, z]) {
  const raw =
      900 * Math.sin(2.3 * x + 0.7) * Math.cos(1.9 * y - 0.4) * Math.sin(1.7 * z + 1.2)
    + 520 * Math.sin(4.1 * y + 2.0) * Math.cos(3.7 * z - 1.1)
    + 260 * Math.sin(7.3 * z + 0.5) * Math.cos(6.1 * x + 1.8)
    + 120 * Math.sin(13.7 * x - 0.9) * Math.cos(11.3 * y + 0.6);
  const shifted = raw + 100;
  return shifted < 0 ? shifted * 1.2 : shifted * 3.5;
}

export function mockTile(z, x, y, n) {
  const { lat0, lon0, lat1, lon1 } = tileBounds(z, x, y);
  const side = n + 1;
  const heights = new Float32Array(side * side);
  const crust = new Uint8Array(side * side);
  const plate = new Uint16Array(side * side);
  for (let row = 0; row < side; row++) {
    const latitude = lat0 + (lat1 - lat0) * row / n;
    for (let column = 0; column < side; column++) {
      const longitude = lon0 + (lon1 - lon0) * column / n;
      const index = row * side + column;
      heights[index] = mockHeight(unitAt(latitude, longitude));
      // A deterministic stand-in for the world's crust and plates, so the
      // viewer's colour modes work without a server.
      crust[index] = heights[index] < 0 ? 0 : 1;
      plate[index] =
        ((Math.floor((latitude + 90) / 20) * 8 + Math.floor((longitude + 180) / 45)) % 64);
    }
  }
  return { z, x, y, n, lat0, lon0, lat1, lon1, heights, crust, plate };
}

// A quadtree of tiles over the sphere. Leaves are what gets drawn; a node
// only splits once all four children are resident, so a tile is never
// replaced by a hole while its children load.
export class TileManager {
  constructor(gl, program, {
    meta, mock = false, baseUrl = TILE_BASE_URL, maskBaseUrl = MASK_BASE_URL,
    surfaceBaseUrl = SURFACE_BASE_URL,
    n, layer = "", featureClass = "", featureDepth = 0, field = "", component = 0,
    baseMode = 0,
    maxCachedMeshes = MAX_CACHED_MESHES, onUpdate = () => {}
  }) {
    this.gl = gl;
    this.program = program;
    this.meta = meta;
    this.mock = mock;
    this.baseUrl = baseUrl;
    this.maskBaseUrl = maskBaseUrl;
    this.surfaceBaseUrl = surfaceBaseUrl;
    this.n = n;
    this.layer = layer;
    this.featureClass = featureClass;
    this.featureDepth = featureDepth;
    this.field = field;
    this.component = component;
    this.baseMode = baseMode;
    this.maxCachedMeshes = maxCachedMeshes;
    this.onUpdate = onUpdate;
    this.nodes = new Map();
    this.queue = [];
    this.pendingCount = 0;
    this.meshCount = 0;
    this.failedCount = 0;
    this.surfaceFailedCount = 0;
    this.surfaceError = "";
    this.frameNumber = 0;
    this.generation = 0;
    this.leaves = [];
    this.roots = [this.node(0, 0, 0), this.node(0, 1, 0)];
  }

  node(z, x, y) {
    const id = `${z}/${x}/${y}`;
    let node = this.nodes.get(id);
    if (node) return node;
    const bounds = tileBounds(z, x, y);
    const center = unitAt(
      (bounds.lat0 + bounds.lat1) / 2,
      (bounds.lon0 + bounds.lon1) / 2
    );
    let angularRadius = 0;
    for (const latitude of [bounds.lat0, bounds.lat1]) {
      for (const longitude of [bounds.lon0, bounds.lon1]) {
        angularRadius = Math.max(
          angularRadius, angleBetween(center, unitAt(latitude, longitude))
        );
      }
    }
    node = {
      id, z, x, y, bounds, center, angularRadius,
      mesh: null, stale: false, children: null, split: false,
      queued: false, loading: false, failed: false, lastUsed: 0,
      // Surface RGB stays cached beside the tile data across base-colour
      // switches and mesh eviction, so an unchanged tile is never refetched.
      surface: null, surfaceFailed: false, surfaceError: ""
    };
    this.nodes.set(id, node);
    return node;
  }

  // needsSurface reports whether a node still needs a /surface fetch: only
  // when Surface is the base colour, its surface is not already cached, and a
  // previous attempt did not fail. Mock mode has no server.
  needsSurface(node) {
    return !this.mock && this.baseMode === 3 &&
      !node.surface && !node.surfaceFailed;
  }

  request(node, priority) {
    if (node.loading || node.queued || node.failed) return;
    const needsTile = !node.mesh || node.stale;
    if (!needsTile && !this.needsSurface(node)) return;
    node.queued = true;
    this.queue.push({ node, priority });
  }

  // setBaseMode changes the colour source (0 elevation, 1 crust, 2 plate,
  // 3 surface). Switching to Surface fetches only the missing /surface data:
  // existing tiles stay loaded and cached surface buffers are reused.
  setBaseMode(baseMode) {
    this.baseMode = baseMode;
  }

  recordSurfaceFailure(node, error) {
    node.surfaceFailed = true;
    node.surfaceError = error.message;
    this.surfaceFailedCount++;
    this.surfaceError = error.message;
    console.warn(`planet-viewer: ${error.message}`);
  }

  pump() {
    this.queue.sort((a, b) => b.priority - a.priority);
    while (this.pendingCount < MAX_PENDING_REQUESTS && this.queue.length) {
      const { node } = this.queue.shift();
      node.queued = false;
      if (node.loading || node.failed) continue;
      const needsTile = !node.mesh || node.stale;
      const needsSurface = this.needsSurface(node);
      if (!needsTile && !needsSurface) continue;
      node.loading = true;
      this.pendingCount++;
      const generation = this.generation;
      let load;
      const surfaceLoad = () => fetchSurface(
        this.surfaceBaseUrl, node.z, node.x, node.y, this.n
      ).then(
        surface => ({ surface }),
        error => ({ surfaceError: error })
      );
      if (this.mock) {
        load = needsTile
          ? Promise.resolve({ tile: mockTile(node.z, node.x, node.y, this.n) })
          : Promise.resolve({});
      } else if (!needsTile) {
        load = surfaceLoad();
      } else {
        const mainLoad = canRefreshMask(node, this)
          ? fetchMask(
              this.maskBaseUrl, node.z, node.x, node.y, this.n,
              this.layer, this.featureClass, this.featureDepth, this.field,
              this.component
            ).then(mask => ({ mask }))
          : fetchTile(
              this.baseUrl, node.z, node.x, node.y, this.n,
              this.layer, this.featureClass, this.featureDepth, this.field,
              this.component
            ).then(tile => ({ tile }));
        if (needsSurface) {
          load = Promise.all([mainLoad, surfaceLoad()]).then(
            ([main, extra]) => ({ ...main, ...extra })
          );
        } else {
          load = mainLoad;
        }
      }
      load
        .then(({ tile, mask, surface, surfaceError }) => {
          // A load that started before a stack change is stale: drop it and
          // let the next update request the tile again.
          if (generation !== this.generation) return;
          if (surfaceError) {
            this.recordSurfaceFailure(node, surfaceError);
          }
          if (surface) {
            // Uploading a grid other than the tile's would leave the vertex
            // attribute reading past the buffer.
            if (surface.z !== node.z || surface.x !== node.x ||
                surface.y !== node.y || surface.n !== this.n) {
              this.recordSurfaceFailure(node, new Error(
                `surface ${surface.z}/${surface.x}/${surface.y} n=${surface.n}, ` +
                `want ${node.z}/${node.x}/${node.y} n=${this.n}`
              ));
            } else {
              node.surface = surface;
              node.surfaceFailed = false;
              node.surfaceError = "";
              if (node.mesh) updateTileSurface(this.gl, node.mesh, surface);
            }
          }
          if (mask) {
            // The mesh can be evicted while the mask is in flight.
            if (!node.mesh?.maskBuffer) return;
            // Uploading a grid other than the mesh's would leave the vertex
            // attribute reading past the buffer.
            if (mask.z !== node.z || mask.x !== node.x ||
                mask.y !== node.y || mask.n !== this.n) {
              throw new Error(
                `mask ${mask.z}/${mask.x}/${mask.y} n=${mask.n}, ` +
                `want ${node.z}/${node.x}/${node.y} n=${this.n}`
              );
            }
            updateTileMask(this.gl, node.mesh, mask.mask);
            node.stale = false;
            return;
          }
          if (tile) {
            if (node.mesh) {
              deleteTileMesh(this.gl, node.mesh);
              this.meshCount--;
            }
            tile.surface = node.surface;
            node.mesh = createTileMesh(this.gl, this.program, tile);
            node.stale = false;
            this.meshCount++;
          }
        })
        .catch(error => {
          node.failed = true;
          this.failedCount++;
          console.warn(`planet-viewer: ${error.message}`);
        })
        .finally(() => {
          node.loading = false;
          this.pendingCount--;
          this.pump();
          this.onUpdate();
        });
    }
  }

  ensureChildren(node) {
    if (node.children) return;
    node.children = [];
    for (let dy = 0; dy < 2; dy++) {
      for (let dx = 0; dx < 2; dx++) {
        node.children.push(this.node(node.z + 1, node.x * 2 + dx, node.y * 2 + dy));
      }
    }
  }

  // Approximate on-screen radius in CSS pixels: angular radius over the
  // distance from the eye to the tile centre, times the viewport scale.
  projectedPixels(node, eye, viewportHeight) {
    const distance = Math.max(1e-3, length3([
      eye[0] - node.center[0],
      eye[1] - node.center[1],
      eye[2] - node.center[2]
    ]));
    return node.angularRadius * viewportHeight / (distance * Math.tan(FOV_Y / 2));
  }

  // setLayer changes which layer's mask the tiles carry, refreshing the
  // cached masks in place when it changes. A layer and a field exclude each
  // other.
  setLayer(layer) {
    if (layer === this.layer) return;
    this.layer = layer;
    if (layer) this.field = "";
    this.invalidate();
  }

  // setField changes which attribute's mask the tiles carry, refreshing the
  // cached masks in place when it changes. Changing the field resets the
  // selected component to the first one.
  setField(field) {
    if (field === this.field && this.component === 0) return;
    this.field = field;
    this.component = 0;
    if (field) this.layer = "";
    this.invalidate();
  }

  // setComponent changes which component of a multi-component field the mask
  // carries, refreshing the cached masks in place when it changes.
  setComponent(component) {
    if (component === this.component) return;
    this.component = component;
    this.invalidate();
  }

  // setClass changes which oracle class the mask carries, refreshing the
  // cached masks in place when it changes.
  setClass(featureClass) {
    if (featureClass === this.featureClass) return;
    this.featureClass = featureClass;
    this.invalidate();
  }

  // setDepth changes the depth an oracle class is read at, refreshing the
  // cached masks in place when it changes.
  setDepth(featureDepth) {
    if (featureDepth === this.featureDepth) return;
    this.featureDepth = featureDepth;
    this.invalidate();
  }

  // invalidate starts a refresh: loads already in flight are ignored, and
  // every cached mesh is marked stale so it keeps being drawn until its
  // replacement arrives. The view never goes blank between the old and the
  // new.
  invalidate() {
    this.generation++;
    for (const node of this.nodes.values()) {
      if (node.mesh) node.stale = true;
      node.split = false;
      node.queued = false;
    }
    this.queue = [];
  }

  // busy reports whether a refresh is still in progress: requests pending, or
  // a visible mesh waiting for its replacement.
  busy() {
    if (this.pendingCount > 0) return true;
    return this.leaves.some(node => node.stale);
  }

  evict(leaves, needed) {
    if (this.meshCount <= this.maxCachedMeshes) return;
    const keep = new Set(leaves.map(node => node.id));
    const unused = [...this.nodes.values()]
      // Parents with children keep their mesh: if a child is evicted the
      // parent can be drawn again instead of leaving a hole.
      // Children of a node that wants them keep theirs too: evicting one
      // would unsplit the parent, which would request it again next frame.
      .filter(node => node.mesh && !node.children && !keep.has(node.id) && !needed.has(node.id))
      .sort((a, b) => a.lastUsed - b.lastUsed);
    for (const node of unused) {
      if (this.meshCount <= this.maxCachedMeshes) break;
      deleteTileMesh(this.gl, node.mesh);
      node.mesh = null;
      this.meshCount--;
    }
  }

  update({ eye, focusUnit, localBlend, viewportHeight }) {
    this.frameNumber++;
    const eyeDistance = length3(eye);
    const eyeDirection = normalize(eye);
    const horizonAngle = eyeDistance > 1 ? Math.acos(1 / eyeDistance) : Math.PI;
    const local = localBlend > 0.5;
    const leaves = [];
    const needed = new Set();

    const visit = node => {
      const angle = angleBetween(node.center, local ? focusUnit : eyeDirection);
      const limit = local ? LOCAL_LIMIT_RADIANS : horizonAngle;
      if (angle > limit + node.angularRadius) return;

      const pixels = this.projectedPixels(node, eye, viewportHeight);
      const cellPixels = 2 * pixels / this.n;
      if (cellPixels > REFINE_CELL_PIXELS && node.z < this.meta.max_level) {
        this.ensureChildren(node);
        for (const child of node.children) {
          this.request(child, pixels / 2);
          needed.add(child.id);
        }
        if (node.children.every(child => child.mesh)) node.split = true;
      }
      if (node.split && node.children.every(child => child.mesh)) {
        for (const child of node.children) visit(child);
        return;
      }
      node.split = false;
      node.lastUsed = this.frameNumber;
      leaves.push(node);
      if (!node.mesh || this.needsSurface(node)) this.request(node, pixels);
    };

    for (const root of this.roots) visit(root);
    this.pump();
    this.evict(leaves, needed);
    this.leaves = leaves;
    return this.stats(leaves);
  }

  stats(leaves) {
    let loaded = 0;
    let vertices = 0;
    let triangles = 0;
    let maxLevel = 0;
    for (const node of leaves) {
      maxLevel = Math.max(maxLevel, node.z);
      if (!node.mesh) continue;
      loaded++;
      vertices += node.mesh.vertexCount;
      triangles += node.mesh.indexCount / 3;
    }
    return {
      leaves: leaves.length,
      loaded,
      vertices,
      triangles,
      maxLevel,
      pending: this.pendingCount + this.queue.length,
      failed: this.failedCount,
      surfaceFailed: this.surfaceFailedCount,
      surfaceError: this.surfaceError,
      meshes: this.meshCount
    };
  }
}
