package minionsync

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// resolveOps normalizes a minion's reported op numbers (from hello.ops or
// command_update) and maps them to known op-bearing command IDs in the
// session's build schema.
func (s *Service) resolveOps(ctx context.Context, session *models.MinionSession, b *models.Build, raw []uint64) ([]int, []string) {
	seen := make(map[int]bool, len(raw))
	ops := make([]int, 0, len(raw))
	dedup := make([]uint64, 0, len(raw))
	for _, op := range raw {
		if op == 0 || op > protocol.MaxCommandNumber || op > math.MaxInt {
			continue
		}
		n := int(op)
		if seen[n] {
			continue
		}
		seen[n] = true
		ops = append(ops, n)
		dedup = append(dedup, op)
	}
	if b == nil {
		if s.builds != nil && session != nil && session.BuildID != uuid.Nil {
			loaded, err := s.builds.FindByBuildID(ctx, session.BuildID)
			if err == nil {
				b = loaded
			} else if !repository.IsNotFound(err) {
				s.logger.Warn("minion commands: load session build", zap.String("session_id", session.SessionID.String()), zap.Error(err))
			}
		}
		if b == nil && session != nil {
			b = session.AsBuild()
		}
	}
	cmds := []string{}
	if s.delegateSchemas != nil && b != nil {
		sc, err := s.delegateSchemas.SessionSchemaOf(ctx, b)
		if err != nil {
			s.logger.Warn("minion commands: load session schema", zap.String("session_id", session.SessionID.String()), zap.Error(err))
		} else if sc != nil {
			cmds = sc.BuildSchema.CommandsForOps(dedup)
		}
	}
	return ops, cmds
}

// takeCommandUpdate records a minion's command_update item: the active op set
// replaces the session's active command set.
func (s *Service) takeCommandUpdate(ctx context.Context, session *models.MinionSession, raw cbor.RawMessage, i int) ([]cbor.RawMessage, error) {
	var u protocol.CommandUpdateItem
	if err := protocol.UnmarshalCBOR(raw, &u); err != nil {
		return errItem(protocol.ErrItemBadMessage, "the command_update does not read", i)
	}
	if err := u.Validate(); err != nil {
		return errItem(protocol.ErrItemBadMessage, err.Error(), i)
	}
	now := s.now()
	ops, cmds := s.resolveOps(ctx, session, nil, u.Ops)
	if err := s.sessions.SetCommands(ctx, session.SessionID, ops, cmds, now); err != nil {
		return nil, fmt.Errorf("record a command_update: %w", err)
	}
	session.MinionOps, session.MinionCommands, session.CommandsAt = ops, cmds, &now
	s.logger.Info("minion commands updated", zap.String("session_id", session.SessionID.String()),
		zap.Int("ops", len(ops)), zap.Strings("commands", cmds))
	if s.bus != nil {
		s.bus.Publish(eventbus.NewMinionSessionUpdatedEvent(sessionPayload(session)))
	}
	return nil, nil
}

// commandCtlItems adds pending command_ctl items (load/unload) to the outbox,
// independent of get_tasks and max_tasks.
func (s *Service) commandCtlItems(ctx context.Context, session *models.MinionSession, conn *Conn, add func(cbor.RawMessage) bool) (fresh bool, err error) {
	waiting, err := s.tasks.CommandCtlsForDelivery(ctx, session.SessionID, models.MaxMinionTasksPerReply)
	if err != nil {
		return false, fmt.Errorf("command_ctl tasks to deliver: %w", err)
	}
	if len(waiting) == 0 {
		return false, nil
	}
	most := roomFor(planLimit(session), nil)
	var sent []uuid.UUID
	var went []*models.MinionTask
	for i := range waiting {
		t := &waiting[i]
		item, err := commandCtlItem(t)
		if err != nil {
			return false, err
		}
		packed := s.packItem(session, item)
		if len(packed)+itemOverhead > most {
			if err := s.tooLarge(ctx, session, t, len(packed)); err != nil {
				return false, err
			}
			continue
		}
		if why := s.unwritable(session, item); why != "" {
			if err := s.failUnsendable(ctx, session, t, why); err != nil {
				return false, err
			}
			continue
		}
		var undo func()
		if conn != nil {
			var ok bool
			if ok, undo = conn.fly(t.TaskID, s.now(), false); !ok {
				continue
			}
		}
		if !add(packed) {
			if undo != nil {
				undo()
			}
			break
		}
		fresh = fresh || t.State == models.MinionTaskQueued
		sent, went = append(sent, t.TaskID), append(went, t)
	}
	if len(sent) == 0 {
		return fresh, nil
	}
	if err := s.tasks.MarkSent(ctx, sent, s.now()); err != nil {
		return false, fmt.Errorf("mark command_ctl tasks sent: %w", err)
	}
	for _, t := range went {
		s.publishSent(t)
	}
	return fresh, nil
}

func commandCtlItem(t *models.MinionTask) (cbor.RawMessage, error) {
	ctl := t.CommandCtl
	if ctl == nil {
		return nil, fmt.Errorf("task %s has no command_ctl state", t.TaskID)
	}
	ops := make([]uint64, len(ctl.Ops))
	for i, op := range ctl.Ops {
		ops[i] = uint64(op)
	}
	ci := protocol.CommandCtlItem{
		T:      protocol.ItemCommandCtl,
		Task:   t.TaskID[:],
		Action: ctl.Action,
		Ops:    ops,
	}
	if t.Upload != nil {
		ci.File = &protocol.FileOffer{
			Xfer:   t.Upload.Xfer,
			Name:   t.Upload.Name,
			Size:   uint64(t.Upload.Size),
			SHA256: t.Upload.SHA256,
		}
	} else if len(ctl.Payload) > 0 {
		ci.Payload = ctl.Payload
	}
	raw, err := protocol.MarshalCBOR(ci)
	if err != nil {
		return nil, fmt.Errorf("marshal command_ctl item: %w", err)
	}
	return raw, nil
}

func claimArtifactMeta(b *models.Build) models.JSONMap {
	if b == nil || b.Artifact == nil || len(b.Artifact.Metadata) == 0 {
		return nil
	}
	out := make(models.JSONMap, len(b.Artifact.Metadata))
	for k, v := range b.Artifact.Metadata {
		out[k] = v
	}
	return out
}

func cloneBuildValues(b *models.Build) models.JSONMap {
	if b == nil || len(b.Values) == 0 {
		return nil
	}
	out := make(models.JSONMap, len(b.Values))
	for k, v := range b.Values {
		out[k] = v
	}
	return out
}

// opsOf returns the op numbers of the commands the minion holds for a call or
// open to an agentless kind: session.MinionOps when the minion reported ops in
// hello or command_update (empty slice included), else the session's or build's
// initial commands mapped through the build schema. Nil when no schema is
// available to map build command IDs.
func (s *Service) opsOf(ctx context.Context, session *models.MinionSession, b *models.Build) *[]uint64 {
	if session != nil && session.CommandsAt != nil {
		out := make([]uint64, 0, len(session.MinionOps))
		for _, op := range session.MinionOps {
			if op >= 1 && op <= protocol.MaxCommandNumber {
				u := uint64(op)
				if !slices.Contains(out, u) && len(out) < protocol.MaxBuildCommands {
					out = append(out, u)
				}
			}
		}
		return &out
	}
	if b == nil && session != nil {
		b = session.AsBuild()
		if b == nil && s.builds != nil && session.BuildID != uuid.Nil {
			if loaded, err := s.builds.FindByBuildID(ctx, session.BuildID); err == nil {
				b = loaded
			}
		}
	}
	if b == nil || s.delegateSchemas == nil {
		return nil
	}
	sc, err := s.delegateSchemas.SessionSchemaOf(ctx, b)
	if err != nil || sc == nil {
		return nil
	}
	cmds := b.Commands
	if session != nil {
		cmds = session.EffectiveCommands(b)
	}
	out := make([]uint64, 0, len(cmds))
	for _, id := range cmds {
		c, ok := sc.BuildSchema.Command(id)
		if !ok || c.Op < 1 || c.Op > protocol.MaxCommandNumber {
			continue
		}
		u := uint64(c.Op)
		if !slices.Contains(out, u) && len(out) < protocol.MaxBuildCommands {
			out = append(out, u)
		}
	}
	return &out
}

// Keep slices used in package-level helpers when refactored.
var _ = slices.Clone[[]string]
