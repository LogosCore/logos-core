import { ArrowDownIcon, ArrowUpIcon, PackageIcon, XIcon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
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
import {
  acceptsSummary,
  artifactMatchesAccepts,
  candidateDescriptor,
  effectiveInputMaxItems,
  move,
  platformLabel,
  type CandidateBuild,
  type FactoryKind,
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
  inputs: Record<string, string[]>
  candidates: readonly CandidateBuild[]
  candidatesById: ReadonlyMap<string, CandidateBuild>
  allKinds: ReadonlyMap<string, FactoryKind>
  icons: ReadonlyMap<string, ModuleIconSvgs>
  errors: Record<string, string>
  disabled?: boolean
  onChange: (slotKey: string, buildIds: string[]) => void
}) {
  if (target.inputs.length === 0) return null

  return (
    <SettingsSection id={sectionId(ARTIFACT_INPUTS)} title={ARTIFACT_INPUTS}>
      {errors.inputs && <p className="text-sm text-destructive">{errors.inputs}</p>}
      {target.inputs.map((slot) => {
        const selected = inputs[slot.key] ?? []
        const slotError =
          errors[`inputs.${slot.key}`] ??
          Object.entries(errors).find(([k]) => k.startsWith(`inputs.${slot.key}[`))?.[1]
        return (
          <SettingRow
            key={slot.key}
            id={`build-input-${slot.key}`}
            label={slot.label || slot.key}
            required={slot.required}
            help={
              slot.description
                ? `${slot.description}${target.platformFrom === slot.key ? " · determines this build's platform" : ""}`
                : target.platformFrom === slot.key
                  ? "Determines this build's platform."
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
              disabled={disabled}
              invalid={!!slotError}
              onChange={(ids) => onChange(slot.key, ids)}
            />
          </SettingRow>
        )
      })}
    </SettingsSection>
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
  disabled,
  invalid,
  onChange,
}: {
  id: string
  target: Target
  slot: TargetInput
  selected: readonly string[]
  candidates: readonly CandidateBuild[]
  candidatesById: ReadonlyMap<string, CandidateBuild>
  allKinds: ReadonlyMap<string, FactoryKind>
  icons: ReadonlyMap<string, ModuleIconSvgs>
  disabled?: boolean
  invalid?: boolean
  onChange: (ids: string[]) => void
}) {
  const maxItems = effectiveInputMaxItems(slot)
  const chosenSet = new Set(selected.map((s) => s.toLowerCase()))
  const fitting = candidates.filter((cand) => {
    if (chosenSet.has(cand.id.toLowerCase())) return false
    const desc = candidateDescriptor(cand, allKinds)
    if (!desc) return false
    if (!artifactMatchesAccepts(desc, slot.accepts)) return false
    if (target.platformFrom === slot.key && !target.platforms.includes(desc.platform)) return false
    return true
  })

  return (
    <div className="flex flex-col gap-2">
      {selected.map((buildId, i) => {
        const cand = candidatesById.get(buildId) ?? candidatesById.get(buildId.toLowerCase())
        const desc = cand ? candidateDescriptor(cand, allKinds) : null
        const title = cand ? cand.description || `${cand.moduleName} · ${cand.target}` : buildId
        return (
          <div
            key={`${buildId}-${i}`}
            className="flex min-w-0 items-center gap-2 rounded-md border px-3 py-2 text-sm"
            aria-invalid={invalid || undefined}
          >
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
                    <span className="font-mono">{buildId}</span>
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
                  disabled={disabled || i === 0}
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
                  disabled={disabled || i === selected.length - 1}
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
              onClick={() => onChange(selected.filter((_, j) => j !== i))}
              disabled={disabled}
              title="Remove"
              aria-label="Remove"
            >
              <XIcon />
            </Button>
          </div>
        )
      })}

      {(slot.multiple ? selected.length < maxItems : selected.length === 0 || fitting.length > 0) && (
        <div className="flex flex-wrap items-center gap-2">
          {fitting.length > 0 ? (
            <Select
              value={null}
              onValueChange={(v) => {
                if (typeof v === "string") {
                  onChange(slot.multiple ? [...selected, v] : [v])
                }
              }}
              disabled={disabled}
            >
              <SelectTrigger id={id} className="w-full max-w-96" aria-invalid={invalid || undefined}>
                <SelectValue
                  placeholder={
                    slot.multiple
                      ? selected.length === 0
                        ? "Add a build…"
                        : "Add another build…"
                      : selected.length > 0
                        ? "Replace with another build…"
                        : "Select a succeeded build…"
                  }
                />
              </SelectTrigger>
              <SelectContent>
                {fitting.map((cand) => {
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
            selected.length === 0 && (
              <span className="text-sm text-muted-foreground">No compatible succeeded builds in this operation yet.</span>
            )
          )}
        </div>
      )}

      <span className="text-xs text-muted-foreground">{acceptsSummary(slot)}</span>
    </div>
  )
}
