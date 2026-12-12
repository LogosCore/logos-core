package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/logoscore/logos-core/core/pkg/factorytokens"
	"github.com/logoscore/logos-core/core/pkg/graphql/gqlctx"
	"github.com/logoscore/logos-core/core/pkg/models"
	"github.com/logoscore/logos-core/core/pkg/repository"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"github.com/logoscore/logos-golang-protocol/protocol"
)

const (
	// FactoryTaskAuthFlag is set on gin.Context when authenticated with an lgf_ token.
	FactoryTaskAuthFlag = "factoryTaskAuth"
	// FactoryTaskInfoKey is the gin.Context key holding *gqlctx.FactoryTaskInfo.
	FactoryTaskInfoKey = "factoryTaskInfo"
)

// HasFactoryTaskAuth reports whether the request authenticated with an lgf_ token.
func HasFactoryTaskAuth(ctx *gin.Context) bool {
	return ctx.GetBool(FactoryTaskAuthFlag)
}

// FactoryTaskInfoFromContext returns the *gqlctx.FactoryTaskInfo on ctx, or nil.
func FactoryTaskInfoFromContext(ctx *gin.Context) *gqlctx.FactoryTaskInfo {
	v, _ := ctx.Value(FactoryTaskInfoKey).(*gqlctx.FactoryTaskInfo)
	return v
}

// FactoryTaskAuthN authenticates Authorization: Bearer lgf_... requests.
// Other requests pass through to AuthN unchanged.
func FactoryTaskAuthN(
	tokens *factorytokens.Service,
	users repository.IUserRepository,
	agentKeys repository.IAgentKeyRepository,
) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			ctx.Next()
			return
		}
		raw := strings.TrimPrefix(header, "Bearer ")
		if !strings.HasPrefix(raw, protocol.FactoryTaskTokenPrefix) {
			ctx.Next()
			return
		}
		if tokens == nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		claims, err := tokens.Verify(raw)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}
		taskID, err1 := uuid.Parse(claims.TaskID)
		opID, err2 := uuid.Parse(claims.OperationID)
		sessID, err3 := uuid.Parse(claims.SessionID)
		buildID, err4 := uuid.Parse(claims.BuildID)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
			return
		}

		scopes := append([]string(nil), claims.Scopes...)
		var roles []string
		username := claims.Username
		userIDStr := claims.Subject
		if userIDStr != "" && userIDStr != uuid.Nil.String() && users != nil {
			uid, err := uuid.Parse(userIDStr)
			if err != nil {
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
				return
			}
			u, err := users.FindByID(ctx.Request.Context(), uid)
			if err != nil || !u.Active {
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
				return
			}
			username = u.Username
			roles = u.Roles
		}

		if claims.AgentKeyID != "" && agentKeys != nil {
			uid, uidErr := uuid.Parse(userIDStr)
			akID, err := uuid.Parse(claims.AgentKeyID)
			if uidErr != nil || err != nil {
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
				return
			}
			ak, err := agentKeys.FindByAgentKeyID(ctx.Request.Context(), uid, akID)
			if err != nil || !ak.Enabled {
				ctx.AbortWithStatusJSON(http.StatusUnauthorized, responses.ErrUnauthorized)
				return
			}
			if !ak.AllowWrites || ak.MaxRole == models.OperationRoleViewer {
				scopes = protocol.ReadOnlyAPIScopes(scopes)
				if len(scopes) == 0 {
					ctx.AbortWithStatusJSON(http.StatusForbidden, responses.ErrForbidden)
					return
				}
			}
		}

		info := &gqlctx.FactoryTaskInfo{
			TaskID:      taskID,
			OperationID: opID,
			SessionID:   sessID,
			BuildID:     buildID,
			Module:      claims.Module,
			Command:     claims.Command,
			Scopes:      scopes,
			AgentKeyID:  claims.AgentKeyID,
			AgentName:   claims.AgentName,
		}
		ctx.Set("userID", userIDStr)
		ctx.Set("username", username)
		ctx.Set("roles", roles)
		ctx.Set(FactoryTaskAuthFlag, true)
		ctx.Set(FactoryTaskInfoKey, info)
		ctx.Next()
	}
}

// FactoryTaskRESTGate confines lgf_ tokens on /api/v1 to POST /api/v1/graphql
// and the permitted REST file/wiki/export routes matching their scopes.
func FactoryTaskRESTGate() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !HasFactoryTaskAuth(c) {
			c.Next()
			return
		}
		ft := FactoryTaskInfoFromContext(c)
		if ft == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, responses.ErrForbidden)
			return
		}
		reqScope, ok := factoryTaskRouteScope(c.Request.Method, c.FullPath())
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, responses.ErrForbidden)
			return
		}
		if reqScope != "" && !ft.HasScope(reqScope) {
			c.AbortWithStatusJSON(http.StatusForbidden, responses.ErrForbidden)
			return
		}
		c.Next()
	}
}

func factoryTaskRouteScope(method, fullPath string) (string, bool) {
	switch fullPath {
	case "/api/v1/graphql":
		if method == http.MethodPost {
			return "", true // per-field scope checked by GraphQL AroundFields
		}
	case "/api/v1/wiki/images", "/api/v1/wiki/files":
		if method == http.MethodPost {
			return protocol.ScopeWikiWrite, true
		}
	case "/api/v1/wiki/images/:id", "/api/v1/wiki/files/:id", "/api/v1/wiki/attachments/:id":
		if method == http.MethodGet {
			return protocol.ScopeWikiRead, true
		}
	case "/api/v1/operation-files":
		if method == http.MethodPost {
			return protocol.ScopeFilesWrite, true
		}
	case "/api/v1/operation-files/:id", "/api/v1/minion-files/:id":
		if method == http.MethodGet {
			return protocol.ScopeFilesRead, true
		}
	case "/api/v1/exports/credentials.csv":
		if method == http.MethodGet {
			return protocol.ScopeCredentialsRead, true
		}
	case "/api/v1/exports/hashes.csv":
		if method == http.MethodGet {
			return protocol.ScopeHashesRead, true
		}
	}
	return "", false
}
