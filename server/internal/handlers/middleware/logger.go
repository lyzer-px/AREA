package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger logs one line per request, once answered: info, warn for 4xx, error for 5xx.
// Never a body, a header or a query string.
func Logger(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		level := slog.LevelInfo
		switch {
		case status >= 500:
			level = slog.LevelError
		case status >= 400:
			level = slog.LevelWarn
		}
		ctx := c.Request.Context()
		log.LogAttrs(ctx, level, "request",
			slog.String("request_id", RequestIDFrom(ctx)),
			slog.String("method", c.Request.Method),
			slog.String("route", c.FullPath()), // the pattern, so ids and tokens in the path stay out of the logs
			slog.Int("status", status),
			slog.Int64("duration_ms", time.Since(start).Milliseconds()),
		)
	}
}
