// Tests for preset import and export.
import test from "node:test";
import assert from "node:assert/strict";
import { readPreset, writePreset } from "../js/preset.js";

const layers = [
  { type: "fold_belt", enabled: true, weight: 1, seed: 5, params: { amplitude_km: 2 } }
];

test("readPreset accepts a preset object", () => {
  const preset = readPreset(JSON.stringify({ name: "young", description: "d", layers }));
  assert.equal(preset.name, "young");
  assert.equal(preset.description, "d");
  assert.deepEqual(preset.layers, layers);
});

test("readPreset accepts a bare stack array", () => {
  const preset = readPreset(JSON.stringify(layers));
  assert.equal(preset.name, "");
  assert.deepEqual(preset.layers, layers);
});

test("readPreset rejects a layer without a type", () => {
  assert.throws(() => readPreset(JSON.stringify([{ weight: 1 }])), /layer 0 has no type/);
});

test("readPreset rejects non-JSON and non-presets", () => {
  assert.throws(() => readPreset("not json"), /not JSON/);
  assert.throws(() => readPreset(JSON.stringify({ name: "x" })), /not a preset/);
});

test("writePreset round-trips through readPreset", () => {
  const text = writePreset({ name: "a", description: "b", layers });
  assert.deepEqual(readPreset(text), { name: "a", description: "b", layers });
  assert.ok(text.endsWith("\n"));
});
