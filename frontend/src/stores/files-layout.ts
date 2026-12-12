import { create } from "zustand"
import { createJSONStorage, persist } from "zustand/middleware"

// How the Files page's group page is laid out, as this browser's user left
// it: the share of its height the files take above the distributions
// (SplitPane's split). Kept in this browser, so every group opens with it.

/** The files' share when nothing is kept, and where a double click on the divider puts it. */
export const DEFAULT_GROUP_SPLIT = 0.5

interface FilesLayoutState {
  /** The files' share of the group page's height; null: the default. */
  groupSplit: number | null
  setGroupSplit: (split: number) => void
  /** Whether the groups list includes ephemeral factory-uploaded groups. */
  showEphemeral: boolean
  setShowEphemeral: (show: boolean) => void
}

export const useFilesLayout = create<FilesLayoutState>()(
  persist(
    (set) => ({
      groupSplit: null,
      setGroupSplit: (groupSplit) => set({ groupSplit }),
      showEphemeral: false,
      setShowEphemeral: (showEphemeral) => set({ showEphemeral }),
    }),
    {
      name: "files-layout",
      storage: createJSONStorage(() => localStorage),
      partialize: (s) => ({ groupSplit: s.groupSplit, showEphemeral: s.showEphemeral }),
    },
  ),
)
