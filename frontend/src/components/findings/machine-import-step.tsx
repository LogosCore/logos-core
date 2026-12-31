import { useMemo, useState } from "react"
import { ArrowLeftIcon, SparklesIcon, TriangleAlertIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Textarea } from "@/components/ui/textarea"
import { DialogFooter } from "@/components/ui/dialog"
import { makeClientId } from "@/components/findings/credential-key-drafts"
import {
  loginToDraft,
  type MachineFormValues,
} from "@/components/findings/machine-drafts"
import { useMachineImport, type MachineImport } from "@/graphql/hooks/machines"
import type { MachineImportRole } from "@/graphql/gql/graphql"

type ParseResult = MachineImport
type ParsedLine = MachineImport["lines"][number]

export type MachineImportSection = "interfaces" | "routes" | "logins"

interface MachineImportStepProps {
  section: MachineImportSection
  os?: string
  // A patch of imported drafts. Most commands yield one category; `ipconfig /all`
  // yields interfaces + default-gateway routes + hostname. The dialog merges
  // each present list into the form's existing drafts by natural identity.
  onApply: (
    patch: Partial<
      Pick<MachineFormValues, "interfaces" | "routes" | "logins" | "hostname">
    >,
  ) => void
  onBack: () => void
}

const IP_ADDR_PLACEHOLDER = `ip a
2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 ...
    link/ether 08:00:27:12:34:56 brd ff:ff:ff:ff:ff:ff
    inet 10.0.5.12/24 brd 10.0.5.255 scope global eth0`

const IP_ROUTE_PLACEHOLDER = `ip ro
default via 10.0.5.1 dev eth0 proto dhcp metric 100
10.0.8.0/24 via 10.0.5.1 dev eth0`

const ROUTE_PRINT_PLACEHOLDER = `route print
Active Routes:
Network Destination        Netmask          Gateway       Interface  Metric
          0.0.0.0          0.0.0.0       10.10.20.1     10.10.20.15     25
        10.20.0.0      255.255.0.0     10.10.20.254     10.10.20.15     30`

const LAST_PLACEHOLDER = `last
alice    pts/0   10.0.5.12   Tue Jun 10 14:02   still logged in
bob      pts/1   10.0.5.20   Mon Jun  9 09:15 - 17:44  (08:29)
root     tty1                Sun Jun  8 21:03 - 21:10  (00:07)`

const WINDOWS_LOGINS_PLACEHOLDER = `quser
 USERNAME              SESSIONNAME        ID  STATE   IDLE TIME  LOGON TIME
>administrator         rdp-tcp#2           2  Active          .  6/10/2026 2:02 PM

— or: net session —
\\\\10.10.20.15          ADMINISTRATOR        Windows 2002      2     00:00:14`

const IPCONFIG_PLACEHOLDER = `ipconfig /all
Ethernet adapter Ethernet0:
   Physical Address. . . . . . . . . : 00-0C-29-3E-4B-5A
   IPv4 Address. . . . . . . . . . . : 10.10.20.15(Preferred)
   Subnet Mask . . . . . . . . . . . : 255.255.255.0
   Default Gateway . . . . . . . . . : 10.10.20.1`

function isWindowsOs(os?: string): boolean {
  return os?.trim().toLowerCase() === "windows"
}

function placeholderFor(section: MachineImportSection, os?: string): string {
  const win = isWindowsOs(os)
  if (section === "logins") {
    return win ? WINDOWS_LOGINS_PLACEHOLDER : LAST_PLACEHOLDER
  }
  if (section === "routes") {
    return win ? ROUTE_PRINT_PLACEHOLDER : IP_ROUTE_PLACEHOLDER
  }
  return win ? IPCONFIG_PLACEHOLDER : IP_ADDR_PLACEHOLDER
}

const CODE_CLASS = "rounded bg-muted px-1 py-0.5 text-xs"

function ImportHint({
  section,
  os,
}: {
  section: MachineImportSection
  os?: string
}) {
  const win = isWindowsOs(os)
  const detail =
    section === "logins" ? (
      win ? (
        <>
          <code className={CODE_CLASS}>quser</code> (
          <code className={CODE_CLASS}>query user</code>) for local/RDP
          sessions, or <code className={CODE_CLASS}>net session</code> for
          remote SMB logins. Results merge into existing footprints.
        </>
      ) : (
        <>
          <code className={CODE_CLASS}>last</code> or{" "}
          <code className={CODE_CLASS}>lastb</code> on Linux/macOS/BSD, or{" "}
          <code className={CODE_CLASS}>quser</code> /{" "}
          <code className={CODE_CLASS}>net session</code> on Windows. Results
          merge into existing footprints.
        </>
      )
    ) : section === "routes" ? (
      win ? (
        <>
          <code className={CODE_CLASS}>route print</code> for active and
          persistent pivot routes, or{" "}
          <code className={CODE_CLASS}>ipconfig /all</code> for default
          gateways.
        </>
      ) : (
        <>
          <code className={CODE_CLASS}>ip ro</code> on Linux, or{" "}
          <code className={CODE_CLASS}>route print</code> /{" "}
          <code className={CODE_CLASS}>ipconfig /all</code> on Windows.
        </>
      )
    ) : win ? (
      <>
        <code className={CODE_CLASS}>ipconfig /all</code> on Windows (EN, RU,
        UK, DE, ES, FR — also imports default gateways and host name), or{" "}
        <code className={CODE_CLASS}>ip a</code> on Linux.
      </>
    ) : (
      <>
        <code className={CODE_CLASS}>ip a</code> on Linux, or{" "}
        <code className={CODE_CLASS}>ipconfig /all</code> on Windows (EN, RU,
        UK, DE, ES, FR — also imports default gateways and host name).
      </>
    )

  return (
    <p className="text-sm text-muted-foreground">
      Paste command output (with or without the command line): {detail}
    </p>
  )
}

const ROLE_CLASS: Record<MachineImportRole, string> = {
  used: "text-emerald-600 dark:text-emerald-400",
  skipped: "text-muted-foreground/60",
  error: "text-destructive underline decoration-wavy underline-offset-2",
}

// The machine form's "Magic" step: paste recon command output, see a live
// highlight of what will be imported (used) / ignored (skipped) / rejected
// (error), then commit it back into the form. Core reads the output
// (parseMachineImport, the machineimport package); this is presentation + the
// parsed→draft bridge.
export function MachineImportStep({
  section,
  os,
  onApply,
  onBack,
}: MachineImportStepProps) {
  const [text, setText] = useState("")
  const { result, settled } = useMachineImport(text)

  // Apply only a reading of the text as it is now.
  const canParse =
    settled && result.command != null && result.errorCount === 0 && result.usedCount > 0

  function handleParse() {
    if (!canParse) return
    const interfaceDrafts = result.interfaces.map((i) => ({
      _id: makeClientId(),
      name: i.name,
      mac: i.mac,
      addresses: i.addresses.join("\n"),
    }))
    const routeDrafts = result.routes.map((r) => ({
      _id: makeClientId(),
      destination: r.destination,
      gateway: r.gateway,
      interface: r.interface,
    }))
    if (result.command === "ip-addr") {
      onApply({ interfaces: interfaceDrafts })
    } else if (result.command === "ip-route" || result.command === "route-print") {
      onApply({ routes: routeDrafts })
    } else if (result.command === "ipconfig") {
      // ipconfig yields several categories at once; only non-empty ones are included.
      onApply({
        ...(interfaceDrafts.length > 0 && { interfaces: interfaceDrafts }),
        ...(routeDrafts.length > 0 && { routes: routeDrafts }),
        ...(result.hostname && { hostname: result.hostname }),
      })
    } else {
      onApply({ logins: result.logins.map(loginToDraft) })
    }
    onBack()
  }

  return (
    <div className="flex min-h-0 flex-col">
      <div className="-mx-1 min-h-0 flex-1 space-y-3 overflow-y-auto px-1">
        <ImportHint section={section} os={os} />

        <Textarea
          rows={8}
          value={text}
          onChange={(e) => setText(e.target.value)}
          placeholder={placeholderFor(section, os)}
          spellCheck={false}
          autoFocus
          className="font-mono text-xs"
          aria-label="Command and output"
        />

        {text.trim().length > 0 && <Preview result={result} />}
      </div>

      <DialogFooter className="mt-4 sm:justify-between">
        <Button type="button" variant="ghost" onClick={onBack}>
          <ArrowLeftIcon className="size-4" />
          Back
        </Button>
        <Button type="button" onClick={handleParse} disabled={!canParse}>
          <SparklesIcon className="size-4" />
          Parse
        </Button>
      </DialogFooter>
    </div>
  )
}

// A line carries no signal worth showing inline when it has no error and every
// segment is skipped (loopback/veth headers, valid_lft lines, on-link routes).
// Long runs of these are collapsed so the few used/error lines stay visible —
// container machines can have 100+ skipped veth interfaces.
function isSkippedLine(line: ParsedLine): boolean {
  return !line.error && line.segments.every((s) => s.role === "skipped")
}

const RUN_THRESHOLD = 3

type PreviewItem =
  | { kind: "line"; line: ParsedLine; key: number }
  | { kind: "run"; lines: ParsedLine[]; key: number }

function groupLines(lines: ParsedLine[]): PreviewItem[] {
  const items: PreviewItem[] = []
  let run: { line: ParsedLine; idx: number }[] = []
  const flush = () => {
    if (run.length === 0) return
    if (run.length >= RUN_THRESHOLD) {
      items.push({ kind: "run", lines: run.map((r) => r.line), key: run[0].idx })
    } else {
      for (const r of run) items.push({ kind: "line", line: r.line, key: r.idx })
    }
    run = []
  }
  lines.forEach((line, idx) => {
    if (isSkippedLine(line)) {
      run.push({ line, idx })
    } else {
      flush()
      items.push({ kind: "line", line, key: idx })
    }
  })
  flush()
  return items
}

function Preview({ result }: { result: ParseResult }) {
  const items = useMemo(() => groupLines(result.lines), [result.lines])
  const [expanded, setExpanded] = useState<Set<number>>(new Set())

  function toggle(key: number) {
    setExpanded((prev) => {
      const next = new Set(prev)
      if (next.has(key)) next.delete(key)
      else next.add(key)
      return next
    })
  }

  return (
    <div className="space-y-2">
      <div className="flex items-center justify-between gap-3 text-xs">
        <Legend />
        <Summary result={result} />
      </div>
      <pre className="max-h-64 overflow-y-auto whitespace-pre-wrap break-all rounded-md border bg-muted/20 p-3 font-mono text-xs leading-relaxed">
        {items.map((item) =>
          item.kind === "line" ? (
            <LineRow key={item.key} line={item.line} />
          ) : (
            <FoldedRun
              key={item.key}
              lines={item.lines}
              expanded={expanded.has(item.key)}
              onToggle={() => toggle(item.key)}
            />
          ),
        )}
      </pre>
    </div>
  )
}

function LineRow({ line }: { line: ParsedLine }) {
  return (
    <div>
      {line.raw.length === 0
        ? " "
        : line.segments.map((seg, j) => (
            <span key={j} className={ROLE_CLASS[seg.role]}>
              {seg.text}
            </span>
          ))}
      {line.error && (
        <span className="text-destructive"> {"←"} {line.error}</span>
      )}
    </div>
  )
}

function FoldedRun({
  lines,
  expanded,
  onToggle,
}: {
  lines: ParsedLine[]
  expanded: boolean
  onToggle: () => void
}) {
  return (
    <>
      <button
        type="button"
        onClick={onToggle}
        className="block w-full cursor-pointer select-none text-left italic text-muted-foreground/70 hover:text-foreground"
      >
        {expanded
          ? "⋯ hide skipped"
          : `⋯ ${lines.length} skipped line${lines.length === 1 ? "" : "s"}`}
      </button>
      {expanded && lines.map((line, j) => <LineRow key={j} line={line} />)}
    </>
  )
}

function Legend() {
  return (
    <div className="flex items-center gap-3 text-muted-foreground">
      <Swatch className="bg-emerald-500" label="used" />
      <Swatch className="bg-muted-foreground/60" label="skipped" />
      <Swatch className="bg-destructive" label="error" />
    </div>
  )
}

function Swatch({ className, label }: { className: string; label: string }) {
  return (
    <span className="flex items-center gap-1.5">
      <span className={`size-2 rounded-full ${className}`} />
      {label}
    </span>
  )
}

function Summary({ result }: { result: ParseResult }) {
  if (result.commandError) {
    return (
      <span className="flex items-center gap-1.5 font-medium text-destructive">
        <TriangleAlertIcon className="size-3.5" />
        {result.commandError}
      </span>
    )
  }
  if (result.errorCount > 0) {
    return (
      <span className="flex items-center gap-1.5 font-medium text-destructive">
        <TriangleAlertIcon className="size-3.5" />
        {result.errorCount} line{result.errorCount === 1 ? "" : "s"} with errors —
        fix or remove to parse.
      </span>
    )
  }
  // ipconfig fills several categories at once — list each non-empty one.
  if (result.command === "ipconfig") {
    const parts: string[] = []
    if (result.interfaces.length > 0) {
      parts.push(plural(result.interfaces.length, "interface"))
    }
    if (result.routes.length > 0) parts.push(plural(result.routes.length, "route"))
    if (result.hostname) parts.push("hostname")
    if (parts.length === 0) {
      return (
        <span className="text-muted-foreground">
          Nothing recognized — ipconfig output in an unsupported display
          language (supported: EN, RU, UK, DE, ES, FR).
        </span>
      )
    }
    return (
      <span className="text-muted-foreground">
        Will import {parts.join(" · ")}
        {result.skippedCount > 0 && ` · ${result.skippedCount} skipped`}
      </span>
    )
  }
  const noun =
    result.command === "ip-route" || result.command === "route-print"
      ? "route"
      : result.command === "last" ||
          result.command === "quser" ||
          result.command === "net-session"
        ? "login"
        : "interface"
  return (
    <span className="text-muted-foreground">
      Will import {plural(result.usedCount, noun)}
      {result.skippedCount > 0 && ` · ${result.skippedCount} skipped`}
    </span>
  )
}

function plural(count: number, noun: string): string {
  return `${count} ${noun}${count === 1 ? "" : "s"}`
}
