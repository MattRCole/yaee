// Tests for the color atlas helpers.
import test from "node:test";
import assert from "node:assert/strict";
import {
  formatValue, ticks, gradientCss, alphaGradientCss, fieldTitle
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
  assert.equal(fieldTitle({ name: "elevation", unit: "" }), "elevation");
  assert.equal(fieldTitle({ name: "elevation", unit: "" }, "Jan"), "elevation · Jan");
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
