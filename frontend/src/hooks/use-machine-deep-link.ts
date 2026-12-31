import { useEffect, useRef } from "react"
import { useLocation, useSearchParams } from "react-router"
import { useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"
import { useScopedOperationId } from "@/hooks/use-scoped-operation"
import { machineDetailQueryKey, useMachineStore } from "@/stores/machines"
import { useFindingsStore } from "@/stores/findings"

// `?machine=<id>` opens that machine's dialog on any scoped page (and flips
// the Findings page to its Machines tab when visited on `/findings`); closing
// the dialog strips the param. With one, a link to a machine can be shared,
// and pasted onto a drawing as its card (drawing-record-cards.ts).
//
// One way, unlike the credential and hash links: the machine dialog is an edit
// form opened from many places, and writing the URL on every open would make
// the table's row clicks churn history for no one's benefit.
const MACHINE_PARAM = "machine"

export function useMachineDeepLink() {
  const location = useLocation()
  const enabled = useScopedOperationId() !== null
  const [searchParams, setSearchParams] = useSearchParams()
  const urlMachineId = searchParams.get(MACHINE_PARAM)
  const queryClient = useQueryClient()
  const formDialogOpen = useMachineStore((s) => s.formDialogOpen)
  const openEditDialog = useMachineStore((s) => s.openEditDialog)
  const setActiveTab = useFindingsStore((s) => s.setActiveTab)

  // URL → dialog, on the URL's change to an id.
  const prevUrlIdRef = useRef<string | null>(null)
  useEffect(() => {
    const prev = prevUrlIdRef.current
    prevUrlIdRef.current = urlMachineId
    if (!enabled || !urlMachineId || prev === urlMachineId) return
    let cancelled = false
    if (location.pathname.startsWith("/findings")) {
      setActiveTab("machines")
    }
    queryClient
      .fetchQuery({
        queryKey: machineDetailQueryKey(urlMachineId),
        queryFn: () =>
          import("@/hooks/fetch-machine-by-id").then((m) =>
            m.fetchMachineById(urlMachineId),
          ),
      })
      .then(({ machine }) => {
        if (cancelled) return
        if (machine) openEditDialog(machine)
        else toast.error("Machine not found — it may have been deleted")
      })
      .catch(() => {
        if (!cancelled) toast.error("Could not open that machine")
      })
    return () => {
      cancelled = true
    }
  }, [enabled, location.pathname, urlMachineId, queryClient, openEditDialog, setActiveTab])

  // Closing the dialog drops the param, so a reload does not reopen it.
  const wasOpenRef = useRef(false)
  useEffect(() => {
    const wasOpen = wasOpenRef.current
    wasOpenRef.current = formDialogOpen
    if (wasOpen && !formDialogOpen && urlMachineId) {
      setSearchParams(
        (prev) => {
          const next = new URLSearchParams(prev)
          next.delete(MACHINE_PARAM)
          return next
        },
        { replace: true },
      )
    }
  }, [formDialogOpen, urlMachineId, setSearchParams])
}
