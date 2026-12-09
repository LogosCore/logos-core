package resolver

import (
	"context"
	"errors"
	"testing"
)

// Within an operation a key is read once, its error too; without a memo
// every call reads.
func TestMemoized(t *testing.T) {
	reads := 0
	read := func() ([]byte, error) { reads++; return []byte("out"), nil }
	ctx := WithOpMemo(context.Background())
	for range 3 {
		if v, err := memoized(ctx, "out:1", read); err != nil || string(v) != "out" {
			t.Fatal(v, err)
		}
	}
	if reads != 1 {
		t.Fatalf("%d reads in one operation", reads)
	}
	failing := func() (string, error) { reads++; return "", errors.New("down") }
	if _, err := memoized(ctx, "enc:1", failing); err == nil {
		t.Fatal("no error")
	}
	if _, err := memoized(ctx, "enc:1", failing); err == nil || reads != 2 {
		t.Fatalf("the error read again: %d", reads)
	}
	_, _ = memoized(context.Background(), "out:1", read)
	_, _ = memoized(context.Background(), "out:1", read)
	if reads != 4 {
		t.Fatalf("without a memo: %d reads", reads)
	}
}
