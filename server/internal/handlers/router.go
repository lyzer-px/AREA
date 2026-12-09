// Package handlers is the HTTP layer: the Gin engine, the Huma API and one file per route group.
package handlers

import (
	"log/slog"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
)

// Deps holds what the handlers need: the use cases, as they are written, and the configuration.
type Deps struct {
	Config *config.Config
	Log    *slog.Logger
}

// NewRouter builds the HTTP handler of the server.
func NewRouter(deps Deps) *gin.Engine {
	engine, _ := newAPI(deps)
	// One registerX(api, …) call per route group goes here, as the groups are written.
	return engine
}

// newAPI builds the Gin engine with its middleware, and the Huma API on it.
func newAPI(deps Deps) (*gin.Engine, huma.API) {
	gin.SetMode(gin.ReleaseMode) // no debug banner or route listing in the logs
	engine := gin.New()
	// The order is fixed (3.2): the id first, so the other two can log it.
	engine.Use(middleware.RequestID(), middleware.Recover(deps.Log), middleware.Logger(deps.Log))
	engine.NoRoute(middleware.NoRoute)
	config := huma.DefaultConfig("AREA", deps.Config.Version)
	config.CreateHooks = nil // no "$schema" field and no Link header in responses (ADR 0019)
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"session": {Type: "apiKey", In: "cookie", Name: "area_session"},
		"bearer":  {Type: "http", Scheme: "bearer"},
	}
	return engine, humagin.New(engine, config)
}
