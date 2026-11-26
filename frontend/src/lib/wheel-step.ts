// The wheel over a number field steps its number (hooks/use-wheel-step.ts,
// on by default in components/ui/input.tsx): up adds a step, down takes one
// off, Shift ten. What can be worked out without a page is here.

/** How many pixels one notch of a mouse wheel is taken to be: what a trackpad's small deltas add up to before they make a step. */
export const WHEEL_NOTCH_PX = 50

/** A gap in wheel events longer than this starts a new gesture. */
export const WHEEL_GESTURE_GAP_MS = 250

export interface StepOptions {
  /** 1 when unset, or not a number above 0 ("any"). */
  step?: number
  min?: number
  max?: number
  /** Whole numbers only (a numeric text field): rounded, and 0 at least unless min says otherwise. */
  integer?: boolean
  /** What an empty field shows: a number there is where a step from empty starts. */
  placeholder?: string
}

/**
 * The text a number field holds after steps steps (signed: up is positive),
 * or null when it does not change: not a number, or at a bound already. An
 * empty field starts from the number its placeholder shows (the default
 * it would take), else from 0, kept within the bounds.
 */
export function stepNumberText(text: string, steps: number, opts: StepOptions = {}): string | null {
  if (steps === 0) return null
  const step = opts.step !== undefined && Number.isFinite(opts.step) && opts.step > 0 ? opts.step : 1
  const min = opts.min ?? (opts.integer ? 0 : undefined)
  const max = opts.max
  const clamp = (n: number) => Math.min(max ?? Infinity, Math.max(min ?? -Infinity, n))
  const trimmed = text.trim()
  let from: number
  if (trimmed === "") {
    const shown = opts.placeholder?.trim() ?? ""
    from = shown !== "" && Number.isFinite(Number(shown)) ? Number(shown) : 0
  } else {
    from = Number(trimmed)
    if (!Number.isFinite(from)) return null
  }
  const decimals = Math.max(decimalsOf(step), trimmed === "" ? 0 : decimalsOf(from))
  let next = clamp(Number((from + steps * step).toFixed(decimals)))
  if (opts.integer) next = clamp(Math.round(next))
  const out = String(next)
  return out === trimmed ? null : out
}

function decimalsOf(n: number): number {
  const s = String(n)
  if (s.includes("e-")) return Number(s.split("e-")[1])
  const dot = s.indexOf(".")
  return dot === -1 ? 0 : s.length - dot - 1
}

/** A wheel event's movement in pixels, up negative: the vertical one, or the horizontal one Shift turns it into on some systems. */
export function wheelPixels(e: { deltaX: number; deltaY: number; deltaMode: number }): number {
  const delta = e.deltaY !== 0 ? e.deltaY : e.deltaX
  // DOM_DELTA_LINE (Firefox's mouse wheel) and DOM_DELTA_PAGE.
  if (e.deltaMode === 1) return delta * 16
  if (e.deltaMode === 2) return delta * 400
  return delta
}

/**
 * The steps a gesture's wheel events make: a notch's worth or more (a mouse
 * wheel), or any movement counted in lines or pages (discrete: Firefox's
 * mouse wheel, 3 lines a notch), is a step at once; smaller movements in
 * pixels (a trackpad's) add up to one. Up is a positive step.
 */
export class WheelAccumulator {
  private sum = 0

  add(px: number, discrete = false): number {
    if (px === 0) return 0
    if (discrete || Math.abs(px) >= WHEEL_NOTCH_PX) {
      this.sum = 0
      return px < 0 ? 1 : -1
    }
    this.sum += px
    if (Math.abs(this.sum) < WHEEL_NOTCH_PX) return 0
    const step = this.sum < 0 ? 1 : -1
    this.sum = 0
    return step
  }

  reset() {
    this.sum = 0
  }
}

/**
 * Which field a wheel gesture belongs to: what was under the pointer at its
 * first event (a field that steps, or nothing: the page). A page scroll that
 * passes over a field keeps scrolling the page; a gesture begun over a field
 * steps it. A gap of more than gapMs starts a new gesture.
 */
export class WheelLatch<T> {
  private at = -Infinity
  private owner: T | null = null
  private gesture = 0
  private readonly gapMs: number

  constructor(gapMs = WHEEL_GESTURE_GAP_MS) {
    this.gapMs = gapMs
  }

  /** A wheel event at now (ms) over over: the gesture it is in, and whose it is. */
  note(now: number, over: T | null): { owner: T | null; gesture: number } {
    if (now - this.at > this.gapMs) {
      this.owner = over
      this.gesture += 1
    }
    this.at = now
    return { owner: this.owner, gesture: this.gesture }
  }

  /** The gesture going on, as the last event left it. */
  current(): { owner: T | null; gesture: number } {
    return { owner: this.owner, gesture: this.gesture }
  }
}
