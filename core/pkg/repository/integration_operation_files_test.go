package repository

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
	"go.mongodb.org/mongo-driver/mongo"
)

// An operation's files: newest first a page at a time with no row dropped or
// repeated at the seams, searched over name, type, SHA-256 and uploader,
// renamed, deleted one at a time and with their operation, others' untouched.
func TestIntegrationOperationFiles(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewOperationFileRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("file indexes: %v", err)
	}
	op, other := uuid.New(), uuid.New()
	clock := newSeedClock(time.Second)
	var want []string // newest first
	for i := 0; i < 7; i++ {
		f := &models.OperationFile{DefaultField: createdAt(clock.next()), FileID: uuid.New(), OperationID: op,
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
		f := &models.OperationFile{DefaultField: createdAt(at), FileID: uuid.New(), OperationID: op, Name: "twin.bin"}
		if err := repo.Insert(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	if err := repo.Insert(ctx, &models.OperationFile{DefaultField: createdAt(clock.next()), FileID: uuid.New(), OperationID: other,
		Name: "file-a.txt"}); err != nil {
		t.Fatal(err)
	}
	dup := &models.OperationFile{FileID: uuid.MustParse(want[0]), OperationID: op, Name: "again"}
	if err := repo.Insert(ctx, dup); !mongo.IsDuplicateKeyError(err) {
		t.Fatalf("a second record of one file: %v", err)
	}

	all := pageAll(t, 3, 9, func(cursor *pagination.Cursor, limit int64) ([]models.OperationFile, error) {
		return repo.List(ctx, op, OperationFileFilter{}, cursor, limit, true)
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
	if n, err := repo.Count(ctx, op, OperationFileFilter{}); err != nil || n != 9 {
		t.Fatalf("count: %d %v", n, err)
	}

	// Backward from the last file: the ones before it, in display order.
	last, err := pagination.DecodeCursor(OperationFileCursor(&all[len(all)-1]))
	if err != nil {
		t.Fatal(err)
	}
	back, err := repo.List(ctx, op, OperationFileFilter{}, &last, 2, false)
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
		n, err := repo.Count(ctx, op, OperationFileFilter{Search: tc.search})
		got, err2 := repo.List(ctx, op, OperationFileFilter{Search: tc.search}, nil, 20, true)
		if err != nil || err2 != nil || n != tc.n || int64(len(got)) != tc.n {
			t.Errorf("search %q: count %d, listed %d, want %d (%v %v)", tc.search, n, len(got), tc.n, err, err2)
		}
	}

	first := uuid.MustParse(want[0])
	renamed, err := repo.Rename(ctx, first, "renamed.txt")
	if err != nil || renamed.Name != "renamed.txt" || !renamed.UpdateAt.After(renamed.CreateAt) {
		t.Fatalf("rename: %+v %v", renamed, err)
	}
	if got, err := repo.FindByFileID(ctx, first); err != nil || got.Name != "renamed.txt" {
		t.Fatalf("renamed, read back: %+v %v", got, err)
	}
	if _, err := repo.Rename(ctx, uuid.New(), "x"); !IsNotFound(err) {
		t.Fatalf("rename a file that is not there: %v", err)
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
	if err != nil || len(ofOp) != 8 {
		t.Fatalf("the operation's ids: %d %v", len(ofOp), err)
	}
	if err := repo.DeleteByOperationID(ctx, op); err != nil {
		t.Fatal(err)
	}
	if n, _ := repo.Count(ctx, op, OperationFileFilter{}); n != 0 {
		t.Fatalf("%d left after the operation's delete", n)
	}
	if n, _ := repo.Count(ctx, other, OperationFileFilter{}); n != 1 {
		t.Fatalf("another operation's files: %d", n)
	}
}
