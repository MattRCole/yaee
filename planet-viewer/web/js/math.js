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
