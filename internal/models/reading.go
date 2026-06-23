package models

import (
	"time"

	"github.com/google/uuid"
)

// ReadingList is a user-defined collection of stories.
type ReadingList struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"userId"`
	Name      string    `json:"name"`
	IsDefault bool      `json:"isDefault"`
	CreatedAt time.Time `json:"createdAt"`
}

// ReadingListItem links a story to a reading list.
type ReadingListItem struct {
	ListID  uuid.UUID `json:"listId"`
	StoryID uuid.UUID `json:"storyId"`
	AddedAt time.Time `json:"addedAt"`
}

// ReadingProgress tracks a user's progress through a story.
type ReadingProgress struct {
	UserID      uuid.UUID  `json:"userId"`
	StoryID     uuid.UUID  `json:"storyId"`
	ChapterID   *uuid.UUID `json:"chapterId,omitempty"`
	ProgressPct int        `json:"progressPct"`
	LastReadAt  time.Time  `json:"lastReadAt"`
}
