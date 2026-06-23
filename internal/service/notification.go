package service

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/repository"
	"github.com/google/uuid"
)

// NotificationService wraps notification listing and read-state mutation.
type NotificationService struct {
	notifs repository.NotificationRepository
}

// NewNotificationService constructs a NotificationService.
func NewNotificationService(notifs repository.NotificationRepository) *NotificationService {
	return &NotificationService{notifs: notifs}
}

// List returns paginated notifications for the user.
func (s *NotificationService) List(ctx context.Context, userID uuid.UUID, unreadOnly bool, page, size int) (httpx.PageResponse[dto.NotificationResponse], error) {
	ns, total, err := s.notifs.List(ctx, userID, unreadOnly, size, page*size)
	if err != nil {
		return httpx.PageResponse[dto.NotificationResponse]{}, err
	}
	out := make([]dto.NotificationResponse, 0, len(ns))
	for _, n := range ns {
		out = append(out, dto.NotificationResponse{
			ID: n.ID, Type: n.Type, Payload: json.RawMessage(n.Payload),
			IsRead: n.IsRead, CreatedAt: n.CreatedAt,
		})
	}
	return httpx.NewPage(out, page, size, total), nil
}

// MarkAllRead marks every unread notification as read for the user.
func (s *NotificationService) MarkAllRead(ctx context.Context, userID uuid.UUID) (*dto.MarkReadResponse, error) {
	n, err := s.notifs.MarkAllRead(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &dto.MarkReadResponse{MarkedRead: n}, nil
}

// MarkOneRead marks a single notification as read, asserting ownership.
func (s *NotificationService) MarkOneRead(ctx context.Context, id, userID uuid.UUID) (*dto.SingleReadResponse, error) {
	n, err := s.notifs.MarkOneRead(ctx, userID, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("Notification not found")
	}
	if err != nil {
		return nil, err
	}
	return &dto.SingleReadResponse{ID: n.ID, IsRead: n.IsRead}, nil
}
