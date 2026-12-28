// WebGL2 shaders for the tile mesh. This is the mesh-viewing core of the
// viewer's shaders with the multi-layer attribute machinery removed:
// each vertex carries one unit direction and one height.
import { elevationColorGLSL } from "./color.js";

export const VERTEX_SHADER = `#version 300 es
precision highp float;
in vec3 aUnit;
in float aHeight;
in float aMask;
in float aCrust;
in float aPlate;
in vec3 aSurface;
in float aSurfacePresent;
uniform mat4 uOrbitMvp;
uniform mat4 uLocalMvp;
uniform float uExaggeration;
uniform float uRadiusKm;
uniform float uLocalBlend;
uniform vec3 uFocus;
uniform vec3 uEast;
uniform vec3 uNorth;
out vec3 vNormal;
out vec3 vWorldPosition;
out float vHeight;
out float vAngularDistance;
out float vMask;
flat out float vCrust;
flat out float vPlate;
out vec3 vSurface;
out float vSurfacePresent;
void main() {
  vec3 globePoint = aUnit * (1.0 + aHeight * uExaggeration / uRadiusKm);
  float cosine = clamp(dot(aUnit, uFocus), -1.0, 1.0);
  float angle = acos(cosine);
  vec3 tangent = aUnit - cosine * uFocus;
  float tangentLength = length(tangent);
  vec3 direction = tangentLength > 1e-7 ? tangent / tangentLength : vec3(0.0);
  vec3 localPoint = vec3(
    angle * dot(direction, uEast),
    angle * dot(direction, uNorth),
    aHeight * uExaggeration / uRadiusKm
  );
  vec4 orbitClip = uOrbitMvp * vec4(globePoint, 1.0);
  vec4 localClip = uLocalMvp * vec4(localPoint, 1.0);
  gl_Position = mix(orbitClip, localClip, uLocalBlend);
  vWorldPosition = mix(globePoint, localPoint, uLocalBlend);
  vNormal = mix(aUnit, vec3(0.0, 0.0, 1.0), uLocalBlend);
  vAngularDistance = angle;
  vHeight = aHeight;
  vMask = aMask;
  vCrust = aCrust;
  vPlate = aPlate;
  vSurface = aSurface;
  vSurfacePresent = aSurfacePresent;
}`;

export const FRAGMENT_SHADER = `#version 300 es
precision highp float;
in vec3 vNormal;
in vec3 vWorldPosition;
in float vHeight;
in float vAngularDistance;
in float vMask;
flat in float vCrust;
flat in float vPlate;
in vec3 vSurface;
in float vSurfacePresent;
uniform float uLocalBlend;
uniform float uLocalLimit;
uniform float uTerrainShading;
uniform float uCavity;
uniform float uColorMix;
uniform float uFeatureMix;
uniform vec3 uFeatureColor;
uniform int uFeaturePacked;
uniform int uMaskRamp;
uniform vec3 uKeyLight;
uniform int uBaseMode;
out vec4 outColor;
${elevationColorGLSL()}
vec3 crustColor(float crust) {
  // Oceanic crust is blue, continental crust a muted land green.
  return mix(vec3(0.07, 0.22, 0.44), vec3(0.48, 0.55, 0.30), clamp(crust, 0.0, 1.0));
}
vec3 hsv2rgb(vec3 c) {
  vec3 p = abs(fract(c.xxx + vec3(0.0, 2.0 / 3.0, 1.0 / 3.0)) * 6.0 - 3.0);
  return c.z * mix(vec3(1.0), clamp(p - 1.0, 0.0, 1.0), c.y);
}
vec3 plateColor(float plate) {
  // A golden-angle hue walk, so neighbouring plate numbers differ clearly.
  return hsv2rgb(vec3(fract(plate * 0.61803398875), 0.55, 0.90));
}
uniform vec3 uRamp0;
uniform vec3 uRamp1;
uniform vec3 uRamp2;
uniform vec3 uRamp3;
uniform vec3 uRamp4;
vec3 scalarRamp(float t) {
  // Five stops supplied by the client, so each field keeps its own palette.
  float s = clamp(t, 0.0, 1.0) * 4.0;
  if (s < 1.0) return mix(uRamp0, uRamp1, s);
  if (s < 2.0) return mix(uRamp1, uRamp2, s - 1.0);
  if (s < 3.0) return mix(uRamp2, uRamp3, s - 2.0);
  return mix(uRamp3, uRamp4, s - 3.0);
}
void main() {
  if (uLocalBlend > 0.5 && vAngularDistance > uLocalLimit) discard;
  // uBaseMode picks the colour source: 0 the hypsometric ramp, 1 crust type,
  // 2 plate number, 3 the derived Surface albedo (falling back to the
  // hypsometric ramp for a tile whose /surface request failed).
  // uColorMix fades it out to neutral grey, so shape and shading can be
  // inspected without the colour; uFeatureMix fades in the colour of the
  // selected layer, weighted by its mask.
  vec3 base = elevationColor(vHeight);
  if (uBaseMode == 1) base = crustColor(vCrust);
  else if (uBaseMode == 2) base = plateColor(vPlate);
  else if (uBaseMode == 3 && vSurfacePresent > 0.5) base = vSurface;
  vec3 color = mix(vec3(0.8), base, uColorMix);
  vec3 featureColor = uFeatureColor;
  float featureMask = vMask;
  if (uFeaturePacked == 1) {
    // The mask byte packs intensity in the high nibble and the dominant
    // class (index + 1) in the low one. Interpolation between vertices
    // therefore blends density smoothly and only rounds the class. The class
    // palette is a golden-angle hue walk, so neighbouring classes differ.
    float packed = floor(vMask * 255.0 + 0.5);
    float intensity = floor(packed / 16.0);
    float index = mod(packed, 16.0);
    featureMask = intensity / 15.0;
    featureColor = index < 0.5
      ? vec3(0.0)
      : hsv2rgb(vec3(fract((index - 1.0) * 0.61803398875), 0.65, 1.0));
  }
  if (uMaskRamp == 1) {
    // A scalar field, not a feature: the mask byte is the normalized value,
    // so show the whole ramp rather than one layer's colour.
    featureColor = scalarRamp(vMask);
    featureMask = 1.0;
  }
  color = mix(color, featureColor, uFeatureMix * featureMask);
  vec3 radial = normalize(vNormal);
  vec3 terrainNormal = normalize(cross(dFdx(vWorldPosition), dFdy(vWorldPosition)));
  if (dot(terrainNormal, radial) < 0.0) terrainNormal = -terrainNormal;
  vec3 n = normalize(mix(radial, terrainNormal, uTerrainShading));
  vec3 keyLight = normalize(uKeyLight);
  vec3 fillLight = normalize(vec3(0.65, -0.35, 0.45));
  float diffuse = max(dot(n, keyLight), 0.0);
  float fill = max(dot(n, fillLight), 0.0);
  float slope = 1.0 - clamp(dot(n, radial), 0.0, 1.0);
  float cavity = 1.0 - uCavity * smoothstep(0.12, 0.75, slope) * 0.35;
  float light = (0.32 + 0.68 * diffuse + 0.12 * fill) * cavity;
  outColor = vec4(color * light, 1.0);
}`;
