package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/logoscore/logos-core/core/pkg/events"
	"github.com/logoscore/logos-core/core/pkg/media"

	"github.com/logoscore/logos-core/core/pkg/auth"
	"github.com/logoscore/logos-core/core/pkg/auth/oidc"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/channelendpoints"
	"github.com/logoscore/logos-core/core/pkg/channellink"
	"github.com/logoscore/logos-core/core/pkg/composites"
	"github.com/logoscore/logos-core/core/pkg/controller"
	"github.com/logoscore/logos-core/core/pkg/credentialrefs"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/distribution"
	"github.com/logoscore/logos-core/core/pkg/environment"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/factorycommands"
	"github.com/logoscore/logos-core/core/pkg/factorylink"
	"github.com/logoscore/logos-core/core/pkg/factorytokens"
	"github.com/logoscore/logos-core/core/pkg/filebrowser"
	"github.com/logoscore/logos-core/core/pkg/lifecycle"
	"github.com/logoscore/logos-core/core/pkg/logger"
	"github.com/logoscore/logos-core/core/pkg/mcp"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/minionstreams"
	"github.com/logoscore/logos-core/core/pkg/minionsync"
	"github.com/logoscore/logos-core/core/pkg/miniontargets"
	"github.com/logoscore/logos-core/core/pkg/miniontunnels"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/modulecreds"
	"github.com/logoscore/logos-core/core/pkg/modulegate"
	"github.com/logoscore/logos-core/core/pkg/modulelogs"
	"github.com/logoscore/logos-core/core/pkg/modulemgmt"
	"github.com/logoscore/logos-core/core/pkg/operationfiles"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-core/core/pkg/regbrowser"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/scheduledtasks"
	"github.com/logoscore/logos-core/core/pkg/sessiontimeline"
	"github.com/logoscore/logos-core/core/pkg/skills"
	"github.com/logoscore/logos-core/core/pkg/storage"
	"github.com/logoscore/logos-core/core/pkg/taskevents"
	"github.com/logoscore/logos-core/core/pkg/taskprocessing"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	transferjob "github.com/logoscore/logos-core/core/pkg/wikitransfer/job"
	"github.com/logoscore/logos-golang-protocol/protocol"

	"go.uber.org/zap"
)

// authConfig holds the runtime auth configuration. Mirrors the env-driven
// values so the router can pass the relevant subset to controllers.
type authConfig struct {
	accessTTL         time.Duration
	refreshTTL        time.Duration
	refreshGraceTTL   time.Duration
	graceKey          []byte // AES-256 key for grace shadow encryption
	csrfEnabled       bool
	localLoginEnabled bool
	// oidcHandshakeKey seals the SSO handshake cookie; derived from the JWT
	// secret with its own label so it never equals graceKey.
	oidcHandshakeKey []byte
}

type Repositories struct {
	User                 repository.IUserRepository
	UserPreferences      repository.IUserPreferencesRepository
	Operation            repository.IOperationRepository
	Session              repository.ISessionRepository
	WikiDocument         repository.IWikiDocumentRepository
	WikiDocumentBackup   repository.IWikiDocumentBackupRepository
	WikiDocumentVisit    repository.IWikiDocumentVisitRepository
	WikiImage            repository.IWikiImageRepository
	WikiFile             repository.IWikiFileRepository
	Credential           repository.ICredentialRepository
	Hash                 repository.IHashRepository
	Machine              repository.IMachineRepository
	Task                 repository.ITaskRepository
	OperationEvent       repository.IOperationEventRepository
	APIKey               repository.IAPIKeyRepository
	AgentKey             repository.IAgentKeyRepository
	AgentAction          repository.IAgentActionRepository
	ModuleRegistry       repository.IModuleRegistryRepository
	ModuleCredential     repository.IModuleCredentialRepository
	ModuleConfig         repository.IModuleConfigRepository
	ModuleConfigChange   repository.IModuleConfigChangeRepository
	ModuleInvocation     repository.IModuleActionInvocationRepository
	ChannelEndpoint      repository.IChannelEndpointRepository
	BuildFile            repository.IBuildFileRepository
	Build                repository.IBuildRepository
	BuildLog             repository.IBuildLogRepository
	BuildRecipe          repository.IBuildRecipeRepository
	Minion               repository.IMinionRepository
	MinionStaging        repository.IMinionStagingRepository
	MinionSession        repository.IMinionSessionRepository
	MinionTarget         repository.IMinionTargetRepository
	MinionReservation    repository.IMinionSessionReservationRepository
	MinionMark           repository.IMinionSessionMarkRepository
	MinionProcessMark    repository.IMinionProcessMarkRepository
	MinionFolder         repository.IMinionSessionFolderRepository
	MinionTask           repository.IMinionTaskRepository
	MinionTaskEvent      repository.IMinionTaskEventRepository
	MinionFile           repository.IMinionFileRepository
	OperationFile        repository.IOperationFileRepository
	OperationFileGroup   repository.IOperationFileGroupRepository
	DistributionStrategy repository.IDistributionStrategyRepository
	DistributionRecord   repository.IDistributionRecordRepository
	Recording            repository.IRecordingRepository
	FsEntry              repository.IFsEntryRepository
	RegEntry             repository.IRegEntryRepository
	MinionFeedback       repository.IMinionFeedbackRepository
	MinionIdentity       repository.IMinionIdentityRepository
	MinionSessionSpan    repository.IMinionSessionSpanRepository
	OperationalPort      repository.IOperationalPortRepository
	PortMemory           repository.IOperationalPortMemoryRepository
	MinionListener       repository.IMinionListenerRepository
	VPNTunnel            repository.IVPNTunnelRepository
	VPNKey               repository.IVPNKeyRepository
	FsListing            repository.IFsListingRepository
	RegListing           repository.IRegListingRepository
	WikiTransferJob      repository.IWikiTransferJobRepository
	Skill                repository.ISkillRepository
	SkillSubscription    repository.ISkillSubscriptionRepository
	// StorageAction keeps the store's maintenance actions; StorageUsage sums
	// core's records of what it keeps there (pkg/storage).
	StorageAction repository.IStorageActionRepository
	StorageUsage  repository.IStorageUsageRepository
	// StorageRetention keeps the retention policy of recordings.
	StorageRetention repository.IStorageRetentionRepository
}

type App struct {
	logger       *zap.Logger
	db           database.Database
	env          *environment.EnvironmentSettings
	repos        *Repositories
	authProvider auth.IAuthProvider
	cache        cache.Cache
	tokenStore   auth.TokenStore
	eventBus     eventbus.IEventBus
	// eventLogger writes the timeline's rows from its own queue: started
	// with the bus, drained after it at shutdown.
	eventLogger *events.Logger
	authCfg     authConfig
	// oidcProvider is nil when OIDC_ENABLED=false. When set, discovery may
	// still have failed — the provider reports that through Status() and
	// retries on the next login attempt.
	oidcProvider *oidc.LazyProvider

	// Wiki integration
	presenceTracker *wiki.PresenceTracker
	hpClient        *wiki.HocuspocusClient
	// mcpServer is kept so its audit queue can be drained at shutdown.
	mcpServer       *mcp.Server
	backupScheduler *wiki.BackupScheduler
	imageStore      blob.ObjectStore
	imageProcessor  *wiki.ImageProcessor
	imageSweeper    *wiki.ImageSweeper
	fileStore       blob.ObjectStore
	fileSweeper     *wiki.FileSweeper
	backupIndexer   *wiki.BackupReferenceIndexer
	// skillService is the community skill registry: publish and download of
	// operator-authored skill bundles, stored as opaque zips.
	skillService    *skills.Service
	sweepersEnabled bool // master switch from WIKI_SWEEPER_ENABLED
	// builtinProcessMarks are the deployment's own marks on processes, read
	// once at start (models.BuiltinProcessMarksFile); nil, none.
	builtinProcessMarks models.BuiltinProcessMarks
	// transferRunner executes wiki export/import jobs in the background.
	transferRunner *transferjob.Runner
	// Attachment upload controllers are built here because the transfer
	// pipeline ingests through them; the router mounts the same instances.
	wikiImageCtrl *controller.WikiImageController
	wikiFileCtrl  *controller.WikiFileController

	// Module-lifecycle control plane (AMQP). A reachable broker is required at
	// startup, so mqClient and rpcServer are always set on a running app; only
	// reaper may be nil (when MODULE_REAPER_ENABLED=false).
	mqClient      *messaging.Client
	rpcServer     *messaging.RPCServer
	reaper        *lifecycle.Reaper
	moduleGate    *modulegate.Gate     // registration gate for the data-plane sync endpoint
	moduleService *lifecycle.Service   // deregister path shared by RPC + the GraphQL removeModule mutation
	moduleCreds   *modulecreds.Service // per-module RabbitMQ credentials + AMQP user_id authorizer
	// Module management: core → module RPC client and the service behind
	// updateModuleConfig / invokeModuleAction / Module.management.
	rpcClient *messaging.RPCClient
	// logConsumer and moduleLogs serve the live module log tail.
	logConsumer *messaging.LogConsumer
	moduleLogs  *modulelogs.Relay
	moduleMgmt  *modulemgmt.Service
	// endpoints holds the values minions are given to reach a channel.
	endpoints *channelendpoints.Service
	// builds runs minion builds: build files, builds offered to factory
	// instances, and the minions they create.
	builds *builds.Service
	// minionFiles keeps the files minions send (download_file tasks).
	minionFiles *minionfiles.Service
	// operationFiles keeps the files operators keep in an operation (the
	// Files page).
	operationFiles *operationfiles.Service
	// distribution tells the channel instances that distribute files about
	// the strategies naming them (docs: contracts/file-distribution).
	distribution *distribution.Notifier
	// minionStreams relays the files minions stream (stream_file tasks).
	minionStreams *minionstreams.Service
	// recordings keeps the desktops' and the terminals' recordings.
	recordings *recordings.Service
	// media holds the media streams under way: their viewers, their cap,
	// when no one watches.
	media *media.Service
	// minionTunnels holds tunnel tasks' SOCKS ports and their streams.
	minionTunnels *miniontunnels.Service
	// fileBrowser keeps the snapshots of machines' file systems.
	fileBrowser *filebrowser.Service
	// regBrowser keeps the snapshots of Windows machines' registries.
	regBrowser *regbrowser.Service
	// minionSync takes minions' messages, through the sync call and
	// persistent connections, and pushes to the connections.
	minionSync *minionsync.Service
	// sessionTimeline records and serves per-session historical timelines.
	sessionTimeline *sessiontimeline.Service
	// stopTaskWatch stops minionSync's watch on task changes.
	stopTaskWatch func()
	// composites runs composite commands' tasks: their factories' code
	// decides, over the control plane, what their subtasks are.
	composites *composites.Service
	// taskProcessing runs factory.preprocess and factory.postprocess hooks
	// on regular minion commands (docs: contracts/task-processing).
	taskProcessing *taskprocessing.Service
	// factoryTokens mints and verifies per-task lgf_ bearer tokens.
	factoryTokens *factorytokens.Service
	// factoryCommands runs factory commands' tasks: their factories run
	// them, offered over the control plane, reporting on logos.core.rpc.
	factoryCommands *factorycommands.Service
	// scheduledTasks takes on the tasks queued with a time once it comes
	// (docs: Tasks and Results, Scheduled tasks).
	scheduledTasks *scheduledtasks.Service
	// links are the channels' control links; minionTargets the targets of
	// bind minions, which minionSync calls through them. stopTargets stops
	// the calls' scheduler.
	links *channellink.Hub
	// factoryLinks are the links of factories that translate their
	// minions' codec (docs: Codecs).
	factoryLinks  *factorylink.Hub
	minionTargets *miniontargets.Service
	// credentialRefs checks and resolves the credentials modules' values
	// name.
	credentialRefs *credentialrefs.Resolver
	stopTargets    context.CancelFunc
	// storage reads the object store and core's records of what it keeps
	// there, for the Storage page, and runs its maintenance.
	storage *storage.Service

	// Future integration points:
	// sseManager       sse.ISSEManager
	// matrixNotifier   matrix.IMatrixNotifier
	// confEngine       confengine.IConfigurationEngine
	// setupManager     setupmanager.ISetupManager
	// conditionChecker setupmanager.IConditionChecker
}

// NewApp brings the service up, one subsystem at a time. The order is
// load-bearing — see bootstrap.go, which holds the stages.
func NewApp() (*App, error) {
	e := environment.GetEnvironmentSettings()
	l := logger.NewLogger(e.Debug)
	ctx := context.Background()

	infra, err := newInfrastructure(ctx, e, l)
	if err != nil {
		return nil, err
	}
	repos := infra.repos

	authSvc, err := newAuthStack(ctx, e, l)
	if err != nil {
		return nil, err
	}

	// The bus has to exist before anything that publishes on it.
	bus := eventbus.NewEventBus(l)
	// Builds' writes publish build.changed (buildChanged streams it).
	repos.Build = repository.NewBuildRepositoryPublishing(repos.Build, bus)

	wikiSvc, err := newWikiStack(ctx, e, l, repos, bus)
	if err != nil {
		return nil, err
	}
	transfer := newTransferStack(e, l, repos, bus, wikiSvc)

	// Registration gate: read-through cache over the module registry, shared
	// by the data-plane sync controller (reads) and the lifecycle handlers
	// (cache busting on deregister/death). TTL = heartbeat interval.
	moduleGate := modulegate.New(repos.ModuleRegistry, infra.cache, e.ModuleHeartbeatInterval, l)

	// Module-lifecycle control plane over AMQP. A reachable broker is a hard
	// dependency — initLifecycle returns an error and core refuses to boot if
	// the broker cannot be reached.
	mqClient, rpcServer, moduleService, reaper, err := initLifecycle(repos.ModuleRegistry, moduleGate, bus, e, l)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize module-lifecycle control plane: %w", err)
	}

	// Per-module RabbitMQ credentials: provisions/rotates/revokes dedicated
	// broker accounts via RabbitMQ's Management HTTP API, enforces AMQP user_id
	// on logos.core.rpc, and disables/restores broker access on block/unblock.
	rmqMgmtUser, rmqMgmtPass := e.EffectiveRabbitMQManagementCredentials()
	rmqAdmin := modulecreds.NewManagementClient(e.EffectiveRabbitMQManagementURL(), rmqMgmtUser, rmqMgmtPass)
	moduleCreds := modulecreds.NewService(
		repos.ModuleCredential,
		repos.ModuleRegistry,
		rmqAdmin,
		modulecreds.Config{
			VHost:          e.RabbitMQVHost,
			CoreBrokerUser: e.RabbitMQUser,
			AuthMode:       e.ModuleBrokerAuthMode,
		},
		l,
	)
	rpcServer.SetAuthorizer(moduleCreds)
	moduleService.SetCredentials(moduleCreds)

	// Module management rides on the same control plane: the register reply
	// carries the effective config, heartbeats trigger drift repair, and
	// config pushes / actions go out over the core → module RPC client.
	rpcClient := messaging.NewRPCClient(mqConfig(e), l)
	moduleMgmt := modulemgmt.NewService(repos.ModuleRegistry, repos.ModuleConfig, repos.ModuleConfigChange,
		repos.ModuleInvocation, rpcClient, bus, modulemgmt.Config{}, l)
	moduleService.SetManagement(moduleMgmt)

	// Live module log tail: relayed per viewer over the same RPC client plus a
	// temporary queue per stream; nothing is stored.
	logConsumer := messaging.NewLogConsumer(mqConfig(e), l)
	moduleLogs := modulelogs.New(repos.ModuleRegistry, rpcClient, logConsumer, l)

	// Minion builds: offered to factories over the same RPC client; their
	// progress and results come back on logos.core.rpc.
	// Credentials a module's values name (credential fields): checked when
	// saved, given to the module when used.
	credentialRefs := credentialrefs.New(repos.Credential, bus)
	endpoints := channelendpoints.NewService(repos.ChannelEndpoint, repos.ModuleRegistry).WithCredentials(credentialRefs)
	buildSvc, err := newBuildService(ctx, e, l, repos, endpoints, rpcClient)
	if err != nil {
		return nil, err
	}
	buildSvc.WithCredentials(credentialRefs)
	// Factories that translate their minions' codec: core calls them for
	// each message, and for their suite's keys.
	factoryLinks := factorylink.New(l)
	buildSvc.WithFactoryKeys(factoryLinks)
	minionFiles, err := newMinionFileService(ctx, e, l, repos, bus)
	if err != nil {
		return nil, err
	}
	recordingSvc, err := newRecordingService(ctx, e, l, repos, bus)
	if err != nil {
		return nil, err
	}
	operationFiles, err := newOperationFileService(ctx, e, l, repos, bus)
	if err != nil {
		return nil, err
	}
	fileBrowser := filebrowser.NewService(repos.FsEntry, repos.FsListing, repos.MinionTask, repos.MinionSession, minionFiles, bus, l).
		WithMedia(recordingSvc, minionFiles)
	minionFiles.OnFileKept(fileBrowser.FileKept)
	regBrowser := regbrowser.NewService(repos.RegEntry, repos.RegListing, repos.MinionTask, repos.MinionSession, bus, l)
	// A stream's file within core's file cap is kept as it passes, as a
	// download's is.
	minionStreams := minionstreams.NewService(repos.MinionTask, infra.cache, bus, auth.DeriveKey(e.JWTSecretKey, "minion-stream"),
		minionstreams.DefaultConfig(), l).WithKeeper(minionFiles)
	tunnelsCfg := miniontunnels.DefaultConfig()
	tunnelsCfg.Ports, tunnelsCfg.Bind, tunnelsCfg.Address = e.OperationalPorts, e.OperationalBind, e.OperationalAddress
	tunnelsCfg.Desktops = e.Guacd != ""
	sessionTimeline := sessiontimeline.New(repos.MinionSessionSpan, repos.MinionSession, repos.MinionTask, l.Named("sessiontimeline"))
	minionTunnels := miniontunnels.New(tunnelsCfg, repos.OperationalPort, repos.MinionTask, bus, l).
		WithListeners(repos.MinionListener).
		WithPortMemory(repos.PortMemory).
		WithVPN(repos.VPNTunnel, repos.VPNKey, vpnRoles{users: repos.User, ops: repos.Operation}).
		WithTerminalRecordings(terminalRecordings{recordingSvc}).
		WithTimeline(sessionTimeline)
	minionSync := minionsync.NewService(repos.Build, repos.MinionStaging, repos.MinionSession, repos.MinionReservation, infra.cache, bus, l).
		WithTasks(repos.MinionTask).WithFiles(minionFiles).WithStreams(minionStreams).WithFileBrowser(fileBrowser).WithRegBrowser(regBrowser).
		WithFeedback(repos.MinionFeedback).WithIdentities(repos.MinionIdentity).WithCredentials(credentialRefs).
		WithMachines(repos.Machine).
		WithTunnels(minionTunnels).WithDelegates(repos.ModuleRegistry).
		WithEvents(taskevents.New(repos.MinionTaskEvent, e.MinionTaskEventsMax)).
		WithTimeline(sessionTimeline)
	// Media streams: their frames to viewers and recordings; a stream no
	// one watches stops its task, which its minion hears of at once.
	mediaSvc := media.New(repos.MinionTask, recordingSvc, mediaStopped{sync: minionSync, bus: bus}, media.DefaultConfig(), l)
	if e.TranscriberURL != "" {
		mediaSvc.WithTranscriber(media.TranscriberConfig{
			URL:      e.TranscriberURL,
			APIKey:   e.TranscriberAPIKey,
			Model:    e.TranscriberModel,
			Language: e.TranscriberLanguage,
		})
		l.Info("Live audio transcription enabled", zap.String("transcriber", e.TranscriberURL), zap.String("model", e.TranscriberModel))
	}
	minionSync.WithMedia(mediaSvc)
	// A downloader or an uploader coming wakes a stream the minion holds,
	// over its persistent connection; a tunnel's bytes, the session's.
	minionStreams.WithWaker(minionSync)
	minionTunnels.WithWaker(minionSync)
	// Bind minions: core calls their targets over the channels' control
	// links.
	links := channellink.New(l)
	minionSync.WithTargets(repos.MinionTarget, links)
	minionTargets := miniontargets.NewService(repos.MinionTarget, repos.MinionSession, repos.Build, endpoints, minionSync, bus).
		WithCredentials(credentialRefs).WithDelegates(minionSync)
	credentialRefs.WithUsage(credentialrefs.UsageRepos{Targets: repos.MinionTarget, Endpoints: repos.ChannelEndpoint,
		Builds: repos.Build, Tasks: repos.MinionTask, Schemas: endpoints})
	minionSync.WithTargetChecker(minionTargets, miniontargets.ProblemsText)
	minionSync.WithChannelSchemas(endpoints)
	minionSync.WithFactoryLinks(factoryLinks)
	// A factory's link opening lets go what waited for it.
	factoryLinks.OnUp(minionSync.FactoryUp)
	// Composite commands' tasks: their factories decide, over the same RPC
	// client, which of the session's commands run as their subtasks; the
	// task resolver queues those (NewRouter gives it the service).
	compositeLinks, err := builds.NewLinks(e.JWTSecretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize the composite tasks' links: %w", err)
	}
	factoryTokens := factorytokens.New([]byte(e.JWTSecretKey), repos.Operation, repos.AgentKey)
	minionSync.WithHelloHook(rpcClient, repos.ModuleRegistry, factoryTokens).WithHelloHookLinks(compositeLinks)
	compositeSvc := composites.New(composites.Config{MaxFileSize: e.MinionFileMaxSize}, repos.MinionTask, repos.MinionSession, repos.Build,
		repos.ModuleRegistry, repos.ModuleRegistry, repos.User, rpcClient, compositeLinks, minionFiles, bus, l.Named("composites")).
		WithNudger(minionSync).WithTokens(factoryTokens)
	minionSync.WithComposites(compositeSvc)
	processingSvc := taskprocessing.New(taskprocessing.Config{}, repos.MinionTask, repos.MinionSession, repos.Build,
		repos.ModuleRegistry, repos.ModuleRegistry, repos.User, credentialRefs, rpcClient, compositeLinks, minionFiles, bus, l.Named("taskprocessing")).
		WithNudger(minionSync).WithFileBrowser(fileBrowser).WithRegBrowser(regBrowser).WithTokens(factoryTokens)
	minionSync.WithProcessing(processingSvc)
	// File distribution: the channel instances operation files' strategies
	// name are told about them over the same RPC client, and ask for their
	// files on logos.core.rpc; the links of granted fetches share the
	// composite tasks' key (their paths are their own).
	distributionSvc := distribution.New(repos.ModuleRegistry, repos.DistributionStrategy, repos.OperationFile, rpcClient,
		distribution.Config{}, l.Named("distribution"))
	operationFiles.WithDistribution(repos.ModuleRegistry, distributionSvc, compositeLinks).WithRecords(repos.DistributionRecord)
	moduleService.SetDistribution(distributionSvc)
	rpcServer.RegisterHandler(protocol.TypeDistributionFetch, operationFiles.HandleFetch)
	// Factory commands' tasks (docs: Factory Commands): offered to their
	// factory's instances over the same RPC client, with the session and its
	// build; their reports come on logos.core.rpc. Their links share the
	// composite tasks' key and prefix.
	factoryCommandSvc := factorycommands.New(factorycommands.Config{MaxFileSize: e.MinionFileMaxSize}, repos.MinionTask,
		repos.MinionSession, repos.Build, buildSvc, repos.ModuleRegistry, repos.User, credentialRefs, rpcClient, compositeLinks,
		minionFiles, bus, l.Named("factorycommands")).WithTokens(factoryTokens)
	// Tasks queued with a time, taken on once it comes by the task resolver
	// (WithStarter, in buildRouter).
	scheduledTaskSvc := scheduledtasks.New(repos.MinionTask, l.Named("scheduledtasks"))
	rpcServer.RegisterHandler(protocol.TypeFactoryCommandOutput, factoryCommandSvc.HandleOutput)
	rpcServer.RegisterHandler(protocol.TypeFactoryCommandResult, factoryCommandSvc.HandleResult)
	rpcServer.RegisterHandler(protocol.TypeFactoryBuildProgress, buildSvc.HandleProgress)
	rpcServer.RegisterHandler(protocol.TypeFactoryBuildLog, buildSvc.HandleLog)
	rpcServer.RegisterHandler(protocol.TypeFactoryBuildResult, buildSvc.HandleResult)

	// The Storage page: SeaweedFS's master (when set) and core's records of
	// what it keeps in each of its buckets.
	storageCfg := storage.DefaultConfig()
	storageCfg.MasterURL, storageCfg.MasterGRPC = e.SeaweedFSMasterURL, e.SeaweedFSMasterGRPC
	storageCfg.Buckets = map[string]string{
		models.StoragePurposeMinionFiles: e.MinionFileBucket, models.StoragePurposeRecordings: e.DesktopRecordingBucket,
		models.StoragePurposeBuilds: e.BuildBucket, models.StoragePurposeWikiImages: e.WikiImageBucket,
		models.StoragePurposeWikiFiles: e.WikiFileBucket, models.StoragePurposeSkills: e.SkillBucket,
		models.StoragePurposeOperationFiles: e.OperationFileBucket,
	}
	// Its retention cleanups take recordings alone (docs: Storage, Retention
	// cleanups).
	storageSvc := storage.New(storageCfg, repos.StorageUsage, repos.StorageAction, repos.Operation, l.Named("storage")).
		WithRetention(repos.StorageRetention, recordingSvc)

	// --- Future integration patterns ---
	//
	// SSE (subscribes to event bus):
	//   sseManager := sse.NewSSEManager()
	//   bus.Subscribe(eventbus.TopicUserCreated, sseManager.HandleEvent)
	//
	// Matrix notifier:
	//   matrixNotifier := matrix.SetupNotifier(matrix.Config{...}, l, bus)
	//
	// Configuration engine:
	//   confEngine := confengine.NewConfigurationEngine(repos..., bus)
	// ------------------------------------

	eventLogger := subscribeEventHandlers(ctx, l, repos, bus, wikiSvc.hpClient)

	// The deployment's built-in process marks, read once (docs:
	// core-infrastructure, "Built-in process marks").
	builtinProcessMarks := loadBuiltinProcessMarks(models.BuiltinProcessMarksFile, l)

	return &App{
		eventLogger:     eventLogger,
		logger:          l,
		db:              infra.db,
		env:             e,
		repos:           repos,
		authProvider:    authSvc.provider,
		cache:           infra.cache,
		tokenStore:      authSvc.tokenStore,
		eventBus:        bus,
		authCfg:         authSvc.cfg,
		oidcProvider:    authSvc.oidc,
		presenceTracker: wikiSvc.presence,
		hpClient:        wikiSvc.hpClient,
		backupScheduler: wikiSvc.backupScheduler,
		imageStore:      wikiSvc.imageStore,
		imageProcessor:  wikiSvc.imageProcessor,
		imageSweeper:    wikiSvc.imageSweeper,
		fileStore:       wikiSvc.fileStore,
		fileSweeper:     wikiSvc.fileSweeper,
		backupIndexer:   wikiSvc.backupIndexer,
		skillService:    wikiSvc.skillService,
		transferRunner:  transfer.runner,
		wikiImageCtrl:   transfer.imageCtrl,
		wikiFileCtrl:    transfer.fileCtrl,
		sweepersEnabled: e.WikiSweeperEnabled,
		mqClient:        mqClient,
		rpcServer:       rpcServer,
		reaper:          reaper,
		moduleGate:      moduleGate,
		moduleService:   moduleService,
		moduleCreds:     moduleCreds,
		rpcClient:       rpcClient,
		moduleMgmt:      moduleMgmt,
		logConsumer:     logConsumer,
		moduleLogs:      moduleLogs,
		endpoints:       endpoints,
		builds:          buildSvc,
		minionFiles:     minionFiles,
		operationFiles:  operationFiles,
		distribution:    distributionSvc,
		minionStreams:   minionStreams,
		recordings:      recordingSvc,
		media:           mediaSvc,
		minionTunnels:   minionTunnels,
		fileBrowser:     fileBrowser,
		regBrowser:      regBrowser,
		minionSync:      minionSync,
		sessionTimeline: sessionTimeline,
		composites:      compositeSvc,
		taskProcessing:  processingSvc,
		factoryTokens:   factoryTokens,
		factoryCommands: factoryCommandSvc,
		scheduledTasks:  scheduledTaskSvc,
		links:           links,
		factoryLinks:    factoryLinks,
		minionTargets:   minionTargets,
		credentialRefs:  credentialRefs,
		storage:         storageSvc,

		builtinProcessMarks: builtinProcessMarks,
	}, nil
}

// mqConfig is the broker connection config from the environment.
func mqConfig(e *environment.EnvironmentSettings) messaging.Config {
	return messaging.Config{
		Host:     e.RabbitMQHost,
		Port:     e.RabbitMQPort,
		User:     e.RabbitMQUser,
		Password: e.RabbitMQPassword,
		VHost:    e.RabbitMQVHost,
	}
}

// initLifecycle stands up the AMQP control plane: the broker connection, the
// logos.core.rpc server with the three lifecycle handlers registered, and the
// liveness reaper. A reachable broker is a hard dependency — any failure here
// is fatal (returned as an error) so core refuses to boot without it. Only the
// reaper may be nil, when MODULE_REAPER_ENABLED=false.
func initLifecycle(
	registry repository.IModuleRegistryRepository,
	gate lifecycle.RegistrationInvalidator,
	bus lifecycle.ModuleEventPublisher,
	e *environment.EnvironmentSettings,
	l *zap.Logger,
) (*messaging.Client, *messaging.RPCServer, *lifecycle.Service, *lifecycle.Reaper, error) {
	client, err := messaging.NewClient(mqConfig(e), l)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("connect to RabbitMQ: %w", err)
	}

	// Audit-event publisher on logos.events. Now required alongside the broker:
	// a failure here means the events exchange could not be declared.
	emitter, err := messaging.NewEventPublisher(client.Conn(), l)
	if err != nil {
		return nil, nil, nil, nil, fmt.Errorf("create lifecycle event publisher: %w", err)
	}

	graceWindow := e.ModuleHeartbeatInterval * time.Duration(e.ModuleHeartbeatGraceMisses)

	svc := lifecycle.NewService(registry, emitter, gate, bus, lifecycle.Config{
		HeartbeatInterval:    e.ModuleHeartbeatInterval,
		HeartbeatGraceMisses: e.ModuleHeartbeatGraceMisses,
	}, l)

	rpcServer := messaging.NewRPCServer(client.Conn(), l)
	rpcServer.RegisterHandler(lifecycle.OpRegister, svc.HandleRegister)
	rpcServer.RegisterHandler(lifecycle.OpHeartbeat, svc.HandleHeartbeat)
	rpcServer.RegisterHandler(lifecycle.OpDeregister, svc.HandleDeregister)

	var reaper *lifecycle.Reaper
	if e.ModuleReaperEnabled {
		reaper = lifecycle.NewReaper(registry, emitter, gate, bus, e.ModuleReaperInterval, graceWindow, l)
	} else {
		l.Warn("Module liveness reaper disabled (MODULE_REAPER_ENABLED=false); dead instances will not be reaped")
	}

	return client, rpcServer, svc, reaper, nil
}

// startSweepers launches the wiki attachment garbage collectors, but only when
// WIKI_SWEEPER_ENABLED is set. They stay off by default: enabling them is the
// final step of the safe re-enable sequence (deploy reference indexing → run
// the backfill → turn on with dry-run → flip dry-run off). The sweepers'
// liveness check reads document image_references / file_references arrays, so
// running them before those arrays are populated would delete live
// attachments — the flag is the guard against that.
func (a *App) startSweepers() {
	// Indexing runs whether or not the sweepers do: it only writes the
	// reference arrays the sweepers read, and having them in place is what
	// lets the sweepers delete anything once enabled.
	a.backupIndexer.Start()
	if !a.sweepersEnabled {
		a.logger.Warn("Wiki attachment sweepers are DISABLED (WIKI_SWEEPER_ENABLED=false); orphaned blobs will accumulate until enabled")
		return
	}
	a.imageSweeper.Start()
	a.fileSweeper.Start()
}

// startLifecycle starts the AMQP RPC server and liveness reaper. The broker is a
// hard dependency, so a failure to start the RPC server is fatal — core must not
// serve while unable to register modules or gate the data plane. The reaper is
// nil only when MODULE_REAPER_ENABLED=false.
func (a *App) startLifecycle() {
	// Best-effort instance label for the envelope `source.instance` field;
	// the hostname distinguishes core pods in the audit/event stream.
	if host, err := os.Hostname(); err == nil {
		messaging.SetInstance(host)
	}
	if err := messaging.EnsureSharedExchanges(mqConfig(a.env)); err != nil {
		a.logger.Warn("Failed to declare shared module AMQP exchanges", zap.Error(err))
	}
	if err := a.rpcServer.Start(); err != nil {
		a.logger.Fatal("Failed to start module-lifecycle RPC server", zap.Error(err))
	}
	if a.moduleCreds != nil {
		if a.moduleCreds.IsStrict() {
			a.logger.Info("Module broker auth mode: strict (per-module RabbitMQ credentials and validated AMQP user_id required)")
		} else {
			a.logger.Warn("Module broker auth mode: transitional (legacy shared broker account and empty AMQP user_id still accepted; set MODULE_BROKER_AUTH_MODE=strict once all modules are migrated)")
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			if _, err := a.moduleCreds.ReconcileAll(ctx); err != nil {
				a.logger.Warn("Failed to reconcile module RabbitMQ credentials at startup", zap.Error(err))
			}
		}()
	}
	if a.reaper != nil {
		a.reaper.Start()
	}
	a.builds.Start()
	a.minionFiles.Start()
	a.minionStreams.Start()
	a.recordings.Start()
	a.media.Run()
	a.sessionTimeline.Start(context.Background())
	a.minionTunnels.Start(context.Background())
	a.composites.Start()
	a.taskProcessing.Start()
	a.factoryCommands.Start()
	a.scheduledTasks.Start()
	a.storage.Start()
	// Repairs what a stopped core left before core serves, then sweeps.
	a.operationFiles.Start()
	// Every distributing instance gets its strategies again: what was
	// pending when core stopped is gone.
	a.distribution.Start()
	stopTasks, stopDelegates := a.minionSync.WatchTasks(), a.minionSync.WatchDelegates()
	a.stopTaskWatch = func() { stopTasks(); stopDelegates() }
	targetsCtx, stopTargets := context.WithCancel(context.Background())
	a.stopTargets = stopTargets
	go a.minionSync.RunTargets(targetsCtx)
	go a.minionSync.RunDelegates(targetsCtx)
}

// stopLifecycle tears down the reaper, RPC server, and broker connection. All
// nil-safe.
func (a *App) stopLifecycle() {
	if a.reaper != nil {
		a.reaper.Stop()
	}
	if a.rpcServer != nil {
		a.rpcServer.Stop()
	}
	// A scheduled task taken on calls its factory's code or offers it, as a
	// composite or a factory command: stopped before them.
	if a.scheduledTasks != nil {
		a.scheduledTasks.Stop()
	}
	// Build offers and cancels use the RPC client too, and composite
	// tasks' calls.
	if a.builds != nil {
		a.builds.Stop()
	}
	if a.composites != nil {
		a.composites.Stop()
	}
	if a.taskProcessing != nil {
		a.taskProcessing.Stop()
	}
	if a.factoryCommands != nil {
		a.factoryCommands.Stop()
	}
	if a.storage != nil {
		a.storage.Stop()
	}
	if a.operationFiles != nil {
		a.operationFiles.Stop()
	}
	// Its calls use the RPC client.
	if a.distribution != nil {
		a.distribution.Stop()
	}
	if a.minionFiles != nil {
		a.minionFiles.Stop()
	}
	if a.minionStreams != nil {
		a.minionStreams.Stop()
	}
	// What the media streams recorded ends, before the recordings stop.
	if a.media != nil {
		a.media.Stop()
	}
	// What the desktops recorded is kept, before their tunnels close.
	if a.recordings != nil {
		a.recordings.Stop()
	}
	if a.minionTunnels != nil {
		a.minionTunnels.Stop()
	}
	if a.sessionTimeline != nil {
		a.sessionTimeline.Stop()
	}
	if a.stopTaskWatch != nil {
		a.stopTaskWatch()
	}
	if a.stopTargets != nil {
		a.stopTargets()
	}
	// Pushes in flight use the RPC client: cancel and drain them first.
	if a.moduleMgmt != nil {
		a.moduleMgmt.Stop()
	}
	if a.logConsumer != nil {
		if err := a.logConsumer.Close(); err != nil {
			a.logger.Warn("Error closing module log consumer", zap.Error(err))
		}
	}
	if a.rpcClient != nil {
		if err := a.rpcClient.Close(); err != nil {
			a.logger.Warn("Error closing module RPC client", zap.Error(err))
		}
	}
	if a.mqClient != nil {
		if err := a.mqClient.Close(); err != nil {
			a.logger.Error("Error closing RabbitMQ connection", zap.Error(err))
		} else {
			a.logger.Info("RabbitMQ connection closed successfully")
		}
	}
}

func (a *App) StartServer() {
	router := a.NewRouter()

	srv := &http.Server{
		Addr:    "0.0.0.0:8002",
		Handler: router,
	}

	a.eventBus.Start()
	a.eventLogger.Start()
	a.backupScheduler.Start()
	a.startSweepers()
	a.transferRunner.Start()
	a.startLifecycle()

	a.logger.Info("Starting server...", zap.String("address", srv.Addr))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		a.logger.Fatal("Listen error", zap.Error(err))
	}
}

func (a *App) StartServerWithGracefulShutdown() {
	router := a.NewRouter()

	srv := &http.Server{
		Addr:    "0.0.0.0:8002",
		Handler: router,
	}

	a.eventBus.Start()
	a.backupScheduler.Start()
	a.startSweepers()
	a.startLifecycle()

	idleConnsClosed := make(chan struct{})

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit

		a.logger.Info("Shutting down server...")

		a.backupScheduler.Stop()
		a.transferRunner.Stop()
		a.imageSweeper.Stop()
		a.fileSweeper.Stop()
		a.backupIndexer.Stop()
		a.stopLifecycle()

		ctxTimeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(ctxTimeout); err != nil {
			a.logger.Error("Server forced to shutdown", zap.Error(err))
		}

		// Flush queued agent audit rows while the database is still open.
		if a.mcpServer != nil {
			a.mcpServer.Close()
		}

		// Drain event bus before closing infrastructure — handlers may need DB/cache.
		a.eventBus.Stop(ctxTimeout)
		// Then write the timeline rows its events queued.
		a.eventLogger.Stop(ctxTimeout)

		a.logger.Info("Closing services...")

		// Close database
		if err := a.db.Close(context.Background()); err != nil {
			a.logger.Error("Error closing database", zap.Error(err))
		} else {
			a.logger.Info("Database connection closed successfully")
		}

		// Close cache
		if err := a.cache.Close(); err != nil {
			a.logger.Error("Error closing Redis cache", zap.Error(err))
		} else {
			a.logger.Info("Redis cache connection closed successfully")
		}

		// Close token store
		if err := a.tokenStore.Close(); err != nil {
			a.logger.Error("Error closing token store", zap.Error(err))
		} else {
			a.logger.Info("Token store connection closed successfully")
		}

		a.logger.Info("Server successfully exited")
		close(idleConnsClosed)
	}()

	a.logger.Info("Starting server...", zap.String("address", srv.Addr))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		a.logger.Fatal("Listen error", zap.Error(err))
	}

	<-idleConnsClosed
}

// oidcConfigFromEnv maps the env block onto the oidc package's config.
func oidcConfigFromEnv(e *environment.EnvironmentSettings) oidc.Config {
	return oidc.Config{
		IssuerURL:     e.OIDC.IssuerURL,
		ClientID:      e.OIDC.ClientID,
		ClientSecret:  e.OIDC.ClientSecret,
		Scopes:        e.OIDC.Scopes,
		UsernameClaim: e.OIDC.UsernameClaim,
		RolesClaim:    e.OIDC.RolesClaim,
		RoleMapping:   e.OIDC.RoleMapping,
		DefaultRoles:  e.OIDC.DefaultRoles,
		UseUserInfo:   e.OIDC.UseUserInfo,
		HTTPTimeout:   e.OIDC.HTTPTimeout,
	}
}
