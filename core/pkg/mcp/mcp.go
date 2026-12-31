// Package mcp exposes Logos's knowledge layer to AI agents over the Model
// Context Protocol, at POST /api/v1/mcp.
//
// # Shape
//
// The tool surface is hand-written, not generated from the GraphQL schema.
// The schema has ~570 fields; turning those into ~200 tools would wreck a
// model's ability to pick the right one and would freeze internal resolver
// names as a public agent contract. Instead there are roughly twenty
// task-shaped tools ("find_machines", "add_wiki_section") that call the same
// resolver interfaces the GraphQL layer calls, in-process. No HTTP hop, no
// token forwarding, and authorization stays exactly where it already lives.
//
// # Boundaries
//
// Two properties are enforced structurally rather than by remembering:
//
//   - Agent keys authenticate only here. Every other route under /api/v1 sits
//     below middleware.RequireHuman and refuses them, so the agent cannot
//     reach past the tools in this package even though its key resolves to a
//     real user.
//   - Authority only narrows. The context this package builds carries the
//     owner's identity plus the key's ceiling, and
//     authorization.AuthorizeOperationRole intersects the two on every call.
//
// # Scope
//
// The operation's records (wiki, tasks, machines, credentials, hashes and the
// timeline), its minion sessions with their tasks and files, what builds a
// minion (channel endpoints, builds, their files and artifacts, minion
// targets), and the files it keeps with the distribution strategies that
// hand them out. Module management, users and keys stay off it.
// Channels are deliberately plaintext-blind; this package
// must not become the way around that.
package mcp

import (
	"context"
	"io"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/logoscore/logos-core/core/pkg/skills"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	"go.uber.org/zap"
)

// serverName and serverVersion identify this server to MCP clients.
const (
	serverName    = "logos"
	serverVersion = "0.1.0"
)

// FileIngestor attaches bytes to a wiki document. Satisfied by
// *controller.WikiFileController — declared here as the one method this
// package needs rather than taking the controller, which would drag the HTTP
// layer into the tool surface.
type FileIngestor interface {
	IngestFile(
		ctx context.Context,
		doc *models.WikiDocument,
		uploaderID uuid.UUID,
		body io.Reader,
		filename string,
		declaredContentType string,
	) (*models.WikiFile, *wiki.IngestError)
}

// BuildBytes is the byte side of builds, which the build resolver does not
// carry: a build file's upload and a finished artifact's bytes. Satisfied by
// *builds.Service, which authorizes nothing: the handler does, against the
// operation the file goes to or the build is in.
type BuildBytes interface {
	UploadFile(ctx context.Context, op uuid.UUID, name, mediaType string, body io.Reader, size int64, actor models.ModuleActor) (*models.BuildFile, error)
	OpenArtifact(ctx context.Context, buildID string) (io.ReadCloser, *models.Build, error)
}

// OperationFileBytes is the side of the operation's kept files the file
// resolver does not carry: a file's record and bytes, an upload, and a
// strategy's record (to find the operation a change is in). Satisfied by
// *operationfiles.Service, which authorizes nothing: the handler does,
// against the operation the file or strategy is in.
type OperationFileBytes interface {
	MaxSize() int64
	Get(ctx context.Context, fileID uuid.UUID) (*models.OperationFile, error)
	Open(ctx context.Context, f *models.OperationFile) (io.ReadCloser, error)
	Put(ctx context.Context, operationID uuid.UUID, target operationfiles.Target, by models.ModuleActor, name string, body io.Reader) (*models.OperationFile, error)
	Strategy(ctx context.Context, strategyID uuid.UUID) (*models.DistributionStrategy, error)
}

// Deps is everything the tool layer needs. Resolvers rather than repositories
// wherever one exists: they already carry the authorization checks, input
// validation and event publishing that the GraphQL surface relies on, and
// duplicating that here is how the two surfaces would drift apart.
type Deps struct {
	Machines    resolver.IMachineResolver
	Credentials resolver.ICredentialResolver
	Hashes      resolver.IHashResolver
	Tasks       resolver.ITaskResolver
	WikiDocs    resolver.IWikiDocumentResolver
	Timeline    resolver.ITimelineResolver
	// Endpoints are the operation's channel endpoints (find_endpoints,
	// get_endpoint, create_endpoint, update_endpoint) and the channel kinds
	// their values follow.
	Endpoints resolver.IChannelEndpointResolver
	// Builds are the operation's builds: read by any key; queued, cancelled,
	// described and deleted by one that allows writes.
	Builds resolver.IBuildResolver
	// BuildBytes serves POST /api/v1/mcp/build-files and GET
	// /api/v1/mcp/builds/:id/artifact. BuildFileMaxSize caps one uploaded
	// file before its bytes are read; zero leaves the limit to the builds
	// service, which refuses the file as a 422.
	BuildBytes       BuildBytes
	BuildFileMaxSize int64
	// MinionTargets are where core reaches the minions it calls (docs:
	// contracts/channel-core-connections, targets): read by any key, and
	// changed by one that allows writes (remove, disconnect) and commands
	// (add, update, check, connect: each makes core call the target).
	MinionTargets resolver.IMinionTargetResolver
	// OperationFiles are the files the operation keeps, in groups, and the
	// distribution strategies that hand them out: read by any key, kept and
	// set by one that allows writes. OperationFileBytes serves
	// POST /api/v1/mcp/operation-files and GET /api/v1/mcp/operation-files/:id,
	// and reads a file's bytes.
	OperationFiles     resolver.IOperationFileResolver
	OperationFileBytes OperationFileBytes
	// MinionSessions are the operation's minion sessions (find_sessions,
	// get_session, set_session_description); MinionConnections says which
	// have a persistent connection open (minionsync).
	MinionSessions resolver.IMinionSessionResolver
	// MinionTasks are sessions' tasks: read, and given or stopped by a key
	// that allows commands.
	MinionTasks resolver.IMinionTaskResolver
	// MinionFiles are the files minions sent core (read, copied to a page)
	// and the task files kept for them.
	MinionFiles MinionFiles
	// MinionFileMaxSize caps a task file POST /api/v1/mcp/minion-files takes,
	// before its bytes are read (MINION_FILE_MAX_SIZE); zero leaves it to the
	// minion files service alone.
	MinionFileMaxSize int64
	// Recordings are the terminals' and desktops' recordings' files.
	Recordings        Recordings
	MinionConnections interface{ Connected(session uuid.UUID) bool }

	// Repositories used where no resolver method fits: listing the operations
	// a user belongs to, attachments, and the audit trail. Wiki bodies do not
	// go through a repository at all — see Hocuspocus below.
	OperationRepo   repository.IOperationRepository
	WikiFileRepo    repository.IWikiFileRepository
	AgentActionRepo repository.IAgentActionRepository
	// WikiDocRepo and CredentialRepo serve the projected reads — titles,
	// tree summaries, counts — that no resolver method offers without also
	// loading bodies or secrets. Authorization for these calls is done here
	// (scopedOperation / loadTaskInScope) before the repository is touched.
	WikiDocRepo    repository.IWikiDocumentRepository
	CredentialRepo repository.ICredentialRepository
	// UserRepo records skill downloads against the operator who made them.
	// Nothing in the tool surface touches it; it exists for the one human
	// endpoint this package mounts. Nil disables the recording.
	UserRepo repository.IUserRepository
	// Files attaches bytes to a wiki page. The same ingest path the browser
	// upload uses, so an agent's attachment is indistinguishable from a
	// person's — same size cap, same type sniffing, same deny-list.
	Files FileIngestor
	// Images places bytes on a wiki page as an inline image, the way a
	// pasted screenshot is: decoded, re-encoded, dimensions recorded.
	Images ImageIngestor

	// Skills is the community skill registry: shared agent working methods
	// that operators publish to each other. Not operation data, so nothing
	// here is scoped to an engagement; the authorization that matters is that
	// only the operator who claimed a name publishes new versions of it.
	Skills *skills.Service

	Cache cache.Cache
	// Blobs is where attachment bytes live. Read-only from here: an agent can
	// look at what is attached to a page, not add to or remove from it.
	Blobs blob.ObjectStore
	// Hocuspocus is the write path for wiki bodies, not just a converter —
	// edits are applied as Y.js transactions on the live document so they
	// merge with whatever the operator is doing rather than overwriting it.
	Hocuspocus *wiki.HocuspocusClient
	Bus        eventbus.IEventBus
	Logger     *zap.Logger

	// Per-agent-key ceilings, per minute. Zero uses the defaults in
	// ratelimit.go; negative disables that limit entirely.
	CallsPerMinute  int
	WritesPerMinute int
}
