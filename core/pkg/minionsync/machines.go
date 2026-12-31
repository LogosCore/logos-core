package minionsync

import (
	"context"

	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"go.uber.org/zap"
)

// MachineEnsurer registers an operation's Machine row when a minion session
// opens, claims, or sends a rehello. Satisfied by repository.IMachineRepository.
type MachineEnsurer interface {
	EnsureFromSession(ctx context.Context, s models.MinionSession) (*models.Machine, bool, error)
}

// WithMachines attaches automatic Findings -> Machines registration to session
// hello/claim/rehello events.
func (s *Service) WithMachines(machines MachineEnsurer) *Service {
	s.machines = machines
	return s
}

func (s *Service) ensureMachine(ctx context.Context, sess *models.MinionSession) {
	if s.machines == nil || sess == nil {
		return
	}
	m, created, err := s.machines.EnsureFromSession(ctx, *sess)
	if err != nil {
		s.logger.Warn("ensure machine from session failed",
			zap.String("session_id", sess.SessionID.String()),
			zap.String("operation_id", sess.OperationID.String()),
			zap.Error(err),
		)
		return
	}
	if created && m != nil && s.bus != nil {
		s.bus.Publish(eventbus.NewMachineCreatedEvent(
			eventbus.SystemActor(),
			eventbus.MachineEventPayload{
				MachineID:   m.MachineID.String(),
				OperationID: m.OperationID.String(),
			},
		))
	}
}
