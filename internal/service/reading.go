package service

import (
	"context"
	"errors"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/repository"
	"github.com/google/uuid"
)

// ReadingService implements reading lists + reading progress endpoints.
type ReadingService struct {
	reading  repository.ReadingRepository
	stories  repository.StoryRepository
	chapters repository.ChapterRepository
}

// NewReadingService constructs a ReadingService.
func NewReadingService(reading repository.ReadingRepository, stories repository.StoryRepository, chapters repository.ChapterRepository) *ReadingService {
	return &ReadingService{reading: reading, stories: stories, chapters: chapters}
}

// GetLists returns all of the user's reading lists, creating the default one
// lazily on first access.
func (s *ReadingService) GetLists(ctx context.Context, userID uuid.UUID) ([]dto.ReadingListResponse, error) {
	if _, err := s.reading.EnsureDefaultList(ctx, userID); err != nil {
		return nil, err
	}
	lists, counts, err := s.reading.ListsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ReadingListResponse, 0, len(lists))
	for _, l := range lists {
		out = append(out, dto.ReadingListResponse{
			ID: l.ID, Name: l.Name, IsDefault: l.IsDefault,
			StoryCount: counts[l.ID], CreatedAt: l.CreatedAt,
		})
	}
	return out, nil
}

// CreateList creates a new (non-default) reading list.
func (s *ReadingService) CreateList(ctx context.Context, userID uuid.UUID, req dto.CreateListRequest) (*dto.ReadingListResponse, error) {
	l, err := s.reading.CreateList(ctx, userID, req.Name)
	if err != nil {
		return nil, err
	}
	return &dto.ReadingListResponse{
		ID: l.ID, Name: l.Name, IsDefault: l.IsDefault, StoryCount: 0, CreatedAt: l.CreatedAt,
	}, nil
}

// AddToList puts a story into a reading list owned by the user.
func (s *ReadingService) AddToList(ctx context.Context, listID, storyID, userID uuid.UUID) (*dto.ListItemResponse, error) {
	if err := s.assertListOwner(ctx, listID, userID); err != nil {
		return nil, err
	}
	if _, err := s.stories.FindByID(ctx, storyID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound("Story not found")
		}
		return nil, err
	}
	addedAt, err := s.reading.AddToList(ctx, listID, storyID)
	if err != nil {
		return nil, err
	}
	return &dto.ListItemResponse{ListID: listID, StoryID: storyID, AddedAt: addedAt}, nil
}

// RemoveFromList removes a story from a list owned by the user.
func (s *ReadingService) RemoveFromList(ctx context.Context, listID, storyID, userID uuid.UUID) error {
	if err := s.assertListOwner(ctx, listID, userID); err != nil {
		return err
	}
	return s.reading.RemoveFromList(ctx, listID, storyID)
}

// UpsertProgress updates the user's reading progress for a story.
func (s *ReadingService) UpsertProgress(ctx context.Context, userID, storyID uuid.UUID, req dto.ProgressRequest) (*dto.ProgressResponse, error) {
	if _, err := s.stories.FindByID(ctx, storyID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound("Story not found")
		}
		return nil, err
	}
	p, err := s.reading.UpsertProgress(ctx, userID, storyID, req.ChapterID, req.ProgressPct)
	if err != nil {
		return nil, err
	}
	cid := uuid.Nil
	if p.ChapterID != nil {
		cid = *p.ChapterID
	}
	return &dto.ProgressResponse{
		StoryID: p.StoryID, ChapterID: cid,
		ProgressPct: p.ProgressPct, LastReadAt: p.LastReadAt,
	}, nil
}

// GetHistory returns a page of recently-read stories with progress markers.
func (s *ReadingService) GetHistory(ctx context.Context, userID uuid.UUID, page, size int) (httpx.PageResponse[dto.ReadingHistoryItem], error) {
	progress, total, err := s.reading.History(ctx, userID, size, page*size)
	if err != nil {
		return httpx.PageResponse[dto.ReadingHistoryItem]{}, err
	}
	items := make([]dto.ReadingHistoryItem, 0, len(progress))
	for _, p := range progress {
		st, err := s.stories.FindByID(ctx, p.StoryID)
		if err != nil {
			continue
		}
		items = append(items, dto.ReadingHistoryItem{
			Story: dto.ReadingHistoryStoryRef{
				ID: st.ID, Slug: st.Slug, Title: st.Title, CoverImageURL: st.CoverImageURL,
			},
			LastChapter: dto.ReadingHistoryChapterRef{},
			ProgressPct: p.ProgressPct,
			LastReadAt:  p.LastReadAt,
		})
	}
	return httpx.NewPage(items, page, size, total), nil
}

func (s *ReadingService) assertListOwner(ctx context.Context, listID, userID uuid.UUID) error {
	l, err := s.reading.FindList(ctx, listID)
	if errors.Is(err, repository.ErrNotFound) {
		return apperr.NotFound("List not found")
	}
	if err != nil {
		return err
	}
	if l.UserID != userID {
		return apperr.Forbidden("Not the list owner")
	}
	return nil
}
