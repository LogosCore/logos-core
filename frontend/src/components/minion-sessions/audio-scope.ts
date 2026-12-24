// An audio track's picture in a media stream's Live tab: the last
// SCOPE_SECONDS of its sound, kept as it comes, whether or not it plays.
// Each 5 ms waveform bin keeps its lowest and highest sample and mean square.
// Time is the stream's (its frames' ts): a gap in it (frames the minion or
// core dropped, a link that stalled) is kept as a gap, drawn as nothing.
// Levels are drawn in dB from the track's noise, so hiss stays a thin line.

export const SCOPE_SECONDS = 10
/** What a scope keeps, s: a second more than it shows, so a picture drawn a little behind the newest sound (to scroll
 * smoothly) is whole at its left edge too. */
export const KEEP_SECONDS = SCOPE_SECONDS + 1
export const WAVE_BINS_PER_S = 200
/** The meter's floor, dBFS: its left end; and the waveform's lowest centre line (a track with no noise). */
export const WAVE_FLOOR_DB = -60
/** The waveform's centre line is the track's noise: the peak of its quietest WAVE_NOISE_SHARE of 10 ms bins, and
 * WAVE_NOISE_MARGIN_DB over it (the noise's own spread), between WAVE_FLOOR_DB and WAVE_TOP_FLOOR_DB (so sound
 * keeps 12 dB at least to show in). */
export const WAVE_NOISE_SHARE = 0.15
export const WAVE_NOISE_MARGIN_DB = 3
export const WAVE_TOP_FLOOR_DB = -12
/** Below this RMS over the last second, a track is silent (dBFS). */
export const SILENT_DB = -60
/** A sample this close to full scale is at it, and this many of them in a row in a channel clip. */
const CLIP_LEVEL = 0.999
const CLIP_RUN = 3
/** A jump in the stream's time this long or longer is a gap, in ms. */
const GAP_MS = 100

const WAVE_BINS = KEEP_SECONDS * WAVE_BINS_PER_S
/** A waveform bin's length, ms. */
export const WAVE_BIN_MS = 1000 / WAVE_BINS_PER_S

/** dB of an amplitude (or, with power, of a power) relative to full scale; -Infinity for 0. */
export function toDb(v: number, power = false): number {
  if (v <= 0) return -Infinity
  return (power ? 10 : 20) * Math.log10(v)
}

export interface Level {
  /** dBFS: -Infinity for nothing, or no sound yet. */
  rmsDb: number
  peakDb: number
}

export class AudioScope {
  readonly rate: number
  /** Waveform bins, oldest at wHead once full: NaN for a gap or none yet. */
  readonly wMin = new Float32Array(WAVE_BINS).fill(NaN)
  readonly wMax = new Float32Array(WAVE_BINS).fill(NaN)
  readonly wMs = new Float32Array(WAVE_BINS).fill(NaN)
  wHead = 0
  /** Moves on each push: a picture drawn at another needs drawing again. */
  version = 0
  /** The stream's time, ms, at the end of the newest waveform bin; null before any. */
  waveEndMs: number | null = null
  /** Moves each time the sound clips: CLIP_RUN samples in a row at full scale. */
  clips = 0

  private clockMs: number | null = null

  /** The stream's time at the end of the newest sample, ms: null before any. */
  get endMs(): number | null {
    return this.clockMs
  }
  private binN = 0
  private binMin = Infinity
  private binMax = -Infinity
  private binSq = 0
  /** Each channel's samples at full scale in a row so far. */
  private runs: number[] = []

  constructor(rate: number) {
    this.rate = rate
  }

  /** Takes a frame's samples (a channel each, -1..1) at its stream time, ms. spanMs: the stream's time they cover,
   * when it is not their count at the scope's rate (a player reading faster than it plays: its time stretched, its
   * pitch kept), so its bins cover their own time. */
  push(channels: Float32Array[], ts: number, spanMs?: number) {
    const len = channels[0]?.length ?? 0
    if (len === 0) return
    if (this.clockMs === null) this.clockMs = ts
    else if (ts - this.clockMs >= GAP_MS) {
      this.gap(ts - this.clockMs)
      this.clockMs = this.waveEndMs = ts
    }
    const start = this.clockMs
    const span = spanMs !== undefined && spanMs > 0 ? spanMs : (len * 1000) / this.rate
    const perSample = span / len
    const binSize = Math.max(1, Math.round(WAVE_BIN_MS / perSample))
    const nch = channels.length
    for (let i = 0; i < len; i++) {
      for (let c = 0; c < nch; c++) {
        const v = channels[c][i]
        if (v >= CLIP_LEVEL || v <= -CLIP_LEVEL) {
          this.runs[c] = (this.runs[c] ?? 0) + 1
          if (this.runs[c] === CLIP_RUN) this.clips++
        } else this.runs[c] = 0
        if (v < this.binMin) this.binMin = v
        if (v > this.binMax) this.binMax = v
        this.binSq += v * v
      }
      this.binN++
      if (this.binN >= binSize) {
        this.wMin[this.wHead] = this.binMin
        this.wMax[this.wHead] = this.binMax
        this.wMs[this.wHead] = this.binSq / (this.binN * nch)
        this.wHead = (this.wHead + 1) % WAVE_BINS
        this.waveEndMs = start + (i + 1) * perSample
        this.binN = 0
        this.binMin = Infinity
        this.binMax = -Infinity
        this.binSq = 0
      }
    }
    this.clockMs += span
    this.version++
  }

  /** A gap of ms: bins of nothing. */
  private gap(ms: number) {
    const span = Math.min(ms, KEEP_SECONDS * 1000)
    const bins = Math.round((span * WAVE_BINS_PER_S) / 1000)
    for (let i = 0; i < bins; i++) {
      this.wMin[this.wHead] = this.wMax[this.wHead] = this.wMs[this.wHead] = NaN
      this.wHead = (this.wHead + 1) % WAVE_BINS
    }
    this.binN = 0
    this.binMin = Infinity
    this.binMax = -Infinity
    this.binSq = 0
  }

  /** The level over ms of sound (gaps aside) up to at, the stream's ms: the newest sound's when at is not said; none
   * for a time after the newest or before what it keeps. */
  level(ms = 100, at?: number): Level {
    const bins = Math.max(1, Math.round((ms * WAVE_BINS_PER_S) / 1000))
    const skip = at === undefined || this.waveEndMs === null ? 0 : Math.round((this.waveEndMs - at) / WAVE_BIN_MS)
    let peak = 0
    let sq = 0
    let n = 0
    if (skip >= 0) {
      for (let i = 1; i <= bins && skip + i <= WAVE_BINS; i++) {
        const b = (this.wHead - skip - i + WAVE_BINS * 2) % WAVE_BINS
        if (Number.isNaN(this.wMs[b])) continue
        peak = Math.max(peak, -this.wMin[b], this.wMax[b])
        sq += this.wMs[b]
        n++
      }
    }
    return { rmsDb: n ? toDb(Math.sqrt(sq / n)) : -Infinity, peakDb: toDb(peak) }
  }

  /** The waveform bin agoS seconds before the newest bin's end: its peak in dBFS; null for a gap or none. */
  waveAt(agoS: number): number | null {
    const back = Math.floor(agoS * WAVE_BINS_PER_S)
    if (back < 0 || back >= WAVE_BINS) return null
    const b = (this.wHead - 1 - back + WAVE_BINS * 2) % WAVE_BINS
    if (Number.isNaN(this.wMax[b])) return null
    return toDb(Math.max(-this.wMin[b], this.wMax[b]))
  }

}

/** Where a level sits between floor (WAVE_FLOOR_DB unless said) and full scale, 0 to 1: the meter's, the waveform's. */
export function waveFrac(db: number, floor = WAVE_FLOOR_DB): number {
  if (!(db > floor)) return 0
  return Math.min(1, (db - floor) / -floor)
}

/** The waveform's floor for what s holds, dBFS: its noise (WAVE_NOISE_SHARE, WAVE_NOISE_MARGIN_DB), within
 * WAVE_FLOOR_DB..WAVE_TOP_FLOOR_DB; null when it holds nothing. */
export function waveFloor(s: AudioScope): number | null {
  const peaks: number[] = []
  for (let b = 0; b < s.wMax.length; b++) {
    if (!Number.isNaN(s.wMax[b])) peaks.push(Math.max(s.wMax[b], -s.wMin[b]))
  }
  if (!peaks.length) return null
  peaks.sort((a, b) => a - b)
  const noise = toDb(peaks[Math.floor(WAVE_NOISE_SHARE * (peaks.length - 1))]) + WAVE_NOISE_MARGIN_DB
  return Math.min(WAVE_TOP_FLOOR_DB, Math.max(WAVE_FLOOR_DB, noise))
}

/** A level as the meter says it: "-18 dB", "−∞" for nothing. */
export function dbText(db: number): string {
  if (!Number.isFinite(db)) return "−∞ dB"
  return `${Math.round(db) === 0 ? "0" : Math.round(db).toString().replace("-", "−")} dB`
}

/** How far behind the newest sound the picture runs, ms: the frames' jitter, so it scrolls at one pace. */
export const VIEW_LEAD_MS = 250
/** Further off than this from VIEW_LEAD_MS behind, the picture jumps there (a link's burst after a stall). */
export const VIEW_JUMP_MS = 1000
/** How much faster or slower than real time the picture may run, to keep VIEW_LEAD_MS behind: too little to see. */
export const VIEW_DRIFT = 0.05

/** The picture's clock: viewEnd moved on by dt ms of real time, at real time's pace give or take VIEW_DRIFT (to keep
 * VIEW_LEAD_MS behind end), never past end (it waits there, sound having stopped coming). */
export function nextViewEnd(viewEnd: number | null, end: number, dt: number): number {
  if (viewEnd === null || Math.abs(end - VIEW_LEAD_MS - viewEnd) > VIEW_JUMP_MS) return end - VIEW_LEAD_MS
  const pace = 1 + Math.max(-VIEW_DRIFT, Math.min(VIEW_DRIFT, (end - viewEnd - VIEW_LEAD_MS) / 2000))
  return Math.min(end, viewEnd + Math.min(dt, 100) * pace)
}
