import { create } from "zustand"
import { persist, createJSONStorage } from "zustand/middleware"
import type {
  MachineFieldsFragment,
  MachineSortField,
} from "@/graphql/gql/graphql"
import type { DataTableSort } from "@/lib/data-table-sort"

/**
 * UI-only state for the Findings → Machines surface.
 *
 * Mirrors useHashStore: server state lives in TanStack Query; this store is
 * purely transient (filter input, selected row, dialog flags).
 *
 * Two deliberate simplifications vs hashes/credentials:
 * - `selected` carries the FULL row node, not an {id,label} stub. The machines
 *   row fragment already includes interfaces/routes (they're the machine's
 *   primary content), so the edit form can seed from the cached node with no
 *   detail query and no loading state.
 * - Create and edit share one dialog (`formDialogOpen`): selected === null
 *   means create, otherwise edit. Machines have no operation picker on create
 *   (the tab is scoped-only) and no fetch on edit, so two separate dialog
 *   components would be near-identical shells.
 */
// Shared with `useMachineDeepLink` (mounted in AppLayout) so resolving `?machine=`
// does not statically pull `@/graphql/hooks/machines` onto first paint.
export const machineDetailQueryKey = (id: string) =>
  ["machines", "detail", id] as const

export interface MachineFilters {
  search: string
}

// The active column sort for the machines table. Field values are the GraphQL
// MachineSortField enum, so the sort passes straight into the list query
// variables.
export type MachineSort = DataTableSort<MachineSortField>

// The Machines tab renders the same data two ways: the CRUD table and a derived
// network topology. Persisted (with topologyRelation) so a reload lands the
// user back in the view they were working in.
export type MachineView = "table" | "topology"

// Which relation the topology graph is built from. The edge semantics (L3
// "routes through", L2 "sits on segment", identity "logged in to/from") are
// mutually exclusive lenses: drawing them at once produced an unreadable
// hairball on real operations.
export type TopologyRelation = "routes" | "subnets" | "identities"

// Keep in sync with TopologyRelation — backs isTopologyRelation, which guards
// the persisted value on rehydration.
const TOPOLOGY_RELATIONS: readonly TopologyRelation[] = [
  "routes",
  "subnets",
  "identities",
]

function isTopologyRelation(v: unknown): v is TopologyRelation {
  return TOPOLOGY_RELATIONS.includes(v as TopologyRelation)
}

interface MachineStoreState {
  filters: MachineFilters
  // Kept outside `filters` on purpose: resetFilters clears what narrows the
  // result set, while the sort merely reorders it and survives a reset.
  // Session-scoped (not persisted).
  sort: MachineSort
  selected: MachineFieldsFragment | null
  view: MachineView
  // Topology-only: which relation type builds the graph. Lives here (not
  // component state) so the preference survives reloads and view switches.
  topologyRelation: TopologyRelation
  // What is currently emphasised in the graph. The emphasis logic itself owns
  // these as component state (see use-emphasis.ts) and mirrors them here, so
  // the focus beacon can report what the operator is looking at without the
  // beacon reaching into a component. Session-only — never persisted, because
  // a selection restored on reload would be a lie about where the operator is.
  topologyFocusedNodeId: string | null
  topologyFocusedEdgeId: string | null
  // Users lens, layer 1: hide the built-in ubiquitous accounts (root, ubuntu, …)
  // as a group so the genuinely interesting identities stand out. Hidden by
  // default — the noise accounts are noise until proven otherwise. A per-browser
  // preference, persisted with the relation. Layer 2 — the operator's custom
  // hidden usernames — is per-operator server state (User.hiddenIdentities via
  // useMe/useSetHiddenIdentities), not stored here.
  hideWellKnownIdentities: boolean
  // Topology-only: whether the bottom-right legend/key panel is expanded. The
  // key decodes node shapes and edge styles per lens; operators learn the
  // vocabulary once, so it ships collapsed and the choice is remembered.
  topologyLegendOpen: boolean

  formDialogOpen: boolean
  deleteDialogOpen: boolean

  setSearch: (search: string) => void
  setSort: (sort: MachineSort) => void
  setView: (view: MachineView) => void
  setTopologyRelation: (relation: TopologyRelation) => void
  setTopologyFocus: (nodeId: string | null, edgeId: string | null) => void
  setHideWellKnownIdentities: (hide: boolean) => void
  setTopologyLegendOpen: (open: boolean) => void
  resetFilters: () => void

  openCreateDialog: () => void
  openEditDialog: (m: MachineFieldsFragment) => void
  openDeleteDialog: (m: MachineFieldsFragment) => void
  closeFormDialog: () => void
  closeDeleteDialog: () => void
}

const defaultFilters: MachineFilters = {
  search: "",
}

// Matches the server default (and the historical order): newest first.
const defaultSort: MachineSort = {
  field: "CREATED_AT",
  direction: "DESC",
}

export const useMachineStore = create<MachineStoreState>()(
  persist(
    (set) => ({
      filters: defaultFilters,
      sort: defaultSort,
      selected: null,
      view: "table",
      topologyRelation: "routes",
      topologyFocusedNodeId: null,
      topologyFocusedEdgeId: null,
      hideWellKnownIdentities: true,
      topologyLegendOpen: false,

      formDialogOpen: false,
      deleteDialogOpen: false,

      setSearch: (search) => set((s) => ({ filters: { ...s.filters, search } })),
      setSort: (sort) => set({ sort }),
      setView: (view) => set({ view }),
      setTopologyRelation: (topologyRelation) => set({ topologyRelation }),
      setTopologyFocus: (topologyFocusedNodeId, topologyFocusedEdgeId) =>
        set({ topologyFocusedNodeId, topologyFocusedEdgeId }),
      setHideWellKnownIdentities: (hideWellKnownIdentities) =>
        set({ hideWellKnownIdentities }),
      setTopologyLegendOpen: (topologyLegendOpen) =>
        set({ topologyLegendOpen }),
      resetFilters: () => set({ filters: defaultFilters }),

      // Open actions are mutually exclusive: both dialogs render from the
      // shared `selected`, so opening one while the other is up would swap
      // the subject under the open dialog (and remount the edit form,
      // silently discarding changes). Closing the other dialog first keeps
      // `selected` owned by exactly one dialog at a time.
      openCreateDialog: () =>
        set({ formDialogOpen: true, selected: null, deleteDialogOpen: false }),
      openEditDialog: (m) =>
        set({ formDialogOpen: true, selected: m, deleteDialogOpen: false }),
      openDeleteDialog: (m) =>
        set({ deleteDialogOpen: true, selected: m, formDialogOpen: false }),
      closeFormDialog: () => set({ formDialogOpen: false }),
      closeDeleteDialog: () => set({ deleteDialogOpen: false }),
    }),
    {
      name: "logos:machines",
      storage: createJSONStorage(() => localStorage),
      version: 1,
      // Only the view preferences are sticky — search resets per session and
      // dialog state is transient. Custom merge validates the persisted view
      // so a stale/corrupt localStorage value falls back to the default.
      partialize: (state) => ({
        view: state.view,
        topologyRelation: state.topologyRelation,
        hideWellKnownIdentities: state.hideWellKnownIdentities,
        topologyLegendOpen: state.topologyLegendOpen,
      }),
      merge: (persisted, current) => {
        const p = persisted as
          | {
              view?: MachineView
              topologyRelation?: TopologyRelation
              hideWellKnownIdentities?: boolean
              topologyLegendOpen?: boolean
            }
          | undefined
        return {
          ...current,
          view:
            p?.view === "table" || p?.view === "topology" ? p.view : current.view,
          topologyRelation: isTopologyRelation(p?.topologyRelation)
            ? p.topologyRelation
            : current.topologyRelation,
          hideWellKnownIdentities:
            typeof p?.hideWellKnownIdentities === "boolean"
              ? p.hideWellKnownIdentities
              : current.hideWellKnownIdentities,
          topologyLegendOpen:
            typeof p?.topologyLegendOpen === "boolean"
              ? p.topologyLegendOpen
              : current.topologyLegendOpen,
        }
      },
    },
  ),
)
