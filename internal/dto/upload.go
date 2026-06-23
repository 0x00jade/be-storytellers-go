package dto

import "github.com/google/uuid"

// PresignRequest is the body for POST /upload/presign.
type PresignRequest struct {
	UploadType    string     `json:"uploadType"    binding:"required,oneof=AVATAR STORY_COVER CHAPTER_IMAGE"`
	ContentType   string     `json:"contentType"   binding:"required,oneof=image/jpeg image/png"`
	FileSizeBytes int64      `json:"fileSizeBytes" binding:"required,min=1,max=5242880"`
	ReferenceID   *uuid.UUID `json:"referenceId"`
}

// PresignResponse is returned by /upload/presign.
type PresignResponse struct {
	UploadURL string `json:"uploadUrl"`
	ObjectURL string `json:"objectUrl"`
	Key       string `json:"key"`
	ExpiresIn int    `json:"expiresIn"`
}
