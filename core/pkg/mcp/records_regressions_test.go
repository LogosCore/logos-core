package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/focus"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"
)

// A page cut to the response budget has to continue right after its last
// row. Its nextCursor used to be the end of the whole connection page, so the
// rows fit dropped were skipped by the very paging its note asked for.
func TestListCursorFollowsTheTrimmedPage(t *testing.T) {
	const n = 50
	big := strings.Repeat("x", 3000)

	cases := []struct {
		name string
		fill func(w *recordsWorld)
		call func(ctx context.Context, s *Server, w *recordsWorld) (toolResult, error)
	}{
		{"find_machines", func(w *recordsWorld) {
			conn := &model.MachineConnection{PageInfo: pageInfo(n - 1), TotalCount: 400}
			for i := 0; i < n; i++ {
				conn.Edges = append(conn.Edges, &model.MachineEdge{Cursor: cursorAt(i),
					Node: &models.Machine{MachineID: uuid.New(), Hostname: cursorAt(i), Description: big}})
			}
			w.machines.conn = conn
		}, func(ctx context.Context, s *Server, w *recordsWorld) (toolResult, error) {
			return handleFindMachines(ctx, s, findMachinesArgs{Limit: n})
		}},
		{"find_credentials", func(w *recordsWorld) {
			conn := &model.CredentialConnection{PageInfo: pageInfo(n - 1), TotalCount: 400}
			for i := 0; i < n; i++ {
				conn.Edges = append(conn.Edges, &model.CredentialEdge{Cursor: cursorAt(i),
					Node: &models.Credential{CredentialID: uuid.New(), Name: cursorAt(i), Type: models.CredentialTypePlaintext, Password: big}})
			}
			w.creds.conn = conn
		}, func(ctx context.Context, s *Server, w *recordsWorld) (toolResult, error) {
			return handleFindCredentials(ctx, s, findCredentialsArgs{Limit: n})
		}},
		{"find_hashes", func(w *recordsWorld) {
			conn := &model.HashConnection{PageInfo: pageInfo(n - 1), TotalCount: 400}
			for i := 0; i < n; i++ {
				conn.Edges = append(conn.Edges, &model.HashEdge{Cursor: cursorAt(i),
					Node: &models.Hash{HashID: uuid.New(), Value: cursorAt(i), Comment: big}})
			}
			w.hashes.conn = conn
		}, func(ctx context.Context, s *Server, w *recordsWorld) (toolResult, error) {
			return handleFindHashes(ctx, s, findHashesArgs{Limit: n})
		}},
		{"find_tasks", func(w *recordsWorld) {
			conn := &model.TaskConnection{PageInfo: pageInfo(n - 1), TotalCount: 400}
			for i := 0; i < n; i++ {
				conn.Edges = append(conn.Edges, &model.TaskEdge{Cursor: cursorAt(i),
					Node: &models.Task{TaskID: uuid.New(), Name: cursorAt(i), Description: big}})
			}
			w.tasks.conn = conn
		}, func(ctx context.Context, s *Server, w *recordsWorld) (toolResult, error) {
			return handleFindTasks(ctx, s, findTasksArgs{Limit: n})
		}},
		{"get_timeline", func(w *recordsWorld) {
			conn := &model.TimelineEventConnection{PageInfo: pageInfo(n - 1)}
			for i := 0; i < n; i++ {
				conn.Edges = append(conn.Edges, &model.TimelineEventEdge{Cursor: cursorAt(i),
					Node: &models.OperationEvent{EventID: uuid.New(), SubjectName: big}})
			}
			w.timeline.conn = conn
		}, func(ctx context.Context, s *Server, w *recordsWorld) (toolResult, error) {
			return handleGetTimeline(ctx, s, getTimelineArgs{Limit: n})
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, w, ctx := newRecordsWorld(t, nil)
			tc.fill(w)
			res, err := tc.call(ctx, s, w)
			if err != nil {
				t.Fatal(err)
			}
			got := decode[pageOf](t, res.Payload)
			if got.Returned == 0 || got.Returned >= n {
				t.Fatalf("returned %d of %d: the fixture should be cut by the budget", got.Returned, n)
			}
			if want := cursorAt(got.Returned - 1); got.NextCursor != want {
				t.Errorf("nextCursor = %q after %d rows shown, want %q: the rows cut would be skipped",
					got.NextCursor, got.Returned, want)
			}
		})
	}
}

// A page that fits keeps the connection's own cursor.
func TestListCursorUntrimmedIsTheConnections(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	w.machines.conn = &model.MachineConnection{PageInfo: pageInfo(9), TotalCount: 30}
	for i := 0; i < 2; i++ {
		w.machines.conn.Edges = append(w.machines.conn.Edges, &model.MachineEdge{Cursor: cursorAt(i),
			Node: &models.Machine{MachineID: uuid.New(), Hostname: "web"}})
	}
	res, err := handleFindMachines(ctx, s, findMachinesArgs{})
	if err != nil {
		t.Fatal(err)
	}
	if got := decode[pageOf](t, res.Payload); got.NextCursor != cursorAt(9) || got.Returned != 2 {
		t.Fatalf("page %+v", got)
	}
}

// get_timeline handed out a nextCursor and took none back, so a day with
// more events than a page could not be read past its first page.
func TestGetTimelineTakesItsCursorBack(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	if _, err := handleGetTimeline(ctx, s, getTimelineArgs{Cursor: "c24"}); err != nil {
		t.Fatal(err)
	}
	if w.timeline.after == nil || *w.timeline.after != "c24" {
		t.Fatalf("after = %v, want the cursor given", w.timeline.after)
	}
}

// focusIn publishes the owner's focus as the SPA would.
func focusIn(t *testing.T, w *recordsWorld, f focus.Focus) {
	t.Helper()
	w.cache.data["focus:"+w.owner.String()] = mustJSON(t, f)
}

// The operator's focus names records — a session, the folder open on a
// target, what they searched for — in whatever operation they are in. In one
// outside the key's scope, none of it is the key's to read: only that the
// operator is present.
func TestGetUserFocusWithholdsAnOperationOutsideTheKey(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	focusIn(t, w, focus.Focus{
		Route: "/sessions", OperationID: w.opB.String(), SessionID: uuid.NewString(),
		FileBrowserPath: `C:\Users\ceo\Desktop`, SearchSummary: `credentials matching "vpn"`,
		MachineID: uuid.NewString(), UpdatedAt: "2026-12-10T01:00:00Z",
	})

	res, err := handleGetUserFocus(ctx, s, getUserFocusArgs{})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, leaked := range []string{w.opB.String(), "sessionId", "fileBrowserPath", "Desktop", "vpn", "machineId", "/sessions"} {
		if strings.Contains(got, leaked) {
			t.Errorf("%q reached the agent: %s", leaked, got)
		}
	}
	if !strings.Contains(got, `"present":true`) || !strings.Contains(got, "outside this key's scope") {
		t.Errorf("the operator is present, elsewhere: %s", got)
	}
	if res.OperationID != nil {
		t.Errorf("the call was attributed to %s, an operation the key cannot read", res.OperationID)
	}
}

// In the key's own operation the focus is whole, with the counts.
func TestGetUserFocusInScope(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	session := uuid.NewString()
	focusIn(t, w, focus.Focus{Route: "/sessions", OperationID: w.opA.String(), SessionID: session,
		WikiOperationID: models.PublicOperationID.String(), WikiDocumentID: "doc-1"})

	res, err := handleGetUserFocus(ctx, s, getUserFocusArgs{})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{session, `"route":"/sessions"`, `"wikiDocumentId":"doc-1"`,
		`"machines":3`, `"credentials":4`, `"hashes":5`, `"openTasks":6`, `"wikiPages":7`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if res.OperationID == nil || *res.OperationID != w.opA {
		t.Errorf("attributed to %v, want the focused operation", res.OperationID)
	}
}

// A wiki in another operation than the scoped one is checked on its own: the
// operation stays, the page the key may not read goes, with the route naming
// it.
func TestGetUserFocusWithholdsAWikiOutsideTheKey(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	doc := uuid.NewString()
	focusIn(t, w, focus.Focus{Route: "/wiki/" + doc, OperationID: w.opA.String(),
		WikiOperationID: w.opB.String(), WikiDocumentID: doc})

	res, err := handleGetUserFocus(ctx, s, getUserFocusArgs{})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if strings.Contains(got, doc) || strings.Contains(got, w.opB.String()) {
		t.Errorf("the other operation's page reached the agent: %s", got)
	}
	if !strings.Contains(got, w.opA.String()) {
		t.Errorf("the key's own operation was withheld too: %s", got)
	}
}

func TestGetUserFocusAway(t *testing.T) {
	s, _, ctx := newRecordsWorld(t, nil)
	res, err := handleGetUserFocus(ctx, s, getUserFocusArgs{})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"present":false`) || res.OperationID != nil {
		t.Fatalf("away: %s", got)
	}
}

func readURI(ctx context.Context, s *Server, uri string) (*mcp.ReadResourceResult, error) {
	return s.readResource(ctx, &mcp.ReadResourceRequest{Params: &mcp.ReadResourceParams{URI: uri}})
}

// The focus resource is the same focus by another door, and withholds the
// same.
func TestFocusResourceWithholdsAnOperationOutsideTheKey(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	focusIn(t, w, focus.Focus{OperationID: w.opB.String(), FileBrowserPath: "/root/.ssh"})
	res, err := readURI(ctx, s, focusResourceURI)
	if err != nil {
		t.Fatal(err)
	}
	if text := res.Contents[0].Text; strings.Contains(text, ".ssh") || strings.Contains(text, w.opB.String()) {
		t.Fatalf("the resource gave the focus away: %s", text)
	}

	focusIn(t, w, focus.Focus{OperationID: w.opA.String(), FileBrowserPath: "/srv"})
	res, err = readURI(ctx, s, focusResourceURI)
	if err != nil {
		t.Fatal(err)
	}
	if text := res.Contents[0].Text; !strings.Contains(text, `"fileBrowserPath":"/srv"`) {
		t.Fatalf("in scope the focus is whole: %s", text)
	}
}

// A resource read is a read of the operator's data like a tool's, so it is
// recorded and counted against the key's limit. It was neither.
func TestResourceReadsAreAuditedAndLimited(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	s.limits = rateLimits{calls: 2}
	machine := &models.Machine{MachineID: uuid.New(), OperationID: w.opA, Hostname: "dc01"}
	w.machines.byID[machine.MachineID] = machine
	uri := opResourceScheme + w.opA.String() + machineResourceSegment + machine.MachineID.String()

	res, err := readURI(ctx, s, uri)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Contents[0].Text, `"hostname":"dc01"`) {
		t.Fatalf("machine resource: %s", res.Contents[0].Text)
	}
	jobs := w.audited()
	if len(jobs) != 1 || jobs[0].action.Tool != readResourceToolName || jobs[0].action.OperationID == nil ||
		*jobs[0].action.OperationID != w.opA || !strings.Contains(jobs[0].action.Arguments, machine.MachineID.String()) {
		t.Fatalf("audit = %+v", jobs)
	}
	if jobs[0].summary != "read machine dc01" {
		t.Errorf("summary = %q", jobs[0].summary)
	}

	if _, err := readURI(ctx, s, uri); err != nil {
		t.Fatal(err)
	}
	if _, err := readURI(ctx, s, uri); err == nil || !strings.Contains(err.Error(), "rate limit") {
		t.Fatalf("a third read past a limit of two: %v", err)
	}

	// The guide is the tool surface's own documentation, and stays free.
	if _, err := readURI(ctx, s, guideResourceURI); err != nil {
		t.Fatalf("guide: %v", err)
	}
}

// A resource for a record in an operation the key may not read is refused,
// and so is one whose record sits in another operation than its URI names.
func TestResourceReadsAreScoped(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	inB := &models.Machine{MachineID: uuid.New(), OperationID: w.opB, Hostname: "secret"}
	w.machines.byID[inB.MachineID] = inB
	if _, err := readURI(ctx, s, opResourceScheme+w.opB.String()+machineResourceSegment+inB.MachineID.String()); err == nil {
		t.Error("read a machine in an operation outside the key's scope")
	}
	if _, err := readURI(ctx, s, opResourceScheme+w.opA.String()+machineResourceSegment+inB.MachineID.String()); err == nil {
		t.Error("read another operation's machine through the key's own operation")
	}
	doc := &models.WikiDocument{DocumentID: uuid.New(), OperationID: w.opB, Title: "x"}
	w.wiki.byID[doc.DocumentID] = doc
	if _, err := readURI(ctx, s, opResourceScheme+w.opA.String()+wikiResourceSegment+doc.DocumentID.String()); err == nil {
		t.Error("read another operation's page through the key's own operation")
	}
	if _, err := readURI(ctx, s, guideResourceURI+"/nope"); err == nil {
		t.Error("an unknown guide")
	}
	for _, g := range referenceGuides[:1] {
		if res, err := readURI(ctx, s, guideResourceURI+"/"+g.Name); err != nil || res.Contents[0].Text != g.Content {
			t.Errorf("guide %s: %v", g.Name, err)
		}
	}
}

// get_credential named the tasks linking the credential, a colleague's among
// them: the task scope an agent has on the board, bypassed by a link.
func TestGetCredentialWithholdsColleaguesTasks(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	cred := &models.Credential{CredentialID: uuid.New(), OperationID: w.opA, Name: "dc01 admin", Type: models.CredentialTypePlaintext}
	w.creds.byID[cred.CredentialID] = cred
	w.tasks.backlinks = []*models.Task{
		{TaskID: uuid.New(), Name: "Ours", AssigneeIDs: []uuid.UUID{w.owner}},
		{TaskID: uuid.New(), Name: "Nobody's"},
		{TaskID: uuid.New(), Name: "Bob's secret plan", AssigneeIDs: []uuid.UUID{w.colleague}},
	}

	res, err := handleGetCredential(ctx, s, getCredentialArgs{CredentialID: cred.CredentialID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if strings.Contains(got, "Bob's secret plan") {
		t.Errorf("a colleague's task reached the agent: %s", got)
	}
	for _, want := range []string{`"name":"Ours"`, `"name":"Nobody's"`, "1 task(s) linking it are assigned to other operators"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
}

// create_task linked its wiki_ids and credential_ids straight through the
// resolver, which does not authorize the target and whose refusal told an id
// in another operation from one that does not exist. It goes through
// link_task's check now: the resolver is never asked about such an id.
func TestCreateTaskLinksThroughTheKeysCheck(t *testing.T) {
	s, w, ctx := newRecordsWorld(t, nil)
	ours := &models.WikiDocument{DocumentID: uuid.New(), OperationID: w.opA, Title: "Recon"}
	theirs := &models.WikiDocument{DocumentID: uuid.New(), OperationID: w.opB, Title: "Their recon"}
	theirCred := &models.Credential{CredentialID: uuid.New(), OperationID: w.opB, Name: "theirs"}
	w.wiki.byID[ours.DocumentID], w.wiki.byID[theirs.DocumentID] = ours, theirs
	w.creds.byID[theirCred.CredentialID] = theirCred
	w.tasks.foreign = map[string]bool{theirs.DocumentID.String(): true, theirCred.CredentialID.String(): true}

	res, err := handleCreateTask(ctx, s, createTaskArgs{Name: "Sweep", AssignToMe: true,
		WikiIDs:       []string{ours.DocumentID.String(), theirs.DocumentID.String()},
		CredentialIDs: []string{theirCred.CredentialID.String()}})
	if err != nil {
		t.Fatal(err)
	}
	if len(w.tasks.wikiLinked) != 1 || w.tasks.wikiLinked[0] != ours.DocumentID.String() || len(w.tasks.credLinked) != 0 {
		t.Errorf("linked %v %v", w.tasks.wikiLinked, w.tasks.credLinked)
	}
	got := mustJSON(t, res.Payload)
	if strings.Contains(got, "not in the task's operation") {
		t.Errorf("the resolver was asked about another operation's id: %s", got)
	}
	if strings.Count(got, "could not link") != 2 {
		t.Errorf("each link that did not stick is named: %s", got)
	}
	if w.tasks.created.AssigneeIds[0] != w.owner.String() || w.tasks.created.OperationID != w.opA.String() {
		t.Errorf("created %+v", w.tasks.created)
	}
}

// The built-in skill went out with no rate limit and no audit row: a loop
// fetching it rendered a zip per request, unseen.
func TestBuiltinSkillDownloadIsLimitedAndAudited(t *testing.T) {
	gin.SetMode(gin.TestMode)
	owner := uuid.New()
	audit := make(chan auditJob, 8)
	s := &Server{
		server: mcp.NewServer(&mcp.Implementation{Name: serverName, Version: serverVersion}, nil),
		deps:   Deps{Logger: zap.NewNop(), Cache: newMemCache(), Skills: skillsService(newMemSkillRepo())},
		limits: rateLimits{calls: 1},
		audit:  audit,
	}
	key := writeKey(owner)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", owner.String())
		c.Set("username", "alice")
		c.Set(middleware.AgentAuthFlag, true)
		c.Set(middleware.AgentInfoKey, key)
		c.Next()
	})
	r.GET("/mcp/skills/download", s.DownloadSkillHandler())
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/mcp/skills/download?name="+SkillName, nil))
		return w
	}

	if w := get(); w.Code != http.StatusOK || w.Header().Get("Content-Type") != "application/zip" {
		t.Fatalf("first download: %d %s", w.Code, w.Body.String())
	}
	select {
	case job := <-audit:
		if job.action.Tool != downloadSkillToolName || job.action.Write {
			t.Errorf("audit row %+v", job.action)
		}
	default:
		t.Error("the download left no audit row")
	}
	if w := get(); w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "rate limit") {
		t.Fatalf("a second download past a limit of one: %d %s", w.Code, w.Body.String())
	}
}
