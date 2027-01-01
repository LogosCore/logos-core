import { between, seeded, type Point, type Random, type TextSpan } from "./prompt-fx-model"

// The fallout prompt effect (/fx fallout): silent while keys are typed,
// detonating only when a line runs (Enter). The command's pixel width sets
// the mushroom cloud's cap width, and every proportion of the blast—cap
// height, buoyant rise, stalk thickness, base surge skirt, tremor amplitude
// and lifetime—derives from that cloud width.

export const MIN_CLOUD_WIDTH = 84
export const MAX_CLOUD_WIDTH = 460
export const CLOUD_WIDTH_PER_PX = 0.9

export const WHITEOUT_HOLD = 0.09
export const WHITEOUT_FADE = 1.15
export const MAX_BLASTS = 3

/** Resolution of the cached seamless 3D Perlin-Worley pyro noise volume. */
export const PYRO_NOISE_SIZE = 32

const clamp01 = (n: number) => Math.min(1, Math.max(0, n))

/** Visible pixel width of a command span inside the prompt input. */
export function commandSpanWidth(span: TextSpan): number {
  if (span.xs.length === 0) return 0
  const left = Math.max(span.left, span.xs[0])
  const right = Math.min(span.right, span.xs[span.xs.length - 1])
  return Math.max(0, right - left)
}

/** Center X of the visible command span in page coordinates (falls back to span.left). */
export function commandSpanCenterX(span: TextSpan): number {
  if (span.xs.length === 0) return span.left
  const left = Math.max(span.left, span.xs[0])
  const right = Math.min(span.right, Math.max(left, span.xs[span.xs.length - 1]))
  return (left + right) / 2
}

/**
 * Mushroom cloud cap width in CSS pixels from the command's pixel width:
 * grows monotonically with command width, bounded to fit the console pane.
 */
export function cloudWidthForCommand(commandWidth: number, paneWidth?: number): number {
  const raw = MIN_CLOUD_WIDTH + Math.max(0, commandWidth) * CLOUD_WIDTH_PER_PX
  const cap =
    paneWidth && paneWidth > 0 ? Math.max(MIN_CLOUD_WIDTH, Math.min(MAX_CLOUD_WIDTH, paneWidth * 0.78)) : MAX_CLOUD_WIDTH
  return Math.min(cap, raw)
}

/** Normalized yield (0 to 1) from the mushroom cloud's width. */
export function cloudYield(cloudWidth: number): number {
  return clamp01((cloudWidth - MIN_CLOUD_WIDTH) / (MAX_CLOUD_WIDTH - MIN_CLOUD_WIDTH))
}

/** All geometric proportions of the mushroom cloud, derived from its width. */
export interface CloudShape {
  width: number
  capRx: number
  capRy: number
  rise: number
  stemNeck: number
  stemBase: number
  skirtRx: number
  ringRx: number
}

/** Mushroom cloud geometry scaled from cloudWidth, keeping the dome within groundY. */
export function cloudShapeOf(cloudWidth: number, groundY: number): CloudShape {
  const w = Math.max(MIN_CLOUD_WIDTH, cloudWidth)
  const capRx = w * 0.5
  const capRy = w * 0.3
  const maxRise = Math.max(16, groundY - capRy - 16)
  const rise = Math.min(maxRise, Math.max(capRy + 18, w * 1.08))
  return {
    width: w,
    capRx,
    capRy,
    rise,
    stemNeck: w * 0.14,
    stemBase: w * 0.28,
    skirtRx: w * 0.72,
    ringRx: w * 0.44,
  }
}

export interface BlastRect {
  x: number
  y: number
  width: number
  height: number
}

/** Tight CSS-pixel screen-space bounding box of a volumetric blast on the pane. */
export function blastBounds(blast: FalloutBlast, paneWidth: number, paneHeight: number): BlastRect {
  const { shape, x, groundY } = blast
  const halfW = Math.ceil(Math.max(shape.capRx * 1.75, shape.skirtRx * 1.65) + 20)
  const top = Math.max(0, Math.floor(groundY - shape.rise - shape.capRy * 2.05 - 28))
  const bottom = Math.min(paneHeight, Math.ceil(groundY + 18))
  const left = Math.max(0, Math.floor(x - halfW))
  const right = Math.min(paneWidth, Math.ceil(x + halfW))
  return {
    x: left,
    y: top,
    width: Math.max(0, right - left),
    height: Math.max(0, bottom - top),
  }
}

export interface FalloutDebris {
  x: number
  y: number
  vx: number
  vy: number
  gravity: number
  drag: number
  size: number
  life: number
  age: number
  ember: boolean
}

export interface FalloutBlast {
  x: number
  groundY: number
  shape: CloudShape
  yield: number
  life: number
  age: number
  flashed: boolean
  shakeAmp: number
  shakeDuration: number
  phase: number
  seedOffset: readonly [number, number, number]
  debris: FalloutDebris[]
}

/**
 * Full-pane whiteout opacity at age seconds after Enter: instant 1.0 flash,
 * then slow decay so the shaking UI and rising mushroom cloud emerge through it.
 */
export function whiteoutAlpha(age: number, flashed: boolean): number {
  if (!flashed || age < 0) return 0
  if (age <= WHITEOUT_HOLD) return 1
  const t = (age - WHITEOUT_HOLD) / WHITEOUT_FADE
  if (t >= 1) return 0
  return (1 - t) ** 1.9
}

/**
 * Console UI tremor offset in CSS pixels at blast.age: sharp initial shockwave
 * that decays smoothly to (0, 0) as the cloud finishes rising.
 */
export function shakeOffset(blast: FalloutBlast): Point {
  if (blast.age < 0 || blast.age >= blast.shakeDuration) return { x: 0, y: 0 }
  const t = blast.age / blast.shakeDuration
  const amp = blast.shakeAmp * (1 - t) ** 2
  if (amp < 0.15) return { x: 0, y: 0 }
  const w = blast.age
  const p = blast.phase
  const x = (Math.sin(w * 53 + p) * 0.62 + Math.sin(w * 89 + p * 1.7) * 0.38) * amp
  const y = (Math.cos(w * 47 + p * 0.8) * 0.58 + Math.sin(w * 79 + p * 2.3) * 0.42) * amp * 0.78
  return { x, y }
}

/** Instantaneous cap position, size, inner fire, and opacity at blast.age. */
export function capState(blast: FalloutBlast): {
  y: number
  rx: number
  ry: number
  fire: number
  alpha: number
  progress: number
} {
  const progress = clamp01(blast.age / blast.life)
  const lift = 1 - (1 - Math.min(1, progress / 0.82)) ** 2.5
  const expand = 0.24 + 0.76 * Math.min(1, progress / 0.52) ** 0.55 + 0.14 * progress
  const fire = (1 - clamp01((progress - 0.04) / 0.78)) ** 1.45
  const alpha = progress < 0.7 ? 1 : (1 - (progress - 0.7) / 0.3) ** 1.3
  return {
    y: blast.groundY - blast.shape.rise * (0.08 + 0.92 * lift),
    rx: blast.shape.capRx * expand,
    ry: blast.shape.capRy * (0.32 + 0.68 * expand),
    fire,
    alpha,
    progress,
  }
}

/** Spawn a complete fallout detonation at (x, groundY) for a given cloudWidth. */
export function createBlast(
  x: number,
  groundY: number,
  cloudWidth: number,
  flashed: boolean,
  random: Random,
): FalloutBlast {
  const shape = cloudShapeOf(cloudWidth, groundY)
  const y = cloudYield(shape.width)
  const life = 2.85 + 1.25 * y
  const shakeDuration = 1.5 + 0.7 * y
  const shakeAmp = 5.5 + 11.5 * y

  const emberCount = 22 + Math.round(y * 28)
  const ashCount = 16 + Math.round(y * 22)
  const speedScale = 0.78 + 0.78 * y
  const debris: FalloutDebris[] = []
  for (let i = 0; i < emberCount; i++) {
    const angle = -Math.PI / 2 + between(random, -1.32, 1.32)
    const speed = between(random, 110, 340) * speedScale
    debris.push({
      x: x + between(random, -shape.stemBase * 0.5, shape.stemBase * 0.5),
      y: groundY - between(random, 2, 10),
      vx: Math.cos(angle) * speed,
      vy: Math.sin(angle) * speed,
      gravity: 250,
      drag: 1.5,
      size: between(random, 1.2, 2.5),
      life: between(random, 0.65, 1.7),
      age: 0,
      ember: true,
    })
  }
  for (let i = 0; i < ashCount; i++) {
    debris.push({
      x: x + between(random, -shape.capRx * 0.9, shape.capRx * 0.9),
      y: groundY - shape.rise * between(random, 0.3, 0.95),
      vx: between(random, -22, 22),
      vy: between(random, 12, 42),
      gravity: 10,
      drag: 0.45,
      size: between(random, 1.2, 2.3),
      life: between(random, 1.3, life * 0.92),
      age: -between(random, 0.3, 0.9),
      ember: false,
    })
  }

  return {
    x,
    groundY,
    shape,
    yield: y,
    life,
    age: 0,
    flashed,
    shakeAmp,
    shakeDuration,
    phase: random() * Math.PI * 2,
    seedOffset: [random(), random(), random()],
    debris,
  }
}

/** Advance a fallout blast by dt seconds; returns false once dissipated. */
export function stepBlast(blast: FalloutBlast, dt: number): boolean {
  blast.age += dt
  if (blast.age >= blast.life) return false
  for (let i = blast.debris.length - 1; i >= 0; i--) {
    const d = blast.debris[i]
    if (d.age < 0) {
      d.age += dt
      continue
    }
    d.age += dt
    if (d.age >= d.life) {
      blast.debris.splice(i, 1)
      continue
    }
    const damp = Math.exp(-d.drag * dt)
    d.vx *= damp
    d.vy = d.vy * damp + d.gravity * dt
    d.x += d.vx * dt
    d.y += d.vy * dt
  }
  return true
}

// ---- Seamless 3D Perlin-Worley + Cellular Worley + Warp Volume (RGBA8) ----

function buildValueGrid(cells: number, rand: Random): Float32Array {
  const out = new Float32Array(cells * cells * cells)
  for (let i = 0; i < out.length; i++) out[i] = rand()
  return out
}

function sampleValue3D(grid: Float32Array, cells: number, u: number, v: number, w: number): number {
  const x = ((u * cells) % cells + cells) % cells
  const y = ((v * cells) % cells + cells) % cells
  const z = ((w * cells) % cells + cells) % cells
  const x0 = Math.floor(x)
  const y0 = Math.floor(y)
  const z0 = Math.floor(z)
  const x1 = (x0 + 1) % cells
  const y1 = (y0 + 1) % cells
  const z1 = (z0 + 1) % cells
  const fx = x - x0
  const fy = y - y0
  const fz = z - z0
  const sx = fx * fx * (3 - 2 * fx)
  const sy = fy * fy * (3 - 2 * fy)
  const sz = fz * fz * (3 - 2 * fz)
  const at = (ix: number, iy: number, iz: number) => grid[(iz * cells + iy) * cells + ix]
  const c00 = at(x0, y0, z0) + (at(x1, y0, z0) - at(x0, y0, z0)) * sx
  const c10 = at(x0, y1, z0) + (at(x1, y1, z0) - at(x0, y1, z0)) * sx
  const c01 = at(x0, y0, z1) + (at(x1, y0, z1) - at(x0, y0, z1)) * sx
  const c11 = at(x0, y1, z1) + (at(x1, y1, z1) - at(x0, y1, z1)) * sx
  const c0 = c00 + (c10 - c00) * sy
  const c1 = c01 + (c11 - c01) * sy
  return c0 + (c1 - c0) * sz
}

function buildWorleyPoints(cells: number, rand: Random): Float32Array {
  const pts = new Float32Array(cells * cells * cells * 3)
  for (let z = 0; z < cells; z++) {
    for (let y = 0; y < cells; y++) {
      for (let x = 0; x < cells; x++) {
        const o = ((z * cells + y) * cells + x) * 3
        pts[o] = x + 0.12 + rand() * 0.76
        pts[o + 1] = y + 0.12 + rand() * 0.76
        pts[o + 2] = z + 0.12 + rand() * 0.76
      }
    }
  }
  return pts
}

/**
 * 3D tileable spherical-dome Worley + (F2 - F1) Voronoi crease detector:
 * returns [dome (1 across round billow cap, 0 in valley), crease (1 in sharp valley between cells, 0 on dome)].
 */
function sampleWorleyDomeAndCrease(pts: Float32Array, cells: number, u: number, v: number, w: number): [number, number] {
  const px = u * cells
  const py = v * cells
  const pz = w * cells
  const cx = Math.floor(px)
  const cy = Math.floor(py)
  const cz = Math.floor(pz)
  let d1 = 10
  let d2 = 10
  for (let dz = -1; dz <= 1; dz++) {
    const nz = ((cz + dz) % cells + cells) % cells
    const oz = cz + dz - nz
    for (let dy = -1; dy <= 1; dy++) {
      const ny = ((cy + dy) % cells + cells) % cells
      const oy = cy + dy - ny
      for (let dx = -1; dx <= 1; dx++) {
        const nx = ((cx + dx) % cells + cells) % cells
        const ox = cx + dx - nx
        const idx = ((nz * cells + ny) * cells + nx) * 3
        const rx = pts[idx] + ox - px
        const ry = pts[idx + 1] + oy - py
        const rz = pts[idx + 2] + oz - pz
        const dist2 = rx * rx + ry * ry + rz * rz
        if (dist2 < d1) {
          d2 = d1
          d1 = dist2
        } else if (dist2 < d2) {
          d2 = dist2
        }
      }
    }
  }
  const f1 = Math.sqrt(d1)
  const f2 = Math.sqrt(d2)
  // Hemisphere profile: fat round cauliflower dome with steep drop into valleys.
  const dome = Math.sqrt(Math.max(0, 1 - Math.min(1, d1 * 1.45)))
  // Exact Voronoi boundary crease (F2 - F1 == 0 where two billows meet).
  const crease = Math.exp(-Math.max(0, f2 - f1) * 6.5)
  return [dome, crease]
}

let cachedPyroNoise: Uint8Array | null = null

/**
 * Generates (and caches at default size) a seamless tileable size^3 RGBA8 3D
 * volume for volumetric explosion raymarching:
 * - R: Spherical-dome Perlin-Worley FBM (muscular round cauliflower billows)
 * - G: Multi-octave (F2 - F1) Voronoi crease network (molten magma cracks between billows)
 * - B, A: Smooth 3D domain-warp field
 */
export function buildPyroNoise3D(size = PYRO_NOISE_SIZE, seed = 0x51f15e): Uint8Array {
  if (size === PYRO_NOISE_SIZE && seed === 0x51f15e && cachedPyroNoise) return cachedPyroNoise
  const rand = seeded(seed)
  const val4 = buildValueGrid(4, rand)
  const val8 = buildValueGrid(8, rand)
  const wor4 = buildWorleyPoints(4, rand)
  const wor8 = buildWorleyPoints(8, rand)
  const warpA = buildValueGrid(4, rand)
  const warpB = buildValueGrid(4, rand)

  const data = new Uint8Array(size * size * size * 4)
  let ptr = 0
  for (let z = 0; z < size; z++) {
    const w = z / size
    for (let y = 0; y < size; y++) {
      const v = y / size
      for (let x = 0; x < size; x++) {
        const u = x / size
        const p1 = sampleValue3D(val4, 4, u, v, w)
        const p2 = sampleValue3D(val8, 8, u, v, w)

        const [dome4, crease4] = sampleWorleyDomeAndCrease(wor4, 4, u, v, w)
        const [dome8, crease8] = sampleWorleyDomeAndCrease(wor8, 8, u, v, w)

        const domes = dome4 * 0.62 + dome8 * 0.38
        const cauliflower = clamp01(domes * 0.78 + (p1 * 0.6 + p2 * 0.4) * 0.28)
        const creases = clamp01(crease4 * 0.6 + crease8 * 0.55)

        const wx = sampleValue3D(warpA, 4, u, v, w) * 0.7 + sampleValue3D(val8, 8, v + 0.37, w, u) * 0.3
        const wz = sampleValue3D(warpB, 4, u, v, w) * 0.7 + sampleValue3D(val8, 8, w, u + 0.61, v) * 0.3

        data[ptr++] = Math.round(cauliflower * 255)
        data[ptr++] = Math.round(creases * 255)
        data[ptr++] = Math.round(clamp01(wx) * 255)
        data[ptr++] = Math.round(clamp01(wz) * 255)
      }
    }
  }
  if (size === PYRO_NOISE_SIZE && seed === 0x51f15e) cachedPyroNoise = data
  return data
}
