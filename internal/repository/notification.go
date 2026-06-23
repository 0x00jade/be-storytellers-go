package repository

import (
	"context"
	"errors"

	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NotificationRepository owns the notifications table.
type NotificationRepository interface {
	List(ctx context.Context, userID uuid.UUID, unreadOnly bool, limit, offset int) ([]*models.Notification, int64, error)
	MarkAllRead(ctx context.Context, userID uuid.UUID) (int, error)
	MarkOneRead(ctx context.Context, userID, id uuid.UUID) (*models.Notification, error)
}

type notifRepo struct{ pool *pgxpool.Pool }

// NewNotificationRepository constructs the notification repository.
func NewNotificationRepository(pool *pgxpool.Pool) NotificationRepository {
	return &notifRepo{pool: pool}
}

const notifCols = `id, user_id, type, payload::text, is_read, created_at`

func (r *notifRepo) List(ctx context.Context, userID uuid.UUID, unreadOnly bool, limit, offset int) ([]*models.Notification, int64, error) {
	cond := ""
	if unreadOnly {
		cond = `AND is_read=false`
	}
	var total int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM notifications WHERE user_id=$1 `+cond, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+notifCols+` FROM notifications WHERE user_id=$1 `+cond+`
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]*models.Notification, 0)
	for rows.Next() {
		n := &models.Notification{}
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Payload, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, n)
	}
	return out, total, rows.Err()
}

func (r *notifRepo) MarkAllRead(ctx context.Context, userID uuid.UUID) (int, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE notifications SET is_read=true WHERE user_id=$1 AND is_read=false`, userID)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (r *notifRepo) MarkOneRead(ctx context.Context, userID, id uuid.UUID) (*models.Notification, error) {
	n := &models.Notification{}
	row := r.pool.QueryRow(ctx, `
		UPDATE notifications SET is_read=true WHERE id=$1 AND user_id=$2
		RETURNING `+notifCols, id, userID)
	err := row.Scan(&n.ID, &n.UserID, &n.Type, &n.Payload, &n.IsRead, &n.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return n, err
}
