// Package taskprocessing runs 1-shot preprocess and postprocess hooks for
// regular minion commands (docs: contracts/task-processing).
package taskprocessing

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/factorytokens"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// Tasks is what the service reads and writes of tasks
// (repository.IMinionTaskRepository).
type Tasks interface {
	FindByTaskID(ctx context.Context, taskID uuid.UUID) (*models.MinionTask, error)
	Parts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error)
	OutParts(ctx context.Context, taskID uuid.UUID) ([]models.MinionTaskPart, error)
	repository.IMinionTaskProcessingRepository
}

// Sessions finds a task's session.
type Sessions interface {
	FindBySessionID(ctx context.Context, sessionID uuid.UUID) (*models.MinionSession, error)
}

// Builds finds a session's build.
type Builds interface {
	FindByBuildID(ctx context.Context, buildID uuid.UUID) (*models.Build, error)
}

// Schemas finds the build schema a session uses.
type Schemas interface {
	SessionSchemaOf(ctx context.Context, b *models.Build) (*models.ModuleBuildSchema, error)
}

// Modules lists the active registered module instances.
type Modules interface {
	ListActive(ctx context.Context) ([]models.Module, error)
}

// Users names who queued a task, for its call's actor.
type Users interface {
	FindByIDs(ctx context.Context, ids []uuid.UUID) ([]models.User, error)
}

// Credentials resolves credentials named by a task's params for preprocess.
type Credentials interface {
	Resolve(ctx context.Context, operationID uuid.UUID, ids []uuid.UUID) (map[string]protocol.Credential, map[string]int64, error)
}

// Caller makes a call over the control plane (messaging.RPCClient).
type Caller interface {
	Call(ctx context.Context, queue, opType string, payload any, timeout time.Duration) (protocol.ReplyEnvelope, error)
}

// Links signs the HTTP links a call carries.
type Links interface {
	Sign(path string, expires time.Time) string
}

// Files manages task files and result files (minionfiles.Service).
type Files interface {
	File(ctx context.Context, taskID uuid.UUID) (*models.MinionFile, error)
	FileByID(ctx context.Context, fileID uuid.UUID) (*models.MinionFile, error)
	Open(ctx context.Context, fileID uuid.UUID) (io.ReadCloser, *models.MinionFile, error)
	PutFactoryFileSized(ctx context.Context, operationID, forTask, by uuid.UUID, name string, body io.Reader, size int64) (*models.MinionFile, error)
	DropTaskFile(ctx context.Context, fileID uuid.UUID) error
	ReleaseTaskFile(ctx context.Context, fileID uuid.UUID) error
	AdoptFactoryFiles(ctx context.Context, task *models.MinionTask, ids []uuid.UUID) error
}

// FileBrowser is notified when a postprocessed task finishes.
type FileBrowser interface {
	TaskEnded(ctx context.Context, task *models.MinionTask)
}

// Queuer validates wire args returned by factory.preprocess and moves the
// task from PREPROCESSING to QUEUED.
type Queuer interface {
	DispatchPreprocessed(ctx context.Context, t *models.MinionTask, wireArgs map[string]any, ctxBytes []byte) (*models.MinionTask, error)
}

// Refusal is returned by Queuer when preprocess's wire args fail core checks.
type Refusal struct{ Reason string }

func (r *Refusal) Error() string { return r.Reason }

// Nudger tells a session's minion core has a queued task for it.
type Nudger interface {
	Nudge(session uuid.UUID, streams bool)
}

// Config tunes the service.
type Config struct {
	CallTimeout time.Duration
	Tick        time.Duration
	Workers     int
	Retry       time.Duration
}

// DefaultConfig returns sensible defaults.
func DefaultConfig() Config {
	return Config{CallTimeout: 10 * time.Second, Tick: 2 * time.Second, Workers: 8, Retry: time.Second}
}

// ErrNotProcessing is returned by StopTask when a task is not in
// PREPROCESSING or POSTPROCESSING.
var ErrNotProcessing = errors.New("task is not preprocessing or postprocessing")

// Service drives factory.preprocess and factory.postprocess calls.
type Service struct {
	cfg         Config
	tasks       Tasks
	sessions    Sessions
	builds      Builds
	schemas     Schemas
	modules     Modules
	users       Users
	creds       Credentials
	rpc         Caller
	links       Links
	files       Files
	fileBrowser FileBrowser
	regBrowser  RegBrowser
	queuer      Queuer
	nudger      Nudger
	tokens      *factorytokens.Service
	bus         eventbus.IEventBus
	logger      *zap.Logger
	id          string
	now         func() time.Time

	work    chan uuid.UUID
	mu      sync.Mutex
	queued  map[uuid.UUID]bool
	locks   map[uuid.UUID]*taskLock
	preOut  map[uuid.UUID]map[uuid.UUID]bool
	waiting map[string]int

	stopped chan struct{}
	wg      sync.WaitGroup
}

type taskLock struct {
	mu   sync.Mutex
	refs int
}

// New creates a task processing service; Start runs it.
func New(cfg Config, tasks Tasks, sessions Sessions, builds Builds, schemas Schemas, modules Modules, users Users,
	creds Credentials, rpc Caller, links Links, files Files, bus eventbus.IEventBus, logger *zap.Logger) *Service {
	def := DefaultConfig()
	if cfg.CallTimeout <= 0 {
		cfg.CallTimeout = def.CallTimeout
	}
	if cfg.Tick <= 0 {
		cfg.Tick = def.Tick
	}
	if cfg.Workers <= 0 {
		cfg.Workers = def.Workers
	}
	if cfg.Retry <= 0 {
		cfg.Retry = def.Retry
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		cfg: cfg, tasks: tasks, sessions: sessions, builds: builds, schemas: schemas, modules: modules,
		users: users, creds: creds, rpc: rpc, links: links, files: files, bus: bus, logger: logger,
		id: uuid.NewString(), now: func() time.Time { return time.Now().UTC() },
		work: make(chan uuid.UUID, 4096), queued: map[uuid.UUID]bool{}, locks: map[uuid.UUID]*taskLock{},
		preOut: map[uuid.UUID]map[uuid.UUID]bool{}, waiting: map[string]int{}, stopped: make(chan struct{}),
	}
}

// WithQueuer attaches the task resolver that validates and dispatches
// preprocessed tasks.
func (s *Service) WithQueuer(q Queuer) *Service {
	s.queuer = q
	return s
}

// WithNudger attaches the session nudger.
func (s *Service) WithNudger(n Nudger) *Service {
	s.nudger = n
	return s
}

// WithFileBrowser attaches the file browser notified when postprocessing ends.
func (s *Service) WithFileBrowser(fb FileBrowser) *Service {
	s.fileBrowser = fb
	return s
}

// RegBrowser updates Windows registry snapshots when postprocess finishes.
type RegBrowser interface {
	TaskEnded(ctx context.Context, task *models.MinionTask)
}

func (s *Service) WithRegBrowser(rb RegBrowser) *Service {
	s.regBrowser = rb
	return s
}

// WithTokens attaches the factory task token service for commands declaring api_scopes.
func (s *Service) WithTokens(tok *factorytokens.Service) *Service {
	s.tokens = tok
	return s
}

// Start runs the workers and the due-task ticker.
func (s *Service) Start() {
	for range s.cfg.Workers {
		s.wg.Add(1)
		go s.worker()
	}
	s.wg.Add(1)
	go s.ticker()
}

// Stop stops workers and waits for in-flight steps to finish.
func (s *Service) Stop() {
	close(s.stopped)
	s.wg.Wait()
}

func (s *Service) worker() {
	defer s.wg.Done()
	for {
		select {
		case <-s.stopped:
			return
		case id := <-s.work:
			s.mu.Lock()
			delete(s.queued, id)
			s.mu.Unlock()
			s.step(context.Background(), id)
		}
	}
}

func (s *Service) ticker() {
	defer s.wg.Done()
	t := time.NewTicker(s.cfg.Tick)
	defer t.Stop()
	for {
		s.tick(context.Background())
		select {
		case <-s.stopped:
			return
		case <-t.C:
		}
	}
}

func (s *Service) tick(ctx context.Context) {
	due, err := s.tasks.ProcessDue(ctx, s.now(), 256)
	if err != nil {
		s.logger.Error("taskprocessing: list due tasks", zap.Error(err))
		return
	}
	for _, id := range due {
		s.Nudge(id)
	}
}

// Nudge schedules task for immediate processing.
func (s *Service) Nudge(task uuid.UUID) {
	s.mu.Lock()
	if s.queued[task] {
		s.mu.Unlock()
		return
	}
	s.queued[task] = true
	s.mu.Unlock()
	select {
	case s.work <- task:
	default:
		s.mu.Lock()
		delete(s.queued, task)
		s.mu.Unlock()
	}
}

// Started notifies the service that a task entered PREPROCESSING.
func (s *Service) Started(t *models.MinionTask) { s.Nudge(t.TaskID) }

// Deciding reports whether a factory.preprocess call is currently in flight
// for session (so a reverse-call check-in gets a short poll).
func (s *Service) Deciding(session uuid.UUID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.preOut[session]) > 0
}

func (s *Service) callOut(instance string, session, task uuid.UUID, isPre bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.waiting[instance]++
	if isPre {
		if s.preOut[session] == nil {
			s.preOut[session] = map[uuid.UUID]bool{}
		}
		s.preOut[session][task] = true
	}
}

func (s *Service) callIn(instance string, session, task uuid.UUID, isPre bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.waiting[instance]--; s.waiting[instance] <= 0 {
		delete(s.waiting, instance)
	}
	if isPre {
		delete(s.preOut[session], task)
		if len(s.preOut[session]) == 0 {
			delete(s.preOut, session)
		}
	}
}

func (s *Service) lock(task uuid.UUID) *taskLock {
	s.mu.Lock()
	l, ok := s.locks[task]
	if !ok {
		l = &taskLock{}
		s.locks[task] = l
	}
	l.refs++
	s.mu.Unlock()
	l.mu.Lock()
	return l
}

func (s *Service) unlock(task uuid.UUID, l *taskLock) {
	l.mu.Unlock()
	s.mu.Lock()
	l.refs--
	if l.refs == 0 {
		delete(s.locks, task)
	}
	s.mu.Unlock()
}

// StopTask immediately cancels a task in PREPROCESSING or POSTPROCESSING.
func (s *Service) StopTask(ctx context.Context, t *models.MinionTask) (*models.MinionTask, error) {
	if !t.ProcessingHook() {
		return nil, ErrNotProcessing
	}
	after, err := s.tasks.EndProcess(ctx, t.TaskID, models.MinionTaskCancelled, nil, "", s.now())
	if err != nil {
		return nil, err
	}
	s.releaseInputFiles(ctx, after)
	s.publish(after)
	return after, nil
}

func (s *Service) releaseInputFiles(ctx context.Context, t *models.MinionTask) {
	if s.files == nil || t == nil {
		return
	}
	if t.Processing != nil {
		for _, id := range t.Processing.Files {
			_ = s.files.ReleaseTaskFile(ctx, id)
		}
	}
	if t.CommandCtl != nil && t.CommandCtl.UploadedFileID != nil {
		_ = s.files.DropTaskFile(ctx, *t.CommandCtl.UploadedFileID)
	}
}

func (s *Service) publish(t *models.MinionTask) {
	if s.bus == nil || t == nil {
		return
	}
	s.bus.Publish(eventbus.NewMinionTaskChangedEvent(eventbus.MinionTaskEventPayload{
		TaskID: t.TaskID.String(), SessionID: t.SessionID.String(), OperationID: t.OperationID.String(),
	}))
}
