package middleware

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/apierr"
	"github.com/logoscore/logos-core/core/pkg/auth"
	"github.com/logoscore/logos-core/core/pkg/cache"
	"github.com/logoscore/logos-core/core/pkg/logger"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/ratelimit"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"github.com/logoscore/logos-golang-protocol/protocol"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// APIKeyAuthFlag is the gin.Context key set by AuthN when a request was
// authenticated via API key (rather than the JWT cookie). The CSRF middleware
// consults this to skip CSRF enforcement — API key callers are scripts, not
// browsers, so there's no cookie surface to defend.
const APIKeyAuthFlag = "apiKeyAuth"

// APIKeyIDKey and APIKeyReadOnlyKey are the gin.Context keys holding the
// request's personal API key: its key id, and whether it is read-only.
const (
	APIKeyIDKey       = "apiKeyID"
	APIKeyReadOnlyKey = "apiKeyReadOnly"
)

// AgentAuthFlag is the gin.Context key set by AuthN when a request was
// authenticated via a delegated agent key. Like API keys, agent callers are
// not browsers, so CSRF does not apply. Unlike API keys, agent callers are
// confined to the MCP endpoint — see RequireHuman.
const AgentAuthFlag = "agentAuth"

// AgentInfoKey is the gin.Context key holding the *models.AgentKey the request
// authenticated with. The MCP layer reads it to resolve scope; nothing else
// should need it.
const AgentInfoKey = "agentKey"

// DAVBasicUserAuthFlag marks a WebDAV request authenticated via HTTP Basic
// username + local account password.
const DAVBasicUserAuthFlag = "davBasicUserAuth"

const (
	davPasswordMemoTTL   = 60 * time.Second
	davLoginWindow       = 15 * time.Minute
	davLoginFailsPerUser = 10
	davLoginFailsPerAddr = 30
)

// touchDebounceTTL caps last_used_at write frequency to once per minute per
// key. Cache key is per-key_id; a SET-with-TTL returning "already exists"
// suppresses the write.
const touchDebounceTTL = 60 * time.Second

// agentAuthCacheTTL bounds how long a resolved (agent key, owner) pair is
// reused without going back to Mongo. Key changes evict immediately through
// repository.NewAgentKeyRepositoryWithAuthCache; this TTL is the backstop for
// changes to the owner (deactivation, role edits), which reach agent traffic
// within this window.
const agentAuthCacheTTL = 30 * time.Second

// AuthN returns middleware that authenticates the request via either:
//
//   - Authorization: Bearer lgs_... (API key) — resolves to the owning user,
//     loads roles from the user record, bypasses CSRF;
//   - Authorization: Bearer lga_... (agent key) — resolves to the owning user
//     too, but additionally carries the key's scope so downstream layers can
//     narrow authority below the owner's;
//   - access_token cookie (JWT) — existing behavior, delegated to JWTAuth.
//
// Programmatic auth fails closed: a malformed `lgs_`/`lga_` token or a
// disabled/missing key returns 401 immediately without falling back to cookie
// auth. This avoids the "I sent the wrong key and got logged in as my browser
// session" foot-gun.
//
// apiKeyPerMinute is how many requests a personal API key makes a minute at
// most (<= 0: no limit); past it, 429 with Retry-After until the minute ends.
func AuthN(
	provider auth.IAuthProvider,
	apiKeys repository.IAPIKeyRepository,
	agentKeys repository.IAgentKeyRepository,
	users repository.IUserRepository,
	c cache.Cache,
	apiKeyPerMinute int,
) gin.HandlerFunc {
	jwtNext := JWTAuth(provider)
	keyWindow := ratelimit.Window{Cache: c, Prefix: "apikey", Length: time.Minute}

	return func(ctx *gin.Context) {
		if HasFactoryTaskAuth(ctx) || HasDAVBasicUserAuth(ctx) {
			ctx.Next()
			return
		}
		header := ctx.GetHeader("Authorization")
		if strings.HasPrefix(header, "Bearer ") {
			raw := strings.TrimPrefix(header, "Bearer ")
			if strings.HasPrefix(raw, protocol.FactoryTaskTokenPrefix) {
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
				return
			}
			if strings.HasPrefix(raw, auth.APIKeyPrefix) {
				authenticateAPIKey(ctx, raw, apiKeys, users, c, keyWindow, apiKeyPerMinute)
				return
			}
			if strings.HasPrefix(raw, auth.AgentKeyPrefix) {
				authenticateAgentKey(ctx, raw, agentKeys, users, c)
				return
			}
		}
		jwtNext(ctx)
	}
}

func authenticateAPIKey(
	ctx *gin.Context,
	raw string,
	apiKeys repository.IAPIKeyRepository,
	users repository.IUserRepository,
	c cache.Cache,
	window ratelimit.Window,
	perMinute int,
) {
	log := logger.From(ctx.Request.Context())

	keyID, secretHash, ok := auth.ParseAPIKey(raw)
	if !ok {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return
	}

	// One cache read stands in for the two Mongo reads (the key, its owner)
	// on every request; the secret is compared each time all the same. Every
	// change to the key or its owner evicts the entry (the repositories'
	// evictors), the TTL is a backstop.
	entry, cached := readAPIKeyAuthCache(ctx.Request.Context(), c, keyID)
	if !cached {
		k, err := apiKeys.FindByKeyID(ctx.Request.Context(), keyID)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		u, err := users.FindByID(ctx.Request.Context(), k.UserID)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		entry = repository.NewAPIKeyAuthEntry(k, u)
		writeAuthCache(ctx.Request.Context(), c, repository.APIKeyAuthCacheKey(keyID), entry)
	}
	key, user := entry.Key, entry.User

	// Constant-time hash compare — both sides are hex strings of identical
	// length, so a length mismatch here means a corrupted DB row, not a
	// timing oracle. Treat it as a 401 either way.
	if subtle.ConstantTimeCompare([]byte(key.SecretHash), []byte(secretHash)) != 1 {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return
	}
	if !key.Enabled {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return
	}
	if key.ExpiresAt != nil && !time.Now().Before(*key.ExpiresAt) {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrorResponse{Error: "the API key expired", Code: apierr.CodeUnauthenticated})
		return
	}
	if now := time.Now(); perMinute > 0 && !window.Take(ctx.Request.Context(), key.KeyID, perMinute, now) {
		ctx.Header("Retry-After", strconv.Itoa(int(window.RetryIn(now).Seconds())+1))
		ctx.AbortWithStatusJSON(http.StatusTooManyRequests, responses.ErrorResponse{
			Error: fmt.Sprintf("this API key makes %d requests a minute at most", perMinute), Code: apierr.CodeRateLimited})
		return
	}
	if key.ReadOnly && !readOnlyAllows(ctx.Request) {
		ctx.AbortWithStatusJSON(http.StatusForbidden, responses.ErrorResponse{Error: "a read-only API key reads only", Code: apierr.CodeForbidden})
		return
	}

	if !user.Active {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return
	}

	ctx.Set("userID", user.UserID.String())
	ctx.Set("username", user.Username)
	ctx.Set("roles", user.Roles)
	// No session_id — API key auth is sessionless. Resolvers that key off
	// AuthInfo.CurrentSessionID (e.g. isCurrent on Session) will see "".
	ctx.Set(APIKeyAuthFlag, true)
	ctx.Set(APIKeyIDKey, key.KeyID)
	ctx.Set(APIKeyReadOnlyKey, key.ReadOnly)

	// Fire-and-forget last_used_at touch, debounced per key_id so a chatty
	// script doesn't write-amplify the api_keys collection. Failures here
	// are non-fatal and logged at debug only.
	go touchLastUsed(c, apiKeys, "apikey", keyID, log)

	ctx.Next()
}

// readOnlyAllows: a read-only key's request may go on. It reads: GET and
// HEAD, bar a terminal's or a desktop's socket (they type into a host), and
// GraphQL's POST, whose operation the GraphQL handler checks (no mutation).
func readOnlyAllows(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, "PROPFIND":
		return !strings.HasSuffix(r.URL.Path, "/terminal") && !strings.HasSuffix(r.URL.Path, "/desktop")
	case http.MethodPost:
		return strings.HasSuffix(r.URL.Path, "/api/v1/graphql")
	}
	return false
}

// authenticateAgentKey mirrors authenticateAPIKey and then attaches the key's
// scope to the request. The identity resolved is the OWNER's — the agent is a
// delegate, not an account — so roles, active state and (downstream) operation
// membership are all the owner's, re-read per request. What the agent key adds
// is a ceiling on that authority, never an addition to it.
func authenticateAgentKey(
	ctx *gin.Context,
	raw string,
	agentKeys repository.IAgentKeyRepository,
	users repository.IUserRepository,
	c cache.Cache,
) {
	log := logger.From(ctx.Request.Context())

	keyID, secretHash, ok := auth.ParseKey(auth.AgentKeyPrefix, raw)
	if !ok {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return
	}

	// One cache read stands in for the two Mongo reads below on every MCP
	// call. The secret is still compared on every request — the cache holds
	// the hash, not a decision — so a wrong token is refused whether or not
	// the key is cached.
	entry, cached := readAgentAuthCache(ctx.Request.Context(), c, keyID)
	if !cached {
		key, err := agentKeys.FindByKeyID(ctx.Request.Context(), keyID)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		user, err := users.FindByID(ctx.Request.Context(), key.UserID)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		entry = repository.NewAgentAuthEntry(key, user)
		writeAgentAuthCache(ctx.Request.Context(), c, keyID, entry)
	}
	key, user := entry.Key, entry.User

	if subtle.ConstantTimeCompare([]byte(key.SecretHash), []byte(secretHash)) != 1 {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return
	}
	if !key.Enabled {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return
	}
	if !user.Active {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
		return
	}

	ctx.Set("userID", user.UserID.String())
	ctx.Set("username", user.Username)
	ctx.Set("roles", user.Roles)
	ctx.Set(AgentAuthFlag, true)
	ctx.Set(AgentInfoKey, &key)

	go touchLastUsed(c, agentKeys, "agentkey", keyID, log)

	ctx.Next()
}

// readAPIKeyAuthCache returns the cached (key, owner) pair for a key id.
func readAPIKeyAuthCache(ctx context.Context, c cache.Cache, keyID string) (repository.APIKeyAuthEntry, bool) {
	var entry repository.APIKeyAuthEntry
	if c == nil || !c.IsEnabled() {
		return entry, false
	}
	raw, err := c.Get(ctx, repository.APIKeyAuthCacheKey(keyID))
	if err != nil || raw == "" {
		return entry, false
	}
	if err := json.Unmarshal([]byte(raw), &entry); err != nil {
		return entry, false
	}
	entry.Restore()
	return entry, true
}

// writeAuthCache stores an entry for agentAuthCacheTTL. Best-effort: a
// miss costs two reads.
func writeAuthCache(ctx context.Context, c cache.Cache, key string, entry any) {
	if c == nil || !c.IsEnabled() {
		return
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return
	}
	_ = c.Set(ctx, key, string(encoded), agentAuthCacheTTL)
}

// readAgentAuthCache returns the cached (key, owner) pair for a key id.
func readAgentAuthCache(ctx context.Context, c cache.Cache, keyID string) (repository.AgentAuthEntry, bool) {
	var entry repository.AgentAuthEntry
	if c == nil || !c.IsEnabled() {
		return entry, false
	}
	raw, err := c.Get(ctx, repository.AgentAuthCacheKey(keyID))
	if err != nil || raw == "" {
		return entry, false
	}
	if err := json.Unmarshal([]byte(raw), &entry); err != nil {
		return entry, false
	}
	entry.Restore()
	return entry, true
}

// writeAgentAuthCache stores the pair. Best-effort: a miss costs two reads.
func writeAgentAuthCache(ctx context.Context, c cache.Cache, keyID string, entry repository.AgentAuthEntry) {
	if c == nil || !c.IsEnabled() {
		return
	}
	encoded, err := json.Marshal(entry)
	if err != nil {
		return
	}
	_ = c.Set(ctx, repository.AgentAuthCacheKey(keyID), string(encoded), agentAuthCacheTTL)
}

// lastUsedToucher is the one method both key repositories share. Declared here,
// where it is consumed, rather than in package repository.
type lastUsedToucher interface {
	TouchLastUsed(ctx context.Context, keyID string, at time.Time) error
}

func touchLastUsed(c cache.Cache, keys lastUsedToucher, kind, keyID string, log *zap.Logger) {
	// Detach from request lifetime — touch must outlive the response write.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	debounceKey := kind + ":touched:" + keyID
	if c != nil && c.IsEnabled() {
		// SETNX: only the request that wins the race writes. Get-then-Set let
		// a burst of concurrent requests all observe an empty key and each
		// issue a write.
		fresh, err := c.SetNX(ctx, debounceKey, "1", touchDebounceTTL)
		if err == nil && !fresh {
			return
		}
	}

	if err := keys.TouchLastUsed(ctx, keyID, time.Now().UTC()); err != nil {
		log.Debug("failed to touch last_used_at", zap.String("kind", kind), zap.Error(err))
	}
}

// HasAPIKeyAuth returns true if the request was authenticated via an API key.
// Used by CSRF and any other check that should branch on the auth surface.
func HasAPIKeyAuth(ctx *gin.Context) bool {
	return ctx.GetBool(APIKeyAuthFlag)
}

// HasAgentAuth returns true if the request was authenticated via an agent key.
func HasAgentAuth(ctx *gin.Context) bool {
	return ctx.GetBool(AgentAuthFlag)
}

// HasDAVBasicUserAuth returns true if the request was authenticated via HTTP
// Basic username + account password on a WebDAV route.
func HasDAVBasicUserAuth(ctx *gin.Context) bool {
	return ctx.GetBool(DAVBasicUserAuthFlag)
}

// HasProgrammaticAuth returns true for any non-browser credential. Used by
// CSRF, which defends a cookie surface that neither key kind has.
func HasProgrammaticAuth(ctx *gin.Context) bool {
	return HasAPIKeyAuth(ctx) || HasAgentAuth(ctx) || HasFactoryTaskAuth(ctx) || HasDAVBasicUserAuth(ctx)
}

// AgentKeyFromContext returns the agent key a request authenticated with, or
// nil for every other caller.
func AgentKeyFromContext(ctx *gin.Context) *models.AgentKey {
	key, _ := ctx.Value(AgentInfoKey).(*models.AgentKey)
	return key
}

// RequireHuman aborts requests authenticated with an agent key. It is mounted
// on every protected route except the MCP endpoint, which makes the agent
// blast radius a property of routing rather than something each resolver has
// to remember. An agent that finds its way to /graphql gets 403, not the
// owner's entire API.
func RequireHuman() gin.HandlerFunc {
	return func(c *gin.Context) {
		if HasAgentAuth(c) {
			c.AbortWithStatusJSON(http.StatusForbidden, responses.ErrForbidden)
			return
		}
		c.Next()
	}
}

type davChallengeWriter struct {
	gin.ResponseWriter
}

func (w *davChallengeWriter) WriteHeader(code int) {
	if code == http.StatusUnauthorized && w.Header().Get("WWW-Authenticate") == "" {
		w.Header().Set("WWW-Authenticate", `Basic realm="Logos"`)
	}
	w.ResponseWriter.WriteHeader(code)
}

// DAVBasicAuth authenticates HTTP Basic requests on read-only WebDAV routes
// via either:
//   - a personal lgs_ API key as the Basic password (any username), forwarded
//     as Authorization: Bearer lgs_... to downstream AuthN; or
//   - a local user's username + account password (when localLoginEnabled is
//     true and the account is active and non-SSO), sharing POST /login's
//     brute-force throttle and caching verified bcrypt matches for 60s keyed
//     by sha256(userID, storedHash, password).
//
// Any invalid Basic credential fails closed with 401 + WWW-Authenticate: Basic
// without falling back to browser cookies.
func DAVBasicAuth(
	users repository.IUserRepository,
	c cache.Cache,
	localLoginEnabled bool,
) gin.HandlerFunc {
	memo := newDAVPasswordMemo(1024)
	fails := ratelimit.Window{Cache: c, Prefix: "login", Length: davLoginWindow}

	return func(ctx *gin.Context) {
		ctx.Writer = &davChallengeWriter{ResponseWriter: ctx.Writer}
		header := ctx.GetHeader("Authorization")
		if len(header) < 6 || !strings.EqualFold(header[:6], "Basic ") {
			ctx.Next()
			return
		}
		username, pass, ok := ctx.Request.BasicAuth()
		if !ok || pass == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		if strings.HasPrefix(pass, auth.APIKeyPrefix) {
			ctx.Request.Header.Set("Authorization", "Bearer "+pass)
			ctx.Next()
			return
		}
		if strings.HasPrefix(pass, auth.AgentKeyPrefix) || strings.HasPrefix(pass, protocol.FactoryTaskTokenPrefix) {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		username = strings.TrimSpace(username)
		if !localLoginEnabled || username == "" || users == nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}

		reqCtx := ctx.Request.Context()
		now := time.Now()
		userKey := "user:" + strings.ToLower(username)
		addrKey := "addr:" + ctx.ClientIP()
		if fails.Count(reqCtx, userKey, now) >= davLoginFailsPerUser ||
			fails.Count(reqCtx, addrKey, now) >= davLoginFailsPerAddr {
			ctx.Header("Retry-After", strconv.Itoa(int(fails.RetryIn(now).Seconds())+1))
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, responses.ErrorResponse{
				Error: "too many failed logins: try again later",
				Code:  apierr.CodeRateLimited,
			})
			return
		}
		recordFail := func() {
			fails.Take(reqCtx, userKey, 0, now)
			fails.Take(reqCtx, addrKey, 0, now)
		}

		user, err := users.FindByUsername(reqCtx, username)
		if err != nil {
			recordFail()
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		if !user.Active || user.IsSSO() || user.Password == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}

		cacheKey := davPasswordCacheKey(user.UserID.String(), user.Password, pass)
		verified := memo.has(cacheKey, now)
		if !verified && c != nil && c.IsEnabled() {
			if val, err := c.Get(reqCtx, cacheKey); err == nil && val == "1" {
				verified = true
				memo.put(cacheKey, now.Add(davPasswordMemoTTL))
			}
		}
		if !verified {
			if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(pass)); err != nil {
				recordFail()
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
				return
			}
			memo.put(cacheKey, now.Add(davPasswordMemoTTL))
			if c != nil && c.IsEnabled() {
				_ = c.Set(reqCtx, cacheKey, "1", davPasswordMemoTTL)
			}
			fails.Reset(reqCtx, userKey, now)
		}

		ctx.Set("userID", user.UserID.String())
		ctx.Set("username", user.Username)
		ctx.Set("roles", user.Roles)
		ctx.Set(DAVBasicUserAuthFlag, true)
		ctx.Next()
	}
}

func davPasswordCacheKey(userID, storedHash, rawPass string) string {
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%d:%s|%d:%s|%d:%s", len(userID), userID, len(storedHash), storedHash, len(rawPass), rawPass)
	return "dav:pw:" + hex.EncodeToString(h.Sum(nil))
}

type davPasswordMemo struct {
	mu  sync.Mutex
	max int
	m   map[string]time.Time
}

func newDAVPasswordMemo(maxEntries int) *davPasswordMemo {
	return &davPasswordMemo{max: maxEntries, m: make(map[string]time.Time)}
}

func (p *davPasswordMemo) has(key string, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	exp, ok := p.m[key]
	if !ok {
		return false
	}
	if !now.Before(exp) {
		delete(p.m, key)
		return false
	}
	return true
}

func (p *davPasswordMemo) put(key string, exp time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.m) >= p.max {
		now := time.Now()
		for k, v := range p.m {
			if !now.Before(v) {
				delete(p.m, k)
			}
		}
		if len(p.m) >= p.max {
			for k := range p.m {
				delete(p.m, k)
				break
			}
		}
	}
	p.m[key] = exp
}
