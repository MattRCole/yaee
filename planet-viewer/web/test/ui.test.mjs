// Tests for the field select's grouping.
import test from "node:test";
import assert from "node:assert/strict";
import { FIELD_GROUPS, groupAttributes } from "../js/ui.js";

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
