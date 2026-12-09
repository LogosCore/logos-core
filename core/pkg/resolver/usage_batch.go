package resolver

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/credentialrefs"
)

// UsageBatch lets a page of credentials read their usage together: the
// list registers its rows, and the first row whose usage is asked for
// fetches the page's (credentialrefs.UsageMany: four queries for them all,
// rather than four a row). Per operation, as the backlink counter.
type UsageBatch struct {
	mu   sync.Mutex
	byID map[uuid.UUID]*usagePage
}

type usagePage struct {
	ids   []uuid.UUID
	once  sync.Once
	usage map[uuid.UUID]credentialrefs.Usage
	err   error
}

type usageBatchKey struct{}

// NewUsageBatch is an empty batch, for one operation's context.
func NewUsageBatch() *UsageBatch { return &UsageBatch{byID: map[uuid.UUID]*usagePage{}} }

// WithUsageBatch attaches b to ctx.
func WithUsageBatch(ctx context.Context, b *UsageBatch) context.Context {
	return context.WithValue(ctx, usageBatchKey{}, b)
}

func usageBatchFrom(ctx context.Context) *UsageBatch {
	b, _ := ctx.Value(usageBatchKey{}).(*UsageBatch)
	return b
}

// register records a page's credentials to read together.
func (b *UsageBatch) register(ids []uuid.UUID) {
	if b == nil || len(ids) == 0 {
		return
	}
	p := &usagePage{ids: ids}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, id := range ids {
		b.byID[id] = p
	}
}

// usage is id's usage from its page's batch; ok false when no page holds it.
func (b *UsageBatch) usage(ctx context.Context, reader CredentialUsageReader, id uuid.UUID) (credentialrefs.Usage, bool, error) {
	if b == nil {
		return credentialrefs.Usage{}, false, nil
	}
	b.mu.Lock()
	p := b.byID[id]
	b.mu.Unlock()
	if p == nil {
		return credentialrefs.Usage{}, false, nil
	}
	p.once.Do(func() { p.usage, p.err = reader.UsageMany(ctx, p.ids) })
	return p.usage[id], true, p.err
}
