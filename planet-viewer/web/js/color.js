// Hypsometric height ramp, in km above sea level.
//
// The shader ramp is the one the world-sim viewer used, kept exactly:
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
  erosion: [[0.97, 0.97, 0.97], [1.00, 0.88, 0.55], [0.99, 0.68, 0.38], [0.89, 0.29, 0.20], [0.50, 0.00, 0.00]]
});

// fieldRamp returns the ramp name for a field attribute. The rules are by
// name, so a new field gets a sensible ramp until it is listed.
export function fieldRamp(name) {
  if (name === "temperature_c") return "thermal";
  if (name === "rain_shadow") return "shadow";
  if (name === "precipitation" || name === "runoff" || name === "drainage_area") return "water";
  if (name === "soil_depth" || name === "sediment_depth" || name === "thickness") return "earth";
  if (name === "hillslope_change_km" || name === "soil_change_km") return "diverging";
  if (name === "fluvial_erosion_km") return "erosion";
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
