// Preset files: the {name, description, layers} object that fengine's preset
// command reads and writes, so a stack tuned in the viewer can be handed to
// the CLI and back. The layers array alone is also a valid stack file.

// isLayer reports whether value looks like a stack entry: an object with a
// string type. The other members are the feature's business, not ours.
function isLayer(value) {
  return Boolean(value) && typeof value === "object" && typeof value.type === "string";
}

// readPreset parses a preset object or a bare stack array and returns a
// normalised {name, description, layers}. It throws on anything else.
export function readPreset(text) {
  let data;
  try {
    data = JSON.parse(text);
  } catch (error) {
    throw new Error(`not JSON: ${error.message}`);
  }
  const preset = Array.isArray(data) ? { layers: data } : data;
  if (!preset || typeof preset !== "object" || !Array.isArray(preset.layers)) {
    throw new Error("not a preset: expected a layers array or an object with one");
  }
  preset.layers.forEach((layer, index) => {
    if (!isLayer(layer)) throw new Error(`layer ${index} has no type`);
  });
  return {
    name: typeof preset.name === "string" ? preset.name : "",
    description: typeof preset.description === "string" ? preset.description : "",
    layers: preset.layers
  };
}

// writePreset returns indented JSON, so a preset is readable and diffs well.
export function writePreset({ name = "", description = "", layers }) {
  return JSON.stringify({ name, description, layers }, null, 2) + "\n";
}
