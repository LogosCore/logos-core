package taskprocessing

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/fxamacker/cbor/v2"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/builds"
	"github.com/logoscore/logos-core/core/pkg/composites"
	"github.com/logoscore/logos-core/core/pkg/factorytokens"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/taskdata"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

const leaseBuffer = 30 * time.Second

func effectiveSidecars(b *models.Build, sess *models.MinionSession) []models.BuildSidecar {
	if b != nil && len(b.Sidecars) > 0 {
		return b.Sidecars
	}
	if sess != nil {
		return sess.BuildSidecars
	}
	return nil
}

type look struct {
	t       *models.MinionTask
	session *models.MinionSession
	build   *models.Build
	schema  *protocol.BuildSchema
	cmd     protocol.BuildCommand
}

func (s *Service) step(ctx context.Context, taskID uuid.UUID) {
	l := s.lock(taskID)
	defer s.unlock(taskID, l)

	now := s.now()
	t, err := s.tasks.ClaimProcess(ctx, taskID, s.id, now, now.Add(s.cfg.CallTimeout+leaseBuffer))
	if repository.IsNotFound(err) {
		return
	}
	if err != nil {
		s.logger.Error("taskprocessing: claim task", zap.String("task_id", taskID.String()), zap.Error(err))
		return
	}
	defer func() { _ = s.tasks.ReleaseProcess(ctx, taskID, s.id) }()

	if !t.ProcessingHook() || t.Processing == nil {
		return
	}
	if t.Processing.SilentSince != nil && now.Sub(*t.Processing.SilentSince) >= protocol.ProcessNoAnswer {
		s.fail(ctx, t, "its factory did not answer in time")
		return
	}

	if t.CommandCtl != nil {
		if t.State == models.MinionTaskPreprocessing {
			s.runPrepareCommands(ctx, t, now)
		}
		return
	}

	lk, err := s.load(ctx, t)
	if err != nil {
		s.fail(ctx, t, err.Error())
		return
	}
	if t.Preprocessing() && lk.session.Closed(now) {
		s.fail(ctx, t, "the session is closed")
		return
	}

	switch t.State {
	case models.MinionTaskPreprocessing:
		s.runPreprocess(ctx, lk)
	case models.MinionTaskPostprocessing:
		s.runPostprocess(ctx, lk)
	}
}

func (s *Service) load(ctx context.Context, t *models.MinionTask) (*look, error) {
	sess, err := s.sessions.FindBySessionID(ctx, t.SessionID)
	if err != nil {
		return nil, fmt.Errorf("its session is gone: %w", err)
	}
	b, err := s.sessionBuild(ctx, sess)
	if err != nil {
		return nil, err
	}
	sc, err := s.schemas.SessionSchemaOf(ctx, b)
	if err != nil {
		return nil, fmt.Errorf("its build schema is gone: %w", err)
	}
	if sc == nil {
		return nil, fmt.Errorf("no %q factory declares a build schema", b.ModuleName)
	}
	cmd, ok := sc.BuildSchema.Command(t.Command)
	if !ok {
		return nil, fmt.Errorf("command %q is not in the build schema", t.Command)
	}
	return &look{t: t, session: sess, build: b, schema: &sc.BuildSchema, cmd: cmd}, nil
}

func (s *Service) sessionBuild(ctx context.Context, sess *models.MinionSession) (*models.Build, error) {
	if s.builds != nil {
		b, err := s.builds.FindByBuildID(ctx, sess.BuildID)
		if err == nil {
			return b, nil
		}
		if !repository.IsNotFound(err) {
			return nil, err
		}
	}
	if b := sess.AsBuild(); b != nil {
		return b, nil
	}
	return nil, errors.New("its build is gone")
}

func (s *Service) instances(ctx context.Context, lk *look, pre bool) ([]models.Module, error) {
	mods, err := s.modules.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("the factory's instances: %w", err)
	}
	var out []models.Module
	for _, m := range mods {
		if m.Type != protocol.ServiceFactory || m.Name != lk.build.ModuleName || m.RPCQueue == "" || !m.Build.Current() ||
			!models.FactoryWorkOn(lk.build, m) {
			continue
		}
		c, ok := m.Build.Command(lk.t.Command)
		if !ok {
			continue
		}
		if (pre && c.Preprocess) || (!pre && c.Postprocess) {
			out = append(out, m)
		}
	}
	s.mu.Lock()
	waiting := make(map[string]int, len(out))
	for _, m := range out {
		waiting[m.Instance] = s.waiting[m.Instance]
	}
	s.mu.Unlock()
	slices.SortStableFunc(out, func(a, b models.Module) int {
		if d := waiting[a.Instance] - waiting[b.Instance]; d != 0 {
			return d
		}
		return strings.Compare(a.Instance, b.Instance)
	})
	return out, nil
}

func (s *Service) runPreprocess(ctx context.Context, lk *look) {
	insts, err := s.instances(ctx, lk, true)
	if err != nil {
		s.retryLater(ctx, lk.t, err.Error())
		return
	}
	if len(insts) == 0 {
		s.retryLater(ctx, lk.t, fmt.Sprintf("no registered %q factory declares preprocess on %q", lk.build.ModuleName, lk.t.Command))
		return
	}
	why := ""
	for _, inst := range insts {
		deadline := s.now().Add(s.cfg.CallTimeout)
		apiScopes := lk.cmd.APIScopes
		if ic, ok := inst.Build.Command(lk.t.Command); ok {
			apiScopes = ic.APIScopes
		}
		req, err := s.buildPreprocessRequest(ctx, lk, apiScopes, deadline)
		if err == nil {
			err = req.Validate()
		}
		if err != nil {
			s.fail(ctx, lk.t, "core could not make the preprocess call: "+err.Error())
			return
		}
		s.callOut(inst.Instance, lk.t.SessionID, lk.t.TaskID, true)
		rep, err := s.rpc.Call(ctx, inst.RPCQueue, protocol.TypeFactoryPreprocess, req, s.cfg.CallTimeout)
		s.callIn(inst.Instance, lk.t.SessionID, lk.t.TaskID, true)
		switch {
		case errors.Is(err, messaging.ErrRPCTimeout):
			s.retryLater(ctx, lk.t, fmt.Sprintf("%s did not answer in time", inst.Instance))
			return
		case err != nil:
			why = fmt.Sprintf("%s: %v", inst.Instance, err)
			continue
		case rep.Status == protocol.StatusError || rep.Error != nil:
			code, msg := protocol.CodeInternalError, ""
			if rep.Error != nil {
				code, msg = rep.Error.Code, rep.Error.Message
			}
			switch code {
			case protocol.CodeBusy, protocol.CodeValidationFailed, protocol.CodeUnsupportedVersion:
				why = fmt.Sprintf("%s: %s: %s", inst.Instance, code, msg)
				continue
			}
			if msg == "" {
				msg = code
			}
			s.fail(ctx, lk.t, "preprocess failed: "+msg)
			return
		}
		var reply protocol.PreprocessReply
		if err := json.Unmarshal(rep.Payload, &reply); err != nil {
			s.fail(ctx, lk.t, "preprocess reply does not read: "+err.Error())
			return
		}
		if err := reply.ValidateFor(lk.cmd); err != nil {
			s.fail(ctx, lk.t, "preprocess reply is invalid: "+err.Error())
			return
		}
		if s.queuer == nil {
			s.fail(ctx, lk.t, "core task processing queuer is not configured")
			return
		}
		after, err := s.queuer.DispatchPreprocessed(ctx, lk.t, reply.Args, reply.Ctx)
		if err != nil {
			var ref *Refusal
			if errors.As(err, &ref) {
				s.fail(ctx, lk.t, "preprocess wire args refused: "+ref.Reason)
				return
			}
			if repository.IsNotFound(err) {
				// Stopped while in flight.
				return
			}
			s.fail(ctx, lk.t, "dispatch preprocessed task: "+err.Error())
			return
		}
		s.publish(after)
		if s.nudger != nil {
			s.nudger.Nudge(after.SessionID, false)
		}
		return
	}
	s.retryLater(ctx, lk.t, why)
}

func (s *Service) runPostprocess(ctx context.Context, lk *look) {
	insts, err := s.instances(ctx, lk, false)
	if err != nil {
		s.retryLater(ctx, lk.t, err.Error())
		return
	}
	if len(insts) == 0 {
		s.retryLater(ctx, lk.t, fmt.Sprintf("no registered %q factory declares postprocess on %q", lk.build.ModuleName, lk.t.Command))
		return
	}
	why := ""
	for _, inst := range insts {
		deadline := s.now().Add(s.cfg.CallTimeout)
		apiScopes := lk.cmd.APIScopes
		if ic, ok := inst.Build.Command(lk.t.Command); ok {
			apiScopes = ic.APIScopes
		}
		req, err := s.buildPostprocessRequest(ctx, lk, apiScopes, deadline)
		if err == nil {
			err = req.Validate()
		}
		if err != nil {
			s.fail(ctx, lk.t, "core could not make the postprocess call: "+err.Error())
			return
		}
		s.callOut(inst.Instance, lk.t.SessionID, lk.t.TaskID, false)
		rep, err := s.rpc.Call(ctx, inst.RPCQueue, protocol.TypeFactoryPostprocess, req, s.cfg.CallTimeout)
		s.callIn(inst.Instance, lk.t.SessionID, lk.t.TaskID, false)
		switch {
		case errors.Is(err, messaging.ErrRPCTimeout):
			s.retryLater(ctx, lk.t, fmt.Sprintf("%s did not answer in time", inst.Instance))
			return
		case err != nil:
			why = fmt.Sprintf("%s: %v", inst.Instance, err)
			continue
		case rep.Status == protocol.StatusError || rep.Error != nil:
			code, msg := protocol.CodeInternalError, ""
			if rep.Error != nil {
				code, msg = rep.Error.Code, rep.Error.Message
			}
			switch code {
			case protocol.CodeBusy, protocol.CodeValidationFailed, protocol.CodeUnsupportedVersion:
				why = fmt.Sprintf("%s: %s: %s", inst.Instance, code, msg)
				continue
			}
			if msg == "" {
				msg = code
			}
			s.fail(ctx, lk.t, "postprocess failed: "+msg)
			return
		}
		var reply protocol.PostprocessReply
		if err := json.Unmarshal(rep.Payload, &reply); err != nil {
			s.fail(ctx, lk.t, "postprocess reply does not read: "+err.Error())
			return
		}
		if err := reply.Validate(); err != nil {
			s.fail(ctx, lk.t, "postprocess reply is invalid: "+err.Error())
			return
		}
		s.applyPostprocess(ctx, lk, reply)
		return
	}
	s.retryLater(ctx, lk.t, why)
}

const commandCtlMessageReserve = 512

func (s *Service) runPrepareCommands(ctx context.Context, t *models.MinionTask, now time.Time) {
	sess, err := s.sessions.FindBySessionID(ctx, t.SessionID)
	if err != nil {
		s.fail(ctx, t, "its session is gone: "+err.Error())
		return
	}
	if sess.Closed(now) {
		s.fail(ctx, t, "the session is closed")
		return
	}
	b, err := s.sessionBuild(ctx, sess)
	if err != nil {
		s.fail(ctx, t, err.Error())
		return
	}
	sc, err := s.schemas.SessionSchemaOf(ctx, b)
	if err != nil {
		s.fail(ctx, t, "its build schema is gone: "+err.Error())
		return
	}
	if sc == nil {
		s.fail(ctx, t, fmt.Sprintf("no %q factory declares a build schema", b.ModuleName))
		return
	}

	insts, err := s.prepareInstances(ctx, b)
	if err != nil {
		s.retryLater(ctx, t, err.Error())
		return
	}
	if len(insts) == 0 {
		s.retryLater(ctx, t, fmt.Sprintf("no registered %q factory supports dynamic command preparation for target %q", b.ModuleName, b.Target))
		return
	}

	why := ""
	transient := false
	lastValidationMsg := ""
	for _, inst := range insts {
		deadline := s.now().Add(s.cfg.CallTimeout)
		req := s.buildPrepareCommandsRequest(ctx, t, sess, b, &sc.BuildSchema, deadline)
		if err := req.Validate(); err != nil {
			s.fail(ctx, t, "core could not make the commands.prepare call: "+err.Error())
			return
		}
		if err := req.ValidateFor(inst.Build.BuildSchema); err != nil {
			lastValidationMsg = fmt.Sprintf("%s: %v", inst.Instance, err)
			why = lastValidationMsg
			continue
		}
		s.callOut(inst.Instance, t.SessionID, t.TaskID, true)
		rep, err := s.rpc.Call(ctx, inst.RPCQueue, protocol.TypeFactoryCommandsPrepare, req, s.cfg.CallTimeout)
		s.callIn(inst.Instance, t.SessionID, t.TaskID, true)
		switch {
		case errors.Is(err, messaging.ErrRPCTimeout):
			s.retryLater(ctx, t, fmt.Sprintf("%s did not answer in time", inst.Instance))
			return
		case err != nil:
			transient = true
			why = fmt.Sprintf("%s: %v", inst.Instance, err)
			continue
		case rep.Status == protocol.StatusError || rep.Error != nil:
			code, msg := protocol.CodeInternalError, ""
			if rep.Error != nil {
				code, msg = rep.Error.Code, rep.Error.Message
			}
			switch code {
			case protocol.CodeBusy:
				transient = true
				why = fmt.Sprintf("%s: %s: %s", inst.Instance, code, msg)
				continue
			case protocol.CodeValidationFailed, protocol.CodeUnsupportedVersion:
				if msg == "" {
					msg = code
				}
				lastValidationMsg = msg
				why = fmt.Sprintf("%s: %s: %s", inst.Instance, code, msg)
				continue
			}
			if msg == "" {
				msg = code
			}
			s.fail(ctx, t, "prepare commands failed: "+msg)
			return
		}

		var reply protocol.PrepareCommandsReply
		if err := json.Unmarshal(rep.Payload, &reply); err != nil {
			s.fail(ctx, t, "commands.prepare reply does not read: "+err.Error())
			return
		}
		if err := reply.Validate(); err != nil {
			s.fail(ctx, t, "commands.prepare reply is invalid: "+err.Error())
			return
		}

		var payload []byte
		var upload *models.MinionTaskUpload
		var staleUpload *uuid.UUID
		cur, ferr := s.tasks.FindByTaskID(ctx, t.TaskID)
		if ferr == nil && cur != nil && cur.CommandCtl != nil && cur.CommandCtl.UploadedFileID != nil {
			staleUpload = cur.CommandCtl.UploadedFileID
		}

		switch {
		case reply.PayloadUploaded:
			if s.files == nil || staleUpload == nil {
				s.fail(ctx, t, "commands.prepare marked payload_uploaded without uploading a payload")
				return
			}
			f, err := s.files.FileByID(ctx, *staleUpload)
			if err != nil || f == nil || f.State != models.MinionFileComplete || f.ForTask != t.TaskID || f.Total <= 0 {
				s.fail(ctx, t, "commands.prepare uploaded payload is missing or empty")
				return
			}
			upload = newTaskUpload(f)
			staleUpload = nil
		case len(reply.Payload) > 0:
			if sess.ConnMaxMessage > 0 && len(reply.Payload)+commandCtlMessageReserve > sess.ConnMaxMessage && s.files != nil {
				f, err := s.files.PutFactoryFileSized(ctx, t.OperationID, t.TaskID, t.IssuedBy, "commands.bin",
					bytes.NewReader(reply.Payload), int64(len(reply.Payload)))
				if err != nil {
					s.fail(ctx, t, "store commands.prepare payload for chunked transfer: "+err.Error())
					return
				}
				upload = newTaskUpload(f)
			} else {
				payload = reply.Payload
			}
		}

		after, err := s.tasks.FinishCommandCtlPrepare(ctx, t.TaskID, payload, upload)
		if staleUpload != nil && s.files != nil {
			_ = s.files.DropTaskFile(ctx, *staleUpload)
		}
		if err != nil {
			if upload != nil && s.files != nil {
				_ = s.files.DropTaskFile(ctx, upload.FileID)
			}
			if repository.IsNotFound(err) {
				return
			}
			s.fail(ctx, t, "finish commands.prepare: "+err.Error())
			return
		}
		s.publish(after)
		if s.nudger != nil {
			s.nudger.Nudge(after.SessionID, false)
		}
		return
	}

	if !transient && lastValidationMsg != "" {
		s.fail(ctx, t, "prepare commands refused: "+lastValidationMsg)
		return
	}
	s.retryLater(ctx, t, why)
}

func (s *Service) prepareInstances(ctx context.Context, build *models.Build) ([]models.Module, error) {
	mods, err := s.modules.ListActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("the factory's instances: %w", err)
	}
	var out []models.Module
	for _, m := range mods {
		if m.Type != protocol.ServiceFactory || m.Name != build.ModuleName || m.RPCQueue == "" || !m.Build.Current() ||
			!models.FactoryWorkOn(build, m) {
			continue
		}
		if tgt, ok := m.Build.Target(build.Target); ok && m.Build.TargetHasCommandLoader(tgt) {
			out = append(out, m)
		}
	}
	s.mu.Lock()
	waiting := make(map[string]int, len(out))
	for _, m := range out {
		waiting[m.Instance] = s.waiting[m.Instance]
	}
	s.mu.Unlock()
	slices.SortStableFunc(out, func(a, b models.Module) int {
		if d := waiting[a.Instance] - waiting[b.Instance]; d != 0 {
			return d
		}
		return strings.Compare(a.Instance, b.Instance)
	})
	return out, nil
}

func (s *Service) buildPrepareCommandsRequest(
	ctx context.Context,
	t *models.MinionTask,
	sess *models.MinionSession,
	b *models.Build,
	schema *protocol.BuildSchema,
	deadline time.Time,
) protocol.PrepareCommandsRequest {
	ctl := t.CommandCtl
	action := protocol.PrepareActionAdd
	if ctl.Action == protocol.CommandActionRemove {
		action = protocol.PrepareActionRemove
	}
	ops := slices.Clone(ctl.Ops)
	curCmds := slices.Clone(sess.EffectiveCommands(b))
	var curOps []int
	if sess.CommandsAt != nil {
		curOps = slices.Clone(sess.MinionOps)
	} else {
		seen := map[int]bool{}
		for _, id := range curCmds {
			if c, ok := schema.Command(id); ok && c.Op > 0 {
				if !seen[c.Op] {
					seen[c.Op] = true
					curOps = append(curOps, c.Op)
				}
			}
		}
	}

	var buildVals map[string]any
	if len(b.Values) > 0 {
		buildVals = maps.Clone(map[string]any(b.Values))
	} else if len(sess.BuildValues) > 0 {
		buildVals = maps.Clone(map[string]any(sess.BuildValues))
	}
	var artMeta map[string]any
	if b.Artifact != nil && len(b.Artifact.Metadata) > 0 {
		artMeta = maps.Clone(map[string]any(b.Artifact.Metadata))
	} else if len(sess.ArtifactMetadata) > 0 {
		artMeta = maps.Clone(map[string]any(sess.ArtifactMetadata))
	}
	var helloX map[string]any
	if len(sess.Hello.X) > 0 {
		helloX = maps.Clone(sess.Hello.X)
	}

	schemaVer := b.SchemaVersion
	if schemaVer < 1 && schema.Version >= 1 {
		schemaVer = schema.Version
	}
	if schemaVer < 1 {
		schemaVer = 1
	}

	expires := deadline.Add(time.Minute)
	sidecars := b.Sidecars
	if len(sidecars) == 0 {
		sidecars = sess.BuildSidecars
	}
	return protocol.PrepareCommandsRequest{
		TaskID:          t.TaskID.String(),
		OperationID:     t.OperationID.String(),
		SessionID:       t.SessionID.String(),
		BuildID:         b.BuildID.String(),
		Deadline:        deadline,
		Action:          action,
		Commands:        slices.Clone(ctl.Commands),
		Ops:             ops,
		CurrentCommands: curCmds,
		CurrentOps:      curOps,
		Target:          b.Target,
		Platform:        b.Platform,
		OS:              sess.Hello.OS,
		Arch:            sess.Hello.Arch,
		HelloVersion:    sess.Hello.Version,
		HelloX:          helloX,
		Build: protocol.PrepareCommandsBuild{
			FactoryVersion:   b.FactoryVersion,
			SchemaVersion:    schemaVer,
			Values:           buildVals,
			ArtifactMetadata: artMeta,
			Sidecars:         builds.SignSidecars(s.links, b.BuildID, sidecars, expires),
		},
		UploadURL: s.links.Sign(composites.PayloadPath(t.TaskID), expires),
		Actor:     s.actor(ctx, t),
	}
}

func newTaskUpload(f *models.MinionFile) *models.MinionTaskUpload {
	xfer := make([]byte, 16)
	_, _ = rand.Read(xfer)
	return &models.MinionTaskUpload{
		FileID: f.FileID,
		Name:   f.Name,
		Size:   f.Total,
		SHA256: slices.Clone(f.SHA256),
		Xfer:   xfer,
	}
}

func (s *Service) buildPreprocessRequest(ctx context.Context, lk *look, apiScopes []string, deadline time.Time) (protocol.PreprocessRequest, error) {
	t := lk.t
	expires := deadline.Add(time.Minute)
	args := protocol.ResolveFieldValues(lk.cmd.Params, map[string]any(t.Args))
	if len(args) == 0 {
		args = nil
	}
	actor := s.actor(ctx, t)
	actorName := ""
	if actor != nil {
		actorName = actor.Name
	}
	tok, scopes := factorytokens.MintForTask(ctx, s.tokens, t, lk.session, lk.build.ModuleName, apiScopes, actorName, time.Until(expires))
	req := protocol.PreprocessRequest{
		TaskID:      t.TaskID.String(),
		OperationID: t.OperationID.String(),
		SessionID:   t.SessionID.String(),
		BuildID:     lk.build.BuildID.String(),
		Deadline:    deadline,
		Command:     t.Command,
		Args:        args,
		Actor:       actor,
		Target:      lk.build.Target,
		Platform:    lk.build.Platform,
		OS:          lk.session.Hello.OS,
		Arch:        lk.session.Hello.Arch,
		Sidecars:    builds.SignSidecars(s.links, lk.build.BuildID, effectiveSidecars(lk.build, lk.session), expires),
		UploadURL:   s.links.Sign(composites.UploadPath(t.TaskID), expires),
		APIToken:    tok,
		APIScopes:   scopes,
	}
	if s.files != nil && t.Processing != nil && len(t.Processing.Files) > 0 {
		req.Files = make(map[string]protocol.BuildFile, len(t.Processing.Files))
		for _, fid := range t.Processing.Files {
			f, err := s.files.FileByID(ctx, fid)
			if err != nil || f == nil || f.State != models.MinionFileComplete {
				return req, fmt.Errorf("input file %s is unavailable", fid)
			}
			req.Files[fid.String()] = s.buildFile(t.TaskID, f, expires)
		}
	}
	if s.creds != nil && len(t.CredentialIDs) > 0 {
		creds, _, err := s.creds.Resolve(ctx, t.OperationID, t.CredentialIDs)
		if err != nil {
			return req, fmt.Errorf("resolve credentials: %w", err)
		}
		if len(creds) > 0 {
			req.Credentials = creds
		}
	}
	return req, nil
}

func (s *Service) buildPostprocessRequest(ctx context.Context, lk *look, apiScopes []string, deadline time.Time) (protocol.PostprocessRequest, error) {
	t := lk.t
	p := t.Processing
	expires := deadline.Add(time.Minute)
	args := protocol.ResolveFieldValues(lk.cmd.Params, map[string]any(t.Args))
	if len(args) == 0 {
		args = nil
	}
	actor := s.actor(ctx, t)
	actorName := ""
	if actor != nil {
		actorName = actor.Name
	}
	tok, scopes := factorytokens.MintForTask(ctx, s.tokens, t, lk.session, lk.build.ModuleName, apiScopes, actorName, time.Until(expires))
	req := protocol.PostprocessRequest{
		TaskID:      t.TaskID.String(),
		OperationID: t.OperationID.String(),
		SessionID:   t.SessionID.String(),
		BuildID:     lk.build.BuildID.String(),
		Deadline:    deadline,
		Command:     t.Command,
		Args:        args,
		WireArgs:    map[string]any(p.WireArgs),
		Actor:       actor,
		Target:      lk.build.Target,
		Platform:    lk.build.Platform,
		OS:          lk.session.Hello.OS,
		Arch:        lk.session.Hello.Arch,
		Ctx:         p.Ctx,
		Sidecars:    builds.SignSidecars(s.links, lk.build.BuildID, effectiveSidecars(lk.build, lk.session), expires),
		UploadURL:   s.links.Sign(composites.UploadPath(t.TaskID), expires),
		APIToken:    tok,
		APIScopes:   scopes,
		Result: protocol.PostprocessInput{
			OK:         p.MinionOK != nil && *p.MinionOK,
			Err:        p.MinionErr,
			Exit:       p.MinionExit,
			Truncated:  t.OutTruncated || t.DataTruncated,
			Incomplete: t.MissingParts() > 0,
		},
	}
	parts, err := s.tasks.Parts(ctx, t.TaskID)
	if err != nil {
		return req, err
	}
	var out []byte
	for _, pt := range parts {
		out = append(out, pt.Out...)
	}
	switch {
	case len(out) == 0:
	case len(out) <= protocol.MaxProcessInline:
		req.Result.Out = out
	default:
		req.Result.OutURL = s.links.Sign(composites.OutPath(t.TaskID), expires)
	}
	data, err := rawDataJSON(*t, parts)
	if err != nil {
		return req, err
	}
	switch {
	case len(data) == 0:
	case len(data) <= protocol.MaxProcessInline:
		req.Result.Data = data
	default:
		req.Result.DataURL = s.links.Sign(composites.DataPath(t.TaskID), expires)
	}
	if s.files != nil {
		if f, err := s.files.File(ctx, t.TaskID); err == nil && f != nil && f.State == models.MinionFileComplete {
			req.Result.Files = []protocol.BuildFile{s.buildFile(t.TaskID, f, expires)}
		}
	}
	return req, nil
}

func (s *Service) applyPostprocess(ctx context.Context, lk *look, rep protocol.PostprocessReply) {
	t := lk.t
	now := s.now()
	apply := repository.PostprocessApply{
		OK:        rep.OK,
		Err:       rep.Err,
		Exit:      rep.Exit,
		ClearExit: rep.ClearExit,
		At:        now,
	}
	if apply.Exit == nil && !apply.ClearExit && t.Processing != nil {
		apply.Exit = t.Processing.MinionExit
	}
	var drop []uuid.UUID
	budget := int64(models.MaxMinionTaskOutput)

	switch {
	case rep.ClearOut:
		apply.ReplaceOut = true
	case len(rep.Out) > 0:
		apply.ReplaceOut = true
		apply.Out = rep.Out
		budget -= int64(len(rep.Out))
	case rep.OutFile != "":
		b, id, cut, err := s.takeFile(ctx, t, rep.OutFile, budget)
		if err != nil {
			s.fail(ctx, t, "postprocess out_file: "+err.Error())
			return
		}
		apply.ReplaceOut = true
		apply.Out, apply.OutCut = b, cut
		budget -= int64(len(b))
		drop = append(drop, id)
	default:
		budget -= t.OutSize
		if budget < 0 {
			budget = 0
		}
	}

	var dataJSON []byte
	switch {
	case rep.ClearData:
		apply.ReplaceData = true
	case len(rep.Data) > 0:
		apply.ReplaceData = true
		dataJSON = rep.Data
	case rep.DataFile != "":
		b, id, cut, err := s.takeFile(ctx, t, rep.DataFile, budget)
		if err != nil {
			s.fail(ctx, t, "postprocess data_file: "+err.Error())
			return
		}
		apply.ReplaceData = true
		if cut {
			apply.DataCut = true
		} else {
			dataJSON = b
		}
		drop = append(drop, id)
	}
	if len(dataJSON) > 0 {
		cborBytes, err := taskdata.FromJSON(dataJSON)
		switch {
		case err != nil:
			apply.Problem = "data: " + err.Error()
		case int64(len(cborBytes)) > budget:
			apply.DataCut = true
		default:
			apply.Data = cborBytes
			if err := taskdata.Check(t.Result, 0, cborBytes, nil); err != nil {
				apply.Problem = fmt.Sprintf("part 0: %v", err)
			}
		}
	} else if !apply.ReplaceData && t.Result != "" {
		// Minion data kept untouched: validate it now against the command's result.
		if parts, err := s.tasks.Parts(ctx, t.TaskID); err == nil {
			var first []byte
			for _, p := range parts {
				if p.Seq == 0 {
					first = p.DataCBOR
				}
				if len(p.DataCBOR) > 0 {
					if err := taskdata.Check(t.Result, p.Seq, p.DataCBOR, func() []byte { return first }); err != nil {
						apply.Problem = fmt.Sprintf("part %d: %v", p.Seq, err)
						break
					}
				}
			}
		}
	}

	var adopt []uuid.UUID
	if rep.Files != nil && len(*rep.Files) > 0 {
		for _, rawID := range *rep.Files {
			fid, err := uuid.Parse(rawID)
			if err != nil {
				s.fail(ctx, t, "postprocess files: invalid file id "+rawID)
				return
			}
			f, err := s.files.FileByID(ctx, fid)
			if err != nil || f == nil || f.State != models.MinionFileComplete ||
				(f.TaskID != t.TaskID && f.ForTask != t.TaskID) {
				s.fail(ctx, t, "postprocess files: file "+rawID+" is not a file of this task")
				return
			}
			if f.ForTask == t.TaskID && f.TaskID != t.TaskID {
				adopt = append(adopt, fid)
			}
		}
	}

	after, err := s.tasks.FinishPostprocess(ctx, t.TaskID, apply)
	if repository.IsNotFound(err) {
		return
	}
	if err != nil {
		s.logger.Error("taskprocessing: finish postprocess", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		return
	}
	if len(adopt) > 0 && s.files != nil {
		if err := s.files.AdoptFactoryFiles(ctx, after, adopt); err != nil {
			s.logger.Warn("taskprocessing: adopt factory files", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		}
	}
	for _, id := range drop {
		if s.files != nil {
			_ = s.files.DropTaskFile(ctx, id)
		}
	}
	s.releaseInputFiles(ctx, after)
	s.publish(after)
	if s.fileBrowser != nil {
		go s.fileBrowser.TaskEnded(context.WithoutCancel(ctx), after)
	}
	if s.regBrowser != nil {
		go s.regBrowser.TaskEnded(context.WithoutCancel(ctx), after)
	}
}

func (s *Service) retryLater(ctx context.Context, t *models.MinionTask, why string) {
	now := s.now()
	set := map[string]any{"wake_at": now.Add(s.cfg.Retry)}
	if t.Processing != nil && t.Processing.SilentSince == nil {
		set["silent_since"] = now
	}
	s.logger.Info("taskprocessing: call unanswered, retrying", zap.String("task_id", t.TaskID.String()), zap.String("why", why))
	if after, err := s.tasks.UpdateProcess(ctx, t.TaskID, set, []string{"call_at", "call_deadline"}); err == nil {
		s.publish(after)
	}
}

func (s *Service) fail(ctx context.Context, t *models.MinionTask, why string) {
	ok := false
	after, err := s.tasks.EndProcess(ctx, t.TaskID, models.MinionTaskFailed, &ok, why, s.now())
	if err != nil {
		if !repository.IsNotFound(err) {
			s.logger.Error("taskprocessing: fail task", zap.String("task_id", t.TaskID.String()), zap.Error(err))
		}
		return
	}
	s.releaseInputFiles(ctx, after)
	s.publish(after)
}

func (s *Service) actor(ctx context.Context, t *models.MinionTask) *protocol.Actor {
	if t.IssuedBy == uuid.Nil {
		return nil
	}
	name := ""
	if s.users != nil {
		if users, err := s.users.FindByIDs(ctx, []uuid.UUID{t.IssuedBy}); err == nil && len(users) > 0 {
			name = users[0].Username
		}
	}
	return factorytokens.Actor(t, name)
}

func (s *Service) buildFile(taskID uuid.UUID, f *models.MinionFile, expires time.Time) protocol.BuildFile {
	return protocol.BuildFile{
		ID:        f.FileID.String(),
		Name:      f.Name,
		Size:      f.Total,
		SHA256:    hex.EncodeToString(f.SHA256),
		MediaType: f.ContentType,
		URL:       s.links.Sign(composites.FilePath(taskID, f.FileID), expires),
	}
}

func (s *Service) takeFile(ctx context.Context, t *models.MinionTask, id string, max int64) ([]byte, uuid.UUID, bool, error) {
	fid, err := uuid.Parse(id)
	if err != nil || s.files == nil {
		return nil, uuid.Nil, false, errors.New("no file put for the task")
	}
	f, err := s.files.FileByID(ctx, fid)
	if err != nil {
		return nil, uuid.Nil, false, err
	}
	if f == nil || f.Kind != models.MinionFileKindTask || f.ForTask != t.TaskID || f.State != models.MinionFileComplete {
		return nil, uuid.Nil, false, errors.New("no file put for the task")
	}
	body, _, err := s.files.Open(ctx, f.FileID)
	if err != nil {
		return nil, uuid.Nil, false, err
	}
	defer func() { _ = body.Close() }()
	b, err := io.ReadAll(io.LimitReader(body, max+1))
	if err != nil {
		return nil, uuid.Nil, false, err
	}
	if int64(len(b)) > max {
		return b[:max], f.FileID, true, nil
	}
	return b, f.FileID, false, nil
}

// rawDataJSON converts a task's raw CBOR parts to JSON for factory.postprocess:
// if they join cleanly under t.Result, returns that object; otherwise decodes
// each part's CBOR map into a JSON object (or array of objects when multiple
// parts carried data).
func rawDataJSON(t models.MinionTask, parts []models.MinionTaskPart) (json.RawMessage, error) {
	if joined, err := taskdata.Join(t, parts); err == nil && joined != nil {
		raw, err := json.Marshal(joined)
		if err == nil && len(raw) > 0 && string(raw) != "null" {
			return raw, nil
		}
	}
	var objs []any
	for _, p := range parts {
		if len(p.DataCBOR) == 0 {
			continue
		}
		var v any
		if err := cbor.Unmarshal(p.DataCBOR, &v); err != nil {
			return nil, fmt.Errorf("decode raw part %d data: %w", p.Seq, err)
		}
		objs = append(objs, normalizeCBOR(v))
	}
	switch len(objs) {
	case 0:
		return nil, nil
	case 1:
		return json.Marshal(objs[0])
	default:
		return json.Marshal(objs)
	}
}

func normalizeCBOR(v any) any {
	switch x := v.(type) {
	case map[any]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[fmt.Sprint(k)] = normalizeCBOR(val)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = normalizeCBOR(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = normalizeCBOR(val)
		}
		return out
	default:
		return v
	}
}
