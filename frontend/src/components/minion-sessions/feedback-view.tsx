import { useState } from "react"
import { CheckCheckIcon, EyeOffIcon, LoaderIcon, MessageSquareWarningIcon, XIcon } from "lucide-react"
import { toast } from "sonner"
import { Virtuoso } from "react-virtuoso"
import { Button } from "@/components/ui/button"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { SearchInput } from "@/components/ui/search-input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { errorMessage } from "@/components/modules/management/api-errors"
import { useCanBuild } from "@/components/builds/build-access"
import type { MinionSessionFieldsFragment } from "@/graphql/gql/graphql"
import {
  useMarkMinionFeedbackRead,
  useMinionFeedback,
  useMinionFeedbackIgnores,
  useRemoveMinionFeedbackIgnore,
  useSetMinionFeedbackIgnored,
  type FeedbackFilter,
} from "@/graphql/hooks/minion-sessions"
import { formatDateTime } from "@/lib/date-format"
import { FeedbackCounts, FeedbackEntry } from "./feedback-parts"
import { toggled } from "./feedback-values"

// A session's feedback (its Feedback tab): the warnings, errors and
// information its minion sent, newest first, paged and searched by core;
// unread entries marked until someone marks them read, for everyone in the
// operation, whatever their level; core's own (a restart) among them. A kind of it
// (a code, or an exact message) can be ignored in this session, for
// everyone: it flags nothing, whatever its level, and shows dimmed. A long
// one shows its first line until opened.

export function FeedbackView({ s }: { s: MinionSessionFieldsFragment }) {
  const [filter, setFilter] = useState<FeedbackFilter>({ level: "", search: "" })
  // The entries shown whole: kept here, the list's rows come and go.
  const [open, setOpen] = useState<ReadonlySet<string>>(() => new Set())
  const q = useMinionFeedback(s.id, filter, s)
  const entries = (q.data?.pages ?? []).flatMap((p) => p.minionFeedback.entries)
  const markRead = useMarkMinionFeedbackRead()
  const setIgnored = useSetMinionFeedbackIgnored()
  const access = useCanBuild(s.operationId)
  const unread = s.feedbackErrors + s.feedbackWarnings + s.feedbackInfos
  const id = s.id
  const onIgnore = access.canWrite
    ? (entryId: string) => (ignored: boolean) =>
        setIgnored.mutate(
          { id: entryId, ignored },
          { onError: (err) => toast.error(errorMessage(err, ignored ? "Could not ignore it" : "Could not stop ignoring it")) },
        )
    : undefined
  const pendingId = setIgnored.isPending ? setIgnored.variables?.id : undefined
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex flex-wrap items-center gap-2 border-b px-4 py-2">
        <Select value={filter.level} onValueChange={(v) => setFilter((f) => ({ ...f, level: (v ?? "") as FeedbackFilter["level"] }))}>
          <SelectTrigger size="sm" className="w-32" aria-label="Level">
            <SelectValue>{(v: string) => (v === "error" ? "Errors" : v === "warning" ? "Warnings" : v === "info" ? "Info" : "All levels")}</SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="">All levels</SelectItem>
            <SelectItem value="error">Errors</SelectItem>
            <SelectItem value="warning">Warnings</SelectItem>
            <SelectItem value="info">Info</SelectItem>
          </SelectContent>
        </Select>
        <SearchInput
          value={filter.search}
          onValueChange={(search) => setFilter((f) => ({ ...f, search }))}
          placeholder="Search messages and codes"
          className="relative w-64"
        />
        <span className="ml-auto flex items-center gap-3 text-sm text-muted-foreground">
          <IgnoreRules s={s} canWrite={access.canWrite} />
          {unread > 0 ? <FeedbackCounts errors={s.feedbackErrors} warnings={s.feedbackWarnings} infos={s.feedbackInfos} /> : "All read"}
          <Button
            variant="outline"
            size="sm"
            disabled={unread === 0 || !access.canWrite || markRead.isPending}
            title={access.canWrite ? "Marks every entry read, for everyone in the operation" : "Viewers read feedback; operators mark it read"}
            onClick={() =>
              markRead.mutate(id, { onError: (err) => toast.error(errorMessage(err, "Could not mark it read")) })
            }
          >
            <CheckCheckIcon />
            Mark all read
          </Button>
        </span>
      </div>
      {q.isLoading ? (
        <div className="flex flex-1 items-center justify-center p-6 text-muted-foreground">
          <LoaderIcon className="size-4 animate-spin" />
        </div>
      ) : q.isError ? (
        <p className="p-6 text-sm text-red-600 dark:text-red-400">{q.error instanceof Error ? q.error.message : "Couldn't read the feedback."}</p>
      ) : entries.length === 0 ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-2 p-6 text-center text-muted-foreground">
          <MessageSquareWarningIcon className="size-6 opacity-50" />
          <p className="text-sm">
            {filter.level || filter.search.trim() ? "No feedback matches." : "The minion has sent no feedback."}
          </p>
        </div>
      ) : (
        <Virtuoso
          data={entries}
          className="min-h-0 flex-1"
          style={{ height: "100%" }}
          computeItemKey={(_, e) => e.id}
          endReached={() => q.hasNextPage && !q.isFetchingNextPage && void q.fetchNextPage()}
          context={open}
          itemContent={(_, e, shown) => (
            <FeedbackEntry
              entry={e}
              showTask
              open={shown.has(e.id)}
              onToggle={() => setOpen((o) => toggled(o, e.id))}
              onIgnore={onIgnore?.(e.id)}
              ignoring={pendingId === e.id}
            />
          )}
          components={{
            Footer: () =>
              q.isFetchingNextPage ? (
                <div className="flex justify-center py-2">
                  <LoaderIcon className="size-4 animate-spin text-muted-foreground" />
                </div>
              ) : null,
          }}
        />
      )}
    </div>
  )
}

/**
 * The session's ignore rules, behind a button that counts them (none, no
 * button): each kind, who ignored it and when; an operator takes one away
 * here, a rule whose entries are no longer kept too.
 */
function IgnoreRules({ s, canWrite }: { s: MinionSessionFieldsFragment; canWrite: boolean }) {
  const q = useMinionFeedbackIgnores(s.id, s.feedbackIgnoresAt, s.feedbackIgnoresAt != null)
  const remove = useRemoveMinionFeedbackIgnore()
  const rules = q.data?.minionSession?.feedbackIgnores ?? []
  if (rules.length === 0) return null
  return (
    <Popover>
      <PopoverTrigger
        render={
          <Button variant="ghost" size="sm" title="The kinds of feedback this session ignores">
            <EyeOffIcon />
            {rules.length} ignored
          </Button>
        }
      />
      <PopoverContent align="end" className="w-96">
        <p className="mb-2 text-xs text-muted-foreground">
          Ignored in this session, for everyone in the operation: entries of these kinds flag neither the session nor their task, whatever
          their level. Other sessions still flag them.
        </p>
        <ul className="flex max-h-72 flex-col gap-1 overflow-auto">
          {rules.map((r) => (
            <li key={r.id} className="flex items-start gap-2 rounded px-1 py-1 text-sm hover:bg-muted/60">
              <div className="min-w-0 flex-1">
                <div className="flex items-center gap-1.5">
                  {r.code ? (
                    <span className="font-mono text-xs">{r.code}</span>
                  ) : (
                    <span className="line-clamp-2 break-words" title={r.msg ?? undefined}>
                      {r.msg}
                    </span>
                  )}
                  {r.by === "00000000-0000-0000-0000-000000000000" && (
                    <span className="shrink-0 rounded bg-muted px-1 py-0.5 text-[10px] font-medium text-muted-foreground">
                      Default
                    </span>
                  )}
                </div>
                <div className="text-xs text-muted-foreground">
                  {r.byName ?? (r.by === "00000000-0000-0000-0000-000000000000" ? "Factory default" : "Someone")}, {formatDateTime(r.at)}
                </div>
              </div>
              {canWrite && (
                <Button
                  variant="ghost"
                  size="icon-xs"
                  title="Stop ignoring it"
                  aria-label={`Stop ignoring ${r.code ?? "this message"}`}
                  disabled={remove.isPending}
                  onClick={() =>
                    remove.mutate(
                      { sessionId: s.id, ruleId: r.id },
                      { onError: (err) => toast.error(errorMessage(err, "Could not stop ignoring it")) },
                    )
                  }
                >
                  <XIcon />
                </Button>
              )}
            </li>
          ))}
        </ul>
      </PopoverContent>
    </Popover>
  )
}
