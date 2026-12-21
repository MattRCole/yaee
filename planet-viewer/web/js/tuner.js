// The layer tuner: one row per layer of the live stack, with its weight and
// the knobs its feature type declares in the registry. A change is debounced,
// sent to the server, and then the caller drops the cached meshes.
import { fetchStack, putStack, fetchLayers } from "./stack.js";
import { readPreset, writePreset } from "./preset.js";
import { bindSlider } from "./ui.js";
import { readSession, toggleSolo } from "./solo.js";

const DEBOUNCE_MS = 200;
const MAX_WEIGHT = 2;
const MAX_AMPLITUDE = 5;
// The pre-solo stack survives a reload of the same tab, and only that tab: a
// new tab starts from whatever the server has. solo.js validates it against
// the server's stack before it is used.
const SOLO_KEY = "planet-viewer:solo";

// stepFor picks a slider step from the range a ParamSpec suggests.
function stepFor({ min, max }) {
  const span = Math.abs(max - min);
  if (span <= 2) return 0.01;
  if (span <= 20) return 0.1;
  return 1;
}

// download saves text as a file, for the export button.
function download(name, text) {
  const url = URL.createObjectURL(new Blob([text], { type: "application/json" }));
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  // Revoking in the same tick can cancel the download in some browsers.
  setTimeout(() => URL.revokeObjectURL(url), 0);
}

export async function initTuner({
  onApply, onStatus, getFeatureLayer = () => "", setFeatureLayer = () => {}
}) {
  const root = document.getElementById("tuner");
  if (!root) return null;
  let layers;
  let metadata;
  try {
    [layers, metadata] = await Promise.all([fetchStack(), fetchLayers()]);
  } catch (error) {
    onStatus(`tuner unavailable: ${error.message}`);
    return null;
  }
  if (!Array.isArray(layers) || layers.length === 0) return null;
  // The registry metadata, by type. A type with no Describe entry still gets
  // its generic controls.
  const infos = new Map(
    (Array.isArray(metadata) ? metadata : []).map(info => [info.type, info])
  );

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

  function flush() {
    clearTimeout(timer);
    onStatus("applying stack…");
    writeStack(layers.map(entry => ({ ...entry })))
      .then(() => {
        onApply();
        onStatus("stack applied");
      })
      .catch(error => onStatus(`stack failed: ${error.message}`));
  }

  function schedule() {
    clearTimeout(timer);
    timer = setTimeout(flush, DEBOUNCE_MS);
  }

  const title = document.createElement("h2");
  title.textContent = "Layers";
  root.append(title);

  const tools = document.createElement("div");
  tools.className = "tuner-tools";
  const nameInput = document.createElement("input");
  nameInput.type = "text";
  nameInput.className = "tuner-name";
  nameInput.placeholder = "preset name";
  const exportButton = document.createElement("button");
  exportButton.type = "button";
  exportButton.className = "tuner-tool";
  exportButton.textContent = "Export";
  exportButton.title = "Download the tuned stack as a preset JSON file";
  const importButton = document.createElement("button");
  importButton.type = "button";
  importButton.className = "tuner-tool";
  importButton.textContent = "Import";
  importButton.title = "Replace the stack from a preset or stack JSON file";
  const fileInput = document.createElement("input");
  fileInput.type = "file";
  fileInput.accept = ".json,application/json";
  fileInput.hidden = true;
  tools.append(nameInput, exportButton, importButton, fileInput);
  root.append(tools);

  const rows = [];
  // The expanded rows, by type, survive a rebuild after an import.
  const expanded = new Set();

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

  // buildRow makes one layer's controls: the header (solo, name, weight) and
  // the body (mode, amplitude, and one slider per declared param).
  function buildRow(layer, index) {
    const info = infos.get(layer.type);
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
    value.textContent = Number(layer.weight).toFixed(2);

    const expand = document.createElement("button");
    expand.type = "button";
    expand.className = "tuner-expand";
    expand.textContent = expanded.has(layer.type) ? "▾" : "▸";
    expand.setAttribute("aria-expanded", String(expanded.has(layer.type)));
    expand.setAttribute("aria-label", `Tune ${layer.type}`);

    const input = document.createElement("input");
    input.type = "range";
    input.min = "0";
    input.max = String(MAX_WEIGHT);
    input.step = "0.05";
    input.value = String(layer.weight);
    bindSlider(input, weight => {
      layers[index] = { ...layers[index], weight };
      schedule();
    }, value);

    const body = document.createElement("div");
    body.className = "tuner-body";
    body.hidden = !expanded.has(layer.type);
    expand.addEventListener("click", () => {
      const open = body.hidden;
      body.hidden = !open;
      expand.textContent = open ? "▾" : "▸";
      expand.setAttribute("aria-expanded", String(open));
      if (open) expanded.add(layer.type);
      else expanded.delete(layer.type);
    });

    // mode is the only stack member that changes how the weight combines.
    const modeField = document.createElement("label");
    modeField.className = "tuner-field";
    modeField.textContent = "mode";
    const mode = document.createElement("select");
    for (const name of ["add", "attenuate"]) {
      const option = document.createElement("option");
      option.value = name;
      option.textContent = name;
      mode.append(option);
    }
    mode.value = layer.mode || "add";
    mode.addEventListener("change", () => {
      layers[index] = { ...layers[index], mode: mode.value };
      flush();
    });
    modeField.append(mode);

    // amplitude_km scales the layer's own amplitude; 0 keeps it as built.
    const amplitudeValue = document.createElement("span");
    amplitudeValue.className = "tuner-value";
    const amplitudeField = document.createElement("label");
    amplitudeField.className = "tuner-field";
    amplitudeField.textContent = "amplitude km";
    amplitudeField.append(amplitudeValue);
    const amplitude = document.createElement("input");
    amplitude.type = "range";
    amplitude.min = "0";
    amplitude.max = String(MAX_AMPLITUDE);
    amplitude.step = "0.1";
    amplitude.value = "0";
    amplitude.title = "0 keeps the layer's own amplitude";
    bindSlider(amplitude, km => {
      layers[index] = { ...layers[index], amplitude_km: km };
      schedule();
    }, amplitudeValue, layer.amplitude_km ?? 0);

    body.append(modeField, amplitudeField, amplitude);

    for (const spec of info?.params ?? []) {
      const paramValue = document.createElement("span");
      paramValue.className = "tuner-value";
      const paramLabel = document.createElement("label");
      paramLabel.className = "tuner-field";
      paramLabel.textContent = spec.name;
      paramLabel.append(paramValue);
      const slider = document.createElement("input");
      slider.type = "range";
      slider.min = String(spec.min);
      slider.max = String(spec.max);
      slider.step = String(stepFor(spec));
      // The markup value is the reset target, so right-click restores the
      // registry default; initialValue shows the stack's current value.
      slider.value = String(spec.default);
      slider.title = spec.doc;
      bindSlider(slider, current => {
        layers[index] = {
          ...layers[index],
          params: { ...(layers[index].params ?? {}), [spec.name]: current }
        };
        schedule();
      }, paramValue, layers[index].params?.[spec.name] ?? spec.default);
      const doc = document.createElement("p");
      doc.className = "tuner-doc";
      doc.textContent = spec.doc;
      body.append(paramLabel, slider, doc);
    }

    element.append(button, label, value, expand, input, body);
    root.append(element);
    return { element, button, input, value };
  }

  function rebuild() {
    for (const row of rows) row.element.remove();
    rows.length = 0;
    layers.forEach((layer, index) => rows.push(buildRow(layer, index)));
    render();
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

  exportButton.addEventListener("click", () => {
    const name = nameInput.value.trim() || "viewer-stack";
    const file = `${name.replace(/[^\w.-]+/g, "-")}.json`;
    download(file, writePreset({
      name,
      description: "tuned in planet-viewer",
      layers
    }));
    onStatus(`exported ${file}`);
  });

  importButton.addEventListener("click", () => fileInput.click());

  fileInput.addEventListener("change", async () => {
    const file = fileInput.files?.[0];
    if (!file) return;
    try {
      const preset = readPreset(await file.text());
      await writeStack(preset.layers.map(layer => ({ ...layer })));
      layers.splice(0, layers.length, ...preset.layers.map(layer => ({ ...layer })));
      if (preset.name) nameInput.value = preset.name;
      // The old solo names a layer that may no longer exist.
      session = null;
      persistSession(null);
      if (!layers.some(layer => layer.type === getFeatureLayer())) setFeatureLayer("");
      rebuild();
      onApply();
      onStatus(`imported ${layers.length} layers`);
    } catch (error) {
      onStatus(`import failed: ${error.message}`);
    }
    fileInput.value = "";
  });

  rebuild();
  return {
    layers,
    infos,
    get soloed() {
      return session?.type ?? null;
    },
    soloTo
  };
}
