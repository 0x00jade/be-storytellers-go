package models

import (
	"time"

	"github.com/google/uuid"
)

// Chapter statuses.
const (
	ChapterStatusDraft     = "DRAFT"
	ChapterStatusScheduled = "SCHEDULED"
	ChapterStatusPublished = "PUBLISHED"
)

// Chapter is a single section of a story.
type Chapter struct {
	ID            uuid.UUID  `json:"id"`
	StoryID       uuid.UUID  `json:"storyId"`
	Title         string     `json:"title"`
	Content       *string    `json:"content,omitempty"`
	ChapterNumber int        `json:"chapterNumber"`
	WordCount     int        `json:"wordCount"`
	Status        string     `json:"status"`
	PublishedAt   *time.Time `json:"publishedAt,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

// ChapterVersion captures an immutable snapshot of a chapter's content.
type ChapterVersion struct {
	ID            uuid.UUID  `json:"id"`
	ChapterID     uuid.UUID  `json:"chapterId"`
	VersionNumber int        `json:"versionNumber"`
	Content       string     `json:"content"`
	WordCount     int        `json:"wordCount"`
	IsPublished   bool       `json:"isPublished"`
	SavedBy       *uuid.UUID `json:"savedBy,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
}
