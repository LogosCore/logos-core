import type { ReactNode } from "react"
import { BanIcon, TriangleAlertIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { cn } from "@/lib/utils"
import type { BuildRecord } from "@/components/builds/build-record"

// The pieces the build modal's tabs are laid out with (build-details.tsx).

/**
 * A titled card; aside goes beside the title (the build's state, by the
 * pipeline), className onto the card (the pipeline's dotted canvas).
 */
export function Section({
  title,
  aside,
  className,
  children,
}: {
  title: string
  aside?: ReactNode
  className?: string
  children: ReactNode
}) {
  return (
    <section className="shrink-0">
      <div className="mb-1 flex min-h-5 items-center gap-2">
        <h2 className="text-xs font-medium uppercase tracking-wide text-muted-foreground">{title}</h2>
        {aside}
      </div>
      <div className={cn("rounded-xl border bg-card px-4", className)}>{children}</div>
    </section>
  )
}

/**
 * What went wrong, and what the factory warns about with its result: on
 * the Overview tab, where a finished build opens, so they are read before
 * the minion is used, and on the Pipeline tab by the stages.
 */
export function BuildNotices({ build: b, onAllowNewSessions }: { build: BuildRecord; onAllowNewSessions?: () => void }) {
  const sessionsOff = !b.allowNewSessions && b.kind !== "bundle"
  if (!b.error && b.warnings.length === 0 && !sessionsOff) return null
  return (
    <div className="flex shrink-0 flex-col gap-3">
      {sessionsOff && (
        <div className="flex items-center justify-between gap-3 rounded-md bg-amber-500/10 p-3 text-sm text-amber-800 dark:text-amber-300">
          <div className="flex items-start gap-2">
            <BanIcon aria-hidden className="mt-0.5 size-4 shrink-0" />
            <div>New sessions from this build are turned off. Open sessions keep running.</div>
          </div>
          {onAllowNewSessions && (
            <Button variant="outline" size="xs" className="shrink-0" onClick={onAllowNewSessions}>
              Allow new sessions
            </Button>
          )}
        </div>
      )}
      {b.error && (
        <div className="flex items-start gap-2 rounded-md bg-destructive/15 p-3 text-sm text-destructive">
          <TriangleAlertIcon className="mt-0.5 size-4 shrink-0" />
          <div>
            <code className="font-mono font-medium">{b.error.code}</code>: {b.error.message}
          </div>
        </div>
      )}
      {b.warnings.length > 0 && (
        <div className="flex items-start gap-2 rounded-md bg-amber-500/10 p-3 text-sm text-amber-800 dark:text-amber-300">
          <TriangleAlertIcon aria-hidden className="mt-0.5 size-4 shrink-0" />
          <div className="flex min-w-0 flex-col gap-1">
            <p className="font-medium">Warnings</p>
            <ul className="list-inside list-disc">
              {b.warnings.map((w) => (
                <li key={w}>{w}</li>
              ))}
            </ul>
          </div>
        </div>
      )}
    </div>
  )
}
