package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequestID assigns a unique UUID to each incoming request if not present.
// Very useful for distributed tracing.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}
		
		// Set to context so it can be used by logger or other handlers
		c.Set("RequestID", requestID)
		
		// Set to response header
		c.Writer.Header().Set("X-Request-ID", requestID)
		
		c.Next()
	}
}
