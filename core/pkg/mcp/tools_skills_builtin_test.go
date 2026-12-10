package mcp

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/skills"
	"go.uber.org/zap"
)

// The built-ins appear in the listing, because a listing that silently
// leaves something out invites the reader to conclude it does not exist —
// reported from production twice as "can't find builtin logos skill".
func TestBuiltinSkillIsListed(t *testing.T) {
	for _, sk := range builtinSkills {
		view, ok := builtinSkillView(sk, "")
		if !ok {
			t.Fatalf("an unfiltered listing must include %s", sk.Name)
		}
		if view.Name != sk.Name || !view.BuiltIn || view.Description != sk.Description {
			t.Fatalf("got %+v, want %s marked as built in", view, sk.Name)
		}
		// Nobody published it, so nobody owns it and there is no history to show.
		if view.Owner != "" || view.Mine {
			t.Fatalf("built-in should have no owner, got %+v", view)
		}
	}
}

// It still answers a query, so searching for it finds it rather than
// returning the whole registry; a query for minions finds the minions one.
func TestBuiltinSkillMatchesAQuery(t *testing.T) {
	base, _ := findBuiltinSkill(SkillName)
	for _, q := range []string{"logos", "LOGOS", "  logos  "} {
		if _, ok := builtinSkillView(base, q); !ok {
			t.Fatalf("query %q should match the built-in", q)
		}
	}
	if _, ok := builtinSkillView(base, "something-else-entirely"); ok {
		t.Fatal("an unrelated query should not match the built-in")
	}
	minions, _ := findBuiltinSkill("logos-minions")
	if _, ok := builtinSkillView(minions, "tunnels"); !ok {
		t.Fatal("a query for tunnels should find logos-minions")
	}
	if _, ok := builtinSkillView(base, "tunnels"); ok {
		t.Fatal("a query for tunnels should not find the base")
	}
}

// get_skill answers for each without consulting the registry, which holds no
// row for them and would report them missing; a reserved name none of them
// has is not found, not the base under another name.
func TestBuiltinSkillDetailIsFetchable(t *testing.T) {
	for _, sk := range builtinSkills {
		res, err := handleGetSkill(context.Background(), &Server{}, getSkillArgs{Name: strings.ToUpper(sk.Name)})
		if err != nil {
			t.Fatalf("%s: %v", sk.Name, err)
		}
		detail := res.Payload.(skillDetailView)
		if detail.Name != sk.Name || !strings.HasSuffix(detail.DownloadURL, "?name="+sk.Name) {
			t.Fatalf("%s: got %s at %q", sk.Name, detail.Name, detail.DownloadURL)
		}
		// The one thing an agent must not conclude is that it can install
		// this into the session it is running in.
		if !strings.Contains(detail.HowToUse, "cannot be loaded into this session") {
			t.Fatalf("HowToUse should say it cannot self-install: %q", detail.HowToUse)
		}
	}
	if _, err := handleGetSkill(context.Background(), &Server{}, getSkillArgs{Name: "logos-extras"}); err == nil || !isRefusal(err) {
		t.Fatalf("an unknown built-in name: %v", err)
	}
}

func TestBuiltinSkillNameIsRecognisedInAQuery(t *testing.T) {
	tests := []struct {
		query string
		want  bool
	}{
		{"logos", true},
		{"LOGOS", true},
		{"  logos  ", true},
		{"logos-extras", true},
		{"recon", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			got := skills.IsReserved(strings.ToLower(strings.TrimSpace(tt.query)))
			if got != tt.want {
				t.Fatalf("IsReserved(%q) = %v, want %v", tt.query, got, tt.want)
			}
		})
	}
}

// The note has to fire on an unfiltered listing, not only on a search for the
// name. An agent asked to inventory a server's skills passes no query at all,
// enumerates what comes back and reports the built-in as absent — which is how
// this arrived the second time, after a first fix that only covered the search.
func TestBuiltinNoteFiresOnAnUnfilteredListing(t *testing.T) {
	tests := []struct {
		name  string
		query string
		want  bool
	}{
		{"unfiltered listing", "", true},
		{"searching for the name", "logos", true},
		{"searching for something else", "recon", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := strings.ToLower(strings.TrimSpace(tt.query))
			got := q == "" || skills.IsReserved(q)
			if got != tt.want {
				t.Fatalf("note fires = %v for query %q, want %v", got, tt.query, tt.want)
			}
		})
	}
}

// NormalizeName cannot stand in for the check above: it is the guard that
// refuses a reserved name at publish time, so it reports an error rather than
// the name.
func TestNormalizeNameRefusesTheBuiltinName(t *testing.T) {
	if _, err := skills.NormalizeName("logos"); err == nil {
		t.Fatal("expected the reserved name to be refused")
	}
}

// The base's name downloads the whole series, as it downloaded the whole
// skill before the split; another's name, that skill alone. A name none of
// them has is refused.
func TestBuiltinSkillDownloadBySkill(t *testing.T) {
	gin.SetMode(gin.TestMode)
	owner := uuid.New()
	s := New(Deps{Logger: zap.NewNop(), Cache: newMemCache(), Skills: skillsService(newMemSkillRepo())})
	t.Cleanup(s.Close)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("userID", owner.String())
		c.Set(middleware.AgentAuthFlag, true)
		c.Set(middleware.AgentInfoKey, writeKey(owner))
		c.Next()
	})
	r.GET("/mcp/skills/download", s.DownloadSkillHandler())
	dirs := func(name string) (int, []string) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/mcp/skills/download?name="+name, nil))
		if w.Code != http.StatusOK {
			return w.Code, nil
		}
		zr, err := zip.NewReader(bytes.NewReader(w.Body.Bytes()), int64(w.Body.Len()))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		seen := map[string]bool{}
		for _, f := range zr.File {
			seen[strings.SplitN(f.Name, "/", 2)[0]] = true
		}
		var out []string
		for d := range seen {
			out = append(out, d)
		}
		slices.Sort(out)
		return w.Code, out
	}

	if _, got := dirs("logos"); !slices.Equal(got, []string{"logos", "logos-builds", "logos-minions"}) {
		t.Errorf("logos: %v, want the series", got)
	}
	if _, got := dirs("logos-minions"); !slices.Equal(got, []string{"logos-minions"}) {
		t.Errorf("logos-minions: %v, want it alone", got)
	}
	if code, _ := dirs("logos-extras"); code == http.StatusOK {
		t.Error("a built-in name none has was served")
	}
}
