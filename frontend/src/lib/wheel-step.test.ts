import { describe, expect, it } from "vitest"
import { stepNumberText, WheelAccumulator, WheelLatch, wheelPixels, WHEEL_NOTCH_PX } from "./wheel-step"

describe("stepNumberText", () => {
  it("adds and takes off steps, within the bounds", () => {
    expect(stepNumberText("3", 1)).toBe("4")
    expect(stepNumberText("3", -1)).toBe("2")
    expect(stepNumberText("3", 10)).toBe("13")
    expect(stepNumberText("9", 1, { max: 10 })).toBe("10")
    expect(stepNumberText("10", 1, { max: 10 })).toBeNull()
    expect(stepNumberText("2", -10, { min: 1 })).toBe("1")
    expect(stepNumberText("1", -1, { min: 1 })).toBeNull()
    expect(stepNumberText("-1", -1)).toBe("-2")
  })

  it("keeps a step's decimals, and the number's", () => {
    expect(stepNumberText("0.1", 1, { step: 0.2 })).toBe("0.3")
    expect(stepNumberText("2.5", 1)).toBe("3.5")
    expect(stepNumberText("1.25", -1, { step: 0.05 })).toBe("1.2")
    // "any", or nothing above 0: a step of 1.
    expect(stepNumberText("4", 1, { step: Number.NaN })).toBe("5")
    expect(stepNumberText("4", 1, { step: 0 })).toBe("5")
  })

  it("steps a whole number from 0 up, unless min says otherwise", () => {
    expect(stepNumberText("0", -1, { integer: true })).toBeNull()
    expect(stepNumberText("1.6", 1, { integer: true })).toBe("3")
    expect(stepNumberText("-3", -1, { integer: true, min: -5 })).toBe("-4")
  })

  it("starts an empty field from the number its placeholder shows, else 0", () => {
    expect(stepNumberText("", 1, { placeholder: "3" })).toBe("4")
    expect(stepNumberText("", -1, { placeholder: "3" })).toBe("2")
    expect(stepNumberText("", 1, { placeholder: "No end" })).toBe("1")
    expect(stepNumberText("", 1, { min: 5 })).toBe("5")
    expect(stepNumberText("", -1, { integer: true })).toBe("0")
  })

  it("leaves what is not a number", () => {
    expect(stepNumberText("abc", 1)).toBeNull()
    expect(stepNumberText("12", 0)).toBeNull()
  })
})

describe("wheel gestures", () => {
  it("takes a notch as a step and adds up a trackpad's small movements", () => {
    const acc = new WheelAccumulator()
    expect(acc.add(-100)).toBe(1)
    expect(acc.add(120)).toBe(-1)
    expect(acc.add(-10)).toBe(0)
    expect(acc.add(-WHEEL_NOTCH_PX + 15)).toBe(0)
    expect(acc.add(-10)).toBe(1)
    acc.add(20)
    acc.reset()
    expect(acc.add(40)).toBe(0)
    // Counted in lines (a notch of Firefox's mouse wheel): a step each.
    expect(acc.add(-48, true)).toBe(1)
    expect(acc.add(16, true)).toBe(-1)
    expect(acc.add(0)).toBe(0)
  })

  it("reads lines and pages as pixels, and a sideways wheel when there is no vertical one", () => {
    expect(wheelPixels({ deltaX: 0, deltaY: -3, deltaMode: 1 })).toBe(-48)
    expect(wheelPixels({ deltaX: 0, deltaY: 1, deltaMode: 2 })).toBe(400)
    expect(wheelPixels({ deltaX: 100, deltaY: 0, deltaMode: 0 })).toBe(100)
  })

  it("gives a gesture to what was under the pointer at its start", () => {
    const latch = new WheelLatch<string>(250)
    // A page scroll passes over a field: still the page's.
    expect(latch.note(0, null).owner).toBeNull()
    expect(latch.note(100, "field").owner).toBeNull()
    expect(latch.note(300, "field").owner).toBeNull()
    // A pause, then a scroll over the field: the field's, a new gesture.
    const { owner, gesture } = latch.note(600, "field")
    expect(owner).toBe("field")
    expect(latch.note(700, null)).toEqual({ owner: "field", gesture })
    expect(latch.current()).toEqual({ owner: "field", gesture })
  })
})
