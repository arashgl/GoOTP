.PHONY: help dev build test clean migrate swag up down dev-air

# Default target
help:
	@echo "Available commands:"
	@echo "  dev        - Run the application in development mode"
	@echo "  dev-air    - Run with hot reload using Air"
	@echo "  build      - Build the application"
	@echo "  test       - Run tests"
	@echo "  clean      - Clean build artifacts"
	@echo "  migrate    - Run database migrations"
	@echo "  migrate-create - Create new migration"
	@echo "  migrate-down   - Rollback last migration"
	@echo "  migrate-status - Show migration status"
	@echo "  swag       - Generate Swagger documentation"
	@echo "  up         - Start all services with Docker Compose"
	@echo "  down       - Stop all services with Docker Compose"
	@echo "  up-dev     - Start development services (PostgreSQL + Redis)"
	@echo "  down-dev   - Stop development services"
	@echo "  logs-dev   - View development services logs"

# Development mode
dev:
	@echo "Starting development server..."
	go run cmd/api/main.go

# Development mode with hot reload (Air)
dev-air:
	@echo "Starting development server with hot reload..."
	air

# Setup development environment
setup-dev:
	@echo "Setting up development environment..."
	@if [ ! -f .env ]; then \
		echo "Creating .env file from template..."; \
		cp env.example .env; \
		echo "✅ .env file created. Please edit it with your local settings."; \
	else \
		echo "✅ .env file already exists."; \
	fi

# Build the application
build:
	@echo "Building application..."
	go build -o bin/api cmd/api/main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	go clean

# Generate Swagger documentation
swag:
	@echo "Generating Swagger documentation..."
	swag init -g cmd/api/main.go -o docs
	@echo "Swagger documentation generated successfully!"

# Run database migrations
migrate:
	@echo "Running database migrations..."
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/otp_auth?sslmode=disable" up

# Create new migration
migrate-create:
	@echo "Creating new migration..."
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

# Rollback last migration
migrate-down:
	@echo "Rolling back last migration..."
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/otp_auth?sslmode=disable" down 1

# Show migration status
migrate-status:
	@echo "Migration status:"
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/otp_auth?sslmode=disable" version

# Start services with Docker Compose
up:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

# Stop services with Docker Compose
down:
	@echo "Stopping services with Docker Compose..."
	docker-compose down

# Start development services (PostgreSQL + Redis only)
up-dev:
	@echo "Starting development services (PostgreSQL + Redis)..."
	docker-compose -f docker-compose.dev.yml up -d

# Stop development services
down-dev:
	@echo "Stopping development services..."
	docker-compose -f docker-compose.dev.yml down

# View development services logs
logs-dev:
	@echo "Viewing development services logs..."
	docker-compose -f docker-compose.dev.yml logs -f

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...

# Lint code
lint:
	@echo "Linting code..."
	golangci-lint run

# Show help
help:
	@echo "Available commands:"
	@echo "  setup-dev    - Setup development environment (.env file)"
	@echo "  dev          - Run in development mode"
	@echo "  dev-air      - Run with hot reload (Air)"
	@echo "  build        - Build the application"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  migrate      - Run database migrations"
	@echo "  migrate-create - Create new migration"
	@echo "  migrate-down - Rollback last migration"
	@echo "  migrate-status - Show migration status"
	@echo "  swag         - Generate Swagger docs"
	@echo "  up           - Start all services"
	@echo "  down         - Stop all services"
	@echo "  logs         - View service logs"
	@echo "  up-dev       - Start development services (PostgreSQL + Redis)"
	@echo "  down-dev     - Stop development services"
	@echo "  logs-dev     - View development services logs"
	@echo "  deps         - Install dependencies"
	@echo "  fmt          - Format code"
	@echo "  lint         - Lint code"


