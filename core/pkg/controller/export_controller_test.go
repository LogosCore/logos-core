package controller

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"go.uber.org/zap"
)

// pagedCreds serves n credentials, a page of first at a time, after the
// cursor (the index as text); refuse: forbidden.
type pagedCreds struct {
	resolver.ICredentialResolver
	n       int
	refuse  bool
	gotOps  []string
	gotTags []string
}

func (p *pagedCreds) MyCredentials(_ context.Context, ops []string, _ *string, _ []model.CredentialSearchField, _ *models.CredentialType, _ []models.CredentialType, tags []string, _ []models.CredentialValidity, _ *model.CredentialSortField, _ *model.SortDirection, first *int, after *string, _ *int, _ *string) (*model.CredentialConnection, error) {
	if p.refuse {
		return nil, errors.New("forbidden: not a member of this operation")
	}
	p.gotOps, p.gotTags = ops, tags
	from := 0
	if after != nil {
		from, _ = strconv.Atoi(*after)
	}
	conn := &model.CredentialConnection{PageInfo: &pagination.PageInfo{}}
	end := min(from+*first, p.n)
	for i := from; i < end; i++ {
		name := "c" + strconv.Itoa(i)
		if i == 0 {
			name = `admin, "root"`
		}
		conn.Edges = append(conn.Edges, &model.CredentialEdge{Node: &models.Credential{Name: name, Username: "u", Password: "p"}})
	}
	if end < p.n {
		next := strconv.Itoa(end)
		conn.PageInfo.HasNextPage, conn.PageInfo.EndCursor = true, &next
	}
	return conn, nil
}

func TestExportCredentialsCSV(t *testing.T) {
	gin.SetMode(gin.TestMode)
	creds := &pagedCreds{n: 1203}
	ec := NewExportController(creds, nil, zap.NewNop())
	r := gin.New()
	r.GET("/x", ec.Credentials)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x?operationId=a&operationId=b&tag=web&tag=prod", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/csv; charset=utf-8" {
		t.Fatalf("%d %s", w.Code, w.Header().Get("Content-Type"))
	}
	lines := 0
	for _, b := range w.Body.Bytes() {
		if b == '\n' {
			lines++
		}
	}
	if lines != 1204 {
		t.Fatalf("%d lines for 1203 credentials and the header", lines)
	}
	body := w.Body.String()
	if body[:len("name,username,password\r\n")] != "name,username,password\r\n" ||
		body[len("name,username,password\r\n"):][:len(`"admin, ""root""",u,p`)] != `"admin, ""root""",u,p` {
		t.Fatalf("head %q", body[:60])
	}
	if len(creds.gotOps) != 2 || len(creds.gotTags) != 2 {
		t.Fatalf("filters %v %v", creds.gotOps, creds.gotTags)
	}
	refused := NewExportController(&pagedCreds{refuse: true}, nil, zap.NewNop())
	r2 := gin.New()
	r2.GET("/x", refused.Credentials)
	w = httptest.NewRecorder()
	r2.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x?operationId=a", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("refused: %d", w.Code)
	}
}

func TestHashStatusLabel(t *testing.T) {
	if hashStatusLabel(models.HashStatusNotProcessed) != "Not processed" || hashStatusLabel(models.HashStatusCracked) != "Cracked" {
		t.Fatal("labels")
	}
}
