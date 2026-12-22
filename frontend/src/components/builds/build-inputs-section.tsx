import { useContext, useRef, useState } from "react"
import { ArrowDownIcon, ArrowUpIcon, FileIcon, PackageIcon, UploadIcon, XIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { SettingRow, SettingsSection } from "@/components/ui/settings-rows"
import { formatBytes } from "@/lib/format-bytes"
import { sectionId } from "@/lib/section-id"
import { ModuleIcon } from "@/components/modules/module-icon"
import type { ModuleIconSvgs } from "@/components/modules/module-icon-values"
import { initialDraft, type Draft } from "@/components/modules/management/field-values"
import { BuildFilesContext } from "./build-files-context"
import { FieldRow } from "./build-field-row"
import {
  acceptsSummary,
  artifactMatchesAccepts,
  candidateDescriptor,
  effectiveInputMaxItems,
  fileInputBinding,
  fileInputFits,
  filePlatformOptions,
  move,
  platformLabel,
  type CandidateBuild,
  type FactoryKind,
  type InputBinding,
  type Target,
  type TargetInput,
} from "./build-values"

export const ARTIFACT_INPUTS = "Artifact inputs"

export function BuildInputsSection({
  target,
  inputs,
  candidates,
  candidatesById,
  allKinds,
  icons,
  errors,
  disabled,
  onChange,
}: {
  target: Target
  inputs: Record<string, InputBinding[]>
  candidates: readonly CandidateBuild[]
  candidatesById: ReadonlyMap<string, CandidateBuild>
  allKinds: ReadonlyMap<string, FactoryKind>
  icons: ReadonlyMap<string, ModuleIconSvgs>
  errors: Record<string, string>
  disabled?: boolean
  onChange: (slotKey: string, items: InputBinding[]) => void
}) {
  if (target.inputs.length === 0) return null

  return (
    <SettingsSection id={sectionId(ARTIFACT_INPUTS)} title={ARTIFACT_INPUTS}>
      {errors.inputs && <p className="text-sm text-destructive">{errors.inputs}</p>}
      {target.inputs.map((slot) => (
        <BuildInputSlotRow
          key={slot.key}
          target={target}
          slot={slot}
          selected={inputs[slot.key] ?? []}
          candidates={candidates}
          candidatesById={candidatesById}
          allKinds={allKinds}
          icons={icons}
          errors={errors}
          disabled={disabled}
          onChange={(items) => onChange(slot.key, items)}
        />
      ))}
    </SettingsSection>
  )
}

export function BuildInputSlotRow({
  target,
  slot,
  selected,
  candidates,
  candidatesById,
  allKinds,
  icons,
  errors,
  disabled,
  onChange,
}: {
  target: Target
  slot: TargetInput
  selected: readonly InputBinding[]
  candidates: readonly CandidateBuild[]
  candidatesById: ReadonlyMap<string, CandidateBuild>
  allKinds: ReadonlyMap<string, FactoryKind>
  icons: ReadonlyMap<string, ModuleIconSvgs>
  errors: Record<string, string>
  disabled?: boolean
  onChange: (items: InputBinding[]) => void
}) {
  const slotError = errors[`inputs.${slot.key}`]
  return (
    <SettingRow
      id={`build-input-${slot.key}`}
      label={slot.label || slot.key}
      required={slot.required}
      help={
        slot.description
          ? `${slot.description}${target.platformFrom === slot.key ? " · determines this build's platform when a Logos build is picked" : ""}`
          : target.platformFrom === slot.key
            ? "Determines this build's platform when a Logos build is picked."
            : undefined
      }
      error={slotError}
    >
      <BuildInputSlotControl
        id={`build-input-${slot.key}`}
        target={target}
        slot={slot}
        selected={selected}
        candidates={candidates}
        candidatesById={candidatesById}
        allKinds={allKinds}
        icons={icons}
        errors={errors}
        disabled={disabled}
        invalid={!!slotError}
        onChange={onChange}
      />
    </SettingRow>
  )
}

function BuildInputSlotControl({
  id,
  target,
  slot,
  selected,
  candidates,
  candidatesById,
  allKinds,
  icons,
  errors,
  disabled,
  invalid,
  onChange,
}: {
  id: string
  target: Target
  slot: TargetInput
  selected: readonly InputBinding[]
  candidates: readonly CandidateBuild[]
  candidatesById: ReadonlyMap<string, CandidateBuild>
  allKinds: ReadonlyMap<string, FactoryKind>
  icons: ReadonlyMap<string, ModuleIconSvgs>
  errors: Record<string, string>
  disabled?: boolean
  invalid?: boolean
  onChange: (items: InputBinding[]) => void
}) {
  const filesCtx = useContext(BuildFilesContext)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [progress, setProgress] = useState<number | null>(null)
  const [uploadError, setUploadError] = useState<string | null>(null)
  const busy = progress !== null

  const maxItems = effectiveInputMaxItems(slot)
  const chosenBuilds = new Set(
    selected.filter((x): x is Extract<InputBinding, { source: "build" }> => x.source === "build").map((x) => x.buildId.toLowerCase()),
  )
  const chosenFiles = new Set(
    selected.filter((x): x is Extract<InputBinding, { source: "file" }> => x.source === "file").map((x) => x.fileId.toLowerCase()),
  )

  const fittingBuilds = candidates.filter((cand) => {
    if (chosenBuilds.has(cand.id.toLowerCase())) return false
    const desc = candidateDescriptor(cand, allKinds)
    if (!desc) return false
    if (!artifactMatchesAccepts(desc, slot.accepts)) return false
    if (target.platformFrom === slot.key && !target.platforms.includes(desc.platform)) return false
    return true
  })

  const fittingFiles =
    slot.allowFiles && filesCtx
      ? filesCtx.files.filter((f) => !chosenFiles.has(f.id.toLowerCase()) && fileInputFits(slot, f) === null)
      : []

  const perFilePlatforms =
    target.platformFrom !== slot.key && (slot.accepts?.platforms.length ?? 0) > 0
      ? filePlatformOptions(slot.accepts!.platforms, target.platforms)
      : []

  const hasPickerControls = fittingBuilds.length > 0 || Boolean(slot.allowFiles && filesCtx) || selected.length === 0
  const canAdd = selected.length < maxItems && hasPickerControls

  function addItem(item: InputBinding) {
    onChange(slot.multiple ? [...selected, item] : [item])
  }

  function removeItem(index: number) {
    setUploadError(null)
    onChange(selected.filter((_, j) => j !== index))
  }

  function updateItem(index: number, next: InputBinding) {
    onChange(selected.map((it, j) => (j === index ? next : it)))
  }

  async function handleUpload(file: File) {
    if (!filesCtx) return
    setUploadError(null)
    const misfit = fileInputFits(slot, { name: file.name, size: file.size, mediaType: file.type })
    if (misfit) {
      setUploadError(misfit)
      return
    }
    setProgress(0)
    try {
      const uploaded = await filesCtx.upload(file, setProgress)
      const defaultPlatform = perFilePlatforms.length === 1 ? perFilePlatforms[0] : undefined
      addItem(fileInputBinding(slot, uploaded.id, defaultPlatform))
    } catch (err) {
      setUploadError(err instanceof Error ? err.message : "Upload failed")
    } finally {
      setProgress(null)
    }
  }

  return (
    <div className="flex flex-col gap-2">
      {selected.map((item, i) => {
        const at = slot.multiple ? `inputs.${slot.key}[${i}]` : `inputs.${slot.key}`
        const itemError = errors[at]
        if (item.source === "file") {
          const f = filesCtx?.files.find((x) => x.id === item.fileId || x.id.toLowerCase() === item.fileId.toLowerCase())
          const platformError = errors[`${at}.platform`]
          const filenameError = errors[`${at}.filename`]
          return (
            <div
              key={`file:${item.fileId}:${i}`}
              className="flex min-w-0 flex-col gap-2 rounded-md border px-3 py-2 text-sm"
              aria-invalid={invalid || !!itemError || undefined}
            >
              <div className="flex min-w-0 items-center gap-2">
                <FileIcon className="size-4 shrink-0 text-muted-foreground" />
                <div className="flex min-w-0 flex-1 flex-col">
                  <span className="truncate font-medium">{f ? f.name : "An uploaded file this operation no longer has"}</span>
                  <span className="truncate text-xs text-muted-foreground">
                    {f ? (
                      <>
                        {formatBytes(f.size)}
                        {f.mediaType && <> · {f.mediaType}</>}
                      </>
                    ) : (
                      <span className="font-mono">{item.fileId}</span>
                    )}
                  </span>
                </div>
                <Badge variant="outline" className="shrink-0 font-mono text-[10px]">
                  file
                </Badge>
                {slot.multiple && selected.length > 1 && (
                  <div className="flex shrink-0 items-center">
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-xs"
                      disabled={disabled || busy || i === 0}
                      onClick={() => onChange(move(selected, i, -1))}
                      title="Move up"
                      aria-label="Move up"
                    >
                      <ArrowUpIcon />
                    </Button>
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-xs"
                      disabled={disabled || busy || i === selected.length - 1}
                      onClick={() => onChange(move(selected, i, 1))}
                      title="Move down"
                      aria-label="Move down"
                    >
                      <ArrowDownIcon />
                    </Button>
                  </div>
                )}
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  className="shrink-0"
                  onClick={() => removeItem(i)}
                  disabled={disabled || busy}
                  title="Remove"
                  aria-label="Remove"
                >
                  <XIcon />
                </Button>
              </div>
              {itemError && <span className="text-xs text-destructive">{itemError}</span>}
              <div className="flex flex-col gap-3 border-t pt-2.5">
                <FilenameOverrideRow
                  id={`${id}-file-${i}-filename`}
                  value={item.filename ?? ""}
                  placeholder={f?.name ?? "Keep original filename"}
                  error={filenameError}
                  disabled={disabled || busy}
                  onChange={(filename) => updateItem(i, { ...item, filename })}
                />
                {perFilePlatforms.length > 0 && (
                  <SettingRow
                    id={`${id}-file-${i}-platform`}
                    label="Platform"
                    required
                    error={platformError}
                  >
                    <Select
                      value={item.platform || null}
                      onValueChange={(v) => {
                        if (typeof v === "string") updateItem(i, { ...item, platform: v })
                      }}
                      disabled={disabled || busy}
                    >
                      <SelectTrigger
                        id={`${id}-file-${i}-platform`}
                        className="w-full max-w-64"
                        aria-invalid={!!platformError || undefined}
                      >
                        <SelectValue placeholder="Select platform…" />
                      </SelectTrigger>
                      <SelectContent>
                        {perFilePlatforms.map((p) => (
                          <SelectItem key={p} value={p} description={p}>
                            {platformLabel(p)}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </SettingRow>
                )}
                {slot.fileMetadata.map((metaField) => (
                  <FieldRow
                    key={metaField.key}
                    idPrefix={`${id}-file-${i}-meta`}
                    field={metaField}
                    draft={
                      item.metadata?.[metaField.key] ??
                      initialDraft(metaField, metaField.default ?? null, { secretAsText: true })
                    }
                    onChange={(d: Draft) =>
                      updateItem(i, {
                        ...item,
                        metadata: { ...(item.metadata ?? {}), [metaField.key]: d },
                      })
                    }
                    error={errors[`${at}.metadata.${metaField.key}`]}
                    disabled={disabled || busy}
                  />
                ))}
              </div>
            </div>
          )
        }

        const cand = candidatesById.get(item.buildId) ?? candidatesById.get(item.buildId.toLowerCase())
        const desc = cand ? candidateDescriptor(cand, allKinds) : null
        const title = cand ? cand.description || `${cand.moduleName} · ${cand.target}` : item.buildId
        const filenameError = errors[`${at}.filename`]
        return (
          <div
            key={`build:${item.buildId}:${i}`}
            className="flex min-w-0 flex-col gap-2 rounded-md border px-3 py-2 text-sm"
            aria-invalid={invalid || !!itemError || undefined}
          >
            <div className="flex min-w-0 items-center gap-2">
              {cand ? (
                <ModuleIcon type="factory" icon={icons.get(cand.moduleName)} className="size-4 shrink-0" />
              ) : (
                <PackageIcon className="size-4 shrink-0 text-muted-foreground" />
              )}
              <div className="flex min-w-0 flex-1 flex-col">
                <span className="truncate font-medium">{title}</span>
                <span className="truncate text-xs text-muted-foreground">
                  {cand && cand.artifact && !cand.artifact.deleted ? (
                    <>
                      <span className="font-mono">{cand.moduleName}</span> ·{" "}
                      <span className="font-mono">{cand.artifact.filename}</span> · {formatBytes(cand.artifact.size)}
                      {desc?.format && (
                        <>
                          {" "}
                          · <span className="font-mono">{desc.format}</span>
                        </>
                      )}
                      {desc?.platform && <> · {platformLabel(desc.platform)}</>}
                    </>
                  ) : (
                    <>
                      <span className="font-mono">{item.buildId}</span>
                      {cand?.artifact?.deleted ? " · artifact deleted" : ""}
                    </>
                  )}
                </span>
              </div>
              {desc && desc.traits.length > 0 && (
                <span className="hidden shrink-0 items-center gap-1 sm:flex">
                  {desc.traits.slice(0, 2).map((tr) => (
                    <Badge key={tr} variant="secondary" className="font-mono text-[10px]">
                      {tr}
                    </Badge>
                  ))}
                </span>
              )}
              {slot.multiple && selected.length > 1 && (
                <div className="flex shrink-0 items-center">
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-xs"
                    disabled={disabled || busy || i === 0}
                    onClick={() => onChange(move(selected, i, -1))}
                    title="Move up"
                    aria-label="Move up"
                  >
                    <ArrowUpIcon />
                  </Button>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon-xs"
                    disabled={disabled || busy || i === selected.length - 1}
                    onClick={() => onChange(move(selected, i, 1))}
                    title="Move down"
                    aria-label="Move down"
                  >
                    <ArrowDownIcon />
                  </Button>
                </div>
              )}
              <Button
                type="button"
                variant="ghost"
                size="icon-sm"
                className="shrink-0"
                onClick={() => removeItem(i)}
                disabled={disabled || busy}
                title="Remove"
                aria-label="Remove"
              >
                <XIcon />
              </Button>
            </div>
            {itemError && <span className="text-xs text-destructive">{itemError}</span>}
            <div className="border-t pt-2.5">
              <FilenameOverrideRow
                id={`${id}-build-${i}-filename`}
                value={item.filename ?? ""}
                placeholder={
                  slot.requireBuildFilename
                    ? "e.g. updater.exe"
                    : (cand?.artifact?.filename ?? "Keep original filename")
                }
                required={Boolean(slot.requireBuildFilename)}
                error={filenameError}
                disabled={disabled || busy}
                onChange={(filename) => updateItem(i, { ...item, filename })}
              />
            </div>
          </div>
        )
      })}

      {canAdd && (
        <div className="flex flex-wrap items-center gap-2">
          {fittingBuilds.length > 0 ? (
            <Select
              value={null}
              onValueChange={(v) => {
                if (typeof v === "string") addItem({ source: "build", buildId: v })
              }}
              disabled={disabled || busy}
            >
              <SelectTrigger id={id} className="w-full max-w-80" aria-invalid={invalid || undefined}>
                <SelectValue
                  placeholder={
                    slot.multiple
                      ? selected.length === 0
                        ? "Add a build…"
                        : "Add another build…"
                      : "Select a succeeded build…"
                  }
                />
              </SelectTrigger>
              <SelectContent>
                {fittingBuilds.map((cand) => {
                  const desc = candidateDescriptor(cand, allKinds)
                  const detail = [
                    cand.moduleName,
                    cand.artifact?.filename,
                    desc?.format,
                    desc?.platform ? platformLabel(desc.platform) : "",
                    cand.artifact ? formatBytes(cand.artifact.size) : "",
                  ]
                    .filter(Boolean)
                    .join(" · ")
                  return (
                    <SelectItem key={cand.id} value={cand.id} description={detail}>
                      {cand.description || `${cand.moduleName} · ${cand.target}`}
                    </SelectItem>
                  )
                })}
              </SelectContent>
            </Select>
          ) : (
            selected.length === 0 &&
            !slot.allowFiles && (
              <span className="text-sm text-muted-foreground">No compatible succeeded builds in this operation yet.</span>
            )
          )}

          {slot.allowFiles && filesCtx && (
            <>
              <input
                ref={fileInputRef}
                type="file"
                className="hidden"
                accept={slot.acceptFiles.join(",") || undefined}
                onChange={(e) => {
                  const file = e.target.files?.[0]
                  e.target.value = ""
                  if (file) void handleUpload(file)
                }}
              />
              <Button
                type="button"
                variant="outline"
                size="sm"
                onClick={() => fileInputRef.current?.click()}
                disabled={disabled || busy}
              >
                <UploadIcon />
                {busy ? `Uploading ${Math.round((progress ?? 0) * 100)}%` : "Upload file"}
              </Button>
              {fittingFiles.length > 0 && (
                <Select
                  value={null}
                  onValueChange={(v) => {
                    if (typeof v === "string") {
                      const defaultPlatform = perFilePlatforms.length === 1 ? perFilePlatforms[0] : undefined
                      addItem(fileInputBinding(slot, v, defaultPlatform))
                    }
                  }}
                  disabled={disabled || busy}
                >
                  <SelectTrigger className="w-full max-w-64" aria-label="Use an uploaded file">
                    <SelectValue placeholder="Or use uploaded file…" />
                  </SelectTrigger>
                  <SelectContent>
                    {fittingFiles.map((f) => (
                      <SelectItem key={f.id} value={f.id} description={formatBytes(f.size)}>
                        {f.name}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
            </>
          )}
        </div>
      )}

      {canAdd && <span className="text-xs text-muted-foreground">{acceptsSummary(slot)}</span>}
      {uploadError && <span className="text-sm text-destructive">{uploadError}</span>}
    </div>
  )
}

function FilenameOverrideRow({
  id,
  value,
  placeholder,
  required,
  error,
  disabled,
  onChange,
}: {
  id: string
  value: string
  placeholder: string
  required?: boolean
  error?: string
  disabled: boolean
  onChange: (next: string) => void
}) {
  return (
    <SettingRow
      id={id}
      label="Name inside bundle"
      required={required}
      help={
        required
          ? "Filename to store this build under inside the bundle (does not rename the source record)."
          : "Optional filename to store this item under inside the bundle (does not rename the source record)."
      }
      error={error}
    >
      <Input
        id={id}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
        maxLength={255}
        disabled={disabled}
        aria-invalid={!!error || undefined}
      />
    </SettingRow>
  )
}
