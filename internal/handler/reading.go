package handler

import (
	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// ReadingHandler routes /me/library, /me/reading-progress, /me/reading-history.
type ReadingHandler struct {
	svc *service.ReadingService
}

// NewReadingHandler constructs the reading handler.
func NewReadingHandler(svc *service.ReadingService) *ReadingHandler {
	return &ReadingHandler{svc: svc}
}

// GetLists GET /me/library
func (h *ReadingHandler) GetLists(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	res, err := h.svc.GetLists(c.Request.Context(), p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// CreateList POST /me/library
func (h *ReadingHandler) CreateList(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	var req dto.CreateListRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.CreateList(c.Request.Context(), p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, res)
}

// AddToList POST /me/library/:listId/stories/:storyId
func (h *ReadingHandler) AddToList(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	listID, ok := uuidParam(c, "listId")
	if !ok {
		return
	}
	storyID, ok := uuidParam(c, "storyId")
	if !ok {
		return
	}
	res, err := h.svc.AddToList(c.Request.Context(), listID, storyID, p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// RemoveFromList DELETE /me/library/:listId/stories/:storyId
func (h *ReadingHandler) RemoveFromList(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	listID, ok := uuidParam(c, "listId")
	if !ok {
		return
	}
	storyID, ok := uuidParam(c, "storyId")
	if !ok {
		return
	}
	if err := h.svc.RemoveFromList(c.Request.Context(), listID, storyID, p.UserID); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

// UpsertProgress PUT /me/reading-progress/:storyId
func (h *ReadingHandler) UpsertProgress(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	storyID, ok := uuidParam(c, "storyId")
	if !ok {
		return
	}
	var req dto.ProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.UpsertProgress(c.Request.Context(), p.UserID, storyID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// History GET /me/reading-history
func (h *ReadingHandler) History(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	page, size := pageQuery(c)
	res, err := h.svc.GetHistory(c.Request.Context(), p.UserID, page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
