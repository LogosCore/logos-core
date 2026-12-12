import { useState, type ReactNode } from "react"
import { Link, Outlet, useNavigate, useParams } from "react-router"
import { toast } from "sonner"
import { ArrowLeftIcon, PencilIcon, PinIcon, PinOffIcon, Trash2Icon, TruckIcon, UploadIcon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { SearchInput } from "@/components/ui/search-input"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { GettingStartedPanel } from "@/components/onboarding/getting-started-panel"
import { readDropped, type Dropped } from "@/components/files/dropped-files"
import { DeleteFileDialog, MoveFileDialog, RenameFileDialog, type FileInGroup } from "@/components/files/file-edit-dialogs"
import { useFilesSection } from "@/components/files/files-section"
import { FilesSectionProvider } from "@/components/files/files-section-provider"
import { GroupFiles } from "@/components/files/group-files"
import { DistributionRecords } from "@/components/files/distribution-records"
import { DeleteGroupDialog, NewGroupDialog, RenameGroupDialog, type NewGroupUpload } from "@/components/files/group-edit-dialogs"
import { GroupIcon, GroupsTable } from "@/components/files/groups-table"
import { GroupRetentionBadge } from "@/components/files/group-retention-badge"
import { UploadPanel } from "@/components/files/upload-panel"
import type { UploadTarget } from "@/components/files/upload-queue"
import { useFileDrop } from "@/components/files/use-file-drop"
import { errorMessage } from "@/components/modules/management/api-errors"
import type { OperationFileFieldsFragment, OperationFileGroupFieldsFragment } from "@/graphql/gql/graphql"
import {
  useInfiniteOperationFileGroups,
  useInfiniteOperationFiles,
  useOperationFileGroup,
  useSetOperationFileGroupKeep,
} from "@/graphql/hooks/operation-files"
import { useConnectionNodes } from "@/hooks/use-connection-nodes"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { useScopedOperation } from "@/hooks/use-scoped-operation"
import { formatBytes } from "@/lib/format-bytes"
import { SplitPane } from "@/components/ui/split-pane"
import { DEFAULT_GROUP_SPLIT, useFilesLayout } from "@/stores/files-layout"

type Group = OperationFileGroupFieldsFragment

const into = (g: Pick<Group, "id" | "name">): UploadTarget => ({ kind: "group", groupId: g.id, name: g.name })

/** Reads what was dropped and hands its files on; a drop that holds none says so. */
function onDropped(dropped: Dropped, take: (files: File[]) => void) {
  readDropped(dropped.items)
    .then((files) => {
      if (files.length === 0) toast.info("Nothing to upload: no files in what was dropped")
      else take(files)
    })
    .catch((err: unknown) => toast.error(errorMessage(err, "Could not read what was dropped")))
}

/**
 * The Distributions section of the scoped operation (/distributions,
 * /distributions/<group>): the files its operators keep, in groups, one
 * level, and how they hand them out. Its pages share the uploads, so they
 * go on from the list to a group's page and back (FilesSectionProvider).
 */
export function FilesLayout() {
  const scopedOperation = useScopedOperation()
  if (!scopedOperation) return <GettingStartedPanel />
  // Another operation is another section: its uploads stop with it.
  return (
    <FilesSectionProvider key={scopedOperation.id} operationId={scopedOperation.id} operationName={scopedOperation.name}>
      <Outlet />
    </FilesSectionProvider>
  )
}

/**
 * The operation's groups (/distributions): a group holds files, and is made by an
 * upload, which names it. Uploaded from the operators' computers (Upload, or
 * dropped anywhere on the page, folders too), kept as they came until
 * someone deletes them, their group or the operation. A group opens on a
 * page of its own. Viewers open and download; operators also upload,
 * rename, move and delete. Live: a teammate's upload or delete shows at
 * once.
 */
export function FilesPage() {
  const { operationId, operationName, canWrite, uploads, pick } = useFilesSection()
  const navigate = useNavigate()
  usePageMetadata({ title: `Distributions · ${operationName}`, icon: { kind: "lucide", component: TruckIcon } })

  // The server searches (the operationFileGroups query): groups by their
  // names and their files'.
  const [search, setSearch] = useState("")
  const showEphemeral = useFilesLayout((s) => s.showEphemeral)
  const setShowEphemeral = useFilesLayout((s) => s.setShowEphemeral)
  const trimmed = search.trim()
  const { data, isLoading, isFetchingNextPage, hasNextPage, fetchNextPage, error } = useInfiniteOperationFileGroups({
    operationId,
    search: trimmed || null,
    includeEphemeral: showEphemeral,
  })
  const groups = useConnectionNodes(data, (p) => p.operationFileGroups)
  const maxSize = data?.pages[0]?.operationFileGroups.maxSize ?? null

  const [naming, setNaming] = useState<NewGroupUpload | null>(null)
  const [renamingGroup, setRenamingGroup] = useState<Group | null>(null)
  const [deletingGroup, setDeletingGroup] = useState<Group | null>(null)
  const setKeep = useSetOperationFileGroupKeep()
  // Dropped on the list: into a new group, named first.
  const drop = useFileDrop(canWrite, (dropped) => onDropped(dropped, (files) => setNaming({ files, name: dropped.name || files[0].name })))

  return (
    <div className="relative flex flex-1 flex-col gap-2 p-2" {...drop.handlers}>
      {/* Toolbar, as on the other pages: search on the left, actions right. */}
      <div className="flex flex-wrap items-center gap-3">
        <SearchInput value={search} onValueChange={setSearch} placeholder="Search groups and files..." />
        <label
          className="flex cursor-pointer items-center gap-2 px-1 text-sm text-muted-foreground select-none hover:text-foreground"
          title="Include ephemeral factory-uploaded groups"
        >
          <Switch size="sm" checked={showEphemeral} onCheckedChange={setShowEphemeral} />
          <span>Include ephemeral</span>
        </label>
        {canWrite && (
          <div className="ml-auto">
            <Button
              onClick={() => pick((files) => setNaming({ files, name: files[0].name }))}
              title={maxSize !== null ? `Into a new group; files of up to ${formatBytes(maxSize)} each. Or drop them anywhere on the page` : undefined}
            >
              <UploadIcon />
              Upload
            </Button>
          </div>
        )}
      </div>
      <UploadPanel items={uploads.items} onCancel={uploads.cancel} onRetry={uploads.retry} />
      {error ? (
        <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{error.message}</div>
      ) : (
        <GroupsTable
          groups={groups}
          isLoading={isLoading}
          isFetchingNextPage={isFetchingNextPage}
          hasNextPage={hasNextPage}
          fetchNextPage={fetchNextPage}
          canWrite={canWrite}
          onOpen={(g) => navigate(`/distributions/${g.id}`)}
          onUpload={(g) => pick((files) => uploads.add(files, into(g), maxSize))}
          onRename={setRenamingGroup}
          onToggleKeep={(g) =>
            setKeep.mutate(
              { id: g.id, keep: !g.keep },
              {
                onSuccess: () => toast.success(g.keep ? "Auto-delete allowed for group" : "Group pinned (exempt from auto-delete)"),
                onError: (err) => toast.error(errorMessage(err, "Failed to update group retention")),
              },
            )
          }
          onDelete={setDeletingGroup}
          emptyState={
            trimmed === "" ? (
              <>
                <TruckIcon className="size-8 opacity-50" />
                <p className="text-sm">No files in this operation yet.</p>
                <p className="max-w-md text-center text-xs">
                  {canWrite
                    ? "Keep the operation's files here, in groups, for the whole team: tools, payloads, loot, reports. Upload them, or drop them anywhere on this page, folders too."
                    : "The operation's operators keep its files here; you can open and download them."}
                </p>
              </>
            ) : (
              <p className="text-sm">No group or file matches the search.</p>
            )
          }
        />
      )}

      {drop.over && (
        <DropOverlay maxSize={maxSize}>
          Drop to upload to <span className="font-medium">{operationName}</span>, into a new group
        </DropOverlay>
      )}

      <NewGroupDialog upload={naming} onClose={() => setNaming(null)} onUpload={(files, name) => uploads.add(files, uploads.newGroup(name), maxSize)} />
      <RenameGroupDialog group={renamingGroup} onClose={() => setRenamingGroup(null)} />
      <DeleteGroupDialog group={deletingGroup} onClose={() => setDeletingGroup(null)} />
    </div>
  )
}

/**
 * A group's page (/files/<group>): its files beside the one picked (?file=),
 * and what operators do to them: upload more into it (or drop them on the
 * page), rename it, delete it; rename, move and delete its files. A delete
 * of its own that takes the group (it, or its last file) goes back to the
 * list; a move of its last file follows the file. A group gone some other
 * way (a teammate's delete) says so.
 */
export function FileGroupPage() {
  const { groupId = "" } = useParams()
  // Another group is another page: its search and dialogs start over.
  return <GroupPage key={groupId} groupId={groupId} />
}

function GroupPage({ groupId }: { groupId: string }) {
  const { operationId, operationName, canWrite, uploads, pick } = useFilesSection()
  const navigate = useNavigate()
  const groupQuery = useOperationFileGroup(groupId)
  const fetched = groupQuery.data?.operationFileGroup ?? null
  // Another operation's (its link opened while another is scoped): not here.
  const group = fetched && fetched.operationId === operationId ? fetched : null
  usePageMetadata({
    title: group ? `${group.name} · Distributions · ${operationName}` : `Distributions · ${operationName}`,
    icon: { kind: "lucide", component: TruckIcon },
  })

  const groupSplit = useFilesLayout((s) => s.groupSplit)
  const setGroupSplit = useFilesLayout((s) => s.setGroupSplit)
  const filesQuery = useInfiniteOperationFiles({ groupId: group ? group.id : "", search: null })
  const files = useConnectionNodes(filesQuery.data, (p) => p.operationFiles)
  const maxSize = filesQuery.data?.pages[0]?.operationFiles.maxSize ?? null

  const [renamingGroup, setRenamingGroup] = useState<Group | null>(null)
  const [deletingGroup, setDeletingGroup] = useState<Group | null>(null)
  const setKeep = useSetOperationFileGroupKeep()
  const [renamingFile, setRenamingFile] = useState<OperationFileFieldsFragment | null>(null)
  const [movingFile, setMovingFile] = useState<FileInGroup | null>(null)
  const [deletingFile, setDeletingFile] = useState<FileInGroup | null>(null)
  // Dropped on the page: into the group.
  const drop = useFileDrop(canWrite && group !== null, (dropped) => {
    if (group) onDropped(dropped, (files) => uploads.add(files, into(group), maxSize))
  })
  const back = (
    <Link to="/distributions" className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
      <ArrowLeftIcon className="size-4" />
      Distributions
    </Link>
  )

  if (!group) {
    return (
      <div className="flex flex-1 flex-col gap-4 p-4">
        <header className="flex items-center gap-3">{back}</header>
        {groupQuery.isLoading ? (
          <Skeleton className="h-8 w-64" />
        ) : groupQuery.error ? (
          <div className="rounded-md bg-destructive/15 p-3 text-sm text-destructive">{groupQuery.error.message}</div>
        ) : (
          <div className="flex flex-col items-center gap-2 py-16 text-center text-muted-foreground">
            <TruckIcon className="size-8 opacity-50" />
            <p className="text-sm">{fetched ? `This group is not in ${operationName}.` : "This group is gone: deleted, or its last file deleted or moved."}</p>
            <Link to="/distributions" className="text-sm text-foreground underline-offset-4 hover:underline">
              Back to Distributions
            </Link>
          </div>
        )}
      </div>
    )
  }

  const inGroup = (file: OperationFileFieldsFragment): FileInGroup => ({ file, group })
  return (
    <div className="relative flex min-h-0 flex-1 flex-col gap-2 p-2" {...drop.handlers}>
      {/* Back link, the group and what it holds share one line; its actions
          end it. It wraps on narrow screens. */}
      <header className="flex flex-wrap items-center gap-x-3 gap-y-2 px-1 py-0.5">
        {back}
        <span className="h-5 w-px bg-border" aria-hidden />
        <div className="flex min-w-0 items-baseline gap-2">
          <GroupIcon group={group} className="size-5 shrink-0 self-center text-muted-foreground" />
          <h1 className="min-w-0 truncate text-lg font-semibold" title={group.name}>
            {group.name}
          </h1>
          <span className="shrink-0 text-sm text-muted-foreground tabular-nums">
            {group.files.toLocaleString("en-US")} file{group.files === 1 ? "" : "s"} · {formatBytes(group.size)}
          </span>
          <GroupRetentionBadge group={group} />
        </div>
        {canWrite && (
          <div className="ml-auto flex items-center gap-2">
            <Button
              onClick={() => pick((picked) => uploads.add(picked, into(group), maxSize))}
              title={maxSize !== null ? `Files of up to ${formatBytes(maxSize)} each; or drop them anywhere on the page` : undefined}
            >
              <UploadIcon />
              Upload
            </Button>
            <Button
              variant={group.keep ? "secondary" : "outline"}
              disabled={setKeep.isPending}
              onClick={() =>
                setKeep.mutate(
                  { id: group.id, keep: !group.keep },
                  {
                    onSuccess: () => toast.success(group.keep ? "Auto-delete allowed for group" : "Group pinned (exempt from auto-delete)"),
                    onError: (err) => toast.error(errorMessage(err, "Failed to update group retention")),
                  },
                )
              }
              title={group.keep ? "Allow idle auto-delete" : "Exempt this group from automatic idle-strategy cleanup"}
            >
              {group.keep ? <PinOffIcon /> : <PinIcon />}
              {group.keep ? "Unkeep" : "Keep"}
            </Button>
            <Button variant="outline" onClick={() => setRenamingGroup(group)}>
              <PencilIcon />
              Rename…
            </Button>
            <Button variant="outline" className="text-destructive" onClick={() => setDeletingGroup(group)}>
              <Trash2Icon />
              Delete…
            </Button>
          </div>
        )}
      </header>
      <UploadPanel items={uploads.items} onCancel={uploads.cancel} onRetry={uploads.retry} />
      {/* The files (the group's strategies beside them) above, every
          fetch of their strategies below, a divider between them the user
          drags: kept in this browser (stores/files-layout.ts). */}
      <SplitPane
        label="Resize the files and the distributions under them"
        split={groupSplit ?? DEFAULT_GROUP_SPLIT}
        defaultSplit={DEFAULT_GROUP_SPLIT}
        min={0.15}
        max={0.85}
        onChange={setGroupSplit}
        first={
          <GroupFiles
            groupId={group.id}
            files={files}
            isLoading={filesQuery.isLoading}
            isFetchingNextPage={filesQuery.isFetchingNextPage}
            hasNextPage={filesQuery.hasNextPage}
            fetchNextPage={() => void filesQuery.fetchNextPage()}
            error={filesQuery.error}
            canWrite={canWrite}
            onRenameFile={setRenamingFile}
            onMoveFile={(file) => setMovingFile(inGroup(file))}
            onDeleteFile={(file) => setDeletingFile(inGroup(file))}
          />
        }
        second={<DistributionRecords key={group.id} groupId={group.id} />}
      />

      {drop.over && (
        <DropOverlay maxSize={maxSize}>
          Drop to upload into <span className="font-medium">{group.name}</span>
        </DropOverlay>
      )}

      <RenameGroupDialog group={renamingGroup} onClose={() => setRenamingGroup(null)} />
      <DeleteGroupDialog group={deletingGroup} onClose={() => setDeletingGroup(null)} onDeleted={() => navigate("/distributions", { replace: true })} />
      <RenameFileDialog file={renamingFile} onClose={() => setRenamingFile(null)} />
      <MoveFileDialog
        target={movingFile}
        operationId={operationId}
        onClose={() => setMovingFile(null)}
        onMoved={(to, groupGone) => {
          if (groupGone) navigate(`/distributions/${to.id}`, { replace: true })
        }}
      />
      <DeleteFileDialog
        target={deletingFile}
        onClose={() => setDeletingFile(null)}
        onDeleted={(groupGone) => {
          if (groupGone) navigate("/distributions", { replace: true })
        }}
      />
    </div>
  )
}

/** Where files dragged over a page would go. */
function DropOverlay({ maxSize, children }: { maxSize: number | null; children: ReactNode }) {
  return (
    <div className="pointer-events-none absolute inset-2 z-10 flex flex-col items-center justify-center gap-2 rounded-lg border-2 border-dashed border-primary bg-background/85 text-sm">
      <UploadIcon className="size-8 opacity-60" />
      <span>{children}</span>
      {maxSize !== null && <span className="text-xs text-muted-foreground">Files of up to {formatBytes(maxSize)} each</span>}
    </div>
  )
}
