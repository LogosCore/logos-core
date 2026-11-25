import { describe, expect, it } from "vitest"
import {
  dropUpload,
  failUpload,
  nextUpload,
  queueUploads,
  retryUpload,
  startUpload,
  uploadProgress,
  uploadsSummary,
} from "./upload-queue"

const a = { key: "a", name: "a.txt", size: 100 }
const b = { key: "b", name: "b.bin", size: 300 }
const big = { key: "big", name: "dump.raw", size: 5000 }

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
