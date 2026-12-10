package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/resolver"
	"go.uber.org/zap"
)

// credWorld is a server whose credential, hash, task and wiki resolvers are
// fakes, in one operation the caller's agent may act in as operator.
type credWorld struct {
	resolver.ICredentialResolver
	cred       models.Credential
	made       []model.CreateCredentialInput
	since      *time.Time
	usageErr   error
	tagsCalled string
}

func (w *credWorld) Credential(context.Context, string) (*models.Credential, error) {
	return &w.cred, nil
}

func (w *credWorld) CreateCredential(_ context.Context, _ string, in model.CreateCredentialInput) (*models.Credential, error) {
	if in.Name == "boom" {
		return nil, errors.New("failed to insert: socket closed")
	}
	w.made = append(w.made, in)
	return &models.Credential{CredentialID: uuid.New(), Name: in.Name}, nil
}

func (w *credWorld) Usage(context.Context, *models.Credential) (*model.CredentialUsage, error) {
	if w.usageErr != nil {
		return nil, w.usageErr
	}
	return &model.CredentialUsage{Builds: 2, Tasks: 5,
		Targets: []*model.CredentialTargetUse{{ID: "t1", Name: "10.0.0.7", ModuleName: "ssh", Kind: "bind-call",
			Login: &model.CredentialLogin{Accepted: true, At: "2026-12-09T10:00:00Z"}}}}, nil
}

func (w *credWorld) CredentialTags(_ context.Context, op string) ([]string, error) {
	w.tagsCalled = op
	return []string{"dc01", "domain-admin"}, nil
}

func (w *credWorld) Credentials(ctx context.Context, _ string, _ *string, _ []model.CredentialSearchField, _ *models.CredentialType,
	_ []models.CredentialType, _ []string, _ []models.CredentialValidity, _ *model.CredentialSortField, _ *model.SortDirection,
	_ *int, _ *string, _ *int, _ *string) (*model.CredentialConnection, error) {
	w.since = resolver.UpdatedSince(ctx)
	return &model.CredentialConnection{Edges: []*model.CredentialEdge{}}, nil
}

type fakeSourceHashes struct{ resolver.IHashResolver }

func (fakeSourceHashes) SourceHashesForCredential(context.Context, *models.Credential) ([]*models.Hash, error) {
	return []*models.Hash{{HashID: uuid.New(), Value: "aad3b435b51404eeaad3b435b51404ee", Status: models.HashStatusCracked}}, nil
}

type fakeLinkingTasks struct{ resolver.ITaskResolver }

func (fakeLinkingTasks) TaskBacklinksForCredential(context.Context, *models.Credential) ([]*models.Task, error) {
	return []*models.Task{{TaskID: uuid.New(), Name: "Try it on the DC", Stage: models.TaskStageTodo}}, nil
}

type fakeLinkingPages struct{ resolver.IWikiDocumentResolver }

func (fakeLinkingPages) CredentialBacklinks(context.Context, *models.Credential) ([]*models.WikiDocument, error) {
	return []*models.WikiDocument{{DocumentID: uuid.New(), Title: "Domain notes"}}, nil
}

type oneOperation struct {
	repository.IOperationRepository
	op models.Operation
}

func (o oneOperation) FindByID(_ context.Context, id uuid.UUID) (models.Operation, error) {
	if id != o.op.OperationID {
		return models.Operation{}, errors.New("not found")
	}
	return o.op, nil
}

type namedUsers struct{ repository.IUserRepository }

func (namedUsers) FindByID(_ context.Context, id uuid.UUID) (models.User, error) {
	return models.User{UserID: id, Username: "alice"}, nil
}

// FindByIDs is the one read get_credential makes for its comments' authors.
func (namedUsers) FindByIDs(_ context.Context, ids []uuid.UUID) ([]models.User, error) {
	out := make([]models.User, 0, len(ids))
	for _, id := range ids {
		out = append(out, models.User{UserID: id, Username: "alice"})
	}
	return out, nil
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func newCredWorld(t *testing.T) (*Server, *credWorld, context.Context) {
	t.Helper()
	owner, opID := uuid.New(), uuid.New()
	w := &credWorld{cred: models.Credential{CredentialID: uuid.New(), OperationID: opID, Name: "dc01 admin",
		Type: models.CredentialTypePlaintext, Comments: []models.CredentialComment{{AuthorID: owner, Text: "works on dc01"}}}}
	op := models.Operation{OperationID: opID, Members: []models.OperationMember{{UserID: owner, Role: models.OperationRoleOperator}}}
	s := &Server{deps: Deps{Credentials: w, Hashes: fakeSourceHashes{}, Tasks: fakeLinkingTasks{}, WikiDocs: fakeLinkingPages{},
		OperationRepo: oneOperation{op: op}, UserRepo: namedUsers{}, Logger: zap.NewNop()}}
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: owner.String(),
		Agent: &gqlctx.AgentInfo{MaxRole: models.OperationRoleOperator, AllowWrites: true}})
	return s, w, ctx
}

// get_credential says where the credential is used (a target's last login
// with it), the hash it was cracked from, the tasks and pages linking it,
// and who wrote each comment; one part that cannot be read is said, the
// rest returned.
func TestGetCredentialUsageAndLinks(t *testing.T) {
	s, w, ctx := newCredWorld(t)
	res, err := handleGetCredential(ctx, s, getCredentialArgs{CredentialID: w.cred.CredentialID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	for _, want := range []string{`"usage":{"targets":[{"id":"t1","name":"10.0.0.7","module":"ssh","kind":"bind-call","login":{"accepted":true,"at":"2026-12-09T10:00:00Z"}}],"builds":2,"tasks":5}`,
		`"crackedFrom":[{`, `"tasks":[{"id":"`, `"name":"Try it on the DC","stage":"TODO"}]`, `"wikiPages":[{"id":"`, `"name":"Domain notes"}]`,
		`"author":"alice"`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	w.usageErr = errors.New("down")
	res, err = handleGetCredential(ctx, s, getCredentialArgs{CredentialID: w.cred.CredentialID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSON(t, res.Payload); !strings.Contains(got, `"notes":["where it is used could not be read"]`) || !strings.Contains(got, `"wikiPages"`) {
		t.Errorf("a part that failed: %s", got)
	}
}

// create_credentials records each credential as create_credential would,
// past the ones refused, each reported by its index.
func TestCreateCredentials(t *testing.T) {
	s, w, ctx := newCredWorld(t)
	res, err := handleCreateCredentials(ctx, s, createCredentialsArgs{Credentials: []CredentialFields{
		{Name: "a", Type: "PLAINTEXT", Username: "alice", Password: "p"},
		{Name: "b", Type: "NOT_A_TYPE"},
		{Name: "boom", Type: "PLAINTEXT"},
		{Name: "c", Type: "hash", Hash: "aad3b435b51404ee", Algorithm: "NTLM", Tags: []string{"dc01"}},
	}, OperationID: w.cred.OperationID.String()})
	if err != nil {
		t.Fatal(err)
	}
	got := mustJSON(t, res.Payload)
	if len(w.made) != 2 || w.made[1].Type != models.CredentialTypeHash || len(w.made[1].Tags) != 1 {
		t.Fatalf("made %+v", w.made)
	}
	for _, want := range []string{`"index":0`, `"index":3`, `{"index":1,"error":`, `{"index":2,"error":"it could not be saved"}`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if _, err := handleCreateCredentials(ctx, s, createCredentialsArgs{Credentials: make([]CredentialFields, maxBulkCredentials+1)}); err == nil {
		t.Error("more than the most taken")
	}
	if _, err := handleCreateCredentials(ctx, s, createCredentialsArgs{}); err == nil {
		t.Error("none taken")
	}
}

func TestListCredentialTags(t *testing.T) {
	s, w, ctx := newCredWorld(t)
	res, err := handleListCredentialTags(ctx, s, listCredentialTagsArgs{OperationID: w.cred.OperationID.String()})
	if err != nil || mustJSON(t, res.Payload) != `{"tags":["dc01","domain-admin"]}` || w.tagsCalled != w.cred.OperationID.String() {
		t.Fatalf("%v %v", res.Payload, err)
	}
}

// find_credentials with updated_since asks the list for what changed since;
// a time that does not read is refused.
func TestFindCredentialsUpdatedSince(t *testing.T) {
	s, w, ctx := newCredWorld(t)
	if _, err := handleFindCredentials(ctx, s, findCredentialsArgs{OperationID: w.cred.OperationID.String(), UpdatedSince: "2026-12-09T17:30:00+03:00"}); err != nil {
		t.Fatal(err)
	}
	if w.since == nil || !w.since.Equal(time.Date(2026, 12, 9, 14, 30, 0, 0, time.UTC)) {
		t.Fatalf("since %v", w.since)
	}
	if _, err := handleFindCredentials(ctx, s, findCredentialsArgs{OperationID: w.cred.OperationID.String(), UpdatedSince: "yesterday"}); err == nil || !isRefusal(err) {
		t.Fatalf("a time that does not read: %v", err)
	}
}
