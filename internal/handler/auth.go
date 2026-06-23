package handler

import (
	"strings"
	"time"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/auth"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// AuthHandler routes /auth/* endpoints.
type AuthHandler struct {
	svc *service.AuthService
	jwt *auth.JWT
}

// NewAuthHandler constructs the auth handler.
func NewAuthHandler(svc *service.AuthService, jwtUtil *auth.JWT) *AuthHandler {
	return &AuthHandler{svc: svc, jwt: jwtUtil}
}

// VerifyGoogleToken POST /auth/verify-token
func (h *AuthHandler) VerifyGoogleToken(c *gin.Context) {
	var req dto.VerifyGoogleTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.VerifyGoogleToken(c.Request.Context(), req.AccessToken)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Refresh POST /auth/refresh
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Logout POST /auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
	claims, err := h.jwt.Parse(strings.TrimSpace(token))
	if err != nil {
		httpx.Error(c, apperr.Unauthorized("Invalid token"))
		return
	}
	expiry := time.Unix(claims.ExpiresAt.Unix(), 0)
	if err := h.svc.Logout(c.Request.Context(), claims.ID, p.UserID, expiry); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

// Me GET /auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	res, err := h.svc.GetMe(c.Request.Context(), p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
