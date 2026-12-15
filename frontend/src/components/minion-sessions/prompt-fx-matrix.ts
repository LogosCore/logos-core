import { randomGlyph } from "@/lib/matrix-rain"
import { rgba, surface, type Frame, type FxEngine, type LineShape, type Rgb } from "./prompt-fx-engine"
import {
  CELL_PX,
  GLITCH_DECAY,
  HEAT_BUMP,
  MATRIX_PASTED_CHARGE,
  MATRIX_PASTED_MOST,
  MAX_GLYPHS,
  MAX_STREAMS,
  RAIN_FROM,
  ambientRainRate,
  cooled,
  fed,
  spawnDecodeWave,
  spawnRefusedGlitch,
  spawnRunStreams,
  spawnSpanGlyphs,
  spawnTypedGlyphs,
  stepDecodeWave,
  stepGlyph,
  stepStream,
  type DecodeWave,
  type GlyphParticle,
  type GlyphStream,
} from "./prompt-fx-matrix-model"
import { between, spanLetters, type TextSpan } from "./prompt-fx-model"

interface MatrixPalette {
  head: Rgb
  normal: Rgb
  tail: Rgb
  glitch: Rgb
}

const DARK_PALETTE: MatrixPalette = {
  head: [220, 255, 232],
  normal: [52, 211, 153],
  tail: [16, 120, 72],
  glitch: [248, 113, 113],
}

const LIGHT_PALETTE: MatrixPalette = {
  head: [6, 95, 70],
  normal: [5, 150, 105],
  tail: [16, 185, 129],
  glitch: [220, 38, 38],
}

function lerpRgb(a: Rgb, b: Rgb, t: number): Rgb {
  const k = Math.max(0, Math.min(1, t))
  return [
    Math.round(a[0] + (b[0] - a[0]) * k),
    Math.round(a[1] + (b[1] - a[1]) * k),
    Math.round(a[2] + (b[2] - a[2]) * k),
  ]
}

function capAppend<T>(target: T[], items: readonly T[], max: number) {
  target.push(...items)
  if (target.length > max) {
    target.splice(0, target.length - max)
  }
}

/** The matrix digital rain effect on canvas. */
export function matrix(canvas: HTMLCanvasElement): FxEngine {
  const random = Math.random
  const particles: GlyphParticle[] = []
  const streams: GlyphStream[] = []
  const waves: DecodeWave[] = []

  let heat = 0
  let heatAt = performance.now()
  let currentLine: TextSpan | null = null
  let rainCarry = 0

  const bumpHeat = (by: number) => {
    const now = performance.now()
    heat = fed(heat, (now - heatAt) / 1000, by)
    heatAt = now
  }

  const localSpan = (span: TextSpan): TextSpan => {
    const origin = surf.local({ x: span.xs[0], y: span.y })
    const dx = origin.x - span.xs[0]
    return {
      text: span.text,
      xs: span.xs.map((x) => x + dx),
      y: origin.y,
      left: span.left + dx,
      right: span.right + dx,
    }
  }

  const draw = (ctx: CanvasRenderingContext2D, frame: Frame): boolean => {
    const palette = frame.dark ? DARK_PALETTE : LIGHT_PALETTE
    heat = cooled(heat, frame.dt)
    heatAt = frame.now
    if (heat < 0.01) heat = 0

    if (currentLine && heat >= RAIN_FROM) {
      const start = Math.max(currentLine.left, currentLine.xs[0] ?? currentLine.left)
      const end = Math.min(currentLine.right, currentLine.xs[currentLine.text.length] ?? currentLine.right)
      if (end - start >= 6) {
        rainCarry += ambientRainRate(heat) * frame.dt
        while (rainCarry >= 1) {
          rainCarry -= 1
          capAppend(
            particles,
            [
              {
                x: between(random, start, end),
                y: currentLine.y - between(random, 18, 48),
                vx: 0,
                vy: between(random, 45, 110),
                gravity: 0,
                glyph: randomGlyph(random),
                life: between(random, 0.35, 0.65),
                age: 0,
                size: CELL_PX,
                kind: random() < 0.2 ? "head" : "normal",
                mutateIn: between(random, 0.05, 0.14),
              },
            ],
            MAX_GLYPHS,
          )
        }
      }
    } else {
      rainCarry = 0
    }

    ctx.font = `${CELL_PX}px ui-monospace, SFMono-Regular, Menlo, monospace`
    ctx.textAlign = "center"
    ctx.textBaseline = "middle"

    for (let i = streams.length - 1; i >= 0; i--) {
      const s = streams[i]
      if (!stepStream(s, frame.dt, random)) {
        streams.splice(i, 1)
        continue
      }
      if (s.delay > 0) continue
      const lifeRatio = s.age / s.life
      const fade = lifeRatio > 0.65 ? Math.max(0, (1 - lifeRatio) / 0.35) : 1
      const dir = s.vy < 0 ? 1 : -1
      for (let k = 0; k < s.trail; k++) {
        const gy = s.y + dir * k * s.stepPx
        if (gy < -CELL_PX || gy > frame.height + CELL_PX) continue
        const glyph = s.glyphs[k]
        if (!glyph) continue
        if (k === 0) {
          ctx.fillStyle = rgba(palette.head, 0.95 * fade)
        } else {
          const t = k / Math.max(1, s.trail - 1)
          const rgb = lerpRgb(palette.normal, palette.tail, t)
          ctx.fillStyle = rgba(rgb, (1 - t * 0.8) * 0.85 * fade)
        }
        ctx.fillText(glyph, s.x, gy)
      }
    }

    for (let i = waves.length - 1; i >= 0; i--) {
      const w = waves[i]
      if (!stepDecodeWave(w, frame.dt, random)) {
        waves.splice(i, 1)
        continue
      }
      const progress = w.age / w.life
      const span = Math.max(1, w.toX - w.fromX)
      const headX = w.reverse ? w.toX - progress * span : w.fromX + progress * span
      const band = Math.max(CELL_PX * 2.5, span * 0.18)
      const globalFade = progress > 0.7 ? Math.max(0, (1 - progress) / 0.3) : 1
      for (const slot of w.slots) {
        const dist = Math.abs(slot.x - headX)
        if (dist > band) continue
        const near = 1 - dist / band
        const rgb = near > 0.6 ? palette.head : palette.normal
        ctx.fillStyle = rgba(rgb, near * 0.9 * globalFade)
        ctx.fillText(slot.glyph, slot.x, w.y)
      }
    }

    for (let i = particles.length - 1; i >= 0; i--) {
      const p = particles[i]
      if (!stepGlyph(p, frame.dt, random)) {
        particles.splice(i, 1)
        continue
      }
      const alpha = Math.max(0, 1 - p.age / p.life)
      const rgb = palette[p.kind]
      ctx.fillStyle = rgba(rgb, alpha * 0.92)
      ctx.fillText(p.glyph, p.x, p.y)
    }

    return particles.length > 0 || streams.length > 0 || waves.length > 0 || (currentLine !== null && heat >= RAIN_FROM)
  }

  const surf = surface(canvas, draw)

  return {
    typed(at, deleted) {
      bumpHeat(deleted ? HEAT_BUMP * 0.4 : HEAT_BUMP)
      capAppend(particles, spawnTypedGlyphs(surf.local(at), deleted, heat, random), MAX_GLYPHS)
      surf.kick()
    },
    completed(from, to) {
      const w = spawnDecodeWave(surf.local(from), surf.local(to), 0.28, false, random)
      if (w) {
        waves.push(w)
        surf.kick()
      }
    },
    recalled(from, to, older) {
      const w = spawnDecodeWave(surf.local(from), surf.local(to), 0.34, older, random)
      if (w) {
        waves.push(w)
        surf.kick()
      }
    },
    pasted(span) {
      const local = localSpan(span)
      const letters = spanLetters(local, CELL_PX)
      bumpHeat(Math.min(MATRIX_PASTED_MOST, letters.length * MATRIX_PASTED_CHARGE))
      capAppend(particles, spawnSpanGlyphs(letters, local.y, "normal", random), MAX_GLYPHS)
      surf.kick()
    },
    cut(span) {
      const local = localSpan(span)
      const letters = spanLetters(local, CELL_PX)
      capAppend(particles, spawnSpanGlyphs(letters, local.y, "glitch", random), MAX_GLYPHS)
      surf.kick()
    },
    ran(line: LineShape) {
      const local = localSpan(line)
      const letters = spanLetters(local, CELL_PX)
      if (letters.length > 0) {
        capAppend(streams, spawnRunStreams(letters, local.y, heat, random), MAX_STREAMS)
      } else {
        const end = surf.local(line.end)
        capAppend(streams, spawnRunStreams([{ x: end.x, at: 0 }], end.y, heat, random), MAX_STREAMS)
      }
      surf.kick()
    },
    refused(at) {
      heat *= GLITCH_DECAY
      heatAt = performance.now()
      capAppend(particles, spawnRefusedGlitch(surf.local(at), random), MAX_GLYPHS)
      surf.kick()
    },
    lineIs(span) {
      currentLine = span ? localSpan(span) : null
    },
    dispose() {
      particles.length = 0
      streams.length = 0
      waves.length = 0
      currentLine = null
      surf.dispose()
    },
  }
}
