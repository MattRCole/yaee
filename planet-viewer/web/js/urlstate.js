// Viewer state in the URL query string: camera mode and pose, the colour and
// relief sliders, the base colour, and the selected feature layer. Parsing and
// serialisation are pure so node can test them; main.js only wires them to the
// camera, the DOM controls and history.replaceState.
//
// The tuned layer stack is deliberately not here: it is large JSON that the
// server already keeps at /stack (PUT), so it survives a refresh on its own.
// ?mock and ?n are generation options rather than viewer state; they are left
// untouched, as is any other parameter this module does not know.
//
// Keys: mode=orbit|local, lat and lon (degrees), alt (km), heading and pitch
// (degrees), color and featureMix (0..1), relief (1..30),
// base=elevation|crust|plate|surface, feature=<layer type>,
// field=<attribute name>, component=<zero-based component index of field>.
// Surface is accepted only when /meta.surface.available is true; otherwise
// it falls back to elevation.

const DEGREE_DECIMALS = 4;
const VALUE_DECIMALS = 2;
const MAX_EXAGGERATION = 30;
const MAX_PITCH = 85;
// camera.js caps the altitude at 19 planet radii.
const MAX_RADII = 19;
const MAX_LATITUDE = 90;

// The viewer's defaults, mirrored from Camera's default pose and from the
// control values in index.html. A saved URL only carries values that differ,
// so a link stays short and a missing parameter means "the default".
export const VIEW_DEFAULTS = Object.freeze({
  mode: "orbit",
  focus: Object.freeze({ latitude: 0, longitude: 0 }),
  altitudeKm: 16562,
  heading: 0,
  pitch: 35,
  colorMix: 1,
  exaggeration: 1,
  baseColor: "elevation",
  featureLayer: "",
  featureMix: 0.8,
  field: "",
  component: 0
});

export const CAMERA_MODES = Object.freeze(["orbit", "local"]);
export const BASE_COLORS = Object.freeze(["elevation", "crust", "plate", "surface"]);

// baseModeFor maps a base-colour name to the shader's uBaseMode value:
// 0 elevation, 1 crust, 2 plate, 3 surface.
export function baseModeFor(baseColor) {
  const index = BASE_COLORS.indexOf(baseColor);
  return index < 0 ? 0 : index;
}

export function baseColorFor(baseMode) {
  return BASE_COLORS[baseMode] ?? BASE_COLORS[0];
}

// resolveBaseColor accepts Surface only when the world has surface data.
export function resolveBaseColor(baseColor, surfaceAvailable = false) {
  if (baseColor === "surface" && !surfaceAvailable) return VIEW_DEFAULTS.baseColor;
  return BASE_COLORS.includes(baseColor) ? baseColor : VIEW_DEFAULTS.baseColor;
}

// Every key this module owns. Writing replaces them all, so a stale value
// cannot survive once the state it described is gone.
const MANAGED_KEYS = Object.freeze([
  "mode", "lat", "lon", "alt", "heading", "pitch",
  "color", "relief", "base", "feature", "featureMix", "field", "component"
]);

function clamp(value, low, high) {
  return Math.max(low, Math.min(high, value));
}

function wrap360(value) {
  return ((value % 360) + 360) % 360;
}

function normalizedLongitude(value) {
  return ((value + 180) % 360 + 360) % 360 - 180;
}

// A finite number from the query, or the fallback for absent, empty, or
// unparseable values. Never returns NaN.
function numberOr(params, key, fallback) {
  const raw = params.get(key);
  if (raw === null || raw.trim() === "") return fallback;
  const value = Number(raw);
  return Number.isFinite(value) ? value : fallback;
}

function clampedParam(params, key, fallback, low, high) {
  return clamp(numberOr(params, key, fallback), low, high);
}

// A non-negative integer from the query, or the fallback for absent, empty,
// negative, or malformed values. Decimals are malformed rather than rounded.
function nonNegativeIntegerOr(params, key, fallback) {
  const raw = params.get(key);
  if (raw === null) return fallback;
  const text = raw.trim();
  if (!/^\d+$/.test(text)) return fallback;
  const value = Number(text);
  return Number.isSafeInteger(value) ? value : fallback;
}

// Two decimals for most values, four for degrees. Trailing zeros go, and -0
// becomes 0 so a round-trip cannot change the text of the URL.
function format(value, decimals) {
  const rounded = Number(value.toFixed(decimals));
  return String(rounded === 0 ? 0 : rounded);
}

// Read viewer state from a query string (window.location.search, or "").
// Unknown keys are ignored; every invalid or out-of-range value falls back to
// its default or is clamped, so an old or hand-edited URL still opens a world.
export function readViewState(
  search = "", { radiusKm = 6370, surfaceAvailable = false } = {}
) {
  const params = new URLSearchParams(search);
  const mode = params.get("mode");
  const base = params.get("base");
  const feature = params.get("feature");
  const field = params.get("field");
  const longitude = numberOr(params, "lon", VIEW_DEFAULTS.focus.longitude);
  return {
    mode: CAMERA_MODES.includes(mode) ? mode : VIEW_DEFAULTS.mode,
    focus: {
      latitude: clampedParam(
        params, "lat", VIEW_DEFAULTS.focus.latitude, -MAX_LATITUDE, MAX_LATITUDE
      ),
      longitude: normalizedLongitude(longitude)
    },
    altitudeKm: clampedParam(
      params, "alt", VIEW_DEFAULTS.altitudeKm, 1, MAX_RADII * radiusKm
    ),
    heading: wrap360(numberOr(params, "heading", VIEW_DEFAULTS.heading)),
    pitch: clampedParam(params, "pitch", VIEW_DEFAULTS.pitch, 0, MAX_PITCH),
    colorMix: clampedParam(params, "color", VIEW_DEFAULTS.colorMix, 0, 1),
    exaggeration: clampedParam(
      params, "relief", VIEW_DEFAULTS.exaggeration, 1, MAX_EXAGGERATION
    ),
    baseColor: resolveBaseColor(base, surfaceAvailable),
    featureLayer: feature === null ? VIEW_DEFAULTS.featureLayer : feature.trim(),
    featureMix: clampedParam(params, "featureMix", VIEW_DEFAULTS.featureMix, 0, 1),
    field: field === null ? VIEW_DEFAULTS.field : field.trim(),
    component: nonNegativeIntegerOr(params, "component", VIEW_DEFAULTS.component)
  };
}

// Serialise viewer state into a query string, keeping parameters this module
// does not own (?mock, ?n, ...) exactly as they were. Values equal to the
// default are omitted. The returned string has no leading "?".
export function viewStateSearch(
  state, currentSearch = "", { radiusKm = 6370, surfaceAvailable = false } = {}
) {
  const params = new URLSearchParams(currentSearch);
  for (const key of MANAGED_KEYS) params.delete(key);

  // Validate through the same reader as a URL would be, so a caller cannot
  // write a value that would come back different.
  const raw = new URLSearchParams();
  const put = (key, value) => {
    if (value !== undefined && value !== null) raw.set(key, String(value));
  };
  put("mode", state.mode);
  put("lat", state.focus?.latitude);
  put("lon", state.focus?.longitude);
  put("alt", state.altitudeKm);
  put("heading", state.heading);
  put("pitch", state.pitch);
  put("color", state.colorMix);
  put("relief", state.exaggeration);
  put("base", state.baseColor);
  put("feature", state.featureLayer);
  put("featureMix", state.featureMix);
  put("field", state.field);
  put("component", state.component);
  const view = readViewState(raw, { radiusKm, surfaceAvailable });

  const setIfChanged = (key, value, fallback, decimals) => {
    const text = format(value, decimals);
    if (text !== format(fallback, decimals)) params.set(key, text);
  };
  if (view.mode !== VIEW_DEFAULTS.mode) params.set("mode", view.mode);
  setIfChanged("lat", view.focus.latitude, VIEW_DEFAULTS.focus.latitude, DEGREE_DECIMALS);
  setIfChanged("lon", view.focus.longitude, VIEW_DEFAULTS.focus.longitude, DEGREE_DECIMALS);
  setIfChanged("alt", view.altitudeKm, VIEW_DEFAULTS.altitudeKm, VALUE_DECIMALS);
  setIfChanged("heading", view.heading, VIEW_DEFAULTS.heading, VALUE_DECIMALS);
  setIfChanged("pitch", view.pitch, VIEW_DEFAULTS.pitch, VALUE_DECIMALS);
  setIfChanged("color", view.colorMix, VIEW_DEFAULTS.colorMix, VALUE_DECIMALS);
  setIfChanged("relief", view.exaggeration, VIEW_DEFAULTS.exaggeration, VALUE_DECIMALS);
  if (view.baseColor !== VIEW_DEFAULTS.baseColor) params.set("base", view.baseColor);
  if (view.featureLayer) params.set("feature", view.featureLayer);
  setIfChanged(
    "featureMix", view.featureMix, VIEW_DEFAULTS.featureMix, VALUE_DECIMALS
  );
  if (view.field) params.set("field", view.field);
  if (view.component !== VIEW_DEFAULTS.component) {
    params.set("component", String(view.component));
  }
  return params.toString();
}
