package resolver

import (
	"context"
	"testing"
	"time"

	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/modulecreds"
)

type fakeCredManager struct {
	authMode string
	vhost    string
	creds    map[string]models.ModuleCredential
}

func (f *fakeCredManager) AuthMode() string { return f.authMode }
func (f *fakeCredManager) VHost() string    { return f.vhost }

func (f *fakeCredManager) List(_ context.Context, moduleType, _ string) ([]models.ModuleCredential, error) {
	var out []models.ModuleCredential
	for _, c := range f.creds {
		if moduleType == "" || c.ModuleType == moduleType {
			out = append(out, c)
		}
	}
	return out, nil
}

func (f *fakeCredManager) GetByInstance(_ context.Context, instance string) (models.ModuleCredential, error) {
	c, ok := f.creds[instance]
	if !ok {
		return models.ModuleCredential{}, modulecreds.ErrNotFound
	}
	return c, nil
}

func (f *fakeCredManager) Create(_ context.Context, moduleType, instance string, by models.ModuleActor) (modulecreds.IssuedCredential, error) {
	if _, ok := f.creds[instance]; ok {
		return modulecreds.IssuedCredential{}, modulecreds.ErrAlreadyExists
	}
	now := time.Now().UTC()
	c := models.ModuleCredential{
		Instance:     instance,
		ModuleType:   moduleType,
		Username:     modulecreds.UsernameFor(moduleType, instance),
		Status:       models.ModuleCredentialStatusActive,
		CreatedBy:    &by,
		LastSyncedAt: &now,
	}
	f.creds[instance] = c
	return modulecreds.IssuedCredential{Credential: c, Password: "one-time-password", VHost: f.vhost}, nil
}

func (f *fakeCredManager) Rotate(_ context.Context, instance string, _ bool, by models.ModuleActor) (modulecreds.IssuedCredential, error) {
	c, ok := f.creds[instance]
	if !ok {
		return modulecreds.IssuedCredential{}, modulecreds.ErrNotFound
	}
	now := time.Now().UTC()
	c.RotatedAt = &now
	c.RotatedBy = &by
	f.creds[instance] = c
	return modulecreds.IssuedCredential{Credential: c, Password: "rotated-password", VHost: f.vhost}, nil
}

func (f *fakeCredManager) Revoke(_ context.Context, instance string) (bool, error) {
	if _, ok := f.creds[instance]; !ok {
		return false, nil
	}
	delete(f.creds, instance)
	return true, nil
}

func (f *fakeCredManager) ReconcileAll(_ context.Context) (modulecreds.ReconcileSummary, error) {
	return modulecreds.ReconcileSummary{Total: len(f.creds), Synced: len(f.creds)}, nil
}

func TestModuleCredentialResolvers(t *testing.T) {
	mgr := &fakeCredManager{
		authMode: models.ModuleBrokerAuthModeStrict,
		vhost:    "/logos",
		creds:    map[string]models.ModuleCredential{},
	}
	r := WithModuleCredentials(NewModuleResolver(&fakeModuleRepo{}, &fakeAdmin{}, nil, nil), mgr)
	ctx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{UserID: "u1", Username: "alice"})

	cfg, err := r.ModuleBrokerConfig(ctx)
	if err != nil || cfg.AuthMode != model.ModuleBrokerAuthModeStrict || cfg.Vhost != "/logos" {
		t.Fatalf("ModuleBrokerConfig = %+v, %v", cfg, err)
	}

	issued, err := r.CreateModuleCredential(ctx, "channel", "http-1")
	if err != nil {
		t.Fatalf("CreateModuleCredential: %v", err)
	}
	if issued.Password != "one-time-password" || issued.Credential.Username != "logos.channel.http-1" {
		t.Fatalf("issued = %+v", issued)
	}

	// Agent key must be refused even if it somehow reaches the resolver.
	agentCtx := gqlctx.WithAuthInfo(context.Background(), gqlctx.AuthInfo{
		UserID: "u1",
		Agent:  &gqlctx.AgentInfo{AgentKeyID: "k1"},
	})
	if _, err := r.CreateModuleCredential(agentCtx, "channel", "http-2"); err == nil {
		t.Fatal("expected agent key to be refused")
	}

	cred, err := r.Credential(ctx, &models.Module{Instance: "http-1"})
	if err != nil || cred == nil || cred.Username != "logos.channel.http-1" {
		t.Fatalf("Credential field = %+v, %v", cred, err)
	}

	rotated, err := r.RotateModuleCredential(ctx, "http-1", nil)
	if err != nil || rotated.Password != "rotated-password" {
		t.Fatalf("RotateModuleCredential = %+v, %v", rotated, err)
	}

	synced, err := r.SyncModuleCredentials(ctx)
	if err != nil || synced.Synced != 1 {
		t.Fatalf("SyncModuleCredentials = %+v, %v", synced, err)
	}

	ok, err := r.RevokeModuleCredential(ctx, "http-1")
	if err != nil || !ok {
		t.Fatalf("RevokeModuleCredential = %v, %v", ok, err)
	}
}
