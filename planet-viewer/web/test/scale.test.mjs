// Tests for the distance bar's length choice.
import test from "node:test";
import assert from "node:assert/strict";
import { niceLength } from "../js/scale.js";

test("niceLength picks round distances by zoom", () => {
  assert.equal(niceLength(5), 500);      // 600 km target
  assert.equal(niceLength(1), 100);      // 120 km target
  assert.equal(niceLength(0.01), 1);     // 1.2 km target
  assert.equal(niceLength(0.001), 0.1);  // 120 m target
  assert.equal(niceLength(0.0001), 0.01); // 12 m target
});
