package service

import (
	"context"
	"errors"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/httpx"
	"github.com/demo/be-storytellers-go/internal/models"
	"github.com/demo/be-storytellers-go/internal/repository"
	"github.com/google/uuid"
)

// CommentService implements comment + voting use cases.
type CommentService struct {
	comments repository.CommentRepository
	chapters repository.ChapterRepository
	stories  repository.StoryRepository
	users    repository.UserRepository
}

// NewCommentService constructs a CommentService.
func NewCommentService(comments repository.CommentRepository, chapters repository.ChapterRepository,
	stories repository.StoryRepository, users repository.UserRepository) *CommentService {
	return &CommentService{comments: comments, chapters: chapters, stories: stories, users: users}
}

func (s *CommentService) resolveChapter(ctx context.Context, slug string, number int) (*models.Chapter, error) {
	st, err := s.stories.FindBySlug(ctx, slug)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("Story not found")
	}
	if err != nil {
		return nil, err
	}
	ch, err := s.chapters.FindByStoryAndNumber(ctx, st.ID, number)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("Chapter not found")
	}
	return ch, err
}

// ListTopLevel returns top-level comments for a chapter.
func (s *CommentService) ListTopLevel(ctx context.Context, slug string, number int, sort string, viewerID *uuid.UUID, page, size int) (httpx.PageResponse[dto.CommentResponse], error) {
	ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return httpx.PageResponse[dto.CommentResponse]{}, err
	}
	comments, total, err := s.comments.ListTopLevel(ctx, ch.ID, sort, size, page*size)
	if err != nil {
		return httpx.PageResponse[dto.CommentResponse]{}, err
	}
	out, err := s.enrich(ctx, comments, viewerID)
	if err != nil {
		return httpx.PageResponse[dto.CommentResponse]{}, err
	}
	return httpx.NewPage(out, page, size, total), nil
}

// ListReplies returns the direct replies to a comment.
func (s *CommentService) ListReplies(ctx context.Context, parentID uuid.UUID, viewerID *uuid.UUID, page, size int) (httpx.PageResponse[dto.CommentResponse], error) {
	if _, err := s.comments.FindByID(ctx, parentID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return httpx.PageResponse[dto.CommentResponse]{}, apperr.NotFound("Comment not found")
		}
		return httpx.PageResponse[dto.CommentResponse]{}, err
	}
	comments, total, err := s.comments.ListReplies(ctx, parentID, size, page*size)
	if err != nil {
		return httpx.PageResponse[dto.CommentResponse]{}, err
	}
	out, err := s.enrich(ctx, comments, viewerID)
	if err != nil {
		return httpx.PageResponse[dto.CommentResponse]{}, err
	}
	return httpx.NewPage(out, page, size, total), nil
}

// Create posts a new comment, optionally as a reply.
func (s *CommentService) Create(ctx context.Context, slug string, number int, userID uuid.UUID, req dto.CreateCommentRequest) (*dto.CommentResponse, error) {
	ch, err := s.resolveChapter(ctx, slug, number)
	if err != nil {
		return nil, err
	}
	c, err := s.comments.Create(ctx, ch.ID, userID, req.ParentID, req.Content)
	if err != nil {
		return nil, err
	}
	out, err := s.enrich(ctx, []*models.Comment{c}, &userID)
	if err != nil {
		return nil, err
	}
	return &out[0], nil
}

// Update modifies the content of a comment authored by the user.
func (s *CommentService) Update(ctx context.Context, id, userID uuid.UUID, req dto.UpdateCommentRequest) (*dto.CommentResponse, error) {
	c, err := s.comments.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.NotFound("Comment not found")
	}
	if err != nil {
		return nil, err
	}
	if c.UserID != userID {
		return nil, apperr.Forbidden("Not the comment author")
	}
	updated, err := s.comments.UpdateContent(ctx, id, req.Content)
	if err != nil {
		return nil, err
	}
	out, err := s.enrich(ctx, []*models.Comment{updated}, &userID)
	if err != nil {
		return nil, err
	}
	return &out[0], nil
}

// Delete soft-deletes a comment owned by the user.
func (s *CommentService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	c, err := s.comments.FindByID(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return apperr.NotFound("Comment not found")
	}
	if err != nil {
		return err
	}
	if c.UserID != userID {
		return apperr.Forbidden("Not the comment author")
	}
	return s.comments.SoftDelete(ctx, id)
}

// Vote upserts a -1/+1 vote and returns the new tally.
func (s *CommentService) Vote(ctx context.Context, id, userID uuid.UUID, vote int) (*dto.VoteResponse, error) {
	if vote != -1 && vote != 1 {
		return nil, apperr.BadRequest("vote must be -1 or 1")
	}
	if _, err := s.comments.FindByID(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound("Comment not found")
		}
		return nil, err
	}
	count, userVote, err := s.comments.UpsertVote(ctx, id, userID, vote)
	if err != nil {
		return nil, err
	}
	return &dto.VoteResponse{VoteCount: count, UserVote: userVote}, nil
}

func (s *CommentService) enrich(ctx context.Context, comments []*models.Comment, viewerID *uuid.UUID) ([]dto.CommentResponse, error) {
	if len(comments) == 0 {
		return []dto.CommentResponse{}, nil
	}
	commentIDs := make([]uuid.UUID, 0, len(comments))
	userIDs := make(map[uuid.UUID]struct{}, len(comments))
	for _, c := range comments {
		commentIDs = append(commentIDs, c.ID)
		userIDs[c.UserID] = struct{}{}
	}
	userByID := make(map[uuid.UUID]*models.User, len(userIDs))
	for id := range userIDs {
		u, err := s.users.FindByID(ctx, id)
		if err != nil {
			return nil, err
		}
		userByID[id] = u
	}
	var voteMap map[uuid.UUID]int
	if viewerID != nil {
		m, err := s.comments.UserVotes(ctx, *viewerID, commentIDs)
		if err != nil {
			return nil, err
		}
		voteMap = m
	}
	out := make([]dto.CommentResponse, 0, len(comments))
	for _, c := range comments {
		var userVote *int
		if v, ok := voteMap[c.ID]; ok {
			v := v
			userVote = &v
		}
		replies, _ := s.comments.ReplyCount(ctx, c.ID)
		u := userByID[c.UserID]
		out = append(out, dto.CommentResponse{
			ID: c.ID,
			User: dto.CommentUserDTO{
				ID: u.ID, Username: u.Username, DisplayName: u.DisplayName, AvatarURL: u.AvatarURL,
			},
			Content:    c.Content,
			VoteCount:  c.VoteCount,
			UserVote:   userVote,
			ReplyCount: replies,
			IsDeleted:  c.IsDeleted,
			CreatedAt:  c.CreatedAt,
			UpdatedAt:  c.UpdatedAt,
		})
	}
	return out, nil
}
