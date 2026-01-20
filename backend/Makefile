.PHONY: help run build test clean lint format deps

# Default target
help:
	@echo "Aether Backend - Available Commands:"
	@echo ""
	@echo "  make run      - Run the development server"
	@echo "  make build    - Build the production binary"
	@echo "  make test     - Run all tests"
	@echo "  make lint     - Run linters"
	@echo "  make format   - Format code"
	@echo "  make clean    - Clean build artifacts"
	@echo "  make deps     - Download dependencies"
	@echo ""

# Run development server
run:
	@echo "Starting Aether API server..."
	go run cmd/api/main.go

# Build production binary
build:
	@echo "Building production binary..."
	go build -ldflags="-s -w" -o bin/aether-api cmd/api/main.go
	@echo "✅ Binary created at bin/aether-api"

# Run tests
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	@echo "✅ Tests completed"

# Run linters
lint:
	@echo "Running linters..."
	@command -v golangci-lint > /dev/null 2>&1 || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...
	@echo "✅ Linting completed"

# Format code
format:
	@echo "Formatting code..."
	go fmt ./...
	goimports -w .
	@echo "✅ Code formatted"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out
	@echo "✅ Clean completed"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod verify
	@echo "✅ Dependencies downloaded"

# Development setup
setup: deps
	@echo "Setting up development environment..."
	@if [ ! -f .env ]; then \
		cp .env.example .env 2>/dev/null || echo "No .env.example found"; \
	fi
	@echo "✅ Setup completed"
	@echo ""
	@echo "Next steps:"
	@echo "  1. Update .env with your Supabase credentials"
	@echo "  2. Run 'make run' to start the server"

# Hot reload (requires air)
dev:
	@command -v air > /dev/null 2>&1 || (echo "Installing air..." && go install github.com/cosmtrek/air@latest)
	air

# Database migrations (placeholder)
migrate-up:
	@echo "Run migrations in Supabase dashboard or using Supabase CLI"
	@echo "npx supabase db push"

migrate-down:
	@echo "Run rollback in Supabase dashboard or using Supabase CLI"
