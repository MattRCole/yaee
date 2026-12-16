// WebGL2 shaders for the tile mesh. This is the mesh-viewing core of the
// world-sim viewer's shaders with the multi-layer attribute machinery removed:
// each vertex carries one unit direction and one height.
import { elevationColorGLSL } from "./color.js";

export const VERTEX_SHADER = `#version 300 es
precision highp float;
in vec3 aUnit;
in float aHeight;
in float aMask;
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
}`;

export const FRAGMENT_SHADER = `#version 300 es
precision highp float;
in vec3 vNormal;
in vec3 vWorldPosition;
in float vHeight;
in float vAngularDistance;
in float vMask;
uniform float uLocalBlend;
uniform float uLocalLimit;
uniform float uTerrainShading;
uniform float uCavity;
uniform float uColorMix;
uniform float uFeatureMix;
uniform vec3 uFeatureColor;
uniform vec3 uKeyLight;
out vec4 outColor;
${elevationColorGLSL()}
void main() {
  if (uLocalBlend > 0.5 && vAngularDistance > uLocalLimit) discard;
  // uColorMix fades the hypsometric ramp out to neutral grey, so shape and
  // shading can be inspected without the colour; uFeatureMix fades in the
  // colour of the selected layer, weighted by its mask.
  vec3 color = mix(vec3(0.8), elevationColor(vHeight), uColorMix);
  color = mix(color, uFeatureColor, uFeatureMix * vMask);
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
