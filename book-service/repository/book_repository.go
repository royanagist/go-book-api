package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/royanagist/go-book-api/book-service/model/domain"
)

// BookRepository defines the interface for book data operations
type BookRepository interface {
	// Create creates a new book
	Create(ctx context.Context, book *domain.Book) error

	// FindByID retrieves a book by its ID (excluding soft-deleted)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Book, error)

	// FindAll retrieves all books with pagination (excluding soft-deleted)
	FindAll(ctx context.Context, limit, offset int) ([]*domain.Book, error)

	// Update updates an existing book
	Update(ctx context.Context, book *domain.Book) error

	// Delete soft deletes a book
	Delete(ctx context.Context, id uuid.UUID) error

	// Count returns the total number of non-deleted books
	Count(ctx context.Context) (int64, error)

	// FindByISBN retrieves a book by its ISBN
	FindByISBN(ctx context.Context, isbn string) (*domain.Book, error)

	// Search searches books by title (excluding soft-deleted)
	Search(ctx context.Context, query string, limit, offset int) ([]*domain.Book, error)

	// AddAuthors adds authors to a book
	AddAuthors(ctx context.Context, bookID uuid.UUID, authorIDs []uuid.UUID) error

	// RemoveAuthors removes all authors from a book
	RemoveAuthors(ctx context.Context, bookID uuid.UUID) error

	// GetAuthorsByBookID retrieves all authors for a specific book
	GetAuthorsByBookID(ctx context.Context, bookID uuid.UUID) ([]*domain.Author, error)

	// AddCategories adds categories to a book
	AddCategories(ctx context.Context, bookID uuid.UUID, categoryIDs []uuid.UUID) error

	// RemoveCategories removes all categories from a book
	RemoveCategories(ctx context.Context, bookID uuid.UUID) error

	// GetCategoriesByBookID retrieves all categories for a specific book
	GetCategoriesByBookID(ctx context.Context, bookID uuid.UUID) ([]*domain.Category, error)
}
