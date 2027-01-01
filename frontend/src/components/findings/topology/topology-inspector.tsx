import {
  ArrowRightIcon,
  CopyIcon,
  EyeOffIcon,
  HelpCircleIcon,
  MonitorIcon,
  NetworkIcon,
  PencilIcon,
  RouteIcon,
  UserIcon,
  XIcon,
} from "lucide-react"
import type { MachineFieldsFragment } from "@/graphql/gql/graphql"
import { MachineIcon } from "@/components/findings/machine-icon"
import type { TopologySelection } from "@/components/findings/topology/zone-emphasis"
import { osLabel } from "@/components/minion-sessions/os-icon"
import { Button } from "@/components/ui/button"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { hostAddr } from "@/lib/topology/cidr"
import {
  identityTrackId,
  zoneNodeId,
  type NetworkTopology,
} from "@/lib/topology/zone-model"

interface TopologyInspectorProps {
  topology: NetworkTopology
  selection: TopologySelection | null
  onSelect: (next: TopologySelection | null) => void
  onEditHost: (machine: MachineFieldsFragment) => void
  onHideIdentity: (user: string) => void
}

export function TopologyInspector({
  topology,
  selection,
  onSelect,
  onEditHost,
  onHideIdentity,
}: TopologyInspectorProps) {
  if (!selection) return null

  return (
    <aside
      aria-label="Topology inspector"
      className="no-scrollbar absolute left-3 top-14 z-10 flex max-h-[calc(100%-7.5rem)] w-72 flex-col overflow-y-auto rounded-md border bg-card/95 text-xs shadow-md backdrop-blur"
    >
      {selection.kind === "host" && (
        <HostInspectorBody
          hostId={selection.id}
          topology={topology}
          onSelect={onSelect}
          onEditHost={onEditHost}
        />
      )}
      {selection.kind === "zone" && (
        <ZoneInspectorBody
          zoneId={selection.id}
          topology={topology}
          onSelect={onSelect}
        />
      )}
      {selection.kind === "identity" && (
        <IdentityInspectorBody
          trackId={selection.id}
          topology={topology}
          onSelect={onSelect}
          onHideIdentity={onHideIdentity}
        />
      )}
      {selection.kind === "frontier" && (
        <FrontierInspectorBody
          leadId={selection.id}
          topology={topology}
          onSelect={onSelect}
        />
      )}
      {selection.kind === "origin" && (
        <OriginInspectorBody
          originId={selection.id}
          topology={topology}
          onSelect={onSelect}
        />
      )}
      {selection.kind === "edge" && (
        <EdgeInspectorBody
          edgeId={selection.id}
          topology={topology}
          onSelect={onSelect}
        />
      )}
      {selection.kind === "arc" && (
        <ArcInspectorBody
          arcId={selection.id}
          topology={topology}
          onSelect={onSelect}
        />
      )}
    </aside>
  )
}

function InspectorHeader({
  icon,
  title,
  subtitle,
  actions,
  onClose,
}: {
  icon: React.ReactNode
  title: string
  subtitle?: string
  actions?: React.ReactNode
  onClose: () => void
}) {
  return (
    <div className="sticky top-0 z-10 flex items-start justify-between gap-2 border-b bg-card/95 px-3 py-2.5 backdrop-blur">
      <div className="flex min-w-0 items-center gap-2">
        <span className="mt-0.5 shrink-0">{icon}</span>
        <div className="flex min-w-0 flex-col">
          <span className="truncate font-mono text-xs font-semibold text-foreground" title={title}>
            {title}
          </span>
          {subtitle && (
            <span className="truncate text-[11px] text-muted-foreground">
              {subtitle}
            </span>
          )}
        </div>
      </div>
      <div className="flex shrink-0 items-center gap-0.5">
        {actions}
        <Button
          variant="ghost"
          size="icon"
          className="size-6 text-muted-foreground hover:text-foreground"
          onClick={onClose}
          title="Close inspector (Esc)"
          aria-label="Close inspector"
        >
          <XIcon className="size-3.5" />
        </Button>
      </div>
    </div>
  )
}

function Section({
  title,
  children,
}: {
  title: string
  children: React.ReactNode
}) {
  return (
    <div className="flex flex-col gap-1.5 border-b px-3 py-2.5 last:border-b-0">
      <span className="text-[10px] font-semibold uppercase tracking-wide text-muted-foreground">
        {title}
      </span>
      {children}
    </div>
  )
}

function HostInspectorBody({
  hostId,
  topology,
  onSelect,
  onEditHost,
}: {
  hostId: string
  topology: NetworkTopology
  onSelect: (next: TopologySelection | null) => void
  onEditHost: (m: MachineFieldsFragment) => void
}) {
  const rec = topology.hostById.get(hostId)
  if (!rec) return null
  const { machine } = rec
  const roleLabel =
    rec.role === "pivot" && (rec.isGateway || rec.zoneIds.length >= 2)
      ? `${osLabel(machine.os) || "Machine"} · Pivot`
      : osLabel(machine.os) || (rec.role === "unmapped" ? "Unmapped machine" : "Machine")

  // Group logins by user for clean display
  const loginsByUser = new Map<
    string,
    { user: string; count: number; origins: string[] }
  >()
  for (const l of machine.logins ?? []) {
    const u = l.user.trim()
    if (!u) continue
    const key = u.toLowerCase()
    const entry = loginsByUser.get(key) ?? { user: u, count: 0, origins: [] }
    entry.count += Math.max(1, l.count || 1)
    if (l.from.trim() && !entry.origins.includes(l.from.trim())) {
      entry.origins.push(l.from.trim())
    }
    loginsByUser.set(key, entry)
  }

  return (
    <>
      <InspectorHeader
        icon={
          <MachineIcon
            emoji={machine.emoji}
            icon={machine.icon}
            color={machine.color}
            os={machine.os}
            size={15}
            className="text-muted-foreground"
          />
        }
        title={machine.hostname}
        subtitle={roleLabel}
        actions={
          <Button
            variant="ghost"
            size="icon"
            className="size-6 text-muted-foreground hover:text-foreground"
            onClick={() => onEditHost(machine)}
            title="Edit machine"
            aria-label="Edit machine"
          >
            <PencilIcon className="size-3.5" />
          </Button>
        }
        onClose={() => onSelect(null)}
      />

      {(machine.machineKey || machine.description) && (
        <div className="flex flex-col gap-1.5 border-b px-3 py-2 text-[11px]">
          {machine.machineKey && (
            <div className="flex items-center justify-between gap-2">
              <span
                className="truncate font-mono text-[10.5px] text-muted-foreground"
                title={machine.machineKey}
              >
                {machine.machineKey}
              </span>
              <button
                type="button"
                onClick={() => copyToClipboard(machine.machineKey!, "machine ID")}
                className="shrink-0 text-muted-foreground hover:text-foreground"
                title="Copy machine ID"
              >
                <CopyIcon className="size-3" />
              </button>
            </div>
          )}
          {machine.description && (
            <p className="text-muted-foreground">{machine.description}</p>
          )}
        </div>
      )}

      <Section title={`Interfaces (${machine.interfaces.length})`}>
        {machine.interfaces.length === 0 ? (
          <span className="text-[11px] text-muted-foreground">
            No interfaces recorded
          </span>
        ) : (
          <ul className="flex flex-col gap-1.5">
            {machine.interfaces.map((iface, idx) => (
              <li key={`${iface.name}-${idx}`} className="flex flex-col gap-0.5">
                <div className="flex items-center justify-between text-[11px]">
                  <span className="font-mono font-medium text-foreground">
                    {iface.name || "iface"}
                  </span>
                  {iface.mac && (
                    <span className="font-mono text-[10px] text-muted-foreground">
                      {iface.mac}
                    </span>
                  )}
                </div>
                {iface.addresses.map((addr) => {
                  const matchMem = rec.memberships.find(
                    (m) => m.rawAddress === addr && m.iface === iface.name,
                  )
                  const zId = matchMem ? zoneNodeId(matchMem.cidr) : null
                  const hasZone = zId ? topology.zoneById.has(zId) : false
                  return (
                    <div
                      key={addr}
                      className="flex items-center justify-between gap-1 font-mono text-[11px] text-muted-foreground"
                    >
                      <span className="truncate">{addr}</span>
                      {hasZone && zId && (
                        <button
                          type="button"
                          onClick={() => onSelect({ kind: "zone", id: zId })}
                          className="shrink-0 rounded bg-muted px-1.5 py-0.5 text-[10px] text-foreground hover:bg-accent"
                          title={`Inspect zone ${matchMem!.cidr}`}
                        >
                          zone
                        </button>
                      )}
                    </div>
                  )
                })}
              </li>
            ))}
          </ul>
        )}
      </Section>

      {machine.routes.length > 0 && (
        <Section title={`Routes (${machine.routes.length})`}>
          <ul className="flex flex-col gap-1">
            {machine.routes.map((r, i) => {
              const gwIp = hostAddr(r.gateway) ?? r.gateway.trim()
              let gwHost: MachineFieldsFragment | null = null
              for (const h of topology.hostById.values()) {
                if (h.memberships.some((m) => m.ip === gwIp)) {
                  gwHost = h.machine
                  break
                }
              }
              return (
                <li
                  key={`${r.destination}-${r.gateway}-${i}`}
                  className="flex items-center justify-between gap-1.5 font-mono text-[11px]"
                >
                  <span className="truncate text-foreground">
                    {r.destination || "default"}
                  </span>
                  {r.gateway ? (
                    gwHost && gwHost.id !== machine.id ? (
                      <button
                        type="button"
                        onClick={() =>
                          onSelect({ kind: "host", id: gwHost!.id })
                        }
                        className="flex shrink-0 items-center gap-1 truncate text-muted-foreground hover:text-foreground hover:underline"
                        title={`via ${r.gateway} (${gwHost.hostname})`}
                      >
                        <ArrowRightIcon className="size-3" />
                        {gwHost.hostname}
                      </button>
                    ) : (
                      <span className="flex shrink-0 items-center gap-1 text-muted-foreground">
                        <ArrowRightIcon className="size-3" />
                        {r.gateway}
                      </span>
                    )
                  ) : (
                    <span className="text-[10px] text-muted-foreground">
                      on-link
                    </span>
                  )}
                </li>
              )
            })}
          </ul>
        </Section>
      )}

      {loginsByUser.size > 0 && (
        <Section title={`User footprints (${loginsByUser.size})`}>
          <ul className="flex flex-col gap-1">
            {[...loginsByUser.values()].map((item) => {
              const trackId = identityTrackId(item.user)
              const hasTrack = topology.identities.some((t) => t.id === trackId)
              return (
                <li key={item.user} className="flex items-center justify-between gap-2">
                  <button
                    type="button"
                    disabled={!hasTrack}
                    onClick={() =>
                      hasTrack && onSelect({ kind: "identity", id: trackId })
                    }
                    className="flex min-w-0 items-center gap-1.5 text-left font-mono text-[11px] text-foreground hover:underline disabled:no-underline disabled:opacity-60"
                    title={
                      hasTrack
                        ? `Trace ${item.user}'s lateral movement across the map`
                        : `${item.user} (currently hidden in Users filter)`
                    }
                  >
                    <UserIcon className="size-3 shrink-0 text-muted-foreground" />
                    <span className="truncate">{item.user}</span>
                  </button>
                  <span className="shrink-0 truncate font-mono text-[10px] text-muted-foreground">
                    {item.origins.length > 0
                      ? `from ${item.origins[0]}${item.origins.length > 1 ? ` +${item.origins.length - 1}` : ""}`
                      : `×${item.count}`}
                  </span>
                </li>
              )
            })}
          </ul>
        </Section>
      )}
    </>
  )
}

function ZoneInspectorBody({
  zoneId,
  topology,
  onSelect,
}: {
  zoneId: string
  topology: NetworkTopology
  onSelect: (next: TopologySelection | null) => void
}) {
  const zone = topology.zoneById.get(zoneId)
  if (!zone) return null

  return (
    <>
      <InspectorHeader
        icon={<NetworkIcon className="size-4 text-muted-foreground" />}
        title={zone.cidr}
        subtitle={`Subnet zone · ${zone.totalHostCount} machine${zone.totalHostCount === 1 ? "" : "s"}`}
        actions={
          <Button
            variant="ghost"
            size="icon"
            className="size-6 text-muted-foreground hover:text-foreground"
            onClick={() => copyToClipboard(zone.cidr, "CIDR")}
            title="Copy CIDR"
            aria-label="Copy CIDR"
          >
            <CopyIcon className="size-3.5" />
          </Button>
        }
        onClose={() => onSelect(null)}
      />

      {zone.attachedPivots.length > 0 && (
        <Section title={`Gateways & Pivots (${zone.attachedPivots.length})`}>
          <ul className="flex flex-col gap-1">
            {zone.attachedPivots.map((att) => (
              <li key={att.pivotId} className="flex items-center justify-between gap-2">
                <button
                  type="button"
                  onClick={() => onSelect({ kind: "host", id: att.pivotId })}
                  className="truncate font-mono text-[11px] font-medium text-foreground hover:underline"
                >
                  {att.hostname}
                </button>
                <span className="shrink-0 font-mono text-[10.5px] text-muted-foreground">
                  {att.ip}
                  {att.servesAsGateway ? " · GW" : ""}
                </span>
              </li>
            ))}
          </ul>
        </Section>
      )}

      {zone.residents.length > 0 && (
        <Section title={`Resident machines (${zone.residents.length})`}>
          <ul className="flex flex-col gap-1">
            {zone.residents.map((res) => (
              <li key={res.hostId} className="flex items-center justify-between gap-2">
                <button
                  type="button"
                  onClick={() => onSelect({ kind: "host", id: res.hostId })}
                  className="flex min-w-0 items-center gap-1.5 text-left font-mono text-[11px] text-foreground hover:underline"
                >
                  <MachineIcon
                    emoji={res.machine.emoji}
                    icon={res.machine.icon}
                    color={res.machine.color}
                    os={res.machine.os}
                    size={13}
                    className="text-muted-foreground"
                  />
                  <span className="truncate">{res.machine.hostname}</span>
                </button>
                <span className="shrink-0 font-mono text-[10.5px] text-muted-foreground">
                  {res.ip}
                </span>
              </li>
            ))}
          </ul>
        </Section>
      )}
    </>
  )
}

function IdentityInspectorBody({
  trackId,
  topology,
  onSelect,
  onHideIdentity,
}: {
  trackId: string
  topology: NetworkTopology
  onSelect: (next: TopologySelection | null) => void
  onHideIdentity: (user: string) => void
}) {
  const track = topology.identities.find((t) => t.id === trackId)
  if (!track) return null

  const subtitle = track.localOnly
    ? "Local-only account (1 machine)"
    : `${track.hostIds.length} machine${track.hostIds.length === 1 ? "" : "s"} · ${Math.max(1, track.zoneIds.length)} zone${track.zoneIds.length === 1 ? "" : "s"}`

  return (
    <>
      <InspectorHeader
        icon={<UserIcon className="size-4 text-violet-500" />}
        title={track.user}
        subtitle={subtitle}
        actions={
          <Button
            variant="ghost"
            size="icon"
            className="size-6 text-muted-foreground hover:text-foreground"
            onClick={() => {
              onHideIdentity(track.user)
              onSelect(null)
            }}
            title={`Hide ${track.user}`}
            aria-label={`Hide ${track.user}`}
          >
            <EyeOffIcon className="size-3.5" />
          </Button>
        }
        onClose={() => onSelect(null)}
      />

      <Section title={`Observed sessions (${track.hops.length})`}>
        <ul className="flex flex-col gap-1.5">
          {track.hops.map((hop, idx) => (
            <li
              key={`${hop.fromLabel}-${hop.toHostId}-${idx}`}
              className="flex items-center justify-between gap-1.5 font-mono text-[11px]"
            >
              <div className="flex min-w-0 items-center gap-1">
                {hop.fromNodeId && !hop.fromNodeId.startsWith("orig:") ? (
                  <button
                    type="button"
                    onClick={() =>
                      onSelect({ kind: "host", id: hop.fromNodeId! })
                    }
                    className="truncate text-muted-foreground hover:text-foreground hover:underline"
                  >
                    {hop.fromLabel}
                  </button>
                ) : (
                  <span className="truncate text-muted-foreground">
                    {hop.fromLabel}
                  </span>
                )}
                <ArrowRightIcon className="size-3 shrink-0 text-muted-foreground" />
                <button
                  type="button"
                  onClick={() => onSelect({ kind: "host", id: hop.toHostId })}
                  className="truncate font-medium text-foreground hover:underline"
                >
                  {hop.toHostname}
                </button>
              </div>
              <span className="shrink-0 text-[10px] text-muted-foreground">
                ×{hop.count}
              </span>
            </li>
          ))}
        </ul>
      </Section>
    </>
  )
}

function FrontierInspectorBody({
  leadId,
  topology,
  onSelect,
}: {
  leadId: string
  topology: NetworkTopology
  onSelect: (next: TopologySelection | null) => void
}) {
  const lead = topology.frontierById.get(leadId)
  if (!lead) return null
  const isGw = lead.kind === "unknown-gateway"

  return (
    <>
      <InspectorHeader
        icon={
          isGw ? (
            <HelpCircleIcon className="size-4 text-amber-500" />
          ) : (
            <RouteIcon className="size-4 text-sky-500" />
          )
        }
        title={lead.value}
        subtitle={isGw ? "Unknown gateway" : "Unexplored reachable subnet"}
        actions={
          <Button
            variant="ghost"
            size="icon"
            className="size-6 text-muted-foreground hover:text-foreground"
            onClick={() =>
              copyToClipboard(lead.value, isGw ? "gateway IP" : "CIDR")
            }
            title="Copy value"
            aria-label="Copy value"
          >
            <CopyIcon className="size-3.5" />
          </Button>
        }
        onClose={() => onSelect(null)}
      />
      <Section title={isGw ? "Routed through by" : "Reachable through"}>
        <ul className="flex flex-col gap-1">
          {lead.viaHostIds.map((hId) => {
            const h = topology.hostById.get(hId)
            if (!h) return null
            return (
              <li key={hId}>
                <button
                  type="button"
                  onClick={() => onSelect({ kind: "host", id: hId })}
                  className="font-mono text-[11px] text-foreground hover:underline"
                >
                  {h.machine.hostname}
                </button>
              </li>
            )
          })}
        </ul>
      </Section>
    </>
  )
}

function OriginInspectorBody({
  originId,
  topology,
  onSelect,
}: {
  originId: string
  topology: NetworkTopology
  onSelect: (next: TopologySelection | null) => void
}) {
  const orig = topology.externalOrigins.find((o) => o.id === originId)
  if (!orig) return null

  return (
    <>
      <InspectorHeader
        icon={<MonitorIcon className="size-4 text-violet-500" />}
        title={orig.label}
        subtitle="Unenumerated login origin"
        actions={
          <Button
            variant="ghost"
            size="icon"
            className="size-6 text-muted-foreground hover:text-foreground"
            onClick={() => copyToClipboard(orig.label, "origin")}
            title="Copy origin"
            aria-label="Copy origin"
          >
            <CopyIcon className="size-3.5" />
          </Button>
        }
        onClose={() => onSelect(null)}
      />
      <Section title="Logged into">
        <ul className="flex flex-col gap-1">
          {orig.targetHostIds.map((hId) => {
            const h = topology.hostById.get(hId)
            if (!h) return null
            return (
              <li key={hId}>
                <button
                  type="button"
                  onClick={() => onSelect({ kind: "host", id: hId })}
                  className="font-mono text-[11px] text-foreground hover:underline"
                >
                  {h.machine.hostname}
                </button>
              </li>
            )
          })}
        </ul>
      </Section>
    </>
  )
}

function EdgeInspectorBody({
  edgeId,
  topology,
  onSelect,
}: {
  edgeId: string
  topology: NetworkTopology
  onSelect: (next: TopologySelection | null) => void
}) {
  const edge = topology.edges.find((e) => e.id === edgeId)
  if (!edge) return null

  return (
    <>
      <InspectorHeader
        icon={<RouteIcon className="size-4 text-muted-foreground" />}
        title={edge.label || (edge.kind === "zone-link" ? "Segment interface" : "Default route")}
        subtitle={edge.kind === "zone-link" ? "Pivot ↔ Zone attachment" : "L3 route"}
        onClose={() => onSelect(null)}
      />
      {edge.details.length > 0 && (
        <Section title="Details">
          <ul className="flex flex-col gap-1 font-mono text-[11px] text-muted-foreground">
            {edge.details.map((d) => (
              <li key={d}>{d}</li>
            ))}
          </ul>
        </Section>
      )}
    </>
  )
}

function ArcInspectorBody({
  arcId,
  topology,
  onSelect,
}: {
  arcId: string
  topology: NetworkTopology
  onSelect: (next: TopologySelection | null) => void
}) {
  const arc = topology.loginArcs.find((a) => a.id === arcId)
  if (!arc) return null
  const srcName =
    topology.hostById.get(arc.sourceId)?.machine.hostname ??
    topology.externalOrigins.find((o) => o.id === arc.sourceId)?.label ??
    arc.sourceId
  const dstName =
    topology.hostById.get(arc.targetId)?.machine.hostname ?? arc.targetId

  return (
    <>
      <InspectorHeader
        icon={<UserIcon className="size-4 text-violet-500" />}
        title={`${srcName} → ${dstName}`}
        subtitle={arc.crossZone ? "Cross-zone lateral movement" : "Same-zone login"}
        onClose={() => onSelect(null)}
      />
      <Section title="Accounts on this hop">
        <ul className="flex flex-col gap-1">
          {arc.users.map((u) => (
            <li key={u.user} className="flex items-center justify-between font-mono text-[11px]">
              <button
                type="button"
                onClick={() =>
                  onSelect({ kind: "identity", id: identityTrackId(u.user) })
                }
                className="text-foreground hover:underline"
              >
                {u.user}
              </button>
              <span className="text-[10px] text-muted-foreground">×{u.count}</span>
            </li>
          ))}
        </ul>
      </Section>
    </>
  )
}
