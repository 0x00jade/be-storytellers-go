package models

import (
	"time"

	"github.com/google/uuid"
)

// StoryStatus values match the DB CHECK constraints.
const (
	StoryStatusDraft     = "DRAFT"
	StoryStatusOngoing   = "ONGOING"
	StoryStatusHiatus    = "HIATUS"
	StoryStatusCompleted = "COMPLETED"
)

// StoryVisibility values.
const (
	StoryVisibilityPublic  = "PUBLIC"
	StoryVisibilityPrivate = "PRIVATE"
)

// MaturityRating values.
const (
	MaturityEveryone = "EVERYONE"
	MaturityTeen     = "TEEN"
	MaturityMature   = "MATURE"
)

// Story is a published or draft narrative authored by a user.
type Story struct {
	ID             uuid.UUID `json:"id"`
	AuthorID       uuid.UUID `json:"authorId"`
	Title          string    `json:"title"`
	Slug           string    `json:"slug"`
	Description    *string   `json:"description,omitempty"`
	CoverImageURL  *string   `json:"coverImageUrl,omitempty"`
	Language       string    `json:"language"`
	Status         string    `json:"status"`
	Visibility     string    `json:"visibility"`
	MaturityRating string    `json:"maturityRating"`
	ViewCount      int64     `json:"viewCount"`
	WordCount      int       `json:"wordCount"`
	ChapterCount   int       `json:"chapterCount"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// Tag is a story classification label.
type Tag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}
