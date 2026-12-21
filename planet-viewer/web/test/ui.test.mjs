// Tests for the field select's grouping.
import test from "node:test";
import assert from "node:assert/strict";
import { FIELD_GROUPS, groupAttributes, FEATURE_GROUPS, groupLayers } from "../js/ui.js";

const attribute = (name, group) => ({ name, unit: "", min: 0, max: 1, log: false, group });

test("groupAttributes keeps the fixed group order and drops empty groups", () => {
  const attributes = [
    attribute("runoff", "Weather"),
    attribute("elevation", "Geology"),
    attribute("mystery", "No Such Group"),
    attribute("eroded_elevation", "Erosion")
  ];
  const grouped = groupAttributes(attributes);
  assert.deepEqual(grouped.map(([label]) => label), ["Geology", "Weather", "Erosion", "Other"]);
  assert.deepEqual(grouped[3][1].map(a => a.name), ["mystery"]);
});

test("groupAttributes preserves the server's order within a group", () => {
  const attributes = [
    attribute("precipitation", "Weather"),
    attribute("temperature_c", "Weather"),
    attribute("runoff", "Weather")
  ];
  const [, weather] = groupAttributes(attributes).find(([label]) => label === "Weather");
  assert.deepEqual(weather.map(a => a.name), ["precipitation", "temperature_c", "runoff"]);
});

test("every field group is listed once in FIELD_GROUPS", () => {
  assert.equal(new Set(FIELD_GROUPS).size, FIELD_GROUPS.length);
  assert.ok(FIELD_GROUPS.includes("Other"));
});

test("groupLayers groups by the registry's family and keeps stack order", () => {
  const infos = new Map([
    ["ocean_ridge", { group: "Plate boundaries" }],
    ["arc_volcanoes", { group: "Volcanism" }],
    ["caldera", { group: "Volcanism" }],
    ["mystery", { group: "No Such Group" }]
  ]);
  const layers = ["ocean_ridge", "arc_volcanoes", "mystery", "caldera"]
    .map(type => ({ type }));
  const grouped = groupLayers(layers, infos);
  assert.deepEqual(
    grouped.map(([label]) => label),
    ["Plate boundaries", "Volcanism", "Other"]
  );
  assert.deepEqual(
    grouped[1][1].map(layer => layer.type),
    ["arc_volcanoes", "caldera"]
  );
});

test("groupLayers without metadata puts everything in Other", () => {
  const grouped = groupLayers([{ type: "caldera" }]);
  assert.deepEqual(grouped.map(([label]) => label), ["Other"]);
  assert.ok(FEATURE_GROUPS.includes("Other"));
});
