// The layer tuner: one weight slider per layer of the live stack. A change is
// debounced, sent to the server, and then the caller drops the cached meshes.
import { fetchStack, putStack } from "./stack.js";

const DEBOUNCE_MS = 200;
const MAX_WEIGHT = 2;

export async function initTuner({ onApply, onStatus }) {
  const root = document.getElementById("tuner");
  if (!root) return null;
  let layers;
  try {
    layers = await fetchStack();
  } catch (error) {
    onStatus(`tuner unavailable: ${error.message}`);
    return null;
  }
  if (!Array.isArray(layers) || layers.length === 0) return null;

  const title = document.createElement("h2");
  title.textContent = "Layers";
  root.append(title);

  let timer = 0;
  layers.forEach((layer, index) => {
    const row = document.createElement("div");
    row.className = "tuner-row";
    const label = document.createElement("span");
    label.textContent = layer.type;
    const value = document.createElement("span");
    value.className = "tuner-value";
    value.textContent = layer.weight.toFixed(2);
    const input = document.createElement("input");
    input.type = "range";
    input.min = "0";
    input.max = String(MAX_WEIGHT);
    input.step = "0.05";
    input.value = String(layer.weight);
    input.addEventListener("input", () => {
      layers[index] = { ...layers[index], weight: Number(input.value) };
      value.textContent = Number(input.value).toFixed(2);
      clearTimeout(timer);
      timer = setTimeout(async () => {
        onStatus("applying stack…");
        try {
          await putStack(layers);
          onApply();
          onStatus("stack applied");
        } catch (error) {
          onStatus(`stack failed: ${error.message}`);
        }
      }, DEBOUNCE_MS);
    });
    row.append(label, input, value);
    root.append(row);
  });
  return { layers };
}
