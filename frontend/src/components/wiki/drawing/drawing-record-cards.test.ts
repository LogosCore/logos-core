import { describe, expect, test } from "vitest"
import type { ExcalidrawElement } from "@excalidraw/excalidraw/element/types"

import { buildRefCard, parseRef, type CardRef, type Skeleton } from "./drawing-catalogue"
import {
  fitText,
  humanize,
  moveArrowEnds,
  recordAt,
  recordCards,
  refsInPaste,
  resizeTarget,
  boxMap,
  widenCard,
  type PartGeometry,
} from "./drawing-record-cards"

const MACHINE: CardRef = { kind: "machine", id: "0b6f3c2e-8a51-4c7e-9d0f-1a2b3c4d5e6f" }

/** A record card as the canvas holds it: the catalogue's parts, given ids
 * and the card's group, at (x, y). */
function card(ref: CardRef, x = 0, y = 0, group = `g-${ref.id}`): ExcalidrawElement[] {
  const { elements } = buildRefCard({ ref, title: "DC01", detail: "10.0.5.10", style: "clean" })
  return elements.map(
    (sk: Skeleton, i) =>
      ({
        ...sk,
        id: `${ref.id}-${i}`,
        x: sk.x + x,
        y: sk.y + y,
        width: (sk.width as number) ?? 10,
        height: (sk.height as number) ?? 10,
        groupIds: [group],
        isDeleted: false,
      }) as unknown as ExcalidrawElement,
  )
}

describe("a record card", () => {
  test("is a catalogue card that carries its record on every part, and no element link", () => {
    const { elements } = buildRefCard({ ref: MACHINE, title: "DC01", detail: "", style: "sketch" })
    const tags = elements.map((el) => (el.customData as { logos: { ref?: CardRef; shape: string } }).logos)
    expect(tags.every((t) => t.ref?.id === MACHINE.id && t.shape === "card:server")).toBe(true)
    // Excalidraw would draw a link's handle on the corner the badges use.
    expect(elements.some((el) => el.link)).toBe(false)
  })

  test("a ref read from a scene or a text is checked", () => {
    expect(parseRef("machine:abc")).toEqual({ kind: "machine", id: "abc" })
    expect(parseRef({ kind: "task", id: "x-1" })).toEqual({ kind: "task", id: "x-1" })
    expect(parseRef("vm:abc")).toBeNull()
    expect(parseRef("host:abc")).toBeNull()
    expect(parseRef({ kind: "machine", id: "a b" })).toBeNull()
    expect(parseRef({ kind: "machine", id: "../../x" })).toBeNull()
    expect(parseRef(null)).toBeNull()
  })
})

describe("recordCards", () => {
  test("finds each card with its title and detail", () => {
    const task: CardRef = { kind: "task", id: "t1" }
    const cards = recordCards([...card(MACHINE), ...card(task, 400)])
    expect(cards.map((c) => c.key)).toEqual([`machine:${MACHINE.id}`, "task:t1"])
    expect(cards[0].title?.text).toBe("DC01")
    expect(cards[0].detail?.text).toBe("10.0.5.10")
    expect(cards[0].partIds.length).toBeGreaterThan(4)
  })

  test("two cards for one record are two cards", () => {
    const cards = recordCards([...card(MACHINE, 0, 0, "a"), ...card(MACHINE, 400, 0, "b")])
    expect(cards).toHaveLength(2)
    expect(cards[1].title?.groupIds).toEqual(["b"])
  })

  test("a deleted card is not a card", () => {
    const deleted = card(MACHINE).map((el) => ({ ...el, isDeleted: true }) as ExcalidrawElement)
    expect(recordCards(deleted)).toEqual([])
  })
})

describe("recordAt", () => {
  const scene = [...card(MACHINE), ...card({ kind: "task", id: "t1" }, 400)]

  test("is the card under the point", () => {
    expect(recordAt(scene, { x: 100, y: 20 })).toEqual(MACHINE)
    expect(recordAt(scene, { x: 450, y: 20 })).toEqual({ kind: "task", id: "t1" })
    expect(recordAt(scene, { x: 350, y: 20 })).toBeNull()
  })

  test("looks through a shape drawn over the card", () => {
    const zone = { id: "zone", type: "rectangle", x: -50, y: -50, width: 1000, height: 400, groupIds: [], isDeleted: false } as unknown as ExcalidrawElement
    expect(recordAt([...scene, zone], { x: 100, y: 20 })).toEqual(MACHINE)
  })
})

describe("fitText", () => {
  const measure = (t: string) => t.length * 10

  test("leaves words that fit alone", () => {
    expect(fitText("DC01", 100, measure)).toBe("DC01")
  })

  test("cuts words that do not, with an ellipsis that fits", () => {
    const fitted = fitText("A very long hostname", 100, measure)
    expect(fitted.endsWith("…")).toBe(true)
    expect(measure(fitted)).toBeLessThanOrEqual(100)
    expect(fitted).toBe("A very lo…")
  })
})

test("humanize", () => {
  expect(humanize("IN_PROCESS")).toBe("In process")
  expect(humanize("API_KEY")).toBe("Api key")
})

describe("refsInPaste", () => {
  const origin = "https://logos.example"

  test("a copied chip", () => {
    const html = `<p>see <span data-wiki-machine="true" data-machine-id="${MACHINE.id}">DC01</span> and <span data-wiki-document="true" data-document-id="d1">x</span></p>`
    expect(refsInPaste(html, "see DC01 and x", origin)).toEqual([MACHINE, { kind: "document", id: "d1" }])
  })

  test("links to records in this app", () => {
    const text = `${origin}/tasks?task=t1\n/wiki/d1 ${origin}/findings?credential=c1&x=1 ${origin}/findings?machine=m1`
    expect(refsInPaste("", text, origin)).toEqual([
      { kind: "task", id: "t1" },
      { kind: "document", id: "d1" },
      { kind: "credential", id: "c1" },
      { kind: "machine", id: "m1" },
    ])
  })

  test("a sentence, another site, or a link to no record stays text", () => {
    expect(refsInPaste("", `see ${origin}/tasks?task=t1`, origin)).toEqual([])
    expect(refsInPaste("", "https://evil.example/tasks?task=t1", origin)).toEqual([])
    expect(refsInPaste("", `${origin}/tasks`, origin)).toEqual([])
    expect(refsInPaste("", "", origin)).toEqual([])
  })
})

describe("resizing a card", () => {
  // A 200×76 card at (100, 50): frame, a title, a badge on its corner.
  const before = new Map<string, PartGeometry>([
    ["frame", { x: 100, y: 50, width: 200, height: 76 }],
    ["title", { x: 174, y: 66, width: 80, height: 25, fontSize: 20 }],
    ["badge", { x: 279, y: 35, width: 34, height: 34 }],
  ])
  const frameBefore = { x: 100, y: 50, width: 200, height: 76 }
  const badges = new Set(["badge"])

  test("a scale from the right is a wider card of the same height and text size", () => {
    // Excalidraw scaled the group by 1.5 from its top-left corner.
    const target = resizeTarget(frameBefore, { x: 100, y: 50, width: 300, height: 114 }, 160)!
    expect(target).toEqual({ x: 100, width: 300 })
    const w = widenCard(before, "frame", frameBefore, target, badges)
    expect(w.frame).toEqual({ x: 100, y: 50, width: 300, height: 76 })
    expect(w.parts.get("title")).toEqual({ x: 174, y: 66, width: 80, height: 25, fontSize: 20 })
    // The badge rides the new corner.
    expect(w.parts.get("badge")?.x).toBe(379)
  })

  test("a scale from the left keeps the right edge", () => {
    const target = resizeTarget(frameBefore, { x: 0, y: 12, width: 300, height: 114 }, 160)!
    expect(target).toEqual({ x: 0, width: 300 })
    const w = widenCard(before, "frame", frameBefore, target, badges)
    expect(w.parts.get("title")?.x).toBe(74)
    expect(w.parts.get("badge")?.x).toBe(279)
  })

  test("no narrower than the minimum, and a resize that changed nothing is nothing", () => {
    expect(resizeTarget(frameBefore, { x: 100, y: 50, width: 50, height: 19 }, 160)?.width).toBe(160)
    expect(resizeTarget(frameBefore, frameBefore, 160)).toBeNull()
  })

  test("a point keeps its place on the box", () => {
    const map = boxMap({ x: 100, y: 50, width: 300, height: 114 }, { x: 100, y: 50, width: 300, height: 76 })
    // The middle of the right edge stays the middle of the right edge.
    expect(map({ x: 400, y: 107 })).toEqual({ x: 400, y: 88 })
    expect(map({ x: 100, y: 50 })).toEqual({ x: 100, y: 50 })
  })
})

describe("moveArrowEnds", () => {
  const map = (p: { x: number; y: number }) => ({ x: p.x + 100, y: p.y - 20 })

  test("a straight arrow's bound end moves, its other end stays", () => {
    const out = moveArrowEnds({ x: 0, y: 0, points: [[0, 0], [100, 50]] }, { start: false, end: true }, map)
    expect(out.points).toEqual([[0, 0], [200, 30]])
    expect([out.x, out.y, out.width, out.height]).toEqual([0, 0, 200, 30])
  })

  test("moving the start moves the arrow's origin", () => {
    const out = moveArrowEnds({ x: 10, y: 10, points: [[0, 0], [100, 0]] }, { start: true, end: false }, map)
    expect([out.x, out.y]).toEqual([110, -10])
    expect(out.points).toEqual([[0, 0], [0, 20]])
  })

  test("an elbow arrow keeps its right angles", () => {
    // Right, then down into the card's top.
    const out = moveArrowEnds(
      { x: 0, y: 0, points: [[0, 0], [100, 0], [100, 80]], elbowed: true },
      { start: false, end: true },
      map,
    )
    expect(out.points).toEqual([[0, 0], [200, 0], [200, 60]])
  })
})
