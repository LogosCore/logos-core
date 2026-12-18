import { RECORD_FORM_WIDTH, RecordModal } from "@/components/ui/record-modal"
import { buildEditorCode } from "@/components/layout/record-modal-code"
import { useRecordModals } from "@/hooks/use-record-modals"
import { useLoaded } from "@/lib/preloadable"
import type { RecordModal as RecordModalTarget } from "@/lib/record-modals"
import { BuildDetails } from "./build-details"

/**
 * The build modal (components/layout/record-modals.tsx): a build's details,
 * or the form for a new one. Keyed by what it shows, so moving from one to
 * the other (Build again, a build started) starts that one afresh. The form
 * is as wide as itself, as the endpoint form is; the details take the screen.
 */
export function BuildModal({ modal }: { modal: Extract<RecordModalTarget, { kind: "build" | "new-build" }> }) {
  const { close } = useRecordModals()
  return (
    <RecordModal onClose={close} className={modal.kind === "new-build" ? RECORD_FORM_WIDTH : undefined}>
      {modal.kind === "build" ? (
        <BuildDetails key={`build:${modal.id}`} id={modal.id} tab={modal.tab ?? null} />
      ) : (
        <NewBuild
          key={`new:${modal.factory}:${modal.from ?? ""}:${modal.session ?? ""}:${modal.bundle ?? ""}:${modal.target ?? ""}`}
          factory={modal.factory}
          from={modal.from}
          session={modal.session ?? null}
          bundle={modal.bundle ?? null}
          target={modal.target ?? null}
        />
      )}
    </RecordModal>
  )
}

/** The form for a new build, whose code is a chunk of its own (record-modal-code.ts). */
function NewBuild({
  factory,
  from,
  session,
  bundle,
  target,
}: {
  factory: string
  from: string | null
  session: string | null
  bundle: string | null
  target: string | null
}) {
  const code = useLoaded(buildEditorCode)
  return code && <code.BuildEditor factory={factory} from={from} session={session} bundle={bundle} target={target} />
}
