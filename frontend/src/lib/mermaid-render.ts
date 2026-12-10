import { loadMermaid } from "@/lib/mermaid-load"

export type MermaidResult = { svg: string } | { error: string }

/**
 * Renders a Mermaid diagram to SVG markup, or says why it cannot.
 *
 * One render at a time, in order: Mermaid's configuration is global, and the
 * theme is set by initialize() right before each render, so two blocks
 * rendering at once in different themes (a theme switch mid-way) would
 * otherwise take each other's colours.
 *
 * `securityLevel: "strict"` because any member of an operation can write a
 * page: Mermaid sanitizes labels, drops click handlers and scripts, and a
 * diagram's own `%%{init}%%` cannot lift it (securityLevel is one of
 * Mermaid's `secure` keys).
 */
export function renderMermaid(text: string, opts: { dark: boolean }): Promise<MermaidResult> {
  const release = holdMermaidSettled()
  const run = queue.then(() => renderNow(text, opts))
  queue = run.catch(() => undefined)
  void run.finally(release)
  return run
}

/** Resolves when no diagram is waiting to render (now, or once the last
 * held one is drawn). The PDF export waits on this before printing. */
export function mermaidSettled(): Promise<void> {
  if (pending === 0) return Promise.resolve()
  return new Promise((resolve) => waiters.push(resolve))
}

/** Counts a diagram that is about to render but has not asked yet (a block
 * waiting out its typing debounce, or one just mounted), so mermaidSettled
 * does not resolve in that gap. Returns the release; calling it twice is
 * harmless. */
export function holdMermaidSettled(): () => void {
  pending++
  let released = false
  return () => {
    if (released) return
    released = true
    pending--
    if (pending > 0) return
    const done = waiters
    waiters = []
    done.forEach((resolve) => resolve())
  }
}

let queue: Promise<unknown> = Promise.resolve()
let pending = 0
let waiters: Array<() => void> = []
let seq = 0

async function renderNow(text: string, { dark }: { dark: boolean }): Promise<MermaidResult> {
  const id = `wiki-mermaid-${++seq}`
  try {
    const mermaid = await loadMermaid()
    mermaid.initialize({
      startOnLoad: false,
      securityLevel: "strict",
      theme: dark ? "dark" : "default",
      // Labels are measured in this font while laying out, so it has to be the
      // one the page draws them in.
      fontFamily: getComputedStyle(document.body).fontFamily || undefined,
    })
    // parse first: on bad syntax render() can draw Mermaid's "Syntax error"
    // picture instead of throwing.
    await mermaid.parse(text)
    const { svg } = await mermaid.render(id, text)
    return { svg }
  } catch (e) {
    return { error: errorText(e) }
  } finally {
    // render() works in a scratch element under <body>; a failure can leave
    // it behind.
    document.getElementById(id)?.remove()
    document.getElementById(`d${id}`)?.remove()
  }
}

function errorText(e: unknown): string {
  if (e instanceof Error && e.message) return e.message
  if (typeof e === "string" && e) return e
  return "Mermaid could not draw this diagram."
}
