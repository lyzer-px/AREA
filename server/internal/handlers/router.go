// Package handlers is the HTTP layer: the Gin router, the Huma API and one file per route group.
package handlers

import (
	"context"
	"log/slog"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gin-gonic/gin"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
)

// Deps holds what the handlers need: the use cases, as they are written, and the configuration.
type Deps struct {
	Config      *config.Config
	Log         *slog.Logger
	Ping        func(context.Context) error // checks the database, for /health
	Accounts    Accounts
	SignIn      SignIn
	Catalog     Catalog
	Google      GoogleSignIn // nil when Google sign-in is not configured
	CookieKey   []byte       // seals the area_oauth cookie (auth.CookiesKey)
	Connections Connections
	Workflows   Workflows
	Runs        Runs
}

// NewRouter builds the HTTP handler of the server.
func NewRouter(deps Deps) *gin.Engine {
	router, api := newAPI(deps)
	RegisterAll(api, deps)
	return router
}

// RegisterAll registers every route group. NewRouter and `area openapi` both call it, so the served
// and printed descriptions cannot differ. Registration only reads the types: deps may be zero.
func RegisterAll(api huma.API, deps Deps) {
	registerHealth(api, deps)
	registerAccount(api, deps)
	registerConfirmAccount(api, deps)
	registerResendConfirmation(api, deps)
	registerPasswordReset(api, deps)
	registerPasswordResetConfirm(api, deps)
	registerSignIn(api, deps)
	registerSignOut(api, deps)
	registerCatalog(api, deps)
	registerGoogle(api, deps)
	registerConnections(api, deps)
	registerWorkflows(api, deps)
	registerRuns(api, deps)
}

// newAPI builds the Gin router with its middleware, and the Huma API on it.
// Gin's mode is release in prod (no route listing), otherwise it comes from GIN_MODE, debug by default.
func newAPI(deps Deps) (*gin.Engine, huma.API) {
	if deps.Config.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}
	gin.DefaultWriter = os.Stdout // Gin's lines next to slog's (3.8 Logs: standard output)
	router := gin.New()
	// Not gin.Logger(): it writes the query string, tokens included.
	router.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true}))
	// The order is fixed (3.2): the id first, so the other two can log it.
	router.Use(middleware.RequestID(), middleware.Recover(deps.Log), middleware.Logger(deps.Log), middleware.CORS(deps.Config.PublicURL))
	router.NoRoute(middleware.NoRoute)
	api := NewAPI(router, deps.Config.Version)
	// Before any route is registered: Huma wraps each operation with the middleware known at registration.
	api.UseMiddleware(middleware.Session(api, deps.SignIn, deps.Config.PublicURL))
	return router, api
}
