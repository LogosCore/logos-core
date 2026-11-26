import { useEffect, useRef, useState } from "react"
import { errorMessage } from "@/components/modules/management/api-errors"
import { useInvalidateOperationFiles } from "@/graphql/hooks/operation-files"
import { uploadOperationFile } from "@/lib/build-file-upload"
import type { FileUploads } from "./files-section"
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
  type UploadItem,
  type UploadTarget,
} from "./upload-queue"

/**
 * The Files section's uploads, one at a time in order (upload-queue.ts):
 * each streamed to core with its progress, into its group, the lists
 * refetched as each lands. A batch for a new group sends its name until its
 * first file lands, and that file's group is where the rest go. The queue
 * is kept in a ref as well as in state, so that what starts next is decided
 * on the queue as it is, not as the last render saw it. Unmounted (the
 * section left, or another operation scoped), it stops them.
 */
export function useUploads(operationId: string): FileUploads {
  const [items, setItems] = useState<UploadItem[]>([])
  const queue = useRef<UploadItem[]>([])
  const files = useRef(new Map<string, File>())
  const aborts = useRef(new Map<string, AbortController>())
  const invalidate = useInvalidateOperationFiles()
  const seq = useRef(0)

  const update = (change: (items: readonly UploadItem[]) => UploadItem[]) => {
    queue.current = change(queue.current)
    setItems(queue.current)
  }

  const pump = () => {
    const next = nextUpload(queue.current)
    if (!next) return
    const key = next.key
    const file = files.current.get(key)
    if (!file) {
      update((q) => dropUpload(q, key))
      pump()
      return
    }
    const ctrl = new AbortController()
    aborts.current.set(key, ctrl)
    update((q) => startUpload(q, key))
    const target = next.target
    uploadOperationFile(file, operationId, requestTarget(target), {
      signal: ctrl.signal,
      onProgress: (sent) => update((q) => uploadProgress(q, key, sent)),
    })
      .then((kept) => {
        files.current.delete(key)
        update((q) => {
          const rest = dropUpload(q, key)
          return target.kind === "new" ? batchLanded(rest, target.batch, kept.groupId) : rest
        })
        void invalidate()
      })
      .catch((err: unknown) => {
        if (err instanceof DOMException && err.name === "AbortError") {
          files.current.delete(key)
          update((q) => dropUpload(q, key))
          return
        }
        update((q) => failUpload(q, key, errorMessage(err, "The upload failed")))
      })
      .finally(() => {
        aborts.current.delete(key)
        pump()
      })
  }

  // Unmounted: what is on its way stops, and what waits is dropped.
  useEffect(() => {
    const running = aborts.current
    const waiting = files.current
    return () => {
      for (const ctrl of running.values()) ctrl.abort()
      waiting.clear()
    }
  }, [])

  return {
    items,
    left: items.filter((i) => i.state !== "failed").length,
    newGroup: (name) => {
      seq.current += 1
      return { kind: "new", batch: `batch-${seq.current}`, name }
    },
    add: (picked, target: UploadTarget, maxSize) => {
      if (picked.length === 0) return
      const added = picked.map((file) => {
        seq.current += 1
        const key = `${seq.current}`
        files.current.set(key, file)
        return { key, name: file.name || "upload", size: file.size, target }
      })
      update((q) => queueUploads(q, added, maxSize))
      for (const u of queue.current) {
        if (u.tooLarge) files.current.delete(u.key)
      }
      pump()
    },
    retry: (key) => {
      update((q) => retryUpload(q, key))
      pump()
    },
    cancel: (key) => {
      const ctrl = aborts.current.get(key)
      if (ctrl) {
        ctrl.abort()
        return
      }
      files.current.delete(key)
      update((q) => dropUpload(q, key))
    },
  }
}
