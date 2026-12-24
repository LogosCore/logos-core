import { describe, expect, it } from "vitest"
import { activeFrameIndex, frameCountOf, isLoudAt, previewKindOf, readAudioPreview } from "./recording-preview"

describe("recording preview helpers", () => {
  it("infers tile count from 16:9 horizontal strip dimensions", () => {
    expect(frameCountOf(0, 0)).toBe(1)
    expect(frameCountOf(240, 135)).toBe(1)
    expect(frameCountOf(240 * 6, 135)).toBe(6)
    expect(frameCountOf(240 * 8, 135)).toBe(8)
  })

  it("rotates frames on tick and lets pointer scrub override", () => {
    expect(activeFrameIndex(1, 5, null, 2)).toBe(0)
    expect(activeFrameIndex(6, 0, null, 2)).toBe(2)
    expect(activeFrameIndex(6, 5, null, 2)).toBe(1)
    expect(activeFrameIndex(6, 5, 0, 2)).toBe(0)
    expect(activeFrameIndex(6, 5, 0.5, 2)).toBe(3)
    expect(activeFrameIndex(6, 5, 1, 2)).toBe(5)
  })

  it("parses compact audio preview summaries and checks loud spans", () => {
    const peaks = btoa(String.fromCharCode(10, 120, 240))
    const parsed = readAudioPreview({
      version: 2,
      duration_ms: 15000,
      cols: 3,
      peaks,
      noise_db: -48.5,
      loud_count: 2,
      segments: [
        [1000, 4000],
        [9000, 12000],
      ],
    })
    expect(parsed.durationMs).toBe(15000)
    expect(parsed.cols).toBe(3)
    expect([...parsed.peaks]).toEqual([10, 120, 240])
    expect(parsed.loudCount).toBe(2)
    expect(isLoudAt(parsed.segments, 500)).toBe(false)
    expect(isLoudAt(parsed.segments, 2500)).toBe(true)
    expect(isLoudAt(parsed.segments, 6000)).toBe(false)
    expect(isLoudAt(parsed.segments, 10500)).toBe(true)
  })

  it("classifies recording preview kinds across states", () => {
    const base = {
      state: "SAVED",
      size: 1024,
      cleanedAt: null,
      format: "media",
      video: "CONVERTED",
      tracks: [{ kind: "video" }],
    }
    expect(previewKindOf(base)).toBe("video")
    expect(previewKindOf({ ...base, tracks: [{ kind: "audio" }] })).toBe("audio")
    expect(previewKindOf({ ...base, state: "RECORDING", video: "" })).toBe("recording")
    expect(previewKindOf({ ...base, video: "CONVERTING" })).toBe("encoding")
    expect(previewKindOf({ ...base, format: "guac", video: "" })).toBe("raw")
    expect(previewKindOf({ ...base, cleanedAt: "2026-12-24T12:00:00Z" })).toBe("cleaned")
    expect(previewKindOf({ ...base, size: 0, video: "" })).toBe("empty")
  })
})
