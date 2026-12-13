import { DatabaseIcon, LoaderIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { InfoCard, LabelRow } from "@/components/ui/info-card"
import type { MinionTaskFieldsFragment } from "@/graphql/gql/graphql"
import { cn } from "@/lib/utils"
import { hkcuScopeFor, type RegWalkData } from "./reg-key"
import { FINISHED } from "./task-actions"

// A reg_walk task's view: where a registry walk or host-side search stands, as
// the minion last said. Its key listings go to the machine's registry browser
// as they come, so that is where what it saw is read.

export function RegWalkView({
  task: t,
  walk: w,
  onOpenInRegistryBrowser,
}: {
  task: MinionTaskFieldsFragment
  walk: RegWalkData
  /** Opens the walked/searched key (and its HKCU scope) in the machine's registry browser. */
  onOpenInRegistryBrowser?: (path: string, hkcuScope?: string) => void
}) {
  const running = !FINISHED.has(t.state)
  const n = (v: number) => v.toLocaleString("en-US")
  const unread = w.unread ?? 0
  const skipped = w.skipped ?? 0
  const scope = hkcuScopeFor(w.sid, w.user)
  const isSearch = w.matches !== undefined

  return (
    <div className="flex min-h-0 flex-1 items-start overflow-auto">
      <div className="flex w-full max-w-3xl flex-col gap-4 p-4">
        {onOpenInRegistryBrowser && (
          <div className="flex flex-wrap items-center gap-2">
            <Button onClick={() => onOpenInRegistryBrowser(w.root, scope)}>
              <DatabaseIcon />
              Open in Registry Browser
            </Button>
          </div>
        )}
        <InfoCard labelWidth="w-32">
          <LabelRow label={isSearch ? "Searched" : "Walked"}>
            <span className="font-mono text-xs break-all">{w.root}</span>
          </LabelRow>
          {(w.user || w.sid) && (
            <LabelRow label="HKCU user">
              <span className="font-mono text-xs break-all">
                {w.user ? (w.sid ? `${w.user} (${w.sid})` : w.user) : w.sid}
              </span>
            </LabelRow>
          )}
          <LabelRow label={isSearch ? "Keys scanned" : "Keys listed"}>
            <span className="tabular-nums">{n(w.keys)}</span>
          </LabelRow>
          <LabelRow label="Values">
            <span className="tabular-nums">{n(w.values)}</span>
          </LabelRow>
          {isSearch && (
            <LabelRow label="Matches">
              <span className={cn("tabular-nums", w.matches === 0 && "text-muted-foreground")}>{n(w.matches ?? 0)}</span>
            </LabelRow>
          )}
          <LabelRow label="Not read">
            <span className={cn("tabular-nums", unread === 0 && "text-muted-foreground")}>{n(unread)}</span>
            {unread > 0 && <span className="text-muted-foreground"> · not allowed, offline hive, or gone; a red lock in the registry browser</span>}
          </LabelRow>
          <LabelRow label="Not entered">
            <span className={cn("tabular-nums", skipped === 0 && "text-muted-foreground")}>{n(skipped)}</span>
            {skipped > 0 && <span className="text-muted-foreground"> · deeper than it went or past its limit</span>}
          </LabelRow>
          <LabelRow label={running ? "Reading" : "State"}>
            {running ? (
              w.current ? (
                <span className="flex min-w-0 items-start gap-1.5">
                  <LoaderIcon className="mt-0.5 size-3.5 shrink-0 animate-spin text-muted-foreground" />
                  <span className="font-mono text-xs break-all">{w.current}</span>
                </span>
              ) : (
                <span className="text-muted-foreground">starting…</span>
              )
            ) : t.state === "DONE" && t.ok !== false ? (
              <span className="text-emerald-600 dark:text-emerald-400">Done</span>
            ) : (
              <span className="text-red-600 dark:text-red-400">{t.state === "CANCELLED" || t.err === "cancelled" ? "Stopped" : (t.err ?? "Failed")}</span>
            )}
          </LabelRow>
        </InfoCard>
      </div>
    </div>
  )
}
