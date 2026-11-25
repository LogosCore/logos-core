package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"go.mongodb.org/mongo-driver/bson"
)

// Core's records of what it keeps in the object store, summed by purpose,
// operation and kind: a file kept, or coming (its bytes so far); a
// recording's video once converted, else its parts; a build's files and an
// artifact not deleted; the wiki's attachments not deleted; every skill
// version. What holds no object is left out: a minion file that failed, a
// recording a retention cleanup took, an artifact an operator deleted, an
// attachment deleted, a build with none.
func TestIntegrationStorageUsage(t *testing.T) {
	db := integrationDB(t)
	ctx := context.Background()
	opA, opB := uuid.New(), uuid.New()
	now := time.Now().UTC()
	insert := func(collection string, docs ...any) {
		for _, d := range docs {
			if _, err := db.Collection(collection).InsertOne(ctx, d); err != nil {
				t.Fatalf("%s: %v", collection, err)
			}
		}
	}
	file := func(op uuid.UUID, kind, state string, received int64) *models.MinionFile {
		return &models.MinionFile{FileID: uuid.New(), OperationID: op, SessionID: uuid.New(), Kind: kind, State: state,
			Total: received, Received: received, Xfer: uuid.New().NodeID()}
	}
	coming := file(opA, "", models.MinionFileReceiving, 30)
	coming.Total = 1000
	insert(minionFileCollection,
		file(opA, "", models.MinionFileComplete, 100), coming,
		file(opA, models.MinionFileKindScreenshot, models.MinionFileComplete, 50),
		file(opB, models.MinionFileKindTask, models.MinionFileComplete, 7),
		file(opA, "", models.MinionFileFailed, 999), file(opA, "", models.MinionFileCancelled, 999))
	insert(recordingCollection,
		&models.Recording{RecordingID: uuid.New(), OperationID: opB, Front: "rdp", Size: 500},
		&models.Recording{RecordingID: uuid.New(), OperationID: opB, Front: "vnc", Size: 900, Video: "done", VideoSize: 200},
		&models.Recording{RecordingID: uuid.New(), OperationID: opB, Front: "terminal", Size: 40},
		&models.Recording{RecordingID: uuid.New(), OperationID: opB, Front: "rdp", Size: 9999, CleanedAt: &now})
	insert(buildFileCollection, &models.BuildFile{FileID: uuid.New(), OperationID: opA, Size: 11})
	insert(buildCollection,
		&models.Build{BuildID: uuid.New(), OperationID: opA, Artifact: &models.BuildArtifact{Size: 1000, ObjectKey: "artifacts/a"}},
		&models.Build{BuildID: uuid.New(), OperationID: opA, Artifact: &models.BuildArtifact{Size: 999, ObjectKey: "artifacts/b", Deleted: true}},
		&models.Build{BuildID: uuid.New(), OperationID: opA})
	insert(wikiImageCollection,
		&models.WikiImage{ImageID: uuid.New(), OperationID: opB, SizeBytes: 5},
		&models.WikiImage{ImageID: uuid.New(), OperationID: opB, SizeBytes: 6, DeletedAt: &now})
	insert(wikiFileCollection, &models.WikiFile{FileID: uuid.New(), OperationID: opB, SizeBytes: 8})
	insert(operationFileCollection,
		&models.OperationFile{FileID: uuid.New(), OperationID: opA, Size: 12},
		&models.OperationFile{FileID: uuid.New(), OperationID: opA, Size: 30})
	insert(skillVersionCollection,
		&models.SkillVersion{SkillID: uuid.New(), SizeBytes: 70, ObjectKey: "skills/a"},
		&models.SkillVersion{SkillID: uuid.New(), SizeBytes: 30, ObjectKey: "skills/b"})

	rows, err := NewStorageUsageRepository(db).Usage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][2]int64{}
	for _, r := range rows {
		op := "none"
		switch r.OperationID {
		case opA:
			op = "A"
		case opB:
			op = "B"
		}
		got[fmt.Sprintf("%s/%s/%s", r.Purpose, r.Kind, op)] = [2]int64{r.Objects, r.Bytes}
	}
	want := map[string][2]int64{
		"minion_files/download/A":   {2, 130},
		"minion_files/screenshot/A": {1, 50},
		"minion_files/upload/B":     {1, 7},
		"recordings/desktop/B":      {2, 700},
		"recordings/terminal/B":     {1, 40},
		"builds/file/A":             {1, 11},
		"builds/artifact/A":         {1, 1000},
		"wiki_images/image/B":       {1, 5},
		"wiki_files/file/B":         {1, 8},
		"operation_files/file/A":    {2, 42},
		"skills/version/none":       {2, 100},
	}
	if len(got) != len(want) {
		t.Errorf("rows %v, want %v", got, want)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: %v, want %v (all: %v)", k, got[k], w, got)
		}
	}
}

// One action of a kind for a bucket runs at a time; ended, it may run again.
// Those a stopped core left running end failed; the list is the latest
// first, a page at a time.
func TestIntegrationStorageActions(t *testing.T) {
	db := integrationDB(t)
	repo := NewStorageActionRepository(db)
	ctx := context.Background()
	if err := db.IndexSetupErr(); err != nil {
		t.Fatal(err)
	}
	mk := func(action, bucket string) *models.StorageAction {
		return &models.StorageAction{ActionID: uuid.New(), Action: action, Bucket: bucket, Status: models.StorageActionRunning,
			Actor: models.ModuleActor{Type: "user", ID: "u", Name: "alice"}, StartedAt: time.Now().UTC()}
	}
	reclaim := mk(models.StorageActionReclaim, "")
	if err := repo.Insert(ctx, reclaim); err != nil {
		t.Fatal(err)
	}
	if err := repo.Insert(ctx, mk(models.StorageActionReclaim, "")); !errors.Is(err, ErrStorageActionRunning) {
		t.Fatalf("a second reclaim while one runs: %v", err)
	}
	growA, growB := mk(models.StorageActionGrow, "a"), mk(models.StorageActionGrow, "b")
	if err := repo.Insert(ctx, growA); err != nil {
		t.Fatal(err)
	}
	if err := repo.Insert(ctx, growB); err != nil {
		t.Fatalf("a grow of another bucket: %v", err)
	}
	ended, err := repo.Finish(ctx, reclaim.ActionID, models.StorageActionSucceeded, "", 42, 0, time.Now().UTC())
	if err != nil || ended.Status != models.StorageActionSucceeded || ended.Freed != 42 || ended.FinishedAt == nil {
		t.Fatalf("finished %+v %v", ended, err)
	}
	if _, err := repo.Finish(ctx, reclaim.ActionID, models.StorageActionFailed, "again", 0, 0, time.Now().UTC()); !IsNotFound(err) {
		t.Fatalf("an action ended twice: %v", err)
	}
	if err := repo.Insert(ctx, mk(models.StorageActionReclaim, "")); err != nil {
		t.Fatalf("a reclaim after the last ended: %v", err)
	}
	left, err := repo.EndRunning(ctx, "core stopped before it ended", time.Now().UTC())
	if err != nil || len(left) != 3 || left[0].Status != models.StorageActionRunning {
		t.Fatalf("ended %d running: %+v %v", len(left), left, err)
	}

	page, err := repo.FindWithCursor(ctx, nil, 3, true)
	if err != nil || len(page) != 3 || page[0].Action != models.StorageActionReclaim || page[0].Status != models.StorageActionFailed ||
		page[0].Err != "core stopped before it ended" {
		t.Fatalf("first page %+v %v", page, err)
	}
	c, _ := pagination.DecodeCursor(StorageActionCursor(&page[2]))
	rest, err := repo.FindWithCursor(ctx, &c, 3, true)
	if err != nil || len(rest) != 1 || rest[0].ActionID != reclaim.ActionID {
		t.Fatalf("the page after %+v %v", rest, err)
	}
	if total, err := repo.Count(ctx); err != nil || total != 4 {
		t.Fatalf("count %d %v", total, err)
	}
}

// A cleanup's progress is kept while it runs; the latest cleanup an actor
// ran is found by its actor, not another's.
func TestIntegrationStorageCleanupActions(t *testing.T) {
	db := integrationDB(t)
	repo := NewStorageActionRepository(db)
	ctx := context.Background()
	t0 := time.Now().UTC().Truncate(time.Millisecond)
	cleanup := func(actor models.ModuleActor, at time.Time) *models.StorageAction {
		a := &models.StorageAction{ActionID: uuid.New(), Action: models.StorageActionCleanup, Bucket: "desktop-recordings", Actor: actor,
			Status: models.StorageActionRunning, StartedAt: at, OlderThanDays: 30}
		if err := repo.Insert(ctx, a); err != nil {
			t.Fatal(err)
		}
		return a
	}
	if last, err := repo.Last(ctx, models.StorageActionCleanup, models.RetentionActor); last != nil || err != nil {
		t.Fatalf("none yet: %+v %v", last, err)
	}
	first := cleanup(models.RetentionActor, t0)
	if err := repo.Progress(ctx, first.ActionID, models.StorageActionProgress{Step: "taking recordings", StepAt: &t0, Recordings: 7,
		Bytes: 700}); err != nil {
		t.Fatal(err)
	}
	if got, err := repo.Get(ctx, first.ActionID); err != nil || got.Step != "taking recordings" || got.StepAt == nil || got.Recordings != 7 {
		t.Fatalf("in progress %+v %v", got, err)
	}
	finished, err := repo.Finish(ctx, first.ActionID, models.StorageActionSucceeded, "", 0, 0, t0)
	if err != nil || finished.Step != "" || finished.StepAt != nil || finished.Recordings != 7 {
		t.Fatalf("finished %+v %v", finished, err)
	}
	if err := repo.Progress(ctx, first.ActionID, models.StorageActionProgress{Recordings: 8, Bytes: 800}); !IsNotFound(err) {
		t.Errorf("progress of one ended: %v", err)
	}
	alice := cleanup(models.ModuleActor{Type: "user", ID: "u1", Name: "alice"}, t0.Add(time.Hour))
	last, err := repo.Last(ctx, models.StorageActionCleanup, models.RetentionActor)
	if err != nil || last == nil || last.ActionID != first.ActionID || last.Recordings != 7 || last.Bytes != 700 || last.OlderThanDays != 30 {
		t.Fatalf("the policy's last %+v %v", last, err)
	}
	if last, _ := repo.Last(ctx, models.StorageActionCleanup, alice.Actor); last == nil || last.ActionID != alice.ActionID {
		t.Fatalf("alice's last %+v", last)
	}
	if last, _ := repo.Last(ctx, models.StorageActionReclaim, models.RetentionActor); last != nil {
		t.Fatalf("a reclaim by the policy %+v", last)
	}
}

// The retention policy: off at 30 days before anyone set it; set, it reads
// back as set; set again, it is replaced.
func TestIntegrationStorageRetention(t *testing.T) {
	db := integrationDB(t)
	repo := NewStorageRetentionRepository(db)
	ctx := context.Background()
	if err := db.IndexSetupErr(); err != nil {
		t.Fatal(err)
	}
	if p, err := repo.Get(ctx); err != nil || p.Enabled || p.OlderThanDays != models.DefaultRetentionDays || p.UpdatedAt != nil {
		t.Fatalf("before anyone set it %+v %v", p, err)
	}
	at := time.Now().UTC().Truncate(time.Millisecond)
	by := models.ModuleActor{Type: "user", ID: "u1", Name: "alice"}
	if err := repo.Set(ctx, models.StorageRetention{Enabled: true, OlderThanDays: 45, UpdatedAt: &at, UpdatedBy: &by}); err != nil {
		t.Fatal(err)
	}
	if p, err := repo.Get(ctx); err != nil || !p.Enabled || p.OlderThanDays != 45 || !p.UpdatedAt.Equal(at) || *p.UpdatedBy != by {
		t.Fatalf("set %+v %v", p, err)
	}
	if err := repo.Set(ctx, models.StorageRetention{OlderThanDays: 60, UpdatedAt: &at, UpdatedBy: &by}); err != nil {
		t.Fatal(err)
	}
	if p, _ := repo.Get(ctx); p.Enabled || p.OlderThanDays != 60 {
		t.Fatalf("set again %+v", p)
	}
	if n, err := db.Collection(storageRetentionCollection).Find(ctx, bson.M{}).Count(); err != nil || n != 1 {
		t.Fatalf("%d documents %v", n, err)
	}
}

// A running reclaim or cleanup is asked to stop once (the first who asked
// is kept), one that ended or a grow is not; a reclaim's volumes are kept
// with its progress; a reclaim says whether it paused SeaweedFS's own
// vacuum, until it says it resumed it.
func TestIntegrationStorageCancelAndVolumes(t *testing.T) {
	db := integrationDB(t)
	repo := NewStorageActionRepository(db)
	ctx := context.Background()
	at := time.Now().UTC().Truncate(time.Millisecond)
	alice, bob := models.ModuleActor{Type: "user", ID: "u1", Name: "alice"}, models.ModuleActor{Type: "user", ID: "u2", Name: "bob"}
	reclaim := &models.StorageAction{ActionID: uuid.New(), Action: models.StorageActionReclaim, Status: models.StorageActionRunning,
		Actor: alice, StartedAt: at}
	grow := &models.StorageAction{ActionID: uuid.New(), Action: models.StorageActionGrow, Bucket: "b", Status: models.StorageActionRunning,
		Actor: alice, StartedAt: at}
	for _, a := range []*models.StorageAction{reclaim, grow} {
		if err := repo.Insert(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	vols := []models.StorageReclaimVolume{
		{ID: 37, Bucket: "minion-files", Server: "volume:8080", Size: 100, Deleted: 40, State: models.ReclaimVolumeCompacted, Freed: 40,
			StartedAt: &at, FinishedAt: &at},
		{ID: 39, Server: "volume:8080", Size: 50, Deleted: 10, State: models.ReclaimVolumeWaiting},
	}
	if err := repo.Progress(ctx, reclaim.ActionID, models.StorageActionProgress{Step: "compacting volume 39", StepAt: &at, Freed: 40,
		ReclaimVolumes: vols}); err != nil {
		t.Fatal(err)
	}
	if err := repo.SetVacuumPaused(ctx, reclaim.ActionID, true); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(ctx, reclaim.ActionID)
	if err != nil || got.Freed != 40 || len(got.ReclaimVolumes) != 2 || !got.VacuumPaused {
		t.Fatalf("its progress %+v %v", got, err)
	}
	if v := got.ReclaimVolumes[0]; v.ID != 37 || v.Bucket != "minion-files" || v.Server != "volume:8080" || v.Size != 100 || v.Deleted != 40 ||
		v.State != models.ReclaimVolumeCompacted || v.Freed != 40 || !v.StartedAt.Equal(at) || !v.FinishedAt.Equal(at) {
		t.Fatalf("its first volume %+v", v)
	}
	if v := got.ReclaimVolumes[1]; v.ID != 39 || v.Bucket != "" || v.State != models.ReclaimVolumeWaiting || v.StartedAt != nil {
		t.Fatalf("its second volume %+v", v)
	}
	if paused, err := repo.VacuumPaused(ctx); err != nil || len(paused) != 1 || paused[0].ActionID != reclaim.ActionID {
		t.Fatalf("paused %+v %v", paused, err)
	}

	asked, err := repo.RequestCancel(ctx, reclaim.ActionID, bob, at)
	if err != nil || asked.CancelRequestedAt == nil || !asked.CancelRequestedAt.Equal(at) || *asked.CancelledBy != bob {
		t.Fatalf("asked %+v %v", asked, err)
	}
	if again, err := repo.RequestCancel(ctx, reclaim.ActionID, alice, at.Add(time.Minute)); err != nil || *again.CancelledBy != bob ||
		!again.CancelRequestedAt.Equal(at) {
		t.Fatalf("asked again %+v %v", again, err)
	}
	if _, err := repo.RequestCancel(ctx, grow.ActionID, bob, at); !errors.Is(err, ErrStorageActionNotCancellable) {
		t.Fatalf("a grow: %v", err)
	}
	if _, err := repo.Finish(ctx, reclaim.ActionID, models.StorageActionCancelled, "", 40, 0, at); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.RequestCancel(ctx, reclaim.ActionID, bob, at); !errors.Is(err, ErrStorageActionNotRunning) {
		t.Fatalf("one ended: %v", err)
	}
	if _, err := repo.RequestCancel(ctx, uuid.New(), bob, at); !IsNotFound(err) {
		t.Fatalf("none: %v", err)
	}
	if _, err := repo.Get(ctx, uuid.New()); !IsNotFound(err) {
		t.Fatalf("get none: %v", err)
	}
	if err := repo.SetVacuumPaused(ctx, reclaim.ActionID, false); err != nil {
		t.Fatal(err)
	}
	if paused, _ := repo.VacuumPaused(ctx); len(paused) != 0 {
		t.Fatalf("resumed, still paused %+v", paused)
	}
	if got, _ := repo.Get(ctx, reclaim.ActionID); got.Status != models.StorageActionCancelled || got.VacuumPaused || *got.CancelledBy != bob {
		t.Fatalf("ended %+v", got)
	}
}
