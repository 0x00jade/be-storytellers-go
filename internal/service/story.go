package service

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/demo/be-storytellers-go/internal/repository"
	"github.com/demo/be-storytellers-go/internal/storage"
	"github.com/demo/be-storytellers-go/internal/util"
	"github.com/google/uuid"
)

// StoryService implements story CRUD, browsing, tag management, and cover uploads.
type StoryService struct {
	stories repository.StoryRepository
	tags    repository.TagRepository
	users   repository.UserRepository
	follows repository.FollowRepository
	s3      *storage.S3
}

// NewStoryService constructs a StoryService.
func NewStoryService(stories repository.StoryRepository, tags repository.TagRepository,
	users repository.UserRepository, follows repository.FollowRepository, s3 *storage.S3) *StoryService {
	return &StoryService{stories: stories, tags: tags, users: users, follows: follows, s3: s3}
}

// Create persists a new draft story for the authenticated author.
func (s *StoryService) Create(ctx context.Context, authorID uuid.UUID, req dto.CreateStoryRequest) (*dto.StoryDetailResponse, error) {
	slug, err := s.uniqueSlug(ctx, req.Title)
	if err != nil {
		return nil, err
	}
	created, err := s.stories.Create(ctx, &models.Story{
		AuthorID:       authorID,
		Title:          req.Title,
		Slug:           slug,
		Description:    req.Description,
		Language:       req.Language,
		Status:         models.StoryStatusDraft,
		Visibility:     models.StoryVisibilityPublic,
		MaturityRating: req.MaturityRating,
	})
	if err != nil {
		return nil, err
	}
	if len(req.TagNames) > 0 {
		if err := s.applyTags(ctx, created.ID, req.TagNames); err != nil {
			return nil, err
		}
	}
	return s.toDetail(ctx, created)
}

// GetBySlug returns a story detail, incrementing view count when read by a non-author.
func (s *StoryService) GetBySlug(ctx context.Context, slug string, viewerID *uuid.UUID) (*dto.StoryDetailResponse, error) {
	st, err := s.fetchBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if viewerID == nil || *viewerID != st.AuthorID {
		if st.Visibility == models.StoryVisibilityPrivate {
			return nil, apperr.NotFound("Story not found")
		}
	}
	return s.toDetail(ctx, st)
}

// Update applies partial updates to an authored story.
func (s *StoryService) Update(ctx context.Context, slug string, userID uuid.UUID, req dto.UpdateStoryRequest) (*dto.StoryDetailResponse, error) {
	st, err := s.fetchBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	if req.Title != nil {
		st.Title = *req.Title
	}
	if req.Description != nil {
		st.Description = req.Description
	}
	if req.Status != nil {
		st.Status = *req.Status
	}
	if req.Visibility != nil {
		st.Visibility = *req.Visibility
	}
	if req.MaturityRating != nil {
		st.MaturityRating = *req.MaturityRating
	}
	if req.Language != nil {
		st.Language = *req.Language
	}
	updated, err := s.stories.Update(ctx, st)
	if err != nil {
		return nil, err
	}
	if req.TagNames != nil {
		if err := s.applyTags(ctx, updated.ID, req.TagNames); err != nil {
			return nil, err
		}
	}
	return s.toDetail(ctx, updated)
}

// Delete removes a story owned by the user.
func (s *StoryService) Delete(ctx context.Context, slug string, userID uuid.UUID) error {
	st, err := s.fetchBySlug(ctx, slug)
	if err != nil {
		return err
	}
	if st.AuthorID != userID {
		return apperr.Forbidden("Not the story owner")
	}
	return s.stories.Delete(ctx, st.ID)
}

// UploadCover uploads a cover image and sets the story cover URL.
func (s *StoryService) UploadCover(ctx context.Context, slug string, userID uuid.UUID, filename, contentType string, body []byte) (*dto.CoverImageResponse, error) {
	if s.s3 == nil {
		return nil, apperr.Internal("storage not configured")
	}
	st, err := s.fetchBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	ext := strings.TrimPrefix(filepath.Ext(filename), ".")
	if ext == "" {
		if contentType == "image/png" {
			ext = "png"
		} else {
			ext = "jpg"
		}
	}
	key := fmt.Sprintf("covers/%s/%s.%s", st.ID, uuid.NewString(), ext)
	if err := s.s3.PutObject(ctx, key, contentType, body); err != nil {
		return nil, err
	}
	url := s.s3.BuildObjectURL(key)
	st.CoverImageURL = &url
	if _, err := s.stories.Update(ctx, st); err != nil {
		return nil, err
	}
	return &dto.CoverImageResponse{CoverImageURL: url}, nil
}

// UpdateCover sets the cover image to an existing URL (e.g. after presigned upload).
func (s *StoryService) UpdateCover(ctx context.Context, slug string, userID uuid.UUID, coverURL string) (*dto.CoverImageResponse, error) {
	st, err := s.fetchBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	st.CoverImageURL = &coverURL
	if _, err := s.stories.Update(ctx, st); err != nil {
		return nil, err
	}
	return &dto.CoverImageResponse{CoverImageURL: coverURL}, nil
}

// ReplaceTags fully replaces the tag set for a story.
func (s *StoryService) ReplaceTags(ctx context.Context, slug string, userID uuid.UUID, tagNames []string) ([]dto.TagResponse, error) {
	st, err := s.fetchBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	if err := s.applyTags(ctx, st.ID, tagNames); err != nil {
		return nil, err
	}
	tags, err := s.tags.TagsForStory(ctx, st.ID)
	if err != nil {
		return nil, err
	}
	return tagResponses(tags), nil
}

// Browse lists public stories with filtering and pagination.
func (s *StoryService) Browse(ctx context.Context, tag, status, lang, sort string, mature bool, page, size int) (httpx.PageResponse[dto.StoryCardResponse], error) {
	stories, total, err := s.stories.Browse(ctx, repository.BrowseFilter{
		Tag: tag, Status: status, Language: lang, Sort: sort,
		Mature: mature, Limit: size, Offset: page * size,
	})
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	cards, err := s.toCards(ctx, stories)
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	return httpx.NewPage(cards, page, size, total), nil
}

// AuthorStories lists public stories by a given username.
func (s *StoryService) AuthorStories(ctx context.Context, username string, page, size int) (httpx.PageResponse[dto.StoryCardResponse], error) {
	u, err := s.users.FindByUsername(ctx, username)
	if errors.Is(err, repository.ErrNotFound) {
		return httpx.PageResponse[dto.StoryCardResponse]{}, apperr.NotFound("User not found")
	}
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	stories, total, err := s.stories.ByAuthor(ctx, u.ID, size, page*size)
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	cards, err := s.toCards(ctx, stories)
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	return httpx.NewPage(cards, page, size, total), nil
}

// Feed returns stories from authors the user follows.
func (s *StoryService) Feed(ctx context.Context, userID uuid.UUID, page, size int) (httpx.PageResponse[dto.StoryCardResponse], error) {
	authorIDs, err := s.follows.FollowedAuthorIDs(ctx, userID)
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	stories, total, err := s.stories.FeedByAuthors(ctx, authorIDs, size, page*size)
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	cards, err := s.toCards(ctx, stories)
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	return httpx.NewPage(cards, page, size, total), nil
}

// FindBySlugInternal exposes the raw story row for sibling services.
func (s *StoryService) FindBySlugInternal(ctx context.Context, slug string) (*models.Story, error) {
	return s.fetchBySlug(ctx, slug)
}

func (s *StoryService) fetchBySlug(ctx context.Context, slug string) (*models.Story, error) {
	st, err := s.stories.FindBySlug(ctx, slug)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("Story not found")
	}
	return st, err
}

func (s *StoryService) uniqueSlug(ctx context.Context, title string) (string, error) {
	base := util.Slugify(title)
	if base == "" {
		base = "story"
	}
	candidate := base
	for i := 0; i < 50; i++ {
		exists, err := s.stories.SlugExists(ctx, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%s", base, uuid.NewString()[:8])
	}
	return "", apperr.Internal("Could not generate unique slug")
}

func (s *StoryService) applyTags(ctx context.Context, storyID uuid.UUID, names []string) error {
	if len(names) == 0 {
		return s.tags.ReplaceStoryTags(ctx, storyID, nil)
	}
	tags, err := s.tags.UpsertManyByName(ctx, names)
	if err != nil {
		return err
	}
	ids := make([]int, 0, len(tags))
	for _, t := range tags {
		ids = append(ids, t.ID)
	}
	return s.tags.ReplaceStoryTags(ctx, storyID, ids)
}

func (s *StoryService) toDetail(ctx context.Context, st *models.Story) (*dto.StoryDetailResponse, error) {
	author, err := s.users.FindByID(ctx, st.AuthorID)
	if err != nil {
		return nil, err
	}
	tags, err := s.tags.TagsForStory(ctx, st.ID)
	if err != nil {
		return nil, err
	}
	return &dto.StoryDetailResponse{
		ID:             st.ID,
		Slug:           st.Slug,
		Title:          st.Title,
		Description:    st.Description,
		CoverImageURL:  st.CoverImageURL,
		Author:         authorDTO(author),
		Language:       st.Language,
		Status:         st.Status,
		Visibility:     st.Visibility,
		MaturityRating: st.MaturityRating,
		ViewCount:      st.ViewCount,
		ChapterCount:   st.ChapterCount,
		WordCount:      st.WordCount,
		Tags:           tagResponses(tags),
		CreatedAt:      st.CreatedAt,
		UpdatedAt:      st.UpdatedAt,
	}, nil
}

func (s *StoryService) toCards(ctx context.Context, stories []*models.Story) ([]dto.StoryCardResponse, error) {
	if len(stories) == 0 {
		return []dto.StoryCardResponse{}, nil
	}
	authorIDs := make([]uuid.UUID, 0, len(stories))
	storyIDs := make([]uuid.UUID, 0, len(stories))
	for _, st := range stories {
		authorIDs = append(authorIDs, st.AuthorID)
		storyIDs = append(storyIDs, st.ID)
	}
	tagsByStory, err := s.tags.TagsForStoryIDs(ctx, storyIDs)
	if err != nil {
		return nil, err
	}
	authorByID := make(map[uuid.UUID]*models.User, len(authorIDs))
	for _, st := range stories {
		if _, ok := authorByID[st.AuthorID]; ok {
			continue
		}
		a, err := s.users.FindByID(ctx, st.AuthorID)
		if err != nil {
			return nil, err
		}
		authorByID[st.AuthorID] = a
	}
	out := make([]dto.StoryCardResponse, 0, len(stories))
	for _, st := range stories {
		out = append(out, dto.StoryCardResponse{
			ID:             st.ID,
			Slug:           st.Slug,
			Title:          st.Title,
			Description:    st.Description,
			CoverImageURL:  st.CoverImageURL,
			Author:         authorDTO(authorByID[st.AuthorID]),
			Status:         st.Status,
			MaturityRating: st.MaturityRating,
			Language:       st.Language,
			ViewCount:      st.ViewCount,
			ChapterCount:   st.ChapterCount,
			WordCount:      st.WordCount,
			Tags:           tagResponses(tagsByStory[st.ID]),
			UpdatedAt:      st.UpdatedAt,
			CreatedAt:      st.CreatedAt,
		})
	}
	return out, nil
}

func authorDTO(u *models.User) dto.AuthorDTO {
	if u == nil {
		return dto.AuthorDTO{}
	}
	return dto.AuthorDTO{ID: u.ID, Username: u.Username, DisplayName: u.DisplayName, AvatarURL: u.AvatarURL}
}

func tagResponses(tags []*models.Tag) []dto.TagResponse {
	out := make([]dto.TagResponse, 0, len(tags))
	for _, t := range tags {
		out = append(out, dto.TagResponse{ID: t.ID, Name: t.Name, Slug: t.Slug})
	}
	return out
}
