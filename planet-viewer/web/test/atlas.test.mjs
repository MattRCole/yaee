// Tests for the color atlas helpers.
import test from "node:test";
import assert from "node:assert/strict";
import {
  formatValue, ticks, gradientCss, alphaGradientCss, fieldTitle,
  unitOptions, convertValue, convertTicks
} from "../js/atlas.js";

test("formatValue is compact and keeps a sign", () => {
  assert.equal(formatValue(0), "0");
  assert.equal(formatValue(1500), "1.5k");
  assert.equal(formatValue(2_500_000), "2.5M");
  assert.equal(formatValue(3.4), "3.4");
  assert.equal(formatValue(-3.4), "-3.4");
  assert.equal(formatValue(0.05), "0.05");
  assert.equal(formatValue(0.005), "5.0e-3");
});

test("ticks are linear or geometric", () => {
  assert.deepEqual(ticks({ min: 0, max: 10, log: false }), [0, 5, 10]);
  const [, mid, max] = ticks({ min: 0, max: 100, log: true });
  assert.ok(mid > 5 && mid < 15, `mid = ${mid}`);
  assert.equal(max, 100);
});

test("fieldTitle names the field, unit, and selected component", () => {
  const info = { name: "tas_monthly", unit: "K" };
  assert.equal(fieldTitle(info), "tas_monthly (K)");
  assert.equal(fieldTitle(info, "Jan"), "tas_monthly (K) · Jan");
  assert.equal(fieldTitle(info, "Jan", "°F"), "tas_monthly (°F) · Jan");
  assert.equal(fieldTitle({ name: "elevation", unit: "" }), "elevation");
  assert.equal(fieldTitle({ name: "elevation", unit: "" }, "Jan"), "elevation · Jan");
});

test("unitOptions uses alternate_units and filters invalid entries", () => {
  const info = {
    unit: "K",
    alternate_units: [
      { unit: "°C", scale: 1.0, offset: -273.15 },
      { unit: "°F", scale: 1.8, offset: -459.67 },
      { unit: "bad-scale", scale: 0, offset: 0 },
      { unit: "bad-offset", scale: 1, offset: Infinity },
      { unit: "", scale: 1, offset: 0 },
      { unit: "K", scale: 1, offset: 0 }
    ]
  };
  assert.deepEqual(unitOptions(info).map(option => option.unit), ["K", "°C", "°F"]);
  assert.equal(unitOptions(info)[0].native, true);
  assert.deepEqual(unitOptions({ unit: "mm/year" }), [
    { unit: "mm/year", scale: 1, offset: 0, native: true }
  ]);
  assert.deepEqual(
    unitOptions({ unit: "°C", alternate_units: [{ unit: "°F", scale: 1.8, offset: 32 }] })
      .map(option => option.unit),
    ["°C", "°F"]
  );
});

test("convertTicks converts min, middle, and max", () => {
  const close = (got, want) => {
    assert.ok(Math.abs(got - want) < 1e-9, `${got} vs ${want}`);
  };
  const kelvin = { min: 273.15, max: 283.15, log: false };
  const celsius = { unit: "°C", scale: 1.0, offset: -273.15 };
  const fahrenheit = { unit: "°F", scale: 1.8, offset: -459.67 };
  const kToC = convertTicks(kelvin, celsius);
  const kToF = convertTicks(kelvin, fahrenheit);
  for (const [got, want] of kToC.map((v, i) => [v, [0, 5, 10][i]])) close(got, want);
  for (const [got, want] of kToF.map((v, i) => [v, [32, 41, 50][i]])) close(got, want);
  const cToF = convertTicks(
    { min: -40, max: 100, log: false }, { unit: "°F", scale: 1.8, offset: 32 }
  );
  for (const [got, want] of cToF.map((v, i) => [v, [-40, 86, 212][i]])) close(got, want);
  close(convertValue(273.15, celsius), 0);
});

test("gradientCss lists the stops in order", () => {
  assert.equal(
    gradientCss([[0, 0, 0], [1, 1, 1]]),
    "linear-gradient(to right, rgb(0 0 0), rgb(255 255 255))"
  );
  assert.equal(
    alphaGradientCss([1, 0, 0]),
    "linear-gradient(to right, rgb(255 0 0 / 0), rgb(255 0 0 / 1))"
  );
});
