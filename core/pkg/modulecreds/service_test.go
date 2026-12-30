package modulecreds

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/qiniu/qmgo"
	"go.uber.org/zap"
)

// --- fake repo + broker ---

type fakeCredRepo struct {
	mu    sync.Mutex
	creds map[string]models.ModuleCredential // keyed by instance
}

func newFakeCredRepo() *fakeCredRepo {
	return &fakeCredRepo{creds: make(map[string]models.ModuleCredential)}
}

func (r *fakeCredRepo) Create(_ context.Context, cred *models.ModuleCredential) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.creds[cred.Instance]; exists {
		return repository.ErrModuleCredentialExists
	}
	r.creds[cred.Instance] = *cred
	return nil
}

func (r *fakeCredRepo) FindByInstance(_ context.Context, instance string) (models.ModuleCredential, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.creds[instance]
	if !ok {
		return models.ModuleCredential{}, qmgo.ErrNoSuchDocuments
	}
	return c, nil
}

func (r *fakeCredRepo) FindByUsername(_ context.Context, username string) (models.ModuleCredential, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.creds {
		if c.Username == username {
			return c, nil
		}
	}
	return models.ModuleCredential{}, qmgo.ErrNoSuchDocuments
}

func (r *fakeCredRepo) List(_ context.Context, moduleType, search string) ([]models.ModuleCredential, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []models.ModuleCredential
	for _, c := range r.creds {
		if moduleType != "" && c.ModuleType != moduleType {
			continue
		}
		if search != "" && !strings.Contains(c.Instance, search) && !strings.Contains(c.Username, search) {
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func (r *fakeCredRepo) UpdateRotation(_ context.Context, instance, passwordHash string, by *models.ModuleActor, at time.Time) (models.ModuleCredential, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.creds[instance]
	if !ok {
		return models.ModuleCredential{}, qmgo.ErrNoSuchDocuments
	}
	c.PasswordHash = passwordHash
	c.RotatedAt = &at
	c.RotatedBy = by
	r.creds[instance] = c
	return c, nil
}

func (r *fakeCredRepo) UpdateStatus(_ context.Context, instance, status string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.creds[instance]
	if !ok {
		return false, nil
	}
	c.Status = status
	r.creds[instance] = c
	return true, nil
}

func (r *fakeCredRepo) RecordSync(_ context.Context, instance string, at time.Time, syncErr string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.creds[instance]
	if !ok {
		return nil
	}
	c.LastSyncedAt = &at
	c.LastSyncError = syncErr
	r.creds[instance] = c
	return nil
}

func (r *fakeCredRepo) TouchLastUsed(_ context.Context, username string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, c := range r.creds {
		if c.Username == username {
			c.LastUsedAt = &at
			r.creds[k] = c
			return nil
		}
	}
	return nil
}

func (r *fakeCredRepo) Delete(_ context.Context, instance string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.creds[instance]; !ok {
		return false, nil
	}
	delete(r.creds, instance)
	return true, nil
}

type fakeBroker struct {
	mu          sync.Mutex
	users       map[string]string
	perms       map[string]BrokerPermissions
	closedUsers []string
	failPut     error
}

func newFakeBroker() *fakeBroker {
	return &fakeBroker{
		users: make(map[string]string),
		perms: make(map[string]BrokerPermissions),
	}
}

func (b *fakeBroker) PutUser(_ context.Context, username, passwordHash string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failPut != nil {
		return b.failPut
	}
	b.users[username] = passwordHash
	return nil
}

func (b *fakeBroker) DeleteUser(_ context.Context, username string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.users, username)
	delete(b.perms, username)
	return nil
}

func (b *fakeBroker) SetPermissions(_ context.Context, _, username string, perms BrokerPermissions) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.perms[username] = perms
	return nil
}

func (b *fakeBroker) ClearPermissions(_ context.Context, _, username string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.perms, username)
	return nil
}

func (b *fakeBroker) CloseUserConnections(_ context.Context, username, _ string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closedUsers = append(b.closedUsers, username)
	return nil
}

// --- tests ---

func TestRabbitMQPasswordHashFormat(t *testing.T) {
	salt := []byte{0x01, 0x02, 0x03, 0x04}
	got := rabbitMQPasswordHashWithSalt(salt, "s3cr3t")
	raw, err := base64.StdEncoding.DecodeString(got)
	if err != nil {
		t.Fatalf("decode base64: %v", err)
	}
	if len(raw) != 4+sha256.Size {
		t.Fatalf("decoded len = %d, want %d", len(raw), 4+sha256.Size)
	}
	wantSum := sha256.Sum256(append(append([]byte(nil), salt...), "s3cr3t"...))
	if string(raw[:4]) != string(salt) || string(raw[4:]) != string(wantSum[:]) {
		t.Fatalf("hash mismatch")
	}
}

func TestPermissionsFor_StrictVsTransitional(t *testing.T) {
	strict := PermissionsFor("channel", "http.1", true)
	cfgStrict := regexp.MustCompile(strict.Configure)
	writeStrict := regexp.MustCompile(strict.Write)
	readStrict := regexp.MustCompile(strict.Read)

	// Strict configure: own queue ONLY (dot in http.1 must be escaped!).
	if !cfgStrict.MatchString("logos.channel.rpc.http.1") {
		t.Error("strict configure should match own queue")
	}
	if cfgStrict.MatchString("logos.channel.rpc.httpX1") {
		t.Error("strict configure did not escape dot in instance")
	}
	if cfgStrict.MatchString("logos.core.rpc") || cfgStrict.MatchString("logos.channel.rpc") || cfgStrict.MatchString("logos.module.logs") {
		t.Error("strict configure must not match shared exchanges")
	}
	if cfgStrict.MatchString("logos.channel.rpc.http-2") || cfgStrict.MatchString("logos.factory.rpc.bob-1") {
		t.Error("strict configure must not match other queues")
	}

	// Write: core RPC, logs, default exchange, direct reply-to, own queue; NOT other queues or events.
	for _, allowed := range []string{"logos.core.rpc", "logos.module.logs", "amq.default", "amq.rabbitmq.reply-to.xyz", "logos.channel.rpc.http.1"} {
		if !writeStrict.MatchString(allowed) {
			t.Errorf("write should match %q", allowed)
		}
	}
	for _, denied := range []string{"logos.events", "logos.dlx", "logos.channel.rpc.http-2", "logos.factory.rpc.bob-1", "logos.core.logs.123"} {
		if writeStrict.MatchString(denied) {
			t.Errorf("write must not match %q", denied)
		}
	}

	// Read: own queue, own type exchange, direct reply-to; NOT logos.core.rpc or other queues.
	for _, allowed := range []string{"logos.channel.rpc.http.1", "logos.channel.rpc", "amq.rabbitmq.reply-to"} {
		if !readStrict.MatchString(allowed) {
			t.Errorf("read should match %q", allowed)
		}
	}
	for _, denied := range []string{"logos.core.rpc", "logos.factory.rpc", "logos.channel.rpc.http-2", "logos.events", "logos.core.logs.123"} {
		if readStrict.MatchString(denied) {
			t.Errorf("read must not match %q", denied)
		}
	}

	// Transitional configure: also allows shared exchanges so un-rebuilt modules work.
	trans := PermissionsFor("channel", "http.1", false)
	cfgTrans := regexp.MustCompile(trans.Configure)
	for _, allowed := range []string{"logos.channel.rpc.http.1", "logos.core.rpc", "logos.channel.rpc", "logos.module.logs"} {
		if !cfgTrans.MatchString(allowed) {
			t.Errorf("transitional configure should match %q", allowed)
		}
	}
	if cfgTrans.MatchString("logos.channel.rpc.http-2") || cfgTrans.MatchString("logos.factory.rpc") {
		t.Error("transitional configure must not match other modules' queues or other type exchange")
	}
}

func TestServiceLifecycle_CreateRotateBlockUnblockRevoke(t *testing.T) {
	repo := newFakeCredRepo()
	broker := newFakeBroker()
	svc := NewService(repo, nil, broker, Config{
		VHost:          "/",
		CoreBrokerUser: "logos",
		AuthMode:       models.ModuleBrokerAuthModeTransitional,
	}, zap.NewNop())

	actor := models.ModuleActor{Type: "user", ID: "u1", Name: "alice"}

	issued, err := svc.Create(context.Background(), "channel", "http-1", actor)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if issued.Credential.Username != "logos.channel.http-1" {
		t.Fatalf("username = %q", issued.Credential.Username)
	}
	if issued.Password == "" {
		t.Fatal("expected one-time password")
	}
	if _, ok := broker.users["logos.channel.http-1"]; !ok {
		t.Fatal("user not provisioned in broker")
	}
	if _, ok := broker.perms["logos.channel.http-1"]; !ok {
		t.Fatal("permissions not set in broker")
	}

	// Duplicate create fails.
	if _, err := svc.Create(context.Background(), "channel", "http-1", actor); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("duplicate Create = %v, want ErrAlreadyExists", err)
	}

	// Rotate updates password hash and closes connections when requested.
	oldHash := issued.Credential.PasswordHash
	rotated, err := svc.Rotate(context.Background(), "http-1", true, actor)
	if err != nil {
		t.Fatalf("Rotate: %v", err)
	}
	if rotated.Password == "" || rotated.Password == issued.Password {
		t.Fatal("expected fresh password on rotation")
	}
	if rotated.Credential.PasswordHash == oldHash {
		t.Fatal("password hash did not change")
	}
	if len(broker.closedUsers) != 1 || broker.closedUsers[0] != "logos.channel.http-1" {
		t.Fatalf("closedUsers = %v", broker.closedUsers)
	}

	// Block strips broker perms and marks disabled.
	if err := svc.DisableForBlock(context.Background(), "http-1"); err != nil {
		t.Fatalf("DisableForBlock: %v", err)
	}
	if _, ok := broker.perms["logos.channel.http-1"]; ok {
		t.Fatal("permissions should be cleared while blocked")
	}

	// Unblock restores perms and marks active.
	if err := svc.EnableForUnblock(context.Background(), "http-1"); err != nil {
		t.Fatalf("EnableForUnblock: %v", err)
	}
	if _, ok := broker.perms["logos.channel.http-1"]; !ok {
		t.Fatal("permissions should be restored after unblock")
	}

	// Revoke removes user and record.
	ok, err := svc.Revoke(context.Background(), "http-1")
	if err != nil || !ok {
		t.Fatalf("Revoke = %v, %v", ok, err)
	}
	if _, exists := broker.users["logos.channel.http-1"]; exists {
		t.Fatal("user still in broker after revoke")
	}
}

func TestAuthorizeRPC_TransitionalAndStrict(t *testing.T) {
	repo := newFakeCredRepo()
	broker := newFakeBroker()
	actor := models.ModuleActor{Type: "user", ID: "u1", Name: "alice"}

	transSvc := NewService(repo, nil, broker, Config{
		VHost:          "/",
		CoreBrokerUser: "logos",
		AuthMode:       models.ModuleBrokerAuthModeTransitional,
	}, zap.NewNop())
	if _, err := transSvc.Create(context.Background(), "channel", "http-1", actor); err != nil {
		t.Fatal(err)
	}
	if _, err := transSvc.Create(context.Background(), "factory", "bob-1", actor); err != nil {
		t.Fatal(err)
	}

	regPayload, _ := json.Marshal(map[string]any{
		"module_type": "channel",
		"instance":    "http-1",
		"rpc_queue":   "logos.channel.rpc.http-1",
	})
	goodEnv := messaging.Envelope{
		Type:    "module.register",
		Source:  messaging.Source{Service: "channel", Instance: "http-1"},
		Payload: regPayload,
	}

	// Transitional: empty user_id -> unverified; shared core user -> shared; per-module user -> verified.
	if auth, err := transSvc.Authorize(context.Background(), "", goodEnv); err != nil || auth.State != models.ModuleBrokerAuthUnverified {
		t.Fatalf("transitional empty user_id = %+v, %v", auth, err)
	}
	if auth, err := transSvc.Authorize(context.Background(), "logos", goodEnv); err != nil || auth.State != models.ModuleBrokerAuthShared {
		t.Fatalf("transitional shared user = %+v, %v", auth, err)
	}
	if auth, err := transSvc.Authorize(context.Background(), "logos.channel.http-1", goodEnv); err != nil || auth.State != models.ModuleBrokerAuthVerified {
		t.Fatalf("transitional verified user = %+v, %v", auth, err)
	}

	// Spoofing: http-1 credential trying to register as http-2 -> rejected even in transitional mode!
	spoofPayload, _ := json.Marshal(map[string]any{
		"module_type": "channel",
		"instance":    "http-2",
		"rpc_queue":   "logos.channel.rpc.http-2",
	})
	if _, err := transSvc.Authorize(context.Background(), "logos.channel.http-1", messaging.Envelope{
		Type:    "module.register",
		Source:  messaging.Source{Service: "channel", Instance: "http-1"},
		Payload: spoofPayload,
	}); err == nil {
		t.Fatal("expected spoofed register instance to be rejected")
	}

	// Spoofing: channel credential trying to send factory.build.result -> rejected!
	if _, err := transSvc.Authorize(context.Background(), "logos.channel.http-1", messaging.Envelope{
		Type:   "factory.build.result",
		Source: messaging.Source{Service: "channel", Instance: "http-1"},
	}); err == nil {
		t.Fatal("expected channel credential to be rejected on factory.* op")
	}

	// Strict mode: empty user_id and shared user rejected; verified user accepted.
	strictSvc := NewService(repo, nil, broker, Config{
		VHost:          "/",
		CoreBrokerUser: "logos",
		AuthMode:       models.ModuleBrokerAuthModeStrict,
	}, zap.NewNop())

	if _, err := strictSvc.Authorize(context.Background(), "", goodEnv); err == nil {
		t.Fatal("strict mode must reject empty user_id")
	}
	if _, err := strictSvc.Authorize(context.Background(), "logos", goodEnv); err == nil {
		t.Fatal("strict mode must reject shared core user")
	}
	if auth, err := strictSvc.Authorize(context.Background(), "logos.channel.http-1", goodEnv); err != nil || auth.State != models.ModuleBrokerAuthVerified {
		t.Fatalf("strict mode verified user = %+v, %v", auth, err)
	}
}

func TestManagementClientHTTP(t *testing.T) {
	var mu sync.Mutex
	var calls []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "admin" || pass != "secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mu.Lock()
		calls = append(calls, r.Method+" "+r.URL.EscapedPath())
		mu.Unlock()

		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/connections"):
			_ = json.NewEncoder(w).Encode([]rmqConnection{{Name: "127.0.0.1:1234 -> 127.0.0.1:5672", User: "logos.channel.http-1"}})
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer srv.Close()

	client := NewManagementClient(srv.URL, "admin", "secret")
	ctx := context.Background()

	if err := client.PutUser(ctx, "logos.channel.http-1", "hash123"); err != nil {
		t.Fatalf("PutUser: %v", err)
	}
	if err := client.SetPermissions(ctx, "/", "logos.channel.http-1", PermissionsFor("channel", "http-1", true)); err != nil {
		t.Fatalf("SetPermissions: %v", err)
	}
	if err := client.CloseUserConnections(ctx, "logos.channel.http-1", "blocked"); err != nil {
		t.Fatalf("CloseUserConnections: %v", err)
	}
	if err := client.ClearPermissions(ctx, "/", "logos.channel.http-1"); err != nil {
		t.Fatalf("ClearPermissions: %v", err)
	}
	if err := client.DeleteUser(ctx, "logos.channel.http-1"); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}

	want := []string{
		"PUT /api/users/logos.channel.http-1",
		"PUT /api/permissions/%2F/logos.channel.http-1",
		"GET /api/users/logos.channel.http-1/connections",
		"DELETE /api/connections/127.0.0.1:1234%20-%3E%20127.0.0.1:5672",
		"DELETE /api/permissions/%2F/logos.channel.http-1",
		"DELETE /api/users/logos.channel.http-1",
	}
	if len(calls) != len(want) {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Errorf("call[%d] = %q, want %q", i, calls[i], want[i])
		}
	}
}
