import { useMemo, type ReactNode } from "react";
import { KeyIcon, PlusIcon } from "lucide-react";
import { useDebounced } from "@/hooks/use-debounced";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { InfinitePickerList } from "@/components/ui/infinite-picker-list";
import { useInfiniteCredentials } from "@/graphql/hooks/credentials";
import { flattenConnection } from "@/lib/connection";
import {
  credentialTypeLabel,
  useCredentialTypeSpecs,
} from "@/components/findings/credential-type-utils";
import {
  credentialAccount,
  credentialSecret,
  filledCredentialFields,
} from "@/lib/credential-fields";
import type { CredentialFieldsFragment, CredentialType } from "@/graphql/gql/graphql";

/**
 * Searchable credential list with keyboard navigation and infinite scroll.
 * Shared across every credential-picking surface — the wiki "Insert credential
 * reference" picker, the findings "Mark hash as cracked" dialog, and the task
 * relations editor — so they render identical rows, use the same keyboard
 * model, and stay in sync as the design evolves.
 *
 * The search input is owned by the caller so it can be reused across modes
 * (e.g. seed the create-new form with the current query in wiki). Pass
 * `excludeIds` from multi-select callers (tasks) to hide already-picked rows.
 */
interface CredentialPickerListProps {
  operationId: string;
  search: string;
  onSearchChange: (search: string) => void;
  /**
   * Fired with the full picked credential node so callers can use any field
   * (id for references, name for a chip label, etc.) without a second fetch.
   */
  onPick: (credential: CredentialFieldsFragment) => void;
  /**
   * Credential ids to hide from the list — e.g. ones already linked in a
   * multi-select surface (task relations). Filtered client-side after the
   * page fetch so keyboard nav and the empty state see the same set.
   */
  excludeIds?: ReadonlySet<string>;
  /** When provided, renders a footer with a "Create new credential" CTA. */
  onStartCreate?: () => void;
  /** Optional footer slot (overrides the default create CTA). */
  footer?: ReactNode;
  /** Only credentials of these types (a field that takes some); all when empty. */
  types?: readonly CredentialType[];
}

export function CredentialPickerList({
  operationId,
  search,
  onSearchChange,
  onPick,
  excludeIds,
  onStartCreate,
  footer,
  types,
}: CredentialPickerListProps) {
  const debounced = useDebounced(search.trim(), 180);

  const { data, isLoading, hasNextPage, fetchNextPage, isFetchingNextPage } =
    useInfiniteCredentials({
      operationId,
      search: debounced || null,
      types: types && types.length > 0 ? [...types] : null,
      validity: null,
      first: 20,
    });

  const credentials = useMemo(() => {
    const all = flattenConnection(data, (p) => p.credentials);
    return excludeIds ? all.filter((c) => !excludeIds.has(c.id)) : all;
  }, [data, excludeIds]);

  const resolvedFooter =
    footer ??
    (onStartCreate ? (
      <div className="flex items-center justify-between pt-1">
        <p className="text-xs text-muted-foreground">
          Can&apos;t find it? Add it to this operation.
        </p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={onStartCreate}
        >
          <PlusIcon className="size-3.5" />
          Create new credential
        </Button>
      </div>
    ) : null);

  return (
    <InfinitePickerList
      items={credentials}
      getKey={(c) => c.id}
      onPick={onPick}
      search={search}
      onSearchChange={onSearchChange}
      resetKey={debounced}
      placeholder="Search by name, account, or secret…"
      isLoading={isLoading}
      hasNextPage={hasNextPage}
      isFetchingNextPage={isFetchingNextPage}
      fetchNextPage={fetchNextPage}
      emptyMessage={
        debounced
          ? "No credentials match this search."
          : "No credentials in this operation yet."
      }
      footer={resolvedFooter}
      rowClassName="items-start"
      renderItem={(c) => (
        <>
          <KeyIcon className="mt-0.5 size-3.5 shrink-0 text-muted-foreground" />
          <span className="min-w-0 flex-1 break-words font-medium">
            {c.name}
          </span>
          <Badge variant="outline" className="shrink-0">
            {credentialTypeLabel(c.type)}
          </Badge>
          <CredentialMeta credential={c} />
        </>
      )}
    />
  );
}

/**
 * Trailing account · secret hint on a credential row. Hidden below `sm`
 * where the row is too narrow; the secret rendered monospace so it reads as
 * a secret value rather than prose. Renders nothing when the credential
 * carries neither (e.g. a key with no username: its secret is a blob).
 */
function CredentialMeta({ credential }: { credential: CredentialFieldsFragment }) {
  const specs = useCredentialTypeSpecs();
  const filled = filledCredentialFields(
    credential,
    specs.get(credential.type)?.fields ?? [],
  );
  const username = credentialAccount(filled);
  const password = credentialSecret(filled);
  if (!username && !password) return null;
  return (
    <span className="hidden shrink-0 items-center gap-1.5 text-xs text-muted-foreground sm:flex">
      {username ? (
        <span className="max-w-[12ch] truncate">{username}</span>
      ) : null}
      {username && password ? (
        <span className="text-muted-foreground/50">·</span>
      ) : null}
      {password ? (
        <span className="max-w-[12ch] truncate font-mono text-muted-foreground/80">
          {password}
        </span>
      ) : null}
    </span>
  );
}
