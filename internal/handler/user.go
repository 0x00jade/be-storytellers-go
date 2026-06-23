package handler

import (
	"io"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// UserHandler routes /users/* endpoints.
type UserHandler struct {
	svc *service.UserService
}

// NewUserHandler constructs the user handler.
func NewUserHandler(svc *service.UserService) *UserHandler { return &UserHandler{svc: svc} }

// Me GET /users/me
func (h *UserHandler) Me(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	res, err := h.svc.GetByID(c.Request.Context(), p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// GetProfile GET /users/:username
func (h *UserHandler) GetProfile(c *gin.Context) {
	username := c.Param("username")
	res, err := h.svc.GetByUsername(c.Request.Context(), username, optionalUserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// UpdateProfile PATCH /users/me
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.UpdateProfile(c.Request.Context(), p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// UploadAvatar POST /users/me/avatar
func (h *UserHandler) UploadAvatar(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		httpx.Error(c, apperr.BadRequest("file is required"))
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		httpx.Error(c, apperr.BadRequest("cannot open file"))
		return
	}
	defer f.Close()
	body, err := io.ReadAll(f)
	if err != nil {
		httpx.Error(c, apperr.Internal("cannot read upload"))
		return
	}
	res, err := h.svc.UploadAvatar(c.Request.Context(), p.UserID, fileHeader.Filename, fileHeader.Header.Get("Content-Type"), body)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Follow POST /users/:username/follow
func (h *UserHandler) Follow(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	res, err := h.svc.Follow(c.Request.Context(), c.Param("username"), p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Unfollow DELETE /users/:username/follow
func (h *UserHandler) Unfollow(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	res, err := h.svc.Unfollow(c.Request.Context(), c.Param("username"), p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
