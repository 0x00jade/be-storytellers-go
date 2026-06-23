package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateChapterRequest is the body for POST /stories/{slug}/chapters.
type CreateChapterRequest struct {
	Title string `json:"title" binding:"required,min=1,max=255"`
}

// UpdateChapterRequest is the body for PATCH /stories/{slug}/chapters/{n}.
type UpdateChapterRequest struct {
	Title *string `json:"title" binding:"omitempty,min=1,max=255"`
}

// AutosaveRequest is the body for chapter autosave.
type AutosaveRequest struct {
	Title     *string `json:"title"`
	Content   string  `json:"content"   binding:"required"`
	WordCount int     `json:"wordCount"`
}

// AutosaveResponse is returned by autosave.
type AutosaveResponse struct {
	ChapterID     uuid.UUID `json:"chapterId"`
	ChapterNumber int       `json:"chapterNumber"`
	SavedAt       time.Time `json:"savedAt"`
}

// SaveContentRequest is the body for PUT /chapters/{n}/content.
type SaveContentRequest struct {
	Content string `json:"content" binding:"required"`
}

// SaveContentResponse is returned by save-content.
type SaveContentResponse struct {
	VersionNumber int       `json:"versionNumber"`
	WordCount     int       `json:"wordCount"`
	SavedAt       time.Time `json:"savedAt"`
}

// PublishRequest is the body for chapter publish (nullable publishAt = immediate).
type PublishRequest struct {
	PublishAt *time.Time `json:"publishAt"`
}

// PublishResponse is returned after publishing.
type PublishResponse struct {
	ID            uuid.UUID  `json:"id"`
	ChapterNumber int        `json:"chapterNumber"`
	Status        string     `json:"status"`
	PublishedAt   *time.Time `json:"publishedAt"`
}

// ChapterResponse is the full chapter view.
type ChapterResponse struct {
	ID            uuid.UUID  `json:"id"`
	StorySlug     string     `json:"storySlug"`
	ChapterNumber int        `json:"chapterNumber"`
	Title         string     `json:"title"`
	Content       *string    `json:"content"`
	WordCount     int        `json:"wordCount"`
	Status        string     `json:"status"`
	PublishedAt   *time.Time `json:"publishedAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

// ChapterSummaryResponse is the compact chapter entry used in lists.
type ChapterSummaryResponse struct {
	ID            uuid.UUID  `json:"id"`
	ChapterNumber int        `json:"chapterNumber"`
	Title         string     `json:"title"`
	WordCount     int        `json:"wordCount"`
	Status        string     `json:"status"`
	PublishedAt   *time.Time `json:"publishedAt"`
}

// VersionResponse is the metadata for a chapter version.
type VersionResponse struct {
	VersionNumber int       `json:"versionNumber"`
	WordCount     int       `json:"wordCount"`
	IsPublished   bool      `json:"isPublished"`
	CreatedAt     time.Time `json:"createdAt"`
}

// VersionContentResponse is a version with full content.
type VersionContentResponse struct {
	VersionNumber int       `json:"versionNumber"`
	Content       string    `json:"content"`
	WordCount     int       `json:"wordCount"`
	IsPublished   bool      `json:"isPublished"`
	CreatedAt     time.Time `json:"createdAt"`
}
