import { describe, expect, it } from "vitest"
import { seeded } from "./prompt-fx-model"
import {
  CELL_PX,
  RAIN_FROM,
  ambientRainRate,
  spawnDecodeWave,
  spawnRefusedGlitch,
  spawnRunStreams,
  spawnSpanGlyphs,
  spawnTypedGlyphs,
  stepDecodeWave,
  stepGlyph,
  stepStream,
} from "./prompt-fx-matrix-model"

describe("prompt matrix effect model", () => {
  it("computes ambient rain rate only above RAIN_FROM", () => {
    expect(ambientRainRate(0)).toBe(0)
    expect(ambientRainRate(RAIN_FROM - 0.01)).toBe(0)
    const low = ambientRainRate(RAIN_FROM)
    const mid = ambientRainRate(0.6)
    const high = ambientRainRate(1)
    expect(low).toBeGreaterThan(0)
    expect(mid).toBeGreaterThan(low)
    expect(high).toBeGreaterThan(mid)
  })

  it("spawns rising glyphs when typing and falling glitch glyphs when deleting", () => {
    const r = seeded(42)
    const cold = spawnTypedGlyphs({ x: 100, y: 200 }, false, 0, r)
    const hot = spawnTypedGlyphs({ x: 100, y: 200 }, false, 1, r)
    expect(cold.length).toBeGreaterThan(0)
    expect(hot.length).toBeGreaterThan(cold.length)
    expect(cold[0].kind).toBe("head")
    expect(cold.every((g) => g.vy < 0 && g.gravity === 0)).toBe(true)

    const del = spawnTypedGlyphs({ x: 100, y: 200 }, true, 0.5, r)
    expect(del.length).toBeGreaterThanOrEqual(3)
    expect(del.every((g) => g.kind === "glitch" && g.vy > 0 && g.gravity > 0)).toBe(true)
  })

  it("spawns span glyphs for paste and cut", () => {
    const r = seeded(7)
    const letters = [
      { x: 10, at: 0 },
      { x: 24, at: 0.5 },
      { x: 38, at: 1 },
    ]
    const pasted = spawnSpanGlyphs(letters, 50, "normal", r)
    const cut = spawnSpanGlyphs(letters, 50, "glitch", r)
    expect(pasted.length).toBeGreaterThanOrEqual(3)
    expect(pasted.every((g) => g.vy < 0)).toBe(true)
    expect(cut.every((g) => g.kind === "glitch" && g.vy > 0)).toBe(true)
  })

  it("creates decode waves only for spans at least 6px wide", () => {
    const r = seeded(11)
    expect(spawnDecodeWave({ x: 10, y: 20 }, { x: 14, y: 20 }, 0.3, false, r)).toBeNull()
    const wave = spawnDecodeWave({ x: 10, y: 20 }, { x: 10 + CELL_PX * 4, y: 20 }, 0.3, true, r)
    expect(wave).not.toBeNull()
    expect(wave!.reverse).toBe(true)
    expect(wave!.slots.length).toBe(4)
  })

  it("creates staggered upward streams when running a line", () => {
    const r = seeded(99)
    const letters = [
      { x: 20, at: 0 },
      { x: 40, at: 0.5 },
      { x: 60, at: 1 },
    ]
    const streams = spawnRunStreams(letters, 300, 0.5, r)
    expect(streams).toHaveLength(3)
    expect(streams.every((s) => s.vy < 0 && s.glyphs.length === s.trail)).toBe(true)
    expect(streams[0].delay).toBe(0)
    expect(streams[2].delay).toBeGreaterThan(streams[0].delay)
  })

  it("spawns glitch burst on refused", () => {
    const r = seeded(123)
    const burst = spawnRefusedGlitch({ x: 50, y: 50 }, r)
    expect(burst.length).toBeGreaterThanOrEqual(8)
    expect(burst.every((g) => g.kind === "glitch")).toBe(true)
  })

  it("steps particles, streams, and waves until expiry and mutates glyphs", () => {
    const r = seeded(5)
    const [g] = spawnTypedGlyphs({ x: 50, y: 50 }, false, 0.2, r)
    g.mutateIn = 0.01
    expect(stepGlyph(g, 0.02, r)).toBe(true)
    expect(g.age).toBeCloseTo(0.02)
    expect(stepGlyph(g, g.life, r)).toBe(false)

    const [s] = spawnRunStreams(
      [
        { x: 10, at: 0 },
        { x: 30, at: 1 },
      ],
      100,
      0,
      r,
    )
    expect(stepStream(s, 0.01, r)).toBe(true)
    expect(stepStream(s, s.life, r)).toBe(false)

    const w = spawnDecodeWave({ x: 0, y: 10 }, { x: 48, y: 10 }, 0.2, false, r)!
    expect(stepDecodeWave(w, 0.05, r)).toBe(true)
    expect(stepDecodeWave(w, 0.2, r)).toBe(false)
  })
})
