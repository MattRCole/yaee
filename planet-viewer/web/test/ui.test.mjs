// Tests for the field select's grouping.
import test from "node:test";
import assert from "node:assert/strict";
import {
  FIELD_GROUPS, groupAttributes, FEATURE_GROUPS, groupLayers, groupColorEntries,
  componentLabels, hasComponentControl, resolveComponent,
  SURFACE_OPTION, syncBaseColorOptions
} from "../js/ui.js";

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
  assert.ok(FIELD_GROUPS.includes("Weather"));
});

test("componentLabels uses component_names and falls back to 1..N", () => {
  const names = [
    "Jan", "Feb", "Mar", "Apr", "May", "Jun",
    "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"
  ];
  const monthly = {
    name: "tas_monthly", unit: "K", min: 0, max: 1, log: false,
    components: 12, component_names: names, group: "Weather"
  };
  assert.deepEqual(componentLabels(monthly), names);
  assert.deepEqual(componentLabels({ ...monthly, component_names: undefined }),
    Array.from({ length: 12 }, (_, index) => String(index + 1)));
  assert.equal(hasComponentControl(monthly), true);
  assert.equal(resolveComponent(monthly, 5), 5);
  assert.equal(resolveComponent(monthly, 12), 0);
  assert.equal(resolveComponent(monthly, -1), 0);
});

test("scalar and missing attributes have no component control", () => {
  const scalar = attribute("elevation", "Geology");
  assert.deepEqual(componentLabels(scalar), []);
  assert.deepEqual(componentLabels({ ...scalar, components: 1 }), []);
  assert.equal(hasComponentControl(scalar), false);
  assert.equal(resolveComponent(scalar, 5), 0);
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

function fakeSelect(initialValues = []) {
  const select = {
    options: [],
    append(option) {
      option.remove = () => {
        const index = this.options.indexOf(option);
        if (index >= 0) this.options.splice(index, 1);
      };
      this.options.push(option);
    }
  };
  for (const value of initialValues) {
    select.append({ value, textContent: value, hidden: value === "surface" });
  }
  return select;
}

test("syncBaseColorOptions adds, shows, and removes the Surface option", () => {
  const realDocument = globalThis.document;
  globalThis.document = {
    createElement() {
      return { value: "", textContent: "", hidden: false };
    }
  };
  try {
    const hiddenOption = fakeSelect(["elevation", "surface"]);
    const shown = syncBaseColorOptions(hiddenOption, true);
    assert.equal(shown.value, "surface");
    assert.equal(shown.hidden, false);
    assert.equal(hiddenOption.options.length, 2);

    const removed = syncBaseColorOptions(hiddenOption, false);
    assert.equal(removed, null);
    assert.deepEqual(hiddenOption.options.map(option => option.value), ["elevation"]);

    const added = syncBaseColorOptions(hiddenOption, true);
    assert.equal(added.value, SURFACE_OPTION.value);
    assert.equal(added.textContent, SURFACE_OPTION.label);
    assert.deepEqual(hiddenOption.options.map(option => option.value), ["elevation", "surface"]);
  } finally {
    globalThis.document = realDocument;
  }
});

test("groupColorEntries merges layers and fields without duplicate groups", () => {
  const infos = new Map([["ocean_ridge", { group: "Plate boundaries" }]]);
  const grouped = groupColorEntries(
    [{ type: "ocean_ridge" }],
    infos,
    [
      { name: "precipitation", unit: "mm", group: "Weather" },
      { name: "eroded_elevation", unit: "km", group: "Erosion" },
      { name: "mystery", unit: "", group: "Nowhere" }
    ]
  );
  assert.deepEqual(
    grouped.map(([label]) => label),
    ["Plate boundaries", "Weather", "Erosion", "Other"]
  );
  assert.deepEqual(
    grouped[0][1][0],
    { kind: "layer", value: "ocean_ridge", text: "ocean_ridge" }
  );
  assert.equal(grouped[1][1][0].kind, "field");
  assert.equal(grouped[1][1][0].text, "precipitation (mm)");
  assert.equal(grouped[3][1][0].value, "mystery");
});
