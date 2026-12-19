import { CopyIcon, DownloadIcon, FileIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { InfoCard, NoteRow } from "@/components/ui/info-card"
import { sidecarUrl } from "@/lib/build-file-upload"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatBytes } from "@/lib/format-bytes"
import type { BuildRecord } from "@/components/builds/build-record"

/**
 * The build modal's Sidecars tab: companion files emitted alongside the main
 * artifact (for example a linker .map, debug symbols, or an obfuscation table)
 * for operators and runtime factory hooks.
 */
export function BuildSidecars({ build: b, canWrite }: { build: BuildRecord; canWrite: boolean }) {
  const sidecars = b.sidecars ?? []
  return (
    <div className="min-w-0 px-4 py-6">
      <div className="max-w-4xl">
        <InfoCard>
          {sidecars.length === 0 ? (
            <NoteRow>This build produced no sidecar files.</NoteRow>
          ) : (
            <div className="divide-y divide-border">
              {sidecars.map((sc) => (
                <div key={sc.key} className="flex flex-wrap items-start justify-between gap-3 px-4 py-3">
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <FileIcon className="size-4 shrink-0 text-muted-foreground" />
                      <span className="font-mono text-sm font-medium">{sc.key}</span>
                      <span className="truncate text-sm text-muted-foreground">{sc.filename}</span>
                    </div>
                    <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                      <span className="tabular-nums">{formatBytes(sc.size)}</span>
                      {sc.mediaType && <span className="font-mono">{sc.mediaType}</span>}
                      <span className="inline-flex min-w-0 items-center gap-1 font-mono">
                        <span className="truncate" title={sc.sha256}>
                          sha256:{sc.sha256.slice(0, 16)}…
                        </span>
                        <Button
                          variant="ghost"
                          size="icon"
                          className="size-5 text-muted-foreground hover:text-foreground"
                          title="Copy SHA-256"
                          aria-label={`Copy SHA-256 for ${sc.key}`}
                          onClick={() => void copyToClipboard(sc.sha256, "SHA-256 copied")}
                        >
                          <CopyIcon className="size-3" />
                        </Button>
                      </span>
                    </div>
                  </div>
                  {canWrite && (
                    <Button
                      variant="outline"
                      size="sm"
                      nativeButton={false}
                      render={<a href={sidecarUrl(b.id, sc.key)} download={sc.filename} />}
                    >
                      <DownloadIcon className="size-3.5" />
                      Download
                    </Button>
                  )}
                </div>
              ))}
            </div>
          )}
        </InfoCard>
      </div>
    </div>
  )
}
