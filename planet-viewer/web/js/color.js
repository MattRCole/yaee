// Hypsometric height ramp, in km above sea level.
//
// The shader ramp, kept exactly:
//   ocean  below 0 km: from deep navy at -6 km to a sea-level blue at 0 km
//   coast  0 km:       green
//   lowland 0.8 km:    olive
//   upland  2.5 km:    brown
//   mountain 5 km:     warm grey
//   peak    above 5 km: near white
// Ocean and land meet at 0 km with an intentional hard colour break at the
// shoreline. The two stop lists below feed the on-page legend.

export const OCEAN_STOPS = [
  { heightKm: -6, color: [0.015, 0.055, 0.16], name: "abyss" },
  { heightKm: 0, color: [0.10, 0.40, 0.58], name: "sea level" }
];

export const LAND_STOPS = [
  { heightKm: 0, color: [0.10, 0.34, 0.17], name: "coast" },
  { heightKm: 0.8, color: [0.55, 0.56, 0.30], name: "lowland" },
  { heightKm: 2.5, color: [0.50, 0.34, 0.22], name: "upland" },
  { heightKm: 5, color: [0.72, 0.70, 0.64], name: "mountain" },
  { heightKm: 8, color: [0.92, 0.92, 0.90], name: "peak" }
];

export const LEGEND_MIN_KM = -6;
export const LEGEND_MAX_KM = 8;

// GLSL for the same ramp; shaders.js splices it into the fragment shader.
export function elevationColorGLSL() {
  return `vec3 elevationColor(float h) {
  if (h < 0.0) {
    float t = clamp((h + 6000.0) / 6000.0, 0.0, 1.0);
    return mix(vec3(0.015, 0.055, 0.16), vec3(0.10, 0.40, 0.58), t);
  }
  if (h < 800.0) return mix(vec3(0.10, 0.34, 0.17), vec3(0.55, 0.56, 0.30), h / 800.0);
  if (h < 2500.0) return mix(vec3(0.55, 0.56, 0.30), vec3(0.50, 0.34, 0.22), (h - 800.0) / 1700.0);
  if (h < 5000.0) return mix(vec3(0.50, 0.34, 0.22), vec3(0.72, 0.70, 0.64), (h - 2500.0) / 2500.0);
  return vec3(0.92, 0.92, 0.90);
}`;
}

// featureColor returns a distinct colour for a layer type, from a golden-angle
// hue walk hashed from the name, so a layer always gets the same colour.
export function featureColor(name) {
  let hash = 0;
  for (let i = 0; i < name.length; i++) hash = (hash * 31 + name.charCodeAt(i)) >>> 0;
  return hslToRgb((hash * 137.508) % 360, 0.75, 0.58);
}

function hslToRgb(h, s, l) {
  const c = (1 - Math.abs(2 * l - 1)) * s;
  const x = c * (1 - Math.abs(((h / 60) % 2) - 1));
  const m = l - c / 2;
  let rgb;
  if (h < 60) rgb = [c, x, 0];
  else if (h < 120) rgb = [x, c, 0];
  else if (h < 180) rgb = [0, c, x];
  else if (h < 240) rgb = [0, x, c];
  else if (h < 300) rgb = [x, 0, c];
  else rgb = [c, 0, x];
  return rgb.map(v => v + m);
}

export function cssColor([r, g, b]) {
  const channel = value => Math.round(Math.max(0, Math.min(1, value)) * 255);
  return `rgb(${channel(r)} ${channel(g)} ${channel(b)})`;
}

// Vertical CSS gradient for the legend, sea level stitched where the ocean
// stops end and the land stops begin.
export function legendGradientCss() {
  const stops = [...OCEAN_STOPS, ...LAND_STOPS];
  const span = LEGEND_MAX_KM - LEGEND_MIN_KM;
  const parts = stops.map(stop =>
    `${cssColor(stop.color)} ${(((stop.heightKm - LEGEND_MIN_KM) / span) * 100).toFixed(2)}%`
  );
  return `linear-gradient(to top, ${parts.join(", ")})`;
}

// FIELD_RAMPS are five-stop colour ramps for scalar fields, keyed by ramp
// name. A field overlay uses one of them, so each kind of data reads with its
// own colour identity instead of one generic heat ramp.
export const FIELD_RAMPS = Object.freeze({
  terrain: [[0.03, 0.13, 0.31], [0.10, 0.40, 0.58], [0.16, 0.45, 0.23], [0.55, 0.38, 0.20], [0.93, 0.92, 0.89]],
  thermal: [[0.17, 0.24, 0.62], [0.29, 0.64, 0.85], [0.95, 0.95, 0.90], [0.91, 0.64, 0.24], [0.70, 0.15, 0.12]],
  water: [[0.42, 0.31, 0.16], [0.79, 0.70, 0.49], [0.50, 0.69, 0.41], [0.23, 0.56, 0.75], [0.09, 0.23, 0.45]],
  shadow: [[0.95, 0.95, 0.95], [0.73, 0.65, 0.79], [0.48, 0.37, 0.65], [0.24, 0.16, 0.36], [0.08, 0.05, 0.14]],
  earth: [[0.94, 0.90, 0.82], [0.80, 0.73, 0.54], [0.66, 0.53, 0.35], [0.42, 0.31, 0.20], [0.18, 0.13, 0.09]],
  diverging: [[0.13, 0.40, 0.67], [0.57, 0.77, 0.87], [0.94, 0.94, 0.94], [0.96, 0.65, 0.51], [0.70, 0.09, 0.17]],
  erosion: [[0.97, 0.97, 0.97], [1.00, 0.88, 0.55], [0.99, 0.68, 0.38], [0.89, 0.29, 0.20], [0.50, 0.00, 0.00]],
  pressure: [[0.18, 0.13, 0.45], [0.32, 0.42, 0.72], [0.85, 0.87, 0.80], [0.80, 0.55, 0.32], [0.55, 0.12, 0.10]],
  solar: [[0.10, 0.08, 0.22], [0.42, 0.16, 0.38], [0.86, 0.38, 0.24], [0.98, 0.72, 0.24], [1.00, 0.96, 0.70]],
  longwave: [[0.12, 0.10, 0.26], [0.38, 0.22, 0.48], [0.72, 0.42, 0.40], [0.94, 0.68, 0.36], [1.00, 0.93, 0.72]],
  cloud: [[0.05, 0.11, 0.26], [0.25, 0.42, 0.58], [0.62, 0.74, 0.80], [0.88, 0.92, 0.94], [1.00, 1.00, 1.00]]
});

// Weather field names may carry a temporal aggregation suffix, so the ramp
// is chosen for the base name.
const FIELD_SUFFIXES = ["_lowest_monthly", "_monthly", "_lowest_annual", "_annual"];

function fieldBaseName(name) {
  for (const suffix of FIELD_SUFFIXES) {
    if (name.endsWith(suffix)) return name.slice(0, -suffix.length);
  }
  return name;
}

// fieldRamp returns the ramp name for a field attribute. The rules are by
// name, so a new field gets a sensible ramp until it is listed.
export function fieldRamp(name) {
  const base = fieldBaseName(name);
  if (["temperature_c", "tas", "ts", "ta"].includes(base)) return "thermal";
  if (["precipitation", "precipitation_mm_per_year", "pr", "runoff",
       "evspsbl", "mrso", "snd"].includes(base)) return "water";
  if (base === "rain_shadow") return "shadow";
  if (["ua", "va", "hfss", "hfls"].includes(base)) return "diverging";
  if (base === "ps") return "pressure";
  if (["rsds", "rsdt", "rsus", "rsut"].includes(base)) return "solar";
  if (["rlut", "rlds", "rlus"].includes(base)) return "longwave";
  if (["hus", "cl", "siconc", "albedo"].includes(base)) return "cloud";
  if (base === "drainage_area") return "water";
  if (base === "soil_depth" || base === "sediment_depth" || base === "thickness") return "earth";
  if (base === "hillslope_change_km" || base === "soil_change_km") return "diverging";
  if (base === "fluvial_erosion_km") return "erosion";
  return "terrain";
}

// hsvToRgb mirrors the shader's hsv2rgb, so a swatch drawn in the page matches
// the colour the globe uses for the same index.
export function hsvToRgb(h, s, v) {
  const offsets = [0, 2 / 3, 1 / 3];
  return offsets.map(offset => {
    const p = Math.abs((((h + offset) % 1 + 1) % 1) * 6 - 3);
    const channel = Math.max(0, Math.min(1, p - 1));
    return v * (1 + (channel - 1) * s);
  });
}

// classColor is the colour of the index-th oracle class: the same golden-angle
// hue walk the shader uses for packed classes.
export function classColor(index) {
  return hsvToRgb((index * 0.61803398875) % 1, 0.65, 1);
}

// rgb255ToUnit converts one /meta surface colour (RGB 0..255) to the 0..1
// floats the shader and CSS helpers use.
export function rgb255ToUnit(color, fallback = [0, 0, 0]) {
  if (!Array.isArray(color) || color.length < 3) return [...fallback];
  return color.slice(0, 3).map(value => {
    const number = Number(value);
    if (!Number.isFinite(number)) return 0;
    return Math.max(0, Math.min(1, number / 255));
  });
}

export function parseSurfaceClasses(classes) {
  if (!Array.isArray(classes)) return [];
  return classes.map(entry => {
    const name = typeof entry?.name === "string" ? entry.name : "";
    const label = typeof entry?.label === "string" && entry.label ? entry.label : name;
    return { name, label, color: rgb255ToUnit(entry?.color) };
  });
}

// Ocean stops are sorted by height so the atlas gradient runs from the
// deepest stop to sea level even if /meta lists them out of order.
export function parseSurfaceOceanStops(stops) {
  if (!Array.isArray(stops)) return [];
  return stops
    .map(entry => {
      const heightKm = Number(entry?.height_km);
      return {
        heightKm: Number.isFinite(heightKm) ? heightKm : 0,
        color: rgb255ToUnit(entry?.color)
      };
    })
    .sort((a, b) => a.heightKm - b.heightKm);
}

export function parseSurfaceThresholds(thresholds) {
  if (!thresholds || typeof thresholds !== "object" || Array.isArray(thresholds)) return {};
  const parsed = {};
  for (const [key, value] of Object.entries(thresholds)) {
    const number = Number(value);
    if (Number.isFinite(number)) parsed[key] = number;
  }
  return parsed;
}

export function parseSurfaceInputs(inputs) {
  if (!Array.isArray(inputs)) return [];
  return inputs
    .filter(value => typeof value === "string" && value.trim() !== "")
    .map(value => value.trim());
}

// parseSurface normalises /meta's surface member, or returns null when the
// world has no usable climate for the Surface view.
export function parseSurface(surface) {
  if (!surface || typeof surface !== "object" || surface.available !== true) return null;
  return {
    available: true,
    missing: Array.isArray(surface.missing) ? surface.missing.map(String) : [],
    summary: typeof surface.summary === "string" ? surface.summary : "",
    lookFor: typeof surface.look_for === "string" ? surface.look_for : "",
    inputs: parseSurfaceInputs(surface.inputs),
    classes: parseSurfaceClasses(surface.classes),
    oceanStops: parseSurfaceOceanStops(surface.ocean_stops),
    thresholds: parseSurfaceThresholds(surface.thresholds),
    riverMinDrainageKm2: Number.isFinite(surface.river_min_drainage_km2)
      ? surface.river_min_drainage_km2
      : null,
    lakeMinDepthKm: Number.isFinite(surface.lake_min_depth_km)
      ? surface.lake_min_depth_km
      : null
  };
}
