package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// principalKey is the gin context key for the authenticated principal.
const principalKey = "auth.principal"

// Principal represents the authenticated user identity attached to a request.
type Principal struct {
	UserID uuid.UUID
	Email  string
	JTI    string
}

// SetPrincipal stores the principal on the gin context.
func SetPrincipal(c *gin.Context, p *Principal) {
	c.Set(principalKey, p)
}

// FromContext returns the authenticated principal, or nil if anonymous.
func FromContext(c *gin.Context) *Principal {
	v, ok := c.Get(principalKey)
	if !ok {
		return nil
	}
	p, ok := v.(*Principal)
	if !ok {
		return nil
	}
	return p
}
