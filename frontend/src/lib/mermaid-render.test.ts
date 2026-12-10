import { afterEach, beforeEach, describe, expect, it, vi } from "vitest"

// A stand-in for Mermaid: records the theme each render ran under, and lets
// a test hold a render open to see what queues behind it.
const calls: string[] = []
let gate: Promise<void> | null = null
const removed: string[] = []

const fakeMermaid = {
  theme: "",
  initialize(config: { theme: string; securityLevel: string }) {
    expect(config.securityLevel).toBe("strict")
    this.theme = config.theme
  },
  async parse(text: string) {
    if (text.includes("bad")) throw new Error("Parse error on line 1")
    return true
  },
  async render(id: string, text: string) {
    const theme = this.theme
    if (gate) await gate
    calls.push(`${text}:${theme}`)
    return { svg: `<svg id="${id}">${text}</svg>` }
  },
}

vi.mock("@/lib/mermaid-load", () => ({ loadMermaid: async () => fakeMermaid }))

const { renderMermaid, mermaidSettled, holdMermaidSettled } = await import("./mermaid-render")

beforeEach(() => {
  calls.length = 0
  removed.length = 0
  gate = null
  vi.stubGlobal("document", {
    body: {},
    getElementById: (id: string) => ({ remove: () => removed.push(id) }),
  })
  vi.stubGlobal("getComputedStyle", () => ({ fontFamily: "Geist" }))
})

afterEach(() => {
  vi.unstubAllGlobals()
})

describe("renderMermaid", () => {
  it("draws a diagram to SVG", async () => {
    const result = await renderMermaid("flowchart LR\n a --> b", { dark: false })
    expect(result).toEqual({ svg: expect.stringContaining("a --> b") })
  })

  it("returns Mermaid's message on bad syntax and clears its scratch elements", async () => {
    const result = await renderMermaid("bad", { dark: false })
    expect(result).toEqual({ error: "Parse error on line 1" })
    expect(removed.some((id) => id.startsWith("wiki-mermaid-"))).toBe(true)
    expect(removed.some((id) => id.startsWith("dwiki-mermaid-"))).toBe(true)
  })

  it("renders one at a time, so each keeps the theme it asked for", async () => {
    let open!: () => void
    gate = new Promise((resolve) => (open = resolve))
    const light = renderMermaid("one", { dark: false })
    const dark = renderMermaid("two", { dark: true })
    await Promise.resolve()
    open()
    await Promise.all([light, dark])
    expect(calls).toEqual(["one:default", "two:dark"])
  })

  it("keeps the queue going after a failure", async () => {
    await renderMermaid("bad", { dark: false })
    expect(await renderMermaid("good", { dark: false })).toEqual({ svg: expect.any(String) })
  })
})

describe("mermaidSettled", () => {
  it("resolves at once with nothing pending", async () => {
    await expect(mermaidSettled()).resolves.toBeUndefined()
  })

  it("waits for a hold and for renders in flight", async () => {
    const release = holdMermaidSettled()
    let open!: () => void
    gate = new Promise((resolve) => (open = resolve))
    const render = renderMermaid("x", { dark: false })

    let settled = false
    void mermaidSettled().then(() => (settled = true))
    release()
    release() // twice is harmless
    await Promise.resolve()
    expect(settled).toBe(false)

    open()
    await render
    await Promise.resolve()
    await Promise.resolve()
    expect(settled).toBe(true)
  })
})
