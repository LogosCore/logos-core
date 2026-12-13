import { DatabaseIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { hkcuScopeFor, type RegWalkData } from "./reg-key"

export function RegWalkView({
  walk,
  running,
  onOpenInRegistryBrowser,
}: {
  walk: RegWalkData
  running: boolean
  onOpenInRegistryBrowser?: (path: string, hkcuScope?: string) => void
}) {
  const scope = hkcuScopeFor(walk.sid, walk.user)
  return (
    <div className="flex flex-col gap-2 p-3 text-xs">
      <div className="flex flex-wrap items-center gap-2">
        <span className="font-mono font-medium">{walk.root}</span>
        {(walk.user || walk.sid) && (
          <Badge variant="outline" className="font-mono text-[10px]" title={walk.sid}>
            {walk.user || walk.sid}
          </Badge>
        )}
        {onOpenInRegistryBrowser && (
          <Button variant="outline" size="xs" className="ml-auto" onClick={() => onOpenInRegistryBrowser(walk.root, scope)}>
            <DatabaseIcon className="size-3.5" />
            Open in Registry Browser
          </Button>
        )}
      </div>
      <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
        <div className="rounded border px-2.5 py-1.5">
          <div className="text-muted-foreground">Keys</div>
          <div className="font-mono text-sm font-medium tabular-nums">{walk.keys.toLocaleString()}</div>
        </div>
        <div className="rounded border px-2.5 py-1.5">
          <div className="text-muted-foreground">Values</div>
          <div className="font-mono text-sm font-medium tabular-nums">{walk.values.toLocaleString()}</div>
        </div>
        {walk.matches !== undefined && (
          <div className="rounded border px-2.5 py-1.5">
            <div className="text-muted-foreground">Matches</div>
            <div className="font-mono text-sm font-medium tabular-nums">{walk.matches.toLocaleString()}</div>
          </div>
        )}
        {walk.unread !== undefined && walk.unread > 0 && (
          <div className="rounded border px-2.5 py-1.5">
            <div className="text-muted-foreground">Unread</div>
            <div className="font-mono text-sm font-medium tabular-nums">{walk.unread.toLocaleString()}</div>
          </div>
        )}
        {walk.skipped !== undefined && walk.skipped > 0 && (
          <div className="rounded border px-2.5 py-1.5">
            <div className="text-muted-foreground">Skipped</div>
            <div className="font-mono text-sm font-medium tabular-nums">{walk.skipped.toLocaleString()}</div>
          </div>
        )}
      </div>
      {running && walk.current && (
        <div className="truncate font-mono text-muted-foreground">Reading: {walk.current}</div>
      )}
    </div>
  )
}
