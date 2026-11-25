import { formatBytes } from "@/lib/format-bytes"

// The Files page's uploads, one at a time in the order picked or dropped
// (several large files at once would only share the same link): each
// queued, then uploading with its progress, then gone into the list, or
// failed with why, to retry or dismiss. A file over the largest upload core
// takes fails at once, never sent.

export type UploadState = "queued" | "uploading" | "failed"

export interface UploadItem {
  key: string
  name: string
  size: number
  /** How much of it went, 0 to 1. */
  sent: number
  state: UploadState
  error: string | null
  /** Over the largest upload core takes: failed for good, never retried. */
  tooLarge: boolean
}

/** Files picked or dropped, queued after the others; those over maxSize (when known) fail at once. */
export function queueUploads(
  items: readonly UploadItem[],
  files: readonly { key: string; name: string; size: number }[],
  maxSize: number | null,
): UploadItem[] {
  return [
    ...items,
    ...files.map((f): UploadItem => {
      const over = maxSize !== null && f.size > maxSize
      return {
        key: f.key,
        name: f.name,
        size: f.size,
        sent: 0,
        state: over ? "failed" : "queued",
        error: over ? `Over the largest upload core takes (${formatBytes(maxSize)})` : null,
        tooLarge: over,
      }
    }),
  ]
}

/** The upload to start: the first queued while none is uploading; null otherwise. */
export function nextUpload(items: readonly UploadItem[]): UploadItem | null {
  if (items.some((i) => i.state === "uploading")) return null
  return items.find((i) => i.state === "queued") ?? null
}

export function startUpload(items: readonly UploadItem[], key: string): UploadItem[] {
  return items.map((i) => (i.key === key ? { ...i, state: "uploading", sent: 0, error: null } : i))
}

export function uploadProgress(items: readonly UploadItem[], key: string, sent: number): UploadItem[] {
  return items.map((i) => (i.key === key && i.state === "uploading" ? { ...i, sent: Math.min(Math.max(sent, 0), 1) } : i))
}

export function failUpload(items: readonly UploadItem[], key: string, error: string): UploadItem[] {
  return items.map((i) => (i.key === key ? { ...i, state: "failed", error } : i))
}

/** Back in the queue, after the others: a failed upload tried again (not one too large). */
export function retryUpload(items: readonly UploadItem[], key: string): UploadItem[] {
  const item = items.find((i) => i.key === key && i.state === "failed" && !i.tooLarge)
  if (!item) return [...items]
  return [...items.filter((i) => i.key !== key), { ...item, state: "queued", sent: 0, error: null }]
}

/** Gone from the list: done, cancelled or dismissed. */
export function dropUpload(items: readonly UploadItem[], key: string): UploadItem[] {
  return items.filter((i) => i.key !== key)
}

/** What the uploads come to, for the panel's title: how many are left and how much of their bytes went. */
export function uploadsSummary(items: readonly UploadItem[]): { left: number; failed: number; sent: number } {
  const left = items.filter((i) => i.state !== "failed")
  const total = left.reduce((n, i) => n + i.size, 0)
  const done = left.reduce((n, i) => n + i.size * i.sent, 0)
  return { left: left.length, failed: items.length - left.length, sent: total > 0 ? done / total : 0 }
}
