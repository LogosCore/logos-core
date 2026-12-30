import { useState, type ReactNode } from "react"
import { PlusIcon, RefreshCwIcon, Trash2Icon } from "lucide-react"
import { Button } from "@/components/ui/button"
import { CopyButton } from "@/components/ui/copy-button"
import { FormattedDateTimeText } from "@/components/ui/formatted-date-time-text"
import { useAuthStore } from "@/stores/auth"
import { Permissions } from "@/constants/permissions"
import type { ModuleDetailFieldsFragment } from "@/graphql/gql/graphql"
import { StateIndicator } from "./state-indicator"
import {
  CreateModuleCredentialDialog,
  RevokeModuleCredentialDialog,
  RotateModuleCredentialDialog,
} from "./module-credential-dialogs"

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="grid grid-cols-[10rem_1fr] gap-3 px-4 py-2 text-sm">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="min-w-0 break-words">{children}</dd>
    </div>
  )
}

/**
 * Displays the dedicated RabbitMQ credential provisioned for one module
 * instance on its Overview tab, matching ModuleIdentity's card layout.
 */
export function ModuleCredentialCard({ module }: { module: ModuleDetailFieldsFragment }) {
  const hasPermission = useAuthStore((s) => s.hasPermission)
  const canManage = hasPermission(Permissions.MODULE_CREDENTIALS_MANAGE)

  const [createOpen, setCreateOpen] = useState(false)
  const [rotateOpen, setRotateOpen] = useState(false)
  const [revokeOpen, setRevokeOpen] = useState(false)

  const cred = module.credential

  return (
    <section className="rounded-xl border bg-card">
      <div className="flex items-center justify-between gap-2 border-b px-4 py-2">
        <h3 className="text-sm font-semibold">RabbitMQ credential</h3>
        {canManage && (
          <div className="flex items-center gap-1">
            {cred ? (
              <>
                <Button variant="outline" size="xs" onClick={() => setRotateOpen(true)}>
                  <RefreshCwIcon className="size-3" />
                  Rotate
                </Button>
                <Button
                  variant="ghost"
                  size="xs"
                  className="text-destructive hover:text-destructive"
                  onClick={() => setRevokeOpen(true)}
                >
                  <Trash2Icon className="size-3" />
                  Revoke
                </Button>
              </>
            ) : (
              <Button variant="outline" size="xs" onClick={() => setCreateOpen(true)}>
                <PlusIcon className="size-3" />
                Create credential
              </Button>
            )}
          </div>
        )}
      </div>

      {!cred ? (
        <p className="px-4 py-3 text-sm text-muted-foreground">
          No dedicated RabbitMQ credential provisioned for this instance yet.
        </p>
      ) : (
        <dl className="divide-y">
          <Row label="Username">
            <span className="inline-flex items-center gap-1">
              <code className="font-mono text-xs">{cred.username}</code>
              <CopyButton value={cred.username} label="username" size="icon-xs" />
            </span>
          </Row>
          <Row label="Status">
            <StateIndicator
              tone={cred.status === "ACTIVE" ? "ok" : "bad"}
              hint={
                cred.status === "ACTIVE"
                  ? {
                      title: "Active",
                      body: "RabbitMQ user is provisioned with vhost permissions scoped to this instance's RPC queue.",
                    }
                  : {
                      title: "Disabled",
                      body: "Vhost permissions are stripped while this instance is blocked.",
                    }
              }
            >
              {cred.status === "ACTIVE" ? "active" : "disabled"}
            </StateIndicator>
          </Row>
          <Row label="Created">
            <FormattedDateTimeText date={cred.createdAt} />
            {cred.createdBy?.name && (
              <span className="text-muted-foreground"> by {cred.createdBy.name}</span>
            )}
          </Row>
          {cred.rotatedAt && (
            <Row label="Last rotated">
              <FormattedDateTimeText date={cred.rotatedAt} />
              {cred.rotatedBy?.name && (
                <span className="text-muted-foreground"> by {cred.rotatedBy.name}</span>
              )}
            </Row>
          )}
          <Row label="Last used">
            {cred.lastUsedAt ? <FormattedDateTimeText date={cred.lastUsedAt} /> : "—"}
          </Row>
          <Row label="Broker sync">
            {cred.lastSyncError ? (
              <StateIndicator
                tone="bad"
                hint={{
                  title: "Sync error",
                  body: "Core could not synchronize this credential to RabbitMQ's Management API.",
                  detail: cred.lastSyncError,
                }}
              >
                error
              </StateIndicator>
            ) : cred.lastSyncedAt ? (
              <FormattedDateTimeText date={cred.lastSyncedAt} />
            ) : (
              "—"
            )}
          </Row>
        </dl>
      )}

      <CreateModuleCredentialDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        initialModuleType={module.type}
        initialInstance={module.instance}
      />
      <RotateModuleCredentialDialog
        credential={rotateOpen && cred ? cred : null}
        onClose={() => setRotateOpen(false)}
      />
      <RevokeModuleCredentialDialog
        credential={revokeOpen && cred ? cred : null}
        onClose={() => setRevokeOpen(false)}
      />
    </section>
  )
}
