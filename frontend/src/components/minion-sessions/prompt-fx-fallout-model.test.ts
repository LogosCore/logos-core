import { describe, expect, it } from "vitest"
import { seeded, type TextSpan } from "./prompt-fx-model"
import {
  MAX_CLOUD_WIDTH,
  MIN_CLOUD_WIDTH,
  PYRO_NOISE_SIZE,
  WHITEOUT_FADE,
  WHITEOUT_HOLD,
  blastBounds,
  buildPyroNoise3D,
  capState,
  cloudShapeOf,
  cloudWidthForCommand,
  commandSpanCenterX,
  commandSpanWidth,
  createBlast,
  shakeOffset,
  stepBlast,
  whiteoutAlpha,
} from "./prompt-fx-fallout-model"

describe("prompt fallout effect model", () => {
  it("measures visible command span width and center within input bounds", () => {
    const span: TextSpan = {
      text: "whoami",
      xs: [10, 18, 26, 34, 42, 50, 58],
      y: 300,
      left: 20,
      right: 54,
    }
    expect(commandSpanWidth(span)).toBe(34)
    expect(commandSpanCenterX(span)).toBe(37)
  })

  it("scales mushroom cloud width monotonically with command width and scales cloud proportions from width", () => {
    const tiny = cloudWidthForCommand(12)
    const medium = cloudWidthForCommand(120)
    const huge = cloudWidthForCommand(500)
    expect(tiny).toBeGreaterThanOrEqual(MIN_CLOUD_WIDTH)
    expect(medium).toBeGreaterThan(tiny)
    expect(huge).toBeGreaterThan(medium)
    expect(huge).toBeLessThanOrEqual(MAX_CLOUD_WIDTH)

    // Narrow pane clamps maximum cloud width cleanly.
    expect(cloudWidthForCommand(500, 220)).toBeCloseTo(220 * 0.78)

    const smallShape = cloudShapeOf(tiny, 600)
    const bigShape = cloudShapeOf(medium, 600)
    expect(bigShape.capRx).toBeGreaterThan(smallShape.capRx)
    expect(bigShape.capRy).toBeGreaterThan(smallShape.capRy)
    expect(bigShape.rise).toBeGreaterThan(smallShape.rise)
    expect(bigShape.stemBase).toBeGreaterThan(smallShape.stemBase)
    expect(bigShape.skirtRx).toBeGreaterThan(smallShape.skirtRx)

    // Low ceiling keeps the dome inside groundY.
    const cramped = cloudShapeOf(300, 160)
    expect(cramped.rise + cramped.capRy).toBeLessThanOrEqual(160)
  })

  it("flashes instantly white on Enter and slowly reveals the UI", () => {
    expect(whiteoutAlpha(0, true)).toBe(1)
    expect(whiteoutAlpha(WHITEOUT_HOLD, true)).toBe(1)
    const mid = whiteoutAlpha(WHITEOUT_HOLD + WHITEOUT_FADE * 0.4, true)
    const late = whiteoutAlpha(WHITEOUT_HOLD + WHITEOUT_FADE * 0.8, true)
    expect(mid).toBeLessThan(1)
    expect(mid).toBeGreaterThan(late)
    expect(late).toBeGreaterThan(0)
    expect(whiteoutAlpha(WHITEOUT_HOLD + WHITEOUT_FADE + 0.01, true)).toBe(0)
    // Suppressed flash (WCAG rate limit) produces no whiteout.
    expect(whiteoutAlpha(0, false)).toBe(0)
  })

  it("shakes the UI harder for wider clouds and decays cleanly to zero", () => {
    const r = seeded(17)
    const small = createBlast(200, 400, MIN_CLOUD_WIDTH, true, r)
    const big = createBlast(200, 400, 320, true, r)
    expect(big.shakeAmp).toBeGreaterThan(small.shakeAmp)
    expect(big.life).toBeGreaterThan(small.life)

    big.age = 0.07
    const early = shakeOffset(big)
    expect(Math.hypot(early.x, early.y)).toBeGreaterThan(0)

    big.age = big.shakeDuration
    expect(shakeOffset(big)).toEqual({ x: 0, y: 0 })
  })

  it("rises, expands, cools, and expires as the blast steps forward", () => {
    const blast = createBlast(180, 420, 200, true, seeded(9))
    const startCap = capState(blast)

    expect(stepBlast(blast, 0.6)).toBe(true)
    const midCap = capState(blast)
    expect(midCap.y).toBeLessThan(startCap.y)
    expect(midCap.rx).toBeGreaterThan(startCap.rx)
    expect(midCap.fire).toBeLessThan(startCap.fire)

    expect(stepBlast(blast, blast.life)).toBe(false)
  })

  it("computes clamped blast bounds and builds a seamless non-degenerate 3D pyro noise volume", () => {
    const blast = createBlast(120, 340, 220, true, seeded(3))
    const rect = blastBounds(blast, 800, 360)
    expect(rect.x).toBeGreaterThanOrEqual(0)
    expect(rect.y).toBeGreaterThanOrEqual(0)
    expect(rect.x + rect.width).toBeLessThanOrEqual(800)
    expect(rect.y + rect.height).toBeLessThanOrEqual(360)

    const vol = buildPyroNoise3D(16, 42)
    expect(vol.length).toBe(16 * 16 * 16 * 4)
    let minR = 255
    let maxR = 0
    let minG = 255
    let maxG = 0
    for (let i = 0; i < vol.length; i += 4) {
      if (vol[i] < minR) minR = vol[i]
      if (vol[i] > maxR) maxR = vol[i]
      if (vol[i + 1] < minG) minG = vol[i + 1]
      if (vol[i + 1] > maxG) maxG = vol[i + 1]
    }
    expect(maxR - minR).toBeGreaterThan(120)
    expect(maxG - minG).toBeGreaterThan(120)
    expect(PYRO_NOISE_SIZE).toBe(32)
  })
})
