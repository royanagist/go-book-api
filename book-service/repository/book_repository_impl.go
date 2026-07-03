package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/royanagist/go-book-api/book-service/model/domain"
)

type bookRepositoryImpl struct {
	db *pgxpool.Pool
}

// NewBookRepository creates a new instance of BookRepository
func NewBookRepository(db *pgxpool.Pool) BookRepository {
	return &bookRepositoryImpl{db: db}
}

func (r *bookRepositoryImpl) Create(ctx context.Context, book *domain.Book) error {
	query := `
		INSERT INTO books (id, title, description, published_date, isbn, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.Exec(ctx, query,
		book.ID,
		book.Title,
		book.Description,
		book.PublishedDate,
		book.ISBN,
		book.CreatedAt,
		book.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create book: %w", err)
	}

	return nil
}

func (r *bookRepositoryImpl) FindByID(ctx context.Context, id uuid.UUID) (*domain.Book, error) {
	query := `
		SELECT id, title, description, published_date, isbn, created_at, updated_at, deleted_at
		FROM books
		WHERE id = $1 AND deleted_at IS NULL
	`

	var book domain.Book
	err := r.db.QueryRow(ctx, query, id).Scan(
		&book.ID,
		&book.Title,
		&book.Description,
		&book.PublishedDate,
		&book.ISBN,
		&book.CreatedAt,
		&book.UpdatedAt,
		&book.DeletedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("book not found")
		}
		return nil, fmt.Errorf("failed to find book: %w", err)
	}

	return &book, nil
}

func (r *bookRepositoryImpl) FindAll(ctx context.Context, limit, offset int) ([]*domain.Book, error) {
	query := `
		SELECT id, title, description, published_date, isbn, created_at, updated_at, deleted_at
		FROM books
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch books: %w", err)
	}
	defer rows.Close()

	var books []*domain.Book
	for rows.Next() {
		var book domain.Book
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Description,
			&book.PublishedDate,
			&book.ISBN,
			&book.CreatedAt,
			&book.UpdatedAt,
			&book.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan book: %w", err)
		}
		books = append(books, &book)
	}

	return books, nil
}

func (r *bookRepositoryImpl) Update(ctx context.Context, book *domain.Book) error {
	query := `
		UPDATE books
		SET title = $2, description = $3, published_date = $4, isbn = $5, updated_at = $6
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(ctx, query,
		book.ID,
		book.Title,
		book.Description,
		book.PublishedDate,
		book.ISBN,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("failed to update book: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("book not found")
	}

	return nil
}

func (r *bookRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE books
		SET deleted_at = $2
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(ctx, query, id, time.Now())
	if err != nil {
		return fmt.Errorf("failed to delete book: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("book not found")
	}

	return nil
}

func (r *bookRepositoryImpl) Count(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM books WHERE deleted_at IS NULL`

	var count int64
	err := r.db.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count books: %w", err)
	}

	return count, nil
}

func (r *bookRepositoryImpl) FindByISBN(ctx context.Context, isbn string) (*domain.Book, error) {
	query := `
		SELECT id, title, description, published_date, isbn, created_at, updated_at, deleted_at
		FROM books
		WHERE isbn = $1 AND deleted_at IS NULL
	`

	var book domain.Book
	err := r.db.QueryRow(ctx, query, isbn).Scan(
		&book.ID,
		&book.Title,
		&book.Description,
		&book.PublishedDate,
		&book.ISBN,
		&book.CreatedAt,
		&book.UpdatedAt,
		&book.DeletedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil // ISBN not found, but not an error
		}
		return nil, fmt.Errorf("failed to find book by ISBN: %w", err)
	}

	return &book, nil
}

func (r *bookRepositoryImpl) Search(ctx context.Context, query string, limit, offset int) ([]*domain.Book, error) {
	sqlQuery := `
		SELECT id, title, description, published_date, isbn, created_at, updated_at, deleted_at
		FROM books
		WHERE deleted_at IS NULL AND title ILIKE $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	searchPattern := "%" + query + "%"
	rows, err := r.db.Query(ctx, sqlQuery, searchPattern, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search books: %w", err)
	}
	defer rows.Close()

	var books []*domain.Book
	for rows.Next() {
		var book domain.Book
		err := rows.Scan(
			&book.ID,
			&book.Title,
			&book.Description,
			&book.PublishedDate,
			&book.ISBN,
			&book.CreatedAt,
			&book.UpdatedAt,
			&book.DeletedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan book: %w", err)
		}
		books = append(books, &book)
	}

	return books, nil
}

func (r *bookRepositoryImpl) AddAuthors(ctx context.Context, bookID uuid.UUID, authorIDs []uuid.UUID) error {
	query := `INSERT INTO book_authors (book_id, author_id) VALUES ($1, $2)`

	for _, authorID := range authorIDs {
		_, err := r.db.Exec(ctx, query, bookID, authorID)
		if err != nil {
			return fmt.Errorf("failed to add author %s to book: %w", authorID, err)
		}
	}

	return nil
}

func (r *bookRepositoryImpl) RemoveAuthors(ctx context.Context, bookID uuid.UUID) error {
	query := `DELETE FROM book_authors WHERE book_id = $1`

	_, err := r.db.Exec(ctx, query, bookID)
	if err != nil {
		return fmt.Errorf("failed to remove authors from book: %w", err)
	}

	return nil
}

func (r *bookRepositoryImpl) GetAuthorsByBookID(ctx context.Context, bookID uuid.UUID) ([]*domain.Author, error) {
	query := `
		SELECT a.id, a.name, a.bio, a.created_at, a.updated_at
		FROM authors a
		INNER JOIN book_authors ba ON a.id = ba.author_id
		WHERE ba.book_id = $1
		ORDER BY a.name
	`

	rows, err := r.db.Query(ctx, query, bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch authors: %w", err)
	}
	defer rows.Close()

	var authors []*domain.Author
	for rows.Next() {
		var author domain.Author
		err := rows.Scan(
			&author.ID,
			&author.Name,
			&author.Bio,
			&author.CreatedAt,
			&author.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan author: %w", err)
		}
		authors = append(authors, &author)
	}

	return authors, nil
}

func (r *bookRepositoryImpl) AddCategories(ctx context.Context, bookID uuid.UUID, categoryIDs []uuid.UUID) error {
	if len(categoryIDs) == 0 {
		return nil
	}

	query := `INSERT INTO book_categories (book_id, category_id) VALUES ($1, $2)`

	for _, categoryID := range categoryIDs {
		_, err := r.db.Exec(ctx, query, bookID, categoryID)
		if err != nil {
			return fmt.Errorf("failed to add category %s to book: %w", categoryID, err)
		}
	}

	return nil
}

func (r *bookRepositoryImpl) RemoveCategories(ctx context.Context, bookID uuid.UUID) error {
	query := `DELETE FROM book_categories WHERE book_id = $1`

	_, err := r.db.Exec(ctx, query, bookID)
	if err != nil {
		return fmt.Errorf("failed to remove categories from book: %w", err)
	}

	return nil
}

func (r *bookRepositoryImpl) GetCategoriesByBookID(ctx context.Context, bookID uuid.UUID) ([]*domain.Category, error) {
	query := `
		SELECT c.id, c.name, c.created_at, c.updated_at
		FROM categories c
		INNER JOIN book_categories bc ON c.id = bc.category_id
		WHERE bc.book_id = $1
		ORDER BY c.name
	`

	rows, err := r.db.Query(ctx, query, bookID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch categories: %w", err)
	}
	defer rows.Close()

	var categories []*domain.Category
	for rows.Next() {
		var category domain.Category
		err := rows.Scan(
			&category.ID,
			&category.Name,
			&category.CreatedAt,
			&category.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		categories = append(categories, &category)
	}

	return categories, nil
}
