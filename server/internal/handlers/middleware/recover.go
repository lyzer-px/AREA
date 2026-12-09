package middleware

import (
	"fmt"
	"log/slog"
	"runtime/debug"

	"github.com/gin-gonic/gin"
)

// Recover turns a panic into a 500 internal_error answer, and logs the panic with the request id and the stack.
// The panic's text never reaches the client.
func Recover(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if v := recover(); v != nil {
				ctx := c.Request.Context()
				log.ErrorContext(ctx, "panic", "request_id", RequestIDFrom(ctx), "panic", fmt.Sprint(v), "stack", string(debug.Stack()))
				writeProblem(c, internalError())
			}
		}()
		c.Next()
	}
}
