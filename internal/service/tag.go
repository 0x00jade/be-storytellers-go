package service

import (
	"context"

	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/repository"
)

// TagService wraps tag lookups for the API.
type TagService struct {
	tags repository.TagRepository
}

// NewTagService constructs a TagService.
func NewTagService(tags repository.TagRepository) *TagService { return &TagService{tags: tags} }

// All returns every tag in the system.
func (s *TagService) All(ctx context.Context) ([]dto.TagResponse, error) {
	tags, err := s.tags.All(ctx)
	if err != nil {
		return nil, err
	}
	return tagResponses(tags), nil
}

// Search returns tags matching the query string.
func (s *TagService) Search(ctx context.Context, q string) ([]dto.TagResponse, error) {
	tags, err := s.tags.Search(ctx, q)
	if err != nil {
		return nil, err
	}
	return tagResponses(tags), nil
}
