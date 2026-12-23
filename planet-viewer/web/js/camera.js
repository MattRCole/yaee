// Camera pose and the orbit/local projection pair, ported from the world-sim
// planet viewer. One geographic pose (focus, altitude, heading, pitch) drives
// both renderers; a blend factor morphs between them.
import {
  clamp, radians, normalizedLongitude, unitAt, focusFrame, dot, length3,
  normalize, multiply, perspective, lookAt, invertMatrix4, transformPoint,
  unprojectDirection, geographicAt
} from "./math.js";

const DEFAULT_RADIUS_KM = 6370;
// Highest terrain the camera may not descend into, in km. Tiles carry real
// heights, so this is a conservative ceiling rather than a computed maximum.
const MAX_ELEVATION_KM = 9;
const EXAGGERATION = 1;
export const FOV_Y = Math.PI / 4;
const ORBIT_POLAR_LIMIT_DEGREES = 89;
const BLEND_MILLISECONDS = 420;

function defaultPose() {
  return {
    focus: { latitude: 0, longitude: 0 },
    altitudeKm: 16562,
    heading: 0,
    pitch: 35
  };
}

// minimumAltitudeKm keeps the eye above the terrain. Orbit stays above the
// tallest possible relief, scaled by exaggeration; local mode goes down to
// 1 km from the unexaggerated surface whatever the exaggeration, with no
// terrain collision.
function minimumAltitudeKm(exaggeration, mode = "orbit") {
  if (mode === "local") return 1;
  return Math.max(1, MAX_ELEVATION_KM * exaggeration + 1);
}

function clampOrbitFocus(focus) {
  return {
    latitude: clamp(focus.latitude, -ORBIT_POLAR_LIMIT_DEGREES, ORBIT_POLAR_LIMIT_DEGREES),
    longitude: normalizedLongitude(focus.longitude)
  };
}

// Place the eye behind the focus along the great circle whose focus-side
// forward bearing is the heading. The local tangent camera uses the same
// heading in the focus east/north/up frame.
function cameraOriginForFocus(focusLatitude, focusLongitude, altitudeKm, heading, pitch, radiusKm) {
  const angularDistance = Math.min(
    radians(80),
    (altitudeKm / radiusKm) / Math.tan(Math.max(radians(0.5), radians(pitch)))
  );
  const latitude = radians(focusLatitude);
  const longitude = radians(focusLongitude);
  const bearing = radians(heading + 180);
  const originLatitude = Math.asin(clamp(
    Math.sin(latitude) * Math.cos(angularDistance) +
    Math.cos(latitude) * Math.sin(angularDistance) * Math.cos(bearing),
    -1, 1
  ));
  const originLongitude = longitude + Math.atan2(
    Math.sin(bearing) * Math.sin(angularDistance) * Math.cos(latitude),
    Math.cos(angularDistance) - Math.sin(latitude) * Math.sin(originLatitude)
  );
  return {
    latitude: originLatitude * 180 / Math.PI,
    longitude: ((originLongitude * 180 / Math.PI + 540) % 360) - 180
  };
}

function orbitRenderState(pose, radiusKm) {
  const origin = cameraOriginForFocus(
    pose.focus.latitude, pose.focus.longitude,
    pose.altitudeKm, pose.heading, pose.pitch, radiusKm
  );
  const frame = focusFrame(origin.latitude, origin.longitude);
  const radius = 1 + pose.altitudeKm / radiusKm;
  return {
    eye: unitAt(origin.latitude, origin.longitude).map(value => value * radius),
    target: unitAt(pose.focus.latitude, pose.focus.longitude),
    // Radial eye-up makes screen-right follow the great-circle normal,
    // matching the local focus-ENU camera.
    up: frame.focus
  };
}

function localRenderState(pose, radiusKm) {
  const heading = radians(pose.heading);
  const pitch = Math.max(radians(0.5), radians(pose.pitch));
  const altitude = pose.altitudeKm / radiusKm;
  const horizontal = altitude / Math.tan(pitch);
  return {
    eye: [-Math.sin(heading) * horizontal, -Math.cos(heading) * horizontal, altitude],
    target: [0, 0, 0],
    up: [0, 0, 1]
  };
}

function keyLightDirection(pose, frame, localBlend) {
  const lightLatitude = clamp(pose.focus.latitude + 25, -90, 90);
  const globalLight = unitAt(lightLatitude, pose.focus.longitude);
  const localLight = [
    dot(globalLight, frame.east),
    dot(globalLight, frame.north),
    dot(globalLight, frame.focus)
  ];
  return normalize(globalLight.map(
    (value, index) => value * (1 - localBlend) + localLight[index] * localBlend
  ));
}

// The local projection renders the globe's tangent frame flattened: a unit
// direction at angle a from the focus becomes (a·east, a·north, height). Turn
// a point on that plane back into a geographic position.
export function localPointToGeographic(frame, east, north) {
  const angle = Math.hypot(east, north);
  if (angle < 1e-12) return geographicAt(frame.focus);
  const scale = Math.sin(angle) / angle;
  return geographicAt(normalize([
    Math.cos(angle) * frame.focus[0] + scale * (east * frame.east[0] + north * frame.north[0]),
    Math.cos(angle) * frame.focus[1] + scale * (east * frame.east[1] + north * frame.north[1]),
    Math.cos(angle) * frame.focus[2] + scale * (east * frame.east[2] + north * frame.north[2])
  ]));
}

// Resolve a normalized device point to a geographic position in the view the
// blend currently shows, from a frame returned by Camera.frame(): a ray
// against the unit sphere in orbit, and the tangent plane (limited to the
// shader's 35°) in local. Null when the point is off the globe.
export function pickPosition(frame, ndcX, ndcY) {
  if (frame.localBlend < 0.5) {
    const inverse = invertMatrix4(frame.orbitMvp);
    if (!inverse) return null;
    const direction = unprojectDirection(inverse, ndcX, ndcY);
    return direction ? geographicAt(direction) : null;
  }
  const inverse = invertMatrix4(frame.localMvp);
  if (!inverse) return null;
  const near = transformPoint(inverse, ndcX, ndcY, -1, 1);
  const far = transformPoint(inverse, ndcX, ndcY, 1, 1);
  if (!near || !far) return null;
  const depth = far[2] - near[2];
  if (Math.abs(depth) < 1e-12) return null;
  const t = -near[2] / depth;
  if (t < 0) return null;
  const east = near[0] + t * (far[0] - near[0]);
  const north = near[1] + t * (far[1] - near[1]);
  if (Math.hypot(east, north) > radians(35)) return null;
  return localPointToGeographic(frame.frame, east, north);
}

export class Camera {
  constructor(radiusKm = DEFAULT_RADIUS_KM) {
    this.radiusKm = radiusKm;
    // exaggeration scales the drawn relief; main.js changes it from a slider.
    this.exaggeration = EXAGGERATION;
    this.pose = defaultPose();
    this.mode = "orbit";
    this.blend = 0;
    this.blendFrom = 0;
    this.blendTarget = 0;
    this.blendStart = performance.now();
  }

  orbitDistance() {
    return 1 + this.pose.altitudeKm / this.radiusKm;
  }

  get animating() {
    return this.blend !== this.blendTarget;
  }

  setMode(mode) {
    if (this.mode === mode) return false;
    // Local navigation is unrestricted; make the safe handoff into orbit
    // without changing the focus longitude.
    if (mode === "orbit") this.pose.focus = clampOrbitFocus(this.pose.focus);
    this.mode = mode;
    this.blendFrom = this.blend;
    this.blendTarget = mode === "local" ? 1 : 0;
    this.blendStart = performance.now();
    return true;
  }

  // Restore a saved pose (from the URL), clamped to this camera's limits.
  // Set the mode first: orbit keeps the focus away from the poles.
  setPose({ focus, altitudeKm, heading, pitch }) {
    this.pose = {
      focus: {
        latitude: clamp(focus.latitude, -90, 90),
        longitude: normalizedLongitude(focus.longitude)
      },
      altitudeKm: clamp(
        altitudeKm,
        minimumAltitudeKm(this.exaggeration, this.mode),
        19 * this.radiusKm
      ),
      heading: ((heading % 360) + 360) % 360,
      pitch: clamp(pitch, 0, 85)
    };
    if (this.mode === "orbit") this.pose.focus = clampOrbitFocus(this.pose.focus);
  }

  // The altitude switch: descending close to the surface enters local mode,
  // climbing out of it returns to orbit.
  updateAutomaticMode() {
    if (this.mode === "orbit" && this.orbitDistance() < 1.22) this.setMode("local");
    else if (this.mode === "local" && this.pose.altitudeKm > 2600) this.setMode("orbit");
  }

  rotate(dx, dy) {
    this.pose.heading = (this.pose.heading + dx * 0.35 + 360) % 360;
    this.pose.pitch = clamp(this.pose.pitch - dy * 0.25, 0, 85);
  }

  zoom(deltaY, shiftKey) {
    const speed = shiftKey ? 5 : 1;
    this.pose.altitudeKm = clamp(
      this.pose.altitudeKm * Math.exp(deltaY * 0.001 * speed),
      minimumAltitudeKm(this.exaggeration, this.mode),
      19 * this.radiusKm
    );
    this.updateAutomaticMode();
  }

  adjustAltitude(direction, deltaSeconds, shiftKey) {
    const speed = shiftKey ? 5 : 1;
    this.pose.altitudeKm = clamp(
      this.pose.altitudeKm * Math.exp(direction * 0.35 * deltaSeconds * speed),
      minimumAltitudeKm(this.exaggeration, this.mode),
      19 * this.radiusKm
    );
    this.updateAutomaticMode();
  }

  panByPixels(dx, dy, viewportHeight) {
    const kmPerPixel = Math.max(0.02, this.pose.altitudeKm) *
      2 * Math.tan(FOV_Y / 2) / Math.max(1, viewportHeight);
    const heading = radians(this.pose.heading);
    const screenEast = -dx * kmPerPixel;
    const screenNorth = dy * kmPerPixel;
    this.moveFocus(
      screenEast * Math.cos(heading) + screenNorth * Math.sin(heading),
      -screenEast * Math.sin(heading) + screenNorth * Math.cos(heading)
    );
  }

  moveFocus(eastKm, northKm) {
    if (this.mode === "orbit") this.moveOrbitFocus(eastKm, northKm);
    else this.moveLocal(eastKm, northKm);
  }

  moveLocal(eastKm, northKm) {
    const latitude = radians(this.pose.focus.latitude);
    const longitude = radians(this.pose.focus.longitude);
    const angularDistance = Math.hypot(eastKm, northKm) / this.radiusKm;
    if (angularDistance < 1e-12) return;
    const bearing = Math.atan2(eastKm, northKm);
    const nextLatitude = Math.asin(clamp(
      Math.sin(latitude) * Math.cos(angularDistance) +
      Math.cos(latitude) * Math.sin(angularDistance) * Math.cos(bearing),
      -1, 1
    ));
    const nextLongitude = longitude + Math.atan2(
      Math.sin(bearing) * Math.sin(angularDistance) * Math.cos(latitude),
      Math.cos(angularDistance) - Math.sin(latitude) * Math.sin(nextLatitude)
    );
    this.pose.focus.latitude = nextLatitude * 180 / Math.PI;
    this.pose.focus.longitude = ((nextLongitude * 180 / Math.PI + 540) % 360) - 180;
  }

  moveOrbitFocus(eastKm, northKm) {
    const latitude = this.pose.focus.latitude;
    const nextLatitude = clamp(
      latitude + northKm / this.radiusKm * 180 / Math.PI,
      -ORBIT_POLAR_LIMIT_DEGREES,
      ORBIT_POLAR_LIMIT_DEGREES
    );
    // Bounded in latitude/longitude rather than a geodesic endpoint, so
    // poleward motion stops before crossing a pole and reversing longitude.
    const meanLatitude = radians((latitude + nextLatitude) / 2);
    const longitudeScale = Math.max(
      Math.cos(radians(ORBIT_POLAR_LIMIT_DEGREES)),
      Math.cos(meanLatitude)
    );
    const longitudeDelta = eastKm / (this.radiusKm * longitudeScale) * 180 / Math.PI;
    this.pose.focus.latitude = nextLatitude;
    this.pose.focus.longitude = normalizedLongitude(this.pose.focus.longitude + longitudeDelta);
  }

  reset() {
    this.pose = defaultPose();
    this.mode = "orbit";
    this.blendFrom = this.blend;
    this.blendTarget = 0;
    this.blendStart = performance.now();
  }

  describe() {
    const focus = this.pose.focus;
    const where = `focus ${focus.latitude.toFixed(4)}°, ${focus.longitude.toFixed(4)}°`;
    const angles = `H ${this.pose.heading.toFixed(0)}° / P ${this.pose.pitch.toFixed(0)}°`;
    return this.mode === "local"
      ? `Camera: LOCAL · ${where} · ${this.pose.altitudeKm.toFixed(1)} km · ${angles}`
      : `Camera: ORBIT · ${where} · ${this.orbitDistance().toFixed(2)} radii · ${angles}`;
  }

  // Advance the mode blend and build this frame's matrices and lighting.
  frame(aspect) {
    const now = performance.now();
    const step = clamp((now - this.blendStart) / BLEND_MILLISECONDS, 0, 1);
    const eased = step * step * (3 - 2 * step);
    this.blend = this.blendFrom + (this.blendTarget - this.blendFrom) * eased;

    const orbitState = orbitRenderState(this.pose, this.radiusKm);
    const orbitView = lookAt(orbitState.eye, orbitState.target, orbitState.up);
    const orbitMvp = multiply(perspective(FOV_Y, aspect, 0.05, 100), orbitView);

    const localState = localRenderState(this.pose, this.radiusKm);
    const localEyeDistance = length3(localState.eye);
    const localProjection = perspective(
      FOV_Y, aspect,
      Math.max(0.000002, localEyeDistance * 1e-6),
      Math.max(20, localEyeDistance * 1.25 + 10)
    );
    const localMvp = multiply(
      localProjection, lookAt(localState.eye, localState.target, localState.up)
    );

    const frame = focusFrame(this.pose.focus.latitude, this.pose.focus.longitude);
    return {
      orbitMvp,
      localMvp,
      frame,
      localBlend: this.blend,
      keyLight: keyLightDirection(this.pose, frame, this.blend),
      eye: orbitState.eye,
      focusUnit: frame.focus
    };
  }
}

export { EXAGGERATION };
