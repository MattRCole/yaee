// Tests for the live stack client.
import test from "node:test";
import assert from "node:assert/strict";
import { fetchStack, putStack, fetchLayers } from "../js/stack.js";

const layers = [{ type: "rift_relief", enabled: true, weight: 0.5 }];

test("fetchStack reads the stack", async () => {
  const calls = [];
  globalThis.fetch = async (url, options) => {
    calls.push({ url, options });
    return { ok: true, json: async () => layers, text: async () => "" };
  };
  assert.deepEqual(await fetchStack(), layers);
  assert.equal(calls[0].url, "/stack");
});

test("putStack sends the layers as a PUT", async () => {
  const calls = [];
  globalThis.fetch = async (url, options) => {
    calls.push({ url, options });
    return { ok: true, json: async () => layers, text: async () => "" };
  };
  await putStack(layers);
  assert.equal(calls[0].url, "/stack");
  assert.equal(calls[0].options.method, "PUT");
  assert.deepEqual(JSON.parse(calls[0].options.body), layers);
});

test("a failed request reports the status and body", async () => {
  globalThis.fetch = async () => ({ ok: false, status: 400, text: async () => "bad layer" });
  await assert.rejects(putStack(layers), /400 bad layer/);
});

test("fetchLayers reads the registry metadata", async () => {
  const calls = [];
  const infos = [{ type: "fold_belt", params: [{ name: "amplitude_km" }] }];
  globalThis.fetch = async (url, options) => {
    calls.push({ url, options });
    return { ok: true, json: async () => infos, text: async () => "" };
  };
  assert.deepEqual(await fetchLayers(), infos);
  assert.equal(calls[0].url, "/layers");
});
