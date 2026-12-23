import { lazy, Suspense } from "react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import { DateTimePicker } from "@/components/ui/date-picker"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { SuggestionInput, type SuggestionOption } from "@/components/ui/suggestion-input"
import { Textarea } from "@/components/ui/textarea"
import { LazyJsonEditor } from "@/components/ui/lazy-json-editor"
import { cn } from "@/lib/utils"
import { ArrowDownIcon, ArrowUpIcon, PlusIcon, XIcon } from "lucide-react"
import { BuildFileControl } from "@/components/builds/build-file-control"
import { CredentialFieldControl } from "@/components/findings/credential-field-control"
import { StreamFieldControl } from "@/components/minion-sessions/stream-field-control"
import { CONNECTION_FORMAT, choiceDetail, choiceTitle, connectionJSON } from "@/components/minion-sessions/connection-choices"
import { useConnectionChoices } from "@/components/minion-sessions/use-connection-choices"
import { useSessionFormId } from "@/components/minion-sessions/session-form-context"
import { move } from "@/components/builds/build-values"
import { FORMATS as GENERATED_FORMATS } from "@/lib/word-generator"
import { UserAgentCheck, UserAgentGenerator } from "./user-agent-generator"
import { TimezoneInput } from "./timezone-input"
import { MediaTypeInput } from "./media-type-input"
import { WordGenerator } from "./word-generator"
import {
  BYTE_UNITS,
  DURATION_HINT,
  byteUnitFactor,
  formatValue,
  humanizeBytes,
  localInputToRFC3339,
  validateValue,
  type ByteUnit,
  type Draft,
  type FieldDef,
  type MapEntry,
} from "./field-values"

/** A string or secret over several lines (protocol.FormatMultiline): a PEM key, say. */
const MULTILINE_FORMAT = "multiline"
/** A time zone as IANA names it (protocol.FormatTimezone): Europe/Berlin. */
const TIMEZONE_FORMAT = "timezone"
/** A media type (protocol.FormatMediaType): application/pdf. */
const MEDIA_TYPE_FORMAT = "media_type"
const REG_VALUE_FORMAT = "reg_value"

interface FieldControlProps {
  field: FieldDef
  draft: Draft
  onChange: (draft: Draft) => void
  id: string
  disabled?: boolean
  invalid?: boolean
  /**
   * The module's default, used when nothing is set — shown as the placeholder
   * (or the switch's resting state) so an empty control still says what
   * applies.
   */
  defaultValue?: unknown
  /** Secrets only: whether a value is stored. */
  secretSet?: boolean
}

/** One control per field type; the label, badges and errors live around it. */
// A session's connection param as the build form's connection editor
// (every setting of the channel's kind, set or not): a chunk of its own,
// fetched when one is shown.
const ConnectionField = lazy(() => import("@/components/minion-sessions/connection-field"))
const RegValueField = lazy(() => import("@/components/minion-sessions/reg-value-field"))

export function FieldControl({
  field,
  draft,
  onChange,
  id,
  disabled,
  invalid,
  defaultValue,
  secretSet,
}: FieldControlProps) {
  // A connection param's choices: the session's, in a session's command form.
  const connections = useConnectionChoices()
  const sessionFormId = useSessionFormId()
  const defaultText =
    defaultValue === null || defaultValue === undefined
      ? undefined
      : formatValue(field.type, defaultValue, field.unit)
  const placeholder = defaultText ?? field.placeholder ?? undefined

  switch (draft.kind) {
    case "bool":
      return (
        <div className="flex items-center gap-2">
          <Switch
            id={id}
            checked={draft.value ?? defaultValue === true}
            onCheckedChange={(checked) => onChange({ kind: "bool", value: checked })}
            disabled={disabled}
            aria-invalid={invalid || undefined}
          />
          <span className="text-sm text-muted-foreground">
            {(draft.value ?? defaultValue === true) ? "On" : "Off"}
            {draft.value === null && defaultText !== undefined && " (default)"}
          </span>
        </div>
      )

    case "secret":
      return (
        <SecretControl
          id={id}
          draft={draft}
          onChange={onChange}
          disabled={disabled}
          invalid={invalid}
          isSet={!!secretSet}
          placeholder={field.placeholder ?? undefined}
        />
      )

    case "bytes":
      return (
        <BytesControl
          id={id}
          draft={draft}
          onChange={onChange}
          disabled={disabled}
          invalid={invalid}
          placeholder={placeholder}
        />
      )

    case "set":
      return (
        <OptionsControl
          id={id}
          field={field}
          draft={draft}
          onChange={onChange}
          disabled={disabled}
          invalid={invalid}
          defaultValue={defaultValue}
        />
      )

    case "stream":
      return <StreamFieldControl id={id} draft={draft} onChange={onChange} disabled={disabled} invalid={invalid} />

    case "credentials":
      return (
        <CredentialFieldControl id={id} field={field} draft={draft} onChange={onChange} disabled={disabled} invalid={invalid} />
      )

    case "file":
      return (
        <BuildFileControl
          id={id}
          field={field}
          draft={draft}
          onChange={onChange}
          disabled={disabled}
          invalid={invalid}
        />
      )

    case "map":
      return (
        <MapControl
          id={id}
          field={field}
          draft={draft}
          onChange={onChange}
          disabled={disabled}
          invalid={invalid}
          defaultText={defaultText}
        />
      )

    case "list":
      return (
        <ListControl
          id={id}
          field={field}
          draft={draft}
          onChange={onChange}
          disabled={disabled}
          invalid={invalid}
          defaultText={defaultText}
        />
      )

    case "json":
      // In a session's command form, a connection as a form, its JSON a toggle away.
      if (field.format === CONNECTION_FORMAT && sessionFormId) {
        return (
          <Suspense fallback={<span className="text-sm text-muted-foreground">Loading the connection form…</span>}>
            <ConnectionField
              text={draft.text}
              onChange={(t) => onChange({ kind: "json", text: t })}
              disabled={!!disabled}
              idPrefix={id}
              label={field.label || field.key}
            />
          </Suspense>
        )
      }
      if (field.format === REG_VALUE_FORMAT) {
        return (
          <Suspense fallback={<span className="text-sm text-muted-foreground">Loading registry value editor…</span>}>
            <RegValueField
              text={draft.text}
              onChange={(t) => onChange({ kind: "json", text: t })}
              disabled={!!disabled}
              idPrefix={id}
              label={field.label || field.key}
            />
          </Suspense>
        )
      }
      return (
        <div className="flex flex-col gap-1">
          {/* A connection: one of the session's fills the editor, then it is edited as JSON. */}
          {field.format === CONNECTION_FORMAT && connections.some((c) => c.value) && (
            <Select
              value={null}
              onValueChange={(v) => {
                const c = connections.find((x) => String(x.place) === v)
                if (c?.value) onChange({ kind: "json", text: connectionJSON(c.value) })
              }}
              disabled={disabled}
            >
              <SelectTrigger id={id} className="w-full" aria-label="Fill from one of the session's connections">
                <SelectValue placeholder="Fill from one of the session's connections" />
              </SelectTrigger>
              <SelectContent>
                {connections.map((c) => (
                  <SelectItem key={c.place} value={String(c.place)} description={choiceDetail(c)}>
                    {choiceTitle(c)}
                    {c.inUse && <span className="text-xs text-muted-foreground"> · in use</span>}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          )}
          <LazyJsonEditor
            value={draft.text}
            onChange={(t) => onChange({ kind: "json", text: t })}
            readOnly={disabled}
            className={cn("rounded-md border", invalid && "border-destructive")}
            style={{ height: jsonEditorHeight(draft.text) }}
            aria-label={field.label || field.key}
          />
          {draft.text.trim() === "" && defaultText !== undefined && (
            <span className="text-xs text-muted-foreground">
              Empty: the default, <code className="font-mono">{defaultText}</code>
            </span>
          )}
        </div>
      )

    case "text":
      break
  }

  const text = draft.text
  const setText = (t: string) => onChange({ kind: "text", text: t })

  switch (field.type) {
    case "enum": {
      const options = field.options ?? []
      const defaultOption =
        typeof defaultValue === "string"
          ? options.find((o) => o.value === defaultValue)
          : undefined
      return (
        <Select
          value={text === "" ? null : text}
          onValueChange={(v) => setText(typeof v === "string" ? v : "")}
          disabled={disabled}
        >
          <SelectTrigger id={id} className="w-full max-w-72" aria-invalid={invalid || undefined}>
            <SelectValue
              placeholder={
                defaultOption
                  ? `${defaultOption.label || defaultOption.value} (default)`
                  : "Select…"
              }
            />
          </SelectTrigger>
          <SelectContent>
            {options.map((o) => (
              <SelectItem key={o.value} value={o.value} description={o.description}>
                {o.label || o.value}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      )
    }

    case "duration":
      return (
        <div className="flex flex-col gap-1">
          <Input
            id={id}
            value={text}
            onChange={(e) => setText(e.target.value)}
            disabled={disabled}
            aria-invalid={invalid || undefined}
            placeholder={placeholder ?? "30s"}
            spellCheck={false}
            className="w-full max-w-72"
          />
          <span className="text-xs text-muted-foreground">{DURATION_HINT}</span>
        </div>
      )

    case "datetime": {
      const utc = text.trim() === "" ? null : localInputToRFC3339(text.trim())
      return (
        <div className="flex flex-col gap-1">
          <DateTimePicker
            id={id}
            value={text}
            onChange={setText}
            // The field's own bounds (RFC 3339): past them, dimmed in the calendar.
            min={typeof field.min === "string" ? field.min : null}
            max={typeof field.max === "string" ? field.max : null}
            disabled={disabled}
            invalid={invalid}
            className="w-full max-w-72"
          />
          <span className="text-xs text-muted-foreground">
            {utc ? `${utc} (UTC)` : defaultText !== undefined ? `Default: ${defaultText}` : "In your local time"}
          </span>
        </div>
      )
    }

    case "int":
      // One of the session's connections, picked by place, channel and address: the minion gets its place.
      if (field.format === CONNECTION_FORMAT && connections.length > 0) {
        return (
          <Select value={text.trim() === "" ? null : text.trim()} onValueChange={(v) => typeof v === "string" && setText(v)} disabled={disabled}>
            <SelectTrigger id={id} className="w-full" aria-invalid={invalid || undefined}>
              <SelectValue placeholder="Pick a connection">
                {(v: string | null) => {
                  const c = connections.find((x) => String(x.place) === v)
                  return c ? choiceTitle(c) : v ? `connection ${v}` : "Pick a connection"
                }}
              </SelectValue>
            </SelectTrigger>
            <SelectContent>
              {connections.map((c) => (
                <SelectItem key={c.place} value={String(c.place)} description={choiceDetail(c)}>
                  {choiceTitle(c)}
                  {c.inUse && <span className="text-xs text-muted-foreground"> · in use</span>}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        )
      }
      return (
        <div className="flex items-center gap-2">
          <Input
            id={id}
            value={text}
            onChange={(e) => setText(e.target.value)}
            disabled={disabled}
            aria-invalid={invalid || undefined}
            placeholder={placeholder}
            inputMode="numeric"
            min={typeof field.min === "number" ? field.min : undefined}
            max={typeof field.max === "number" ? field.max : undefined}
            className="w-full max-w-48"
          />
          {field.unit && (
            <span className="text-sm text-muted-foreground">{field.unit}</span>
          )}
        </div>
      )
    case "number":
      return (
        <div className="flex items-center gap-2">
          <Input
            id={id}
            value={text}
            onChange={(e) => setText(e.target.value)}
            disabled={disabled}
            aria-invalid={invalid || undefined}
            placeholder={placeholder}
            inputMode="decimal"
            min={typeof field.min === "number" ? field.min : undefined}
            max={typeof field.max === "number" ? field.max : undefined}
            className="w-full max-w-48"
          />
          {field.unit && (
            <span className="text-sm text-muted-foreground">{field.unit}</span>
          )}
        </div>
      )

    default: {
      // Text over several lines (a PEM key): a one-line box would drop its
      // line breaks, so a box of several lines, a secret's too (a text
      // area cannot be masked).
      if (field.format === MULTILINE_FORMAT) {
        return (
          <Textarea
            id={id}
            value={text}
            onChange={(e) => setText(e.target.value)}
            disabled={disabled}
            aria-invalid={invalid || undefined}
            placeholder={field.placeholder ?? undefined}
            maxLength={field.maxLength ?? undefined}
            rows={6}
            autoComplete="off"
            spellCheck={false}
            className="text-xs"
          />
        )
      }
      // string, url, secret-as-text (action params), and unknown types.
      const input = (
        <Input
          id={id}
          type={field.type === "secret" ? "password" : "text"}
          inputMode={field.type === "url" ? "url" : undefined}
          value={text}
          onChange={(e) => setText(e.target.value)}
          disabled={disabled}
          aria-invalid={invalid || undefined}
          placeholder={field.type === "secret" ? (field.placeholder ?? undefined) : placeholder}
          maxLength={field.maxLength ?? undefined}
          autoComplete={field.type === "secret" ? "new-password" : "off"}
          spellCheck={false}
        />
      )
      // A helper for what the field holds, when the module says so.
      if (field.type === "string" && field.format === "user_agent") {
        // Checked under it: the value, or the module's default while empty.
        const empty = text.trim() === ""
        const checked = empty ? (typeof defaultValue === "string" ? defaultValue : "") : text
        return (
          <div className="flex flex-col gap-1">
            <div className="flex items-center gap-2">
              <div className="min-w-0 flex-1">{input}</div>
              <UserAgentGenerator value={text} onUse={setText} disabled={disabled} />
            </div>
            <UserAgentCheck value={checked} isDefault={empty} onUpdate={setText} disabled={disabled} />
          </div>
        )
      }
      // A time zone (protocol.FormatTimezone): the browser's suggested as
      // it is typed.
      if (field.type === "string" && field.format === TIMEZONE_FORMAT) {
        return (
          <TimezoneInput
            id={id}
            value={text}
            onChange={setText}
            disabled={disabled}
            invalid={invalid}
            placeholder={placeholder}
            maxLength={field.maxLength ?? undefined}
          />
        )
      }
      // A media type (protocol.FormatMediaType): common ones suggested as it
      // is typed.
      if (field.type === "string" && field.format === MEDIA_TYPE_FORMAT) {
        return (
          <MediaTypeInput
            id={id}
            value={text}
            onChange={setText}
            disabled={disabled}
            invalid={invalid}
            placeholder={placeholder}
            maxLength={field.maxLength ?? undefined}
          />
        )
      }
      if (field.type === "string" && field.options && field.options.length > 0) {
        const q = text.trim().toLowerCase()
        const exactMatch = q !== "" && field.options.some((o) => o.value.toLowerCase() === q)
        const filtered =
          q === "" || exactMatch
            ? field.options
            : field.options.filter(
                (o) =>
                  o.value.toLowerCase().includes(q) ||
                  (o.label ?? "").toLowerCase().includes(q),
              )
        const options: SuggestionOption[] = filtered.map((o) => ({
          value: o.value,
          label: o.label || o.value,
          hint: o.label && o.label !== o.value ? o.value : undefined,
          subtitle: o.description ? (
            <span className="text-xs text-muted-foreground">{o.description}</span>
          ) : undefined,
        }))
        return (
          <SuggestionInput
            id={id}
            freeText
            openOnFocus
            search={text}
            onSearchChange={setText}
            selected={null}
            onSelect={() => {}}
            options={options}
            placeholder={placeholder}
            emptyMessage="None suggested — custom value will be used"
            disabled={disabled}
            invalid={invalid}
            maxLength={field.maxLength ?? undefined}
            className="w-full max-w-72"
          />
        )
      }
      if (field.type === "string" && field.format && GENERATED_FORMATS.includes(field.format)) {
        return (
          <div className="flex items-center gap-2">
            <div className="min-w-0 flex-1">{input}</div>
            <WordGenerator
              format={field.format}
              fits={(v) => validateValue(field, v) === null}
              onUse={setText}
              disabled={disabled}
            />
          </div>
        )
      }
      return input
    }
  }
}

/**
 * enum_list: one checkbox per option, with its description. Past max_items
 * the unchecked ones are disabled.
 */
function OptionsControl({
  id,
  field,
  draft,
  onChange,
  disabled,
  invalid,
  defaultValue,
}: {
  id: string
  field: FieldDef
  draft: Extract<Draft, { kind: "set" }>
  onChange: (d: Draft) => void
  disabled?: boolean
  invalid?: boolean
  defaultValue?: unknown
}) {
  const options = field.options ?? []
  const picked = new Set(draft.values)
  const full = field.maxItems != null && draft.values.length >= field.maxItems
  const defaults = Array.isArray(defaultValue) ? defaultValue.map(String) : []
  return (
    <div id={id} role="group" aria-invalid={invalid || undefined} className="flex flex-col gap-2">
      {options.map((o) => {
        const checked = picked.has(o.value)
        return (
          <label key={o.value} className="flex items-start gap-2 text-sm">
            <Checkbox
              className="mt-0.5"
              checked={checked}
              disabled={disabled || (!checked && full)}
              onCheckedChange={(on) =>
                onChange({
                  kind: "set",
                  values: on ? [...draft.values, o.value] : draft.values.filter((v) => v !== o.value),
                })
              }
            />
            <span className="flex flex-col">
              <span>{o.label || o.value}</span>
              {o.description && <span className="text-xs text-muted-foreground">{o.description}</span>}
            </span>
          </label>
        )
      })}
      {(draft.values.length === 0 && defaults.length > 0) || field.maxItems != null ? (
        <span className="text-xs text-muted-foreground">
          {draft.values.length === 0 && defaults.length > 0 && `Default: ${defaults.join(", ")}`}
          {draft.values.length === 0 && defaults.length > 0 && field.maxItems != null && " · "}
          {field.maxItems != null && `At most ${field.maxItems}`}
        </span>
      ) : null}
    </div>
  )
}

/**
 * bytes: a number and a unit (B to TiB), with what it comes to. It reads
 * nothing of the form around it, so a dialog can use it on its own
 * (minion-sessions' Upload here).
 */
export function BytesControl({
  id,
  draft,
  onChange,
  disabled,
  invalid,
  placeholder,
}: {
  id: string
  draft: Extract<Draft, { kind: "bytes" }>
  onChange: (d: Draft) => void
  disabled?: boolean
  invalid?: boolean
  placeholder?: string
}) {
  const amount = parseFloat(draft.text)
  const hint =
    draft.text.trim() !== "" && Number.isFinite(amount)
      ? `${(amount * byteUnitFactor(draft.unit)).toLocaleString()} bytes`
      : null
  return (
    <div className="flex flex-wrap items-center gap-2">
      <Input
        id={id}
        value={draft.text}
        onChange={(e) => onChange({ ...draft, text: e.target.value })}
        disabled={disabled}
        aria-invalid={invalid || undefined}
        placeholder={placeholder}
        inputMode="decimal"
        min={0}
        className="w-40"
      />
      <Select
        value={draft.unit}
        onValueChange={(v) => {
          if (typeof v === "string") onChange({ ...draft, unit: v as ByteUnit })
        }}
        disabled={disabled}
      >
        <SelectTrigger className="w-24" aria-label="Unit">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {BYTE_UNITS.map((u) => (
            <SelectItem key={u} value={u}>
              {u}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {hint && draft.unit !== "B" && (
        <span className="text-xs text-muted-foreground">= {hint}</span>
      )}
      {hint && draft.unit === "B" && amount >= 1024 && (
        <span className="text-xs text-muted-foreground">≈ {humanizeBytes(amount)}</span>
      )}
    </div>
  )
}

/**
 * string_list: one row per item (value, move up/down, remove), and "Add", like
 * string_map. Order is kept, as it can matter (fallback addresses, say); a
 * blank row is ignored on save.
 */
function ListControl({
  id,
  field,
  draft,
  onChange,
  disabled,
  invalid,
  defaultText,
}: {
  id: string
  field: FieldDef
  draft: Extract<Draft, { kind: "list" }>
  onChange: (d: Draft) => void
  disabled?: boolean
  invalid?: boolean
  defaultText?: string
}) {
  const items = draft.items
  const set = (next: string[]) => onChange({ kind: "list", items: next })
  const full = field.maxItems != null && items.length >= field.maxItems

  return (
    <div className="flex flex-col gap-2">
      {items.length === 0 && (
        <span className="text-sm text-muted-foreground">
          {defaultText !== undefined && defaultText !== "(empty)" ? `Default: ${defaultText}` : "None"}
        </span>
      )}
      {items.map((item, i) => (
        <div key={i} className="flex items-center gap-1">
          <Input
            id={i === 0 ? id : undefined}
            value={item}
            onChange={(ev) => set(items.map((v, j) => (j === i ? ev.target.value : v)))}
            placeholder={field.placeholder ?? undefined}
            aria-label={`${field.label} ${i + 1}`}
            disabled={disabled}
            aria-invalid={invalid || undefined}
            autoComplete="off"
            spellCheck={false}
            className="mr-1 min-w-0 flex-1 font-mono text-sm"
          />
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            onClick={() => set(move(items, i, -1))}
            disabled={disabled || i === 0}
            title="Move up"
            aria-label="Move up"
          >
            <ArrowUpIcon />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            onClick={() => set(move(items, i, 1))}
            disabled={disabled || i === items.length - 1}
            title="Move down"
            aria-label="Move down"
          >
            <ArrowDownIcon />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            onClick={() => set(items.filter((_, j) => j !== i))}
            disabled={disabled}
            title="Remove"
            aria-label="Remove"
          >
            <XIcon />
          </Button>
        </div>
      ))}
      <div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => set([...items, ""])}
          disabled={disabled || full}
          title={full ? `At most ${field.maxItems}` : undefined}
        >
          <PlusIcon />
          Add
        </Button>
      </div>
    </div>
  )
}

/**
 * string_map: one row per entry (key, value, remove), and "Add". Rows keep
 * their order while editing; a blank row is ignored on save.
 */
function MapControl({
  id,
  field,
  draft,
  onChange,
  disabled,
  invalid,
  defaultText,
}: {
  id: string
  field: FieldDef
  draft: Extract<Draft, { kind: "map" }>
  onChange: (d: Draft) => void
  disabled?: boolean
  invalid?: boolean
  defaultText?: string
}) {
  const entries = draft.entries
  const set = (next: MapEntry[]) => onChange({ kind: "map", entries: next })
  const update = (i: number, patch: Partial<MapEntry>) =>
    set(entries.map((e, j) => (j === i ? { ...e, ...patch } : e)))
  const full = field.maxItems != null && entries.length >= field.maxItems

  return (
    <div className="flex flex-col gap-2">
      {entries.length === 0 && (
        <span className="text-sm text-muted-foreground">
          {defaultText !== undefined && defaultText !== "(empty)" ? `Default: ${defaultText}` : "None"}
        </span>
      )}
      {entries.map((e, i) => (
        <div key={i} className="flex items-center gap-2">
          <Input
            id={i === 0 ? id : undefined}
            value={e.key}
            onChange={(ev) => update(i, { key: ev.target.value })}
            placeholder="Key"
            aria-label="Key"
            disabled={disabled}
            aria-invalid={invalid || undefined}
            autoComplete="off"
            spellCheck={false}
            className="w-2/5 font-mono text-sm"
          />
          <Input
            value={e.value}
            onChange={(ev) => update(i, { value: ev.target.value })}
            placeholder="Value"
            aria-label={e.key ? `Value of ${e.key}` : "Value"}
            disabled={disabled}
            aria-invalid={invalid || undefined}
            autoComplete="off"
            spellCheck={false}
            className="min-w-0 flex-1 font-mono text-sm"
          />
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            onClick={() => set(entries.filter((_, j) => j !== i))}
            disabled={disabled}
            title="Remove"
            aria-label="Remove"
          >
            <XIcon />
          </Button>
        </div>
      ))}
      <div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => set([...entries, { key: "", value: "" }])}
          disabled={disabled || full}
          title={full ? `At most ${field.maxItems}` : undefined}
        >
          <PlusIcon />
          Add
        </Button>
      </div>
    </div>
  )
}

function SecretControl({
  id,
  draft,
  onChange,
  disabled,
  invalid,
  isSet,
  placeholder,
}: {
  id: string
  draft: Extract<Draft, { kind: "secret" }>
  onChange: (d: Draft) => void
  disabled?: boolean
  invalid?: boolean
  isSet: boolean
  placeholder?: string
}) {
  const keep = () => onChange({ kind: "secret", mode: "keep", text: "" })

  if (draft.mode === "replace") {
    return (
      <div className="flex items-center gap-2">
        <Input
          id={id}
          type="password"
          value={draft.text}
          onChange={(e) => onChange({ ...draft, text: e.target.value })}
          disabled={disabled}
          aria-invalid={invalid || undefined}
          placeholder={placeholder ?? "New value"}
          autoComplete="new-password"
          autoFocus
        />
        <Button type="button" variant="ghost" size="sm" onClick={keep}>
          Cancel
        </Button>
      </div>
    )
  }

  return (
    <div className="flex items-center gap-2">
      {draft.mode === "clear" ? (
        <Badge variant="destructive">Will be cleared</Badge>
      ) : isSet ? (
        <Badge variant="secondary">Set</Badge>
      ) : (
        <Badge variant="outline">Not set</Badge>
      )}
      {draft.mode === "clear" ? (
        <Button type="button" variant="ghost" size="sm" onClick={keep} disabled={disabled}>
          Undo
        </Button>
      ) : (
        <Button
          id={id}
          type="button"
          variant="outline"
          size="sm"
          onClick={() => onChange({ kind: "secret", mode: "replace", text: "" })}
          disabled={disabled}
        >
          {isSet ? "Replace…" : "Set…"}
        </Button>
      )}
    </div>
  )
}

/**
 * A JSON field's editor height: its text whole where there is room (a
 * line is 13 px at 1.6, plus the toolbar), 12rem at least, and at most 60%
 * of the screen, past which it scrolls.
 */
function jsonEditorHeight(text: string): string {
  const lines = text.split("\n").length
  return `clamp(12rem, ${lines * 21 + 56}px, 60vh)`
}
