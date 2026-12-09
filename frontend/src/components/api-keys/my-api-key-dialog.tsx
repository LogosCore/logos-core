import { useState } from "react"
import { toast } from "sonner"
import { KeyIcon, RefreshCwIcon, Trash2Icon } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { DatePicker } from "@/components/ui/date-picker"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { Label } from "@/components/ui/label"
import { Skeleton } from "@/components/ui/skeleton"
import { Switch } from "@/components/ui/switch"
import { ConfirmDialog } from "@/components/keys/confirm-dialog"
import { FreshTokenBanner } from "@/components/keys/fresh-token-banner"
import { useAPIKeyStore } from "@/stores/api-keys"
import {
  useCreateMyAPIKey,
  useDeleteMyAPIKey,
  useMyAPIKey,
  useRegenerateMyAPIKey,
  useSetMyAPIKeyEnabled,
} from "@/graphql/hooks/api-keys"

export function MyAPIKeyDialog() {
  const apiKeysDialogOpen = useAPIKeyStore((s) => s.apiKeysDialogOpen)
  const closeAPIKeysDialog = useAPIKeyStore((s) => s.closeAPIKeysDialog)

  return (
    <Dialog
      open={apiKeysDialogOpen}
      onOpenChange={(open) => {
        if (!open) closeAPIKeysDialog()
      }}
    >
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>API Key</DialogTitle>
          <DialogDescription>
            Use an API key to call the API from scripts. The key inherits your
            roles, so it can do what you can do in your operations — keep it
            secret. It cannot change your password or username, manage keys
            or end sessions.
          </DialogDescription>
        </DialogHeader>
        {apiKeysDialogOpen && <APIKeyDialogBody />}
      </DialogContent>
    </Dialog>
  )
}

function APIKeyDialogBody() {
  const { data, isLoading } = useMyAPIKey()
  const create = useCreateMyAPIKey()
  const regenerate = useRegenerateMyAPIKey()
  const setEnabled = useSetMyAPIKeyEnabled()
  const deleteKey = useDeleteMyAPIKey()
  const freshToken = useAPIKeyStore((s) => s.freshToken)
  const setFreshToken = useAPIKeyStore((s) => s.setFreshToken)

  const [confirmRegen, setConfirmRegen] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)
  // The settings of the next key generated (or regenerated).
  const [readOnly, setReadOnly] = useState(false)
  const [expires, setExpires] = useState("")
  const input = { readOnly, expiresAt: expires ? new Date(`${expires}T23:59:59`).toISOString() : null }

  async function handleCreate() {
    try {
      const res = await create.mutateAsync(input)
      setFreshToken(res.createMyAPIKey.token)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to create API key")
    }
  }

  async function handleRegenerate() {
    try {
      const res = await regenerate.mutateAsync(input)
      setFreshToken(res.regenerateMyAPIKey.token)
      setConfirmRegen(false)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to regenerate API key")
    }
  }

  async function handleToggle(enabled: boolean) {
    try {
      await setEnabled.mutateAsync(enabled)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to update API key")
    }
  }

  async function handleDelete() {
    try {
      await deleteKey.mutateAsync()
      setFreshToken(null)
      setConfirmDelete(false)
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "Failed to delete API key")
    }
  }

  if (isLoading) {
    return (
      <div className="space-y-3">
        <Skeleton className="h-24 w-full" />
        <Skeleton className="h-10 w-32" />
      </div>
    )
  }

  const apiKey = data?.myAPIKey ?? null

  // Empty state: never minted a key. Returns a fragment — children sit
  // directly under DialogContent's grid gap-4 spacing, so no wrapper div.
  if (!apiKey) {
    return (
      <>
        <div className="rounded-md border border-dashed p-6 text-center text-sm text-muted-foreground">
          <KeyIcon className="mx-auto mb-2 size-5" />
          You don&apos;t have an API key yet.
        </div>
        {freshToken ? (
          <FreshTokenBanner token={freshToken} onDismiss={() => setFreshToken(null)} />
        ) : (
          <>
            <KeySettings readOnly={readOnly} onReadOnly={setReadOnly} expires={expires} onExpires={setExpires} />
            <Button onClick={handleCreate} disabled={create.isPending} className="w-full">
              {create.isPending ? "Generating..." : "Generate API key"}
            </Button>
          </>
        )}
        <UsageHint />
      </>
    )
  }

  // Existing-key view. Returns a fragment so DialogFooter's -mx-4 -mb-4
  // escape lands on DialogContent's padding (which is what produces the
  // flush-to-edge gray footer strip). Wrapping these in a non-padded div
  // would leak the negative margins past the dialog bounds.
  return (
    <>
      {freshToken && (
        <FreshTokenBanner token={freshToken} onDismiss={() => setFreshToken(null)} />
      )}

      <div className="rounded-md border p-4 space-y-3">
        <div className="flex items-center justify-between gap-2">
          <div className="space-y-0.5 min-w-0">
            <div className="text-xs text-muted-foreground">Key ID</div>
            <div className="font-mono text-sm truncate">lgs_{apiKey.keyId}_…</div>
          </div>
          <div className="flex gap-1.5">
            {apiKey.readOnly && <Badge variant="outline">Read-only</Badge>}
            {apiKey.enabled ? (
              <Badge variant="default">Enabled</Badge>
            ) : (
              <Badge variant="outline">Disabled</Badge>
            )}
          </div>
        </div>

        <div className="grid grid-cols-2 gap-3 text-xs text-muted-foreground">
          <div>
            <div className="text-muted-foreground/70">Created</div>
            <div className="text-foreground">
              <FormattedDateTimeText date={apiKey.createdAt} />
            </div>
          </div>
          <div>
            <div className="text-muted-foreground/70">Last used</div>
            <div className="text-foreground">
              {apiKey.lastUsedAt ? (
                <FormattedDateTimeText date={apiKey.lastUsedAt} />
              ) : (
                <span className="text-muted-foreground">Never</span>
              )}
            </div>
          </div>
          <div>
            <div className="text-muted-foreground/70">Expires</div>
            <div className="text-foreground">
              {apiKey.expiresAt ? (
                <FormattedDateTimeText date={apiKey.expiresAt} />
              ) : (
                <span className="text-muted-foreground">Never</span>
              )}
            </div>
          </div>
        </div>

        <div className="flex items-center justify-between border-t pt-3">
          <div className="flex items-center gap-2">
            <Switch
              id="key-enabled"
              checked={apiKey.enabled}
              onCheckedChange={handleToggle}
              disabled={setEnabled.isPending}
            />
            <Label htmlFor="key-enabled" className="text-sm">
              {apiKey.enabled ? "Enabled" : "Disabled"}
            </Label>
          </div>
        </div>
      </div>

      <UsageHint />

      <ConfirmDialog
        open={confirmRegen}
        title="Regenerate API key?"
        description="Your existing token will stop working immediately. Any scripts using it will need to be updated with the new token. The new key is as set here."
        confirmLabel={regenerate.isPending ? "Regenerating..." : "Regenerate"}
        onCancel={() => setConfirmRegen(false)}
        onConfirm={handleRegenerate}
        disabled={regenerate.isPending}
        destructive
      >
        <KeySettings readOnly={readOnly} onReadOnly={setReadOnly} expires={expires} onExpires={setExpires} />
      </ConfirmDialog>

      <DialogFooter className="gap-2 sm:gap-2">
        <Button
          variant="outline"
          onClick={() => setConfirmRegen(true)}
          disabled={regenerate.isPending}
        >
          <RefreshCwIcon className="size-4" />
          Regenerate
        </Button>
        <Button
          variant="destructive"
          onClick={() => setConfirmDelete(true)}
          disabled={deleteKey.isPending}
        >
          <Trash2Icon className="size-4" />
          Delete
        </Button>
      </DialogFooter>

      <ConfirmDialog
        open={confirmDelete}
        title="Delete API key?"
        description="Your token will stop working immediately. You can generate a new one anytime."
        confirmLabel={deleteKey.isPending ? "Deleting..." : "Delete"}
        onCancel={() => setConfirmDelete(false)}
        onConfirm={handleDelete}
        disabled={deleteKey.isPending}
        destructive
      />
    </>
  )
}

// The next key's settings: read-only, and the day it stops working.
function KeySettings({
  readOnly,
  onReadOnly,
  expires,
  onExpires,
}: {
  readOnly: boolean
  onReadOnly: (v: boolean) => void
  expires: string
  onExpires: (v: string) => void
}) {
  return (
    <div className="grid grid-cols-2 gap-3 rounded-md border p-3">
      <div className="space-y-1.5">
        <Label htmlFor="key-read-only" className="text-xs text-muted-foreground">
          Read-only
        </Label>
        <div className="flex h-9 items-center">
          <Switch id="key-read-only" checked={readOnly} onCheckedChange={onReadOnly} />
        </div>
      </div>
      <div className="space-y-1.5">
        <Label htmlFor="key-expires" className="text-xs text-muted-foreground">
          Expires after
        </Label>
        <DatePicker id="key-expires" value={expires} onChange={onExpires} min={new Date()} placeholder="Never" />
      </div>
    </div>
  )
}

function UsageHint() {
  return (
    <details className="rounded-md border bg-muted/30 px-3 py-2 text-xs">
      <summary className="cursor-pointer select-none text-muted-foreground">
        How to use this key
      </summary>
      <div className="mt-2 space-y-2">
        <p>Send the token as a Bearer credential against the GraphQL endpoint:</p>
        <pre className="overflow-x-auto rounded bg-background/80 p-2 font-mono text-[11px]">
{`curl -X POST $HOST/api/v1/graphql \\
  -H "Authorization: Bearer lgs_..." \\
  -H "Content-Type: application/json" \\
  -d '{"query":"{ me { id username } }"}'`}
        </pre>
        <p className="text-muted-foreground">
          The key inherits your roles and works across every operation you&apos;re
          a member of. CSRF is not required for API key requests.
        </p>
        <p className="text-muted-foreground">
          To discover every available query and mutation, run a GraphQL
          introspection query — e.g.{" "}
          <code className="font-mono text-[11px]">
            {"{ __schema { queryType { fields { name description } } mutationType { fields { name description } } } }"}
          </code>
          . Most code generators and AI agents can do this automatically given
          the endpoint and this token.
        </p>
      </div>
    </details>
  )
}
