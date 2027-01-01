import { useState } from "react"
import {
  AlertTriangleIcon,
  CheckIcon,
  CopyIcon,
  EyeIcon,
  EyeOffIcon,
  RefreshCwIcon,
  Trash2Icon,
} from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import { useCopyFeedback } from "@/components/ui/copy-button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { ErrorBanner } from "@/components/ui/error-banner"
import { Field, FieldDescription, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  useCreateModuleCredential,
  useRevokeModuleCredential,
  useRotateModuleCredential,
} from "@/graphql/hooks/modules"
import type { ModuleCredentialFieldsFragment } from "@/graphql/gql/graphql"
import { errorMessage } from "./management/api-errors"
import { formatModuleEnvSnippet, type IssuedSecret } from "./module-credential-env"

/**
 * One-time display for a freshly created or rotated RabbitMQ password.
 * Mirrors FreshTokenBanner's masked-by-default and "I've saved it" semantics.
 */
function IssuedSecretView({ secret, onClose }: { secret: IssuedSecret; onClose: () => void }) {
  const [revealed, setRevealed] = useState(false)
  const copyEnv = useCopyFeedback({ label: ".env snippet", showToast: true })
  const copyUser = useCopyFeedback({ label: "username", showToast: true })
  const copyPassword = useCopyFeedback({ label: "password", showToast: true })

  const snippet = formatModuleEnvSnippet(secret)
  const maskedSnippet = formatModuleEnvSnippet({
    ...secret,
    password: "•".repeat(16),
  })

  return (
    <>
      <DialogHeader>
        <DialogTitle>
          RabbitMQ credentials for <code className="font-mono">{secret.instance}</code>
        </DialogTitle>
        <DialogDescription>
          Copy these values into the module&apos;s <code className="font-mono">.env</code> file now.
        </DialogDescription>
      </DialogHeader>

      <div className="min-w-0 space-y-3 rounded-md border border-yellow-500/50 bg-yellow-500/10 p-3">
        <div className="flex items-start gap-2 text-sm text-yellow-700 dark:text-yellow-400">
          <AlertTriangleIcon className="mt-0.5 size-4 shrink-0" />
          <span>
            Copy this password now — it won&apos;t be shown again. If you lose it, rotate the
            credential to generate a new one.
          </span>
        </div>

        <pre className="overflow-x-auto rounded bg-background/80 p-2.5 font-mono text-xs select-text">
          {revealed ? snippet : maskedSnippet}
        </pre>

        <div className="flex flex-wrap items-center justify-end gap-1.5">
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => setRevealed((v) => !v)}
          >
            {revealed ? <EyeOffIcon className="size-3.5" /> : <EyeIcon className="size-3.5" />}
            {revealed ? "Hide" : "Reveal"}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => void copyUser.copy(secret.username)}
          >
            {copyUser.copied ? (
              <CheckIcon className="size-3.5 text-emerald-600 dark:text-emerald-400" />
            ) : (
              <CopyIcon className="size-3.5" />
            )}
            Copy user
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => void copyPassword.copy(secret.password)}
          >
            {copyPassword.copied ? (
              <CheckIcon className="size-3.5 text-emerald-600 dark:text-emerald-400" />
            ) : (
              <CopyIcon className="size-3.5" />
            )}
            Copy password
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            onClick={() => void copyEnv.copy(snippet)}
          >
            {copyEnv.copied ? (
              <CheckIcon className="size-3.5 text-emerald-600 dark:text-emerald-400" />
            ) : (
              <CopyIcon className="size-3.5" />
            )}
            Copy .env
          </Button>
        </div>
      </div>

      <DialogFooter>
        <Button onClick={onClose}>I&apos;ve saved it</Button>
      </DialogFooter>
    </>
  )
}

export function CreateModuleCredentialDialog({
  open,
  onOpenChange,
  initialModuleType,
  initialInstance,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  initialModuleType?: string
  initialInstance?: string
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        {open && (
          <CreateCredentialBody
            initialModuleType={initialModuleType}
            initialInstance={initialInstance}
            onClose={() => onOpenChange(false)}
          />
        )}
      </DialogContent>
    </Dialog>
  )
}

function CreateCredentialBody({
  initialModuleType,
  initialInstance,
  onClose,
}: {
  initialModuleType?: string
  initialInstance?: string
  onClose: () => void
}) {
  const create = useCreateModuleCredential()
  const [moduleType, setModuleType] = useState(initialModuleType || "channel")
  const [instance, setInstance] = useState(initialInstance || "")
  const [error, setError] = useState<string | null>(null)
  const [issued, setIssued] = useState<IssuedSecret | null>(null)

  const locked = Boolean(initialModuleType && initialInstance)
  const trimmedInstance = instance.trim()
  const previewUser = trimmedInstance ? `logos.${moduleType}.${trimmedInstance}` : `logos.${moduleType}.<instance>`

  if (issued) {
    return <IssuedSecretView secret={issued} onClose={onClose} />
  }

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    setError(null)
    try {
      const res = await create.mutateAsync({
        moduleType,
        instance: trimmedInstance,
      })
      const c = res.createModuleCredential
      toast.success(`Created RabbitMQ credential for ${c.credential.instance}`)
      setIssued({
        instance: c.credential.instance,
        moduleType: c.credential.moduleType,
        username: c.credential.username,
        password: c.password,
        vhost: c.vhost,
      })
    } catch (err) {
      setError(errorMessage(err, "Failed to create RabbitMQ credential"))
    }
  }

  return (
    <form onSubmit={submit} className="flex flex-col gap-4">
      <DialogHeader>
        <DialogTitle>New module RabbitMQ credential</DialogTitle>
        <DialogDescription>
          Provisions a dedicated RabbitMQ user scoped to one module instance&apos;s RPC queue.
        </DialogDescription>
      </DialogHeader>

      <div className="flex flex-col gap-3">
        <Field>
          <FieldLabel htmlFor="cred-module-type">Module type</FieldLabel>
          <Select value={moduleType} onValueChange={(v) => v && setModuleType(v)} disabled={locked}>
            <SelectTrigger id="cred-module-type">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="channel">channel</SelectItem>
              <SelectItem value="factory">factory</SelectItem>
            </SelectContent>
          </Select>
        </Field>

        <Field>
          <FieldLabel htmlFor="cred-instance">Instance ID</FieldLabel>
          <Input
            id="cred-instance"
            value={instance}
            onChange={(e) => setInstance(e.target.value)}
            placeholder="e.g. http-1 or bob-1"
            className="font-mono"
            disabled={locked}
            required
          />
          <FieldDescription>
            Lowercase letters, digits, <code>.</code>, <code>_</code> or <code>-</code> (must match{" "}
            <code>{moduleType === "factory" ? "FACTORY_ID" : "CHANNEL_ID"}</code>). Username will be{" "}
            <code className="font-mono">{previewUser}</code>.
          </FieldDescription>
        </Field>
      </div>

      {error && <ErrorBanner>{error}</ErrorBanner>}

      <DialogFooter>
        <Button type="button" variant="outline" onClick={onClose} disabled={create.isPending}>
          Cancel
        </Button>
        <Button type="submit" disabled={create.isPending || !trimmedInstance}>
          {create.isPending ? "Creating..." : "Create credential"}
        </Button>
      </DialogFooter>
    </form>
  )
}

export function RotateModuleCredentialDialog({
  credential,
  onClose,
}: {
  credential: ModuleCredentialFieldsFragment | null
  onClose: () => void
}) {
  const [issued, setIssued] = useState<IssuedSecret | null>(null)
  const [disconnect, setDisconnect] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const rotate = useRotateModuleCredential()

  function handleClose() {
    setIssued(null)
    setError(null)
    setDisconnect(true)
    onClose()
  }

  if (issued) {
    return (
      <Dialog open onOpenChange={(open) => !open && handleClose()}>
        <DialogContent className="sm:max-w-lg">
          <IssuedSecretView secret={issued} onClose={handleClose} />
        </DialogContent>
      </Dialog>
    )
  }

  async function confirm() {
    if (!credential) return
    setError(null)
    try {
      const res = await rotate.mutateAsync({ instance: credential.instance, disconnect })
      const r = res.rotateModuleCredential
      toast.success(`Rotated RabbitMQ password for ${credential.instance}`)
      setIssued({
        instance: r.credential.instance,
        moduleType: r.credential.moduleType,
        username: r.credential.username,
        password: r.password,
        vhost: r.vhost,
      })
    } catch (err) {
      setError(errorMessage(err, "Failed to rotate credential"))
    }
  }

  return (
    <ConfirmDialog
      open={credential !== null}
      onCancel={handleClose}
      onConfirm={confirm}
      title={
        credential ? (
          <>
            Rotate password for <code className="font-mono">{credential.instance}</code>?
          </>
        ) : null
      }
      description={
        credential ? (
          <>
            Generates a new RabbitMQ password for{" "}
            <code className="font-mono">{credential.username}</code>. The previous password stops
            working immediately for new connections.
          </>
        ) : undefined
      }
      confirmLabel="Rotate password"
      pendingLabel="Rotating..."
      confirmIcon={<RefreshCwIcon className="size-4" />}
      pending={rotate.isPending}
      error={error}
    >
      <label className="flex cursor-pointer items-start gap-2.5 text-sm">
        <Checkbox
          checked={disconnect}
          onCheckedChange={(checked) => setDisconnect(Boolean(checked))}
          className="mt-0.5"
        />
        <span>
          Disconnect active RabbitMQ connections immediately
          <span className="block text-xs text-muted-foreground">
            Forces the running module to reconnect with the new password.
          </span>
        </span>
      </label>
    </ConfirmDialog>
  )
}

export function RevokeModuleCredentialDialog({
  credential,
  onClose,
}: {
  credential: ModuleCredentialFieldsFragment | null
  onClose: () => void
}) {
  const revoke = useRevokeModuleCredential()
  const [error, setError] = useState<string | null>(null)

  function handleClose() {
    setError(null)
    onClose()
  }

  async function confirm() {
    if (!credential) return
    setError(null)
    try {
      await revoke.mutateAsync({ instance: credential.instance })
      toast.success(`Revoked RabbitMQ credential for ${credential.instance}`)
      handleClose()
    } catch (err) {
      setError(errorMessage(err, "Failed to revoke credential"))
    }
  }

  return (
    <ConfirmDialog
      open={credential !== null}
      onCancel={handleClose}
      onConfirm={confirm}
      destructive
      title={
        credential ? (
          <>
            Revoke credentials for <code className="font-mono">{credential.instance}</code>?
          </>
        ) : null
      }
      description={
        credential ? (
          <>
            Deletes the RabbitMQ user <code className="font-mono">{credential.username}</code> and
            closes its active broker connections. The module will not be able to connect again until
            new credentials are created.
          </>
        ) : undefined
      }
      confirmLabel="Revoke"
      pendingLabel="Revoking..."
      confirmIcon={<Trash2Icon className="size-4" />}
      pending={revoke.isPending}
      error={error}
    />
  )
}
