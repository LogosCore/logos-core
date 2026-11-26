import { useCallback, useState, type ReactNode } from "react"
import { CopyIcon, DownloadIcon, EyeIcon, FolderInputIcon, PencilIcon, Trash2Icon } from "lucide-react"
import { FilePreviewPane } from "@/components/file-preview/file-preview-pane"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import { canonicalContentType, filePreviewKind, panelPreviews } from "@/components/file-preview/kind"
import { fileTypeName } from "@/components/file-preview/type-name"
import { FileHexView } from "@/components/minion-sessions/file-hex-view"
import type { HexPlace } from "@/components/minion-sessions/hex"
import { TabButton } from "@/components/minion-sessions/tab-button"
import { useByteBlocks } from "@/components/minion-sessions/use-byte-blocks"
import { VerifyHashCard } from "@/components/minion-sessions/verify-hash-card"
import { DistributionStrategies } from "./distribution-strategies"
import { Button } from "@/components/ui/button"
import { InfoCard, LabelRow } from "@/components/ui/info-card"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { operationFileUrl } from "@/lib/build-file-upload"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"

// A file kept in the operation, shown in its group: the ways it may be
// handed out (Distribution, first, what a file opens on), its preview (the
// wiki's renderers, for a type they show), what it is (its details and the
// commands that check a download), and its bytes (Hex). Its distribution
// strategies, then the task File tab's views, for a file that is whole from
// its upload.

export type FileViewName = "preview" | "overview" | "hex" | "distribution"
type View = FileViewName

export function FileView({
  file: f,
  canWrite,
  onRename,
  onMove,
  onDelete,
  view: chosen,
  onView,
}: {
  file: OperationFileFieldsFragment
  canWrite: boolean
  onRename: () => void
  onMove: () => void
  onDelete: () => void
  /** The view picked, kept by the caller (from one file to the next); a view the file has not, its first. */
  view: string | null
  onView: (view: FileViewName) => void
}) {
  const url = operationFileUrl(f.id)
  const contentType = canonicalContentType(f.contentType) || "application/octet-stream"
  const kind = filePreviewKind(contentType, f.name, f.size)
  const previews = panelPreviews(kind) || kind.imageFormat !== null
  // A file opens on its distribution strategies (none picked in the URL).
  const views: View[] = ["distribution", ...(previews ? (["preview"] as const) : []), "overview", ...(f.size > 0 ? (["hex"] as const) : [])]
  const view = views.find((v) => v === chosen) ?? views[0]
  const setPicked = onView
  const bytes = useByteBlocks(url, f.size)
  const [hexPlace, setHexPlace] = useState<HexPlace>({ top: 0, sel: null })
  const onHexPlace = useCallback((update: (p: HexPlace) => HexPlace) => setHexPlace(update), [])

  const LABEL: Record<View, string> = { preview: "Preview", overview: "Overview", hex: "Hex", distribution: "Distribution" }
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
      <div className="flex min-w-0 flex-1 items-baseline gap-1.5 px-1 text-sm" title={f.name}>
        <FileTypeIcon contentType={contentType} filename={f.name} className="size-3.5 shrink-0 self-center text-muted-foreground" />
        <span className="truncate font-medium">{f.name}</span>
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{formatBytes(f.size)}</span>
      </div>
      <div className="ml-auto flex items-center gap-1">
        {tools}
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
  if (view === "distribution") {
    return (
      <div className="flex min-h-0 flex-1 flex-col">
        {toolbar(null)}
        <DistributionStrategies file={f} canWrite={canWrite} />
      </div>
    )
  }
  const typeName = fileTypeName(contentType, f.name)
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {toolbar(null)}
      <div className="flex min-h-0 flex-1 items-start overflow-auto">
        {/* Columns follow the pane's width, not the window's. */}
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
                <Button variant="outline" onClick={onMove}>
                  <FolderInputIcon />
                  Move to group…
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
