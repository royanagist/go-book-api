package domain

import (
	"time"

	"github.com/google/uuid"
)

// Book represents the book entity in the database
type Book struct {
	ID            uuid.UUID  `json:"id"`
	Title         string     `json:"title"`
	Description   *string    `json:"description"`
	PublishedDate *time.Time `json:"published_date"`
	ISBN          string     `json:"isbn"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at"`
}

// Author represents the author entity in the database
type Author struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Bio       *string   `json:"bio"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Category represents the category entity in the database
type Category struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BookAuthor represents the many-to-many relationship between books and authors
type BookAuthor struct {
	BookID   uuid.UUID `json:"book_id"`
	AuthorID uuid.UUID `json:"author_id"`
}

// BookCategory represents the many-to-many relationship between books and categories
type BookCategory struct {
	BookID     uuid.UUID `json:"book_id"`
	CategoryID uuid.UUID `json:"category_id"`
}
