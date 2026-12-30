package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/logoscore/logos-golang-protocol/protocol"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/database"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"github.com/qiniu/qmgo"
	opts "github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Minion builds: build files, builds and minions. See
// models/build.go. A build's state only moves through compare-and-set updates
// on build_id + state, so concurrent core instances (and a cancel racing a
// result) never both win.

const (
	buildFileCollection = "build_files"
	buildCollection     = "builds"
	minionCollection    = "minions"
)

// --- build files ---------------------------------------------------------

// IBuildFileRepository stores build file metadata (the bytes are in the build
// bucket).
type IBuildFileRepository interface {
	Insert(ctx context.Context, f *models.BuildFile) error
	// FindByFileID returns one file; IsNotFound on a miss.
	FindByFileID(ctx context.Context, fileID uuid.UUID) (*models.BuildFile, error)
	// List returns an operation's files, newest first.
	List(ctx context.Context, operationID uuid.UUID) ([]models.BuildFile, error)
	// ListCreatedBefore returns files uploaded before cutoff, oldest first:
	// the sweeper's candidates.
	ListCreatedBefore(ctx context.Context, cutoff time.Time, limit int64) ([]models.BuildFile, error)
	Delete(ctx context.Context, fileID uuid.UUID) (bool, error)
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

type buildFileRepository struct{ coll database.Collection }

func NewBuildFileRepository(db database.Database) IBuildFileRepository {
	db.EnsureIndexes(context.Background(), buildFileCollection, []opts.IndexModel{
		{Key: []string{"file_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"operation_id", "-created_at"}},
		{Key: []string{"created_at"}},
	})
	return &buildFileRepository{coll: db.Collection(buildFileCollection)}
}

func (r *buildFileRepository) Insert(ctx context.Context, f *models.BuildFile) error {
	_, err := r.coll.InsertOne(ctx, f)
	return err
}

func (r *buildFileRepository) FindByFileID(ctx context.Context, fileID uuid.UUID) (*models.BuildFile, error) {
	var f models.BuildFile
	if err := r.coll.Find(ctx, bson.M{"file_id": fileID}).One(&f); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *buildFileRepository) List(ctx context.Context, operationID uuid.UUID) ([]models.BuildFile, error) {
	out := []models.BuildFile{}
	err := r.coll.Find(ctx, bson.M{"operation_id": operationID}).Sort("-created_at").All(&out)
	return out, err
}

func (r *buildFileRepository) ListCreatedBefore(ctx context.Context, cutoff time.Time, limit int64) ([]models.BuildFile, error) {
	out := []models.BuildFile{}
	q := r.coll.Find(ctx, bson.M{"created_at": bson.M{"$lt": cutoff}}).Sort("created_at")
	if limit > 0 {
		q = q.Limit(limit)
	}
	return out, q.All(&out)
}

func (r *buildFileRepository) Delete(ctx context.Context, fileID uuid.UUID) (bool, error) {
	err := r.coll.Remove(ctx, bson.M{"file_id": fileID})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return false, nil
	}
	return err == nil, err
}

func (r *buildFileRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}

// --- builds --------------------------------------------------------------

// BuildOutcome is what Finish records with a final state.
type BuildOutcome struct {
	State          string
	Error          *models.BuildError
	Artifact       *models.BuildArtifact
	Sidecars       []models.BuildSidecar
	Warnings       []string
	Log            string
	CancelledBy    *models.ModuleActor
	Instance       string
	FactoryVersion string
	SchemaID       string
	Request        string
	Inputs         []models.BuildInputSnapshot
	InputBuildIDs  []uuid.UUID
	ResultReceived bool
	ResultAt       *time.Time
	SearchText     string
	At             time.Time
}

// IBuildRepository stores builds. State changes are compare-and-set.
type IBuildRepository interface {
	Insert(ctx context.Context, b *models.Build) error
	// SetCredentialRevs records the revision of each credential that went
	// to the factory with the build, by id.
	SetCredentialRevs(ctx context.Context, buildID uuid.UUID, revs map[string]int64) error
	// SetDescription changes the operators' note on a build.
	SetDescription(ctx context.Context, buildID uuid.UUID, description string) error
	// SetNewSessionsDisabled turns opening new sessions from a build off or on.
	SetNewSessionsDisabled(ctx context.Context, buildID uuid.UUID, disabled bool) error
	// SetCrypto records the keys a factory made for a build of its own
	// suite (docs: Codecs, Keys), once: false when the build has keys
	// already.
	SetCrypto(ctx context.Context, buildID uuid.UUID, crypto protocol.BuildCrypto) (bool, error)
	// CountByCredentialID counts the builds a credential went into.
	CountByCredentialID(ctx context.Context, credentialID uuid.UUID) (int64, error)
	CountByCredentialIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int64, error)
	// FindByBuildID returns one build; IsNotFound on a miss.
	FindByBuildID(ctx context.Context, buildID uuid.UUID) (*models.Build, error)
	// FindOtherByPersistedSessionID returns another build in operationID that
	// references sessionID as its persisted session (excluding excludeBuildID);
	// IsNotFound when none exists.
	FindOtherByPersistedSessionID(ctx context.Context, operationID, sessionID, excludeBuildID uuid.UUID) (*models.Build, error)
	// List returns an operation's builds, newest first, at most limit (0:
	// all).
	List(ctx context.Context, operationID uuid.UUID, limit int64) ([]models.Build, error)
	// ListByInputBuildID returns an operation's builds whose inputs name
	// inputBuildID, newest first ("Bundled into").
	ListByInputBuildID(ctx context.Context, operationID, inputBuildID uuid.UUID) ([]models.Build, error)
	// ExistingBuildIDs returns which of ids still exist in operationID.
	ExistingBuildIDs(ctx context.Context, operationID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error)
	// IDsWithCommands are the ids of an operation's builds of factory
	// module that have one of commands.
	IDsWithCommands(ctx context.Context, operationID uuid.UUID, module string, commands []string) ([]uuid.UUID, error)
	// FindByOperationIDWithCursor returns a page of an operation's builds,
	// newest first: those filter lets through, past cursor, at most limit.
	FindByOperationIDWithCursor(ctx context.Context, operationID uuid.UUID, filter BuildFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.Build, error)
	// CountByOperationID counts an operation's builds filter lets through.
	CountByOperationID(ctx context.Context, operationID uuid.UUID, filter BuildFilter) (int64, error)
	// BackfillSearchText gives the builds stored without a search text one.
	BackfillSearchText(ctx context.Context) (int64, error)
	// ListUnfinished returns every queued or building build: the
	// scheduler's input.
	ListUnfinished(ctx context.Context) ([]models.Build, error)
	// ClaimQueued claims a queued build no other core instance holds, oldest
	// first, until leaseUntil. Nil when there is none.
	ClaimQueued(ctx context.Context, now, leaseUntil time.Time) (*models.Build, error)
	// ReleaseClaim ends a claim that placed the build nowhere.
	ReleaseClaim(ctx context.Context, buildID uuid.UUID) error
	// RenewLease extends lease_until on a BUILDING build (used by active recipe
	// orchestrators across multi-replica deployments). Returns false when the
	// build is no longer in BUILDING state (e.g. cancelled externally).
	RenewLease(ctx context.Context, buildID uuid.UUID, leaseUntil time.Time) (bool, error)
	// MarkBuilding moves a queued build to BUILDING on instance, with the
	// deadline and artifact max size of the request it is offered with, and
	// that request itself (the factory.build payload, as sent), and the id
	// of the instance's build schema (KeepBuildSchema). Core does it before
	// offering the build there, so a report the instance sends at once
	// already finds the build its own.
	MarkBuilding(ctx context.Context, buildID uuid.UUID, instance, factoryVersion, schemaID string, deadline time.Time, artifactMaxSize int64, request string, at time.Time) (bool, error)
	// Unoffer puts a build that instance did not take back in the queue,
	// claimed until leaseUntil, unless the instance already reported a
	// result. Its deadline is queueDeadline again: the one it had queued,
	// which an offer must not extend; the request offered goes with the
	// instance. False when it is no longer building there.
	Unoffer(ctx context.Context, buildID uuid.UUID, instance string, queueDeadline, leaseUntil time.Time) (bool, error)
	// SetPlan stores the factory's plan for the build while instance builds
	// it. False when it is not building there.
	SetPlan(ctx context.Context, buildID uuid.UUID, instance string, plan []models.BuildPlanStep) (bool, error)
	// ReportStep records that instance is on step (an id of the plan, a slug
	// without dots) at at: the step's first report time is kept, its message
	// replaced. False when the build is not building there.
	ReportStep(ctx context.Context, buildID uuid.UUID, instance, step, message string, at time.Time) (bool, error)
	// AddLog records a live log chunk of bytes of text that instance sent
	// while it builds the build: the build's log is live from then on.
	// It returns the bytes kept of the log, these with them; false when
	// the build is not building there.
	AddLog(ctx context.Context, buildID uuid.UUID, instance string, bytes int64) (int64, bool, error)
	// TrimmedLog records that the start of the build's live log went:
	// bytes of text, lines lines.
	TrimmedLog(ctx context.Context, buildID uuid.UUID, bytes, lines int64) error
	// AddUploadedSidecarKey records a sidecar key uploaded during a build so
	// unreported or aborted sidecar objects can be cleaned up.
	AddUploadedSidecarKey(ctx context.Context, buildID uuid.UUID, key string) error
	// RecordResult stores a succeeded result, received at at, whose artifact
	// and sidecars are still to be checked. False when the build is not
	// building on instance, or a result was already recorded. When searchText
	// is non-empty, search_text is updated alongside the artifact.
	RecordResult(ctx context.Context, buildID uuid.UUID, instance string, artifact models.BuildArtifact, sidecars []models.BuildSidecar, warnings []string, log, searchText string, at time.Time) (bool, error)
	// Finish moves a build in one of the from states to a final one. False
	// when it was in none of them.
	Finish(ctx context.Context, buildID uuid.UUID, from []string, out BuildOutcome) (bool, error)
	// MarkArtifactDeleted records that the artifact's bytes were removed.
	MarkArtifactDeleted(ctx context.Context, buildID uuid.UUID) error
	// CountFileReferences counts builds whose values name a build file.
	CountFileReferences(ctx context.Context, fileID uuid.UUID) (int64, error)
	// Delete removes one build; false when there was none.
	Delete(ctx context.Context, buildID uuid.UUID) (bool, error)
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

type buildRepository struct{ coll database.Collection }

func NewBuildRepository(db database.Database) IBuildRepository {
	db.EnsureIndexes(context.Background(), buildCollection, []opts.IndexModel{
		{Key: []string{"build_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		// -_id matches the list's tiebreak, so the index serves the sort.
		{Key: []string{"operation_id", "-created_at", "-_id"}},
		{Key: []string{"state", "created_at"}},
		{Key: []string{"file_ids"}},
		{Key: []string{"credential_ids"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"operation_id", "input_build_ids"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
		{Key: []string{"operation_id", "persisted_session_id"}, IndexOptions: new(options.IndexOptions).SetSparse(true)},
	})
	return &buildRepository{coll: db.Collection(buildCollection)}
}

var unfinishedStates = []string{models.BuildStateQueued, models.BuildStateBuilding}

func (r *buildRepository) Insert(ctx context.Context, b *models.Build) error {
	b.SearchText = models.BuildSearchText(b)
	_, err := r.coll.InsertOne(ctx, b)
	return err
}

func (r *buildRepository) SetDescription(ctx context.Context, buildID uuid.UUID, description string) error {
	return r.coll.UpdateOne(ctx, bson.M{"build_id": buildID}, bson.M{"$set": bson.M{"description": description}})
}

func (r *buildRepository) SetNewSessionsDisabled(ctx context.Context, buildID uuid.UUID, disabled bool) error {
	return r.coll.UpdateOne(ctx, bson.M{"build_id": buildID}, bson.M{"$set": bson.M{"new_sessions_disabled": disabled}})
}

func (r *buildRepository) SetCredentialRevs(ctx context.Context, buildID uuid.UUID, revs map[string]int64) error {
	if len(revs) == 0 {
		return nil
	}
	return r.coll.UpdateOne(ctx, bson.M{"build_id": buildID}, bson.M{"$set": bson.M{"credential_revs": revs}})
}

func (r *buildRepository) SetCrypto(ctx context.Context, buildID uuid.UUID, crypto protocol.BuildCrypto) (bool, error) {
	err := r.coll.UpdateOne(ctx, bson.M{"build_id": buildID, "crypto": bson.M{"$exists": false}}, bson.M{"$set": bson.M{"crypto": crypto}})
	if IsNotFound(err) {
		return false, nil
	}
	return err == nil, err
}

func (r *buildRepository) CountByCredentialID(ctx context.Context, credentialID uuid.UUID) (int64, error) {
	return r.coll.Count(ctx, bson.M{"credential_ids": credentialID})
}

// CountByCredentialIDs: CountByCredentialID for many, in one aggregation.
func (r *buildRepository) CountByCredentialIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int64, error) {
	return countByCredentialIDs(ctx, r.coll, ids)
}

// countByCredentialIDs counts, per credential of ids, the rows whose
// credential_ids name it: one aggregation for them all.
func countByCredentialIDs(ctx context.Context, coll database.Collection, ids []uuid.UUID) (map[uuid.UUID]int64, error) {
	out := make(map[uuid.UUID]int64, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	in := bson.M{"credential_ids": bson.M{"$in": ids}}
	var rows []struct {
		ID uuid.UUID `bson:"_id"`
		N  int64     `bson:"n"`
	}
	err := coll.Aggregate(ctx, bson.A{
		bson.M{"$match": in},
		bson.M{"$project": bson.M{"credential_ids": 1}},
		bson.M{"$unwind": "$credential_ids"},
		bson.M{"$match": in},
		bson.M{"$group": bson.M{"_id": "$credential_ids", "n": bson.M{"$sum": 1}}},
	}).All(&rows)
	for _, r := range rows {
		out[r.ID] = r.N
	}
	return out, err
}

func (r *buildRepository) FindByBuildID(ctx context.Context, buildID uuid.UUID) (*models.Build, error) {
	var b models.Build
	if err := r.coll.Find(ctx, bson.M{"build_id": buildID}).One(&b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *buildRepository) FindOtherByPersistedSessionID(ctx context.Context, operationID, sessionID, excludeBuildID uuid.UUID) (*models.Build, error) {
	var b models.Build
	err := r.coll.Find(ctx, bson.M{
		"operation_id":         operationID,
		"persisted_session_id": sessionID,
		"build_id":             bson.M{"$ne": excludeBuildID},
	}).One(&b)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *buildRepository) List(ctx context.Context, operationID uuid.UUID, limit int64) ([]models.Build, error) {
	out := []models.Build{}
	q := r.coll.Find(ctx, bson.M{"operation_id": operationID}).Sort("-created_at")
	if limit > 0 {
		q = q.Limit(limit)
	}
	return out, q.All(&out)
}

func (r *buildRepository) ListByInputBuildID(ctx context.Context, operationID, inputBuildID uuid.UUID) ([]models.Build, error) {
	out := []models.Build{}
	err := r.coll.Find(ctx, bson.M{"operation_id": operationID, "input_build_ids": inputBuildID}).Sort("-created_at").All(&out)
	return out, err
}

func (r *buildRepository) ExistingBuildIDs(ctx context.Context, operationID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	out := make(map[uuid.UUID]bool, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		BuildID uuid.UUID `bson:"build_id"`
	}
	err := r.coll.Find(ctx, bson.M{"operation_id": operationID, "build_id": bson.M{"$in": ids}}).
		Select(bson.M{"build_id": 1}).All(&rows)
	for _, row := range rows {
		out[row.BuildID] = true
	}
	return out, err
}

func (r *buildRepository) IDsWithCommands(ctx context.Context, operationID uuid.UUID, module string, commands []string) ([]uuid.UUID, error) {
	var rows []struct {
		BuildID uuid.UUID `bson:"build_id"`
	}
	err := r.coll.Find(ctx, bson.M{"operation_id": operationID, "module_name": module, "commands": bson.M{"$in": commands}}).
		Select(bson.M{"build_id": 1}).All(&rows)
	out := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		out[i] = row.BuildID
	}
	return out, err
}

func (r *buildRepository) ListUnfinished(ctx context.Context) ([]models.Build, error) {
	out := []models.Build{}
	err := r.coll.Find(ctx, bson.M{"state": bson.M{"$in": unfinishedStates}}).Sort("created_at").All(&out)
	return out, err
}

// BuildFilter narrows an operation's builds list. Search is the app's
// search (searchPattern) over what the Builds page shows of a build (factory,
// target, description, platform, state, factory instance, who started it, its
// plan's steps), its error and artifact name, the operators' notes on its
// connections, and its search text: its build id, values, commands and
// connections (models.BuildSearchText).
type BuildFilter struct {
	Search      string
	States      []string
	ModuleNames []string
	Targets     []string
	Platforms   []string
	Kinds       []string
	Formats     []string
	Traits      []string
}

// buildListSort orders the builds list: newest first.
var buildListSort = pagination.SortKey{Field: "created_at"}

// BuildCursor is a build's position in the builds list.
func BuildCursor(b *models.Build) string { return pagination.EncodeCursor(b.CreatedAt, b.Id) }

func buildListFilter(operationID uuid.UUID, f BuildFilter) bson.M {
	q := bson.M{"operation_id": operationID}
	if len(f.States) > 0 {
		q["state"] = bson.M{"$in": f.States}
	}
	if len(f.ModuleNames) > 0 {
		q["module_name"] = bson.M{"$in": f.ModuleNames}
	}
	if len(f.Targets) > 0 {
		q["target"] = bson.M{"$in": f.Targets}
	}
	if len(f.Platforms) > 0 {
		q["platform"] = bson.M{"$in": f.Platforms}
	}
	if len(f.Kinds) > 0 {
		wantMinion := slices.Contains(f.Kinds, protocol.BuildKindMinion)
		wantBundle := slices.Contains(f.Kinds, protocol.BuildKindBundle)
		switch {
		case wantMinion && !wantBundle:
			q["kind"] = bson.M{"$ne": protocol.BuildKindBundle}
		case wantBundle && !wantMinion:
			q["kind"] = protocol.BuildKindBundle
		case !wantMinion && !wantBundle:
			q["kind"] = bson.M{"$in": f.Kinds}
		}
	}
	if len(f.Formats) > 0 {
		q["artifact.format"] = bson.M{"$in": f.Formats}
	}
	if len(f.Traits) > 0 {
		q["artifact.traits"] = bson.M{"$all": f.Traits}
	}
	if f.Search != "" {
		rx := bson.M{"$regex": searchPattern(f.Search), "$options": "i"}
		or := bson.A{}
		for _, field := range []string{
			"description", "module_name", "target", "platform", "state", "instance", "created_by.name",
			"plan.label", "error.code", "error.message", "artifact.filename", "connection_descriptions", "search_text",
		} {
			or = append(or, bson.M{field: rx})
		}
		q["$or"] = or
	}
	return q
}

func (r *buildRepository) FindByOperationIDWithCursor(ctx context.Context, operationID uuid.UUID, filter BuildFilter, cursor *pagination.Cursor, limit int64, forward bool) ([]models.Build, error) {
	if err := buildListSort.ValidateCursor(cursor); err != nil {
		return nil, err
	}
	out := []models.Build{}
	err := r.coll.Find(ctx, pagination.ApplyCursorFilterKey(buildListFilter(operationID, filter), cursor, forward, buildListSort)).
		Sort(pagination.SortFieldsKey(forward, buildListSort)...).
		Limit(limit).
		All(&out)
	if !forward {
		slices.Reverse(out)
	}
	return out, err
}

func (r *buildRepository) CountByOperationID(ctx context.Context, operationID uuid.UUID, filter BuildFilter) (int64, error) {
	return r.coll.Count(ctx, buildListFilter(operationID, filter))
}

// BackfillSearchText gives the builds stored before builds had a search text
// one. Idempotent: it only reads builds without one.
func (r *buildRepository) BackfillSearchText(ctx context.Context) (int64, error) {
	var bs []models.Build
	if err := r.coll.Find(ctx, bson.M{"search_text": bson.M{"$exists": false}}).All(&bs); err != nil {
		return 0, fmt.Errorf("find builds without a search text: %w", err)
	}
	var n int64
	for i := range bs {
		ok, err := matched(r.coll.UpdateOne(ctx, bson.M{"_id": bs[i].Id, "search_text": bson.M{"$exists": false}},
			bson.M{"$set": bson.M{"search_text": models.BuildSearchText(&bs[i])}}))
		if err != nil {
			return n, fmt.Errorf("give build %s its search text: %w", bs[i].BuildID, err)
		}
		if ok {
			n++
		}
	}
	return n, nil
}

// claimFilter matches a queued build no live claim holds.
func claimFilter(now time.Time) bson.M {
	return bson.M{
		"state":          models.BuildStateQueued,
		"recipe_managed": bson.M{"$ne": true},
		"$or": []bson.M{
			{"lease_until": bson.M{"$exists": false}},
			{"lease_until": bson.M{"$lt": now}},
		},
	}
}

func (r *buildRepository) ClaimQueued(ctx context.Context, now, leaseUntil time.Time) (*models.Build, error) {
	var b models.Build
	err := r.coll.Find(ctx, claimFilter(now)).Sort("created_at").Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"lease_until": leaseUntil}},
		ReturnNew: true,
	}, &b)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *buildRepository) ReleaseClaim(ctx context.Context, buildID uuid.UUID) error {
	err := r.coll.UpdateOne(ctx, bson.M{"build_id": buildID, "state": models.BuildStateQueued},
		bson.M{"$unset": bson.M{"lease_until": ""}})
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return nil
	}
	return err
}

func (r *buildRepository) RenewLease(ctx context.Context, buildID uuid.UUID, leaseUntil time.Time) (bool, error) {
	return matched(r.coll.UpdateOne(ctx,
		bson.M{"build_id": buildID, "state": models.BuildStateBuilding},
		bson.M{"$set": bson.M{"lease_until": leaseUntil}}))
}

func (r *buildRepository) MarkBuilding(ctx context.Context, buildID uuid.UUID, instance, factoryVersion, schemaID string, deadline time.Time, artifactMaxSize int64, request string, at time.Time) (bool, error) {
	return matched(r.coll.UpdateOne(ctx,
		bson.M{"build_id": buildID, "state": models.BuildStateQueued},
		bson.M{
			"$set": bson.M{
				"state": models.BuildStateBuilding, "instance": instance, "factory_version": factoryVersion, "schema_id": schemaID,
				"deadline": deadline, "artifact_max_size": artifactMaxSize, "request": request, "started_at": at, "updateAt": at,
			},
			"$unset": bson.M{"lease_until": ""},
		}))
}

func (r *buildRepository) Unoffer(ctx context.Context, buildID uuid.UUID, instance string, queueDeadline, leaseUntil time.Time) (bool, error) {
	filter := buildingOn(buildID, instance)
	filter["result_received"] = bson.M{"$ne": true}
	return matched(r.coll.UpdateOne(ctx, filter, bson.M{
		"$set": bson.M{"state": models.BuildStateQueued, "deadline": queueDeadline, "lease_until": leaseUntil},
		"$unset": bson.M{"instance": "", "factory_version": "", "schema_id": "", "artifact_max_size": "", "request": "", "started_at": "",
			"plan": "", "step_reports": ""},
	}))
}

// buildingOn matches a build while instance builds it.
func buildingOn(buildID uuid.UUID, instance string) bson.M {
	return bson.M{"build_id": buildID, "state": models.BuildStateBuilding, "instance": instance}
}

func (r *buildRepository) SetPlan(ctx context.Context, buildID uuid.UUID, instance string, plan []models.BuildPlanStep) (bool, error) {
	return matched(r.coll.UpdateOne(ctx, buildingOn(buildID, instance), bson.M{"$set": bson.M{"plan": plan}}))
}

func (r *buildRepository) ReportStep(ctx context.Context, buildID uuid.UUID, instance, step, message string, at time.Time) (bool, error) {
	return matched(r.coll.UpdateOne(ctx, buildingOn(buildID, instance), reportStepUpdate(step, message, at)))
}

// reportStepUpdate is the update of ReportStep. Reports of different steps
// touch different keys, and $min keeps a step's first time whatever the
// order they arrive in.
func reportStepUpdate(step, message string, at time.Time) bson.M {
	key := "step_reports." + step
	u := bson.M{"$min": bson.M{key + ".started_at": at}}
	if message != "" {
		u["$set"] = bson.M{key + ".message": message}
	} else {
		u["$unset"] = bson.M{key + ".message": ""}
	}
	return u
}

func (r *buildRepository) AddLog(ctx context.Context, buildID uuid.UUID, instance string, bytes int64) (int64, bool, error) {
	var b models.Build
	err := r.coll.Find(ctx, buildingOn(buildID, instance)).Select(bson.M{"log_bytes": 1}).Apply(qmgo.Change{
		Update:    bson.M{"$set": bson.M{"log_streamed": true}, "$inc": bson.M{"log_bytes": bytes}},
		ReturnNew: true,
	}, &b)
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return b.LogBytes, true, nil
}

func (r *buildRepository) TrimmedLog(ctx context.Context, buildID uuid.UUID, bytes, lines int64) error {
	return r.coll.UpdateOne(ctx, bson.M{"build_id": buildID}, bson.M{"$inc": bson.M{"log_bytes": -bytes, "log_trimmed": lines}})
}

func (r *buildRepository) AddUploadedSidecarKey(ctx context.Context, buildID uuid.UUID, key string) error {
	return r.coll.UpdateOne(ctx, bson.M{"build_id": buildID}, bson.M{"$addToSet": bson.M{"uploaded_sidecar_keys": key}})
}

func (r *buildRepository) RecordResult(ctx context.Context, buildID uuid.UUID, instance string, artifact models.BuildArtifact, sidecars []models.BuildSidecar, warnings []string, log, searchText string, at time.Time) (bool, error) {
	filter := buildingOn(buildID, instance)
	filter["result_received"] = bson.M{"$ne": true}
	set := bson.M{"result_received": true, "result_at": at, "artifact": artifact, "log": log}
	if len(sidecars) > 0 {
		set["sidecars"] = sidecars
	}
	if len(warnings) > 0 {
		set["warnings"] = warnings
	}
	if searchText != "" {
		set["search_text"] = searchText
	}
	return matched(r.coll.UpdateOne(ctx, filter, bson.M{"$set": set}))
}

// finishUpdate is the update of Finish.
func finishUpdate(out BuildOutcome) bson.M {
	set := bson.M{"state": out.State, "finished_at": out.At, "updateAt": out.At}
	if out.Error != nil {
		set["error"] = out.Error
	}
	if out.Artifact != nil {
		set["artifact"] = out.Artifact
	}
	if len(out.Sidecars) > 0 {
		set["sidecars"] = out.Sidecars
	}
	if len(out.Warnings) > 0 {
		set["warnings"] = out.Warnings
	}
	if out.Log != "" {
		set["log"] = out.Log
	}
	if out.CancelledBy != nil {
		set["cancelled_by"] = out.CancelledBy
	}
	if out.Instance != "" {
		set["instance"] = out.Instance
	}
	if out.FactoryVersion != "" {
		set["factory_version"] = out.FactoryVersion
	}
	if out.SchemaID != "" {
		set["schema_id"] = out.SchemaID
	}
	if out.Request != "" {
		set["request"] = out.Request
	}
	if len(out.Inputs) > 0 {
		set["inputs"] = out.Inputs
	}
	if len(out.InputBuildIDs) > 0 {
		set["input_build_ids"] = out.InputBuildIDs
	}
	if out.ResultReceived {
		set["result_received"] = true
	}
	if out.ResultAt != nil {
		set["result_at"] = *out.ResultAt
	}
	if out.SearchText != "" {
		set["search_text"] = out.SearchText
	}
	return bson.M{"$set": set, "$unset": bson.M{"lease_until": ""}}
}

func (r *buildRepository) Finish(ctx context.Context, buildID uuid.UUID, from []string, out BuildOutcome) (bool, error) {
	return matched(r.coll.UpdateOne(ctx, bson.M{"build_id": buildID, "state": bson.M{"$in": from}}, finishUpdate(out)))
}

func (r *buildRepository) MarkArtifactDeleted(ctx context.Context, buildID uuid.UUID) error {
	return r.coll.UpdateOne(ctx, bson.M{"build_id": buildID}, bson.M{"$set": bson.M{"artifact.deleted": true}})
}

func (r *buildRepository) CountFileReferences(ctx context.Context, fileID uuid.UUID) (int64, error) {
	return r.coll.Find(ctx, bson.M{"file_ids": fileID}).Count()
}

func (r *buildRepository) Delete(ctx context.Context, buildID uuid.UUID) (bool, error) {
	return matched(r.coll.Remove(ctx, bson.M{"build_id": buildID}))
}

func (r *buildRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}

// matched turns qmgo's no-match error into false.
func matched(err error) (bool, error) {
	if errors.Is(err, qmgo.ErrNoSuchDocuments) {
		return false, nil
	}
	return err == nil, err
}

// --- minions -------------------------------------------------------------

// IMinionRepository stores minions.
type IMinionRepository interface {
	// Insert stores a minion; storing the same build id again is a no-op.
	Insert(ctx context.Context, m *models.Minion) error
	// List returns an operation's minions, newest first.
	List(ctx context.Context, operationID uuid.UUID) ([]models.Minion, error)
	// DeleteByBuildID removes the minion a build made, if any.
	DeleteByBuildID(ctx context.Context, buildID uuid.UUID) error
	DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error
}

type minionRepository struct{ coll database.Collection }

func NewMinionRepository(db database.Database) IMinionRepository {
	db.EnsureIndexes(context.Background(), minionCollection, []opts.IndexModel{
		{Key: []string{"build_id"}, IndexOptions: new(options.IndexOptions).SetUnique(true)},
		{Key: []string{"operation_id", "-created_at"}},
	})
	return &minionRepository{coll: db.Collection(minionCollection)}
}

func (r *minionRepository) Insert(ctx context.Context, m *models.Minion) error {
	_, err := r.coll.InsertOne(ctx, m)
	if mongo.IsDuplicateKeyError(err) {
		return nil
	}
	return err
}

func (r *minionRepository) List(ctx context.Context, operationID uuid.UUID) ([]models.Minion, error) {
	out := []models.Minion{}
	err := r.coll.Find(ctx, bson.M{"operation_id": operationID}).Sort("-created_at").All(&out)
	return out, err
}

func (r *minionRepository) DeleteByBuildID(ctx context.Context, buildID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"build_id": buildID})
	return err
}

func (r *minionRepository) DeleteByOperationID(ctx context.Context, operationID uuid.UUID) error {
	_, err := r.coll.RemoveAll(ctx, bson.M{"operation_id": operationID})
	return err
}
