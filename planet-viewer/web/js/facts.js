// Fact lookups for the clicked point: the /facts request, the mock stand-in,
// and the floating panel that lists the result. A fact is one connected
// region of one feature layer's influence (PROTOCOL.md, "Requests").
import { radians } from "./math.js";

export const FACTS_BASE_URL = "/facts";

const numberOr = (value, fallback) =>
  typeof value === "number" && Number.isFinite(value) ? value : fallback;

// Validate a /facts payload and give every fact the full record shape, so a
// server that predates a field cannot crash the panel. influence_here is null
// when the server does not send it.
export function normalizeFacts(payload) {
  if (!Array.isArray(payload)) throw new Error("facts: response is not an array");
  return payload.map(entry => {
    if (!entry || typeof entry !== "object") throw new Error("facts: entry is not an object");
    return {
      id: String(entry.id ?? ""),
      feature: String(entry.feature ?? "unknown"),
      lat: numberOr(entry.lat, 0),
      lon: numberOr(entry.lon, 0),
      radius_km: numberOr(entry.radius_km, 0),
      area_km2: numberOr(entry.area_km2, 0),
      dz_min_km: numberOr(entry.dz_min_km, 0),
      dz_max_km: numberOr(entry.dz_max_km, 0),
      dz_mean_km: numberOr(entry.dz_mean_km, 0),
      influence_max: numberOr(entry.influence_max, 0),
      influence_here: entry.influence_here == null ? null : numberOr(entry.influence_here, 0)
    };
  });
}

// GET /facts?lat=..&lon=.. as the parsed fact array. Degrees are sent with
// six decimals, which is finer than the world's sample spacing.
export async function fetchFacts(baseUrl, latitude, longitude) {
  const url = `${baseUrl}?lat=${encodeURIComponent(latitude.toFixed(6))}` +
    `&lon=${encodeURIComponent(longitude.toFixed(6))}`;
  const response = await fetch(url);
  if (!response.ok) throw new Error(`facts: HTTP ${response.status}`);
  return normalizeFacts(await response.json());
}

// Deterministic synthetic facts for ?mock=1, where there is no server: a ridge
// everywhere and, on land, an orogeny. Their feature names are mock_* so the
// panel makes clear they are not real layers.
export function mockFacts(latitude, longitude, heightKm = 0) {
  const phase = Math.sin(radians(latitude) * 7 + radians(longitude) * 11) * 0.5 + 0.5;
  const land = Math.max(0, heightKm);
  const facts = [{
    id: "mock#ridge",
    feature: "mock_ridge",
    lat: latitude,
    lon: longitude,
    radius_km: 180 + 520 * phase,
    area_km2: Math.round(40000 + 900000 * phase),
    dz_min_km: 0,
    dz_max_km: 0.2 + land * 0.4,
    dz_mean_km: 0.1 + land * 0.2,
    influence_max: 0.35 + 0.6 * phase,
    influence_here: 0.2 + 0.5 * phase
  }];
  if (heightKm > 0.2) {
    facts.push({
      id: "mock#orogeny",
      feature: "mock_orogeny",
      lat: latitude,
      lon: longitude,
      radius_km: 90 + 260 * (1 - phase),
      area_km2: Math.round(12000 + 180000 * (1 - phase)),
      dz_min_km: 0.05,
      dz_max_km: 0.8 + land * 0.6,
      dz_mean_km: 0.3 + land * 0.3,
      influence_max: 0.5 + 0.45 * (1 - phase),
      influence_here: 0.3 + 0.4 * (1 - phase)
    });
  }
  return facts;
}

const FEATURE_LABELS = {
  andean_belt: "Andean belt",
  himalayan_belt: "Himalayan belt",
  arc_volcanoes: "Arc volcanoes",
  collision_belt: "Collision belt",
  flood_basalt: "Flood basalt",
  intracratonic_basin: "Intracratonic basin",
  ocean_ridge: "Ocean ridge",
  rift_relief: "Rift relief",
  transform_fabric: "Transform fabric"
};

// Human label for a layer type; unknown types fall back to their words.
export function featureLabel(feature) {
  if (FEATURE_LABELS[feature]) return FEATURE_LABELS[feature];
  const words = String(feature).replace(/_/g, " ").trim();
  return words ? words[0].toUpperCase() + words.slice(1) : "Unknown feature";
}

// Fixed digits plus thousands separators, independent of the browser locale.
function formatNumber(value, digits) {
  const fixed = numberOr(value, 0).toFixed(digits);
  const [whole, fraction] = fixed.split(".");
  const grouped = whole.replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  return fraction ? `${grouped}.${fraction}` : grouped;
}

function formatPosition({ latitude, longitude }) {
  const northSouth = latitude >= 0 ? "N" : "S";
  const eastWest = longitude >= 0 ? "E" : "W";
  return `${Math.abs(latitude).toFixed(2)}° ${northSouth}, ` +
    `${Math.abs(longitude).toFixed(2)}° ${eastWest}`;
}

function factRow(fact) {
  const row = document.createElement("div");
  row.className = "fact";

  const name = document.createElement("div");
  name.className = "fact-name";
  name.textContent = featureLabel(fact.feature);

  const stats = document.createElement("dl");
  stats.className = "fact-stats";
  const influence = fact.influence_here == null
    ? `max ${formatNumber(fact.influence_max, 2)}`
    : `${formatNumber(fact.influence_here, 2)} here · ` +
      `${formatNumber(fact.influence_max, 2)} max`;
  for (const [label, value] of [
    ["area", `${formatNumber(fact.area_km2, 0)} km²`],
    ["radius", `${formatNumber(fact.radius_km, 1)} km`],
    ["height", `${formatNumber(fact.dz_min_km, 2)}–${formatNumber(fact.dz_max_km, 2)} km · ` +
      `mean ${formatNumber(fact.dz_mean_km, 2)}`],
    ["influence", influence]
  ]) {
    const term = document.createElement("dt");
    term.textContent = label;
    const detail = document.createElement("dd");
    detail.textContent = value;
    stats.append(term, detail);
  }

  row.append(name, stats);
  return row;
}

function messageRow(className, text) {
  const row = document.createElement("div");
  row.className = `fact ${className}`;
  row.textContent = text;
  return row;
}

// The floating fact panel. It is created on demand, positioned at the click
// point (clamped to the viewport), and closes on its button or Escape. show()
// replaces whatever was there, so a second click reuses the same panel.
export function createFactWindow() {
  const panel = document.createElement("aside");
  panel.id = "factWindow";
  panel.className = "fact-window";
  panel.hidden = true;
  panel.setAttribute("aria-label", "Features at the clicked point");
  panel.setAttribute("aria-live", "polite");

  const header = document.createElement("div");
  header.className = "fact-header";
  const title = document.createElement("span");
  title.className = "fact-title";
  const closeButton = document.createElement("button");
  closeButton.type = "button";
  closeButton.className = "fact-close";
  closeButton.setAttribute("aria-label", "Close the feature window");
  closeButton.textContent = "×";
  header.append(title, closeButton);

  const body = document.createElement("div");
  body.className = "fact-body";
  panel.append(header, body);
  document.body.appendChild(panel);

  function close() {
    panel.hidden = true;
    body.replaceChildren();
  }

  closeButton.addEventListener("click", close);
  window.addEventListener("keydown", event => {
    if (event.key === "Escape" && !panel.hidden) {
      event.preventDefault();
      close();
    }
  });

  function place(clientX, clientY) {
    const margin = 10;
    const gap = 14;
    const box = panel.getBoundingClientRect();
    let left = clientX + gap;
    let top = clientY + gap;
    if (left + box.width > window.innerWidth - margin) {
      left = Math.max(margin, clientX - box.width - gap);
    }
    if (top + box.height > window.innerHeight - margin) {
      top = Math.max(margin, clientY - box.height - gap);
    }
    panel.style.left = `${left}px`;
    panel.style.top = `${top}px`;
  }

  function open(content, at) {
    title.textContent = content.title;
    body.replaceChildren(...content.rows);
    panel.hidden = false;
    place(at.x, at.y);
  }

  function show(facts, point, at) {
    open({
      title: facts.length
        ? `${formatPosition(point)} · ${facts.length} ` +
          `${facts.length === 1 ? "feature" : "features"}`
        : `No features at ${formatPosition(point)}`,
      rows: facts.length
        ? facts.map(factRow)
        : [messageRow("empty", "No feature region covers this point.")]
    }, at);
  }

  function showError(message, point, at) {
    open({
      title: formatPosition(point),
      rows: [messageRow("error", `Facts unavailable: ${message}`)]
    }, at);
  }

  return { show, showError, close, element: panel };
}
