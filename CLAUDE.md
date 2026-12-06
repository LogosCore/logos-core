# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Development Commands

All commands run from the repo root unless noted.

```bash
# Infrastructure (MongoDB, Redis, RabbitMQ, SeaweedFS)
make infra              # start infrastructure containers
make infra-stop         # stop infrastructure
make infra-reset        # stop + delete volumes

# All services including core dev container (hot-reload via air)
make services           # start everything (--profile development)
make services-stop
make services-reset
make services-rebuild   # rebuild dev images, then restart — needed after package.json, go.mod or Dockerfile changes
make sso                # optional dev Keycloak for OIDC login (profile sso); pair with OIDC_ENABLED=true in .env

# Code generation
make gqlgen             # regenerate GraphQL code from schema
make swag               # regenerate Swagger/OpenAPI docs

# Run Go commands directly (from core/ directory)
cd core && go build ./...
cd core && golangci-lint run       # static analysis; config is core/.golangci.yml
make test                          # all Go tests with -race
make test PKG=./pkg/mcp/...        # single package
make test-integration              # repository + token-store tests against real MongoDB and Redis (needs `make infra`)
```

`make test` rather than a bare `go test`: `pkg/environment` validates required
settings in `init()` and reads `.env` from the working directory, which under
`go test` is the package directory. Without `JWT_SECRET_KEY`, `MONGO_URI`,
`MONGO_DATABASE`, `RABBITMQ_DEFAULT_USER` and `RABBITMQ_DEFAULT_PASS` in the
environment every package that imports it fatals before running a test. The
target fills in dummies for whichever of the five `.env` does not provide.

### CI and the lint gate

`.github/workflows/ci-core.yml` runs build, `go mod tidy -diff`,
`go test -race` and `golangci-lint` on every push and PR touching `core/**`.
`publish-core.yml` only builds and pushes the image — it is not a gate.

CI sets the five env vars inline instead of calling `make test`, because the
Makefile does a hard `include .env` and `.env` is untracked, so any `make`
target fails in a fresh checkout. Keep the two lists in sync when a new
required setting is added to `pkg/environment`.

`.github/workflows/ci-frontend.yml` is the same gate for `frontend/**`: vitest,
eslint, and `npm run build` (which is `tsc -b && vite build`, so it is also the
typecheck). Like `publish-core.yml`, `publish-frontend.yml` only builds and
pushes the image. Before this workflow existed nothing ran the frontend suite on
a push, which is how two tests came to sit failing on `main` — type errors were
still caught, by the image build, but nothing else was.

Its Node version is pinned in the workflow's `env` (and
`publish-frontend.yml`'s) and must track `NODE_VERSION` in
`frontend/Dockerfile`, so CI builds what the image builds.

The workflows keep caches that hold between runs, as release rounds wait on
them: Core CI's Go build cache is saved under each commit and restored from
the newest (setup-go's own went stale, saved only when `go.sum` changed);
`frontend/node_modules` is cached on `package.json`, the lockfile and
`patches/` (`npm ci` took two minutes in each job), under one key written in
`ci-frontend.yml`, `publish-core.yml` and `publish-frontend.yml`: keep them
the same; and
`publish-core.yml` restores the HTML export viewer by a hash of every
frontend file, so a push that leaves the frontend alone builds no viewer.
That cache is 10 GB a repository, the oldest entries evicted past it: the
images keep their layer caches out of it, in the registry beside each image
(`:buildcache`, Hocuspocus, nginx), and core's and the frontend's keep none
(core's export cost more than the module download it saved; the frontend's
build no longer runs in its image). Docker's `type=gha` cache had filled
it, and evicted the frontend's `npm ci` layer.
Core's binary is built before its image, on the runner with a Go cache of
its own (`core-image-…`), and copied in: `core/Dockerfile` takes it from
`ci-bin/` when `BINARY_FROM=prebuilt`, and builds from source otherwise
(the default, so the Dockerfile still builds alone; `ci-bin/.keep` is there
for Docker's classic builder, which builds every stage). The frontend's app
likewise: `publish-frontend.yml` builds it on the runner, with that
`node_modules` cache, into `frontend/ci-dist/`, which `frontend/Dockerfile`
copies when `DIST_FROM=prebuilt` (the default builds it in the image;
`ci-dist/.keep` for the classic builder). Built in the image, its `npm ci`
ran again whenever `node:22-alpine` moved: 156s of round 37's 281s publish.

The third job is a bundle budget: `frontend/scripts/check-bundle-budget.mjs`
fails the build when the first-paint critical path — the entry plus every
modulepreload `index.html` names — grows past the ceiling recorded in that file.
It exists because the expensive regressions in the SPA do not look like
performance mistakes in a diff: they are a static import added to a module the
app shell already reaches, which quietly moves a lazy chunk onto first paint.
Raising a budget is allowed; doing it without saying why in the commit message
is not.

### HTML export viewer

The HTML export (`format: "html"`) zips a prebuilt offline viewer that the core
binary embeds from `core/pkg/wikitransfer/htmlbundle/viewer`. That directory is
generated and gitignored: `make viewer` (or `npm run build:viewer` in
`frontend/`) builds `src/viewer` into it with `vite.viewer.config.ts`. Without
it everything else works and an HTML export fails with "the HTML export viewer
is not built". `publish-core.yml` builds it before the image, which is why that
workflow also triggers on `frontend/**`. In the dev stack, air picks the new
build up on its own (it watches `.html`, and the build rewrites `index.html`).

The viewer renders pages with `wiki-content-extensions.ts`, the same list the
editor uses — a node added to the editor reaches exports by being added there.

### Generated icon metadata

`frontend/src/components/wiki/lucide-tags.generated.ts` is lucide's own keyword
metadata — what the search on lucide.dev matches against, and the reason the
icon picker can find `ShieldAlert` from "vulnerability". It does not ship in
`lucide-react`, so `npm run gen:icon-tags` fetches `lucide-static` at the
installed lucide-react version and writes the trimmed result. The artifact is
committed; only that script needs network, and only after a lucide bump.

Run it whenever `lucide-react` moves. `icon-search-tags.test.ts` fails if the
committed file names an icon the installed set no longer has, or if coverage
falls below 85% — a bump nobody regenerated otherwise shows up as nothing worse
than thinner search results.

### User-Agent release tables

`frontend/src/lib/user-agent-releases.ts` holds Chrome's, Edge's, Firefox's
and Safari's release dates, read from their vendors (the file names each
source), behind the User-Agent generator and the check under a
`user_agent` field (`lib/user-agent.ts`). A date after `RELEASES_AS_OF` was
a schedule when read, and counts two weeks late: a version that is not out
yet is the one thing that makes a UA stand out. `user-agent.test.ts` fails
once Chrome's, Edge's or Firefox's table has under three months left, or
the tables were read over six months ago: that failure comes from the
calendar, not a change. Read the sources again, extend the tables and move
`RELEASES_AS_OF` to that day.

Frontend lint carries documented debt. `eslint-plugin-react-hooks` v7 applies
the React Compiler's own analysis and is stricter than the set this code was
written against: of the eight pre-existing errors across six files, one is
left (`src/graphql/hooks/timeline.ts`), downgraded to a warning **per file** in
`frontend/eslint.config.js` with the reasoning. Scoping it per file rather
than per rule keeps every rule at error everywhere else, so a new violation
still fails; the list is meant to shrink. The other warnings `eslint .`
prints are the components the React Compiler skips (`useVirtualizer`, an
incompatible library). Same policy as `core/.golangci.yml`: fix the code, or
stay out with a note.

The build splits the generated GraphQL documents (`src/graphql/gql/graphql.ts`)
one module each (`frontend/vite-plugins/split-graphql-documents.ts`, build
only): a chunk carries the documents its code imports, so first paint holds
only the shell's. The plugin reads the file as the client preset writes it
and fails the build on anything else; after a codegen upgrade that changes
the class or the constants' shape, update the plugin and its test.

### Repository integration tests

`make test-integration` runs the tests in `pkg/repository` that need a real
server: keyset pagination, sort direction, the `_id` tiebreaker, the wiki search
branches, projections, and BSON encoding. They are opt-in through
`INTEGRATION_MONGO_URI` and skip without it, so `make test` and CI are
unaffected.

They exist because the rest of this package's tests are pure-function — they
assert on the `bson.M` a builder returns and never execute a query, which leaves
the half of the layer only a server can answer unverified. A reversed sort or a
page that drops one row returns plausible data, not an error.

Each test uses its own scratch database (`itest_*`) via `database.Connect`, so
they never touch the database named in `.env`, and drops that database
afterwards (whatever collections it came to hold: a fixed list left newer
repositories' behind, until the dev Mongo ran out of file handles and
restarted under the suite). When adding one, check it fails when the behaviour it describes is
broken — several obvious-looking assertions here do not, because `$text` and a
regex branch can cover for each other, and `searchPattern` is byte-identical to
`regexp.QuoteMeta` for any input without quotes.

The same target also runs `TestIntegration*` in `pkg/blob` against the
SeaweedFS S3 gateway (opt-in through `INTEGRATION_S3_ENDPOINT`). They cover
`PutStream`, the unknown-length upload the wiki export streams its archive
through: the rest of that package scripts a fake client, which cannot answer
whether the gateway implements the multipart API an unknown-length body
needs, nor that a producer failing mid-stream aborts the upload instead of
completing a truncated object.

The same target also runs `TestIntegration*` in `pkg/auth` against the Redis
from `make infra` (opt-in through `INTEGRATION_REDIS_ADDR`). They pin how the
token store's Lua error replies reach Go: Redis 7 turns
`redis.error_reply('NOTFOUND')` into `ERR NOTFOUND`, which an exact string
match missed, so a stale refresh token surfaced as a 500 and the SPA looped.

It also runs `TestIntegrationAppendAt` in `pkg/cache`, the Lua behind MCP text
staging (`stage_text`, `POST /api/v1/mcp/stage`): ordered chunks, a resent
chunk not duplicated, a gap refused with the length to resume from. The mcp
tests use an in-memory fake that mirrors those rules, so only this test checks
the script itself.

`core/.golangci.yml` is kept green: a linter that fires on existing code gets
the code fixed, or stays out with a note in the config saying why. `nilerr`
and `contextcheck` are currently out and documented there — `nilerr` should be
enabled once a `repository.ErrNotFound` sentinel exists, since today's 23 hits
are almost all the deliberate "row was deleted, render null" pattern in field
resolvers. errcheck is the linter that earns the file: `go vet` does not catch
a dropped error return, which is how 21 repository constructors silently
discarded `CreateIndexes` failures.

The dev container runs air for hot reload on port 8002. GraphQL playground (Altair) is at `GET /api/v1/graphql` in development mode.

## Architecture

This is a Go backend with a hybrid REST + GraphQL API, backed by MongoDB and Redis.

**Module:** `github.com/logoscore/logos-core/core` (Go 1.25, code lives in `core/`)

### Request Flow

```
HTTP Request
  → Gin middleware (recovery → CORS → logger)
  → Public routes: /enroll, /login, /login/refresh, /status,
                   /auth/oidc/login, /auth/oidc/callback (only when OIDC_ENABLED)
  → JWTAuth middleware (bearer token validation)
  → Protected routes:
      REST: /login/me, /logout
      GraphQL: POST /graphql → gqlgen → @hasPermission directive → entity resolver
```

### Key Packages (`core/pkg/`)

| Package | Role |
|---------|------|
| `app/` | App struct wires all dependencies; router defines all routes |
| `auth/` | JWT + refresh token generation/validation, Redis-backed token store |
| `auth/permissions/` | RBAC role definitions (admin, user, module_developer) and permission constants |
| `auth/oidc/` | OpenID Connect relying party: discovery, code exchange + PKCE, ID token verification, claim → role mapping, sealed handshake cookie. `oidctest/` is an in-process fake provider for tests |
| `controller/` | REST handlers (auth, enroll, status) |
| `graphql/` | gqlgen wiring, schema, generated code, context utils (`gqlctx`) |
| `resolver/` | GraphQL business logic, entity-scoped (user, operation) |
| `repository/` | MongoDB data access via qmgo ODM |
| `database/` | qmgo connection + `Database`/`Collection` proxies; index setup and startup verification (`indexes.go`) |
| `models/` | Domain structs with qmgo's `DefaultField` for timestamps |
| `middleware/` | JWT auth, RBAC, CORS, request logging, panic recovery |
| `cache/` | Redis cache with noop fallback |
| `environment/` | Viper-based config from `.env` |
| `logger/` | Zap structured logging; use `logger.From(ctx)` in request-scoped code |
| `composites/` | Composite commands' tasks (docs: contracts/task-outsourcing): one `factory.compose` call at a time per task over the RPC client, the task's record (ctx, ends not heard, waiting subtasks, timer, the call out) kept in its document (`models.MinionComposite`, state `COMPOSING` while it waits in core), subtasks and the own op queued through the task resolver's checks (`Queuer`), a reverse-call reply held for a decision (`Hold`), the factory's links under `/api/factory/tasks/` |
| `factorycommands/` | Factory commands' tasks (docs: contracts/factory-commands): commands a factory runs itself, listed in every session by the task resolver (`commandsOf`, `queueFactory`), state `FACTORY` until they end (`models.MinionFactoryRun`). Offered as builds are (`factory.command`: claimed under a lease, marked offered before the call, busy or silent instances pass it on, the fewest-loaded first, again every 2 s while none takes it), with the session and its build as the call's records (`records.go`: the build's `factory.build` request byte for byte); reports on `logos.core.rpc` (`factory.command.output` kept once per seq, `.result` with data inline or as a file, its files adopted as the task's, which `MinionTask.files` lists); stops and give-ups (instance gone, 10 minutes without a report) send `factory.command.cancel`. Its links share `/api/factory/tasks/` with composites (`app.taskTransfers` sends a task's files to the service that runs it), plus `/artifact` and `/build-files/` |
| `distribution/` | File distribution's delivery (docs: contracts/file-distribution): tells each channel instance that declares distribution (`Module.Distribution`, taken at register by `lifecycle`, which calls `Registered`) which of the groups' strategies naming it (`models.DistributionStrategy.Channel`) are active and have a file there to give, each by its id and params alone (never its files) (resolved over the instance's defaults): `distribution.sync` (all of them) after it registers, at start, every 10 minutes and after a failed call (1 s doubling to 5 min, on a timer); `distribution.update` (those that came to serve or changed params, whole; the ids of those that stopped) when a change `operationfiles` reports (`Changed`; `ResyncAll` for a group's or an operation's delete) changes the set. Core keeps what it last told each instance (ids, params, ends; unknown after a failure, so a sync follows), weighs each change against it (a download that leaves some, an end moved but still ahead, a rename: nothing sent), and keeps a timer at the nearest end among them, which takes that strategy out. One call at a time per instance, what changes meanwhile in the next, read at send time; what is pending and what each instance was told live in memory, the start's sync puts right what a stop lost. The strategies, their checks against the instance's declaration, and the fetches are `operationfiles/strategies.go`. A change of a strategy is a patch (`StrategyPatch`, GraphQL `DistributionStrategyPatch`: what it sets alone, checked; what it leaves stays, so a change never puts back downloads granted since it was read), and `addDistributionStrategyFiles` / `removeDistributionStrategyFiles` change some of its files (`AddStrategyFiles`, `RemoveStrategyFiles`: one write, kept files keep their grants, one file kept at least); all through `patchStrategy`, read and written again while its revision moves. A strategy belongs to a group and holds 1 to 1000 of its files in order (`Files`, each with its `Grants`), core picking the file of each grant by its `Rolling` (`IN_TURN`, `RANDOM`, `LEAST_DOWNLOADED`, `SEQUENTIAL` with `PerFile`: `models.DistributionStrategy.Pick`); a file deleted or moved out leaves the strategies that held it (`RemoveFile`), one left with none stays, flagged; strategies go with their group. A strategy's rules (`models/distribution_rules.go`: up to 32, ALL or ANY; a path into the recipient's details as the records write them, or `address`; text ops case aside, RE2 `MATCHES`, `PRESENT`, `IN_NETWORK` CIDRs, each with a `NOT_` form) are checked on each fetch after its state and before its file (`RulesHold` over `RecipientFields`): a recipient that does not meet them is refused `RULES`, the record's `ReasonDetail` naming the rule; the channel never sees them. The Distributions pages stay live by `operationFileChanged`, each event saying what changed in its group (`Change`: FILES, STRATEGIES, RECORDS for a fetch decided), sent by `streamLatest` keyed by group and change so a burst of downloads is one event; the web app refetches only what that change touched (`refreshKeysFor`, coalesced, never cancelling), and `distributionChannelChanged` (any member; channels' lifecycle, no heartbeats) refreshes what strategies show of their channel. `distribution.fetch` on logos.core.rpc (`HandleFetch`: the source instance must be registered and declare distribution, the strategy name it and have a file there; the file is picked from the strategy as read and `TakeDownload` is one conditional `$inc` that holds only while its `Revision` is the one read (every write of a strategy moves it; a lost race picks again, 8 tries), so two fetches never take the last download or a share twice; a refusal is `not_found` whatever the strategy's state, and only the download that uses it up (its last, or a sequence's last share) tells the notifier; every decision about a strategy core has is recorded, `models.DistributionRecord` in `distribution_records`, with the file a grant gave (a refusal names none), the fetch's recipient (its details in the channel's own structure, as a log line's attrs), the asking instance's kind and a refusal's reason, and a `search_text` each word of a search must be in (`models.AttrPairsText` writes the details as the web app's `components/structured/attrs.ts` does, both held to `models/testdata/attr-pairs.json`; the group page shows them with the Logs tab's pieces, `components/structured`), kept with the strategy's group: a grant's moved with its file, removed with the group or the operation; listed by `distributionRecords` (of some outcome, files, channel instances, searched), the group page's lower half, its file and channel filters offering what `distributionRecordFacets` says the group's records name, each with its count), granted with a link signed by `builds.Links` (the composite tasks' key) to `GET /api/channel/distribution/:strategy/:file` (`controller.DistributionFile`, ranges, 10 minutes; nginx and the Helm chart give it its own unbuffered route) |
| `storage/` | The admins' Storage page (storage.graphql, `storage:read` / `storage:manage`): the object store core keeps its files in. Once a minute it reads SeaweedFS's master (`SEAWEEDFS_MASTER_URL`: `/dir/status` for the volume slots and each bucket's writable volumes, `/vol/status` for every volume by collection, `/cluster/status`, each volume server's `/status` for its disks) and sums core's records of what it keeps in each bucket (`repository.IStorageUsageRepository`: minion files, recordings, build files and artifacts, wiki attachments, skill versions, by operation and kind) into a snapshot it serves, with warnings of what makes writes fail (no free slot, a bucket with no writable volume, a full disk). Two actions, kept as `storage_actions` (one running per action and bucket): reclaim (`reclaim.go`: core compacts the volumes one at a time, the most deleted first, through the master's gRPC, `masterrpc.go`: `VacuumVolume` with a volume id, its three small requests encoded by hand rather than importing SeaweedFS's module; SeaweedFS's own vacuum paused meanwhile, `DisableVacuum`/`EnableVacuum`, as its pass holds the master's one vacuum lock and makes core's calls do nothing; each volume read live on its volume server's `/status` before and after, compacted when its `CompactRevision` moved; `SEAWEEDFS_MASTER_GRPC`, default the master URL's port plus 10000) and grow (`/vol/grow`, a volume for a bucket). A reclaim and a cleanup run with no time limit, keep their progress (step, a reclaim's volumes) as they go, and stop before their next step when an admin cancels them (`cancelStorageAction`; the run's stop, or its record's `cancel_requested_at`). And retention cleanups of recordings alone (`retention.go`, docs: Storage): an admin's (`cleanUpStorage`, previewed by `storageCleanupPreview`) or the retention policy's (`storage_retention`, one for every operation, off until an admin turns it on; due a day after its last cleanup began, an hour after one that failed ended; looked at every 10 minutes and when turned on). A cleanup is a storage action too: one at a time, 50 recordings a batch, 6 hours at most. It takes recordings that ended its age ago or more, holding something, not being converted, their task not marked important (`recording_repository.go` `ToClean`, a `$lookup` on `minion_tasks.important_at`); each is marked first (`cleaned_at`, which keeps the converter off it), then its files deleted (`pkg/recordings/cleanup.go`), the mark taken off again when the store keeps them. A bucket is a collection of the same name; collection "" is SeaweedFS's own |

### GraphQL

- Schema: `core/pkg/graphql/schema/schema.graphql`
- Config: `core/pkg/graphql/gqlgen.yml`
- Generated code: `core/pkg/graphql/generated/` and `core/pkg/graphql/model/` — **do not edit**
- Resolver stubs: `core/pkg/graphql/resolver/schema.resolvers.go` — **auto-generated, delegates to entity resolvers**
- Business logic: `core/pkg/resolver/` — entity-scoped resolvers (UserResolver, OperationResolver)
- Authorization: `@hasPermission(permission: "...")` directive on schema fields, implemented in `graphql/resolver/directive.go`

After editing `schema.graphql`, run `make gqlgen` to regenerate.

### Auth Model

- **Mongo `sessions` is an insert-once creation log.** One row per login: `{session_id, user_id, ip, user_agent, browser, os, device, createAt}`. The collection is never updated and never deleted by the app. It is the audit trail of who authenticated, when, from where. Mongo plays *no* role in authorization.
- **Redis is the single source of truth for *active* authorization.** Two structures, both with native TTL = `AUTH_REFRESH_TTL` (default 7d):
  - `refresh:<uid>:<hash>` — STRING `"<session_id>|<last_activity_unix>"`
  - `session_index:<uid>` — SET of live token keys for that user
- Login mints a refresh token of the form `<user_id>.<random>`, hashes it (SHA-256), inserts the Mongo row, then writes the Redis key + index entry via a single Lua script. Login also mints the access JWT (TTL from `AUTH_ACCESS_TTL`, default 15m).
- **Rotation = single Lua CAS** in Redis (`redis_token_store.go:rotateScriptSrc`). The script GETs the old key, parses the embedded session_id (stable across rotations), writes the new key with refreshed `last_activity_unix`, updates the index, deletes the old key — all atomic. NOTFOUND is the loser-of-race / replay signal: clear cookies, return 401, no Mongo write. Concurrent rotations across pods are linearizable.
- **Refresh re-reads the user from Mongo** to mint the new access JWT with current roles/username. One Mongo read per refresh (~every 15min per user) keeps role-revocation latency at one access-TTL window.
- **Expiration = native Redis TTL.** No sweeper, no expiry queue, no background goroutine, no audit on termination. The key just vanishes when its TTL hits.
- **Logout / revoke**: SMEMBERS the user index → MGET to find the token key whose value carries the target session_id → delete via Lua. No Mongo writes.
- **AdminRevokeSession** by id: Mongo `findByID` to learn `user_id`, then the same delete-by-session_id flow.
- **Status / lastActivityAt are derived fields.** The resolver pages Mongo rows and decorates each one with `is_active=true` (and `last_activity_at` from Redis) iff a corresponding Redis entry exists. Inactive sessions render `last_activity_at = null`. `models.Session.Status` and `LastActivityAt` are bson `-` (never persisted).
- **GraphQL `activeOnly: true`** path: ListByUser from Redis to get live session_ids, then `find({session_id: $in})` in Mongo. Bounded by the active set size.
- **CSRF**: stateless double-submit. Login/refresh sets a non-httpOnly `csrf_token` cookie; the SPA echoes it in `X-CSRF-Token` on every state-changing request; `pkg/middleware/csrf.go` enforces. Defense in depth on top of `SameSite=Strict` (prod). `/login` and `/enroll` are exempt.
- **No max-sessions enforcement.** Unlimited sessions per user.
- **No termination reasons.** Anyone needing per-termination detail subscribes to the event bus (`SessionTerminatedEvent` carries the reason string).
- **Mongo `sessions` retention**: unbounded, no TTL. Revisit when it becomes a problem.
- First admin created via `/api/v1/enroll` (not env vars).
- Three roles: `admin` (wildcard), `user` (read + update own profile, take part in operations), `module_developer` (a user's permissions and every `module:*` one: the Modules page and module management, nothing else of an admin's).

### OIDC / single sign-on (optional)

- Off unless `OIDC_ENABLED=true`. Any discovery-compliant provider; Keycloak is the reference (`make sso` starts a dev instance with realm import from `deploy/keycloak/`). Full design: `docs/oidc-auth-design.md`.
- **SSO only changes authentication.** `GET /auth/oidc/login` seals `{state, nonce, pkce_verifier, return_to}` into an AES-GCM httpOnly cookie (`oidc_handshake`, 10 min, key derived from `JWT_SECRET_KEY` with the `oidc-handshake` label) and redirects to the provider. `GET /auth/oidc/callback` opens + clears the cookie, checks state, exchanges the code with PKCE, verifies the ID token and nonce, merges `/userinfo` claims, then calls the same `IssueSession` as password login. From there the session is a normal Logos session (Redis refresh, CSRF, `/login/me`).
- **Provisioning is JIT**: accounts are keyed by `(oidc.issuer, oidc.subject)` (partial unique index). Roles come from `OIDC_ROLES_CLAIM` through `OIDC_ROLE_MAPPING` → `OIDC_DEFAULT_ROLES`, validated at boot, and are **re-synced on every SSO login** (provider is source of truth; local role edits last until then). No mapped role and no default → login denied.
- SSO accounts have `auth_source=oidc`, no password; `POST /login`, `updateUser.password/username` and `updateOwnProfile.password/username` refuse them. `AUTH_LOCAL_LOGIN_ENABLED=false` hides the password form (403 on `/login`) and is only accepted together with OIDC. `/enroll` is unaffected.
- Provider tokens are never stored. Provider outage at boot is non-fatal: `/status.oidc.unavailable_reason` is set, the SPA disables the SSO button, discovery retries on the next attempt.
- Nothing URL-shaped is configured on our side: `redirect_uri` is derived per request (`oidc.RedirectURI`: scheme/host from `X-Forwarded-*` or the request, fixed path `/api/v1/auth/oidc/callback`) and sealed into the handshake so the token exchange repeats it. The post-login origin is the `Referer` origin when it is in `CORS_ALLOWED_ORIGINS`, else the API origin (`oidc.SPAOrigin`). Register `<public origin>/api/v1/auth/oidc/callback` at the provider.
- Callback failures redirect to `<spa origin>/login?error=sso_*` (codes in `controller/oidc_controller.go`, messages in `frontend/src/lib/sso-errors.ts`); details only in the server log.
- `/status` also returns `local_login_enabled` and `oidc{enabled, display_name, login_url, unavailable_reason}`; `login_url` is relative to the `/api/v1` base the SPA already prefixes.

### One core instance

Core runs as a single process (the Helm chart pins `core.replicaCount: 1`):
the event bus that feeds GraphQL subscriptions is in process, and so will be
minions' persistent connections. Scaling out is not built; keep it a
contained change (docs: Architecture, "One core instance"):

1. MongoDB and Redis hold the truth; memory only caches.
2. Every push to a minion connection goes through one interface (send to a
   session), never a socket held directly by its caller.
3. A periodic job must be safe to run in two processes at once (a
   conditional update, or a lease like the build scheduler's).

### Dependency Injection

`App` in `app/app.go` constructs all services and passes them explicitly — no global singletons. Repositories, auth provider, cache, and logger are composed at startup and threaded through controllers/resolvers.

### Interface Contracts

All major components are interface-based: `IAuthProvider`, `IUserRepository`, `IOperationRepository`, `Database`, `Collection`, `Cache`, `TokenStore`, `IUserResolver`, `IOperationResolver`. New implementations must satisfy these interfaces.

**Indexes are declared per repository and verified at startup.** A constructor
calls `db.EnsureIndexes(ctx, collection, models)` rather than
`coll.CreateIndexes`. `EnsureIndexes` returns nothing on purpose: constructors
are single-value, and an error return would just be dropped at every call site
— which is the bug it replaced. Failures are recorded on the `Database` and
`NewApp` drains them via `IndexSetupErr()`, refusing to boot. A failed index
build is fatal because Mongo answers the query anyway, by scanning the
collection: the service looks healthy and just gets slower as data grows. The
usual cause is a changed definition rejected with `IndexOptionsConflict`, which
needs a deliberate drop or migration. See `pkg/database/indexes.go`.

### Per-request caches

Two request-scoped caches accelerate list and tree queries, and **"request"
means one GraphQL operation, not one HTTP request**:

- `gqlctx.WithOperationMemo` / `gqlctx.LoadOperation` — almost every resolver
  authorizes against its operation, and a list response does so once per row,
  all fetching the same document. Authorize through `LoadOperation`, not
  `operationRepo.FindByID`, or the fetch is not shared. The exception is a
  re-read after a write (`operation_resolver.go` does this): the memo would
  return the pre-write copy, so those stay on `FindByID`.
- `resolver.WikiTreeLoader` — lets a tree query hand precomputed `childCount`
  and ancestor values to the per-document field resolvers.

Both are attached by the `AroundOperations` hook in `graphql/handler.go`, not by
the Gin handler. The same handler serves `POST /graphql` and `GET /graphql/ws`,
and a WebSocket request context lives as long as the socket — anything cached
there would be shared by every operation on that connection for hours.
Subscriptions are deliberately excluded for the same reason: they are
long-lived and must re-authorize per event against live reads, or a membership
revocation would never reach a connected client. REST gets the memo from
`middleware.OperationMemo()`, mounted on the wiki group only — not `v1`, which
would sweep in `/graphql/ws`.
