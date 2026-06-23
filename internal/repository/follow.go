package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FollowRepository handles follower graph storage.
type FollowRepository interface {
	Follow(ctx context.Context, followerID, followingID uuid.UUID) error
	Unfollow(ctx context.Context, followerID, followingID uuid.UUID) error
	IsFollowing(ctx context.Context, followerID, followingID uuid.UUID) (bool, error)
	CountFollowers(ctx context.Context, userID uuid.UUID) (int64, error)
	CountFollowing(ctx context.Context, userID uuid.UUID) (int64, error)
	FollowedAuthorIDs(ctx context.Context, followerID uuid.UUID) ([]uuid.UUID, error)
}

type followRepo struct{ pool *pgxpool.Pool }

// NewFollowRepository constructs the pgx-backed follow repository.
func NewFollowRepository(pool *pgxpool.Pool) FollowRepository { return &followRepo{pool: pool} }

func (r *followRepo) Follow(ctx context.Context, follower, following uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO follows (follower_id, following_id) VALUES ($1,$2)
		 ON CONFLICT DO NOTHING`, follower, following)
	return err
}

func (r *followRepo) Unfollow(ctx context.Context, follower, following uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM follows WHERE follower_id=$1 AND following_id=$2`, follower, following)
	return err
}

func (r *followRepo) IsFollowing(ctx context.Context, follower, following uuid.UUID) (bool, error) {
	var v bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM follows WHERE follower_id=$1 AND following_id=$2)`,
		follower, following).Scan(&v)
	return v, err
}

func (r *followRepo) CountFollowers(ctx context.Context, userID uuid.UUID) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM follows WHERE following_id=$1`, userID).Scan(&n)
	return n, err
}

func (r *followRepo) CountFollowing(ctx context.Context, userID uuid.UUID) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM follows WHERE follower_id=$1`, userID).Scan(&n)
	return n, err
}

func (r *followRepo) FollowedAuthorIDs(ctx context.Context, follower uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(ctx, `SELECT following_id FROM follows WHERE follower_id=$1`, follower)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
