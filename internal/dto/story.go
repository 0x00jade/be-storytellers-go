package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateStoryRequest is the body for POST /stories.
type CreateStoryRequest struct {
	Title          string   `json:"title"          binding:"required,min=3,max=255"`
	Description    *string  `json:"description"    binding:"omitempty,max=2000"`
	Language       string   `json:"language"       binding:"required"`
	MaturityRating string   `json:"maturityRating" binding:"required"`
	TagNames       []string `json:"tagNames"       binding:"omitempty,max=10,dive"`
}

// UpdateStoryRequest is the body for PATCH /stories/{slug}.
type UpdateStoryRequest struct {
	Title          *string  `json:"title"          binding:"omitempty,min=3,max=255"`
	Description    *string  `json:"description"    binding:"omitempty,max=2000"`
	Status         *string  `json:"status"`
	Visibility     *string  `json:"visibility"`
	MaturityRating *string  `json:"maturityRating"`
	Language       *string  `json:"language"`
	TagNames       []string `json:"tagNames"       binding:"omitempty,max=10,dive"`
}

// UpdateCoverRequest is the body for PATCH /stories/{slug}/cover.
type UpdateCoverRequest struct {
	CoverImageURL string `json:"coverImageUrl" binding:"required"`
}

// ReplaceTagsRequest is the body for PUT /stories/{slug}/tags.
type ReplaceTagsRequest struct {
	TagNames []string `json:"tagNames" binding:"omitempty,max=10,dive"`
}

// AuthorDTO is the embedded author summary in story responses.
type AuthorDTO struct {
	ID          uuid.UUID `json:"id"`
	Username    string    `json:"username"`
	DisplayName *string   `json:"displayName"`
	AvatarURL   *string   `json:"avatarUrl"`
}

// TagResponse mirrors `tags` table rows for clients.
type TagResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// CoverImageResponse is returned by cover upload/update.
type CoverImageResponse struct {
	CoverImageURL string `json:"coverImageUrl"`
}

// StoryCardResponse is the compact story card used in lists.
type StoryCardResponse struct {
	ID             uuid.UUID     `json:"id"`
	Slug           string        `json:"slug"`
	Title          string        `json:"title"`
	Description    *string       `json:"description"`
	CoverImageURL  *string       `json:"coverImageUrl"`
	Author         AuthorDTO     `json:"author"`
	Status         string        `json:"status"`
	MaturityRating string        `json:"maturityRating"`
	Language       string        `json:"language"`
	ViewCount      int64         `json:"viewCount"`
	ChapterCount   int           `json:"chapterCount"`
	WordCount      int           `json:"wordCount"`
	Tags           []TagResponse `json:"tags"`
	UpdatedAt      time.Time     `json:"updatedAt"`
	CreatedAt      time.Time     `json:"createdAt"`
}

// StoryDetailResponse is the full story view (single resource).
type StoryDetailResponse struct {
	ID             uuid.UUID     `json:"id"`
	Slug           string        `json:"slug"`
	Title          string        `json:"title"`
	Description    *string       `json:"description"`
	CoverImageURL  *string       `json:"coverImageUrl"`
	Author         AuthorDTO     `json:"author"`
	Language       string        `json:"language"`
	Status         string        `json:"status"`
	Visibility     string        `json:"visibility"`
	MaturityRating string        `json:"maturityRating"`
	ViewCount      int64         `json:"viewCount"`
	ChapterCount   int           `json:"chapterCount"`
	WordCount      int           `json:"wordCount"`
	Tags           []TagResponse `json:"tags"`
	CreatedAt      time.Time     `json:"createdAt"`
	UpdatedAt      time.Time     `json:"updatedAt"`
}
