package dto

import (
	"time"

	"github.com/google/uuid"
)

// CommentUserDTO is the embedded user summary in comment responses.
type CommentUserDTO struct {
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	DisplayName *string   `json:"displayName"`
	AvatarURL   *string   `json:"avatarUrl"`
}

// CreateCommentRequest is the body for POST comment.
type CreateCommentRequest struct {
	Content  string     `json:"content"  binding:"required,min=1,max=2000"`
	ParentID *uuid.UUID `json:"parentId"`
}

// UpdateCommentRequest is the body for PATCH comment.
type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1,max=2000"`
}

// VoteRequest is the body for POST comment vote.
type VoteRequest struct {
	Vote int `json:"vote" binding:"required,oneof=-1 1"`
}

// VoteResponse is returned after voting.
type VoteResponse struct {
	VoteCount int  `json:"voteCount"`
	UserVote  *int `json:"userVote"`
}

// CommentResponse is the full comment view.
type CommentResponse struct {
	ID         uuid.UUID      `json:"id"`
	User       CommentUserDTO `json:"user"`
	Content    string         `json:"content"`
	VoteCount  int            `json:"voteCount"`
	UserVote   *int           `json:"userVote"`
	ReplyCount int64          `json:"replyCount"`
	IsDeleted  bool           `json:"isDeleted"`
	CreatedAt  time.Time      `json:"createdAt"`
	UpdatedAt  time.Time      `json:"updatedAt"`
}
