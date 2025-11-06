.PHONY: help run build test lint fmt vet clean install-tools dev check swagger

help:
	@echo "Available commands:"
	@echo "  make check        - Check project status (no DB needed)"
	@echo "  make run          - Run the API server (needs PostgreSQL)"
	@echo "  make build        - Build the API binary"
	@echo "  make test         - Run all tests"
	@echo "  make test-cover   - Run tests with coverage"
	@echo "  make lint         - Run golangci-lint"
	@echo "  make fmt          - Format all code"
	@echo "  make vet          - Run go vet"
	@echo "  make clean        - Clean build artifacts and caches"
	@echo "  make install-tools - Install development tools"
	@echo "  make dev          - Format, vet, test, and run"
	@echo "  make examples     - Run all example files"
	@echo "  make swagger      - Generate Swagger documentation"

check:
	@go run cmd/check/main.go

run:
	@echo "Starting API server..."
	go run cmd/api/main.go

build:
	@echo "Building API..."
	go build -o bin/api.exe cmd/api/main.go

build-linux:
	@echo "Building for Linux..."
	GOOS=linux GOARCH=amd64 go build -o bin/api-linux cmd/api/main.go

test:
	@echo "Running tests..."
	go test -v ./...

test-cover:
	@echo "Running tests with coverage..."
	go test -v -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-race:
	@echo "Running tests with race detector..."
	go test -v -race ./...

lint:
	@echo "Running linter..."
	golangci-lint run

fmt:
	@echo "Formatting code..."
	go fmt ./...

vet:
	@echo "Running go vet..."
	go vet ./...

clean:
	@echo "Cleaning..."
	go clean -cache -testcache -modcache
	rm -rf bin/
	rm -f coverage.out coverage.html

tidy:
	@echo "Tidying modules..."
	go mod tidy

install-tools:
	@echo "Installing development tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/cosmtrek/air@latest
	@echo "Tools installed!"

dev: fmt vet test run

examples:
	@echo "Running example 01: Basics"
	@go run examples/01_basics.go
	@echo "\n---\n"
	@echo "Running example 02: Functions"
	@go run examples/02_functions.go
	@echo "\n---\n"
	@echo "Running example 03: Structs & Interfaces"
	@go run examples/03_structs_interfaces.go
	@echo "\n---\n"
	@echo "Running example 06: Concurrency"
	@go run examples/06_concurrency.go

db-setup:
	@echo "Setting up database..."
	createdb go_learning_db || true
	psql go_learning_db < migrations/001_create_users_table.up.sql
	psql go_learning_db < migrations/002_create_tasks_table.up.sql
	@echo "Database setup complete!"

deps:
	@echo "Downloading dependencies..."
	go mod download

update-deps:
	@echo "Updating dependencies..."
	go get -u ./...
	go mod tidy

swagger:
	@echo "Generating Swagger documentation..."
	swag init -g cmd/api/main.go -o docs
	@echo "Swagger docs generated! Visit http://localhost:8080/swagger/index.html"

