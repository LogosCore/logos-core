import { describe, expect, it } from "vitest"
import {
  batchLanded,
  dropUpload,
  failUpload,
  nextUpload,
  queueUploads,
  requestTarget,
  retryUpload,
  startUpload,
  uploadProgress,
  uploadsSummary,
  type UploadTarget,
} from "./upload-queue"

const fresh: UploadTarget = { kind: "new", batch: "1", name: "Loot" }
const tools: UploadTarget = { kind: "group", groupId: "g-tools", name: "tools" }
const a = { key: "a", name: "a.txt", size: 100, target: fresh }
const b = { key: "b", name: "b.bin", size: 300, target: fresh }
const big = { key: "big", name: "dump.raw", size: 5000, target: fresh }

describe("upload queue", () => {
  it("queues files after the others, and fails one over the largest upload at once", () => {
    const items = queueUploads(queueUploads([], [a], 1000), [b, big], 1000)
    expect(items.map((i) => [i.key, i.state])).toEqual([
      ["a", "queued"],
      ["b", "queued"],
      ["big", "failed"],
    ])
    expect(items[2].error).toBe("Over the largest upload core takes (1000 B)")
    // Not known yet: nothing fails before it is sent.
    expect(queueUploads([], [big], null)[0].state).toBe("queued")
  })

  it("starts one at a time, in order", () => {
    let items = queueUploads([], [a, b], null)
    expect(nextUpload(items)?.key).toBe("a")
    items = startUpload(items, "a")
    expect(nextUpload(items)).toBeNull()
    items = dropUpload(items, "a")
    expect(nextUpload(items)?.key).toBe("b")
    expect(nextUpload(failUpload(items, "b", "403"))).toBeNull()
  })

  it("names a new group until its batch's first file lands, then sends the rest into it", () => {
    let items = queueUploads([], [a, b, { key: "c", name: "c.txt", size: 1, target: tools }], null)
    expect(requestTarget(items[0].target)).toEqual({ groupName: "Loot" })
    expect(requestTarget(items[2].target)).toEqual({ groupId: "g-tools" })
    items = batchLanded(dropUpload(items, "a"), "1", "g-loot")
    expect(items.map((i) => requestTarget(i.target))).toEqual([{ groupId: "g-loot" }, { groupId: "g-tools" }])
    // Still shown under its group's name.
    expect(items[0].target.name).toBe("Loot")
    // Another batch's files stay as they were.
    const other = queueUploads([], [{ ...a, target: { kind: "new", batch: "2", name: "Other" } }], null)
    expect(batchLanded(other, "1", "g-loot")).toEqual(other)
  })

  it("keeps progress between 0 and 1, and only for the one uploading", () => {
    let items = startUpload(queueUploads([], [a, b], null), "a")
    items = uploadProgress(items, "a", 1.5)
    items = uploadProgress(items, "b", 0.5)
    expect(items.map((i) => i.sent)).toEqual([1, 0])
  })

  it("puts a failed upload back at the end of the queue, its error cleared", () => {
    let items = queueUploads([], [a, b], null)
    items = failUpload(startUpload(items, "a"), "a", "Network error")
    items = retryUpload(items, "a")
    expect(items.map((i) => [i.key, i.state, i.error])).toEqual([
      ["b", "queued", null],
      ["a", "queued", null],
    ])
    // Only a failed one goes back, and not one too large.
    expect(retryUpload(items, "b")).toEqual(items)
    const tooLarge = queueUploads([], [big], 1000)
    expect(retryUpload(tooLarge, "big")).toEqual(tooLarge)
  })

  it("sums what is left by bytes, failed ones aside", () => {
    let items = queueUploads([], [a, b, big], 1000)
    items = uploadProgress(startUpload(items, "a"), "a", 0.5)
    expect(uploadsSummary(items)).toEqual({ left: 2, failed: 1, sent: 50 / 400 })
    expect(uploadsSummary([])).toEqual({ left: 0, failed: 0, sent: 0 })
  })
})
