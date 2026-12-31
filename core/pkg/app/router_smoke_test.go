package app

import (
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/environment"
	"go.uber.org/zap"
)

// The router is built from a zero App: the controller and resolver
// constructors only store their dependencies, so nil repositories are enough
// to ask the router what it mounted and which tier each route sits in.
//
// This is the only test covering pkg/app, and it exists to make the wiring
// safe to restructure. Route registration order is load-bearing here —
// gin.RouterGroup.Use affects only routes registered after it, so moving a
// route across a Use call silently changes who can reach it.
func testRouter(t *testing.T) *App {
	t.Helper()
	return &App{
		logger: zap.NewNop(),
		env: &environment.EnvironmentSettings{
			StageStatus:        "production",
			CORSAllowedOrigins: []string{"https://example.test"},
		},
		repos: &Repositories{},
	}
}

func routeTable(t *testing.T) []string {
	t.Helper()
	r := testRouter(t).NewRouter()
	out := make([]string, 0, 64)
	for _, rt := range r.Routes() {
		out = append(out, rt.Method+" "+rt.Path)
	}
	sort.Strings(out)
	return out
}

func machineDAVRoutes() []string {
	methods := []string{
		"OPTIONS", "PROPFIND", "GET", "HEAD",
		"PUT", "POST", "DELETE", "MKCOL", "COPY", "MOVE", "LOCK", "UNLOCK", "PROPPATCH",
	}
	var out []string
	for _, method := range methods {
		out = append(out,
			method+" /api/v1/operations/:id/machines/:machine/dav",
			method+" /api/v1/operations/:id/machines/:machine/dav/*path",
		)
	}
	return out
}

// TestRouteTable pins every mounted route. A route that appears or disappears
// during a refactor shows up here rather than in production.
func TestRouteTable(t *testing.T) {
	want := []string{
		"COPY /api/v1/operations/:id/dav",
		"COPY /api/v1/operations/:id/dav/*path",
		"COPY /api/v1/sessions/:id/dav",
		"COPY /api/v1/sessions/:id/dav/*path",
		"DELETE /api/v1/mcp",
		"DELETE /api/v1/operations/:id/dav",
		"DELETE /api/v1/operations/:id/dav/*path",
		"DELETE /api/v1/sessions/:id/dav",
		"DELETE /api/v1/sessions/:id/dav/*path",
		"GET /api/channel/connection",
		"GET /api/channel/distribution/:strategy/:file",
		"GET /api/channel/link",
		"GET /api/factory/builds/:build/files/:file",
		"GET /api/factory/builds/:build/inputs/:input",
		"GET /api/factory/builds/:build/sidecars/:key",
		"GET /api/factory/link",
		"GET /api/factory/sessions/:session",
		"GET /api/factory/sessions/:session/artifact",
		"GET /api/factory/sessions/:session/build",
		"GET /api/factory/sessions/:session/build-files/:file",
		"GET /api/factory/tasks/:task/artifact",
		"GET /api/factory/tasks/:task/build",
		"GET /api/factory/tasks/:task/build-files/:file",
		"GET /api/factory/tasks/:task/data",
		"GET /api/factory/tasks/:task/files/:file",
		"GET /api/factory/tasks/:task/out",
		"GET /api/factory/tasks/:task/session",
		"GET /api/v1/",
		"GET /api/v1/builds/:id/artifact",
		"GET /api/v1/builds/:id/sidecars/:key",
		"GET /api/v1/exports/credentials.csv",
		"GET /api/v1/exports/hashes.csv",
		"GET /api/v1/graphql/ws",
		"GET /api/v1/login/me",
		"GET /api/v1/mcp",
		"GET /api/v1/mcp/builds/:id/artifact",
		"GET /api/v1/mcp/operation-files/:id",
		"GET /api/v1/mcp/skill",
		"GET /api/v1/mcp/skills/download",
		"GET /api/v1/minion-files/:id",
		"GET /api/v1/minion-streams/:id",
		"GET /api/v1/minion-tasks/:id/data",
		"GET /api/v1/minion-tasks/:id/desktop",
		"GET /api/v1/minion-tasks/:id/media",
		"GET /api/v1/minion-tasks/:id/output",
		"GET /api/v1/minion-tasks/:id/progress.txt",
		"GET /api/v1/minion-tasks/:id/table.csv",
		"GET /api/v1/minion-tasks/:id/table.tsv",
		"GET /api/v1/minion-tasks/:id/terminal",
		"GET /api/v1/operation-files/:id",
		"GET /api/v1/operations/:id/dav",
		"GET /api/v1/operations/:id/dav/*path",
		"GET /api/v1/recordings/:id",
		"GET /api/v1/recordings/:id/audio-map",
		"GET /api/v1/recordings/:id/audio-preview",
		"GET /api/v1/recordings/:id/keys",
		"GET /api/v1/recordings/:id/preview",
		"GET /api/v1/recordings/:id/transcript",
		"GET /api/v1/sessions/:id/dav",
		"GET /api/v1/sessions/:id/dav/*path",
		"GET /api/v1/sessions/:id/file-browser/export.csv",
		"GET /api/v1/sessions/:id/file-browser/export.tsv",
		"GET /api/v1/sessions/:id/file-browser/export.zip",
		"GET /api/v1/skills/:name/download",
		"GET /api/v1/status",
		"GET /api/v1/vpn",
		"GET /api/v1/vpn/client/:platform",
		"GET /api/v1/vpn/install.ps1",
		"GET /api/v1/vpn/install.sh",
		"GET /api/v1/wiki/files/:id",
		"GET /api/v1/wiki/images/:id",
		"GET /api/v1/wiki/transfer/jobs",
		"GET /api/v1/wiki/transfer/jobs/:id",
		"GET /api/v1/wiki/transfer/jobs/:id/download",
		"GET /swagger/*any",
		"HEAD /api/v1/minion-streams/:id",
		"HEAD /api/v1/operations/:id/dav",
		"HEAD /api/v1/operations/:id/dav/*path",
		"HEAD /api/v1/sessions/:id/dav",
		"HEAD /api/v1/sessions/:id/dav/*path",
		"HEAD /api/v1/sessions/:id/file-browser/export.csv",
		"HEAD /api/v1/sessions/:id/file-browser/export.tsv",
		"HEAD /api/v1/sessions/:id/file-browser/export.zip",
		"LOCK /api/v1/operations/:id/dav",
		"LOCK /api/v1/operations/:id/dav/*path",
		"LOCK /api/v1/sessions/:id/dav",
		"LOCK /api/v1/sessions/:id/dav/*path",
		"MKCOL /api/v1/operations/:id/dav",
		"MKCOL /api/v1/operations/:id/dav/*path",
		"MKCOL /api/v1/sessions/:id/dav",
		"MKCOL /api/v1/sessions/:id/dav/*path",
		"MOVE /api/v1/operations/:id/dav",
		"MOVE /api/v1/operations/:id/dav/*path",
		"MOVE /api/v1/sessions/:id/dav",
		"MOVE /api/v1/sessions/:id/dav/*path",
		"OPTIONS /api/v1/mcp",
		"OPTIONS /api/v1/operations/:id/dav",
		"OPTIONS /api/v1/operations/:id/dav/*path",
		"OPTIONS /api/v1/sessions/:id/dav",
		"OPTIONS /api/v1/sessions/:id/dav/*path",
		"POST /api/channel/sync",
		"POST /api/v1/build-files",
		"POST /api/v1/enroll",
		"POST /api/v1/graphql",
		"POST /api/v1/internal/wiki/webhook",
		"POST /api/v1/login",
		"POST /api/v1/login/refresh",
		"POST /api/v1/logout",
		"POST /api/v1/mcp",
		"POST /api/v1/mcp/build-files",
		"POST /api/v1/mcp/minion-files",
		"POST /api/v1/mcp/operation-files",
		"POST /api/v1/mcp/skills/upload",
		"POST /api/v1/mcp/stage",
		"POST /api/v1/mcp/upload",
		"POST /api/v1/minion-files",
		"POST /api/v1/operation-files",
		"POST /api/v1/operations/:id/dav",
		"POST /api/v1/operations/:id/dav/*path",
		"POST /api/v1/sessions/:id/dav",
		"POST /api/v1/sessions/:id/dav/*path",
		"POST /api/v1/skills",
		"POST /api/v1/wiki/collab-ticket",
		"POST /api/v1/wiki/files",
		"POST /api/v1/wiki/images",
		"POST /api/v1/wiki/transfer/exports",
		"POST /api/v1/wiki/transfer/imports",
		"PROPFIND /api/v1/operations/:id/dav",
		"PROPFIND /api/v1/operations/:id/dav/*path",
		"PROPFIND /api/v1/sessions/:id/dav",
		"PROPFIND /api/v1/sessions/:id/dav/*path",
		"PROPPATCH /api/v1/operations/:id/dav",
		"PROPPATCH /api/v1/operations/:id/dav/*path",
		"PROPPATCH /api/v1/sessions/:id/dav",
		"PROPPATCH /api/v1/sessions/:id/dav/*path",
		"PUT /api/factory/builds/:build/artifact",
		"PUT /api/factory/builds/:build/sidecars",
		"PUT /api/factory/tasks/:task/files",
		"PUT /api/factory/tasks/:task/payload",
		"PUT /api/v1/minion-streams/:id",
		"PUT /api/v1/operations/:id/dav",
		"PUT /api/v1/operations/:id/dav/*path",
		"PUT /api/v1/sessions/:id/dav",
		"PUT /api/v1/sessions/:id/dav/*path",
		"UNLOCK /api/v1/operations/:id/dav",
		"UNLOCK /api/v1/operations/:id/dav/*path",
		"UNLOCK /api/v1/sessions/:id/dav",
		"UNLOCK /api/v1/sessions/:id/dav/*path",
	}
	want = append(want, machineDAVRoutes()...)
	sort.Strings(want)
	got := routeTable(t)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("route table changed:\n got:\n%s\n\nwant:\n%s",
			strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestRouteAuthTiers is the one that matters for the wiring's security model.
//
// Each route is probed with an unauthenticated request and its status recorded.
// 401 means a middleware in the v1 chain rejected the caller before any handler
// ran; anything else means the request reached a handler, i.e. the route sits
// above the v1.Use(AuthN) line. Route registration order is what decides that,
// and gin.RouterGroup.Use affects only routes registered after it — so moving a
// route across that line silently changes who can reach it, and changes its
// entry here.
//
// Handlers that do run execute against nil repositories and may panic; Recovery
// turns that into a 500, which is still distinguishable from a 401. The exact
// non-401 codes are incidental — what they pin is "a handler answered".
func TestRouteAuthTiers(t *testing.T) {
	want := map[string]int{
		// Behind AuthN.
		"COPY /api/v1/operations/:id/dav":                   401,
		"COPY /api/v1/operations/:id/dav/*path":             401,
		"COPY /api/v1/sessions/:id/dav":                     401,
		"COPY /api/v1/sessions/:id/dav/*path":               401,
		"DELETE /api/v1/mcp":                                401,
		"DELETE /api/v1/operations/:id/dav":                 401,
		"DELETE /api/v1/operations/:id/dav/*path":           401,
		"DELETE /api/v1/sessions/:id/dav":                   401,
		"DELETE /api/v1/sessions/:id/dav/*path":             401,
		"GET /api/v1/builds/:id/artifact":                   401,
		"GET /api/v1/builds/:id/sidecars/:key":              401,
		"GET /api/v1/graphql/ws":                            401,
		"GET /api/v1/login/me":                              401,
		"GET /api/v1/mcp":                                   401,
		"GET /api/v1/mcp/builds/:id/artifact":               401,
		"GET /api/v1/mcp/operation-files/:id":               401,
		"GET /api/v1/mcp/skill":                             401,
		"GET /api/v1/mcp/skills/download":                   401,
		"GET /api/v1/minion-files/:id":                      401,
		"GET /api/v1/operation-files/:id":                   401,
		"GET /api/v1/operations/:id/dav":                    401,
		"GET /api/v1/operations/:id/dav/*path":              401,
		"GET /api/v1/exports/credentials.csv":               401,
		"GET /api/v1/exports/hashes.csv":                    401,
		"GET /api/v1/recordings/:id":                        401,
		"GET /api/v1/recordings/:id/keys":                   401,
		"GET /api/v1/recordings/:id/audio-map":              401,
		"GET /api/v1/recordings/:id/audio-preview":          401,
		"GET /api/v1/recordings/:id/preview":                401,
		"GET /api/v1/recordings/:id/transcript":             401,
		"GET /api/v1/sessions/:id/dav":                      401,
		"GET /api/v1/sessions/:id/dav/*path":                401,
		"GET /api/v1/sessions/:id/file-browser/export.csv":  401,
		"GET /api/v1/sessions/:id/file-browser/export.tsv":  401,
		"GET /api/v1/sessions/:id/file-browser/export.zip":  401,
		"GET /api/v1/minion-streams/:id":                    401,
		"HEAD /api/v1/minion-streams/:id":                   401,
		"HEAD /api/v1/operations/:id/dav":                   401,
		"HEAD /api/v1/operations/:id/dav/*path":             401,
		"HEAD /api/v1/sessions/:id/dav":                     401,
		"HEAD /api/v1/sessions/:id/dav/*path":               401,
		"HEAD /api/v1/sessions/:id/file-browser/export.csv": 401,
		"HEAD /api/v1/sessions/:id/file-browser/export.tsv": 401,
		"HEAD /api/v1/sessions/:id/file-browser/export.zip": 401,
		"LOCK /api/v1/operations/:id/dav":                   401,
		"LOCK /api/v1/operations/:id/dav/*path":             401,
		"LOCK /api/v1/sessions/:id/dav":                     401,
		"LOCK /api/v1/sessions/:id/dav/*path":               401,
		"MKCOL /api/v1/operations/:id/dav":                  401,
		"MKCOL /api/v1/operations/:id/dav/*path":            401,
		"MKCOL /api/v1/sessions/:id/dav":                    401,
		"MKCOL /api/v1/sessions/:id/dav/*path":              401,
		"MOVE /api/v1/operations/:id/dav":                   401,
		"MOVE /api/v1/operations/:id/dav/*path":             401,
		"MOVE /api/v1/sessions/:id/dav":                     401,
		"MOVE /api/v1/sessions/:id/dav/*path":               401,
		"PUT /api/v1/minion-streams/:id":                    401,
		"PUT /api/v1/operations/:id/dav":                    401,
		"PUT /api/v1/operations/:id/dav/*path":              401,
		"PUT /api/v1/sessions/:id/dav":                      401,
		"PUT /api/v1/sessions/:id/dav/*path":                401,
		"GET /api/v1/minion-tasks/:id/data":                 401,
		"GET /api/v1/minion-tasks/:id/table.csv":            401,
		"GET /api/v1/minion-tasks/:id/table.tsv":            401,
		"GET /api/v1/minion-tasks/:id/progress.txt":         401,
		"GET /api/v1/minion-tasks/:id/output":               401,
		"GET /api/v1/minion-tasks/:id/media":                401,
		"GET /api/v1/minion-tasks/:id/terminal":             401,
		"GET /api/v1/minion-tasks/:id/desktop":              401,
		"GET /api/v1/skills/:name/download":                 401,
		"GET /api/v1/vpn/client/:platform":                  401,
		"GET /api/v1/wiki/files/:id":                        401,
		"GET /api/v1/wiki/images/:id":                       401,
		"GET /api/v1/wiki/transfer/jobs":                    401,
		"GET /api/v1/wiki/transfer/jobs/:id":                401,
		"GET /api/v1/wiki/transfer/jobs/:id/download":       401,
		"OPTIONS /api/v1/mcp":                               401,
		"OPTIONS /api/v1/operations/:id/dav":                401,
		"OPTIONS /api/v1/operations/:id/dav/*path":          401,
		"OPTIONS /api/v1/sessions/:id/dav":                  401,
		"OPTIONS /api/v1/sessions/:id/dav/*path":            401,
		"POST /api/v1/build-files":                          401,
		"POST /api/v1/graphql":                              401,
		"POST /api/v1/logout":                               401,
		"POST /api/v1/mcp":                                  401,
		"POST /api/v1/mcp/build-files":                      401,
		"POST /api/v1/mcp/minion-files":                     401,
		"POST /api/v1/mcp/operation-files":                  401,
		"POST /api/v1/mcp/skills/upload":                    401,
		"POST /api/v1/mcp/stage":                            401,
		"POST /api/v1/mcp/upload":                           401,
		"POST /api/v1/minion-files":                         401,
		"POST /api/v1/operation-files":                      401,
		"POST /api/v1/operations/:id/dav":                   401,
		"POST /api/v1/operations/:id/dav/*path":             401,
		"POST /api/v1/sessions/:id/dav":                     401,
		"POST /api/v1/sessions/:id/dav/*path":               401,
		"POST /api/v1/skills":                               401,
		"POST /api/v1/wiki/collab-ticket":                   401,
		"POST /api/v1/wiki/files":                           401,
		"POST /api/v1/wiki/images":                          401,
		"POST /api/v1/wiki/transfer/exports":                401,
		"POST /api/v1/wiki/transfer/imports":                401,
		"PROPFIND /api/v1/operations/:id/dav":               401,
		"PROPFIND /api/v1/operations/:id/dav/*path":         401,
		"PROPFIND /api/v1/sessions/:id/dav":                 401,
		"PROPFIND /api/v1/sessions/:id/dav/*path":           401,
		"PROPPATCH /api/v1/operations/:id/dav":              401,
		"PROPPATCH /api/v1/operations/:id/dav/*path":        401,
		"PROPPATCH /api/v1/sessions/:id/dav":                401,
		"PROPPATCH /api/v1/sessions/:id/dav/*path":          401,
		"UNLOCK /api/v1/operations/:id/dav":                 401,
		"UNLOCK /api/v1/operations/:id/dav/*path":           401,
		"UNLOCK /api/v1/sessions/:id/dav":                   401,
		"UNLOCK /api/v1/sessions/:id/dav/*path":             401,
		// /login/refresh carries CSRF but not AuthN: the access cookie is
		// expected to be expired by the time it is called. The 401 here comes
		// from the handler finding no refresh cookie, not from the chain.
		"POST /api/v1/login/refresh": 401,

		// Reached a handler — deliberately outside the v1 auth chain because
		// they initiate the session, are HMAC-validated, or are
		// machine-to-machine.
		"GET /api/v1/":       200,
		"GET /swagger/*any":  200,
		"GET /api/v1/status": 500,
		// Its VPN key is its sign-in: a plain GET is no WebSocket.
		"GET /api/v1/vpn": 400,
		// logos-vpn's installers, for anyone: none in a test's core.
		"GET /api/v1/vpn/install.sh":         404,
		"GET /api/v1/vpn/install.ps1":        404,
		"POST /api/v1/enroll":                500,
		"POST /api/v1/login":                 403,
		"POST /api/v1/internal/wiki/webhook": 400,
		"POST /api/channel/sync":             415,
		"GET /api/channel/connection":        400,
		"GET /api/channel/link":              400,
		"GET /api/factory/link":              400,
		// A distributed file, for the channel granted it: the link is the
		// credential, checked by the handler; a path naming no strategy ends
		// there first.
		"GET /api/channel/distribution/:strategy/:file": 404,
		// A factory's build transfers: the link is the credential, checked
		// by the handler (an unsigned one is refused, 403); a path naming no
		// build ends there first.
		"GET /api/factory/builds/:build/files/:file":   404,
		"GET /api/factory/builds/:build/inputs/:input": 404,
		"GET /api/factory/builds/:build/sidecars/:key": 404,
		"PUT /api/factory/builds/:build/artifact":      404,
		"PUT /api/factory/builds/:build/sidecars":      404,
		// A composite task's links, the same: a path naming no task ends
		// there first.
		"GET /api/factory/tasks/:task/data":        404,
		"GET /api/factory/tasks/:task/out":         404,
		"GET /api/factory/tasks/:task/files/:file": 404,
		"PUT /api/factory/tasks/:task/files":       404,
		"PUT /api/factory/tasks/:task/payload":     404,
		// A factory command's task's, the same (its files' are the ones
		// above).
		"GET /api/factory/tasks/:task/artifact":          404,
		"GET /api/factory/tasks/:task/build":             401,
		"GET /api/factory/tasks/:task/build-files/:file": 404,
		"GET /api/factory/tasks/:task/session":           401,
		// Session-scoped factory.hello record endpoints require an lgf_ token.
		"GET /api/factory/sessions/:session":                   401,
		"GET /api/factory/sessions/:session/artifact":          401,
		"GET /api/factory/sessions/:session/build":             401,
		"GET /api/factory/sessions/:session/build-files/:file": 401,
	}
	for _, route := range machineDAVRoutes() {
		want[route] = http.StatusUnauthorized
	}

	r := testRouter(t).NewRouter()
	seen := make(map[string]bool, len(want))

	for _, rt := range r.Routes() {
		key := rt.Method + " " + rt.Path
		seen[key] = true
		wantCode, known := want[key]
		if !known {
			t.Errorf("route %q is not classified — add it to the tier table", key)
			continue
		}

		path := strings.ReplaceAll(rt.Path, ":id", "x")
		path = strings.ReplaceAll(path, ":name", "x")
		path = strings.ReplaceAll(path, "*any", "index.html")
		path = strings.ReplaceAll(path, "*path", "file")

		req := httptest.NewRequest(rt.Method, path, nil)
		w := httptest.NewRecorder()
		func() {
			defer func() { _ = recover() }()
			r.ServeHTTP(w, req)
		}()

		if w.Code != wantCode {
			t.Errorf("route %q: unauthenticated request got %d, want %d%s",
				key, w.Code, wantCode, tierHint(w.Code, wantCode))
		}
	}

	for key := range want {
		if !seen[key] {
			t.Errorf("route %q disappeared from the router", key)
		}
	}
}

func tierHint(got, want int) string {
	switch {
	case want == http.StatusUnauthorized && got != http.StatusUnauthorized:
		return " — this route is no longer behind AuthN"
	case want != http.StatusUnauthorized && got == http.StatusUnauthorized:
		return " — this route moved behind AuthN"
	default:
		return ""
	}
}
