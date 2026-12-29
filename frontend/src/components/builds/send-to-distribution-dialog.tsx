import { useMemo, useState } from "react"
import { useNavigate } from "react-router"
import { TruckIcon } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { SearchInput } from "@/components/ui/search-input"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { VirtualizedDataTable } from "@/components/ui/virtualized-data-table"
import { GroupIcon } from "@/components/files/groups-table"
import { errorMessage } from "@/components/modules/management/api-errors"
import type { OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import { useInfiniteOperationFileGroups, useSendBuildArtifactsToDistribution } from "@/graphql/hooks/operation-files"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { plainFilenameError } from "./build-values"

import { ErrorBanner } from "@/components/ui/error-banner"
type Group = OperationFileGroupFieldsFragment

export interface SendableBuild {
  id: string
  operationId: string
  description?: string | null
  artifact: {
    filename: string
    size: number
  }
}

const PICK_COLS = "grid-cols-[minmax(0,1fr)_56px_80px]"

/**
 * Copies one or more build/bundle artifacts directly into a distribution group
 * (new or existing) server-side, with optional per-file renaming.
 */
export function SendToDistributionDialog({
  builds,
  onClose,
  onSent,
}: {
  builds: SendableBuild[] | null
  onClose: () => void
  onSent?: (groupId: string) => void
}) {
  const send = useSendBuildArtifactsToDistribution()
  const open = builds !== null && builds.length > 0
  const key = builds?.map((b) => b.id).join(",") ?? ""
  return (
    <Dialog open={open} onOpenChange={(next) => !next && !send.isPending && onClose()}>
      <DialogContent className="sm:max-w-lg">
        {open && <SendForm key={key} builds={builds} send={send} onClose={onClose} onSent={onSent} />}
      </DialogContent>
    </Dialog>
  )
}

function SendForm({
  builds,
  send,
  onClose,
  onSent,
}: {
  builds: SendableBuild[]
  send: ReturnType<typeof useSendBuildArtifactsToDistribution>
  onClose: () => void
  onSent?: (groupId: string) => void
}) {
  const navigate = useNavigate()
  const operationId = builds[0].operationId
  const single = builds.length === 1

  const [mode, setMode] = useState<"new" | "existing">("new")
  const [groupName, setGroupName] = useState(() =>
    single ? (builds[0].description?.trim() || builds[0].artifact.filename) : "",
  )
  const [search, setSearch] = useState("")
  const [selectedGroup, setSelectedGroup] = useState<Group | null>(null)
  const [fileNames, setFileNames] = useState<Record<string, string>>(() =>
    Object.fromEntries(builds.map((b) => [b.id, b.artifact.filename])),
  )
  const [openAfter, setOpenAfter] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage } = useInfiniteOperationFileGroups({
    operationId,
    search: search.trim() || null,
  })
  const groups = useConnectionNodes(data, (p) => p.operationFileGroups)

  const fileNameErrors = useMemo(() => {
    const errs: Record<string, string> = {}
    const seen = new Map<string, string>()
    for (const b of builds) {
      const raw = fileNames[b.id] ?? ""
      const trimmed = raw.trim()
      if (!trimmed) {
        errs[b.id] = "Required"
        continue
      }
      const fnErr = plainFilenameError(trimmed)
      if (fnErr) {
        errs[b.id] = fnErr
        continue
      }
      const norm = trimmed.toLowerCase()
      const prevId = seen.get(norm)
      if (prevId) {
        errs[b.id] = "Duplicate file name"
        if (!errs[prevId]) errs[prevId] = "Duplicate file name"
      } else {
        seen.set(norm, b.id)
      }
    }
    return errs
  }, [builds, fileNames])

  const trimmedGroupName = groupName.trim()
  const hasValidFileNames = Object.keys(fileNameErrors).length === 0
  const canSubmit =
    !send.isPending &&
    hasValidFileNames &&
    (mode === "new" ? trimmedGroupName.length > 0 : selectedGroup !== null)

  async function submit() {
    if (!canSubmit) return
    setError(null)
    try {
      const res = await send.mutateAsync({
        operationId,
        items: builds.map((b) => ({
          buildId: b.id,
          fileName: (fileNames[b.id] ?? b.artifact.filename).trim(),
        })),
        groupId: mode === "existing" ? selectedGroup?.id : null,
        groupName: mode === "new" ? trimmedGroupName : null,
      })
      const created = res.sendBuildArtifactsToDistribution
      const groupId = created[0]?.groupId ?? selectedGroup?.id
      const targetName = mode === "new" ? trimmedGroupName : (selectedGroup?.name ?? "distribution")
      const summary =
        created.length === 1
          ? `Sent ${created[0].name} to ${targetName}`
          : `Sent ${created.length} artifacts to ${targetName}`

      onClose()
      if (groupId) {
        onSent?.(groupId)
      }
      if (openAfter && groupId) {
        toast.success(summary)
        void navigate(`/distributions/${groupId}`)
      } else {
        toast.success(summary, {
          action: groupId
            ? {
                label: "Open group",
                onClick: () => void navigate(`/distributions/${groupId}`),
              }
            : undefined,
        })
      }
    } catch (err) {
      setError(errorMessage(err, "Could not send artifact to distribution"))
    }
  }

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        void submit()
      }}
    >
      <DialogHeader>
        <DialogTitle className="flex items-center gap-2">
          <TruckIcon className="size-4 shrink-0" />
          {single ? "Send artifact to distribution" : `Send ${builds.length} artifacts to distribution`}
        </DialogTitle>
        <DialogDescription>
          Copies {single ? "the build artifact" : "the selected build artifacts"} directly into a distribution group so you
          can configure delivery strategies without re-uploading.
        </DialogDescription>
      </DialogHeader>

      <Tabs value={mode} onValueChange={(v) => setMode(v === "existing" ? "existing" : "new")} className="gap-3">
        <TabsList className="grid w-full grid-cols-2">
          <TabsTrigger value="new">New group</TabsTrigger>
          <TabsTrigger value="existing">Existing group</TabsTrigger>
        </TabsList>

        <TabsContent value="new" className="mt-0 flex flex-col gap-2">
          <Label htmlFor="dist-group-name">Group name</Label>
          <Input
            id="dist-group-name"
            value={groupName}
            onChange={(e) => setGroupName(e.target.value)}
            placeholder={single ? builds[0].artifact.filename : "e.g. Q4 payload drop"}
            disabled={send.isPending}
            autoFocus={mode === "new"}
          />
        </TabsContent>

        <TabsContent value="existing" className="mt-0 flex flex-col gap-2">
          <SearchInput
            value={search}
            onValueChange={setSearch}
            placeholder="Search groups..."
            className="relative w-full"
          />
          <div className="flex h-52 flex-none flex-col">
            <VirtualizedDataTable
              items={groups}
              isLoading={isLoading}
              isFetchingNextPage={isFetchingNextPage}
              hasNextPage={hasNextPage}
              fetchNextPage={fetchNextPage}
              gridCols={PICK_COLS}
              entityNoun="groups"
              header={
                <>
                  <div>Group</div>
                  <div className="text-right">Files</div>
                  <div className="text-right">Size</div>
                </>
              }
              emptyState={
                <p className="text-sm">
                  {search.trim() === "" ? "No distribution groups in this operation yet." : "No group matches the search."}
                </p>
              }
              renderRow={(g) => (
                <button
                  type="button"
                  onClick={() => setSelectedGroup(g)}
                  aria-pressed={selectedGroup?.id === g.id}
                  className={cn(
                    `grid w-full ${PICK_COLS} items-center gap-3 border-b px-4 py-1.5 text-left text-sm hover:bg-muted/50`,
                    selectedGroup?.id === g.id && "bg-accent hover:bg-accent",
                  )}
                >
                  <span className="flex min-w-0 items-baseline gap-2" title={g.name}>
                    <GroupIcon group={g} className="size-4 shrink-0 self-center text-muted-foreground" />
                    <span className="truncate">{g.name}</span>
                  </span>
                  <span className="text-right tabular-nums">{g.files.toLocaleString("en-US")}</span>
                  <span className="text-right text-muted-foreground tabular-nums">{formatBytes(g.size)}</span>
                </button>
              )}
            />
          </div>
        </TabsContent>
      </Tabs>

      {single ? (
        <div className="flex flex-col gap-1.5">
          <div className="flex items-baseline justify-between gap-2">
            <Label htmlFor="dist-file-name">File name</Label>
            <span className="text-xs text-muted-foreground tabular-nums">{formatBytes(builds[0].artifact.size)}</span>
          </div>
          <Input
            id="dist-file-name"
            value={fileNames[builds[0].id] ?? ""}
            onChange={(e) => setFileNames({ [builds[0].id]: e.target.value })}
            maxLength={255}
            disabled={send.isPending}
            aria-invalid={!!fileNameErrors[builds[0].id] || undefined}
          />
          {fileNameErrors[builds[0].id] && (
            <span className="text-xs text-destructive">{fileNameErrors[builds[0].id]}</span>
          )}
        </div>
      ) : (
        <div className="flex flex-col gap-1.5">
          <Label>Files ({builds.length})</Label>
          <div className="flex max-h-40 flex-col gap-1.5 overflow-y-auto rounded-md border p-2">
            {builds.map((b) => (
              <div key={b.id} className="flex flex-col gap-1">
                <div className="flex items-center gap-2">
                  <Input
                    aria-label={`File name for ${b.artifact.filename}`}
                    value={fileNames[b.id] ?? ""}
                    onChange={(e) => setFileNames((prev) => ({ ...prev, [b.id]: e.target.value }))}
                    maxLength={255}
                    disabled={send.isPending}
                    aria-invalid={!!fileNameErrors[b.id] || undefined}
                    className="h-8 text-xs"
                  />
                  <span className="w-16 shrink-0 text-right text-xs text-muted-foreground tabular-nums">
                    {formatBytes(b.artifact.size)}
                  </span>
                </div>
                {fileNameErrors[b.id] && <span className="text-xs text-destructive">{fileNameErrors[b.id]}</span>}
              </div>
            ))}
          </div>
        </div>
      )}

      <label className="flex cursor-pointer items-center gap-2 text-sm select-none">
        <Checkbox checked={openAfter} onCheckedChange={(v) => setOpenAfter(Boolean(v))} disabled={send.isPending} />
        <span>Open distribution group after sending</span>
      </label>

      {error && <ErrorBanner>{error}</ErrorBanner>}

      <DialogFooter>
        <Button type="button" variant="outline" onClick={onClose} disabled={send.isPending}>
          Cancel
        </Button>
        <Button type="submit" disabled={!canSubmit}>
          {send.isPending ? "Sending…" : single ? "Send to distribution" : `Send ${builds.length} files`}
        </Button>
      </DialogFooter>
    </form>
  )
}
