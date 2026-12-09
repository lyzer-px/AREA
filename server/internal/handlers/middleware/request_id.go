// Package middleware holds the Gin middleware that runs on every request, and the problem bodies of error answers.
package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type requestIDKey struct{}

// RequestID gives each request a new UUID, in the request context and the X-Request-Id answer header.
// An incoming X-Request-Id is ignored, so a client cannot forge log lines.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := uuid.NewString()
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), requestIDKey{}, id))
		c.Header("X-Request-Id", id)
		c.Next()
	}
}

// RequestIDFrom returns the request id stored by RequestID, or "" outside a request.
func RequestIDFrom(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey{}).(string)
	return id
}
