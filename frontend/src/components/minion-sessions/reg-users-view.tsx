import { DatabaseIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { hkcuScopeFor, type RegUsersData } from "./reg-key"

export function RegUsersView({
  regUsers,
  onOpenInRegistryBrowser,
}: {
  regUsers: RegUsersData
  onOpenInRegistryBrowser?: (path: string, hkcuScope?: string) => void
}) {
  if (regUsers.users.length === 0) {
    return <p className="p-3 text-xs text-muted-foreground">No user profiles reported.</p>
  }
  return (
    <div className="overflow-auto">
      <table className="w-full border-collapse text-xs">
        <thead>
          <tr className="border-b bg-muted/40 text-left text-muted-foreground">
            <th className="px-3 py-1.5 font-medium">User</th>
            <th className="px-3 py-1.5 font-medium">SID</th>
            <th className="px-3 py-1.5 font-medium">Hive</th>
            <th className="px-3 py-1.5 font-medium">Profile path</th>
            {onOpenInRegistryBrowser && <th className="px-3 py-1.5 font-medium" />}
          </tr>
        </thead>
        <tbody>
          {regUsers.users.map((u) => (
            <tr key={u.sid} className="border-b last:border-b-0 hover:bg-muted/30">
              <td className="px-3 py-1.5 font-medium">{u.user || "—"}</td>
              <td className="px-3 py-1.5 font-mono text-muted-foreground">{u.sid}</td>
              <td className="px-3 py-1.5">
                <Badge variant={u.loaded ? "secondary" : "outline"} className="text-[10px]">
                  {u.loaded ? "loaded" : "offline"}
                </Badge>
              </td>
              <td className="px-3 py-1.5 font-mono text-muted-foreground">{u.profile_path || "—"}</td>
              {onOpenInRegistryBrowser && (
                <td className="px-3 py-1.5 text-right">
                  <Button
                    variant="ghost"
                    size="xs"
                    onClick={() => onOpenInRegistryBrowser("HKCU", hkcuScopeFor(u.sid, u.user))}
                  >
                    <DatabaseIcon className="size-3.5" />
                    Open in Registry Browser
                  </Button>
                </td>
              )}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
