// Package repository contains data-access implementations backed by pgx.
// Each repository exposes a small interface for its service layer.
package repository

import (
	"context"
	"errors"

	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a repository query yields no rows.
var ErrNotFound = errors.New("not found")

// UserRepository defines persistence operations on users.
type UserRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByUsername(ctx context.Context, username string) (*models.User, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	Create(ctx context.Context, u *models.User) (*models.User, error)
	UpdateProfile(ctx context.Context, id uuid.UUID, username, displayName, bio, avatarURL *string) (*models.User, error)
	CountStories(ctx context.Context, userID uuid.UUID) (int64, error)
	SearchByQuery(ctx context.Context, q string, limit, offset int) ([]*models.User, int64, error)
}

type userRepo struct{ pool *pgxpool.Pool }

// NewUserRepository builds the pgx-backed user repository.
func NewUserRepository(pool *pgxpool.Pool) UserRepository { return &userRepo{pool: pool} }

const userCols = `id, email, username, display_name, avatar_url, bio, provider, provider_id, is_active, created_at, updated_at`

func scanUser(row pgx.Row) (*models.User, error) {
	u := &models.User{}
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.DisplayName, &u.AvatarURL, &u.Bio,
		&u.Provider, &u.ProviderID, &u.Active, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (r *userRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return scanUser(r.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id=$1`, id))
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return scanUser(r.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE email=$1`, email))
}

func (r *userRepo) FindByUsername(ctx context.Context, username string) (*models.User, error) {
	return scanUser(r.pool.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE username=$1`, username))
}

func (r *userRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE username=$1)`, username).Scan(&exists)
	return exists, err
}

func (r *userRepo) Create(ctx context.Context, u *models.User) (*models.User, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO users (email, username, display_name, avatar_url, provider, provider_id)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING `+userCols,
		u.Email, u.Username, u.DisplayName, u.AvatarURL, u.Provider, u.ProviderID)
	return scanUser(row)
}

func (r *userRepo) UpdateProfile(ctx context.Context, id uuid.UUID, username, displayName, bio, avatarURL *string) (*models.User, error) {
	row := r.pool.QueryRow(ctx, `
		UPDATE users SET
		  username     = COALESCE($2, username),
		  display_name = COALESCE($3, display_name),
		  bio          = COALESCE($4, bio),
		  avatar_url   = COALESCE($5, avatar_url),
		  updated_at   = NOW()
		WHERE id=$1
		RETURNING `+userCols, id, username, displayName, bio, avatarURL)
	return scanUser(row)
}

func (r *userRepo) CountStories(ctx context.Context, userID uuid.UUID) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM stories WHERE author_id=$1`, userID).Scan(&n)
	return n, err
}

func (r *userRepo) SearchByQuery(ctx context.Context, q string, limit, offset int) ([]*models.User, int64, error) {
	pattern := "%" + q + "%"
	var total int64
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM users WHERE username ILIKE $1 OR display_name ILIKE $1`, pattern).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+userCols+` FROM users WHERE username ILIKE $1 OR display_name ILIKE $1
		 ORDER BY username ASC LIMIT $2 OFFSET $3`, pattern, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	users := make([]*models.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}
