# Project Structure

## 📁 Directory Layout

```
go-book-api/
│
├── 📄 .env                      # Environment variables (created from .env.example)
├── 📄 .env.example              # Environment variables template
├── 📄 .gitignore                # Git ignore file
├── 📄 go.mod                    # Go module definition
├── 📄 go.sum                    # Go dependencies checksums
├── 📄 Makefile                  # Build and run commands
├── 📄 README.md                 # Main documentation
├── 📄 QUICK_START.md            # Quick start guide
├── 📄 PROJECT_STRUCTURE.md      # This file
├── 📄 api-examples.http         # API testing examples
├── 📄 docker-compose.yml        # Docker infrastructure setup
│
├── 📁 book-service/             # Main service directory
│   ├── 📄 main.go               # Application entry point
│   │
│   ├── 📁 controller/           # HTTP handlers (REST endpoints)
│   │   └── 📄 book_controller.go
│   │
│   ├── 📁 service/              # Business logic layer
│   │   ├── 📄 book_service.go          # Interface
│   │   └── 📄 book_service_impl.go     # Implementation
│   │
│   ├── 📁 repository/           # Data access layer
│   │   ├── 📄 book_repository.go       # Interface
│   │   └── 📄 book_repository_impl.go  # Implementation
│   │
│   └── 📁 model/                # Data models
│       ├── 📁 domain/           # Database entities
│       │   └── 📄 book.go       # Book, Author, Category entities
│       │
│       └── 📁 web/              # Request/Response DTOs
│           ├── 📄 book_request.go   # Create/Update requests
│           └── 📄 book_response.go  # API responses
│
├── 📁 pkg/                      # Shared packages
│   ├── 📁 config/               # Configuration
│   │   ├── 📄 database.go       # Database connection setup
│   │   └── 📄 logger.go         # Logger setup
│   │
│   └── 📁 response/             # Standard API responses
│       └── 📄 response.go       # Success/Error/Paginated responses
│
└── 📁 migration/                # Database migrations
    └── 📄 001_init_schema.sql   # Initial database schema
```

## 🏗 Architecture Overview

### Clean Architecture Layers

```
┌─────────────────────────────────────────────┐
│           Controller Layer                  │  ← HTTP Handlers
│  (Handles HTTP requests/responses)          │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│            Service Layer                    │  ← Business Logic
│  (Validates, processes, coordinates)        │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│          Repository Layer                   │  ← Data Access
│  (Interacts with database)                  │
└─────────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────────┐
│           Database (PostgreSQL)             │  ← Persistence
└─────────────────────────────────────────────┘
```

## 📝 File Purposes

### Root Files

| File | Purpose |
|------|---------|
| `go.mod` | Go module definition with dependencies |
| `go.sum` | Dependency checksums for verification |
| `.env` | Environment variables (not in git) |
| `.env.example` | Template for environment variables |
| `Makefile` | Build, run, and test commands |
| `docker-compose.yml` | PostgreSQL container definition |
| `README.md` | Complete project documentation |
| `QUICK_START.md` | Step-by-step setup guide |
| `api-examples.http` | API testing examples |

### book-service/

| File | Purpose |
|------|---------|
| `main.go` | Application entry point, server setup |

**controller/**
- `book_controller.go` - HTTP handlers for CRUD operations

**service/**
- `book_service.go` - Business logic interface
- `book_service_impl.go` - Business logic implementation

**repository/**
- `book_repository.go` - Data access interface
- `book_repository_impl.go` - SQL queries and database operations

**model/domain/**
- `book.go` - Database entities (Book, Author, Category)

**model/web/**
- `book_request.go` - Request DTOs for Create/Update
- `book_response.go` - Response DTOs for API

### pkg/

**config/**
- `database.go` - Database connection pool setup
- `logger.go` - Structured logging configuration

**response/**
- `response.go` - Standard API response formats

### migration/

- `001_init_schema.sql` - Creates all database tables

## 🔄 Request Flow Example

### Creating a Book

```
1. HTTP POST /api/v1/books
   └─→ controller/book_controller.go → Create()
       │ ✓ Parse request body
       │ ✓ Validate input
       └─→ service/book_service_impl.go → Create()
           │ ✓ Check ISBN uniqueness
           │ ✓ Create book entity
           └─→ repository/book_repository_impl.go
               │ ✓ Insert into books table
               │ ✓ Insert into book_authors table
               │ ✓ Insert into book_categories table
               └─→ PostgreSQL Database
                   └─→ Returns success
           ←───────────────────────────────┘
           │ ✓ Fetch complete book with relations
           └─→ Return BookResponse
       ←───────────────────────────────────┘
       │ ✓ Format JSON response
       └─→ HTTP 201 Created
   ←──────────────────────────────────────┘
```

## 🎯 Key Design Patterns

### 1. Repository Pattern
Abstracts data access logic from business logic.

```go
// Interface
type BookRepository interface {
    Create(ctx context.Context, book *domain.Book) error
    FindByID(ctx context.Context, id uuid.UUID) (*domain.Book, error)
}

// Implementation
type bookRepositoryImpl struct {
    db *pgxpool.Pool
}
```

### 2. Service Pattern
Contains business logic and coordinates between layers.

```go
type BookService interface {
    Create(ctx context.Context, req *web.CreateBookRequest) (*web.BookResponse, error)
}
```

### 3. Dependency Injection
Dependencies are injected through constructors.

```go
func NewBookService(
    bookRepo repository.BookRepository,
    logger *zap.Logger,
) BookService {
    return &bookServiceImpl{
        bookRepo: bookRepo,
        logger: logger,
    }
}
```

### 4. DTO (Data Transfer Object)
Separates external API contracts from internal entities.

- `domain.Book` - Internal database entity
- `web.BookResponse` - External API response

## 📊 Database Relationships

```
┌──────────┐       ┌──────────────┐       ┌─────────┐
│  books   │───────│ book_authors │───────│ authors │
└──────────┘   1:N └──────────────┘   N:1 └─────────┘
     │
     │ 1:N
     │
┌──────────────────┐
│ book_categories  │
└──────────────────┘
     │ N:1
     │
┌────────────┐
│ categories │
└────────────┘
```

## 🔧 Adding New Features

### To add a new entity (e.g., Publisher):

1. **Create domain model**: `book-service/model/domain/publisher.go`
2. **Create DTOs**: `book-service/model/web/publisher_request.go` & `publisher_response.go`
3. **Create repository**: `book-service/repository/publisher_repository.go` & `publisher_repository_impl.go`
4. **Create service**: `book-service/service/publisher_service.go` & `publisher_service_impl.go`
5. **Create controller**: `book-service/controller/publisher_controller.go`
6. **Register routes**: In `main.go`
7. **Create migration**: `migration/002_add_publishers.sql`

## 📚 Learning Path

For novice backend engineers, study in this order:

1. **Start**: `main.go` - Understand app initialization
2. **Domain Models**: `model/domain/book.go` - Learn entities
3. **DTOs**: `model/web/*.go` - Understand request/response
4. **Repository**: `repository/*.go` - Learn database operations
5. **Service**: `service/*.go` - Understand business logic
6. **Controller**: `controller/*.go` - Learn HTTP handling
7. **Config**: `pkg/config/*.go` - Understand configuration
8. **Migration**: `migration/001_init_schema.sql` - Learn database design

## 🎓 Best Practices Implemented

✅ Clean Architecture with clear separation of concerns
✅ Interface-based design for easy testing
✅ Dependency injection for loose coupling
✅ Structured logging with context
✅ Input validation at controller level
✅ Error handling with meaningful messages
✅ Connection pooling for database
✅ Soft delete for data retention
✅ Pagination for large datasets
✅ Environment-based configuration
✅ Docker for consistent development environment
✅ Comprehensive API documentation

---

**Next Step**: Read [QUICK_START.md](QUICK_START.md) to run the project!
