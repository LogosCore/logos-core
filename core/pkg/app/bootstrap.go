package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/logoscore/logos-core/core/pkg/auth"
	"github.com/logoscore/logos-core/core/pkg/auth/oidc"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/channelendpoints"
	"github.com/logoscore/logos-core/core/pkg/controller"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/environment"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/events"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/skills"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	"github.com/logoscore/logos-core/core/pkg/wikitransfer"
	"github.com/logoscore/logos-core/core/pkg/wikitransfer/bundle"
	"github.com/logoscore/logos-core/core/pkg/wikitransfer/htmlbundle"
	transferjob "github.com/logoscore/logos-core/core/pkg/wikitransfer/job"
	transfermd "github.com/logoscore/logos-core/core/pkg/wikitransfer/markdown"

	"go.uber.org/zap"
)

// Startup, in the order it has to happen.
//
// These are the stages NewApp runs through. The split is by subsystem, and the
// sequence between them is load-bearing: repositories declare their indexes as
// they are built, the cache has to exist before the agent-key repository is
// wrapped with it, the event bus has to exist before anything that publishes
// on it, and the Hocuspocus client before the pipeline that writes through it.
// Each stage takes what it needs explicitly, so the order is visible in the
// call site rather than implied by a hundred lines of local variables.

// infrastructure is the storage layer: the database, every repository built on
// it, and the cache.
type infrastructure struct {
	db    database.Database
	repos *Repositories
	cache cache.Cache
}

// newInfrastructure connects the database, builds the repositories, verifies
// their indexes, and attaches the cache.
func newInfrastructure(ctx context.Context, e *environment.EnvironmentSettings, l *zap.Logger) (*infrastructure, error) {
	db, err := database.NewDatabase(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	repos := &Repositories{
		User:                 repository.NewUserRepository(db),
		UserPreferences:      repository.NewUserPreferencesRepository(db),
		Operation:            repository.NewOperationRepository(db),
		Session:              repository.NewSessionRepository(db),
		WikiDocument:         repository.NewWikiDocumentRepository(db),
		WikiDocumentBackup:   repository.NewWikiDocumentBackupRepository(db),
		WikiDocumentVisit:    repository.NewWikiDocumentVisitRepository(db),
		WikiImage:            repository.NewWikiImageRepository(db),
		WikiFile:             repository.NewWikiFileRepository(db),
		WikiTransferJob:      repository.NewWikiTransferJobRepository(db),
		Skill:                repository.NewSkillRepository(db),
		SkillSubscription:    repository.NewSkillSubscriptionRepository(db),
		Credential:           repository.NewCredentialRepository(db),
		Hash:                 repository.NewHashRepository(db),
		Machine:              repository.NewMachineRepository(db),
		Task:                 repository.NewTaskRepository(db),
		OperationEvent:       repository.NewOperationEventRepository(db),
		APIKey:               repository.NewAPIKeyRepository(db),
		AgentKey:             repository.NewAgentKeyRepository(db), // wrapped with auth-cache eviction below
		AgentAction:          repository.NewAgentActionRepository(db),
		ModuleRegistry:       repository.NewModuleRegistryRepository(db),
		ModuleCredential:     repository.NewModuleCredentialRepository(db),
		ModuleConfig:         repository.NewModuleConfigRepository(db),
		ModuleConfigChange:   repository.NewModuleConfigChangeRepository(db),
		ModuleInvocation:     repository.NewModuleActionInvocationRepository(db),
		ChannelEndpoint:      repository.NewChannelEndpointRepository(db),
		BuildFile:            repository.NewBuildFileRepository(db),
		Build:                repository.NewBuildRepository(db),
		BuildLog:             repository.NewBuildLogRepository(db),
		BuildRecipe:          repository.NewBuildRecipeRepository(db),
		Minion:               repository.NewMinionRepository(db),
		MinionStaging:        repository.NewMinionStagingRepository(db),
		MinionSession:        repository.NewMinionSessionRepository(db),
		MinionTarget:         repository.NewMinionTargetRepository(db),
		MinionReservation:    repository.NewMinionSessionReservationRepository(db),
		MinionMark:           repository.NewMinionSessionMarkRepository(db),
		MinionProcessMark:    repository.NewMinionProcessMarkRepository(db),
		MinionFolder:         repository.NewMinionSessionFolderRepository(db),
		MinionTask:           repository.NewMinionTaskRepository(db),
		MinionTaskEvent:      repository.NewMinionTaskEventRepository(db),
		MinionFile:           repository.NewMinionFileRepository(db),
		OperationFile:        repository.NewOperationFileRepository(db),
		OperationFileGroup:   repository.NewOperationFileGroupRepository(db),
		DistributionStrategy: repository.NewDistributionStrategyRepository(db),
		DistributionRecord:   repository.NewDistributionRecordRepository(db),
		Recording:            repository.NewRecordingRepository(db),
		FsEntry:              repository.NewFsEntryRepository(db),
		RegEntry:             repository.NewRegEntryRepository(db),
		MinionFeedback:       repository.NewMinionFeedbackRepository(db),
		MinionIdentity:       repository.NewMinionIdentityRepository(db),
		MinionSessionSpan:    repository.NewMinionSessionSpanRepository(db),
		OperationalPort:      repository.NewOperationalPortRepository(db),
		PortMemory:           repository.NewOperationalPortMemoryRepository(db),
		MinionListener:       repository.NewMinionListenerRepository(db),
		VPNTunnel:            repository.NewVPNTunnelRepository(db),
		VPNKey:               repository.NewVPNKeyRepository(db),
		FsListing:            repository.NewFsListingRepository(db),
		RegListing:           repository.NewRegListingRepository(db),
		StorageAction:        repository.NewStorageActionRepository(db),
		StorageUsage:         repository.NewStorageUsageRepository(db),
		StorageRetention:     repository.NewStorageRetentionRepository(db),
	}

	// Every repository above declared its indexes as it was built. A failed
	// build is fatal: Mongo would still answer every query, by scanning the
	// collection, so the service would come up healthy and simply get slower
	// as the data grows. The usual cause is a changed index definition that
	// needs a deliberate drop or migration — see database/indexes.go.
	if err := db.IndexSetupErr(); err != nil {
		l.Error("database index setup failed; refusing to start with unindexed collections",
			zap.Error(err))
		return nil, fmt.Errorf("database index setup failed: %w", err)
	}

	// Cache: a noop fallback is acceptable, since nothing here is a source of
	// truth.
	c, err := cache.NewRedisCache(ctx, cache.RedisConfig{
		Host:         e.RedisHost,
		Port:         e.RedisPort,
		Password:     e.RedisPassword,
		CacheEnabled: e.CacheEnabled,
		Logger:       l,
	})
	if err != nil {
		l.Warn("Failed to initialize Redis cache, continuing without cache", zap.Error(err))
		c = cache.NewNoopCache()
	}

	// Agent-key auth is cached per key for a short TTL; every key mutation
	// must evict that entry, so the repository is wrapped once the cache
	// exists.
	repos.AgentKey = repository.NewAgentKeyRepositoryWithAuthCache(repos.AgentKey, c)
	// Personal API keys likewise, and a change to a key's owner evicts it
	// too (the key acts as its owner now).
	repos.APIKey = repository.NewAPIKeyRepositoryWithAuthCache(repos.APIKey, c)
	repos.User = repository.NewUserRepositoryEvictingAPIKeys(repos.User, repos.APIKey, c)

	return &infrastructure{db: db, repos: repos, cache: c}, nil
}

// authStack is everything needed to issue and validate a session.
type authStack struct {
	cfg        authConfig
	provider   auth.IAuthProvider
	tokenStore auth.TokenStore
	// oidc is nil when OIDC_ENABLED=false. When set, discovery may still have
	// failed — the provider reports that through Status() and retries on the
	// next login attempt.
	oidc *oidc.LazyProvider
}

// newAuthStack derives the encryption keys, opens the token store, and — if
// SSO is enabled — attempts provider discovery.
func newAuthStack(ctx context.Context, e *environment.EnvironmentSettings, l *zap.Logger) (*authStack, error) {
	// The AES-256 key for encrypting grace shadow payloads, used by both the
	// token store and the auth controller.
	graceKey := auth.DeriveGraceKey(e.JWTSecretKey)

	// Failure is fatal: auth requires durable session storage.
	tokenStore, err := auth.NewRedisTokenStore(ctx, auth.RedisTokenStoreConfig{
		Host:               e.RedisHost,
		Port:               e.RedisPort,
		Password:           e.RedisPassword,
		DB:                 1,
		Logger:             l,
		GraceEncryptionKey: graceKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize token store (required): %w", err)
	}

	// All values come from environment. Devs who want short TTLs to exercise
	// refresh paths set AUTH_ACCESS_TTL in their compose.
	cfg := authConfig{
		accessTTL:         e.AuthAccessTTL,
		refreshTTL:        e.AuthRefreshTTL,
		refreshGraceTTL:   e.AuthRefreshGraceTTL,
		graceKey:          graceKey,
		csrfEnabled:       e.AuthCSRFEnabled,
		localLoginEnabled: e.AuthLocalLoginEnabled,
		oidcHandshakeKey:  auth.DeriveKey(e.JWTSecretKey, "oidc-handshake"),
	}

	stack := &authStack{
		cfg:        cfg,
		provider:   auth.NewAuthProvider(e.JWTSecretKey, cfg.accessTTL),
		tokenStore: tokenStore,
	}

	// Optional single sign-on. Discovery failure is logged, not fatal: an
	// identity-provider outage must not take the local break-glass login down
	// with it. The wrapper retries discovery on the next SSO attempt.
	if e.OIDC.Enabled {
		discoverCtx, cancel := context.WithTimeout(ctx, e.OIDC.HTTPTimeout)
		provider, err := oidc.NewLazyProvider(discoverCtx, oidcConfigFromEnv(e))
		cancel()
		if err != nil {
			l.Error("oidc: discovery failed at startup; SSO unavailable until it succeeds",
				zap.String("issuer", e.OIDC.IssuerURL), zap.Error(err))
		} else {
			l.Info("oidc: provider discovered", zap.String("issuer", e.OIDC.IssuerURL))
		}
		stack.oidc = provider
	}

	return stack, nil
}

// wikiStack is the wiki feature set: live collaboration, backups, attachment
// storage with its sweepers, and the community skill registry.
type wikiStack struct {
	presence        *wiki.PresenceTracker
	hpClient        *wiki.HocuspocusClient
	backupScheduler *wiki.BackupScheduler
	imageStore      blob.ObjectStore
	imageProcessor  *wiki.ImageProcessor
	imageSweeper    *wiki.ImageSweeper
	fileStore       blob.ObjectStore
	fileSweeper     *wiki.FileSweeper
	backupIndexer   *wiki.BackupReferenceIndexer
	skillService    *skills.Service
}

// newWikiStack opens the three object-storage buckets and builds everything
// that reads or writes them.
func newWikiStack(
	ctx context.Context,
	e *environment.EnvironmentSettings,
	l *zap.Logger,
	repos *Repositories,
	bus eventbus.IEventBus,
) (*wikiStack, error) {
	s := &wikiStack{
		presence: wiki.NewPresenceTracker(l),
		hpClient: wiki.NewHocuspocusClient(e.HocuspocusURL, e.HocuspocusWebhookSecret, l),
	}

	backupInterval, err := time.ParseDuration(e.WikiAutoBackupInterval)
	if err != nil {
		l.Warn("Invalid WIKI_AUTO_BACKUP_INTERVAL, using default 30m", zap.Error(err))
		backupInterval = 30 * time.Minute
	}
	s.backupScheduler = wiki.NewBackupScheduler(repos.WikiDocument, repos.WikiDocumentBackup, l, backupInterval)
	s.backupIndexer = wiki.NewBackupReferenceIndexer(repos.WikiDocumentBackup, s.hpClient, l)

	// Image storage: SeaweedFS S3 gateway. Bucket is created on first run.
	s.imageStore, err = blob.NewS3Store(ctx, blob.S3Config{
		Endpoint:  e.SeaweedFSS3Endpoint,
		AccessKey: e.SeaweedFSS3AccessKey,
		SecretKey: e.SeaweedFSS3SecretKey,
		Bucket:    e.WikiImageBucket,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize wiki image store: %w", err)
	}
	s.imageProcessor = wiki.NewImageProcessor(e.WikiImageMaxDimension)
	s.imageSweeper = wiki.NewImageSweeper(
		repos.WikiDocument, repos.WikiDocumentBackup, repos.WikiImage, s.imageStore, l,
		e.WikiImageSweeperInterval, e.WikiImageSweeperGrace, e.WikiSweeperDryRun,
	)

	// File storage: same gateway, separate bucket so lifecycle policies and
	// retention can be tuned independently from images.
	s.fileStore, err = blob.NewS3Store(ctx, blob.S3Config{
		Endpoint:  e.SeaweedFSS3Endpoint,
		AccessKey: e.SeaweedFSS3AccessKey,
		SecretKey: e.SeaweedFSS3SecretKey,
		Bucket:    e.WikiFileBucket,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize wiki file store: %w", err)
	}
	s.fileSweeper = wiki.NewFileSweeper(
		repos.WikiDocument, repos.WikiDocumentBackup, repos.WikiFile, s.fileStore, l,
		e.WikiFileSweeperInterval, e.WikiFileSweeperGrace, e.WikiSweeperDryRun,
	)

	// Community skill bundles: a third bucket on the same gateway. Separate
	// from the wiki buckets because these are not engagement data and should
	// not share their retention or their sweepers — nothing here is ever
	// garbage collected, since a version somebody installed must stay
	// downloadable.
	skillStore, err := blob.NewS3Store(ctx, blob.S3Config{
		Endpoint:  e.SeaweedFSS3Endpoint,
		AccessKey: e.SeaweedFSS3AccessKey,
		SecretKey: e.SeaweedFSS3SecretKey,
		Bucket:    e.SkillBucket,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize skill store: %w", err)
	}
	s.skillService = skills.NewService(repos.Skill, repos.SkillSubscription, skillStore, e.SkillMaxSize, l).WithEventBus(bus)

	return s, nil
}

// transferStack is the wiki export/import pipeline: one materialiser shared by
// both import formats, one writer per export format, all driven by a
// background runner.
type transferStack struct {
	// The attachment controllers are built here rather than in the router
	// because the pipeline ingests through them — a transfer and a browser
	// upload must take the same path. The router mounts these instances.
	imageCtrl *controller.WikiImageController
	fileCtrl  *controller.WikiFileController
	runner    *transferjob.Runner
}

func newTransferStack(
	e *environment.EnvironmentSettings,
	l *zap.Logger,
	repos *Repositories,
	bus eventbus.IEventBus,
	w *wikiStack,
) *transferStack {
	imageCtrl := controller.NewWikiImageController(
		repos.WikiDocument, repos.WikiImage, repos.Operation,
		w.imageStore, w.imageProcessor, l,
		controller.WikiImageControllerConfig{MaxSize: e.WikiImageMaxSize},
	)
	fileCtrl := controller.NewWikiFileController(
		repos.WikiDocument, repos.WikiFile, repos.Operation,
		w.fileStore, l,
		controller.WikiFileControllerConfig{
			MaxSize:            e.WikiFileMaxSize,
			DeniedContentTypes: e.WikiFileDeniedContentTypes,
		},
	)
	materialiser := wikitransfer.NewMaterialiser(
		repos.WikiDocument, repos.Credential, repos.Machine, repos.Hash,
		controller.NewWikiTransferIngestor(imageCtrl, fileCtrl),
		w.hpClient, bus, l,
	)
	// One renderer for every `.excalidraw` this installation produces: the
	// bundle's readable companion, the markdown zip's scene file, and the
	// editor's Export menu (through the wiki document resolver).
	drawings := wiki.NewDrawingFileRenderer(w.hpClient, repos.WikiImage, w.imageStore)
	bundleWriter := bundle.NewWriter(
		repos.WikiImage, repos.WikiFile, w.imageStore, w.fileStore,
		repos.Machine, repos.Hash, repos.Credential, w.hpClient, drawings, l,
		bundle.Config{InstallationID: e.InstallationID},
	)
	mdExporter := transfermd.NewExporter(
		repos.WikiImage, repos.WikiFile, w.imageStore, w.fileStore,
		repos.WikiDocument, repos.Machine, repos.Hash,
		w.hpClient, drawings, repos.Credential, l, transfermd.Config{},
	)
	htmlExporter := htmlbundle.NewExporter(
		repos.WikiImage, repos.WikiFile, w.imageStore, w.fileStore,
		repos.WikiDocument, repos.Machine, repos.Hash, repos.Task,
		w.hpClient, drawings, repos.Credential, nil, l, htmlbundle.Config{},
	)

	return &transferStack{
		imageCtrl: imageCtrl,
		fileCtrl:  fileCtrl,
		runner: transferjob.NewRunner(
			repos.WikiTransferJob, repos.WikiDocument, repos.Operation, w.fileStore,
			materialiser, bundleWriter, mdExporter, htmlExporter, bus, l,
			transferjob.Config{ArtifactTTL: e.WikiTransferArtifactTTL},
		),
	}
}

// subscribeEventHandlers wires the durable consumers of the event bus.
func subscribeEventHandlers(
	ctx context.Context,
	l *zap.Logger,
	repos *Repositories,
	bus eventbus.IEventBus,
	hpClient *wiki.HocuspocusClient,
) *events.Logger {
	// Persist domain events into operation_events so the Timeline page can
	// render historical activity. New event types are added by appending to
	// events.Logger.Topics(), no further wiring required here.
	eventLogger := events.NewLogger(repos.OperationEvent, repos.Operation, repos.Credential, repos.Hash, bus, l)
	bus.Subscribe(append(eventLogger.Topics(), eventbus.TopicMissed), eventLogger.Handle)

	// Backfill once on first deploy. Idempotent via deterministic event IDs;
	// non-blocking on partial failure so a slow seed never blocks startup.
	if err := eventLogger.BackfillIfEmpty(ctx); err != nil {
		l.Warn("event logger: backfill failed", zap.Error(err))
	}

	runStartupBackfills(ctx, l, repos)

	// Wiki role enforcement. When a user is removed from an operation, or
	// their role changes at all, force-disconnect their active Hocuspocus
	// connections: the next one re-fetches a collab ticket carrying the
	// up-to-date readOnly flag. Cheaper and more correct than trying to mutate
	// the live connection's readOnly state in place.
	disconnect := func(_ context.Context, event eventbus.Event) {
		if p, ok := event.Payload.(eventbus.OperationMemberPayload); ok {
			_ = hpClient.DisconnectUser(context.Background(), p.MemberID, p.OperationID)
		}
	}
	bus.Subscribe([]eventbus.Topic{eventbus.TopicOperationMemberRemoved}, disconnect)
	bus.Subscribe([]eventbus.Topic{eventbus.TopicOperationMemberUpdated}, disconnect)
	return eventLogger
}

// loadBuiltinProcessMarks reads the deployment's built-in process marks
// (docs: core-infrastructure, "Built-in process marks"): none without the
// file, or with an empty one; none, logged as an error, when it does not
// read or is not a JSON array of marks; else the marks that check, each one
// that does not logged and left out. Core starts either way: the marks are
// what process lists show, and nothing else depends on them.
func loadBuiltinProcessMarks(path string, l *zap.Logger) models.BuiltinProcessMarks {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		l.Info("built-in process marks: none, no file", zap.String("path", path))
		return nil
	}
	if err != nil {
		l.Error("built-in process marks: none, the file does not read", zap.String("path", path), zap.Error(err))
		return nil
	}
	marks, skipped, err := models.ParseBuiltinProcessMarks(data)
	if err != nil {
		l.Error("built-in process marks: none, the file is not a JSON array of marks", zap.String("path", path), zap.Error(err))
		return nil
	}
	for _, why := range skipped {
		l.Warn("built-in process marks: a mark left out", zap.String("path", path), zap.String("why", why))
	}
	l.Info("built-in process marks read", zap.String("path", path), zap.Int("marks", len(marks)))
	return marks
}

// runStartupBackfills brings legacy rows up to the current schema. Each is
// idempotent and bounded by the number of rows still missing the field, so
// subsequent boots do no work. A failure is logged, never fatal: a backfill
// that cannot run is a degraded view of old data, not a reason to stay down.
func runStartupBackfills(ctx context.Context, l *zap.Logger, repos *Repositories) {
	// Retire legacy Findings -> Hosts data and backfill Findings -> Machines
	// from existing minion sessions.
	if err := repos.Machine.DropLegacyHosts(ctx); err != nil {
		l.Warn("drop legacy hosts collection failed", zap.Error(err))
	}
	if n, err := repos.WikiDocument.ClearLegacyHostReferences(ctx); err != nil {
		l.Warn("clear legacy wiki host_references failed", zap.Error(err))
	} else if n > 0 {
		l.Info("cleared legacy wiki host_references", zap.Int64("rows", n))
	}
	if n, err := repos.Machine.BackfillFromSessions(ctx); err != nil {
		l.Warn("machines backfill from minion sessions failed", zap.Error(err))
	} else if n > 0 {
		l.Info("machines backfill from minion sessions complete", zap.Int64("rows", n))
	}

	// Stamp done_at on any legacy DONE-stage task that predates the field.
	if n, err := repos.Task.BackfillDoneAt(ctx); err != nil {
		l.Warn("task done_at backfill failed", zap.Error(err))
	} else if n > 0 {
		l.Info("task done_at backfill complete", zap.Int64("rows", n))
	}

	// Drawings render a fixed icon; clear the ones stored before create and
	// update refused them (the SPA's own dialog used to send "Adaptive").
	if n, err := repos.WikiDocument.ClearFixedIcons(ctx); err != nil {
		l.Warn("wiki drawing icon backfill failed", zap.Error(err))
	} else if n > 0 {
		l.Info("wiki drawing icon backfill complete", zap.Int64("rows", n))
	}

	// Give every pre-three-state credential a validity. See BackfillValidity
	// for why a legacy false becomes UNKNOWN.
	if n, err := repos.Credential.BackfillValidity(ctx); err != nil {
		l.Warn("credential validity backfill failed", zap.Error(err))
	} else if n > 0 {
		l.Info("credential validity backfill complete", zap.Int64("rows", n))
	}

	// Rewrite credentials recorded under the old types as the current ones:
	// a password-only PASSWORD as PLAINTEXT, the rest as OTHER. See
	// BackfillCredentialTypes. Until it has run, reads upgrade them as well.
	if plaintext, other, err := repos.Credential.BackfillCredentialTypes(ctx); err != nil {
		l.Warn("credential types backfill failed", zap.Error(err))
	} else if plaintext+other > 0 {
		l.Info("credential types backfill complete",
			zap.Int64("plaintext", plaintext), zap.Int64("other", other))
	}

	// Public ids (repository/public_ids.go): rows from before their
	// collection had one get a UUID (a row an older core writes afterwards
	// gets one when it is read), and finished invocations recorded with a
	// ULID store the UUID they read as.
	for name, backfill := range map[string]func(context.Context) (int64, error){
		"channel endpoint ids":     repos.ChannelEndpoint.BackfillEndpointIDs,
		"module config change ids": repos.ModuleConfigChange.BackfillChangeIDs,
		"module invocation ids":    repos.ModuleInvocation.ConvertLegacyIDs,
		"wiki visit ids":           repos.WikiDocumentVisit.BackfillVisitIDs,
		"API key ids":              repos.APIKey.BackfillAPIKeyIDs,
		// What the list searches read of records' values (models/search_text.go).
		"build search texts":    repos.Build.BackfillSearchText,
		"endpoint search texts": repos.ChannelEndpoint.BackfillSearchText,
		// And a session's tasks, their lines.
		"minion task search texts": repos.MinionTask.BackfillSearchText,
		// Endpoint names were slugs before they were free text.
		"endpoint slugs": repos.ChannelEndpoint.BackfillSlugs,
		// Sessions turned lost after they could turn late.
		"session lost times": repos.MinionSession.BackfillLostAt,
		// Sessions had no description of their own before.
		"session descriptions": repos.MinionSession.BackfillDescriptions,
		// A hello's proc was kept as sent, a path from some agents.
		"session process names": repos.MinionSession.BackfillProcessNames,
		// Sessions now snapshot build schema, commands, pinning and connections.
		"session build snapshots": func(ctx context.Context) (int64, error) {
			return repos.MinionSession.BackfillBuildSnapshots(ctx, repos.Build)
		},
		// Media made before it carried its machine's key.
		"recording machines": func(ctx context.Context) (int64, error) {
			return repos.Recording.BackfillMachines(ctx, repos.MinionSession)
		},
		"screenshot machines": func(ctx context.Context) (int64, error) {
			return repos.MinionFile.BackfillScreenshotMachines(ctx, repos.MinionSession)
		},
	} {
		if n, err := backfill(ctx); err != nil {
			l.Warn(name+" backfill failed", zap.Error(err))
		} else if n > 0 {
			l.Info(name+" backfill complete", zap.Int64("rows", n))
		}
	}

	// Tasks' lines once showed a connection by name; a session's
	// connections have none now.
	if n, err := repos.MinionTask.DropLineNames(ctx); err != nil {
		l.Warn("minion task line names cleanup failed", zap.Error(err))
	} else if n > 0 {
		l.Info("minion task line names removed", zap.Int64("rows", n))
	}

	// Not a backfill, a sweep: session marks outlive what they mark, as a
	// closed session leaves by its TTL, unheard, and deleting a user
	// cascades nothing. Few and small, so once a boot is enough.
	if n, err := repos.MinionMark.RemoveOrphans(ctx); err != nil {
		l.Warn("orphaned session marks sweep failed", zap.Error(err))
	} else if n > 0 {
		l.Info("orphaned session marks removed", zap.Int64("rows", n))
	}
	// Process marks outlive every process of their name on purpose; those of
	// a user gone are orphans. Clearings stay, whatever the built-in marks:
	// the deployment's file may have one again.
	if n, err := repos.MinionProcessMark.RemoveOrphans(ctx); err != nil {
		l.Warn("orphaned process marks sweep failed", zap.Error(err))
	} else if n > 0 {
		l.Info("orphaned process marks removed", zap.Int64("rows", n))
	}
}

// newBuildService stands up minion builds: the build bucket, the signer for
// the URLs factories use (pointed at the address factories reach), and the
// service. A store that cannot be reached is fatal, as for the wiki stores.
func newBuildService(ctx context.Context, e *environment.EnvironmentSettings, l *zap.Logger, repos *Repositories,
	endpoints *channelendpoints.Service, rpc *messaging.RPCClient) (*builds.Service, error) {
	store, err := blob.NewS3Store(ctx, blob.S3Config{
		Endpoint:  e.SeaweedFSS3Endpoint,
		AccessKey: e.SeaweedFSS3AccessKey,
		SecretKey: e.SeaweedFSS3SecretKey,
		Bucket:    e.BuildBucket,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize the build store: %w", err)
	}
	links, err := builds.NewLinks(e.JWTSecretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize the build links: %w", err)
	}
	return builds.NewService(
		builds.Repos{Files: repos.BuildFile, Builds: repos.Build, Logs: repos.BuildLog, Minions: repos.Minion, Sessions: repos.MinionSession, Reservations: repos.MinionReservation, Recipes: repos.BuildRecipe},
		repos.ModuleRegistry, endpoints, rpc, store, links,
		builds.Config{Timeout: e.BuildTimeout, FileMaxSize: e.BuildFileMaxSize, ArtifactMaxSize: e.BuildArtifactMaxSize},
		l.Named("builds"),
	), nil
}

// newRecordingService stands up the desktops' and the terminals'
// recordings: their bucket and the service that keeps them. A store that
// cannot be reached is fatal, as for the minion files'.
func newRecordingService(ctx context.Context, e *environment.EnvironmentSettings, l *zap.Logger, repos *Repositories,
	bus eventbus.IEventBus) (*recordings.Service, error) {
	store, err := blob.NewS3Store(ctx, blob.S3Config{
		Endpoint:  e.SeaweedFSS3Endpoint,
		AccessKey: e.SeaweedFSS3AccessKey,
		SecretKey: e.SeaweedFSS3SecretKey,
		Bucket:    e.DesktopRecordingBucket,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize the recording store: %w", err)
	}
	svc := recordings.NewService(repos.Recording, repos.MinionTask, repos.MinionSession, store, bus, recordings.DefaultConfig(), l)
	// A desktop's recording becomes a video where core has an encoder
	// (guacenc); without one, recordings stay as they were recorded.
	if e.GuacencURL != "" {
		svc.WithEncoder(recordings.NewHTTPEncoder(e.GuacencURL))
		l.Info("Desktop recordings become videos", zap.String("guacenc", e.GuacencURL))
	}
	if e.TranscriberURL != "" {
		svc.WithTranscriber(recordings.NewHTTPTranscriber(e.TranscriberURL, e.TranscriberAPIKey, e.TranscriberModel, e.TranscriberLanguage))
		l.Info("Recording transcription enabled", zap.String("transcriber", e.TranscriberURL), zap.String("model", e.TranscriberModel))
	}
	return svc, nil
}

// newOperationFileService stands up the files operators keep in an
// operation (the Files page): their bucket and the service that keeps them.
// A store that cannot be reached is fatal, as for the minion files'.
func newOperationFileService(ctx context.Context, e *environment.EnvironmentSettings, l *zap.Logger, repos *Repositories,
	bus eventbus.IEventBus) (*operationfiles.Service, error) {
	store, err := blob.NewS3Store(ctx, blob.S3Config{
		Endpoint:  e.SeaweedFSS3Endpoint,
		AccessKey: e.SeaweedFSS3AccessKey,
		SecretKey: e.SeaweedFSS3SecretKey,
		Bucket:    e.OperationFileBucket,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize the operation file store: %w", err)
	}
	return operationfiles.NewService(repos.OperationFile, repos.OperationFileGroup, repos.DistributionStrategy, store, bus,
		operationfiles.Config{MaxSize: e.OperationFileMaxSize, IdleRetention: e.OperationFileIdleRetention}, l.Named("operationfiles")).
		WithRetention(repos.StorageRetention), nil
}

// newMinionFileService stands up the files minions send: their bucket and
// the service that takes their chunks. A store that cannot be reached is
// fatal, as for the build store.
func newMinionFileService(ctx context.Context, e *environment.EnvironmentSettings, l *zap.Logger, repos *Repositories,
	bus eventbus.IEventBus) (*minionfiles.Service, error) {
	store, err := blob.NewS3Store(ctx, blob.S3Config{
		Endpoint:  e.SeaweedFSS3Endpoint,
		AccessKey: e.SeaweedFSS3AccessKey,
		SecretKey: e.SeaweedFSS3SecretKey,
		Bucket:    e.MinionFileBucket,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize the minion file store: %w", err)
	}
	return minionfiles.NewService(repos.MinionFile, repos.MinionTask, store, bus,
		minionfiles.Config{MaxSize: e.MinionFileMaxSize, IdleAfter: 24 * time.Hour, SweepEvery: time.Hour},
		l), nil
}
