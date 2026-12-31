package resolver

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/authorization"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/logger"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"go.uber.org/zap"
)

// IMachineResolver defines the business logic methods for the Machine entity.
type IMachineResolver interface {
	// Mutations
	CreateMachine(ctx context.Context, operationID string, input model.CreateMachineInput) (*models.Machine, error)
	UpdateMachine(ctx context.Context, id string, input model.UpdateMachineInput) (*models.Machine, error)
	EnrichSessionMachine(ctx context.Context, sessionID string, input model.EnrichSessionMachineInput) (*models.Machine, error)
	DeleteMachine(ctx context.Context, id string) (bool, error)

	// Queries
	Machine(ctx context.Context, id string) (*models.Machine, error)
	SessionMachine(ctx context.Context, sessionID string) (*models.Machine, error)
	MachineSessions(ctx context.Context, machineID string) ([]*model.FsMachineSession, error)
	Machines(ctx context.Context, operationID string, search *string, sortBy *model.MachineSortField, sortDirection *model.SortDirection, first *int, after *string, last *int, before *string) (*model.MachineConnection, error)

	// Field resolvers for Machine type
	ID(ctx context.Context, obj *models.Machine) (string, error)
	OperationIDField(ctx context.Context, obj *models.Machine) (string, error)
	Operation(ctx context.Context, obj *models.Machine) (*models.Operation, error)
	MachineKeyField(ctx context.Context, obj *models.Machine) (*string, error)
	CreatedBy(ctx context.Context, obj *models.Machine) (*models.User, error)
	CreatedAt(ctx context.Context, obj *models.Machine) (string, error)
	UpdatedAt(ctx context.Context, obj *models.Machine) (string, error)
}

type machineResolver struct {
	machineRepo   repository.IMachineRepository
	sessionRepo   repository.IMinionSessionRepository
	operationRepo repository.IOperationRepository
	userRepo      repository.IUserRepository
	wikiDocRes    IWikiDocumentResolver
	eventBus      eventbus.IEventBus
}

// NewMachineResolver creates a new machine resolver with the given dependencies.
func NewMachineResolver(
	machineRepo repository.IMachineRepository,
	sessionRepo repository.IMinionSessionRepository,
	operationRepo repository.IOperationRepository,
	userRepo repository.IUserRepository,
	wikiDocRes IWikiDocumentResolver,
	bus eventbus.IEventBus,
) IMachineResolver {
	if bus == nil {
		bus = eventbus.NewNopEventBus()
	}
	return &machineResolver{
		machineRepo:   machineRepo,
		sessionRepo:   sessionRepo,
		operationRepo: operationRepo,
		userRepo:      userRepo,
		wikiDocRes:    wikiDocRes,
		eventBus:      bus,
	}
}

func (r *machineResolver) authorizeForOperation(ctx context.Context, operationID uuid.UUID, minRole models.OperationRole) error {
	op, err := gqlctx.LoadOperation(ctx, r.operationRepo, operationID)
	if err != nil {
		return fmt.Errorf("operation not found: %w", err)
	}
	return authorization.AuthorizeOperationRole(ctx, &op, minRole)
}

// CreateMachine creates a new manual/recon machine in an operation.
func (r *machineResolver) CreateMachine(ctx context.Context, operationID string, input model.CreateMachineInput) (*models.Machine, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	hostname := strings.TrimSpace(input.Hostname)
	if hostname == "" {
		return nil, fmt.Errorf("hostname is required")
	}

	interfaces, err := normalizeInterfaces(input.Interfaces)
	if err != nil {
		return nil, err
	}
	routes, err := normalizeRoutes(input.Routes)
	if err != nil {
		return nil, err
	}
	logins, err := normalizeLogins(input.Logins)
	if err != nil {
		return nil, err
	}

	auth := gqlctx.AuthFromContext(ctx)
	callerUID, err := uuid.Parse(auth.UserID)
	if err != nil {
		return nil, fmt.Errorf("invalid caller ID: %w", err)
	}

	machine := &models.Machine{
		MachineID:   uuid.New(),
		OperationID: opUID,
		Hostname:    hostname,
		Interfaces:  interfaces,
		Routes:      routes,
		Logins:      logins,
		Description: strings.TrimSpace(strDeref(input.Description)),
		OS:          strings.ToLower(strings.TrimSpace(strDeref(input.Os))),
		Emoji:       strings.TrimSpace(strDeref(input.Emoji)),
		Icon:        strings.TrimSpace(strDeref(input.Icon)),
		Color:       strings.TrimSpace(strDeref(input.Color)),
		CreatedByID: callerUID,
	}

	if err := r.machineRepo.Create(ctx, machine); err != nil {
		return nil, fmt.Errorf("failed to create machine: %w", err)
	}

	r.eventBus.Publish(eventbus.NewMachineCreatedEvent(
		eventActor(auth),
		eventbus.MachineEventPayload{
			MachineID:   machine.MachineID.String(),
			OperationID: machine.OperationID.String(),
		},
	))

	return machine, nil
}

// UpdateMachine applies a partial update to an existing machine.
func (r *machineResolver) UpdateMachine(ctx context.Context, id string, input model.UpdateMachineInput) (*models.Machine, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid machine ID: %w", err)
	}

	machine, err := r.machineRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("machine not found: %w", err)
	}
	if ctx, err = expectRev(ctx, input.ExpectedRev, machine.Rev); err != nil {
		return nil, err
	}

	if err := r.authorizeForOperation(ctx, machine.OperationID, models.OperationRoleOperator); err != nil {
		return nil, err
	}

	updates := make(map[string]interface{})
	if input.Hostname != nil {
		hostname := strings.TrimSpace(*input.Hostname)
		if hostname == "" {
			return nil, fmt.Errorf("hostname cannot be empty")
		}
		updates["hostname"] = hostname
	}
	if input.Interfaces != nil {
		interfaces, err := normalizeInterfaces(input.Interfaces)
		if err != nil {
			return nil, err
		}
		updates["interfaces"] = interfaces
	}
	if input.Routes != nil {
		routes, err := normalizeRoutes(input.Routes)
		if err != nil {
			return nil, err
		}
		updates["routes"] = routes
	}
	if input.Logins != nil {
		logins, err := normalizeLogins(input.Logins)
		if err != nil {
			return nil, err
		}
		updates["logins"] = logins
	}
	if input.Description != nil {
		updates["description"] = strings.TrimSpace(*input.Description)
	}
	if input.Os != nil {
		updates["os"] = strings.ToLower(strings.TrimSpace(*input.Os))
	}
	if input.Emoji != nil {
		updates["emoji"] = strings.TrimSpace(*input.Emoji)
	}
	if input.Icon != nil {
		updates["icon"] = strings.TrimSpace(*input.Icon)
	}
	if input.Color != nil {
		updates["color"] = strings.TrimSpace(*input.Color)
	}

	if len(updates) == 0 {
		return &machine, nil
	}

	if err := r.machineRepo.Update(ctx, &machine, updates); err != nil {
		return nil, fmt.Errorf("failed to update machine: %w", err)
	}

	updated, err := r.machineRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch updated machine: %w", err)
	}

	auth := gqlctx.AuthFromContext(ctx)
	r.eventBus.Publish(eventbus.NewMachineUpdatedEvent(
		eventActor(auth),
		eventbus.MachineEventPayload{
			MachineID:   updated.MachineID.String(),
			OperationID: updated.OperationID.String(),
		},
	))

	return &updated, nil
}

// DeleteMachine removes a machine by ID.
func (r *machineResolver) DeleteMachine(ctx context.Context, id string) (bool, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return false, fmt.Errorf("invalid machine ID: %w", err)
	}

	machine, err := r.machineRepo.FindByID(ctx, uid)
	if err != nil {
		return false, fmt.Errorf("machine not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, machine.OperationID, models.OperationRoleOperator); err != nil {
		return false, err
	}

	if err := r.machineRepo.Delete(ctx, &machine); err != nil {
		return false, fmt.Errorf("failed to delete machine: %w", err)
	}

	if r.wikiDocRes != nil {
		if err := r.wikiDocRes.CleanupMachineReferences(ctx, machine.OperationID, machine.MachineID); err != nil {
			logger.From(ctx).Warn("cleanup of machine backlinks failed",
				zap.String("machine_id", machine.MachineID.String()),
				zap.Error(err),
			)
		}
	}

	auth := gqlctx.AuthFromContext(ctx)
	r.eventBus.Publish(eventbus.NewMachineDeletedEvent(
		eventActor(auth),
		eventbus.MachineEventPayload{
			MachineID:   machine.MachineID.String(),
			OperationID: machine.OperationID.String(),
		},
	))

	return true, nil
}

// Machine returns a single machine by ID.
func (r *machineResolver) Machine(ctx context.Context, id string) (*models.Machine, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid machine ID: %w", err)
	}

	machine, err := r.machineRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("machine not found: %w", err)
	}

	if err := r.authorizeForOperation(ctx, machine.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	return &machine, nil
}

// SessionMachine resolves the Findings Machine linked to a minion session.
// Returns nil when the session does not exist yet (e.g. a reserved session).
// If the machine record was deleted by an operator, an operator-role caller
// re-ensures it on demand so "Open machine" never dead-ends.
func (r *machineResolver) SessionMachine(ctx context.Context, sessionID string) (*models.Machine, error) {
	sid, err := uuid.Parse(sessionID)
	if err != nil {
		return nil, fmt.Errorf("invalid session ID: %w", err)
	}
	if r.sessionRepo == nil {
		return nil, nil
	}
	s, err := r.sessionRepo.FindBySessionID(ctx, sid)
	if repository.IsNotFound(err) {
		return nil, nil //nolint:nilerr // reserved session has not checked in yet
	}
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}
	if err := r.authorizeForOperation(ctx, s.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}
	key := models.FsMachineKey(*s)
	m, err := r.machineRepo.FindByOperationAndKey(ctx, s.OperationID, key)
	if err != nil {
		return nil, fmt.Errorf("failed to find session machine: %w", err)
	}
	if m != nil {
		return m, nil
	}
	if err := r.authorizeForOperation(ctx, s.OperationID, models.OperationRoleOperator); err != nil {
		return nil, nil //nolint:nilerr // viewers cannot re-create a deleted machine record
	}
	ensured, created, err := r.machineRepo.EnsureFromSession(ctx, *s)
	if err != nil {
		return nil, fmt.Errorf("failed to ensure session machine: %w", err)
	}
	if created {
		auth := gqlctx.AuthFromContext(ctx)
		r.eventBus.Publish(eventbus.NewMachineCreatedEvent(
			eventActor(auth),
			eventbus.MachineEventPayload{
				MachineID:   ensured.MachineID.String(),
				OperationID: ensured.OperationID.String(),
			},
		))
	}
	return ensured, nil
}

// MachineSessions returns the minion sessions linked to a Machine (empty for
// manual recon entries).
func (r *machineResolver) MachineSessions(ctx context.Context, machineID string) ([]*model.FsMachineSession, error) {
	uid, err := uuid.Parse(machineID)
	if err != nil {
		return nil, fmt.Errorf("invalid machine ID: %w", err)
	}
	machine, err := r.machineRepo.FindByID(ctx, uid)
	if err != nil {
		return nil, fmt.Errorf("machine not found: %w", err)
	}
	if err := r.authorizeForOperation(ctx, machine.OperationID, models.OperationRoleViewer); err != nil {
		return nil, err
	}
	if machine.MachineKey == "" || r.sessionRepo == nil {
		return []*model.FsMachineSession{}, nil
	}
	now := time.Now().UTC()
	if strings.HasPrefix(machine.MachineKey, "session:") {
		sid, err := uuid.Parse(strings.TrimPrefix(machine.MachineKey, "session:"))
		if err != nil {
			return []*model.FsMachineSession{}, nil //nolint:nilerr // non-UUID session key has no linked session
		}
		s, err := r.sessionRepo.FindBySessionID(ctx, sid)
		if err != nil || s == nil || s.OperationID != machine.OperationID || s.CloseReason == models.MinionSessionClosedOperationDeleted {
			return []*model.FsMachineSession{}, nil //nolint:nilerr // missing or deleted-op session yields empty list
		}
		return []*model.FsMachineSession{toFsMachineSession(s, now)}, nil
	}
	sessions, err := r.sessionRepo.ByMachine(ctx, machine.OperationID, machine.MachineKey)
	if err != nil {
		return nil, fmt.Errorf("failed to list machine sessions: %w", err)
	}
	out := make([]*model.FsMachineSession, 0, len(sessions))
	for i := range sessions {
		if sessions[i].CloseReason == models.MinionSessionClosedOperationDeleted {
			continue
		}
		out = append(out, toFsMachineSession(&sessions[i], now))
	}
	return out, nil
}

// Machines returns a cursor-paginated list of machines for an operation.
func (r *machineResolver) Machines(ctx context.Context, operationID string, search *string, sortBy *model.MachineSortField, sortDirection *model.SortDirection, first *int, after *string, last *int, before *string) (*model.MachineConnection, error) {
	opUID, err := uuid.Parse(operationID)
	if err != nil {
		return nil, fmt.Errorf("invalid operation ID: %w", err)
	}

	if err := r.authorizeForOperation(ctx, opUID, models.OperationRoleViewer); err != nil {
		return nil, err
	}

	args, err := pagination.ParseArgs(first, after, last, before)
	if err != nil {
		return nil, fmt.Errorf("invalid pagination args: %w", err)
	}

	sortSpec, err := mapMachineSort(sortBy, sortDirection)
	if err != nil {
		return nil, err
	}

	filter := repository.MachineFilter{UpdatedSince: updatedSince(ctx)}
	if search != nil {
		filter.Search = strings.TrimSpace(*search)
	}

	total, err := countIfSelected(ctx, func() (int64, error) { return r.machineRepo.CountByOperationID(ctx, opUID, filter) })
	if err != nil {
		return nil, fmt.Errorf("failed to count machines: %w", err)
	}

	machines, err := r.machineRepo.FindByOperationIDWithCursor(ctx, opUID, filter, sortSpec, args.Cursor, args.Limit+1, args.Forward)
	if err != nil {
		return nil, fmt.Errorf("failed to list machines: %w", err)
	}

	creators := make([]uuid.UUID, 0, len(machines))
	for i := range machines {
		if machines[i].CreatedByID != uuid.Nil {
			creators = append(creators, machines[i].CreatedByID)
		}
	}
	if len(creators) > 0 {
		if err := gqlctx.PreloadUsers(ctx, r.userRepo, creators); err != nil {
			logger.From(ctx).Warn("preload machine users", zap.Error(err))
		}
	}

	edges, pageInfo := pagination.BuildEdges(machines, args,
		func(m *models.Machine) string { return sortSpec.Cursor(m) },
		func(m *models.Machine, cursor string) *model.MachineEdge {
			return &model.MachineEdge{Node: m, Cursor: cursor}
		})

	return &model.MachineConnection{
		Edges:      edges,
		PageInfo:   &pageInfo,
		TotalCount: int(total),
	}, nil
}

func (r *machineResolver) ID(ctx context.Context, obj *models.Machine) (string, error) {
	return obj.MachineID.String(), nil
}

func (r *machineResolver) OperationIDField(ctx context.Context, obj *models.Machine) (string, error) {
	return obj.OperationID.String(), nil
}

func (r *machineResolver) Operation(ctx context.Context, obj *models.Machine) (*models.Operation, error) {
	op, err := gqlctx.LoadOperation(ctx, r.operationRepo, obj.OperationID)
	if err != nil {
		return nil, fmt.Errorf("failed to load operation: %w", err)
	}
	return &op, nil
}

func (r *machineResolver) MachineKeyField(ctx context.Context, obj *models.Machine) (*string, error) {
	if obj.MachineKey == "" {
		return nil, nil
	}
	k := obj.MachineKey
	return &k, nil
}

func (r *machineResolver) CreatedBy(ctx context.Context, obj *models.Machine) (*models.User, error) {
	if obj.CreatedByID == uuid.Nil {
		return nil, nil
	}
	return loadNullableUser(ctx, r.userRepo, obj.CreatedByID, "machine creator")
}

func (r *machineResolver) CreatedAt(ctx context.Context, obj *models.Machine) (string, error) {
	return obj.CreateAt.Format(time.RFC3339), nil
}

func (r *machineResolver) UpdatedAt(ctx context.Context, obj *models.Machine) (string, error) {
	return obj.UpdateAt.Format(time.RFC3339), nil
}

func mapMachineSort(sortBy *model.MachineSortField, sortDirection *model.SortDirection) (repository.MachineSort, error) {
	sort := repository.DefaultMachineSort()

	if sortBy != nil {
		switch *sortBy {
		case model.MachineSortFieldHostname:
			sort.Field = repository.MachineSortFieldHostname
		case model.MachineSortFieldOs:
			sort.Field = repository.MachineSortFieldOS
		case model.MachineSortFieldCreatedAt:
			sort.Field = repository.MachineSortFieldCreatedAt
		default:
			return repository.MachineSort{}, fmt.Errorf("invalid machine sort field: %s", *sortBy)
		}
	}

	if sortDirection != nil {
		switch *sortDirection {
		case model.SortDirectionAsc:
			sort.Ascending = true
		case model.SortDirectionDesc:
			sort.Ascending = false
		default:
			return repository.MachineSort{}, fmt.Errorf("invalid sort direction: %s", *sortDirection)
		}
	}

	return sort, nil
}

func normalizeInterfaces(in []*model.NetworkInterfaceInput) ([]models.Interface, error) {
	if len(in) == 0 {
		return []models.Interface{}, nil
	}
	out := make([]models.Interface, 0, len(in))
	for _, iface := range in {
		if iface == nil {
			continue
		}
		name := strings.TrimSpace(iface.Name)
		mac := strings.TrimSpace(strDeref(iface.Mac))
		addresses := make([]string, 0, len(iface.Addresses))
		for _, a := range iface.Addresses {
			addr := strings.TrimSpace(a)
			if addr == "" {
				continue
			}
			if _, _, err := net.ParseCIDR(addr); err != nil {
				return nil, fmt.Errorf("invalid interface address %q (expected CIDR, e.g. 10.0.5.12/24)", addr)
			}
			addresses = append(addresses, addr)
		}
		if name == "" && mac == "" && len(addresses) == 0 {
			continue
		}
		out = append(out, models.Interface{Name: name, MAC: mac, Addresses: addresses})
	}
	return out, nil
}

func normalizeRoutes(in []*model.RouteInput) ([]models.Route, error) {
	if len(in) == 0 {
		return []models.Route{}, nil
	}
	out := make([]models.Route, 0, len(in))
	for _, rt := range in {
		if rt == nil {
			continue
		}
		destination := strings.TrimSpace(rt.Destination)
		gateway := strings.TrimSpace(strDeref(rt.Gateway))
		iface := strings.TrimSpace(strDeref(rt.Interface))
		if destination == "" && gateway == "" && iface == "" {
			continue
		}
		if destination == "" {
			return nil, fmt.Errorf("route destination is required")
		}
		if _, _, err := net.ParseCIDR(destination); err != nil {
			return nil, fmt.Errorf("invalid route destination %q (expected CIDR, e.g. 0.0.0.0/0)", destination)
		}
		if gateway != "" && net.ParseIP(gateway) == nil {
			return nil, fmt.Errorf("invalid route gateway %q (expected an IP address)", gateway)
		}
		out = append(out, models.Route{Destination: destination, Gateway: gateway, Interface: iface})
	}
	return out, nil
}

func normalizeLogins(in []*model.LoginInput) ([]models.Login, error) {
	if len(in) == 0 {
		return []models.Login{}, nil
	}
	out := make([]models.Login, 0, len(in))
	for _, l := range in {
		if l == nil {
			continue
		}
		user := strings.TrimSpace(l.User)
		if user == "" {
			continue
		}
		count := 1
		if l.Count != nil && *l.Count > 0 {
			count = *l.Count
		}
		out = append(out, models.Login{
			User:     user,
			From:     strings.TrimSpace(strDeref(l.From)),
			TTY:      strings.TrimSpace(strDeref(l.Tty)),
			LastSeen: strings.TrimSpace(strDeref(l.LastSeen)),
			Count:    count,
		})
	}
	return out, nil
}
