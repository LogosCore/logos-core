import { rgba, surface, type Frame, type FxEngine, type Rgb } from "./prompt-fx-engine"
import {
  MAX_BLASTS,
  PYRO_NOISE_SIZE,
  blastBounds,
  buildPyroNoise3D,
  capState,
  cloudWidthForCommand,
  commandSpanCenterX,
  commandSpanWidth,
  createBlast,
  shakeOffset,
  stepBlast,
  whiteoutAlpha,
  type BlastRect,
  type FalloutBlast,
} from "./prompt-fx-fallout-model"
import { mayFlash } from "./prompt-fx-model"

// Volumetric 3D raymarched mushroom cloud renderer (shared offscreen WebGL2
// scratch context so any number of open console tabs share a single GPU
// context, compiled shader, and 32^3 Perlin-Worley 3D noise texture).

const VERT_SRC = `#version 300 es
const vec2 POS[3] = vec2[3](vec2(-1.0, -1.0), vec2(3.0, -1.0), vec2(-1.0, 3.0));
void main() {
  gl_Position = vec4(POS[gl_VertexID], 0.0, 1.0);
}
`

const FRAG_SRC = `#version 300 es
precision highp float;
precision highp sampler3D;

uniform sampler3D uNoise;
uniform vec2 uQuadOrigin;
uniform vec2 uQuadSize;
uniform vec2 uGroundZero;
uniform float uScale;
uniform float uCapRyNorm;
uniform float uRiseNorm;
uniform float uStemNeckNorm;
uniform float uStemBaseNorm;
uniform float uSkirtNorm;
uniform float uProgress;
uniform float uYield;
uniform float uDark;
uniform vec3 uSeed;

out vec4 fragColor;

float smin(float a, float b, float k) {
  float h = clamp(0.5 + 0.5 * (b - a) / k, 0.0, 1.0);
  return mix(b, a, h) - k * h * (1.0 - h);
}

// ACES filmic tone mapping (Narkowicz fit) so HDR fireball cores desaturate
// naturally into incandescent white-gold instead of harsh RGB clipping.
vec3 aces(vec3 x) {
  const float a = 2.51;
  const float b = 0.03;
  const float c = 2.43;
  const float d = 0.59;
  const float e = 0.14;
  return clamp((x * (a * x + b)) / (x * (c * x + d) + e), 0.0, 1.0);
}

// Approximate Planckian blackbody emission curve (t: 0 cold soot -> 1.4 white plasma).
vec3 blackbody(float t) {
  if (t <= 0.01) return vec3(0.0);
  vec3 cDeep = vec3(0.55, 0.025, 0.002);
  vec3 cOrange = vec3(1.85, 0.34, 0.02);
  vec3 cGold = vec3(3.8, 1.85, 0.32);
  vec3 cWhite = vec3(7.5, 6.8, 5.8);
  vec3 col = mix(cDeep, cOrange, smoothstep(0.04, 0.38, t));
  col = mix(col, cGold, smoothstep(0.36, 0.76, t));
  col = mix(col, cWhite, smoothstep(0.74, 1.22, t));
  return col * smoothstep(0.01, 0.14, t);
}

struct CloudSample {
  float density;
  float temp;
  float dust;
  float wilson;
};

CloudSample evalVolume(vec3 p, float capH, float capRx, float capRy, float torusMix, bool lightTap) {
  CloudSample res = CloudSample(0.0, 0.0, 0.0, 0.0);
  if (p.y < -0.05) return res;

  float u = uProgress;
  float r = length(p.xz);
  float groundMask = smoothstep(-0.04, 0.025, p.y);

  // 1. Toroidal mushroom cap: outer rolling vortex ring + deeper central crown dome
  // (deeper crown ensures outer rim erodes first at late stages, never leaving a donut),
  // while keeping a concave under-cap overhang around the stalk.
  float ringR = capRx * 0.52 * torusMix;
  float ringY = capH - capRy * 0.20 * torusMix;
  float tubeRx = capRx * (1.0 - 0.46 * torusMix);
  float tubeRy = capRy * (0.96 - 0.22 * torusMix);
  float dRing = (length(vec2((r - ringR) / max(tubeRx, 0.04), (p.y - ringY) / max(tubeRy, 0.04))) - 1.0) * 0.90;

  float dCrown = (length(vec2(r / max(capRx * 0.90, 0.04), (p.y - (capH + capRy * 0.16)) / max(capRy * 0.80, 0.04))) - 1.0) * 1.18;
  float dCap = smin(dRing, dCrown, 0.28);

  // 2. Muscular suction stalk (stem) anchored flush to ground zero and flaring into the throat.
  float yTop = max(0.06, capH + capRy * 0.14);
  float hFrac = clamp(p.y / yTop, 0.0, 1.0);
  float flare = exp(-hFrac * 4.2);
  float upperFlare = 1.0 + 0.82 * pow(max(0.0, hFrac - 0.55) / 0.45, 1.8);
  float throat = uStemNeckNorm * (0.88 + 0.28 * u) * upperFlare;
  float stemR = mix(throat, uStemBaseNorm * (1.20 + 0.48 * smoothstep(0.0, 0.45, u)), flare);
  float pinch = smoothstep(0.70, 1.0, u) * sin(clamp((hFrac - 0.12) / 0.88, 0.0, 1.0) * 3.14159) * 0.26;
  float dStem = ((r - stemR) / max(stemR, 0.09) + pinch) * 0.84;
  float stemMask = smoothstep(0.10, 0.28, capH);
  dStem = mix(2.0, max(dStem, (p.y - yTop) * 2.8), stemMask);

  // 3. Separated ground blast smoke puffs rolling outward from the stem base.
  float surgeR = uSkirtNorm * (0.26 + 0.72 * pow(u, 0.50));
  float rNorm = r / max(surgeR, 0.06);
  float surgeEnv = exp(-rNorm * rNorm * 1.9) * (1.0 - 0.80 * smoothstep(0.38, 0.90, u));
  float surgeH = (0.11 + 0.07 * smoothstep(0.0, 0.25, u)) * surgeEnv;
  // Positive baseline (+0.26) ensures only high noise domes protrude as discrete puffs, never a flat saucer.
  float dSurge = (p.y - surgeH) * 3.4 + (1.0 - surgeEnv) * 0.65 + 0.26;

  float dCore = smin(dCap, dStem, 0.24);
  float dMacro = smin(dCore, dSurge, 0.18);

  if (dMacro > 0.48) {
    // Transient, patchy Wilson condensation vapour skirt around the lower cap (u = 0.12..0.44).
    if (!lightTap && u > 0.12 && u < 0.44) {
      float wt = (u - 0.12) / 0.32;
      float wLife = sin(wt * 3.14159265);
      float wR = capRx * (1.04 + 0.34 * wt);
      float wY = capH - capRy * (0.22 + 0.14 * wt);
      float dW = length(vec2((r - wR) / max(capRx * 0.28, 0.04), (p.y - wY) / max(capRy * 0.11, 0.025))) - 1.0;
      if (dW < 0.15) {
        vec2 wn = texture(uNoise, p * 0.85 + uSeed).rg;
        float patchMask = smoothstep(0.42, 0.74, wn.r);
        res.wilson = smoothstep(0.0, 0.32, -dW - (1.0 - wn.r) * 0.40) * patchMask * wLife * 0.52;
      }
    }
    return res;
  }

  // 4. Poloidal vortex-ring coordinate advection (smooth across r = 0):
  // billows churn up the stalk, roll over the crown, and curl under the rim.
  vec2 toRing = vec2(r - ringR, p.y - ringY);
  float ringDist = length(toRing);
  float capInfluence = exp(-ringDist * ringDist / max(capRx * capRx * 1.5, 0.08)) * torusMix;
  float ang = -u * (2.1 + 0.8 * uYield) * capInfluence / (0.42 + ringDist);
  float ca = cos(ang);
  float sa = sin(ang);
  vec2 rot = vec2(toRing.x * ca - toRing.y * sa, toRing.x * sa + toRing.y * ca);
  float radialFade = smoothstep(0.0, max(0.20 * capRx, 0.05), r);
  vec2 rHat = p.xz / max(r, 1e-4);
  float rAdv = r + (rot.x - toRing.x) * radialFade;
  float yAdv = p.y + (rot.y - toRing.y) - (1.0 - capInfluence) * u * 2.3;
  vec3 np = vec3(rHat.x * rAdv, yAdv, rHat.y * rAdv);

  float dustWeight = smoothstep(0.14, -0.14, dSurge - dCore);
  // Outward radial advection on the ground dust puffs.
  np.xz -= rHat * dustWeight * u * 1.35;

  // Spherical-dome Perlin-Worley octaves (.r = round cauliflower domes, .g = F2-F1 Voronoi magma creases).
  float freq = 0.86 * (1.0 + 0.42 * uYield);
  vec4 n0 = texture(uNoise, np * (freq * 0.52) + uSeed);
  vec2 warp = n0.ba * 2.0 - 1.0;
  np.xz += warp * 0.13;
  np.y += (warp.x - warp.y) * 0.09;

  vec2 n1 = texture(uNoise, np * freq + uSeed * 1.37).rg;
  vec2 n2 = lightTap ? n1 : texture(uNoise, np * (freq * 2.15) - uSeed * 1.91).rg;

  float domes = n0.r * 0.50 + n1.r * 0.34 + n2.r * 0.16;
  float creases = n0.g * 0.48 + n1.g * 0.37 + n2.g * 0.15;

  // Outer rim & large 3D clumps erode first so late dissipation breaks into natural drifting smoke puffs.
  float rimFactor = smoothstep(0.15, 0.95, r / max(capRx, 0.1));
  float clumpErode = smoothstep(0.54, 1.0, u) * (0.24 + 0.52 * (1.0 - n0.r) + 0.44 * rimFactor);
  float carveAmp = mix(0.82 + 0.14 * torusMix, 1.18, dustWeight);
  float raw = -dMacro - (1.0 - domes) * carveAmp - clumpErode;
  float density = smoothstep(0.0, 0.16, raw) * (0.55 + 0.45 * smoothstep(0.10, 0.36, raw)) * groundMask;

  if (density > 0.001) {
    res.dust = dustWeight;

    // Dramatic soot-vs-magma contrast: round outer cauliflower domes on both cap
    // and stalk cool into dark volcanic soot, while F2-F1 Voronoi creases, the
    // stalk's inner core, and the concave under-cap throat blaze with magma.
    float fireLife = pow(max(0.0, 1.0 - clamp((u - 0.02) / 0.76, 0.0, 1.0)), 1.35);
    float depth = clamp(-dCore, 0.0, 1.4);

    float sootAge = smoothstep(0.06, 0.30, u);
    // Keep stalk heat concentrated inside the stalk's core so outer stalk billows wrap it in dark smoke!
    float stalkCore = exp(-r * r / max(stemR * stemR * 0.46, 0.008)) * smoothstep(0.18, 0.58, depth);
    float underCavity = smoothstep(capH + capRy * 0.02, capH - capRy * 0.45, p.y) * smoothstep(capRx * 0.80, capRx * 0.14, r);
    float throatHeat = max(stalkCore * 0.92, underCavity * 0.95);

    float magmaVein = pow(clamp((creases - 0.30) / 0.58, 0.0, 1.0), 2.2);
    float deepInterior = smoothstep(0.36 + 0.22 * sootAge, 0.92, depth);

    float surfaceFire = magmaVein * smoothstep(-0.02, 0.24, -dCore) * (0.48 + 0.88 * throatHeat);
    float throatGlow = throatHeat * smoothstep(0.14 + 0.18 * sootAge, 0.55, depth) * 0.85;
    float temp = fireLife * (surfaceFire * 1.35 + deepInterior * 0.95 + throatGlow) * (1.0 - 0.85 * dustWeight);

    // Opening Trinity plasma fireball (u < 0.18): blinding boiling sun before outer soot crust forms.
    float plasmaPhase = pow(max(0.0, 1.0 - u / 0.18), 1.6);
    temp += plasmaPhase * (0.85 + 0.55 * magmaVein) * smoothstep(-0.08, 0.20, -dCore) * (1.0 - 0.72 * dustWeight);

    res.density = density;
    res.temp = temp;
  }

  return res;
}

vec2 intersectCylinder(vec3 ro, vec3 rd, float rad, float yMin, float yMax) {
  float a = dot(rd.xz, rd.xz);
  float b = dot(ro.xz, rd.xz);
  float c = dot(ro.xz, ro.xz) - rad * rad;
  float t0 = 0.0;
  float t1 = 1e5;
  if (a > 1e-6) {
    float disc = b * b - a * c;
    if (disc < 0.0) return vec2(1.0, -1.0);
    float s = sqrt(disc);
    t0 = (-b - s) / a;
    t1 = (-b + s) / a;
  } else if (c > 0.0) {
    return vec2(1.0, -1.0);
  }
  if (abs(rd.y) > 1e-6) {
    float ty0 = (yMin - ro.y) / rd.y;
    float ty1 = (yMax - ro.y) / rd.y;
    t0 = max(t0, min(ty0, ty1));
    t1 = min(t1, max(ty0, ty1));
  } else if (ro.y < yMin || ro.y > yMax) {
    return vec2(1.0, -1.0);
  }
  return vec2(max(0.0, t0), t1);
}

void main() {
  // Flip WebGL bottom-up gl_FragCoord.y to top-down CSS pixel coordinates.
  vec2 cssPx = vec2(
    uQuadOrigin.x + (gl_FragCoord.x / uQuadSize.x) * uQuadSize.x,
    uQuadOrigin.y + (1.0 - gl_FragCoord.y / uQuadSize.y) * uQuadSize.y
  );
  // Wait: gl_FragCoord is in physical pixels while uQuadOrigin/uQuadSize are passed in matching units.
  vec2 p2d = vec2(cssPx.x - uGroundZero.x, uGroundZero.y - cssPx.y) / uScale;

  // Low-angle hero perspective camera pinned 1:1 to Ground Zero on the z = 0 plane.
  vec3 ro = vec3(0.0, 0.34, 4.1);
  vec3 rd = normalize(vec3(p2d.x, p2d.y, 0.0) - ro);

  float u = uProgress;
  float sLift = smoothstep(0.03, 0.86, u);
  float lift = 1.0 - pow(1.0 - sLift, 2.15);
  float capH = uRiseNorm * (0.04 + 0.96 * lift);
  float grow = 0.30 + 0.70 * pow(clamp(u / 0.50, 0.0, 1.0), 0.52) + 0.12 * u;
  float capRx = grow;
  float capRy = uCapRyNorm * (0.42 + 0.58 * grow);
  float torusMix = smoothstep(0.09, 0.36, u);

  float boundR = max(capRx * 1.48, uSkirtNorm * (0.35 + 0.95 * pow(u, 0.50))) + 0.18;
  float boundTop = capH + capRy * 1.75 + 0.22;
  vec2 hit = intersectCylinder(ro, rd, boundR, -0.05, boundTop);
  // Tighten Z slab when above the base dust surge so ray steps cluster densely through the cloud.
  if (abs(rd.z) > 1e-5) {
    float zHalf = max(capRx * 1.32, 0.55);
    float tz0 = (-zHalf - ro.z) / rd.z;
    float tz1 = (zHalf - ro.z) / rd.z;
    // Keep wider Z near the ground for the dust skirt when ray targets low y.
    if (p2d.y > 0.28) {
      hit.x = max(hit.x, min(tz0, tz1));
      hit.y = min(hit.y, max(tz0, tz1));
    }
  }

  vec3 radiance = vec3(0.0);
  float transmittance = 1.0;

  if (hit.x < hit.y) {
    const int STEPS = 64;
    float span = hit.y - hit.x;
    float dt = span / float(STEPS);
    float ign = fract(52.9829189 * fract(dot(gl_FragCoord.xy, vec2(0.06711056, 0.00583715))));
    float t = hit.x + dt * (ign * 0.45);

    vec3 sunDir = normalize(vec3(-0.58, 0.72, 0.38));
    vec3 coreLightPos = vec3(0.0, max(0.10, capH - capRy * 0.28), 0.0);
    float corePower = pow(max(0.0, 1.0 - u * 1.05), 1.4);

    vec3 sootBase = uDark > 0.5 ? vec3(0.095, 0.086, 0.082) : vec3(0.080, 0.072, 0.068);
    vec3 dustBase = uDark > 0.5 ? vec3(0.115, 0.102, 0.095) : vec3(0.095, 0.084, 0.078);
    vec3 skyColor = uDark > 0.5 ? vec3(0.38, 0.43, 0.52) : vec3(0.48, 0.52, 0.60);

    for (int i = 0; i < STEPS; i++) {
      if (transmittance < 0.008) break;
      vec3 pos = ro + rd * t;
      CloudSample s = evalVolume(pos, capH, capRx, capRy, torusMix, false);

      float totalDensity = s.density + s.wilson;
      if (totalDensity > 0.002) {
        vec3 stepLum = vec3(0.0);
        float extinction = 0.0;

        if (s.density > 0.002) {
          CloudSample sh1 = evalVolume(pos + sunDir * 0.08, capH, capRx, capRy, torusMix, true);
          CloudSample sh2 = evalVolume(pos + sunDir * 0.22, capH, capRx, capRy, torusMix, true);
          float sunShadow = exp(-(sh1.density * 2.6 + sh2.density * 3.4));
          float powder = 1.0 - 0.5 * exp(-s.density * 5.0);
          vec3 sunScatter = vec3(1.35, 1.22, 1.08) * sunShadow * powder * 1.65;

          // Internal fireball bounce focused into the under-cap overhang and upper stalk.
          vec3 toCore = coreLightPos - pos;
          float coreDist = length(toCore);
          vec3 coreDir = toCore / max(coreDist, 1e-3);
          CloudSample csh1 = evalVolume(pos + coreDir * min(0.12, coreDist * 0.35), capH, capRx, capRy, torusMix, true);
          CloudSample csh2 = evalVolume(pos + coreDir * min(0.28, coreDist * 0.70), capH, capRx, capRy, torusMix, true);
          float underFocus = smoothstep(capH + capRy * 0.25, capH - capRy * 0.35, pos.y);
          float coreAtten = exp(-(csh1.density * 3.6 + csh2.density * 4.2)) / (0.35 + coreDist * coreDist * 2.2);
          vec3 internalBounce = vec3(3.2, 0.76, 0.10) * corePower * coreAtten * (0.25 + 0.95 * underFocus);

          float skyOcc = clamp(0.20 + 0.80 * (pos.y / max(boundTop, 0.5)), 0.0, 1.0) * (0.25 + 0.75 * sunShadow);
          vec3 ambient = skyColor * skyOcc * 0.40;

          vec3 albedo = mix(sootBase, dustBase, s.dust);
          vec3 smokeLit = albedo * (sunScatter + ambient) + internalBounce * 0.32 * (1.0 - 0.55 * s.dust);
          vec3 fireEmit = blackbody(s.temp);
          stepLum += smokeLit + fireEmit;
          extinction += s.density * 14.5;
        }

        if (s.wilson > 0.002) {
          stepLum += vec3(0.92, 0.95, 1.0) * (s.wilson / totalDensity) * 1.05;
          extinction += s.wilson * 2.6;
        }

        float stepTrans = exp(-extinction * dt);
        float weight = transmittance * (1.0 - stepTrans);
        radiance += weight * stepLum;
        transmittance *= stepTrans;
      }
      t += dt;
    }
  }

  // Analytical supersonic Mach shockwave dome in the opening 0.36 of the blast.
  float shockGlow = 0.0;
  if (u > 0.01 && u < 0.38) {
    float su = (u - 0.01) / 0.37;
    float shockR = 0.32 + (1.65 + 0.6 * uYield) * pow(su, 0.52);
    vec3 sc = vec3(0.0, capH * 0.42, 0.0);
    vec3 oc = ro - sc;
    float b = dot(oc, rd);
    float c = dot(oc, oc) - shockR * shockR;
    float disc = b * b - c;
    if (disc > 0.0) {
      float th = -b - sqrt(disc);
      vec3 hp = ro + rd * th;
      if (th > 0.0 && hp.y > -0.02) {
        vec3 n = normalize(hp - sc);
        float fresnel = pow(clamp(1.0 - abs(dot(rd, n)), 0.0, 1.0), 4.5);
        shockGlow = fresnel * pow(1.0 - su, 1.7) * 0.65 * transmittance;
      }
    }
  }

  float alpha = clamp(1.0 - transmittance + shockGlow * 0.55, 0.0, 1.0);
  if (alpha < 0.002) {
    fragColor = vec4(0.0);
    return;
  }

  // Tone-map average ray radiance before premultiplying by alpha so wispy
  // translucent edges stay clean over both light and dark console themes.
  vec3 avgHdr = (radiance + vec3(1.1, 0.95, 0.82) * shockGlow) / max(alpha, 1e-4);
  vec3 ldr = pow(aces(avgHdr), vec3(1.0 / 2.2));
  fragColor = vec4(ldr * alpha, alpha);
}
`

interface VolumetricRenderer {
  render(
    ctx: CanvasRenderingContext2D,
    blast: FalloutBlast,
    rect: BlastRect,
    dark: boolean,
    dpr: number,
  ): boolean
}

let sharedRenderer: VolumetricRenderer | null | false = null

function getVolumetricRenderer(): VolumetricRenderer | null {
  if (sharedRenderer !== null) return sharedRenderer || null
  if (typeof document === "undefined") {
    sharedRenderer = false
    return null
  }
  const glCanvas = document.createElement("canvas")
  const gl = glCanvas.getContext("webgl2", {
    alpha: true,
    premultipliedAlpha: true,
    antialias: false,
    depth: false,
    stencil: false,
    powerPreference: "high-performance",
  })
  if (!gl) {
    sharedRenderer = false
    return null
  }

  const compile = (type: number, src: string): WebGLShader | null => {
    const sh = gl.createShader(type)
    if (!sh) return null
    gl.shaderSource(sh, src)
    gl.compileShader(sh)
    if (!gl.getShaderParameter(sh, gl.COMPILE_STATUS)) {
      gl.deleteShader(sh)
      return null
    }
    return sh
  }

  const vs = compile(gl.VERTEX_SHADER, VERT_SRC)
  const fs = compile(gl.FRAGMENT_SHADER, FRAG_SRC)
  if (!vs || !fs) {
    sharedRenderer = false
    return null
  }
  const prog = gl.createProgram()
  if (!prog) {
    sharedRenderer = false
    return null
  }
  gl.attachShader(prog, vs)
  gl.attachShader(prog, fs)
  gl.linkProgram(prog)
  gl.deleteShader(vs)
  gl.deleteShader(fs)
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
    gl.deleteProgram(prog)
    sharedRenderer = false
    return null
  }

  const vao = gl.createVertexArray()
  const tex = gl.createTexture()
  gl.bindTexture(gl.TEXTURE_3D, tex)
  gl.texParameteri(gl.TEXTURE_3D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
  gl.texParameteri(gl.TEXTURE_3D, gl.TEXTURE_MAG_FILTER, gl.LINEAR)
  gl.texParameteri(gl.TEXTURE_3D, gl.TEXTURE_WRAP_S, gl.REPEAT)
  gl.texParameteri(gl.TEXTURE_3D, gl.TEXTURE_WRAP_T, gl.REPEAT)
  gl.texParameteri(gl.TEXTURE_3D, gl.TEXTURE_WRAP_R, gl.REPEAT)
  gl.texImage3D(
    gl.TEXTURE_3D,
    0,
    gl.RGBA8,
    PYRO_NOISE_SIZE,
    PYRO_NOISE_SIZE,
    PYRO_NOISE_SIZE,
    0,
    gl.RGBA,
    gl.UNSIGNED_BYTE,
    buildPyroNoise3D(),
  )

  gl.useProgram(prog)
  const uNoise = gl.getUniformLocation(prog, "uNoise")
  const uQuadOrigin = gl.getUniformLocation(prog, "uQuadOrigin")
  const uQuadSize = gl.getUniformLocation(prog, "uQuadSize")
  const uGroundZero = gl.getUniformLocation(prog, "uGroundZero")
  const uScale = gl.getUniformLocation(prog, "uScale")
  const uCapRyNorm = gl.getUniformLocation(prog, "uCapRyNorm")
  const uRiseNorm = gl.getUniformLocation(prog, "uRiseNorm")
  const uStemNeckNorm = gl.getUniformLocation(prog, "uStemNeckNorm")
  const uStemBaseNorm = gl.getUniformLocation(prog, "uStemBaseNorm")
  const uSkirtNorm = gl.getUniformLocation(prog, "uSkirtNorm")
  const uProgress = gl.getUniformLocation(prog, "uProgress")
  const uYield = gl.getUniformLocation(prog, "uYield")
  const uDark = gl.getUniformLocation(prog, "uDark")
  const uSeed = gl.getUniformLocation(prog, "uSeed")
  gl.uniform1i(uNoise, 0)

  glCanvas.addEventListener("webglcontextlost", (e) => {
    e.preventDefault()
    sharedRenderer = null
  })

  sharedRenderer = {
    render(ctx, blast, rect, dark, dpr) {
      if (gl.isContextLost()) {
        sharedRenderer = null
        return false
      }
      if (rect.width <= 2 || rect.height <= 2) return true
      // Cap internal raymarch pixel ratio to 1.35x for crisp 60fps volumetric rendering.
      const ratio = Math.min(1.35, Math.max(1, dpr))
      const pw = Math.max(1, Math.round(rect.width * ratio))
      const ph = Math.max(1, Math.round(rect.height * ratio))
      if (glCanvas.width < pw || glCanvas.height < ph) {
        glCanvas.width = Math.max(glCanvas.width, pw)
        glCanvas.height = Math.max(glCanvas.height, ph)
      }

      const { shape } = blast
      const scale = Math.max(16, shape.capRx)
      const progress = Math.min(1, Math.max(0, blast.age / blast.life))

      gl.viewport(0, 0, pw, ph)
      gl.scissor(0, 0, pw, ph)
      gl.enable(gl.SCISSOR_TEST)
      gl.clearColor(0, 0, 0, 0)
      gl.clear(gl.COLOR_BUFFER_BIT)

      gl.useProgram(prog)
      gl.activeTexture(gl.TEXTURE0)
      gl.bindTexture(gl.TEXTURE_3D, tex)
      gl.uniform2f(uQuadOrigin, rect.x * ratio, rect.y * ratio)
      gl.uniform2f(uQuadSize, pw, ph)
      gl.uniform2f(uGroundZero, blast.x * ratio, blast.groundY * ratio)
      gl.uniform1f(uScale, scale * ratio)
      gl.uniform1f(uCapRyNorm, shape.capRy / scale)
      gl.uniform1f(uRiseNorm, shape.rise / scale)
      gl.uniform1f(uStemNeckNorm, shape.stemNeck / scale)
      gl.uniform1f(uStemBaseNorm, shape.stemBase / scale)
      gl.uniform1f(uSkirtNorm, shape.skirtRx / scale)
      gl.uniform1f(uProgress, progress)
      gl.uniform1f(uYield, blast.yield)
      gl.uniform1f(uDark, dark ? 1 : 0)
      gl.uniform3f(uSeed, blast.seedOffset[0], blast.seedOffset[1], blast.seedOffset[2])

      gl.bindVertexArray(vao)
      gl.drawArrays(gl.TRIANGLES, 0, 3)

      ctx.imageSmoothingEnabled = true
      ctx.drawImage(glCanvas, 0, glCanvas.height - ph, pw, ph, rect.x, rect.y, rect.width, rect.height)
      return true
    },
  }
  return sharedRenderer
}

function drawFallbackCloud(ctx: CanvasRenderingContext2D, b: FalloutBlast, dark: boolean) {
  const cap = capState(b)
  if (cap.alpha <= 0.01) return
  const g = ctx.createRadialGradient(b.x, cap.y, cap.rx * 0.1, b.x, cap.y, cap.rx)
  g.addColorStop(0, rgba([255, 210, 120], cap.alpha * (0.4 + 0.55 * cap.fire)))
  g.addColorStop(0.6, rgba(dark ? [72, 58, 50] : [82, 68, 58], cap.alpha * 0.85))
  g.addColorStop(1, rgba([36, 30, 28], 0))
  ctx.fillStyle = g
  ctx.beginPath()
  ctx.ellipse(b.x, cap.y, cap.rx, cap.ry, 0, 0, Math.PI * 2)
  ctx.fill()
}

function drawAmbientAndDebris(ctx: CanvasRenderingContext2D, b: FalloutBlast, dark: boolean) {
  const cap = capState(b)
  if (cap.alpha <= 0.005) return
  const { x, groundY, shape } = b

  // Soft wide thermal illumination across the console around ground zero.
  const glowR = shape.width * (1.05 + 0.35 * cap.progress)
  const glowY = (groundY + cap.y) * 0.52
  const ambient = ctx.createRadialGradient(x, glowY, 0, x, glowY, glowR)
  ambient.addColorStop(0, rgba([255, 148, 42], (dark ? 0.24 : 0.15) * cap.alpha * cap.fire))
  ambient.addColorStop(0.55, rgba([214, 62, 18], (dark ? 0.09 : 0.05) * cap.alpha * cap.fire))
  ambient.addColorStop(1, rgba([214, 62, 18], 0))
  ctx.fillStyle = ambient
  ctx.fillRect(x - glowR, glowY - glowR, glowR * 2, glowR * 2)

  // Hot ground-zero scorch flash along the prompt bar.
  if (cap.fire > 0.05) {
    const scorchRx = shape.skirtRx * (0.45 + 0.55 * cap.progress)
    const scorch = ctx.createRadialGradient(x, groundY, 0, x, groundY, scorchRx)
    scorch.addColorStop(0, rgba([255, 236, 178], 0.55 * cap.fire * cap.alpha))
    scorch.addColorStop(0.35, rgba([255, 128, 28], 0.28 * cap.fire * cap.alpha))
    scorch.addColorStop(1, rgba([255, 128, 28], 0))
    ctx.save()
    ctx.translate(x, groundY)
    ctx.scale(1, 0.16)
    ctx.fillStyle = scorch
    ctx.beginPath()
    ctx.arc(0, 0, scorchRx, 0, Math.PI * 2)
    ctx.fill()
    ctx.restore()
  }

  // Ballistic spark streaks and drifting fallout ash specks.
  ctx.lineCap = "round"
  const ashRgb: Rgb = dark ? [178, 170, 162] : [88, 80, 74]
  for (const d of b.debris) {
    if (d.age < 0) continue
    const lifeLeft = 1 - d.age / d.life
    if (d.ember) {
      const hot: Rgb =
        lifeLeft > 0.55
          ? [255, Math.round(190 + 60 * lifeLeft), Math.round(90 + 130 * (lifeLeft - 0.55))]
          : [238, Math.round(75 + 140 * lifeLeft), 22]
      ctx.strokeStyle = rgba(hot, lifeLeft * cap.alpha)
      ctx.lineWidth = d.size
      ctx.beginPath()
      ctx.moveTo(d.x - d.vx * 0.024, d.y - d.vy * 0.024)
      ctx.lineTo(d.x, d.y)
      ctx.stroke()
    } else {
      ctx.fillStyle = rgba(ashRgb, Math.min(1, d.age * 3) * lifeLeft * 0.6 * cap.alpha)
      ctx.beginPath()
      ctx.arc(d.x, d.y, d.size * 0.5, 0, Math.PI * 2)
      ctx.fill()
    }
  }
}

const noop = () => {}

/**
 * The fallout prompt effect on canvas: inert while typing, detonating on Enter
 * with an instant whiteout, decaying console UI shake, and a 3D volumetric
 * raymarched mushroom cloud scaled to the command's width.
 */
export function fallout(canvas: HTMLCanvasElement, stage?: HTMLElement | null): FxEngine {
  const random = Math.random
  const blasts: FalloutBlast[] = []
  let lastFlash: number | null = null
  let shaking = false

  const setShake = (x: number, y: number) => {
    if (!stage) return
    if (x === 0 && y === 0) {
      if (shaking) {
        stage.style.translate = ""
        shaking = false
      }
      return
    }
    stage.style.translate = `${x.toFixed(1)}px ${y.toFixed(1)}px`
    shaking = true
  }

  const draw = (ctx: CanvasRenderingContext2D, frame: Frame): boolean => {
    let sx = 0
    let sy = 0
    let white = 0

    for (let i = blasts.length - 1; i >= 0; i--) {
      const b = blasts[i]
      if (!stepBlast(b, frame.dt)) {
        blasts.splice(i, 1)
        continue
      }
      const sh = shakeOffset(b)
      sx += sh.x
      sy += sh.y
      white = Math.max(white, whiteoutAlpha(b.age, b.flashed))
    }

    setShake(Math.max(-20, Math.min(20, sx)), Math.max(-16, Math.min(16, sy)))

    const renderer = blasts.length > 0 ? getVolumetricRenderer() : null
    const dpr = typeof window !== "undefined" ? window.devicePixelRatio || 1 : 1

    for (const b of blasts) {
      drawAmbientAndDebris(ctx, b, frame.dark)
      const rect = blastBounds(b, frame.width, frame.height)
      if (!renderer || !renderer.render(ctx, b, rect, frame.dark, dpr)) {
        drawFallbackCloud(ctx, b, frame.dark)
      }
    }

    // Blinding detonation flash over the whole console pane: pure white at t=0,
    // warming slightly as it clears to reveal the shaking UI and mushroom cloud.
    if (white > 0.004) {
      const warm = white < 0.7 ? (0.7 - white) / 0.7 : 0
      const flashRgb: Rgb = frame.dark
        ? [255, Math.round(255 - 12 * warm), Math.round(255 - 32 * warm)]
        : [255, Math.round(255 - 18 * warm), Math.round(255 - 48 * warm)]
      ctx.fillStyle = rgba(flashRgb, white)
      ctx.fillRect(0, 0, frame.width, frame.height)
    }

    if (blasts.length === 0) {
      setShake(0, 0)
      return false
    }
    return true
  }

  const surf = surface(canvas, draw)

  return {
    typed: noop,
    completed: noop,
    recalled: noop,
    pasted: noop,
    cut: noop,
    refused: noop,
    lineIs: noop,
    ran(line) {
      if (surf.width === 0 || surf.height === 0) return
      const width = cloudWidthForCommand(commandSpanWidth(line), surf.width)
      const origin = surf.local({ x: commandSpanCenterX(line), y: line.end.y })
      const margin = Math.min(surf.width * 0.5, width * 0.44)
      const x = Math.min(Math.max(margin, origin.x), Math.max(margin, surf.width - margin))
      const groundY = Math.min(surf.height - 4, Math.max(40, origin.y))
      const now = performance.now()
      const flashed = mayFlash(now, lastFlash)
      if (flashed) lastFlash = now
      blasts.push(createBlast(x, groundY, width, flashed, random))
      if (blasts.length > MAX_BLASTS) blasts.splice(0, blasts.length - MAX_BLASTS)
      surf.kick()
    },
    dispose() {
      setShake(0, 0)
      surf.dispose()
    },
  }
}
