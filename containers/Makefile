# =============================================================================
# DevOpsee - Workspace Images Makefile
# =============================================================================
#
# PURPOSE:
# Build, test, and push lightweight workspace images to Docker Hub.
#
# USAGE:
#   make build-base        Build the base image
#   make build-node        Build Node.js image
#   make build-python      Build Python image
#   make build-all         Build all images
#   make push-all          Push all images to Docker Hub
#   make test-node         Run Node.js workspace locally
#
# =============================================================================

# -----------------------------------------------------------------------------
# VARIABLES
# -----------------------------------------------------------------------------
# Docker Hub registry
REGISTRY ?= prajwal270

# Image tag
TAG ?= latest

# Image names
BASE_IMAGE = $(REGISTRY)/workspace-base:$(TAG)
NODE_IMAGE = $(REGISTRY)/workspace-node:$(TAG)
PYTHON_IMAGE = $(REGISTRY)/workspace-python:$(TAG)
GO_IMAGE = $(REGISTRY)/workspace-go:$(TAG)

# Build arguments
NODE_VERSION ?= 20
PYTHON_VERSION ?= 3.12
GO_VERSION ?= 1.22

# -----------------------------------------------------------------------------
# HELP
# -----------------------------------------------------------------------------
.PHONY: help
help:
	@echo "╔═══════════════════════════════════════════════════════════════════════╗"
	@echo "║       DevOpsee - Lightweight Workspace Images (Docker Hub)            ║"
	@echo "╚═══════════════════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "Registry: $(REGISTRY)"
	@echo "Tag: $(TAG)"
	@echo ""
	@echo "Build Targets:"
	@echo "  build-base      Build workspace-base image (~200MB)"
	@echo "  build-node      Build workspace-node image (~350MB)"
	@echo "  build-python    Build workspace-python image (~400MB)"
	@echo "  build-all       Build all images"
	@echo ""
	@echo "Test Targets:"
	@echo "  test-node       Run Node.js workspace locally"
	@echo "  test-python     Run Python workspace locally"
	@echo "  shell-node      Shell into running Node.js container"
	@echo ""
	@echo "Push Targets (Docker Hub):"
	@echo "  login           Login to Docker Hub"
	@echo "  push-base       Push base image"
	@echo "  push-node       Push Node.js image"
	@echo "  push-python     Push Python image"
	@echo "  push-all        Push all images"
	@echo ""
	@echo "Utility:"
	@echo "  list            List all workspace images"
	@echo "  sizes           Show image sizes"
	@echo "  clean           Remove local images"
	@echo ""

# -----------------------------------------------------------------------------
# DOCKER HUB LOGIN
# -----------------------------------------------------------------------------
.PHONY: login
login:
	@echo "🔐 Logging into Docker Hub..."
	docker login
	@echo "✅ Logged in!"

# -----------------------------------------------------------------------------
# BUILD TARGETS
# -----------------------------------------------------------------------------

.PHONY: build-base
build-base:
	@echo "🔨 Building workspace-base (lightweight)..."
	docker build \
		-t $(BASE_IMAGE) \
		-f workspace-base/Dockerfile \
		workspace-base/
	@echo "✅ workspace-base built!"
	@docker images $(BASE_IMAGE) --format "Size: {{.Size}}"

.PHONY: build-node
build-node:
	@echo "🔨 Building workspace-node (lightweight)..."
	docker build \
		--build-arg BASE_IMAGE=$(BASE_IMAGE) \
		--build-arg NODE_VERSION=$(NODE_VERSION) \
		-t $(NODE_IMAGE) \
		-f workspace-node/Dockerfile \
		workspace-node/
	@echo "✅ workspace-node built!"
	@docker images $(NODE_IMAGE) --format "Size: {{.Size}}"

.PHONY: build-python
build-python:
	@echo "🔨 Building workspace-python (lightweight)..."
	docker build \
		--build-arg BASE_IMAGE=$(BASE_IMAGE) \
		-t $(PYTHON_IMAGE) \
		-f workspace-python/Dockerfile \
		workspace-python/
	@echo "✅ workspace-python built!"
	@docker images $(PYTHON_IMAGE) --format "Size: {{.Size}}"

.PHONY: build-go
build-go:
	@echo "🔨 Building workspace-go (lightweight)..."
	docker build \
		--build-arg BASE_IMAGE=$(BASE_IMAGE) \
		--build-arg GO_VERSION=$(GO_VERSION) \
		-t $(GO_IMAGE) \
		-f workspace-go/Dockerfile \
		workspace-go/
	@echo "✅ workspace-go built!"
	@docker images $(GO_IMAGE) --format "Size: {{.Size}}"

.PHONY: build-all
build-all: build-base build-node build-python
	@echo ""
	@echo "✅ All images built successfully!"
	@echo ""
	@make sizes

# -----------------------------------------------------------------------------
# TEST TARGETS
# -----------------------------------------------------------------------------

.PHONY: test-node
test-node:
	@echo "🚀 Starting workspace-node container..."
	@echo "Container will stay running. Use 'docker exec' to interact."
	@echo "Ports exposed: 3000, 5173, 8000"
	docker run -d --rm \
		-p 3000:3000 \
		-p 5173:5173 \
		-p 8000:8000 \
		--name devopsee-test-node \
		$(NODE_IMAGE)
	@echo ""
	@echo "✅ Container running!"
	@echo "   Shell into it: make shell-node"
	@echo "   Stop it: docker stop devopsee-test-node"

.PHONY: test-python
test-python:
	@echo "🚀 Starting workspace-python container..."
	docker run -d --rm \
		-p 8000:8000 \
		-p 8888:8888 \
		--name devopsee-test-python \
		$(PYTHON_IMAGE)
	@echo ""
	@echo "✅ Container running!"
	@echo "   Shell into it: make shell-python"
	@echo "   Stop it: docker stop devopsee-test-python"

.PHONY: test-node-interactive
test-node-interactive:
	@echo "🚀 Starting workspace-node interactively..."
	docker run -it --rm \
		-p 3000:3000 \
		-p 5173:5173 \
		--name devopsee-test-node \
		$(NODE_IMAGE) \
		/bin/bash

.PHONY: test-python-interactive
test-python-interactive:
	@echo "🚀 Starting workspace-python interactively..."
	docker run -it --rm \
		-p 8000:8000 \
		-p 8888:8888 \
		--name devopsee-test-python \
		$(PYTHON_IMAGE) \
		/bin/bash

# -----------------------------------------------------------------------------
# PUSH TARGETS
# -----------------------------------------------------------------------------

.PHONY: push-base
push-base:
	@echo "📤 Pushing workspace-base to Docker Hub..."
	docker push $(BASE_IMAGE)
	@echo "✅ Pushed: $(BASE_IMAGE)"

.PHONY: push-node
push-node:
	@echo "📤 Pushing workspace-node to Docker Hub..."
	docker push $(NODE_IMAGE)
	@echo "✅ Pushed: $(NODE_IMAGE)"

.PHONY: push-python
push-python:
	@echo "📤 Pushing workspace-python to Docker Hub..."
	docker push $(PYTHON_IMAGE)
	@echo "✅ Pushed: $(PYTHON_IMAGE)"

.PHONY: push-go
push-go:
	@echo "📤 Pushing workspace-go to Docker Hub..."
	docker push $(GO_IMAGE)
	@echo "✅ Pushed: $(GO_IMAGE)"

.PHONY: push-all
push-all: push-base push-node push-python
	@echo ""
	@echo "✅ All images pushed to Docker Hub!"
	@echo "   https://hub.docker.com/u/$(REGISTRY)"

# -----------------------------------------------------------------------------
# SHELL ACCESS
# -----------------------------------------------------------------------------

.PHONY: shell-node
shell-node:
	docker exec -it devopsee-test-node /bin/bash

.PHONY: shell-python
shell-python:
	docker exec -it devopsee-test-python /bin/bash

# -----------------------------------------------------------------------------
# UTILITY TARGETS
# -----------------------------------------------------------------------------

.PHONY: list
list:
	@echo "DevOpsee images:"
	@docker images | grep $(REGISTRY) || echo "No images found"

.PHONY: sizes
sizes:
	@echo "Image sizes:"
	@docker images --format "table {{.Repository}}:{{.Tag}}\t{{.Size}}" | grep $(REGISTRY) || echo "No images found"

.PHONY: clean
clean:
	@echo "🧹 Cleaning up images..."
	-docker rmi $(BASE_IMAGE) 2>/dev/null
	-docker rmi $(NODE_IMAGE) 2>/dev/null
	-docker rmi $(PYTHON_IMAGE) 2>/dev/null
	-docker rmi $(GO_IMAGE) 2>/dev/null
	@echo "✅ Cleanup complete!"

.PHONY: stop-all
stop-all:
	-docker stop devopsee-test-node devopsee-test-python devopsee-test-go 2>/dev/null
	@echo "✅ All test containers stopped!"

# -----------------------------------------------------------------------------
# MINIKUBE HELPERS
# -----------------------------------------------------------------------------

.PHONY: minikube-load
minikube-load:
	@echo "Loading images into Minikube (if needed)..."
	@echo "Note: With Docker Hub, Minikube will pull directly. No need to load."
	@echo "Just ensure imagePullPolicy is set correctly in your K8s manifests."
