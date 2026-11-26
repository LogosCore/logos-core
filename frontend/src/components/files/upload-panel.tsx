import { LoaderIcon, RotateCcwIcon, XIcon } from "lucide-react"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import { Button } from "@/components/ui/button"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { uploadsSummary, type UploadItem } from "./upload-queue"

/**
 * The Files page's uploads above its list: each with its progress and the
 * group it goes into, one at a time in order; a failed one says why, to try
 * again or dismiss. Cancel stops one on its way, or takes a queued one out.
 */
export function UploadPanel({
  items,
  onCancel,
  onRetry,
}: {
  items: readonly UploadItem[]
  onCancel: (key: string) => void
  onRetry: (key: string) => void
}) {
  if (items.length === 0) return null
  const { left, failed, sent } = uploadsSummary(items)
  return (
    <div className="flex max-h-48 flex-none flex-col overflow-hidden rounded-lg border bg-card">
      <div className="flex items-center gap-2 border-b bg-muted/50 px-4 py-1.5 text-xs text-muted-foreground">
        {left > 0 && <LoaderIcon className="size-3.5 animate-spin" />}
        <span>
          {left > 0 && `Uploading ${left} file${left === 1 ? "" : "s"} · ${Math.floor(sent * 100)}%`}
          {left > 0 && failed > 0 && " · "}
          {failed > 0 && <span className="text-destructive">{failed} failed</span>}
        </span>
      </div>
      <ul className="min-h-0 overflow-y-auto">
        {items.map((u) => (
          <li key={u.key} className="grid grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)_auto] items-center gap-3 border-b px-4 py-1.5 text-sm last:border-b-0">
            <div className="flex min-w-0 items-baseline gap-2" title={`${u.name}, into ${u.target.name}`}>
              <FileTypeIcon contentType="" filename={u.name} className="size-4 shrink-0 self-center text-muted-foreground" />
              <span className="truncate">{u.name}</span>
              <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{formatBytes(u.size)}</span>
              <span className="min-w-0 truncate text-xs text-muted-foreground">→ {u.target.name}</span>
            </div>
            {u.state === "failed" ? (
              <span className="truncate text-xs text-destructive" title={u.error ?? undefined}>
                {u.error}
              </span>
            ) : (
              <div className="flex items-center gap-2">
                <div
                  className="h-1.5 flex-1 overflow-hidden rounded-full bg-muted"
                  role="progressbar"
                  aria-label={`${u.name} uploaded`}
                  aria-valuenow={Math.floor(u.sent * 100)}
                  aria-valuemin={0}
                  aria-valuemax={100}
                >
                  <div className={cn("h-full transition-[width]", u.state === "uploading" ? "bg-sky-500" : "bg-transparent")} style={{ width: `${u.sent * 100}%` }} />
                </div>
                <span className="w-16 shrink-0 text-right text-xs text-muted-foreground tabular-nums">
                  {u.state === "queued" ? "queued" : `${Math.floor(u.sent * 100)}%`}
                </span>
              </div>
            )}
            <div className="flex items-center gap-1">
              {u.state === "failed" && !u.tooLarge && (
                <Button variant="ghost" size="icon-xs" title="Try again" aria-label={`Upload ${u.name} again`} onClick={() => onRetry(u.key)}>
                  <RotateCcwIcon />
                </Button>
              )}
              <Button
                variant="ghost"
                size="icon-xs"
                title={u.state === "failed" ? "Dismiss" : "Cancel the upload"}
                aria-label={u.state === "failed" ? `Dismiss ${u.name}` : `Cancel uploading ${u.name}`}
                onClick={() => onCancel(u.key)}
              >
                <XIcon />
              </Button>
            </div>
          </li>
        ))}
      </ul>
    </div>
  )
}
