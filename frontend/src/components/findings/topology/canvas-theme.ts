// Concrete resolved CSS colors and typography tokens for the Canvas 2D
// renderer and standalone SVG exporter.
//
// Resolved once per theme switch through a hidden DOM probe inside the
// topology container, so OKLCH custom properties, `.dark`, and `.work-pad`
// scopes all resolve to concrete colors that work identically in `<canvas>`
// and in downloaded `.svg` files.

export interface TopologyPalette {
  isDark: boolean
  card: string
  cardForeground: string
  foreground: string
  muted: string
  mutedSurface: string
  zoneFill: string
  zoneHeaderFill: string
  mutedForeground: string
  mutedFaint: string
  mutedDashedBorder: string
  border: string
  hoverBorder: string
  hoverFill: string
  primary: string
  primaryBorder: string
  primarySoftFill: string
  primaryRing: string
  primaryRingSoft: string
  amber: string
  amberBorder: string
  amberFill: string
  amberText: string
  sky: string
  skyBorder: string
  skyFill: string
  skyText: string
  violet: string
  violetBorder: string
  violetFill: string
  violetText: string
  gridDot: string
  shadow: string
  shadowLifted: string
  fontSans: string
  fontMono: string
}

const FALLBACK_PALETTE: TopologyPalette = {
  isDark: false,
  card: "#ffffff",
  cardForeground: "#1c1c1c",
  foreground: "#1c1c1c",
  muted: "#f4f4f5",
  mutedSurface: "#f8f8f9",
  zoneFill: "rgba(24, 24, 27, 0.025)",
  zoneHeaderFill: "rgba(24, 24, 27, 0.04)",
  mutedForeground: "#71717a",
  mutedFaint: "rgba(113, 113, 122, 0.55)",
  mutedDashedBorder: "rgba(113, 113, 122, 0.42)",
  border: "#e4e4e7",
  hoverBorder: "#52525b",
  hoverFill: "#f4f4f5",
  primary: "#18181b",
  primaryBorder: "rgba(24, 24, 27, 0.55)",
  primarySoftFill: "rgba(24, 24, 27, 0.07)",
  primaryRing: "#18181b",
  primaryRingSoft: "rgba(24, 24, 27, 0.4)",
  amber: "#f59e0b",
  amberBorder: "rgba(245, 158, 11, 0.58)",
  amberFill: "rgba(245, 158, 11, 0.08)",
  amberText: "#d97706",
  sky: "#0ea5e9",
  skyBorder: "rgba(14, 165, 233, 0.58)",
  skyFill: "rgba(14, 165, 233, 0.08)",
  skyText: "#0284c7",
  violet: "#8b5cf6",
  violetBorder: "rgba(139, 92, 246, 0.65)",
  violetFill: "rgba(139, 92, 246, 0.12)",
  violetText: "#7c3aed",
  gridDot: "rgba(113, 113, 122, 0.22)",
  shadow: "rgba(0, 0, 0, 0.07)",
  shadowLifted: "rgba(0, 0, 0, 0.18)",
  fontSans: "'Geist Variable', system-ui, sans-serif",
  fontMono:
    "'Geist Mono Variable', ui-monospace, SFMono-Regular, Menlo, monospace",
}

export function resolveTopologyPalette(
  hostEl?: HTMLElement | null,
): TopologyPalette {
  if (typeof document === "undefined") return FALLBACK_PALETTE
  const scope = hostEl ?? document.body
  if (!scope) return FALLBACK_PALETTE

  const isDark = document.documentElement.classList.contains("dark")
  const probe = document.createElement("div")
  probe.style.position = "absolute"
  probe.style.visibility = "hidden"
  probe.style.pointerEvents = "none"
  scope.appendChild(probe)

  const color = (expr: string, fallback: string): string => {
    probe.style.color = ""
    probe.style.color = expr
    const out = getComputedStyle(probe).color
    return out || fallback
  }

  probe.style.fontFamily = "var(--font-sans)"
  const fontSans =
    getComputedStyle(probe).fontFamily || FALLBACK_PALETTE.fontSans
  probe.style.fontFamily = "var(--font-mono)"
  const fontMono =
    getComputedStyle(probe).fontFamily || FALLBACK_PALETTE.fontMono

  const palette: TopologyPalette = {
    isDark,
    card: color("var(--color-card)", FALLBACK_PALETTE.card),
    cardForeground: color(
      "var(--color-card-foreground)",
      FALLBACK_PALETTE.cardForeground,
    ),
    foreground: color("var(--color-foreground)", FALLBACK_PALETTE.foreground),
    muted: color("var(--color-muted)", FALLBACK_PALETTE.muted),
    mutedSurface: color(
      "color-mix(in oklab, var(--color-muted) 48%, var(--color-card))",
      FALLBACK_PALETTE.mutedSurface,
    ),
    zoneFill: color(
      isDark
        ? "color-mix(in oklab, var(--color-muted) 38%, var(--color-card))"
        : "color-mix(in oklab, var(--color-muted) 55%, var(--color-card))",
      FALLBACK_PALETTE.zoneFill,
    ),
    zoneHeaderFill: color(
      isDark
        ? "color-mix(in oklab, var(--color-muted) 68%, var(--color-card))"
        : "color-mix(in oklab, var(--color-muted) 88%, var(--color-card))",
      FALLBACK_PALETTE.zoneHeaderFill,
    ),
    mutedForeground: color(
      "var(--color-muted-foreground)",
      FALLBACK_PALETTE.mutedForeground,
    ),
    mutedFaint: color(
      "color-mix(in oklab, var(--color-muted-foreground) 55%, transparent)",
      FALLBACK_PALETTE.mutedFaint,
    ),
    mutedDashedBorder: color(
      "color-mix(in oklab, var(--color-muted-foreground) 42%, transparent)",
      FALLBACK_PALETTE.mutedDashedBorder,
    ),
    border: color("var(--color-border)", FALLBACK_PALETTE.border),
    hoverBorder: color(
      "color-mix(in oklab, var(--color-primary) 62%, var(--color-border))",
      FALLBACK_PALETTE.hoverBorder,
    ),
    hoverFill: color(
      "color-mix(in oklab, var(--color-muted) 70%, var(--color-card))",
      FALLBACK_PALETTE.hoverFill,
    ),
    primary: color("var(--color-primary)", FALLBACK_PALETTE.primary),
    primaryBorder: color(
      "color-mix(in oklab, var(--color-primary) 52%, var(--color-border))",
      FALLBACK_PALETTE.primaryBorder,
    ),
    primarySoftFill: color(
      "color-mix(in oklab, var(--color-primary) 12%, var(--color-card))",
      FALLBACK_PALETTE.primarySoftFill,
    ),
    primaryRing: color("var(--color-primary)", FALLBACK_PALETTE.primaryRing),
    primaryRingSoft: color(
      "color-mix(in oklab, var(--color-primary) 42%, transparent)",
      FALLBACK_PALETTE.primaryRingSoft,
    ),
    amber: "#f59e0b",
    amberBorder: isDark
      ? "rgba(245, 158, 11, 0.55)"
      : "rgba(245, 158, 11, 0.6)",
    amberFill: isDark
      ? "rgba(245, 158, 11, 0.09)"
      : "rgba(245, 158, 11, 0.07)",
    amberText: isDark ? "#fbbf24" : "#d97706",
    sky: "#0ea5e9",
    skyBorder: isDark
      ? "rgba(14, 165, 233, 0.55)"
      : "rgba(14, 165, 233, 0.6)",
    skyFill: isDark
      ? "rgba(14, 165, 233, 0.09)"
      : "rgba(14, 165, 233, 0.07)",
    skyText: isDark ? "#38bdf8" : "#0284c7",
    violet: isDark ? "#a78bfa" : "#7c3aed",
    violetBorder: isDark
      ? "rgba(167, 139, 250, 0.65)"
      : "rgba(124, 58, 237, 0.6)",
    violetFill: isDark
      ? "rgba(139, 92, 246, 0.14)"
      : "rgba(124, 58, 237, 0.09)",
    violetText: isDark ? "#c4b5fd" : "#6d28d9",
    gridDot: color(
      "color-mix(in oklab, var(--color-muted-foreground) 22%, transparent)",
      FALLBACK_PALETTE.gridDot,
    ),
    shadow: isDark ? "rgba(0, 0, 0, 0.34)" : "rgba(0, 0, 0, 0.06)",
    shadowLifted: isDark ? "rgba(0, 0, 0, 0.55)" : "rgba(0, 0, 0, 0.16)",
    fontSans,
    fontMono,
  }

  probe.remove()
  return palette
}
