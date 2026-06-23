// Package dto defines transport-layer request/response shapes for the HTTP API.
// JSON field names mirror the Spring Boot service for client compatibility.
package dto

import "github.com/google/uuid"

// VerifyGoogleTokenRequest is the payload for /auth/verify-token.
type VerifyGoogleTokenRequest struct {
	AccessToken string `json:"accessToken" binding:"required"`
}

// RefreshTokenRequest is the payload for /auth/refresh.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// TokenResponse is returned on successful auth.
type TokenResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	TokenType    string `json:"tokenType"`
	ExpiresIn    int64  `json:"expiresIn"`
}

// UserResponse is the public user profile.
type UserResponse struct {
	ID             uuid.UUID `json:"id"`
	Email          string    `json:"email"`
	Username       string    `json:"username"`
	DisplayName    *string   `json:"displayName"`
	AvatarURL      *string   `json:"avatarUrl"`
	Bio            *string   `json:"bio"`
	FollowerCount  int64     `json:"followerCount"`
	FollowingCount int64     `json:"followingCount"`
	StoryCount     int64     `json:"storyCount"`
	IsFollowing    bool      `json:"isFollowing"`
	CreatedAt      string    `json:"createdAt"`
}
