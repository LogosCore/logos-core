package repository

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/pagination"
)

// A group's distribution records: newest first a page at a time with no row
// dropped or repeated at the seams, of one outcome, searched word by word
// over the file's name, the channel, the address and the details as
// path=value, case aside, of some files and some channels; the files and
// channels they name, each by its newest record, with its count;
// a file's moved to another group; a group's and an operation's deleted,
// others' untouched.
func TestIntegrationDistributionRecords(t *testing.T) {
	db := integrationDB(t)
	ctx := testCtx(t)
	repo := NewDistributionRecordRepository(db)
	if err := db.IndexSetupErr(); err != nil {
		t.Fatalf("record indexes: %v", err)
	}
	op, other := uuid.New(), uuid.New()
	group, second := uuid.New(), uuid.New()
	moved, setup := uuid.New(), uuid.New()
	clock := newSeedClock(time.Second)
	var want []string // newest first
	insert := func(r *models.DistributionRecord) {
		t.Helper()
		r.RecordID = uuid.New()
		if err := repo.Insert(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 7; i++ {
		r := &models.DistributionRecord{DefaultField: createdAt(clock.next()), OperationID: op, GroupID: group, FileID: uuid.New(),
			FileName: "setup.exe", Channel: "http-1", ChannelKind: "http", Outcome: models.DistributionGranted,
			Details: models.JSONMap{"headers": map[string]any{"user-agent": "curl/8.5.0"}, "method": "GET"}}
		switch i {
		case 0:
			r.FileID = setup
		case 1:
			// Renamed since: its newest record's name names it.
			r.FileID, r.FileName = setup, "Setup-v2.exe"
		case 2:
			// A refusal names no file.
			r.Outcome, r.Reason = models.DistributionRefused, models.RefusedUsedUp
			r.FileID, r.FileName = uuid.Nil, ""
			r.Address = "203.0.113.7"
		case 4:
			r.FileID, r.FileName = moved, "Agent.ZIP"
			r.Details = models.JSONMap{"path": "/tools/Mozilla-agent", "n": 3}
		}
		insert(r)
		want = append([]string{r.RecordID.String()}, want...)
	}
	// Two at one instant: the _id breaks the tie, and neither is lost.
	at := clock.next()
	for i := 0; i < 2; i++ {
		r := &models.DistributionRecord{DefaultField: createdAt(at), OperationID: op, GroupID: group,
			Channel: "tcp-1", Outcome: models.DistributionRefused, Reason: models.RefusedInactive}
		insert(r)
	}
	insert(&models.DistributionRecord{DefaultField: createdAt(clock.next()), OperationID: op, GroupID: second, FileID: uuid.New(), FileName: "setup.exe"})
	insert(&models.DistributionRecord{DefaultField: createdAt(clock.next()), OperationID: other, GroupID: uuid.New(), FileID: uuid.New(), FileName: "setup.exe"})

	ids := func(f DistributionRecordFilter) []string {
		t.Helper()
		var out []string
		var cursor *pagination.Cursor
		for page := 0; page < 10; page++ {
			list, err := repo.List(ctx, group, f, cursor, 3, true)
			if err != nil {
				t.Fatal(err)
			}
			for i := range list {
				out = append(out, list[i].RecordID.String())
			}
			if len(list) < 3 {
				return out
			}
			c, err := pagination.DecodeCursor(DistributionRecordCursor(&list[len(list)-1]))
			if err != nil {
				t.Fatal(err)
			}
			cursor = &c
		}
		t.Fatal("pages never end")
		return nil
	}
	all := ids(DistributionRecordFilter{})
	if len(all) != 9 || !slices.Equal(all[2:], want) {
		t.Fatalf("pages: %d records, the seeded ones in order %v", len(all), slices.Equal(all[2:], want))
	}
	if n, err := repo.Count(ctx, group, DistributionRecordFilter{}); err != nil || n != 9 {
		t.Fatalf("count %d, %v", n, err)
	}
	for name, c := range map[string]struct {
		f    DistributionRecordFilter
		want int
	}{
		"granted":             {DistributionRecordFilter{Outcome: models.DistributionGranted}, 6},
		"refused":             {DistributionRecordFilter{Outcome: models.DistributionRefused}, 3},
		"a file's name":       {DistributionRecordFilter{Search: "agent.zip"}, 1},
		"a channel":           {DistributionRecordFilter{Search: "tcp-1"}, 2},
		"an address":          {DistributionRecordFilter{Search: "203.0.113"}, 1},
		"a detail's value":    {DistributionRecordFilter{Search: "curl/8"}, 6},
		"a nested path=value": {DistributionRecordFilter{Search: "Headers.User-Agent=curl"}, 6},
		"every word":          {DistributionRecordFilter{Search: "  path=/tools   n=3 "}, 1},
		"a word none has":     {DistributionRecordFilter{Search: "method=GET nope"}, 0},
		"regexp as text":      {DistributionRecordFilter{Search: "curl/8.*"}, 0},
		"an outcome's word":   {DistributionRecordFilter{Search: "used_up"}, 1},
		"refused, searched":   {DistributionRecordFilter{Outcome: models.DistributionRefused, Search: "203.0"}, 1},
		"a file":              {DistributionRecordFilter{FileIDs: []uuid.UUID{setup}}, 2},
		"some files":          {DistributionRecordFilter{FileIDs: []uuid.UUID{setup, moved}}, 3},
		"a channel picked":    {DistributionRecordFilter{Channels: []string{"tcp-1"}}, 2},
		"some channels":       {DistributionRecordFilter{Channels: []string{"tcp-1", "http-1"}}, 9},
		"a channel, granted":  {DistributionRecordFilter{Channels: []string{"tcp-1"}, Outcome: models.DistributionGranted}, 0},
		"a file, a channel":   {DistributionRecordFilter{FileIDs: []uuid.UUID{setup}, Channels: []string{"tcp-1"}}, 0},
		"a file, searched":    {DistributionRecordFilter{FileIDs: []uuid.UUID{setup, moved}, Search: "n=3"}, 1},
	} {
		if got := ids(c.f); len(got) != c.want {
			t.Errorf("%s: %d records, want %d", name, len(got), c.want)
		}
		if n, err := repo.Count(ctx, group, c.f); err != nil || n != int64(c.want) {
			t.Errorf("%s: counted %d, %v", name, n, err)
		}
	}

	facets, err := repo.Facets(ctx, group)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, f := range facets.Files {
		files = append(files, fmt.Sprintf("%s:%d", f.FileName, f.Records))
	}
	// The refusals, of no file, none.
	if want := []string{"Setup-v2.exe:2", "Agent.ZIP:1", "setup.exe:1", "setup.exe:1", "setup.exe:1"}; !slices.Equal(files, want) ||
		facets.Files[0].FileID != setup || facets.Files[1].FileID != moved {
		t.Fatalf("file facets %v, want %v", files, want)
	}
	if want := []DistributionRecordChannelFacet{{Channel: "http-1", ChannelKind: "http", Records: 7}, {Channel: "tcp-1", Records: 2}}; !slices.Equal(facets.Channels, want) {
		t.Fatalf("channel facets %+v", facets.Channels)
	}
	if none, err := repo.Facets(ctx, uuid.New()); err != nil || len(none.Files) != 0 || len(none.Channels) != 0 || none.Files == nil || none.Channels == nil {
		t.Fatalf("a group with no records: %+v, %v", none, err)
	}

	if err := repo.MoveFile(ctx, moved, second); err != nil {
		t.Fatal(err)
	}
	if n, _ := repo.Count(ctx, second, DistributionRecordFilter{}); n != 2 {
		t.Fatalf("after the move, the second group has %d", n)
	}
	if err := repo.DeleteByGroupID(ctx, group); err != nil {
		t.Fatal(err)
	}
	if n, _ := repo.Count(ctx, group, DistributionRecordFilter{}); n != 0 {
		t.Fatalf("a deleted group kept %d", n)
	}
	if err := repo.DeleteByOperationID(ctx, op); err != nil {
		t.Fatal(err)
	}
	if n, _ := repo.Count(ctx, second, DistributionRecordFilter{}); n != 0 {
		t.Fatalf("a deleted operation's group kept %d", n)
	}
	if n, _ := db.Collection(distributionRecordCollection).Count(ctx, map[string]any{"operation_id": other}); n != 1 {
		t.Fatalf("another operation's records: %d", n)
	}
}
