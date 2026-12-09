package resolver

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/qiniu/qmgo"
)

// Each item goes on past one that fails, reported by its index and code;
// more than the most fails the whole call.
func TestBulkDo(t *testing.T) {
	made, errs, err := bulkDo(context.Background(), 4, 10, func(i int) (int, error) {
		switch i {
		case 1:
			return 0, apierr.BadInput("hostname is required")
		case 2:
			return 0, fmt.Errorf("failed to insert: %w", errors.New("socket closed"))
		}
		return i * 10, nil
	})
	if err != nil || len(made) != 2 || made[0] != 0 || made[1] != 30 || len(errs) != 2 {
		t.Fatalf("made %v errs %v err %v", made, errs, err)
	}
	if errs[0].Index != 1 || errs[0].Code != apierr.CodeBadInput || errs[0].Message != "hostname is required" {
		t.Errorf("first %+v", errs[0])
	}
	if errs[1].Index != 2 || errs[1].Code != apierr.CodeInternal || errs[1].Message == "failed to insert: socket closed" {
		t.Errorf("an internal one shows its text: %+v", errs[1])
	}
	if _, _, err := bulkDo(context.Background(), 11, 10, func(int) (int, error) { return 0, nil }); err == nil {
		t.Fatal("11 of 10 taken")
	}
	// A delete of a record that is not there is NOT_FOUND.
	del, err := bulkDelete(context.Background(), []string{"a", "b", "c"}, func(_ context.Context, id string) (bool, error) {
		switch id {
		case "b":
			return false, nil
		case "c":
			return false, fmt.Errorf("host not found: %w", qmgo.ErrNoSuchDocuments)
		}
		return true, nil
	})
	if err != nil || del.Deleted != 1 || len(del.Errors) != 2 || del.Errors[0].Code != apierr.CodeNotFound || del.Errors[1].Message != "host not found" {
		t.Fatalf("%+v %v", del, err)
	}
}
