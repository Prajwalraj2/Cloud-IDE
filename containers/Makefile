# =============================================================================
# DevOpsee - Workspace Images Makefile
# =============================================================================
#
# PURPOSE:
# This Makefile provides commands to build, test, and push workspace images.
#
# USAGE:
#   make build-base        Build the base image
#   make build-node        Build Node.js image (requires base)
#   make build-python      Build Python image (requires base)
#   make build-go          Build Go image (requires base)
#   make build-all         Build all images
#   make test-node         Run Node.js workspace locally
#   make push-all          Push all images to registry
#
# =============================================================================

# -----------------------------------------------------------------------------
# VARIABLES
# -----------------------------------------------------------------------------
# Docker registry (change for production)
REGISTRY ?= devopsee
# Image tag (default: latest)
TAG ?= latest

# Image names
BASE_IMAGE = $(REGISTRY)/workspace-base:$(TAG)
NODE_IMAGE = $(REGISTRY)/workspace-node:$(TAG)
PYTHON_IMAGE = $(REGISTRY)/workspace-python:$(TAG)
GO_IMAGE = $(REGISTRY)/workspace-go:$(TAG)

# Build arguments
CODE_SERVER_VERSION ?= 4.96.4
NODE_VERSION ?= 20
PYTHON_VERSION ?= 3.12.4
GO_VERSION ?= 1.22.10

# -----------------------------------------------------------------------------
# HELP
# -----------------------------------------------------------------------------
.PHONY: help
help:
	@echo "╔═══════════════════════════════════════════════════════════════════════╗"
	@echo "║           DevOpsee - Workspace Images Build System                    ║"
	@echo "╚═══════════════════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@echo "Build Targets:"
	@echo "  build-base      Build workspace-base image"
	@echo "  build-node      Build workspace-node image"
	@echo "  build-python    Build workspace-python image"
	@echo "  build-go        Build workspace-go image"
	@echo "  build-all       Build all images"
	@echo ""
	@echo "Test Targets:"
	@echo "  test-base       Run base workspace locally"
	@echo "  test-node       Run Node.js workspace locally"
	@echo "  test-python     Run Python workspace locally"
	@echo "  test-go         Run Go workspace locally"
	@echo ""
	@echo "Push Targets:"
	@echo "  push-base       Push base image to registry"
	@echo "  push-node       Push Node.js image to registry"
	@echo "  push-all        Push all images to registry"
	@echo ""
	@echo "Utility Targets:"
	@echo "  clean           Remove local images"
	@echo "  list            List all devopsee images"
	@echo ""
	@echo "Variables:"
	@echo "  REGISTRY=$(REGISTRY)"
	@echo "  TAG=$(TAG)"
	@echo ""

# -----------------------------------------------------------------------------
# BUILD TARGETS
# -----------------------------------------------------------------------------

# Build base image
.PHONY: build-base
build-base:
	@echo "🔨 Building workspace-base image..."
	docker build \
		--build-arg CODE_SERVER_VERSION=$(CODE_SERVER_VERSION) \
		-t $(BASE_IMAGE) \
		-f workspace-base/Dockerfile \
		workspace-base/
	@echo "✅ workspace-base built successfully!"

# Build Node.js image
.PHONY: build-node
build-node:
	@echo "🔨 Building workspace-node image..."
	docker build \
		--build-arg BASE_IMAGE=$(BASE_IMAGE) \
		--build-arg NODE_VERSION=$(NODE_VERSION) \
		-t $(NODE_IMAGE) \
		-f workspace-node/Dockerfile \
		workspace-node/
	@echo "✅ workspace-node built successfully!"

# Build Python image
.PHONY: build-python
build-python:
	@echo "🔨 Building workspace-python image..."
	docker build \
		--build-arg BASE_IMAGE=$(BASE_IMAGE) \
		--build-arg PYTHON_VERSION=$(PYTHON_VERSION) \
		-t $(PYTHON_IMAGE) \
		-f workspace-python/Dockerfile \
		workspace-python/
	@echo "✅ workspace-python built successfully!"

# Build Go image
.PHONY: build-go
build-go:
	@echo "🔨 Building workspace-go image..."
	docker build \
		--build-arg BASE_IMAGE=$(BASE_IMAGE) \
		--build-arg GO_VERSION=$(GO_VERSION) \
		-t $(GO_IMAGE) \
		-f workspace-go/Dockerfile \
		workspace-go/
	@echo "✅ workspace-go built successfully!"

# Build all images
.PHONY: build-all
build-all: build-base build-node build-python build-go
	@echo ""
	@echo "✅ All images built successfully!"
	@echo ""
	@docker images | grep $(REGISTRY)

# -----------------------------------------------------------------------------
# TEST TARGETS
# -----------------------------------------------------------------------------

# Test base workspace
.PHONY: test-base
test-base:
	@echo "🚀 Starting workspace-base container..."
	@echo "Access VS Code at: http://localhost:8080"
	docker run -it --rm \
		-p 8080:8080 \
		-p 3000:3000 \
		--name devopsee-test-base \
		$(BASE_IMAGE)

# Test Node.js workspace
.PHONY: test-node
test-node:
	@echo "🚀 Starting workspace-node container..."
	@echo "Access VS Code at: http://localhost:8080"
	docker run -it --rm \
		-p 8080:8080 \
		-p 3000:3000 \
		-p 5173:5173 \
		--name devopsee-test-node \
		$(NODE_IMAGE)

# Test Python workspace
.PHONY: test-python
test-python:
	@echo "🚀 Starting workspace-python container..."
	@echo "Access VS Code at: http://localhost:8080"
	docker run -it --rm \
		-p 8080:8080 \
		-p 8000:8000 \
		-p 8888:8888 \
		--name devopsee-test-python \
		$(PYTHON_IMAGE)

# Test Go workspace
.PHONY: test-go
test-go:
	@echo "🚀 Starting workspace-go container..."
	@echo "Access VS Code at: http://localhost:8080"
	docker run -it --rm \
		-p 8080:8080 \
		-p 8081:8081 \
		--name devopsee-test-go \
		$(GO_IMAGE)

# Run with volume mount (for persistent data)
.PHONY: test-node-persist
test-node-persist:
	@echo "🚀 Starting workspace-node with persistent volume..."
	@echo "Access VS Code at: http://localhost:8080"
	docker run -it --rm \
		-p 8080:8080 \
		-p 3000:3000 \
		-v devopsee-workspace:/home/coder/workspace \
		--name devopsee-test-node \
		$(NODE_IMAGE)

# -----------------------------------------------------------------------------
# PUSH TARGETS
# -----------------------------------------------------------------------------

.PHONY: push-base
push-base:
	@echo "📤 Pushing workspace-base..."
	docker push $(BASE_IMAGE)

.PHONY: push-node
push-node:
	@echo "📤 Pushing workspace-node..."
	docker push $(NODE_IMAGE)

.PHONY: push-python
push-python:
	@echo "📤 Pushing workspace-python..."
	docker push $(PYTHON_IMAGE)

.PHONY: push-go
push-go:
	@echo "📤 Pushing workspace-go..."
	docker push $(GO_IMAGE)

.PHONY: push-all
push-all: push-base push-node push-python push-go
	@echo "✅ All images pushed!"

# -----------------------------------------------------------------------------
# UTILITY TARGETS
# -----------------------------------------------------------------------------

# List all devopsee images
.PHONY: list
list:
	@echo "DevOpsee images:"
	@docker images | grep $(REGISTRY) || echo "No images found"

# Remove all devopsee images
.PHONY: clean
clean:
	@echo "🧹 Cleaning up devopsee images..."
	-docker rmi $(BASE_IMAGE) 2>/dev/null
	-docker rmi $(NODE_IMAGE) 2>/dev/null
	-docker rmi $(PYTHON_IMAGE) 2>/dev/null
	-docker rmi $(GO_IMAGE) 2>/dev/null
	@echo "✅ Cleanup complete!"

# Show image sizes
.PHONY: sizes
sizes:
	@echo "Image sizes:"
	@docker images --format "table {{.Repository}}:{{.Tag}}\t{{.Size}}" | grep $(REGISTRY)

# -----------------------------------------------------------------------------
# DEVELOPMENT HELPERS
# -----------------------------------------------------------------------------

# Shell into running container
.PHONY: shell-node
shell-node:
	docker exec -it devopsee-test-node /bin/bash

# View logs
.PHONY: logs-node
logs-node:
	docker logs -f devopsee-test-node

# Stop all test containers
.PHONY: stop-all
stop-all:
	-docker stop devopsee-test-base devopsee-test-node devopsee-test-python devopsee-test-go 2>/dev/null
	@echo "✅ All test containers stopped!"

