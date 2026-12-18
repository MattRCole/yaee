// Tests for the solo (highlight) logic.
import test from "node:test";
import assert from "node:assert/strict";
import {
  readSession, restoredSession, soloStack, soloedType, toggleSolo
} from "../js/solo.js";

// A stack with every shape a layer can have: a weight, a mode, a seed, params,
// and one layer already disabled.
const sample = () => [
  { type: "ridge", enabled: true, weight: 1, mode: "add", seed: 1, params: { scale: 2 } },
  { type: "trench", enabled: true, weight: 0.5, seed: 2 },
  { type: "basin", enabled: false, weight: 0, seed: 3 }
];

test("soloedType finds the only enabled layer", () => {
  const layers = sample();
  assert.equal(soloedType(layers), null);
  assert.equal(soloedType(soloStack(layers, "trench")), "trench");
});

test("soloedType rejects stacks that are not a solo", () => {
  assert.equal(soloedType([]), null);
  assert.equal(soloedType([{ type: "ridge", enabled: true }]), null);
  assert.equal(soloedType(sample().map(layer => ({ ...layer, enabled: false }))), null);
  assert.equal(soloedType(sample().map(layer => ({ ...layer, enabled: true }))), null);
});

test("soloStack enables only the named layer and leaves the rest intact", () => {
  const layers = sample();
  const soloed = soloStack(layers, "basin");
  assert.deepEqual(soloed.map(layer => layer.enabled), [false, false, true]);
  // Weights, modes, seeds and params are kept: a solo disables, it does not mute.
  assert.deepEqual(soloed.map(layer => layer.weight), [1, 0.5, 0]);
  assert.equal(soloed[0].mode, "add");
  assert.deepEqual(soloed[0].params, { scale: 2 });
  // The input is untouched and the result is a fresh array of fresh layers.
  assert.deepEqual(layers, sample());
  assert.notEqual(soloed, layers);
  assert.notEqual(soloed[0], layers[0]);
});

test("a solo remembers the stack and the feature selection", () => {
  const layers = sample();
  const next = toggleSolo(null, layers, "basin", "ridge");
  assert.equal(next.changed, true);
  assert.equal(next.featureLayer, "ridge");
  assert.equal(next.session.type, "ridge");
  assert.deepEqual(next.session.layers, layers);
  assert.equal(next.session.featureLayer, "basin");
  assert.deepEqual(next.layers, soloStack(layers, "ridge"));
});

test("un-highlighting restores the remembered stack exactly", () => {
  const layers = sample();
  const solo = toggleSolo(null, layers, "basin", "ridge");
  const back = toggleSolo(solo.session, solo.layers, "ridge", "ridge");
  assert.equal(back.changed, true);
  assert.equal(back.session, null);
  assert.deepEqual(back.layers, layers);
  assert.equal(back.featureLayer, "basin");
});

test("highlighting another feature switches the solo and keeps the memory", () => {
  const layers = sample();
  const first = toggleSolo(null, layers, "basin", "ridge");
  const second = toggleSolo(first.session, first.layers, "ridge", "trench");
  assert.equal(second.session.type, "trench");
  assert.deepEqual(second.session.layers, layers);
  assert.deepEqual(second.layers, soloStack(layers, "trench"));
  const back = toggleSolo(second.session, second.layers, "trench", "trench");
  assert.deepEqual(back.layers, layers);
  assert.equal(back.featureLayer, "basin");
});

test("an unknown type changes nothing", () => {
  const layers = sample();
  const next = toggleSolo(null, layers, "ridge", "nope");
  assert.equal(next.changed, false);
  assert.equal(next.session, null);
  assert.equal(next.layers, layers);
  assert.equal(next.featureLayer, "ridge");
});

test("the remembered stack is a copy, not the live stack", () => {
  const layers = sample();
  const solo = toggleSolo(null, layers, "", "ridge");
  // Edits made while soloed touch the live stack only.
  solo.layers[0] = { ...solo.layers[0], weight: 7 };
  const back = toggleSolo(solo.session, solo.layers, "ridge", "ridge");
  assert.equal(back.layers[0].weight, 1);
});

test("a stored session is accepted only while the stack is still its solo", () => {
  const layers = sample();
  const stored = { layers, featureLayer: "basin", type: "ridge" };
  assert.deepEqual(
    restoredSession(stored, soloStack(layers, "ridge")),
    { layers, featureLayer: "basin", type: "ridge" }
  );
  // The stack changed since: no longer a solo, another solo, another shape.
  assert.equal(restoredSession(stored, layers), null);
  assert.equal(restoredSession(stored, soloStack(layers, "trench")), null);
  assert.equal(restoredSession(stored, soloStack(layers.slice(1), "trench")), null);
});

test("a malformed stored session is rejected", () => {
  const soloed = soloStack(sample(), "ridge");
  assert.equal(restoredSession(null, soloed), null);
  assert.equal(restoredSession("nope", soloed), null);
  assert.equal(restoredSession({ type: "ridge" }, soloed), null);
  assert.equal(
    restoredSession({ layers: sample(), featureLayer: 7, type: "ridge" }, soloed), null
  );
});

test("readSession parses text and rejects garbage", () => {
  const soloed = soloStack(sample(), "ridge");
  assert.equal(readSession("", soloed), null);
  assert.equal(readSession("{", soloed), null);
  const text = JSON.stringify({ layers: sample(), featureLayer: "", type: "ridge" });
  assert.deepEqual(readSession(text, soloed), {
    layers: sample(), featureLayer: "", type: "ridge"
  });
});
