package resolver

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/graphql/model"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

func loadCommand(options []protocol.EnumOption) protocol.BuildCommand {
	param := protocol.FieldSpec{
		Key:         "commands",
		Type:        protocol.FieldStringList,
		Label:       "Commands",
		Required:    true,
		Description: "One or more commands to load onto this session's minion.",
	}
	if len(options) > 0 {
		param.Type = protocol.FieldEnumList
		param.Options = options
	}
	return protocol.BuildCommand{
		ID:    protocol.CommandLoad,
		Label: "Load commands onto the minion",
		Description: "Loads one or more commands onto this session's running minion. " +
			"Composite commands automatically include any missing commands they use.",
		Params: []protocol.FieldSpec{param},
	}
}

func unloadCommand(options []protocol.EnumOption) protocol.BuildCommand {
	param := protocol.FieldSpec{
		Key:         "commands",
		Type:        protocol.FieldStringList,
		Label:       "Commands",
		Required:    true,
		Description: "One or more loaded commands to unload from this session's minion.",
	}
	if len(options) > 0 {
		param.Type = protocol.FieldEnumList
		param.Options = options
	}
	return protocol.BuildCommand{
		ID:    protocol.CommandUnload,
		Label: "Unload commands from the minion",
		Description: "Unloads one or more commands from this session's running minion. " +
			"Refused while a requested command (or a composite command using it) has unfinished tasks.",
		Params: []protocol.FieldSpec{param},
	}
}

func commandCanLoadNow(sc protocol.BuildSchema, tgt protocol.BuildTarget, active []string, c protocol.BuildCommand) bool {
	if c.Legacy || models.IsCoreCommand(c.ID) {
		return false
	}
	if c.Composite && !c.HasOp() {
		missing := 0
		for _, u := range c.Uses {
			if slices.Contains(active, u) {
				continue
			}
			missing++
			uc, ok := sc.Command(u)
			if !ok || !sc.CommandDynamicCommands(tgt, uc).Add {
				return false
			}
		}
		return missing > 0
	}
	if slices.Contains(active, c.ID) || !sc.CommandDynamicCommands(tgt, c).Add {
		return false
	}
	for _, u := range c.Uses {
		if slices.Contains(active, u) {
			continue
		}
		uc, ok := sc.Command(u)
		if !ok || !sc.CommandDynamicCommands(tgt, uc).Add {
			return false
		}
	}
	return true
}

func dynamicConsoleCommands(sc protocol.BuildSchema, b *models.Build, s *models.MinionSession, active, has []string) []protocol.BuildCommand {
	if s == nil || b == nil || !s.CommandLoader {
		return nil
	}
	tgt, ok := sc.Target(b.Target)
	if !ok || tgt.IsBundle() {
		return nil
	}
	canAdd, canRemove := sc.TargetSupportsCommandLoader(tgt)
	var out []protocol.BuildCommand
	if canAdd {
		var opts []protocol.EnumOption
		for _, c := range sc.PlatformCommands(tgt, b.Platform) {
			if !slices.Contains(has, c.ID) && commandCanLoadNow(sc, tgt, active, c) {
				opts = append(opts, protocol.EnumOption{Value: c.ID, Label: orKey(c.Label, c.ID)})
			}
		}
		out = append(out, loadCommand(opts))
	}
	if canRemove {
		var opts []protocol.EnumOption
		for _, c := range sc.PlatformCommands(tgt, b.Platform) {
			if c.HasOp() && !c.Required && !models.IsCoreCommand(c.ID) && slices.Contains(has, c.ID) && sc.CommandDynamicCommands(tgt, c).Remove {
				opts = append(opts, protocol.EnumOption{Value: c.ID, Label: orKey(c.Label, c.ID)})
			}
		}
		out = append(out, unloadCommand(opts))
	}
	return out
}

func parseCommandListArg(raw any) ([]string, error) {
	if raw == nil {
		return nil, fmt.Errorf("commands: at least one command is required")
	}
	var out []string
	addToken := func(tok string) {
		for _, part := range strings.FieldsFunc(tok, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' || r == '\n' }) {
			if p := strings.TrimSpace(part); p != "" {
				out = append(out, p)
			}
		}
	}
	switch v := raw.(type) {
	case string:
		addToken(v)
	case []string:
		for _, s := range v {
			addToken(s)
		}
	case []any:
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("commands: expected command names (strings)")
			}
			addToken(s)
		}
	default:
		return nil, fmt.Errorf("commands: expected an array of command names")
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("commands: at least one command is required")
	}
	return out, nil
}

func (r *minionTaskResolver) LoadMinionSessionCommands(ctx context.Context, sessionID string, commands []string) (*model.MinionTask, error) {
	s, err := r.agentSession(ctx, sessionID, models.OperationRoleOperator, mayCommand)
	if err != nil {
		return nil, err
	}
	if agent := gqlctx.AuthFromContext(ctx).Agent; agent != nil && !agent.MayRun(protocol.CommandLoad) {
		return nil, moduleGQLError(ctx, errCodeForbidden, fmt.Sprintf("this agent key may not run %s", protocol.CommandLoad))
	}
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	return r.runCommandCtl(ctx, s, uid, protocol.CommandLoad, map[string]any{"commands": commands})
}

func (r *minionTaskResolver) UnloadMinionSessionCommands(ctx context.Context, sessionID string, commands []string) (*model.MinionTask, error) {
	s, err := r.agentSession(ctx, sessionID, models.OperationRoleOperator, mayCommand)
	if err != nil {
		return nil, err
	}
	if agent := gqlctx.AuthFromContext(ctx).Agent; agent != nil && !agent.MayRun(protocol.CommandUnload) {
		return nil, moduleGQLError(ctx, errCodeForbidden, fmt.Sprintf("this agent key may not run %s", protocol.CommandUnload))
	}
	uid, err := callerUserID(ctx)
	if err != nil {
		return nil, err
	}
	return r.runCommandCtl(ctx, s, uid, protocol.CommandUnload, map[string]any{"commands": commands})
}

func (r *minionTaskResolver) runCommandCtl(
	ctx context.Context,
	s *models.MinionSession,
	uid uuid.UUID,
	command string,
	values map[string]any,
) (*model.MinionTask, error) {
	now := time.Now().UTC()
	if s.Closed(now) {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "the session is closed: its minion takes no tasks")
	}
	if !s.CommandLoader {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, "this session's build does not have the command loader enabled")
	}
	if err := r.reachable(ctx, s); err != nil {
		return nil, err
	}
	for k := range values {
		if k != "commands" {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("unknown parameter %q", k))
		}
	}
	requested, err := parseCommandListArg(values["commands"])
	if err != nil {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
	}

	b, sc, _, err := r.sessionBuild(ctx, s)
	if err != nil {
		return nil, err
	}
	tgt, ok := sc.Target(b.Target)
	if !ok || tgt.IsBundle() {
		return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("target %q does not support dynamic commands", b.Target))
	}

	active := s.EffectiveCommands(b)
	var cmds []string
	var ops []int
	var action int
	var needsPrepare bool

	switch command {
	case protocol.CommandLoad:
		if r.processing == nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "core runs no factory task processing here")
		}
		cmds, ops, err = sc.ExpandLoadCommands(tgt, b.Platform, active, requested)
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		action = protocol.CommandActionAdd
		needsPrepare = true

	case protocol.CommandUnload:
		cmds, ops, needsPrepare, err = sc.ResolveUnloadCommands(tgt, b.Platform, active, requested)
		if err != nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, err.Error())
		}
		if needsPrepare && r.processing == nil {
			return nil, moduleGQLError(ctx, errCodeBadUserInput, "core runs no factory task processing here")
		}
		checkBusy := slices.Clone(cmds)
		for _, c := range sc.Commands {
			if len(c.Uses) == 0 {
				continue
			}
			for _, u := range c.Uses {
				if slices.Contains(cmds, u) && !slices.Contains(checkBusy, c.ID) {
					checkBusy = append(checkBusy, c.ID)
					break
				}
			}
		}
		openTasks, err := r.tasks.OpenOfCommands(ctx, s.SessionID, checkBusy)
		if err != nil {
			return nil, fmt.Errorf("check open tasks for unload: %w", err)
		}
		if len(openTasks) > 0 {
			return nil, moduleGQLError(ctx, errCodeBadUserInput,
				fmt.Sprintf("cannot unload while command %q has an unfinished task", openTasks[0].Command))
		}
		action = protocol.CommandActionRemove

	default:
		return nil, moduleGQLError(ctx, errCodeBadUserInput, fmt.Sprintf("unknown command %q", command))
	}

	openCtls, err := r.tasks.OpenCommandCtls(ctx, s.SessionID)
	if err != nil {
		return nil, fmt.Errorf("check open command_ctl tasks: %w", err)
	}
	for _, oc := range openCtls {
		if oc.CommandCtl == nil {
			continue
		}
		for i, op := range ops {
			if slices.Contains(oc.CommandCtl.Ops, op) {
				cmdName := fmt.Sprintf("op %d", op)
				if i < len(cmds) {
					cmdName = cmds[i]
				}
				return nil, moduleGQLError(ctx, errCodeBadUserInput,
					fmt.Sprintf("command %q already has a %s task in progress", cmdName, oc.Command))
			}
		}
	}

	state := models.MinionTaskQueued
	var proc *models.MinionTaskProcessing
	if needsPrepare {
		state = models.MinionTaskPreprocessing
		proc = &models.MinionTaskProcessing{Preprocess: true}
	}

	t := &models.MinionTask{
		TaskID:        uuid.New(),
		OperationID:   s.OperationID,
		SessionID:     s.SessionID,
		Command:       command,
		Args:          models.JSONMap{"commands": cmds},
		IssuedBy:      uid,
		IssuedByAgent: issuedVia(ctx),
		State:         state,
		QueuedAt:      now,
		Processing:    proc,
		CommandCtl: &models.MinionCommandCtl{
			Action:   action,
			Commands: cmds,
			Ops:      ops,
			Prepare:  needsPrepare,
		},
	}
	if err := r.tasks.Insert(ctx, t); err != nil {
		return nil, fmt.Errorf("queue %s task: %w", command, err)
	}
	if t.Preprocessing() && r.processing != nil {
		r.processing.Started(t)
	}
	r.publish(t)
	return r.toModel(ctx, t, r.names(ctx, []models.MinionTask{*t}))
}

func (r *minionTaskResolver) MinionSessionCommandCatalog(ctx context.Context, sessionID string) (*model.MinionSessionCommandCatalog, error) {
	s, err := r.session(ctx, sessionID, models.OperationRoleViewer)
	if err != nil {
		return nil, err
	}
	out := &model.MinionSessionCommandCatalog{
		CommandLoader:     s.CommandLoader,
		CommandsChangedAt: timePtr(s.CommandsAt),
		Commands:          []*model.MinionSessionCatalogCommand{},
	}
	b, sc, _, err := r.sessionBuild(ctx, s)
	if err != nil {
		return nil, err
	}
	tgt, ok := sc.Target(b.Target)
	if !ok || tgt.IsBundle() {
		return out, nil
	}
	canAdd, canRemove := sc.TargetSupportsCommandLoader(tgt)
	out.SupportsAdd = canAdd
	out.SupportsRemove = canRemove

	activeOps := s.EffectiveCommands(b)
	activeAll := sc.SessionCommands(tgt, b.Platform, activeOps)
	inBuildAll := sc.SessionCommands(tgt, b.Platform, b.Commands)

	type pendingInfo struct {
		action string
		taskID string
	}
	pendingByCmd := map[string]pendingInfo{}
	if openCtls, err := r.tasks.OpenCommandCtls(ctx, s.SessionID); err == nil {
		for _, oc := range openCtls {
			if oc.CommandCtl == nil {
				continue
			}
			act := protocol.PrepareActionAdd
			if oc.CommandCtl.Action == protocol.CommandActionRemove {
				act = protocol.PrepareActionRemove
			}
			tid := oc.TaskID.String()
			for _, cid := range oc.CommandCtl.Commands {
				if _, exists := pendingByCmd[cid]; !exists {
					pendingByCmd[cid] = pendingInfo{action: act, taskID: tid}
				}
			}
		}
	}

	busySet := map[string]bool{}
	if len(activeAll) > 0 {
		checkBusy := slices.Clone(activeAll)
		for _, c := range sc.Commands {
			for _, u := range c.Uses {
				if slices.Contains(activeAll, u) && !slices.Contains(checkBusy, c.ID) {
					checkBusy = append(checkBusy, c.ID)
					break
				}
			}
		}
		if openTasks, err := r.tasks.OpenOfCommands(ctx, s.SessionID, checkBusy); err == nil {
			for _, ot := range openTasks {
				busySet[ot.Command] = true
				if comp, ok := sc.Command(ot.Command); ok {
					for _, u := range comp.Uses {
						busySet[u] = true
					}
				}
			}
		}
	}

	now := time.Now().UTC()
	closed := s.Closed(now)
	for _, c := range sc.PlatformCommands(tgt, b.Platform) {
		if models.IsCoreCommand(c.ID) {
			continue
		}
		loaded := slices.Contains(activeAll, c.ID)
		inBuild := slices.Contains(inBuildAll, c.ID)
		pend, hasPending := pendingByCmd[c.ID]
		if !hasPending && c.Composite && !c.HasOp() {
			for _, u := range c.Uses {
				if up, uok := pendingByCmd[u]; uok {
					pend, hasPending = up, true
					break
				}
			}
		}

		canLoad := s.CommandLoader && !closed && !loaded && !hasPending && commandCanLoadNow(sc.BuildSchema, tgt, activeOps, c)
		canUnload := false
		var blocked *string
		if loaded {
			var why string
			switch {
			case !s.CommandLoader:
				why = "loader_disabled"
			case c.Composite && !c.HasOp():
				why = "composite"
			case c.Required:
				why = "required"
			case !sc.CommandDynamicCommands(tgt, c).Remove:
				why = "static"
			case hasPending:
				why = "pending"
			case busySet[c.ID]:
				why = "busy"
			case closed:
				why = "closed"
			default:
				canUnload = true
			}
			if why != "" {
				blocked = &why
			}
		}

		var pendAct, pendTID *string
		if hasPending {
			act, tid := pend.action, pend.taskID
			pendAct, pendTID = &act, &tid
		}

		out.Commands = append(out.Commands, &model.MinionSessionCatalogCommand{
			ID:                  c.ID,
			Op:                  c.Op,
			Label:               orKey(c.Label, c.ID),
			Description:         strPtr(c.Description),
			Required:            c.Required,
			Composite:           c.Composite,
			Uses:                orEmpty(c.Uses),
			Loaded:              loaded,
			InBuild:             inBuild,
			CanLoad:             canLoad,
			CanUnload:           canUnload,
			UnloadBlockedReason: blocked,
			PendingAction:       pendAct,
			PendingTaskID:       pendTID,
		})
	}
	return out, nil
}
