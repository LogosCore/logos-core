import { useState } from "react"
import { CopyIcon, DatabaseIcon, KeyRoundIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@/components/ui/context-menu"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { cn } from "@/lib/utils"
import { hkcuScopeFor, type RegUsersData } from "./reg-key"

// A reg_users task's view: the Windows host's user profiles and whether their
// HKCU hives are currently mounted in HKEY_USERS. Mirrors VolumesView.

export function RegUsersView({
  regUsers: { users },
  onOpenInRegistryBrowser,
}: {
  regUsers: RegUsersData
  /** Opens a user's HKCU root in the machine's registry browser. */
  onOpenInRegistryBrowser?: (path: string, hkcuScope?: string) => void
}) {
  const [menuFor, setMenuFor] = useState<string | null>(null)

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex items-center gap-1 border-b px-3 py-1 text-xs text-muted-foreground">
        {users.length} {users.length === 1 ? "user hive" : "user hives"}
      </div>
      <div className="min-h-0 flex-1 overflow-auto">
        {users.length === 0 ? (
          <p className="p-4 text-sm text-muted-foreground">The host reported no user profiles.</p>
        ) : (
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-left text-xs text-muted-foreground">
                <th className="px-3 py-1 font-medium">User</th>
                <th className="px-3 py-1 font-medium">SID</th>
                <th className="px-3 py-1 font-medium">Hive</th>
                <th className="px-3 py-1 font-medium">Profile path</th>
                {onOpenInRegistryBrowser && <th className="w-0 px-1 py-1" />}
              </tr>
            </thead>
            <tbody>
              {users.map((u) => {
                const scope = hkcuScopeFor(u.sid, u.user)
                return (
                  <ContextMenu key={u.sid} onOpenChange={(open) => setMenuFor(open ? u.sid : null)}>
                    <ContextMenuTrigger
                      render={
                        <tr
                          className={cn(
                            "border-b last:border-b-0 hover:bg-muted/40",
                            menuFor === u.sid && "bg-muted",
                          )}
                        />
                      }
                    >
                      <td className="max-w-0 min-w-44 px-3 py-1">
                        <span className="inline-flex max-w-full items-baseline gap-1.5">
                          <KeyRoundIcon className="size-3.5 shrink-0 self-center text-muted-foreground" />
                          <span className={cn("truncate", !u.user && "text-muted-foreground")} title={u.user ?? u.sid}>
                            {u.user || "—"}
                          </span>
                        </span>
                      </td>
                      <td className="px-3 py-1 font-mono text-xs whitespace-nowrap text-muted-foreground" title={u.sid}>
                        {u.sid}
                      </td>
                      <td className="px-3 py-1 whitespace-nowrap">
                        <span
                          className={cn(
                            "rounded px-1.5 py-0.5 text-xs",
                            u.loaded
                              ? "bg-emerald-500/15 text-emerald-700 dark:text-emerald-400"
                              : "bg-muted text-muted-foreground",
                          )}
                        >
                          {u.loaded ? "loaded" : "offline"}
                        </span>
                      </td>
                      <td
                        className="max-w-0 min-w-40 truncate px-3 py-1 font-mono text-xs text-muted-foreground"
                        title={u.profile_path}
                      >
                        {u.profile_path ?? ""}
                      </td>
                      {onOpenInRegistryBrowser && (
                        <td className="px-1 py-0.5">
                          <Button
                            variant="ghost"
                            size="icon-xs"
                            title={`Open HKCU · ${u.user || u.sid} in the Registry Browser`}
                            aria-label={`Open HKCU · ${u.user || u.sid} in the Registry Browser`}
                            onClick={() => onOpenInRegistryBrowser("HKCU", scope)}
                          >
                            <DatabaseIcon />
                          </Button>
                        </td>
                      )}
                    </ContextMenuTrigger>
                    <ContextMenuContent>
                      {onOpenInRegistryBrowser && (
                        <>
                          <ContextMenuItem onClick={() => onOpenInRegistryBrowser("HKCU", scope)}>
                            <DatabaseIcon />
                            Open in Registry Browser
                          </ContextMenuItem>
                          <ContextMenuSeparator />
                        </>
                      )}
                      <ContextMenuItem onClick={() => void copyToClipboard(u.sid, "SID")}>
                        <CopyIcon />
                        Copy SID
                      </ContextMenuItem>
                      {u.user && (
                        <ContextMenuItem onClick={() => void copyToClipboard(u.user!, "user")}>
                          <CopyIcon />
                          Copy user
                        </ContextMenuItem>
                      )}
                      {u.profile_path && (
                        <ContextMenuItem onClick={() => void copyToClipboard(u.profile_path!, "profile path")}>
                          <CopyIcon />
                          Copy profile path
                        </ContextMenuItem>
                      )}
                    </ContextMenuContent>
                  </ContextMenu>
                )
              })}
            </tbody>
          </table>
        )}
      </div>
    </div>
  )
}
