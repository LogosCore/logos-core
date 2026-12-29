import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useDebounced } from "@/hooks/use-debounced"
import { InfinitePickerList } from "@/components/ui/infinite-picker-list"
import { HostIcon } from "@/components/findings/host-icon"
import { hostAddresses } from "@/components/findings/host-address-utils"
import { useInfiniteHosts } from "@/graphql/hooks/hosts"

/**
 * Searchable host list with keyboard navigation and infinite scroll. Mirrors
 * {@link HashPickerList} so the wiki "Insert host reference" picker reads
 * identically to the hash / credential ones. The search input is owned by the
 * caller. Each row shows the host's own glyph (emoji / icon / OS-derived) plus
 * its first IP address for disambiguation.
 */
interface HostPickerListProps {
  operationId: string
  search: string
  onSearchChange: (search: string) => void
  onPick: (hostId: string) => void
}

export function HostPickerList({
  operationId,
  search,
  onSearchChange,
  onPick,
}: HostPickerListProps) {
  const debounced = useDebounced(search.trim(), 180)
  const { data, isLoading, hasNextPage, fetchNextPage, isFetchingNextPage } =
    useInfiniteHosts({
      operationId,
      search: debounced || null,
      first: 20,
    })

  const hosts = useConnectionNodes(data, (p) => p.hosts)

  return (
    <InfinitePickerList
      items={hosts}
      getKey={(h) => h.id}
      onPick={(h) => onPick(h.id)}
      search={search}
      onSearchChange={onSearchChange}
      resetKey={debounced}
      placeholder="Search hosts by name…"
      isLoading={isLoading}
      hasNextPage={hasNextPage}
      isFetchingNextPage={isFetchingNextPage}
      fetchNextPage={fetchNextPage}
      emptyMessage={
        debounced
          ? "No hosts match this search."
          : "No hosts in this operation yet."
      }
      renderItem={(h) => {
        const addr = hostAddresses(h)[0]
        return (
          <>
            <HostIcon
              emoji={h.emoji}
              icon={h.icon}
              color={h.color}
              os={h.os}
              size={14}
              className="shrink-0 text-muted-foreground"
            />
            <span
              className="min-w-0 flex-1 truncate font-mono text-xs"
              title={h.hostname}
            >
              {h.hostname || "Unnamed host"}
            </span>
            {addr && (
              <span className="shrink-0 font-mono text-xs text-muted-foreground">
                {addr}
              </span>
            )}
          </>
        )
      }}
    />
  )
}
