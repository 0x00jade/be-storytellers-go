package service

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/demo/be-storytellers-go/internal/repository"
	"github.com/demo/be-storytellers-go/internal/storage"
	"github.com/google/uuid"
)

// UserService exposes profile and follow use cases.
type UserService struct {
	users   repository.UserRepository
	follows repository.FollowRepository
	s3      *storage.S3
}

// NewUserService constructs a UserService.
func NewUserService(users repository.UserRepository, follows repository.FollowRepository, s3 *storage.S3) *UserService {
	return &UserService{users: users, follows: follows, s3: s3}
}

// GetByUsername returns a UserResponse for the given username, with follow stats.
func (s *UserService) GetByUsername(ctx context.Context, username string, viewerID *uuid.UUID) (*dto.UserResponse, error) {
	u, err := s.users.FindByUsername(ctx, username)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("User not found")
	}
	if err != nil {
		return nil, err
	}
	return s.toResponse(ctx, u, viewerID)
}

// GetByID returns the profile of a user identified by ID.
func (s *UserService) GetByID(ctx context.Context, userID uuid.UUID) (*dto.UserResponse, error) {
	u, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("User not found")
	}
	if err != nil {
		return nil, err
	}
	return s.toResponse(ctx, u, &userID)
}

// UpdateProfile patches the authenticated user's profile fields.
func (s *UserService) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateUserRequest) (*dto.UserResponse, error) {
	if req.Username != nil {
		exists, err := s.users.ExistsByUsername(ctx, *req.Username)
		if err != nil {
			return nil, err
		}
		if exists {
			cur, _ := s.users.FindByID(ctx, userID)
			if cur == nil || cur.Username != *req.Username {
				return nil, apperr.Conflict("Username already taken")
			}
		}
	}
	u, err := s.users.UpdateProfile(ctx, userID, req.Username, req.DisplayName, req.Bio, nil)
	if err != nil {
		return nil, err
	}
	return s.toResponse(ctx, u, &userID)
}

// UploadAvatar uploads avatar bytes to S3 and persists the resulting URL.
func (s *UserService) UploadAvatar(ctx context.Context, userID uuid.UUID, filename, contentType string, body []byte) (*dto.AvatarResponse, error) {
	if s.s3 == nil {
		return nil, apperr.Internal("storage not configured")
	}
	ext := strings.TrimPrefix(filepath.Ext(filename), ".")
	if ext == "" {
		if contentType == "image/png" {
			ext = "png"
		} else {
			ext = "jpg"
		}
	}
	key := fmt.Sprintf("avatars/%s/%s.%s", userID, uuid.NewString(), ext)
	if err := s.s3.PutObject(ctx, key, contentType, body); err != nil {
		return nil, err
	}
	url := s.s3.BuildObjectURL(key)
	if _, err := s.users.UpdateProfile(ctx, userID, nil, nil, nil, &url); err != nil {
		return nil, err
	}
	return &dto.AvatarResponse{AvatarURL: url}, nil
}

// Follow follows another user by username.
func (s *UserService) Follow(ctx context.Context, targetUsername string, followerID uuid.UUID) (*dto.FollowResponse, error) {
	target, err := s.users.FindByUsername(ctx, targetUsername)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("User not found")
	}
	if err != nil {
		return nil, err
	}
	if target.ID == followerID {
		return nil, apperr.BadRequest("Cannot follow yourself")
	}
	if err := s.follows.Follow(ctx, followerID, target.ID); err != nil {
		return nil, err
	}
	count, _ := s.follows.CountFollowers(ctx, target.ID)
	return &dto.FollowResponse{Following: true, FollowerCount: count}, nil
}

// Unfollow removes a follow relationship.
func (s *UserService) Unfollow(ctx context.Context, targetUsername string, followerID uuid.UUID) (*dto.FollowResponse, error) {
	target, err := s.users.FindByUsername(ctx, targetUsername)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("User not found")
	}
	if err != nil {
		return nil, err
	}
	if err := s.follows.Unfollow(ctx, followerID, target.ID); err != nil {
		return nil, err
	}
	count, _ := s.follows.CountFollowers(ctx, target.ID)
	return &dto.FollowResponse{Following: false, FollowerCount: count}, nil
}

func (s *UserService) toResponse(ctx context.Context, u *models.User, viewerID *uuid.UUID) (*dto.UserResponse, error) {
	followers, _ := s.follows.CountFollowers(ctx, u.ID)
	following, _ := s.follows.CountFollowing(ctx, u.ID)
	stories, _ := s.users.CountStories(ctx, u.ID)
	isFollowing := false
	if viewerID != nil && *viewerID != u.ID {
		isFollowing, _ = s.follows.IsFollowing(ctx, *viewerID, u.ID)
	}
	return &dto.UserResponse{
		ID:             u.ID,
		Email:          u.Email,
		Username:       u.Username,
		DisplayName:    u.DisplayName,
		AvatarURL:      u.AvatarURL,
		Bio:            u.Bio,
		FollowerCount:  followers,
		FollowingCount: following,
		StoryCount:     stories,
		IsFollowing:    isFollowing,
		CreatedAt:      u.CreatedAt.Format(time.RFC3339Nano),
	}, nil
}
