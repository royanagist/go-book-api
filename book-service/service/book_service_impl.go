package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/royanagist/go-book-api/book-service/model/domain"
	"github.com/royanagist/go-book-api/book-service/model/web"
	"github.com/royanagist/go-book-api/book-service/repository"
	"go.uber.org/zap"
)

type bookServiceImpl struct {
	bookRepo repository.BookRepository
	logger   *zap.Logger
}

// NewBookService creates a new instance of BookService
func NewBookService(bookRepo repository.BookRepository, logger *zap.Logger) BookService {
	return &bookServiceImpl{
		bookRepo: bookRepo,
		logger:   logger,
	}
}

func (s *bookServiceImpl) Create(ctx context.Context, req *web.CreateBookRequest) (*web.BookResponse, error) {
	// Check if ISBN already exists
	existingBook, err := s.bookRepo.FindByISBN(ctx, req.ISBN)
	if err != nil {
		s.logger.Error("Failed to check ISBN", zap.Error(err))
		return nil, fmt.Errorf("failed to check ISBN: %w", err)
	}
	if existingBook != nil {
		return nil, fmt.Errorf("book with ISBN %s already exists", req.ISBN)
	}

	// Create book entity
	book := &domain.Book{
		ID:            uuid.New(),
		Title:         req.Title,
		Description:   req.Description,
		PublishedDate: req.PublishedDate,
		ISBN:          req.ISBN,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Save book to database
	if err := s.bookRepo.Create(ctx, book); err != nil {
		s.logger.Error("Failed to create book", zap.Error(err))
		return nil, fmt.Errorf("failed to create book: %w", err)
	}

	// Add authors
	if err := s.bookRepo.AddAuthors(ctx, book.ID, req.AuthorIDs); err != nil {
		s.logger.Error("Failed to add authors", zap.Error(err))
		return nil, fmt.Errorf("failed to add authors: %w", err)
	}

	// Add categories if provided
	if len(req.CategoryIDs) > 0 {
		if err := s.bookRepo.AddCategories(ctx, book.ID, req.CategoryIDs); err != nil {
			s.logger.Error("Failed to add categories", zap.Error(err))
			return nil, fmt.Errorf("failed to add categories: %w", err)
		}
	}

	s.logger.Info("Book created successfully", zap.String("book_id", book.ID.String()))

	// Return the created book with relationships
	return s.GetByID(ctx, book.ID)
}

func (s *bookServiceImpl) GetByID(ctx context.Context, id uuid.UUID) (*web.BookResponse, error) {
	book, err := s.bookRepo.FindByID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to find book", zap.Error(err))
		return nil, err
	}

	// Get authors
	authors, err := s.bookRepo.GetAuthorsByBookID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get authors", zap.Error(err))
		return nil, fmt.Errorf("failed to get authors: %w", err)
	}

	// Get categories
	categories, err := s.bookRepo.GetCategoriesByBookID(ctx, id)
	if err != nil {
		s.logger.Error("Failed to get categories", zap.Error(err))
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}

	return s.toBookResponse(book, authors, categories), nil
}

func (s *bookServiceImpl) GetAll(ctx context.Context, page, limit int) ([]*web.BookResponse, int64, error) {
	// Default pagination
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	books, err := s.bookRepo.FindAll(ctx, limit, offset)
	if err != nil {
		s.logger.Error("Failed to fetch books", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to fetch books: %w", err)
	}

	totalCount, err := s.bookRepo.Count(ctx)
	if err != nil {
		s.logger.Error("Failed to count books", zap.Error(err))
		return nil, 0, fmt.Errorf("failed to count books: %w", err)
	}

	var responses []*web.BookResponse
	for _, book := range books {
		authors, _ := s.bookRepo.GetAuthorsByBookID(ctx, book.ID)
		categories, _ := s.bookRepo.GetCategoriesByBookID(ctx, book.ID)
		responses = append(responses, s.toBookResponse(book, authors, categories))
	}

	return responses, totalCount, nil
}

func (s *bookServiceImpl) Update(ctx context.Context, id uuid.UUID, req *web.UpdateBookRequest) (*web.BookResponse, error) {
	// Check if book exists
	book, err := s.bookRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Title != nil {
		book.Title = *req.Title
	}
	if req.Description != nil {
		book.Description = req.Description
	}
	if req.PublishedDate != nil {
		book.PublishedDate = req.PublishedDate
	}
	if req.ISBN != nil {
		// Check if new ISBN is already used by another book
		existingBook, err := s.bookRepo.FindByISBN(ctx, *req.ISBN)
		if err != nil {
			return nil, fmt.Errorf("failed to check ISBN: %w", err)
		}
		if existingBook != nil && existingBook.ID != id {
			return nil, fmt.Errorf("ISBN %s is already used by another book", *req.ISBN)
		}
		book.ISBN = *req.ISBN
	}

	// Update book
	if err := s.bookRepo.Update(ctx, book); err != nil {
		s.logger.Error("Failed to update book", zap.Error(err))
		return nil, fmt.Errorf("failed to update book: %w", err)
	}

	// Update authors if provided
	if len(req.AuthorIDs) > 0 {
		if err := s.bookRepo.RemoveAuthors(ctx, id); err != nil {
			return nil, fmt.Errorf("failed to remove authors: %w", err)
		}
		if err := s.bookRepo.AddAuthors(ctx, id, req.AuthorIDs); err != nil {
			return nil, fmt.Errorf("failed to add authors: %w", err)
		}
	}

	// Update categories if provided
	if req.CategoryIDs != nil {
		if err := s.bookRepo.RemoveCategories(ctx, id); err != nil {
			return nil, fmt.Errorf("failed to remove categories: %w", err)
		}
		if len(req.CategoryIDs) > 0 {
			if err := s.bookRepo.AddCategories(ctx, id, req.CategoryIDs); err != nil {
				return nil, fmt.Errorf("failed to add categories: %w", err)
			}
		}
	}

	s.logger.Info("Book updated successfully", zap.String("book_id", id.String()))

	return s.GetByID(ctx, id)
}

func (s *bookServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.bookRepo.Delete(ctx, id); err != nil {
		s.logger.Error("Failed to delete book", zap.Error(err))
		return err
	}

	s.logger.Info("Book deleted successfully", zap.String("book_id", id.String()))
	return nil
}

func (s *bookServiceImpl) Search(ctx context.Context, query string, page, limit int) ([]*web.BookResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	books, err := s.bookRepo.Search(ctx, query, limit, offset)
	if err != nil {
		s.logger.Error("Failed to search books", zap.Error(err))
		return nil, fmt.Errorf("failed to search books: %w", err)
	}

	var responses []*web.BookResponse
	for _, book := range books {
		authors, _ := s.bookRepo.GetAuthorsByBookID(ctx, book.ID)
		categories, _ := s.bookRepo.GetCategoriesByBookID(ctx, book.ID)
		responses = append(responses, s.toBookResponse(book, authors, categories))
	}

	return responses, nil
}

// Helper function to convert domain models to response
func (s *bookServiceImpl) toBookResponse(book *domain.Book, authors []*domain.Author, categories []*domain.Category) *web.BookResponse {
	response := &web.BookResponse{
		ID:            book.ID,
		Title:         book.Title,
		Description:   book.Description,
		PublishedDate: book.PublishedDate,
		ISBN:          book.ISBN,
		CreatedAt:     book.CreatedAt,
		UpdatedAt:     book.UpdatedAt,
	}

	// Convert authors
	for _, author := range authors {
		response.Authors = append(response.Authors, web.AuthorResponse{
			ID:   author.ID,
			Name: author.Name,
			Bio:  author.Bio,
		})
	}

	// Convert categories
	for _, category := range categories {
		response.Categories = append(response.Categories, web.CategoryResponse{
			ID:   category.ID,
			Name: category.Name,
		})
	}

	return response
}
