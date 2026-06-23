package handler

import (
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// SearchHandler routes /search/* endpoints.
type SearchHandler struct {
	svc *service.SearchService
}

// NewSearchHandler constructs the search handler.
func NewSearchHandler(svc *service.SearchService) *SearchHandler {
	return &SearchHandler{svc: svc}
}

// Stories GET /search/stories
func (h *SearchHandler) Stories(c *gin.Context) {
	page, size := pageQuery(c)
	res, err := h.svc.Stories(c.Request.Context(),
		c.Query("q"), c.Query("tag"), c.Query("status"), c.Query("lang"),
		c.DefaultQuery("sort", "relevance"), page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// Users GET /search/users
func (h *SearchHandler) Users(c *gin.Context) {
	page, size := pageQuery(c)
	res, err := h.svc.Users(c.Request.Context(), c.Query("q"), optionalUserID(c), page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
