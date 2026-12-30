import { useMemo, useState, type ReactNode } from "react"
import { ArrowUpRightIcon, CopyIcon, EyeIcon, EyeOffIcon, FileIcon, PencilIcon, Trash2Icon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { CardColumns } from "@/components/ui/card-columns"
import { IdRows, InfoCard, LabelRow, NoteRow, type IdRow } from "@/components/ui/info-card"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatBytes } from "@/lib/format-bytes"
import { formatAbsolute, relativeTime } from "@/lib/relative-time"
import { useRecordModals } from "@/hooks/use-record-modals"
import { useBuildFiles, useFactoryIcons, useFactoryKinds } from "@/graphql/hooks/builds"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import { formatElapsed, formatValue } from "@/components/modules/management/field-values"
import { KindName, ModuleIcon } from "@/components/modules/module-icon"
import {
  buildElapsed,
  factoryKindsByName,
  platformLabel,
  STATE_LABEL,
  targetFields,
} from "@/components/builds/build-values"
import { valueRows, type BuildRecord } from "@/components/builds/build-record"
import { BuildNotices } from "@/components/builds/build-detail-parts"
import { rowsOf } from "@/components/builds/build-value-rows"
import { ErrorCodes } from "@/components/builds/error-codes"

/**
 * The build modal's Overview tab: what the JSON tab holds, for reading, in
 * cards each as tall as it needs, as a factory's page has them. What went
 * wrong first, then the build's summary (its description whole, first: the
 * modal's header has its first line, cut to fit) and the values it was
 * given side by side, its artifact
 * under the summary. Its connections and what the minion can do have tabs
 * of their own. Values equal to their default are dimmed, so the ones
 * somebody chose stand out. Last, the factory's error codes, when it
 * declares any (by today's schema, as the Commands tab's labels): what the
 * minion's exit code means.
 */
export function BuildOverview({
  build: b,
  canWrite,
  activeSessionsCount,
  archivedSessionsCount,
  onEditDescription,
  onAllowNewSessions,
  onDeleteArtifact,
  onOpenSidecar,
  onOpenSessions,
}: {
  build: BuildRecord
  canWrite: boolean
  activeSessionsCount?: number
  archivedSessionsCount?: number
  onEditDescription: () => void
  onAllowNewSessions?: () => void
  onDeleteArtifact: () => void
  onOpenSidecar?: (key: string) => void
  onOpenSessions?: () => void
}) {
  const modals = useRecordModals()
  const kinds = useFactoryKinds()
  const files = useBuildFiles(b.operationId)
  const icons = useFactoryIcons()
  const isBundle = b.kind === "bundle"
  const kind = useMemo(() => factoryKindsByName(kinds.data?.factoryKinds ?? []).get(b.moduleName), [kinds.data, b.moduleName])
  const fileNames = useMemo(
    () => new Map((files.data?.buildFiles ?? []).map((f) => [f.id, f.name])),
    [files.data],
  )
  const target = kind?.targets.find((t) => t.id === b.target)
  const values = valueRows(kind ? targetFields(kind, target, b.platform) : [], b.values)
  const a = b.artifact
  const metadataRows = useMemo(
    () => (a ? valueRows(a.metadataFields, a.metadata).filter((r) => r.value !== undefined) : []),
    [a],
  )

  return (
    <div className="flex min-w-0 flex-col gap-4 px-4 py-6">
      {/* First: what went wrong, what the factory warns about the result. */}
      <BuildNotices build={b} onAllowNewSessions={canWrite ? onAllowNewSessions : undefined} />
      <CardColumns>
        <InfoCard title="Summary">
          {/* Whole: the header cuts its first line to fit. None on a build made before builds had one. */}
          <LabelRow label="Description">
            <span className="flex min-w-0 items-start gap-1">
              {b.description ? (
                <span className="min-w-0 break-words whitespace-pre-line">{b.description}</span>
              ) : (
                <span className="text-muted-foreground">None</span>
              )}
              {canWrite && (
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-xs"
                  className="shrink-0"
                  title="Edit description"
                  aria-label="Edit the description"
                  onClick={onEditDescription}
                >
                  <PencilIcon />
                </Button>
              )}
            </span>
          </LabelRow>
          <LabelRow label="Factory">
            {/* KindName keeps the name on the text's baseline, with what follows. */}
            <KindName type="factory" name={b.moduleName} icon={icons.get(b.moduleName)} />
            <span className="text-muted-foreground"> · schema v{b.schemaVersion}</span>
            {kind && kind.version !== b.schemaVersion && (
              <span className="text-muted-foreground"> (the factory is at v{kind.version} now)</span>
            )}
            {(b.instance ?? b.pinnedInstance) && (
              <span className="text-muted-foreground">
                {" "}
                · instance <span className="font-mono">{b.instance ?? b.pinnedInstance}</span>
                {b.pinnedInstance && ", pinned"}
              </span>
            )}
            {b.factoryVersion && <span className="text-muted-foreground"> · version {b.factoryVersion}</span>}
          </LabelRow>
          <LabelRow label="Target">
            {target ? target.label : <span className="font-mono">{b.target}</span>}
            {target && <span className="font-mono text-muted-foreground"> · {b.target}</span>}
            {isBundle && (
              <Badge variant="secondary" className="ml-1.5 font-mono text-[11px]">
                bundle
              </Badge>
            )}
          </LabelRow>
          <LabelRow label="Platform">
            {platformLabel(b.platform)} <span className="font-mono text-muted-foreground">· {b.platform}</span>
          </LabelRow>
          <LabelRow label="Build id">
            <Copyable text={b.id} what="Build id" />
          </LabelRow>
          {!isBundle && b.maxTasks != null && (
            <LabelRow label="Tasks at once">
              <span className="tabular-nums">{b.maxTasks}</span>
              <span className="text-muted-foreground">{b.maxTasks === 0 ? " · none until a session sets more" : " · as it starts; its sessions change it"}</span>
            </LabelRow>
          )}
          {/* Packed messages: the build's algorithm, or off where its factory's minions inflate. */}
          {!isBundle && (b.compression || kind?.compression) && (
            <LabelRow label="Compression">
              {b.compression ? (
                <>
                  <span className="font-mono">{b.compression}</span>
                  <span className="text-muted-foreground"> · each item that shrinks goes packed, both ways</span>
                </>
              ) : (
                <span className="text-muted-foreground">off</span>
              )}
            </LabelRow>
          )}
          {/* Exit codes: drawn for the build, or its factory's where it turned that off. */}
          {!isBundle && (b.uniqueErrorCodes || kind?.errorCodesPerBuild) && (
            <LabelRow label="Exit codes">
              {b.uniqueErrorCodes ? (
                <>
                  drawn for this build
                  <span className="text-muted-foreground"> · Minion error codes lists them</span>
                </>
              ) : (
                <span className="text-muted-foreground">the factory&apos;s: unique error codes off</span>
              )}
            </LabelRow>
          )}
          {!isBundle && (b.commandLoader || target?.hasCommandLoader) && (
            <LabelRow label="Command loader">
              {b.commandLoader ? (
                <>
                  enabled
                  <span className="text-muted-foreground"> · live sessions can load and unload dynamic commands</span>
                </>
              ) : (
                <span className="text-muted-foreground">off · static command set</span>
              )}
            </LabelRow>
          )}
          {/* How its messages are written and sealed, where not core's CBOR alone (docs: Codecs). */}
          {!isBundle && (b.envelope !== "cbor" || b.codec != null) && (
            <LabelRow label="Codec">
              <span className="font-mono">{b.envelope}</span>
              {cryptoSuite(b.crypto) && <span className="font-mono"> · {cryptoSuite(b.crypto)}</span>}
              {b.codec != null && <span className="text-muted-foreground"> · its factory translates its own</span>}
            </LabelRow>
          )}
          {!isBundle && (activeSessionsCount !== undefined || archivedSessionsCount !== undefined) && (
            <LabelRow label="Sessions">
              <span className="flex flex-wrap items-center gap-1.5">
                {onOpenSessions ? (
                  <button
                    type="button"
                    onClick={onOpenSessions}
                    className="inline-flex cursor-pointer items-center gap-1 font-medium hover:underline"
                  >
                    <span className="tabular-nums">
                      {(activeSessionsCount ?? 0) === 0 && (archivedSessionsCount ?? 0) === 0
                        ? "None"
                        : `${activeSessionsCount ?? 0} active`}
                    </span>
                    {(archivedSessionsCount ?? 0) > 0 && (
                      <span className="font-normal text-muted-foreground tabular-nums">
                        · {archivedSessionsCount} archived
                      </span>
                    )}
                    <ArrowUpRightIcon className="size-3.5 shrink-0 text-muted-foreground" />
                  </button>
                ) : (
                  <span className="tabular-nums">{activeSessionsCount ?? 0} active</span>
                )}
              </span>
            </LabelRow>
          )}
          {!isBundle && b.persistedSession && (
            <LabelRow label="Persisted session">
              <PersistedSession id={b.persistedSession} />
            </LabelRow>
          )}
          {!isBundle && !b.allowNewSessions && (
            <LabelRow label="New sessions">
              <span className="text-amber-700 dark:text-amber-400">Turned off</span>
              <span className="text-muted-foreground"> · open sessions keep running</span>
            </LabelRow>
          )}
          <LabelRow label="Started">
            {formatAbsolute(b.createdAt)}
            {b.createdBy.name && <span className="text-muted-foreground"> by {b.createdBy.name}</span>}
          </LabelRow>
          {b.finishedAt ? (
            <LabelRow label="Finished">
              {formatAbsolute(b.finishedAt)}{" "}
              <span className="text-muted-foreground">· took {formatElapsed(buildElapsed(b))}</span>
              {b.cancelledBy?.name && <span className="text-muted-foreground"> · cancelled by {b.cancelledBy.name}</span>}
            </LabelRow>
          ) : (
            <LabelRow label="Deadline">
              {formatAbsolute(b.deadline)} <span className="text-muted-foreground">({relativeTime(b.deadline)})</span>
            </LabelRow>
          )}
        </InfoCard>

        <InfoCard title="Values" note={values.length}>
          {values.length === 0 ? <NoteRow>None.</NoteRow> : <IdRows rows={rowsOf(values, fileNames)} />}
        </InfoCard>

        {a && (
          <InfoCard
            title="Artifact"
            note={formatBytes(a.size)}
            actions={
              canWrite &&
              !a.deleted && (
                <Button type="button" variant="ghost" size="xs" onClick={onDeleteArtifact}>
                  <Trash2Icon />
                  Delete
                </Button>
              )
            }
          >
            <LabelRow label="File">
              <span className="font-mono">{a.filename}</span>
              {a.mediaType && <span className="text-muted-foreground"> · {a.mediaType}</span>}
            </LabelRow>
            {a.format && (
              <LabelRow label="Format">
                <span className="font-mono">{a.format}</span>
              </LabelRow>
            )}
            {a.platform && (
              <LabelRow label="Platform">
                {platformLabel(a.platform)} <span className="font-mono text-muted-foreground">· {a.platform}</span>
              </LabelRow>
            )}
            {a.traits.length > 0 && (
              <LabelRow label="Traits">
                <span className="flex flex-wrap gap-1">
                  {a.traits.map((tr) => (
                    <Badge key={tr} variant="secondary" className="font-mono text-[11px]">
                      {tr}
                    </Badge>
                  ))}
                </span>
              </LabelRow>
            )}
            <LabelRow label="SHA-256">
              <Copyable text={a.sha256} what="SHA-256" />
            </LabelRow>
            {(b.sidecars?.length ?? 0) > 0 && (
              <LabelRow label={b.sidecars.length === 1 ? "Sidecar" : "Sidecars"}>
                <span className="flex flex-wrap items-center gap-1.5">
                  {b.sidecars.map((sc) =>
                    onOpenSidecar ? (
                      <button
                        key={sc.key}
                        type="button"
                        onClick={() => onOpenSidecar(sc.key)}
                        title={`Inspect ${sc.filename} (${formatBytes(sc.size)})`}
                        className="inline-flex cursor-pointer items-center gap-1.5 rounded-md border bg-muted/40 px-2 py-0.5 text-xs transition-colors hover:bg-muted"
                      >
                        <span className="font-mono font-medium">{sc.key}</span>
                        {sc.filename && sc.filename !== sc.key && (
                          <span className="font-mono text-muted-foreground">{sc.filename}</span>
                        )}
                        <span className="text-muted-foreground tabular-nums">· {formatBytes(sc.size)}</span>
                        <ArrowUpRightIcon className="size-3 text-muted-foreground" />
                      </button>
                    ) : (
                      <span key={sc.key} className="inline-flex items-center gap-1.5 text-xs">
                        <span className="font-mono">{sc.key}</span>
                        <span className="text-muted-foreground tabular-nums">({formatBytes(sc.size)})</span>
                      </span>
                    ),
                  )}
                </span>
              </LabelRow>
            )}
            {a.deleted && (
              <NoteRow>
                {(b.sidecars?.length ?? 0) > 0
                  ? "The artifact's bytes were deleted; the build record and its sidecars stay."
                  : "The artifact's bytes were deleted; the build record stays."}
              </NoteRow>
            )}
          </InfoCard>
        )}

        {a && metadataRows.length > 0 && (
          <InfoCard title="Artifact metadata" note={metadataRows.length}>
            <IdRows rows={metadataRows.map((r): IdRow => ({
              id: r.key,
              content: <MetadataRowContent row={r} />,
            }))} />
          </InfoCard>
        )}

        {b.inputs.length > 0 && (
          <InfoCard title="Built from" note={b.inputs.length}>
            <IdRows
              rows={b.inputs.map((ref, idx): IdRow => {
                const slotLabel = target?.inputs.find((s) => s.key === ref.key)?.label
                const slotBadge = slotLabel && slotLabel !== ref.key ? `${slotLabel} (${ref.key})` : ref.key
                if (ref.source === "file") {
                  const fileMetaRows = valueRows(ref.metadataFields, ref.metadata).filter((r) => r.value !== undefined)
                  return {
                    id: `${ref.key}:file:${ref.fileId ?? idx}:${idx}`,
                    content: (
                      <div className="flex flex-col gap-1">
                        <div className="flex min-w-0 items-center gap-2">
                          <FileIcon className="size-4 shrink-0 text-muted-foreground" />
                          <span className="truncate font-mono font-medium">{ref.filename}</span>
                          <Badge variant="secondary" className="shrink-0 font-mono text-[10px]">
                            file
                          </Badge>
                          <Badge variant="outline" className="ml-auto shrink-0 font-mono text-[10px]">
                            {slotBadge}
                          </Badge>
                        </div>
                        <div className="text-xs text-muted-foreground">
                          {formatBytes(ref.size)}
                          {ref.mediaType && <> · {ref.mediaType}</>}
                          {ref.platform && ref.platform !== "any/any" && <> · {platformLabel(ref.platform)}</>}
                        </div>
                        {fileMetaRows.length > 0 && (
                          <div className="flex flex-wrap gap-x-3 gap-y-0.5 text-xs text-muted-foreground">
                            {fileMetaRows.map((r) => (
                              <span key={r.key}>
                                {r.field?.label ?? r.key}:{" "}
                                <span className="font-mono text-foreground">
                                  {r.field?.type === "secret"
                                    ? "••••••••"
                                    : formatValue(r.field?.type ?? "", r.value, r.field?.unit)}
                                </span>
                              </span>
                            ))}
                          </div>
                        )}
                      </div>
                    ),
                  }
                }
                const name = ref.description || `${ref.moduleName} · ${ref.target}`
                return {
                  id: `${ref.key}:${ref.buildId ?? idx}:${idx}`,
                  content: (
                    <div className="flex flex-col gap-1">
                      <div className="flex min-w-0 items-center gap-2">
                        <ModuleIcon type="factory" icon={icons.get(ref.moduleName)} className="size-4 shrink-0" />
                        {ref.buildDeleted || !ref.buildId ? (
                          <span className="truncate font-medium text-muted-foreground">{name}</span>
                        ) : (
                          <button
                            type="button"
                            className="inline-flex min-w-0 items-center gap-1 truncate text-left font-medium hover:underline"
                            onClick={() => modals.open({ kind: "build", id: ref.buildId! })}
                          >
                            <span className="truncate">{name}</span>
                            <ArrowUpRightIcon className="size-3.5 shrink-0 text-muted-foreground" />
                          </button>
                        )}
                        <Badge variant="outline" className="ml-auto shrink-0 font-mono text-[10px]">
                          {slotBadge}
                        </Badge>
                      </div>
                      <div className="text-xs text-muted-foreground">
                        <span className="font-mono">{ref.moduleName}</span> · <span className="font-mono">{ref.filename}</span> ·{" "}
                        {formatBytes(ref.size)}
                        {ref.format && (
                          <>
                            {" "}
                            · <span className="font-mono">{ref.format}</span>
                          </>
                        )}
                        {ref.platform && <> · {platformLabel(ref.platform)}</>}
                        {ref.buildDeleted && <span className="text-amber-700 dark:text-amber-400"> · source build deleted</span>}
                      </div>
                    </div>
                  ),
                }
              })}
            />
          </InfoCard>
        )}

        {b.bundledInto.length > 0 && (
          <InfoCard title="Bundled into" note={b.bundledInto.length}>
            <IdRows
              rows={b.bundledInto.map((d): IdRow => {
                const name = d.description || `${d.moduleName} · ${d.target}`
                return {
                  id: d.id,
                  content: (
                    <div className="flex flex-col gap-1">
                      <div className="flex min-w-0 items-center gap-2">
                        <ModuleIcon type="factory" icon={icons.get(d.moduleName)} className="size-4 shrink-0" />
                        <button
                          type="button"
                          className="inline-flex min-w-0 items-center gap-1 truncate text-left font-medium hover:underline"
                          onClick={() => modals.open({ kind: "build", id: d.id })}
                        >
                          <span className="truncate">{name}</span>
                          <ArrowUpRightIcon className="size-3.5 shrink-0 text-muted-foreground" />
                        </button>
                        <Badge variant="secondary" className="ml-auto shrink-0 text-[10px]">
                          {STATE_LABEL[d.state] ?? d.state}
                        </Badge>
                      </div>
                      <div className="text-xs text-muted-foreground">
                        <span className="font-mono">{d.moduleName}</span> · <span className="font-mono">{d.target}</span>
                        {d.filename && (
                          <>
                            {" "}
                            · <span className="font-mono">{d.filename}</span>
                          </>
                        )}
                        {d.format && !d.filename && (
                          <>
                            {" "}
                            · <span className="font-mono">{d.format}</span>
                          </>
                        )}
                        {" "}
                        · {platformLabel(d.platform)} · {formatAbsolute(d.createdAt)}
                      </div>
                    </div>
                  ),
                }
              })}
            />
          </InfoCard>
        )}

        {/* The build's own codes; one queued before builds kept them shows its factory's. */}
        {!isBundle &&
          (b.errorCodes.length > 0 ? (
            <ErrorCodes codes={b.errorCodes} drawn={b.uniqueErrorCodes} />
          ) : (
            kind && kind.errorCodes.length > 0 && <ErrorCodes codes={kind.errorCodes} />
          ))}
      </CardColumns>
    </div>
  )
}

/** A hash or an id, with a button that copies it. */
function Copyable({ text, what }: { text: string; what: string }) {
  return (
    <span className="flex min-w-0 items-center gap-1">
      <code className="min-w-0 font-mono text-xs break-all">{text}</code>
      <Button
        type="button"
        variant="ghost"
        size="icon-xs"
        title="Copy"
        aria-label={`Copy the ${what}`}
        onClick={() => copyToClipboard(text, what)}
      >
        <CopyIcon />
      </Button>
    </span>
  )
}

/**
 * The session the build's minions come back to when they restart: its
 * number and host once open, "reserved" until the first start claims it.
 */
function PersistedSession({ id }: { id: string }) {
  const { data, isLoading } = useMinionSession(id)
  const s = data?.minionSession
  let what: ReactNode = null
  if (!isLoading) {
    if (!s) what = <span className="text-muted-foreground">gone</span>
    else if (s.state === "RESERVED") what = <span className="text-muted-foreground">reserved, not claimed yet</span>
    else {
      what = (
        <span>
          #{s.number}
          {s.host && <span className="text-muted-foreground"> · {s.host}</span>}
          {s.state === "CLOSED" && <span className="text-muted-foreground"> · closed</span>}
        </span>
      )
    }
  }
  return (
    <span className="flex min-w-0 flex-col">
      {what}
      <Copyable text={id} what="Session id" />
    </span>
  )
}

/** The suite of a build's crypto ({suite, material}), if any. */
function cryptoSuite(crypto: unknown): string | null {
  const suite = (crypto as { suite?: unknown } | null)?.suite
  return typeof suite === "string" ? suite : null
}

/** One structured artifact metadata entry, masking secret values until revealed. */
function MetadataRowContent({ row }: { row: ReturnType<typeof valueRows>[number] }) {
  const [revealed, setRevealed] = useState(false)
  const isSecret = row.field?.type === "secret"
  const rawText = typeof row.value === "string" ? row.value : formatValue(row.field?.type ?? "", row.value, row.field?.unit)
  const sublabel = [row.field ? row.field.label : row.key, row.field?.group ?? ""].filter(Boolean).join(" · ")

  return (
    <>
      {isSecret ? (
        <span className="flex min-w-0 items-center gap-1">
          <code className="min-w-0 font-mono text-xs break-all">
            {revealed ? rawText : "••••••••••••"}
          </code>
          <Button
            type="button"
            variant="ghost"
            size="icon-xs"
            title={revealed ? "Hide" : "Reveal"}
            aria-label={revealed ? `Hide ${row.field?.label ?? row.key}` : `Reveal ${row.field?.label ?? row.key}`}
            onClick={() => setRevealed((v) => !v)}
          >
            {revealed ? <EyeOffIcon /> : <EyeIcon />}
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-xs"
            title="Copy"
            aria-label={`Copy ${row.field?.label ?? row.key}`}
            onClick={() => copyToClipboard(rawText, row.field?.label ?? row.key)}
          >
            <CopyIcon />
          </Button>
        </span>
      ) : (
        <div className="whitespace-pre-line break-words">
          {formatValue(row.field?.type ?? "", row.value, row.field?.unit)}
        </div>
      )}
      <div className="text-xs text-muted-foreground">{sublabel}</div>
    </>
  )
}
