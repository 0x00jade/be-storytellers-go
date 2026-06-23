package service

import (
	"context"
	"errors"
	"time"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/demo/be-storytellers-go/internal/repository"
	"github.com/demo/be-storytellers-go/internal/util"
	"github.com/google/uuid"
)

// ChapterService handles chapter CRUD, autosave, publishing, and versioning.
type ChapterService struct {
	chapters repository.ChapterRepository
	stories  repository.StoryRepository
}

// NewChapterService constructs a ChapterService.
func NewChapterService(chapters repository.ChapterRepository, stories repository.StoryRepository) *ChapterService {
	return &ChapterService{chapters: chapters, stories: stories}
}

func (s *ChapterService) resolveStory(ctx context.Context, slug string) (*models.Story, error) {
	st, err := s.stories.FindBySlug(ctx, slug)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("Story not found")
	}
	return st, err
}

func (s *ChapterService) resolveChapter(ctx context.Context, slug string, number int) (*models.Story, *models.Chapter, error) {
	st, err := s.resolveStory(ctx, slug)
	if err != nil {
		return nil, nil, err
	}
	ch, err := s.chapters.FindByStoryAndNumber(ctx, st.ID, number)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, nil, apperr.NotFound("Chapter not found")
	}
	return st, ch, err
}

// List returns paginated chapter summaries. Drafts are included for the author.
func (s *ChapterService) List(ctx context.Context, slug string, viewerID *uuid.UUID, page, size int) (httpx.PageResponse[dto.ChapterSummaryResponse], error) {
	st, err := s.resolveStory(ctx, slug)
	if err != nil {
		return httpx.PageResponse[dto.ChapterSummaryResponse]{}, err
	}
	includeDrafts := viewerID != nil && *viewerID == st.AuthorID
	chs, total, err := s.chapters.List(ctx, st.ID, includeDrafts, size, page*size)
	if err != nil {
		return httpx.PageResponse[dto.ChapterSummaryResponse]{}, err
	}
	out := make([]dto.ChapterSummaryResponse, 0, len(chs))
	for _, c := range chs {
		out = append(out, dto.ChapterSummaryResponse{
			ID: c.ID, ChapterNumber: c.ChapterNumber, Title: c.Title,
			WordCount: c.WordCount, Status: c.Status, PublishedAt: c.PublishedAt,
		})
	}
	return httpx.NewPage(out, page, size, total), nil
}

// Create adds a new draft chapter to the story.
func (s *ChapterService) Create(ctx context.Context, slug string, userID uuid.UUID, req dto.CreateChapterRequest) (*dto.ChapterResponse, error) {
	st, err := s.resolveStory(ctx, slug)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	num, err := s.chapters.NextChapterNumber(ctx, st.ID)
	if err != nil {
		return nil, err
	}
	ch, err := s.chapters.Create(ctx, st.ID, req.Title, num)
	if err != nil {
		return nil, err
	}
	return chapterResponse(st.Slug, ch), nil
}

// Read returns chapter content. Drafts are only visible to the author.
func (s *ChapterService) Read(ctx context.Context, slug string, number int, viewerID *uuid.UUID) (*dto.ChapterResponse, error) {
	st, ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return nil, err
	}
	if ch.Status != models.ChapterStatusPublished {
		if viewerID == nil || *viewerID != st.AuthorID {
			return nil, apperr.NotFound("Chapter not found")
		}
	}
	return chapterResponse(st.Slug, ch), nil
}

// Update applies partial chapter updates (title only for now).
func (s *ChapterService) Update(ctx context.Context, slug string, number int, userID uuid.UUID, req dto.UpdateChapterRequest) (*dto.ChapterResponse, error) {
	st, ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	if req.Title != nil {
		ch, err = s.chapters.UpdateTitle(ctx, ch.ID, *req.Title)
		if err != nil {
			return nil, err
		}
	}
	return chapterResponse(st.Slug, ch), nil
}

// Delete removes a chapter from the authored story.
func (s *ChapterService) Delete(ctx context.Context, slug string, number int, userID uuid.UUID) error {
	st, ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return err
	}
	if st.AuthorID != userID {
		return apperr.Forbidden("Not the story owner")
	}
	return s.chapters.Delete(ctx, ch.ID)
}

// Autosave updates the working draft of the chapter without creating a version.
func (s *ChapterService) Autosave(ctx context.Context, slug string, number int, userID uuid.UUID, req dto.AutosaveRequest) (*dto.AutosaveResponse, error) {
	st, ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	wc := req.WordCount
	if wc == 0 {
		wc = util.CountWords(util.StripHTML(req.Content))
	}
	if err := s.chapters.UpdateContent(ctx, ch.ID, req.Content, wc); err != nil {
		return nil, err
	}
	if req.Title != nil && *req.Title != "" && *req.Title != ch.Title {
		if _, err := s.chapters.UpdateTitle(ctx, ch.ID, *req.Title); err != nil {
			return nil, err
		}
	}
	return &dto.AutosaveResponse{
		ChapterID: ch.ID, ChapterNumber: ch.ChapterNumber, SavedAt: time.Now().UTC(),
	}, nil
}

// SaveContent persists a new version snapshot and updates the chapter content.
func (s *ChapterService) SaveContent(ctx context.Context, slug string, number int, userID uuid.UUID, req dto.SaveContentRequest) (*dto.SaveContentResponse, error) {
	st, ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	wc := util.CountWords(util.StripHTML(req.Content))
	if err := s.chapters.UpdateContent(ctx, ch.ID, req.Content, wc); err != nil {
		return nil, err
	}
	v, err := s.chapters.CreateVersion(ctx, ch.ID, req.Content, wc, false, &userID)
	if err != nil {
		return nil, err
	}
	return &dto.SaveContentResponse{
		VersionNumber: v.VersionNumber, WordCount: wc, SavedAt: v.CreatedAt,
	}, nil
}

// Publish promotes a draft to PUBLISHED (or SCHEDULED if publishAt is future).
func (s *ChapterService) Publish(ctx context.Context, slug string, number int, userID uuid.UUID, req *dto.PublishRequest) (*dto.PublishResponse, error) {
	st, ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	now := time.Now().UTC()
	status := models.ChapterStatusPublished
	publishAt := &now
	if req != nil && req.PublishAt != nil && req.PublishAt.After(now) {
		status = models.ChapterStatusScheduled
		publishAt = req.PublishAt
	}
	updated, err := s.chapters.UpdateStatus(ctx, ch.ID, status, publishAt)
	if err != nil {
		return nil, err
	}
	if _, err := s.chapters.CreateVersion(ctx, ch.ID, derefString(updated.Content), updated.WordCount, true, &userID); err != nil {
		return nil, err
	}
	return &dto.PublishResponse{
		ID: updated.ID, ChapterNumber: updated.ChapterNumber,
		Status: updated.Status, PublishedAt: updated.PublishedAt,
	}, nil
}

// ListVersions returns the version metadata for a chapter (author only).
func (s *ChapterService) ListVersions(ctx context.Context, slug string, number int, userID uuid.UUID) ([]dto.VersionResponse, error) {
	st, ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	vs, err := s.chapters.ListVersions(ctx, ch.ID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.VersionResponse, 0, len(vs))
	for _, v := range vs {
		out = append(out, dto.VersionResponse{
			VersionNumber: v.VersionNumber, WordCount: v.WordCount,
			IsPublished: v.IsPublished, CreatedAt: v.CreatedAt,
		})
	}
	return out, nil
}

// GetVersion returns a single version with content (author only).
func (s *ChapterService) GetVersion(ctx context.Context, slug string, number, versionNumber int, userID uuid.UUID) (*dto.VersionContentResponse, error) {
	st, ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return nil, err
	}
	if st.AuthorID != userID {
		return nil, apperr.Forbidden("Not the story owner")
	}
	v, err := s.chapters.GetVersion(ctx, ch.ID, versionNumber)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("Version not found")
	}
	if err != nil {
		return nil, err
	}
	return &dto.VersionContentResponse{
		VersionNumber: v.VersionNumber, Content: v.Content, WordCount: v.WordCount,
		IsPublished: v.IsPublished, CreatedAt: v.CreatedAt,
	}, nil
}

func chapterResponse(storySlug string, c *models.Chapter) *dto.ChapterResponse {
	return &dto.ChapterResponse{
		ID:            c.ID,
		StorySlug:     storySlug,
		ChapterNumber: c.ChapterNumber,
		Title:         c.Title,
		Content:       c.Content,
		WordCount:     c.WordCount,
		Status:        c.Status,
		PublishedAt:   c.PublishedAt,
		CreatedAt:     c.CreatedAt,
		UpdatedAt:     c.UpdatedAt,
	}
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
