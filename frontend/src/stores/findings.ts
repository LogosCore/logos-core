import { create } from "zustand"
import { persist, createJSONStorage } from "zustand/middleware"

// The list of tabs on the Findings page. New finding kinds (hashes, files,
// machines, ...) are added here and to the page's tab switcher.
export type FindingsPageTab = "credentials" | "hashes" | "machines"

interface FindingsStoreState {
  activeTab: FindingsPageTab
  setActiveTab: (tab: FindingsPageTab) => void
}

const TABS: readonly FindingsPageTab[] = [
  "credentials",
  "hashes",
  "machines",
] as const

export const useFindingsStore = create<FindingsStoreState>()(
  persist(
    (set) => ({
      activeTab: "credentials",
      setActiveTab: (tab) => set({ activeTab: tab }),
    }),
    {
      name: "findings-store",
      storage: createJSONStorage(() => localStorage),
      partialize: (s) => ({ activeTab: s.activeTab }),
      merge: (persisted, current) => {
        const p = persisted as { activeTab?: string } | undefined
        const tab = p?.activeTab === "hosts" ? "machines" : p?.activeTab
        return {
          ...current,
          activeTab:
            tab && TABS.includes(tab as FindingsPageTab)
              ? (tab as FindingsPageTab)
              : current.activeTab,
        }
      },
    },
  ),
)
