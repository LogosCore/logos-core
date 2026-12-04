import { useCallback, useState, type ReactNode } from "react"
import { CopyIcon, DownloadIcon, EyeIcon } from "lucide-react"
import { FilePreviewPane } from "@/components/file-preview/file-preview-pane"
import { canonicalContentType, filePreviewKind, panelPreviews } from "@/components/file-preview/kind"
import { fileTypeName } from "@/components/file-preview/type-name"
import { FileHexView } from "@/components/minion-sessions/file-hex-view"
import type { HexPlace } from "@/components/minion-sessions/hex"
import { TabButton } from "@/components/minion-sessions/tab-button"
import { useByteBlocks } from "@/components/minion-sessions/use-byte-blocks"
import { VerifyHashCard } from "@/components/minion-sessions/verify-hash-card"
import { Button } from "@/components/ui/button"
import { InfoCard, LabelRow } from "@/components/ui/info-card"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { operationFileUrl } from "@/lib/build-file-upload"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatDateTime } from "@/lib/date-format"
import { formatBytes } from "@/lib/format-bytes"

// A file kept in the operation, as its group's "Show" opens it (in the frame
// a file's views open in, file-view-dialog.tsx, as a session's file browser
// opens a downloaded file): its preview (the wiki's renderers, for a type
// they show), what it is (its details and the commands that check a
// download), and its bytes (Hex). Its distribution strategies are the group
// page's, beside the list.

type View = "preview" | "overview" | "hex"

export function FileView({
  file: f,
  end,
}: {
  file: OperationFileFieldsFragment
  /** At the tab row's end, after the download: a dialog's close. */
  end?: ReactNode
}) {
  const url = operationFileUrl(f.id)
  const contentType = canonicalContentType(f.contentType) || "application/octet-stream"
  const kind = filePreviewKind(contentType, f.name, f.size)
  const previews = panelPreviews(kind) || kind.imageFormat !== null
  // A file with a preview opens on it; the others on their overview.
  const views: View[] = [...(previews ? (["preview"] as const) : []), "overview", ...(f.size > 0 ? (["hex"] as const) : [])]
  const [picked, setPicked] = useState<View | null>(null)
  const view = picked !== null && views.includes(picked) ? picked : views[0]
  const bytes = useByteBlocks(url, f.size)
  const [hexPlace, setHexPlace] = useState<HexPlace>({ top: 0, sel: null })
  const onHexPlace = useCallback((update: (p: HexPlace) => HexPlace) => setHexPlace(update), [])

  const LABEL: Record<View, string> = { preview: "Preview", overview: "Overview", hex: "Hex" }
  // The tabs, the file's name and size (a dialog shows nothing else of it),
  // the view's tools, the download, and the caller's end.
  const toolbar = (tools: ReactNode) => (
    <div className="flex min-h-9 flex-wrap items-center gap-x-2 gap-y-1 border-b px-2 py-1">
      <div className="flex shrink-0 items-center gap-1">
        {views.map((v) => (
          <TabButton key={v} active={view === v} onClick={() => setPicked(v)}>
            {LABEL[v]}
          </TabButton>
        ))}
      </div>
      <span className="flex min-w-0 flex-1 items-baseline gap-1.5 px-1" title={f.name}>
        <span className="truncate text-sm font-medium">{f.name}</span>
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{formatBytes(f.size)}</span>
      </span>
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
        {end}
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
