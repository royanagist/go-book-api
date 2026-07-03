# Quick Start Guide

This guide will help you get the Book Service API up and running in 5 minutes.

## Prerequisites Check

Make sure you have:
- ✅ Go 1.26+ installed
- ✅ Docker installed and running
- ✅ PostgreSQL client installed (optional, for direct DB access)

## Step-by-Step Setup

### 1. Start the Database

Open a terminal and run:

```bash
cd /Users/royanagist/Code/go-book-api
make docker-up
```

Wait about 10 seconds for PostgreSQL to start and initialize. You should see:
```
✅ Container book-api-postgres  Started
```

### 2. Verify Database is Ready

Check the logs:
```bash
make docker-logs
```

Look for: `database system is ready to accept connections`

### 3. Start the API Server

In a **new terminal window**:

```bash
cd /Users/royanagist/Code/go-book-api
make run
```

You should see:
```
{"level":"info","ts":"...","msg":"Database connection established","host":"localhost","database":"book_db"}
{"level":"info","ts":"...","msg":"Server started successfully","port":"8080"}
```

### 4. Test the API

Open a **third terminal window** and test:

```bash
# Health check
curl http://localhost:8080/health

# Get all books (should return 2 sample books)
curl http://localhost:8080/api/v1/books

# Get a specific book
curl http://localhost:8080/api/v1/books/550e8400-e29b-41d4-a716-446655440021
```

## Creating Your First Book

```bash
curl -X POST http://localhost:8080/api/v1/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "The Pragmatic Programmer",
    "description": "Your Journey To Mastery",
    "published_date": "1999-10-30T00:00:00Z",
    "isbn": "9780201616224",
    "author_ids": ["550e8400-e29b-41d4-a716-446655440001"],
    "category_ids": ["550e8400-e29b-41d4-a716-446655440011"]
  }'
```

## Common Commands

```bash
# Install dependencies
make install

# Run the app
make run

# Run tests
make test

# Start Docker
make docker-up

# Stop Docker
make docker-down

# View Docker logs
make docker-logs

# Clean up
make clean
```

## Testing with Different Tools

### Using curl (Terminal)
See examples above.

### Using HTTPie (Better than curl)
```bash
# Install: brew install httpie

http GET localhost:8080/api/v1/books
http POST localhost:8080/api/v1/books title="Test Book" isbn="1234567890123" author_ids:='["550e8400-e29b-41d4-a716-446655440001"]'
```

### Using Postman or Insomnia
1. Import the collection from `api-examples.http`
2. Set base URL to `http://localhost:8080/api/v1`

### Using VSCode REST Client
1. Install "REST Client" extension
2. Open `api-examples.http`
3. Click "Send Request" above each request

## Sample Data

The database comes pre-loaded with:

**Books:**
- Clean Code (ID: 550e8400-e29b-41d4-a716-446655440021)
- Refactoring (ID: 550e8400-e29b-41d4-a716-446655440022)

**Authors:**
- Robert C. Martin (ID: 550e8400-e29b-41d4-a716-446655440001)
- Martin Fowler (ID: 550e8400-e29b-41d4-a716-446655440002)

**Categories:**
- Programming (ID: 550e8400-e29b-41d4-a716-446655440011)
- Software Engineering (ID: 550e8400-e29b-41d4-a716-446655440012)
- Design Patterns (ID: 550e8400-e29b-41d4-a716-446655440013)

## Troubleshooting

### Database connection failed
```bash
# Check if PostgreSQL is running
docker ps | grep postgres

# Restart the container
make docker-down
make docker-up
```

### Port 8080 already in use
```bash
# Find the process using port 8080
lsof -i :8080

# Kill it or change SERVER_PORT in .env
```

### Cannot find module errors
```bash
# Reinstall dependencies
make install
```

## Next Steps

1. Read the full [README.md](README.md)
2. Review the [API Documentation](README.md#-api-documentation)
3. Check the [Database Schema](README.md#-database-schema)
4. Start building your features!

## Stopping Everything

When you're done:

```bash
# Stop the API server: Ctrl+C in the terminal running the app

# Stop Docker
make docker-down
```

---

**Happy Coding! 🚀**
