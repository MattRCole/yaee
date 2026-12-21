// Minimal DOM UI: camera-mode switch, reset, status lines, and the height
// legend. Everything here is chrome around the canvas; no viewer state lives
// in the DOM.
import {
  legendGradientCss, LEGEND_MIN_KM, LEGEND_MAX_KM
} from "./color.js";

const LEGEND_TICKS = [
  [-6, "−6"],
  [0, "0"],
  [0.8, "0.8"],
  [2.5, "2.5"],
  [5, "5"],
  [8, "8"]
];

// bindSlider wires a range input to onChange, keeps an optional readout in
// step with it, and resets the input to its markup value on right-click. An
// initialValue restores saved state without becoming the reset target.
export function bindSlider(input, onChange, readout, initialValue) {
  const resetValue = input.value;
  if (initialValue !== undefined) input.value = String(initialValue);
  const show = () => {
    if (readout) readout.textContent = Number(input.value).toFixed(2);
  };
  input.addEventListener("input", () => {
    show();
    onChange(Number(input.value));
  });
  input.addEventListener("contextmenu", event => {
    event.preventDefault();
    input.value = resetValue;
    show();
    onChange(Number(input.value));
  });
  show();
}

export function initUI({
  onModeChange, onReset, onColorMix, onExaggeration, onBaseColor,
  initial = {}
}) {
  const modeButtons = {
    orbit: document.getElementById("mode-orbit"),
    local: document.getElementById("mode-local")
  };
  const status = document.getElementById("status");
  const cameraState = document.getElementById("cameraState");
  const legend = document.getElementById("legend");
  const legendTitle = document.getElementById("legendTitle");
  const baseColor = document.getElementById("baseColor");
  bindSlider(
    document.getElementById("colorMix"), onColorMix,
    document.getElementById("colorMixValue"), initial.colorMix
  );
  bindSlider(
    document.getElementById("exaggeration"), onExaggeration,
    document.getElementById("exaggerationValue"), initial.exaggeration
  );
  if (initial.baseColor !== undefined) baseColor.value = initial.baseColor;

  for (const [mode, button] of Object.entries(modeButtons)) {
    button.addEventListener("click", () => onModeChange(mode));
  }
  document.getElementById("reset").addEventListener("click", onReset);
  // The elevation legend only describes the elevation colouring.
  const syncBaseColor = () => {
    const elevation = baseColor.value === "elevation";
    legend.hidden = !elevation;
    legendTitle.hidden = !elevation;
  };
  baseColor.addEventListener("change", () => {
    syncBaseColor();
    onBaseColor(baseColor.value);
  });
  syncBaseColor();

  function setMode(mode) {
    for (const [name, button] of Object.entries(modeButtons)) {
      button.setAttribute("aria-pressed", String(name === mode));
    }
  }

  function setStatus(text) {
    status.textContent = text;
  }

  function setCameraState(text) {
    cameraState.textContent = text;
  }

  function renderLegend() {
    const track = document.createElement("div");
    track.className = "legend-track";
    const bar = document.createElement("div");
    bar.className = "legend-bar";
    bar.style.background = legendGradientCss();
    track.appendChild(bar);
    const span = LEGEND_MAX_KM - LEGEND_MIN_KM;
    for (const [heightKm, label] of LEGEND_TICKS) {
      const node = document.createElement("span");
      node.className = "legend-label";
      node.style.bottom = `${((heightKm - LEGEND_MIN_KM) / span) * 100}%`;
      node.textContent = label;
      track.appendChild(node);
    }
    legend.replaceChildren(track);
  }

  renderLegend();
  return { setMode, setStatus, setCameraState };
}

// FIELD_GROUPS is the order the field select shows the server's attribute
// groups in. An attribute with an unknown or missing group goes in "Other".
export const FIELD_GROUPS = ["Geology", "Weather", "Erosion", "Other"];

// groupAttributes buckets attributes by their group, preserving the server's
// order inside each bucket. It returns [label, attributes] pairs in
// FIELD_GROUPS order, leaving out empty groups.
export function groupAttributes(attributes) {
  const byGroup = new Map(FIELD_GROUPS.map(label => [label, []]));
  for (const attribute of attributes) {
    const label = byGroup.has(attribute.group) ? attribute.group : "Other";
    byGroup.get(label).push(attribute);
  }
  return FIELD_GROUPS
    .map(label => [label, byGroup.get(label)])
    .filter(([, list]) => list.length > 0);
}

// FEATURE_GROUPS is the order the feature select shows the registry's layer
// groups in. A layer with an unknown or missing group goes in "Other".
export const FEATURE_GROUPS = [
  "Plate boundaries", "Orogens and rifts", "Volcanism",
  "Basins and uplift", "Subsurface", "Other"
];

// groupLayers buckets layers by the group their type's registry info declares,
// preserving the stack's order inside each bucket. It returns [label, layers]
// pairs in FEATURE_GROUPS order, leaving out empty groups.
export function groupLayers(layers, infos = new Map()) {
  const byGroup = new Map(FEATURE_GROUPS.map(label => [label, []]));
  for (const layer of layers) {
    const group = infos.get(layer.type)?.group;
    const label = byGroup.has(group) ? group : "Other";
    byGroup.get(label).push(layer);
  }
  return FEATURE_GROUPS
    .map(label => [label, byGroup.get(label)])
    .filter(([, list]) => list.length > 0);
}

// COLOR_GROUPS is the order of the one colour-layer select: the feature
// families first, then the attribute domains, and "Other" last.
export const COLOR_GROUPS = [
  ...FEATURE_GROUPS.filter(label => label !== "Other"),
  ...FIELD_GROUPS.filter(label => label !== "Other" && !FEATURE_GROUPS.includes(label)),
  "Other"
];

// groupColorEntries merges the stack's layers and the world's scalar
// attributes into one grouped list. Each entry is {kind, value, text}, with
// kind "layer" or "field".
export function groupColorEntries(layers, infos, attributes) {
  const byGroup = new Map(COLOR_GROUPS.map(label => [label, []]));
  const put = (label, entry) => {
    if (!byGroup.has(label)) byGroup.set(label, []);
    byGroup.get(label).push(entry);
  };
  for (const layer of layers) {
    const group = infos.get(layer.type)?.group;
    put(byGroup.has(group) ? group : "Other",
      { kind: "layer", value: layer.type, text: layer.type });
  }
  for (const attribute of attributes) {
    put(byGroup.has(attribute.group) ? attribute.group : "Other", {
      kind: "field",
      value: attribute.name,
      text: attribute.unit ? `${attribute.name} (${attribute.unit})` : attribute.name
    });
  }
  return COLOR_GROUPS
    .map(label => [label, byGroup.get(label)])
    .filter(([, entries]) => entries.length > 0);
}

// splitColorEntry splits an option value such as "layer:ocean_ridge".
function splitColorEntry(value) {
  const at = value.indexOf(":");
  return at < 0 ? ["", ""] : [value.slice(0, at), value.slice(at + 1)];
}

// initColorControls fills the one colour-layer select from the stack's layers
// and the world's scalar attributes, and wires the class, depth, and fade
// controls. A layer and a field share the mask channel, so only one is active.
// It fires no callback for the initial selection: the caller applies the
// returned layer or field itself. setLayer and setField change the select
// without firing a callback.
export function initColorControls({
  layers = [], infos = new Map(), attributes = [],
  initialLayer = "", initialField = "", initialMix,
  onLayerChange = () => {}, onFieldChange = () => {},
  onClear = () => {}, onMixChange, onClassChange, onDepthChange
}) {
  const controls = document.getElementById("featureControls");
  const select = document.getElementById("colorLayer");
  const classSelect = document.getElementById("featureClass");
  const classLabel = document.getElementById("featureClassLabel");
  const depth = document.getElementById("featureDepth");
  const depthLabel = document.getElementById("featureDepthLabel");
  const mix = document.getElementById("featureMix");
  if (layers.length === 0 && attributes.length === 0) {
    controls.hidden = true;
    return {
      layer: "", field: "",
      setLayer: () => "", setField: () => "", setClasses: () => ""
    };
  }
  for (const [label, entries] of groupColorEntries(layers, infos, attributes)) {
    const group = document.createElement("optgroup");
    group.label = label;
    for (const entry of entries) {
      const option = document.createElement("option");
      option.value = `${entry.kind}:${entry.value}`;
      option.textContent = entry.text;
      group.append(option);
    }
    select.append(group);
  }
  select.addEventListener("change", () => {
    const [kind, value] = splitColorEntry(select.value);
    if (kind === "layer") onLayerChange(value);
    else if (kind === "field") onFieldChange(value);
    else onClear();
  });
  classSelect.addEventListener("change", () => onClassChange(classSelect.value));
  bindSlider(depth, onDepthChange, document.getElementById("featureDepthValue"));
  bindSlider(mix, onMixChange, document.getElementById("featureMixValue"), initialMix);

  function setLayer(type) {
    // Only a layer in the stack can be selected; anything else is "none".
    const value = layers.some(entry => entry.type === type) ? type : "";
    select.value = value ? `layer:${value}` : "";
    return value;
  }
  function setField(name) {
    const value = attributes.some(attribute => attribute.name === name) ? name : "";
    select.value = value ? `field:${value}` : "";
    return value;
  }
  // setClasses fills the class options of the selected layer and returns the
  // effective class: "all" when the layer has classes, "" when it has none.
  function setClasses(list) {
    classSelect.replaceChildren();
    for (const [value, text] of [["all", "all (dominant)"], ...list.map(name => [name, name])]) {
      const option = document.createElement("option");
      option.value = value;
      option.textContent = text;
      classSelect.append(option);
    }
    classSelect.hidden = classLabel.hidden = depth.hidden = depthLabel.hidden = list.length === 0;
    classSelect.value = list.length ? "all" : "";
    return classSelect.value;
  }

  const layer = layers.some(entry => entry.type === initialLayer) ? initialLayer : "";
  const field = layer
    ? ""
    : (attributes.some(attribute => attribute.name === initialField) ? initialField : "");
  select.value = layer ? `layer:${layer}` : field ? `field:${field}` : "";
  return { layer, field, setLayer, setField, setClasses };
}
