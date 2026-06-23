package service

import (
	"context"

	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/repository"
	"github.com/google/uuid"
)

// SearchService implements global story + user search.
type SearchService struct {
	stories repository.StoryRepository
	tags    repository.TagRepository
	users   repository.UserRepository
	follows repository.FollowRepository
}

// NewSearchService constructs a SearchService.
func NewSearchService(stories repository.StoryRepository, tags repository.TagRepository,
	users repository.UserRepository, follows repository.FollowRepository) *SearchService {
	return &SearchService{stories: stories, tags: tags, users: users, follows: follows}
}

// Stories runs a full-text story search with optional filters.
func (s *SearchService) Stories(ctx context.Context, q, tag, status, lang, sort string, page, size int) (httpx.PageResponse[dto.StoryCardResponse], error) {
	storyService := &StoryService{stories: s.stories, tags: s.tags, users: s.users, follows: s.follows}
	res, total, err := s.stories.Search(ctx, q, repository.BrowseFilter{
		Tag: tag, Status: status, Language: lang, Sort: sort,
		Limit: size, Offset: page * size,
	})
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	cards, err := storyService.toCards(ctx, res)
	if err != nil {
		return httpx.PageResponse[dto.StoryCardResponse]{}, err
	}
	return httpx.NewPage(cards, page, size, total), nil
}

// Users searches users by username/display name.
func (s *SearchService) Users(ctx context.Context, q string, viewerID *uuid.UUID, page, size int) (httpx.PageResponse[dto.UserCardResponse], error) {
	users, total, err := s.users.SearchByQuery(ctx, q, size, page*size)
	if err != nil {
		return httpx.PageResponse[dto.UserCardResponse]{}, err
	}
	out := make([]dto.UserCardResponse, 0, len(users))
	for _, u := range users {
		stories, _ := s.users.CountStories(ctx, u.ID)
		followers, _ := s.follows.CountFollowers(ctx, u.ID)
		isFollowing := false
		if viewerID != nil && *viewerID != u.ID {
			isFollowing, _ = s.follows.IsFollowing(ctx, *viewerID, u.ID)
		}
		out = append(out, dto.UserCardResponse{
			ID: u.ID, Username: u.Username, DisplayName: u.DisplayName,
			AvatarURL: u.AvatarURL, Bio: u.Bio,
			StoryCount: stories, FollowerCount: followers, IsFollowing: isFollowing,
		})
	}
	return httpx.NewPage(out, page, size, total), nil
}
