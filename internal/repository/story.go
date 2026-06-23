package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StoryRepository owns the stories table and its association tables.
type StoryRepository interface {
	Create(ctx context.Context, s *models.Story) (*models.Story, error)
	FindBySlug(ctx context.Context, slug string) (*models.Story, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Story, error)
	SlugExists(ctx context.Context, slug string) (bool, error)
	Update(ctx context.Context, s *models.Story) (*models.Story, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Browse(ctx context.Context, filter BrowseFilter) ([]*models.Story, int64, error)
	ByAuthor(ctx context.Context, authorID uuid.UUID, limit, offset int) ([]*models.Story, int64, error)
	FeedByAuthors(ctx context.Context, authorIDs []uuid.UUID, limit, offset int) ([]*models.Story, int64, error)
	Search(ctx context.Context, q string, filter BrowseFilter) ([]*models.Story, int64, error)
}

// BrowseFilter holds query parameters for listing stories.
type BrowseFilter struct {
	Tag        string
	Status     string
	Language   string
	Sort       string // newest | popular | updated | relevance (search)
	Mature     bool
	Limit      int
	Offset     int
}

type storyRepo struct{ pool *pgxpool.Pool }

// NewStoryRepository constructs the story repository.
func NewStoryRepository(pool *pgxpool.Pool) StoryRepository { return &storyRepo{pool: pool} }

const storyCols = `id, author_id, title, slug, description, cover_image_url, language, status, visibility, maturity_rating, view_count, word_count, chapter_count, created_at, updated_at`

func scanStory(row pgx.Row) (*models.Story, error) {
	s := &models.Story{}
	err := row.Scan(&s.ID, &s.AuthorID, &s.Title, &s.Slug, &s.Description, &s.CoverImageURL,
		&s.Language, &s.Status, &s.Visibility, &s.MaturityRating,
		&s.ViewCount, &s.WordCount, &s.ChapterCount, &s.CreatedAt, &s.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return s, err
}

func (r *storyRepo) Create(ctx context.Context, s *models.Story) (*models.Story, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO stories (author_id, title, slug, description, language, status, visibility, maturity_rating)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING `+storyCols,
		s.AuthorID, s.Title, s.Slug, s.Description, s.Language, s.Status, s.Visibility, s.MaturityRating)
	return scanStory(row)
}

func (r *storyRepo) FindBySlug(ctx context.Context, slug string) (*models.Story, error) {
	return scanStory(r.pool.QueryRow(ctx, `SELECT `+storyCols+` FROM stories WHERE slug=$1`, slug))
}

func (r *storyRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.Story, error) {
	return scanStory(r.pool.QueryRow(ctx, `SELECT `+storyCols+` FROM stories WHERE id=$1`, id))
}

func (r *storyRepo) SlugExists(ctx context.Context, slug string) (bool, error) {
	var v bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM stories WHERE slug=$1)`, slug).Scan(&v)
	return v, err
}

func (r *storyRepo) Update(ctx context.Context, s *models.Story) (*models.Story, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE stories SET
		  title=$2, description=$3, cover_image_url=$4, language=$5,
		  status=$6, visibility=$7, maturity_rating=$8, updated_at=NOW()
		WHERE id=$1
		RETURNING `+storyCols,
		s.ID, s.Title, s.Description, s.CoverImageURL, s.Language,
		s.Status, s.Visibility, s.MaturityRating)
	return scanStory(row)
}

func (r *storyRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM stories WHERE id=$1`, id)
	return err
}

func buildBrowseSQL(base string, f BrowseFilter, args *[]any) string {
	conds := []string{`s.visibility = 'PUBLIC'`}
	if f.Status != "" {
		*args = append(*args, f.Status)
		conds = append(conds, fmt.Sprintf(`s.status = $%d`, len(*args)))
	}
	if f.Language != "" {
		*args = append(*args, f.Language)
		conds = append(conds, fmt.Sprintf(`s.language = $%d`, len(*args)))
	}
	if !f.Mature {
		conds = append(conds, `s.maturity_rating <> 'MATURE'`)
	}
	if f.Tag != "" {
		*args = append(*args, f.Tag)
		conds = append(conds, fmt.Sprintf(
			`EXISTS (SELECT 1 FROM story_tags st JOIN tags t ON t.id=st.tag_id WHERE st.story_id=s.id AND (t.slug=$%d OR t.name=$%d))`,
			len(*args), len(*args)))
	}
	where := "WHERE " + strings.Join(conds, " AND ")
	order := orderByForSort(f.Sort)
	return fmt.Sprintf("%s %s %s LIMIT $%d OFFSET $%d",
		base, where, order, len(*args)+1, len(*args)+2)
}

func orderByForSort(sort string) string {
	switch sort {
	case "popular":
		return "ORDER BY s.view_count DESC, s.created_at DESC"
	case "updated":
		return "ORDER BY s.updated_at DESC"
	case "relevance":
		return "" // caller adds custom rank
	default:
		return "ORDER BY s.created_at DESC"
	}
}

func (r *storyRepo) Browse(ctx context.Context, f BrowseFilter) ([]*models.Story, int64, error) {
	args := []any{}
	countSQL := buildBrowseSQL(`SELECT COUNT(*) FROM stories s`, f, &args)
	// strip the LIMIT/OFFSET tail from countSQL by truncating at the LIMIT marker
	idx := strings.LastIndex(countSQL, "LIMIT")
	countSQL = countSQL[:idx]
	var total int64
	if err := r.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.Limit, f.Offset)
	listSQL := buildBrowseSQL(`SELECT `+aliasCols("s")+` FROM stories s`, f, &args)
	rows, err := r.pool.Query(ctx, listSQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return scanStories(rows, total)
}

func (r *storyRepo) ByAuthor(ctx context.Context, authorID uuid.UUID, limit, offset int) ([]*models.Story, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM stories WHERE author_id=$1 AND visibility='PUBLIC'`, authorID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+storyCols+` FROM stories WHERE author_id=$1 AND visibility='PUBLIC'
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, authorID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return scanStoriesPlain(rows, total)
}

func (r *storyRepo) FeedByAuthors(ctx context.Context, ids []uuid.UUID, limit, offset int) ([]*models.Story, int64, error) {
	if len(ids) == 0 {
		return []*models.Story{}, 0, nil
	}
	var total int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM stories WHERE author_id = ANY($1) AND visibility='PUBLIC'`, ids).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+storyCols+` FROM stories WHERE author_id = ANY($1) AND visibility='PUBLIC'
		 ORDER BY updated_at DESC LIMIT $2 OFFSET $3`, ids, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return scanStoriesPlain(rows, total)
}

func (r *storyRepo) Search(ctx context.Context, q string, f BrowseFilter) ([]*models.Story, int64, error) {
	args := []any{q}
	conds := []string{`s.visibility = 'PUBLIC'`, `s.search_vector @@ plainto_tsquery('english', $1)`}
	if f.Status != "" {
		args = append(args, f.Status)
		conds = append(conds, fmt.Sprintf(`s.status = $%d`, len(args)))
	}
	if f.Language != "" {
		args = append(args, f.Language)
		conds = append(conds, fmt.Sprintf(`s.language = $%d`, len(args)))
	}
	if f.Tag != "" {
		args = append(args, f.Tag)
		conds = append(conds, fmt.Sprintf(
			`EXISTS (SELECT 1 FROM story_tags st JOIN tags t ON t.id=st.tag_id WHERE st.story_id=s.id AND (t.slug=$%d OR t.name=$%d))`,
			len(args), len(args)))
	}
	where := "WHERE " + strings.Join(conds, " AND ")
	order := "ORDER BY ts_rank(s.search_vector, plainto_tsquery('english', $1)) DESC, s.created_at DESC"
	switch f.Sort {
	case "popular":
		order = "ORDER BY s.view_count DESC"
	case "newest":
		order = "ORDER BY s.created_at DESC"
	}

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM stories s `+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	args = append(args, f.Limit, f.Offset)
	sql := `SELECT ` + aliasCols("s") + ` FROM stories s ` + where + ` ` + order +
		fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return scanStories(rows, total)
}

func aliasCols(alias string) string {
	parts := strings.Split(storyCols, ", ")
	for i, p := range parts {
		parts[i] = alias + "." + p
	}
	return strings.Join(parts, ", ")
}

func scanStories(rows pgx.Rows, total int64) ([]*models.Story, int64, error) {
	out := make([]*models.Story, 0)
	for rows.Next() {
		s, err := scanStory(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, s)
	}
	return out, total, rows.Err()
}

// scanStoriesPlain is for queries that don't alias columns.
func scanStoriesPlain(rows pgx.Rows, total int64) ([]*models.Story, int64, error) {
	return scanStories(rows, total)
}
