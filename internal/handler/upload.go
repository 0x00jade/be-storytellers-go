package handler

import (
	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// UploadHandler routes /upload/* endpoints.
type UploadHandler struct {
	svc *service.UploadService
}

// NewUploadHandler constructs the upload handler.
func NewUploadHandler(svc *service.UploadService) *UploadHandler { return &UploadHandler{svc: svc} }

// Presign POST /upload/presign
func (h *UploadHandler) Presign(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	var req dto.PresignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.Error(c, apperr.BadRequest(err.Error()))
		return
	}
	res, err := h.svc.Presign(c.Request.Context(), p.UserID, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
