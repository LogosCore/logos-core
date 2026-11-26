import { useEffect, useRef, useState, type DragEvent } from "react"
import { useBlocker, useLocation, useNavigate, useSearchParams } from "react-router"
import { toast } from "sonner"
import { FilesIcon, UploadIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { SearchInput } from "@/components/ui/search-input"
import { GettingStartedPanel } from "@/components/onboarding/getting-started-panel"
import { readDropped, takeDropped, type Dropped } from "@/components/files/dropped-files"
import { DeleteFileDialog, MoveFileDialog, RenameFileDialog, type FileInGroup } from "@/components/files/file-edit-dialogs"
import { GroupDialog } from "@/components/files/group-dialog"
import { DeleteGroupDialog, NewGroupDialog, RenameGroupDialog, type NewGroupUpload } from "@/components/files/group-edit-dialogs"
import { GroupsTable } from "@/components/files/groups-table"
import { UploadPanel } from "@/components/files/upload-panel"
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
} from "@/components/files/upload-queue"
import { errorMessage } from "@/components/modules/management/api-errors"
import { Permissions } from "@/constants/permissions"
import type { OperationFileFieldsFragment, OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import {
  useInfiniteOperationFileGroups,
  useInvalidateOperationFiles,
  useOperationFileChangedSubscription,
  useOperationFileGroup,
} from "@/graphql/hooks/operation-files"
import { useMyOperationRole } from "@/graphql/hooks/operations"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { useScopedOperation } from "@/hooks/use-scoped-operation"
import { uploadOperationFile } from "@/lib/build-file-upload"
import { formatBytes } from "@/lib/format-bytes"
import { useAuthStore } from "@/stores/auth"

type Group = OperationFileGroupFieldsFragment

/**
 * The files operators keep in the scoped operation, in groups: a group holds
 * files, one level, and is made by an upload, which names it. Uploaded from
 * their computers (Upload, or dropped anywhere on the page, folders too),
 * kept as they came until someone deletes them, their group or the
 * operation. Viewers open and download them; operators also upload, rename,
 * move and delete. Live: a teammate's upload or delete shows at once.
 */
export function FilesPage() {
  const scopedOperation = useScopedOperation()

  usePageMetadata({
    title: scopedOperation ? `Files · ${scopedOperation.name}` : "Files",
    icon: { kind: "lucide", component: FilesIcon },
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

  // The server searches (the operationFileGroups query): groups by their
  // names and their files'.
  const [search, setSearch] = useState("")
  const trimmed = search.trim()
  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage, error } = useInfiniteOperationFileGroups({
    operationId,
    search: trimmed || null,
  })
  useOperationFileChangedSubscription(operationId)
  const groups = useConnectionNodes(data, (p) => p.operationFileGroups)
  const maxSize = data?.pages[0]?.operationFileGroups.maxSize ?? null

  const opened = useOpenGroup()
  const openGroup = useOperationFileGroup(opened.groupId).data?.operationFileGroup ?? null
  const uploads = useUploads(operationId, maxSize)
  const picker = useFilePicker()

  const [naming, setNaming] = useState<NewGroupUpload | null>(null)
  const [renamingGroup, setRenamingGroup] = useState<Group | null>(null)
  const [deletingGroup, setDeletingGroup] = useState<Group | null>(null)
  const [renamingFile, setRenamingFile] = useState<OperationFileFieldsFragment | null>(null)
  const [movingFile, setMovingFile] = useState<FileInGroup | null>(null)
  const [deletingFile, setDeletingFile] = useState<FileInGroup | null>(null)

  const into = (g: Pick<Group, "id" | "name">): UploadTarget => ({ kind: "group", groupId: g.id, name: g.name })
  const uploadInto = (g: Group) => picker.pick((files) => uploads.add(files, into(g)))
  // Dropped on the page: into the group open, else into a new one, named
  // first.
  const drop = useFileDrop(canWrite, (dropped) => {
    const target = openGroup && openGroup.operationId === operationId ? openGroup : null
    readDropped(dropped.items)
      .then((files) => {
        if (files.length === 0) {
          toast.info("Nothing to upload: no files in what was dropped")
          return
        }
        if (target) uploads.add(files, into(target))
        else setNaming({ files, name: dropped.name || files[0].name })
      })
      .catch((err: unknown) => toast.error(errorMessage(err, "Could not read what was dropped")))
  })

  return (
    <div className="relative flex flex-1 flex-col gap-2 p-2" {...drop.handlers}>
      {picker.input}
      {/* Toolbar, as on the other pages: search on the left, actions right. */}
      <div className="flex flex-wrap items-center gap-2">
        <SearchInput value={search} onValueChange={setSearch} placeholder="Search groups and files..." />
        {canWrite && (
          <div className="ml-auto">
            <Button
              onClick={() => picker.pick((files) => setNaming({ files, name: files[0].name }))}
              title={maxSize !== null ? `Into a new group; files of up to ${formatBytes(maxSize)} each. Or drop them anywhere on the page` : undefined}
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
        <GroupsTable
          groups={groups}
          isLoading={isLoading}
          isFetchingNextPage={isFetchingNextPage}
          hasNextPage={hasNextPage}
          fetchNextPage={fetchNextPage}
          canWrite={canWrite}
          onOpen={(g) => opened.open(g.id)}
          onUpload={uploadInto}
          onRename={setRenamingGroup}
          onDelete={setDeletingGroup}
          emptyState={
            trimmed === "" ? (
              <>
                <FilesIcon className="size-8 opacity-50" />
                <p className="text-sm">No files in this operation yet.</p>
                <p className="max-w-md text-center text-xs">
                  {canWrite
                    ? "Keep the operation's files here, in groups, for the whole team: tools, payloads, loot, reports. Upload them, or drop them anywhere on this page, folders too."
                    : "The operation's operators keep its files here; you can open and download them."}
                </p>
              </>
            ) : (
              <p className="text-sm">No group or file matches the search.</p>
            )
          }
        />
      )}

      {drop.over && opened.groupId === null && (
        <div className="pointer-events-none absolute inset-2 z-10 flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-primary bg-background/85 text-sm">
          <UploadIcon className="size-8 opacity-60" />
          <span>
            Drop to upload to <span className="font-medium">{operationName}</span>, into a new group
          </span>
          {maxSize !== null && <span className="text-xs text-muted-foreground">Files of up to {formatBytes(maxSize)} each</span>}
        </div>
      )}

      <GroupDialog
        groupId={opened.groupId}
        operationId={operationId}
        canWrite={canWrite}
        dropping={drop.over}
        onClose={opened.close}
        onGone={opened.forget}
        onUpload={uploadInto}
        onRenameGroup={setRenamingGroup}
        onDeleteGroup={setDeletingGroup}
        onRenameFile={setRenamingFile}
        onMoveFile={(file, group) => setMovingFile({ file, group })}
        onDeleteFile={(file, group) => setDeletingFile({ file, group })}
      />
      <NewGroupDialog upload={naming} onClose={() => setNaming(null)} onUpload={(files, name) => uploads.add(files, uploads.newGroup(name))} />
      <RenameGroupDialog group={renamingGroup} onClose={() => setRenamingGroup(null)} />
      <DeleteGroupDialog group={deletingGroup} onClose={() => setDeletingGroup(null)} />
      <RenameFileDialog file={renamingFile} onClose={() => setRenamingFile(null)} />
      <MoveFileDialog target={movingFile} operationId={operationId} onClose={() => setMovingFile(null)} />
      <DeleteFileDialog target={deletingFile} onClose={() => setDeletingFile(null)} />
      <LeaveWhileUploadingDialog uploading={uploads.left > 0} />
    </div>
  )
}

/** History state of an entry the page opened a group in. */
interface OpenedState {
  inApp?: boolean
}

/**
 * The group open, in the URL (?group=<id>), so a group is linked and Back
 * closes it: opened from the page it is a history entry of its own, which
 * closing goes back from; opened from a link, closing replaces the entry.
 * forget takes a group gone off the URL where it is.
 */
function useOpenGroup() {
  const navigate = useNavigate()
  const location = useLocation()
  const [params] = useSearchParams()
  const groupId = params.get("group")
  const go = (id: string | null, replace: boolean, inApp: boolean) => {
    const next = new URLSearchParams(params)
    if (id === null) next.delete("group")
    else next.set("group", id)
    const search = next.toString()
    navigate({ pathname: location.pathname, search: search ? `?${search}` : "", hash: location.hash }, { replace, state: { inApp } })
  }
  const inApp = (location.state as OpenedState | null)?.inApp === true
  return {
    groupId,
    open: (id: string) => go(id, groupId !== null, true),
    close: () => {
      if (groupId === null) return
      if (inApp) navigate(-1)
      else go(null, true, false)
    },
    forget: () => {
      if (groupId !== null) go(null, true, false)
    },
  }
}

/** One hidden file input for every Upload: pick says what the files picked go to. */
function useFilePicker() {
  const input = useRef<HTMLInputElement>(null)
  const then = useRef<((files: File[]) => void) | null>(null)
  return {
    input: (
      <input
        ref={input}
        type="file"
        multiple
        hidden
        onChange={(e) => {
          const files = Array.from(e.target.files ?? [])
          // The same file picked again is a change too.
          e.target.value = ""
          const done = then.current
          then.current = null
          if (files.length > 0) done?.(files)
        }}
      />
    ),
    pick: (onPicked: (files: File[]) => void) => {
      then.current = onPicked
      input.current?.click()
    },
  }
}

/**
 * The page's uploads, one at a time in order (upload-queue.ts): each streamed to
 * core with its progress, into its group, the lists refetched as each lands.
 * A batch for a new group sends its name until its first file lands, and
 * that file's group is where the rest go. The queue is kept in a ref as well
 * as in state, so that what starts next is decided on the queue as it is,
 * not as the last render saw it. Leaving the page stops them
 * (LeaveWhileUploadingDialog asks first).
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
    /** The target of a batch for a new group named name. */
    newGroup: (name: string): UploadTarget => {
      seq.current += 1
      return { kind: "new", batch: `batch-${seq.current}`, name }
    },
    add: (picked: readonly File[], target: UploadTarget) => {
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
 * Files dropped anywhere on the page (or on a group open over it), for one
 * who may upload: the page shows where they go while files are dragged over
 * it. What was dropped is taken while the drop's event lasts (its
 * DataTransfer is emptied after); a dropped folder's files are read after.
 */
function useFileDrop(enabled: boolean, onDrop: (dropped: Dropped) => void) {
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
        onDrop(takeDropped(e.dataTransfer.items))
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
