import { useState } from "react"
import { CopyIcon, DownloadIcon, EyeIcon } from "lucide-react"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import { FileViewDialog } from "@/components/file-preview/file-view-dialog"
import { canonicalContentType, filePreviewKind, panelPreviews } from "@/components/file-preview/kind"
import { StoredFileView } from "@/components/file-preview/stored-file-view"
import { fileTypeName } from "@/components/file-preview/type-name"
import { Button } from "@/components/ui/button"
import { CardColumns } from "@/components/ui/card-columns"
import { InfoCard, LabelRow, NoteRow } from "@/components/ui/info-card"
import { sidecarUrl } from "@/lib/build-file-upload"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatBytes } from "@/lib/format-bytes"
import type { BuildRecord } from "@/components/builds/build-record"

/**
 * The build modal's Sidecars tab: companion files emitted alongside the main
 * artifact (for example a linker .map, debug symbols, or a manifest), shown as
 * record cards with the shared file preview modal (Preview, Overview, Hex).
 */
export function BuildSidecars({ build: b, canWrite }: { build: BuildRecord; canWrite: boolean }) {
  const sidecars = b.sidecars ?? []
  const [previewKey, setPreviewKey] = useState<string | null>(null)
  const previewing = sidecars.find((sc) => sc.key === previewKey) ?? null

  if (sidecars.length === 0) {
    return (
      <div className="min-w-0 px-4 py-6">
        <InfoCard>
          <NoteRow>This build produced no sidecar files.</NoteRow>
        </InfoCard>
      </div>
    )
  }

  return (
    <div className="min-w-0 px-4 py-6">
      <CardColumns>
        {sidecars.map((sc) => {
          const contentType = canonicalContentType(sc.mediaType) || "application/octet-stream"
          const typeName = fileTypeName(contentType, sc.filename)
          const kind = filePreviewKind(contentType, sc.filename, sc.size)
          const hasPreview = sc.size > 0 && (panelPreviews(kind) || kind.imageFormat !== null)
          const url = sidecarUrl(b.id, sc.key)
          return (
            <InfoCard
              key={sc.key}
              labelWidth="w-28"
              title={
                <>
                  <FileTypeIcon contentType={contentType} filename={sc.filename} className="size-4 shrink-0 self-center text-muted-foreground" />
                  <span className="truncate font-mono">{sc.key}</span>
                </>
              }
              note={formatBytes(sc.size)}
              actions={
                canWrite && (
                  <>
                    <Button type="button" variant="ghost" size="xs" onClick={() => setPreviewKey(sc.key)}>
                      <EyeIcon />
                      {hasPreview ? "Preview" : "Inspect"}
                    </Button>
                    <Button
                      variant="ghost"
                      size="xs"
                      nativeButton={false}
                      render={<a href={url} download={sc.filename} />}
                    >
                      <DownloadIcon />
                      Download
                    </Button>
                  </>
                )
              }
            >
              <LabelRow label="File">
                <span className="font-mono break-all">{sc.filename}</span>
              </LabelRow>
              <LabelRow label="Size">
                <span className="tabular-nums">{sc.size.toLocaleString("en-US")} bytes</span>
                {sc.size >= 1024 && <span className="text-muted-foreground tabular-nums"> · {formatBytes(sc.size)}</span>}
              </LabelRow>
              <LabelRow label="Type">
                <span className="font-mono break-all">{contentType}</span>
                {typeName && <span className="text-muted-foreground"> · {typeName}</span>}
              </LabelRow>
              <LabelRow label="SHA-256">
                <span className="flex min-w-0 items-center gap-1">
                  <code className="font-mono text-xs break-all">{sc.sha256}</code>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-xs"
                    className="shrink-0 text-muted-foreground hover:text-foreground"
                    title="Copy SHA-256"
                    aria-label={`Copy SHA-256 for ${sc.key}`}
                    onClick={() => void copyToClipboard(sc.sha256, "SHA-256")}
                  >
                    <CopyIcon />
                  </Button>
                </span>
              </LabelRow>
            </InfoCard>
          )
        })}
      </CardColumns>

      <FileViewDialog open={previewing !== null} title={previewing?.filename ?? ""} onClose={() => setPreviewKey(null)}>
        {(close) =>
          previewing && (
            <StoredFileView
              key={`${b.id}:${previewing.key}:${previewing.sha256}`}
              url={sidecarUrl(b.id, previewing.key)}
              name={previewing.filename}
              size={previewing.size}
              contentType={previewing.mediaType}
              sha256={previewing.sha256}
              end={close}
              extraRows={
                <LabelRow label="Key">
                  <span className="font-mono">{previewing.key}</span>
                </LabelRow>
              }
            />
          )
        }
      </FileViewDialog>
    </div>
  )
}
