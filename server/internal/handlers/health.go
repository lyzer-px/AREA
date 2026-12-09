package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// pingTimeout keeps the answer within one second (X10).
const pingTimeout = 500 * time.Millisecond

type healthCheck struct {
	Status    string `json:"status" enum:"up,down"`
	LatencyMS int64  `json:"latency_ms,omitempty" doc:"How long the check took, when up"`
	Error     string `json:"error,omitempty" doc:"Why the check is down, never a secret or a connection string"`
}

type healthOutput struct {
	Status int // 200, or 503 when the database is down
	Body   struct {
		Status  string                 `json:"status" enum:"up,degraded,down" doc:"down when the database is down, degraded when something else is"`
		Version string                 `json:"version" example:"1.2.0" doc:"The release, from the build"`
		Checks  map[string]healthCheck `json:"checks" doc:"One entry per dependency"`
	}
}

// registerHealth adds GET /health (3.6, UC-X5).
// shortcut: only the database is checked, add google_oidc and hooks (and "degraded") when they exist.
func registerHealth(api huma.API, ping func(context.Context) error, version string, log *slog.Logger) {
	huma.Register(api, huma.Operation{
		OperationID: "get-health",
		Method:      http.MethodGet,
		Path:        "/health",
		Summary:     "Report the server's health",
		Description: "The state of each dependency, within one second. Answers 503, with the same body, when the database is down. Needs no session.",
		Tags:        []string{"System"},
	}, func(ctx context.Context, _ *struct{}) (*healthOutput, error) {
		out := &healthOutput{Status: http.StatusOK}
		out.Body.Status, out.Body.Version = "up", version

		ctx, cancel := context.WithTimeout(ctx, pingTimeout)
		defer cancel()
		start := time.Now()
		db := healthCheck{Status: "up"}
		if err := ping(ctx); err != nil {
			log.WarnContext(ctx, "health: database down", "error", err)
			db = healthCheck{Status: "down", Error: "unreachable"}
			if errors.Is(err, context.DeadlineExceeded) {
				db.Error = "timeout after 500 ms"
			}
			out.Status, out.Body.Status = http.StatusServiceUnavailable, "down"
		} else {
			db.LatencyMS = time.Since(start).Milliseconds()
		}
		out.Body.Checks = map[string]healthCheck{"database": db}
		return out, nil
	})
}
