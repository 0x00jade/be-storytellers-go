// Package httpx provides shared HTTP response envelopes and helpers.
package httpx

import (
	"net/http"

	"github.com/demo/be-storytellers-go/internal/apperr"
	"github.com/gin-gonic/gin"
)

// APIResponse is the canonical envelope used by every endpoint.
// It mirrors the Spring `ApiResponse` record for client compatibility.
type APIResponse[T any] struct {
	Success bool   `json:"success"`
	Data    T      `json:"data,omitempty"`
	Message string `json:"message,omitempty"`
	Code    string `json:"code,omitempty"`
}

// PageResponse mirrors the Spring `PageResponse` shape (zero-indexed page).
type PageResponse[T any] struct {
	Content    []T   `json:"content"`
	Page       int   `json:"page"`
	Size       int   `json:"size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

// NewPage builds a PageResponse from a slice + total.
func NewPage[T any](content []T, page, size int, total int64) PageResponse[T] {
	if content == nil {
		content = []T{}
	}
	totalPages := 0
	if size > 0 {
		totalPages = int((total + int64(size) - 1) / int64(size))
	}
	return PageResponse[T]{
		Content:    content,
		Page:       page,
		Size:       size,
		Total:      total,
		TotalPages: totalPages,
	}
}

// OK writes a 200 success envelope.
func OK[T any](c *gin.Context, data T) {
	c.JSON(http.StatusOK, APIResponse[T]{Success: true, Data: data})
}

// Created writes a 201 success envelope.
func Created[T any](c *gin.Context, data T) {
	c.JSON(http.StatusCreated, APIResponse[T]{Success: true, Data: data})
}

// NoContent writes a 204 with no body.
func NoContent(c *gin.Context) { c.Status(http.StatusNoContent) }

// Error writes a typed application error response and aborts the request.
func Error(c *gin.Context, err error) {
	if e := apperr.As(err); e != nil {
		c.AbortWithStatusJSON(e.Status, APIResponse[any]{
			Success: false,
			Message: e.Message,
			Code:    e.Code,
		})
		return
	}
	c.AbortWithStatusJSON(http.StatusInternalServerError, APIResponse[any]{
		Success: false,
		Message: "An unexpected error occurred",
		Code:    "INTERNAL_ERROR",
	})
}
