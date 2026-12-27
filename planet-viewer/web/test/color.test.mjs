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

test("weather ramps exist", () => {
  for (const name of ["pressure", "solar", "longwave", "cloud"]) {
    assert.ok(FIELD_RAMPS[name], name);
    assert.equal(FIELD_RAMPS[name].length, 5, name);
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

test("fieldRamp maps weather base names and their aggregation suffixes", () => {
  const expected = {
    temperature_c: "thermal", tas: "thermal", ts: "thermal", ta: "thermal",
    precipitation: "water", precipitation_mm_per_year: "water", pr: "water",
    runoff: "water", evspsbl: "water", mrso: "water", snd: "water",
    rain_shadow: "shadow",
    ua: "diverging", va: "diverging", hfss: "diverging", hfls: "diverging",
    ps: "pressure",
    rsds: "solar", rsdt: "solar", rsus: "solar", rsut: "solar",
    rlut: "longwave", rlds: "longwave", rlus: "longwave",
    hus: "cloud", cl: "cloud", siconc: "cloud", albedo: "cloud"
  };
  const suffixes = ["", "_monthly", "_lowest_monthly", "_annual", "_lowest_annual"];
  for (const [base, ramp] of Object.entries(expected)) {
    for (const suffix of suffixes) {
      assert.equal(fieldRamp(`${base}${suffix}`), ramp, `${base}${suffix}`);
    }
  }
});

test("fieldRamp strips aggregation suffixes from non-weather fields too", () => {
  assert.equal(fieldRamp("drainage_area_monthly"), "water");
  assert.equal(fieldRamp("eroded_elevation_annual"), "terrain");
});

test("classColor walks distinct hues", () => {
  const first = classColor(0);
  const second = classColor(1);
  assert.notDeepEqual(first, second);
  for (const color of [first, second]) {
    for (const value of color) assert.ok(value >= 0 && value <= 1);
  }
});
