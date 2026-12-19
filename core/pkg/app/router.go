package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/logoscore/logos-core/core/pkg/composites"
	"github.com/logoscore/logos-core/core/pkg/controller"
	"github.com/logoscore/logos-core/core/pkg/middleware"
	"github.com/logoscore/logos-core/core/pkg/responses"
	"github.com/logoscore/logos-core/core/pkg/scheduledtasks"
	"github.com/logoscore/logos-core/core/pkg/taskprocessing"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/logoscore/logos-core/core/docs"
)

// NewRouter builds the HTTP surface.
//
// Read top to bottom, this is the route table and its three security tiers.
// The two v1.Use calls between the mount functions are the tier boundaries:
// gin.RouterGroup.Use applies only to routes registered after it, so which
// function a route lives in is what decides who can reach it. See routes.go.
func (a *App) NewRouter() *gin.Engine {
	if a.env.StageStatus != "development" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	// Outermost, so an error written anywhere below (a recovered panic's
	// too) carries a code.
	r.Use(middleware.ErrorCodes())
	r.Use(middleware.Recovery(a.logger))
	r.Use(middleware.Cors(a.env.CORSAllowedOrigins))
	r.Use(middleware.Logger(a.logger))

	c := a.buildControllers()
	res := a.buildResolvers()
	// The task resolver queues composite tasks' subtasks and sends their own
	// ops, with an operator's checks.
	if q, ok := res.minionTasks.(composites.Queuer); ok && a.composites != nil {
		a.composites.WithQueuer(q)
	}
	if q, ok := res.minionTasks.(taskprocessing.Queuer); ok && a.taskProcessing != nil {
		a.taskProcessing.WithQueuer(q)
	}
	// It takes on the tasks queued with a time, once it comes.
	if st, ok := res.minionTasks.(scheduledtasks.Starter); ok && a.scheduledTasks != nil {
		a.scheduledTasks.WithStarter(st)
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Channel data-plane (machine-to-machine). Mounted at the literal contract
	// path POST /api/channel/sync — external channel modules hardcode it — and
	// kept outside the /api/v1 AuthN/CSRF chain. The handler gates each message
	// on module registration (source.module_instance must be a registered
	// instance); this is a registration check, not authentication —
	// cryptographic channel auth (shared secret / mTLS) is still a follow-up.
	channel := r.Group("/api/channel")
	channel.POST("/sync", c.channel.Sync)
	channel.GET("/connection", c.channel.Connection)
	channel.GET("/link", c.link.Link)
	// The file of a fetch core granted a channel: the link its grant
	// carries, signed for the strategy and the file (the link is the
	// credential; docs: contracts/file-distribution).
	channel.GET("/distribution/:strategy/:file", c.operationFile.DistributionFile)
	// A factory that translates its minions' codec keeps its link here,
	// behind the same registration gate (docs: Codecs, The factory link).
	factory := r.Group("/api/factory")
	factory.GET("/link", c.factory.Link)
	// A build's files and its artifact, for the factory building it: the
	// links its factory.build carries, signed for the build (the link is the
	// credential), so a factory needs to reach core alone (docs:
	// minion-build, Files).
	factory.GET("/builds/:build/files/:file", c.build.FactoryFile)
	factory.GET("/builds/:build/inputs/:input", c.build.FactoryInput)
	factory.PUT("/builds/:build/artifact", c.build.FactoryArtifact)
	factory.PUT("/builds/:build/sidecars", c.build.FactoryPutSidecar)
	factory.GET("/builds/:build/sidecars/:key", c.build.FactoryGetSidecar)
	// A composite task's, for its factory: what an end returned when it is
	// larger than a call carries, the files its tasks got, and the files the
	// factory puts for it; the links its calls carry, signed for the call
	// (docs: Task Outsourcing, What travels, and how).
	factory.GET("/tasks/:task/data", c.compose.Data)
	factory.GET("/tasks/:task/out", c.compose.Out)
	factory.GET("/tasks/:task/files/:file", c.compose.File)
	factory.PUT("/tasks/:task/files", c.compose.PutFile)
	factory.PUT("/tasks/:task/payload", c.compose.PutPayload)
	// A factory command's task's too (the files' links go to the service
	// that runs the task), and its session's build's artifact and files,
	// for the factory that runs it (docs: Factory Commands, factory.command).
	factory.GET("/tasks/:task/artifact", c.factoryCommand.Artifact)
	factory.GET("/tasks/:task/build-files/:file", c.factoryCommand.BuildFile)
	factoryTokenAuth := middleware.FactoryTaskAuthN(a.factoryTokens, a.repos.User, a.repos.AgentKey)
	factory.GET("/tasks/:task/session", factoryTokenAuth, c.factoryCommand.Session)
	factory.GET("/tasks/:task/build", factoryTokenAuth, c.factoryCommand.Build)
	// Session-scoped records and build bytes for factory.hello (docs: Hello Hook).
	factory.GET("/sessions/:session", factoryTokenAuth, c.factoryCommand.SessionByID)
	factory.GET("/sessions/:session/build", factoryTokenAuth, c.factoryCommand.BuildBySession)
	factory.GET("/sessions/:session/artifact", factoryTokenAuth, c.factoryCommand.SessionArtifact)
	factory.GET("/sessions/:session/build-files/:file", factoryTokenAuth, c.factoryCommand.SessionBuildFile)

	v1 := r.Group("/api/v1")

	a.mountPublicRoutes(v1, c)
	a.mountDAVRoutes(v1, c, factoryTokenAuth)

	// Authentication runs first: Authorization: Bearer lgf_... resolves to a
	// factory task token, lgs_... to an API key, lga_... to a delegated agent
	// key, or the access_token cookie is validated as a JWT. CSRF then runs
	// against the resolved identity — programmatic callers skip it because
	// they have no cookie surface.
	v1.Use(factoryTokenAuth)
	v1.Use(middleware.AuthN(a.authProvider, a.repos.APIKey, a.repos.AgentKey, a.repos.User, a.cache, a.env.APIKeyRequestsPerMinute))
	v1.Use(middleware.CSRF(a.authCfg.csrfEnabled))

	a.mountAgentRoutes(v1, c, res)

	// Everything below is closed to agent keys. This single line — rather than
	// a check inside every resolver — is what confines an agent to the MCP
	// surface registered above. Factory task tokens (lgf_) are further gated
	// to GraphQL and permitted file/wiki/export routes matching their scopes.
	v1.Use(middleware.RequireHuman())
	v1.Use(middleware.FactoryTaskRESTGate())

	a.mountHumanRoutes(v1, c, res)

	return r
}

// oidcStatus is the /status view of the SSO option, evaluated per request
// because discovery can succeed later than boot.
func (a *App) oidcStatus() responses.OIDCStatus {
	if a.oidcProvider == nil {
		return responses.OIDCStatus{}
	}
	st := responses.OIDCStatus{
		Enabled:     true,
		DisplayName: a.env.OIDC.DisplayName,
		LoginURL:    controller.OIDCLoginPath,
	}
	if err := a.oidcProvider.Status(); err != nil {
		st.UnavailableReason = "identity provider unreachable"
	}
	return st
}

func healthcheck(c *gin.Context) {
	c.JSON(http.StatusOK, responses.SuccessResponse{Message: "ok"})
}
