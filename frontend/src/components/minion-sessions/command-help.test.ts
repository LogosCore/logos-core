import { describe, expect, it } from "vitest"
import type { FieldDef } from "@/components/modules/management/field-values"
import { commandSearchText, paramFacts } from "./command-help"

const field = (f: Partial<FieldDef>): FieldDef => ({ key: "k", label: "K", type: "STRING", required: false, ...f }) as FieldDef

describe("help's view", () => {
  it("says a param's facts: its type, required or its default, its range, when it applies, More options", () => {
    expect(paramFacts(field({ type: "STRING", required: true }))).toEqual(["string", "required"])
    expect(paramFacts(field({ type: "INT", default: 75, min: 10, max: 95, advanced: true }))).toEqual(["int", "default 75", "10 to 95", "under More options"])
    expect(paramFacts(field({ type: "DURATION", default: "0s", when: { key: "front", values: ["forward", "socks"] } }))).toEqual([
      "duration",
      "default 0s",
      "only when front is forward or socks",
    ])
    expect(paramFacts(field({ type: "STRING", maxLength: 255, default: "" }))).toEqual(["string", "255 characters at most"])
  })

  it("finds a command by its params' keys, labels and values too", () => {
    const text = commandSearchText({
      id: "webcam",
      label: "Watch the webcam",
      description: "Streams what the camera sees",
      fields: [field({ key: "size", label: "Size", options: [{ value: "1280x720", label: "HD", description: null }] })],
    })
    for (const w of ["webcam", "watch", "camera", "size", "1280x720", "hd"]) expect(text).toContain(w)
  })
})
