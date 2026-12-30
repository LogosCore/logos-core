import { create } from "zustand"
import { createJSONStorage, persist } from "zustand/middleware"
import type { BuildState } from "@/graphql/gql/graphql"

export type BuildKindFilter = "minion" | "bundle"
export type BuildsPageView = "builds" | "recipes"

// The Builds page's view preference (`view` persisted in localStorage) and
// session-scoped list filters (`null` means all).
interface BuildStoreState {
  view: BuildsPageView
  search: string
  recipeSearch: string
  stateFilter: BuildState | null
  factoryFilter: string | null
  kindFilter: BuildKindFilter | null
  targetFilter: string[]
  platformFilter: string[]

  setView: (view: BuildsPageView) => void
  setSearch: (search: string) => void
  setRecipeSearch: (search: string) => void
  setStateFilter: (state: BuildState | null) => void
  setFactoryFilter: (factory: string | null) => void
  setKindFilter: (kind: BuildKindFilter | null) => void
  setTargetFilter: (targets: string[]) => void
  setPlatformFilter: (platforms: string[]) => void
}

export const useBuildStore = create<BuildStoreState>()(
  persist(
    (set) => ({
      view: "builds",
      search: "",
      recipeSearch: "",
      stateFilter: null,
      factoryFilter: null,
      kindFilter: null,
      targetFilter: [],
      platformFilter: [],

      setView: (view) => set({ view }),
      setSearch: (search) => set({ search }),
      setRecipeSearch: (recipeSearch) => set({ recipeSearch }),
      setStateFilter: (stateFilter) => set({ stateFilter }),
      setFactoryFilter: (factoryFilter) => set({ factoryFilter }),
      setKindFilter: (kindFilter) => set({ kindFilter }),
      setTargetFilter: (targetFilter) => set({ targetFilter }),
      setPlatformFilter: (platformFilter) => set({ platformFilter }),
    }),
    {
      name: "logos:builds",
      storage: createJSONStorage(() => localStorage),
      partialize: (state) => ({ view: state.view }),
      merge: (persisted, current) => {
        const p = persisted as { view?: BuildsPageView } | undefined
        return {
          ...current,
          view: p?.view === "builds" || p?.view === "recipes" ? p.view : current.view,
        }
      },
    },
  ),
)
