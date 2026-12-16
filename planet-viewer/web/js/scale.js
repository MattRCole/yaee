// The distance bar: a zoom-aware scale in km over the globe. It is for the
// local camera only, which looks straight down at its focus, so it measures a
// short arc east of the focus through the same matrix the globe is drawn with
// and assumes the bar is read near the centre of the view.
import { normalize, projectPoint } from "./math.js";

// TARGET_PX is the widest a bar is drawn; ARCS are the arc lengths in radians
// tried until one spans enough pixels to measure.
const TARGET_PX = 120;
const ARCS = [0.001, 0.01, 0.1];
const MIN_SPAN_PX = 20;

// localPoint converts a unit direction to the local camera's tangent-plane
// coordinates, as the vertex shader does: angle east and north from the focus,
// at sea level.
function localPoint(frame, p) {
  const focus = frame.frame.focus;
  const east = frame.frame.east;
  const north = frame.frame.north;
  const cosine = Math.min(1, Math.max(-1, p[0] * focus[0] + p[1] * focus[1] + p[2] * focus[2]));
  const angle = Math.acos(cosine);
  let tx = p[0] - cosine * focus[0];
  let ty = p[1] - cosine * focus[1];
  let tz = p[2] - cosine * focus[2];
  const length = Math.hypot(tx, ty, tz);
  if (length > 1e-7) {
    tx /= length;
    ty /= length;
    tz /= length;
  }
  return [
    angle * (tx * east[0] + ty * east[1] + tz * east[2]),
    angle * (tx * north[0] + ty * north[1] + tz * north[2]),
    0
  ];
}

// projectedSpan returns the pixel distance between two unit directions in the
// local view.
function projectedSpan(frame, a, b, width, height) {
  const pa = projectPoint(frame.localMvp, localPoint(frame, a));
  const pb = projectPoint(frame.localMvp, localPoint(frame, b));
  if (!pa || !pb) return null;
  const dx = (pa.x - pb.x) * width / 2;
  const dy = (pa.y - pb.y) * height / 2;
  return Math.hypot(dx, dy);
}

// kilometresPerPixel measures the ground scale at the focus, in km per CSS
// pixel, or 0 when the arc cannot be projected.
function kilometresPerPixel(frame, width, height, radiusKm) {
  const focus = frame.frame.focus;
  const east = frame.frame.east;
  let measured = null;
  for (const arc of ARCS) {
    const point = normalize([
      focus[0] + arc * east[0],
      focus[1] + arc * east[1],
      focus[2] + arc * east[2]
    ]);
    const span = projectedSpan(frame, focus, point, width, height);
    if (span === null) continue;
    measured = { arc, span };
    if (span >= MIN_SPAN_PX) break;
  }
  if (!measured || !(measured.span > 0)) return 0;
  return measured.arc * radiusKm / measured.span;
}

// niceLength returns the largest of 1, 2, or 5 times a power of ten km that
// fits in the target width.
export function niceLength(kmPerPixel) {
  const targetKm = kmPerPixel * TARGET_PX;
  let best = 0.01;
  for (let exponent = -2; exponent <= 7; exponent++) {
    for (const mantissa of [1, 2, 5]) {
      const length = mantissa * 10 ** exponent;
      if (length <= targetKm) best = length;
    }
  }
  return best;
}

function formatLength(lengthKm) {
  return lengthKm >= 1 ? `${lengthKm} km` : `${Math.round(lengthKm * 1000)} m`;
}

export function createScaleBar() {
  const bar = document.getElementById("scaleBar");
  const line = document.getElementById("scaleLine");
  const label = document.getElementById("scaleLabel");
  let lastText = "";
  return {
    update(frame, width, height, radiusKm) {
      bar.hidden = frame.localBlend < 0.5;
      if (bar.hidden) return;
      const kmPerPixel = kilometresPerPixel(frame, width, height, radiusKm);
      if (!(kmPerPixel > 0)) return;
      const length = niceLength(kmPerPixel);
      line.style.width = `${(length / kmPerPixel).toFixed(1)}px`;
      const text = formatLength(length);
      if (text !== lastText) {
        label.textContent = text;
        lastText = text;
      }
    }
  };
}
