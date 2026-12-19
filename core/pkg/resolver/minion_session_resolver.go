package resolver

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/sessiontimeline"
	"github.com/logoscore/logos-core/core/pkg/textenc"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

// Minion sessions over GraphQL (minion_sessions.graphql): read-only, opened
// by pkg/minionsync. Viewers of an operation read them.

// IMinionSessionResolver is the business logic behind minion_sessions.graphql.
type IMinionSessionResolver interface {
	// Connections is MinionSession.connections: its build's, read when
	// asked (the session was authorized with it).
	Connections(ctx context.Context, s *model.MinionSession) ([]*model.MinionConnection, error)
	MinionSessions(ctx context.Context, operationID string, archived *bool, folderID *string, search *string, filters []*model.MinionSessionFilterInput, sort *model.MinionSessionSortInput, delegatesFor *model.MinionDelegatesForInput, first *int, after *string, last *int, before *string) (*model.MinionSessionConnection, error)
	MinionSessionValues(ctx context.Context, operationID string, column string) ([]string, error)
	MinionSession(ctx context.Context, id string) (*model.MinionSession, error)
	// MinionSessionsLayout and SetMinionSessionsLayout are the caller's own
	// Sessions table layout.
	MinionSessionsLayout(ctx context.Context) (*model.MinionSessionsLayout, error)
	SetMinionSessionsLayout(ctx context.Context, layout *model.MinionSessionsLayoutInput) (*model.MinionSessionsLayout, error)
	// SetMinionSessionAddress picks the address a session shows; nil goes
	// back to core's guess.
	SetMinionSessionAddress(ctx context.Context, id string, address *string) (*model.MinionSession, error)
	SetMinionSessionOutputEncoding(ctx context.Context, id string, encoding *string) (*model.MinionSession, error)
	// SetMinionSessionMaxTasks sets the operator's limit of tasks at once,
	// which core sends the minion (the outbox) until it says it has it.
	SetMinionSessionMaxTasks(ctx context.Context, id string, max int) (*model.MinionSession, error)
	// MinionFeedback is a session's feedback, a page at a time;
	// MarkMinionFeedbackRead marks it read for everyone.
	MinionFeedback(ctx context.Context, sessionID string, level, search, after *string, first *int) (*model.MinionFeedbackPage, error)
	MinionIdentities(ctx context.Context, sessionID string, after *string, first *int) (*model.MinionIdentityPage, error)
	MinionSessionTimeline(ctx context.Context, sessionID string, from, to *string) (*model.MinionSessionTimeline, error)
	MarkMinionFeedbackRead(ctx context.Context, id string) (*model.MinionSession, error)
	// SetMinionFeedbackIgnored ignores the kind of a feedback entry in its
	// session, for everyone, or stops; RemoveMinionFeedbackIgnore takes a
	// rule away by its id; FeedbackIgnores is MinionSession.feedbackIgnores.
	SetMinionFeedbackIgnored(ctx context.Context, id string, ignored bool) (*model.MinionSession, error)
	RemoveMinionFeedbackIgnore(ctx context.Context, sessionID, ruleID string) (*model.MinionSession, error)
	FeedbackIgnores(ctx context.Context, s *model.MinionSession) ([]*model.MinionFeedbackIgnore, error)
	// RunningTasks is MinionSession.runningTasks: its tasks the minion has
	// and has not ended.
	RunningTasks(ctx context.Context, s *model.MinionSession) (int, error)
	// RunningTunnels counts its tunnel tasks running, which RunningTasks
	// leaves out: they hold no place in max_tasks.
	RunningTunnels(ctx context.Context, s *model.MinionSession) (int, error)
	// SetMinionSessionMark and SetMinionSessionsMark mark sessions for the
	// caller alone.
	SetMinionSessionMark(ctx context.Context, id string, mark *model.MinionSessionMarkInput) (*model.MinionSession, error)
	SetMinionSessionsMark(ctx context.Context, operationID string, ids []string, matching *model.MinionSessionMatchInput, mark *model.MinionSessionMarkInput) (int, error)
	// SetMinionSessionDescription replaces a session's description.
	SetMinionSessionDescription(ctx context.Context, id string, description string) (*model.MinionSession, error)
	// SetMinionSessionArchived archives a session or restores it.
	SetMinionSessionArchived(ctx context.Context, id string, archived bool) (*model.MinionSession, error)
	// SetMinionSessionsArchived archives or restores many: by ids, or every
	// one matching a list's view, search and filters.
	SetMinionSessionsArchived(ctx context.Context, operationID string, ids []string, matching *model.MinionSessionMatchInput, archived bool) (int, error)
	// An operation's folders of sessions (minion_session_folders.go).
	MinionSessionFolders(ctx context.Context, operationID string) ([]*model.MinionSessionFolder, error)
	MinionSessionCount(ctx context.Context, operationID string) (int, error)
	CreateMinionSessionFolder(ctx context.Context, operationID string, in model.MinionSessionFolderInput) (*model.MinionSessionFolder, error)
	UpdateMinionSessionFolder(ctx context.Context, id string, in model.MinionSessionFolderInput) (*model.MinionSessionFolder, error)
	MoveMinionSessionFolder(ctx context.Context, id string, before *string) ([]*model.MinionSessionFolder, error)
	DeleteMinionSessionFolder(ctx context.Context, id string) (bool, error)
	SetMinionSessionsFolder(ctx context.Context, operationID string, ids []string, matching *model.MinionSessionMatchInput, folderID *string) (int, error)
	// Load reads one session for a subscription event, already authorized
	// by the subscription's filter; nil when it cannot be read.
	Load(ctx context.Context, sessionID string) *model.MinionSession
}

type minionSessionResolver struct {
	// channels are the channels' connection schemas
	// (WithSessionChannelSchemas); nil leaves a minion's own connection's
	// params as it said them.
	channels      TaskChannelSchemas
	sessions      repository.IMinionSessionRepository
	operationRepo repository.IOperationRepository
	userRepo      repository.IUserRepository
	preferences   repository.IUserPreferencesRepository
	reservations  repository.IMinionSessionReservationRepository
	marks         repository.IMinionSessionMarkRepository
	folders       repository.IMinionSessionFolderRepository
	builds        repository.IBuildRepository
	bus           eventbus.IEventBus
	tasks         SessionTasks
	limits        MaxTasksSetter
	feedback      repository.IMinionFeedbackRepository
	identities    repository.IMinionIdentityRepository
	// schemas are the factories' build schemas: which builds' minions can
	// be delegates; nil, none can.
	schemas  SessionSchemas
	timeline *sessiontimeline.Service
}

// SessionSchemas are the factories' build schemas (the module registry):
// the latest by factory kind, and the one a build was built with.
type SessionSchemas interface {
	LatestBuildSchemas(ctx context.Context) (map[string]*models.ModuleBuildSchema, error)
	SessionSchemaOf(ctx context.Context, b *models.Build) (*models.ModuleBuildSchema, error)
}

// SessionTasks counts a session's tasks under way (the minion task
// repository), and moves their feedback's counts as an ignore rule changes
// (repository.IMinionTaskRepository.AddFeedback).
type SessionTasks interface {
	AddFeedback(ctx context.Context, sessionID, taskID uuid.UUID, errors, warnings, infos, ignored int) (*models.MinionTask, error)
	CountSlots(ctx context.Context, sessionID uuid.UUID) (int, error)
	CountTunnels(ctx context.Context, sessionID uuid.UUID) (int, error)
	// CountAwaitingApproval counts the sessions' tasks awaiting an
	// operator's approval, by session, in one read.
	CountAwaitingApproval(ctx context.Context, sessionIDs []uuid.UUID) (map[uuid.UUID]int, error)
}

// MaxTasksSetter sets the operator's limit of tasks a session's minion runs
// at once (minionsync.Service.SetMaxTasks), and asks it for its hello again
// (AskRehello): kept, and sent to the minion.
type MaxTasksSetter interface {
	SetMaxTasks(ctx context.Context, session *models.MinionSession, max int) error
	AskRehello(ctx context.Context, session *models.MinionSession) error
}

func NewMinionSessionResolver(sessions repository.IMinionSessionRepository, operationRepo repository.IOperationRepository,
	userRepo repository.IUserRepository, preferences repository.IUserPreferencesRepository,
	reservations repository.IMinionSessionReservationRepository, marks repository.IMinionSessionMarkRepository,
	builds repository.IBuildRepository, bus eventbus.IEventBus, tasks SessionTasks, limits MaxTasksSetter,
	feedback repository.IMinionFeedbackRepository, identities repository.IMinionIdentityRepository,
	folders repository.IMinionSessionFolderRepository, schemas SessionSchemas) IMinionSessionResolver {
	return &minionSessionResolver{sessions: sessions, operationRepo: operationRepo, userRepo: userRepo, preferences: preferences,
		reservations: reservations, marks: marks, folders: folders, builds: builds, bus: bus, tasks: tasks, limits: limits, feedback: feedback,
		identities: identities, schemas: schemas}
}

func (r *minionSessionResolver) Connections(ctx context.Context, s *model.MinionSession) ([]*model.MinionConnection, error) {
	out := []*model.MinionConnection{}
	var sess *models.MinionSession
	if sid, err := uuid.Parse(s.ID); err == nil && r.sessions != nil {
		if found, err := r.sessions.FindBySessionID(ctx, sid); err == nil {
			sess = found
		}
	}
	// The minion's own connections when its hello said them, else its
	// snapshotted build connections, else its build's.
	if sess != nil && sess.Connections != nil {
		// The factory's values come by number: named by the fields of
		// the build schema its minion was built with, for the channel
		// and kind, where it has them.
		var factory *models.ModuleBuildSchema
		if r.schemas != nil {
			b := sess.AsBuild()
			if b == nil && r.builds != nil {
				if found, err := r.builds.FindByBuildID(ctx, sess.BuildID); err == nil {
					b = found
				}
			}
			if b != nil {
				factory, _ = r.schemas.SessionSchemaOf(ctx, b)
			} else if lr, ok := r.schemas.(interface {
				LatestBuildSchema(context.Context, string) (*models.ModuleBuildSchema, error)
			}); ok {
				factory, _ = lr.LatestBuildSchema(ctx, sess.ModuleName)
			}
		}
		for i, c := range sess.Connections {
			// The minion says them in their types' CBOR forms (a
			// duration in milliseconds): each as its JSON value, as a
			// build's connection has it and a connection param takes it.
			var channelFields []protocol.FieldSpec
			if r.channels != nil {
				if cs, err := r.channels.Schema(ctx, c.Channel); err == nil && cs != nil {
					channelFields = cs.Kinds[c.Kind].Fields
				}
			}
			params := jsonValues(c.Params, channelFields, func(f protocol.FieldSpec) string { return f.Key })
			var factoryFields []protocol.FieldSpec
			if factory != nil {
				if ch, ok := factory.Channel(c.Channel); ok {
					factoryFields = ch.KindFields(c.Kind)
				}
			}
			// The factory's values come by number: named by its fields.
			values := jsonValues(c.Values, factoryFields, func(f protocol.FieldSpec) string { return strconv.Itoa(f.Num) })
			out = append(out, &model.MinionConnection{Place: i + 1, ModuleName: c.Channel, Kind: c.Kind, Params: params,
				Values: values})
		}
		return out, nil
	}
	var b *models.Build
	if sess != nil {
		b = sess.AsBuild()
	}
	if b == nil {
		if r.builds == nil {
			return out, nil
		}
		buildID, err := uuid.Parse(s.BuildID)
		if err != nil {
			return nil, fmt.Errorf("the session's build id: %w", err)
		}
		b, err = r.builds.FindByBuildID(ctx, buildID)
		if repository.IsNotFound(err) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("load the session's build: %w", err)
		}
	}
	for i, c := range b.Connections.Items {
		params := map[string]any{}
		for k, v := range c.Endpoint.Params {
			params[k] = v
		}
		values := map[string]any{}
		for k, v := range c.Values {
			values[k] = v
		}
		out = append(out, &model.MinionConnection{Place: i + 1, ModuleName: c.Endpoint.Channel.ModuleName,
			Kind: c.ConnectionKind(), Params: params, Values: values})
	}
	return out, nil
}

// jsonValues are a connection's params or values as the minion said them,
// each as its field's JSON value (protocol.FieldJSONValue) and named by its
// key; the field is found by stored (its key, or its number). One no field
// names stays as it came.
func jsonValues(m map[string]any, fields []protocol.FieldSpec, stored func(protocol.FieldSpec) string) map[string]any {
	byStored := make(map[string]protocol.FieldSpec, len(fields))
	for _, f := range fields {
		byStored[stored(f)] = f
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		if f, ok := byStored[k]; ok {
			out[f.Key] = protocol.FieldJSONValue(f, v)
			continue
		}
		out[k] = v
	}
	return out
}

// WithSessionChannelSchemas gives the resolver the channels' connection
// schemas: what a minion's own connection's params are read by.
func WithSessionChannelSchemas(r IMinionSessionResolver, c TaskChannelSchemas) IMinionSessionResolver {
	if sr, ok := r.(*minionSessionResolver); ok {
		sr.channels = c
	}
	return r
}

// viewer authorizes a viewer of the operation.
func (r *minionSessionResolver) viewer(ctx context.Context, operationID string) (uuid.UUID, error) {
	op, err := uuid.Parse(operationID)
	if err != nil {
		return op, moduleGQLError(ctx, errCodeBadUserInput, "invalid operation ID")
	}
	operation, err := gqlctx.LoadOperation(ctx, r.operationRepo, op)
	if err != nil {
		return op, fmt.Errorf("operation not found: %w", err)
	}
	return op, authorization.AuthorizeOperationRole(ctx, &operation, models.OperationRoleViewer)
}

func (r *minionSessionResolver) MinionSessions(ctx context.Context, operationID string, archived *bool, folderID *string, search *string, filters []*model.MinionSessionFilterInput, sort *model.MinionSessionSortInput, delegatesFor *model.MinionDelegatesForInput, first *int, after *string, last *int, before *string) (*model.MinionSessionConnection, error) {
	op, err := r.viewer(ctx, operationID)
	if err != nil {
		return nil, err
	}
	q := repository.MinionSessionQuery{Archived: archived != nil && *archived, Search: strings.TrimSpace(deref(search)), Sort: models.DefaultMinionSessionSort}
	if delegatesFor != nil {
		if q.Builds, err = r.delegateBuilds(ctx, op, *delegatesFor); err != nil {
			return nil, err
		}
	}
	if q.Folder, err = folderOf(ctx, folderID); err != nil {
		return nil, err
	}
	if sort != nil {
		q.Sort = fromSessionSortInput(sort)
	}
	if q.Filters, err = fromSessionFilterInputs(filters); err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	}
	if err := q.Validate(); err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	}
	// The cursors are the sort's own (repository.MinionSessionCursor), not
	// pagination's: parse the page size and direction, then the cursor.
	args, err := pagination.ParseArgs(first, nil, last, nil)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}
	cursor := after
	if !args.Forward {
		cursor = before
	}
	var keyset *repository.MinionSessionKeyset
	if cursor != nil {
		if keyset, err = repository.DecodeMinionSessionCursor(*cursor, q.Sort); err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		// Only its presence counts: BuildEdges reads a previous page from it.
		args.Cursor = &pagination.Cursor{}
	}
	total, err := countIfSelected(ctx, func() (int64, error) { return r.sessions.CountByOperationID(ctx, op, q) })
	if err != nil {
		return nil, fmt.Errorf("count sessions: %w", err)
	}
	rows, err := r.sessions.FindByOperationIDWithCursor(ctx, op, q, keyset, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	marks := r.marksFor(ctx, rows)
	awaiting := r.awaitingFor(ctx, rows)
	edges, pageInfo := pagination.BuildEdges(rows, args,
		func(s *models.MinionSession) string { return repository.MinionSessionCursor(s, q.Sort) },
		func(s *models.MinionSession, cursor string) *model.MinionSessionEdge {
			node := toMinionSessionModel(s)
			node.Mark = marks[s.SessionID]
			node.AwaitingApproval = awaiting[s.SessionID]
			return &model.MinionSessionEdge{Node: node, Cursor: cursor}
		})
	return &model.MinionSessionConnection{Edges: edges, PageInfo: &pageInfo, TotalCount: int(total)}, nil
}

// delegateBuilds are the ids of op's builds whose minions can be the
// delegate of a target of in's channel kind: each has a delegate command
// its factory's latest schema says serves it. Empty, not nil, for none.
func (r *minionSessionResolver) delegateBuilds(ctx context.Context, op uuid.UUID, in model.MinionDelegatesForInput) ([]uuid.UUID, error) {
	out := []uuid.UUID{}
	if r.schemas == nil || r.builds == nil {
		return out, nil
	}
	schemas, err := r.schemas.LatestBuildSchemas(ctx)
	if err != nil {
		return nil, fmt.Errorf("load the build schemas: %w", err)
	}
	for _, module := range slices.Sorted(maps.Keys(schemas)) {
		var commands []string
		for _, c := range schemas[module].Commands {
			if c.ServedAction() == protocol.ActionDelegate && c.Serving(in.ModuleName, in.Kind, in.Version) > 0 {
				commands = append(commands, c.ID)
			}
		}
		if len(commands) == 0 {
			continue
		}
		ids, err := r.builds.IDsWithCommands(ctx, op, module, commands)
		if err != nil {
			return nil, fmt.Errorf("the builds that serve %s %s: %w", in.ModuleName, in.Kind, err)
		}
		out = append(out, ids...)
	}
	return out, nil
}

// operatorSession loads a session for a change: an operator (or admin) of
// its operation, no agent key.
func (r *minionSessionResolver) operatorSession(ctx context.Context, id string) (*models.MinionSession, error) {
	if gqlctx.AuthFromContext(ctx).Agent != nil {
		return nil, moduleGQLError(ctx, errCodeForbidden, "forbidden")
	}
	return r.operatorOrAgentSession(ctx, id)
}

// operatorOrAgentSession is operatorSession that an agent key may pass too,
// as an operator: for the description, which MCP's set_session_description
// writes (an agent's note on what a session is for, as on a host).
func (r *minionSessionResolver) operatorOrAgentSession(ctx context.Context, id string) (*models.MinionSession, error) {
	sid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid session ID")
	}
	s, err := r.sessions.FindBySessionID(ctx, sid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "session not found")
		}
		return nil, err
	}
	operation, err := gqlctx.LoadOperation(ctx, r.operationRepo, s.OperationID)
	if err != nil {
		return nil, fmt.Errorf("operation not found: %w", err)
	}
	if err := authorization.AuthorizeOperationRole(ctx, &operation, models.OperationRoleOperator); err != nil {
		return nil, err
	}
	return s, nil
}

func (r *minionSessionResolver) SetMinionSessionDescription(ctx context.Context, id string, description string) (*model.MinionSession, error) {
	s, err := r.operatorOrAgentSession(ctx, id)
	if err != nil {
		return nil, err
	}
	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) > models.MaxSessionDescription {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("a description is at most %d characters", models.MaxSessionDescription))
	}
	if err := r.sessions.SetDescription(ctx, s.SessionID, description); err != nil {
		return nil, fmt.Errorf("set the description: %w", err)
	}
	s.Description = description
	r.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(eventbus.MinionSessionEventPayload{
		SessionID: s.SessionID.String(), OperationID: s.OperationID.String(),
	}))
	return r.withMark(ctx, s), nil
}

func (r *minionSessionResolver) SetMinionSessionArchived(ctx context.Context, id string, archived bool) (*model.MinionSession, error) {
	s, err := r.operatorSession(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := r.sessions.SetArchived(ctx, s.SessionID, archived); err != nil {
		return nil, fmt.Errorf("archive the session: %w", err)
	}
	s.Archived = archived
	if r.timeline != nil {
		r.timeline.OnArchived(ctx, s.OperationID, s.SessionID, archived, time.Now().UTC())
	}
	r.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(eventbus.MinionSessionEventPayload{
		SessionID: s.SessionID.String(), OperationID: s.OperationID.String(),
	}))
	return r.withMark(ctx, s), nil
}

// memberSession loads a session for the caller's own change (a mark): any
// member of its operation, no agent key.
func (r *minionSessionResolver) memberSession(ctx context.Context, id string) (*models.MinionSession, error) {
	if gqlctx.AuthFromContext(ctx).Agent != nil {
		return nil, moduleGQLError(ctx, errCodeForbidden, "forbidden")
	}
	sid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid session ID")
	}
	s, err := r.sessions.FindBySessionID(ctx, sid)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "session not found")
		}
		return nil, err
	}
	if _, err := r.viewer(ctx, s.OperationID.String()); err != nil {
		return nil, err
	}
	return s, nil
}

// markOf reads a mark input; nil and empty fields mark nothing.
func markOf(in *model.MinionSessionMarkInput) (color, icon, emoji string) {
	if in == nil {
		return "", "", ""
	}
	return strings.TrimSpace(deref(in.Color)), strings.TrimSpace(deref(in.Icon)), strings.TrimSpace(deref(in.Emoji))
}

func (r *minionSessionResolver) SetMinionSessionMark(ctx context.Context, id string, mark *model.MinionSessionMarkInput) (*model.MinionSession, error) {
	s, err := r.memberSession(ctx, id)
	if err != nil {
		return nil, err
	}
	color, icon, emoji := markOf(mark)
	if why := models.ValidateSessionMark(color, icon, emoji); why != "" {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "mark: "+why)
	}
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	if err := r.marks.SetMany(ctx, uid, s.OperationID, []uuid.UUID{s.SessionID}, color, icon, emoji); err != nil {
		return nil, fmt.Errorf("mark the session: %w", err)
	}
	return r.withMark(ctx, s), nil
}

// maxMarkMatching caps the sessions one mark by matching reaches: more are
// refused, not marked in part (marks live apart from the sessions, so a mark
// by matching writes one per session).
const maxMarkMatching = 10_000

func (r *minionSessionResolver) SetMinionSessionsMark(ctx context.Context, operationID string, ids []string, matching *model.MinionSessionMatchInput, mark *model.MinionSessionMarkInput) (int, error) {
	if gqlctx.AuthFromContext(ctx).Agent != nil {
		return 0, moduleGQLError(ctx, errCodeForbidden, "forbidden")
	}
	op, err := r.viewer(ctx, operationID)
	if err != nil {
		return 0, err
	}
	color, icon, emoji := markOf(mark)
	if why := models.ValidateSessionMark(color, icon, emoji); why != "" {
		return 0, moduleGQLError(ctx, errCodeBadUserInput, "mark: "+why)
	}
	targets, q, err := bulkTargets(ctx, ids, matching)
	if err != nil {
		return 0, err
	}
	if q != nil {
		if targets, err = r.sessions.SessionIDs(ctx, op, *q, maxMarkMatching+1); err != nil {
			return 0, fmt.Errorf("list the sessions: %w", err)
		}
		if len(targets) > maxMarkMatching {
			return 0, moduleGQLError(ctx, errCodeBadUserInput,
				fmt.Sprintf("more than %d sessions match: narrow the filters to mark them", maxMarkMatching))
		}
	} else if targets, err = r.sessions.OwnSessionIDs(ctx, op, targets); err != nil {
		return 0, fmt.Errorf("check the sessions: %w", err)
	}
	uid, err := callerUserID(ctx)
	if err != nil {
		return 0, err
	}
	if err := r.marks.SetMany(ctx, uid, op, targets, color, icon, emoji); err != nil {
		return 0, fmt.Errorf("mark the sessions: %w", err)
	}
	return len(targets), nil
}

// bulkTargets reads what a bulk change names: ids (at most
// maxBulkSessionIDs), or a list's matching as a query. Exactly one.
func bulkTargets(ctx context.Context, ids []string, matching *model.MinionSessionMatchInput) ([]uuid.UUID, *repository.MinionSessionQuery, error) {
	if (ids == nil) == (matching == nil) {
		return nil, nil, moduleGQLError(ctx, errCodeBadUserInput, "name the sessions by ids or by matching, one of the two")
	}
	if matching != nil {
		q := repository.MinionSessionQuery{Archived: matching.Archived != nil && *matching.Archived,
			Search: strings.TrimSpace(deref(matching.Search)), Sort: models.DefaultMinionSessionSort}
		var err error
		if q.Folder, err = folderOf(ctx, matching.FolderID); err != nil {
			return nil, nil, err
		}
		if q.Filters, err = fromSessionFilterInputs(matching.Filters); err != nil {
			return nil, nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		if err := q.Validate(); err != nil {
			return nil, nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		return nil, &q, nil
	}
	if len(ids) > maxBulkSessionIDs {
		return nil, nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("at most %d ids; name more by matching", maxBulkSessionIDs))
	}
	out := make([]uuid.UUID, len(ids))
	for i, id := range ids {
		var err error
		if out[i], err = uuid.Parse(id); err != nil {
			return nil, nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("invalid session ID %q", id))
		}
	}
	return out, nil, nil
}

// maxBulkSessionIDs caps the ids one bulk change names; more go by filters.
const maxBulkSessionIDs = 500

func (r *minionSessionResolver) SetMinionSessionsArchived(ctx context.Context, operationID string, ids []string, matching *model.MinionSessionMatchInput, archived bool) (int, error) {
	if gqlctx.AuthFromContext(ctx).Agent != nil {
		return 0, moduleGQLError(ctx, errCodeForbidden, "forbidden")
	}
	op, err := uuid.Parse(operationID)
	if err != nil {
		return 0, moduleGQLError(ctx, errCodeBadUserInput, "invalid operation ID")
	}
	operation, err := gqlctx.LoadOperation(ctx, r.operationRepo, op)
	if err != nil {
		return 0, fmt.Errorf("operation not found: %w", err)
	}
	if err := authorization.AuthorizeOperationRole(ctx, &operation, models.OperationRoleOperator); err != nil {
		return 0, err
	}
	targets, q, err := bulkTargets(ctx, ids, matching)
	if err != nil {
		return 0, err
	}
	var n int64
	if q != nil {
		n, err = r.sessions.SetArchivedMatching(ctx, op, *q, archived)
	} else {
		n, err = r.sessions.SetArchivedMany(ctx, op, targets, archived)
	}
	if err != nil {
		return 0, fmt.Errorf("archive the sessions: %w", err)
	}
	// One event for them all, naming no session: lists refetch once.
	if n > 0 {
		r.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(eventbus.MinionSessionEventPayload{OperationID: op.String()}))
	}
	return int(n), nil
}

func (r *minionSessionResolver) SetMinionSessionAddress(ctx context.Context, id string, address *string) (*model.MinionSession, error) {
	s, err := r.operatorSession(ctx, id)
	if err != nil {
		return nil, err
	}
	sid := s.SessionID
	addr, picked := models.DefaultAddress(s.Hello.Addrs), false
	if address != nil {
		if !slices.Contains(s.Hello.Addrs, *address) {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("%q is not one of the session's addresses", *address))
		}
		addr, picked = *address, true
	}
	if err := r.sessions.SetAddress(ctx, sid, addr, picked); err != nil {
		if repository.IsNotFound(err) {
			// The host's addresses changed under us (a rehello).
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("%q is not one of the session's addresses", addr))
		}
		return nil, fmt.Errorf("set the address: %w", err)
	}
	s.Address, s.AddressPicked = addr, picked
	r.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(eventbus.MinionSessionEventPayload{
		SessionID: s.SessionID.String(), OperationID: s.OperationID.String(),
	}))
	return r.withMark(ctx, s), nil
}

func (r *minionSessionResolver) SetMinionSessionOutputEncoding(ctx context.Context, id string, encoding *string) (*model.MinionSession, error) {
	s, err := r.operatorSession(ctx, id)
	if err != nil {
		return nil, err
	}
	enc := ""
	if encoding != nil && *encoding != textenc.UTF8 {
		if _, ok := textenc.Lookup(*encoding); !ok {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("%q is not an encoding core reads", *encoding))
		}
		enc = *encoding
	}
	if err := r.sessions.SetOutputEncoding(ctx, s.SessionID, enc); err != nil {
		if repository.IsNotFound(err) {
			return nil, moduleGQLError(ctx, errCodeNotFound, "session not found")
		}
		return nil, fmt.Errorf("set the output encoding: %w", err)
	}
	s.OutputEncoding = enc
	r.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(eventbus.MinionSessionEventPayload{
		SessionID: s.SessionID.String(), OperationID: s.OperationID.String(),
	}))
	return r.withMark(ctx, s), nil
}

func (r *minionSessionResolver) SetMinionSessionMaxTasks(ctx context.Context, id string, max int) (*model.MinionSession, error) {
	s, err := r.operatorSession(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.limits == nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "max tasks cannot be set here")
	}
	if err := r.limits.SetMaxTasks(ctx, s, max); err != nil {
		if models.IsMaxTasksRefusal(err) {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		return nil, err
	}
	return r.withMark(ctx, s), nil
}

func (r *minionSessionResolver) RunningTasks(ctx context.Context, s *model.MinionSession) (int, error) {
	// A reserved session has no minion yet, so no tasks under way.
	if r.tasks == nil || s.State == "RESERVED" {
		return 0, nil
	}
	id, err := uuid.Parse(s.ID)
	if err != nil {
		return 0, fmt.Errorf("session id %q: %w", s.ID, err)
	}
	return r.tasks.CountSlots(ctx, id)
}

func (r *minionSessionResolver) RunningTunnels(ctx context.Context, s *model.MinionSession) (int, error) {
	if r.tasks == nil || s.State == "RESERVED" {
		return 0, nil
	}
	id, err := uuid.Parse(s.ID)
	if err != nil {
		return 0, fmt.Errorf("session id %q: %w", s.ID, err)
	}
	return r.tasks.CountTunnels(ctx, id)
}

func (r *minionSessionResolver) MinionSession(ctx context.Context, id string) (*model.MinionSession, error) {
	sid, err := uuid.Parse(id)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "invalid session ID")
	}
	s, err := r.sessions.FindBySessionID(ctx, sid)
	if repository.IsNotFound(err) {
		return r.reservation(ctx, sid)
	}
	if err != nil {
		return nil, err
	}
	if _, err := r.viewer(ctx, s.OperationID.String()); err != nil {
		return nil, err
	}
	return r.withMark(ctx, s), nil
}

// reservation is a session reserved with a build, not claimed yet, as a
// RESERVED session: its ids and nothing else.
func (r *minionSessionResolver) reservation(ctx context.Context, sid uuid.UUID) (*model.MinionSession, error) {
	if r.reservations == nil {
		return nil, nil
	}
	res, err := r.reservations.FindBySessionID(ctx, sid)
	if repository.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err := r.viewer(ctx, res.OperationID.String()); err != nil {
		return nil, err
	}
	return &model.MinionSession{ID: res.SessionID.String(), State: "RESERVED", OperationID: res.OperationID.String(),
		BuildID: res.BuildID.String(), Persisted: true, Addrs: []string{}, Peers: []*model.MinionSessionPeer{},
		Restarts: []*model.MinionSessionRestart{}, CreatedAt: res.CreatedAt.Format(time.RFC3339)}, nil
}

func (r *minionSessionResolver) MinionSessionValues(ctx context.Context, operationID string, column string) ([]string, error) {
	op, err := r.viewer(ctx, operationID)
	if err != nil {
		return nil, err
	}
	values, err := r.sessions.Values(ctx, op, column)
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	}
	return values, nil
}

func (r *minionSessionResolver) MinionSessionsLayout(ctx context.Context) (*model.MinionSessionsLayout, error) {
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	u, err := r.userRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}
	return toSessionsLayoutModel(u.MinionSessionsLayout), nil
}

// SetMinionSessionsLayout keeps the caller's layout. No event: only the
// caller reads it, and their own client already has it.
func (r *minionSessionResolver) SetMinionSessionsLayout(ctx context.Context, in *model.MinionSessionsLayoutInput) (*model.MinionSessionsLayout, error) {
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	var layout *models.MinionSessionsLayout
	if in != nil {
		layout = &models.MinionSessionsLayout{Columns: in.Columns, Split: in.Split, ConsoleSplit: in.ConsoleSplit, FilesSplit: in.FilesSplit,
			PaneTextSize: in.PaneTextSize, PromptFx: in.PromptFx, PaneParked: in.PaneParked != nil && *in.PaneParked}
		for _, c := range in.Folders {
			op, err1 := uuid.Parse(c.OperationID)
			fid, err2 := uuid.Parse(c.FolderID)
			if err1 != nil || err2 != nil {
				return nil, moduleGQLError(ctx, errCodeBadUserInput, "layout: a folder choice is an operation's id and a folder's")
			}
			layout.Folders = append(layout.Folders, models.MinionSessionFolderChoice{OperationID: op, FolderID: fid})
		}
		for _, w := range in.Widths {
			layout.Widths = append(layout.Widths, models.MinionSessionColumnWidth{Column: w.Column, Px: w.Px})
		}
		if in.Sort != nil {
			s := fromSessionSortInput(in.Sort)
			layout.Sort = &s
		}
		if layout.Filters, err = fromSessionFilterInputs(in.Filters); err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		if err := layout.Validate(); err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
	}
	if err := r.preferences.SetMinionSessionsLayout(ctx, uid, layout); err != nil {
		return nil, fmt.Errorf("store the layout: %w", err)
	}
	return toSessionsLayoutModel(layout), nil
}

func fromSessionSortInput(in *model.MinionSessionSortInput) models.MinionSessionSort {
	return models.MinionSessionSort{Column: in.Column, Desc: in.Direction == model.SortDirectionDesc}
}

// fromSessionFilterInputs reads filters; Validate checks what they mean.
func fromSessionFilterInputs(in []*model.MinionSessionFilterInput) ([]models.MinionSessionFilter, error) {
	out := make([]models.MinionSessionFilter, 0, len(in))
	for _, f := range in {
		m := models.MinionSessionFilter{Column: f.Column, Op: string(f.Op), Text: deref(f.Text), Values: f.Values, Min: f.Min, Max: f.Max}
		if f.Seconds != nil {
			s := int64(*f.Seconds)
			m.Seconds = &s
		}
		for _, t := range []struct {
			in  *string
			out **time.Time
		}{{f.From, &m.From}, {f.To, &m.To}} {
			if t.in == nil || *t.in == "" {
				continue
			}
			v, err := time.Parse(time.RFC3339, *t.in)
			if err != nil {
				return nil, fmt.Errorf("filter on %s: %q is not an RFC 3339 time", f.Column, *t.in)
			}
			*t.out = &v
		}
		out = append(out, m)
	}
	return out, nil
}

// toSessionsLayoutModel is a stored layout for GraphQL; nil stays nil (the
// default).
func toSessionsLayoutModel(l *models.MinionSessionsLayout) *model.MinionSessionsLayout {
	if l == nil {
		return nil
	}
	out := &model.MinionSessionsLayout{Columns: l.Columns, Filters: []*model.MinionSessionFilter{}, Split: l.Split,
		ConsoleSplit: l.ConsoleSplit, FilesSplit: l.FilesSplit, PaneTextSize: l.PaneTextSize, PromptFx: l.PromptFx,
		Widths: []*model.MinionSessionColumnWidth{}, PaneParked: l.PaneParked, Folders: []*model.MinionSessionFolderChoice{}}
	for _, c := range l.Folders {
		out.Folders = append(out.Folders, &model.MinionSessionFolderChoice{OperationID: c.OperationID.String(), FolderID: c.FolderID.String()})
	}
	for _, w := range l.Widths {
		out.Widths = append(out.Widths, &model.MinionSessionColumnWidth{Column: w.Column, Px: w.Px})
	}
	if l.Sort != nil {
		dir := model.SortDirectionAsc
		if l.Sort.Desc {
			dir = model.SortDirectionDesc
		}
		out.Sort = &model.MinionSessionSort{Column: l.Sort.Column, Direction: dir}
	}
	for _, f := range l.Filters {
		m := &model.MinionSessionFilter{Column: f.Column, Op: model.MinionSessionFilterOp(f.Op), Text: strPtr(f.Text),
			Values: f.Values, Min: f.Min, Max: f.Max, From: timePtrNano(f.From), To: timePtrNano(f.To)}
		if f.Seconds != nil {
			s := int(*f.Seconds)
			m.Seconds = &s
		}
		out.Filters = append(out.Filters, m)
	}
	return out
}

func timePtrNano(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func (r *minionSessionResolver) Load(ctx context.Context, sessionID string) *model.MinionSession {
	id, err := uuid.Parse(sessionID)
	if err != nil {
		return nil
	}
	s, err := r.sessions.FindBySessionID(ctx, id)
	if err != nil {
		return nil
	}
	return r.withMark(ctx, s)
}

// marksFor are the caller's marks on rows, as GraphQL: one query for a page.
// A failure to read them shows the rows unmarked rather than failing the list.
func (r *minionSessionResolver) marksFor(ctx context.Context, rows []models.MinionSession) map[uuid.UUID]*model.MinionSessionMark {
	out := map[uuid.UUID]*model.MinionSessionMark{}
	uid, err := callerUserID(ctx)
	if err != nil || r.marks == nil || len(rows) == 0 {
		return out
	}
	ids := make([]uuid.UUID, len(rows))
	for i := range rows {
		ids[i] = rows[i].SessionID
	}
	marks, err := r.marks.ForSessions(ctx, uid, ids)
	if err != nil {
		return out
	}
	for id, m := range marks {
		out[id] = &model.MinionSessionMark{Color: strPtr(m.Color), Icon: strPtr(m.Icon), Emoji: strPtr(m.Emoji)}
	}
	return out
}

// withMark is a session as GraphQL with the caller's mark on it: every
// session returned carries it, so a client merging it in keeps the mark.
func (r *minionSessionResolver) withMark(ctx context.Context, s *models.MinionSession) *model.MinionSession {
	out := toMinionSessionModel(s)
	out.Mark = r.marksFor(ctx, []models.MinionSession{*s})[s.SessionID]
	out.AwaitingApproval = r.awaitingFor(ctx, []models.MinionSession{*s})[s.SessionID]
	return out
}

// awaitingFor counts each session's tasks awaiting approval, in one read; a
// failed read counts none (the console still shows each task).
func (r *minionSessionResolver) awaitingFor(ctx context.Context, rows []models.MinionSession) map[uuid.UUID]int {
	if r.tasks == nil || len(rows) == 0 {
		return nil
	}
	ids := make([]uuid.UUID, len(rows))
	for i := range rows {
		ids[i] = rows[i].SessionID
	}
	out, err := r.tasks.CountAwaitingApproval(ctx, ids)
	if err != nil {
		return nil
	}
	return out
}

func toMinionSessionModel(s *models.MinionSession) *model.MinionSession {
	h := s.Hello
	out := &model.MinionSession{
		ID: s.SessionID.String(), Rev: int(s.Rev), State: sessionState(s), Archived: s.Archived, FolderID: uuidPtr(s.FolderID), Number: int(s.Number), OperationID: s.OperationID.String(), BuildID: s.BuildID.String(),
		BuildDescription: s.BuildDescription, Description: s.Description, ModuleName: s.ModuleName, Target: s.Target, Platform: s.Platform,
		CommandLoader: s.CommandLoader, CommandsChangedAt: timePtr(s.CommandsAt),
		Staged: s.Staged, Pid: int(h.PID), Os: h.OS, Arch: h.Arch, Host: strPtr(h.Host), User: strPtr(h.User),
		Domain: strPtr(h.Domain), Proc: strPtr(h.Proc), MachineID: strPtr(h.MachineID), Integrity: strPtr(h.Integrity), Addrs: orEmpty(h.Addrs),
		Version: strPtr(h.Version), RoundtripTime: h.RoundtripTime, Address: strPtr(s.Address), AddressPicked: s.AddressPicked, OutputEncoding: strPtr(s.OutputEncoding),
		PeerAddress: strPtr(s.PeerAddress), Peers: toSessionPeerModels(s.Peers),
		Persisted: s.Persisted, RestartCount: int(s.RestartCount), Restarts: toSessionRestartModels(s.Restarts),
		LateAt: timePtr(s.LateAt), LostAt: timePtr(s.LostAt), CreatedAt: s.CreatedAt.Format(time.RFC3339), LastSeenAt: timePtr(s.LastSeenAt),
		Acting: toIdentityModel(s.Acting), Via: toSessionViaModels(s.Via), ViaSince: timePtr(s.ViaSince),
		CodecDownSince: timePtr(s.CodecDownSince),
	}
	if len(h.X) > 0 {
		out.X = h.X
	}
	if s.Sleep != nil {
		interval, jitter := int(s.Sleep.Interval), int(s.Sleep.Jitter)
		out.SleepInterval, out.SleepJitter = &interval, &jitter
	}
	if s.Conn > 0 {
		conn := s.Conn
		out.Conn = &conn
	}
	out.MaxTasks, out.MaxTasksSettable = s.MaxTasks, s.MaxTasksSettable
	out.FeedbackErrors, out.FeedbackWarnings, out.FeedbackInfos = s.FeedbackErrors, s.FeedbackWarnings, s.FeedbackInfos
	out.FeedbackAt, out.FeedbackReadAt = timePtr(s.FeedbackAt), timePtr(s.FeedbackReadAt)
	out.FeedbackIgnoresAt = timePtr(s.FeedbackIgnoresAt)
	out.MaxTasksPending, out.MaxTasksNotTaken = s.MaxTasksDue(), s.MaxTasksNotTaken()
	out.ConnKind, out.ConnCount = strPtr(s.ConnKind), s.ConnCount
	out.ConnectionsChangedAt = timePtr(s.ConnectionsAt)
	out.ConnChanges = make([]*model.MinionConnChange, len(s.ConnChanges))
	for i, c := range s.ConnChanges {
		ch := &model.MinionConnChange{At: c.At.UTC().Format(time.RFC3339), To: c.To, Reason: strPtr(c.Reason)}
		if c.From > 0 {
			from := c.From
			ch.From = &from
		}
		out.ConnChanges[i] = ch
	}
	return out
}

func toSessionPeerModels(peers []models.MinionSessionPeer) []*model.MinionSessionPeer {
	out := make([]*model.MinionSessionPeer, len(peers))
	for i, p := range peers {
		out[i] = &model.MinionSessionPeer{Address: p.Address, FirstSeen: p.FirstSeen.UTC().Format(time.RFC3339),
			LastSeen: p.LastSeen.UTC().Format(time.RFC3339), Count: int(p.Count)}
	}
	return out
}

func toSessionViaModels(via []models.MinionSessionVia) []*model.MinionSessionVia {
	out := make([]*model.MinionSessionVia, len(via))
	for i, v := range via {
		out[i] = &model.MinionSessionVia{SessionID: v.SessionID.String(), Number: int(v.Number), TaskID: v.TaskID.String()}
	}
	return out
}

func toSessionRestartModels(restarts []models.MinionSessionRestart) []*model.MinionSessionRestart {
	out := make([]*model.MinionSessionRestart, len(restarts))
	for i, r := range restarts {
		out[i] = &model.MinionSessionRestart{At: r.At.UTC().Format(time.RFC3339), Pid: int(r.PID), //nolint:gosec // a pid fits
			Host: strPtr(r.Host), MachineID: strPtr(r.MachineID), BuildID: r.BuildID.String()}
	}
	return out
}

func sessionState(s *models.MinionSession) string {
	if s.Closed(time.Now().UTC()) {
		return "CLOSED"
	}
	return "OPEN"
}
