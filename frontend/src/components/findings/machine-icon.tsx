import { DocumentIcon } from "@/components/wiki/document-icon"
import { OsIcon } from "@/components/minion-sessions/os-icon"

// A machine's glyph: the operator-assigned emoji / lucide icon when one is set
// (same DocumentIcon pipeline as wiki documents and timeline events), else the
// shared GOOS icon (`OsIcon` — Linux, Windows, macOS, FreeBSD, OpenBSD, NetBSD,
// Android, iOS, or a generic Server otherwise).

interface MachineIconProps {
  emoji?: string | null
  icon?: string | null
  color?: string | null
  /** Go GOOS token ("windows", "linux", "darwin", ...) the default glyph derives from. */
  os?: string | null
  className?: string
  size?: number
}

export function MachineIcon({
  emoji,
  icon,
  color,
  os,
  className,
  size = 14,
}: MachineIconProps) {
  if (emoji || icon) {
    return (
      <DocumentIcon
        emoji={emoji}
        icon={icon}
        color={color}
        size={size}
        className={className}
      />
    )
  }
  return (
    <OsIcon
      os={os}
      size={size}
      className={className}
      style={color ? { color } : undefined}
    />
  )
}
