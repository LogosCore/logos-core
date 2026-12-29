import { useState } from "react"
import { DownloadIcon, FolderTreeIcon, LoaderIcon, RotateCwIcon } from "lucide-react"
import { initialDraft, type Draft } from "@/components/modules/management/field-values"
import { Button } from "@/components/ui/button"
import { InfoCard, LabelRow } from "@/components/ui/info-card"
import type { MinionTaskFieldsFragment } from "@/graphql/gql/graphql"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import { uploadTaskFile } from "@/lib/build-file-upload"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import type { ConsoleCommand } from "./command-bar"
import type { MassFileDownload } from "./mass-file-download"
import { ConnectionChoicesProvider } from "./session-connection-choices"
import { SessionCommandDialog } from "./session-command-dialog"
import { FINISHED } from "./task-actions"
import { useSessionConnectionChoices } from "./use-connection-choices"

const API_URL = import.meta.env.VITE_API_URL as string

// A mass_file_download task's view: where the collection stands, as the
// minion last said. Its kept files live in the task's Files tab and in the
// machine's file browser as each transfer completes.

export function MassFileDownloadView({
  task: t,
  progress: m,
  command,
  canWrite,
  onOpenInFileBrowser,
  onQueued,
}: {
  task: MinionTaskFieldsFragment
  progress: MassFileDownload
  command?: ConsoleCommand
  canWrite?: boolean
  /** Opens the walked root in the machine's file browser. */
  onOpenInFileBrowser?: (path: string) => void
  onQueued?: (task: MinionTaskFieldsFragment) => void
}) {
  const session = useMinionSession(t.sessionId).data?.minionSession
  const connections = useSessionConnectionChoices(t.sessionId)
  const [resuming, setResuming] = useState(false)
  const [resumeErr, setResumeErr] = useState<string | null>(null)
  const [resumeDrafts, setResumeDrafts] = useState<Record<string, Draft> | null>(null)
  const [resumeRun, setResumeRun] = useState(0)

  const running = !FINISHED.has(t.state)
  const canDownloadProgress = !running && m.downloaded > 0
  const supportsProgressFile = Boolean(command?.fields.some((f) => f.key === "progress_file" && f.type === "file"))
  const canResume = canDownloadProgress && Boolean(canWrite && command && session?.operationId && supportsProgressFile)
  const n = (v: number) => v.toLocaleString("en-US")
  const hasWalk = m.root !== undefined || m.folders > 0 || m.entries > 0 || m.unread > 0

  async function handleResume() {
    if (!command || !session?.operationId || resuming) return
    setResuming(true)
    setResumeErr(null)
    try {
      const url = `${API_URL}/minion-tasks/${encodeURIComponent(t.id)}/progress.txt`
      const res = await fetch(url, { credentials: "include" })
      if (!res.ok) {
        throw new Error(`Could not load progress file (HTTP ${res.status})`)
      }
      const blob = await res.blob()
      const file = new File([blob], `${t.command}-${t.id.slice(0, 8)}-progress.txt`, { type: "text/plain" })
      const uploaded = await uploadTaskFile(file, session.operationId)

      const origArgs = t.args && typeof t.args === "object" ? (t.args as Record<string, unknown>) : {}
      const drafts: Record<string, Draft> = {}
      for (const field of command.fields) {
        if (field.key === "progress_file") {
          drafts[field.key] = { kind: "file", id: uploaded.id }
          continue
        }
        // Skip previously uploaded input files/streams (cleaned up after task ends).
        if (field.type === "file" || field.type === "stream") {
          continue
        }
        if (origArgs[field.key] !== undefined && origArgs[field.key] !== null) {
          drafts[field.key] = initialDraft(field, origArgs[field.key], { secretAsText: true })
        }
      }
      setResumeDrafts(drafts)
      setResumeRun((k) => k + 1)
    } catch (e) {
      setResumeErr(e instanceof Error ? e.message : "Failed to prepare resume")
    } finally {
      setResuming(false)
    }
  }

  return (
    <div className="flex min-h-0 flex-1 items-start overflow-auto">
      <div className="flex w-full max-w-3xl flex-col gap-4 p-4">
        {((m.root && onOpenInFileBrowser) || canDownloadProgress || canResume) && (
          <div className="flex flex-wrap items-center gap-2">
            {m.root && onOpenInFileBrowser && (
              <Button onClick={() => onOpenInFileBrowser(m.root!)}>
                <FolderTreeIcon />
                Open in File Browser
              </Button>
            )}
            {canResume && (
              <Button
                variant="outline"
                disabled={resuming}
                title="Re-run this command with this task's progress file pre-attached so already downloaded files are skipped"
                onClick={() => void handleResume()}
              >
                {resuming ? <LoaderIcon className="animate-spin" /> : <RotateCwIcon />}
                Resume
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
        {resumeErr && <p className="text-xs text-red-600 dark:text-red-400">{resumeErr}</p>}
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
      {command && (
        <ConnectionChoicesProvider choices={connections}>
          <SessionCommandDialog
            sessionId={t.sessionId}
            command={command}
            open={resumeDrafts !== null}
            onOpenChange={(o) => {
              if (!o) setResumeDrafts(null)
            }}
            initialDrafts={resumeDrafts ?? undefined}
            formKey={`resume-${t.id}-${resumeRun}`}
            connections={connections}
            connKind={session?.connKind}
            onQueued={onQueued}
          />
        </ConnectionChoicesProvider>
      )}
    </div>
  )
}
