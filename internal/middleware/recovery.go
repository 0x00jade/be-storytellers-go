package middleware

import (
	"log/slog"
	"runtime/debug"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/gin-gonic/gin"
)

// Recovery converts a panic into a 500 JSON envelope instead of crashing.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				slog.Error("panic recovered", "err", r, "stack", string(debug.Stack()))
				httpx.Error(c, apperr.Internal("An unexpected error occurred"))
			}
		}()
		c.Next()
	}
}
