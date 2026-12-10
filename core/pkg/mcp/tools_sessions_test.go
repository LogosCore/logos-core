package mcp

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"go.uber.org/zap"
)

// sessWorld fakes the session resolver: one operation, one session in a
// folder named "DMZ", running as another user, late by its schedule.
type sessWorld struct {
	resolver.IMinionSessionResolver
	opID, folderID string
	session        model.MinionSession
	gotFilters     []*model.MinionSessionFilterInput
	gotDelegates   *model.MinionDelegatesForInput
	gotFolder      *string
	gotArchived    bool
	described      string
}

func (w *sessWorld) MinionSessionFolders(context.Context, string) ([]*model.MinionSessionFolder, error) {
	return []*model.MinionSessionFolder{{ID: w.folderID, Name: "DMZ"}}, nil
}

func (w *sessWorld) MinionSessions(_ context.Context, _ string, archived *bool, folderID *string, _ *string, filters []*model.MinionSessionFilterInput,
	_ *model.MinionSessionSortInput, delegatesFor *model.MinionDelegatesForInput, _ *int, _ *string, _ *int, _ *string) (*model.MinionSessionConnection, error) {
	w.gotFilters, w.gotFolder, w.gotArchived, w.gotDelegates = filters, folderID, *archived, delegatesFor
	// Edges alone, as the resolver answers: nodes is a GraphQL field
	// resolver, which a call in process never runs.
	return &model.MinionSessionConnection{Edges: []*model.MinionSessionEdge{{Node: &w.session, Cursor: "c1"}}, PageInfo: &pagination.PageInfo{},
		TotalCount: 1}, nil
}

func (w *sessWorld) MinionSession(_ context.Context, id string) (*model.MinionSession, error) {
	if id != w.session.ID {
		return nil, nil
	}
	return &w.session, nil
}

func (w *sessWorld) Connections(context.Context, *model.MinionSession) ([]*model.MinionConnection, error) {
	return []*model.MinionConnection{{Place: 1, ModuleName: "http", Kind: "reverse-call", Params: map[string]any{"url": "https://x"}}}, nil
}
func (w *sessWorld) RunningTasks(context.Context, *model.MinionSession) (int, error)   { return 3, nil }
func (w *sessWorld) RunningTunnels(context.Context, *model.MinionSession) (int, error) { return 1, nil }

func (w *sessWorld) MinionFeedback(_ context.Context, _ string, level, _, _ *string, _ *int) (*model.MinionFeedbackPage, error) {
	if level != nil {
		return &model.MinionFeedbackPage{Nodes: []*model.MinionFeedback{
			{ID: "e1", Level: "error", Msg: "checkin failed", Count: 4, ReceivedAt: "2026-12-09T09:00:00Z", Unread: true},
			{ID: "e0", Level: "error", Msg: "old one", Count: 1, ReceivedAt: "2026-12-08T09:00:00Z"},
		}}, nil
	}
	return &model.MinionFeedbackPage{Nodes: []*model.MinionFeedback{
		{ID: "w1", Level: "warning", Msg: "slow link", Count: 1, ReceivedAt: "2026-12-09T10:00:00Z"},
		{ID: "e1", Level: "error", Msg: "checkin failed", Count: 4, ReceivedAt: "2026-12-09T09:00:00Z", Unread: true},
	}}, nil
}

func (w *sessWorld) MinionIdentities(context.Context, string, *string, *int) (*model.MinionIdentityPage, error) {
	how := "impersonation"
	return &model.MinionIdentityPage{Nodes: []*model.MinionIdentityEvent{
		{ID: "i2", At: "2026-12-09T08:00:00Z", Scope: "session", User: strPtr("admin"), Domain: strPtr("CORP"), How: &how},
		{ID: "i1", At: "2026-12-09T07:00:00Z", Scope: "session"},
	}}, nil
}

func (w *sessWorld) SetMinionSessionDescription(_ context.Context, id, description string) (*model.MinionSession, error) {
	w.described = description
	s := w.session
	s.Description = description
	return &s, nil
}

type someConnected map[string]bool

func (c someConnected) Connected(id uuid.UUID) bool { return c[id.String()] }

func newSessWorld(t *testing.T, role models.OperationRole) (*Server, *sessWorld, context.Context, *memCache) {
	t.Helper()
	owner, opID := uuid.New(), uuid.New()
	past, future := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339Nano), time.Now().Add(time.Hour).UTC().Format(time.RFC3339Nano)
	interval, jitter := 60000, 20
	w := &sessWorld{opID: opID.String(), folderID: uuid.NewString()}
	w.session = model.MinionSession{ID: uuid.NewString(), Number: 12, State: "OPEN", OperationID: w.opID, BuildID: uuid.NewString(),
		ModuleName: "example", Target: "windows-amd64", Os: "windows", Arch: "amd64", Host: strPtr("FS01"), User: strPtr("svc"),
		Domain: strPtr("CORP"), Integrity: strPtr("high"), Address: strPtr("10.0.0.7"), Proc: strPtr("svchost.exe"), Pid: 4242,
		Acting:        &model.MinionIdentity{User: strPtr("admin"), Domain: strPtr("CORP"), How: strPtr("impersonation")},
		SleepInterval: &interval, SleepJitter: &jitter, LateAt: &past, LostAt: &future, FolderID: &w.folderID,
		FeedbackErrors: 1, CreatedAt: "2026-12-09T06:00:00Z"}
	c := newMemCache()
	op := models.Operation{OperationID: opID, Members: []models.OperationMember{{UserID: owner, Role: models.OperationRoleOperator}}}
	s := &Server{deps: Deps{MinionSessions: w, MinionConnections: someConnected{w.session.ID: true}, Cache: c,
		OperationRepo: oneOperation{op: op}, Logger: zap.NewNop()}}
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: owner.String(),
		Agent: &gqlctx.AgentInfo{MaxRole: role, AllowWrites: true}})
	return s, w, ctx, c
}

// find_sessions turns its named arguments into the list's filters and shows
// each session's status, who it runs as and its folder by name.
func TestFindSessions(t *testing.T) {
	s, w, ctx, _ := newSessWorld(t, models.OperationRoleViewer)
	res, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: w.opID, Status: "Late", OS: "Windows", Folder: "dmz",
		SeenSince: "2026-12-09T17:30:00+03:00"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range w.gotFilters {
		got[f.Column] = string(f.Op) + " " + strings.Join(f.Values, ",") + " " + deref(f.From)
	}
	want := map[string]string{"lastSeen": "RANGE  2026-12-09T14:30:00Z", "os": "IN windows "}
	if len(w.gotFilters) != 3 || got["os"] != want["os"] || got["lastSeen"] != want["lastSeen"] || w.gotFilters[0].Op != model.MinionSessionFilterOpLate {
		t.Fatalf("filters %v", got)
	}
	if w.gotFolder == nil || *w.gotFolder != w.folderID {
		t.Fatalf("folder %v", w.gotFolder)
	}
	row := mustJSON(t, res.Payload)
	for _, want := range []string{`"number":12`, `"acting":"CORP\\admin (impersonation)"`, `"status":"late"`, `"connected":true`,
		`"folder":"DMZ"`, `"unreadErrors":1`} {
		if !strings.Contains(row, want) {
			t.Errorf("missing %s in %s", want, row)
		}
	}
	if strings.Contains(row, `"state"`) {
		t.Error("an open session's state is left out")
	}
	if _, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: w.opID, Folder: "nope"}); err == nil || !strings.Contains(err.Error(), "DMZ") {
		t.Errorf("a folder that is not there names those that are: %v", err)
	}
	if _, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: w.opID, Status: "asleep"}); err == nil || !isRefusal(err) {
		t.Errorf("an unknown status: %v", err)
	}
	if _, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: w.opID, Folder: "unfiled"}); err != nil || *w.gotFolder != unfiledFolder {
		t.Errorf("unfiled: %v", err)
	}
	if _, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: w.opID, OpenedSince: "yesterday"}); err == nil || !isRefusal(err) {
		t.Errorf("a time that does not read: %v", err)
	}
	if _, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: w.opID, Archived: true}); err != nil || !w.gotArchived {
		t.Errorf("archived: %v", err)
	}
	if _, err := handleFindSessions(ctx, s, findSessionsArgs{OperationID: uuid.NewString()}); err == nil {
		t.Error("an operation the key's owner is not in")
	}
}

// A session's status follows its schedule: none without one, lost past its
// lost time, late past its late time, else live.
func TestSessionStatus(t *testing.T) {
	now := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	at := func(d time.Duration) *string { s := now.Add(d).Format(time.RFC3339Nano); return &s }
	for _, tc := range []struct {
		late, lost *string
		want       string
	}{
		{nil, nil, ""},
		{at(time.Minute), at(time.Hour), "live"},
		{at(-time.Minute), at(time.Hour), "late"},
		{at(-time.Hour), at(-time.Minute), "lost"},
	} {
		if got := sessionStatus(&model.MinionSession{LateAt: tc.late, LostAt: tc.lost}, now); got != tc.want {
			t.Errorf("late %v lost %v: %q, want %q", deref(tc.late), deref(tc.lost), got, tc.want)
		}
	}
}

// get_session reads the session the operator has open when given none, and
// adds its connections (no settings), counts, feedback (errors not among the
// newest apart) and identity changes.
func TestGetSession(t *testing.T) {
	s, w, ctx, c := newSessWorld(t, models.OperationRoleViewer)
	if _, err := handleGetSession(ctx, s, getSessionArgs{}); err == nil || !isRefusal(err) {
		t.Fatalf("none open: %v", err)
	}
	owner := gqlctx.AuthFromContext(ctx).UserID
	if err := focus.Publish(ctx, c, owner, focus.Focus{Route: "/sessions", OperationID: w.opID, SessionID: w.session.ID, SessionView: "console"}); err != nil {
		t.Fatal(err)
	}
	res, err := handleGetSession(ctx, s, getSessionArgs{})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"connections":[{"place":1,"channel":"http","kind":"reverse-call"}]`, `"runningTasks":3`, `"runningTunnels":1`,
		`"checkIn":{"intervalMs":60000,"jitterPct":20`, `"feedback":[{"level":"warning"`, `"recentErrors":[{"level":"error","msg":"old one"`,
		`"identityChanges":[{"at":"2026-12-09T08:00:00Z","scope":"session","who":"CORP\\admin (impersonation)"}`,
		`"who":"the process's own"`, `"factory":"example"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if strings.Contains(got, "https://x") {
		t.Error("a connection's settings are left out")
	}
	if _, err := handleGetSession(ctx, s, getSessionArgs{SessionID: uuid.NewString()}); err == nil {
		t.Error("a session that is not there")
	}
}

// set_session_description needs an operator key; a viewer key is refused
// before the resolver is asked.
func TestSetSessionDescription(t *testing.T) {
	s, w, ctx, _ := newSessWorld(t, models.OperationRoleViewer)
	if _, err := handleSetSessionDescription(ctx, s, setSessionDescriptionArgs{SessionID: w.session.ID, Description: "x"}); err == nil || w.described != "" {
		t.Fatalf("a viewer key: %v", err)
	}
	s, w, ctx, _ = newSessWorld(t, models.OperationRoleOperator)
	res, err := handleSetSessionDescription(ctx, s, setSessionDescriptionArgs{SessionID: w.session.ID, Description: "foothold on FS01"})
	if err != nil || w.described != "foothold on FS01" || !strings.Contains(mustJSON(t, res.Payload), `"description":"foothold on FS01"`) {
		t.Fatalf("%v %s", err, w.described)
	}
}
