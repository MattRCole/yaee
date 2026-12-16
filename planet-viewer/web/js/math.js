// Small 3D vector and column-major 4x4 matrix helpers, laid out as WebGL
// expects them (the same conventions as the world-sim planet viewer).

export const radians = degrees => degrees * Math.PI / 180;
export const clamp = (value, low, high) => Math.max(low, Math.min(high, value));

// Longitude wraps to [-180, 180).
export function normalizedLongitude(longitude) {
  return ((longitude + 180) % 360 + 360) % 360 - 180;
}

// Unit direction for a geographic position: +z north, longitude 0 is +x,
// east is +y (PROTOCOL.md, "Directions and units").
export function unitAt(latitude, longitude) {
  const lat = radians(latitude), lon = radians(longitude);
  return [
    Math.cos(lat) * Math.cos(lon),
    Math.cos(lat) * Math.sin(lon),
    Math.sin(lat)
  ];
}

export const dot = (a, b) => a[0] * b[0] + a[1] * b[1] + a[2] * b[2];

export function cross(a, b) {
  return [
    a[1] * b[2] - a[2] * b[1],
    a[2] * b[0] - a[0] * b[2],
    a[0] * b[1] - a[1] * b[0]
  ];
}

export const length3 = v => Math.hypot(v[0], v[1], v[2]);

export function normalize(v) {
  const length = length3(v) || 1;
  return [v[0] / length, v[1] / length, v[2] / length];
}

export function angleBetween(a, b) {
  return Math.acos(clamp(dot(a, b), -1, 1));
}

// East/north/up basis at a point. `focus` is the radial unit vector.
export function focusFrame(latitude, longitude) {
  const lat = radians(latitude), lon = radians(longitude);
  return {
    focus: unitAt(latitude, longitude),
    east: [-Math.sin(lon), Math.cos(lon), 0],
    north: [
      -Math.sin(lat) * Math.cos(lon),
      -Math.sin(lat) * Math.sin(lon),
      Math.cos(lat)
    ]
  };
}

export function multiply(a, b) {
  const out = new Float32Array(16);
  for (let c = 0; c < 4; c++) {
    for (let r = 0; r < 4; r++) {
      out[c * 4 + r] =
        a[0 * 4 + r] * b[c * 4 + 0] +
        a[1 * 4 + r] * b[c * 4 + 1] +
        a[2 * 4 + r] * b[c * 4 + 2] +
        a[3 * 4 + r] * b[c * 4 + 3];
    }
  }
  return out;
}

export function perspective(fovy, aspect, near, far) {
  const f = 1.0 / Math.tan(fovy / 2.0);
  const out = new Float32Array(16);
  out[0] = f / aspect;
  out[5] = f;
  out[10] = (far + near) / (near - far);
  out[11] = -1.0;
  out[14] = (2.0 * far * near) / (near - far);
  return out;
}

export function lookAt(eye, target, up) {
  const backward = normalize([
    eye[0] - target[0], eye[1] - target[1], eye[2] - target[2]
  ]);
  const right = normalize(cross(up, backward));
  const cameraUp = cross(backward, right);
  return new Float32Array([
    right[0], cameraUp[0], backward[0], 0,
    right[1], cameraUp[1], backward[1], 0,
    right[2], cameraUp[2], backward[2], 0,
    -dot(right, eye), -dot(cameraUp, eye), -dot(backward, eye), 1
  ]);
}

// Invert a column-major 4x4 matrix by Gauss-Jordan elimination, or null when
// it is singular. The same routine as the world-sim viewer's.
export function invertMatrix4(matrix) {
  const rows = Array.from({ length: 4 }, (_, r) => [
    matrix[r], matrix[4 + r], matrix[8 + r], matrix[12 + r],
    r === 0 ? 1 : 0, r === 1 ? 1 : 0, r === 2 ? 1 : 0, r === 3 ? 1 : 0
  ]);
  for (let column = 0; column < 4; column++) {
    let pivot = column;
    for (let row = column + 1; row < 4; row++) {
      if (Math.abs(rows[row][column]) > Math.abs(rows[pivot][column])) pivot = row;
    }
    if (Math.abs(rows[pivot][column]) < 1e-14) return null;
    [rows[column], rows[pivot]] = [rows[pivot], rows[column]];
    const divisor = rows[column][column];
    for (let j = 0; j < 8; j++) rows[column][j] /= divisor;
    for (let row = 0; row < 4; row++) {
      if (row === column) continue;
      const factor = rows[row][column];
      for (let j = 0; j < 8; j++) rows[row][j] -= factor * rows[column][j];
    }
  }
  const inverse = new Float32Array(16);
  for (let row = 0; row < 4; row++) {
    for (let column = 0; column < 4; column++) {
      inverse[column * 4 + row] = rows[row][4 + column];
    }
  }
  return inverse;
}

// Apply a matrix to a homogeneous point and divide by w; null when w is ~0.
export function transformPoint(matrix, x, y, z, w) {
  const out = [
    matrix[0] * x + matrix[4] * y + matrix[8] * z + matrix[12] * w,
    matrix[1] * x + matrix[5] * y + matrix[9] * z + matrix[13] * w,
    matrix[2] * x + matrix[6] * y + matrix[10] * z + matrix[14] * w,
    matrix[3] * x + matrix[7] * y + matrix[11] * z + matrix[15] * w
  ];
  if (Math.abs(out[3]) < 1e-14) return null;
  return [out[0] / out[3], out[1] / out[3], out[2] / out[3]];
}

// Project a world-space point through a view-projection matrix to normalized
// device coordinates (x and y in [-1, 1], depth in z).
export function projectPoint(mvp, point) {
  const out = transformPoint(mvp, point[0], point[1], point[2], 1);
  return out ? { x: out[0], y: out[1], depth: out[2] } : null;
}

// The nearer intersection of the ray through a normalized device point with
// the unit sphere, as a unit direction, or null when the ray misses it. The
// inverse of projectPoint for a point on the visible sphere.
export function unprojectDirection(inverseMvp, ndcX, ndcY) {
  const near = transformPoint(inverseMvp, ndcX, ndcY, -1, 1);
  const far = transformPoint(inverseMvp, ndcX, ndcY, 1, 1);
  if (!near || !far) return null;
  let dx = far[0] - near[0], dy = far[1] - near[1], dz = far[2] - near[2];
  const rayLength = Math.hypot(dx, dy, dz);
  if (rayLength < 1e-14) return null;
  dx /= rayLength; dy /= rayLength; dz /= rayLength;
  const b = near[0] * dx + near[1] * dy + near[2] * dz;
  const c = near[0] * near[0] + near[1] * near[1] + near[2] * near[2] - 1;
  const discriminant = b * b - c;
  if (discriminant < 0) return null;
  let distance = -b - Math.sqrt(discriminant);
  if (distance < 0) distance = -b + Math.sqrt(discriminant);
  if (distance < 0) return null;
  return normalize([
    near[0] + distance * dx,
    near[1] + distance * dy,
    near[2] + distance * dz
  ]);
}

// Latitude and longitude in degrees of a unit direction (PROTOCOL.md,
// "Directions and units").
export function geographicAt(direction) {
  return {
    latitude: Math.asin(clamp(direction[2], -1, 1)) * 180 / Math.PI,
    longitude: normalizedLongitude(Math.atan2(direction[1], direction[0]) * 180 / Math.PI)
  };
}

// Normalized device coordinates of a client pixel inside a rect.
export function ndcFromClient(clientX, clientY, rect) {
  return {
    x: ((clientX - rect.left) / rect.width) * 2 - 1,
    y: 1 - ((clientY - rect.top) / rect.height) * 2
  };
}
