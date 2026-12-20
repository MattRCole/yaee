// The live layer stack: read it and replace it on the server.

export const STACK_BASE_URL = "/stack";
export const CLASSES_BASE_URL = "/classes";
export const LAYERS_BASE_URL = "/layers";

// fetchClasses returns the oracle classes a layer declares, in its order.
export async function fetchClasses(layer, baseUrl = CLASSES_BASE_URL) {
  const response = await fetch(`${baseUrl}?layer=${encodeURIComponent(layer)}`);
  if (!response.ok) throw new Error(`classes: HTTP ${response.status}`);
  return response.json();
}

export async function fetchStack(baseUrl = STACK_BASE_URL) {
  const response = await fetch(baseUrl);
  if (!response.ok) throw new Error(`stack: HTTP ${response.status}`);
  return response.json();
}

// fetchLayers returns the metadata of every registered feature type: its
// summary and the params it declares, so the tuner builds controls from the
// registry instead of a hard-coded list.
export async function fetchLayers(baseUrl = LAYERS_BASE_URL) {
  const response = await fetch(baseUrl);
  if (!response.ok) throw new Error(`layers: HTTP ${response.status}`);
  return response.json();
}

export async function putStack(layers, baseUrl = STACK_BASE_URL) {
  const response = await fetch(baseUrl, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(layers)
  });
  if (!response.ok) {
    throw new Error(`stack: HTTP ${response.status} ${await response.text()}`);
  }
  return response.json();
}
