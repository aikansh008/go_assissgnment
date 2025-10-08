# Makefile for Delivery Management System

.PHONY: help build run test clean docker-build docker-run docker-stop deps lint

# Default target
help:
	@echo "Available commands:"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application locally"
	@echo "  test        - Run all tests"
	@echo "  test-cover  - Run tests with coverage"
	@echo "  clean       - Clean build artifacts"
	@echo "  deps        - Download dependencies"
	@echo "  lint        - Run linter (requires golangci-lint)"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run  - Run with Docker Compose"
	@echo "  docker-stop - Stop Docker containers"
	@echo "  docker-logs - View Docker logs"

# Build the application
build:
	@echo "Building application..."
	go build -o bin/delivery-management-system cmd/main.go

# Run the application locally
run:
	@echo "Running application..."
	go run cmd/main.go

# Run all tests
test:
	@echo "Running tests..."
	go test ./tests/... -v

# Run tests with coverage
test-cover:
	@echo "Running tests with coverage..."
	go test ./tests/... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	go clean

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Run linter (requires golangci-lint to be installed)
lint:
	@echo "Running linter..."
	golangci-lint run

# Docker commands
docker-build:
	@echo "Building Docker image..."
	docker-compose build

docker-run:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d
	@echo "Application will be available at http://localhost:8080"
	@echo "Use 'make docker-logs' to view logs"

docker-stop:
	@echo "Stopping Docker containers..."
	docker-compose down

docker-logs:
	@echo "Viewing Docker logs..."
	docker-compose logs -f

docker-clean:
	@echo "Cleaning Docker resources..."
	docker-compose down -v
	docker system prune -f

# Development helpers
dev-setup: deps
	@echo "Setting up development environment..."
	@if ! command -v air > /dev/null; then \
		echo "Installing Air for hot reload..."; \
		go install github.com/cosmtrek/air@latest; \
	fi
	@if ! command -v golangci-lint > /dev/null; then \
		echo "Installing golangci-lint..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi

dev-run:
	@echo "Starting development server with hot reload..."
	air

# Database helpers
db-migrate:
	@echo "Running database migrations..."
	docker-compose exec postgres psql -U delivery_user -d delivery_management -f /docker-entrypoint-initdb.d/init.sql

db-reset:
	@echo "Resetting database..."
	docker-compose down -v
	docker-compose up -d postgres
	sleep 5
	make db-migrate

# API testing helpers
test-api:
	@echo "Testing API endpoints..."
	@echo "Health check:"
	curl -s http://localhost:8080/health | json_pp || curl -s http://localhost:8080/health
	@echo "\n\nRegistering test user:"
	curl -s -X POST http://localhost:8080/api/v1/auth/register \
		-H "Content-Type: application/json" \
		-d '{"username":"testuser","email":"test@example.com","password":"password123"}' | json_pp || true

# Show project status
status:
	@echo "Project Status:"
	@echo "==============="
	@echo "Go version: $(shell go version)"
	@echo "Docker version: $(shell docker --version 2>/dev/null || echo 'Not installed')"
	@echo "Docker Compose version: $(shell docker-compose --version 2>/dev/null || echo 'Not installed')"
	@echo ""
	@echo "Services status:"
	@docker-compose ps 2>/dev/null || echo "Docker Compose not running"

# Quick start
quick-start: docker-run
	@echo ""
	@echo "🚀 Quick Start Complete!"
	@echo "========================"
	@echo "Application: http://localhost:8080"
	@echo "Health Check: http://localhost:8080/health"
	@echo ""
	@echo "Default users:"
	@echo "Admin: admin / admin123"
	@echo "Customer: customer / customer123"
	@echo ""
	@echo "Use 'make test-api' to test the API"
	@echo "Use 'make docker-logs' to view logs"
	@echo "Use 'make docker-stop' to stop services"