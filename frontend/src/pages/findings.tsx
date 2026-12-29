import { GemIcon, HashIcon, KeyRoundIcon, ServerIcon } from "lucide-react"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useScopedOperation } from "@/hooks/use-scoped-operation"
import { useCredentialDeepLink } from "@/hooks/use-credential-deep-link"
import { useHashDeepLink } from "@/hooks/use-hash-deep-link"
import { useHostDeepLink } from "@/hooks/use-host-deep-link"
import { usePageMetadata } from "@/hooks/use-page-metadata"
import { useFindingsStore, type FindingsPageTab } from "@/stores/findings"
import { CredentialDetailsDialog } from "@/components/findings/credential-details-dialog"
import { CredentialsTab } from "@/components/findings/credentials-tab"
import { HashesTab } from "@/components/findings/hashes-tab"
import { HostsTab } from "@/components/findings/hosts-tab"
import type { FindingsMode } from "@/components/findings/findings-mode"

export function FindingsPage() {
  const scopedOperation = useScopedOperation()

  // No redirect: when no operation is scoped, Findings switches to its
  // "global / cross-operation" mode where the user can search across the
  // operations they belong to. See FindingsMode.
  const mode: FindingsMode = scopedOperation
    ? { kind: "scoped", operationId: scopedOperation.id }
    : { kind: "global", operationIds: null }

  return <FindingsPageInner mode={mode} />
}

function FindingsPageInner({ mode }: { mode: FindingsMode }) {
  usePageMetadata({
    title: mode.kind === "scoped" ? "Findings" : "Findings · Global",
    icon: { kind: "lucide", component: GemIcon },
  })

  // Two-way sync between `?credential=<id>` / `?hash=<id>` and the matching
  // details dialog. Both hooks also force their respective tab active so the
  // dialog isn't hidden behind a different one.
  useCredentialDeepLink()
  useHashDeepLink()
  // `?host=<id>`, where a host card in a drawing links to. Hosts exist only
  // in one operation, so not in the global view.
  useHostDeepLink(mode.kind === "scoped")

  const activeTab = useFindingsStore((s) => s.activeTab)
  const setActiveTab = useFindingsStore((s) => s.setActiveTab)

  // Hosts only exist scoped to one operation — a cross-operation hosts view
  // would collide because target networks reuse the same private IP ranges.
  // In global mode the tab button is hidden and a persisted "hosts" selection
  // is coerced to credentials at render time. The store keeps "hosts" so
  // returning to a scoped operation restores the operator's tab choice.
  const effectiveTab =
    activeTab === "hosts" && mode.kind === "global" ? "credentials" : activeTab

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-2 p-2">
      <Tabs
        value={effectiveTab}
        onValueChange={(value) => setActiveTab(value as FindingsPageTab)}
        className="flex min-h-0 flex-1 flex-col gap-2"
      >
        <TabsList>
          <TabsTrigger value="credentials">
            <KeyRoundIcon className="size-3.5" />
            Credentials
          </TabsTrigger>
          <TabsTrigger value="hashes">
            <HashIcon className="size-3.5" />
            Hashes
          </TabsTrigger>
          {mode.kind === "scoped" && (
            <TabsTrigger value="hosts">
              <ServerIcon className="size-3.5" />
              Hosts
            </TabsTrigger>
          )}
        </TabsList>

        <TabsContent value="credentials" className="flex min-h-0 flex-col">
          {effectiveTab === "credentials" && <CredentialsTab mode={mode} />}
        </TabsContent>
        <TabsContent value="hashes" className="flex min-h-0 flex-col">
          {effectiveTab === "hashes" && <HashesTab mode={mode} />}
        </TabsContent>
        {mode.kind === "scoped" && (
          <TabsContent value="hosts" className="flex min-h-0 flex-col">
            {effectiveTab === "hosts" && <HostsTab operationId={mode.operationId} />}
          </TabsContent>
        )}
      </Tabs>

      {/* Mounted at the page level so the credential details modal opens
          regardless of the active tab — e.g. clicking a linked credential
          chip from inside the hash details dialog. */}
      <CredentialDetailsDialog />
    </div>
  )
}
