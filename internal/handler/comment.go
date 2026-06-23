package handler

import (
	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// CommentHandler routes /comments/* and /stories/:slug/chapters/:number/comments.
type CommentHandler struct {
	svc *service.CommentService
}

// NewCommentHandler constructs the comment handler.
func NewCommentHandler(svc *service.CommentService) *CommentHandler {
	return &CommentHandler{svc: svc}
}

// ListTopLevel GET /stories/:slug/chapters/:number/comments
func (h *CommentHandler) ListTopLevel(c *gin.Context) {
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	page, size := pageQuery(c)
	sort := c.DefaultQuery("sort", "newest")
	res, err := h.svc.ListTopLevel(c.Request.Context(), c.Param("slug"), n, sort, optionalUserID(c), page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// ListReplies GET /comments/:id/replies
func (h *CommentHandler) ListReplies(c *gin.Context) {
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	page, size := pageQuery(c)
	res, err := h.svc.ListReplies(c.Request.Context(), id, optionalUserID(c), page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Create POST /stories/:slug/chapters/:number/comments
func (h *CommentHandler) Create(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	n, ok := intParam(c, "number")
	if !ok {
		return
	}
	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Create(c.Request.Context(), c.Param("slug"), n, p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, res)
}

// Update PATCH /comments/:id
func (h *CommentHandler) Update(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	var req dto.UpdateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Update(c.Request.Context(), id, p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Delete DELETE /comments/:id
func (h *CommentHandler) Delete(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id, p.UserID); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

// Vote POST /comments/:id/vote
func (h *CommentHandler) Vote(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	var req dto.VoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Vote(c.Request.Context(), id, p.UserID, req.Vote)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
