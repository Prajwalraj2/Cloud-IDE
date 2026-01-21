# =============================================================================
# DevOpsee - Go Workspace Image
# =============================================================================
#
# PURPOSE:
# Go (Golang) development environment for DevOpsee workspaces.
# Extends workspace-base with Go and common tools.
#
# INCLUDES:
# - Go 1.22 (latest stable)
# - gopls (Go language server for VS Code)
# - delve (debugger)
# - golangci-lint (linting)
# - Common Go development tools
#
# =============================================================================

# -----------------------------------------------------------------------------
# EXTEND BASE IMAGE
# -----------------------------------------------------------------------------
ARG BASE_IMAGE=devopsee/workspace-base:latest
FROM ${BASE_IMAGE}

# -----------------------------------------------------------------------------
# BUILD ARGUMENTS
# -----------------------------------------------------------------------------
ARG GO_VERSION=1.22.10

# -----------------------------------------------------------------------------
# LABELS
# -----------------------------------------------------------------------------
LABEL org.opencontainers.image.title="DevOpsee Workspace - Go"
LABEL org.opencontainers.image.description="Go development environment for DevOpsee"
LABEL devopsee.workspace.template="go"
LABEL devopsee.workspace.language="go"

# -----------------------------------------------------------------------------
# ENVIRONMENT VARIABLES
# -----------------------------------------------------------------------------
ENV GO_VERSION=${GO_VERSION} \
    GOROOT=/usr/local/go \
    GOPATH=/home/coder/go \
    PATH=/usr/local/go/bin:/home/coder/go/bin:$PATH \
    # Enable Go modules
    GO111MODULE=on \
    # Disable CGO by default (for simpler builds)
    CGO_ENABLED=0

# -----------------------------------------------------------------------------
# SWITCH TO ROOT FOR INSTALLATION
# -----------------------------------------------------------------------------
USER root

# -----------------------------------------------------------------------------
# INSTALL GO
# -----------------------------------------------------------------------------
# Download and install Go from official source
# We use the official tarball for the specific version
# -----------------------------------------------------------------------------
RUN curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" -o /tmp/go.tar.gz && \
    tar -C /usr/local -xzf /tmp/go.tar.gz && \
    rm /tmp/go.tar.gz && \
    # Set ownership
    chown -R coder:coder /usr/local/go

# -----------------------------------------------------------------------------
# CREATE GO DIRECTORIES
# -----------------------------------------------------------------------------
RUN mkdir -p /home/coder/go/bin /home/coder/go/pkg /home/coder/go/src && \
    chown -R coder:coder /home/coder/go

# -----------------------------------------------------------------------------
# SWITCH BACK TO CODER USER
# -----------------------------------------------------------------------------
USER coder

# -----------------------------------------------------------------------------
# INSTALL GO TOOLS
# -----------------------------------------------------------------------------
# These are essential tools for Go development
# gopls: Language server for VS Code
# dlv: Debugger
# golangci-lint: Linter
# -----------------------------------------------------------------------------
RUN go install golang.org/x/tools/gopls@latest && \
    go install github.com/go-delve/delve/cmd/dlv@latest && \
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest && \
    go install github.com/cosmtrek/air@latest && \
    go install github.com/swaggo/swag/cmd/swag@latest && \
    go install github.com/golang/mock/mockgen@latest && \
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# -----------------------------------------------------------------------------
# CONFIGURE SHELL FOR GO
# -----------------------------------------------------------------------------
RUN echo '' >> /home/coder/.bashrc && \
    echo '# Go Configuration' >> /home/coder/.bashrc && \
    echo 'export GOROOT=/usr/local/go' >> /home/coder/.bashrc && \
    echo 'export GOPATH=$HOME/go' >> /home/coder/.bashrc && \
    echo 'export PATH=$GOROOT/bin:$GOPATH/bin:$PATH' >> /home/coder/.bashrc && \
    echo '' >> /home/coder/.bashrc && \
    echo '# Go aliases' >> /home/coder/.bashrc && \
    echo 'alias gorun="go run ."' >> /home/coder/.bashrc && \
    echo 'alias gotest="go test ./..."' >> /home/coder/.bashrc && \
    echo 'alias gobuild="go build -o bin/"' >> /home/coder/.bashrc && \
    echo 'alias goget="go get -u"' >> /home/coder/.bashrc && \
    echo 'alias golint="golangci-lint run"' >> /home/coder/.bashrc

# -----------------------------------------------------------------------------
# CREATE SAMPLE PROJECT STRUCTURE
# -----------------------------------------------------------------------------
RUN mkdir -p /home/coder/workspace && \
    echo 'module devopsee-workspace\n\ngo 1.22\n' > /home/coder/workspace/go.mod && \
    echo 'package main\n\nimport "fmt"\n\n// Welcome to DevOpsee! 🚀\nfunc main() {\n\tfmt.Println("Hello from DevOpsee!")\n}' > /home/coder/workspace/main.go && \
    echo '# DevOpsee Workspace\n\nWelcome to your Go development environment!\n\n## Quick Start\n\n```bash\n# Initialize a new module (if needed)\ngo mod init myproject\n\n# Run your application\ngo run .\n\n# Build binary\ngo build -o bin/app\n\n# Run tests\ngo test ./...\n\n# Run with hot reload (using air)\nair\n```\n\n## Available Tools\n\n- Go 1.22\n- gopls (language server)\n- delve (debugger)\n- golangci-lint\n- air (hot reload)\n- swag (Swagger docs)\n- protoc-gen-go (Protocol Buffers)\n\nHappy coding! 🐹' > /home/coder/workspace/README.md

# -----------------------------------------------------------------------------
# VERIFY INSTALLATION
# -----------------------------------------------------------------------------
RUN echo '=== Go Installation Verification ===' && \
    echo 'Go version:' && go version && \
    echo 'Go env:' && go env GOROOT GOPATH && \
    echo 'gopls version:' && gopls version && \
    echo 'golangci-lint version:' && golangci-lint --version && \
    echo '=== Verification Complete ==='

# -----------------------------------------------------------------------------
# WORKING DIRECTORY
# -----------------------------------------------------------------------------
WORKDIR /home/coder/workspace

# -----------------------------------------------------------------------------
# EXPOSE PORTS
# -----------------------------------------------------------------------------
EXPOSE 8080
EXPOSE 8081 8082 9000 9090

# -----------------------------------------------------------------------------
# HEALTHCHECK
# -----------------------------------------------------------------------------
HEALTHCHECK --interval=30s --timeout=10s --start-period=15s --retries=3 \
    CMD curl -f http://localhost:8080/healthz || exit 1

