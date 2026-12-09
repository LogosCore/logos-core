package resolver

import (
	"context"
	"sync"
)

// OpMemo keeps what one GraphQL operation read, by key, so fields that
// need the same thing read it once (a task's output for output, outputUtf8
// and outputDecodings; a session's output encoding for each of its tasks).
// Per operation, as the user memo: a subscription and MCP's calls have none
// and read each time.
type OpMemo struct {
	mu sync.Mutex
	m  map[string]*memoCell
}

type memoCell struct {
	once sync.Once
	v    any
	err  error
}

type opMemoKey struct{}

// WithOpMemo attaches an empty memo to ctx.
func WithOpMemo(ctx context.Context) context.Context {
	return context.WithValue(ctx, opMemoKey{}, &OpMemo{m: map[string]*memoCell{}})
}

// memoized is read()'s value for key: read once per operation.
func memoized[T any](ctx context.Context, key string, read func() (T, error)) (T, error) {
	memo, _ := ctx.Value(opMemoKey{}).(*OpMemo)
	if memo == nil {
		return read()
	}
	memo.mu.Lock()
	cell := memo.m[key]
	if cell == nil {
		cell = &memoCell{}
		memo.m[key] = cell
	}
	memo.mu.Unlock()
	cell.once.Do(func() { cell.v, cell.err = read() })
	v, _ := cell.v.(T)
	return v, cell.err
}
