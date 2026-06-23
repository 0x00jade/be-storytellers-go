package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateListRequest is the body for POST /me/library.
type CreateListRequest struct {
	Name string `json:"name" binding:"required,min=1,max=100"`
}

// ReadingListResponse is a single user reading list.
type ReadingListResponse struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	IsDefault  bool      `json:"isDefault"`
	StoryCount int64     `json:"storyCount"`
	CreatedAt  time.Time `json:"createdAt"`
}

// ListItemResponse is returned after adding a story to a list.
type ListItemResponse struct {
	ListID  uuid.UUID `json:"listId"`
	StoryID uuid.UUID `json:"storyId"`
	AddedAt time.Time `json:"addedAt"`
}

// ProgressRequest is the body for PUT /me/reading-progress/{storyId}.
type ProgressRequest struct {
	ChapterID   uuid.UUID `json:"chapterId"   binding:"required"`
	ProgressPct int       `json:"progressPct" binding:"min=0,max=100"`
}

// ProgressResponse mirrors the reading_progress row.
type ProgressResponse struct {
	StoryID     uuid.UUID `json:"storyId"`
	ChapterID   uuid.UUID `json:"chapterId"`
	ProgressPct int       `json:"progressPct"`
	LastReadAt  time.Time `json:"lastReadAt"`
}

// ReadingHistoryStoryRef is the embedded story summary in history items.
type ReadingHistoryStoryRef struct {
	ID            uuid.UUID `json:"id"`
	Slug          string    `json:"slug"`
	Title         string    `json:"title"`
	CoverImageURL *string   `json:"coverImageUrl"`
}

// ReadingHistoryChapterRef is the embedded chapter summary.
type ReadingHistoryChapterRef struct {
	ID            uuid.UUID `json:"id"`
	ChapterNumber int       `json:"chapterNumber"`
	Title         string    `json:"title"`
}

// ReadingHistoryItem is a single page item of /me/reading-history.
type ReadingHistoryItem struct {
	Story       ReadingHistoryStoryRef   `json:"story"`
	LastChapter ReadingHistoryChapterRef `json:"lastChapter"`
	ProgressPct int                      `json:"progressPct"`
	LastReadAt  time.Time                `json:"lastReadAt"`
}
