# DevOpsee Workspace Container Images

This directory contains the Docker images that power DevOpsee workspaces.

## 📦 Images

| Image | Description | Size (approx) |
|-------|-------------|---------------|
| `workspace-base` | Base image with code-server, git, common tools | ~600MB |
| `workspace-node` | Node.js 20 LTS development environment | ~800MB |
| `workspace-python` | Python 3.12 development environment | ~900MB |
| `workspace-go` | Go 1.22 development environment | ~850MB |

## 🚀 Quick Start

### Build All Images

```bash
# Build all images
make build-all

# Or build individually
make build-base
make build-node
make build-python
make build-go
```

### Test Locally

```bash
# Run Node.js workspace locally
make test-node

# Then open http://localhost:8080 in your browser
# You'll see VS Code in the browser!
```

### Stop Test Container

```bash
# Press Ctrl+C in the terminal, or
make stop-all
```

## 🏗️ Image Hierarchy

```
┌─────────────────────────────────────────────────────────────────┐
│                         ubuntu:22.04                            │
└─────────────────────────────┬───────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                      workspace-base                             │
│  • code-server (VS Code in browser)                             │
│  • git, curl, wget                                              │
│  • zsh, vim, nano                                               │
│  • User: coder (non-root)                                       │
└─────────────────────────────┬───────────────────────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
        ▼                     ▼                     ▼
┌───────────────┐   ┌───────────────┐   ┌───────────────┐
│ workspace-    │   │ workspace-    │   │ workspace-    │
│ node          │   │ python        │   │ go            │
│               │   │               │   │               │
│ • Node.js 20  │   │ • Python 3.12 │   │ • Go 1.22     │
│ • npm, yarn   │   │ • pip, poetry │   │ • gopls       │
│ • TypeScript  │   │ • pytest      │   │ • delve       │
│ • nodemon     │   │ • FastAPI     │   │ • golangci    │
└───────────────┘   └───────────────┘   └───────────────┘
```

## 📁 Directory Structure

```
containers/
├── workspace-base/
│   ├── Dockerfile          # Base image definition
│   └── scripts/
│       └── entrypoint.sh   # Container startup script
│
├── workspace-node/
│   ├── Dockerfile          # Node.js image (extends base)
│   └── scripts/
│
├── workspace-python/
│   ├── Dockerfile          # Python image (extends base)
│   └── scripts/
│
├── workspace-go/
│   ├── Dockerfile          # Go image (extends base)
│   └── scripts/
│
├── Makefile                # Build automation
└── README.md               # This file
```

## 🔧 Customization

### Change Versions

```bash
# Build with different Node.js version
make build-node NODE_VERSION=18

# Build with different Python version
make build-python PYTHON_VERSION=3.11.9

# Build with different Go version
make build-go GO_VERSION=1.21.10
```

### Change Registry

```bash
# Build for a different registry
make build-all REGISTRY=myregistry.io/devopsee

# Build with specific tag
make build-all TAG=v1.0.0
```

## 🐳 Docker Commands Reference

```bash
# Build an image
docker build -t devopsee/workspace-node:latest -f workspace-node/Dockerfile workspace-node/

# Run a container
docker run -it --rm -p 8080:8080 devopsee/workspace-node:latest

# Run with persistent storage
docker run -it --rm -p 8080:8080 -v myworkspace:/home/coder/workspace devopsee/workspace-node:latest

# Shell into running container
docker exec -it container_name /bin/bash

# View logs
docker logs -f container_name

# List images
docker images | grep devopsee

# Remove an image
docker rmi devopsee/workspace-node:latest
```

## 🔐 Security Features

- **Non-root user**: Containers run as `coder` user (UID 1000)
- **Minimal packages**: Only essential tools installed
- **No secrets in images**: Secrets injected at runtime via environment variables
- **Health checks**: Built-in HEALTHCHECK for container orchestration

## 📊 DevOps Concepts Covered

| Concept | Implementation |
|---------|----------------|
| Multi-stage builds | Base → Language-specific images |
| Layer optimization | Combined RUN commands, ordered for cache |
| Non-root containers | User `coder` with UID 1000 |
| Health checks | HTTP check on port 8080 |
| Labels | OCI-compliant image metadata |
| Build arguments | Flexible versioning |
| Environment variables | Runtime configuration |

## 🔗 Links

- [code-server Documentation](https://coder.com/docs/code-server)
- [Docker Best Practices](https://docs.docker.com/develop/develop-images/dockerfile_best-practices/)
- [OCI Image Spec](https://github.com/opencontainers/image-spec)

