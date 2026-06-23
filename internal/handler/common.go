// Package handler implements the Gin HTTP layer. Handlers translate between
// transport (query/path/body bindings) and service calls; they never contain
// business logic and never touch repositories directly.
package handler

import (
	"strconv"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/auth"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// pageQuery extracts page/size with sensible defaults.
func pageQuery(c *gin.Context) (page, size int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "0"))
	size, _ = strconv.Atoi(c.DefaultQuery("size", "20"))
	if page < 0 {
		page = 0
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	return page, size
}

// principalOrAbort returns the authenticated principal or aborts with 401.
func principalOrAbort(c *gin.Context) *auth.Principal {
	p := auth.FromContext(c)
	if p == nil {
		httpx.Error(c, apperr.Unauthorized("Not authenticated"))
		return nil
	}
	return p
}

// optionalUserID returns the viewer's user ID (or nil if anonymous).
func optionalUserID(c *gin.Context) *uuid.UUID {
	p := auth.FromContext(c)
	if p == nil {
		return nil
	}
	id := p.UserID
	return &id
}

// uuidParam parses a UUID path parameter, returning a 400 on failure.
func uuidParam(c *gin.Context, name string) (uuid.UUID, bool) {
	v, err := uuid.Parse(c.Param(name))
	if err != nil {
		httpx.Error(c, apperr.BadRequest("Invalid "+name))
		return uuid.Nil, false
	}
	return v, true
}

// intParam parses an integer path parameter.
func intParam(c *gin.Context, name string) (int, bool) {
	v, err := strconv.Atoi(c.Param(name))
	if err != nil {
		httpx.Error(c, apperr.BadRequest("Invalid "+name))
		return 0, false
	}
	return v, true
}
