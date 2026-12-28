// GL program compilation and per-tile vertex buffers.
import { unitAt } from "./math.js";

export function createProgram(gl, vertexSource, fragmentSource) {
  const compile = (type, source) => {
    const shader = gl.createShader(type);
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
      throw new Error(gl.getShaderInfoLog(shader));
    }
    return shader;
  };
  const program = gl.createProgram();
  gl.attachShader(program, compile(gl.VERTEX_SHADER, vertexSource));
  gl.attachShader(program, compile(gl.FRAGMENT_SHADER, fragmentSource));
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    throw new Error(gl.getProgramInfoLog(program));
  }
  return program;
}

// Two triangles per grid cell over a rows x columns vertex grid, wound
// counter-clockwise as seen from outside the sphere (PROTOCOL.md, "Tile
// bytes").
export function createGridIndices(rows, columns) {
  const indices = new Uint32Array((rows - 1) * (columns - 1) * 6);
  let offset = 0;
  for (let row = 0; row < rows - 1; row++) {
    for (let column = 0; column < columns - 1; column++) {
      const a = row * columns + column;
      const b = a + 1;
      const c = a + columns;
      const d = c + 1;
      indices[offset++] = a; indices[offset++] = b; indices[offset++] = d;
      indices[offset++] = a; indices[offset++] = d; indices[offset++] = c;
    }
  }
  return indices;
}

function byteAttribute(gl, program, name, values, size = 1) {
  const buffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  gl.bufferData(gl.ARRAY_BUFFER, values, gl.STATIC_DRAW);
  const location = gl.getAttribLocation(program, name);
  if (location >= 0) {
    gl.enableVertexAttribArray(location);
    gl.vertexAttribPointer(location, size, gl.UNSIGNED_BYTE, true, 0, 0);
  }
  return buffer;
}

function floatAttribute(gl, program, name, values, size) {
  const buffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  gl.bufferData(gl.ARRAY_BUFFER, values, gl.STATIC_DRAW);
  const location = gl.getAttribLocation(program, name);
  if (location >= 0) {
    gl.enableVertexAttribArray(location);
    gl.vertexAttribPointer(location, size, gl.FLOAT, false, 0, 0);
  }
  return buffer;
}

function ushortAttribute(gl, program, name, values) {
  const buffer = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
  gl.bufferData(gl.ARRAY_BUFFER, values, gl.STATIC_DRAW);
  const location = gl.getAttribLocation(program, name);
  if (location >= 0) {
    gl.enableVertexAttribArray(location);
    gl.vertexAttribPointer(location, 1, gl.UNSIGNED_SHORT, false, 0, 0);
  }
  return buffer;
}

// Build one VAO from a parsed tile: a unit direction and a height per grid
// point of the (n+1) x (n+1) sample grid.
export function createTileMesh(gl, program, tile) {
  const side = tile.n + 1;
  const count = side * side;
  const unit = new Float32Array(count * 3);
  for (let row = 0; row < side; row++) {
    const latitude = tile.lat0 + (tile.lat1 - tile.lat0) * row / tile.n;
    for (let column = 0; column < side; column++) {
      const longitude = tile.lon0 + (tile.lon1 - tile.lon0) * column / tile.n;
      const direction = unitAt(latitude, longitude);
      const index = (row * side + column) * 3;
      unit[index] = direction[0];
      unit[index + 1] = direction[1];
      unit[index + 2] = direction[2];
    }
  }
  const indices = createGridIndices(side, side);

  const vao = gl.createVertexArray();
  gl.bindVertexArray(vao);
  const buffers = [
    floatAttribute(gl, program, "aUnit", unit, 3),
    floatAttribute(gl, program, "aHeight", tile.heights, 1)
  ];
  const maskBuffer = tile.mask ? byteAttribute(gl, program, "aMask", tile.mask) : null;
  if (maskBuffer) buffers.push(maskBuffer);
  if (tile.crust) buffers.push(byteAttribute(gl, program, "aCrust", tile.crust));
  if (tile.plate) buffers.push(ushortAttribute(gl, program, "aPlate", tile.plate));
  // Surface RGB is always bound, even without a /surface response: the
  // presence flag keeps the shader on the elevation fallback until the bytes
  // arrive and lets a surface-only refresh update the buffer in place.
  const surfaceRGB = tile.surface
    ? (tile.surface.rgb ?? tile.surface)
    : new Uint8Array(count * 3);
  const surfacePresent = new Uint8Array(count);
  if (tile.surface) surfacePresent.fill(255);
  const surfaceBuffer = byteAttribute(gl, program, "aSurface", surfaceRGB, 3);
  const surfacePresentBuffer = byteAttribute(
    gl, program, "aSurfacePresent", surfacePresent
  );
  buffers.push(surfaceBuffer, surfacePresentBuffer);
  const indexBuffer = gl.createBuffer();
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, indexBuffer);
  gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, indices, gl.STATIC_DRAW);
  buffers.push(indexBuffer);
  gl.bindVertexArray(null);

  // maskBuffer, surfaceBuffer, and surfacePresentBuffer are returned
  // separately from buffers so in-place refreshes can re-upload into them; the
  // VAO already points at them, and the vertex count does not change, so
  // nothing else of the mesh has to be touched.
  return {
    vao, buffers, maskBuffer, surfaceBuffer, surfacePresentBuffer,
    hasSurface: Boolean(tile.surface),
    indexCount: indices.length, vertexCount: count
  };
}

// updateTileMask replaces the bytes of a mesh's mask buffer in place. The
// buffer object and the VAO's attribute pointer stay the same, so the next
// draw uses the new mask without rebinding anything.
export function updateTileMask(gl, mesh, mask) {
  gl.bindBuffer(gl.ARRAY_BUFFER, mesh.maskBuffer);
  gl.bufferData(gl.ARRAY_BUFFER, mask, gl.DYNAMIC_DRAW);
}

// updateTileSurface replaces a mesh's Surface RGB and presence buffers in
// place. The VAO's attribute pointers stay the same, so the next draw uses the
// new albedo without rebuilding the mesh.
export function updateTileSurface(gl, mesh, surface) {
  if (!mesh.surfaceBuffer) return;
  const rgb = surface.rgb ?? surface;
  if (rgb.length !== mesh.vertexCount * 3) {
    throw new Error(
      `surface buffer has ${rgb.length} bytes, want ${mesh.vertexCount * 3}`
    );
  }
  gl.bindBuffer(gl.ARRAY_BUFFER, mesh.surfaceBuffer);
  gl.bufferData(gl.ARRAY_BUFFER, rgb, gl.DYNAMIC_DRAW);
  if (mesh.surfacePresentBuffer) {
    const present = new Uint8Array(mesh.vertexCount);
    present.fill(255);
    gl.bindBuffer(gl.ARRAY_BUFFER, mesh.surfacePresentBuffer);
    gl.bufferData(gl.ARRAY_BUFFER, present, gl.DYNAMIC_DRAW);
  }
  mesh.hasSurface = true;
}

export function deleteTileMesh(gl, mesh) {
  gl.deleteVertexArray(mesh.vao);
  for (const buffer of mesh.buffers) gl.deleteBuffer(buffer);
}
