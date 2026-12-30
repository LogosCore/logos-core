import type { RecordingFieldsFragment } from "@/graphql/gql/graphql"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"
import { trackText, type MediaTrack } from "./media-stream"
import { FRONT_TERMINAL, type Tone } from "./tunnel-values"

// A task's or a whole machine's recordings, as their Recordings views show
// them (docs: contracts/tunnel-fronts.md, Recordings): each desktop
// opened in the web app, or each terminal session, recorded by core as it
// went. A desktop's plays in Guacamole's own player, what was typed read
// from its key events; a terminal's (an asciicast) in xterm.js, as the
// Terminal tab shows one (cast-values.ts). One a retention cleanup took
// (docs: Storage, Retention cleanups) is listed, and no longer plays.

export type Recording = RecordingFieldsFragment

export const RECORDING_SPEEDS = [0.5, 1, 1.5, 2, 4, 8, 16] as const
export const SOUND_RECORDING_SPEEDS = [0.5, 0.75, 1, 1.25, 1.5, 2, 3, 4] as const
export const MAX_RECORDING_PAUSE_MS = 2000

/** Formats a playback multiplier ("1×", "1.5×", "0.75×") without float noise. */
export function formatRecordingSpeed(speed: number): string {
  return `${Number(speed.toFixed(2))}×`
}

/** Steps to the next slower (-1) or faster (+1) speed in a sorted speed list. */
export function stepRecordingSpeed(speeds: readonly number[], current: number, dir: -1 | 1): number {
  if (speeds.length === 0) return current
  if (dir > 0) {
    for (const s of speeds) {
      if (s > current + 0.001) return s
    }
    return speeds[speeds.length - 1]
  }
  for (let i = speeds.length - 1; i >= 0; i--) {
    if (speeds[i] < current - 0.001) return speeds[i]
  }
  return speeds[0]
}

/**
 * Advances a Guacamole recording's position by deltaMs (already scaled by
 * playback speed), jumping across any idle gap between consecutive sync
 * timestamps longer than maxPauseMs once maxPauseMs of that gap has played.
 */
export function advanceGuacPosition(
  syncs: readonly number[],
  fromMs: number,
  deltaMs: number,
  maxPauseMs: number | null,
  durationMs: number,
): number {
  if (durationMs <= 0) return 0
  if (fromMs >= durationMs || deltaMs <= 0) return Math.min(Math.max(0, fromMs), durationMs)
  if (maxPauseMs === null || syncs.length < 2) {
    return Math.min(fromMs + deltaMs, durationMs)
  }
  let lo = 0
  let hi = syncs.length - 1
  let i = -1
  while (lo <= hi) {
    const mid = (lo + hi) >> 1
    if (syncs[mid] <= fromMs) {
      i = mid
      lo = mid + 1
    } else {
      hi = mid - 1
    }
  }
  let pos = Math.max(0, fromMs)
  let remaining = deltaMs
  while (remaining > 0) {
    const prevSync = i >= 0 ? syncs[i] : 0
    const nextIdx = i + 1
    if (nextIdx >= syncs.length) {
      pos += remaining
      break
    }
    const nextSync = syncs[nextIdx]
    const cap = nextSync - prevSync > maxPauseMs ? prevSync + maxPauseMs : nextSync
    if (pos >= cap) {
      pos = nextSync
      i = nextIdx
      continue
    }
    const room = cap - pos
    if (remaining < room) {
      pos += remaining
      break
    }
    remaining -= room
    pos = nextSync
    i = nextIdx
  }
  return Math.min(pos, durationMs)
}

const FINISHED_TASK_STATES = new Set(["DONE", "FAILED", "CANCELLED"])

/**
 * Whether a recorded task opened now should start on its Recordings tab
 * rather than its live tab: a media stream once the task ended, or a terminal
 * tunnel once it ended or was stopped (core closes its port on cancel).
 */
export function opensOnRecordings(t: {
  result?: string | null
  state: string
  cancelRequestedAt?: string | null
  tunnel?: { front: string; reverse: boolean } | null
}): boolean {
  if (t.result === "media_stream") return FINISHED_TASK_STATES.has(t.state)
  const isTerminal = t.tunnel != null && !t.tunnel.reverse && t.tunnel.front === FRONT_TERMINAL
  return isTerminal && (FINISHED_TASK_STATES.has(t.state) || Boolean(t.cancelRequestedAt))
}

/** A recording's file formats. */
export const GUAC = "guac"
export const ASCIICAST = "asciicast"

/** Whether it is a terminal's: an asciicast. */
export function isTerminalRecording(r: Pick<Recording, "format">): boolean {
  return r.format === ASCIICAST
}

/** Whether a recording is a media stream's: its frames, which play once core made them a video. */
export function isMediaRecording(r: Pick<Recording, "format">): boolean {
  return r.format === "media"
}

/** Whether a media stream's recording is sound alone: no video track, so its MP4 is AAC alone. */
export function isSoundOnly(r: Pick<Recording, "format" | "tracks">): boolean {
  return isMediaRecording(r) && r.tracks.length > 0 && !r.tracks.some((t) => t.kind === "video")
}

/** A media recording's tracks in a line, as the Live tab says each ("Microphone · pcm_s16le · 16 kHz stereo"), several apart. */
export function tracksText(r: Pick<Recording, "tracks">): string {
  return r.tracks.map((t) => trackText({ ...t, kind: t.kind === "video" ? "video" : "audio" } satisfies MediaTrack)).join("; ")
}

export const RECORDING = "RECORDING"
export const SAVED = "SAVED"
export const FAILED = "FAILED"

/** Whether a desktop's recording is a video now (docs: Tunnels, Recordings): its file is then the video. */
export function isVideo(r: Pick<Recording, "video">): boolean {
  return r.video === "CONVERTED"
}

/** Its bytes as its file has them: the video's once it is one. */
export function fileSize(r: Pick<Recording, "video" | "videoSize" | "size">): number {
  return isVideo(r) ? (r.videoSize ?? 0) : r.size
}

/** What became of its video, for the list: null while none is made (no encoder, or a terminal's). A media stream's of
 * sound alone is an audio file (AAC, MP4), and says so. */
export function videoNote(
  r: Pick<Recording, "video" | "videoError"> & Partial<Pick<Recording, "format" | "tracks">>,
): { text: string; title: string } | null {
  const sound = r.format === "media" && r.tracks !== undefined && isSoundOnly({ format: r.format, tracks: r.tracks })
  const what = sound ? "an audio file" : "a video"
  switch (r.video) {
    case "CONVERTING":
      return {
        text: sound ? "encoding…" : "becoming a video…",
        title:
          r.format === "media"
            ? `The encoder is making ${what} of it: it plays once it is one`
            : "The encoder is making a video of it: it plays as recorded meanwhile",
      }
    case "CONVERTED":
      return sound
        ? { text: "audio", title: "An audio file now (AAC, MP4): the recording it was made from is gone" }
        : { text: "video", title: "A video now (H.264, MP4): the recording it was made from is gone" }
    case "FAILED":
      return {
        text: sound ? "not encoded" : "no video",
        title: `The encoder failed on it: it stays as it was recorded${r.videoError ? ` (${r.videoError})` : ""}`,
      }
  }
  return null
}

/** Whether a retention cleanup took its files: its record stays, it no longer plays or downloads. */
export function isCleaned(r: Pick<Recording, "cleanedAt">): boolean {
  return r.cleanedAt != null
}

/** Whether a recording plays: it ended, holds something, and keeps its files. */
export function playable(r: Pick<Recording, "state" | "size" | "cleanedAt"> & Partial<Pick<Recording, "format" | "video">>): boolean {
  return r.state === SAVED && r.size > 0 && !isCleaned(r) && (r.format !== "media" || r.video === "CONVERTED")
}

/** Whether its file downloads: anything kept of it, ended or not. */
export function downloadable(r: Pick<Recording, "state" | "size" | "cleanedAt"> & Partial<Pick<Recording, "format" | "video">>): boolean {
  return r.state !== FAILED && r.size > 0 && !isCleaned(r) && (r.format !== "media" || r.video === "CONVERTED")
}

/** A recording's state as the list says it: what it is, its tone, and why. */
export function recordingState(r: Pick<Recording, "state" | "end" | "msg" | "size" | "lost" | "cleanedAt">): {
  label: string
  tone: Tone
  detail: string | null
} {
  const lost = r.lost > 0 ? `${formatBytes(r.lost)} lost: core's store did not take them` : null
  const said = (...parts: (string | null | undefined)[]) => parts.filter((p) => p).join("; ") || null
  if (r.state === RECORDING) return { label: "recording", tone: "good", detail: lost }
  if (r.state === FAILED) return { label: "did not open", tone: "bad", detail: r.msg ?? null }
  if (r.cleanedAt) return { label: "cleaned up", tone: "muted", detail: `a retention cleanup deleted its files ${formatDateTime(r.cleanedAt)}` }
  if (r.size === 0) return { label: "nothing recorded", tone: "muted", detail: said(r.msg, lost) }
  switch (r.end) {
    case "closed":
      return { label: "closed", tone: "muted", detail: lost }
    case "desktop":
      return { label: "ended by the desktop", tone: "muted", detail: said(r.msg, lost) }
    case "process":
      return { label: "process ended", tone: "muted", detail: said(r.msg, lost) }
    case "task_ended":
      return { label: "task ended", tone: "muted", detail: lost }
    case "cut":
      return { label: "cut", tone: "muted", detail: lost }
    case "reset":
      return { label: "lost by the minion", tone: "pending", detail: lost }
    case "core_stopped":
      return { label: "core stopped", tone: "pending", detail: said("its last seconds are lost", lost) }
  }
  return { label: "saved", tone: "muted", detail: lost }
}

/** A time in a recording, m:ss, h:mm:ss from an hour. */
export function formatClock(ms: number): string {
  const total = Math.max(0, Math.floor(ms / 1000))
  const h = Math.floor(total / 3600)
  const m = Math.floor((total % 3600) / 60)
  const s = String(total % 60).padStart(2, "0")
  return h > 0 ? `${h}:${String(m).padStart(2, "0")}:${s}` : `${m}:${s}`
}

/** The name a recording's file is saved as, core's; a terminal's transcript (ext "txt") beside it; a media stream's
 * MP4 (.m4a for sound alone). */
export function recordingFileName(r: Pick<Recording, "front" | "format" | "taskId" | "number"> & Partial<Pick<Recording, "tracks">>, ext?: string): string {
  if (isTerminalRecording(r)) return `terminal-${r.taskId.slice(0, 8)}-${r.number}.${ext ?? "cast"}`
  if (isMediaRecording(r)) {
    const sound = r.tracks !== undefined && isSoundOnly({ format: r.format, tracks: r.tracks })
    return `stream-${r.taskId.slice(0, 8)}-${r.number}.${ext ?? (sound ? "m4a" : "mp4")}`
  }
  return `desktop-${r.front}-${r.taskId.slice(0, 8)}-${r.number}.${ext ?? "guac"}`
}

/** Who a recording's session was: its operator, else its client (a raw terminal's address). */
export function openedBy(r: Pick<Recording, "username" | "client">): string {
  return r.username || r.client
}

/** A key event of a recording, as its player reads them. */
export interface KeyEventLike {
  definition: { keysym: number; name: string; value?: string }
  pressed: boolean
  /** Milliseconds from the recording's start. */
  timestamp: number
}

/** A line of what was typed: where it began, and its text. */
export interface TypedLine {
  at: number
  text: string
}

// The modifiers, by keysym: what a key pressed with one of them names.
const MODIFIERS: Record<number, string> = {
  0xffe1: "Shift",
  0xffe2: "Shift",
  0xffe3: "Ctrl",
  0xffe4: "Ctrl",
  0xffe7: "Meta",
  0xffe8: "Meta",
  0xffe9: "Alt",
  0xffea: "Alt",
  0xfe03: "AltGr",
  0xffeb: "Super",
  0xffec: "Super",
}
const ORDER = ["Ctrl", "Alt", "Super", "Meta", "Shift"]

/**
 * What was typed in a recording, line by line: each key pressed, its
 * character, or its name in brackets (<Backspace>, <Tab>, <Left>), or with
 * the modifiers held (<Ctrl+C>: Shift alone types its own characters,
 * AltGr too). A line ends at Enter, or where typing paused for gap ms.
 */
export function typedLines(events: readonly KeyEventLike[], gap = 2000): TypedLine[] {
  const lines: TypedLine[] = []
  const held = new Map<number, string>()
  let line: TypedLine | null = null
  let last = -Infinity
  const end = () => {
    if (line && line.text !== "") lines.push(line)
    line = null
  }
  for (const e of events) {
    const keysym = e.definition.keysym
    const modifier = MODIFIERS[keysym]
    if (modifier) {
      if (e.pressed) held.set(keysym, modifier)
      else held.delete(keysym)
      continue
    }
    if (!e.pressed) continue
    if (e.timestamp - last > gap) end()
    last = e.timestamp
    const mods = ORDER.filter((m) => [...held.values()].includes(m))
    const chord = mods.some((m) => m !== "Shift")
    const value = e.definition.value
    let text: string
    if (chord) {
      const name = e.definition.name.length === 1 ? e.definition.name.toUpperCase() : e.definition.name
      text = `<${[...mods, name].join("+")}>`
    } else if (value !== undefined) {
      text = value
    } else {
      text = `<${e.definition.name}>`
    }
    line ??= { at: e.timestamp, text: "" }
    if (text === "\n") {
      line.text += "⏎"
      end()
      continue
    }
    line.text += text
  }
  end()
  return lines
}

/** The line playing at position: the last begun by then; -1 for none. */
export function lineAt(lines: readonly TypedLine[], position: number): number {
  let lo = 0
  let hi = lines.length - 1
  let found = -1
  while (lo <= hi) {
    const mid = (lo + hi) >> 1
    if (lines[mid].at <= position) {
      found = mid
      lo = mid + 1
    } else {
      hi = mid - 1
    }
  }
  return found
}

/** A desktop setting as the settings form has it. */
export interface SettingField {
  key: string
  label: string
  default?: unknown
  options?: readonly { value: string; label?: string | null }[] | null
}

/**
 * The settings a recording's desktop opened with that are not their
 * defaults, as its front's form says them ("Quality: Best", "View only"):
 * in the form's order, keys it does not know last, as they were sent.
 */
export function settingsSummary(fields: readonly SettingField[], settings: unknown): string[] {
  if (!settings || typeof settings !== "object" || Array.isArray(settings)) return []
  const values = settings as Record<string, unknown>
  const out: string[] = []
  const known = new Set<string>()
  for (const f of fields) {
    known.add(f.key)
    if (!(f.key in values)) continue
    const v = values[f.key]
    if (v === null || v === "" || v === f.default) continue
    if (v === true) {
      out.push(f.label)
    } else if (v === false) {
      out.push(`${f.label}: off`)
    } else {
      const option = f.options?.find((o) => o.value === v)
      out.push(`${f.label}: ${option?.label || String(v)}`)
    }
  }
  for (const [k, v] of Object.entries(values)) {
    if (!known.has(k) && v !== null && v !== "") out.push(`${k}: ${String(v)}`)
  }
  return out
}
