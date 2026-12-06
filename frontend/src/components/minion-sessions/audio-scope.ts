// An audio track's picture in a media stream's Live tab: the last
// SCOPE_SECONDS of its sound, kept as it comes, whether or not it plays.
// A waveform (each 5 ms bin's lowest and highest sample and its mean
// square), a spectrogram (a column each 5 ms, of the last 25 ms or so: each
// of SPEC_ROWS bands, log-spaced from SPEC_MIN_HZ to the top the rate
// allows, its loudest bin, or between two bins for a band narrower than
// one), and the level now: fine enough that the view draws a column a
// screen pixel and stretches nothing. Time is the stream's (its frames' ts): a gap in it (frames
// the minion or core dropped, a link that stalled) is kept as a gap, drawn
// as nothing. Levels are drawn in dB from the track's noise (its centre
// line), so hiss stays a thin line however loud the input is; the
// spectrogram's colours span what it holds (its noise the surface).

export const SCOPE_SECONDS = 10
/** What a scope keeps, s: a second more than it shows, so a picture drawn a little behind the newest sound (to scroll
 * smoothly) is whole at its left edge too. */
export const KEEP_SECONDS = SCOPE_SECONDS + 1
export const WAVE_BINS_PER_S = 200
export const SPEC_COLS_PER_S = 200
export const SPEC_ROWS = 160
export const SPEC_MIN_HZ = 60
/** The spectrogram's analysis window, s: short, so a sound's start and end stay sharp. */
const SPEC_WINDOW_S = 0.025
/** What a spectrogram cell keeps, dBFS: 1..255 from this to 0 dB, 0 for nothing (below it, or a gap). */
export const SPEC_STORE_DB = -120
/** The spectrogram's shown range, set by what it holds: its floor the quietest SPEC_FLOOR_SHARE of its
 * cells (the host's noise, which then fades into the surface), its top the loudest's, SPEC_MIN_RANGE_DB
 * above the floor at least (so a quiet room's noise is not stretched into a picture). */
export const SPEC_FLOOR_SHARE = 0.15
export const SPEC_TOP_SHARE = 0.995
export const SPEC_MIN_RANGE_DB = 40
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
const SPEC_COLS = KEEP_SECONDS * SPEC_COLS_PER_S
/** A waveform bin's length, ms. */
export const WAVE_BIN_MS = 1000 / WAVE_BINS_PER_S

/** dB of an amplitude (or, with power, of a power) relative to full scale; -Infinity for 0. */
export function toDb(v: number, power = false): number {
  if (v <= 0) return -Infinity
  return (power ? 10 : 20) * Math.log10(v)
}

/** An FFT of n points (a power of two): its tables, made once. */
class FFT {
  readonly n: number
  private readonly rev: Uint32Array
  private readonly cos: Float32Array
  private readonly sin: Float32Array
  readonly window: Float32Array

  constructor(n: number) {
    this.n = n
    this.rev = new Uint32Array(n)
    const bits = Math.log2(n)
    for (let i = 0; i < n; i++) {
      let r = 0
      for (let b = 0; b < bits; b++) r |= ((i >> b) & 1) << (bits - 1 - b)
      this.rev[i] = r
    }
    this.cos = new Float32Array(n / 2)
    this.sin = new Float32Array(n / 2)
    for (let i = 0; i < n / 2; i++) {
      this.cos[i] = Math.cos((2 * Math.PI * i) / n)
      this.sin[i] = -Math.sin((2 * Math.PI * i) / n)
    }
    // Hann.
    this.window = new Float32Array(n)
    for (let i = 0; i < n; i++) this.window[i] = 0.5 - 0.5 * Math.cos((2 * Math.PI * i) / n)
  }

  /** Transforms re and im in place. */
  run(re: Float32Array, im: Float32Array) {
    const n = this.n
    for (let i = 0; i < n; i++) {
      const j = this.rev[i]
      if (j > i) {
        const tr = re[i]
        re[i] = re[j]
        re[j] = tr
        const ti = im[i]
        im[i] = im[j]
        im[j] = ti
      }
    }
    for (let size = 2; size <= n; size *= 2) {
      const half = size / 2
      const step = n / size
      for (let start = 0; start < n; start += size) {
        for (let k = 0; k < half; k++) {
          const wr = this.cos[k * step]
          const wi = this.sin[k * step]
          const a = start + k
          const b = a + half
          const xr = re[b] * wr - im[b] * wi
          const xi = re[b] * wi + im[b] * wr
          re[b] = re[a] - xr
          im[b] = im[a] - xi
          re[a] += xr
          im[a] += xi
        }
      }
    }
  }
}

/** The smallest power of two at least n. */
function pow2(n: number): number {
  let p = 1
  while (p < n) p *= 2
  return p
}

export interface Level {
  /** dBFS: -Infinity for nothing, or no sound yet. */
  rmsDb: number
  peakDb: number
}

export class AudioScope {
  readonly rate: number
  /** The spectrogram's top, Hz: the rate's half, 20 kHz at most. */
  readonly topHz: number
  /** Waveform bins, oldest at wHead once full: NaN for a gap or none yet. */
  readonly wMin = new Float32Array(WAVE_BINS).fill(NaN)
  readonly wMax = new Float32Array(WAVE_BINS).fill(NaN)
  readonly wMs = new Float32Array(WAVE_BINS).fill(NaN)
  wHead = 0
  /** Spectrogram columns (SPEC_ROWS each, lowest band first), 0..255; oldest at sHead. */
  readonly spec = new Uint8Array(SPEC_COLS * SPEC_ROWS)
  sHead = 0
  /** Moves on each push: a picture drawn at another needs drawing again. */
  version = 0
  /** The stream's time, ms, at the end of the newest waveform bin and of the newest spectrogram column: where a
   * picture puts them; null before any. */
  waveEndMs: number | null = null
  specEndMs: number | null = null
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
  private readonly fft: FFT
  private readonly ring: Float32Array
  private ringAt = 0
  private sinceHop = 0
  private readonly re: Float32Array
  private readonly im: Float32Array
  /** Each row's FFT bins, [first, last]: a band of a bin or more takes its loudest; one narrower (low) reads between
   * the two bins about its centre, at mix (the upper's share). */
  private readonly bands: Uint32Array
  private readonly mix: Float32Array
  /** Each channel's samples at full scale in a row so far. */
  private runs: number[] = []

  constructor(rate: number) {
    this.rate = rate
    this.topHz = Math.min(rate / 2, 20000)
    this.fft = new FFT(pow2(Math.round(rate * SPEC_WINDOW_S)))
    const n = this.fft.n
    this.ring = new Float32Array(n)
    this.re = new Float32Array(n)
    this.im = new Float32Array(n)
    this.bands = new Uint32Array(SPEC_ROWS * 2)
    this.mix = new Float32Array(SPEC_ROWS).fill(-1)
    const binHz = rate / n
    for (let r = 0; r < SPEC_ROWS; r++) {
      const lo = bandHz(r, this.topHz)
      const hi = bandHz(r + 1, this.topHz)
      if (hi - lo < binHz) {
        const at = Math.min(n / 2 - 1, Math.max(0, (lo + hi) / 2 / binHz))
        this.bands[r * 2] = Math.floor(at)
        this.bands[r * 2 + 1] = Math.floor(at) + 1
        this.mix[r] = at - Math.floor(at)
        continue
      }
      const first = Math.min(n / 2, Math.max(1, Math.round(lo / binHz)))
      const last = Math.min(n / 2, Math.max(first, Math.round(hi / binHz) - 1))
      this.bands[r * 2] = first
      this.bands[r * 2 + 1] = last
    }
  }

  /** Takes a frame's samples (a channel each, -1..1) at its stream time, ms. spanMs: the stream's time they cover,
   * when it is not their count at the scope's rate (a player reading faster than it plays: its time stretched, its
   * pitch kept), so its bins and columns cover their own time. */
  push(channels: Float32Array[], ts: number, spanMs?: number) {
    const len = channels[0]?.length ?? 0
    if (len === 0) return
    if (this.clockMs === null) this.clockMs = ts
    else if (ts - this.clockMs >= GAP_MS) {
      this.gap(ts - this.clockMs)
      this.clockMs = this.waveEndMs = this.specEndMs = ts
    }
    const start = this.clockMs
    const span = spanMs !== undefined && spanMs > 0 ? spanMs : (len * 1000) / this.rate
    const perSample = span / len
    // Samples a bin, and a column, of the stream's time.
    const binSize = Math.max(1, Math.round(WAVE_BIN_MS / perSample))
    const hop = Math.max(1, Math.round(1000 / SPEC_COLS_PER_S / perSample))
    const nch = channels.length
    for (let i = 0; i < len; i++) {
      let mix = 0
      for (let c = 0; c < nch; c++) {
        const v = channels[c][i]
        mix += v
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
      this.ring[this.ringAt] = mix / nch
      this.ringAt = (this.ringAt + 1) % this.ring.length
      if (++this.sinceHop >= hop) {
        this.sinceHop = 0
        this.column()
        this.specEndMs = start + (i + 1) * perSample
      }
    }
    this.clockMs += span
    this.version++
  }

  /** A gap of ms: bins and columns of nothing. */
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
    const cols = Math.round((span * SPEC_COLS_PER_S) / 1000)
    for (let i = 0; i < cols; i++) {
      this.spec.fill(0, this.sHead * SPEC_ROWS, (this.sHead + 1) * SPEC_ROWS)
      this.sHead = (this.sHead + 1) % SPEC_COLS
    }
    this.ring.fill(0)
    this.sinceHop = 0
  }

  /** A spectrogram column of the last FFT-size samples. */
  private column() {
    const n = this.fft.n
    const w = this.fft.window
    for (let i = 0; i < n; i++) {
      this.re[i] = this.ring[(this.ringAt + i) % n] * w[i]
      this.im[i] = 0
    }
    this.fft.run(this.re, this.im)
    // A full-scale sine's peak through a Hann window is n/4.
    const ref = (n / 4) ** 2
    const at = this.sHead * SPEC_ROWS
    for (let r = 0; r < SPEC_ROWS; r++) {
      let p = 0
      const a = this.bands[r * 2]
      const b = this.bands[r * 2 + 1]
      if (this.mix[r] >= 0) {
        const pa = this.re[a] * this.re[a] + this.im[a] * this.im[a]
        const pb = this.re[b] * this.re[b] + this.im[b] * this.im[b]
        p = pa + (pb - pa) * this.mix[r]
      } else {
        for (let k = a; k <= b; k++) {
          const q = this.re[k] * this.re[k] + this.im[k] * this.im[k]
          if (q > p) p = q
        }
      }
      this.spec[at + r] = dbByte(toDb(p / ref, true))
    }
    this.sHead = (this.sHead + 1) % SPEC_COLS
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

  /** The spectrogram cell agoS seconds before the newest column's end, frac up its height (0 the bottom): its band's low edge and level, dBFS. */
  specAt(agoS: number, frac: number): { hz: number; db: number } | null {
    const back = Math.floor(agoS * SPEC_COLS_PER_S)
    if (back < 0 || back >= SPEC_COLS) return null
    const row = Math.min(SPEC_ROWS - 1, Math.max(0, Math.floor(frac * SPEC_ROWS)))
    const col = (this.sHead - 1 - back + SPEC_COLS * 2) % SPEC_COLS
    const v = this.spec[col * SPEC_ROWS + row]
    return { hz: bandHz(row, this.topHz), db: cellDb(v) }
  }
}

/** Band r's low edge, Hz: log-spaced from SPEC_MIN_HZ to top. */
export function bandHz(r: number, top: number): number {
  return SPEC_MIN_HZ * (top / SPEC_MIN_HZ) ** (r / SPEC_ROWS)
}

/** Where a frequency sits up the spectrogram, 0 (SPEC_MIN_HZ) to 1 (top). */
export function hzFrac(hz: number, top: number): number {
  return Math.log(hz / SPEC_MIN_HZ) / Math.log(top / SPEC_MIN_HZ)
}

/** A level as a spectrogram cell: 0 below SPEC_STORE_DB, 255 at full scale. */
function dbByte(db: number): number {
  if (!(db > SPEC_STORE_DB)) return 0
  return Math.max(1, Math.min(255, Math.round((1 - db / SPEC_STORE_DB) * 255)))
}

/** A cell's level, dBFS: -Infinity for nothing. */
export function cellDb(v: number): number {
  return v === 0 ? -Infinity : SPEC_STORE_DB * (1 - v / 255)
}

/** The cell values the spectrogram's picture spans, from what spec holds (its gaps aside): floor and top, top above floor
 * by SPEC_MIN_RANGE_DB at least; null when it holds nothing. */
export function specRange(spec: Uint8Array): { floor: number; top: number } | null {
  const counts = new Uint32Array(256)
  let n = 0
  for (let i = 0; i < spec.length; i++) {
    if (spec[i]) {
      counts[spec[i]]++
      n++
    }
  }
  if (!n) return null
  const at = (share: number) => {
    const want = share * n
    let seen = 0
    for (let v = 1; v < 256; v++) {
      seen += counts[v]
      if (seen >= want) return v
    }
    return 255
  }
  const floor = at(SPEC_FLOOR_SHARE)
  const span = Math.round((SPEC_MIN_RANGE_DB / -SPEC_STORE_DB) * 255)
  return { floor, top: Math.max(at(SPEC_TOP_SHARE), floor + span) }
}

/** Where a cell sits between floor and top, 0 to 1: 0 for nothing. */
export function cellShade(v: number, floor: number, top: number): number {
  if (v === 0 || v <= floor) return 0
  return Math.min(1, (v - floor) / (top - floor))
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

/** A frequency as the axis says it: "300 Hz", "1 kHz", "2.5 kHz". */
export function hzText(hz: number): string {
  if (hz < 1000) return `${Math.round(hz)} Hz`
  const k = hz / 1000
  return `${k >= 10 ? Math.round(k) : Math.round(k * 10) / 10} kHz`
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
