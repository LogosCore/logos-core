import { useState } from "react"
import { useSearchParams } from "react-router"
import { CopyIcon, DownloadIcon, EyeIcon, FolderInputIcon, PencilIcon, Trash2Icon } from "lucide-react"
import { ContextMenuItem, ContextMenuSeparator } from "@/components/ui/context-menu"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { FileViewDialog } from "@/components/file-preview/file-view-dialog"
import { DistributionStrategies } from "./distribution-strategies"
import { downloadOperationFile } from "./download"
import { FileGrid } from "./file-grid"
import { FileView } from "./file-view"

type FileRow = OperationFileFieldsFragment

/**
 * A group's files beside the one picked: the files as a folder's tiles
 * (file-grid.tsx: newest first, no search) on the left, the picked file's
 * distribution strategies on the right. The file picked is in the URL
 * (?file=<id>), so a link shows it; with none, or one the list has not
 * (yet), the newest. A tile's Show (or a double click) opens the file itself
 * (its preview, what it is, its bytes) in the frame a session's file browser
 * opens a file in.
 */
export function GroupFiles({
  files,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  error,
  canWrite,
  onRenameFile,
  onMoveFile,
  onDeleteFile,
}: {
  files: FileRow[]
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  error: Error | null
  canWrite: boolean
  onRenameFile: (f: FileRow) => void
  onMoveFile: (f: FileRow) => void
  onDeleteFile: (f: FileRow) => void
}) {
  const [params, setParams] = useSearchParams()
  const picked = params.get("file")
  const shown = files.find((f) => f.id === picked) ?? files[0] ?? null
  // In place of the entry: a click through the list, or its views, is not
  // history.
  const setParam = (name: string, value: string) =>
    setParams(
      (p) => {
        const next = new URLSearchParams(p)
        next.set(name, value)
        return next
      },
      { replace: true },
    )
  const pick = (id: string) => setParam("file", id)
  // The file shown in the dialog, by id: gone from the list (deleted,
  // moved), the dialog closes.
  const [showingId, setShowingId] = useState<string | null>(null)
  const showing = files.find((f) => f.id === showingId) ?? null

  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg border bg-card md:flex-row">
      <div className="flex h-56 flex-none flex-col border-b md:h-auto md:w-80 md:border-r md:border-b-0 lg:w-[26rem] xl:w-[32rem]">
        {error ? (
          <div className="p-3 text-sm text-destructive">{error.message}</div>
        ) : (
          <FileGrid
            files={files}
            isLoading={isLoading}
            isFetchingNextPage={isFetchingNextPage}
            hasNextPage={hasNextPage}
            fetchNextPage={fetchNextPage}
            pickedId={shown?.id ?? null}
            onPick={(f) => pick(f.id)}
            onShow={(f) => setShowingId(f.id)}
            menu={(f) => (
              <>
                <ContextMenuItem onClick={() => setShowingId(f.id)}>
                  <EyeIcon className="size-4" />
                  Show
                </ContextMenuItem>
                <ContextMenuItem onClick={() => downloadOperationFile(f)}>
                  <DownloadIcon className="size-4" />
                  Download
                </ContextMenuItem>
                <ContextMenuItem onClick={() => void copyToClipboard(f.sha256, "SHA-256")}>
                  <CopyIcon className="size-4" />
                  Copy SHA-256
                </ContextMenuItem>
                {canWrite && (
                  <>
                    <ContextMenuItem onClick={() => onRenameFile(f)}>
                      <PencilIcon className="size-4" />
                      Rename…
                    </ContextMenuItem>
                    <ContextMenuItem onClick={() => onMoveFile(f)}>
                      <FolderInputIcon className="size-4" />
                      Move to group…
                    </ContextMenuItem>
                    <ContextMenuSeparator />
                    <ContextMenuItem variant="destructive" onClick={() => onDeleteFile(f)}>
                      <Trash2Icon className="size-4" />
                      Delete…
                    </ContextMenuItem>
                  </>
                )}
              </>
            )}
          />
        )}
      </div>
      {/* Dim on the dark theme, as the file browser's file view (work-pad). */}
      <div className="work-pad flex min-h-0 min-w-0 flex-1 flex-col">
        {shown ? (
          <DistributionStrategies key={shown.id} file={shown} canWrite={canWrite} />
        ) : (
          !isLoading && <p className="m-auto p-4 text-sm text-muted-foreground">No files.</p>
        )}
      </div>
      <FileViewDialog open={showing !== null} title={showing?.name ?? ""} onClose={() => setShowingId(null)}>
        {(close) => showing && <FileView key={showing.id} file={showing} end={close} />}
      </FileViewDialog>
    </div>
  )
}
