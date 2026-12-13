import { useMemo, useState } from "react"
import { ArrowUpIcon, CopyIcon, DatabaseIcon, FolderIcon, FolderSearchIcon, RefreshCwIcon, SearchIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { commandsFor } from "./action-commands"
import type { ConsoleCommand } from "./command-bar"
import { formatRegValueData, hkcuScopeFor, regCrumbs, regTypeLabel, type RegKeyData } from "./reg-key"

export function RegKeyView({
  keyData,
  commands,
  ownCommand,
  canRun,
  running,
  onRun,
  onOpenInRegistryBrowser,
}: {
  keyData: RegKeyData
  commands: readonly ConsoleCommand[]
  ownCommand?: ConsoleCommand
  canRun: boolean
  running: boolean
  onRun: (commandId: string, args: Record<string, unknown>) => void
  onOpenInRegistryBrowser?: (path: string, hkcuScope?: string) => void
}) {
  const [search, setSearch] = useState("")
  const crumbs = useMemo(() => regCrumbs(keyData.path), [keyData.path])
  const listCmds = commandsFor(commands, "list_reg_key", ownCommand?.id)
  const walkCmds = commandsFor(commands, "walk_reg", ownCommand?.id)
  const searchCmds = commandsFor(commands, "search_reg", ownCommand?.id)
  const targetUser = keyData.sid || keyData.user || ""
  const targetScope = hkcuScopeFor(keyData.sid, keyData.user)

  const q = search.trim().toLowerCase()
  const subkeys = useMemo(
    () =>
      [...keyData.subkeys]
        .filter((sk) => !q || sk.name.toLowerCase().includes(q))
        .sort((a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: "base" })),
    [keyData.subkeys, q],
  )
  const values = useMemo(
    () =>
      [...keyData.values]
        .filter((v) => !q || (v.name || "(default)").toLowerCase().includes(q) || formatRegValueData(v.type, v.data).toLowerCase().includes(q))
        .sort((a, b) => {
          if (a.name === "" && b.name !== "") return -1
          if (a.name !== "" && b.name === "") return 1
          return a.name.localeCompare(b.name, undefined, { sensitivity: "base" })
        }),
    [keyData.values, q],
  )

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex flex-wrap items-center gap-1.5 border-b px-2.5 py-1.5 text-xs">
        <Button
          variant="ghost"
          size="icon-xs"
          disabled={!canRun || !keyData.parent || listCmds.length === 0 || running}
          title={keyData.parent ? `Up to ${keyData.parent}` : "At hive root"}
          onClick={() => keyData.parent && listCmds[0] && onRun(listCmds[0].id, { path: keyData.parent, user: targetUser })}
        >
          <ArrowUpIcon className="size-3.5" />
        </Button>
        <div className="flex min-w-0 flex-wrap items-center gap-0.5 font-mono">
          {crumbs.map((c, i) => (
            <span key={c.path} className="inline-flex items-center gap-0.5">
              {i > 0 && <span className="text-muted-foreground">\</span>}
              <button
                type="button"
                disabled={!canRun || listCmds.length === 0}
                onClick={() => listCmds[0] && onRun(listCmds[0].id, { path: c.path, user: targetUser })}
                className="rounded px-1 py-0.5 hover:bg-muted disabled:pointer-events-none"
              >
                {c.label}
              </button>
            </span>
          ))}
        </div>
        {(keyData.user || keyData.sid) && (
          <Badge variant="outline" className="font-mono text-[10px]" title={keyData.sid}>
            {keyData.user || keyData.sid}
          </Badge>
        )}
        <div className="ml-auto flex items-center gap-1">
          <div className="relative">
            <SearchIcon className="pointer-events-none absolute top-1.5 left-2 size-3 text-muted-foreground" />
            <Input
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Filter…"
              className="h-6 w-36 pl-6 text-xs"
            />
          </div>
          {listCmds.length > 0 && (
            <Button
              variant="ghost"
              size="xs"
              disabled={!canRun || running}
              onClick={() => onRun(listCmds[0].id, { path: keyData.path, user: targetUser })}
            >
              <RefreshCwIcon className={running ? "size-3.5 animate-spin" : "size-3.5"} />
              Refresh
            </Button>
          )}
          {walkCmds.length > 0 && (
            <Button
              variant="ghost"
              size="xs"
              disabled={!canRun || running}
              onClick={() => onRun(walkCmds[0].id, { path: keyData.path, user: targetUser })}
            >
              <FolderSearchIcon className="size-3.5" />
              Walk from here
            </Button>
          )}
          {searchCmds.length > 0 && (
            <Button
              variant="ghost"
              size="xs"
              disabled={!canRun || running}
              onClick={() => onRun(searchCmds[0].id, { path: keyData.path, query: "", user: targetUser })}
            >
              <SearchIcon className="size-3.5" />
              Search from here
            </Button>
          )}
          {onOpenInRegistryBrowser && (
            <Button
              variant="ghost"
              size="xs"
              title="Open in Registry Browser"
              onClick={() => onOpenInRegistryBrowser(keyData.path, targetScope)}
            >
              <DatabaseIcon className="size-3.5" />
              Open in Registry Browser
            </Button>
          )}
          <Button
            variant="ghost"
            size="icon-xs"
            title="Copy key path"
            onClick={() => void navigator.clipboard.writeText(keyData.path)}
          >
            <CopyIcon className="size-3.5" />
          </Button>
        </div>
      </div>

      <div className="min-h-0 flex-1 overflow-auto">
        {subkeys.length > 0 && (
          <div className="border-b">
            <div className="bg-muted/40 px-3 py-1 text-[11px] font-medium text-muted-foreground">
              Subkeys ({subkeys.length})
            </div>
            <div className="divide-y">
              {subkeys.map((sk) => {
                const childPath = `${keyData.path}\\${sk.name}`
                return (
                  <button
                    key={sk.name}
                    type="button"
                    disabled={!canRun || listCmds.length === 0}
                    onClick={() => listCmds[0] && onRun(listCmds[0].id, { path: childPath, user: targetUser })}
                    className="flex w-full items-center gap-2 px-3 py-1 text-left font-mono text-xs hover:bg-muted/50 disabled:pointer-events-none"
                  >
                    <FolderIcon className="size-3.5 shrink-0 text-amber-500" />
                    <span className="truncate">{sk.name}</span>
                  </button>
                )
              })}
            </div>
          </div>
        )}

        <div>
          <div className="bg-muted/40 px-3 py-1 text-[11px] font-medium text-muted-foreground">
            Values ({values.length})
          </div>
          {values.length === 0 ? (
            <p className="px-3 py-2 text-xs text-muted-foreground">No values.</p>
          ) : (
            <table className="w-full text-xs">
              <thead>
                <tr className="border-b text-left text-muted-foreground">
                  <th className="px-3 py-1 font-medium">Name</th>
                  <th className="px-3 py-1 font-medium">Type</th>
                  <th className="px-3 py-1 font-medium">Data</th>
                </tr>
              </thead>
              <tbody className="divide-y font-mono">
                {values.map((v) => (
                  <tr key={v.name || "__default__"} className="hover:bg-muted/40">
                    <td className="px-3 py-1 align-top">{v.name === "" ? <span className="text-muted-foreground italic">(Default)</span> : v.name}</td>
                    <td className="px-3 py-1 align-top text-muted-foreground">{regTypeLabel(v.type, v.raw_type)}</td>
                    <td className="px-3 py-1 align-top break-all">
                      {formatRegValueData(v.type, v.data)}
                      {v.truncated && (
                        <span className="ml-1.5 rounded bg-amber-500/15 px-1 py-0.5 text-[10px] text-amber-600 dark:text-amber-400">
                          truncated ({v.size ?? "?"} B)
                        </span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>
    </div>
  )
}
