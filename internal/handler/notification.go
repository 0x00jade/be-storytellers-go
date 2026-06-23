package handler

import (
	"strconv"

	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/service"
	"github.com/gin-gonic/gin"
)

// NotificationHandler routes /me/notifications/* endpoints.
type NotificationHandler struct {
	svc *service.NotificationService
}

// NewNotificationHandler constructs the notification handler.
func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// List GET /me/notifications
func (h *NotificationHandler) List(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	page, size := pageQuery(c)
	unread, _ := strconv.ParseBool(c.DefaultQuery("unread", "false"))
	res, err := h.svc.List(c.Request.Context(), p.UserID, unread, page, size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// MarkAllRead PATCH /me/notifications/read
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	res, err := h.svc.MarkAllRead(c.Request.Context(), p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

// MarkOneRead PATCH /me/notifications/:id/read
func (h *NotificationHandler) MarkOneRead(c *gin.Context) {
	p := principalOrAbort(c)
	if p == nil {
		return
	}
	id, ok := uuidParam(c, "id")
	if !ok {
		return
	}
	res, err := h.svc.MarkOneRead(c.Request.Context(), id, p.UserID)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}
