import type { ReactNode } from "react"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import {
  CopyIcon,
  NetworkIcon,
  PencilIcon,
  RouteIcon,
  ServerIcon,
  TrashIcon,
} from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { MachineIcon } from "@/components/findings/machine-icon"
import { machineAddresses } from "@/components/findings/machine-address-utils"
import { osLabel } from "@/components/minion-sessions/os-icon"
import {
  VirtualizedDataTable,
  dataTableRowClass,
} from "@/components/ui/virtualized-data-table"
import { SortableHeader } from "@/components/ui/sortable-header"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import {
  ContextMenu,
  ContextMenuContent,
  ContextMenuItem,
  ContextMenuSeparator,
  ContextMenuTrigger,
} from "@/components/ui/context-menu"
import { useMachineStore, type MachineSort } from "@/stores/machines"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"

interface MachinesTableProps {
  machines: MachineFieldsFragment[]
  isLoading: boolean
  isFetchingNextPage: boolean
  hasNextPage: boolean
  fetchNextPage: () => void
  // Active column sort + change handler. The parent owns the state (it also
  // feeds the list query); the table only renders the sortable headers.
  sort: MachineSort
  onSortChange: (sort: MachineSort) => void
  // Distinguishes "your search matched nothing" from "this operation has no
  // machines yet" — the latter should nudge towards the Add button instead.
  hasActiveSearch: boolean
}

// The Machines tab is scoped-only, so there is no Operation column variant.
// Description sits next to OS because the two are read together and were,
// until it existed, written into one another.
const GRID_COLS = "grid-cols-[1.5fr_1.4fr_1.1fr_1.6fr_1.8fr_56px_56px_126px]"

// Cap inline IP badges so a many-homed machine can't blow up the row height;
// the full list lives in the cell's title tooltip.
const MAX_INLINE_IPS = 3

export function MachinesTable({
  machines,
  isLoading,
  isFetchingNextPage,
  hasNextPage,
  fetchNextPage,
  sort,
  onSortChange,
  hasActiveSearch,
}: MachinesTableProps) {
  const openEdit = useMachineStore((s) => s.openEditDialog)

  return (
    <VirtualizedDataTable
      items={machines}
      isLoading={isLoading}
      isFetchingNextPage={isFetchingNextPage}
      hasNextPage={hasNextPage}
      fetchNextPage={fetchNextPage}
      gridCols={GRID_COLS}
      entityNoun="machines"
      header={
        <>
          <SortableHeader
            label="Hostname"
            field="HOSTNAME"
            sort={sort}
            onSortChange={onSortChange}
          />
          <div>Machine ID</div>
          <SortableHeader
            label="OS"
            field="OS"
            sort={sort}
            onSortChange={onSortChange}
          />
          <div>Description</div>
          <div>IP addresses</div>
          <div className="text-center" title="Interfaces">
            <NetworkIcon className="mx-auto size-3.5" />
          </div>
          <div className="text-center" title="Routes">
            <RouteIcon className="mx-auto size-3.5" />
          </div>
          <SortableHeader
            label="Created"
            field="CREATED_AT"
            sort={sort}
            onSortChange={onSortChange}
            initialDirection="DESC"
          />
        </>
      }
      emptyState={
        <>
          <ServerIcon className="size-8 opacity-50" />
          <p className="text-sm">
            {hasActiveSearch
              ? "No machines match this search."
              : "No machines yet. Sessions add machines automatically, or add one manually."}
          </p>
        </>
      }
      renderRow={(m) => {
        const ips = machineAddresses(m)
        return (
          <MachineRowContextMenu machine={m}>
            <button
              type="button"
              onClick={() => openEdit(m)}
              className={dataTableRowClass(GRID_COLS, "cursor-pointer")}
            >
              <div
                className="flex min-w-0 items-center gap-1.5"
                title={m.hostname}
              >
                <MachineIcon
                  emoji={m.emoji}
                  icon={m.icon}
                  color={m.color}
                  os={m.os}
                  size={14}
                  className="text-muted-foreground"
                />
                <span className="truncate font-mono text-xs">
                  {m.hostname}
                </span>
              </div>
              <div
                className="truncate font-mono text-xs text-muted-foreground"
                title={m.machineKey ?? "Manual entry"}
              >
                {m.machineKey || (
                  <span className="font-sans italic text-muted-foreground/70">
                    manual
                  </span>
                )}
              </div>
              <div className="truncate text-muted-foreground" title={m.os}>
                {osLabel(m.os) || "—"}
              </div>
              <div
                className="truncate text-muted-foreground"
                title={m.description}
              >
                {m.description || "—"}
              </div>
              <div
                className="flex flex-wrap gap-1 overflow-hidden"
                title={ips.join("\n")}
              >
                {ips.length === 0 ? (
                  <span className="text-muted-foreground">—</span>
                ) : (
                  ips.slice(0, MAX_INLINE_IPS).map((ip) => (
                    <Badge key={ip} variant="secondary" className="font-mono">
                      {ip}
                    </Badge>
                  ))
                )}
                {ips.length > MAX_INLINE_IPS && (
                  <Badge variant="ghost">+{ips.length - MAX_INLINE_IPS}</Badge>
                )}
              </div>
              <div className="text-center text-muted-foreground">
                {m.interfaces.length || "—"}
              </div>
              <div className="text-center text-muted-foreground">
                {m.routes.length || "—"}
              </div>
              <div className="text-muted-foreground">
                <FormattedDateTimeText date={m.createdAt} />
              </div>
            </button>
          </MachineRowContextMenu>
        )
      }}
    />
  )
}

// Right-click menu for a machines row. Local to the table — only four flat
// items, nothing else consumes it (unlike HashRowContextMenu, which the wiki
// hash chip reuses).
function MachineRowContextMenu({
  machine,
  children,
}: {
  machine: MachineFieldsFragment
  children: ReactNode
}) {
  const openEdit = useMachineStore((s) => s.openEditDialog)
  const openDelete = useMachineStore((s) => s.openDeleteDialog)

  return (
    <ContextMenu>
      <ContextMenuTrigger>{children}</ContextMenuTrigger>
      <ContextMenuContent>
        <ContextMenuItem onClick={() => copyToClipboard(machine.hostname, "hostname")}>
          <CopyIcon className="size-4" />
          Copy hostname
        </ContextMenuItem>
        {machine.machineKey && (
          <ContextMenuItem
            onClick={() => copyToClipboard(machine.machineKey!, "machine ID")}
          >
            <CopyIcon className="size-4" />
            Copy machine ID
          </ContextMenuItem>
        )}
        <ContextMenuItem
          onClick={() => copyToClipboard(machineAddresses(machine).join("\n"), "IP addresses")}
        >
          <CopyIcon className="size-4" />
          Copy IP addresses
        </ContextMenuItem>

        <ContextMenuSeparator />

        <ContextMenuItem onClick={() => openEdit(machine)}>
          <PencilIcon className="size-4" />
          Edit
        </ContextMenuItem>
        <ContextMenuItem variant="destructive" onClick={() => openDelete(machine)}>
          <TrashIcon className="size-4" />
          Delete
        </ContextMenuItem>
      </ContextMenuContent>
    </ContextMenu>
  )
}
