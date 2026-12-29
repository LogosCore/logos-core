import { useMemo, useState } from "react"
import { CircleCheckIcon, CircleXIcon, FileIcon, RadioTowerIcon } from "lucide-react"
import { FilterMultiSelect } from "@/components/ui/filter-multi-select"
import { pickedOffered } from "@/components/ui/filter-multi-select-state"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { SearchInput } from "@/components/ui/search-input"
import { TimeAgo } from "@/components/ui/time-ago"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { VirtualizedDataTable, dataTableRowClass } from "@/components/ui/virtualized-data-table"
import { attrPairs, isRecord, pairsText, type AttrPair } from "@/components/structured/attrs"
import { AttrsText } from "@/components/structured/attrs-text"
import { HighlightChips } from "@/components/structured/highlight-chips"
import { RecordDetailPane } from "@/components/structured/record-detail-pane"
import { RecordDrawer } from "@/components/structured/record-drawer"
import { useLastShown } from "@/hooks/use-last-shown"
import type { DistributionOutcome, DistributionRecordFieldsFragment } from "@/graphql/gql/graphql"
import { useDistributionRecordFacets, useInfiniteDistributionRecords } from "@/graphql/hooks/operation-files"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { cn } from "@/lib/utils"
import { useFieldHighlightsStore } from "@/stores/field-highlights"
import { channelOptions, fileOptions, outcomeDetail, outcomeText } from "./distribution-record-text"

import { ErrorBanner } from "@/components/ui/error-banner"
/** A record with its details flattened once, for its row and its pane. */
interface RecordRow {
  record: DistributionRecordFieldsFragment
  attrs: Record<string, unknown> | null
  pairs: AttrPair[]
  preview: string
}

// Fixed widths (a row's values cut; a click opens the record whole): when
// (the outcome's icon first), file, address, and the details the rest. The
// channel is in the pane, and the search finds it.
const GRID_COLS = "grid-cols-[176px_200px_130px_minmax(0,1fr)]"

const OUTCOMES: { value: string; label: string }[] = [
  { value: "all", label: "All outcomes" },
  { value: "GRANTED", label: "Granted" },
  { value: "REFUSED", label: "Refused" },
]

// The fields highlighted, by channel kind: instances of a kind say the same
// of their recipients (stores/field-highlights.ts).
const highlightsKey = (kind: string) => `distribution:${kind}`
const NONE: readonly string[] = []

/**
 * A group's distribution records: every fetch of its files' strategies core
 * decided, granted or refused, with who it was for, newest first, the server
 * filtering by outcome, files and channel instances (those the group's
 * records name, its facets) and searching word by word (as the Logs tab's
 * filter: a file's name, the channel, the address, the details as
 * path=value). The details read as a log line's attrs do, and use its
 * pieces (components/structured): a field picked in the pane is highlighted
 * in every row of the channel's kind.
 */
export function DistributionRecords({ groupId }: { groupId: string }) {
  const [outcome, setOutcome] = useState<DistributionOutcome | null>(null)
  const [search, setSearch] = useState("")
  const trimmed = search.trim()
  const facets = useDistributionRecordFacets(groupId).data?.distributionRecordFacets
  const files = useMemo(() => fileOptions(facets?.files ?? []), [facets])
  const channels = useMemo(() => channelOptions(facets?.channels ?? []), [facets])
  // What is picked, less what the records no longer name (a file moved to
  // another group): until the facets come, as picked.
  const [pickedFiles, setPickedFiles] = useState<string[]>([])
  const [pickedChannels, setPickedChannels] = useState<string[]>([])
  const fileIds = facets ? pickedOffered(pickedFiles, files) : pickedFiles
  const channelIds = facets ? pickedOffered(pickedChannels, channels) : pickedChannels
  const query = useInfiniteDistributionRecords({
    groupId,
    outcome,
    fileIds: fileIds.length > 0 ? fileIds : null,
    channels: channelIds.length > 0 ? channelIds : null,
    search: trimmed || null,
  })
  const records = useConnectionNodes(query.data, (p) => p.distributionRecords)
  const rows = useMemo<RecordRow[]>(
    () =>
      records.map((record) => {
        const attrs = isRecord(record.details) ? record.details : null
        const pairs = attrPairs(attrs)
        return { record, attrs, pairs, preview: pairsText(pairs) }
      }),
    [records],
  )
  const total = query.data?.pages[0]?.distributionRecords.totalCount ?? null
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const selected = rows.find((r) => r.record.id === selectedId)
  // What the drawer shows: the record picked, and the last one while it closes.
  const drawn = useLastShown(selected)
  const filtered = outcome !== null || trimmed !== "" || fileIds.length > 0 || channelIds.length > 0

  const byKind = useFieldHighlightsStore((s) => s.byKind)
  const toggleIn = useFieldHighlightsStore((s) => s.toggle)
  const moveIn = useFieldHighlightsStore((s) => s.move)
  const highlightsOf = (kind: string) => byKind[highlightsKey(kind)] ?? NONE
  // The kinds shown with highlights: their chips in the toolbar, each named
  // when there are several.
  const kinds = [...new Set(rows.map((r) => r.record.channelKind))].filter((k) => highlightsOf(k).length > 0)

  return (
    <section className="flex min-h-0 flex-1 flex-col gap-2">
      {/* One line: the heading, the highlighted fields, then the search
          (shrinking first) and the filters at its end. */}
      <div className="flex items-center gap-2 px-1">
        <h2 className="flex shrink-0 items-baseline gap-2 text-sm font-semibold">
          Distributions
          {total !== null && <span className="text-xs font-normal text-muted-foreground tabular-nums">{total.toLocaleString("en-US")}</span>}
        </h2>
        {kinds.map((kind) => (
          <span key={kind} className="flex min-w-0 items-center gap-1.5">
            {kinds.length > 1 && <span className="text-xs text-muted-foreground">{kind || "unknown"}:</span>}
            <HighlightChips
              highlights={highlightsOf(kind)}
              onToggle={(path) => toggleIn(highlightsKey(kind), path)}
              onMove={(from, to) => moveIn(highlightsKey(kind), from, to)}
            />
          </span>
        ))}
        <div className="ml-auto flex min-w-0 flex-1 items-center justify-end gap-2">
          <SearchInput
            value={search}
            onValueChange={setSearch}
            placeholder="Filter: words, or path=value..."
            title="Every word must match: a file, channel or address, or a detail as path=value (headers.user-agent=curl)"
            className="relative w-full max-w-sm min-w-0"
          />
          <FilterMultiSelect
            icon={<FileIcon />}
            noun={{ one: "file", many: "files" }}
            options={files}
            value={fileIds}
            onChange={setPickedFiles}
            loading={facets === undefined}
            className="max-w-48 shrink-0"
          />
          <FilterMultiSelect
            icon={<RadioTowerIcon />}
            noun={{ one: "channel", many: "channels" }}
            options={channels}
            value={channelIds}
            onChange={setPickedChannels}
            loading={facets === undefined}
            className="max-w-48 shrink-0"
          />
          <Select value={outcome ?? "all"} onValueChange={(v) => setOutcome(v === "all" || v == null ? null : (String(v) as DistributionOutcome))}>
            <SelectTrigger className="w-40 shrink-0" aria-label="Outcome">
              <SelectValue>{(v) => OUTCOMES.find((o) => o.value === v)?.label ?? String(v)}</SelectValue>
            </SelectTrigger>
            <SelectContent>
              {OUTCOMES.map((o) => (
                <SelectItem key={o.value} value={o.value}>
                  {o.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </div>
      {query.error ? (
        <ErrorBanner>{query.error.message}</ErrorBanner>
      ) : (
        // The list at its whole width; the record picked in a drawer (as the Logs tab's).
        <div className="flex min-h-0 min-w-0 flex-1 flex-col">
          <VirtualizedDataTable
            items={rows}
            isLoading={query.isLoading}
            isFetchingNextPage={query.isFetchingNextPage}
            hasNextPage={query.hasNextPage}
            fetchNextPage={() => void query.fetchNextPage()}
            gridCols={GRID_COLS}
            entityNoun="distributions"
            header={
              <>
                <div>When</div>
                <div>File</div>
                <div>Recipient</div>
                <div>Details</div>
              </>
            }
            emptyState={
              <p className="text-sm">
                {filtered ? "No distribution matches." : "No distributions yet: each fetch of a file here, granted or refused, shows here."}
              </p>
            }
            renderRow={(row) => {
              const r = row.record
              return (
                <button
                  type="button"
                  className={dataTableRowClass(GRID_COLS, cn("items-start", r.id === selectedId && "bg-accent hover:bg-accent"))}
                  aria-pressed={r.id === selectedId}
                  onClick={() => setSelectedId(r.id)}
                >
                  <span className="flex min-w-0 items-baseline gap-2">
                    <OutcomeIcon r={r} />
                    <TimeAgo at={r.createdAt} hoverOf={r.id} className="truncate text-muted-foreground tabular-nums" />
                  </span>
                  {/* A refusal names no file: none was picked. */}
                  {r.fileName ? (
                    <span className="truncate" title={r.fileName}>
                      {r.fileName}
                    </span>
                  ) : (
                    <span className="text-muted-foreground">—</span>
                  )}
                  {r.address ? (
                    <span className="truncate font-mono text-xs" title={r.address}>
                      {r.address}
                    </span>
                  ) : (
                    <span className="text-muted-foreground">—</span>
                  )}
                  {/* Wrapped, up to three lines (long values anywhere); the pane has it whole. */}
                  <span className="line-clamp-3 font-mono text-xs wrap-anywhere" title={row.preview}>
                    <AttrsText pairs={row.pairs} highlights={highlightsOf(r.channelKind)} preview={row.preview} />
                  </span>
                </button>
              )
            }}
          />
        </div>
      )}
      <RecordDrawer
        open={selected !== undefined}
        label="Distribution details"
        onClose={() => setSelectedId(null)}
        onStep={(by) => {
          // Through the records loaded (the list loads more as it scrolls).
          const i = rows.findIndex((r) => r.record.id === selectedId)
          const next = rows[i + by]
          if (i >= 0 && next) setSelectedId(next.record.id)
        }}
      >
        {drawn && (
          <RecordDetailPane
            label="Distribution details"
            header={<RecordHead r={drawn.record} />}
            attrs={drawn.attrs}
            json={recordJSON(drawn.record)}
            copyLabel="distribution"
            empty="The channel said nothing more of the recipient."
            onClose={() => setSelectedId(null)}
            highlights={highlightsOf(drawn.record.channelKind)}
            onHighlight={(path) => toggleIn(highlightsKey(drawn.record.channelKind), path)}
            className="h-full rounded-none border-0"
          />
        )}
      </RecordDrawer>
    </section>
  )
}

/** What core decided, as an icon before the time; hovered, it says what and why. */
function OutcomeIcon({ r }: { r: DistributionRecordFieldsFragment }) {
  const granted = r.outcome === "GRANTED"
  const Icon = granted ? CircleCheckIcon : CircleXIcon
  return (
    <Tooltip>
      <TooltipTrigger render={<span className="inline-flex shrink-0 self-center" aria-label={outcomeText(r)} />}>
        <Icon className={cn("size-4", granted ? "text-emerald-600 dark:text-emerald-400" : "text-destructive")} aria-hidden />
      </TooltipTrigger>
      <TooltipContent>
        <div className="flex flex-col gap-0.5 text-left">
          <span className="font-semibold">{outcomeText(r)}</span>
          <span>{outcomeDetail(r)}</span>
        </div>
      </TooltipContent>
    </Tooltip>
  )
}

/** A record's head in the pane: what core decided, when, of which file, for whom. */
function RecordHead({ r }: { r: DistributionRecordFieldsFragment }) {
  return (
    <>
      <div className="flex items-center gap-2">
        <span
          className={cn(
            "rounded px-1.5 py-0.5 text-[11px] font-semibold",
            r.outcome === "REFUSED" ? "bg-destructive/15 text-destructive" : "bg-muted text-foreground",
          )}
        >
          {outcomeText(r)}
        </span>
        <FormattedDateTimeText date={r.createdAt} className="text-xs text-muted-foreground tabular-nums" />
      </div>
      <p className="text-sm font-medium break-words">{r.fileName || <span className="font-normal text-muted-foreground">No file given</span>}</p>
      {r.reasonDetail && <p className="font-mono text-xs break-words text-destructive">Not met: {r.reasonDetail}</p>}
      <p className="text-xs break-words text-muted-foreground">
        {r.channel}
        {r.channelKind && ` (${r.channelKind})`} · {r.address ? <span className="font-mono">{r.address}</span> : "no address"} · strategy{" "}
        <span className="font-mono">{r.strategyId}</span>
      </p>
    </>
  )
}

/** The record as JSON, its details exactly as the channel sent them. */
function recordJSON(r: DistributionRecordFieldsFragment): string {
  const { createdAt, outcome, reason, reasonDetail, downloadsLeft, fileName, fileId, strategyId, channel, channelKind, address, details } = r
  return JSON.stringify({ createdAt, outcome, reason, reasonDetail, downloadsLeft, fileName, fileId, strategyId, channel, channelKind, address, details }, null, 2)
}
