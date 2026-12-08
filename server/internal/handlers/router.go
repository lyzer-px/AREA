// Package handlers is the HTTP layer: the Gin engine, the Huma API and one file per route group.
package handlers

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/lyzer-px/AREA/server/config"
)

// Deps holds what the handlers need.
type Deps struct {
	Config *config.Config
	Log    *slog.Logger
}

// NewRouter builds the HTTP handler of the server.
func NewRouter(Deps) *gin.Engine {
	return gin.New()
}
