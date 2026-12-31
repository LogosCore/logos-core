package resolver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
)

// refuseIfPublic blocks mutations targeted at the synthetic Public operation.
// Public is read-only at the resolver layer: its name, description, and
// membership are hardcoded and there is no Mongo row to mutate. The
// authorization layer would also refuse admin-level requests against Public
// (see authorization.AuthorizeOperationRole), but this check fires earlier
// and gives a clearer error message.
func refuseIfPublic(id uuid.UUID) error {
	if models.IsPublicOperation(id) {
		return fmt.Errorf("the Public operation is read-only")
	}
	return nil
}

// IOperationResolver defines the business logic methods for the Operation entity.
// These map 1:1 to the GraphQL query, mutation, and field resolvers for Operation.
type IOperationResolver interface {
	// Mutations
	CreateOperation(ctx context.Context, input model.CreateOperationInput) (*models.Operation, error)
	UpdateOperation(ctx context.Context, id string, input model.UpdateOperationInput) (*models.Operation, error)
	DeleteOperation(ctx context.Context, id string) (bool, error)
	AddOperationMember(ctx context.Context, operationID string, userID string, role models.OperationRole) (*models.Operation, error)
	RemoveOperationMember(ctx context.Context, operationID string, userID string) (*models.Operation, error)
	UpdateOperationMemberRole(ctx context.Context, operationID string, userID string, role models.OperationRole) (*models.Operation, error)

	// Queries
	Operation(ctx context.Context, id string) (*models.Operation, error)
	Operations(ctx context.Context, search *string, sortBy *model.OperationSortField, sortDirection *model.SortDirection, first *int, after *string, last *int, before *string, member *bool) (*model.OperationConnection, error)
	MyOperationRole(ctx context.Context, operationID string) (*models.OperationRole, error)

	// Field resolvers for Operation type
	ID(ctx context.Context, obj *models.Operation) (string, error)
	Members(ctx context.Context, obj *models.Operation) ([]*models.OperationMember, error)
	CreatedAt(ctx context.Context, obj *models.Operation) (string, error)
	UpdatedAt(ctx context.Context, obj *models.Operation) (string, error)

	// Field resolver for OperationMember type
	OperationMemberUser(ctx context.Context, obj *models.OperationMember) (*models.User, error)
}

type operationResolver struct {
	operationRepo   repository.IOperationRepository
	userRepo        repository.IUserRepository               // needed for Members field resolver
	wikiDocRepo     repository.IWikiDocumentRepository       // needed for cascade delete
	wikiBackupRepo  repository.IWikiDocumentBackupRepository // needed for cascade delete
	credRepo        repository.ICredentialRepository         // needed for cascade delete
	machineRepo     repository.IMachineRepository            // needed for cascade delete
	endpointRepo    repository.IChannelEndpointRepository    // needed for cascade delete
	targetRepo      repository.IMinionTargetRepository       // needed for cascade delete
	buildCleanup    BuildCleanup                             // needed for cascade delete
	sessionRepo     repository.IMinionSessionRepository      // needed for cascade delete
	markRepo        repository.IMinionSessionMarkRepository  // needed for cascade delete
	portMemory      repository.IOperationalPortMemoryRepository
	folderRepo      repository.IMinionSessionFolderRepository // needed for cascade delete
	minionTaskRepo  repository.IMinionTaskRepository          // needed for cascade delete
	fsEntryRepo     repository.IFsEntryRepository             // needed for cascade delete
	regEntryRepo    repository.IRegEntryRepository            // needed for cascade delete
	feedbackRepo    repository.IMinionFeedbackRepository      // needed for cascade delete
	identityRepo    repository.IMinionIdentityRepository      // needed for cascade delete
	sessionSpanRepo repository.IMinionSessionSpanRepository   // needed for cascade delete
	minionFiles     MinionFileCleanup                         // needed for cascade delete
	recordings      RecordingCleanup                          // needed for cascade delete
	operationFiles  OperationFileCleanup                      // needed for cascade delete
	eventBus        eventbus.IEventBus                        // async event publishing

	// minionTaskEvents are event sequence tasks' events: deleted with them.
	minionTaskEvents repository.IMinionTaskEventRepository
}

// NewOperationResolver creates a new operation resolver with the given dependencies.
func NewOperationResolver(
	operationRepo repository.IOperationRepository,
	userRepo repository.IUserRepository,
	opts ...OperationResolverOption,
) IOperationResolver {
	r := &operationResolver{
		operationRepo: operationRepo,
		userRepo:      userRepo,
		eventBus:      eventbus.NewNopEventBus(),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// OperationResolverOption is a functional option for configuring the operation resolver.
type OperationResolverOption func(*operationResolver)

// WithWikiDocumentRepo adds the WikiDocument repository for cascade delete.
func WithWikiDocumentRepo(repo repository.IWikiDocumentRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.wikiDocRepo = repo
	}
}

// WithWikiDocumentBackupRepo adds the WikiDocumentBackup repository for cascade delete.
func WithWikiDocumentBackupRepo(repo repository.IWikiDocumentBackupRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.wikiBackupRepo = repo
	}
}

// WithCredentialRepo adds the Credential repository for cascade delete.
func WithCredentialRepo(repo repository.ICredentialRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.credRepo = repo
	}
}

// WithMachineRepo adds the Machine repository for cascade delete.
func WithMachineRepo(repo repository.IMachineRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.machineRepo = repo
	}
}

// WithChannelEndpointRepo adds the channel endpoint repository for cascade
// delete.
func WithChannelEndpointRepo(repo repository.IChannelEndpointRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.endpointRepo = repo
	}
}

// WithMinionTargetRepo adds the targets of bind minions for cascade delete.
func WithMinionTargetRepo(repo repository.IMinionTargetRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.targetRepo = repo
	}
}

// BuildCleanup removes what minion builds keep for an operation (builds and
// their artifacts, build files, minions). Satisfied by *builds.Service.
type BuildCleanup interface {
	DeleteOperationData(ctx context.Context, operationID uuid.UUID) error
}

// WithBuildCleanup adds the build data cleanup for cascade delete.
func WithBuildCleanup(c BuildCleanup) OperationResolverOption {
	return func(r *operationResolver) {
		r.buildCleanup = c
	}
}

// WithMinionSessionRepo adds the minion session repository for cascade delete.
func WithMinionSessionRepo(repo repository.IMinionSessionRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.sessionRepo = repo
	}
}

// WithMinionSessionFolderRepo adds the session folder repository for cascade delete.
func WithMinionSessionFolderRepo(repo repository.IMinionSessionFolderRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.folderRepo = repo
	}
}

// WithPortMemory adds what the sessions took operational ports for, for
// cascade delete (the ports' heat stays).
func WithPortMemory(repo repository.IOperationalPortMemoryRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.portMemory = repo
	}
}

// WithMinionSessionMarkRepo adds the session mark repository for cascade delete.
func WithMinionSessionMarkRepo(repo repository.IMinionSessionMarkRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.markRepo = repo
	}
}

// MinionFileCleanup drops an operation's minion files, bytes and all
// (minionfiles.Service).
type MinionFileCleanup interface {
	DeleteByOperation(ctx context.Context, operationID uuid.UUID) error
}

// WithMinionFiles adds the minion files for cascade delete.
func WithMinionFiles(files MinionFileCleanup) OperationResolverOption {
	return func(r *operationResolver) {
		r.minionFiles = files
	}
}

// RecordingCleanup drops an operation's desktop recordings, files and all
// (recordings.Service).
type RecordingCleanup interface {
	DeleteByOperation(ctx context.Context, operationID uuid.UUID) error
}

// WithRecordings adds the desktops' and the terminals' recordings for cascade delete.
func WithRecordings(recs RecordingCleanup) OperationResolverOption {
	return func(r *operationResolver) {
		r.recordings = recs
	}
}

// OperationFileCleanup drops an operation's files, bytes and all
// (operationfiles.Service).
type OperationFileCleanup interface {
	DeleteByOperation(ctx context.Context, operationID uuid.UUID) error
}

// WithOperationFiles adds the files operators keep in an operation for
// cascade delete.
func WithOperationFiles(files OperationFileCleanup) OperationResolverOption {
	return func(r *operationResolver) {
		r.operationFiles = files
	}
}

// WithMinionFeedbackRepo adds minions' feedback for cascade delete.
func WithMinionFeedbackRepo(repo repository.IMinionFeedbackRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.feedbackRepo = repo
	}
}

// WithMinionIdentityRepo adds minions' identity histories for cascade
// delete.
func WithMinionIdentityRepo(repo repository.IMinionIdentityRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.identityRepo = repo
	}
}

// WithFsEntryRepo adds the file browser's snapshots for cascade delete.
func WithFsEntryRepo(repo repository.IFsEntryRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.fsEntryRepo = repo
	}
}

// WithRegEntryRepo adds the registry browser's snapshots for cascade delete.
func WithRegEntryRepo(repo repository.IRegEntryRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.regEntryRepo = repo
	}
}

// WithMinionTaskRepo adds the minion task repository for cascade delete.
func WithMinionTaskRepo(repo repository.IMinionTaskRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.minionTaskRepo = repo
	}
}

// WithMinionTaskEventRepo adds the event sequence tasks' events for
// cascade delete.
func WithMinionTaskEventRepo(repo repository.IMinionTaskEventRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.minionTaskEvents = repo
	}
}

// WithMinionSessionSpanRepo adds the sessions' timeline spans for cascade delete.
func WithMinionSessionSpanRepo(repo repository.IMinionSessionSpanRepository) OperationResolverOption {
	return func(r *operationResolver) {
		r.sessionSpanRepo = repo
	}
}

// WithEventBus adds the event bus for publishing domain events.
func WithEventBus(bus eventbus.IEventBus) OperationResolverOption {
	return func(r *operationResolver) {
		r.eventBus = bus
	}
}

// isAppAdmin returns true if the caller has the app-level "admin" role.
func isAppAdmin(auth gqlctx.AuthInfo) bool {
	return authorization.IsAppAdmin(auth)
}

// CreateOperation creates a new operation.
// The caller is automatically added as an operation admin.
//
// Example:
//
//	mutation {
//	    createOperation(input: { name: "Red Dawn", description: "APT simulation" }) {
//	        id name description members { user { id username } role }
//	    }
//	}
func (r *operationResolver) CreateOperation(ctx context.Context, input model.CreateOperationInput) (*models.Operation, error) {
	auth := gqlctx.AuthFromContext(ctx)
	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	// Reserve the "Public" name (case-insensitive) for the synthetic Public
	// operation. The Mongo unique-name index can't catch this collision
	// because the synthetic op is never stored — guard at the resolver.
	trimmedName := strings.TrimSpace(input.Name)
	if strings.EqualFold(trimmedName, models.PublicOperationName) {
		return nil, fmt.Errorf("the name %q is reserved", models.PublicOperationName)
	}

	description := ""
	if input.Description != nil {
		description = *input.Description
	}

	op := &models.Operation{
		OperationID: uuid.New(),
		Name:        input.Name,
		Description: description,
		Members: []models.OperationMember{
			{UserID: callerUID, Role: models.OperationRoleAdmin},
		},
	}

	if err := r.operationRepo.Create(ctx, op); err != nil {
		return nil, fmt.Errorf("failed to create operation: %w", err)
	}

	r.eventBus.Publish(eventbus.NewOperationCreatedEvent(eventActor(auth), eventbus.OperationEventPayload{
		OperationID: op.OperationID.String(), Name: op.Name,
	}))

	return op, nil
}

// UpdateOperation modifies an existing operation's name or description.
// Requires operation admin role or app-level admin.
func (r *operationResolver) UpdateOperation(ctx context.Context, id string, input model.UpdateOperationInput) (*models.Operation, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := refuseIfPublic(uid); err != nil {
		return nil, err
	}

	op, err := r.operationRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("operation not found: %w", err)
	}

	if err := authorization.AuthorizeOperationRole(ctx, &op, models.OperationRoleAdmin); err != nil {
		return nil, err
	}

	updates := make(map[string]interface{})
	if input.Name != nil {
		updates["name"] = *input.Name
	}
	if input.Description != nil {
		updates["description"] = *input.Description
	}

	if len(updates) == 0 {
		return &op, nil
	}

	if err := r.operationRepo.Update(ctx, &op, updates); err != nil {
		return nil, fmt.Errorf("failed to update operation: %w", err)
	}

	updated, err := r.operationRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updated operation: %w", err)
	}

	auth := gqlctx.AuthFromContext(ctx)
	r.eventBus.Publish(eventbus.NewOperationUpdatedEvent(eventActor(auth), eventbus.OperationEventPayload{
		OperationID: updated.OperationID.String(), Name: updated.Name,
	}))

	return &updated, nil
}

// DeleteOperation removes an operation by ID.
// App-level admin only (enforced by @hasPermission directive).
func (r *operationResolver) DeleteOperation(ctx context.Context, id string) (bool, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return false, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := refuseIfPublic(uid); err != nil {
		return false, err
	}

	op, err := r.operationRepo.FindByID(ctx, uid)
	if err != nil {
		return false, fmt.Errorf("operation not found: %w", err)
	}

	// Cascade delete: remove all credentials (findings) belonging to this operation
	if r.credRepo != nil {
		if err := r.credRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's credentials: %w", err)
		}
	}

	// Cascade delete: remove all machines (findings) belonging to this operation
	if r.machineRepo != nil {
		if err := r.machineRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's machines: %w", err)
		}
	}

	// Cascade delete: remove the operation's channel endpoints
	if r.endpointRepo != nil {
		if err := r.endpointRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's channel endpoints: %w", err)
		}
	}

	// Cascade delete: the targets of its bind minions; their calls stop.
	if r.targetRepo != nil {
		if err := r.targetRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's minion targets: %w", err)
		}
	}

	// Cascade delete: remove the operation's builds, artifacts, build files and
	// minions
	if r.buildCleanup != nil {
		if err := r.buildCleanup.DeleteOperationData(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's builds: %w", err)
		}
	}

	// Cascade: close the operation's minion sessions. Their tombstones stay
	// a while, so their minions are told the session is closed.
	if r.sessionRepo != nil {
		if err := r.sessionRepo.CloseByOperationID(ctx, op.OperationID, models.MinionSessionClosedOperationDeleted, time.Now().UTC()); err != nil {
			return false, fmt.Errorf("failed to close operation's minion sessions: %w", err)
		}
	}

	// Cascade delete: the operators' marks on its sessions
	if r.markRepo != nil {
		if err := r.markRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's session marks: %w", err)
		}
	}

	// Cascade delete: what its sessions took operational ports for
	if r.portMemory != nil {
		if err := r.portMemory.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's operational port uses: %w", err)
		}
	}

	// Cascade delete: its folders of sessions
	if r.folderRepo != nil {
		if err := r.folderRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's session folders: %w", err)
		}
	}
	if r.minionTaskRepo != nil {
		if err := r.minionTaskRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's minion tasks: %w", err)
		}
	}
	if r.minionTaskEvents != nil {
		if err := r.minionTaskEvents.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's minion task events: %w", err)
		}
	}
	if r.minionFiles != nil {
		if err := r.minionFiles.DeleteByOperation(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's minion files: %w", err)
		}
	}
	if r.recordings != nil {
		if err := r.recordings.DeleteByOperation(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's desktop recordings: %w", err)
		}
	}
	if r.operationFiles != nil {
		if err := r.operationFiles.DeleteByOperation(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's files: %w", err)
		}
	}
	if r.fsEntryRepo != nil {
		if err := r.fsEntryRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's file browser snapshots: %w", err)
		}
	}
	if r.regEntryRepo != nil {
		if err := r.regEntryRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's registry browser snapshots: %w", err)
		}
	}
	if r.feedbackRepo != nil {
		if err := r.feedbackRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's minion feedback: %w", err)
		}
	}
	if r.identityRepo != nil {
		if err := r.identityRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's minion identity histories: %w", err)
		}
	}
	if r.sessionSpanRepo != nil {
		if err := r.sessionSpanRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's minion session timeline spans: %w", err)
		}
	}

	// Cascade delete: remove all wiki backups then documents belonging to this operation
	if r.wikiBackupRepo != nil {
		if err := r.wikiBackupRepo.DeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's wiki backups: %w", err)
		}
	}
	if r.wikiDocRepo != nil {
		if err := r.wikiDocRepo.HardDeleteByOperationID(ctx, op.OperationID); err != nil {
			return false, fmt.Errorf("failed to delete operation's wiki documents: %w", err)
		}
	}

	if err := r.operationRepo.Delete(ctx, &op); err != nil {
		return false, fmt.Errorf("failed to delete operation: %w", err)
	}

	auth := gqlctx.AuthFromContext(ctx)
	r.eventBus.Publish(eventbus.NewOperationDeletedEvent(eventActor(auth), eventbus.OperationDeletedPayload{
		OperationID: id,
	}))

	return true, nil
}

// AddOperationMember assigns a user to an operation with the given role.
// Requires operation admin role or app-level admin.
func (r *operationResolver) AddOperationMember(ctx context.Context, operationID string, userID string, role models.OperationRole) (*models.Operation, error) {
	if !role.IsValid() {
		return nil, fmt.Errorf("invalid role: %s", role)
	}

	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := refuseIfPublic(opUID); err != nil {
		return nil, err
	}

	userUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// Verify operation exists and check authorization
	op, err := r.operationRepo.FindByID(ctx, opUID)
	if err != nil {
		return nil, fmt.Errorf("operation not found: %w", err)
	}

	if err := authorization.AuthorizeOperationRole(ctx, &op, models.OperationRoleAdmin); err != nil {
		return nil, err
	}

	// Verify user exists
	if _, err := r.userRepo.FindByID(ctx, userUID); err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Check if user is already a member
	for _, m := range op.Members {
		if m.UserID == userUID {
			return nil, fmt.Errorf("user is already a member of this operation")
		}
	}

	if err := r.operationRepo.AddMember(ctx, opUID, userUID, role); err != nil {
		return nil, fmt.Errorf("failed to add member: %w", err)
	}

	updated, err := r.operationRepo.FindByID(ctx, opUID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updated operation: %w", err)
	}

	auth := gqlctx.AuthFromContext(ctx)
	r.eventBus.Publish(eventbus.NewOperationMemberAddedEvent(eventActor(auth), eventbus.OperationMemberPayload{
		OperationID: operationID, MemberID: userID,
	}))

	return &updated, nil
}

// RemoveOperationMember removes a user from an operation.
// Requires operation admin role or app-level admin.
// Cannot remove the last admin from an operation.
func (r *operationResolver) RemoveOperationMember(ctx context.Context, operationID string, userID string) (*models.Operation, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := refuseIfPublic(opUID); err != nil {
		return nil, err
	}

	userUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	op, err := r.operationRepo.FindByID(ctx, opUID)
	if err != nil {
		return nil, fmt.Errorf("operation not found: %w", err)
	}

	if err := authorization.AuthorizeOperationRole(ctx, &op, models.OperationRoleAdmin); err != nil {
		return nil, err
	}

	// Atomically remove the member, refusing if it would leave zero admins.
	if err := r.operationRepo.RemoveMemberSafe(ctx, opUID, userUID); err != nil {
		if errors.Is(err, repository.ErrLastAdmin) {
			return nil, fmt.Errorf("cannot remove the last admin from an operation")
		}
		return nil, fmt.Errorf("failed to remove member: %w", err)
	}

	updated, err := r.operationRepo.FindByID(ctx, opUID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updated operation: %w", err)
	}

	auth := gqlctx.AuthFromContext(ctx)
	r.eventBus.Publish(eventbus.NewOperationMemberRemovedEvent(eventActor(auth), eventbus.OperationMemberPayload{
		OperationID: operationID, MemberID: userID,
	}))

	return &updated, nil
}

// UpdateOperationMemberRole changes a member's role in an operation.
// Requires operation admin role or app-level admin.
// Cannot demote the last admin.
func (r *operationResolver) UpdateOperationMemberRole(ctx context.Context, operationID string, userID string, role models.OperationRole) (*models.Operation, error) {
	if !role.IsValid() {
		return nil, fmt.Errorf("invalid role: %s", role)
	}

	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := refuseIfPublic(opUID); err != nil {
		return nil, err
	}

	userUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	op, err := r.operationRepo.FindByID(ctx, opUID)
	if err != nil {
		return nil, fmt.Errorf("operation not found: %w", err)
	}

	if err := authorization.AuthorizeOperationRole(ctx, &op, models.OperationRoleAdmin); err != nil {
		return nil, err
	}

	// Atomically update the role, refusing if it would leave zero admins.
	if err := r.operationRepo.UpdateMemberRoleSafe(ctx, opUID, userUID, role); err != nil {
		if errors.Is(err, repository.ErrLastAdmin) {
			return nil, fmt.Errorf("cannot demote the last admin in an operation")
		}
		return nil, fmt.Errorf("failed to update member role: %w", err)
	}

	updated, err := r.operationRepo.FindByID(ctx, opUID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updated operation: %w", err)
	}

	auth := gqlctx.AuthFromContext(ctx)
	r.eventBus.Publish(eventbus.NewOperationMemberUpdatedEvent(eventActor(auth), eventbus.OperationMemberPayload{
		OperationID: operationID, MemberID: userID,
	}))

	return &updated, nil
}

// Operation returns a single operation by its ID.
// Non-admin users can only view operations they are a member of.
func (r *operationResolver) Operation(ctx context.Context, id string) (*models.Operation, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	op, err := r.operationRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("operation not found: %w", err)
	}

	if err := authorization.AuthorizeOperationRole(ctx, &op, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	return &op, nil
}

// Operations returns a cursor-paginated list of operations with optional search.
//
// Example:
//
//	query {
//	    operations(search: "red", first: 10) {
//	        edges { node { id name description } cursor }
//	        pageInfo { hasNextPage endCursor }
//	        totalCount
//	    }
//	}
func (r *operationResolver) Operations(ctx context.Context, search *string, sortBy *model.OperationSortField, sortDirection *model.SortDirection, first *int, after *string, last *int, before *string, member *bool) (*model.OperationConnection, error) {
	auth := gqlctx.AuthFromContext(ctx)
	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}

	sortSpec, err := mapOperationSort(sortBy, sortDirection)
	if err != nil {
		return nil, err
	}

	s := ""
	if search != nil {
		s = *search
	}

	// App admins see all operations; regular users only see operations they
	// belong to, and so does an admin who asks for those alone (member).
	var memberID *uuid.UUID
	if !isAppAdmin(auth) || (member != nil && *member) {
		uid, err := uuid.Parse(auth.UserID)
		if err != nil {
			return nil, fmt.Errorf("invalid caller ID")
		}
		memberID = &uid
	}

	total, err := countIfSelected(ctx, func() (int64, error) { return r.operationRepo.Count(ctx, s, memberID) })
	if err != nil {
		return nil, fmt.Errorf("failed to count operations: %w", err)
	}

	ops, err := r.operationRepo.FindWithCursor(ctx, s, sortSpec, args.Cursor, args.Limit+1, args.Forward, memberID)
	if err != nil {
		return nil, fmt.Errorf("failed to list operations: %w", err)
	}

	edges, pageInfo := pagination.BuildEdges(ops, args,
		func(o *models.Operation) string { return sortSpec.Cursor(o) },
		func(o *models.Operation, cursor string) *model.OperationEdge {
			return &model.OperationEdge{Node: o, Cursor: cursor}
		})

	return &model.OperationConnection{
		Edges:      edges,
		PageInfo:   &pageInfo,
		TotalCount: int(total),
	}, nil
}

// MyOperationRole returns the caller's role in a specific operation,
// or nil if the caller is not a member.
//
// Public operation: any authenticated caller is treated as an operator —
// mirrors the implicit-membership rule in authorization.AuthorizeOperationRole
// so the frontend can render edit affordances for the Public wiki tab
// without doing role math itself.
func (r *operationResolver) MyOperationRole(ctx context.Context, operationID string) (*models.OperationRole, error) {
	uid, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	auth := gqlctx.AuthFromContext(ctx)
	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		// Not a lookup failure: an unparseable subject means there is no
		// authenticated caller, so there is no role to report. Returning an
		// error here would leak that the operation exists.
		return nil, nil //nolint:nilerr // no caller == no role, not a failure
	}

	if models.IsPublicOperation(uid) {
		role := models.OperationRoleOperator
		return &role, nil
	}

	op, err := r.operationRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("operation not found: %w", err)
	}

	for _, m := range op.Members {
		if m.UserID == callerUID {
			role := m.Role
			return &role, nil
		}
	}

	return nil, nil
}

// ID converts the Operation's UUID to a GraphQL ID string.
func (r *operationResolver) ID(ctx context.Context, obj *models.Operation) (string, error) {
	return obj.OperationID.String(), nil
}

// Members returns the operation's member list as pointers for GraphQL resolution.
// Each OperationMember's User field is resolved separately by OperationMemberUser.
func (r *operationResolver) Members(ctx context.Context, obj *models.Operation) ([]*models.OperationMember, error) {
	if len(obj.Members) == 0 {
		return []*models.OperationMember{}, nil
	}

	ptrs := make([]*models.OperationMember, len(obj.Members))
	for i := range obj.Members {
		ptrs[i] = &obj.Members[i]
	}
	return ptrs, nil
}

// CreatedAt converts the qmgo DefaultField timestamp to an ISO 8601 string.
func (r *operationResolver) CreatedAt(ctx context.Context, obj *models.Operation) (string, error) {
	return obj.CreateAt.Format(time.RFC3339), nil
}

// UpdatedAt converts the qmgo DefaultField timestamp to an ISO 8601 string.
func (r *operationResolver) UpdatedAt(ctx context.Context, obj *models.Operation) (string, error) {
	return obj.UpdateAt.Format(time.RFC3339), nil
}

// OperationMemberUser resolves the User field on an OperationMember.
// Fetches the full User object from the database by the member's UserID.
func (r *operationResolver) OperationMemberUser(ctx context.Context, obj *models.OperationMember) (*models.User, error) {
	user, err := gqlctx.LoadUser(ctx, r.userRepo, obj.UserID)
	if err != nil {
		return nil, fmt.Errorf("member user not found: %w", err)
	}
	return &user, nil
}

// mapOperationSort converts the GraphQL sort args to the repository's sort
// spec. Nil args fall back to the default (createAt descending) — gqlgen fills
// the schema defaults, so nils only appear when a client sends explicit nulls.
func mapOperationSort(sortBy *model.OperationSortField, sortDirection *model.SortDirection) (repository.OperationSort, error) {
	sort := repository.DefaultOperationSort()

	if sortBy != nil {
		switch *sortBy {
		case model.OperationSortFieldName:
			sort.Field = repository.OperationSortFieldName
		case model.OperationSortFieldCreatedAt:
			sort.Field = repository.OperationSortFieldCreatedAt
		default:
			return repository.OperationSort{}, fmt.Errorf("invalid operation sort field: %s", *sortBy)
		}
	}

	if sortDirection != nil {
		switch *sortDirection {
		case model.SortDirectionAsc:
			sort.Ascending = true
		case model.SortDirectionDesc:
			sort.Ascending = false
		default:
			return repository.OperationSort{}, fmt.Errorf("invalid sort direction: %s", *sortDirection)
		}
	}

	return sort, nil
}
