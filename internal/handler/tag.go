package handler

import (
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// TagHandler routes /tags and /search/tags.
type TagHandler struct {
	svc *service.TagService
}

// NewTagHandler constructs the tag handler.
func NewTagHandler(svc *service.TagService) *TagHandler { return &TagHandler{svc: svc} }

// List GET /tags
func (h *TagHandler) List(c *gin.Context) {
	res, err := h.svc.All(c.Request.Context())
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Search GET /search/tags?q=...
func (h *TagHandler) Search(c *gin.Context) {
	res, err := h.svc.Search(c.Request.Context(), c.Query("q"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
