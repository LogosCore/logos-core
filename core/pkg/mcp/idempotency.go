package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"go.uber.org/zap"
)

// idempotencyTTL is how long a completed write can be replayed. A day covers
// any realistic retry — a network blip, a resumed conversation, a client that
// reconnects and re-sends — without keeping results around indefinitely.
const idempotencyTTL = 24 * time.Hour

// idempotent is implemented by write-tool argument structs that accept a
// caller-supplied key.
//
// Agents retry. Without this, one flaky connection turns into two tasks, two
// wiki pages, or two credential comments, and the operator has to work out
// which duplicate to delete. An interface rather than reflection so a write
// tool that forgets to offer a key is visible in the type, not at runtime.
type idempotent interface {
	idempotencyKey() string
}

// IdempotencyKey is embedded by write-tool argument structs. Embedding rather
// than repeating the field keeps the JSON name and the description identical
// across every tool that offers it.
type IdempotencyKey struct {
	// The wording is terse because it is repeated into the schema of every
	// write tool, and that schema is sent to the model on every turn. What an
	// agent needs is what to pass and why; the mechanism is not worth 23
	// copies of a sentence.
	Key string `json:"idempotency_key,omitempty" jsonschema:"Any unique string makes a retry safe."`
}

func (k IdempotencyKey) idempotencyKey() string { return k.Key }

// idempotencyCacheKey namespaces by agent key as well as tool, so two agents
// that happen to choose the same key do not read each other's results.
func idempotencyCacheKey(agentKeyID, tool, key string) string {
	return "mcp:idem:" + agentKeyID + ":" + tool + ":" + key
}

// idempotencyPending is what a key holds while its call runs: no encoded
// result can be it (they are JSON). idempotencyClaimTTL frees a key whose
// call never ended (the process stopped under it), as no tool runs that long.
const (
	idempotencyPending  = "\x00running"
	idempotencyClaimTTL = 15 * time.Minute
)

// claimOutcome is what claim decided about a keyed call.
type claimOutcome int

const (
	// claimRun: run the call. The key is held for it, when the cache is up.
	claimRun claimOutcome = iota
	// claimReplay: the call already ran; its result is returned instead.
	claimReplay
	// claimBusy: a call with this key is running now.
	claimBusy
	// claimMismatch: the key was used for a call with other arguments.
	claimMismatch
)

// fingerprintSep parts a stored entry's fingerprint from what it holds (the
// result, or idempotencyPending). Neither a hex fingerprint nor JSON has it.
const fingerprintSep = "\x1f"

// argsFingerprint is what a key remembers of the call it was used for: a hash
// of its arguments as decoded, so a retry matches and another call does not.
func argsFingerprint(args any) string {
	encoded, err := json.Marshal(args)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:16])
}

// claim decides whether a keyed call runs, and holds the key while it does.
//
// Looking only for a finished result, as this did before, left a gap the
// commonest retry falls into: a client that times out and sends again while
// the first call is still running found no result and ran the write a second
// time. Holding the key from the start closes it. A cache that cannot be
// reached lets the call run, as before: at-least-once, not a refusal.
//
// The key remembers the call's arguments (fp, argsFingerprint). A key reused
// for another call was answered with the first one's result: the second call
// was never made and the agent was told it had been. It is refused instead.
func (s *Server) claim(ctx context.Context, agentKeyID, tool, key, fp string) (string, claimOutcome) {
	if key == "" || s.deps.Cache == nil || !s.deps.Cache.IsEnabled() {
		return "", claimRun
	}
	cacheKey := idempotencyCacheKey(agentKeyID, tool, key)
	took, err := s.deps.Cache.SetNX(ctx, cacheKey, fp+fingerprintSep+idempotencyPending, idempotencyClaimTTL)
	if err != nil || took {
		return "", claimRun
	}
	stored, err := s.deps.Cache.Get(ctx, cacheKey)
	if err != nil || stored == "" {
		// Gone between the two reads: its holder failed and let it go.
		return "", claimRun
	}
	storedFP, payload, ok := strings.Cut(stored, fingerprintSep)
	if !ok {
		// An entry written before keys remembered their call.
		storedFP, payload = fp, stored
	}
	switch {
	case storedFP != fp:
		return "", claimMismatch
	case payload == idempotencyPending:
		return "", claimBusy
	}
	return payload, claimReplay
}

// unclaim lets a key go after its call failed, or returned what is not kept
// for replay, so a retry runs it again.
func (s *Server) unclaim(ctx context.Context, agentKeyID, tool, key string) {
	if key == "" || s.deps.Cache == nil || !s.deps.Cache.IsEnabled() {
		return
	}
	if err := s.deps.Cache.Del(ctx, idempotencyCacheKey(agentKeyID, tool, key)); err != nil {
		s.deps.Logger.Warn("mcp: failed to release an idempotency key",
			zap.String("tool", tool), zap.Error(err))
	}
}

// busyRefusal is what a retry reads while the call it repeats still runs.
const busyRefusal = "a call with this idempotency_key is still running. Wait for it, then send the same call " +
	"with the same key: it returns that call's result without running it again."

// mismatchRefusal is what a call reads whose key was used for another call.
const mismatchRefusal = "this idempotency_key was used for a different call (other arguments) in the last day, " +
	"so this one was not made. Use a new key for each new call; reuse one only to retry the same call."

// remember records a successful result so a retry can replay it.
//
// Best-effort: failing to record costs a duplicate on retry, which is bad, but
// failing the write the agent just made successfully would be worse.
func (s *Server) remember(ctx context.Context, agentKeyID, tool, key, fp, encoded string) {
	if key == "" || s.deps.Cache == nil || !s.deps.Cache.IsEnabled() {
		return
	}
	if err := s.deps.Cache.Set(ctx, idempotencyCacheKey(agentKeyID, tool, key), fp+fingerprintSep+encoded, idempotencyTTL); err != nil {
		s.deps.Logger.Warn("mcp: failed to record idempotency result",
			zap.String("tool", tool), zap.Error(err))
	}
}
