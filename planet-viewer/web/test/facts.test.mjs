// Tests for /facts payload parsing and the mock stand-in.
// Run with: node --test web/test/
import test from "node:test";
import assert from "node:assert/strict";
import {
  featureLabel, fetchFacts, mockFacts, normalizeFacts
} from "../js/facts.js";

const protocolPayload = [{
  id: "andean_belt#123456",
  feature: "andean_belt",
  lat: -12.3, lon: 45.6,
  radius_km: 812.4, area_km2: 1234567,
  dz_min_km: 0.02, dz_max_km: 1.8, dz_mean_km: 0.7,
  influence_max: 0.95
}];

test("normalizeFacts keeps the protocol fields", () => {
  const [fact] = normalizeFacts(protocolPayload);
  assert.equal(fact.id, "andean_belt#123456");
  assert.equal(fact.feature, "andean_belt");
  assert.equal(fact.lat, -12.3);
  assert.equal(fact.lon, 45.6);
  assert.equal(fact.radius_km, 812.4);
  assert.equal(fact.area_km2, 1234567);
  assert.equal(fact.dz_min_km, 0.02);
  assert.equal(fact.dz_max_km, 1.8);
  assert.equal(fact.dz_mean_km, 0.7);
  assert.equal(fact.influence_max, 0.95);
  assert.equal(fact.influence_here, null, "an older server's fact has no influence_here");
});

test("normalizeFacts keeps influence_here when the server sends it", () => {
  const [fact] = normalizeFacts([{ ...protocolPayload[0], influence_here: 0.42 }]);
  assert.equal(fact.influence_here, 0.42);
});

test("normalizeFacts rejects a malformed payload", () => {
  assert.throws(() => normalizeFacts({ facts: [] }), /not an array/);
  assert.throws(() => normalizeFacts([null]), /not an object/);
  assert.throws(() => normalizeFacts([7]), /not an object/);
});

test("fetchFacts requests the point and returns the parsed array", async () => {
  const original = globalThis.fetch;
  const calls = [];
  globalThis.fetch = async url => {
    calls.push(url);
    return { ok: true, json: async () => protocolPayload };
  };
  try {
    const facts = await fetchFacts("/facts", 12.5, -45.25);
    assert.deepEqual(calls, ["/facts?lat=12.500000&lon=-45.250000"]);
    assert.equal(facts.length, 1);
    assert.equal(facts[0].feature, "andean_belt");
  } finally {
    globalThis.fetch = original;
  }
});

test("fetchFacts rejects on an HTTP error", async () => {
  const original = globalThis.fetch;
  globalThis.fetch = async () => ({ ok: false, status: 500 });
  try {
    await assert.rejects(fetchFacts("/facts", 0, 0), /HTTP 500/);
  } finally {
    globalThis.fetch = original;
  }
});

test("mockFacts is deterministic and clearly synthetic", () => {
  const sea = mockFacts(10, 20, -1);
  const again = mockFacts(10, 20, -1);
  assert.deepEqual(sea, again);
  assert.equal(sea.length, 1);
  for (const fact of sea) {
    assert.match(fact.feature, /^mock_/);
    assert.match(featureLabel(fact.feature), /^Mock /);
    assert.ok(fact.influence_here <= fact.influence_max);
  }
  const land = mockFacts(10, 20, 2.5);
  assert.equal(land.length, 2, "land adds an orogeny");
  assert.ok(land[1].dz_max_km > land[0].dz_max_km);
});

test("featureLabel names known layers and falls back to words", () => {
  assert.equal(featureLabel("ocean_ridge"), "Ocean ridge");
  assert.equal(featureLabel("himalayan_belt"), "Himalayan belt");
  assert.equal(featureLabel("new_layer"), "New layer");
  assert.equal(featureLabel(""), "Unknown feature");
});
