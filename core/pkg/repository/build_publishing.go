package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/eventbus"
	"github.com/logoscore/logos-core/core/pkg/models"
)

// buildPublisher publishes build.changed for every write that changes what
// a client sees of a build (made, claimed, offered back, building, a plan,
// a step, its result, its end, its artifact gone, deleted): buildChanged
// streams it, so nothing polls. A log's growth is not one (buildLog's).
type buildPublisher struct {
	IBuildRepository
	bus eventbus.IEventBus
}

// NewBuildRepositoryPublishing wraps the build repository so its writes
// publish build.changed. A nil bus: as is.
func NewBuildRepositoryPublishing(inner IBuildRepository, bus eventbus.IEventBus) IBuildRepository {
	if bus == nil {
		return inner
	}
	return &buildPublisher{IBuildRepository: inner, bus: bus}
}

func (r *buildPublisher) publish(b *models.Build, deleted bool) {
	r.bus.Publish(eventbus.NewBuildChangedEvent(eventbus.BuildEventPayload{
		BuildID: b.BuildID.String(), OperationID: b.OperationID.String(), Deleted: deleted}))
}

// changed publishes for the build of id, read for its operation (once a
// write went: done true).
func (r *buildPublisher) changed(ctx context.Context, id uuid.UUID, done bool) {
	if !done {
		return
	}
	if b, err := r.IBuildRepository.FindByBuildID(ctx, id); err == nil && b != nil {
		r.publish(b, false)
	}
}

func (r *buildPublisher) Insert(ctx context.Context, b *models.Build) error {
	if err := r.IBuildRepository.Insert(ctx, b); err != nil {
		return err
	}
	r.publish(b, false)
	return nil
}

func (r *buildPublisher) SetDescription(ctx context.Context, id uuid.UUID, description string) error {
	err := r.IBuildRepository.SetDescription(ctx, id, description)
	r.changed(ctx, id, err == nil)
	return err
}

func (r *buildPublisher) SetNewSessionsDisabled(ctx context.Context, id uuid.UUID, disabled bool) error {
	err := r.IBuildRepository.SetNewSessionsDisabled(ctx, id, disabled)
	r.changed(ctx, id, err == nil)
	return err
}

func (r *buildPublisher) ClaimQueued(ctx context.Context, now, leaseUntil time.Time) (*models.Build, error) {
	b, err := r.IBuildRepository.ClaimQueued(ctx, now, leaseUntil)
	if err == nil && b != nil {
		r.publish(b, false)
	}
	return b, err
}

func (r *buildPublisher) ReleaseClaim(ctx context.Context, id uuid.UUID) error {
	err := r.IBuildRepository.ReleaseClaim(ctx, id)
	r.changed(ctx, id, err == nil)
	return err
}

func (r *buildPublisher) MarkBuilding(ctx context.Context, id uuid.UUID, instance, factoryVersion, schemaID string, deadline time.Time, artifactMaxSize int64, request string, at time.Time) (bool, error) {
	ok, err := r.IBuildRepository.MarkBuilding(ctx, id, instance, factoryVersion, schemaID, deadline, artifactMaxSize, request, at)
	r.changed(ctx, id, ok && err == nil)
	return ok, err
}

func (r *buildPublisher) Unoffer(ctx context.Context, id uuid.UUID, instance string, queueDeadline, leaseUntil time.Time) (bool, error) {
	ok, err := r.IBuildRepository.Unoffer(ctx, id, instance, queueDeadline, leaseUntil)
	r.changed(ctx, id, ok && err == nil)
	return ok, err
}

func (r *buildPublisher) SetPlan(ctx context.Context, id uuid.UUID, instance string, plan []models.BuildPlanStep) (bool, error) {
	ok, err := r.IBuildRepository.SetPlan(ctx, id, instance, plan)
	r.changed(ctx, id, ok && err == nil)
	return ok, err
}

func (r *buildPublisher) ReportStep(ctx context.Context, id uuid.UUID, instance, step, message string, at time.Time) (bool, error) {
	ok, err := r.IBuildRepository.ReportStep(ctx, id, instance, step, message, at)
	r.changed(ctx, id, ok && err == nil)
	return ok, err
}

func (r *buildPublisher) RecordResult(ctx context.Context, id uuid.UUID, instance string, artifact models.BuildArtifact, sidecars []models.BuildSidecar, warnings []string, log, searchText string, at time.Time) (bool, error) {
	ok, err := r.IBuildRepository.RecordResult(ctx, id, instance, artifact, sidecars, warnings, log, searchText, at)
	r.changed(ctx, id, ok && err == nil)
	return ok, err
}

func (r *buildPublisher) Finish(ctx context.Context, id uuid.UUID, from []string, out BuildOutcome) (bool, error) {
	ok, err := r.IBuildRepository.Finish(ctx, id, from, out)
	r.changed(ctx, id, ok && err == nil)
	return ok, err
}

func (r *buildPublisher) MarkArtifactDeleted(ctx context.Context, id uuid.UUID) error {
	err := r.IBuildRepository.MarkArtifactDeleted(ctx, id)
	r.changed(ctx, id, err == nil)
	return err
}

func (r *buildPublisher) Delete(ctx context.Context, id uuid.UUID) (bool, error) {
	// Read first: once deleted, its operation is not to be read.
	b, _ := r.IBuildRepository.FindByBuildID(ctx, id)
	ok, err := r.IBuildRepository.Delete(ctx, id)
	if ok && err == nil && b != nil {
		r.publish(b, true)
	}
	return ok, err
}
