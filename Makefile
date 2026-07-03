.PHONY: help install run dev test clean docker-up docker-down migrate-up migrate-down

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Install dependencies
	go mod download
	go mod tidy

run: ## Run the application
	go run book-service/main.go

dev: ## Run with hot reload (requires air)
	air

test: ## Run tests
	go test -v -cover ./...

test-coverage: ## Run tests with coverage report
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean: ## Clean build artifacts
	go clean
	rm -rf bin/
	rm -f coverage.out coverage.html

build: ## Build the application
	go build -o bin/book-service book-service/main.go

docker-up: ## Start Docker containers
	docker-compose up -d

docker-down: ## Stop Docker containers
	docker-compose down

docker-logs: ## Show Docker logs
	docker-compose logs -f

migrate-create: ## Create a new migration file (use: make migrate-create NAME=create_books_table)
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=your_migration_name"; \
		exit 1; \
	fi
	@echo "Creating migration: $(NAME)"
	@touch migration/$(shell date +%Y%m%d%H%M%S)_$(NAME).up.sql
	@touch migration/$(shell date +%Y%m%d%H%M%S)_$(NAME).down.sql
	@echo "Migration files created in migration/"
