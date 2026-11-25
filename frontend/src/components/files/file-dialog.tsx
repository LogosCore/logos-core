import { useCallback, useState, type ReactNode } from "react"
import { CopyIcon, DownloadIcon, EyeIcon, PencilIcon, Trash2Icon, XIcon } from "lucide-react"
import { FilePreviewPane } from "@/components/file-preview/file-preview-pane"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import { canonicalContentType, filePreviewKind, panelPreviews } from "@/components/file-preview/kind"
import { fileTypeName } from "@/components/file-preview/type-name"
import { FileHexView } from "@/components/minion-sessions/file-hex-view"
import type { HexPlace } from "@/components/minion-sessions/hex"
import { TabButton } from "@/components/minion-sessions/tab-button"
import { useByteBlocks } from "@/components/minion-sessions/use-byte-blocks"
import { VerifyHashCard } from "@/components/minion-sessions/verify-hash-card"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogTitle } from "@/components/ui/dialog"
import { InfoCard, LabelRow } from "@/components/ui/info-card"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { operationFileUrl } from "@/lib/build-file-upload"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"

// A file kept in the operation, opened from the Files page: its preview (the
// wiki's renderers, for a type they show), what it is (its details and the
// commands that check a download), and its bytes (Hex). The task File tab's
// views, for a file that is whole from its upload.

type View = "preview" | "overview" | "hex"

export function FileDialog({
  file,
  canWrite,
  onClose,
  onRename,
  onDelete,
}: {
  /** The file shown; null: closed. */
  file: OperationFileFieldsFragment | null
  canWrite: boolean
  onClose: () => void
  onRename: (f: OperationFileFieldsFragment) => void
  onDelete: (f: OperationFileFieldsFragment) => void
}) {
  return (
    <Dialog open={file !== null} onOpenChange={(open) => !open && onClose()}>
      {/* The view fills the dialog to its edges; dim on the dark theme, as
          the file browser's file dialog (work-pad). */}
      <DialogContent showCloseButton={false} className="work-pad flex h-[85vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-6xl">
        {file && (
          <FileView
            key={file.id}
            file={file}
            canWrite={canWrite}
            onClose={onClose}
            onRename={() => onRename(file)}
            onDelete={() => onDelete(file)}
          />
        )}
      </DialogContent>
    </Dialog>
  )
}

function FileView({
  file: f,
  canWrite,
  onClose,
  onRename,
  onDelete,
}: {
  file: OperationFileFieldsFragment
  canWrite: boolean
  onClose: () => void
  onRename: () => void
  onDelete: () => void
}) {
  const url = operationFileUrl(f.id)
  const contentType = canonicalContentType(f.contentType) || "application/octet-stream"
  const kind = filePreviewKind(contentType, f.name, f.size)
  const previews = panelPreviews(kind) || kind.imageFormat !== null
  // A file with a preview opens on it; the others on what they are.
  const views: View[] = [...(previews ? (["preview"] as const) : []), "overview", ...(f.size > 0 ? (["hex"] as const) : [])]
  const [picked, setPicked] = useState<View | null>(null)
  const view = picked !== null && views.includes(picked) ? picked : views[0]
  const bytes = useByteBlocks(url, f.size)
  const [hexPlace, setHexPlace] = useState<HexPlace>({ top: 0, sel: null })
  const onHexPlace = useCallback((update: (p: HexPlace) => HexPlace) => setHexPlace(update), [])

  const LABEL: Record<View, string> = { preview: "Preview", overview: "Overview", hex: "Hex" }
  const download = (
    <Button
      variant="ghost"
      size="icon-xs"
      title={`Download ${f.name}`}
      aria-label="Download the file"
      nativeButton={false}
      render={<a href={url} download={f.name} />}
    >
      <DownloadIcon />
    </Button>
  )
  const close = (
    <Button variant="ghost" size="icon-xs" title="Close" aria-label="Close" onClick={onClose}>
      <XIcon />
    </Button>
  )
  // The file's name beside the tabs, in every view: which file it is stays
  // in sight.
  const toolbar = (tools: ReactNode) => (
    <div className="flex min-h-9 flex-wrap items-center gap-x-2 gap-y-1 border-b px-2 py-1">
      <div className="flex shrink-0 items-center gap-1">
        {views.map((v) => (
          <TabButton key={v} active={view === v} onClick={() => setPicked(v)}>
            {LABEL[v]}
          </TabButton>
        ))}
      </div>
      <DialogTitle className="flex min-w-0 flex-1 items-baseline gap-1.5 px-1 text-sm font-normal" title={f.name}>
        <FileTypeIcon contentType={contentType} filename={f.name} className="size-3.5 shrink-0 self-center text-muted-foreground" />
        <span className="truncate font-medium">{f.name}</span>
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{formatBytes(f.size)}</span>
      </DialogTitle>
      <div className="ml-auto flex items-center gap-1">
        {tools}
        {download}
        {close}
      </div>
    </div>
  )

  if (view === "preview") {
    return (
      <div className="flex min-h-0 flex-1 flex-col">
        {toolbar(null)}
        <FilePreviewPane url={url} kind={kind} filename={f.name} size={f.size} />
      </div>
    )
  }
  if (view === "hex") {
    return <FileHexView url={url} size={f.size} bytes={bytes} place={hexPlace} onPlace={onHexPlace} toolbar={toolbar} />
  }
  const typeName = fileTypeName(contentType, f.name)
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {toolbar(null)}
      <div className="flex min-h-0 flex-1 items-start overflow-auto">
        {/* Columns follow the dialog's width, not the window's. */}
        <div className="@container flex w-full flex-col gap-4 p-4">
          <div className="flex flex-wrap items-center gap-2">
            <Button nativeButton={false} render={<a href={url} download={f.name} />}>
              <DownloadIcon />
              Download
            </Button>
            {previews && (
              <Button variant="outline" onClick={() => setPicked("preview")}>
                <EyeIcon />
                Preview
              </Button>
            )}
            <Button variant="outline" onClick={() => void copyToClipboard(f.sha256, "SHA-256")}>
              <CopyIcon />
              Copy SHA-256
            </Button>
            {canWrite && (
              <>
                <Button variant="outline" onClick={onRename}>
                  <PencilIcon />
                  Rename…
                </Button>
                <Button variant="outline" className="text-destructive" onClick={onDelete}>
                  <Trash2Icon />
                  Delete…
                </Button>
              </>
            )}
          </div>
          <div className="grid items-start gap-4 @3xl:grid-cols-2">
            <InfoCard labelWidth="w-24">
              <LabelRow label="Name">
                <span className="break-all">{f.name}</span>
              </LabelRow>
              <LabelRow label="Size">
                <span className="tabular-nums">{f.size.toLocaleString("en-US")} bytes</span>
                {f.size >= 1024 && <span className="text-muted-foreground tabular-nums"> · {formatBytes(f.size)}</span>}
              </LabelRow>
              <LabelRow label="Type">
                <span className="break-all">{contentType}</span>
                {typeName && <span className="text-muted-foreground"> · {typeName}</span>}
              </LabelRow>
              <LabelRow label="SHA-256">
                <code className="font-mono text-xs break-all">{f.sha256}</code>
              </LabelRow>
              <LabelRow label="Uploaded">
                <span className="tabular-nums">{formatDateTime(f.createdAt)}</span>
                {f.uploadedBy.name && <span className="text-muted-foreground"> by {f.uploadedBy.name}</span>}
              </LabelRow>
            </InfoCard>
            <VerifyHashCard name={f.name} sha256={f.sha256} />
          </div>
        </div>
      </div>
    </div>
  )
}
