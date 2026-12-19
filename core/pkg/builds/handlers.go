package builds

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/messaging"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
)

// The factory → core build operations, served on logos.core.rpc. A factory
// instance may only report the builds it is building: anything else is
// not_found, which tells it core no longer waits for that build.

// HandleProgress serves factory.build.progress.
func (s *Service) HandleProgress(ctx context.Context, req messaging.Envelope) (any, error) {
	var p protocol.BuildProgress
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return nil, rpcErr(protocol.CodeValidationFailed, "malformed progress payload")
	}
	if err := p.Validate(); err != nil {
		return nil, rpcErr(protocol.CodeValidationFailed, err.Error())
	}
	// Validate checked the build id is a UUIDv4.
	id := uuid.MustParse(p.BuildID)
	if step := s.recipeStep(id); step != nil {
		return s.handleRecipeProgress(ctx, step, req.Source.Instance, p)
	}
	ok, err := s.repos.Builds.ReportStep(ctx, id, req.Source.Instance, p.Step, p.Message, s.now())
	if err != nil {
		return nil, fmt.Errorf("record progress: %w", err)
	}
	if !ok {
		return nil, notWaiting(p.BuildID, req.Source.Instance)
	}
	return protocol.BuildProgressReply{BuildID: p.BuildID, Ack: true}, nil
}

// HandleResult serves factory.build.result. A failed result finishes the
// build at once; a succeeded one is recorded and its artifact checked in the
// background, so a large one never holds up the lifecycle calls that share
// this queue.
func (s *Service) HandleResult(ctx context.Context, req messaging.Envelope) (any, error) {
	var r protocol.BuildResult
	if err := json.Unmarshal(req.Payload, &r); err != nil {
		return nil, rpcErr(protocol.CodeValidationFailed, "malformed result payload")
	}
	if err := r.Validate(); err != nil {
		return nil, rpcErr(protocol.CodeValidationFailed, err.Error())
	}
	instance := req.Source.Instance
	id := uuid.MustParse(r.BuildID) // checked by Validate
	if step := s.recipeStep(id); step != nil {
		return s.handleRecipeResult(ctx, step, instance, r)
	}
	b, err := s.repos.Builds.FindByBuildID(ctx, id)
	if repository.IsNotFound(err) {
		return nil, notWaiting(r.BuildID, instance)
	}
	if err != nil {
		return nil, fmt.Errorf("load build: %w", err)
	}
	if b.Instance != instance {
		return nil, notWaiting(r.BuildID, instance)
	}
	recorded := protocol.BuildResultReply{BuildID: r.BuildID, Recorded: true}

	if b.State != models.BuildStateBuilding {
		// The same result again (the reply was lost) is answered the same
		// way; anything else came too late.
		if resultRecorded(b) {
			return recorded, nil
		}
		return nil, notWaiting(r.BuildID, instance)
	}

	if r.Status == protocol.BuildFailed {
		ok, err := s.repos.Builds.Finish(ctx, b.BuildID, []string{models.BuildStateBuilding}, repository.BuildOutcome{
			State: models.BuildStateFailed, Error: &models.BuildError{Code: r.Error.Code, Message: r.Error.Message},
			Warnings: r.Warnings, Log: resultLog(b, r), At: s.now(),
		})
		if err != nil {
			return nil, fmt.Errorf("record a failed build: %w", err)
		}
		if !ok {
			return nil, notWaiting(r.BuildID, instance)
		}
		s.logger.Info("build failed", zap.String("build_id", r.BuildID), zap.String("code", r.Error.Code), zap.String("reason", r.Error.Message))
		s.deleteAllBuildSidecars(ctx, b)
		s.onBuildFinished(b.BuildID)
		return recorded, nil
	}

	// Core refuses an upload over the limit (transfer.go); the factory's
	// word is checked against it too: an artifact over it is never read,
	// and never becomes a minion.
	limit := b.ArtifactMaxSize
	if limit <= 0 {
		limit = s.cfg.ArtifactMaxSize // offered before core kept the limit
	}
	if r.Artifact.Size > limit {
		if err := s.store.Delete(ctx, artifactKey(b.OperationID, b.BuildID)); err != nil {
			s.logger.Warn("delete an artifact over its limit", zap.String("build_id", r.BuildID), zap.Error(err))
		}
		s.deleteAllBuildSidecars(ctx, b)
		ok, err := s.repos.Builds.Finish(ctx, b.BuildID, []string{models.BuildStateBuilding}, repository.BuildOutcome{
			State: models.BuildStateFailed, Error: &models.BuildError{Code: models.BuildErrorArtifactTooLarge, Message: fmt.Sprintf(
				"the factory reported a %d-byte artifact; it was given a limit of %d bytes", r.Artifact.Size, limit)},
			Warnings: r.Warnings, Log: resultLog(b, r), At: s.now(),
		})
		if err != nil {
			return nil, fmt.Errorf("record a build over its artifact limit: %w", err)
		}
		if !ok {
			return nil, notWaiting(r.BuildID, instance)
		}
		s.logger.Info("build failed", zap.String("build_id", r.BuildID), zap.String("code", models.BuildErrorArtifactTooLarge))
		s.onBuildFinished(b.BuildID)
		return recorded, nil
	}

	var sidecars []models.BuildSidecar
	if len(r.Sidecars) > 0 {
		sidecars = make([]models.BuildSidecar, 0, len(r.Sidecars))
		for _, k := range slices.Sorted(maps.Keys(r.Sidecars)) {
			sc := r.Sidecars[k]
			if sc.Size > limit {
				_ = s.store.Delete(ctx, artifactKey(b.OperationID, b.BuildID))
				s.deleteAllBuildSidecars(ctx, b)
				ok, err := s.repos.Builds.Finish(ctx, b.BuildID, []string{models.BuildStateBuilding}, repository.BuildOutcome{
					State: models.BuildStateFailed, Error: &models.BuildError{Code: models.BuildErrorSidecarTooLarge, Message: fmt.Sprintf(
						"the factory reported a %d-byte sidecar %q; it was given a limit of %d bytes", sc.Size, k, limit)},
					Warnings: r.Warnings, Log: resultLog(b, r), At: s.now(),
				})
				if err != nil {
					return nil, fmt.Errorf("record a build over its sidecar limit: %w", err)
				}
				if !ok {
					return nil, notWaiting(r.BuildID, instance)
				}
				s.logger.Info("build failed", zap.String("build_id", r.BuildID), zap.String("code", models.BuildErrorSidecarTooLarge))
				s.onBuildFinished(b.BuildID)
				return recorded, nil
			}
			sidecars = append(sidecars, models.BuildSidecar{
				Key:       k,
				Filename:  sc.Filename,
				Size:      sc.Size,
				SHA256:    sc.SHA256,
				MediaType: sc.MediaType,
				ObjectKey: sidecarKey(b.OperationID, b.BuildID, k),
			})
		}
	}

	art := models.BuildArtifact{
		Filename: r.Artifact.Filename, Size: r.Artifact.Size, SHA256: r.Artifact.SHA256,
		MediaType: r.Artifact.MediaType, ObjectKey: artifactKey(b.OperationID, b.BuildID),
	}
	sc, err := s.registry.SessionSchemaOf(ctx, b)
	if err != nil {
		return nil, fmt.Errorf("load build schema: %w", err)
	}
	if sc != nil {
		if verr := protocol.ValidateBuildArtifact(sc.BuildSchema, b.Target, b.Platform, *r.Artifact); verr != nil {
			return nil, rpcErr(protocol.CodeValidationFailed, verr.Error())
		}
		if t, ok := sc.Target(b.Target); ok {
			art.Format = t.Format
			art.Platform = b.Platform
			if traits := sc.ResolveArtifactTraits(t, r.Artifact.Traits); len(traits) > 0 {
				art.Traits = traits
			}
			for _, f := range sc.PlatformMetadata(t, b.Platform) {
				if f.Type == protocol.FieldSecret {
					art.SecretKeys = append(art.SecretKeys, f.Key)
				}
			}
		}
	} else {
		art.Format = r.Artifact.Format
		art.Platform = cmp.Or(r.Artifact.Platform, b.Platform)
		if len(r.Artifact.Traits) > 0 {
			art.Traits = append([]string(nil), r.Artifact.Traits...)
		}
	}
	if len(r.Artifact.Metadata) > 0 {
		art.Metadata = models.JSONMap(maps.Clone(r.Artifact.Metadata))
	}
	bCopy := *b
	bCopy.Artifact = &art
	searchText := models.BuildSearchText(&bCopy)

	ok, err := s.repos.Builds.RecordResult(ctx, b.BuildID, instance, art, sidecars, r.Warnings, resultLog(b, r), searchText, s.now())
	if err != nil {
		return nil, fmt.Errorf("record a build result: %w", err)
	}
	if !ok && !b.ResultReceived {
		return nil, notWaiting(r.BuildID, instance)
	}
	s.verifyAsync(b.BuildID)
	return recorded, nil
}

// resultLog is the log of a result to keep: none when the factory sent its
// log live, which core has whole (the factory sends its last lines before
// the result); the result's otherwise, as a factory that does not send a
// live log has its output nowhere else.
func resultLog(b *models.Build, r protocol.BuildResult) string {
	if b.LogStreamed {
		return ""
	}
	return r.Log
}

// resultRecorded reports whether a finished build ended with its factory's
// result, rather than one of core's own reasons (timeout, a lost factory, a
// cancel).
func resultRecorded(b *models.Build) bool {
	switch b.State {
	case models.BuildStateSucceeded:
		return true
	case models.BuildStateFailed:
		if b.Error == nil {
			return false
		}
		switch b.Error.Code {
		case models.BuildErrorTimeout, models.BuildErrorFactoryLost, models.BuildErrorSchemaChanged, models.BuildErrorRefused:
			return false
		case models.BuildErrorArtifactMismatch, models.BuildErrorSidecarMismatch:
			return b.ResultReceived
		}
		return true // the factory's code, or artifact_too_large: core's verdict on its result
	}
	return false
}

func rpcErr(code, msg string) error { return &messaging.RPCError{Code: code, Message: msg} }

func notWaiting(buildID, instance string) error {
	return rpcErr(protocol.CodeNotFound, fmt.Sprintf("core does not wait for build %s from %s", buildID, instance))
}
