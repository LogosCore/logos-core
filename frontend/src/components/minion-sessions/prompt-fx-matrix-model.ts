import { randomGlyph } from "@/lib/matrix-rain"
import { between, sweepDelay, type Point, type Random } from "./prompt-fx-model"

export { HEAT_BUMP, cooled, fed } from "./prompt-fx-model"

export const CELL_PX = 12
export const GLITCH_DECAY = 0.5
export const RAIN_FROM = 0.18
export const MAX_GLYPHS = 450
export const MAX_STREAMS = 80
export const MATRIX_PASTED_CHARGE = 0.04
export const MATRIX_PASTED_MOST = 0.35

const clamp01 = (n: number) => Math.min(1, Math.max(0, n))

export type GlyphKind = "normal" | "head" | "glitch"

export interface GlyphParticle {
  x: number
  y: number
  vx: number
  vy: number
  gravity: number
  glyph: string
  life: number
  age: number
  size: number
  kind: GlyphKind
  mutateIn: number
}

export interface GlyphStream {
  x: number
  y: number
  vy: number
  trail: number
  stepPx: number
  glyphs: string[]
  life: number
  age: number
  delay: number
  mutateIn: number
}

export interface DecodeWave {
  fromX: number
  toX: number
  y: number
  life: number
  age: number
  reverse: boolean
  slots: { x: number; glyph: string; mutateIn: number }[]
}

/** Ambient rain drops per second above the prompt line at heat (0 to 1). */
export function ambientRainRate(heat: number): number {
  const h = clamp01(heat)
  if (h < RAIN_FROM) return 0
  const t = (h - RAIN_FROM) / (1 - RAIN_FROM)
  return 3 + 21 * t
}

function nextMutate(random: Random): number {
  return between(random, 0.05, 0.14)
}

/** Particles spawned at the caret on a single keystroke or delete. */
export function spawnTypedGlyphs(at: Point, deleted: boolean, heat: number, random: Random): GlyphParticle[] {
  const h = clamp01(heat)
  if (deleted) {
    const count = Math.floor(between(random, 3, 6))
    return Array.from({ length: count }, () => ({
      x: at.x + between(random, -6, 6),
      y: at.y + between(random, -4, 4),
      vx: between(random, -45, 45),
      vy: between(random, 20, 80),
      gravity: 280,
      glyph: randomGlyph(random),
      life: between(random, 0.22, 0.4),
      age: 0,
      size: CELL_PX,
      kind: "glitch",
      mutateIn: nextMutate(random),
    }))
  }
  const count = 2 + Math.round(h * 3)
  return Array.from({ length: count }, (_, i) => ({
    x: at.x + between(random, -6, 6),
    y: at.y + between(random, -5, 3),
    vx: between(random, -18, 18),
    vy: -between(random, 35, 95) * (1 + 0.4 * h),
    gravity: 0,
    glyph: randomGlyph(random),
    life: between(random, 0.28, 0.52),
    age: 0,
    size: CELL_PX,
    kind: i === 0 ? "head" : "normal",
    mutateIn: nextMutate(random),
  }))
}

/** Particles spawned along a pasted or cut span. */
export function spawnSpanGlyphs(
  letters: readonly { x: number; at: number }[],
  y: number,
  kind: "normal" | "glitch",
  random: Random,
): GlyphParticle[] {
  const out: GlyphParticle[] = []
  for (const l of letters) {
    const count = random() < 0.45 ? 2 : 1
    for (let i = 0; i < count; i++) {
      out.push({
        x: l.x + between(random, -3, 3),
        y: y + between(random, -4, 4),
        vx: kind === "glitch" ? between(random, -35, 35) : between(random, -14, 14),
        vy: kind === "glitch" ? between(random, 15, 70) : -between(random, 30, 85),
        gravity: kind === "glitch" ? 260 : 0,
        glyph: randomGlyph(random),
        life: between(random, 0.25, 0.48),
        age: 0,
        size: CELL_PX,
        kind: kind === "glitch" ? "glitch" : i === 0 && random() < 0.35 ? "head" : "normal",
        mutateIn: nextMutate(random),
      })
    }
  }
  return out
}

/** Decryption sweep wave along a completed word or recalled history line. */
export function spawnDecodeWave(
  from: Point,
  to: Point,
  life: number,
  reverse: boolean,
  random: Random,
): DecodeWave | null {
  const fromX = Math.min(from.x, to.x)
  const toX = Math.max(from.x, to.x)
  if (toX - fromX < 6) return null
  const slots: DecodeWave["slots"] = []
  for (let x = fromX + CELL_PX / 2; x <= toX; x += CELL_PX) {
    slots.push({ x, glyph: randomGlyph(random), mutateIn: nextMutate(random) })
  }
  if (slots.length === 0) {
    slots.push({ x: (fromX + toX) / 2, glyph: randomGlyph(random), mutateIn: nextMutate(random) })
  }
  return {
    fromX,
    toX,
    y: (from.y + to.y) / 2,
    life,
    age: 0,
    reverse,
    slots,
  }
}

/** Vertical glyph streams surging upward when a line runs. */
export function spawnRunStreams(
  letters: readonly { x: number; at: number }[],
  y: number,
  heat: number,
  random: Random,
): GlyphStream[] {
  const h = clamp01(heat)
  return letters.map((l) => {
    const trail = Math.floor(between(random, 6, 13))
    return {
      x: l.x,
      y,
      vy: -between(random, 240, 420) * (1 + 0.35 * h),
      trail,
      stepPx: CELL_PX,
      glyphs: Array.from({ length: trail }, () => randomGlyph(random)),
      life: between(random, 0.45, 0.85),
      age: 0,
      delay: sweepDelay(l.at, letters.length, 0.012, 0.14),
      mutateIn: nextMutate(random),
    }
  })
}

/** Red glitch burst when a line is refused. */
export function spawnRefusedGlitch(at: Point, random: Random): GlyphParticle[] {
  const count = Math.floor(between(random, 8, 13))
  return Array.from({ length: count }, () => ({
    x: at.x + between(random, -8, 8),
    y: at.y + between(random, -5, 5),
    vx: between(random, -120, 120),
    vy: between(random, -25, 25),
    gravity: 40,
    glyph: randomGlyph(random),
    life: between(random, 0.22, 0.38),
    age: 0,
    size: CELL_PX,
    kind: "glitch",
    mutateIn: nextMutate(random),
  }))
}

/** Advance a particle by dt seconds; returns false when expired. */
export function stepGlyph(g: GlyphParticle, dt: number, random: Random): boolean {
  g.age += dt
  if (g.age >= g.life) return false
  g.vy += g.gravity * dt
  g.x += g.vx * dt
  g.y += g.vy * dt
  g.mutateIn -= dt
  if (g.mutateIn <= 0) {
    g.glyph = randomGlyph(random)
    g.mutateIn = nextMutate(random)
  }
  return true
}

/** Advance a vertical stream by dt seconds; returns false when expired. */
export function stepStream(s: GlyphStream, dt: number, random: Random): boolean {
  if (s.delay > 0) {
    s.delay = Math.max(0, s.delay - dt)
    return true
  }
  s.age += dt
  if (s.age >= s.life) return false
  s.y += s.vy * dt
  s.mutateIn -= dt
  if (s.mutateIn <= 0 && s.glyphs.length > 0) {
    const idx = Math.floor(random() * s.glyphs.length)
    s.glyphs[idx] = randomGlyph(random)
    s.mutateIn = nextMutate(random)
  }
  return true
}

/** Advance a decode wave by dt seconds; returns false when expired. */
export function stepDecodeWave(w: DecodeWave, dt: number, random: Random): boolean {
  w.age += dt
  if (w.age >= w.life) return false
  for (const slot of w.slots) {
    slot.mutateIn -= dt
    if (slot.mutateIn <= 0) {
      slot.glyph = randomGlyph(random)
      slot.mutateIn = nextMutate(random)
    }
  }
  return true
}
