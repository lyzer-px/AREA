// Package handlers is the HTTP layer: the Gin engine, the Huma API and one file per route group.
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
	Config *config.Config
	Log    *slog.Logger
	Ping   func(context.Context) error // checks the database, for /health
}

// NewRouter builds the HTTP handler of the server.
func NewRouter(deps Deps) *gin.Engine {
	engine, api := newAPI(deps)
	RegisterAll(api, deps)
	return engine
}

// RegisterAll registers every route group. NewRouter and `area openapi` both call it, so the served
// and printed descriptions cannot differ. Registration only reads the types: deps may be zero.
func RegisterAll(api huma.API, deps Deps) {
	registerHealth(api, deps)
}

// newAPI builds the Gin engine with its middleware, and the Huma API on it.
// Gin's mode comes from GIN_MODE: debug (the default) lists the routes, release does not.
func newAPI(deps Deps) (*gin.Engine, huma.API) {
	gin.DefaultWriter = os.Stderr // Gin's lines next to slog's
	engine := gin.New()
	// Not gin.Logger(): it writes the query string, tokens included.
	engine.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipQueryString: true}))
	// The order is fixed (3.2): the id first, so the other two can log it.
	engine.Use(middleware.RequestID(), middleware.Recover(deps.Log), middleware.Logger(deps.Log))
	engine.NoRoute(middleware.NoRoute)
	return engine, NewAPI(engine, deps.Config.Version)
}
