import { MapIcon, XIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import type { TopologyRelation } from "@/stores/machines"

const STROKE = {
  primary: "var(--color-primary)",
  amber: "var(--color-amber-500, #f59e0b)",
  sky: "var(--color-sky-500, #0ea5e9)",
  violet: "#8b5cf6",
  border: "var(--color-border)",
} as const

type Swatch =
  | { kind: "zone" }
  | { kind: "card"; className: string }
  | {
      kind: "edge"
      stroke: string
      width: number
      dash?: string
      arrow?: boolean
      dot?: boolean
    }

interface LegendEntry {
  label: string
  blurb: string
  swatch: Swatch
}

interface LegendGroup {
  title: string
  entries: LegendEntry[]
}

function EntrySwatch({ swatch }: { swatch: Swatch }) {
  if (swatch.kind === "zone") {
    return (
      <span className="flex h-4 w-6 shrink-0 flex-col overflow-hidden rounded-[3px] border border-border bg-muted/40">
        <span className="h-1.5 w-full border-b border-border bg-muted" />
      </span>
    )
  }
  if (swatch.kind === "card") {
    return (
      <span className={`h-4 w-6 shrink-0 rounded-[3px] ${swatch.className}`} />
    )
  }
  return (
    <svg width="24" height="12" viewBox="0 0 24 12" className="shrink-0">
      <line
        x1="1"
        y1="6"
        x2={swatch.arrow ? 17 : swatch.dot ? 20 : 23}
        y2="6"
        stroke={swatch.stroke}
        strokeWidth={swatch.width}
        strokeDasharray={swatch.dash}
        strokeLinecap="round"
      />
      {swatch.arrow && (
        <path d="M17 2.5 L23 6 L17 9.5 Z" fill={swatch.stroke} />
      )}
      {swatch.dot && <circle cx="20.5" cy="6" r="2.2" fill={swatch.stroke} />}
    </svg>
  )
}

const NETWORK_GROUPS: LegendGroup[] = [
  {
    title: "Structure",
    entries: [
      {
        label: "Subnet zone",
        blurb: "Shared L2 segment enclosing its single-homed machines.",
        swatch: { kind: "zone" },
      },
      {
        label: "Pivot / Gateway",
        blurb: "Multi-homed machine or active router bridging segments.",
        swatch: {
          kind: "card",
          className: "border-2 border-primary/60 bg-card",
        },
      },
      {
        label: "Unknown gateway",
        blurb: "Router IP referenced by a route that no mapped host owns.",
        swatch: {
          kind: "card",
          className: "border border-dashed border-amber-500/60 bg-amber-500/10",
        },
      },
      {
        label: "Unexplored subnet",
        blurb: "Reachable through a known pivot, no machines mapped there yet.",
        swatch: {
          kind: "card",
          className: "border border-dashed border-sky-500/60 bg-sky-500/10",
        },
      },
    ],
  },
  {
    title: "Links",
    entries: [
      {
        label: "Zone interface",
        blurb: "Pivot attachment to a subnet zone.",
        swatch: { kind: "edge", stroke: STROKE.border, width: 1.75, dot: true },
      },
      {
        label: "L3 route",
        blurb: "Cross-segment route through another known pivot (dashed = default).",
        swatch: { kind: "edge", stroke: STROKE.primary, width: 2, arrow: true },
      },
      {
        label: "Frontier lead",
        blurb: "Route to an unknown gateway (amber) or unexplored CIDR (sky).",
        swatch: {
          kind: "edge",
          stroke: STROKE.sky,
          width: 1.75,
          dash: "4 3",
          arrow: true,
        },
      },
    ],
  },
]

const USERS_GROUPS: LegendGroup[] = [
  {
    title: "Lateral Movement",
    entries: [
      {
        label: "Credential jump",
        blurb: "Observed remote login from origin machine to target machine.",
        swatch: { kind: "edge", stroke: STROKE.violet, width: 2, arrow: true },
      },
      {
        label: "External origin",
        blurb: "Login source IP/hostname not owned by any mapped machine.",
        swatch: {
          kind: "card",
          className:
            "border border-dashed border-muted-foreground/50 bg-muted",
        },
      },
    ],
  },
  ...NETWORK_GROUPS,
]

export function TopologyLegend({
  relation,
  open,
  onOpenChange,
}: {
  relation: TopologyRelation
  open: boolean
  onOpenChange: (open: boolean) => void
}) {
  if (!open) {
    return (
      <div className="absolute bottom-3 right-3 z-10">
        <Button
          variant="secondary"
          size="sm"
          className="h-7 gap-1.5 border bg-card/90 text-xs shadow-sm backdrop-blur"
          onClick={() => onOpenChange(true)}
          title="Show the map key"
        >
          <MapIcon className="size-3.5" />
          Legend
        </Button>
      </div>
    )
  }

  const groups = relation === "identities" ? USERS_GROUPS : NETWORK_GROUPS

  return (
    <div className="no-scrollbar absolute bottom-3 right-3 z-10 max-h-[calc(100%-1.5rem)] w-64 overflow-y-auto rounded-md border bg-card/95 text-[11px] shadow-md backdrop-blur">
      <div className="sticky top-0 flex items-center justify-between border-b bg-card/95 px-3 py-1.5 backdrop-blur">
        <span className="flex items-center gap-1.5 font-medium">
          <MapIcon className="size-3.5" />
          Legend
        </span>
        <Button
          variant="ghost"
          size="icon"
          className="size-5"
          onClick={() => onOpenChange(false)}
          title="Hide the map key"
        >
          <XIcon className="size-3.5" />
        </Button>
      </div>
      <div className="flex flex-col gap-3 px-3 py-2.5">
        {groups.map((group) => (
          <div key={group.title} className="flex flex-col gap-1.5">
            <span className="text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
              {group.title}
            </span>
            <ul className="flex flex-col gap-2">
              {group.entries.map((entry) => (
                <li key={entry.label} className="flex items-start gap-2">
                  <span className="flex h-4 w-6 shrink-0 items-center justify-center">
                    <EntrySwatch swatch={entry.swatch} />
                  </span>
                  <span className="flex flex-col leading-tight">
                    <span className="font-medium text-foreground">
                      {entry.label}
                    </span>
                    <span className="text-[10px] text-muted-foreground">
                      {entry.blurb}
                    </span>
                  </span>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    </div>
  )
}
