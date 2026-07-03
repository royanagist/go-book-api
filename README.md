# Book Service API

A RESTful API for managing books, authors, and categories built with Go and PostgreSQL.

## 📋 Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Getting Started](#getting-started)
- [API Documentation](#api-documentation)
- [Database Schema](#database-schema)
- [Testing](#testing)

## ✨ Features

- **CRUD Operations** for Books with soft delete support
- **Many-to-Many Relationships** between Books-Authors and Books-Categories
- **Search & Pagination** for book listings
- **RESTful API Design** with clean architecture
- **Input Validation** using go-playground/validator
- **Structured Logging** with Uber Zap
- **PostgreSQL Database** with connection pooling
- **Docker Support** for easy local development

## 🛠 Tech Stack

- **Language**: Go 1.26
- **Web Framework**: Fiber v2
- **Database**: PostgreSQL 15
- **Database Driver**: pgx/v5
- **Validation**: go-playground/validator
- **Logging**: Uber Zap
- **UUID**: Google UUID

## 📁 Project Structure

```
go-book-api/
├── book-service/           # Main service directory
│   ├── controller/         # HTTP handlers (REST endpoints)
│   ├── service/           # Business logic layer
│   ├── repository/        # Data access layer
│   ├── model/
│   │   ├── domain/       # Database entities
│   │   └── web/          # Request/Response DTOs
│   └── main.go           # Application entry point
├── pkg/                   # Shared packages
│   ├── config/           # Configuration (DB, Logger)
│   └── response/         # Standard API responses
├── migration/            # Database migrations
├── docker-compose.yml    # Docker infrastructure
├── Makefile             # Build and run commands
└── .env.example         # Environment variables template

```

## 🚀 Getting Started

### Prerequisites

- Go 1.26 or higher
- Docker & Docker Compose
- PostgreSQL 15 (or use Docker)
- Make (optional, for convenience)

### Installation

1. **Clone the repository**
```bash
cd /Users/royanagist/Code/go-book-api
```

2. **Copy environment file**
```bash
cp .env.example .env
```

3. **Install dependencies**
```bash
make install
# or
go mod download
```

4. **Start PostgreSQL with Docker**
```bash
make docker-up
# or
docker-compose up -d
```

5. **Wait for database to be ready** (about 10 seconds)
The migration will run automatically when the database starts.

6. **Run the application**
```bash
make run
# or
go run book-service/main.go
```

The API will be available at `http://localhost:8080`

## 📚 API Documentation

### Base URL
```
http://localhost:8080/api/v1
```

### Endpoints

#### Health Check
```http
GET /health
```

#### Books

**Create a Book**
```http
POST /api/v1/books
Content-Type: application/json

{
  "title": "Clean Code",
  "description": "A Handbook of Agile Software Craftsmanship",
  "published_date": "2008-08-01T00:00:00Z",
  "isbn": "9780132350884",
  "author_ids": ["550e8400-e29b-41d4-a716-446655440001"],
  "category_ids": ["550e8400-e29b-41d4-a716-446655440011"]
}
```

**Get All Books (with pagination)**
```http
GET /api/v1/books?page=1&limit=10
```

**Search Books**
```http
GET /api/v1/books?search=clean&page=1&limit=10
```

**Get Book by ID**
```http
GET /api/v1/books/{id}
```

**Update a Book**
```http
PUT /api/v1/books/{id}
Content-Type: application/json

{
  "title": "Updated Title",
  "description": "Updated description",
  "author_ids": ["550e8400-e29b-41d4-a716-446655440001"],
  "category_ids": ["550e8400-e29b-41d4-a716-446655440011"]
}
```

**Delete a Book (Soft Delete)**
```http
DELETE /api/v1/books/{id}
```

### Response Format

**Success Response**
```json
{
  "success": true,
  "message": "Book created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440021",
    "title": "Clean Code",
    "description": "A Handbook of Agile Software Craftsmanship",
    "published_date": "2008-08-01T00:00:00Z",
    "isbn": "9780132350884",
    "authors": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440001",
        "name": "Robert C. Martin"
      }
    ],
    "categories": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440011",
        "name": "Programming"
      }
    ],
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

**Error Response**
```json
{
  "success": false,
  "message": "Book not found"
}
```

**Paginated Response**
```json
{
  "success": true,
  "message": "Books retrieved successfully",
  "data": [...],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total_items": 50,
    "total_pages": 5
  }
}
```

## 🗄 Database Schema

### Tables

**books**
- `id` (UUID, PK)
- `title` (VARCHAR, NOT NULL)
- `description` (TEXT)
- `published_date` (DATE)
- `isbn` (VARCHAR, UNIQUE, NOT NULL)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)
- `deleted_at` (TIMESTAMP) - for soft delete

**authors**
- `id` (UUID, PK)
- `name` (VARCHAR, NOT NULL)
- `bio` (TEXT)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

**categories**
- `id` (UUID, PK)
- `name` (VARCHAR, UNIQUE, NOT NULL)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

**book_authors** (Junction Table)
- `book_id` (UUID, FK → books.id)
- `author_id` (UUID, FK → authors.id)
- Primary Key: (book_id, author_id)

**book_categories** (Junction Table)
- `book_id` (UUID, FK → books.id)
- `category_id` (UUID, FK → categories.id)
- Primary Key: (book_id, category_id)

### ERD Diagram

See `migration/001_init_schema.sql` for the complete database schema.

## 🧪 Testing

### Manual Testing with curl

**Create a book:**
```bash
curl -X POST http://localhost:8080/api/v1/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Book",
    "description": "Test Description",
    "isbn": "9781234567890",
    "author_ids": ["550e8400-e29b-41d4-a716-446655440001"],
    "category_ids": ["550e8400-e29b-41d4-a716-446655440011"]
  }'
```

**Get all books:**
```bash
curl http://localhost:8080/api/v1/books
```

**Search books:**
```bash
curl "http://localhost:8080/api/v1/books?search=clean"
```

### Running Tests

```bash
make test
# or
go test -v ./...
```

## 🛠 Available Make Commands

```bash
make help            # Show all available commands
make install         # Install dependencies
make run             # Run the application
make test            # Run tests
make test-coverage   # Run tests with coverage report
make build           # Build the application
make docker-up       # Start Docker containers
make docker-down     # Stop Docker containers
make docker-logs     # Show Docker logs
make clean           # Clean build artifacts
```

## 🐳 Docker Commands

**Start all services:**
```bash
docker-compose up -d
```

**Stop all services:**
```bash
docker-compose down
```

**View logs:**
```bash
docker-compose logs -f postgres
```

**Connect to PostgreSQL:**
```bash
docker exec -it book-api-postgres psql -U book_user -d book_db
```

## 📝 Environment Variables

See `.env.example` for all available environment variables:

- `APP_NAME` - Application name
- `APP_ENV` - Environment (development/production)
- `SERVER_PORT` - Server port (default: 8080)
- `DB_HOST` - Database host
- `DB_PORT` - Database port
- `DB_USER` - Database user
- `DB_PASSWORD` - Database password
- `DB_NAME` - Database name
- `LOG_LEVEL` - Log level (debug/info/warn/error)

## 🎯 Design Decisions

1. **Clean Architecture**: Separation of concerns with Controller → Service → Repository layers
2. **Soft Delete**: Books are soft-deleted (marked with `deleted_at`) instead of hard deletion
3. **UUID**: Using UUID v4 for primary keys for better distribution
4. **Pagination**: Default limit is 10, maximum is 100 per request
5. **Validation**: Input validation at the controller level
6. **Error Handling**: Consistent error responses across all endpoints

## 📄 License

This project is created for the Synapsis Backend Engineer Training Program.

## 👤 Author

**Royan Agist**
- GitHub: [@royanagist](https://github.com/royanagist)

## 🙏 Acknowledgments

- Synapsis Backend Training Program
- Go Fiber Framework
- pgx PostgreSQL Driver
