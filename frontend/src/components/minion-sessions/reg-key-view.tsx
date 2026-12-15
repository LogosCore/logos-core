import { useMemo, useState } from "react"
import { TableVirtuoso, type TableComponents } from "react-virtuoso"
import {
  ArrowUpIcon,
  ChevronRightIcon,
  CopyIcon,
  DatabaseIcon,
  FolderIcon,
  FolderOpenIcon,
  FootprintsIcon,
  KeyRoundIcon,
  RefreshCwIcon,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@/components/ui/context-menu"
import { SearchInput } from "@/components/ui/search-input"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatBytes } from "@/lib/format-bytes"
import { formatDateTime } from "@/lib/date-format"
import { cn } from "@/lib/utils"
import { ActionButton } from "./action-button"
import { commandsFor } from "./action-commands"
import { ActionItem, type MenuCommand } from "./action-menu"
import type { ConsoleCommand } from "./command-bar"
import {
  formatRegValueData,
  hkcuScopeFor,
  regCrumbs,
  regTypeLabel,
  type RegKeyData,
  type RegSubkeyData,
  type RegValueData,
} from "./reg-key"
import { RegValueDataCell, RegValueDialog, RegValueMenuItems, type RegValueSummary } from "./reg-value-view"

// A reg_key task's view: mirrors DirListingView — path crumbs, up, inline
// filter, compact icon actions, and a single virtualized table (subkeys first,
// then (Default) and values) with a context menu on every row.

type RegRow =
  | { kind: "subkey"; id: string; subkey: RegSubkeyData; path: string }
  | { kind: "value"; id: string; value: RegValueData; synthetic?: boolean }

interface RegRowContext {
  keyPath: string
  menuFor: string | null
  setMenuFor: (id: string | null) => void
  canRun: boolean
  targetUser: string
  listCommands: readonly MenuCommand[]
  walkCommands: readonly MenuCommand[]
  onRun: (commandId: string, args: Record<string, unknown>) => void
  onViewValue: (value: RegValueSummary) => void
}

function toValueSummary(keyPath: string, row: Extract<RegRow, { kind: "value" }>): RegValueSummary {
  const v = row.value
  return {
    keyPath,
    name: v.name,
    type: v.type,
    rawType: v.raw_type,
    size: v.size,
    data: v.data,
    truncated: v.truncated,
    synthetic: row.synthetic,
  }
}

const REG_TABLE: TableComponents<RegRow, RegRowContext> = {
  Table: (props) => <table {...props} className="w-full text-sm" />,
  TableRow: ({ item: row, context, children, ...props }) => (
    <ContextMenu onOpenChange={(open) => context.setMenuFor(open ? row.id : null)}>
      <ContextMenuTrigger
        render={
          <tr
            {...props}
            className={cn(
              "border-b last:border-b-0 hover:bg-muted/40",
              ((row.kind === "subkey" && context.canRun && context.listCommands.length > 0) ||
                (row.kind === "value" && !row.synthetic)) &&
                "cursor-pointer",
              context.menuFor === row.id && "bg-muted",
            )}
            onDoubleClick={() => {
              if (row.kind === "subkey" && context.canRun && context.listCommands.length > 0) {
                context.onRun(context.listCommands[0].id, { path: row.path, user: context.targetUser })
              } else if (row.kind === "value" && !row.synthetic) {
                context.onViewValue(toValueSummary(context.keyPath, row))
              }
            }}
          />
        }
      >
        {children}
      </ContextMenuTrigger>
      <ContextMenuContent>
        <RegRowMenu row={row} c={context} />
      </ContextMenuContent>
    </ContextMenu>
  ),
}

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
  const [menuFor, setMenuFor] = useState<string | null>(null)
  const [viewingValue, setViewingValue] = useState<RegValueSummary | null>(null)
  const crumbs = useMemo(() => regCrumbs(keyData.path), [keyData.path])
  const listCommands = commandsFor(commands, "list_reg_key", ownCommand?.id)
  const walkCommands = commandsFor(commands, "walk_reg", ownCommand?.id)
  const targetUser = keyData.sid || keyData.user || ""
  const targetScope = hkcuScopeFor(keyData.sid, keyData.user)

  const allRows = useMemo<RegRow[]>(() => {
    const subkeys = [...keyData.subkeys]
      .sort((a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: "base" }))
      .map<RegRow>((sk) => ({
        kind: "subkey",
        id: `k:${sk.name.toLowerCase()}`,
        subkey: sk,
        path: `${keyData.path}\\${sk.name}`,
      }))
    const values = [...keyData.values]
      .sort((a, b) => {
        if (a.name === "" && b.name !== "") return -1
        if (a.name !== "" && b.name === "") return 1
        return a.name.localeCompare(b.name, undefined, { sensitivity: "base" })
      })
      .map<RegRow>((v) => ({
        kind: "value",
        id: `v:${v.name.toLowerCase()}`,
        value: v,
      }))
    if (!keyData.values.some((v) => v.name === "")) {
      values.unshift({
        kind: "value",
        id: "v:",
        value: { name: "", type: "sz" },
        synthetic: true,
      })
    }
    return [...subkeys, ...values]
  }, [keyData.path, keyData.subkeys, keyData.values])

  const q = search.trim().toLowerCase()
  const rows = useMemo(() => {
    if (!q) return allRows
    return allRows.filter((row) => {
      if (row.kind === "subkey") return row.subkey.name.toLowerCase().includes(q)
      const v = row.value
      return (
        (v.name || "(default)").toLowerCase().includes(q) ||
        regTypeLabel(v.type, v.raw_type).toLowerCase().includes(q) ||
        (row.synthetic ? "(value not set)" : formatRegValueData(v.type, v.data)).toLowerCase().includes(q)
      )
    })
  }, [allRows, q])

  const context: RegRowContext = {
    keyPath: keyData.path,
    menuFor,
    setMenuFor,
    canRun,
    targetUser,
    listCommands,
    walkCommands,
    onRun,
    onViewValue: setViewingValue,
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex items-center gap-1 border-b px-2 py-1">
        <Button
          variant="ghost"
          size="icon-xs"
          title={keyData.parent ? `Up: ${keyData.parent}` : "At the hive root"}
          aria-label="Up"
          disabled={!canRun || !keyData.parent || listCommands.length === 0 || running}
          onClick={() => keyData.parent && listCommands[0] && onRun(listCommands[0].id, { path: keyData.parent, user: targetUser })}
        >
          <ArrowUpIcon />
        </Button>
        <nav
          aria-label="Key path"
          className="flex min-w-0 flex-1 items-center overflow-x-auto font-mono text-xs [scrollbar-width:thin]"
        >
          {crumbs.map((c, i) => (
            <span key={c.path} className="flex shrink-0 items-center">
              {i > 0 && <ChevronRightIcon className="size-3 text-muted-foreground" />}
              {i === crumbs.length - 1 || !canRun || listCommands.length === 0 ? (
                <span className={cn("px-1 py-0.5", i === crumbs.length - 1 && "font-semibold")}>{c.label}</span>
              ) : (
                <button
                  type="button"
                  className="cursor-pointer rounded px-1 py-0.5 hover:bg-muted"
                  title={`Open ${c.path}`}
                  onClick={() => onRun(listCommands[0].id, { path: c.path, user: targetUser })}
                >
                  {c.label}
                </button>
              )}
            </span>
          ))}
        </nav>
        {(keyData.user || keyData.sid) && (
          <span
            className="shrink-0 rounded bg-muted px-1.5 py-0.5 font-mono text-xs text-muted-foreground"
            title={keyData.sid}
          >
            {keyData.user || keyData.sid}
          </span>
        )}
        <span className="shrink-0 px-1 text-xs text-muted-foreground tabular-nums">
          {q
            ? `${rows.length} of ${allRows.length}`
            : `${allRows.length} ${allRows.length === 1 ? "entry" : "entries"}`}
        </span>
        <SearchInput
          value={search}
          onValueChange={setSearch}
          placeholder="Filter"
          title="Filter subkeys and values in this listing"
          className="relative w-36"
          inputClassName={cn("h-6 pl-8 text-xs", search && "pr-7")}
        />
        {canRun && walkCommands.length > 0 && (
          <ActionButton
            icon={<FootprintsIcon />}
            label="Walk from here"
            title={`Walk ${keyData.path} and keys under it into the snapshot`}
            commands={walkCommands}
            disabled={running}
            onRun={(id) => onRun(id, { path: keyData.path, user: targetUser })}
          />
        )}
        {canRun && listCommands.length > 0 && (
          <Button
            variant="ghost"
            size="icon-xs"
            title={`Refresh ${keyData.path}`}
            aria-label="Refresh"
            disabled={running}
            onClick={() => onRun(listCommands[0].id, { path: keyData.path, user: targetUser })}
          >
            <RefreshCwIcon className={cn(running && "animate-spin")} />
          </Button>
        )}
        {onOpenInRegistryBrowser && (
          <Button
            variant="ghost"
            size="icon-xs"
            title="Open in Registry Browser: the machine's registry, as its sessions have seen it"
            aria-label="Open in Registry Browser"
            onClick={() => onOpenInRegistryBrowser(keyData.path, targetScope)}
          >
            <DatabaseIcon />
          </Button>
        )}
        <Button
          variant="ghost"
          size="icon-xs"
          title="Copy key path"
          aria-label="Copy key path"
          onClick={() => void copyToClipboard(keyData.path, "key path")}
        >
          <CopyIcon />
        </Button>
      </div>

      {rows.length === 0 ? (
        <p className="px-3 py-2 text-sm text-muted-foreground">
          {allRows.length === 0 ? "The key has no subkeys or values." : "Nothing matches that filter."}
        </p>
      ) : (
        <TableVirtuoso
          className="min-h-0 flex-1"
          style={{ height: "100%" }}
          data={rows}
          context={context}
          components={REG_TABLE}
          computeItemKey={(_, row) => row.id}
          fixedHeaderContent={() => (
            <tr className="border-b bg-background text-left text-xs text-muted-foreground">
              <th className="px-3 py-1 font-medium">Name</th>
              <th className="px-3 py-1 font-medium">Type</th>
              <th className="px-3 py-1 font-medium">Data</th>
              <th className="px-3 py-1 text-right font-medium">Size</th>
            </tr>
          )}
          itemContent={(_, row) => <RegRowCells keyPath={keyData.path} row={row} />}
        />
      )}

      <RegValueDialog value={viewingValue} onClose={() => setViewingValue(null)} />
    </div>
  )
}

function RegRowCells({ keyPath, row }: { keyPath: string; row: RegRow }) {
  if (row.kind === "subkey") {
    return (
      <>
        <td className="max-w-0 min-w-44 truncate px-3 py-1">
          <span className="inline-flex max-w-full items-baseline gap-1.5">
            <FolderIcon className="size-3.5 shrink-0 self-center text-amber-600 dark:text-amber-400" />
            <span className="truncate" title={row.subkey.name}>
              {row.subkey.name}
            </span>
          </span>
        </td>
        <td className="px-3 py-1 font-mono text-xs whitespace-nowrap text-muted-foreground">Key</td>
        <td className="px-3 py-1 text-xs whitespace-nowrap text-muted-foreground tabular-nums">
          {row.subkey.modified !== undefined ? formatDateTime(row.subkey.modified * 1000) : ""}
        </td>
        <td className="px-3 py-1 text-right whitespace-nowrap text-muted-foreground" />
      </>
    )
  }
  const v = row.value
  const summary = toValueSummary(keyPath, row)
  return (
    <>
      <td className="max-w-0 min-w-44 truncate px-3 py-1">
        <span className="inline-flex max-w-full items-baseline gap-1.5">
          <KeyRoundIcon className="size-3.5 shrink-0 self-center text-muted-foreground" />
          <span
            className={cn("truncate", v.name === "" && "text-muted-foreground italic")}
            title={v.name || "(Default)"}
          >
            {v.name === "" ? "(Default)" : v.name}
          </span>
        </span>
      </td>
      <td className="px-3 py-1 font-mono text-xs whitespace-nowrap text-muted-foreground">
        {regTypeLabel(v.type, v.raw_type)}
      </td>
      <td className="w-full max-w-0 px-3 py-1">
        <RegValueDataCell value={summary} />
      </td>
      <td className="px-3 py-1 text-right whitespace-nowrap text-muted-foreground tabular-nums">
        {v.size !== undefined ? formatBytes(v.size) : ""}
      </td>
    </>
  )
}

function RegRowMenu({ row, c }: { row: RegRow; c: RegRowContext }) {
  if (row.kind === "subkey") {
    return (
      <>
        {c.canRun && c.listCommands.length > 0 && (
          <ActionItem
            label="List key"
            icon={<FolderOpenIcon />}
            commands={c.listCommands}
            onRun={(id) => c.onRun(id, { path: row.path, user: c.targetUser })}
          />
        )}
        {c.canRun && c.walkCommands.length > 0 && (
          <ActionItem
            label="Walk from here"
            icon={<FootprintsIcon />}
            commands={c.walkCommands}
            onRun={(id) => c.onRun(id, { path: row.path, user: c.targetUser })}
          />
        )}
        {c.canRun && (c.listCommands.length > 0 || c.walkCommands.length > 0) && <ContextMenuSeparator />}
        <ContextMenuItem onClick={() => void copyToClipboard(row.path, "key path")}>
          <CopyIcon />
          Copy key path
        </ContextMenuItem>
        <ContextMenuItem onClick={() => void copyToClipboard(row.subkey.name, "key name")}>
          <CopyIcon />
          Copy name
        </ContextMenuItem>
      </>
    )
  }
  const summary = toValueSummary(c.keyPath, row)
  return <RegValueMenuItems value={summary} onView={() => c.onViewValue(summary)} />
}
