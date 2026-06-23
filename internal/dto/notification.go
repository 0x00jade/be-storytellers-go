package dto

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// NotificationResponse is a single notification record.
// Payload is opaque JSON returned as-is from the DB.
type NotificationResponse struct {
	ID        uuid.UUID       `json:"id"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	IsRead    bool            `json:"isRead"`
	CreatedAt time.Time       `json:"createdAt"`
}

// MarkReadResponse is returned by mark-all-read.
type MarkReadResponse struct {
	MarkedRead int `json:"markedRead"`
}

// SingleReadResponse is returned after marking one notification read.
type SingleReadResponse struct {
	ID     uuid.UUID `json:"id"`
	IsRead bool      `json:"isRead"`
}
