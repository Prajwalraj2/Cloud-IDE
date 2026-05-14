# DevOpsee Workspace Images (Lightweight)

Lightweight container images for DevOpsee Cloud IDE workspaces.

## Architecture

These images are designed to work with the **DevOpsee Custom IDE** (Monaco Editor + Terminal + File Explorer). They do NOT include code-server.

```
┌─────────────────────────────────────────────────────────────────┐
│  DEVOPSEE CUSTOM IDE (Browser)                                  │
│  ┌─────────────┬─────────────────────┬───────────────────────┐  │
│  │ File        │     Monaco          │    Preview            │  │
│  │ Explorer    │     Editor          │    Pane               │  │
│  ├─────────────┴─────────────────────┴───────────────────────┤  │
│  │                    Terminal (xterm.js)                    │  │
│  └───────────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
        │                       │                       │
        │ File API              │ Terminal WebSocket    │ Port Forward
        ▼                       ▼                       ▼
┌─────────────────────────────────────────────────────────────────┐
│  API GATEWAY (Go)                                               │
│  - kubectl exec for file operations                             │
│  - SPDY remotecommand for terminal                              │
│  - Port forwarding via Ingress                                  │
└─────────────────────────────────────────────────────────────────┘
        │
        ▼
┌─────────────────────────────────────────────────────────────────┐
│  LIGHTWEIGHT CONTAINER (No code-server!)                        │
│  - Just the language runtime (Node.js, Python, etc.)            │
│  - Development tools (git, npm, pip, etc.)                      │
│  - Runs: sleep infinity (stays alive for kubectl exec)          │
│  - Size: 200-400MB (vs 800MB+ with code-server)                 │
└─────────────────────────────────────────────────────────────────┘
```

## Images

| Image | Size | Description |
|-------|------|-------------|
| `prajwal270/workspace-base` | ~200MB | Base image with common tools |
| `prajwal270/workspace-node` | ~350MB | Node.js 20 + npm, yarn, TypeScript |
| `prajwal270/workspace-python` | ~400MB | Python 3.12 + pip, FastAPI, Flask |
| `prajwal270/workspace-go` | ~350MB | Go 1.22 + common tools |

## Quick Start

### Build Images

```bash
cd containers

# Build all images
make build-all

# Or build individually
make build-base
make build-node
make build-python
```

### Test Locally

```bash
# Start a Node.js container
make test-node

# Shell into it
make shell-node

# Inside container:
node --version
npm --version
npm run dev  # If you have a project
```

### Push to Docker Hub

```bash
# Login to Docker Hub
make login

# Push all images
make push-all

# Or push individually
make push-node
```

## Image Details

### workspace-base

Base image with common development tools:
- Ubuntu 22.04 LTS
- git, curl, wget
- vim, nano
- build-essential
- jq, htop
- Non-root user (`coder`)

### workspace-node

Node.js development environment:
- Node.js 20 LTS (via nvm)
- npm, yarn, pnpm
- TypeScript, ts-node
- nodemon, eslint, prettier
- Sample project structure

### workspace-python

Python development environment:
- Python 3.12
- pip, poetry, pipenv
- black, flake8, pylint, mypy
- pytest
- FastAPI, Flask pre-installed
- Sample project structure

## Kubernetes Usage

In your Workspace CRD, use:

```yaml
apiVersion: devopsee.io/v1alpha1
kind: Workspace
metadata:
  name: my-workspace
spec:
  template: nodejs
  image: prajwal270/workspace-node:latest
```

The Workspace Operator will:
1. Create a Pod using this image
2. Create a Service exposing ports 3000, 5173, 8000, etc.
3. Create Ingress rules for preview URLs

## Why No code-server?

1. **Smaller images** - 200-400MB vs 800MB+
2. **Faster startup** - 3-5 seconds vs 10-15 seconds
3. **Less memory** - More workspaces per node
4. **Full UI control** - Custom IDE with your branding
5. **Production pattern** - Like Replit, CodeSandbox

## Customization

### Add a new template

1. Create `workspace-<name>/Dockerfile`
2. Extend `workspace-base`
3. Add language/framework tools
4. Update Makefile with new target

### Custom startup script

Create `.devopsee/init.sh` in your workspace:

```bash
#!/bin/bash
# This runs when workspace starts
npm install
```
