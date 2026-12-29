import { DownloadIcon, FolderTreeIcon, LoaderIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { InfoCard, LabelRow } from "@/components/ui/info-card"
import type { MinionTaskFieldsFragment } from "@/graphql/gql/graphql"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import type { MassFileDownload } from "./mass-file-download"
import { FINISHED } from "./task-actions"

const API_URL = import.meta.env.VITE_API_URL as string

// A mass_file_download task's view: where the collection stands, as the
// minion last said. Its kept files live in the task's Files tab and in the
// machine's file browser as each transfer completes.

export function MassFileDownloadView({
  task: t,
  progress: m,
  onOpenInFileBrowser,
}: {
  task: MinionTaskFieldsFragment
  progress: MassFileDownload
  /** Opens the walked root in the machine's file browser. */
  onOpenInFileBrowser?: (path: string) => void
}) {
  const running = !FINISHED.has(t.state)
  const canDownloadProgress = !running && m.downloaded > 0
  const n = (v: number) => v.toLocaleString("en-US")
  const hasWalk = m.root !== undefined || m.folders > 0 || m.entries > 0 || m.unread > 0
  return (
    <div className="flex min-h-0 flex-1 items-start overflow-auto">
      <div className="flex w-full max-w-3xl flex-col gap-4 p-4">
        {((m.root && onOpenInFileBrowser) || canDownloadProgress) && (
          <div className="flex flex-wrap items-center gap-2">
            {m.root && onOpenInFileBrowser && (
              <Button onClick={() => onOpenInFileBrowser(m.root!)}>
                <FolderTreeIcon />
                Open in File Browser
              </Button>
            )}
            {canDownloadProgress && (
              <Button
                variant="outline"
                title="Download the list of successfully downloaded file paths to resume an interrupted mass_download"
                render={<a href={`${API_URL}/minion-tasks/${encodeURIComponent(t.id)}/progress.txt`} download />}
              >
                <DownloadIcon />
                Download progress
              </Button>
            )}
          </div>
        )}
        <InfoCard labelWidth="w-32">
          {m.root && (
            <LabelRow label="Walked">
              <span className="font-mono text-xs break-all">{m.root}</span>
            </LabelRow>
          )}
          <LabelRow label="Matched">
            <span className="tabular-nums">{n(m.matched)}</span>
          </LabelRow>
          <LabelRow label="Downloaded">
            <span className="tabular-nums">{n(m.downloaded)}</span>
            <span className="text-muted-foreground tabular-nums"> · {formatBytes(m.bytes)}</span>
          </LabelRow>
          <LabelRow label="Failed">
            <span className={cn("tabular-nums", m.failed === 0 ? "text-muted-foreground" : "text-red-600 dark:text-red-400")}>
              {n(m.failed)}
            </span>
          </LabelRow>
          <LabelRow label="Skipped">
            <span className={cn("tabular-nums", m.skipped === 0 && "text-muted-foreground")}>{n(m.skipped)}</span>
          </LabelRow>
          {hasWalk && (
            <>
              <LabelRow label="Folders visited">
                <span className="tabular-nums">{n(m.folders)}</span>
              </LabelRow>
              <LabelRow label="Entries">
                <span className="tabular-nums">{n(m.entries)}</span>
              </LabelRow>
              <LabelRow label="Not read">
                <span className={cn("tabular-nums", m.unread === 0 && "text-muted-foreground")}>{n(m.unread)}</span>
              </LabelRow>
            </>
          )}
          <LabelRow label={running ? "Current" : "State"}>
            {running ? (
              m.current ? (
                <span className="flex min-w-0 items-start gap-1.5">
                  <LoaderIcon className="mt-0.5 size-3.5 shrink-0 animate-spin text-muted-foreground" />
                  <span className="font-mono text-xs break-all">{m.current}</span>
                </span>
              ) : (
                <span className="text-muted-foreground">starting…</span>
              )
            ) : t.state === "DONE" && t.ok !== false ? (
              <span className="text-emerald-600 dark:text-emerald-400">Done</span>
            ) : (
              <span className="text-red-600 dark:text-red-400">
                {t.state === "CANCELLED" || t.err === "cancelled" ? "Stopped" : (t.err ?? "Failed")}
              </span>
            )}
          </LabelRow>
        </InfoCard>
      </div>
    </div>
  )
}
