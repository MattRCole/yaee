// SPDX-License-Identifier: AGPL-3.0-or-later

// The color atlas: a small box on the right of the screen that explains the
// colors of the selected color layer. A field shows its palette with real
// values; a feature layer shows its color, its influence range, and its class
// swatches.

import { classColor, cssColor, parseSurface } from "./color.js";

// formatValue writes a number compactly: 1.2M, 15.0k, 3.4, 0.05, 5.0e-3.
export function formatValue(v) {
  const abs = Math.abs(v);
  if (abs >= 1e6) return `${(v / 1e6).toFixed(abs >= 1e7 ? 0 : 1)}M`;
  if (abs >= 1e3) return `${(v / 1e3).toFixed(abs >= 1e4 ? 0 : 1)}k`;
  if (abs >= 1) return v.toFixed(1);
  if (abs >= 0.01) return v.toFixed(2);
  if (abs === 0) return "0";
  return v.toExponential(1);
}

// ticks returns the labelled values of a field, low to high: the minimum, a
// middle (geometric on a log scale), and the maximum.
export function ticks({ min, max, log }) {
  if (log && min >= 0 && max > min) {
    const mid = Math.expm1((Math.log1p(min) + Math.log1p(max)) / 2);
    return [min, mid, max];
  }
  return [min, (min + max) / 2, max];
}

// gradientCss returns a left-to-right CSS gradient over a ramp's stops.
export function gradientCss(stops) {
  return `linear-gradient(to right, ${stops.map(cssColor).join(", ")})`;
}

// alphaGradientCss fades one color from transparent to opaque.
export function alphaGradientCss(rgb) {
  const channel = value => Math.round(Math.max(0, Math.min(1, value)) * 255);
  const [r, g, b] = rgb.map(channel);
  return `linear-gradient(to right, rgb(${r} ${g} ${b} / 0), rgb(${r} ${g} ${b} / 1))`;
}

// fieldTitle is the atlas heading for a field, with an optional selected
// component (month) appended after the field name and unit. The optional
// displayUnit overrides the native info.unit for display-only conversions.
export function fieldTitle(info, componentName = "", displayUnit = info.unit) {
  const base = displayUnit ? `${info.name} (${displayUnit})` : info.name;
  return componentName ? `${base} · ${componentName}` : base;
}

// unitOptions returns the native unit followed by the attribute's valid
// alternate_units from /meta. Each option is {unit, scale, offset, native}.
export function unitOptions(info) {
  const nativeUnit = typeof info?.unit === "string" ? info.unit : "";
  const options = [{ unit: nativeUnit, scale: 1, offset: 0, native: true }];
  const seen = new Set([nativeUnit]);
  const alternates = Array.isArray(info?.alternate_units) ? info.alternate_units : [];
  for (const alt of alternates) {
    if (!alt || typeof alt.unit !== "string" || alt.unit.trim() === "") continue;
    if (seen.has(alt.unit)) continue;
    if (!Number.isFinite(alt.scale) || alt.scale <= 0) continue;
    if (!Number.isFinite(alt.offset)) continue;
    seen.add(alt.unit);
    options.push({ unit: alt.unit, scale: alt.scale, offset: alt.offset, native: false });
  }
  return options;
}

// convertValue applies one unit conversion: value*scale + offset.
export function convertValue(value, conversion) {
  return value * conversion.scale + conversion.offset;
}

// convertTicks returns the field's labelled values converted to the given
// unit, keeping their order (scale is positive).
export function convertTicks(info, conversion) {
  return ticks(info).map(value => convertValue(value, conversion));
}

// SURFACE_THRESHOLD_FIELDS is the atlas's order and wording for the live
// Surface thresholds. Unknown keys returned by /meta are appended.
export const SURFACE_THRESHOLD_FIELDS = Object.freeze([
  { key: "ice_max_warm_month_c", label: "Ice: warmest month", unit: "°C" },
  { key: "tundra_max_warm_month_c", label: "Tundra: warmest month", unit: "°C" },
  { key: "alpine_min_elevation_km", label: "Alpine: min elevation", unit: "km" },
  { key: "desert_max_aridity_index", label: "Desert: max aridity", unit: "" },
  { key: "shrubland_max_aridity_index", label: "Shrubland: max aridity", unit: "" },
  {
    key: "boreal_max_annual_temperature_c",
    label: "Boreal forest: max annual temperature",
    unit: "°C"
  },
  {
    key: "tropical_min_warm_month_c",
    label: "Tropical forest: min warm month",
    unit: "°C"
  },
  { key: "forest_min_aridity_index", label: "Forest: min aridity", unit: "" },
  { key: "pet_coefficient_mm_per_c", label: "PET coefficient", unit: "mm/°C" },
  { key: "river_min_drainage_km2", label: "River: min drainage area", unit: "km²" },
  { key: "lake_min_depth_km", label: "Lake: min depth", unit: "km" }
]);

// surfaceThresholdRows turns /meta's surface member into labelled threshold
// rows, reading meta.surface.thresholds plus the two top-level min fields.
export function surfaceThresholdRows(surface) {
  if (!surface || typeof surface !== "object") return [];
  const thresholds =
    surface.thresholds && typeof surface.thresholds === "object" &&
    !Array.isArray(surface.thresholds)
      ? surface.thresholds
      : {};
  const rows = [];
  const seen = new Set();
  for (const field of SURFACE_THRESHOLD_FIELDS) {
    let value;
    if (field.key === "river_min_drainage_km2") value = surface.river_min_drainage_km2;
    else if (field.key === "lake_min_depth_km") value = surface.lake_min_depth_km;
    else value = thresholds[field.key];
    if (value === undefined || value === null) continue;
    const number = Number(value);
    if (!Number.isFinite(number)) continue;
    rows.push({ ...field, value: number });
    seen.add(field.key);
  }
  for (const [key, raw] of Object.entries(thresholds)) {
    if (seen.has(key)) continue;
    const number = Number(raw);
    if (Number.isFinite(number)) {
      rows.push({ key, label: key, unit: "", value: number });
    }
  }
  return rows;
}

// createAtlas builds the atlas box and returns functions that fill or hide it.
export function createAtlas() {
  const root = document.getElementById("atlas");
  const title = document.getElementById("atlasTitle");
  const body = document.getElementById("atlasBody");
  let lastField = null;
  let selectedUnit = "";

  function clear() {
    body.replaceChildren();
  }

  function addBar(background) {
    const bar = document.createElement("div");
    bar.className = "atlas-gradient";
    bar.style.background = background;
    body.append(bar);
  }

  function addLabels(values) {
    const row = document.createElement("div");
    row.className = "atlas-ticks";
    for (const value of values) {
      const label = document.createElement("span");
      label.textContent = value;
      row.append(label);
    }
    body.append(row);
  }

  function addUnitControl(options, selected) {
    const label = document.createElement("label");
    label.className = "atlas-unit";
    label.textContent = "Unit";
    const select = document.createElement("select");
    select.id = "atlasUnit";
    for (const option of options) {
      const node = document.createElement("option");
      node.value = option.unit;
      node.textContent = option.unit;
      select.append(node);
    }
    select.value = selected;
    select.addEventListener("change", () => {
      selectedUnit = select.value;
      renderField();
    });
    label.append(select);
    body.append(label);
  }

  function renderField() {
    if (!lastField) return;
    const { info, ramp, componentName } = lastField;
    const options = unitOptions(info);
    const chosen = options.find(option => option.unit === selectedUnit) ?? options[0];
    selectedUnit = chosen.unit;
    title.textContent = fieldTitle(info, componentName, chosen.unit);
    clear();
    if (options.length > 1) addUnitControl(options, chosen.unit);
    addBar(gradientCss(ramp));
    addLabels(convertTicks(info, chosen).map(formatValue));
    if (info.log) {
      const note = document.createElement("div");
      note.className = "atlas-note";
      note.textContent = "log scale";
      body.append(note);
    }
    if (info.summary) addText(info.summary);
    if (info.lookFor) addText(`Look for: ${info.lookFor}`);
    root.hidden = false;
  }

  function showField(info, ramp, componentName = "") {
    lastField = { info, ramp, componentName };
    renderField();
  }

  function addText(text) {
    const line = document.createElement("p");
    line.className = "atlas-text";
    line.textContent = text;
    body.append(line);
  }

  function addHeading(text) {
    const heading = document.createElement("div");
    heading.className = "atlas-heading";
    heading.textContent = text;
    body.append(heading);
  }

  function showLayer(type, rgb, classes = [], info = {}) {
    lastField = null;
    title.textContent = type;
    clear();
    addBar(alphaGradientCss(rgb));
    addLabels(["0%", "100% influence"]);
    if (info.summary) addText(info.summary);
    if (info.lookFor) addText(`Look for: ${info.lookFor}`);
    if (info.term) {
      const line = document.createElement("p");
      line.className = "atlas-text";
      if (info.link) {
        const link = document.createElement("a");
        link.href = info.link;
        link.target = "_blank";
        link.rel = "noreferrer";
        link.textContent = info.term;
        line.append("Reference: ", link);
      } else {
        line.textContent = `Reference: ${info.term}`;
      }
      body.append(line);
    }
    if (classes.length > 0) {
      const list = document.createElement("ul");
      list.className = "atlas-classes";
      classes.forEach((name, index) => {
        const item = document.createElement("li");
        const swatch = document.createElement("span");
        swatch.className = "atlas-swatch";
        swatch.style.background = cssColor(classColor(index));
        item.append(swatch, document.createTextNode(name));
        list.append(item);
      });
      body.append(list);
    }
    root.hidden = false;
  }

  function showSurface(surfaceMeta) {
    lastField = null;
    const surface = parseSurface(surfaceMeta);
    if (!surface) {
      hide();
      return;
    }
    title.textContent = "Surface";
    clear();
    if (surface.classes.length > 0) {
      const list = document.createElement("ul");
      list.className = "atlas-classes";
      for (const entry of surface.classes) {
        const item = document.createElement("li");
        const swatch = document.createElement("span");
        swatch.className = "atlas-swatch";
        swatch.style.background = cssColor(entry.color);
        item.append(swatch, document.createTextNode(entry.label));
        list.append(item);
      }
      body.append(list);
    }
    if (surface.oceanStops.length > 0) {
      addHeading("Ocean depth");
      addBar(gradientCss(surface.oceanStops.map(stop => stop.color)));
      addLabels(surface.oceanStops.map(stop => `${stop.heightKm} km`));
    }
    const thresholds = surfaceThresholdRows(surfaceMeta);
    if (thresholds.length > 0) {
      addHeading("Thresholds");
      const list = document.createElement("ul");
      list.className = "atlas-thresholds";
      for (const row of thresholds) {
        const item = document.createElement("li");
        const unit = row.unit ? ` ${row.unit}` : "";
        item.textContent = `${row.label}: ${row.value}${unit}`;
        list.append(item);
      }
      body.append(list);
    }
    if (surface.inputs.length > 0) {
      addText(`Inputs: ${surface.inputs.join(", ")}`);
    }
    if (surface.summary) addText(surface.summary);
    if (surface.lookFor) addText(`Look for: ${surface.lookFor}`);
    root.hidden = false;
  }

  function hide() {
    root.hidden = true;
  }

  return { showField, showLayer, showSurface, hide };
}
