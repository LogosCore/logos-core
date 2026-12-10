package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// The multipart upload is the base64 tool's body behind a form: the same
// authorization, the same refusals, the same result.
func TestUploadHandler_AttachesThroughTheToolsChecks(t *testing.T) {
	w := newWikiWorld(t)
	ingest := &wikiIngest{}
	w.server.deps.Files = ingest
	w.server.audit = make(chan auditJob, 8)
	ours := w.page(w.opA, "Evidence", nil)
	viewerPage := w.page(w.opB, "Read only", nil)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	key := &models.AgentKey{AgentKeyID: uuid.New(), MaxRole: models.OperationRoleOperator, AllowWrites: true}
	r.Use(func(c *gin.Context) {
		c.Set("userID", w.owner.String())
		c.Set("roles", []string{"user"})
		c.Set(middleware.AgentAuthFlag, true)
		c.Set(middleware.AgentInfoKey, key)
		c.Next()
	})
	r.POST("/mcp/upload", w.server.UploadHandler())
	post := func(docID string) *httptest.ResponseRecorder {
		body, ctype := multipartBody(t, map[string]string{"documentId": docID, "place": "none"}, "scan.xml", []byte("<nmaprun/>"))
		req := httptest.NewRequest(http.MethodPost, "/mcp/upload", body)
		req.Header.Set("Content-Type", ctype)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	rec := post(ours.DocumentID.String())
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload = %d %s", rec.Code, rec.Body.String())
	}
	var view attachmentView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if view.Filename != "scan.xml" || view.SizeBytes != 10 || len(ingest.files) != 1 {
		t.Fatalf("view = %+v, ingested %v", view, ingest.files)
	}
	select {
	case job := <-w.server.audit:
		if job.action.Tool != uploadToolName || !job.action.Write {
			t.Fatalf("audited as %+v", job.action)
		}
	default:
		t.Fatal("the upload was not audited")
	}

	if rec := post(viewerPage.DocumentID.String()); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("an upload to a page the key may only read = %d %s", rec.Code, rec.Body.String())
	}
	if len(ingest.files) != 1 {
		t.Fatalf("a refused upload was stored: %v", ingest.files)
	}
}
