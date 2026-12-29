import { useMemo } from "react"
import {
  PlusIcon,
  FilterIcon,
  TagIcon,
  UploadIcon,
  DownloadIcon,
  Loader2Icon,
} from "lucide-react"
import { Button } from "@/components/ui/button"
import { FilterMultiSelect } from "@/components/ui/filter-multi-select"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { SearchInput } from "@/components/ui/search-input"
import { useHashStore } from "@/stores/hashes"
import { useHashExport } from "@/hooks/use-hash-export"
import { useHashTags, useMyHashTags } from "@/graphql/hooks/hashes"
import {
  HASH_STATUSES,
  hashStatusLabel,
} from "@/components/findings/hash-status-utils"
import type { HashStatus } from "@/graphql/gql/graphql"
import type { FindingsMode } from "@/components/findings/findings-mode"
import { OperationMultiSelect } from "@/components/findings/operation-multi-select"
import { useFindingsOpsParam } from "@/hooks/use-findings-ops-param"

const HAS_CRED_VALUES = {
  all: "__all__",
  cracked: "__cracked__",
  uncracked: "__uncracked__",
} as const

const HAS_CRED_LABELS: Record<string, string> = {
  [HAS_CRED_VALUES.all]: "All hashes",
  [HAS_CRED_VALUES.cracked]: "Cracked only",
  [HAS_CRED_VALUES.uncracked]: "Uncracked only",
}

interface HashesToolbarProps {
  mode: FindingsMode
}

export function HashesToolbar({ mode }: HashesToolbarProps) {
  const filters = useHashStore((s) => s.filters)
  const setSearch = useHashStore((s) => s.setSearch)
  const setStatuses = useHashStore((s) => s.setStatuses)
  const setHasCredential = useHashStore((s) => s.setHasCredential)
  const setTags = useHashStore((s) => s.setTags)
  const openCreate = useHashStore((s) => s.openCreateDialog)
  const openBulk = useHashStore((s) => s.openBulkImportDialog)

  const scopedTags = useHashTags(mode.kind === "scoped" ? mode.operationId : "")
  const myTags = useMyHashTags(
    mode.kind === "global" ? mode.operationIds : null,
    { enabled: mode.kind === "global" },
  )
  const tagsData = mode.kind === "scoped" ? scopedTags.data : myTags.data
  const availableTags = useMemo(() => {
    if (!tagsData) return []
    return "hashTags" in tagsData ? tagsData.hashTags : tagsData.myHashTags
  }, [tagsData])

  // Map the tri-state hasCredential filter to / from the single-select value.
  const hasCredValue =
    filters.hasCredential === true
      ? HAS_CRED_VALUES.cracked
      : filters.hasCredential === false
        ? HAS_CRED_VALUES.uncracked
        : HAS_CRED_VALUES.all

  function onHasCredChange(v: string | null) {
    if (v === HAS_CRED_VALUES.cracked) setHasCredential(true)
    else if (v === HAS_CRED_VALUES.uncracked) setHasCredential(false)
    else setHasCredential(null)
  }

  const statusOptions = useMemo(
    () => HASH_STATUSES.map((s) => ({ value: s, label: hashStatusLabel(s) })),
    [],
  )
  const tagOptions = useMemo(
    () => availableTags.map((t) => ({ value: t, label: t })),
    [availableTags],
  )

  return (
    <div className="flex flex-wrap items-center gap-2">
      {mode.kind === "global" && <GlobalOperationPicker />}
      <SearchInput
        value={filters.search}
        onValueChange={setSearch}
        placeholder="Search hash value or comment..."
        className="relative w-full max-w-md"
      />

      <FilterMultiSelect
        icon={<FilterIcon className="size-4" />}
        noun={{ one: "status", many: "statuses" }}
        options={statusOptions}
        value={filters.statuses}
        onChange={(next) => setStatuses(next as HashStatus[])}
        align="start"
      />

      <Select value={hasCredValue} onValueChange={onHasCredChange}>
        <SelectTrigger className="min-w-[12rem]">
          <SelectValue>{(value: string) => HAS_CRED_LABELS[value] ?? value}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={HAS_CRED_VALUES.all}>All hashes</SelectItem>
          <SelectItem value={HAS_CRED_VALUES.cracked}>Cracked only</SelectItem>
          <SelectItem value={HAS_CRED_VALUES.uncracked}>Uncracked only</SelectItem>
        </SelectContent>
      </Select>

      <FilterMultiSelect
        icon={<TagIcon className="size-4" />}
        noun={{ one: "tag", many: "tags" }}
        options={tagOptions}
        value={filters.tags}
        onChange={setTags}
        align="start"
        emptyMessage="No tags yet. Add tags to hashes to filter by them."
      />

      <div className="ms-auto flex items-center gap-2">
        {/* Bulk import only makes sense once a target operation is fixed.
            In global mode we hide the button rather than show a disabled-state
            tooltip because the action's destination would otherwise be
            ambiguous (which op to import into?). */}
        {mode.kind === "scoped" && (
          <Button variant="outline" onClick={openBulk}>
            <UploadIcon className="size-4" />
            Bulk import
          </Button>
        )}
        <ExportMenu mode={mode} />
        <Button onClick={openCreate}>
          <PlusIcon className="size-4" />
          Add hash
        </Button>
      </div>
    </div>
  )
}

// Export the current (filtered) hash set as JSON or CSV. Paginates through the
// same `hashes` / `myHashes` query the table uses, so authorization and filter
// semantics are identical to what's on screen. Mirrors the credentials toolbar.
function ExportMenu({ mode }: { mode: FindingsMode }) {
  const { exportHashes, isExporting, progress } = useHashExport(mode)
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button variant="outline" disabled={isExporting}>
            {isExporting ? (
              <Loader2Icon className="size-4 animate-spin" />
            ) : (
              <DownloadIcon className="size-4" />
            )}
            {isExporting ? `Exporting ${progress}…` : "Export"}
          </Button>
        }
      />
      <DropdownMenuContent align="end">
        <DropdownMenuItem onClick={() => exportHashes("json")}>
          Export as JSON
        </DropdownMenuItem>
        <DropdownMenuItem onClick={() => exportHashes("csv")}>
          Export as CSV
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function GlobalOperationPicker() {
  const { operationIds, setOperationIds } = useFindingsOpsParam()
  return <OperationMultiSelect value={operationIds} onChange={setOperationIds} />
}
