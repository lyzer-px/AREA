package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS lets the web client, at publicURL alone, call the API with its cookie (3.7 Sessions in the browser).
// A preflight is answered here with 204; another origin gets no Access-Control header, so its browser refuses.
func CORS(publicURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Add("Vary", "Origin")
		allowed := publicURL != "" && c.GetHeader("Origin") == publicURL
		if allowed {
			h.Set("Access-Control-Allow-Origin", publicURL)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Expose-Headers", "Retry-After") // the sign-in page tells how long to wait
		}
		if c.Request.Method == http.MethodOptions && c.GetHeader("Access-Control-Request-Method") != "" {
			if allowed {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
				h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				h.Set("Access-Control-Max-Age", "600")
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
