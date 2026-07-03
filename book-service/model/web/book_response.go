package web

import (
	"time"

	"github.com/google/uuid"
)

// BookResponse represents a single book in API responses
type BookResponse struct {
	ID            uuid.UUID         `json:"id"`
	Title         string            `json:"title"`
	Description   *string           `json:"description,omitempty"`
	PublishedDate *time.Time        `json:"published_date,omitempty"`
	ISBN          string            `json:"isbn"`
	Authors       []AuthorResponse  `json:"authors,omitempty"`
	Categories    []CategoryResponse `json:"categories,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

// AuthorResponse represents an author in API responses
type AuthorResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Bio  *string   `json:"bio,omitempty"`
}

// CategoryResponse represents a category in API responses
type CategoryResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
