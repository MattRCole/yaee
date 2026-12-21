// Tests for the field ramps.
import test from "node:test";
import assert from "node:assert/strict";
import { FIELD_RAMPS, fieldRamp, classColor } from "../js/color.js";

test("every field ramp has five valid stops", () => {
  for (const [name, stops] of Object.entries(FIELD_RAMPS)) {
    assert.equal(stops.length, 5, name);
    for (const stop of stops) {
      assert.equal(stop.length, 3, name);
      for (const value of stop) assert.ok(value >= 0 && value <= 1, name);
    }
  }
});

test("fieldRamp maps known fields to their palette", () => {
  assert.equal(fieldRamp("temperature_c"), "thermal");
  assert.equal(fieldRamp("rain_shadow"), "shadow");
  assert.equal(fieldRamp("precipitation"), "water");
  assert.equal(fieldRamp("drainage_area"), "water");
  assert.equal(fieldRamp("soil_depth"), "earth");
  assert.equal(fieldRamp("hillslope_change_km"), "diverging");
  assert.equal(fieldRamp("fluvial_erosion_km"), "erosion");
  assert.equal(fieldRamp("eroded_elevation"), "terrain");
  assert.equal(fieldRamp("something_new"), "terrain");
});

test("classColor walks distinct hues", () => {
  const first = classColor(0);
  const second = classColor(1);
  assert.notDeepEqual(first, second);
  for (const color of [first, second]) {
    for (const value of color) assert.ok(value >= 0 && value <= 1);
  }
});
