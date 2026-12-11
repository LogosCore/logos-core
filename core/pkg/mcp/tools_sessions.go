package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Minion sessions: the running processes of an operation's minions, read as
// the Sessions page shows them. An agent reads them and writes a session's
// description alone; what a minion does (its tasks, its limit, its output's
// encoding) is not reached from here.

// sessionStatusOps are find_sessions' status values, as the lastSeen
// column's filters.
var sessionStatusOps = map[string]model.MinionSessionFilterOp{
	"live": model.MinionSessionFilterOpLive,
	"late": model.MinionSessionFilterOpLate,
	"lost": model.MinionSessionFilterOpLost,
}

// unfiledFolder is the folder filter's "in no folder".
const unfiledFolder = "00000000-0000-0000-0000-000000000000"

type findSessionsArgs struct {
	OperationID  string           `json:"operation_id,omitempty" jsonschema:"Operation id; omit for the operator's current one."`
	Search       string           `json:"search,omitempty"       jsonschema:"Matches host, user, domain, process, os, integrity, addresses, version and the build; a number (12, #12) the session numbered so."`
	Status       string           `json:"status,omitempty"       jsonschema:"live (checking in on time), late (a check-in overdue) or lost (three missed)."`
	OS           string           `json:"os,omitempty"           jsonschema:"Only this os, e.g. windows, linux, darwin."`
	Folder       string           `json:"folder,omitempty"       jsonschema:"Only a folder's sessions, by name or id; unfiled: those in none."`
	Archived     bool             `json:"archived,omitempty"     jsonschema:"The archived sessions instead."`
	SeenSince    string           `json:"seen_since,omitempty"   jsonschema:"Only those heard from at or after this time, RFC 3339."`
	OpenedSince  string           `json:"opened_since,omitempty" jsonschema:"Only those opened at or after this time, RFC 3339: the new ones."`
	DelegatesFor *delegatesForArg `json:"delegates_for,omitempty" jsonschema:"Only sessions whose minions can carry a target's calls (its delegate): what add_minion_target's delegate_session_id takes. Omitted: every session."`
	Limit        int              `json:"limit,omitempty"        jsonschema:"Page size, max 50."`
	Cursor       string           `json:"cursor,omitempty"       jsonschema:"nextCursor from the previous page."`
}

// delegatesForArg is find_sessions' delegate filter, as the app's delegate
// picker asks for one: the sessions whose builds have a delegate command
// serving a channel's connection kind.
type delegatesForArg struct {
	ModuleName string `json:"module_name" jsonschema:"The channel (module name), as a build's targetConnections say."`
	Kind       string `json:"kind" jsonschema:"Its connection kind, e.g. bind-persistent."`
	Version    int    `json:"version" jsonschema:"The connection schema version the build was made against (targetConnections' version)."`
}

type getSessionArgs struct {
	SessionID string `json:"session_id,omitempty" jsonschema:"Session id; omit for the one the operator has open."`
}

type setSessionDescriptionArgs struct {
	IdempotencyKey
	SessionID   string `json:"session_id"  jsonschema:"Session id."`
	Description string `json:"description" jsonschema:"What the session is for, at most 500 characters; \"\" clears it."`
}

func registerSessionTools(s *Server) {
	register(s, &mcp.Tool{
		Name: "find_sessions",
		Description: "The operation's minion sessions (running minion processes), newest first: where each runs " +
			"(host, user, integrity, os, address), whether it checks in, unread minion feedback (errors, warnings, info).",
	}, readTool, handleFindSessions)

	register(s, &mcp.Tool{
		Name: "get_session",
		Description: "One minion session in full: what its hello said, who its tasks run as, its check-in schedule, " +
			"connections, restarts, running tasks, and its latest feedback and identity changes.",
	}, readTool, handleGetSession)

	register(s, &mcp.Tool{
		Name:        "set_session_description",
		Description: "Replace a session's description, the team's note on what it is for (e.g. 'foothold on FS01 via phishing').",
	}, writeTool, handleSetSessionDescription)
}

// sessionRowView is a session as a list shows it.
type sessionRowView struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	// State is OPEN, CLOSED or RESERVED; left out for OPEN.
	State     string `json:"state,omitempty"`
	Host      string `json:"host,omitempty"`
	User      string `json:"user,omitempty"`
	Domain    string `json:"domain,omitempty"`
	Integrity string `json:"integrity,omitempty"`
	// Acting is who its tasks run as when not the process's own.
	Acting      string `json:"acting,omitempty"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Address     string `json:"address,omitempty"`
	Process     string `json:"process,omitempty"`
	PID         int    `json:"pid"`
	Description string `json:"description,omitempty"`
	// Status is live, late or lost by its check-in schedule; left out when
	// the minion never said one.
	Status           string `json:"status,omitempty"`
	Connected        bool   `json:"connected,omitempty"`
	LastSeen         string `json:"lastSeen,omitempty"`
	FeedbackErrors   int    `json:"unreadErrors,omitempty"`
	FeedbackWarnings int    `json:"unreadWarnings,omitempty"`
	FeedbackInfos    int    `json:"unreadInfos,omitempty"`
	Folder           string `json:"folder,omitempty"`
	Archived         bool   `json:"archived,omitempty"`
}

func handleFindSessions(ctx context.Context, s *Server, args findSessionsArgs) (toolResult, error) {
	opID, err := s.scopedOperation(ctx, args.OperationID, models.OperationRoleViewer)
	if err != nil {
		return toolResult{}, err
	}
	var filters []*model.MinionSessionFilterInput
	if args.Status != "" {
		op, ok := sessionStatusOps[strings.ToLower(strings.TrimSpace(args.Status))]
		if !ok {
			return toolResult{}, refuse("status is live, late or lost, not %q", args.Status)
		}
		filters = append(filters, &model.MinionSessionFilterInput{Column: "lastSeen", Op: op})
	}
	if os := strings.ToLower(strings.TrimSpace(args.OS)); os != "" {
		filters = append(filters, &model.MinionSessionFilterInput{Column: "os", Op: model.MinionSessionFilterOpIn, Values: []string{os}})
	}
	for _, since := range []struct{ column, arg, value string }{
		{"lastSeen", "seen_since", args.SeenSince}, {"opened", "opened_since", args.OpenedSince},
	} {
		if since.value == "" {
			continue
		}
		t, err := time.Parse(time.RFC3339Nano, since.value)
		if err != nil {
			return toolResult{}, refuse("%s is not an RFC 3339 time, e.g. 2026-12-09T14:30:00Z", since.arg)
		}
		from := t.UTC().Format(time.RFC3339Nano)
		filters = append(filters, &model.MinionSessionFilterInput{Column: since.column, Op: model.MinionSessionFilterOpRange, From: &from})
	}

	folders, err := s.sessionFolders(ctx, opID)
	if err != nil {
		return toolResult{}, err
	}
	folderID, err := pickFolder(folders, args.Folder)
	if err != nil {
		return toolResult{}, err
	}

	var delegatesFor *model.MinionDelegatesForInput
	if d := args.DelegatesFor; d != nil {
		if strings.TrimSpace(d.ModuleName) == "" || strings.TrimSpace(d.Kind) == "" || d.Version < 1 {
			return toolResult{}, refuse("delegates_for takes a channel (module_name), its connection kind and the version a build's targetConnections give")
		}
		delegatesFor = &model.MinionDelegatesForInput{ModuleName: d.ModuleName, Kind: d.Kind, Version: d.Version}
	}

	limit := clampPageSize(args.Limit)
	archived := args.Archived
	conn, err := s.deps.MinionSessions.MinionSessions(ctx, opID.String(), &archived, folderID, optionalString(args.Search),
		filters, nil, delegatesFor, &limit, optionalString(args.Cursor), nil, nil)
	if err != nil {
		return toolResult{}, toolError("failed to list sessions", err)
	}
	now := time.Now()
	// From the edges: the connection's nodes are a GraphQL field resolver,
	// which a call in process never runs, so the resolver leaves them nil.
	views, cursors := make([]sessionRowView, 0, len(conn.Edges)), make([]string, 0, len(conn.Edges))
	for _, e := range conn.Edges {
		views, cursors = append(views, s.toSessionRowView(e.Node, folders, now)), append(cursors, e.Cursor)
	}
	result, err := connectionPage(views, cursors, endCursor(conn.PageInfo), totalNote(conn.TotalCount, len(views))...)
	if err != nil {
		return toolResult{}, err
	}
	return toolResult{
		Payload:     result,
		OperationID: &opID,
		Summary:     fmt.Sprintf("listed sessions (%d shown of %d)", len(views), conn.TotalCount),
	}, nil
}

// sessionFolders is an operation's folders' names by id.
func (s *Server) sessionFolders(ctx context.Context, opID uuid.UUID) (map[string]string, error) {
	list, err := s.deps.MinionSessions.MinionSessionFolders(ctx, opID.String())
	if err != nil {
		return nil, fmt.Errorf("failed to read the session folders: %w", err)
	}
	out := make(map[string]string, len(list))
	for _, f := range list {
		out[f.ID] = f.Name
	}
	return out, nil
}

// pickFolder is find_sessions' folder as the list takes it: by id or name
// (any case), unfiled for none; one that is not there is refused with
// those that are.
func pickFolder(folders map[string]string, folder string) (*string, error) {
	folder = strings.TrimSpace(folder)
	switch {
	case folder == "":
		return nil, nil
	case strings.EqualFold(folder, "unfiled"):
		id := unfiledFolder
		return &id, nil
	}
	if _, ok := folders[folder]; ok {
		return &folder, nil
	}
	names := make([]string, 0, len(folders))
	for id, name := range folders {
		if strings.EqualFold(name, folder) {
			return &id, nil
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, refuse("the operation has no session folders; leave folder out")
	}
	return nil, refuse("no folder %q; its folders: %s, or unfiled", folder, strings.Join(names, ", "))
}

func (s *Server) toSessionRowView(n *model.MinionSession, folders map[string]string, now time.Time) sessionRowView {
	v := sessionRowView{
		ID: n.ID, Number: n.Number, Host: deref(n.Host), User: deref(n.User), Domain: deref(n.Domain),
		Integrity: deref(n.Integrity), Acting: actingOf(n.Acting), OS: n.Os, Arch: n.Arch, Address: deref(n.Address),
		Process: deref(n.Proc), PID: n.Pid, Description: n.Description, Status: sessionStatus(n, now),
		Connected: s.sessionConnected(n.ID), LastSeen: deref(n.LastSeenAt), FeedbackErrors: n.FeedbackErrors,
		FeedbackWarnings: n.FeedbackWarnings, FeedbackInfos: n.FeedbackInfos, Archived: n.Archived,
	}
	if n.State != "OPEN" {
		v.State = n.State
	}
	if n.FolderID != nil {
		v.Folder = folders[*n.FolderID]
	}
	return v
}

// sessionStatus is live, late or lost by the session's schedule, "" without
// one: as the Sessions page shows it.
func sessionStatus(n *model.MinionSession, now time.Time) string {
	if n.LateAt == nil {
		return ""
	}
	if n.LostAt != nil {
		if t, err := time.Parse(time.RFC3339Nano, *n.LostAt); err == nil && !now.Before(t) {
			return "lost"
		}
	}
	if t, err := time.Parse(time.RFC3339Nano, *n.LateAt); err == nil && !now.Before(t) {
		return "late"
	}
	return "live"
}

// actingOf is who a session's tasks run as, "DOMAIN\user (how, integrity)",
// "" for the process's own.
func actingOf(a *model.MinionIdentity) string {
	if a == nil {
		return ""
	}
	who := deref(a.User)
	if d := deref(a.Domain); d != "" {
		who = d + `\` + who
	}
	var how []string
	for _, p := range []*string{a.How, a.Integrity} {
		if v := deref(p); v != "" {
			how = append(how, v)
		}
	}
	if len(how) > 0 {
		who += " (" + strings.Join(how, ", ") + ")"
	}
	return who
}

func (s *Server) sessionConnected(id string) bool {
	sid, err := uuid.Parse(id)
	return err == nil && s.deps.MinionConnections != nil && s.deps.MinionConnections.Connected(sid)
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// sessionView is one session in full.
type sessionView struct {
	sessionRowView
	Build struct {
		ID          string `json:"id"`
		Description string `json:"description,omitempty"`
		Factory     string `json:"factory"`
		Target      string `json:"target"`
		Platform    string `json:"platform"`
	} `json:"build"`
	OpenedAt    string            `json:"openedAt"`
	Staged      bool              `json:"staged,omitempty"`
	Persisted   bool              `json:"persisted,omitempty"`
	MachineID   string            `json:"machineId,omitempty"`
	Addresses   []string          `json:"addresses,omitempty"`
	Peers       []sessionPeerView `json:"externalAddresses,omitempty"`
	Version     string            `json:"version,omitempty"`
	RoundtripMs *int              `json:"roundtripMs,omitempty"`
	CheckIn     *sessionCheckIn   `json:"checkIn,omitempty"`
	CodecDown   string            `json:"codecDownSince,omitempty"`
	Connection  *int              `json:"connection,omitempty"`
	Connections []sessionConnView `json:"connections,omitempty"`
	// ConnectionKind is the kind of the connection in use: reverse-call, or
	// bind-call and bind-persistent for a minion core calls.
	ConnectionKind string `json:"connectionKind,omitempty"`
	// Target is where core reaches this minion, for one it calls; Waiting,
	// why its unfinished tasks are not reaching it (no target, or a target's
	// latest call not reaching the minion).
	Target       *sessionTargetView `json:"target,omitempty"`
	Waiting      string             `json:"waiting,omitempty"`
	ConnChanges  []sessionConnMove  `json:"connectionChanges,omitempty"`
	Via          []string           `json:"via,omitempty"`
	RestartCount int                `json:"restarts,omitempty"`
	LastRestarts []sessionRestart   `json:"lastRestarts,omitempty"`
	MaxTasks     *int               `json:"maxTasks,omitempty"`
	MaxPending   *int               `json:"maxTasksPending,omitempty"`
	MaxNotTaken  *int               `json:"maxTasksNotTaken,omitempty"`
	Running      int                `json:"runningTasks"`
	Tunnels      int                `json:"runningTunnels,omitempty"`
	Factory      any                `json:"factoryFields,omitempty"`
	// Feedback is the minion's newest entries of any level; RecentErrors its
	// newest errors, which may be older.
	Feedback     []sessionFeedback `json:"feedback,omitempty"`
	RecentErrors []sessionFeedback `json:"recentErrors,omitempty"`
	Identities   []sessionIdentity `json:"identityChanges,omitempty"`
	Notes        []string          `json:"notes,omitempty"`
}

type sessionPeerView struct {
	Address   string `json:"address"`
	LastSeen  string `json:"lastSeen"`
	FirstSeen string `json:"firstSeen"`
	Messages  int    `json:"messages"`
}

type sessionCheckIn struct {
	IntervalMs int    `json:"intervalMs"`
	JitterPct  int    `json:"jitterPct"`
	LateAt     string `json:"lateAt,omitempty"`
	LostAt     string `json:"lostAt,omitempty"`
}

type sessionConnView struct {
	Place   int    `json:"place"`
	Channel string `json:"channel"`
	Kind    string `json:"kind"`
}

type sessionConnMove struct {
	At     string `json:"at"`
	From   *int   `json:"from,omitempty"`
	To     int    `json:"to"`
	Reason string `json:"reason,omitempty"`
}

type sessionRestart struct {
	At   string `json:"at"`
	PID  int    `json:"pid"`
	Host string `json:"host,omitempty"`
}

type sessionFeedback struct {
	Level  string `json:"level"`
	Msg    string `json:"msg"`
	Code   string `json:"code,omitempty"`
	TaskID string `json:"taskId,omitempty"`
	Count  int    `json:"count,omitempty"`
	At     string `json:"at"`
	Unread bool   `json:"unread,omitempty"`
	// Ignored: one of its session's ignore rules matches it; never unread.
	Ignored bool `json:"ignored,omitempty"`
	// FromCore: core said it of the session (a restart), not its minion.
	FromCore bool `json:"fromCore,omitempty"`
}

type sessionIdentity struct {
	At           string `json:"at"`
	Scope        string `json:"scope"`
	Who          string `json:"who"`
	CredentialID string `json:"credentialId,omitempty"`
	TaskID       string `json:"taskId,omitempty"`
}

// sessionDetailItems is how many feedback entries, errors, identity changes,
// peers, connection moves and restarts get_session shows of each.
const sessionDetailItems = 10

func handleGetSession(ctx context.Context, s *Server, args getSessionArgs) (toolResult, error) {
	n, err := s.loadSession(ctx, args.SessionID)
	if err != nil {
		return toolResult{}, err
	}
	opID, _ := uuid.Parse(n.OperationID)
	folders, err := s.sessionFolders(ctx, opID)
	if err != nil {
		folders = nil
	}

	v := sessionView{sessionRowView: s.toSessionRowView(n, folders, time.Now())}
	v.Build.ID, v.Build.Description, v.Build.Factory, v.Build.Target, v.Build.Platform =
		n.BuildID, n.BuildDescription, n.ModuleName, n.Target, n.Platform
	v.OpenedAt, v.Staged, v.Persisted, v.MachineID = n.CreatedAt, n.Staged, n.Persisted, deref(n.MachineID)
	v.Addresses, v.Version, v.RoundtripMs, v.CodecDown = n.Addrs, deref(n.Version), n.RoundtripTime, deref(n.CodecDownSince)
	v.Connection, v.RestartCount, v.Factory = n.Conn, n.RestartCount, n.X
	v.ConnectionKind = deref(n.ConnKind)
	t, err := s.sessionTarget(ctx, n)
	if err != nil {
		v.Notes = append(v.Notes, "its target could not be read")
	}
	// Why its tasks wait is asked of a session core calls (one whose minion
	// comes for them is not held up), as the app's console asks it.
	switch {
	case t != nil:
		v.Target = toSessionTargetView(t)
		if protocol.IsBindKind(v.ConnectionKind) {
			v.Waiting = waitingOnTarget(t)
		}
	case protocol.IsBindKind(v.ConnectionKind):
		v.Waiting = waitingOnTarget(nil)
	}
	v.MaxTasks, v.MaxPending, v.MaxNotTaken = n.MaxTasks, n.MaxTasksPending, n.MaxTasksNotTaken
	if n.SleepInterval != nil {
		v.CheckIn = &sessionCheckIn{IntervalMs: *n.SleepInterval, LateAt: deref(n.LateAt), LostAt: deref(n.LostAt)}
		if n.SleepJitter != nil {
			v.CheckIn.JitterPct = *n.SleepJitter
		}
	}
	for i, p := range n.Peers {
		if i == sessionDetailItems {
			break
		}
		v.Peers = append(v.Peers, sessionPeerView{Address: p.Address, FirstSeen: p.FirstSeen, LastSeen: p.LastSeen, Messages: p.Count})
	}
	for i, c := range n.ConnChanges {
		if i == sessionDetailItems {
			break
		}
		v.ConnChanges = append(v.ConnChanges, sessionConnMove{At: c.At, From: c.From, To: c.To, Reason: deref(c.Reason)})
	}
	for i, r := range n.Restarts {
		if i == sessionDetailItems {
			break
		}
		v.LastRestarts = append(v.LastRestarts, sessionRestart{At: r.At, PID: r.Pid, Host: deref(r.Host)})
	}
	for _, d := range n.Via {
		v.Via = append(v.Via, fmt.Sprintf("#%d %s", d.Number, d.SessionID))
	}

	// What the field resolvers read, each best-effort.
	if conns, err := s.deps.MinionSessions.Connections(ctx, n); err != nil {
		v.Notes = append(v.Notes, "its connections could not be read")
	} else {
		for _, c := range conns {
			v.Connections = append(v.Connections, sessionConnView{Place: c.Place, Channel: c.ModuleName, Kind: c.Kind})
		}
	}
	if running, err := s.deps.MinionSessions.RunningTasks(ctx, n); err != nil {
		v.Notes = append(v.Notes, "its running tasks could not be counted")
	} else {
		v.Running = running
	}
	if tunnels, err := s.deps.MinionSessions.RunningTunnels(ctx, n); err == nil {
		v.Tunnels = tunnels
	}
	first := sessionDetailItems
	if page, err := s.deps.MinionSessions.MinionFeedback(ctx, n.ID, nil, nil, nil, &first); err != nil {
		v.Notes = append(v.Notes, "its feedback could not be read")
	} else {
		seen := map[string]bool{}
		for _, f := range page.Nodes {
			seen[f.ID] = true
			v.Feedback = append(v.Feedback, toSessionFeedback(f))
		}
		errLevel := "error"
		if errs, err := s.deps.MinionSessions.MinionFeedback(ctx, n.ID, &errLevel, nil, nil, &first); err == nil {
			for _, f := range errs.Nodes {
				if !seen[f.ID] {
					v.RecentErrors = append(v.RecentErrors, toSessionFeedback(f))
				}
			}
		}
	}
	if page, err := s.deps.MinionSessions.MinionIdentities(ctx, n.ID, nil, &first); err != nil {
		v.Notes = append(v.Notes, "its identity changes could not be read")
	} else {
		for _, e := range page.Nodes {
			v.Identities = append(v.Identities, sessionIdentity{
				At: e.At, Scope: e.Scope, CredentialID: deref(e.CredentialID), TaskID: deref(e.TaskID),
				Who: identityWho(e),
			})
		}
	}

	return toolResult{
		Payload:     v,
		OperationID: &opID,
		Summary:     fmt.Sprintf("read session #%d", n.Number),
	}, nil
}

func toSessionFeedback(f *model.MinionFeedback) sessionFeedback {
	at := deref(f.At)
	if at == "" {
		at = f.ReceivedAt
	}
	out := sessionFeedback{Level: f.Level, Msg: f.Msg, Code: deref(f.Code), TaskID: deref(f.TaskID), At: at, Unread: f.Unread, Ignored: f.Ignored, FromCore: f.FromCore}
	if f.Count > 1 {
		out.Count = f.Count
	}
	return out
}

// identityWho is who an identity change names; "the process's own" for a
// return to it.
func identityWho(e *model.MinionIdentityEvent) string {
	if who := actingOf(&model.MinionIdentity{User: e.User, Domain: e.Domain, Integrity: e.Integrity, How: e.How}); who != "" {
		return who
	}
	return "the process's own"
}

// loadSession reads a session for an agent: the one named, else the one the
// operator has open; a closed or reserved one too.
func (s *Server) loadSession(ctx context.Context, id string) (*model.MinionSession, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		current, ok := focus.Read(ctx, s.deps.Cache, gqlctx.AuthFromContext(ctx).UserID)
		if !ok || current.SessionID == "" {
			return nil, refuse("give session_id: the operator has no session open (find_sessions lists them)")
		}
		id = current.SessionID
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, refuse("session_id is not a session id: find_sessions lists them")
	}
	n, err := s.deps.MinionSessions.MinionSession(ctx, id)
	if err != nil || n == nil {
		return nil, fmt.Errorf("session not found")
	}
	opID, err := uuid.Parse(n.OperationID)
	if err != nil {
		return nil, fmt.Errorf("session not found")
	}
	if _, err := s.authorizeOperation(ctx, opID, models.OperationRoleViewer); err != nil {
		return nil, err
	}
	return n, nil
}

func handleSetSessionDescription(ctx context.Context, s *Server, args setSessionDescriptionArgs) (toolResult, error) {
	if strings.TrimSpace(args.SessionID) == "" {
		return toolResult{}, refuse("give session_id")
	}
	n, err := s.loadSession(ctx, args.SessionID)
	if err != nil {
		return toolResult{}, err
	}
	opID, _ := uuid.Parse(n.OperationID)
	if _, err := s.authorizeOperation(ctx, opID, models.OperationRoleOperator); err != nil {
		return toolResult{}, err
	}
	updated, err := s.deps.MinionSessions.SetMinionSessionDescription(ctx, n.ID, args.Description)
	if err != nil {
		return toolResult{}, toolError("failed to set the description", err)
	}
	return toolResult{
		Payload: struct {
			ID          string `json:"id"`
			Number      int    `json:"number"`
			Description string `json:"description"`
		}{updated.ID, updated.Number, updated.Description},
		OperationID: &opID,
		Summary:     fmt.Sprintf("described session #%d", updated.Number),
	}, nil
}
