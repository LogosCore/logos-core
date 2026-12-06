// A media stream's recording's audio map (docs: media_stream, The
// recording), as core serves it (GET /recordings/:id/audio-map, made by
// its encoder): the whole of its sound at once, for its player to go
// through it. Peaks (a lowest, highest pair each 20 ms), a coarse
// spectrogram (cells as the Live tab's picture keeps them: audio-scope.ts),
// and the parts louder than its noise, which the player marks and goes
// from one to the next of.

/** A part louder than the recording's noise there: its start and end (s), its peak and level (dBFS), and how much
 * louder than the noise around it it is (dB). */
export interface LoudPart {
  start: number
  end: number
  peakDb: number
  levelDb: number
  overDb: number
}

export interface AudioMap {
  duration: number
  /** Peaks as wavesurfer takes them: lowest, highest, each -1..1, perS pairs a second. */
  peaks: Float32Array
  peaksPerS: number
  /** The spectrogram's cells, a column after another, each its bands lowest first. */
  spec: Uint8Array
  colsPerS: number
  bands: number
  minHz: number
  maxHz: number
  noiseDb: number
  parts: LoudPart[]
  /** More parts were found than the map lists (the loudest kept). */
  cut: boolean
}

interface Wire {
  version: number
  duration_ms: number
  peaks: { per_s: number; data: string }
  spectrogram: { cols_per_s: number; bands: number; min_hz: number; max_hz: number; data: string }
  noise_db: number
  /** start, end (ms), peak, level (dBFS), over its noise (dB; a map without it: over the recording's). */
  segments: [number, number, number, number, number?][]
  cut?: boolean
}

function bytesOf(b64: string): Uint8Array {
  const s = atob(b64)
  const out = new Uint8Array(s.length)
  for (let i = 0; i < s.length; i++) out[i] = s.charCodeAt(i)
  return out
}

/** The map from core's JSON; an error when it is not one this version reads. */
export function readAudioMap(json: unknown): AudioMap {
  const w = json as Wire
  if (!w || w.version !== 1 || !w.peaks || !w.spectrogram || !Array.isArray(w.segments)) throw new Error("not an audio map this version reads")
  const raw = bytesOf(w.peaks.data)
  const peaks = new Float32Array(raw.length)
  for (let i = 0; i < raw.length; i++) peaks[i] = ((raw[i] << 24) >> 24) / 127
  return {
    duration: w.duration_ms / 1000,
    peaks,
    peaksPerS: w.peaks.per_s,
    spec: bytesOf(w.spectrogram.data),
    colsPerS: w.spectrogram.cols_per_s,
    bands: w.spectrogram.bands,
    minHz: w.spectrogram.min_hz,
    maxHz: w.spectrogram.max_hz,
    noiseDb: w.noise_db,
    parts: w.segments.map(([s, e, p, l, o]) => ({ start: s / 1000, end: e / 1000, peakDb: p, levelDb: l, overDb: o ?? l - w.noise_db })),
    cut: w.cut === true,
  }
}

/** The part t (s) is in: its index, else -1. */
export function partAt(parts: LoudPart[], t: number): number {
  let lo = 0
  let hi = parts.length - 1
  while (lo <= hi) {
    const mid = (lo + hi) >> 1
    if (parts[mid].end <= t) lo = mid + 1
    else if (parts[mid].start > t) hi = mid - 1
    else return mid
  }
  return -1
}

/** The first part starting after t: its index, else -1. */
export function nextPart(parts: LoudPart[], t: number): number {
  return parts.findIndex((p) => p.start > t + 0.05)
}

/** The part before the one t is in, or the one t is in when it began over a second ago: its index, else -1. */
export function previousPart(parts: LoudPart[], t: number): number {
  for (let i = parts.length - 1; i >= 0; i--) if (parts[i].start < t - 1) return i
  return -1
}

/** Skipping quiet: where to go from t, playing (the next part's start, when t is in none and that is over a second
 * on); null to go on. */
export function skipQuiet(parts: LoudPart[], t: number): number | null {
  if (partAt(parts, t) >= 0) return null
  const next = nextPart(parts, t)
  if (next < 0 || parts[next].start - t < 1) return null
  return parts[next].start
}
