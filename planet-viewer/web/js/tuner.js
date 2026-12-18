// The layer tuner: one weight slider and one highlight (solo) toggle per layer
// of the live stack. A change is debounced, sent to the server, and then the
// caller drops the cached meshes.
import { fetchStack, putStack } from "./stack.js";
import { bindSlider } from "./ui.js";
import { readSession, toggleSolo } from "./solo.js";

const DEBOUNCE_MS = 200;
const MAX_WEIGHT = 2;
// The pre-solo stack survives a reload of the same tab, and only that tab: a
// new tab starts from whatever the server has. solo.js validates it against
// the server's stack before it is used.
const SOLO_KEY = "planet-viewer:solo";

export async function initTuner({
  onApply, onStatus, getFeatureLayer = () => "", setFeatureLayer = () => {}
}) {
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

  function storedSession() {
    try {
      return readSession(sessionStorage.getItem(SOLO_KEY), layers);
    } catch {
      // Storage can be unavailable (private mode, disabled cookies).
      return null;
    }
  }

  function persistSession(value) {
    try {
      if (value) sessionStorage.setItem(SOLO_KEY, JSON.stringify(value));
      else sessionStorage.removeItem(SOLO_KEY);
    } catch {
      // Without storage the solo still works, it just does not survive a reload.
    }
  }

  let session = storedSession();
  let timer = 0;
  // Stack writes are serialised so a solo toggle cannot overtake the slider
  // write it interrupted and then be undone by that write's late arrival.
  let writes = Promise.resolve();

  function writeStack(next) {
    const write = writes.then(() => putStack(next));
    writes = write.catch(() => {});
    return write;
  }

  const title = document.createElement("h2");
  title.textContent = "Layers";
  root.append(title);

  const rows = [];

  // render brings the rows back in step with layers and session after a stack
  // was replaced from somewhere other than a slider, such as a solo restore.
  function render() {
    layers.forEach((layer, index) => {
      const row = rows[index];
      if (!row) return;
      row.input.value = String(layer.weight);
      row.value.textContent = Number(layer.weight).toFixed(2);
      const highlighted = session?.type === layer.type;
      row.button.setAttribute("aria-pressed", String(highlighted));
      row.button.setAttribute(
        "aria-label",
        `${highlighted ? "Stop highlighting" : "Highlight only"} ${layer.type}`
      );
      row.button.title = row.button.getAttribute("aria-label");
      row.element.classList.toggle("solo-muted", Boolean(session) && !highlighted);
    });
  }

  // apply writes a next state from toggleSolo to the server, then the page.
  // revertTo is the layer the feature select should show again if it fails.
  // One solo write at a time: a second click before the first lands would
  // compute its next state from the old session and undo the first.
  let busy = false;
  async function apply(next, revertTo) {
    if (!next.changed || busy) return;
    busy = true;
    // A pending slider write would send the stack this toggle replaces.
    clearTimeout(timer);
    try {
      await writeStack(next.layers.map(layer => ({ ...layer })));
    } catch (error) {
      onStatus(`highlight failed: ${error.message}`);
      if (revertTo !== undefined) setFeatureLayer(revertTo);
      return;
    } finally {
      busy = false;
    }
    session = next.session;
    // Keep the same array object: main.js and the row handlers hold it.
    layers.splice(0, layers.length, ...next.layers.map(layer => ({ ...layer })));
    persistSession(session);
    render();
    onApply();
    setFeatureLayer(next.featureLayer);
    onStatus(session ? `highlighting ${session.type}` : "highlight off");
  }

  function toggle(index) {
    return apply(toggleSolo(session, layers, getFeatureLayer(), layers[index].type));
  }

  // soloTo moves an active solo to type after the feature-colour select
  // changed. A disabled layer has no mask in the stack, so selecting it while
  // another layer is soloed has to switch the solo, not just the colour.
  async function soloTo(type) {
    if (!session || type === session.type) return;
    if (!layers.some(layer => layer.type === type)) return;
    return apply(toggleSolo(session, layers, getFeatureLayer(), type), session.type);
  }

  layers.forEach((layer, index) => {
    const element = document.createElement("div");
    element.className = "tuner-row";
    const button = document.createElement("button");
    button.type = "button";
    button.className = "tuner-solo";
    button.textContent = "◉";
    button.setAttribute("aria-pressed", "false");
    button.addEventListener("click", () => toggle(index));
    const label = document.createElement("span");
    label.className = "tuner-label";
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
    bindSlider(input, weight => {
      layers[index] = { ...layers[index], weight };
      clearTimeout(timer);
      timer = setTimeout(() => {
        onStatus("applying stack…");
        writeStack(layers.map(entry => ({ ...entry })))
          .then(() => {
            onApply();
            onStatus("stack applied");
          })
          .catch(error => onStatus(`stack failed: ${error.message}`));
      }, DEBOUNCE_MS);
    }, value);
    element.append(button, label, value, input);
    root.append(element);
    rows.push({ element, button, input, value });
  });

  render();
  return {
    layers,
    get soloed() {
      return session?.type ?? null;
    },
    soloTo
  };
}
