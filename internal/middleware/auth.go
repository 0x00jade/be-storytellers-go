// Package middleware contains cross-cutting Gin middlewares: auth, recovery,
// CORS, and request logging are wired here.
package middleware

import (
	"context"
	"strings"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/auth"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// blacklistKey returns the redis key for a blacklisted JTI.
func blacklistKey(jti string) string { return "jwt:blacklist:" + jti }

// Auth is an optional-auth middleware: it attaches a principal when a valid
// bearer token is present, but does not reject anonymous requests.
func Auth(jwtUtil *auth.JWT, rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearer(c)
		if token == "" {
			c.Next()
			return
		}
		claims, err := jwtUtil.Parse(token)
		if err != nil {
			c.Next()
			return
		}
		// Check blacklist (jti revoked at logout).
		if exists, err := rdb.Exists(c.Request.Context(), blacklistKey(claims.ID)).Result(); err == nil && exists > 0 {
			c.Next()
			return
		}
		userID, err := claims.UserID()
		if err != nil {
			c.Next()
			return
		}
		auth.SetPrincipal(c, &auth.Principal{UserID: userID, Email: claims.Email, JTI: claims.ID})
		c.Next()
	}
}

// RequireAuth aborts with 401 if no principal is attached.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if auth.FromContext(c) == nil {
			httpx.Error(c, apperr.Unauthorized("Not authenticated"))
			return
		}
		c.Next()
	}
}

func extractBearer(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return ""
	}
	return strings.TrimSpace(h[len("Bearer "):])
}

// EnsureContextDeadline is a no-op placeholder kept for future timeout hooks.
func EnsureContextDeadline(_ context.Context) {}
