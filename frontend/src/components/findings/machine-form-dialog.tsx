import { type FormEvent, useState } from "react"
import { useLocation, useNavigate } from "react-router"
import {
  ChevronDownIcon,
  CopyIcon,
  NetworkIcon,
  SquareTerminalIcon,
  TableIcon,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import { useFindingsStore } from "@/stores/findings"
import { useMachineStore } from "@/stores/machines"
import {
  useCreateMachine,
  useMachineSessions,
  useUpdateMachine,
} from "@/graphql/hooks/machines"
import { useNow } from "@/hooks/use-now"
import { useRecordModals } from "@/hooks/use-record-modals"
import { useScopedOperationId } from "@/hooks/use-scoped-operation"
import { useInteractWithSession } from "@/components/minion-sessions/use-interact"
import { formatAgo } from "@/lib/relative-time"
import {
  STANDING_DOT_CLASS,
  shortSessionUser,
  sortMachineSessions,
  type LinkedMachineSession,
  type SessionStanding,
} from "@/components/findings/machine-sessions-utils"
import { MachineFormFields } from "@/components/findings/machine-form-fields"
import {
  MachineImportStep,
  type MachineImportSection,
} from "@/components/findings/machine-import-step"
import {
  emptyMachineFormValues,
  interfaceDraftsToInputs,
  loginDraftsToInputs,
  machineFormValuesFromWire,
  mergeInterfaceDrafts,
  mergeLoginDrafts,
  mergeRouteDrafts,
  routeDraftsToInputs,
  type MachineFormValues,
} from "@/components/findings/machine-drafts"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { ErrorBanner } from "@/components/ui/error-banner"
import { cn } from "@/lib/utils"

interface MachineFormDialogProps {
  operationId?: string
}

// Two sub-views share one set of form values: the normal field editor
// (importSection === null) and the "Magic" command-output importer tailored to
// the section whose trigger was clicked. Saving always happens from the form.
const IMPORT_SECTION_LABEL: Record<MachineImportSection, string> = {
  interfaces: "Network interfaces",
  routes: "Routes",
  logins: "User footprints",
}

const IMPORT_SECTION_DESCRIPTION: Record<MachineImportSection, string> = {
  interfaces: "Paste interface output to fill this machine's network interfaces.",
  routes: "Paste routing-table output to fill this machine's gatewayed routes.",
  logins:
    "Paste login-history output to fill observed user footprints on this machine.",
}

// One dialog covers both create and edit (selected === null → create).
// Mounted once in AppLayout so a machine can be opened in-place from any page
// (Sessions, Findings, Wiki, Drawings).
export function MachineFormDialog({ operationId }: MachineFormDialogProps) {
  const scopedOperationId = useScopedOperationId()
  const formDialogOpen = useMachineStore((s) => s.formDialogOpen)
  const selected = useMachineStore((s) => s.selected)
  const closeFormDialog = useMachineStore((s) => s.closeFormDialog)
  const setView = useMachineStore((s) => s.setView)
  const setActiveTab = useFindingsStore((s) => s.setActiveTab)
  const location = useLocation()
  const navigate = useNavigate()
  // Owned here (not in MachineForm) so the dialog's close request (X button,
  // Escape, backdrop) can step back from the "Magic" import view to the form
  // instead of dismissing the whole dialog.
  const [importSection, setImportSection] =
    useState<MachineImportSection | null>(null)

  const effectiveOperationId =
    operationId ?? selected?.operationId ?? scopedOperationId ?? ""

  // If the subject changes while open (MachineForm remounts via its key), the
  // form state resets — reset the step with it so the new subject never
  // mounts straight into a stale import screen. Render-time reset, same
  // pattern as credential-picker-dialog.tsx.
  const subjectKey = selected ? `${selected.id}:${selected.rev}` : "create"
  const [prevSubjectKey, setPrevSubjectKey] = useState(subjectKey)
  if (prevSubjectKey !== subjectKey) {
    setPrevSubjectKey(subjectKey)
    setImportSection(null)
  }

  // Resets the step so reopening never lands on a stale import screen.
  function handleClose() {
    setImportSection(null)
    closeFormDialog()
  }

  function jumpToFindings(targetView: "table" | "topology") {
    setActiveTab("machines")
    setView(targetView)
    handleClose()
    if (!location.pathname.startsWith("/findings")) {
      navigate("/findings")
    }
  }

  const onFindings = location.pathname.startsWith("/findings")

  return (
    <Dialog
      open={formDialogOpen}
      onOpenChange={(open) => {
        if (open) return
        if (importSection !== null) setImportSection(null)
        else handleClose()
      }}
    >
      <DialogContent className="grid-rows-[auto_minmax(0,1fr)] max-h-[calc(100dvh-2rem)] sm:max-w-3xl">
        <DialogHeader>
          <div className="flex flex-wrap items-center justify-between gap-2 pr-6">
            <DialogTitle>
              {importSection
                ? `Magic paste — ${IMPORT_SECTION_LABEL[importSection]}`
                : selected
                  ? "Edit machine"
                  : "Add machine"}
            </DialogTitle>
            {selected && importSection === null && (
              <div className="flex items-center gap-1">
                {!onFindings && (
                  <Button
                    type="button"
                    variant="ghost"
                    size="xs"
                    onClick={() => jumpToFindings("table")}
                    title="Open Findings → Machines table"
                  >
                    <TableIcon className="size-3.5" />
                    Findings
                  </Button>
                )}
                <Button
                  type="button"
                  variant="ghost"
                  size="xs"
                  onClick={() => jumpToFindings("topology")}
                  title="Open Findings → Machines topology map"
                >
                  <NetworkIcon className="size-3.5" />
                  Topology
                </Button>
              </div>
            )}
          </div>
          <DialogDescription>
            {importSection
              ? IMPORT_SECTION_DESCRIPTION[importSection]
              : selected
                ? "Update hostname, description, OS, interfaces, routes, and user footprints."
                : "Record a discovered machine — its interfaces, routes, and user footprints describe where it sits on the target network."}
          </DialogDescription>
        </DialogHeader>
        {/* Remount the form when the subject changes so its initial state
            re-seeds from the selected machine (or resets for create). Avoids
            setState-in-effect. */}
        <MachineForm
          key={subjectKey}
          operationId={effectiveOperationId}
          machine={selected}
          importSection={importSection}
          onImportSectionChange={setImportSection}
          onSaved={handleClose}
          onClose={handleClose}
        />
      </DialogContent>
    </Dialog>
  )
}

interface MachineFormProps {
  operationId: string
  machine: MachineFieldsFragment | null
  // Owned by the dialog (not local state) so its close request can step back
  // from the importer instead of dismissing.
  importSection: MachineImportSection | null
  onImportSectionChange: (section: MachineImportSection | null) => void
  onSaved: () => void
  onClose: () => void
}

function MachineForm({
  operationId,
  machine,
  importSection,
  onImportSectionChange,
  onSaved,
  onClose,
}: MachineFormProps) {
  const createMachine = useCreateMachine()
  const updateMachine = useUpdateMachine()
  const [values, setValues] = useState<MachineFormValues>(() =>
    machine ? machineFormValuesFromWire(machine) : emptyMachineFormValues(),
  )
  const [error, setError] = useState<string | null>(null)

  const isPending = createMachine.isPending || updateMachine.isPending

  if (importSection !== null) {
    return (
      <MachineImportStep
        section={importSection}
        os={values.os}
        onBack={() => onImportSectionChange(null)}
        onApply={(patch) => {
          setValues((v) => ({
            ...v,
            ...(patch.hostname && !v.hostname.trim() && { hostname: patch.hostname }),
            ...(patch.interfaces && {
              interfaces: mergeInterfaceDrafts(v.interfaces, patch.interfaces),
            }),
            ...(patch.routes && {
              routes: mergeRouteDrafts(v.routes, patch.routes),
            }),
            ...(patch.logins && {
              logins: mergeLoginDrafts(v.logins, patch.logins),
            }),
          }))
          onImportSectionChange(null)
        }}
      />
    )
  }

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setError(null)
    // Always send the full lists (never omit): on update an omitted list
    // means "leave unchanged" server-side, which would make clearing the
    // last interface/route impossible.
    const input = {
      hostname: values.hostname.trim(),
      description: values.description.trim(),
      os: values.os.trim(),
      // Always sent (never omitted) for the same reason as the lists:
      // empty string = "clear back to the OS-derived default", and an
      // omitted field would mean "leave unchanged" on update.
      emoji: values.emoji,
      icon: values.icon,
      color: values.color,
      interfaces: interfaceDraftsToInputs(values.interfaces),
      routes: routeDraftsToInputs(values.routes),
      logins: loginDraftsToInputs(values.logins),
    }
    try {
      if (machine) {
        await updateMachine.mutateAsync({
          id: machine.id,
          input: { ...input, expectedRev: machine.rev },
        })
      } else {
        await createMachine.mutateAsync({ operationId, input })
      }
      onSaved()
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : machine
            ? "Failed to update machine"
            : "Failed to create machine",
      )
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      autoComplete="off"
      className="flex min-h-0 flex-col"
    >
      {/* Body scrolls; header (parent) and footer stay pinned. The negative
          inset + padding keeps focus rings from being clipped by overflow. */}
      <div className="-mx-1 min-h-0 flex-1 overflow-y-auto px-1">
        {error && (
          <ErrorBanner className="mb-3">
            {error}
          </ErrorBanner>
        )}
        {machine && <MachineProvenanceBar machine={machine} onClose={onClose} />}
        {/* Shortcut past manual entry: paste `ip a` / `ip ro` output and let
            the importer fill the interfaces/routes editors below. The trigger
            lives next to each list's "Add" button (see MachineFormFields). */}
        <MachineFormFields
          idPrefix={machine ? "edit-machine" : "create-machine"}
          values={values}
          onChange={setValues}
          onImport={onImportSectionChange}
        />
      </div>
      <DialogFooter className="mt-4">
        <Button
          type="submit"
          disabled={
            isPending || !values.hostname.trim() || (!machine && !operationId)
          }
        >
          {isPending
            ? "Saving..."
            : machine
              ? "Save changes"
              : "Create machine"}
        </Button>
      </DialogFooter>
    </form>
  )
}

const INLINE_SESSIONS = 3

const STANDING_WORD: Record<SessionStanding, string> = {
  live: "live",
  late: "late",
  unscheduled: "open",
  lost: "lost",
  archived: "archived",
  closed: "closed",
}

function sessionTooltip(
  s: LinkedMachineSession,
  standing: SessionStanding,
  now: number,
): string {
  const ago = s.lastSeenAt ? formatAgo(now - Date.parse(s.lastSeenAt)) : null
  return [
    `Session #${s.number} (${STANDING_WORD[standing]})`,
    s.user,
    ago ? `Last seen ${ago}` : null,
  ]
    .filter(Boolean)
    .join(" · ")
}

function MachineProvenanceBar({
  machine,
  onClose,
}: {
  machine: MachineFieldsFragment
  onClose: () => void
}) {
  const now = useNow(5_000)
  const { open: openRecordModal } = useRecordModals()
  const interact = useInteractWithSession()
  const { data } = useMachineSessions(machine)
  const ordered = sortMachineSessions(data?.machineSessions ?? [], now)
  const inline = ordered.slice(0, INLINE_SESSIONS)
  const extraCount = ordered.length - inline.length
  const liveCount = ordered.filter((x) => x.standing === "live").length

  function openSessionDetails(sessionId: string) {
    onClose()
    openRecordModal({ kind: "session", id: sessionId })
  }

  function interactSession(sessionId: string) {
    onClose()
    interact({ id: sessionId, operationId: machine.operationId })
  }

  return (
    <div className="mb-4 flex flex-col gap-1.5 rounded-md border bg-muted/30 px-3 py-2 text-xs">
      <div className="flex items-center gap-2">
        <span className="shrink-0 font-medium text-muted-foreground">
          Machine ID
        </span>
        {machine.machineKey ? (
          <>
            <code
              className="min-w-0 flex-1 truncate font-mono text-xs"
              title={
                machine.machineKey.startsWith("session:")
                  ? `${machine.machineKey} — minion reported no persistent machine ID (scoped to session)`
                  : machine.machineKey
              }
            >
              {machine.machineKey}
            </code>
            <Button
              type="button"
              variant="ghost"
              size="icon-sm"
              onClick={() => copyToClipboard(machine.machineKey!, "machine ID")}
              aria-label="Copy machine ID"
              title="Copy machine ID"
            >
              <CopyIcon className="size-3.5" />
            </Button>
          </>
        ) : (
          <span className="text-muted-foreground">
            Manual entry (not linked to a minion session)
          </span>
        )}
      </div>

      {machine.machineKey && ordered.length > 0 && (
        <div className="flex flex-wrap items-center gap-1.5 border-t pt-1.5">
          <span className="shrink-0 font-medium text-muted-foreground">
            Sessions
          </span>
          {inline.map(({ session: s, standing }) => {
            const shortUser = shortSessionUser(s.user, machine.hostname, s.host)
            const label = shortUser ? `#${s.number} · ${shortUser}` : `#${s.number}`
            const canInteract = s.state !== "CLOSED"
            return (
              <span
                key={s.id}
                className={cn(
                  "inline-flex items-center rounded border bg-background",
                  standing !== "live" &&
                    standing !== "late" &&
                    "text-muted-foreground",
                )}
              >
                <button
                  type="button"
                  onClick={() => openSessionDetails(s.id)}
                  className="inline-flex cursor-pointer items-center gap-1.5 px-2 py-0.5 font-mono text-xs hover:bg-muted"
                  title={sessionTooltip(s, standing, now)}
                >
                  <span
                    className={cn(
                      "size-1.5 shrink-0 rounded-full",
                      STANDING_DOT_CLASS[standing],
                    )}
                  />
                  <span className="max-w-36 truncate">{label}</span>
                </button>
                {canInteract && (
                  <button
                    type="button"
                    onClick={() => interactSession(s.id)}
                    className="inline-flex cursor-pointer items-center border-l px-1.5 py-0.5 text-muted-foreground hover:bg-muted hover:text-foreground"
                    aria-label={`Interact with session #${s.number}`}
                    title={`Interact with session #${s.number} in console`}
                  >
                    <SquareTerminalIcon className="size-3" />
                  </button>
                )}
              </span>
            )
          })}

          {extraCount > 0 && (
            <Popover>
              <PopoverTrigger
                render={
                  <button
                    type="button"
                    className="inline-flex cursor-pointer items-center gap-1 rounded border bg-background px-2 py-0.5 text-xs text-muted-foreground hover:bg-muted hover:text-foreground"
                    title="Show all sessions for this machine"
                  />
                }
              >
                <span>+{extraCount} more</span>
                <ChevronDownIcon className="size-3" />
              </PopoverTrigger>
              <PopoverContent align="start" className="w-80 gap-1.5 p-1.5">
                <div className="flex items-center justify-between px-2 py-1 text-[11px] font-medium text-muted-foreground">
                  <span>{ordered.length} sessions</span>
                  <span>
                    {liveCount > 0 ? `${liveCount} live` : "none live"}
                  </span>
                </div>
                <div className="flex max-h-64 flex-col overflow-y-auto">
                  {ordered.map(({ session: s, standing }) => {
                    const shortUser = shortSessionUser(
                      s.user,
                      machine.hostname,
                      s.host,
                    )
                    const ago = s.lastSeenAt
                      ? formatAgo(now - Date.parse(s.lastSeenAt))
                      : null
                    const meta =
                      standing === "archived" || standing === "closed"
                        ? STANDING_WORD[standing]
                        : ago ?? STANDING_WORD[standing]
                    return (
                      <div
                        key={s.id}
                        className="flex items-center rounded hover:bg-muted"
                      >
                        <button
                          type="button"
                          onClick={() => openSessionDetails(s.id)}
                          className="flex min-w-0 flex-1 cursor-pointer items-center gap-2 px-2 py-1 text-left font-mono text-xs"
                          title={sessionTooltip(s, standing, now)}
                        >
                          <span
                            className={cn(
                              "size-1.5 shrink-0 rounded-full",
                              STANDING_DOT_CLASS[standing],
                            )}
                          />
                          <span className="shrink-0 font-medium">
                            #{s.number}
                          </span>
                          <span className="min-w-0 flex-1 truncate text-muted-foreground">
                            {shortUser || "—"}
                          </span>
                          <span className="shrink-0 font-sans text-[11px] text-muted-foreground">
                            {meta}
                          </span>
                        </button>
                        {s.state !== "CLOSED" && (
                          <button
                            type="button"
                            onClick={() => interactSession(s.id)}
                            className="shrink-0 cursor-pointer rounded p-1.5 text-muted-foreground hover:bg-background hover:text-foreground"
                            aria-label={`Interact with session #${s.number}`}
                            title={`Interact with session #${s.number} in console`}
                          >
                            <SquareTerminalIcon className="size-3.5" />
                          </button>
                        )}
                      </div>
                    )
                  })}
                </div>
              </PopoverContent>
            </Popover>
          )}
        </div>
      )}
    </div>
  )
}
