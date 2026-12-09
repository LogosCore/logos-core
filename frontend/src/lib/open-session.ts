import { useSyncExternalStore } from "react"

// The session the Sessions page's work pane has in front, as that page says
// it (the focus beacon reports it): kept apart from the pane's tabs so the
// app shell, where the beacon runs, does not carry their code.

export interface OpenSession {
  id: string
  /** console or files: the pane's tab. */
  view: string
}

let current: OpenSession | null = null
const listeners = new Set<() => void>()

/** Says which session the pane has in front; null: none, or the page left. */
export function setPaneSession(next: OpenSession | null) {
  if (current?.id === next?.id && current?.view === next?.view) return
  current = next
  for (const listener of listeners) listener()
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

/** The session the Sessions page's work pane has in front, if it shows one. */
export function usePaneSession(): OpenSession | null {
  return useSyncExternalStore(subscribe, () => current)
}
