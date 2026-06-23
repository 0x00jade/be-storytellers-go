package service

import (
	"context"
	"fmt"
	"time"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/demo/be-storytellers-go/internal/dto"
	"github.com/demo/be-storytellers-go/internal/storage"
	"github.com/google/uuid"
)

// UploadService produces presigned S3 URLs for the client to upload directly.
type UploadService struct {
	s3 *storage.S3
}

// NewUploadService constructs an UploadService.
func NewUploadService(s3 *storage.S3) *UploadService { return &UploadService{s3: s3} }

const presignTTL = 5 * time.Minute

// Presign returns an S3 PUT URL plus the eventual object URL.
func (s *UploadService) Presign(ctx context.Context, userID uuid.UUID, req dto.PresignRequest) (*dto.PresignResponse, error) {
	if s.s3 == nil {
		return nil, apperr.Internal("storage not configured")
	}
	key, err := s.buildKey(req, userID)
	if err != nil {
		return nil, err
	}
	uploadURL, err := s.s3.PresignPut(ctx, key, req.ContentType, presignTTL)
	if err != nil {
		return nil, err
	}
	return &dto.PresignResponse{
		UploadURL: uploadURL,
		ObjectURL: s.s3.BuildObjectURL(key),
		Key:       key,
		ExpiresIn: int(presignTTL.Seconds()),
	}, nil
}

func (s *UploadService) buildKey(req dto.PresignRequest, userID uuid.UUID) (string, error) {
	ext := "jpg"
	if req.ContentType == "image/png" {
		ext = "png"
	}
	switch req.UploadType {
	case "AVATAR":
		return fmt.Sprintf("avatars/%s/%s.%s", userID, uuid.NewString(), ext), nil
	case "STORY_COVER":
		if req.ReferenceID == nil {
			return "", apperr.BadRequest("referenceId (storyId) is required for STORY_COVER")
		}
		return fmt.Sprintf("covers/%s/%s.%s", *req.ReferenceID, uuid.NewString(), ext), nil
	case "CHAPTER_IMAGE":
		if req.ReferenceID == nil {
			return "", apperr.BadRequest("referenceId (chapterId) is required for CHAPTER_IMAGE")
		}
		return fmt.Sprintf("chapter-images/%s/%s.%s", *req.ReferenceID, uuid.NewString(), ext), nil
	default:
		return "", apperr.BadRequest("invalid uploadType")
	}
}
