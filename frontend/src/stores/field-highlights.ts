import { create } from "zustand"
import { createJSONStorage, persist } from "zustand/middleware"
import { moveHighlight, toggleHighlight } from "@/components/structured/highlights"

// The fields of structured records highlighted (components/structured/
// highlights.ts), by what shows them: a module kind's log lines
// ("channel:http", highlightsKey: modules of a kind log the same fields),
// a channel kind's distribution records ("distribution:http"). Kept in this
// browser, so a page opens with them. Stored under the name the module logs'
// had alone, so theirs are kept.

interface FieldHighlightsState {
  byKind: Record<string, string[]>
  toggle: (kind: string, path: string) => void
  /** Puts kind's highlight at from at to (dragged in the toolbar). */
  move: (kind: string, from: number, to: number) => void
}

export const useFieldHighlightsStore = create<FieldHighlightsState>()(
  persist(
    (set) => ({
      byKind: {},
      toggle: (kind, path) =>
        set((s) => {
          const next = toggleHighlight(s.byKind[kind] ?? [], path)
          const byKind = { ...s.byKind }
          if (next.length > 0) byKind[kind] = next
          else delete byKind[kind]
          return { byKind }
        }),
      move: (kind, from, to) =>
        set((s) => (s.byKind[kind] ? { byKind: { ...s.byKind, [kind]: moveHighlight(s.byKind[kind], from, to) } } : s)),
    }),
    {
      name: "module-log-highlights",
      storage: createJSONStorage(() => localStorage),
      partialize: (s) => ({ byKind: s.byKind }),
    },
  ),
)

// One empty list for every kind without highlights: a selector's answer
// must be the same value while nothing changes.
const NONE: readonly string[] = []

/** The fields highlighted under kind (a module kind's logs, a channel kind's distributions), the toggle, and the move. */
export function useFieldHighlights(kind: string): {
  highlights: readonly string[]
  toggle: (path: string) => void
  move: (from: number, to: number) => void
} {
  const highlights = useFieldHighlightsStore((s) => s.byKind[kind] ?? NONE)
  const toggleIn = useFieldHighlightsStore((s) => s.toggle)
  const moveIn = useFieldHighlightsStore((s) => s.move)
  return { highlights, toggle: (path: string) => toggleIn(kind, path), move: (from: number, to: number) => moveIn(kind, from, to) }
}
