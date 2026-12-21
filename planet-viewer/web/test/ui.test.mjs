// Tests for the field select's grouping.
import test from "node:test";
import assert from "node:assert/strict";
import { FIELD_GROUPS, groupAttributes } from "../js/ui.js";

const attribute = (name, group) => ({ name, unit: "", min: 0, max: 1, log: false, group });

test("groupAttributes keeps the fixed group order and drops empty groups", () => {
  const attributes = [
    attribute("runoff", "Climate"),
    attribute("elevation", "Surface"),
    attribute("mystery", "No Such Group"),
    attribute("uplift", "Rates")
  ];
  const grouped = groupAttributes(attributes);
  assert.deepEqual(grouped.map(([label]) => label), ["Surface", "Rates", "Climate", "Other"]);
  assert.deepEqual(grouped[3][1].map(a => a.name), ["mystery"]);
});

test("groupAttributes preserves the server's order within a group", () => {
  const attributes = [
    attribute("precipitation", "Climate"),
    attribute("temperature_c", "Climate"),
    attribute("runoff", "Climate")
  ];
  const [, climate] = groupAttributes(attributes).find(([label]) => label === "Climate");
  assert.deepEqual(climate.map(a => a.name), ["precipitation", "temperature_c", "runoff"]);
});

test("every field group is listed once in FIELD_GROUPS", () => {
  assert.equal(new Set(FIELD_GROUPS).size, FIELD_GROUPS.length);
  assert.ok(FIELD_GROUPS.includes("Other"));
});
