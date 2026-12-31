package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/logoscore/logos-core/core/pkg/skills"
	"go.uber.org/zap"
)

// recordsWorld is a server whose host, credential, hash, task, wiki and
// timeline resolvers are fakes over records held here, in three operations:
// A, which the key is scoped to; B, where the owner is a member but the key
// is not scoped; and the synthetic Public one. The fakes do not authorize, as
// the real resolvers do: what is under test is this package's own checks.
type recordsWorld struct {
	owner, colleague uuid.UUID
	opA, opB         uuid.UUID

	ops      *recordsOps
	machines *recordsMachines
	creds    *recordsCreds
	hashes   *recordsHashes
	tasks    *recordsTasks
	wiki     *recordsWiki
	timeline *recordsTimeline
	cache    *memCache
	audit    chan auditJob
}

func newRecordsWorld(t *testing.T, agent func(*gqlctx.AgentInfo)) (*Server, *recordsWorld, context.Context) {
	t.Helper()
	w := &recordsWorld{owner: uuid.New(), colleague: uuid.New(), opA: uuid.New(), opB: uuid.New()}
	w.ops = &recordsOps{byID: map[uuid.UUID]models.Operation{
		w.opA: {OperationID: w.opA, Name: "Nightfall", Members: []models.OperationMember{
			{UserID: w.owner, Role: models.OperationRoleOperator}, {UserID: w.colleague, Role: models.OperationRoleOperator}}},
		w.opB: {OperationID: w.opB, Name: "Daybreak", Members: []models.OperationMember{
			{UserID: w.owner, Role: models.OperationRoleAdmin}}},
	}}
	w.machines = &recordsMachines{byID: map[uuid.UUID]*models.Machine{}}
	w.creds = &recordsCreds{byID: map[uuid.UUID]*models.Credential{}}
	w.hashes = &recordsHashes{byID: map[uuid.UUID]*models.Hash{}}
	w.tasks = &recordsTasks{byID: map[uuid.UUID]*models.Task{}}
	w.wiki = &recordsWiki{byID: map[uuid.UUID]*models.WikiDocument{}}
	w.timeline = &recordsTimeline{}
	w.cache = newMemCache()
	w.audit = make(chan auditJob, 64)

	s := &Server{
		deps: Deps{
			Machines: w.machines, Credentials: w.creds, Hashes: w.hashes, Tasks: w.tasks,
			WikiDocs: w.wiki, Timeline: w.timeline, OperationRepo: w.ops,
			Cache: w.cache, Logger: zap.NewNop(),
		},
		audit: w.audit,
	}
	info := &gqlctx.AgentInfo{
		AgentKeyID: uuid.NewString(), Name: "Claude",
		OperationScopes: []uuid.UUID{w.opA},
		MaxRole:         models.OperationRoleOperator, AllowWrites: true,
	}
	if agent != nil {
		agent(info)
	}
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{
		UserID: w.owner.String(), Username: "alice", Roles: []string{"user"}, Agent: info,
	})
	return s, w, ctx
}

// audited drains the audit jobs recorded so far.
func (w *recordsWorld) audited() []auditJob {
	var out []auditJob
	for {
		select {
		case job := <-w.audit:
			out = append(out, job)
		default:
			return out
		}
	}
}

// decode reads a payload back as the agent would.
func decode[T any](t *testing.T, payload any) T {
	t.Helper()
	var out T
	if err := json.Unmarshal([]byte(mustJSON(t, payload)), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// pageOf is the envelope of every list tool, as JSON.
type pageOf struct {
	Returned   int             `json:"returned"`
	NextCursor string          `json:"nextCursor"`
	Notes      []string        `json:"notes"`
	Items      json.RawMessage `json:"items"`
}

func cursorAt(i int) string { return fmt.Sprintf("c%02d", i) }

// pageInfo is a connection's page info with more after it.
func pageInfo(last int) *pagination.PageInfo {
	end := cursorAt(last)
	return &pagination.PageInfo{HasNextPage: true, EndCursor: &end}
}

// --- operations --------------------------------------------------------------

type recordsOps struct {
	repository.IOperationRepository
	byID map[uuid.UUID]models.Operation
	fail error // a database that does not answer
}

func (o *recordsOps) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	if models.IsPublicOperation(id) {
		return models.SynthesizePublicOperation(), nil
	}
	if o.fail != nil {
		return models.Operation{}, o.fail
	}
	if op, ok := o.byID[id]; ok {
		return op, nil
	}
	// As the repository answers a miss.
	return models.Operation{}, fmt.Errorf("operation %s: %w", id, repository.ErrNotFound)
}

func (o *recordsOps) FindByMemberID(_ context.Context, user uuid.UUID) ([]models.Operation, error) {
	var out []models.Operation
	for _, op := range o.byID {
		for _, m := range op.Members {
			if m.UserID == user {
				out = append(out, op)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// --- machines ----------------------------------------------------------------

type recordsMachines struct {
	resolver.IMachineResolver
	byID    map[uuid.UUID]*models.Machine
	conn    *model.MachineConnection
	err     error
	search  *string
	after   *string
	created *model.CreateMachineInput
	updated *model.UpdateMachineInput
}

func (m *recordsMachines) Machine(_ context.Context, id string) (*models.Machine, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid machine ID")
	}
	if machine, ok := m.byID[uid]; ok {
		return machine, nil
	}
	return nil, errors.New("machine not found")
}

func (m *recordsMachines) Machines(_ context.Context, _ string, search *string, _ *model.MachineSortField, _ *model.SortDirection,
	_ *int, after *string, _ *int, _ *string) (*model.MachineConnection, error) {
	m.search, m.after = search, after
	if m.err != nil {
		return nil, m.err
	}
	if m.conn == nil {
		return &model.MachineConnection{TotalCount: 3}, nil
	}
	return m.conn, nil
}

func (m *recordsMachines) CreateMachine(_ context.Context, opID string, in model.CreateMachineInput) (*models.Machine, error) {
	m.created = &in
	return &models.Machine{MachineID: uuid.New(), OperationID: uuid.MustParse(opID), Hostname: in.Hostname}, nil
}

func (m *recordsMachines) UpdateMachine(_ context.Context, id string, in model.UpdateMachineInput) (*models.Machine, error) {
	m.updated = &in
	machine, err := m.Machine(context.Background(), id)
	if err != nil {
		return nil, err
	}
	out := *machine
	if in.Hostname != nil {
		out.Hostname = *in.Hostname
	}
	return &out, nil
}

// --- credentials -------------------------------------------------------------

type recordsCreds struct {
	resolver.ICredentialResolver
	byID map[uuid.UUID]*models.Credential
	conn *model.CredentialConnection
}

func (c *recordsCreds) Credential(_ context.Context, id string) (*models.Credential, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid credential ID")
	}
	if cred, ok := c.byID[uid]; ok {
		return cred, nil
	}
	return nil, errors.New("credential not found")
}

func (c *recordsCreds) Credentials(context.Context, string, *string, []model.CredentialSearchField, *models.CredentialType,
	[]models.CredentialType, []string, []models.CredentialValidity, *model.CredentialSortField, *model.SortDirection,
	*int, *string, *int, *string) (*model.CredentialConnection, error) {
	if c.conn == nil {
		return &model.CredentialConnection{TotalCount: 4}, nil
	}
	return c.conn, nil
}

func (c *recordsCreds) Usage(context.Context, *models.Credential) (*model.CredentialUsage, error) {
	return nil, nil
}

func (c *recordsCreds) UpdateCredential(_ context.Context, id string, in model.UpdateCredentialInput) (*models.Credential, error) {
	cred, err := c.Credential(context.Background(), id)
	if err != nil {
		return nil, err
	}
	out := *cred
	if in.Type != nil {
		out.Type = *in.Type
	}
	if in.Validity != nil {
		out.Validity = *in.Validity
	}
	return &out, nil
}

func (c *recordsCreds) AddCredentialComment(_ context.Context, id, text string) (*models.Credential, error) {
	cred, err := c.Credential(context.Background(), id)
	if err != nil {
		return nil, err
	}
	out := *cred
	out.Comments = append(out.Comments, models.CredentialComment{Text: text})
	return &out, nil
}

// --- hashes ------------------------------------------------------------------

type recordsHashes struct {
	resolver.IHashResolver
	byID     map[uuid.UUID]*models.Hash
	conn     *model.HashConnection
	statuses []models.HashStatus
	created  *model.CreateHashInput
	updated  *model.UpdateHashInput
	imported *model.BulkImportHashesInput
	cracked  *model.MarkHashCrackedInput
}

func (h *recordsHashes) Hash(_ context.Context, id string) (*models.Hash, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid hash ID")
	}
	if hash, ok := h.byID[uid]; ok {
		return hash, nil
	}
	return nil, errors.New("hash not found")
}

func (h *recordsHashes) Hashes(_ context.Context, _ string, _ *string, statuses []models.HashStatus, _ []string, _ *bool,
	_ *int, _ *string, _ *int, _ *string) (*model.HashConnection, error) {
	h.statuses = statuses
	if h.conn == nil {
		return &model.HashConnection{TotalCount: 5}, nil
	}
	return h.conn, nil
}

func (h *recordsHashes) CreateHash(_ context.Context, opID string, in model.CreateHashInput) (*models.Hash, error) {
	h.created = &in
	return &models.Hash{HashID: uuid.New(), OperationID: uuid.MustParse(opID), Value: in.Value}, nil
}

func (h *recordsHashes) UpdateHash(_ context.Context, id string, in model.UpdateHashInput) (*models.Hash, error) {
	h.updated = &in
	return h.Hash(context.Background(), id)
}

func (h *recordsHashes) BulkImportHashes(_ context.Context, _ string, in model.BulkImportHashesInput) (*model.BulkImportHashesResult, error) {
	h.imported = &in
	return &model.BulkImportHashesResult{Added: 2, Skipped: 1}, nil
}

func (h *recordsHashes) MarkHashCracked(_ context.Context, id string, in model.MarkHashCrackedInput) (*models.Hash, error) {
	h.cracked = &in
	hash, err := h.Hash(context.Background(), id)
	if err != nil {
		return nil, err
	}
	out := *hash
	out.Status = models.HashStatusCracked
	return &out, nil
}

func (h *recordsHashes) SourceHashesForCredential(context.Context, *models.Credential) ([]*models.Hash, error) {
	return nil, nil
}

// --- tasks -------------------------------------------------------------------

type recordsTasks struct {
	resolver.ITaskResolver
	byID       map[uuid.UUID]*models.Task
	conn       *model.TaskConnection
	backlinks  []*models.Task
	created    *model.CreateTaskInput
	updated    *model.UpdateTaskInput
	staged     *model.ChangeTaskStageInput
	assignees  []string
	wikiLinked []string
	credLinked []string
	// foreign are ids the resolver refuses as in another operation, the way
	// AddTaskWikiReference does without authorizing the target.
	foreign map[string]bool
}

func (r *recordsTasks) Task(_ context.Context, id string) (*models.Task, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid task ID")
	}
	if task, ok := r.byID[uid]; ok {
		return task, nil
	}
	return nil, errors.New("task not found")
}

func (r *recordsTasks) Tasks(context.Context, string, *models.TaskStage, []models.TaskStage, *int, *int, *int, *int, *string,
	*int, *string, *int, *string) (*model.TaskConnection, error) {
	if r.conn == nil {
		return &model.TaskConnection{TotalCount: 6}, nil
	}
	return r.conn, nil
}

func (r *recordsTasks) CreateTask(_ context.Context, in model.CreateTaskInput) (*models.Task, error) {
	r.created = &in
	task := &models.Task{TaskID: uuid.New(), OperationID: uuid.MustParse(in.OperationID), Name: in.Name}
	r.byID[task.TaskID] = task
	return task, nil
}

func (r *recordsTasks) UpdateTask(_ context.Context, id string, in model.UpdateTaskInput) (*models.Task, error) {
	r.updated = &in
	return r.Task(context.Background(), id)
}

func (r *recordsTasks) ChangeTaskStage(_ context.Context, in model.ChangeTaskStageInput) (*models.Task, error) {
	r.staged = &in
	return r.Task(context.Background(), in.TaskID)
}

func (r *recordsTasks) SetTaskAssignees(_ context.Context, id string, assignees []string) (*models.Task, error) {
	r.assignees = assignees
	return r.Task(context.Background(), id)
}

func (r *recordsTasks) AddTaskWikiReference(_ context.Context, taskID, wikiID string) (*models.Task, error) {
	if r.foreign[wikiID] {
		return nil, errors.New("wiki document is not in the task's operation")
	}
	r.wikiLinked = append(r.wikiLinked, wikiID)
	return r.Task(context.Background(), taskID)
}

func (r *recordsTasks) AddTaskCredentialReference(_ context.Context, taskID, credID string) (*models.Task, error) {
	if r.foreign[credID] {
		return nil, errors.New("credential is not in the task's operation")
	}
	r.credLinked = append(r.credLinked, credID)
	return r.Task(context.Background(), taskID)
}

func (r *recordsTasks) TaskBacklinksForCredential(context.Context, *models.Credential) ([]*models.Task, error) {
	return r.backlinks, nil
}

// --- wiki --------------------------------------------------------------------

type recordsWiki struct {
	resolver.IWikiDocumentResolver
	byID map[uuid.UUID]*models.WikiDocument
}

func (r *recordsWiki) WikiDocument(_ context.Context, id string) (*models.WikiDocument, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid document ID")
	}
	if doc, ok := r.byID[uid]; ok {
		return doc, nil
	}
	return nil, errors.New("document not found")
}

func (r *recordsWiki) WikiDocumentTree(context.Context, string) ([]*models.WikiDocument, error) {
	return []*models.WikiDocument{{}, {}, {}, {}, {}, {}, {}}, nil
}

func (r *recordsWiki) CredentialBacklinks(context.Context, *models.Credential) ([]*models.WikiDocument, error) {
	return nil, nil
}

// --- timeline ----------------------------------------------------------------

type recordsTimeline struct {
	resolver.ITimelineResolver
	conn    *model.TimelineEventConnection
	after   *string
	date    string
	created *model.CreateCustomTimelineEventInput
}

func (r *recordsTimeline) TimelineEventsByDay(_ context.Context, _ string, date string, _ string, _ *repository.TimelineGranularity,
	_ []string, _ []string, _ *int, after *string) (*model.TimelineEventConnection, error) {
	r.after, r.date = after, date
	if r.conn == nil {
		return &model.TimelineEventConnection{PageInfo: &pagination.PageInfo{}}, nil
	}
	return r.conn, nil
}

func (r *recordsTimeline) ActorLabels(_ context.Context, events []*models.OperationEvent) []string {
	out := make([]string, len(events))
	for i := range out {
		out[i] = "Claude (via alice)"
	}
	return out
}

func (r *recordsTimeline) CreateCustomTimelineEvent(_ context.Context, opID string, in model.CreateCustomTimelineEventInput) (*models.OperationEvent, error) {
	r.created = &in
	return &models.OperationEvent{EventID: uuid.New(), OperationID: uuid.MustParse(opID), SubjectName: in.Name}, nil
}

// --- skills ------------------------------------------------------------------

// skillsService is a registry over the in-memory fakes of
// skills_transport_test.go.
func skillsService(repo *memSkillRepo) *skills.Service {
	return skills.NewService(repo, &memSubs{}, &memSkillStore{objects: map[string][]byte{}}, 1<<20, zap.NewNop())
}
