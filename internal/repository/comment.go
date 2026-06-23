package repository

import (
	"context"
	"errors"

	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CommentRepository owns comments + comment_votes.
type CommentRepository interface {
	Create(ctx context.Context, chapterID, userID uuid.UUID, parentID *uuid.UUID, content string) (*models.Comment, error)
	FindByID(ctx context.Context, id uuid.UUID) (*models.Comment, error)
	UpdateContent(ctx context.Context, id uuid.UUID, content string) (*models.Comment, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	ListTopLevel(ctx context.Context, chapterID uuid.UUID, sort string, limit, offset int) ([]*models.Comment, int64, error)
	ListReplies(ctx context.Context, parentID uuid.UUID, limit, offset int) ([]*models.Comment, int64, error)
	ReplyCount(ctx context.Context, parentID uuid.UUID) (int64, error)

	UpsertVote(ctx context.Context, commentID, userID uuid.UUID, vote int) (newVoteCount int, userVote *int, err error)
	UserVotes(ctx context.Context, userID uuid.UUID, commentIDs []uuid.UUID) (map[uuid.UUID]int, error)
}

type commentRepo struct{ pool *pgxpool.Pool }

// NewCommentRepository constructs the comment repository.
func NewCommentRepository(pool *pgxpool.Pool) CommentRepository { return &commentRepo{pool: pool} }

const commentCols = `id, chapter_id, user_id, parent_id, content, vote_count, is_deleted, created_at, updated_at`

func scanComment(row pgx.Row) (*models.Comment, error) {
	c := &models.Comment{}
	err := row.Scan(&c.ID, &c.ChapterID, &c.UserID, &c.ParentID, &c.Content,
		&c.VoteCount, &c.IsDeleted, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return c, err
}

func (r *commentRepo) Create(ctx context.Context, chapterID, userID uuid.UUID, parentID *uuid.UUID, content string) (*models.Comment, error) {
	return scanComment(r.pool.QueryRow(ctx, `
		INSERT INTO comments (chapter_id, user_id, parent_id, content)
		VALUES ($1,$2,$3,$4) RETURNING `+commentCols,
		chapterID, userID, parentID, content))
}

func (r *commentRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.Comment, error) {
	return scanComment(r.pool.QueryRow(ctx, `SELECT `+commentCols+` FROM comments WHERE id=$1`, id))
}

func (r *commentRepo) UpdateContent(ctx context.Context, id uuid.UUID, content string) (*models.Comment, error) {
	return scanComment(r.pool.QueryRow(ctx,
		`UPDATE comments SET content=$2, updated_at=NOW() WHERE id=$1 RETURNING `+commentCols, id, content))
}

func (r *commentRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `UPDATE comments SET is_deleted=true, content='[deleted]', updated_at=NOW() WHERE id=$1`, id)
	return err
}

func (r *commentRepo) ListTopLevel(ctx context.Context, chapterID uuid.UUID, sort string, limit, offset int) ([]*models.Comment, int64, error) {
	order := `ORDER BY created_at DESC`
	switch sort {
	case "top":
		order = `ORDER BY vote_count DESC, created_at DESC`
	case "oldest":
		order = `ORDER BY created_at ASC`
	}
	var total int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM comments WHERE chapter_id=$1 AND parent_id IS NULL`, chapterID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+commentCols+` FROM comments WHERE chapter_id=$1 AND parent_id IS NULL `+order+`
		 LIMIT $2 OFFSET $3`, chapterID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return scanComments(rows, total)
}

func (r *commentRepo) ListReplies(ctx context.Context, parentID uuid.UUID, limit, offset int) ([]*models.Comment, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM comments WHERE parent_id=$1`, parentID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+commentCols+` FROM comments WHERE parent_id=$1 ORDER BY created_at ASC
		 LIMIT $2 OFFSET $3`, parentID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	return scanComments(rows, total)
}

func (r *commentRepo) ReplyCount(ctx context.Context, parentID uuid.UUID) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM comments WHERE parent_id=$1`, parentID).Scan(&n)
	return n, err
}

func (r *commentRepo) UpsertVote(ctx context.Context, commentID, userID uuid.UUID, vote int) (int, *int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var existing *int
	row := tx.QueryRow(ctx, `SELECT vote FROM comment_votes WHERE comment_id=$1 AND user_id=$2`, commentID, userID)
	var ev int
	switch err := row.Scan(&ev); {
	case errors.Is(err, pgx.ErrNoRows):
		existing = nil
	case err != nil:
		return 0, nil, err
	default:
		existing = &ev
	}

	delta := 0
	var newVote *int
	switch {
	case existing == nil:
		_, err := tx.Exec(ctx,
			`INSERT INTO comment_votes (comment_id, user_id, vote) VALUES ($1,$2,$3)`,
			commentID, userID, vote)
		if err != nil {
			return 0, nil, err
		}
		delta = vote
		v := vote
		newVote = &v
	case *existing == vote:
		// toggle off
		_, err := tx.Exec(ctx, `DELETE FROM comment_votes WHERE comment_id=$1 AND user_id=$2`, commentID, userID)
		if err != nil {
			return 0, nil, err
		}
		delta = -vote
	default:
		_, err := tx.Exec(ctx,
			`UPDATE comment_votes SET vote=$3 WHERE comment_id=$1 AND user_id=$2`,
			commentID, userID, vote)
		if err != nil {
			return 0, nil, err
		}
		delta = vote - *existing
		v := vote
		newVote = &v
	}

	var newCount int
	if err := tx.QueryRow(ctx,
		`UPDATE comments SET vote_count = vote_count + $2 WHERE id=$1 RETURNING vote_count`,
		commentID, delta).Scan(&newCount); err != nil {
		return 0, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, nil, err
	}
	return newCount, newVote, nil
}

func (r *commentRepo) UserVotes(ctx context.Context, userID uuid.UUID, commentIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	out := make(map[uuid.UUID]int)
	if len(commentIDs) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx,
		`SELECT comment_id, vote FROM comment_votes WHERE user_id=$1 AND comment_id = ANY($2)`,
		userID, commentIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var v int
		if err := rows.Scan(&id, &v); err != nil {
			return nil, err
		}
		out[id] = v
	}
	return out, rows.Err()
}

func scanComments(rows pgx.Rows, total int64) ([]*models.Comment, int64, error) {
	out := make([]*models.Comment, 0)
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, c)
	}
	return out, total, rows.Err()
}
