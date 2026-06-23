package repository

import (
	"context"
	"errors"
	"time"

	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ReadingRepository owns reading_lists, reading_list_items, reading_progress.
type ReadingRepository interface {
	ListsForUser(ctx context.Context, userID uuid.UUID) ([]*models.ReadingList, map[uuid.UUID]int64, error)
	CreateList(ctx context.Context, userID uuid.UUID, name string) (*models.ReadingList, error)
	EnsureDefaultList(ctx context.Context, userID uuid.UUID) (*models.ReadingList, error)
	FindList(ctx context.Context, id uuid.UUID) (*models.ReadingList, error)
	AddToList(ctx context.Context, listID, storyID uuid.UUID) (time.Time, error)
	RemoveFromList(ctx context.Context, listID, storyID uuid.UUID) error
	UpsertProgress(ctx context.Context, userID, storyID, chapterID uuid.UUID, pct int) (*models.ReadingProgress, error)
	History(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.ReadingProgress, int64, error)
}

type readingRepo struct{ pool *pgxpool.Pool }

// NewReadingRepository constructs the reading repository.
func NewReadingRepository(pool *pgxpool.Pool) ReadingRepository { return &readingRepo{pool: pool} }

func (r *readingRepo) ListsForUser(ctx context.Context, userID uuid.UUID) ([]*models.ReadingList, map[uuid.UUID]int64, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT l.id, l.user_id, l.name, l.is_default, l.created_at,
		       COALESCE((SELECT COUNT(*) FROM reading_list_items i WHERE i.list_id=l.id),0) AS story_count
		FROM reading_lists l WHERE l.user_id=$1 ORDER BY l.is_default DESC, l.created_at ASC`, userID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	out := make([]*models.ReadingList, 0)
	counts := make(map[uuid.UUID]int64)
	for rows.Next() {
		l := &models.ReadingList{}
		var sc int64
		if err := rows.Scan(&l.ID, &l.UserID, &l.Name, &l.IsDefault, &l.CreatedAt, &sc); err != nil {
			return nil, nil, err
		}
		counts[l.ID] = sc
		out = append(out, l)
	}
	return out, counts, rows.Err()
}

func (r *readingRepo) CreateList(ctx context.Context, userID uuid.UUID, name string) (*models.ReadingList, error) {
	l := &models.ReadingList{}
	row := r.pool.QueryRow(ctx,
		`INSERT INTO reading_lists (user_id, name) VALUES ($1,$2)
		 RETURNING id, user_id, name, is_default, created_at`, userID, name)
	if err := row.Scan(&l.ID, &l.UserID, &l.Name, &l.IsDefault, &l.CreatedAt); err != nil {
		return nil, err
	}
	return l, nil
}

func (r *readingRepo) EnsureDefaultList(ctx context.Context, userID uuid.UUID) (*models.ReadingList, error) {
	l := &models.ReadingList{}
	row := r.pool.QueryRow(ctx,
		`SELECT id, user_id, name, is_default, created_at FROM reading_lists
		 WHERE user_id=$1 AND is_default=true LIMIT 1`, userID)
	err := row.Scan(&l.ID, &l.UserID, &l.Name, &l.IsDefault, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		row = r.pool.QueryRow(ctx,
			`INSERT INTO reading_lists (user_id, name, is_default) VALUES ($1,'Library',true)
			 RETURNING id, user_id, name, is_default, created_at`, userID)
		if err := row.Scan(&l.ID, &l.UserID, &l.Name, &l.IsDefault, &l.CreatedAt); err != nil {
			return nil, err
		}
		return l, nil
	}
	return l, err
}

func (r *readingRepo) FindList(ctx context.Context, id uuid.UUID) (*models.ReadingList, error) {
	l := &models.ReadingList{}
	row := r.pool.QueryRow(ctx,
		`SELECT id, user_id, name, is_default, created_at FROM reading_lists WHERE id=$1`, id)
	err := row.Scan(&l.ID, &l.UserID, &l.Name, &l.IsDefault, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return l, err
}

func (r *readingRepo) AddToList(ctx context.Context, listID, storyID uuid.UUID) (time.Time, error) {
	var t time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO reading_list_items (list_id, story_id) VALUES ($1,$2)
		ON CONFLICT (list_id, story_id) DO UPDATE SET added_at = reading_list_items.added_at
		RETURNING added_at`, listID, storyID).Scan(&t)
	return t, err
}

func (r *readingRepo) RemoveFromList(ctx context.Context, listID, storyID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM reading_list_items WHERE list_id=$1 AND story_id=$2`, listID, storyID)
	return err
}

func (r *readingRepo) UpsertProgress(ctx context.Context, userID, storyID, chapterID uuid.UUID, pct int) (*models.ReadingProgress, error) {
	p := &models.ReadingProgress{}
	row := r.pool.QueryRow(ctx, `
		INSERT INTO reading_progress (user_id, story_id, chapter_id, progress_pct, last_read_at)
		VALUES ($1,$2,$3,$4, NOW())
		ON CONFLICT (user_id, story_id) DO UPDATE
		  SET chapter_id=EXCLUDED.chapter_id,
		      progress_pct=EXCLUDED.progress_pct,
		      last_read_at=NOW()
		RETURNING user_id, story_id, chapter_id, progress_pct, last_read_at`,
		userID, storyID, chapterID, pct)
	if err := row.Scan(&p.UserID, &p.StoryID, &p.ChapterID, &p.ProgressPct, &p.LastReadAt); err != nil {
		return nil, err
	}
	return p, nil
}

func (r *readingRepo) History(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*models.ReadingProgress, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM reading_progress WHERE user_id=$1`, userID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT user_id, story_id, chapter_id, progress_pct, last_read_at FROM reading_progress
		 WHERE user_id=$1 ORDER BY last_read_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]*models.ReadingProgress, 0)
	for rows.Next() {
		p := &models.ReadingProgress{}
		if err := rows.Scan(&p.UserID, &p.StoryID, &p.ChapterID, &p.ProgressPct, &p.LastReadAt); err != nil {
			return nil, 0, err
		}
		out = append(out, p)
	}
	return out, total, rows.Err()
}
