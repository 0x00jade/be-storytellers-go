package models

import (
	"time"

	"github.com/google/uuid"
)

// Notification types match the Spring enum values.
const (
	NotificationCommentReply  = "COMMENT_REPLY"
	NotificationNewFollower   = "NEW_FOLLOWER"
	NotificationChapterPublished = "CHAPTER_PUBLISHED"
)

// Notification is a user-facing event record.
type Notification struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"userId"`
	Type      string    `json:"type"`
	Payload   string    `json:"payload"` // raw JSON
	IsRead    bool      `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
}
