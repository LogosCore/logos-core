// The sound's pictures' colours (the Live tab's, a recording's player):
// monochrome, as the app is, from the surface to the text's colour, read
// from an element of the page, so either theme draws right.

export interface Theme {
  dark: boolean
  /** 256 RGB entries: a spectrogram cell's colour by its shade, the surface's to the text's. */
  ramp: Uint8ClampedArray
  peak: string
  rms: string
  axis: string
}

export function rgbOf(color: string): [number, number, number] {
  const c = document.createElement("canvas")
  c.width = c.height = 1
  const ctx = c.getContext("2d", { willReadFrequently: true })
  if (!ctx) return [0, 0, 0]
  ctx.fillStyle = color
  ctx.fillRect(0, 0, 1, 1)
  const [r, g, b] = ctx.getImageData(0, 0, 1, 1).data
  return [r, g, b]
}

/** The theme as it is now, read from el: its surface (the canvases' background) and its text's colour. */
export function readTheme(el: HTMLElement): Theme {
  const dark = document.documentElement.classList.contains("dark")
  const style = getComputedStyle(el)
  const bg = rgbOf(style.backgroundColor)
  const fg = rgbOf(style.color)
  const mix = (t: number) => bg.map((b, k) => Math.round(b + (fg[k] - b) * t))
  const ramp = new Uint8ClampedArray(256 * 3)
  for (let v = 0; v < 256; v++) ramp.set(mix(v / 255), v * 3)
  const css = (t: number) => `rgb(${mix(t).join(" ")})`
  return { dark, ramp, peak: css(0.3), rms: css(0.75), axis: style.borderColor || css(0.15) }
}


/** A canvas sized to its box in device pixels: whether it changed. */
export function fit(c: HTMLCanvasElement): boolean {
  const dpr = window.devicePixelRatio || 1
  const w = Math.max(1, Math.round(c.clientWidth * dpr))
  const h = Math.max(1, Math.round(c.clientHeight * dpr))
  if (c.width === w && c.height === h) return false
  c.width = w
  c.height = h
  return true
}

/** A shade between el's surface (0) and its text (1), as CSS: alpha its opacity. */
export function shade(el: HTMLElement, t: number, alpha = 1): string {
  const style = getComputedStyle(el)
  const bg = rgbOf(style.backgroundColor)
  const fg = rgbOf(style.color)
  const [r, g, b] = bg.map((v, k) => Math.round(v + (fg[k] - v) * t))
  return alpha < 1 ? `rgb(${r} ${g} ${b} / ${alpha})` : `rgb(${r} ${g} ${b})`
}

