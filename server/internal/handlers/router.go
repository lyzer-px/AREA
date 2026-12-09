// Package handlers is the HTTP layer: the Gin engine, the Huma API and one file per route group.
package handlers

import (
	"log/slog"
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
)

type PingOutput struct {
	Body struct {
		Status string `json:"status" example:"ok" doc:"Always \"ok\" while the server is running."`
	}
}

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
	//gin.SetMode(gin.ReleaseMode) // no debug banner or route listing in the logs
	router := gin.Default()
	router.Use(gin.Recovery())
	
	// The order is fixed (3.2): the id first, so the other two can log it.
	router.Use(middleware.RequestID(), middleware.Recover(deps.Log), middleware.Logger(deps.Log))
	router.NoRoute(middleware.NoRoute)
	config := huma.DefaultConfig("AREA", deps.Config.Version)
	config.CreateHooks = nil // no "$schema" field and no Link header in responses (ADR 0019)
	api := humagin.New(router, config)


	huma.Register(api, huma.Operation{
		OperationID: "ping",
		Method:      http.MethodGet,
		Path:        "/ping",
		Summary:     "Check the server is up",
		Description: "Answers 200 with {\"status\":\"ok\"} while the server runs. Needs no session.",
	}, func(ctx context.Context, input *struct{}) (*PingOutput, error) {
		out := &PingOutput{}
		out.Body.Status = "ok"
		return out, nil
	})
	// config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
	// 	"session": {Type: "apiKey", In: "cookie", Name: "area_session"},
	// 	"bearer":  {Type: "http", Scheme: "bearer"},
	// }
	return router, api
}
