package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/minionfiles"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.uber.org/zap"
)

// auditRows keeps the agent actions the audit worker writes.
type auditRows struct {
	repository.IAgentActionRepository
	mu   sync.Mutex
	rows []models.AgentAction
}

func (a *auditRows) Insert(_ context.Context, action *models.AgentAction) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.rows = append(a.rows, *action)
	return nil
}

func (a *auditRows) all() []models.AgentAction {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]models.AgentAction(nil), a.rows...)
}

// taskFileWorld is POST /mcp/minion-files as the app mounts it, for one
// agent key whose owner is an operator of one operation.
type taskFileWorld struct {
	router *gin.Engine
	store  *fileStore
	audit  *auditRows
	op     uuid.UUID
	server *Server
}

func newTaskFileWorld(t *testing.T, key *models.AgentKey, role models.OperationRole) *taskFileWorld {
	t.Helper()
	gin.SetMode(gin.TestMode)
	op := models.Operation{OperationID: uuid.New(), Members: []models.OperationMember{{UserID: key.UserID, Role: role}}}
	w := &taskFileWorld{store: &fileStore{}, audit: &auditRows{}, op: op.OperationID}
	w.server = New(Deps{Logger: zap.NewNop(), Cache: newMemCache(), OperationRepo: oneOperation{op: op}, MinionFiles: w.store,
		AgentActionRepo: w.audit})
	t.Cleanup(w.server.Close)
	w.router = gin.New()
	w.router.POST("/mcp/minion-files", func(c *gin.Context) {
		c.Set("userID", key.UserID.String())
		c.Set("username", "alice")
		c.Set("roles", []string{"user"})
		c.Set(middleware.AgentAuthFlag, true)
		c.Set(middleware.AgentInfoKey, key)
		c.Next()
	}, w.server.TaskFileHandler())
	w.router.POST("/anon/minion-files", w.server.TaskFileHandler())
	return w
}

func (w *taskFileWorld) post(t *testing.T, path, operationID, filename string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := uploadBody(operationID, filename, content)
	req := httptest.NewRequest(http.MethodPost, path, body)
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	w.router.ServeHTTP(rec, req)
	return rec
}

func commandKey(role models.OperationRole, commands bool) *models.AgentKey {
	key := testAgentKey(role, true)
	key.AllowCommands = commands
	return key
}

// A binary task file goes up as raw bytes behind commands allowed and an
// operator's role, kept under a safe name, and is audited as
// create_task_file without its bytes.
func TestTaskFileUpload(t *testing.T) {
	w := newTaskFileWorld(t, commandKey(models.OperationRoleOperator, true), models.OperationRoleOperator)
	res := w.post(t, "/mcp/minion-files", w.op.String(), "../../tools/Rubeus.exe", []byte("MZ\x90\x00"))
	if res.Code != http.StatusCreated {
		t.Fatalf("%d %s", res.Code, res.Body.String())
	}
	var got keptTaskFileView
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil || got.ID == "" || got.Size != 4 || got.Note != taskFileNote {
		t.Fatalf("%v %s", err, res.Body.String())
	}
	if len(w.store.kept) != 1 || w.store.kept[0] != "Rubeus.exe:MZ\x90\x00" {
		t.Fatalf("kept %q", w.store.kept)
	}
	w.server.Close()
	rows := w.audit.all()
	if len(rows) != 1 || rows[0].Tool != taskFileToolName || !rows[0].Write || rows[0].Outcome != models.AgentActionOK ||
		rows[0].OperationID == nil || *rows[0].OperationID != w.op || strings.Contains(rows[0].Arguments, "MZ") ||
		!strings.Contains(rows[0].Arguments, `"size_bytes":4`) {
		t.Fatalf("audit %+v", rows)
	}
}

// The same gates as create_task_file: an agent key (not a person's
// session), commands allowed, an operator's role; a malformed form is told
// what is missing. A refusal is audited as one.
func TestTaskFileUploadRefusals(t *testing.T) {
	ok := commandKey(models.OperationRoleOperator, true)
	w := newTaskFileWorld(t, ok, models.OperationRoleOperator)
	if res := w.post(t, "/anon/minion-files", w.op.String(), "a.exe", []byte("x")); res.Code != http.StatusForbidden {
		t.Errorf("no agent key: %d", res.Code)
	}
	if res := w.post(t, "/mcp/minion-files", w.op.String(), "", nil); res.Code != http.StatusBadRequest ||
		!strings.Contains(res.Body.String(), "file is required") {
		t.Errorf("no file: %d %s", res.Code, res.Body.String())
	}
	req := httptest.NewRequest(http.MethodPost, "/mcp/minion-files", bytes.NewBufferString(`{"operationId":"x"}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	w.router.ServeHTTP(res, req)
	if res.Code != http.StatusBadRequest {
		t.Errorf("not multipart: %d", res.Code)
	}
	if res := w.post(t, "/mcp/minion-files", w.op.String(), "...", []byte("x")); res.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(res.Body.String(), "name is required") {
		t.Errorf("no name left: %d %s", res.Code, res.Body.String())
	}
	if res := w.post(t, "/mcp/minion-files", uuid.NewString(), "a.exe", []byte("x")); res.Code < 400 {
		t.Errorf("another operation: %d", res.Code)
	}

	for name, tc := range map[string]struct {
		key  *models.AgentKey
		role models.OperationRole
		want string
	}{
		"no commands":   {commandKey(models.OperationRoleOperator, false), models.OperationRoleOperator, "may not run commands"},
		"viewer key":    {commandKey(models.OperationRoleViewer, true), models.OperationRoleOperator, "forbidden"},
		"viewer member": {commandKey(models.OperationRoleOperator, true), models.OperationRoleViewer, "forbidden"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newTaskFileWorld(t, tc.key, tc.role)
			res := w.post(t, "/mcp/minion-files", w.op.String(), "a.exe", []byte("x"))
			if res.Code != http.StatusUnprocessableEntity || !strings.Contains(res.Body.String(), tc.want) || len(w.store.kept) != 0 {
				t.Fatalf("%d %s, kept %v", res.Code, res.Body.String(), w.store.kept)
			}
			w.server.Close()
			if rows := w.audit.all(); len(rows) != 1 || rows[0].Outcome != models.AgentActionRefused {
				t.Fatalf("audit %+v", rows)
			}
		})
	}
}

// A file past the largest kept is the agent's to fix, not a fault: a
// refusal saying so, as the app's own upload answers 413.
func TestTaskFileUploadTooLarge(t *testing.T) {
	w := newTaskFileWorld(t, commandKey(models.OperationRoleOperator, true), models.OperationRoleOperator)
	w.store.putErr = fmt.Errorf("keep: %w", minionfiles.ErrTooLarge)
	res := w.post(t, "/mcp/minion-files", w.op.String(), "big.bin", []byte("x"))
	if res.Code != http.StatusUnprocessableEntity || !strings.Contains(res.Body.String(), "too large") {
		t.Fatalf("%d %s", res.Code, res.Body.String())
	}
	fw := newFileWorld(t, true)
	fw.store.putErr = minionfiles.ErrTooLarge
	if _, err := handleCreateTaskFile(fw.ctx, fw.s, createTaskFileArgs{OperationID: fw.op.String(), Name: "a.txt", Content: "x"}); err == nil || !isRefusal(err) {
		t.Fatalf("create_task_file: %v", err)
	}
}
