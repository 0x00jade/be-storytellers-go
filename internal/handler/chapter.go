package handler

import (
	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// ChapterHandler routes /stories/:slug/chapters/* endpoints.
type ChapterHandler struct {
	svc *service.ChapterService
}

// NewChapterHandler constructs the chapter handler.
func NewChapterHandler(svc *service.ChapterService) *ChapterHandler {
	return &ChapterHandler{svc: svc}
}

// List GET /stories/:slug/chapters
func (h *ChapterHandler) List(c *gin.Context) {
	page, size := pageQuery(c)
	res, err := h.svc.List(c.Request.Context(), c.Param("slug"), optionalUserID(c), page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Create POST /stories/:slug/chapters
func (h *ChapterHandler) Create(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	var req dto.CreateChapterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Create(c.Request.Context(), c.Param("slug"), p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, res)
}

// Read GET /stories/:slug/chapters/:number
func (h *ChapterHandler) Read(c *gin.Context) {
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	res, err := h.svc.Read(c.Request.Context(), c.Param("slug"), n, optionalUserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Update PATCH /stories/:slug/chapters/:number
func (h *ChapterHandler) Update(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	var req dto.UpdateChapterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Update(c.Request.Context(), c.Param("slug"), n, p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Delete DELETE /stories/:slug/chapters/:number
func (h *ChapterHandler) Delete(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), c.Param("slug"), n, p.UserID); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

// Publish POST /stories/:slug/chapters/:number/publish
func (h *ChapterHandler) Publish(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	var req dto.PublishRequest
	_ = c.ShouldBindJSON(&req) // body is optional
	res, err := h.svc.Publish(c.Request.Context(), c.Param("slug"), n, p.UserID, &req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Autosave POST /stories/:slug/chapters/:number/autosave
func (h *ChapterHandler) Autosave(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	var req dto.AutosaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Autosave(c.Request.Context(), c.Param("slug"), n, p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// SaveContent PUT /stories/:slug/chapters/:number/content
func (h *ChapterHandler) SaveContent(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	var req dto.SaveContentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.SaveContent(c.Request.Context(), c.Param("slug"), n, p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// ListVersions GET /stories/:slug/chapters/:number/versions
func (h *ChapterHandler) ListVersions(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	res, err := h.svc.ListVersions(c.Request.Context(), c.Param("slug"), n, p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// GetVersion GET /stories/:slug/chapters/:number/versions/:versionNumber
func (h *ChapterHandler) GetVersion(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	v, ok := intParam(c, "versionNumber")
	if !ok {
		return
	}
	res, err := h.svc.GetVersion(c.Request.Context(), c.Param("slug"), n, v, p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
