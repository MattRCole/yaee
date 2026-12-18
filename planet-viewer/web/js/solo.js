// Solo (highlight) mode for the tuner: show one feature's effect at a time.
//
// A disabled layer is skipped entirely, while a layer with weight 0 still
// evaluates (and still carries its mask), so a solo disables the other layers
// instead of zeroing their weights.
//
// A session remembers the stack and the feature-colour selection from before
// the solo, plus the highlighted type. tuner.js keeps it in sessionStorage: it
// survives a reload of the same tab, but not a new tab, and restoredSession
// only accepts it while the server's stack is still the solo it describes, so
// a stack changed elsewhere is never silently overwritten.
//
// Edits made while soloed change the live stack only. Ending the solo restores
// the remembered stack exactly, and switching the solo starts from it too.

// soloedType reports the type of the only enabled layer when every other layer
// is disabled, or null when the stack is not a solo. A one-layer stack is not
// a solo: there is nothing to mute, so highlighting it changes nothing.
export function soloedType(layers) {
  if (!Array.isArray(layers) || layers.length < 2) return null;
  let found = null;
  for (const layer of layers) {
    if (!layer.enabled) continue;
    if (found !== null) return null;
    found = layer.type;
  }
  return found;
}

// soloStack returns a copy of layers in which only type is enabled. Weights,
// modes, seeds and parameters are untouched: a disabled layer is skipped,
// while a zero weight would still be evaluated.
export function soloStack(layers, type) {
  return layers.map(layer => ({ ...layer, enabled: layer.type === type }));
}

function copyLayers(layers) {
  return layers.map(layer => ({ ...layer }));
}

// restore returns the stack and feature-colour selection a session remembers,
// as copies so a later solo cannot mutate what an earlier one saved.
export function restore(session) {
  return { layers: copyLayers(session.layers), featureLayer: session.featureLayer };
}

// toggleSolo is one highlight click, or a feature-colour selection made while
// soloed. session is null or a session, layers and featureLayer are the live
// stack and selection, and type is the clicked or selected layer.
//
// It returns the next { session, layers, featureLayer, changed }. Clicking the
// highlighted type restores the remembered stack and selection. Clicking
// another type switches the solo to it while still remembering the original
// stack, so one un-highlight always returns to the pre-solo state.
export function toggleSolo(session, layers, featureLayer, type) {
  if (session && session.type === type) {
    return { session: null, ...restore(session), changed: true };
  }
  const base = session ? session.layers : layers;
  if (!base.some(layer => layer.type === type)) {
    return { session, layers, featureLayer, changed: false };
  }
  return {
    session: session
      ? { ...session, type }
      : { layers: copyLayers(layers), featureLayer, type },
    layers: soloStack(base, type),
    featureLayer: type,
    changed: true
  };
}

// restoredSession accepts a stored session only when the server's current
// stack is still the solo it describes: the same highlighted type and the same
// layers in the same order. A stack replaced since, changed in another tab, or
// a malformed value returns null, and the page starts without a solo.
export function restoredSession(stored, layers) {
  if (!stored || typeof stored !== "object") return null;
  if (typeof stored.type !== "string" || typeof stored.featureLayer !== "string") return null;
  if (!Array.isArray(stored.layers) || stored.layers.length !== layers.length) return null;
  if (soloedType(layers) !== stored.type) return null;
  for (let at = 0; at < layers.length; at++) {
    if (!stored.layers[at] || stored.layers[at].type !== layers[at].type) return null;
  }
  return {
    layers: copyLayers(stored.layers),
    featureLayer: stored.featureLayer,
    type: stored.type
  };
}

// readSession parses stored text and validates it against the live stack.
export function readSession(text, layers) {
  if (!text) return null;
  let stored;
  try {
    stored = JSON.parse(text);
  } catch {
    return null;
  }
  return restoredSession(stored, layers);
}
