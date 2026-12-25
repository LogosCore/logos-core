export type MediaSession = {
  id: string
  number: number
  host?: string | null
  user?: string | null
}

export function mediaSessionLabel(sessions: MediaSession[], sessionId?: string | null): string {
  if (!sessionId) return "Unknown session"
  const session = sessions.find((s) => s.id === sessionId)
  if (!session) return `Session ${sessionId}`
  const where = [session.user, session.host].filter(Boolean).join("@")
  return `#${session.number}${where ? ` ${where}` : ""}`
}
