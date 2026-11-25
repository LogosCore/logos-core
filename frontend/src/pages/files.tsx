import { useEffect, useRef, useState, type DragEvent } from "react"
import { useBlocker } from "react-router"
import { toast } from "sonner"
import { FolderIcon, UploadIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { SearchInput } from "@/components/ui/search-input"
import { GettingStartedPanel } from "@/components/onboarding/getting-started-panel"
import { FileDialog } from "@/components/files/file-dialog"
import { DeleteFileDialog, RenameFileDialog } from "@/components/files/file-edit-dialogs"
import { FilesTable } from "@/components/files/files-table"
import { UploadPanel } from "@/components/files/upload-panel"
import {
  dropUpload,
  failUpload,
  nextUpload,
  queueUploads,
  retryUpload,
  startUpload,
  uploadProgress,
  type UploadItem,
} from "@/components/files/upload-queue"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Permissions } from "@/constants/permissions"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import {
  useInfiniteOperationFiles,
  useInvalidateOperationFiles,
  useOperationFileChangedSubscription,
} from "@/graphql/hooks/operation-files"
import { useMyOperationRole } from "@/graphql/hooks/operations"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { useScopedOperation } from "@/hooks/use-scoped-operation"
import { uploadOperationFile } from "@/lib/build-file-upload"
import { formatBytes } from "@/lib/format-bytes"
import { useAuthStore } from "@/stores/auth"

/**
 * The files operators keep in the scoped operation: uploaded from their
 * computers (Upload, or dropped anywhere on the page), kept as they came
 * until someone deletes them or the operation is deleted. Viewers open and
 * download them; operators also upload, rename and delete. Live: a
 * teammate's upload or delete shows at once.
 */
export function FilesPage() {
  const scopedOperation = useScopedOperation()

  usePageMetadata({
    title: scopedOperation ? `Files · ${scopedOperation.name}` : "Files",
    icon: { kind: "lucide", component: FolderIcon },
  })

  if (!scopedOperation) return <GettingStartedPanel />
  // Another operation is another page: its uploads stop with it.
  return <FilesPageInner key={scopedOperation.id} operationId={scopedOperation.id} operationName={scopedOperation.name} />
}

function FilesPageInner({ operationId, operationName }: { operationId: string; operationName: string }) {
  const hasPermission = useAuthStore((s) => s.hasPermission)
  const role = useMyOperationRole(operationId).data?.myOperationRole ?? null
  // Operators and admins of the operation, and app admins (the server
  // allows them in any operation; OPERATION_DELETE is what only they hold).
  const canWrite = role === "ADMIN" || role === "OPERATOR" || hasPermission(Permissions.OPERATION_DELETE)

  // The server searches (the operationFiles query).
  const [search, setSearch] = useState("")
  const trimmed = search.trim()
  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage, error } = useInfiniteOperationFiles({
    operationId,
    search: trimmed || null,
  })
  useOperationFileChangedSubscription(operationId)
  const files = useConnectionNodes(data, (p) => p.operationFiles)
  const maxSize = data?.pages[0]?.operationFiles.maxSize ?? null

  const uploads = useUploads(operationId, maxSize)
  const picker = useRef<HTMLInputElement>(null)
  const drop = useFileDrop(canWrite, uploads.add)

  // The file open, as the list has it now (renamed, say); as it was when
  // opened once the list has it no more.
  const [opened, setOpened] = useState<OperationFileFieldsFragment | null>(null)
  const shown = opened ? (files.find((f) => f.id === opened.id) ?? opened) : null
  const [renaming, setRenaming] = useState<OperationFileFieldsFragment | null>(null)
  const [deleting, setDeleting] = useState<OperationFileFieldsFragment | null>(null)

  return (
    <div className="relative flex flex-1 flex-col gap-2 p-2" {...drop.handlers}>
      {/* Toolbar, as on the other pages: search on the left, actions right. */}
      <div className="flex flex-wrap items-center gap-2">
        <SearchInput value={search} onValueChange={setSearch} placeholder="Search files..." />
        {canWrite && (
          <div className="ml-auto">
            <input
              ref={picker}
              type="file"
              multiple
              hidden
              onChange={(e) => {
                uploads.add(Array.from(e.target.files ?? []))
                // The same file picked again is a change too.
                e.target.value = ""
              }}
            />
            <Button
              onClick={() => picker.current?.click()}
              title={maxSize !== null ? `Files of up to ${formatBytes(maxSize)} each; or drop them anywhere on the page` : undefined}
            >
              <UploadIcon />
              Upload
            </Button>
          </div>
        )}
      </div>
      <UploadPanel items={uploads.items} onCancel={uploads.cancel} onRetry={uploads.retry} />
      {error ? (
        <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error.message}</div>
      ) : (
        <FilesTable
          files={files}
          isLoading={isLoading}
          isFetchingNextPage={isFetchingNextPage}
          hasNextPage={hasNextPage}
          fetchNextPage={fetchNextPage}
          canWrite={canWrite}
          onOpen={setOpened}
          onRename={setRenaming}
          onDelete={setDeleting}
          emptyState={
            trimmed === "" ? (
              <>
                <FolderIcon className="size-8 opacity-50" />
                <p className="text-sm">No files in this operation yet.</p>
                <p className="max-w-md text-center text-xs">
                  {canWrite
                    ? "Keep the operation's files here, for the whole team: tools, payloads, loot, reports. Upload them, or drop them anywhere on this page."
                    : "The operation's operators keep its files here; you can open and download them."}
                </p>
              </>
            ) : (
              <p className="text-sm">No files match the search.</p>
            )
          }
        />
      )}

      {drop.over && (
        <div className="pointer-events-none absolute inset-2 z-10 flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-primary bg-background/85 text-sm">
          <UploadIcon className="size-8 opacity-60" />
          <span>
            Drop to upload to <span className="font-medium">{operationName}</span>
          </span>
          {maxSize !== null && <span className="text-xs text-muted-foreground">Files of up to {formatBytes(maxSize)} each</span>}
        </div>
      )}

      <FileDialog file={shown} canWrite={canWrite} onClose={() => setOpened(null)} onRename={setRenaming} onDelete={setDeleting} />
      <RenameFileDialog file={renaming} onClose={() => setRenaming(null)} />
      <DeleteFileDialog
        file={deleting}
        onClose={() => setDeleting(null)}
        onDeleted={() => {
          if (opened?.id === deleting?.id) setOpened(null)
        }}
      />
      <LeaveWhileUploadingDialog uploading={uploads.left > 0} />
    </div>
  )
}

/**
 * The page's uploads, one at a time in order (upload-queue.ts): each streamed to
 * core with its progress, the list refetched as each lands. The queue is
 * kept in a ref as well as in state, so that what starts next is decided on
 * the queue as it is, not as the last render saw it. Leaving the page stops
 * them (LeaveWhileUploadingDialog asks first).
 */
function useUploads(operationId: string, maxSize: number | null) {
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
    uploadOperationFile(file, operationId, {
      signal: ctrl.signal,
      onProgress: (sent) => update((q) => uploadProgress(q, key, sent)),
    })
      .then(() => {
        files.current.delete(key)
        update((q) => dropUpload(q, key))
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

  // Leaving the page stops what is on its way and what waits.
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
    /** Uploads not failed: queued or on their way. */
    left: items.filter((i) => i.state !== "failed").length,
    add: (picked: readonly File[]) => {
      if (picked.length === 0) return
      const added = picked.map((file) => {
        seq.current += 1
        const key = `${seq.current}`
        files.current.set(key, file)
        return { key, name: file.name || "upload", size: file.size }
      })
      update((q) => queueUploads(q, added, maxSize))
      for (const u of queue.current) {
        if (u.tooLarge) files.current.delete(u.key)
      }
      pump()
    },
    retry: (key: string) => {
      update((q) => retryUpload(q, key))
      pump()
    },
    cancel: (key: string) => {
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

/**
 * Files dropped anywhere on the page, for one who may upload: the page shows
 * where they go while files are dragged over it. Folders are not taken (a
 * browser hands them over as files it cannot read); the files in them can
 * be dropped instead.
 */
function useFileDrop(enabled: boolean, onFiles: (files: File[]) => void) {
  const [over, setOver] = useState(false)
  // Enter and leave fire for every element crossed: over until the last leave.
  const depth = useRef(0)
  const carriesFiles = (e: DragEvent) => enabled && e.dataTransfer.types.includes("Files")
  return {
    over,
    handlers: {
      onDragEnter: (e: DragEvent) => {
        if (!carriesFiles(e)) return
        e.preventDefault()
        depth.current += 1
        setOver(true)
      },
      onDragOver: (e: DragEvent) => {
        if (!carriesFiles(e)) return
        e.preventDefault()
        e.dataTransfer.dropEffect = "copy"
      },
      onDragLeave: (e: DragEvent) => {
        if (!carriesFiles(e)) return
        depth.current = Math.max(0, depth.current - 1)
        if (depth.current === 0) setOver(false)
      },
      onDrop: (e: DragEvent) => {
        if (!carriesFiles(e)) return
        e.preventDefault()
        depth.current = 0
        setOver(false)
        const files: File[] = []
        let folders = 0
        for (const item of Array.from(e.dataTransfer.items)) {
          if (item.kind !== "file") continue
          if (item.webkitGetAsEntry()?.isDirectory) {
            folders += 1
            continue
          }
          const file = item.getAsFile()
          if (file) files.push(file)
        }
        if (folders > 0) toast.info(folders === 1 ? "A folder is not uploaded: drop the files in it." : "Folders are not uploaded: drop the files in them.")
        onFiles(files)
      },
    },
  }
}

/** Asks before a navigation away from the page stops the uploads on their way; the browser asks before a reload or a close. */
function LeaveWhileUploadingDialog({ uploading }: { uploading: boolean }) {
  const blocker = useBlocker(({ currentLocation, nextLocation }) => uploading && currentLocation.pathname !== nextLocation.pathname)

  useEffect(() => {
    if (!uploading) return
    const ask = (e: BeforeUnloadEvent) => {
      e.preventDefault()
      // Still required by some browsers to show the prompt at all.
      e.returnValue = ""
    }
    window.addEventListener("beforeunload", ask)
    return () => window.removeEventListener("beforeunload", ask)
  }, [uploading])

  return (
    <Dialog open={blocker.state === "blocked"} onOpenChange={(open) => !open && blocker.reset?.()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>Stop the uploads?</DialogTitle>
          <DialogDescription>Files are still uploading. Leaving the page stops them; the files already uploaded stay.</DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" onClick={() => blocker.reset?.()}>
            Stay
          </Button>
          <Button variant="destructive" onClick={() => blocker.proceed?.()}>
            Leave and stop them
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
