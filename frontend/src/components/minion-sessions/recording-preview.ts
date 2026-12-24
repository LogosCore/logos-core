import { RECORDING, type Recording } from "./recording-values"

export const PREVIEW_ROTATE_MS = 1400

export type RecordingPreviewKind = "video" | "audio" | "recording" | "encoding" | "cleaned" | "raw" | "empty"

export interface AudioPreviewData {
  durationMs: number
  cols: number
  /** Perceptual dB amplitude bars above the noise floor, 0..255, length = cols. */
  peaks: Uint8Array
  noiseDb: number
  loudCount: number
  /** Sorted [startMs, endMs] spans of detected loud parts. */
  segments: [number, number][]
}

interface AudioPreviewWire {
  version: number
  duration_ms: number
  cols: number
  peaks: string
  noise_db: number
  loud_count: number
  segments: [number, number][]
}

function decodeBase64(b64: string): Uint8Array {
  const raw = atob(b64)
  const out = new Uint8Array(raw.length)
  for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i)
  return out
}

/** Parses core's GET /recordings/:id/audio-preview JSON payload (v1 or v2). */
export function readAudioPreview(json: unknown): AudioPreviewData {
  const w = json as AudioPreviewWire
  if (!w || (w.version !== 1 && w.version !== 2) || typeof w.peaks !== "string" || !Array.isArray(w.segments)) {
    throw new Error("not an audio preview this version reads")
  }
  return {
    durationMs: w.duration_ms,
    cols: w.cols,
    peaks: decodeBase64(w.peaks),
    noiseDb: w.noise_db,
    loudCount: w.loud_count ?? w.segments.length,
    segments: w.segments,
  }
}

/** Reports whether stream timestamp tMs falls within any sorted [startMs, endMs] loud segment. */
export function isLoudAt(segments: readonly [number, number][], tMs: number): boolean {
  let lo = 0
  let hi = segments.length - 1
  while (lo <= hi) {
    const mid = (lo + hi) >> 1
    const [start, end] = segments[mid]
    if (end < tMs) lo = mid + 1
    else if (start > tMs) hi = mid - 1
    else return true
  }
  return false
}

/** Infers how many 16:9 tiles a horizontal preview JPEG strip holds. */
export function frameCountOf(naturalWidth: number, naturalHeight: number): number {
  if (naturalWidth <= 0 || naturalHeight <= 0) return 1
  const tileWidth = (naturalHeight * 16) / 9
  return Math.max(1, Math.round(naturalWidth / tileWidth))
}

/** Picks which tile (0..frameCount-1) shows now: pointer scrub overrides timed rotation. */
export function activeFrameIndex(frameCount: number, tick: number, hoverFrac: number | null, seed = 0): number {
  if (frameCount <= 1) return 0
  if (hoverFrac !== null) {
    const clamped = Math.min(0.999999, Math.max(0, hoverFrac))
    return Math.floor(clamped * frameCount)
  }
  return Math.abs(tick + seed) % frameCount
}

/** Classifies which preview state a recording row shows. */
export function previewKindOf(r: {
  state: Recording["state"] | string
  size: number
  cleanedAt?: string | null
  format: string
  video?: string | null
  tracks: readonly { kind: string }[]
}): RecordingPreviewKind {
  if (r.cleanedAt != null) return "cleaned"
  if (r.state === RECORDING) return "recording"
  if (r.state === "FAILED" || r.size === 0) return "empty"
  if (r.video === "CONVERTING") return "encoding"
  if (r.video === "CONVERTED") {
    const soundOnly = r.format === "media" && r.tracks.length > 0 && !r.tracks.some((t) => t.kind === "video")
    return soundOnly ? "audio" : "video"
  }
  if (r.format === "media") return "encoding"
  return "raw"
}
