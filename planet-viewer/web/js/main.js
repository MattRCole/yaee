// Entry point: WebGL2 setup, input, and the draw loop.
import { clamp, radians, ndcFromClient, unitAt } from "./math.js";
import { Camera, pickPosition } from "./camera.js";
import { VERTEX_SHADER, FRAGMENT_SHADER } from "./shaders.js";
import { createProgram } from "./buffers.js";
import { TileManager, mockHeight } from "./tiles.js";
import { initUI, initColorControls, componentLabels } from "./ui.js";
import { createAtlas } from "./atlas.js";
import { initTuner } from "./tuner.js";
import { fetchClasses } from "./stack.js";
import { featureColor, FIELD_RAMPS, fieldRamp } from "./color.js";
import { soloedType } from "./solo.js";
import { createScaleBar } from "./scale.js";
import { FACTS_BASE_URL, createFactWindow, fetchFacts, mockFacts } from "./facts.js";
import {
  baseColorFor, baseModeFor, readViewState, resolveBaseColor, viewStateSearch
} from "./urlstate.js";

const FALLBACK_META = { radius_km: 6370, max_level: 9, default_n: 64, max_n: 256, attributes: [] };
// Mock mode has no server, so it needs its own level cap to stay light.
const MOCK_META = { radius_km: 6370, max_level: 5, default_n: 64, max_n: 256, attributes: [] };
const SHIFT_SPEED = 5;
// Slider drags and held keys change state many times a second; a short delay
// coalesces them into one history.replaceState (which adds no history entry).
const SAVE_DELAY_MS = 200;
const UNIFORM_NAMES = [
  "uOrbitMvp", "uLocalMvp", "uExaggeration", "uRadiusKm", "uLocalBlend", "uFocus",
  "uEast", "uNorth", "uLocalLimit", "uTerrainShading", "uCavity", "uColorMix",
  "uFeatureMix", "uFeatureColor", "uFeaturePacked", "uMaskRamp",
  "uRamp0", "uRamp1", "uRamp2", "uRamp3", "uRamp4", "uKeyLight", "uBaseMode"
];

async function fetchMeta() {
  try {
    const response = await fetch("/meta");
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    return { ...FALLBACK_META, ...(await response.json()) };
  } catch (error) {
    console.warn("planet-viewer: /meta unavailable, using protocol defaults:", error);
    return FALLBACK_META;
  }
}

function navigationAction(key) {
  return ({
    w: "forward", ArrowUp: "forward",
    s: "backward", ArrowDown: "backward",
    a: "left", ArrowLeft: "left",
    d: "right", ArrowRight: "right",
    q: "altitude-down", e: "altitude-up"
  })[key.length === 1 ? key.toLowerCase() : key] || null;
}

function controlHasFocus(target) {
  return target instanceof Element && Boolean(target.closest(
    'input, select, textarea, button, [contenteditable]:not([contenteditable="false"])'
  ));
}

function statusText(stats, cells) {
  const parts = [
    `${stats.loaded}/${stats.leaves} tiles`,
    `level ${stats.maxLevel}`,
    `${Math.round(stats.triangles).toLocaleString()} triangles`,
    `${cells} cells/side`
  ];
  if (stats.pending) parts.push(`${stats.pending} loading`);
  if (stats.failed) parts.push(`${stats.failed} failed`);
  if (stats.surfaceFailed) parts.push(`${stats.surfaceFailed} surface fallback`);
  if (stats.surfaceError) parts.push(`surface error: ${stats.surfaceError}`);
  if (stats.failed && !stats.loaded) parts.push("no tiles loaded (is the server running? try ?mock=1)");
  return parts.join(" · ");
}

async function start() {
  const canvas = document.getElementById("globe");
  const statusNode = document.getElementById("status");
  const busyNode = document.getElementById("busy");
  const gl = canvas.getContext("webgl2", { antialias: true, alpha: false });
  if (!gl) {
    statusNode.textContent = "WebGL2 is unavailable in this browser.";
    return;
  }

  const params = new URLSearchParams(window.location.search);
  const mock = params.get("mock") === "1";
  const meta = mock ? MOCK_META : await fetchMeta();
  const requestedN = params.has("n") ? Number(params.get("n")) : NaN;
  const n = clamp(
    Number.isFinite(requestedN) ? Math.round(requestedN) : meta.default_n,
    1, meta.max_n
  );

  let program;
  try {
    program = createProgram(gl, VERTEX_SHADER, FRAGMENT_SHADER);
  } catch (error) {
    statusNode.textContent = `Shader error: ${error.message}`;
    console.error(error);
    return;
  }

  const radiusKm = meta.radius_km || 6370;
  const surfaceAvailable = Boolean(meta.surface?.available);
  const camera = new Camera(radiusKm);
  // Restore the saved view before anything reads the camera: the exaggeration
  // first, because it sets the minimum altitude, then the mode, then the pose.
  const saved = readViewState(window.location.search, { radiusKm, surfaceAvailable });
  camera.exaggeration = saved.exaggeration;
  camera.setMode(saved.mode);
  camera.setPose(saved);

  const scaleBar = createScaleBar();
  let drawPending = 0;
  function requestDraw() {
    if (!drawPending) drawPending = requestAnimationFrame(draw);
  }

  let colorMix = saved.colorMix;
  let baseMode = baseModeFor(saved.baseColor);
  let exaggeration = saved.exaggeration;
  let featureMix = saved.featureMix;
  let featureLayer = saved.featureLayer;
  let featureClass = "";
  let featureDepth = 0;
  let fieldName = saved.field;
  let fieldComponent = saved.component;
  let rampRGB = fieldName
    ? (FIELD_RAMPS[fieldRamp(fieldName)] ?? FIELD_RAMPS.terrain)
    : FIELD_RAMPS.terrain;
  // The depth slider fires many times a second; apply the settled value once
  // so a drag does not queue a refresh per pixel.
  const DEPTH_DELAY_MS = 180;
  let depthTimer = 0;

  // ---- URL state ----------------------------------------------------------
  // Lightweight view state lives in the query string so a refresh or a shared
  // link restores it. The tuned stack does not: the server keeps it at
  // /stack. saveNow keeps ?mock and ?n, which are generation options.
  let saveTimer = 0;
  function currentViewState() {
    return {
      mode: camera.mode,
      focus: { ...camera.pose.focus },
      altitudeKm: camera.pose.altitudeKm,
      heading: camera.pose.heading,
      pitch: camera.pose.pitch,
      colorMix,
      exaggeration,
      baseColor: baseColorFor(baseMode),
      featureLayer,
      featureMix,
      field: fieldName,
      component: fieldComponent
    };
  }
  function saveNow() {
    clearTimeout(saveTimer);
    saveTimer = 0;
    const search = viewStateSearch(
      currentViewState(), window.location.search, { radiusKm, surfaceAvailable }
    );
    const url = `${window.location.pathname}${search ? `?${search}` : ""}${window.location.hash}`;
    const current = `${window.location.pathname}${window.location.search}${window.location.hash}`;
    if (url !== current) history.replaceState(null, "", url);
  }
  function scheduleSave() {
    // Trailing debounce: a drag or a held key writes once, after it stops.
    clearTimeout(saveTimer);
    saveTimer = setTimeout(saveNow, SAVE_DELAY_MS);
  }
  window.addEventListener("pagehide", saveNow);

  const ui = initUI({
    initial: saved,
    surfaceAvailable,
    onModeChange: mode => { camera.setMode(mode); scheduleSave(); requestDraw(); },
    onReset: () => { camera.reset(); scheduleSave(); requestDraw(); },
    onColorMix: value => { colorMix = value; scheduleSave(); requestDraw(); },
    onBaseColor: value => {
      baseMode = baseModeFor(resolveBaseColor(value, surfaceAvailable));
      manager.setBaseMode(baseMode);
      scheduleSave();
      requestDraw();
      updateAtlas();
    },
    onExaggeration: value => {
      exaggeration = value;
      camera.exaggeration = value;
      scheduleSave();
      requestDraw();
    }
  });
  const manager = new TileManager(gl, program, {
    meta, mock, n, field: fieldName, baseMode, onUpdate: requestDraw
  });
  const atlas = createAtlas();
  let featureRGB = [1, 0.85, 0.3];
  let stackLayers = [];
  let featureInfos = new Map();
  let tuner = null;
  let colorControls = null;
  let featureClasses = [];

  // applyFeatureLayer is the one place the feature colour changes: it keeps
  // the select, the mask layer the tiles are fetched for, and the URL in step.
  // The tuner calls it too, after switching the stack, so a mask is never
  // requested for a layer the stack does not contain.
  function applyFeatureLayer(type) {
    featureLayer = type;
    if (type) {
      // A layer and a field share the mask channel.
      fieldName = "";
      fieldComponent = 0;
      manager.setField("");
      manager.setComponent(0);
      if (colorControls) colorControls.setLayer(type);
    }
    manager.setLayer(type);
    if (type) featureRGB = featureColor(type);
    featureClasses = [];
    scheduleSave();
    requestDraw();
    updateAtlas();
    refreshClasses(type);
  }

  // applyField selects a per-sample attribute for the mask channel, clearing
  // the feature layer. A new selection starts at the field's first component;
  // restoring a saved URL keeps its component.
  function applyField(name, { resetComponent = true } = {}) {
    fieldName = name;
    if (resetComponent) fieldComponent = 0;
    if (colorControls) {
      colorControls.setField(name);
      fieldComponent = colorControls.setComponent(fieldComponent);
    }
    manager.setField(name);
    manager.setComponent(fieldComponent);
    rampRGB = FIELD_RAMPS[fieldRamp(name)] ?? FIELD_RAMPS.terrain;
    if (name) {
      // Clear the layer without touching the select, which now shows the field.
      featureLayer = "";
      manager.setLayer("");
      refreshClasses("");
    }
    scheduleSave();
    requestDraw();
    updateAtlas();
  }

  // updateAtlas explains the current color layer: a field's palette with real
  // values, or a layer's color, influence range, and classes.
  function updateAtlas() {
    if (fieldName) {
      const info = (meta.attributes ?? []).find(a => a.name === fieldName);
      if (info) {
        const labels = componentLabels(info);
        const componentName = labels.length > 1 ? (labels[fieldComponent] ?? "") : "";
        atlas.showField(
          info, FIELD_RAMPS[fieldRamp(fieldName)] ?? FIELD_RAMPS.terrain, componentName
        );
      } else {
        atlas.hide();
      }
    } else if (featureLayer) {
      atlas.showLayer(featureLayer, featureRGB, featureClasses, featureInfos.get(featureLayer) ?? {});
    } else if (baseMode === 3) {
      atlas.showSurface(meta.surface);
    } else {
      atlas.hide();
    }
  }

  // refreshClasses asks the server which oracle classes a layer declares and
  // fills the class select. A stale answer is dropped.
  let classRequest = 0;
  async function refreshClasses(type) {
    const request = ++classRequest;
    let list = [];
    if (type && !mock) {
      try {
        list = await fetchClasses(type);
      } catch (error) {
        list = [];
      }
    }
    if (request !== classRequest || !colorControls) return;
    featureClass = colorControls.setClasses(list);
    featureClasses = list;
    manager.setClass(featureClass);
    requestDraw();
    updateAtlas();
  }

  if (!mock) {
    tuner = await initTuner({
      onApply: () => { manager.invalidate(); requestDraw(); },
      onStatus: text => ui.setStatus(text),
      getFeatureLayer: () => featureLayer,
      setFeatureLayer: applyFeatureLayer
    });
    if (tuner) {
      stackLayers = tuner.layers;
      featureInfos = tuner.infos;
    }
  }
  colorControls = initColorControls({
    layers: stackLayers,
    infos: featureInfos,
    attributes: meta.attributes ?? [],
    // A solo restored from sessionStorage, or one the server already has, is
    // still in the stack, so it wins over the URL's selection.
    initialLayer: tuner?.soloed ?? soloedType(stackLayers) ?? saved.featureLayer,
    initialField: saved.field,
    initialComponent: saved.component,
    initialMix: saved.featureMix,
    onLayerChange: type => {
      // While soloed, selecting another layer moves the solo to it: a
      // disabled layer has no mask in the stack, so its tiles would fail.
      if (tuner?.soloed && type && type !== tuner.soloed) {
        tuner.soloTo(type);
        return;
      }
      applyFeatureLayer(type);
    },
    onFieldChange: name => applyField(name),
    onComponentChange: index => {
      fieldComponent = index;
      manager.setComponent(index);
      scheduleSave();
      requestDraw();
      updateAtlas();
    },
    onClear: () => { applyFeatureLayer(""); applyField(""); },
    onMixChange: value => { featureMix = value; scheduleSave(); requestDraw(); },
    onClassChange: value => {
      featureClass = value;
      manager.setClass(value);
      requestDraw();
    },
    onDepthChange: value => {
      featureDepth = value;
      clearTimeout(depthTimer);
      depthTimer = setTimeout(() => {
        manager.setDepth(featureDepth);
        requestDraw();
      }, DEPTH_DELAY_MS);
    }
  });
  featureLayer = colorControls.layer;
  fieldName = colorControls.field;
  if (featureLayer) {
    fieldComponent = 0;
    applyFeatureLayer(featureLayer);
  } else if (fieldName) {
    fieldComponent = colorControls.component;
    applyField(fieldName, { resetComponent: false });
  } else {
    fieldComponent = 0;
    manager.setField("");
    manager.setComponent(0);
  }
  updateAtlas();
  const uniforms = Object.fromEntries(UNIFORM_NAMES.map(
    name => [name, gl.getUniformLocation(program, name)]
  ));

  const factWindow = createFactWindow();
  let lastFrame = null;
  let factRequest = 0;

  // A click (not a drag) resolves the screen point on the globe, asks the
  // server or the mock for the facts there, and shows them in the floating
  // window. Stale responses are dropped when a newer click came in.
  async function showFactsAt(clientX, clientY) {
    if (!lastFrame) return;
    const ndc = ndcFromClient(clientX, clientY, canvas.getBoundingClientRect());
    const point = pickPosition(lastFrame, ndc.x, ndc.y);
    const request = ++factRequest;
    if (!point) {
      factWindow.close();
      return;
    }
    try {
      const facts = mock
        ? mockFacts(
            point.latitude, point.longitude,
            mockHeight(unitAt(point.latitude, point.longitude))
          )
        : await fetchFacts(FACTS_BASE_URL, point.latitude, point.longitude);
      if (request !== factRequest) return;
      factWindow.show(facts, point, { x: clientX, y: clientY });
    } catch (error) {
      if (request !== factRequest) return;
      factWindow.showError(error.message, point, { x: clientX, y: clientY });
    }
  }

  function resizeViewport() {
    const ratio = Math.min(window.devicePixelRatio || 1, 2);
    const width = Math.floor(canvas.clientWidth * ratio);
    const height = Math.floor(canvas.clientHeight * ratio);
    if (canvas.width !== width || canvas.height !== height) {
      canvas.width = width;
      canvas.height = height;
    }
    gl.viewport(0, 0, canvas.width, canvas.height);
  }

  // ---- Held-key navigation ------------------------------------------------
  const heldKeys = new Set();
  let shiftHeld = false;
  let lastNavigationTime = 0;

  function actionHeld(action) {
    for (const key of heldKeys) {
      if (navigationAction(key) === action) return true;
    }
    return false;
  }

  function clearHeldNavigation() {
    heldKeys.clear();
    shiftHeld = false;
    lastNavigationTime = 0;
  }

  function applyHeldNavigation(timestamp) {
    if (!heldKeys.size) {
      lastNavigationTime = 0;
      return;
    }
    const deltaSeconds = lastNavigationTime
      ? Math.max(0, (timestamp - lastNavigationTime) / 1000)
      : 0;
    lastNavigationTime = timestamp;
    const altitudeDirection =
      Number(actionHeld("altitude-up")) - Number(actionHeld("altitude-down"));
    if (altitudeDirection) {
      camera.adjustAltitude(altitudeDirection, deltaSeconds, shiftHeld);
    }
    const forward = Number(actionHeld("forward")) - Number(actionHeld("backward"));
    const lateral = Number(actionHeld("right")) - Number(actionHeld("left"));
    const magnitude = Math.hypot(forward, lateral);
    if (!magnitude) return;
    const speed = Math.max(0.1, camera.pose.altitudeKm * 0.4) *
      (shiftHeld ? SHIFT_SPEED : 1);
    const heading = radians(camera.pose.heading);
    const forwardAmount = forward / Math.max(1, magnitude) * speed * deltaSeconds;
    const lateralAmount = lateral / Math.max(1, magnitude) * speed * deltaSeconds;
    camera.moveFocus(
      Math.sin(heading) * forwardAmount + Math.cos(heading) * lateralAmount,
      Math.cos(heading) * forwardAmount - Math.sin(heading) * lateralAmount
    );
  }

  // ---- Draw loop ----------------------------------------------------------
  let lastMode = camera.mode;

  function draw(timestamp) {
    drawPending = 0;
    applyHeldNavigation(timestamp);
    if (heldKeys.size) scheduleSave();
    resizeViewport();

    gl.clearColor(0.025, 0.04, 0.075, 1);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.DEPTH_BUFFER_BIT);
    gl.enable(gl.DEPTH_TEST);
    gl.enable(gl.CULL_FACE);
    gl.cullFace(gl.BACK);
    gl.useProgram(program);

    const frame = camera.frame(canvas.width / canvas.height);
    lastFrame = frame;
    const stats = manager.update({
      eye: frame.eye,
      focusUnit: frame.focusUnit,
      localBlend: frame.localBlend,
      viewportHeight: canvas.clientHeight
    });

    gl.uniformMatrix4fv(uniforms.uOrbitMvp, false, frame.orbitMvp);
    gl.uniformMatrix4fv(uniforms.uLocalMvp, false, frame.localMvp);
    gl.uniform1f(uniforms.uExaggeration, exaggeration);
    gl.uniform1f(uniforms.uRadiusKm, meta.radius_km || 6370);
    gl.uniform1f(uniforms.uLocalBlend, frame.localBlend);
    gl.uniform3fv(uniforms.uFocus, frame.frame.focus);
    gl.uniform3fv(uniforms.uEast, frame.frame.east);
    gl.uniform3fv(uniforms.uNorth, frame.frame.north);
    gl.uniform1f(uniforms.uLocalLimit, radians(35));
    gl.uniform1f(uniforms.uTerrainShading, 1.0);
    gl.uniform1f(uniforms.uCavity, 1.0);
    gl.uniform1f(uniforms.uColorMix, colorMix);
    gl.uniform1f(uniforms.uFeatureMix, featureMix);
    gl.uniform3fv(uniforms.uFeatureColor, featureRGB);
    gl.uniform1i(uniforms.uFeaturePacked, featureClass === "all" ? 1 : 0);
    gl.uniform1i(uniforms.uMaskRamp, fieldName ? 1 : 0);
    for (let i = 0; i < 5; i++) {
      gl.uniform3fv(uniforms[`uRamp${i}`], rampRGB[i]);
    }
    gl.uniform3fv(uniforms.uKeyLight, frame.keyLight);
    gl.uniform1i(uniforms.uBaseMode, baseMode);

    for (const node of manager.leaves) {
      if (!node.mesh) continue;
      gl.bindVertexArray(node.mesh.vao);
      gl.drawElements(gl.TRIANGLES, node.mesh.indexCount, gl.UNSIGNED_INT, 0);
    }
    gl.bindVertexArray(null);

    scaleBar.update(frame, canvas.clientWidth, canvas.clientHeight, meta.radius_km || 6370);
    ui.setCameraState(camera.describe());
    ui.setStatus(statusText(stats, n));
    busyNode.hidden = !manager.busy();
    if (lastMode !== camera.mode) {
      lastMode = camera.mode;
      ui.setMode(camera.mode);
    }
    if (camera.animating || heldKeys.size) requestDraw();
  }

  // ---- Pointer input ------------------------------------------------------
  // A press that moves less than this many pixels before release is a click,
  // so drag-to-rotate and the wheel never open the fact window.
  const CLICK_SLOP_PIXELS = 4;
  let drag = null;
  canvas.addEventListener("pointerdown", event => {
    if (event.button !== 0 && event.button !== 1) return;
    drag = {
      button: event.button,
      x: event.clientX,
      y: event.clientY,
      startX: event.clientX,
      startY: event.clientY,
      moved: 0
    };
    canvas.classList.add("dragging");
    canvas.setPointerCapture(event.pointerId);
  });
  canvas.addEventListener("pointermove", event => {
    if (!drag) return;
    drag.moved = Math.max(
      drag.moved,
      Math.hypot(event.clientX - drag.startX, event.clientY - drag.startY)
    );
    const speed = event.shiftKey ? SHIFT_SPEED : 1;
    const dx = (event.clientX - drag.x) * speed;
    const dy = (event.clientY - drag.y) * speed;
    if (drag.button === 1) camera.rotate(dx, dy);
    else camera.panByPixels(dx, dy, canvas.clientHeight);
    drag.x = event.clientX;
    drag.y = event.clientY;
    scheduleSave();
    requestDraw();
  });
  const endDrag = event => {
    const isClick = drag !== null && event.type === "pointerup" && drag.button === 0 &&
      Math.max(
        drag.moved,
        Math.hypot(event.clientX - drag.startX, event.clientY - drag.startY)
      ) < CLICK_SLOP_PIXELS;
    drag = null;
    canvas.classList.remove("dragging");
    if (isClick) showFactsAt(event.clientX, event.clientY);
  };
  canvas.addEventListener("pointerup", endDrag);
  canvas.addEventListener("pointercancel", endDrag);
  canvas.addEventListener("wheel", event => {
    event.preventDefault();
    camera.zoom(event.deltaY, event.shiftKey);
    scheduleSave();
    requestDraw();
  }, { passive: false });

  // ---- Keyboard input -----------------------------------------------------
  window.addEventListener("keydown", event => {
    if (event.key === "Shift") {
      shiftHeld = true;
      return;
    }
    if (controlHasFocus(event.target)) return;
    const action = navigationAction(event.key);
    if (action) {
      heldKeys.add(event.key.length === 1 ? event.key.toLowerCase() : event.key);
      if (!lastNavigationTime) lastNavigationTime = performance.now();
      event.preventDefault();
      requestDraw();
      return;
    }
    if (camera.mode !== "local" || event.repeat) return;
    if (event.key === "[") camera.pose.heading = (camera.pose.heading - 5 + 360) % 360;
    else if (event.key === "]") camera.pose.heading = (camera.pose.heading + 5) % 360;
    else return;
    event.preventDefault();
    scheduleSave();
    requestDraw();
  });
  window.addEventListener("keyup", event => {
    if (event.key === "Shift") shiftHeld = false;
    const key = event.key.length === 1 ? event.key.toLowerCase() : event.key;
    if (navigationAction(event.key) && heldKeys.delete(key)) event.preventDefault();
    if (!heldKeys.size) lastNavigationTime = 0;
  });
  window.addEventListener("blur", clearHeldNavigation);
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) clearHeldNavigation();
  });
  window.addEventListener("resize", requestDraw);

  ui.setMode(camera.mode);
  // Normalise the URL now that every control has been restored: invalid or
  // stale values are replaced by what the viewer actually uses.
  saveNow();
  requestDraw();
}

start();
