package app

import (
	"context"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/minionsync"
	"io"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/composites"
	"github.com/logoscore/logos-core/core/pkg/controller"
	"github.com/logoscore/logos-core/core/pkg/factorycommands"
	gql "github.com/logoscore/logos-core/core/pkg/graphql"
	"github.com/logoscore/logos-core/core/pkg/miniontunnels"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/recordings"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/logoscore/logos-core/core/pkg/wiki"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// The HTTP surface's dependencies, built once per router.
//
// These exist so NewRouter can be read as what it is — a route table with
// three security tiers — rather than three hundred lines in which the tier
// boundaries are two Use calls somewhere in the middle. Construction order
// within each group is preserved from when it lived inline, because several
// entries depend on earlier ones.

// controllers holds every REST handler the router mounts.
type controllers struct {
	auth    controller.IAuthController
	enroll  controller.IEnrollController
	status  controller.IStatusController
	channel controller.IChannelController
	link    controller.IChannelLinkController
	factory controller.IFactoryLinkController
	skill   *controller.SkillController
	build   *controller.BuildController
	compose *controller.ComposeController
	// factoryCommand serves a factory command's call's links but its files
	// (compose serves those of both kinds of task).
	factoryCommand *controller.FactoryCommandController
	task           *controller.MinionTaskController
	fileBrowser    *controller.FileBrowserController
	stream         *controller.MinionStreamController
	terminal       *controller.MinionTerminalController
	media          *controller.MinionMediaController
	desktop        *controller.MinionDesktopController
	recording      *controller.RecordingController
	operationFile  *controller.OperationFileController
	vpn            *controller.VPNController
	wiki           *controller.WikiController
	transfer       *controller.WikiTransferController
	webhook        *wiki.WebhookHandler

	// oidc is nil when OIDC_ENABLED=false; its routes are then not mounted.
	oidc controller.IOIDCController

	// Attachment controllers are built in NewApp because the wiki transfer
	// pipeline ingests through them. The router mounts those same instances
	// rather than building its own.
	wikiImage *controller.WikiImageController
	wikiFile  *controller.WikiFileController
}

// resolvers holds the GraphQL business-logic layer. Several are wired into
// each other, and the arrows are deliberate — see buildResolvers.
type resolvers struct {
	user        resolver.IUserResolver
	operation   resolver.IOperationResolver
	session     resolver.ISessionResolver
	wikiDoc     resolver.IWikiDocumentResolver
	wikiVisit   resolver.IWikiDocumentVisitResolver
	credential  resolver.ICredentialResolver
	hash        resolver.IHashResolver
	machine     resolver.IMachineResolver
	task        resolver.ITaskResolver
	timeline    resolver.ITimelineResolver
	apiKey      resolver.IAPIKeyResolver
	agentKey    resolver.IAgentKeyResolver
	focus       resolver.IFocusResolver
	agentAction resolver.IAgentActionResolver
	module      resolver.IModuleResolver
	skill       resolver.ISkillResolver
	endpoint    resolver.IChannelEndpointResolver
	builds      resolver.IBuildResolver
	// minionSessions is read-only: pkg/minionsync opens the sessions.
	minionSessions resolver.IMinionSessionResolver
	// minionTasks: operators give sessions' minions commands; pkg/minionsync
	// delivers them.
	minionTasks resolver.IMinionTaskResolver
	// minionTargets: where bind minions are reached; pkg/minionsync calls
	// them.
	minionTargets resolver.IMinionTargetResolver
	// storage is the admins' Storage page: the object store and its
	// maintenance (pkg/storage).
	storage resolver.IStorageResolver
	// operationFiles: the files operators keep in an operation (the Files
	// page); their bytes go over REST.
	operationFiles resolver.IOperationFileResolver
}

// buildControllers constructs every REST handler. Order is not significant
// here — nothing below depends on anything above it — but the grouping is:
// ctrlCfg is shared by the three session-issuing controllers so login,
// enroll and the SSO callback mint identical cookies.
func (a *App) buildControllers() *controllers {
	isDev := a.env.StageStatus == "development"
	ctrlCfg := controller.AuthControllerConfig{
		RefreshTTL:         a.authCfg.refreshTTL,
		RefreshGraceTTL:    a.authCfg.refreshGraceTTL,
		GraceEncryptionKey: a.authCfg.graceKey,
		IsDev:              isDev,
		LocalLoginEnabled:  a.authCfg.localLoginEnabled,
		Throttle:           a.cache,
	}

	c := &controllers{
		auth:   controller.NewAuthController(a.repos.User, a.repos.Session, a.authProvider, a.tokenStore, a.eventBus, a.logger, ctrlCfg),
		enroll: controller.NewEnrollController(a.repos.User, a.repos.Session, a.authProvider, a.tokenStore, a.eventBus, a.logger, ctrlCfg),
		status: controller.NewStatusController(a.repos.User, a.logger, controller.LoginOptions{
			LocalLoginEnabled: a.authCfg.localLoginEnabled,
			OIDCStatus:        a.oidcStatus,
		}),
		channel:        controller.NewChannelController(a.moduleGate, a.minionSync, a.logger, a.env.ChannelSyncMaxSize),
		link:           controller.NewChannelLinkController(a.moduleGate, a.links),
		factory:        controller.NewFactoryLinkController(a.moduleGate, a.factoryModule, a.factoryLinks),
		skill:          controller.NewSkillController(a.skillService, a.logger),
		build:          controller.NewBuildController(a.builds, a.repos.Operation, a.logger, a.env.BuildFileMaxSize),
		compose:        controller.NewComposeController(a.composeTransfers(), a.logger),
		factoryCommand: controller.NewFactoryCommandController(a.factoryCommandTransfers(), a.logger),
		task:           controller.NewMinionTaskController(a.repos.MinionTask, a.minionFiles, a.repos.Operation, a.logger),
		fileBrowser:    controller.NewFileBrowserController(a.repos.MinionSession, a.fileBrowser, a.minionFiles, a.recordings, a.repos.Operation, a.logger),
		stream:         controller.NewMinionStreamController(a.minionStreams, a.repos.Operation, a.logger),
		terminal: controller.NewMinionTerminalController(a.minionTunnels, a.repos.MinionTask, a.repos.Operation,
			gql.WSOriginCheck(a.env.CORSAllowedOrigins), a.logger),
		media: controller.NewMinionMediaController(a.media, a.repos.MinionTask, a.repos.Operation,
			gql.WSOriginCheck(a.env.CORSAllowedOrigins), a.logger),
		desktop: controller.NewMinionDesktopController(a.minionTunnels, a.repos.MinionTask, a.credentialRefs, a.repos.Operation, a.recordings,
			controller.DesktopConfig{Guacd: a.env.Guacd, CoreHost: a.env.GuacdCoreHost}, gql.WSOriginCheck(a.env.CORSAllowedOrigins), a.logger),
		recording:     controller.NewRecordingController(a.recordings, a.repos.Operation, a.logger),
		operationFile: controller.NewOperationFileController(a.operationFiles, a.repos.Operation, a.logger),
		vpn:           controller.NewVPNController(a.minionTunnels, a.env.VPNClientDir, a.logger),
		wiki:          controller.NewWikiController(a.repos.WikiDocument, a.repos.Operation, a.env.HocuspocusTicketSecret, a.logger),

		// The runner and its pipeline are built in NewApp; this controller only
		// stages uploads, queues jobs and serves status and downloads.
		transfer: controller.NewWikiTransferController(
			a.transferRunner, a.repos.WikiTransferJob, a.repos.Operation, a.repos.WikiDocument,
			a.fileStore, a.logger,
			controller.WikiTransferControllerConfig{MaxUploadSize: a.env.WikiImportZipMaxSize},
		),

		// Hocuspocus callbacks: internal, HMAC-validated, not behind AuthN.
		webhook: wiki.NewWebhookHandler(a.presenceTracker, a.eventBus, a.env.HocuspocusWebhookSecret, a.logger),

		// Shared instances — see the field comment.
		wikiImage: a.wikiImageCtrl,
		wikiFile:  a.wikiFileCtrl,
	}

	// Single sign-on. A nil provider means OIDC_ENABLED=false, and the routes
	// are then not mounted at all.
	if a.oidcProvider != nil {
		c.oidc = controller.NewOIDCController(
			a.oidcProvider, a.repos.User, a.repos.Session, a.authProvider, a.tokenStore, a.eventBus, a.logger,
			ctrlCfg,
			controller.OIDCControllerConfig{
				Claims:                 oidcConfigFromEnv(a.env),
				AllowedOrigins:         a.env.CORSAllowedOrigins,
				HandshakeKey:           a.authCfg.oidcHandshakeKey,
				LinkExistingByUsername: a.env.OIDC.LinkExistingByUsername,
			},
		)
	}
	return c
}

// buildResolvers constructs the GraphQL business-logic layer.
//
// Order matters here: four resolvers take another resolver as a dependency,
// and the direction of each arrow is a deliberate choice about where a
// cross-domain join lives. wikiDoc must be built first because three others
// hold it.
func (a *App) buildResolvers() *resolvers {
	wikiDoc := resolver.NewWikiDocumentResolver(
		a.repos.WikiDocument, a.repos.WikiDocumentBackup,
		a.repos.Operation, a.repos.User,
		a.repos.WikiDocumentVisit,
		a.repos.Credential,
		a.repos.Hash,
		a.repos.Machine,
		a.repos.Task,
		a.eventBus, a.presenceTracker,
		a.hpClient,
		wiki.NewDrawingFileRenderer(a.hpClient, a.repos.WikiImage, a.imageStore),
		a.hpClient,
		a.hpClient,
	)

	// credential depends on wikiDoc for the backlinks field resolvers — the
	// cross-domain join lives on wikiDoc (where the wiki repo lives) so the
	// dependency arrow points from credentials → wiki, not the other way.
	credential := resolver.NewCredentialResolver(
		a.repos.Credential, a.repos.Operation, a.repos.User, wikiDoc, a.repos.Task, a.eventBus, a.credentialRefs,
	)

	// hash depends on credential because MarkHashCracked may need to create a
	// new credential inline — going through the credential resolver keeps the
	// validation, event publishing, and timeline write paths consistent. It
	// also depends on wikiDoc for backlinks, same shape as credential.
	hash := resolver.NewHashResolver(
		a.repos.Hash, a.repos.Credential, a.repos.Operation, a.repos.User, credential, wikiDoc, a.eventBus,
	)

	// machine depends on wikiDoc only to strip the inverse machine_references
	// index on machine hard-delete.
	machine := resolver.NewMachineResolver(
		a.repos.Machine, a.repos.MinionSession, a.repos.Operation, a.repos.User, wikiDoc, a.eventBus,
	)

	return &resolvers{
		user: resolver.NewUserResolver(a.repos.User, a.eventBus, a.repos.UserPreferences, a.repos.Operation),
		operation: resolver.NewOperationResolver(a.repos.Operation, a.repos.User,
			resolver.WithWikiDocumentRepo(a.repos.WikiDocument),
			resolver.WithWikiDocumentBackupRepo(a.repos.WikiDocumentBackup),
			resolver.WithCredentialRepo(a.repos.Credential),
			resolver.WithMachineRepo(a.repos.Machine),
			resolver.WithChannelEndpointRepo(a.repos.ChannelEndpoint),
			resolver.WithMinionTargetRepo(a.repos.MinionTarget),
			resolver.WithBuildCleanup(a.builds),
			resolver.WithMinionSessionRepo(a.repos.MinionSession),
			resolver.WithMinionSessionMarkRepo(a.repos.MinionMark),
			resolver.WithPortMemory(a.repos.PortMemory),
			resolver.WithMinionSessionFolderRepo(a.repos.MinionFolder),
			resolver.WithMinionTaskRepo(a.repos.MinionTask),
			resolver.WithMinionTaskEventRepo(a.repos.MinionTaskEvent),
			resolver.WithMinionFiles(a.minionFiles),
			resolver.WithRecordings(a.recordings),
			resolver.WithOperationFiles(a.operationFiles),
			resolver.WithFsEntryRepo(a.repos.FsEntry),
			resolver.WithRegEntryRepo(a.repos.RegEntry),
			resolver.WithMinionFeedbackRepo(a.repos.MinionFeedback),
			resolver.WithMinionIdentityRepo(a.repos.MinionIdentity),
			resolver.WithMinionSessionSpanRepo(a.repos.MinionSessionSpan),
			resolver.WithEventBus(a.eventBus)),
		session:    resolver.NewSessionResolver(a.repos.Session, a.repos.User, a.tokenStore, a.eventBus),
		wikiDoc:    wikiDoc,
		wikiVisit:  resolver.NewWikiDocumentVisitResolver(a.repos.WikiDocumentVisit, a.repos.WikiDocument, a.repos.Operation),
		credential: credential,
		hash:       hash,
		machine:    machine,
		task: resolver.NewTaskResolver(
			a.repos.Task, a.repos.Operation, a.repos.User, a.repos.WikiDocument, a.repos.Credential, a.eventBus,
		),
		timeline: resolver.NewTimelineResolver(
			a.repos.OperationEvent, a.repos.Operation, a.repos.User, a.eventBus,
		),
		apiKey:      resolver.NewAPIKeyResolver(a.repos.APIKey),
		agentKey:    resolver.NewAgentKeyResolver(a.repos.AgentKey, a.repos.Operation),
		focus:       resolver.NewFocusResolver(a.cache),
		agentAction: resolver.NewAgentActionResolver(a.repos.AgentAction, a.repos.Operation, a.repos.User),
		// module is the app-admin Modules surface. removeModule routes through
		// the lifecycle service so the GraphQL deregister and the RPC
		// deregister share one transition (registry update + gate bust +
		// audit + bus event).
		module: resolver.WithModuleCredentials(
			resolver.NewModuleResolver(a.repos.ModuleRegistry, a.moduleService, a.moduleMgmt, a.moduleLogs),
			a.moduleCreds,
		),
		skill: resolver.NewSkillResolver(a.skillService, a.repos.Skill, a.repos.SkillSubscription, a.repos.User),
		// Channel endpoints are operation data, authorized by operation role.
		endpoint: resolver.NewChannelEndpointResolver(a.endpoints, a.repos.Operation),
		// Builds too: operation data, authorized by operation role.
		builds: resolver.NewBuildResolver(a.builds, a.repos.Operation),
		minionSessions: resolver.WithSessionTimeline(resolver.WithSessionChannelSchemas(resolver.NewMinionSessionResolver(a.repos.MinionSession, a.repos.Operation, a.repos.User, a.repos.UserPreferences, a.repos.MinionReservation, a.repos.MinionMark, a.repos.Build, a.eventBus,
			a.repos.MinionTask, a.minionSync, a.repos.MinionFeedback, a.repos.MinionIdentity, a.repos.MinionFolder, a.repos.ModuleRegistry), a.endpoints), a.sessionTimeline),
		minionTasks: resolver.WithTaskRegBrowser(resolver.WithTaskProcessing(resolver.WithTaskMedia(resolver.WithTaskEvents(resolver.WithTaskProcessMarks(resolver.WithTaskFactoryCommands(resolver.WithTaskChannelSchemas(resolver.NewMinionTaskResolver(a.repos.MinionTask,
			a.repos.MinionSession, a.repos.Build, a.repos.ModuleRegistry, a.repos.User, a.repos.Operation, a.eventBus, a.minionFiles, a.minionStreams, a.fileBrowser,
			a.repos.MinionTarget, a.minionSync, a.minionSync, a.repos.MinionFeedback, a.credentialRefs, a.minionTunnels, a.recordings, a.taskComposites()), a.endpoints),
			a.taskFactoryCommands()), a.repos.MinionProcessMark, a.builtinProcessMarks), a.repos.MinionTaskEvent), a.mediaCutter()), a.taskProcessingService()), a.regBrowser),
		minionTargets:  resolver.NewMinionTargetResolver(a.minionTargets, a.repos.Build, a.repos.Operation),
		storage:        resolver.WithStorageOperationFiles(resolver.NewStorageResolver(a.storage), a.operationFiles, a.repos.Operation),
		operationFiles: resolver.WithOperationFileBuildArtifacts(resolver.NewOperationFileResolver(a.operationFiles, a.repos.Operation, a.repos.ModuleRegistry), a.builds),
	}
}

// factoryModule is a registered factory instance's module name, for the
// factory link's handshake: "" for an instance that is not a factory. (The
// channels' control link takes its module name from the registration gate,
// which also checks the channel carries minions.)
func (a *App) factoryModule(ctx context.Context, instance string) (string, error) {
	m, err := a.repos.ModuleRegistry.FindByInstance(ctx, instance)
	if err != nil {
		if repository.IsNotFound(err) {
			return "", nil
		}
		return "", err
	}
	if m.Type != protocol.ServiceFactory {
		return "", nil
	}
	return m.Name, nil
}

// terminalRecordings records the terminals' sessions for the tunnels
// (miniontunnels.TerminalRecordings), by the recordings service: each
// typed in, so the recording holds what was typed.
// mediaStopped tells of a media stream's task core stopped (no one
// watched it): its minion hears at once, and its watchers.
type mediaStopped struct {
	sync *minionsync.Service
	bus  eventbus.IEventBus
}

func (m mediaStopped) TaskStopped(t *models.MinionTask) {
	m.bus.Publish(eventbus.NewMinionTaskChangedEvent(eventbus.MinionTaskEventPayload{TaskID: t.TaskID.String(),
		SessionID: t.SessionID.String(), OperationID: t.OperationID.String()}))
	m.sync.Nudge(t.SessionID, false)
}

type terminalRecordings struct{ s *recordings.Service }

func (t terminalRecordings) BeginTerminal(ctx context.Context, b miniontunnels.TerminalBeginning) miniontunnels.TerminalRecorder {
	r := t.s.Begin(ctx, recordings.Beginning{TaskID: b.Task, Front: protocol.FrontTerminal, UserID: b.User.ID, Username: b.User.Name,
		Client: b.Client, Stream: b.Stream, Width: b.Cols, Height: b.Rows, Keys: true})
	if r == nil {
		// Not a nil Recorder in the interface: the stream is not recorded.
		return nil
	}
	return r
}

// taskComposites is the composite tasks' service for the task resolver: nil
// when there is none (a test's app).
func (a *App) taskComposites() resolver.TaskComposites {
	if a.composites == nil {
		return nil
	}
	return a.composites
}

// taskProcessingService is the task processing hooks service for the task
// resolver: nil when there is none (a test's app).
func (a *App) taskProcessingService() resolver.TaskProcessing {
	if a.taskProcessing == nil {
		return nil
	}
	return a.taskProcessing
}

// taskFactoryCommands is what runs factory commands' tasks, for the task
// resolver: nil when there is none (a test's app).
func (a *App) taskFactoryCommands() resolver.TaskFactoryCommands {
	if a.factoryCommands == nil {
		return nil
	}
	return a.factoryCommands
}

// composeTransfers is the task links' service for their controller, a
// composite task's and a factory command's alike: nil when there is none.
func (a *App) composeTransfers() controller.ComposeTransfers {
	if a.composites == nil && a.factoryCommands == nil {
		return nil
	}
	return taskTransfers{composites: a.composites, factory: a.factoryCommands}
}

// factoryCommandTransfers is the factory commands' links but their files, for
// their controller: nil when there is none.
func (a *App) factoryCommandTransfers() controller.FactoryCommandTransfers {
	if a.factoryCommands == nil {
		return nil
	}
	return a.factoryCommands
}

// taskTransfers serves the links of composite and factory command tasks
// alike (/api/factory/tasks/, one key): a task's files go to the service that
// runs it; data and output are composite tasks' alone.
type taskTransfers struct {
	composites *composites.Service
	factory    *factorycommands.Service
}

func (t taskTransfers) CheckLink(path, expires, sig string) error {
	if t.composites != nil {
		return t.composites.CheckLink(path, expires, sig)
	}
	return t.factory.CheckLink(path, expires, sig)
}

func (t taskTransfers) Data(ctx context.Context, task uuid.UUID) ([]byte, error) {
	if t.composites == nil {
		return nil, composites.ErrNotFound
	}
	return t.composites.Data(ctx, task)
}

func (t taskTransfers) Out(ctx context.Context, task uuid.UUID) ([]byte, error) {
	if t.composites == nil {
		return nil, composites.ErrNotFound
	}
	return t.composites.Out(ctx, task)
}

func (t taskTransfers) File(ctx context.Context, task, file uuid.UUID) (io.ReadCloser, *models.MinionFile, error) {
	if ok, err := t.isFactory(ctx, task); err != nil || ok {
		if err != nil {
			return nil, nil, err
		}
		return t.factory.File(ctx, task, file)
	}
	if t.composites == nil {
		return nil, nil, composites.ErrNotFound
	}
	return t.composites.File(ctx, task, file)
}

func (t taskTransfers) PutFile(ctx context.Context, task uuid.UUID, name string, body io.Reader, size int64) (protocol.BuildFile, error) {
	if ok, err := t.isFactory(ctx, task); err != nil || ok {
		if err != nil {
			return protocol.BuildFile{}, err
		}
		return t.factory.PutFile(ctx, task, name, body, size)
	}
	if t.composites == nil {
		return protocol.BuildFile{}, composites.ErrTaskEnded
	}
	return t.composites.PutFile(ctx, task, name, body, size)
}

func (t taskTransfers) PutPayload(ctx context.Context, task uuid.UUID, body io.Reader, size int64) error {
	if t.composites == nil {
		return composites.ErrTaskEnded
	}
	return t.composites.PutPayload(ctx, task, body, size)
}

// isFactory: task is a factory command's, whose links are the factory
// commands' service's.
func (t taskTransfers) isFactory(ctx context.Context, task uuid.UUID) (bool, error) {
	if t.factory == nil {
		return false, nil
	}
	return t.factory.IsFactoryTask(ctx, task)
}

// mediaCutter is the media streams' service for the task resolver; nil
// (no interface holding a nil pointer) when there is none.
func (a *App) mediaCutter() resolver.MediaCutter {
	if a.media == nil {
		return nil
	}
	return a.media
}
