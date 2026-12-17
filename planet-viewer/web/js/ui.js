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
// step with it, and resets the input to its initial value on right-click.
export function bindSlider(input, onChange, readout) {
  const initial = input.value;
  const show = () => {
    if (readout) readout.textContent = Number(input.value).toFixed(2);
  };
  input.addEventListener("input", () => {
    show();
    onChange(Number(input.value));
  });
  input.addEventListener("contextmenu", event => {
    event.preventDefault();
    input.value = initial;
    show();
    onChange(Number(input.value));
  });
  show();
}

export function initUI({ onModeChange, onReset, onColorMix, onExaggeration, onBaseColor }) {
  const modeButtons = {
    orbit: document.getElementById("mode-orbit"),
    local: document.getElementById("mode-local")
  };
  bindSlider(
    document.getElementById("colorMix"), onColorMix,
    document.getElementById("colorMixValue")
  );
  bindSlider(
    document.getElementById("exaggeration"), onExaggeration,
    document.getElementById("exaggerationValue")
  );
  const status = document.getElementById("status");
  const cameraState = document.getElementById("cameraState");
  const legend = document.getElementById("legend");
  const legendTitle = document.getElementById("legendTitle");
  const baseColor = document.getElementById("baseColor");

  for (const [mode, button] of Object.entries(modeButtons)) {
    button.addEventListener("click", () => onModeChange(mode));
  }
  document.getElementById("reset").addEventListener("click", onReset);
  baseColor.addEventListener("change", () => {
    // The elevation legend only describes the elevation colouring.
    const elevation = baseColor.value === "elevation";
    legend.hidden = !elevation;
    legendTitle.hidden = !elevation;
    onBaseColor(baseColor.value);
  });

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

// initFeatureControls fills the layer select and wires the feature-colour
// fade. The controls are hidden when the stack has no layers.
export function initFeatureControls(layers, { onLayerChange, onMixChange }) {
  const controls = document.getElementById("featureControls");
  const select = document.getElementById("featureLayer");
  const mix = document.getElementById("featureMix");
  if (layers.length === 0) {
    controls.hidden = true;
    return;
  }
  for (const layer of layers) {
    const option = document.createElement("option");
    option.value = layer.type;
    option.textContent = layer.type;
    select.append(option);
  }
  select.addEventListener("change", () => onLayerChange(select.value));
  bindSlider(mix, onMixChange, document.getElementById("featureMixValue"));
}
