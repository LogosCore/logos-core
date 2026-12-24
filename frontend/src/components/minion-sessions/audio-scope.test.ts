import { describe, expect, it } from "vitest"
import {
  AudioScope,
  KEEP_SECONDS,
  VIEW_DRIFT,
  VIEW_JUMP_MS,
  VIEW_LEAD_MS,
  WAVE_BINS_PER_S,
  dbText,
  nextViewEnd,
  toDb,
  waveFloor,
  waveFrac,
} from "./audio-scope"

/** ms of a sine at hz and amplitude a, in frames of 50 ms from ts. */
function feed(s: AudioScope, hz: number, a: number, ms: number, ts = 0, channels = 1) {
  const per = Math.round((s.rate * 50) / 1000)
  let n = 0
  for (let t = ts; t < ts + ms; t += 50) {
    const ch = Array.from({ length: channels }, () => new Float32Array(per))
    for (let i = 0; i < per; i++) {
      const v = a * Math.sin((2 * Math.PI * hz * (n + i)) / s.rate)
      for (const c of ch) c[i] = v
    }
    n += per
    s.push(ch, t)
  }
}

describe("audio scope", () => {
  it("measures a sine's level: RMS 3 dB under its peak", () => {
    const s = new AudioScope(16000)
    feed(s, 440, 0.5, 1000)
    const lv = s.level(100)
    expect(lv.peakDb).toBeCloseTo(toDb(0.5), 1)
    expect(lv.rmsDb).toBeCloseTo(toDb(0.5) - 3.01, 1)
    expect(s.waveAt(0)).toBeCloseTo(toDb(0.5), 1)
  })

  it("says nothing for silence, and before any sound", () => {
    const s = new AudioScope(16000)
    expect(s.level().rmsDb).toBe(-Infinity)
    expect(s.waveAt(0)).toBeNull()
    feed(s, 440, 0, 500)
    expect(s.level().rmsDb).toBe(-Infinity)
    expect(s.waveAt(0)).toBe(-Infinity)
  })

  it("keeps a gap in the stream's time as nothing", () => {
    const s = new AudioScope(16000)
    feed(s, 440, 0.5, 1000, 0)
    feed(s, 440, 0.5, 500, 3000)
    expect(s.waveAt(0.2)).not.toBeNull()
    expect(s.waveAt(1)).toBeNull()
    expect(s.waveAt(2.4)).toBeNull()
    expect(s.waveAt(2.6)).not.toBeNull()
    // Older than the window: none.
    expect(s.waveAt(KEEP_SECONDS)).toBeNull()
    expect(s.wMax.length).toBe(KEEP_SECONDS * WAVE_BINS_PER_S)
    // Where the picture puts the newest: the end of the newest bin.
    expect(s.endMs).toBe(3500)
    expect(s.waveEndMs).toBeCloseTo(3500)
  })

  it("counts clipping: three samples in a row at full scale, not one", () => {
    const s = new AudioScope(16000)
    const pop = new Float32Array(800)
    pop[10] = 1
    s.push([pop], 0)
    expect(s.clips).toBe(0)
    const cut = new Float32Array(800)
    cut.fill(-1, 100, 110)
    s.push([new Float32Array(800), cut], 50)
    expect(s.clips).toBe(1)
  })

  it("draws levels in dB from a floor, -60 unless said", () => {
    expect(waveFrac(-Infinity)).toBe(0)
    expect(waveFrac(-70)).toBe(0)
    expect(waveFrac(-30)).toBeCloseTo(0.5)
    expect(waveFrac(0)).toBe(1)
    expect(waveFrac(-24, -12)).toBe(0)
    expect(waveFrac(-6, -12)).toBeCloseTo(0.5)
  })

  it("puts the waveform's centre line at the track's noise, -60 to -12", () => {
    const s = new AudioScope(16000)
    expect(waveFloor(s)).toBeNull()
    // Hiss at 0.01 (-40 dB), a second of speech at 0.5 among it.
    feed(s, 3000, 0.01, 4000)
    feed(s, 440, 0.5, 1000, 4000)
    feed(s, 3000, 0.01, 4000, 5000)
    expect(waveFloor(s)).toBeCloseTo(-40 + 3, 0)
    const loud = new AudioScope(16000)
    feed(loud, 3000, 0.9, 2000)
    expect(waveFloor(loud)).toBe(-12)
    const none = new AudioScope(16000)
    feed(none, 440, 0, 2000)
    expect(waveFloor(none)).toBe(-60)
  })

  it("says levels", () => {
    expect([dbText(-18.4), dbText(-0.2), dbText(-Infinity)]).toEqual(["−18 dB", "0 dB", "−∞ dB"])
  })

  it("runs the picture's clock steadily a little behind the newest sound", () => {
    // It starts, and jumps after a stall or a burst far off, VIEW_LEAD_MS behind.
    expect(nextViewEnd(null, 5000, 16)).toBe(5000 - VIEW_LEAD_MS)
    expect(nextViewEnd(1000, 1000 + VIEW_LEAD_MS + VIEW_JUMP_MS + 1, 16)).toBe(1000 + VIEW_JUMP_MS + 1)
    // At the lead, real time; further behind or closer, within VIEW_DRIFT of it.
    expect(nextViewEnd(5000 - VIEW_LEAD_MS, 5000, 16)).toBeCloseTo(5000 - VIEW_LEAD_MS + 16)
    const behind = nextViewEnd(4000, 5000, 16) - 4000
    expect(behind).toBeGreaterThan(16)
    expect(behind).toBeLessThanOrEqual(16 * (1 + VIEW_DRIFT) + 1e-9)
    const close = nextViewEnd(4900, 5000, 16) - 4900
    expect(close).toBeLessThan(16)
    expect(close).toBeGreaterThanOrEqual(16 * (1 - VIEW_DRIFT) - 1e-9)
    // Sound having stopped coming: it waits at the newest.
    let v = 4800
    for (let i = 0; i < 100; i++) v = nextViewEnd(v, 5000, 16)
    expect(v).toBe(5000)
  })

  it("takes sound read faster than it plays: its bins cover their own time", () => {
    const s = new AudioScope(16000)
    // 4 s of the stream read in 1 s of samples (4x), then 1 s at its pace: 5 s kept, no gap.
    const fast = new Float32Array(16000).fill(0.25)
    s.push([fast], 0, 4000)
    feed(s, 440, 0.25, 1000, 4000)
    expect(s.endMs).toBe(5000)
    expect(s.waveEndMs).toBeCloseTo(5000)
    for (const ago of [0.5, 1.5, 3, 4.5]) expect(s.waveAt(ago)).not.toBeNull()
    expect(s.waveAt(5.5)).toBeNull()
  })
})
