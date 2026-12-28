// Tests for viewer state in the URL query string.
import test from "node:test";
import assert from "node:assert/strict";
import {
  readViewState, viewStateSearch, VIEW_DEFAULTS,
  baseModeFor, baseColorFor, resolveBaseColor
} from "../js/urlstate.js";

const defaults = () => ({
  ...VIEW_DEFAULTS,
  focus: { ...VIEW_DEFAULTS.focus }
});

test("an empty query gives the defaults", () => {
  assert.deepEqual(readViewState(""), defaults());
  assert.deepEqual(readViewState("?mock=1&n=128"), defaults());
});

test("every field round-trips through the query string", () => {
  const state = {
    mode: "local",
    focus: { latitude: -23.4567, longitude: 142.5 },
    altitudeKm: 123.45,
    heading: 271.5,
    pitch: 12,
    colorMix: 0.35,
    exaggeration: 7.5,
    baseColor: "plate",
    featureLayer: "rift_relief",
    featureMix: 0.2,
    field: "precipitation",
    component: 4
  };
  assert.deepEqual(readViewState(viewStateSearch(state)), state);
});

test("default values are omitted from the query", () => {
  assert.equal(viewStateSearch(VIEW_DEFAULTS), "");
  const search = viewStateSearch({ ...VIEW_DEFAULTS, field: "tas_monthly" });
  assert.equal(new URLSearchParams(search).get("component"), null);
});

test("field and component round-trip and component 0 is omitted", () => {
  const state = { ...defaults(), field: "tas_monthly", component: 7 };
  const search = viewStateSearch(state);
  assert.equal(new URLSearchParams(search).get("field"), "tas_monthly");
  assert.equal(new URLSearchParams(search).get("component"), "7");
  assert.deepEqual(readViewState(search), state);
  const zero = viewStateSearch({ ...defaults(), field: "tas_monthly", component: 0 });
  assert.equal(new URLSearchParams(zero).get("component"), null);
});

test("malformed or negative component falls back to 0", () => {
  for (const raw of ["-1", "abc", "1.5", "", " "]) {
    assert.equal(readViewState(`component=${encodeURIComponent(raw)}`).component, 0, raw);
  }
  assert.equal(readViewState("component=11").component, 11);
});

test("?mock and ?n are preserved, not treated as viewer state", () => {
  const search = viewStateSearch({ ...VIEW_DEFAULTS, colorMix: 0.5 }, "mock=1&n=128");
  const params = new URLSearchParams(search);
  assert.equal(params.get("mock"), "1");
  assert.equal(params.get("n"), "128");
  assert.equal(params.get("color"), "0.5");
});

test("unknown parameters survive a write; managed keys are replaced", () => {
  assert.equal(viewStateSearch(VIEW_DEFAULTS, "lat=10&foo=bar"), "foo=bar");
  const search = viewStateSearch({ ...VIEW_DEFAULTS, mode: "local" }, "lat=10&foo=bar");
  const params = new URLSearchParams(search);
  assert.equal(params.get("lat"), null);
  assert.equal(params.get("foo"), "bar");
  assert.equal(params.get("mode"), "local");
});

test("invalid values fall back to the defaults", () => {
  const state = readViewState(
    "mode=sideways&lat=nan&lon=&alt=-4&heading=abc&pitch=999&color=2&relief=0" +
    "&base=banana&featureMix=x"
  );
  assert.equal(state.mode, "orbit");
  assert.deepEqual(state.focus, { latitude: 0, longitude: 0 });
  assert.equal(state.altitudeKm, 1);
  assert.equal(state.heading, 0);
  assert.equal(state.pitch, 85);
  assert.equal(state.colorMix, 1);
  assert.equal(state.exaggeration, 1);
  assert.equal(state.baseColor, "elevation");
  assert.equal(state.featureMix, 0.8);
});

test("out-of-range values are clamped and angles wrap", () => {
  const state = readViewState(
    "lat=100&lon=540&alt=999999&heading=-90&pitch=-5&color=-1&relief=99&featureMix=5"
  );
  assert.equal(state.focus.latitude, 90);
  assert.equal(state.focus.longitude, -180);
  assert.equal(state.altitudeKm, 19 * 6370);
  assert.equal(state.heading, 270);
  assert.equal(state.pitch, 0);
  assert.equal(state.colorMix, 0);
  assert.equal(state.exaggeration, 30);
  assert.equal(state.featureMix, 1);
});

test("the altitude ceiling follows the planet radius", () => {
  assert.equal(readViewState("alt=999999", { radiusKm: 1000 }).altitudeKm, 19000);
});

test("a feature layer name survives URL encoding", () => {
  const state = { ...defaults(), featureLayer: "fold & thrust" };
  assert.equal(readViewState(viewStateSearch(state)).featureLayer, "fold & thrust");
});

test("base=surface is accepted only when surface is available", () => {
  assert.equal(readViewState("base=surface").baseColor, "elevation");
  assert.equal(
    readViewState("base=surface", { surfaceAvailable: false }).baseColor,
    "elevation"
  );
  assert.equal(
    readViewState("base=surface", { surfaceAvailable: true }).baseColor,
    "surface"
  );
  // The other modes are unaffected by availability.
  for (const baseColor of ["elevation", "crust", "plate"]) {
    assert.equal(readViewState(`base=${baseColor}`).baseColor, baseColor);
    assert.equal(
      readViewState(`base=${baseColor}`, { surfaceAvailable: true }).baseColor,
      baseColor
    );
  }
});

test("surface URL state round-trips only when available", () => {
  const state = { ...defaults(), baseColor: "surface" };
  const available = viewStateSearch(state, "", { surfaceAvailable: true });
  assert.equal(new URLSearchParams(available).get("base"), "surface");
  assert.deepEqual(readViewState(available, { surfaceAvailable: true }), state);
  const unavailable = viewStateSearch(state, "", { surfaceAvailable: false });
  assert.equal(new URLSearchParams(unavailable).get("base"), null);
  assert.equal(readViewState(unavailable, { surfaceAvailable: false }).baseColor, "elevation");
});

test("base mode helpers map the four base colours", () => {
  assert.equal(baseModeFor("elevation"), 0);
  assert.equal(baseModeFor("crust"), 1);
  assert.equal(baseModeFor("plate"), 2);
  assert.equal(baseModeFor("surface"), 3);
  assert.equal(baseModeFor("banana"), 0);
  assert.equal(baseColorFor(3), "surface");
  assert.equal(baseColorFor(99), "elevation");
  assert.equal(resolveBaseColor("surface", false), "elevation");
  assert.equal(resolveBaseColor("surface", true), "surface");
  assert.equal(resolveBaseColor("plate", false), "plate");
});
