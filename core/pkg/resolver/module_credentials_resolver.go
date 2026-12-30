package resolver

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/modulecreds"
)

// ModuleCredentialManager is the narrow per-module RabbitMQ credential surface
// needed by the GraphQL resolver. Satisfied by *modulecreds.Service.
type ModuleCredentialManager interface {
	AuthMode() string
	VHost() string
	List(ctx context.Context, moduleType, search string) ([]models.ModuleCredential, error)
	GetByInstance(ctx context.Context, instance string) (models.ModuleCredential, error)
	Create(ctx context.Context, moduleType, instance string, by models.ModuleActor) (modulecreds.IssuedCredential, error)
	Rotate(ctx context.Context, instance string, disconnect bool, by models.ModuleActor) (modulecreds.IssuedCredential, error)
	Revoke(ctx context.Context, instance string) (bool, error)
	ReconcileAll(ctx context.Context) (modulecreds.ReconcileSummary, error)
}

// WithModuleCredentials attaches the per-module RabbitMQ credential service to
// a Module resolver. Nil disables credential management.
func WithModuleCredentials(r IModuleResolver, creds ModuleCredentialManager) IModuleResolver {
	if mr, ok := r.(*moduleResolver); ok {
		mr.creds = creds
	}
	return r
}

func (r *moduleResolver) ModuleBrokerConfig(_ context.Context) (*model.ModuleBrokerConfig, error) {
	if r.creds == nil {
		return &model.ModuleBrokerConfig{
			AuthMode: model.ModuleBrokerAuthModeTransitional,
			Vhost:    "/",
		}, nil
	}
	mode := model.ModuleBrokerAuthModeTransitional
	if r.creds.AuthMode() == models.ModuleBrokerAuthModeStrict {
		mode = model.ModuleBrokerAuthModeStrict
	}
	return &model.ModuleBrokerConfig{
		AuthMode: mode,
		Vhost:    r.creds.VHost(),
	}, nil
}

func (r *moduleResolver) ModuleCredentials(ctx context.Context, moduleType *string, search *string) ([]*model.ModuleCredential, error) {
	if r.creds == nil {
		return []*model.ModuleCredential{}, nil
	}
	mt, q := "", ""
	if moduleType != nil {
		mt = strings.TrimSpace(*moduleType)
	}
	if search != nil {
		q = strings.TrimSpace(*search)
	}
	rows, err := r.creds.List(ctx, mt, q)
	if err != nil {
		return nil, mapCredentialError(ctx, err)
	}
	out := make([]*model.ModuleCredential, 0, len(rows))
	for i := range rows {
		out = append(out, toModuleCredentialModel(rows[i]))
	}
	return out, nil
}

func (r *moduleResolver) Credential(ctx context.Context, obj *models.Module) (*model.ModuleCredential, error) {
	if r.creds == nil || obj == nil || obj.Instance == "" {
		return nil, nil
	}
	cred, err := r.creds.GetByInstance(ctx, obj.Instance)
	if errors.Is(err, modulecreds.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, mapCredentialError(ctx, err)
	}
	return toModuleCredentialModel(cred), nil
}

func (r *moduleResolver) CreateModuleCredential(ctx context.Context, moduleType string, instance string) (*model.IssuedModuleCredential, error) {
	auth, err := refuseAgent(ctx)
	if err != nil {
		return nil, err
	}
	if r.creds == nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "module credential management is not configured")
	}
	issued, err := r.creds.Create(ctx, moduleType, instance, managementActor(auth))
	if err != nil {
		return nil, mapCredentialError(ctx, err)
	}
	return &model.IssuedModuleCredential{
		Credential: toModuleCredentialModel(issued.Credential),
		Password:   issued.Password,
		Vhost:      issued.VHost,
	}, nil
}

func (r *moduleResolver) RotateModuleCredential(ctx context.Context, instance string, disconnect *bool) (*model.IssuedModuleCredential, error) {
	auth, err := refuseAgent(ctx)
	if err != nil {
		return nil, err
	}
	if r.creds == nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "module credential management is not configured")
	}
	closeConns := true
	if disconnect != nil {
		closeConns = *disconnect
	}
	issued, err := r.creds.Rotate(ctx, instance, closeConns, managementActor(auth))
	if err != nil {
		return nil, mapCredentialError(ctx, err)
	}
	return &model.IssuedModuleCredential{
		Credential: toModuleCredentialModel(issued.Credential),
		Password:   issued.Password,
		Vhost:      issued.VHost,
	}, nil
}

func (r *moduleResolver) RevokeModuleCredential(ctx context.Context, instance string) (bool, error) {
	if _, err := refuseAgent(ctx); err != nil {
		return false, err
	}
	if r.creds == nil {
		return false, moduleGQLError(ctx, errCodeBadUserInput, "module credential management is not configured")
	}
	ok, err := r.creds.Revoke(ctx, instance)
	if err != nil {
		return false, mapCredentialError(ctx, err)
	}
	if !ok {
		return false, moduleGQLError(ctx, errCodeNotFound, "module credential not found")
	}
	return true, nil
}

func (r *moduleResolver) SyncModuleCredentials(ctx context.Context) (*model.ModuleCredentialSyncResult, error) {
	if _, err := refuseAgent(ctx); err != nil {
		return nil, err
	}
	if r.creds == nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "module credential management is not configured")
	}
	res, err := r.creds.ReconcileAll(ctx)
	if err != nil {
		return nil, mapCredentialError(ctx, err)
	}
	return &model.ModuleCredentialSyncResult{
		Total:  res.Total,
		Synced: res.Synced,
		Failed: res.Failed,
	}, nil
}

func mapCredentialError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, modulecreds.ErrInvalidInput):
		return moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	case errors.Is(err, modulecreds.ErrAlreadyExists):
		return moduleGQLError(ctx, errCodeConflict, "a RabbitMQ credential already exists for this instance")
	case errors.Is(err, modulecreds.ErrNotFound):
		return moduleGQLError(ctx, errCodeNotFound, "module credential not found")
	case errors.Is(err, modulecreds.ErrBrokerUnavailable):
		return moduleGQLError(ctx, "BROKER_UNAVAILABLE", "could not reach the RabbitMQ Management API: "+err.Error())
	default:
		return err
	}
}

func toModuleCredentialModel(c models.ModuleCredential) *model.ModuleCredential {
	status := model.ModuleCredentialStatusActive
	if c.Status == models.ModuleCredentialStatusDisabled {
		status = model.ModuleCredentialStatusDisabled
	}
	var createdBy, rotatedBy *model.ModuleActor
	if c.CreatedBy != nil {
		createdBy = toActorModel(*c.CreatedBy)
	}
	if c.RotatedBy != nil {
		rotatedBy = toActorModel(*c.RotatedBy)
	}
	createdAt := c.CreateAt
	if createdAt.IsZero() && c.LastSyncedAt != nil {
		createdAt = *c.LastSyncedAt
	}
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	return &model.ModuleCredential{
		Instance:      c.Instance,
		ModuleType:    c.ModuleType,
		Username:      c.Username,
		Status:        status,
		CreatedBy:     createdBy,
		CreatedAt:     createdAt.UTC().Format(time.RFC3339),
		RotatedAt:     rfc3339Ptr(c.RotatedAt),
		RotatedBy:     rotatedBy,
		LastUsedAt:    rfc3339Ptr(c.LastUsedAt),
		LastSyncedAt:  rfc3339Ptr(c.LastSyncedAt),
		LastSyncError: c.LastSyncError,
	}
}
