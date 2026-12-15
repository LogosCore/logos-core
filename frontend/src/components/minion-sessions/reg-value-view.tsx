import { useMemo, useState } from "react"
import { CopyIcon, DownloadIcon, EyeIcon, PencilIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { ContextMenuItem } from "@/components/ui/context-menu"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { copyToClipboard } from "@/lib/copy-to-clipboard"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import {
  bytesToHex,
  downloadRegValueBytes,
  extractRegValueBytes,
  formatHexDump,
  formatRegIntParts,
  formatRegValueCopy,
  formatRegValueData,
  regTypeLabel,
} from "./reg-key"

export interface RegValueSummary {
  keyPath: string
  name: string
  type: string
  rawType?: number | null
  size?: number | null
  data?: unknown
  truncated?: boolean
  synthetic?: boolean
}

const INITIAL_HEX_DUMP_BYTES = 64 * 1024

function cellTooltip(value: RegValueSummary, preview: string): string {
  if (value.synthetic) return "(value not set)"
  const bin = extractRegValueBytes(value.data)
  if (bin) {
    if (bin.bytes.length > 64) {
      return `${formatBytes(bin.bytes.length)} binary — open View value to inspect all bytes`
    }
    return preview
  }
  const full = formatRegValueCopy(value.type, value.data)
  if (full.length > 512) {
    return `${full.slice(0, 512)}… (${full.length.toLocaleString("en-US")} chars — open View value to inspect all)`
  }
  return full || preview
}

export function RegValueDataCell({ value, gone }: { value: RegValueSummary; gone?: boolean }) {
  const preview = value.synthetic ? "" : formatRegValueData(value.type, value.data)
  const title = cellTooltip(value, preview)

  return (
    <span className="flex min-w-0 items-center gap-1.5 font-mono text-xs" title={title}>
      {value.synthetic ? (
        <span className="truncate text-muted-foreground italic">(value not set)</span>
      ) : (
        <span className={cn("truncate", gone && "text-muted-foreground line-through")}>{preview}</span>
      )}
      {value.truncated && (
        <span
          className="shrink-0 rounded bg-amber-500/15 px-1 py-0.5 text-[10px] text-amber-600 dark:text-amber-400"
          title="Truncated on the host because the value exceeded the inline size limit"
        >
          truncated
        </span>
      )}
    </span>
  )
}

export function RegValueMenuItems({
  value,
  onView,
}: {
  value: RegValueSummary
  onView?: () => void
}) {
  const bin = value.synthetic ? null : extractRegValueBytes(value.data)
  const copyText = value.synthetic ? "" : formatRegValueCopy(value.type, value.data)

  return (
    <>
      {onView && !value.synthetic && (
        <ContextMenuItem onClick={onView}>
          <EyeIcon />
          View value…
        </ContextMenuItem>
      )}
      <ContextMenuItem onClick={() => void copyToClipboard(value.name || "(Default)", "value name")}>
        <CopyIcon />
        Copy name
      </ContextMenuItem>
      {bin ? (
        <>
          <ContextMenuItem onClick={() => void copyToClipboard(bytesToHex(bin.bytes, " "), "value hex")}>
            <CopyIcon />
            Copy hex
          </ContextMenuItem>
          <ContextMenuItem onClick={() => void copyToClipboard(bin.base64, "value base64")}>
            <CopyIcon />
            Copy base64
          </ContextMenuItem>
          <ContextMenuItem onClick={() => downloadRegValueBytes(value.name, bin.bytes)}>
            <DownloadIcon />
            Download binary
          </ContextMenuItem>
        </>
      ) : (
        copyText !== "" && (
          <ContextMenuItem onClick={() => void copyToClipboard(copyText, "value data")}>
            <CopyIcon />
            Copy data
          </ContextMenuItem>
        )
      )}
    </>
  )
}

type BinaryMode = "dump" | "hex" | "base64"

export function RegValueDialog({
  value,
  onClose,
  onEdit,
}: {
  value: RegValueSummary | null
  onClose: () => void
  onEdit?: () => void
}) {
  return (
    <Dialog open={!!value} onOpenChange={(o) => !o && onClose()}>
      <DialogContent className="sm:max-w-2xl">
        {value && (
          <RegValueDialogBody
            key={`${value.keyPath}\0${value.name}\0${value.type}`}
            value={value}
            onClose={onClose}
            onEdit={onEdit}
          />
        )}
      </DialogContent>
    </Dialog>
  )
}

function RegValueDialogBody({
  value,
  onClose,
  onEdit,
}: {
  value: RegValueSummary
  onClose: () => void
  onEdit?: () => void
}) {
  const [binaryMode, setBinaryMode] = useState<BinaryMode>("dump")
  const [showAllBinary, setShowAllBinary] = useState(false)

  const bin = useMemo(() => (!value.synthetic ? extractRegValueBytes(value.data) : null), [value])
  const intParts = useMemo(() => (!value.synthetic ? formatRegIntParts(value.type, value.data) : null), [value])
  const fullText = useMemo(() => (!value.synthetic ? formatRegValueCopy(value.type, value.data) : ""), [value])

  const dump = useMemo(() => {
    if (!bin) return null
    return formatHexDump(bin.bytes, showAllBinary ? undefined : INITIAL_HEX_DUMP_BYTES)
  }, [bin, showAllBinary])

  const hexBody = useMemo(() => {
    if (!bin) return ""
    const slice = !showAllBinary && bin.bytes.length > INITIAL_HEX_DUMP_BYTES ? bin.bytes.subarray(0, INITIAL_HEX_DUMP_BYTES) : bin.bytes
    return bytesToHex(slice, " ")
  }, [bin, showAllBinary])

  const isPartialView = !!bin && !showAllBinary && bin.bytes.length > INITIAL_HEX_DUMP_BYTES

  return (
    <>
      <DialogHeader>
        <DialogTitle className="flex items-center gap-2 font-mono text-sm">
          <span className={cn("truncate", value.name === "" && "text-muted-foreground italic")}>
            {value.name || "(Default)"}
          </span>
        </DialogTitle>
        <DialogDescription className="flex flex-wrap items-center gap-2 font-mono text-xs">
          <span className="min-w-0 truncate" title={value.keyPath}>
            {value.keyPath}
          </span>
          <span className="shrink-0 rounded bg-muted px-1.5 py-0.5 text-[11px] text-foreground">
            {regTypeLabel(value.type, value.rawType)}
          </span>
          {value.size != null && (
            <span className="shrink-0 text-muted-foreground tabular-nums">{formatBytes(value.size)}</span>
          )}
        </DialogDescription>
      </DialogHeader>

      <div className="flex min-w-0 flex-col gap-2">
        {value.truncated && (
          <div className="rounded-md border border-amber-500/30 bg-amber-500/10 px-2.5 py-1.5 text-xs text-amber-700 dark:text-amber-300">
            This value exceeded the minion&apos;s inline limit and was truncated on the host.
          </div>
        )}

        {value.synthetic ? (
          <p className="text-sm text-muted-foreground italic">(value not set)</p>
        ) : bin ? (
          <>
            <div className="flex flex-wrap items-center gap-1.5">
              <div className="inline-flex rounded-md border p-0.5 text-xs">
                {(
                  [
                    ["dump", "Hex dump"],
                    ["hex", "Hex"],
                    ["base64", "Base64"],
                  ] as const
                ).map(([mode, label]) => (
                  <button
                    key={mode}
                    type="button"
                    className={cn(
                      "cursor-pointer rounded px-2 py-0.5 transition-colors",
                      binaryMode === mode ? "bg-muted font-medium text-foreground" : "text-muted-foreground hover:text-foreground",
                    )}
                    onClick={() => setBinaryMode(mode)}
                  >
                    {label}
                  </button>
                ))}
              </div>
              <div className="ml-auto flex items-center gap-1">
                <Button
                  type="button"
                  variant="outline"
                  size="xs"
                  onClick={() => void copyToClipboard(bytesToHex(bin.bytes, " "), "value hex")}
                >
                  <CopyIcon />
                  Copy hex
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="xs"
                  onClick={() => void copyToClipboard(bin.base64, "value base64")}
                >
                  <CopyIcon />
                  Copy base64
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="xs"
                  onClick={() => downloadRegValueBytes(value.name, bin.bytes)}
                >
                  <DownloadIcon />
                  Download
                </Button>
              </div>
            </div>

            {bin.bytes.length === 0 ? (
              <p className="rounded-md border bg-muted/30 p-3 font-mono text-xs text-muted-foreground">(empty binary value)</p>
            ) : (
              <pre
                className={cn(
                  "max-h-96 overflow-auto rounded-md border bg-muted/30 p-3 font-mono text-xs leading-relaxed select-text",
                  binaryMode === "dump" ? "whitespace-pre" : "whitespace-pre-wrap break-all",
                )}
              >
                {binaryMode === "dump"
                  ? dump?.text
                  : binaryMode === "hex"
                    ? hexBody
                    : bin.base64}
              </pre>
            )}

            {isPartialView && binaryMode !== "base64" && (
              <div className="flex items-center justify-between text-xs text-muted-foreground">
                <span>
                  Showing first {formatBytes(INITIAL_HEX_DUMP_BYTES)} of {formatBytes(bin.bytes.length)} (Copy and Download always use all bytes).
                </span>
                <Button type="button" variant="ghost" size="xs" onClick={() => setShowAllBinary(true)}>
                  Show all
                </Button>
              </div>
            )}
          </>
        ) : intParts ? (
          <div className="flex flex-col gap-2">
            <div className="flex items-center justify-between gap-2 rounded-md border bg-muted/30 px-3 py-2 font-mono text-xs">
              <div className="flex items-center gap-3">
                <span className="w-16 text-muted-foreground">Hex</span>
                <span className="select-text">{intParts.hex}</span>
              </div>
              <Button type="button" variant="ghost" size="xs" onClick={() => void copyToClipboard(intParts.hex, "hex value")}>
                <CopyIcon />
                Copy
              </Button>
            </div>
            <div className="flex items-center justify-between gap-2 rounded-md border bg-muted/30 px-3 py-2 font-mono text-xs">
              <div className="flex items-center gap-3">
                <span className="w-16 text-muted-foreground">Decimal</span>
                <span className="select-text">{intParts.dec}</span>
              </div>
              <Button type="button" variant="ghost" size="xs" onClick={() => void copyToClipboard(intParts.dec, "decimal value")}>
                <CopyIcon />
                Copy
              </Button>
            </div>
          </div>
        ) : (
          <>
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>
                {value.type === "multi_sz" && Array.isArray(value.data)
                  ? `${value.data.length} ${value.data.length === 1 ? "string" : "strings"}`
                  : `${fullText.length.toLocaleString("en-US")} ${fullText.length === 1 ? "character" : "characters"}`}
              </span>
              <Button
                type="button"
                variant="outline"
                size="xs"
                disabled={fullText === ""}
                onClick={() => void copyToClipboard(fullText, "value data")}
              >
                <CopyIcon />
                Copy data
              </Button>
            </div>
            <pre className="max-h-96 overflow-auto rounded-md border bg-muted/30 p-3 font-mono text-xs leading-relaxed whitespace-pre-wrap break-all select-text">
              {fullText || <span className="text-muted-foreground italic">(empty)</span>}
            </pre>
          </>
        )}
      </div>

      <DialogFooter>
        {onEdit && !value.truncated && (
          <Button type="button" variant="outline" onClick={onEdit}>
            <PencilIcon />
            Edit…
          </Button>
        )}
        <Button type="button" variant="ghost" onClick={onClose}>
          Close
        </Button>
      </DialogFooter>
    </>
  )
}
