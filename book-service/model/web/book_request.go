package web

import (
	"time"

	"github.com/google/uuid"
)

// CreateBookRequest represents the request body for creating a book
type CreateBookRequest struct {
	Title         string      `json:"title" validate:"required,min=1,max=255"`
	Description   *string     `json:"description"`
	PublishedDate *time.Time  `json:"published_date"`
	ISBN          string      `json:"isbn" validate:"required,min=10,max=13"`
	AuthorIDs     []uuid.UUID `json:"author_ids" validate:"required,min=1"`
	CategoryIDs   []uuid.UUID `json:"category_ids"`
}

// UpdateBookRequest represents the request body for updating a book
type UpdateBookRequest struct {
	Title         *string     `json:"title" validate:"omitempty,min=1,max=255"`
	Description   *string     `json:"description"`
	PublishedDate *time.Time  `json:"published_date"`
	ISBN          *string     `json:"isbn" validate:"omitempty,min=10,max=13"`
	AuthorIDs     []uuid.UUID `json:"author_ids" validate:"omitempty,min=1"`
	CategoryIDs   []uuid.UUID `json:"category_ids"`
}

// BookQueryParams represents query parameters for filtering books
type BookQueryParams struct {
	Page     int    `query:"page"`
	Limit    int    `query:"limit"`
	Search   string `query:"search"`
	AuthorID string `query:"author_id"`
	Category string `query:"category"`
}
