import { useEffect, useMemo, useState, type ComponentProps } from "react"
import { HammerIcon, PlusIcon } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Input } from "@/components/ui/input"
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import { LeaveJsonDialog } from "@/components/ui/leave-json-dialog"
import { LazyJsonEditor, preloadJsonEditor } from "@/components/ui/lazy-json-editor"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import {
  CARD_GROUND,
  RecordModalBody,
  RecordModalHeader,
  RecordModalMessage,
  RecordModalTitle,
  useCloseGuard,
  useRequestClose,
} from "@/components/ui/record-modal"
import { SettingRow, SettingsSection } from "@/components/ui/settings-rows"
import { cn } from "@/lib/utils"
import { MAX_TASKS_LIMIT } from "@/components/minion-sessions/max-tasks-values"
import { sectionId } from "@/lib/section-id"
import { useRecordModals } from "@/hooks/use-record-modals"
import { useScopedOperation } from "@/hooks/use-scoped-operation"
import type { JsonProblem } from "@/lib/json-edit"
import { whenIdle } from "@/lib/preloadable"
import { useEditorModeStore } from "@/stores/editor-mode"
import { useChannelIcons, useChannelKinds } from "@/graphql/hooks/channel-endpoints"
import { useBuild, useBuildCandidates, useBuildFiles, useCreateBuild, useFactoryIcons, useFactoryKinds, useInvalidateBuildFiles } from "@/graphql/hooks/builds"
import { useMinionSession } from "@/graphql/hooks/minion-sessions"
import { uploadBuildFile } from "@/lib/build-file-upload"
import { errorMessage } from "@/components/modules/management/api-errors"
import { groupByField, type Draft } from "@/components/modules/management/field-values"
import { kindsByName, problemsFromError } from "@/components/endpoints/endpoint-values"
import { BuildFilesContext, type BuildFilesContextValue } from "@/components/builds/build-files-context"
import { FieldRow } from "@/components/builds/build-field-row"
import { ConnectionCard, type EndpointOption } from "@/components/builds/connection-card"
import { FailoverSettings } from "@/components/builds/failover-editor"
import { ConnectionPickerDialog } from "@/components/builds/connection-picker-dialog"
import { SaveEndpointDialog } from "@/components/builds/save-endpoint-dialog"
import { CommandPicker } from "@/components/builds/command-picker"
import { BuildInputsSection } from "@/components/builds/build-inputs-section"
import {
  channelUnusable,
  connectionDraft,
  connectionNames,
  defaultCommands,
  derivedPlatformOf,
  evaluateForm,
  factoryKindsByName,
  fillFromEndpoint,
  initialForm,
  isBundleTarget,
  move,
  onPlatform,
  persistedInput,
  schemaFor,
  type RawFactoryKind,
  pickedCommands,
  platformLabel,
  sourceFromBuild,
  sourceFromBundle,
  withInput,
  withKind,
  effectiveKind,
  targetCommands,
  targetFields,
  usableKinds,
  withPlatform,
  withTarget,
  type BuildForm as Form,
  type BuildRecordLike,
  type CandidateBuild,
  type ChannelKind,
  type ConnectionDraft,
  type FactoryInstanceInfo,
  type FactoryKind,
  type FormSource,
  type PersistedChoice,
} from "@/components/builds/build-values"
import {
  BUILD_JSON_LOCKED,
  buildJson,
  buildJsonHints,
  buildProblemPointer,
  documentInput,
  formDocument,
  formFromDocument,
  readBuildJson,
  type BuildDocument,
} from "@/components/builds/build-json"
import { useCanBuild } from "@/components/builds/build-access"
import { ModuleIcon } from "@/components/modules/module-icon"

/**
 * A new build in the scoped operation (the build modal, ?newBuild=<factory>);
 * with from, filled in from that earlier build ("Build again").
 */
export function BuildEditor({
  factory,
  from: fromId,
  session,
  bundle: bundleId = null,
  target: preferredTarget = null,
}: {
  factory: string
  from: string | null
  /** The session the build persists (Build with persisted session); null for none. */
  session: string | null
  /** Succeeded build ID to bundle into a compatible input slot ("Bundle…"). */
  bundle?: string | null
  /** Preferred target ID when opening the form for a specific target. */
  target?: string | null
}) {
  const scopedOperation = useScopedOperation()
  const fromQuery = useBuild(fromId ?? "")
  const bundleQuery = useBuild(bundleId ?? "")

  if (!scopedOperation) {
    return <NotFound text="Builds belong to an operation: pick one first, in the sidebar." />
  }
  // Empty while loading, as the tables are.
  if (fromQuery.isLoading || bundleQuery.isLoading) return null
  const from = fromQuery.data?.build ?? null
  const bundleBuild = bundleQuery.data?.build ?? null
  // From a session ("Build with persisted session"): that session, fixed.
  // Build again from a build that persists one: a new session by default,
  // that one offered. Otherwise none by default.
  const persisted: PersistedOptions = session
    ? { initial: { kind: "same", id: session }, same: session, fixed: true }
    : from?.persistedSession
      ? { initial: { kind: "new" }, same: from.persistedSession, fixed: false }
      : { initial: { kind: "off" }, same: null, fixed: false }
  return (
    <EditorLoader
      operationId={scopedOperation.id}
      kindName={factory}
      from={from}
      bundleBuild={bundleBuild}
      preferredTarget={preferredTarget}
      persisted={persisted}
    />
  )
}

/** What the persisted-session choice offers: where it starts, the existing session it may keep, and whether it is fixed. */
interface PersistedOptions {
  initial: PersistedChoice
  same: string | null
  fixed: boolean
}

/** Loads what the form needs: the factory kind, the channels, the files, and candidate input builds. */
function EditorLoader({
  operationId,
  kindName,
  from,
  bundleBuild,
  preferredTarget,
  persisted,
}: {
  operationId: string
  kindName: string
  /** The earlier build the form starts from, if any. */
  from: BuildRecordLike | null
  /** The source build to bundle, if opened via "Bundle…". */
  bundleBuild: CandidateBuild | null
  preferredTarget: string | null
  persisted: PersistedOptions
}) {
  const kinds = useFactoryKinds()
  const channelKinds = useChannelKinds()
  const filesQuery = useBuildFiles(operationId)
  const candidatesQuery = useBuildCandidates(operationId)

  if (kinds.isLoading || channelKinds.isLoading || filesQuery.isLoading) return null
  const rawKinds = kinds.data?.factoryKinds ?? []
  const raw = rawKinds.find((k) => k.moduleName === kindName)
  if (!raw) return <NotFound text={`No "${kindName}" factory declares what it builds.`} />
  const allKinds = factoryKindsByName(rawKinds)
  const channels = kindsByName(channelKinds.data?.channelKinds ?? [])
  // A build made again keeps its pin while that instance runs.
  const pin = from?.pinnedInstance
  const initialInstance = pin && raw.instances.some((i) => i.instance === pin) ? pin : ""
  const candidateNodes = candidatesQuery.data?.builds.nodes ?? []
  const candidates: CandidateBuild[] =
    bundleBuild && !candidateNodes.some((b) => b.id === bundleBuild.id)
      ? [bundleBuild, ...candidateNodes]
      : [...candidateNodes]

  return (
    <InstanceEditor
      operationId={operationId}
      raw={raw}
      allKinds={allKinds}
      initialInstance={initialInstance}
      from={from}
      bundleBuild={bundleBuild}
      preferredTarget={preferredTarget}
      channels={channels}
      candidates={candidates}
      files={(filesQuery.data?.buildFiles ?? []).map((f) => ({ id: f.id, name: f.name, size: f.size, mediaType: f.mediaType }))}
      persisted={persisted}
    />
  )
}

/** The form for the instance picked: picking one whose schema differs
 * starts the form again on that schema, with what was filled in carried
 * over (what the new schema lacks drops). */
function InstanceEditor({
  operationId,
  raw,
  allKinds,
  initialInstance,
  from,
  bundleBuild,
  preferredTarget,
  channels,
  candidates,
  files,
  persisted,
}: {
  operationId: string
  raw: RawFactoryKind
  allKinds: ReadonlyMap<string, FactoryKind>
  initialInstance: string
  from: BuildRecordLike | null
  bundleBuild: CandidateBuild | null
  preferredTarget: string | null
  channels: ReadonlyMap<string, ChannelKind>
  candidates: readonly CandidateBuild[]
  files: BuildFilesContextValue["files"]
  persisted: PersistedOptions
}) {
  const [pick, setPick] = useState<{ instance: string; carry: BuildDocument | null; changed: boolean }>({
    instance: initialInstance,
    carry: null,
    changed: false,
  })
  const { key, kind } = schemaFor(raw, pick.instance)
  const source: FormSource | null = from
    ? sourceFromBuild(kind, from, channels)
    : bundleBuild
      ? sourceFromBundle(kind, bundleBuild, preferredTarget, allKinds)
      : preferredTarget
        ? { target: preferredTarget }
        : null
  return (
    <Editor
      key={key}
      operationId={operationId}
      kind={kind}
      allKinds={allKinds}
      instance={pick.instance}
      onInstance={(instance, carry, changed) => setPick({ instance, carry, changed })}
      carried={pick.carry}
      carriedChanged={pick.changed}
      source={source}
      channels={channels}
      candidates={candidates}
      files={files}
      persistedOptions={kind.persistedSessions ? persisted : null}
    />
  )
}

function NotFound({ text }: { text: string }) {
  return <RecordModalMessage icon={<HammerIcon className="size-8 opacity-50" />} title="New build" text={text} />
}

function Editor({
  operationId,
  kind,
  allKinds,
  instance,
  onInstance,
  carried,
  carriedChanged,
  source,
  channels,
  candidates,
  files,
  persistedOptions,
}: {
  operationId: string
  kind: FactoryKind
  allKinds: ReadonlyMap<string, FactoryKind>
  /** The instance the build is pinned to; "" for Auto. Not part of the
   * build's document (the JSON tab), as the factory is not. */
  instance: string
  /** Picks another instance, with the build as filled in so far and
   * whether it was changed from how the form opened. */
  onInstance: (instance: string, carry: BuildDocument, changed: boolean) => void
  /** The build carried over from the form on another schema; it leads over source. */
  carried: BuildDocument | null
  /** The carried build had been changed: closing still asks. */
  carriedChanged: boolean
  source: FormSource | null
  channels: ReadonlyMap<string, ChannelKind>
  candidates: readonly CandidateBuild[]
  files: BuildFilesContextValue["files"]
  /** The persisted-session choice; null where the factory's minions claim none. */
  persistedOptions: PersistedOptions | null
}) {
  const [persisted, setPersisted] = useState<PersistedChoice>(
    (persistedOptions && carried?.persisted) || (persistedOptions?.initial ?? { kind: "off" }),
  )
  // The document as the JSON tab shows it: with the choice, where there is one (never on bundle targets).
  const documentOf = (f: Form): BuildDocument => {
    const doc = formDocument(kind, channels, f)
    const t = kind.targets.find((x) => x.id === f.target)
    return persistedOptions && !isBundleTarget(t) ? { ...doc, persisted } : doc
  }
  const { replace } = useRecordModals()
  const requestClose = useRequestClose()
  const { canWrite, loading: roleLoading } = useCanBuild(operationId)
  const readOnly = !roleLoading && !canWrite
  const channelIcons = useChannelIcons()
  const factoryIcons = useFactoryIcons()
  const candidatesById = useMemo(
    () => new Map(candidates.flatMap((c) => [[c.id, c], [c.id.toLowerCase(), c]])),
    [candidates],
  )
  const filesById = useMemo(
    () => new Map(files.flatMap((f) => [[f.id, f], [f.id.toLowerCase(), f]])),
    [files],
  )

  const [form, setForm] = useState<Form>(() =>
    carried ? formFromDocument(kind, channels, carried) : initialForm(kind, source, channels),
  )
  // The JSON tab edits the same build as text. While it is open the text
  // leads: each version that reads as a build is copied into the form, so
  // Build, the close guard and the Form tab all see it. The modal opens on
  // the tab picked last, in any record's editor (stores/editor-mode).
  const preferred = useEditorModeStore((s) => s.mode)
  const setPreferred = useEditorModeStore((s) => s.setMode)
  const [tab, setTab] = useState(preferred)
  const [jsonText, setJsonText] = useState(() =>
    preferred === "json" ? buildJson(kind, channels, documentOf(form)) : "",
  )
  const [leavingJson, setLeavingJson] = useState(false)
  const read = tab === "json" ? readBuildJson(jsonText, kind, channels, candidatesById, allKinds, filesById) : null
  // The connections' channels and kinds, as text so the hints keep while they hold.
  const connectionKinds = form.connections.map((c) => `${c.moduleName}:${c.kind}`).join(",")
  const hints = useMemo(
    () =>
      buildJsonHints(
        kind,
        channels,
        form.target,
        connectionKinds === ""
          ? []
          : connectionKinds.split(",").map((s) => {
              const [moduleName, connKind] = s.split(":")
              return { moduleName, kind: connKind }
            }),
      ),
    [kind, channels, form.target, connectionKinds],
  )
  // Fetched once the modal has settled, so the JSON tab opens at once.
  useEffect(() => whenIdle(preloadJsonEditor), [])

  // Changed from how it opened, or JSON that no longer reads: closing then
  // asks before throwing it away.
  const [initial] = useState(() => snapshotOf(form))
  const changed = carriedChanged || snapshotOf(form) !== initial
  const saved = useCloseGuard(changed || (read !== null && !read.ok))
  // The endpoint picker: adding a connection, or filling the one keyed fill.
  const [picker, setPicker] = useState<{ open: boolean; fill: string | null }>({ open: false, fill: null })
  // The connections shown open, by key. They start folded, the build's first
  // ones and those filled from an endpoint alike: a blank one opens, as its
  // settings are what comes next.
  const [openConnections, setOpenConnections] = useState<ReadonlySet<string>>(() => new Set())
  const showConnection = (key: string, open: boolean) =>
    setOpenConnections((prev) => {
      if (prev.has(key) === open) return prev
      const next = new Set(prev)
      if (open) next.add(key)
      else next.delete(key)
      return next
    })
  // Saving the connection keyed key as an endpoint.
  const [saving, setSaving] = useState<{ open: boolean; key: string | null }>({ open: false, key: null })
  const [submitted, setSubmitted] = useState(false)
  const [serverErrors, setServerErrors] = useState<Record<string, string>>({})
  const [saveError, setSaveError] = useState<string | null>(null)
  const createBuild = useCreateBuild()
  const invalidateFiles = useInvalidateBuildFiles()
  const pending = createBuild.isPending
  const disabled = pending || readOnly

  const target = kind.targets.find((t) => t.id === form.target)
  const bundle = isBundleTarget(target)
  const activePersistedOptions = bundle ? null : persistedOptions
  const derivedPlatform = derivedPlatformOf(target, form.inputs, candidatesById, allKinds)
  const platformFromFile = !!(target?.platformFrom && form.inputs[target.platformFrom]?.[0]?.source === "file")
  const platformLocked = !!(target?.platformFrom && !platformFromFile)
  const platformFromSlot = target?.platformFrom ? target.inputs.find((s) => s.key === target.platformFrom) : undefined
  const selectablePlatforms =
    platformFromFile && (platformFromSlot?.accepts?.platforms.length ?? 0) > 0
      ? (target?.platforms ?? []).filter((p) => onPlatform({ platforms: platformFromSlot!.accepts!.platforms }, p))
      : (target?.platforms ?? [])
  const effectivePlatform = derivedPlatform !== null && derivedPlatform !== "" ? derivedPlatform : form.platform
  // The picked platform's: a field for others shows once one of them is.
  const fields = targetFields(kind, target, effectivePlatform)
  const { input, errors } = evaluateForm(kind, form, channels, candidatesById, allKinds, filesById)
  const shown: Record<string, string> = { ...(submitted ? errors : {}), ...serverErrors }
  const hasErrors = read
    ? !read.ok || read.problems.length > 0 || persistedJsonProblemOf(read, activePersistedOptions) !== null
    : Object.keys(errors).length > 0
  // The JSON tab marks problems as they appear, as code editors do, and the
  // server's from the last try at their place.
  const persistedJsonProblem =
    read?.ok && read.doc.persisted && activePersistedOptions ? persistedProblem(read.doc.persisted, activePersistedOptions) : null
  const jsonProblems: JsonProblem[] = read?.ok
    ? [
        ...read.problems,
        ...(persistedJsonProblem ? [{ path: "/persisted_session", message: persistedJsonProblem }] : []),
        ...Object.entries(serverErrors)
          .filter(([key]) => key !== "")
          .map(([key, message]) => ({ path: buildProblemPointer(key), message })),
      ]
    : []

  function showJson() {
    setJsonText(buildJson(kind, channels, documentOf(form)))
    setTab("json")
    setPreferred("json")
  }

  // Text that does not read as a build cannot be carried over: ask first.
  function showForm() {
    if (read && !read.ok) setLeavingJson(true)
    else leaveJson()
  }

  function leaveJson() {
    setTab("form")
    setPreferred("form")
  }

  function editJson(text: string) {
    setJsonText(text)
    setServerErrors({})
    const next = readBuildJson(text, kind, channels, candidatesById, allKinds, filesById)
    if (next.ok) {
      setForm(formFromDocument(kind, channels, next.doc))
      if (next.doc.persisted && activePersistedOptions && !persistedProblem(next.doc.persisted, activePersistedOptions)) {
        setPersisted(next.doc.persisted)
      }
    }
  }

  const filesCtx: BuildFilesContextValue = useMemo(
    () => ({
      files,
      upload: async (file, onProgress) => {
        const f = await uploadBuildFile(file, operationId, { onProgress })
        await invalidateFiles(operationId)
        return { id: f.id, name: f.name, size: f.size, mediaType: f.mediaType ?? null }
      },
    }),
    [files, operationId, invalidateFiles],
  )

  function clearServerError(key: string) {
    const hit = (k: string) => (key.endsWith(".") || key.endsWith("[") ? k.startsWith(key) : k === key)
    setServerErrors((prev) => {
      if (!Object.keys(prev).some(hit)) return prev
      return Object.fromEntries(Object.entries(prev).filter(([k]) => !hit(k)))
    })
  }

  function setValueDraft(key: string, d: Draft) {
    setForm((f) => ({ ...f, drafts: { ...f.drafts, [key]: d } }))
    clearServerError(`values.${key}`)
  }

  function pickCommands(picked: string[]) {
    setForm((f) => ({ ...f, commands: pickedCommands(kind, kind.targets.find((t) => t.id === f.target), picked, f.platform) }))
    setServerErrors((prev) => {
      const next = Object.fromEntries(Object.entries(prev).filter(([k]) => !isCommandsKey(k)))
      return Object.keys(next).length === Object.keys(prev).length ? prev : next
    })
  }

  /** Changes connection i; clears the server's errors under clear (keys or prefixes ending in "."). */
  function updateConnection(i: number, update: (c: ConnectionDraft) => ConnectionDraft, ...clear: string[]) {
    setForm((f) => ({ ...f, connections: f.connections.map((c, j) => (j === i ? update(c) : c)) }))
    for (const key of clear) clearServerError(key)
  }

  /** Changes the list of connections. The server's errors name them by position, so they go. */
  function setConnections(update: (cs: ConnectionDraft[]) => ConnectionDraft[]) {
    setForm((f) => ({ ...f, connections: update(f.connections) }))
    setServerErrors((prev) => {
      const next = Object.fromEntries(Object.entries(prev).filter(([k]) => !k.startsWith("connections")))
      return Object.keys(next).length === Object.keys(prev).length ? prev : next
    })
  }

  function addConnection(moduleName: string, ep: EndpointOption | null) {
    setPicker((p) => ({ ...p, open: false }))
    const ch = channels.get(moduleName)
    if (!ch) return
    const c = connectionDraft(kind, ch, { moduleName }, target)
    setConnections((cs) => [...cs, ep ? fillFromEndpoint(c, ch, kind, ep, connectionNames(cs)) : c])
    // A blank one opens: its settings are to be filled in. One from an
    // endpoint has them, and stays a line.
    if (!ep) showConnection(c.key, true)
  }

  function fillConnection(key: string, ep: EndpointOption) {
    setPicker((p) => ({ ...p, open: false }))
    const i = form.connections.findIndex((c) => c.key === key)
    const ch = channels.get(ep.moduleName)
    if (i < 0 || !ch) return
    const taken = connectionNames(form.connections).filter((_, j) => j !== i)
    updateConnection(
      i,
      (c) => fillFromEndpoint(c, ch, kind, ep, taken),
      `connections[${i}].settings.`,
      `connections[${i}].values.`,
      `connections[${i}].kind`,
      `connections[${i}].name`,
    )
  }

  /**
   * Opens the connections errs marks, to stay open once fixed: a card shows
   * its errors open anyway, but would fold again under the hand fixing them.
   */
  function openFailing(errs: Record<string, string>) {
    const keys = form.connections
      .filter((_, i) => Object.keys(errs).some((k) => k === `connections[${i}]` || k.startsWith(`connections[${i}].`)))
      .map((c) => c.key)
    if (keys.length > 0) setOpenConnections((prev) => new Set([...prev, ...keys]))
  }

  async function submit() {
    setSubmitted(true)
    setSaveError(null)
    if (read && !read.ok) setSaveError(`The JSON is not a build: ${read.message}`)
    openFailing(errors)
    if (hasErrors || readOnly) return
    // From the JSON tab, what it holds as it reads, without a trip through
    // the form's fields.
    const request = read?.ok ? documentInput(read.doc, kind) : input
    const reqTarget = kind.targets.find((t) => t.id === request.target)
    const reqBundle = isBundleTarget(reqTarget)
    try {
      const res = await createBuild.mutateAsync({
        operationId,
        input: {
          description: request.description,
          moduleName: kind.name,
          target: request.target,
          platform: request.platform || null,
          values: request.values,
          ...(request.inputs ? { inputs: request.inputs } : {}),
          ...(reqBundle
            ? {}
            : {
                commands: request.commands,
                connections: request.connections,
                failover: request.failover,
                maxTasks: kind.maxTasks ? request.maxTasks : null,
                compression: kind.compression ? request.compression : null,
                uniqueErrorCodes: kind.errorCodesPerBuild ? request.uniqueErrorCodes : null,
                commandLoader: reqTarget?.hasCommandLoader ? request.commandLoader : null,
                ...(activePersistedOptions
                  ? persistedInput(read?.ok && read.doc.persisted ? read.doc.persisted : persisted)
                  : {}),
              }),
          instance: instance || null,
        },
      })
      toast.success(reqBundle ? "Bundle queued" : "Build queued")
      saved()
      // In the form's place: closing the build goes back where the form would.
      replace({ kind: "build", id: res.createBuild.id })
    } catch (err) {
      const problems = problemsFromError(err)
      setServerErrors(problems)
      openFailing(problems)
      setSaveError(
        problems[""] ??
          (problems.persistedSession && `The persisted session: ${problems.persistedSession}`) ??
          (problems.instance && `The instance: ${problems.instance}`) ??
          (problems.instances && `No running instance can build it: ${problems.instances}`) ??
          (Object.keys(problems).length > 0
            ? "Some settings were rejected; see the marked fields."
            : errorMessage(err, "Failed to start the build")),
      )
    }
  }

  const groups = groupByField(fields, (f) => f)
  // The picked platform's: a command for others shows once one of them is.
  const commands = targetCommands(kind, target, form.platform)
  const defaults = defaultCommands(kind, target, form.platform)
  const commandsError = Object.entries(shown).find(([k]) => isCommandsKey(k))?.[1]
  // The channels the target speaks, for a new connection, and their endpoints.
  const speaks = (target?.channels ?? []).map((c) => ({ name: c.moduleName, why: channelUnusable(target, c.moduleName, channels) }))
  const usable = speaks.filter((c) => c.why === null).map((c) => c.name)
  // The connection kinds those channels can be used with, for their endpoints.
  const usableConnKinds = [...new Set(usable.flatMap((m) => usableKinds(target, channels.get(m), m)))]
  const filling = form.connections.findIndex((c) => c.key === picker.fill)
  const savingIndex = form.connections.findIndex((c) => c.key === saving.key)
  const savingConnection = savingIndex < 0 ? undefined : form.connections[savingIndex]
  const pick: Omit<
    ComponentProps<typeof ConnectionPickerDialog>,
    "open" | "onClose" | "operationId" | "channels" | "channelIcons"
  > =
    filling < 0
      ? {
          title: "Add connection",
          description: "Pick an endpoint to copy its settings, then change what you need, or start a blank connection.",
          kinds: usable,
          connectionKinds: usableConnKinds,
          blank: speaks,
          onEndpoint: (ep) => addConnection(ep.moduleName, ep),
          onBlank: (moduleName) => addConnection(moduleName, null),
        }
      : {
          title: `Fill connection ${filling + 1} from an endpoint`,
          description: `Its kind and settings become the endpoint's, and its name and description too unless you wrote your own. The ${kind.name} parameters stay as they are where the kind keeps them.`,
          kinds: [form.connections[filling].moduleName],
          connectionKinds: usableKinds(
            target,
            channels.get(form.connections[filling].moduleName),
            form.connections[filling].moduleName,
          ),
          onEndpoint: (ep) => fillConnection(form.connections[filling].key, ep),
        }

  return (
    <BuildFilesContext.Provider value={filesCtx}>
      <form
        className="flex min-h-0 flex-1 flex-col"
        onSubmit={(e) => {
          e.preventDefault()
          void submit()
        }}
      >
        <Tabs
          value={tab}
          onValueChange={(v) => (v === "json" ? showJson() : showForm())}
          className="min-h-0 flex-1 gap-0"
        >
        <RecordModalHeader>
          {/* The factory's icon as large as in the builds table, beside the
              title and, under it, the factory and how many of it run. */}
          <div className="flex min-w-0 items-center gap-3">
            <ModuleIcon type="factory" icon={kind.icon} className="size-9" />
            <div className="flex min-w-0 flex-col">
              <RecordModalTitle>{bundle ? "New bundle" : "New build"}</RecordModalTitle>
              <span className="truncate text-sm text-muted-foreground">
                <span className="font-mono">{kind.name}</span> factory · {kind.instances} running
                {!bundle && persisted.kind === "same" && <PersistedSessionNote id={persisted.id} />}
                {!bundle && persisted.kind === "new" && <span className="text-foreground"> · a new persisted session</span>}
              </span>
            </div>
          </div>
          <div className="flex items-center gap-2 sm:ml-auto">
            <TabsList>
              <TabsTrigger value="form">Form</TabsTrigger>
              <TabsTrigger value="json">JSON</TabsTrigger>
            </TabsList>
            {readOnly ? (
              <span className="text-sm text-muted-foreground">Read-only — needs operator in this operation</span>
            ) : (
              <>
                {submitted && hasErrors && (
                  <span className="text-sm text-destructive">
                    {read ? "Fix the marked problems" : "Fix the marked fields"}
                  </span>
                )}
                <Button type="button" variant="outline" onClick={requestClose} disabled={pending}>
                  Cancel
                </Button>
                <Button type="submit" disabled={pending}>
                  {pending ? "Starting..." : "Build"}
                </Button>
              </>
            )}
          </div>
        </RecordModalHeader>

        <TabsContent value="form" className="flex min-h-0 flex-col">
        <RecordModalBody>
        <div className="px-8 py-6">
        <div className="@container/settings min-w-0">
        <div className="flex flex-col gap-8">
          {saveError && <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{saveError}</div>}

          <SettingsSection id={sectionId(WHAT_TO_BUILD)} title={WHAT_TO_BUILD}>
            <SettingRow
              id="build-description"
              label="Description"
              required
              help="What this build is for, for the rest of the team. Core keeps it with the build; the factory and the minion never get it."
              error={shown.description}
            >
              <Textarea
                id="build-description"
                value={form.description}
                onChange={(e) => {
                  const description = e.target.value
                  setForm((f) => ({ ...f, description }))
                  clearServerError("description")
                }}
                rows={2}
                maxLength={500}
                placeholder="e.g. Service build for the EU front's dry run"
                disabled={disabled}
                aria-invalid={!!shown.description || undefined}
              />
            </SettingRow>
            <SettingRow id="build-target" label="Target" required help={target?.description ?? "What the factory produces."} error={shown.target}>
              <Select
                value={form.target === "" ? null : form.target}
                onValueChange={(v) => {
                  if (typeof v === "string") setForm((f) => withTarget(kind, f, v, candidatesById, allKinds))
                }}
                disabled={disabled}
              >
                <SelectTrigger id="build-target" className="w-full max-w-80">
                  <SelectValue placeholder="Select…" />
                </SelectTrigger>
                <SelectContent>
                  {kind.targets.map((t) => (
                    <SelectItem
                      key={t.id}
                      value={t.id}
                      description={[t.kind === "bundle" ? "bundle" : "", t.description ?? t.format].filter(Boolean).join(" · ")}
                    >
                      {t.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </SettingRow>
            <SettingRow
              id="build-platform"
              label="Platform"
              required={!platformLocked}
              help={
                platformLocked
                  ? `Derived automatically from input "${platformFromSlot?.label ?? target?.platformFrom}".`
                  : platformFromFile
                    ? `Raw files carry no verified platform: choose the platform of "${platformFromSlot?.label ?? target?.platformFrom}".`
                    : bundle
                      ? "Target platform of the produced bundle."
                      : "Where the minion runs."
              }
              error={shown.platform}
            >
              {platformLocked ? (
                <div className="flex h-8 w-full max-w-80 items-center rounded-lg border bg-muted/40 px-2.5 text-sm text-muted-foreground">
                  {effectivePlatform ? (
                    <>
                      <span className="text-foreground">{platformLabel(effectivePlatform)}</span>
                      <span className="ml-1.5 font-mono text-xs">({effectivePlatform})</span>
                    </>
                  ) : (
                    <span>
                      From <span className="font-mono">{target?.platformFrom}</span> once picked
                    </span>
                  )}
                </div>
              ) : (
                <Select
                  value={form.platform === "" ? null : form.platform}
                  onValueChange={(v) => setForm((f) => withPlatform(kind, f, typeof v === "string" ? v : ""))}
                  disabled={disabled || !target}
                >
                  <SelectTrigger id="build-platform" className="w-full max-w-80">
                    <SelectValue placeholder="Select…" />
                  </SelectTrigger>
                  <SelectContent>
                    {selectablePlatforms.map((p) => (
                      <SelectItem key={p} value={p} description={p}>
                        {platformLabel(p)}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
            </SettingRow>
            <SettingRow
              id="build-instance"
              label="Instance"
              help="The factory instance that builds it. Auto: any running one that can."
              error={shown.instance ?? shown.instances}
            >
              <Select
                value={instance === "" ? AUTO : instance}
                onValueChange={(v) => {
                  clearServerError("instance")
                  clearServerError("instances")
                  onInstance(typeof v === "string" && v !== AUTO ? v : "", documentOf(form), changed)
                }}
                disabled={disabled}
              >
                <SelectTrigger id="build-instance" className="w-full max-w-80">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={AUTO}>Auto</SelectItem>
                  {kind.instanceList.map((i) => (
                    <SelectItem key={i.instance} value={i.instance} description={instanceNote(kind, i, form.commands)}>
                      <span className="font-mono">{i.instance}</span>
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </SettingRow>
            {activePersistedOptions && (
              <SettingRow
                id="build-persisted"
                label="Persisted session"
                help="A minion that comes back to its session when it restarts, instead of opening a new one. Chosen now; it cannot change once built."
                error={shown.persistedSession}
              >
                <PersistedSessionChoice
                  options={activePersistedOptions}
                  value={persisted}
                  onChange={setPersisted}
                  disabled={disabled}
                />
              </SettingRow>
            )}
            {!bundle && kind.compression && (
              <SettingRow
                id="build-compression"
                label="Compress messages"
                help="Each item that shrinks goes deflated, both ways: text output and listings to a fifth or less. Off shows no compression in the traffic's sizes."
              >
                <Switch
                  id="build-compression"
                  checked={form.compression}
                  onCheckedChange={(compression) => setForm((f) => ({ ...f, compression }))}
                  disabled={disabled}
                />
              </SettingRow>
            )}
            {!bundle && kind.errorCodesPerBuild && (
              <SettingRow
                id="build-unique-error-codes"
                label="Unique error codes"
                help="Core draws this build's own exit codes, from 3 to 255, for each of the factory's error codes but the fixed ones: two builds exit with different codes for the same error. The build's Overview lists them. Off: the factory's codes."
              >
                <Switch
                  id="build-unique-error-codes"
                  checked={form.uniqueErrorCodes}
                  onCheckedChange={(uniqueErrorCodes) => setForm((f) => ({ ...f, uniqueErrorCodes }))}
                  disabled={disabled}
                />
              </SettingRow>
            )}
          </SettingsSection>

          {target && target.inputs.length > 0 && (
            <BuildInputsSection
              target={target}
              inputs={form.inputs}
              candidates={candidates}
              candidatesById={candidatesById}
              allKinds={allKinds}
              icons={factoryIcons}
              errors={shown}
              disabled={disabled}
              onChange={(slotKey, items) => {
                setForm((f) => withInput(kind, f, slotKey, items, candidatesById, allKinds))
                clearServerError(`inputs.${slotKey}`)
                clearServerError(`inputs.${slotKey}.`)
                clearServerError(`inputs.${slotKey}[`)
                clearServerError("inputs")
                if (target.platformFrom === slotKey) clearServerError("platform")
              }}
            />
          )}

          {!bundle && kind.commands.length > 0 && (
            <CommandPicker
              id={sectionId(COMMANDS)}
              title={COMMANDS}
              commands={commands}
              picked={form.commands}
              defaults={defaults}
              targetId={target?.id}
              commandLoader={Boolean(target?.hasCommandLoader && form.commandLoader)}
              onChange={pickCommands}
              error={commandsError}
              disabled={disabled}
            >
              {target?.hasCommandLoader && (
                <SettingRow
                  id="build-command-loader"
                  label="Command loader"
                  help="Includes the runtime command loader so open sessions can load and unload dynamic commands on the fly. Turn off to build a static minion containing only the commands selected above."
                  error={shown.commandLoader}
                >
                  <Switch
                    id="build-command-loader"
                    checked={form.commandLoader}
                    onCheckedChange={(commandLoader) => setForm((f) => ({ ...f, commandLoader }))}
                    disabled={disabled}
                  />
                </SettingRow>
              )}
              {target?.helloHook && (
                <SettingRow
                  id="build-hello-hook"
                  label="Hello hook"
                  help={
                    target.helloHook.required
                      ? "Incoming sessions of this target require an online factory instance to answer factory.hello before opening."
                      : "Incoming sessions of this target call factory.hello to enrich hello_response; if the factory is offline, sessions still open without hook data."
                  }
                >
                  <div className="text-xs text-muted-foreground pt-1.5">
                    {[
                      target.helloHook.required ? "Required" : "Best-effort",
                      target.helloHook.rehello && "runs on rehello",
                      `timeout ${target.helloHook.timeout}`,
                      target.helloHook.apiScopes.length > 0 && `API scopes: ${target.helloHook.apiScopes.join(", ")}`,
                    ]
                      .filter(Boolean)
                      .join(" · ")}
                  </div>
                </SettingRow>
              )}
              {kind.maxTasks && (
                <SettingRow
                  id="build-max-tasks"
                  label="Tasks at once"
                  help={`How many tasks the minion runs at once, 0 to ${MAX_TASKS_LIMIT}; 0: none until its session sets more. Its sessions change it live.`}
                  error={shown.maxTasks}
                >
                  <Input
                    id="build-max-tasks"
                    value={form.maxTasks}
                    onChange={(e) => {
                      const maxTasks = e.target.value
                      setForm((f) => ({ ...f, maxTasks }))
                      setServerErrors((prev) => Object.fromEntries(Object.entries(prev).filter(([k]) => k !== "maxTasks")))
                    }}
                    inputMode="numeric"
                    max={MAX_TASKS_LIMIT}
                    className="w-24"
                    aria-invalid={!!shown.maxTasks}
                    disabled={disabled}
                  />
                </SettingRow>
              )}
            </CommandPicker>
          )}

          {groups.map((g) => (
            <SettingsSection key={g.group} id={sectionId(g.group)} title={g.group}>
              {g.items.map((f) => (
                <FieldRow
                  key={f.key}
                  idPrefix="build"
                  field={f}
                  draft={form.drafts[f.key]}
                  onChange={(d) => setValueDraft(f.key, d)}
                  error={shown[`values.${f.key}`]}
                  disabled={disabled}
                />
              ))}
            </SettingsSection>
          ))}

          {!bundle && (
            <>
              <section id={sectionId(CONNECTIONS)} className="scroll-mt-6" aria-labelledby={`${sectionId(CONNECTIONS)}-title`}>
                <h2 id={`${sectionId(CONNECTIONS)}-title`} className="mb-3 border-b pb-2 text-xs font-medium uppercase tracking-wide text-muted-foreground">
                  {CONNECTIONS}
                </h2>
                <div className="flex flex-col gap-3">
                  <p className="text-sm text-muted-foreground">
                    How the minion reaches its channels, tried in this order. Fill the settings in, or from one of the
                    operation&apos;s endpoints and then change what you need: they are copied, so editing the endpoint later
                    changes nothing here.
                  </p>
                  {shown.connections && <p className="text-sm text-destructive">{shown.connections}</p>}
                  {/* The cards on their ground (CARD_GROUND), the rest of the form on the modal's surface. */}
                  <div className={cn("flex flex-col gap-3 rounded-xl p-3", CARD_GROUND)}>
                    {form.connections.map((c, i) => {
                      const at = `connections[${i}]`
                      const ch = channels.get(c.moduleName)
                      return (
                        <ConnectionCard
                          key={c.key}
                          id={connectionSectionId(c.key)}
                          open={openConnections.has(c.key)}
                          onOpenChange={(open) => showConnection(c.key, open)}
                          operationId={operationId}
                          index={i}
                          count={form.connections.length}
                          connection={c}
                          kind={kind}
                          kinds={usableKinds(target, ch, c.moduleName)}
                          channel={ch}
                          channelIcon={channelIcons.get(c.moduleName)}
                          errors={shown}
                          disabled={disabled}
                          onKind={(k) =>
                            updateConnection(i, (x) => withKind(x, k, ch, kind), `${at}.kind`, `${at}.settings.`, `${at}.values.`)
                          }
                          onName={(name) => updateConnection(i, (x) => ({ ...x, name, named: name.trim() !== "" }), `${at}.name`)}
                          onDescription={(description) =>
                            updateConnection(i, (x) => ({ ...x, description, described: description.trim() !== "" }), `${at}.description`)
                          }
                          onSetting={(key, d) =>
                            updateConnection(i, (x) => ({ ...x, settings: { ...x.settings, [key]: d } }), `${at}.settings.${key}`)
                          }
                          onParam={(key, d) => updateConnection(i, (x) => ({ ...x, drafts: { ...x.drafts, [key]: d } }), `${at}.values.${key}`)}
                          onFill={() => setPicker({ open: true, fill: c.key })}
                          onSave={() => setSaving({ open: true, key: c.key })}
                          onMove={(by) => setConnections((cs) => move(cs, i, by))}
                          onRemove={() => setConnections((cs) => cs.filter((_, j) => j !== i))}
                          buildFailAfter={form.failover.fail_after}
                          onFailover={(failover) => updateConnection(i, (x) => ({ ...x, failover }), `${at}.failover.`)}
                        />
                      )
                    })}
                    <Button
                      type="button"
                      variant="outline"
                      className="self-start"
                      disabled={disabled || speaks.length === 0}
                      onClick={() => setPicker({ open: true, fill: null })}
                    >
                      <PlusIcon />
                      Add connection
                    </Button>
                  </div>
                </div>
              </section>
              <FailoverSettings
                id={sectionId(FAILOVER)}
                value={form.failover}
                onChange={(failover) => {
                  setForm((f) => ({ ...f, failover }))
                  setServerErrors((prev) => Object.fromEntries(Object.entries(prev).filter(([k]) => !k.startsWith("failover."))))
                }}
                errors={shown}
                disabled={disabled}
                honored={!!kind.failover}
                factory={kind.name}
                connections={form.connections.length}
              />
              <ConnectionPickerDialog
                open={picker.open}
                onClose={() => setPicker((p) => ({ ...p, open: false }))}
                operationId={operationId}
                channels={channels}
                channelIcons={channelIcons}
                {...pick}
              />
              <SaveEndpointDialog
                open={saving.open && savingIndex >= 0}
                onClose={() => setSaving((s) => ({ ...s, open: false }))}
                operationId={operationId}
                factory={kind.name}
                channel={savingConnection && channels.get(savingConnection.moduleName)}
                channelIcon={savingConnection && channelIcons.get(savingConnection.moduleName)}
                connection={savingConnection}
                connectionKind={
                  savingConnection
                    ? effectiveKind(savingConnection, target, channels.get(savingConnection.moduleName))
                    : ""
                }
                index={savingIndex}
              />
            </>
          )}
        </div>
        </div>
        </div>
        </RecordModalBody>
        </TabsContent>

        <TabsContent value="json" className="flex min-h-0 flex-col gap-3 px-4 py-4">
          {saveError && <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{saveError}</div>}
          <LazyJsonEditor
            value={jsonText}
            onChange={editJson}
            locked={BUILD_JSON_LOCKED}
            problems={jsonProblems}
            hints={hints}
            readOnly={disabled}
            fileName={`${kind.name}.build.json`}
            aria-label="The build as JSON"
            className="flex-1 rounded-md border"
          />
          <p className="text-xs text-muted-foreground">
            <code className="font-mono">commands</code> are what the minion can do; the target&apos;s required ones stay
            in. Values show the factory&apos;s and the channels&apos; defaults; one left at its default, or emptied, is
            left to the default. A connection&apos;s <code className="font-mono">settings</code> are its channel&apos;s, its{" "}
            <code className="font-mono">values</code> the factory&apos;s for that channel.{" "}
            <code className="font-mono">factory</code> is locked. Suggestions appear as you type; Ctrl+Space (⌥I on a
            Mac) asks for them.
          </p>
        </TabsContent>
        </Tabs>

        <LeaveJsonDialog
          open={leavingJson}
          what="a build"
          problem={read && !read.ok ? read.message : ""}
          onStay={() => setLeavingJson(false)}
          onLeave={() => {
            setLeavingJson(false)
            leaveJson()
          }}
        />
      </form>
    </BuildFilesContext.Provider>
  )
}

/**
 * What the form holds, for telling whether it changed: the connections'
 * bookkeeping (keys, notes, what filled them) aside, which the JSON tab
 * renews on every edit.
 */
function snapshotOf(form: Form): string {
  return JSON.stringify({
    ...form,
    connections: form.connections.map((c) => ({
      moduleName: c.moduleName,
      kind: c.kind,
      name: c.name,
      description: c.description,
      settings: c.settings,
      drafts: c.drafts,
      failover: c.failover ?? null,
    })),
  })
}

/** The form's own sections, around the factory's groups of fields. */
/** A connection's card: its anchor. */
function connectionSectionId(key: string): string {
  return `section-${key}`
}

const WHAT_TO_BUILD = "What to build"
const COMMANDS = "Commands"
const CONNECTIONS = "Connections"
const FAILOVER = "Failover"

/** The Instance select's value for Auto: no instance id is empty. */
const AUTO = "auto"

/** The picked commands instance does not declare. */
function lacking(i: FactoryInstanceInfo, picked: readonly string[]): string[] {
  return picked.filter((c) => !i.commands.includes(c))
}

/** What an instance's option says: its version, a development instance,
 * a schema version other than the form's, and the picked commands it
 * lacks (picking it drops them). */
function instanceNote(kind: FactoryKind, i: FactoryInstanceInfo, picked: readonly string[]): string {
  const parts = [i.version]
  if (i.dev) parts.push("development")
  if (i.schemaVersion !== kind.version) parts.push(`schema v${i.schemaVersion}`)
  const missing = lacking(i, picked)
  if (missing.length > 0) parts.push(`lacks ${missing.join(", ")}`)
  return parts.join(" · ")
}

/** A problem's key that is the commands': "commands", "commands[2]". */
const isCommandsKey = (key: string) => key === "commands" || key.startsWith("commands[")

/** Which session the build persists: its minions come back to it when they restart. */
function PersistedSessionNote({ id }: { id: string }) {
  const { data } = useMinionSession(id)
  const s = data?.minionSession
  return (
    <span
      className="text-foreground"
      title="Its minions claim this session when they start, so a restarted minion comes back to it instead of opening a new one."
    >
      {" "}
      · persists session {s ? `#${s.number}${s.host ? ` (${s.host})` : ""}` : id.slice(0, 8)}
    </span>
  )
}

/** What is wrong with a persisted-session choice the JSON tab makes; null when nothing. */
function persistedProblem(c: PersistedChoice, o: PersistedOptions): string | null {
  if (o.fixed && !(c.kind === "same" && c.id === o.same)) return `Must stay ${o.same}: this build is made from that session`
  if (c.kind === "same" && c.id !== o.same) {
    return o.same ? `Only ${o.same}, the session the earlier build persists, or true for a new one` : "Only true (a new session) or false here"
  }
  return null
}

function persistedJsonProblemOf(read: ReturnType<typeof readBuildJson> | null, o: PersistedOptions | null): string | null {
  return read?.ok && read.doc.persisted && o ? persistedProblem(read.doc.persisted, o) : null
}

/**
 * The choice of persisted session: off, a new one, or the one the earlier
 * build persists (unless it is closed). Fixed when the build is made from a
 * session.
 */
function PersistedSessionChoice({
  options,
  value,
  onChange,
  disabled,
}: {
  options: PersistedOptions
  value: PersistedChoice
  onChange: (c: PersistedChoice) => void
  disabled: boolean
}) {
  const { data, isLoading } = useMinionSession(options.same ?? "")
  const same = data?.minionSession
  const sameLabel = same
    ? same.state === "RESERVED"
      ? "The same session (reserved, not claimed yet)"
      : `The same session: #${same.number}${same.host ? ` (${same.host})` : ""}`
    : "The same session"
  if (options.fixed) {
    return (
      <span className="text-sm">
        {sameLabel}
        <span className="text-muted-foreground"> · replaces the minion running there when it starts</span>
      </span>
    )
  }
  // The earlier build's session, offered while it is open or reserved.
  const offerSame = options.same !== null && !isLoading && same != null && same.state !== "CLOSED"
  const key = value.kind
  return (
    <Select
      value={key}
      onValueChange={(v) => {
        if (v === "off") onChange({ kind: "off" })
        else if (v === "new") onChange({ kind: "new" })
        else if (v === "same" && options.same) onChange({ kind: "same", id: options.same })
      }}
      disabled={disabled}
    >
      <SelectTrigger id="build-persisted" className="w-full max-w-80">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="off" description="Each start of the minion opens a new session">
          Off
        </SelectItem>
        <SelectItem value="new" description="Reserved with the build; the minion's first start opens it">
          A new persisted session
        </SelectItem>
        {(offerSame || key === "same") && (
          <SelectItem value="same" description="Replaces the minion running there when it starts">
            {sameLabel}
          </SelectItem>
        )}
      </SelectContent>
    </Select>
  )
}
