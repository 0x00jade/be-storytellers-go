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

// ChapterRepository owns the chapters + chapter_versions tables.
type ChapterRepository interface {
	Create(ctx context.Context, storyID uuid.UUID, title string, number int) (*models.Chapter, error)
	FindByStoryAndNumber(ctx context.Context, storyID uuid.UUID, number int) (*models.Chapter, error)
	NextChapterNumber(ctx context.Context, storyID uuid.UUID) (int, error)
	List(ctx context.Context, storyID uuid.UUID, includeDrafts bool, limit, offset int) ([]*models.Chapter, int64, error)
	UpdateTitle(ctx context.Context, id uuid.UUID, title string) (*models.Chapter, error)
	UpdateContent(ctx context.Context, id uuid.UUID, content string, wordCount int) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status string, publishedAt *time.Time) (*models.Chapter, error)
	Delete(ctx context.Context, id uuid.UUID) error
	CreateVersion(ctx context.Context, chapterID uuid.UUID, content string, wordCount int, isPublished bool, savedBy *uuid.UUID) (*models.ChapterVersion, error)
	NextVersionNumber(ctx context.Context, chapterID uuid.UUID) (int, error)
	ListVersions(ctx context.Context, chapterID uuid.UUID) ([]*models.ChapterVersion, error)
	GetVersion(ctx context.Context, chapterID uuid.UUID, versionNumber int) (*models.ChapterVersion, error)
}

type chapterRepo struct{ pool *pgxpool.Pool }

// NewChapterRepository constructs the chapter repository.
func NewChapterRepository(pool *pgxpool.Pool) ChapterRepository { return &chapterRepo{pool: pool} }

const chapterCols = `id, story_id, title, content, chapter_number, word_count, status, published_at, created_at, updated_at`

func scanChapter(row pgx.Row) (*models.Chapter, error) {
	c := &models.Chapter{}
	err := row.Scan(&c.ID, &c.StoryID, &c.Title, &c.Content, &c.ChapterNumber,
		&c.WordCount, &c.Status, &c.PublishedAt, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return c, err
}

func (r *chapterRepo) Create(ctx context.Context, storyID uuid.UUID, title string, number int) (*models.Chapter, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO chapters (story_id, title, chapter_number, status)
		VALUES ($1,$2,$3,'DRAFT')
		RETURNING `+chapterCols, storyID, title, number)
	return scanChapter(row)
}

func (r *chapterRepo) FindByStoryAndNumber(ctx context.Context, storyID uuid.UUID, number int) (*models.Chapter, error) {
	return scanChapter(r.pool.QueryRow(ctx,
		`SELECT `+chapterCols+` FROM chapters WHERE story_id=$1 AND chapter_number=$2`, storyID, number))
}

func (r *chapterRepo) NextChapterNumber(ctx context.Context, storyID uuid.UUID) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(MAX(chapter_number),0) + 1 FROM chapters WHERE story_id=$1`, storyID).Scan(&n)
	return n, err
}

func (r *chapterRepo) List(ctx context.Context, storyID uuid.UUID, includeDrafts bool, limit, offset int) ([]*models.Chapter, int64, error) {
	statusCond := `AND status='PUBLISHED'`
	if includeDrafts {
		statusCond = ``
	}
	var total int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM chapters WHERE story_id=$1 `+statusCond, storyID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+chapterCols+` FROM chapters WHERE story_id=$1 `+statusCond+`
		 ORDER BY chapter_number ASC LIMIT $2 OFFSET $3`, storyID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]*models.Chapter, 0)
	for rows.Next() {
		c, err := scanChapter(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}

func (r *chapterRepo) UpdateTitle(ctx context.Context, id uuid.UUID, title string) (*models.Chapter, error) {
	return scanChapter(r.pool.QueryRow(ctx,
		`UPDATE chapters SET title=$2, updated_at=NOW() WHERE id=$1 RETURNING `+chapterCols, id, title))
}

func (r *chapterRepo) UpdateContent(ctx context.Context, id uuid.UUID, content string, wordCount int) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE chapters SET content=$2, word_count=$3, updated_at=NOW() WHERE id=$1`, id, content, wordCount)
	return err
}

func (r *chapterRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string, publishedAt *time.Time) (*models.Chapter, error) {
	return scanChapter(r.pool.QueryRow(ctx,
		`UPDATE chapters SET status=$2, published_at=$3, updated_at=NOW() WHERE id=$1 RETURNING `+chapterCols,
		id, status, publishedAt))
}

func (r *chapterRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM chapters WHERE id=$1`, id)
	return err
}

func (r *chapterRepo) CreateVersion(ctx context.Context, chapterID uuid.UUID, content string, wordCount int, isPublished bool, savedBy *uuid.UUID) (*models.ChapterVersion, error) {
	next, err := r.NextVersionNumber(ctx, chapterID)
	if err != nil {
		return nil, err
	}
	v := &models.ChapterVersion{}
	row := r.pool.QueryRow(ctx, `
		INSERT INTO chapter_versions (chapter_id, version_number, content_url, content, word_count, is_published, saved_by)
		VALUES ($1,$2,'',$3,$4,$5,$6)
		RETURNING id, chapter_id, version_number, content, word_count, is_published, saved_by, created_at`,
		chapterID, next, content, wordCount, isPublished, savedBy)
	if err := row.Scan(&v.ID, &v.ChapterID, &v.VersionNumber, &v.Content,
		&v.WordCount, &v.IsPublished, &v.SavedBy, &v.CreatedAt); err != nil {
		return nil, err
	}
	return v, nil
}

func (r *chapterRepo) NextVersionNumber(ctx context.Context, chapterID uuid.UUID) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(MAX(version_number),0) + 1 FROM chapter_versions WHERE chapter_id=$1`, chapterID).Scan(&n)
	return n, err
}

func (r *chapterRepo) ListVersions(ctx context.Context, chapterID uuid.UUID) ([]*models.ChapterVersion, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, chapter_id, version_number, content, word_count, is_published, saved_by, created_at
		FROM chapter_versions WHERE chapter_id=$1 ORDER BY version_number DESC`, chapterID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.ChapterVersion, 0)
	for rows.Next() {
		v := &models.ChapterVersion{}
		if err := rows.Scan(&v.ID, &v.ChapterID, &v.VersionNumber, &v.Content,
			&v.WordCount, &v.IsPublished, &v.SavedBy, &v.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *chapterRepo) GetVersion(ctx context.Context, chapterID uuid.UUID, versionNumber int) (*models.ChapterVersion, error) {
	v := &models.ChapterVersion{}
	row := r.pool.QueryRow(ctx, `
		SELECT id, chapter_id, version_number, content, word_count, is_published, saved_by, created_at
		FROM chapter_versions WHERE chapter_id=$1 AND version_number=$2`, chapterID, versionNumber)
	err := row.Scan(&v.ID, &v.ChapterID, &v.VersionNumber, &v.Content,
		&v.WordCount, &v.IsPublished, &v.SavedBy, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return v, err
}
