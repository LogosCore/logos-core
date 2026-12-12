import { useState } from "react"
import { useSearchParams } from "react-router"
import { toast } from "sonner"
import { HardDriveIcon, LoaderIcon, SparklesIcon } from "lucide-react"
import { errorMessage } from "@/components/modules/management/api-errors"
import { RetentionDialog } from "@/components/storage/retention-dialog"
import { StorageActionDialog } from "@/components/storage/storage-action-dialog"
import {
  BucketCard,
  BucketDistributionCard,
  CleanupCard,
  DiskCard,
  RetentionCard,
  SeaweedFSCard,
  StorageWarnings,
  type RetentionTarget,
} from "@/components/storage/storage-cards"
import { ActionsTable, CleanupTable, ConsumersEmpty, ConsumersTable, type CleanupOperation } from "@/components/storage/storage-tables"
import {
  bucketName,
  bucketWarnings,
  daysText,
  DEFAULT_OPERATION_FILES_RETENTION_DAYS,
  DEFAULT_RETENTION_DAYS,
  defaultBucket,
  groupsText,
  MAX_RETENTION_DAYS,
  parseDays,
  purposeLabel,
  recordingsText,
  storeBytes,
} from "@/components/storage/storage-values"
import { Button } from "@/components/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog"
import { SearchInput } from "@/components/ui/search-input"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Permissions } from "@/constants/permissions"
import {
  useCancelStorageAction,
  useCleanUpOperationFiles,
  useCleanUpStorage,
  useGrowStorageBucket,
  useOperationFilesCleanupPreview,
  useOperationFilesRetention,
  useReclaimStorage,
  useRefreshWhenEnded,
  useStorageActions,
  useStorageCleanupPreview,
  useStorageConsumers,
  useStorageRetention,
  useStorageStatus,
} from "@/graphql/hooks/storage"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { useDebounced } from "@/hooks/use-debounced"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { formatBytes } from "@/lib/format-bytes"
import { cn } from "@/lib/utils"
import { useAuthStore } from "@/stores/auth"

const TABS = ["overview", "consumers", "retention", "activity"] as const
type Tab = (typeof TABS)[number]

/** What the confirm dialog asks for: a reclaim, a volume for a bucket, or a cleanup (of one operation's, or every one's). */
type Confirm =
  | { kind: "reclaim" }
  | { kind: "grow"; bucket: string }
  | { kind: "cleanup"; target: RetentionTarget; days: number; operation: CleanupOperation | null; count: number; bytes: number }

/**
 * The admins' Storage page (core: storage.graphql): the object store core
 * keeps its files in, as core read it at most a minute ago. Four tabs: the
 * overview (the store's warnings; SeaweedFS and its disks on the left, each
 * bucket with what core keeps there on the right), what core keeps by
 * operation, the retention cleanups of recordings (the policy, and a cleanup
 * now, previewed by operation), and the maintenance run (Reclaim space, Add
 * a volume, cleanups).
 */
export function StoragePage() {
  usePageMetadata({ title: "Storage", icon: { kind: "lucide", component: HardDriveIcon } })
  const canManage = useAuthStore((s) => s.hasPermission)(Permissions.STORAGE_MANAGE)
  const actionsQ = useStorageActions()
  const actions = useConnectionNodes(actionsQ.data, (p) => p.storageActions)
  const running = actions.some((a) => a.status === "running")
  const runningReclaim = actions.find((a) => a.action === "reclaim" && a.status === "running")
  const reclaiming = runningReclaim !== undefined
  const cleaning = actions.some((a) => a.action === "cleanup" && a.status === "running")
  useRefreshWhenEnded(running)
  const statusQ = useStorageStatus(running)
  const status = statusQ.data?.storageStatus
  const reclaim = useReclaimStorage()
  const grow = useGrowStorageBucket()
  const cleanUp = useCleanUpStorage()
  const cleanUpOpFiles = useCleanUpOperationFiles()
  const cancel = useCancelStorageAction()
  const [confirm, setConfirm] = useState<Confirm | null>(null)
  // The action whose details are open.
  const [details, setDetails] = useState<string | null>(null)
  const [editing, setEditing] = useState(false)
  const [searchParams, setSearchParams] = useSearchParams()
  const tabParam = searchParams.get("tab")
  const tab: Tab = (TABS as readonly string[]).includes(tabParam ?? "") ? (tabParam as Tab) : "overview"
  const setTab = (next: Tab) => {
    setSearchParams(
      (prev) => {
        const p = new URLSearchParams(prev)
        if (next === "overview") p.delete("tab")
        else p.set("tab", next)
        if (next !== "retention") p.delete("target")
        return p
      },
      { replace: true },
    )
  }
  const [picked, setPicked] = useState<string | null>(null)
  const [search, setSearch] = useState("")
  const coreBuckets = status?.buckets.filter((b) => b.purposes.length > 0) ?? []
  const bucket = picked ?? defaultBucket(coreBuckets)
  const q = search.trim()
  const consumersQ = useStorageConsumers(bucket, q)
  const consumers = useConnectionNodes(consumersQ.data, (p) => p.storageConsumers)
  const maintains = canManage && !!status?.seaweedfs.reachable
  const held = tab === "consumers" || tab === "activity"

  // The retention tab: Recordings or Operation files policy, and what a cleanup
  // at the age typed would take now (read once the typing stops).
  const retentionTarget: RetentionTarget = searchParams.get("target") === "operation_files" ? "operation_files" : "recordings"
  const setRetentionTarget = (next: RetentionTarget) => {
    setSearchParams(
      (prev) => {
        const p = new URLSearchParams(prev)
        if (next === "recordings") p.delete("target")
        else p.set("target", next)
        return p
      },
      { replace: true },
    )
  }
  const retentionQ = useStorageRetention(cleaning)
  const opFilesRetentionQ = useOperationFilesRetention()
  const retention = retentionQ.data?.storageRetention
  const opFilesRetention = opFilesRetentionQ.data?.operationFilesRetention
  const [recDays, setRecDays] = useState(String(DEFAULT_RETENTION_DAYS))
  const [opFilesDays, setOpFilesDays] = useState(String(DEFAULT_OPERATION_FILES_RETENTION_DAYS))
  const days = retentionTarget === "operation_files" ? opFilesDays : recDays
  const setDays = retentionTarget === "operation_files" ? setOpFilesDays : setRecDays
  const age = parseDays(days)
  const shownAge = useDebounced(age, 400)
  const previewQ = useStorageCleanupPreview(tab === "retention" && retentionTarget === "recordings" && canManage ? shownAge : null, cleaning)
  const opFilesPreviewQ = useOperationFilesCleanupPreview(
    tab === "retention" && retentionTarget === "operation_files" && canManage ? shownAge : null,
  )
  const activeRetentionQ = retentionTarget === "operation_files" ? opFilesRetentionQ : retentionQ
  const activeRetention = retentionTarget === "operation_files" ? opFilesRetention : retention
  const activePreviewQ = retentionTarget === "operation_files" ? opFilesPreviewQ : previewQ
  const previewOps: CleanupOperation[] =
    retentionTarget === "operation_files"
      ? (opFilesPreviewQ.data?.pages.flatMap((p) =>
          p.operationFilesCleanupPreview.operations.edges.map((e) => ({
            operationId: e.node.operationId,
            operationName: e.node.operationName,
            count: e.node.groups,
            bytes: e.node.bytes,
          })),
        ) ?? [])
      : (previewQ.data?.pages.flatMap((p) =>
          p.storageCleanupPreview.operations.edges.map((e) => ({
            operationId: e.node.operationId,
            operationName: e.node.operationName,
            count: e.node.recordings,
            bytes: e.node.bytes,
          })),
        ) ?? [])
  const recPreview = previewQ.data?.pages[0]?.storageCleanupPreview
  const opFilesPreview = opFilesPreviewQ.data?.pages[0]?.operationFilesCleanupPreview
  const totals =
    retentionTarget === "operation_files"
      ? opFilesPreview && shownAge === age && opFilesPreview.olderThanDays === age
        ? { count: opFilesPreview.groups, bytes: opFilesPreview.bytes, operations: opFilesPreview.operations.totalCount }
        : null
      : recPreview && shownAge === age && recPreview.olderThanDays === age
        ? { count: recPreview.recordings, bytes: recPreview.bytes, operations: recPreview.operations.totalCount }
        : null

  const runReclaim = () =>
    void reclaim.mutateAsync().then(
      (data) => {
        toast.success("Reclaiming space volume by volume, in the background: its details show each one as it goes.")
        setTab("activity")
        setDetails(data.reclaimStorage.id)
      },
      (err: unknown) => toast.error(errorMessage(err, "Could not reclaim space")),
    )
  const runCancel = (a: { id: string; action: string }) =>
    void cancel.mutateAsync(a.id).then(
      () =>
        toast.success(
          a.action === "reclaim" ? "Stopping: the reclaim stops before its next volume" : "Stopping: the cleanup stops before its next recording",
        ),
      (err: unknown) => toast.error(errorMessage(err, "Could not stop it")),
    )
  const runCleanup = (c: Extract<Confirm, { kind: "cleanup" }>) => {
    if (c.target === "operation_files") {
      void cleanUpOpFiles.mutateAsync({ olderThanDays: c.days, operationId: c.operation?.operationId ?? null }).then(
        (data) => {
          const res = data.cleanUpOperationFiles
          toast.success(`Cleaned up ${groupsText(res.groups)} (${formatBytes(res.bytes)}).`)
        },
        (err: unknown) => toast.error(errorMessage(err, "Could not clean up operation files")),
      )
      return
    }
    void cleanUp.mutateAsync({ olderThanDays: c.days, operationId: c.operation?.operationId ?? null }).then(
      (data) => {
        toast.success("Cleaning up recordings in the background: its details show what it takes as it goes.")
        setTab("activity")
        setDetails(data.cleanUpStorage.id)
      },
      (err: unknown) => toast.error(errorMessage(err, "Could not start the cleanup")),
    )
  }
  const runGrow = (name: string) =>
    void grow.mutateAsync(name).then(
      (data) => {
        const a = data.growStorageBucket
        if (a.status === "succeeded") toast.success(`Added a volume to ${bucketName(name)}`)
        else toast.error(`Could not add a volume to ${bucketName(name)}: ${a.error ?? "it failed"}`)
      },
      (err: unknown) => toast.error(errorMessage(err, `Could not add a volume to ${bucketName(name)}`)),
    )

  return (
    // The lists' tabs hold the page to the viewport (min-h-0), their tables
    // filling what is left below the tab row; the overview's and the
    // retention's cards keep their height, and the page scrolls (the
    // retention's table has a height of its own).
    <div className={cn("flex flex-1 flex-col gap-2 p-2", held && "min-h-0")}>
      <Tabs value={tab} onValueChange={(v) => setTab(v as Tab)} className={cn("flex flex-col gap-2", held && "min-h-0 flex-1")}>
        <div className="flex flex-wrap items-center gap-2">
          <TabsList>
            <TabsTrigger value="overview">
              <HardDriveIcon className="size-3.5" />
              Overview
            </TabsTrigger>
            <TabsTrigger value="consumers">What core keeps</TabsTrigger>
            <TabsTrigger value="retention">Retention</TabsTrigger>
            <TabsTrigger value="activity">
              Activity
              {actionsQ.data && (
                <span className="text-muted-foreground tabular-nums">{actionsQ.data.pages[0]?.storageActions.totalCount}</span>
              )}
            </TabsTrigger>
          </TabsList>
          {tab === "consumers" && coreBuckets.length > 0 && (
            <>
              <Select value={bucket ?? ""} onValueChange={(v) => setPicked(String(v))}>
                <SelectTrigger className="w-64" aria-label="Bucket">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {coreBuckets.map((b) => (
                    <SelectItem key={b.name} value={b.name}>
                      {b.purposes.map(purposeLabel).join(", ")} · {formatBytes(b.objectBytes)}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              <SearchInput value={search} onValueChange={setSearch} placeholder="Search the operation, the kind..." />
            </>
          )}
        </div>

        <TabsContent value="overview" className="flex flex-none flex-col gap-4">
          {statusQ.error ? (
            <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{statusQ.error.message}</div>
          ) : !status ? (
            <div className="flex flex-col gap-3">
              <Skeleton className="h-10 w-full" />
              <Skeleton className="h-48 w-full" />
            </div>
          ) : (
            <>
              <StorageWarnings warnings={status.warnings.filter((w) => w.bucket === null)} />
              {/* SeaweedFS and its disks on the left, the buckets on the right:
                  two of them side by side where the screen is wide. */}
              <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
                <div className="flex min-w-0 flex-col gap-4">
                  <SeaweedFSCard
                    status={status}
                    actions={
                      maintains && (
                        <Button
                          variant="ghost"
                          size="xs"
                          onClick={() => (runningReclaim ? setDetails(runningReclaim.id) : setConfirm({ kind: "reclaim" }))}
                          disabled={reclaim.isPending}
                          title={
                            runningReclaim
                              ? "See how the reclaim goes, volume by volume, or stop it"
                              : "Free the space deleted files still hold on disk, in every bucket"
                          }
                        >
                          {reclaiming ? <LoaderIcon className="animate-spin" /> : <SparklesIcon />}
                          {reclaiming ? "Reclaiming" : "Reclaim space"}
                        </Button>
                      )
                    }
                  />
                  {status.disks.map((d) => (
                    <DiskCard key={`${d.node}:${d.dir ?? ""}`} disk={d} store={storeBytes(status.buckets)} />
                  ))}
                  <BucketDistributionCard buckets={status.buckets} />
                </div>
                <div className="grid min-w-0 items-start gap-4 2xl:grid-cols-2">
                  {status.buckets.map((b) => (
                    <BucketCard
                      key={b.name}
                      bucket={b}
                      warnings={bucketWarnings(status.warnings, b.name)}
                      onGrow={maintains && b.name !== "" ? () => setConfirm({ kind: "grow", bucket: b.name }) : undefined}
                      growing={grow.isPending}
                    />
                  ))}
                </div>
              </div>
            </>
          )}
        </TabsContent>
        <TabsContent value="consumers" className="flex min-h-0 flex-col">
          <ConsumersTable
            consumers={consumers}
            isLoading={consumersQ.isLoading || statusQ.isLoading}
            isFetchingNextPage={consumersQ.isFetchingNextPage}
            hasNextPage={consumersQ.hasNextPage}
            fetchNextPage={() => void consumersQ.fetchNextPage()}
            emptyState={<ConsumersEmpty searching={q !== ""} />}
          />
        </TabsContent>
        <TabsContent value="retention" className="flex flex-none flex-col gap-4">
          <div className="inline-flex w-fit items-center gap-1 rounded-lg border bg-muted/40 p-1">
            <button
              type="button"
              onClick={() => setRetentionTarget("recordings")}
              className={cn(
                "flex items-center gap-2 rounded-md px-3 py-1 text-xs font-medium transition-colors",
                retentionTarget === "recordings" ? "bg-background text-foreground shadow-xs" : "text-muted-foreground hover:text-foreground",
              )}
            >
              <span>Recordings</span>
              {retention && (
                <span className="text-[11px] text-muted-foreground tabular-nums">
                  {retention.enabled ? `${retention.olderThanDays}d` : "off"}
                </span>
              )}
            </button>
            <button
              type="button"
              onClick={() => setRetentionTarget("operation_files")}
              className={cn(
                "flex items-center gap-2 rounded-md px-3 py-1 text-xs font-medium transition-colors",
                retentionTarget === "operation_files"
                  ? "bg-background text-foreground shadow-xs"
                  : "text-muted-foreground hover:text-foreground",
              )}
            >
              <span>Operation files</span>
              {opFilesRetention && (
                <span className="text-[11px] text-muted-foreground tabular-nums">
                  {opFilesRetention.enabled ? `${opFilesRetention.olderThanDays}d` : "off"}
                </span>
              )}
            </button>
          </div>
          {activeRetentionQ.error ? (
            <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{activeRetentionQ.error.message}</div>
          ) : !activeRetention ? (
            <Skeleton className="h-48 w-full" />
          ) : (
            <div className="grid items-start gap-4 lg:grid-cols-2">
              <RetentionCard
                retention={activeRetention}
                target={retentionTarget}
                onEdit={canManage ? () => setEditing(true) : undefined}
              />
              {canManage && (
                <CleanupCard
                  days={days}
                  onDays={setDays}
                  ageError={age === null ? `A whole number of days, 1 to ${MAX_RETENTION_DAYS.toLocaleString("en-US")}` : null}
                  totals={activePreviewQ.error ? null : totals}
                  busy={retentionTarget === "recordings" ? cleaning : cleanUpOpFiles.isPending}
                  target={retentionTarget}
                  onCleanUp={
                    age !== null && totals && totals.count > 0
                      ? () => setConfirm({ kind: "cleanup", target: retentionTarget, days: age, operation: null, count: totals.count, bytes: totals.bytes })
                      : undefined
                  }
                />
              )}
            </div>
          )}
          {canManage &&
            (activePreviewQ.error ? (
              <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{activePreviewQ.error.message}</div>
            ) : (
              <div className="flex h-[28rem] flex-none flex-col">
                <CleanupTable
                  operations={age === null || shownAge !== age ? [] : previewOps}
                  isLoading={activePreviewQ.isLoading || (age !== null && shownAge !== age)}
                  isFetchingNextPage={activePreviewQ.isFetchingNextPage}
                  hasNextPage={activePreviewQ.hasNextPage}
                  fetchNextPage={() => void activePreviewQ.fetchNextPage()}
                  busy={retentionTarget === "recordings" ? cleaning : cleanUpOpFiles.isPending}
                  target={retentionTarget}
                  onCleanUp={
                    age !== null && totals
                      ? (o) => setConfirm({ kind: "cleanup", target: retentionTarget, days: age, operation: o, count: o.count, bytes: o.bytes })
                      : undefined
                  }
                />
              </div>
            ))}
        </TabsContent>
        <TabsContent value="activity" className="flex min-h-0 flex-col">
          <ActionsTable
            actions={actions}
            isLoading={actionsQ.isLoading}
            isFetchingNextPage={actionsQ.isFetchingNextPage}
            hasNextPage={actionsQ.hasNextPage}
            fetchNextPage={() => void actionsQ.fetchNextPage()}
            onOpen={(a) => setDetails(a.id)}
            onCancel={canManage ? runCancel : undefined}
          />
        </TabsContent>
      </Tabs>

      <Dialog open={confirm !== null} onOpenChange={(open) => !open && setConfirm(null)}>
        <DialogContent>
          {confirm?.kind === "reclaim" ? (
            <DialogHeader>
              <DialogTitle>Reclaim space</DialogTitle>
              <DialogDescription>
                Core compacts, one at a time and the most deleted first, every volume of every bucket whose deleted files hold a tenth
                of it or more: their space comes back to the disk. SeaweedFS&apos;s own vacuum waits meanwhile. It runs in the
                background for as long as it takes; its details show each volume as it goes, and Stop ends it before the next. A volume
                answers slower while it is compacted. SeaweedFS also compacts on its own, past 30%.
              </DialogDescription>
            </DialogHeader>
          ) : confirm?.kind === "grow" ? (
            <DialogHeader>
              <DialogTitle>Add a volume to {bucketName(confirm.bucket)}</DialogTitle>
              <DialogDescription>
                SeaweedFS adds a writable volume to the bucket: it takes one of the {status?.seaweedfs.freeSlots ?? 0} free volume
                slots. It gives a bucket with no writable volume one again, or room before much is written to it.
              </DialogDescription>
            </DialogHeader>
          ) : confirm?.kind === "cleanup" ? (
            <DialogHeader>
              <DialogTitle>
                {confirm.target === "operation_files"
                  ? confirm.operation
                    ? `Clean up ${confirm.operation.operationName ?? "an operation gone"}'s operation files`
                    : "Clean up every operation's idle operation files"
                  : confirm.operation
                    ? `Clean up ${confirm.operation.operationName ?? "an operation gone"}'s recordings`
                    : "Clean up every operation's recordings"}
              </DialogTitle>
              <DialogDescription>
                {confirm.target === "operation_files" ? (
                  <>
                    Core deletes non-Keep operation file groups whose distribution strategies have all expired or turned off for at least{" "}
                    {daysText(confirm.days)}
                    {confirm.operation ? ` in ${confirm.operation.operationName ?? "this operation"}` : ", in every operation"}:{" "}
                    {groupsText(confirm.count)}, {formatBytes(confirm.bytes)} now. Reclaim space then gives the disk the bytes back.
                  </>
                ) : (
                  <>
                    Core deletes the files of the recordings that ended at least {daysText(confirm.days)} ago
                    {confirm.operation ? ` in ${confirm.operation.operationName ?? "this operation"}` : ", in every operation"}:{" "}
                    {recordingsText(confirm.count)}, {formatBytes(confirm.bytes)} now. Their records stay, marked cleaned up, and nothing
                    is kept elsewhere; those of tasks marked important are kept. It runs in the background: Reclaim space then gives the disk
                    the bytes back.
                  </>
                )}
              </DialogDescription>
            </DialogHeader>
          ) : null}
          <DialogFooter>
            <Button variant="outline" onClick={() => setConfirm(null)}>
              Cancel
            </Button>
            <Button
              variant={confirm?.kind === "cleanup" ? "destructive" : "default"}
              onClick={() => {
                if (confirm?.kind === "reclaim") runReclaim()
                if (confirm?.kind === "grow") runGrow(confirm.bucket)
                if (confirm?.kind === "cleanup") runCleanup(confirm)
                setConfirm(null)
              }}
            >
              {confirm?.kind === "grow" ? "Add a volume" : confirm?.kind === "cleanup" ? "Clean up" : "Reclaim space"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      {activeRetention && (
        <RetentionDialog retention={activeRetention} target={retentionTarget} open={editing} onOpenChange={setEditing} />
      )}
      <StorageActionDialog id={details} onOpenChange={(open) => !open && setDetails(null)} canManage={canManage} />
    </div>
  )
}
