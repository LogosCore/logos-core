import { useSyncExternalStore } from "react"

// The session the Sessions page's work pane has in front, as that page says
// it, and the task each session's console has selected, as the console says
// it: the focus beacon reports them. Kept apart from the pane's tabs and the
// console so the app shell, where the beacon runs, does not carry their code.

export interface OpenSession {
  id: string
  /** console or files: the pane's tab. */
  view: string
  /** The task its console has selected, when the console is in front. */
  taskId?: string
}

let front: Omit<OpenSession, "taskId"> | null = null
const consoleTasks = new Map<string, string>()
let snapshot: OpenSession | null = null
const listeners = new Set<() => void>()

function changed() {
  const taskId = front?.view === "console" ? consoleTasks.get(front.id) : undefined
  const next = front ? { ...front, ...(taskId ? { taskId } : {}) } : null
  if (snapshot?.id === next?.id && snapshot?.view === next?.view && snapshot?.taskId === next?.taskId) return
  snapshot = next
  for (const listener of listeners) listener()
}

/** Says which session the pane has in front; null: none, or the page left. */
export function setPaneSession(next: Omit<OpenSession, "taskId"> | null) {
  front = next
  changed()
}

/** Says which task a session's console has selected; null: none, or it closed. */
export function setConsoleTask(sessionId: string, taskId: string | null) {
  if (taskId) consoleTasks.set(sessionId, taskId)
  else consoleTasks.delete(sessionId)
  changed()
}

function subscribe(listener: () => void) {
  listeners.add(listener)
  return () => {
    listeners.delete(listener)
  }
}

/** What usePaneSession gives, read now. */
export function paneSessionNow(): OpenSession | null {
  return snapshot
}

/** The session the Sessions page's work pane has in front, if it shows one. */
export function usePaneSession(): OpenSession | null {
  return useSyncExternalStore(subscribe, () => snapshot)
}
