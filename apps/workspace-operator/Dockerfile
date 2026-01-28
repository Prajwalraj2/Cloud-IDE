# =============================================================================
# Dockerfile - Workspace Operator
# =============================================================================
#
# Multi-stage build for a minimal production image.
#
# Build: docker build -t devopsee/workspace-operator:latest .
#
# =============================================================================

# -----------------------------------------------------------------------------
# STAGE 1: Build
# -----------------------------------------------------------------------------
FROM golang:1.22-alpine AS builder

# Install git (needed for go mod download)
RUN apk add --no-cache git

WORKDIR /app

# Copy go mod files first (for caching)
COPY go.mod go.sum* ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o operator .

# -----------------------------------------------------------------------------
# STAGE 2: Runtime
# -----------------------------------------------------------------------------
FROM alpine:3.19

# Add CA certificates (for HTTPS)
RUN apk --no-cache add ca-certificates

WORKDIR /

# Copy binary from builder
COPY --from=builder /app/operator .

# Create non-root user
RUN adduser -D -u 65532 nonroot
USER nonroot

# Entry point
ENTRYPOINT ["/operator"]



