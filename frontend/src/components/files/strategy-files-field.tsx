import { useDeferredValue, useState } from "react"
import { ArrowDownIcon, ArrowUpIcon, LoaderIcon, PlusIcon, SearchIcon, XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { EmptyState } from "@/components/ui/empty-state"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { FileTypeIcon } from "@/components/file-preview/file-type-icon"
import type { OperationFileFieldsFragment } from "@/graphql/gql/graphql"
import { useInfiniteOperationFiles } from "@/graphql/hooks/operation-files"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { moveItem } from "./strategy-state"

/** A file a strategy holds, as its form keeps it. */
export type StrategyFileDraft = Pick<OperationFileFieldsFragment, "id" | "name" | "size" | "contentType">

/**
 * A strategy's files, in its order (what in turn and sequential go by): each
 * moved up or down, or taken out; more added from the group's files, which
 * the server searches.
 */
export function StrategyFilesField({
  groupId,
  value,
  onChange,
  disabled,
  error,
}: {
  groupId: string
  value: readonly StrategyFileDraft[]
  onChange: (next: StrategyFileDraft[]) => void
  disabled?: boolean
  error?: string | null
}) {
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center justify-between gap-2">
        <Label>Files</Label>
        <AddFiles groupId={groupId} value={value} onChange={onChange} disabled={disabled} />
      </div>
      {value.length === 0 ? (
        <EmptyState
          size="sm"
          description="No files yet: add some of the group's."
          className={cn(error && "border-destructive/60")}
        />
      ) : (
        <ol className="max-h-56 divide-y overflow-y-auto rounded-md border" aria-label="The strategy's files, in order">
          {value.map((f, i) => (
            <li key={f.id} className="flex items-center gap-2 py-1 pr-1 pl-2 text-sm">
              <span className="w-5 shrink-0 text-right text-xs text-muted-foreground tabular-nums">{i + 1}</span>
              <FileTypeIcon contentType={f.contentType} filename={f.name} className="size-4 shrink-0 text-muted-foreground" />
              <span className="min-w-0 flex-1 truncate" title={f.name}>
                {f.name}
              </span>
              <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{formatBytes(f.size)}</span>
              <span className="flex shrink-0">
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-xs"
                  aria-label={`Move ${f.name} up`}
                  disabled={disabled || i === 0}
                  onClick={() => onChange(moveItem(value, i, i - 1))}
                >
                  <ArrowUpIcon />
                </Button>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-xs"
                  aria-label={`Move ${f.name} down`}
                  disabled={disabled || i === value.length - 1}
                  onClick={() => onChange(moveItem(value, i, i + 1))}
                >
                  <ArrowDownIcon />
                </Button>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-xs"
                  aria-label={`Take ${f.name} out`}
                  disabled={disabled}
                  onClick={() => onChange(value.filter((x) => x.id !== f.id))}
                >
                  <XIcon />
                </Button>
              </span>
            </li>
          ))}
        </ol>
      )}
      {error && <p className="text-xs text-destructive">{error}</p>}
    </div>
  )
}

/**
 * The group's files to tick into the strategy (a tick added last, an
 * untick taken out), newest first, searched by the server a page at a time.
 */
function AddFiles({
  groupId,
  value,
  onChange,
  disabled,
}: {
  groupId: string
  value: readonly StrategyFileDraft[]
  onChange: (next: StrategyFileDraft[]) => void
  disabled?: boolean
}) {
  const [open, setOpen] = useState(false)
  const [search, setSearch] = useState("")
  const deferred = useDeferredValue(search.trim())
  const q = useInfiniteOperationFiles({ groupId: open ? groupId : "", search: deferred === "" ? null : deferred })
  const found = q.data?.pages.flatMap((p) => p.operationFiles.edges.map((e) => e.node)) ?? []
  const total = q.data?.pages[0]?.operationFiles.totalCount ?? 0
  const picked = new Set(value.map((f) => f.id))
  const toggle = (f: StrategyFileDraft) =>
    onChange(picked.has(f.id) ? value.filter((x) => x.id !== f.id) : [...value, { id: f.id, name: f.name, size: f.size, contentType: f.contentType }])
  const unpicked = found.filter((f) => !picked.has(f.id))

  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        setOpen(next)
        if (next) setSearch("")
      }}
    >
      <PopoverTrigger render={<Button type="button" variant="outline" size="xs" disabled={disabled} />}>
        <PlusIcon />
        Add files
      </PopoverTrigger>
      <PopoverContent className="w-80 overflow-hidden p-1.5" side="bottom" align="end" sideOffset={4}>
        <div className="relative mb-1.5">
          <SearchIcon className="pointer-events-none absolute top-1/2 left-2 size-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            autoFocus
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search the group's files..."
            className="h-7 pl-7 text-xs"
          />
        </div>
        <div className="max-h-64 overflow-y-auto" role="listbox" aria-multiselectable aria-label="The group's files">
          {q.isLoading ? (
            <p className="py-3 text-center text-sm text-muted-foreground">Loading...</p>
          ) : found.length === 0 ? (
            <p className="py-3 text-center text-sm text-muted-foreground">{deferred ? "No file matches" : "No files"}</p>
          ) : (
            found.map((f) => (
              // The row owns the toggle; the Checkbox only shows it.
              <button
                key={f.id}
                type="button"
                role="option"
                aria-selected={picked.has(f.id)}
                onClick={() => toggle(f)}
                className="flex w-full cursor-pointer items-center gap-2 rounded-md px-1.5 py-1.5 text-left text-sm hover:bg-accent/50"
              >
                <Checkbox checked={picked.has(f.id)} readOnly tabIndex={-1} aria-hidden />
                <FileTypeIcon contentType={f.contentType} filename={f.name} className="size-4 shrink-0 text-muted-foreground" />
                <span className="min-w-0 flex-1 truncate" title={f.name}>
                  {f.name}
                </span>
                <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{formatBytes(f.size)}</span>
              </button>
            ))
          )}
          {q.hasNextPage && (
            <button
              type="button"
              className="flex w-full items-center justify-center gap-1.5 rounded-md px-1.5 py-1.5 text-xs text-muted-foreground hover:bg-accent/50"
              disabled={q.isFetchingNextPage}
              onClick={() => void q.fetchNextPage()}
            >
              {q.isFetchingNextPage && <LoaderIcon className="size-3.5 animate-spin" />}
              {`More (${(total - found.length).toLocaleString("en-US")} not shown)`}
            </button>
          )}
        </div>
        {unpicked.length > 1 && (
          <>
            <div className="my-1 h-px bg-border" />
            <button
              type="button"
              className="w-full rounded-md px-1.5 py-1.5 text-left text-xs text-muted-foreground hover:bg-accent/50 hover:text-foreground"
              onClick={() => onChange([...value, ...unpicked.map((f) => ({ id: f.id, name: f.name, size: f.size, contentType: f.contentType }))])}
            >
              {`Add the ${unpicked.length.toLocaleString("en-US")} shown`}
            </button>
          </>
        )}
      </PopoverContent>
    </Popover>
  )
}
