import type { RecordingState } from "@/graphql/gql/graphql"
import { describe, expect, test } from "vitest"
import {
  RECORDING_SPEEDS,
  SOUND_RECORDING_SPEEDS,
  advanceGuacPosition,
  downloadable,
  formatClock,
  formatRecordingSpeed,
  isCleaned,
  isSoundOnly,
  lineAt,
  opensOnRecordings,
  playable,
  recordingFileName,
  recordingState,
  settingsSummary,
  stepRecordingSpeed,
  tracksText,
  typedLines,
  videoNote,
  type KeyEventLike,
} from "./recording-values"

const key = (keysym: number, name: string, timestamp: number, pressed = true, value?: string): KeyEventLike => ({
  definition: { keysym, name, value },
  pressed,
  timestamp,
})
const char = (c: string, timestamp: number): KeyEventLike[] => [
  key(c.codePointAt(0)!, c, timestamp, true, c),
  key(c.codePointAt(0)!, c, timestamp + 30, false, c),
]
const word = (text: string, from: number): KeyEventLike[] => [...text].flatMap((c, i) => char(c, from + i * 100))

describe("typedLines", () => {
  test("characters as typed, a line ending at Enter or a pause", () => {
    const events = [
      ...word("dir", 0),
      key(0xff0d, "Return", 400, true, "\n"),
      key(0xff0d, "Return", 450, false, "\n"),
      ...word("cd x", 1000),
      // A pause: the next line.
      ...word("ok", 6000),
    ]
    expect(typedLines(events)).toEqual([
      { at: 0, text: "dir⏎" },
      { at: 1000, text: "cd x" },
      { at: 6000, text: "ok" },
    ])
  })

  test("keys that type nothing by name, chords with their modifiers, Shift and AltGr alone not", () => {
    const events = [
      key(0xffe3, "Ctrl", 0),
      key(0x63, "c", 10, true, "c"),
      key(0x63, "c", 20, false, "c"),
      key(0xffe1, "Shift", 30),
      key(0x74, "t", 40, true, "t"),
      key(0xffe1, "Shift", 50, false),
      key(0xffe3, "Ctrl", 60, false),
      key(0xffe1, "Shift", 100),
      key(0x41, "A", 110, true, "A"),
      key(0xffe1, "Shift", 120, false),
      key(0xfe03, "AltGr", 130),
      key(0x40, "@", 140, true, "@"),
      key(0xfe03, "AltGr", 150, false),
      key(0xff08, "Backspace", 200),
      key(0xff09, "Tab", 300),
      key(0x0100044f, "я", 400, true, "я"),
    ]
    expect(typedLines(events)).toEqual([{ at: 10, text: "<Ctrl+C><Ctrl+Shift+T>A@<Backspace><Tab>я" }])
  })

  test("none typed: no line", () => {
    expect(typedLines([key(0xffe1, "Shift", 0), key(0xffe1, "Shift", 10, false)])).toEqual([])
  })
})

test("lineAt is the last line begun by then", () => {
  const lines = [
    { at: 100, text: "a" },
    { at: 500, text: "b" },
    { at: 900, text: "c" },
  ]
  expect([0, 100, 499, 500, 2000].map((p) => lineAt(lines, p))).toEqual([-1, 0, 0, 1, 2])
  expect(lineAt([], 10)).toBe(-1)
})

test("formatClock", () => {
  expect([0, 999, 61_000, 3_599_000, 3_600_000, 36_061_000].map(formatClock)).toEqual([
    "0:00",
    "0:00",
    "1:01",
    "59:59",
    "1:00:00",
    "10:01:01",
  ])
})

describe("a recording's state", () => {
  const r: { state: RecordingState; end: string; msg: string | null; size: number; lost: number } = { state: "SAVED", end: "closed", msg: null, size: 100, lost: 0 }
  test("by how it ended", () => {
    expect(recordingState({ ...r, state: "RECORDING", end: null })).toEqual({ label: "recording", tone: "good", detail: null })
    expect(recordingState(r)).toEqual({ label: "closed", tone: "muted", detail: null })
    expect(recordingState({ ...r, end: "desktop", msg: "Disconnected." })).toEqual({
      label: "ended by the desktop",
      tone: "muted",
      detail: "Disconnected.",
    })
    expect(recordingState({ ...r, end: "core_stopped" })).toEqual({
      label: "core stopped",
      tone: "pending",
      detail: "its last seconds are lost",
    })
    expect(recordingState({ ...r, state: "FAILED", end: "not_opened", msg: "core cannot reach guacd", size: 0 })).toEqual({
      label: "did not open",
      tone: "bad",
      detail: "core cannot reach guacd",
    })
    expect(recordingState({ ...r, size: 0 }).label).toBe("nothing recorded")
    expect(recordingState({ ...r, lost: 2048 }).detail).toBe("2.0 KB lost: core's store did not take them")
  })

  test("plays once it ended with something in it; downloads as soon as it holds something", () => {
    expect(playable(r)).toBe(true)
    expect(playable({ state: "RECORDING", size: 100 })).toBe(false)
    expect(playable({ state: "SAVED", size: 0 })).toBe(false)
    expect(downloadable({ state: "RECORDING", size: 100 })).toBe(true)
    expect(downloadable({ state: "FAILED", size: 0 })).toBe(false)
  })

  test("a retention cleanup took its files: it is listed, says when, and neither plays nor downloads", () => {
    const cleaned = { ...r, cleanedAt: "2026-11-22T10:00:00Z" }
    expect(isCleaned(cleaned)).toBe(true)
    expect(isCleaned({ cleanedAt: undefined })).toBe(false)
    expect(isCleaned({ cleanedAt: null })).toBe(false)
    expect(playable(cleaned)).toBe(false)
    expect(downloadable(cleaned)).toBe(false)
    const state = recordingState(cleaned)
    expect(state.label).toBe("cleaned up")
    expect(state.tone).toBe("muted")
    expect(state.detail).toMatch(/^a retention cleanup deleted its files 2026\.11\.22 \d\d:00:00$/)
    expect(recordingState({ ...cleaned, lost: 2048 }).label).toBe("cleaned up")
  })
})

test("recordingFileName is core's, a terminal's transcript beside it", () => {
  const taskId = "3f2a9c1b-0000-4000-8000-000000000000"
  expect(recordingFileName({ front: "rdp", format: "guac", taskId, number: 4 })).toBe("desktop-rdp-3f2a9c1b-4.guac")
  expect(recordingFileName({ front: "terminal", format: "asciicast", taskId, number: 2 })).toBe("terminal-3f2a9c1b-2.cast")
  expect(recordingFileName({ front: "terminal", format: "asciicast", taskId, number: 2 }, "txt")).toBe("terminal-3f2a9c1b-2.txt")
})

test("a terminal's ends are said", () => {
  const r = { state: "SAVED" as RecordingState, size: 10, lost: 0, msg: "exit 3" }
  expect(recordingState({ ...r, end: "process" })).toEqual({ label: "process ended", tone: "muted", detail: "exit 3" })
  expect(recordingState({ ...r, end: "task_ended", msg: null }).label).toBe("task ended")
  expect(recordingState({ ...r, end: "reset", msg: null }).label).toBe("lost by the minion")
})

test("settingsSummary says those not at their defaults, as the form does", () => {
  const fields = [
    { key: "quality", label: "Quality", default: "balanced", options: [{ value: "best", label: "Best" }, { value: "balanced", label: "Balanced" }] },
    { key: "view_only", label: "View only", default: false },
    { key: "console", label: "Console", default: false },
    { key: "program", label: "Program", default: "" },
    { key: "font_size", label: "Font size", default: 12 },
  ]
  expect(
    settingsSummary(fields, { quality: "best", view_only: true, console: false, program: "", font_size: 16, extra: "x" }),
  ).toEqual(["Quality: Best", "View only", "Font size: 16", "extra: x"])
  expect(settingsSummary(fields, { quality: "balanced" })).toEqual([])
  expect(settingsSummary(fields, null)).toEqual([])
})

describe("a media stream's recording", () => {
  const taskId = "3f2a9c1b-0000-0000-0000-000000000000"
  const mic = { id: 1, kind: "audio", codec: "pcm_s16le", label: "Microphone", width: 0, height: 0, rate: 16000, channels: 2 }
  const cam = { id: 2, kind: "video", codec: "mjpeg", label: "Webcam", width: 640, height: 480, rate: 0, channels: 0 }

  test("is sound alone with no video track, and says its tracks", () => {
    expect(isSoundOnly({ format: "media", tracks: [mic] })).toBe(true)
    expect(isSoundOnly({ format: "media", tracks: [mic, cam] })).toBe(false)
    expect(isSoundOnly({ format: "media", tracks: [] })).toBe(false)
    expect(isSoundOnly({ format: "guac", tracks: [] })).toBe(false)
    expect(tracksText({ tracks: [mic, cam] })).toBe("Microphone · pcm_s16le · 16 kHz stereo; Webcam · mjpeg · 640×480")
    expect(tracksText({ tracks: [] })).toBe("")
  })

  test("is an audio file once encoded, sound alone; a video with a picture", () => {
    expect(videoNote({ video: "CONVERTED", videoError: null, format: "media", tracks: [mic] })?.text).toBe("audio")
    expect(videoNote({ video: "CONVERTED", videoError: null, format: "media", tracks: [mic, cam] })?.text).toBe("video")
    expect(videoNote({ video: "CONVERTING", videoError: null, format: "media", tracks: [mic] })?.title).toContain("an audio file")
    expect(videoNote({ video: "CONVERTED", videoError: null })?.text).toBe("video")
  })

  test("is saved as stream-, .m4a for sound alone", () => {
    expect(recordingFileName({ front: "media", format: "media", taskId, number: 1, tracks: [mic] })).toBe("stream-3f2a9c1b-1.m4a")
    expect(recordingFileName({ front: "media", format: "media", taskId, number: 2, tracks: [mic, cam] })).toBe("stream-3f2a9c1b-2.mp4")
  })
})

describe("opensOnRecordings", () => {
  const terminalTunnel = { front: "terminal", reverse: false }

  test("opens terminal tunnels on Recordings once ended or stopped, and Terminal while live", () => {
    expect(opensOnRecordings({ state: "QUEUED", tunnel: terminalTunnel })).toBe(false)
    expect(opensOnRecordings({ state: "RUNNING", tunnel: terminalTunnel })).toBe(false)
    expect(opensOnRecordings({ state: "RUNNING", cancelRequestedAt: "2026-12-30T12:00:00Z", tunnel: terminalTunnel })).toBe(true)
    expect(opensOnRecordings({ state: "DONE", tunnel: terminalTunnel })).toBe(true)
    expect(opensOnRecordings({ state: "CANCELLED", tunnel: terminalTunnel })).toBe(true)
    expect(opensOnRecordings({ state: "FAILED", tunnel: terminalTunnel })).toBe(true)
  })

  test("leaves non-terminal tunnels off Recordings by default and keeps media stream behavior", () => {
    expect(opensOnRecordings({ state: "DONE", tunnel: { front: "socks", reverse: false } })).toBe(false)
    expect(opensOnRecordings({ state: "DONE", tunnel: { front: "rdp", reverse: false } })).toBe(false)
    expect(opensOnRecordings({ state: "DONE", tunnel: { front: "terminal", reverse: true } })).toBe(false)
    expect(opensOnRecordings({ result: "media_stream", state: "RUNNING" })).toBe(false)
    expect(opensOnRecordings({ result: "media_stream", state: "DONE" })).toBe(true)
  })
})

describe("recording playback speed helpers", () => {
  test("formats multipliers and steps through speed presets cleanly", () => {
    expect(formatRecordingSpeed(1)).toBe("1×")
    expect(formatRecordingSpeed(0.75)).toBe("0.75×")
    expect(formatRecordingSpeed(1.5)).toBe("1.5×")

    expect(stepRecordingSpeed(RECORDING_SPEEDS, 1, 1)).toBe(1.5)
    expect(stepRecordingSpeed(RECORDING_SPEEDS, 1.5, 1)).toBe(2)
    expect(stepRecordingSpeed(RECORDING_SPEEDS, 16, 1)).toBe(16)
    expect(stepRecordingSpeed(RECORDING_SPEEDS, 1, -1)).toBe(0.5)
    expect(stepRecordingSpeed(RECORDING_SPEEDS, 0.5, -1)).toBe(0.5)
    // Arbitrary intermediate rate from native browser controls steps to nearest neighbor.
    expect(stepRecordingSpeed(RECORDING_SPEEDS, 1.25, 1)).toBe(1.5)
    expect(stepRecordingSpeed(RECORDING_SPEEDS, 1.25, -1)).toBe(1)
    expect(stepRecordingSpeed(SOUND_RECORDING_SPEEDS, 2, 1)).toBe(3)
    expect(stepRecordingSpeed(SOUND_RECORDING_SPEEDS, 3, 1)).toBe(4)
  })

  test("advanceGuacPosition advances linearly when pause skipping is off and jumps idle gaps when on", () => {
    const syncs = [0, 100, 15_000, 15_200]
    expect(advanceGuacPosition(syncs, 100, 500, null, 15_200)).toBe(600)
    expect(advanceGuacPosition(syncs, 2_000, 500, null, 15_200)).toBe(2_500)

    // With maxPauseMs = 2000: [100..15000] plays up to 2100, then jumps straight to 15000.
    expect(advanceGuacPosition(syncs, 100, 500, 2_000, 15_200)).toBe(600)
    expect(advanceGuacPosition(syncs, 2_000, 150, 2_000, 15_200)).toBe(15_050)
    // Scrubbed mid-pause at 8000 immediately jumps to 15000 + delta.
    expect(advanceGuacPosition(syncs, 8_000, 25, 2_000, 15_200)).toBe(15_025)
    // Clamps at durationMs.
    expect(advanceGuacPosition(syncs, 15_100, 500, 2_000, 15_200)).toBe(15_200)
  })
})

