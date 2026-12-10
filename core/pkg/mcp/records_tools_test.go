package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// --- operations --------------------------------------------------------------

// list_operations is the owner's memberships narrowed to the key's scope,
// plus Public, each with the role the KEY has there.
func TestListOperations(t *testing.T) {
	t.Run("a scoped key sees its scope and Public", func(t *testing.T) {
		s, w, ctx := newRecordsWorld(t, nil)
		res, err := handleListOperations(ctx, s, listOperationsArgs{})
		if err != nil {
			t.Fatal(err)
		}
		got := mustJSON(t, res.Payload)
		if strings.Contains(got, "Daybreak") || strings.Contains(got, w.opB.String()) {
			t.Errorf("an operation outside the scope was listed: %s", got)
		}
		for _, want := range []string{`"name":"Nightfall","myRole":"operator"`, `"id":"` + models.PublicOperationID.String(),
			"scoped to specific operations", `"returned":2`} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %s in %s", want, got)
			}
		}
	})

	t.Run("an unscoped viewer key sees every membership, capped", func(t *testing.T) {
		s, _, ctx := newRecordsWorld(t, func(a *gqlctx.AgentInfo) {
			a.OperationScopes, a.MaxRole = nil, models.OperationRoleViewer
		})
		res, err := handleListOperations(ctx, s, listOperationsArgs{})
		if err != nil {
			t.Fatal(err)
		}
		got := mustJSON(t, res.Payload)
		// The owner is an admin of Daybreak; the key reads it as a viewer.
		for _, want := range []string{`"name":"Daybreak","myRole":"viewer"`, `"name":"Nightfall","myRole":"viewer"`, `"returned":3`} {
			if !strings.Contains(got, want) {
				t.Errorf("missing %s in %s", want, got)
			}
		}
		if strings.Contains(got, "scoped to specific") {
			t.Errorf("an unscoped key told it is scoped: %s", got)
		}
	})
}

func TestCappedRoleFor(t *testing.T) {
	op := &models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{{UserID: uuid.New(), Role: models.OperationRoleAdmin}}}
	if got := cappedRoleFor(gqlctx.AuthInfo{UserID: uuid.NewString()}, op); got != "" {
		t.Errorf("no agent: %q", got)
	}
	agent := gqlctx.AuthInfo{UserID: uuid.NewString(), Agent: &gqlctx.AgentInfo{MaxRole: models.OperationRoleOperator}}
	if got := cappedRoleFor(agent, op); got != "" {
		t.Errorf("not a member: %q", got)
	}
	agent.UserID = op.Members[0].UserID.String()
	if got := cappedRoleFor(agent, op); got != "operator" {
		t.Errorf("an admin under an operator cap: %q", got)
	}
}

func TestGetOperationSummary(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	res, err := handleGetOperationSummary(ctx, s, getOperationSummaryArgs{})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"name":"Nightfall"`, `"hosts":3`, `"credentials":4`, `"hashes":5`, `"openTasks":6`, `"wikiPages":7`, `"sessions":0`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if res.OperationID == nil || *res.OperationID != w.opA {
		t.Errorf("attributed to %v", res.OperationID)
	}

	// A count that fails is unknown, not zero, and says so.
	w.hosts.err = errors.New("socket closed")
	res, err = handleGetOperationSummary(ctx, s, getOperationSummaryArgs{OperationID: w.opA.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, "Could not count hosts") {
		t.Errorf("a failed count went unsaid: %s", got)
	}

	if _, err := handleGetOperationSummary(ctx, s, getOperationSummaryArgs{OperationID: w.opB.String()}); err == nil || !isRefusal(err) {
		t.Errorf("an operation outside the scope: %v", err)
	}
	if _, err := handleGetOperationSummary(ctx, s, getOperationSummaryArgs{OperationID: "nope"}); err == nil {
		t.Error("a malformed id")
	}
}

// --- hosts -------------------------------------------------------------------

func TestGetHost(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	host := &models.Host{HostID: uuid.New(), OperationID: w.opA, Hostname: "dc01",
		Interfaces: []models.Interface{{Name: "eth0", MAC: "aa:bb", Addresses: []string{"10.0.0.5/24"}}},
		Routes:     []models.Route{{Destination: "0.0.0.0/0", Gateway: "10.0.0.1", Interface: "eth0"}},
		Logins:     []models.Login{{User: "root", From: "10.0.0.9", TTY: "pts/0", LastSeen: "Mon", Count: 2}}}
	w.hosts.byID[host.HostID] = host
	res, err := handleGetHost(ctx, s, getHostArgs{HostID: host.HostID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"addresses":["10.0.0.5/24"]`, `"loginCount":1`, `"mac":"aa:bb"`,
		`"gateway":"10.0.0.1"`, `"from":"10.0.0.9","tty":"pts/0","lastSeen":"Mon","count":2`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}

	other := &models.Host{HostID: uuid.New(), OperationID: w.opB}
	w.hosts.byID[other.HostID] = other
	if _, err := handleGetHost(ctx, s, getHostArgs{HostID: other.HostID.String()}); err == nil {
		t.Error("read a host in an operation outside the scope")
	}
	if _, err := handleGetHost(ctx, s, getHostArgs{HostID: uuid.NewString()}); err == nil || err.Error() != "host not found" {
		t.Errorf("a missing host: %v", err)
	}
}

func TestFindHostsPassesTheSearch(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	res, err := handleFindHosts(ctx, s, findHostsArgs{Search: "dc", Cursor: "c3"})
	if err != nil {
		t.Fatal(err)
	}
	if *w.hosts.search != "dc" || *w.hosts.after != "c3" || res.Summary != "searched hosts (0 shown of 3)" {
		t.Errorf("search %v after %v summary %q", w.hosts.search, w.hosts.after, res.Summary)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, "0 of 3 results shown") {
		t.Errorf("more behind the page went unsaid: %s", got)
	}
	w.hosts.err = errors.New("boom")
	if _, err := handleFindHosts(ctx, s, findHostsArgs{}); err == nil || !strings.Contains(err.Error(), "failed to search hosts") {
		t.Errorf("a failed search: %v", err)
	}
}

// The network shape an agent sends reaches the resolver whole: what
// interfaces, routes and logins it gave, and nothing it did not.
func TestCreateHostCarriesTheNetworkShape(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	_, err := handleCreateHost(ctx, s, createHostArgs{
		Hostname: "web01", OS: "Debian 12",
		Interfaces: []interfaceArg{{Name: "eth0", Addresses: []string{"10.0.5.12/24"}}},
		Routes:     []routeArg{{Destination: "0.0.0.0/0", Gateway: "10.0.5.1"}},
		Logins:     []loginArg{{User: "root"}, {User: "deploy", From: "10.0.5.7", Count: 3}},
	})
	if err != nil {
		t.Fatal(err)
	}
	in := w.hosts.created
	if in.Hostname != "web01" || *in.Os != "Debian 12" || in.Description != nil {
		t.Errorf("fields %+v", in)
	}
	if len(in.Interfaces) != 1 || in.Interfaces[0].Mac != nil || in.Interfaces[0].Addresses[0] != "10.0.5.12/24" {
		t.Errorf("interfaces %+v", in.Interfaces[0])
	}
	if in.Routes[0].Interface != nil || *in.Routes[0].Gateway != "10.0.5.1" {
		t.Errorf("routes %+v", in.Routes[0])
	}
	// A count left out is not a count of zero.
	if in.Logins[0].Count != nil || in.Logins[0].From != nil || *in.Logins[1].Count != 3 || *in.Logins[1].From != "10.0.5.7" {
		t.Errorf("logins %+v %+v", in.Logins[0], in.Logins[1])
	}

	if _, err := handleCreateHost(ctx, s, createHostArgs{Hostname: "x", visualIdentity: visualIdentity{Emoji: "🖥", Icon: "Server"}}); err == nil {
		t.Error("emoji and icon together")
	}
	if _, err := handleCreateHost(ctx, s, createHostArgs{OperationID: w.opB.String(), Hostname: "x"}); err == nil {
		t.Error("created a host in an operation outside the scope")
	}
}

// update_host's lists replace when given, clear when empty and stay when
// left out: three answers the resolver tells apart by nil.
func TestUpdateHostListsReplaceClearOrStay(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	host := &models.Host{HostID: uuid.New(), OperationID: w.opA, Hostname: "dc01"}
	w.hosts.byID[host.HostID] = host

	res, err := handleUpdateHost(ctx, s, updateHostArgs{HostID: host.HostID.String(), Hostname: "dc02", Routes: []routeArg{}})
	if err != nil {
		t.Fatal(err)
	}
	in := w.hosts.updated
	if in.Interfaces != nil || in.Logins != nil {
		t.Errorf("lists left out were sent: %+v", in)
	}
	if in.Routes == nil || len(in.Routes) != 0 {
		t.Errorf("an empty list should clear: %+v", in.Routes)
	}
	if res.Summary != "updated host dc02" {
		t.Errorf("summary %q", res.Summary)
	}

	viewer, vw, vctx := newRecordsWorld(t, func(a *gqlctx.AgentInfo) { a.MaxRole = models.OperationRoleViewer })
	vh := &models.Host{HostID: uuid.New(), OperationID: vw.opA}
	vw.hosts.byID[vh.HostID] = vh
	if _, err := handleUpdateHost(vctx, viewer, updateHostArgs{HostID: vh.HostID.String(), Hostname: "x"}); err == nil || vw.hosts.updated != nil {
		t.Errorf("a viewer-capped key changed a host: %v", err)
	}
	if _, err := handleUpdateHost(ctx, s, updateHostArgs{HostID: host.HostID.String(), visualIdentity: visualIdentity{Icon: "NotARealIcon"}}); err == nil {
		t.Error("a misspelt icon")
	}
}

// --- hashes ------------------------------------------------------------------

func TestParseHashStatus(t *testing.T) {
	if s, err := parseHashStatus(""); s != nil || err != nil {
		t.Errorf("empty: %v %v", s, err)
	}
	if s, err := parseHashStatus(" cracked "); err != nil || *s != models.HashStatusCracked {
		t.Errorf("cracked: %v %v", s, err)
	}
	if _, err := parseHashStatus("DONE"); err == nil {
		t.Error("an unknown status")
	}
}

func TestHashTools(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	long := strings.Repeat("a", 100)
	hash := &models.Hash{HashID: uuid.New(), OperationID: w.opA, Value: long}
	w.hashes.byID[hash.HashID] = hash

	res, err := handleGetHash(ctx, s, getHashArgs{HashID: hash.HashID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, long) {
		t.Errorf("get_hash gives the whole value: %s", got)
	}
	if res.Summary != "read hash "+long[:24]+"…" {
		t.Errorf("summary %q", res.Summary)
	}

	if _, err := handleCreateHash(ctx, s, createHashArgs{Value: "x", Status: "BOGUS"}); err == nil {
		t.Error("a bad status")
	}
	if _, err := handleCreateHash(ctx, s, createHashArgs{Value: "abc", Status: "queued", Comment: "from dc01"}); err != nil {
		t.Fatal(err)
	}
	if *w.hashes.created.Status != models.HashStatusQueued || *w.hashes.created.Comment != "from dc01" {
		t.Errorf("created %+v", w.hashes.created)
	}

	if _, err := handleUpdateHash(ctx, s, updateHashArgs{HashID: hash.HashID.String(), Status: "nope"}); err == nil {
		t.Error("a bad status on update")
	}
	if _, err := handleUpdateHash(ctx, s, updateHashArgs{HashID: hash.HashID.String(), Tags: []string{"dc01"}}); err != nil {
		t.Fatal(err)
	}
	if w.hashes.updated.Status != nil || w.hashes.updated.Tags[0] != "dc01" {
		t.Errorf("updated %+v", w.hashes.updated)
	}

	if _, err := handleFindHashes(ctx, s, findHashesArgs{Status: "cracked"}); err != nil {
		t.Fatal(err)
	}
	if len(w.hashes.statuses) != 1 || w.hashes.statuses[0] != models.HashStatusCracked {
		t.Errorf("statuses %v", w.hashes.statuses)
	}
	if _, err := handleFindHashes(ctx, s, findHashesArgs{Status: "x"}); err == nil {
		t.Error("a bad status filter")
	}
}

func TestImportHashes(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	if _, err := handleImportHashes(ctx, s, importHashesArgs{Text: " \n "}); err == nil || !isRefusal(err) {
		t.Errorf("empty text: %v", err)
	}
	res, err := handleImportHashes(ctx, s, importHashesArgs{Text: "a\nb\nc", Tags: []string{"dump"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); got != `{"added":2,"skipped":1,"notes":["1 were already recorded in this operation and were not added again."]}` {
		t.Errorf("payload %s", got)
	}
	if w.hashes.imported.Text != "a\nb\nc" || w.hashes.imported.Comment != nil {
		t.Errorf("imported %+v", w.hashes.imported)
	}
}

func TestMarkHashCracked(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	hash := &models.Hash{HashID: uuid.New(), OperationID: w.opA, Value: "abc"}
	w.hashes.byID[hash.HashID] = hash

	if _, err := handleMarkHashCracked(ctx, s, markHashCrackedArgs{HashID: hash.HashID.String()}); err == nil {
		t.Error("neither a credential nor a name")
	}
	if _, err := handleMarkHashCracked(ctx, s, markHashCrackedArgs{HashID: hash.HashID.String(), Name: "admin", Password: "Summer2026!"}); err != nil {
		t.Fatal(err)
	}
	nc := w.hashes.cracked.NewCredential
	if nc == nil || nc.Type != models.CredentialTypePlaintext || *nc.Validity != models.CredentialValidityValid || *nc.Password != "Summer2026!" {
		t.Errorf("new credential %+v", nc)
	}
	credID := uuid.NewString()
	if _, err := handleMarkHashCracked(ctx, s, markHashCrackedArgs{HashID: hash.HashID.String(), CredentialID: credID, Name: "ignored"}); err != nil {
		t.Fatal(err)
	}
	if w.hashes.cracked.CredentialID == nil || *w.hashes.cracked.CredentialID != credID || w.hashes.cracked.NewCredential != nil {
		t.Errorf("link %+v", w.hashes.cracked)
	}
}

// --- tasks -------------------------------------------------------------------

func TestFindTasksWithholdsColleaguesTasks(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	w.tasks.conn = &model.TaskConnection{TotalCount: 3, Edges: []*model.TaskEdge{
		{Cursor: "c0", Node: &models.Task{TaskID: uuid.New(), Name: "ours", AssigneeIDs: []uuid.UUID{w.owner}}},
		{Cursor: "c1", Node: &models.Task{TaskID: uuid.New(), Name: "bob's", AssigneeIDs: []uuid.UUID{w.colleague}}},
		{Cursor: "c2", Node: &models.Task{TaskID: uuid.New(), Name: "free"}},
	}}
	res, err := handleFindTasks(ctx, s, findTasksArgs{Stage: "TODO"})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if strings.Contains(got, "bob's") || !strings.Contains(got, "1 task(s) on this page are assigned to other operators") {
		t.Errorf("page %s", got)
	}
	if res.Summary != "searched tasks (2 shown, 1 withheld)" {
		t.Errorf("summary %q", res.Summary)
	}
	if _, err := handleFindTasks(ctx, s, findTasksArgs{Stage: "doing"}); err == nil {
		t.Error("an unknown stage")
	}
}

func TestGetTask(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	wikiID := uuid.New()
	ours := &models.Task{TaskID: uuid.New(), OperationID: w.opA, Name: "ours", Summary: "done it", WikiReferences: []uuid.UUID{wikiID}}
	bobs := &models.Task{TaskID: uuid.New(), OperationID: w.opA, Name: "bob's", AssigneeIDs: []uuid.UUID{w.colleague}}
	w.tasks.byID[ours.TaskID], w.tasks.byID[bobs.TaskID] = ours, bobs

	res, err := handleGetTask(ctx, s, getTaskArgs{TaskID: ours.TaskID.String()})
	if err != nil {
		t.Fatal(err)
	}
	// No repository to name it with: the link is still there, unnamed.
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"wikiReferences":[{"id":"` + wikiID.String() + `","name":""}]`, `"credentialReferences":[]`, `"summary":"done it"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if _, err := handleGetTask(ctx, s, getTaskArgs{TaskID: bobs.TaskID.String()}); err == nil || !isRefusal(err) {
		t.Errorf("a colleague's task: %v", err)
	}
}

func TestUpdateTaskScores(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	task := &models.Task{TaskID: uuid.New(), OperationID: w.opA, Name: "t"}
	w.tasks.byID[task.TaskID] = task

	if _, err := handleUpdateTask(ctx, s, updateTaskArgs{TaskID: task.TaskID.String(), RiskScore: ptr(11)}); err == nil {
		t.Error("a risk past 10")
	}
	if _, err := handleUpdateTask(ctx, s, updateTaskArgs{TaskID: task.TaskID.String(), ProfitScore: ptr(-1)}); err == nil {
		t.Error("a negative profit")
	}
	if _, err := handleUpdateTask(ctx, s, updateTaskArgs{TaskID: task.TaskID.String(), RiskScore: ptr(7), Name: "renamed"}); err != nil {
		t.Fatal(err)
	}
	if in := w.tasks.updated; *in.RiskScore != 7 || in.ProfitScore != nil || *in.Name != "renamed" || in.Description != nil {
		t.Errorf("update %+v", in)
	}
}

// A score set to 0 is set, as the arguments arrive: 0 was read as "leave
// it", so a task could never be scored down to 0 and the call said it had.
func TestUpdateTaskScoreToZero(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	task := &models.Task{TaskID: uuid.New(), OperationID: w.opA, Name: "t", RiskScore: 5}
	w.tasks.byID[task.TaskID] = task

	var args updateTaskArgs
	if err := json.Unmarshal([]byte(`{"task_id":"`+task.TaskID.String()+`","risk_score":0}`), &args); err != nil {
		t.Fatal(err)
	}
	if _, err := handleUpdateTask(ctx, s, args); err != nil {
		t.Fatal(err)
	}
	if in := w.tasks.updated; in.RiskScore == nil || *in.RiskScore != 0 || in.ProfitScore != nil {
		t.Fatalf("risk_score 0 was not passed on as 0: %+v", in)
	}
}

func TestChangeTaskStage(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	task := &models.Task{TaskID: uuid.New(), OperationID: w.opA, Name: "t"}
	w.tasks.byID[task.TaskID] = task
	if _, err := handleChangeTaskStage(ctx, s, changeTaskStageArgs{TaskID: task.TaskID.String(), Stage: "FINISHED"}); err == nil {
		t.Error("an unknown stage")
	}
	res, err := handleChangeTaskStage(ctx, s, changeTaskStageArgs{TaskID: task.TaskID.String(), Stage: "DONE", Status: "SUCCESS", Summary: "owned"})
	if err != nil {
		t.Fatal(err)
	}
	if in := w.tasks.staged; in.Stage != models.TaskStageDone || *in.Status != models.TaskStatus("SUCCESS") || *in.Summary != "owned" {
		t.Errorf("stage %+v", in)
	}
	if res.Summary != "moved task t to DONE" {
		t.Errorf("summary %q", res.Summary)
	}
}

// The agent takes itself on and off a task, and leaves a colleague on it.
func TestSetTaskAssignment(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	shared := &models.Task{TaskID: uuid.New(), OperationID: w.opA, Name: "shared", AssigneeIDs: []uuid.UUID{w.colleague, w.owner}}
	w.tasks.byID[shared.TaskID] = shared

	if _, err := handleSetTaskAssignment(ctx, s, setTaskAssignmentArgs{TaskID: shared.TaskID.String(), Assigned: false}); err != nil {
		t.Fatal(err)
	}
	if len(w.tasks.assignees) != 1 || w.tasks.assignees[0] != w.colleague.String() {
		t.Errorf("assignees %v", w.tasks.assignees)
	}
	res, err := handleSetTaskAssignment(ctx, s, setTaskAssignmentArgs{TaskID: shared.TaskID.String(), Assigned: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(w.tasks.assignees) != 2 || !strings.HasPrefix(res.Summary, "assigned the operator to") {
		t.Errorf("assignees %v, summary %q", w.tasks.assignees, res.Summary)
	}
}

func TestLinkTask(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	task := &models.Task{TaskID: uuid.New(), OperationID: w.opA, Name: "t"}
	w.tasks.byID[task.TaskID] = task
	cred := &models.Credential{CredentialID: uuid.New(), OperationID: w.opA, Name: "c"}
	w.creds.byID[cred.CredentialID] = cred

	if _, err := handleLinkTask(ctx, s, linkTaskArgs{TaskID: task.TaskID.String()}); err == nil || !isRefusal(err) {
		t.Errorf("nothing to link: %v", err)
	}
	if _, err := handleLinkTask(ctx, s, linkTaskArgs{TaskID: task.TaskID.String(), WikiIDs: []string{uuid.NewString()}}); err == nil ||
		!strings.Contains(err.Error(), "nothing could be linked") {
		t.Errorf("every link failed: %v", err)
	}
	res, err := handleLinkTask(ctx, s, linkTaskArgs{TaskID: task.TaskID.String(), CredentialIDs: []string{cred.CredentialID.String()},
		WikiIDs: []string{"not-an-id"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(w.tasks.credLinked) != 1 || res.Summary != "linked 1 reference(s) to task t" ||
		!strings.Contains(mustJSON(t, res.Payload), "could not link wiki page not-an-id") {
		t.Errorf("linked %v, %q, %s", w.tasks.credLinked, res.Summary, mustJSON(t, res.Payload))
	}
}

// --- timeline ----------------------------------------------------------------

func TestTimelineTools(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	actor := uuid.New()
	w.timeline.conn = &model.TimelineEventConnection{Edges: []*model.TimelineEventEdge{
		{Cursor: "c0", Node: &models.OperationEvent{EventID: uuid.New(), Topic: "hash.cracked", SubjectName: "abc", ActorID: &actor}},
	}}
	res, err := handleGetTimeline(ctx, s, getTimelineArgs{})
	if err != nil {
		t.Fatal(err)
	}
	if w.timeline.date == "" || w.timeline.after != nil {
		t.Errorf("date %q after %v", w.timeline.date, w.timeline.after)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"actor":"Claude (via alice)"`) || !strings.Contains(got, `"topic":"hash.cracked"`) {
		t.Errorf("events %s", got)
	}

	res, err = handleCreateTimelineEvent(ctx, s, createTimelineEventArgs{Name: "DC owned"})
	if err != nil {
		t.Fatal(err)
	}
	if w.timeline.created.OccurredAt == "" || res.Summary != `added timeline marker "DC owned"` {
		t.Errorf("created %+v, %q", w.timeline.created, res.Summary)
	}
	if _, err := handleCreateTimelineEvent(ctx, s, createTimelineEventArgs{Name: "x", visualIdentity: visualIdentity{Icon: "NoSuchIcon"}}); err == nil {
		t.Error("a misspelt icon")
	}
}

// --- skills ------------------------------------------------------------------

func TestSkillTools(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	if _, err := handleFindSkills(ctx, s, findSkillsArgs{}); err == nil || !isRefusal(err) {
		t.Errorf("no registry: %v", err)
	}
	if _, err := handleGetSkill(ctx, s, getSkillArgs{Name: "recon-sweep"}); err == nil || !isRefusal(err) {
		t.Errorf("no registry: %v", err)
	}

	repo := newMemSkillRepo()
	mine := &models.Skill{SkillID: uuid.New(), Name: "recon-sweep", Description: "sweeps a subnet", OwnerUserID: w.owner,
		OwnerUsername: "alice", CurrentVersion: 2}
	theirs := &models.Skill{SkillID: uuid.New(), Name: "ad-enum", OwnerUserID: w.colleague, OwnerUsername: "bob", CurrentVersion: 1}
	repo.skills[mine.Name], repo.skills[theirs.Name] = mine, theirs
	repo.versions[mine.SkillID] = []models.SkillVersion{{Version: 1, UploadedByName: "alice"}, {Version: 2, UploadedByName: "alice", Notes: "faster"}}
	s.deps.Skills = skillsService(repo)

	res, err := handleFindSkills(ctx, s, findSkillsArgs{Query: "subnet"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"name":"recon-sweep"`) || strings.Contains(got, "ad-enum") ||
		!strings.Contains(got, `"mine":true`) {
		t.Errorf("find %s", got)
	}
	res, err = handleFindSkills(ctx, s, findSkillsArgs{Query: "nothing like it"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, "Nobody has published") {
		t.Errorf("none %s", got)
	}
	res, err = handleFindSkills(ctx, s, findSkillsArgs{Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, "Showing 1 of 5 skills") {
		t.Errorf("limit %s", got)
	}

	res, err = handleGetSkill(ctx, s, getSkillArgs{Name: "recon-sweep"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"howToUpdate"`) || !strings.Contains(got, `"notes":"faster"`) {
		t.Errorf("mine %s", got)
	}
	res, err = handleGetSkill(ctx, s, getSkillArgs{Name: "ad-enum"})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); strings.Contains(got, "howToUpdate") {
		t.Errorf("only the owner is told how to publish over a skill: %s", got)
	}
	if _, err := handleGetSkill(ctx, s, getSkillArgs{Name: "no-such-skill"}); err == nil || !isRefusal(err) {
		t.Errorf("a missing skill: %v", err)
	}
	res, err = handleGetSkill(ctx, s, getSkillArgs{Name: " LOGOS "})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"builtIn":true`) {
		t.Errorf("built-in %s", got)
	}
}

// --- resources and prompts ---------------------------------------------------

func TestWikiResource(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	doc := &models.WikiDocument{DocumentID: uuid.New(), OperationID: w.opA, Title: "Recon", Content: "# Recon\n\nhosts"}
	big := &models.WikiDocument{DocumentID: uuid.New(), OperationID: w.opA, Title: "Dump", Content: strings.Repeat("line\n", maxWikiBodyBytes/4)}
	w.wiki.byID[doc.DocumentID], w.wiki.byID[big.DocumentID] = doc, big

	res, err := readURI(ctx, s, opResourceScheme+w.opA.String()+wikiResourceSegment+doc.DocumentID.String())
	if err != nil {
		t.Fatal(err)
	}
	if res.Contents[0].Text != doc.Content || res.Contents[0].MIMEType != resourceMIMEText {
		t.Errorf("page %+v", res.Contents[0])
	}
	res, err = readURI(ctx, s, opResourceScheme+w.opA.String()+wikiResourceSegment+big.DocumentID.String())
	if err != nil {
		t.Fatal(err)
	}
	if text := res.Contents[0].Text; len(text) > maxWikiBodyBytes+200 || !strings.Contains(text, "get_wiki_document full:true") {
		t.Errorf("a long page is cut and says how to read on: %d bytes", len(text))
	}
	if _, err := readURI(ctx, s, "logos://op/"+w.opA.String()+"/task/x"); err == nil {
		t.Error("an unknown kind")
	}
}

func TestPrompts(t *testing.T) {
	s := New(Deps{})
	t.Cleanup(s.Close)
	handler := promptHandler(triageFindings)
	res, err := handler(context.Background(), &mcp.GetPromptRequest{Params: &mcp.GetPromptParams{Arguments: map[string]string{"operation_id": "op-1"}}})
	if err != nil {
		t.Fatal(err)
	}
	if text := res.Messages[0].Content.(*mcp.TextContent).Text; !strings.HasPrefix(text, "Triage operation op-1.") {
		t.Errorf("triage %q", text[:40])
	}
	if text := whatsChanged(map[string]string{}); !strings.Contains(text, "the operation the operator currently has open") {
		t.Errorf("an implicit operation is named as such: %q", text[:80])
	}
	if text := engagementNotes(map[string]string{"host_id": "h-1"}); !strings.HasPrefix(text, "Draft notes for host h-1.") {
		t.Errorf("notes %q", text[:40])
	}
}

// --- credentials -------------------------------------------------------------

func TestCredentialWrites(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	cred := &models.Credential{CredentialID: uuid.New(), OperationID: w.opA, Name: "svc", Type: models.CredentialTypeOther}
	w.creds.byID[cred.CredentialID] = cred

	res, err := handleUpdateCredential(ctx, s, updateCredentialArgs{CredentialID: cred.CredentialID.String(), Type: strPtr("plaintext")})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != `converted the credential "svc" from OTHER to PLAINTEXT` {
		t.Errorf("summary %q", res.Summary)
	}
	if _, err := handleUpdateCredential(ctx, s, updateCredentialArgs{CredentialID: cred.CredentialID.String(), Validity: strPtr("maybe")}); err == nil {
		t.Error("an unknown validity")
	}
	res, err = handleAddCredentialComment(ctx, s, addCredentialCommentArgs{CredentialID: cred.CredentialID.String(), Text: "works on dc01"})
	if err != nil || res.Summary != "commented on credential svc" {
		t.Fatalf("%v %q", err, res.Summary)
	}

	other := &models.Credential{CredentialID: uuid.New(), OperationID: w.opB, Name: "theirs"}
	w.creds.byID[other.CredentialID] = other
	if _, err := handleAddCredentialComment(ctx, s, addCredentialCommentArgs{CredentialID: other.CredentialID.String(), Text: "x"}); err == nil {
		t.Error("commented on a credential outside the scope")
	}
	if _, err := handleGetCredential(ctx, s, getCredentialArgs{CredentialID: other.CredentialID.String()}); err == nil {
		t.Error("read a credential outside the scope")
	}
}

func TestFindCredentialsFilters(t *testing.T) {
	s, _, ctx := newRecordsWorld(t, nil)
	if _, err := handleFindCredentials(ctx, s, findCredentialsArgs{Type: "password"}); err == nil || !isRefusal(err) {
		t.Errorf("an old type: %v", err)
	}
	if _, err := handleFindCredentials(ctx, s, findCredentialsArgs{Validity: []string{"valid", "nope"}}); err == nil || !isRefusal(err) {
		t.Errorf("an unknown validity: %v", err)
	}
	res, err := handleFindCredentials(ctx, s, findCredentialsArgs{Type: "key", Validity: []string{"valid"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Summary != "searched credentials (0 shown of 4)" {
		t.Errorf("summary %q", res.Summary)
	}
}
