package repository

import (
	"context"
	"errors"

	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TagRepository owns the tags table + the story_tags join table.
type TagRepository interface {
	All(ctx context.Context) ([]*models.Tag, error)
	Search(ctx context.Context, q string) ([]*models.Tag, error)
	UpsertManyByName(ctx context.Context, names []string) ([]*models.Tag, error)
	TagsForStory(ctx context.Context, storyID uuid.UUID) ([]*models.Tag, error)
	TagsForStoryIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]*models.Tag, error)
	ReplaceStoryTags(ctx context.Context, storyID uuid.UUID, tagIDs []int) error
}

type tagRepo struct{ pool *pgxpool.Pool }

// NewTagRepository constructs the tag repository.
func NewTagRepository(pool *pgxpool.Pool) TagRepository { return &tagRepo{pool: pool} }

func scanTag(row pgx.Row) (*models.Tag, error) {
	t := &models.Tag{}
	err := row.Scan(&t.ID, &t.Name, &t.Slug)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return t, err
}

func (r *tagRepo) All(ctx context.Context) ([]*models.Tag, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, slug FROM tags ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Tag, 0)
	for rows.Next() {
		t, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *tagRepo) Search(ctx context.Context, q string) ([]*models.Tag, error) {
	pattern := "%" + q + "%"
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, slug FROM tags WHERE name ILIKE $1 OR slug ILIKE $1 ORDER BY name ASC LIMIT 50`, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Tag, 0)
	for rows.Next() {
		t, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// UpsertManyByName inserts any unknown tag names and returns all matching tags.
// Slugs are derived from a simple lowercase-hyphen normalisation done by callers.
func (r *tagRepo) UpsertManyByName(ctx context.Context, names []string) ([]*models.Tag, error) {
	if len(names) == 0 {
		return nil, nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, n := range names {
		_, err := tx.Exec(ctx,
			`INSERT INTO tags (name, slug) VALUES ($1, $2)
			 ON CONFLICT (name) DO NOTHING`, n, slugifyTagName(n))
		if err != nil {
			return nil, err
		}
	}
	rows, err := tx.Query(ctx, `SELECT id, name, slug FROM tags WHERE name = ANY($1)`, names)
	if err != nil {
		return nil, err
	}
	out := make([]*models.Tag, 0, len(names))
	for rows.Next() {
		t, err := scanTag(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, tx.Commit(ctx)
}

func (r *tagRepo) TagsForStory(ctx context.Context, storyID uuid.UUID) ([]*models.Tag, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT t.id, t.name, t.slug FROM tags t JOIN story_tags st ON st.tag_id=t.id WHERE st.story_id=$1`, storyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]*models.Tag, 0)
	for rows.Next() {
		t, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *tagRepo) TagsForStoryIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]*models.Tag, error) {
	out := make(map[uuid.UUID][]*models.Tag, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT st.story_id, t.id, t.name, t.slug
		   FROM story_tags st JOIN tags t ON t.id=st.tag_id
		   WHERE st.story_id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sid uuid.UUID
		t := &models.Tag{}
		if err := rows.Scan(&sid, &t.ID, &t.Name, &t.Slug); err != nil {
			return nil, err
		}
		out[sid] = append(out[sid], t)
	}
	return out, rows.Err()
}

func (r *tagRepo) ReplaceStoryTags(ctx context.Context, storyID uuid.UUID, tagIDs []int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `DELETE FROM story_tags WHERE story_id=$1`, storyID); err != nil {
		return err
	}
	for _, id := range tagIDs {
		if _, err := tx.Exec(ctx,
			`INSERT INTO story_tags (story_id, tag_id) VALUES ($1,$2)`, storyID, id); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// slugifyTagName is intentionally small and local — tag slugs are admin-set
// for seed data; user-created tags get a best-effort slug derived here.
func slugifyTagName(name string) string {
	// avoid importing util to keep repository free of higher-level deps
	out := make([]rune, 0, len(name))
	prevDash := false
	for _, r := range name {
		switch {
		case r >= 'A' && r <= 'Z':
			out = append(out, r+('a'-'A'))
			prevDash = false
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			out = append(out, r)
			prevDash = false
		default:
			if !prevDash {
				out = append(out, '-')
				prevDash = true
			}
		}
	}
	s := string(out)
	for len(s) > 0 && s[0] == '-' {
		s = s[1:]
	}
	for len(s) > 0 && s[len(s)-1] == '-' {
		s = s[:len(s)-1]
	}
	return s
}
