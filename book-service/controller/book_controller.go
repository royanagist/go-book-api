package controller

import (
	"math"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/royanagist/go-book-api/book-service/model/web"
	"github.com/royanagist/go-book-api/book-service/service"
	"github.com/royanagist/go-book-api/pkg/response"
	"go.uber.org/zap"
)

type BookController struct {
	bookService service.BookService
	validator   *validator.Validate
	logger      *zap.Logger
}

// NewBookController creates a new instance of BookController
func NewBookController(bookService service.BookService, logger *zap.Logger) *BookController {
	return &BookController{
		bookService: bookService,
		validator:   validator.New(),
		logger:      logger,
	}
}

// Create handles POST /books
func (ctrl *BookController) Create(c *fiber.Ctx) error {
	var req web.CreateBookRequest

	if err := c.BodyParser(&req); err != nil {
		ctrl.logger.Error("Failed to parse request body", zap.Error(err))
		return response.BadRequest(c, "Invalid request body", nil)
	}

	if err := ctrl.validator.Struct(&req); err != nil {
		ctrl.logger.Error("Validation failed", zap.Error(err))
		return response.BadRequest(c, "Validation failed", err.Error())
	}

	result, err := ctrl.bookService.Create(c.Context(), &req)
	if err != nil {
		ctrl.logger.Error("Failed to create book", zap.Error(err))
		return response.InternalServerError(c, err.Error())
	}

	return response.Created(c, "Book created successfully", result)
}

// GetByID handles GET /books/:id
func (ctrl *BookController) GetByID(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.BadRequest(c, "Invalid book ID", nil)
	}

	result, err := ctrl.bookService.GetByID(c.Context(), id)
	if err != nil {
		ctrl.logger.Error("Failed to get book", zap.Error(err))
		return response.NotFound(c, "Book not found")
	}

	return response.Success(c, "Book retrieved successfully", result)
}

// GetAll handles GET /books
func (ctrl *BookController) GetAll(c *fiber.Ctx) error {
	var params web.BookQueryParams

	if err := c.QueryParser(&params); err != nil {
		ctrl.logger.Error("Failed to parse query params", zap.Error(err))
		return response.BadRequest(c, "Invalid query parameters", nil)
	}

	// Default values
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 {
		params.Limit = 10
	}
	if params.Limit > 100 {
		params.Limit = 100
	}

	// If search query is provided, use search
	if params.Search != "" {
		results, err := ctrl.bookService.Search(c.Context(), params.Search, params.Page, params.Limit)
		if err != nil {
			ctrl.logger.Error("Failed to search books", zap.Error(err))
			return response.InternalServerError(c, "Failed to search books")
		}
		return response.Success(c, "Books retrieved successfully", results)
	}

	results, totalCount, err := ctrl.bookService.GetAll(c.Context(), params.Page, params.Limit)
	if err != nil {
		ctrl.logger.Error("Failed to get books", zap.Error(err))
		return response.InternalServerError(c, "Failed to retrieve books")
	}

	totalPages := int(math.Ceil(float64(totalCount) / float64(params.Limit)))

	pagination := &response.PaginationMeta{
		Page:       params.Page,
		Limit:      params.Limit,
		TotalItems: totalCount,
		TotalPages: totalPages,
	}

	return response.Paginated(c, "Books retrieved successfully", results, pagination)
}

// Update handles PUT /books/:id
func (ctrl *BookController) Update(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.BadRequest(c, "Invalid book ID", nil)
	}

	var req web.UpdateBookRequest

	if err := c.BodyParser(&req); err != nil {
		ctrl.logger.Error("Failed to parse request body", zap.Error(err))
		return response.BadRequest(c, "Invalid request body", nil)
	}

	if err := ctrl.validator.Struct(&req); err != nil {
		ctrl.logger.Error("Validation failed", zap.Error(err))
		return response.BadRequest(c, "Validation failed", err.Error())
	}

	result, err := ctrl.bookService.Update(c.Context(), id, &req)
	if err != nil {
		ctrl.logger.Error("Failed to update book", zap.Error(err))
		if err.Error() == "book not found" {
			return response.NotFound(c, "Book not found")
		}
		return response.InternalServerError(c, err.Error())
	}

	return response.Success(c, "Book updated successfully", result)
}

// Delete handles DELETE /books/:id
func (ctrl *BookController) Delete(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.BadRequest(c, "Invalid book ID", nil)
	}

	if err := ctrl.bookService.Delete(c.Context(), id); err != nil {
		ctrl.logger.Error("Failed to delete book", zap.Error(err))
		if err.Error() == "book not found" {
			return response.NotFound(c, "Book not found")
		}
		return response.InternalServerError(c, "Failed to delete book")
	}

	return response.Success(c, "Book deleted successfully", nil)
}
