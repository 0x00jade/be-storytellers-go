package handler

import (
	"io"
	"strconv"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// StoryHandler routes /stories/* endpoints.
type StoryHandler struct {
	svc *service.StoryService
}

// NewStoryHandler constructs the story handler.
func NewStoryHandler(svc *service.StoryService) *StoryHandler { return &StoryHandler{svc: svc} }

// Browse GET /stories
func (h *StoryHandler) Browse(c *gin.Context) {
	page, size := pageQuery(c)
	mature, _ := strconv.ParseBool(c.DefaultQuery("mature", "false"))
	res, err := h.svc.Browse(c.Request.Context(),
		c.Query("tag"), c.Query("status"), c.Query("lang"),
		c.DefaultQuery("sort", "newest"), mature, page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Create POST /stories
func (h *StoryHandler) Create(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	var req dto.CreateStoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Create(c.Request.Context(), p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, res)
}

// GetBySlug GET /stories/:slug
func (h *StoryHandler) GetBySlug(c *gin.Context) {
	res, err := h.svc.GetBySlug(c.Request.Context(), c.Param("slug"), optionalUserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Update PATCH /stories/:slug
func (h *StoryHandler) Update(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	var req dto.UpdateStoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Update(c.Request.Context(), c.Param("slug"), p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Delete DELETE /stories/:slug
func (h *StoryHandler) Delete(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), c.Param("slug"), p.UserID); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

// UploadCover POST /stories/:slug/cover
func (h *StoryHandler) UploadCover(c *gin.Context) {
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
	res, err := h.svc.UploadCover(c.Request.Context(), c.Param("slug"), p.UserID,
		fileHeader.Filename, fileHeader.Header.Get("Content-Type"), body)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// UpdateCover PATCH /stories/:slug/cover
func (h *StoryHandler) UpdateCover(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	var req dto.UpdateCoverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.UpdateCover(c.Request.Context(), c.Param("slug"), p.UserID, req.CoverImageURL)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// ReplaceTags PUT /stories/:slug/tags
func (h *StoryHandler) ReplaceTags(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	var req dto.ReplaceTagsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.ReplaceTags(c.Request.Context(), c.Param("slug"), p.UserID, req.TagNames)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// AuthorStories GET /users/:username/stories
func (h *StoryHandler) AuthorStories(c *gin.Context) {
	page, size := pageQuery(c)
	res, err := h.svc.AuthorStories(c.Request.Context(), c.Param("username"), page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Feed GET /users/me/feed
func (h *StoryHandler) Feed(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	page, size := pageQuery(c)
	res, err := h.svc.Feed(c.Request.Context(), p.UserID, page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
