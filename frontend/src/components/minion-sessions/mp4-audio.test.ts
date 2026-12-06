import { readFileSync } from "node:fs"
import { resolve } from "node:path"
import { describe, expect, it } from "vitest"
import { findMoov, frameAt, parseMp4Audio } from "./mp4-audio"

// testdata/sound.mp4: 1.5 s of a 1 kHz tone, 16 kHz stereo AAC at 24 kb/s, its index first, as core's encoder makes
// them (ffmpeg -c:a aac -movflags +faststart).
const file = new Uint8Array(readFileSync(resolve(__dirname, "testdata/sound.mp4")))

describe("an MP4's sound, by its index", () => {
  it("finds its index at its start, and reads its track", () => {
    const at = findMoov(file)!
    expect(at.offset).toBeGreaterThan(0)
    expect(at.offset + at.size).toBeLessThan(file.length)
    const a = parseMp4Audio(file.subarray(at.offset, at.offset + at.size))
    expect(a.codec).toBe("mp4a.40.2")
    expect(a.sampleRate).toBe(16000)
    expect(a.channels).toBe(2)
    expect(a.description.length).toBeGreaterThanOrEqual(2)
    // 1024 samples a frame: 64 ms (the last one cut to the sound's end); the encoder's priming frame before 0.
    expect(a.durations.slice(0, -1).every((d) => d === 0.064)).toBe(true)
    expect(a.durations.at(-1)).toBeLessThanOrEqual(0.064)
    expect(a.times[0]).toBeCloseTo(-0.064)
    expect(a.times[1]).toBeCloseTo(0)
    expect(a.times.at(-1)! + a.durations.at(-1)!).toBeGreaterThanOrEqual(1.5)
    // Each frame where the next one's bytes start, all in the file.
    for (let i = 1; i < a.offsets.length; i++) expect(a.offsets[i]).toBe(a.offsets[i - 1] + a.sizes[i - 1])
    expect(a.offsets.at(-1)! + a.sizes.at(-1)!).toBeLessThanOrEqual(file.length)
  })

  it("finds the frame that holds a time", () => {
    const at = findMoov(file)!
    const a = parseMp4Audio(file.subarray(at.offset, at.offset + at.size))
    expect(frameAt(a, -1)).toBe(0)
    expect(frameAt(a, 0)).toBe(1)
    expect(frameAt(a, 0.07)).toBe(2)
    expect(frameAt(a, 99)).toBe(a.times.length)
  })

  it("says what it lacks", () => {
    // Its header is enough to find it; less, and it is not found.
    expect(findMoov(file.subarray(0, 40))).toEqual(findMoov(file))
    expect(findMoov(file.subarray(0, 20))).toBeNull()
    expect(() => parseMp4Audio(new Uint8Array(16))).toThrow("no moov box")
  })
})
