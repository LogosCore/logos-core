import { useState } from "react"
import { KeyIcon, NetworkIcon, XIcon } from "lucide-react"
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
import { CredentialPickerDialog } from "@/components/findings/credential-picker-dialog"
import type { CredentialType } from "@/graphql/gql/graphql"
import { useCredentialChip } from "@/graphql/hooks/credentials"

const SMB_CREDENTIAL_TYPES: readonly CredentialType[] = ["PLAINTEXT", "HASH", "TICKET"]
import {
  isBareSmbRoot,
  normalizeNetworkPath,
  resolveShareCredential,
  type ShareCredentialLike,
} from "./file-browser-model"

function credentialDisplayLabel(cred: { name: string; realm: string; username: string }): string {
  const account = cred.realm && cred.username ? `${cred.realm}\\${cred.username}` : cred.username || cred.realm
  if (cred.name && account && cred.name.toLowerCase() !== account.toLowerCase()) return `${cred.name} (${account})`
  return cred.name || account || "Credential"
}

export function ShareCredentialButton({
  operationId,
  targetPath,
  credentialId,
  credentialName,
  inheritedFrom,
  supported,
  disabled,
  onChange,
}: {
  operationId: string
  /** "\\host" or "\\host\share" scope that changing this button updates. */
  targetPath: string
  credentialId: string | null
  credentialName?: string | null
  /** Non-null when viewing a share that inherits its credential from "\\host". */
  inheritedFrom?: string | null
  /** Whether the acting session's file commands declare `credential`. */
  supported: boolean
  disabled?: boolean
  onChange: (credentialId: string | null) => void
}) {
  const [picking, setPicking] = useState(false)
  const chipQ = useCredentialChip(credentialId ?? "", { enabled: !!credentialId })
  const cred = chipQ.data?.credential
  const label = credentialId
    ? cred
      ? credentialDisplayLabel(cred)
      : credentialName || "Credential…"
    : "Session identity"

  return (
    <>
      <span className="inline-flex shrink-0 items-center rounded border bg-muted/40 text-xs">
        <button
          type="button"
          disabled={disabled || !operationId || !supported}
          onClick={() => setPicking(true)}
          className="inline-flex h-6 cursor-pointer items-center gap-1.5 px-2 text-xs hover:bg-muted disabled:cursor-default disabled:opacity-60"
          title={
            !supported
              ? `Session commands do not take per-task share credentials: ${targetPath} uses the session's own identity`
              : credentialId
                ? inheritedFrom
                  ? `Credential for ${targetPath} (inherited from ${inheritedFrom}): click to override for ${targetPath}`
                  : `Credential for ${targetPath}: click to change`
                : `Using the session's identity for ${targetPath}: click to pick a credential`
          }
        >
          <KeyIcon className="size-3 shrink-0 text-amber-600 dark:text-amber-400" />
          <span className="max-w-52 truncate">{label}</span>
          {inheritedFrom && credentialId && <span className="text-[10px] text-muted-foreground">(host)</span>}
        </button>
        {credentialId && !disabled && (
          <button
            type="button"
            aria-label="Use session identity"
            title={`Use session identity for ${targetPath}`}
            onClick={() => onChange(null)}
            className="inline-flex h-6 cursor-pointer items-center border-l px-1 text-muted-foreground hover:bg-muted hover:text-foreground"
          >
            <XIcon className="size-3" />
          </button>
        )}
      </span>
      {operationId && (
        <CredentialPickerDialog
          open={picking}
          onOpenChange={setPicking}
          operationId={operationId}
          title={`Credential for ${targetPath}`}
          description={`Saved for this machine and used on tasks targeting ${targetPath} without changing the session's or host process's identity.`}
          createDescription={`Create a credential and use it for ${targetPath}.`}
          createSubmitLabel="Create & use"
          createIdPrefix={`fb-share-cred-${targetPath.replace(/[^a-z0-9]/gi, "-")}`}
          types={SMB_CREDENTIAL_TYPES}
          onPick={(c) => {
            onChange(c.id)
            setPicking(false)
          }}
        />
      )}
    </>
  )
}

export function OpenNetworkShareDialog({
  open,
  onOpenChange,
  operationId,
  shareCredentials,
  supportsCredential,
  canListServer,
  canListShare,
  onSubmit,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  operationId: string
  shareCredentials: readonly ShareCredentialLike[]
  supportsCredential: boolean
  canListServer: boolean
  canListShare: boolean
  onSubmit: (path: string, credentialId: string | null, listNow: boolean) => void
}) {
  const [text, setText] = useState("")
  const [credOverride, setCredOverride] = useState<string | null | undefined>(undefined)
  const [listNow, setListNow] = useState(true)
  const [pickingCred, setPickingCred] = useState(false)

  const [wasOpen, setWasOpen] = useState(open)
  if (wasOpen !== open) {
    setWasOpen(open)
    if (open) {
      setText("")
      setCredOverride(undefined)
      setListNow(true)
    }
  }

  const normalized = normalizeNetworkPath(text)
  const resolved = resolveShareCredential(normalized, shareCredentials)
  const effectiveCred = credOverride !== undefined ? credOverride : (resolved?.credentialId ?? null)
  const chipQ = useCredentialChip(effectiveCred ?? "", { enabled: !!effectiveCred })
  const cred = chipQ.data?.credential
  const bare = isBareSmbRoot(normalized)
  const canListTarget = normalized !== null && (bare ? canListServer : canListShare)

  return (
    <>
      <Dialog open={open} onOpenChange={onOpenChange}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle className="flex items-center gap-2">
              <NetworkIcon className="size-4" />
              Open network share
            </DialogTitle>
            <DialogDescription>
              Browse an unmounted SMB server or share (<span className="font-mono">\\filesrv</span> or{" "}
              <span className="font-mono">\\filesrv\Finance</span>) without mounting it on the host.
            </DialogDescription>
          </DialogHeader>
          <form
            className="flex flex-col gap-3"
            onSubmit={(e) => {
              e.preventDefault()
              if (!normalized) return
              onSubmit(normalized, supportsCredential ? effectiveCred : null, listNow && canListTarget)
              onOpenChange(false)
            }}
          >
            <div className="flex flex-col gap-1.5">
              <label htmlFor="fb-network-share-path" className="text-xs font-medium">
                Server or share path
              </label>
              <Input
                id="fb-network-share-path"
                autoFocus
                value={text}
                onChange={(e) => setText(e.target.value)}
                placeholder="\\filesrv\Finance or \\filesrv"
                className="font-mono text-xs"
              />
              {bare && !canListServer && canListShare && (
                <p className="text-xs text-amber-700 dark:text-amber-400">
                  This session&apos;s build lists shares by share path (e.g. <span className="font-mono">{normalized}\C$</span>).
                </p>
              )}
            </div>

            <div className="flex flex-col gap-1.5">
              <span className="text-xs font-medium">Credential (optional)</span>
              {supportsCredential ? (
                <div className="flex items-center gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={!operationId}
                    onClick={() => setPickingCred(true)}
                  >
                    <KeyIcon className="size-3.5" />
                    {effectiveCred
                      ? cred
                        ? credentialDisplayLabel(cred)
                        : "Credential…"
                      : "Session identity (pick credential…)"}
                  </Button>
                  {effectiveCred && (
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-xs"
                      title="Clear credential"
                      aria-label="Clear credential"
                      onClick={() => setCredOverride(null)}
                    >
                      <XIcon />
                    </Button>
                  )}
                </div>
              ) : (
                <p className="text-xs text-muted-foreground">
                  This session&apos;s commands use the session&apos;s Windows identity (no per-task credential parameter).
                </p>
              )}
            </div>

            {canListTarget && (
              <label className="flex cursor-pointer items-center gap-2 text-xs text-muted-foreground">
                <Checkbox checked={listNow} onCheckedChange={(v) => setListNow(v === true)} />
                List immediately on open
              </label>
            )}

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
                Cancel
              </Button>
              <Button type="submit" disabled={!normalized}>
                Open
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {operationId && (
        <CredentialPickerDialog
          open={pickingCred}
          onOpenChange={setPickingCred}
          operationId={operationId}
          title={resolved ? `Credential for ${resolved.scope}` : "Share credential"}
          description="Used only for tasks against this network host."
          createDescription="Create a credential and select it for this network share."
          createSubmitLabel="Create & select"
          createIdPrefix="fb-open-share-cred"
          types={SMB_CREDENTIAL_TYPES}
          onPick={(c) => {
            setCredOverride(c.id)
            setPickingCred(false)
          }}
        />
      )}
    </>
  )
}
