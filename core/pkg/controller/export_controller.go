package controller

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"go.uber.org/zap"
)

// ExportController streams lists as CSV files: what the Credentials and
// Hashes pages' Export gives, for one operation or several, with the
// list's filters. It reads through the same resolvers the lists do (their
// access checks, filters and order), a page of 500 at a time.
type ExportController struct {
	creds  resolver.ICredentialResolver
	hashes resolver.IHashResolver
	logger *zap.Logger
}

func NewExportController(creds resolver.ICredentialResolver, hashes resolver.IHashResolver, logger *zap.Logger) *ExportController {
	return &ExportController{creds: creds, hashes: hashes, logger: logger}
}

const exportPage = 500

// Credentials handles GET /api/v1/exports/credentials.csv: name, username,
// password of each credential the filters keep.
//
//	@Summary		Export credentials as CSV
//	@Description	The credentials of operationId (repeated for several; none: every operation of the caller's), with the list's filters: search, searchField (repeated), type, tag (repeated, all of them), validity (repeated). Columns: name, username, password.
//	@Tags			Exports
//	@Produce		text/csv
//	@Security		BearerAuth
//	@Param			operationId	query	[]string	false	"Operations"	collectionFormat(multi)
//	@Param			search		query	string		false	"Search text"
//	@Router			/exports/credentials.csv [get]
func (ec *ExportController) Credentials(c *gin.Context) {
	ctx := exportContext(c)
	q := c.Request.URL.Query()
	search := optional(q.Get("search"))
	var searchFields []model.CredentialSearchField
	for _, f := range q["searchField"] {
		searchFields = append(searchFields, model.CredentialSearchField(f))
	}
	var typ *models.CredentialType
	if t := q.Get("type"); t != "" {
		ct := models.CredentialType(t)
		typ = &ct
	}
	var validity []models.CredentialValidity
	for _, v := range q["validity"] {
		validity = append(validity, models.CredentialValidity(v))
	}
	ops := q["operationId"]
	first := exportPage
	var rows [][]string
	var after *string
	for {
		conn, err := ec.creds.MyCredentials(ctx, ops, search, searchFields, typ, nil, q["tag"], validity, nil, nil, &first, after, nil, nil)
		if err != nil {
			exportError(c, err)
			return
		}
		for _, e := range conn.Edges {
			rows = append(rows, []string{e.Node.Name, e.Node.Username, e.Node.Password})
		}
		if !conn.PageInfo.HasNextPage || conn.PageInfo.EndCursor == nil {
			break
		}
		after = conn.PageInfo.EndCursor
	}
	writeCSV(c, "credentials", []string{"name", "username", "password"}, rows)
}

// Hashes handles GET /api/v1/exports/hashes.csv: value, status, comment,
// tags of each hash the filters keep.
//
//	@Summary		Export hashes as CSV
//	@Description	The hashes of operationId (repeated for several; none: every operation of the caller's), with the list's filters: search, status (repeated), tag (repeated, all of them), hasCredential. Columns: value, status, comment, tags (space-separated).
//	@Tags			Exports
//	@Produce		text/csv
//	@Security		BearerAuth
//	@Param			operationId	query	[]string	false	"Operations"	collectionFormat(multi)
//	@Router			/exports/hashes.csv [get]
func (ec *ExportController) Hashes(c *gin.Context) {
	ctx := exportContext(c)
	q := c.Request.URL.Query()
	var statuses []models.HashStatus
	for _, s := range q["status"] {
		statuses = append(statuses, models.HashStatus(s))
	}
	var hasCred *bool
	if v := q.Get("hasCredential"); v != "" {
		b := v == "true"
		hasCred = &b
	}
	first := exportPage
	var rows [][]string
	var after *string
	for {
		conn, err := ec.hashes.MyHashes(ctx, q["operationId"], optional(q.Get("search")), statuses, q["tag"], hasCred, &first, after, nil, nil)
		if err != nil {
			exportError(c, err)
			return
		}
		for _, e := range conn.Edges {
			h := e.Node
			rows = append(rows, []string{h.Value, hashStatusLabel(h.Status), h.Comment, strings.Join(h.Tags, " ")})
		}
		if !conn.PageInfo.HasNextPage || conn.PageInfo.EndCursor == nil {
			break
		}
		after = conn.PageInfo.EndCursor
	}
	writeCSV(c, "hashes", []string{"value", "status", "comment", "tags"}, rows)
}

// hashStatusLabel is a status as the Hashes page shows it.
func hashStatusLabel(s models.HashStatus) string {
	switch s {
	case models.HashStatusNotProcessed:
		return "Not processed"
	case models.HashStatusQueued:
		return "Queued"
	case models.HashStatusCracking:
		return "Cracking"
	case models.HashStatusCracked:
		return "Cracked"
	case models.HashStatusFailed:
		return "Failed"
	}
	return string(s)
}

// exportContext is the request's context as a resolver reads it: the
// caller, and no totalCount counted on each page.
func exportContext(c *gin.Context) context.Context {
	roles, _ := c.Get("roles")
	ctx := gqlctx.WithAuthInfo(c.Request.Context(), gqlctx.AuthInfo{
		UserID: c.GetString("userID"), Username: c.GetString("username"), Roles: toStringSlice(roles),
	})
	return resolver.WithoutCounts(ctx)
}

func exportError(c *gin.Context, err error) {
	status := http.StatusBadRequest
	if strings.HasPrefix(strings.ToLower(err.Error()), "forbidden") {
		status = http.StatusForbidden
	}
	c.JSON(status, responses.NewErrorResponse("%s", err.Error()))
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// writeCSV answers a CSV file of header and rows (RFC 4180, CRLF lines),
// named <what>-<date>.csv.
func writeCSV(c *gin.Context, what string, header []string, rows [][]string) {
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s-%s.csv"`, what, time.Now().UTC().Format("2006-01-02")))
	c.Header("Cache-Control", "no-store")
	// The rows, apart from the header line (a cell may hold a newline).
	c.Header("X-Export-Rows", strconv.Itoa(len(rows)))
	c.Status(http.StatusOK)
	w := csv.NewWriter(c.Writer)
	w.UseCRLF = true
	_ = w.Write(header)
	_ = w.WriteAll(rows)
}
