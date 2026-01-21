# =============================================================================
# DevOpsee API - Makefile
# =============================================================================
#
# This Makefile provides convenient commands for development and deployment.
# Similar to npm scripts in package.json for Node.js projects.
#
# Usage:
#   make dev      - Start development server with hot reload
#   make build    - Build production binary
#   make test     - Run tests
#   make lint     - Run linter
#   make docker   - Build Docker image
#
# =============================================================================

# Variables
APP_NAME := devopsee-api
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
GO := go
GOFLAGS := -v
LDFLAGS := -ldflags "-w -s -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"

# Directories
BUILD_DIR := ./bin
CMD_DIR := ./cmd/server
DOCKER_IMAGE := devopsee/api

# Default target
.DEFAULT_GOAL := help

# =============================================================================
# DEVELOPMENT
# =============================================================================

## dev: Start development server with hot reload
.PHONY: dev
dev:
	@echo "🚀 Starting development server..."
	@air -c .air.toml

## run: Run the server without hot reload
.PHONY: run
run:
	@echo "🚀 Starting server..."
	@$(GO) run $(CMD_DIR)/main.go

## watch: Watch for changes and run tests
.PHONY: watch
watch:
	@echo "👀 Watching for changes..."
	@$(GO) install github.com/cespare/reflex@latest
	@reflex -r '\.go$$' -s -- make test

# =============================================================================
# BUILD
# =============================================================================

## build: Build production binary
.PHONY: build
build:
	@echo "📦 Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=0 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) $(CMD_DIR)
	@echo "✅ Built $(BUILD_DIR)/$(APP_NAME)"

## build-linux: Build for Linux (for deployment)
.PHONY: build-linux
build-linux:
	@echo "📦 Building for Linux..."
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME)-linux $(CMD_DIR)
	@echo "✅ Built $(BUILD_DIR)/$(APP_NAME)-linux"

## clean: Remove build artifacts
.PHONY: clean
clean:
	@echo "🧹 Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -rf ./tmp
	@echo "✅ Cleaned"

# =============================================================================
# TESTING
# =============================================================================

## test: Run all tests
.PHONY: test
test:
	@echo "🧪 Running tests..."
	@$(GO) test -v -race -cover ./...

## test-short: Run tests without race detection
.PHONY: test-short
test-short:
	@echo "🧪 Running tests (short)..."
	@$(GO) test -v ./...

## test-coverage: Run tests with coverage report
.PHONY: test-coverage
test-coverage:
	@echo "📊 Running tests with coverage..."
	@$(GO) test -v -race -coverprofile=coverage.out ./...
	@$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report: coverage.html"

## bench: Run benchmarks
.PHONY: bench
bench:
	@echo "⏱️  Running benchmarks..."
	@$(GO) test -bench=. -benchmem ./...

# =============================================================================
# CODE QUALITY
# =============================================================================

## lint: Run linter
.PHONY: lint
lint:
	@echo "🔍 Running linter..."
	@golangci-lint run ./...

## lint-fix: Run linter and fix issues
.PHONY: lint-fix
lint-fix:
	@echo "🔧 Running linter with fixes..."
	@golangci-lint run --fix ./...

## fmt: Format code
.PHONY: fmt
fmt:
	@echo "✨ Formatting code..."
	@$(GO) fmt ./...
	@goimports -w .

## vet: Run go vet
.PHONY: vet
vet:
	@echo "🔬 Running go vet..."
	@$(GO) vet ./...

## check: Run all code quality checks
.PHONY: check
check: fmt vet lint test
	@echo "✅ All checks passed!"

# =============================================================================
# DEPENDENCIES
# =============================================================================

## deps: Download dependencies
.PHONY: deps
deps:
	@echo "📥 Downloading dependencies..."
	@$(GO) mod download

## deps-update: Update dependencies
.PHONY: deps-update
deps-update:
	@echo "⬆️  Updating dependencies..."
	@$(GO) get -u ./...
	@$(GO) mod tidy

## deps-tidy: Tidy go.mod
.PHONY: deps-tidy
deps-tidy:
	@echo "🧹 Tidying dependencies..."
	@$(GO) mod tidy

# =============================================================================
# DOCKER
# =============================================================================

## docker-build: Build Docker image
.PHONY: docker-build
docker-build:
	@echo "🐳 Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest .
	@echo "✅ Built $(DOCKER_IMAGE):$(VERSION)"

## docker-build-dev: Build development Docker image
.PHONY: docker-build-dev
docker-build-dev:
	@echo "🐳 Building development Docker image..."
	@docker build -f Dockerfile.dev -t $(DOCKER_IMAGE):dev .
	@echo "✅ Built $(DOCKER_IMAGE):dev"

## docker-run: Run Docker container
.PHONY: docker-run
docker-run:
	@echo "🐳 Running Docker container..."
	@docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE):latest

## docker-push: Push Docker image to registry
.PHONY: docker-push
docker-push:
	@echo "📤 Pushing Docker image..."
	@docker push $(DOCKER_IMAGE):$(VERSION)
	@docker push $(DOCKER_IMAGE):latest

# =============================================================================
# DATABASE
# =============================================================================

## db-migrate: Run database migrations
.PHONY: db-migrate
db-migrate:
	@echo "🗃️  Running migrations..."
	@$(GO) run ./cmd/migrate up

## db-rollback: Rollback last migration
.PHONY: db-rollback
db-rollback:
	@echo "⏪ Rolling back migration..."
	@$(GO) run ./cmd/migrate down

## db-reset: Reset database (drop all, recreate, migrate)
.PHONY: db-reset
db-reset:
	@echo "🔄 Resetting database..."
	@$(GO) run ./cmd/migrate reset

## db-seed: Seed database with sample data
.PHONY: db-seed
db-seed:
	@echo "🌱 Seeding database..."
	@$(GO) run ./cmd/migrate seed

# =============================================================================
# API DOCUMENTATION
# =============================================================================

## docs: Generate API documentation (Swagger)
.PHONY: docs
docs:
	@echo "📚 Generating API documentation..."
	@swag init -g cmd/server/main.go -o ./docs/swagger

## docs-serve: Serve API documentation
.PHONY: docs-serve
docs-serve:
	@echo "📚 Serving API documentation..."
	@$(GO) run ./cmd/docs-server

# =============================================================================
# UTILITIES
# =============================================================================

## help: Show this help message
.PHONY: help
help:
	@echo "DevOpsee API - Available Commands"
	@echo "=================================="
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed 's/^/  /'

## version: Show version
.PHONY: version
version:
	@echo "$(APP_NAME) $(VERSION)"

## env: Show environment
.PHONY: env
env:
	@echo "Environment:"
	@echo "  GO_VERSION: $(shell $(GO) version)"
	@echo "  APP_NAME:   $(APP_NAME)"
	@echo "  VERSION:    $(VERSION)"
	@echo "  BUILD_TIME: $(BUILD_TIME)"


