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
