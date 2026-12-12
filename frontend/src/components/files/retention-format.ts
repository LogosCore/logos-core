export function formatAutoDeleteRemaining(autoDeletesAt: string, nowMs = Date.now()): string {
  const targetMs = Date.parse(autoDeletesAt)
  if (!Number.isFinite(targetMs)) {
    return ""
  }
  const diffMs = targetMs - nowMs
  if (diffMs <= 0) {
    return "Auto-deletes soon"
  }
  const totalHours = Math.ceil(diffMs / 3_600_000)
  if (totalHours < 24) {
    return `Auto-deletes in ${totalHours}h`
  }
  const days = Math.ceil(diffMs / 86_400_000)
  return `Auto-deletes in ${days}d`
}
