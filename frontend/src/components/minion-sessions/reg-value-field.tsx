import { useState } from "react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"

export const REG_VALUE_FORMAT = "reg_value"

const REG_TYPES = [
  { value: "sz", label: "REG_SZ (String)" },
  { value: "expand_sz", label: "REG_EXPAND_SZ (Expandable String)" },
  { value: "multi_sz", label: "REG_MULTI_SZ (Multi-String)" },
  { value: "dword", label: "REG_DWORD (32-bit)" },
  { value: "qword", label: "REG_QWORD (64-bit)" },
  { value: "binary", label: "REG_BINARY (Hex bytes)" },
  { value: "dword_be", label: "REG_DWORD_BIG_ENDIAN" },
  { value: "none", label: "REG_NONE (Hex bytes)" },
] as const

interface RegValueParsed {
  type: string
  data?: unknown
}

function parseRegJSON(text: string): RegValueParsed {
  if (!text.trim()) return { type: "sz", data: "" }
  try {
    const v = JSON.parse(text) as unknown
    if (v && typeof v === "object" && !Array.isArray(v)) {
      const obj = v as Record<string, unknown>
      if (typeof obj.type === "string") {
        return { type: obj.type, data: obj.data }
      }
    }
  } catch {
    // Fall back to default when JSON is incomplete.
  }
  return { type: "sz", data: "" }
}

export interface RegValueFieldProps {
  text: string
  onChange: (text: string) => void
  disabled?: boolean
  idPrefix: string
  label: string
}

export default function RegValueField({ text, onChange, disabled, idPrefix, label }: RegValueFieldProps) {
  const [asJSON, setAsJSON] = useState(false)
  const parsed = parseRegJSON(text)

  const emit = (nextType: string, nextData: unknown) => {
    const payload: Record<string, unknown> = { type: nextType }
    if (nextData !== undefined) payload.data = nextData
    onChange(JSON.stringify(payload, null, 2))
  }

  const handleTypeChange = (nextType: string) => {
    if (nextType === "sz" || nextType === "expand_sz") {
      emit(nextType, typeof parsed.data === "string" ? parsed.data : "")
    } else if (nextType === "multi_sz") {
      emit(nextType, Array.isArray(parsed.data) ? parsed.data : [])
    } else if (nextType === "dword" || nextType === "dword_be" || nextType === "qword") {
      emit(nextType, parsed.data !== undefined && parsed.data !== null && typeof parsed.data !== "object" ? String(parsed.data) : "0")
    } else {
      emit(nextType, typeof parsed.data === "string" ? parsed.data : "")
    }
  }

  if (asJSON) {
    return (
      <div className="flex flex-col gap-1.5">
        <textarea
          id={idPrefix}
          aria-label={label}
          value={text}
          disabled={disabled}
          onChange={(e) => onChange(e.target.value)}
          rows={5}
          className="w-full rounded-md border bg-background px-2.5 py-1.5 font-mono text-xs outline-none focus-visible:ring-1 focus-visible:ring-ring"
        />
        <div>
          <Button type="button" variant="ghost" size="xs" onClick={() => setAsJSON(false)}>
            Edit as a form
          </Button>
        </div>
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-2 rounded-md border p-2.5">
      <div className="flex items-center gap-2">
        <Select value={parsed.type} onValueChange={(v) => v && handleTypeChange(v)} disabled={disabled}>
          <SelectTrigger id={`${idPrefix}-type`} className="w-60" aria-label="Registry value type">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {REG_TYPES.map((t) => (
              <SelectItem key={t.value} value={t.value}>
                {t.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
        <Button type="button" variant="ghost" size="xs" className="ml-auto" onClick={() => setAsJSON(true)}>
          Edit as JSON
        </Button>
      </div>

      {(parsed.type === "sz" || parsed.type === "expand_sz") && (
        <Input
          id={idPrefix}
          aria-label={label}
          value={typeof parsed.data === "string" ? parsed.data : ""}
          disabled={disabled}
          placeholder="String value"
          onChange={(e) => emit(parsed.type, e.target.value)}
        />
      )}

      {parsed.type === "multi_sz" && (
        <textarea
          id={idPrefix}
          aria-label={label}
          rows={4}
          disabled={disabled}
          placeholder="One string per line"
          value={Array.isArray(parsed.data) ? parsed.data.map(String).join("\n") : ""}
          onChange={(e) => emit("multi_sz", e.target.value === "" ? [] : e.target.value.split("\n"))}
          className="w-full rounded-md border bg-background px-2.5 py-1.5 font-mono text-xs outline-none focus-visible:ring-1 focus-visible:ring-ring"
        />
      )}

      {(parsed.type === "dword" || parsed.type === "dword_be" || parsed.type === "qword") && (
        <Input
          id={idPrefix}
          aria-label={label}
          className="font-mono"
          disabled={disabled}
          placeholder="Decimal or 0x hex (e.g. 0x1f90 or 8080)"
          value={parsed.data !== undefined && parsed.data !== null ? String(parsed.data) : ""}
          onChange={(e) => emit(parsed.type, e.target.value)}
        />
      )}

      {(parsed.type === "binary" || parsed.type === "none") && (
        <textarea
          id={idPrefix}
          aria-label={label}
          rows={3}
          disabled={disabled}
          placeholder="Hex bytes (e.g. 010203ff)"
          value={typeof parsed.data === "string" ? parsed.data : ""}
          onChange={(e) => emit(parsed.type, e.target.value.replace(/\s+/g, ""))}
          className="w-full rounded-md border bg-background px-2.5 py-1.5 font-mono text-xs outline-none focus-visible:ring-1 focus-visible:ring-ring"
        />
      )}
    </div>
  )
}
