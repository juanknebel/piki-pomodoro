# Makefile for piki-pomodoro
# Follows constitutional requirements for Go development

.PHONY: build test lint clean install deps check run-tests coverage help

# Build configuration
BINARY_NAME=piki-pomodoro
BINARY_PATH=.
BUILD_DIR=build
VERSION?=0.1.0
LDFLAGS=-ldflags "-X main.version=$(VERSION) -X main.buildDate=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)"

# Default target
all: deps lint test build

# Help target
help:
	@echo "Available targets:"
	@echo "  build     - Build the binary"
	@echo "  test      - Run all tests"
	@echo "  lint      - Run linting checks"
	@echo "  clean     - Clean build artifacts"
	@echo "  install   - Install binary to /usr/local/bin"
	@echo "  deps      - Download dependencies"
	@echo "  check     - Run all quality checks (lint + test)"
	@echo "  coverage  - Run tests with coverage report"
	@echo "  run-tests - Run tests with verbose output"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod tidy

# Build the binary
build: deps
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=1 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(BINARY_PATH)

# Install binary
install: build
	@echo "Installing $(BINARY_NAME) to /usr/local/bin..."
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/

# Run all tests
test: build
	@echo "Running tests..."
	@echo "Setting up test environment..."
	@export PATH="$(PWD)/$(BUILD_DIR):$$PATH" && go test -race -timeout=30s ./...

# Run tests with verbose output
run-tests: build
	@echo "Running tests with verbose output..."
	@export PATH="$(PWD)/$(BUILD_DIR):$$PATH" && go test -v -race -timeout=30s ./...

# Run tests with coverage
coverage: build
	@echo "Running tests with coverage..."
	@export PATH="$(PWD)/$(BUILD_DIR):$$PATH" && go test -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run linting
lint:
	@echo "Running linting checks..."
	@if ! command -v golangci-lint > /dev/null; then \
		echo "Installing golangci-lint..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi
	golangci-lint run

# Run all quality checks
check: lint test
	@echo "All quality checks completed successfully!"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	go clean -cache

# Development targets
dev-build: deps
	@echo "Building for development..."
	go build -race -o $(BUILD_DIR)/$(BINARY_NAME) $(BINARY_PATH)

# Cross-compilation targets
build-linux:
	@echo "Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=1 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(BINARY_PATH)

build-darwin:
	@echo "Building for macOS..."
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(BINARY_PATH)

build-all: build-linux build-darwin
	@echo "Cross-compilation completed!"

# Database-related targets for development
db-reset:
	@echo "Resetting development database..."
	rm -f ~/.local/share/piki-pomodoro/piki-pomodoro.db

db-check:
	@echo "Checking database schema..."
	sqlite3 ~/.local/share/piki-pomodoro/piki-pomodoro.db ".schema" 2>/dev/null || echo "Database not found or empty"

# Performance testing
perf-test:
	@echo "Running performance tests..."
	go test -bench=. -benchmem ./tests/integration/

# Security scanning
security:
	@echo "Running security scan..."
	@if ! command -v gosec > /dev/null; then \
		echo "Installing gosec..."; \
		go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest; \
	fi
	gosec ./...