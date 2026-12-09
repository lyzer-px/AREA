package handlers

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"

	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
)

// SignedIn is the Security of an operation for signed-in users: a session cookie or a bearer token.
var SignedIn = []map[string][]string{{"session": {}}, {"bearer": {}}}

// AdminOnly is the Security of an /admin operation: the same schemes, with the admin role, which the session
// middleware checks against the database at each request (3.6).
var AdminOnly = []map[string][]string{{"session": {middleware.AdminRole}}, {"bearer": {middleware.AdminRole}}}

// NewAPI builds the Huma API on engine. The server and `area openapi` both go through it,
// so they describe the same API.
func NewAPI(engine *gin.Engine, version string) huma.API {
	return humagin.New(engine, newAPIConfig(version))
}

// Describe returns the description of every route without serving them, for `area openapi`.
// Registration only reads the types, so the dependencies are zero.
func Describe(version string) *huma.OpenAPI {
	gin.SetMode(gin.ReleaseMode) // no route listing
	api := NewAPI(gin.New(), version)
	RegisterAll(api, Deps{})
	return api.OpenAPI()
}

// newAPIConfig is Huma's default configuration, set to match 3.6: /openapi.json, /openapi.yaml and /docs
// (Stoplight Elements) are kept as they are.
func newAPIConfig(version string) huma.Config {
	config := huma.DefaultConfig("AREA", version)
	config.Info.Description = "The HTTP API of the AREA server, used by the web and mobile clients. " +
		"Every error is a problem details body (RFC 9457) with a stable `code`. " +
		"Routes, authentication and errors are explained in " +
		"[3.6 HTTP API](https://github.com/lyzer-px/AREA/blob/main/docs/architecture/backend/http-api.md)."
	config.CreateHooks = nil // no "$schema" field and no Link header in responses (ADR 0019)
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"session": {Type: "apiKey", In: "cookie", Name: "area_session"},
		"bearer":  {Type: "http", Scheme: "bearer"},
	}
	return config
}
