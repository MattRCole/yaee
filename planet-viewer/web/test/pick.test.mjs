// Tests for screen-to-globe picking: project a known direction through a
// view-projection matrix, unproject it, and check it round trips.
// Run with: node --test web/test/
import test from "node:test";
import assert from "node:assert/strict";
import {
  angleBetween, focusFrame, geographicAt, invertMatrix4, lookAt, multiply,
  perspective, projectPoint, unitAt, unprojectDirection
} from "../js/math.js";
import { Camera, localPointToGeographic, pickPosition } from "../js/camera.js";

const aspect = 16 / 9;

function viewProjection(eye) {
  return multiply(
    perspective(Math.PI / 4, aspect, 0.05, 100),
    lookAt(eye, [0, 0, 0], [0, 1, 0])
  );
}

test("a visible direction round trips through project and unproject", () => {
  const mvp = viewProjection([0, 0, 2.2]);
  const inverse = invertMatrix4(mvp);
  assert.ok(inverse, "the view-projection matrix is invertible");
  // Directions within the sphere's angular radius as seen from the eye.
  for (const direction of [unitAt(90, 0), unitAt(70, 20), unitAt(75, -140), unitAt(65, 90)]) {
    const ndc = projectPoint(mvp, direction);
    assert.ok(ndc, "the direction is in front of the eye");
    const picked = unprojectDirection(inverse, ndc.x, ndc.y);
    assert.ok(picked, "the ray hits the sphere");
    assert.ok(
      angleBetween(direction, picked) < 1e-6,
      `expected ${direction}, got ${picked}`
    );
  }
});

test("the inverse of a singular matrix is null", () => {
  assert.equal(invertMatrix4(new Float32Array(16)), null);
});

test("a ray past the sphere returns null", () => {
  const inverse = invertMatrix4(viewProjection([0, 0, 10]));
  assert.equal(unprojectDirection(inverse, 1, 1), null);
});

test("geographicAt is the inverse of unitAt", () => {
  for (const [latitude, longitude] of [[0, 0], [12.5, -45.25], [-89, 179], [45, 180]]) {
    const position = geographicAt(unitAt(latitude, longitude));
    assert.ok(Math.abs(position.latitude - latitude) < 1e-9);
    const difference = Math.abs(position.longitude - longitude);
    assert.ok(Math.min(difference, 360 - difference) < 1e-9);
  }
});

test("a picked point reprojects to the same screen point", () => {
  const camera = new Camera(6370);
  camera.pose.focus = { latitude: 20, longitude: -30 };
  const frame = camera.frame(aspect);
  // The default pose looks at the focus almost tangentially, so only the
  // screen centre is guaranteed to hit the globe.
  const position = pickPosition(frame, 0, 0);
  assert.ok(position, "the centre of the view picks a point");
  const ndc = projectPoint(frame.orbitMvp, unitAt(position.latitude, position.longitude));
  assert.ok(Math.abs(ndc.x) < 1e-4, `x ${ndc.x}`);
  assert.ok(Math.abs(ndc.y) < 1e-4, `y ${ndc.y}`);
});

test("a local tangent point maps back to the focus and its bearings", () => {
  const frame = focusFrame(10, 20);
  const centre = localPointToGeographic(frame, 0, 0);
  assert.ok(Math.abs(centre.latitude - 10) < 1e-9);
  assert.ok(Math.abs(centre.longitude - 20) < 1e-9);

  const east = localPointToGeographic(frame, 0.01, 0);
  assert.ok(
    Math.abs(angleBetween(unitAt(east.latitude, east.longitude), frame.focus) - 0.01) < 1e-9
  );
  assert.ok(east.longitude > 20, "east moves the longitude up");

  const north = localPointToGeographic(frame, 0, 0.01);
  assert.ok(north.latitude > 10, "north moves the latitude up");
});
