package dto

import "github.com/google/uuid"

// UpdateUserRequest patches the current user profile.
type UpdateUserRequest struct {
	Username    *string `json:"username"    binding:"omitempty,min=3,max=50"`
	DisplayName *string `json:"displayName" binding:"omitempty,max=100"`
	Bio         *string `json:"bio"         binding:"omitempty,max=500"`
}

// AvatarResponse is returned after a successful avatar upload.
type AvatarResponse struct {
	AvatarURL string `json:"avatarUrl"`
}

// FollowResponse is returned by follow/unfollow endpoints.
type FollowResponse struct {
	Following     bool  `json:"following"`
	FollowerCount int64 `json:"followerCount"`
}

// UserCardResponse is the compact user shape used in lists/search.
type UserCardResponse struct {
	ID            uuid.UUID `json:"id"`
	Username      string    `json:"username"`
	DisplayName   *string   `json:"displayName"`
	AvatarURL     *string   `json:"avatarUrl"`
	Bio           *string   `json:"bio"`
	StoryCount    int64     `json:"storyCount"`
	FollowerCount int64     `json:"followerCount"`
	IsFollowing   bool      `json:"isFollowing"`
}
