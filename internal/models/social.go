package models

import (
	"time"

	"github.com/google/uuid"
)

// Comment represents a user-authored comment on a chapter.
type Comment struct {
	ID        uuid.UUID  `json:"id"`
	ChapterID uuid.UUID  `json:"chapterId"`
	UserID    uuid.UUID  `json:"userId"`
	ParentID  *uuid.UUID `json:"parentId,omitempty"`
	Content   string     `json:"content"`
	VoteCount int        `json:"voteCount"`
	IsDeleted bool       `json:"isDeleted"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// CommentVote is a per-user vote on a comment (-1 or +1).
type CommentVote struct {
	CommentID uuid.UUID `json:"commentId"`
	UserID    uuid.UUID `json:"userId"`
	Vote      int       `json:"vote"`
}

// Follow records a follower → following relationship.
type Follow struct {
	FollowerID  uuid.UUID `json:"followerId"`
	FollowingID uuid.UUID `json:"followingId"`
	CreatedAt   time.Time `json:"createdAt"`
}
