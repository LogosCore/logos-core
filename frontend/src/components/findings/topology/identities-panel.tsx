import { useMemo, useRef, useState } from "react"
import {
  ChevronDownIcon,
  ChevronRightIcon,
  SearchIcon,
  UserIcon,
  XIcon,
} from "lucide-react"
import type { TopologySelection } from "@/components/findings/topology/zone-emphasis"
import { Checkbox } from "@/components/ui/checkbox"
import { matchesSearchQuery, parseSearchQuery } from "@/lib/topology/search"
import type { IdentityTrack } from "@/lib/topology/zone-model"

interface IdentitiesPanelProps {
  identities: ReadonlyArray<IdentityTrack>
  selection: TopologySelection | null
  onSelect: (next: TopologySelection | null) => void
  hideWellKnown: boolean
  onToggleWellKnown: (hide: boolean) => void
  customHidden: ReadonlyArray<string>
  onUnhide: (user: string) => void
}

export function IdentitiesPanel({
  identities,
  selection,
  onSelect,
  hideWellKnown,
  onToggleWellKnown,
  customHidden,
  onUnhide,
}: IdentitiesPanelProps) {
  const [accountQuery, setAccountQuery] = useState("")
  const [showLocalOnly, setShowLocalOnly] = useState(false)
  const [showHiddenList, setShowHiddenList] = useState(false)
  const searchInputRef = useRef<HTMLInputElement>(null)

  const parsedQuery = useMemo(
    () => parseSearchQuery(accountQuery),
    [accountQuery],
  )
  const isFiltered = parsedQuery !== null
  const visibleIdentities = useMemo(() => {
    if (!parsedQuery) return identities
    return identities.filter((t) => matchesSearchQuery(t.user, parsedQuery))
  }, [identities, parsedQuery])

  const lateral = visibleIdentities.filter((t) => !t.localOnly)
  const localOnly = visibleIdentities.filter((t) => t.localOnly)
  const activeIdentityId =
    selection?.kind === "identity" ? selection.id : null
  const localExpanded =
    isFiltered ||
    showLocalOnly ||
    Boolean(
      activeIdentityId && localOnly.some((t) => t.id === activeIdentityId),
    )

  return (
    <div className="flex w-64 flex-col overflow-hidden rounded-md border bg-card/95 text-xs shadow-sm backdrop-blur">
      <div className="flex items-center justify-between border-b px-2.5 py-2">
        <span className="font-medium text-foreground">
          {isFiltered
            ? `Accounts (${visibleIdentities.length} matched)`
            : `Accounts (${lateral.length} lateral)`}
        </span>
        <label className="flex cursor-pointer items-center gap-1.5 text-[11px] text-muted-foreground">
          <Checkbox
            checked={hideWellKnown}
            onCheckedChange={(v) => onToggleWellKnown(v === true)}
          />
          Hide common
        </label>
      </div>

      {identities.length > 0 && (
        <div className="flex items-center gap-1.5 border-b px-2.5 py-1.5">
          <SearchIcon className="size-3 shrink-0 text-muted-foreground" />
          <input
            ref={searchInputRef}
            value={accountQuery}
            onChange={(e) => setAccountQuery(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Escape") {
                e.preventDefault()
                e.stopPropagation()
                if (accountQuery) {
                  setAccountQuery("")
                } else {
                  searchInputRef.current?.blur()
                }
              } else if (e.key === "Enter" && visibleIdentities.length > 0) {
                e.preventDefault()
                const first = lateral[0] ?? localOnly[0]
                if (first) onSelect({ kind: "identity", id: first.id })
              }
            }}
            placeholder="Search accounts…"
            aria-label="Search accounts"
            title={'Wrap in "quotes" to match an exact username'}
            className="w-full bg-transparent text-[11.5px] outline-none placeholder:text-muted-foreground"
          />
          {accountQuery && (
            <button
              type="button"
              onClick={() => setAccountQuery("")}
              className="shrink-0 text-muted-foreground hover:text-foreground"
              aria-label="Clear account search"
            >
              <XIcon className="size-3" />
            </button>
          )}
        </div>
      )}

      <div className="no-scrollbar flex max-h-60 flex-col overflow-y-auto p-1">
        {lateral.length === 0 && localOnly.length === 0 ? (
          <p className="px-2 py-3 text-center text-[11px] text-muted-foreground">
            {isFiltered ? "No matching accounts." : "No user footprints visible."}
          </p>
        ) : (
          <>
            {lateral.map((track) => {
              const selected =
                selection?.kind === "identity" && selection.id === track.id
              const active = activeIdentityId === track.id
              return (
                <button
                  key={track.id}
                  type="button"
                  onClick={() =>
                    onSelect(
                      selected ? null : { kind: "identity", id: track.id },
                    )
                  }
                  className={`flex items-center justify-between gap-2 rounded px-2 py-1.5 text-left transition-colors ${
                    active
                      ? "bg-violet-500/15 text-foreground"
                      : "hover:bg-muted"
                  }`}
                >
                  <span className="flex min-w-0 items-center gap-1.5">
                    <UserIcon
                      className={`size-3.5 shrink-0 ${
                        track.wellKnown
                          ? "text-muted-foreground"
                          : "text-violet-500"
                      }`}
                    />
                    <span className="truncate font-mono text-[11.5px]">
                      {track.user}
                    </span>
                  </span>
                  <span
                    className={`shrink-0 rounded px-1.5 py-0.5 font-mono text-[10px] ${
                      track.crossZone
                        ? "bg-violet-500/15 text-violet-600 dark:text-violet-300"
                        : "bg-muted text-muted-foreground"
                    }`}
                  >
                    {track.zoneIds.length >= 2
                      ? `${track.zoneIds.length} zones`
                      : `${track.hostIds.length} hosts`}
                  </span>
                </button>
              )
            })}

            {localOnly.length > 0 && (
              <div className={lateral.length > 0 ? "mt-1 border-t pt-1" : ""}>
                <button
                  type="button"
                  onClick={() => setShowLocalOnly((v) => !v)}
                  className="flex w-full items-center gap-1 px-2 py-1 text-[11px] text-muted-foreground hover:text-foreground"
                >
                  {localExpanded ? (
                    <ChevronDownIcon className="size-3" />
                  ) : (
                    <ChevronRightIcon className="size-3" />
                  )}
                  {localOnly.length} single-host account
                  {localOnly.length === 1 ? "" : "s"}
                </button>
                {localExpanded &&
                  localOnly.map((track) => {
                    const selected =
                      selection?.kind === "identity" &&
                      selection.id === track.id
                    const active = activeIdentityId === track.id
                    return (
                      <button
                        key={track.id}
                        type="button"
                        onClick={() =>
                          onSelect(
                            selected
                              ? null
                              : { kind: "identity", id: track.id },
                          )
                        }
                        className={`flex w-full items-center justify-between gap-2 rounded px-2 py-1 text-left text-[11px] ${
                          active
                            ? "bg-violet-500/15 text-foreground"
                            : "text-muted-foreground hover:bg-muted hover:text-foreground"
                        }`}
                      >
                        <span className="truncate font-mono">{track.user}</span>
                        <span className="shrink-0 font-mono text-[10px]">
                          1 host
                        </span>
                      </button>
                    )
                  })}
              </div>
            )}
          </>
        )}
      </div>

      {customHidden.length > 0 && (
        <div className="border-t px-2.5 py-1.5">
          <button
            type="button"
            onClick={() => setShowHiddenList((v) => !v)}
            className="flex w-full items-center justify-between text-[11px] text-muted-foreground hover:text-foreground"
          >
            <span>{customHidden.length} custom hidden</span>
            <span>{showHiddenList ? "Hide" : "Show"}</span>
          </button>
          {showHiddenList && (
            <div className="mt-1.5 flex flex-wrap gap-1">
              {customHidden.map((name) => (
                <span
                  key={name}
                  className="inline-flex items-center gap-1 rounded border bg-muted px-1.5 py-0.5 font-mono text-[10px]"
                >
                  {name}
                  <button
                    type="button"
                    onClick={() => onUnhide(name)}
                    className="text-muted-foreground hover:text-foreground"
                    title={`Unhide ${name}`}
                    aria-label={`Unhide ${name}`}
                  >
                    <XIcon className="size-2.5" />
                  </button>
                </span>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  )
}
