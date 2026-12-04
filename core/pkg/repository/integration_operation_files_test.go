package repository

import (
	"slices"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// A group's files: newest first a page at a time with no row dropped or
// repeated at the seams, searched over name, type, SHA-256 and uploader;
// the groups a search matches by their files; renamed, moved, marked
// deleted one at a time and a group at a time (then out of every read but
// FindByFileID and Marked), deleted, counted by group, and with their
// operation, others' untouched.
func TestIntegrationOperationFiles(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewOperationFileRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("file indexes: %v", err)
	}
	op, other := uuid.New(), uuid.New()
	group, second := uuid.New(), uuid.New()
	clock := newSeedClock(time.Second)
	var want []string // newest first
	for i := 0; i < 7; i++ {
		f := &models.OperationFile{DefaultField: createdAt(clock.next()), FileID: uuid.New(), OperationID: op, GroupID: group,
			Name: "file-" + string(rune('a'+i)) + ".txt", Size: int64(i), SHA256: "00" + string(rune('a'+i)) + "ff",
			ContentType: "text/plain; charset=utf-8", UploadedBy: models.ModuleActor{Type: "user", ID: "u-1", Name: "alice"}}
		if i == 3 {
			f.Name, f.ContentType, f.UploadedBy.Name = "Implant.EXE", "application/vnd.microsoft.portable-executable", "bob"
		}
		if err := repo.Insert(ctx, f); err != nil {
			t.Fatal(err)
		}
		want = append([]string{f.FileID.String()}, want...)
	}
	// Two at one instant: the _id breaks the tie, and neither is lost.
	at := clock.next()
	for i := 0; i < 2; i++ {
		f := &models.OperationFile{DefaultField: createdAt(at), FileID: uuid.New(), OperationID: op, GroupID: group, Name: "twin.bin", Size: 100}
		if err := repo.Insert(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	inSecond := &models.OperationFile{DefaultField: createdAt(clock.next()), FileID: uuid.New(), OperationID: op, GroupID: second,
		Name: "implant-config.json", Size: 1000}
	elsewhere := &models.OperationFile{DefaultField: createdAt(clock.next()), FileID: uuid.New(), OperationID: other, GroupID: uuid.New(),
		Name: "implant.exe"}
	for _, f := range []*models.OperationFile{inSecond, elsewhere} {
		if err := repo.Insert(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	dup := &models.OperationFile{FileID: uuid.MustParse(want[0]), OperationID: op, GroupID: group, Name: "again"}
	if err := repo.Insert(ctx, dup); !mongo.IsDuplicateKeyError(err) {
		t.Fatalf("a second record of one file: %v", err)
	}

	all := pageAll(t, 3, 9, func(cursor *pagination.Cursor, limit int64) ([]models.OperationFile, error) {
		return repo.List(ctx, group, OperationFileFilter{}, cursor, limit, true)
	}, OperationFileCursor)
	var ids []string
	for _, f := range all {
		ids = append(ids, f.FileID.String())
	}
	assertNoDuplicates(t, "files", ids)
	if len(ids) != 9 {
		t.Fatalf("%d files listed, want 9", len(ids))
	}
	assertSameOrder(t, "files", ids[2:], want)
	if n, err := repo.Count(ctx, group, OperationFileFilter{}); err != nil || n != 9 {
		t.Fatalf("count: %d %v", n, err)
	}

	// Backward from the last file: the ones before it, in display order.
	last, err := pagination.DecodeCursor(OperationFileCursor(&all[len(all)-1]))
	if err != nil {
		t.Fatal(err)
	}
	back, err := repo.List(ctx, group, OperationFileFilter{}, &last, 2, false)
	if err != nil || len(back) != 2 || back[0].FileID != all[len(all)-3].FileID || back[1].FileID != all[len(all)-2].FileID {
		t.Fatalf("backward: %v %v", back, err)
	}

	for _, tc := range []struct {
		search string
		n      int64
	}{
		{"implant", 1},             // name, case aside
		{"portable-executable", 1}, // type
		{"00cff", 1},               // SHA-256
		{"bob", 1},                 // who uploaded it
		{`"file"`, 6},              // a whole word
		{".txt", 6},                // regex characters taken as they are
		{"nothing like it", 0},
	} {
		n, err := repo.Count(ctx, group, OperationFileFilter{Search: tc.search})
		got, err2 := repo.List(ctx, group, OperationFileFilter{Search: tc.search}, nil, 20, true)
		if err != nil || err2 != nil || n != tc.n || int64(len(got)) != tc.n {
			t.Errorf("search %q: count %d, listed %d, want %d (%v %v)", tc.search, n, len(got), tc.n, err, err2)
		}
	}

	// The groups a search matches by their files: the operation's only.
	matching, err := repo.GroupIDsMatching(ctx, op, "implant")
	sortIDs(matching)
	wantGroups := []uuid.UUID{group, second}
	sortIDs(wantGroups)
	if err != nil || len(matching) != 2 || matching[0] != wantGroups[0] || matching[1] != wantGroups[1] {
		t.Fatalf("groups matching: %v %v", matching, err)
	}
	if got, err := repo.FilesOfGroups(ctx, []uuid.UUID{second}, 10); err != nil || len(got) != 1 || got[0].FileID != inSecond.FileID {
		t.Fatalf("files of a group: %v %v", got, err)
	}

	first := uuid.MustParse(want[0])
	renamed, err := repo.Rename(ctx, first, "renamed.txt")
	if err != nil || renamed.Name != "renamed.txt" || !renamed.UpdateAt.After(renamed.CreateAt) {
		t.Fatalf("rename: %+v %v", renamed, err)
	}
	if _, err := repo.Rename(ctx, uuid.New(), "x"); !IsNotFound(err) {
		t.Fatalf("rename a file that is not there: %v", err)
	}

	// Moved only from the group it is in.
	if ok, err := repo.Move(ctx, first, second, group); ok || err != nil {
		t.Fatalf("moved from a group it is not in: %v %v", ok, err)
	}
	if ok, err := repo.Move(ctx, first, group, second); !ok || err != nil {
		t.Fatalf("move: %v %v", ok, err)
	}
	if got, _ := repo.FindByFileID(ctx, first); got.GroupID != second {
		t.Fatalf("moved to %v", got.GroupID)
	}

	// Counted by group: what is not marked, its bytes summed.
	counts, err := repo.Counts(ctx)
	if err != nil || counts[group] != (OperationFileCount{Files: 8, Size: 0 + 1 + 2 + 3 + 4 + 5 + 200}) || counts[second] != (OperationFileCount{Files: 2, Size: 1000 + 6}) {
		t.Fatalf("counts: %+v %v", counts, err)
	}

	// Marked once: out of the lists, the searches, the counts and the
	// writes, still read by id and by the sweep.
	marked, ok, err := repo.Mark(ctx, first, time.Now().UTC())
	if !ok || err != nil || marked.FileID != first || marked.DeletedAt != nil {
		t.Fatalf("mark: %+v %v %v", marked, ok, err)
	}
	if _, ok, err := repo.Mark(ctx, first, time.Now().UTC()); ok || err != nil {
		t.Fatalf("marked twice: %v %v", ok, err)
	}
	if got, err := repo.FindByFileID(ctx, first); err != nil || got.DeletedAt == nil {
		t.Fatalf("a marked file by id: %+v %v", got, err)
	}
	if n, _ := repo.Count(ctx, second, OperationFileFilter{}); n != 1 {
		t.Fatalf("a marked file listed: %d", n)
	}
	if _, err := repo.Rename(ctx, first, "x"); !IsNotFound(err) {
		t.Fatalf("a marked file renamed: %v", err)
	}
	if ok, _ := repo.Move(ctx, first, second, group); ok {
		t.Fatal("a marked file moved")
	}
	if n, _ := repo.Records(ctx, second); n != 2 {
		t.Fatalf("records of a group, the marked too: %d", n)
	}

	// A group at a time: how many it marked.
	if n, err := repo.MarkGroup(ctx, group, time.Now().UTC()); err != nil || n != 8 {
		t.Fatalf("mark a group: %d %v", n, err)
	}
	if n, err := repo.MarkGroup(ctx, group, time.Now().UTC()); err != nil || n != 0 {
		t.Fatalf("mark a group again: %d %v", n, err)
	}
	if got, _ := repo.GroupIDsMatching(ctx, op, "implant"); len(got) != 1 || got[0] != second {
		t.Fatalf("marked files matched: %v", got)
	}
	if counts, _ := repo.Counts(ctx); counts[group].Files != 0 || counts[second].Files != 1 {
		t.Fatalf("marked files counted: %+v", counts)
	}
	sweep, err := repo.Marked(ctx, 100)
	if err != nil || len(sweep) != 9 {
		t.Fatalf("marked: %d %v", len(sweep), err)
	}
	if got, _ := repo.Marked(ctx, 4); len(got) != 4 {
		t.Fatalf("marked, a batch: %d", len(got))
	}

	if ok, err := repo.Delete(ctx, first); !ok || err != nil {
		t.Fatalf("delete: %v %v", ok, err)
	}
	if ok, err := repo.Delete(ctx, first); ok || err != nil {
		t.Fatalf("delete again: %v %v", ok, err)
	}
	if _, err := repo.FindByFileID(ctx, first); !IsNotFound(err) {
		t.Fatalf("a deleted file found: %v", err)
	}

	ofOp, err := repo.FileIDsByOperation(ctx, op)
	if err != nil || len(ofOp) != 9 {
		t.Fatalf("the operation's ids: %d %v", len(ofOp), err)
	}
	if err := repo.DeleteByOperationID(ctx, op); err != nil {
		t.Fatal(err)
	}
	if n, _ := repo.Records(ctx, second); n != 0 {
		t.Fatalf("%d left after the operation's delete", n)
	}
	if got, _ := repo.FindByFileID(ctx, elsewhere.FileID); got == nil {
		t.Fatal("another operation's file went")
	}
}

// A repair's reads: the files of no group (no group_id at all, as kept
// before files had groups, or the id of a group that is not there), and
// putting one in a group.
func TestIntegrationOperationFilesUngrouped(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewOperationFileRepository(db)
	op := uuid.New()
	before := uuid.New()
	if _, err := db.Collection(operationFileCollection).InsertOne(ctx, bson.M{"file_id": before, "operation_id": op, "name": "before.txt",
		"size": 3, "createAt": time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	lostGroup := uuid.New()
	lost := &models.OperationFile{FileID: uuid.New(), OperationID: op, GroupID: lostGroup, Name: "lost.bin"}
	grouped := &models.OperationFile{FileID: uuid.New(), OperationID: op, GroupID: uuid.New(), Name: "grouped.bin"}
	for _, f := range []*models.OperationFile{lost, grouped} {
		if err := repo.Insert(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	counts, err := repo.Counts(ctx)
	if err != nil || len(counts) != 2 || counts[lostGroup].Files != 1 {
		t.Fatalf("counts leave out a file of no group: %+v %v", counts, err)
	}
	got, err := repo.Ungrouped(ctx, []uuid.UUID{lostGroup})
	var names []string
	for _, f := range got {
		names = append(names, f.Name)
	}
	sort.Strings(names)
	if err != nil || len(names) != 2 || names[0] != "before.txt" || names[1] != "lost.bin" {
		t.Fatalf("ungrouped: %v %v", names, err)
	}
	if got, err := repo.Ungrouped(ctx, nil); err != nil || len(got) != 1 || got[0].FileID != before {
		t.Fatalf("no group_id: %v %v", got, err)
	}
	home := uuid.New()
	if err := repo.SetGroup(ctx, before, home); err != nil {
		t.Fatal(err)
	}
	if f, _ := repo.FindByFileID(ctx, before); f.GroupID != home {
		t.Fatalf("put in a group: %v", f.GroupID)
	}
}

// An operation's groups: newest first a page at a time, the deleting and
// the empty left out, searched by name or by what their files matched;
// counted in and out one write at a time (in, only while not deleting),
// removed only when empty, marked deleting once, renamed only before, and
// with their operation, others' untouched.
func TestIntegrationOperationFileGroups(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewOperationFileGroupRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("group indexes: %v", err)
	}
	op, other := uuid.New(), uuid.New()
	clock := newSeedClock(time.Second)
	var want []string // newest first
	var groups []*models.OperationFileGroup
	for i := 0; i < 6; i++ {
		g := &models.OperationFileGroup{DefaultField: createdAt(clock.next()), GroupID: uuid.New(), OperationID: op,
			Name: "group-" + string(rune('a'+i)), Files: 1, Size: int64(i)}
		if i == 2 {
			g.Name = "Loot / HOST-A"
		}
		if err := repo.Insert(ctx, g); err != nil {
			t.Fatal(err)
		}
		groups = append(groups, g)
		want = append([]string{g.GroupID.String()}, want...)
	}
	// Two at one instant: the _id breaks the tie.
	at := clock.next()
	for i := 0; i < 2; i++ {
		g := &models.OperationFileGroup{DefaultField: createdAt(at), GroupID: uuid.New(), OperationID: op, Name: "twin", Files: 2}
		if err := repo.Insert(ctx, g); err != nil {
			t.Fatal(err)
		}
	}
	empty := &models.OperationFileGroup{DefaultField: createdAt(clock.next()), GroupID: uuid.New(), OperationID: op, Name: "empty"}
	elsewhere := &models.OperationFileGroup{DefaultField: createdAt(clock.next()), GroupID: uuid.New(), OperationID: other, Name: "group-a", Files: 1}
	for _, g := range []*models.OperationFileGroup{empty, elsewhere} {
		if err := repo.Insert(ctx, g); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Insert(ctx, &models.OperationFileGroup{GroupID: groups[0].GroupID, OperationID: op}); !mongo.IsDuplicateKeyError(err) {
		t.Fatalf("a second record of one group: %v", err)
	}

	all := pageAll(t, 3, 8, func(cursor *pagination.Cursor, limit int64) ([]models.OperationFileGroup, error) {
		return repo.List(ctx, op, OperationFileGroupFilter{}, cursor, limit, true)
	}, OperationFileGroupCursor)
	var ids []string
	for _, g := range all {
		ids = append(ids, g.GroupID.String())
	}
	assertNoDuplicates(t, "groups", ids)
	if len(ids) != 8 {
		t.Fatalf("%d groups listed, want 8 (the empty left out)", len(ids))
	}
	assertSameOrder(t, "groups", ids[2:], want)
	if n, err := repo.Count(ctx, op, OperationFileGroupFilter{}); err != nil || n != 8 {
		t.Fatalf("count: %d %v", n, err)
	}
	last, err := pagination.DecodeCursor(OperationFileGroupCursor(&all[len(all)-1]))
	if err != nil {
		t.Fatal(err)
	}
	back, err := repo.List(ctx, op, OperationFileGroupFilter{}, &last, 2, false)
	if err != nil || len(back) != 2 || back[0].GroupID != all[len(all)-3].GroupID || back[1].GroupID != all[len(all)-2].GroupID {
		t.Fatalf("backward: %v %v", back, err)
	}

	for _, tc := range []struct {
		why    string
		filter OperationFileGroupFilter
		n      int64
	}{
		{"by name, case aside", OperationFileGroupFilter{Search: "host-a"}, 1},
		{"a slash taken as it is", OperationFileGroupFilter{Search: "loot /"}, 1},
		{"by its files", OperationFileGroupFilter{Search: "implant", Holding: []uuid.UUID{groups[4].GroupID, groups[5].GroupID}}, 2},
		{"either", OperationFileGroupFilter{Search: "host-a", Holding: []uuid.UUID{groups[4].GroupID}}, 2},
		{"another operation's held", OperationFileGroupFilter{Search: "zzz", Holding: []uuid.UUID{elsewhere.GroupID}}, 0},
		{"the empty held", OperationFileGroupFilter{Search: "zzz", Holding: []uuid.UUID{empty.GroupID}}, 0},
		{"nothing", OperationFileGroupFilter{Search: "nothing like it"}, 0},
	} {
		n, err := repo.Count(ctx, op, tc.filter)
		got, err2 := repo.List(ctx, op, tc.filter, nil, 20, true)
		if err != nil || err2 != nil || n != tc.n || int64(len(got)) != tc.n {
			t.Errorf("%s: count %d, listed %d, want %d (%v %v)", tc.why, n, len(got), tc.n, err, err2)
		}
	}

	g := groups[0]
	added, ok, err := repo.Add(ctx, g.GroupID, 2, 50)
	if !ok || err != nil || added.Files != 3 || added.Size != 50 || !added.UpdateAt.After(g.UpdateAt) {
		t.Fatalf("counted in: %+v %v %v", added, ok, err)
	}
	if out, ok, err := repo.Add(ctx, g.GroupID, -1, -20); !ok || err != nil || out.Files != 2 || out.Size != 30 {
		t.Fatalf("counted out: %+v %v %v", out, ok, err)
	}
	if _, ok, err := repo.Add(ctx, uuid.New(), 1, 1); ok || err != nil {
		t.Fatalf("a group that is not there: %v %v", ok, err)
	}
	if gone, err := repo.DeleteIfEmpty(ctx, g.GroupID); gone || err != nil {
		t.Fatalf("removed holding files: %v %v", gone, err)
	}
	renamed, err := repo.Rename(ctx, g.GroupID, "renamed")
	if err != nil || renamed.Name != "renamed" || renamed.Files != 2 {
		t.Fatalf("rename: %+v %v", renamed, err)
	}

	deleting, ok, err := repo.MarkDeleting(ctx, g.GroupID, time.Now().UTC())
	if !ok || err != nil || deleting.DeletingAt == nil {
		t.Fatalf("mark deleting: %+v %v %v", deleting, ok, err)
	}
	if _, ok, err := repo.MarkDeleting(ctx, g.GroupID, time.Now().UTC()); ok || err != nil {
		t.Fatalf("marked deleting twice: %v %v", ok, err)
	}
	if _, ok, _ := repo.Add(ctx, g.GroupID, 1, 1); ok {
		t.Fatal("counted into a deleting group")
	}
	if out, ok, err := repo.Add(ctx, g.GroupID, -2, 0); !ok || err != nil || out.Files != 0 {
		t.Fatalf("counted out of a deleting group: %+v %v %v", out, ok, err)
	}
	if _, err := repo.Rename(ctx, g.GroupID, "late"); !IsNotFound(err) {
		t.Fatalf("a deleting group renamed: %v", err)
	}
	if n, _ := repo.Count(ctx, op, OperationFileGroupFilter{}); n != 7 {
		t.Fatalf("a deleting group listed: %d", n)
	}
	if got, err := repo.Deleting(ctx); err != nil || len(got) != 1 || got[0].GroupID != g.GroupID {
		t.Fatalf("deleting: %v %v", got, err)
	}
	if got, err := repo.FindByGroupID(ctx, g.GroupID); err != nil || got.DeletingAt == nil {
		t.Fatalf("a deleting group by id: %+v %v", got, err)
	}
	if gone, err := repo.DeleteIfEmpty(ctx, g.GroupID); !gone || err != nil {
		t.Fatalf("remove an empty group: %v %v", gone, err)
	}
	if _, err := repo.FindByGroupID(ctx, g.GroupID); !IsNotFound(err) {
		t.Fatalf("a removed group found: %v", err)
	}
	if gone, err := repo.DeleteIfEmpty(ctx, g.GroupID); gone || err != nil {
		t.Fatalf("removed again: %v %v", gone, err)
	}

	if err := repo.SetCounts(ctx, groups[1].GroupID, 9, 99); err != nil {
		t.Fatal(err)
	}
	if got, _ := repo.FindByGroupID(ctx, groups[1].GroupID); got.Files != 9 || got.Size != 99 {
		t.Fatalf("set counts: %+v", got)
	}
	if err := repo.Delete(ctx, groups[1].GroupID); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, groups[1].GroupID); err != nil {
		t.Fatalf("delete one gone: %v", err)
	}
	everything, err := repo.All(ctx)
	if err != nil || len(everything) != 8 {
		t.Fatalf("all: %d %v", len(everything), err)
	}
	if err := repo.DeleteByOperationID(ctx, op); err != nil {
		t.Fatal(err)
	}
	if everything, _ := repo.All(ctx); len(everything) != 1 || everything[0].GroupID != elsewhere.GroupID {
		t.Fatalf("after the operation's delete: %v", everything)
	}
}

func sortIDs(ids []uuid.UUID) {
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })
}

// files are a strategy's files, none granted.
func files(ids ...uuid.UUID) []models.StrategyFile {
	out := make([]models.StrategyFile, len(ids))
	for i, id := range ids {
		out[i] = models.StrategyFile{FileID: id}
	}
	return out
}

// A group's distribution strategies: oldest first, counted, the ones that
// hold a file; changed while their revision holds (an end set, then taken
// off again), a file taken out of every one that holds it; deleted one at a
// time, by group and by operation; those of no group (kept before strategies
// had groups) removed; the groups and files that have any.
func TestIntegrationDistributionStrategies(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewDistributionStrategyRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("strategy indexes: %v", err)
	}
	op, other := uuid.New(), uuid.New()
	group, second, elsewhere := uuid.New(), uuid.New(), uuid.New()
	a, b, c, d := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	clock := newSeedClock(time.Second)
	var mine []uuid.UUID
	for i := 0; i < 3; i++ {
		s := &models.DistributionStrategy{DefaultField: createdAt(clock.next()), StrategyID: uuid.New(), GroupID: group, OperationID: op,
			Files: files(a, b)[:1+i%2], Rolling: models.RollingInTurn,
			AvailableDownloads: int64(i + 1), Active: i%2 == 0, CreatedBy: models.ModuleActor{Type: "user", ID: "u-1", Name: "alice"}}
		if err := repo.Insert(ctx, s); err != nil {
			t.Fatal(err)
		}
		mine = append(mine, s.StrategyID)
	}
	for _, s := range []*models.DistributionStrategy{
		{StrategyID: uuid.New(), GroupID: second, OperationID: op, Files: files(c), AvailableDownloads: 1},
		{StrategyID: uuid.New(), GroupID: elsewhere, OperationID: other, Files: files(d), AvailableDownloads: 1},
	} {
		if err := repo.Insert(ctx, s); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Insert(ctx, &models.DistributionStrategy{StrategyID: mine[0], GroupID: group}); !mongo.IsDuplicateKeyError(err) {
		t.Fatalf("a second record of one strategy: %v", err)
	}

	list, err := repo.ListByGroup(ctx, group)
	if err != nil || len(list) != 3 || list[0].StrategyID != mine[0] || list[2].StrategyID != mine[2] || list[0].AvailableDownloads != 1 || !list[0].Active ||
		len(list[1].Files) != 2 || list[1].Files[1].FileID != b || list[0].Rolling != models.RollingInTurn {
		t.Fatalf("a group's, oldest first: %+v %v", list, err)
	}
	if n, err := repo.CountByGroup(ctx, group); err != nil || n != 3 {
		t.Fatalf("count: %d %v", n, err)
	}
	if holding, err := repo.ListByFile(ctx, b); err != nil || len(holding) != 1 || holding[0].StrategyID != mine[1] {
		t.Fatalf("those holding b: %+v %v", holding, err)
	}

	until := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Millisecond)
	rules := []models.DistributionRule{{Path: "headers.user-agent", Op: models.RuleContains, Value: "Firefox"}, {Path: "headers.referer", Op: models.RuleMissing}}
	set := StrategySet{Files: []models.StrategyFile{{FileID: b, Grants: 3}, {FileID: c}}, Rolling: models.RollingSequential, PerFile: 4,
		Rules: rules, RulesMatch: models.RulesMatchAny,
		Channel: "dist-1", Params: models.JSONMap{"path": "/x", "n": 2}, AvailableDownloads: 7, Active: true, ActiveUntil: &until}
	updated, ok, err := repo.Update(ctx, mine[1], 0, set)
	if err != nil || !ok || updated.AvailableDownloads != 7 || !updated.Active || updated.ActiveUntil == nil || !updated.ActiveUntil.Equal(until) ||
		!updated.UpdateAt.After(updated.CreateAt) || updated.Channel != "dist-1" || updated.Params["path"] != "/x" || updated.Revision != 1 {
		t.Fatalf("update: %+v %v %v", updated, ok, err)
	}
	if len(updated.Files) != 2 || updated.Files[0] != (models.StrategyFile{FileID: b, Grants: 3}) || updated.Files[1].FileID != c ||
		updated.Rolling != models.RollingSequential || updated.PerFile != 4 {
		t.Fatalf("its files and rolling: %+v", updated)
	}
	if !slices.Equal(updated.Rules, rules) || updated.RulesMatch != models.RulesMatchAny {
		t.Fatalf("its rules: %+v %s", updated.Rules, updated.RulesMatch)
	}
	// A number's JSON form round-trips: float64, as the protocol reads it.
	if n, ok := updated.Params["n"].(float64); !ok || n != 2 {
		t.Fatalf("a number param: %#v", updated.Params["n"])
	}
	if _, ok, err := repo.Update(ctx, mine[1], 0, set); ok || err != nil {
		t.Fatalf("an update of a revision gone: %v %v", ok, err)
	}
	if again, ok, err := repo.Update(ctx, mine[1], 1, StrategySet{Channel: "dist-1", Files: files(b)}); err != nil || !ok || again.ActiveUntil != nil ||
		again.Active || again.AvailableDownloads != 0 || len(again.Params) != 0 || again.PerFile != 0 || again.Revision != 2 ||
		len(again.Rules) != 0 || again.RulesMatch != "" {
		t.Fatalf("its end taken off: %+v %v %v", again, ok, err)
	}
	if got, err := repo.FindByID(ctx, mine[1]); err != nil || got.ActiveUntil != nil {
		t.Fatalf("read back: %+v %v", got, err)
	}
	if _, ok, err := repo.Update(ctx, uuid.New(), 0, StrategySet{AvailableDownloads: 1, Active: true}); ok || err != nil {
		t.Fatalf("update one that is not there: %v %v", ok, err)
	}

	// a out of every one that holds it: theirs move, the others stay.
	if err := repo.RemoveFile(ctx, a); err != nil {
		t.Fatal(err)
	}
	for _, id := range []uuid.UUID{mine[0], mine[2]} {
		if got, _ := repo.FindByID(ctx, id); len(got.Files) != 0 || got.Revision != 1 {
			t.Fatalf("a removed from %v: %+v", id, got)
		}
	}
	if got, _ := repo.FindByID(ctx, mine[1]); len(got.Files) != 1 || got.Files[0].FileID != b || got.Revision != 2 {
		t.Fatalf("one without a: %+v", got)
	}

	if ok, err := repo.Delete(ctx, mine[0]); !ok || err != nil {
		t.Fatalf("delete: %v %v", ok, err)
	}
	if ok, err := repo.Delete(ctx, mine[0]); ok || err != nil {
		t.Fatalf("delete again: %v %v", ok, err)
	}
	ids, err := repo.FileIDs(ctx)
	sortIDs(ids)
	want := []uuid.UUID{b, c, d}
	sortIDs(want)
	if err != nil || len(ids) != 3 || ids[0] != want[0] || ids[1] != want[1] || ids[2] != want[2] {
		t.Fatalf("files in strategies: %v %v", ids, err)
	}
	ids, err = repo.GroupIDs(ctx)
	sortIDs(ids)
	want = []uuid.UUID{group, second, elsewhere}
	sortIDs(want)
	if err != nil || len(ids) != 3 || ids[0] != want[0] || ids[1] != want[1] || ids[2] != want[2] {
		t.Fatalf("groups with strategies: %v %v", ids, err)
	}
	if err := repo.DeleteByGroupID(ctx, group); err != nil {
		t.Fatal(err)
	}
	if n, _ := repo.CountByGroup(ctx, group); n != 0 {
		t.Fatalf("%d left of the group's", n)
	}
	if err := repo.DeleteByOperationID(ctx, op); err != nil {
		t.Fatal(err)
	}
	if ids, _ := repo.GroupIDs(ctx); len(ids) != 1 || ids[0] != elsewhere {
		t.Fatalf("after the operation's delete: %v", ids)
	}

	// One kept before strategies had groups: of one file, no group_id.
	if _, err := db.Collection(distributionStrategyCollection).InsertOne(ctx, bson.M{"strategy_id": uuid.New(), "file_id": uuid.New()}); err != nil {
		t.Fatal(err)
	}
	if n, err := repo.DeleteGroupless(ctx); n != 1 || err != nil {
		t.Fatalf("the groupless removed: %d %v", n, err)
	}
	if n, _ := repo.CountByGroup(ctx, elsewhere); n != 1 {
		t.Fatal("a grouped one removed with the groupless")
	}
}

// A strategy's downloads, taken one at a time by the instance it names for
// a file of it: only while it is on, before its end (none kept, none set
// since, or later), with one left and its revision the one read; each take
// counts the file's grant and moves the revision. The strategies naming an
// instance, and some by id.
func TestIntegrationDistributionStrategyTakes(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewDistributionStrategyRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("strategy indexes: %v", err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	mk := func(channel string, downloads int64, active bool, until *time.Time) uuid.UUID {
		d := &models.DistributionStrategy{StrategyID: uuid.New(), GroupID: uuid.New(), OperationID: uuid.New(), Channel: channel,
			Files: files(uuid.New(), uuid.New(), uuid.New()), AvailableDownloads: downloads, Active: active, ActiveUntil: until}
		if err := repo.Insert(ctx, d); err != nil {
			t.Fatal(err)
		}
		return d.StrategyID
	}
	noEnd := mk("dist-1", 2, true, nil)
	later := mk("dist-1", 1, true, &future)
	ended := mk("dist-1", 5, true, &past)
	off := mk("dist-1", 5, false, nil)
	none := mk("dist-1", 0, true, nil)
	elsewhere := mk("dist-2", 5, true, nil)
	// One whose end was set to none since: null, not absent.
	endless := mk("dist-1", 1, true, &future)
	if _, ok, err := repo.Update(ctx, endless, 0, StrategySet{Channel: "dist-1", Files: files(uuid.New()), AvailableDownloads: 1, Active: true}); err != nil || !ok {
		t.Fatal(ok, err)
	}

	// take takes a download of the strategy as it is now, for its file.
	take := func(id uuid.UUID, channel string, file int) (*models.DistributionStrategy, bool) {
		t.Helper()
		var revision int64
		if d, err := repo.FindByID(ctx, id); err == nil {
			revision = d.Revision
		}
		d, ok, err := repo.TakeDownload(ctx, id, channel, now, revision, file)
		if err != nil {
			t.Fatal(err)
		}
		return d, ok
	}
	if d, ok := take(noEnd, "dist-1", 2); !ok || d.AvailableDownloads != 1 || d.UpdateAt.Before(now) || d.Granted != 1 || d.Revision != 1 ||
		d.Files[2].Grants != 1 || d.Files[0].Grants != 0 {
		t.Fatalf("a take: %+v %v", d, ok)
	}
	if d, ok := take(noEnd, "dist-1", 0); !ok || d.AvailableDownloads != 0 || d.Granted != 2 || d.Files[0].Grants != 1 {
		t.Fatalf("the last one: %+v %v", d, ok)
	}
	if _, ok := take(noEnd, "dist-1", 0); ok {
		t.Fatal("a take past the last")
	}
	if _, ok := take(later, "dist-1", 0); !ok {
		t.Fatal("one before its end refused")
	}
	if _, ok := take(endless, "dist-1", 0); !ok {
		t.Fatal("one whose end was taken off refused")
	}
	for name, id := range map[string]uuid.UUID{"ended": ended, "off": off, "none left": none} {
		if _, ok := take(id, "dist-1", 0); ok {
			t.Errorf("%s: taken", name)
		}
	}
	if _, ok := take(elsewhere, "dist-1", 0); ok {
		t.Error("another instance's: taken")
	}
	if _, ok := take(uuid.New(), "dist-1", 0); ok {
		t.Error("one that is not there: taken")
	}
	if _, ok, err := repo.TakeDownload(ctx, elsewhere, "dist-2", now, 7, 0); ok || err != nil {
		t.Errorf("a revision not the one kept: %v %v", ok, err)
	}
	if got, _ := repo.FindByID(ctx, ended); got.AvailableDownloads != 5 || got.Revision != 0 {
		t.Errorf("a refused take changed it: %+v", got)
	}

	// Takes of one revision at once: one holds, the others pick again.
	race := mk("dist-1", 5, true, nil)
	var wg sync.WaitGroup
	var taken atomic.Int32
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, ok, err := repo.TakeDownload(ctx, race, "dist-1", now, 0, 1); err == nil && ok {
				taken.Add(1)
			}
		}()
	}
	wg.Wait()
	if got, _ := repo.FindByID(ctx, race); taken.Load() != 1 || got.AvailableDownloads != 4 || got.Files[1].Grants != 1 {
		t.Fatalf("one revision taken %d times: %+v", taken.Load(), got)
	}

	list, err := repo.ListByChannel(ctx, "dist-1")
	if err != nil || len(list) != 7 {
		t.Fatalf("dist-1's: %d %v", len(list), err)
	}
	for i := 1; i < len(list); i++ {
		if list[i-1].StrategyID.String() >= list[i].StrategyID.String() {
			t.Fatalf("not by id: %v then %v", list[i-1].StrategyID, list[i].StrategyID)
		}
	}
	if list, err := repo.ListByChannel(ctx, "dist-2"); err != nil || len(list) != 1 || list[0].StrategyID != elsewhere {
		t.Fatalf("dist-2's: %v %v", list, err)
	}
	got, err := repo.FindByIDs(ctx, []uuid.UUID{off, elsewhere, uuid.New()})
	if err != nil || len(got) != 2 {
		t.Fatalf("by ids: %v %v", got, err)
	}
	if got, err := repo.FindByIDs(ctx, nil); err != nil || len(got) != 0 {
		t.Fatalf("by no ids: %v %v", got, err)
	}
}
