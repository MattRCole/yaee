// SPDX-License-Identifier: AGPL-3.0-or-later

// The color atlas: a small box on the right of the screen that explains the
// colors of the selected color layer. A field shows its palette with real
// values; a feature layer shows its color, its influence range, and its class
// swatches.

import { classColor, cssColor } from "./color.js";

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
// component (month) appended after the field name and unit.
export function fieldTitle(info, componentName = "") {
  const base = info.unit ? `${info.name} (${info.unit})` : info.name;
  return componentName ? `${base} · ${componentName}` : base;
}

// createAtlas builds the atlas box and returns functions that fill or hide it.
export function createAtlas() {
  const root = document.getElementById("atlas");
  const title = document.getElementById("atlasTitle");
  const body = document.getElementById("atlasBody");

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

  function showField(info, ramp, componentName = "") {
    title.textContent = fieldTitle(info, componentName);
    clear();
    addBar(gradientCss(ramp));
    addLabels(ticks(info).map(formatValue));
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

  function addText(text) {
    const line = document.createElement("p");
    line.className = "atlas-text";
    line.textContent = text;
    body.append(line);
  }

  function showLayer(type, rgb, classes = [], info = {}) {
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

  function hide() {
    root.hidden = true;
  }

  return { showField, showLayer, hide };
}
