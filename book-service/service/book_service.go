package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/royanagist/go-book-api/book-service/model/web"
)

// BookService defines the interface for book business logic
type BookService interface {
	// Create creates a new book
	Create(ctx context.Context, req *web.CreateBookRequest) (*web.BookResponse, error)

	// GetByID retrieves a book by its ID
	GetByID(ctx context.Context, id uuid.UUID) (*web.BookResponse, error)

	// GetAll retrieves all books with pagination
	GetAll(ctx context.Context, page, limit int) ([]*web.BookResponse, int64, error)

	// Update updates an existing book
	Update(ctx context.Context, id uuid.UUID, req *web.UpdateBookRequest) (*web.BookResponse, error)

	// Delete deletes a book
	Delete(ctx context.Context, id uuid.UUID) error

	// Search searches books by title
	Search(ctx context.Context, query string, page, limit int) ([]*web.BookResponse, error)
}
