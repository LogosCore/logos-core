import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useDebounced } from "@/hooks/use-debounced"
import { InfinitePickerList } from "@/components/ui/infinite-picker-list"
import { MachineIcon } from "@/components/findings/machine-icon"
import { machineAddresses } from "@/components/findings/machine-address-utils"
import { useInfiniteMachines } from "@/graphql/hooks/machines"

/**
 * Searchable machine list with keyboard navigation and infinite scroll. Mirrors
 * {@link HashPickerList} so the wiki "Insert machine reference" picker reads
 * identically to the hash / credential ones. The search input is owned by the
 * caller. Each row shows the machine's own glyph (emoji / icon / OS-derived)
 * plus its first IP address for disambiguation.
 */
interface MachinePickerListProps {
  operationId: string
  search: string
  onSearchChange: (search: string) => void
  onPick: (machineId: string) => void
}

export function MachinePickerList({
  operationId,
  search,
  onSearchChange,
  onPick,
}: MachinePickerListProps) {
  const debounced = useDebounced(search.trim(), 180)
  const { data, isLoading, hasNextPage, fetchNextPage, isFetchingNextPage } =
    useInfiniteMachines({
      operationId,
      search: debounced || null,
      first: 20,
    })

  const machines = useConnectionNodes(data, (p) => p.machines)

  return (
    <InfinitePickerList
      items={machines}
      getKey={(m) => m.id}
      onPick={(m) => onPick(m.id)}
      search={search}
      onSearchChange={onSearchChange}
      resetKey={debounced}
      placeholder="Search machines by name or ID…"
      isLoading={isLoading}
      hasNextPage={hasNextPage}
      isFetchingNextPage={isFetchingNextPage}
      fetchNextPage={fetchNextPage}
      emptyMessage={
        debounced
          ? "No machines match this search."
          : "No machines in this operation yet."
      }
      renderItem={(m) => {
        const addr = machineAddresses(m)[0]
        return (
          <>
            <MachineIcon
              emoji={m.emoji}
              icon={m.icon}
              color={m.color}
              os={m.os}
              size={14}
              className="shrink-0 text-muted-foreground"
            />
            <span
              className="min-w-0 flex-1 truncate font-mono text-xs"
              title={m.hostname}
            >
              {m.hostname || "Unnamed machine"}
            </span>
            {addr ? (
              <span className="shrink-0 font-mono text-xs text-muted-foreground">
                {addr}
              </span>
            ) : m.machineKey ? (
              <span
                className="max-w-44 shrink-0 truncate font-mono text-[11px] text-muted-foreground"
                title={m.machineKey}
              >
                {m.machineKey}
              </span>
            ) : null}
          </>
        )
      }}
    />
  )
}
