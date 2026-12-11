import type { ReactNode } from "react"
import {
  CableIcon,
  CircleAlertIcon,
  InfoIcon,
  PhoneIncomingIcon,
  PinIcon,
  PlugIcon,
  RefreshCwIcon,
  TriangleAlertIcon,
  UnplugIcon,
  VenetianMaskIcon,
  type LucideIcon,
} from "lucide-react"
import { kindNotes } from "@/components/endpoints/endpoint-values"
import type { MinionSessionFieldsFragment } from "@/graphql/gql/graphql"
import { KindName } from "@/components/modules/module-icon"
import type { ModuleIconSvgs } from "@/components/modules/module-icon-values"
import { platformLabel } from "@/components/builds/build-values"
import { formatAbsolute } from "@/lib/relative-time"
import { ListCell } from "./list-cell"
import { viaNote, viaShort } from "./via-values"
import { MarkIcon } from "./mark-icon"
import { APPROVAL_ICON, APPROVAL_TONE } from "./approval-mark"
import { OsIcon } from "./os-icon"
import { MARK_TONE_CLASSES, isMarkColor } from "./session-mark-colors"
import { cn } from "@/lib/utils"
import { useRecordModals } from "@/hooks/use-record-modals"
import { useNow } from "@/hooks/use-now"
import { useSteadyTitle } from "@/hooks/use-steady-title"
import { TimeAgo } from "@/components/ui/time-ago"
import { FEEDBACK_TONE, feedbackSummary } from "./feedback-values"
import { ELEVATED, identityLabel, identityUser, shortUser } from "./identity-values"
import { formatAgo, formatAgoExact, formatInterval, formatRoundtrip, lateness, shownAddress, type SessionColumnId } from "./sessions-layout"

// How each Sessions column shows a session: one line each, the full value on
// hover where a cell may cut it. The cells that count time (Last seen, an
// external address's last seen) read the clock themselves: the rest of the
// row is not rendered again every second. Their hovers hold still while the
// pointer is on them (useSteadyTitle): the time in them moves on every tick.

export interface CellContext {
  icons: ReadonlyMap<string, ModuleIconSvgs>
  /** The address the filters or the search matched, if any. */
  matchAddress: (addrs: readonly string[]) => string | undefined
  /** Picks a session's shown address; absent where the viewer may not. */
  pickAddress?: (s: MinionSessionFieldsFragment, address: string) => void
  /** Opens a session's console (its tasks awaiting approval are there). */
  openConsole?: (s: MinionSessionFieldsFragment) => void
}

const muted = (text: string) => <span className="text-muted-foreground">{text}</span>
const none = muted("—")

function text(value: string | null | undefined, className = "truncate"): ReactNode {
  return (
    <div className={className} title={value ?? undefined}>
      {value || none}
    </div>
  )
}


/** The user as the OS reports it, with the domain when the minion sent one apart. */
function userOf(s: MinionSessionFieldsFragment): string {
  if (!s.user) return ""
  return s.domain && !s.user.includes("\\") ? `${s.domain}\\${s.user}` : s.user
}


/** The schedule and where the session stands by it: "Late: every 60s ± 20%, due 3m ago". */
function scheduleNote(s: MinionSessionFieldsFragment, state: "live" | "late" | "lost", now: number): string {
  const every = s.sleepInterval === 0 ? "no wait" : s.sleepInterval != null ? `every ${formatInterval(s.sleepInterval)}${s.sleepJitter ? ` ± ${s.sleepJitter}%` : ""}` : ""
  const due = Date.parse(s.lateAt!) - now
  const when = due > 0 ? `late in ${formatInterval(due)}` : `due ${formatInterval(-due)} ago`
  const label = { live: "On time", late: "Late", lost: "Lost, 3 check-ins missed" }[state]
  return `${label}: ${[every, when].filter(Boolean).join(", ")}`
}


/**
 * What each connection kind shows before Last seen, in the cell's color:
 * polling repeats, a persistent connection stays plugged in; the bind kinds,
 * where core reaches the minion, a call coming in and a plug core opens:
 * plugged in while connected, unplugged while not (the session menu's
 * Connect and Disconnect use the same two).
 */
const CONN_KIND_ICONS: Record<string, LucideIcon> = {
  "reverse-call": RefreshCwIcon,
  "reverse-persistent": CableIcon,
  "bind-call": PhoneIncomingIcon,
  "bind-persistent": PlugIcon,
  "bind-persistent:off": UnplugIcon,
}

/** The kind's key in CONN_KIND_ICONS: a bind-persistent one follows its connection. */
function connKindKey(s: MinionSessionFieldsFragment): string {
  return s.connKind === "bind-persistent" && !s.connected ? "bind-persistent:off" : (s.connKind ?? "")
}

/** The connection a session uses, for Last seen's hover: "Connection 2 of 2 · reverse-persistent (…)". */
function connNote(s: MinionSessionFieldsFragment, now: number): string[] {
  if (!s.conn) return []
  const kind = s.connKind ? ` · ${s.connKind}${kindNotes[s.connKind] ? ` (${kindNotes[s.connKind]})` : ""}` : ""
  const lines = [`Connection ${s.conn} of ${s.connCount}${kind}`]
  const last = s.connChanges[0]
  if (last) {
    const ago = formatAgo(now - Date.parse(last.at)) ?? formatAbsolute(last.at)
    lines.push(`Moved ${last.from ?? "?"} → ${last.to}${last.reason ? ` · ${last.reason}` : ""} · ${ago}`)
  }
  return lines
}

/** When an external address was last seen, and how many messages came from it. */
function PeerSeen({ lastSeen, count }: { lastSeen: string; count: number }) {
  // Each check-in through it moves it.
  const hover = useSteadyTitle(`Last seen ${formatAbsolute(lastSeen)}`)
  return (
    <span {...hover}>
      <TimeAgo at={lastSeen} /> · {count}×
    </span>
  )
}

/**
 * Last seen: green while on time by its schedule, yellow once late, gray once
 * lost; plain gray too when the minion never said its schedule. Counts a
 * silent minion's seconds, on the shared one-second clock.
 */
function LastSeen({ s }: { s: MinionSessionFieldsFragment }) {
  const now = useNow(1_000)
  // A persistent connection open: the minion is there now.
  const state = s.connected ? "live" : lateness(s, now)
  const KindIcon = CONN_KIND_ICONS[connKindKey(s)]
  // Of the session, not the place: the table keys its rows by place.
  const hover = useSteadyTitle(
    [
      s.connected ? "Connected: a connection to the minion is open, and core sends to it at once" : state && scheduleNote(s, state, now),
      s.lastSeenAt &&
        `Last seen ${formatAbsolute(s.lastSeenAt)} (${formatAgoExact(now - Date.parse(s.lastSeenAt))})`,
      s.roundtripTime != null && `Round trip ${formatRoundtrip(s.roundtripTime)}, as the minion last said`,
      ...connNote(s, now),
      viaNote(s.via, s.viaSince),
      `Opened ${formatAbsolute(s.createdAt)}`,
    ]
      .filter(Boolean)
      .join("\n"),
    s.id,
  )
  return (
    <div
      // A marked row's style recolors these (session-mark-styles.css).
      data-seen={state ?? undefined}
      className={cn(
        "flex min-w-0 items-baseline gap-1",
        state === "live" && "text-emerald-600 dark:text-emerald-400",
        state === "late" && "text-amber-600 dark:text-amber-400",
        (state === "lost" || state === null) && "text-muted-foreground",
      )}
      {...hover}
    >
      {KindIcon && <KindIcon className="size-3.5 shrink-0 self-center" aria-label={s.connKind ?? undefined} />}
      <span className="truncate">
        {s.connected ? "connected" : s.lastSeenAt ? <TimeAgo at={s.lastSeenAt} /> : "not yet"}
      </span>
      {/* Through a delegate: the nearest, in the row's own tone. */}
      {s.via.length > 0 && <span className="shrink-0 text-xs opacity-75">{viaShort(s.via)}</span>}
    </div>
  )
}

/** One column's cell for a session. */
export function SessionCell({ id, session: s, ctx }: { id: SessionColumnId; session: MinionSessionFieldsFragment; ctx: CellContext }) {
  switch (id) {
    case "number":
      return (
        <div className="flex min-w-0 items-baseline gap-1.5" title={`Session ${s.number}, ${s.id}`}>
          <span className="truncate font-mono font-medium">{s.number}</span>
          {/* One icon after the number: unread feedback's while there is
              some, else the caller's mark, in its color's tone (the row
              sets it). */}
          {s.awaitingApproval > 0 && <ApprovalFlag s={s} open={ctx.openConsole} />}
          {s.feedbackErrors + s.feedbackWarnings + s.feedbackInfos > 0 ? (
            <FeedbackFlag s={s} />
          ) : (
            (s.mark?.icon || s.mark?.emoji) && (
              <span data-mark-icon className={cn("self-center", isMarkColor(s.mark.color) && MARK_TONE_CLASSES)}>
                <MarkIcon icon={s.mark.icon} emoji={s.mark.emoji} size={14} className="block" />
              </span>
            )
          )}
        </div>
      )
    case "addrs":
      return (
        <ListCell
          items={s.addrs}
          shown={shownAddress(s, ctx.matchAddress)}
          noun="addresses"
          onPick={ctx.pickAddress && ((a) => ctx.pickAddress!(s, a))}
        />
      )
    case "peer":
      return (
        <ListCell
          items={s.peers.map((p) => p.address)}
          shown={s.peerAddress ?? null}
          // Through a delegate: the address it saw.
          shownTitle={
            s.via.length > 0 && s.peerAddress ? `${s.peerAddress}\nAs session #${s.via[0].number}'s delegate task saw it` : undefined
          }
          noun="external addresses"
          detail={(address) => {
            const p = s.peers.find((x) => x.address === address)
            return p && <PeerSeen lastSeen={p.lastSeen} count={p.count} />
          }}
        />
      )
    case "host":
      return (
        <div className="truncate font-medium" title={s.host || undefined}>
          {s.host || muted("unknown host")}
        </div>
      )
    case "user":
      return (
        <div
          className="truncate"
          title={
            [
              userOf(s) && `Process: ${userOf(s)}${s.integrity ? `, integrity ${s.integrity}` : ""}`,
              s.acting && `Tasks run as: ${identityLabel(s.acting)}${s.acting.integrity ? `, integrity ${s.acting.integrity}` : ""}`,
            ]
              .filter(Boolean)
              .join("\n") || undefined
          }
        >
          {s.acting ? (
            // Its tasks run as another: that one, behind a mark it changed;
            // who the process is stays in the title.
            <>
              <VenetianMaskIcon className="mr-1 inline size-3.5 align-[-2px] text-muted-foreground" aria-label="Identity changed" />
              <span className="font-medium">{shortUser(identityUser(s.acting), s.host)}</span>
              {s.acting.integrity && ELEVATED.has(s.acting.integrity) && <span className="font-medium"> · {s.acting.integrity}</span>}
            </>
          ) : (
            <>
              {userOf(s) ? shortUser(userOf(s), s.host) : none}
              {s.integrity && ELEVATED.has(s.integrity) && <span className="font-medium"> · {s.integrity}</span>}
            </>
          )}
        </div>
      )
    case "domain":
      return text(s.domain)
    case "proc":
      // The name alone: the PID has a column of its own.
      return text(s.proc)
    case "pid":
      // 0: no process of its own.
      return s.pid === 0 ? <div className="truncate">{muted("—")}</div> : <div className="truncate font-mono">{s.pid}</div>
    case "os":
      // Its mark, then the arch; the name in the title.
      return (
        <div className="flex min-w-0 items-center gap-1.5" title={platformLabel(`${s.os}/${s.arch}`)}>
          <OsIcon os={s.os} size={18} />
          <span className="truncate font-mono text-xs text-muted-foreground">{s.arch}</span>
        </div>
      )
    case "lastSeen":
      return <LastSeen s={s} />
    case "build":
      return (
        <div className="flex min-w-0 items-baseline" title={buildTitle(s)}>
          <KindName type="factory" name={s.moduleName} icon={ctx.icons.get(s.moduleName)} className="font-medium" />
          <span className="truncate text-muted-foreground">&nbsp;· {s.target}</span>
          {s.persisted && (
            <span
              className="ml-1.5 shrink-0 self-center text-muted-foreground"
              title={`Persisted: the build's minions come back to this session when they restart (${s.restartCount} so far)`}
            >
              <PinIcon className="size-3" aria-label="Persisted" />
            </span>
          )}
        </div>
      )
    case "description":
      return text(s.description)
  }
}

/** The Build cell's title: the build, and what the columns it took the place of showed. */
function buildTitle(s: MinionSessionFieldsFragment): string {
  return [
    `Build ${s.buildId}`,
    s.buildDescription && `Description: ${s.buildDescription}`,
    `Target: ${s.target}`,
    `Platform: ${platformLabel(s.platform)}`,
    s.version && `Minion version: ${s.version}`,
    s.staged ? "Staged" : "Not staged: the session keeps the build's keys",
    s.persisted && `Persisted (${s.restartCount} ${s.restartCount === 1 ? "restart" : "restarts"})`,
  ]
    .filter(Boolean)
    .join("\n")
}

/**
 * A session's tasks an agent gave that await an operator's approval, beside
 * its number: how many, and a click opens its console, where each is
 * approved or rejected.
 */
function ApprovalFlag({ s, open }: { s: MinionSessionFieldsFragment; open?: (s: MinionSessionFieldsFragment) => void }) {
  const n = s.awaitingApproval
  const what = `${n} command${n === 1 ? "" : "s"} an agent gave await${n === 1 ? "s" : ""} approval`
  return (
    <button
      type="button"
      className={cn("inline-flex shrink-0 cursor-pointer items-center gap-0.5 self-center rounded px-0.5 text-xs hover:bg-muted", APPROVAL_TONE)}
      title={open ? `${what}. Open the console to approve or reject` : what}
      aria-label={what}
      onClick={(e) => {
        e.stopPropagation()
        open?.(s)
      }}
    >
      <APPROVAL_ICON className="size-3.5" aria-hidden />
      {n}
    </button>
  )
}

/**
 * A session's unread feedback beside its number, only when there is some,
 * in the place of the caller's mark: the icon of the gravest level unread
 * (an error's, else a warning's, else information's; how many of each in
 * its title), which opens the session's Feedback. What the session ignores
 * flags nothing.
 */
function FeedbackFlag({ s }: { s: MinionSessionFieldsFragment }) {
  const { open } = useRecordModals()
  if (s.feedbackErrors + s.feedbackWarnings + s.feedbackInfos === 0) return null
  const id = s.id
  const summary = feedbackSummary(s.feedbackErrors, s.feedbackWarnings, s.feedbackInfos)
  const level = s.feedbackErrors > 0 ? "error" : s.feedbackWarnings > 0 ? "warning" : "info"
  const Icon = { error: CircleAlertIcon, warning: TriangleAlertIcon, info: InfoIcon }[level]
  return (
    <span className="inline-flex shrink-0 items-center self-center">
      <button
        type="button"
        className={cn("inline-flex cursor-pointer items-center rounded p-0.5 hover:bg-muted", FEEDBACK_TONE[level])}
        title={`Unread feedback: ${summary}. Open it`}
        aria-label={`Unread feedback: ${summary}`}
        onClick={(e) => {
          e.stopPropagation()
          open({ kind: "session", id, tab: "feedback" })
        }}
      >
        <Icon className="size-3.5" aria-hidden />
      </button>
    </span>
  )
}

