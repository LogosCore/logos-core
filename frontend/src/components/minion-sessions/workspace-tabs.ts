import { createContext, useContext } from "react"

// The session work pane's tabs (session-workspace.tsx): a session's console,
// its id; its machine's file or registry browser, "files:" or "reg:"; or its
// machine's recordings and screenshots, "media:", each followed by the session id.

const FILES = "files:"
const REG = "reg:"
const MEDIA = "media:"

export type WorkspaceTab =
  | { kind: "console"; sessionId: string }
  | { kind: "files"; sessionId: string }
  | { kind: "registry"; sessionId: string }
  | { kind: "media"; sessionId: string }

/** The tab id of the file browser opened from a session. */
export function fileBrowserTabId(sessionId: string): string {
  return FILES + sessionId
}

/** The tab id of the registry browser opened from a session. */
export function regBrowserTabId(sessionId: string): string {
  return REG + sessionId
}

/** The tab id of a session's machine's recordings and screenshots. */
export function mediaTabId(sessionId: string): string {
  return MEDIA + sessionId
}

/** What a tab id is. */
export function workspaceTab(id: string): WorkspaceTab {
  if (id.startsWith(FILES)) return { kind: "files", sessionId: id.slice(FILES.length) }
  if (id.startsWith(REG)) return { kind: "registry", sessionId: id.slice(REG.length) }
  if (id.startsWith(MEDIA)) return { kind: "media", sessionId: id.slice(MEDIA.length) }
  return { kind: "console", sessionId: id }
}

/** What the work pane's tabs can do from inside one. */
export interface WorkspaceActions {
  /** Opens (or brings to the front) a session's console. */
  openConsole: (sessionId: string) => void
  /** Opens a session's machine's file browser; at a folder, when given. */
  openFileBrowser: (sessionId: string, path?: string) => void
  /** Turns a session's file browser into another session's of the machine, as it is. */
  switchFileBrowser: (from: string, to: string) => void
  /** Opens a Windows session's machine's registry browser; at a key, when given. */
  openRegistryBrowser: (sessionId: string, path?: string, hkcuScope?: string) => void
  /** Turns a session's registry browser into another session's of the machine, as it is. */
  switchRegistryBrowser: (from: string, to: string) => void
}

export const WorkspaceActionsContext = createContext<WorkspaceActions | null>(null)

/** The work pane's actions; null outside it. */
export function useWorkspaceActions(): WorkspaceActions | null {
  return useContext(WorkspaceActionsContext)
}
