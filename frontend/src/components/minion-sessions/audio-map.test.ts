import { describe, expect, it } from "vitest"
import { nextPart, partAt, previousPart, readAudioMap, skipQuiet, type LoudPart } from "./audio-map"

const b64 = (bytes: number[]) => btoa(String.fromCharCode(...bytes.map((b) => b & 0xff)))

describe("an audio map", () => {
  it("reads core's JSON: peaks as -1..1 pairs, the spectrogram's cells, the parts in seconds", () => {
    const m = readAudioMap({
      version: 1,
      duration_ms: 2500,
      peaks: { per_s: 50, data: b64([-127, 127, -64, 32]) },
      spectrogram: { cols_per_s: 4, bands: 2, min_hz: 80, max_hz: 8000, data: b64([0, 255, 128, 1]) },
      noise_db: -45.5,
      segments: [[740, 3440, -11.5, -37.9, 12.4], [5000, 6000, -3, -30]],
    })
    expect(m.duration).toBe(2.5)
    expect([...m.peaks].map((v) => Math.round(v * 127))).toEqual([-127, 127, -64, 32])
    expect([...m.spec]).toEqual([0, 255, 128, 1])
    // Over its own noise, as the map says; else over the recording's.
    expect(m.parts).toEqual([
      { start: 0.74, end: 3.44, peakDb: -11.5, levelDb: -37.9, overDb: 12.4 },
      { start: 5, end: 6, peakDb: -3, levelDb: -30, overDb: 15.5 },
    ])
    expect(m.cut).toBe(false)
    expect(() => readAudioMap({ version: 2 })).toThrow()
  })

  const parts: LoudPart[] = [
    { start: 2, end: 4, peakDb: -10, levelDb: -20, overDb: 10 },
    { start: 10, end: 11, peakDb: -10, levelDb: -20, overDb: 10 },
    { start: 30, end: 33, peakDb: -10, levelDb: -20, overDb: 10 },
  ]

  it("finds the part a time is in, the next and the one before", () => {
    expect([partAt(parts, 1), partAt(parts, 2), partAt(parts, 3.9), partAt(parts, 4), partAt(parts, 31)]).toEqual([-1, 0, 0, -1, 2])
    expect([nextPart(parts, 0), nextPart(parts, 2), nextPart(parts, 12), nextPart(parts, 31)]).toEqual([0, 1, 2, -1])
    // Within a part's first second, the one before it; later, its own start.
    expect([previousPart(parts, 10.5), previousPart(parts, 11.5), previousPart(parts, 2.5), previousPart(parts, 50)]).toEqual([0, 1, -1, 2])
  })

  it("skips quiet: from a pause to the next part, not within a part or a short pause", () => {
    expect(skipQuiet(parts, 5)).toBe(10)
    expect(skipQuiet(parts, 3)).toBeNull()
    expect(skipQuiet(parts, 9.5)).toBeNull()
    expect(skipQuiet(parts, 40)).toBeNull()
  })
})
