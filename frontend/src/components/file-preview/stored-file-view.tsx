import { useCallback, useState, type ReactNode } from "react"
import { CopyIcon, DownloadIcon, EyeIcon } from "lucide-react"
import { FilePreviewPane } from "@/components/file-preview/file-preview-pane"
import { canonicalContentType, filePreviewKind, panelPreviews } from "@/components/file-preview/kind"
import { isPreviewOversized } from "@/components/file-preview/source"
import { fileTypeName } from "@/components/file-preview/type-name"
import { FileHexView } from "@/components/minion-sessions/file-hex-view"
import type { HexPlace } from "@/components/minion-sessions/hex"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useByteBlocks } from "@/components/minion-sessions/use-byte-blocks"
import { VerifyHashCard } from "@/components/minion-sessions/verify-hash-card"
import { Button } from "@/components/ui/button"
import { InfoCard, LabelRow } from "@/components/ui/info-card"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatBytes } from "@/lib/format-bytes"

// Shared view for a stored file inside FileViewDialog (operation files on the
// Files page, build sidecars in the build modal): its preview (FilePreviewPane,
// for any type it renders), its details and hash-verification commands
// (Overview), and its raw bytes (FileHexView via HTTP Range requests).

type View = "preview" | "overview" | "hex"

export function StoredFileView({
  url,
  name,
  size,
  contentType: rawContentType,
  sha256,
  extraRows,
  end,
}: {
  url: string
  name: string
  size: number
  contentType?: string | null
  sha256: string
  /** Optional extra LabelRow entries appended to the Overview InfoCard. */
  extraRows?: ReactNode
  /** At the tab row's end, after the download: a dialog's close. */
  end?: ReactNode
}) {
  const contentType = canonicalContentType(rawContentType) || "application/octet-stream"
  const kind = filePreviewKind(contentType, name, size)
  const previews = panelPreviews(kind) || kind.imageFormat !== null
  // A file with a preview opens on it; the others on their overview.
  const views: View[] = [...(previews ? (["preview"] as const) : []), "overview", ...(size > 0 ? (["hex"] as const) : [])]
  const [picked, setPicked] = useState<View | null>(null)
  const view = picked !== null && views.includes(picked) ? picked : views[0]
  const bytes = useByteBlocks(url, size)
  const [hexPlace, setHexPlace] = useState<HexPlace>({ top: 0, sel: null })
  const onHexPlace = useCallback((update: (p: HexPlace) => HexPlace) => setHexPlace(update), [])

  const LABEL: Record<View, string> = { preview: "Preview", overview: "Overview", hex: "Hex" }
  const toolbar = (tools: ReactNode) => (
    <div className="flex min-h-9 flex-wrap items-center gap-x-2 gap-y-1 border-b px-2 py-1">
      <Tabs value={view} onValueChange={(v) => setPicked(v as View)} className="shrink-0 gap-0">
        <TabsList size="sm">
          {views.map((v) => (
            <TabsTrigger key={v} value={v}>
              {LABEL[v]}
            </TabsTrigger>
          ))}
        </TabsList>
      </Tabs>
      <span className="flex min-w-0 flex-1 items-baseline gap-1.5 px-1" title={name}>
        <span className="truncate text-sm font-medium">{name}</span>
        <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{formatBytes(size)}</span>
      </span>
      <div className="ml-auto flex items-center gap-1">
        {tools}
        <Button
          variant="ghost"
          size="icon-xs"
          title={`Download ${name}`}
          aria-label="Download the file"
          nativeButton={false}
          render={<a href={url} download={name} />}
        >
          <DownloadIcon />
        </Button>
        {end}
      </div>
    </div>
  )

  if (view === "preview") {
    return <FilePreviewPane url={url} kind={kind} filename={name} size={size} toolbar={toolbar} />
  }
  if (view === "hex") {
    return <FileHexView url={url} size={size} bytes={bytes} place={hexPlace} onPlace={onHexPlace} toolbar={toolbar} />
  }
  const typeName = fileTypeName(contentType, name)
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {toolbar(null)}
      <div className="flex min-h-0 flex-1 items-start overflow-auto">
        {/* Columns follow the pane's width, not the window's. */}
        <div className="@container flex w-full flex-col gap-4 p-4">
          <div className="flex flex-wrap items-center gap-2">
            <Button nativeButton={false} render={<a href={url} download={name} />}>
              <DownloadIcon />
              Download
            </Button>
            {previews && (
              <Button variant="outline" onClick={() => setPicked("preview")}>
                <EyeIcon />
                Preview
              </Button>
            )}
            <Button variant="outline" onClick={() => void copyToClipboard(sha256, "SHA-256")}>
              <CopyIcon />
              Copy SHA-256
            </Button>
          </div>
          {!previews && isPreviewOversized(contentType, name, size) && (
            <p className="text-xs text-muted-foreground">
              Too large for inline preview ({formatBytes(size)}) — inspect bytes in Hex or download.
            </p>
          )}
          <div className="grid items-start gap-4 @3xl:grid-cols-2">
            <InfoCard labelWidth="w-24">
              <LabelRow label="Name">
                <span className="break-all">{name}</span>
              </LabelRow>
              <LabelRow label="Size">
                <span className="tabular-nums">{size.toLocaleString("en-US")} bytes</span>
                {size >= 1024 && <span className="text-muted-foreground tabular-nums"> · {formatBytes(size)}</span>}
              </LabelRow>
              <LabelRow label="Type">
                <span className="break-all">{contentType}</span>
                {typeName && <span className="text-muted-foreground"> · {typeName}</span>}
              </LabelRow>
              <LabelRow label="SHA-256">
                <code className="font-mono text-xs break-all">{sha256}</code>
              </LabelRow>
              {extraRows}
            </InfoCard>
            <VerifyHashCard name={name} sha256={sha256} />
          </div>
        </div>
      </div>
    </div>
  )
}
