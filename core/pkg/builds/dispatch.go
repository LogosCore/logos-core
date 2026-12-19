package builds

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/blob"
	"github.com/logoscore/logos-core/core/pkg/credentialrefs"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// maxOffersPerTick bounds the queued builds one tick offers, so a backlog
// cannot starve the rest of the tick.
const maxOffersPerTick = 20

// verifyGiveUp is how long past the deadline core keeps trying to read an
// artifact it could not check (the store not answering), before failing.
const verifyGiveUp = time.Hour

// InputUnusable reports that a queued build's source input build or its
// artifact bytes were deleted before an instance took the build.
type InputUnusable struct {
	Why string
}

func (e *InputUnusable) Error() string { return e.Why }

// Tick runs one scheduler pass: it fails builds that ran out of time or lost
// their factory instance, resumes artifact checks, and offers queued builds
// to factories. The loop calls it; tests call it directly.
func (s *Service) Tick(ctx context.Context) {
	s.expire(ctx)
	for range maxOffersPerTick {
		b, err := s.repos.Builds.ClaimQueued(ctx, s.now(), s.now().Add(s.cfg.Lease))
		if err != nil {
			s.logger.Warn("claim a queued build", zap.Error(err))
			return
		}
		if b == nil {
			return
		}
		s.offer(ctx, b)
	}
}

// expire fails what core no longer waits for and restarts interrupted
// artifact checks.
func (s *Service) expire(ctx context.Context) {
	unfinished, err := s.repos.Builds.ListUnfinished(ctx)
	if err != nil {
		s.logger.Warn("list unfinished builds", zap.Error(err))
		return
	}
	if len(unfinished) == 0 {
		return
	}
	active, err := s.registry.ListActive(ctx)
	if err != nil {
		s.logger.Warn("list registered modules", zap.Error(err))
		return
	}
	live := map[string]bool{}
	for _, m := range active {
		live[m.Instance] = true
	}
	now := s.now()
	for i := range unfinished {
		b := &unfinished[i]
		if b.RecipeManaged {
			continue
		}
		switch {
		case b.State == models.BuildStateBuilding && b.ResultReceived:
			s.verifyAsync(b.BuildID)
		case now.After(b.Deadline):
			msg := "the build ran out of time"
			if b.State == models.BuildStateQueued {
				msg = "no factory instance took the build in time"
				if why, ok := s.waitingWhy.LoadAndDelete(b.BuildID); ok {
					msg += ": " + why.(string)
				}
			}
			s.fail(ctx, b, models.BuildErrorTimeout, msg)
		case b.State == models.BuildStateBuilding && !live[b.Instance]:
			s.fail(ctx, b, models.BuildErrorFactoryLost, fmt.Sprintf("factory instance %s stopped during the build", b.Instance))
		}
	}
	s.tickRecipes(ctx, unfinished, live)
}

// fail finishes an unfinished build as failed with core's own reason.
func (s *Service) fail(ctx context.Context, b *models.Build, code, msg string) {
	ok, err := s.repos.Builds.Finish(ctx, b.BuildID, []string{b.State}, repository.BuildOutcome{
		State: models.BuildStateFailed, Error: &models.BuildError{Code: code, Message: msg}, At: s.now(),
	})
	if err != nil {
		s.logger.Warn("fail a build", zap.String("build_id", b.BuildID.String()), zap.Error(err))
		return
	}
	if ok {
		s.deleteAllBuildSidecars(ctx, b)
		s.logger.Info("build failed", zap.String("build_id", b.BuildID.String()), zap.String("code", code), zap.String("reason", msg))
		s.onBuildFinished(b.BuildID)
	}
}

// offer offers a claimed queued build to the kind's instances in turn: the
// first to accept builds it, a busy or unreachable one passes it on. When
// none takes it, it stays queued for the next tick.
//
// The build is marked BUILDING on an instance before it is offered there: a
// factory starts, and reports, as soon as it accepts, which can be before its
// reply reaches core. One that does not take it puts the build back.
func (s *Service) offer(ctx context.Context, b *models.Build) {
	release := func() {
		if err := s.repos.Builds.ReleaseClaim(ctx, b.BuildID); err != nil {
			s.logger.Warn("release a build claim", zap.String("build_id", b.BuildID.String()), zap.Error(err))
		}
	}
	all, err := s.instances(ctx, b.ModuleName, b.SchemaVersion)
	if err != nil {
		s.logger.Warn("offer a build", zap.String("build_id", b.BuildID.String()), zap.Error(err))
		release()
		return
	}
	var insts []models.Module
	if b.PinnedInstance != "" {
		// There alone, whatever the kind's schema now.
		if insts = pinnedTo(all, b.PinnedInstance); len(insts) == 0 {
			s.waitForPinned(ctx, b)
			release()
			return
		}
	} else if insts = auto(all); len(insts) == 0 {
		if len(all) > 0 {
			s.waitingWhy.Store(b.BuildID, "only development instances run, and they build what is pinned to them alone")
			release()
			return
		}
		schema, err := s.schema(ctx, b.ModuleName)
		if err == nil && schema != nil && schema.Version != b.SchemaVersion {
			s.fail(ctx, b, models.BuildErrorSchemaChanged, fmt.Sprintf(
				"the %q factory now declares build schema version %d, not %d: build again", b.ModuleName, schema.Version, b.SchemaVersion))
			return
		}
		release() // its instances may be restarting
		return
	}

	if !s.factoryCrypto(ctx, b, &insts[0].Build.BuildSchema) {
		// Kept claimed: asked again once the lease runs out, not at once
		// in this tick.
		return
	}
	deadline := s.now().Add(s.cfg.Timeout)
	base, revs, err := s.baseRequest(ctx, b, deadline)
	var unusable *credentialrefs.Unusable
	if errors.As(err, &unusable) {
		// Gone, or converted since the build was queued: no retry brings it
		// back.
		s.fail(ctx, b, models.BuildErrorCredentials, unusable.Why)
		return
	}
	var badInput *InputUnusable
	if errors.As(err, &badInput) {
		s.fail(ctx, b, models.BuildErrorInputs, badInput.Why)
		return
	}
	if err != nil {
		s.logger.Warn("prepare a build request", zap.String("build_id", b.BuildID.String()), zap.Error(err))
		release()
		return
	}
	if err := s.repos.Builds.SetCredentialRevs(ctx, b.BuildID, revs); err != nil {
		s.logger.Warn("record a build's credentials", zap.String("build_id", b.BuildID.String()), zap.Error(err))
	}

	// Each instance gets the request its own schema makes, and only one its
	// own schema takes: instances of one kind can declare different
	// schemas under one version (another release of the factory), and one
	// without a command the build has cannot build it. The first to accept
	// builds it; one that cannot, or refuses, passes it on.
	var (
		why []string // what kept each instance that did not take it
		// refusal is the last refusal: the instance, and the request it
		// refused (a refused build keeps it, to be seen).
		refusal *refused
		missed  bool // one was busy or did not answer: it may take it later
		// unconfigurable is why no minion config could be made for the
		// instances skipped for it, the first's.
		unconfigurable *Unconfigurable
		noConfig       int
	)
	start := int(s.next.Add(1))
	for i := range insts {
		inst := insts[(start+i)%len(insts)]
		schema := inst.Build.BuildSchema
		req, reason, err := s.fitRequest(ctx, base, schema)
		var unconfig *Unconfigurable
		if errors.As(err, &unconfig) {
			noConfig++
			if unconfigurable == nil {
				unconfigurable = unconfig
			}
			why = append(why, inst.Instance+": minion config: "+unconfig.Why)
			continue
		}
		if err != nil {
			s.logger.Warn("prepare a build request", zap.String("build_id", b.BuildID.String()), zap.Error(err))
			release()
			return
		}
		if reason != "" {
			why = append(why, inst.Instance+": "+reason)
			continue
		}
		schemaID, err := s.registry.KeepBuildSchema(ctx, b.ModuleName, schema)
		if err != nil {
			s.logger.Warn("keep a build schema", zap.String("build_id", b.BuildID.String()), zap.Error(err))
			release()
			return
		}
		// Encoded once: the message carries these bytes and the build keeps
		// them, so what its JSON tab shows is what the factory got.
		payload, err := json.Marshal(req)
		if err != nil {
			s.logger.Warn("encode a build request", zap.String("build_id", b.BuildID.String()), zap.Error(err))
			release()
			return
		}
		ok, err := s.repos.Builds.MarkBuilding(ctx, b.BuildID, inst.Instance, inst.Version, schemaID, deadline, req.Artifact.MaxSize, string(payload), s.now())
		if err != nil || !ok {
			return // cancelled meanwhile
		}
		answer, reason := s.offerTo(ctx, b, inst, payload)
		switch answer {
		case offerTaken:
			s.waitingWhy.Delete(b.BuildID)
			return
		case offerRefused:
			refusal = &refused{inst: inst, schemaID: schemaID, payload: payload, req: req}
			why = append(why, fmt.Sprintf("%s refused it: %s", inst.Instance, reason))
		case offerMissed:
			missed = true
		}
		// Not taken there: back in the queue with its queue deadline (b is
		// the build as claimed), unless the instance already reported a
		// result (its acceptance was lost on the way back).
		if ok, err := s.repos.Builds.Unoffer(ctx, b.BuildID, inst.Instance, b.Deadline, s.now().Add(s.cfg.Lease)); err != nil || !ok {
			return
		}
	}
	switch {
	case refusal != nil && !missed:
		// Every instance that could have built it said no: none will. It
		// fails on the last that refused it, with the request refused.
		s.waitingWhy.Delete(b.BuildID)
		r := refusal
		ok, err := s.repos.Builds.MarkBuilding(ctx, b.BuildID, r.inst.Instance, r.inst.Version, r.schemaID, deadline, r.req.Artifact.MaxSize, string(r.payload), s.now())
		if err != nil || !ok {
			return
		}
		b.State = models.BuildStateBuilding
		s.fail(ctx, b, models.BuildErrorRefused, fmt.Sprintf("no %q factory instance took the build: %s", b.ModuleName, strings.Join(why, "; ")))
		return
	case noConfig == len(insts):
		// No instance's schema makes its minion config: the channels'
		// schemas moved on since it was made, and no retry brings them back.
		s.waitingWhy.Delete(b.BuildID)
		s.fail(ctx, b, models.BuildErrorMinionConfig, unconfigurable.Why)
		return
	}
	if len(why) > 0 {
		// Said if it times out waiting: an instance that can build it may
		// yet register (another release of the factory starting).
		s.waitingWhy.Store(b.BuildID, strings.Join(why, "; "))
	}
	release()
}

// refused is an instance's refusal of a build: the request it refused.
type refused struct {
	inst     models.Module
	schemaID string
	payload  []byte
	req      protocol.BuildRequest
}

// waitForPinned handles a build whose pinned instance is not among those
// that can take it: one that now declares another schema version never
// will, and the build fails (schema_changed); one that is not running may
// come back, and the build waits, saying so if it times out.
func (s *Service) waitForPinned(ctx context.Context, b *models.Build) {
	m, err := s.registry.FindByInstance(ctx, b.PinnedInstance)
	if err == nil && m.Status == models.ModuleStatusRegistered && m.Build.Current() && m.Build.Version != b.SchemaVersion {
		s.waitingWhy.Delete(b.BuildID)
		s.fail(ctx, b, models.BuildErrorSchemaChanged, fmt.Sprintf(
			"instance %s now declares build schema version %d, not %d: build again", b.PinnedInstance, m.Build.Version, b.SchemaVersion))
		return
	}
	s.waitingWhy.Store(b.BuildID, fmt.Sprintf("the instance asked for, %s, is not running", b.PinnedInstance))
}

// fitRequest is base made for an instance of schema (its minion config,
// for a factory that asks for one), and why that instance cannot build it
// ("" when it can): what its own check of the request would say. An
// *Unconfigurable error: no minion config can be made for it.
func (s *Service) fitRequest(ctx context.Context, base protocol.BuildRequest, schema protocol.BuildSchema) (protocol.BuildRequest, string, error) {
	req, err := s.configure(ctx, base, schema)
	if err != nil {
		return req, "", err
	}
	check := req
	if t, ok := schema.Target(req.Target); ok && check.Crypto == nil && protocol.IsFactoryCodec(schema.TargetCodec(t).Suite) {
		// The factory makes its suite's keys as the build is offered: the
		// request then carries them.
		check.Crypto = &protocol.BuildCrypto{Suite: schema.TargetCodec(t).Suite}
	}
	if p := protocol.ValidateBuildRequest(schema, check); p != nil {
		return req, describeProblems(p), nil
	}
	return req, "", nil
}

// describeProblems is a request check's problems in one line, by key.
func describeProblems(p map[string]string) string {
	parts := make([]string, 0, len(p))
	for _, k := range slices.Sorted(maps.Keys(p)) {
		parts = append(parts, k+": "+p[k])
	}
	return strings.Join(parts, ", ")
}

// offerAnswer is how an instance answered a build offer.
type offerAnswer int

const (
	// offerTaken: it builds it.
	offerTaken offerAnswer = iota
	// offerMissed: busy, unreachable, or an answer that is not one: it may
	// take it later.
	offerMissed
	// offerRefused: it said it will not build it.
	offerRefused
)

// offerTo offers a build marked BUILDING on inst there, payload being its
// factory.build request as the build keeps it: how the instance answered,
// and its reason for a refusal.
func (s *Service) offerTo(ctx context.Context, b *models.Build, inst models.Module, payload json.RawMessage) (offerAnswer, string) {
	rep, err := s.rpc.Call(ctx, inst.RPCQueue, protocol.TypeFactoryBuild, payload, s.cfg.CallTimeout)
	if err != nil {
		s.logger.Debug("factory did not answer a build offer", zap.String("instance", inst.Instance), zap.Error(err))
		return offerMissed, ""
	}
	if rep.Status != protocol.StatusOK {
		code, msg := protocol.CodeInternalError, "no reason given"
		if rep.Error != nil {
			code, msg = rep.Error.Code, rep.Error.Message
		}
		if code == protocol.CodeBusy {
			return offerMissed, ""
		}
		s.logger.Info("factory refused a build", zap.String("build_id", b.BuildID.String()), zap.String("instance", inst.Instance),
			zap.String("code", code), zap.String("reason", msg))
		return offerRefused, code + ": " + msg
	}
	var accepted protocol.BuildReply
	if json.Unmarshal(rep.Payload, &accepted) != nil || !accepted.Accepted || accepted.BuildID != b.BuildID.String() {
		return offerMissed, ""
	}
	s.setPlan(ctx, b.BuildID, inst.Instance, accepted.Steps)
	s.logger.Info("build started", zap.String("build_id", b.BuildID.String()), zap.String("instance", inst.Instance),
		zap.Int("steps", len(accepted.Steps)))
	return offerTaken, ""
}

// setPlan stores the plan an instance accepted a build with. Without a valid
// one the build is still built, and shows as a single step.
func (s *Service) setPlan(ctx context.Context, buildID uuid.UUID, instance string, steps []protocol.BuildStep) {
	if err := protocol.ValidateBuildSteps(steps); err != nil {
		s.logger.Warn("a factory accepted a build without a valid plan", zap.String("build_id", buildID.String()),
			zap.String("instance", instance), zap.Error(err))
		return
	}
	plan := make([]models.BuildPlanStep, len(steps))
	for i, st := range steps {
		plan[i] = models.BuildPlanStep{ID: st.ID, Label: st.Label}
	}
	if _, err := s.repos.Builds.SetPlan(ctx, buildID, instance, plan); err != nil {
		s.logger.Warn("store a build's plan", zap.String("build_id", buildID.String()), zap.Error(err))
	}
}

// factoryCrypto makes sure a build of its factory's own suite has its keys:
// the factory makes them over its link (docs: Codecs, Keys), before the
// build is offered, by schema, the schema of the instances it is offered
// to. False while it cannot (no link, no answer): the build waits in the
// queue, and fails at its deadline.
func (s *Service) factoryCrypto(ctx context.Context, b *models.Build, schema *protocol.BuildSchema) bool {
	if b.Crypto != nil || b.Codec == nil {
		return true
	}
	t, ok := schema.Target(b.Target)
	if !ok {
		return false
	}
	suite := schema.TargetCodec(t).Suite
	if !protocol.IsFactoryCodec(suite) {
		return true
	}
	if s.factoryKeys == nil {
		return false
	}
	material, err := s.factoryKeys.BuildKeys(ctx, b.ModuleName, b.BuildID, b.Codec.CallTimeout())
	if err != nil {
		s.logger.Info("a build waits for its factory's keys", zap.String("build_id", b.BuildID.String()),
			zap.String("module", b.ModuleName), zap.Error(err))
		return false
	}
	raw, err := json.Marshal(material)
	if err != nil {
		return false
	}
	crypto := protocol.BuildCrypto{Suite: suite, Material: raw}
	set, err := s.repos.Builds.SetCrypto(ctx, b.BuildID, crypto)
	if err != nil {
		s.logger.Warn("record a build's keys", zap.String("build_id", b.BuildID.String()), zap.Error(err))
		return false
	}
	if !set {
		// Made meanwhile: the build's own.
		fresh, err := s.repos.Builds.FindByBuildID(ctx, b.BuildID)
		if err != nil || fresh.Crypto == nil {
			return false
		}
		crypto = *fresh.Crypto
	}
	b.Crypto = &crypto
	return true
}

// request is the factory.build request of b, a build of schema, with links
// (links.go) good until a minute past deadline, and the revision of each
// credential it carries; for a factory that asks for one, with its minion
// config (minion_config.go).
func (s *Service) request(ctx context.Context, b *models.Build, deadline time.Time, schema *protocol.BuildSchema) (protocol.BuildRequest, map[string]int64, error) {
	req, revs, err := s.baseRequest(ctx, b, deadline)
	if err != nil || schema == nil {
		return req, revs, err
	}
	req, err = s.configure(ctx, req, *schema)
	return req, revs, err
}

// configure is req for a factory of schema: with its minion config, for one
// that asks for one (minion_config.go).
func (s *Service) configure(ctx context.Context, req protocol.BuildRequest, schema protocol.BuildSchema) (protocol.BuildRequest, error) {
	req.MinionConfig = nil
	if !schema.MinionConfig {
		return req, nil
	}
	if t, ok := schema.Target(req.Target); ok && t.IsBundle() {
		return req, nil
	}
	cfg, err := s.minionConfig(ctx, schema, req)
	if err != nil {
		return req, err
	}
	req.MinionConfig = cfg
	return req, nil
}

// baseRequest is the factory.build request of b whatever schema it is for
// (no minion config): with links (links.go) good until a minute past
// deadline, and the revision of each credential it carries.
func (s *Service) baseRequest(ctx context.Context, b *models.Build, deadline time.Time) (protocol.BuildRequest, map[string]int64, error) {
	expires := deadline.Add(time.Minute)
	req := protocol.BuildRequest{
		BuildID: b.BuildID.String(), Target: b.Target, Platform: b.Platform,
		SchemaVersion: b.SchemaVersion, Values: b.Values, Commands: b.Commands, CommandLoader: b.CommandLoader,
		Connections: b.Connections.Items, Crypto: b.Crypto, Deadline: deadline, Actor: b.CreatedBy.Protocol(),
	}
	if !b.IsBundle() {
		failover := b.FailoverPolicy()
		req.Failover = &failover
	}
	if b.MaxTasks != nil {
		n := uint64(max(*b.MaxTasks, 0))
		req.MaxTasks = &n
	}
	req.Compression = b.Compression
	req.ErrorCodes = b.DrawnErrorCodes()
	req.Envelope = b.Envelope
	if b.PersistedSessionID != nil {
		req.SessionID = b.PersistedSessionID.String()
	}
	if len(b.Inputs) > 0 {
		req.Inputs = make(map[string][]string)
		req.InputArtifacts = make(map[string]protocol.BuildInputArtifact, len(b.Inputs))
		for _, snap := range b.Inputs {
			if snap.IsFile() {
				if snap.FileID == nil {
					return req, nil, &InputUnusable{Why: "input file is missing its file ID"}
				}
				idStr := snap.FileID.String()
				req.Inputs[snap.Key] = append(req.Inputs[snap.Key], idStr)
				if _, loaded := req.InputArtifacts[idStr]; loaded {
					continue
				}
				f, err := s.file(ctx, b.OperationID, *snap.FileID)
				if errors.Is(err, ErrFileNotFound) {
					return req, nil, &InputUnusable{Why: fmt.Sprintf("input file %s was deleted", snap.FileID)}
				}
				if err != nil {
					return req, nil, fmt.Errorf("input file %s: %w", snap.FileID, err)
				}
				req.InputArtifacts[idStr] = protocol.BuildInputArtifact{
					Source:    protocol.BuildInputSourceFile,
					FileID:    idStr,
					Filename:  snap.Filename,
					Size:      snap.Size,
					SHA256:    snap.SHA256,
					MediaType: snap.MediaType,
					Platform:  snap.Platform,
					Metadata:  maps.Clone(map[string]any(snap.Metadata)),
					URL:       s.links.Sign(FilePath(b.BuildID, f.FileID), expires),
				}
				continue
			}
			idStr := snap.BuildID.String()
			req.Inputs[snap.Key] = append(req.Inputs[snap.Key], idStr)
			if _, loaded := req.InputArtifacts[idStr]; loaded {
				continue
			}
			src, err := s.repos.Builds.FindByBuildID(ctx, snap.BuildID)
			if repository.IsNotFound(err) {
				return req, nil, &InputUnusable{Why: fmt.Sprintf("input build %s was deleted", snap.BuildID)}
			}
			if err != nil {
				return req, nil, fmt.Errorf("input build %s: %w", snap.BuildID, err)
			}
			if src.OperationID != b.OperationID || src.State != models.BuildStateSucceeded || src.Artifact == nil || src.Artifact.Deleted {
				return req, nil, &InputUnusable{Why: fmt.Sprintf("input build %s no longer has an artifact", snap.BuildID)}
			}
			req.InputArtifacts[idStr] = protocol.BuildInputArtifact{
				Source:    protocol.BuildInputSourceBuild,
				BuildID:   idStr,
				Factory:   snap.ModuleName,
				Target:    snap.Target,
				Filename:  snap.Filename,
				Size:      snap.Size,
				SHA256:    snap.SHA256,
				MediaType: snap.MediaType,
				Format:    snap.Format,
				Platform:  snap.Platform,
				Traits:    slices.Clone(snap.Traits),
				Metadata:  maps.Clone(map[string]any(src.Artifact.Metadata)),
				URL:       s.links.Sign(InputPath(b.BuildID, src.BuildID), expires),
			}
		}
	}
	if len(b.FileIDs) > 0 {
		req.Files = make(map[string]protocol.BuildFile, len(b.FileIDs))
	}
	for _, id := range b.FileIDs {
		f, err := s.file(ctx, b.OperationID, id)
		if err != nil {
			return req, nil, fmt.Errorf("build file %s: %w", id, err)
		}
		pf := f.Protocol()
		pf.URL = s.links.Sign(FilePath(b.BuildID, f.FileID), expires)
		req.Files[pf.ID] = pf
	}
	var revs map[string]int64
	if len(b.CredentialIDs) > 0 {
		if s.creds == nil {
			return req, nil, &credentialrefs.Unusable{Why: "core resolves no credentials here"}
		}
		var err error
		if req.Credentials, revs, err = s.creds.Resolve(ctx, b.OperationID, b.CredentialIDs); err != nil {
			return req, nil, err
		}
	}
	req.Artifact = protocol.ArtifactUpload{UploadURL: s.links.Sign(ArtifactPath(b.BuildID), expires), MaxSize: s.cfg.ArtifactMaxSize}
	req.Sidecars = &protocol.ArtifactUpload{UploadURL: s.links.Sign(SidecarsUploadPath(b.BuildID), expires), MaxSize: s.cfg.ArtifactMaxSize}
	return req, revs, nil
}

// verifyAsync checks a received artifact in the background, once per build
// per process.
func (s *Service) verifyAsync(buildID uuid.UUID) {
	if _, busy := s.verifying.LoadOrStore(buildID, true); busy {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer s.verifying.Delete(buildID)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		s.verify(ctx, buildID)
	}()
}

// verify reads the uploaded artifact and compares it with what the factory
// reported. Only then does the build succeed and the minion exist.
func (s *Service) verify(ctx context.Context, buildID uuid.UUID) {
	b, err := s.repos.Builds.FindByBuildID(ctx, buildID)
	if err != nil || b.State != models.BuildStateBuilding || !b.ResultReceived || b.Artifact == nil {
		return
	}
	size, sum, err := s.digest(ctx, b.Artifact.ObjectKey, b.Artifact.Size)
	switch {
	case blob.IsNotFound(err):
		s.fail(ctx, b, models.BuildErrorArtifactMismatch, "the factory reported an artifact it did not upload")
		return
	case err != nil:
		if s.now().After(b.Deadline.Add(verifyGiveUp)) {
			s.fail(ctx, b, models.BuildErrorArtifactMismatch, "the artifact could not be read to check it")
			return
		}
		s.logger.Warn("check a build artifact; will retry", zap.String("build_id", buildID.String()), zap.Error(err))
		return
	case size != b.Artifact.Size:
		_ = s.store.Delete(ctx, b.Artifact.ObjectKey)
		s.fail(ctx, b, models.BuildErrorArtifactMismatch, fmt.Sprintf(
			"the stored artifact is %d bytes; the factory reported %d", size, b.Artifact.Size))
		return
	case sum != b.Artifact.SHA256:
		_ = s.store.Delete(ctx, b.Artifact.ObjectKey)
		s.fail(ctx, b, models.BuildErrorArtifactMismatch, fmt.Sprintf(
			"the stored artifact's SHA-256 is %s; the factory reported %s", sum, b.Artifact.SHA256))
		return
	}
	keptSidecars := make(map[string]bool, len(b.Sidecars))
	for _, sc := range b.Sidecars {
		keptSidecars[sc.Key] = true
		scSize, scSum, scErr := s.digest(ctx, sc.ObjectKey, sc.Size)
		switch {
		case blob.IsNotFound(scErr):
			_ = s.store.Delete(ctx, b.Artifact.ObjectKey)
			s.fail(ctx, b, models.BuildErrorSidecarMismatch, fmt.Sprintf("the factory reported sidecar %q it did not upload", sc.Key))
			return
		case scErr != nil:
			if s.now().After(b.Deadline.Add(verifyGiveUp)) {
				_ = s.store.Delete(ctx, b.Artifact.ObjectKey)
				s.fail(ctx, b, models.BuildErrorSidecarMismatch, fmt.Sprintf("sidecar %q could not be read to check it", sc.Key))
				return
			}
			s.logger.Warn("check a build sidecar; will retry", zap.String("build_id", buildID.String()), zap.String("key", sc.Key), zap.Error(scErr))
			return
		case scSize != sc.Size:
			_ = s.store.Delete(ctx, b.Artifact.ObjectKey)
			s.fail(ctx, b, models.BuildErrorSidecarMismatch, fmt.Sprintf(
				"the stored sidecar %q is %d bytes; the factory reported %d", sc.Key, scSize, sc.Size))
			return
		case scSum != sc.SHA256:
			_ = s.store.Delete(ctx, b.Artifact.ObjectKey)
			s.fail(ctx, b, models.BuildErrorSidecarMismatch, fmt.Sprintf(
				"the stored sidecar %q SHA-256 is %s; the factory reported %s", sc.Key, scSum, sc.SHA256))
			return
		}
	}
	ok, err := s.repos.Builds.Finish(ctx, buildID, []string{models.BuildStateBuilding},
		repository.BuildOutcome{State: models.BuildStateSucceeded, At: s.now()})
	if err != nil || !ok {
		return // cancelled meanwhile, or another core instance finished it
	}
	// Discard any sidecar uploads the factory did not report in result.sidecars.
	var extra []string
	for _, k := range b.UploadedSidecarKeys {
		if !keptSidecars[k] {
			extra = append(extra, k)
		}
	}
	s.deleteSidecarKeys(ctx, b.OperationID, b.BuildID, extra)
	if !b.IsBundle() {
		m := &models.Minion{
			BuildID: b.BuildID, OperationID: b.OperationID, ModuleName: b.ModuleName,
			Target: b.Target, Platform: b.Platform, Commands: b.Commands, CreatedBy: b.CreatedBy, CreatedAt: s.now(),
		}
		if err := s.repos.Minions.Insert(ctx, m); err != nil {
			s.logger.Error("record a built minion", zap.String("build_id", buildID.String()), zap.Error(err))
		}
	}
	s.logger.Info("build succeeded", zap.String("build_id", buildID.String()))
	s.onBuildFinished(buildID)
}

// digest reads an object of want bytes: its size and SHA-256. A larger one
// is not read past want plus one byte, nor at all when the store says it is
// larger, and comes back with no SHA-256: what the factory reports bounds
// what core reads.
func (s *Service) digest(ctx context.Context, key string, want int64) (int64, string, error) {
	r, info, err := s.store.Get(ctx, key)
	if err != nil {
		return 0, "", err
	}
	defer r.Close()
	if info.ContentLength > want {
		return info.ContentLength, "", nil
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(r, want+1))
	if err != nil {
		return 0, "", err
	}
	if n > want {
		return n, "", nil
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}
