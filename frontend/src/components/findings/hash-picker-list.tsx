import { HashIcon } from "lucide-react"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useDebounced } from "@/hooks/use-debounced"
import { Badge } from "@/components/ui/badge"
import { InfinitePickerList } from "@/components/ui/infinite-picker-list"
import { useInfiniteHashes } from "@/graphql/hooks/hashes"
import {
  hashStatusBadgeClass,
  hashStatusLabel,
  truncateHashValue,
} from "@/components/findings/hash-status-utils"
import { cn } from "@/lib/utils"

/**
 * Searchable hash list with keyboard navigation and infinite scroll. Mirrors
 * {@link CredentialPickerList} so the wiki "Insert hash reference" picker reads
 * identically to the credential one. The search input is owned by the caller.
 */
interface HashPickerListProps {
  operationId: string
  search: string
  onSearchChange: (search: string) => void
  onPick: (hashId: string) => void
}

export function HashPickerList({
  operationId,
  search,
  onSearchChange,
  onPick,
}: HashPickerListProps) {
  const debounced = useDebounced(search.trim(), 180)
  const { data, isLoading, hasNextPage, fetchNextPage, isFetchingNextPage } =
    useInfiniteHashes({
      operationId,
      search: debounced || null,
      first: 20,
    })

  const hashes = useConnectionNodes(data, (p) => p.hashes)

  return (
    <InfinitePickerList
      items={hashes}
      getKey={(h) => h.id}
      onPick={(h) => onPick(h.id)}
      search={search}
      onSearchChange={onSearchChange}
      resetKey={debounced}
      placeholder="Search hashes by value…"
      isLoading={isLoading}
      hasNextPage={hasNextPage}
      isFetchingNextPage={isFetchingNextPage}
      fetchNextPage={fetchNextPage}
      emptyMessage={
        debounced
          ? "No hashes match this search."
          : "No hashes in this operation yet."
      }
      renderItem={(h) => (
        <>
          <HashIcon className="size-3.5 shrink-0 text-muted-foreground" />
          <span
            className="min-w-0 flex-1 truncate font-mono text-xs"
            title={h.value}
          >
            {truncateHashValue(h.value)}
          </span>
          <Badge
            variant="outline"
            className={cn("shrink-0", hashStatusBadgeClass(h.status))}
          >
            {hashStatusLabel(h.status)}
          </Badge>
        </>
      )}
    />
  )
}
